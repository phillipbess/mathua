package probability

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func tier1aRegistryAndRouter(t *testing.T) (*generator.Registry, *grader.Router) {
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

func tier1aParseInt(t *testing.T, s, label string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse %s %q: %v", label, s, err)
	}
	return v
}

func tier1aParseCountingItems(t *testing.T, q string) []string {
	t.Helper()
	re := regexp.MustCompile(`\([a-h]\) `)
	locs := re.FindAllStringIndex(q, -1)
	if len(locs) != 8 {
		t.Fatalf("expected 8 labeled statements in %q, got %d", q, len(locs))
	}
	items := make([]string, 8)
	for i := 0; i < 8; i++ {
		start := locs[i][1]
		end := len(q)
		if i+1 < 8 {
			end = locs[i+1][0]
		} else if idx := strings.Index(q[start:], " (enter a number)"); idx >= 0 {
			end = start + idx
		}
		items[i] = strings.TrimSpace(q[start:end])
	}
	return items
}

type tier1aCountingSpec struct {
	targetStmt  string
	targetTruth bool
	truth       map[string]bool
}

var tier1aCountingSpecs = map[string]tier1aCountingSpec{
	"prob.conv.almost_sure": {
		targetStmt:  "The set where a sequence fails to converge can have positive probability",
		targetTruth: false,
		truth: map[string]bool{
			"X_n converges to X almost surely when P(X_n tends to X) = 1":                    true,
			"Almost-sure convergence implies convergence in probability":                     true,
			"Convergence in probability implies almost-sure convergence along a subsequence": true,
			"If the sum of P(|X_n - X| > eps) is finite then X_n converges almost surely":    true,
			"Almost-sure limits are unique up to null sets":                                  true,
			"Almost-sure convergence is preserved by continuous maps":                        true,
			"Convergence in probability implies almost-sure convergence":                     false,
			"Almost-sure convergence implies convergence in mean":                            false,
			"Almost-sure convergence implies convergence of expectations":                    false,
			"Almost-sure convergence is equivalent to convergence in distribution":           false,
			"If X_n converges almost surely then every subsequence does":                     true,
			"Almost-sure convergence requires independence of the variables":                 false,
			"A sequence that converges almost surely must be bounded":                        false,
			"The set where a sequence fails to converge can have positive probability":       false,
			"Almost-sure convergence is metrised by convergence in probability":              false,
			"If X_n converges almost surely to X then X_n - X converges almost surely to 0":  true,
		},
	},
	"prob.joint.rv_independence": {
		targetStmt:  "P(X = Y) = 0 for every pair of independent continuous variables",
		targetTruth: true,
		truth: map[string]bool{
			"X and Y are independent exactly when P(X in A, Y in B) = P(X in A) P(Y in B) for all Borel A and B": true,
			"Independent random variables with a joint density have a density that factorises":                   true,
			"Independent random variables are uncorrelated":                                                      true,
			"Zero covariance implies independence":                                                               false,
			"Functions of independent random variables are independent":                                          true,
			"A sum of independent normal variables is normal":                                                    true,
			"The indicators of independent events are independent random variables":                              true,
			"Independent Bernoulli variables have P(X = 1, Y = 1) = p q":                                         true,
			"Pairwise independence of three variables implies mutual independence":                               false,
			"Independence is preserved by taking limits in distribution":                                         false,
			"P(X = Y) = 0 for every pair of independent continuous variables":                                    true,
			"Independent variables must have zero means":                                                         false,
			"Independent variables must be identically distributed":                                              false,
			"A constant is independent of every random variable":                                                 true,
			"E[XY] = E[X]E[Y] always implies independence":                                                       false,
			"The joint CDF of independent variables is the product of the marginal CDFs":                         true,
		},
	},
	"prob.process.martingale": {
		targetStmt:  "Every martingale is a submartingale",
		targetTruth: true,
		truth: map[string]bool{
			"A martingale satisfies E[X_{n+1} | F_n] = X_n":                        true,
			"A martingale models a fair game":                                      true,
			"A submartingale satisfies E[X_{n+1} | F_n] >= X_n":                    true,
			"A supermartingale satisfies E[X_{n+1} | F_n] <= X_n":                  true,
			"Every martingale is a submartingale":                                  true,
			"Optional stopping holds for every martingale and every stopping time": false,
			"A martingale has constant expectation":                                true,
			"A martingale must be a sequence of independent variables":             false,
			"Sums of independent mean-zero variables form a martingale":            true,
			"A martingale can be unbounded":                                        true,
			"Doob's martingale inequality bounds tail probabilities":               true,
			"Every martingale converges almost surely":                             false,
			"A nonnegative martingale converges almost surely":                     true,
			"The martingale property is preserved under stopping":                  true,
			"A martingale difference sequence has conditional mean zero":           true,
			"A martingale must have finite state space":                            false,
		},
	},
	"prob.conv.borel_cantelli": {
		targetStmt:  "The second lemma applies to pairwise independent events in general",
		targetTruth: true,
		truth: map[string]bool{
			"If the sum of P(A_n) is finite then P(A_n infinitely often) = 0":                               true,
			"If the sum of P(A_n) diverges and the events are independent then P(A_n infinitely often) = 1": true,
			"The second lemma needs some independence or mixing hypothesis":                                 true,
			"The first lemma requires independence":                                                         false,
			"P(A_n infinitely often) is the probability of the limsup of the events":                        true,
			"A summable sequence of probabilities can still have infinitely many occurrences almost surely": false,
			"The lemmas are used to prove the strong law of large numbers":                                  true,
			"If P(A_n) = 1/n then the sum diverges":                                                         true,
			"For independent events with P(A_n) = 1/n, infinitely many occur almost surely":                 true,
			"The first lemma gives an upper bound on the expected number of occurrences":                    true,
			"The lemmas require the events to be disjoint":                                                  false,
			"If the sum of P(A_n) converges then only finitely many A_n occur":                              true,
			"The second lemma applies to pairwise independent events in general":                            true,
			"Borel-Cantelli can show that a sequence converges almost surely":                               true,
			"The first lemma says the events cannot occur infinitely often with positive probability":       true,
			"Divergence of the sum of probabilities always implies infinitely many occurrences":             false,
		},
	},
	"prob.conv.in_distribution": {
		targetStmt:  "Convergence of characteristic functions pointwise implies convergence in distribution",
		targetTruth: false,
		truth: map[string]bool{
			"X_n converges in distribution to X when F_n(x) tends to F(x) at every continuity point of F":     true,
			"The portmanteau theorem characterises convergence in distribution by weak convergence of laws":   true,
			"Convergence in distribution to a constant implies convergence in probability":                    true,
			"Convergence in distribution is preserved by continuous maps":                                     true,
			"Slutsky's theorem combines distribution and probability limits":                                  true,
			"Convergence in distribution always implies convergence in probability":                           false,
			"Convergence in distribution implies convergence of densities":                                    false,
			"Convergence of characteristic functions pointwise implies convergence in distribution":           false,
			"The central limit theorem is a statement about convergence in distribution":                      true,
			"Convergence in distribution implies convergence of means":                                        false,
			"A sequence of point masses at 1/n converges in distribution to a point mass at 0":                true,
			"Convergence in distribution is unaffected by changing finitely many terms":                       true,
			"Every tight sequence has a distributionally convergent subsequence":                              true,
			"Convergence in distribution requires all moments to converge":                                    false,
			"Convergence in distribution is equivalent to convergence of all bounded continuous expectations": true,
			"A sequence converging in distribution must converge almost surely":                               false,
		},
	},
}

