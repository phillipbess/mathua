package server

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/grader"
)

func checkTwoByTwoDifficultyTiers(t *testing.T, reg *generator.Registry) {
	t.Helper()
	// Entry difficulty stays approachable (<= 48).
	for seed := int64(1); seed <= 40; seed++ {
		p, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 1, Difficulty: 0.3, Seed: seed,
		})
		if err != nil {
			t.Fatalf("entry 2x2 generate: %v", err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a > 48 || b > 48 {
			t.Fatalf("entry 2x2 difficulty 0.3 exceeded approachable cap 48: %d x %d", a, b)
		}
	}
	// Upper difficulty reaches full Grade 4 two-digit range (>= 70), multiples of 10 and demanding carries.
	sawHigh, sawMult10, sawUpperWord, sawZeroOnesExpl := false, false, false, false
	for seed := int64(1); seed <= 120; seed++ {
		p, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 1, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper 2x2 generate: %v", err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if (a == 40 && b == 25) || (a == 25 && b == 40) {
			t.Fatalf("upper 2x2 leaked worked estimate pair 40 x 25: %q", p.Question)
		}
		if a >= 70 || b >= 70 {
			sawHigh = true
		}
		if a%10 == 0 || b%10 == 0 {
			sawMult10 = true
			if strings.Contains(p.Explanation, "Compute two partial products:") {
				sawZeroOnesExpl = true
			}
		}
		if ans, ok := vc2x2PureSolve("arith.mult.two_by_two", p.Question); !ok || ans != p.Answer {
			t.Fatalf("upper 2x2 solver mismatch: q=%q got=%q(%v) want=%q", p.Question, ans, ok, p.Answer)
		}
		pw, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 2, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper 2x2 word generate: %v", err)
		}
		wa, _ := strconv.Atoi(pw.Facts["a"])
		wb, _ := strconv.Atoi(pw.Facts["b"])
		if wa >= 60 || wb >= 60 {
			sawUpperWord = true
		}
		if ans, ok := vc2x2PureSolve("arith.mult.two_by_two", pw.Question); !ok || ans != pw.Answer {
			t.Fatalf("upper 2x2 word solver mismatch: q=%q got=%q(%v) want=%q", pw.Question, ans, ok, pw.Answer)
		}
	}
	if !sawHigh || !sawMult10 || !sawUpperWord || !sawZeroOnesExpl {
		t.Fatalf("upper 2x2 missing full Grade 4 coverage: high=%v mult10=%v upperWord=%v zeroOnesExpl=%v", sawHigh, sawMult10, sawUpperWord, sawZeroOnesExpl)
	}
}

