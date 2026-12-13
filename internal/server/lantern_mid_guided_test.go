package server

import (
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"testing"
)

// Check the fact that the next wall needs at the transition. A later quiz
// response can arrive while the learner finishes adding the guided parts.
func TestGrade4MidGuidedFactChange(t *testing.T) {
	for _, change := range []string{"control", "miss", "miss then pass", "unrelated miss", "other profile"} {
		t.Run(change, func(t *testing.T) {
			s, mux, token, id := fullGraphEligibleFixture(t)
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "120")
			post := func(step, answer string) lanternPage {
				t.Helper()
				out := quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(step)+`,"answer":`+quoteJSON(answer)+`}`, token)
				if out["correct"] != true {
					t.Fatalf("%s rejected %s: %v", step, answer, out)
				}
				return decodeLanternResp(t, out)
			}
			_, first, _ := openLanternMode(t, mux, token, "1")
			if first.Step != "amber" || post("amber", "24").Step != "total" {
				t.Fatal("missing guided total")
			}

			if change != "control" {
				learner := id
				if change == "other profile" {
					_, learner = quizGuest(t, mux)
				}
				p := arithmetic.MultiplicationProblem(6, 6)
				if change == "unrelated miss" {
					p = arithmetic.MultiplicationProblem(7, 8)
				}
				seedQuizResponse(t, s, learner, "arith.mult.tables", p.Question, p.Answer, "42")
				if change == "miss then pass" {
					seedQuizResponse(t, s, id, "arith.mult.tables", p.Question, p.Answer, p.Answer)
				}
			}
			before := captureGrade4Storage(t, s, id)
			page := post("total", "144")
			if change == "miss" {
				_, again, _ := openLanternMode(t, mux, token, "1")
				for _, p := range []lanternPage{page, again} {
					if p.Step != "fact6" || p.Rows != 6 || p.Width != 6 || !p.itemDone("guided24") {
						t.Fatalf("expected one missing fact after 144: %+v", p)
					}
				}
				page = post("fact6", "36")
			}
			_, again, _ := openLanternMode(t, mux, token, "1")
			for _, p := range []lanternPage{page, again} {
				if p.Step != "independent" || p.Width != 26 || p.Rows != 6 || p.Assisted || p.First != "" {
					t.Fatalf("expected a fresh 6 by 26: %+v", p)
				}
			}
			if due, err := s.eng.QuizDue(id); err != nil || due {
				t.Fatalf("quiz eligibility changed: %v, %v", due, err)
			}
			assertGrade4StorageUnchanged(t, s, id, before)
		})
	}
}

func TestGrade4RepairFactBeforeFade(t *testing.T) {
	for _, tc := range []struct{ answer, want string }{{"36", "independent"}, {"6", "pause"}} {
		t.Run(tc.answer, func(t *testing.T) {
			s, mux, tok, id := fullGraphEligibleFixture(t)
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "120")
			_, p, _ := openLanternMode(t, mux, tok, "1")
			for _, c := range [][2]string{{"amber", "24"}, {"total", "144"}, {"fact6", "42"}, {"model-fact6", "continue"}, {"retry-fact6", tc.answer}} {
				if p.Step != c[0] {
					t.Fatalf("got %+v, want %s", p, c[0])
				}
				if p.Step == "total" {
					q := arithmetic.MultiplicationProblem(6, 6)
					seedQuizResponse(t, s, id, "arith.mult.tables", q.Question, q.Answer, "42")
				}
				before := captureGrade4Storage(t, s, id)
				p = decodeLanternResp(t, quizPost(t, mux, "/api/study/lantern", `{"step":"`+c[0]+`","answer":"`+c[1]+`"}`, tok))
				assertGrade4StorageUnchanged(t, s, id, before)
				if p.Step == "retry-fact6" && p.Draft != "" {
					t.Fatal("a previous answer filled a fresh check")
				}
			}
			if p.Step != tc.want || !p.itemDone("guided24") || p.Step == "independent" && (p.First != "" || p.Assisted) {
				t.Fatalf("after fresh response: %+v", p)
			}
		})
	}
}
