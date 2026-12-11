package geometry

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newBoundsTestHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(func() { router.Close() })
	return reg, router
}

func TestCircleSecantKP3ObeysPowerTheorem(t *testing.T) {
	reg, router := newBoundsTestHarness(t)
	for i := 0; i < 150; i++ {
		p, err := reg.GenerateContext("geo.circle.secant", generator.GeneratorContext{
			KPOrdinal: 3,
			Seed:      int64(9500 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		var prod, c int
		if n, _ := fmt.Sscanf(p.Question, "Two secants from a point have segment products %d and %d x d.", &prod, &c); n != 2 {
			t.Fatalf("draw %d: secant prompt violates power theorem or format: %q", i, p.Question)
		}
		if c <= 0 || prod <= 0 || prod%c != 0 {
			t.Fatalf("draw %d: secant product %d not evenly divisible by %d (Q: %s)", i, prod, c, p.Question)
		}
		d := prod / c
		if d <= c {
			t.Fatalf("draw %d: whole secant d=%d must exceed external segment c=%d (Q: %s)", i, d, c, p.Question)
		}
		res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(d))
		if !res.Correct {
			t.Fatalf("draw %d: expected %q, learner %d rejected (Q: %s)", i, p.Answer, d, p.Question)
		}
	}
}

func TestSolidEulerObeysSteinitzBounds(t *testing.T) {
	reg, router := newBoundsTestHarness(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 150; i++ {
			p, err := reg.GenerateContext("geo.solid.euler", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(9700 + kp*200 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			var v, e, f, want int
			if kp == 3 {
				if n, _ := fmt.Sscanf(p.Question, "A polyhedron has %d vertices and %d faces.", &v, &f); n != 2 {
					t.Fatalf("kp3 draw %d: unexpected prompt %q", i, p.Question)
				}
				e = v + f - 2
				want = e
			} else {
				if n, _ := fmt.Sscanf(p.Question, "A polyhedron has %d vertices and %d edges.", &v, &e); n != 2 {
					t.Fatalf("kp%d draw %d: unexpected prompt %q", kp, i, p.Question)
				}
				f = 2 - v + e
				want = 2
				if kp == 2 {
					want = f
				}
			}
			if v < 4 || f < 4 || e < 6 || 3*v > 2*e || 3*f > 2*e {
				t.Fatalf("kp%d draw %d: (V=%d, E=%d, F=%d) violates Steinitz bounds (Q: %s)", kp, i, v, e, f, p.Question)
			}
			res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want))
			if !res.Correct {
				t.Fatalf("kp%d draw %d: expected %q, learner %d rejected (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
		}
	}
}

func TestTransformGroupDrawsValidPolygons(t *testing.T) {
	reg, router := newBoundsTestHarness(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 150; i++ {
			p, err := reg.GenerateContext("geo.transform.group", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(10400 + kp*200 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			idx := strings.Index(p.Question, "regular ")
			if idx < 0 {
				t.Fatalf("kp%d draw %d: missing regular polygon phrase in %q", kp, i, p.Question)
			}
			var n int
			if parsed, _ := fmt.Sscanf(p.Question[idx:], "regular %d-gon", &n); parsed != 1 {
				t.Fatalf("kp%d draw %d: could not parse n from %q", kp, i, p.Question)
			}
			if n < 3 {
				t.Fatalf("kp%d draw %d: regular %d-gon is not a polygon (Q: %s)", kp, i, n, p.Question)
			}
			want := n
			if kp == 2 {
				want = 2 * n
			} else if kp == 3 {
				want = 2
			}
			res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want))
			if !res.Correct {
				t.Fatalf("kp%d draw %d: expected %q, learner %d rejected (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
			if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
				t.Fatalf("kp%d draw %d: unresolved placeholder in explanation:\n%s", kp, i, p.Explanation)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("%d sides", n)) {
				t.Fatalf("kp%d draw %d: explanation missing %d sides:\n%s", kp, i, n, p.Explanation)
			}
		}
	}
}
