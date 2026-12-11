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

func loadAngleBisectorRegistry(t *testing.T) *generator.Registry {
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

func assertAngleBisectorGrades(t *testing.T, router *grader.Router, typ grader.GradingType, expected, learner, label string) {
	t.Helper()
	res := router.Grade(typ, expected, learner)
	if res.Unavailable {
		t.Fatalf("%s: grader unavailable", label)
	}
	if !res.Correct {
		t.Fatalf("%s: learner input %q rejected against expected %q", label, learner, expected)
	}
}

func checkAngleBisectorKP2(t *testing.T, router *grader.Router, typ grader.GradingType, p generator.Problem, ans, draw int) {
	t.Helper()
	reKP2 := regexp.MustCompile(`The adjacent sides are (\d+) and (\d+), and the segment next to the first side is (\d+)\.`)
	m := reKP2.FindStringSubmatch(p.Question)
	if m == nil {
		t.Fatalf("kp2 draw %d: unexpected question %q", draw, p.Question)
	}
	side1, _ := strconv.Atoi(m[1])
	side2, _ := strconv.Atoi(m[2])
	seg, _ := strconv.Atoi(m[3])

	if side1 <= 0 || side2 <= 0 || seg <= 0 || ans <= 0 {
		t.Fatalf("kp2 draw %d: non-positive lengths side1=%d side2=%d seg=%d ans=%d", draw, side1, side2, seg, ans)
	}
	if side1*ans != side2*seg {
		t.Fatalf("kp2 draw %d: proportion %d/%d != %d/%d", draw, side1, side2, seg, ans)
	}
	opp := seg + ans
	if opp >= side1+side2 || side1+opp <= side2 || side2+opp <= side1 {
		t.Fatalf("kp2 draw %d: triangle inequality violated for sides (%d, %d, %d+%d=%d)", draw, side1, side2, seg, ans, opp)
	}
	wantEq := fmt.Sprintf("%d/%d = %d/x, so x = %d.", side1, side2, seg, ans)
	if !strings.Contains(p.Explanation, wantEq) {
		t.Fatalf("kp2 draw %d: explanation %q missing %q", draw, p.Explanation, wantEq)
	}
	if strings.Contains(p.Explanation, fmt.Sprintf("= x/%d", seg)) {
		t.Fatalf("kp2 draw %d: explanation %q uses inverted ratio", draw, p.Explanation)
	}
	exact := fmt.Sprintf("%.6f", float64(side2*seg)/float64(side1))
	assertAngleBisectorGrades(t, router, typ, p.Answer, exact, "angle_bisector kp2")
}

func TestAngleBisectorAllKPs(t *testing.T) {
	reg := loadAngleBisectorRegistry(t)
	typ := grader.GradingType(geometryShippedTypes(t)["geo.triangle.angle_bisector"])
	router := grader.NewRouter()
	defer router.Close()

	reKP1 := regexp.MustCompile(`An angle of (\d+) degrees is bisected\.`)
	reKP3 := regexp.MustCompile(`lengths (\d+) and (\d+)\.`)
	seenKP2 := map[string]bool{}

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p, err := reg.GenerateContext("geo.triangle.angle_bisector", generator.GeneratorContext{
				Difficulty: float64(i%10) / 9.0,
				KPOrdinal:  kp,
				Seed:       int64(kp*4000 + i + 1),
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
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 draw %d: unexpected question %q", i, p.Question)
				}
				total, _ := strconv.Atoi(m[1])
				if total%2 != 0 || 2*ans != total {
					t.Fatalf("kp1 draw %d: angle %d bisected to %d", i, total, ans)
				}
				want := fmt.Sprintf("%d / 2 = %d.", total, ans)
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp1 draw %d: explanation %q missing %q", i, p.Explanation, want)
				}
				assertAngleBisectorGrades(t, router, typ, p.Answer, strconv.Itoa(ans), "angle_bisector kp1")
			case 2:
				checkAngleBisectorKP2(t, router, typ, p, ans, i)
				seenKP2[p.Question] = true
			case 3:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 draw %d: unexpected question %q", i, p.Question)
				}
				s1, _ := strconv.Atoi(m[1])
				s2, _ := strconv.Atoi(m[2])
				if ans != s1+s2 {
					t.Fatalf("kp3 draw %d: %d + %d graded %d", i, s1, s2, ans)
				}
				want := fmt.Sprintf("%d + %d = %d.", s1, s2, ans)
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp3 draw %d: explanation %q missing %q", i, p.Explanation, want)
				}
				assertAngleBisectorGrades(t, router, typ, p.Answer, strconv.Itoa(s1+s2), "angle_bisector kp3")
			}
		}
	}
	if len(seenKP2) < 100 {
		t.Fatalf("angle_bisector kp2 variety collapsed: only %d distinct stems in 300 draws", len(seenKP2))
	}
}
