package server

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/quiz"
)

func TestGrade4SplitProduct(t *testing.T) {
	s, _, _, _ := lessonFixture(t)
	key, ok := splitProductAnswer([2][2]int{{5, 20}, {5, 6}}, [2]string{"100", "30"})
	if !ok || !strings.HasPrefix(key, "split,") {
		t.Fatal("key")
	}
	for _, tc := range []struct {
		a, b           [2]int
		counts         [2]string
		valid, correct bool
	}{
		{[2]int{20, 5}, [2]int{5, 6}, [2]string{"0100.0", "30"}, true, true},
		{[2]int{6, 5}, [2]int{20, 5}, [2]string{"30", "100"}, true, true},
		{[2]int{5, 6}, [2]int{5, 20}, [2]string{"100", "30"}, true, false},
		{[2]int{5, 2}, [2]int{5, 6}, [2]string{"100", "30"}, true, false},
		{[2]int{1, 20}, [2]int{5, 6}, [2]string{"100", "30"}, true, false},
		{[2]int{5, 20}, [2]int{5, 6}, [2]string{"100", ""}, false, false},
		{[2]int{5, 20}, [2]int{5, 6}, [2]string{"100", "5*6"}, false, false},
		{[2]int{5, 20}, [2]int{5, 6}, [2]string{"100.00000001", "30"}, false, false},
	} {
		got, valid := splitProductAnswer([2][2]int{tc.a, tc.b}, tc.counts)
		if valid != tc.valid {
			t.Fatalf("validation %v", tc)
		}
		if valid {
			result := s.eng.GradeAnswerForQuestion(productConcept, "five rows", key, got)
			if result.Unavailable || result.Correct != tc.correct {
				t.Fatalf("graded %v, got %v", tc, result)
			}
		}
	}
	if s.eng.GradeAnswerForQuestion(productConcept, "five rows", key, "130").Correct {
		t.Fatal("a scalar cannot demonstrate reasoning")
	}
}

func TestGrade4AssessmentFormBank(t *testing.T) {
	s, _, _, _ := lessonFixture(t)
	// Independent keys in the order agreed with the teacher.
	expected := []int{92, 72, 78, 96, 130, 120, 140, 115, 154, 176, 198, 184}
	if len(quiz.LanternForms) != len(expected) {
		t.Fatal("the teacher must check every new form")
	}
	used := map[string]bool{}
	for i, f := range quiz.LanternForms {
		k := fmt.Sprintf("%d*%d", f.Rows, f.Width)
		if used[k] || f.Rows*f.Width != expected[i] {
			t.Fatalf("invalid form %s", k)
		}
		used[k] = true
		for _, forbidden := range []string{"6*23", "6*24", "6*26", "7*24", "6*22", "6*25", "6*27", "6*42"} {
			if k == forbidden {
				t.Fatalf("exposed %s", k)
			}
		}
		if strings.Contains(f.Prompt(), strconv.Itoa(expected[i])) {
			t.Fatalf("key visible %s", k)
		}
		if f.Dimension != quiz.Reasoning {
			continue
		}
		key, _ := splitProductAnswer(f.Split(), f.PartialCounts())
		for n := 0; n < 24; n++ {
			c := &quiz.LanternCheck{Choices: lanternChoices(f)}
			correct := 0
			for _, o := range c.Choices {
				counts := []string{}
				for _, term := range o.Terms {
					counts = append(counts, strconv.Itoa(term[0]*term[1]))
				}
				got, ok := lanternResponse(c, quiz.LanternDraft{Choice: o.ID, Counts: counts})
				if !ok {
					t.Fatal("invalid response")
				}
				if s.eng.GradeAnswerForQuestion(productConcept, f.Prompt(), key, got).Correct {
					correct++
				}
			}
			if correct != 1 {
				t.Fatalf("form %s has %d valid choices", k, correct)
			}
		}
	}
}
