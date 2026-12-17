package engine

import (
	"fmt"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestEligibilityFor_FreshLearner(t *testing.T) {
	e := testEngine(t)
	st, err := e.CreateStudent("placement-learner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}

	root, err := e.EligibilityFor(st.ID, "a")
	if err != nil {
		t.Fatalf("eligibility a: %v", err)
	}
	if !root.Eligible || root.State != scheduler.StateUnlocked {
		t.Errorf("a = %+v, want eligible unlocked (no prerequisites)", root)
	}

	child, err := e.EligibilityFor(st.ID, "b")
	if err != nil {
		t.Fatalf("eligibility b: %v", err)
	}
	if child.Eligible || child.State != scheduler.StateLocked {
		t.Errorf("b = %+v, want locked (a unseen)", child)
	}
	if child.Reason != "missing_prerequisites" {
		t.Errorf("b.reason = %q, want missing_prerequisites", child.Reason)
	}
	if len(child.Prerequisites) != 1 || child.Prerequisites[0].Met {
		t.Errorf("b.prerequisites = %+v, want a marked unmet", child.Prerequisites)
	}
}

// A MASTERED row with no review timestamp (legacy or freshly seeded) reads
// as DECAYING, never as fresh mastery: GetProgress applies decay on read,
// and a missing date is the stalest possible signal.
func TestGetProgress_DecaysFromMasteryWhenNoReviewClock(t *testing.T) {
	// A concept mastered through study has no review timestamp until its first
	// review. The decay clock must start at mastery: treating the missing clock
	// as 999 days called every freshly mastered concept due, while the
	// scheduler treated the same row as fresh and never offered it.
	e := testEngine(t)
	st, err := e.CreateStudent("legacy-mastered")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	fresh := time.Now().UTC().Add(-time.Hour)
	stale := time.Now().UTC().AddDate(0, 0, -30)
	for id, masteredAt := range map[string]time.Time{"a": fresh, "b": stale} {
		if err := e.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: id, Status: "MASTERED", Streak: 5,
			MasteredAt: &masteredAt,
		}); err != nil {
			t.Fatalf("seed mastery %s: %v", id, err)
		}
	}
	got, err := e.GetProgress(st.ID)
	if err != nil {
		t.Fatalf("get progress: %v", err)
	}
	if got["a"].Status != "MASTERED" {
		t.Errorf("fresh mastery status = %q, want MASTERED", got["a"].Status)
	}
	if got["b"].Status != "DECAYING" {
		t.Errorf("stale mastery status = %q, want DECAYING", got["b"].Status)
	}
}

// Placement seeds reachability, never mastery: a diagnostic-correct concept
// unlocks its successor for starting while still reporting zero mastered
// concepts. This is the property the whole post-diagnostic flow rests on.
func TestApplyGoalResults_PlacementUnlocksWithoutMastery(t *testing.T) {
	e := testEngine(t)
	st, err := e.CreateStudent("placed-learner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	session := &diagnostic.Session{
		StudentID: st.ID,
		Attempts:  []diagnostic.Attempt{{ConceptID: "a", Correct: true, Fast: true}},
	}
	if err := e.ApplyGoalResults(st.ID, session); err != nil {
		t.Fatalf("apply placement: %v", err)
	}

	// The seeded row is placement, not mastery.
	progress, err := e.repo.GetAllProgress(st.ID)
	if err != nil {
		t.Fatalf("get progress: %v", err)
	}
	ap := progress["a"]
	if ap == nil || !ap.PlacementSeeded {
		t.Fatalf("a progress = %+v, want PlacementSeeded", ap)
	}
	if ap.Status == "MASTERED" {
		t.Errorf("placement wrote mastery: status = %q", ap.Status)
	}

	// The successor is now startable.
	child, err := e.EligibilityFor(st.ID, "b")
	if err != nil {
		t.Fatalf("eligibility b: %v", err)
	}
	if !child.Eligible || child.State != scheduler.StateUnlocked {
		t.Errorf("b = %+v, want eligible unlocked via placement", child)
	}
}

