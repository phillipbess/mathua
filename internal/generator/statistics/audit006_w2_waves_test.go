package statistics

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

func newW2WavesHarness(t *testing.T) (*generator.Registry, *grader.Router, map[string]grader.GradingType) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	raw, err := os.ReadFile("../../../data/concepts/statistics.json")
	if err != nil {
		t.Fatalf("read statistics concepts: %v", err)
	}
	var concepts []struct {
		ID          string `json:"id"`
		GradingType string `json:"grading_type"`
	}
	if err := json.Unmarshal(raw, &concepts); err != nil {
		t.Fatalf("unmarshal statistics concepts: %v", err)
	}
	gtypes := make(map[string]grader.GradingType, len(concepts))
	for _, c := range concepts {
		gtypes[c.ID] = grader.GradingType(c.GradingType)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router, gtypes
}

func mustAtoiW2Waves(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func mustParseLatexRat(t *testing.T, s string) *big.Rat {
	t.Helper()
	re := regexp.MustCompile(`^\\frac\{(\d+)\}\{(\d+)\}$`)
	if m := re.FindStringSubmatch(strings.TrimSpace(s)); m != nil {
		num := mustAtoiW2Waves(t, m[1])
		den := mustAtoiW2Waves(t, m[2])
		if den == 0 {
			t.Fatalf("zero denominator in %q", s)
		}
		return big.NewRat(int64(num), int64(den))
	}
	n := mustAtoiW2Waves(t, s)
	return big.NewRat(int64(n), 1)
}

func TestAudit006ParetoKP3Explanation(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reQ := regexp.MustCompile(`minimum x_m=(\d+) and mean (\d+)`)
	reRatio := regexp.MustCompile(`ratio[^0-9]*(\d+)/(\d+)`)
	for seed := int64(1000); seed < 1150; seed++ {
		p, err := reg.GenerateContext("stat.dist.pareto", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		xm := mustAtoiW2Waves(t, m[1])
		mean := mustAtoiW2Waves(t, m[2])
		diff := mean - xm
		if diff <= 0 || mean%diff != 0 {
			t.Fatalf("seed %d: invalid Pareto parameters xm=%d mean=%d", seed, xm, mean)
		}
		alpha := mean / diff
		res := router.Grade(gtypes["stat.dist.pareto"], p.Answer, strconv.Itoa(alpha))
		if !res.Correct {
			t.Fatalf("seed %d: alpha=%d rejected against %q (q=%q)", seed, alpha, p.Answer, p.Question)
		}
		if seed == 1000 {
			t.Logf("receipt stat.dist.pareto kp=3 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
		rm := reRatio.FindStringSubmatch(p.Explanation)
		if rm == nil {
			t.Fatalf("seed %d: explanation missing ratio: %q", seed, p.Explanation)
		}
		rNum := mustAtoiW2Waves(t, rm[1])
		rDen := mustAtoiW2Waves(t, rm[2])
		if rDen == 0 || rNum*xm != rDen*mean {
			t.Fatalf("seed %d: explanation states false ratio %d/%d for mean=%d xm=%d (true %d/%d): %q",
				seed, rNum, rDen, mean, xm, alpha, alpha-1, p.Explanation)
		}
		wantReduced := fmt.Sprintf("%d/%d", alpha, alpha-1)
		if !strings.Contains(p.Explanation, wantReduced) {
			t.Fatalf("seed %d: explanation missing reduced ratio %s: %q", seed, wantReduced, p.Explanation)
		}
	}
}

func TestAudit006MultipleComparisonsKP2Explanation(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reQ := regexp.MustCompile(`m=(\d+) independent tests, each at level (\d+)%`)
	for seed := int64(1000); seed < 1150; seed++ {
		p, err := reg.GenerateContext("stat.infer.multiple_comparisons", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		tests := mustAtoiW2Waves(t, m[1])
		alpha := mustAtoiW2Waves(t, m[2])
		bound := tests * alpha
		res := router.Grade(gtypes["stat.infer.multiple_comparisons"], p.Answer, strconv.Itoa(bound))
		if !res.Correct {
			t.Fatalf("seed %d: bound=%d rejected against %q (q=%q)", seed, bound, p.Answer, p.Question)
		}
		if seed == 1000 {
			t.Logf("receipt stat.infer.multiple_comparisons kp=2 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
		if strings.Contains(p.Explanation, "/m percent per test") {
			t.Fatalf("seed %d: explanation contains false per-test division: %q", seed, p.Explanation)
		}
		wantProd := fmt.Sprintf("%d*%d = %d", tests, alpha, bound)
		if !strings.Contains(p.Explanation, wantProd) {
			t.Fatalf("seed %d: explanation missing accurate product %q: %q", seed, wantProd, p.Explanation)
		}
	}
}

func TestAudit006FisherExactKP2Explanation(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reQ := regexp.MustCompile(`first row total (\d+), second row total (\d+), first column total (\d+) and second column total (\d+)`)
	seenNeg := 0
	seenNonNeg := 0
	for seed := int64(1000); seed < 1200; seed++ {
		p, err := reg.GenerateContext("stat.infer.fisher_exact", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		r1 := mustAtoiW2Waves(t, m[1])
		r2 := mustAtoiW2Waves(t, m[2])
		c1 := mustAtoiW2Waves(t, m[3])
		c2 := mustAtoiW2Waves(t, m[4])
		if r1+r2 != c1+c2 {
			t.Fatalf("seed %d: inconsistent margins r1=%d r2=%d c1=%d c2=%d", seed, r1, r2, c1, c2)
		}
		// Independently enumerate all valid 2x2 tables matching the margins.
		minA := -1
		for a := 0; a <= r1 && a <= c1; a++ {
			b := r1 - a
			c := c1 - a
			d := c2 - b
			if b >= 0 && c >= 0 && d >= 0 && c+d == r2 {
				if minA == -1 || a < minA {
					minA = a
				}
			}
		}
		if minA < 0 {
			t.Fatalf("seed %d: no valid 2x2 table exists", seed)
		}
		res := router.Grade(gtypes["stat.infer.fisher_exact"], p.Answer, strconv.Itoa(minA))
		if !res.Correct {
			t.Fatalf("seed %d: minA=%d rejected against %q", seed, minA, p.Answer)
		}
		if r1 < c2 {
			seenNeg++
			badEq := fmt.Sprintf("%d-%d = 0", r1, c2)
			if strings.Contains(p.Explanation, badEq) {
				t.Fatalf("seed %d: explanation asserts false subtraction %q: %q", seed, badEq, p.Explanation)
			}
			if seed == 1007 {
				t.Logf("receipt stat.infer.fisher_exact kp=2 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
			}
		} else {
			seenNonNeg++
		}
		wantClamp := fmt.Sprintf("max(0, %d-%d)", r1, c2)
		if !strings.Contains(p.Explanation, wantClamp) {
			t.Fatalf("seed %d: explanation missing %q: %q", seed, wantClamp, p.Explanation)
		}
	}
	if seenNeg == 0 || seenNonNeg == 0 {
		t.Fatalf("expected both row1<col2 (%d) and row1>=col2 (%d) cases", seenNeg, seenNonNeg)
	}
}

func TestAudit006ProbTreeKP2ValidTree(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reKP2 := regexp.MustCompile(`one path with probabilities (\d+)% and (\d+)%, and a second path with probabilities (\d+)% and (\d+)%`)
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.prob.tree", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		a := mustAtoiW2Waves(t, m[1])
		b := mustAtoiW2Waves(t, m[2])
		c := mustAtoiW2Waves(t, m[3])
		d := mustAtoiW2Waves(t, m[4])
		validTree := (a+c <= 100) || (a == c && b+d <= 100)
		if !validTree {
			t.Fatalf("seed %d: impossible tree branches (%d%%,%d%%) and (%d%%,%d%%): q=%q", seed, a, b, c, d, p.Question)
		}
		num := a*b + c*d
		if num%100 != 0 {
			t.Fatalf("seed %d: non-integer combined percent (%d*%d + %d*%d)/100", seed, a, b, c, d)
		}
		total := num / 100
		if total < 0 || total > 100 {
			t.Fatalf("seed %d: combined probability %d%% outside [0,100]: q=%q", seed, total, p.Question)
		}
		res := router.Grade(gtypes["stat.prob.tree"], p.Answer, strconv.Itoa(total))
		if !res.Correct {
			t.Fatalf("seed %d: total=%d rejected against %q", seed, total, p.Answer)
		}
		if seed == 1001 {
			t.Logf("receipt stat.prob.tree kp=2 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
}

func TestAudit006MutuallyExclusiveKP1FrechetBounds(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reQ := regexp.MustCompile(`P\(A\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+).*P\(B\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+).*P\(A \\text\{ and \} B\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+)`)
	one := big.NewRat(1, 1)
	zero := big.NewRat(0, 1)
	seenExcl := 0
	seenNotExcl := 0
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.prob.mutually_exclusive", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		pa := mustParseLatexRat(t, m[1])
		pb := mustParseLatexRat(t, m[2])
		pab := mustParseLatexRat(t, m[3])
		union := new(big.Rat).Sub(new(big.Rat).Add(pa, pb), pab)
		if pab.Cmp(zero) < 0 || pab.Cmp(pa) > 0 || pab.Cmp(pb) > 0 || union.Cmp(one) > 0 {
			t.Fatalf("seed %d: Kolmogorov/Frechet violation P(A)=%s P(B)=%s P(A and B)=%s -> P(A or B)=%s (q=%q)",
				seed, pa.RatString(), pb.RatString(), pab.RatString(), union.RatString(), p.Question)
		}
		want := "Not mutually exclusive"
		if pab.Cmp(zero) == 0 {
			want = "Mutually exclusive"
			seenExcl++
		} else {
			seenNotExcl++
		}
		res := router.Grade(gtypes["stat.prob.mutually_exclusive"], p.Answer, want)
		if !res.Correct {
			t.Fatalf("seed %d: want %q rejected against %q", seed, want, p.Answer)
		}
		if seed == 1002 {
			t.Logf("receipt stat.prob.mutually_exclusive kp=1 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	if seenExcl == 0 || seenNotExcl == 0 {
		t.Fatalf("expected both branches (excl=%d notExcl=%d)", seenExcl, seenNotExcl)
	}
}

func TestAudit006IndependenceKP1FrechetBounds(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reQ := regexp.MustCompile(`P\(A\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+).*P\(B\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+).*P\(A \\text\{ and \} B\)\s*=\s*(\\frac\{\d+\}\{\d+\}|\d+)`)
	one := big.NewRat(1, 1)
	zero := big.NewRat(0, 1)
	seenInd := 0
	seenNotInd := 0
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.prob.independence", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reQ.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		pa := mustParseLatexRat(t, m[1])
		pb := mustParseLatexRat(t, m[2])
		pab := mustParseLatexRat(t, m[3])
		union := new(big.Rat).Sub(new(big.Rat).Add(pa, pb), pab)
		if pab.Cmp(zero) <= 0 || pab.Cmp(pa) > 0 || pab.Cmp(pb) > 0 || union.Cmp(one) > 0 {
			t.Fatalf("seed %d: Kolmogorov/Frechet violation P(A)=%s P(B)=%s P(A and B)=%s -> P(A or B)=%s (q=%q)",
				seed, pa.RatString(), pb.RatString(), pab.RatString(), union.RatString(), p.Question)
		}
		prod := new(big.Rat).Mul(pa, pb)
		want := "Not independent"
		if pab.Cmp(prod) == 0 {
			want = "Independent"
			seenInd++
		} else {
			seenNotInd++
		}
		res := router.Grade(gtypes["stat.prob.independence"], p.Answer, want)
		if !res.Correct {
			t.Fatalf("seed %d: want %q rejected against %q", seed, want, p.Answer)
		}
		if seed == 1004 {
			t.Logf("receipt stat.prob.independence kp=1 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	if seenInd == 0 || seenNotInd == 0 {
		t.Fatalf("expected both branches (ind=%d notInd=%d)", seenInd, seenNotInd)
	}
}

func TestAudit006CooksDistanceKP2UniqueMax(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reKP2 := regexp.MustCompile(`in hundredths, are ([0-9, ]+)\.`)
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.reg.cooks_distance", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: unexpected question %q", seed, p.Question)
		}
		parts := strings.Split(m[1], ",")
		if len(parts) != 8 {
			t.Fatalf("seed %d: expected 8 distances, got %d in %q", seed, len(parts), p.Question)
		}
		maxVal := -1
		maxPos := -1
		maxCount := 0
		for i, part := range parts {
			v := mustAtoiW2Waves(t, part)
			if v > maxVal {
				maxVal = v
				maxPos = i + 1
				maxCount = 1
			} else if v == maxVal {
				maxCount++
			}
		}
		if maxCount != 1 {
			t.Fatalf("seed %d: tied maximum %d occurs %d times in %q", seed, maxVal, maxCount, p.Question)
		}
		res := router.Grade(gtypes["stat.reg.cooks_distance"], p.Answer, strconv.Itoa(maxPos))
		if !res.Correct {
			t.Fatalf("seed %d: maxPos=%d rejected against %q", seed, maxPos, p.Answer)
		}
		if seed == 1005 {
			t.Logf("receipt stat.reg.cooks_distance kp=2 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
}

func TestAudit006ProbUnionAxiomBounds(t *testing.T) {
	reg, router, gtypes := newW2WavesHarness(t)
	reKP1 := regexp.MustCompile(`P\(A\)=(\d+)% and P\(B\)=(\d+)%, with P\(A and B\)=(\d+)%`)
	reKP2 := regexp.MustCompile(`P\(A\)=(\d+)%, P\(B\)=(\d+)% and P\(A or B\)=(\d+)%`)
	reKP3 := regexp.MustCompile(`P\(A\)=(\d+)%, P\(A and B\)=(\d+)% and P\(A or B\)=(\d+)%`)
	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1300; seed++ {
			p, err := reg.GenerateContext("stat.prob.union", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("kp=%d seed=%d: generate: %v", kp, seed, err)
			}
			var pa, pb, inter, union, want int
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=1 seed=%d: unexpected question %q", seed, p.Question)
				}
				pa = mustAtoiW2Waves(t, m[1])
				pb = mustAtoiW2Waves(t, m[2])
				inter = mustAtoiW2Waves(t, m[3])
				union = pa + pb - inter
				want = union
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=2 seed=%d: unexpected question %q", seed, p.Question)
				}
				pa = mustAtoiW2Waves(t, m[1])
				pb = mustAtoiW2Waves(t, m[2])
				union = mustAtoiW2Waves(t, m[3])
				inter = pa + pb - union
				want = inter
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp=3 seed=%d: unexpected question %q", seed, p.Question)
				}
				pa = mustAtoiW2Waves(t, m[1])
				inter = mustAtoiW2Waves(t, m[2])
				union = mustAtoiW2Waves(t, m[3])
				pb = union - pa + inter
				want = pb
			}
			if union <= 0 || union > 100 || inter <= 0 || inter >= pa || inter >= pb {
				t.Fatalf("kp=%d seed=%d: invalid union probabilities pa=%d pb=%d inter=%d union=%d (q=%q)",
					kp, seed, pa, pb, inter, union, p.Question)
			}
			res := router.Grade(gtypes["stat.prob.union"], p.Answer, strconv.Itoa(want))
			if !res.Correct {
				t.Fatalf("kp=%d seed=%d: want=%d rejected against %q", kp, seed, want, p.Answer)
			}
			if kp == 1 && seed == 1056 {
				t.Logf("receipt stat.prob.union kp=1 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
			}
		}
	}
}
