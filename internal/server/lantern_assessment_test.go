package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

const lessonPurpose = `{"purpose":"lantern"}`

func lessonFixture(t *testing.T) (*Server, *http.ServeMux, string, string) {
	t.Helper()
	s, mux, token, id := fullGraphEligibleFixture(t)
	if err := s.repo.SetDiagnosticCompleted(id); err != nil {
		t.Fatal(err)
	}
	return s, mux, token, id
}

func openLessonCheck(t *testing.T, mux *http.ServeMux, token string) map[string]any {
	t.Helper()
	res := quizPost(t, mux, "/api/quiz/session", lessonPurpose, token)
	if !lanternBool(res, "grade4") || lanternMapField(res, "lesson") == nil {
		t.Fatalf("lesson unavailable: %v", res)
	}
	return res
}

func lessonRequest(t *testing.T, res map[string]any, answer string, choice string, counts ...string) string {
	t.Helper()
	item := lanternMapField(res, "lesson")
	input := map[string]any{"session_id": res["session_id"], "concept_id": productID, "item_id": item["item_id"], "question": item["prompt"], "answer": answer, "elapsed": 8, "choice": choice, "counts": counts}
	if answer == "clue" {
		input["answer"] = ""
		input["clue"] = true
	}
	b, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func answerLesson(t *testing.T, mux *http.ServeMux, token string, res map[string]any, a string) map[string]any {
	t.Helper()
	return quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, res, a, ""), token)
}

// Build an independent key from only the visible terms. Do not read the
// session's private key or depend on option order.
func fiveRowsChoice(t *testing.T, res map[string]any) (string, []string) {
	t.Helper()
	return chooseFiveRows(t, res, 6)
}

func chooseFiveRows(t *testing.T, res map[string]any, ones int) (string, []string) {
	t.Helper()
	item := lanternMapField(res, "lesson")
	opts, ok := item["options"].([]any)
	if !ok || len(opts) != 4 {
		t.Fatalf("expected four unselected options: %v", item)
	}
	var choice string
	var ordered []string
	for _, raw := range opts {
		o := raw.(map[string]any)
		if len(o) != 2 {
			t.Fatalf("unexpected option metadata %v", o)
		}
		terms := o["terms"].([]any)
		counts := []string{}
		for _, term := range terms {
			switch term {
			case "5 × 20", "20 × 5":
				counts = append(counts, "100")
			case fmt.Sprintf("5 × %d", ones), fmt.Sprintf("%d × 5", ones):
				counts = append(counts, fmt.Sprint(ones*5))
			}
		}
		if len(counts) == 2 {
			if choice != "" {
				t.Fatal("two correct choices")
			}
			choice = lanternString(o, "id")
			ordered = counts
		}
	}
	if choice == "" {
		t.Fatal("missing correct choice")
	}
	return choice, ordered
}

