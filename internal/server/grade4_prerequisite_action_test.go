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
	raw := familyRequest(t, h, who, "GET", "/api/lessons/arith.dec.intro/readiness", "", 200)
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
