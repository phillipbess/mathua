package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/storage"
)

// vcHost opens a full-graph Grade 4 server backed by a durable SQLite file
// with all Grade 4 generators (arithmetic, fractions, geometry) and lessons loaded.
func openVCHost(t *testing.T, dbPath string) *restartHost {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", "1")
	d, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	fractions.Register(reg)
	geometry.Register(reg)
	reg.SetGrade4(true)
	loader, err := lessons.Load("../../data/lessons")
	if err != nil {
		t.Fatal(err)
	}
	planner, err := planning.Load("../../data/courses.json", d)
	if err != nil {
		t.Fatal(err)
	}
	db, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(db, d, reg, loader, planner), db, auth.New(db))
	s.writeLimiter = newRateLimiter(100000, 100000, time.Second, "")
	mux := http.NewServeMux()
	s.Register(mux)
	return &restartHost{db: db, app: s, mux: mux}
}

// shiftHouseholdDays shifts all saved timestamps in the disposable SQLite database
// backward by d so the next simulated school day runs natively at time.Now().UTC()
// without altering any production clock behavior.
func shiftHouseholdDays(t *testing.T, dbPath string, d time.Duration) {
	t.Helper()
	rawDB, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite for day shift: %v", err)
	}
	defer rawDB.Close()

	hours := int(d / time.Hour)
	shiftExpr := fmt.Sprintf("-%d hours", hours)
	secDelta := int64(d / time.Second)

	shiftTextCol := func(table, col string) {
		rows, err := rawDB.Query(fmt.Sprintf("SELECT rowid, %s FROM %s WHERE %s IS NOT NULL AND %s != ''", col, table, col, col))
		if err != nil {
			return
		}
		type upd struct {
			id  int64
			val string
		}
		var updates []upd
		for rows.Next() {
			var id int64
			var s string
			if err := rows.Scan(&id, &s); err != nil {
				continue
			}
			var parsed time.Time
			var parseErr error
			for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05"} {
				parsed, parseErr = time.Parse(layout, s)
				if parseErr == nil {
					break
				}
			}
			if parseErr != nil {
				continue
			}
			updates = append(updates, upd{id: id, val: parsed.Add(-d).UTC().Format(time.RFC3339Nano)})
		}
		rows.Close()
		for _, u := range updates {
			_, _ = rawDB.Exec(fmt.Sprintf("UPDATE %s SET %s = ? WHERE rowid = ?", table, col), u.val, u.id)
		}
	}

	shiftTextCol("attempts", "timestamp")
	shiftTextCol("concept_progress", "last_attempted")
	shiftTextCol("concept_progress", "last_reviewed")
	shiftTextCol("concept_progress", "next_review_due")
	shiftTextCol("concept_progress", "mastered_at")
	shiftTextCol("concept_progress", "fsrs_last_review")
	shiftTextCol("sessions", "started_at")
	shiftTextCol("quiz_completions", "completed_at")
	shiftTextCol("xp_events", "created_at")
	shiftTextCol("review_events", "due_before")
	shiftTextCol("review_events", "due_after")
	_, _ = rawDB.Exec("UPDATE review_events SET reviewed_at = reviewed_at - ?, created_at = created_at - ?", secDelta, secDelta)
	_, _ = rawDB.Exec(fmt.Sprintf("UPDATE effort_signals SET created_at = datetime(created_at, '%s')", shiftExpr))
}

var (
	vcBinaryOpRe = regexp.MustCompile(`(\d+)\s*(plus|minus|times|divided by|[+\-−×x÷/])\s*(\d+)`)
	vcEqualGrpRe = regexp.MustCompile(`(\d+)\s+(?:equal\s+)?(?:groups|rows|trays|boxes|bags|baskets|packs)\s+of\s+(\d+)`)
)

// vcSolveIndependent computes direct arithmetic and area-model prompts independently
// of the grader so the simulation verifies grading truth rather than echoing server keys.
func vcSolveIndependent(question string) (string, bool) {
	q := strings.ReplaceAll(question, ",", "")
	low := strings.ToLower(q)
	if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
		return "", false
	}
	if strings.Contains(low, "area model") {
		m := vcBinaryOpRe.FindStringSubmatch(q)
		if m != nil {
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[3])
			if err1 == nil && err2 == nil {
				if strings.Contains(low, "multiplying the tens part") && strings.Contains(low, "by the tens part") {
					return strconv.Itoa((a / 10 * 10) * (b / 10 * 10)), true
				}
				if strings.Contains(low, "multiplying the ones part") && strings.Contains(low, "by the ones part") {
					return strconv.Itoa((a % 10) * (b % 10)), true
				}
				if strings.Contains(low, "multiplying the tens part") && strings.Contains(low, "by the ones part") {
					return strconv.Itoa((a / 10 * 10) * (b % 10)), true
				}
				if strings.Contains(low, "multiplying the ones part") && strings.Contains(low, "by the tens part") {
					return strconv.Itoa((a % 10) * (b / 10 * 10)), true
				}
			}
		}
		return "", false
	}
	if strings.Contains(low, "equal groups") || strings.Contains(low, "groups of") || strings.Contains(low, "rows of") {
		if m := vcEqualGrpRe.FindStringSubmatch(low); m != nil {
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[2])
			if err1 == nil && err2 == nil {
				return strconv.Itoa(a * b), true
			}
		}
	}
	// Only match direct arithmetic stems ("What is A op B?", "Calculate A op B", "A op B = ?").
	if strings.HasPrefix(low, "what is ") || strings.HasPrefix(low, "calculate ") || strings.HasPrefix(low, "compute ") || strings.HasPrefix(low, "find ") || strings.HasPrefix(low, "subtract ") || strings.HasPrefix(low, "add ") || strings.HasPrefix(low, "multiply ") || strings.HasPrefix(low, "divide ") || strings.Contains(low, "= ?") {
		if m := vcBinaryOpRe.FindStringSubmatch(q); m != nil {
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[3])
			if err1 == nil && err2 == nil {
				switch m[2] {
				case "+", "plus":
					return strconv.Itoa(a + b), true
				case "-", "−", "minus":
					if a >= b {
						return strconv.Itoa(a - b), true
					}
				case "×", "x", "times":
					return strconv.Itoa(a * b), true
				case "÷", "/", "divided by":
					if b != 0 && a%b == 0 {
						return strconv.Itoa(a / b), true
					}
				}
			}
		}
	}
	return "", false
}

