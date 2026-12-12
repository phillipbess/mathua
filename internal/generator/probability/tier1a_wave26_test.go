package probability

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func wave26Tier1ARegistryAndRouter(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func wave26Tier1AParseInt(t *testing.T, s, label string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse %s %q: %v", label, s, err)
	}
	return v
}

func TestWave26Tier1AItoFormulaKP1Denominator(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.stoch.ito_formula", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate ito_formula: %v", err)
		}
		if !strings.Contains(p.Question, "denominator") {
			t.Fatalf("draw %d: KP1 asks for coefficient instead of integer denominator: %q (A=%q)", i, p.Question, p.Answer)
		}
		// Independent check: Taylor/Ito second-order term has 1/2! = 1/2, denominator 2.
		if res := router.Grade(grader.GradingNumeric, p.Answer, "2"); !res.Correct {
			t.Fatalf("draw %d: graded %q, want 2\nQ: %s\nE: %s", i, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "1"); res.Correct {
			t.Fatalf("draw %d: old buggy answer 1 accepted", i)
		}
		if !strings.Contains(p.Explanation, "1/2") || !strings.Contains(p.Explanation, "2") {
			t.Fatalf("draw %d: explanation %q does not match denominator 2", i, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt ito_formula draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1AGirsanovKP1SignedCoefficient(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.stoch.girsanov", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate girsanov: %v", err)
		}
		// Independent check: Girsanov exponent has -(1/2) theta^2 t, signed numerator coefficient -1.
		if res := router.Grade(grader.GradingNumeric, p.Answer, "-1"); !res.Correct {
			t.Fatalf("draw %d: graded %q, want -1\nQ: %s\nE: %s", i, p.Answer, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "1"); res.Correct {
			t.Fatalf("draw %d: old unsigned answer 1 accepted", i)
		}
		if !strings.Contains(p.Explanation, "-1") {
			t.Fatalf("draw %d: explanation %q does not state -1", i, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt girsanov draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1AConsistencyKP3ChebyshevSampleSize(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	qRe := regexp.MustCompile(`>= 1/(\d+)\) by (\d+)\^2/N.*at most 1/(\d+)`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.stat.consistency", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate consistency: %v", err)
		}
		if strings.Contains(p.Question, "require in the limit") {
			t.Fatalf("draw %d: still asks for finite sample size in the limit: %q (A=%q)", i, p.Question, p.Answer)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("draw %d: cannot parse Chebyshev parameters from %q", i, p.Question)
		}
		e1 := int64(wave26Tier1AParseInt(t, m[1], "e1"))
		e2 := int64(wave26Tier1AParseInt(t, m[2], "e2"))
		n := int64(wave26Tier1AParseInt(t, m[3], "n"))
		if e1 != e2 || e1 < 2 || n < 2 {
			t.Fatalf("draw %d: inconsistent parameters e1=%d e2=%d n=%d", i, e1, e2, n)
		}
		// Independent oracle: verify exact rational threshold e^2/N <= 1/n and e^2/(N-1) > 1/n.
		target := big.NewRat(1, n)
		wantN := n * e1 * e1
		atN := big.NewRat(e1*e1, wantN)
		atPrev := big.NewRat(e1*e1, wantN-1)
		if atN.Cmp(target) > 0 || atPrev.Cmp(target) <= 0 {
			t.Fatalf("draw %d: threshold check failed for N=%d", i, wantN)
		}
		wantStr := strconv.FormatInt(wantN, 10)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d: graded %q, want %s\nQ: %s\nE: %s", i, p.Answer, wantStr, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.FormatInt(n, 10)); res.Correct {
			t.Fatalf("draw %d: finite limit bug answer %d accepted", i, n)
		}
		if i == 0 {
			t.Logf("receipt consistency draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1ASufficiencyKP2AndKP3(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	kp2Re := regexp.MustCompile(`A sample of (\d+) observations is compressed to a statistic with (\d+) components`)
	kp3Re := regexp.MustCompile(`canonical one-parameter exponential family with (\d+) iid observations`)
	for i := 0; i < 120; i++ {
		p2, err := reg.GenerateContext("prob.stat.sufficiency", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate sufficiency kp2: %v", err)
		}
		m2 := kp2Re.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 draw %d: cannot parse %q", i, p2.Question)
		}
		n := wave26Tier1AParseInt(t, m2[1], "n")
		k := wave26Tier1AParseInt(t, m2[2], "k")
		if k >= n {
			t.Fatalf("kp2 draw %d: impossible compression k=%d >= n=%d (A=%q)", i, k, n, p2.Answer)
		}
		want2 := strconv.Itoa(n - k)
		if res := router.Grade(grader.GradingNumeric, p2.Answer, want2); !res.Correct {
			t.Fatalf("kp2 draw %d (n=%d, k=%d): graded %q, want %s", i, n, k, p2.Answer, want2)
		}

		p3, err := reg.GenerateContext("prob.stat.sufficiency", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(2000 + i),
		})
		if err != nil {
			t.Fatalf("generate sufficiency kp3: %v", err)
		}
		m3 := kp3Re.FindStringSubmatch(p3.Question)
		if m3 == nil {
			t.Fatalf("kp3 draw %d: prompt lacks canonical one-parameter exponential family hypothesis: %q", i, p3.Question)
		}
		obs := wave26Tier1AParseInt(t, m3[1], "obs")
		if obs < 2 {
			t.Fatalf("kp3 draw %d: expected >= 2 observations, got %d", i, obs)
		}
		if res := router.Grade(grader.GradingNumeric, p3.Answer, "1"); !res.Correct {
			t.Fatalf("kp3 draw %d: graded %q, want 1", i, p3.Answer)
		}
		if i == 0 {
			t.Logf("receipt sufficiency kp2 draw=0 A=%q Q=%q", p2.Answer, p2.Question)
			t.Logf("receipt sufficiency kp3 draw=0 A=%q Q=%q E=%q", p3.Answer, p3.Question, p3.Explanation)
		}
	}
}

func TestWave26Tier1AConditioningKP3FourBlocks(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	qRe := regexp.MustCompile(`dimension (\d+) is partitioned into (\d+) conditioned coordinates and (\d+) free coordinates`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.mv.conditioning", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate conditioning: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("draw %d: prompt does not clearly specify two-subvector partition: %q (A=%q)", i, p.Question, p.Answer)
		}
		d := wave26Tier1AParseInt(t, m[1], "d")
		k := wave26Tier1AParseInt(t, m[2], "k")
		free := wave26Tier1AParseInt(t, m[3], "free")
		if k < 1 || free < 1 || k+free != d {
			t.Fatalf("draw %d: invalid partition d=%d k=%d free=%d", i, d, k, free)
		}
		// Independent count of (row block, col block) pairs in a 2-subvector partition.
		blocks := 0
		for row := 0; row < 2; row++ {
			for col := 0; col < 2; col++ {
				blocks++
			}
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(blocks)); !res.Correct {
			t.Fatalf("draw %d: graded %q, want %d\nQ: %s\nE: %s", i, p.Answer, blocks, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "2"); res.Correct {
			t.Fatalf("draw %d: old wrong block count 2 accepted", i)
		}
		if !strings.Contains(p.Explanation, "Sigma_11, Sigma_12, Sigma_21 and Sigma_22") {
			t.Fatalf("draw %d: explanation missing the 4 covariance blocks: %q", i, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt conditioning draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1AEllipticalKP3RadialGenerator(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.mv.elliptical", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate elliptical: %v", err)
		}
		if strings.Contains(p.Question, "contours at how many levels") {
			t.Fatalf("draw %d: false contour-level prompt still present: %q", i, p.Question)
		}
		if !strings.Contains(p.Question, "radial generator function") {
			t.Fatalf("draw %d: prompt should ask about radial generator functions: %q", i, p.Question)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "1"); !res.Correct {
			t.Fatalf("draw %d: graded %q, want 1", i, p.Answer)
		}
		if !strings.Contains(p.Explanation, "1 radial generator") {
			t.Fatalf("draw %d: explanation mismatch: %q", i, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt elliptical draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1ABirthdayKP1PeoplePairs(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	qRe := regexp.MustCompile(`A birthday problem has (\d+) people\.`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.comb.birthday", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate birthday: %v", err)
		}
		if strings.Contains(p.Question, "possible dates") {
			t.Fatalf("draw %d: prompt confuses dates with people: %q", i, p.Question)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("draw %d: cannot parse people count from %q", i, p.Question)
		}
		n := wave26Tier1AParseInt(t, m[1], "n")
		// Independent pair enumeration instead of closed-form formula.
		pairs := 0
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				pairs++
			}
		}
		wantStr := strconv.Itoa(pairs)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (n=%d): graded %q, want %s", i, n, p.Answer, wantStr)
		}
		if i == 0 {
			t.Logf("receipt birthday draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestWave26Tier1ABinsKP3MaxNonEmpty(t *testing.T) {
	reg, router := wave26Tier1ARegistryAndRouter(t)
	qRe := regexp.MustCompile(`(\d+) balls? (?:are|is) thrown into (\d+) bins\. At most how many bins can receive at least one ball\?`)
	sawMltN := false
	sawMgeN := false
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.comb.bins", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate bins: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("draw %d: prompt missing upper-bound phrasing: %q (A=%q)", i, p.Question, p.Answer)
		}
		balls := wave26Tier1AParseInt(t, m[1], "m")
		bins := wave26Tier1AParseInt(t, m[2], "n")
		// Independent check: largest k <= bins such that k <= balls.
		bound := 0
		for k := 1; k <= bins && k <= balls; k++ {
			bound = k
		}
		wantStr := strconv.Itoa(bound)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (m=%d, n=%d): graded %q, want %s\nE: %s", i, balls, bins, p.Answer, wantStr, p.Explanation)
		}
		if balls < bins {
			sawMltN = true
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(bins)); res.Correct {
				t.Fatalf("draw %d (m=%d < n=%d): impossible count n=%d accepted", i, balls, bins, bins)
			}
		} else {
			sawMgeN = true
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("min(%d, %d) = %d", balls, bins, bound)) {
			t.Fatalf("draw %d: explanation missing min(%d, %d) = %d: %q", i, balls, bins, bound, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt bins draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
	if !sawMltN || !sawMgeN {
		t.Fatalf("expected both m < n and m >= n draws (sawMltN=%v, sawMgeN=%v)", sawMltN, sawMgeN)
	}
}
