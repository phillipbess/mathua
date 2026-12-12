package calculus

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

func newCalc1WaveBridgeRegistry(t *testing.T) *generator.Registry {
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

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func evalLinearExpr(t *testing.T, expr string, x int) int {
	t.Helper()
	cleaned := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	re := regexp.MustCompile(`^(-?\d*)x([+-]\d+)?$`)
	m := re.FindStringSubmatch(cleaned)
	if m == nil {
		t.Fatalf("unexpected linear expression %q", expr)
	}
	slope := 1
	switch m[1] {
	case "":
		slope = 1
	case "-":
		slope = -1
	default:
		slope = mustAtoi(t, m[1])
	}
	intercept := 0
	if m[2] != "" {
		intercept = mustAtoi(t, m[2])
	}
	return slope*x + intercept
}

func evalOddIntegrand(name string, x float64) (float64, error) {
	switch strings.TrimSpace(name) {
	case "x^3":
		return x * x * x, nil
	case "x^5":
		return math.Pow(x, 5), nil
	case "sin(x)":
		return math.Sin(x), nil
	case "sin(2x)":
		return math.Sin(2 * x), nil
	case "x cos(x)":
		return x * math.Cos(x), nil
	case "tan(x)":
		return math.Tan(x), nil
	default:
		return 0, fmt.Errorf("unknown integrand %q", name)
	}
}

func TestCalcDerivRelatedRatesShadowKP3PoleDistance(t *testing.T) {
	reg := newCalc1WaveBridgeRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	kp1Re := regexp.MustCompile(`A person (\d+) units tall walks away from a (\d+)-unit pole at (\d+) units per second\. How fast is the shadow length increasing\?`)
	kp2Re := regexp.MustCompile(`With a person (\d+) units tall and a pole (\d+) units tall, the person is (\d+) units from the pole\. What is the shadow length\?`)
	kp3Re := regexp.MustCompile(`For a person (\d+) units tall and a pole (\d+) units tall, with the person (\d+) units from the pole, what is the distance from the (person|pole) to the shadow tip\?`)

	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}
	kpCounts := [4]int{}

	for i := 0; i < 120; i++ {
		kp := (i % 3) + 1
		diff := diffs[i%len(diffs)]
		seed := int64(1000 + i)
		if i == 0 {
			kp = 3
			diff = 0.5
			seed = 1002
		}
		p, err := reg.GenerateContext("calc.deriv.related_rates_shadow", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d kp=%d: %v", seed, kp, err)
		}
		kpCounts[kp]++

		switch kp {
		case 1:
			m := kp1Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=1 unexpected prompt: %q", seed, p.Question)
			}
			h, H, rate := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
			if (h*rate)%(H-h) != 0 {
				t.Fatalf("seed=%d kp=1 non-integer shadow rate", seed)
			}
			want := strconv.Itoa(h * rate / (H - h))
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("seed=%d kp=1 q=%q got %q, want %q", seed, p.Question, p.Answer, want)
			}
		case 2:
			m := kp2Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=2 unexpected prompt: %q", seed, p.Question)
			}
			h, H, x := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
			if (h*x)%(H-h) != 0 {
				t.Fatalf("seed=%d kp=2 non-integer shadow length", seed)
			}
			want := strconv.Itoa(h * x / (H - h))
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("seed=%d kp=2 q=%q got %q, want %q", seed, p.Question, p.Answer, want)
			}
		case 3:
			m := kp3Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=3 unexpected prompt: %q", seed, p.Question)
			}
			h, H, x := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
			ref := m[4]
			if (h*x)%(H-h) != 0 {
				t.Fatalf("seed=%d kp=3 non-integer shadow length", seed)
			}
			shadowLen := h * x / (H - h)
			wantVal := shadowLen
			wrongVal := x + shadowLen
			if ref == "pole" {
				wantVal = x + shadowLen
				wrongVal = shadowLen
			}
			wantStr := strconv.Itoa(wantVal)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("seed=%d kp=3 q=%q got %q, want %q (explanation=%q)", seed, p.Question, p.Answer, wantStr, p.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wrongVal)); res.Correct {
				t.Fatalf("seed=%d kp=3 q=%q answer %q wrongly matched %d", seed, p.Question, p.Answer, wrongVal)
			}
			wantPhrase := fmt.Sprintf("units from the %s.", ref)
			if !strings.Contains(p.Explanation, wantPhrase) {
				t.Fatalf("seed=%d kp=3 explanation missing %q: %q", seed, wantPhrase, p.Explanation)
			}
		}
	}
	for kp := 1; kp <= 3; kp++ {
		if kpCounts[kp] < 30 {
			t.Fatalf("kp=%d only checked %d times", kp, kpCounts[kp])
		}
	}
}

