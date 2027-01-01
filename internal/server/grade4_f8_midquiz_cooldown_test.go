package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/storage"
)

func setupR1bMixedQuizGuest(t *testing.T, name string) (*restartHost, restartIdentity, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), name+".db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)

	gc, b, graw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, name))
	if gc != 200 {
		h.db.Close()
		t.Fatalf("guest failed (%d): %s", gc, graw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.mult.double","arith.sub.zeros"]}`)

	// Day 1: addition miss + 2 right (recovered).
	for step := 0; step < 3; step++ {
		if sc, _ := submitF8Study(t, h, st.Token, "arith.add.single", fmt.Sprintf("%s-add-%d", name, step), 1100+step, step >= 1); sc != 200 {
			h.db.Close()
			t.Fatalf("day 1 addition step %d failed (%d)", step, sc)
		}
	}
	// Day 2: subtraction 1 right.
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	if sc, _ := submitF8Study(t, h, st.Token, "arith.sub.single", name+"-sub-d2", 1110, true); sc != 200 {
		h.db.Close()
		t.Fatalf("day 2 subtraction failed (%d)", sc)
	}
	// Day 3: due addition quiz is now available BEFORE any subtraction break starts.
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	return h, st, dbPath
}

func triggerR1bSubCooldown(t *testing.T, h *restartHost, token, prefix string) {
	t.Helper()
	for step := 0; step < 4; step++ {
		if sc, _ := submitF8Study(t, h, token, "arith.sub.single", fmt.Sprintf("%s-miss-%d", prefix, step), 1200+step, false); sc != 200 {
			t.Fatalf("subtraction miss %d failed (%d)", step, sc)
		}
	}
	if sc, _ := submitF8Study(t, h, token, "arith.sub.single", prefix+"-blocked", 1210, false); sc != http.StatusConflict {
		t.Fatalf("expected 409 FAMILY_COOLDOWN on practice after 4 misses, got %d", sc)
	}
}

func assertSubCooldownAndZeroSubQuiz(t *testing.T, h *restartHost, st restartIdentity) {
	t.Helper()
	rc, ready, rraw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/arith.sub.single/readiness", "")
	if rc != 200 || ready["cooldown_active"] != true {
		t.Fatalf("expected subtraction cooldown_active=true, got %d: %s", rc, rraw)
	}
	atts, err := h.db.GetAttemptsForStudent(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range atts {
		if a.ConceptID == "arith.sub.single" && a.Source == engine.TaskQuiz {
			t.Fatalf("cooled subtraction must have zero quiz rows in SQLite, found: %+v", a)
		}
	}
}

func testF8MidQuizQueuedBreakPrunesAndFinishes(t *testing.T) {
	h, st, _ := setupR1bMixedQuizGuest(t, "R1bQueued")
	defer h.db.Close()

	// Start quiz BEFORE the subtraction break: opens on addition with subtraction queued.
	qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 || qStart["concept_id"] != "arith.add.single" {
		t.Fatalf("expected quiz to open on addition, got %d: %s", qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	initialWorkID, _ := qStart["work_id"].(string)

	// Activate subtraction break mid-quiz while addition is displayed.
	triggerR1bSubCooldown(t, h, st.Token, "queued")

	// Reloading the quiz keeps addition and its work_id while pruning queued subtraction slots.
	rc, resumed, rRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session?resume=1", `{}`)
	if rc != 200 || resumed["concept_id"] != "arith.add.single" || resumed["work_id"] != initialWorkID {
		t.Fatalf("reload during break drifted from pending addition: %d %s", rc, rRaw)
	}

	// Finish every remaining item: must only serve addition and never serve or grade subtraction.
	cid, _ := resumed["concept_id"].(string)
	qq, _ := resumed["question"].(string)
	wid, _ := resumed["work_id"].(string)
	addSolved := 0
	for step := 0; step < 6 && cid != ""; step++ {
		if cid == "arith.sub.single" {
			t.Fatalf("mid-quiz break leaked queued subtraction at step %d", step)
		}
		ans, _ := vc2x2PureSolve(cid, qq)
		pl, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": cid, "work_id": wid, "answer": ans, "elapsed": 4.0,
		})
		ac, resp, araw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl))
		if ac != 200 {
			t.Fatalf("addition answer %d failed (%d): %s", step, ac, araw)
		}
		addSolved++
		if done, _ := resp["done"].(bool); done {
			break
		}
		cid, _ = resp["concept_id"].(string)
		qq, _ = resp["question"].(string)
		wid, _ = resp["work_id"].(string)
	}
	if addSolved == 0 {
		t.Fatalf("expected at least 1 addition answer recorded")
	}
	assertSubCooldownAndZeroSubQuiz(t, h, st)
}

