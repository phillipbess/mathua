package algebra

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestExponentialEquationAnswerMatchesRightHandSide(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	router := grader.NewRouter()
	defer router.Close()

	gen := &eqExpGen{}
	re := regexp.MustCompile(`^Solve: \\\((\d+)\^\{x-(\d+)\} = (\d+)\\\)$`)
	for seed := int64(1); seed <= 200; seed++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5, Seed: seed})
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question shape %q", seed, p.Question)
		}
		base, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("seed %d: bad base: %v", seed, err)
		}
		pShift, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("seed %d: bad shift: %v", seed, err)
		}
		rhs, err := strconv.Atoi(m[3])
		if err != nil {
			t.Fatalf("seed %d: bad rhs: %v", seed, err)
		}

		// Derive e and x directly from the displayed equation base^(x - p) = rhs.
		e := 0
		rem := rhs
		for base > 1 && rem > 1 && rem%base == 0 {
			rem /= base
			e++
		}
		if rem != 1 || e < 1 {
			t.Fatalf("seed %d: rhs %d is not a positive power of base %d in %q", seed, rhs, base, p.Question)
		}
		wantX := e + pShift

		x, err := strconv.Atoi(p.Answer)
		if err != nil {
			t.Fatalf("seed %d: bad answer %q: %v", seed, p.Answer, err)
		}
		if x-pShift < 1 {
			t.Fatalf("seed %d: answer %d yields non-positive exponent for %q", seed, x, p.Question)
		}
		if got := mathutil.IntPow(base, x-pShift); got != rhs {
			t.Fatalf("seed %d: %d^(%d-%d) = %d, want %d for %q", seed, base, x, pShift, got, rhs, p.Question)
		}

		if res := router.Grade(grader.GradingSymbolic, p.Answer, strconv.Itoa(wantX)); !res.Correct {
			t.Fatalf("seed %d: Grade(%q, %d) rejected the true root of %q: %+v", seed, p.Answer, wantX, p.Question, res)
		}
		if res := router.Grade(grader.GradingSymbolic, p.Answer, strconv.Itoa(e)); res.Correct {
			t.Fatalf("seed %d: Grade(%q, %d) accepted the unshifted exponent for %q", seed, p.Answer, e, p.Question)
		}

		wantExp := fmt.Sprintf("\\(%d^{x-%d} = %d^{%d}\\) → \\(x-%d = %d\\) → \\(x = %d\\)", base, pShift, base, e, pShift, e, wantX)
		if p.Explanation != wantExp {
			t.Fatalf("seed %d: explanation = %q, want %q", seed, p.Explanation, wantExp)
		}

		assembled := loader.Assemble("alg.eq.exponential", p.Facts, p.Explanation)
		if assembled == p.Explanation {
			t.Fatalf("seed %d: solution schema did not resolve for facts %v", seed, p.Facts)
		}
		if strings.Contains(assembled, "[[") {
			t.Fatalf("seed %d: unresolved placeholder in assembled solution: %q", seed, assembled)
		}
		wantPower := fmt.Sprintf("%d^%d", base, e)
		wantStep := fmt.Sprintf("x − %d = %d, which gives x = %d", pShift, e, wantX)
		if !strings.Contains(assembled, wantPower) || !strings.Contains(assembled, wantStep) {
			t.Fatalf("seed %d: assembled solution disagrees with %q: %q", seed, p.Question, assembled)
		}
	}
}