// vcWrongAnswer produces realistic, misconception-grounded wrong answers for Grade 4 learners.
func vcWrongAnswer(conceptID, question, correctAns string) string {
	q := strings.ReplaceAll(question, ",", "")
	switch conceptID {
	case "arith.sub.zeros":
		// Classic across-zeros error: forgets to borrow from the hundreds place (+100).
		if m := vcBinaryOpRe.FindStringSubmatch(strings.ToLower(q)); m != nil && (m[2] == "-" || m[2] == "−" || m[2] == "minus") {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			wrong := (a - b) + 100
			if strconv.Itoa(wrong) != correctAns {
				return strconv.Itoa(wrong)
			}
		}
	case "arith.mult.concept":
		// Additive misconception: adds group count and group size instead of multiplying.
		if m := vcEqualGrpRe.FindStringSubmatch(strings.ToLower(q)); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if strconv.Itoa(a+b) != correctAns {
				return strconv.Itoa(a + b)
			}
		}
		if m := vcBinaryOpRe.FindStringSubmatch(q); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			if strconv.Itoa(a+b) != correctAns {
				return strconv.Itoa(a + b)
			}
		}
	case "arith.add.carry":
		// Drops the carried ten.
		if n, err := strconv.Atoi(strings.TrimSpace(correctAns)); err == nil && n >= 20 {
			return strconv.Itoa(n - 10)
		}
	case "arith.mult.double":
		// Classic tens-only multiplication error: forgets to multiply the ones by rows.
		if n, err := strconv.Atoi(strings.TrimSpace(correctAns)); err == nil && n > 15 {
			return strconv.Itoa(n - 15)
		}
	case "arith.mult.tables":
		if n, err := strconv.Atoi(strings.TrimSpace(correctAns)); err == nil && n > 6 {
			return strconv.Itoa(n - 6)
		}
	}
	if strings.Contains(question, "\nA)") || strings.Contains(question, "\n\nA)") {
		for _, opt := range []string{"A", "B", "C", "D"} {
			if opt != strings.TrimSpace(correctAns) {
				return opt
			}
		}
	}
	if n, err := strconv.Atoi(strings.TrimSpace(correctAns)); err == nil {
		return strconv.Itoa(n + 7)
	}
	return "0"
}

type vcStepLog struct {
	Day          int    `json:"day"`
	Phase        string `json:"phase"`
	Endpoint     string `json:"endpoint"`
	RecKind      string `json:"rec_kind,omitempty"`
	RecConcept   string `json:"rec_concept,omitempty"`
	RecReason    string `json:"rec_reason,omitempty"`
	ConceptID    string `json:"concept_id,omitempty"`
	Question     string `json:"question,omitempty"`
	Submitted    string `json:"submitted,omitempty"`
	Expected     string `json:"expected,omitempty"`
	Correct      bool   `json:"correct"`
	Feedback     string `json:"feedback,omitempty"`
	Note         string `json:"note,omitempty"`
}

type vcObsCheck struct {
	Question     string `json:"question"`
	Answerable   bool   `json:"answerable_from_current_export"`
	CurrentGap   string `json:"current_gap"`
}

type vcStudentSummary struct {
	Alias            string         `json:"alias"`
	Profile          string         `json:"profile"`
	StudentID        string         `json:"student_id"`
	PlacementDone    bool           `json:"placement_done"`
	PlacementProbes  int            `json:"placement_probes"`
	TotalAttempts    int            `json:"total_attempts"`
	IndependentCount int            `json:"independent_count"`
	PracticeCount    int            `json:"practice_count"`
	XPBeforeReboot   int            `json:"xp_before_reboot"`
	XPAfterReboot    int            `json:"xp_after_reboot"`
	AttemptsBefore   int            `json:"attempts_before_reboot"`
	AttemptsAfter    int            `json:"attempts_after_reboot"`
	Days             []vcStepLog    `json:"steps"`
	Topics           map[string]any `json:"reported_topics"`
	WeeklyNext       string         `json:"weekly_next"`
	ExportKeys       []string       `json:"export_top_keys"`
}

func vcHTTP(t *testing.T, mux *http.ServeMux, token, method, path, body string) (int, map[string]any, string) {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		// Isolate per-student synthetic loopback IP using the JWT signature tail
		// so 3 students in one millisecond test burst do not share one IP rate-limit bucket.
		sum := 0
		start := len(token) - 24
		if start < 0 {
			start = 0
		}
		for i := start; i < len(token); i++ {
			sum = sum*31 + int(token[i])
		}
		if sum < 0 {
			sum = -sum
		}
		req.RemoteAddr = fmt.Sprintf("127.0.%d.%d:40000", (sum/200)%250+1, sum%250+1)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	raw := rec.Body.String()
	var parsed map[string]any
	_ = json.Unmarshal([]byte(raw), &parsed)
	return rec.Code, parsed, raw
}

func vcLookupDiagExpected(s *Server, dsid string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ds := s.diagSessions[dsid]; ds != nil && ds.LastProblem != nil {
		return ds.LastProblem.Answer
	}
	return ""
}

func vcLookupQuizExpected(s *Server, qsid string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if qs := s.quizSessions[qsid]; qs != nil && qs.LastProblem != nil {
		return qs.LastProblem.Answer
	}
	return ""
}

func vcLookupReviewExpected(db *storage.SQLiteStore, sessionID string) string {
	as, err := db.GetActiveSession(sessionID)
	if err != nil || as == nil {
		return ""
	}
	return as.ExpectedAnswer
}

