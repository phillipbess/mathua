package geometry

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestPointsLinesServesSingleChoiceOptions(t *testing.T) {
	for i := 0; i < 50; i++ {
		p := pointsLinesProblem()
		if !strings.Contains(p.Question, "Which of these statements about points, lines and planes is true?") {
			t.Fatalf("stem does not ask for a single true statement: %q", p.Question)
		}
		options := generator.ChoiceOptions(p.Question)
		if len(options) != 4 {
			t.Fatalf("expected four options, got %d in %q", len(options), p.Question)
		}
		found := false
		for _, text := range options {
			if text == p.Answer {
				found = true
			}
		}
		if !found {
			t.Fatalf("answer %q is not one of the served options %v", p.Answer, options)
		}
		if !strings.Contains(p.Explanation, "true") || !strings.Contains(p.Explanation, "false") {
			t.Fatalf("explanation does not mark every statement: %q", p.Explanation)
		}
	}
}

func TestAngleMeasureRenderedSolutionMatchesTarget(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	seen90, seen180 := 0, 0
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(4000 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		var given, target int
		switch {
		case strings.Contains(p.Question, "reach a right angle"):
			if n, _ := fmt.Sscanf(p.Question, "An angle measures %d degrees.", &given); n != 1 {
				t.Fatalf("draw %d: cannot parse given angle from %q", i, p.Question)
			}
			target = 90
			seen90++
		case strings.Contains(p.Question, "reach a straight angle"):
			if n, _ := fmt.Sscanf(p.Question, "An angle measures %d degrees.", &given); n != 1 {
				t.Fatalf("draw %d: cannot parse given angle from %q", i, p.Question)
			}
			target = 180
			seen180++
		case strings.Contains(p.Question, "complementary"):
			if n, _ := fmt.Sscanf(p.Question, "Two angles are complementary, so they sum to 90 degrees. One measures %d degrees.", &given); n != 1 {
				t.Fatalf("draw %d: cannot parse given angle from %q", i, p.Question)
			}
			target = 90
			seen90++
		case strings.Contains(p.Question, "supplementary"):
			if n, _ := fmt.Sscanf(p.Question, "Two angles are supplementary. One measures %d degrees.", &given); n != 1 {
				t.Fatalf("draw %d: cannot parse given angle from %q", i, p.Question)
			}
			target = 180
			seen180++
		default:
			t.Fatalf("draw %d: unexpected prompt %q", i, p.Question)
		}
		want := target - given
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("draw %d: answer = %q, want %d (Q: %s)", i, p.Answer, want, p.Question)
		}
		wantEq := fmt.Sprintf("%d − %d = %d.", target, given, want)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("draw %d: rendered explanation missing %q:\n%s", i, wantEq, p.Explanation)
		}
		if target == 90 && strings.Contains(p.Explanation, "180") {
			t.Fatalf("draw %d: 90-degree prompt rendered 180 in explanation:\n%s", i, p.Explanation)
		}
	}
	if seen90 == 0 || seen180 == 0 {
		t.Fatalf("expected both 90 and 180 cases, got seen90=%d seen180=%d", seen90, seen180)
	}
}
