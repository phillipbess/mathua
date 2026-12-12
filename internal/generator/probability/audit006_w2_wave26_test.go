package probability

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func audit006W2Wave26Setup(t *testing.T) (*generator.Registry, *grader.Router, map[string]string) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solutions: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router, probShippedTypes(t)
}

func audit006W2Wave26Gen(t *testing.T, reg *generator.Registry, id string, kp int, seed int64) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, generator.GeneratorContext{
		Difficulty: 0.5,
		KPOrdinal:  kp,
		Seed:       seed,
	})
	if err != nil {
		t.Fatalf("%s kp%d seed=%d: generate: %v", id, kp, seed, err)
	}
	return p
}

// independentCoprime checks gcd(a, b) == 1 by scanning all common divisors.
func independentCoprime(a, b int) bool {
	limit := a
	if b < limit {
		limit = b
	}
	for d := 2; d <= limit; d++ {
		if a%d == 0 && b%d == 0 {
			return false
		}
	}
	return true
}

func TestAudit006W2Wave26MVNormalExplanation(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.mv.normal"])
	re := regexp.MustCompile(`covariance matrix in (\d+) dimensions`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.mv.normal", 2, int64(3000+i))
		if strings.Contains(p.Explanation, "Symmetry halves the count.") {
			t.Fatalf("seed=%d: false explanation %q for %q", 3000+i, p.Explanation, p.Question)
		}
		if !strings.Contains(p.Explanation, "diagonal") || !strings.Contains(p.Explanation, "off-diagonal") {
			t.Fatalf("seed=%d: explanation should distinguish diagonal and off-diagonal entries: %q", 3000+i, p.Explanation)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: unparsed prompt %q", 3000+i, p.Question)
		}
		d, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse d: %v", err)
		}
		// Independent count of upper-triangular entries (i <= j).
		want := 0
		for row := 0; row < d; row++ {
			for col := row; col < d; col++ {
				want++
			}
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s) for d=%d", 3000+i, want, p.Answer, d)
		}
	}
}

func TestAudit006W2Wave26LevyCharacterisationNoContradiction(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.stoch.levy_characterisation"])
	re := regexp.MustCompile(`cadlag local martingale with (\d+) unit jumps?`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.stoch.levy_characterisation", 3, int64(3100+i))
		if strings.Contains(p.Question, "continuous local martingale with") {
			t.Fatalf("seed=%d: self-contradictory premise in %q", 3100+i, p.Question)
		}
		if strings.Contains(p.Question, " 1 unit jumps") {
			t.Fatalf("seed=%d: plural grammar error in %q", 3100+i, p.Question)
		}
		if re.FindStringSubmatch(p.Question) == nil {
			t.Fatalf("seed=%d: prompt should describe a cadlag local martingale with jumps: %q", 3100+i, p.Question)
		}
		if !router.Grade(gt, p.Answer, "0").Correct {
			t.Fatalf("seed=%d: grader rejected 0 (answer=%s) for %q", 3100+i, p.Answer, p.Question)
		}
		if router.Grade(gt, p.Answer, "1").Correct {
			t.Fatalf("seed=%d: grader accepted 1 for %q", 3100+i, p.Question)
		}
	}
}

func TestAudit006W2Wave26ItoIsometryHorizon(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.stoch.ito_isometry"])
	re := regexp.MustCompile(`constant value (\d+) on the time interval \[0, 1\] \(horizon T = 1\)`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.stoch.ito_isometry", 1, int64(3200+i))
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing explicit horizon T = 1: %q", 3200+i, p.Question)
		}
		if !strings.Contains(p.Explanation, "[0, 1]") {
			t.Fatalf("seed=%d: explanation should cite [0, 1]: %q", 3200+i, p.Explanation)
		}
		c, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse c: %v", err)
		}
		// Independent squared L^2([0, 1]) norm of constant c: sum c, c times.
		want := 0
		for step := 0; step < c; step++ {
			want += c
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s) for %q", 3200+i, want, p.Answer, p.Question)
		}
	}
}

func TestAudit006W2Wave26DirichletCoprimeMean(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.mv.dirichlet"])
	re := regexp.MustCompile(`parameter (\d+) and total concentration (\d+)\. What is the numerator of its mean in lowest terms\?`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.mv.dirichlet", 3, int64(3300+i))
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing lowest-terms framing or parameters: %q", 3300+i, p.Question)
		}
		a, errA := strconv.Atoi(m[1])
		total, errT := strconv.Atoi(m[2])
		if errA != nil || errT != nil {
			t.Fatalf("parse a,total: %v %v", errA, errT)
		}
		if a <= 0 || total <= a {
			t.Fatalf("seed=%d: invalid Dirichlet parameters a=%d total=%d", 3300+i, a, total)
		}
		if !independentCoprime(a, total) {
			t.Fatalf("seed=%d: reducible Dirichlet mean %d/%d in %q (answer=%s)", 3300+i, a, total, p.Question, p.Answer)
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(a)).Correct {
			t.Fatalf("seed=%d: grader rejected reduced numerator %d (answer=%s)", 3300+i, a, p.Answer)
		}
	}
}

