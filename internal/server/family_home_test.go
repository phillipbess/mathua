package server

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

func grade4Home(t *testing.T, h *restartHost, who restartIdentity) (familyHome, *scheduler.Recommendation) {
	t.Helper()
	raw := familyRequest(t, h, who, "GET", "/api/next", "", 200)
	var msg struct {
		Family  familyHome
		Primary *scheduler.Recommendation
	}
	if err := json.Unmarshal([]byte(raw), &msg); err != nil || msg.Primary == nil || strings.Contains(raw, who.ID) || strings.Contains(raw, who.Token) {
		t.Fatal("invalid or personal home", raw)
	}
	return msg.Family, msg.Primary
}

func TestGrade4Home(t *testing.T) {
	h, reopen := durableFixture(t, true)
	a, b := h.profile(t, true), h.profile(t, true)
	for _, path := range []string{"/api/quiz/session?resume=1", "/api/reviews/session?resume=1"} {
		familyRequest(t, h, b, "POST", path, "{}", 410)
	}
	seedDelayedHistory(t, h.app, a.ID, 8*24*time.Hour, -time.Hour)
	q := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
	if lanternString(lanternMapField(q, "question"), "attempt_id") == "" {
		t.Fatal(q)
	}
	before := captureGrade4Storage(t, h.app, a.ID)
	for i := 0; i < 2; i++ {
		home, head := grade4Home(t, h, a)
		want, err := h.app.studyNext(a.ID, nil)
		if err != nil || home.Resume != "review" || home.Href != "/review?resume=1" || want.Primary == nil ||
			head.Action != want.Primary.Action || head.Kind != want.Primary.Kind || head.ConceptID != want.Primary.ConceptID || head.Reason != want.Primary.Reason {
			t.Fatalf("review %+v, primary %+v vs %+v %v", home, head, want.Primary, err)
		}
		if other, _ := grade4Home(t, h, b); other.Resume != "" || other.Lit {
			t.Fatal("foreign bookmark", other)
		}
		if !reflect.DeepEqual(before, captureGrade4Storage(t, h.app, a.ID)) {
			t.Fatal("home changed history")
		}
		h = reopen()
	}
	pause := time.Now().UTC().Add(48 * time.Hour).Format(time.DateOnly)
	if err := h.db.UpdateSettings(a.ID, fmt.Sprintf(`{"pause_until":%q}`, pause)); err != nil {
		t.Fatal(err)
	}
	if home, head := grade4Home(t, h, a); head.ID != "paused" || home != (familyHome{}) {
		t.Fatal("paused", head, home)
	}
	h2, reboot := durableFixture(t, false)
	who := h2.profile(t, false)
	quizPost(t, h2.mux, "/api/quiz/session", "{}", who.Token)
	h2 = reboot()
	if home, _ := grade4Home(t, h2, who); home.Resume != "quiz" || home.Href != "/goals?quiz=1&resume=1" {
		t.Fatal("quiz", home)
	}
}

func TestGrade4HomePractice(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a := h.profile(t, true)
	seedLanternFacts(t, h.app, a.ID)
	seedTens(t, h.app, a.ID, "120")
	code, page, _ := openLanternMode(t, h.mux, a.Token, "wall")
	if code != 200 || page.Step != "wall23" {
		t.Fatal(code, page)
	}
	familyRequest(t, h, a, "POST", "/api/study/scratch", `{"scope":"practice","item":"wall23|0|6|23","text":"private notes","revision":0}`, 200)
	h = reboot()
	v, head := grade4Home(t, h, a)
	p, _ := h.app.productPage(a.ID)
	el, _ := h.app.eng.EligibilityFor(a.ID, productConcept)
	t.Logf("resume %+v step %s eligible %+v primary %+v", v, p.Step, el, head)
	if v.Resume != "practice" || v.Href != productLearnHref {
		t.Fatal("lost resumable practice")
	}
	markPrereqDueForReview(t, h.app, a.ID)
	v, head = grade4Home(t, h, a)
	if head.Kind != scheduler.KindReview || v.Resume != "" {
		t.Fatal("due task displaced", v, head)
	}
}

