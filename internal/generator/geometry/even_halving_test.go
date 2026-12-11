package geometry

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

func testRegistryWithSolutions(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func assertGradesNumeric(t *testing.T, router *grader.Router, typ grader.GradingType, learner, expected, label string) {
	t.Helper()
	res := router.Grade(typ, learner, expected)
	if res.Unavailable {
		t.Fatalf("%s: grader unavailable", label)
	}
	if !res.Correct {
		t.Fatalf("%s: learner input %q rejected against answer %q", label, learner, expected)
	}
}

func TestSphereDiameterHalvingIsExact(t *testing.T) {
	reg := testRegistryWithSolutions(t)
	typ := grader.GradingType(geometryShippedTypes(t)["geo.solid.sphere"])
	router := grader.NewRouter()
	defer router.Close()

	reRadius := regexp.MustCompile(`A sphere has radius (\d+)\.`)
	reDiameter := regexp.MustCompile(`A sphere has diameter (\d+)\.`)
	seenKP3 := map[int]bool{}

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 200; i++ {
			p, err := reg.GenerateContext("geo.solid.sphere", generator.GeneratorContext{
				Difficulty: float64(i%10) / 9.0,
				KPOrdinal:  kp,
				Seed:       int64(kp*1000 + i + 1),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate failed: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("kp%d draw %d: leaked placeholder in %q", kp, i, p.Explanation)
			}
			ans, err := strconv.Atoi(p.Answer)
			if err != nil {
				t.Fatalf("kp%d draw %d: non-integer answer %q", kp, i, p.Answer)
			}
			switch kp {
			case 1:
				m := reRadius.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 draw %d: unexpected question %q", i, p.Question)
				}
				r, _ := strconv.Atoi(m[1])
				if (4*r*r*r)%3 != 0 || 4*r*r*r/3 != ans {
					t.Fatalf("kp1 draw %d: r=%d gave volume/pi=%d", i, r, ans)
				}
				wantStep := fmt.Sprintf("4 x %d^3 / 3 = %d.", r, ans)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 draw %d: explanation %q missing %q", i, p.Explanation, wantStep)
				}
				assertGradesNumeric(t, router, typ, strconv.Itoa(ans), p.Answer, "sphere kp1")
			case 2:
				m := reRadius.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 draw %d: unexpected question %q", i, p.Question)
				}
				r, _ := strconv.Atoi(m[1])
				if 4*r*r != ans {
					t.Fatalf("kp2 draw %d: r=%d gave surface area/pi=%d", i, r, ans)
				}
				wantStep := fmt.Sprintf("4 x %d^2 = %d.", r, ans)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp2 draw %d: explanation %q missing %q", i, p.Explanation, wantStep)
				}
				assertGradesNumeric(t, router, typ, strconv.Itoa(ans), p.Answer, "sphere kp2")
			case 3:
				m := reDiameter.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 draw %d: unexpected question %q", i, p.Question)
				}
				d, _ := strconv.Atoi(m[1])
				if d <= 0 || d%2 != 0 {
					t.Fatalf("kp3 draw %d: odd or non-positive diameter %d truncates integer halving", i, d)
				}
				if 2*ans != d {
					t.Fatalf("kp3 draw %d: diameter %d graded radius %d (2*%d != %d)", i, d, ans, ans, d)
				}
				wantStep := fmt.Sprintf("%d / 2 = %d.", d, ans)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp3 draw %d: explanation %q missing %q", i, p.Explanation, wantStep)
				}
				exactHalf := fmt.Sprintf("%.1f", float64(d)/2.0)
				assertGradesNumeric(t, router, typ, exactHalf, p.Answer, "sphere kp3")
				seenKP3[d] = true
			}
		}
	}
	if len(seenKP3) < 12 {
		t.Fatalf("sphere kp3 variety collapsed: only %d distinct diameters in 200 draws", len(seenKP3))
	}
}

func TestPolarCurveHalvingIsExact(t *testing.T) {
	reg := testRegistryWithSolutions(t)
	typ := grader.GradingType(geometryShippedTypes(t)["geo.coord.polar_curve"])
	router := grader.NewRouter()
	defer router.Close()

	reTwoA := regexp.MustCompile(`2a=(\d+)`)
	seenTwoA := map[int]bool{}

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 200; i++ {
			p, err := reg.GenerateContext("geo.coord.polar_curve", generator.GeneratorContext{
				Difficulty: float64(i%10) / 9.0,
				KPOrdinal:  kp,
				Seed:       int64(kp*2000 + i + 1),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate failed: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("kp%d draw %d: leaked placeholder in %q", kp, i, p.Explanation)
			}
			m := reTwoA.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d draw %d: unexpected question %q", kp, i, p.Question)
			}
			twoa, _ := strconv.Atoi(m[1])
			if twoa <= 0 || twoa%2 != 0 {
				t.Fatalf("kp%d draw %d: odd or non-positive 2a=%d truncates integer halving", kp, i, twoa)
			}
			rFact, err := strconv.Atoi(p.Facts["r"])
			if err != nil {
				t.Fatalf("kp%d draw %d: invalid fact r=%q", kp, i, p.Facts["r"])
			}
			twoaFact, err := strconv.Atoi(p.Facts["twoa"])
			if err != nil {
				t.Fatalf("kp%d draw %d: invalid fact twoa=%q", kp, i, p.Facts["twoa"])
			}
			if twoaFact != twoa || 2*rFact != twoa {
				t.Fatalf("kp%d draw %d: facts twoa=%d r=%d disagree with question 2a=%d", kp, i, twoaFact, rFact, twoa)
			}
			wantTwice := fmt.Sprintf("Twice the radius is %d.", twoa)
			wantRadius := fmt.Sprintf("The radius is %d.", rFact)
			if !strings.Contains(p.Explanation, wantTwice) || !strings.Contains(p.Explanation, wantRadius) {
				t.Fatalf("kp%d draw %d: rendered explanation %q missing %q or %q", kp, i, p.Explanation, wantTwice, wantRadius)
			}
			ans, err := strconv.Atoi(p.Answer)
			if err != nil {
				t.Fatalf("kp%d draw %d: non-integer answer %q", kp, i, p.Answer)
			}
			switch kp {
			case 1:
				if 2*ans != twoa {
					t.Fatalf("kp1 draw %d: 2a=%d graded a=%d (2*%d != %d)", i, twoa, ans, ans, twoa)
				}
				exactHalf := fmt.Sprintf("%.1f", float64(twoa)/2.0)
				assertGradesNumeric(t, router, typ, exactHalf, p.Answer, "polar_curve kp1")
				seenTwoA[twoa] = true
			case 2:
				if ans != twoa {
					t.Fatalf("kp2 draw %d: 2a=%d graded %d", i, twoa, ans)
				}
				assertGradesNumeric(t, router, typ, strconv.Itoa(twoa), p.Answer, "polar_curve kp2")
			case 3:
				if ans != 2 {
					t.Fatalf("kp3 draw %d: coefficient graded %d, want 2", i, ans)
				}
				assertGradesNumeric(t, router, typ, "2", p.Answer, "polar_curve kp3")
			}
		}
	}
	if len(seenTwoA) < 40 {
		t.Fatalf("polar_curve kp1 variety collapsed: only %d distinct even 2a values in 200 draws", len(seenTwoA))
	}
}
