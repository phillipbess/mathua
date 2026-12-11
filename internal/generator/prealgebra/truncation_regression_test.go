package prealgebra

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

func newPrealgLearnerFixture(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func assertExactIntNumericGrade(t *testing.T, router *grader.Router, label string, exact *big.Rat, p generator.Problem) string {
	t.Helper()
	if !exact.IsInt() {
		t.Fatalf("%s: prompt %q has non-integer exact answer %s, generator answered %q", label, p.Question, exact.RatString(), p.Answer)
	}
	want := exact.Num().String()
	if p.Answer != want {
		t.Fatalf("%s: prompt %q answered %q, want %q", label, p.Question, p.Answer, want)
	}
	if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
		t.Fatalf("%s: Router.Grade rejected exact answer %q for expected %q: %+v", label, want, p.Answer, res)
	}
	wrong := new(big.Int).Add(exact.Num(), big.NewInt(1)).String()
	if res := router.Grade(grader.GradingNumeric, p.Answer, wrong); res.Correct {
		t.Fatalf("%s: Router.Grade accepted wrong answer %q for expected %q", label, wrong, p.Answer)
	}
	if strings.Contains(p.Explanation, "[[") {
		t.Fatalf("%s: rendered explanation leaked placeholder: %q", label, p.Explanation)
	}
	return want
}

func TestPctFindRateExactPercentNoTruncation(t *testing.T) {
	reg, router := newPrealgLearnerFixture(t)
	re := regexp.MustCompile(`^(\d+) is what percent of (\d+)\?$`)
	diffs := []float64{0.0, 0.2, 0.4, 0.6, 0.8, 1.0}

	for _, diff := range diffs {
		for seed := int64(1); seed <= 60; seed++ {
			p, err := reg.GenerateContext("pct.ops.find_rate", generator.GeneratorContext{Difficulty: diff, Seed: seed})
			if err != nil {
				t.Fatalf("generate diff=%.1f seed=%d: %v", diff, seed, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected question format: %q", p.Question)
			}
			part, _ := strconv.ParseInt(m[1], 10, 64)
			total, _ := strconv.ParseInt(m[2], 10, 64)
			if part <= 0 || total <= 0 || part >= total {
				t.Fatalf("out-of-range part=%d total=%d in %q", part, total, p.Question)
			}
			exact := new(big.Rat).SetFrac(big.NewInt(part*100), big.NewInt(total))
			label := fmt.Sprintf("pct.ops.find_rate diff=%.1f seed=%d", diff, seed)
			want := assertExactIntNumericGrade(t, router, label, exact, p)

			wantStep := fmt.Sprintf("Putting it over 100 gives %s/100, which is %s%%.", want, want)
			wantClose := fmt.Sprintf("So %d is %s%% of %d.", part, want, total)
			if !strings.Contains(p.Explanation, wantStep) || !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("%s: rendered explanation %q missing exact percent %s", label, p.Explanation, want)
			}
		}
	}
}

