package arithmetic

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

func newLiveArithRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func newArithRouter(t *testing.T) *grader.Router {
	t.Helper()
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return router
}

func assertNumericGrade(t *testing.T, router *grader.Router, want, got, wrong int, ctx string) {
	t.Helper()
	wantStr := strconv.Itoa(want)
	gotStr := strconv.Itoa(got)
	wrongStr := strconv.Itoa(wrong)
	if gotStr != wantStr {
		t.Fatalf("%s: answer = %q, want %q", ctx, gotStr, wantStr)
	}
	if !router.Grade(grader.GradingNumeric, wantStr, gotStr).Correct {
		t.Fatalf("%s: router rejected valid answer %q", ctx, gotStr)
	}
	if router.Grade(grader.GradingNumeric, wantStr, wrongStr).Correct {
		t.Fatalf("%s: router accepted wrong answer %q for expected %q", ctx, wrongStr, wantStr)
	}
}

func mustAtoi(t *testing.T, s, label string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse %s %q: %v", label, s, err)
	}
	return v
}

func intPowIndependent(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

func isCompositeIndependent(n int) bool {
	if n < 4 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return true
		}
	}
	return false
}

func TestPartialProductsWorkedSolutionMatchesPrompt(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	reKP1 := regexp.MustCompile(`For \$(\d+)\\times(\d+)\$, split only (\d+) into (\d+) \+ (\d+)\. What is the tens partial product \$(\d+)\\times(\d+)\$\?`)
	reKP2 := regexp.MustCompile(`For \$(\d+)\\times(\d+)\$, what is the ones partial product \$(\d+)\\times(\d+)\$\?`)
	reKP3 := regexp.MustCompile(`What is \$(\d+)\\times(\d+)\$\?`)

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("arith.mult.partial_products", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(3000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			var a, b int
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected prompt: %q", p.Question)
				}
				a, b = mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected prompt: %q", p.Question)
				}
				a, b = mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				a, b = mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
			}

			tensPart := (a / 10) * 10
			onesPart := a % 10
			tensProd := tensPart * b
			onesProd := onesPart * b
			fullProd := a * b

			badConcat := fmt.Sprintf("%d = 10%d + %d", a, a/10, onesPart)
			if strings.Contains(p.Explanation, badConcat) || strings.Contains(p.Explanation, "Split both factors") {
				t.Fatalf("kp%d explanation kept old falsehood:\n%s", kp, p.Explanation)
			}
			wantSplit := fmt.Sprintf("%d = %d + %d", a, tensPart, onesPart)
			if !strings.Contains(p.Explanation, wantSplit) {
				t.Fatalf("kp%d explanation missing %q:\n%s", kp, wantSplit, p.Explanation)
			}
			got := mustAtoi(t, p.Answer, "answer")
			switch kp {
			case 1:
				wantStep := fmt.Sprintf("%d × %d = %d", tensPart, b, tensProd)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 missing tens step %q:\n%s", wantStep, p.Explanation)
				}
				if strings.Contains(strings.ToLower(p.Explanation), "add the") {
					t.Fatalf("kp1 falsely tells learner to add partial products:\n%s", p.Explanation)
				}
				assertNumericGrade(t, router, tensProd, got, fullProd, p.Question)
			case 2:
				wantStep := fmt.Sprintf("%d × %d = %d", onesPart, b, onesProd)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp2 missing ones step %q:\n%s", wantStep, p.Explanation)
				}
				if strings.Contains(strings.ToLower(p.Explanation), "add the") {
					t.Fatalf("kp2 falsely tells learner to add partial products:\n%s", p.Explanation)
				}
				assertNumericGrade(t, router, onesProd, got, fullProd, p.Question)
			default:
				wantSum := fmt.Sprintf("%d + %d = %d", tensProd, onesProd, fullProd)
				if !strings.Contains(p.Explanation, wantSum) {
					t.Fatalf("kp3 missing sum step %q:\n%s", wantSum, p.Explanation)
				}
				assertNumericGrade(t, router, fullProd, got, fullProd+1, p.Question)
			}
		}
	}
}

