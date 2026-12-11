package geometry

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

var triangleAnglesQuestionRe = regexp.MustCompile(`^A triangle has angles (-?\d+) and (-?\d+) degrees\. What is the third angle\?$`)

func TestTriangleAnglesAreAlwaysPositive(t *testing.T) {
	loader, err := solutions.Load(filepath.Join("..", "..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	router := grader.NewRouter()
	defer router.Close()

	difficulties := []float64{-0.5, 0.0, 0.2, 0.5, 0.8, 0.9, 1.0, 2.0}
	stems := make(map[string]bool)

	for _, diff := range difficulties {
		for i := 0; i < 150; i++ {
			p, err := reg.GenerateContext("geo.triangle.angles", generator.GeneratorContext{
				Difficulty: diff,
				Seed:       int64(i + 1),
			})
			if err != nil {
				t.Fatalf("generate geo.triangle.angles at diff=%.2f: %v", diff, err)
			}
			stems[p.Question] = true
			verifyTriangleAnglesProblem(t, router, p, diff)
		}
	}

	if len(stems) < 60 {
		t.Errorf("distinct stems = %d, want >= 60", len(stems))
	}
}

func verifyTriangleAnglesProblem(t *testing.T, router *grader.Router, p generator.Problem, diff float64) {
	t.Helper()
	m := triangleAnglesQuestionRe.FindStringSubmatch(p.Question)
	if m == nil {
		t.Fatalf("unexpected question format at diff=%.2f: %q", diff, p.Question)
	}
	a, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatalf("parse angle a in %q: %v", p.Question, err)
	}
	b, err := strconv.Atoi(m[2])
	if err != nil {
		t.Fatalf("parse angle b in %q: %v", p.Question, err)
	}
	wantC := 180 - a - b
	if a <= 0 || b <= 0 || wantC <= 0 {
		t.Fatalf("non-positive triangle angle at diff=%.2f: a=%d b=%d c=%d (q=%q answer=%q)", diff, a, b, wantC, p.Question, p.Answer)
	}

	res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantC))
	if !res.Correct {
		t.Fatalf("router rejected exact third angle %d against %q: %+v", wantC, p.Answer, res)
	}
	wrong := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(wantC+1))
	if wrong.Correct {
		t.Fatalf("router accepted wrong third angle %d against %q", wantC+1, p.Answer)
	}

	checkTriangleAngleFactsAndSchema(t, p, a, b, wantC)
}

func checkTriangleAngleFactsAndSchema(t *testing.T, p generator.Problem, a, b, c int) {
	t.Helper()
	wantFacts := map[string]string{
		"a":   strconv.Itoa(a),
		"b":   strconv.Itoa(b),
		"c":   strconv.Itoa(c),
		"sum": "180",
	}
	for k, v := range wantFacts {
		if got := p.Facts[k]; got != v {
			t.Fatalf("fact %q = %q, want %q for q=%q", k, got, v, p.Question)
		}
	}
	if strings.Contains(p.Explanation, "[[") {
		t.Fatalf("leaked placeholder in explanation: %q", p.Explanation)
	}
	wantStep := fmt.Sprintf("180 \u2212 %d \u2212 %d = %d.", a, b, c)
	wantAns := fmt.Sprintf("The third angle is %d degrees.", c)
	if !strings.Contains(p.Explanation, wantStep) || !strings.Contains(p.Explanation, wantAns) {
		t.Fatalf("rendered schema explanation missing %q or %q: %q", wantStep, wantAns, p.Explanation)
	}
}
