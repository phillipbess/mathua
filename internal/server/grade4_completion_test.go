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
	t.Run("restored_profile_preserves_all_seven_boundary_states_across_restart", verifyCrossGradeBoundaryPreservation)
}

// verifyCrossGradeBoundaryPreservation checks FIVE-GAP-PLAN §5: a single restored
// profile holding all seven evidence states simultaneously survives restart and
// read-only Home, Sky, parent and lesson-state inspection with exact attempt and
// star counts, preserved drafts, preserved review dates and zero advancement.
func verifyCrossGradeBoundaryPreservation(t *testing.T) {
	hB, reopen := durableFixture(t, true)
	_, ownerTok, learner := createExplainabilityOwnerAndLearner(t, hB, "cont_owner", "Continuity Learner")
	sess, err := hB.db.CreateSession(learner.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	tenDaysAgo := now.AddDate(0, 0, -10)
	overdue := now.AddDate(0, 0, -3)

	// 1. Placement-only (arith.place.tens)
	if err := hB.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: learner.ID, ConceptID: "arith.place.tens", Status: "PRACTICING",
		PlacementSeeded: true, IsProvisional: true, Streak: 0, Attempts: 1, LastAttempted: &now, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: learner.ID, ConceptID: "arith.place.tens",
		Question: "In 47, what is the value of 4?", Answer: "40", Expected: "40", Correct: true, Source: "diagnostic", Timestamp: now.Add(-4 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	// 2. Practice-only (arith.add.double)
	if err := hB.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: learner.ID, ConceptID: "arith.add.double", Status: "LEARNING",
		Streak: 2, Attempts: 2, LastAttempted: &now, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	for idx, q := range [][2]string{{`\(24 + 31 = ?\)`, "55"}, {`\(41 + 15 = ?\)`, "56"}} {
		if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: learner.ID, ConceptID: "arith.add.double",
			Question: q[0], Answer: q[1], Expected: q[1], Correct: true, Source: "practice", Timestamp: now.Add(-time.Duration(3-idx) * time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}
	// 3. Demonstrated (arith.add.carry: 3 distinct independent quiz passes today)
	for idx, q := range [][2]string{{`\(28 + 15 = ?\)`, "43"}, {`\(37 + 16 = ?\)`, "53"}, {`\(49 + 24 = ?\)`, "73"}} {
		if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: learner.ID, ConceptID: "arith.add.carry",
			Question: q[0], Answer: q[1], Expected: q[1], Correct: true, Source: "quiz", Timestamp: now.Add(-time.Duration(30-idx) * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	// 4. Retained (arith.sub.single: 3 distinct passes spanning 10 days with delayed review)
	for idx, item := range []struct {
		q, a, src string
		ts        time.Time
	}{
		{`\(9 - 4 = ?\)`, "5", "quiz", tenDaysAgo},
		{`\(8 - 3 = ?\)`, "5", "quiz", tenDaysAgo.Add(time.Minute)},
		{`\(7 - 2 = ?\)`, "5", "review", now.Add(-20 * time.Minute)},
	} {
		if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: learner.ID, ConceptID: "arith.sub.single",
			Question: item.q, Answer: item.a, Expected: item.a, Correct: true, Source: item.src, Timestamp: item.ts.Add(time.Duration(idx) * time.Second),
		}); err != nil {
			t.Fatal(err)
		}
	}
	// 5. Old star + recent miss (arith.mult.concept)
	for idx, item := range []struct {
		q, a, exp string
		ok        bool
		ts        time.Time
	}{
		{"3 groups of 4", "12", "12", true, tenDaysAgo},
		{"4 groups of 5", "20", "20", true, tenDaysAgo.Add(time.Minute)},
		{"5 groups of 6", "30", "30", true, tenDaysAgo.Add(2 * time.Minute)},
		{"6 groups of 4", "20", "24", false, now.Add(-10 * time.Minute)},
	} {
		if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: learner.ID, ConceptID: "arith.mult.concept",
			Question: item.q, Answer: item.a, Expected: item.exp, Correct: item.ok, Source: "quiz", Timestamp: item.ts.Add(time.Duration(idx) * time.Second),
		}); err != nil {
			t.Fatal(err)
		}
	}
	// 6. Unfinished lesson with saved draft (arith.div.long)
	familyRequest(t, hB, learner, "POST", "/api/study/lesson-state",
		`{"concept_id":"arith.div.long","answered":1,"correct":1,"kp_index":0,"client_seq":7,"pending_question":{"question":"What is 6048 / 6?"},"draft":"108"}`, 200)
	// 7. Overdue review (arith.place.hundreds)
	if err := hB.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: learner.ID, ConceptID: "arith.place.hundreds", Status: "MASTERED",
		Streak: 3, Attempts: 3, MasteredAt: &tenDaysAgo, LastAttempted: &tenDaysAgo, LastReviewed: &tenDaysAgo, NextReviewDue: &overdue, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}

	snap := func(phase string) (attempts int, litStars, goldenStars int, tiers map[string]string, dueCount int, draft string, statuses map[string]string, badge string) {
		t.Helper()
		_, prim := grade4Home(t, hB, learner)
		sky, err := hB.app.buildGrade4Sky(learner.ID, now)
		if err != nil {
			t.Fatal(err)
		}
		tiers = map[string]string{}
		for _, star := range sky.Stars {
			tiers[star.ConceptID] = star.Tier
		}
		code, evBody, raw := vcHTTP(t, hB.mux, ownerTok, "POST", "/api/admin/lantern/evidence", fmt.Sprintf(`{"student_id":%q}`, learner.ID))
		if code != 200 {
			t.Fatalf("%s parent evidence failed (%d): %s", phase, code, raw)
		}
		statuses = map[string]string{}
		if topics, ok := evBody["topics"].([]any); ok {
			for _, item := range topics {
				m, _ := item.(map[string]any)
				cid, _ := m["concept_id"].(string)
				st, _ := m["status"].(string)
				statuses[cid] = st
			}
		}
		weekly, _ := evBody["weekly"].(map[string]any)
		if dc, ok := weekly["due_review_count"].(float64); ok {
			dueCount = int(dc)
		}
		lsRaw := familyRequest(t, hB, learner, "GET", "/api/study/lesson-state?concept=arith.div.long", "", 200)
		if strings.Contains(lsRaw, `"draft":"108"`) {
			draft = "108"
		}
		// Count attempts AFTER all read-only visits so any unintended write is caught.
		rows, err := hB.db.GetAttemptsForStudent(learner.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(rows), sky.LitStars, sky.GoldenStars, tiers, dueCount, draft, statuses, prim.Badge
	}

	a1, s1, g1, t1, d1, dr1, st1, b1 := snap("before-restart")
	hB = reopen()
	a2, s2, g2, t2, d2, dr2, st2, b2 := snap("after-restart")
	if a1 != 13 || a2 != 13 {
		t.Fatalf("expected exactly 13 persisted attempts before/after restore, got before=%d after=%d", a1, a2)
	}
	// Exactly 3 lit stars (demonstrated carry, retained sub.single golden, old-star mult.concept);
	// placement-only, practice-only, unfinished draft and unattempted overdue rows must NOT light stars.
	if s1 != 3 || s2 != 3 || g1 != 1 || g2 != 1 {
		t.Fatalf("expected 3 lit / 1 golden star, got before=(%d/%d) after=(%d/%d)", s1, g1, s2, g2)
	}
	for cid, wantLit := range map[string]bool{
		"arith.add.carry":      true,
		"arith.sub.single":     true,
		"arith.mult.concept":   true,
		"arith.place.tens":     false,
		"arith.add.double":     false,
		"arith.div.long":       false,
		"arith.place.hundreds": false,
	} {
		isLit1 := t1[cid] == "starlit" || t1[cid] == "golden"
		isLit2 := t2[cid] == "starlit" || t2[cid] == "golden"
		if isLit1 != wantLit || isLit2 != wantLit {
			t.Fatalf("star %s tier before=%q after=%q, wantLit=%v", cid, t1[cid], t2[cid], wantLit)
		}
	}
	if d1 != d2 || d2 < 1 || dr1 != "108" || dr2 != "108" || b1 != b2 {
		t.Fatalf("restore altered boundary state: before=(due=%d draft=%q badge=%q) after=(due=%d draft=%q badge=%q)",
			d1, dr1, b1, d2, dr2, b2)
	}
	if b2 == "Grade 4 course complete" {
		t.Fatalf("partial profile falsely claimed course complete: %q", b2)
	}
	pDue, err := hB.db.GetProgress(learner.ID, "arith.place.hundreds")
	if err != nil || pDue == nil || pDue.NextReviewDue == nil || pDue.NextReviewDue.Unix() != overdue.Unix() ||
		pDue.MasteredAt == nil || pDue.MasteredAt.Unix() != tenDaysAgo.Unix() ||
		pDue.LastReviewed == nil || pDue.LastReviewed.Unix() != tenDaysAgo.Unix() {
		t.Fatalf("overdue review dates shifted across restart: got %+v want due=%v mastered=%v", pDue, overdue, tenDaysAgo)
	}
	for cid, want := range map[string]string{
		"arith.place.tens":   "placement",
		"arith.add.double":   "practiced",
		"arith.add.carry":    "demonstrated",
		"arith.sub.single":   "retained",
		"arith.mult.concept": "needs_check",
	} {
		if st1[cid] != want || st2[cid] != want {
			t.Fatalf("topic %s status before=%q after=%q, want %q", cid, st1[cid], st2[cid], want)
		}
	}
}
