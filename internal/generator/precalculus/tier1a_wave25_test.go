package precalculus_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/precalculus"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func wave25Tier1ARegistryAndRouter(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	precalculus.Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func wave25MustAtoi(t *testing.T, raw string) int {
	t.Helper()
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("parse integer %q: %v", raw, err)
	}
	return v
}

func wave25GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func wave25Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestTier1AWave25PointLineMatchesPromptPoint(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`from \((-?\d+),\s*(-?\d+)\) to the line (\d+)x\+(\d+)y([+-]+?\d+)?=0 equals a constant times the square root of (\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.analytic.point_line", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse point_line prompt %q", seed, p.Question)
		}
		x0 := wave25MustAtoi(t, m[1])
		y0 := wave25MustAtoi(t, m[2])
		a := wave25MustAtoi(t, m[3])
		b := wave25MustAtoi(t, m[4])
		c := 0
		if m[5] != "" {
			clean := strings.ReplaceAll(m[5], "+-", "-")
			c = wave25MustAtoi(t, clean)
		}
		radicand := wave25MustAtoi(t, m[6])
		if a*a+b*b != radicand {
			t.Fatalf("seed %d: a^2+b^2=%d != radicand %d in %q", seed, a*a+b*b, radicand, p.Question)
		}
		numer := wave25Abs(a*x0 + b*y0 + c)
		if numer%radicand != 0 {
			t.Fatalf("seed %d: distance from (%d,%d) to %dx+%dy%+d=0 has |ax0+by0+c|=%d, not a multiple of %d (prompt=%q answer=%q)",
				seed, x0, y0, a, b, c, numer, radicand, p.Question, p.Answer)
		}
		if strings.Contains(p.Question, "+-") {
			t.Fatalf("seed %d: double sign +- in prompt %q", seed, p.Question)
		}
		want := strconv.Itoa(numer / radicand)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: true constant %s rejected against answer %q (prompt=%q expl=%q)", seed, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(numer/radicand+1)); res.Correct {
			t.Fatalf("seed %d: wrong constant accepted against answer %q", seed, p.Answer)
		}
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("seed %d: explanation %q missing true constant %s", seed, p.Explanation, want)
		}
	}
}

func TestTier1AWave25InverseTrigCorrectAndConsistent(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	reKP3Bad := regexp.MustCompile(`has (\d+) horizontal asymptotes`)

	t.Run("kp2", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			seed := int64(1000 + i)
			p2, err := reg.GenerateContext("precalc.trig.inverse", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  2,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed %d kp2: generate failed: %v", seed, err)
			}
			if strings.Contains(p2.Question, "arccos(1) is pi over") {
				t.Fatalf("seed %d kp2: false arccos(1) = pi/k prompt %q answer=%q expl=%q", seed, p2.Question, p2.Answer, p2.Explanation)
			}
			if seed == 1000 {
				t.Logf("AFTER seed=1000 kp2 prompt=%q answer=%q expl=%q", p2.Question, p2.Answer, p2.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p2.Answer, "0"); !res.Correct {
				t.Fatalf("seed %d kp2: arccos(1) multiple should grade 0, got %q (prompt=%q expl=%q)", seed, p2.Answer, p2.Question, p2.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p2.Answer, "1"); res.Correct {
				t.Fatalf("seed %d kp2: wrong value 1 accepted against %q", seed, p2.Answer)
			}
			if !strings.Contains(strings.ToLower(p2.Explanation), "zero") && !strings.Contains(p2.Explanation, "0") {
				t.Fatalf("seed %d kp2: explanation %q missing zero", seed, p2.Explanation)
			}
		}
	})

	t.Run("kp3", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			seed := int64(1000 + i)
			p3, err := reg.GenerateContext("precalc.trig.inverse", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  3,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed %d kp3: generate failed: %v", seed, err)
			}
			if m := reKP3Bad.FindStringSubmatch(p3.Question); m != nil {
				t.Fatalf("seed %d kp3: contradictory prompt %q answer=%q", seed, p3.Question, p3.Answer)
			}
			if seed == 1000 {
				t.Logf("AFTER seed=1000 kp3 prompt=%q answer=%q expl=%q", p3.Question, p3.Answer, p3.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p3.Answer, "2"); !res.Correct {
				t.Fatalf("seed %d kp3: 2 horizontal asymptotes rejected against %q", seed, p3.Answer)
			}
			if res := router.Grade(grader.GradingNumeric, p3.Answer, "1"); res.Correct {
				t.Fatalf("seed %d kp3: wrong value 1 accepted against %q", seed, p3.Answer)
			}
			if !strings.Contains(strings.ToLower(p3.Explanation), "two") && !strings.Contains(p3.Explanation, "2") {
				t.Fatalf("seed %d kp3: explanation %q missing two", seed, p3.Explanation)
			}
		}
	})
}

func TestTier1AWave25LogPropertiesGradesNegativeDenominatorCoeff(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	reNew := regexp.MustCompile(`x\^(\d+)\s*/\s*y\^(\d+)`)
	reOld := regexp.MustCompile(`exponent (\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.exp.log_properties", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		var k int
		if m := reNew.FindStringSubmatch(p.Question); m != nil {
			k = wave25MustAtoi(t, m[2])
		} else if m := reOld.FindStringSubmatch(p.Question); m != nil {
			k = wave25MustAtoi(t, m[1])
		} else {
			t.Fatalf("seed %d: could not parse log_properties prompt %q", seed, p.Question)
		}
		want := strconv.Itoa(-k)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: signed denominator coefficient %s rejected against answer %q (prompt=%q expl=%q)", seed, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(k)); res.Correct {
			t.Fatalf("seed %d: positive %d wrongly accepted against %q", seed, k, p.Answer)
		}
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("seed %d: explanation %q missing signed coefficient %s", seed, p.Explanation, want)
		}
	}
}