func TestGrade4Placement(t *testing.T) {
	h, reboot := durableFixture(t, true)
	tok, id := quizGuest(t, h.mux)
	a := restartIdentity{id, tok}
	tok, id = quizGuest(t, h.mux)
	b := restartIdentity{id, tok}
	const diag = "/api/goal/diagnostic"
	const focus = `{"concept_ids":["arith.mult.double"]}`
	const plan = "/api/goal/plan"
	post := func(p restartIdentity, path, body string, code int) map[string]any {
		t.Helper()
		raw := familyRequest(t, h, p, "POST", path, body, code)
		var m map[string]any
		if code == 200 && json.Unmarshal([]byte(raw), &m) != nil {
			t.Fatal(raw)
		}
		return m
	}
	for _, path := range []string{diag, diag + "/answer", diag + "/resume", diag + "/skip", diag + "/retry", plan} {
		post(restartIdentity{}, path, "{}", 401)
	}
	if home, head := grade4Home(t, h, a); head.ID != "diagnostic" || home.Resume != "" {
		t.Fatal(head, home)
	}
	post(a, diag, `{"concept_ids":["unrelated"]}`, 400)
	q := post(a, diag, focus, 200)
	sid := lanternString(q, "session_id")
	if sid == "" || lanternString(q, "question") == "" || q["answer"] != nil {
		t.Fatal(q)
	}
	key := fmt.Sprintf(`{"session_id":%q}`, sid)
	t.Logf("Native starting question %s %v", q["concept_id"], q["question"])
	post(b, diag+"/resume", key, 403)
	post(b, plan, key, 403)
	post(a, plan, key, 409)
	familyRequest(t, h, a, "GET", diag+"/resume?session_id="+sid, "", 405)
	h = reboot()
	for _, res := range []map[string]any{post(a, diag+"/resume", key, 200), post(a, diag, focus, 200)} {
		if res["question"] != q["question"] || res["session_id"] != sid {
			t.Fatal("changed on reopen", q, res)
		}
	}
	if view, _ := grade4Home(t, h, b); view.Resume != "" {
		t.Fatal(view)
	}
	if v, _ := grade4Home(t, h, a); v.Resume != "placement" || v.Href != "/onboard" {
		t.Fatal(v)
	}
	n := 0
	for !lanternBool(q, "done") && n < 40 {
		n++
		cid := lanternString(q, "concept_id")
		if cid == "" {
			t.Fatal(q)
		}
		q = post(a, diag+"/answer", fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"dont_know":true,"elapsed":5}`, sid, cid, lanternString(q, "work_id")), 200)
	}
	if !lanternBool(q, "done") {
		t.Fatal("did not finish native check", n, q)
	}
	h = reboot()
	if view, _ := grade4Home(t, h, a); view.Resume != "placement" {
		t.Fatal(view)
	}
	if resumed := post(a, diag+"/resume", key, 200); !lanternBool(resumed, "done") {
		t.Fatal("lost done", resumed)
	}
	post(a, plan, key, 200)
	post(a, diag, focus, 409)
	home, head := grade4Home(t, h, a)
	if home.Resume != "" || head.ID == "diagnostic" || head.ID == "graph" {
		t.Fatal("placement loop", home, head)
	}
	t.Logf("%d questions then %s", n, head.Action.Href)
	if _, ok, err := h.db.DiagnosticCompletedAt(b.ID); ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestGrade4LessonStateBookmarkResumeAndPriority(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a := h.profile(t, true)
	seedLanternFacts(t, h.app, a.ID)

	// Mark arith.add.triple mastered so arith.add.four_digit is eligible.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: a.ID, ConceptID: "arith.add.triple", Status: "MASTERED",
	}); err != nil {
		t.Fatal(err)
	}
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// Empty initially.
	got := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200))
	if lanternBool(got, "active") {
		t.Fatalf("expected inactive lesson state before saving, got %v", got)
	}

	// Save Section 2 progress on Adding multi-digit numbers including exact pending question and typed draft.
	saved := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state", `{"concept_id":"arith.add.four_digit","kp_index":1,"consecutive":0,"answered":3,"correct":2,"pending_question":{"question":"In 3,381 + 2,757, how many columns need a trade?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric","kp_ordinal":2},"draft":"3"}`, 200))
	if !lanternBool(saved, "saved") {
		t.Fatalf("expected saved=true, got %v", saved)
	}

	// Survives server restart with exact pending question and draft intact, and surfaces on /api/next as Resume without leaking draft/question.
	h = reboot()
	reloaded := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200))
	if !lanternBool(reloaded, "active") {
		t.Fatalf("expected active state after reboot, got %v", reloaded)
	}
	stMap := lanternMapField(reloaded, "state")
	pqMap := lanternMapField(stMap, "pending_question")
	if lanternString(stMap, "concept_id") != "arith.add.four_digit" || int(stMap["kp_index"].(float64)) != 1 ||
		lanternString(pqMap, "question") != "In 3,381 + 2,757, how many columns need a trade?" || lanternString(stMap, "draft") != "3" {
		t.Fatalf("unexpected restored state: %v", stMap)
	}

	view, _ := grade4Home(t, h, a)
	if view.Resume != "study" || view.Href != "/learn?concept=arith.add.four_digit" || view.Title != "Adding multi-digit numbers" {
		t.Fatalf("expected Home to resume active Adding multi-digit numbers lesson, got %+v", view)
	}

	// Pause still takes priority over an active lesson bookmark.
	pause := time.Now().UTC().Add(48 * time.Hour).Format(time.DateOnly)
	if err := h.db.UpdateSettings(a.ID, fmt.Sprintf(`{"pause_until":%q}`, pause)); err != nil {
		t.Fatal(err)
	}
	pausedView, pausedHead := grade4Home(t, h, a)
	if pausedHead.ID != "paused" || pausedView.Resume != "" {
		t.Fatalf("pause must take priority over lesson resume: head=%+v view=%+v", pausedHead, pausedView)
	}
	if err := h.db.UpdateSettings(a.ID, `{}`); err != nil {
		t.Fatal(err)
	}

	// Finishing a detour clears the active pointer but not the earlier lesson.
	familyRequest(t, h, a, "POST", "/api/study/lesson-state", `{"concept_id":"frac.basics.number_line","kp_index":0,"answered":1,"correct":1}`, 200)
	familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=frac.basics.number_line", "", 200)
	head := &scheduler.Recommendation{Kind: scheduler.KindLearn, ConceptID: "arith.add.four_digit", ID: "learn"}
	recovered, err := h.app.homeFor(a.ID, head)
	if err != nil || recovered.Resume != "study" || recovered.Href != view.Href {
		t.Fatalf("scheduled saved lesson after detour: %+v %v", recovered, err)
	}
	head.ConceptID = "arith.add.single"
	other, err := h.app.homeFor(a.ID, head)
	if err != nil || other.Resume == "study" {
		t.Fatalf("unrelated lesson displaced: %+v %v", other, err)
	}

	// Deleting the bookmark on lesson completion clears Resume cleanly.
	familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200)
	afterClear := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200))
	if lanternBool(afterClear, "active") {
		t.Fatalf("expected bookmark cleared after DELETE, got %v", afterClear)
	}
	clearedView, _ := grade4Home(t, h, a)
	if clearedView.Resume == "study" {
		t.Fatalf("expected study resume cleared after DELETE, got %+v", clearedView)
	}
}

// TestGrade4LessonStateRejectsStaleOutOfOrderSave verifies that a delayed older
// draft save arriving after a newer lesson position (3/3 -> late 2/2) or after
// a deliberate Practice again clear never rolls back or resurrects the bookmark.
func TestGrade4LessonStateRejectsStaleOutOfOrderSave(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a := h.profile(t, true)
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// 1. Newer 3/3 next-problem save lands first.
	newer := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":1,"answered":3,"correct":3,"client_seq":6,"pending_question":{"question":"Double 45 to 90. What is half of 26?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"}}`, 200))
	if !lanternBool(newer, "saved") {
		t.Fatalf("expected newer 3/3 save to succeed, got %v", newer)
	}

	// 1b. Delayed older DELETE (seq 5) arriving right after active 3/3 save (seq 6)
	// must be rejected as stale while preserving the pending question and counts.
	staleDelMid := decodeBody(familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.ops.doubling_halving&client_seq=5", "", 200))
	if lanternBool(staleDelMid, "cleared") || !lanternBool(staleDelMid, "stale") {
		t.Fatalf("expected stale DELETE seq 5 rejected against active 3/3 seq 6, got %v", staleDelMid)
	}
	afterStaleDelMid := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if !lanternBool(afterStaleDelMid, "active") {
		t.Fatalf("stale DELETE seq 5 wiped active 3/3 bookmark: %v", afterStaleDelMid)
	}
	stMid := lanternMapField(afterStaleDelMid, "state")
	pqMid := lanternMapField(stMid, "pending_question")
	if int(stMid["answered"].(float64)) != 3 || int(stMid["correct"].(float64)) != 3 ||
		int(stMid["kp_index"].(float64)) != 1 || int(stMid["consecutive"].(float64)) != 1 ||
		lanternString(pqMid, "question") != "Double 45 to 90. What is half of 26?" {
		t.Fatalf("stale DELETE seq 5 altered 3/3 bookmark state: %v", stMid)
	}

	// 2. Delayed older 2/2 draft save arrives late (both with and without client_seq).
	for _, body := range []string{
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":0,"answered":2,"correct":2,"client_seq":5,"pending_question":{"question":"Double 25 to 50. What is half of 44?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"22"}`,
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":0,"answered":2,"correct":2,"pending_question":{"question":"Double 25 to 50. What is half of 44?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"22"}`,
	} {
		late := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state", body, 200))
		if lanternBool(late, "saved") || !lanternBool(late, "stale") {
			t.Fatalf("expected delayed 2/2 save rejected as stale, got %v", late)
		}
	}

	// Reboot and confirm 3/3 + next blank problem survived untouched.
	h = reboot()
	reloaded := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if !lanternBool(reloaded, "active") {
		t.Fatalf("expected active 3/3 bookmark after reboot, got %v", reloaded)
	}
	st := lanternMapField(reloaded, "state")
	pq := lanternMapField(st, "pending_question")
	if int(st["answered"].(float64)) != 3 || int(st["correct"].(float64)) != 3 ||
		lanternString(pq, "question") != "Double 45 to 90. What is half of 26?" || lanternString(st, "draft") != "" {
		t.Fatalf("delayed 2/2 rolled back 3/3 state: %v", st)
	}

	// 3. Same-position out-of-order drafts: seq 8 ("13") beats delayed seq 7 ("1").
	newerDraft := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":1,"answered":3,"correct":3,"client_seq":8,"pending_question":{"question":"Double 45 to 90. What is half of 26?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"13"}`, 200))
	if !lanternBool(newerDraft, "saved") {
		t.Fatalf("expected seq 8 draft save to succeed, got %v", newerDraft)
	}
	staleDraft := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":1,"answered":3,"correct":3,"client_seq":7,"pending_question":{"question":"Double 45 to 90. What is half of 26?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"1"}`, 200))
	if lanternBool(staleDraft, "saved") || !lanternBool(staleDraft, "stale") {
		t.Fatalf("expected seq 7 out-of-order draft rejected as stale, got %v", staleDraft)
	}

	// 4. Deliberate Practice again (DELETE with seq 9) blocks pre-clear late save (seq 8)
	// while permitting a fresh 0/0 restart (seq 10).
	delResp := decodeBody(familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.ops.doubling_halving&client_seq=9", "", 200))
	if !lanternBool(delResp, "cleared") || lanternBool(delResp, "stale") {
		t.Fatalf("expected legitimate newer DELETE seq 9 to clear bookmark, got %v", delResp)
	}
	afterDel := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if lanternBool(afterDel, "active") {
		t.Fatalf("expected inactive bookmark after Practice again DELETE, got %v", afterDel)
	}
	resurrect := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":1,"consecutive":1,"answered":3,"correct":3,"client_seq":8,"pending_question":{"question":"Double 45 to 90. What is half of 26?"},"draft":"13"}`, 200))
	if lanternBool(resurrect, "saved") || !lanternBool(resurrect, "stale") {
		t.Fatalf("expected pre-clear seq 8 blocked after DELETE seq 9, got %v", resurrect)
	}
	restarted := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":10,"pending_question":{"question":"Double 15 to 30. What is half of 18?"}}`, 200))
	if !lanternBool(restarted, "saved") {
		t.Fatalf("expected deliberate Practice again fresh 0/0 save to succeed, got %v", restarted)
	}
	afterRestart := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if !lanternBool(afterRestart, "active") {
		t.Fatalf("expected active bookmark after Practice again restart, got %v", afterRestart)
	}
	stRestart := lanternMapField(afterRestart, "state")
	if int(stRestart["kp_index"].(float64)) != 0 || int(stRestart["answered"].(float64)) != 0 {
		t.Fatalf("expected 0/0 after Practice again restart, got %v", stRestart)
	}

	// 5. Delayed DELETE from before the restart (seq 9) cannot wipe newer active seq 10.
	staleDel := decodeBody(familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.ops.doubling_halving&client_seq=9", "", 200))
	if lanternBool(staleDel, "cleared") || !lanternBool(staleDel, "stale") {
		t.Fatalf("expected stale DELETE seq 9 rejected against active seq 10, got %v", staleDel)
	}
	stillActive := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if !lanternBool(stillActive, "active") {
		t.Fatalf("stale DELETE wiped active seq 10 bookmark: %v", stillActive)
	}

	// 6. Auto-clear in homeFor on a mastered concept writes a tombstone preserving client_seq
	// so a delayed pre-mastery POST cannot resurrect the mastered bookmark.
	withDraft := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":11,"pending_question":{"question":"Double 15 to 30. What is half of 18?"},"draft":"9"}`, 200))
	if !lanternBool(withDraft, "saved") {
		t.Fatalf("expected seq 11 draft save before mastery, got %v", withDraft)
	}
	seedLanternFacts(t, h.app, a.ID)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: a.ID, ConceptID: "arith.ops.doubling_halving", Status: "MASTERED",
	}); err != nil {
		t.Fatal(err)
	}
	// Course status alone does not establish independent mastery.
	sess, err := h.db.CreateSession(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	const topic = "arith.ops.doubling_halving"
	for n := 13; n <= 16; n++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{SessionID: sess.ID, StudentID: a.ID, ConceptID: topic, Source: "quiz", Question: fmt.Sprintf("Double %d = ?", n), Answer: fmt.Sprint(n * 2), Expected: fmt.Sprint(n * 2), Correct: true, Timestamp: time.Now().Add(-time.Duration(n) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	if !h.app.grade4HasIndependentMastery(a.ID, topic) {
		t.Fatal("missing independent evidence")
	}
	homeView, _ := grade4Home(t, h, a)
	afterMastery, err := h.app.loadGrade4LessonStore(a.ID)
	if err != nil || afterMastery == nil || afterMastery.Concepts[topic] == nil || !afterMastery.Concepts[topic].Cleared {
		t.Fatalf("expected mastery tombstone: %+v %v", afterMastery, err)
	}
	if homeView.Resume == "study" {
		t.Fatalf("expected mastered concept bookmark auto-cleared on /api/next, got %+v", homeView)
	}
	resurrectMastered := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":10,"pending_question":{"question":"Double 15 to 30. What is half of 18?"},"draft":"9"}`, 200))
	if lanternBool(resurrectMastered, "saved") || !lanternBool(resurrectMastered, "stale") {
		t.Fatalf("expected delayed seq 10 blocked by homeFor tombstone, got %v", resurrectMastered)
	}
}

// A delivered next card and a draft in another tab can cross in flight.
// The draft has its own revision. Only an intentional switch should move Home.
func TestGrade4InterleavedLessonDraftSentinel(t *testing.T) {
	const division, plot = "arith.div.long", "stat.data.line_plot"
	for _, tc := range []struct{ automatic, editFirst bool }{
		{true, false}, {true, true}, {false, false}, {false, true},
	} {
		t.Run(fmt.Sprintf("automatic=%t/draftArrivedFirst=%t", tc.automatic, tc.editFirst), func(t *testing.T) {
			h, restart := durableFixture(t, true)
			a := h.profile(t, true)
			const path = "/api/study/lesson-state"
			request := func(method, params string, body any) map[string]any {
				t.Helper()
				var data []byte
				if body != nil {
					var err error
					data, err = json.Marshal(body)
					if err != nil {
						t.Fatal(err)
					}
				}
				var result map[string]any
				if err := json.Unmarshal([]byte(familyRequest(t, h, a, method, path+params, string(data), 200)), &result); err != nil {
					t.Fatal(err)
				}
				return result
			}
			save := func(b grade4LessonBookmarkState, want bool) {
				t.Helper()
				result := request("POST", "", b)
				if lanternBool(result, "saved") != want || lanternBool(result, "stale") == want {
					t.Fatalf("save %s revision %d: wanted saved=%t, got %v", b.ConceptID, b.ClientSeq, want, result)
				}
			}
			last := grade4LessonBookmarkState{ConceptID: plot, KPIndex: 2, Answered: 1, SectionMisses: 1, ClientSeq: 38}
			save(last, true)
			d := grade4LessonBookmarkState{ConceptID: division, ClientSeq: 39, PendingQuestion: &grade4PendingQuestion{
				Question: "What is 315 ÷ 9? (enter a number)", AnswerHint: "Use whole numbers.", KPOrdinal: 1,
			}}
			save(d, true)
			last.PendingQuestion = &grade4PendingQuestion{Question: "Line plot: how much longer?"}
			last.ClientSeq = 44
			active := division
			if !tc.automatic {
				last.Draft = "2/8"
				active = plot
			}
			d.ClientSeq, d.Draft = 42, "12"
			d.VisualDraft = &grade4VisualDraft{ScratchBoxes: map[string]string{"h": "100", "t": "20"}}
			// Browser draft writers send only the visible stem and input fields.
			d.PendingQuestion = &grade4PendingQuestion{Question: d.PendingQuestion.Question}
			if tc.editFirst {
				save(d, true)
				save(last, true)
			} else {
				save(last, true)
				save(d, true)
			}
			h = restart()
			check := func(wantTopic, draft string, seq int) {
				t.Helper()
				home := request("GET", "", nil)
				rec := lanternMapField(request("GET", "?concept="+division, nil), "state")
				prev := lanternMapField(request("GET", "?concept="+plot, nil), "state")
				if lanternString(lanternMapField(home, "state"), "concept_id") != wantTopic ||
					int(home["client_seq"].(float64)) != seq || lanternString(prev, "draft") != last.Draft ||
					lanternString(lanternMapField(prev, "pending_question"), "question") != last.PendingQuestion.Question {
					t.Fatalf("lost active place or other bookmark: %v / %v", home, prev)
				}
				if lanternString(rec, "draft") != draft || lanternString(lanternMapField(rec, "pending_question"), "answer_hint") != "Use whole numbers." {
					t.Fatalf("lost draft or question metadata: %v", rec)
				}
				if draft == "" {
					if rec["visual_draft"] != nil {
						t.Fatal("old working reappeared")
					}
				} else {
					boxes := lanternMapField(lanternMapField(rec, "visual_draft"), "scratch_boxes")
					if lanternString(boxes, "h") != "100" || lanternString(boxes, "t") != "20" {
						t.Fatalf("lost scratch boxes: %v", rec)
					}
				}
			}
			check(active, "12", 44)
			wrong := d
			wrong.ClientSeq = 43
			wrong.PendingQuestion = &grade4PendingQuestion{Question: "What is 306 ÷ 9?"}
			save(wrong, false)
			wrong.PendingQuestion = d.PendingQuestion
			wrong.Answered++
			save(wrong, false)
			clear := d
			clear.ClientSeq, clear.Draft, clear.VisualDraft = 43, "", nil
			save(clear, true)
			save(d, false)
			check(active, "", 44)
			d.ClientSeq = 45
			save(d, true)
			check(division, "12", 45)
			request("DELETE", "?concept="+division+"&client_seq=46", nil)
			save(d, false)
			if lanternBool(request("GET", "?concept="+division, nil), "active") {
				t.Fatal("draft revived a cleared topic")
			}
		})
	}
}

// TestGrade4LessonStateCrossLessonOrderingAndSwitch reproduces the two-tab
// cross-lesson rollback (held Doubling/Halving draft 999 POST arriving after
// Addition saved 2320 + 7865 with draft 7), verifies Addition and Home Resume
// survive both equal-seq and older-seq arrivals and confirms deliberate switches.
func TestGrade4LessonStateCrossLessonOrderingAndSwitch(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a := h.profile(t, true)
	seedLanternFacts(t, h.app, a.ID)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: a.ID, ConceptID: "arith.add.triple", Status: "MASTERED",
	}); err != nil {
		t.Fatal(err)
	}
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// Tab 2 (Addition) saves 2320 + 7865 with draft "7" at seq 4.
	addSaved := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.add.four_digit","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":4,"pending_question":{"question":"What is 2,320 + 7,865?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"7"}`, 200))
	if !lanternBool(addSaved, "saved") {
		t.Fatalf("expected Addition save to succeed, got %v", addSaved)
	}

	// Tab 1 (Doubling/Halving) delivers held older POST with draft "999" at equal seq 4 AND older seq 3.
	for _, seq := range []int{4, 3} {
		held := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
			fmt.Sprintf(`{"concept_id":"arith.ops.doubling_halving","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":%d,"pending_question":{"question":"Double 25 to 50. What is half of 44?"},"draft":"999"}`, seq), 200))
		if lanternBool(held, "saved") || !lanternBool(held, "stale") {
			t.Fatalf("expected cross-lesson delayed POST seq=%d rejected as stale, got %v", seq, held)
		}
	}

	// Refresh Addition after reboot: prompt 2,320 + 7,865 and draft "7" MUST survive, and Home Resume stays on Addition.
	h = reboot()
	addReload := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200))
	if !lanternBool(addReload, "active") {
		t.Fatalf("expected Addition bookmark still active after held cross-lesson POST, got %v", addReload)
	}
	stAdd := lanternMapField(addReload, "state")
	pqAdd := lanternMapField(stAdd, "pending_question")
	if lanternString(pqAdd, "question") != "What is 2,320 + 7,865?" || lanternString(stAdd, "draft") != "7" {
		t.Fatalf("Addition prompt/draft clobbered by cross-lesson POST: %v", stAdd)
	}
	viewAdd, _ := grade4Home(t, h, a)
	if viewAdd.Resume != "study" || viewAdd.Href != "/learn?concept=arith.add.four_digit" {
		t.Fatalf("expected Home Resume to stay on Addition, got %+v", viewAdd)
	}

	// Deliberate switch to Doubling/Halving: GET returns learner-wide client_seq=4 so Tab seeds 5.
	dhGet := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.ops.doubling_halving", "", 200))
	if int(dhGet["client_seq"].(float64)) != 4 {
		t.Fatalf("expected learner-wide client_seq=4 on inactive cross-lesson GET, got %v", dhGet)
	}
	dhSwitch := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.ops.doubling_halving","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":5,"pending_question":{"question":"Double 45 to 90. What is half of 26?"},"draft":"13"}`, 200))
	if !lanternBool(dhSwitch, "saved") {
		t.Fatalf("expected deliberate switch to Doubling/Halving (seq 5) to succeed, got %v", dhSwitch)
	}
	// Home Resume switches to Doubling/Halving while Addition's own saved prompt/draft stays intact if revisited.
	viewDH, _ := grade4Home(t, h, a)
	if viewDH.Resume != "study" || viewDH.Href != "/learn?concept=arith.ops.doubling_halving" {
		t.Fatalf("expected Home Resume to switch to Doubling/Halving, got %+v", viewDH)
	}
	addStillThere := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200))
	if !lanternBool(addStillThere, "active") || lanternString(lanternMapField(addStillThere, "state"), "draft") != "7" {
		t.Fatalf("expected Addition per-concept bookmark preserved after switching to Doubling/Halving, got %v", addStillThere)
	}
	if int(addStillThere["client_seq"].(float64)) != 5 {
		t.Fatalf("expected learner-wide client_seq=5 on active Addition GET, got %v", addStillThere)
	}

	// Completing Doubling/Halving (DELETE seq 6) clears ActiveConcept and bumps MaxSeq=6;
	// a delayed older Addition POST (seq 4) must not reactivate Addition or overwrite its saved work.
	familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.ops.doubling_halving&client_seq=6", "", 200)
	abandoned := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.add.four_digit","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":4,"pending_question":{"question":"What is 2,320 + 7,865?"},"draft":"7"}`, 200))
	if lanternBool(abandoned, "saved") || !lanternBool(abandoned, "stale") {
		t.Fatalf("expected delayed Addition seq 4 rejected after newer clear MaxSeq=6, got %v", abandoned)
	}
	viewCleared, headCleared := grade4Home(t, h, a)
	saved, err := h.app.loadGrade4LessonStore(a.ID)
	if err != nil || saved == nil || saved.ActiveConcept != "" || saved.MaxSeq != 6 || saved.Concepts["arith.add.four_digit"] == nil || saved.Concepts["arith.add.four_digit"].Draft != "7" {
		t.Fatalf("unexpected state after stale write: %+v %v", saved, err)
	}
	if headCleared.ConceptID == "arith.add.four_digit" {
		if viewCleared.Resume != "study" || viewCleared.Href != "/learn?concept=arith.add.four_digit" {
			t.Fatalf("scheduled Addition should resume: %+v", viewCleared)
		}
	} else if viewCleared.Resume == "study" {
		t.Fatalf("stale write displaced scheduled activity: %+v", viewCleared)
	}

	// Sequenced DELETE on an unstored concept (arith.round.thousands, seq 9) while Addition is re-activated (seq 7)
	// must record a tombstone blocking a delayed seq 8 pre-clear POST without disturbing Addition.
	reAdd := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.add.four_digit","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":7,"pending_question":{"question":"What is 2,320 + 7,865?"},"draft":"70"}`, 200))
	if !lanternBool(reAdd, "saved") {
		t.Fatalf("expected deliberate return to Addition at seq 7 to succeed, got %v", reAdd)
	}
	tombOther := decodeBody(familyRequest(t, h, a, "DELETE", "/api/study/lesson-state?concept=arith.round.thousands&client_seq=9", "", 200))
	if !lanternBool(tombOther, "cleared") {
		t.Fatalf("expected sequenced DELETE for unstored valid concept to record tombstone, got %v", tombOther)
	}
	delayedRound := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.round.thousands","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":8,"pending_question":{"question":"Round 4,500 to nearest thousand."},"draft":"5000"}`, 200))
	if lanternBool(delayedRound, "saved") || !lanternBool(delayedRound, "stale") {
		t.Fatalf("expected delayed round seq 8 blocked by tombstone seq 9, got %v", delayedRound)
	}
	viewStillAdd, _ := grade4Home(t, h, a)
	if viewStillAdd.Resume != "study" || viewStillAdd.Href != "/learn?concept=arith.add.four_digit" {
		t.Fatalf("expected Addition Home Resume untouched by other-concept DELETE, got %+v", viewStillAdd)
	}
}

