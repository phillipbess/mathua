package calculus

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newCalc1Tier1ARegistry(t *testing.T) *generator.Registry {
	t.Helper()
	lib, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(lib)
	Register(reg)
	return reg
}

func checkSymbolicWhenSupported(t *testing.T, router *grader.Router, gt grader.GradingType, expected, learner string, wantCorrect bool) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	res := router.Grade(gt, expected, learner)
	if res.Correct != wantCorrect {
		t.Fatalf("Router.Grade(%s, %q, %q) = %v (want %v, feedback=%q)", gt, expected, learner, res.Correct, wantCorrect, res.Feedback)
	}
}

func parseSignedInt(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

// evalPolyExpr parses a simple sum of polynomial terms in x (such as "x+x^3" or "3x^4+4")
// and evaluates it at xVal without depending on generator formatting helpers.
func evalPolyExpr(expr string, xVal float64) (float64, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	if cleaned == "" {
		return 0, fmt.Errorf("empty polynomial expression")
	}
	parts := strings.Split(cleaned, "+")
	total := 0.0
	termRe := regexp.MustCompile(`^(\d*)(?:x(?:\^(\d+))?)?$`)
	for _, part := range parts {
		if part == "" {
			return 0, fmt.Errorf("empty term in %q", expr)
		}
		m := termRe.FindStringSubmatch(part)
		if m == nil {
			return 0, fmt.Errorf("unrecognized term %q in %q", part, expr)
		}
		coef := 1.0
		if m[1] != "" {
			v, err := strconv.Atoi(m[1])
			if err != nil {
				return 0, err
			}
			coef = float64(v)
		}
		exp := 0
		if strings.Contains(part, "x") {
			exp = 1
			if m[2] != "" {
				v, err := strconv.Atoi(m[2])
				if err != nil {
					return 0, err
				}
				exp = v
			}
		}
		total += coef * math.Pow(xVal, float64(exp))
	}
	return total, nil
}

func TestCalcDerivRelatedRatesAreaFormula(t *testing.T) {
	reg := newCalc1Tier1ARegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	qRe := regexp.MustCompile(`grows at (\d+) cm/s\. How fast is area growing when \$r=(\d+)\$\?`)
	eRe := regexp.MustCompile(`2π\((\d+)\)\((\d+)\)=(\d+)pi cm²/s\.`)
	diffs := []float64{0.0, 0.1, 0.3, 0.5, 0.7, 0.9, 1.0}

	checked := 0
	for i := 0; i < 120; i++ {
		diff := diffs[i%len(diffs)]
		kp := (i % 4)
		seed := int64(1000 + i)
		if i == 0 {
			diff = 0.1
			kp = 1
			seed = 1000
		}
		p, err := reg.GenerateContext("calc.deriv.related_rates", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d: %v", seed, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt format: %q", p.Question)
		}
		dr := parseSignedInt(t, m[1])
		r := parseSignedInt(t, m[2])

		// Independent oracle: A(r) = pi*r^2 => dA/dt = 2*pi*r*(dr/dt).
		wantCoeff := 2 * r * dr
		wantAns := fmt.Sprintf("%dpi", wantCoeff)
		if p.Answer != wantAns {
			t.Fatalf("seed=%d kp=%d diff=%.1f: q=%q got answer %q, want %q (explanation=%q)", seed, kp, diff, p.Question, p.Answer, wantAns, p.Explanation)
		}
		checkSymbolicWhenSupported(t, router, grader.GradingExpression, p.Answer, wantAns, true)
		checkSymbolicWhenSupported(t, router, grader.GradingExpression, p.Answer, fmt.Sprintf("%dpi", 3*wantCoeff), false)

		em := eRe.FindStringSubmatch(p.Explanation)
		if em == nil {
			t.Fatalf("seed=%d: explanation missing dA/dt equation: %q", seed, p.Explanation)
		}
		expR := parseSignedInt(t, em[1])
		expDr := parseSignedInt(t, em[2])
		expCoeff := parseSignedInt(t, em[3])
		if expR != r || expDr != dr || expCoeff != wantCoeff {
			t.Fatalf("seed=%d: explanation mismatch got 2pi(%d)(%d)=%dpi, want 2pi(%d)(%d)=%dpi in %q", seed, expR, expDr, expCoeff, r, dr, wantCoeff, p.Explanation)
		}
		checked++
	}
	if checked != 120 {
		t.Fatalf("checked %d cases, want 120", checked)
	}
}