func TestAudit006W2Wave26BiasCoprimeFraction(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.stat.bias"])
	reNum := regexp.MustCompile(`An estimator has bias (\d+)/(\d+)\. What is the numerator of its bias in lowest terms\?`)
	reDen := regexp.MustCompile(`An estimator has bias (\d+)/(\d+)\. What is the denominator of its bias in lowest terms\?`)
	for i := 0; i < 60; i++ {
		p1 := audit006W2Wave26Gen(t, reg, "prob.stat.bias", 1, int64(3400+i))
		if strings.Contains(p1.Question, "over a sample of") {
			t.Fatalf("kp1 seed=%d: ambiguous bias wording: %q", 3400+i, p1.Question)
		}
		m1 := reNum.FindStringSubmatch(p1.Question)
		if m1 == nil {
			t.Fatalf("kp1 seed=%d: unparsed prompt %q", 3400+i, p1.Question)
		}
		c1, errC1 := strconv.Atoi(m1[1])
		n1, errN1 := strconv.Atoi(m1[2])
		if errC1 != nil || errN1 != nil {
			t.Fatalf("parse kp1: %v %v", errC1, errN1)
		}
		if !independentCoprime(c1, n1) {
			t.Fatalf("kp1 seed=%d: reducible fraction %d/%d (answer=%s)", 3400+i, c1, n1, p1.Answer)
		}
		if !router.Grade(gt, p1.Answer, strconv.Itoa(c1)).Correct {
			t.Fatalf("kp1 seed=%d: grader rejected numerator %d (answer=%s)", 3400+i, c1, p1.Answer)
		}

		p2 := audit006W2Wave26Gen(t, reg, "prob.stat.bias", 2, int64(3500+i))
		if strings.Contains(p2.Question, "over a sample of") {
			t.Fatalf("kp2 seed=%d: ambiguous bias wording: %q", 3500+i, p2.Question)
		}
		m2 := reDen.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 seed=%d: unparsed prompt %q", 3500+i, p2.Question)
		}
		c2, errC2 := strconv.Atoi(m2[1])
		n2, errN2 := strconv.Atoi(m2[2])
		if errC2 != nil || errN2 != nil {
			t.Fatalf("parse kp2: %v %v", errC2, errN2)
		}
		if !independentCoprime(c2, n2) {
			t.Fatalf("kp2 seed=%d: reducible fraction %d/%d (answer=%s)", 3500+i, c2, n2, p2.Answer)
		}
		if !router.Grade(gt, p2.Answer, strconv.Itoa(n2)).Correct {
			t.Fatalf("kp2 seed=%d: grader rejected denominator %d (answer=%s)", 3500+i, n2, p2.Answer)
		}
	}
}

func TestAudit006W2Wave26CramerRaoUnbiasedTheta(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.stat.cramer_rao"])
	re := regexp.MustCompile(`For an unbiased estimator of theta based on (\d+) independent observations`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.stat.cramer_rao", 3, int64(3600+i))
		if strings.Contains(p.Question, " 1 observations") {
			t.Fatalf("seed=%d: singular/plural bug in %q", 3600+i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing unbiased estimator of theta: %q", 3600+i, p.Question)
		}
		shownN, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse n: %v", err)
		}
		factN, err := strconv.Atoi(p.Facts["n"])
		if err != nil {
			t.Fatalf("parse fact n: %v", err)
		}
		if shownN < 2 || shownN != factN {
			t.Fatalf("seed=%d: prompt printed %d instead of Facts[n]=%d\nQ: %s\nFacts: %v", 3600+i, shownN, factN, p.Question, p.Facts)
		}
		if !router.Grade(gt, p.Answer, "1").Correct {
			t.Fatalf("seed=%d: grader rejected 1 (answer=%s)", 3600+i, p.Answer)
		}
	}
}

func TestAudit006W2Wave26SeriesIndependence(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.rel.series"])
	re := regexp.MustCompile(`A series system has (\d+) independent components?, each with reliability r`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.rel.series", 3, int64(3700+i))
		if strings.Contains(p.Question, " 1 independent components") {
			t.Fatalf("seed=%d: singular/plural bug in %q", 3700+i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing independence hypothesis: %q", 3700+i, p.Question)
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse n: %v", err)
		}
		// Independent exponent count: one factor of r per independent component.
		want := 0
		for k := 0; k < n; k++ {
			want++
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s)", 3700+i, want, p.Answer)
		}
	}
}

func TestAudit006W2Wave26ParallelIndependence(t *testing.T) {
	reg, router, types := audit006W2Wave26Setup(t)
	gt := grader.GradingType(types["prob.rel.parallel"])
	re := regexp.MustCompile(`A parallel system has (\d+) independent components?, each with failure probability q`)
	for i := 0; i < 120; i++ {
		p := audit006W2Wave26Gen(t, reg, "prob.rel.parallel", 3, int64(3800+i))
		if strings.Contains(p.Question, " 1 independent components") {
			t.Fatalf("seed=%d: singular/plural bug in %q", 3800+i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing independence hypothesis: %q", 3800+i, p.Question)
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse n: %v", err)
		}
		// Independent exponent count: one factor of q per independent component.
		want := 0
		for k := 0; k < n; k++ {
			want++
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s)", 3800+i, want, p.Answer)
		}
	}
}