func testF8MidQuizNoReloadQueuedAndSkip(t *testing.T) {
	// 1. No-reload advance (queued6): start [add, sub, add, sub], trigger break without reloading,
	// answer add #1 -> must prune subtraction in-place (questions_total=2, next=add #2) and close
	// atomically on add #2 with QuizBookmark removed.
	h, st, _ := setupR1bMixedQuizGuest(t, "R1bNoReload")
	qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 || qStart["concept_id"] != "arith.add.single" || qStart["questions_total"] != float64(4) {
		h.db.Close()
		t.Fatalf("expected 4-item quiz opening on addition, got %d: %s", qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	triggerR1bSubCooldown(t, h, st.Token, "noreload")

	ans1, _ := vc2x2PureSolve("arith.add.single", qStart["question"].(string))
	pl1, _ := json.Marshal(map[string]any{
		"session_id": qsid, "concept_id": "arith.add.single", "work_id": qStart["work_id"], "answer": ans1, "elapsed": 4.0,
	})
	ac1, resp1, araw1 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl1))
	if ac1 != 200 || resp1["concept_id"] != "arith.add.single" || resp1["questions_total"] != float64(2) {
		h.db.Close()
		t.Fatalf("no-reload advance failed to prune subtraction or update total: %d %s", ac1, araw1)
	}
	ans2, _ := vc2x2PureSolve("arith.add.single", resp1["question"].(string))
	pl2, _ := json.Marshal(map[string]any{
		"session_id": qsid, "concept_id": "arith.add.single", "work_id": resp1["work_id"], "answer": ans2, "elapsed": 4.0,
	})
	ac2, resp2, araw2 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl2))
	if ac2 != 200 || resp2["done"] != true {
		h.db.Close()
		t.Fatalf("expected atomic close on final healthy addition, got %d: %s", ac2, araw2)
	}
	if _, _, found, err := h.db.GetServerSession(storage.QuizBookmark, st.ID); err != nil || found {
		h.db.Close()
		t.Fatalf("expected QuizBookmark cleared on atomic close (found=%v err=%v)", found, err)
	}
	assertSubCooldownAndZeroSubQuiz(t, h, st)
	h.db.Close()

	// 2. Skip under active break: start [add, sub, add, sub], trigger break, skip add #1 -> must
	// land on add #2 (never sub), then skip add #2 -> must finish with done=true and close bookmark.
	hs, sts, _ := setupR1bMixedQuizGuest(t, "R1bSkipBreak")
	defer hs.db.Close()
	qcs, qsStart, qsRaw := vcHTTP(t, hs.mux, sts.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qcs != 200 || qsStart["concept_id"] != "arith.add.single" {
		t.Fatalf("skip start failed (%d): %s", qcs, qsRaw)
	}
	triggerR1bSubCooldown(t, hs, sts.Token, "skipbreak")
	sk1Pl, _ := json.Marshal(map[string]any{"session_id": qsStart["session_id"], "work_id": qsStart["work_id"]})
	sc1, sk1, sk1Raw := vcHTTP(t, hs.mux, sts.Token, http.MethodPost, "/api/quiz/skip", string(sk1Pl))
	if sc1 != 200 || sk1["concept_id"] != "arith.add.single" || sk1["questions_total"] != float64(2) {
		t.Fatalf("skip under break leaked subtraction or kept stale total: %d %s", sc1, sk1Raw)
	}
	sk2Pl, _ := json.Marshal(map[string]any{"session_id": qsStart["session_id"], "work_id": sk1["work_id"]})
	sc2, sk2, sk2Raw := vcHTTP(t, hs.mux, sts.Token, http.MethodPost, "/api/quiz/skip", string(sk2Pl))
	if sc2 != 200 || sk2["done"] != true {
		t.Fatalf("second skip under break should close cleanly: %d %s", sc2, sk2Raw)
	}
	assertSubCooldownAndZeroSubQuiz(t, hs, sts)
}

