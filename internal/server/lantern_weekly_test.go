package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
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
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Check report copy only. Never rewrite a learner's own submitted words.
func checkLearnerCopy(t *testing.T, copy ...string) {
	t.Helper()
	gendered := regexp.MustCompile(`(?i)\b(she|her|hers|he|him|his|girl|boy|daughter|son)\b`)
	for _, text := range copy {
		if gendered.MatchString(text) {
			t.Errorf("report addresses the learner by gender: %q", text)
		}
	}
}

func TestGrade4WeeklySavedWording(t *testing.T) {
	for _, task := range []quiz.ProductTask{
		{Origin: 9, Reason: "She answered without help."},
		{AfterClue: true, Reason: "She used a clue."},
	} {
		before := task.Reason
		reason := task.ReportReason()
		checkLearnerCopy(t, reason)
		if reason == "" || task.Reason != before {
			t.Fatal("missing explanation or changed saved wording")
		}
	}
}

func TestGrade4WeeklyPracticeRecoveryGuidance(t *testing.T) {
	now := time.Now().UTC()
	var rows []storage.AttemptEntry
	for i, q := range []string{"Compare 2,410 and 2,140", "Compare 2,068 and 851", "Compare 453 and 352", "Compare 217 and 352", "Compare 638 and 543"} {
		rows = append(rows, storage.AttemptEntry{ID: int64(i + 1), ConceptID: "arith.compare.whole", Source: "practice", Question: q, Correct: i == 4, Timestamp: now.Add(time.Duration(i-5) * time.Minute)})
		topics := grade4TopicCoverage(rows, now)
		_, course, stance := (&Server{}).buildGrade4Insights("", rows, nil, &weeklyEvidence{}, nil, nil, nil, topics, now)
		want := "hands_off"
		if i == 3 {
			want = "home_check"
		}
		if stance.Mode != want || course.Independent != 0 || strings.Contains(stance.Reason, "No unresolved") ||
			strings.Contains(stance.Reason, "different practice questions") != (i == 1 || i == 2) {
			t.Fatalf("after practice item %d: %+v, course %+v", i+1, stance, course)
		}
	}
}

func TestGrade4WeeklyBoundaries(t *testing.T) {
	now := time.Date(2026, time.March, 15, 13, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	learned := storage.AttemptEntry{ID: 1, ConceptID: productID, Source: "quiz", Question: "6 × 25 = ?", Answer: "150", Correct: true, Timestamp: now.Add(-8 * day)}
	check := storage.AttemptEntry{ID: 2, ConceptID: productID, Source: "review", SessionID: "week", Question: "6 × 27 = ?", Answer: "162", Correct: true, Timestamp: now.Add(-day)}
	x := lanternExposure{Question: check.Question, ReviewSession: "week", ServedAt: check.Timestamp.Add(-time.Minute).UnixNano()}
	history := []storage.AttemptEntry{check, learned}
	t.Run("first and later quiz do not count as a delayed review", func(t *testing.T) {
		later := check
		later.Source = "quiz"
		later.Question = `\(27 \times 6 = ?\)`
		got := summarizeLantern([]storage.AttemptEntry{learned, later}, nil, now)
		if got.WindowStart != "2026-03-08T13:00:00Z" || got.AsOf != "2026-03-15T13:00:00Z" {
			t.Errorf("report window disagrees with count boundaries: %+v", got)
		}
		if got.Retention.Summary != "A delayed retention check is still pending." {
			t.Errorf("misleading status %q", got.Retention.Summary)
		}
		if got.Example == nil || got.Example.Question != "What is 27 × 6?" {
			t.Errorf("changed question order %+v", got.Example)
		}
	})
	for _, tc := range []struct {
		name  string
		seen  []lanternExposure
		state string
		count int
	}{
		{"fresh", []lanternExposure{x}, "retained", 1},
		{"missing provenance", nil, "waiting", 0},
		{"repeat reversed factors", []lanternExposure{{Question: "27 × 6 = ?"}, x}, "waiting", 0},
		{"later re-exposure", []lanternExposure{x, {Question: "27 × 6 = ?"}}, "retained", 1},
		{"help", []lanternExposure{{Question: x.Question, ReviewSession: x.ReviewSession, Clue: &quiz.LanternDraft{}}}, "waiting", 0},
		{"reported", []lanternExposure{{Question: x.Question, ReviewSession: x.ReviewSession, Reported: true}}, "waiting", 0},
		{"corrected", []lanternExposure{{Question: x.Question, ReviewSession: x.ReviewSession, Correction: "162"}}, "waiting", 0},
		{"wrong session", []lanternExposure{{Question: x.Question, ReviewSession: "other"}}, "waiting", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := summarizeLantern(history, tc.seen, now)
			_, course, _ := (&Server{}).buildGrade4Insights("", history, nil, &got, nil, nil, nil, nil, now)
			if course.Independent != got.Independent || course.Correct != got.Correct {
				t.Errorf("course %d/%d disagrees with Lantern %d/%d", course.Correct, course.Independent, got.Correct, got.Independent)
			}
			checkLearnerCopy(t, got.Retention.Summary, got.Ask, got.Offline)
			if got.Retention.State != tc.state || got.Independent != tc.count || got.Correct != tc.count || got.Method != "" {
				t.Fatal(got)
			}
		})
	}
	miss := check
	miss.ID, miss.SessionID, miss.Question, miss.Answer, miss.Timestamp, miss.Correct = 3, "late", "6 × 28 = ?", "148", now, false
	report := summarizeLantern(append(history, miss), []lanternExposure{x, {ReviewSession: miss.SessionID, Question: miss.Question}}, now)
	checkLearnerCopy(t, report.Retention.Summary)
	if report.Retention.State != "needs_check" || report.Retention.Latest.First != "148" || report.Independent != 2 || report.Correct != 1 {
		t.Fatal(report)
	}
	// A corrected quiz and help have different denominators. A draft is
	// never an answer, and a future row is outside the reporting window.
	miss.Source = "quiz"
	future := check
	future.Source, future.Timestamp = "quiz", now.Add(time.Hour)
	report = summarizeLantern([]storage.AttemptEntry{miss, learned, future}, []lanternExposure{
		{Question: miss.Question, Correction: "168", CorrectedAt: now.UnixNano()},
		{Question: "3 × 25 = ?", Clue: &quiz.LanternDraft{Answer: "00"}, HelpedAt: now.Add(-7 * day).UnixNano()},
		{Question: "3 × 27 = ?", Clue: &quiz.LanternDraft{}, HelpedAt: now.Add(-7*day - time.Second).UnixNano()},
	}, now)
	if report.Example == nil || report.Example.First != "148" || report.Example.Correction != "168" || report.Independent != 1 || report.Correct != 0 || report.Helped != 1 || report.Corrections != 1 {
		t.Fatal(report)
	}
}

func TestGrade4WeeklyWindowMembership(t *testing.T) {
	now := time.Date(2026, time.December, 13, 14, 17, 0, 175, time.UTC)
	cutoff := now.Add(-7 * 24 * time.Hour)
	quizRow := storage.AttemptEntry{ID: 1, ConceptID: productConcept, Source: "quiz", Question: "6 × 25 = ?", Answer: "150", Correct: true}
	miss := storage.AttemptEntry{ID: 2, ConceptID: productConcept, Source: "review", SessionID: "a", Question: "6 × 27 = ?", Answer: "127", Timestamp: now}
	first := lanternExposure{ReviewSession: "a", Question: miss.Question, ServedAt: now.Add(-time.Minute).UnixNano()}
	for _, tc := range []struct {
		name     string
		at       time.Time
		included bool
		count    int
	}{
		{"same printed date before cutoff", cutoff.Add(-time.Nanosecond), false, 1},
		{"exact cutoff", cutoff, true, 2},
		{"same printed date after cutoff", cutoff.Add(time.Nanosecond), true, 2},
		{"early review", now.Add(-48 * time.Hour), true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			quizRow.Timestamp = tc.at
			rows := []storage.AttemptEntry{miss, quizRow}
			weekly := summarizeLantern(rows, []lanternExposure{first}, now)
			_, course, _ := (&Server{}).buildGrade4Insights("", rows, nil, &weekly, nil, nil, nil, nil, now)
			if course.Independent != tc.count || course.Correct != tc.count-1 {
				t.Errorf("course window %d/%d, want %d/%d", course.Correct, course.Independent, tc.count-1, tc.count)
			}
			if weekly.WindowStart != cutoff.Format(time.RFC3339Nano) || weekly.AsOf != now.Format(time.RFC3339Nano) {
				t.Error("timestamp precision changed at the report boundary")
			}
			if weekly.Independent != tc.count || weekly.Correct != tc.count-1 || weekly.Retention.State != "needs_check" {
				t.Fatalf("independent evidence changed: %+v", weekly)
			}
			// The parent receives the saved count membership. The displayed date
			// alone cannot establish which side of the cutoff an answer fell on.
			wire, err := json.Marshal(weekly)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Quiz map[string]bool `json:"quiz_in_window"`
			}
			if err := json.Unmarshal(wire, &got); err != nil {
				t.Fatal(err)
			}
			if included, ok := got.Quiz["calculation"]; !ok || included != tc.included || len(got.Quiz) != 1 {
				t.Errorf("quiz count membership missing or inaccurate: %s", wire)
			}
		})
	}
	// Two misses and an independent recovery. The previous two examples
	// only show part of the full review history.
	second := miss
	second.ID, second.SessionID, second.Question, second.Answer = 3, "b", "6 × 28 = ?", "128"
	last := miss
	last.ID, last.SessionID, last.Question, last.Answer, last.Correct = 4, "c", "6 × 29 = ?", "174", true
	quizRow.Timestamp = cutoff.Add(-time.Hour)
	seen := []lanternExposure{first, {ReviewSession: "b", Question: second.Question}, {ReviewSession: "c", Question: last.Question}}
	history := []storage.AttemptEntry{last, second, quizRow, miss}
	for _, tc := range []struct {
		asOf  time.Time
		count int
	}{{now, 3}, {now.Add(8 * 24 * time.Hour), 0}} {
		w := summarizeLantern(history, seen, tc.asOf)
		if w.Independent != tc.count || w.Retention.State != "waiting" || w.Retention.Previous.First != "128" || w.Retention.Latest.First != "174" {
			t.Fatalf("recovery erased or mislabeled: %+v", w)
		}
		b, err := json.Marshal(w.Retention)
		if err != nil {
			t.Fatal(err)
		}
		var counts map[string]any
		if err := json.Unmarshal(b, &counts); err != nil {
			t.Fatal(err)
		}
		if counts["checks"] != float64(3) || counts["in_window"] != float64(tc.count) {
			t.Errorf("review counts differ from the eligible history: %s", b)
		}
	}
}

func TestGrade4ReportClockRollback(t *testing.T) {
	h, restart := durableFixture(t, true)
	u := h.profile(t, true)
	session, err := h.app.repo.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	rows := []storage.AttemptEntry{
		{Question: "6 × 25 = ?", Answer: "120", Expected: "150", Timestamp: now.Add(-time.Hour)},
		{Question: "There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?", Answer: "split,5 × 20: 100,5 × 6: 30", Correct: true, Timestamp: now.Add(-time.Minute)},
		{Question: "6 × 27 = ?", Answer: "162", Expected: "162", Correct: true, Timestamp: now.Add(time.Hour)},
	}
	for _, a := range rows {
		a.StudentID, a.ConceptID, a.SessionID, a.Source = u.ID, productConcept, session.ID, "quiz"
		if _, err := h.app.repo.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	h = restart()
	report, err := h.app.familyRecord(u.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	notes := report["dimensions"].([]lanternDimensionNote)
	week := report["weekly"].(weeklyEvidence)
	if len(notes) < 2 || notes[0].Status != "missed" || notes[0].Attempts != 1 || notes[0].First != "120" || notes[1].Status != "demonstrated" || notes[1].Attempts != 1 {
		t.Errorf("quiz results disagree with the time of the report: %+v", notes)
	}
	if !week.QuizInWindow[quiz.Calculation] || !week.QuizInWindow[quiz.Reasoning] || week.Independent != 2 || week.Correct != 1 {
		t.Errorf("a later record obscured the earlier quiz: %+v", week)
	}
	b, err := json.Marshal(week)
	if err != nil || !strings.Contains(string(b), `"future_answers":true`) {
		t.Error("the report must warn that an answer fell after its end time")
	}
	saved, err := h.app.repo.GetAttemptsForStudent(u.ID)
	if err != nil || len(saved) != 3 {
		t.Fatal("the report changed saved work", err)
	}
	later := summarizeLantern(saved, nil, now.Add(2*time.Hour))
	if later.Independent != 3 || later.Correct != 2 || later.Example == nil || later.Example.First != "162" {
		t.Fatalf("saved work did not reappear after the date caught up: %+v", later)
	}
}

func TestGrade4WeeklyMethod(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a, b := h.profile(t, true), h.profile(t, true)
	before := captureGrade4Storage(t, h.app, a.ID)
	page := lanternPage{Step: "done", Items: map[string]lanternItemRecord{
		"wall":     {Method: "older", MethodAt: time.Now().Add(-8 * 24 * time.Hour).UnixNano()},
		"transfer": {Done: true, Method: "I split the row into tens and extras", MethodAt: time.Now().Add(-time.Hour).UnixNano()},
		"other":    {Done: true, Method: "not dated"},
		"stretch":  {Method: "unfinished scratch note", MethodAt: time.Now().Add(-time.Minute).UnixNano()},
	}}
	if err := h.app.saveLanternPage(a.ID, page); err != nil {
		t.Fatal(err)
	}
	h = reboot()
	own, err := h.app.lanternWeekly(a.ID)
	if err != nil || own.Method != page.Items["transfer"].Method || own.Independent != 0 || own.Ask == "" || own.Offline == "" || own.Next == "" {
		t.Fatal(own, err)
	}
	other, err := h.app.lanternWeekly(b.ID)
	if err != nil || other.Method != "" {
		t.Fatal(other, err)
	}
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
}

func TestGrade4WeeklyAutomaticCorrectionWording(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first string
		want  string
	}{
		{"automatic correction without clue", "93", "The learner corrected this part in practice. A fresh question will check the calculation independently."},
		{"requested clue practice", "clue", "The learner practiced with help. A fresh question will check the calculation independently."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, mux, token, id := lessonFixture(t)
			q := openLessonCheck(t, mux, token)
			// Miss or request clue on calculation (4 x 23 = 92), then correct to 92.
			q = answerLesson(t, mux, token, q, tc.first)
			q = answerLesson(t, mux, token, q, "92")
			// Complete reasoning (5 x 26) and application (7 x 22 = 154) independently.
			choice, counts := fiveRowsChoice(t, q)
			q = quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, q, "", choice, counts...), token)
			q = answerLesson(t, mux, token, q, "154")
			if !lanternBool(q, "done") {
				t.Fatalf("lesson check did not complete: %v", q)
			}
			got, err := s.lanternWeekly(id)
			if err != nil {
				t.Fatal(err)
			}
			if got.Next != tc.want {
				t.Fatalf("got %q, want %q", got.Next, tc.want)
			}
			checkLearnerCopy(t, got.Next)
		})
	}
}

