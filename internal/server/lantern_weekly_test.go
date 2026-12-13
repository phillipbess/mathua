package server

import (
	"regexp"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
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