func checkCompareWholeDifficultyTiers(t *testing.T, reg *generator.Registry) {
	t.Helper()
	h, _ := durableFixture(t, true)
	sawSixDigitCmp, sawSixDigitOrder := false, false
	for seed := int64(1); seed <= 90; seed++ {
		p1, err := reg.GenerateContext("arith.compare.whole", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 1, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper compare.whole KP 1: %v", err)
		}
		if strings.Contains(p1.Question, ",000") || len(strings.ReplaceAll(p1.Facts["left"], ",", "")) >= 6 {
			sawSixDigitCmp = true
		}
		ans1, ok := vc2x2PureSolve("arith.compare.whole", p1.Question)
		if !ok {
			t.Fatalf("upper compare.whole KP 1 solver failed: q=%q", p1.Question)
		}
		if res := h.app.eng.GradeAnswerForQuestion("arith.compare.whole", p1.Question, p1.Answer, ans1); !res.Correct {
			t.Fatalf("upper compare.whole KP 1 grader rejected solver %q: q=%q want=%q res=%+v", ans1, p1.Question, p1.Answer, res)
		}
		p2, err := reg.GenerateContext("arith.compare.whole", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 2, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper compare.whole KP 2: %v", err)
		}
		for _, part := range strings.Split(p2.Answer, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 100000 {
				sawSixDigitOrder = true
			}
		}
		ans2, ok := vc2x2PureSolve("arith.compare.whole", p2.Question)
		if !ok {
			t.Fatalf("upper compare.whole KP 2 solver failed: q=%q", p2.Question)
		}
		if res := h.app.eng.GradeAnswerForQuestion("arith.compare.whole", p2.Question, p2.Answer, ans2); !res.Correct {
			t.Fatalf("upper compare.whole KP 2 grader rejected solver %q: q=%q want=%q res=%+v", ans2, p2.Question, p2.Answer, res)
		}
	}
	if !sawSixDigitCmp || !sawSixDigitOrder {
		t.Fatalf("upper compare.whole must reach 6-digit numbers up to 1,000,000: cmp=%v order=%v", sawSixDigitCmp, sawSixDigitOrder)
	}
	// Entry tier stays within 3- and 4-digit numbers.
	for seed := int64(1); seed <= 40; seed++ {
		pe, err := reg.GenerateContext("arith.compare.whole", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 2, Difficulty: 0.3, Seed: seed,
		})
		if err != nil {
			t.Fatalf("entry compare.whole KP 2: %v", err)
		}
		for _, part := range strings.Split(pe.Answer, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 10000 {
				t.Fatalf("entry compare.whole difficulty 0.3 exceeded 4-digit cap: %s", pe.Answer)
			}
		}
	}
	// Comma-formatted 5- and 6-digit ordering answers (with and without spaces) grade accurately and diagnose reversal.
	q6 := "Order these numbers from least to greatest: 130,200; 82,400; 102,200. Enter them separated by commas (for example 985, 1024, 4280)."
	for _, good := range []string{"82400,102200,130200", "82,400, 102,200, 130,200", "82,400,102,200,130,200", "82,400; 102,200; 130,200", "82,400 < 102,200 < 130,200"} {
		if res := h.app.eng.GradeAnswerForQuestion("arith.compare.whole", q6, "82400,102200,130200", good); !res.Correct {
			t.Fatalf("upper compare.whole KP 2 rejected valid comma-formatted answer %q: %+v", good, res)
		}
	}
	for _, revAns := range []string{"130,200, 102,200, 82,400", "130,200,102,200,82,400"} {
		if rev := h.app.eng.GradeAnswerForQuestion("arith.compare.whole", q6, "82400,102200,130200", revAns); rev.Correct || !strings.Contains(rev.Diagnosis, "greatest to least") {
			t.Fatalf("upper compare.whole KP 2 missing reversal diagnosis for %q: %+v", revAns, rev)
		}
	}
	q5v6 := "Compare 88,640 and 104,094. Choose the symbol that makes 88,640 ___ 104,094 true.\n\nA) less than (<)\n\nB) greater than (>)\n\nC) equal to (=)"
	if res5v6 := h.app.eng.GradeAnswerForQuestion("arith.compare.whole", q5v6, "less than (<)", "B"); res5v6.Correct || strings.Contains(res5v6.Diagnosis, "3-digit") {
		t.Fatalf("5-vs-6 digit compare.whole miss leaked 3-digit wording: %+v", res5v6)
	}
}

