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

func liveIneqEqRegistry(t *testing.T) *generator.Registry {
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

func assertGradedAcceptReject(t *testing.T, router *grader.Router, gt grader.GradingType, expected, valid, wrong string) {
	t.Helper()
	okRes := router.Grade(gt, expected, valid)
	if okRes.Unavailable {
		t.Fatalf("grader %s unavailable for valid %q vs %q", gt, valid, expected)
	}
	if !okRes.Correct {
		t.Fatalf("grader %s rejected valid %q against %q", gt, valid, expected)
	}
	badRes := router.Grade(gt, expected, wrong)
	if badRes.Unavailable {
		t.Fatalf("grader %s unavailable for wrong %q vs %q", gt, wrong, expected)
	}
	if badRes.Correct {
		t.Fatalf("grader %s accepted wrong %q against %q", gt, wrong, expected)
	}
}

func reduceRatioStr(num, den int) string {
	if den < 0 {
		num, den = -num, -den
	}
	a, b := num, den
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	num /= a
	den /= a
	if den == 1 {
		return strconv.Itoa(num)
	}
	return fmt.Sprintf("%d/%d", num, den)
}

// TestIneqAbsoluteValueSolutionMatchesAllThreeBranches parses |x| < a, |x| <= a
// and |x| > a prompts and verifies each branch renders the matching inequality
// and never claims |x| <= a or |x| > a lies strictly between -a and a.
func TestIneqAbsoluteValueSolutionMatchesAllThreeBranches(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	ltRe := regexp.MustCompile(`largest integer \$x\$ with \$\|x\| < (\d+)\$`)
	leRe := regexp.MustCompile(`largest integer \$x\$ with \$\|x\| \\leq (\d+)\$`)
	gtRe := regexp.MustCompile(`smallest positive integer \$x\$ with \$\|x\| > (\d+)\$`)

	seen := map[string]int{}
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("alg.ineq.absolute_value", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(41000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.ineq.absolute_value: %v", err)
		}
		var branch string
		var a, want int
		switch {
		case ltRe.MatchString(p.Question):
			a, _ = strconv.Atoi(ltRe.FindStringSubmatch(p.Question)[1])
			branch, want = "lt", a-1
			wantStep := fmt.Sprintf("−%d < x < %d", a, a)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("lt prompt %q missing %q:\n%s", p.Question, wantStep, p.Explanation)
			}
		case leRe.MatchString(p.Question):
			a, _ = strconv.Atoi(leRe.FindStringSubmatch(p.Question)[1])
			branch, want = "le", a
			wantStep := fmt.Sprintf("−%d ≤ x ≤ %d", a, a)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("le prompt %q missing %q:\n%s", p.Question, wantStep, p.Explanation)
			}
			if strings.Contains(p.Explanation, "strictly between") || strings.Contains(p.Explanation, "|x| <") {
				t.Fatalf("le prompt %q still uses strict inequality prose:\n%s", p.Question, p.Explanation)
			}
		case gtRe.MatchString(p.Question):
			a, _ = strconv.Atoi(gtRe.FindStringSubmatch(p.Question)[1])
			branch, want = "gt", a+1
			wantStep := fmt.Sprintf("x < −%d or x > %d", a, a)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("gt prompt %q missing %q:\n%s", p.Question, wantStep, p.Explanation)
			}
			if strings.Contains(p.Explanation, "strictly between") || strings.Contains(p.Explanation, "|x| <") {
				t.Fatalf("gt prompt %q still uses strict-between prose:\n%s", p.Question, p.Explanation)
			}
		default:
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		seen[branch]++
		if seen[branch] <= 5 {
			assertGradedAcceptReject(t, router, grader.GradingSymbolic, p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
		}
	}
	for _, br := range []string{"lt", "le", "gt"} {
		if seen[br] == 0 {
			t.Fatalf("branch %s was never generated", br)
		}
	}
}