func TestProbTier1ACountingLimitVerdicts(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	tables := tier1aCountingSpecs
	concepts := []string{
		"prob.conv.almost_sure",
		"prob.joint.rv_independence",
		"prob.process.martingale",
		"prob.conv.borel_cantelli",
		"prob.conv.in_distribution",
	}
	for _, id := range concepts {
		spec := tables[id]
		t.Run(id, func(t *testing.T) {
			targetHits := 0
			for i := 0; i < 120; i++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{
					Difficulty: 0.5,
					KPOrdinal:  (i % 3) + 1,
					Seed:       int64(1000 + i),
				})
				if err != nil {
					t.Fatalf("generate %s: %v", id, err)
				}
				items := tier1aParseCountingItems(t, p.Question)
				wantCount := 0
				hasTarget := false
				for _, item := range items {
					truthVal, ok := spec.truth[item]
					if !ok {
						t.Fatalf("%s: unknown statement %q", id, item)
					}
					if truthVal {
						wantCount++
					}
					if item == spec.targetStmt {
						hasTarget = true
					}
				}
				wantStr := strconv.Itoa(wantCount)
				if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
					t.Fatalf("%s draw %d: graded %q, independent truth count is %s\nQ: %s\nE: %s", id, i, p.Answer, wantStr, p.Question, p.Explanation)
				}
				wrongStr := strconv.Itoa(wantCount + 1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
					t.Fatalf("%s draw %d: wrong count %s graded correct against %q", id, i, wrongStr, p.Answer)
				}
				if hasTarget {
					targetHits++
					wantTag := fmt.Sprintf("%s: %t, ", spec.targetStmt, spec.targetTruth)
					if !strings.Contains(p.Explanation, wantTag) {
						t.Fatalf("%s draw %d: explanation missing %q\nE: %s", id, i, wantTag, p.Explanation)
					}
					if targetHits == 1 {
						t.Logf("receipt %s draw=%d A=%q want=%s tag=%q", id, i, p.Answer, wantStr, wantTag)
					}
				}
			}
			if targetHits == 0 {
				t.Fatalf("%s: target statement never appeared in 120 draws", id)
			}
		})
	}
}

