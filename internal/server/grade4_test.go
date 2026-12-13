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
	wall23Token, wall23ID := quizGuest(t, mux)
	seedLanternFacts(t, s, wall23ID)
	seedTens(t, s, wall23ID, "120")
	wall23Before := captureGrade4Storage(t, s, wall23ID)
	api := httptest.NewServer(mux)
	defer api.Close()
	cmd := exec.Command("node", "node_modules/@playwright/test/cli.js", "test", "--config=playwright.grade4.config.ts")
	cmd.Dir = "../../web/next-app"
	cmd.Env = append(os.Environ(), "NEXT_PUBLIC_API_URL="+api.URL, "GRADE4_TEMP_ID="+id, "GRADE4_TEMP_TOKEN="+token, "GRADE4_INDEPENDENT_ID="+independent, "GRADE4_INDEPENDENT_TOKEN="+independentToken, "GRADE4_LEARN_ID="+learnID, "GRADE4_LEARN_TOKEN="+learnToken,
		"GRADE4_REPAIR_ID="+repairID, "GRADE4_REPAIR_TOKEN="+repairToken,
		"GRADE4_UNKNOWN_ID="+unknownID, "GRADE4_UNKNOWN_TOKEN="+unknownToken,
		"GRADE4_WALL23_ID="+wall23ID, "GRADE4_WALL23_TOKEN="+wall23Token)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for student, want := range map[string]int{learnID: 1, repairID: 1, unknownID: 0, wall23ID: 1} {
		records, err := s.repo.GetRecentAttemptsForConcept(student, productID, 10)
		if err != nil || len(records) != want {
			t.Fatal("learn attempts changed", records, err)
		}
	}
	wall23Records, err := s.repo.GetRecentAttemptsForConcept(wall23ID, productID, 10)
	if err != nil || len(wall23Records) != 1 || wall23Records[0].Answer != "120" || !wall23Records[0].Correct || wall23Records[0].Source != "quiz" {
		t.Fatalf("wall23 attempts changed: %v %v", wall23Records, err)
	}
	assertGrade4StorageUnchanged(t, s, wall23ID, wall23Before)
	wall23Bookmark, found := readLanternBookmark(t, s, wall23ID)
	if !found {
		t.Fatal("wall23 study_lantern bookmark missing")
	}
	assertWall23Evidence(t, wall23Bookmark, "total", "", false, false, "123", true, true, true)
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

type grade4StorageSnapshot struct {
	progress *storage.ConceptProgress
	xp       int
	xpToday  int
	attempts []storage.AttemptEntry
}

func captureGrade4Storage(t *testing.T, s *Server, id string) grade4StorageSnapshot {
	t.Helper()
	progress, err := s.repo.GetProgress(id, productID)
	if err != nil {
		t.Fatal(err)
	}
	xp, xpToday, err := s.repo.GetXP(id)
	if err != nil {
		t.Fatal(err)
	}
	attempts, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	return grade4StorageSnapshot{
		progress: progress,
		xp:       xp,
		xpToday:  xpToday,
		attempts: attempts,
	}
}

func assertGrade4StorageUnchanged(t *testing.T, s *Server, id string, before grade4StorageSnapshot) {
	t.Helper()
	after := captureGrade4Storage(t, s, id)
	if !reflect.DeepEqual(before.progress, after.progress) {
		t.Fatalf("progress changed: before=%+v after=%+v", before.progress, after.progress)
	}
	if before.xp != after.xp || before.xpToday != after.xpToday {
		t.Fatalf("XP changed: before=(%d,%d) after=(%d,%d)", before.xp, before.xpToday, after.xp, after.xpToday)
	}
	if !reflect.DeepEqual(before.attempts, after.attempts) {
		t.Fatalf("attempts changed: before=%+v after=%+v", before.attempts, after.attempts)
	}
}

func openLanternMode(t *testing.T, mux *http.ServeMux, token, mode string) (int, lanternPage, int) {
	t.Helper()
	req := httptest.NewRequest("GET", "/api/lessons/arith.mult.double/practice?lantern="+mode+"&count=1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		return rec.Code, lanternPage{}, 0
	}
	var data struct {
		Lantern   lanternPage
		Questions []any
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(rec.Code, rec.Body.String(), err)
	}
	return rec.Code, data.Lantern, len(data.Questions)
}

func readLanternBookmark(t *testing.T, s *Server, id string) (lanternPage, bool) {
	t.Helper()
	data, _, found, err := s.repo.GetServerSession(lanternBookmark, id)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		return lanternPage{}, false
	}
	var page lanternPage
	if err := json.Unmarshal([]byte(data), &page); err != nil {
		t.Fatal(err)
	}
	return page, true
}

func assertLanternPage(t *testing.T, page lanternPage, step, first string, assisted, repaired bool) {
	t.Helper()
	if page.Step != step || page.First != first || page.Assisted != assisted || page.Repaired != repaired || page.Rows != 6 || page.Width != 23 {
		t.Fatalf("got page=%+v want step=%q first=%q assisted=%v repaired=%v rows=6 width=23", page, step, first, assisted, repaired)
	}
}

