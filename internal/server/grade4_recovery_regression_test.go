package server

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/scheduler"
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

		// Serve carrying practice questions on arith.add.four_digit.
		pracRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/practice?count=3&kp_ordinal=1&focus=regroup", "", http.StatusOK)
		var prac struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(pracRaw), &prac); err != nil || len(prac.Questions) < 2 {
			t.Fatalf("decode practice questions: err=%v body=%s", err, pracRaw)
		}

		// Submit concordant omitted-carry misses matching an actual traded column
		// until provisional prerequisite arith.add.triple is demoted.
		var blockedIDs []string
		var blockedDetails []struct {
			ConceptID string `json:"conceptId"`
			Title     string `json:"title"`
			Met       bool   `json:"met"`
		}
		addendsRe := regexp.MustCompile(`(\d+)\s*\+\s*(\d+)`)
		for i := 0; i < len(prac.Questions) && len(blockedIDs) == 0; i++ {
			wrongAns := "1"
			if m := addendsRe.FindStringSubmatch(prac.Questions[i].Question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				sum := a + b
				// Subtract the first actual carried place value.
				xa, xb, carry, place, omit := a, b, 0, 1, 10
				for xa > 0 || xb > 0 {
					s := xa%10 + xb%10 + carry
					if s >= 10 {
						omit = place * 10
						break
					}
					carry = s / 10
					xa /= 10
					xb /= 10
					place *= 10
				}
				wrongAns = strconv.Itoa(sum - omit)
			}
			payload, _ := json.Marshal(map[string]any{
				"concept_id":    "arith.add.four_digit",
				"answer":        wrongAns,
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

	assertPause := func(want bool) {
		t.Helper()
		raw := familyRequest(t, h, learner, http.MethodGet, "/api/settings?family_pause=1", "", http.StatusOK)
		if strings.TrimSpace(raw) != fmt.Sprintf(`{"paused":%t}`, want) {
			t.Fatalf("pause status: %s", raw)
		}
	}
	assertPause(true)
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
	assertPause(false)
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

func TestGrade4StartingCheckAndQuizNextFormatMetadataSentinel(t *testing.T) {
	t.Run("starting_check_first_next_replay_and_resume_preserve_format_without_leaks", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		tok, lid := quizGuest(t, h.mux)
		learner := restartIdentity{ID: lid, Token: tok}

		startRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic",
			`{"concept_ids":["arith.mult.double","arith.sub.zeros","frac.ops.compare"]}`, http.StatusOK)
		var start map[string]any
		if err := json.Unmarshal([]byte(startRaw), &start); err != nil {
			t.Fatalf("decode start: %v", err)
		}
		sid, _ := start["session_id"].(string)
		cid1, _ := start["concept_id"].(string)
		q1, _ := start["question"].(string)
		work1, _ := start["work_id"].(string)
		if sid == "" || cid1 == "" || work1 == "" {
			t.Fatalf("missing start fields: %+v", start)
		}
		wantStartFmt := h.app.eng.AnswerFormatForQuestion(cid1, q1)
		if start["answer_hint"] != wantStartFmt.Hint || start["answer_input_mode"] != wantStartFmt.InputMode {
			t.Fatalf("start format mismatch for %s: got (%v,%v) want (%q,%q)", cid1, start["answer_hint"], start["answer_input_mode"], wantStartFmt.Hint, wantStartFmt.InputMode)
		}

		ansBody, _ := json.Marshal(map[string]any{
			"session_id": sid,
			"concept_id": cid1,
			"answer":     "",
			"elapsed":    4.0,
			"dont_know":  true,
			"work_id":    work1,
		})
		nextRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/answer", string(ansBody), http.StatusOK)
		var next map[string]any
		if err := json.Unmarshal([]byte(nextRaw), &next); err != nil {
			t.Fatalf("decode next: %v", err)
		}
		cid2, _ := next["concept_id"].(string)
		q2, _ := next["question"].(string)
		if cid2 == "" || next["done"] == true {
			t.Fatalf("expected non-done next question, got %+v", next)
		}
		wantNextFmt := h.app.eng.AnswerFormatForQuestion(cid2, q2)
		if next["answer_hint"] != wantNextFmt.Hint || next["answer_input_mode"] != wantNextFmt.InputMode {
			t.Fatalf("B2-01 Next verdict dropped format metadata for %s: got (%v,%v) want (%q,%q)",
				cid2, next["answer_hint"], next["answer_input_mode"], wantNextFmt.Hint, wantNextFmt.InputMode)
		}
		for _, secret := range []string{"expected", "expected_answer", "explanation", "diagnosis"} {
			if _, leaked := next[secret]; leaked {
				t.Fatalf("Next verdict leaked private key %q: %+v", secret, next)
			}
		}

		// Identical replay must also preserve answer_hint and answer_input_mode.
		replayRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/answer", string(ansBody), http.StatusOK)
		var replay map[string]any
		if err := json.Unmarshal([]byte(replayRaw), &replay); err != nil {
			t.Fatalf("decode replay: %v", err)
		}
		if replay["answer_hint"] != wantNextFmt.Hint || replay["answer_input_mode"] != wantNextFmt.InputMode {
			t.Fatalf("replayed Next verdict dropped format metadata: got (%v,%v) want (%q,%q)",
				replay["answer_hint"], replay["answer_input_mode"], wantNextFmt.Hint, wantNextFmt.InputMode)
		}

		// Resume must match Next verdict exactly on answer_hint and answer_input_mode.
		resumeRaw := familyRequest(t, h, learner, http.MethodPost, "/api/goal/diagnostic/resume",
			fmt.Sprintf(`{"session_id":%q}`, sid), http.StatusOK)
		var resumed map[string]any
		if err := json.Unmarshal([]byte(resumeRaw), &resumed); err != nil {
			t.Fatalf("decode resume: %v", err)
		}
		if resumed["answer_hint"] != next["answer_hint"] || resumed["answer_input_mode"] != next["answer_input_mode"] {
			t.Fatalf("Next vs Resume format drift for %s: next=(%v,%v) resume=(%v,%v)",
				cid2, next["answer_hint"], next["answer_input_mode"], resumed["answer_hint"], resumed["answer_input_mode"])
		}
	})

	t.Run("filter_drops_format_on_done_and_preserves_on_quiz_next", func(t *testing.T) {
		doneSafe := filterAssessmentVerdict(map[string]any{
			"done":              true,
			"correct":           true,
			"answer_hint":       "Enter one whole number.",
			"answer_input_mode": "numeric",
			"explanation":       "secret explanation",
			"diagnosis":         "secret diagnosis",
		})
		for _, forbidden := range []string{"answer_hint", "answer_input_mode", "explanation", "diagnosis"} {
			if _, ok := doneSafe[forbidden]; ok {
				t.Fatalf("done verdict must drop %q: %+v", forbidden, doneSafe)
			}
		}

		nextSafe := filterAssessmentVerdict(map[string]any{
			"done":              false,
			"correct":           true,
			"concept_id":        "arith.mult.double",
			"question":          "What is 25 x 9?",
			"grading_type":      "numeric",
			"answer_hint":       "Enter one whole number.",
			"answer_input_mode": "numeric",
			"explanation":       "secret explanation",
			"diagnosis":         "secret diagnosis",
		})
		if nextSafe["answer_hint"] != "Enter one whole number." || nextSafe["answer_input_mode"] != "numeric" {
			t.Fatalf("next verdict must keep safe format metadata: %+v", nextSafe)
		}
		for _, forbidden := range []string{"explanation", "diagnosis"} {
			if _, ok := nextSafe[forbidden]; ok {
				t.Fatalf("next verdict leaked %q: %+v", forbidden, nextSafe)
			}
		}
	})
}

func TestGrade4PracticeOnlyMasteryPreservesUnfinishedBookmarkSentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	learner := h.profile(t, true)
	owner := h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatalf("promote owner: %v", err)
	}

	// Ensure prerequisites are mastered so arith.add.four_digit is eligible.
	for _, pre := range []string{"arith.add.single", "arith.add.double", "arith.add.carry", "arith.add.triple"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: learner.ID,
			ConceptID: pre,
			Status:    string(mastery.StatusMastered),
		}); err != nil {
			t.Fatalf("seed prereq %s: %v", pre, err)
		}
	}

	// Simulate B2-05: 9 practice-only attempts (7/9), 0 independent attempts,
	// concept_progress marked MASTERED, unfinished Section 4 bookmark saved.
	sess, err := h.db.CreateSession(learner.ID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	now := time.Now().UTC().Add(-2 * time.Minute)
	for i := 0; i < 9; i++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID,
			StudentID: learner.ID,
			ConceptID: "arith.add.four_digit",
			Question:  fmt.Sprintf("Practice Q%d: What is %d + %d?", i+1, 1000+i, 2000+i),
			Expected:  fmt.Sprintf("%d", 3000+2*i),
			Answer:    fmt.Sprintf("%d", 3000+2*i),
			Correct:   i != 1 && i != 4,
			Source:    "practice",
			Timestamp: now.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("record practice attempt %d: %v", i, err)
		}
	}
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: learner.ID,
		ConceptID: "arith.add.four_digit",
		Status:    string(mastery.StatusMastered),
		Attempts:  9,
		Streak:    4,
	}); err != nil {
		t.Fatalf("seed practice-only mastered progress: %v", err)
	}
	// Opening the scheduled first question is enough to resume it. It earns no credit.
	familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", `{"concept_id":"arith.add.four_digit","client_seq":1,"pending_question":{"question":"What is 1234 + 5678?"}}`, http.StatusOK)
	firstView, firstErr := h.app.homeFor(learner.ID, &scheduler.Recommendation{ID: "arith.add.four_digit", ConceptID: "arith.add.four_digit", Kind: scheduler.KindPractice})
	if firstErr != nil || firstView.Resume != "study" {
		t.Fatalf("untouched scheduled question should resume: %+v %v", firstView, firstErr)
	}
	saveSec4 := `{"concept_id":"arith.add.four_digit","kp_index":3,"consecutive":0,"answered":9,"correct":7,"client_seq":5,"pending_question":{"question":"What is 245,680 + 138,475? (enter a number)","grading_type":"numeric"}}`
	familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveSec4, http.StatusOK)

	// 1. Readiness distinguishes practice-only MASTERED from independent mastery.
	readyRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/readiness", "", http.StatusOK)
	var ready struct {
		State               string `json:"state"`
		IndependentMastered bool   `json:"independent_mastered"`
	}
	if err := json.Unmarshal([]byte(readyRaw), &ready); err != nil {
		t.Fatalf("decode readiness: %v body=%s", err, readyRaw)
	}
	if ready.State != "mastered" || ready.IndependentMastered {
		t.Fatalf("practice-only topic must report state=mastered and independent_mastered=false, got %+v", ready)
	}

	// 2. Home (/api/next) resumes unfinished Section 4 and does NOT wipe the bookmark.
	nextRaw := familyRequest(t, h, learner, http.MethodGet, "/api/next", "", http.StatusOK)
	var nextRes struct {
		Family *struct {
			Resume string `json:"resume"`
			Href   string `json:"href"`
			Title  string `json:"title"`
		} `json:"family"`
	}
	if err := json.Unmarshal([]byte(nextRaw), &nextRes); err != nil || nextRes.Family == nil {
		t.Fatalf("decode /api/next: err=%v body=%s", err, nextRaw)
	}
	if nextRes.Family.Resume != "study" || nextRes.Family.Href != "/learn?concept=arith.add.four_digit" {
		t.Fatalf("B2-05 Home must resume unfinished arith.add.four_digit instead of displacing it: %+v", nextRes.Family)
	}
	stateRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept_id=arith.add.four_digit", "", http.StatusOK)
	if !strings.Contains(stateRaw, `"kp_index":3`) {
		t.Fatalf("B2-05 unfinished Section 4 bookmark must remain intact after Home: %s", stateRaw)
	}

	// A different active draft cannot hide a saved mandatory prerequisite.
	familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", `{"concept_id":"arith.add.single","answered":1,"client_seq":6,"pending_question":{"question":"6+4=?"},"draft":"1"}`, http.StatusOK)
	head := &scheduler.Recommendation{ID: "arith.add.four_digit", ConceptID: "arith.add.four_digit", Kind: scheduler.KindPractice, Reason: scheduler.ReasonPrerequisite}
	view, err := h.app.homeFor(learner.ID, head)
	if err != nil || view.Resume != "study" || view.Href != "/learn?concept=arith.add.four_digit" {
		t.Fatalf("scheduled draft lost behind detour: %+v %v", view, err)
	}
	familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", strings.Replace(saveSec4, `"client_seq":5`, `"client_seq":7`, 1), http.StatusOK)

	// 3. Future-dated quiz attempts must be ignored just like Night Sky and Parent Report.
	for i := 0; i < 3; i++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID,
			StudentID: learner.ID,
			ConceptID: "arith.add.four_digit",
			Question:  fmt.Sprintf("What is %d + %d? (enter a number)", 5100+i*111, 2200+i*111),
			Expected:  fmt.Sprintf("%d", 7300+i*222),
			Answer:    fmt.Sprintf("%d", 7300+i*222),
			Correct:   true,
			Source:    "quiz",
			Timestamp: time.Now().UTC().Add(time.Duration(30+i) * time.Minute),
		}); err != nil {
			t.Fatalf("record future quiz %d: %v", i, err)
		}
	}
	readyFutureRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/readiness", "", http.StatusOK)
	var readyFuture struct {
		IndependentMastered bool `json:"independent_mastered"`
	}
	if err := json.Unmarshal([]byte(readyFutureRaw), &readyFuture); err != nil {
		t.Fatalf("decode readiness after future quiz: %v", err)
	}
	if readyFuture.IndependentMastered {
		t.Fatalf("future-dated quiz attempts must not mark independent_mastered=true: %s", readyFutureRaw)
	}

	// 4. Positive control: once past independent quiz evidence demonstrates mastery,
	// both readiness (independent_mastered=true) and Night Sky (starlit) agree.
	for i := 0; i < 3; i++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID,
			StudentID: learner.ID,
			ConceptID: "arith.add.four_digit",
			Question:  fmt.Sprintf("What is %d + %d? (enter a number)", 3100+i*111, 4200+i*111),
			Expected:  fmt.Sprintf("%d", 7300+i*222),
			Answer:    fmt.Sprintf("%d", 7300+i*222),
			Correct:   true,
			Source:    "quiz",
			Timestamp: now.Add(time.Duration(20+i) * time.Second),
		}); err != nil {
			t.Fatalf("record independent quiz %d: %v", i, err)
		}
	}
	readyAfterRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.four_digit/readiness", "", http.StatusOK)
	var readyAfter struct {
		IndependentMastered bool `json:"independent_mastered"`
	}
	if err := json.Unmarshal([]byte(readyAfterRaw), &readyAfter); err != nil {
		t.Fatalf("decode readiness after quiz: %v", err)
	}
	if !readyAfter.IndependentMastered {
		t.Fatalf("independently demonstrated topic must report independent_mastered=true: %s", readyAfterRaw)
	}
	skyAfterRaw := familyRequest(t, h, learner, http.MethodGet, "/api/grade4/sky", "", http.StatusOK)
	var skyAfter struct {
		Stars []struct {
			ConceptID string `json:"concept_id"`
			Tier      string `json:"tier"`
		} `json:"stars"`
	}
	if err := json.Unmarshal([]byte(skyAfterRaw), &skyAfter); err != nil {
		t.Fatalf("decode sky after quiz: %v", err)
	}
	foundStarlit := false
	for _, st := range skyAfter.Stars {
		if st.ConceptID == "arith.add.four_digit" && st.Tier == "starlit" {
			foundStarlit = true
			break
		}
	}
	if !foundStarlit {
		t.Fatalf("expected Night Sky to agree arith.add.four_digit is starlit: %s", skyAfterRaw)
	}
}