func testF8MidQuizDisplayedBreakBlocksStaleSubmitAndExitsCleanly(t *testing.T) {
	// Verify correct, wrong and dont_know stale submissions on a displayed cooled subtraction item.
	for _, tc := range []struct {
		name     string
		wrong    bool
		dontKnow bool
	}{
		{name: "R1bDispRight"},
		{name: "R1bDispWrong", wrong: true},
		{name: "R1bDispDontKnow", dontKnow: true},
	} {
		h, st, _ := setupR1bMixedQuizGuest(t, tc.name)
		qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
		if qc != 200 {
			h.db.Close()
			t.Fatalf("%s start failed (%d): %s", tc.name, qc, qRaw)
		}
		qsid, _ := qStart["session_id"].(string)
		ans1, _ := vc2x2PureSolve("arith.add.single", qStart["question"].(string))
		pl1, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": "arith.add.single", "work_id": qStart["work_id"],
			"answer": ans1, "elapsed": 4.0,
		})
		ac1, resp1, araw1 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl1))
		if ac1 != 200 || resp1["concept_id"] != "arith.sub.single" {
			h.db.Close()
			t.Fatalf("%s expected question 2 subtraction, got %d: %s", tc.name, ac1, araw1)
		}
		subQ, _ := resp1["question"].(string)
		subWorkID, _ := resp1["work_id"].(string)

		triggerR1bSubCooldown(t, h, st.Token, tc.name)

		subAns, _ := vc2x2PureSolve("arith.sub.single", subQ)
		if tc.wrong {
			subAns = "999"
		}
		if tc.dontKnow {
			subAns = ""
		}
		plSub, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": "arith.sub.single", "work_id": subWorkID,
			"answer": subAns, "dont_know": tc.dontKnow, "elapsed": 4.0,
		})
		scSub, bodySub, rawSub := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(plSub))
		if scSub != http.StatusConflict || bodySub["code"] != "FAMILY_COOLDOWN" || bodySub["cooldown_active"] != true {
			h.db.Close()
			t.Fatalf("%s expected 409 FAMILY_COOLDOWN on stale displayed submit, got %d: %s", tc.name, scSub, rawSub)
		}
		assertSubCooldownAndZeroSubQuiz(t, h, st)

		// Resuming lands on the remaining healthy addition slot and finishes cleanly.
		rc, resNext, rraw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", fmt.Sprintf(`{"resume_session_id":%q}`, qsid))
		if rc != 200 || resNext["concept_id"] != "arith.add.single" {
			h.db.Close()
			t.Fatalf("%s expected resume to land on remaining addition slot, got %d: %s", tc.name, rc, rraw)
		}
		ans2, _ := vc2x2PureSolve("arith.add.single", resNext["question"].(string))
		pl2, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": "arith.add.single", "work_id": resNext["work_id"],
			"answer": ans2, "elapsed": 4.0,
		})
		ac2, resp2, araw2 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl2))
		if ac2 != 200 || resp2["done"] != true {
			h.db.Close()
			t.Fatalf("%s expected final healthy addition to finish cleanly, got %d: %s", tc.name, ac2, araw2)
		}
		assertSubCooldownAndZeroSubQuiz(t, h, st)
		h.db.Close()
	}
}

