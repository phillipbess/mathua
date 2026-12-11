package odes

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestHomogeneousMultipleChoiceOptionsGradeCorrectly(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)

	rawGen, err := reg.Get("ode.second_order.homogeneous")
	if err != nil {
		t.Fatalf("get generator: %v", err)
	}
	graded, ok := rawGen.(generator.GradedGenerator)
	if !ok {
		t.Fatalf("ode.second_order.homogeneous does not implement GradedGenerator")
	}

	odeRe := regexp.MustCompile(`\$y'' - (\d+) y' \+ (\d+) y = 0\$`)
	repeatedCount := 0
	distinctCount := 0
	numericCount := 0

	for seed := int64(1); seed <= 100; seed++ {
		p, err := reg.GenerateContext("ode.second_order.homogeneous", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       seed,
		})
		if err != nil {
			t.Fatalf("seed %d: generate: %v", seed, err)
		}

		opts := generator.ChoiceOptions(p.Question)
		if len(opts) == 0 {
			numericCount++
			if res := graded.Grade(p.Answer, p.Answer); !res.Correct {
				t.Fatalf("seed %d: numeric Grade(%q, %q) failed: %+v", seed, p.Answer, p.Answer, res)
			}
			if res := graded.Grade(p.Answer, "999999"); res.Correct {
				t.Fatalf("seed %d: numeric Grade(%q, 999999) accepted wrong answer", seed, p.Answer)
			}
			continue
		}

		if len(opts) != 4 {
			t.Fatalf("seed %d: got %d options, want 4 in %q", seed, len(opts), p.Question)
		}

		m := odeRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("seed %d: could not parse ODE from %q", seed, p.Question)
		}
		b, _ := strconv.Atoi(m[1])
		c, _ := strconv.Atoi(m[2])
		disc := b*b - 4*c
		if disc < 0 {
			t.Fatalf("seed %d: negative discriminant %d for MC question %q", seed, disc, p.Question)
		}

		var wantSolution string
		if disc == 0 {
			repeatedCount++
			r0 := b / 2
			wantSolution = fmt.Sprintf(`$y(x) = (c_1 + c_2 x) e^{%d x}$`, r0)
		} else {
			distinctCount++
			s := int(math.Round(math.Sqrt(float64(disc))))
			if s*s != disc || (b-s)%2 != 0 {
				t.Fatalf("seed %d: non-integer roots for b=%d c=%d", seed, b, c)
			}
			r1 := (b - s) / 2
			r2 := (b + s) / 2
			wantSolution = fmt.Sprintf(`$y(x) = c_1 e^{%d x} + c_2 e^{%d x}$`, r1, r2)
		}

		correctLetter := ""
		for _, letter := range []string{"A", "B", "C", "D"} {
			if opts[letter] == wantSolution {
				if correctLetter != "" {
					t.Fatalf("seed %d: duplicate correct options %s and %s in %q", seed, correctLetter, letter, p.Question)
				}
				correctLetter = letter
			}
		}
		if correctLetter == "" {
			t.Fatalf("seed %d: derived solution %q not found in options %v", seed, wantSolution, opts)
		}

		// Selecting the correct option resolves to opts[correctLetter], which must
		// match the stored answer and grade correct through the generator grader.
		if opts[correctLetter] != p.Answer {
			t.Fatalf("seed %d: option %s (%q) disagrees with stored Answer (%q)", seed, correctLetter, opts[correctLetter], p.Answer)
		}
		if res := graded.Grade(p.Answer, opts[correctLetter]); !res.Correct {
			t.Fatalf("seed %d: Grade(%q, option %s=%q) rejected correct choice: %+v", seed, p.Answer, correctLetter, opts[correctLetter], res)
		}

		for _, letter := range []string{"A", "B", "C", "D"} {
			if letter == correctLetter {
				continue
			}
			res := graded.Grade(p.Answer, opts[letter])
			if res.Correct {
				t.Fatalf("seed %d: Grade(%q, wrong option %s=%q) accepted distractor", seed, p.Answer, letter, opts[letter])
			}
			if res.Feedback != "Incorrect choice" {
				t.Fatalf("seed %d: wrong option %s feedback = %q, want %q", seed, letter, res.Feedback, "Incorrect choice")
			}
		}
	}

	if repeatedCount == 0 || distinctCount == 0 || numericCount == 0 {
		t.Fatalf("incomplete mode coverage: repeated=%d distinct=%d numeric=%d", repeatedCount, distinctCount, numericCount)
	}
}

func TestHomogeneousGradeAcceptsLegacyBackslashDelimiters(t *testing.T) {
	gen := &homogeneousGen{}
	legacyExpected := `\(y(x) = (c_1 + c_2 x) e^{3 x}\)`
	canonicalOption := `$y(x) = (c_1 + c_2 x) e^{3 x}$`
	wrongOption := `$y(x) = c_1 e^{3 x} + c_2 e^{-3 x}$`

	if res := gen.Grade(legacyExpected, canonicalOption); !res.Correct {
		t.Fatalf("Grade(%q, %q) rejected canonicalized option: %+v", legacyExpected, canonicalOption, res)
	}
	if res := gen.Grade(legacyExpected, wrongOption); res.Correct || res.Feedback != "Incorrect choice" {
		t.Fatalf("Grade(%q, %q) = %+v, want Incorrect choice", legacyExpected, wrongOption, res)
	}
	if res := gen.Grade(legacyExpected, ""); res.Correct {
		t.Fatalf("Grade(%q, empty) accepted empty answer", legacyExpected)
	}
}