func TestGrade4LessonEligibility(t *testing.T) {
	for _, practice := range []bool{false, true} {
		t.Run(fmt.Sprintf("practice=%v", practice), func(t *testing.T) {
			s, mux, tok, id := lessonFixture(t)
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "120")
			before := captureGrade4Storage(t, s, id)
			_, p, _ := openLanternMode(t, mux, tok, "1")
			if practice {
				for _, c := range [][2]string{{"amber", "24"}, {"total", "144"}, {"independent", "156"}} {
					p = decodeLanternResp(t, quizPost(t, mux, "/api/study/lantern", `{"step":"`+c[0]+`","answer":"`+c[1]+`"}`, tok))
				}
			}
			if p.AssessmentHref != lanternCheckHref || p.AssessmentLabel == "" {
				t.Fatalf("missing entry: %+v", p)
			}
			if code, _ := postJSONRaw(t, mux, "/api/quiz/session", "{}", tok); code != 409 {
				t.Fatalf("routine opened: %d", code)
			}
			res := openLessonCheck(t, mux, tok)
			item := lanternMapField(res, "lesson")
			if item["prompt"] != "4 × 23 = ?" || item["phase"] != "question" || lanternInt(item, "total") != 3 {
				t.Fatalf("initial task: %v", item)
			}
			if again := openLessonCheck(t, mux, tok); again["session_id"] != res["session_id"] || lanternMapField(again, "lesson")["item_id"] != item["item_id"] {
				t.Fatal("opened two runs")
			}
			_, p, _ = openLanternMode(t, mux, tok, "1")
			if p.Step != "quiz" || p.NextHref != lanternCheckHref+"&resume=1" {
				t.Fatalf("lost quiz on reopen: %+v", p)
			}
			assertGrade4StorageUnchanged(t, s, id, before)
		})
	}
	t.Run("locked", func(t *testing.T) {
		_, mux, _, _ := lessonFixture(t)
		tok, _ := quizGuest(t, mux)
		if code, _ := postJSONRaw(t, mux, "/api/quiz/session", lessonPurpose, tok); code != 409 {
			t.Fatalf("locked=%d", code)
		}
		if code, _ := postJSONRaw(t, mux, "/api/quiz/session", lessonPurpose, ""); code == 200 {
			t.Fatal("anonymous check")
		}
	})
	t.Run("review", func(t *testing.T) {
		s, mux, tok, id := lessonFixture(t)
		markPrereqDueForReview(t, s, id)
		if code, _ := postJSONRaw(t, mux, "/api/quiz/session", lessonPurpose, tok); code != 409 {
			t.Fatalf("bypassed review: %d", code)
		}
		_, p, _ := openLanternMode(t, mux, tok, "1")
		if p.AssessmentHref != "" {
			t.Fatal("lesson offered during review")
		}
	})
	t.Run("routine_first", func(t *testing.T) {
		_, mux, tok, _ := productFixture(t, "1")
		if code, _ := postJSONRaw(t, mux, "/api/quiz/session", lessonPurpose, tok); code != 409 {
			t.Fatalf("bypassed due quiz %d", code)
		}
		routine := quizPost(t, mux, "/api/quiz/session", "{}", tok)
		res := quizPost(t, mux, "/api/quiz/session", lessonPurpose, tok)
		if res["session_id"] != routine["session_id"] || res["lesson"] != nil {
			t.Fatalf("overrode routine: %v", res)
		}
	})
	t.Run("off", func(t *testing.T) {
		_, mux, tok, _ := productFixture(t, "")
		res := quizPost(t, mux, "/api/quiz/session", lessonPurpose, tok)
		if res["lesson"] != nil || res["grade4"] != nil || res["question"] == nil {
			t.Fatalf("changed ordinary quiz: %v", res)
		}
	})
}

