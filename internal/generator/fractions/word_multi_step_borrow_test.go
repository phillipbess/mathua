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

func newTestFractionsEnv(t *testing.T) (*generator.Registry, *grader.Router) {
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

func wordMultiStepOracle(kp int, q string) (want, wrong *big.Rat, err error) {
	reKP1 := regexp.MustCompile(`A tank is filled 1/(\d+) of the way, then another 1/(\d+)\.`)
	reKP2 := regexp.MustCompile(`A student spends 1/(\d+) of her savings, then 1/(\d+) of what remains\.`)
	reKP3 := regexp.MustCompile(`A pipe fills 1/(\d+) of a pool, a drain empties 1/(\d+) of what is present`)
	switch kp {
	case 1:
		m := reKP1.FindStringSubmatch(q)
		if m == nil {
			return nil, nil, fmt.Errorf("unexpected kp1 question: %q", q)
		}
		a, _ := strconv.ParseInt(m[1], 10, 64)
		b, _ := strconv.ParseInt(m[2], 10, 64)
		filled := new(big.Rat).Add(big.NewRat(1, a), big.NewRat(1, b))
		return new(big.Rat).Sub(big.NewRat(1, 1), filled), nil, nil
	case 2:
		m := reKP2.FindStringSubmatch(q)
		if m == nil {
			return nil, nil, fmt.Errorf("unexpected kp2 question: %q", q)
		}
		a, _ := strconv.ParseInt(m[1], 10, 64)
		b, _ := strconv.ParseInt(m[2], 10, 64)
		rem1 := new(big.Rat).Sub(big.NewRat(1, 1), big.NewRat(1, a))
		rem2 := new(big.Rat).Sub(big.NewRat(1, 1), big.NewRat(1, b))
		return new(big.Rat).Mul(rem1, rem2), nil, nil
	default:
		m := reKP3.FindStringSubmatch(q)
		if m == nil {
			return nil, nil, fmt.Errorf("unexpected kp3 question: %q", q)
		}
		a, _ := strconv.ParseInt(m[1], 10, 64)
		b, _ := strconv.ParseInt(m[2], 10, 64)
		present := big.NewRat(1, a)
		drained := new(big.Rat).Mul(present, big.NewRat(1, b))
		rem := new(big.Rat).Sub(present, drained)
		// Previous bug copied KP2's (a-1)(b-1)/(a*b) formula.
		buggy := new(big.Rat).Mul(big.NewRat(a-1, a), big.NewRat(b-1, b))
		return rem, buggy, nil
	}
}

func TestWordMultiStepPoolRemainderMatchesExactRat(t *testing.T) {
	reg, router := newTestFractionsEnv(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 60; seed++ {
				p, err := reg.GenerateContext("frac.word.multi_step", generator.GeneratorContext{
					Difficulty: 0.5,
					KPOrdinal:  kp,
					Seed:       seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				want, wrong, err := wordMultiStepOracle(kp, p.Question)
				if err != nil {
					t.Fatalf("seed=%d: %v", seed, err)
				}
				wantStr := want.RatString()
				if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
					t.Fatalf("seed=%d: %q graded exact answer %s as wrong (stored %q)",
						seed, p.Question, wantStr, p.Answer)
				}
				if wrong != nil {
					wrongStr := wrong.RatString()
					if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
						t.Fatalf("seed=%d: %q accepted wrong KP2-formula value %s (exact %s)",
							seed, p.Question, wrongStr, wantStr)
					}
				}
				if !strings.Contains(p.Explanation, wantStr) {
					t.Fatalf("seed=%d: explanation %q does not state exact answer %s",
						seed, p.Explanation, wantStr)
				}
			}
		})
	}
}