func TestTier1AWave25ParallelLinesHaveEqualSlopes(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	reNew := regexp.MustCompile(`y\s*=\s*(\d+)x\s+and\s+y\s*=\s*(\d+)x\s*\+\s*(\d+)`)
	reOld := regexp.MustCompile(`slopes (\d+) and (\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.analytic.parallel", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		var m1, m2 int
		if m := reNew.FindStringSubmatch(p.Question); m != nil {
			m1 = wave25MustAtoi(t, m[1])
			m2 = wave25MustAtoi(t, m[2])
		} else if m := reOld.FindStringSubmatch(p.Question); m != nil {
			m1 = wave25MustAtoi(t, m[1])
			m2 = wave25MustAtoi(t, m[2])
		} else {
			t.Fatalf("seed %d: could not parse parallel prompt %q", seed, p.Question)
		}
		if m1 != m2 {
			t.Fatalf("seed %d: lines called parallel have unequal slopes %d and %d: prompt=%q answer=%q", seed, m1, m2, p.Question, p.Answer)
		}
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "0"); !res.Correct {
			t.Fatalf("seed %d: slope difference 0 rejected against %q", seed, p.Answer)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "1"); res.Correct {
			t.Fatalf("seed %d: wrong slope difference 1 accepted against %q", seed, p.Answer)
		}
		if !strings.Contains(p.Explanation, "0") && !strings.Contains(strings.ToLower(p.Explanation), "equal") {
			t.Fatalf("seed %d: explanation %q missing equal slope reasoning", seed, p.Explanation)
		}
	}
}

func TestTier1AWave25EvenOddProductIsAlwaysOdd(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`x\^(\d+).*x\^(\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.func.even_odd", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse even_odd prompt %q", seed, p.Question)
		}
		n := wave25MustAtoi(t, m[1])
		k := wave25MustAtoi(t, m[2])
		if n%2 != 0 || k%2 != 1 {
			t.Fatalf("seed %d: expected even n and odd m, got x^%d and x^%d in %q (answer=%q)", seed, n, k, p.Question, p.Answer)
		}
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "0"); !res.Correct {
			t.Fatalf("seed %d: even*odd must grade 0 (odd), rejected against %q", seed, p.Answer)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "1"); res.Correct {
			t.Fatalf("seed %d: even (1) wrongly accepted for even*odd product", seed)
		}
		if !strings.Contains(strings.ToLower(p.Explanation), "odd") {
			t.Fatalf("seed %d: explanation %q missing odd parity explanation", seed, p.Explanation)
		}
	}
}

func TestTier1AWave25LawSinesValidTriangleAndExactDiameter(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`side of length (\d+) is opposite angle A in a triangle with circumradius (\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.trig.law_sines", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse law_sines prompt %q", seed, p.Question)
		}
		a := wave25MustAtoi(t, m[1])
		r := wave25MustAtoi(t, m[2])
		if a < 1 || a > 2*r {
			t.Fatalf("seed %d: impossible triangle a=%d > 2r=%d: prompt=%q answer=%q", seed, a, 2*r, p.Question, p.Answer)
		}
		want := strconv.Itoa(2 * r)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: diameter 2r=%s rejected against answer %q (prompt=%q expl=%q)", seed, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(2*r+1)); res.Correct {
			t.Fatalf("seed %d: wrong value accepted against %q", seed, p.Answer)
		}
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("seed %d: explanation %q missing 2R=%s", seed, p.Explanation, want)
		}
	}
}

func TestTier1AWave25HarmonicReducedPeriodCoefficient(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`2 pi (?:over|/) (\d+)`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.trig.harmonic", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		if strings.Contains(p.Question, "What is the numerator of the period?") {
			t.Fatalf("seed %d: broken numerator prompt omitting pi: %q answer=%q", seed, p.Question, p.Answer)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse harmonic prompt %q", seed, p.Question)
		}
		w := wave25MustAtoi(t, m[1])
		wantNum := 2 / wave25GCD(2, w)
		want := strconv.Itoa(wantNum)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: w=%d reduced pi-coefficient %s rejected against %q (prompt=%q expl=%q)", seed, w, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantNum+1)); res.Correct {
			t.Fatalf("seed %d: wrong value %d accepted against %q", seed, wantNum+1, p.Answer)
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("p = %d", wantNum)) {
			t.Fatalf("seed %d: explanation %q missing p = %d", seed, p.Explanation, wantNum)
		}
	}
}

func TestTier1AWave25RadiansReducedPiCoefficient(t *testing.T) {
	reg, router := wave25Tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`Convert (\d+) degrees to radians`)

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		p, err := reg.GenerateContext("precalc.trig.radians", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		if strings.Contains(p.Question, "What is the numerator over 180?") {
			t.Fatalf("seed %d: broken numerator-over-180 prompt omitting pi: %q answer=%q", seed, p.Question, p.Answer)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse radians prompt %q", seed, p.Question)
		}
		d := wave25MustAtoi(t, m[1])
		wantNum := d / wave25GCD(d, 180)
		want := strconv.Itoa(wantNum)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: d=%d reduced pi-coefficient %s rejected against %q (prompt=%q expl=%q)", seed, d, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantNum+1)); res.Correct {
			t.Fatalf("seed %d: wrong value %d accepted against %q", seed, wantNum+1, p.Answer)
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("p = %d", wantNum)) {
			t.Fatalf("seed %d: explanation %q missing p = %d", seed, p.Explanation, wantNum)
		}
	}
}
