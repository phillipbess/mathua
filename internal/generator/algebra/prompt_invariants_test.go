package algebra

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

func loadLiveAlgebraRegistry(t *testing.T) (*generator.Registry, *solutions.Loader) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg, loader
}

// TestFundamentalTheoremKP2RealPolynomialParity verifies that KP2 of
// alg.poly.fundamental_theorem only asks about real polynomials that can exist
// under the Complex Conjugate Root Theorem (nonreal root count strictly even
// and at least 2) and states multiplicity for the real roots as well.
func TestFundamentalTheoremKP2RealPolynomialParity(t *testing.T) {
	reg, _ := loadLiveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reLoose := regexp.MustCompile(`A real polynomial of degree (\d+) has exactly (\d+) real roots?`)
	reStrict := regexp.MustCompile(`^A real polynomial of degree (\d+) has exactly (\d+) real roots?, counted with multiplicity\. How many nonreal roots does it have, counted with multiplicity\?`)

	pairs := map[[2]int]bool{}
	for i := 0; i < 400; i++ {
		ctx := generator.GeneratorContext{
			Difficulty: float64(i%10) / 10.0,
			Seed:       int64(1000 + i),
			KPOrdinal:  2,
		}
		p, err := reg.GenerateContext("alg.poly.fundamental_theorem", ctx)
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := reLoose.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected KP2 prompt: %q", p.Question)
		}
		n, _ := strconv.Atoi(m[1])
		k, _ := strconv.Atoi(m[2])
		nonreal := n - k
		if nonreal < 2 || nonreal%2 != 0 {
			t.Fatalf("impossible real polynomial in prompt %q: degree=%d real=%d leaves %d nonreal roots (must be even and >= 2)", p.Question, n, k, nonreal)
		}
		if !reStrict.MatchString(p.Question) {
			t.Fatalf("prompt omits multiplicity for real roots: %q", p.Question)
		}
		if (k == 1 && strings.Contains(p.Question, "1 real roots")) || (k > 1 && strings.Contains(p.Question, "real root,")) {
			t.Fatalf("singular/plural mismatch for k=%d in prompt %q", k, p.Question)
		}
		want := strconv.Itoa(nonreal)
		if p.Answer != want {
			t.Fatalf("prompt %q: answer=%q, want %q", p.Question, p.Answer, want)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, want); !res.Correct {
			t.Fatalf("router rejected exact answer %q for %q: %+v", want, p.Question, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(nonreal+1)); res.Correct {
			t.Fatalf("router accepted wrong answer %d for %q", nonreal+1, p.Question)
		}
		if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
			t.Fatalf("unresolved placeholders %v in %q", left, p.Explanation)
		}
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("explanation %q does not state answer %q", p.Explanation, want)
		}
		pairs[[2]int{n, k}] = true
	}
	if len(pairs) < 20 {
		t.Fatalf("expected at least 20 distinct (n, k) pairs in KP2, got %d", len(pairs))
	}
}

type conicKind struct {
	isCircle    bool
	isEllipse   bool
	isParabola  bool
	isHyperbola bool
}

var (
	reConicCircle    = regexp.MustCompile(`^x\^2 \+ y\^2 = (\d+)$`)
	reConicEllipse   = regexp.MustCompile(`^x\^2/(\d+) \+ y\^2/(\d+) = 1$`)
	reConicHyperbola = regexp.MustCompile(`^x\^2/(\d+) - y\^2/(\d+) = 1$`)
	reConicParabola  = regexp.MustCompile(`^y = -?\d*x\^2(?: [+-] \d*x)?(?: [+-] \d+)?$`)
)

func classifyConicEquation(eq string) (conicKind, error) {
	eq = strings.TrimSpace(eq)
	if m := reConicCircle.FindStringSubmatch(eq); m != nil {
		r2, _ := strconv.Atoi(m[1])
		if r2 <= 0 {
			return conicKind{}, fmt.Errorf("non-positive circle radius squared in %q", eq)
		}
		// Every circle is also an ellipse (eccentricity 0).
		return conicKind{isCircle: true, isEllipse: true}, nil
	}
	if m := reConicEllipse.FindStringSubmatch(eq); m != nil {
		a2, _ := strconv.Atoi(m[1])
		b2, _ := strconv.Atoi(m[2])
		if a2 <= 0 || b2 <= 0 {
			return conicKind{}, fmt.Errorf("non-positive ellipse denominators in %q", eq)
		}
		return conicKind{isCircle: a2 == b2, isEllipse: true}, nil
	}
	if m := reConicHyperbola.FindStringSubmatch(eq); m != nil {
		a2, _ := strconv.Atoi(m[1])
		b2, _ := strconv.Atoi(m[2])
		if a2 <= 0 || b2 <= 0 {
			return conicKind{}, fmt.Errorf("non-positive hyperbola denominators in %q", eq)
		}
		return conicKind{isHyperbola: true}, nil
	}
	if reConicParabola.MatchString(eq) {
		return conicKind{isParabola: true}, nil
	}
	return conicKind{}, fmt.Errorf("unrecognized conic equation %q", eq)
}