func TestProbTier1ARecurrenceKP3TwoStepReturn(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`P\(1,1\) = 0\.([0-9]) and P\(2,1\) = 0\.([0-9])`)
	eRe := regexp.MustCompile(`= ([0-9.]+) \* ([0-9.]+) \+ ([0-9.]+) \* ([0-9.]+) = ([0-9.]+)\.`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.process.recurrence", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate recurrence: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse question: %q", p.Question)
		}
		a10 := tier1aParseInt(t, m[1], "a10")
		b10 := tier1aParseInt(t, m[2], "b10")
		wantHundredths := a10*a10 + (10-a10)*b10
		wantStr := fmt.Sprintf("%.4f", float64(wantHundredths)/100.0)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (a=0.%d, b=0.%d): graded %q, want %s\nQ: %s\nE: %s", i, a10, b10, p.Answer, wantStr, p.Question, p.Explanation)
		}
		if b10 != 5 {
			buggyHundredths := a10*a10 + (10-a10)*(10-b10)
			buggyStr := fmt.Sprintf("%.4f", float64(buggyHundredths)/100.0)
			if res := router.Grade(grader.GradingNumeric, p.Answer, buggyStr); res.Correct {
				t.Fatalf("draw %d: old buggy answer %s still accepted against %q", i, buggyStr, p.Answer)
			}
		}
		em := eRe.FindStringSubmatch(p.Explanation)
		if em == nil {
			t.Fatalf("cannot parse explanation equation: %q", p.Explanation)
		}
		if em[5] != wantStr {
			t.Fatalf("explanation equation RHS %q != %s\nE: %s", em[5], wantStr, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt recurrence draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestProbTier1AMultivariateTransformKP1Nonsingular(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`\[\[(\d+), (\d+)\], \[(\d+), (\d+)\]\]`)
	eRe := regexp.MustCompile(`The determinant is (\d+) \* (\d+) - (\d+) \* (\d+) = (-?\d+), whose absolute value is (\d+)\.`)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("prob.rv.multivariate_transform", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate multivariate_transform: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse matrix from %q", p.Question)
		}
		a := tier1aParseInt(t, m[1], "a")
		b := tier1aParseInt(t, m[2], "b")
		c := tier1aParseInt(t, m[3], "c")
		d := tier1aParseInt(t, m[4], "d")
		det := a*d - b*c
		if det == 0 {
			t.Fatalf("draw %d emitted singular matrix [[%d,%d],[%d,%d]] with answer %q\nE: %s", i, a, b, c, d, p.Answer, p.Explanation)
		}
		absDet := det
		if absDet < 0 {
			absDet = -absDet
		}
		wantStr := strconv.Itoa(absDet)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d: matrix [[%d,%d],[%d,%d]] graded %q, want %s", i, a, b, c, d, p.Answer, wantStr)
		}
		em := eRe.FindStringSubmatch(p.Explanation)
		if em == nil {
			t.Fatalf("cannot parse explanation: %q", p.Explanation)
		}
		if tier1aParseInt(t, em[5], "det") != det || tier1aParseInt(t, em[6], "absDet") != absDet {
			t.Fatalf("explanation determinant mismatch in %q for det=%d", p.Explanation, det)
		}
		if i == 0 {
			t.Logf("receipt multivariate_transform draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestProbTier1AHoeffdingKP2Exponent(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`For n=(\d+) and eps=1/2`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.conc.hoeffding", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate hoeffding: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse question: %q", p.Question)
		}
		n := tier1aParseInt(t, m[1], "n")
		// Independent calculation: 2 * (2n) * (1/2)^2 = n.
		want := big.NewRat(2*int64(2*n), 4)
		if !want.IsInt() {
			t.Fatalf("expected integer exponent for n=%d, got %s", n, want.RatString())
		}
		wantStr := want.Num().String()
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (n=%d): graded %q, want %s\nQ: %s\nE: %s", i, n, p.Answer, wantStr, p.Question, p.Explanation)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(2*n)); res.Correct {
			t.Fatalf("draw %d (n=%d): old doubled answer %d accepted", i, n, 2*n)
		}
		if i == 0 {
			t.Logf("receipt hoeffding draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestProbTier1AQueueExactIntegers(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`arrival rate (\d+) and service rate (\d+)`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("prob.process.queue", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(1000 + kp*200 + i),
			})
			if err != nil {
				t.Fatalf("generate queue kp%d: %v", kp, err)
			}
			m := qRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("cannot parse question: %q", p.Question)
			}
			lam := int64(tier1aParseInt(t, m[1], "lambda"))
			mu := int64(tier1aParseInt(t, m[2], "mu"))
			if lam <= 0 || lam >= mu {
				t.Fatalf("unstable queue rates lambda=%d mu=%d", lam, mu)
			}
			rho := big.NewRat(lam, mu)
			var want *big.Rat
			switch kp {
			case 1:
				want = new(big.Rat).Mul(big.NewRat(100, 1), rho)
			case 2:
				oneMinusRho := new(big.Rat).Sub(big.NewRat(1, 1), rho)
				want = new(big.Rat).Mul(big.NewRat(100, 1), oneMinusRho)
			default:
				oneMinusRho := new(big.Rat).Sub(big.NewRat(1, 1), rho)
				want = new(big.Rat).Quo(rho, oneMinusRho)
			}
			if !want.IsInt() {
				t.Fatalf("kp%d draw %d (lambda=%d, mu=%d): true value %s is non-integer, graded %q", kp, i, lam, mu, want.RatString(), p.Answer)
			}
			wantStr := want.Num().String()
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d draw %d (lambda=%d, mu=%d): graded %q, want %s", kp, i, lam, mu, p.Answer, wantStr)
			}
			if i == 0 {
				t.Logf("receipt queue kp=%d draw=0 A=%q Q=%q", kp, p.Answer, p.Question)
			}
		}
	}
}