func testF8MidQuizDisplayedBreakClosesCleanlyWhenEmpty(t *testing.T) {
	// Subtraction is the ONLY remaining slot when break starts: verify both stale-submit
	// close (409 -> 410 exit) and reload-to-done (200 done=true with preserved 2/2 counts).
	for _, reloadFirst := range []bool{false, true} {
		label := "R1bEmptySubmit"
		if reloadFirst {
			label = "R1bEmptyReload"
		}
		h, st, _ := setupR1bMixedQuizGuest(t, label)
		qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
		if qc != 200 {
			h.db.Close()
			t.Fatalf("%s start failed (%d): %s", label, qc, qRaw)
		}
		qsid, _ := qStart["session_id"].(string)
		cid, _ := qStart["concept_id"].(string)
		qq, _ := qStart["question"].(string)
		wid, _ := qStart["work_id"].(string)
		for step := 0; step < 3; step++ {
			if cid == "arith.add.single" {
				ans, _ := vc2x2PureSolve(cid, qq)
				pl, _ := json.Marshal(map[string]any{
					"session_id": qsid, "concept_id": cid, "work_id": wid, "answer": ans, "elapsed": 4.0,
				})
				ac, resp, araw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl))
				if ac != 200 {
					h.db.Close()
					t.Fatalf("%s step %d add failed (%d): %s", label, step, ac, araw)
				}
				cid, _ = resp["concept_id"].(string)
				qq, _ = resp["question"].(string)
				wid, _ = resp["work_id"].(string)
			} else {
				pl, _ := json.Marshal(map[string]any{"session_id": qsid, "work_id": wid})
				sc, resp, sraw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/skip", string(pl))
				if sc != 200 {
					h.db.Close()
					t.Fatalf("%s step %d skip failed (%d): %s", label, step, sc, sraw)
				}
				cid, _ = resp["concept_id"].(string)
				qq, _ = resp["question"].(string)
				wid, _ = resp["work_id"].(string)
			}
		}
		if cid != "arith.sub.single" {
			h.db.Close()
			t.Fatalf("%s expected final slot to be subtraction, got %s", label, cid)
		}
		triggerR1bSubCooldown(t, h, st.Token, label)

		if reloadFirst {
			rc, body, rraw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session?resume=1", `{}`)
			if rc != 200 || body["done"] != true || body["answered"] != float64(2) || body["correct_count"] != float64(2) {
				h.db.Close()
				t.Fatalf("%s expected 200 done=true preserving 2/2 prior answers, got %d: %s", label, rc, rraw)
			}
		} else {
			subAns, _ := vc2x2PureSolve("arith.sub.single", qq)
			plSub, _ := json.Marshal(map[string]any{
				"session_id": qsid, "concept_id": "arith.sub.single", "work_id": wid, "answer": subAns, "elapsed": 4.0,
			})
			scSub, bodySub, rawSub := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(plSub))
			if scSub != http.StatusConflict || bodySub["code"] != "FAMILY_COOLDOWN" {
				h.db.Close()
				t.Fatalf("%s expected 409 FAMILY_COOLDOWN, got %d: %s", label, scSub, rawSub)
			}
			rc, _, rraw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", fmt.Sprintf(`{"resume_session_id":%q}`, qsid))
			if rc != http.StatusGone {
				h.db.Close()
				t.Fatalf("%s expected 410 clean exit after empty quiz closed, got %d: %s", label, rc, rraw)
			}
		}
		assertSubCooldownAndZeroSubQuiz(t, h, st)
		h.db.Close()
	}
}

