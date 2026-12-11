package trigonometry_test

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/trigonometry"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newTrig009fHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	reg := generator.NewRegistry()
	trigonometry.Register(reg)
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func mustParseRat(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("invalid rational %q", s)
	}
	return r
}

func ratToFloat(r *big.Rat) float64 {
	v, _ := r.Float64()
	return v
}

func assertUnitHyperbola(t *testing.T, s, c *big.Rat, q string) {
	t.Helper()
	diff := new(big.Rat).Sub(new(big.Rat).Mul(c, c), new(big.Rat).Mul(s, s))
	if diff.Cmp(big.NewRat(1, 1)) != 0 {
		t.Fatalf("hyperbolic identity violated in %q: cosh^2 - sinh^2 = %s, want 1", q, diff.RatString())
	}
	x := math.Asinh(ratToFloat(s))
	if math.Abs(math.Cosh(x)-ratToFloat(c)) > 1e-12 {
		t.Fatalf("cosh(asinh(%s)) = %.12f != %s in %q", s.RatString(), math.Cosh(x), c.RatString(), q)
	}
}

func TestHyperbolicAdditionIndependentOracle(t *testing.T) {
	reg, router := newTrig009fHarness(t)
	oneRe := regexp.MustCompile(`sinh x = (-?\d+(?:/\d+)?) and cosh x = (-?\d+(?:/\d+)?)`)
	twoRe := regexp.MustCompile(`sinh x = (-?\d+(?:/\d+)?), cosh x = (-?\d+(?:/\d+)?), sinh y = (-?\d+(?:/\d+)?) and cosh y = (-?\d+(?:/\d+)?)`)

	t.Run("KP1", func(t *testing.T) {
		for draw := 0; draw < 120; draw++ {
			p, err := reg.GenerateContext("trig.hyperbolic.addition", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 1})
			if err != nil {
				t.Fatalf("generate kp1: %v", err)
			}
			m := oneRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected kp1 question: %q", p.Question)
			}
			s, c := mustParseRat(t, m[1]), mustParseRat(t, m[2])
			assertUnitHyperbola(t, s, c, p.Question)
			wantRat := new(big.Rat).Mul(big.NewRat(2, 1), new(big.Rat).Mul(s, c))
			x := math.Asinh(ratToFloat(s))
			if math.Abs(math.Sinh(2*x)-ratToFloat(wantRat)) > 1e-11 {
				t.Fatalf("sinh(2x) mismatch for %q", p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantRat.RatString()); !res.Correct {
				t.Fatalf("kp1 %q: expected %q rejected exact %s", p.Question, p.Answer, wantRat.RatString())
			}
			if strings.Contains(p.Explanation, "no term changes sign") {
				t.Fatalf("kp1 explanation retains false circular sign claim: %q", p.Explanation)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("The answer is %s.", p.Answer)) {
				t.Fatalf("kp1 rendered explanation %q missing closing answer %q", p.Explanation, p.Answer)
			}
		}
	})

	t.Run("KP2", func(t *testing.T) {
		for draw := 0; draw < 120; draw++ {
			p, err := reg.GenerateContext("trig.hyperbolic.addition", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 2})
			if err != nil {
				t.Fatalf("generate kp2: %v", err)
			}
			m := oneRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected kp2 question: %q", p.Question)
			}
			s, c := mustParseRat(t, m[1]), mustParseRat(t, m[2])
			assertUnitHyperbola(t, s, c, p.Question)
			f1 := new(big.Rat).Add(new(big.Rat).Mul(c, c), new(big.Rat).Mul(s, s))
			f2 := new(big.Rat).Sub(new(big.Rat).Mul(big.NewRat(2, 1), new(big.Rat).Mul(c, c)), big.NewRat(1, 1))
			f3 := new(big.Rat).Add(big.NewRat(1, 1), new(big.Rat).Mul(big.NewRat(2, 1), new(big.Rat).Mul(s, s)))
			if f1.Cmp(f2) != 0 || f1.Cmp(f3) != 0 {
				t.Fatalf("cosh(2x) identities disagree: %s vs %s vs %s", f1.RatString(), f2.RatString(), f3.RatString())
			}
			x := math.Asinh(ratToFloat(s))
			if math.Abs(math.Cosh(2*x)-ratToFloat(f1)) > 1e-11 {
				t.Fatalf("cosh(2x) float mismatch for %q", p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, f2.RatString()); !res.Correct {
				t.Fatalf("kp2 %q: expected %q rejected 2cosh^2-1 = %s", p.Question, p.Answer, f2.RatString())
			}
		}
	})

	t.Run("KP3", func(t *testing.T) {
		for draw := 0; draw < 120; draw++ {
			p, err := reg.GenerateContext("trig.hyperbolic.addition", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 3})
			if err != nil {
				t.Fatalf("generate kp3: %v", err)
			}
			m := twoRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected kp3 question: %q", p.Question)
			}
			s1, c1 := mustParseRat(t, m[1]), mustParseRat(t, m[2])
			s2, c2 := mustParseRat(t, m[3]), mustParseRat(t, m[4])
			assertUnitHyperbola(t, s1, c1, p.Question)
			assertUnitHyperbola(t, s2, c2, p.Question)
			wantRat := new(big.Rat).Add(new(big.Rat).Mul(s1, c2), new(big.Rat).Mul(c1, s2))
			x, y := math.Asinh(ratToFloat(s1)), math.Asinh(ratToFloat(s2))
			if math.Abs(math.Sinh(x+y)-ratToFloat(wantRat)) > 1e-10 {
				t.Fatalf("sinh(x+y) float mismatch for %q", p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantRat.RatString()); !res.Correct {
				t.Fatalf("kp3 %q: expected %q rejected exact %s", p.Question, p.Answer, wantRat.RatString())
			}
		}
	})
}

