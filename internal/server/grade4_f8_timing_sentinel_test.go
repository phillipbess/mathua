package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/generator/prealgebra"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func openF8Host(t *testing.T, dbPath string, grade4 bool) *restartHost {
	t.Helper()
	d, planner := cachedGrade4Graph(t)
	if grade4 {
		t.Setenv("MATHUA_GRADE4", "1")
	} else {
		t.Setenv("MATHUA_GRADE4", "0")
	}
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	fractions.Register(reg)
	geometry.Register(reg)
	prealgebra.Register(reg)
	statistics.Register(reg)
	reg.SetGrade4(grade4)
	loader := cachedRepoLessons(t)
	db, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(db, d, reg, loader, planner), db, auth.New(db))
	s.writeLimiter = newRateLimiter(100000, 100000, time.Second, "")
	mux := http.NewServeMux()
	s.Register(mux)
	return &restartHost{db: db, app: s, mux: mux}
}

func completeF8Placement(t *testing.T, h *restartHost, token, goalsJSON string) {
	t.Helper()
	sc, dStart, raw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic", goalsJSON)
	if sc != 200 {
		t.Fatalf("diagnostic start failed (%d): %s", sc, raw)
	}
	dsid, _ := dStart["session_id"].(string)
	cid, _ := dStart["concept_id"].(string)
	wid, _ := dStart["work_id"].(string)
	for i := 0; i < 40 && cid != ""; i++ {
		pl, _ := json.Marshal(map[string]any{"session_id": dsid, "concept_id": cid, "work_id": wid, "answer": "999999", "elapsed": 4.0})
		ac, resp, araw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic/answer", string(pl))
		if ac != 200 {
			t.Fatalf("diagnostic answer failed (%d): %s", ac, araw)
		}
		if done, _ := resp["done"].(bool); done {
			break
		}
		cid, _ = resp["concept_id"].(string)
		wid, _ = resp["work_id"].(string)
	}
	if pc, _, praw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid)); pc != 200 {
		t.Fatalf("goal plan failed (%d): %s", pc, praw)
	}
}

func submitF8Study(t *testing.T, h *restartHost, token, conceptID, subID string, seed int, correct bool) (int, map[string]any) {
	t.Helper()
	url := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&seed=%d", conceptID, seed)
	gc, pr, graw := vcHTTP(t, h.mux, token, http.MethodGet, url, "")
	if gc != 200 {
		return gc, pr
	}
	qs, _ := pr["questions"].([]any)
	if len(qs) == 0 {
		t.Fatalf("no practice questions for %s: %s", conceptID, graw)
	}
	qq := qs[0].(map[string]any)["question"].(string)
	ans := "999999"
	if correct {
		ans, _ = vc2x2PureSolve(conceptID, qq)
	}
	pl, _ := json.Marshal(map[string]any{
		"concept_id": conceptID, "answer": ans, "question": qq,
		"elapsed": 4.0, "submission_id": subID, "kp_ordinal": 1,
	})
	sc, resp, _ := vcHTTP(t, h.mux, token, http.MethodPost, "/api/study/answer", string(pl))
	return sc, resp
}

func runStruggle40PracticeRound(
	t *testing.T,
	h *restartHost,
	token, conceptID, subPrefix string,
	seedBase int,
) (items, hits int) {
	t.Helper()
	for step := 0; step < 5; step++ {
		url := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&seed=%d", conceptID, seedBase+step)
		_, pr, _ := vcHTTP(t, h.mux, token, http.MethodGet, url, "")
		qs, _ := pr["questions"].([]any)
		if len(qs) == 0 {
			break
		}
		qq := qs[0].(map[string]any)["question"].(string)
		ans := "999999"
		if step >= 3 {
			ans, _ = vc2x2PureSolve(conceptID, qq)
		}
		pl, _ := json.Marshal(map[string]any{
			"concept_id": conceptID, "answer": ans, "question": qq,
			"elapsed": 5.0, "submission_id": fmt.Sprintf("%s-s%d", subPrefix, step), "kp_ordinal": 1,
		})
		sc, resp, sr := vcHTTP(t, h.mux, token, http.MethodPost, "/api/study/answer", string(pl))
		if sc != 200 {
			t.Fatalf("study failed (%d): %s", sc, sr)
		}
		items++
		if ok, _ := resp["correct"].(bool); ok {
			hits++
		}
		if cooled, _ := resp["cooldown_active"].(bool); cooled {
			break
		}
	}
	return items, hits
}

