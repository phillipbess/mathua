package statistics_test

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newTier1AStatHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	statistics.Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func parseCSVInts(t *testing.T, raw string) []int {
	t.Helper()
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			t.Fatalf("parse int %q in %q: %v", part, raw, err)
		}
		out = append(out, v)
	}
	return out
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func kmSurvivalOracle(events []int, censored int) (map[int]int, map[int][2]int, int) {
	sortedEvents := append([]int(nil), events...)
	sort.Ints(sortedEvents)
	atRisk := make(map[int]int, len(sortedEvents))
	surv := make(map[int][2]int, len(sortedEvents))
	num, den := 1, 1
	median := -1
	for _, tVal := range sortedEvents {
		nRisk := 0
		dCount := 0
		for _, ev := range sortedEvents {
			if ev >= tVal {
				nRisk++
			}
			if ev == tVal {
				dCount++
			}
		}
		if censored >= tVal {
			nRisk++
		}
		atRisk[tVal] = nRisk
		num *= nRisk - dCount
		den *= nRisk
		surv[tVal] = [2]int{num, den}
		if median < 0 && 2*num <= den {
			median = tVal
		}
	}
	return atRisk, surv, median
}

func TestTier1AWaveKaplanMeierOracle(t *testing.T) {
	reg, router := newTier1AStatHarness(t)
	baseRE := regexp.MustCompile(`For event times ([0-9,]+) with one censoring at (\d+),`)
	kp1RE := regexp.MustCompile(`numerator of S\((\d+)\) when the survival probability is written with denominator (\d+)`)
	kp2RE := regexp.MustCompile(`at risk just before time (\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1060; seed++ {
			p, err := reg.GenerateContext("stat.infer.kaplan_meier", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed=%d kp=%d generate: %v", seed, kp, err)
			}
			m := baseRE.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("seed=%d kp=%d unexpected question: %q", seed, kp, p.Question)
			}
			events := parseCSVInts(t, m[1])
			censored := mustAtoi(t, m[2])
			atRisk, surv, median := kmSurvivalOracle(events, censored)

			switch kp {
			case 1:
				km := kp1RE.FindStringSubmatch(p.Question)
				if len(km) != 3 {
					t.Fatalf("seed=%d kp=1 unexpected question: %q", seed, p.Question)
				}
				queryT := mustAtoi(t, km[1])
				denom := mustAtoi(t, km[2])
				frac, ok := surv[queryT]
				if !ok {
					t.Fatalf("seed=%d kp=1 query time %d not in events %v", seed, queryT, events)
				}
				if (frac[0]*denom)%frac[1] != 0 {
					t.Fatalf("seed=%d kp=1 exact S(%d)=%d/%d does not have integer numerator with denominator %d (q=%q a=%q ex=%q)",
						seed, queryT, frac[0], frac[1], denom, p.Question, p.Answer, p.Explanation)
				}
				want := (frac[0] * denom) / frac[1]
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want-1)); res.Correct {
					t.Fatalf("seed=%d kp=1 accepted wrong numerator %d for expected %q", seed, want-1, p.Answer)
				}
				if strings.Contains(p.Explanation, "3/4") || !strings.Contains(p.Explanation, "4/5") {
					t.Fatalf("seed=%d kp=1 stale explanation: %q", seed, p.Explanation)
				}
				if seed == 1000 {
					t.Logf("PASS seed=%d kp=1: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			case 2:
				km := kp2RE.FindStringSubmatch(p.Question)
				if len(km) != 2 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				queryT := mustAtoi(t, km[1])
				want := atRisk[queryT]
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want-1)); res.Correct {
					t.Fatalf("seed=%d kp=2 accepted wrong at-risk count %d for expected %q", seed, want-1, p.Answer)
				}
				if !strings.Contains(strings.ToLower(p.Explanation), "four") && !strings.Contains(p.Explanation, strconv.Itoa(want)) {
					t.Fatalf("seed=%d kp=2 stale explanation: %q", seed, p.Explanation)
				}
				if seed == 1001 {
					t.Logf("PASS seed=%d kp=2: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			default:
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(median)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d got=%q q=%q ex=%q", seed, median, p.Answer, p.Question, p.Explanation)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(events[1])); res.Correct {
					t.Fatalf("seed=%d kp=3 accepted wrong median %d for expected %q", seed, events[1], p.Answer)
				}
				if !strings.Contains(p.Explanation, strconv.Itoa(median)) {
					t.Fatalf("seed=%d kp=3 explanation omits median %d: %q", seed, median, p.Explanation)
				}
				if seed == 1002 {
					t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
}

func TestTier1AWaveTriangularOracle(t *testing.T) {
	reg, router := newTier1AStatHarness(t)
	kp1RE := regexp.MustCompile(`minimum (-?\d+), maximum (-?\d+) and mode (-?\d+)\. What is its mean\?`)
	kp2RE := regexp.MustCompile(`minimum (-?\d+) and maximum (-?\d+)\. What is the width of its support\?`)
	kp3RE := regexp.MustCompile(`minimum (-?\d+), maximum (-?\d+) and mean (-?\d+)\. What is its mode\?`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1100; seed++ {
			p, err := reg.GenerateContext("stat.dist.triangular", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed=%d kp=%d generate: %v", seed, kp, err)
			}
			switch kp {
			case 1:
				m := kp1RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=1 unexpected question: %q", seed, p.Question)
				}
				lo, hi, mode := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
				if !(lo < mode && mode < hi) {
					t.Fatalf("seed=%d kp=1 degenerate mode order: min=%d mode=%d max=%d (q=%q)", seed, lo, mode, hi, p.Question)
				}
				if (lo+mode+hi)%3 != 0 {
					t.Fatalf("seed=%d kp=1 non-integer mean (%d+%d+%d)/3 (q=%q a=%q)", seed, lo, mode, hi, p.Question, p.Answer)
				}
				want := (lo + mode + hi) / 3
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if !strings.Contains(p.Explanation, strconv.Itoa(want)) || !strings.Contains(p.Explanation, strconv.Itoa(mode)) {
					t.Fatalf("seed=%d kp=1 explanation mismatch: %q", seed, p.Explanation)
				}
				if seed == 1000 {
					t.Logf("PASS seed=%d kp=1: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			case 2:
				m := kp2RE.FindStringSubmatch(p.Question)
				if len(m) != 3 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				want := mustAtoi(t, m[2]) - mustAtoi(t, m[1])
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q q=%q", seed, want, p.Answer, p.Question)
				}
			default:
				m := kp3RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
				}
				lo, hi, mean := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
				want := 3*mean - lo - hi
				if !(lo < want && want < hi) {
					t.Fatalf("seed=%d kp=3 implied mode %d outside (%d, %d) (q=%q)", seed, want, lo, hi, p.Question)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(hi)); res.Correct {
					t.Fatalf("seed=%d kp=3 accepted max %d as mode %d", seed, hi, want)
				}
				if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
					t.Fatalf("seed=%d kp=3 explanation omits mode %d: %q", seed, want, p.Explanation)
				}
				if seed == 1002 {
					t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
}

func TestTier1AWavePolynomialOracle(t *testing.T) {
	reg, router := newTier1AStatHarness(t)
	degRE := regexp.MustCompile(`degree (\d+) in one variable`)
	kp3RE := regexp.MustCompile(`with (\d+) predictors includes an intercept, each main effect and every pairwise interaction \(no higher-power terms\)`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1060; seed++ {
			p, err := reg.GenerateContext("stat.reg.polynomial", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed=%d kp=%d generate: %v", seed, kp, err)
			}
			switch kp {
			case 1:
				m := degRE.FindStringSubmatch(p.Question)
				if len(m) != 2 {
					t.Fatalf("seed=%d kp=1 unexpected question: %q", seed, p.Question)
				}
				want := mustAtoi(t, m[1]) + 1
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q q=%q", seed, want, p.Answer, p.Question)
				}
			case 2:
				m := degRE.FindStringSubmatch(p.Question)
				if len(m) != 2 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				want := mustAtoi(t, m[1])
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q q=%q", seed, want, p.Answer, p.Question)
				}
			default:
				if strings.Contains(p.Question, "polynomial regression of degree") {
					t.Fatalf("seed=%d kp=3 contradictory polynomial degree prompt: %q (a=%q)", seed, p.Question, p.Answer)
				}
				m := kp3RE.FindStringSubmatch(p.Question)
				if len(m) != 2 {
					t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
				}
				k := mustAtoi(t, m[1])
				// Independently enumerate intercept, main effects and unordered pairs.
				want := 1
				for i := 1; i <= k; i++ {
					want++
					for j := i + 1; j <= k; j++ {
						want++
					}
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
					t.Fatalf("seed=%d kp=3 explanation omits %d: %q", seed, want, p.Explanation)
				}
				if seed == 1000 {
					t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
}

func TestTier1AWaveStemLeafOracle(t *testing.T) {
	reg, router := newTier1AStatHarness(t)
	valsRE := regexp.MustCompile(`holds the values ([0-9,]+)\.`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1100; seed++ {
			p, err := reg.GenerateContext("stat.data.stem_leaf", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed=%d kp=%d generate: %v", seed, kp, err)
			}
			m := valsRE.FindStringSubmatch(p.Question)
			if len(m) != 2 {
				t.Fatalf("seed=%d kp=%d unexpected question: %q", seed, kp, p.Question)
			}
			vals := parseCSVInts(t, m[1])
			sort.Ints(vals)
			n := len(vals)
			switch kp {
			case 1:
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(n)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q", seed, n, p.Answer)
				}
			case 2:
				want := vals[n-1] - vals[0]
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			default:
				var wantStr string
				if n%2 == 1 {
					wantStr = strconv.Itoa(vals[n/2])
				} else {
					sum := vals[n/2-1] + vals[n/2]
					if sum%2 == 0 {
						wantStr = strconv.Itoa(sum / 2)
					} else {
						wantStr = fmt.Sprintf("%.1f", float64(sum)/2.0)
					}
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: n=%d want=%s got=%q q=%q ex=%q",
						seed, n, wantStr, p.Answer, p.Question, p.Explanation)
				}
				if !strings.Contains(p.Explanation, wantStr) {
					t.Fatalf("seed=%d kp=3 explanation omits median %s: %q", seed, wantStr, p.Explanation)
				}
				if seed == 1002 {
					t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
}

func TestTier1AWavePercentileOracle(t *testing.T) {
	reg, router := newTier1AStatHarness(t)
	kp1RE := regexp.MustCompile(`has (\d+) values\. Using the nearest-rank method, what is the position of the (\d+)th percentile\?`)
	kp2RE := regexp.MustCompile(`has (\d+) values: ([0-9,]+)\. Using the nearest-rank method, what is the (\d+)th percentile\?`)
	kp3RE := regexp.MustCompile(`has (\d+) values: ([0-9,]+)\. Using the nearest-rank method, how many values lie (?:strictly )?below the (\d+)th percentile\?`)

	tieCasesChecked := 0
	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1100; seed++ {
			p, err := reg.GenerateContext("stat.data.percentile", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("seed=%d kp=%d generate: %v", seed, kp, err)
			}
			switch kp {
			case 1:
				m := kp1RE.FindStringSubmatch(p.Question)
				if len(m) != 3 {
					t.Fatalf("seed=%d kp=1 unexpected question: %q", seed, p.Question)
				}
				n, pct := mustAtoi(t, m[1]), mustAtoi(t, m[2])
				want := (pct*n + 99) / 100
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			case 2:
				m := kp2RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				n, vals, pct := mustAtoi(t, m[1]), parseCSVInts(t, m[2]), mustAtoi(t, m[3])
				if len(vals) != n {
					t.Fatalf("seed=%d kp=2 len(vals)=%d != n=%d", seed, len(vals), n)
				}
				idx := (pct*n + 99) / 100
				want := vals[idx-1]
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			default:
				m := kp3RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
				}
				n, vals, pct := mustAtoi(t, m[1]), parseCSVInts(t, m[2]), mustAtoi(t, m[3])
				if len(vals) != n {
					t.Fatalf("seed=%d kp=3 len(vals)=%d != n=%d", seed, len(vals), n)
				}
				idx := (pct*n + 99) / 100
				pctVal := vals[idx-1]
				wantBelow := 0
				for _, v := range vals {
					if v < pctVal {
						wantBelow++
					}
				}
				if wantBelow < idx-1 {
					tieCasesChecked++
					if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(idx-1)); res.Correct {
						t.Fatalf("seed=%d kp=3 tie case accepted idx-1=%d instead of strictly below %d (q=%q a=%q)",
							seed, idx-1, wantBelow, p.Question, p.Answer)
					}
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantBelow)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d (idx-1=%d) got=%q q=%q ex=%q",
						seed, wantBelow, idx-1, p.Answer, p.Question, p.Explanation)
				}
				if !strings.Contains(p.Explanation, strconv.Itoa(wantBelow)) {
					t.Fatalf("seed=%d kp=3 explanation omits count %d: %q", seed, wantBelow, p.Explanation)
				}
				if seed == 1000 {
					t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			}
		}
	}
	if tieCasesChecked == 0 {
		t.Fatalf("expected tie cases in 100 percentile KP3 draws, got 0")
	}
}