func extractConicEquations(q string) ([]string, error) {
	idx := strings.Index(q, "(a) ")
	if idx < 0 {
		return nil, fmt.Errorf("missing (a) marker in %q", q)
	}
	body := strings.TrimSuffix(strings.TrimSpace(q[idx:]), "(enter a number)")
	body = strings.TrimSpace(body)
	var eqs []string
	for ch := byte('a'); ch <= 'h'; ch++ {
		marker := fmt.Sprintf("(%c) ", ch)
		start := strings.Index(body, marker)
		if start < 0 {
			return nil, fmt.Errorf("missing %s in %q", marker, q)
		}
		rest := body[start+len(marker):]
		if ch < 'h' {
			nextMarker := fmt.Sprintf(" (%c) ", ch+1)
			end := strings.Index(rest, nextMarker)
			if end < 0 {
				return nil, fmt.Errorf("missing %s in %q", nextMarker, q)
			}
			rest = rest[:end]
		}
		eqs = append(eqs, strings.TrimSpace(rest))
	}
	return eqs, nil
}

// TestConicClassifyEllipseExcludesCircleDistractors parses all 8 equations from
// the displayed prompt, classifies each mathematically (where every circle is
// an ellipse) and verifies that ellipse questions never include circle
// equations as non-ellipse distractors.
func TestConicClassifyEllipseExcludesCircleDistractors(t *testing.T) {
	reg, _ := loadLiveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reTarget := regexp.MustCompile(`How many of these equations represent an? (circle|ellipse|parabola|hyperbola)\?`)
	countsByTarget := map[string]int{}

	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("alg.conic.classify", generator.GeneratorContext{Seed: int64(2000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		tm := reTarget.FindStringSubmatch(p.Question)
		if tm == nil {
			t.Fatalf("missing target class in %q", p.Question)
		}
		target := tm[1]
		countsByTarget[target]++

		eqs, err := extractConicEquations(p.Question)
		if err != nil {
			t.Fatalf("parse equations: %v", err)
		}
		want := 0
		for _, eq := range eqs {
			kind, err := classifyConicEquation(eq)
			if err != nil {
				t.Fatalf("classify %q in %q: %v", eq, p.Question, err)
			}
			if target == "ellipse" && kind.isCircle {
				t.Fatalf("ellipse question includes circle distractor %q in %q (explanation: %q)", eq, p.Question, p.Explanation)
			}
			switch target {
			case "circle":
				if kind.isCircle {
					want++
				}
			case "ellipse":
				if kind.isEllipse {
					want++
				}
			case "parabola":
				if kind.isParabola {
					want++
				}
			case "hyperbola":
				if kind.isHyperbola {
					want++
				}
			}
		}
		wantStr := strconv.Itoa(want)
		if p.Answer != wantStr {
			t.Fatalf("target=%s prompt=%q: answer=%q, independent oracle=%q", target, p.Question, p.Answer, wantStr)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
			t.Fatalf("router rejected exact count %q for %q: %+v", wantStr, p.Question, res)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("router accepted wrong count %d for %q", want+1, p.Question)
		}
		if strings.Contains(p.Explanation, "a ellipse") {
			t.Errorf("ungrammatical article in explanation: %q", p.Explanation)
		}
		if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
			t.Fatalf("unresolved placeholders %v in %q", left, p.Explanation)
		}
	}
	for _, cls := range []string{"circle", "ellipse", "parabola", "hyperbola"} {
		if countsByTarget[cls] < 20 {
			t.Fatalf("expected at least 20 draws for target %s, got %v", cls, countsByTarget)
		}
	}
}

var reGaussianEqs = regexp.MustCompile(`\$(\d+)x \+ (\d+)y = (-?\d+)\$,\s*\$(\d+)x \+ (\d+)y = (-?\d+)\$`)

type gaussianSystem struct {
	a, b, e1 int
	c, d, e2 int
}

func checkGaussianSolveBranch(t *testing.T, router *grader.Router, p generator.Problem, s gaussianSystem) {
	t.Helper()
	det := s.a*s.d - s.b*s.c
	if det == 0 {
		t.Fatalf("singular system in %q", p.Question)
	}
	numX := s.e1*s.d - s.b*s.e2
	numY := s.a*s.e2 - s.e1*s.c
	if numX%det != 0 || numY%det != 0 {
		t.Fatalf("non-integer solution in %q", p.Question)
	}
	x, y := numX/det, numY/det
	want := fmt.Sprintf("(%d,%d)", x, y)
	if p.Answer != want {
		t.Fatalf("solve prompt %q: answer=%q, want %q", p.Question, p.Answer, want)
	}
	if res := router.Grade(grader.GradingTuple, p.Answer, want); !res.Correct {
		t.Fatalf("router rejected exact tuple %q: %+v", want, res)
	}
	if res := router.Grade(grader.GradingTuple, p.Answer, fmt.Sprintf("(%d,%d)", x+1, y)); res.Correct {
		t.Fatalf("router accepted wrong tuple for %q", p.Question)
	}
}

func checkGaussianRowOpBranch(t *testing.T, router *grader.Router, p generator.Problem, s gaussianSystem) {
	t.Helper()
	if !strings.Contains(p.Question, `R_2 - k R_1`) || !strings.Contains(p.Question, "keep row 1 unchanged") || !strings.Contains(p.Question, "do not scale or swap rows") {
		t.Fatalf("row-echelon prompt does not uniquely specify the row operation: %q", p.Question)
	}
	if s.a == 0 || s.c%s.a != 0 {
		t.Fatalf("row-operation multiplier c/a is not an integer for a=%d c=%d in %q", s.a, s.c, p.Question)
	}
	k := s.c / s.a
	r2x := s.c - k*s.a
	r2y := s.d - k*s.b
	r2c := s.e2 - k*s.e1
	if r2x != 0 || r2y == 0 {
		t.Fatalf("row operation did not yield valid upper-triangular pivot: row2=(%d,%d,%d) for %q", r2x, r2y, r2c, p.Question)
	}
	// Independently confirm the reduced system has the exact same unique solution.
	if r2c%r2y != 0 {
		t.Fatalf("reduced row 2 does not give integer y: %d / %d", r2c, r2y)
	}
	y := r2c / r2y
	if (s.e1-s.b*y)%s.a != 0 {
		t.Fatalf("back-substitution does not give integer x for %q", p.Question)
	}
	x := (s.e1 - s.b*y) / s.a
	if s.a*x+s.b*y != s.e1 || s.c*x+s.d*y != s.e2 {
		t.Fatalf("reduced solution (%d,%d) fails original equations in %q", x, y, p.Question)
	}

	want := fmt.Sprintf("%d,%d,%d,0,%d,%d", s.a, s.b, s.e1, r2y, r2c)
	if p.Answer != want {
		t.Fatalf("prompt %q: answer=%q, want %q", p.Question, p.Answer, want)
	}
	if res := router.Grade(grader.GradingTuple, p.Answer, want); !res.Correct {
		t.Fatalf("router rejected exact 6-tuple %q: %+v", want, res)
	}
	spaced := fmt.Sprintf("%d, %d, %d, 0, %d, %d", s.a, s.b, s.e1, r2y, r2c)
	if res := router.Grade(grader.GradingTuple, p.Answer, spaced); !res.Correct {
		t.Fatalf("router rejected spaced 6-tuple %q: %+v", spaced, res)
	}
	scaledRow2 := fmt.Sprintf("%d,%d,%d,0,%d,%d", s.a, s.b, s.e1, 2*r2y, 2*r2c)
	if res := router.Grade(grader.GradingTuple, p.Answer, scaledRow2); res.Correct {
		t.Fatalf("router accepted scaled row 2 %q when scaling is forbidden", scaledRow2)
	}
	if !strings.Contains(p.Explanation, fmt.Sprintf("k = %d/%d = %d", s.c, s.a, k)) {
		t.Fatalf("live schema explanation missing exact multiplier k=%d/%d=%d: %q", s.c, s.a, k, p.Explanation)
	}
	if !strings.Contains(p.Explanation, want) {
		t.Fatalf("live schema explanation missing answer %q: %q", want, p.Explanation)
	}
}

// TestGaussianEliminationRowOpIsUniquelyDetermined verifies that every
// alg.systems.gaussian prompt uniquely determines its graded answer and that
// the live rendered solution schema matches independent matrix elimination.
func TestGaussianEliminationRowOpIsUniquelyDetermined(t *testing.T) {
	reg, loader := loadLiveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	schema, ok := loader.Schema("alg.systems.gaussian")
	if !ok {
		t.Fatal("missing shipped schema for alg.systems.gaussian")
	}

	solveCount, echelonCount := 0, 0
	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("alg.systems.gaussian", generator.GeneratorContext{Seed: int64(3000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := reGaussianEqs.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("failed to parse linear system from %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		e1, _ := strconv.Atoi(m[3])
		c, _ := strconv.Atoi(m[4])
		d, _ := strconv.Atoi(m[5])
		e2, _ := strconv.Atoi(m[6])
		sys := gaussianSystem{a: a, b: b, e1: e1, c: c, d: d, e2: e2}

		if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
			t.Fatalf("unresolved placeholders %v in %q", left, p.Explanation)
		}
		facts := map[string]string{"answer": p.Answer}
		for k, v := range p.Facts {
			facts[k] = v
		}
		if missing := solutions.Missing(schema, facts); len(missing) > 0 {
			t.Fatalf("schema missing facts %v for %q", missing, p.Question)
		}
		if !strings.HasPrefix(p.Explanation, schema.Setup) {
			t.Fatalf("explanation fell back instead of rendering schema: %q", p.Explanation)
		}

		if strings.HasPrefix(p.Question, "Solve using elimination:") {
			solveCount++
			checkGaussianSolveBranch(t, router, p, sys)
		} else {
			echelonCount++
			checkGaussianRowOpBranch(t, router, p, sys)
		}
	}
	if solveCount < 50 || echelonCount < 50 {
		t.Fatalf("expected both branches >= 50 draws, got solve=%d echelon=%d", solveCount, echelonCount)
	}
}
