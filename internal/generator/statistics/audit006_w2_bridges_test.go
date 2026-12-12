package statistics

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newW2BridgesHarness(t *testing.T) (*generator.Registry, *grader.Router, map[string]grader.GradingType) {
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

func mustAtoiW2Bridges(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func mustParseFloatW2Bridges(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		t.Fatalf("parse float %q: %v", s, err)
	}
	return v
}

func medianSortedInts(sorted []int) float64 {
	n := len(sorted)
	if n%2 == 1 {
		return float64(sorted[n/2])
	}
	return float64(sorted[n/2-1]+sorted[n/2]) / 2.0
}

func linearQuartileR7(sorted []int, prob float64) float64 {
	pos := prob * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return float64(sorted[lo])
	}
	frac := pos - float64(lo)
	return float64(sorted[lo])*(1-frac) + float64(sorted[hi])*frac
}

func TestAudit006BoxPlotKP3ExactFences(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reQ := regexp.MustCompile(`A sorted data set is ([-\d, ]+)\. Using the 1\.5 IQR rule`)
	reFences := regexp.MustCompile(`fences are (-?\d+(?:\.\d+)?) and (-?\d+(?:\.\d+)?)`)
	seenHalfFence := 0
	seenIntFence := 0
	for seed := int64(1000); seed < 1200; seed++ {
		p, err := reg.GenerateContext("stat.data.box_plot", generator.GeneratorContext{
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
		parts := strings.Split(m[1], ",")
		if len(parts) != 7 {
			t.Fatalf("seed %d: expected 7 values, got %d in %q", seed, len(parts), p.Question)
		}
		vals := make([]int, 7)
		for i, part := range parts {
			vals[i] = mustAtoiW2Bridges(t, part)
		}
		q1 := float64(vals[1])
		q3 := float64(vals[5])
		iqr := q3 - q1
		low := q1 - 1.5*iqr
		high := q3 + 1.5*iqr
		if math.Mod(iqr, 2) != 0 {
			seenHalfFence++
		} else {
			seenIntFence++
		}
		outliers := 0
		for _, v := range vals {
			fv := float64(v)
			if fv < low || fv > high {
				outliers++
			}
		}
		res := router.Grade(gtypes["stat.data.box_plot"], p.Answer, strconv.Itoa(outliers))
		if !res.Correct {
			t.Fatalf("seed %d: outliers=%d rejected against %q", seed, outliers, p.Answer)
		}
		fm := reFences.FindStringSubmatch(p.Explanation)
		if fm == nil {
			t.Fatalf("seed %d: explanation missing fences: %q", seed, p.Explanation)
		}
		gotLow := mustParseFloatW2Bridges(t, fm[1])
		gotHigh := mustParseFloatW2Bridges(t, fm[2])
		if math.Abs(gotLow-low) > 1e-9 || math.Abs(gotHigh-high) > 1e-9 {
			t.Fatalf("seed %d: fences printed (%v, %v), want exact (%v, %v) in %q",
				seed, gotLow, gotHigh, low, high, p.Explanation)
		}
		if seed == 1000 || seed == 1005 {
			t.Logf("receipt stat.data.box_plot kp=3 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	if seenHalfFence == 0 || seenIntFence == 0 {
		t.Fatalf("expected both half-integer (%d) and integer (%d) fence cases", seenHalfFence, seenIntFence)
	}
}

func TestAudit006ProportionTestKP2AndKP3(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reKP2Q := regexp.MustCompile(`null proportion (\d+(?:\.\d+)?) and sample size (\d+)`)
	reKP2E := regexp.MustCompile(`/\s*\d+\)\s*(=|approx)\s*(\d+(?:\.\d+)?)`)
	seen400 := 0
	seen900 := 0
	for seed := int64(1000); seed < 1200; seed++ {
		p, err := reg.GenerateContext("stat.infer.proportion_test", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("kp=2 seed %d: generate: %v", seed, err)
		}
		m := reKP2Q.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp=2 seed %d: unexpected question %q", seed, p.Question)
		}
		p0 := mustParseFloatW2Bridges(t, m[1])
		n := mustAtoiW2Bridges(t, m[2])
		se := math.Sqrt(p0 * (1 - p0) / float64(n))
		em := reKP2E.FindStringSubmatch(p.Explanation)
		if em == nil {
			t.Fatalf("kp=2 seed %d: unexpected explanation %q", seed, p.Explanation)
		}
		op := em[1]
		shown := mustParseFloatW2Bridges(t, em[2])
		if op == "=" {
			if math.Abs(se-shown) > 1e-12 {
				t.Fatalf("kp=2 seed %d: false exact equality %s != %.8f in %q", seed, em[2], se, p.Explanation)
			}
		} else {
			if math.Abs(se-shown) > 0.00005 {
				t.Fatalf("kp=2 seed %d: inaccurate approx %s vs %.8f in %q", seed, em[2], se, p.Explanation)
			}
			if !strings.Contains(p.Question, "to four places") {
				t.Fatalf("kp=2 seed %d: approx case lacks stated rounding precision: %q", seed, p.Question)
			}
		}
		resExact := router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, strconv.FormatFloat(se, 'f', 6, 64))
		if !resExact.Correct {
			t.Fatalf("kp=2 seed %d: exact SE %.6f rejected against %q", seed, se, p.Answer)
		}
		resShown := router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, em[2])
		if !resShown.Correct {
			t.Fatalf("kp=2 seed %d: shown SE %s rejected against %q", seed, em[2], p.Answer)
		}
		if n == 400 && math.Abs(p0-0.5) < 1e-9 {
			seen400++
			if !router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, "0.025").Correct {
				t.Fatalf("kp=2 seed %d: 0.025 rejected for p0=0.5 n=400", seed)
			}
			if router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, "0.03").Correct {
				t.Fatalf("kp=2 seed %d: rounded 0.03 accepted for exact 0.025", seed)
			}
		}
		if n == 900 && math.Abs(p0-0.5) < 1e-9 {
			seen900++
			if !router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, "1/60").Correct {
				t.Fatalf("kp=2 seed %d: exact 1/60 rejected for p0=0.5 n=900", seed)
			}
		}
		if seed == 1001 || seed == 1004 {
			t.Logf("receipt stat.infer.proportion_test kp=2 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, resExact.Correct)
		}
	}
	if seen400 == 0 || seen900 == 0 {
		t.Fatalf("expected both (0.5,400) (%d) and (0.5,900) (%d) cases", seen400, seen900)
	}

	reKP3Q := regexp.MustCompile(`null proportion (\d+(?:\.\d+)?), sample size (\d+) and sample proportion (\d+(?:\.\d+)?)`)
	reKP3E := regexp.MustCompile(`z = \([^)]+\) / (\d+(?:\.\d+)?) (=|approx) (-?\d+(?:\.\d+)?)`)
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.infer.proportion_test", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("kp=3 seed %d: generate: %v", seed, err)
		}
		m := reKP3Q.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("kp=3 seed %d: unexpected question %q", seed, p.Question)
		}
		p0 := mustParseFloatW2Bridges(t, m[1])
		n := mustAtoiW2Bridges(t, m[2])
		phat := mustParseFloatW2Bridges(t, m[3])
		se := math.Sqrt(p0 * (1 - p0) / float64(n))
		z := (phat - p0) / se
		em := reKP3E.FindStringSubmatch(p.Explanation)
		if em == nil {
			t.Fatalf("kp=3 seed %d: unexpected explanation %q", seed, p.Explanation)
		}
		shownSE := mustParseFloatW2Bridges(t, em[1])
		shownZ := mustParseFloatW2Bridges(t, em[3])
		zFromShown := (phat - p0) / shownSE
		if math.Abs(zFromShown-z) > 0.005 || fmt.Sprintf("%.2f", zFromShown) != fmt.Sprintf("%.2f", z) {
			t.Fatalf("kp=3 seed %d: printed division (%.2f-%.2f)/%s = %.4f disagrees with true z=%.4f (shown %v): %q",
				seed, phat, p0, em[1], zFromShown, z, shownZ, p.Explanation)
		}
		resExact := router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, strconv.FormatFloat(z, 'f', 6, 64))
		if !resExact.Correct {
			t.Fatalf("kp=3 seed %d: exact z=%.6f rejected against %q", seed, z, p.Answer)
		}
		resRounded := router.Grade(gtypes["stat.infer.proportion_test"], p.Answer, fmt.Sprintf("%.2f", z))
		if !resRounded.Correct {
			t.Fatalf("kp=3 seed %d: rounded z=%.2f rejected against %q", seed, z, p.Answer)
		}
		if seed == 1008 {
			t.Logf("receipt stat.infer.proportion_test kp=3 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, resExact.Correct)
		}
	}
}

