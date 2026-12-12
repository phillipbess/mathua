package probability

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

func audit006W2Setup(t *testing.T) (*generator.Registry, *grader.Router, map[string]string) {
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

func audit006W2Generate(t *testing.T, reg *generator.Registry, id string, kp int, seed int64) generator.Problem {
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

var audit006W2LabelRe = regexp.MustCompile(`\(([a-h])\) `)

func audit006W2ParseStatements(t *testing.T, q string) []string {
	t.Helper()
	trimmed := strings.TrimSuffix(q, " (enter a number)")
	locs := audit006W2LabelRe.FindAllStringIndex(trimmed, -1)
	if len(locs) != probDraw {
		t.Fatalf("expected %d labelled statements, got %d in %q", probDraw, len(locs), q)
	}
	out := make([]string, len(locs))
	for i, loc := range locs {
		start := loc[1]
		end := len(trimmed)
		if i+1 < len(locs) {
			end = locs[i+1][0] - 1
		}
		out[i] = strings.TrimSpace(trimmed[start:end])
	}
	return out
}

func audit006W2CheckCountingPool(t *testing.T, id string, truth map[string]bool, forbidden []string, draws int) {
	t.Helper()
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types[id])
	seenCounts := map[int]bool{}
	for i := 0; i < draws; i++ {
		p := audit006W2Generate(t, reg, id, (i%3)+1, int64(2000+i))
		for _, bad := range forbidden {
			if strings.Contains(p.Question, bad) || strings.Contains(p.Explanation, bad) {
				t.Fatalf("%s seed=%d: forbidden substring %q appeared\nQ: %s\nA: %s\nE: %s", id, 2000+i, bad, p.Question, p.Answer, p.Explanation)
			}
		}
		stmts := audit006W2ParseStatements(t, p.Question)
		want := 0
		for _, stmt := range stmts {
			val, ok := truth[stmt]
			if !ok {
				t.Fatalf("%s seed=%d: unrecognised statement %q\nQ: %s", id, 2000+i, stmt, p.Question)
			}
			if val {
				want++
			}
		}
		seenCounts[want] = true
		wantStr := strconv.Itoa(want)
		if !router.Grade(gt, p.Answer, wantStr).Correct {
			t.Fatalf("%s seed=%d: grader rejected true count %s (answer=%s)\nQ: %s\nE: %s", id, 2000+i, wantStr, p.Answer, p.Question, p.Explanation)
		}
		wrong := want + 1
		if wrong > probDraw {
			wrong = want - 1
		}
		if router.Grade(gt, p.Answer, strconv.Itoa(wrong)).Correct {
			t.Fatalf("%s seed=%d: grader accepted wrong count %d for answer %s", id, 2000+i, wrong, p.Answer)
		}
	}
	if len(seenCounts) < 4 {
		t.Fatalf("%s: low answer variety across %d draws: saw counts %v", id, draws, seenCounts)
	}
}

func TestAudit006W2CoreSpaceContinuity(t *testing.T) {
	truth := map[string]bool{
		"A_n increasing to A implies P(A_n) tends to P(A)":                                                          true,
		"A_n decreasing to A implies P(A_n) tends to P(A)":                                                          true,
		"Continuity from below follows from countable additivity":                                                   true,
		"Continuity from above holds for every probability measure without an extra finiteness hypothesis":          true,
		"P(liminf A_n) <= liminf P(A_n)":                                                                            true,
		"P(union of A_n) = limit of P(union up to n)":                                                               true,
		"Finite additivity plus continuity gives countable additivity":                                              true,
		"P(intersection of A_n) = limit of P(intersection up to n)":                                                 true,
		"Continuity from above can fail for a probability measure when the starting event has infinite probability": false,
		"P(A_n) tending to P(A) forces A_n to increase to A":                                                        false,
		"P(limsup A_n) = limsup P(A_n) always":                                                                      false,
		"P(liminf A_n) >= liminf P(A_n) always":                                                                     false,
		"Continuity from below requires a finite measure space":                                                     false,
		"P(union of A_n) = limsup P(A_n) always":                                                                    false,
		"Continuity of a probability measure implies independence":                                                  false,
		"A decreasing sequence always has P(A_n) tending to P(empty set)":                                           false,
	}
	forbidden := []string{
		"Continuity from above needs P(A_1) finite",
		"Otherwise both sides can be infinite",
		"Continuity from above holds without any finiteness hypothesis",
		"The sets need finite measure at some stage",
	}
	audit006W2CheckCountingPool(t, "prob.space.continuity", truth, forbidden, 120)
}

func TestAudit006W2CoreConvolutionPairs(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.rv.convolution"])
	reQ := regexp.MustCompile(`integers 1 through (\d+)\. The sum X \+ Y takes the value (\d+) in how many ordered pairs\?`)
	rePair := regexp.MustCompile(`\((\d+),(\d+)\)`)
	checked := 0
	for i := 0; i < 600; i++ {
		p := audit006W2Generate(t, reg, "prob.rv.convolution", 1, int64(2100+i))
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			continue
		}
		checked++
		bound, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse bound: %v", err)
		}
		target, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("parse target: %v", err)
		}
		if strings.Contains(p.Explanation, "(2,0)") || strings.Contains(p.Explanation, "1 pairs") {
			t.Fatalf("seed=%d: invalid explanation %q for Q=%q", 2100+i, p.Explanation, p.Question)
		}
		for _, pm := range rePair.FindAllStringSubmatch(p.Explanation, -1) {
			x, errX := strconv.Atoi(pm[1])
			y, errY := strconv.Atoi(pm[2])
			if errX != nil || errY != nil {
				t.Fatalf("parse pair %v: %v %v", pm, errX, errY)
			}
			if x < 1 || x > bound || y < 1 || y > bound || x+y != target {
				t.Fatalf("seed=%d: out-of-support or wrong-sum pair (%d,%d) for bound=%d target=%d\nE: %s", 2100+i, x, y, bound, target, p.Explanation)
			}
		}
		want := 0
		for x := 1; x <= bound; x++ {
			for y := 1; y <= bound; y++ {
				if x+y == target {
					want++
				}
			}
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s) for %q", 2100+i, want, p.Answer, p.Question)
		}
	}
	if checked < 80 {
		t.Fatalf("expected at least 80 uniform-sum KP1 draws, got %d", checked)
	}
}