type f8RecoveryEpisode struct {
	conceptID string
	day       int
	seq       int
}

type f8CheckEvent struct {
	conceptID string
	day       int
	seq       int
}

type struggle40State struct {
	seq                     int
	practiceTotal           int
	practiceCorrect         int
	firstCheckDay           int
	firstCheckXP            int
	quizDays                map[int]int
	forcedOneIndMiss        bool
	missedIndConcept        string
	missedIndDay            int
	repairedAfterIndMiss    bool
	repairDay               int
	recheckedAfterRepairDay int
	recoveries              []f8RecoveryEpisode
	checks                  []f8CheckEvent
	checkedAny              map[string]bool
}

func (s *struggle40State) nextSeq() int {
	s.seq++
	return s.seq
}

func (s *struggle40State) recordCheck(conceptID string, day int) {
	s.checks = append(s.checks, f8CheckEvent{conceptID: conceptID, day: day, seq: s.nextSeq()})
	s.checkedAny[conceptID] = true
	if s.repairedAfterIndMiss && conceptID == s.missedIndConcept && day >= s.repairDay && s.recheckedAfterRepairDay == 0 {
		s.recheckedAfterRepairDay = day
	}
}

func (s *struggle40State) runQuizTask(t *testing.T, h *restartHost, st restartIdentity, day int) int {
	t.Helper()
	if s.firstCheckDay == 0 {
		s.firstCheckDay = day
		s.firstCheckXP, _ = h.app.eng.QuizXPSince(st.ID)
	}
	s.quizDays[day]++
	qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 {
		t.Fatalf("day %d quiz open failed (%d): %s", day, qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	qcid, _ := qStart["concept_id"].(string)
	qq, _ := qStart["question"].(string)
	qwid, _ := qStart["work_id"].(string)
	items := 0
	for item := 0; item < 6 && qcid != ""; item++ {
		ans, _ := vc2x2PureSolve(qcid, qq)
		if !s.forcedOneIndMiss {
			s.forcedOneIndMiss = true
			s.missedIndConcept = qcid
			s.missedIndDay = day
			ans = "999999"
		} else if qcid == s.missedIndConcept && day == s.missedIndDay {
			ans = "999999"
		}
		pl, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": qcid, "work_id": qwid,
			"answer": ans, "elapsed": 5.0,
		})
		ac, resp, araw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl))
		if ac != 200 {
			t.Fatalf("day %d quiz answer failed (%d): %s", day, ac, araw)
		}
		items++
		s.recordCheck(qcid, day)
		if done, _ := resp["done"].(bool); done {
			break
		}
		qcid, _ = resp["concept_id"].(string)
		qq, _ = resp["question"].(string)
		qwid, _ = resp["work_id"].(string)
	}
	if s.forcedOneIndMiss && !s.repairedAfterIndMiss && s.missedIndConcept != "" && day == s.missedIndDay {
		n, hits := runStruggle40PracticeRound(t, h, st.Token, s.missedIndConcept, fmt.Sprintf("s40-rep-d%d", day), 7000)
		items += n
		s.practiceTotal += n
		s.practiceCorrect += hits
		if hits >= 2 {
			s.repairedAfterIndMiss = true
			s.repairDay = day
			s.recoveries = append(s.recoveries, f8RecoveryEpisode{conceptID: s.missedIndConcept, day: day, seq: s.nextSeq()})
		}
	}
	return items
}

