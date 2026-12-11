package arithmetic

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func loadArithmeticGradingTypes(t *testing.T) map[string]grader.GradingType {
	t.Helper()
	raw, err := os.ReadFile("../../../data/concepts/arithmetic.json")
	if err != nil {
		t.Fatalf("read arithmetic concepts: %v", err)
	}
	var list []struct {
		ID          string `json:"id"`
		GradingType string `json:"grading_type"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("parse arithmetic concepts: %v", err)
	}
	out := make(map[string]grader.GradingType, len(list))
	for _, c := range list {
		out[c.ID] = grader.GradingType(c.GradingType)
	}
	return out
}

func newArithmeticLearnerRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	return reg
}

// TestArithSubZerosKP3NonNegativeGoalBalance guards against drawing an amount
// raised that exceeds the fundraiser goal and grading a negative dollar balance.
func TestArithSubZerosKP3NonNegativeGoalBalance(t *testing.T) {
	reg := newArithmeticLearnerRegistry(t)
	types := loadArithmeticGradingTypes(t)
	gt := types["arith.sub.zeros"]
	if gt == "" {
		t.Fatal("missing grading_type for arith.sub.zeros")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`goal of (\d+) dollars and has raised (\d+) dollars`)
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.sub.zeros", generator.GeneratorContext{
			KPOrdinal:  3,
			Difficulty: 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", i, err)
		}
		match := re.FindStringSubmatch(p.Question)
		if match == nil {
			t.Fatalf("seed %d: unexpected KP3 prompt: %q", i, p.Question)
		}
		goal, _ := strconv.Atoi(match[1])
		raised, _ := strconv.Atoi(match[2])
		if raised >= goal {
			t.Fatalf("seed %d: raised %d is not strictly below goal %d in %q (key=%q)", i, raised, goal, p.Question, p.Answer)
		}
		want := goal - raised
		wantStr := strconv.Itoa(want)
		if res := router.Grade(gt, p.Answer, wantStr); !res.Correct {
			t.Fatalf("seed %d: %q rejected true remaining %s (key=%q): %+v", i, p.Question, wantStr, p.Answer, res)
		}
		if res := router.Grade(gt, p.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("seed %d: %q accepted wrong remaining %d (key=%q)", i, p.Question, want+1, p.Answer)
		}
		wantEq := fmt.Sprintf("%d - %d = %d", goal, raised, want)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("seed %d: explanation %q missing equation %q", i, p.Explanation, wantEq)
		}
	}
}

// TestArithFactorDivisibilityKP2UniqueMissingDigit verifies that every
// three-digit divisibility-by-9 prompt has exactly one valid missing digit in
// 0..9 (preventing ambiguous a+c == 9 prompts where both 0 and 9 work).
func TestArithFactorDivisibilityKP2UniqueMissingDigit(t *testing.T) {
	reg := newArithmeticLearnerRegistry(t)
	types := loadArithmeticGradingTypes(t)
	gt := types["arith.factor.divisibility"]
	if gt == "" {
		t.Fatal("missing grading_type for arith.factor.divisibility")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`three-digit number (\d)_(\d) is divisible by 9`)
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.factor.divisibility", generator.GeneratorContext{
			KPOrdinal:  2,
			Difficulty: 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", i, err)
		}
		match := re.FindStringSubmatch(p.Question)
		if match == nil {
			t.Fatalf("seed %d: unexpected KP2 prompt: %q", i, p.Question)
		}
		a, _ := strconv.Atoi(match[1])
		c, _ := strconv.Atoi(match[2])
		var valid []int
		for d := 0; d <= 9; d++ {
			if (100*a+10*d+c)%9 == 0 {
				valid = append(valid, d)
			}
		}
		if len(valid) != 1 {
			t.Fatalf("seed %d: %q has %d valid missing digits %v (must be unique)", i, p.Question, len(valid), valid)
		}
		want := valid[0]
		if res := router.Grade(gt, p.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("seed %d: %q rejected unique digit %d (key=%q): %+v", i, p.Question, want, p.Answer, res)
		}
		for other := 0; other <= 9; other++ {
			if other == want {
				continue
			}
			if res := router.Grade(gt, p.Answer, strconv.Itoa(other)); res.Correct {
				t.Fatalf("seed %d: %q accepted wrong digit %d (key=%q)", i, p.Question, other, p.Answer)
			}
		}
	}
}

// TestArithSubBorrowDigitsAndRenderedSolution guards against onesB = 10 digit
// overflow and the false tens_a - 1 = tens_left equation in the worked solution.
func TestArithSubBorrowDigitsAndRenderedSolution(t *testing.T) {
	reg := newArithmeticLearnerRegistry(t)
	types := loadArithmeticGradingTypes(t)
	gt := types["arith.sub.borrow"]
	if gt == "" {
		t.Fatal("missing grading_type for arith.sub.borrow")
	}
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	rePrompt := regexp.MustCompile(`\$(\d+) - (\d+) = \?\$`)
	reSub3 := regexp.MustCompile(`(\d+)\s*[−-]\s*(\d+)\s*[−-]\s*(\d+)\s*=\s*(-?\d+)`)
	reSub2 := regexp.MustCompile(`(\d+)\s*[−-]\s*(\d+)\s*=\s*(-?\d+)`)
	for _, diff := range []float64{0.0, 0.2, 0.4, 0.6, 0.8, 1.0} {
		for i := 0; i < 100; i++ {
			p, err := reg.GenerateContext("arith.sub.borrow", generator.GeneratorContext{
				Difficulty: diff,
				Seed:       int64(1000 + i),
			})
			if err != nil {
				t.Fatalf("diff=%.1f seed %d: generate: %v", diff, i, err)
			}
			match := rePrompt.FindStringSubmatch(p.Question)
			if match == nil {
				t.Fatalf("diff=%.1f seed %d: unexpected prompt %q", diff, i, p.Question)
			}
			a, _ := strconv.Atoi(match[1])
			b, _ := strconv.Atoi(match[2])
			onesA, tensA := a%10, a/10
			onesB, tensB := b%10, b/10
			if onesB <= onesA || onesB > 9 {
				t.Fatalf("diff=%.1f seed %d: %q does not require valid single-digit borrow (onesA=%d onesB=%d)", diff, i, p.Question, onesA, onesB)
			}
			if p.Facts["ones_a"] != strconv.Itoa(onesA) || p.Facts["tens_a"] != strconv.Itoa(tensA) {
				t.Fatalf("diff=%.1f seed %d: %q published mismatched a digits ones_a=%q tens_a=%q", diff, i, p.Question, p.Facts["ones_a"], p.Facts["tens_a"])
			}
			if p.Facts["ones_b"] != strconv.Itoa(onesB) || p.Facts["tens_b"] != strconv.Itoa(tensB) {
				t.Fatalf("diff=%.1f seed %d: %q published mismatched b digits ones_b=%q tens_b=%q", diff, i, p.Question, p.Facts["ones_b"], p.Facts["tens_b"])
			}
			want := a - b
			if want <= 0 {
				t.Fatalf("diff=%.1f seed %d: non-positive difference %d for %q", diff, i, want, p.Question)
			}
			if res := router.Grade(gt, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("diff=%.1f seed %d: %q rejected %d (key=%q): %+v", diff, i, p.Question, want, p.Answer, res)
			}
			if res := router.Grade(gt, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("diff=%.1f seed %d: %q accepted wrong answer %d (key=%q)", diff, i, p.Question, want+1, p.Answer)
			}
			if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
				t.Fatalf("diff=%.1f seed %d: unresolved placeholders %v in %q", diff, i, left, p.Explanation)
			}
			// Check every rendered 3-term and 2-term subtraction equation independently.
			eqChecked := 0
			cleaned := reSub3.ReplaceAllStringFunc(p.Explanation, func(eq string) string {
				m := reSub3.FindStringSubmatch(eq)
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				z, _ := strconv.Atoi(m[3])
				r, _ := strconv.Atoi(m[4])
				eqChecked++
				if x-y-z != r {
					t.Errorf("diff=%.1f seed %d: false equation %q in %q", diff, i, eq, p.Explanation)
				}
				return ""
			})
			for _, m := range reSub2.FindAllStringSubmatch(cleaned, -1) {
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				r, _ := strconv.Atoi(m[3])
				eqChecked++
				if x-y != r {
					t.Errorf("diff=%.1f seed %d: false equation %q in %q", diff, i, m[0], p.Explanation)
				}
			}
			if eqChecked < 2 {
				t.Fatalf("diff=%.1f seed %d: expected rendered subtraction equations, checked %d in %q", diff, i, eqChecked, p.Explanation)
			}
			if t.Failed() {
				return
			}
		}
	}
}