// Conditionally completed concepts from the diagnostic report seed reachability
// as PRACTICING, unlocking their successors at the frontier. A struggle on the
// successor demotes the provisional prerequisite to LEARNING, which relocks
// dependent progress until remedial practice certifies it.
func TestApplyDiagnosticReport_SuccessorIsEligibleUntilFallbackDemotion(t *testing.T) {
	e := testEngine(t)
	st, err := e.CreateStudent("placed-diagnostic-learner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}

	report := &diagnostic.DiagnosticReport{
		ConditionallyCompleted: []string{"Concept A"},
	}
	if err := e.ApplyDiagnosticReport(st.ID, report); err != nil {
		t.Fatalf("apply diagnostic report: %v", err)
	}

	// Prerequisite a is seeded PRACTICING with placement and provisional flags.
	pa, err := e.repo.GetProgress(st.ID, "a")
	if err != nil || pa == nil {
		t.Fatalf("get progress a: %v", err)
	}
	if pa.Status != "PRACTICING" || !pa.PlacementSeeded || !pa.IsProvisional {
		t.Fatalf("a progress = %+v, want PRACTICING with placement and provisional flags", pa)
	}

	// Successor b is unlocked and startable.
	child, err := e.EligibilityFor(st.ID, "b")
	if err != nil {
		t.Fatalf("eligibility b: %v", err)
	}
	if !child.Eligible || child.State != scheduler.StateUnlocked {
		t.Fatalf("b = %+v, want eligible unlocked via placement", child)
	}

	// Learner struggles on b: provisional fallback demotes prerequisite a.
	demoted, err := e.CheckProvisionalFallback(st.ID, "b")
	if err != nil {
		t.Fatalf("check fallback: %v", err)
	}
	if len(demoted) == 0 || demoted[0] != "a" {
		t.Fatalf("expected demoted a, got %v", demoted)
	}

	// Demoted prerequisite a is now LEARNING with elevated weakness.
	paAfter, err := e.repo.GetProgress(st.ID, "a")
	if err != nil || paAfter == nil {
		t.Fatalf("get progress a after fallback: %v", err)
	}
	if paAfter.Status != "LEARNING" || paAfter.WeaknessScore != 0.8 {
		t.Fatalf("a progress after demotion = %+v, want LEARNING and weakness 0.8", paAfter)
	}

	// Successor b is now relocked until a is remediated.
	childAfter, err := e.EligibilityFor(st.ID, "b")
	if err != nil {
		t.Fatalf("eligibility b after fallback: %v", err)
	}
	if childAfter.Eligible || childAfter.State == scheduler.StateUnlocked {
		t.Fatalf("b after fallback = %+v, want locked due to demoted prerequisite", childAfter)
	}
}

// chainEngine is a three-level chain, a -> b -> c, which is the shape the
// closure seeding has to cross: probing c leaves two foundations unprobed.
func chainEngine(t *testing.T) *Engine {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "Concept A", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "b", Label: "Concept B", Domain: "d", GradingType: "numeric", Prerequisites: []string{"a"},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "c", Label: "Concept C", Domain: "d", GradingType: "numeric", Prerequisites: []string{"b"},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("build chain DAG: %v", err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	for _, id := range []string{"a", "b", "c"} {
		reg.Register(id, &testGen{answer: "42"})
	}
	return New(store, d, reg, nil, nil)
}

// The diagnostic samples a large prerequisite closure, so the foundations below
// a probed concept are usually never asked. They must still be reachable
// afterwards, or the learner sees an unlocked concept whose definitions they
// cannot study.
func TestApplyGoalResults_SeedsPlacementForUnprobedPrerequisites(t *testing.T) {
	e := chainEngine(t)
	st, err := e.CreateStudent("unprobed-foundations")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}

	session := &diagnostic.Session{
		StudentID: st.ID,
		Attempts:  []diagnostic.Attempt{{ConceptID: "c", Correct: true, Fast: true}},
	}
	if err := e.ApplyGoalResults(st.ID, session); err != nil {
		t.Fatalf("apply placement: %v", err)
	}

	progress, err := e.repo.GetAllProgress(st.ID)
	if err != nil {
		t.Fatalf("get progress: %v", err)
	}
	for _, id := range []string{"a", "b"} {
		p := progress[id]
		if p == nil {
			t.Fatalf("%s has no row, so it stays locked", id)
		}
		if !p.PlacementSeeded {
			t.Errorf("%s PlacementSeeded = false, want true", id)
		}
		if p.Status != "UNSEEN" {
			t.Errorf("%s status = %q, want UNSEEN (placement is not evidence)", id, p.Status)
		}
		if p.LastAttempted != nil {
			t.Errorf("%s LastAttempted is set, but the diagnostic never asked it", id)
		}
	}
	if progress["c"].Status != "PRACTICING" {
		t.Errorf("c status = %q, want PRACTICING", progress["c"].Status)
	}

	for _, id := range []string{"a", "b"} {
		el, err := e.EligibilityFor(st.ID, id)
		if err != nil {
			t.Fatalf("eligibility %s: %v", id, err)
		}
		if !el.Eligible || el.State != scheduler.StateUnlocked {
			t.Errorf("%s = %+v, want eligible unlocked", id, el)
		}
	}
	if el, err := e.EligibilityFor(st.ID, "c"); err != nil || !el.Eligible {
		t.Errorf("c = %+v, %v, want eligible after being probed", el, err)
	}
	for id, p := range progress {
		if p.Status == "MASTERED" {
			t.Errorf("%s was seeded as MASTERED; placement must never write mastery", id)
		}
	}
}

// Seeding must not touch a foundation the learner has already practised, even
// when it sits below a probed concept.
func TestApplyGoalResults_DoesNotReseedPracticedPrerequisite(t *testing.T) {
	e := chainEngine(t)
	st, err := e.CreateStudent("practised-foundation")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	if err := e.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID:     st.ID,
		ConceptID:     "a",
		Status:        "PRACTICING",
		Streak:        4,
		BestStreak:    4,
		Attempts:      9,
		SM2EFactor:    2.6,
		WeaknessScore: 0.2,
	}); err != nil {
		t.Fatalf("seed practised row: %v", err)
	}

	session := &diagnostic.Session{
		StudentID: st.ID,
		Attempts:  []diagnostic.Attempt{{ConceptID: "c", Correct: true, Fast: true}},
	}
	if err := e.ApplyGoalResults(st.ID, session); err != nil {
		t.Fatalf("apply placement: %v", err)
	}

	a, err := e.repo.GetProgress(st.ID, "a")
	if err != nil {
		t.Fatalf("get a: %v", err)
	}
	if a.Status != "PRACTICING" || a.Streak != 4 || a.Attempts != 9 || a.PlacementSeeded {
		t.Errorf("practised prerequisite was rewritten: %+v", a)
	}
}

