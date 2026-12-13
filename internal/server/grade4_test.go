package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

const productID = "arith.mult.double"

type fixedProduct struct{ testGen }

func (*fixedProduct) Generate(ctx generator.GeneratorContext) generator.Problem {
	return arithmetic.MultiplicationProblem(25, 6)
}

func productFixture(t *testing.T, flag string) (*Server, *http.ServeMux, string, string) {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", flag)
	d, err := concepts.Build([]concepts.Concept{{ID: productID, Label: "Multiplication", Domain: "arith", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}}})
	if err != nil {
		t.Fatal(err)
	}
	db, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	reg := generator.NewRegistry()
	reg.Register(productID, &fixedProduct{})
	var library *lessons.Loader
	if os.Getenv("MATHUA_GRADE4_BROWSER") == "1" {
		library, err = lessons.Load("../../data/lessons")
		if err != nil {
			t.Fatal(err)
		}
	}
	s := New(engine.New(db, d, reg, library, nil), db, auth.New(db))
	mux := http.NewServeMux()
	s.Register(mux)
	token, id := quizGuest(t, mux)
	seedQuizLearned(t, db, id, productID, string(mastery.StatusPracticing), 0.5)
	if err := db.AwardXP(id, engine.QuizGateXP, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	return s, mux, token, id
}

// The baseline accepts unknown JSON fields. A client-only flag cannot withhold credit.
func TestGrade4Baseline(t *testing.T) {
	for _, path := range []string{"study", "quiz"} {
		for _, extra := range []string{"", `,"clue":true`} {
			s, mux, token, id := productFixture(t, "")
			body := `{"concept_id":"arith.mult.double","answer":"150","elapsed":8` + extra
			if path == "quiz" {
				session := quizPost(t, mux, "/api/quiz/session", "{}", token)
				body += `,"session_id":"` + session["session_id"].(string) + `"}`
			} else {
				s.eng.SetStudyAnchorBatch(id, productID, map[string]engine.Anchor{"6 x 25 = ?": {Answer: "150"}})
				body += `,"question":"6 x 25 = ?","submission_id":"first"}`
			}
			result := quizPost(t, mux, "/api/"+path+"/answer", body, token)
			rows, err := s.repo.GetAttemptsForStudent(id)
			if err != nil || len(rows) != 1 || !rows[0].Correct || rows[0].Answer != "150" {
				t.Fatalf("%v %v %v", result, rows, err)
			}
			t.Logf("route=%s extra=%q correct=%v source=%s xp=%v", path, extra, rows[0].Correct, rows[0].Source, result["xp"])
		}
	}
}

func seedTableFact(t *testing.T, s *Server, id string) {
	t.Helper()
	prior, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.repo.RecordAttempt(storage.AttemptEntry{SessionID: prior.ID, StudentID: id, ConceptID: "arith.mult.tables", Source: "quiz", Question: `\(6 \times 7 = ?\)`, Answer: "42", Expected: "42", Correct: true, Timestamp: time.Now()}); err != nil {
		t.Fatal(err)
	}

}
func TestGrade4QuizPractice(t *testing.T) {
	for clues := 0; clues <= 2; clues++ {
		help := clues > 0
		s, mux, token, id := productFixture(t, "1")
		seedTableFact(t, s, id)
		resume := func() map[string]any { return quizPost(t, mux, "/api/quiz/session", "{}", token) }
		session := resume()
		sid := session["session_id"].(string)
		send := func(question, answer string, clue bool) string {
			flag := ""
			if clue {
				flag = `,"clue":true`
			}
			return `{"concept_id":"arith.mult.double","session_id":"` + sid + `","elapsed":7,"question":` + quoteJSON(question) + `,"answer":` + quoteJSON(answer) + flag + `}`
		}
		submit := func(body string) map[string]any { return quizPost(t, mux, "/api/quiz/answer", body, token) }
		question := session["question"].(string)
		if help {
			submit(send(question, "12", true))
			submit(send(question, "", true))
			if resume()["practice"].(map[string]any)["draft"] != "12" {
				t.Fatal("draft lost")
			}
		}
		body := send(question, "150", false)
		result := submit(body)
		rows, err := s.repo.GetRecentAttemptsForConcept(id, productID, 10)
		if err != nil {
			t.Fatal(err)
		}
		if !help {
			rec, err := s.eng.RecommendNext(id, nil)
			if err != nil || rec.Primary == nil || rec.Primary.ConceptID != productID || rec.Primary.Kind != "learn" {
				t.Fatalf("recommendation: %+v %v", rec, err)
			}
			t.Logf("after 150: kind=%s concept=%s reason=%v", rec.Primary.Kind, rec.Primary.ConceptID, rec.Primary.Reason)

			if len(rows) != 1 || !rows[0].Correct || rows[0].Source != "quiz" || result["done"] != true {
				t.Fatal(rows, result)
			}
			continue
		}
		if len(rows) != 0 || result["practice_correct"] != true || result["replacement"] != `\(27 \times 6 = ?\)` {
			t.Fatal(rows, result)
		}
		if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", body, token); code != 409 {
			t.Fatal("stale answer", code)
		}
		next := resume()
		if next["question"] != result["replacement"] || next["practice"] != nil || next["closed_book"] != true {
			t.Fatal(next)
		}
		q := next["question"].(string)
		if clues == 1 {
			result = submit(send(q, "162", false))
			rows, err = s.repo.GetRecentAttemptsForConcept(id, productID, 10)
			if err != nil || len(rows) != 1 || rows[0].Answer != "162" || !rows[0].Correct || result["done"] != true {
				t.Fatal(rows, result, err)
			}
			continue
		}
		submit(send(q, "", true))
		if resume()["practice"].(map[string]any)["draft"] != "" {
			t.Fatal("blank changed")
		}
		submit(send(q, "162", false))
		if resume()["practice"].(map[string]any)["model"] != true {
			t.Fatal("missing smaller model")
		}
		xp, _, err := s.repo.GetXP(id)
		if err != nil || xp != engine.QuizGateXP {
			t.Fatal(xp, err)
		}
		if rows, err = s.repo.GetRecentAttemptsForConcept(id, productID, 10); err != nil || len(rows) != 0 {
			t.Fatal(rows, err)
		}
	}
}