func formatExpectedTerm(coef, exp int) string {
	if exp == 0 {
		return strconv.Itoa(coef)
	}
	prefix := ""
	if coef != 1 {
		prefix = strconv.Itoa(coef)
	}
	if exp == 1 {
		return prefix + "x"
	}
	return fmt.Sprintf("%sx^%d", prefix, exp)
}

func parseTeXPower(t *testing.T, term string) (int, int) {
	t.Helper()
	re := regexp.MustCompile(`^(?:(\d+)\s+)?t(?:\^\{(\d+)\})?$`)
	m := re.FindStringSubmatch(strings.TrimSpace(term))
	if m == nil {
		t.Fatalf("unexpected integrand term %q", term)
	}
	coef := 1
	if m[1] != "" {
		coef = parseSignedInt(t, m[1])
	}
	exp := 1
	if m[2] != "" {
		exp = parseSignedInt(t, m[2])
	}
	return coef, exp
}

func checkFTCPolyAnswer(t *testing.T, p generator.Problem, expectedFn func(float64) float64, wantCanonical string, router *grader.Router) {
	t.Helper()
	if p.Answer != wantCanonical {
		t.Fatalf("q=%q got answer %q, want %q (explanation=%q)", p.Question, p.Answer, wantCanonical, p.Explanation)
	}
	for _, xVal := range []float64{2, 3, 5} {
		gotVal, err := evalPolyExpr(p.Answer, xVal)
		if err != nil {
			t.Fatalf("q=%q failed to parse answer %q: %v", p.Question, p.Answer, err)
		}
		wantVal := expectedFn(xVal)
		if math.Abs(gotVal-wantVal) > 1e-9 {
			t.Fatalf("q=%q answer %q at x=%.0f gave %.6f, want %.6f", p.Question, p.Answer, xVal, gotVal, wantVal)
		}
	}
	checkSymbolicWhenSupported(t, router, grader.GradingExpression, p.Answer, wantCanonical, true)
}