// TestGrade4CooledLessonBookmarkYieldsToScheduledAlternative verifies the
// 422c3eb4 Edge cooldown handoff:
//   - Before 4 misses today, POST /api/study/answer does NOT set cooldown_active
//     and Home Resume still points to the saved study bookmark.
//   - On the 4th consecutive miss today, POST /api/study/answer returns
//     cooldown_active=true, GET /api/next surfaces the scheduled alternative
//     (family.resume=="", primary!=geo.quad.area) AND the saved geo.quad.area
//     bookmark remains preserved in storage for later return.
func TestGrade4CooledLessonBookmarkYieldsToScheduledAlternative(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "cooldown.db")
	h := openRestartHost(t, dbFile, true)
	t.Cleanup(func() { h.db.Close() })
	a := h.profile(t, true)
	seedLanternFacts(t, h.app, a.ID)
	now := time.Now().UTC()
	for _, cid := range []string{"geo.quad.types", "arith.mult.double", "arith.add.triple", "arith.mult.single"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: a.ID, ConceptID: cid, Status: "MASTERED", Streak: 4, Attempts: 4,
			MasteredAt: &now, LastAttempted: &now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// Save an active bookmark with an unsaved draft on geo.quad.area.
	saved := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"geo.quad.area","kp_index":0,"consecutive":0,"answered":1,"correct":0,"client_seq":1,"pending_question":{"question":"A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"},"draft":"28"}`, 200))
	if !lanternBool(saved, "saved") {
		t.Fatalf("expected area bookmark save to succeed, got %v", saved)
	}

	submitArea := func(subID, q, expected, answer string) map[string]any {
		t.Helper()
		h.app.eng.SetStudyAnchor(a.ID, "geo.quad.area", expected)
		body, _ := json.Marshal(map[string]any{
			"concept_id": "geo.quad.area", "answer": answer, "elapsed": 6.0,
			"question": q, "submission_id": subID,
		})
		return decodeBody(familyRequest(t, h, a, "POST", "/api/study/answer", string(body), 200))
	}

	// Misses 1..3: cooldown_active stays false and Home Resume still offers Area.
	for i := 1; i <= 3; i++ {
		q := fmt.Sprintf("A rectangular floor is %d meters long and 4 meters wide. What is its area, in square meters?", 5+i)
		exp := fmt.Sprintf("%d", (5+i)*4)
		resp := submitArea(fmt.Sprintf("area-miss-%d", i), q, exp, "999")
		if lanternBool(resp, "cooldown_active") {
			t.Fatalf("miss %d must not activate cooldown yet: %v", i, resp)
		}
	}
	viewBefore, _ := grade4Home(t, h, a)
	if viewBefore.Resume != "study" || viewBefore.Href != "/learn?concept=geo.quad.area" {
		t.Fatalf("expected ordinary Home Resume on Area before 4th miss, got %+v", viewBefore)
	}

	// Miss 4: cooldown_active flips true, Home Next up yields to scheduled alternative,
	// Sky/readiness surface the break, practice/new submits return 409 FAMILY_COOLDOWN,
	// old submission replays keep working and the saved bookmark/draft stays intact.
	const q4 = "A square tile patio has a side length of 6 feet. What is its area, in square feet?"
	resp4 := submitArea("area-miss-4", q4, "36", "999")
	if !lanternBool(resp4, "cooldown_active") {
		t.Fatalf("expected cooldown_active=true on 4th consecutive miss today, got %v", resp4)
	}
	nextRaw := familyRequest(t, h, a, "GET", "/api/next", "", 200)
	nextBody := decodeBody(nextRaw)
	primary := lanternMapField(nextBody, "primary")
	familyObj := lanternMapField(nextBody, "family")
	if lanternString(primary, "conceptId") == "geo.quad.area" {
		t.Fatalf("expected /api/next primary to move off cooled geo.quad.area, got %v", primary)
	}
	if lanternString(familyObj, "resume") == "study" && lanternString(familyObj, "href") == "/learn?concept=geo.quad.area" {
		t.Fatalf("expected /api/next family.resume to yield when bookmark is cooled down, got %v", familyObj)
	}

	// Readiness and Night Sky both report cooldown_active=true.
	readyCooled := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/readiness", "", 200))
	if !lanternBool(readyCooled, "cooldown_active") {
		t.Fatalf("expected readiness cooldown_active=true, got %v", readyCooled)
	}
	skyCooled := familyRequest(t, h, a, "GET", "/api/grade4/sky", "", 200)
	var skyDoc struct {
		Stars []struct {
			ConceptID      string `json:"concept_id"`
			CooldownActive bool   `json:"cooldown_active"`
		} `json:"stars"`
	}
	if err := json.Unmarshal([]byte(skyCooled), &skyDoc); err != nil {
		t.Fatalf("decode sky during cooldown: %v", err)
	}
	areaSkyCooled := false
	for _, st := range skyDoc.Stars {
		if st.ConceptID == "geo.quad.area" {
			areaSkyCooled = st.CooldownActive
			break
		}
	}
	if !areaSkyCooled {
		t.Fatalf("expected Night Sky to mark geo.quad.area cooldown_active=true")
	}

	// Direct practice fetch and new same-day submissions (wrong or right) are blocked with 409 FAMILY_COOLDOWN.
	attemptsBeforeBlock, err := h.db.GetAttemptsForStudent(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertNeutralCooldownMsg := func(label string, body map[string]any) {
		t.Helper()
		msg := strings.ToLower(lanternString(body, "error"))
		if !strings.Contains(msg, "come back fresh later") || strings.Contains(msg, "tomorrow") || strings.Contains(msg, "today") {
			t.Fatalf("%s expected timing-neutral cooldown message without tomorrow/today, got %v", label, body)
		}
	}
	pracBlocked := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/practice?count=2", "", 409))
	if lanternString(pracBlocked, "code") != "FAMILY_COOLDOWN" || !lanternBool(pracBlocked, "cooldown_active") {
		t.Fatalf("expected 409 FAMILY_COOLDOWN on practice fetch, got %v", pracBlocked)
	}
	assertNeutralCooldownMsg("day1 practice", pracBlocked)
	for _, tc := range []struct{ subID, ans string }{
		{"area-miss-5", "999"},
		{"area-same-day-right", "25"},
	} {
		h.app.eng.SetStudyAnchor(a.ID, "geo.quad.area", "25")
		body, _ := json.Marshal(map[string]any{
			"concept_id": "geo.quad.area", "answer": tc.ans, "elapsed": 6.0,
			"question": "A square tile patio has a side length of 5 feet. What is its area, in square feet?", "submission_id": tc.subID,
		})
		blocked := decodeBody(familyRequest(t, h, a, "POST", "/api/study/answer", string(body), 409))
		if lanternString(blocked, "code") != "FAMILY_COOLDOWN" || !lanternBool(blocked, "cooldown_active") {
			t.Fatalf("expected 409 FAMILY_COOLDOWN on %s, got %v", tc.subID, blocked)
		}
		assertNeutralCooldownMsg(tc.subID, blocked)
	}
	// Idempotent retry of an already-committed submission (miss 4) still replays its stored 200 verdict,
	// while reusing miss 4's submission_id with a different answer still returns a payload-mismatch 409.
	replayBody, _ := json.Marshal(map[string]any{
		"concept_id": "geo.quad.area", "answer": "999", "elapsed": 6.0,
		"question": q4, "submission_id": "area-miss-4",
	})
	replayed := decodeBody(familyRequest(t, h, a, "POST", "/api/study/answer", string(replayBody), 200))
	if !lanternBool(replayed, "cooldown_active") {
		t.Fatalf("expected idempotent replay of miss 4 to return cooldown_active=true, got %v", replayed)
	}
	mismatchBody, _ := json.Marshal(map[string]any{
		"concept_id": "geo.quad.area", "answer": "36", "elapsed": 6.0,
		"question": q4, "submission_id": "area-miss-4",
	})
	mismatchRaw := familyRequest(t, h, a, "POST", "/api/study/answer", string(mismatchBody), 409)
	if strings.Contains(mismatchRaw, "FAMILY_COOLDOWN") {
		t.Fatalf("expected payload mismatch 409 (not FAMILY_COOLDOWN) on conflicting reuse of miss 4 submission_id, got %s", mismatchRaw)
	}
	attemptsAfterBlock, err := h.db.GetAttemptsForStudent(a.ID)
	if err != nil || len(attemptsAfterBlock) != len(attemptsBeforeBlock) {
		t.Fatalf("cooldown blocks and replays must record zero new attempts: before=%d after=%d err=%v", len(attemptsBeforeBlock), len(attemptsAfterBlock), err)
	}

	// Bookmark and draft must still be preserved in storage during cooldown.
	reloaded := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=geo.quad.area", "", 200))
	if !lanternBool(reloaded, "active") {
		t.Fatalf("expected cooled geo.quad.area bookmark preserved in storage, got %v", reloaded)
	}
	stMap := lanternMapField(reloaded, "state")
	if lanternString(stMap, "draft") != "28" {
		t.Fatalf("expected preserved draft=28 in cooled bookmark, got %v", stMap)
	}
	pq := lanternMapField(stMap, "pending_question")
	if lanternString(pq, "question") != "A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?" {
		t.Fatalf("expected preserved pending_question in cooled bookmark, got %v", reloaded)
	}

	// Next-local-day control (Day 2): once the 4 misses belong to the previous local day,
	// daily cooldown lifts across readiness, Sky and practice.
	shiftHouseholdDays(t, dbFile, 24*time.Hour)
	readyNextDay := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/readiness", "", 200))
	if lanternBool(readyNextDay, "cooldown_active") {
		t.Fatalf("expected readiness cooldown_active=false on next local day, got %v", readyNextDay)
	}
	familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/practice?count=1", "", 200)

	// Multi-day stall control (Day 2 -> Day 3 -> Day 4 -> after 7-day expiry):
	// four more misses on Day 2 activate the 7-day stall break, so Days 3 and 4
	// both stay blocked with timing-neutral copy until the 7-day break expires.
	for i := 1; i <= 4; i++ {
		q := fmt.Sprintf("A rectangular floor is %d meters long and 3 meters wide. What is its area, in square meters?", 4+i)
		exp := fmt.Sprintf("%d", (4+i)*3)
		resp := submitArea(fmt.Sprintf("area-day2-miss-%d", i), q, exp, "999")
		if i == 4 && !lanternBool(resp, "cooldown_active") {
			t.Fatalf("expected cooldown_active=true on Day 2 4th miss, got %v", resp)
		}
	}
	shiftHouseholdDays(t, dbFile, 24*time.Hour) // Day 3
	readyDay3 := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/readiness", "", 200))
	if !lanternBool(readyDay3, "cooldown_active") {
		t.Fatalf("expected Day 3 stall cooldown_active=true, got %v", readyDay3)
	}
	pracDay3 := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/practice?count=1", "", 409))
	if lanternString(pracDay3, "code") != "FAMILY_COOLDOWN" {
		t.Fatalf("expected Day 3 practice 409 FAMILY_COOLDOWN, got %v", pracDay3)
	}
	assertNeutralCooldownMsg("day3 stall practice", pracDay3)

	shiftHouseholdDays(t, dbFile, 24*time.Hour) // Day 4 (still inside 7-day stall break)
	pracDay4 := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/practice?count=1", "", 409))
	if lanternString(pracDay4, "code") != "FAMILY_COOLDOWN" {
		t.Fatalf("expected Day 4 practice 409 FAMILY_COOLDOWN, got %v", pracDay4)
	}
	assertNeutralCooldownMsg("day4 stall practice", pracDay4)

	// After 7-day stall expiry: readiness, Sky and practice reopen and recovery restores Home Resume.
	shiftHouseholdDays(t, dbFile, 6*24*time.Hour)
	readyExpired := decodeBody(familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/readiness", "", 200))
	if lanternBool(readyExpired, "cooldown_active") {
		t.Fatalf("expected readiness cooldown_active=false after 7-day stall expiry, got %v", readyExpired)
	}
	familyRequest(t, h, a, "GET", "/api/lessons/geo.quad.area/practice?count=1", "", 200)
	respRecover := submitArea("area-recover", "A square tile patio has a side length of 5 feet. What is its area, in square feet?", "25", "25")
	if lanternBool(respRecover, "cooldown_active") {
		t.Fatalf("expected cooldown_active=false on post-expiry recovery, got %v", respRecover)
	}
	viewRecovered, rec := grade4Home(t, h, a)
	// Recovery does not cancel a different prerequisite scheduled for repair.
	if rec.Kind != scheduler.KindLearn && rec.Reason == scheduler.ReasonPrerequisite && rec.ConceptID != "geo.quad.area" {
		if viewRecovered.Resume == "study" {
			t.Fatalf("area displaced prerequisite: %+v", rec)
		}
		var err error
		viewRecovered, err = h.app.homeFor(a.ID, &scheduler.Recommendation{Kind: scheduler.KindPractice, ConceptID: "geo.quad.area", Reason: scheduler.ReasonPrerequisite})
		if err != nil {
			t.Fatal(err)
		}
	}
	if viewRecovered.Resume != "study" || viewRecovered.Href != "/learn?concept=geo.quad.area" {
		t.Fatalf("expected ordinary Home Resume restored after next-day recovery, got %+v", viewRecovered)
	}
}

func TestGrade4LessonStateVisualDraftRoundTrip(t *testing.T) {
	h, _ := durableFixture(t, true)
	a := h.profile(t, true)
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// 1. Save tentative hundred-grid state (2nd whole + 19 tenths + unfinished text draft) on arith.dec.add.
	saved := decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":1,"pending_question":{"question":"Write 190/100 as an equivalent fraction with denominator 10."},"draft":"190/10","visual_draft":{"tenths":19,"hundredths":0,"show_second_whole":true}}`, 200))
	if !lanternBool(saved, "saved") {
		t.Fatalf("expected visual_draft save to succeed, got %v", saved)
	}
	reloaded := decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200))
	st := lanternMapField(reloaded, "state")
	if lanternString(st, "draft") != "190/10" {
		t.Fatalf("expected draft 190/10, got %v", st)
	}
	vd := lanternMapField(st, "visual_draft")
	if vd["tenths"] != float64(19) || vd["show_second_whole"] != true {
		t.Fatalf("expected restored visual_draft tenths=19 show_second_whole=true, got %v", vd)
	}

	// 2. Clamp out-of-bounds single-grid payload cleanly.
	decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":2,"pending_question":{"question":"Write 190/100 as an equivalent fraction with denominator 10."},"draft":"190/10","visual_draft":{"tenths":15,"hundredths":50,"show_second_whole":false}}`, 200))
	clamped := lanternMapField(lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200)), "state"), "visual_draft")
	if clamped["tenths"] != float64(10) || clamped["hundredths"] != nil || clamped["show_second_whole"] != nil {
		t.Fatalf("expected clamped single-grid visual_draft tenths=10, got %v", clamped)
	}

	// 3. Open 2nd whole with 0 shaded survives round-trip (omitempty safe), then full clear omits visual_draft.
	decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":3,"pending_question":{"question":"Write 190/100 as an equivalent fraction with denominator 10."},"draft":"190/10","visual_draft":{"tenths":0,"hundredths":0,"show_second_whole":true}}`, 200))
	secondOnly := lanternMapField(lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200)), "state"), "visual_draft")
	if secondOnly["show_second_whole"] != true || secondOnly["tenths"] != nil || secondOnly["hundredths"] != nil {
		t.Fatalf("expected 2nd-whole-only visual_draft preserved, got %v", secondOnly)
	}
	decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":4,"pending_question":{"question":"Write 190/100 as an equivalent fraction with denominator 10."},"draft":"190/10","visual_draft":{"tenths":0,"hundredths":0,"show_second_whole":false}}`, 200))
	clearedSt := lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200)), "state")
	if _, hasVD := clearedSt["visual_draft"]; hasVD {
		t.Fatalf("expected neutral visual_draft omitted after clear, got %v", clearedSt)
	}

	// 4. Legacy >2-whole bookmarks (590/100 and 29/10) preserve prompt and draft while dropping impossible visual_draft.
	for i, legacy := range []struct{ q, draft string }{
		{"Write 590/100 as an equivalent fraction with denominator 10.", "59/10"},
		{"Write 29/10 as an equivalent fraction with denominator 100.", "290/100"},
	} {
		payload := fmt.Sprintf(`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":%d,"pending_question":{"question":%q},"draft":%q,"visual_draft":{"tenths":19,"hundredths":0,"show_second_whole":true}}`, 5+i, legacy.q, legacy.draft)
		decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state", payload, 200))
		legacySt := lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200)), "state")
		if lanternString(legacySt, "draft") != legacy.draft {
			t.Fatalf("expected legacy %q draft %q preserved, got %v", legacy.q, legacy.draft, legacySt)
		}
		if _, hasVD := legacySt["visual_draft"]; hasVD {
			t.Fatalf("expected legacy %q bookmark to omit impossible visual_draft, got %v", legacy.q, legacySt)
		}
	}

	// 5. Clearing pending_question (post-grade transition) drops both draft and visual_draft.
	decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.dec.add","kp_index":0,"consecutive":1,"answered":1,"correct":1,"client_seq":7,"draft":"stale","visual_draft":{"tenths":5,"hundredths":0,"show_second_whole":false}}`, 200))
	postGradeSt := lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.dec.add", "", 200)), "state")
	if _, hasVD := postGradeSt["visual_draft"]; hasVD || lanternString(postGradeSt, "draft") != "" {
		t.Fatalf("expected draft and visual_draft cleared when pending_question is absent, got %v", postGradeSt)
	}

	// 6. Unrelated concepts drop visual_draft (tentative visual-model state only).
	decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.add.four_digit","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":8,"pending_question":{"question":"What is 2,320 + 7,865?"},"draft":"10185","visual_draft":{"tenths":4,"hundredths":0,"show_second_whole":false}}`, 200))
	otherSt := lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.add.four_digit", "", 200)), "state")
	if _, hasVD := otherSt["visual_draft"]; hasVD {
		t.Fatalf("expected non-visual concept to drop visual_draft, got %v", otherSt)
	}
}