// The same native eligibility check must distinguish an untested ancestor
// from a prerequisite the learner actually had a chance to try.
func TestGrade4PlacementPrerequisites(t *testing.T) {
	for _, tc := range []struct {
		name, flag, probed string
		correct, want      bool
	}{
		{"ordinary placement", "0", "a", false, true},
		{"unprobed ancestor", "1", "b", true, true},
		{"uncertain prerequisite", "1", "a", false, false},
		{"demonstrated prerequisite", "1", "a", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MATHUA_GRADE4", tc.flag)
			e := testEngine(t)
			student, err := e.CreateStudent("test")
			if err != nil {
				t.Fatal(err)
			}
			session := &diagnostic.Session{StudentID: student.ID, Attempts: []diagnostic.Attempt{
				{ConceptID: tc.probed, Correct: tc.correct, DontKnow: !tc.correct, Fast: tc.correct},
			}}
			if err := e.ApplyGoalResults(student.ID, session); err != nil {
				t.Fatal(err)
			}
			before, err := e.repo.GetProgress(student.ID, "a")
			if err != nil || before == nil || !before.PlacementSeeded || before.Attempts != 0 || before.MasteredAt != nil {
				t.Fatalf("placement should preserve its ordinary record: %+v %v", before, err)
			}
			next, err := e.EligibilityFor(student.ID, "b")
			if err != nil {
				t.Fatal(err)
			}
			if next.Eligible != tc.want || len(next.Prerequisites) != 1 || next.Prerequisites[0].Met != tc.want {
				t.Fatalf("eligibility = %+v, want %v", next, tc.want)
			}
		})
	}
}

// TestRemedialQueueClearsInMemoryWithoutRestart reproduces the VSY6 infinite
// prerequisite loop where CheckProvisionalFallback halted an in-memory session
// with a demoted prerequisite, and later mastering that prerequisite cleared
// SQLite remedial_queue via studyEffectRemoveRemedial without clearing
// as.remedialQueue / as.halted until restart.
func TestRemedialQueueClearsInMemoryWithoutRestart(t *testing.T) {
	e := chainEngine(t)
	st, err := e.CreateStudent("vsy6-remedial-clear")
	if err != nil {
		t.Fatal(err)
	}
	// Seed a as provisional PRACTICING via diagnostic report (mirroring placement fallback).
	if err := e.ApplyDiagnosticReport(st.ID, &diagnostic.DiagnosticReport{
		ConditionallyCompleted: []string{"Concept A"},
	}); err != nil {
		t.Fatal(err)
	}
	// Create an active in-memory session for this student on b.
	sess, err := e.repo.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.mu.Lock()
	e.sessions[sess.ID] = &activeSession{studentID: st.ID, conceptID: "b"}
	e.mu.Unlock()
	// Demote provisional prerequisite a: sets in-memory as.halted=true and as.remedialQueue=["a"].
	demoted, err := e.CheckProvisionalFallback(st.ID, "b")
	if err != nil || len(demoted) != 1 || demoted[0] != "a" {
		t.Fatalf("expected demoted [a], got %v (%v)", demoted, err)
	}
	// Before mastery, legitimate remediation MUST still surface prerequisite a.
	recBefore, err := e.RecommendNext(st.ID, nil)
	if err != nil || recBefore.Primary == nil || recBefore.Primary.ConceptID != "a" || recBefore.Primary.Reason != scheduler.ReasonPrerequisite {
		t.Fatalf("expected legitimate prerequisite remediation for a before mastery, got %+v (%v)", recBefore, err)
	}

	// Master a and apply studyEffectRemoveRemedial WITHOUT restarting engine.
	now := time.Now().UTC()
	if err := e.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID:     st.ID,
		ConceptID:     "a",
		Status:        "MASTERED",
		Streak:        3,
		Attempts:      3,
		WeaknessScore: 0.0,
		MasteredAt:    &now,
		LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.applyStudyEffect(storage.StudyAnswerEffect{
		StudentID:   st.ID,
		Effect:      studyEffectRemoveRemedial,
		PayloadJSON: studyEffectJSON(studyEffectPayload{ConceptID: "a"}),
	}); err != nil {
		t.Fatal(err)
	}

	// In-memory session queue and halted flag must both be cleared immediately.
	e.mu.Lock()
	as := e.sessions[sess.ID]
	halted := as != nil && as.halted
	remLen := 0
	if as != nil {
		remLen = len(as.remedialQueue)
	}
	e.mu.Unlock()
	if halted || remLen != 0 {
		t.Fatalf("expected in-memory remedial queue cleared after studyEffectRemoveRemedial, got halted=%v len=%d", halted, remLen)
	}

	// RecommendNext must advance past mastered a rather than looping on ReasonPrerequisite.
	recAfter, err := e.RecommendNext(st.ID, nil)
	if err != nil || recAfter.Primary == nil {
		t.Fatalf("RecommendNext after remediation failed: %+v (%v)", recAfter, err)
	}
	if recAfter.Primary.ConceptID == "a" && recAfter.Primary.Reason == scheduler.ReasonPrerequisite {
		t.Fatalf("infinite remedial loop persisted after mastering a: %+v", recAfter.Primary)
	}
}