func TestAudit006OutlierKP3ConsistentQuartiles(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reQ := regexp.MustCompile(`first quartile (-?\d+), third quartile (-?\d+) and values \[([-\d ]+)\]`)
	seenCounts := map[int]int{}
	for seed := int64(1000); seed < 1200; seed++ {
		p, err := reg.GenerateContext("stat.spread.outlier", generator.GeneratorContext{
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
		q1 := mustAtoiW2Bridges(t, m[1])
		q3 := mustAtoiW2Bridges(t, m[2])
		fields := strings.Fields(m[3])
		vals := make([]int, len(fields))
		for i, f := range fields {
			vals[i] = mustAtoiW2Bridges(t, f)
		}
		sorted := append([]int(nil), vals...)
		sort.Ints(sorted)
		mid := len(sorted) / 2
		lowerHalf := sorted[:mid]
		upperHalf := sorted[mid:]
		if len(sorted)%2 == 1 {
			upperHalf = sorted[mid+1:]
		}
		q1Excl := medianSortedInts(lowerHalf)
		q3Excl := medianSortedInts(upperHalf)
		q1R7 := linearQuartileR7(sorted, 0.25)
		q3R7 := linearQuartileR7(sorted, 0.75)
		if math.Abs(q1Excl-float64(q1)) > 1e-9 || math.Abs(q3Excl-float64(q3)) > 1e-9 ||
			math.Abs(q1R7-float64(q1)) > 1e-9 || math.Abs(q3R7-float64(q3)) > 1e-9 {
			t.Fatalf("seed %d: stated Q1=%d Q3=%d disagree with sorted %v (excl %.2f/%.2f, R7 %.2f/%.2f)",
				seed, q1, q3, sorted, q1Excl, q3Excl, q1R7, q3R7)
		}
		iqr := float64(q3 - q1)
		low := float64(q1) - 1.5*iqr
		high := float64(q3) + 1.5*iqr
		count := 0
		for _, v := range vals {
			fv := float64(v)
			if fv < low || fv > high {
				count++
			}
		}
		seenCounts[count]++
		res := router.Grade(gtypes["stat.spread.outlier"], p.Answer, strconv.Itoa(count))
		if !res.Correct {
			t.Fatalf("seed %d: outlier count=%d rejected against %q", seed, count, p.Answer)
		}
		if seed == 1000 || seed == 1002 {
			t.Logf("receipt stat.spread.outlier kp=3 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	for _, c := range []int{0, 1, 2} {
		if seenCounts[c] == 0 {
			t.Fatalf("expected outlier count %d to be generated, got %v", c, seenCounts)
		}
	}
}

func TestAudit006NormalDistUnambiguousGrading(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reMedian := regexp.MustCompile(`mean (\d+) and standard deviation (\d+)\. What is its median\?`)
	seenQuestions := map[string]bool{}
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.dist.normal", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		if strings.Contains(p.Question, "symmetric about its ____") || p.Answer == "mean" {
			t.Fatalf("seed %d: ambiguous fill-in-the-blank prompt: q=%q a=%q", seed, p.Question, p.Answer)
		}
		if strings.Contains(p.Question, "What is the shape of the Normal distribution?") || p.Answer == "bell curve" {
			t.Fatalf("seed %d: free-text shape prompt under symbolic grading: q=%q a=%q", seed, p.Question, p.Answer)
		}
		seenQuestions[strings.Split(p.Question, "\n")[0]] = true
		var want, wrong string
		switch {
		case strings.Contains(p.Question, "How many parameters"):
			want, wrong = "2", "3"
		case strings.Contains(p.Question, "within 2 SD"):
			want, wrong = "0.95", "0.68"
		case strings.Contains(p.Question, "mean of a standard Normal"):
			want, wrong = "0", "1"
		case strings.Contains(p.Question, "variance of a standard Normal"):
			want, wrong = "1", "0"
		case strings.Contains(p.Question, "z-score"):
			want, wrong = "2", "3"
		case reMedian.MatchString(p.Question):
			m := reMedian.FindStringSubmatch(p.Question)
			want, wrong = m[1], m[2]
		case strings.Contains(p.Question, "symmetric and bell-shaped"):
			want, wrong = "yes", "no"
		case strings.Contains(p.Question, "Do sample means approach"):
			want, wrong = "yes", "no"
		default:
			t.Fatalf("seed %d: unrecognized normal prompt: %q", seed, p.Question)
		}
		res := router.Grade(gtypes["stat.dist.normal"], p.Answer, want)
		if !res.Correct {
			t.Fatalf("seed %d: want %q rejected against %q (q=%q)", seed, want, p.Answer, p.Question)
		}
		if router.Grade(gtypes["stat.dist.normal"], p.Answer, wrong).Correct {
			t.Fatalf("seed %d: wrong %q accepted against %q (q=%q)", seed, wrong, p.Answer, p.Question)
		}
		if seed == 1000 || seed == 1005 {
			t.Logf("receipt stat.dist.normal seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	if len(seenQuestions) != 8 {
		t.Fatalf("expected 8 distinct normal prompts, saw %d", len(seenQuestions))
	}
}

func TestAudit006NormalApproxKP3ExactNoMidpointRejection(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reQ := regexp.MustCompile(`(\d+) trials and success probability ([0-9.]+)\. Using the continuity correction, what z value approximates P\(X <= (\d+)\)\?`)
	seenCases := map[string]int{}
	for seed := int64(1000); seed < 1300; seed++ {
		p, err := reg.GenerateContext("stat.dist.normal_approx", generator.GeneratorContext{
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
		n := mustAtoiW2Bridges(t, m[1])
		prob := mustParseFloatW2Bridges(t, m[2])
		k := mustAtoiW2Bridges(t, m[3])
		seenCases[fmt.Sprintf("%d-%.1f", n, prob)]++
		mean := float64(n) * prob
		sd := math.Sqrt(mean * (1 - prob))
		z := (float64(k) + 0.5 - mean) / sd
		zExact := strconv.FormatFloat(math.Round(z*1e6)/1e6, 'f', -1, 64)
		res := router.Grade(gtypes["stat.dist.normal_approx"], p.Answer, zExact)
		if !res.Correct {
			t.Fatalf("seed %d: exact z=%s rejected against graded %q (q=%q)", seed, zExact, p.Answer, p.Question)
		}
		if !strings.Contains(p.Explanation, "= "+zExact+".") {
			t.Fatalf("seed %d: explanation missing exact %q: %q", seed, "= "+zExact+".", p.Explanation)
		}
		if seed == 1000 || seed == 1002 {
			t.Logf("receipt stat.dist.normal_approx kp=3 seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
	if len(seenCases) != 6 {
		t.Fatalf("expected all 6 (n,p) cases, saw %v", seenCases)
	}
}

func TestAudit006ChiSquarePositiveObservedCounts(t *testing.T) {
	reg, router, gtypes := newW2BridgesHarness(t)
	reQ := regexp.MustCompile(`observed counts ([-\d, ]+) with (\d+) expected counts of (\d+) each`)
	for seed := int64(1000); seed < 2000; seed++ {
		p, err := reg.GenerateContext("stat.test.chi_square", generator.GeneratorContext{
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
		parts := strings.Split(m[1], ",")
		k := mustAtoiW2Bridges(t, m[2])
		exp := mustAtoiW2Bridges(t, m[3])
		if len(parts) != k {
			t.Fatalf("seed %d: observed len %d != k=%d in %q", seed, len(parts), k, p.Question)
		}
		sum := 0
		chi := 0.0
		for _, part := range parts {
			o := mustAtoiW2Bridges(t, part)
			if o < 1 {
				t.Fatalf("seed %d: non-positive observed count %d in %q", seed, o, p.Question)
			}
			sum += o
			d := float64(o - exp)
			chi += d * d / float64(exp)
		}
		if sum != k*exp {
			t.Fatalf("seed %d: observed sum %d != k*expected=%d in %q", seed, sum, k*exp, p.Question)
		}
		want := strconv.FormatFloat(math.Round(chi*1e6)/1e6, 'f', -1, 64)
		res := router.Grade(gtypes["stat.test.chi_square"], p.Answer, want)
		if !res.Correct {
			t.Fatalf("seed %d: chi=%s rejected against %q", seed, want, p.Answer)
		}
		if seed == 1040 {
			t.Logf("receipt stat.test.chi_square seed=%d q=%q a=%q exp=%q graded=%v", seed, p.Question, p.Answer, p.Explanation, res.Correct)
		}
	}
}