// TestIneqQuadraticSolutionMatchesStrictAndInclusiveBranches parses x^2 - r^2 < 0
// and x^2 - r^2 <= 0 prompts and checks that inclusive draws never claim -r < x < r.
func TestIneqQuadraticSolutionMatchesStrictAndInclusiveBranches(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	ltRe := regexp.MustCompile(`\$x\^\{2\} - (\d+) < 0\$`)
	leRe := regexp.MustCompile(`\$x\^\{2\} - (\d+) \\leq 0\$`)

	seen := map[string]int{}
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("alg.ineq.quadratic", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(42000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.ineq.quadratic: %v", err)
		}
		var branch string
		var r2, want int
		switch {
		case ltRe.MatchString(p.Question):
			r2, _ = strconv.Atoi(ltRe.FindStringSubmatch(p.Question)[1])
			r := int(math.Round(math.Sqrt(float64(r2))))
			branch, want = "lt", r-1
			wantInterval := fmt.Sprintf("−%d < x < %d", r, r)
			if !strings.Contains(p.Explanation, wantInterval) {
				t.Fatalf("lt prompt %q missing %q:\n%s", p.Question, wantInterval, p.Explanation)
			}
		case leRe.MatchString(p.Question):
			r2, _ = strconv.Atoi(leRe.FindStringSubmatch(p.Question)[1])
			r := int(math.Round(math.Sqrt(float64(r2))))
			branch, want = "le", r
			wantInterval := fmt.Sprintf("−%d ≤ x ≤ %d", r, r)
			badInterval := fmt.Sprintf("−%d < x < %d", r, r)
			if !strings.Contains(p.Explanation, wantInterval) {
				t.Fatalf("le prompt %q missing %q:\n%s", p.Question, wantInterval, p.Explanation)
			}
			if strings.Contains(p.Explanation, badInterval) || strings.Contains(p.Explanation, fmt.Sprintf("x² − %d < 0", r2)) {
				t.Fatalf("le prompt %q still prints strict inequality:\n%s", p.Question, p.Explanation)
			}
		default:
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		seen[branch]++
		if seen[branch] <= 5 {
			assertGradedAcceptReject(t, router, grader.GradingSymbolic, p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
		}
	}
	if seen["lt"] == 0 || seen["le"] == 0 {
		t.Fatalf("expected both strict and inclusive branches, got %v", seen)
	}
}

// TestEqMultiStepDistributedBranchOmitsExtraDivision checks both ax + b = c and
// a(x + b) = c prompts and verifies that the distributed branch never tells the
// learner to divide by the coefficient a second time after isolating x.
func TestEqMultiStepDistributedBranchOmitsExtraDivision(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	distRe := regexp.MustCompile(`Solve: \$(\d+)\(x \+ (\d+)\) = (\d+)\$`)
	axbRe := regexp.MustCompile(`Solve: \$(\d+)x \+ (\d+) = (\d+)\$`)

	distCount, axbCount := 0, 0
	for i := 0; i < 60; i++ {
		kp := 3 - (i % 3)
		p, err := reg.GenerateContext("alg.eq.multi_step", generator.GeneratorContext{
			KPOrdinal:  kp,
			Difficulty: float64(i%10) / 9,
			Seed:       int64(43000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.eq.multi_step: %v", err)
		}
		if sub := distRe.FindStringSubmatch(p.Question); sub != nil {
			distCount++
			a, _ := strconv.Atoi(sub[1])
			b, _ := strconv.Atoi(sub[2])
			c, _ := strconv.Atoi(sub[3])
			inner := c / a
			x := inner - b
			wantStep := fmt.Sprintf("leaves x + %d = %d.", b, inner)
			wantSub := fmt.Sprintf("Subtracting %d from both sides then leaves x = %d.", b, x)
			if !strings.Contains(p.Explanation, wantStep) || !strings.Contains(p.Explanation, wantSub) {
				t.Fatalf("distributed prompt %q missing expected steps:\n%s", p.Question, p.Explanation)
			}
			if strings.Contains(p.Explanation, "Dividing through by the coefficient") || strings.Contains(p.Explanation, fmt.Sprintf("Dividing both sides by %d finishes", a)) {
				t.Fatalf("distributed prompt %q still appends bogus extra division step:\n%s", p.Question, p.Explanation)
			}
			assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(x), strconv.Itoa(x+1))
		} else if sub := axbRe.FindStringSubmatch(p.Question); sub != nil {
			axbCount++
			a, _ := strconv.Atoi(sub[1])
			b, _ := strconv.Atoi(sub[2])
			c, _ := strconv.Atoi(sub[3])
			x := (c - b) / a
			wantDiv := fmt.Sprintf("Dividing both sides by %d finishes it, giving x = %d.", a, x)
			if !strings.Contains(p.Explanation, wantDiv) {
				t.Fatalf("axb prompt %q missing division step %q:\n%s", p.Question, wantDiv, p.Explanation)
			}
			assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(x), strconv.Itoa(x+1))
		} else {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
	}
	if distCount == 0 || axbCount == 0 {
		t.Fatalf("expected both branches, got distributed=%d axb=%d", distCount, axbCount)
	}
}

// TestIneqMultiStepWordSolutionMatchesExactAndRemainderDivisions parses the
// budget word problem and verifies exact divisions never claim a remainder.
func TestIneqMultiStepWordSolutionMatchesExactAndRemainderDivisions(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`charges \\?\$(\d+) plus \\?\$(\d+) per [a-z]+\. You can spend at most \\?\$(\d+)\.`)
	exactSeen, remSeen := 0, 0
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("alg.ineq.multi_step.word", generator.GeneratorContext{
			KPOrdinal:  (i % 3) + 1,
			Difficulty: float64(i%10) / 9,
			Seed:       int64(44000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.ineq.multi_step.word: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		base, _ := strconv.Atoi(m[1])
		per, _ := strconv.Atoi(m[2])
		budget, _ := strconv.Atoi(m[3])
		room := budget - base
		quot := room / per
		rem := room % per

		if rem == 0 {
			exactSeen++
			wantExact := fmt.Sprintf("$%d / $%d is exactly %d.", room, per, quot)
			wantExactEsc := fmt.Sprintf(`\$%d / \$%d is exactly %d.`, room, per, quot)
			if !strings.Contains(p.Explanation, wantExact) && !strings.Contains(p.Explanation, wantExactEsc) {
				t.Fatalf("exact prompt %q missing %q:\n%s", p.Question, wantExact, p.Explanation)
			}
			if strings.Contains(p.Explanation, "left over") {
				t.Fatalf("exact prompt %q falsely claims remainder:\n%s", p.Question, p.Explanation)
			}
		} else {
			remSeen++
			wantRem := fmt.Sprintf("$%d / $%d is %d with $%d left over.", room, per, quot, rem)
			wantRemEsc := fmt.Sprintf(`\$%d / \$%d is %d with \$%d left over.`, room, per, quot, rem)
			if !strings.Contains(p.Explanation, wantRem) && !strings.Contains(p.Explanation, wantRemEsc) {
				t.Fatalf("remainder prompt %q missing %q:\n%s", p.Question, wantRem, p.Explanation)
			}
		}
		assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(quot), strconv.Itoa(quot+1))
	}
	if exactSeen == 0 || remSeen == 0 {
		t.Fatalf("expected both exact and remainder draws, got exact=%d rem=%d", exactSeen, remSeen)
	}
}

// TestEqPolynomialDeduplicatesRepeatedRoots parses the quadratic equation from
// the prompt, finds its real roots independently and confirms repeated roots
// grade as a single value and render a repeated-root explanation.
func TestEqPolynomialDeduplicatesRepeatedRoots(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	repeatedSeen, distinctSeen := 0, 0
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("alg.eq.polynomial", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(45000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.eq.polynomial: %v", err)
		}
		eq := strings.TrimPrefix(p.Question, "Solve polynomial: ")
		eq = strings.TrimSuffix(eq, " = 0")
		eq = strings.ReplaceAll(eq, "$", "")
		eq = strings.ReplaceAll(eq, "{2}", "2")

		var roots []int
		for x := -10; x <= 10; x++ {
			if math.Abs(evalPolyAt(eq, float64(x))) < 1e-9 {
				roots = append(roots, x)
			}
		}
		if len(roots) == 1 {
			repeatedSeen++
			r := roots[0]
			want := strconv.Itoa(r)
			if p.Answer != want {
				t.Fatalf("repeated-root prompt %q: answer = %q, want single root %q", p.Question, p.Answer, want)
			}
			wantClose := fmt.Sprintf("So the repeated solution is x = %d.", r)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("repeated-root prompt %q missing %q:\n%s", p.Question, wantClose, p.Explanation)
			}
			if strings.Contains(p.Explanation, fmt.Sprintf("solutions are %d and %d", r, r)) {
				t.Fatalf("repeated-root prompt %q still duplicates root in closing:\n%s", p.Question, p.Explanation)
			}
			assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, want, strconv.Itoa(r+1))
			if !router.Grade(grader.GradingNumeric, p.Answer, fmt.Sprintf("x = %d", r)).Correct {
				t.Fatalf("repeated-root prompt %q rejected prefixed single root x = %d", p.Question, r)
			}
			bogusPair := fmt.Sprintf("%d,%d", r, r+1)
			if router.Grade(grader.GradingNumeric, p.Answer, bogusPair).Correct {
				t.Fatalf("repeated-root prompt %q accepted bogus pair %q", p.Question, bogusPair)
			}
		} else if len(roots) == 2 {
			distinctSeen++
			pair := fmt.Sprintf("%d,%d", roots[0], roots[1])
			swapped := fmt.Sprintf("%d,%d", roots[1], roots[0])
			assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, pair, strconv.Itoa(roots[0]))
			if !router.Grade(grader.GradingNumeric, p.Answer, swapped).Correct {
				t.Fatalf("distinct-root prompt %q rejected swapped roots %q against %q", p.Question, swapped, p.Answer)
			}
		} else {
			t.Fatalf("prompt %q (expr %q): found %d integer roots %v", p.Question, eq, len(roots), roots)
		}
	}
	if repeatedSeen == 0 || distinctSeen == 0 {
		t.Fatalf("expected both repeated and distinct roots, got repeated=%d distinct=%d", repeatedSeen, distinctSeen)
	}
}

