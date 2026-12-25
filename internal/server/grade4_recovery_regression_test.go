package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4EligibilityTransitionBeforeNextInputSentinel(t *testing.T) {
	t.Run("grade4_emits_blocked_prerequisites_before_next_input_and_preserves_draft_on_recovery", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		learner := h.profile(t, true)

		// Seed arith.add.triple as provisional placement-seeded PRACTICING so
		// arith.add.four_digit starts eligible, matching the blind journey.
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:       learner.ID,
			ConceptID:       "arith.add.triple",
			Status:          string(mastery.StatusPracticing),
			PlacementSeeded: true,
			IsProvisional:   true,
		}); err != nil {
			t.Fatalf("seed provisional prereq: %v", err)
		}
		elBefore, err := h.app.eng.EligibilityFor(learner.ID, "arith.add.four_digit")
		if err != nil || !elBefore.Eligible {
			t.Fatalf("expected arith.add.four_digit initially eligible, got %+v err=%v", elBefore, err)
		}

		// Serve practice questions on arith.add.four_digit.
		pracRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=3&kp_ordinal=1", "", http.StatusOK)
		var prac struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(pracRaw), &prac); err != nil || len(prac.Questions) < 2 {
			t.Fatalf("decode practice questions: err=%v body=%s", err, pracRaw)
		}

		// Submit wrong answers until provisional prerequisite arith.add.triple
		// is demoted and arith.add.four_digit becomes ineligible.
		var blockedIDs []string
		var blockedDetails []struct {
			ConceptID string `json:"conceptId"`
			Title     string `json:"title"`
			Met       bool   `json:"met"`
		}
		for i := 0; i < len(prac.Questions) && len(blockedIDs) == 0; i++ {
			payload, _ := json.Marshal(map[string]any{
				"concept_id":    "arith.add.four_digit",
				"answer":        "1",
				"elapsed":       4.5,
				"question":      prac.Questions[i].Question,
				"submission_id": fmt.Sprintf("elig-miss-%d", i+1),
			})
			raw := familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(payload), http.StatusOK)
			var ans struct {
				Correct                  bool     `json:"correct"`
				BlockedPrerequisites     []string `json:"blocked_prerequisites"`
				BlockedPrerequisiteItems []struct {
					ConceptID string `json:"conceptId"`
					Title     string `json:"title"`
					Met       bool   `json:"met"`
				} `json:"blocked_prerequisite_details"`
			}
			if err := json.Unmarshal([]byte(raw), &ans); err != nil {
				t.Fatalf("decode study answer %d: %v", i+1, err)
			}
			if ans.Correct {
				t.Fatalf("expected wrong answer on %q", prac.Questions[i].Question)
			}
			blockedIDs = ans.BlockedPrerequisites
			blockedDetails = ans.BlockedPrerequisiteItems
		}
		if len(blockedIDs) == 0 || blockedIDs[0] != "arith.add.triple" {
			t.Fatalf("expected blocked_prerequisites=[arith.add.triple] on demoting study answer, got %v", blockedIDs)
		}
		if len(blockedDetails) == 0 || blockedDetails[0].ConceptID != "arith.add.triple" || blockedDetails[0].Title == "" || blockedDetails[0].Met {
			t.Fatalf("expected unmet blocked_prerequisite_details for arith.add.triple, got %+v", blockedDetails)
		}

		// Defense-in-depth server gate still refuses direct study submit while locked,
		// recording zero extra attempts.
		attemptsBeforeLock, err := h.db.GetAttemptsForStudent(learner.ID)
		if err != nil {
			t.Fatalf("get attempts before lock: %v", err)
		}
		lockPayload, _ := json.Marshal(map[string]any{
			"concept_id":    "arith.add.four_digit",
			"answer":        "9588",
			"elapsed":       5.0,
			"question":      prac.Questions[len(prac.Questions)-1].Question,
			"submission_id": "elig-locked-attempt",
		})
		lockRaw := familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(lockPayload), http.StatusForbidden)
		if !strings.Contains(lockRaw, "TOPIC_LOCKED") || !strings.Contains(lockRaw, "arith.add.triple") {
			t.Fatalf("expected 403 TOPIC_LOCKED naming arith.add.triple, got %s", lockRaw)
		}
		attemptsAfterLock, err := h.db.GetAttemptsForStudent(learner.ID)
		if err != nil || len(attemptsAfterLock) != len(attemptsBeforeLock) {
			t.Fatalf("locked submit must record zero attempts: before=%d after=%d err=%v", len(attemptsBeforeLock), len(attemptsAfterLock), err)
		}

		// Save a pending draft while blocked, repair arith.add.triple and verify
		// the draft survives and grades cleanly once after eligibility returns.
		saveDraft := `{"concept_id":"arith.add.four_digit","kp_index":0,"consecutive":0,"answered":2,"correct":0,"client_seq":1,"pending_question":{"question":"What is 5,444 + 4,144?","grading_type":"numeric"},"draft":"9588"}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveDraft, http.StatusOK)

		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: learner.ID,
			ConceptID: "arith.add.triple",
			Status:    string(mastery.StatusMastered),
		}); err != nil {
			t.Fatalf("repair arith.add.triple: %v", err)
		}
		elAfter, err := h.app.eng.EligibilityFor(learner.ID, "arith.add.four_digit")
		if err != nil || !elAfter.Eligible {
			t.Fatalf("expected arith.add.four_digit eligible after prereq repair, got %+v err=%v", elAfter, err)
		}
		stateRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state", "", http.StatusOK)
		if !strings.Contains(stateRaw, `"draft":"9588"`) {
			t.Fatalf("expected preserved 9588 draft after repair, got %s", stateRaw)
		}
		pracAfterRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=1&kp_ordinal=1", "", http.StatusOK)
		var pracAfter struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(pracAfterRaw), &pracAfter); err != nil || len(pracAfter.Questions) == 0 {
			t.Fatalf("serve post-repair practice: err=%v body=%s", err, pracAfterRaw)
		}
		afterPayload, _ := json.Marshal(map[string]any{
			"concept_id":    "arith.add.four_digit",
			"answer":        "9588",
			"elapsed":       5.0,
			"question":      pracAfter.Questions[0].Question,
			"submission_id": "elig-after-repair-1",
		})
		afterRaw := familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(afterPayload), http.StatusOK)
		if strings.Contains(afterRaw, `"blocked_prerequisites"`) {
			t.Fatalf("unexpected blocked_prerequisites after repair: %s", afterRaw)
		}
		attemptsAfterRepair, err := h.db.GetAttemptsForStudent(learner.ID)
		if err != nil || len(attemptsAfterRepair) != len(attemptsBeforeLock)+1 {
			t.Fatalf("expected exactly one new attempt after repair, before=%d after=%d err=%v", len(attemptsBeforeLock), len(attemptsAfterRepair), err)
		}
	})

	t.Run("flag_off_does_not_emit_blocked_prerequisites", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		h.app.grade4 = false
		learner := h.profile(t, true)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:       learner.ID,
			ConceptID:       "arith.add.triple",
			Status:          string(mastery.StatusPracticing),
			PlacementSeeded: true,
			IsProvisional:   true,
		}); err != nil {
			t.Fatalf("seed prereq: %v", err)
		}
		pracRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=2", "", http.StatusOK)
		var prac struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(pracRaw), &prac); err != nil || len(prac.Questions) < 2 {
			t.Fatalf("decode practice: err=%v body=%s", err, pracRaw)
		}
		for i := 0; i < 2; i++ {
			payload, _ := json.Marshal(map[string]any{
				"concept_id":    "arith.add.four_digit",
				"answer":        "1",
				"elapsed":       4.5,
				"question":      prac.Questions[i].Question,
				"submission_id": fmt.Sprintf("flagoff-miss-%d", i+1),
			})
			raw := familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(payload), http.StatusOK)
			if strings.Contains(raw, "blocked_prerequisites") {
				t.Fatalf("flag-off must not emit blocked_prerequisites: %s", raw)
			}
		}
	})
}

func TestGrade4ParentPauseVsOutageAndResumeSentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	tok, lid := quizGuest(t, h.mux)
	learner := restartIdentity{ID: lid, Token: tok}
	owner := h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatalf("promote owner: %v", err)
	}

	// Start a family starting check and record Q1 so Q2 is active.
	startRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic", `{"concept_ids":["arith.mult.double","arith.sub.zeros","frac.ops.compare"]}`, http.StatusOK)
	var started struct {
		SessionID string `json:"session_id"`
		ConceptID string `json:"concept_id"`
		Question  string `json:"question"`
		WorkID    string `json:"work_id"`
	}
	if err := json.Unmarshal([]byte(startRaw), &started); err != nil || started.SessionID == "" {
		t.Fatalf("decode diagnostic start: err=%v body=%s", err, startRaw)
	}
	ans1Body, _ := json.Marshal(map[string]any{
		"session_id": started.SessionID,
		"concept_id": started.ConceptID,
		"answer":     "",
		"elapsed":    3.0,
		"dont_know":  true,
		"work_id":    started.WorkID,
	})
	ans1Raw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/answer", string(ans1Body), http.StatusOK)
	var afterQ1 struct {
		ConceptID string `json:"concept_id"`
		Question  string `json:"question"`
		WorkID    string `json:"work_id"`
	}
	if err := json.Unmarshal([]byte(ans1Raw), &afterQ1); err != nil || afterQ1.WorkID == "" {
		t.Fatalf("decode Q1 answer: err=%v body=%s", err, ans1Raw)
	}
	beforeAttempts, err := h.db.GetAttemptsForStudent(learner.ID)
	if err != nil {
		t.Fatalf("attempts before pause: %v", err)
	}

	// Parent pauses lessons until a future date.
	pauseDate := time.Now().UTC().Add(72 * time.Hour).Format(time.DateOnly)
	pauseBody := fmt.Sprintf(`{"student_id":%q,"action":"pause","until":%q}`, learner.ID, pauseDate)
	familyRequest(t, h, owner, http.MethodPost, controlPath, pauseBody, http.StatusOK)

	// Both diagnostic resume and diagnostic answer return 409 with machine-readable FAMILY_PAUSED.
	resumePausedRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/resume", fmt.Sprintf(`{"session_id":%q}`, started.SessionID), http.StatusConflict)
	var pausedErr struct {
		Error       string `json:"error"`
		Code        string `json:"code"`
		PausedUntil string `json:"paused_until"`
	}
	if err := json.Unmarshal([]byte(resumePausedRaw), &pausedErr); err != nil {
		t.Fatalf("decode paused resume error: %v raw=%s", err, resumePausedRaw)
	}
	if pausedErr.Code != "FAMILY_PAUSED" || pausedErr.PausedUntil != pauseDate || !strings.Contains(pausedErr.Error, "Lessons are paused") {
		t.Fatalf("expected structured FAMILY_PAUSED on resume, got %+v", pausedErr)
	}

	ans2Body, _ := json.Marshal(map[string]any{
		"session_id": started.SessionID,
		"concept_id": afterQ1.ConceptID,
		"answer":     "510000",
		"elapsed":    4.0,
		"work_id":    afterQ1.WorkID,
	})
	ansPausedRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/answer", string(ans2Body), http.StatusConflict)
	if !strings.Contains(ansPausedRaw, `"code":"FAMILY_PAUSED"`) || !strings.Contains(ansPausedRaw, pauseDate) {
		t.Fatalf("expected FAMILY_PAUSED on diagnostic answer, got %s", ansPausedRaw)
	}
	duringPauseAttempts, err := h.db.GetAttemptsForStudent(learner.ID)
	if err != nil || len(duringPauseAttempts) != len(beforeAttempts) {
		t.Fatalf("paused requests must record zero extra attempts: before=%d during=%d err=%v", len(beforeAttempts), len(duringPauseAttempts), err)
	}

	// Parent unpauses lessons -> resume returns exact same Q2 and work_id cleanly.
	resumeCtrl := fmt.Sprintf(`{"student_id":%q,"action":"resume"}`, learner.ID)
	familyRequest(t, h, owner, http.MethodPost, controlPath, resumeCtrl, http.StatusOK)
	resumedRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/resume", fmt.Sprintf(`{"session_id":%q}`, started.SessionID), http.StatusOK)
	var resumed struct {
		Question string `json:"question"`
		WorkID   string `json:"work_id"`
	}
	if err := json.Unmarshal([]byte(resumedRaw), &resumed); err != nil {
		t.Fatalf("decode unpaused resume: %v body=%s", err, resumedRaw)
	}
	if resumed.Question != afterQ1.Question || resumed.WorkID != afterQ1.WorkID {
		t.Fatalf("unpaused resume drifted: got (%q,%q) want (%q,%q)", resumed.Question, resumed.WorkID, afterQ1.Question, afterQ1.WorkID)
	}

	// Contrast: an unpaused stale work_id conflict returns 409 WITHOUT FAMILY_PAUSED.
	staleBody, _ := json.Marshal(map[string]any{
		"session_id": started.SessionID,
		"concept_id": started.ConceptID,
		"answer":     "999",
		"elapsed":    4.0,
		"work_id":    started.WorkID,
	})
	staleRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/answer", string(staleBody), http.StatusConflict)
	if strings.Contains(staleRaw, "FAMILY_PAUSED") {
		t.Fatalf("unpaused stale probe conflict must not look like FAMILY_PAUSED: %s", staleRaw)
	}
}

func TestGrade4FamilyRecoveryDistinctProfileCodesAndFreshCounts(t *testing.T) {
	h, _ := durableFixture(t, true)
	owner := h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatalf("promote owner: %v", err)
	}
	guestA := h.profile(t, true)
	guestB := h.profile(t, true)

	// Give both Guests identical 3-attempt counts on the same day.
	sessA, err := h.db.CreateSession(guestA.ID)
	if err != nil {
		t.Fatalf("create sessA: %v", err)
	}
	sessB, err := h.db.CreateSession(guestB.ID)
	if err != nil {
		t.Fatalf("create sessB: %v", err)
	}
	now := time.Now().UTC()
	for i := 0; i < 3; i++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessA.ID,
			StudentID: guestA.ID,
			ConceptID: "arith.add.four_digit",
			Question:  fmt.Sprintf("A Q%d", i+1),
			Expected:  "10",
			Answer:    "10",
			Correct:   true,
			Source:    "practice",
			Timestamp: now.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("record guestA attempt %d: %v", i, err)
		}
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessB.ID,
			StudentID: guestB.ID,
			ConceptID: "arith.sub.zeros",
			Question:  fmt.Sprintf("B Q%d", i+1),
			Expected:  "20",
			Answer:    "20",
			Correct:   true,
			Source:    "practice",
			Timestamp: now.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("record guestB attempt %d: %v", i, err)
		}
	}

	fetchLearners := func() map[string]familyLearnerSummary {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/admin/family/learners", nil)
		req.Header.Set("Authorization", "Bearer "+owner.Token)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("family learners = %d: %s", rec.Code, rec.Body.String())
		}
		var out struct {
			Learners []familyLearnerSummary `json:"learners"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode learners: %v", err)
		}
		byID := make(map[string]familyLearnerSummary, len(out.Learners))
		for _, item := range out.Learners {
			byID[item.StudentID] = item
		}
		return byID
	}

	before := fetchLearners()
	aBefore, okA := before[guestA.ID]
	bBefore, okB := before[guestB.ID]
	if !okA || !okB {
		t.Fatalf("expected both guests in learners list, got %+v", before)
	}
	if len(aBefore.ProfileCode) != 4 || len(bBefore.ProfileCode) != 4 {
		t.Fatalf("expected 4-char profile_code for both guests, got A=%q B=%q", aBefore.ProfileCode, bBefore.ProfileCode)
	}
	if aBefore.ProfileCode == bBefore.ProfileCode {
		t.Fatalf("expected distinct profile codes for separate Guest profiles, both got %q", aBefore.ProfileCode)
	}
	if aBefore.ProfileCode != familyProfileCode(guestA.ID) || bBefore.ProfileCode != familyProfileCode(guestB.ID) {
		t.Fatalf("profile_code did not match deterministic hash: A=%q B=%q", aBefore.ProfileCode, bBefore.ProfileCode)
	}
	if aBefore.ProfileCode == strings.ToUpper(guestA.ID[:4]) || bBefore.ProfileCode == strings.ToUpper(guestB.ID[:4]) {
		t.Fatalf("profile_code must not expose raw student_id prefix: A=(%q,%q) B=(%q,%q)", guestA.ID, aBefore.ProfileCode, guestB.ID, bBefore.ProfileCode)
	}
	if aBefore.RecentTopic == "" || bBefore.RecentTopic == "" || aBefore.RecentTopic == bBefore.RecentTopic {
		t.Fatalf("expected distinct recent_topic labels, got A=%q B=%q", aBefore.RecentTopic, bBefore.RecentTopic)
	}

	// Add a 4th attempt to guestB so row order changes, and verify both codes
	// remain stable while guestB's count updates to 4.
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessB.ID,
		StudentID: guestB.ID,
		ConceptID: "arith.sub.zeros",
		Question:  "B Q4",
		Expected:  "20",
		Answer:    "20",
		Correct:   true,
		Source:    "practice",
		Timestamp: now.Add(10 * time.Second),
	}); err != nil {
		t.Fatalf("record guestB Q4: %v", err)
	}
	after := fetchLearners()
	if after[guestA.ID].ProfileCode != aBefore.ProfileCode || after[guestB.ID].ProfileCode != bBefore.ProfileCode {
		t.Fatalf("profile codes changed after row reorder: before=(%q,%q) after=(%q,%q)",
			aBefore.ProfileCode, bBefore.ProfileCode, after[guestA.ID].ProfileCode, after[guestB.ID].ProfileCode)
	}
	if after[guestB.ID].Attempts != 4 || after[guestA.ID].Attempts != 3 {
		t.Fatalf("expected updated counts A=3 B=4, got A=%d B=%d", after[guestA.ID].Attempts, after[guestB.ID].Attempts)
	}
}

