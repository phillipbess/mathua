package engine

import (
	"fmt"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4DistinctQuizAttempts(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	e := testEngine(t)
	st, err := e.CreateStudent("simultaneous-clock-ticks")
	if err != nil {
		t.Fatal(err)
	}
	store := e.repo.(*storage.SQLiteStore)
	if err := store.AwardXP(st.ID, 10, "seed", "seed:tick"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		r, err := e.SubmitQuizAnswerWithCompletion(st.ID, "a", "wrong", "42", 10, "Q1", nil, "same-quiz", i == 5)
		if err != nil {
			t.Fatal(err)
		}
		if (i < 5 && r.XPAdjustment != 0) || (i == 5 && (r.XPAdjustment != -2 || r.XPSource != "performance")) {
			t.Fatalf("answer %d adjustment %+v", i, r)
		}
	}
	rows, err := store.GetAttemptsForStudent(st.ID)
	if err != nil || len(rows) != 6 {
		t.Fatalf("rows=%d %v", len(rows), err)
	}
	signals, err := store.EffortSignalsSince(st.ID, time.Now().Add(-time.Hour), 100)
	if err != nil || len(signals) != len(rows) {
		t.Fatalf("signals=%d %v", len(signals), err)
	}
	keys := map[string]bool{}
	for _, s := range signals {
		keys[s.AttemptKey] = true
	}
	for _, r := range rows {
		if !keys[fmt.Sprintf("quiz-attempt:%d", r.ID)] {
			t.Fatalf("attempt %d missing", r.ID)
		}
	}
}

func TestGrade4LanternMatchedMastery(t *testing.T) {
	for _, flag := range []string{"0", "1"} {
		t.Run("flag"+flag, func(t *testing.T) {
			t.Setenv("MATHUA_GRADE4", flag)
			id := quiz.LanternConcept
			dag, err := concepts.Build([]concepts.Concept{{ID: id, Label: "Products", Domain: "arith", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}}})
			if err != nil {
				t.Fatal(err)
			}
			store, err := storage.NewSQLiteStore(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			reg := generator.NewRegistry()
			arithmetic.Register(reg)
			e := New(store, dag, reg, nil, nil)
			st, err := e.CreateStudent("matched")
			if err != nil {
				t.Fatal(err)
			}
			difficulty := 0.85
			submit := func(q, key string) {
				t.Helper()
				r, err := e.SubmitQuizAnswer(st.ID, id, key, key, 8, q, &difficulty)
				if err != nil || r == nil || !r.Correct {
					t.Fatalf("answer %s %+v %v", q, r, err)
				}
			}
			for i := 0; i < 18; i++ {
				p := arithmetic.MultiplicationProblem(32+i, 4)
				submit(p.Question, p.Answer)
			}
			want := mastery.StatusMastered
			if flag == "1" {
				want = mastery.StatusPracticing
			}
			check := func(status mastery.Status) {
				t.Helper()
				p, err := store.GetProgress(st.ID, id)
				if err != nil || p.Status != string(status) {
					t.Fatalf("want %s, got %+v %v", status, p, err)
				}
			}
			check(want)
			if flag == "1" {
				submit("4 × 23 = ?", "92")
				submit("There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?", "split,5 × 6: 30,5 × 20: 100")
				check(mastery.StatusPracticing)
				submit("Each of 7 trays holds 22 muffins. How many muffins are there altogether?", "154")
				check(mastery.StatusMastered)
			}
		})
	}
}