// TestIneqIntervalSolutionClosesWithExtremeInteger parses the interval notation
// and target extreme from the prompt and confirms the closing states the integer
// rather than calling the integer an interval.
func TestIneqIntervalSolutionClosesWithExtremeInteger(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`What is the (smallest|largest) integer in the interval \$([\(\[])(\d+), (\d+)([\)\]])\$`)
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("alg.ineq.interval", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(46000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.ineq.interval: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		extreme := m[1]
		leftBr, rightBr := m[2], m[5]
		a, _ := strconv.Atoi(m[3])
		b, _ := strconv.Atoi(m[4])
		notation := fmt.Sprintf("%s%d, %d%s", leftBr, a, b, rightBr)

		loInt := a
		if leftBr == "(" {
			loInt = a + 1
		}
		hiInt := b
		if rightBr == ")" {
			hiInt = b - 1
		}
		want := loInt
		if extreme == "largest" {
			want = hiInt
		}
		wantClose := fmt.Sprintf("So the %s integer in %s is %d.", extreme, notation, want)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("prompt %q missing closing %q:\n%s", p.Question, wantClose, p.Explanation)
		}
		if strings.Contains(p.Explanation, "So the interval is") {
			t.Fatalf("prompt %q still uses stale interval closing:\n%s", p.Question, p.Explanation)
		}
		assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
	}
}