func TestAudit006W2CoreGaussianBackwardConditional(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.process.gaussian"])
	re := regexp.MustCompile(`s=(\d+) and t=(\d+), E\[B_s\|B_t\] equals \(s/t\) B_t`)
	for i := 0; i < 120; i++ {
		p := audit006W2Generate(t, reg, "prob.process.gaussian", 3, int64(2200+i))
		if strings.Contains(p.Question, "E[B_t|B_s]") {
			t.Fatalf("seed=%d: false forward conditional premise in %q", 2200+i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing backward conditional E[B_s|B_t] = (s/t) B_t: %q", 2200+i, p.Question)
		}
		s, errS := strconv.Atoi(m[1])
		tt, errT := strconv.Atoi(m[2])
		if errS != nil || errT != nil {
			t.Fatalf("parse s,t: %v %v", errS, errT)
		}
		if s >= tt {
			t.Fatalf("seed=%d: expected s < t, got s=%d t=%d", 2200+i, s, tt)
		}
		if !strings.Contains(p.Explanation, "E[B_s|B_t]") {
			t.Fatalf("seed=%d: explanation should match backward conditional expectation: %q", 2200+i, p.Explanation)
		}
		// Independent derivation: for standard Brownian motion with s < t,
		// Cov(B_s, B_t) = min(s, t) = s and Var(B_t) = t, so t * (Cov/Var) = s.
		cov := s
		if tt < cov {
			cov = tt
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(cov)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s) for %q", 2200+i, cov, p.Answer, p.Question)
		}
	}
}