func TestProbTier1AKLPowerOfTwo(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`uniform distribution on (\d+) outcomes`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.info.kl", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate kl: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse question: %q", p.Question)
		}
		n := tier1aParseInt(t, m[1], "n")
		if n < 2 || (n&(n-1)) != 0 {
			t.Fatalf("draw %d: n=%d is not an exact power of two; graded %q vs true log2(%d)=%.4f", i, n, p.Answer, n, math.Log2(float64(n)))
		}
		k := 0
		for pow := 1; pow < n; pow *= 2 {
			k++
		}
		wantStr := strconv.Itoa(k)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (n=%d): graded %q, want %s", i, n, p.Answer, wantStr)
		}
		if i == 0 {
			t.Logf("receipt kl draw=0 A=%q Q=%q", p.Answer, p.Question)
		}
	}
}

func TestProbTier1AItoKP3Coefficient(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`(?:X_t = |process )(\d+) B_t`)
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("prob.process.ito", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("generate ito: %v", err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse c from %q", p.Question)
		}
		c := tier1aParseInt(t, m[1], "c")
		want := 2 * c * c
		wantStr := strconv.Itoa(want)
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("draw %d (c=%d): graded %q, want %s\nQ: %s\nE: %s", i, c, p.Answer, wantStr, p.Question, p.Explanation)
		}
		if c >= 2 {
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(2*c)); res.Correct {
				t.Fatalf("draw %d (c=%d): old buggy 2c=%d accepted", i, c, 2*c)
			}
		}
		if strings.Contains(p.Explanation, "coefficient 2c") {
			t.Fatalf("draw %d: explanation still states false 2c claim: %q", i, p.Explanation)
		}
		if i == 0 {
			t.Logf("receipt ito draw=0 A=%q Q=%q E=%q", p.Answer, p.Question, p.Explanation)
		}
	}
}