func checkBorrowTwiceCase(t *testing.T, router *grader.Router, kp int, seed int64, p generator.Problem) {
	t.Helper()
	res := []*regexp.Regexp{
		regexp.MustCompile(`whole-number part of (\d+) (\d+)/(\d+) - (\d+) (\d+)/(\d+)\?`),
		regexp.MustCompile(`fractional part of (\d+) (\d+)/(\d+) - (\d+) (\d+)/(\d+) over the denominator (\d+)\?`),
		regexp.MustCompile(`If (\d+) (\d+)/(\d+) and (\d+) (\d+)/(\d+) were written over the common denominator (\d+),`),
	}
	m := res[kp-1].FindStringSubmatch(p.Question)
	if m == nil {
		t.Fatalf("seed=%d unexpected question: %q", seed, p.Question)
	}
	w1, _ := strconv.ParseInt(m[1], 10, 64)
	a, _ := strconv.ParseInt(m[2], 10, 64)
	b, _ := strconv.ParseInt(m[3], 10, 64)
	w2, _ := strconv.ParseInt(m[4], 10, 64)
	c, _ := strconv.ParseInt(m[5], 10, 64)
	d, _ := strconv.ParseInt(m[6], 10, 64)

	f1, f2 := big.NewRat(a, b), big.NewRat(c, d)
	if f1.Cmp(f2) >= 0 {
		t.Fatalf("seed=%d: %q does not require borrowing (%s >= %s)",
			seed, p.Question, f1.RatString(), f2.RatString())
	}
	diff := new(big.Rat).Sub(
		new(big.Rat).Add(big.NewRat(w1, 1), f1),
		new(big.Rat).Add(big.NewRat(w2, 1), f2),
	)
	if diff.Sign() <= 0 {
		t.Fatalf("seed=%d: non-positive difference %s for %q", seed, diff.RatString(), p.Question)
	}
	whole := new(big.Int).Quo(diff.Num(), diff.Denom())
	fracPart := new(big.Rat).Sub(diff, new(big.Rat).SetInt(whole))

	var want, wrong string
	switch kp {
	case 1:
		want = whole.String()
		wrong = strconv.FormatInt(whole.Int64()+1, 10)
	case 2:
		statedDen, _ := strconv.ParseInt(m[7], 10, 64)
		scaled := new(big.Rat).Mul(fracPart, big.NewRat(statedDen, 1))
		if !scaled.IsInt() {
			t.Fatalf("seed=%d: fractional part %s is not an integer over %d (%q)",
				seed, fracPart.RatString(), statedDen, p.Question)
		}
		want = scaled.Num().String()
		wrong = strconv.FormatInt(scaled.Num().Int64()+statedDen, 10)
	case 3:
		statedDen, _ := strconv.ParseInt(m[7], 10, 64)
		scaled := new(big.Rat).Mul(diff, big.NewRat(statedDen, 1))
		if !scaled.IsInt() {
			t.Fatalf("seed=%d: difference %s is not an integer over %d (%q)",
				seed, diff.RatString(), statedDen, p.Question)
		}
		want = scaled.Num().String()
		wrong = strconv.FormatInt(scaled.Num().Int64()+statedDen, 10)
	}

	if r := router.Grade(grader.GradingNumeric, p.Answer, want); !r.Correct {
		t.Fatalf("seed=%d: %q graded exact answer %s as wrong (stored %q)",
			seed, p.Question, want, p.Answer)
	}
	if r := router.Grade(grader.GradingNumeric, p.Answer, wrong); r.Correct {
		t.Fatalf("seed=%d: %q accepted wrong answer %s (exact %s)",
			seed, p.Question, wrong, want)
	}
	if strings.Contains(p.Explanation, "[[") {
		t.Fatalf("seed=%d: leaked placeholder in explanation: %q", seed, p.Explanation)
	}
	if !strings.Contains(p.Explanation, fmt.Sprintf("So the value asked for is %s.", want)) {
		t.Fatalf("seed=%d: explanation does not close with exact answer %s: %q",
			seed, want, p.Explanation)
	}
	reSchema := regexp.MustCompile(`(?s)common denominator (\d+): (\d+)/(\d+) = (\d+)/(\d+) and (\d+)/(\d+) = (\d+)/(\d+)\..*leaving whole part (\d+) and fractional part (\d+)/(\d+)\.`)
	sm := reSchema.FindStringSubmatch(p.Explanation)
	if sm == nil {
		t.Fatalf("seed=%d: rendered schema missing expected arithmetic steps: %q", seed, p.Explanation)
	}
	sLCD, _ := strconv.ParseInt(sm[1], 10, 64)
	sA, _ := strconv.ParseInt(sm[4], 10, 64)
	sC, _ := strconv.ParseInt(sm[8], 10, 64)
	sWhole, _ := strconv.ParseInt(sm[10], 10, 64)
	sFracNum, _ := strconv.ParseInt(sm[11], 10, 64)
	if sm[5] != sm[1] || sm[9] != sm[1] || sm[12] != sm[1] {
		t.Fatalf("seed=%d: inconsistent common denominator in schema: %q", seed, p.Explanation)
	}
	if sA >= sC {
		t.Fatalf("seed=%d: schema claims %d < %d without borrowing: %q", seed, sA, sC, p.Explanation)
	}
	if big.NewRat(sA, sLCD).Cmp(f1) != 0 || big.NewRat(sC, sLCD).Cmp(f2) != 0 {
		t.Fatalf("seed=%d: schema scaled fractions do not match %s and %s: %q",
			seed, f1.RatString(), f2.RatString(), p.Explanation)
	}
	schemaDiff := new(big.Rat).Add(big.NewRat(sWhole, 1), big.NewRat(sFracNum, sLCD))
	if schemaDiff.Cmp(diff) != 0 {
		t.Fatalf("seed=%d: schema result %s disagrees with exact difference %s: %q",
			seed, schemaDiff.RatString(), diff.RatString(), p.Explanation)
	}
}

func TestMixedBorrowTwiceMatchesExactRatAndSchema(t *testing.T) {
	reg, router := newTestFractionsEnv(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 80; seed++ {
				p, err := reg.GenerateContext("frac.mixed.borrow_twice", generator.GeneratorContext{
					Difficulty: 0.5,
					KPOrdinal:  kp,
					Seed:       seed,
				})
				if err != nil {
					t.Fatalf("seed=%d generate: %v", seed, err)
				}
				checkBorrowTwiceCase(t, router, kp, seed, p)
			}
		})
	}
}
