package precalculus_test

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/precalculus"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func tier1ARegistryAndRouter(t *testing.T) (*generator.Registry, *grader.Router) {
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

func tier1AMustAtoi(t *testing.T, raw string) int {
	t.Helper()
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("parse integer %q: %v", raw, err)
	}
	return v
}

func tier1AGCD(a, b int) int {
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

func tier1AExactDecimalPlaces(s string) int {
	i := strings.IndexByte(s, '.')
	if i < 0 {
		return 0
	}
	return len(s) - i - 1
}

func parseLinearTerm(expr string) (int, int, error) {
	s := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	re := regexp.MustCompile(`^([+-]?\d*)x([+-]+\d+)?$`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, fmt.Errorf("unrecognized linear expression %q", expr)
	}
	a := 1
	switch m[1] {
	case "", "+":
		a = 1
	case "-":
		a = -1
	default:
		v, err := strconv.Atoi(m[1])
		if err != nil {
			return 0, 0, err
		}
		a = v
	}
	b := 0
	if m[2] != "" {
		raw := strings.ReplaceAll(m[2], "+-", "-")
		raw = strings.ReplaceAll(raw, "--", "+")
		v, err := strconv.Atoi(raw)
		if err != nil {
			return 0, 0, err
		}
		b = v
	}
	return a, b, nil
}

func parseParabolaConst(expr string) (int, error) {
	s := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	re := regexp.MustCompile(`^y=x\^\{2\}([+-]\d+)?$`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("unrecognized parabola %q", expr)
	}
	if m[1] == "" {
		return 0, nil
	}
	return strconv.Atoi(m[1])
}

func TestTier1AConicEllipseMatchesFocalDistance(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	reEq := regexp.MustCompile(`\\frac\{x\^2\}\{(\d+)\}\s*\+\s*\\frac\{y\^2\}\{(\d+)\}\s*=\s*1`)
	reAB := regexp.MustCompile(`a=(\d+).*b=(\d+)`)
	reExpl := regexp.MustCompile(`(\d+)-(\d+)\s*=\s*(\d+)`)
	reSqrt := regexp.MustCompile(`\\sqrt\{(\d+)-(\d+)\}=\\sqrt\{(\d+)\}=(\d+)`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		diff := diffs[i%len(diffs)]
		p, err := reg.GenerateContext("precalc.conic.ellipse", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		var a2, b2 int
		if m := reEq.FindStringSubmatch(p.Question); m != nil {
			d1 := tier1AMustAtoi(t, m[1])
			d2 := tier1AMustAtoi(t, m[2])
			a2, b2 = d1, d2
			if a2 < b2 {
				a2, b2 = b2, a2
			}
		} else if m := reAB.FindStringSubmatch(p.Question); m != nil {
			a := tier1AMustAtoi(t, m[1])
			b := tier1AMustAtoi(t, m[2])
			if a <= b {
				t.Fatalf("seed %d: expected a > b, got a=%d b=%d in %q", seed, a, b, p.Question)
			}
			a2, b2 = a*a, b*b
		} else {
			t.Fatalf("seed %d: could not parse ellipse prompt %q", seed, p.Question)
		}

		c2 := a2 - b2
		c := int(math.Round(math.Sqrt(float64(c2))))
		if c2 <= 0 || c*c != c2 || c*c >= a2 {
			t.Fatalf("seed %d: a^2=%d b^2=%d does not yield exact focal distance c (c^2=%d); prompt=%q answer=%q expl=%q",
				seed, a2, b2, c2, p.Question, p.Answer, p.Explanation)
		}
		want := strconv.Itoa(c)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: expected c=%s rejected against answer %q (prompt=%q expl=%q)", seed, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(c+1)); res.Correct {
			t.Fatalf("seed %d: wrong value %d accepted against answer %q", seed, c+1, p.Answer)
		}
		if m := reSqrt.FindStringSubmatch(p.Explanation); m != nil {
			eA2 := tier1AMustAtoi(t, m[1])
			eB2 := tier1AMustAtoi(t, m[2])
			eC2 := tier1AMustAtoi(t, m[3])
			eC := tier1AMustAtoi(t, m[4])
			if eA2-eB2 != eC2 || eC*eC != eC2 || eC != c {
				t.Fatalf("seed %d: false arithmetic in explanation %q", seed, p.Explanation)
			}
		} else if m := reExpl.FindStringSubmatch(p.Explanation); m != nil {
			eA2 := tier1AMustAtoi(t, m[1])
			eB2 := tier1AMustAtoi(t, m[2])
			eC2 := tier1AMustAtoi(t, m[3])
			if eA2-eB2 != eC2 || eC2 != c2 {
				t.Fatalf("seed %d: false arithmetic in explanation %q", seed, p.Explanation)
			}
		} else {
			t.Fatalf("seed %d: explanation missing subtraction arithmetic: %q", seed, p.Explanation)
		}
	}
}

func TestTier1ANonlinearSystemsPointsLieOnBothCurves(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	reCases := regexp.MustCompile(`\\begin\{cases\}([^\\]+)\\\\([^\\]+)\\end\{cases\}`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		diff := diffs[i%len(diffs)]
		p, err := reg.GenerateContext("precalc.systems.nonlinear", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := reCases.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse system %q", seed, p.Question)
		}
		cVal, err := parseParabolaConst(m[1])
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		lineRHS := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(m[2]), " ", ""), "y=")
		slope, intercept, err := parseLinearTerm(lineRHS)
		if err != nil {
			t.Fatalf("seed %d: %v (prompt=%q)", seed, err, p.Question)
		}

		// Solve x^2 - slope*x + (cVal - intercept) = 0 independently.
		disc := slope*slope - 4*(cVal-intercept)
		if disc <= 0 {
			t.Fatalf("seed %d: system has no two real intersections (disc=%d): prompt=%q answer=%q expl=%q",
				seed, disc, p.Question, p.Answer, p.Explanation)
		}
		sq := int(math.Round(math.Sqrt(float64(disc))))
		if sq*sq != disc || (slope-sq)%2 != 0 {
			t.Fatalf("seed %d: non-integer intersection roots (disc=%d): prompt=%q answer=%q", seed, disc, p.Question, p.Answer)
		}
		x1 := (slope - sq) / 2
		x2 := (slope + sq) / 2
		y1 := x1*x1 + cVal
		y2 := x2*x2 + cVal
		if slope*x1+intercept != y1 || slope*x2+intercept != y2 {
			t.Fatalf("seed %d: roots do not satisfy both equations", seed)
		}

		want := fmt.Sprintf("(%d, %d)", x1, y1)
		wrong := fmt.Sprintf("(%d, %d)", x2, y2)
		if seed == 1009 {
			t.Logf("AFTER seed=1009 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingTuple, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: true intersection %s rejected against answer %q (prompt=%q expl=%q)", seed, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingTuple, p.Answer, wrong); res.Correct {
			t.Fatalf("seed %d: larger-x intersection %s accepted against answer %q", seed, wrong, p.Answer)
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("x=%d", x1)) || !strings.Contains(p.Explanation, fmt.Sprintf("y=%d", y1)) {
			t.Fatalf("seed %d: explanation %q disagrees with smaller intersection %s", seed, p.Explanation, want)
		}
	}
}