func TestGrade4LessonStateRecoverySupportAndRegroupFocus(t *testing.T) {
	t.Run("bookmark_validates_section_misses_and_retry_focus", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		learner := h.profile(t, true)

		// Validated two-miss recovery state round-trips through server storage.
		saveTwo := `{"concept_id":"arith.add.carry","kp_index":0,"consecutive":0,"answered":2,"correct":0,"section_misses":2,"retry_focus":"regroup","client_seq":1,"pending_question":{"question":"\\(58 + 27 = ?\\)","answer_hint":"Enter one whole number.","answer_input_mode":"numeric"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveTwo, http.StatusOK)

		gotRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.add.carry", "", http.StatusOK)
		var got struct {
			Active bool                      `json:"active"`
			State  grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(gotRaw), &got); err != nil || !got.Active {
			t.Fatalf("decode saved bookmark: err=%v raw=%s", err, gotRaw)
		}
		if got.State.SectionMisses != 2 || got.State.RetryFocus != "regroup" {
			t.Fatalf("expected section_misses=2 and retry_focus=regroup, got %+v", got.State)
		}

		// Server clamps inflated section_misses to answered-correct and drops unknown focus tokens.
		saveInflated := `{"concept_id":"arith.add.carry","kp_index":0,"consecutive":0,"answered":3,"correct":1,"section_misses":9,"retry_focus":"bogus_focus","client_seq":2,"pending_question":{"question":"\\(67 + 18 = ?\\)"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveInflated, http.StatusOK)
		gotRaw2 := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.add.carry", "", http.StatusOK)
		var got2 struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(gotRaw2), &got2); err != nil {
			t.Fatalf("decode clamped bookmark: %v", err)
		}
		if got2.State.SectionMisses != 2 || got2.State.RetryFocus != "" {
			t.Fatalf("expected clamped section_misses=2 and empty retry_focus, got %+v", got2.State)
		}

		// Any consecutive correct answer forces section_misses back to 0.
		saveReset := `{"concept_id":"arith.add.carry","kp_index":0,"consecutive":1,"answered":4,"correct":2,"section_misses":2,"retry_focus":"","client_seq":3,"pending_question":{"question":"\\(49 + 26 = ?\\)"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveReset, http.StatusOK)
		gotRaw3 := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.add.carry", "", http.StatusOK)
		var got3 struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(gotRaw3), &got3); err != nil {
			t.Fatalf("decode reset bookmark: %v", err)
		}
		if got3.State.SectionMisses != 0 {
			t.Fatalf("expected consecutive>0 to reset section_misses to 0, got %+v", got3.State)
		}
	})

	t.Run("focus_regroup_serves_only_regrouping_items", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		learner := h.profile(t, true)
		now := time.Now().UTC()
		for _, pre := range []string{"arith.add.single", "arith.add.double", "arith.add.carry", "arith.add.triple", "arith.sub.single", "arith.sub.double", "arith.place.tens", "arith.place.hundreds", "arith.place.thousands"} {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: learner.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
				Streak: 3, Attempts: 3, MasteredAt: &now, LastAttempted: &now,
			}); err != nil {
				t.Fatalf("seed %s: %v", pre, err)
			}
		}

		checkAddRegroup := func(q string) bool {
			var a, b int
			cleaned := strings.NewReplacer(",", "", "\\(", "", "\\)", "", "$", "").Replace(q)
			cleaned = strings.TrimSpace(cleaned)
			if _, err := fmt.Sscanf(cleaned, "%d + %d", &a, &b); err != nil {
				if idx := strings.Index(cleaned, "What is "); idx >= 0 {
					_, err = fmt.Sscanf(cleaned[idx+len("What is "):], "%d + %d", &a, &b)
				}
				if err != nil {
					return false
				}
			}
			for x, y := a, b; x > 0 || y > 0; x, y = x/10, y/10 {
				if (x%10)+(y%10) >= 10 {
					return true
				}
			}
			return false
		}
		checkSubRegroup := func(q string) bool {
			var a, b int
			cleaned := strings.NewReplacer(",", "", "\\(", "", "\\)", "", "$", "").Replace(q)
			cleaned = strings.TrimSpace(cleaned)
			if _, err := fmt.Sscanf(cleaned, "%d - %d", &a, &b); err != nil {
				return false
			}
			for x, y := a, b; x > 0 || y > 0; x, y = x/10, y/10 {
				if x%10 < y%10 {
					return true
				}
			}
			return false
		}

		for _, tc := range []struct {
			cid   string
			isSub bool
		}{
			{"arith.add.carry", false},
			{"arith.add.triple", false},
			{"arith.add.four_digit", false},
			{"arith.sub.borrow", true},
		} {
			raw := familyRequest(t, h, learner, http.MethodGet,
				fmt.Sprintf("/api/lessons/%s/practice?count=8&kp_ordinal=1&difficulty=0.3&focus=regroup", tc.cid),
				"", http.StatusOK)
			var body struct {
				Questions []struct {
					Question string `json:"question"`
				} `json:"questions"`
			}
			if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Questions) < 5 {
				t.Fatalf("%s focus=regroup decode failed: err=%v len=%d raw=%s", tc.cid, err, len(body.Questions), raw)
			}
			for _, item := range body.Questions {
				ok := checkAddRegroup(item.Question)
				if tc.isSub {
					ok = checkSubRegroup(item.Question)
				}
				if !ok {
					t.Fatalf("%s focus=regroup served non-regrouping prompt %q", tc.cid, item.Question)
				}
			}
		}

		// KP 3 on arith.add.four_digit is rounded-hundreds estimation (no column trades);
		// passing focus=regroup must ignore the focus cleanly and return 200 (never 503).
		kp3Raw := familyRequest(t, h, learner, http.MethodGet,
			"/api/lessons/arith.add.four_digit/practice?count=3&kp_ordinal=3&difficulty=0.3&focus=regroup",
			"", http.StatusOK)
		var kp3Body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal([]byte(kp3Raw), &kp3Body); err != nil || len(kp3Body.Questions) == 0 {
			t.Fatalf("arith.add.four_digit kp=3 focus=regroup expected 200 with questions, err=%v raw=%s", err, kp3Raw)
		}
		// Bookmark storage must also strip retry_focus=regroup for arith.add.four_digit kp_index=2.
		kp3Save := `{"concept_id":"arith.add.four_digit","kp_index":2,"consecutive":0,"answered":3,"correct":2,"section_misses":1,"retry_focus":"regroup","client_seq":1,"pending_question":{"question":"Round each number to the nearest hundred. About how much is 1250 + 3400 altogether? (enter a number)"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", kp3Save, http.StatusOK)
		kp3StateRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.add.four_digit", "", http.StatusOK)
		var kp3State struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(kp3StateRaw), &kp3State); err != nil {
			t.Fatalf("decode kp3 state: %v", err)
		}
		if kp3State.State.RetryFocus != "" {
			t.Fatalf("expected retry_focus stripped for arith.add.four_digit kp_index=2, got %+v", kp3State.State)
		}
	})

	t.Run("group_b_decision_retry_focus_and_bookmark_roundtrip", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		learner := h.profile(t, true)

		// Eligibility stays enforced even when a retry focus query parameter is supplied.
		familyRequest(t, h, learner, http.MethodGet,
			"/api/lessons/arith.dec.intro/practice?count=1&kp_ordinal=2&focus=dec_line_hundredths_nonzero",
			"", http.StatusForbidden)

		now := time.Now().UTC()
		for _, pre := range []string{
			"arith.place.tens", "arith.place.hundreds", "arith.div.basic",
			"frac.basics.concept", "frac.basics.parts", "frac.basics.equivalent",
			"frac.add.same", "arith.dec.intro",
		} {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: learner.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
				Streak: 3, Attempts: 3, MasteredAt: &now, LastAttempted: &now,
			}); err != nil {
				t.Fatalf("seed %s: %v", pre, err)
			}
		}

		type practiceResp struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		fetch := func(path string) []string {
			raw := familyRequest(t, h, learner, http.MethodGet, path, "", http.StatusOK)
			var body practiceResp
			if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Questions) == 0 {
				t.Fatalf("fetch %s expected non-empty questions, err=%v raw=%s", path, err, raw)
			}
			out := make([]string, len(body.Questions))
			for i, q := range body.Questions {
				out[i] = q.Question
			}
			return out
		}

		// 1. All 12 Group B decision focuses serve only matching prompts across all four sections
		// (including opposite-direction controls).
		for _, tc := range []struct {
			name  string
			cid   string
			kp    int
			focus string
			check func(q string) bool
		}{
			{
				name: "dec_line_hundredths_nonzero", cid: "arith.dec.intro", kp: 2, focus: "dec_line_hundredths_nonzero",
				check: func(q string) bool {
					return strings.Contains(q, "10 equal hundredths steps") && !strings.Contains(q, "from 0.0 to 0.1")
				},
			},
			{
				name: "dec_line_hundredths", cid: "arith.dec.intro", kp: 2, focus: "dec_line_hundredths",
				check: func(q string) bool { return strings.Contains(q, "10 equal hundredths steps") },
			},
			{
				name: "dec_line_tenths_nonzero", cid: "arith.dec.intro", kp: 2, focus: "dec_line_tenths_nonzero",
				check: func(q string) bool {
					return strings.Contains(q, "10 equal tenths") && !strings.Contains(q, "from 0 to 1")
				},
			},
			{
				name: "dec_line_tenths", cid: "arith.dec.intro", kp: 2, focus: "dec_line_tenths",
				check: func(q string) bool { return strings.Contains(q, "10 equal tenths") },
			},
			{
				name: "dec_count_hundredths", cid: "arith.dec.intro", kp: 2, focus: "dec_count_hundredths",
				check: func(q string) bool { return strings.Contains(q, "How many hundredths equal 0.") },
			},
			{
				name: "dec_count_tenths", cid: "arith.dec.intro", kp: 2, focus: "dec_count_tenths",
				check: func(q string) bool { return strings.Contains(q, "How many tenths equal 0.") },
			},
			{
				name: "dec_write_decimal", cid: "arith.dec.intro", kp: 1, focus: "dec_write_decimal",
				check: func(q string) bool { return strings.HasSuffix(q, "as a decimal.") },
			},
			{
				name: "dec_write_fraction", cid: "arith.dec.intro", kp: 1, focus: "dec_write_fraction",
				check: func(q string) bool {
					return strings.HasSuffix(q, "as a fraction.") || strings.HasSuffix(q, "as a mixed number.")
				},
			},
			{
				name: "dec_rename_to_tenths", cid: "arith.dec.add", kp: 1, focus: "dec_rename_to_tenths",
				check: func(q string) bool { return strings.Contains(q, "with denominator 10.") },
			},
			{
				name: "dec_rename_to_hundredths", cid: "arith.dec.add", kp: 1, focus: "dec_rename_to_hundredths",
				check: func(q string) bool { return strings.Contains(q, "with denominator 100.") },
			},
			{
				name: "frac_word_missing", cid: "frac.add.same", kp: 3, focus: "frac_word_missing",
				check: func(q string) bool { return strings.Contains(q, "How many more ") },
			},
			{
				name: "frac_word_join", cid: "frac.add.same", kp: 3, focus: "frac_word_join",
				check: func(q string) bool {
					return !strings.Contains(q, "How many more ") &&
						(strings.Contains(q, "in all?") || strings.Contains(q, "combined length") || strings.Contains(q, "altogether?"))
				},
			},
		} {
			qs := fetch(fmt.Sprintf("/api/lessons/%s/practice?count=6&kp_ordinal=%d&focus=%s&seed=4123", tc.cid, tc.kp, tc.focus))
			if len(qs) < 3 {
				t.Fatalf("%s: expected >= 3 focused prompts, got %d", tc.name, len(qs))
			}
			for _, q := range qs {
				if !tc.check(q) {
					t.Fatalf("%s: returned non-matching prompt %q", tc.name, q)
				}
			}
		}

		// 2. Depletion fallback: excluding all 6 dec_count_hundredths variants still returns a valid matching prompt.
		allSix := []string{
			"How many hundredths equal 0.2? (enter a number)",
			"How many hundredths equal 0.3? (enter a number)",
			"How many hundredths equal 0.4? (enter a number)",
			"How many hundredths equal 0.5? (enter a number)",
			"How many hundredths equal 0.8? (enter a number)",
			"How many hundredths equal 0.9? (enter a number)",
		}
		excl := url.Values{}
		excl.Set("count", "1")
		excl.Set("kp_ordinal", "2")
		excl.Set("focus", "dec_count_hundredths")
		excl.Set("seed", "991")
		for _, q := range allSix {
			excl.Add("exclude", q)
		}
		depQs := fetch("/api/lessons/arith.dec.intro/practice?" + excl.Encode())
		if len(depQs) == 0 || depQs[0] == allSix[len(allSix)-1] {
			t.Fatalf("depletion fallback expected non-empty rotated dec_count_hundredths item, got %v", depQs)
		}
		for _, dq := range depQs {
			if !strings.Contains(dq, "How many hundredths equal 0.") {
				t.Fatalf("depletion fallback returned non-matching prompt %q", dq)
			}
		}

		// 3. Unfocused draws sample both lines and counts. Unlike a
		// focused retry, a single batch can legitimately draw only one.
		var cleanQs []string
		for seed := 777; seed < 783; seed++ {
			path := fmt.Sprintf("/api/lessons/arith.dec.intro/practice?count=12&kp_ordinal=2&seed=%d", seed)
			cleanQs = append(cleanQs, fetch(path)...)
		}
		sawLine, sawCount := false, false
		for _, q := range cleanQs {
			if strings.Contains(q, "A number line from ") {
				sawLine = true
			}
			if strings.Contains(q, "How many ") {
				sawCount = true
			}
		}
		if !sawLine || !sawCount {
			t.Fatalf("unfocused arith.dec.intro KP2 lost normal variation: line=%v count=%v qs=%v", sawLine, sawCount, cleanQs)
		}

		// 4. Bookmark persistence across server restart and strict section-scope validation.
		saveValid := `{"concept_id":"arith.dec.intro","kp_index":1,"consecutive":0,"answered":1,"correct":0,"section_misses":1,"retry_focus":"dec_line_hundredths_nonzero","client_seq":1,"pending_question":{"question":"A number line from 0.2 to 0.3 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 0.2?"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveValid, http.StatusOK)
		h = reboot()
		reloadedRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.dec.intro", "", http.StatusOK)
		var reloaded struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(reloadedRaw), &reloaded); err != nil {
			t.Fatalf("decode reloaded state: %v", err)
		}
		if reloaded.State.RetryFocus != "dec_line_hundredths_nonzero" {
			t.Fatalf("expected dec_line_hundredths_nonzero to survive server restart, got %+v", reloaded.State)
		}
		// Wrong KP index or zero misses must strip the decision retry focus.
		saveWrongKP := `{"concept_id":"arith.dec.add","kp_index":1,"consecutive":0,"answered":1,"correct":0,"section_misses":1,"retry_focus":"dec_rename_to_tenths","client_seq":1,"pending_question":{"question":"Add: 3/10 + 14/100. Write your answer as a fraction."}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveWrongKP, http.StatusOK)
		wrongKPRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=arith.dec.add", "", http.StatusOK)
		var wrongKP struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(wrongKPRaw), &wrongKP); err != nil || wrongKP.State.RetryFocus != "" {
			t.Fatalf("expected dec_rename_to_tenths stripped on KP 1, got %+v err=%v", wrongKP.State, err)
		}
		saveClean := `{"concept_id":"frac.add.same","kp_index":2,"consecutive":1,"answered":1,"correct":1,"section_misses":0,"retry_focus":"frac_word_missing","client_seq":1,"pending_question":{"question":"You join a 1/6 yard strip of ribbon with a 5/6 yard strip of ribbon. What is the combined length of ribbon in yards?"}}`
		familyRequest(t, h, learner, http.MethodPost, "/api/study/lesson-state", saveClean, http.StatusOK)
		cleanStateRaw := familyRequest(t, h, learner, http.MethodGet, "/api/study/lesson-state?concept=frac.add.same", "", http.StatusOK)
		var cleanState struct {
			State grade4LessonBookmarkState `json:"state"`
		}
		if err := json.Unmarshal([]byte(cleanStateRaw), &cleanState); err != nil || cleanState.State.RetryFocus != "" {
			t.Fatalf("expected frac_word_missing stripped with zero misses, got %+v err=%v", cleanState.State, err)
		}
	})

	t.Run("b_r3_frac_add_same_kp3_semantic_freshness_across_exclusions_history_and_batch", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		learner := h.profile(t, true)
		now := time.Now().UTC()
		for _, pre := range []string{"frac.basics.concept", "frac.basics.parts", "frac.basics.equivalent"} {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: learner.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
				Streak: 3, Attempts: 3, MasteredAt: &now, LastAttempted: &now,
			}); err != nil {
				t.Fatalf("seed %s: %v", pre, err)
			}
		}

		type practiceResp struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		fetchQs := func(path string) []string {
			raw := familyRequest(t, h, learner, http.MethodGet, path, "", http.StatusOK)
			var body practiceResp
			if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Questions) == 0 {
				t.Fatalf("fetch %s expected questions, err=%v raw=%s", path, err, raw)
			}
			out := make([]string, len(body.Questions))
			for i, q := range body.Questions {
				out[i] = q.Question
			}
			return out
		}

		// 1. Canonical key distinguishes operands with same result, denominators and join vs missing.
		join31 := `A recipe combines \(\frac{3}{8}\) cup of flour with another \(\frac{1}{8}\) cup of flour. How many cups of flour is that altogether?`
		join13Hike := `On a trail hike, you walk \(\frac{1}{8}\) mile before lunch and \(\frac{3}{8}\) mile after lunch. How many miles did you walk in all?`
		join22 := `You join a \(\frac{2}{8}\) yard strip of ribbon with a \(\frac{2}{8}\) yard strip of ribbon. What is the combined length of ribbon in yards?`
		join31Ten := `A recipe combines \(\frac{3}{10}\) cup of flour with another \(\frac{1}{10}\) cup of flour. How many cups of flour is that altogether?`
		miss41Big := `A craft project needs \(\frac{4}{10}\) yard of ribbon in all. You already have a \(\frac{1}{10}\) yard strip of ribbon. How many more yards of ribbon do you need?`
		miss41Small := `You already have a \(\frac{1}{10}\) yard strip of ribbon for a craft project that needs \(\frac{4}{10}\) yard of ribbon in all. How many more yards of ribbon do you need?`
		miss52 := `A trail hike is \(\frac{5}{10}\) mile long. You have already walked \(\frac{2}{10}\) mile. How many more miles do you need to reach the end?`
		miss43 := `A craft project needs \(\frac{4}{8}\) yard of ribbon in all. You already have a \(\frac{3}{8}\) yard strip of ribbon. How many more yards of ribbon do you need?`
		if g4PracticeCalcKey("frac.add.same", join31) != g4PracticeCalcKey("frac.add.same", join13Hike) {
			t.Fatalf("expected unordered join key parity: %q vs %q", g4PracticeCalcKey("frac.add.same", join31), g4PracticeCalcKey("frac.add.same", join13Hike))
		}
		if g4PracticeCalcKey("frac.add.same", join31) == g4PracticeCalcKey("frac.add.same", join22) {
			t.Fatalf("same-result different operands (2/8+2/8 vs 3/8+1/8) must stay distinct")
		}
		if g4PracticeCalcKey("frac.add.same", join31) == g4PracticeCalcKey("frac.add.same", join31Ten) {
			t.Fatalf("different denominators must stay distinct")
		}
		if g4PracticeCalcKey("frac.add.same", miss41Big) != g4PracticeCalcKey("frac.add.same", miss41Small) {
			t.Fatalf("expected clause-order missing-part parity: %q vs %q", g4PracticeCalcKey("frac.add.same", miss41Big), g4PracticeCalcKey("frac.add.same", miss41Small))
		}
		if g4PracticeCalcKey("frac.add.same", miss41Big) == g4PracticeCalcKey("frac.add.same", miss52) {
			t.Fatalf("same-result missing part (5/10-2/10 vs 4/10-1/10) must stay distinct")
		}
		if g4PracticeCalcKey("frac.add.same", join31) == g4PracticeCalcKey("frac.add.same", miss43) {
			t.Fatalf("join vs missing-part decisions must stay distinct")
		}

		// 2. Exact B-R3 join reproduction: seed 48217 -> save wrong attempt 0 -> seed 56040
		// must not return the same calculation (3/8 + 1/8) with OR without explicit exclusion,
		// and all items within the returned batch must have distinct calculation keys.
		firstJoin := fetchQs("/api/lessons/frac.add.same/practice?count=3&difficulty=0.55&kp_ordinal=3&focus=frac_word_join&seed=48217")
		firstJoinKey := g4PracticeCalcKey("frac.add.same", firstJoin[0])
		if firstJoinKey == "" {
			t.Fatalf("expected non-empty calc key for %q", firstJoin[0])
		}
		submitBody, _ := json.Marshal(map[string]any{
			"concept_id":    "frac.add.same",
			"answer":        "0",
			"elapsed":       4.0,
			"question":      firstJoin[0],
			"submission_id": "br3-join-miss-1",
		})
		rawSub := familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(submitBody), http.StatusOK)
		if !strings.Contains(rawSub, `"correct":false`) {
			t.Fatalf("expected wrong verdict for 0 on %q, got %s", firstJoin[0], rawSub)
		}
		// 2a. Focused return WITHOUT explicit exclude (relying on same-day practice history).
		retryHist := fetchQs("/api/lessons/frac.add.same/practice?count=3&difficulty=0.55&kp_ordinal=3&focus=frac_word_join&seed=56040")
		seenBatch := map[string]bool{}
		for _, q := range retryHist {
			ck := g4PracticeCalcKey("frac.add.same", q)
			if ck == firstJoinKey {
				t.Fatalf("B-R3 same-day history repeat on focused join seed 56040: orig=%q (%s) retry=%q", firstJoin[0], firstJoinKey, q)
			}
			if seenBatch[ck] {
				t.Fatalf("B-R3 within-batch duplicate calc key %s in %v", ck, retryHist)
			}
			seenBatch[ck] = true
		}
		// 2b. Focused return WITH explicit exclude.
		qEx := url.Values{}
		qEx.Set("count", "3")
		qEx.Set("difficulty", "0.55")
		qEx.Set("kp_ordinal", "3")
		qEx.Set("focus", "frac_word_join")
		qEx.Set("seed", "56040")
		qEx.Add("exclude", firstJoin[0])
		retryEx := fetchQs("/api/lessons/frac.add.same/practice?" + qEx.Encode())
		for _, q := range retryEx {
			if g4PracticeCalcKey("frac.add.same", q) == firstJoinKey {
				t.Fatalf("B-R3 explicit-exclusion repeat on focused join seed 56040: orig=%q retry=%q", firstJoin[0], q)
			}
		}

		// 3. Exact B-R3 missing-part reproduction: seed 46232 -> seed 54055 with explicit exclusion.
		firstMiss := fetchQs("/api/lessons/frac.add.same/practice?count=3&difficulty=0.55&kp_ordinal=3&focus=frac_word_missing&seed=46232")
		firstMissKey := g4PracticeCalcKey("frac.add.same", firstMiss[0])
		qMissEx := url.Values{}
		qMissEx.Set("count", "3")
		qMissEx.Set("difficulty", "0.55")
		qMissEx.Set("kp_ordinal", "3")
		qMissEx.Set("focus", "frac_word_missing")
		qMissEx.Set("seed", "54055")
		qMissEx.Add("exclude", firstMiss[0])
		retryMiss := fetchQs("/api/lessons/frac.add.same/practice?" + qMissEx.Encode())
		seenMiss := map[string]bool{}
		for _, q := range retryMiss {
			ck := g4PracticeCalcKey("frac.add.same", q)
			if ck == firstMissKey {
				t.Fatalf("B-R3 explicit-exclusion repeat on focused missing seed 54055: orig=%q (%s) retry=%q", firstMiss[0], firstMissKey, q)
			}
			if seenMiss[ck] {
				t.Fatalf("B-R3 within-batch duplicate missing calc key %s in %v", ck, retryMiss)
			}
			seenMiss[ck] = true
		}

		// 4. Ordinary unfocused KP 3 draw also avoids the same-day calculation and within-batch duplicates.
		ordQs := fetchQs("/api/lessons/frac.add.same/practice?count=3&difficulty=0.55&kp_ordinal=3&seed=56040")
		seenOrd := map[string]bool{}
		for _, q := range ordQs {
			ck := g4PracticeCalcKey("frac.add.same", q)
			if ck == firstJoinKey {
				t.Fatalf("B-R3 ordinary KP3 draw repeated same-day calc %s: %q", firstJoinKey, q)
			}
			if ck != "" && seenOrd[ck] {
				t.Fatalf("B-R3 ordinary KP3 within-batch duplicate calc %s in %v", ck, ordQs)
			}
			seenOrd[ck] = true
		}
	})

	t.Run("flag_off_keeps_readiness_practice_and_submit_free_of_grade4_cooldown", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "0")
		store, err := storage.NewSQLiteStore(filepath.Join(t.TempDir(), "flagoff.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		d, err := concepts.LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		reg := generator.NewRegistry()
		arithmetic.Register(reg)
		geometry.Register(reg)
		eng := engine.New(store, d, reg, nil, nil)
		app := New(eng, store, auth.New(store))
		mux := http.NewServeMux()
		app.Register(mux)
		h := &restartHost{db: store, app: app, mux: mux}
		learner := h.profile(t, true)
		now := time.Now().UTC()
		for _, pre := range []string{"geo.quad.types", "arith.mult.double"} {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: learner.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
				Streak: 3, Attempts: 3, MasteredAt: &now, LastAttempted: &now,
			}); err != nil {
				t.Fatal(err)
			}
		}
		for i := 1; i <= 4; i++ {
			q := fmt.Sprintf("Flag-off area miss %d", i)
			h.app.eng.SetStudyAnchor(learner.ID, "geo.quad.area", "20")
			payload, _ := json.Marshal(map[string]any{
				"concept_id": "geo.quad.area", "answer": "99", "elapsed": 5.0,
				"question": q, "submission_id": fmt.Sprintf("flag-off-miss-%d", i),
			})
			familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(payload), http.StatusOK)
		}
		readyRaw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/geo.quad.area/readiness", "", http.StatusOK)
		if strings.Contains(readyRaw, "cooldown_active") {
			t.Fatalf("flag-off readiness must not emit cooldown_active: %s", readyRaw)
		}
		familyRequest(t, h, learner, http.MethodGet, "/api/lessons/geo.quad.area/practice?count=1", "", http.StatusOK)
		h.app.eng.SetStudyAnchor(learner.ID, "geo.quad.area", "20")
		payload5, _ := json.Marshal(map[string]any{
			"concept_id": "geo.quad.area", "answer": "20", "elapsed": 5.0,
			"question": "Flag-off area try 5", "submission_id": "flag-off-try-5",
		})
		familyRequest(t, h, learner, http.MethodPost, "/api/study/answer", string(payload5), http.StatusOK)
	})
}

