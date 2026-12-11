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

func loadTessellationRegistry(t *testing.T) *generator.Registry {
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

func checkTessellationGrades(t *testing.T, router *grader.Router, typ grader.GradingType, expected, learner, label string) {
	t.Helper()
	res := router.Grade(typ, expected, learner)
	if res.Unavailable {
		t.Fatalf("%s: grader unavailable", label)
	}
	if !res.Correct {
		t.Fatalf("%s: learner input %q rejected against expected %q", label, learner, expected)
	}
}

func TestPolygonTessellationInteriorAnglesAreExact(t *testing.T) {
	reg := loadTessellationRegistry(t)
	typ := grader.GradingType(geometryShippedTypes(t)["geo.polygon.tessellation"])
	router := grader.NewRouter()
	defer router.Close()

	reKP1 := regexp.MustCompile(`interior angles of a (\d+)-gon\?`)
	reKP2 := regexp.MustCompile(`regular (\d+)-gon\?`)
	reKP3 := regexp.MustCompile(`has (\d+) regular (\d+)-gons meeting`)

	seen := map[int]map[string]bool{1: {}, 2: {}, 3: {}}

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p, err := reg.GenerateContext("geo.polygon.tessellation", generator.GeneratorContext{
				Difficulty: float64(i%10) / 9.0,
				KPOrdinal:  kp,
				Seed:       int64(kp*3000 + i + 1),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate failed: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("kp%d draw %d: leaked placeholder in %q", kp, i, p.Explanation)
			}
			var n, used int
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 draw %d: unexpected question %q", i, p.Question)
				}
				n, _ = strconv.Atoi(m[1])
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 draw %d: unexpected question %q", i, p.Question)
				}
				n, _ = strconv.Atoi(m[1])
			case 3:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 draw %d: unexpected question %q", i, p.Question)
				}
				used, _ = strconv.Atoi(m[1])
				n, _ = strconv.Atoi(m[2])
			}
			if n < 3 || 360%n != 0 {
				t.Fatalf("kp%d draw %d: regular %d-gon has non-integer interior angle", kp, i, n)
			}
			nFact, _ := strconv.Atoi(p.Facts["a"])
			sumFact, _ := strconv.Atoi(p.Facts["b"])
			angleFact, _ := strconv.Atoi(p.Facts["c"])
			if nFact != n || sumFact != (n-2)*180 || n*angleFact != sumFact {
				t.Fatalf("kp%d draw %d: facts a=%d b=%d c=%d violate exact angle sum for n=%d", kp, i, nFact, sumFact, angleFact, n)
			}
			for _, want := range []string{
				fmt.Sprintf("The first given value is %d.", n),
				fmt.Sprintf("The second given value is %d.", sumFact),
				fmt.Sprintf("The third given value is %d.", angleFact),
				fmt.Sprintf("The requested result is %s.", p.Answer),
			} {
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp%d draw %d: explanation %q missing %q", kp, i, p.Explanation, want)
				}
			}
			ans, err := strconv.Atoi(p.Answer)
			if err != nil {
				t.Fatalf("kp%d draw %d: non-integer answer %q", kp, i, p.Answer)
			}
			switch kp {
			case 1:
				if ans != (n-2)*180 {
					t.Fatalf("kp1 draw %d: n=%d sum graded %d", i, n, ans)
				}
				checkTessellationGrades(t, router, typ, p.Answer, strconv.Itoa((n-2)*180), "tessellation kp1")
			case 2:
				if n*ans != (n-2)*180 {
					t.Fatalf("kp2 draw %d: n=%d interior angle graded %d (%d*%d != %d)", i, n, ans, n, ans, (n-2)*180)
				}
				exact := fmt.Sprintf("%.6f", float64((n-2)*180)/float64(n))
				checkTessellationGrades(t, router, typ, p.Answer, exact, "tessellation kp2")
			case 3:
				if used < 1 || used*angleFact >= 360 || ans+used*angleFact != 360 {
					t.Fatalf("kp3 draw %d: used=%d n=%d angle=%d graded remainder %d", i, used, n, angleFact, ans)
				}
				checkTessellationGrades(t, router, typ, p.Answer, strconv.Itoa(360-used*angleFact), "tessellation kp3")
			}
			seen[kp][p.Question] = true
		}
	}
	if len(seen[1]) < 10 || len(seen[2]) < 10 || len(seen[3]) < 8 {
		t.Fatalf("tessellation variety collapsed: kp1=%d kp2=%d kp3=%d", len(seen[1]), len(seen[2]), len(seen[3]))
	}
}
