package server

import (
	"testing"
	"time"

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
}