func TestAudit006W2CoreGeometricConvention(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.dist.geometric"])
	reKP1 := regexp.MustCompile(`success probability ([0-9.]+)\. What is P\(X = (\d+)\)\?`)
	reKP2 := regexp.MustCompile(`success probability ([0-9.]+)\. What is its mean\?`)
	for i := 0; i < 60; i++ {
		p1 := audit006W2Generate(t, reg, "prob.dist.geometric", 1, int64(2300+i))
		if !strings.Contains(p1.Question, "counting trials up to and including the first success, with support {1, 2, ...}") {
			t.Fatalf("kp1 seed=%d: missing 1-based geometric convention: %q", 2300+i, p1.Question)
		}
		m1 := reKP1.FindStringSubmatch(p1.Question)
		if m1 == nil {
			t.Fatalf("kp1 seed=%d: unparsed prompt %q", 2300+i, p1.Question)
		}
		prob, errP := strconv.ParseFloat(m1[1], 64)
		k, errK := strconv.Atoi(m1[2])
		if errP != nil || errK != nil {
			t.Fatalf("parse kp1: %v %v", errP, errK)
		}
		// Independent PMF via repeated multiplication of (1-p).
		want1 := prob
		for step := 1; step < k; step++ {
			want1 *= 1 - prob
		}
		if !router.Grade(gt, p1.Answer, fmt.Sprintf("%.4f", want1)).Correct {
			t.Fatalf("kp1 seed=%d: grader rejected %.4f (answer=%s) for %q", 2300+i, want1, p1.Answer, p1.Question)
		}

		p2 := audit006W2Generate(t, reg, "prob.dist.geometric", 2, int64(2400+i))
		if !strings.Contains(p2.Question, "counting trials up to and including the first success, with support {1, 2, ...}") {
			t.Fatalf("kp2 seed=%d: missing 1-based geometric convention: %q", 2400+i, p2.Question)
		}
		m2 := reKP2.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 seed=%d: unparsed prompt %q", 2400+i, p2.Question)
		}
		prob2, errP2 := strconv.ParseFloat(m2[1], 64)
		if errP2 != nil {
			t.Fatalf("parse kp2: %v", errP2)
		}
		want2 := 1.0 / prob2
		if !router.Grade(gt, p2.Answer, fmt.Sprintf("%.4f", want2)).Correct {
			t.Fatalf("kp2 seed=%d: grader rejected %.4f (answer=%s) for %q", 2400+i, want2, p2.Answer, p2.Question)
		}
		wrongZeroBased := (1.0 - prob2) / prob2
		if router.Grade(gt, p2.Answer, fmt.Sprintf("%.4f", wrongZeroBased)).Correct {
			t.Fatalf("kp2 seed=%d: grader accepted 0-based mean %.4f for 1-based answer %s", 2400+i, wrongZeroBased, p2.Answer)
		}
	}
}

func TestAudit006W2CorePGFGeometricAndPrecision(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.rv.pgf"])
	reBern := regexp.MustCompile(`Bernoulli variable with (?:success probability|p =) ([0-9.]+)`)
	reGeom := regexp.MustCompile(`geometric variable .* with (?:success probability|p =) ([0-9.]+)`)
	rePois := regexp.MustCompile(`Poisson variable with rate (\d+)`)
	const zeroBasedTag = "counting failures before the first success, with support {0, 1, ...}"

	geomKP1, geomKP2 := 0, 0
	for i := 0; i < 90; i++ {
		p1 := audit006W2Generate(t, reg, "prob.rv.pgf", 1, int64(2500+i))
		if strings.Contains(p1.Question, "geometric") {
			geomKP1++
			if !strings.Contains(p1.Question, zeroBasedTag) {
				t.Fatalf("kp1 seed=%d: missing 0-based geometric convention: %q", 2500+i, p1.Question)
			}
			m := reGeom.FindStringSubmatch(p1.Question)
			if m == nil {
				t.Fatalf("kp1 seed=%d: could not parse geometric p in %q", 2500+i, p1.Question)
			}
			if !router.Grade(gt, p1.Answer, m[1]).Correct {
				t.Fatalf("kp1 seed=%d: grader rejected P(X=0)=%s (answer=%s)", 2500+i, m[1], p1.Answer)
			}
		} else if m := reBern.FindStringSubmatch(p1.Question); m != nil {
			prob, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				t.Fatalf("parse bernoulli p: %v", err)
			}
			if !router.Grade(gt, p1.Answer, fmt.Sprintf("%.4f", 1-prob)).Correct {
				t.Fatalf("kp1 seed=%d: grader rejected Bernoulli P(X=0)=%.4f (answer=%s)", 2500+i, 1-prob, p1.Answer)
			}
		} else if m := rePois.FindStringSubmatch(p1.Question); m != nil {
			lam, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				t.Fatalf("parse poisson rate: %v", err)
			}
			if !router.Grade(gt, p1.Answer, fmt.Sprintf("%.4f", math.Exp(-lam))).Correct {
				t.Fatalf("kp1 seed=%d: grader rejected Poisson P(X=0)=%.4f (answer=%s)", 2500+i, math.Exp(-lam), p1.Answer)
			}
		} else {
			t.Fatalf("kp1 seed=%d: unrecognised prompt %q", 2500+i, p1.Question)
		}

		p2 := audit006W2Generate(t, reg, "prob.rv.pgf", 2, int64(2600+i))
		if dot := strings.IndexByte(p2.Answer, '.'); dot >= 0 && len(p2.Answer)-dot-1 > 4 {
			t.Fatalf("kp2 seed=%d: IEEE-754 float trap in answer %q\nQ: %s\nE: %s", 2600+i, p2.Answer, p2.Question, p2.Explanation)
		}
		if strings.Contains(p2.Question, "geometric") {
			geomKP2++
			if !strings.Contains(p2.Question, zeroBasedTag) {
				t.Fatalf("kp2 seed=%d: missing 0-based geometric convention: %q", 2600+i, p2.Question)
			}
			m := reGeom.FindStringSubmatch(p2.Question)
			if m == nil {
				t.Fatalf("kp2 seed=%d: could not parse geometric p in %q", 2600+i, p2.Question)
			}
			prob, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				t.Fatalf("parse geom p: %v", err)
			}
			want := (1 - prob) / prob
			if !router.Grade(gt, p2.Answer, fmt.Sprintf("%.4f", want)).Correct {
				t.Fatalf("kp2 seed=%d: grader rejected 4-decimal learner answer %.4f for %q (answer=%s)", 2600+i, want, p2.Question, p2.Answer)
			}
		} else if m := reBern.FindStringSubmatch(p2.Question); m != nil {
			if !router.Grade(gt, p2.Answer, m[1]).Correct {
				t.Fatalf("kp2 seed=%d: grader rejected Bernoulli mean %s (answer=%s)", 2600+i, m[1], p2.Answer)
			}
		} else if m := rePois.FindStringSubmatch(p2.Question); m != nil {
			if !router.Grade(gt, p2.Answer, m[1]).Correct {
				t.Fatalf("kp2 seed=%d: grader rejected Poisson mean %s (answer=%s)", 2600+i, m[1], p2.Answer)
			}
		} else {
			t.Fatalf("kp2 seed=%d: unrecognised prompt %q", 2600+i, p2.Question)
		}
	}
	if geomKP1 < 5 || geomKP2 < 10 {
		t.Fatalf("insufficient geometric coverage: kp1=%d kp2=%d", geomKP1, geomKP2)
	}
}

