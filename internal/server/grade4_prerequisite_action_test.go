package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// A completed wall can still be a prerequisite. Opening its explanation
// cannot stand in for a new assignment. Exercise every direct child in the DAG.
func TestGrade4PrerequisiteActionSentinel(t *testing.T) {
	h, reopen := durableFixture(t, true)
	who := quietQueueLearner(t, h)
	now := time.Now().UTC().Add(-time.Minute)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{StudentID: who.ID, ConceptID: productConcept, Status: "PRACTICING", Streak: 2, Attempts: 3, LastAttempted: &now}); err != nil {
		t.Fatal(err)
	}
	children := []string{}
	for _, c := range h.app.eng.GetDAG().Order() {
		if !concepts.IsGrade4Approved(c.ID) {
			continue
		}
		for _, p := range c.Prerequisites {
			if p == productConcept {
				children = append(children, c.ID)
			}
		}
	}
	if len(children) < 10 {
		t.Fatalf("expected at least the ten direct Lantern dependents, got %v", children)
	}
	check := func(cid, want string) {
		t.Helper()
		raw := familyRequest(t, h, who, "GET", "/api/lessons/"+cid+"/readiness", "", 200)
		var out struct {
			Eligible      bool
			Prerequisites []struct {
				ConceptID, PracticeHold string
				Met, Eligible           bool
				MinimumMore             int
			}
		}
		if json.Unmarshal([]byte(raw), &out) != nil || out.Eligible {
			t.Fatalf("%s bypassed prerequisites: %s", cid, raw)
		}
		for _, p := range out.Prerequisites {
			if p.ConceptID == productConcept {
				if p.Met || !p.Eligible || p.PracticeHold != want || p.MinimumMore != 0 {
					t.Errorf("%s wall availability %+v, want hold %q", cid, p, want)
				}
				return
			}
		}
		t.Fatalf("no wall for %s", cid)
	}
	check("arith.mult.area_model", "")
	session, err := h.db.CreateSession(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 4, 8} {
		f := quiz.LanternForms[n]
		value := fmt.Sprint(f.Rows * f.Width)
		if f.Dimension == quiz.Reasoning {
			value = fmt.Sprintf("(%d x %d) + (%d x %d)", f.Rows, f.Width-f.Width%10, f.Rows, f.Width%10)
		}
		now = now.Add(time.Second)
		if _, err = h.db.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: who.ID, ConceptID: productConcept, Source: "quiz", Question: f.Prompt(), Expected: value, Answer: value, Correct: true, Timestamp: now}); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.app.saveLanternPage(who.ID, lanternPage{Step: "done"}); err != nil {
		t.Fatal(err)
	}
	if !h.app.grade4HasIndependentMastery(who.ID, productConcept) {
		t.Fatal("need independent star")
	}
	before := captureGrade4Storage(t, h.app, who.ID)
	for _, cid := range children {
		check(cid, "round_complete")
	}
	// Refusals at initial entry and after a stale submission need the
	// same action metadata. Neither may award an answer or an unlock.
	for _, request := range []struct{ method, path, body string }{
		{"GET", "/api/lessons/arith.mult.area_model/practice", ""},
		{"POST", "/api/study/answer", "{\"concept_id\":\"arith.mult.area_model\",\"answer\":\"12\",\"elapsed\":5,\"question\":\"3 x 4 = ?\",\"submission_id\":\"locked-wall\"}"},
	} {
		response := familyRequest(t, h, who, request.method, request.path, request.body, 403)
		if !strings.Contains(response, "round_complete") || !strings.Contains(response, "TOPIC_LOCKED") {
			t.Fatalf("missing hold from %s: %s", request.path, response)
		}
	}
	h = reopen()
	check("arith.mult.area_model", "round_complete")
	assertGrade4StorageUnchanged(t, h.app, who.ID, before)
	// Other lessons on a break must be distinguishable from today's available work.
	seedQuizLearned(t, h.db, who.ID, "arith.div.basic", "PRACTICING", 0.5)
	for i := 0; i < 4; i++ {
		if _, err = h.db.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: who.ID, ConceptID: "arith.div.basic", Source: "practice", Question: fmt.Sprintf("%d / 2 = ?", 2*i+2), Correct: false, Timestamp: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
	}
	raw := familyRequest(t, h, who, "GET", "/api/lessons/arith.div.remainder/readiness", "", 200)
	var out struct {
		Prerequisites []struct {
			ConceptID, PracticeHold string
			MinimumMore             int
		}
	}
	if err = json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	cooled := false
	for _, p := range out.Prerequisites {
		if p.ConceptID == "arith.div.basic" {
			cooled = p.PracticeHold == "cooldown" && p.MinimumMore == 0
		}
	}
	if !cooled {
		t.Errorf("cooldown cannot invite more practice: %s", raw)
	}

	// A new learner still gets the real lesson. Nothing leaks between households.
	other := h.profile(t, true)
	for _, id := range h.app.eng.GetDAG().Concept(productConcept).Prerequisites {
		seedQuizLearned(t, h.db, other.ID, id, "MASTERED", 1)
	}
	who = other
	check("arith.mult.area_model", "")
}