func TestGrade4LessonFirstResults(t *testing.T) {
	for _, miss := range []string{"none", "calculation", "reasoning", "application"} {
		t.Run(miss, func(t *testing.T) {
			s, mux, tok, id := lessonFixture(t)
			first := openLessonCheck(t, mux, tok)
			answer := "092.0"
			if miss == "calculation" {
				answer = "93"
			}
			second := answerLesson(t, mux, tok, first, answer)
			if miss == "calculation" {
				if lanternMapField(second, "lesson")["phase"] != "practice" {
					t.Fatalf("miss: %v", second)
				}
				second = answerLesson(t, mux, tok, second, "92")
			}
			choice, counts := fiveRowsChoice(t, second)
			if miss == "reasoning" {
				counts[0], counts[1] = counts[1], counts[0]
			}
			third := quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, second, "", choice, counts...), tok)
			if miss == "reasoning" {
				if lanternMapField(third, "lesson")["phase"] != "practice" {
					t.Fatalf("swapped counts accepted %v", third)
				}
				third = quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, third, "", choice, counts[1], counts[0]), tok)
			}
			story := lanternMapField(third, "lesson")
			if story["unit"] != "muffins" || story["prompt"] != "Each of 7 trays holds 22 muffins. How many muffins are there altogether?" || story["guidance"] != nil || story["draft"] != nil || third["concept_name"] != nil {
				t.Fatalf("cued story %v", third)
			}
			answer = "154"
			if miss == "application" {
				answer = "144"
			}
			result := answerLesson(t, mux, tok, third, answer)
			if miss == "application" {
				result = answerLesson(t, mux, tok, result, "154")
			}
			if !lanternBool(result, "done") || s.quizActive(id) {
				t.Fatalf("unfinished session: %v", result)
			}
			rows, err := s.repo.GetAttemptsForStudent(id)
			if err != nil || len(rows) != 3 {
				t.Fatalf("expected three attempts, got %d, %v", len(rows), err)
			}
			e := quiz.EvidenceForLantern(rows)
			if len(e) != 3 || e.Complete() != (miss == "none") {
				t.Fatalf("incorrect coverage %+v", e)
			}
			for dim, entry := range e {
				if entry.Correct == (string(dim) == miss) || entry.Source != "quiz" {
					t.Fatalf("wrong first result %s %+v", dim, entry)
				}
			}
			if !strings.HasPrefix(e[quiz.Reasoning].Answer, "split,") || !strings.Contains(e[quiz.Reasoning].Answer, "100") {
				t.Fatal("lost term/count mapping")
			}
			if miss == "calculation" && e[quiz.Calculation].Answer != "93" || miss == "application" && e[quiz.Application].Answer != "144" {
				t.Fatal("correction replaced first miss")
			}
			xp, _, err := s.repo.GetXP(id)
			if err != nil || xp <= 0 {
				t.Fatalf("missing native XP %d %v", xp, err)
			}
			if since, err := storage.XPSinceLastQuiz(s.repo, id); err != nil || since != xp {
				t.Fatalf("lesson changed routine XP gate: %d of %d %v", since, xp, err)
			}
			forms, err := s.availableLanternForms(id)
			if err != nil || (miss == "none" && len(forms) != 0) {
				t.Fatalf("unexpected reassessment %+v: %v", forms, err)
			}
			if miss != "none" && (len(forms) != 1 || string(forms[0].Dimension) != miss || forms[0].Prompt() == e[forms[0].Dimension].Question) {
				t.Fatalf("expected only one fresh %s question: %+v", miss, forms)
			}
			before := captureGrade4Storage(t, s, id)
			if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", lessonRequest(t, third, answer, ""), tok); code == 200 {
				t.Fatal("replayed final item")
			}
			assertGrade4StorageUnchanged(t, s, id, before)
		})
	}
}

func assertLessonBrowserRecords(t *testing.T, s *Server, independent, help string) {
	t.Helper()
	rows, err := s.repo.GetAttemptsForStudent(independent)
	if err != nil || len(rows) != 3 || !quiz.EvidenceForLantern(rows).Complete() {
		t.Fatalf("browser check did not save three independent results: %+v, %v", rows, err)
	}
	if xp, _, err := s.repo.GetXP(independent); err != nil || xp <= 0 {
		t.Fatalf("independent XP %d %v", xp, err)
	}
	rows, err = s.repo.GetAttemptsForStudent(help)
	if err != nil || len(rows) != 1 || rows[0].Correct || rows[0].Answer != "81" || rows[0].Question != "4 × 23 = ?" {
		t.Fatalf("first miss or clue mismatch %+v %v", rows, err)
	}
	seen, err := s.lanternSeen(help)
	if err != nil || len(seen) != 2 || seen[0].Correction != "92" || seen[1].Clue == nil || len(seen[1].Clue.Counts) != 2 || seen[1].Clue.Counts[0] != "1" {
		t.Fatalf("draft or unscored correction missing %+v %v", seen, err)
	}
}
