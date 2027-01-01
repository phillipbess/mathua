package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func checkPracticeBatchVariation(t *testing.T) {
	t.Helper()
	// 1. Direct unit checks on g4DiversifyPracticeBatch:
	// preserves lead item, length and structural decision-tag variety even when
	// varied problems legitimately share the same answer, permits same-answer
	// neighbors on untagged binary/comparison pools and preserves depleted pools.
	pool := []generator.Problem{
		{Question: "q1", Answer: "12", Facts: map[string]string{"kind": "mult_larger"}},
		{Question: "q2", Answer: "18", Facts: map[string]string{"kind": "mult_larger"}},
		{Question: "q3", Answer: "12", Facts: map[string]string{"kind": "add_larger"}},
		{Question: "q4", Answer: "12", Facts: map[string]string{"kind": "find_mult"}},
	}
	got := g4DiversifyPracticeBatch(pool, 3)
	if len(got) != 3 || got[0].Question != "q1" {
		t.Fatalf("diversifier must keep lead item and length 3: %+v", got)
	}
	if got[1].Question != "q3" || got[1].Facts["kind"] == got[0].Facts["kind"] {
		t.Fatalf("diversifier should vary decision tag even when answer matches lead: %+v", got)
	}
	// Untagged binary pool must NOT skip a natural same-answer neighbor to force alternation.
	binPool := []generator.Problem{
		{Question: "Is 96 divisible by 6?", Answer: "Yes"},
		{Question: "Is 78 divisible by 6?", Answer: "Yes"},
		{Question: "Is 76 divisible by 6?", Answer: "No"},
	}
	binGot := g4DiversifyPracticeBatch(binPool, 2)
	if len(binGot) != 2 || binGot[0].Answer != "Yes" || binGot[1].Answer != "Yes" {
		t.Fatalf("diversifier forced binary answer alternation on untagged pool: %+v", binGot)
	}
	// Comparison "op" tag must NOT be treated as a decision tag to force symbol alternation.
	cmpPool := []generator.Problem{
		{Question: "c1", Answer: "greater than (>)", Facts: map[string]string{"op": ">"}},
		{Question: "c2", Answer: "greater than (>)", Facts: map[string]string{"op": ">"}},
		{Question: "c3", Answer: "less than (<)", Facts: map[string]string{"op": "<"}},
	}
	cmpGot := g4DiversifyPracticeBatch(cmpPool, 2)
	if len(cmpGot) != 2 || cmpGot[0].Question != "c1" || cmpGot[1].Question != "c2" {
		t.Fatalf("diversifier forced symbol alternation via Facts[op]: %+v", cmpGot)
	}
	// Depleted single-answer pool never drops items.
	sameAns := []generator.Problem{
		{Question: "s1", Answer: "5"},
		{Question: "s2", Answer: "5"},
		{Question: "s3", Answer: "5"},
	}
	if out := g4DiversifyPracticeBatch(sameAns, 3); len(out) != 3 {
		t.Fatalf("depleted single-answer pool shrank batch from 3 to %d", len(out))
	}
	if out := g4DiversifyPracticeBatch(pool, -1); out != nil {
		t.Fatalf("negative count must return nil, got %+v", out)
	}

	// 2. Fail-first negative controls and live HTTP semantic transition checks
	// across primary (712000-712099) and held-out (834311-834410) seed sets.
	checkP1TransitionOracleNegativeControls(t)
	h, restart := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	h, _ = runGrade4AccelPlacement(t, h, restart, who, 0, func(_, _ string, _ int) (bool, float64) {
		return true, 4.0
	})
	now := time.Now().UTC()
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID:     id,
		ConceptID:     "arith.factor.find",
		Status:        string(mastery.StatusMastered),
		WeaknessScore: 0.05,
		Attempts:      4,
		Streak:        4,
		SM2EFactor:    2.5,
		LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	checkP1LiveSemanticTransitions(t, h, who)
	for _, tc := range []struct {
		cid string
		kp  int
	}{
		{"arith.div.remainder", 1},
		{"frac.basics.equivalent", 1},
	} {
		url := fmt.Sprintf("/api/lessons/%s/practice?count=4&kp_ordinal=%d&seed=4207", tc.cid, tc.kp)
		raw := familyRequest(t, h, who, http.MethodGet, url, "", http.StatusOK)
		var resp struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(raw), &resp); err != nil {
			t.Fatalf("decode practice %s: %v", tc.cid, err)
		}
		if len(resp.Questions) != 4 {
			t.Fatalf("practice %s returned %d items, want 4", tc.cid, len(resp.Questions))
		}
		seenStem := map[string]bool{}
		for _, item := range resp.Questions {
			st := generator.QuestionStem(item.Question)
			if seenStem[st] {
				t.Fatalf("practice %s returned duplicate stem inside 4-item batch: %q", tc.cid, item.Question)
			}
			seenStem[st] = true
		}
	}
}