func (s *struggle40State) runReviewTask(t *testing.T, h *restartHost, token string, day int) int {
	t.Helper()
	rc, rStart, rraw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/reviews/session", `{}`)
	if rc != 200 {
		t.Fatalf("day %d review open failed (%d): %s", day, rc, rraw)
	}
	rsid, _ := rStart["session_id"].(string)
	qObj, _ := rStart["question"].(map[string]any)
	items := 0
	for item := 0; item < 6 && qObj != nil; item++ {
		rcid, _ := qObj["concept_id"].(string)
		rq, _ := qObj["question"].(string)
		attID, _ := qObj["attempt_id"].(string)
		ans, _ := vc2x2PureSolve(rcid, rq)
		pl, _ := json.Marshal(map[string]any{"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0})
		ac, resp, araw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/reviews/answer", string(pl))
		if ac != 200 {
			t.Fatalf("day %d review answer failed (%d): %s", day, ac, araw)
		}
		items++
		s.recordCheck(rcid, day)
		qObj, _ = resp["next_question"].(map[string]any)
	}
	return items
}

func TestGrade4F8LiveTimingAndPersistentDifficultySentinel(t *testing.T) {
	t.Run("interleaving_preserves_overdue_slots_4_and_5", testF8InterleavingOverdueSlots)
	t.Run("scores_next_and_quiz_session_agree_with_flag_off_control", testF8ScoresNextAndQuizParity)
	t.Run("mixed_quiz_excludes_cooled_daily_and_prolonged_skills_until_expiry", testF8MixedQuizCooldownExclusion)
	t.Run("mid_quiz_queued_break_prunes_and_finishes", testF8MidQuizQueuedBreakPrunesAndFinishes)
	t.Run("mid_quiz_no_reload_and_skip_under_break", testF8MidQuizNoReloadQueuedAndSkip)
	t.Run("mid_quiz_displayed_break_blocks_stale_submit", testF8MidQuizDisplayedBreakBlocksStaleSubmitAndExitsCleanly)
	t.Run("mid_quiz_displayed_break_closes_cleanly_when_empty", testF8MidQuizDisplayedBreakClosesCleanlyWhenEmpty)
	t.Run("mid_quiz_committed_replay_and_flag_off_control", testF8MidQuizCommittedReplayAndFlagOffControl)
	t.Run("post_mastery_recovery_opens_quiz_and_clears_after_check", testF8PostMasteryRecoveryOpensQuiz)
	t.Run("fifth_profile_persistent_40pct_accuracy_without_lantern", testF8FifthProfilePersistent40Pct)
}

func testF8InterleavingOverdueSlots(t *testing.T) {
	mk := func(id string) *concepts.Concept { return &concepts.Concept{ID: id} }
	picked := []*concepts.Concept{mk("c0"), mk("c1"), mk("c2"), mk("c3"), mk("c4")}

	// 0 overdue: keeps [c0, c1, c2, c0, c1] so top skills get 2 confirming checks.
	def := grade4InterleaveQuizConceptsWithOverdue(picked, nil)
	if len(def) != 5 || def[0].ID != "c0" || def[3].ID != "c0" || def[4].ID != "c1" {
		t.Fatalf("default interleaving drifted: %v", def)
	}

	// 4 overdue: preserves all 4 overdue concepts plus 1 confirming check [c0, c1, c2, c3, c0].
	over4 := map[string]bool{"c0": true, "c1": true, "c2": true, "c3": true}
	got4 := grade4InterleaveQuizConceptsWithOverdue(picked, over4)
	if len(got4) != 5 || got4[0].ID != "c0" || got4[1].ID != "c1" || got4[2].ID != "c2" || got4[3].ID != "c3" || got4[4].ID != "c0" {
		t.Fatalf("4-overdue interleaving dropped an overdue topic: %v", got4)
	}

	// 5 overdue: preserves all 5 distinct overdue concepts [c0, c1, c2, c3, c4].
	over5 := map[string]bool{"c0": true, "c1": true, "c2": true, "c3": true, "c4": true}
	got5 := grade4InterleaveQuizConceptsWithOverdue(picked, over5)
	if len(got5) != 5 || got5[3].ID != "c3" || got5[4].ID != "c4" {
		t.Fatalf("5-overdue interleaving dropped slots 4 or 5: %v", got5)
	}

	// Lantern single-slot preservation alongside 4 overdue concepts.
	withLantern := []*concepts.Concept{mk("c0"), mk("c1"), mk("c2"), mk("c3"), mk(quiz.LanternConcept)}
	gotL := grade4InterleaveQuizConceptsWithOverdue(withLantern, over4)
	lanternCount := 0
	for _, c := range gotL {
		if c.ID == quiz.LanternConcept {
			lanternCount++
		}
	}
	if len(gotL) != 5 || lanternCount > 1 || gotL[3].ID != "c3" {
		t.Fatalf("expected Lantern single-slot and 4 overdue concepts preserved, got %v", gotL)
	}
}

func testF8ScoresNextAndQuizParity(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_agree.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)

	c, b, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"F8Agree"}`)
	if c != 200 {
		t.Fatalf("guest failed (%d): %s", c, raw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.mult.double","arith.sub.zeros"]}`)

	// Day 1: miss then recover (2 right) on arith.add.single (far below 50 XP).
	for step := 0; step < 3; step++ {
		_, pr, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, fmt.Sprintf("/api/lessons/arith.add.single/practice?count=1&kp_ordinal=1&seed=%d", 900+step), "")
		qq := pr["questions"].([]any)[0].(map[string]any)["question"].(string)
		ans := "999"
		if step >= 1 {
			ans, _ = vc2x2PureSolve("arith.add.single", qq)
		}
		pl, _ := json.Marshal(map[string]any{
			"concept_id": "arith.add.single", "answer": ans, "question": qq,
			"elapsed": 4.0, "submission_id": fmt.Sprintf("f8a-d1-%d", step), "kp_ordinal": 1,
		})
		if sc, _, sr := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(pl)); sc != 200 {
			t.Fatalf("study answer failed (%d): %s", sc, sr)
		}
	}
	// Guided practice alone must never earn independent credit.
	atts, _ := h.db.GetAttemptsForStudent(st.ID)
	for _, a := range atts {
		if a.ConceptID == "arith.add.single" && (a.Source == engine.TaskQuiz || a.Source == engine.TaskReview) {
			t.Fatalf("guided practice must not create independent quiz/review credit: %+v", a)
		}
	}

	// Day 2: another active day on a second skill (bucketResume candidate too).
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	_, pr2, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/arith.sub.single/practice?count=1&kp_ordinal=1&seed=910", "")
	qq2 := pr2["questions"].([]any)[0].(map[string]any)["question"].(string)
	ans2, _ := vc2x2PureSolve("arith.sub.single", qq2)
	pl2, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "answer": ans2, "question": qq2,
		"elapsed": 4.0, "submission_id": "f8a-d2-0", "kp_ordinal": 1,
	})
	if sc, _, sr := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(pl2)); sc != 200 {
		t.Fatalf("day 2 study answer failed (%d): %s", sc, sr)
	}

	// Day 3 (2 subsequent active days after Day 1 recovery, XP << 50):
	shiftHouseholdDays(t, dbPath, 24*time.Hour)

	// Flag-OFF check on the exact same durable DB must keep QuizDue=false and return 409.
	h.db.Close()
	hOff := openF8Host(t, dbPath, false)
	_, scOff, _ := vcHTTP(t, hOff.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOff["quiz_due"] == true {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 must keep quiz_due=false below 50 XP, got %v", scOff)
	}
	if qCode, _, qRaw := vcHTTP(t, hOff.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`); qCode != http.StatusConflict {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 expected 409 below 50 XP, got %d: %s", qCode, qRaw)
	}
	hOff.db.Close()

	// Flag-ON check: /api/scores, /api/next and POST /api/quiz/session must all agree.
	hOn := openF8Host(t, dbPath, true)
	defer hOn.db.Close()
	_, scOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOn["quiz_due"] != true {
		t.Fatalf("MATHUA_GRADE4=1 expected /api/scores quiz_due=true at 2-day recovery deadline, got %v", scOn)
	}
	_, nextOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/next", "")
	prim, _ := nextOn["primary"].(map[string]any)
	if prim == nil || prim["kind"] != "mastery_check" {
		t.Fatalf("MATHUA_GRADE4=1 expected /api/next primary=mastery_check ahead of bucketResume, got %+v", prim)
	}
	qCode, qStart, qRaw := vcHTTP(t, hOn.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qCode != 200 || qStart["concept_id"] != "arith.add.single" {
		t.Fatalf("expected 200 quiz starting with recovered arith.add.single, got %d: %s", qCode, qRaw)
	}
}

func completeF8QuizRecordingConcepts(t *testing.T, h *restartHost, token string) []string {
	t.Helper()
	qc, qStart, qRaw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 {
		t.Fatalf("quiz open failed (%d): %s", qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	qcid, _ := qStart["concept_id"].(string)
	qq, _ := qStart["question"].(string)
	qwid, _ := qStart["work_id"].(string)
	var served []string
	for item := 0; item < 6 && qcid != ""; item++ {
		served = append(served, qcid)
		ans, _ := vc2x2PureSolve(qcid, qq)
		pl, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": qcid, "work_id": qwid, "answer": ans, "elapsed": 4.0,
		})
		ac, resp, araw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/quiz/answer", string(pl))
		if ac != 200 {
			t.Fatalf("quiz answer %d failed (%d): %s", item, ac, araw)
		}
		if done, _ := resp["done"].(bool); done {
			break
		}
		qcid, _ = resp["concept_id"].(string)
		qq, _ = resp["question"].(string)
		qwid, _ = resp["work_id"].(string)
	}
	return served
}

func testF8MixedQuizCooldownExclusion(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_r1_cooldown.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)
	defer h.db.Close()

	gc, b, graw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"F8Cooldown"}`)
	if gc != 200 {
		t.Fatalf("guest failed (%d): %s", gc, graw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.mult.double","arith.sub.zeros"]}`)

	// Day 1: addition miss + 2 right (recovered).
	for step := 0; step < 3; step++ {
		if sc, _ := submitF8Study(t, h, st.Token, "arith.add.single", fmt.Sprintf("r1-add-%d", step), 920+step, step >= 1); sc != 200 {
			t.Fatalf("day 1 addition step %d failed (%d)", step, sc)
		}
	}
	// Day 2: subtraction 1 right + place.tens 1 right (healthy filler).
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	if sc, _ := submitF8Study(t, h, st.Token, "arith.sub.single", "r1-sub-d2", 930, true); sc != 200 {
		t.Fatalf("day 2 subtraction failed (%d)", sc)
	}
	if sc, _ := submitF8Study(t, h, st.Token, "arith.place.tens", "r1-tens-d2", 931, true); sc != 200 {
		t.Fatalf("day 2 place.tens failed (%d)", sc)
	}
	// Day 3: subtraction misses 4 times -> daily cooldown active (409 FAMILY_COOLDOWN on practice).
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	for step := 0; step < 4; step++ {
		if sc, _ := submitF8Study(t, h, st.Token, "arith.sub.single", fmt.Sprintf("r1-sub-d3-%d", step), 940+step, false); sc != 200 {
			t.Fatalf("day 3 subtraction miss %d failed (%d)", step, sc)
		}
	}
	if sc, _ := submitF8Study(t, h, st.Token, "arith.sub.single", "r1-sub-d3-blocked", 949, false); sc != http.StatusConflict {
		t.Fatalf("expected 409 FAMILY_COOLDOWN on 5th subtraction attempt, got %d", sc)
	}

	// Open due addition quiz: must serve addition and healthy filler, zero cooled subtraction.
	served := completeF8QuizRecordingConcepts(t, h, st.Token)
	sawAdd, sawTens, sawSub := false, false, false
	for _, cid := range served {
		switch cid {
		case "arith.add.single":
			sawAdd = true
		case "arith.place.tens":
			sawTens = true
		case "arith.sub.single":
			sawSub = true
		}
	}
	if !sawAdd || !sawTens || sawSub {
		t.Fatalf("daily break mixed quiz membership wrong: served=%v (want add+tens, zero sub)", served)
	}
	atts, _ := h.db.GetAttemptsForStudent(st.ID)
	for _, a := range atts {
		if a.ConceptID == "arith.sub.single" && a.Source == engine.TaskQuiz {
			t.Fatalf("SQLite recorded quiz attempt for cooled subtraction: %+v", a)
		}
	}

	// Prolonged break (8 misses across 2 days): add 4 more misses on Day 4, then advance to Day 5
	// (daily break expired, 7-day stall break still active) -> subtraction still excluded.
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	for step := 0; step < 4; step++ {
		if sc, _ := submitF8Study(t, h, st.Token, "arith.sub.single", fmt.Sprintf("r1-sub-d4-%d", step), 960+step, false); sc != 200 {
			t.Fatalf("day 4 subtraction miss %d failed (%d)", step, sc)
		}
	}
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	pickedStall, err := h.app.eng.PickQuizConcepts(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range pickedStall {
		if c.ID == "arith.sub.single" {
			t.Fatalf("prolonged stall break leaked cooled subtraction into PickQuizConcepts: %v", pickedStall)
		}
	}
	// Shift 7 days past last miss -> stall break expires and subtraction returns cleanly.
	shiftHouseholdDays(t, dbPath, 7*24*time.Hour)
	pickedAfter, err := h.app.eng.PickQuizConcepts(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	returned := false
	for _, c := range pickedAfter {
		if c.ID == "arith.sub.single" {
			returned = true
		}
	}
	if !returned {
		t.Fatalf("expected subtraction to return to quiz pool after stall expiry, got %v", pickedAfter)
	}
}

func testF8PostMasteryRecoveryOpensQuiz(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_r2_mastered.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)

	gc, b, graw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"F8PostMastery"}`)
	if gc != 200 {
		t.Fatalf("guest failed (%d): %s", gc, graw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	sess, err := h.db.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	futureReview := now.Add(28 * 24 * time.Hour)
	for _, cid := range []string{"arith.place.tens", "arith.place.hundreds", "arith.place.thousands"} {
		last := now.AddDate(0, 0, -2)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: cid, Status: "MASTERED",
			Attempts: 9, Streak: 4, WeaknessScore: 0.05,
			LastAttempted: &last, NextReviewDue: &futureReview,
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Exact R2 9-attempt sequence for arith.place.thousands + 1 intervening active day on add.single.
	rows := []struct {
		cid     string
		source  string
		correct bool
		dayOff  int
		q       string
	}{
		{"arith.place.thousands", engine.TaskReview, true, -10, "What is the value of the digit 6 in 6,412?"},
		{"arith.place.thousands", engine.TaskReview, true, -6, "What is the value of the digit 4 in 3,412?"},
		{"arith.place.thousands", engine.TaskQuiz, true, -6, "What is the value of the digit 8 in 8,215?"},
		{"arith.place.thousands", engine.TaskQuiz, false, -6, "What is the value of the digit 7 in 5,742?"},
		{"arith.place.thousands", "practice", false, -2, "What is the value of the digit 5 in 5,193?"},
		{"arith.place.thousands", "practice", true, -2, "What is the value of the digit 3 in 3,841?"},
		{"arith.place.thousands", "practice", true, -2, "What is the value of the digit 9 in 2,941?"},
		{"arith.place.thousands", "practice", true, -2, "What is the value of the digit 2 in 7,281?"},
		{"arith.place.thousands", "practice", true, -2, "What is the value of the digit 6 in 1,682?"},
		{"arith.add.single", "practice", true, -1, "3 + 4 = ?"},
	}
	for _, r := range rows {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: st.ID, ConceptID: r.cid, Source: r.source,
			Correct: r.correct, Question: r.q, Answer: "1", Expected: "1",
			Timestamp: now.AddDate(0, 0, r.dayOff),
		}); err != nil {
			t.Fatal(err)
		}
	}
	h.db.Close()

	// Flag-OFF control: strict 50 XP gate keeps quiz_due=false and POST /api/quiz/session=409.
	hOff := openF8Host(t, dbPath, false)
	_, scOff, _ := vcHTTP(t, hOff.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOff["quiz_due"] == true {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 must keep quiz_due=false on MASTERED skill, got %v", scOff)
	}
	if qc, _, qraw := vcHTTP(t, hOff.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`); qc != http.StatusConflict {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 expected 409, got %d: %s", qc, qraw)
	}
	hOff.db.Close()

	// Flag-ON: /api/scores, /api/next and POST /api/quiz/session must open on arith.place.thousands,
	// and a qualifying independent pass must clear the recovery obligation.
	hOn := openF8Host(t, dbPath, true)
	defer hOn.db.Close()
	_, scOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOn["quiz_due"] != true {
		t.Fatalf("MATHUA_GRADE4=1 expected quiz_due=true for post-mastery recovered skill, got %v", scOn)
	}
	_, nextOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/next", "")
	prim, _ := nextOn["primary"].(map[string]any)
	if prim == nil || prim["kind"] != "mastery_check" {
		t.Fatalf("MATHUA_GRADE4=1 expected /api/next primary=mastery_check, got %+v", prim)
	}
	served := completeF8QuizRecordingConcepts(t, hOn, st.Token)
	if len(served) == 0 || served[0] != "arith.place.thousands" {
		t.Fatalf("expected quiz to open on arith.place.thousands, got %v", served)
	}
	if overdue := hOn.app.eng.Grade4OverdueQuizConcepts(st.ID); overdue["arith.place.thousands"] {
		t.Fatalf("expected qualifying quiz pass to clear arith.place.thousands recovery obligation, got %v", overdue)
	}
	_, scAfter, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scAfter["quiz_due"] == true {
		t.Fatalf("expected quiz_due=false after clearing recovery obligation below 50 XP, got %v", scAfter)
	}
}

func testF8FifthProfilePersistent40Pct(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_struggle40.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)
	defer h.db.Close()

	gc, b, graw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"Struggle40"}`)
	if gc != 200 {
		t.Fatalf("guest failed (%d): %s", gc, graw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`)

	s := &struggle40State{
		quizDays:   map[int]int{},
		checkedAny: map[string]bool{},
	}
	for day := 1; day <= 10; day++ {
		if day > 1 {
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
		}
		s.runDay(t, h, st, day)
	}
	s.assertInvariants(t, h, st.ID, 10)
}