func testF8MidQuizCommittedReplayAndFlagOffControl(t *testing.T) {
	// 1. Live HTTP replay of a committed subtraction answer during a later break:
	// commit subtraction #2, restore the pre-advance bookmark (simulating lost reply right
	// after SQLite commit), activate break, retry POST /api/quiz/answer with same work_id ->
	// must replay HTTP 200 with correct=true, zero duplicate rows, cooldown intact and next=add.
	h, st, dbPath := setupR1bMixedQuizGuest(t, "R1bReplay")
	qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 {
		h.db.Close()
		t.Fatalf("replay start failed (%d): %s", qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	ans1, _ := vc2x2PureSolve("arith.add.single", qStart["question"].(string))
	pl1, _ := json.Marshal(map[string]any{
		"session_id": qsid, "concept_id": "arith.add.single", "work_id": qStart["work_id"], "answer": ans1, "elapsed": 4.0,
	})
	ac1, resp1, araw1 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl1))
	if ac1 != 200 || resp1["concept_id"] != "arith.sub.single" {
		h.db.Close()
		t.Fatalf("expected subtraction on item 2, got %d: %s", ac1, araw1)
	}
	preCommitBM, preExp, found, err := h.db.GetServerSession(storage.QuizBookmark, st.ID)
	if err != nil || !found {
		h.db.Close()
		t.Fatalf("missing pre-commit bookmark: found=%v err=%v", found, err)
	}
	subWorkID, _ := resp1["work_id"].(string)
	subAns, _ := vc2x2PureSolve("arith.sub.single", resp1["question"].(string))
	plSub, _ := json.Marshal(map[string]any{
		"session_id": qsid, "concept_id": "arith.sub.single", "work_id": subWorkID, "answer": subAns, "elapsed": 4.0,
	})
	if ac2, _, araw2 := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(plSub)); ac2 != 200 {
		h.db.Close()
		t.Fatalf("pre-break subtraction commit failed (%d): %s", ac2, araw2)
	}
	// Restore pre-commit bookmark into memory (lost reply before bookmark update), then start break.
	preSess, err := h.app.decodeQuizBookmark(st.ID, preCommitBM)
	if err != nil {
		h.db.Close()
		t.Fatalf("decode pre-commit bookmark: %v", err)
	}
	if err := h.db.UpsertServerSession(storage.QuizBookmark, st.ID, preCommitBM, preExp); err != nil {
		h.db.Close()
		t.Fatal(err)
	}
	h.app.mu.Lock()
	h.app.quizSessions[preSess.ID] = preSess
	h.app.mu.Unlock()
	triggerR1bSubCooldown(t, h, st.Token, "replay")

	attsBefore, _ := h.db.GetAttemptsForStudent(st.ID)
	repCode, repBody, repRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(plSub))
	if repCode != 200 || repBody["correct"] != true || repBody["concept_id"] != "arith.add.single" {
		h.db.Close()
		t.Fatalf("committed replay failed or corrupted verdict: %d %s", repCode, repRaw)
	}
	attsAfter, _ := h.db.GetAttemptsForStudent(st.ID)
	if len(attsAfter) != len(attsBefore) {
		h.db.Close()
		t.Fatalf("committed replay duplicated attempt rows: before=%d after=%d", len(attsBefore), len(attsAfter))
	}
	rcReady, readyBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/arith.sub.single/readiness", "")
	if rcReady != 200 || readyBody["cooldown_active"] != true {
		h.db.Close()
		t.Fatalf("committed replay cleared cooldown_active: %v", readyBody)
	}
	h.db.Close()
	assertR1bRestartRecoveryAndFlagOff(t, dbPath, st)
}