func TestGrade4ExcludedOffGradeConcepts(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		h, _ := durableFixture(t, true)
		h.app.grade4 = enabled
		u := h.profile(t, enabled)
		var captured []string
		_, err := h.app.studyChoice(u.ID, []string{"caller.keep"}, func(_ string, exclude []string) (scheduler.RecommendationResponse, error) {
			captured = append([]string(nil), exclude...)
			return scheduler.RecommendationResponse{}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(captured) < 1 || captured[0] != "caller.keep" {
			t.Fatalf("caller exclude lost: %v", captured)
		}
		if !enabled {
			if len(captured) != 1 {
				t.Fatalf("flag-off must keep caller exclude unchanged, got %d items", len(captured))
			}
			continue
		}
		excludedSet := make(map[string]bool, len(captured))
		for _, id := range captured[1:] {
			excludedSet[id] = true
			if concepts.IsGrade4Approved(id) {
				t.Fatalf("approved Grade 4 concept %q was excluded", id)
			}
		}
		for _, offGrade := range []string{"arith.place.tally", "arith.neg.number_line", "arith.exp.concept", "dec.ops.mult", "frac.ops.mult", "geo.transform.dilation"} {
			if !excludedSet[offGrade] {
				t.Fatalf("expected off-grade concept %q to be excluded", offGrade)
			}
		}
		wantOffGrade := len(h.app.eng.GetDAG().Order()) - (len(concepts.Grade4ReviewedTopics()) + 1)
		if len(captured) != 1+wantOffGrade {
			t.Fatalf("expected 1 + %d off-grade exclusions, got %d", wantOffGrade, len(captured))
		}
	}
}

func TestGrade4ScopePreservesOutOfScopeHistory(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "returning.db")
	h := openRestartHost(t, dbPath, true)
	u := h.profile(t, true)
	now := time.Now().UTC()
	pastDue := now.Add(-48 * time.Hour)
	masteredAt := now.Add(-14 * 24 * time.Hour)

	// Seed prior out-of-scope history on a returning learner:
	// 1. arith.neg.number_line mastered and overdue for spaced review.
	// 2. arith.exp.concept practicing with high weakness and earned quiz XP.
	// 3. arith.add.single practiced once so Grade 4 has a valid in-scope candidate.
	seedProgress := []*storage.ConceptProgress{
		{
			StudentID:      u.ID,
			ConceptID:      "arith.neg.number_line",
			Status:         string(mastery.StatusMastered),
			Streak:         10,
			Attempts:       10,
			MasteredAt:     &masteredAt,
			LastAttempted:  &masteredAt,
			LastReviewed:   &masteredAt,
			NextReviewDue:  &pastDue,
			SM2EFactor:     2.5,
			SM2Interval:    7,
			SM2Repetitions: 2,
		},
		{
			StudentID:     u.ID,
			ConceptID:     "arith.exp.concept",
			Status:        string(mastery.StatusLearning),
			Streak:        1,
			Attempts:      4,
			WeaknessScore: 0.9,
			LastAttempted: &pastDue,
			SM2EFactor:    2.5,
		},
		{
			StudentID:     u.ID,
			ConceptID:     "arith.add.single",
			Status:        string(mastery.StatusLearning),
			Streak:        1,
			Attempts:      1,
			WeaknessScore: 0.2,
			LastAttempted: &pastDue,
			SM2EFactor:    2.5,
		},
	}
	for _, p := range seedProgress {
		if err := h.db.UpsertProgress(p); err != nil {
			t.Fatal(err)
		}
	}
	priorSess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		StudentID: u.ID, ConceptID: "arith.neg.number_line", Question: "plot -3", Answer: "-3",
		Correct: true, Source: "practice", SessionID: priorSess.ID, Timestamp: pastDue,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		StudentID: u.ID, ConceptID: "arith.exp.concept", Question: "2^3 = ?", Answer: "8",
		Correct: true, Source: "practice", SessionID: priorSess.ID, Timestamp: pastDue,
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.db.AwardXP(u.ID, engine.QuizGateXP, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	if err := h.db.SetDiagnosticCompleted(u.ID); err != nil {
		t.Fatal(err)
	}

	assertGrade4Clean := func(host *restartHost, phase string) {
		t.Helper()
		rec, err := host.app.studyNext(u.ID, nil)
		if err != nil {
			t.Fatalf("%s studyNext: %v", phase, err)
		}
		if rec.Primary != nil && rec.Primary.ConceptID != "" && !concepts.IsGrade4Approved(rec.Primary.ConceptID) {
			t.Fatalf("%s primary leaked off-grade concept %q", phase, rec.Primary.ConceptID)
		}
		for _, alt := range rec.Alternatives {
			if alt.ConceptID != "" && !concepts.IsGrade4Approved(alt.ConceptID) {
				t.Fatalf("%s alternative leaked off-grade concept %q", phase, alt.ConceptID)
			}
		}
		dueCount, err := host.app.eng.ReviewsDue(u.ID)
		if err != nil {
			t.Fatalf("%s ReviewsDue: %v", phase, err)
		}
		if dueCount != 0 {
			t.Fatalf("%s expected 0 Grade 4 reviews due (off-grade ignored), got %d", phase, dueCount)
		}
		revQ, err := host.app.eng.NextReviewQuestion("rev-"+phase, u.ID)
		if err != nil {
			t.Fatalf("%s NextReviewQuestion: %v", phase, err)
		}
		if revQ != nil {
			t.Fatalf("%s expected nil Grade 4 review question, got %q", phase, revQ.ConceptID)
		}
		// Start routine mastery quiz via HTTP and verify off-grade arith.exp.concept is never pulled.
		req := httptest.NewRequest(http.MethodPost, "/api/quiz/session", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+u.Token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		host.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s POST /api/quiz/session expected 200, got %d: %s", phase, w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode quiz session: %v", phase, err)
		}
		cid, _ := body["concept_id"].(string)
		if cid == "" || !concepts.IsGrade4Approved(cid) || cid == "arith.exp.concept" {
			t.Fatalf("%s quiz session returned invalid or off-grade concept %q (body=%s)", phase, cid, w.Body.String())
		}
		// Verify saved out-of-scope progress and attempts remain intact in SQLite.
		negProg, err := host.db.GetProgress(u.ID, "arith.neg.number_line")
		if err != nil || negProg == nil || negProg.Status != string(mastery.StatusMastered) {
			t.Fatalf("%s lost saved out-of-scope progress: %+v err=%v", phase, negProg, err)
		}
		atts, err := host.db.GetAttemptsForStudent(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		foundNeg, foundExp := false, false
		for _, a := range atts {
			if a.ConceptID == "arith.neg.number_line" {
				foundNeg = true
			}
			if a.ConceptID == "arith.exp.concept" {
				foundExp = true
			}
		}
		if !foundNeg || !foundExp {
			t.Fatalf("%s lost saved out-of-scope attempts: neg=%v exp=%v", phase, foundNeg, foundExp)
		}
	}

	assertGrade4Clean(h, "initial")
	h.db.Close()

	// Reopen on a fresh Grade 4 server instance to prove scope survives restart.
	h2 := openRestartHost(t, dbPath, true)
	defer h2.db.Close()
	assertGrade4Clean(h2, "after-restart")

	// Verify flag-off behavior still sees the saved out-of-scope review natively.
	t.Setenv("MATHUA_GRADE4", "")
	offDAG, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatal(err)
	}
	offReg := generator.NewRegistry()
	arithmetic.Register(offReg)
	offEng := engine.New(h2.db, offDAG, offReg, nil, nil)
	_ = New(offEng, h2.db, auth.New(h2.db))
	offDue, err := offEng.ReviewsDueReadOnly(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if offDue != 1 {
		t.Fatalf("flag-off must preserve native review count for saved out-of-scope concept, got %d", offDue)
	}
}

func TestGrade4PropagateWeaknessDoesNotLoopRepairedMasteredPrereq(t *testing.T) {
	t1 := time.Now().UTC().Add(-48 * time.Hour)
	t2 := time.Now().UTC().Add(-24 * time.Hour)
	t3 := time.Now().UTC().Add(-1 * time.Hour)

	t.Run("flag on protects mastered prerequisite repaired after downstream miss", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		u := h.profile(t, true)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: productConcept, Status: string(mastery.StatusUnseen),
			WeaknessScore: 0.8, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: "arith.add.carry", Status: string(mastery.StatusMastered),
			Streak: 8, Attempts: 8, WeaknessScore: 0.0, MasteredAt: &t2, LastAttempted: &t2, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		h.app.eng.PropagateWeakness(u.ID)
		got, err := h.db.GetProgress(u.ID, "arith.add.carry")
		if err != nil || got == nil {
			t.Fatal(err)
		}
		if got.WeaknessScore >= 0.35 {
			t.Fatalf("repaired mastered prerequisite was re-flagged for remediation: weakness=%.3f", got.WeaknessScore)
		}

		// A fresh downstream struggle AFTER prerequisite mastery must propagate again.
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: productConcept, Status: string(mastery.StatusLearning),
			Attempts: 1, WeaknessScore: 0.8, LastAttempted: &t3, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		h.app.eng.PropagateWeakness(u.ID)
		got2, err := h.db.GetProgress(u.ID, "arith.add.carry")
		if err != nil || got2 == nil {
			t.Fatal(err)
		}
		if got2.WeaknessScore < 0.35 {
			t.Fatalf("fresh downstream struggle should propagate to prerequisite, got weakness=%.3f", got2.WeaknessScore)
		}
	})

	t.Run("flag on protects cleanly practiced prerequisite after stale downstream miss", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		u := h.profile(t, true)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: productConcept, Status: string(mastery.StatusUnseen),
			WeaknessScore: 0.8, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: "arith.add.carry", Status: string(mastery.StatusPracticing),
			Streak: 2, Attempts: 2, WeaknessScore: 0.009, PlacementSeeded: true, LastAttempted: &t2, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		h.app.eng.PropagateWeakness(u.ID)
		got, err := h.db.GetProgress(u.ID, "arith.add.carry")
		if err != nil || got == nil {
			t.Fatal(err)
		}
		if got.WeaknessScore >= 0.35 {
			t.Fatalf("cleanly practiced prerequisite was re-flagged for remediation: weakness=%.3f", got.WeaknessScore)
		}

		// A fresh downstream struggle AFTER clean practice must propagate again.
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: productConcept, Status: string(mastery.StatusLearning),
			Attempts: 1, WeaknessScore: 0.8, LastAttempted: &t3, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		h.app.eng.PropagateWeakness(u.ID)
		got2, err := h.db.GetProgress(u.ID, "arith.add.carry")
		if err != nil || got2 == nil {
			t.Fatal(err)
		}
		if got2.WeaknessScore < 0.35 {
			t.Fatalf("fresh downstream struggle should propagate to practiced prerequisite, got weakness=%.3f", got2.WeaknessScore)
		}
	})

	t.Run("flag off keeps upstream backward propagation unchanged", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "")
		dag, err := concepts.LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		db, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		st, err := db.CreateStudent("off")
		if err != nil {
			t.Fatal(err)
		}
		if err := db.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: productConcept, Status: string(mastery.StatusUnseen),
			WeaknessScore: 0.8, LastAttempted: &t1, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		if err := db.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: "arith.add.carry", Status: string(mastery.StatusMastered),
			Streak: 8, Attempts: 8, WeaknessScore: 0.0, MasteredAt: &t2, LastAttempted: &t2, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
		reg := generator.NewRegistry()
		arithmetic.Register(reg)
		eng := engine.New(db, dag, reg, nil, nil)
		eng.PropagateWeakness(st.ID)
		got, err := db.GetProgress(st.ID, "arith.add.carry")
		if err != nil || got == nil {
			t.Fatal(err)
		}
		if got.WeaknessScore < 0.39 {
			t.Fatalf("flag-off must preserve upstream propagation (expected ~0.4), got %.3f", got.WeaknessScore)
		}
	})
}

