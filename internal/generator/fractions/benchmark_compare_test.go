package fractions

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

func newBenchmarkTestEnv(t *testing.T) (*generator.Registry, *grader.Router) {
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

func ratAbs(r *big.Rat) *big.Rat {
	return new(big.Rat).Abs(r)
}

func ratDist(a, b *big.Rat) *big.Rat {
	return ratAbs(new(big.Rat).Sub(a, b))
}

// nearestBenchmarkCode returns 0 (for 0), 1 (for 1/2) or 2 (for 1) using exact
// rational distances. Returns -1 when two benchmarks tie for closest.
func nearestBenchmarkCode(v *big.Rat) int {
	benches := []*big.Rat{big.NewRat(0, 1), big.NewRat(1, 2), big.NewRat(1, 1)}
	bestIdx := 0
	bestDist := ratDist(v, benches[0])
	tied := false
	for i := 1; i < len(benches); i++ {
		d := ratDist(v, benches[i])
		cmp := d.Cmp(bestDist)
		if cmp < 0 {
			bestIdx = i
			bestDist = d
			tied = false
		} else if cmp == 0 {
			tied = true
		}
	}
	if tied {
		return -1
	}
	return bestIdx
}

// nearestSignedInt returns the unique nearest integer to v, or ok=false if v is
// an exact half-integer tie.
func nearestSignedInt(v *big.Rat) (int64, bool) {
	q := new(big.Int).Quo(v.Num(), v.Denom())
	lo := q.Int64()
	if v.Sign() < 0 && new(big.Rat).SetInt64(lo).Cmp(v) > 0 {
		lo--
	}
	hi := lo + 1
	dLo := ratDist(v, big.NewRat(lo, 1))
	dHi := ratDist(v, big.NewRat(hi, 1))
	cmp := dLo.Cmp(dHi)
	if cmp == 0 {
		return 0, false
	}
	if cmp < 0 {
		return lo, true
	}
	return hi, true
}

func ratFloorNonNeg(v *big.Rat) int64 {
	return new(big.Int).Quo(v.Num(), v.Denom()).Int64()
}

// longDivisionPeriod computes the exact repeating decimal cycle length of m/n
// by simulating schoolbook long division and tracking remainders.
func longDivisionPeriod(m, n int) int {
	rem := m % n
	if rem == 0 {
		return 0
	}
	seen := map[int]int{}
	step := 0
	for rem != 0 {
		if prev, ok := seen[rem]; ok {
			return step - prev
		}
		seen[rem] = step
		rem = (rem * 10) % n
		step++
	}
	return 0
}

func TestEstimateDiffMatchesExactRat(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	re := regexp.MustCompile(`difference (\d+)/(\d+) - (\d+)/(\d+)`)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.sub.estimate_diff", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				m := re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				a, _ := strconv.ParseInt(m[1], 10, 64)
				b, _ := strconv.ParseInt(m[2], 10, 64)
				c, _ := strconv.ParseInt(m[3], 10, 64)
				d, _ := strconv.ParseInt(m[4], 10, 64)
				diff := new(big.Rat).Sub(big.NewRat(a, b), big.NewRat(c, d))
				if diff.Sign() < 0 {
					t.Fatalf("seed=%d: negative difference %s in %q", seed, diff.RatString(), p.Question)
				}
				var want, wrong int
				switch kp {
				case 1:
					want = nearestBenchmarkCode(diff)
					if want < 0 {
						t.Fatalf("seed=%d: equidistant benchmark tie %s in %q", seed, diff.RatString(), p.Question)
					}
					wrong = (want + 1) % 3
				case 2:
					n, ok := nearestSignedInt(diff)
					if !ok {
						t.Fatalf("seed=%d: exact half-integer tie %s in %q", seed, diff.RatString(), p.Question)
					}
					want = int(n)
					wrong = 1 - want
				case 3:
					if diff.Cmp(big.NewRat(1, 2)) < 0 {
						want = 1
					}
					wrong = 1 - want
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact answer %d (stored %q)", seed, p.Question, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wrong)); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong answer %d (exact %d)", seed, p.Question, wrong, want)
				}
				if strings.Contains(p.Explanation, "[[") {
					t.Fatalf("seed=%d: leaked placeholder: %q", seed, p.Explanation)
				}
			}
		})
	}
}