func TestAudit006W2CoreLindebergExactRatio(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.limit.lindeberg"])
	re := regexp.MustCompile(`total variance (\d+) and largest individual variance (\d+)`)
	for i := 0; i < 120; i++ {
		p := audit006W2Generate(t, reg, "prob.limit.lindeberg", 2, int64(2700+i))
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: unparsed prompt %q", 2700+i, p.Question)
		}
		total, errT := strconv.Atoi(m[1])
		mx, errM := strconv.Atoi(m[2])
		if errT != nil || errM != nil {
			t.Fatalf("parse total/max: %v %v", errT, errM)
		}
		if mx <= 0 || total%mx != 0 {
			t.Fatalf("seed=%d: non-exact ratio total=%d max=%d (answer=%s)\nQ: %s", 2700+i, total, mx, p.Answer, p.Question)
		}
		// Independent quotient by repeated subtraction.
		q := 0
		rem := total
		for rem > 0 {
			rem -= mx
			q++
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(q)).Correct {
			t.Fatalf("seed=%d: grader rejected exact ratio %d (answer=%s) for %q", 2700+i, q, p.Answer, p.Question)
		}
	}
}

func TestAudit006W2CoreBayesRiskUniqueAction(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.decision.bayes_risk"])
	re := regexp.MustCompile(`scaled risks (\d+) and (\d+)`)
	seen1, seen2 := 0, 0
	for i := 0; i < 180; i++ {
		p := audit006W2Generate(t, reg, "prob.decision.bayes_risk", 3, int64(2800+i))
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: unparsed prompt %q", 2800+i, p.Question)
		}
		r1, err1 := strconv.Atoi(m[1])
		r2, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil {
			t.Fatalf("parse risks: %v %v", err1, err2)
		}
		if r1 == r2 {
			t.Fatalf("seed=%d: tied Bayes risks r1=%d r2=%d (answer=%s)\nQ: %s", 2800+i, r1, r2, p.Answer, p.Question)
		}
		want, other := "1", "2"
		if r2 < r1 {
			want, other = "2", "1"
			seen2++
		} else {
			seen1++
		}
		if !router.Grade(gt, p.Answer, want).Correct {
			t.Fatalf("seed=%d: grader rejected action %s for risks (%d,%d) (answer=%s)", 2800+i, want, r1, r2, p.Answer)
		}
		if router.Grade(gt, p.Answer, other).Correct {
			t.Fatalf("seed=%d: grader accepted suboptimal action %s for risks (%d,%d)", 2800+i, other, r1, r2)
		}
	}
	if seen1 == 0 || seen2 == 0 {
		t.Fatalf("expected both actions to appear, got action1=%d action2=%d", seen1, seen2)
	}
}