func TestGrade4NoUnknownReplacement(t *testing.T) {
	s, mux, token, id := productFixture(t, "1")
	session := quizPost(t, mux, "/api/quiz/session", "{}", token)
	body := `{"concept_id":"arith.mult.double","session_id":"` + session["session_id"].(string) + `","question":` + quoteJSON(session["question"].(string))
	quizPost(t, mux, "/api/quiz/answer", body+`,"clue":true}`, token)
	result := quizPost(t, mux, "/api/quiz/answer", body+`,"answer":"123"}`, token)
	if result["practice_correct"] != false || result["replacement"] != nil || result["practice"].(map[string]any)["model"] != true {
		t.Fatal(result)
	}
	if rows, err := s.repo.GetAttemptsForStudent(id); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
}

// Opt in explicitly. The browser talks to an isolated real API and SQLite store.
func TestGrade4Browser(t *testing.T) {
	if os.Getenv("MATHUA_GRADE4_BROWSER") != "1" {
		t.Skip("set MATHUA_GRADE4_BROWSER=1 to run Playwright")
	}
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://127.0.0.1:4319")
	s, mux, token, id := productFixture(t, "1")
	seedTableFact(t, s, id)
	independentToken, independent := quizGuest(t, mux)
	seedQuizLearned(t, s.repo, independent, productID, string(mastery.StatusPracticing), 0.5)
	if err := s.repo.AwardXP(independent, engine.QuizGateXP, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	seedTableFact(t, s, independent)
	learnToken, learnID := quizGuest(t, mux)
	seedLanternFacts(t, s, learnID)
	seedTens(t, s, learnID, "120")
	repairToken, repairID := quizGuest(t, mux)
	seedLanternFacts(t, s, repairID)
	seedTens(t, s, repairID, "12")
	unknownToken, unknownID := quizGuest(t, mux)
	api := httptest.NewServer(mux)
	defer api.Close()
	cmd := exec.Command("node", "node_modules/@playwright/test/cli.js", "test", "--config=playwright.grade4.config.ts")
	cmd.Dir = "../../web/next-app"
	cmd.Env = append(os.Environ(), "NEXT_PUBLIC_API_URL="+api.URL, "GRADE4_TEMP_ID="+id, "GRADE4_TEMP_TOKEN="+token, "GRADE4_INDEPENDENT_ID="+independent, "GRADE4_INDEPENDENT_TOKEN="+independentToken, "GRADE4_LEARN_ID="+learnID, "GRADE4_LEARN_TOKEN="+learnToken,
		"GRADE4_REPAIR_ID="+repairID, "GRADE4_REPAIR_TOKEN="+repairToken,
		"GRADE4_UNKNOWN_ID="+unknownID, "GRADE4_UNKNOWN_TOKEN="+unknownToken)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for student, want := range map[string]int{learnID: 1, repairID: 1, unknownID: 0} {
		records, err := s.repo.GetRecentAttemptsForConcept(student, productID, 10)
		if err != nil || len(records) != want {
			t.Fatal("learn attempts changed", records, err)
		}
	}
	rows, err := s.repo.GetRecentAttemptsForConcept(id, productID, 10)
	if err != nil || len(rows) != 0 {
		t.Fatalf("assisted work was scored: %v %v", rows, err)
	}
	rows, err = s.repo.GetRecentAttemptsForConcept(independent, productID, 10)
	if err != nil || len(rows) != 1 || rows[0].Answer != "150" || !rows[0].Correct || rows[0].Source != "quiz" {
		t.Fatalf("independent credit: %v %v", rows, err)
	}
	if earned, err := storage.XPSinceLastQuiz(s.repo, independent); err != nil || earned != 0 {
		t.Fatalf("XP after quiz=%d err=%v", earned, err)
	}
}

func TestGrade4EquivalentWall(t *testing.T) {
	for _, tc := range []struct {
		rows, from, to int
		want           bool
	}{
		{2, 20, 22, false}, {6, 16, 17, false}, {6, 17, 16, false}, {6, 25, 27, true}, {3, 23, 24, false}, {6, 25, 35, false}, {6, 25, 25, false}, {6, 25, 21, false},
	} {
		if equivalentWall(tc.rows, tc.from, tc.to) != tc.want {
			t.Errorf("wrong replacement classification %+v", tc)
		}
	}
}

func seedLanternFacts(t *testing.T, s *Server, id string) {
	t.Helper()
	seedQuizResponse(t, s, id, "arith.mult.concept", "3 groups of 4 = ?", "12", "12")
	for _, n := range []int{3, 4} {
		p := arithmetic.MultiplicationProblem(n, 2)
		seedQuizResponse(t, s, id, "arith.mult.tables", p.Question, p.Answer, p.Answer)
	}
	for _, n := range []int{2, 3, 4, 6} {
		p := arithmetic.MultiplicationProblem(n, 6)
		seedQuizResponse(t, s, id, "arith.mult.tables", p.Question, p.Answer, p.Answer)
	}
}

func TestGrade4Lantern(t *testing.T) {
	s, mux, token, id := productFixture(t, "1")
	before, _ := s.repo.GetProgress(id, productID)
	xp, _, _ := s.repo.GetXP(id)
	if page, _, err := s.lanternPrompt(id); err != nil || page.Step != "groups" {
		t.Fatal("unknown facts", err)
	}
	seedLanternFacts(t, s, id)
	seedTens(t, s, id, "120")
	post := func(step, answer string) map[string]any {
		return quizPost(t, mux, "/api/study/lantern", `{"step":"`+step+`","answer":"`+answer+`"}`, token)
	}
	if post("amber", "144")["correct"] != false {
		t.Fatal("accepted total for amber")
	}
	if post("amber", "24")["correct"] != true {
		t.Fatal("rejected amber")
	}
	if post("total", "24")["correct"] != false {
		t.Fatal("accepted subtotal as total")
	}
	if rows, err := s.repo.GetRecentAttemptsForConcept(id, productID, 10); err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	prompt := post("total", "144")["lantern"].(map[string]any)
	if prompt["step"] != "independent" {
		t.Fatal(prompt)
	}
	if post("total", "144")["lantern"].(map[string]any)["step"] != "independent" {
		t.Fatal("stale response changed prompt")
	}
	if post("independent", "146")["correct"] != false {
		t.Fatal("accepted incorrect total")
	}
	if post("independent", "156")["correct"] != true {
		t.Fatal("rejected correct total")
	}
	post("independent", "156")
	page, _, err := s.lanternPrompt(id)
	if err != nil || page.Step != "done" || page.First != "146" {
		t.Fatal(page, err)
	}
	after, err := s.repo.GetProgress(id, productID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("practice changed progress", before, after, err)
	}
	if got, _, err := s.repo.GetXP(id); err != nil || got != xp {
		t.Fatal("practice changed XP", got, err)
	}
	if rows, err := s.repo.GetRecentAttemptsForConcept(id, productID, 10); err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
}

func openLantern(t *testing.T, mux *http.ServeMux, token string) string {
	t.Helper()
	req := httptest.NewRequest("GET", "/api/lessons/arith.mult.double/practice?lantern=1&count=1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var data struct {
		Lantern   lanternPage
		Questions []any
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &data) != nil {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if len(data.Questions) > 0 {
		return "ordinary batch"
	}
	return data.Lantern.Step
}

func seedQuizResponse(t *testing.T, s *Server, id, concept, question, expected, answer string) {
	t.Helper()
	prior, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.repo.RecordAttempt(storage.AttemptEntry{SessionID: prior.ID, StudentID: id, ConceptID: concept, Source: "quiz", Question: question, Answer: answer, Expected: expected, Correct: answer == expected, Timestamp: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
}

func seedTens(t *testing.T, s *Server, id, answer string) {
	t.Helper()
	p := arithmetic.MultiplicationProblem(20, 6)
	seedQuizResponse(t, s, id, productConcept, p.Question, p.Answer, answer)
}

func TestGrade4TensRouting(t *testing.T) {
	for _, tc := range []struct{ answer, want string }{{"", "tens"}, {"12", "units"}, {"120", "amber"}, {"100", "bundles"}} {
		s, mux, token, id := productFixture(t, "1")
		if got := openLantern(t, mux, token); got != "groups" {
			t.Errorf("unknown rows got %s", got)
		}
		seedLanternFacts(t, s, id)
		if tc.answer != "" {
			seedTens(t, s, id, tc.answer)
		}
		if got := openLantern(t, mux, token); got != tc.want {
			t.Errorf("previous answer %q got %s want %s", tc.answer, got, tc.want)
		}
	}
}

func TestGrade4TensRepair(t *testing.T) {
	s, mux, token, id := productFixture(t, "1")
	seedLanternFacts(t, s, id)
	before, _ := s.repo.GetProgress(id, productID)
	xp, _, _ := s.repo.GetXP(id)
	for _, tc := range []struct{ step, answer, next string }{
		{"tens", "12", "units"}, {"tens", "120", "units"}, {"units", "tens", "bundles"},
		{"bundles", "continue", "check4"}, {"check4", "8", "smaller"}, {"smaller", "continue", "check3"},
		{"check3", "60", "amber"},
	} {
		result := quizPost(t, mux, "/api/study/lantern", `{"step":"`+tc.step+`","answer":"`+tc.answer+`"}`, token)
		if got := openLantern(t, mux, token); got != tc.next {
			t.Fatalf("%s got %s want %s (%v)", tc.step, got, tc.next, result)
		}
	}
	after, err := s.repo.GetProgress(id, productID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("progress changed", err)
	}
	if got, _, err := s.repo.GetXP(id); err != nil || got != xp {
		t.Fatal("XP changed", got, err)
	}
	if rows, err := s.repo.GetRecentAttemptsForConcept(id, productID, 10); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
}

func TestGrade4RepairRequiresFreshKnownFacts(t *testing.T) {
	s, _, _, id := productFixture(t, "1")
	check := func(step, want string) {
		t.Helper()
		history, err := s.repo.GetAttemptsForStudent(id)
		if err != nil {
			t.Fatal(err)
		}
		page := lanternPage{Step: step}
		s.advanceWall(&page, history, "continue")
		if page.Step != want {
			t.Fatalf("got %v want %v", page.Step, want)
		}
	}
	check("bundles", "pair4")
	check("smaller", "pair3")
	seedLanternFacts(t, s, id)
	check("bundles", "check4")
	seedQuizResponse(t, s, id, productID, arithmetic.MultiplicationProblem(20, 4).Question, "80", "80")
	check("bundles", "check3")
	seedQuizResponse(t, s, id, productID, arithmetic.MultiplicationProblem(3, 20).Question, "60", "60")
	check("bundles", "pause")
}

// Check the actual course graph too. The one-concept browser fixture cannot
// prove that table evidence and access to multiplication are distinct.
func TestGrade4RealGraphTens(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	dag, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatal(err)
	}
	db, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	s := New(engine.New(db, dag, reg, nil, nil), db, auth.New(db))
	mux := http.NewServeMux()
	s.Register(mux)
	token, id := quizGuest(t, mux)
	if page, _, err := s.lanternPrompt(id); err != nil || page.Step != "" {
		t.Fatal("locked learner entered lesson", page, err)
	}
	if code, _ := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"amber","answer":"24"}`, token); code != 409 {
		t.Fatalf("locked response %d", code)
	}
	seen := map[string]bool{}
	var seedPrereqs func(string)
	seedPrereqs = func(cid string) {
		for _, c := range dag.PrereqsOf(cid) {
			if seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			seedPrereqs(c.ID)
			seedQuizLearned(t, db, id, c.ID, string(mastery.StatusMastered), 0)
		}
	}
	seedPrereqs(productID)
	if got := openLantern(t, mux, token); got != "groups" {
		t.Fatal(got)
	}
	seedLanternFacts(t, s, id)
	if got := openLantern(t, mux, token); got != "tens" {
		t.Fatal(got)
	}
	seedTens(t, s, id, "120")
	if got := openLantern(t, mux, token); got != "amber" {
		t.Fatal(got)
	}
	seedTens(t, s, id, "12")
	if got := openLantern(t, mux, token); got != "units" {
		t.Fatal(got)
	}
}

func TestGrade4TensDisabled(t *testing.T) {
	_, mux, token, _ := productFixture(t, "")
	if got := openLantern(t, mux, token); got != "ordinary batch" {
		t.Fatal(got)
	}
	if code, _ := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"tens","answer":"12"}`, token); code != 404 {
		t.Fatal(code)
	}
}
