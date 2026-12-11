package prealgebra

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newSolvedPrealgebraRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func TestPrealgIneqOneStepWorkedSolutionUsesBorder(t *testing.T) {
	reg := newSolvedPrealgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`satisfies \$x ([+-]) (\d+) > (-?\d+)\$\?`)
	seenPos, seenNeg, seenZero := false, false, false

	for seed := int64(1); seed <= 60; seed++ {
		diff := float64(seed%6) / 5.0
		p, err := reg.GenerateContext("prealg.ineq.one_step", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		mag, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		b := mag
		if m[1] == "-" {
			b = -mag
		}
		switch {
		case b > 0:
			seenPos = true
		case b < 0:
			seenNeg = true
		default:
			seenZero = true
		}

		border := c - b
		wantX := border + 1
		wantStr := strconv.Itoa(wantX)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected true answer %q: %+v", seed, wantStr, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(border)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted border %d for strict >", seed, border)
		}

		if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
			t.Fatalf("seed %d: unresolved placeholders %v in %q", seed, left, p.Explanation)
		}
		wantIneq := fmt.Sprintf("That leaves x > %d.", border)
		if !strings.Contains(p.Explanation, wantIneq) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantIneq, p.Explanation)
		}
		wantClose := fmt.Sprintf("The smallest integer greater than %d is %d.", border, wantX)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantClose, p.Explanation)
		}
		falseIneq := fmt.Sprintf("x > %d", wantX)
		if strings.Contains(p.Explanation, falseIneq) {
			t.Fatalf("seed %d (%q): false inequality %q leaked into:\n%s", seed, p.Question, falseIneq, p.Explanation)
		}
		if strings.Contains(p.Explanation, "+ -") {
			t.Fatalf("seed %d (%q): unsimplified '+ -' in:\n%s", seed, p.Question, p.Explanation)
		}
	}
	if !seenPos || !seenNeg || !seenZero {
		t.Fatalf("expected positive, negative and zero b samples; got pos=%v neg=%v zero=%v", seenPos, seenNeg, seenZero)
	}
}

