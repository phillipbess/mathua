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

	// Active when >= 3 Core Grade 4 anchors cleared by placement and < 3 non-placement Core mastered.
	progActive := map[string]*storage.ConceptProgress{
		"arith.mult.double":     placed("arith.mult.double"),
		"arith.sub.zeros":       placed("arith.sub.zeros"),
		"arith.round.thousands": placed("arith.round.thousands"),
		"arith.compare.whole":   mastered("arith.compare.whole"),
		"arith.dec.intro":       mastered("arith.dec.intro"),
	}
	bonus := e.grade4NewPriorityBonus(progActive)
	if len(bonus) == 0 {
		t.Fatalf("expected non-empty launch bonus when placementClearedCore=3 and masteredCore=2")
	}
	if bonus["arith.div.remainder"] != 0.08 {
		t.Fatalf("expected Core Grade 4 bonus 0.08, got %v", bonus["arith.div.remainder"])
	}
	if bonus["arith.order_ops.basic"] != 0.04 {
		t.Fatalf("expected Grade 4 enrichment bonus 0.04, got %v", bonus["arith.order_ops.basic"])
	}
	if bonus["arith.add.single"] != 0 {
		t.Fatalf("expected Grade 1-3 foundation bonus 0, got %v", bonus["arith.add.single"])
	}

	// Turns off once 3 non-placement Core Grade 4 topics are mastered.
	progActive["arith.div.remainder"] = mastered("arith.div.remainder")
	if got := e.grade4NewPriorityBonus(progActive); got != nil {
		t.Fatalf("expected nil bonus once masteredCore=3, got %d entries", len(got))
	}

	// Always nil when Grade 4 mode is off.
	eOff := &Engine{dag: dag, grade4: false}
	delete(progActive, "arith.div.remainder")
	if got := eOff.grade4NewPriorityBonus(progActive); got != nil {
		t.Fatalf("expected nil bonus when grade4=false, got %d entries", len(got))
	}
}
