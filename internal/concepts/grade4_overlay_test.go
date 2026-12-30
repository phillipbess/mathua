package concepts

import (
	"reflect"
	"testing"
)

func TestGrade4OverlayReachabilityAndIsolation(t *testing.T) {
	t.Run("flag off keeps upstream graph and labels unchanged", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "")
		dag, err := LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		assertPrereqIDs(t, dag, "arith.div.partial_quotients", []string{"arith.div.long"})
		assertPrereqIDs(t, dag, "arith.dec.intro", []string{"arith.place.hundreds", "arith.div.basic"})
		assertPrereqIDs(t, dag, "arith.place.tens", []string{"arith.add.double", "arith.add.single"})
		assertPrereqIDs(t, dag, "arith.place.hundreds", []string{"arith.place.tens", "arith.add.double"})
		assertPrereqIDs(t, dag, "arith.mult.concept", []string{"arith.add.triple", "arith.add.carry"})
		assertPrereqIDs(t, dag, "arith.mult.2_5_10", []string{"arith.mult.concept", "arith.add.triple"})
		assertPrereqIDs(t, dag, "arith.div.concept", []string{"arith.mult.concept", "arith.add.triple"})
		assertPrereqIDs(t, dag, "geo.transform.symmetry", []string{"geo.transform.dilation", "geo.polygon.interior_angles"})
		assertPrereqIDs(t, dag, "arith.ops.compensation", []string{"arith.add.double"})
		if got := dag.Concept("arith.ops.compensation").Label; got != "Compensation in addition and subtraction" {
			t.Fatalf("flag-off compensation label changed: %q", got)
		}
		if got := dag.Concept("arith.mult.double").Label; got != "Multiply two-digit numbers" {
			t.Fatalf("flag-off mult.double label changed: %q", got)
		}
	})

	t.Run("flag on closes all 64 Grade 4 concepts with zero outside edges", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "1")
		dag, err := LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		if !HasGrade4Catalog(dag) {
			t.Fatal("expected full catalog to satisfy HasGrade4Catalog")
		}
		approved := make(map[string]bool, len(grade4ReviewedTopics)+1)
		approved[grade4LanternConceptID] = true
		for _, topic := range Grade4ReviewedTopics() {
			approved[topic.ID] = true
		}
		if len(approved) != 74 {
			t.Fatalf("expected 74 unique approved Grade 4 concepts, got %d", len(approved))
		}
		for id := range approved {
			c := dag.Concept(id)
			if c == nil {
				t.Fatalf("approved Grade 4 concept %q missing from DAG", id)
			}
			for _, pid := range c.Prerequisites {
				if !approved[pid] {
					t.Errorf("approved concept %q has outside prerequisite %q", id, pid)
				}
			}
			for _, kpid := range c.KeyPrerequisites {
				if !approved[kpid] {
					t.Errorf("approved concept %q has outside key_prerequisite %q", id, kpid)
				}
			}
			for _, eid := range c.Encompasses {
				if !approved[eid] {
					t.Errorf("approved concept %q encompasses outside concept %q", id, eid)
				}
			}
		}

		// Prove all 64 approved concepts are reachable from an empty mastery state
		// using only approved Grade 4 concepts.
		mastered := map[string]bool{}
		for {
			progressed := false
			for id := range approved {
				if mastered[id] {
					continue
				}
				c := dag.Concept(id)
				ready := true
				for _, pid := range c.Prerequisites {
					if !mastered[pid] {
						ready = false
						break
					}
				}
				if ready {
					mastered[id] = true
					progressed = true
				}
			}
			if !progressed {
				break
			}
		}
		if len(mastered) != len(approved) {
			var stuck []string
			for id := range approved {
				if !mastered[id] {
					stuck = append(stuck, id)
				}
			}
			t.Fatalf("unreachable approved Grade 4 concepts: %v", stuck)
		}

		// Verify exact teacher-approved prerequisite overrides and preserved invariants.
		assertPrereqIDs(t, dag, "arith.sub.single", []string{"arith.add.single"})
		assertPrereqIDs(t, dag, "arith.sub.double", []string{"arith.sub.single", "arith.add.double"})
		assertPrereqIDs(t, dag, "arith.div.partial_quotients", []string{"arith.div.remainder", "arith.sub.borrow", "arith.mult.double"})
		assertPrereqIDs(t, dag, "frac.mult.whole", []string{"frac.add.same", "frac.basics.equivalent", "arith.mult.tables"})
		assertPrereqIDs(t, dag, "geo.transform.symmetry", []string{"geo.triangle.types", "geo.quad.types"})
		assertPrereqIDs(t, dag, "arith.ops.compensation", []string{"arith.add.double", "arith.sub.single", "arith.ops.making_ten"})
		assertPrereqIDs(t, dag, "arith.div.long", []string{"arith.div.partial_quotients", "arith.mult.triple", "arith.sub.zeros"})
		assertPrereqIDs(t, dag, "frac.mixed.add", []string{"frac.add.same", "frac.mixed.convert"})
		assertPrereqIDs(t, dag, "frac.mixed.sub", []string{"frac.sub.same", "frac.mixed.add"})
		assertPrereqIDs(t, dag, "arith.word.comparison", []string{"arith.mult.double", "arith.div.partial_quotients", "arith.sub.borrow"})
		assertPrereqIDs(t, dag, "arith.word.multi_step", []string{"arith.mult.double", "arith.div.interpret_remainder", "arith.sub.zeros", "arith.add.triple"})
		assertPrereqIDs(t, dag, "prealg.func.rule", []string{"arith.sub.borrow", "arith.mult.tables", "arith.mult.double", "arith.factor.even_odd"})
		assertPrereqIDs(t, dag, "arith.dec.intro", []string{"arith.place.hundreds", "frac.basics.parts"})
		assertPrereqIDs(t, dag, "arith.dec.add", []string{"arith.dec.intro", "frac.basics.equivalent", "frac.add.same"})
		assertPrereqIDs(t, dag, "prealg.measure.convert", []string{"arith.mult.double", "arith.place.thousands", "arith.time.elapsed", "arith.sub.zeros", "arith.add.four_digit"})
		assertPrereqIDs(t, dag, "stat.data.line_plot", []string{"frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub"})

		// Verify canonical title alignment.
		if got := dag.Concept("arith.ops.compensation").Label; got != "Addition by compensation" {
			t.Fatalf("unexpected compensation label: %q", got)
		}
		if got := dag.Concept("arith.mult.double").Label; got != "Two-digit multiplication" {
			t.Fatalf("unexpected mult.double label: %q", got)
		}
		if got := dag.Concept("arith.sub.single").Label; got != "Single-digit subtraction" {
			t.Fatalf("unexpected sub.single label: %q", got)
		}

		// Verify exclusion list covers every non-approved concept and zero approved ones.
		excluded := Grade4ExcludedIDs(dag)
		wantExcluded := len(dag.Order()) - len(approved)
		if len(excluded) != wantExcluded {
			t.Fatalf("excluded count = %d, want %d", len(excluded), wantExcluded)
		}
		for _, id := range excluded {
			if approved[id] {
				t.Fatalf("approved Grade 4 concept %q appeared in Grade4ExcludedIDs", id)
			}
		}
	})

	t.Run("small stub DAG does not activate Grade 4 exclusions", func(t *testing.T) {
		stub, err := Build([]Concept{
			{ID: "a", Label: "A", Domain: "d", MasteryThreshold: MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
			{ID: "b", Label: "B", Domain: "d", Prerequisites: []string{"a"}, MasteryThreshold: MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if HasGrade4Catalog(stub) {
			t.Fatal("small stub must not report HasGrade4Catalog")
		}
		if got := Grade4ExcludedIDs(stub); len(got) != 0 {
			t.Fatalf("small stub returned exclusions: %v", got)
		}
	})
}

func assertPrereqIDs(t *testing.T, dag *DAG, id string, want []string) {
	t.Helper()
	c := dag.Concept(id)
	if c == nil {
		t.Fatalf("concept %q missing", id)
	}
	if !reflect.DeepEqual(c.Prerequisites, want) {
		t.Fatalf("%s prerequisites = %v, want %v", id, c.Prerequisites, want)
	}
}