func TestGrade4QuizCandidatePrioritizesUnverifiedMissOverNeverMissedPrereq(t *testing.T) {
	t0 := time.Now().UTC().Add(-72 * time.Hour)
	t1 := t0.Add(10 * time.Minute)
	t2 := t0.Add(24 * time.Hour)
	t3 := t0.Add(48 * time.Hour)

	seedPool := func(t *testing.T, db *storage.SQLiteStore, sid string) string {
		t.Helper()
		sess, err := db.CreateSession(sid)
		if err != nil {
			t.Fatal(err)
		}
		rows := []*storage.ConceptProgress{
			{StudentID: sid, ConceptID: "arith.add.single", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.add.double", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.add.triple", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.place.tens", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.sub.single", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.sub.double", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.round.hundreds", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.add.carry", Status: string(mastery.StatusPracticing), Streak: 6, Attempts: 6, WeaknessScore: 0.4, PlacementSeeded: true, LastAttempted: &t2, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.mult.concept", Status: string(mastery.StatusPracticing), Streak: 4, Attempts: 4, WeaknessScore: 0.4, PlacementSeeded: true, LastAttempted: &t2, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.place.hundreds", Status: string(mastery.StatusPracticing), Streak: 2, Attempts: 2, WeaknessScore: 0.00225, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.sub.borrow", Status: string(mastery.StatusPracticing), Streak: 2, Attempts: 2, WeaknessScore: 0.00225, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.sub.zeros", Status: string(mastery.StatusPracticing), Streak: 3, Attempts: 6, WeaknessScore: 0.00050625, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: sid, ConceptID: "arith.estimate.sum", Status: string(mastery.StatusPracticing), Streak: 4, Attempts: 4, WeaknessScore: 0.0, LastAttempted: &t2, SM2EFactor: 2.5},
		}
		for _, p := range rows {
			if err := db.UpsertProgress(p); err != nil {
				t.Fatal(err)
			}
		}
		attempts := []storage.AttemptEntry{
			{SessionID: sess.ID, StudentID: sid, ConceptID: "arith.sub.borrow", Correct: true, Source: "diagnostic", Timestamp: t0, Question: "52 - 18 = ?"},
			{SessionID: sess.ID, StudentID: sid, ConceptID: "arith.sub.borrow", Correct: true, Source: "practice", Timestamp: t1, Question: "63 - 27 = ?"},
			{SessionID: sess.ID, StudentID: sid, ConceptID: "arith.sub.zeros", Correct: false, Source: "diagnostic", Timestamp: t0, Question: "400 - 156 = ?"},
			{SessionID: sess.ID, StudentID: sid, ConceptID: "arith.sub.zeros", Correct: false, Source: "practice", Timestamp: t1, Question: "500 - 238 = ?"},
			{SessionID: sess.ID, StudentID: sid, ConceptID: "arith.sub.zeros", Correct: true, Source: "practice", Timestamp: t1.Add(time.Minute), Question: "600 - 145 = ?"},
		}
		for _, a := range attempts {
			if _, err := db.RecordAttempt(a); err != nil {
				t.Fatal(err)
			}
		}
		return sess.ID
	}

	hasConcept := func(list []*concepts.Concept, want string) bool {
		for _, c := range list {
			if c.ID == want {
				return true
			}
		}
		return false
	}

	t.Run("flag on selects unverified-miss sub.zeros over never-missed sub.borrow then clears after quiz", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		u := h.profile(t, true)
		sessID := seedPool(t, h.db, u.ID)

		picked, err := h.app.eng.PickQuizConcepts(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !hasConcept(picked, "arith.sub.zeros") {
			ids := make([]string, len(picked))
			for i, c := range picked {
				ids[i] = c.ID
			}
			t.Fatalf("expected arith.sub.zeros in Grade 4 quiz candidates, got %v", ids)
		}

		// Once an independent quiz check passes after the miss, drop the priority lift
		// so never-missed sub.borrow can be checked next without sub.zeros monopolizing.
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessID, StudentID: u.ID, ConceptID: "arith.sub.zeros", Correct: true, Source: engine.TaskQuiz, Timestamp: t3, Question: "700 - 248 = ?",
		}); err != nil {
			t.Fatal(err)
		}
		pickedAfter, err := h.app.eng.PickQuizConcepts(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !hasConcept(pickedAfter, "arith.sub.borrow") {
			ids := make([]string, len(pickedAfter))
			for i, c := range pickedAfter {
				ids[i] = c.ID
			}
			t.Fatalf("expected arith.sub.borrow after sub.zeros passed an independent quiz check, got %v", ids)
		}
	})

	t.Run("flag on: no-trade add.carry quiz pass cannot clear unverified carry miss", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		u := h.profile(t, true)
		sess, err := h.db.CreateSession(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		rows := []*storage.ConceptProgress{
			{StudentID: u.ID, ConceptID: "arith.add.single", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.add.double", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.add.triple", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.place.tens", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.sub.single", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.sub.double", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.round.hundreds", Status: string(mastery.StatusPracticing), PlacementSeeded: true, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.add.missing_addend", Status: string(mastery.StatusPracticing), Streak: 2, Attempts: 2, WeaknessScore: 0.00225, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.add.carry", Status: string(mastery.StatusPracticing), Streak: 3, Attempts: 6, WeaknessScore: 0.00050625, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.mult.concept", Status: string(mastery.StatusPracticing), Streak: 4, Attempts: 4, WeaknessScore: 0.4, PlacementSeeded: true, LastAttempted: &t2, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.place.hundreds", Status: string(mastery.StatusPracticing), Streak: 2, Attempts: 2, WeaknessScore: 0.00225, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.sub.borrow", Status: string(mastery.StatusPracticing), Streak: 2, Attempts: 2, WeaknessScore: 0.00225, PlacementSeeded: true, LastAttempted: &t1, SM2EFactor: 2.5},
			{StudentID: u.ID, ConceptID: "arith.estimate.sum", Status: string(mastery.StatusPracticing), Streak: 4, Attempts: 4, WeaknessScore: 0.0, LastAttempted: &t2, SM2EFactor: 2.5},
		}
		for _, p := range rows {
			if err := h.db.UpsertProgress(p); err != nil {
				t.Fatal(err)
			}
		}
		// Learner missed actual carrying, then passed a historical no-trade quiz item (15 + 22).
		for _, a := range []storage.AttemptEntry{
			{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.carry", Correct: false, Source: "diagnostic", Timestamp: t0, Question: `\(38 + 47 = ?\)`},
			{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.carry", Correct: true, Source: "practice", Timestamp: t1, Question: `\(29 + 56 = ?\)`},
			{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.carry", Correct: true, Source: engine.TaskQuiz, Timestamp: t2, Question: `\(15 + 22 = ?\)`},
		} {
			if _, err := h.db.RecordAttempt(a); err != nil {
				t.Fatal(err)
			}
		}
		// Push the historical no-trade quiz outside the 5-item recency window using 5
		// unrelated concepts not in this pool so all 6 pool candidates are fresh and
		// arith.add.carry vs arith.add.missing_addend compete strictly on weakness.
		for i, cid := range []string{"arith.add.four_digit", "arith.compare.whole", "arith.ops.making_ten", "arith.ops.compensation", "arith.time.elapsed"} {
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: u.ID, ConceptID: cid, Correct: true, Source: engine.TaskQuiz,
				Timestamp: t2.Add(time.Duration(i+1) * time.Minute), Question: "recent",
			}); err != nil {
				t.Fatal(err)
			}
		}
		picked, err := h.app.eng.PickQuizConcepts(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !hasConcept(picked, "arith.add.carry") {
			ids := make([]string, len(picked))
			for i, c := range picked {
				ids[i] = c.ID
			}
			t.Fatalf("no-trade 15 + 22 quiz pass retired arith.add.carry priority prematurely; got %v", ids)
		}

		// A genuine carrying quiz pass (58 + 37) must retire the priority lift.
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.carry", Correct: true, Source: engine.TaskQuiz,
			Timestamp: t3, Question: `\(58 + 37 = ?\)`,
		}); err != nil {
			t.Fatal(err)
		}
		pickedAfter, err := h.app.eng.PickQuizConcepts(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !hasConcept(pickedAfter, "arith.add.missing_addend") {
			ids := make([]string, len(pickedAfter))
			for i, c := range pickedAfter {
				ids[i] = c.ID
			}
			t.Fatalf("expected arith.add.missing_addend after genuine carrying quiz pass, got %v", ids)
		}
	})

	t.Run("flag off preserves upstream weakness ordering", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "")
		dag, err := concepts.LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		db, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		st, err := db.CreateStudent("off-quiz")
		if err != nil {
			t.Fatal(err)
		}
		seedPool(t, db, st.ID)
		reg := generator.NewRegistry()
		arithmetic.Register(reg)
		eng := engine.New(db, dag, reg, nil, nil)
		picked, err := eng.PickQuizConcepts(st.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !hasConcept(picked, "arith.sub.borrow") || hasConcept(picked, "arith.sub.zeros") {
			ids := make([]string, len(picked))
			for i, c := range picked {
				ids[i] = c.ID
			}
			t.Fatalf("flag-off must preserve upstream weakness ordering (sub.borrow > sub.zeros), got %v", ids)
		}
	})
}

func TestGrade4LanternNotLockedOutByDiagnostic26x6(t *testing.T) {
	h, _ := durableFixture(t, true)
	u := h.profile(t, true)
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, cid := range []string{"arith.add.single", "arith.add.double", "arith.add.triple", "arith.add.carry", "arith.mult.concept", "arith.mult.2_5_10", "arith.mult.tables"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: cid, Status: string(mastery.StatusPracticing), PlacementSeeded: true, LastAttempted: &now, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: productConcept,
		Question: "$26 \\times 6 = ?$", Answer: "126", Expected: "156",
		Correct: false, Source: "diagnostic", Timestamp: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.mult.tables",
		Question: "What is 5 × 6?", Answer: "30", Expected: "30",
		Correct: true, Source: "practice", Timestamp: now.Add(time.Second),
	}); err != nil {
		t.Fatal(err)
	}

	c, body, raw := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/lessons/"+productConcept+"/practice?lantern=1", "")
	if c != 200 {
		t.Fatalf("lantern open failed (%d): %s", c, raw)
	}
	lantern, _ := body["lantern"].(map[string]any)
	if step, _ := lantern["step"].(string); step == "" || step == "return" {
		t.Fatalf("diagnostic 26x6 miss locked out Lantern practice with step=%q (%s)", step, raw)
	}

	// After an actual quiz assessment on 26 x 6, Lantern must still return.
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: productConcept,
		Question: "$26 \\times 6 = ?$", Answer: "156", Expected: "156",
		Correct: true, Source: "quiz", Timestamp: now.Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	c2, body2, raw2 := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/lessons/"+productConcept+"/practice?lantern=1", "")
	if c2 != 200 {
		t.Fatalf("lantern post-quiz open failed (%d): %s", c2, raw2)
	}
	lantern2, _ := body2["lantern"].(map[string]any)
	if step, _ := lantern2["step"].(string); step != "return" {
		t.Fatalf("post-quiz 26x6 should return, got step=%q (%s)", step, raw2)
	}
}

