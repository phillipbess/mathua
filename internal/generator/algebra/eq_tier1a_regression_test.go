package algebra

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func loadAlgebraGradingTypes(t *testing.T) map[string]grader.GradingType {
	t.Helper()
	raw, err := os.ReadFile("../../../data/concepts/algebra.json")
	if err != nil {
		t.Fatalf("read algebra concepts: %v", err)
	}
	var list []struct {
		ID          string `json:"id"`
		GradingType string `json:"grading_type"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("parse algebra concepts: %v", err)
	}
	out := make(map[string]grader.GradingType, len(list))
	for _, c := range list {
		out[c.ID] = grader.GradingType(c.GradingType)
	}
	return out
}

func newAlgebraLearnerRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	return reg
}

func intGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// solvePositivePowerRoot finds the unique positive integer x solving x^m = k^n
// without mirroring any generator formula.
func solvePositivePowerRoot(m, n, k int) (int, bool) {
	rhs := new(big.Int).Exp(big.NewInt(int64(k)), big.NewInt(int64(n)), nil)
	expM := big.NewInt(int64(m))
	lo, hi := int64(1), int64(1)
	for new(big.Int).Exp(big.NewInt(hi), expM, nil).Cmp(rhs) < 0 {
		hi *= 2
	}
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cmp := new(big.Int).Exp(big.NewInt(mid), expM, nil).Cmp(rhs)
		if cmp == 0 {
			return int(mid), true
		}
		if cmp < 0 {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return 0, false
}

// TestAlgEqRationalExponentKP2MatchesEquation guards against grading the base
// b instead of x = b^n in x^(m/n) = b^m.
func TestAlgEqRationalExponentKP2MatchesEquation(t *testing.T) {
	reg := newAlgebraLearnerRegistry(t)
	types := loadAlgebraGradingTypes(t)
	gt := types["alg.eq.rational_exponent"]
	if gt == "" {
		t.Fatal("missing grading_type for alg.eq.rational_exponent")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP2 := regexp.MustCompile(`x\^\((\d+)/(\d+)\) = (\d+)`)
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("alg.eq.rational_exponent", generator.GeneratorContext{
			KPOrdinal:  2,
			Difficulty: 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", i, err)
		}
		match := reKP2.FindStringSubmatch(p.Question)
		if match == nil {
			t.Fatalf("seed %d: unexpected KP2 prompt: %q", i, p.Question)
		}
		m, _ := strconv.Atoi(match[1])
		n, _ := strconv.Atoi(match[2])
		k, _ := strconv.Atoi(match[3])
		if intGCD(m, n) != 1 {
			t.Fatalf("seed %d: exponent %d/%d is not reduced in %q", i, m, n, p.Question)
		}
		if m%2 == 0 && n%2 == 1 && !strings.Contains(p.Question, "positive x") {
			t.Fatalf("seed %d: even numerator %d/%d lacks positive restriction in %q", i, m, n, p.Question)
		}
		want, ok := solvePositivePowerRoot(m, n, k)
		if !ok {
			t.Fatalf("seed %d: no exact positive integer root for %q", i, p.Question)
		}
		wantStr := strconv.Itoa(want)
		if res := router.Grade(gt, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: %q rejected true root %s (key=%q): %+v", i, p.Question, wantStr, p.Answer, res)
		}
		wrongStr := strconv.Itoa(want + 1)
		if res := router.Grade(gt, p.Answer, wrongStr); res.Correct {
			t.Fatalf("seed %d: %q accepted wrong answer %s (key=%q)", i, p.Question, wrongStr, p.Answer)
		}
		if base, okBase := solvePositivePowerRoot(m, 1, k); okBase && base != want {
			if res := router.Grade(gt, p.Answer, strconv.Itoa(base)); res.Correct {
				t.Fatalf("seed %d: %q accepted unraised base %d instead of %d", i, p.Question, base, want)
			}
		}
		if !strings.Contains(p.Explanation, wantStr) {
			t.Fatalf("seed %d: explanation %q omits true root %s", i, p.Explanation, wantStr)
		}
	}
}

// findRealIntegerPowerRoots independently enumerates integer roots of x^r = rhs.
func findRealIntegerPowerRoots(r int, rhs *big.Int) []int {
	expR := big.NewInt(int64(r))
	var roots []int
	lo, hi := int64(1), int64(1)
	for new(big.Int).Exp(big.NewInt(hi), expR, nil).Cmp(rhs) < 0 {
		hi *= 2
	}
	var root int
	found := false
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cmp := new(big.Int).Exp(big.NewInt(mid), expR, nil).Cmp(rhs)
		if cmp == 0 {
			root = int(mid)
			found = true
			break
		}
		if cmp < 0 {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if !found {
		return nil
	}
	roots = append(roots, root)
	neg := big.NewInt(int64(-root))
	if new(big.Int).Exp(neg, expR, nil).Cmp(rhs) == 0 {
		roots = append(roots, -root)
	}
	return roots
}

// TestAlgEqBinomialEvenExponentIncludesNegativeRoot verifies that even-degree
// binomial equations x^r = rhs accept both real roots in either order and
// reject dropping -k, while odd-degree equations accept only +k.
func TestAlgEqBinomialEvenExponentIncludesNegativeRoot(t *testing.T) {
	reg := newAlgebraLearnerRegistry(t)
	types := loadAlgebraGradingTypes(t)
	gt := types["alg.eq.binomial"]
	if gt == "" {
		t.Fatal("missing grading_type for alg.eq.binomial")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`x\^\{(\d+)\} = (\d+)`)
	evenSeen, oddSeen := 0, 0
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("alg.eq.binomial", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", i, err)
		}
		match := re.FindStringSubmatch(p.Question)
		if match == nil {
			t.Fatalf("seed %d: unexpected binomial prompt: %q", i, p.Question)
		}
		r, _ := strconv.Atoi(match[1])
		rhs, ok := new(big.Int).SetString(match[2], 10)
		if !ok {
			t.Fatalf("seed %d: bad rhs in %q", i, p.Question)
		}
		roots := findRealIntegerPowerRoots(r, rhs)
		if len(roots) == 0 {
			t.Fatalf("seed %d: no integer root for %q", i, p.Question)
		}
		if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
			t.Fatalf("seed %d: unresolved schema placeholders %v in %q", i, left, p.Explanation)
		}
		if r%2 == 0 {
			evenSeen++
			if len(roots) != 2 {
				t.Fatalf("seed %d: expected 2 real roots for even r=%d, got %v", i, r, roots)
			}
			k := roots[0]
			bothAsc := fmt.Sprintf("%d,%d", -k, k)
			bothDesc := fmt.Sprintf("%d,%d", k, -k)
			if res := router.Grade(gt, p.Answer, bothDesc); !res.Correct {
				t.Fatalf("seed %d: %q rejected %q (key=%q, gt=%s): %+v", i, p.Question, bothDesc, p.Answer, gt, res)
			}
			if res := router.Grade(gt, p.Answer, bothAsc); !res.Correct {
				t.Fatalf("seed %d: %q rejected swapped roots %q (key=%q, gt=%s): %+v", i, p.Question, bothAsc, p.Answer, gt, res)
			}
			if res := router.Grade(gt, p.Answer, strconv.Itoa(k)); res.Correct {
				t.Fatalf("seed %d: %q accepted incomplete single root %d (key=%q)", i, p.Question, k, p.Answer)
			}
			if !strings.Contains(p.Explanation, strconv.Itoa(-k)) {
				t.Fatalf("seed %d: rendered explanation omits negative root -%d: %q", i, k, p.Explanation)
			}
		} else {
			oddSeen++
			k := roots[0]
			if res := router.Grade(gt, p.Answer, strconv.Itoa(k)); !res.Correct {
				t.Fatalf("seed %d: %q rejected single root %d (key=%q): %+v", i, p.Question, k, p.Answer, res)
			}
			if res := router.Grade(gt, p.Answer, strconv.Itoa(-k)); res.Correct {
				t.Fatalf("seed %d: %q accepted false negative root -%d (key=%q)", i, p.Question, k, p.Answer)
			}
			if res := router.Grade(gt, p.Answer, fmt.Sprintf("%d,%d", k, -k)); res.Correct {
				t.Fatalf("seed %d: %q accepted extraneous negative root for odd r=%d", i, p.Question, r)
			}
		}
	}
	if evenSeen == 0 || oddSeen == 0 {
		t.Fatalf("expected both even and odd exponents, saw even=%d odd=%d", evenSeen, oddSeen)
	}
}

// TestAlgEqLinearWordKP1ExactPositiveMonths guards against integer-division
// truncation and non-positive break-even months in Plan A vs Plan B problems.
func TestAlgEqLinearWordKP1ExactPositiveMonths(t *testing.T) {
	reg := newAlgebraLearnerRegistry(t)
	types := loadAlgebraGradingTypes(t)
	gt := types["alg.eq.linear.word"]
	if gt == "" {
		t.Fatal("missing grading_type for alg.eq.linear.word")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`Plan A costs (\d+) plus (\d+) per month\. Plan B costs (\d+) plus (\d+) per month\.`)
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("alg.eq.linear.word", generator.GeneratorContext{
			KPOrdinal:  1,
			Difficulty: 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", i, err)
		}
		match := re.FindStringSubmatch(p.Question)
		if match == nil {
			t.Fatalf("seed %d: unexpected KP1 prompt: %q", i, p.Question)
		}
		f1, _ := strconv.Atoi(match[1])
		r1, _ := strconv.Atoi(match[2])
		f2, _ := strconv.Atoi(match[3])
		r2, _ := strconv.Atoi(match[4])
		if r2 == r1 {
			t.Fatalf("seed %d: identical monthly rates in %q", i, p.Question)
		}
		exact := big.NewRat(int64(f1-f2), int64(r2-r1))
		if !exact.IsInt() {
			t.Fatalf("seed %d: non-integer break-even %s for %q (key=%q)", i, exact.RatString(), p.Question, p.Answer)
		}
		if exact.Sign() <= 0 {
			t.Fatalf("seed %d: non-positive break-even %s for %q (key=%q)", i, exact.RatString(), p.Question, p.Answer)
		}
		want := int(exact.Num().Int64())
		if f1+r1*want != f2+r2*want {
			t.Fatalf("seed %d: break-even %d does not equalize plans in %q", i, want, p.Question)
		}
		wantStr := strconv.Itoa(want)
		if res := router.Grade(gt, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: %q rejected true break-even %s (key=%q): %+v", i, p.Question, wantStr, p.Answer, res)
		}
		if res := router.Grade(gt, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("seed %d: %q accepted wrong months %d (key=%q)", i, p.Question, want+1, p.Answer)
		}
	}
}