func assertWall23Evidence(t *testing.T, page lanternPage, step, first string, assisted, repaired bool, wall23First string, wall23Done, wall23Assisted, wall23Repaired bool) {
	t.Helper()
	if page.Step != step || page.First != first || page.Assisted != assisted || page.Repaired != repaired || page.Wall23Done != wall23Done || page.Wall23First != wall23First || page.Wall23Assisted != wall23Assisted || page.Wall23Repaired != wall23Repaired {
		t.Fatalf("got page=%+v want step=%q first=%q assisted=%v repaired=%v wall23_done=%v wall23_first=%q wall23_assisted=%v wall23_repaired=%v", page, step, first, assisted, repaired, wall23Done, wall23First, wall23Assisted, wall23Repaired)
	}
}

func decodeLanternResp(t *testing.T, raw map[string]any) lanternPage {
	t.Helper()
	encoded, err := json.Marshal(raw["lantern"])
	if err != nil {
		t.Fatal(err)
	}
	var page lanternPage
	if err := json.Unmarshal(encoded, &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func TestGrade4Wall23Repair(t *testing.T) {
	for _, meaning := range []string{"columns", "per_row"} {
		t.Run(meaning, func(t *testing.T) {
			s, mux, token, id := productFixture(t, "1")
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "120")

			code, page, qCount := openLanternMode(t, mux, token, "wall")
			if code != 200 || qCount != 0 {
				t.Fatalf("open wall code=%d qCount=%d", code, qCount)
			}
			assertLanternPage(t, page, "wall23", "", false, false)

			before := captureGrade4Storage(t, s, id)
			post := func(step, answer string) map[string]any {
				return quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(step)+`,"answer":`+quoteJSON(answer)+`}`, token)
			}
			checkReload := func(step, first string, assisted, repaired bool) {
				t.Helper()
				for _, mode := range []string{"1", "wall"} {
					c, p, n := openLanternMode(t, mux, token, mode)
					if c != 200 || n != 0 {
						t.Fatalf("reload mode=%s code=%d qCount=%d", mode, c, n)
					}
					assertLanternPage(t, p, step, first, assisted, repaired)
				}
			}

			resp := post("wall23", "123")
			if resp["correct"] != false {
				t.Fatalf("expected 123 incorrect: %v", resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), "wall23-meaning", "123", true, true)
			checkReload("wall23-meaning", "123", true, true)

			resp = post("wall23-meaning", "whole_wall")
			if resp["correct"] != false {
				t.Fatalf("expected whole_wall incorrect: %v", resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), "wall23-meaning", "123", true, true)

			if status, body := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"wall23-meaning","answer":"18"}`, token); status != 400 {
				t.Fatalf("expected 400 for numeric answer on wall23-meaning, got %d (%s)", status, body)
			}

			resp = post("wall23-meaning", meaning)
			if resp["correct"] != true {
				t.Fatalf("expected %s accepted: %v", meaning, resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), "wall23-amber", "123", true, true)
			checkReload("wall23-amber", "123", true, true)

			for _, wrong := range []string{"3", "123", "138"} {
				resp = post("wall23-amber", wrong)
				if resp["correct"] != false {
					t.Fatalf("expected %s rejected on wall23-amber: %v", wrong, resp)
				}
				assertLanternPage(t, decodeLanternResp(t, resp), "wall23-amber", "123", true, true)
			}

			resp = post("wall23-amber", "18")
			if resp["correct"] != true {
				t.Fatalf("expected 18 accepted on wall23-amber: %v", resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), "wall23-total", "123", true, true)
			checkReload("wall23-total", "123", true, true)

			for _, wrong := range []string{"18", "123", "120"} {
				resp = post("wall23-total", wrong)
				if resp["correct"] != false {
					t.Fatalf("expected %s rejected on wall23-total: %v", wrong, resp)
				}
				assertLanternPage(t, decodeLanternResp(t, resp), "wall23-total", "123", true, true)
			}

			for _, stale := range []struct{ step, answer string }{
				{"wall23", "138"},
				{"wall23-amber", "18"},
			} {
				resp = post(stale.step, stale.answer)
				assertLanternPage(t, decodeLanternResp(t, resp), "wall23-total", "123", true, true)
			}

			resp = post("wall23-total", "138")
			if resp["correct"] != true {
				t.Fatalf("expected 138 accepted on wall23-total: %v", resp)
			}
			donePage := decodeLanternResp(t, resp)
			assertLanternPage(t, donePage, "wall23-done", "123", true, true)
			assertWall23Evidence(t, donePage, "wall23-done", "123", true, true, "123", true, true, true)

			// Reopening ?lantern=wall stays on wall23-done without starting a new attempt.
			code, wallReopen, qCount := openLanternMode(t, mux, token, "wall")
			if code != 200 || qCount != 0 {
				t.Fatalf("reopen wall code=%d qCount=%d", code, qCount)
			}
			assertLanternPage(t, wallReopen, "wall23-done", "123", true, true)
			assertWall23Evidence(t, wallReopen, "wall23-done", "123", true, true, "123", true, true, true)

			// Negative replay on wall23-done must not mutate state, and submitting on wall23-done returns 400.
			for _, stale := range []struct{ step, answer string }{
				{"wall23", "123"},
				{"wall23-total", "138"},
			} {
				replay := decodeLanternResp(t, post(stale.step, stale.answer))
				assertLanternPage(t, replay, "wall23-done", "123", true, true)
				assertWall23Evidence(t, replay, "wall23-done", "123", true, true, "123", true, true, true)
			}
			if status, body := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"wall23-done","answer":"138"}`, token); status != 400 {
				t.Fatalf("expected 400 posting on wall23-done, got %d (%s)", status, body)
			}

			// Normal Learn reentry (?lantern=1) transitions to amber with clean First/Assisted/Repaired while retaining wall23 evidence.
			code, amberPage, qCount := openLanternMode(t, mux, token, "1")
			if code != 200 || qCount != 0 {
				t.Fatalf("reentry learn code=%d qCount=%d", code, qCount)
			}
			assertWall23Evidence(t, amberPage, "amber", "", false, false, "123", true, true, true)

			for _, mode := range []string{"1", "wall"} {
				c, p, n := openLanternMode(t, mux, token, mode)
				if c != 200 || n != 0 {
					t.Fatalf("reopen amber mode=%s code=%d qCount=%d", mode, c, n)
				}
				assertWall23Evidence(t, p, "amber", "", false, false, "123", true, true, true)
			}

			resp = post("amber", "24")
			if resp["correct"] != true {
				t.Fatalf("expected 24 accepted on amber: %v", resp)
			}
			assertWall23Evidence(t, decodeLanternResp(t, resp), "total", "", false, false, "123", true, true, true)

			code, totalReload, qCount := openLanternMode(t, mux, token, "1")
			if code != 200 || qCount != 0 {
				t.Fatalf("reload total code=%d qCount=%d", code, qCount)
			}
			assertWall23Evidence(t, totalReload, "total", "", false, false, "123", true, true, true)

			// Negative replay on total keeps step and retained evidence unchanged.
			for _, stale := range []struct{ step, answer string }{
				{"amber", "24"},
				{"wall23", "123"},
			} {
				replay := decodeLanternResp(t, post(stale.step, stale.answer))
				assertWall23Evidence(t, replay, "total", "", false, false, "123", true, true, true)
			}

			assertGrade4StorageUnchanged(t, s, id, before)
		})
	}
}

