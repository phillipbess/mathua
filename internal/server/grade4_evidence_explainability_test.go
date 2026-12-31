package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func createExplainabilityOwnerAndLearner(t *testing.T, h *restartHost, ownerUser, learnerName string) (ownerID, ownerTok string, learner restartIdentity) {
	t.Helper()
	code, ownBody, ownRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/signup",
		fmt.Sprintf(`{"username":%q,"email":%q,"password":"PreviewPass123!Aa","name":"Parent"}`, ownerUser, ownerUser+"@local.test"))
	if code != 200 {
		t.Fatalf("owner signup failed (%d): %s", code, ownRaw)
	}
	ownerID, _ = ownBody["student_id"].(string)
	ownerTok, _ = ownBody["token"].(string)
	if err := h.db.SetStudentRole(ownerID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	code, gBody, gRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, learnerName))
	if code != 200 {
		t.Fatalf("guest create failed (%d): %s", code, gRaw)
	}
	tok, _ := gBody["token"].(string)
	id, _ := gBody["student_id"].(string)
	return ownerID, ownerTok, restartIdentity{ID: id, Token: tok}
}

// TestGrade4Step1And2MixedReviewInterruptReconcileAndDiagnostics exercises:
//   - Step 1: mixed review (fraction delayed success + geometry miss), interrupt
//     after first answer, reload via /api/next + /api/reviews/session?resume=1,
//     finish and reconcile attempt rows, live recommendation, parent evidence
//     screen and owner JSON export (including partial history & same-day recovery).
//   - Step 2: owner-only diagnostics provenance (selection vs started vs snapshot,
//     zero polling logs, dedupe on reload, before/after mastery & due, observable
//     feedback_rendered, legacy unknown provenance, privacy and deletion hygiene).
func TestGrade4Step1And2MixedReviewInterruptReconcileAndDiagnostics(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	geometry.Register(h.app.eng.GetGeneratorRegistry())
	ownerID, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "expowner1", "Synthetic Learner 1")

	now := time.Now().UTC()
	tenDaysAgo := now.Add(-10 * 24 * time.Hour)

	// Seed two due Grade 4 skills: frac.ops.compare reviewed 20 days ago (higher urgency)
	// so it is deterministically served first, followed by geo.basic.points_lines (10 days ago),
	// plus prior legacy independent attempts from 10 days ago.
	twentyDaysAgo := now.Add(-20 * 24 * time.Hour)
	fracDue := now.Add(-72 * time.Hour)
	geoDue := now.Add(-1 * time.Hour)
	for _, seed := range []struct {
		cid          string
		lastReviewed time.Time
		due          time.Time
		questions    [][2]string
	}{
		{
			"frac.ops.compare", twentyDaysAgo, fracDue, [][2]string{
				{"Compare: \\(\\frac{1}{4} \\_\\_ \\frac{3}{4}\\) (enter <, = or >)", "<"},
				{"Compare: \\(\\frac{5}{8} \\_\\_ \\frac{3}{8}\\) (enter <, = or >)", ">"},
			},
		},
		{
			"geo.basic.points_lines", tenDaysAgo, geoDue, [][2]string{
				{"Which figure extends forever in both directions?\n\nA) Line\nB) Ray\nC) Line segment\nD) Point", "A"},
			},
		},
	} {
		lr := seed.lastReviewed
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:     u.ID,
			ConceptID:     seed.cid,
			Status:        string(mastery.StatusMastered),
			Streak:        3,
			BestStreak:    3,
			Attempts:      3,
			SM2EFactor:    2.5,
			MasteredAt:    &lr,
			LastAttempted: &lr,
			LastReviewed:  &lr,
			NextReviewDue: &seed.due,
		}); err != nil {
			t.Fatal(err)
		}
		// Seed prior independent attempts 10 days ago (legacy: no diag event!).
		sess, err := h.db.CreateSession(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		for idx, qa := range seed.questions {
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID:      sess.ID,
				StudentID:      u.ID,
				ConceptID:      seed.cid,
				Question:       qa[0],
				Answer:         qa[1],
				Correct:        true,
				ElapsedSeconds: 6,
				Source:         "quiz",
				Timestamp:      tenDaysAgo.Add(time.Duration(idx) * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Seed a third concept with a same-day miss followed by two fresh independent passes
	// to verify same_day_recovery tagging, plus a fourth concept with missing attempt rows
	// to verify honest partial_history reporting.
	sSame, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		{SessionID: sSame.ID, StudentID: u.ID, ConceptID: "arith.add.single", Question: "What is 4 + 5?", Answer: "8", Correct: false, ElapsedSeconds: 5, Source: "quiz", Timestamp: now.Add(-3 * time.Hour)},
		{SessionID: sSame.ID, StudentID: u.ID, ConceptID: "arith.add.single", Question: "What is 6 + 3?", Answer: "9", Correct: true, ElapsedSeconds: 5, Source: "quiz", Timestamp: now.Add(-2 * time.Hour)},
		{SessionID: sSame.ID, StudentID: u.ID, ConceptID: "arith.add.single", Question: "What is 7 + 2?", Answer: "9", Correct: true, ElapsedSeconds: 5, Source: "quiz", Timestamp: now.Add(-1 * time.Hour)},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	// Partial history: progress row claims 2 attempts on arith.sub.single with zero attempt rows.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.sub.single", Status: string(mastery.StatusPracticing),
		Attempts: 2, Streak: 1, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}

	// Polling /api/next multiple times must NOT create diagnostic polling logs.
	for i := 0; i < 4; i++ {
		code, _, raw := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/next", "")
		if code != 200 {
			t.Fatalf("/api/next poll %d failed (%d): %s", i, code, raw)
		}
	}
	if evs := h.app.loadGrade4DiagEvents(u.ID); len(evs) != 0 {
		t.Fatalf("polling /api/next must not write diagnostic events, got %d", len(evs))
	}

	// 1. Start mixed review: expects frac.ops.compare first.
	code, startBody, startRaw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/reviews/session", "")
	if code != 200 {
		t.Fatalf("start review failed (%d): %s", code, startRaw)
	}
	sessID, _ := startBody["session_id"].(string)
	q1, _ := startBody["question"].(map[string]any)
	if q1 == nil {
		t.Fatalf("expected review question 1, got %s", startRaw)
	}
	q1CID, _ := q1["concept_id"].(string)
	q1Text, _ := q1["question"].(string)
	q1AttemptID, _ := q1["attempt_id"].(string)

	// Solve whichever skill arrived first: pass fractions, miss geometry!
	answerFor := func(cid, qText string, wantCorrect bool) string {
		if wantCorrect {
			ans, ok := vc2x2PureSolve(cid, qText)
			if !ok {
				t.Fatalf("pure solve failed for %s: %q", cid, qText)
			}
			return ans
		}
		// Guaranteed wrong response for geometry MC or numeric.
		if strings.Contains(qText, "\nA)") {
			correct, ok := vc2x2PureSolve(cid, qText)
			if ok {
				for _, opt := range []string{"A", "B", "C", "D"} {
					if !strings.EqualFold(opt, correct) {
						return opt
					}
				}
			}
		}
		return "99999"
	}

	q1WantCorrect := q1CID == "frac.ops.compare"
	ans1 := answerFor(q1CID, q1Text, q1WantCorrect)
	code, ans1Body, ans1Raw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/reviews/answer",
		fmt.Sprintf(`{"session_id":%q,"attempt_id":%q,"answer":%q,"elapsed":6}`, sessID, q1AttemptID, ans1))
	if code != 200 {
		t.Fatalf("submit review 1 failed (%d): %s", code, ans1Raw)
	}
	if done, _ := ans1Body["done"].(bool); done {
		t.Fatalf("expected second due skill after answer 1, got done=true: %s", ans1Raw)
	}
	q2Staged, _ := ans1Body["next_question"].(map[string]any)
	if q2Staged == nil {
		t.Fatalf("expected next_question for second due skill, got %s", ans1Raw)
	}
	q2ExpectedPrompt, _ := q2Staged["question"].(string)
	q2ExpectedAttempt, _ := q2Staged["attempt_id"].(string)

	// 2. Interrupt after first answer: /api/next must advertise Resume -> /review?resume=1.
	code, homeBody, homeRaw := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/next", "")
	if code != 200 {
		t.Fatalf("/api/next after interrupt failed (%d): %s", code, homeRaw)
	}
	fam, _ := homeBody["family"].(map[string]any)
	if fam == nil || fam["resume"] != "review" || fam["href"] != "/review?resume=1" {
		t.Fatalf("expected family resume=review href=/review?resume=1, got %v (%s)", fam, homeRaw)
	}

	// Simulate two reloads back-to-back: exact pending prompt & restored item-1 outcome survive,
	// and diagnostic events dedupe cleanly!
	var resumedBody map[string]any
	for reload := 0; reload < 2; reload++ {
		var rRaw string
		code, resumedBody, rRaw = vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/reviews/session?resume=1", "")
		if code != 200 {
			t.Fatalf("reload %d resume review failed (%d): %s", reload, code, rRaw)
		}
		if resumedBody["session_id"] != sessID {
			t.Fatalf("reload %d session_id mismatch: got %v want %s", reload, resumedBody["session_id"], sessID)
		}
		rq, _ := resumedBody["question"].(map[string]any)
		if rq == nil || rq["question"] != q2ExpectedPrompt || rq["attempt_id"] != q2ExpectedAttempt {
			t.Fatalf("reload %d pending review question changed: got %v want %q (%s)", reload, rq, q2ExpectedPrompt, q2ExpectedAttempt)
		}
		outcomes, _ := resumedBody["review_outcomes"].([]any)
		if len(outcomes) != 1 {
			t.Fatalf("reload %d expected 1 restored outcome, got %v", reload, outcomes)
		}
		firstOut, _ := outcomes[0].(map[string]any)
		if firstOut["concept_id"] != q1CID || firstOut["correct"] != q1WantCorrect {
			t.Fatalf("reload %d wrong restored outcome: %v", reload, firstOut)
		}
	}

	// Count task_resumed events: two reloads of the exact same pending turn must dedupe to 1
	// without overwriting the original task_started event!
	startEventCount := 0
	resumeEventCount := 0
	for _, ev := range h.app.loadGrade4DiagEvents(u.ID) {
		if ev.EventType == "task_started" {
			startEventCount++
		}
		if ev.EventType == "task_resumed" {
			resumeEventCount++
			if ev.RecommendedKind != "" || ev.MatchedRecommendation != nil {
				t.Fatalf("task_resumed must not invent a fresh recommendation: %+v", ev)
			}
		}
	}
	if startEventCount != 1 || resumeEventCount != 1 {
		t.Fatalf("expected 1 preserved task_started and 1 deduped task_resumed across 2 reloads, got start=%d resume=%d", startEventCount, resumeEventCount)
	}

	// 3. Finish second item (pass fractions, miss geometry).
	q2, _ := resumedBody["question"].(map[string]any)
	q2CID, _ := q2["concept_id"].(string)
	q2Text, _ := q2["question"].(string)
	q2AttemptID, _ := q2["attempt_id"].(string)
	if q1CID == q2CID {
		t.Fatalf("expected two distinct review concepts, both were %s", q1CID)
	}
	q2WantCorrect := q2CID == "frac.ops.compare"
	ans2 := answerFor(q2CID, q2Text, q2WantCorrect)
	code, ans2Body, ans2Raw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/reviews/answer",
		fmt.Sprintf(`{"session_id":%q,"attempt_id":%q,"answer":%q,"elapsed":7}`, sessID, q2AttemptID, ans2))
	if code != 200 {
		t.Fatalf("submit review 2 failed (%d): %s", code, ans2Raw)
	}
	if done, _ := ans2Body["done"].(bool); !done {
		t.Fatalf("expected done=true after 2nd review answer, got %s", ans2Raw)
	}
	finalOutcomes, _ := ans2Body["review_outcomes"].([]any)
	if len(finalOutcomes) != 2 {
		t.Fatalf("expected 2 authoritative review_outcomes on finish after reload, got %v", finalOutcomes)
	}
	gotOutcomes := map[string]bool{}
	for _, item := range finalOutcomes {
		m, _ := item.(map[string]any)
		cid, _ := m["concept_id"].(string)
		okVal, _ := m["correct"].(bool)
		gotOutcomes[cid] = okVal
	}
	if !gotOutcomes["frac.ops.compare"] || gotOutcomes["geo.basic.points_lines"] {
		t.Fatalf("expected frac.ops.compare=true and geo.basic.points_lines=false, got %v", gotOutcomes)
	}

	// 4. Reconcile parent screen (/api/admin/lantern/evidence) and owner export (/api/admin/lantern/controls).
	// Non-owner must be denied 403 on owner export.
	code, _, _ = vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u.ID))
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for learner calling owner export, got %d", code)
	}

	code, evBody, evRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
		fmt.Sprintf(`{"student_id":%q}`, u.ID))
	if code != 200 {
		t.Fatalf("parent evidence failed (%d): %s", code, evRaw)
	}
	// Parent screen must NEVER carry raw owner diagnostics.
	if _, leaked := evBody["diagnostics"]; leaked {
		t.Fatalf("parent evidence screen must not include raw diagnostics bundle")
	}
	weekly, _ := evBody["weekly"].(map[string]any)
	if weekly == nil {
		t.Fatalf("missing weekly in parent evidence: %s", evRaw)
	}
	if partial, _ := weekly["partial_history"].(bool); !partial {
		t.Fatalf("expected partial_history=true for concept with missing attempt rows, got %v", weekly["partial_history"])
	}
	if nextStr, _ := weekly["next"].(string); strings.TrimSpace(nextStr) == "" {
		t.Fatalf("expected non-empty weekly.next in parent evidence")
	}

	topicMap := map[string]map[string]any{}
	if list, ok := evBody["topics"].([]any); ok {
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				cid, _ := m["concept_id"].(string)
				topicMap[cid] = m
			}
		}
	}
	if topicMap["frac.ops.compare"]["status"] != "retained" {
		t.Fatalf("expected frac.ops.compare=retained after 10-day delayed review pass, got %v", topicMap["frac.ops.compare"])
	}
	if topicMap["geo.basic.points_lines"]["status"] != "needs_check" {
		t.Fatalf("expected geo.basic.points_lines=needs_check after review miss, got %v", topicMap["geo.basic.points_lines"])
	}
	if sdr, _ := topicMap["arith.add.single"]["same_day_recovery"].(bool); !sdr {
		t.Fatalf("expected arith.add.single same_day_recovery=true, got %v", topicMap["arith.add.single"])
	}

	// Owner JSON export must match parent screen AND contain full Step 2 diagnostics.
	code, expBody, expRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u.ID))
	if code != 200 {
		t.Fatalf("owner export failed (%d): %s", code, expRaw)
	}
	for _, forbidden := range []string{u.ID, ownerID, ownerTok, u.Token, sessID, q1AttemptID, q2AttemptID, `"expected"`} {
		if strings.Contains(expRaw, forbidden) {
			t.Fatalf("owner export leaked forbidden identifier/secret %q", forbidden)
		}
	}
	diag, _ := expBody["diagnostics"].(map[string]any)
	if diag == nil {
		t.Fatalf("expected diagnostics bundle in owner export")
	}
	meta, _ := diag["meta"].(map[string]any)
	if meta["schema_version"] != "nightfall.diagnostic.v1" || meta["content_revision"] == "" || meta["build_revision"] == "" {
		t.Fatalf("incomplete diagnostics.meta: %v", meta)
	}
	if leg, _ := diag["legacy_unknown_attempts"].(float64); leg < 2 {
		t.Fatalf("expected >= 2 legacy attempts explicitly flagged unknown, got %v", leg)
	}
	events, _ := diag["events"].([]any)
	if len(events) < 4 {
		t.Fatalf("expected >= 4 diagnostic events (start, attempt1, resume, attempt2), got %d", len(events))
	}
	sawAttemptWithBeforeAfter := false
	for _, rawEv := range events {
		m, _ := rawEv.(map[string]any)
		if m["event_type"] == "attempt_recorded" && m["concept_id"] == "geo.basic.points_lines" {
			if m["before_status"] != "MASTERED" || m["first_verdict"] != "incorrect" || m["feedback_included"] != "included" || m["attempt_ref"] == "" {
				t.Fatalf("unexpected geometry miss attempt event: %v", m)
			}
			sawAttemptWithBeforeAfter = true
		}
	}
	if !sawAttemptWithBeforeAfter {
		t.Fatalf("missing attempt_recorded event with before/after status for geo.basic.points_lines: %v", events)
	}

	// 5. Deletion hygiene: ResetProgress removes grade4_owner_diag and grade4_review_active.
	if err := h.db.ResetProgress(u.ID); err != nil {
		t.Fatalf("ResetProgress failed: %v", err)
	}
	if rem := h.app.loadGrade4DiagEvents(u.ID); len(rem) != 0 {
		t.Fatalf("ResetProgress must clear owner diagnostics, still found %d", len(rem))
	}
}