func TestCalcDerivPiecewiseKP1LeftContinuity(t *testing.T) {
	reg := newCalc1WaveBridgeRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	kp12Re := regexp.MustCompile(`For \$f\(x\) = ([^$]+)\$ when \$x < (\d+)\$, and \$f\(x\) = ([^$]+)\$ when \\?\$x ≥ (\d+)\\?\$, what is the (left-hand|right-hand) derivative at \$x = (\d+)\$\?`)
	kp3Re := regexp.MustCompile(`For \$f\(x\) = ([^$]+)\$ when \$x < (\d+)\$, and \$f\(x\) = ([^$]+) \+ c\$ when \\?\$x ≥ (\d+)\\?\$, what value of c makes f differentiable at \$x = (\d+)\$\?`)

	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}
	kpCounts := [4]int{}

	for i := 0; i < 180; i++ {
		kp := (i % 3) + 1
		diff := diffs[i%len(diffs)]
		seed := int64(1000 + i)
		if i == 0 {
			kp = 1
			diff = 0.1
			seed = 1000
		}
		p, err := reg.GenerateContext("calc.deriv.piecewise", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d kp=%d: %v", seed, kp, err)
		}
		kpCounts[kp]++

		switch kp {
		case 1, 2:
			m := kp12Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=%d unexpected prompt: %q", seed, kp, p.Question)
			}
			leftExpr, rightExpr := m[1], m[3]
			b1, b2, b3 := mustAtoi(t, m[2]), mustAtoi(t, m[4]), mustAtoi(t, m[6])
			if b1 != b2 || b2 != b3 {
				t.Fatalf("seed=%d kp=%d inconsistent boundary %d/%d/%d in %q", seed, kp, b1, b2, b3, p.Question)
			}
			if kp == 1 {
				leftVal := evalLinearExpr(t, leftExpr, b1)
				rightVal := evalLinearExpr(t, rightExpr, b1)
				if leftVal != rightVal {
					t.Fatalf("seed=%d kp=1 discontinuous at x=%d: left limit %d != f(%d)=%d in %q (answer=%q, explanation=%q)",
						seed, b1, leftVal, b1, rightVal, p.Question, p.Answer, p.Explanation)
				}
				leftSlope := evalLinearExpr(t, leftExpr, b1) - evalLinearExpr(t, leftExpr, b1-1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(leftSlope)); !res.Correct {
					t.Fatalf("seed=%d kp=1 q=%q got %q, want %d", seed, p.Question, p.Answer, leftSlope)
				}
			} else {
				rightSlope := evalLinearExpr(t, rightExpr, b1+1) - evalLinearExpr(t, rightExpr, b1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(rightSlope)); !res.Correct {
					t.Fatalf("seed=%d kp=2 q=%q got %q, want %d", seed, p.Question, p.Answer, rightSlope)
				}
			}
		case 3:
			m := kp3Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=3 unexpected prompt: %q", seed, p.Question)
			}
			leftExpr, rightBase := m[1], m[3]
			b1 := mustAtoi(t, m[2])
			wantC := evalLinearExpr(t, leftExpr, b1) - evalLinearExpr(t, rightBase, b1)
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantC)); !res.Correct {
				t.Fatalf("seed=%d kp=3 q=%q got %q, want %d", seed, p.Question, p.Answer, wantC)
			}
		}
	}
	for kp := 1; kp <= 3; kp++ {
		if kpCounts[kp] < 50 {
			t.Fatalf("kp=%d only checked %d times", kp, kpCounts[kp])
		}
	}
}

