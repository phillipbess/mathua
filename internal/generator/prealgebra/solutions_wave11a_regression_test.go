package prealgebra

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func TestDecBasicsNumberLineKP2RoundsWholeNumber(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP2 := regexp.MustCompile(`sits at (\d+)\.(\d) on a number line\. To which whole number`)
	seenUp, seenDown := false, false

	for seed := int64(1); seed <= 40; seed++ {
		p, err := reg.GenerateContext("dec.basics.number_line", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		base, _ := strconv.Atoi(m[1])
		tenths, _ := strconv.Atoi(m[2])
		want := base
		var wantPhrase string
		if tenths >= 5 {
			seenUp = true
			want = base + 1
			wantPhrase = fmt.Sprintf("rounds up to the whole number %d.", want)
		} else {
			seenDown = true
			wantPhrase = fmt.Sprintf("rounds down to the whole number %d.", want)
		}
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted %d", seed, want+1)
		}
		if strings.Contains(p.Explanation, fmt.Sprintf("So the point is %d tenths above the lower integer.", want)) {
			t.Fatalf("seed %d (%q): false tenths closing in:\n%s", seed, p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantPhrase) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantPhrase, p.Explanation)
		}
	}
	if !seenUp || !seenDown {
		t.Fatalf("expected both round-up and round-down draws; got up=%v down=%v", seenUp, seenDown)
	}
}

func TestPrealgVarIndependentDependentKP2SolvesForInput(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP2 := regexp.MustCompile(`multiplies the input by (\d+) and then adds (\d+)\. What input gives an output of (\d+)\?`)
	for seed := int64(1); seed <= 30; seed++ {
		p, err := reg.GenerateContext("prealg.var.independent_dependent", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		rate, _ := strconv.Atoi(m[1])
		start, _ := strconv.Atoi(m[2])
		output, _ := strconv.Atoi(m[3])
		diff := output - start
		if diff%rate != 0 {
			t.Fatalf("seed %d (%q): non-integer input (%d-%d)/%d", seed, p.Question, output, start, rate)
		}
		want := diff / rate
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(output)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted output %d for input %d", seed, output, want)
		}
		if strings.Contains(p.Explanation, fmt.Sprintf("The output is %d.", want)) {
			t.Fatalf("seed %d (%q): called input answer 'The output' in:\n%s", seed, p.Question, p.Explanation)
		}
		wantStep := fmt.Sprintf("%d ÷ %d = %d.", diff, rate, want)
		if !strings.Contains(p.Explanation, wantStep) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantStep, p.Explanation)
		}
	}
}

func TestPctOpsConcentrationKP3TargetDilutionSetup(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP3 := regexp.MustCompile(`contains (\d+) mL of solute dissolved in (\d+) mL of solution\. How many mL of water must be added to make a (\d+)% solution\?`)
	for seed := int64(1); seed <= 60; seed++ {
		p, err := reg.GenerateContext("pct.ops.concentration", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		solute, _ := strconv.Atoi(m[1])
		solution, _ := strconv.Atoi(m[2])
		percent, _ := strconv.Atoi(m[3])
		if solute >= solution {
			t.Fatalf("seed %d (%q): physically impossible solute %d >= solution %d", seed, p.Question, solute, solution)
		}
		if (solute*100)%percent != 0 {
			t.Fatalf("seed %d (%q): non-integer target volume", seed, p.Question)
		}
		targetVol := solute * 100 / percent
		want := targetVol - solution
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+5)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted wrong dilution %d", seed, want+5)
		}
		if strings.Contains(p.Explanation, "and its stated concentration is") {
			t.Fatalf("seed %d (%q): false pre-dilution concentration claim in:\n%s", seed, p.Question, p.Explanation)
		}
		wantStep := fmt.Sprintf("so add %d - %d = %d mL of water.", targetVol, solution, want)
		if !strings.Contains(p.Explanation, wantStep) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantStep, p.Explanation)
		}
	}
}

func TestRatioOpsRecipeKP3DividesByUnitAmount(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP3 := regexp.MustCompile(`for (\d+) servings uses (\d+) cups of flour\. How many servings can you make with (\d+) cups\?`)
	for seed := int64(1); seed <= 30; seed++ {
		p, err := reg.GenerateContext("ratio.ops.recipe", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		servings, _ := strconv.Atoi(m[1])
		cups, _ := strconv.Atoi(m[2])
		givenCups, _ := strconv.Atoi(m[3])
		unit := cups / servings
		want := givenCups / unit
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted %d", seed, want+1)
		}
		if strings.Contains(p.Explanation, "Multiply that amount by") || strings.Contains(p.Explanation, "The scaled quantity is") {
			t.Fatalf("seed %d (%q): false multiply-by-unknown step in:\n%s", seed, p.Question, p.Explanation)
		}
		wantDiv := fmt.Sprintf("%d ÷ %d = %d servings.", givenCups, unit, want)
		if !strings.Contains(p.Explanation, wantDiv) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantDiv, p.Explanation)
		}
	}
}

func TestPrealgExprSubstituteNegativeKP3NegativeTimesNegativeIsPositive(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP3 := regexp.MustCompile(`Evaluate (-?\d+)x ([+-]) (\d+) when x = (-\d+)\.`)
	for seed := int64(1); seed <= 30; seed++ {
		p, err := reg.GenerateContext("prealg.expr.substitute_negative", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		bMag, _ := strconv.Atoi(m[3])
		b := bMag
		if m[2] == "-" {
			b = -bMag
		}
		x, _ := strconv.Atoi(m[4])
		prod := a * x
		want := prod + b
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(-prod+b)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted wrong-sign product result", seed)
		}
		if strings.Contains(p.Explanation, "keeping the sign of the negative value") {
			t.Fatalf("seed %d (%q): false negative-sign rule on negative*negative in:\n%s", seed, p.Question, p.Explanation)
		}
		wantProd := fmt.Sprintf("(%d) × (%d) = %d.", a, x, prod)
		if !strings.Contains(p.Explanation, wantProd) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantProd, p.Explanation)
		}
	}
}

func TestDecOpsWordMultiStepKP1AddsDistinctPrices(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP1 := regexp.MustCompile(`two items costing \\?\$(\d+) and \\?\$(\d+) and pays a \\?\$(\d+) fee\.`)
	for seed := int64(1); seed <= 30; seed++ {
		p, err := reg.GenerateContext("dec.ops.word_multi_step", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP1.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: parse %q", seed, p.Question)
		}
		p1, _ := strconv.Atoi(m[1])
		p2, _ := strconv.Atoi(m[2])
		fee, _ := strconv.Atoi(m[3])
		subtotal := p1 + p2
		want := subtotal + fee
		wantStr := strconv.Itoa(want)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q", seed, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted %d", seed, want+1)
		}
		if strings.Contains(p.Explanation, "combines 2 items at") {
			t.Fatalf("seed %d (%q): false identical-price setup in:\n%s", seed, p.Question, p.Explanation)
		}
		wantAdd := fmt.Sprintf("%d + %d = %d.", p1, p2, subtotal)
		if !strings.Contains(p.Explanation, wantAdd) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantAdd, p.Explanation)
		}
	}
}