// TestGrade4Step3ReadOnlyExportSummariesThreeJourneys verifies Step 3:
// Pure read-only summaries derived solely from serialized owner JSON exports
// (zero simulator private truth) across three distinct synthetic journeys:
// ready (+ delayed review), recovery (repeated misses + delayed check) and
// prerequisite-stall (frac.basics.equivalent -> frac.ops.compare unlock + delayed check).
func TestGrade4Step3ReadOnlyExportSummariesThreeJourneys(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	geometry.Register(h.app.eng.GetGeneratorRegistry())
	_, ownerTok, readyLearner := createExplainabilityOwnerAndLearner(t, h, "expowner3", "Ready Learner")

	createGuest := func(name string) restartIdentity {
		code, body, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, name))
		if code != 200 {
			t.Fatalf("guest create %s failed (%d): %s", name, code, raw)
		}
		tok, _ := body["token"].(string)
		id, _ := body["student_id"].(string)
		return restartIdentity{ID: id, Token: tok}
	}
	recoveryLearner := createGuest("Recovery Learner")
	stallLearner := createGuest("Stall Learner")

	now := time.Now().UTC()
	tenDaysAgo := now.Add(-10 * 24 * time.Hour)
	duePast := now.Add(-1 * time.Hour)

	exportJSON := func(sid string) []byte {
		code, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, sid))
		if code != 200 {
			t.Fatalf("export for %s failed (%d): %s", sid, code, raw)
		}
		return []byte(raw)
	}

	// --- Journey 1: Ready learner with delayed review pass + one redundant practice while mastered ---
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: readyLearner.ID, ConceptID: "arith.add.single", Status: string(mastery.StatusMastered),
		Streak: 3, BestStreak: 3, Attempts: 3, SM2EFactor: 2.5,
		MasteredAt: &tenDaysAgo, LastAttempted: &tenDaysAgo, LastReviewed: &tenDaysAgo, NextReviewDue: &duePast,
	}); err != nil {
		t.Fatal(err)
	}
	sR, err := h.db.CreateSession(readyLearner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sR.ID, StudentID: readyLearner.ID, ConceptID: "arith.add.single",
		Question: "What is 2 + 3?", Answer: "5", Correct: true, ElapsedSeconds: 4, Source: "quiz", Timestamp: tenDaysAgo,
	}); err != nil {
		t.Fatal(err)
	}
	// Complete delayed review via real API.
	code, sb, sraw := vcHTTP(t, h.mux, readyLearner.Token, http.MethodPost, "/api/reviews/session", "")
	if code != 200 {
		t.Fatalf("ready review start failed: %s", sraw)
	}
	rq, _ := sb["question"].(map[string]any)
	rAns, ok := vc2x2PureSolve(rq["concept_id"].(string), rq["question"].(string))
	if !ok {
		t.Fatalf("solve failed for %v", rq)
	}
	code, _, araw := vcHTTP(t, h.mux, readyLearner.Token, http.MethodPost, "/api/reviews/answer",
		fmt.Sprintf(`{"session_id":%q,"attempt_id":%q,"answer":%q,"elapsed":6}`, sb["session_id"], rq["attempt_id"], rAns))
	if code != 200 {
		t.Fatalf("ready review answer failed: %s", araw)
	}
	// Do one redundant practice item on the already-mastered skill.
	code, pb, praw := vcHTTP(t, h.mux, readyLearner.Token, http.MethodGet, "/api/lessons/arith.add.single/practice?count=1&kp_ordinal=1", "")
	if code != 200 {
		t.Fatalf("ready practice fetch failed: %s", praw)
	}
	pqs, _ := pb["questions"].([]any)
	pq0, _ := pqs[0].(map[string]any)
	pAns, ok := vc2x2PureSolve("arith.add.single", pq0["question"].(string))
	if !ok {
		t.Fatalf("solve practice failed: %v", pq0)
	}
	code, _, araw = vcHTTP(t, h.mux, readyLearner.Token, http.MethodPost, "/api/study/answer",
		fmt.Sprintf(`{"concept_id":"arith.add.single","question":%q,"answer":%q,"elapsed":5,"submission_id":"ready-red-1"}`, pq0["question"], pAns))
	if code != 200 {
		t.Fatalf("ready practice answer failed: %s", araw)
	}

	sumReady, err := SummarizeGrade4Export(exportJSON(readyLearner.ID))
	if err != nil {
		t.Fatalf("SummarizeGrade4Export(ready) failed: %v", err)
	}
	if sumReady.Coverage.Denominator != len(grade4ReviewedTopicOrder) {
		t.Fatalf("ready coverage denominator=%d want %d", sumReady.Coverage.Denominator, len(grade4ReviewedTopicOrder))
	}
	if sumReady.Coverage.DelayedRetained < 1 || sumReady.DelayedIndependentChecks.Count < 1 {
		t.Fatalf("ready journey expected delayed retained & delayed check, got %+v", sumReady)
	}
	if sumReady.PracticeWhileMastered.Count < 1 {
		t.Fatalf("ready journey expected practice_while_mastered signal, got %+v", sumReady.PracticeWhileMastered)
	}
	if sumReady.MultipleErrorTopics.Count != 0 {
		t.Fatalf("ready journey expected 0 multiple_error_topics, got %+v", sumReady.MultipleErrorTopics)
	}

	// --- Journey 2: Recovery learner (2 distinct misses on geo.basic.points_lines + delayed check on frac.ops.compare) ---
	sRec, err := h.db.CreateSession(recoveryLearner.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		{SessionID: sRec.ID, StudentID: recoveryLearner.ID, ConceptID: "geo.basic.points_lines", Question: "Which figure has two endpoints?", Answer: "Ray", Correct: false, ElapsedSeconds: 6, Source: "quiz", Timestamp: tenDaysAgo},
		{SessionID: sRec.ID, StudentID: recoveryLearner.ID, ConceptID: "geo.basic.points_lines", Question: "Which figure has one endpoint and goes forever one way?", Answer: "Line", Correct: false, ElapsedSeconds: 6, Source: "review", Timestamp: now.Add(-2 * time.Hour)},
		{SessionID: sRec.ID, StudentID: recoveryLearner.ID, ConceptID: "frac.ops.compare", Question: "Compare 1/3 and 2/3", Answer: "<", Correct: true, ElapsedSeconds: 6, Source: "quiz", Timestamp: tenDaysAgo},
		{SessionID: sRec.ID, StudentID: recoveryLearner.ID, ConceptID: "frac.ops.compare", Question: "Compare 5/8 and 3/8", Answer: ">", Correct: true, ElapsedSeconds: 6, Source: "quiz", Timestamp: tenDaysAgo.Add(2 * time.Minute)},
		{SessionID: sRec.ID, StudentID: recoveryLearner.ID, ConceptID: "frac.ops.compare", Question: "Compare 3/6 and 5/10", Answer: "=", Correct: true, ElapsedSeconds: 6, Source: "review", Timestamp: now.Add(-1 * time.Hour)},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	sumRec, err := SummarizeGrade4Export(exportJSON(recoveryLearner.ID))
	if err != nil {
		t.Fatalf("SummarizeGrade4Export(recovery) failed: %v", err)
	}
	if sumRec.MultipleErrorTopics.Count != 1 || len(sumRec.MultipleErrorTopics.Records) != 2 {
		t.Fatalf("recovery journey expected 1 multiple-error topic with 2 supporting refs, got %+v", sumRec.MultipleErrorTopics)
	}
	if sumRec.UnresolvedOrPrereqSignals.Count < 1 {
		t.Fatalf("recovery journey expected unresolved signal on geo.basic.points_lines, got %+v", sumRec.UnresolvedOrPrereqSignals)
	}
	if sumRec.DelayedIndependentChecks.Count < 1 || sumRec.Coverage.DelayedRetained < 1 {
		t.Fatalf("recovery journey expected delayed check on frac.ops.compare, got %+v", sumRec)
	}

	// --- Journey 3: Prerequisite-stall learner (frac.basics.equivalent blocks frac.ops.compare, repaired & unlocked) ---
	for _, pre := range []string{
		"arith.add.single", "arith.sub.single", "arith.mult.concept", "arith.div.concept",
		"arith.mult.tables", "frac.basics.parts", "frac.basics.concept", "frac.basics.number_line",
	} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: stallLearner.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
			Streak: 5, Attempts: 5, SM2EFactor: 2.5, MasteredAt: &tenDaysAgo,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: stallLearner.ID, ConceptID: "frac.basics.equivalent", Status: string(mastery.StatusPracticing),
		Streak: 0, Attempts: 1, SM2EFactor: 2.1,
	}); err != nil {
		t.Fatal(err)
	}
	// Verify frac.ops.compare is locked before prerequisite repair.
	code, _, _ = vcHTTP(t, h.mux, stallLearner.Token, http.MethodGet, "/api/lessons/frac.ops.compare/practice?count=1&kp_ordinal=1", "")
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 locked for frac.ops.compare, got %d", code)
	}
	// Practice prerequisite frac.basics.equivalent via real API (captures task_started + attempt_recorded events).
	code, epb, epraw := vcHTTP(t, h.mux, stallLearner.Token, http.MethodGet, "/api/lessons/frac.basics.equivalent/practice?count=1&kp_ordinal=1", "")
	if code != 200 {
		t.Fatalf("stall prerequisite practice fetch failed: %s", epraw)
	}
	epqs, _ := epb["questions"].([]any)
	epq0, _ := epqs[0].(map[string]any)
	epAns, ok := vc2x2PureSolve("frac.basics.equivalent", epq0["question"].(string))
	if !ok {
		t.Fatalf("solve equiv failed: %v", epq0)
	}
	code, _, eparaw := vcHTTP(t, h.mux, stallLearner.Token, http.MethodPost, "/api/study/answer",
		fmt.Sprintf(`{"concept_id":"frac.basics.equivalent","question":%q,"answer":%q,"elapsed":6,"submission_id":"stall-equiv-1"}`, epq0["question"], epAns))
	if code != 200 {
		t.Fatalf("stall prerequisite answer failed: %s", eparaw)
	}
	// Record delayed independent evidence on frac.basics.equivalent to confirm delayed check tracking too.
	sStall, err := h.db.CreateSession(stallLearner.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		{SessionID: sStall.ID, StudentID: stallLearner.ID, ConceptID: "frac.basics.equivalent", Question: "Which fraction equals 1/2?", Answer: "2/4", Correct: true, ElapsedSeconds: 6, Source: "quiz", Timestamp: tenDaysAgo},
		{SessionID: sStall.ID, StudentID: stallLearner.ID, ConceptID: "frac.basics.equivalent", Question: "Which fraction equals 2/3?", Answer: "4/6", Correct: true, ElapsedSeconds: 6, Source: "review", Timestamp: now.Add(-1 * time.Hour)},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	sumStall, err := SummarizeGrade4Export(exportJSON(stallLearner.ID))
	if err != nil {
		t.Fatalf("SummarizeGrade4Export(stall) failed: %v", err)
	}
	if sumStall.DelayedIndependentChecks.Count < 1 || sumStall.Coverage.Denominator != len(grade4ReviewedTopicOrder) {
		t.Fatalf("stall journey summary unexpected: %+v", sumStall)
	}
	// Verify export summary never duplicates raw prompt text or answers.
	sumBytes, _ := json.Marshal(sumStall)
	if strings.Contains(string(sumBytes), epq0["question"].(string)) {
		t.Fatalf("read-only summary must reference opaque IDs rather than duplicating raw prompts")
	}

	// --- Regression edge cases (review blockers 2-5) ---
	// Blocker 2: miss AFTER pass (negative delta) and unrecovered 1/5 must NOT set SameDayRecovery.
	histB2 := []storage.AttemptEntry{
		{ConceptID: "arith.mult.tables", Question: "What is 6 x 7?", Answer: "42", Correct: true, Source: "quiz", Timestamp: now.Add(-48 * time.Hour)},
		{ConceptID: "arith.mult.tables", Question: "What is 8 x 7?", Answer: "54", Correct: false, Source: "practice", Timestamp: now.Add(-1 * time.Hour)},
		{ConceptID: "arith.div.concept", Question: "What is 12 / 3?", Answer: "5", Correct: false, Source: "quiz", Timestamp: now.Add(-3 * time.Hour)},
		{ConceptID: "arith.div.concept", Question: "What is 15 / 3?", Answer: "6", Correct: false, Source: "quiz", Timestamp: now.Add(-2 * time.Hour)},
		{ConceptID: "arith.div.concept", Question: "What is 18 / 3?", Answer: "6", Correct: true, Source: "quiz", Timestamp: now.Add(-1 * time.Hour)},
	}
	covB2 := grade4TopicCoverage(histB2, now)
	for _, row := range covB2 {
		if (row.ConceptID == "arith.mult.tables" || row.ConceptID == "arith.div.concept") && row.SameDayRecovery {
			t.Fatalf("concept %s must not be marked same_day_recovery: %+v", row.ConceptID, row)
		}
	}

	// Return 3 exact collision regression: missing-event attempt at t and recorded
	// repeat at t+1s on the exact same concept/source/question must NEVER let t steal
	// t+1s's event. Only exact durable AttemptRef links provenance="recorded".
	legLearner := createGuest("Collision Check")
	sLeg, err := h.db.CreateSession(legLearner.ID)
	if err != nil {
		t.Fatal(err)
	}
	sameQ := "What is 3 + 4?"
	t0 := now.Add(-2 * time.Second)
	t1 := now.Add(-1 * time.Second)
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sLeg.ID, StudentID: legLearner.ID, ConceptID: "arith.add.single",
		Question: sameQ, Answer: "7", Correct: true, ElapsedSeconds: 4, Source: "practice", Timestamp: t0,
	}); err != nil {
		t.Fatal(err)
	}
	row2ID, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sLeg.ID, StudentID: legLearner.ID, ConceptID: "arith.add.single",
		Question: sameQ, Answer: "7", Correct: true, ElapsedSeconds: 4, Source: "practice", Timestamp: t1,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app.recordGrade4AttemptDiag(legLearner.ID, "practice", "arith.add.single", sLeg.ID, "repeat-t1", sameQ, row2ID, "PRACTICING", "", "PRACTICING", "", true, false, true, true, "none", "none", nil)
	var legEnv exportPayloadEnvelope
	if err := json.Unmarshal(exportJSON(legLearner.ID), &legEnv); err != nil {
		t.Fatal(err)
	}
	if len(legEnv.Diagnostics.Attempts) != 2 {
		t.Fatalf("expected 2 attempts for t/t+1s collision learner, got %d", len(legEnv.Diagnostics.Attempts))
	}
	if legEnv.Diagnostics.Attempts[0].Provenance != "unknown" || legEnv.Diagnostics.Attempts[1].Provenance != "recorded" {
		t.Fatalf("missing-event attempt at t must remain unknown while t+1s repeat links via AttemptRef: %+v", legEnv.Diagnostics.Attempts)
	}

	// Return 4 & 5: remedial practice with BeforeStatus=PRACTICING despite historical MasteredAt
	// must NOT be flagged under PracticeWhileMastered, and UnresolvedOrPrereqSignals.Count must never exceed Denominator.
	matchedTrue := true
	edgeJSON, _ := json.Marshal(exportPayloadEnvelope{
		Topics: []reviewedTopicSummary{
			{ConceptID: "arith.sub.zeros", Title: "Subtracting across zeros", Status: "needs_check", Independent: 1, Correct: 0},
		},
		Diagnostics: &familyDiagnosticBundle{
			Meta: diagnosticMeta{SchemaVersion: "nightfall.diagnostic.v1", ExportedAt: now.Format(time.RFC3339)},
			Progress: []diagnosticProgressRow{
				{ConceptID: "arith.sub.zeros", Status: "PRACTICING", MasteredAt: tenDaysAgo.Format(time.RFC3339)},
			},
			Events: []grade4DiagEvent{
				{EventID: "ev_start_prereq", EventType: "practice_batch_served", ConceptID: "arith.sub.borrow", RecommendedWhy: "prerequisite", MatchedRecommendation: &matchedTrue, Timestamp: now.Format(time.RFC3339)},
				{EventID: "ev_rem_prac", EventType: "attempt_recorded", ConceptID: "arith.sub.zeros", Source: "practice", BeforeStatus: "PRACTICING", AfterStatus: "PRACTICING", Timestamp: now.Format(time.RFC3339)},
			},
			Attempts: []diagnosticAttemptRow{
				{ConceptID: "arith.sub.zeros", Source: "practice", Timestamp: now.Format(time.RFC3339), Question: "400 - 125", Answer: "275", Correct: true, EventID: "ev_rem_prac", Provenance: "recorded"},
			},
		},
	})
	sumEdge, err := SummarizeGrade4Export(edgeJSON)
	if err != nil {
		t.Fatalf("SummarizeGrade4Export(edge) failed: %v", err)
	}
	if sumEdge.PracticeWhileMastered.Count != 0 {
		t.Fatalf("remedial practice while BeforeStatus=PRACTICING must not be flagged, got %+v", sumEdge.PracticeWhileMastered)
	}
	if sumEdge.UnresolvedOrPrereqSignals.Count > sumEdge.UnresolvedOrPrereqSignals.Denominator || sumEdge.UnresolvedOrPrereqSignals.Denominator == 0 {
		t.Fatalf("UnresolvedOrPrereqSignals Count (%d) must not exceed Denominator (%d)", sumEdge.UnresolvedOrPrereqSignals.Count, sumEdge.UnresolvedOrPrereqSignals.Denominator)
	}
}