func TestTier1ARationalRootsCountsDistinctSignedCandidates(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`leading coefficient (\d+) and constant term (\d+)`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}

	for i := 0; i < 120; i++ {
		seed := int64(1000 + i)
		diff := diffs[i%len(diffs)]
		p, err := reg.GenerateContext("precalc.poly.rational_roots", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse rational roots prompt %q", seed, p.Question)
		}
		lead := tier1AMustAtoi(t, m[1])
		constant := tier1AMustAtoi(t, m[2])

		// Enumerate every distinct signed rational candidate +/- num/den independently.
		type frac struct{ num, den int }
		seen := make(map[frac]bool)
		for num := 1; num <= constant; num++ {
			if constant%num != 0 {
				continue
			}
			for den := 1; den <= lead; den++ {
				if lead%den != 0 {
					continue
				}
				g := tier1AGCD(num, den)
				seen[frac{num / g, den / g}] = true
				seen[frac{-num / g, den / g}] = true
			}
		}

		want := strconv.Itoa(len(seen))
		half := strconv.Itoa(len(seen) / 2)
		if seed == 1000 {
			t.Logf("AFTER seed=1000 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: lead=%d const=%d true count=%s rejected against answer %q (prompt=%q expl=%q)",
				seed, lead, constant, want, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, half); res.Correct {
			t.Fatalf("seed %d: unsigned count %s accepted against answer %q", seed, half, p.Answer)
		}
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("seed %d: explanation %q does not state true count %s", seed, p.Explanation, want)
		}
	}
}