func checkTypicalFourthGraderProfile(t *testing.T) {
	t.Helper()
	h, restart := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(cid, _ string, _ int) (bool, float64) {
		// Selective gaps in subtraction across zeros and fraction comparison;
		// solid on rounding and multiplication.
		if cid == "arith.sub.zeros" || cid == "frac.ops.compare" {
			return false, 6.0
		}
		return true, 4.5
	})
	if tr.firstNextCID != "arith.sub.zeros" && tr.firstNextCID != "frac.ops.compare" &&
		!strings.HasPrefix(tr.firstNextCID, "arith.sub.") && !strings.HasPrefix(tr.firstNextCID, "frac.") {
		t.Fatalf("typical learner with selective gaps should target subtraction or fraction gap first, got %q (%v)",
			tr.firstNextCID, tr.firstFiveCIDs)
	}
	if tr.probedConcepts["arith.div.basic"] {
		t.Fatalf("typical learner with subtraction gap should not expand division gateway: %v", tr.probeOrder)
	}
}

func checkPersistentMisconceptionProfile(t *testing.T) {
	t.Helper()
	h, _ := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	now := time.Now().UTC()
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID:     id,
		ConceptID:     "arith.place.tens",
		Status:        string(mastery.StatusMastered),
		WeaknessScore: 0.05,
		Attempts:      4,
		Streak:        4,
		SM2EFactor:    2.5,
		LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	// Four consecutive misses on real server-served arith.place.hundreds items
	// trigger non-leaking diagnosis and engage the daily 4-miss cooldown so
	// persistent difficulty cannot trap the learner in endless practice.
	for i := 1; i <= 4; i++ {
		pRaw := familyRequest(t, h, who, http.MethodGet,
			fmt.Sprintf("/api/lessons/arith.place.hundreds/practice?count=1&kp_ordinal=1&seed=%d", 9100+i), "", http.StatusOK)
		var pResp struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(pRaw), &pResp); err != nil || len(pResp.Questions) == 0 {
			t.Fatalf("fetch miss %d question failed: %v (%s)", i, err, pRaw)
		}
		q := pResp.Questions[0].Question
		correctAns, ok := vc2x2PureSolve("arith.place.hundreds", q)
		if !ok {
			t.Fatalf("solver failed on arith.place.hundreds: %q", q)
		}
		wrongAns := "99999"
		body, _ := json.Marshal(map[string]any{
			"concept_id":    "arith.place.hundreds",
			"question":      q,
			"answer":        wrongAns,
			"elapsed":       5.0,
			"submission_id": fmt.Sprintf("persist-miss-%d", i),
			"kp_ordinal":    1,
		})
		raw := familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(body), http.StatusOK)
		var res struct {
			Correct        bool   `json:"correct"`
			Feedback       string `json:"feedback"`
			Diagnosis      string `json:"diagnosis"`
			CooldownActive bool   `json:"cooldown_active"`
		}
		if err := json.Unmarshal([]byte(raw), &res); err != nil {
			t.Fatalf("decode miss %d: %v", i, err)
		}
		if res.Correct {
			t.Fatalf("wrong hundreds answer %s must not pass for %q", wrongAns, q)
		}
		cue := strings.TrimSpace(res.Diagnosis)
		if cue == "" {
			cue = strings.TrimSpace(res.Feedback)
		}
		if cue == "" || strings.Contains(cue, "is "+correctAns+".") {
			t.Fatalf("miss %d cue weak or leaky (want != %s): %q", i, correctAns, cue)
		}
		if i == 4 && !res.CooldownActive {
			t.Fatalf("4th consecutive practice miss must engage daily cooldown to prevent endless mandatory practice")
		}
	}
	nextMap := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	prim, _ := nextMap["primary"].(map[string]any)
	if prim == nil {
		t.Fatalf("expected non-nil /api/next primary recommendation after cooldown")
	}
	if cid, _ := prim["conceptId"].(string); cid == "arith.place.hundreds" {
		t.Fatalf("cooled concept arith.place.hundreds must yield to an alternative on /api/next")
	}
}

