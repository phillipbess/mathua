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

var coneSlantPromptRe = regexp.MustCompile(`^A cone has radius (\d+) and slant height (\d+)\.`)

func parseConeRadiusAndSlant(question string) (int, int, bool) {
	m := coneSlantPromptRe.FindStringSubmatch(question)
	if len(m) != 3 {
		return 0, 0, false
	}
	r, errR := strconv.Atoi(m[1])
	l, errL := strconv.Atoi(m[2])
	if errR != nil || errL != nil {
		return 0, 0, false
	}
	return r, l, true
}

// TestConeLateralAreaSlantHeightExceedsRadius guards against generating
// impossible right cones whose slant height l is less than or equal to the
// base radius r (which implies h^2 = l^2 - r^2 <= 0).
func TestConeLateralAreaSlantHeightExceedsRadius(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	router := grader.NewRouter()
	defer router.Close()

	cases := []struct {
		conceptID string
		kpOrdinal int
	}{
		{conceptID: "geo.solid.cone", kpOrdinal: 3},
		{conceptID: "geo.solid.curved_surface_area", kpOrdinal: 2},
	}

	const samples = 500
	for _, tc := range cases {
		t.Run(tc.conceptID, func(t *testing.T) {
			seen := make(map[[2]int]bool)
			for i := range samples {
				seed := int64(1000 + i)
				p, err := reg.GenerateContext(tc.conceptID, generator.GeneratorContext{
					Difficulty: float64(i%10) / 10.0,
					Seed:       seed,
					KPOrdinal:  tc.kpOrdinal,
				})
				if err != nil {
					t.Fatalf("seed %d: generate %s: %v", seed, tc.conceptID, err)
				}
				r, l, ok := parseConeRadiusAndSlant(p.Question)
				if !ok {
					t.Fatalf("seed %d: unexpected cone prompt %q", seed, p.Question)
				}
				if r <= 0 || l <= r || l*l-r*r <= 0 {
					t.Fatalf("seed %d: impossible right cone r=%d, l=%d (l^2 - r^2 = %d <= 0) in %q",
						seed, r, l, l*l-r*r, p.Question)
				}
				seen[[2]int{r, l}] = true

				want := strconv.Itoa(r * l)
				if p.Answer != want {
					t.Fatalf("seed %d: r=%d, l=%d: want answer %q, got %q", seed, r, l, want, p.Answer)
				}
				wantStep := fmt.Sprintf("%d x %d = %s", r, l, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("seed %d: explanation %q does not contain %q", seed, p.Explanation, wantStep)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
					t.Fatalf("seed %d: grader rejected %q against %q: %s", seed, want, p.Answer, res.Feedback)
				}
				wrong := strconv.Itoa(r*l + 1)
				if res := router.Grade(grader.GradingNumeric, p.Answer, wrong); res.Correct {
					t.Fatalf("seed %d: grader accepted wrong answer %q for %q", seed, wrong, p.Answer)
				}
			}
			if len(seen) < 50 {
				t.Fatalf("%s: expected wide (r, l) variety, got only %d distinct pairs", tc.conceptID, len(seen))
			}
		})
	}
}
