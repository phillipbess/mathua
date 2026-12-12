package calculus_test

import (
	"fmt"
	"math/big"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/calculus"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newAudit006W2Env(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load(filepath.Join("..", "..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatalf("load shipped solutions: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	calculus.Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func isTerminatingDecimalRat(r *big.Rat) bool {
	d := new(big.Int).Set(r.Denom())
	zero := big.NewInt(0)
	two := big.NewInt(2)
	five := big.NewInt(5)
	rem := new(big.Int)
	for {
		rem.Mod(d, two)
		if rem.Cmp(zero) != 0 {
			break
		}
		d.Div(d, two)
	}
	for {
		rem.Mod(d, five)
		if rem.Cmp(zero) != 0 {
			break
		}
		d.Div(d, five)
	}
	return d.Cmp(big.NewInt(1)) == 0
}

func exactDecimalString(r *big.Rat) string {
	if r.IsInt() {
		return r.Num().String()
	}
	s := strings.TrimRight(r.FloatString(10), "0")
	return strings.TrimRight(s, ".")
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func TestAudit006W2IntegralIndefinitePowerRuleDenominator(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	qRe := regexp.MustCompile(`\\int\s+(\d+)\s*x\^\{(\d+)\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.integral.indefinite", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse integrand from %q", 1000+i, p.Question)
		}
		a, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse a: %v", err)
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("parse n: %v", err)
		}
		coeff := big.NewRat(int64(a), int64(n+1))
		var want string
		switch {
		case coeff.IsInt() && coeff.Num().Int64() == 1:
			want = fmt.Sprintf("x^%d+C", n+1)
		case coeff.IsInt():
			want = fmt.Sprintf("%sx^%d+C", coeff.Num().String(), n+1)
		default:
			want = fmt.Sprintf("(%s/%s)x^%d+C", coeff.Num().String(), coeff.Denom().String(), n+1)
		}

		res := router.Grade(grader.GradingExpression, p.Answer, want)
		if !res.Correct {
			t.Fatalf("seed %d: router rejected independent antiderivative %q for %q (expected %q): %s",
				1000+i, want, p.Question, p.Answer, res.Feedback)
		}
		if p.Answer != want {
			t.Fatalf("seed %d: answer %q is not canonical reduced form %q for %q",
				1000+i, p.Answer, want, p.Question)
		}
		badDenom := fmt.Sprintf("%d/(%d)", a, n)
		if strings.Contains(p.Explanation, badDenom) {
			t.Fatalf("seed %d: explanation uses false denominator %q instead of n+1: %q",
				1000+i, badDenom, p.Explanation)
		}
		goodDenomA := fmt.Sprintf("%d/(%d+1)", a, n)
		goodDenomB := fmt.Sprintf("%d/%d", a, n+1)
		if !strings.Contains(p.Explanation, goodDenomA) && !strings.Contains(p.Explanation, goodDenomB) {
			t.Fatalf("seed %d: explanation missing power-rule denominator n+1=%d: %q",
				1000+i, n+1, p.Explanation)
		}
	}
}

func TestAudit006W2DerivNewtonExactTerminatingSteps(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	qRe := regexp.MustCompile(`x\^\{2\}-(\d+).*x_\{0\}=(\d+)`)
	diffs := []float64{0.0, 0.1, 0.5, 0.9, 1.0}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.newton", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse c and x0 from %q", 1000+i, p.Question)
		}
		c, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse c: %v", err)
		}
		x0, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("parse x0: %v", err)
		}
		if x0*x0 == c {
			t.Fatalf("seed %d: x0=%d is already root of x^2-%d=0", 1000+i, x0, c)
		}
		exact := big.NewRat(int64(x0*x0+c), int64(2*x0))
		if !isTerminatingDecimalRat(exact) {
			t.Fatalf("seed %d: non-terminating Newton step %s for x0=%d, c=%d (%q; answer=%q; expl=%q)",
				1000+i, exact.RatString(), x0, c, p.Question, p.Answer, p.Explanation)
		}
		ansRat, ok := new(big.Rat).SetString(p.Answer)
		if !ok || ansRat.Cmp(exact) != 0 {
			t.Fatalf("seed %d: answer %q != exact %s for %q", 1000+i, p.Answer, exact.RatString(), p.Question)
		}
		decStr := exactDecimalString(exact)
		if res := router.Grade(grader.GradingNumeric, p.Answer, decStr); !res.Correct {
			t.Fatalf("seed %d: router rejected exact decimal %q for %q: %s", 1000+i, decStr, p.Answer, res.Feedback)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, exact.RatString()); !res.Correct {
			t.Fatalf("seed %d: router rejected exact fraction %q for %q: %s", 1000+i, exact.RatString(), p.Answer, res.Feedback)
		}
		if strings.Contains(p.Explanation, "--") {
			t.Fatalf("seed %d: explanation has unparenthesized double minus: %q", 1000+i, p.Explanation)
		}
		if !strings.Contains(p.Explanation, "="+decStr) {
			t.Fatalf("seed %d: explanation missing exact equality =%s: %q", 1000+i, decStr, p.Explanation)
		}
	}
}

func TestAudit006W2DerivImplicitPointStrictlyOnCircle(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	qRe := regexp.MustCompile(`\((-?\d+),(-?\d+)\).*x\^\{2\}\+y\^\{2\}=(\d+)`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.implicit", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse point and radius squared from %q", 1000+i, p.Question)
		}
		x, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse x: %v", err)
		}
		y, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("parse y: %v", err)
		}
		r2, err := strconv.Atoi(m[3])
		if err != nil {
			t.Fatalf("parse r2: %v", err)
		}
		if y == 0 {
			t.Fatalf("seed %d: vertical tangent y=0 in %q", 1000+i, p.Question)
		}
		if x*x+y*y != r2 {
			t.Fatalf("seed %d: point (%d,%d) is NOT on x^2+y^2=%d (%d != %d): %q",
				1000+i, x, y, r2, x*x+y*y, r2, p.Question)
		}
		slope := big.NewRat(int64(-x), int64(y))
		want := slope.RatString()
		if res := router.Grade(grader.GradingExpression, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected exact slope %q for %q (expected %q): %s",
				1000+i, want, p.Question, p.Answer, res.Feedback)
		}
		if strings.Contains(p.Explanation, "--") {
			t.Fatalf("seed %d: explanation has unparenthesized double minus: %q", 1000+i, p.Explanation)
		}
	}
}

func TestAudit006W2DerivInverseFuncDomainRestriction(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	qRe := regexp.MustCompile(`f\(x\)=x\^\{(\d+)\}.*g'\((\d+)\)`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 160
	evenHits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.inverse_func", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse n: %v", err)
		}
		yVal, err := strconv.ParseInt(m[2], 10, 64)
		if err != nil {
			t.Fatalf("parse y: %v", err)
		}
		if n%2 == 0 {
			evenHits++
			hasRestriction := strings.Contains(p.Question, `\ge 0`) ||
				strings.Contains(p.Question, `\geq 0`) ||
				strings.Contains(p.Question, `>= 0`) ||
				strings.Contains(p.Question, `≥ 0`)
			if !hasRestriction {
				t.Fatalf("seed %d: even-power f(x)=x^%d lacks x >= 0 domain restriction: %q",
					1000+i, n, p.Question)
			}
		}
		// Independently find positive integer a such that a^n == yVal.
		var a int64
		for cand := int64(1); cand <= 100; cand++ {
			pow := int64(1)
			for k := 0; k < n; k++ {
				pow *= cand
			}
			if pow == yVal {
				a = cand
				break
			}
			if pow > yVal {
				break
			}
		}
		if a == 0 {
			t.Fatalf("seed %d: y=%d has no positive integer %d-th root in %q", 1000+i, yVal, n, p.Question)
		}
		deriv := int64(n)
		for k := 0; k < n-1; k++ {
			deriv *= a
		}
		want := fmt.Sprintf("1/%d", deriv)
		if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s",
				1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if evenHits == 0 {
		t.Fatal("expected at least one even-exponent draw for calc.deriv.inverse_func")
	}
}

func TestAudit006W2DerivImplicitSecondCircleAndPrompt(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	mcTopRe := regexp.MustCompile(`x\^\{?2\}?\+y\^\{?2\}?=(\d+).*y'\s+at\s+\(0,(\d+)\)`)
	secondRe := regexp.MustCompile(`x\^\{2\}\+y\^\{2\}=(\d+).*d\^\{2\}y/dx\^\{2\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 200
	mcTopHits := 0
	secondHits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.implicit_second", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if m := mcTopRe.FindStringSubmatch(p.Question); m != nil {
			mcTopHits++
			r2, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("parse r2: %v", err)
			}
			r, err := strconv.Atoi(m[2])
			if err != nil {
				t.Fatalf("parse r: %v", err)
			}
			if r*r != r2 {
				t.Fatalf("seed %d: point (0,%d) is NOT on x^2+y^2=%d: %q", 1000+i, r, r2, p.Question)
			}
			if res := router.Grade(grader.GradingMultipleChoice, p.Answer, "0"); !res.Correct {
				t.Fatalf("seed %d: router rejected 0 for %q: %s", 1000+i, p.Question, res.Feedback)
			}
		}
		if m := secondRe.FindStringSubmatch(p.Question); m != nil {
			secondHits++
			r2, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("parse r2: %v", err)
			}
			if strings.Contains(p.Question, "x,y") || strings.Contains(p.Question, "x, y") {
				t.Fatalf("seed %d: prompt asks for d^2y/dx^2 in terms of x,y while grading -r^2/y^3: %q",
					1000+i, p.Question)
			}
			if !strings.Contains(p.Question, "in terms of $y$ alone") && !strings.Contains(p.Question, "in terms of y alone") {
				t.Fatalf("seed %d: prompt does not clearly ask for d^2y/dx^2 in terms of y alone: %q",
					1000+i, p.Question)
			}
			want := fmt.Sprintf("-%d/y^3", r2)
			if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
				t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s",
					1000+i, want, p.Question, p.Answer, res.Feedback)
			}
		}
	}
	if mcTopHits == 0 {
		t.Fatal("expected at least one MC top-of-circle draw for calc.deriv.implicit_second")
	}
	if secondHits == 0 {
		t.Fatal("expected at least one symbolic second-derivative draw for calc.deriv.implicit_second")
	}
}

func TestAudit006W2LimitEpsilonDeltaGradableAndUnique(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	case0Re := regexp.MustCompile(`\\lim_\{x\\to\s*(\d+)\}(\d+)x\s*=\s*(\d+)`)
	affineRe := regexp.MustCompile(`\\lim_\{x\\to\s*(\d+)\}\((\d+)x\+(\d+)\)\s*=\s*(\d+)`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 150
	case0Hits, boolHits, affineHits := 0, 0, 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.epsilon_delta", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if strings.Contains(p.Answer, "how close") || strings.Contains(p.Answer, " ") {
			t.Fatalf("seed %d: un-enterable free-form prose answer %q for %q", 1000+i, p.Answer, p.Question)
		}
		if m := case0Re.FindStringSubmatch(p.Question); m != nil {
			case0Hits++
			a := mustAtoi(t, m[1])
			k := mustAtoi(t, m[2])
			limitVal := mustAtoi(t, m[3])
			if k*a != limitVal {
				t.Fatalf("seed %d: limit mismatch %d*%d != %d in %q", 1000+i, k, a, limitVal, p.Question)
			}
			if !strings.Contains(strings.ToLower(p.Question), "smallest") {
				t.Fatalf("seed %d: case 0 prompt does not ask for smallest valid N: %q", 1000+i, p.Question)
			}
			want := strconv.Itoa(k)
			if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
				t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s",
					1000+i, want, p.Question, p.Answer, res.Feedback)
			}
		} else if m := affineRe.FindStringSubmatch(p.Question); m != nil {
			affineHits++
			a := mustAtoi(t, m[1])
			k := mustAtoi(t, m[2])
			b := mustAtoi(t, m[3])
			limitVal := mustAtoi(t, m[4])
			if k*a+b != limitVal {
				t.Fatalf("seed %d: affine limit mismatch %d*%d+%d != %d in %q", 1000+i, k, a, b, limitVal, p.Question)
			}
			if !strings.Contains(strings.ToLower(p.Question), "largest") {
				t.Fatalf("seed %d: affine prompt does not ask for largest valid delta: %q", 1000+i, p.Question)
			}
			want := fmt.Sprintf("1/%d", k)
			if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
				t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s",
					1000+i, want, p.Question, p.Answer, res.Feedback)
			}
		} else if p.Answer == "yes" || p.Answer == "no" {
			boolHits++
			opts := generator.ChoiceOptions(p.Question)
			if len(opts) != 2 {
				t.Fatalf("seed %d: boolean question missing 2 options: %v", 1000+i, opts)
			}
			if res := router.Grade(grader.GradingSymbolic, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("seed %d: router rejected boolean answer %q: %s", 1000+i, p.Answer, res.Feedback)
			}
		} else {
			t.Fatalf("seed %d: unrecognized epsilon-delta branch: q=%q a=%q", 1000+i, p.Question, p.Answer)
		}
	}
	if case0Hits == 0 || boolHits == 0 || affineHits == 0 {
		t.Fatalf("expected all 3 epsilon-delta branches to be hit, got case0=%d bool=%d affine=%d",
			case0Hits, boolHits, affineHits)
	}
}

func TestAudit006W2LimitBigONoFreeTextProse(t *testing.T) {
	reg, router := newAudit006W2Env(t)
	degRe := regexp.MustCompile(`f\(x\)\s*=\s*(\d+)x\^\{(\d+)\}\s*\+\s*(\d+)x`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 300
	degHits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.big_o", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if strings.Contains(p.Answer, "describing") || strings.Contains(p.Answer, " ") {
			t.Fatalf("seed %d: un-enterable free-form prose answer %q for %q", 1000+i, p.Answer, p.Question)
		}
		if m := degRe.FindStringSubmatch(p.Question); m != nil {
			degHits++
			n, err := strconv.Atoi(m[2])
			if err != nil {
				t.Fatalf("parse degree n: %v", err)
			}
			want := strconv.Itoa(n)
			if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
				t.Fatalf("seed %d: router rejected smallest big-O exponent %q for %q (expected %q): %s",
					1000+i, want, p.Question, p.Answer, res.Feedback)
			}
		} else {
			if p.Answer != "yes" && p.Answer != "no" {
				t.Fatalf("seed %d: unexpected non-boolean answer %q for %q", 1000+i, p.Answer, p.Question)
			}
			opts := generator.ChoiceOptions(p.Question)
			if len(opts) != 2 {
				t.Fatalf("seed %d: boolean question missing 2 options: %v", 1000+i, opts)
			}
			if res := router.Grade(grader.GradingSymbolic, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("seed %d: router rejected boolean answer %q: %s", 1000+i, p.Answer, res.Feedback)
			}
		}
	}
	if degHits == 0 {
		t.Fatal("expected at least one symbolic degree draw from bigOGen row 5 in 300 draws")
	}
}