func TestRatioRateExactUnitRateNoTruncation(t *testing.T) {
	reg, router := newPrealgLearnerFixture(t)
	re := regexp.MustCompile(`^(\d+) miles in (\d+) hours\. What is the rate in miles per hour\?$`)
	diffs := []float64{0.6, 0.8, 1.0, 0.4, 0.2, 0.0}

	for _, diff := range diffs {
		for seed := int64(1); seed <= 60; seed++ {
			p, err := reg.GenerateContext("ratio.ops.rate", generator.GeneratorContext{Difficulty: diff, Seed: seed})
			if err != nil {
				t.Fatalf("generate diff=%.1f seed=%d: %v", diff, seed, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected question format: %q", p.Question)
			}
			dist, _ := strconv.ParseInt(m[1], 10, 64)
			hours, _ := strconv.ParseInt(m[2], 10, 64)
			if dist <= 0 || hours <= 0 {
				t.Fatalf("non-positive dist=%d hours=%d in %q", dist, hours, p.Question)
			}
			exact := new(big.Rat).SetFrac(big.NewInt(dist), big.NewInt(hours))
			label := fmt.Sprintf("ratio.ops.rate diff=%.1f seed=%d", diff, seed)
			want := assertExactIntNumericGrade(t, router, label, exact, p)
			if hours < 2 {
				t.Fatalf("%s: hours=%d should be plural (>= 2) in %q", label, hours, p.Question)
			}

			wantEq := fmt.Sprintf("%d ÷ %d = %s.", dist, hours, want)
			if !strings.Contains(p.Explanation, wantEq) {
				t.Fatalf("%s: rendered explanation %q missing exact equation %q", label, p.Explanation, wantEq)
			}
		}
	}
}

func TestPctSuccessiveExactNoTruncation(t *testing.T) {
	reg, router := newPrealgLearnerFixture(t)
	reKP1 := regexp.MustCompile(`^A price of (\d+) is increased by (\d+)% and then by another (\d+)%\. What is the final price\?$`)
	reKP2 := regexp.MustCompile(`^A price of (\d+) is increased by (\d+)% and then decreased by (\d+)%\. What is the final price\?$`)
	reKP3 := regexp.MustCompile(`^A quantity is increased by (\d+)% and then by (\d+)%\. What is the net percent change\?$`)

	for _, kp := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 120; seed++ {
				p, err := reg.GenerateContext("pct.ops.successive", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp, Seed: seed})
				if err != nil {
					t.Fatalf("generate kp=%d seed=%d: %v", kp, seed, err)
				}
				label := fmt.Sprintf("pct.ops.successive kp=%d seed=%d", kp, seed)
				var exact *big.Rat
				switch kp {
				case 1:
					m := reKP1.FindStringSubmatch(p.Question)
					if m == nil {
						t.Fatalf("%s: unexpected prompt %q", label, p.Question)
					}
					base, _ := strconv.ParseInt(m[1], 10, 64)
					p1, _ := strconv.ParseInt(m[2], 10, 64)
					p2, _ := strconv.ParseInt(m[3], 10, 64)
					exact = new(big.Rat).SetFrac(big.NewInt(base*(100+p1)*(100+p2)), big.NewInt(10000))
				case 2:
					m := reKP2.FindStringSubmatch(p.Question)
					if m == nil {
						t.Fatalf("%s: unexpected prompt %q", label, p.Question)
					}
					base, _ := strconv.ParseInt(m[1], 10, 64)
					p1, _ := strconv.ParseInt(m[2], 10, 64)
					p2, _ := strconv.ParseInt(m[3], 10, 64)
					exact = new(big.Rat).SetFrac(big.NewInt(base*(100+p1)*(100-p2)), big.NewInt(10000))
				default:
					m := reKP3.FindStringSubmatch(p.Question)
					if m == nil {
						t.Fatalf("%s: unexpected prompt %q", label, p.Question)
					}
					p1, _ := strconv.ParseInt(m[1], 10, 64)
					p2, _ := strconv.ParseInt(m[2], 10, 64)
					exact = new(big.Rat).SetFrac(big.NewInt((100+p1)*(100+p2)-10000), big.NewInt(100))
				}

				want := assertExactIntNumericGrade(t, router, label, exact, p)
				wantClose := fmt.Sprintf("The requested result is %s.", want)
				if !strings.Contains(p.Explanation, wantClose) {
					t.Fatalf("%s: rendered explanation %q missing %q", label, p.Explanation, wantClose)
				}

				// Verify intermediate after1 and after2 facts are also exact integers.
				baseFact, _ := strconv.ParseInt(p.Facts["a"], 10, 64)
				p1Fact, _ := strconv.ParseInt(p.Facts["b"], 10, 64)
				p2Fact, _ := strconv.ParseInt(p.Facts["c"], 10, 64)
				after1Exact := new(big.Rat).SetFrac(big.NewInt(baseFact*(100+p1Fact)), big.NewInt(100))
				secondFactor := 100 + p2Fact
				if kp == 2 {
					secondFactor = 100 - p2Fact
				}
				after2Exact := new(big.Rat).SetFrac(big.NewInt(baseFact*(100+p1Fact)*secondFactor), big.NewInt(10000))
				if !after1Exact.IsInt() || p.Facts["after1"] != after1Exact.Num().String() {
					t.Fatalf("%s: fact after1=%q, want exact %s", label, p.Facts["after1"], after1Exact.RatString())
				}
				if !after2Exact.IsInt() || p.Facts["after2"] != after2Exact.Num().String() {
					t.Fatalf("%s: fact after2=%q, want exact %s", label, p.Facts["after2"], after2Exact.RatString())
				}
			}
		})
	}
}