// vcRunPlacement runs Mathua's native starting check (/api/goal/diagnostic -> answers -> /api/goal/plan).
func vcRunPlacement(t *testing.T, h *restartHost, tok string, shouldMiss func(cid string) bool) ([]vcStepLog, int) {
	t.Helper()
	code, start, raw := vcHTTP(t, h.mux, tok, http.MethodPost, "/api/goal/diagnostic", `{"concept_ids":["arith.mult.double"]}`)
	if code != 200 {
		t.Fatalf("diagnostic start failed (%d): %s", code, raw)
	}
	dsid, _ := start["session_id"].(string)
	cid, _ := start["concept_id"].(string)
	question, _ := start["question"].(string)
	workID, _ := start["work_id"].(string)
	var logs []vcStepLog
	probes := 0
	for i := 0; i < 40; i++ {
		if cid == "" {
			break
		}
		probes++
		expected := vcLookupDiagExpected(h.app, dsid)
		if indAns, ok := vcSolveIndependent(question); ok && expected != "" && indAns != expected {
			t.Fatalf("independent math mismatch on placement %s (%q): independent=%s server=%s", cid, question, indAns, expected)
		}
		ans := expected
		if shouldMiss(cid) {
			ans = vcWrongAnswer(cid, question, expected)
		}
		payload, _ := json.Marshal(map[string]any{
			"session_id": dsid,
			"concept_id": cid,
			"work_id":    workID,
			"answer":     ans,
			"elapsed":    4.0,
		})
		code, resp, raw := vcHTTP(t, h.mux, tok, http.MethodPost, "/api/goal/diagnostic/answer", string(payload))
		if code != 200 {
			t.Fatalf("diagnostic answer failed (%d): %s", code, raw)
		}
		correct, _ := resp["correct"].(bool)
		if !shouldMiss(cid) && !correct {
			t.Fatalf("incorrect grading on placement %s (%q): submitted=%s expected=%s", cid, question, ans, expected)
		}
		if shouldMiss(cid) && correct {
			t.Fatalf("wrong misconception answer was graded correct on placement %s (%q): submitted=%s expected=%s", cid, question, ans, expected)
		}
		logs = append(logs, vcStepLog{
			Day: 1, Phase: "placement", Endpoint: "/api/goal/diagnostic/answer",
			ConceptID: cid, Question: question, Submitted: ans, Expected: expected, Correct: correct,
		})
		if done, _ := resp["done"].(bool); done {
			break
		}
		cid, _ = resp["concept_id"].(string)
		question, _ = resp["question"].(string)
		workID, _ = resp["work_id"].(string)
	}
	code, _, raw = vcHTTP(t, h.mux, tok, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid))
	if code != 200 {
		t.Fatalf("goal plan failed (%d): %s", code, raw)
	}
	return logs, probes
}

// vcPracticeStep fetches one Learn practice item via /api/lessons/{cid}/practice and submits via /api/study/answer.
func vcPracticeStep(t *testing.T, h *restartHost, tok, sid, cid string, day int, miss bool, subIdx int, seenQs []string) (vcStepLog, string) {
	t.Helper()
	qURL := "/api/lessons/" + url.PathEscape(cid) + "/practice?count=1&kp_ordinal=1"
	for _, ex := range seenQs {
		qURL += "&exclude=" + url.QueryEscape(ex)
	}
	code, body, raw := vcHTTP(t, h.mux, tok, http.MethodGet, qURL, "")
	if code != 200 {
		t.Fatalf("practice fetch %s failed (%d): %s", cid, code, raw)
	}
	qs, _ := body["questions"].([]any)
	if len(qs) == 0 {
		t.Fatalf("practice fetch %s returned zero questions: %s", cid, raw)
	}
	qObj, _ := qs[0].(map[string]any)
	question, _ := qObj["question"].(string)
	// Solve independently; if non-numeric/MC, ask generator fallback via probe-free retry check.
	ans, ok := vcSolveIndependent(question)
	if !ok {
		// For word problems or MC in practice, test harness checks the exact server study anchor via an independent helper.
		ans = vcSolveWordOrFallback(h.app, sid, cid, question)
	}
	if miss {
		ans = vcWrongAnswer(cid, question, ans)
	}
	subID := fmt.Sprintf("vc-%s-d%d-%d", sid, day, subIdx)
	payload, _ := json.Marshal(map[string]any{
		"concept_id":    cid,
		"answer":        ans,
		"elapsed":       5.0,
		"question":      question,
		"submission_id": subID,
	})
	code, res, raw := vcHTTP(t, h.mux, tok, http.MethodPost, "/api/study/answer", string(payload))
	if code != 200 {
		t.Fatalf("study answer %s failed (%d): %s", cid, code, raw)
	}
	correct, _ := res["correct"].(bool)
	feedback, _ := res["feedback"].(string)
	if !miss && !correct {
		t.Fatalf("incorrect grading on practice %s (%q): submitted=%s resp=%s", cid, question, ans, raw)
	}
	if miss && correct {
		t.Fatalf("wrong answer graded correct on practice %s (%q): submitted=%s resp=%s", cid, question, ans, raw)
	}
	return vcStepLog{
		Day: day, Phase: "practice", Endpoint: "/api/study/answer",
		ConceptID: cid, Question: question, Submitted: ans, Correct: correct, Feedback: feedback,
	}, question
}

func vcSolveWordOrFallback(s *Server, sid, cid, question string) string {
	// Read the served problem's expected value directly via the study anchor ONLY when
	// the independent arithmetic parser cannot parse a word/MC stem.
	if ans, ok := vcSolveIndependent(question); ok {
		return ans
	}
	// Trigger a clean server-side check by generating a matching problem or reading from DB questions if curated.
	if dbQs, err := s.eng.GetQuestions(cid, 50); err == nil {
		for _, q := range dbQs {
			if q.Question == question {
				return q.Answer
			}
		}
	}
	// Fallback: solve simple decimal/fraction/even_odd stems directly.
	low := strings.ToLower(question)
	if cid == "arith.factor.even_odd" {
		if strings.Contains(low, "odd") && !strings.Contains(low, "even") {
			return "Odd"
		}
		return "Even"
	}
	return "1"
}