func TestCalcIntegralSymmetryKP2ConvergentOddIntegrand(t *testing.T) {
	reg := newCalc1WaveBridgeRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	kp1Re := regexp.MustCompile(`An even function f has integral from -(\d+) to (\d+) equal to (\d+)\. What is its integral from 0 to (\d+)\?`)
	kp2Re := regexp.MustCompile(`What is the integral of the odd function (.+) from -(\d+) to (\d+)\?`)
	kp3Re := regexp.MustCompile(`An even function f has integral from 0 to (\d+) equal to (\d+)\. What is the integral of (\d+)f from -(\d+) to (\d+)\?`)

	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}
	kp2Count := 0

	for i := 0; i < 200; i++ {
		kp := (i % 3) + 1
		if i >= 120 {
			kp = 2
		}
		diff := diffs[i%len(diffs)]
		seed := int64(3000 + i)
		p, err := reg.GenerateContext("calc.integral.symmetry", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  kp,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("generate seed=%d kp=%d: %v", seed, kp, err)
		}

		switch kp {
		case 1:
			m := kp1Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=1 unexpected prompt: %q", seed, p.Question)
			}
			total := mustAtoi(t, m[3])
			if total%2 != 0 {
				t.Fatalf("seed=%d kp=1 odd total %d", seed, total)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(total/2)); !res.Correct {
				t.Fatalf("seed=%d kp=1 q=%q got %q, want %d", seed, p.Question, p.Answer, total/2)
			}
		case 2:
			kp2Count++
			m := kp2Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=2 unexpected prompt: %q", seed, p.Question)
			}
			name := m[1]
			lo, hi := mustAtoi(t, m[2]), mustAtoi(t, m[3])
			if lo != hi || lo <= 0 {
				t.Fatalf("seed=%d kp=2 non-symmetric bounds -%d..%d in %q", seed, lo, hi, p.Question)
			}
			// tan(x) has non-integrable poles at +/-pi/2 (~1.5708), so [-a, a] diverges whenever a >= 2.
			if name == "tan(x)" && float64(hi) >= math.Pi/2 {
				t.Fatalf("seed=%d kp=2 divergent integral of tan(x) on [-%d,%d]: q=%q (answer=%q, explanation=%q)",
					seed, hi, hi, p.Question, p.Answer, p.Explanation)
			}
			for _, x := range []float64{0.1, 0.37, 0.73, 1.1, 1.4} {
				posVal, errPos := evalOddIntegrand(name, x)
				negVal, errNeg := evalOddIntegrand(name, -x)
				if errPos != nil || errNeg != nil {
					t.Fatalf("seed=%d kp=2 unsupported integrand %q: %v / %v", seed, name, errPos, errNeg)
				}
				if math.IsNaN(posVal) || math.IsInf(posVal, 0) || math.Abs(posVal+negVal) > 1e-12 {
					t.Fatalf("seed=%d kp=2 integrand %q failed oddness check at x=%v: f(x)=%v f(-x)=%v", seed, name, x, posVal, negVal)
				}
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, "0"); !res.Correct {
				t.Fatalf("seed=%d kp=2 q=%q got %q, want 0", seed, p.Question, p.Answer)
			}
		case 3:
			m := kp3Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("seed=%d kp=3 unexpected prompt: %q", seed, p.Question)
			}
			half, scale := mustAtoi(t, m[2]), mustAtoi(t, m[3])
			want := strconv.Itoa(2 * scale * half)
			if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
				t.Fatalf("seed=%d kp=3 q=%q got %q, want %s", seed, p.Question, p.Answer, want)
			}
		}
	}
	if kp2Count < 100 {
		t.Fatalf("expected at least 100 kp=2 draws, got %d", kp2Count)
	}
}