func TestGrade4Wall23PathsAndIsolation(t *testing.T) {
	t.Run("correct_first_skips_repair", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		code, page, qCount := openLanternMode(t, mux, token, "wall")
		if code != 200 || qCount != 0 {
			t.Fatalf("code=%d qCount=%d", code, qCount)
		}
		assertLanternPage(t, page, "wall23", "", false, false)

		before := captureGrade4Storage(t, s, id)
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"138"}`, token)
		if resp["correct"] != true {
			t.Fatalf("expected 138 accepted: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23-done", "138", false, false)
		_, reloaded, _ := openLanternMode(t, mux, token, "wall")
		assertLanternPage(t, reloaded, "wall23-done", "138", false, false)
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("other_wrong_totals_skip_123_repair", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		code, page, _ := openLanternMode(t, mux, token, "wall")
		if code != 200 {
			t.Fatalf("code=%d", code)
		}
		assertLanternPage(t, page, "wall23", "", false, false)

		before := captureGrade4Storage(t, s, id)
		for _, wrong := range []string{"130", "120", "18"} {
			resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":`+quoteJSON(wrong)+`}`, token)
			if resp["correct"] != false {
				t.Fatalf("expected %s rejected: %v", wrong, resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), "wall23", "130", true, false)
		}
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"138"}`, token)
		if resp["correct"] != true {
			t.Fatalf("expected 138 accepted: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23-done", "130", true, false)
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("120_then_123_sets_repaired_and_preserves_first", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		code, page, _ := openLanternMode(t, mux, token, "wall")
		if code != 200 {
			t.Fatalf("code=%d", code)
		}
		assertLanternPage(t, page, "wall23", "", false, false)

		before := captureGrade4Storage(t, s, id)
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"120"}`, token)
		if resp["correct"] != false {
			t.Fatalf("expected 120 rejected: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23", "120", true, false)

		resp = quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, token)
		if resp["correct"] != false {
			t.Fatalf("expected 123 rejected: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23-meaning", "120", true, true)

		for _, tc := range []struct{ step, answer, next string }{
			{"wall23-meaning", "columns", "wall23-amber"},
			{"wall23-amber", "18", "wall23-total"},
			{"wall23-total", "138", "wall23-done"},
		} {
			resp = quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(tc.step)+`,"answer":`+quoteJSON(tc.answer)+`}`, token)
			if resp["correct"] != true {
				t.Fatalf("step=%s answer=%s expected correct: %v", tc.step, tc.answer, resp)
			}
			assertLanternPage(t, decodeLanternResp(t, resp), tc.next, "120", true, true)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("120_then_138_is_assisted_not_repaired", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		code, page, _ := openLanternMode(t, mux, token, "wall")
		if code != 200 {
			t.Fatalf("code=%d", code)
		}
		assertLanternPage(t, page, "wall23", "", false, false)

		before := captureGrade4Storage(t, s, id)
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"120"}`, token)
		if resp["correct"] != false {
			t.Fatalf("expected 120 rejected: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23", "120", true, false)

		resp = quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"138"}`, token)
		if resp["correct"] != true {
			t.Fatalf("expected 138 accepted: %v", resp)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), "wall23-done", "120", true, false)
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("prior_23x6_exposure_guard", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			a, b int
		}{
			{"23_by_6", 23, 6},
			{"6_by_23", 6, 23},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s, mux, token, id := productFixture(t, "1")
				seedLanternFacts(t, s, id)
				seedTens(t, s, id, "120")
				p := arithmetic.MultiplicationProblem(tc.a, tc.b)
				seedQuizResponse(t, s, id, productConcept, p.Question, p.Answer, p.Answer)

				code, page, qCount := openLanternMode(t, mux, token, "wall")
				if code != 200 || qCount != 0 || page.Step != "return" {
					t.Fatalf("prior %s got code=%d qCount=%d page=%+v want return", tc.name, code, qCount, page)
				}
				if _, _, found, err := s.repo.GetServerSession(lanternBookmark, id); err != nil || found {
					t.Fatalf("expected no study_lantern bookmark saved for prior %s: found=%v err=%v", tc.name, found, err)
				}
			})
		}
	})

	t.Run("learner_isolation", func(t *testing.T) {
		s, mux, tokenA, idA := productFixture(t, "1")
		seedLanternFacts(t, s, idA)
		seedTens(t, s, idA, "120")
		_, pageA, _ := openLanternMode(t, mux, tokenA, "wall")
		assertLanternPage(t, pageA, "wall23", "", false, false)
		respA := quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, tokenA)
		assertLanternPage(t, decodeLanternResp(t, respA), "wall23-meaning", "123", true, true)

		tokenB, idB := quizGuest(t, mux)
		seedLanternFacts(t, s, idB)
		seedTens(t, s, idB, "120")
		if gotB := openLantern(t, mux, tokenB); gotB != "amber" {
			t.Fatalf("learner B got %s want amber", gotB)
		}

		tokenC, idC := quizGuest(t, mux)
		seedLanternFacts(t, s, idC)
		seedTens(t, s, idC, "120")
		codeC, pageC, qCountC := openLanternMode(t, mux, tokenC, "wall")
		if codeC != 200 || qCountC != 0 {
			t.Fatalf("learner C code=%d qCount=%d", codeC, qCountC)
		}
		assertLanternPage(t, pageC, "wall23", "", false, false)

		_, stillA, _ := openLanternMode(t, mux, tokenA, "1")
		assertLanternPage(t, stillA, "wall23-meaning", "123", true, true)
	})

	t.Run("prerequisite_preservation", func(t *testing.T) {
		_, mux1, token1, _ := productFixture(t, "1")
		code1, page1, _ := openLanternMode(t, mux1, token1, "wall")
		if code1 != 200 || page1.Step != "groups" {
			t.Fatalf("missing facts got code=%d page=%+v want groups", code1, page1)
		}

		s2, mux2, token2, id2 := productFixture(t, "1")
		seedLanternFacts(t, s2, id2)
		seedTens(t, s2, id2, "12")
		code2, page2, _ := openLanternMode(t, mux2, token2, "wall")
		if code2 != 200 || page2.Step != "units" {
			t.Fatalf("tens miss got code=%d page=%+v want units", code2, page2)
		}
	})
}

