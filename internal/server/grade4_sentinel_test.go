package server

import (
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestGrade4SentinelTransferSingleTemplateControl verifies that repeated
// independent passes on one single prompt template never earn
// prompt_variation_unverified (negative control for MUT-17).
func TestGrade4SentinelTransferSingleTemplateControl(t *testing.T) {
	if got := classifyGrade4Transfer(3, 1, 1, 0); got != "same_template_only" {
		t.Fatalf("single template single surface must be same_template_only, got %q", got)
	}
	if got := classifyGrade4Transfer(3, 1, 2, 0); got != "cross_surface_same_template" {
		t.Fatalf("single template two surfaces must be cross_surface_same_template, got %q", got)
	}
	if got := classifyGrade4Transfer(3, 2, 1, 0); got != "prompt_variation_unverified" {
		t.Fatalf("two distinct templates must be prompt_variation_unverified, got %q", got)
	}
}

// TestGrade4SentinelGuidedPracticeNeverEarnsIndependentCredit verifies that
// guided practice passes alone stay "practiced" and never inflate to
// "demonstrated" or "retained" (deterministic control for MUT-16).
func TestGrade4SentinelGuidedPracticeNeverEarnsIndependentCredit(t *testing.T) {
	t0 := time.Date(2026, 2, 1, 15, 0, 0, 0, time.UTC)
	practiceOnly := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.sub.zeros", Source: "practice", Question: "Subtract: 4005 - 1287", Correct: true, Timestamp: t0},
		{ID: 2, ConceptID: "arith.sub.zeros", Source: "practice", Question: "Subtract: 5002 - 1638", Correct: true, Timestamp: t0.Add(time.Minute)},
		{ID: 3, ConceptID: "arith.sub.zeros", Source: "practice", Question: "Subtract: 6004 - 2759", Correct: true, Timestamp: t0.Add(8 * 24 * time.Hour)},
	}
	ev := grade4EvaluateTopicAttempts("arith.sub.zeros", practiceOnly)
	if ev.Status != "practiced" || ev.Independent != 0 || ev.Practice != 3 {
		t.Fatalf("guided practice must never earn independent credit: got %+v", ev)
	}
	indepRetained := []storage.AttemptEntry{
		{ID: 10, ConceptID: "arith.sub.zeros", Source: "quiz", Question: "Subtract: 4005 - 1287", Correct: true, Timestamp: t0},
		{ID: 11, ConceptID: "arith.sub.zeros", Source: "review", Question: "Subtract: 5002 - 1638", Correct: true, Timestamp: t0.Add(8 * 24 * time.Hour)},
	}
	evInd := grade4EvaluateTopicAttempts("arith.sub.zeros", indepRetained)
	if evInd.Status != "retained" || evInd.Independent != 2 {
		t.Fatalf("spaced fresh independent checks must earn retained: got %+v", evInd)
	}

	// A raw review row alone cannot establish independence for Lantern.
	now := t0.Add(8 * 24 * time.Hour)
	rows := []storage.AttemptEntry{
		indepRetained[1],
		{ID: 12, ConceptID: productConcept, Source: "review", SessionID: "r", Question: "6 × 27 = ?", Correct: true, Timestamp: now.Add(-time.Hour)},
		{ID: 13, ConceptID: productConcept, Source: "quiz", Question: "6 × 25 = ?", Correct: false, Timestamp: now.Add(-7 * 24 * time.Hour)},
	}
	seen := []lanternExposure{{ReviewSession: "r", Question: rows[1].Question, Clue: &quiz.LanternDraft{}, HelpedAt: rows[1].Timestamp.UnixNano()}}
	week := summarizeLantern(rows, seen, now)
	_, course, _ := (&Server{}).buildGrade4Insights("", rows, nil, &week, nil, nil, nil, nil, now)
	if week.Independent != 1 || week.Correct != 0 || course.Independent != 2 || course.Correct != 1 || course.ActiveTopics != 2 {
		t.Fatalf("helped review or cutoff changed mixed weekly evidence: Lantern %d/%d, course %+v", week.Correct, week.Independent, course)
	}
}