func TestCalcIntegralFTCEvaluatesIntegrand(t *testing.T) {
	reg := newCalc1Tier1ARegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	case0Re := regexp.MustCompile(`\\int_\{(\d+)\}\^\{x\} \(([^+]+) \+ (\d+)\)\\, dt`)
	case1Re := regexp.MustCompile(`\\int_\{0\}\^\{x\^\{(\d+)\}\} (t(?:\^\{\d+\})?) \\, dt`)
	case2Re := regexp.MustCompile(`\\int_\{1\}\^\{x\} \\frac\{(\d+)\}\{t\} \\, dt`)
	defRe := regexp.MustCompile(`\\int_\{0\}\^\{x\} \((t(?:\^\{\d+\})?) \+ ([^)]+)\)\\, dt`)

	diffs := []float64{0.0, 0.1, 0.3, 0.5, 0.7, 0.9, 1.0}
	counts := [4]int{}

	for i := 0; i < 240; i++ {
		diff := diffs[i%len(diffs)]
		kp := i % 4
		seed := int64(1000 + i)
		if i == 0 {
			diff = 0.1
			kp = 1
			seed = 1000
		} else if i == 1 {
			diff = 0.7
			kp = 1
			seed = 1009
		}
		p, err := reg.GenerateContext("calc.integral.ftc", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d: %v", seed, err)
		}
		switch {
		case case0Re.MatchString(p.Question):
			counts[0]++
			m := case0Re.FindStringSubmatch(p.Question)
			c, pExp := parseTeXPower(t, m[2])
			b := parseSignedInt(t, m[3])
			want := fmt.Sprintf("%s+%d", formatExpectedTerm(c, pExp), b)
			checkFTCPolyAnswer(t, p, func(x float64) float64 {
				return float64(c)*math.Pow(x, float64(pExp)) + float64(b)
			}, want, router)
			if !strings.Contains(p.Explanation, "Evaluating the integrand at t=x") {
				t.Fatalf("seed=%d: case 0 explanation should state evaluating at t=x: %q", seed, p.Explanation)
			}
		case case1Re.MatchString(p.Question):
			counts[1]++
			m := case1Re.FindStringSubmatch(p.Question)
			qExp := parseSignedInt(t, m[1])
			c1, pExp := parseTeXPower(t, m[2])
			if c1 != 1 {
				t.Fatalf("seed=%d: unexpected leading coefficient %d in case 1: %q", seed, c1, p.Question)
			}
			want := formatExpectedTerm(qExp, qExp*pExp+qExp-1)
			checkFTCPolyAnswer(t, p, func(x float64) float64 {
				u := math.Pow(x, float64(qExp))
				du := float64(qExp) * math.Pow(x, float64(qExp-1))
				return math.Pow(u, float64(pExp)) * du
			}, want, router)
		case case2Re.MatchString(p.Question):
			counts[2]++
			m := case2Re.FindStringSubmatch(p.Question)
			c := parseSignedInt(t, m[1])
			want := fmt.Sprintf("%d/x", c)
			if p.Answer != want {
				t.Fatalf("seed=%d: q=%q got %q, want %q", seed, p.Question, p.Answer, want)
			}
			checkSymbolicWhenSupported(t, router, grader.GradingExpression, p.Answer, want, true)
		case defRe.MatchString(p.Question):
			counts[3]++
			m := defRe.FindStringSubmatch(p.Question)
			c1, pExp := parseTeXPower(t, m[1])
			c2, qExp := parseTeXPower(t, m[2])
			want := fmt.Sprintf("%s+%s", formatExpectedTerm(c1, pExp), formatExpectedTerm(c2, qExp))
			checkFTCPolyAnswer(t, p, func(x float64) float64 {
				return float64(c1)*math.Pow(x, float64(pExp)) + float64(c2)*math.Pow(x, float64(qExp))
			}, want, router)
		default:
			t.Fatalf("seed=%d: unrecognized FTC prompt %q", seed, p.Question)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "differentiating the integrand") {
			t.Fatalf("seed=%d: explanation falsely claims to differentiate the integrand: q=%q e=%q", seed, p.Question, p.Explanation)
		}
	}
	for branch, n := range counts {
		if n == 0 {
			t.Fatalf("FTC branch %d was never exercised in 240 draws (counts=%v)", branch, counts)
		}
	}
}