func TestGrade4SubSingleCoherenceAndExplanation(t *testing.T) {
	h, _ := durableFixture(t, true)
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	u := h.profile(t, true)
	// Unlock arith.sub.single via its prerequisite arith.add.single.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.add.single", Status: string(mastery.StatusMastered),
		Streak: 10, Attempts: 10, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	// Verify aligned Grade 4 objective and optional check wording on /kp.
	reqKP := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.sub.single/kp", nil)
	reqKP.Header.Set("Authorization", "Bearer "+u.Token)
	wKP := httptest.NewRecorder()
	h.mux.ServeHTTP(wKP, reqKP)
	if wKP.Code != http.StatusOK {
		t.Fatalf("kp fetch failed %d: %s", wKP.Code, wKP.Body.String())
	}
	kpRaw := wKP.Body.String()
	if !strings.Contains(kpRaw, `"Subtract single-digit numbers"`) ||
		!strings.Contains(kpRaw, "You can check your answer by adding back what you took away") ||
		strings.Contains(kpRaw, "Check every difference") {
		t.Fatalf("unexpected arith.sub.single kp wording: %s", kpRaw)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.sub.single/practice?count=1&kp_ordinal=1", nil)
	req.Header.Set("Authorization", "Bearer "+u.Token)
	w := httptest.NewRecorder()
	h.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("practice fetch failed %d: %s", w.Code, w.Body.String())
	}
	var pBody struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &pBody); err != nil || len(pBody.Questions) == 0 {
		t.Fatalf("decode practice question: %v (%s)", err, w.Body.String())
	}
	qText := pBody.Questions[0].Question
	re := regexp.MustCompile(`(\d+)\s*-\s*(\d+)`)
	m := re.FindStringSubmatch(qText)
	if m == nil {
		t.Fatalf("unexpected arith.sub.single prompt %q", qText)
	}
	if m[1] == "9" && m[2] == "3" {
		t.Fatalf("worked example 9 - 3 leaked into Grade 4 practice: %q", qText)
	}
	// 1. Copier guard: submitting "a - b" verbatim must fail with single-number cue.
	copierPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "question": qText, "answer": m[1] + " - " + m[2], "elapsed": 4.0, "submission_id": "sub-copier",
	})
	reqC := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(copierPayload)))
	reqC.Header.Set("Authorization", "Bearer "+u.Token)
	reqC.Header.Set("Content-Type", "application/json")
	wC := httptest.NewRecorder()
	h.mux.ServeHTTP(wC, reqC)
	if wC.Code != http.StatusOK {
		t.Fatalf("copier submit failed %d: %s", wC.Code, wC.Body.String())
	}
	var resC map[string]any
	if err := json.Unmarshal(wC.Body.Bytes(), &resC); err != nil {
		t.Fatal(err)
	}
	if ok, _ := resC["correct"].(bool); ok {
		t.Fatalf("unevaluated expression %q was credited on arith.sub.single: %s", m[1]+" - "+m[2], wC.Body.String())
	}
	expStr, _ := resC["explanation"].(string)
	if !strings.Contains(expStr, "Finish the calculation to write one single number.") || !strings.Contains(expStr, "check:") {
		t.Fatalf("expected copier cue + inverse-addition check in explanation, got %q", expStr)
	}

	// 2. Adding-instead-of-subtracting misconception gets targeted diagnosis.
	aNum, _ := strconv.Atoi(m[1])
	bNum, _ := strconv.Atoi(m[2])
	addPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "question": qText, "answer": strconv.Itoa(aNum + bNum), "elapsed": 4.0, "submission_id": "sub-add",
	})
	reqA := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(addPayload)))
	reqA.Header.Set("Authorization", "Bearer "+u.Token)
	reqA.Header.Set("Content-Type", "application/json")
	wA := httptest.NewRecorder()
	h.mux.ServeHTTP(wA, reqA)
	if wA.Code != http.StatusOK {
		t.Fatalf("misconception submit failed %d: %s", wA.Code, wA.Body.String())
	}
	var resA map[string]any
	if err := json.Unmarshal(wA.Body.Bytes(), &resA); err != nil {
		t.Fatal(err)
	}
	if ok, _ := resA["correct"].(bool); ok {
		t.Fatalf("sum answer %d was credited on subtraction %q", aNum+bNum, qText)
	}
	diagStr, _ := resA["diagnosis"].(string)
	if !strings.Contains(diagStr, "adds") || !strings.Contains(diagStr, "take away") {
		t.Fatalf("expected targeted adding-instead-of-subtracting diagnosis, got %q", diagStr)
	}

	// 3. Exact difference passes with inverse-addition check in explanation.
	okPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "question": qText, "answer": strconv.Itoa(aNum - bNum), "elapsed": 4.0, "submission_id": "sub-ok",
	})
	reqOK := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(okPayload)))
	reqOK.Header.Set("Authorization", "Bearer "+u.Token)
	reqOK.Header.Set("Content-Type", "application/json")
	wOK := httptest.NewRecorder()
	h.mux.ServeHTTP(wOK, reqOK)
	if wOK.Code != http.StatusOK {
		t.Fatalf("correct submit failed %d: %s", wOK.Code, wOK.Body.String())
	}
	var resOK map[string]any
	if err := json.Unmarshal(wOK.Body.Bytes(), &resOK); err != nil {
		t.Fatal(err)
	}
	if ok, _ := resOK["correct"].(bool); !ok {
		t.Fatalf("correct difference %d rejected on %q: %s", aNum-bNum, qText, wOK.Body.String())
	}

	// 4. Fresh independent item after miss and retry serves a distinct prompt and grades cleanly.
	req2 := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.sub.single/practice?count=1&kp_ordinal=1&exclude="+strings.ReplaceAll(qText, " ", "+"), nil)
	req2.Header.Set("Authorization", "Bearer "+u.Token)
	w2 := httptest.NewRecorder()
	h.mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("fresh practice fetch failed %d: %s", w2.Code, w2.Body.String())
	}
	var pBody2 struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &pBody2); err != nil || len(pBody2.Questions) == 0 {
		t.Fatalf("decode fresh practice question: %v (%s)", err, w2.Body.String())
	}
	qText2 := pBody2.Questions[0].Question
	if qText2 == qText {
		t.Fatalf("fresh retry repeated previous prompt verbatim: %q", qText2)
	}
	m2 := re.FindStringSubmatch(qText2)
	if m2 == nil || (m2[1] == "9" && m2[2] == "3") {
		t.Fatalf("unexpected fresh arith.sub.single prompt %q", qText2)
	}
	a2, _ := strconv.Atoi(m2[1])
	b2, _ := strconv.Atoi(m2[2])
	okPayload2, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "question": qText2, "answer": strconv.Itoa(a2 - b2), "elapsed": 4.0, "submission_id": "sub-fresh",
	})
	reqOK2 := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(okPayload2)))
	reqOK2.Header.Set("Authorization", "Bearer "+u.Token)
	reqOK2.Header.Set("Content-Type", "application/json")
	wOK2 := httptest.NewRecorder()
	h.mux.ServeHTTP(wOK2, reqOK2)
	if wOK2.Code != http.StatusOK {
		t.Fatalf("fresh submit failed %d: %s", wOK2.Code, wOK2.Body.String())
	}
	var resOK2 map[string]any
	if err := json.Unmarshal(wOK2.Body.Bytes(), &resOK2); err != nil {
		t.Fatal(err)
	}
	if ok, _ := resOK2["correct"].(bool); !ok {
		t.Fatalf("fresh difference %d rejected on %q: %s", a2-b2, qText2, wOK2.Body.String())
	}
}

