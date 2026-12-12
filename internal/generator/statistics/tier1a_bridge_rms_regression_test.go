package statistics_test

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newBridgeRMSStatHarness(t *testing.T) (*generator.Registry, *grader.Router) {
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

func bridgeRMSAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func formatExactProportionDecimal(x, n int) (string, bool) {
	if 1000%n != 0 {
		return "", false
	}
	milli := x * (1000 / n)
	whole := milli / 1000
	frac := milli % 1000
	s := fmt.Sprintf("%d.%03d", whole, frac)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s, true
}

func TestTier1ABridgeChiSquareIndependenceOracle(t *testing.T) {
	reg, router := newBridgeRMSStatHarness(t)
	kp1RE := regexp.MustCompile(`has (\d+) rows and (\d+) columns`)
	kp2RE := regexp.MustCompile(`total count (\d+)\. One row totals (\d+) and one column totals (\d+)`)
	kp3RE := regexp.MustCompile(`observed count (\d+) and expected count (\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1120; seed++ {
			p, err := reg.GenerateContext("stat.test.chi_square_independence", generator.GeneratorContext{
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
				want := (bridgeRMSAtoi(t, m[1]) - 1) * (bridgeRMSAtoi(t, m[2]) - 1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			case 2:
				m := kp2RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				n := bridgeRMSAtoi(t, m[1])
				row := bridgeRMSAtoi(t, m[2])
				col := bridgeRMSAtoi(t, m[3])
				if row >= n || col >= n {
					t.Fatalf("seed=%d kp=2 invalid margins row=%d col=%d n=%d", seed, row, col, n)
				}
				if (row*col)%n != 0 {
					t.Fatalf("seed=%d kp=2 truncated expected count: (%d x %d) / %d is not integer (q=%q a=%q ex=%q)",
						seed, row, col, n, p.Question, p.Answer, p.Explanation)
				}
				want := (row * col) / n
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q q=%q ex=%q", seed, want, p.Answer, p.Question, p.Explanation)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
					t.Fatalf("seed=%d kp=2 accepted wrong expected count %d", seed, want+1)
				}
				wantEq := fmt.Sprintf("(%d x %d) / %d = %d", row, col, n, want)
				if !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("seed=%d kp=2 explanation %q missing %q", seed, p.Explanation, wantEq)
				}
				if seed == 1001 {
					t.Logf("PASS seed=%d kp=2: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			default:
				m := kp3RE.FindStringSubmatch(p.Question)
				if len(m) != 3 {
					t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
				}
				obs, exp := bridgeRMSAtoi(t, m[1]), bridgeRMSAtoi(t, m[2])
				diff := obs - exp
				if (diff*diff)%exp != 0 {
					t.Fatalf("seed=%d kp=3 non-integer contribution (%d-%d)^2/%d", seed, obs, exp, exp)
				}
				want := (diff * diff) / exp
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			}
		}
	}
}

func TestTier1ABridgeSamplingMethodsOracle(t *testing.T) {
	reg, router := newBridgeRMSStatHarness(t)
	kp1RE := regexp.MustCompile(`list of (\d+) people is sampled systematically by taking every (\d+)th person`)
	kp2RE := regexp.MustCompile(`clusters of (\d+)\. A cluster sample selects (\d+) clusters`)
	kp3RE := regexp.MustCompile(`population of (\d+) has one stratum of (\d+)\. A proportional sample of (\d+)`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1000); seed < 1120; seed++ {
			p, err := reg.GenerateContext("stat.sampling.methods", generator.GeneratorContext{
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
				n, k := bridgeRMSAtoi(t, m[1]), bridgeRMSAtoi(t, m[2])
				if n%k != 0 {
					t.Fatalf("seed=%d kp=1 non-divisible systematic sample: %d %% %d != 0 (q=%q a=%q ex=%q)",
						seed, n, k, p.Question, p.Answer, p.Explanation)
				}
				want := n / k
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=1 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
					t.Fatalf("seed=%d kp=1 accepted wrong sample size %d", seed, want+1)
				}
				wantEq := fmt.Sprintf("%d / %d = %d", n, k, want)
				if !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("seed=%d kp=1 explanation %q missing %q", seed, p.Explanation, wantEq)
				}
				if seed == 1001 {
					t.Logf("PASS seed=%d kp=1: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
				}
			case 2:
				m := kp2RE.FindStringSubmatch(p.Question)
				if len(m) != 3 {
					t.Fatalf("seed=%d kp=2 unexpected question: %q", seed, p.Question)
				}
				want := bridgeRMSAtoi(t, m[1]) * bridgeRMSAtoi(t, m[2])
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=2 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			default:
				m := kp3RE.FindStringSubmatch(p.Question)
				if len(m) != 4 {
					t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
				}
				total, part, sample := bridgeRMSAtoi(t, m[1]), bridgeRMSAtoi(t, m[2]), bridgeRMSAtoi(t, m[3])
				if (part*sample)%total != 0 {
					t.Fatalf("seed=%d kp=3 non-integer stratum allocation %d*%d/%d", seed, part, sample, total)
				}
				want := (part * sample) / total
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("seed=%d kp=3 grade failed: want=%d got=%q", seed, want, p.Answer)
				}
			}
		}
	}
}

func TestTier1ABridgeProportionTestKP1Oracle(t *testing.T) {
	reg, router := newBridgeRMSStatHarness(t)
	kp1RE := regexp.MustCompile(`A sample of (\d+) has (\d+) successes\.`)
	threeDecCount := 0

	for seed := int64(1000); seed < 1200; seed++ {
		p, err := reg.GenerateContext("stat.infer.proportion_test", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed=%d kp=1 generate: %v", seed, err)
		}
		m := kp1RE.FindStringSubmatch(p.Question)
		if len(m) != 3 {
			t.Fatalf("seed=%d kp=1 unexpected question: %q", seed, p.Question)
		}
		n, x := bridgeRMSAtoi(t, m[1]), bridgeRMSAtoi(t, m[2])
		wantDec, ok := formatExactProportionDecimal(x, n)
		if !ok {
			t.Fatalf("seed=%d kp=1 proportion %d/%d does not terminate in <= 3 decimals", seed, x, n)
		}
		if dot := strings.IndexByte(wantDec, '.'); dot >= 0 && len(wantDec)-dot-1 == 3 {
			threeDecCount++
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantDec); !res.Correct {
			t.Fatalf("seed=%d kp=1 exact decimal %s rejected against expected %q (q=%q ex=%q)",
				seed, wantDec, p.Answer, p.Question, p.Explanation)
		}
		frac := fmt.Sprintf("%d/%d", x, n)
		if res := router.Grade(grader.GradingNumeric, p.Answer, frac); !res.Correct {
			t.Fatalf("seed=%d kp=1 exact fraction %s rejected against expected %q", seed, frac, p.Answer)
		}
		if p.Answer != wantDec {
			t.Fatalf("seed=%d kp=1 answer=%q truncated exact decimal %q (ex=%q)", seed, p.Answer, wantDec, p.Explanation)
		}
		wantEq := fmt.Sprintf("%d / %d = %s", x, n, wantDec)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("seed=%d kp=1 explanation %q missing exact equation %q", seed, p.Explanation, wantEq)
		}
		if seed == 1006 {
			t.Logf("PASS seed=%d kp=1: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
		}
	}
	if threeDecCount == 0 {
		t.Fatalf("expected 3-decimal terminating proportions in 200 KP1 draws, got 0")
	}
}

func TestTier1ABridgePairedTKP3Oracle(t *testing.T) {
	reg, router := newBridgeRMSStatHarness(t)
	diffsRE := regexp.MustCompile(`paired study are \[([^\]]+)\]`)

	for seed := int64(1); seed <= 25000; seed++ {
		p, err := reg.GenerateContext("stat.infer.paired", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed=%d kp=3 generate: %v", seed, err)
		}
		if strings.Contains(p.Answer, "NaN") || strings.Contains(p.Answer, "Inf") {
			t.Fatalf("seed=%d kp=3 produced non-finite answer %q (q=%q ex=%q)", seed, p.Answer, p.Question, p.Explanation)
		}
		if strings.Contains(p.Explanation, "NaN") || strings.Contains(p.Explanation, "Inf") {
			t.Fatalf("seed=%d kp=3 produced non-finite explanation %q", seed, p.Explanation)
		}
		m := diffsRE.FindStringSubmatch(p.Question)
		if len(m) != 2 {
			t.Fatalf("seed=%d kp=3 unexpected question: %q", seed, p.Question)
		}
		fields := strings.Fields(m[1])
		if len(fields) != 5 {
			t.Fatalf("seed=%d kp=3 expected 5 diffs, got %d in %q", seed, len(fields), p.Question)
		}
		sum := 0.0
		diffs := make([]float64, 5)
		for i, raw := range fields {
			v := bridgeRMSAtoi(t, raw)
			diffs[i] = float64(v)
			sum += diffs[i]
		}
		mean := sum / 5.0
		ss := 0.0
		for _, d := range diffs {
			ss += (d - mean) * (d - mean)
		}
		if ss <= 0 {
			t.Fatalf("seed=%d kp=3 zero variance diffs=%v (q=%q a=%q)", seed, diffs, p.Question, p.Answer)
		}
		sd := math.Sqrt(ss / 4.0)
		wantT := mean / (sd / math.Sqrt(5.0))
		if seed <= 200 || seed == 7186 {
			if res := router.Grade(grader.GradingNumeric, p.Answer, fmt.Sprintf("%.6f", wantT)); !res.Correct {
				t.Fatalf("seed=%d kp=3 exact t=%.6f rejected against expected %q (q=%q ex=%q)",
					seed, wantT, p.Answer, p.Question, p.Explanation)
			}
		}
		if seed == 7186 {
			t.Logf("PASS seed=%d kp=3: q=%q a=%q ex=%q", seed, p.Question, p.Answer, p.Explanation)
		}
	}
}

func TestTier1ABridgeRMSOracle(t *testing.T) {
	reg, router := newBridgeRMSStatHarness(t)
	rmsRE := regexp.MustCompile(`RMS\) of (\d+) and (\d+)\.`)
	difficulties := []float64{0.2, 0.6, 0.8, 1.0}

	for _, diff := range difficulties {
		for seed := int64(1000); seed < 1150; seed++ {
			p, err := reg.GenerateContext("stat.adv.rms", generator.GeneratorContext{
				Difficulty: diff,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("diff=%.1f seed=%d generate: %v", diff, seed, err)
			}
			m := rmsRE.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("diff=%.1f seed=%d unexpected question: %q", diff, seed, p.Question)
			}
			a, b := bridgeRMSAtoi(t, m[1]), bridgeRMSAtoi(t, m[2])
			sumSq := a*a + b*b
			if sumSq%2 != 0 {
				t.Fatalf("diff=%.1f seed=%d odd sum of squares: %d^2 + %d^2 = %d (q=%q a=%q ex=%q)",
					diff, seed, a, b, sumSq, p.Question, p.Answer, p.Explanation)
			}
			meanSq := sumSq / 2
			want := int(math.Round(math.Sqrt(float64(meanSq))))
			if want*want != meanSq {
				t.Fatalf("diff=%.1f seed=%d non-square meanSq=%d for (%d,%d)", diff, seed, meanSq, a, b)
			}
			if res := router.Grade(grader.GradingSymbolic, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("diff=%.1f seed=%d grade failed: want=%d got=%q q=%q", diff, seed, want, p.Answer, p.Question)
			}
			if res := router.Grade(grader.GradingSymbolic, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("diff=%.1f seed=%d accepted wrong RMS %d for expected %q", diff, seed, want+1, p.Answer)
			}
			wantStep := fmt.Sprintf(`\sqrt{%d} = %d`, meanSq, want)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("diff=%.1f seed=%d explanation %q missing %q", diff, seed, p.Explanation, wantStep)
			}
			if diff == 0.6 && seed == 1004 {
				t.Logf("PASS diff=%.1f seed=%d: q=%q a=%q ex=%q", diff, seed, p.Question, p.Answer, p.Explanation)
			}
		}
	}
}