func TestCalcDerivInflectionQuarticCountAndSecondDerivative(t *testing.T) {
	reg := newCalc1Tier1ARegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	quarticRe := regexp.MustCompile(`f\(x\)=x\^\{4\}([+-]\d+)x\^\{2\}`)
	cubicRe := regexp.MustCompile(`f\(x\)=x\^\{3\}([+-]\d+)x\^\{2\}`)
	secondRe := regexp.MustCompile(`f''\(x\)=12x\^\{2\}([+-]\d+)`)

	diffs := []float64{0.0, 0.1, 0.3, 0.5, 0.7, 0.9, 1.0}
	negQuartic, posQuartic, cubicCount := 0, 0, 0

	for i := 0; i < 240; i++ {
		diff := diffs[i%len(diffs)]
		kp := i % 4
		seed := int64(1000 + i)
		if i == 0 {
			diff = 0.9
			kp = 2
			seed = 1004
		} else if i == 1 {
			diff = 0.5
			kp = 3
			seed = 1008
		}
		p, err := reg.GenerateContext("calc.deriv.inflection", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d: %v", seed, err)
		}
		if m := quarticRe.FindStringSubmatch(p.Question); m != nil {
			k := parseSignedInt(t, m[1])
			// Independent oracle for f(x) = x^4 + k*x^2: f''(x) = 12*x^2 + 2*k.
			wantConst := 2 * k
			wantCount := "0"
			wrongCount := "2"
			if wantConst < 0 {
				negQuartic++
				wantCount = "2"
				wrongCount = "0"
			} else {
				posQuartic++
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantCount); !res.Correct {
				t.Fatalf("seed=%d: q=%q got answer %q, want %q (explanation=%q)", seed, p.Question, p.Answer, wantCount, p.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wrongCount); res.Correct {
				t.Fatalf("seed=%d: q=%q answer %q wrongly accepted %q", seed, p.Question, p.Answer, wrongCount)
			}
			checkSymbolicWhenSupported(t, router, grader.GradingSymbolic, p.Answer, wantCount, true)

			sm := secondRe.FindStringSubmatch(p.Explanation)
			if sm == nil {
				t.Fatalf("seed=%d: quartic explanation missing f''(x)=12x^{2}+c: %q", seed, p.Explanation)
			}
			gotConst := parseSignedInt(t, sm[1])
			if gotConst != wantConst {
				t.Fatalf("seed=%d: q=%q explanation states f''(x)=12x^2%+d, want 12x^2%+d (%q)", seed, p.Question, gotConst, wantConst, p.Explanation)
			}
			continue
		}
		if m := cubicRe.FindStringSubmatch(p.Question); m != nil {
			cubicCount++
			b := parseSignedInt(t, m[1])
			if (2*b)%6 != 0 {
				t.Fatalf("seed=%d: cubic root is not integer for b=%d", seed, b)
			}
			want := fmt.Sprintf("x=%d", -(2*b)/6)
			if p.Answer != want {
				t.Fatalf("seed=%d: q=%q got %q, want %q", seed, p.Question, p.Answer, want)
			}
			checkSymbolicWhenSupported(t, router, grader.GradingSymbolic, p.Answer, want, true)
			continue
		}
		t.Fatalf("seed=%d: unrecognized inflection prompt %q", seed, p.Question)
	}
	if negQuartic == 0 || posQuartic == 0 || cubicCount == 0 {
		t.Fatalf("missing branches: negQuartic=%d posQuartic=%d cubic=%d", negQuartic, posQuartic, cubicCount)
	}
}

func TestCalcLimitPropertiesQuotientExactDivision(t *testing.T) {
	reg := newCalc1Tier1ARegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	qRe := regexp.MustCompile(`If \$\\lim f\(x\)=(\d+)\$ and \$\\lim g\(x\)=(\d+)\$, what is \$\\lim \((.+)\)\$\?`)
	scaleRe := regexp.MustCompile(`^(\d+)·f\(x\)$`)
	diffs := []float64{0.0, 0.1, 0.3, 0.5, 0.7, 0.9, 1.0}

	quotientCount := 0
	for i := 0; i < 300; i++ {
		diff := diffs[i%len(diffs)]
		kp := 0
		if i >= 240 {
			kp = (i % 3) + 1
		}
		seed := int64(2000 + i)
		p, err := reg.GenerateContext("calc.limit.properties", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d: %v", seed, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: unexpected prompt %q", seed, p.Question)
		}
		fLim := parseSignedInt(t, m[1])
		gLim := parseSignedInt(t, m[2])
		opExpr := m[3]

		var want int
		switch {
		case opExpr == "f(x)+g(x)":
			want = fLim + gLim
		case opExpr == "f(x)-g(x)":
			want = fLim - gLim
		case opExpr == "f(x)·g(x)":
			want = fLim * gLim
		case scaleRe.MatchString(opExpr):
			c := parseSignedInt(t, scaleRe.FindStringSubmatch(opExpr)[1])
			want = c * fLim
		case opExpr == "f(x)/g(x)":
			quotientCount++
			if gLim == 0 {
				t.Fatalf("seed=%d: zero denominator in %q", seed, p.Question)
			}
			if fLim%gLim != 0 {
				t.Fatalf("seed=%d: quotient %d/%d is not exact integer in %q (answer=%q, explanation=%q)", seed, fLim, gLim, p.Question, p.Answer, p.Explanation)
			}
			want = fLim / gLim
			wantEq := fmt.Sprintf("%d/%d=%d.", fLim, gLim, want)
			if !strings.Contains(p.Explanation, wantEq) {
				t.Fatalf("seed=%d: explanation missing %q: %q", seed, wantEq, p.Explanation)
			}
		default:
			t.Fatalf("seed=%d: unrecognized op %q in %q", seed, opExpr, p.Question)
		}

		wantStr := strconv.Itoa(want)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed=%d: q=%q got answer %q, want %q (explanation=%q)", seed, p.Question, p.Answer, wantStr, p.Explanation)
		}
	}
	if quotientCount < 20 {
		t.Fatalf("expected at least 20 quotient draws, got %d", quotientCount)
	}
}