// TestGrade4RetryCooldownAndPersistentStallDemotion verifies VSY8 protections
// behind MATHUA_GRADE4=1:
//   - 4 consecutive trailing practice misses today cools down the stuck concept
//     for the rest of today so other Grade 4 lessons/reviews advance.
//   - 8 consecutive trailing practice misses across >= 2 distinct days demotes
//     the concept out of Priority-200 remedial queue so reviews stay unblocked.
//   - grade4Diagnose provides rectangle and square area multiplication coaching.
func TestGrade4RetryCooldownAndPersistentStallDemotion(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	d, err := concepts.Build([]concepts.Concept{
		{ID: "geo.quad.area", Label: "Area of Rectangles", Domain: "geo", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.add.double", Label: "Two-Digit Addition", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	reg := generator.NewRegistry()
	reg.Register("geo.quad.area", &testGen{answer: "42"})
	reg.Register("arith.add.double", &testGen{answer: "55"})
	e := New(store, d, reg, nil, nil)
	st, err := e.CreateStudent("vsy8-stall-check")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := store.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	// Put geo.quad.area in remedial_queue (Priority 200) and LEARNING.
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "geo.quad.area", Status: "LEARNING", WeaknessScore: 0.9, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.EnqueueRemedial(st.ID, "geo.quad.area"); err != nil {
		t.Fatal(err)
	}

	// 1. Four consecutive practice misses today trigger daily retry cooldown.
	for i := 0; i < 4; i++ {
		if _, err := store.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: st.ID, ConceptID: "geo.quad.area",
			Question: fmt.Sprintf("Find the area of a rectangle with length %d and width 4.", 5+i),
			Answer:   fmt.Sprintf("%d", 5+i+4), Expected: fmt.Sprintf("%d", (5+i)*4),
			Correct: false, ElapsedSeconds: 8, Source: "practice", Timestamp: now.Add(-time.Duration(4-i) * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	recCooldown, err := e.RecommendNext(st.ID, nil)
	if err != nil || recCooldown.Primary == nil {
		t.Fatalf("RecommendNext during daily cooldown failed: %+v (%v)", recCooldown, err)
	}
	if recCooldown.Primary.ConceptID == "geo.quad.area" {
		t.Fatalf("expected daily cooldown after 4 consecutive misses today, still got geo.quad.area: %+v", recCooldown.Primary)
	}

	// 2. Next day: 8 consecutive misses across 2 distinct days (4 yesterday + 4 two days ago,
	//    0 today) must still demote geo.quad.area out of Priority-200 remedial queue so a due
	//    review on arith.add.double is NOT starved.
	store2, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store2.Close()
	e2 := New(store2, d, reg, nil, nil)
	st2, err := e2.CreateStudent("vsy8-persistent-stall")
	if err != nil {
		t.Fatal(err)
	}
	sess2, err := store2.CreateSession(st2.ID)
	if err != nil {
		t.Fatal(err)
	}
	pastDue := now.Add(-24 * time.Hour)
	if err := store2.UpsertProgress(&storage.ConceptProgress{
		StudentID: st2.ID, ConceptID: "geo.quad.area", Status: "LEARNING", WeaknessScore: 0.9, LastAttempted: &pastDue,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store2.EnqueueRemedial(st2.ID, "geo.quad.area"); err != nil {
		t.Fatal(err)
	}
	if err := store2.UpsertProgress(&storage.ConceptProgress{
		StudentID: st2.ID, ConceptID: "arith.add.double", Status: "MASTERED", Streak: 3, Attempts: 4,
		MasteredAt: &pastDue, NextReviewDue: &pastDue, LastAttempted: &pastDue,
	}); err != nil {
		t.Fatal(err)
	}
	for dayBack := 2; dayBack >= 1; dayBack-- {
		for i := 0; i < 4; i++ {
			ts := now.Add(-time.Duration(dayBack)*24*time.Hour + time.Duration(i)*time.Minute)
			if _, err := store2.RecordAttempt(storage.AttemptEntry{
				SessionID: sess2.ID, StudentID: st2.ID, ConceptID: "geo.quad.area",
				Question: fmt.Sprintf("Find the area of a rectangle with length %d and width %d.", 4+dayBack, 3+i),
				Answer:   "10", Expected: "24", Correct: false, ElapsedSeconds: 8, Source: "practice", Timestamp: ts,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	recDemoted, err := e2.RecommendNext(st2.ID, nil)
	if err != nil || recDemoted.Primary == nil {
		t.Fatalf("RecommendNext under persistent stall failed: %+v (%v)", recDemoted, err)
	}
	if recDemoted.Primary.Kind != scheduler.KindReview {
		t.Fatalf("expected persistent stall to demote Priority-200 remedial so due review runs first, got %+v", recDemoted.Primary)
	}

	// 3. geo.quad.area diagnosis covers rectangle, square and missing-width wrong answers.
	rectDiag := grade4Diagnose("geo.quad.area", "A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?", grader.GradingNumeric, "28", "29")
	if !strings.Contains(rectDiag, "7 x 4") {
		t.Fatalf("expected rectangle area coaching diagnosis, got %q", rectDiag)
	}
	sqDiag := grade4Diagnose("geo.quad.area", "A square tile patio has a side length of 6 feet. What is its area, in square feet?", grader.GradingNumeric, "36", "37")
	if !strings.Contains(sqDiag, "6 x 6") {
		t.Fatalf("expected square area coaching diagnosis, got %q", sqDiag)
	}
	missWDiag := grade4Diagnose("geo.quad.area", "A rectangular rug has an area of 48 square feet and a length of 8 feet. What is its width, in feet?", grader.GradingNumeric, "6", "7")
	if !strings.Contains(missWDiag, "divide 48 by 8") {
		t.Fatalf("expected missing-width area coaching diagnosis, got %q", missWDiag)
	}

	// 4. filterGrade4RemedialTargets skips recently-mastered prerequisites (<14d,
	//    low weakness) to prevent parent-child ping-pong, while retaining rusty
	//    (>=14d) or unmastered prerequisites.
	recentTS := now.Add(-2 * 24 * time.Hour)
	if err := store2.UpsertProgress(&storage.ConceptProgress{
		StudentID: st2.ID, ConceptID: "arith.add.double", Status: "MASTERED", Streak: 4, Attempts: 5,
		WeaknessScore: 0.0, MasteredAt: &recentTS, LastAttempted: &recentTS,
	}); err != nil {
		t.Fatal(err)
	}
	if got := e2.filterGrade4RemedialTargets(st2.ID, []string{"arith.add.double", "geo.quad.area"}); len(got) != 1 || got[0] != "geo.quad.area" {
		t.Fatalf("expected recently-mastered prereq skipped and unmastered kept, got %v", got)
	}
	rustyTS := now.Add(-20 * 24 * time.Hour)
	if err := store2.UpsertProgress(&storage.ConceptProgress{
		StudentID: st2.ID, ConceptID: "arith.add.double", Status: "MASTERED", Streak: 4, Attempts: 5,
		WeaknessScore: 0.0, MasteredAt: &rustyTS, LastAttempted: &rustyTS,
	}); err != nil {
		t.Fatal(err)
	}
	if got := e2.filterGrade4RemedialTargets(st2.ID, []string{"arith.add.double"}); len(got) != 1 || got[0] != "arith.add.double" {
		t.Fatalf("expected rusty (>=14d) mastered prereq still eligible for remediation, got %v", got)
	}

	// 5. Production idempotent path (SubmitStudyAnswerWithSubmission + ProcessStudyEffects):
	//    recently mastered prerequisite a must NOT be re-enqueued into SQLite remedial_queue
	//    when child b misses 2x, and a correct answer on b clears in-memory as.remedialQueue
	//    immediately even before draining the outbox.
	eChain := chainEngine(t)
	st3, err := eChain.CreateStudent("vsy8-idempotent-study")
	if err != nil {
		t.Fatal(err)
	}
	if err := eChain.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: st3.ID, ConceptID: "a", Status: "MASTERED", Streak: 4, Attempts: 5,
		WeaknessScore: 0.0, MasteredAt: &recentTS, LastAttempted: &recentTS,
	}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		eChain.SetStudyAnchor(st3.ID, "b", "42")
		if _, err := eChain.SubmitStudyAnswerWithSubmission(st3.ID, "b", "0", 6.0, "test prompt", fmt.Sprintf("sub-miss-%d", i)); err != nil {
			t.Fatalf("SubmitStudyAnswerWithSubmission miss %d: %v", i, err)
		}
	}
	if err := eChain.ProcessStudyEffects(st3.ID, 20); err != nil {
		t.Fatalf("ProcessStudyEffects: %v", err)
	}
	remAfterMiss, err := eChain.repo.GetRemedialQueue(st3.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, cid := range remAfterMiss {
		if cid == "a" {
			t.Fatalf("recently mastered prerequisite a must not be re-enqueued via SubmitStudyAnswerWithSubmission, got %v", remAfterMiss)
		}
	}
	sess3, err := eChain.repo.CreateSession(st3.ID)
	if err != nil {
		t.Fatal(err)
	}
	eChain.mu.Lock()
	eChain.sessions[sess3.ID] = &activeSession{studentID: st3.ID, conceptID: "b", halted: true, remedialQueue: []string{"b"}}
	eChain.mu.Unlock()
	eChain.SetStudyAnchor(st3.ID, "b", "42")
	if _, err := eChain.SubmitStudyAnswerWithSubmission(st3.ID, "b", "42", 6.0, "test prompt", "sub-recover"); err != nil {
		t.Fatalf("SubmitStudyAnswerWithSubmission recovery: %v", err)
	}
	eChain.mu.Lock()
	as3 := eChain.sessions[sess3.ID]
	stillHalted := as3 != nil && (as3.halted || len(as3.remedialQueue) > 0)
	eChain.mu.Unlock()
	if stillHalted {
		t.Fatalf("expected commitStudyAnswer recovery to clear in-memory remedialQueue/halted immediately")
	}
}

// TestGrade4PracticeCooldownLocalDayDSTAndMidnight verifies Data's US Eastern
// evening boundary repro (18:52-19:06 EST spanning 00:00 UTC), local midnight
// rollover, 23h spring-forward DST, 25h fall-back DST and 7-day stall expiry.
func TestGrade4PracticeCooldownLocalDayDSTAndMidnight(t *testing.T) {
	est := time.FixedZone("EST", -5*3600)
	mkMisses := func(times ...time.Time) []storage.AttemptEntry {
		out := make([]storage.AttemptEntry, 0, len(times))
		for i, ts := range times {
			out = append(out, storage.AttemptEntry{
				ID: int64(i + 1), ConceptID: "geo.quad.area", Source: "practice",
				Correct: false, Timestamp: ts.UTC(),
			})
		}
		return out
	}

	// 1. US Eastern winter evening spanning 00:00 UTC: 18:52, 18:57, 19:02, 19:06 EST.
	//    All four are on local date 2026-01-15 -> MUST trigger dailyCooldown,
	//    and MUST NOT falsely count as 2 calendar days for persistentStall.
	eve := mkMisses(
		time.Date(2026, 1, 15, 18, 52, 0, 0, est),
		time.Date(2026, 1, 15, 18, 57, 0, 0, est),
		time.Date(2026, 1, 15, 19, 2, 0, 0, est),
		time.Date(2026, 1, 15, 19, 6, 0, 0, est),
	)
	nowEve := time.Date(2026, 1, 15, 19, 6, 30, 0, est)
	daily, stall, stallCool := grade4PracticeCooldowns(eve, nowEve)
	if !daily["geo.quad.area"] {
		t.Fatalf("expected Eastern evening misses spanning 00:00 UTC to trigger dailyCooldown")
	}
	if stall["geo.quad.area"] || stallCool["geo.quad.area"] {
		t.Fatalf("4 single-evening misses must not trigger multi-day persistentStall")
	}

	// 2. Local midnight rollover: 2 misses at 23:52/23:57 + 2 at 00:02/00:06 next day
	//    must NOT trigger 4-in-a-day cooldown; 4 before + 4 after midnight MUST trigger
	//    both dailyCooldown and 2-day persistentStall.
	splitMidnight := mkMisses(
		time.Date(2026, 1, 15, 23, 52, 0, 0, est),
		time.Date(2026, 1, 15, 23, 57, 0, 0, est),
		time.Date(2026, 1, 16, 0, 2, 0, 0, est),
		time.Date(2026, 1, 16, 0, 6, 0, 0, est),
	)
	dMid, sMid, _ := grade4PracticeCooldowns(splitMidnight, time.Date(2026, 1, 16, 0, 7, 0, 0, est))
	if dMid["geo.quad.area"] || sMid["geo.quad.area"] {
		t.Fatalf("2+2 misses across local midnight must not trigger daily or persistent stall")
	}
	eightAcrossMidnight := mkMisses(
		time.Date(2026, 1, 15, 23, 40, 0, 0, est),
		time.Date(2026, 1, 15, 23, 45, 0, 0, est),
		time.Date(2026, 1, 15, 23, 50, 0, 0, est),
		time.Date(2026, 1, 15, 23, 55, 0, 0, est),
		time.Date(2026, 1, 16, 0, 5, 0, 0, est),
		time.Date(2026, 1, 16, 0, 10, 0, 0, est),
		time.Date(2026, 1, 16, 0, 15, 0, 0, est),
		time.Date(2026, 1, 16, 0, 20, 0, 0, est),
	)
	d8, s8, sc8 := grade4PracticeCooldowns(eightAcrossMidnight, time.Date(2026, 1, 16, 0, 25, 0, 0, est))
	if !d8["geo.quad.area"] || !s8["geo.quad.area"] || !sc8["geo.quad.area"] {
		t.Fatalf("expected 4+4 misses across local midnight to trigger daily+persistent+stallCooldown, got d=%v s=%v sc=%v",
			d8["geo.quad.area"], s8["geo.quad.area"], sc8["geo.quad.area"])
	}
	// 8 days later (holiday/week gap): stallCooldown expires so learner gets a gentle recheck.
	dLate, sLate, scLate := grade4PracticeCooldowns(eightAcrossMidnight, time.Date(2026, 1, 24, 10, 0, 0, 0, est))
	if dLate["geo.quad.area"] || !sLate["geo.quad.area"] || scLate["geo.quad.area"] {
		t.Fatalf("expected stallCooldown expired after 8d gap while persistentStall remains, got d=%v s=%v sc=%v",
			dLate["geo.quad.area"], sLate["geo.quad.area"], scLate["geo.quad.area"])
	}

	// 3. DST spring-forward (23h day) and fall-back (25h day) in America/New_York
	//    (time/tzdata is embedded in test binary so this runs on Windows and Linux).
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("load America/New_York tzdata: %v", err)
	}
	spring := mkMisses(
		time.Date(2026, 3, 8, 1, 30, 0, 0, ny),
		time.Date(2026, 3, 8, 1, 50, 0, 0, ny),
		time.Date(2026, 3, 8, 3, 10, 0, 0, ny),
		time.Date(2026, 3, 8, 3, 30, 0, 0, ny),
	)
	dSpring, _, _ := grade4PracticeCooldowns(spring, time.Date(2026, 3, 8, 22, 0, 0, 0, ny))
	if !dSpring["geo.quad.area"] {
		t.Fatalf("expected 4 misses on 23h DST spring-forward day to trigger dailyCooldown")
	}
	fall := mkMisses(
		time.Date(2026, 11, 1, 0, 30, 0, 0, ny),
		time.Date(2026, 11, 1, 1, 30, 0, 0, ny),
		time.Date(2026, 11, 1, 1, 30, 0, 0, ny).Add(time.Hour), // second 1:30 AM (EST)
		time.Date(2026, 11, 1, 23, 30, 0, 0, ny),
	)
	dFall, _, _ := grade4PracticeCooldowns(fall, time.Date(2026, 11, 1, 23, 45, 0, 0, ny))
	if !dFall["geo.quad.area"] {
		t.Fatalf("expected 4 misses across 25h DST fall-back day to trigger dailyCooldown")
	}
}

// TestGrade4PlacementCoreDelayedConfirmationAndMasteryIntegrity verifies that
// placement-seeded core Grade 4 skills receive staggered delayed native FSRS
// confirmation reviews (+14..+28d), Grade 1-3 foundations are left untouched,
// Day 1 acceleration stays clear, a single confirmation review preserves
// existing mastery thresholds (does not prematurely award MASTERED) and a miss
// routes into normal remediation without any new assessment type.
func TestGrade4PlacementCoreDelayedConfirmationAndMasteryIntegrity(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	d, err := concepts.Build([]concepts.Concept{
		{ID: "arith.sub.single", Label: "Single-Digit Subtraction", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.add.double", Label: "Two-Digit Addition", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.mult.tables", Label: "Multiplication Facts", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.mult.double", Label: "Two-Digit Multiplication", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.place.thousands", Label: "Place Value to Thousands", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.round.thousands", Label: "Rounding to Thousands", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "arith.sub.zeros", Label: "Subtracting Across Zeros", Domain: "arith", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "frac.basics.equivalent", Label: "Equivalent Fractions", Domain: "frac", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
		{ID: "frac.ops.compare", Label: "Comparing Fractions", Domain: "frac", GradingType: "numeric",
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	if err != nil {
		t.Fatalf("concepts.Build: %v", err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	reg := generator.NewRegistry()
	for _, cid := range []string{
		"arith.sub.single", "arith.add.double", "arith.mult.tables", "arith.mult.double",
		"arith.place.thousands", "arith.round.thousands", "arith.sub.zeros",
		"frac.basics.equivalent", "frac.ops.compare",
	} {
		reg.Register(cid, &testGen{answer: "42"})
	}
	eng := New(store, d, reg, nil, nil)
	st, err := eng.CreateStudent("g4-core-confirm")
	if err != nil {
		t.Fatalf("CreateStudent: %v", err)
	}

	// Simulate placement passing a frontier that seeds both Grade 1-3 foundations
	// and core Grade 4 skills.
	baseNow := time.Now().UTC()
	diagSess := &diagnostic.Session{
		StudentID: st.ID,
		Attempts: []diagnostic.Attempt{
			{ConceptID: "arith.sub.single", Correct: true, Fast: true},
			{ConceptID: "arith.add.double", Correct: true, Fast: true},
			{ConceptID: "arith.mult.tables", Correct: true, Fast: true},
			{ConceptID: "arith.mult.double", Correct: true, Fast: true},
			{ConceptID: "arith.place.thousands", Correct: true, Fast: true},
			{ConceptID: "arith.round.thousands", Correct: true, Fast: true},
			{ConceptID: "arith.sub.zeros", Correct: true, Fast: true},
			{ConceptID: "frac.basics.equivalent", Correct: true, Fast: true},
			{ConceptID: "frac.ops.compare", Correct: true, Fast: true},
		},
	}
	if err := eng.ApplyGoalResults(st.ID, diagSess); err != nil {
		t.Fatalf("ApplyGoalResults: %v", err)
	}

	progMap, err := store.GetAllProgress(st.ID)
	if err != nil {
		t.Fatalf("GetAllProgress: %v", err)
	}
	coreChecks := []string{
		"arith.place.thousands",
		"arith.round.thousands",
		"arith.sub.zeros",
		"frac.basics.equivalent",
		"frac.ops.compare",
	}
	for _, cid := range coreChecks {
		p := progMap[cid]
		if p == nil || !p.PlacementSeeded || p.Status != "PRACTICING" {
			t.Fatalf("expected placement PRACTICING row for core %s, got %+v", cid, p)
		}
		if p.NextReviewDue == nil {
			t.Fatalf("expected delayed NextReviewDue on placement-seeded core Grade 4 skill %s", cid)
		}
		deltaDays := p.NextReviewDue.Sub(baseNow).Hours() / 24.0
		if deltaDays < 13.5 || deltaDays > 28.5 {
			t.Fatalf("core skill %s NextReviewDue delta = %.2fd, want within [14d, 28d]", cid, deltaDays)
		}
	}
	for _, cid := range []string{"arith.add.double", "arith.mult.tables", "arith.mult.double"} {
		p := progMap[cid]
		if p == nil || !p.PlacementSeeded {
			t.Fatalf("expected placement row for %s, got %+v", cid, p)
		}
		if p.NextReviewDue != nil {
			t.Fatalf("foundation/Lantern skill %s must NOT receive generic confirmation review, got NextReviewDue=%v", cid, *p.NextReviewDue)
		}
	}

	// Day 1: zero due reviews (aggressive acceleration preserved).
	if dueNow, err := eng.ReviewsDue(st.ID); err != nil || dueNow != 0 {
		t.Fatalf("expected 0 due reviews on Day 1, got %d (err=%v)", dueNow, err)
	}

	// Simulate 20 days later: one core skill becomes due via native FSRS.
	pastDue := baseNow.Add(-2 * time.Hour)
	roundRow := progMap["arith.round.thousands"]
	roundRow.NextReviewDue = &pastDue
	if err := store.UpsertProgress(roundRow); err != nil {
		t.Fatalf("UpsertProgress pastDue: %v", err)
	}
	if dueLater, err := eng.ReviewsDue(st.ID); err != nil || dueLater != 1 {
		t.Fatalf("expected 1 due confirmation review, got %d (err=%v)", dueLater, err)
	}
	// A single correct confirmation review records real evidence without prematurely awarding MASTERED.
	if _, _, _, _, err := eng.computeGradedAttempt(roundRow, gradedAttempt{
		studentID: st.ID, conceptID: "arith.round.thousands",
		requiredStreak: 3, timeThreshold: 60, elapsed: 5.0, correct: true, review: true,
	}); err != nil {
		t.Fatalf("computeGradedAttempt correct: %v", err)
	}
	if err := store.UpsertProgress(roundRow); err != nil {
		t.Fatalf("UpsertProgress after correct review: %v", err)
	}
	if roundRow.Status == "MASTERED" {
		t.Fatalf("single confirmation review must NOT prematurely award MASTERED: %+v", roundRow)
	}
	if roundRow.Attempts != 1 || roundRow.NextReviewDue == nil || !roundRow.NextReviewDue.After(baseNow) {
		t.Fatalf("expected 1 recorded attempt and future FSRS review date, got %+v", roundRow)
	}
	// Confirmed healthy row stays skipped from Learn (not dragged into a new lesson).
	recAfterOK, err := eng.RecommendNext(st.ID, nil)
	if err != nil {
		t.Fatalf("RecommendNext after ok confirmation: %v", err)
	}
	if recAfterOK.Primary != nil && recAfterOK.Primary.ConceptID == "arith.round.thousands" {
		t.Fatalf("confirmed healthy placement skill must not be re-assigned as a Learn lesson: %+v", recAfterOK.Primary)
	}

	// A miss on another due core skill (frac.ops.compare) raises WeaknessScore >= 0.2 so it routes into repair.
	cmpRow := progMap["frac.ops.compare"]
	cmpRow.NextReviewDue = &pastDue
	if err := store.UpsertProgress(cmpRow); err != nil {
		t.Fatalf("UpsertProgress cmp pastDue: %v", err)
	}
	if _, _, _, _, err := eng.computeGradedAttempt(cmpRow, gradedAttempt{
		studentID: st.ID, conceptID: "frac.ops.compare",
		requiredStreak: 3, timeThreshold: 60, elapsed: 8.0, correct: false, review: true,
	}); err != nil {
		t.Fatalf("computeGradedAttempt miss: %v", err)
	}
	if err := store.UpsertProgress(cmpRow); err != nil {
		t.Fatalf("UpsertProgress after miss: %v", err)
	}
	if cmpRow.WeaknessScore < 0.2 {
		t.Fatalf("expected missed confirmation review to elevate WeaknessScore >= 0.2 for repair, got %.2f", cmpRow.WeaknessScore)
	}
	if cmpRow.NextReviewDue != nil {
		t.Fatalf("missed confirmation review on placement-seeded non-mastered skill must clear NextReviewDue, got %v", *cmpRow.NextReviewDue)
	}
	// After 1 correct practice answer (WeaknessScore drops below 0.2 while Status stays PRACTICING),
	// the skill must stay in Learn repair (neither snapped back into placementSkip nor popped into a 0-day review loop).
	if _, _, _, _, err := eng.computeGradedAttempt(cmpRow, gradedAttempt{
		studentID: st.ID, conceptID: "frac.ops.compare",
		requiredStreak: 3, timeThreshold: 60, elapsed: 6.0, correct: true, review: false,
	}); err != nil {
		t.Fatalf("computeGradedAttempt single practice recovery: %v", err)
	}
	if err := store.UpsertProgress(cmpRow); err != nil {
		t.Fatalf("UpsertProgress after single practice recovery: %v", err)
	}
	if cmpRow.WeaknessScore >= 0.2 {
		t.Fatalf("expected single practice answer to lower WeaknessScore < 0.2, got %.2f", cmpRow.WeaknessScore)
	}
	if dueAfterPractice, err := eng.ReviewsDue(st.ID); err != nil || dueAfterPractice != 0 {
		t.Fatalf("half-repaired placement skill must NOT pop back into 0-day review loop, got due=%d err=%v", dueAfterPractice, err)
	}
	recRepair, err := eng.RecommendNext(st.ID, nil)
	if err != nil {
		t.Fatalf("RecommendNext during Learn repair: %v", err)
	}
	if recRepair.Primary == nil || recRepair.Primary.ConceptID != "frac.ops.compare" || recRepair.Primary.Kind == scheduler.KindReview {
		t.Fatalf("half-repaired placement skill must remain routed to Learn repair, got %+v", recRepair.Primary)
	}

	// Flag OFF parity: MATHUA_GRADE4=0 must not stamp NextReviewDue on placement rows.
	t.Setenv("MATHUA_GRADE4", "0")
	storeOff, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore off: %v", err)
	}
	t.Cleanup(func() { _ = storeOff.Close() })
	engOff := New(storeOff, d, reg, nil, nil)
	stOff, err := engOff.CreateStudent("off-parity")
	if err != nil {
		t.Fatalf("CreateStudent off: %v", err)
	}
	if err := engOff.ApplyGoalResults(stOff.ID, &diagnostic.Session{
		StudentID: stOff.ID,
		Attempts:  []diagnostic.Attempt{{ConceptID: "arith.round.thousands", Correct: true, Fast: true}},
	}); err != nil {
		t.Fatalf("ApplyGoalResults off: %v", err)
	}
	pOff, err := storeOff.GetProgress(stOff.ID, "arith.round.thousands")
	if err != nil || pOff == nil {
		t.Fatalf("GetProgress off: %v", err)
	}
	if pOff.NextReviewDue != nil {
		t.Fatalf("flag-off ApplyGoalResults must not stamp NextReviewDue, got %v", *pOff.NextReviewDue)
	}
}