// TestGrade4VisualDraftCompareAndSubZerosSentinel locks EU-04 server bookmark
// persistence, clamping, explicit reset, legacy safety and learner isolation
// for frac.ops.compare equal-whole bars and arith.sub.zeros trading bench.
func checkMeasureRotation(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := h.profile(t, true)
	const rays = "Use the protractor to measure the angle shown, in degrees. [protractor:35,75]"
	for i, tc := range []struct {
		prompt       string
		rotate, want int
	}{
		{rays, 35, 35}, {rays, 0, 0}, {rays, 180, 180}, {rays, 185, 0}, {rays, -5, 0}, {rays, 34, 0},
		{"Use the protractor to sketch an angle of 35 degrees.", 35, 0},
	} {
		payload := fmt.Sprintf(`{"concept_id":"geo.basic.angle_measure","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":%d,"pending_question":{"question":%q},"draft":"4","visual_draft":{"protractor_rotation":%d,"compare_left":2}}`, i+1, tc.prompt, tc.rotate)
		familyRequest(t, h, who, "POST", "/api/study/lesson-state", payload, 200)
		raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept=geo.basic.angle_measure", "", 200)
		var saved struct {
			State struct {
				Draft  string
				Visual map[string]int `json:"visual_draft"`
			}
		}
		if err := json.Unmarshal([]byte(raw), &saved); err != nil {
			t.Fatal(err)
		}
		v := saved.State.Visual
		if saved.State.Draft != "4" || v["protractor_rotation"] != tc.want || len(v) > 1 || (tc.want == 0 && len(v) != 0) {
			t.Fatalf("rotation %d on %q returned draft %q and %v, want %d", tc.rotate, tc.prompt, saved.State.Draft, v, tc.want)
		}
	}
}

