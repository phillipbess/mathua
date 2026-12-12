package trigonometry

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
	"github.com/chuma-beep/mathua/internal/solutions"
)

// Report 456: a triangle whose sides meet at 180 degrees has zero height, and
// interior angles must stay strictly inside (0, 180) with area (1/2) r^2 sin(theta).
func TestSegmentAreaTriangleRespectsAngle(t *testing.T) {
	g := &trigBridgeGen{kind: "segment_area"}
	re := regexp.MustCompile(`two sides of length (\d+) meeting at (\d+) degrees`)
	for i := 0; i < 400; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 2})
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected segment area question: %q", p.Question)
		}
		r, _ := strconv.Atoi(m[1])
		angle, _ := strconv.Atoi(m[2])
		if angle <= 0 || angle >= 180 {
			t.Fatalf("%q uses non-interior triangle angle %d", p.Question, angle)
		}
		want := int(math.Round(0.5 * float64(r*r) * math.Sin(float64(angle)*math.Pi/180)))
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("%q answered %s, want %d", p.Question, p.Answer, want)
		}
	}
}

func TestRightTriangleRatioMatchesStatedSidesAndSolution(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	router := grader.NewRouter()
	defer router.Close()

	g := &rightTriangleGen{}
	re := regexp.MustCompile(`^In a right triangle with sides (\d+), (\d+), (\d+), what is \\\(\\(sin|cos|tan)\\\) of the angle opposite the side of length (\d+)\? \(as a fraction\)$`)
	seenFns := map[string]bool{}

	for i := 0; i < 400; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.5})
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected right triangle question: %q", p.Question)
		}
		s1, _ := strconv.Atoi(m[1])
		s2, _ := strconv.Atoi(m[2])
		hyp, _ := strconv.Atoi(m[3])
		fn := m[4]
		opp, _ := strconv.Atoi(m[5])

		var adj int
		switch opp {
		case s1:
			adj = s2
		case s2:
			adj = s1
		default:
			t.Fatalf("opposite side %d not among legs (%d, %d) in %q", opp, s1, s2, p.Question)
		}
		if opp*opp+adj*adj != hyp*hyp {
			t.Fatalf("sides (%d, %d, %d) are not a right triangle in %q", opp, adj, hyp, p.Question)
		}

		var wantNum, wantDen int
		var wantWords, wrongAns string
		switch fn {
		case "sin":
			wantNum, wantDen = opp, hyp
			wantWords = "opposite over hypotenuse"
			wrongAns = fmt.Sprintf("%d/%d", adj, hyp)
		case "cos":
			wantNum, wantDen = adj, hyp
			wantWords = "adjacent over hypotenuse"
			wrongAns = fmt.Sprintf("%d/%d", opp, hyp)
		case "tan":
			wantNum, wantDen = opp, adj
			wantWords = "opposite over adjacent"
			wrongAns = fmt.Sprintf("%d/%d", adj, adj)
		}
		seenFns[fn] = true

		wantAns := fmt.Sprintf("%d/%d", wantNum, wantDen)
		if p.Answer != wantAns {
			t.Fatalf("%q answered %q, want %q", p.Question, p.Answer, wantAns)
		}
		d := mathutil.GCD(wantNum, wantDen)
		reduced := fmt.Sprintf("%d/%d", wantNum/d, wantDen/d)
		for _, candidate := range []string{wantAns, reduced} {
			if res := router.Grade(grader.GradingSymbolic, p.Answer, candidate); !res.Correct {
				t.Fatalf("Grade(%q, %q) rejected valid ratio for %q: %+v", p.Answer, candidate, p.Question, res)
			}
		}
		if res := router.Grade(grader.GradingSymbolic, p.Answer, wrongAns); res.Correct {
			t.Fatalf("Grade(%q, %q) accepted wrong ratio for %q", p.Answer, wrongAns, p.Question)
		}

		assembled := loader.Assemble("trig.basics.right_triangle", p.Facts, p.Explanation)
		if assembled == p.Explanation {
			t.Fatalf("solution schema did not resolve for facts %v", p.Facts)
		}
		if strings.Contains(assembled, "[[") {
			t.Fatalf("unresolved placeholder in assembled solution: %q", assembled)
		}
		if !strings.Contains(assembled, fmt.Sprintf("for %s it is %s", fn, wantWords)) {
			t.Fatalf("assembled solution names wrong ratio for %s: %q", fn, assembled)
		}
		if !strings.Contains(assembled, fmt.Sprintf("So %s = %s.", fn, wantAns)) {
			t.Fatalf("assembled solution has wrong equation for %s: %q", fn, assembled)
		}
	}

	for _, fn := range []string{"sin", "cos", "tan"} {
		if !seenFns[fn] {
			t.Fatalf("function %s was never generated", fn)
		}
	}
}

func TestArctanExactRadicalGradesEquivalentForms(t *testing.T) {
	router := grader.NewRouter()
	defer router.Close()

	g := &arctanGen{}
	var found *generator.Problem
	for i := 0; i < 400; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 3})
		if strings.Contains(p.Question, `\arctan(x) = 30^{\circ}`) {
			cp := p
			found = &cp
			break
		}
	}
	if found == nil {
		t.Fatal("arctan(x) = 30 deg question was not generated in 400 draws")
	}
	if strings.Contains(found.Answer, `\`) {
		t.Fatalf("arctan answer contains raw LaTeX backslash: %q", found.Answer)
	}
	for _, valid := range []string{"1/sqrt(3)", "sqrt(3)/3"} {
		res := router.Grade(grader.GradingSymbolic, found.Answer, valid)
		if res.Unavailable || (runtime.GOOS == "windows" && strings.Contains(res.Feedback, "SIGALRM")) {
			t.Skipf("SymPy grader unavailable on this platform: %s", res.Feedback)
		}
		if !res.Correct {
			t.Fatalf("Grade(%q, %q) rejected equivalent radical: %+v", found.Answer, valid, res)
		}
	}
	if res := router.Grade(grader.GradingSymbolic, found.Answer, "sqrt(3)"); res.Correct {
		t.Fatalf("Grade(%q, %q) accepted reciprocal", found.Answer, "sqrt(3)")
	}
}