func assertR1bRestartRecoveryAndFlagOff(t *testing.T, dbPath string, st restartIdentity) {
	t.Helper()
	// 2. Restart recovery (recoverQuizAnswer) when pruning empties the tail after a committed answer.
	hr, str, rDB := setupR1bMixedQuizGuest(t, "R1bRecover")
	_, rsStart, _ := vcHTTP(t, hr.mux, str.Token, http.MethodPost, "/api/quiz/session", `{}`)
	rsid := rsStart["session_id"].(string)
	ansR1, _ := vc2x2PureSolve("arith.add.single", rsStart["question"].(string))
	pR1, _ := json.Marshal(map[string]any{"session_id": rsid, "concept_id": "arith.add.single", "work_id": rsStart["work_id"], "answer": ansR1, "elapsed": 4.0})
	_, r1, _ := vcHTTP(t, hr.mux, str.Token, http.MethodPost, "/api/quiz/answer", string(pR1))
	pSk, _ := json.Marshal(map[string]any{"session_id": rsid, "work_id": r1["work_id"]})
	_, r2, _ := vcHTTP(t, hr.mux, str.Token, http.MethodPost, "/api/quiz/skip", string(pSk))
	// r2 is add #3 with ONLY sub #4 behind it. Capture bookmark before committing add #3.
	bmBeforeFinalAdd, bmExp, _, _ := hr.db.GetServerSession(storage.QuizBookmark, str.ID)
	ansR3, _ := vc2x2PureSolve("arith.add.single", r2["question"].(string))
	pR3, _ := json.Marshal(map[string]any{"session_id": rsid, "concept_id": "arith.add.single", "work_id": r2["work_id"], "answer": ansR3, "elapsed": 4.0})
	if ac, _, araw := vcHTTP(t, hr.mux, str.Token, http.MethodPost, "/api/quiz/answer", string(pR3)); ac != 200 {
		hr.db.Close()
		t.Fatalf("add #3 commit failed (%d): %s", ac, araw)
	}
	if err := hr.db.UpsertServerSession(storage.QuizBookmark, str.ID, bmBeforeFinalAdd, bmExp); err != nil {
		hr.db.Close()
		t.Fatal(err)
	}
	triggerR1bSubCooldown(t, hr, str.Token, "recover")
	hr.db.Close()

	hr2 := openF8Host(t, rDB, true)
	// loadFamilyQuiz runs recoverQuizAnswer -> prunes cooled sub #4 -> closes bookmark cleanly!
	if recSess, recErr := hr2.app.loadFamilyQuiz(str.ID); recErr != nil || recSess != nil {
		hr2.db.Close()
		t.Fatalf("recoverQuizAnswer should close pruned empty tail cleanly (sess=%v err=%v)", recSess, recErr)
	}
	if _, _, stillOpen, _ := hr2.db.GetServerSession(storage.QuizBookmark, str.ID); stillOpen {
		hr2.db.Close()
		t.Fatalf("recoverQuizAnswer left QuizBookmark open after pruning empty tail")
	}
	assertSubCooldownAndZeroSubQuiz(t, hr2, str)
	hr2.db.Close()

	// 3. Flag-OFF control: MATHUA_GRADE4=0 must not prune or block quiz answers.
	hOff := openF8Host(t, dbPath, false)
	defer hOff.db.Close()
	if err := hOff.db.AwardXP(st.ID, 60, "study", "f8-flagoff-xp"); err != nil {
		t.Fatal(err)
	}
	qcOff, qOff, qOffRaw := vcHTTP(t, hOff.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qcOff != 200 {
		t.Fatalf("MATHUA_GRADE4=0 quiz start failed (%d): %s", qcOff, qOffRaw)
	}
	offCID, _ := qOff["concept_id"].(string)
	offQ, _ := qOff["question"].(string)
	offAns, _ := vc2x2PureSolve(offCID, offQ)
	plOff, _ := json.Marshal(map[string]any{
		"session_id": qOff["session_id"], "concept_id": offCID, "answer": offAns, "elapsed": 4.0,
	})
	if acOff, _, arawOff := vcHTTP(t, hOff.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(plOff)); acOff != 200 {
		t.Fatalf("MATHUA_GRADE4=0 quiz answer unexpectedly blocked (%d): %s", acOff, arawOff)
	}
}
