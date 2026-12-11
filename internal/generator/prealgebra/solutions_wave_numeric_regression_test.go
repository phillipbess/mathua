package prealgebra

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newSolvedWaveRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func formatExactScaled(val, decimals int) string {
	scale := 1
	for range decimals {
		scale *= 10
	}
	whole := val / scale
	frac := val % scale
	if frac == 0 {
		return strconv.Itoa(whole)
	}
	fracStr := strings.TrimRight(fmt.Sprintf("%0*d", decimals, frac), "0")
	return fmt.Sprintf("%d.%s", whole, fracStr)
}

func parseScaledDec(t *testing.T, s string, decimals int) int {
	t.Helper()
	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.Atoi(parts[0])
	if err != nil {
		t.Fatalf("parse whole part of %q: %v", s, err)
	}
	frac := 0
	if len(parts) == 2 {
		f := parts[1]
		if len(f) > decimals {
			t.Fatalf("decimal %q has more than %d fractional digits", s, decimals)
		}
		if len(f) < decimals {
			f += strings.Repeat("0", decimals-len(f))
		}
		frac, err = strconv.Atoi(f)
		if err != nil {
			t.Fatalf("parse frac part of %q: %v", s, err)
		}
	}
	scale := 1
	for range decimals {
		scale *= 10
	}
	return whole*scale + frac
}

func TestRatioOpsTableKP2ExactTerminatingUnitPrice(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`shows (\d+) items for (\d+) dollars\.`)
	for seed := int64(1); seed <= 80; seed++ {
		p, err := reg.GenerateContext("ratio.ops.table", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse prompt %q", seed, p.Question)
		}
		count, _ := strconv.Atoi(m[1])
		cost, _ := strconv.Atoi(m[2])
		if (cost*1000)%count != 0 {
			t.Fatalf("seed %d (%q): unit price %d/%d is not an exact terminating decimal within 3 places", seed, p.Question, cost, count)
		}
		want := formatExactScaled(cost*1000/count, 3)
		if p.Answer != want {
			t.Fatalf("seed %d (%q): answer=%q, want exact %q", seed, p.Question, p.Answer, want)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q: %+v", seed, want, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, fmt.Sprintf("%.3f", float64(cost)/float64(count)+0.5)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted shifted answer", seed)
		}
		wantEq := fmt.Sprintf("%d/%d = %s.", cost, count, want)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("seed %d (%q): missing %q in:\n%s", seed, p.Question, wantEq, p.Explanation)
		}
	}
}

func TestPrealgMeasurePrecisionNoFloatNoise(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP3 := regexp.MustCompile(`between the two measurements (\d+(?:\.\d+)?) and (\d+(?:\.\d+)?)\?`)
	for seed := int64(1); seed <= 80; seed++ {
		p, err := reg.GenerateContext("prealg.measure.precision", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse KP3 prompt %q", seed, p.Question)
		}
		aCents := parseScaledDec(t, m[1], 2)
		bCents := parseScaledDec(t, m[2], 2)
		diffCents := aCents - bCents
		if diffCents < 0 {
			diffCents = -diffCents
		}
		wantDiff := formatExactScaled(diffCents, 2)
		wantSum := formatExactScaled(aCents+bCents, 2)

		if p.Answer != wantDiff {
			t.Fatalf("seed %d (%q): answer=%q, want exact %q", seed, p.Question, p.Answer, wantDiff)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantDiff); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q: %+v", seed, wantDiff, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, formatExactScaled(diffCents+100, 2)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted wrong difference", seed)
		}
		if strings.Contains(p.Explanation, "000000") || strings.Contains(p.Explanation, "999999") {
			t.Fatalf("seed %d (%q): IEEE-754 float noise in:\n%s", seed, p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, "The third given value is "+wantSum+".") {
			t.Fatalf("seed %d (%q): expected exact sum %q in:\n%s", seed, p.Question, wantSum, p.Explanation)
		}
		if !strings.Contains(p.Explanation, "The requested result is "+wantDiff+".") {
			t.Fatalf("seed %d (%q): expected exact diff %q in:\n%s", seed, p.Question, wantDiff, p.Explanation)
		}
	}
}