func TestMakingTenWorkedSolutionMatchesPrompt(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	reKP1 := regexp.MustCompile(`How many more than (\d+) are needed to make 10\?`)
	reKP2 := regexp.MustCompile(`What is \$(\d+)\+(\d+)\$\?`)
	reKP3 := regexp.MustCompile(`After making ten from (\d+), how much of (\d+) remains above ten\?`)

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(4000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			if strings.Contains(p.Explanation, "Add the complement and the remaining part") {
				t.Fatalf("kp%d explanation kept false make-ten step:\n%s", kp, p.Explanation)
			}
			got := mustAtoi(t, p.Answer, "answer")
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected prompt: %q", p.Question)
				}
				a := mustAtoi(t, m[1], "a")
				comp := 10 - a
				if strings.Contains(p.Explanation, "second addend") || strings.Contains(p.Explanation, "addends") {
					t.Fatalf("kp1 fabricated an unmentioned addend:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("10 - %d = %d", a, comp)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 missing complement step %q:\n%s", wantStep, p.Explanation)
				}
				assertNumericGrade(t, router, comp, got, comp+1, p.Question)
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected prompt: %q", p.Question)
				}
				a, b := mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
				comp := 10 - a
				rem := b - comp
				wantSum := a + b
				wantRem := fmt.Sprintf("%d - %d = %d", b, comp, rem)
				wantAdd := fmt.Sprintf("10 + %d = %d", rem, wantSum)
				if !strings.Contains(p.Explanation, wantRem) || !strings.Contains(p.Explanation, wantAdd) {
					t.Fatalf("kp2 missing steps %q / %q:\n%s", wantRem, wantAdd, p.Explanation)
				}
				assertNumericGrade(t, router, wantSum, got, b, p.Question)
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				a, b := mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
				comp := 10 - a
				rem := b - comp
				wantRem := fmt.Sprintf("%d - %d = %d", b, comp, rem)
				if !strings.Contains(p.Explanation, wantRem) {
					t.Fatalf("kp3 missing remainder step %q:\n%s", wantRem, p.Explanation)
				}
				if strings.Contains(p.Explanation, "Add ten and the remaining part") {
					t.Fatalf("kp3 should not add ten back:\n%s", p.Explanation)
				}
				assertNumericGrade(t, router, rem, got, rem+1, p.Question)
			}
		}
	}
}

func TestNegAddSubWorkedSolutionRespectsSignOfSecondAddend(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	rePrompt := regexp.MustCompile(`\$(-?\d+) \+ \((-?\d+)\) = \?\$`)

	seenNeg, seenZero, seenPos := 0, 0, 0
	for _, kp := range []int{1, 2, 3, 0} {
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext("arith.neg.add_sub", generator.GeneratorContext{
				Difficulty: 0.6,
				KPOrdinal:  kp,
				Seed:       int64(5000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			m := rePrompt.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected prompt: %q", p.Question)
			}
			a, b := mustAtoi(t, m[1], "a"), mustAtoi(t, m[2], "b")
			want := a + b
			switch {
			case b < 0:
				seenNeg++
				wantStep := fmt.Sprintf("%d − %d = %d", a, -b, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("b=%d missing subtraction step %q:\n%s", b, wantStep, p.Explanation)
				}
			case b > 0:
				seenPos++
				if strings.Contains(p.Explanation, "negative number") || strings.Contains(p.Explanation, "without the sign") {
					t.Fatalf("b=%d falsely called negative:\n%s", b, p.Explanation)
				}
				wantStep := fmt.Sprintf("%d + %d = %d", a, b, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("b=%d missing positive addition step %q:\n%s", b, wantStep, p.Explanation)
				}
			default:
				seenZero++
				if strings.Contains(p.Explanation, "negative number") || strings.Contains(p.Explanation, "without the sign") {
					t.Fatalf("b=0 falsely called negative:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("%d + 0 = %d", a, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("b=0 missing zero step %q:\n%s", wantStep, p.Explanation)
				}
			}
			assertNumericGrade(t, router, want, mustAtoi(t, p.Answer, "answer"), want+1, p.Question)
		}
	}
	if seenNeg == 0 || seenZero == 0 || seenPos == 0 {
		t.Fatalf("did not cover all sign cases: neg=%d zero=%d pos=%d", seenNeg, seenZero, seenPos)
	}
}

func TestCompositeProblemNoteFor23IsArithmeticallyTrue(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	reItem := regexp.MustCompile(`\([a-h]\) (\d+)`)
	reProd := regexp.MustCompile(`(\d+) = (\d+) x (\d+)`)

	seen23 := 0
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.factor.composite", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(6000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		matches := reItem.FindAllStringSubmatch(p.Question, -1)
		if len(matches) != 8 {
			t.Fatalf("expected 8 items in %q, got %d", p.Question, len(matches))
		}
		wantCount := 0
		has23 := false
		for _, m := range matches {
			n := mustAtoi(t, m[1], "item")
			if isCompositeIndependent(n) {
				wantCount++
			}
			if n == 23 {
				has23 = true
			}
		}
		assertNumericGrade(t, router, wantCount, mustAtoi(t, p.Answer, "answer"), wantCount+1, p.Question)
		if has23 {
			seen23++
			if strings.Contains(p.Explanation, "2 x 6 + 1") {
				t.Fatalf("explanation contains false 23 = 2 x 6 + 1:\n%s", p.Explanation)
			}
			wantNote := "23: false. 23 has no divisor up to 4, so it is prime."
			if !strings.Contains(p.Explanation, wantNote) {
				t.Fatalf("explanation missing %q:\n%s", wantNote, p.Explanation)
			}
		}
		for _, pm := range reProd.FindAllStringSubmatch(p.Explanation, -1) {
			lhs := mustAtoi(t, pm[1], "lhs")
			f1 := mustAtoi(t, pm[2], "f1")
			f2 := mustAtoi(t, pm[3], "f2")
			if f1*f2 != lhs {
				t.Fatalf("false factorization %s in explanation:\n%s", pm[0], p.Explanation)
			}
		}
	}
	if seen23 < 10 {
		t.Fatalf("expected to see 23 at least 10 times, got %d", seen23)
	}
}

func TestNegElevationPromptHasNoDoubleNegative(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	rePrompt := regexp.MustCompile(`A peak is (-?\d+) metres above sea level and a valley is (-?\d+) metres below sea level\.`)

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("arith.neg.elevation", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(7000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			m := rePrompt.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected prompt: %q", kp, p.Question)
			}
			high := mustAtoi(t, m[1], "high")
			depth := mustAtoi(t, m[2], "depth")
			if high < 0 || depth <= 0 {
				t.Fatalf("kp%d double negative or invalid elevation in prompt: %q", kp, p.Question)
			}
			want := high + depth
			wantEq := fmt.Sprintf("%d - (-%d) = %d", high, depth, want)
			if !strings.Contains(p.Explanation, wantEq) {
				t.Fatalf("kp%d explanation missing %q:\n%s", kp, wantEq, p.Explanation)
			}
			assertNumericGrade(t, router, want, mustAtoi(t, p.Answer, "answer"), high-depth, p.Question)
		}
	}
}