func (s *struggle40State) runDay(t *testing.T, h *restartHost, st restartIdentity, day int) {
	t.Helper()
	for task, dayItems := 1, 0; task <= 6 && dayItems < 10; task++ {
		_, nextBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/next", "")
		primary, _ := nextBody["primary"].(map[string]any)
		if primary == nil {
			break
		}
		kind, _ := primary["kind"].(string)
		nextCID, _ := primary["conceptId"].(string)
		if nextCID == productConcept {
			t.Fatalf("day %d: early struggling 40%% learner should not hit Lantern early path", day)
		}
		switch kind {
		case "mastery_check":
			dayItems += s.runQuizTask(t, h, st, day)
		case "review":
			dayItems += s.runReviewTask(t, h, st.Token, day)
		case "learn", "practice":
			if nextCID == "" {
				continue
			}
			n, hits := runStruggle40PracticeRound(t, h, st.Token, nextCID, fmt.Sprintf("s40-d%d-t%d", day, task), day*100+task*10)
			dayItems += n
			s.practiceTotal += n
			s.practiceCorrect += hits
			if hits >= 2 {
				s.recoveries = append(s.recoveries, f8RecoveryEpisode{conceptID: nextCID, day: day, seq: s.nextSeq()})
				if s.forcedOneIndMiss && nextCID == s.missedIndConcept && day >= s.missedIndDay && !s.repairedAfterIndMiss {
					s.repairedAfterIndMiss = true
					s.repairDay = day
				}
			}
		}
	}
}