func TestDecOpsEstimateNoFloatNoise(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP3 := regexp.MustCompile(`exact value of (\d+(?:\.\d+)?) \+ (\d+(?:\.\d+)?)\?`)
	for seed := int64(1); seed <= 80; seed++ {
		p, err := reg.GenerateContext("dec.ops.estimate", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}
		m := reKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse KP3 prompt %q", seed, p.Question)
		}
		aTenths := parseScaledDec(t, m[1], 1)
		bTenths := parseScaledDec(t, m[2], 1)
		wantSum := formatExactScaled(aTenths+bTenths, 1)

		if p.Answer != wantSum {
			t.Fatalf("seed %d (%q): answer=%q, want exact %q", seed, p.Question, p.Answer, wantSum)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantSum); !res.Correct {
			t.Fatalf("seed %d: Router.Grade rejected %q: %+v", seed, wantSum, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, formatExactScaled(aTenths+bTenths+10, 1)); res.Correct {
			t.Fatalf("seed %d: Router.Grade accepted wrong sum", seed)
		}
		if strings.Contains(p.Explanation, "000000") || strings.Contains(p.Explanation, "999999") {
			t.Fatalf("seed %d (%q): IEEE-754 float noise in:\n%s", seed, p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, "The third given value is "+wantSum+".") {
			t.Fatalf("seed %d (%q): expected exact sum %q in:\n%s", seed, p.Question, wantSum, p.Explanation)
		}
	}
}

func TestPrealgIneqCompoundKP3CountsOutsideInterval(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP1 := regexp.MustCompile(`satisfy (\d+) < x < (\d+)\?`)
	reKP2 := regexp.MustCompile(`satisfy (\d+) ≤ x ≤ (\d+)\?`)
	reKP3 := regexp.MustCompile(`1 ≤ x ≤ (\d+) lie outside the open interval (\d+) < x < (\d+)\?`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1); seed <= 25; seed++ {
			p, err := reg.GenerateContext("prealg.ineq.compound", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("kp%d seed %d: generate: %v", kp, seed, err)
			}
			var want int
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 seed %d: parse %q", seed, p.Question)
				}
				lo, _ := strconv.Atoi(m[1])
				hi, _ := strconv.Atoi(m[2])
				for x := lo + 1; x < hi; x++ {
					want++
				}
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 seed %d: parse %q", seed, p.Question)
				}
				lo, _ := strconv.Atoi(m[1])
				hi, _ := strconv.Atoi(m[2])
				for x := lo; x <= hi; x++ {
					want++
				}
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 seed %d: parse %q", seed, p.Question)
				}
				n, _ := strconv.Atoi(m[1])
				lo, _ := strconv.Atoi(m[2])
				hi, _ := strconv.Atoi(m[3])
				inside := 0
				for x := 1; x <= n; x++ {
					if x > lo && x < hi {
						inside++
					} else {
						want++
					}
				}
				falseClaim := fmt.Sprintf("There are %d integers in the interval.", want)
				if strings.Contains(p.Explanation, falseClaim) {
					t.Fatalf("kp3 seed %d (%q): false inside-interval claim %q in:\n%s", seed, p.Question, falseClaim, p.Explanation)
				}
				wantStep := fmt.Sprintf("%d - %d = %d integers lie outside the open interval.", n, inside, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp3 seed %d (%q): missing %q in:\n%s", seed, p.Question, wantStep, p.Explanation)
				}
			}
			wantStr := strconv.Itoa(want)
			if p.Answer != wantStr {
				t.Fatalf("kp%d seed %d (%q): answer=%q, want %q", kp, seed, p.Question, p.Answer, wantStr)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d seed %d: Router.Grade rejected %q", kp, seed, wantStr)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("kp%d seed %d: Router.Grade accepted %d", kp, seed, want+1)
			}
		}
	}
}

func TestArithNegSubtractKP3SubtractingPositiveRule(t *testing.T) {
	reg := newSolvedWaveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reKP1 := regexp.MustCompile(`Compute (\d+) - \(-(\d+)\)\.`)
	reKP2 := regexp.MustCompile(`Compute -(\d+) - \(-(\d+)\)\.`)
	reKP3 := regexp.MustCompile(`Compute -(\d+) - (\d+)\.`)

	for kp := 1; kp <= 3; kp++ {
		for seed := int64(1); seed <= 25; seed++ {
			p, err := reg.GenerateContext("arith.neg.subtract", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("kp%d seed %d: generate: %v", kp, seed, err)
			}
			var want int
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 seed %d: parse %q", seed, p.Question)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				want = a + b
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 seed %d: parse %q", seed, p.Question)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				want = -a + b
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 seed %d: parse %q", seed, p.Question)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				want = -a - b
				if strings.Contains(p.Explanation, "Rewrite subtracting a negative as adding the positive") {
					t.Fatalf("kp3 seed %d (%q): false subtracting-a-negative rule in:\n%s", seed, p.Question, p.Explanation)
				}
				wantEq := fmt.Sprintf("-%d - %d = %d.", a, b, want)
				if !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("kp3 seed %d (%q): missing %q in:\n%s", seed, p.Question, wantEq, p.Explanation)
				}
			}
			wantStr := strconv.Itoa(want)
			if p.Answer != wantStr {
				t.Fatalf("kp%d seed %d (%q): answer=%q, want %q", kp, seed, p.Question, p.Answer, wantStr)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d seed %d: Router.Grade rejected %q", kp, seed, wantStr)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+2)); res.Correct {
				t.Fatalf("kp%d seed %d: Router.Grade accepted %d", kp, seed, want+2)
			}
		}
	}
}