// Use native lesson-check submissions, including reasoning, instead of setting
// status from the star. A fresh opportunity must actually open a dependent.
func TestGrade4PrerequisiteProofSentinel(t *testing.T) {
	s, mux, token, id := lessonFixture(t)
	complete := func(first, application string, onesN int) {
		t.Helper()
		q1 := openLessonCheck(t, mux, token)
		q2 := answerLesson(t, mux, token, q1, first)
		choice, counts := chooseFiveRows(t, q2, onesN)
		q3 := quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, q2, "", choice, counts...), token)
		done := answerLesson(t, mux, token, q3, application)
		if !lanternBool(done, "done") || !lanternBool(done, "correct") {
			t.Fatal("native check did not complete correctly")
		}
	}
	complete("92", "154", 6)
	assertProgress := func(count int, eligible bool) {
		t.Helper()
		rows, err := s.repo.GetRecentAttemptsForConcept(id, productConcept, 20)
		if err != nil || len(rows) != count {
			t.Fatalf("got %d attempts, want %d: %v", len(rows), count, err)
		}
		unique := map[string]bool{}
		for _, row := range rows {
			if !row.Correct || row.Source != "quiz" || unique[row.Question] {
				t.Fatalf("need distinct independent successes: %s", row.Question)
			}
			unique[row.Question] = true
		}
		el, err := s.eng.EligibilityFor(id, "arith.mult.area_model")
		if err != nil || el.Eligible != eligible || !s.grade4HasIndependentMastery(id, productConcept) {
			t.Fatalf("after %d attempts, eligibility %+v, error %v", count, el, err)
		}
	}
	assertProgress(3, false)
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	assertProofWindow(t, s, id, rows)
	if forms, err := s.availableLanternForms(id); err != nil || len(forms) != 0 {
		t.Fatalf("first star must not immediately repeat the lesson check: %v, %v", forms, err)
	}
	// A graded response elsewhere separates the two checks. Reloads and
	// guided saves cannot supply this signal or change the earned evidence.
	session, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.repo.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: id, ConceptID: "arith.factor.find", Source: "practice", Question: "List all factors of 23.", Answer: "1,23", Correct: true, Timestamp: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	before := captureGrade4Storage(t, s, id)
	for i := 0; i < 2; i++ {
		forms, err := s.availableLanternForms(id)
		if err != nil || len(forms) != 3 || forms[0] != quiz.LanternForms[1] || forms[1] != quiz.LanternForms[5] || forms[2] != quiz.LanternForms[9] {
			t.Fatalf("stuck after the first star: fresh opportunity %v, error %v", forms, err)
		}
	}
	assertGrade4StorageUnchanged(t, s, id, before)
	complete("72", "176", 4)
	assertProgress(6, true)
	if forms, err := s.availableLanternForms(id); err != nil || len(forms) > 0 {
		t.Fatalf("no extra work after unlocking: %v, %v", forms, err)
	}
}

// Model a local midnight, a protected gap and the final short batch without
// changing the machine clock or introducing attempts into the real check.
func assertProofWindow(t *testing.T, s *Server, id string, history []storage.AttemptEntry) {
	t.Helper()
	zone := time.FixedZone("family", -5*3600)
	last := time.Date(2030, 1, 1, 23, 58, 0, 0, zone)
	before, after := last.Add(time.Minute), last.Add(3*time.Minute)
	var rows []storage.AttemptEntry
	for _, a := range history {
		if a.ConceptID == productConcept {
			a.Timestamp = last
			rows = append(rows, a)
		}
	}
	check := func(now time.Time, want int, extra ...storage.AttemptEntry) {
		t.Helper()
		got, err := s.lanternProofSlots(id, append(rows, extra...), now)
		if err != nil || got != want {
			t.Fatalf("got %d fresh slots, want %d: %v", got, want, err)
		}
	}
	check(before, 0)
	check(after, 3)
	other := storage.AttemptEntry{ConceptID: "arith.factor.find", Source: "diagnostic", Timestamp: before}
	check(before, 0, other)
	other.Source = "practice"
	check(before, 3, other)
	other.Timestamp = after
	check(before, 0, other)
	extra := storage.AttemptEntry{ConceptID: productConcept, Source: "quiz", Timestamp: after}
	check(before, 0, extra)
	extra.Timestamp = last.Add(-time.Hour)
	check(after, 2, extra)
	check(after, 1, extra, extra)
	// Six attempts are necessary, not sufficient. A learner still practicing
	// after earlier mistakes needs a path to replace stale evidence too.
	check(after, 1, extra, extra, extra)
}