func TestGrade4Wall23RealGraphAndRecommendation(t *testing.T) {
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
	if page, _, err := s.lanternPromptForMode(id, "wall"); err != nil || page.Step != "" {
		t.Fatalf("locked learner entered wall23: page=%+v err=%v", page, err)
	}
	if code, _, _ := openLanternMode(t, mux, token, "wall"); code != 403 {
		t.Fatalf("locked learner GET ?lantern=wall got %d want 403", code)
	}
	if code, _ := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, token); code != 409 {
		t.Fatalf("locked learner POST /api/study/lantern got %d want 409", code)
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
	seedLanternFacts(t, s, id)
	seedTens(t, s, id, "120")

	code, page, qCount := openLanternMode(t, mux, token, "wall")
	if code != 200 || qCount != 0 {
		t.Fatalf("open wall code=%d qCount=%d", code, qCount)
	}
	assertLanternPage(t, page, "wall23", "", false, false)

	before := captureGrade4Storage(t, s, id)
	for _, tc := range []struct {
		step, answer, wantStep string
		wantCorrect            bool
	}{
		{"wall23", "123", "wall23-meaning", false},
		{"wall23-meaning", "whole_wall", "wall23-meaning", false},
		{"wall23-meaning", "per_row", "wall23-amber", true},
		{"wall23-amber", "3", "wall23-amber", false},
		{"wall23-amber", "18", "wall23-total", true},
		{"wall23-total", "123", "wall23-total", false},
		{"wall23-total", "138", "wall23-done", true},
	} {
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(tc.step)+`,"answer":`+quoteJSON(tc.answer)+`}`, token)
		if resp["correct"] != tc.wantCorrect {
			t.Fatalf("step=%s answer=%s got correct=%v want %v", tc.step, tc.answer, resp["correct"], tc.wantCorrect)
		}
		assertLanternPage(t, decodeLanternResp(t, resp), tc.wantStep, "123", true, true)
	}

	assertGrade4StorageUnchanged(t, s, id, before)

	rec, err := s.eng.RecommendNext(id, nil)
	if err != nil || rec.Primary == nil {
		t.Fatalf("RecommendNext failed: rec=%+v err=%v", rec, err)
	}
	reentryCode, reentryPage, reentryCount := openLanternMode(t, mux, token, "1")
	if reentryCode != 200 || reentryCount != 0 {
		t.Fatalf("real-graph reentry code=%d qCount=%d", reentryCode, reentryCount)
	}
	assertWall23Evidence(t, reentryPage, "amber", "", false, false, "123", true, true, true)

	// Fresh unaided downstream Learn flow (amber 24 -> total 144 -> independent 156 -> done).
	for _, tc := range []struct{ step, answer, wantStep, wantFirst string }{
		{"amber", "24", "total", ""},
		{"total", "144", "independent", ""},
		{"independent", "156", "done", "156"},
	} {
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(tc.step)+`,"answer":`+quoteJSON(tc.answer)+`}`, token)
		if resp["correct"] != true {
			t.Fatalf("real-graph %s %s rejected: %v", tc.step, tc.answer, resp)
		}
		assertWall23Evidence(t, decodeLanternResp(t, resp), tc.wantStep, tc.wantFirst, false, false, "123", true, true, true)
	}
	savedDone, found := readLanternBookmark(t, s, id)
	if !found {
		t.Fatal("study_lantern bookmark missing after unaided 156")
	}
	assertWall23Evidence(t, savedDone, "done", "156", false, false, "123", true, true, true)
	for _, mode := range []string{"1", "wall"} {
		c, p, n := openLanternMode(t, mux, token, mode)
		if c != 200 || n != 0 {
			t.Fatalf("real-graph reopen done mode=%s code=%d qCount=%d", mode, c, n)
		}
		assertWall23Evidence(t, p, "done", "156", false, false, "123", true, true, true)
	}
	assertGrade4StorageUnchanged(t, s, id, before)
	t.Logf("real-graph recommendation after wall23-done: kind=%s concept=%s reason=%q reentry=%s", rec.Primary.Kind, rec.Primary.ConceptID, rec.Primary.Reason, reentryPage.Step)

	// Separate disposable learner on the same real graph: independent miss (146) then retry (156) across reopen.
	missToken, missID := quizGuest(t, mux)
	seenMiss := map[string]bool{}
	var seedMissPrereqs func(string)
	seedMissPrereqs = func(cid string) {
		for _, c := range dag.PrereqsOf(cid) {
			if seenMiss[c.ID] {
				continue
			}
			seenMiss[c.ID] = true
			seedMissPrereqs(c.ID)
			seedQuizLearned(t, db, missID, c.ID, string(mastery.StatusMastered), 0)
		}
	}
	seedMissPrereqs(productID)
	seedLanternFacts(t, s, missID)
	seedTens(t, s, missID, "120")
	missBefore := captureGrade4Storage(t, s, missID)
	completeWall23Repair(t, mux, missToken)

	cMiss, pMiss, nMiss := openLanternMode(t, mux, missToken, "1")
	if cMiss != 200 || nMiss != 0 {
		t.Fatalf("miss learner reentry code=%d qCount=%d", cMiss, nMiss)
	}
	assertWall23Evidence(t, pMiss, "amber", "", false, false, "123", true, true, true)
	quizPost(t, mux, "/api/study/lantern", `{"step":"amber","answer":"24"}`, missToken)
	quizPost(t, mux, "/api/study/lantern", `{"step":"total","answer":"144"}`, missToken)

	missResp := quizPost(t, mux, "/api/study/lantern", `{"step":"independent","answer":"146"}`, missToken)
	if missResp["correct"] != false {
		t.Fatalf("expected independent 146 incorrect: %v", missResp)
	}
	assertWall23Evidence(t, decodeLanternResp(t, missResp), "independent", "146", true, false, "123", true, true, true)

	cBeforeRetry, pBeforeRetry, nBeforeRetry := openLanternMode(t, mux, missToken, "1")
	if cBeforeRetry != 200 || nBeforeRetry != 0 {
		t.Fatalf("reopen before retry code=%d qCount=%d", cBeforeRetry, nBeforeRetry)
	}
	assertWall23Evidence(t, pBeforeRetry, "independent", "146", true, false, "123", true, true, true)

	retryResp := quizPost(t, mux, "/api/study/lantern", `{"step":"independent","answer":"156"}`, missToken)
	if retryResp["correct"] != true {
		t.Fatalf("expected independent retry 156 correct: %v", retryResp)
	}
	assertWall23Evidence(t, decodeLanternResp(t, retryResp), "done", "146", true, false, "123", true, true, true)

	cAfterRetry, pAfterRetry, nAfterRetry := openLanternMode(t, mux, missToken, "1")
	if cAfterRetry != 200 || nAfterRetry != 0 {
		t.Fatalf("reopen after retry code=%d qCount=%d", cAfterRetry, nAfterRetry)
	}
	assertWall23Evidence(t, pAfterRetry, "done", "146", true, false, "123", true, true, true)
	savedMiss, foundMiss := readLanternBookmark(t, s, missID)
	if !foundMiss {
		t.Fatal("study_lantern bookmark missing after independent retry")
	}
	assertWall23Evidence(t, savedMiss, "done", "146", true, false, "123", true, true, true)
	assertGrade4StorageUnchanged(t, s, missID, missBefore)
}

