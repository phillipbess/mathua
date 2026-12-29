package server

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Scheduler credit is useful for reaching the quiet queue. It is never an
// answer record. Deliberately grant every topic access without lighting a star.
func quietQueueLearner(t *testing.T, h *restartHost) restartIdentity {
	t.Helper()
	who := h.profile(t, true)
	now := time.Now().UTC().Add(-time.Minute)
	due := now.AddDate(0, 0, 20)
	for _, c := range h.app.eng.GetDAG().Order() {
		if !concepts.IsGrade4Approved(c.ID) {
			continue
		}
		if err := h.db.UpsertProgress(&storage.ConceptProgress{StudentID: who.ID, ConceptID: c.ID, Status: "MASTERED", Streak: 3, Attempts: 5, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &due}); err != nil {
			t.Fatal(err)
		}
	}
	return who
}

func TestGrade4QuietQueueResumeSentinel(t *testing.T) {
	h, reopen := durableFixture(t, true)
	who := quietQueueLearner(t, h)
	const plots = "stat.data.line_plot"
	const division = "arith.div.long"
	familyRequest(t, h, who, "POST", "/api/study/lesson-state", `{"concept_id":"stat.data.line_plot","answered":2,"correct":1,"kp_index":1,"client_seq":10,"pending_question":{"question":"How many X marks are there?"},"draft":"3"}`, 200)
	familyRequest(t, h, who, "POST", "/api/study/lesson-state", `{"concept_id":"arith.div.long","answered":1,"client_seq":11,"pending_question":{"question":"What is 6048 / 6?"},"draft":"108"}`, 200)
	check := func(want string, pending int) {
		t.Helper()
		home, p := grade4Home(t, h, who)
		if p.ID != "graph" {
			t.Fatalf("fixture needs empty queue, got %s (%s)", p.ID, p.ConceptID)
		}
		sky, err := h.app.buildGrade4Sky(who.ID, time.Now())
		if err != nil || sky.LitStars != 0 || sky.TotalStars != 74 {
			t.Fatalf("saved work must earn no stars: %v", err)
		}
		n := 0
		for _, star := range sky.Stars {
			if star.LessonSaved {
				n++
				if star.Tier != "charted" || !star.Unlocked || (star.ConceptID != plots && star.ConceptID != division) {
					t.Errorf("unexpected saved topic %+v", star)
				}
			}
		}
		if n != pending {
			t.Errorf("Sky shows %d saved lessons, want %d", n, pending)
		}
		report, err := h.app.lanternWeekly(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		if want != "" {
			if home.Resume != "study" || home.Href != "/learn?concept="+want || report.ResumeConceptID != want || home.Title == "" || home.Title != report.ResumeTitle {
				t.Errorf("saved %s missing or inconsistent: home %q %q report %q", want, home.Resume, home.Href, report.Next)
			}
		} else if home.Resume != "" || report.ResumeConceptID != "" || p.Badge == "Grade 4 course complete" || strings.Contains(p.Detail, "mastered") || !strings.Contains(report.Next, p.Detail) || !strings.Contains(p.Detail, "on your own") {
			t.Errorf("unsupported completion claim after practice: %q %q report %q", p.Badge, p.Detail, report.Next)
		}
	}
	check(division, 2)
	familyRequest(t, h, who, "DELETE", "/api/study/lesson-state?concept=arith.div.long&client_seq=12&round=finished", "", 200)
	h = reopen()
	completed := auditDecodeMap(t, familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept="+division, "", 200))
	ended, _ := completed["round_finished_at"].(string)
	if stamp, err := time.Parse(time.RFC3339, ended); err != nil || time.Since(stamp) > time.Minute || completed["active"] != false || completed["state"] != nil {
		t.Errorf("lost the finished round across restart: %+v", completed)
	}
	check(plots, 1)
	if raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept=stat.data.line_plot", "", 200); !strings.Contains(raw, `"draft":"3"`) {
		t.Fatal("quiet queue removed saved work")
	}
	familyRequest(t, h, who, "DELETE", "/api/study/lesson-state?concept=stat.data.line_plot&client_seq=13", "", 200)
	check("", 0)
	if raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept="+plots, "", 200); strings.Contains(raw, "round_finished_at") {
		t.Fatal("ordinary bookmark clearing must not assert lesson completion")
	}
	familyRequest(t, h, who, "POST", "/api/study/lesson-state", `{"concept_id":"arith.div.long","answered":1,"client_seq":14,"pending_question":{"question":"What is 888 / 8?"},"draft":"11","round_finished":true}`, 200)
	familyRequest(t, h, who, "DELETE", "/api/study/lesson-state?concept="+division+"&client_seq=12&round=finished", "", 200)
	if raw := familyRequest(t, h, who, "GET", "/api/study/lesson-state?concept="+division, "", 200); strings.Contains(raw, "round_finished") || !strings.Contains(raw, `"draft":"11"`) {
		t.Fatal("stale completion displaced a new round")
	}
	rows, err := h.db.GetAttemptsForStudent(who.ID)
	if err != nil || len(rows) != 0 {
		t.Fatalf("read-only visits changed attempts: %v", err)
	}
}

func TestGrade4CourseCompletionEvidenceSentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := quietQueueLearner(t, h)
	session, err := h.db.CreateSession(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	when := time.Now().UTC().Add(-time.Hour)
	add := func(cid, q, answer, expected string) {
		t.Helper()
		when = when.Add(time.Second)
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: who.ID, ConceptID: cid, Source: "quiz", Question: q, Expected: expected, Answer: answer, Correct: answer == expected, Timestamp: when}); err != nil {
			t.Fatal(err)
		}
	}
	reg := generator.NewRegistry()
	genall.Register(reg)
	for _, topic := range grade4ReviewedTopicOrder {
		seen := map[string]bool{}
		for i := 0; i < 100 && len(seen) < 3; i++ {
			p, err := reg.GenerateContext(topic.id, generator.GeneratorContext{Grade4: true, KPOrdinal: 0, Seed: int64(6800 + i), Difficulty: 0.6})
			if err != nil {
				t.Fatalf("generate %s: %v", topic.id, err)
			}
			key := grade4TopicItemKey(p.Question)
			if seen[key] || key == "" || !engine.Grade4IndependentEvidenceQualifies(topic.id, p.Question) {
				continue
			}
			seen[key] = true
			add(topic.id, p.Question, p.Answer, p.Answer)
		}
		if len(seen) != 3 {
			t.Fatalf("need 3 distinct checks for %s", topic.id)
		}
	}
	_, before := grade4Home(t, h, who)
	if before.Badge == "Grade 4 course complete" || strings.Contains(before.Detail, "mastered") {
		t.Errorf("73 standard topics cannot cover Lantern: %s", before.Detail)
	}
	for _, f := range []quiz.LanternForm{quiz.LanternForms[0], quiz.LanternForms[4], quiz.LanternForms[8]} {
		value := fmt.Sprint(f.Rows * f.Width)
		if f.Dimension == quiz.Reasoning {
			value = fmt.Sprintf("(%d x %d) + (%d x %d)", f.Rows, f.Width-f.Width%10, f.Rows, f.Width%10)
		}
		add(productConcept, f.Prompt(), value, value)
	}
	sky, err := h.app.buildGrade4Sky(who.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sky.LitStars != 74 {
		t.Fatalf("positive control needs 74 independent stars, got %d", sky.LitStars)
	}
	_, complete := grade4Home(t, h, who)
	if complete.Badge != "Grade 4 course complete" || !strings.Contains(complete.Detail, "parent decision") {
		t.Fatalf("fully evidenced control: %q %q", complete.Badge, complete.Detail)
	}
	add("arith.add.single", "4 + 5 = ?", "8", "9")
	_, recheck := grade4Home(t, h, who)
	if recheck.Badge == "Grade 4 course complete" || strings.Contains(recheck.Detail, "mastered") || !strings.Contains(recheck.Detail, "fresh check") {
		t.Errorf("old stars hid recent miss: %q %q", recheck.Badge, recheck.Detail)
	}
}
