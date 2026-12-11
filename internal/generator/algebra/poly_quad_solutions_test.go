package algebra

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func liveAlgebraRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped schemas: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	return reg
}

func checkGraderPair(t *testing.T, router *grader.Router, gt grader.GradingType, expected, good, bad string) {
	t.Helper()
	okRes := router.Grade(gt, expected, good)
	if okRes.Unavailable {
		t.Fatalf("grader %s unavailable when grading %q against %q", gt, good, expected)
	}
	if !okRes.Correct {
		t.Fatalf("grader %s rejected valid learner answer %q for expected %q", gt, good, expected)
	}
	badRes := router.Grade(gt, expected, bad)
	if badRes.Unavailable {
		t.Fatalf("grader %s unavailable when rejecting %q against %q", gt, bad, expected)
	}
	if badRes.Correct {
		t.Fatalf("grader %s accepted wrong learner answer %q for expected %q", gt, bad, expected)
	}
}

// TestPolyMultMonoSolutionIncludesXOnDistributedMonomial parses the displayed
// monomial distribution prompt and verifies that the live worked solution
// distributes ax rather than a bare constant a.
func TestPolyMultMonoSolutionIncludesXOnDistributedMonomial(t *testing.T) {
	reg := liveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`Simplify: \$(\d+)x\((\d+)x \+ (\d+)\)\$`)
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("alg.poly.mult_mono", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(31000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.poly.mult_mono: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])

		wantAnswer := fmt.Sprintf("%dx^2 + %dx", a*b, a*c)
		wantStep1 := fmt.Sprintf("here by %dx.", a)
		wantStep2 := fmt.Sprintf("%dx × %dx = %dx²; the second gives %dx × %d = %dx.", a, b, a*b, a, c, a*c)
		badTerm1 := fmt.Sprintf(" %d × %dx = %dx²", a, b, a*b)
		badTerm2 := fmt.Sprintf(" %d × %d = %dx", a, c, a*c)

		if !strings.Contains(p.Explanation, wantStep1) {
			t.Fatalf("prompt %q: explanation missing distributed monomial %q:\n%s", p.Question, wantStep1, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantStep2) {
			t.Fatalf("prompt %q: explanation missing exact distribution equations %q:\n%s", p.Question, wantStep2, p.Explanation)
		}
		if strings.Contains(p.Explanation, badTerm1) || strings.Contains(p.Explanation, badTerm2) {
			t.Fatalf("prompt %q: explanation still drops x from distributed monomial:\n%s", p.Question, p.Explanation)
		}
		if i < 15 {
			wrong := fmt.Sprintf("%dx^2 + %dx", a*b, a*c+1)
			checkGraderPair(t, router, grader.GradingPolynomial, p.Answer, wantAnswer, wrong)
		}
	}
}

// TestEqTrinomialSolutionUsesHalfCoefficientSquared verifies that the live
// worked solution for x^2 + bx + c = 0 identifies c as the square of half the
// x-coefficient rather than the square of the x-coefficient itself.
func TestEqTrinomialSolutionUsesHalfCoefficientSquared(t *testing.T) {
	reg := liveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`Solve for \$x\$: \$x\^\{2\} \+ (\d+)x \+ (\d+) = 0\$`)
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("alg.eq.trinomial", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			KPOrdinal:  (i % 3) + 1,
			Seed:       int64(32000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.eq.trinomial: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		coef, _ := strconv.Atoi(m[1])
		constant, _ := strconv.Atoi(m[2])
		if coef%2 != 0 || (coef/2)*(coef/2) != constant {
			t.Fatalf("prompt %q is not a perfect square trinomial", p.Question)
		}
		half := coef / 2
		root := -half

		wantRule := "the square of half the x-coefficient"
		wantFactor := fmt.Sprintf("(x + %d)²", half)
		wantClose := fmt.Sprintf("x = %d.", root)
		if !strings.Contains(p.Explanation, wantRule) {
			t.Fatalf("prompt %q: explanation missing %q:\n%s", p.Question, wantRule, p.Explanation)
		}
		if strings.Contains(p.Explanation, "the square of the coefficient") {
			t.Fatalf("prompt %q: explanation still states false coefficient rule:\n%s", p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantFactor) || !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("prompt %q: explanation missing %q or %q:\n%s", p.Question, wantFactor, wantClose, p.Explanation)
		}
		if i < 15 {
			checkGraderPair(t, router, grader.GradingSymbolic, p.Answer, strconv.Itoa(root), strconv.Itoa(root+1))
		}
	}
}