func TestGrade4Stage2FractionDiagnosisAndGuards(t *testing.T) {
	h, _ := durableFixture(t, true)
	reg := h.app.eng.GetGeneratorRegistry()
	fractions.Register(reg)
	reg.SetGrade4(true)
	u := h.profile(t, true)

	// 1. Verify think_prompt is served on /kp for all three Slice 1 fraction lessons.
	for _, cid := range []string{"frac.basics.number_line", "frac.basics.equivalent", "frac.ops.compare"} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+cid+"/kp", nil)
		req.Header.Set("Authorization", "Bearer "+u.Token)
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"think_prompt"`) {
			t.Fatalf("%s missing think_prompt on /kp (%d): %s", cid, w.Code, w.Body.String())
		}
	}

	// 2. Verify worked-example exclusion across 200 Grade 4 draws for number_line and equivalent.
	for i := 0; i < 200; i++ {
		pNL, err := reg.GenerateContext("frac.basics.number_line", generator.GeneratorContext{Difficulty: 0.4, Seed: int64(i + 1), Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		if pNL.Facts["den"] == "4" && pNL.Facts["num"] == "3" {
			t.Fatalf("frac.basics.number_line leaked worked example 3/4: %q", pNL.Question)
		}
		pEq, err := reg.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{Difficulty: 0.4, Seed: int64(i + 1), Grade4: true, KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if pEq.Facts["num"] == "2" && pEq.Facts["den"] == "3" && pEq.Facts["mult"] == "2" {
			t.Fatalf("frac.basics.equivalent leaked worked example 2/3 -> 4/6: %q", pEq.Question)
		}
	}

	// 3. Verify targeted misconception diagnoses via engine.RecordStudyAnswer.
	seedMastered := []string{"arith.add.single", "arith.add.double", "arith.add.carry", "arith.add.triple", "arith.mult.concept", "arith.mult.2_5_10", "arith.mult.tables", "frac.basics.concept", "frac.basics.parts", "frac.basics.number_line", "frac.basics.equivalent"}
	for _, cid := range seedMastered {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: cid, Status: string(mastery.StatusMastered), Streak: 10, Attempts: 10, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
	}

	checkDiag := func(name, cid, q, exp, ans, wantDiagSub, wantExplSub string) {
		t.Helper()
		h.app.eng.SetStudyAnchorBatch(u.ID, cid, map[string]engine.Anchor{
			q: {Answer: exp, Explanation: "base explanation"},
		})
		res, err := h.app.eng.SubmitStudyAnswer(u.ID, cid, ans, 5.0, q)
		if err != nil {
			t.Fatalf("%s error: %v", name, err)
		}
		if res.Correct {
			t.Fatalf("%s unexpectedly marked correct for %q", name, ans)
		}
		if wantDiagSub == "" {
			if res.Diagnosis != "" {
				t.Fatalf("%s expected empty diagnosis (no overclaim), got %q", name, res.Diagnosis)
			}
		} else if !strings.Contains(res.Diagnosis, wantDiagSub) {
			t.Fatalf("%s diagnosis %q missing %q", name, res.Diagnosis, wantDiagSub)
		}
		if wantExplSub != "" && !strings.Contains(res.Explanation, wantExplSub) {
			t.Fatalf("%s explanation %q missing %q", name, res.Explanation, wantExplSub)
		}
	}

	// Number line: left-of-1 on den=3, back=1 must fire left-of-1 diagnosis BEFORE off-by-1.
	checkDiag("nl left-of-1 den=3", "frac.basics.number_line",
		"A number line from 0 to 1 is split into 3 equal jumps. A point sits 1 jump to the left of 1. What fraction names this point?",
		"2/3", "1/3", "to the left of 1 (3/3)", "")
	checkDiag("nl inverted", "frac.basics.number_line",
		"A number line from 0 to 1 is split into 8 equal jumps. A point sits 5 jumps to the right of 0. What fraction names this point?",
		"5/8", "8/5", "total equal jumps on top", "")
	checkDiag("nl off-by-1", "frac.basics.number_line",
		"A number line from 0 to 1 is split into 8 equal jumps. A point sits 5 jumps to the right of 0. What fraction names this point?",
		"5/8", "4/8", "Check your jump count", "")

	// Equivalent fractions: both additive forms, single-part scaling and KP1 vs KP0 value-match wording.
	checkDiag("eq additive mult", "frac.basics.equivalent",
		`Find an equivalent fraction to \(\frac{2}{5}\) by multiplying numerator and denominator by 3.`,
		"6/15", "5/8", "Adding 3 to top and bottom", "")
	checkDiag("eq additive diff", "frac.basics.equivalent",
		`A strip has \(\frac{2}{5}\) shaded. Write the same amount as a fraction with denominator 15.`,
		"6/15", "12/15", "Adding 10 to top and bottom", "")
	checkDiag("eq scaled den only", "frac.basics.equivalent",
		`A strip has \(\frac{2}{5}\) shaded. Write the same amount as a fraction with denominator 15.`,
		"6/15", "2/15", "numerator stayed 2", "")
	checkDiag("eq scaled num only", "frac.basics.equivalent",
		`Find an equivalent fraction to \(\frac{2}{5}\) by multiplying numerator and denominator by 3.`,
		"6/15", "6/5", "denominator stayed 5", "")
	checkDiag("eq kp1 value match", "frac.basics.equivalent",
		`Find an equivalent fraction to \(\frac{2}{5}\) by multiplying numerator and denominator by 3.`,
		"6/15", "4/10", "", "Multiply both numerator and denominator by the factor in the question.")
	checkDiag("eq kp0 value match", "frac.basics.equivalent",
		`A strip has \(\frac{2}{5}\) shaded. Write the same amount as a fraction with denominator 15.`,
		"6/15", "4/10", "", "Which factor turns the original denominator")

	// Compare fractions: same numerator, same denominator, equals-1 vs >1 and non-overclaiming cross-denominator.
	checkDiag("cmp same num", "frac.ops.compare",
		`Compare: \(\frac{1}{3} \_\_ \frac{1}{4}\) (enter > or <)`,
		">", "<", "Both fractions take 1 piece. Cutting the same whole into more equal parts makes each piece smaller", "")
	checkDiag("cmp same den", "frac.ops.compare",
		`Compare: \(\frac{3}{8} \_\_ \frac{5}{8}\) (enter > or <)`,
		"<", ">", "same denominator (8)", "")
	checkDiag("cmp equals 1 whole", "frac.ops.compare",
		`Compare: \(\frac{3}{5} \_\_ \frac{4}{4}\) (enter > or <)`,
		"<", ">", "equals 1 whole", "")
	checkDiag("cmp greater than 1 whole", "frac.ops.compare",
		`Compare: \(\frac{3}{4} \_\_ \frac{6}{5}\) (enter > or <)`,
		"<", ">", "is greater than 1 whole", "")
	checkDiag("cmp general common denominator", "frac.ops.compare",
		`Compare: \(\frac{2}{3} \_\_ \frac{3}{4}\) (enter > or <)`,
		"<", ">", "denominator 12", "")
	if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", `Compare: \(\frac{2}{3} \_\_ \frac{3}{4}\) (enter > or <)`, "<", ">"); res.Correct || strings.Contains(res.Diagnosis, "8/12") {
		t.Fatalf("cmp general common denominator must not leak scaled numerator 8/12: %+v", res)
	}

	// Stage 2 Slice 1 return check: frac.ops.compare behind Grade4 must never
	// repeat either worked pair (1/3 vs 1/4 or 2/3 vs 3/4 in either order) and
	// must keep different denominators on proper fractions so retries preserve
	// cross-denominator reasoning.
	cmpGen, err := reg.Get("frac.ops.compare")
	if err != nil {
		t.Fatalf("missing frac.ops.compare generator: %v", err)
	}
	for _, diff := range []float64{0.2, 0.6} {
		gtCount := 0
		for i := 0; i < 3000; i++ {
			p := cmpGen.Generate(generator.GeneratorContext{Difficulty: diff, Grade4: true})
			an, ad := p.Facts["a_num"], p.Facts["a_den"]
			bn, bd := p.Facts["b_num"], p.Facts["b_den"]
			if ad == bd {
				t.Fatalf("diff=%.1f drew same-denominator comparison %s/%s vs %s/%s", diff, an, ad, bn, bd)
			}
			aNumVal, _ := strconv.Atoi(an)
			aDenVal, _ := strconv.Atoi(ad)
			bNumVal, _ := strconv.Atoi(bn)
			bDenVal, _ := strconv.Atoi(bd)
			if aNumVal <= 0 || aNumVal >= aDenVal || bNumVal <= 0 || bNumVal >= bDenVal {
				t.Fatalf("diff=%.1f drew non-proper comparison %s/%s vs %s/%s", diff, an, ad, bn, bd)
			}
			pair := an + "/" + ad + "|" + bn + "/" + bd
			if pair == "1/3|1/4" || pair == "1/4|1/3" || pair == "2/3|3/4" || pair == "3/4|2/3" {
				t.Fatalf("diff=%.1f leaked worked comparison pair %s", diff, pair)
			}
			if p.Answer == ">" {
				gtCount++
			}
		}
		if gtCount < 1200 || gtCount > 1800 {
			t.Fatalf("diff=%.1f unbalanced comparison answers: > appeared %d/3000", diff, gtCount)
		}
	}
}

func TestGrade4CompareSameNumeratorRecovery(t *testing.T) {
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	u := h.profile(t, true)
	// Unlock frac.ops.compare by mastering its Grade 4 prerequisites.
	for _, pre := range []string{"frac.basics.concept", "frac.basics.parts", "frac.basics.equivalent", "frac.basics.number_line", "frac.ops.benchmark"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
			Streak: 10, Attempts: 10, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
	}
	re := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*\\_\\_\s*\\frac\{(\d+)\}\{(\d+)\}`)
	missedQ := `Compare: \(\frac{2}{5} \_\_ \frac{2}{6}\) (enter > or <)`
	ltCount, gtCount := 0, 0
	var retryPrompt string
	var retryADen, retryBDen int
	for i := 0; i < 40; i++ {
		q := url.Values{}
		q.Set("count", "1")
		q.Set("kp_ordinal", "1")
		q.Set("focus", "same_numerator")
		q.Set("seed", strconv.Itoa(7000+i*17))
		q.Add("exclude", missedQ)
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.ops.compare/practice?"+q.Encode(), nil)
		req.Header.Set("Authorization", "Bearer "+u.Token)
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("same_numerator draw %d failed %d: %s", i, w.Code, w.Body.String())
		}
		var body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Questions) != 1 {
			t.Fatalf("decode draw %d: %v (%s)", i, err, w.Body.String())
		}
		qt := body.Questions[0].Question
		if qt == missedQ {
			t.Fatalf("draw %d repeated excluded prompt %q", i, qt)
		}
		m := re.FindStringSubmatch(qt)
		if m == nil {
			t.Fatalf("unexpected compare prompt %q", qt)
		}
		aN, _ := strconv.Atoi(m[1])
		aD, _ := strconv.Atoi(m[2])
		bN, _ := strconv.Atoi(m[3])
		bD, _ := strconv.Atoi(m[4])
		if aN != bN || aD == bD || aN <= 0 || aN >= aD || bN >= bD {
			t.Fatalf("draw %d not a valid same-numerator different-denominator proper pair: %q", i, qt)
		}
		if aN == 1 && ((aD == 3 && bD == 4) || (aD == 4 && bD == 3)) {
			t.Fatalf("draw %d leaked worked pair 1/3 vs 1/4: %q", i, qt)
		}
		if aD < bD {
			gtCount++
		} else {
			ltCount++
		}
		if i == 39 {
			retryPrompt, retryADen, retryBDen = qt, aD, bD
		}
	}
	if ltCount == 0 || gtCount == 0 {
		t.Fatalf("same_numerator recovery did not vary correct side: lt=%d gt=%d", ltCount, gtCount)
	}

	// Persisting with the larger-denominator misconception must fail with 0 XP and same-numerator diagnosis.
	falseSign := "<"
	if retryADen > retryBDen {
		falseSign = ">"
	}
	subSeq := 0
	submit := func(qText, ans string) (bool, int, string) {
		subSeq++
		payload, _ := json.Marshal(map[string]any{
			"concept_id":    "frac.ops.compare",
			"question":      qText,
			"answer":        ans,
			"submission_id": "same-num-recovery-" + strconv.Itoa(subSeq),
			"elapsed":       5.2,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+u.Token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("submit %q failed %d: %s", ans, w.Code, w.Body.String())
		}
		var out struct {
			Correct   bool   `json:"correct"`
			XP        int    `json:"xp"`
			Diagnosis string `json:"diagnosis"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Correct, out.XP, out.Diagnosis
	}
	okWrong, xpWrong, diagWrong := submit(retryPrompt, falseSign)
	if okWrong || xpWrong != 0 || !strings.Contains(diagWrong, "Cutting the same whole into more equal parts makes each piece smaller") {
		t.Fatalf("persistent misconception should fail with 0 XP and diagnosis, got ok=%v xp=%d diag=%q", okWrong, xpWrong, diagWrong)
	}

	// Fetch a fresh same-numerator retry excluding the failed one and answer accurately -> +1 XP.
	q2 := url.Values{}
	q2.Set("count", "1")
	q2.Set("kp_ordinal", "1")
	q2.Set("focus", "same_numerator")
	q2.Set("seed", "9991")
	q2.Add("exclude", missedQ)
	q2.Add("exclude", retryPrompt)
	req2 := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.ops.compare/practice?"+q2.Encode(), nil)
	req2.Header.Set("Authorization", "Bearer "+u.Token)
	w2 := httptest.NewRecorder()
	h.mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("fresh recovery fetch failed %d: %s", w2.Code, w2.Body.String())
	}
	var body2 struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &body2); err != nil || len(body2.Questions) != 1 {
		t.Fatalf("decode recovery 2: %v", err)
	}
	qt2 := body2.Questions[0].Question
	if qt2 == retryPrompt || qt2 == missedQ {
		t.Fatalf("recovery 2 repeated prior prompt %q", qt2)
	}
	m2 := re.FindStringSubmatch(qt2)
	if m2 == nil || m2[1] != m2[3] || m2[2] == m2[4] {
		t.Fatalf("recovery 2 not same-numerator diff-den: %q", qt2)
	}
	aD2, _ := strconv.Atoi(m2[2])
	bD2, _ := strconv.Atoi(m2[4])
	trueSign2 := ">"
	if aD2 > bD2 {
		trueSign2 = "<"
	}
	okRight, xpRight, _ := submit(qt2, trueSign2)
	if !okRight || xpRight < 1 {
		t.Fatalf("fresh correct recovery should progress with >=1 XP, got ok=%v xp=%d", okRight, xpRight)
	}
}

func TestGrade4Stage2Slice2PlaceValueAndSubZeros(t *testing.T) {
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	reg := h.app.eng.GetGeneratorRegistry()
	reg.SetGrade4(true)
	u := h.profile(t, true)

	// 1. All 8 Slice 2 KPs across 5 concepts expose non-empty ThinkPrompt on /kp.
	for _, tc := range []struct {
		cid     string
		wantKPs int
	}{
		{"arith.place.hundreds", 1},
		{"arith.place.thousands", 2},
		{"arith.place.millions", 3},
		{"arith.round.thousands", 2},
		{"arith.sub.zeros", 3},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/kp", nil)
		req.Header.Set("Authorization", "Bearer "+u.Token)
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s /kp failed %d: %s", tc.cid, w.Code, w.Body.String())
		}
		var kpBody struct {
			KPs []struct {
				ThinkPrompt string `json:"think_prompt"`
			} `json:"kps"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &kpBody); err != nil {
			t.Fatalf("%s decode: %v", tc.cid, err)
		}
		if len(kpBody.KPs) != tc.wantKPs {
			t.Fatalf("%s got %d KPs, want %d", tc.cid, len(kpBody.KPs), tc.wantKPs)
		}
		for i, kp := range kpBody.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" {
				t.Fatalf("%s KP %d missing ThinkPrompt", tc.cid, i+1)
			}
		}
	}

	// 2. Slice 1 precision upgrades: frac.basics.equivalent never gives away the multiplier,
	// and arith.dec.compare trailing-zero equality stays in the 8..18% boundary band.
	eqGen, err := reg.Get("frac.basics.equivalent")
	if err != nil {
		t.Fatal(err)
	}
	for _, kp := range []int{0, 1} {
		for i := 0; i < 300; i++ {
			p := eqGen.Generate(generator.GeneratorContext{Difficulty: 0.4, KPOrdinal: kp, Grade4: true})
			if strings.Contains(p.Question, "multiplying numerator and denominator by") {
				t.Fatalf("frac.basics.equivalent kp=%d leaked multiplier in prompt: %q", kp, p.Question)
			}
			if !strings.Contains(p.Question, "with denominator ") {
				t.Fatalf("frac.basics.equivalent kp=%d unexpected prompt: %q", kp, p.Question)
			}
		}
	}
	decGen, err := reg.Get("arith.dec.compare")
	if err != nil {
		t.Fatal(err)
	}
	eqCount := 0
	for i := 0; i < 3000; i++ {
		p := decGen.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: (i % 3) + 1, Grade4: true})
		if p.Answer == "equal to (=)" {
			eqCount++
		}
	}
	if eqCount < 240 || eqCount > 540 {
		t.Fatalf("arith.dec.compare equality share out of 8..18%% band: %d/3000", eqCount)
	}

	// 3. arith.sub.zeros reaches 4-digit across zeros at d=0.6 and excludes worked examples.
	subZGen, err := reg.Get("arith.sub.zeros")
	if err != nil {
		t.Fatal(err)
	}
	fourDigitSub := 0
	for i := 0; i < 600; i++ {
		p := subZGen.Generate(generator.GeneratorContext{Difficulty: 0.6, KPOrdinal: 1, Grade4: true})
		if strings.Contains(p.Question, "400 minus 158") || strings.Contains(p.Question, "3,000 minus 1,458") {
			t.Fatalf("arith.sub.zeros leaked worked example: %q", p.Question)
		}
		if strings.Contains(p.Question, ",00") {
			fourDigitSub++
		}
	}
	if fourDigitSub != 600 {
		t.Fatalf("arith.sub.zeros at d=0.6 expected 600/600 4-digit across zeros, got %d", fourDigitSub)
	}

	// 4. arith.round.thousands reaches 5-digit rounding at d=0.6, includes midpoint ties and excludes worked examples.
	roundGen, err := reg.Get("arith.round.thousands")
	if err != nil {
		t.Fatal(err)
	}
	fiveDigitRound, midpointTies := 0, 0
	for i := 0; i < 800; i++ {
		p := roundGen.Generate(generator.GeneratorContext{Difficulty: 0.6, KPOrdinal: 1, Grade4: true})
		nVal, _ := strconv.Atoi(p.Facts["n"])
		if nVal == 4320 || nVal == 4680 || nVal == 4500 || nVal == 24680 {
			t.Fatalf("arith.round.thousands leaked worked example %d", nVal)
		}
		if nVal >= 10000 {
			fiveDigitRound++
		}
		if nVal%1000 == 500 {
			midpointTies++
		}
	}
	if fiveDigitRound != 800 {
		t.Fatalf("arith.round.thousands at d=0.6 expected 800/800 5-digit prompts, got %d", fiveDigitRound)
	}
	if midpointTies < 45 || midpointTies > 170 {
		t.Fatalf("arith.round.thousands midpoint ties out of range: %d/800", midpointTies)
	}

	// 5. Targeted misconception recovery diagnoses for Slice 2 concepts + comma-formatted numeric acceptance.
	checkDiag := func(name, cid, q, exp, ans string, wantOK bool, wantDiagSub string) {
		t.Helper()
		h.app.eng.SetStudyAnchorBatch(u.ID, cid, map[string]engine.Anchor{
			q: {Answer: exp, Explanation: "Check."},
		})
		res, err := h.app.eng.SubmitStudyAnswer(u.ID, cid, ans, 5.2, q)
		if err != nil {
			t.Fatalf("%s submit failed: %v", name, err)
		}
		if res.Correct != wantOK {
			t.Fatalf("%s correct=%v want %v (ans=%q exp=%q)", name, res.Correct, wantOK, ans, exp)
		}
		if wantDiagSub != "" && !strings.Contains(res.Diagnosis, wantDiagSub) {
			t.Fatalf("%s diagnosis %q missing %q", name, res.Diagnosis, wantDiagSub)
		}
	}

	checkDiag("sub_zeros comma accepted", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "2,367", true, "")
	checkDiag("sub_zeros copier rejected", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "4005 - 1638", false, "")
	checkDiag("sub_zeros flip digits", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "3633", false, "Can 5 ones cover 8? If you reversed")
	checkDiag("sub_zeros forgot reduce thousands", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "3367", false, "1,000 too high")
	checkDiag("sub_zeros middle zero 10", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "2467", false, "9 stays behind, not 10")
	checkDiag("sub_zeros added instead (missing)", "arith.sub.zeros",
		"4,005 minus a number equals 2,367. What is the number? (enter a number)", "1638", "6372", false, "6372 is the sum 4005 + 2367")
	checkDiag("sub_zeros added instead (fundraiser word)", "arith.sub.zeros",
		"A fundraiser has a goal of 4,005 dollars and has raised 1,638 dollars. How many dollars are still needed? (enter a number)", "2367", "5643", false, "brings the amount raised to the goal by subtracting 1638 from 4005.")
	checkDiag("sub_zeros added instead (direct spelled minus)", "arith.sub.zeros",
		"What is 4,005 minus 1,638? (enter a number)", "2367", "5643", false, "asks for 4005 minus 1638")
	// Neither fundraiser nor spelled-out direct subtraction may refer to a "minus sign".
	for _, qText := range []string{
		"A fundraiser has a goal of 4,005 dollars and has raised 1,638 dollars. How many dollars are still needed? (enter a number)",
		"What is 4,005 minus 1,638? (enter a number)",
	} {
		h.app.eng.SetStudyAnchorBatch(u.ID, "arith.sub.zeros", map[string]engine.Anchor{
			qText: {Answer: "2367", Explanation: "Check."},
		})
		resAdd, err := h.app.eng.SubmitStudyAnswer(u.ID, "arith.sub.zeros", "5643", 5.2, qText)
		if err != nil || resAdd.Correct || strings.Contains(strings.ToLower(resAdd.Diagnosis), "minus sign") {
			t.Fatalf("sub_zeros addition diagnosis must not refer to a minus sign for %q: err=%v res=%+v", qText, err, resAdd)
		}
	}

	checkDiag("round_thousands comma accepted", "arith.round.thousands",
		"Round 24,680 to the nearest 1,000.", "25000", "25,000", true, "")
	checkDiag("round_thousands midpoint down", "arith.round.thousands",
		"Round 24,500 to the nearest 1,000.", "25000", "24000", false, "right at the midpoint 24,500")
	checkDiag("round_thousands midpoint rule", "arith.round.thousands",
		"Round 24,500 to the nearest 1,000.", "25000", "24000", false, "midpoint rule")
	h.app.eng.SetStudyAnchorBatch(u.ID, "arith.round.thousands", map[string]engine.Anchor{
		"Round 24,500 to the nearest 1,000.": {Answer: "25000", Explanation: "24,500 sits right at the midpoint between 24,000 and 25,000, so it rounds up to 25,000."},
	})
	midRes, err := h.app.eng.SubmitStudyAnswer(u.ID, "arith.round.thousands", "24000", 5.2, "Round 24,500 to the nearest 1,000.")
	if err != nil || midRes.Correct || strings.Contains(strings.ToLower(midRes.Diagnosis), "round up to 25,000") || !strings.Contains(midRes.Diagnosis, "24,000 and 25,000") {
		t.Fatalf("round_thousands midpoint first cue must keep both bounds without selecting 25,000: err=%v res=%+v", err, midRes)
	}
	checkDiag("round_thousands dropped ten-thousands", "arith.round.thousands",
		"Round 24,680 to the nearest 1,000.", "25000", "5000", false, "Keep the ten-thousands digit")
	checkDiag("round_thousands 29400 wrap guard", "arith.round.thousands",
		"Round 29,400 to the nearest 1,000.", "29000", "9000", false, "not between 9,000 and 10,000")
	checkDiag("round_thousands nearest hundred", "arith.round.thousands",
		"Round 24,680 to the nearest 1,000.", "25000", "24700", false, "hundreds digit (6)")
	checkDiag("round_thousands nearest hundred midpoint", "arith.round.thousands",
		"Round 24,680 to the nearest 1,000.", "25000", "24700", false, "midpoint 24,500")

	checkDiag("place_thousands copier rejected", "arith.place.thousands",
		"In the number 6,519, what is the value of the digit 6?", "6000", "6 * 1000", false, "")
	checkDiag("place_thousands face value", "arith.place.thousands",
		"In the number 6,519, what is the value of the digit 6?", "6000", "6", false, "place unit")
	checkDiag("place_thousands off by 10x", "arith.place.thousands",
		"In the number 6,519, what is the value of the digit 6?", "6000", "600", false, "factor of 10")
	checkDiag("place_millions whole count", "arith.place.millions",
		"How many whole millions are in 3425618? (enter a number)", "3", "3000000", false, "how many whole millions")
	// Wrong non-leading divisor digit (2 divides 4000) must NOT falsely claim 2 is the thousands digit.
	h.app.eng.SetStudyAnchorBatch(u.ID, "arith.place.millions", map[string]engine.Anchor{
		"In the number 64820, what is the value of the digit in the thousands place? (enter a number)": {Answer: "4000", Explanation: "Check."},
	})
	wrongDigitRes, err := h.app.eng.SubmitStudyAnswer(u.ID, "arith.place.millions", "2", 5.2, "In the number 64820, what is the value of the digit in the thousands place? (enter a number)")
	if err != nil || wrongDigitRes.Correct || strings.Contains(wrongDigitRes.Diagnosis, "2 is the digit in the thousands place") {
		t.Fatalf("wrong divisor digit 2 must not be affirmed as thousands digit: err=%v res=%+v", err, wrongDigitRes)
	}
	// Verify arith.round.thousands uses our tailored Grade 4 midpoint explanation via registry.
	rtProb, err := reg.GenerateContext("arith.round.thousands", generator.GeneratorContext{Difficulty: 0.6, KPOrdinal: 1, Grade4: true})
	if err != nil || !strings.Contains(rtProb.Explanation, "midpoint") {
		t.Fatalf("arith.round.thousands registry explanation missing midpoint: err=%v expl=%q", err, rtProb.Explanation)
	}
}