func TestTier1ARationalAsymptoteExcludesRemovableHoles(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	re := regexp.MustCompile(`\\frac\{([^}]+)\}\{([^}]+)\}`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}

	for i := 0; i < 240; i++ {
		seed := int64(1000 + i)
		diff := diffs[i%len(diffs)]
		p, err := reg.GenerateContext("precalc.rational.asymptote", generator.GeneratorContext{
			Difficulty: diff,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate failed: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse fraction %q", seed, p.Question)
		}
		a, b, errN := parseLinearTerm(m[1])
		d, negE, errD := parseLinearTerm(m[2])
		if errN != nil || errD != nil {
			t.Fatalf("seed %d: parse num/den %q: %v %v", seed, p.Question, errN, errD)
		}
		e := -negE
		if d == 0 || e%d != 0 {
			t.Fatalf("seed %d: denominator %q does not have integer root", seed, m[2])
		}
		x0 := e / d
		if a*x0+b == 0 {
			t.Fatalf("seed %d: numerator vanishes at x=%d (removable hole, not asymptote): prompt=%q answer=%q expl=%q",
				seed, x0, p.Question, p.Answer, p.Explanation)
		}
		want := strconv.Itoa(x0)
		if seed == 1001 {
			t.Logf("AFTER seed=1001 prompt=%q answer=%q expl=%q", p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: true asymptote x=%s rejected against answer %q", seed, want, p.Answer)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(x0+1)); res.Correct {
			t.Fatalf("seed %d: wrong asymptote %d accepted against answer %q", seed, x0+1, p.Answer)
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("x = %d", x0)) {
			t.Fatalf("seed %d: explanation %q missing x = %d", seed, p.Explanation, x0)
		}
	}
}

func TestTier1AUnitVectorUsesExactTerminatingDecimals(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	re2D := regexp.MustCompile(`\((-?\d+),\s*(-?\d+)\)`)
	re3D := regexp.MustCompile(`\((-?\d+),\s*(-?\d+),\s*(-?\d+)\)`)

	for i := 0; i < 180; i++ {
		seed := int64(1000 + i)
		kp := 1 + i%3
		p, err := reg.GenerateContext("precalc.vector.unit", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d kp %d: generate failed: %v", seed, kp, err)
		}
		if places := tier1AExactDecimalPlaces(p.Answer); places > 3 {
			t.Fatalf("seed %d kp %d: answer %q has %d decimal places (unrounded repeating float): prompt=%q expl=%q",
				seed, kp, p.Answer, places, p.Question, p.Explanation)
		}
		var wantRat *big.Rat
		if m := re3D.FindStringSubmatch(p.Question); m != nil {
			x := tier1AMustAtoi(t, m[1])
			y := tier1AMustAtoi(t, m[2])
			z := tier1AMustAtoi(t, m[3])
			norm2 := x*x + y*y + z*z
			norm := int(math.Round(math.Sqrt(float64(norm2))))
			if norm*norm != norm2 {
				t.Fatalf("seed %d kp %d: non-integer 3D norm for %q", seed, kp, p.Question)
			}
			wantRat = big.NewRat(int64(x), int64(norm))
		} else if m := re2D.FindStringSubmatch(p.Question); m != nil {
			x := tier1AMustAtoi(t, m[1])
			y := tier1AMustAtoi(t, m[2])
			norm2 := x*x + y*y
			norm := int(math.Round(math.Sqrt(float64(norm2))))
			if norm*norm != norm2 {
				t.Fatalf("seed %d kp %d: non-integer 2D norm for %q", seed, kp, p.Question)
			}
			switch {
			case strings.Contains(p.Question, "length"):
				wantRat = big.NewRat(int64(norm), 1)
			case strings.Contains(p.Question, "x-component"):
				wantRat = big.NewRat(int64(x), int64(norm))
			case strings.Contains(p.Question, "y-component"):
				wantRat = big.NewRat(int64(y), int64(norm))
			default:
				t.Fatalf("seed %d kp %d: unrecognized unit vector prompt %q", seed, kp, p.Question)
			}
		} else {
			t.Fatalf("seed %d kp %d: could not parse vector from %q", seed, kp, p.Question)
		}

		gotRat, ok := new(big.Rat).SetString(p.Answer)
		if !ok || gotRat.Cmp(wantRat) != 0 {
			t.Fatalf("seed %d kp %d: answer %q != exact %s (prompt=%q expl=%q)", seed, kp, p.Answer, wantRat.RatString(), p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("seed %d kp %d: exact decimal %q rejected", seed, kp, p.Answer)
		}
		if seed == 1001 {
			t.Logf("AFTER seed=1001 kp=%d prompt=%q answer=%q expl=%q", kp, p.Question, p.Answer, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantRat.RatString()); !res.Correct {
			t.Fatalf("seed %d kp %d: exact fraction %s rejected against %q", seed, kp, wantRat.RatString(), p.Answer)
		}
		if seed == 1003 {
			t.Logf("AFTER seed=1003 kp=%d prompt=%q answer=%q expl=%q", kp, p.Question, p.Answer, p.Explanation)
		}
		wrongRat := new(big.Rat).Add(wantRat, big.NewRat(1, 10))
		wrongStr := wrongRat.FloatString(2)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
			t.Fatalf("seed %d kp %d: perturbed value %s accepted against %q", seed, kp, wrongStr, p.Answer)
		}
		if !strings.Contains(p.Explanation, p.Answer) {
			t.Fatalf("seed %d kp %d: explanation %q missing answer %q", seed, kp, p.Explanation, p.Answer)
		}
	}
}

func TestTier1AConicEccentricityUsesExactTerminatingDecimals(t *testing.T) {
	reg, router := tier1ARegistryAndRouter(t)
	reClassify := regexp.MustCompile(`eccentricity (\d+(?:\.\d+)?)`)
	reAxis := regexp.MustCompile(`(ellipse|hyperbola) has semi-(?:major|transverse) axis (\d+) and focal distance (\d+)`)

	for i := 0; i < 180; i++ {
		seed := int64(1000 + i)
		kp := 1 + i%3
		p, err := reg.GenerateContext("precalc.conic.eccentricity", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d kp %d: generate failed: %v", seed, kp, err)
		}
		if kp == 2 {
			m := reClassify.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed %d kp 2: parse classify prompt %q", seed, p.Question)
			}
			eVal, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				t.Fatalf("seed %d kp 2: parse e %q: %v", seed, m[1], err)
			}
			want := "1"
			if eVal == 1 {
				want = "2"
			} else if eVal > 1 {
				want = "3"
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("seed %d kp 2: classify e=%s want %s rejected against %q", seed, m[1], want, p.Answer)
			}
			continue
		}

		if places := tier1AExactDecimalPlaces(p.Answer); places > 3 {
			t.Fatalf("seed %d kp %d: answer %q has %d decimal places (unrounded repeating float): prompt=%q expl=%q",
				seed, kp, p.Answer, places, p.Question, p.Explanation)
		}
		m := reAxis.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d kp %d: parse eccentricity prompt %q", seed, kp, p.Question)
		}
		kind := m[1]
		a := tier1AMustAtoi(t, m[2])
		c := tier1AMustAtoi(t, m[3])
		if kind == "ellipse" && !(c > 0 && c < a) {
			t.Fatalf("seed %d kp %d: invalid ellipse c=%d a=%d", seed, kp, c, a)
		}
		if kind == "hyperbola" && !(c > a && a > 0) {
			t.Fatalf("seed %d kp %d: invalid hyperbola c=%d a=%d", seed, kp, c, a)
		}
		wantRat := big.NewRat(int64(c), int64(a))
		gotRat, ok := new(big.Rat).SetString(p.Answer)
		if !ok || gotRat.Cmp(wantRat) != 0 {
			t.Fatalf("seed %d kp %d: answer %q != exact %s (prompt=%q expl=%q)", seed, kp, p.Answer, wantRat.RatString(), p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantRat.RatString()); !res.Correct {
			t.Fatalf("seed %d kp %d: exact fraction %s rejected against %q", seed, kp, wantRat.RatString(), p.Answer)
		}
		if seed == 1003 {
			t.Logf("AFTER seed=1003 kp=%d prompt=%q answer=%q expl=%q", kp, p.Question, p.Answer, p.Explanation)
		}
		wrongRat := new(big.Rat).Add(wantRat, big.NewRat(1, 10))
		wrongStr := wrongRat.FloatString(2)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
			t.Fatalf("seed %d kp %d: perturbed value %s accepted against %q", seed, kp, wrongStr, p.Answer)
		}
		if !strings.Contains(p.Explanation, p.Answer) {
			t.Fatalf("seed %d kp %d: explanation %q missing answer %q", seed, kp, p.Explanation, p.Answer)
		}
	}
}