func TestGudermannianReducedRatioIndependentOracle(t *testing.T) {
	reg, router := newTrig009fHarness(t)
	re := regexp.MustCompile(`x=\\ln (\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for draw := 0; draw < 120; draw++ {
			p, err := reg.GenerateContext("trig.adv.gudermannian", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("generate kp%d: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
			}
			k, _ := strconv.Atoi(m[1])
			x := math.Log(float64(k))
			gd := 2*math.Atan(math.Exp(x)) - math.Pi/2
			tanGd := math.Tan(gd)
			exact := big.NewRat(int64(k*k-1), int64(2*k))
			if math.Abs(ratToFloat(exact)-tanGd) > 1e-11 {
				t.Fatalf("tan(gd(ln %d)) = %.12f != %s", k, tanGd, exact.RatString())
			}
			var want string
			switch kp {
			case 1:
				want = exact.Num().String()
			case 2:
				want = exact.Denom().String()
			default:
				if tanGd > 1 {
					want = "1"
				} else {
					want = "0"
				}
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("gudermannian kp%d %q: expected %q rejected exact %s", kp, p.Question, p.Answer, want)
			}
			if kp == 1 && k%2 == 1 {
				unreduced := strconv.Itoa(k*k - 1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, unreduced); res.Correct {
					t.Fatalf("gudermannian kp1 %q: accepted unreduced numerator %s instead of %s", p.Question, unreduced, want)
				}
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("The answer is %s.", p.Answer)) {
				t.Fatalf("gudermannian kp%d rendered explanation %q missing answer %q", kp, p.Explanation, p.Answer)
			}
		}
	}
}

func TestSphericalLawCosinesIndependentOracle(t *testing.T) {
	reg, router := newTrig009fHarness(t)
	re := regexp.MustCompile(`cos a=(-?\d+/\d+), sin a=(-?\d+/\d+), cos b=(-?\d+/\d+), sin b=(-?\d+/\d+) and cos C=(-?\d+/\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for draw := 0; draw < 150; draw++ {
			p, err := reg.GenerateContext("trig.spherical.law_cosines", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("generate kp%d: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
			}
			cosA, sinA := mustParseRat(t, m[1]), mustParseRat(t, m[2])
			cosB, sinB := mustParseRat(t, m[3]), mustParseRat(t, m[4])
			cosC := mustParseRat(t, m[5])

			one := big.NewRat(1, 1)
			if new(big.Rat).Add(new(big.Rat).Mul(cosA, cosA), new(big.Rat).Mul(sinA, sinA)).Cmp(one) != 0 || sinA.Sign() <= 0 {
				t.Fatalf("invalid side a in %q", p.Question)
			}
			if new(big.Rat).Add(new(big.Rat).Mul(cosB, cosB), new(big.Rat).Mul(sinB, sinB)).Cmp(one) != 0 || sinB.Sign() <= 0 {
				t.Fatalf("invalid side b in %q", p.Question)
			}
			if cosC.Cmp(big.NewRat(-1, 1)) <= 0 || cosC.Cmp(one) >= 0 {
				t.Fatalf("degenerate spherical angle cos C = %s in %q", cosC.RatString(), p.Question)
			}

			cosCRat := new(big.Rat).Add(
				new(big.Rat).Mul(cosA, cosB),
				new(big.Rat).Mul(new(big.Rat).Mul(sinA, sinB), cosC),
			)
			aAng, bAng, cAng := math.Acos(ratToFloat(cosA)), math.Acos(ratToFloat(cosB)), math.Acos(ratToFloat(cosC))
			cosCFloat := math.Cos(aAng)*math.Cos(bAng) + math.Sin(aAng)*math.Sin(bAng)*math.Cos(cAng)
			if math.Abs(ratToFloat(cosCRat)-cosCFloat) > 1e-12 {
				t.Fatalf("spherical cosine float mismatch in %q", p.Question)
			}

			var want string
			switch kp {
			case 1:
				want = cosCRat.Num().String()
			case 2:
				want = cosCRat.Denom().String()
			default:
				if cosCFloat < 0 {
					want = "1"
				} else {
					want = "0"
				}
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("spherical cosines kp%d %q: expected %q rejected reduced %s (cos c = %s)", kp, p.Question, p.Answer, want, cosCRat.RatString())
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("The answer is %s.", p.Answer)) {
				t.Fatalf("spherical cosines kp%d rendered explanation %q missing answer %q", kp, p.Explanation, p.Answer)
			}
		}
	}
}

func TestArctanSumDefinedTangentIndependentOracle(t *testing.T) {
	reg, router := newTrig009fHarness(t)
	re := regexp.MustCompile(`\\arctan (\d+)\+\\arctan (\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for draw := 0; draw < 200; draw++ {
			p, err := reg.GenerateContext("trig.adv.arctan_sum", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
			if err != nil {
				t.Fatalf("generate kp%d: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
			}
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			sum := math.Atan(float64(a)) + math.Atan(float64(b))
			if 1-a*b == 0 || math.Abs(sum-math.Pi/2) < 1e-9 {
				t.Fatalf("arctan_sum kp%d hit undefined tan(pi/2) with a=%d, b=%d in %q", kp, a, b, p.Question)
			}
			tanFormula := float64(a+b) / float64(1-a*b)
			if math.Abs(math.Tan(sum)-tanFormula) > 1e-9 {
				t.Fatalf("tan(arctan %d + arctan %d) = %.12f != %.12f", a, b, math.Tan(sum), tanFormula)
			}
			var want string
			switch kp {
			case 1:
				want = strconv.Itoa(a + b)
			case 2:
				want = strconv.Itoa(1 - a*b)
			default:
				if sum > -math.Pi/2 && sum < math.Pi/2 {
					want = "0"
				} else {
					want = "1"
				}
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("arctan_sum kp%d %q: expected %q rejected %s", kp, p.Question, p.Answer, want)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("The requested integer is %s.", p.Answer)) {
				t.Fatalf("arctan_sum kp%d rendered explanation %q missing answer %q", kp, p.Explanation, p.Answer)
			}
		}
	}
}