// TestGrade4RoundThousandsMidpointTieRecovery verifies that after missing an
// exact midpoint tie (XX,500) on arith.round.thousands, focus=midpoint_tie
// serves fresh distinct exact ties so a persistent tie-down learner earns 0 XP
// across repeated errors while a fresh correct tie earns +1 XP.
func TestGrade4RoundThousandsMidpointTieRecovery(t *testing.T) {
	h, _ := durableFixture(t, true)
	arithmetic.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	u := h.profile(t, true)
	for _, pre := range []string{"arith.place.tens", "arith.place.hundreds", "arith.place.thousands", "arith.round.hundreds"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
			Streak: 10, Attempts: 10, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
	}

	reNum := regexp.MustCompile(`Round (\d[\d,]*) to the nearest 1,000\.`)
	excluded := []string{"Round 72,500 to the nearest 1,000."}
	seen := map[string]bool{excluded[0]: true}

	for step := 0; step < 4; step++ {
		q := url.Values{}
		q.Set("count", "1")
		q.Set("kp_ordinal", "1")
		q.Set("focus", "midpoint_tie")
		q.Set("seed", strconv.Itoa(8100+step*29))
		for _, ex := range excluded {
			q.Add("exclude", ex)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.round.thousands/practice?"+q.Encode(), nil)
		req.Header.Set("Authorization", "Bearer "+u.Token)
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("midpoint_tie step %d failed %d: %s", step, w.Code, w.Body.String())
		}
		var body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Questions) != 1 {
			t.Fatalf("midpoint_tie step %d bad body: err=%v body=%s", step, err, w.Body.String())
		}
		prompt := body.Questions[0].Question
		if seen[prompt] {
			t.Fatalf("midpoint_tie step %d repeated excluded prompt %q", step, prompt)
		}
		seen[prompt] = true
		excluded = append(excluded, prompt)

		m := reNum.FindStringSubmatch(prompt)
		if m == nil {
			t.Fatalf("midpoint_tie step %d unexpected prompt %q", step, prompt)
		}
		n, err := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
		if err != nil || n%1000 != 500 || n == 4500 {
			t.Fatalf("midpoint_tie step %d must be a fresh exact tie (excluding 4,500), got %q", step, prompt)
		}
		lo := (n / 1000) * 1000
		hi := lo + 1000

		// Steps 0..2: persistent tie-down learner must fail with 0 XP and midpoint diagnosis.
		// Step 3: fresh correct tie must earn +1 XP.
		ans := strconv.Itoa(lo)
		wantOK := false
		if step == 3 {
			ans = strconv.Itoa(hi)
			wantOK = true
		}
		subBody, _ := json.Marshal(map[string]interface{}{
			"concept_id":    "arith.round.thousands",
			"answer":        ans,
			"question":      prompt,
			"elapsed":       5.2,
			"submission_id": "midpoint-tie-step-" + strconv.Itoa(step),
		})
		sreq := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(subBody))
		sreq.Header.Set("Authorization", "Bearer "+u.Token)
		sreq.Header.Set("Content-Type", "application/json")
		sw := httptest.NewRecorder()
		h.mux.ServeHTTP(sw, sreq)
		if sw.Code != http.StatusOK {
			t.Fatalf("step %d submit failed %d: %s", step, sw.Code, sw.Body.String())
		}
		var res struct {
			Correct   bool   `json:"correct"`
			XP        int    `json:"xp"`
			Diagnosis string `json:"diagnosis"`
		}
		if err := json.Unmarshal(sw.Body.Bytes(), &res); err != nil {
			t.Fatalf("step %d decode: %v", step, err)
		}
		if res.Correct != wantOK {
			t.Fatalf("step %d prompt=%q ans=%s correct=%v want %v", step, prompt, ans, res.Correct, wantOK)
		}
		if !wantOK {
			if res.XP != 0 || !strings.Contains(res.Diagnosis, "right at the midpoint") {
				t.Fatalf("step %d wrong tie-down expected 0 XP + midpoint diagnosis, got %+v", step, res)
			}
		} else if res.XP <= 0 {
			t.Fatalf("step %d fresh correct tie expected positive XP, got %+v", step, res)
		}
	}
}