// TestPolyFoilSolutionLabelsAllFourPairingsAccurately parses (ax + b)(cx + d)
// from the prompt and asserts that First, Outer, Inner and Last each name and
// multiply the right pair of terms.
func TestPolyFoilSolutionLabelsAllFourPairingsAccurately(t *testing.T) {
	reg := liveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`Simplify: \$\((\d+)x \+ (\d+)\)\((\d+)x \+ (\d+)\)\$`)
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("alg.poly.foil", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(33000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.poly.foil: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		d, _ := strconv.Atoi(m[4])

		wantFirst := fmt.Sprintf("First (first terms: %dx × %dx) gives %dx².", a, c, a*c)
		wantOuter := fmt.Sprintf("Outer (outer terms: %dx × %d) gives %dx", a, d, a*d)
		wantInner := fmt.Sprintf("Inner (inner terms: %d × %dx) gives %dx.", b, c, b*c)
		wantLast := fmt.Sprintf("Last (last terms: %d × %d) gives the constant %d.", b, d, b*d)
		for _, want := range []string{wantFirst, wantOuter, wantInner, wantLast} {
			if !strings.Contains(p.Explanation, want) {
				t.Fatalf("prompt %q: explanation missing %q:\n%s", p.Question, want, p.Explanation)
			}
		}
		for _, bad := range []string{"outer × outer", "Outer × inner", "inner × outer", "inner × inner"} {
			if strings.Contains(p.Explanation, bad) {
				t.Fatalf("prompt %q: explanation still contains mislabeled FOIL pairing %q:\n%s", p.Question, bad, p.Explanation)
			}
		}
		if i < 15 {
			wantAnswer := fmt.Sprintf("%dx^2 + %dx + %d", a*c, a*d+b*c, b*d)
			wrong := fmt.Sprintf("%dx^2 + %dx + %d", a*c, a*d+b*c+1, b*d)
			checkGraderPair(t, router, grader.GradingPolynomial, p.Answer, wantAnswer, wrong)
		}
	}
}