func checkRoundingMark(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := h.profile(t, true)
	const prompt = "Round 84,806 to the nearest 1,000."
	for i, tc := range []struct{ question, mark, want string }{
		{prompt, "above", "above"},
		{prompt, "below", "below"}, // Preserve an incorrect mark without correcting it.
		{"Round 7500 to the nearest 1000.", "at", "at"},
		{prompt, "", ""},
		{prompt, "right", ""},
		{"Round 84,806 to the nearest 100.", "above", ""},
		{"Round 100,000 to the nearest 1,000.", "above", ""},
	} {
		payload := fmt.Sprintf(`{"concept_id":"arith.round.thousands","kp_index":0,"client_seq":%d,"pending_question":{"question":%q},"draft":"85","visual_draft":{"round_region":%q,"compare_left":2}}`, i+1, tc.question, tc.mark)
		familyRequest(t, h, who, "POST", "/api/study/lesson-state", payload, 200)
		raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept=arith.round.thousands", "", 200)
		var saved struct {
			State struct {
				Draft  string
				Visual map[string]any `json:"visual_draft"`
			}
		}
		if err := json.Unmarshal([]byte(raw), &saved); err != nil {
			t.Fatal(err)
		}
		mark, _ := saved.State.Visual["round_region"].(string)
		if mark != tc.want || saved.State.Draft != "85" || len(saved.State.Visual) > 1 || (tc.want == "" && saved.State.Visual != nil) {
			t.Fatalf("mark %q on %q returned %q and %v, want %q", tc.mark, tc.question, saved.State.Draft, saved.State.Visual, tc.want)
		}
	}
}