// TestGrade4SentinelWall23CountedOnce verifies CAR-01: completing wall23 once
// persists both Wall23Done and Items["wall23"] on the bookmark, and weekly
// reporting counts it as 1 practice wall (never 2) before and after reload,
// as well as for either legacy representation alone.
func TestGrade4SentinelWall23CountedOnce(t *testing.T) {
	s, mux, token, id := productFixture(t, "1")
	seedLanternFacts(t, s, id)
	seedTens(t, s, id, "120")

	code, page, _ := openLanternMode(t, mux, token, "wall")
	if code != 200 || page.Step != "wall23" {
		t.Fatalf("open wall code=%d step=%q", code, page.Step)
	}
	resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"138"}`, token)
	if resp["correct"] != true {
		t.Fatalf("wall23 138 expected correct, got %v", resp)
	}
	bm, found := readLanternBookmark(t, s, id)
	if !found || bm.Step != "wall23-done" || !bm.Wall23Done || !bm.Items["wall23"].Done {
		t.Fatalf("unexpected bookmark after single wall23 solve: found=%v bm=%+v", found, bm)
	}

	now := time.Now().UTC()
	weekly, _, err := s.lanternWeeklyWithRec(id, nil, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if weekly.GuidedItems != 1 {
		t.Fatalf("single wall23 solve reported GuidedItems=%d, want 1", weekly.GuidedItems)
	}

	// The completed wall is practice even before the first independent check.
	report, err := s.familyRecord(id, true)
	if err != nil {
		t.Fatal(err)
	}
	walls := 0
	for _, strand := range report["strands"].([]grade4StrandSummary) {
		if strand.Strand == "Multiplication, division and factors" {
			walls = strand.PracticeOnly
		}
	}
	if walls != 1 {
		t.Fatalf("expected one practiced topic from the wall before quiz, got %d", walls)
	}

	// Reloading must still report exactly 1 practice wall.
	if code2, page2, _ := openLanternMode(t, mux, token, "wall"); code2 != 200 || page2.Step != "wall23-done" {
		t.Fatalf("reload wall code=%d step=%q", code2, page2.Step)
	}
	weeklyAfterReload, _, err := s.lanternWeeklyWithRec(id, nil, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if weeklyAfterReload.GuidedItems != 1 {
		t.Fatalf("after reload GuidedItems=%d, want 1", weeklyAfterReload.GuidedItems)
	}

	// Either representation alone also reports 1.
	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"legacy_wall23_done_only", `{"step":"wall23-done","wall23_done":true}`},
		{"items_wall23_only", `{"step":"wall23-done","items":{"wall23":{"done":true}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.repo.UpsertServerSession(lanternBookmark, id, tc.raw, ""); err != nil {
				t.Fatal(err)
			}
			w, _, err := s.lanternWeeklyWithRec(id, nil, nil, now)
			if err != nil {
				t.Fatal(err)
			}
			if w.GuidedItems != 1 {
				t.Fatalf("%s GuidedItems=%d, want 1", tc.name, w.GuidedItems)
			}
		})
	}
}

// TestGrade4SentinelSkyChartedDistinguishesInferredFromDirect verifies CAR-02:
// an inferred zero-attempt placement-seeded PRACTICING skill must never claim
// placed_clear ("Answered correctly in your starting check"); it must report
// placed_inferred while preserving star tiers and contrasting direct clear,
// missed and practiced topics.
func TestGrade4SentinelSkyChartedDistinguishesInferredFromDirect(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
	d1 := now.Add(-time.Hour)

	history := []storage.AttemptEntry{
		{ConceptID: "arith.round.thousands", Question: "Round 4,300", Correct: true, Source: "diagnostic", Timestamp: d1},
		{ConceptID: "arith.sub.zeros", Question: "4000 - 125 = ?", Correct: false, Source: "diagnostic", Timestamp: d1},
		{ConceptID: "arith.sub.borrow", Question: "42 - 17 = ?", Correct: true, Source: "practice", Timestamp: d1},
	}
	progress := map[string]*storage.ConceptProgress{
		"arith.add.carry": {
			ConceptID:       "arith.add.carry",
			Status:          string(mastery.StatusPracticing),
			Attempts:        0,
			PlacementSeeded: true,
		},
		"arith.place.thousands": {
			ConceptID:       "arith.place.thousands",
			Status:          string(mastery.StatusMastered),
			Attempts:        0,
			PlacementSeeded: true,
		},
	}

	sky := projectGrade4Sky(dag, history, nil, progress, now)
	byID := make(map[string]grade4SkyStar, len(sky.Stars))
	for _, st := range sky.Stars {
		byID[st.ConceptID] = st
	}
	if byID["arith.add.carry"].Tier != "charted" || byID["arith.add.carry"].ChartedReason != "placed_inferred" {
		t.Fatalf("inferred zero-attempt PRACTICING star = %+v, want charted/placed_inferred", byID["arith.add.carry"])
	}
	if byID["arith.place.thousands"].Tier != "charted" || byID["arith.place.thousands"].ChartedReason != "placed_inferred" {
		t.Fatalf("inferred zero-attempt MASTERED star = %+v, want charted/placed_inferred", byID["arith.place.thousands"])
	}
	if byID["arith.round.thousands"].Tier != "charted" || byID["arith.round.thousands"].ChartedReason != "placed_clear" {
		t.Fatalf("directly cleared star = %+v, want charted/placed_clear", byID["arith.round.thousands"])
	}
	if byID["arith.sub.zeros"].Tier != "charted" || byID["arith.sub.zeros"].ChartedReason != "placed_missed" {
		t.Fatalf("directly missed star = %+v, want charted/placed_missed", byID["arith.sub.zeros"])
	}
	if byID["arith.sub.borrow"].Tier != "charted" || byID["arith.sub.borrow"].ChartedReason != "practiced" {
		t.Fatalf("practiced star = %+v, want charted/practiced", byID["arith.sub.borrow"])
	}
}