// TestQuadWordProblemSolutionUsesSingleVariable parses the rectangle word
// problem directly from the prompt, solves m*w^2 + d*w - area = 0
// independently and checks that the live worked solution never mixes w and x.
func TestQuadWordProblemSolutionUsesSingleVariable(t *testing.T) {
	reg := liveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	timesRe := regexp.MustCompile(`length is (\d+) m more than (\d+) times its width\. Its area is (\d+) m`)
	plainRe := regexp.MustCompile(`length is (\d+) m more than its width\. Its area is (\d+) m`)

	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("alg.quad.word_problem", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(34000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.quad.word_problem: %v", err)
		}
		var d, m, area int
		if sub := timesRe.FindStringSubmatch(p.Question); sub != nil {
			d, _ = strconv.Atoi(sub[1])
			m, _ = strconv.Atoi(sub[2])
			area, _ = strconv.Atoi(sub[3])
		} else if sub := plainRe.FindStringSubmatch(p.Question); sub != nil {
			d, _ = strconv.Atoi(sub[1])
			m = 1
			area, _ = strconv.Atoi(sub[2])
		} else {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}

		// Solve m*x^2 + d*x - area = 0 directly via quadratic formula.
		disc := float64(d*d + 4*m*area)
		rootF := (-float64(d) + math.Sqrt(disc)) / float64(2*m)
		width := int(math.Round(rootF))
		if m*width*width+d*width-area != 0 || width <= 0 {
			t.Fatalf("prompt %q: positive root %d does not solve %dx^2 + %dx - %d = 0", p.Question, width, m, d, area)
		}

		var lenExpr, quadLead, quadLinear string
		if m == 1 {
			lenExpr = fmt.Sprintf("x + %d", d)
			quadLead = "x^2"
		} else {
			lenExpr = fmt.Sprintf("%dx + %d", m, d)
			quadLead = fmt.Sprintf("%dx^2", m)
		}
		if d == 1 {
			quadLinear = "x"
		} else {
			quadLinear = fmt.Sprintf("%dx", d)
		}
		quadExpr := fmt.Sprintf("%s + %s - %d", quadLead, quadLinear, area)
		wantAreaEq := fmt.Sprintf(`$x(%s) = %d$`, lenExpr, area)
		wantQuadEq := fmt.Sprintf(`$%s = 0$`, quadExpr)
		wantRoot := fmt.Sprintf(`$x = %d$`, width)

		if !strings.Contains(p.Explanation, wantAreaEq) {
			t.Fatalf("prompt %q: explanation missing consistent area equation %q:\n%s", p.Question, wantAreaEq, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantQuadEq) {
			t.Fatalf("prompt %q: explanation missing expanded quadratic %q:\n%s", p.Question, wantQuadEq, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantRoot) {
			t.Fatalf("prompt %q: explanation missing root %q:\n%s", p.Question, wantRoot, p.Explanation)
		}
		if strings.Contains(p.Explanation, `w(`) {
			t.Fatalf("prompt %q: explanation still mixes w and x:\n%s", p.Question, p.Explanation)
		}
		if strings.Contains(p.Explanation, `\$`) {
			t.Fatalf("prompt %q: explanation leaks bare-numeral dollar escaping:\n%s", p.Question, p.Explanation)
		}
		checkGraderPair(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(width), strconv.Itoa(width+1))
	}
}

// TestQuadParametricSolutionMatchesPromptedParameter parses all three
// parametric quadratic prompt shapes and verifies that the setup names the
// parameter symbol, step 2 includes x^2 and the closing matches the exact
// discriminant solution (including p^2 on the askC branch).
func TestQuadParametricSolutionMatchesPromptedParameter(t *testing.T) {
	reg := liveAlgebraRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	askKRe := regexp.MustCompile(`positive value of \$k\$ does \$x\^\{2\} \+ kx \+ (\d+) = 0\$`)
	askKNegRe := regexp.MustCompile(`positive value of \$k\$ does \$x\^\{2\} - kx \+ (\d+) = 0\$`)
	askCRe := regexp.MustCompile(`positive value of \$c\$ does \$x\^\{2\} \+ (\d+)x \+ c = 0\$`)

	seen := map[string]int{}
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("alg.quad.parametric", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(35000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.quad.parametric: %v", err)
		}
		var shape, param, wantEq, wantDisc string
		var wantVal int

		switch {
		case askKRe.MatchString(p.Question):
			sub := askKRe.FindStringSubmatch(p.Question)
			cVal, _ := strconv.Atoi(sub[1])
			shape, param = "askK", "k"
			wantVal = int(math.Round(math.Sqrt(float64(4 * cVal))))
			wantEq = fmt.Sprintf("x² + kx + %d = 0", cVal)
			wantDisc = fmt.Sprintf("k² − 4(%d) = 0", cVal)
		case askKNegRe.MatchString(p.Question):
			sub := askKNegRe.FindStringSubmatch(p.Question)
			cVal, _ := strconv.Atoi(sub[1])
			shape, param = "askKNeg", "k"
			wantVal = int(math.Round(math.Sqrt(float64(4 * cVal))))
			wantEq = fmt.Sprintf("x² − kx + %d = 0", cVal)
			wantDisc = fmt.Sprintf("(-k)² − 4(%d) = 0", cVal)
		case askCRe.MatchString(p.Question):
			sub := askCRe.FindStringSubmatch(p.Question)
			bVal, _ := strconv.Atoi(sub[1])
			shape, param = "askC", "c"
			wantVal = (bVal * bVal) / 4
			wantEq = fmt.Sprintf("x² + %dx + c = 0", bVal)
			wantDisc = fmt.Sprintf("%d² − 4c = 0", bVal)
		default:
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		seen[shape]++

		wantSetup := fmt.Sprintf("choosing positive %s so that %s", param, wantEq)
		wantStep := fmt.Sprintf("for %s gives %s, and solving for positive %s gives %s = %d.", wantEq, wantDisc, param, param, wantVal)
		wantClose := fmt.Sprintf("So the value is %s = %d.", param, wantVal)
		badSetup := fmt.Sprintf("You are choosing %d ", wantVal)

		if !strings.Contains(p.Explanation, wantSetup) {
			t.Fatalf("shape %s (%q): setup mismatch, want %q:\n%s", shape, p.Question, wantSetup, p.Explanation)
		}
		if strings.Contains(p.Explanation, badSetup) {
			t.Fatalf("shape %s (%q): setup still substitutes solved value as variable name:\n%s", shape, p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantStep) {
			t.Fatalf("shape %s (%q): step 2 mismatch, want %q:\n%s", shape, p.Question, wantStep, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("shape %s (%q): closing mismatch, want %q:\n%s", shape, p.Question, wantClose, p.Explanation)
		}
		if seen[shape] <= 5 {
			checkGraderPair(t, router, grader.GradingSymbolic, p.Answer, strconv.Itoa(wantVal), strconv.Itoa(wantVal+1))
		}
	}
	for _, shape := range []string{"askK", "askKNeg", "askC"} {
		if seen[shape] == 0 {
			t.Fatalf("parametric shape %s was never generated", shape)
		}
	}
}