func checkBlankStrip(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := h.profile(t, true)
	const strip = "A strip has \\(\\frac{1}{2}\\) shaded. Write the same amount as a fraction with denominator 6."
	for i, tc := range []struct {
		prompt, draft string
		parts, want   int
	}{
		{strip, "", 6, 6}, {strip, "3/", 5, 5}, {strip, "", 24, 24},
		{strip, "", 1, 0}, {strip, "", 25, 0}, {strip, "", -1, 0},
		{"On a number line from 0 to 1, " + strip, "", 3, 0},
		{"Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 6.", "", 6, 0},
		{"Write a fraction that completes \\(\\frac{1}{2}\\) = ?/6.", "", 6, 0},
		{"Other prompt", "", 8, 0},
	} {
		body := fmt.Sprintf(`{"concept_id":"frac.basics.equivalent","kp_index":0,"client_seq":%d,"pending_question":{"question":%q},"draft":%q,"visual_draft":{"strip_parts":%d,"compare_left":2}}`, i+1, tc.prompt, tc.draft, tc.parts)
		familyRequest(t, h, who, "POST", "/api/study/lesson-state", body, 200)
		raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept=frac.basics.equivalent", "", 200)
		var saved struct {
			State struct {
				Draft  string
				Visual map[string]int `json:"visual_draft"`
			}
		}
		if err := json.Unmarshal([]byte(raw), &saved); err != nil {
			t.Fatal(err)
		}
		v := saved.State.Visual
		if saved.State.Draft != tc.draft || v["strip_parts"] != tc.want || len(v) > 1 || (tc.want == 0 && v != nil) {
			t.Errorf("strip %d on %q returned %q and %v, want %d", tc.parts, tc.prompt, saved.State.Draft, v, tc.want)
		}
	}
}