func TestGrade4FourDigitKP4RoundingConsistency(t *testing.T) {
	h, _ := durableFixture(t, true)
	req := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.add.four_digit/kp", bytes.NewReader(nil))
	rec := httptest.NewRecorder()
	h.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("kp endpoint = %d: %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		KPs []struct {
			ThinkPrompt   string   `json:"think_prompt"`
			Subgoals      []string `json:"subgoals"`
			WorkedExample string   `json:"worked_example"`
		} `json:"kps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || len(payload.KPs) < 4 {
		t.Fatalf("decode kps: err=%v len=%d", err, len(payload.KPs))
	}
	kp4 := payload.KPs[3]
	if !strings.Contains(kp4.ThinkPrompt, "nearest ten-thousand") || !strings.Contains(kp4.ThinkPrompt, "390,000 or 490,000") {
		t.Fatalf("KP4 ThinkPrompt should align on nearest ten-thousand 390,000 vs 490,000: %q", kp4.ThinkPrompt)
	}
	joinedSubgoals := strings.Join(kp4.Subgoals, " ")
	if !strings.Contains(joinedSubgoals, "ten-thousands estimate") {
		t.Fatalf("KP4 Subgoals should mention ten-thousands estimate: %v", kp4.Subgoals)
	}
	if !strings.Contains(kp4.WorkedExample, "250{,}000 + 140{,}000 = 390{,}000") || strings.Contains(kp4.WorkedExample, "246{,}000") {
		t.Fatalf("KP4 WorkedExample should compute the ten-thousands estimate 250,000 + 140,000 = 390,000 without thousands mismatch: %q", kp4.WorkedExample)
	}
}