// TestGrade4ContentRevisionDeterministicAcrossLaunches verifies that unchanged
// builds and content always emit the exact same content_revision across fresh
// server instances (independent of RNG), while build or content edits change it.
func TestGrade4ContentRevisionDeterministicAcrossLaunches(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h1, _ := durableFixture(t, true)
	h2, _ := durableFixture(t, true)
	h3, _ := durableFixture(t, true)
	r1 := h1.app.grade4ContentRevision()
	r2 := h2.app.grade4ContentRevision()
	r3 := h3.app.grade4ContentRevision()
	if r1 == "" || r1 != r2 || r2 != r3 {
		t.Fatalf("content_revision must be identical across clean server launches: %q, %q, %q", r1, r2, r3)
	}
	dag := h1.app.eng.GetDAG()
	base := computeGrade4ContentRevision("abc12345", grade4LessonContentDigest, dag)
	diffBuild := computeGrade4ContentRevision("def67890", grade4LessonContentDigest, dag)
	diffLesson := computeGrade4ContentRevision("abc12345", append(append([]byte(nil), grade4LessonContentDigest...), 'x'), dag)
	if base == diffBuild {
		t.Fatalf("expected build revision change to update content_revision (%s)", base)
	}
	if base == diffLesson {
		t.Fatalf("expected lesson content change to update content_revision (%s)", base)
	}
}

