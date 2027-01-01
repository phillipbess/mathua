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

type scriptedCompareGen struct {
	seq []generator.Problem
	idx int
}

func (g *scriptedCompareGen) Generate(_ generator.GeneratorContext) generator.Problem {
	p := g.seq[g.idx%len(g.seq)]
	g.idx++
	return p
}

func TestGrade4DiagnosticShortcutContrast(t *testing.T) {
	d, err := concepts.Build([]concepts.Concept{
		{ID: "frac.ops.compare", Label: "Compare fractions", Domain: "fractions", Subdomain: "ops", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	agree1 := generator.Problem{Question: `Compare: $\frac{3}{4} \_\_ \frac{1}{2}$`, Answer: ">"}
	agree2 := generator.Problem{Question: `Compare: $\frac{5}{6} \_\_ \frac{1}{4}$`, Answer: ">"}
	eqNum := generator.Problem{Question: `Compare: $\frac{3}{4} \_\_ \frac{3}{8}$`, Answer: ">"}
	contra := generator.Problem{Question: `Compare: $\frac{3}{5} \_\_ \frac{4}{8}$`, Answer: ">"}

	// 1. Grade 4 2-probe direct placement: probe 1 agrees, probe 2 must skip
	// favorable and equal-numerator draws to serve a direct contradiction across restart.
	reg := generator.NewRegistry()
	reg.SetGrade4(true)
	if err := reg.Register("frac.ops.compare", &scriptedCompareGen{seq: []generator.Problem{agree1, agree2, eqNum, contra}}); err != nil {
		t.Fatal(err)
	}
	eng := NewEngine(d, reg)
	s := eng.StartWithPathFocus(d.Order(), []string{"frac.ops.compare"})
	s.ID = "g4-frac-contrast"
	p1, _, err := eng.NextQuestion(s)
	if err != nil || p1.Question != agree1.Question {
		t.Fatalf("probe 1 = %v (%v), want agree1", p1, err)
	}
	eng.RecordAnswer(s, "frac.ops.compare", true, true)
	snap, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	s, err = eng.Decode(snap)
	if err != nil {
		t.Fatal(err)
	}
	p2, _, err := eng.NextQuestion(s)
	if err != nil || p2.Question != contra.Question {
		t.Fatalf("probe 2 = %q (%v), want direct contradiction %q", p2.Question, err, contra.Question)
	}

	// 2. Single-probe upper-challenge anchor must open directly on a contradiction.
	reg2 := generator.NewRegistry()
	reg2.SetGrade4(true)
	if err := reg2.Register("frac.ops.compare", &scriptedCompareGen{seq: []generator.Problem{agree1, eqNum, contra}}); err != nil {
		t.Fatal(err)
	}
	eng2 := NewEngine(d, reg2)
	s2 := eng2.StartWithPathFocus(d.Order(), []string{"frac.ops.compare"})
	s2.ID = "g4-frac-upper"
	s2.upperChallenges = map[string]bool{"frac.ops.compare": true}
	pu, _, err := eng2.NextQuestion(s2)
	if err != nil || pu.Question != contra.Question {
		t.Fatalf("upper challenge probe = %q (%v), want direct contradiction", pu.Question, err)
	}

	// 3. Flag-off diagnostic stays untouched (serves scripted sequence verbatim).
	regOff := generator.NewRegistry()
	regOff.SetGrade4(false)
	if err := regOff.Register("frac.ops.compare", &scriptedCompareGen{seq: []generator.Problem{agree1, agree2}}); err != nil {
		t.Fatal(err)
	}
	engOff := NewEngine(d, regOff)
	sOff := engOff.StartWithPathFocus(d.Order(), []string{"frac.ops.compare"})
	_, _, _ = engOff.NextQuestion(sOff)
	engOff.RecordAnswer(sOff, "frac.ops.compare", true, true)
	pOff2, _, err := engOff.NextQuestion(sOff)
	if err != nil || pOff2.Question != agree2.Question {
		t.Fatalf("flag-off probe 2 = %q (%v), want verbatim %q", pOff2.Question, err, agree2.Question)
	}

	// 4. RetryServe rollback restores lastContrastMet for the retried probe.
	regRetry := generator.NewRegistry()
	regRetry.SetGrade4(true)
	if err := regRetry.Register("frac.ops.compare", &scriptedCompareGen{seq: []generator.Problem{contra, agree1}}); err != nil {
		t.Fatal(err)
	}
	engRetry := NewEngine(d, regRetry)
	sRetry := engRetry.StartWithPathFocus(d.Order(), []string{"frac.ops.compare"})
	sRetry.beliefs["frac.ops.compare"] = 0.8
	if _, _, err := engRetry.NextQuestion(sRetry); err != nil {
		t.Fatal(err)
	}
	engRetry.RecordAnswer(sRetry, "frac.ops.compare", false, false)
	if _, _, err := engRetry.NextQuestion(sRetry); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := engRetry.RetryServe(sRetry, "frac.ops.compare"); err != nil {
		t.Fatalf("RetryServe failed: %v", err)
	}
	if !sRetry.lastContrastMet || sRetry.lastContrastTag != "direct_contra" {
		t.Fatalf("RetryServe did not restore contrast metadata: met=%v tag=%q", sRetry.lastContrastMet, sRetry.lastContrastTag)
	}
	checkDiagDecBidirectionalContrast(t)
}

func checkDiagDecBidirectionalContrast(t *testing.T) {
	t.Helper()
	// Bidirectional decimal comparison placement across restart: after a
	// shorter_larger probe (0.6 > 0.56), probe 2 skips another shorter_larger
	// (0.41 < 0.5) and serves longer_larger (0.77 > 0.7).
	dDec, err := concepts.Build([]concepts.Concept{
		{ID: "arith.dec.compare", Label: "Compare decimals", Domain: "arithmetic", Subdomain: "decimals", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	decShort1 := generator.Problem{Question: "Compare 0.6 and 0.56. Choose >, < or =.", Answer: "greater than (>)"}
	decShort2 := generator.Problem{Question: "Compare 0.41 and 0.5. Choose >, < or =.", Answer: "less than (<)"}
	decLong := generator.Problem{Question: "Compare 0.77 and 0.7. Choose >, < or =.", Answer: "greater than (>)"}
	regDec := generator.NewRegistry()
	regDec.SetGrade4(true)
	if err := regDec.Register("arith.dec.compare", &scriptedCompareGen{seq: []generator.Problem{decShort1, decShort2, decLong}}); err != nil {
		t.Fatal(err)
	}
	engDec := NewEngine(dDec, regDec)
	sDec := engDec.StartWithPathFocus(dDec.Order(), []string{"arith.dec.compare"})
	sDec.ID = "g4-dec-bidir"
	dp1, _, err := engDec.NextQuestion(sDec)
	if err != nil || dp1.Question != decShort1.Question {
		t.Fatalf("dec probe 1 = %v (%v), want decShort1", dp1, err)
	}
	engDec.RecordAnswer(sDec, "arith.dec.compare", true, true)
	decSnap, err := sDec.Encode()
	if err != nil {
		t.Fatal(err)
	}
	sDec, err = engDec.Decode(decSnap)
	if err != nil {
		t.Fatal(err)
	}
	dp2, _, err := engDec.NextQuestion(sDec)
	if err != nil || dp2.Question != decLong.Question {
		t.Fatalf("dec probe 2 = %q (%v), want longer_larger %q", dp2.Question, err, decLong.Question)
	}
}