func TestGrade4VisualDraftCompareAndSubZerosSentinel(t *testing.T) {
	t.Run("blank-strip", checkBlankStrip)
	t.Run("rounding-mark", checkRoundingMark)
	t.Run("measure-rotation", checkMeasureRotation)
	t.Run("unfinished working boxes", checkLessonWorkingBoxes)
	h, _ := durableFixture(t, true)
	a := h.profile(t, true)
	b := h.profile(t, true)
	decodeBody := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal %q: %v", raw, err)
		}
		return out
	}

	// 1. frac.ops.compare: preserve exact shaded bars (including partial/wrong shading) and draft.
	compareQ := `Compare \(\frac{4}{5}\) and \(\frac{1}{4}\).`
	saveCompare := func(seq int, draft string, left, right int) map[string]any {
		t.Helper()
		payload := fmt.Sprintf(
			`{"concept_id":"frac.ops.compare","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":%d,"pending_question":{"question":%q},"draft":%q,"visual_draft":{"compare_left":%d,"compare_right":%d}}`,
			seq, compareQ, draft, left, right,
		)
		decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state", payload, 200))
		return lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=frac.ops.compare", "", 200)), "state")
	}

	stCmp := saveCompare(1, ">", 4, 1)
	vdCmp := lanternMapField(stCmp, "visual_draft")
	if lanternString(stCmp, "draft") != ">" || vdCmp["compare_left"] != float64(4) || vdCmp["compare_right"] != float64(1) {
		t.Fatalf("EU-04 compare restore mismatch: %v", stCmp)
	}
	// Partial/incorrect model (2/5 and 3/4) restores learner work, not the answer key.
	stPartial := saveCompare(2, "<", 2, 3)
	vdPartial := lanternMapField(stPartial, "visual_draft")
	if vdPartial["compare_left"] != float64(2) || vdPartial["compare_right"] != float64(3) {
		t.Fatalf("EU-04 partial compare bars mismatch: %v", stPartial)
	}
	// Out-of-range shading clamps to bar caps (5 and 4) and negatives clamp to 0.
	stClamp := saveCompare(3, ">", 99, -2)
	vdClamp := lanternMapField(stClamp, "visual_draft")
	if vdClamp["compare_left"] != float64(5) || vdClamp["compare_right"] != nil {
		t.Fatalf("EU-04 clamped compare bars mismatch: %v", stClamp)
	}
	// Explicit reset (0, 0) omits visual_draft while keeping typed draft untouched.
	stReset := saveCompare(4, ">", 0, 0)
	if _, hasVD := stReset["visual_draft"]; hasVD || lanternString(stReset, "draft") != ">" {
		t.Fatalf("EU-04 explicit compare reset should omit visual_draft: %v", stReset)
	}

	// 2. arith.sub.zeros: trading 700 -> 600 + 90 + 10 (1 H -> 10 T, 1 T -> 10 O) + partial "11".
	subQ := "What is 700 minus 584?"
	saveSub := func(seq int, q, draft string, th, hu, te int) map[string]any {
		t.Helper()
		payload := fmt.Sprintf(
			`{"concept_id":"arith.sub.zeros","kp_index":0,"consecutive":0,"answered":0,"correct":0,"client_seq":%d,"pending_question":{"question":%q},"draft":%q,"visual_draft":{"sub_trade_th":%d,"sub_trade_h":%d,"sub_trade_t":%d}}`,
			seq, q, draft, th, hu, te,
		)
		decodeBody(familyRequest(t, h, a, "POST", "/api/study/lesson-state", payload, 200))
		return lanternMapField(decodeBody(familyRequest(t, h, a, "GET", "/api/study/lesson-state?concept=arith.sub.zeros", "", 200)), "state")
	}

	stSub := saveSub(5, subQ, "11", 0, 1, 1)
	vdSub := lanternMapField(stSub, "visual_draft")
	if lanternString(stSub, "draft") != "11" || vdSub["sub_trade_h"] != float64(1) || vdSub["sub_trade_t"] != float64(1) {
		t.Fatalf("EU-04 sub zeros restore mismatch: %v", stSub)
	}
	// 3-digit prompt clamps sub_trade_th to 0 and sub_trade_h to initH (7).
	stSubClamp := saveSub(6, subQ, "11", 2, 99, 1)
	vdSubClamp := lanternMapField(stSubClamp, "visual_draft")
	if vdSubClamp["sub_trade_th"] != nil || vdSubClamp["sub_trade_h"] != float64(7) || vdSubClamp["sub_trade_t"] != float64(1) {
		t.Fatalf("EU-04 sub zeros 3-digit clamp mismatch: %v", stSubClamp)
	}
	// 4-digit prompt permits Th -> H -> T -> O cascade cleanly.
	stSub4 := saveSub(7, "What is 4,000 minus 1,458?", "25", 1, 1, 1)
	vdSub4 := lanternMapField(stSub4, "visual_draft")
	if vdSub4["sub_trade_th"] != float64(1) || vdSub4["sub_trade_h"] != float64(1) || vdSub4["sub_trade_t"] != float64(1) {
		t.Fatalf("EU-04 sub zeros 4-digit restore mismatch: %v", stSub4)
	}
	// Explicit reset (0,0,0) omits visual_draft cleanly.
	stSubReset := saveSub(8, subQ, "11", 0, 0, 0)
	if _, hasVD := stSubReset["visual_draft"]; hasVD {
		t.Fatalf("EU-04 sub zeros reset should omit visual_draft: %v", stSubReset)
	}

	// 3. Learner isolation: profile B sees neither compare nor sub-zeros bookmark from profile A.
	otherCmp := decodeBody(familyRequest(t, h, b, "GET", "/api/study/lesson-state?concept=frac.ops.compare", "", 200))
	if lanternBool(otherCmp, "active") {
		t.Fatalf("EU-04 cross-learner bookmark leak: %v", otherCmp)
	}
}