func checkReturningAfterBreakProfile(t *testing.T) {
	t.Helper()
	h, _ := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	now := time.Now().UTC()
	overdue := now.AddDate(0, 0, -14)
	dueTopics := []string{
		"arith.add.single", "arith.add.double", "arith.add.carry", "arith.add.triple",
		"arith.sub.single", "arith.sub.double", "arith.sub.borrow", "arith.place.tens",
		"arith.place.hundreds", "arith.mult.concept",
	}
	for _, cid := range dueTopics {
		if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID:     id,
			ConceptID:     cid,
			Status:        string(mastery.StatusMastered),
			WeaknessScore: 0.05,
			Attempts:      4,
			Streak:        4,
			SM2EFactor:    2.5,
			LastAttempted: &overdue,
			LastReviewed:  &overdue,
			NextReviewDue: &overdue,
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Before completing 6 reviews today, /api/next serves review first.
	before := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	if prim, _ := before["primary"].(map[string]any); prim == nil || prim["kind"] != "review" {
		t.Fatalf("returning learner with 10 overdue reviews should start with review, got %+v", before["primary"])
	}
	// Log Grade4DailyReviewCap (6) completed reviews today; /api/next must now
	// yield to eligible lesson work rather than flooding the full session with reviews.
	sess, err := h.app.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < engine.Grade4DailyReviewCap; i++ {
		if _, err := h.app.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID,
			StudentID: id,
			ConceptID: dueTopics[i],
			Source:    engine.TaskReview,
			Correct:   true,
			Timestamp: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	after := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	if prim, _ := after["primary"].(map[string]any); prim == nil || prim["kind"] == "review" {
		t.Fatalf("after %d reviews today, returning learner must yield to eligible Grade 4 learning, got %+v",
			engine.Grade4DailyReviewCap, after["primary"])
	}
}

// TestGrade4EightProfileAdaptiveEfficiencySentinel verifies all eight learner
// profiles from the Instructional Depth and Adaptive Efficiency sprint plus
// consecutive-item practice variation:
//  1. Significantly behind (multi-strand foundational support)
//  2. Typical fourth grader (selective gaps)
//  3. Advanced fourth grader (prompt Core Grade 4 entry, zero foundational detours)
//  4. Uneven learner (strand-specific acceleration)
//  5. Careless but capable (single slip avoids deep chain)
//  6. Persistent misconception (non-leaking cue + 4-miss daily cooldown boundary)
//  7. Strong conceptual reasoning, weak fluency (targeted fluency support)
//  8. Fast learner returning after a break (daily review cap yields to learning)
func TestGrade4EightProfileAdaptiveEfficiencySentinel(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	t.Run("practice_batch_variation", checkPracticeBatchVariation)
	t.Run("profile_1_significantly_behind", func(t *testing.T) {
		h, restart := openAccelFixture(t)
		tok, id := quizGuest(t, h.mux)
		who := restartIdentity{ID: id, Token: tok}
		_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(_, _ string, _ int) (bool, float64) {
			return false, 6.0
		})
		if tr.probedConcepts["arith.div.basic"] || concepts.IsGrade4Core(tr.firstNextCID) {
			t.Fatalf("profile 1 significantly behind must stay foundational without acceleration: first=%q order=%v",
				tr.firstNextCID, tr.probeOrder)
		}
	})
	t.Run("profile_2_typical_fourth_grader", checkTypicalFourthGraderProfile)
	t.Run("profile_3_advanced_fourth_grader", checkAdvancedAccelProfile)
	t.Run("profile_4_uneven_learner", checkUnevenAccelProfile)
	t.Run("profile_5_careless_but_capable", func(t *testing.T) {
		h, restart := openAccelFixture(t)
		tok, id := quizGuest(t, h.mux)
		who := restartIdentity{ID: id, Token: tok}
		slipped := false
		_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(cid, _ string, _ int) (bool, float64) {
			if cid == "arith.round.thousands" && !slipped {
				slipped = true
				return false, 4.0
			}
			return true, 4.0
		})
		if tr.firstNextCID != "arith.round.thousands" {
			t.Fatalf("profile 5 careless slip should target arith.round.thousands directly, got %q", tr.firstNextCID)
		}
	})
	t.Run("profile_6_persistent_misconception", checkPersistentMisconceptionProfile)
	t.Run("profile_7_strong_reasoning_weak_fluency", checkWeakFluencyProfile)
	t.Run("profile_8_returning_after_break", checkReturningAfterBreakProfile)
}