func TestProbTier1ABernsteinExactFormula(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`sigma\^2 = (\d+)/(\d+), bound M = (\d+) and eps = (\d+)/(\d+)`)
	doubleRe := regexp.MustCompile(`doubled to (\d+)/(\d+)`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("prob.conc.bernstein", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(1000 + kp*200 + i),
			})
			if err != nil {
				t.Fatalf("generate bernstein kp%d: %v", kp, err)
			}
			m := qRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d draw %d: prompt missing explicit sigma^2, M and eps: %q", kp, i, p.Question)
			}
			sigma2 := big.NewRat(int64(tier1aParseInt(t, m[1], "vnum")), int64(tier1aParseInt(t, m[2], "vden")))
			boundM := big.NewRat(int64(tier1aParseInt(t, m[3], "M")), 1)
			eps := big.NewRat(int64(tier1aParseInt(t, m[4], "enum")), int64(tier1aParseInt(t, m[5], "eden")))
			if kp == 3 {
				dm := doubleRe.FindStringSubmatch(p.Question)
				if dm == nil {
					t.Fatalf("kp3 draw %d: missing doubled variance in %q", i, p.Question)
				}
				doubled := big.NewRat(int64(tier1aParseInt(t, dm[1], "dnum")), int64(tier1aParseInt(t, dm[2], "dden")))
				if doubled.Cmp(new(big.Rat).Mul(big.NewRat(2, 1), sigma2)) != 0 {
					t.Fatalf("kp3 draw %d: doubled variance %s != 2*%s", i, doubled.RatString(), sigma2.RatString())
				}
				sigma2 = doubled
			}
			// Independent Bernstein denominator: D = 2*sigma^2 + (2/3)*M*eps.
			term1 := new(big.Rat).Mul(big.NewRat(2, 1), sigma2)
			term2 := new(big.Rat).Mul(big.NewRat(2, 3), new(big.Rat).Mul(boundM, eps))
			denomD := new(big.Rat).Add(term1, term2)
			scale := int64(6)
			if kp == 1 {
				scale = 12
			}
			want := new(big.Rat).Mul(big.NewRat(scale, 1), denomD)
			if !want.IsInt() {
				t.Fatalf("kp%d draw %d: scaled denominator %s is not integer", kp, i, want.RatString())
			}
			wantStr := want.Num().String()
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d draw %d: graded %q, want %s\nQ: %s\nE: %s", kp, i, p.Answer, wantStr, p.Question, p.Explanation)
			}
			if i == 0 {
				t.Logf("receipt bernstein kp=%d draw=0 A=%q Q=%q E=%q", kp, p.Answer, p.Question, p.Explanation)
			}
		}
	}
}

func TestProbTier1ABayesPredictivePriorAndUnreduced(t *testing.T) {
	reg, router := tier1aRegistryAndRouter(t)
	qRe := regexp.MustCompile(`A Beta\((\d+),(\d+)\) prior sees (\d+) success(?:es)? and (\d+) failure(?:s)?`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("prob.bayes.predictive", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(1000 + kp*200 + i),
			})
			if err != nil {
				t.Fatalf("generate predictive kp%d: %v", kp, err)
			}
			if strings.Contains(p.Question, "Beta(") && strings.Contains(p.Question, ") posterior") {
				t.Fatalf("kp%d draw %d: question mislabels Beta prior as posterior: %q", kp, i, p.Question)
			}
			if !strings.Contains(strings.ToLower(p.Question), "unreduced") {
				t.Fatalf("kp%d draw %d: question omits unreduced specification: %q", kp, i, p.Question)
			}
			m := qRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d draw %d: cannot parse prior and counts from %q", kp, i, p.Question)
			}
			a := tier1aParseInt(t, m[1], "a")
			b := tier1aParseInt(t, m[2], "b")
			s := tier1aParseInt(t, m[3], "s")
			fail := tier1aParseInt(t, m[4], "fail")
			postA := a + s
			postB := b + fail
			postTotal := postA + postB
			want := postA
			if kp == 2 {
				want = postTotal
			} else if kp == 3 {
				want = postB
			}
			wantStr := strconv.Itoa(want)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d draw %d: graded %q, want %s\nQ: %s\nE: %s", kp, i, p.Answer, wantStr, p.Question, p.Explanation)
			}
			postTag := fmt.Sprintf("Beta(%d,%d)", postA, postB)
			if !strings.Contains(p.Explanation, postTag) {
				t.Fatalf("kp%d draw %d: explanation missing %s: %q", kp, i, postTag, p.Explanation)
			}
			if i == 0 {
				t.Logf("receipt predictive kp=%d draw=0 A=%q Q=%q E=%q", kp, p.Answer, p.Question, p.Explanation)
			}
		}
	}
}