func TestGrade4ParentGuidanceMatchesLiveResumeAndPlacementReconciliation(t *testing.T) {
	h, _ := durableFixture(t, true)
	u := h.profile(t, true)
	now := time.Now().UTC()

	// Seed prerequisites for arith.add.four_digit as provisional placement-seeded so
	// both arith.add.four_digit and sibling unlocked concepts are eligible, and
	// record two diagnostic attempts on arith.mult.double (Lantern).
	dag := h.app.eng.GetDAG()
	fourDigit := dag.Concept("arith.add.four_digit")
	if fourDigit == nil {
		t.Fatal("arith.add.four_digit missing from DAG")
	}
	var seedPrereqs func(studentID, cid string, visited map[string]bool, provisional bool)
	seedPrereqs = func(studentID, cid string, visited map[string]bool, provisional bool) {
		if visited[cid] {
			return
		}
		visited[cid] = true
		c := dag.Concept(cid)
		if c == nil {
			return
		}
		for _, pid := range c.Prerequisites {
			seedPrereqs(studentID, pid, visited, provisional)
			cp := &storage.ConceptProgress{
				StudentID: studentID, ConceptID: pid, Status: string(mastery.StatusPracticing),
				Streak: 0, Attempts: 0, SM2EFactor: 2.5, PlacementSeeded: true, IsProvisional: true,
			}
			if !provisional {
				cp.Status = string(mastery.StatusMastered)
				cp.Streak = 5
				cp.Attempts = 5
				cp.PlacementSeeded = false
				cp.IsProvisional = false
			}
			if err := h.db.UpsertProgress(cp); err != nil {
				t.Fatal(err)
			}
		}
	}
	seedPrereqs(u.ID, "arith.add.four_digit", map[string]bool{}, true)
	seedPrereqs(u.ID, "arith.add.missing_addend", map[string]bool{}, true)

	// A real direct link explains why new work can sit alongside unresolved
	// practice. Do not imply a direct answer or a pass on an inferred skill.
	checkReason := func(pick *scheduler.Recommendation) {
		t.Helper()
		target := dag.Concept(pick.ConceptID)
		if target == nil || !strings.Contains(pick.Detail, "starting check suggests") || strings.Contains(pick.Detail, "mastered") {
			t.Fatalf("expected provisional readiness for %q, got %q", pick.ConceptID, pick.Detail)
		}
		for _, prior := range target.Prerequisites {
			if c := dag.Concept(prior); c != nil && c.Label != "" && strings.Contains(pick.Detail, "“"+c.Label+"”") {
				return
			}
		}
		t.Fatalf("missing direct prerequisite for %q in %q", pick.ConceptID, pick.Detail)
	}
	example := scheduler.RecommendationResponse{Primary: &scheduler.Recommendation{
		Kind: scheduler.KindLearn, ConceptID: "arith.add.four_digit", Detail: upstreamReadyDetail,
	}}
	h.app.refineGrade4RecommendationDetails(u.ID, &example)
	checkReason(example.Primary)

	// Simulate Codex's exact reproduction: learner answered 1 practice item on
	// arith.add.four_digit (putting it in LEARNING with a saved study bookmark)
	// while a sibling concept (e.g. arith.add.missing_addend) is recommended next.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.add.four_digit", Status: string(mastery.StatusPracticing),
		Streak: 0, Attempts: 1, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}

	// Subtest A: Active eligible study bookmark (Adding multi-digit numbers) must match
	// Home Resume in Parent Next, NextReason, Ask at home and remain read-only.
	bmBody, _ := json.Marshal(map[string]any{
		"concept_id": "arith.add.four_digit",
		"kp_index":   0,
		"answered":   1,
		"correct":    0,
		"pending_question": map[string]any{
			"question": "What is 4,260 + 1,484?",
		},
		"draft":      "5644",
		"client_seq": 2,
	})
	putReq := httptest.NewRequest(http.MethodPost, "/api/study/lesson-state", bytes.NewReader(bmBody))
	putReq.Header.Set("Authorization", "Bearer "+u.Token)
	putReq.Header.Set("Content-Type", "application/json")
	putW := httptest.NewRecorder()
	h.mux.ServeHTTP(putW, putReq)
	if putW.Code != http.StatusOK {
		t.Fatalf("save bookmark failed %d: %s", putW.Code, putW.Body.String())
	}

	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	// Record four placement-only diagnostic attempts across 3 concepts (2 Lantern +
	// 2 other Grade 4 topics) plus 1 practice attempt on arith.add.four_digit so we
	// verify both Lantern placement reconciliation and 7-day ActiveTopics (1, not 4).
	for i, p := range []struct{ cid, q string }{
		{productConcept, "What is 4 x 23?"},
		{productConcept, "What is 6 x 25?"},
		{"arith.add.carry", "What is 38 + 47?"},
		{"arith.sub.borrow", "What is 62 - 28?"},
	} {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: p.cid, Source: "diagnostic",
			Question: p.q, Answer: "92", Correct: true, Timestamp: now.Add(-time.Duration(10-i) * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.four_digit", Source: "practice",
		Question: "What is 4,260 + 1,484?", Answer: "5644", Correct: false, Timestamp: now.Add(-3 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	rec, err := h.app.studyChoice(u.ID, nil, h.app.eng.RecommendNextReadOnly)
	if err != nil || rec.Primary == nil {
		t.Fatalf("studyChoice failed: err=%v rec=%+v", err, rec)
	}
	if rec.Primary.Kind == scheduler.KindLearn {
		checkReason(rec.Primary)
	}
	if strings.Contains(rec.Primary.Detail, "everything it needs, you have done") {
		t.Fatalf("Grade 4 recommendation overstated provisional readiness: %q", rec.Primary.Detail)
	}
	homeView, err := h.app.homeFor(u.ID, rec.Primary)
	if err != nil {
		t.Fatalf("homeFor failed: %v", err)
	}
	if homeView.Resume != "study" || homeView.Title != "Adding multi-digit numbers" {
		t.Fatalf("expected live Home to resume Adding multi-digit numbers, got %+v (primary=%+v)", homeView, rec.Primary)
	}

	report, err := h.app.familyRecord(u.ID, true)
	if err != nil {
		t.Fatalf("familyRecord failed: %v", err)
	}
	weekly, ok := report["weekly"].(weeklyEvidence)
	if !ok {
		t.Fatalf("missing weeklyEvidence in report: %T", report["weekly"])
	}
	stance, _ := report["stance"].(*grade4ParentStance)
	strands, _ := report["strands"].([]grade4StrandSummary)
	courseWeekly, _ := report["course_weekly"].(*grade4CourseWeekly)
	if courseWeekly == nil || courseWeekly.PracticeItems != 1 || courseWeekly.ActiveTopics != 1 {
		t.Fatalf("7-day course activity must count 1 practice item across 1 active topic (excluding placement-only topics), got %+v", courseWeekly)
	}

	if weekly.ResumeConceptID != "arith.add.four_digit" || weekly.ResumeTitle != "Adding multi-digit numbers" {
		t.Fatalf("expected weekly resume fields for Adding multi-digit numbers, got %+v", weekly)
	}
	if !strings.HasPrefix(weekly.Next, "Resume “Adding multi-digit numbers” where the learner left off.") {
		t.Fatalf("Parent Next must name live Resume Adding multi-digit numbers first, got %q", weekly.Next)
	}
	if !strings.Contains(weekly.NextReason, "Saved lesson work opens first when returning to Learn.") {
		t.Fatalf("Parent NextReason missing immediate Resume context: %q", weekly.NextReason)
	}
	if rec.Primary.ConceptID != "arith.add.four_digit" {
		if !strings.Contains(weekly.NextReason, "Later in Mathua's queue:") || !strings.Contains(weekly.NextReason, rec.Primary.ConceptTitle) {
			t.Fatalf("Parent NextReason must clearly distinguish later suggestion %q, got %q", rec.Primary.ConceptTitle, weekly.NextReason)
		}
	}
	if strings.Contains(weekly.Next+weekly.NextReason, "everything it needs, you have done") {
		t.Fatalf("Parent copy overstated provisional readiness: next=%q reason=%q", weekly.Next, weekly.NextReason)
	}
	if stance == nil || stance.FocusConceptID != "arith.add.four_digit" || stance.FocusTitle != "Adding multi-digit numbers" {
		t.Fatalf("Ask at home stance must focus on resumed Adding multi-digit numbers, got %+v", stance)
	}

	// Verify reading the report did not mutate the saved bookmark or prune stale review state.
	if err := h.db.UpsertServerSession(grade4ActiveReviewKey, u.ID, "not-json", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.familyRecord(u.ID, true); err != nil {
		t.Fatalf("familyRecord with stale review bookmark failed: %v", err)
	}
	if rawRev, _, foundRev, err := h.db.GetServerSession(grade4ActiveReviewKey, u.ID); err != nil || !foundRev || rawRev != "not-json" {
		t.Fatalf("read-only familyRecord deleted stale review bookmark: err=%v found=%v raw=%q", err, foundRev, rawRev)
	}
	_ = h.db.DeleteServerSession(grade4ActiveReviewKey, u.ID)
	stAfter, err := h.app.loadGrade4LessonState(u.ID)
	if err != nil || stAfter == nil || stAfter.ConceptID != "arith.add.four_digit" || stAfter.Draft != "5644" {
		t.Fatalf("reading parent report mutated bookmark: err=%v st=%+v", err, stAfter)
	}

	// Subtest B: Diagnostic arith.mult.double rows reconcile Multiplication strand
	// without granting independent credit (not 23 not reached yet).
	if weekly.LanternPlacementTimestamp != now.Add(-9*time.Minute).Format(time.RFC3339) {
		t.Errorf("wrong latest starting check time: %q", weekly.LanternPlacementTimestamp)
	}
	if weekly.LanternPlacement != 2 || weekly.Independent != 0 {
		t.Fatalf("expected LanternPlacement=2 and Independent=0, got %+v", weekly)
	}
	foundMult := false
	placementOnly, practiceOnly := 0, 0
	for _, s := range strands {
		placementOnly += s.PlacementOnly
		practiceOnly += s.PracticeOnly
		if s.PlacementOnly+s.PracticeOnly != s.Practiced {
			t.Fatalf("no independent checks yet, expected only placement or practice in %+v", s)
		}
		if s.Strand == "Multiplication, division and factors" {
			foundMult = true
			if s.PlacementOnly != 1 || s.PracticeOnly != 0 || s.NotReached != s.Total-s.Practiced || s.Demonstrated != 0 || s.Retained != 0 {
				t.Fatalf("Multiplication strand must reflect placement-only Lantern without independent credit, got %+v", s)
			}
		}
	}
	if placementOnly != 3 || practiceOnly != 1 {
		t.Fatalf("starting check only=%d practiced=%d, want 3 and 1 topics", placementOnly, practiceOnly)
	}
	if !foundMult {
		t.Fatalf("Multiplication strand missing from %+v", strands)
	}

	// Subtest C: Coexisting Lantern mixed-review gap must NOT read "In this lesson"
	// when resuming a different lesson (Adding multi-digit numbers).
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: productConcept, Source: "quiz",
		Question: "6 × 25 = ?", Answer: "120", Correct: false, Timestamp: now.Add(-5 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	histGap, err := h.db.GetAttemptsForStudent(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	weeklyGap, _, err := h.app.lanternWeeklyWithRec(
		u.ID,
		histGap,
		[]lanternExposure{{Question: "6 × 25 = ?", Mixed: true, ServedAt: now.Add(-5 * time.Minute).UnixNano()}},
		now,
	)
	if err != nil {
		t.Fatalf("lanternWeeklyWithRec with Lantern gap failed: %v", err)
	}
	if strings.Contains(weeklyGap.Next, "In this lesson,") {
		t.Fatalf("Lantern gap must not say 'In this lesson' while resuming Adding multi-digit numbers: %q", weeklyGap.Next)
	}
	if !strings.Contains(weeklyGap.Next, "Separately in Two-digit multiplication,") {
		t.Fatalf("expected explicit Two-digit multiplication gap attribution, got %q", weeklyGap.Next)
	}

	// Subtest D: Higher-priority due review still wins over study bookmark in BOTH Home and Parent report.
	pastDue := now.Add(-24 * time.Hour)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.add.carry", Status: string(mastery.StatusMastered),
		Streak: 5, Attempts: 5, SM2EFactor: 2.5, NextReviewDue: &pastDue, LastReviewed: &pastDue,
	}); err != nil {
		t.Fatal(err)
	}
	recDue, err := h.app.studyChoice(u.ID, nil, h.app.eng.RecommendNextReadOnly)
	if err != nil || recDue.Primary == nil || recDue.Primary.Kind != scheduler.KindReview {
		t.Fatalf("expected due review primary, got err=%v primary=%+v", err, recDue.Primary)
	}
	homeDue, err := h.app.homeFor(u.ID, recDue.Primary)
	if err != nil || homeDue.Resume != "" {
		t.Fatalf("due review must take priority over study bookmark on Home, got err=%v view=%+v", err, homeDue)
	}
	reportDue, err := h.app.familyRecord(u.ID, true)
	if err != nil {
		t.Fatalf("familyRecord with due review failed: %v", err)
	}
	weeklyDue := reportDue["weekly"].(weeklyEvidence)
	if weeklyDue.ResumeConceptID != "" || !strings.HasPrefix(weeklyDue.Next, "Review “") {
		t.Fatalf("due review must take priority over study bookmark in Parent report, got %+v", weeklyDue)
	}

	// Subtest E: Non-provisional prerequisite control uses honest non-provisional detail without upstream phrase.
	u2 := h.profile(t, true)
	seedPrereqs(u2.ID, "arith.add.four_digit", map[string]bool{}, false)
	rec2, err := h.app.studyChoice(u2.ID, nil, h.app.eng.RecommendNextReadOnly)
	if err != nil || rec2.Primary == nil {
		t.Fatalf("studyChoice control failed: err=%v rec=%+v", err, rec2)
	}
	if rec2.Primary.Kind != scheduler.KindLearn || rec2.Primary.Detail != "Ready to start next; prerequisites are in place." {
		t.Fatalf("expected non-provisional KindLearn detail, got kind=%q detail=%q", rec2.Primary.Kind, rec2.Primary.Detail)
	}
}

func TestGrade4ResumePendingQuestionGradesOnceAfterServerRestart(t *testing.T) {
	h, reboot := durableFixture(t, true)
	arithmetic.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	u := h.profile(t, true)

	// Make arith.add.four_digit eligible via mastered prerequisites.
	dag := h.app.eng.GetDAG()
	var seed func(cid string, seen map[string]bool)
	seed = func(cid string, seen map[string]bool) {
		if seen[cid] {
			return
		}
		seen[cid] = true
		c := dag.Concept(cid)
		if c == nil {
			return
		}
		for _, pid := range c.Prerequisites {
			seed(pid, seen)
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: u.ID, ConceptID: pid, Status: string(mastery.StatusMastered),
				Streak: 5, Attempts: 5, SM2EFactor: 2.5,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed("arith.add.four_digit", map[string]bool{})

	// 1. Before restart: fetch KP 1 practice question and save pending bookmark with draft.
	pReq := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=2&kp_ordinal=1", nil)
	pReq.Header.Set("Authorization", "Bearer "+u.Token)
	pW := httptest.NewRecorder()
	h.mux.ServeHTTP(pW, pReq)
	if pW.Code != http.StatusOK {
		t.Fatalf("initial practice fetch failed %d: %s", pW.Code, pW.Body.String())
	}
	var pBody struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(pW.Body.Bytes(), &pBody); err != nil || len(pBody.Questions) == 0 {
		t.Fatalf("decode practice questions failed: err=%v body=%s", err, pW.Body.String())
	}
	pendingQ := pBody.Questions[0].Question
	bmPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.add.four_digit",
		"kp_index":   1,
		"answered":   2,
		"correct":    2,
		"pending_question": map[string]any{
			"question": pendingQ,
		},
		"draft":      "1",
		"client_seq": 4,
	})
	bmReq := httptest.NewRequest(http.MethodPost, "/api/study/lesson-state", bytes.NewReader(bmPayload))
	bmReq.Header.Set("Authorization", "Bearer "+u.Token)
	bmReq.Header.Set("Content-Type", "application/json")
	bmW := httptest.NewRecorder()
	h.mux.ServeHTTP(bmW, bmReq)
	if bmW.Code != http.StatusOK {
		t.Fatalf("save bookmark failed %d: %s", bmW.Code, bmW.Body.String())
	}

	// 2. Full server process restart against the exact same SQLite database.
	h = reboot()
	arithmetic.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)

	// 3. Home Resume points back to Adding multi-digit numbers and bookmark restores exact pendingQ + draft "1".
	view, _ := grade4Home(t, h, u)
	if view.Resume != "study" || view.Title != "Adding multi-digit numbers" {
		t.Fatalf("expected Resume study Adding multi-digit numbers after reboot, got %+v", view)
	}
	lsReq := httptest.NewRequest(http.MethodGet, "/api/study/lesson-state", nil)
	lsReq.Header.Set("Authorization", "Bearer "+u.Token)
	lsW := httptest.NewRecorder()
	h.mux.ServeHTTP(lsW, lsReq)
	if lsW.Code != http.StatusOK {
		t.Fatalf("post-restart lesson-state fetch failed %d: %s", lsW.Code, lsW.Body.String())
	}
	var lsBody struct {
		State struct {
			ConceptID       string `json:"concept_id"`
			Draft           string `json:"draft"`
			PendingQuestion struct {
				Question string `json:"question"`
			} `json:"pending_question"`
		} `json:"state"`
	}
	if err := json.Unmarshal(lsW.Body.Bytes(), &lsBody); err != nil {
		t.Fatalf("decode lesson-state failed: %v", err)
	}
	if lsBody.State.ConceptID != "arith.add.four_digit" || lsBody.State.PendingQuestion.Question != pendingQ || lsBody.State.Draft != "1" {
		t.Fatalf("post-restart bookmark mismatch: got=%+v want concept=arith.add.four_digit q=%q draft=1", lsBody.State, pendingQ)
	}

	// 4. Simulate LearnStepper mounting on Resume and prefetching a fresh practice batch.
	pfReq := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=2&kp_ordinal=1&exclude="+url.QueryEscape(pendingQ), nil)
	pfReq.Header.Set("Authorization", "Bearer "+u.Token)
	pfW := httptest.NewRecorder()
	h.mux.ServeHTTP(pfW, pfReq)
	if pfW.Code != http.StatusOK {
		t.Fatalf("post-restart prefetch failed %d: %s", pfW.Code, pfW.Body.String())
	}

	// 5. Clicking Check on the restored pre-restart pendingQ must grade (HTTP 200, NOT 409)
	// and must grade once on duplicate submission_id replay.
	subPayload, _ := json.Marshal(map[string]any{
		"concept_id":    "arith.add.four_digit",
		"answer":        "1",
		"question":      pendingQ,
		"elapsed":       6.0,
		"submission_id": "post-restart-check-1",
	})
	submitOnce := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(subPayload))
		req.Header.Set("Authorization", "Bearer "+u.Token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		return w
	}
	w1 := submitOnce()
	if w1.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 grading restored question after restart, got %d: %s", w1.Code, w1.Body.String())
	}
	w2 := submitOnce()
	if w2.Code != http.StatusOK {
		t.Fatalf("idempotent replay after restart failed %d: %s", w2.Code, w2.Body.String())
	}
	atts, err := h.db.GetAttemptsForStudent(u.ID)
	if err != nil || len(atts) != 1 {
		t.Fatalf("expected exactly 1 durable attempt after grade + replay, err=%v n=%d", err, len(atts))
	}

	// 6. Unanchored question still returns HTTP 409 (no grading bypass).
	bogusPayload, _ := json.Marshal(map[string]any{
		"concept_id":    "arith.add.four_digit",
		"answer":        "9999",
		"question":      "Never served unanchored addition question",
		"elapsed":       5.0,
		"submission_id": "post-restart-bogus-1",
	})
	bReq := httptest.NewRequest(http.MethodPost, "/api/study/answer", bytes.NewReader(bogusPayload))
	bReq.Header.Set("Authorization", "Bearer "+u.Token)
	bReq.Header.Set("Content-Type", "application/json")
	bW := httptest.NewRecorder()
	h.mux.ServeHTTP(bW, bReq)
	if bW.Code != http.StatusConflict {
		t.Fatalf("expected HTTP 409 for unanchored question (no bypass), got %d: %s", bW.Code, bW.Body.String())
	}
}