func TestRatioOpsProportionWorkedSolutionCrossMultipliesOppositeTerms(t *testing.T) {
	reg := newSolvedPrealgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\} = \\frac\{x\}\{(\d+)\}`)
	checkedDistinct := 0

	for seed := int64(1); seed <= 40; seed++ {
		diff := float64(seed%6) / 5.0
		p, err := reg.GenerateContext("ratio.ops.proportion", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		if a != b {
			checkedDistinct++
		}

		ac := a * c
		if ac%b != 0 {
			t.Fatalf("seed %d (%q): non-integer proportion solution %d/%d", seed, p.Question, ac, b)
		}
		wantX := ac / b
		wantStr := strconv.Itoa(wantX)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected true answer %q: %+v", seed, wantStr, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantX+1)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted wrong answer %d", seed, wantX+1)
		}

		if strings.Contains(p.Explanation, "multiply the tops together and the bottoms together") {
			t.Fatalf("seed %d: false cross-multiplication rule in:\n%s", seed, p.Explanation)
		}
		wantEq := fmt.Sprintf("%dx = %d × %d = %d.", b, a, c, ac)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantEq, p.Explanation)
		}
		wantDiv := fmt.Sprintf("x = %d ÷ %d = %d.", ac, b, wantX)
		if !strings.Contains(p.Explanation, wantDiv) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantDiv, p.Explanation)
		}

		// Verify the Go fallback explanation directly without schema assembly.
		rawReg := generator.NewRegistry()
		Register(rawReg)
		rawP, err := rawReg.GenerateContext("ratio.ops.proportion", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: raw generate: %v", seed, err)
		}
		wantFallback := fmt.Sprintf("%dx = %d \\times %d = %d", b, a, c, ac)
		if !strings.Contains(rawP.Explanation, wantFallback) {
			t.Fatalf("seed %d (%q): fallback missing %q in:\n%s", seed, rawP.Question, wantFallback, rawP.Explanation)
		}
	}
	if checkedDistinct < 10 {
		t.Fatalf("expected at least 10 samples with a != b, got %d", checkedDistinct)
	}
}

func TestArithNegAbsValueWorkedSolutionStatesNonNegativeDistance(t *testing.T) {
	reg := newSolvedPrealgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`\$\|(-?\d+)\| =\$ \?`)
	seenNeg, seenNonNeg := false, false

	for seed := int64(1); seed <= 60; seed++ {
		diff := float64(seed%6) / 5.0
		p, err := reg.GenerateContext("arith.neg.abs_value", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		n, _ := strconv.Atoi(m[1])
		absN := n
		if absN < 0 {
			seenNeg = true
			absN = -absN
		} else {
			seenNonNeg = true
		}
		wantStr := strconv.Itoa(absN)

		if p.Answer != wantStr {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q: %+v", seed, wantStr, res)
		}
		if n < 0 {
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(n)); res.Correct {
				t.Fatalf("seed %d: Router.Grade accepted negative %d for |%d|", seed, n, n)
			}
			falseDist := fmt.Sprintf("%d is %d units from zero.", n, n)
			if strings.Contains(p.Explanation, falseDist) {
				t.Fatalf("seed %d: negative distance %q in:\n%s", seed, falseDist, p.Explanation)
			}
		}
		wantDist := fmt.Sprintf("%d is %d units from zero.", n, absN)
		if !strings.Contains(p.Explanation, wantDist) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantDist, p.Explanation)
		}
	}
	if !seenNeg || !seenNonNeg {
		t.Fatalf("expected both negative and non-negative n; got neg=%v nonNeg=%v", seenNeg, seenNonNeg)
	}
}

func TestDecBasicsCompareWorkedSolutionMatchesSign(t *testing.T) {
	reg := newSolvedPrealgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`Compare: (\d+\.\d{2}) __ (\d+\.\d{2})`)
	seenLT, seenGT, seenEQ := false, false, false

	for seed := int64(1); seed <= 6000 && (!seenLT || !seenGT || !seenEQ); seed++ {
		diff := 0.0
		if seed <= 40 {
			diff = float64(seed%6) / 5.0
		}
		p, err := reg.GenerateContext("dec.basics.compare", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		aVal, _ := strconv.ParseFloat(m[1], 64)
		bVal, _ := strconv.ParseFloat(m[2], 64)
		aCents := int(math.Round(aVal * 100))
		bCents := int(math.Round(bVal * 100))

		var wantOp, wrongOp, wantStep string
		switch {
		case aCents < bCents:
			seenLT = true
			wantOp, wrongOp = "<", ">"
			wantStep = fmt.Sprintf("%s is less than %s", m[1], m[2])
		case aCents > bCents:
			seenGT = true
			wantOp, wrongOp = ">", "<"
			wantStep = fmt.Sprintf("%s is greater than %s", m[1], m[2])
		default:
			seenEQ = true
			wantOp, wrongOp = "=", ">"
			wantStep = fmt.Sprintf("%s and %s match in every place value", m[1], m[2])
		}

		if p.Answer != wantOp {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantOp)
		}
		if res := router.Grade(grader.GradingComparison, p.Answer, wantOp); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q: %+v", seed, wantOp, res)
		}
		if res := router.Grade(grader.GradingComparison, p.Answer, wrongOp); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted %q for %s %s %s", seed, wrongOp, m[1], wantOp, m[2])
		}

		if !strings.Contains(p.Explanation, wantStep) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantStep, p.Explanation)
		}
		if wantOp != ">" && strings.Contains(p.Explanation, "the larger one comes first") {
			t.Fatalf("seed %d (%q): false 'larger one comes first' in:\n%s", seed, p.Question, p.Explanation)
		}
		if wantOp != ">" && strings.Contains(p.Explanation, "the larger number comes first") {
			t.Fatalf("seed %d (%q): false 'larger number comes first' in:\n%s", seed, p.Question, p.Explanation)
		}
	}
	if !seenLT || !seenGT || !seenEQ {
		t.Fatalf("expected <, > and = draws; got lt=%v gt=%v eq=%v", seenLT, seenGT, seenEQ)
	}
}

func TestRatioBasicsConceptWorkedSolutionClosesWithReducedRatio(t *testing.T) {
	reg := newSolvedPrealgebraRegistry(t)
	gen, err := reg.Get("ratio.basics.concept")
	if err != nil {
		t.Fatalf("get generator: %v", err)
	}
	gg, ok := gen.(generator.GradedGenerator)
	if !ok {
		t.Fatalf("ratio.basics.concept is not a GradedGenerator")
	}

	re := regexp.MustCompile(`Write the ratio of (\d+) to (\d+) in simplest form\.`)
	seenReduced, seenCoprime := false, false

	for seed := int64(1); seed <= 60; seed++ {
		diff := float64(seed%6) / 5.0
		p, err := reg.GenerateContext("ratio.basics.concept", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])

		// Independent GCF search (does not call production ratioGCD).
		gcf := 1
		limit := a
		if b < limit {
			limit = b
		}
		for d := limit; d >= 2; d-- {
			if a%d == 0 && b%d == 0 {
				gcf = d
				break
			}
		}
		sa, sb := a/gcf, b/gcf
		wantRatio := fmt.Sprintf("%d:%d", sa, sb)

		if p.Answer != wantRatio {
			t.Fatalf("seed %d (%q): answer=%q, want %q", seed, p.Question, p.Answer, wantRatio)
		}
		if res := gg.Grade(p.Answer, wantRatio); !res.Correct {
			t.Fatalf("seed %d: Grade rejected reduced %q: %+v", seed, wantRatio, res)
		}

		wantClose := fmt.Sprintf("So the ratio in simplest form is %s.", wantRatio)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantClose, p.Explanation)
		}
		if gcf > 1 {
			seenReduced = true
			unreduced := fmt.Sprintf("%d:%d", a, b)
			if res := gg.Grade(p.Answer, unreduced); res.Correct {
				t.Fatalf("seed %d: Grade accepted unreduced %q for %q", seed, unreduced, wantRatio)
			}
			wantStep := fmt.Sprintf("greatest common factor %d", gcf)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("seed %d (%q): missing reduction step %q in:\n%s", seed, p.Question, wantStep, p.Explanation)
			}
			falseClose := fmt.Sprintf("So the ratio is %s.", unreduced)
			if strings.Contains(p.Explanation, falseClose) {
				t.Fatalf("seed %d (%q): false unreduced closing %q in:\n%s", seed, p.Question, falseClose, p.Explanation)
			}
		} else {
			seenCoprime = true
			if strings.Contains(p.Explanation, "greatest common factor") {
				t.Fatalf("seed %d (%q): unexpected reduction step for coprime %d:%d:\n%s", seed, p.Question, a, b, p.Explanation)
			}
		}
	}
	if !seenReduced || !seenCoprime {
		t.Fatalf("expected both reducible and coprime ratios; got reduced=%v coprime=%v", seenReduced, seenCoprime)
	}
}