func completeWall23Repair(t *testing.T, mux *http.ServeMux, token string) {
	t.Helper()
	code, page, qCount := openLanternMode(t, mux, token, "wall")
	if code != 200 || qCount != 0 {
		t.Fatalf("open wall code=%d qCount=%d", code, qCount)
	}
	assertLanternPage(t, page, "wall23", "", false, false)
	for _, tc := range []struct{ step, answer, next string }{
		{"wall23", "123", "wall23-meaning"},
		{"wall23-meaning", "columns", "wall23-amber"},
		{"wall23-amber", "18", "wall23-total"},
		{"wall23-total", "138", "wall23-done"},
	} {
		resp := quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(tc.step)+`,"answer":`+quoteJSON(tc.answer)+`}`, token)
		assertLanternPage(t, decodeLanternResp(t, resp), tc.next, "123", true, true)
	}
}

func TestGrade4Wall23ReentryGuards(t *testing.T) {
	t.Run("active_quiz_guard", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		completeWall23Repair(t, mux, token)

		quizPost(t, mux, "/api/quiz/session", "{}", token)
		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "quiz" {
			t.Fatalf("active quiz reentry got code=%d qCount=%d page=%+v want quiz", code, qCount, page)
		}
		saved, found := readLanternBookmark(t, s, id)
		if !found {
			t.Fatal("study_lantern bookmark missing")
		}
		assertWall23Evidence(t, saved, "wall23-done", "123", true, true, "123", true, true, true)
	})

	t.Run("newly_missed_tens_guard", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		completeWall23Repair(t, mux, token)

		prior, err := s.repo.CreateSession(id)
		if err != nil {
			t.Fatal(err)
		}
		p := arithmetic.MultiplicationProblem(20, 6)
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: prior.ID,
			StudentID: id,
			ConceptID: productConcept,
			Source:    "quiz",
			Question:  p.Question,
			Answer:    "12",
			Expected:  p.Answer,
			Correct:   false,
			Timestamp: time.Now().Add(time.Second),
		}); err != nil {
			t.Fatal(err)
		}
		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 {
			t.Fatalf("newly missed tens reentry code=%d qCount=%d", code, qCount)
		}
		assertWall23Evidence(t, page, "units", "", false, false, "123", true, true, true)
	})

	t.Run("due_review_guard", func(t *testing.T) {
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
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		completeWall23Repair(t, mux, token)

		past := time.Now().UTC().Add(-48 * time.Hour)
		dueConcept := ""
		for cid := range seen {
			if cid != "arith.mult.tables" && cid != "arith.mult.concept" {
				dueConcept = cid
				break
			}
		}
		if dueConcept == "" {
			t.Fatal("expected a prerequisite concept other than tables/concept")
		}
		if err := db.UpsertProgress(&storage.ConceptProgress{
			StudentID:      id,
			ConceptID:      dueConcept,
			Status:         string(mastery.StatusMastered),
			Attempts:       3,
			LastAttempted:  &past,
			LastReviewed:   &past,
			NextReviewDue:  &past,
			SM2Repetitions: 1,
			SM2Interval:    1,
		}); err != nil {
			t.Fatal(err)
		}
		rec, err := s.eng.RecommendNext(id, nil)
		if err != nil || rec.Primary == nil || rec.Primary.Kind != "review" {
			t.Fatalf("expected review recommendation, got rec=%+v err=%v", rec, err)
		}
		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "return" {
			t.Fatalf("due review reentry got code=%d qCount=%d page=%+v want return", code, qCount, page)
		}
		saved, found := readLanternBookmark(t, s, id)
		if !found {
			t.Fatal("study_lantern bookmark missing")
		}
		assertWall23Evidence(t, saved, "wall23-done", "123", true, true, "123", true, true, true)
	})

	t.Run("new_learner_control", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "1")
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "amber" || page.Wall23Done || page.Wall23First != "" || page.Wall23Assisted || page.Wall23Repaired {
			t.Fatalf("new learner control got code=%d qCount=%d page=%+v want amber wall23_done=false", code, qCount, page)
		}
	})
}