func TestGrade4BlindHouseholdRecoveryAndReportIdentity(t *testing.T) {
	t.Run("repaired_provisional_prereqs_survive_later_miss_and_order_startable_first", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		learner := h.profile(t, true)
		now := time.Now().UTC()

		// Seed the exact provisional addition chain from placement:
		// arith.add.single -> arith.add.double -> arith.add.carry -> arith.add.triple.
		prereqs := []string{"arith.add.single", "arith.add.double", "arith.add.carry"}
		for _, cid := range prereqs {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID:       learner.ID,
				ConceptID:       cid,
				Status:          string(mastery.StatusPracticing),
				PlacementSeeded: true,
				IsProvisional:   true,
				WeaknessScore:   0.1,
				SM2EFactor:      2.5,
				LastAttempted:   &now,
			}); err != nil {
				t.Fatalf("seed provisional %s: %v", cid, err)
			}
		}

		submitStudy := func(host *restartHost, cid, q, expected, answer, subID string) map[string]any {
			t.Helper()
			host.app.eng.SetStudyAnchor(learner.ID, cid, expected)
			payload, _ := json.Marshal(map[string]any{
				"concept_id":    cid,
				"answer":        answer,
				"elapsed":       4.0,
				"question":      q,
				"submission_id": subID,
			})
			raw := familyRequest(t, host, learner, http.MethodPost, "/api/study/answer", string(payload), http.StatusOK)
			var out map[string]any
			if err := json.Unmarshal([]byte(raw), &out); err != nil {
				t.Fatalf("decode study answer %s: %v raw=%s", subID, err, raw)
			}
			return out
		}

		// Two carrying misses on arith.add.triple demote only the implicated
		// provisional prerequisite (arith.add.carry), leaving single and double intact.
		submitStudy(h, "arith.add.triple", "What is 248 + 135? (enter a number)", "383", "373", "triple-m1")
		m2 := submitStudy(h, "arith.add.triple", "What is 416 + 229? (enter a number)", "645", "635", "triple-m2")

		blockedRaw, _ := json.Marshal(m2["blocked_prerequisite_details"])
		var blocked []engine.EligibilityPrereq
		if err := json.Unmarshal(blockedRaw, &blocked); err != nil || len(blocked) != 1 || blocked[0].ConceptID != "arith.add.carry" || !blocked[0].Eligible {
			t.Fatalf("expected only startable arith.add.carry blocked after carrying misses, err=%v got=%s", err, string(blockedRaw))
		}
		for _, untouched := range []string{"arith.add.single", "arith.add.double"} {
			p, err := h.db.GetProgress(learner.ID, untouched)
			if err != nil || p == nil || p.Status != string(mastery.StatusPracticing) || !p.IsProvisional {
				t.Fatalf("carrying miss must not demote %s, got %+v err=%v", untouched, p, err)
			}
		}

		// Finding 2: when a multi-link prerequisite chain is unmet, EligibilityFor
		// orders the immediately startable lesson (arith.add.single) first, ahead
		// of locked later prerequisites in teaching order.
		chainLearner := h.profile(t, true)
		for _, cid := range prereqs {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID:     chainLearner.ID,
				ConceptID:     cid,
				Status:        string(mastery.StatusLearning),
				WeaknessScore: 0.8,
				SM2EFactor:    2.5,
				LastAttempted: &now,
			}); err != nil {
				t.Fatalf("seed unmet chain %s: %v", cid, err)
			}
		}
		chainEl, err := h.app.eng.EligibilityFor(chainLearner.ID, "arith.add.triple")
		if err != nil || chainEl.Eligible || len(chainEl.Prerequisites) != 3 {
			t.Fatalf("expected 3 ordered prerequisites on unmet chain, err=%v el=%+v", err, chainEl)
		}
		if chainEl.Prerequisites[0].ConceptID != "arith.add.single" || !chainEl.Prerequisites[0].Eligible {
			t.Fatalf("first blocked prerequisite must be startable arith.add.single, got %+v", chainEl.Prerequisites)
		}
		if chainEl.Prerequisites[1].ConceptID != "arith.add.double" || chainEl.Prerequisites[1].Eligible {
			t.Fatalf("second blocked prerequisite must be locked arith.add.double, got %+v", chainEl.Prerequisites)
		}
		if chainEl.Prerequisites[2].ConceptID != "arith.add.carry" || chainEl.Prerequisites[2].Eligible {
			t.Fatalf("third blocked prerequisite must be locked arith.add.carry, got %+v", chainEl.Prerequisites)
		}
		// Practice on the first listed prerequisite starts immediately; the later ones remain locked.
		familyRequest(t, h, chainLearner, http.MethodGet, "/api/lessons/arith.add.single/practice?count=1", "", http.StatusOK)
		familyRequest(t, h, chainLearner, http.MethodGet, "/api/lessons/arith.add.carry/practice?count=1", "", http.StatusForbidden)

		// Complete clean 2/2 direct practice repair on the demoted prerequisite (arith.add.carry).
		submitStudy(h, "arith.add.carry", "What is 28 + 15? (enter a number)", "43", "43", "arith.add.carry-ok1")
		submitStudy(h, "arith.add.carry", "What is 37 + 16? (enter a number)", "53", "53", "arith.add.carry-ok2")
		pRepaired, err := h.db.GetProgress(learner.ID, "arith.add.carry")
		if err != nil || pRepaired == nil {
			t.Fatalf("load repaired arith.add.carry: %v", err)
		}
		if !pRepaired.IsProvisional {
			t.Fatalf("practice repair on arith.add.carry must keep IsProvisional=true (no independent credit)")
		}
		if pRepaired.Status != string(mastery.StatusPracticing) {
			t.Fatalf("repaired arith.add.carry status = %q, want PRACTICING", pRepaired.Status)
		}

		// arith.add.triple is eligible again.
		familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.triple/practice?count=1", "", http.StatusOK)

		// Finding 1 (without reload): first miss after returning must NOT halt or re-demote.
		m3 := submitStudy(h, "arith.add.triple", "What is 375 + 157? (enter a number)", "532", "522", "triple-post-m1")
		if halted, _ := m3["halted"].(bool); halted {
			t.Fatalf("first miss after prerequisite repair must not halt: %+v", m3)
		}
		if _, hasBlocked := m3["blocked_prerequisites"]; hasBlocked {
			t.Fatalf("first miss after prerequisite repair must not re-lock prerequisites: %+v", m3)
		}
		familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.add.triple/practice?count=1", "", http.StatusOK)

		// Finding 1 (second miss after return, after simulated reload / fresh server
		// on the same SQLite DB): triggers halted + scoped fallback, yet repaired
		// arith.add.carry and untouched single/double stay PRACTICING (still provisional).
		hReload := reboot()
		m4 := submitStudy(hReload, "arith.add.triple", "What is 468 + 257? (enter a number)", "725", "715", "triple-post-m2")
		if _, hasBlocked := m4["blocked_prerequisites"]; hasBlocked {
			t.Fatalf("second miss after recent repair across reload must not re-demote repaired prerequisites: %+v", m4)
		}
		for _, cid := range prereqs {
			p, err := hReload.db.GetProgress(learner.ID, cid)
			if err != nil || p == nil {
				t.Fatalf("load %s after reload second miss: %v", cid, err)
			}
			if p.Status != string(mastery.StatusPracticing) || !p.IsProvisional {
				t.Fatalf("repaired %s after reload second miss = (status=%q provisional=%v), want (PRACTICING, true)", cid, p.Status, p.IsProvisional)
			}
		}

		// Control (actual prerequisite failure): missing directly on arith.add.carry drops its streak to 0,
		// so fallback on arith.add.triple still demotes arith.add.carry back to LEARNING.
		submitStudy(hReload, "arith.add.carry", "What is 49 + 27? (enter a number)", "76", "66", "carry-real-miss")
		demotedAfterFailure, err := hReload.app.eng.CheckProvisionalFallback(learner.ID, "arith.add.triple")
		if err != nil {
			t.Fatalf("CheckProvisionalFallback after carry miss: %v", err)
		}
		demotedCarry := false
		for _, id := range demotedAfterFailure {
			if id == "arith.add.carry" {
				demotedCarry = true
			}
		}
		if !demotedCarry {
			t.Fatalf("expected failed arith.add.carry to demote, got %v", demotedAfterFailure)
		}
		pCarry, _ := hReload.db.GetProgress(learner.ID, "arith.add.carry")
		if pCarry == nil || pCarry.Status != string(mastery.StatusLearning) {
			t.Fatalf("failed prerequisite arith.add.carry should demote back to LEARNING, got %+v", pCarry)
		}
	})

	t.Run("flag_off_keeps_provisional_fallback_unchanged", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "0")
		store, err := storage.NewSQLiteStore(filepath.Join(t.TempDir(), "flagoff-fallback.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		d, err := concepts.LoadDir("../../data/concepts")
		if err != nil {
			t.Fatal(err)
		}
		reg := generator.NewRegistry()
		arithmetic.Register(reg)
		eng := engine.New(store, d, reg, nil, nil)
		st, err := eng.CreateStudent("flagoff_provisional")
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC()
		if err := store.UpsertProgress(&storage.ConceptProgress{
			StudentID:       st.ID,
			ConceptID:       "arith.add.single",
			Status:          string(mastery.StatusPracticing),
			PlacementSeeded: true,
			IsProvisional:   true,
			Attempts:        2,
			Streak:          1,
			BestStreak:      2,
			WeaknessScore:   0.2,
			SM2EFactor:      2.5,
			LastAttempted:   &now,
		}); err != nil {
			t.Fatalf("seed provisional prereq: %v", err)
		}
		demoted, err := eng.CheckProvisionalFallback(st.ID, "arith.add.double")
		if err != nil {
			t.Fatalf("CheckProvisionalFallback: %v", err)
		}
		if len(demoted) != 1 || demoted[0] != "arith.add.single" {
			t.Fatalf("flag-off fallback demoted = %v, want [arith.add.single]", demoted)
		}
	})

	t.Run("sibling_evidence_and_export_include_distinct_privacy_safe_profile_codes", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		owner := h.profile(t, true)
		if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
			t.Fatalf("promote owner: %v", err)
		}
		guestA := h.profile(t, true)
		guestB := h.profile(t, true)

		callOwner := func(path string, payload map[string]any) (string, string) {
			t.Helper()
			b, _ := json.Marshal(payload)
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(b)))
			req.Header.Set("Authorization", "Bearer "+owner.Token)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s returned %d: %s", path, rec.Code, rec.Body.String())
			}
			var out struct {
				ProfileCode string `json:"profile_code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("decode %s: %v", path, err)
			}
			return out.ProfileCode, rec.Body.String()
		}

		evCodeA, evRawA := callOwner("/api/admin/lantern/evidence", map[string]any{"student_id": guestA.ID})
		evCodeB, evRawB := callOwner("/api/admin/lantern/evidence", map[string]any{"student_id": guestB.ID})
		exCodeA, exRawA := callOwner("/api/admin/lantern/controls", map[string]any{"student_id": guestA.ID, "action": "export"})
		exCodeB, exRawB := callOwner("/api/admin/lantern/controls", map[string]any{"student_id": guestB.ID, "action": "export"})

		if evCodeA != familyProfileCode(guestA.ID) || exCodeA != evCodeA {
			t.Fatalf("guestA profile_code mismatch: evidence=%q export=%q want=%q", evCodeA, exCodeA, familyProfileCode(guestA.ID))
		}
		if evCodeB != familyProfileCode(guestB.ID) || exCodeB != evCodeB {
			t.Fatalf("guestB profile_code mismatch: evidence=%q export=%q want=%q", evCodeB, exCodeB, familyProfileCode(guestB.ID))
		}
		if evCodeA == evCodeB || len(evCodeA) != 4 || len(evCodeB) != 4 {
			t.Fatalf("expected distinct 4-char profile_codes, got A=%q B=%q", evCodeA, evCodeB)
		}
		for label, raw := range map[string]string{"evA": evRawA, "evB": evRawB, "exA": exRawA, "exB": exRawB} {
			for _, secret := range []string{guestA.ID, guestB.ID, owner.ID, owner.Token} {
				if strings.Contains(raw, secret) {
					t.Fatalf("%s leaked private identifier %q", label, secret)
				}
			}
		}
	})
}

func TestGrade4PrerequisitePracticeMinimum(t *testing.T) {
	h, _ := durableFixture(t, true)
	learner := h.profile(t, true)
	const cid = "arith.div.basic"
	for _, parent := range h.app.eng.GetDAG().Concept(cid).Prerequisites {
		seedQuizLearned(t, h.db, learner.ID, parent, string(mastery.StatusMastered), 1)
	}
	seedQuizLearned(t, h.db, learner.ID, cid, string(mastery.StatusPracticing), 0.5)
	session, err := h.db.CreateSession(learner.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= mastery.MasteryEvidenceFloor; i++ {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: learner.ID, ConceptID: cid, Source: "practice", Question: fmt.Sprintf("%d / 2", 2*i), Timestamp: time.Now().UTC(), Correct: true}); err != nil {
			t.Fatal(err)
		}
		if i != 2 && i != 4 && i != mastery.MasteryEvidenceFloor {
			continue
		}
		raw := familyRequest(t, h, learner, http.MethodGet, "/api/lessons/arith.div.remainder/readiness", "", http.StatusOK)
		var response struct {
			Prerequisites []struct {
				ConceptID   string
				MinimumMore int
			}
		}
		if err := json.Unmarshal([]byte(raw), &response); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, row := range response.Prerequisites {
			if row.ConceptID == cid {
				found = true
				if row.MinimumMore != mastery.MasteryEvidenceFloor-i {
					t.Fatalf("after %d answers got %s", i, raw)
				}
			}
		}
		if !found {
			t.Fatalf("missing division prerequisite: %s", raw)
		}
	}
}
