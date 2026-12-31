package engine

import (
	"path/filepath"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4NewPriorityBonusLaunchCutoff(t *testing.T) {
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatalf("load concepts: %v", err)
	}
	e := &Engine{dag: dag, grade4: true}

	placed := func(cid string) *storage.ConceptProgress {
		return &storage.ConceptProgress{
			ConceptID:       cid,
			Status:          string(mastery.StatusPracticing),
			PlacementSeeded: true,
			WeaknessScore:   0.1,
		}
	}
	mastered := func(cid string) *storage.ConceptProgress {
		return &storage.ConceptProgress{
			ConceptID:     cid,
			Status:        string(mastery.StatusMastered),
			WeaknessScore: 0.0,
		}
	}

	// Active when >= 3 Core Grade 4 anchors cleared by placement and < 5 non-placement Core mastered.
	progActive := map[string]*storage.ConceptProgress{
		"arith.mult.double":     placed("arith.mult.double"),
		"arith.sub.zeros":       placed("arith.sub.zeros"),
		"arith.round.thousands": placed("arith.round.thousands"),
		"arith.compare.whole":   mastered("arith.compare.whole"),
		"arith.dec.intro":       mastered("arith.dec.intro"),
		"arith.div.remainder":   mastered("arith.div.remainder"),
		"arith.mult.area_model": mastered("arith.mult.area_model"),
	}
	bonus := e.grade4NewPriorityBonus(progActive)
	if len(bonus) == 0 {
		t.Fatalf("expected non-empty launch bonus when placementClearedCore=3 and masteredCore=4")
	}
	if bonus["frac.add.same"] != 0.08 {
		t.Fatalf("expected Core Grade 4 bonus 0.08, got %v", bonus["frac.add.same"])
	}
	if bonus["arith.order_ops.basic"] != 0.04 {
		t.Fatalf("expected Grade 4 enrichment bonus 0.04, got %v", bonus["arith.order_ops.basic"])
	}
	if bonus["arith.add.single"] != 0 {
		t.Fatalf("expected Grade 1-3 foundation bonus 0, got %v", bonus["arith.add.single"])
	}

	// Turns off once 5 non-placement Core Grade 4 topics are mastered.
	progActive["frac.add.same"] = mastered("frac.add.same")
	if got := e.grade4NewPriorityBonus(progActive); got != nil {
		t.Fatalf("expected nil bonus once masteredCore=5, got %d entries", len(got))
	}

	// Practiced placement-seeded rows (Attempts > 0, e.g. repaired after a
	// placement miss) must not count as placement-cleared anchors.
	progPracticedSeed := map[string]*storage.ConceptProgress{
		"arith.mult.double":     placed("arith.mult.double"),
		"arith.sub.zeros":       {ConceptID: "arith.sub.zeros", Status: string(mastery.StatusPracticing), PlacementSeeded: true, Attempts: 3, WeaknessScore: 0.1},
		"arith.round.thousands": placed("arith.round.thousands"),
	}
	if got := e.grade4NewPriorityBonus(progPracticedSeed); got != nil {
		t.Fatalf("expected nil bonus when 3rd seeded core row has Attempts>0, got %d entries", len(got))
	}

	// Any unresolved placement gap (LEARNING or WeaknessScore >= 0.2) suppresses launch acceleration.
	progGap := map[string]*storage.ConceptProgress{
		"arith.mult.double":     placed("arith.mult.double"),
		"arith.sub.zeros":       placed("arith.sub.zeros"),
		"arith.round.thousands": placed("arith.round.thousands"),
		"frac.ops.compare":      {ConceptID: "frac.ops.compare", Status: string(mastery.StatusLearning), PlacementSeeded: true, WeaknessScore: 0.8},
	}
	if got := e.grade4NewPriorityBonus(progGap); got != nil {
		t.Fatalf("expected nil bonus when a placement-seeded gap remains unresolved, got %d entries", len(got))
	}

	// Always nil when Grade 4 mode is off.
	eOff := &Engine{dag: dag, grade4: false}
	delete(progActive, "frac.add.same")
	if got := eOff.grade4NewPriorityBonus(progActive); got != nil {
		t.Fatalf("expected nil bonus when grade4=false, got %d entries", len(got))
	}
}