func TestEstimateQuotientUsesNearestBenchmark(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	re := regexp.MustCompile(`(\d+)/(\d+) divided by (\d+)/(\d+)`)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.div.estimate_quotient", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				m := re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				a, _ := strconv.ParseInt(m[1], 10, 64)
				b, _ := strconv.ParseInt(m[2], 10, 64)
				c, _ := strconv.ParseInt(m[3], 10, 64)
				d, _ := strconv.ParseInt(m[4], 10, 64)
				q := new(big.Rat).Quo(big.NewRat(a, b), big.NewRat(c, d))
				var want, wrong int
				switch kp {
				case 1:
					n, ok := nearestSignedInt(q)
					if !ok {
						t.Fatalf("seed=%d: exact half-integer quotient %s in %q", seed, q.RatString(), p.Question)
					}
					want = int(n)
					wrong = want + 1
				case 2:
					if q.Cmp(big.NewRat(1, 1)) > 0 {
						want = 1
					}
					wrong = 1 - want
				case 3:
					want = nearestBenchmarkCode(q)
					if want < 0 {
						t.Fatalf("seed=%d: equidistant benchmark tie %s in %q", seed, q.RatString(), p.Question)
					}
					wrong = (want + 1) % 3
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact answer %d (stored %q)", seed, p.Question, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wrong)); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong answer %d (exact %d)", seed, p.Question, wrong, want)
				}
			}
		})
	}
}

func TestBenchmarkChoiceKP2MatchesExactRatDistances(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	re := regexp.MustCompile(`Which benchmark is (\d+)/(\d+) closest to`)
	for seed := int64(1); seed <= 120; seed++ {
		p, err := reg.GenerateContext("frac.equiv.benchmark_choice", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 2, Seed: seed,
		})
		if err != nil {
			t.Fatalf("seed=%d generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
		}
		n, _ := strconv.ParseInt(m[1], 10, 64)
		d, _ := strconv.ParseInt(m[2], 10, 64)
		v := big.NewRat(n, d)
		want := nearestBenchmarkCode(v)
		if want < 0 {
			t.Fatalf("seed=%d: equidistant tie %s in %q", seed, v.RatString(), p.Question)
		}
		wrong := (want + 1) % 3
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("seed=%d: %q rejected exact benchmark %d (stored %q)", seed, p.Question, want, p.Answer)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wrong)); res.Correct {
			t.Fatalf("seed=%d: %q accepted wrong benchmark %d (exact %d)", seed, p.Question, wrong, want)
		}
	}
}

func parseTwoMixed(q string) (w1, a, b, w2, c, d int64, ok bool) {
	re := regexp.MustCompile(`(\d+) (\d+)/(\d+).*?(\d+) (\d+)/(\d+)`)
	m := re.FindStringSubmatch(q)
	if m == nil {
		return 0, 0, 0, 0, 0, 0, false
	}
	w1, _ = strconv.ParseInt(m[1], 10, 64)
	a, _ = strconv.ParseInt(m[2], 10, 64)
	b, _ = strconv.ParseInt(m[3], 10, 64)
	w2, _ = strconv.ParseInt(m[4], 10, 64)
	c, _ = strconv.ParseInt(m[5], 10, 64)
	d, _ = strconv.ParseInt(m[6], 10, 64)
	return w1, a, b, w2, c, d, true
}

func TestMixedCompareWholeDistinctAndExactWholeUnits(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.mixed.compare_whole", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				w1, a, b, w2, c, d, ok := parseTwoMixed(p.Question)
				if !ok {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				v1 := new(big.Rat).Add(big.NewRat(w1, 1), big.NewRat(a, b))
				v2 := new(big.Rat).Add(big.NewRat(w2, 1), big.NewRat(c, d))
				var want, wrong int64
				switch kp {
				case 1:
					if w1 == w2 {
						t.Fatalf("seed=%d: equal whole parts %d == %d in %q", seed, w1, w2, p.Question)
					}
					want, wrong = 1, 2
					if w2 > w1 {
						want, wrong = 2, 1
					}
				case 2:
					if v1.Cmp(v2) == 0 {
						t.Fatalf("seed=%d: equal mixed numbers in %q", seed, p.Question)
					}
					want, wrong = 1, 2
					if v2.Cmp(v1) > 0 {
						want, wrong = 2, 1
					}
				case 3:
					want = ratFloorNonNeg(ratDist(v1, v2))
					wrong = want + 1
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.FormatInt(want, 10)); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact answer %d (stored %q)", seed, p.Question, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.FormatInt(wrong, 10)); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong answer %d (exact %d)", seed, p.Question, wrong, want)
				}
			}
		})
	}
}