func checkWordProblemAndFlagOffControls(t *testing.T, reg *generator.Registry) {
	t.Helper()
	// Word-problem unknown-position variety across multiplicative comparisons.
	compKinds := map[string]bool{}
	for seed := int64(1); seed <= 90; seed++ {
		p, err := reg.GenerateContext("arith.word.comparison", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 0, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("arith.word.comparison generate: %v", err)
		}
		compKinds[p.Facts["kind"]] = true
	}
	for _, want := range []string{"mult_larger", "add_larger", "find_mult", "find_smaller"} {
		if !compKinds[want] {
			t.Fatalf("arith.word.comparison missing unknown-position variety %q: %v", want, compKinds)
		}
	}
	// Flag-off parity: Grade4=false keeps native non-Grade4 remainder and equivalent-fraction paths.
	regOff := generator.NewRegistry()
	genall.Register(regOff)
	regOff.SetGrade4(false)
	for seed := int64(1); seed <= 30; seed++ {
		p, err := regOff.GenerateContext("arith.div.interpret_remainder", generator.GeneratorContext{
			Grade4: false, KPOrdinal: 0, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("flag-off interpret_remainder: %v", err)
		}
		if p.Facts["mode"] == "leftover" {
			t.Fatalf("flag-off interpret_remainder leaked Grade 4 leftover mode: %q", p.Question)
		}
		pe, err := regOff.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{
			Grade4: false, KPOrdinal: 1, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("flag-off equiv frac: %v", err)
		}
		if strings.Contains(pe.Question, "smaller denominator") || strings.Contains(pe.Question, "that has numerator") {
			t.Fatalf("flag-off frac.basics.equivalent leaked Grade 4 prompt: %q", pe.Question)
		}
	}
}

func checkEquivFracAndRemainderVariety(t *testing.T, reg *generator.Registry) {
	t.Helper()
	h, _ := durableFixture(t, true)
	kinds := map[string]bool{}
	for seed := int64(1); seed <= 120; seed++ {
		p, err := reg.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 1, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper equiv frac: %v", err)
		}
		kinds[p.Facts["kind"]] = true
		if ans, ok := vc2x2PureSolve("frac.basics.equivalent", p.Question); !ok || ans != p.Answer {
			t.Fatalf("upper equiv frac solver mismatch (%s): q=%q got=%q(%v) want=%q", p.Facts["kind"], p.Question, ans, ok, p.Answer)
		}
		res := h.app.eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, p.Answer)
		if !res.Correct {
			t.Fatalf("upper equiv frac failed self-grading (%s): q=%q ans=%q res=%+v", p.Facts["kind"], p.Question, p.Answer, res)
		}
	}
	for _, wantKind := range []string{"scale_down", "missing_denominator", "tenths_hundredths"} {
		if !kinds[wantKind] {
			t.Fatalf("upper frac.basics.equivalent must include %s decision variety, got %v", wantKind, kinds)
		}
	}
	// Wrong-answer grading and non-leaking feedback for scale_down and missing_denominator.
	firstMsg := func(r grader.Result) string {
		if strings.TrimSpace(r.Diagnosis) != "" {
			return r.Diagnosis
		}
		return r.Feedback
	}
	qScaleDown := "A strip has \\(\\frac{6}{9}\\) shaded. Write an equivalent fraction with smaller denominator 3."
	if r := h.app.eng.GradeAnswerForQuestion("frac.basics.equivalent", qScaleDown, "2/3", "6/9"); r.Correct || !strings.Contains(firstMsg(r), "smaller denominator") || strings.Contains(firstMsg(r), "2/3") {
		t.Fatalf("scale_down wrong-denominator feedback invalid: %+v", r)
	}
	qMissDen := "Write a fraction equal to \\(\\frac{2}{5}\\) that has numerator 6."
	if r := h.app.eng.GradeAnswerForQuestion("frac.basics.equivalent", qMissDen, "6/15", "2/5"); r.Correct || !strings.Contains(firstMsg(r), "numerator") || strings.Contains(firstMsg(r), "6/15") {
		t.Fatalf("missing_denominator wrong-numerator feedback invalid: %+v", r)
	}
	if r := h.app.eng.GradeAnswerForQuestion("frac.basics.equivalent", qMissDen, "6/15", "6/10"); r.Correct || strings.TrimSpace(firstMsg(r)) == "" || strings.Contains(firstMsg(r), "6/15") {
		t.Fatalf("missing_denominator wrong-value feedback invalid: %+v", r)
	}

	modes := map[string]bool{}
	sawLargeDiv := false
	for seed := int64(1); seed <= 120; seed++ {
		p, err := reg.GenerateContext("arith.div.interpret_remainder", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 0, Difficulty: 0.8, Seed: seed,
		})
		if err != nil {
			t.Fatalf("upper interpret_remainder: %v", err)
		}
		modes[p.Facts["mode"]] = true
		if tot, _ := strconv.Atoi(p.Facts["total"]); tot >= 100 {
			sawLargeDiv = true
		}
		if ans, ok := vc2x2PureSolve("arith.div.interpret_remainder", p.Question); !ok || ans != p.Answer {
			t.Fatalf("upper interpret_remainder solver mismatch (%s): q=%q got=%q(%v) want=%q", p.Facts["mode"], p.Question, ans, ok, p.Answer)
		}
		if p.Facts["mode"] == "leftover" {
			diagQ := engine.Grade4Diagnose("arith.div.interpret_remainder", p.Question, grader.GradingNumeric, p.Answer, p.Facts["quotient"])
			if !strings.Contains(diagQ, "left over") {
				t.Fatalf("leftover interpret_remainder quotient miss missing targeted cue: q=%q diag=%q", p.Question, diagQ)
			}
			resMiss := h.app.eng.GradeAnswerForQuestion("arith.div.interpret_remainder", p.Question, p.Answer, "999")
			if resMiss.Correct || strings.TrimSpace(resMiss.Feedback) == "" || strings.Contains(resMiss.Feedback, p.Answer+" left over") {
				t.Fatalf("leftover interpret_remainder miss returned weak/leaky feedback: %+v", resMiss)
			}
		}
	}
	for _, m := range []string{"full", "needed", "leftover"} {
		if !modes[m] {
			t.Fatalf("independent arith.div.interpret_remainder must cover mode %s, got %v", m, modes)
		}
	}
	if !sawLargeDiv {
		t.Fatalf("upper arith.div.interpret_remainder should reach 3-digit dividends >= 100")
	}
}

// TestGrade4UpperDifficultyAndVarietySentinel verifies Workstream 2 full Grade 4
// difficulty ceilings, entry-vs-upper separation, decision variety, solver
// parity and feedback coherence across two-digit multiplication, whole-number
// comparison, equivalent fractions and remainder interpretation.
func TestGrade4UpperDifficultyAndVarietySentinel(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	genall.Register(reg)
	reg.SetGrade4(true)

	checkTwoByTwoDifficultyTiers(t, reg)
	checkCompareWholeDifficultyTiers(t, reg)
	checkEquivFracAndRemainderVariety(t, reg)
	checkWordProblemAndFlagOffControls(t, reg)
}
