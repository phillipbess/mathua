package server

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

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
		h, _ := durableFixture(t, enabled)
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
		hasTally := false
		for _, id := range captured {
			if id == "arith.place.tally" {
				hasTally = true
			}
		}
		if enabled && (len(captured) != 1+len(grade4ExcludedConcepts) || !hasTally) {
			t.Fatalf("expected all %d off-grade concepts excluded when enabled, got %v", len(grade4ExcludedConcepts), captured)
		}
		if !enabled && len(captured) != 1 {
			t.Fatalf("flag-off must keep caller exclude unchanged, got %v", captured)
		}
	}
}