// TestGrade4DiagnosticRetentionWindowAndCoverage verifies honest diagnostic
// coverage metadata when ring eviction occurs:
//   - Evicted attempts strictly predating retained_since are classified
//     "outside_retained_window" (never conflated into unknown/legacy).
//   - Unrecorded attempts inside the retained window (including same-second
//     ties at retained_since) stay conservatively "unknown".
//   - When no eviction occurred (evicted_events == 0), unlinked historical rows
//     stay "unknown" (never called outside_retained_window).
//   - LinkedAttempts + OutsideRetainedWindowAttempts + UnknownProvenanceAttempts
//     equals TotalAttempts, and SummarizeGrade4Export reports all counts from JSON.
func TestGrade4DiagnosticRetentionWindowAndCoverage(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "retowner1", "Retention Synthetic")
	_, _, uNoEvict := createExplainabilityOwnerAndLearner(t, h, "retowner2", "No Evict Synthetic")

	exportJSON := func(studentID string) []byte {
		code, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, studentID))
		if code != 200 {
			t.Fatalf("export failed (%d): %s", code, raw)
		}
		return []byte(raw)
	}

	baseTS := time.Now().UTC().Truncate(time.Second).Add(-2 * time.Hour)
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Record 210 attempts + matching diag events (causes 10 evictions with limit 200).
	const totalLogged = grade4OwnerDiagMaxEvents + 10
	for i := 0; i < totalLogged; i++ {
		ts := baseTS.Add(time.Duration(i) * time.Second)
		q := fmt.Sprintf("What is %d + 1?", i)
		rowID, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.single",
			Question: q, Answer: fmt.Sprintf("%d", i+1), Correct: true,
			ElapsedSeconds: 3, Source: "practice", Timestamp: ts,
		})
		if err != nil {
			t.Fatal(err)
		}
		attRef := grade4AttemptRef(u.ID, rowID)
		h.app.appendGrade4DiagEvent(u.ID, grade4DiagEvent{
			EventID:          grade4OpaqueID("ev", u.ID, fmt.Sprintf("ret-%d", i)),
			EventType:        "attempt_recorded",
			Timestamp:        ts.Format(time.RFC3339),
			Source:           "practice",
			ConceptID:        "arith.add.single",
			ItemRef:          grade4ItemRef(u.ID, "arith.add.single", q),
			AttemptRef:       attRef,
			FirstVerdict:     "correct",
			FeedbackIncluded: "included",
			HelpStatus:       "none",
		})
	}
	// Add two unlinked attempts inside the retained window:
	// 1) exact same second as earliest retained event (index 10 -> baseTS + 10s),
	// 2) strictly inside the retained window (baseTS + 150s).
	retainedStart := baseTS.Add(10 * time.Second)
	for _, ts := range []time.Time{retainedStart, baseTS.Add(150 * time.Second)} {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.single",
			Question: "Unlinked check", Answer: "5", Correct: true,
			ElapsedSeconds: 3, Source: "practice", Timestamp: ts,
		}); err != nil {
			t.Fatal(err)
		}
	}

	raw := exportJSON(u.ID)
	var env exportPayloadEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	d := env.Diagnostics
	if d.Meta.RetentionLimit != grade4OwnerDiagMaxEvents || d.Meta.RetainedEvents != grade4OwnerDiagMaxEvents {
		t.Fatalf("unexpected retention window metadata: %+v", d.Meta)
	}
	if d.Meta.TotalEventsRecorded != totalLogged || d.Meta.EvictedEvents != 10 {
		t.Fatalf("expected total_events_recorded=%d evicted_events=10, got %+v", totalLogged, d.Meta)
	}
	if d.Meta.RetainedSince != retainedStart.Format(time.RFC3339) {
		t.Fatalf("expected retained_since=%s, got %q", retainedStart.Format(time.RFC3339), d.Meta.RetainedSince)
	}
	wantTotal := totalLogged + 2
	if d.TotalAttempts != wantTotal || d.LinkedAttempts != grade4OwnerDiagMaxEvents || d.OutsideRetainedWindowAttempts != 10 || d.UnknownProvenanceAttempts != 2 || d.LegacyUnknownAttempts != 2 {
		t.Fatalf("unexpected coverage split: total=%d linked=%d outside=%d unknown=%d legacy=%d",
			d.TotalAttempts, d.LinkedAttempts, d.OutsideRetainedWindowAttempts, d.UnknownProvenanceAttempts, d.LegacyUnknownAttempts)
	}
	if d.LinkedAttempts+d.OutsideRetainedWindowAttempts+d.UnknownProvenanceAttempts != d.TotalAttempts {
		t.Fatalf("coverage sum mismatch: %+v", d)
	}
	provCounts := map[string]int{}
	for _, a := range d.Attempts {
		provCounts[a.Provenance]++
	}
	if provCounts["recorded"] != grade4OwnerDiagMaxEvents || provCounts["outside_retained_window"] != 10 || provCounts["unknown"] != 2 {
		t.Fatalf("unexpected per-attempt provenance counts: %v", provCounts)
	}
	sum, err := SummarizeGrade4Export(raw)
	if err != nil {
		t.Fatalf("SummarizeGrade4Export failed: %v", err)
	}
	if sum.DiagnosticCoverage.LinkedAttempts != grade4OwnerDiagMaxEvents ||
		sum.DiagnosticCoverage.TotalAttempts != wantTotal ||
		sum.DiagnosticCoverage.OutsideRetainedWindowAttempts != 10 ||
		sum.DiagnosticCoverage.UnknownProvenanceAttempts != 2 ||
		sum.DiagnosticCoverage.EvictedEvents != 10 ||
		sum.DiagnosticCoverage.RetainedSince != retainedStart.Format(time.RFC3339) ||
		sum.LegacyUnknownAttempts != 2 {
		t.Fatalf("summary diagnostic coverage mismatch: %+v (legacy=%d)", sum.DiagnosticCoverage, sum.LegacyUnknownAttempts)
	}

	// Second learner with zero eviction: old unlinked attempt predating the sole
	// retained event must stay "unknown" (never falsely labeled outside_retained_window).
	sess2, err := h.db.CreateSession(uNoEvict.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess2.ID, StudentID: uNoEvict.ID, ConceptID: "arith.add.single",
		Question: "Old unlinked", Answer: "2", Correct: true,
		ElapsedSeconds: 2, Source: "quiz", Timestamp: baseTS.Add(-24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	rowNew, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess2.ID, StudentID: uNoEvict.ID, ConceptID: "arith.add.single",
		Question: "Fresh linked", Answer: "3", Correct: true,
		ElapsedSeconds: 2, Source: "quiz", Timestamp: baseTS,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app.appendGrade4DiagEvent(uNoEvict.ID, grade4DiagEvent{
		EventID:          grade4OpaqueID("ev", uNoEvict.ID, "noevict-1"),
		EventType:        "attempt_recorded",
		Timestamp:        baseTS.Format(time.RFC3339),
		Source:           "quiz",
		ConceptID:        "arith.add.single",
		ItemRef:          grade4ItemRef(uNoEvict.ID, "arith.add.single", "Fresh linked"),
		AttemptRef:       grade4AttemptRef(uNoEvict.ID, rowNew),
		FirstVerdict:     "correct",
		FeedbackIncluded: "included",
		HelpStatus:       "none",
	})
	var env2 exportPayloadEnvelope
	if err := json.Unmarshal(exportJSON(uNoEvict.ID), &env2); err != nil {
		t.Fatal(err)
	}
	if env2.Diagnostics.Meta.EvictedEvents != 0 || env2.Diagnostics.OutsideRetainedWindowAttempts != 0 || env2.Diagnostics.UnknownProvenanceAttempts != 1 || env2.Diagnostics.LinkedAttempts != 1 {
		t.Fatalf("zero-eviction learner must keep unlinked attempt unknown, got meta=%+v total=%d linked=%d outside=%d unknown=%d",
			env2.Diagnostics.Meta, env2.Diagnostics.TotalAttempts, env2.Diagnostics.LinkedAttempts,
			env2.Diagnostics.OutsideRetainedWindowAttempts, env2.Diagnostics.UnknownProvenanceAttempts)
	}

	// Legacy export JSON without total_attempts/linked_attempts must still
	// derive exact linked vs unknown counts from attempt provenance rows.
	legacyExportJSON, _ := json.Marshal(exportPayloadEnvelope{
		Diagnostics: &familyDiagnosticBundle{
			Meta: diagnosticMeta{SchemaVersion: "nightfall.diagnostic.v1", ExportedAt: baseTS.Format(time.RFC3339)},
			Attempts: []diagnosticAttemptRow{
				{ConceptID: "arith.add.single", Source: "quiz", Timestamp: baseTS.Format(time.RFC3339), Correct: true, Provenance: "recorded"},
				{ConceptID: "arith.add.single", Source: "quiz", Timestamp: baseTS.Format(time.RFC3339), Correct: true, Provenance: "recorded"},
				{ConceptID: "arith.add.single", Source: "quiz", Timestamp: baseTS.Format(time.RFC3339), Correct: false, Provenance: "unknown"},
			},
			LegacyUnknownAttempts: 1,
		},
	})
	sumLeg, err := SummarizeGrade4Export(legacyExportJSON)
	if err != nil {
		t.Fatalf("SummarizeGrade4Export(legacy) failed: %v", err)
	}
	if sumLeg.DiagnosticCoverage.TotalAttempts != 3 || sumLeg.DiagnosticCoverage.LinkedAttempts != 2 || sumLeg.DiagnosticCoverage.UnknownProvenanceAttempts != 1 || sumLeg.DiagnosticCoverage.OutsideRetainedWindowAttempts != 0 {
		t.Fatalf("legacy export coverage mismatch: %+v", sumLeg.DiagnosticCoverage)
	}
}

// TestGrade4STierInsightsExportAndStance verifies all 4 S-tier insight pillars:
//   - Pillar 1: deterministic mistake examples + observed patterns + independent/guided
//     misconception grouping on live owner export without leaking answer-key wording.
//   - Pillar 2: course-wide 7-day movement (retained, demonstrated, active gaps).
//   - Pillar 3: 6-strand course map totaling all 74 approved Grade 4 topics + blocked_by.
//   - Pillar 4: dynamic ParentStance (home_check on stuck topic vs hands_off on single slip)
//     and live summary attached directly to POST /api/admin/lantern/controls action=export.
func TestGrade4STierInsightsExportAndStance(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, stuckU := createExplainabilityOwnerAndLearner(t, h, "stierowner1", "S-Tier Stuck")
	_, _, freshU := createExplainabilityOwnerAndLearner(t, h, "stierowner2", "S-Tier Single Slip")

	now := time.Now().UTC()
	tenDaysAgo := now.Add(-10 * 24 * time.Hour)
	twoHoursAgo := now.Add(-2 * time.Hour)

	sess, err := h.db.CreateSession(stuckU.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		// Confirmed retained this week on arith.add.single (10d ago + today).
		{SessionID: sess.ID, StudentID: stuckU.ID, ConceptID: "arith.add.single", Question: "What is 2 + 5?", Answer: "7", Expected: "7", Correct: true, ElapsedSeconds: 4, Source: "quiz", Timestamp: tenDaysAgo},
		{SessionID: sess.ID, StudentID: stuckU.ID, ConceptID: "arith.add.single", Question: "What is 3 + 6?", Answer: "9", Expected: "9", Correct: true, ElapsedSeconds: 4, Source: "review", Timestamp: twoHoursAgo},
		// Stuck on frac.ops.compare across 2 distinct hundredths misses (independent) + 1 practice miss (guided).
		{SessionID: sess.ID, StudentID: stuckU.ID, ConceptID: "frac.ops.compare", Question: `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, Answer: "=", Expected: "<", Correct: false, ElapsedSeconds: 2.5, Source: "quiz", Timestamp: twoHoursAgo},
		{SessionID: sess.ID, StudentID: stuckU.ID, ConceptID: "frac.ops.compare", Question: `Compare: \(\frac{3}{10} \_\_ \frac{30}{100}\) (enter <, = or >)`, Answer: "<", Expected: "=", Correct: false, ElapsedSeconds: 8, Source: "review", Timestamp: twoHoursAgo.Add(5 * time.Minute)},
		{SessionID: sess.ID, StudentID: stuckU.ID, ConceptID: "frac.ops.compare", Question: `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, Answer: ">", Expected: "<", Correct: false, ElapsedSeconds: 9, Source: "practice", Timestamp: twoHoursAgo.Add(10 * time.Minute)},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}

	code, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, stuckU.ID))
	if code != 200 {
		t.Fatalf("export failed (%d): %s", code, raw)
	}
	for _, forbidden := range []string{"password", "student_id", "expected", "token", "session_id"} {
		if strings.Contains(strings.ToLower(raw), forbidden) {
			t.Fatalf("export JSON leaked forbidden keyword %q", forbidden)
		}
	}
	var env exportPayloadEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatal(err)
	}
	// Pillar 3: 6 strands summing to all 74 Grade 4 concepts.
	if len(env.Strands) != 6 {
		t.Fatalf("expected 6 strands, got %d", len(env.Strands))
	}
	strandTotal := 0
	for _, st := range env.Strands {
		strandTotal += st.Total
	}
	if strandTotal != len(grade4ReviewedTopicOrder)+1 {
		t.Fatalf("strand totals %d must equal all %d approved Grade 4 topics", strandTotal, len(grade4ReviewedTopicOrder)+1)
	}
	// Pillar 1: frac.ops.compare surfaces recent misses, rushed count and hundredths pattern without 1/2.
	var cmpTopic *reviewedTopicSummary
	for i := range env.Topics {
		if env.Topics[i].ConceptID == "frac.ops.compare" {
			cmpTopic = &env.Topics[i]
			break
		}
	}
	if cmpTopic == nil || cmpTopic.MissCount != 3 || cmpTopic.DistinctMissCount != 2 || cmpTopic.UnresolvedIndepDistinct != 2 || cmpTopic.RushedMissCount != 1 {
		t.Fatalf("unexpected frac.ops.compare miss enrichment: %+v", cmpTopic)
	}
	if cmpTopic.ObservedPatternQuestions != 1 {
		t.Fatalf("expected ObservedPatternQuestions=1 since the two distinct questions have different diagnoses, got %d (%q)", cmpTopic.ObservedPatternQuestions, cmpTopic.ObservedPattern)
	}
	if len(cmpTopic.RecentMisses) != 3 || !strings.Contains(cmpTopic.ObservedPattern, "100") || strings.Contains(cmpTopic.ObservedPattern, "1/2") {
		t.Fatalf("expected hundredths pattern without 1/2 and 3 recent misses, got %+v", cmpTopic)
	}
	// Pillar 2: course-wide 7-day movement captures retained + active gap.
	if env.CourseWeekly == nil || env.CourseWeekly.Independent != 3 || env.CourseWeekly.Correct != 1 || env.CourseWeekly.ActiveTopics != 2 {
		t.Fatalf("unexpected course_weekly: %+v", env.CourseWeekly)
	}
	if len(env.CourseWeekly.ConfirmedRetained) != 1 || len(env.CourseWeekly.NewOrUnresolvedNeeds) != 1 {
		t.Fatalf("expected 1 confirmed retained and 1 active gap this week, got %+v", env.CourseWeekly)
	}
	// Pillar 4: dynamic home_check stance targeting frac.ops.compare + live export summary.
	if env.Stance == nil || env.Stance.Mode != "home_check" || env.Stance.FocusConceptID != "frac.ops.compare" {
		t.Fatalf("expected home_check stance on frac.ops.compare, got %+v", env.Stance)
	}
	if strings.Contains(strings.ToLower(env.Stance.Offline), "equal rows") {
		t.Fatalf("stance offline prompt must be topic-aware, not hardcoded Lantern rows: %q", env.Stance.Offline)
	}
	for _, txt := range []string{env.Stance.Ask, env.Stance.Offline, cmpTopic.RecentMisses[0].Question} {
		if strings.Contains(txt, "$") || strings.Contains(txt, `\frac`) {
			t.Fatalf("parent plain text must not leak raw LaTeX: %q", txt)
		}
	}
	if env.Summary == nil || len(env.Summary.RecurringMisconceptions) < 2 || len(env.Summary.Strands) != 6 || env.Summary.WeeklyDelta == nil {
		t.Fatalf("expected live export summary with partitioned misconceptions, strands and weekly delta: %+v", env.Summary)
	}
	seenGroups := map[string]bool{}
	for _, mg := range env.Summary.RecurringMisconceptions {
		seenGroups[mg.SourceGroup] = true
	}
	if !seenGroups["independent"] || !seenGroups["guided"] {
		t.Fatalf("expected recurring_misconceptions strictly partitioned into independent and guided, got %+v", env.Summary.RecurringMisconceptions)
	}

	// Single isolated miss learner must receive hands_off stance.
	sess2, err := h.db.CreateSession(freshU.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess2.ID, StudentID: freshU.ID, ConceptID: "frac.ops.compare",
		Question: `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, Answer: "=", Expected: "<",
		Correct: false, ElapsedSeconds: 7, Source: "quiz", Timestamp: twoHoursAgo,
	}); err != nil {
		t.Fatal(err)
	}
	code2, _, raw2 := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
		fmt.Sprintf(`{"student_id":%q}`, freshU.ID))
	if code2 != 200 {
		t.Fatalf("evidence fetch failed (%d): %s", code2, raw2)
	}
	var env2 exportPayloadEnvelope
	if err := json.Unmarshal([]byte(raw2), &env2); err != nil {
		t.Fatal(err)
	}
	if env2.Stance == nil || env2.Stance.Mode != "hands_off" || !strings.Contains(env2.Stance.Reason, "cannot confirm a pattern") {
		t.Fatalf("single isolated miss must keep hands_off stance without overclaiming a pattern, got %+v", env2.Stance)
	}

	// Verify strand classification for edge concepts and escaped currency cleanup.
	dag := h.app.eng.GetDAG()
	for cid, wantStrand := range map[string]string{
		"arith.word.comparison":      "Multiplication, division and factors",
		"arith.ops.fact_families":    "Multiplication, division and factors",
		"arith.ops.doubling_halving": "Multiplication, division and factors",
		"arith.order_ops.basic":      "Multiplication, division and factors",
		"arith.estimate.sum":         "Addition and subtraction",
		"arith.word.multi_step":      "Measurement, data and patterns",
	} {
		if got := grade4StrandFor(dag, cid); got != wantStrand {
			t.Fatalf("grade4StrandFor(%s) = %q, want %q", cid, got, wantStrand)
		}
	}
	if got := cleanParentMathText(`Change from \$10.00 after spending \$4.25 is $\frac{23}{4}$ or $5.75$`); got != "Change from $10.00 after spending $4.25 is 23/4 or 5.75" {
		t.Fatalf("cleanParentMathText corrupted currency or LaTeX: %q", got)
	}

	// Return 1 regression: partial Lantern (only calculation demonstrated) must
	// count as in-progress (practiced), never promoting 1 calculation to whole-topic demonstrated.
	_, _, partialLantern := createExplainabilityOwnerAndLearner(t, h, "stierowner3", "Partial Lantern")
	sessPL, err := h.db.CreateSession(partialLantern.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessPL.ID, StudentID: partialLantern.ID, ConceptID: productConcept,
		Question: "6 × 25 = ?", Answer: "150", Expected: "150", Correct: true, ElapsedSeconds: 8, Source: "quiz", Timestamp: twoHoursAgo,
	}); err != nil {
		t.Fatal(err)
	}
	codePL, _, rawPL := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
		fmt.Sprintf(`{"student_id":%q}`, partialLantern.ID))
	if codePL != 200 {
		t.Fatalf("partial lantern evidence failed (%d): %s", codePL, rawPL)
	}
	var envPL exportPayloadEnvelope
	if err := json.Unmarshal([]byte(rawPL), &envPL); err != nil {
		t.Fatal(err)
	}
	for _, st := range envPL.Strands {
		if st.Strand == "Multiplication, division and factors" {
			if st.Demonstrated != 0 || st.Practiced != 1 {
				t.Fatalf("partial Lantern calculation must count as in-progress (practiced=1, demonstrated=0), got %+v", st)
			}
		}
	}

	// Return 3 regression: historical practice + quiz misses superseded by 3 later
	// independent successes (M25 Learner 4 near_doubles pattern) must stay hands_off.
	_, _, recoveredU := createExplainabilityOwnerAndLearner(t, h, "stierowner4", "Recovered Learner")
	sessRec, err := h.db.CreateSession(recoveredU.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		{SessionID: sessRec.ID, StudentID: recoveredU.ID, ConceptID: "arith.ops.near_doubles", Question: "6 + 7 = ?", Answer: "12", Expected: "13", Correct: false, ElapsedSeconds: 5, Source: "practice", Timestamp: now.Add(-28 * 24 * time.Hour)},
		{SessionID: sessRec.ID, StudentID: recoveredU.ID, ConceptID: "arith.ops.near_doubles", Question: "7 + 8 = ?", Answer: "14", Expected: "15", Correct: false, ElapsedSeconds: 5, Source: "quiz", Timestamp: now.Add(-26 * 24 * time.Hour)},
		{SessionID: sessRec.ID, StudentID: recoveredU.ID, ConceptID: "arith.ops.near_doubles", Question: "8 + 9 = ?", Answer: "17", Expected: "17", Correct: true, ElapsedSeconds: 4, Source: "quiz", Timestamp: now.Add(-20 * 24 * time.Hour)},
		{SessionID: sessRec.ID, StudentID: recoveredU.ID, ConceptID: "arith.ops.near_doubles", Question: "5 + 6 = ?", Answer: "11", Expected: "11", Correct: true, ElapsedSeconds: 4, Source: "review", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{SessionID: sessRec.ID, StudentID: recoveredU.ID, ConceptID: "arith.ops.near_doubles", Question: "4 + 5 = ?", Answer: "9", Expected: "9", Correct: true, ElapsedSeconds: 4, Source: "review", Timestamp: twoHoursAgo},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	codeRec, _, rawRec := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
		fmt.Sprintf(`{"student_id":%q}`, recoveredU.ID))
	if codeRec != 200 {
		t.Fatalf("recovered evidence failed (%d): %s", codeRec, rawRec)
	}
	var envRec exportPayloadEnvelope
	if err := json.Unmarshal([]byte(rawRec), &envRec); err != nil {
		t.Fatal(err)
	}
	if envRec.Stance == nil || envRec.Stance.Mode != "hands_off" {
		t.Fatalf("recovered near_doubles must stay hands_off, got %+v", envRec.Stance)
	}
	if strings.Contains(strings.ToLower(envRec.Stance.Reason), "automatically") {
		t.Fatalf("hands_off reason must not promise unverified automatic follow-up: %q", envRec.Stance.Reason)
	}

	// Under-the-hood placement frontier trace: start diagnostic, answer one probe
	// via I don't know and confirm placement_started + placement_probe trace events
	// link directly to diagnostics.attempts by exact AttemptRef.
	_, _, placeU := createExplainabilityOwnerAndLearner(t, h, "stierowner5", "Placement Trace")
	pCode, pBody, pRaw := vcHTTP(t, h.mux, placeU.Token, http.MethodPost, "/api/goal/diagnostic",
		`{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`)
	if pCode != 200 {
		t.Fatalf("placement start failed (%d): %s", pCode, pRaw)
	}
	diagSID, _ := pBody["session_id"].(string)
	diagCID, _ := pBody["concept_id"].(string)
	diagWorkID, _ := pBody["work_id"].(string)
	aCode, _, aRaw := vcHTTP(t, h.mux, placeU.Token, http.MethodPost, "/api/goal/diagnostic/answer",
		fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"answer":"","elapsed":3,"dont_know":true}`, diagSID, diagCID, diagWorkID))
	if aCode != 200 {
		t.Fatalf("placement answer failed (%d): %s", aCode, aRaw)
	}
	eCode, _, eRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, placeU.ID))
	if eCode != 200 {
		t.Fatalf("placement export failed (%d): %s", eCode, eRaw)
	}
	var envPlace exportPayloadEnvelope
	if err := json.Unmarshal([]byte(eRaw), &envPlace); err != nil {
		t.Fatal(err)
	}
	sawStart, sawProbe := false, false
	for _, ev := range envPlace.Diagnostics.Events {
		if ev.EventType == "placement_started" && ev.PlacementBudget > 0 && ev.PlacementGoals == 4 {
			sawStart = true
		}
		if ev.EventType == "placement_probe" && ev.FirstVerdict == "dont_know" && ev.AttemptRef != "" && (ev.PlacementNextConcept != "" || ev.PlacementExitReason != "") {
			sawProbe = true
		}
	}
	if !sawStart || !sawProbe {
		t.Fatalf("expected placement_started and placement_probe frontier trace events, got %+v", envPlace.Diagnostics.Events)
	}
	if envPlace.Diagnostics.LinkedAttempts != 1 || envPlace.Diagnostics.UnknownProvenanceAttempts != 0 {
		t.Fatalf("placement attempt must link cleanly by AttemptRef: linked=%d unknown=%d", envPlace.Diagnostics.LinkedAttempts, envPlace.Diagnostics.UnknownProvenanceAttempts)
	}
}