func TestGrade4ParentCopyCleanMathAndPlacementOnlyPracticeDetail(t *testing.T) {
	// 1. Every Grade 4 Ask-at-home / DiagramAlt source string must clean to plain
	// text without raw LaTeX braces, backslashes or markdown bold markers.
	for cid, spec := range grade4ReviewedLessons {
		if len(spec.KPs) > 0 && strings.TrimSpace(spec.KPs[0].ThinkPrompt) != "" {
			got := cleanParentMathText(spec.KPs[0].ThinkPrompt)
			for _, bad := range []string{"{", "}", `\`, "**"} {
				if strings.Contains(got, bad) {
					t.Errorf("%s ThinkPrompt leaked %q after cleanParentMathText: %q", cid, bad, got)
				}
			}
		}
		if strings.TrimSpace(spec.DiagramAlt) != "" {
			got := cleanParentMathText(spec.DiagramAlt)
			for _, bad := range []string{"{", "}", `\`, "**"} {
				if strings.Contains(got, bad) {
					t.Errorf("%s DiagramAlt leaked %q after cleanParentMathText: %q", cid, bad, got)
				}
			}
		}
	}
	subSpec, ok := grade4LessonSpecFor("arith.sub.zeros")
	if !ok || len(subSpec.KPs) == 0 {
		t.Fatal("missing arith.sub.zeros lesson spec")
	}
	subAsk := cleanParentMathText(subSpec.KPs[0].ThinkPrompt)
	if !strings.Contains(subAsk, "3,000") || !strings.Contains(subAsk, "1,458") || strings.Contains(subAsk, "{,}") {
		t.Fatalf("arith.sub.zeros Ask at home must render plain 3,000 and 1,458, got %q", subAsk)
	}
	if got := cleanParentMathText(`$90^{\circ}$ and **$3{,}000$** for \$150 with $\frac{1{,}000}{2}$`); got != "90° and 3,000 for $150 with 1,000/2" {
		t.Fatalf("cleanParentMathText direct check = %q", got)
	}

	// 2. Placement-only KindPractice (Attempts == 0, PlacementSeeded == true) must
	// not claim "has not stuck yet" in Grade 4 mode, while genuinely practiced
	// topics (Attempts > 0) keep upstream practice wording and flag-off is unchanged.
	h, _ := durableFixture(t, true)
	u := h.profile(t, true)
	now := time.Now().UTC()
	dag := h.app.eng.GetDAG()
	var seedPrereqs func(cid string, seen map[string]bool)
	seedPrereqs = func(cid string, seen map[string]bool) {
		if seen[cid] {
			return
		}
		seen[cid] = true
		c := dag.Concept(cid)
		if c == nil {
			return
		}
		for _, pid := range c.Prerequisites {
			seedPrereqs(pid, seen)
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: u.ID, ConceptID: pid, Status: string(mastery.StatusMastered),
				Streak: 5, Attempts: 5, SM2EFactor: 2.5,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	seedPrereqs("frac.ops.compare", map[string]bool{})
	seedPrereqs("arith.sub.zeros", map[string]bool{})
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "frac.ops.compare", Status: string(mastery.StatusLearning),
		WeaknessScore: 0.35, Attempts: 0, PlacementSeeded: true, SM2EFactor: 2.5, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	// Save an active bookmark on arith.sub.zeros so Parent Next names Resume first
	// and lists placement-only frac.ops.compare in "Later in Mathua's queue" while
	// Ask at home renders arith.sub.zeros.
	bmPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.zeros",
		"kp_index":   0,
		"answered":   2,
		"correct":    1,
		"draft":      "12",
		"client_seq": 3,
	})
	bmReq := httptest.NewRequest(http.MethodPost, "/api/study/lesson-state", bytes.NewReader(bmPayload))
	bmReq.Header.Set("Authorization", "Bearer "+u.Token)
	bmReq.Header.Set("Content-Type", "application/json")
	bmW := httptest.NewRecorder()
	h.mux.ServeHTTP(bmW, bmReq)
	if bmW.Code != http.StatusOK {
		t.Fatalf("save bookmark failed %d: %s", bmW.Code, bmW.Body.String())
	}

	// Verify live studyChoice -> RecommendNextReadOnly selects placement-only
	// frac.ops.compare as KindPractice with the faithful Grade 4 detail.
	rec, err := h.app.studyChoice(u.ID, nil, h.app.eng.RecommendNextReadOnly)
	if err != nil || rec.Primary == nil {
		t.Fatalf("studyChoice failed: err=%v rec=%+v", err, rec)
	}
	if rec.Primary.ConceptID != "frac.ops.compare" || rec.Primary.Kind != scheduler.KindPractice {
		t.Fatalf("expected primary KindPractice frac.ops.compare, got %+v", rec.Primary)
	}
	if rec.Primary.Detail != "Ready for focused practice." {
		t.Fatalf("placement-only KindPractice detail = %q, want neutral practice copy", rec.Primary.Detail)
	}

	report, err := h.app.familyRecord(u.ID, true)
	if err != nil {
		t.Fatalf("familyRecord failed: %v", err)
	}
	weekly := report["weekly"].(weeklyEvidence)
	stance, _ := report["stance"].(*grade4ParentStance)
	if !strings.Contains(weekly.NextReason, "Practice “Comparing fractions”") ||
		!strings.Contains(weekly.NextReason, "Ready for focused practice") || strings.Contains(weekly.NextReason, "Suggested from the starting check") {
		t.Fatalf("Parent NextReason must positively emit placement-only queue wording for Comparing fractions, got %q", weekly.NextReason)
	}
	if strings.Contains(weekly.NextReason, "has not stuck yet") {
		t.Fatalf("Parent NextReason overclaimed on placement-only topic: %q", weekly.NextReason)
	}
	if stance == nil || stance.FocusConceptID != "arith.sub.zeros" {
		t.Fatalf("expected Ask at home focus arith.sub.zeros, got %+v", stance)
	}
	if !strings.Contains(stance.Ask, "3,000") || !strings.Contains(stance.Ask, "1,458") || strings.Contains(stance.Ask, "{,}") {
		t.Fatalf("Parent Ask at home leaked raw LaTeX braces: %q", stance.Ask)
	}

	// Control A: genuinely flag-off server against the exact same placement-only
	// row (Attempts == 0, PlacementSeeded == true) leaves upstream detail untouched.
	sOff := &Server{repo: h.db, eng: h.app.eng, grade4: false}
	if sOff.grade4 {
		t.Fatal("expected flag-off server control to have grade4 == false")
	}
	offResp := scheduler.RecommendationResponse{
		Primary: &scheduler.Recommendation{
			ConceptID:    "frac.ops.compare",
			ConceptTitle: "Comparing fractions",
			Kind:         scheduler.KindPractice,
			Detail:       upstreamPracticeDetail,
		},
	}
	sOff.refineGrade4RecommendationDetails(u.ID, &offResp)
	if offResp.Primary.Detail != upstreamPracticeDetail {
		t.Fatalf("flag-off refine modified detail: got %q want %q", offResp.Primary.Detail, upstreamPracticeDetail)
	}

	// Control B: genuinely practiced topic (Attempts > 0) keeps upstream practice detail.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "frac.ops.compare", Status: string(mastery.StatusLearning),
		WeaknessScore: 0.35, Attempts: 2, PlacementSeeded: true, SM2EFactor: 2.5, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	practicedResp := scheduler.RecommendationResponse{
		Primary: &scheduler.Recommendation{
			ConceptID:    "frac.ops.compare",
			ConceptTitle: "Comparing fractions",
			Kind:         scheduler.KindPractice,
			Detail:       upstreamPracticeDetail,
		},
	}
	h.app.refineGrade4RecommendationDetails(u.ID, &practicedResp)
	if practicedResp.Primary.Detail != upstreamPracticeDetail {
		t.Fatalf("practiced topic detail changed unexpectedly: got %q want %q", practicedResp.Primary.Detail, upstreamPracticeDetail)
	}
}

type deterministicCircleTurnGen struct {
	calls int
}

func (g *deterministicCircleTurnGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	g.calls++
	if g.calls == 1 {
		// Same stem as prior correct attempt, with shuffled A)-D) choices.
		return generator.Problem{
			Question:    "An angle turns through 1/4 of a circle. How many degrees is that turn?\n\nA) 45\nB) 90\nC) 180\nD) 120",
			Answer:      "90",
			Explanation: "One quarter of 360 degrees is 90 degrees.",
		}
	}
	return generator.Problem{
		Question:    "An angle turns through 3/4 of a circle. How many degrees is that turn?\n\nA) 180\nB) 270\nC) 90\nD) 300",
		Answer:      "270",
		Explanation: "Three quarters of 360 degrees is 270 degrees.",
	}
}

func TestGrade4ReviewStemDedupAndFreshnessContrast(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	const cid = "geo.basic.angle_measure"
	const stem1 = "An angle turns through 1/4 of a circle. How many degrees is that turn?"
	const stem1OrderA = stem1 + "\n\nA) 90\nB) 45\nC) 120\nD) 180"
	const stem1OrderB = stem1 + "\n\nA) 45\nB) 90\nC) 180\nD) 120"
	const stem2 = "An angle turns through 3/4 of a circle. How many degrees is that turn?"
	const stem2OrderA = stem2 + "\n\nA) 180\nB) 270\nC) 90\nD) 300"

	// Part A: NextReviewQuestion must deduplicate by QuestionStem, not raw MC text,
	// skipping a shuffled-option repeat of a previously correct stem.
	uDedup := h.profile(t, true)
	past := time.Now().UTC().Add(-8 * 24 * time.Hour)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: uDedup.ID, ConceptID: cid, Status: string(mastery.StatusMastered),
		Attempts: 4, Streak: 4, SM2EFactor: 2.5,
		MasteredAt: &past, LastReviewed: &past, LastAttempted: &past, NextReviewDue: &past,
	}); err != nil {
		t.Fatal(err)
	}
	sessPrior, err := h.db.CreateSession(uDedup.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessPrior.ID, StudentID: uDedup.ID, ConceptID: cid, Source: "review",
		Question: stem1OrderA, Answer: "90", Expected: "90", Correct: true, Timestamp: past,
	}); err != nil {
		t.Fatal(err)
	}
	gen := &deterministicCircleTurnGen{}
	dedupReg := generator.NewRegistry()
	if err := dedupReg.Register(cid, gen); err != nil {
		t.Fatalf("register deterministic generator: %v", err)
	}
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	dedupEng := engine.New(h.db, dag, dedupReg, nil, nil)
	sessNow, err := h.db.CreateSession(uDedup.ID)
	if err != nil {
		t.Fatal(err)
	}
	served, err := dedupEng.NextReviewQuestion(sessNow.ID, uDedup.ID)
	if err != nil || served == nil {
		t.Fatalf("NextReviewQuestion failed: q=%+v err=%v", served, err)
	}
	gotStem := generator.QuestionStem(served.Question)
	t.Logf("review freshness choice: draws=%d displayed_stem=%q", gen.calls, gotStem)
	if gen.calls < 2 || gotStem != stem2 {
		t.Fatalf("NextReviewQuestion served shuffled repeat instead of fresh stem: draws=%d got=%q want=%q", gen.calls, gotStem, stem2)
	}

	// Part B: Deterministic reporting contrast preserving fresh-evidence thresholds.
	// Learner A: 2 independent correct attempts on the SAME stem with shuffled options -> stays limited.
	// Learner B: 2 independent correct attempts on genuinely fresh stems 8 days apart -> reaches retained.
	recordIndependent := func(studentID string, q1, a1 string, t1 time.Time, q2, a2 string, t2 time.Time) reviewedTopicSummary {
		s, err := h.db.CreateSession(studentID)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range []struct {
			q, a string
			ts   time.Time
		}{{q1, a1, t1}, {q2, a2, t2}} {
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: s.ID, StudentID: studentID, ConceptID: cid, Source: "review",
				Question: item.q, Answer: item.a, Expected: item.a, Correct: true, Timestamp: item.ts,
			}); err != nil {
				t.Fatal(err)
			}
		}
		history, err := h.db.GetAttemptsForStudent(studentID)
		if err != nil {
			t.Fatal(err)
		}
		topics := grade4TopicCoverage(history, time.Now().UTC())
		for _, tr := range topics {
			if tr.ConceptID == cid {
				return tr
			}
		}
		t.Fatalf("concept %s missing from grade4TopicCoverage", cid)
		return reviewedTopicSummary{}
	}

	now := time.Now().UTC()
	uShuffled := h.profile(t, true)
	trShuffled := recordIndependent(uShuffled.ID, stem1OrderA, "90", now.Add(-8*24*time.Hour), stem1OrderB, "90", now)
	if trShuffled.Status != "limited" || trShuffled.Independent != 2 || trShuffled.Correct != 2 {
		t.Fatalf("shuffled-option repeat must stay limited (2/2), got %+v", trShuffled)
	}

	uFresh := h.profile(t, true)
	trFresh := recordIndependent(uFresh.ID, stem1OrderA, "90", now.Add(-8*24*time.Hour), stem2OrderA, "270", now)
	if trFresh.Status != "retained" || trFresh.Independent != 2 || trFresh.Correct != 2 {
		t.Fatalf("fresh delayed distinct stems must reach retained (2/2), got %+v", trFresh)
	}
}
