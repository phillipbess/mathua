package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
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
			var body strings.Builder
			body.WriteString(`{"concept_id":"arith.mult.double","answer":"150","elapsed":8` + extra)
			if path == "quiz" {
				session := quizPost(t, mux, "/api/quiz/session", "{}", token)
				body.WriteString(`,"session_id":"` + session["session_id"].(string) + `"}`)
			} else {
				s.eng.SetStudyAnchorBatch(id, productID, map[string]engine.Anchor{"6 x 25 = ?": {Answer: "150"}})
				body.WriteString(`,"question":"6 x 25 = ?","submission_id":"first"}`)
			}
			result := quizPost(t, mux, "/api/"+path+"/answer", body.String(), token)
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
	// The routine quiz needs a deterministic one-concept generator. Use an
	// independent, placed zero-XP profile on the real graph for Transfer.
	full, fullMux, transferToken, transferID := fullGraphEligibleFixture(t)
	if err := full.repo.SetDiagnosticCompleted(transferID); err != nil {
		t.Fatal(err)
	}
	seedLanternFacts(t, full, transferID)
	seedTens(t, full, transferID, "120")
	seedTableProduct(t, full, transferID, 7, 4)
	seedProductFact(t, full, transferID, 20, 7, "140")
	seedCombineSum(t, full, transferID, 130, 124)
	transferBefore := captureGrade4Storage(t, full, transferID)
	checkToken, checkID := addFullGraphZeroXPGuest(t, full, fullMux)
	helpToken, helpID := addFullGraphZeroXPGuest(t, full, fullMux)
	for _, learner := range []string{checkID, helpID} {
		if err := full.repo.SetDiagnosticCompleted(learner); err != nil {
			t.Fatal(err)
		}
	}
	desktopToken, desktopID := quizGuest(t, mux)
	seedGroupsFact(t, s, desktopID)
	seedTableProduct(t, s, desktopID, 7, 4)
	seedProductFact(t, s, desktopID, 20, 7, "140")
	seedCombineSum(t, s, desktopID, 140, 28)
	desktopBefore := captureGrade4Storage(t, s, desktopID)
	peerToken, peerID := addFullGraphZeroXPGuest(t, full, fullMux)
	stretchToken, stretchID := addFullGraphZeroXPGuest(t, full, fullMux)
	for _, learner := range []string{peerID, stretchID} {
		if err := full.repo.SetDiagnosticCompleted(learner); err != nil {
			t.Fatal(err)
		}
		seedReadyProducts(t, full, learner, 6, 25, 27, 42)
	}
	// The parent can only see the disposable review cohort. Keep the
	// ordinary login and grading rate limits on for every test server.
	reviews, _ := durableFixture(t, true)
	reviewUsers, reviewEnv, verifyReviews := reviewBrowserUsers(t, reviews.app, reviews.mux)
	serveExperience, experienceEnv := experienceBrowserUsers(t)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if serveExperience(w, r) {
			return
		}
		if reviewUsers[r.Header.Get("Authorization")] {
			reviews.mux.ServeHTTP(w, r)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer " + transferToken, "Bearer " + checkToken, "Bearer " + helpToken, "Bearer " + peerToken, "Bearer " + stretchToken:
			fullMux.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	defer api.Close()
	cmd := exec.Command("node", "node_modules/@playwright/test/cli.js", "test", "--config=playwright.grade4.config.ts")
	verifyRestart := setupRestartBrowser(t)
	cmd.Dir = "../../web/next-app"
	cmd.Env = append(os.Environ(), "NEXT_PUBLIC_API_URL="+api.URL, "GRADE4_TEMP_ID="+id, "GRADE4_TEMP_TOKEN="+token, "GRADE4_INDEPENDENT_ID="+independent, "GRADE4_INDEPENDENT_TOKEN="+independentToken, "GRADE4_LEARN_ID="+learnID, "GRADE4_LEARN_TOKEN="+learnToken,
		"GRADE4_REPAIR_ID="+repairID, "GRADE4_REPAIR_TOKEN="+repairToken,
		"GRADE4_UNKNOWN_ID="+unknownID, "GRADE4_UNKNOWN_TOKEN="+unknownToken,
		"GRADE4_WALL23_ID="+wall23ID, "GRADE4_WALL23_TOKEN="+wall23Token,
		"GRADE4_TRANSFER_ID="+transferID, "GRADE4_TRANSFER_TOKEN="+transferToken,
		"GRADE4_CHECK_ID="+checkID, "GRADE4_CHECK_TOKEN="+checkToken,
		"GRADE4_HELP_ID="+helpID, "GRADE4_HELP_TOKEN="+helpToken,
		"GRADE4_PEER_ID="+peerID, "GRADE4_PEER_TOKEN="+peerToken,
		"GRADE4_STRETCH_ID="+stretchID, "GRADE4_STRETCH_TOKEN="+stretchToken,
		"GRADE4_DESKTOP_ID="+desktopID, "GRADE4_DESKTOP_TOKEN="+desktopToken)
	cmd.Env = append(cmd.Env, reviewEnv...)
	cmd.Env = append(cmd.Env, experienceEnv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	verifyRestart()
	verifyReviews()
	for learner, want := range map[string]string{peerID: "162", stretchID: "150"} {
		notes, err := full.lanternEvidenceNotes(learner)
		if err != nil || notes[0].Attempts != 1 || notes[0].First != want || notes[0].Status != "demonstrated" ||
			(notes[0].Helped == 1) != (learner == peerID) || notes[1].Attempts != 1 || notes[2].Attempts != 1 {
			t.Fatal("calculation and clue must stay separate", notes, err)
		}
		if earned, err := storage.XPSinceLastQuiz(full.repo, learner); err != nil || earned != 0 {
			t.Fatal("practice changed XP", earned, err)
		}
	}
	stretched, foundStretch := readLanternBookmark(t, full, stretchID)
	if !foundStretch || stretched.Step != "stretch-done" || stretched.Width != 42 || stretched.First != "252" || stretched.Assisted {
		t.Fatal("missing unscored practice", stretched)
	}
	assertLessonBrowserRecords(t, full, checkID, helpID)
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
	assertGrade4StorageUnchanged(t, full, transferID, transferBefore)
	transferBookmark, found := readLanternBookmark(t, full, transferID)
	if !found || transferBookmark.Step != "context-done" {
		t.Fatalf("transfer study_lantern bookmark mismatch: found=%v page=%+v", found, transferBookmark)
	}
	indItem := transferBookmark.Items["independent26"]
	if indItem.First != "156" || !indItem.Assisted || !indItem.Hint || strings.TrimSpace(indItem.Method) == "" || !indItem.Done {
		t.Fatalf("transfer independent26 item mismatch: %+v", indItem)
	}
	trItem := transferBookmark.Items["transfer24"]
	if trItem.First != "168" || trItem.Assisted || !trItem.Done {
		t.Fatalf("transfer transfer24 item mismatch: %+v", trItem)
	}
	ctxItem := transferBookmark.Items["context22"]
	if ctxItem.First != "122" || !ctxItem.Assisted || !ctxItem.Done {
		t.Fatalf("transfer context22 item mismatch: %+v", ctxItem)
	}
	assertGrade4StorageUnchanged(t, s, desktopID, desktopBefore)
	desktopBookmark, found := readLanternBookmark(t, s, desktopID)
	if !found || desktopBookmark.Step != "transfer-done" || desktopBookmark.First != "168" || desktopBookmark.Assisted || strings.TrimSpace(desktopBookmark.Method) == "" || !desktopBookmark.Items["transfer24"].Done {
		t.Fatalf("desktop study_lantern bookmark mismatch: found=%v page=%+v", found, desktopBookmark)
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
	return fullGraphWithFamilyFlag(t, "1")
}

func fullGraphWithFamilyFlag(t *testing.T, flag string) (*Server, *http.ServeMux, string, string) {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", flag)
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
	var library *lessons.Loader
	if os.Getenv("MATHUA_GRADE4_BROWSER") == "1" {
		library, err = lessons.Load("../../data/lessons")
		if err != nil {
			t.Fatal(err)
		}
	}
	s := New(engine.New(db, dag, reg, library, nil), db, auth.New(db))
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

func openLanternRaw(t *testing.T, mux *http.ServeMux, token, mode string) (int, map[string]any, int) {
	t.Helper()
	req := httptest.NewRequest("GET", "/api/lessons/arith.mult.double/practice?lantern="+mode+"&count=1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		return rec.Code, nil, 0
	}
	var data struct {
		Lantern   map[string]any `json:"lantern"`
		Questions []any          `json:"questions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(rec.Code, rec.Body.String(), err)
	}
	return rec.Code, data.Lantern, len(data.Questions)
}

func postLanternRaw(t *testing.T, mux *http.ServeMux, token string, payload map[string]any) (int, map[string]any) {
	t.Helper()
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	code, body := postJSONRaw(t, mux, "/api/study/lantern", string(encoded), token)
	var out map[string]any
	if strings.TrimSpace(body) != "" {
		if err := json.Unmarshal([]byte(body), &out); err != nil {
			t.Fatalf("invalid JSON response (code=%d): %q (%v)", code, body, err)
		}
	}
	return code, out
}

func readLanternBookmarkRaw(t *testing.T, s *Server, id string) (map[string]any, bool) {
	t.Helper()
	data, _, found, err := s.repo.GetServerSession(lanternBookmark, id)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		return nil, false
	}
	var page map[string]any
	if err := json.Unmarshal([]byte(data), &page); err != nil {
		t.Fatal(err)
	}
	return page, true
}

func lanternString(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func lanternBool(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

func lanternInt(m map[string]any, key string) int {
	v, ok := m[key].(float64)
	if !ok {
		return 0
	}
	return int(v)
}

func lanternMapField(m map[string]any, key string) map[string]any {
	v, _ := m[key].(map[string]any)
	return v
}

func lanternHasEvidence(m map[string]any) bool {
	v, ok := m["evidence"]
	if !ok || v == nil {
		return false
	}
	switch ev := v.(type) {
	case []any:
		return len(ev) > 0
	case map[string]any:
		return len(ev) > 0
	case string:
		return strings.TrimSpace(ev) != ""
	default:
		return false
	}
}

func seedGroupsFact(t *testing.T, s *Server, id string) {
	t.Helper()
	seedQuizResponse(t, s, id, "arith.mult.concept", "3 groups of 4 = ?", "12", "12")
}

func seedTableProduct(t *testing.T, s *Server, id string, a, b int) {
	t.Helper()
	p := arithmetic.MultiplicationProblem(a, b)
	seedQuizResponse(t, s, id, "arith.mult.tables", p.Question, p.Answer, p.Answer)
}

func seedProductFact(t *testing.T, s *Server, id string, a, b int, answer string) {
	t.Helper()
	p := arithmetic.MultiplicationProblem(a, b)
	seedQuizResponse(t, s, id, productConcept, p.Question, p.Answer, answer)
}

func seedCombineSum(t *testing.T, s *Server, id string, a, b int) {
	t.Helper()
	sum := strconv.Itoa(a + b)
	seedQuizResponse(t, s, id, "arith.add.triple", fmt.Sprintf(`\(%d + %d = ?\)`, a, b), sum, sum)
}

func assertNotHeldOutWall(t *testing.T, rows, width int) {
	t.Helper()
	for _, pair := range [][2]int{{4, 23}, {5, 26}, {7, 22}, {6, 25}, {6, 27}, {6, 42}} {
		if (rows == pair[0] && width == pair[1]) || (rows == pair[1] && width == pair[0]) {
			t.Fatalf("served held-out assessment pair %dx%d", rows, width)
		}
	}
}

func addFullGraphZeroXPGuest(t *testing.T, s *Server, mux *http.ServeMux) (string, string) {
	t.Helper()
	dag, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatal(err)
	}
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
			seedQuizLearned(t, s.repo, id, c.ID, string(mastery.StatusMastered), 0)
		}
	}
	seedPrereqs(productID)
	if xp, _, err := s.repo.GetXP(id); err != nil || xp != 0 {
		t.Fatalf("expected zero XP on added full-graph guest: xp=%d err=%v", xp, err)
	}
	return token, id
}

func markPrereqDueForReview(t *testing.T, s *Server, id string) {
	t.Helper()
	past := time.Now().UTC().Add(-48 * time.Hour)
	if err := s.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID:      id,
		ConceptID:      "arith.add.single",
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
}

func TestGrade4TransferCountValidation(t *testing.T) {
	t.Run("malformed_counts_rejected_without_mutating_state", func(t *testing.T) {
		malformed := []string{
			"6*23",
			"6×23",
			"120+18",
			"138/1",
			"138 lights",
			"1,38",
			"-138",
			"137.99999999999",
			"138.01",
			"138abc",
			"Six rows of lights. Each row has 20 blue circles and 3 amber diamonds. How many lights are on the whole wall?",
			strings.Repeat("3", 65),
		}
		for _, raw := range malformed {
			t.Run(raw, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				seedLanternFacts(t, s, id)
				seedTens(t, s, id, "120")
				code, page, qCount := openLanternMode(t, mux, token, "wall")
				if code != 200 || qCount != 0 || page.Step != "wall23" {
					t.Fatalf("open wall got code=%d qCount=%d page=%+v", code, qCount, page)
				}
				before := captureGrade4Storage(t, s, id)

				status, body := postLanternRaw(t, mux, token, map[string]any{"step": "wall23", "answer": raw})
				if status != http.StatusBadRequest {
					t.Fatalf("malformed %q got HTTP %d body=%v want 400", raw, status, body)
				}
				if !lanternBool(body, "invalid_count") {
					t.Fatalf("malformed %q missing invalid_count=true: %v", raw, body)
				}
				errMsg := strings.ToLower(lanternString(body, "error"))
				if !strings.Contains(errMsg, "whole number") {
					t.Fatalf("malformed %q error=%q want guidance asking for one whole number", raw, errMsg)
				}
				lantern := lanternMapField(body, "lantern")
				if lanternString(lantern, "step") != "wall23" || lanternString(lantern, "first") != "" || lanternBool(lantern, "assisted") {
					t.Fatalf("malformed %q mutated lantern: %v", raw, lantern)
				}
				saved, found := readLanternBookmark(t, s, id)
				if !found || saved.Step != "wall23" || saved.First != "" || saved.Assisted || saved.Repaired {
					t.Fatalf("malformed %q mutated bookmark: found=%v page=%+v", raw, found, saved)
				}
				assertGrade4StorageUnchanged(t, s, id, before)
			})
		}
	})

	t.Run("malformed_before_bookmark_does_not_save_study_lantern", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		code, page, qCount := openLanternMode(t, mux, token, "1")
		if code != 200 || qCount != 0 || page.Step != "tens" {
			t.Fatalf("open tens got code=%d qCount=%d page=%+v", code, qCount, page)
		}
		if _, found := readLanternBookmark(t, s, id); found {
			t.Fatal("expected no bookmark before submission on tens")
		}
		before := captureGrade4Storage(t, s, id)

		status, body := postLanternRaw(t, mux, token, map[string]any{"step": "tens", "answer": "6*20"})
		if status != http.StatusBadRequest || !lanternBool(body, "invalid_count") {
			t.Fatalf("malformed tens got status=%d body=%v want 400 invalid_count=true", status, body)
		}
		if saved, found := readLanternBookmark(t, s, id); found {
			t.Fatalf("malformed tens saved study_lantern bookmark: %+v", saved)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("valid_whole_counts_graded_normally", func(t *testing.T) {
		for _, raw := range []string{"0138", "+138", " 138 ", "138.0", "138"} {
			t.Run(raw, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				seedLanternFacts(t, s, id)
				seedTens(t, s, id, "120")
				code, page, _ := openLanternMode(t, mux, token, "wall")
				if code != 200 || page.Step != "wall23" {
					t.Fatalf("open wall got code=%d page=%+v", code, page)
				}
				before := captureGrade4Storage(t, s, id)

				status, body := postLanternRaw(t, mux, token, map[string]any{"step": "wall23", "answer": raw})
				if status != http.StatusOK || !lanternBool(body, "correct") {
					t.Fatalf("valid count %q got status=%d body=%v want 200 correct=true", raw, status, body)
				}
				lantern := lanternMapField(body, "lantern")
				if lanternString(lantern, "step") != "wall23-done" || lanternBool(lantern, "assisted") {
					t.Fatalf("valid count %q got lantern=%v want wall23-done unaided", raw, lantern)
				}
				assertGrade4StorageUnchanged(t, s, id, before)
			})
		}
	})

	t.Run("valid_wrong_numbers_count_as_responses", func(t *testing.T) {
		cases := []struct {
			answer   string
			wantStep string
			repaired bool
		}{
			{answer: "0", wantStep: "wall23", repaired: false},
			{answer: "130", wantStep: "wall23", repaired: false},
			{answer: "123", wantStep: "wall23-meaning", repaired: true},
		}
		for _, tc := range cases {
			t.Run(tc.answer, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				seedLanternFacts(t, s, id)
				seedTens(t, s, id, "120")
				openLanternMode(t, mux, token, "wall")
				before := captureGrade4Storage(t, s, id)

				status, body := postLanternRaw(t, mux, token, map[string]any{"step": "wall23", "answer": tc.answer})
				if status != http.StatusOK || lanternBool(body, "correct") {
					t.Fatalf("wrong count %q got status=%d body=%v want 200 correct=false", tc.answer, status, body)
				}
				lantern := lanternMapField(body, "lantern")
				if lanternString(lantern, "step") != tc.wantStep || lanternString(lantern, "first") != tc.answer || !lanternBool(lantern, "assisted") || lanternBool(lantern, "repaired") != tc.repaired {
					t.Fatalf("wrong count %q got lantern=%v want step=%s first=%s assisted=true repaired=%v", tc.answer, lantern, tc.wantStep, tc.answer, tc.repaired)
				}
				assertGrade4StorageUnchanged(t, s, id, before)
			})
		}
	})

	t.Run("named_choices_preserved", func(t *testing.T) {
		for _, choice := range []string{"columns", "per_row"} {
			t.Run("wall23_meaning_"+choice, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				seedLanternFacts(t, s, id)
				seedTens(t, s, id, "120")
				openLanternMode(t, mux, token, "wall")
				postLanternRaw(t, mux, token, map[string]any{"step": "wall23", "answer": "123"})

				status, body := postLanternRaw(t, mux, token, map[string]any{"step": "wall23-meaning", "answer": choice})
				if status != http.StatusOK || !lanternBool(body, "correct") || lanternString(lanternMapField(body, "lantern"), "step") != "wall23-amber" {
					t.Fatalf("named choice %q got status=%d body=%v want 200 correct=true wall23-amber", choice, status, body)
				}
			})
		}

		t.Run("units_tens", func(t *testing.T) {
			s, mux, token, id := fullGraphEligibleFixture(t)
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "12")
			code, page, _ := openLanternMode(t, mux, token, "1")
			if code != 200 || page.Step != "units" {
				t.Fatalf("open units got code=%d page=%+v", code, page)
			}
			status, body := postLanternRaw(t, mux, token, map[string]any{"step": "units", "answer": "tens"})
			if status != http.StatusOK || !lanternBool(body, "correct") || lanternString(lanternMapField(body, "lantern"), "step") != "bundles" {
				t.Fatalf("named choice tens got status=%d body=%v want 200 correct=true bundles", status, body)
			}
		})
	})
}

func TestGrade4TransferPerItemDraftHintMethod(t *testing.T) {
	t.Run("guided_miss_isolated_and_method_saved_unaided", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 || lanternString(page, "step") != "amber" {
			t.Fatalf("open guided got code=%d qCount=%d page=%v", code, qCount, page)
		}

		status, miss := postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "18"})
		if status != http.StatusOK || lanternBool(miss, "correct") || !lanternBool(lanternMapField(miss, "lantern"), "assisted") {
			t.Fatalf("guided miss on amber got status=%d body=%v", status, miss)
		}
		status, amberOK := postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
		if status != http.StatusOK || !lanternBool(amberOK, "correct") || lanternString(lanternMapField(amberOK, "lantern"), "step") != "total" {
			t.Fatalf("guided amber 24 got status=%d body=%v", status, amberOK)
		}
		status, totalOK := postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})
		if status != http.StatusOK || !lanternBool(totalOK, "correct") {
			t.Fatalf("guided total 144 got status=%d body=%v", status, totalOK)
		}

		ind := lanternMapField(totalOK, "lantern")
		if lanternString(ind, "step") != "independent" || lanternInt(ind, "rows") != 6 || lanternInt(ind, "width") != 26 {
			t.Fatalf("expected independent 6x26, got %v", ind)
		}
		if lanternBool(ind, "assisted") || lanternString(ind, "first") != "" || lanternBool(ind, "hint_shown") || lanternString(ind, "draft") != "" || lanternString(ind, "method") != "" {
			t.Fatalf("guided miss leaked into independent item: %v", ind)
		}
		guidedItem := lanternMapField(lanternMapField(ind, "items"), "guided24")
		if !lanternBool(guidedItem, "assisted") {
			t.Fatalf("expected items.guided24.assisted=true, got items=%v", ind["items"])
		}

		method := "6 x 20 is 120 and 6 x 6 is 36 so 156"
		status, doneResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "156",
			"method": method,
		})
		if status != http.StatusOK || !lanternBool(doneResp, "correct") {
			t.Fatalf("unaided 156 got status=%d body=%v", status, doneResp)
		}
		done := lanternMapField(doneResp, "lantern")
		if lanternString(done, "step") != "done" || lanternString(done, "first") != "156" || lanternBool(done, "assisted") || lanternString(done, "method") != method {
			t.Fatalf("unaided 156 result mismatch: %v", done)
		}
		indItem := lanternMapField(lanternMapField(done, "items"), "independent26")
		if lanternString(indItem, "first") != "156" || lanternBool(indItem, "assisted") || lanternString(indItem, "method") != method {
			t.Fatalf("items.independent26 mismatch: %v", done["items"])
		}
		saved, found := readLanternBookmarkRaw(t, s, id)
		if !found || lanternString(saved, "step") != "done" || lanternString(saved, "method") != method || lanternBool(saved, "assisted") {
			t.Fatalf("bookmark after unaided 156 mismatch: found=%v saved=%v", found, saved)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("draft_hint_reload_and_replay_protection", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		before := captureGrade4Storage(t, s, id)

		openLanternRaw(t, mux, token, "1")
		postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
		postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})

		draftMethod := "six twenties and six sixes"
		status, draftResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": draftMethod,
		})
		if status != http.StatusOK {
			t.Fatalf("save draft got status=%d body=%v", status, draftResp)
		}
		checkDraft := func(label string, p map[string]any, wantAssisted, wantHint bool) {
			t.Helper()
			if lanternString(p, "step") != "independent" || lanternString(p, "draft") != "15" || lanternString(p, "method") != draftMethod || lanternString(p, "first") != "" || lanternBool(p, "assisted") != wantAssisted || lanternBool(p, "hint_shown") != wantHint {
				t.Fatalf("%s mismatch: %v", label, p)
			}
		}
		checkDraft("after draft save", lanternMapField(draftResp, "lantern"), false, false)

		_, reloadedDraft, _ := openLanternRaw(t, mux, token, "1")
		checkDraft("after draft reload", reloadedDraft, false, false)

		// Stale draft action must not mutate the current item.
		status, staleDraft := postLanternRaw(t, mux, token, map[string]any{
			"step":   "total",
			"action": "draft",
			"draft":  "999",
		})
		if status != http.StatusOK {
			t.Fatalf("stale draft got status=%d body=%v", status, staleDraft)
		}
		checkDraft("after stale draft", lanternMapField(staleDraft, "lantern"), false, false)

		status, hintResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "hint",
			"draft":  "15",
			"method": draftMethod,
		})
		if status != http.StatusOK {
			t.Fatalf("hint action got status=%d body=%v", status, hintResp)
		}
		checkDraft("after hint", lanternMapField(hintResp, "lantern"), true, true)

		_, reloadedHint, _ := openLanternRaw(t, mux, token, "1")
		checkDraft("after hint reload", reloadedHint, true, true)

		status, submitResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "156",
			"method": draftMethod,
		})
		if status != http.StatusOK || !lanternBool(submitResp, "correct") {
			t.Fatalf("submit 156 after hint got status=%d body=%v", status, submitResp)
		}
		done := lanternMapField(submitResp, "lantern")
		if lanternString(done, "step") != "done" || lanternString(done, "first") != "156" || !lanternBool(done, "assisted") || !lanternBool(done, "hint_shown") || lanternString(done, "method") != draftMethod {
			t.Fatalf("assisted 156 mismatch: %v", done)
		}

		// Replaying the completed submission must not advance twice or mutate state.
		status, replayResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "156",
		})
		if status != http.StatusOK {
			t.Fatalf("replay got status=%d body=%v", status, replayResp)
		}
		replay := lanternMapField(replayResp, "lantern")
		if lanternString(replay, "step") != "done" || lanternString(replay, "first") != "156" || !lanternBool(replay, "assisted") {
			t.Fatalf("replay mutated done state: %v", replay)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})
}

func TestGrade4TransferDifferentFacts7x24(t *testing.T) {
	t.Run("eligible_7x24_accepts_168_with_reason_and_evidence", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedGroupsFact(t, s, id)
		seedTableProduct(t, s, id, 4, 7)
		seedProductFact(t, s, id, 20, 7, "140")
		seedCombineSum(t, s, id, 140, 28)
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 {
			t.Fatalf("open transfer got code=%d qCount=%d", code, qCount)
		}
		if lanternString(page, "step") != "transfer" || lanternInt(page, "rows") != 7 || lanternInt(page, "width") != 24 {
			t.Fatalf("expected transfer 7x24, got %v", page)
		}
		assertNotHeldOutWall(t, lanternInt(page, "rows"), lanternInt(page, "width"))
		if lanternString(page, "reason") == "" || !lanternHasEvidence(page) {
			t.Fatalf("expected transfer reason and evidence, got %v", page)
		}

		status, resp := postLanternRaw(t, mux, token, map[string]any{"step": "transfer", "answer": "168"})
		if status != http.StatusOK || !lanternBool(resp, "correct") {
			t.Fatalf("transfer 168 got status=%d body=%v", status, resp)
		}
		done := lanternMapField(resp, "lantern")
		if lanternString(done, "step") != "transfer-done" || lanternString(done, "first") != "168" || lanternBool(done, "assisted") {
			t.Fatalf("transfer-done mismatch: %v", done)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("removing_single_prerequisite_routes_to_smaller_check", func(t *testing.T) {
		cases := []struct {
			name        string
			omit        string
			wantStep    string
			wantRows    int
			wantWidth   int
			checkAnswer string
		}{
			{name: "missing_7x4", omit: "7x4", wantStep: "check-7x4", wantRows: 7, wantWidth: 4, checkAnswer: "28"},
			{name: "missing_7x20", omit: "7x20", wantStep: "check-7x20", wantRows: 7, wantWidth: 20, checkAnswer: "140"},
			{name: "missing_combine7", omit: "combine", wantStep: "check-combine7", wantRows: 0, wantWidth: 0, checkAnswer: "168"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				seedGroupsFact(t, s, id)
				if tc.omit != "7x4" {
					seedTableProduct(t, s, id, 4, 7)
				}
				if tc.omit != "7x20" {
					seedProductFact(t, s, id, 20, 7, "140")
				}
				if tc.omit != "combine" {
					seedCombineSum(t, s, id, 140, 28)
				}
				before := captureGrade4Storage(t, s, id)

				code, page, qCount := openLanternRaw(t, mux, token, "1")
				if code != 200 || qCount != 0 || lanternString(page, "step") != tc.wantStep {
					t.Fatalf("%s got code=%d qCount=%d page=%v want step=%s", tc.name, code, qCount, page, tc.wantStep)
				}
				if tc.wantRows > 0 && (lanternInt(page, "rows") != tc.wantRows || lanternInt(page, "width") != tc.wantWidth) {
					t.Fatalf("%s got rows=%d width=%d want %dx%d", tc.name, lanternInt(page, "rows"), lanternInt(page, "width"), tc.wantRows, tc.wantWidth)
				}

				status, resp := postLanternRaw(t, mux, token, map[string]any{"step": tc.wantStep, "answer": tc.checkAnswer})
				if status != http.StatusOK || !lanternBool(resp, "correct") || lanternString(lanternMapField(resp, "lantern"), "step") != "pause" {
					t.Fatalf("%s check answer %s got status=%d body=%v want pause", tc.name, tc.checkAnswer, status, resp)
				}

				// Completing a practice check alone must never authorize 7x24.
				_, reopened, _ := openLanternRaw(t, mux, token, "1")
				if lanternString(reopened, "step") == "transfer" || lanternString(reopened, "step") != "pause" {
					t.Fatalf("%s practice check authorized %v instead of staying on pause", tc.name, reopened)
				}
				assertGrade4StorageUnchanged(t, s, id, before)
			})
		}
	})
}

func TestGrade4TransferContextLamps(t *testing.T) {
	t.Run("eligible_context_miss_reload_and_correction", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedGroupsFact(t, s, id)
		seedTens(t, s, id, "120")
		seedTableProduct(t, s, id, 2, 6)
		seedCombineSum(t, s, id, 120, 12)
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 {
			t.Fatalf("open context got code=%d qCount=%d", code, qCount)
		}
		if lanternString(page, "step") != "context" || lanternInt(page, "rows") != 6 || lanternInt(page, "width") != 22 {
			t.Fatalf("expected context 6x22, got %v", page)
		}
		assertNotHeldOutWall(t, lanternInt(page, "rows"), lanternInt(page, "width"))
		if lanternString(page, "reason") == "" || !lanternHasEvidence(page) {
			t.Fatalf("expected context reason and evidence, got %v", page)
		}

		status, miss := postLanternRaw(t, mux, token, map[string]any{"step": "context", "answer": "122"})
		if status != http.StatusOK || lanternBool(miss, "correct") {
			t.Fatalf("context miss 122 got status=%d body=%v", status, miss)
		}
		missPage := lanternMapField(miss, "lantern")
		if lanternString(missPage, "step") != "context" || lanternString(missPage, "first") != "122" || !lanternBool(missPage, "assisted") {
			t.Fatalf("context miss state mismatch: %v", missPage)
		}

		_, reloaded, _ := openLanternRaw(t, mux, token, "1")
		if lanternString(reloaded, "step") != "context" || lanternString(reloaded, "first") != "122" || !lanternBool(reloaded, "assisted") {
			t.Fatalf("context reload after miss mismatch: %v", reloaded)
		}

		status, okResp := postLanternRaw(t, mux, token, map[string]any{"step": "context", "answer": "132"})
		if status != http.StatusOK || !lanternBool(okResp, "correct") {
			t.Fatalf("context correction 132 got status=%d body=%v", status, okResp)
		}
		done := lanternMapField(okResp, "lantern")
		if lanternString(done, "step") != "context-done" || lanternString(done, "first") != "122" || !lanternBool(done, "assisted") {
			t.Fatalf("context-done mismatch: %v", done)
		}
		ctxItem := lanternMapField(lanternMapField(done, "items"), "context22")
		if lanternString(ctxItem, "first") != "122" || !lanternBool(ctxItem, "assisted") {
			t.Fatalf("items.context22 mismatch: %v", done["items"])
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("removing_combine_120_plus_12_blocks_context", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedGroupsFact(t, s, id)
		seedTens(t, s, id, "120")
		seedTableProduct(t, s, id, 2, 6)
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 || lanternString(page, "step") == "context" {
			t.Fatalf("missing 120+12 should block context, got code=%d qCount=%d page=%v", code, qCount, page)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})
}

func TestGrade4TransferNextActionAndBoundary(t *testing.T) {
	t.Run("full_session_and_123_repair_comparison", func(t *testing.T) {
		s, mux, tokenA, idA := fullGraphEligibleFixture(t)
		seedAll := func(id string) {
			seedLanternFacts(t, s, id)
			seedTens(t, s, id, "120")
			seedTableProduct(t, s, id, 4, 7)
			seedProductFact(t, s, id, 20, 7, "140")
			seedCombineSum(t, s, id, 140, 28)
			seedCombineSum(t, s, id, 120, 12)
		}
		seedAll(idA)
		beforeA := captureGrade4Storage(t, s, idA)

		runThroughTransfer := func(label, token string) map[string]any {
			t.Helper()
			code, p, qCount := openLanternRaw(t, mux, token, "1")
			if code != 200 || qCount != 0 || lanternString(p, "step") != "amber" {
				t.Fatalf("%s open amber got code=%d qCount=%d page=%v", label, code, qCount, p)
			}
			// First answer comes from guided 6x24.
			_, r1 := postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
			if !lanternBool(r1, "correct") || lanternString(lanternMapField(r1, "lantern"), "step") != "total" {
				t.Fatalf("%s amber 24 failed: %v", label, r1)
			}
			_, r2 := postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})
			ind := lanternMapField(r2, "lantern")
			if !lanternBool(r2, "correct") || lanternString(ind, "step") != "independent" || lanternInt(ind, "rows") != 6 || lanternInt(ind, "width") != 26 {
				t.Fatalf("%s total 144 -> independent failed: %v", label, r2)
			}
			if lanternString(ind, "reason") == "" || !lanternHasEvidence(ind) {
				t.Fatalf("%s total 144 -> independent missing reason or evidence: %v", label, ind)
			}
			assertNotHeldOutWall(t, lanternInt(ind, "rows"), lanternInt(ind, "width"))

			_, r3 := postLanternRaw(t, mux, token, map[string]any{"step": "independent", "answer": "156"})
			if !lanternBool(r3, "correct") || lanternString(lanternMapField(r3, "lantern"), "step") != "done" {
				t.Fatalf("%s independent 156 failed: %v", label, r3)
			}

			// Reopen advances to unseen eligible transfer 7x24.
			_, pTransfer, _ := openLanternRaw(t, mux, token, "1")
			if lanternString(pTransfer, "step") != "transfer" || lanternInt(pTransfer, "rows") != 7 || lanternInt(pTransfer, "width") != 24 || lanternBool(pTransfer, "assisted") || lanternString(pTransfer, "first") != "" {
				t.Fatalf("%s reopen after done got %v want transfer 7x24 clean", label, pTransfer)
			}
			assertNotHeldOutWall(t, lanternInt(pTransfer, "rows"), lanternInt(pTransfer, "width"))

			_, r4 := postLanternRaw(t, mux, token, map[string]any{"step": "transfer", "answer": "168"})
			if !lanternBool(r4, "correct") || lanternString(lanternMapField(r4, "lantern"), "step") != "transfer-done" {
				t.Fatalf("%s transfer 168 failed: %v", label, r4)
			}

			// Reopen advances to unseen eligible context 6x22.
			_, pCtx, _ := openLanternRaw(t, mux, token, "1")
			if lanternString(pCtx, "step") != "context" || lanternInt(pCtx, "rows") != 6 || lanternInt(pCtx, "width") != 22 || lanternBool(pCtx, "assisted") || lanternString(pCtx, "first") != "" {
				t.Fatalf("%s reopen after transfer-done got %v want context 6x22 clean", label, pCtx)
			}
			assertNotHeldOutWall(t, lanternInt(pCtx, "rows"), lanternInt(pCtx, "width"))

			// Last answer comes from context 6x22 (a different task from guided 6x24).
			_, r5 := postLanternRaw(t, mux, token, map[string]any{"step": "context", "answer": "132"})
			if !lanternBool(r5, "correct") || lanternString(lanternMapField(r5, "lantern"), "step") != "context-done" {
				t.Fatalf("%s context 132 failed: %v", label, r5)
			}

			// Reopening when no eligible Transfer item remains stays on context-done with a reason.
			_, pFinal, _ := openLanternRaw(t, mux, token, "1")
			if lanternString(pFinal, "step") != "context-done" || lanternString(pFinal, "reason") == "" {
				t.Fatalf("%s reopen after context-done got %v want context-done with reason", label, pFinal)
			}
			return pFinal
		}

		finalA := runThroughTransfer("learnerA", tokenA)
		assertGrade4StorageUnchanged(t, s, idA, beforeA)
		if due, err := s.eng.QuizDue(idA); err != nil || due {
			t.Fatalf("learnerA QuizDue=%v err=%v want false", due, err)
		}
		if code, body := postJSONRaw(t, mux, "/api/quiz/session", "{}", tokenA); code != http.StatusConflict {
			t.Fatalf("learnerA POST /api/quiz/session got %d (%s) want 409", code, body)
		}

		// Second disposable learner reaches the same final screen from 123 repair.
		tokenB, idB := addFullGraphZeroXPGuest(t, s, mux)
		seedAll(idB)
		beforeB := captureGrade4Storage(t, s, idB)
		completeWall23Repair(t, mux, tokenB)

		finalB := runThroughTransfer("learnerB", tokenB)
		assertGrade4StorageUnchanged(t, s, idB, beforeB)
		if code, body := postJSONRaw(t, mux, "/api/quiz/session", "{}", tokenB); code != http.StatusConflict {
			t.Fatalf("learnerB POST /api/quiz/session got %d (%s) want 409", code, body)
		}

		// Compare the two learners at the same final screen.
		if lanternBool(finalA, "wall23_done") {
			t.Fatalf("learnerA unexpectedly marked wall23_done: %v", finalA)
		}
		if !lanternBool(finalB, "wall23_done") || lanternString(finalB, "wall23_first") != "123" || !lanternBool(finalB, "wall23_assisted") || !lanternBool(finalB, "wall23_repaired") {
			t.Fatalf("learnerB lost 123 repair evidence at context-done: %v", finalB)
		}
	})

	t.Run("due_review_guard_from_terminal_and_paused_states", func(t *testing.T) {
		cases := []struct {
			name      string
			wantSaved string
			setup     func(t *testing.T, s *Server, mux *http.ServeMux, token, id string)
		}{
			{
				name:      "from_done",
				wantSaved: "done",
				setup: func(t *testing.T, s *Server, mux *http.ServeMux, token, id string) {
					seedLanternFacts(t, s, id)
					seedTens(t, s, id, "120")
					openLanternRaw(t, mux, token, "1")
					postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
					postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})
					postLanternRaw(t, mux, token, map[string]any{"step": "independent", "answer": "156"})
				},
			},
			{
				name:      "from_transfer_done",
				wantSaved: "transfer-done",
				setup: func(t *testing.T, s *Server, mux *http.ServeMux, token, id string) {
					seedGroupsFact(t, s, id)
					seedTableProduct(t, s, id, 4, 7)
					seedProductFact(t, s, id, 20, 7, "140")
					seedCombineSum(t, s, id, 140, 28)
					openLanternRaw(t, mux, token, "1")
					postLanternRaw(t, mux, token, map[string]any{"step": "transfer", "answer": "168"})
				},
			},
			{
				name:      "from_context_done",
				wantSaved: "context-done",
				setup: func(t *testing.T, s *Server, mux *http.ServeMux, token, id string) {
					seedGroupsFact(t, s, id)
					seedTens(t, s, id, "120")
					seedTableProduct(t, s, id, 2, 6)
					seedCombineSum(t, s, id, 120, 12)
					openLanternRaw(t, mux, token, "1")
					postLanternRaw(t, mux, token, map[string]any{"step": "context", "answer": "132"})
				},
			},
			{
				name:      "from_pause",
				wantSaved: "pause",
				setup: func(t *testing.T, s *Server, mux *http.ServeMux, token, id string) {
					seedGroupsFact(t, s, id)
					seedProductFact(t, s, id, 20, 7, "140")
					seedCombineSum(t, s, id, 140, 28)
					openLanternRaw(t, mux, token, "1")
					postLanternRaw(t, mux, token, map[string]any{"step": "check-7x4", "answer": "28"})
				},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				s, mux, token, id := fullGraphEligibleFixture(t)
				tc.setup(t, s, mux, token, id)
				savedBefore, found := readLanternBookmarkRaw(t, s, id)
				if !found || lanternString(savedBefore, "step") != tc.wantSaved {
					t.Fatalf("%s setup bookmark got found=%v page=%v want step=%s", tc.name, found, savedBefore, tc.wantSaved)
				}

				markPrereqDueForReview(t, s, id)

				code, page, qCount := openLanternRaw(t, mux, token, "1")
				if code != 200 || qCount != 0 || lanternString(page, "step") != "return" {
					t.Fatalf("%s due review reopen got code=%d qCount=%d page=%v want return", tc.name, code, qCount, page)
				}
				savedAfter, found := readLanternBookmarkRaw(t, s, id)
				if !found || lanternString(savedAfter, "step") != tc.wantSaved {
					t.Fatalf("%s due review erased bookmark: found=%v before=%v after=%v", tc.name, found, savedBefore, savedAfter)
				}
			})
		}
	})

	t.Run("pause_recovery_after_quiz_prerequisite_earned", func(t *testing.T) {
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedGroupsFact(t, s, id)
		seedProductFact(t, s, id, 20, 7, "140")
		seedCombineSum(t, s, id, 140, 28)

		code, page, _ := openLanternRaw(t, mux, token, "1")
		if code != 200 || lanternString(page, "step") != "check-7x4" {
			t.Fatalf("expected check-7x4, got code=%d page=%v", code, page)
		}
		_, resp := postLanternRaw(t, mux, token, map[string]any{"step": "check-7x4", "answer": "28"})
		if lanternString(lanternMapField(resp, "lantern"), "step") != "pause" {
			t.Fatalf("expected pause after check-7x4, got %v", resp)
		}

		// Later quiz attempt earns the missing 7x4 prerequisite.
		seedTableProduct(t, s, id, 4, 7)
		beforeResume := captureGrade4Storage(t, s, id)

		code, resumed, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 || lanternString(resumed, "step") != "transfer" || lanternInt(resumed, "rows") != 7 || lanternInt(resumed, "width") != 24 {
			t.Fatalf("pause recovery got code=%d qCount=%d page=%v want transfer 7x24", code, qCount, resumed)
		}
		status, doneResp := postLanternRaw(t, mux, token, map[string]any{"step": "transfer", "answer": "168"})
		if status != http.StatusOK || !lanternBool(doneResp, "correct") || lanternString(lanternMapField(doneResp, "lantern"), "step") != "transfer-done" {
			t.Fatalf("transfer 168 after pause recovery failed: status=%d body=%v", status, doneResp)
		}
		assertGrade4StorageUnchanged(t, s, id, beforeResume)
	})

	t.Run("uncued_six_by_six_guides_practice_only", func(t *testing.T) {
		// A missing prerequisite can be checked on its own. It only guides
		// unscored practice. It never adds a quiz result or unlocks content.
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedGroupsFact(t, s, id)
		for _, n := range []int{2, 3, 4} {
			seedTableProduct(t, s, id, n, 6)
		}
		seedTens(t, s, id, "120")
		before := captureGrade4Storage(t, s, id)

		code, page, qCount := openLanternRaw(t, mux, token, "1")
		if code != 200 || qCount != 0 || lanternString(page, "step") != "fact6" {
			t.Fatalf("open missing 6x6 got code=%d qCount=%d page=%v want fact6", code, qCount, page)
		}
		status, factResp := postLanternRaw(t, mux, token, map[string]any{"step": "fact6", "answer": "36"})
		if status != http.StatusOK || !lanternBool(factResp, "correct") || lanternString(lanternMapField(factResp, "lantern"), "step") != "amber" {
			t.Fatalf("fact6 practice 36 got status=%d body=%v want amber", status, factResp)
		}
		status, amberResp := postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
		if status != http.StatusOK || !lanternBool(amberResp, "correct") || lanternString(lanternMapField(amberResp, "lantern"), "step") != "total" {
			t.Fatalf("amber 24 got status=%d body=%v want total", status, amberResp)
		}
		status, totalResp := postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})
		if status != http.StatusOK || !lanternBool(totalResp, "correct") {
			t.Fatalf("total 144 got status=%d body=%v", status, totalResp)
		}
		_, reopened, _ := openLanternRaw(t, mux, token, "1")
		for _, result := range []map[string]any{lanternMapField(totalResp, "lantern"), reopened} {
			if lanternString(result, "step") != "independent" || lanternInt(result, "width") != 26 || lanternString(result, "first") != "" || lanternBool(result, "assisted") {
				t.Fatalf("expected a fresh unscored wall after a successful fact check: %v", result)
			}
		}
		if due, err := s.eng.QuizDue(id); err != nil || due {
			t.Fatalf("practice opened a routine quiz: %v, %v", due, err)
		}
		assertGrade4StorageUnchanged(t, s, id, before)

		// When 6x6 and 6x20 quiz evidence are present, total -> independent populates reason and evidence.
		sReady, muxReady, tokenReady, idReady := fullGraphEligibleFixture(t)
		seedLanternFacts(t, sReady, idReady)
		seedTens(t, sReady, idReady, "120")
		beforeReady := captureGrade4Storage(t, sReady, idReady)

		openLanternRaw(t, muxReady, tokenReady, "1")
		postLanternRaw(t, muxReady, tokenReady, map[string]any{"step": "amber", "answer": "24"})
		status, indResp := postLanternRaw(t, muxReady, tokenReady, map[string]any{"step": "total", "answer": "144"})
		if status != http.StatusOK || !lanternBool(indResp, "correct") {
			t.Fatalf("ready total 144 got status=%d body=%v", status, indResp)
		}
		ind := lanternMapField(indResp, "lantern")
		if lanternString(ind, "step") != "independent" || lanternInt(ind, "rows") != 6 || lanternInt(ind, "width") != 26 || lanternString(ind, "reason") == "" || !lanternHasEvidence(ind) {
			t.Fatalf("ready total -> independent missing expected step, reason or evidence: %v", ind)
		}
		assertGrade4StorageUnchanged(t, sReady, idReady, beforeReady)
	})

	t.Run("direct_independent_and_graph_controls", func(t *testing.T) {
		// Full-graph direct independent eligibility when 6x24, 6x20 and 6x6 are secure.
		sFull, muxFull, tokenFull, idFull := fullGraphEligibleFixture(t)
		seedGroupsFact(t, sFull, idFull)
		seedTens(t, sFull, idFull, "120")
		seedTableProduct(t, sFull, idFull, 6, 6)
		seedProductFact(t, sFull, idFull, 24, 6, "144")
		beforeFull := captureGrade4Storage(t, sFull, idFull)

		code, page, qCount := openLanternRaw(t, muxFull, tokenFull, "1")
		if code != 200 || qCount != 0 || lanternString(page, "step") != "independent" || lanternInt(page, "rows") != 6 || lanternInt(page, "width") != 26 {
			t.Fatalf("direct independent got code=%d qCount=%d page=%v want independent 6x26", code, qCount, page)
		}
		assertGrade4StorageUnchanged(t, sFull, idFull, beforeFull)
		recFull, err := sFull.eng.RecommendNext(idFull, nil)
		if err != nil || recFull.Primary == nil {
			t.Fatalf("full-graph RecommendNext failed: rec=%+v err=%v", recFull, err)
		}
		if code, body := postJSONRaw(t, muxFull, "/api/quiz/session", "{}", tokenFull); code != http.StatusConflict {
			t.Fatalf("full-graph zero-XP quiz session got %d (%s) want 409", code, body)
		}

		// Constrained single-concept graph comparison:
		// productFixture seeds QuizGateXP (50 XP), so RecommendNext legitimately serves mastery_check
		// primary with arith.mult.double in Alternatives[0].
		sConstrained, muxConstrained, _, idConstrained := productFixture(t, "1")
		recConstrained, err := sConstrained.eng.RecommendNext(idConstrained, nil)
		if err != nil || recConstrained.Primary == nil || recConstrained.Primary.Kind != "mastery_check" || len(recConstrained.Alternatives) == 0 || recConstrained.Alternatives[0].ConceptID != productID {
			t.Fatalf("constrained-graph seeded-XP RecommendNext failed: rec=%+v err=%v", recConstrained, err)
		}

		// Zero-XP constrained single-concept learner stays on learn for arith.mult.double with quiz locked.
		zeroToken, zeroID := quizGuest(t, muxConstrained)
		seedQuizLearned(t, sConstrained.repo, zeroID, productID, string(mastery.StatusPracticing), 0)
		recZero, err := sConstrained.eng.RecommendNext(zeroID, nil)
		if err != nil || recZero.Primary == nil || recZero.Primary.Kind != "learn" || recZero.Primary.ConceptID != productID {
			t.Fatalf("constrained-graph zero-XP RecommendNext failed: rec=%+v err=%v", recZero, err)
		}
		if due, err := sConstrained.eng.QuizDue(zeroID); err != nil || due {
			t.Fatalf("constrained-graph zero-XP QuizDue=%v err=%v want false", due, err)
		}
		if code, body := postJSONRaw(t, muxConstrained, "/api/quiz/session", "{}", zeroToken); code != http.StatusConflict {
			t.Fatalf("constrained-graph zero-XP quiz session got %d (%s) want 409", code, body)
		}
		// With all eligible items finished, the native shelf must not return the same wall.
		seedLanternFacts(t, sConstrained, zeroID)
		seedTens(t, sConstrained, zeroID, "120")
		beforeZero := captureGrade4Storage(t, sConstrained, zeroID)
		openLanternRaw(t, muxConstrained, zeroToken, "1")
		postLanternRaw(t, muxConstrained, zeroToken, map[string]any{"step": "amber", "answer": "24"})
		postLanternRaw(t, muxConstrained, zeroToken, map[string]any{"step": "total", "answer": "144"})
		statusZero, doneZeroResp := postLanternRaw(t, muxConstrained, zeroToken, map[string]any{"step": "independent", "answer": "156"})
		if statusZero != http.StatusOK || !lanternBool(doneZeroResp, "correct") {
			t.Fatalf("constrained zero-XP independent 156 got status=%d body=%v", statusZero, doneZeroResp)
		}
		doneZero := lanternMapField(doneZeroResp, "lantern")
		if lanternString(doneZero, "step") != "done" || lanternString(doneZero, "next_href") != "" || lanternString(doneZero, "next_label") != "" {
			t.Fatalf("constrained zero-XP done next action mismatch: %v", doneZero)
		}
		_, reopenedZero, _ := openLanternRaw(t, muxConstrained, zeroToken, "1")
		if lanternString(reopenedZero, "step") != "done" || lanternString(reopenedZero, "next_href") != "" || lanternString(reopenedZero, "next_label") != "" {
			t.Fatalf("constrained zero-XP done reopen next action mismatch: %v", reopenedZero)
		}
		if rec := nextForLantern(t, muxConstrained, zeroToken); rec.Primary.ConceptID == productID || rec.Primary.Action.Href == "" {
			t.Fatalf("finished wall was returned: %+v", rec.Primary)
		}
		assertGrade4StorageUnchanged(t, sConstrained, zeroID, beforeZero)
		t.Logf("RecommendNext full=(kind=%s concept=%s) constrained_xp=(kind=%s alt0=%s) constrained_zero=(kind=%s concept=%s)",
			recFull.Primary.Kind, recFull.Primary.ConceptID,
			recConstrained.Primary.Kind, recConstrained.Alternatives[0].ConceptID,
			recZero.Primary.Kind, recZero.Primary.ConceptID)

		// Flag-off control preserves ordinary batch and rejects draft, hint and answer POSTs.
		sOff, muxOff, tokenOff, idOff := productFixture(t, "")
		codeOff, pageOff, qCountOff := openLanternRaw(t, muxOff, tokenOff, "1")
		if codeOff != 200 || qCountOff == 0 || lanternString(pageOff, "step") != "" {
			t.Fatalf("flag-off GET got code=%d qCount=%d page=%v want ordinary batch", codeOff, qCountOff, pageOff)
		}
		for _, body := range []string{
			`{"step":"independent","action":"draft","draft":"15"}`,
			`{"step":"independent","action":"hint","draft":"15"}`,
			`{"step":"independent","answer":"156"}`,
		} {
			if status, _ := postJSONRaw(t, muxOff, "/api/study/lantern", body, tokenOff); status != http.StatusNotFound {
				t.Fatalf("flag-off POST %s got %d want 404", body, status)
			}
		}
		if saved, found := readLanternBookmark(t, sOff, idOff); found {
			t.Fatalf("flag-off saved study_lantern bookmark: %+v", saved)
		}
	})
}