// TestGrade4STierObservabilityPhases1to4 verifies the S-Tier Observability sprint:
//   - Phase 1: repeated practice_batch_served fetches in one sitting deduplicate,
//     and lifecycle overflow (>200) never evicts essential attempt/placement events.
//   - Phase 2: /api/next caches served recommendation so task starts attribute
//     selection_origin (recommended vs learner_selected vs scheduled_review vs resumed).
//   - Phase 3 & 4: export summary reconstructs routing_history, recovery_history
//     (delayed recovery vs continued difficulty), practice_burden and instructional_friction.
func TestGrade4STierObservabilityPhases1to4(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "obsowner1", "Observability Synthetic")

	// Phase 1A: 10 repeated practice_batch_served calls on the same concept sitting -> 1 stored event.
	for i := 0; i < 10; i++ {
		h.app.recordGrade4TaskLifecycle(u.ID, "practice_batch_served", "practice", "practice", "arith.add.single", "practice|arith.add.single", fmt.Sprintf("What is %d + 1?", i), false)
	}
	evsAfterBatch := h.app.loadGrade4DiagEvents(u.ID)
	batchCount := 0
	for _, ev := range evsAfterBatch {
		if ev.EventType == "practice_batch_served" {
			batchCount++
		}
	}
	if batchCount != 1 {
		t.Fatalf("expected repeated practice_batch_served in one sitting to dedupe to 1 event, got %d", batchCount)
	}

	// Phase 1B: 220 distinct lifecycle events must evict only lifecycle events,
	// never evicting an earlier essential attempt_recorded event.
	now := time.Now().UTC().Truncate(time.Second)
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	row1, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: "frac.ops.compare",
		Question: `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`,
		Answer:   "=", Expected: "<", Correct: false, ElapsedSeconds: 6, Source: "quiz",
		Timestamp: now.Add(-12 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	h.app.recordGrade4AttemptDiag(u.ID, "quiz", "frac.ops.compare", sess.ID, "k1", `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, row1, "PRACTICING", "", "PRACTICING", "", false, false, false, true, "none", "misconception_diagnosis", nil)
	for i := 0; i < grade4OwnerDiagMaxLifecycle+15; i++ {
		h.app.appendGrade4DiagEvent(u.ID, grade4DiagEvent{
			EventID:         grade4OpaqueID("ev", u.ID, fmt.Sprintf("life-%d", i)),
			EventType:       "task_started",
			Source:          "quiz",
			ConceptID:       "arith.add.single",
			StartedKind:     "quiz",
			SelectionOrigin: "recommended",
			Timestamp:       now.Add(-time.Duration(grade4OwnerDiagMaxLifecycle+20-i) * time.Second).Format(time.RFC3339),
		})
	}
	logNow := h.app.loadGrade4DiagLog(u.ID)
	if logNow.EvictedEvents != 0 || logNow.EvictedLifecycleEvents == 0 {
		t.Fatalf("lifecycle overflow must evict only lifecycle lane, not essential attempts: evicted=%d evictedLifecycle=%d", logNow.EvictedEvents, logNow.EvictedLifecycleEvents)
	}

	// Phase 2: /api/next caches served rec; starting a different concept attributes learner_selected (bypassed).
	nCode, _, nRaw := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/next", "")
	if nCode != 200 {
		t.Fatalf("/api/next failed (%d): %s", nCode, nRaw)
	}
	h.app.recordGrade4TaskLifecycle(u.ID, "task_started", "practice", "practice", "geo.basic.angles", "bypass-sess", "Angle check", false)

	// Phase 3 & 4: Add guided retry + fresh independent pass + delayed independent pass (10 days later)
	// on frac.ops.compare -> followed_by_delayed_recovery; continued difficulty on arith.sub.zeros;
	// plus a placement diagnostic miss on arith.add.carry -> independent pass -> verifies placement source_group
	// and diagnostic initial miss recovery tracking with explicit intervention_kind="none".
	for idx, a := range []struct {
		cid, q, ans, exp, src, interv string
		ok                            bool
		ts                            time.Time
	}{
		{"frac.ops.compare", `Compare: \(\frac{3}{10} \_\_ \frac{35}{100}\) (enter <, = or >)`, "<", "<", "practice", "none", true, now.Add(-12*24*time.Hour + 5*time.Minute)},
		{"frac.ops.compare", `Compare: \(\frac{7}{10} \_\_ \frac{65}{100}\) (enter <, = or >)`, ">", ">", "quiz", "none", true, now.Add(-11 * 24 * time.Hour)},
		{"frac.ops.compare", `Compare: \(\frac{6}{10} \_\_ \frac{60}{100}\) (enter <, = or >)`, "=", "=", "review", "none", true, now.Add(-1 * time.Hour)},
		{"arith.sub.zeros", "400 - 125 = ?", "325", "275", "quiz", "misconception_diagnosis", false, now.Add(-2 * time.Hour)},
		{"arith.sub.zeros", "500 - 238 = ?", "372", "262", "review", "misconception_diagnosis", false, now.Add(-30 * time.Minute)},
		{"arith.add.four_digit", "1400 + 2125 = ?", "3425", "3525", "diagnostic", "none", false, now.Add(-10 * 24 * time.Hour)},
		{"arith.add.four_digit", "2500 + 1238 = ?", "3738", "3738", "quiz", "none", true, now.Add(-9 * 24 * time.Hour)},
	} {
		rid, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: a.cid,
			Question: a.q, Answer: a.ans, Expected: a.exp, Correct: a.ok,
			ElapsedSeconds: 6, Source: a.src, Timestamp: a.ts,
		})
		if err != nil {
			t.Fatal(err)
		}
		h.app.recordGrade4AttemptDiag(u.ID, a.src, a.cid, sess.ID, fmt.Sprintf("obs-%d", idx), a.q, rid, "PRACTICING", "", "PRACTICING", "", a.ok, false, false, !a.ok && a.src != "diagnostic", "none", a.interv, nil)
	}

	eCode, _, eRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u.ID))
	if eCode != 200 {
		t.Fatalf("export failed (%d): %s", eCode, eRaw)
	}
	for _, forbidden := range []string{"password", "student_id", "expected", "token", "session_id"} {
		if strings.Contains(strings.ToLower(eRaw), forbidden) {
			t.Fatalf("observability export leaked forbidden keyword %q", forbidden)
		}
	}
	var env exportPayloadEnvelope
	if err := json.Unmarshal([]byte(eRaw), &env); err != nil {
		t.Fatal(err)
	}
	if env.Diagnostics.LinkedAttempts != 8 || env.Diagnostics.OutsideRetainedWindowAttempts != 0 || env.Diagnostics.UnknownProvenanceAttempts != 0 {
		t.Fatalf("expected 100%% linked attempts (8/8) despite lifecycle overflow, got linked=%d outside=%d unknown=%d",
			env.Diagnostics.LinkedAttempts, env.Diagnostics.OutsideRetainedWindowAttempts, env.Diagnostics.UnknownProvenanceAttempts)
	}
	if env.Summary == nil {
		t.Fatalf("expected live summary on owner export")
	}
	if env.Summary.RoutingHistory.TotalDecisions == 0 || env.Summary.RoutingHistory.BypassedCount < 1 {
		t.Fatalf("expected routing_history with bypassed learner_selected decision, got %+v", env.Summary.RoutingHistory)
	}
	recByCID := map[string]Grade4RecoverySequence{}
	for _, seq := range env.Summary.RecoveryHistory {
		recByCID[seq.ConceptID] = seq
	}
	if s := recByCID["frac.ops.compare"]; s.SequenceOutcome != "followed_by_delayed_recovery" || s.InterventionKind != "misconception_diagnosis" || !s.DelayedRecovery || s.GuidedRetryCorrect != 1 {
		t.Fatalf("expected frac.ops.compare followed_by_delayed_recovery sequence, got %+v", s)
	}
	if s := recByCID["arith.sub.zeros"]; s.SequenceOutcome != "followed_by_continued_difficulty" || !s.ContinuedDifficulty {
		t.Fatalf("expected arith.sub.zeros followed_by_continued_difficulty sequence, got %+v", s)
	}
	if s := recByCID["arith.add.four_digit"]; s.InitialMissSource != "diagnostic" || s.InterventionKind != "none" || s.SequenceOutcome != "followed_by_independent_recovery" {
		t.Fatalf("expected diagnostic miss on arith.add.four_digit with explicit intervention none and independent recovery, got %+v", s)
	}
	sawPlacementGroup := false
	for _, mg := range env.Summary.RecurringMisconceptions {
		if mg.ConceptID == "arith.add.four_digit" {
			if mg.SourceGroup != "placement" {
				t.Fatalf("placement diagnostic miss must have source_group=placement, got %+v", mg)
			}
			sawPlacementGroup = true
		}
	}
	if !sawPlacementGroup {
		t.Fatalf("expected placement diagnostic misconception group for arith.add.four_digit, got %+v", env.Summary.RecurringMisconceptions)
	}
	if env.Summary.InstructionalFriction.Count < 1 || env.Summary.InstructionalFriction.Denominator < 3 {
		t.Fatalf("expected instructional_friction flagging arith.sub.zeros with denominator >= 3, got %+v", env.Summary.InstructionalFriction)
	}
}

// TestGrade4P0ReturnsAndP1LearningIntelligence verifies all four 558e3a53 QA
// returns (recovery item freshness and post-miss re-evaluation, exact
// AttemptRef diagnosis parity across live and offline SummarizeGrade4Export,
// post-filter quiz feedback/intervention truthfulness and cache-miss unknown
// routing) plus P1 Learning Journeys and Learner Efficiency Audit signals.
func TestGrade4P0ReturnsAndP1LearningIntelligence(t *testing.T) {
	// Return 3a: bare verdict tokens never become worked_explanation.
	for _, bare := range []string{"Not quite.", "Not quite", "Incorrect", "Incorrect choice", "Try again.", "Correct!"} {
		if got := grade4InterventionKind(false, false, "", "", bare); got != "none" {
			t.Fatalf("bare feedback %q must map to intervention_kind=none, got %q", bare, got)
		}
		if isSubstantiveGrade4Feedback(bare) {
			t.Fatalf("bare feedback %q must not be classified as substantive", bare)
		}
	}
	if got := grade4InterventionKind(false, false, "", "Step 1: trade 1 ten for 10 ones.", "Not quite."); got != "worked_explanation" {
		t.Fatalf("substantive explanation must map to worked_explanation, got %q", got)
	}
	if got := grade4InterventionKind(false, false, "", "", "Compare the denominator sizes first."); got != "coaching_feedback" {
		t.Fatalf("substantive coaching feedback must map to coaching_feedback, got %q", got)
	}

	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	u := h.profile(t, true)

	// Return 4: task start on cache miss (without /api/next) must stay unknown,
	// never fabricating a served recommendation or learner bypass.
	h.app.cacheGrade4ServedRec(u.ID, nil)
	h.app.recordGrade4TaskLifecycle(u.ID, "task_started", "practice", "practice", "arith.add.four_digit", "direct-url-sess", "1200 + 3400 = ?", false)
	evAfterMiss := h.app.loadGrade4DiagEvents(u.ID)
	if len(evAfterMiss) == 0 {
		t.Fatalf("expected direct-start lifecycle event")
	}
	lastEv := evAfterMiss[len(evAfterMiss)-1]
	if lastEv.SelectionOrigin != "unknown" || lastEv.RecommendedKind != "" || lastEv.MatchedRecommendation != nil {
		t.Fatalf("cache miss must remain unknown without fabricated recommendation/match, got %+v", lastEv)
	}

	// Return 3b: real closed-book quiz miss filters out diagnosis/explanation on
	// the wire, so recorded quiz diagnostics must mark feedback_included=none and
	// intervention_kind=none rather than claiming instructional delivery.
	// First confirm the ineligible control: with arith.add.triple unmet under the
	// revised Grade 4 prerequisite chain, /api/quiz/session must refuse with 422.
	seedQuizLearned(t, h.db, u.ID, "arith.add.four_digit", string(mastery.StatusPracticing), 0.5)
	if err := h.db.AwardXP(u.ID, 150, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	ineligCode, _, ineligRaw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if ineligCode != http.StatusUnprocessableEntity || !strings.Contains(ineligRaw, quizNoCandidatesMessage) {
		t.Fatalf("expected 422 %q before seeding arith.add.triple prerequisite chain, got (%d): %s", quizNoCandidatesMessage, ineligCode, ineligRaw)
	}
	for _, prereqID := range []string{"arith.add.double", "arith.add.carry", "arith.add.triple"} {
		seedQuizLearned(t, h.db, u.ID, prereqID, string(mastery.StatusMastered), 0)
	}
	qCode, qBody, qRaw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qCode != 200 {
		t.Fatalf("quiz session start failed (%d): %s", qCode, qRaw)
	}
	qSessID, _ := qBody["session_id"].(string)
	qConceptID, _ := qBody["concept_id"].(string)
	aCode, aBody, aRaw := vcHTTP(t, h.mux, u.Token, http.MethodPost, "/api/quiz/answer",
		fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"answer":"-999999","elapsed":6}`, qSessID, qConceptID))
	if aCode != 200 {
		t.Fatalf("quiz wrong answer failed (%d): %s", aCode, aRaw)
	}
	if _, hasExpl := aBody["explanation"]; hasExpl {
		t.Fatalf("closed-book quiz response must withhold explanation, got %s", aRaw)
	}
	sawQuizEvent := false
	for _, ev := range h.app.loadGrade4DiagEvents(u.ID) {
		if ev.EventType == "attempt_recorded" && ev.Source == "quiz" && ev.ConceptID == qConceptID {
			sawQuizEvent = true
			if ev.FeedbackIncluded != "none" || ev.InterventionKind != "none" {
				t.Fatalf("filtered closed-book quiz miss must record feedback_included=none and intervention_kind=none, got fb=%q interv=%q", ev.FeedbackIncluded, ev.InterventionKind)
			}
		}
	}
	if !sawQuizEvent {
		t.Fatalf("expected recorded attempt_recorded event for closed-book quiz miss")
	}

	// Now build a held-out synthetic learner covering all P0 returns and P1 signals.
	_, ownerTok2, u2 := createExplainabilityOwnerAndLearner(t, h, "owner_heldout", "HeldOutProfile")
	sess, err := h.db.CreateSession(u2.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)

	// Record one direct cache-miss start and one served-recommendation start.
	h.app.cacheGrade4ServedRec(u2.ID, nil)
	h.app.recordGrade4TaskLifecycle(u2.ID, "task_started", "practice", "practice", "frac.ops.compare", "cache-miss-s1", "q", false)
	_, _, _ = vcHTTP(t, h.mux, u2.Token, http.MethodGet, "/api/next", "")
	h.app.recordGrade4TaskLifecycle(u2.ID, "task_started", "practice", "practice", "geo.basic.angles", "bypass-s2", "q", false)

	addAttempt := func(cid, q, ans, exp, expl, src, interv string, ok, fbInc bool, ts time.Time) {
		t.Helper()
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u2.ID, ConceptID: cid,
			Question: q, Answer: ans, Expected: exp, Explanation: expl, Correct: ok,
			ElapsedSeconds: 7, Source: src, Timestamp: ts,
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.recordGrade4AttemptDiag(u2.ID, src, cid, sess.ID, fmt.Sprintf("%s-%d", cid, rid), q, rid, "PRACTICING", "", "PRACTICING", "", ok, false, false, fbInc, "none", interv, nil)
	}

	// 1. Return 1A + Return 2: frac.ops.compare starts with 3/10 = 30/100 equality
	// miss, then two later 4/10 vs 45/100 misses (different diagnosis!), then
	// passes 7/10 vs 65/100 TWICE (exact repeat 10 days later).
	// -> Initial ObservedError MUST stay 3/10 equality in BOTH live and offline summary!
	// -> Repeat 7/10 vs 65/100 MUST NOT award DelayedRecovery!
	addAttempt("frac.ops.compare", `Compare: \(\frac{3}{10} \_\_ \frac{30}{100}\) (enter <, = or >)`, "<", "=", "3/10 = 30/100", "quiz", "none", false, false, now.Add(-15*24*time.Hour))
	addAttempt("frac.ops.compare", `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, ">", "<", "4/10 = 40/100", "practice", "misconception_diagnosis", false, true, now.Add(-14*24*time.Hour))
	addAttempt("frac.ops.compare", `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, ">", "<", "4/10 = 40/100", "practice", "misconception_diagnosis", false, true, now.Add(-14*24*time.Hour+2*time.Minute))
	addAttempt("frac.ops.compare", `Compare: \(\frac{7}{10} \_\_ \frac{65}{100}\) (enter <, = or >)`, ">", ">", "", "quiz", "none", true, false, now.Add(-12*24*time.Hour))
	addAttempt("frac.ops.compare", `Compare: \(\frac{7}{10} \_\_ \frac{65}{100}\) (enter <, = or >)`, ">", ">", "", "review", "none", true, false, now.Add(-1*24*time.Hour))

	// 2. Return 1B + Transfer: arith.sub.zeros has miss -> fresh pass -> relapse miss
	// -> two genuinely different fresh independent passes > 8 days apart.
	// -> Must clear ContinuedDifficulty, record RelapseCount=1, award DelayedRecovery
	//    and prompt_variation_unverified!
	addAttempt("arith.sub.zeros", "400 - 125 = ?", "375", "275", "Trade 1 hundred", "diagnostic", "none", false, false, now.Add(-20*24*time.Hour))
	addAttempt("arith.sub.zeros", "500 - 140 = ?", "360", "360", "", "quiz", "none", true, false, now.Add(-18*24*time.Hour))
	addAttempt("arith.sub.zeros", "600 - 235 = ?", "465", "365", "Trade across zeros", "review", "misconception_diagnosis", false, true, now.Add(-15*24*time.Hour))
	addAttempt("arith.sub.zeros", "700 - 248 = ?", "452", "452", "", "quiz", "none", true, false, now.Add(-12*24*time.Hour))
	addAttempt("arith.sub.zeros", "A library had 800 books and lent 364. How many remain?", "436", "436", "", "review", "none", true, false, now.Add(-2*24*time.Hour))

	// 3. Repeated unsuccessful explanation + overload day (4 consecutive misses on one day)
	// on arith.add.four_digit.
	addAttempt("arith.add.four_digit", "1400 + 2125 = ?", "3425", "3525", "Check hundreds", "practice", "misconception_diagnosis", false, true, now.Add(-3*24*time.Hour))
	addAttempt("arith.add.four_digit", "2500 + 1238 = ?", "3638", "3738", "Check hundreds", "practice", "misconception_diagnosis", false, true, now.Add(-3*24*time.Hour+2*time.Minute))
	addAttempt("arith.add.four_digit", "3100 + 1450 = ?", "4450", "4550", "Check hundreds", "practice", "worked_explanation", false, true, now.Add(-3*24*time.Hour+4*time.Minute))
	addAttempt("arith.add.four_digit", "4200 + 1310 = ?", "5410", "5510", "Check hundreds", "practice", "worked_explanation", false, true, now.Add(-3*24*time.Hour+6*time.Minute))

	// 4. Missed independent check opportunity: 4 guided practice passes, 0 quiz/review.
	for i := 0; i < 4; i++ {
		addAttempt("geo.basic.angles", fmt.Sprintf("What kind of angle measures %d degrees?", 20+i*10), "acute", "acute", "", "practice", "none", true, false, now.Add(-5*24*time.Hour+time.Duration(i)*time.Minute))
	}

	eCode, _, eRaw := vcHTTP(t, h.mux, ownerTok2, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u2.ID))
	if eCode != 200 {
		t.Fatalf("held-out export failed (%d): %s", eCode, eRaw)
	}
	for _, forbidden := range []string{"password", "student_id", "expected", "token", "session_id"} {
		if strings.Contains(strings.ToLower(eRaw), forbidden) {
			t.Fatalf("held-out export leaked forbidden keyword %q", forbidden)
		}
	}
	if outPath := os.Getenv("GRADE4_BLIND_EXPORT_OUT"); outPath != "" {
		if mkErr := os.MkdirAll(filepath.Dir(outPath), 0o755); mkErr == nil {
			_ = os.WriteFile(outPath, []byte(eRaw), 0o600)
		}
	}

	var env exportPayloadEnvelope
	if err := json.Unmarshal([]byte(eRaw), &env); err != nil {
		t.Fatal(err)
	}
	recomputed, err := SummarizeGrade4Export([]byte(eRaw))
	if err != nil {
		t.Fatal(err)
	}
	if env.Summary == nil {
		t.Fatalf("expected live summary on export")
	}

	// Verify live and offline SummarizeGrade4Export agree on initial diagnosis,
	// recovery outcomes, routing unknown origin, journeys and efficiency audit.
	for label, sum := range map[string]*Grade4ExportSummary{"live": env.Summary, "offline": recomputed} {
		if sum.RoutingHistory.UnknownOriginCount < 1 {
			t.Fatalf("%s: expected unknown_origin_count >= 1 for cache-miss start, got %+v", label, sum.RoutingHistory)
		}
		recMap := map[string]Grade4RecoverySequence{}
		for _, r := range sum.RecoveryHistory {
			recMap[r.ConceptID] = r
		}
		// Return 1A + Return 2 + Return 3 (stored explanation on closed-book quiz miss != delivered)
		cmp := recMap["frac.ops.compare"]
		if !strings.Contains(cmp.ObservedError, "3/10") || strings.Contains(cmp.ObservedError, "4/10") {
			t.Fatalf("%s: initial frac.ops.compare ObservedError must remain exact 3/10 equality diagnosis, got %q", label, cmp.ObservedError)
		}
		if cmp.InterventionKind != "none" {
			t.Fatalf("%s: closed-book quiz miss with stored explanation but fbIncluded=false must keep intervention_kind=none, got %q", label, cmp.InterventionKind)
		}
		if cmp.DelayedRecovery || cmp.RepeatedItemPasses != 1 || cmp.SequenceOutcome == "followed_by_delayed_recovery" {
			t.Fatalf("%s: repeated 7/10 vs 65/100 must NOT earn delayed recovery, got %+v", label, cmp)
		}
		// Return 1B
		sub := recMap["arith.sub.zeros"]
		if !sub.DelayedRecovery || sub.ContinuedDifficulty || sub.RelapseCount != 1 || sub.SequenceOutcome != "followed_by_delayed_recovery" {
			t.Fatalf("%s: post-relapse 2 fresh passes >8d apart must clear continued difficulty and earn delayed recovery, got %+v", label, sub)
		}

		// P1 LearningJourneys
		jMap := map[string]Grade4LearningJourney{}
		for _, j := range sum.LearningJourneys {
			jMap[j.ConceptID] = j
		}
		if j := jMap["arith.sub.zeros"]; j.PlacementOrigin != "tested_gap" || j.TransferEvidence != "prompt_variation_unverified" || j.DelayedRetention != "retained" || j.JourneyStage != "delayed_retention" {
			t.Fatalf("%s: unexpected arith.sub.zeros learning journey: %+v", label, j)
		}
		if j := jMap["frac.ops.compare"]; j.DelayedRetention != "unverified" || j.TransferEvidence != "unverified" || !strings.Contains(j.GapDiagnosis, "3/10") {
			t.Fatalf("%s: unexpected frac.ops.compare learning journey: %+v", label, j)
		}
		if j := jMap["geo.basic.angles"]; j.JourneyStage != "supported_only" || j.TransferEvidence != "no_opportunity" || j.DelayedRetention != "no_opportunity" || j.TimeToAdvancementAttempts != 0 || len(j.EvidenceRefs) == 0 {
			t.Fatalf("%s: geo.basic.angles must separate no_opportunity from difficulty with 0 advancement attempts and evidence refs, got %+v", label, j)
		}
		if sum.DelayedIndependentChecks.Count != 1 {
			t.Fatalf("%s: repeated delayed item must NOT be counted in delayed_independent_checks (expected 1 for arith.sub.zeros only), got %+v", label, sum.DelayedIndependentChecks)
		}

		// P1 EfficiencyAudit
		ea := sum.EfficiencyAudit
		if ea.RepeatedUnsuccessfulExplanations.Count < 1 || ea.RepeatedUnsuccessfulExplanations.Denominator < 1 {
			t.Fatalf("%s: expected repeated_unsuccessful_explanations >= 1 (arith.add.four_digit), got %+v", label, ea.RepeatedUnsuccessfulExplanations)
		}
		if ea.OverloadSignals.Count < 1 || ea.OverloadSignals.Denominator < 1 {
			t.Fatalf("%s: expected overload_signals >= 1 for 4 consecutive misses in one day, got %+v", label, ea.OverloadSignals)
		}
		if ea.MissedIndependentCheckOpportunities.Count < 1 || ea.MissedIndependentCheckOpportunities.Denominator < 1 {
			t.Fatalf("%s: expected missed_independent_check_opportunities >= 1 (geo.basic.angles), got %+v", label, ea.MissedIndependentCheckOpportunities)
		}
		if ea.EvidenceStateBreakdown["no_opportunity"] < 1 || ea.EvidenceStateBreakdown["unresolved_difficulty"] < 1 || ea.EvidenceStateBreakdown["verified_progress"] < 1 {
			t.Fatalf("%s: expected distinct verified_progress, unresolved_difficulty and no_opportunity states, got %+v", label, ea.EvidenceStateBreakdown)
		}
	}
}

