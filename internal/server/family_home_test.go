package server

import (
	"encoding/json"
	"fmt"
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

	// Save Section 2 progress on Four-digit addition including exact pending question and typed draft.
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
	if view.Resume != "study" || view.Href != "/learn?concept=arith.add.four_digit" || view.Title != "Four-digit addition" {
		t.Fatalf("expected Home to resume active Four-digit addition lesson, got %+v", view)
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