func TestAudit006W2CoreChfContinuity(t *testing.T) {
	truth := map[string]bool{
		"If characteristic functions converge pointwise to a function continuous at 0 then the laws converge weakly":      true,
		"Weak convergence of laws implies pointwise convergence of characteristic functions":                              true,
		"The limit function must be continuous at 0 for the theorem to apply":                                             true,
		"A pointwise limit of characteristic functions that is continuous at 0 is itself a characteristic function":       true,
		"The continuity theorem is used to prove the central limit theorem":                                               true,
		"Pointwise convergence of characteristic functions is enough even if the limit is discontinuous at 0":             false,
		"The continuity theorem requires the distributions to have densities":                                             false,
		"The theorem gives a one-to-one correspondence between laws and characteristic functions":                         true,
		"Convergence of characteristic functions at a single point implies weak convergence":                              false,
		"The theorem is a special case of Prokhorov's theorem":                                                            true,
		"The continuity theorem says convergence in probability is equivalent to convergence of characteristic functions": false,
		"If the limit characteristic function is continuous at 0 then the sequence is tight":                              true,
		"The theorem can fail if the limiting function is not continuous at 0":                                            true,
		"The continuity theorem requires finite means":                                                                    false,
		"The characteristic function of the limit is the pointwise limit of the characteristic functions":                 true,
		"Weak convergence is equivalent to pointwise convergence of characteristic functions to a limit continuous at 0":  true,
	}
	forbidden := []string{
		"Weak convergence and pointwise convergence of characteristic functions are equivalent",
	}
	audit006W2CheckCountingPool(t, "prob.chf.continuity", truth, forbidden, 120)
}

func TestAudit006W2CoreChfIndependence(t *testing.T) {
	truth := map[string]bool{
		"For independent X and Y, phi_{X+Y} = phi_X phi_Y":                                                                      true,
		"For iid variables, the characteristic function of the sum is phi^n":                                                    true,
		"The characteristic function of a sum is always the product of the characteristic functions":                            false,
		"The characteristic function of a normal variable is e^{i mu t - sigma^2 t^2/2}":                                        true,
		"The characteristic function of a Poisson variable is exp(lambda (e^{it} - 1))":                                         true,
		"The characteristic function of a sum of independent normals is normal":                                                 true,
		"Convolution of densities corresponds to multiplication of characteristic functions":                                    true,
		"The characteristic function of X + c is e^{ict} phi_X(t)":                                                              true,
		"The characteristic function of -X is the complex conjugate of phi_X":                                                   true,
		"The product of two characteristic functions need not be a characteristic function":                                     false,
		"The characteristic function of a sum of independent Cauchy variables is the product of their characteristic functions": true,
		"The characteristic function of a sum is the sum of the characteristic functions":                                       false,
		"If X and Y are independent then phi_{X-Y} = phi_X conjugate(phi_Y)":                                                    true,
		"For iid variables with characteristic function phi, the characteristic function of their sample average is phi(t/n)^n": true,
		"Independence is irrelevant for characteristic functions of sums":                                                       false,
		"The characteristic function of a sum of independent indicators is a product of Bernoulli factors":                      true,
	}
	forbidden := []string{
		"The characteristic function of a Cauchy sum is the product of the factors",
		"The characteristic function of an average is phi(t/n)^n",
	}
	audit006W2CheckCountingPool(t, "prob.chf.independence", truth, forbidden, 120)
}

func TestAudit006W2CoreLocalCLTIndependence(t *testing.T) {
	reg, router, types := audit006W2Setup(t)
	gt := grader.GradingType(types["prob.limit.local_clt"])
	re := regexp.MustCompile(`For (\d+) independent lattice variables? each of variance (\d+), what is the variance of their sum\?`)
	for i := 0; i < 120; i++ {
		p := audit006W2Generate(t, reg, "prob.limit.local_clt", 2, int64(2900+i))
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d: prompt missing independence hypothesis: %q", 2900+i, p.Question)
		}
		n, errN := strconv.Atoi(m[1])
		v, errV := strconv.Atoi(m[2])
		if errN != nil || errV != nil {
			t.Fatalf("parse n,v: %v %v", errN, errV)
		}
		// Independent sum of n identical variances.
		want := 0
		for k := 0; k < n; k++ {
			want += v
		}
		if !router.Grade(gt, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("seed=%d: grader rejected %d (answer=%s) for %q", 2900+i, want, p.Answer, p.Question)
		}
	}
}