func TestGrade4Wall23DisabledFlag(t *testing.T) {
	_, mux, token, _ := productFixture(t, "")
	code, page, qCount := openLanternMode(t, mux, token, "wall")
	if code != 200 || page.Step != "" || qCount == 0 {
		t.Fatalf("flag off got code=%d page=%+v qCount=%d", code, page, qCount)
	}
	if code, _ := postJSONRaw(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, token); code != 404 {
		t.Fatalf("flag off POST got %d want 404", code)
	}
}

func fullGraphEligibleFixture(t *testing.T) (*Server, *http.ServeMux, string, string) {
	t.Helper()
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
	if xp, _, err := s.repo.GetXP(id); err != nil || xp != 0 {
		t.Fatalf("expected zero XP on fresh full-graph learner: xp=%d err=%v", xp, err)
	}
	return s, mux, token, id
}

func TestGrade4Wall23AlreadyShownExample(t *testing.T) {
	t.Run("normal_learn_then_wall_blocks_unseen_wall23", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "amber" || !page.ExampleShown {
			t.Fatalf("open normal Learn got code=%d qCount=%d page=%+v want amber with example_shown=true", code, qCount, page)
		}
		saved, found := readLanternBookmark(t, s, id)
		if !found {
			t.Fatal("expected study_lantern bookmark saved after opening normal Learn")
		}
		if !saved.ExampleShown || saved.Step != "" {
			t.Fatalf("saved bookmark got %+v want step=\"\" example_shown=true", saved)
		}
		assertGrade4StorageUnchanged(t, s, id, before)

		// Leave without submitting, then open the explicit wall URL.
		wallCode, wallPage, wallCount := openLanternMode(t, mux, token, "wall")
		if wallCode != 200 || wallCount != 0 || wallPage.Step == "wall23" || wallPage.Step != "amber" || !wallPage.ExampleShown {
			t.Fatalf("open wall after normal Learn got code=%d qCount=%d page=%+v want amber with example_shown=true", wallCode, wallCount, wallPage)
		}
		assertGrade4StorageUnchanged(t, s, id, before)

		forged := decodeLanternResp(t, quizPost(t, mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, token))
		if forged.Step != "amber" || !forged.ExampleShown {
			t.Fatalf("stale wall23 POST got %+v want step=amber example_shown=true", forged)
		}
		assertGrade4StorageUnchanged(t, s, id, before)

		resp := quizPost(t, mux, "/api/study/lantern", `{"step":"amber","answer":"24"}`, token)
		if resp["correct"] != true {
			t.Fatalf("expected guided amber 24 accepted: %v", resp)
		}
		if next := decodeLanternResp(t, resp); next.Step != "total" || !next.ExampleShown {
			t.Fatalf("after amber 24 got %+v want step=total example_shown=true", next)
		}
		afterPost, found := readLanternBookmark(t, s, id)
		if !found || afterPost.Step != "total" || !afterPost.ExampleShown {
			t.Fatalf("persisted bookmark after amber 24 got found=%v page=%+v want step=total example_shown=true", found, afterPost)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("read_only_probe_does_not_mark_example_shown", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")

		page, _, err := s.lanternPrompt(id)
		if err != nil || page.Step != "amber" {
			t.Fatalf("lanternPrompt got page=%+v err=%v want amber", page, err)
		}

		req := httptest.NewRequest("GET", "/api/lessons/arith.mult.double/practice?count=1", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("ordinary practice GET got code=%d body=%s", rec.Code, rec.Body.String())
		}

		if saved, found := readLanternBookmark(t, s, id); found {
			t.Fatalf("expected no study_lantern bookmark after read-only probes, got %+v", saved)
		}

		code, wallPage, qCount := openLanternMode(t, mux, token, "wall")
		if code != 200 || qCount != 0 {
			t.Fatalf("open wall after probes got code=%d qCount=%d", code, qCount)
		}
		assertLanternPage(t, wallPage, "wall23", "", false, false)
	})

	t.Run("missing_prereqs_and_stale_post_do_not_mark_example_shown", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)

		checkNoBookmark := func(label string) {
			t.Helper()
			if saved, found := readLanternBookmark(t, s, id); found {
				t.Fatalf("%s unexpectedly saved study_lantern bookmark: %+v", label, saved)
			}
		}

		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "groups" {
			t.Fatalf("before facts got code=%d qCount=%d page=%+v want groups", code, qCount, page)
		}
		checkNoBookmark("missing facts GET")

		seedLanternFacts(t, s, id)
		code, page, qCount = openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "tens" {
			t.Fatalf("before tens got code=%d qCount=%d page=%+v want tens", code, qCount, page)
		}
		checkNoBookmark("missing tens GET")

		seedTens(t, s, id, "12")
		code, page, qCount = openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "units" {
			t.Fatalf("after tens=12 got code=%d qCount=%d page=%+v want units", code, qCount, page)
		}
		checkNoBookmark("missed tens GET")

		seedTens(t, s, id, "120")
		for _, tc := range []struct{ step, answer string }{
			{"tens", "120"},
			{"wall23", "123"},
		} {
			stale := decodeLanternResp(t, quizPost(t, mux, "/api/study/lantern", `{"step":`+quoteJSON(tc.step)+`,"answer":`+quoteJSON(tc.answer)+`}`, token))
			if stale.Step != "amber" {
				t.Fatalf("stale POST %s=%s got %+v want amber", tc.step, tc.answer, stale)
			}
		}
		checkNoBookmark("stale POSTs")

		code, wallPage, qCount := openLanternMode(t, mux, token, "wall")
		if code != 200 || qCount != 0 {
			t.Fatalf("open wall after prereqs and stale POST got code=%d qCount=%d", code, qCount)
		}
		assertLanternPage(t, wallPage, "wall23", "", false, false)
	})

	t.Run("fresh_wall_first_still_unseen", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternMode(t, mux, token, "wall")
		if code != 200 || qCount != 0 {
			t.Fatalf("fresh wall open got code=%d qCount=%d", code, qCount)
		}
		assertLanternPage(t, page, "wall23", "", false, false)
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("flag_off_control_no_bookmark", func(t *testing.T) {
		s, mux, token, id := productFixture(t, "")
		for _, mode := range []string{"1", "wall"} {
			code, page, qCount := openLanternMode(t, mux, token, mode)
			if code != 200 || page.Step != "" || qCount == 0 {
				t.Fatalf("flag off mode=%s got code=%d page=%+v qCount=%d", mode, code, page, qCount)
			}
			if saved, found := readLanternBookmark(t, s, id); found {
				t.Fatalf("flag off mode=%s saved study_lantern bookmark: %+v", mode, saved)
			}
		}
	})

	t.Run("newly_missed_tens_after_example_shown_still_blocks_wall23", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		beforeFirst := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "amber" || !page.ExampleShown {
			t.Fatalf("initial Learn open got code=%d qCount=%d page=%+v want amber example_shown=true", code, qCount, page)
		}
		saved, found := readLanternBookmark(t, s, id)
		if !found || saved.Step != "" || !saved.ExampleShown {
			t.Fatalf("initial bookmark got found=%v page=%+v want step=\"\" example_shown=true", found, saved)
		}
		assertGrade4StorageUnchanged(t, s, id, beforeFirst)

		p := arithmetic.MultiplicationProblem(20, 6)
		failSess, err := s.repo.CreateSession(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: failSess.ID,
			StudentID: id,
			ConceptID: productConcept,
			Source:    "quiz",
			Question:  p.Question,
			Answer:    "12",
			Expected:  p.Answer,
			Correct:   false,
			Timestamp: time.Now().Add(time.Second),
		}); err != nil {
			t.Fatal(err)
		}

		beforeUnits := captureGrade4Storage(t, s, id)
		code, page, qCount = openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "units" || !page.ExampleShown {
			t.Fatalf("after failed tens got code=%d qCount=%d page=%+v want units example_shown=true", code, qCount, page)
		}
		assertGrade4StorageUnchanged(t, s, id, beforeUnits)

		passSess, err := s.repo.CreateSession(id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: passSess.ID,
			StudentID: id,
			ConceptID: productConcept,
			Source:    "quiz",
			Question:  p.Question,
			Answer:    "120",
			Expected:  p.Answer,
			Correct:   true,
			Timestamp: time.Now().Add(2 * time.Second),
		}); err != nil {
			t.Fatal(err)
		}

		beforeWall := captureGrade4Storage(t, s, id)
		code, wallPage, qCount := openLanternMode(t, mux, token, "wall")
		if code != 200 || qCount != 0 || wallPage.Step == "wall23" || wallPage.Step != "amber" || !wallPage.ExampleShown {
			t.Fatalf("wall open after recovered tens got code=%d qCount=%d page=%+v want amber example_shown=true", code, qCount, wallPage)
		}
		assertGrade4StorageUnchanged(t, s, id, beforeWall)
	})
}