// TestGrade4OwnerReport203f91dcReturns locks down all three 203f91dc QA returns:
//  1. First-ever miss on a delayed review >= 7d after earlier independent passes
//     must report delayed_retention="lapsed" and journey_stage="delayed_lapse".
//  2. Trailing punctuation ("111 + 111 = ?" vs "112 + 111 = ?.") and thousands
//     separators ("8,841 x 2" vs "404 x 6") must not fabricate prompt variation
//     or transfer.
//  3. MissedIndependentCheckOpportunities must cite the last CORRECT guided
//     attempt (never a subsequent miss), and independent_fresh_success journeys
//     must always include their supporting quiz/review refs even after 4+ practices.
func TestGrade4OwnerReport203f91dcReturns(t *testing.T) {
	if a, b := grade4PromptTemplateKey("111 + 111 = ?"), grade4PromptTemplateKey("112 + 111 = ?."); a != b {
		t.Fatalf("punctuation must not split template keys: %q vs %q", a, b)
	}
	if a, b := grade4PromptTemplateKey("Compute 8,841 × 2"), grade4PromptTemplateKey("Compute 404 × 6"); a != b {
		t.Fatalf("thousands commas must not split template keys: %q vs %q", a, b)
	}

	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "owner_203f", "ReturnCheckLearner")
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	addRow := func(cid, q, ans, exp, src string, ok bool, ts time.Time) int64 {
		t.Helper()
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: cid,
			Question: q, Answer: ans, Expected: exp, Correct: ok,
			ElapsedSeconds: 6, Source: src, Timestamp: ts,
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.recordGrade4AttemptDiag(u.ID, src, cid, sess.ID, fmt.Sprintf("r-%d", rid), q, rid, "PRACTICING", "", "PRACTICING", "", ok, false, false, false, "none", "none", nil)
		return rid
	}

	// Return 1: two independent passes on separate days, then first-ever miss 9 days later.
	addRow("arith.add.double", "25 + 17 = ?", "42", "42", "quiz", true, now.Add(-12*24*time.Hour))
	addRow("arith.add.double", "23 + 18 = ?", "41", "41", "quiz", true, now.Add(-10*24*time.Hour))
	addRow("arith.add.double", "24 + 16 = ?", "39", "40", "review", false, now.Add(-1*24*time.Hour))

	// Return 2: thousands separator and trailing punctuation must stay same template.
	addRow("arith.mult.triple", "Compute 8,841 × 2", "17682", "17682", "quiz", true, now.Add(-8*24*time.Hour))
	addRow("arith.mult.triple", "Compute 404 × 6.", "2424", "2424", "quiz", true, now.Add(-6*24*time.Hour))

	// Return 3a: 4 correct guided angle items followed by a 5th miss (130 deg).
	var fourthCorrectID int64
	for i := 0; i < 4; i++ {
		fourthCorrectID = addRow("geo.basic.angles", fmt.Sprintf("What kind of angle measures %d degrees?", 20+i*10), "acute", "acute", "practice", true, now.Add(-4*24*time.Hour+time.Duration(i)*time.Minute))
	}
	fifthMissID := addRow("geo.basic.angles", "What kind of angle measures 130 degrees?", "acute", "obtuse", "practice", false, now.Add(-4*24*time.Hour+5*time.Minute))

	// Return 3b: 5 guided practice passes followed by 2 independent review passes.
	for i := 0; i < 5; i++ {
		addRow("arith.add.missing_addend", fmt.Sprintf("%d + __ = %d", 10+i, 25+i), "15", "15", "practice", true, now.Add(-11*24*time.Hour+time.Duration(i)*time.Minute))
	}
	addRow("arith.add.missing_addend", "18 + __ = 35", "17", "17", "review", true, now.Add(-9*24*time.Hour))
	addRow("arith.add.missing_addend", "22 + __ = 49", "27", "27", "review", true, now.Add(-1*24*time.Hour))

	eCode, _, eRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u.ID))
	if eCode != 200 {
		t.Fatalf("export failed (%d): %s", eCode, eRaw)
	}
	sum, err := SummarizeGrade4Export([]byte(eRaw))
	if err != nil {
		t.Fatal(err)
	}
	jMap := map[string]Grade4LearningJourney{}
	for _, j := range sum.LearningJourneys {
		jMap[j.ConceptID] = j
	}
	// Assert Return 1 (including both prior fresh independent pass and delayed miss citations)
	if j := jMap["arith.add.double"]; j.DelayedRetention != "lapsed" || j.JourneyStage != "delayed_lapse" {
		t.Fatalf("first-ever miss 9d after independent passes must be delayed_lapse/lapsed, got %+v", j)
	} else {
		hasPrior, hasMiss := false, false
		for _, r := range j.EvidenceRefs {
			if r.Detail == "prior_fresh_independent_pass" {
				hasPrior = true
			}
			if r.Detail == "initial_miss" {
				hasMiss = true
			}
		}
		if !hasPrior || !hasMiss {
			t.Fatalf("delayed_lapse journey must cite both prior_fresh_independent_pass and initial_miss, got %+v", j.EvidenceRefs)
		}
	}
	// Assert Return 2
	if j := jMap["arith.mult.triple"]; j.TransferEvidence != "same_template_only" || j.JourneyStage == "independent_transfer" {
		t.Fatalf("thousands commas / punctuation must not earn transfer or prompt variation, got %+v", j)
	}
	// Assert Return 3a: missed check ref must point to 4th correct attempt, never 5th miss
	fourthRef := grade4AttemptRef(u.ID, fourthCorrectID)
	fifthRef := grade4AttemptRef(u.ID, fifthMissID)
	foundAngleOpp := false
	for _, r := range sum.EfficiencyAudit.MissedIndependentCheckOpportunities.Records {
		if r.ConceptID == "geo.basic.angles" {
			foundAngleOpp = true
			if r.AttemptRef == fifthRef || r.AttemptRef != fourthRef {
				t.Fatalf("missed independent check ref must cite 4th correct (%s), never 5th miss (%s), got %+v", fourthRef, fifthRef, r)
			}
		}
	}
	if !foundAngleOpp {
		t.Fatalf("expected geo.basic.angles in missed_independent_check_opportunities")
	}
	// Assert Return 3b: independent_fresh_success journey must include quiz/review ref in evidence_refs
	if j := jMap["arith.add.missing_addend"]; !j.IndependentFreshSuccess {
		t.Fatalf("expected arith.add.missing_addend independent_fresh_success, got %+v", j)
	} else {
		hasIndepRef := false
		for _, r := range j.EvidenceRefs {
			if r.Source == "quiz" || r.Source == "review" {
				hasIndepRef = true
				break
			}
		}
		if !hasIndepRef {
			t.Fatalf("independent_fresh_success journey must include supporting quiz/review ref in evidence_refs, got %+v", j.EvidenceRefs)
		}
	}
}

