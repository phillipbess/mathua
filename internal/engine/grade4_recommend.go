package engine

import (
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

// grade4NewPriorityBonus ranks core Grade 4 new lessons ahead of unstarted
// Grade 1-3 mental-math leaves once multi-strand placement has cleared core
// Grade 4 anchors. Single-goal placements and late-course unplaced profiles
// keep their native ordering, and the bonus stays strictly below
// SoftInterferencePenalty (0.25), layering (+2.0), reviews (+5.0) and
// remediation (200.0).
func (e *Engine) grade4NewPriorityBonus(progress map[string]*storage.ConceptProgress) map[string]float64 {
	if !e.grade4 || !concepts.HasGrade4Catalog(e.dag) || len(progress) == 0 {
		return nil
	}
	placementClearedCore := 0
	masteredCore := 0
	for cid, p := range progress {
		if p == nil {
			continue
		}
		if p.PlacementSeeded && (p.Status == string(mastery.StatusLearning) || p.WeaknessScore >= 0.2) {
			return nil
		}
		if !concepts.IsGrade4Core(cid) {
			continue
		}
		if !p.PlacementSeeded && p.Status == string(mastery.StatusMastered) {
			masteredCore++
		}
		if p.PlacementSeeded && p.Attempts == 0 && p.Status == string(mastery.StatusPracticing) && p.WeaknessScore < 0.2 {
			placementClearedCore++
		}
	}
	if placementClearedCore < 3 || masteredCore >= 5 {
		return nil
	}
	bonus := make(map[string]float64)
	for _, c := range e.dag.Order() {
		if !concepts.IsGrade4Approved(c.ID) {
			continue
		}
		if concepts.IsGrade4Core(c.ID) {
			bonus[c.ID] = 0.08
		} else if concepts.IsGrade4Enrichment(c.ID) {
			bonus[c.ID] = 0.04
		}
	}
	return bonus
}