func TestNegativeBaseWorkedSolutionMatchesDisplayedParentheses(t *testing.T) {
	reg := newLiveArithRegistry(t)
	router := newArithRouter(t)
	reOutside := regexp.MustCompile(`Evaluate \$-\((\d+)\^\{(\d+)\}\)\$\.`)
	reInside := regexp.MustCompile(`Evaluate \$\(-(\d+)\)\^\{(\d+)\}\$\.`)

	seenOutside, seenInside := 0, 0
	for _, kp := range []int{1, 2, 3, 0} {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("arith.exp.negative_base", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(8000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			if m := reOutside.FindStringSubmatch(p.Question); m != nil {
				seenOutside++
				base, exp := mustAtoi(t, m[1], "base"), mustAtoi(t, m[2], "exp")
				want := -intPowIndependent(base, exp)
				if strings.Contains(p.Explanation, "not parenthesized") || strings.Contains(p.Explanation, "Without parentheses") {
					t.Fatalf("kp%d explanation contradicts displayed parentheses %q:\n%s", kp, p.Question, p.Explanation)
				}
				wantEq := fmt.Sprintf("-(%d^%d) = %d", base, exp, want)
				if !strings.Contains(p.Explanation, "negative sign is outside the parentheses") || !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("kp%d explanation missing outside-sign rule or %q:\n%s", kp, wantEq, p.Explanation)
				}
				assertNumericGrade(t, router, want, mustAtoi(t, p.Answer, "answer"), want+1, p.Question)
			} else if m := reInside.FindStringSubmatch(p.Question); m != nil {
				seenInside++
				base, exp := mustAtoi(t, m[1], "base"), mustAtoi(t, m[2], "exp")
				want := intPowIndependent(-base, exp)
				wantEq := fmt.Sprintf("(-%d)^%d = %d", base, exp, want)
				if !strings.Contains(p.Explanation, "negative sign is inside the parentheses") || !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("kp%d explanation missing inside-sign rule or %q:\n%s", kp, wantEq, p.Explanation)
				}
				assertNumericGrade(t, router, want, mustAtoi(t, p.Answer, "answer"), want+1, p.Question)
			} else {
				t.Fatalf("kp%d unexpected prompt: %q", kp, p.Question)
			}
		}
	}
	if seenOutside == 0 || seenInside == 0 {
		t.Fatalf("did not exercise both shapes: outside=%d inside=%d", seenOutside, seenInside)
	}
}