// TestGrade4VSYRepairsAndEvictionBoundary covers the post-Virtual-School-Year
// server repairs and Codex's exact eviction cutoff audit:
//  1. 4 consecutive guided-practice misses on geo.quad.area produce non-empty
//     observed_diagnosis and escalate parent stance to home_check (explicitly
//     labeled as guided practice, clearing back to hands_off on recovery).
//  2. Same-second evicted attempt (ID < minRetainedAttemptID) is classified
//     outside_retained_window, while a same-second genuinely missing attempt
//     (ID > minRetainedAttemptID) stays conservatively unknown.
//  3. RecurringMisconceptions normalizes numeric examples so 4 hundreds-column
//     misses with different digits aggregate into one group (count=4, items=4).
func TestGrade4VSYRepairsAndEvictionBoundary(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "vsyrepairsowner", "VSY Repairs Synthetic")
	_, _, uEvict := createExplainabilityOwnerAndLearner(t, h, "vsyevictowner", "VSY Evict Boundary")

	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second).Add(-2 * time.Minute)

	// 1. Four consecutive guided-practice misses on geo.quad.area -> home_check + diagnosis.
	areaPrompts := []struct{ q, wrong, exp string }{
		{"A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?", "29", "28"},
		{"A rectangular floor is 8 meters long and 5 meters wide. What is its area, in square meters?", "41", "40"},
		{"A rectangular rug has an area of 48 square feet and a length of 8 feet. What is its width, in feet?", "7", "6"},
		{"A square tile patio has a side length of 6 feet. What is its area, in square feet?", "37", "36"},
	}
	for i, ap := range areaPrompts {
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "geo.quad.area",
			Question: ap.q, Answer: ap.wrong, Expected: ap.exp, Correct: false,
			ElapsedSeconds: 8, Source: "practice", Timestamp: now.Add(-time.Duration(10-i) * time.Minute),
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.recordGrade4AttemptDiag(u.ID, "practice", "geo.quad.area", sess.ID, fmt.Sprintf("area-%d", i), ap.q, rid, "LEARNING", "", "LEARNING", "", false, false, false, true, "none", "misconception_diagnosis", nil)
	}

	// 3. Four hundreds-column addition misses with different numbers -> 1 normalized misconception group.
	addMisses := []struct{ q, wrong, exp string }{
		{"2,341 + 1,422 = ?", "3,663", "3,763"},
		{"3,215 + 2,531 = ?", "5,646", "5,746"},
		{"4,128 + 1,641 = ?", "5,669", "5,769"},
		{"5,234 + 3,412 = ?", "8,546", "8,646"},
	}
	for i, am := range addMisses {
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.four_digit",
			Question: am.q, Answer: am.wrong, Expected: am.exp, Correct: false,
			ElapsedSeconds: 9, Source: "practice", Timestamp: now.Add(-time.Duration(20-i) * time.Minute),
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.recordGrade4AttemptDiag(u.ID, "practice", "arith.add.four_digit", sess.ID, fmt.Sprintf("add-%d", i), am.q, rid, "LEARNING", "", "LEARNING", "", false, false, false, true, "none", "misconception_diagnosis", nil)
	}

	exportFor := func(studentID string) ([]byte, exportPayloadEnvelope) {
		c, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, studentID))
		if c != 200 {
			t.Fatalf("export failed (%d): %s", c, raw)
		}
		var env exportPayloadEnvelope
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			t.Fatal(err)
		}
		return []byte(raw), env
	}

	rawBefore, envBefore := exportFor(u.ID)
	if envBefore.Stance == nil || envBefore.Stance.Mode != "home_check" {
		t.Fatalf("expected parent stance home_check after 4 consecutive guided-practice misses, got %+v", envBefore.Stance)
	}
	if !strings.Contains(strings.ToLower(envBefore.Stance.Reason), "guided-practice") {
		t.Fatalf("expected guided-practice escalation wording (not claiming independent failure), got %q", envBefore.Stance.Reason)
	}
	diagSeen := 0
	for _, a := range envBefore.Diagnostics.Attempts {
		if a.ConceptID == "geo.quad.area" && strings.TrimSpace(a.ObservedDiagnosis) != "" {
			diagSeen++
		}
	}
	if diagSeen != len(areaPrompts) {
		t.Fatalf("expected observed_diagnosis on all %d geo.quad.area misses, got %d", len(areaPrompts), diagSeen)
	}

	sumBefore, err := SummarizeGrade4Export(rawBefore)
	if err != nil {
		t.Fatal(err)
	}
	addGroups := 0
	for _, rm := range sumBefore.RecurringMisconceptions {
		if rm.ConceptID == "arith.add.four_digit" {
			addGroups++
			if rm.Count != 4 || rm.DistinctItems != 4 {
				t.Fatalf("expected normalized hundreds-column group count=4 distinct=4, got %+v", rm)
			}
		}
	}
	if addGroups != 1 {
		t.Fatalf("expected 1 aggregated arith.add.four_digit misconception group, got %d (%+v)", addGroups, sumBefore.RecurringMisconceptions)
	}

	// Recovery on both topics clears the guided-practice home_check escalation.
	for _, rec := range []struct{ cid, q, ans string }{
		{"geo.quad.area", "Find the area of a rectangle with length 6 cm and width 5 cm.", "30"},
		{"arith.add.four_digit", "1,234 + 2,345 = ?", "3,579"},
	} {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: rec.cid,
			Question: rec.q, Answer: rec.ans, Expected: rec.ans, Correct: true,
			ElapsedSeconds: 7, Source: "practice", Timestamp: now.Add(time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	_, envAfter := exportFor(u.ID)
	if envAfter.Stance != nil && envAfter.Stance.Mode == "home_check" {
		t.Fatalf("expected home_check to clear after guided-practice recovery, got %+v", envAfter.Stance)
	}

	// 2. Exact eviction cutoff boundary:
	//    Evicted attempt #5 shares the EXACT SAME timestamp second as earliest
	//    retained attempt #6 (retained_since) -> must be outside_retained_window.
	//    Unlinked attempt added AFTER #6 sharing the EXACT SAME timestamp second
	//    as retained_since -> must stay conservatively unknown.
	sessE, err := h.db.CreateSession(uEvict.ID)
	if err != nil {
		t.Fatal(err)
	}
	cutoffTS := now.Add(-1 * time.Hour)
	const totalBoundary = grade4OwnerDiagMaxEvents + 5
	for i := 0; i < totalBoundary; i++ {
		// Indices 0..4 get evicted; index 5 is earliest retained. Make index 4
		// (last evicted) and index 5 (first retained) share exact cutoffTS.
		ts := cutoffTS.Add(time.Duration(i-5) * time.Second)
		if i == 4 || i == 5 {
			ts = cutoffTS
		}
		q := fmt.Sprintf("Compute %d + 2", i)
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessE.ID, StudentID: uEvict.ID, ConceptID: "arith.add.single",
			Question: q, Answer: fmt.Sprintf("%d", i+2), Expected: fmt.Sprintf("%d", i+2),
			Correct: true, ElapsedSeconds: 3, Source: "practice", Timestamp: ts,
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.appendGrade4DiagEvent(uEvict.ID, grade4DiagEvent{
			EventID:          grade4OpaqueID("ev", uEvict.ID, fmt.Sprintf("bnd-%d", i)),
			EventType:        "attempt_recorded",
			Timestamp:        ts.Format(time.RFC3339),
			Source:           "practice",
			ConceptID:        "arith.add.single",
			ItemRef:          grade4ItemRef(uEvict.ID, "arith.add.single", q),
			AttemptRef:       grade4AttemptRef(uEvict.ID, rid),
			FirstVerdict:     "correct",
			FeedbackIncluded: "included",
			HelpStatus:       "none",
		})
	}
	// Insert one genuinely unlinked attempt AFTER the cutoff with exact cutoffTS.
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessE.ID, StudentID: uEvict.ID, ConceptID: "arith.add.single",
		Question: "Genuinely unlinked same-second check", Answer: "9", Expected: "9",
		Correct: true, ElapsedSeconds: 3, Source: "practice", Timestamp: cutoffTS,
	}); err != nil {
		t.Fatal(err)
	}
	_, envE := exportFor(uEvict.ID)
	dE := envE.Diagnostics
	if dE.LinkedAttempts != grade4OwnerDiagMaxEvents || dE.OutsideRetainedWindowAttempts != 5 || dE.UnknownProvenanceAttempts != 1 {
		t.Fatalf("exact cutoff boundary mismatch: linked=%d(want %d) outside=%d(want 5) unknown=%d(want 1)",
			dE.LinkedAttempts, grade4OwnerDiagMaxEvents, dE.OutsideRetainedWindowAttempts, dE.UnknownProvenanceAttempts)
	}
}