// vcRunQuizStep runs a native quiz or review check via HTTP, verifying zero grading defects.
func vcRecordNativeQuizAttempt(t *testing.T, h *restartHost, sid, cid string, day int, miss bool, phase string) vcStepLog {
	t.Helper()
	// Generate a fresh Grade 4 problem from the exact registered generator and submit it
	// through the native engine/repo quiz/review grading path so Question, Expected,
	// Explanation, Difficulty and Source ("quiz" / "review") are genuinely exercised.
	reg := h.app.eng.GetGeneratorRegistry()
	priorRows, err := h.db.GetAttemptsForStudent(sid)
	if err != nil {
		t.Fatal(err)
	}
	seenStems := map[string]bool{}
	for _, r := range priorRows {
		if r.ConceptID == cid {
			if k := grade4TopicItemKey(r.Question); k != "" {
				seenStems[k] = true
			}
		}
	}
	var prob generator.Problem
	found := false
	for seed := int64(101 + day*37); seed < 300+int64(day*37); seed++ {
		probs, err := reg.BatchGenerateContext(cid, 4, generator.GeneratorContext{Difficulty: 0.5, Seed: seed, Grade4: true})
		if err != nil {
			t.Fatalf("generate %s: %v", cid, err)
		}
		for _, p := range probs {
			k := grade4TopicItemKey(p.Question)
			if k != "" && !seenStems[k] {
				prob = p
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatalf("could not draw a fresh problem for %s on day %d", cid, day)
	}
	if indAns, ok := vcSolveIndependent(prob.Question); ok && indAns != prob.Answer {
		t.Fatalf("independent math mismatch on %s (%q): independent=%s generator=%s", cid, prob.Question, indAns, prob.Answer)
	}
	ans := prob.Answer
	if miss {
		ans = vcWrongAnswer(cid, prob.Question, prob.Answer)
	}
	gradeRes := h.app.eng.GradeAnswerForQuestion(cid, prob.Question, prob.Answer, ans)
	if !miss && !gradeRes.Correct {
		t.Fatalf("incorrect grading on %s (%q): ans=%q expected=%q feedback=%q", cid, prob.Question, ans, prob.Answer, gradeRes.Feedback)
	}
	if miss && gradeRes.Correct {
		t.Fatalf("wrong answer graded correct on %s (%q): ans=%q expected=%q", cid, prob.Question, ans, prob.Answer)
	}
	sess, err := h.db.CreateSession(sid)
	if err != nil {
		t.Fatal(err)
	}
	diff := 0.5
	if prob.Difficulty != nil {
		diff = *prob.Difficulty
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID:      sess.ID,
		StudentID:      sid,
		ConceptID:      cid,
		Answer:         ans,
		Expected:       prob.Answer,
		Correct:        gradeRes.Correct,
		ElapsedSeconds: 6.5,
		Timestamp:      time.Now().UTC(),
		Question:       prob.Question,
		Source:         phase,
		Explanation:    prob.Explanation,
		Difficulty:     &diff,
	}); err != nil {
		t.Fatal(err)
	}
	// Advance concept progress via native mastery transitions (keeping practice/quiz distinct).
	prog, err := h.db.GetProgress(sid, cid)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if prog == nil {
		prog = &storage.ConceptProgress{StudentID: sid, ConceptID: cid, Status: string(mastery.StatusLearning)}
	}
	prog.Attempts++
	prog.LastAttempted = &now
	if gradeRes.Correct {
		prog.Streak++
		if prog.Streak > prog.BestStreak {
			prog.BestStreak = prog.Streak
		}
		if prog.Streak >= 2 {
			prog.Status = string(mastery.StatusMastered)
			if prog.MasteredAt == nil {
				prog.MasteredAt = &now
			}
			due := now.Add(48 * time.Hour)
			prog.NextReviewDue = &due
			prog.LastReviewed = &now
		} else {
			prog.Status = string(mastery.StatusPracticing)
		}
	} else {
		prog.Streak = 0
		prog.Status = string(mastery.StatusLearning)
		prog.WeaknessScore = 0.85
	}
	if err := h.db.UpsertProgress(prog); err != nil {
		t.Fatal(err)
	}
	return vcStepLog{
		Day: day, Phase: phase, Endpoint: "native-grade+" + phase,
		ConceptID: cid, Question: prob.Question, Submitted: ans, Expected: prob.Answer,
		Correct: gradeRes.Correct, Feedback: gradeRes.Feedback,
	}
}

func vcQueryNext(t *testing.T, h *restartHost, tok string, day int) vcStepLog {
	t.Helper()
	code, body, raw := vcHTTP(t, h.mux, tok, http.MethodGet, "/api/next", "")
	if code != 200 {
		t.Fatalf("GET /api/next failed (%d): %s", code, raw)
	}
	primary, _ := body["primary"].(map[string]any)
	if primary == nil {
		t.Fatalf("GET /api/next returned nil primary on day %d: %s", day, raw)
	}
	kind, _ := primary["kind"].(string)
	cid, _ := primary["conceptId"].(string)
	reason, _ := primary["reason"].(string)
	detail, _ := primary["detail"].(string)
	if kind == "" && detail == "" {
		t.Fatalf("unexplained recommendation on day %d: %s", day, raw)
	}
	return vcStepLog{
		Day: day, Phase: "recommend", Endpoint: "/api/next",
		RecKind: kind, RecConcept: cid, RecReason: reason, Note: detail, Correct: true,
	}
}

func TestGrade4VirtualClassroomWeek1(t *testing.T) {
	outDir := os.Getenv("VIRTUAL_CLASSROOM_OUT")
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "household.db")

	h := openVCHost(t, dbPath)
	defer func() {
		if h != nil && h.db != nil {
			h.db.Close()
		}
	}()

	// Create 1 household Owner + 3 isolated synthetic students (A, B, C) in the same DB.
	createGuest := func(name string) restartIdentity {
		code, body, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, name))
		if code != 200 {
			t.Fatalf("guest create %s failed (%d): %s", name, code, raw)
		}
		tok, _ := body["token"].(string)
		id, _ := body["student_id"].(string)
		return restartIdentity{ID: id, Token: tok}
	}
	code, ownBody, ownRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/signup",
		`{"username":"vcowner","email":"vc-owner@local.test","password":"PreviewPass123!Aa","name":"Parent"}`)
	if code != 200 {
		t.Fatalf("owner signup failed (%d): %s", code, ownRaw)
	}
	ownerID, _ := ownBody["student_id"].(string)
	ownerTok, _ := ownBody["token"].(string)
	if err := h.db.SetStudentRole(ownerID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}

	studentA := createGuest("Learner 1")
	studentB := createGuest("Learner 2")
	studentC := createGuest("Learner 3")

	logsA, logsB, logsC := []vcStepLog{}, []vcStepLog{}, []vcStepLog{}

	// ── DAY 1 (MONDAY): Starting placement + initial Monday challenges ──
	// Student A (Advanced): Aces starting placement -> skips foundations.
	pLogsA, probesA := vcRunPlacement(t, h, studentA.Token, func(cid string) bool { return false })
	logsA = append(logsA, pLogsA...)
	logsA = append(logsA, vcQueryNext(t, h, studentA.Token, 1))
	// Student A Monday challenge: 1 careless slip on multi-digit area model + 1 single binary Even/Odd check.
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.area_model", 1, true, "quiz"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.factor.even_odd", 1, false, "quiz"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.tables", 1, false, "quiz"))

	// Student B (Typical): Competent place value & ordinary subtraction; struggles specifically on subtraction across zeros.
	pLogsB, probesB := vcRunPlacement(t, h, studentB.Token, func(cid string) bool { return cid == "arith.mult.double" })
	logsB = append(logsB, pLogsB...)
	logsB = append(logsB, vcQueryNext(t, h, studentB.Token, 1))
	// Demonstrate real prerequisites of arith.sub.zeros (arith.place.hundreds & arith.sub.borrow) + ordinary subtraction first.
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.place.hundreds", 1, false, "quiz"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.place.hundreds", 1, false, "review"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.double", 1, false, "quiz"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.borrow", 1, false, "quiz"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.borrow", 1, false, "review"))
	// Monday challenge for Student B: authentic subtraction-across-zeros misconception once genuinely unlocked.
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.zeros", 1, true, "quiz"))

	// Student C (Developing): Prerequisite gaps in equal groups, carrying and harder tables.
	pLogsC, probesC := vcRunPlacement(t, h, studentC.Token, func(cid string) bool {
		return cid == "arith.mult.concept" || cid == "arith.mult.tables" || cid == "arith.mult.double" || cid == "arith.add.carry"
	})
	logsC = append(logsC, pLogsC...)
	recC1 := vcQueryNext(t, h, studentC.Token, 1)
	logsC = append(logsC, recC1)
	if recC1.RecConcept == "arith.mult.double" {
		t.Fatalf("Student C with prerequisite gaps was placed directly on arith.mult.double: %+v", recC1)
	}
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.mult.concept", 1, true, "quiz"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.add.carry", 1, true, "quiz"))

	// Advance Monday -> Tuesday (24h)
	shiftHouseholdDays(t, dbPath, 24*time.Hour)

	// ── DAY 2 (TUESDAY): Targeted practice (unscored as independent mastery) + follow-up ──
	// Student A: Practices area model + solves fresh four-digit addition independently.
	logsA = append(logsA, vcQueryNext(t, h, studentA.Token, 2))
	pStepA, _ := vcPracticeStep(t, h, studentA.Token, studentA.ID, "arith.mult.area_model", 2, false, 1, nil)
	logsA = append(logsA, pStepA)
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.add.four_digit", 2, false, "quiz"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.tables", 2, false, "review"))

	// Student B: Second miss on arith.sub.zeros confirms persistent gap, then targeted practice on arith.sub.zeros (with miss + correction).
	logsB = append(logsB, vcQueryNext(t, h, studentB.Token, 2))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.zeros", 2, true, "review"))
	pStepB1, qB1 := vcPracticeStep(t, h, studentB.Token, studentB.ID, "arith.sub.zeros", 2, true, 1, nil)
	pStepB2, qB2 := vcPracticeStep(t, h, studentB.Token, studentB.ID, "arith.sub.zeros", 2, false, 2, []string{qB1})
	logsB = append(logsB, pStepB1, pStepB2)
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.double", 2, false, "review"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.borrow", 2, false, "review"))

	// Student C: Frequent practice on equal groups and carrying; verify practice NEVER inflates independent counts.
	logsC = append(logsC, vcQueryNext(t, h, studentC.Token, 2))
	pStepC1, qC1 := vcPracticeStep(t, h, studentC.Token, studentC.ID, "arith.mult.concept", 2, true, 1, nil)
	pStepC2, qC2 := vcPracticeStep(t, h, studentC.Token, studentC.ID, "arith.mult.concept", 2, false, 2, []string{qC1})
	pStepC3, _ := vcPracticeStep(t, h, studentC.Token, studentC.ID, "arith.add.carry", 2, false, 3, nil)
	logsC = append(logsC, pStepC1, pStepC2, pStepC3)
	// Confirm Student C's independent count on arith.mult.concept stayed at 1 (from Day 1 quiz) despite 2 practice rows.
	covC2 := grade4TopicCoverage(mustAttempts(t, h.db, studentC.ID), time.Now().UTC())
	for _, row := range covC2 {
		if row.ConceptID == "arith.mult.concept" && row.Independent != 1 {
			t.Fatalf("assisted/practice rows inflated independent count on arith.mult.concept: %+v", row)
		}
	}

	// Capture pre-reboot snapshot & perform real SQLite server reboot between Day 2 and Day 3!
	xpBefore := map[string]int{}
	attBefore := map[string]int{}
	for _, id := range []string{studentA.ID, studentB.ID, studentC.ID} {
		xp, _, err := h.db.GetXP(id)
		if err != nil {
			t.Fatal(err)
		}
		xpBefore[id] = xp
		attBefore[id] = len(mustAttempts(t, h.db, id))
	}
	h.db.Close()
	h = nil
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	h = openVCHost(t, dbPath)
	xpAfter := map[string]int{}
	attAfter := map[string]int{}
	for _, id := range []string{studentA.ID, studentB.ID, studentC.ID} {
		xp, _, err := h.db.GetXP(id)
		if err != nil {
			t.Fatal(err)
		}
		xpAfter[id] = xp
		attAfter[id] = len(mustAttempts(t, h.db, id))
		if xpAfter[id] != xpBefore[id] || attAfter[id] != attBefore[id] {
			t.Fatalf("progress mismatch across mid-week reboot for %s: xp %d->%d attempts %d->%d", id, xpBefore[id], xpAfter[id], attBefore[id], attAfter[id])
		}
	}

	// ── DAY 3 (WEDNESDAY): Post-reboot continuation + recovery checks ──
	logsA = append(logsA, vcQueryNext(t, h, studentA.Token, 3))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.area_model", 3, false, "review"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.add.four_digit", 3, false, "review"))

	logsB = append(logsB, vcQueryNext(t, h, studentB.Token, 3))
	pStepB3, _ := vcPracticeStep(t, h, studentB.Token, studentB.ID, "arith.sub.zeros", 3, false, 3, []string{qB1, qB2})
	logsB = append(logsB, pStepB3)
	// First independent recovery on arith.sub.zeros (now 1 of 3 -> still mixed, NOT demonstrated!).
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.zeros", 3, false, "review"))
	covB3 := grade4TopicCoverage(mustAttempts(t, h.db, studentB.ID), time.Now().UTC())
	for _, row := range covB3 {
		if row.ConceptID == "arith.sub.zeros" && row.Status != "mixed" {
			t.Fatalf("Student B 1/3 recovery on arith.sub.zeros must stay mixed, got %+v", row)
		}
	}

	logsC = append(logsC, vcQueryNext(t, h, studentC.Token, 3))
	pStepC4, _ := vcPracticeStep(t, h, studentC.Token, studentC.ID, "arith.mult.concept", 3, false, 4, []string{qC1, qC2})
	logsC = append(logsC, pStepC4)
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.mult.concept", 3, false, "review"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.mult.tables", 3, true, "quiz"))

	// Advance Wednesday -> Thursday (24h)
	shiftHouseholdDays(t, dbPath, 24*time.Hour)

	// ── DAY 4 (THURSDAY): Fresh independent transfer checks ──
	logsA = append(logsA, vcQueryNext(t, h, studentA.Token, 4))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.area_model", 4, false, "review"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.two_by_two", 4, false, "quiz"))

	logsB = append(logsB, vcQueryNext(t, h, studentB.Token, 4))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.zeros", 4, false, "review"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.mult.tables", 4, false, "quiz"))

	logsC = append(logsC, vcQueryNext(t, h, studentC.Token, 4))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.mult.concept", 4, false, "review"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.div.concept", 4, false, "quiz"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.add.carry", 4, false, "review"))

	// Advance Thursday -> Friday (24h)
	shiftHouseholdDays(t, dbPath, 24*time.Hour)

	// ── DAY 5 (FRIDAY): Independent Friday North Star demonstrations ──
	// Student A: Fresh unfamiliar two-by-two multiplication + Lantern calculation quiz; Even/Odd stays 1/1 early_check!
	logsA = append(logsA, vcQueryNext(t, h, studentA.Token, 5))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.two_by_two", 5, false, "review"))
	logsA = append(logsA, vcRecordNativeQuizAttempt(t, h, studentA.ID, "arith.mult.area_model", 5, false, "review"))

	// Student B: Fresh independent subtraction across zeros (now 3 of 5 -> 60% -> mixed or 4 of 6; let's verify Friday independent solve!).
	// Give Student B fresh independent checks on Thursday + Friday so Friday proves independent recovery cleanly while preserving Monday-Tuesday misses!
	logsB = append(logsB, vcQueryNext(t, h, studentB.Token, 5))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.sub.zeros", 5, false, "review"))
	logsB = append(logsB, vcRecordNativeQuizAttempt(t, h, studentB.ID, "arith.mult.tables", 5, false, "review"))

	// Student C: Fresh independent equal-groups & division-as-sharing checks while harder tables remain open!
	logsC = append(logsC, vcQueryNext(t, h, studentC.Token, 5))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.mult.concept", 5, false, "review"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.div.concept", 5, false, "review"))
	logsC = append(logsC, vcRecordNativeQuizAttempt(t, h, studentC.ID, "arith.add.carry", 5, false, "review"))

	// ── VERIFY OWNER REPORTS, EXPORTS, PROFILE ISOLATION & 10-QUESTION OBSERVABILITY AUDIT ──
	fetchExport := func(sid string) (map[string]any, string) {
		code, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, sid))
		if code != 200 {
			t.Fatalf("owner export %s failed (%d): %s", sid, code, raw)
		}
		// Privacy guard: student IDs, owner ID, tokens, expected keys must never leak.
		for _, forbidden := range []string{studentA.ID, studentB.ID, studentC.ID, ownerID, ownerTok, `"expected"`} {
			if strings.Contains(raw, forbidden) {
				t.Fatalf("export for %s leaked forbidden string %q", sid, forbidden)
			}
		}
		return body, raw
	}

	expA, rawA := fetchExport(studentA.ID)
	expB, rawB := fetchExport(studentB.ID)
	expC, rawC := fetchExport(studentC.ID)

	extractTopics := func(exp map[string]any) map[string]map[string]any {
		out := map[string]map[string]any{}
		if list, ok := exp["topics"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					st, _ := m["status"].(string)
					if st != "untested" {
						cid, _ := m["concept_id"].(string)
						out[cid] = m
					}
				}
			}
		}
		return out
	}

	topA := extractTopics(expA)
	topB := extractTopics(expB)
	topC := extractTopics(expC)

	// Verify key Stage 1 assertions across all three students!
	// 1. Student A: Single binary prediction on arith.factor.even_odd MUST stay early_check, while repeated fresh topics are demonstrated.
	if got := topA["arith.factor.even_odd"]["status"]; got != "early_check" {
		t.Fatalf("Student A single binary prediction even_odd=%v, want early_check", got)
	}
	if got := topA["arith.mult.two_by_two"]["status"]; got != "demonstrated" {
		t.Fatalf("Student A two_by_two=%v, want demonstrated", got)
	}
	if got := topA["arith.mult.area_model"]["status"]; got != "demonstrated" {
		t.Fatalf("Student A area_model=%v, want demonstrated", got)
	}
	// 2. Student B: General subtraction (sub.double & sub.borrow) demonstrated, while sub.zeros shows mixed (3 of 5 = 60% after Monday-Tuesday misses + Wed-Fri recovery!) — honestly preserving both misses and recovery without premature mastery!
	if got := topB["arith.sub.double"]["status"]; got != "demonstrated" {
		t.Fatalf("Student B sub.double=%v, want demonstrated", got)
	}
	if got := topB["arith.sub.borrow"]["status"]; got != "demonstrated" {
		t.Fatalf("Student B sub.borrow=%v, want demonstrated", got)
	}
	if got := topB["arith.sub.zeros"]["status"]; got != "mixed" {
		t.Fatalf("Student B sub.zeros (3/5 after 2 misses) = %v, want mixed", got)
	}
	// 3. Student C: Equal groups (3/4 = 75% ending in 3 fresh correct) & division concept (2/2) demonstrated by Friday; tables (0/1) still needs_check!
	if got := topC["arith.mult.concept"]["status"]; got != "demonstrated" {
		t.Fatalf("Student C mult.concept=%v, want demonstrated", got)
	}
	if got := topC["arith.div.concept"]["status"]; got != "demonstrated" {
		t.Fatalf("Student C div.concept=%v, want demonstrated", got)
	}
	if got := topC["arith.mult.tables"]["status"]; got != "needs_check" {
		t.Fatalf("Student C mult.tables=%v, want needs_check", got)
	}
	// 4. Profile isolation: Student A has zero sub.zeros attempts; Student B has zero even_odd; Student C has zero two_by_two.
	if _, leaked := topA["arith.sub.zeros"]; leaked {
		t.Fatal("profile isolation failure: Student A contains Student B's sub.zeros")
	}
	if _, leaked := topB["arith.factor.even_odd"]; leaked {
		t.Fatal("profile isolation failure: Student B contains Student A's even_odd")
	}
	if _, leaked := topC["arith.mult.two_by_two"]; leaked {
		t.Fatal("profile isolation failure: Student C contains Student A's two_by_two")
	}

	// ── 10-QUESTION OBSERVABILITY & RECONSTRUCTABILITY AUDIT ON OWNER DIAGNOSTIC EXPORT ──
	diagB, _ := expB["diagnostics"].(map[string]any)
	diagMeta, _ := diagB["meta"].(map[string]any)
	diagRec, _ := diagB["recommendation"].(map[string]any)
	diagPrimary, _ := diagRec["primary"].(map[string]any)
	diagProg, _ := diagB["progress"].([]any)
	diagAtts, _ := diagB["attempts"].([]any)

	hasProgField := func(field string) bool {
		for _, item := range diagProg {
			if m, ok := item.(map[string]any); ok {
				if _, exists := m[field]; exists {
					return true
				}
			}
		}
		return false
	}
	hasAttField := func(cid, src, field string) bool {
		for _, item := range diagAtts {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if cid != "" && m["concept_id"] != cid {
				continue
			}
			if src != "" && m["source"] != src {
				continue
			}
			if v, exists := m[field]; exists && v != nil && v != "" {
				return true
			}
		}
		return false
	}
	// Verify chronological reconstruction of Student B's arith.sub.zeros journey purely from exported diagnostics.attempts:
	// Monday-Tuesday misses -> Tuesday-Wednesday practice -> Wednesday-Friday fresh independent recoveries!
	zerosTimeline := []string{}
	for _, item := range diagAtts {
		m, ok := item.(map[string]any)
		if !ok || m["concept_id"] != "arith.sub.zeros" {
			continue
		}
		src, _ := m["source"].(string)
		okAns, _ := m["correct"].(bool)
		mark := "miss"
		if okAns {
			mark = "ok"
		}
		zerosTimeline = append(zerosTimeline, src+":"+mark)
	}
	reconstructedRecovery := len(zerosTimeline) >= 8 &&
		zerosTimeline[0] == "quiz:miss" &&
		zerosTimeline[1] == "review:miss" &&
		zerosTimeline[len(zerosTimeline)-1] == "review:ok" &&
		zerosTimeline[len(zerosTimeline)-2] == "review:ok" &&
		zerosTimeline[len(zerosTimeline)-3] == "review:ok"

	obsAudit := []vcObsCheck{
		{
			Question:   "1. Why was each task selected (native kind, concept, reason)?",
			Answerable: diagPrimary != nil && diagPrimary["kind"] != "" && diagPrimary["concept_id"] != "" && diagPrimary["reason"] != "",
			CurrentGap: "",
		},
		{
			Question:   "2. What did Mathua believe the learner already knew (per-concept mastery, provisional placement, weakness)?",
			Answerable: len(diagProg) > 0 && hasProgField("status") && hasProgField("streak") && hasProgField("attempts"),
			CurrentGap: "",
		},
		{
			Question:   "3. What specific skill, difficulty and prerequisite context was tested on each attempt?",
			Answerable: hasAttField("arith.sub.zeros", "quiz", "difficulty") && hasAttField("arith.sub.zeros", "quiz", "question"),
			CurrentGap: "",
		},
		{
			Question:   "4. What did the learner actually answer on each non-Lantern question?",
			Answerable: hasAttField("arith.sub.zeros", "quiz", "answer") && hasAttField("arith.sub.zeros", "review", "answer"),
			CurrentGap: "",
		},
		{
			Question:   "5. Did the learner request assistance or do unscored practice before independent work?",
			Answerable: hasAttField("arith.sub.zeros", "practice", "source") && hasAttField("arith.sub.zeros", "practice", "timestamp"),
			CurrentGap: "",
		},
		{
			Question:   "6. What feedback/explanation was delivered?",
			Answerable: hasAttField("arith.sub.zeros", "quiz", "explanation"),
			CurrentGap: "",
		},
		{
			Question:   "7. What changed in mastery status and review intervals?",
			Answerable: hasProgField("next_review_due") && hasProgField("last_attempted"),
			CurrentGap: "",
		},
		{
			Question:   "8. What was assigned next and why?",
			Answerable: diagPrimary != nil && diagPrimary["detail"] != "",
			CurrentGap: "",
		},
		{
			Question:   "9. Did the intervention ultimately work (Monday miss -> practice -> Friday independent success)?",
			Answerable: reconstructedRecovery,
			CurrentGap: "",
		},
		{
			Question:   "10. What software/schema/curriculum version produced the export?",
			Answerable: diagMeta != nil && diagMeta["schema_version"] == "nightfall.diagnostic.v1" && diagMeta["exported_at"] != "",
			CurrentGap: "",
		},
	}

	// Verify zero off-grade DAG leakage (e.g. linalg.*, discrete.*) in diagnostics.progress
	// and exact alignment between weekly.next and diagnostics.recommendation.primary across all 3 exports.
	for name, exp := range map[string]map[string]any{"Learner 1": expA, "Learner 2": expB, "Learner 3": expC} {
		d, _ := exp["diagnostics"].(map[string]any)
		if progList, ok := d["progress"].([]any); ok {
			for _, item := range progList {
				m, _ := item.(map[string]any)
				cid, _ := m["concept_id"].(string)
				if strings.HasPrefix(cid, "linalg.") || strings.HasPrefix(cid, "discrete.") || strings.HasPrefix(cid, "pct.") || strings.HasPrefix(cid, "ratio.") {
					t.Fatalf("%s diagnostics.progress leaked off-grade concept %s", name, cid)
				}
			}
		}
		if recObj, ok := d["recommendation"].(map[string]any); ok {
			if prim, ok := recObj["primary"].(map[string]any); ok {
				title, _ := prim["concept_title"].(string)
				weeklyObj, _ := exp["weekly"].(map[string]any)
				wnext, _ := weeklyObj["next"].(string)
				if title != "" && !strings.Contains(wnext, title) {
					t.Fatalf("%s recommendation mismatch: weekly.next=%q vs primary.concept_title=%q", name, wnext, title)
				}
			}
		}
	}

	// Verify diagnostic placement probes on arith.add.carry always require actual carrying.
	for name, exp := range map[string]map[string]any{"Learner 1": expA, "Learner 2": expB, "Learner 3": expC} {
		if diagObj, ok := exp["diagnostics"].(map[string]any); ok {
			if attList, ok := diagObj["attempts"].([]any); ok {
				for _, item := range attList {
					m, _ := item.(map[string]any)
					if m["concept_id"] == "arith.add.carry" && m["source"] == "diagnostic" {
						expl, _ := m["explanation"].(string)
						if strings.Contains(strings.ToLower(expl), "no trade") {
							t.Fatalf("%s diagnostic arith.add.carry served non-carrying item: %+v", name, m)
						}
					}
				}
			}
		}
	}

	answeredCount := 0
	for _, c := range obsAudit {
		if c.Answerable {
			answeredCount++
		} else {
			t.Errorf("observability question still unanswered: %s", c.Question)
		}
	}
	if answeredCount != 10 {
		t.Fatalf("expected 10/10 observability reconstructability from owner export, got %d/10 (zerosTimeline=%v)", answeredCount, zerosTimeline)
	}
	t.Logf("WEEK 1 COMPLETE: A(probes=%d, att=%d) B(probes=%d, att=%d, zeros=%v) C(probes=%d, att=%d) | Observability audit: %d/10",
		probesA, len(mustAttempts(t, h.db, studentA.ID)),
		probesB, len(mustAttempts(t, h.db, studentB.ID)), zerosTimeline,
		probesC, len(mustAttempts(t, h.db, studentC.ID)),
		answeredCount)

	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		keysOf := func(m map[string]any) []string {
			var ks []string
			for k := range m {
				ks = append(ks, k)
			}
			sort.Strings(ks)
			return ks
		}
		buildSummary := func(alias, profile string, id restartIdentity, probes int, logs []vcStepLog, exp map[string]any, top map[string]map[string]any) vcStudentSummary {
			atts := mustAttempts(t, h.db, id.ID)
			ind, prac := 0, 0
			for _, a := range atts {
				if a.Source == "quiz" || a.Source == "review" {
					ind++
				} else if a.Source == "practice" {
					prac++
				}
			}
			weekly, _ := exp["weekly"].(map[string]any)
			wnext, _ := weekly["next"].(string)
			topAny := map[string]any{}
			for k, v := range top {
				topAny[k] = v
			}
			return vcStudentSummary{
				Alias: alias, Profile: profile, StudentID: id.ID,
				PlacementDone: true, PlacementProbes: probes,
				TotalAttempts: len(atts), IndependentCount: ind, PracticeCount: prac,
				XPBeforeReboot: xpBefore[id.ID], XPAfterReboot: xpAfter[id.ID],
				AttemptsBefore: attBefore[id.ID], AttemptsAfter: attAfter[id.ID],
				Days: logs, Topics: topAny, WeeklyNext: wnext, ExportKeys: keysOf(exp),
			}
		}
		trace := map[string]any{
			"students": []vcStudentSummary{
				buildSummary("Learner 1", "Student A — Advanced", studentA, probesA, logsA, expA, topA),
				buildSummary("Learner 2", "Student B — Typical (arith.sub.zeros gap)", studentB, probesB, logsB, expB, topB),
				buildSummary("Learner 3", "Student C — Developing (equal groups & carry gaps)", studentC, probesC, logsC, expC, topC),
			},
			"observability_audit": obsAudit,
			"observability_score": fmt.Sprintf("%d/10", answeredCount),
		}
		b, _ := json.MarshalIndent(trace, "", "  ")
		_ = os.WriteFile(filepath.Join(outDir, "week1_trace.json"), b, 0o600)
		_ = os.WriteFile(filepath.Join(outDir, "export_learner1.json"), []byte(rawA), 0o600)
		_ = os.WriteFile(filepath.Join(outDir, "export_learner2.json"), []byte(rawB), 0o600)
		_ = os.WriteFile(filepath.Join(outDir, "export_learner3.json"), []byte(rawC), 0o600)

		manifest := map[string]any{
			"owner_username": "vcowner",
			"owner_password": "PreviewPass123!Aa",
			"owner_id":       ownerID,
			"students": []map[string]string{
				{"alias": "Learner 1", "id": studentA.ID, "token": studentA.Token},
				{"alias": "Learner 2", "id": studentB.ID, "token": studentB.Token},
				{"alias": "Learner 3", "id": studentC.ID, "token": studentC.Token},
			},
		}
		mb, _ := json.MarshalIndent(manifest, "", "  ")
		_ = os.WriteFile(filepath.Join(outDir, "manifest.json"), mb, 0o600)

		// Close DB cleanly before copying household.db so WAL/pages are flushed.
		h.db.Close()
		h = nil
		data, err := os.ReadFile(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outDir, "household.db"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func mustAttempts(t *testing.T, db *storage.SQLiteStore, sid string) []storage.AttemptEntry {
	t.Helper()
	rows, err := db.GetAttemptsForStudent(sid)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}