func checkLessonWorkingBoxes(t *testing.T) {
	h, _ := durableFixture(t, true)
	a, b := h.profile(t, true), h.profile(t, true)
	const endpoint = "/api/study/lesson-state"
	load := func(who restartIdentity, concept string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(familyRequest(t, h, who, "GET", endpoint+"?concept="+concept, "", 200)), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	seq := 0
	save := func(concept string, boxes map[string]any) map[string]any {
		t.Helper()
		seq++
		packed, err := json.Marshal(boxes)
		if err != nil {
			t.Fatal(err)
		}
		payload := fmt.Sprintf(`{"concept_id":%q,"kp_index":0,"client_seq":%d,"pending_question":{"question":"What is 847 ÷ 7? (enter a number)"},"draft":"12","visual_draft":{"scratch_boxes":%s,"compare_left":5}}`, concept, seq, packed)
		familyRequest(t, h, a, "POST", endpoint, payload, 200)
		state := lanternMapField(load(a, concept), "state")
		if lanternString(state, "draft") != "12" || lanternString(lanternMapField(state, "pending_question"), "question") != "What is 847 ÷ 7? (enter a number)" {
			t.Fatalf("lost pending item or answer draft: %v", state)
		}
		return state
	}

	const div = "arith.div.long"
	want := map[string]any{"h": "100", "t": "20"}
	got := save(div, map[string]any{"h": "100", "t": "20", "o": "", "step1": "other tool", "th": strings.Repeat("1", 201)})
	visual := lanternMapField(got, "visual_draft")
	if len(visual) != 1 || !reflect.DeepEqual(lanternMapField(visual, "scratch_boxes"), want) {
		t.Fatalf("division working boxes changed on resume: %v", visual)
	}
	if lanternBool(load(b, div), "active") {
		t.Fatal("working boxes crossed learners")
	}
	if _, ok := save(div, nil)["visual_draft"]; ok {
		t.Fatal("cleared calculation returned")
	}
	checkAllowedLessonBoxes(t)
}

func checkAllowedLessonBoxes(t *testing.T) {
	for concept, boxes := range map[string]map[string]string{
		"arith.div.long":        {"th": "1", "o": "2", "rem": "3"},
		"arith.mult.triple":     {"h": "001", "t": "20", "o": "0"},
		"arith.mult.two_by_two": {"tt": "300", "to": "12", "ot": "42", "oo": "18"},
		"arith.mult.area_model": {"to": "120"},
		"frac.mixed.sub":        {"cut": "1", "wholes": "2", "num": "16"},
		"arith.word.multi_step": {"step1": "7 x 6", "step2": "42 - 13", "step3": "29"},
		"prealg.func.rule":      {"4": "11", "7": "20"},
	} {
		got := lessonScratchBoxes(concept, boxes)
		if got == nil || !reflect.DeepEqual(got.ScratchBoxes, boxes) {
			t.Errorf("%s working boxes did not round-trip: %v", concept, got)
		}
	}
	for concept, boxes := range map[string]map[string]string{
		"arith.add.single": {"h": "123"},
		"prealg.func.rule": {"4": "123456", "8": "88"},
		"frac.mixed.sub":   {"cut": "0", "to": "1"},
	} {
		if lessonScratchBoxes(concept, boxes) != nil {
			t.Errorf("unrelated boxes accepted on %s", concept)
		}
	}
}
