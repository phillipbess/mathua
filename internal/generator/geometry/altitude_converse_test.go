package geometry

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestTriangleAltitudeKP3DrawsFromAcuteVertex(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	router := grader.NewRouter()
	defer router.Close()

	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("geo.triangle.altitude", generator.GeneratorContext{
			KPOrdinal: 3,
			Seed:      int64(9000 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		if strings.Contains(strings.ToLower(p.Question), "obtuse vertex") {
			t.Fatalf("draw %d: altitude from an obtuse vertex always falls inside the base: %q", i, p.Question)
		}
		if !strings.Contains(p.Question, "drawn from an acute vertex") {
			t.Fatalf("draw %d: expected prompt to specify acute vertex: %q", i, p.Question)
		}
		idx := strings.Index(p.Question, "The base is ")
		if idx < 0 {
			t.Fatalf("draw %d: missing base clause in %q", i, p.Question)
		}
		var base, offset int
		if n, _ := fmt.Sscanf(p.Question[idx:], "The base is %d and the foot lies %d units beyond the nearer endpoint.", &base, &offset); n != 2 || base <= 0 || offset <= 0 {
			t.Fatalf("draw %d: could not parse positive base and offset from %q", i, p.Question)
		}
		want := strconv.Itoa(base + offset)
		res := router.Grade(grader.GradingNumeric, p.Answer, want)
		if !res.Correct {
			t.Fatalf("draw %d: graded answer %q != expected %q (Q: %s)", i, want, p.Answer, p.Question)
		}
		if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
			t.Fatalf("draw %d: unresolved placeholder in explanation:\n%s", i, p.Explanation)
		}
		wantClose := fmt.Sprintf("The requested length is %s.", want)
		if !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
			t.Fatalf("draw %d: explanation must close with %q:\n%s", i, wantClose, p.Explanation)
		}
	}
}

func TestPythagoreanConverseKP2SatisfiesTriangleInequality(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	router := grader.NewRouter()
	defer router.Close()

	seen := map[int]int{}
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("geo.triangle.pythagorean_converse", generator.GeneratorContext{
			KPOrdinal: 2,
			Seed:      int64(9200 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		var s1, s2, s3 int
		if n, _ := fmt.Sscanf(p.Question, "A triangle has sides %d, %d and %d.", &s1, &s2, &s3); n != 3 {
			t.Fatalf("draw %d: could not parse sides from %q", i, p.Question)
		}
		sides := []int{s1, s2, s3}
		sort.Ints(sides)
		a, b, c := sides[0], sides[1], sides[2]
		if a <= 0 || a+b <= c {
			t.Fatalf("draw %d: sides (%d, %d, %d) violate triangle inequality (Q: %s)", i, s1, s2, s3, p.Question)
		}
		cosC := float64(a*a+b*b-c*c) / float64(2*a*b)
		if cosC <= -1.0 || cosC >= 1.0 {
			t.Fatalf("draw %d: degenerate angle cos(C)=%v for sides (%d, %d, %d)", i, cosC, a, b, c)
		}
		angle := math.Acos(cosC)
		wantCode := 3
		if a*a+b*b == c*c {
			wantCode = 1
		} else if angle < math.Pi/2 {
			wantCode = 2
		}
		seen[wantCode]++
		res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantCode))
		if !res.Correct {
			t.Fatalf("draw %d: sides (%d, %d, %d) expected %q, learner %d rejected", i, a, b, c, p.Answer, wantCode)
		}
	}
	for _, code := range []int{1, 2, 3} {
		if seen[code] == 0 {
			t.Fatalf("expected all triangle classifications (1=right, 2=acute, 3=obtuse) to appear, got counts %v", seen)
		}
	}
}