// TestQuadCompleteSquareSolutionParenthesizesNegativeBase parses the middle
// coefficient b from the prompt and confirms negative b/2 is parenthesized
// before squaring so exponent precedence holds.
func TestQuadCompleteSquareSolutionParenthesizesNegativeBase(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`Complete the square: \$x\^\{2\} ([+-]\d+)x \+ \\_\\_\$`)
	negSeen, posSeen := 0, 0
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("alg.quad.complete_square", generator.GeneratorContext{
			KPOrdinal:  (i % 3) + 1,
			Difficulty: float64(i%10) / 9,
			Seed:       int64(47000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.quad.complete_square: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt shape: %q", p.Question)
		}
		b, _ := strconv.Atoi(m[1])
		r := b / 2
		r2 := r * r
		if r < 0 {
			negSeen++
			wantSq := fmt.Sprintf("(%d)² = %d.", r, r2)
			badSq := fmt.Sprintf(": %d² = %d", r, r2)
			if !strings.Contains(p.Explanation, wantSq) {
				t.Fatalf("negative b=%d prompt %q missing parenthesized square %q:\n%s", b, p.Question, wantSq, p.Explanation)
			}
			if strings.Contains(p.Explanation, badSq) {
				t.Fatalf("negative b=%d prompt %q still omits parentheses around negative base:\n%s", b, p.Question, p.Explanation)
			}
		} else {
			posSeen++
			wantSq := fmt.Sprintf(": %d² = %d.", r, r2)
			if !strings.Contains(p.Explanation, wantSq) {
				t.Fatalf("positive b=%d prompt %q missing square %q:\n%s", b, p.Question, wantSq, p.Explanation)
			}
		}
		assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(r2), strconv.Itoa(r2+1))
	}
	if negSeen == 0 || posSeen == 0 {
		t.Fatalf("expected both negative and positive middle coefficients, got neg=%d pos=%d", negSeen, posSeen)
	}
}