// TestGrade4PlacementProbeIdentityAndRetryReportingSentinel locks EU-05 parent
// report attempt-versus-question reconciliation using durable probe identity:
//   - 20 presented probes + 1 retry on probe 2 = 21 attempts, 20 questions, 19 right.
//   - Two distinct probes with identical question text = 2 attempts, 2 questions
//     (never collapsed by text matching).
//   - Historical diagnostic attempts without probe identity leave placement_questions
//     omitted/0 (unknown) rather than guessing from question text.
func TestGrade4PlacementProbeIdentityAndRetryReportingSentinel(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, uRetry := createExplainabilityOwnerAndLearner(t, h, "owner_eu05", "RetryCounts")
	uSameText := h.profile(t, true)
	uLegacy := h.profile(t, true)
	now := time.Now().UTC().Truncate(time.Second)

	type eu05WeeklyWire struct {
		PlacementItems     int  `json:"placement_items"`
		PlacementQuestions int  `json:"placement_questions"`
		PlacementCorrect   *int `json:"placement_correct"`
		PlacementTopics    int  `json:"placement_topics"`
	}
	fetchCourseWeekly := func(studentID string) eu05WeeklyWire {
		t.Helper()
		code, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
			fmt.Sprintf(`{"student_id":%q}`, studentID))
		if code != 200 {
			t.Fatalf("evidence fetch failed (%d): %s", code, raw)
		}
		var resp struct {
			CourseWeekly *eu05WeeklyWire `json:"course_weekly"`
		}
		if err := json.Unmarshal([]byte(raw), &resp); err != nil || resp.CourseWeekly == nil {
			t.Fatalf("decode course_weekly failed: err=%v raw=%s", err, raw)
		}
		return *resp.CourseWeekly
	}

	// 1. 20 presented probes + 1 retry on probe #2 (miss then correct) = 21 attempts, 20 questions, 19 right.
	sess1, err := h.db.CreateSession(uRetry.ID)
	if err != nil {
		t.Fatal(err)
	}
	topics := concepts.Grade4ReviewedTopics()
	for i := 0; i < 20; i++ {
		cid := topics[i%12].ID
		q := fmt.Sprintf("Probe %d for %s", i+1, cid)
		ok := i != 5 // probe 6 genuinely missed once
		probeKey := fmt.Sprintf("%s:probe:%s.%d.false", sess1.ID, cid, (i/12)+1)
		if i == 1 {
			// Probe 2: initial miss (.false) followed by retry (.true) sharing the same base probe.
			ridMiss, rerr := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess1.ID, StudentID: uRetry.ID, ConceptID: cid,
				Question: q, Answer: "999", Expected: "42", Correct: false,
				ElapsedSeconds: 5, Source: "diagnostic", Timestamp: now.Add(-20 * time.Minute),
			})
			if rerr != nil {
				t.Fatal(rerr)
			}
			h.app.recordGrade4PlacementProbe(uRetry.ID, sess1.ID, probeKey, cid, q, ridMiss, false, false, 2, 20, cid, "", "")

			retryKey := fmt.Sprintf("%s:probe:%s.%d.true", sess1.ID, cid, (i/12)+1)
			ridRetry, rerr := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess1.ID, StudentID: uRetry.ID, ConceptID: cid,
				Question: q, Answer: "42", Expected: "42", Correct: true,
				ElapsedSeconds: 6, Source: "diagnostic", Timestamp: now.Add(-19 * time.Minute),
			})
			if rerr != nil {
				t.Fatal(rerr)
			}
			h.app.recordGrade4PlacementProbe(uRetry.ID, sess1.ID, retryKey, cid, q, ridRetry, false, true, 2, 20, cid, "", "")
			continue
		}
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess1.ID, StudentID: uRetry.ID, ConceptID: cid,
			Question: q, Answer: "42", Expected: "42", Correct: ok,
			ElapsedSeconds: 5, Source: "diagnostic", Timestamp: now.Add(-time.Duration(25-i) * time.Minute),
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		h.app.recordGrade4PlacementProbe(uRetry.ID, sess1.ID, probeKey, cid, q, rid, false, ok, i+1, 20, cid, "", "")
	}
	cw1 := fetchCourseWeekly(uRetry.ID)
	if cw1.PlacementItems != 21 || cw1.PlacementQuestions != 20 || cw1.PlacementCorrect == nil || *cw1.PlacementCorrect != 19 {
		t.Fatalf("EU-05 retry reporting mismatch: items=%d(want 21) questions=%d(want 20) correct=%v(want 19)",
			cw1.PlacementItems, cw1.PlacementQuestions, cw1.PlacementCorrect)
	}

	// 2. Two distinct probes with identical question text must count as 2 questions, not 1.
	sess2, err := h.db.CreateSession(uSameText.ID)
	if err != nil {
		t.Fatal(err)
	}
	for probeNum := 1; probeNum <= 2; probeNum++ {
		q := "What is 21 × 2?"
		rid, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess2.ID, StudentID: uSameText.ID, ConceptID: "arith.mult.double",
			Question: q, Answer: "42", Expected: "42", Correct: true,
			ElapsedSeconds: 5, Source: "diagnostic", Timestamp: now.Add(-time.Duration(5-probeNum) * time.Minute),
		})
		if rerr != nil {
			t.Fatal(rerr)
		}
		pKey := fmt.Sprintf("%s:probe:arith.mult.double.%d.false", sess2.ID, probeNum)
		h.app.recordGrade4PlacementProbe(uSameText.ID, sess2.ID, pKey, "arith.mult.double", q, rid, false, true, probeNum, 20, "", "", "")
	}
	cw2 := fetchCourseWeekly(uSameText.ID)
	if cw2.PlacementItems != 2 || cw2.PlacementQuestions != 2 {
		t.Fatalf("EU-05 two separate probes with matching text must remain 2 questions: %+v", cw2)
	}

	// 3. Historical attempts without probe identity keep placement_questions unknown (0).
	sess3, err := h.db.CreateSession(uLegacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, rerr := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess3.ID, StudentID: uLegacy.ID, ConceptID: "arith.mult.double",
			Question: "What is 21 × 2?", Answer: "42", Expected: "42", Correct: true,
			ElapsedSeconds: 5, Source: "diagnostic", Timestamp: now.Add(-time.Duration(10-i) * time.Minute),
		}); rerr != nil {
			t.Fatal(rerr)
		}
	}
	cw3 := fetchCourseWeekly(uLegacy.ID)
	if cw3.PlacementItems != 3 || cw3.PlacementQuestions != 0 {
		t.Fatalf("EU-05 legacy attempts without probe identity must keep placement_questions=0 (unknown), got %+v", cw3)
	}

	// Replaying "I don't know" should record uncertainty once without credit.
	t.Run("uncertainty across Sky and the parent report", func(t *testing.T) {
		token, id := quizGuest(t, h.mux)
		code, start, raw := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic",
			`{"concept_ids":["arith.add.single","arith.sub.single","arith.add.double"]}`)
		if code != 200 {
			t.Fatal(raw)
		}
		cid := start["concept_id"].(string)
		answer := fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"elapsed":3,"dont_know":true}`,
			start["session_id"], cid, start["work_id"])
		for i := 0; i < 2; i++ {
			if status, _, body := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic/answer", answer); status != 200 {
				t.Fatal(body)
			}
		}
		code, _, raw = vcHTTP(t, h.mux, token, http.MethodGet, "/api/grade4/sky", "")
		var sky grade4SkyResponse
		if code != 200 || json.Unmarshal([]byte(raw), &sky) != nil {
			t.Fatal(raw)
		}
		found := false
		for _, star := range sky.Stars {
			if star.ConceptID == cid {
				found = true
				if star.Tier != "charted" || star.ChartedReason != "placed_unsure" {
					t.Errorf("explicit uncertainty: %+v", star)
				}
			}
		}
		if !found {
			t.Fatal("missing topic")
		}
		code, _, raw = vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence", fmt.Sprintf(`{"student_id":%q}`, id))
		var report struct {
			Topics []struct {
				ID          string `json:"concept_id"`
				Unsure      int    `json:"placement_dont_know"`
				Independent int    `json:"independent"`
			} `json:"topics"`
			Week struct {
				Unsure  int `json:"placement_dont_know"`
				Total   int `json:"placement_items"`
				Correct int `json:"placement_correct"`
			} `json:"course_weekly"`
		}
		if code != 200 || json.Unmarshal([]byte(raw), &report) != nil {
			t.Fatal(raw)
		}
		if report.Week.Total != 1 || report.Week.Correct != 0 || report.Week.Unsure != 1 {
			t.Errorf("weekly uncertainty after replay: %+v", report.Week)
		}
		for _, topic := range report.Topics {
			if topic.ID == cid {
				if topic.Unsure != 1 || topic.Independent != 0 {
					t.Errorf("parent topic: %+v", topic)
				}
				return
			}
		}
		t.Fatalf("missing parent topic %s", cid)
	})

	// Follow the probe identity into what the learner and parent are told.
	// A later correct answer by itself cannot establish a correction.
	t.Run("correction needs a matched retry", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			corrected int
			all       bool
			reason    string
		}{
			{"corrected", 1, true, "placed_corrected"},
			{"lantern", 1, true, "placed_corrected"},
			{"one still missed", 1, false, "placed_mixed"},
			{"same text different probe", 0, false, "placed_mixed"},
			{"different text", 0, false, "placed_mixed"},
			{"legacy", 0, false, "placed_mixed"},
			{"uncertain", 0, false, "placed_partly_unsure"},
			{"future", 0, false, "placed_mixed"},
			{"wrong twice", 0, false, "placed_mixed"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h, _ := durableFixture(t, true)
				_, ownerTok, guest := createExplainabilityOwnerAndLearner(t, h, "owner_retry", "Retry")
				token, id := guest.Token, guest.ID
				session, err := h.db.CreateSession(id)
				if err != nil {
					t.Fatal(err)
				}
				cid, q, right, other := "arith.round.thousands", "Round 7,475 to the nearest 1,000.", "7000", "Round 7,413 to the nearest 1,000."
				if tc.name == "lantern" {
					cid, q, right, other = productConcept, "22 x 5 = ?", "110", "11 x 10 = ?"
				}
				write := func(key, text string, ok, unsure bool, at time.Time) {
					answer := "9999"
					if ok {
						answer = right
					}
					if unsure {
						answer = ""
					}
					rid, err := h.db.RecordAttempt(storage.AttemptEntry{
						SessionID: session.ID, StudentID: id, ConceptID: cid, Question: text, Answer: answer, Expected: right,
						Correct: ok, ElapsedSeconds: 5, Source: "diagnostic", Timestamp: at,
					})
					if err != nil {
						t.Fatal(err)
					}
					if key != "" {
						h.app.recordGrade4PlacementProbe(id, session.ID, session.ID+":probe:"+cid+"."+key, cid, text, rid, unsure, ok, 1, 8, cid, "", "")
					}
				}
				// Equal timestamps are disambiguated by persisted row order.
				at := now.Add(-time.Minute)
				write("1.false", q, false, tc.name == "uncertain", at)
				key, text, when := "1.true", q, at
				switch tc.name {
				case "same text different probe":
					key = "3.false"
				case "legacy":
					key = ""
				case "different text":
					text = other
				case "future":
					when = now.Add(time.Hour)
				}
				write(key, text, tc.name != "wrong twice", false, when)
				write("2.false", other, true, false, now.Add(-time.Second))
				if tc.name == "one still missed" {
					write("3.false", q, false, false, now.Add(-time.Second))
				}

				status, _, raw := vcHTTP(t, h.mux, token, http.MethodGet, "/api/grade4/sky", "")
				var sky grade4SkyResponse
				if status != 200 || json.Unmarshal([]byte(raw), &sky) != nil {
					t.Fatal("sky unavailable")
				}
				found := false
				for _, star := range sky.Stars {
					if star.ConceptID == cid {
						found = true
						if star.Tier != "charted" || star.ChartedReason != tc.reason {
							t.Errorf("sky = %s / %s, want charted / %s", star.Tier, star.ChartedReason, tc.reason)
						}
					}
				}
				if !found {
					t.Fatal("missing placement topic")
				}
				type retryWire struct {
					Count int  `json:"corrected"`
					All   bool `json:"all_misses_corrected"`
				}
				var report struct {
					Topics []struct {
						ID          string    `json:"concept_id"`
						Retry       retryWire `json:"placement_retry"`
						Independent int       `json:"independent"`
					} `json:"topics"`
					Weekly struct {
						Retry retryWire `json:"lantern_placement_retry"`
					} `json:"weekly"`
					Stance struct {
						Reason string `json:"reason"`
					} `json:"stance"`
				}
				status, _, raw = vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence", fmt.Sprintf(`{"student_id":%q}`, id))
				if status != 200 || json.Unmarshal([]byte(raw), &report) != nil {
					t.Fatal("parent report unavailable")
				}
				got := report.Weekly.Retry
				found = cid == productConcept
				for _, topic := range report.Topics {
					if cid == topic.ID {
						found = true
						got = topic.Retry
						if topic.Independent != 0 {
							t.Fatal("placement gave independent credit")
						}
					}
				}
				if !found || got.Count != tc.corrected || got.All != tc.all {
					t.Errorf("parent correction = %+v, want count %d, all corrected %t", got, tc.corrected, tc.all)
				}
				if report.Stance.Reason == "" || strings.Contains(report.Stance.Reason, "starting check flagged") == tc.all {
					t.Errorf("parent priority must keep only unresolved placement misses: %q", report.Stance.Reason)
				}
			})
		}
	})

	// 4. Real HTTP end-to-end retry where a surprising miss triggers retry_available
	//    (including when NextQuestion stages the same concept next, incrementing
	//    probeCounts[C]): RetryServe must roll back probeCounts[stagedCID] so the
	//    retry keeps the original base ProbeKey ("C.k.true" matching "C.k.false"),
	//    yielding N+1 attempts for N distinct questions.
	uLiveTok, uLiveID := quizGuest(t, h.mux)
	startCode, startBody, startRaw := vcHTTP(t, h.mux, uLiveTok, http.MethodPost, "/api/goal/diagnostic",
		`{"concept_ids":["arith.add.single","arith.add.double","arith.mult.double"]}`)
	if startCode != 200 {
		t.Fatalf("live diagnostic start failed (%d): %s", startCode, startRaw)
	}
	liveSID, _ := startBody["session_id"].(string)
	curCID, _ := startBody["concept_id"].(string)
	curWork, _ := startBody["work_id"].(string)

	// Answer probes correctly until belief builds so a single miss qualifies for retry.
	probesAnswered := 0
	retriedOnce := false
	for step := 0; step < 6 && !retriedOnce; step++ {
		sessLive := h.app.loadDiagnosticSession(liveSID)
		if sessLive == nil || sessLive.LastProblem == nil {
			t.Fatalf("expected active live diagnostic session %s at step %d", liveSID, step)
		}
		sessLive.Lock()
		expAns := sessLive.LastProblem.Answer
		sessLive.Unlock()

		// After answering 2 probes correctly, intentionally miss to trigger a surprising-miss retry.
		if step >= 2 {
			missCode, missBody, missRaw := vcHTTP(t, h.mux, uLiveTok, http.MethodPost, "/api/goal/diagnostic/answer",
				fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"answer":"999999","elapsed":5}`, liveSID, curCID, curWork))
			if missCode != 200 {
				t.Fatalf("live miss failed (%d): %s", missCode, missRaw)
			}
			probesAnswered++
			if missBody["retry_available"] == true {
				stagedWork, _ := missBody["work_id"].(string)
				retryCode, retryBody, retryRaw := vcHTTP(t, h.mux, uLiveTok, http.MethodPost, "/api/goal/diagnostic/retry",
					fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q}`, liveSID, curCID, stagedWork))
				if retryCode != 200 {
					t.Fatalf("live retry failed (%d): %s", retryCode, retryRaw)
				}
				retryWork, _ := retryBody["work_id"].(string)
				wantRetryWork := strings.TrimSuffix(curWork, ".false") + ".true"
				if retryWork != wantRetryWork {
					t.Fatalf("EU-05 RetryServe probe key mismatch: got %q, want %q (curWork=%q stagedWork=%q)", retryWork, wantRetryWork, curWork, stagedWork)
				}
				fixCode, _, fixRaw := vcHTTP(t, h.mux, uLiveTok, http.MethodPost, "/api/goal/diagnostic/answer",
					fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"answer":%q,"elapsed":6}`, liveSID, curCID, retryWork, expAns))
				if fixCode != 200 {
					t.Fatalf("live retry submit failed (%d): %s", fixCode, fixRaw)
				}
				retriedOnce = true
				break
			}
			if missBody["done"] == true {
				break
			}
			curCID, _ = missBody["concept_id"].(string)
			curWork, _ = missBody["work_id"].(string)
			continue
		}
		okCode, okBody, okRaw := vcHTTP(t, h.mux, uLiveTok, http.MethodPost, "/api/goal/diagnostic/answer",
			fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"work_id":%q,"answer":%q,"elapsed":5}`, liveSID, curCID, curWork, expAns))
		if okCode != 200 {
			t.Fatalf("live answer failed (%d): %s", okCode, okRaw)
		}
		probesAnswered++
		if okBody["done"] == true {
			break
		}
		curCID, _ = okBody["concept_id"].(string)
		curWork, _ = okBody["work_id"].(string)
	}
	if !retriedOnce {
		t.Fatalf("expected live diagnostic run to trigger retry_available within 6 steps")
	}
	cwLive := fetchCourseWeekly(uLiveID)
	if cwLive.PlacementItems != probesAnswered+1 || cwLive.PlacementQuestions != probesAnswered {
		t.Fatalf("EU-05 live HTTP retry reporting mismatch: items=%d(want %d) questions=%d(want %d)",
			cwLive.PlacementItems, probesAnswered+1, cwLive.PlacementQuestions, probesAnswered)
	}
}

func TestGrade4ParentMCMissShowsSelectedOptionText(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "expowner_mc", "Synthetic MC Learner")
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, a := range []storage.AttemptEntry{
		{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "geo.basic.points_lines",
			Question:       "Which figure extends forever in both directions?\n\nA) Line\nB) Ray\nC) Line segment\nD) Point",
			Answer:         "D",
			Expected:       "A",
			Correct:        false,
			ElapsedSeconds: 6,
			Source:         "quiz",
			Timestamp:      now.Add(-2 * time.Minute),
		},
		{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "frac.basics.equivalent",
			Question:       "Which fraction is equivalent to $\\frac{1}{2}$?\n\nA) $\\frac{2}{4}$\nB) $\\frac{1}{3}$\nC) $\\frac{2}{5}$\nD) $\\frac{3}{4}$",
			Answer:         "d",
			Expected:       "A",
			Correct:        false,
			ElapsedSeconds: 6,
			Source:         "review",
			Timestamp:      now.Add(-1 * time.Minute),
		},
		{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.triple",
			Question:       `\(375 + 157 = ?\)`,
			Answer:         "522",
			Expected:       "532",
			Correct:        false,
			ElapsedSeconds: 7,
			Source:         "quiz",
			Timestamp:      now.Add(-30 * time.Second),
		},
		{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.double",
			Question:       `\(24 + 35 = ?\)`,
			Answer:         "",
			Expected:       "59",
			Correct:        false,
			ElapsedSeconds: 5,
			Source:         "quiz",
			Timestamp:      now.Add(-20 * time.Second),
		},
		{
			SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.double",
			Question:       `\(58 - 23 = ?\)`,
			Answer:         "A",
			Expected:       "35",
			Correct:        false,
			ElapsedSeconds: 5,
			Source:         "quiz",
			Timestamp:      now.Add(-10 * time.Second),
		},
	} {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	code, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/evidence",
		fmt.Sprintf(`{"student_id":%q}`, u.ID))
	if code != http.StatusOK {
		t.Fatalf("parent evidence failed (%d): %s", code, raw)
	}
	var resp struct {
		Topics []struct {
			ConceptID    string `json:"concept_id"`
			RecentMisses []struct {
				Answer string `json:"answer"`
			} `json:"recent_misses"`
		} `json:"topics"`
	}
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("decode lesson-evidence: %v (%s)", err, raw)
	}
	gotByTopic := map[string]string{}
	for _, topic := range resp.Topics {
		if len(topic.RecentMisses) > 0 {
			gotByTopic[topic.ConceptID] = topic.RecentMisses[0].Answer
		}
	}
	if got := gotByTopic["geo.basic.points_lines"]; got != "D (Point)" {
		t.Fatalf("MC miss answer = %q, want %q", got, "D (Point)")
	}
	if got := gotByTopic["frac.basics.equivalent"]; got != "D (3/4)" {
		t.Fatalf("LaTeX MC miss answer = %q, want %q", got, "D (3/4)")
	}
	if got := gotByTopic["arith.add.triple"]; got != "522" {
		t.Fatalf("numeric miss answer = %q, want %q", got, "522")
	}
	if got, ok := gotByTopic["arith.add.double"]; !ok || got != "" {
		t.Fatalf("blank miss answer = %q (present=%v), want empty", got, ok)
	}
	if got := gotByTopic["arith.sub.double"]; got != "A" {
		t.Fatalf("non-MC single-letter answer = %q, want %q", got, "A")
	}
}