func TestMixedWordCompareWholeKilometresMatchesExactRat(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.mixed.word_compare", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				w1, a, b, w2, c, d, ok := parseTwoMixed(p.Question)
				if !ok {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				v1 := new(big.Rat).Add(big.NewRat(w1, 1), big.NewRat(a, b))
				v2 := new(big.Rat).Add(big.NewRat(w2, 1), big.NewRat(c, d))
				var want, wrong int64
				if kp < 3 {
					if v1.Cmp(v2) == 0 {
						t.Fatalf("seed=%d: equal mixed numbers in %q", seed, p.Question)
					}
					want, wrong = 1, 2
					if v2.Cmp(v1) > 0 {
						want, wrong = 2, 1
					}
				} else {
					want = ratFloorNonNeg(ratDist(v1, v2))
					wrong = want + 1
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.FormatInt(want, 10)); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact answer %d (stored %q)", seed, p.Question, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.FormatInt(wrong, 10)); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong answer %d (exact %d)", seed, p.Question, wrong, want)
				}
			}
		})
	}
}

func TestOpsEstimateSignedDifferenceAndBenchmarkAgreement(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	re := regexp.MustCompile(`Estimate (\d+)/(\d+) (plus|minus) (\d+)/(\d+)`)
	benches := []*big.Rat{big.NewRat(0, 1), big.NewRat(1, 2), big.NewRat(1, 1)}
	for kp := 1; kp <= 2; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.ops.estimate", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				m := re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				a, _ := strconv.ParseInt(m[1], 10, 64)
				b, _ := strconv.ParseInt(m[2], 10, 64)
				c, _ := strconv.ParseInt(m[4], 10, 64)
				d, _ := strconv.ParseInt(m[5], 10, 64)
				f1, f2 := big.NewRat(a, b), big.NewRat(c, d)
				b1, b2 := nearestBenchmarkCode(f1), nearestBenchmarkCode(f2)
				if b1 < 0 || b2 < 0 {
					t.Fatalf("seed=%d: benchmark tie in operands of %q", seed, p.Question)
				}
				var exact, rounded *big.Rat
				if m[3] == "plus" {
					exact = new(big.Rat).Add(f1, f2)
					rounded = new(big.Rat).Add(benches[b1], benches[b2])
				} else {
					exact = new(big.Rat).Sub(f1, f2)
					rounded = new(big.Rat).Sub(benches[b1], benches[b2])
				}
				want, ok := nearestSignedInt(exact)
				if !ok {
					t.Fatalf("seed=%d: exact half-integer tie %s in %q", seed, exact.RatString(), p.Question)
				}
				if !rounded.IsInt() || rounded.Num().Int64() != want {
					t.Fatalf("seed=%d: benchmark estimate %s disagrees with exact nearest whole %d in %q",
						seed, rounded.RatString(), want, p.Question)
				}
				wantStr := strconv.FormatInt(want, 10)
				wrongStr := strconv.FormatInt(want+1, 10)
				if want < 0 {
					wrongStr = strconv.FormatInt(-want, 10)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact signed answer %s (stored %q)", seed, p.Question, wantStr, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong answer %s (exact %s)", seed, p.Question, wrongStr, wantStr)
				}
			}
		})
	}
}

func TestRepeatingDecimalPeriodMatchesLongDivision(t *testing.T) {
	reg, router := newBenchmarkTestEnv(t)
	re := regexp.MustCompile(`decimal for (\d+)/(\d+)\?`)
	for _, kp := range []int{1, 3} {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("frac.ops.repeating_decimal", generator.GeneratorContext{
					Difficulty: 0.5, KPOrdinal: kp, Seed: seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				m := re.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
				}
				num, _ := strconv.Atoi(m[1])
				den, _ := strconv.Atoi(m[2])
				want := longDivisionPeriod(num, den)
				if want == 0 {
					t.Fatalf("seed=%d: %d/%d terminates (period 0) in %q", seed, num, den, p.Question)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d: %q rejected exact long-division period %d (stored %q)", seed, p.Question, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
					t.Fatalf("seed=%d: %q accepted wrong period %d (exact %d)", seed, p.Question, want+1, want)
				}
			}
		})
	}
}