func (s *struggle40State) assertInvariants(t *testing.T, h *restartHost, studentID string, cutoffDay int) {
	t.Helper()
	acc := float64(s.practiceCorrect) / float64(max(1, s.practiceTotal))
	t.Logf("Struggle40: practice=%d/%d (%.1f%%) firstCheckDay=%d(xp=%d) missed=%s@d%d repair@d%d recheck@d%d quizDays=%v recoveries=%d",
		s.practiceCorrect, s.practiceTotal, acc*100, s.firstCheckDay, s.firstCheckXP, s.missedIndConcept, s.missedIndDay, s.repairDay, s.recheckedAfterRepairDay, s.quizDays, len(s.recoveries))

	if acc < 0.30 || acc > 0.55 {
		t.Fatalf("expected ~40%% achieved practice accuracy in [30%%, 55%%], got %.1f%% (%d/%d)", acc*100, s.practiceCorrect, s.practiceTotal)
	}
	if s.firstCheckDay == 0 || s.firstCheckDay > 3 {
		t.Fatalf("expected first independent check within 2 active days of Day 1 recovery (<= Day 3), got Day %d", s.firstCheckDay)
	}
	if s.firstCheckXP >= 50 {
		t.Fatalf("expected first check to arrive below 50 XP gate for 40%% learner, got xp=%d", s.firstCheckXP)
	}
	for dy, count := range s.quizDays {
		if count > 1 {
			t.Fatalf("day %d ran %d sub-50-XP quizzes on the same day (max 1 allowed)", dy, count)
		}
	}
	if !s.repairedAfterIndMiss || s.recheckedAfterRepairDay == 0 || s.recheckedAfterRepairDay-s.repairDay > 2 {
		t.Fatalf("missed independent skill %s (d%d) repair (d%d) -> recheck (d%d) exceeded 2 active days",
			s.missedIndConcept, s.missedIndDay, s.repairDay, s.recheckedAfterRepairDay)
	}
	// Bind every recovery episode to a strictly subsequent independent check, and enforce
	// open recovery waits at cutoff so an overdue open episode cannot hide.
	for _, ep := range s.recoveries {
		matchedDay := 0
		for _, chk := range s.checks {
			if chk.conceptID == ep.conceptID && chk.seq > ep.seq {
				matchedDay = chk.day
				break
			}
		}
		if matchedDay > 0 {
			if matchedDay-ep.day > 2 {
				t.Fatalf("recovered episode %s (day %d) waited %d active days for subsequent check (day %d)", ep.conceptID, ep.day, matchedDay-ep.day, matchedDay)
			}
		} else if cutoffDay-ep.day >= 2 {
			t.Fatalf("open recovery episode %s (day %d) remained unchecked through cutoff day %d", ep.conceptID, ep.day, cutoffDay)
		}
	}
	progs, _ := h.db.GetAllProgress(studentID)
	for _, p := range progs {
		if p.Status == "MASTERED" && !s.checkedAny[p.ConceptID] {
			t.Fatalf("unverified skill %s was falsely marked MASTERED", p.ConceptID)
		}
	}
}
