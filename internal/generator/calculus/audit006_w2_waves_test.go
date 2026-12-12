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

func newAudit006W2WavesEnv(t *testing.T) (*generator.Registry, *grader.Router) {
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

func mustParseIntWaves(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func isTerminatingRatWaves(r *big.Rat) bool {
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

func exactDecRatWaves(r *big.Rat) string {
	if r.IsInt() {
		return r.Num().String()
	}
	s := strings.TrimRight(r.FloatString(10), "0")
	return strings.TrimRight(s, ".")
}

func TestAudit006W2LimitStolzValidPremisesAllKPs(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	kp1Re := regexp.MustCompile(`1\^\{(\d+)\}\s*\+\s*2\^\{(\d+)\}\s*\+\s*\\dots\s*\+\s*n\^\{(\d+)\}.*b_n\s*=\s*n\^\{(\d+)\}`)
	kp2Re := regexp.MustCompile(`\\sum_\{j=1\}\^\{n\}\\left\((\d+)\s*\+\s*\\frac\{j\}\{j\+1\}\\right\).*b_n\s*=\s*n`)
	kp3Re := regexp.MustCompile(`\\sum_\{j=1\}\^\{n\}\s*\((\d+)\s*\\cdot\s*(\d+)\^\{j\}\s*\+\s*j\).*b_n\s*=\s*\\sum_\{j=1\}\^\{n\}\s*(\d+)\^\{j\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const perKP = 40
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < perKP; i++ {
			seed := int64(1000 + kp*100 + i)
			p, err := reg.GenerateContext("calc.limit.stolz", generator.GeneratorContext{
				Difficulty: diffs[i%len(diffs)],
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("kp=%d seed=%d: generate: %v", kp, seed, err)
			}
			if strings.Contains(p.Question, "tends to p/(p+1)") ||
				strings.Contains(p.Question, "tends to k+1") ||
				strings.Contains(p.Question, "tends to q/p") {
				t.Fatalf("kp=%d seed=%d: false Stolz-Cesaro premise in %q", kp, seed, p.Question)
			}
			switch kp {
			case 1:
				m := kp1Re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=1 seed=%d: could not parse power-sum Stolz-Cesaro prompt %q", seed, p.Question)
				}
				exp1 := mustParseIntWaves(t, m[1])
				exp2 := mustParseIntWaves(t, m[2])
				exp3 := mustParseIntWaves(t, m[3])
				bExp := mustParseIntWaves(t, m[4])
				if exp1 != exp2 || exp2 != exp3 || bExp != exp1+1 {
					t.Fatalf("kp=1 seed=%d: inconsistent exponents (%d,%d,%d,%d) in %q", seed, exp1, exp2, exp3, bExp, p.Question)
				}
				want := strconv.Itoa(bExp)
				if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
					t.Fatalf("kp=1 seed=%d: router rejected %q for %q (expected %q): %s", seed, want, p.Question, p.Answer, res.Feedback)
				}
				if !strings.Contains(p.Explanation, fmt.Sprintf("1/%d", bExp)) {
					t.Fatalf("kp=1 seed=%d: explanation missing limit 1/%d: %q", seed, bExp, p.Explanation)
				}
			case 2:
				m := kp2Re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=2 seed=%d: could not parse Cesaro-mean prompt %q", seed, p.Question)
				}
				k := mustParseIntWaves(t, m[1])
				want := strconv.Itoa(k + 1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
					t.Fatalf("kp=2 seed=%d: router rejected %q for %q (expected %q): %s", seed, want, p.Question, p.Answer, res.Feedback)
				}
			case 3:
				m := kp3Re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=3 seed=%d: could not parse geometric-sum Stolz-Cesaro prompt %q", seed, p.Question)
				}
				q := mustParseIntWaves(t, m[1])
				baseA := mustParseIntWaves(t, m[2])
				baseB := mustParseIntWaves(t, m[3])
				if baseA != baseB || baseA < 2 {
					t.Fatalf("kp=3 seed=%d: invalid geometric bases (%d,%d) in %q", seed, baseA, baseB, p.Question)
				}
				want := strconv.Itoa(q)
				if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
					t.Fatalf("kp=3 seed=%d: router rejected %q for %q (expected %q): %s", seed, want, p.Question, p.Answer, res.Feedback)
				}
			}
		}
	}
}

func TestAudit006W2LimitSqueezeValidCosineBounds(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	sinRe := regexp.MustCompile(`\\frac\{\\sin\((\d+)x\)\}\{x\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 150
	hits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.squeeze", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := sinRe.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		hits++
		k := mustParseIntWaves(t, m[1])
		if strings.Contains(p.Question, "between cosines") || strings.Contains(p.Explanation, "between two cosines") {
			t.Fatalf("seed %d: false cosine-trap squeeze wording: Q=%q E=%q", 1000+i, p.Question, p.Explanation)
		}
		wantBound := fmt.Sprintf(`%d\cos(%dx)`, k, k)
		if !strings.Contains(p.Explanation, wantBound) {
			t.Fatalf("seed %d: explanation missing valid lower squeeze bound %q: %q", 1000+i, wantBound, p.Explanation)
		}
		want := strconv.Itoa(k)
		if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if hits == 0 {
		t.Fatal("expected at least one sin(kx)/x squeeze draw in 150 seeds")
	}
}

func TestAudit006W2LimitAsymptotesNumeratorEval(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	vaRe := regexp.MustCompile(`\\frac\{x\+1\}\{x-(\d+)\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 180
	hits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.asymptotes", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := vaRe.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		hits++
		a := mustParseIntWaves(t, m[1])
		wantNum := fmt.Sprintf("numerator there is %d", a+1)
		if !strings.Contains(p.Explanation, wantNum) {
			t.Fatalf("seed %d: explanation evaluates numerator at x=%d incorrectly (want %q): %q",
				1000+i, a, wantNum, p.Explanation)
		}
		want := fmt.Sprintf("x=%d", a)
		if res := router.Grade(grader.GradingSymbolic, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if hits == 0 {
		t.Fatal("expected at least one (x+1)/(x-a) draw in 180 seeds")
	}
}

func TestAudit006W2LimitComplexFractionSquaredNumerator(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	sqRe := regexp.MustCompile(`\(1/\(x \+ (\d+)\)\^2 - 1/(\d+)\^2\)/x`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	hits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.complex_fraction", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := sqRe.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		hits++
		b := mustParseIntWaves(t, m[1])
		badNum := fmt.Sprintf("-%d(2x + %d)", b, b)
		if strings.Contains(p.Explanation, badNum) {
			t.Fatalf("seed %d: explanation uses false numerator %q: %q", 1000+i, badNum, p.Explanation)
		}
		goodNum := fmt.Sprintf("-x(x + %d)", 2*b)
		if !strings.Contains(p.Explanation, goodNum) {
			t.Fatalf("seed %d: explanation missing true numerator %q: %q", 1000+i, goodNum, p.Explanation)
		}
		want := strconv.Itoa(b * b * b / 2)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if hits == 0 {
		t.Fatal("expected at least one KP2 squared complex-fraction draw in 120 seeds")
	}
}

func TestAudit006W2DerivOptimizationFenceDividedExplanation(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	perimRe := regexp.MustCompile(`The fence is (\d+) meters long\.`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	hits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.optimization_fence", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if !strings.Contains(p.Question, "internal fence parallel to the river") {
			continue
		}
		hits++
		m := perimRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse fence length from %q", 1000+i, p.Question)
		}
		perim := mustParseIntWaves(t, m[1])
		wantArea := fmt.Sprintf("A = x(%d - 2x)/2", perim)
		if !strings.Contains(p.Explanation, wantArea) {
			t.Fatalf("seed %d: divided-pen KP1 explanation missing %q: %q", 1000+i, wantArea, p.Explanation)
		}
		want := strconv.Itoa(perim / 4)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if hits == 0 {
		t.Fatal("expected at least one divided-pen KP1 draw in 120 seeds")
	}
}

func TestAudit006W2IntegralRiemannSumsLinearExplanation(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	linRe := regexp.MustCompile(`f\(x\)=(\d+)x\$\s+on\s+\$\[0,(\d+)\]`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	hits := 0
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.integral.riemann_sums", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := linRe.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		hits++
		a := mustParseIntWaves(t, m[1])
		b := mustParseIntWaves(t, m[2])
		if strings.Contains(p.Explanation, "times the area of a triangle") {
			t.Fatalf("seed %d: explanation double-multiplies triangle area by a=%d: %q", 1000+i, a, p.Explanation)
		}
		area := a * b * b / 2
		want := strconv.Itoa(area)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
	if hits == 0 {
		t.Fatal("expected at least one KP3 linear Riemann-sum draw in 120 seeds")
	}
}

func TestAudit006W2LimitTrigExactTerminatingRatio(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	qRe := regexp.MustCompile(`sin\((\d+)x\)/\((\d+)x\)`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.limit.trig", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse sin(kx)/(mx) from %q", 1000+i, p.Question)
		}
		k := mustParseIntWaves(t, m[1])
		den := mustParseIntWaves(t, m[2])
		exact := big.NewRat(int64(k), int64(den))
		if !isTerminatingRatWaves(exact) {
			t.Fatalf("seed %d: non-terminating trig limit ratio %d/%d in %q (A=%q E=%q)",
				1000+i, k, den, p.Question, p.Answer, p.Explanation)
		}
		ansRat, ok := new(big.Rat).SetString(p.Answer)
		if !ok || ansRat.Cmp(exact) != 0 {
			t.Fatalf("seed %d: answer %q != exact %s for %q", 1000+i, p.Answer, exact.RatString(), p.Question)
		}
		decStr := exactDecRatWaves(exact)
		if res := router.Grade(grader.GradingNumeric, p.Answer, decStr); !res.Correct {
			t.Fatalf("seed %d: router rejected decimal %q for %q: %s", 1000+i, decStr, p.Answer, res.Feedback)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, exact.RatString()); !res.Correct {
			t.Fatalf("seed %d: router rejected fraction %q for %q: %s", 1000+i, exact.RatString(), p.Answer, res.Feedback)
		}
	}
}

func TestAudit006W2DerivRelatedRatesAngleStandaloneKP3(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	qRe := regexp.MustCompile(`x=(\d+)\$ units from a tower \$h=(\d+)\$ units tall, moving at \$dx/dt=(\d+)\$`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.related_rates_angle", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if strings.Contains(p.Question, "For the same geometry") {
			t.Fatalf("seed %d: dangling unsolvable KP3 prompt missing tower height h: %q", 1000+i, p.Question)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse x, h and dx/dt from standalone KP3 prompt %q", 1000+i, p.Question)
		}
		h := mustParseIntWaves(t, m[2])
		rate := mustParseIntWaves(t, m[3])
		want := strconv.Itoa(h * rate)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
}

func TestAudit006W2DerivGraphReadingContinuousSignChart(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	signRe := regexp.MustCompile(`signs ([+-] [+-] [+-] [+-] [+-]) across five consecutive intervals`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.graph_reading", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if strings.Contains(p.Question, "changes sign across five consecutive intervals") {
			t.Fatalf("seed %d: contradictory sign-change wording in %q", 1000+i, p.Question)
		}
		if !strings.Contains(strings.ToLower(p.Question), "continuous") {
			t.Fatalf("seed %d: missing continuity hypothesis in %q", 1000+i, p.Question)
		}
		m := signRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse five interval signs from %q", 1000+i, p.Question)
		}
		signs := strings.Split(m[1], " ")
		maxima := 0
		for j := 1; j < len(signs); j++ {
			if signs[j-1] == "+" && signs[j] == "-" {
				maxima++
			}
		}
		want := strconv.Itoa(maxima)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
}

func TestAudit006W2DerivElasticityUnsignedConvention(t *testing.T) {
	reg, router := newAudit006W2WavesEnv(t)
	qRe := regexp.MustCompile(`q=(\d+)\s*p\^\{-(\d+)\}`)
	diffs := []float64{0.1, 0.3, 0.5, 0.7, 0.9}

	const total = 120
	for i := 0; i < total; i++ {
		p, err := reg.GenerateContext("calc.deriv.elasticity", generator.GeneratorContext{
			Difficulty: diffs[i%len(diffs)],
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", 1000+i, err)
		}
		if !strings.Contains(p.Question, "|E| = -(p/q)(dq/dp)") {
			t.Fatalf("seed %d: KP1 elasticity prompt omits unsigned magnitude convention: %q", 1000+i, p.Question)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse demand exponent from %q", 1000+i, p.Question)
		}
		k := mustParseIntWaves(t, m[2])
		want := strconv.Itoa(k)
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: router rejected %q for %q (expected %q): %s", 1000+i, want, p.Question, p.Answer, res.Feedback)
		}
	}
}