// TestIneqCompoundPromptRequestsIntegerAndUsesExactBounds verifies that the
// compound inequality prompt explicitly asks for the integer x and renders exact
// reduced fraction bounds rather than rounded one-decimal approximations.
func TestIneqCompoundPromptRequestsIntegerAndUsesExactBounds(t *testing.T) {
	reg := liveIneqEqRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	promptRe := regexp.MustCompile(`Find the integer \$x\$ satisfying \$(-?\d+) < (\d+)x(?: ([+-]) (\d+))? < (-?\d+)\$`)
	decimalRe := regexp.MustCompile(`\d+\.\d+ < x < \d+\.\d+`)

	seenB := map[int]int{}
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("alg.ineq.compound", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9,
			Seed:       int64(48000 + i),
		})
		if err != nil {
			t.Fatalf("generate alg.ineq.compound: %v", err)
		}
		m := promptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("prompt does not explicitly ask for the integer x with clean linear expression: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c := 0
		if m[3] != "" {
			cMag, _ := strconv.Atoi(m[4])
			if m[3] == "-" {
				c = -cMag
			} else {
				c = cMag
			}
		}
		d, _ := strconv.Atoi(m[5])
		seenB[b]++

		var intSolutions []int
		for cand := -50; cand <= 50; cand++ {
			val := b*cand + c
			if a < val && val < d {
				intSolutions = append(intSolutions, cand)
			}
		}
		if len(intSolutions) != 1 {
			t.Fatalf("prompt %q: expected unique integer solution, got %v", p.Question, intSolutions)
		}
		wantX := intSolutions[0]
		wantLo := reduceRatioStr(a-c, b)
		wantHi := reduceRatioStr(d-c, b)
		wantBounds := fmt.Sprintf("%s < x < %s.", wantLo, wantHi)
		if !strings.Contains(p.Explanation, wantBounds) {
			t.Fatalf("prompt %q missing exact fraction bounds %q:\n%s", p.Question, wantBounds, p.Explanation)
		}
		if decimalRe.MatchString(p.Explanation) {
			t.Fatalf("prompt %q still prints rounded decimal bounds:\n%s", p.Question, p.Explanation)
		}
		assertGradedAcceptReject(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(wantX), strconv.Itoa(wantX+1))
	}
	for _, b := range []int{2, 3, 4} {
		if seenB[b] == 0 {
			t.Fatalf("denominator b=%d was never generated", b)
		}
	}
}
