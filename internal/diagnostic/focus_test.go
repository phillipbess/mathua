package diagnostic

import (
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
)

// pathOf returns the whole prerequisite closure in the DAG's own order.
func pathOf(t *testing.T, d *concepts.DAG) []*concepts.Concept {
	t.Helper()
	return d.Order()
}

// Report 117 was a learner who chose linear algebra, analysis and abstract
// algebra and was asked "what is the opposite of 1" first. The closure of that
// selection is 246 concepts and its highest-influence node is a root, so the
// first probe was arithmetic. The focus does not drop the foundations: it makes
// the chosen concepts outrank them while both remain equally uncertain.
func TestFocusProbesTheChosenConceptFirst(t *testing.T) {
	d := testDAG(t)
	eng := NewEngine(d, mustRegistry(t))
	path := pathOf(t, d)

	plain := eng.StartWithPath(path)
	if _, cid, err := eng.NextQuestion(plain); err != nil {
		t.Fatalf("next question: %v", err)
	} else if cid == "c" {
		t.Fatalf("without a focus the first probe was the chosen concept, so this test proves nothing")
	}

	focused := eng.StartWithPathFocus(path, []string{"c"})
	if _, cid, err := eng.NextQuestion(focused); err != nil {
		t.Fatalf("next question: %v", err)
	} else if cid != "c" {
		t.Fatalf("first probe with focus c = %q, want %q", cid, "c")
	}
}

func TestFocusStillAsksTheFoundations(t *testing.T) {
	d := testDAG(t)
	eng := NewEngine(d, mustRegistry(t))
	path := pathOf(t, d)

	s := eng.StartWithPathFocus(path, []string{"d"})
	asked := map[string]bool{}
	for {
		_, cid, err := eng.NextQuestion(s)
		if err != nil {
			t.Fatalf("next question: %v", err)
		}
		if cid == "" {
			break
		}
		asked[cid] = true
		eng.SettleCurrent(s)
	}
	for _, want := range []string{"a", "b", "c", "d"} {
		if !asked[want] {
			t.Errorf("concept %q was never asked; focus must not drop the path", want)
		}
	}
}

func TestFocusSurvivesARestart(t *testing.T) {
	d := testDAG(t)
	eng := NewEngine(d, mustRegistry(t))
	path := pathOf(t, d)

	s := eng.StartWithPathFocus(path, []string{"c"})
	s.ID = "focus-restart"
	data, err := s.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	restored, err := eng.Decode(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, cid, err := eng.NextQuestion(restored); err != nil {
		t.Fatalf("next question: %v", err)
	} else if cid != "c" {
		t.Fatalf("first probe after a restart = %q, want %q", cid, "c")
	}
}

type probeContext struct{ ctx generator.GeneratorContext }

func (p *probeContext) Generate(ctx generator.GeneratorContext) generator.Problem {
	p.ctx = ctx
	return generator.Problem{Question: "2 + 3 = ?", Answer: "5"}
}

func TestGrade4PlacementFocus(t *testing.T) {
	d := testDAG(t)
	reg := generator.NewRegistry()
	gen := new(probeContext)
	for _, c := range d.Order() {
		if err := reg.Register(c.ID, gen); err != nil {
			t.Fatal(err)
		}
	}
	engine := NewEngine(d, reg)
	for _, tc := range []struct {
		focus []string
		want  string
	}{
		{[]string{"c"}, "c"},
		{[]string{"c", "d"}, ""},
		{nil, ""},
	} {
		s := engine.StartWithPathFocus(d.Order(), tc.focus)
		s.ID = "placement-focus"
		data, err := s.Encode()
		if err != nil {
			t.Fatal(err)
		}
		s, err = engine.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if q, _, err := engine.NextQuestion(s); err != nil || q == nil {
			t.Fatalf("first probe: %v %v", q, err)
		}
		if gen.ctx.PlacementGoal != tc.want || gen.ctx.Difficulty != 0.3 || gen.ctx.Seed != 0 || gen.ctx.KPOrdinal != 0 {
			t.Fatalf("focus %v generated with %+v", tc.focus, gen.ctx)
		}
	}
}

func TestGrade4CappedMultiGoalPlacementFocus(t *testing.T) {
	d, err := concepts.Build([]concepts.Concept{
		{ID: "arith.mult.concept", Label: "Equal groups", Domain: "arithmetic", Subdomain: "mult", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
		{ID: "arith.mult.tables", Label: "Multiplication tables", Domain: "arithmetic", Subdomain: "mult", Prerequisites: []string{"arith.mult.concept"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
		{ID: "arith.mult.double", Label: "Two-digit multiplication", Domain: "arithmetic", Subdomain: "mult", Prerequisites: []string{"arith.mult.tables"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
		{ID: "arith.sub.zeros", Label: "Subtract across zeros", Domain: "arithmetic", Subdomain: "sub", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	gen := new(probeContext)
	for _, c := range d.Order() {
		if err := reg.Register(c.ID, gen); err != nil {
			t.Fatal(err)
		}
	}
	eng := NewEngine(d, reg)

	// Capped multi-goal family placement retains PlacementGoal="arith.mult.double" across encode/decode.
	s := eng.StartWithPathFocus(d.Order(), []string{"arith.mult.double", "arith.sub.zeros"})
	s.ID = "capped-multi-focus"
	s.SetMaxQuestions(20)
	data, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	s, err = eng.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if q, _, err := eng.NextQuestion(s); err != nil || q == nil {
		t.Fatalf("first probe: %v %v", q, err)
	}
	if gen.ctx.PlacementGoal != "arith.mult.double" {
		t.Fatalf("capped multi-goal PlacementGoal = %q, want arith.mult.double", gen.ctx.PlacementGoal)
	}

	// Uncapped multi-goal placement preserves native empty PlacementGoal.
	s2 := eng.StartWithPathFocus(d.Order(), []string{"arith.mult.double", "arith.sub.zeros"})
	s2.ID = "uncapped-multi-focus"
	if q, _, err := eng.NextQuestion(s2); err != nil || q == nil {
		t.Fatalf("uncapped probe: %v %v", q, err)
	}
	if gen.ctx.PlacementGoal != "" {
		t.Fatalf("uncapped multi-goal PlacementGoal = %q, want empty", gen.ctx.PlacementGoal)
	}
}
