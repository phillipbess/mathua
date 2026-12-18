package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func auditDecodeMap(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decode JSON %q: %v", raw, err)
	}
	return out
}

func auditSkyMaps(t *testing.T, h *restartHost, who restartIdentity) (map[string]grade4SkyStar, map[string]grade4SkyAchievement) {
	t.Helper()
	raw := familyRequest(t, h, who, http.MethodGet, "/api/grade4/sky", "", http.StatusOK)
	var sky grade4SkyResponse
	if err := json.Unmarshal([]byte(raw), &sky); err != nil {
		t.Fatalf("decode sky: %v", err)
	}
	stars := make(map[string]grade4SkyStar, len(sky.Stars))
	for _, st := range sky.Stars {
		stars[st.ConceptID] = st
	}
	ach := make(map[string]grade4SkyAchievement, len(sky.Achievements))
	for _, a := range sky.Achievements {
		ach[a.ID] = a
	}
	return stars, ach
}

func auditTopicRow(t *testing.T, h *restartHost, studentID, cid string, now time.Time) reviewedTopicSummary {
	t.Helper()
	hist, err := h.app.repo.GetAttemptsForStudent(studentID)
	if err != nil {
		t.Fatalf("GetAttemptsForStudent: %v", err)
	}
	for _, row := range grade4TopicCoverage(hist, now) {
		if row.ConceptID == cid {
			return row
		}
	}
	t.Fatalf("topic %q not found in grade4TopicCoverage", cid)
	return reviewedTopicSummary{}
}

// TestGrade4InstructionalEngineAuditContrastingJourneys executes the three
// contrasting native journeys specified in the Instructional Engine Audit
// (reusing Mathua's live HTTP routes, SQLite store, scheduler, parent coverage
// and Living Night Sky with zero parallel schedulers or compulsory assessments).
func TestGrade4InstructionalEngineAuditContrastingJourneys(t *testing.T) {
	t.Run("A_StrongAddition_WeakSubtractionAcrossZeros", auditJourneyStrongAddWeakSub)
	t.Run("B_NonUnitCircleTurn_MissRetryAndDelayedReverse", auditJourneyNonUnitCircleTurn)
	t.Run("C_FluentFastTrack_PlacementInference_AndSlipVsWeaknessControls", auditJourneyFluentFastTrackControls)
}

func auditJourneyStrongAddWeakSub(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := h.profile(t, true)
	sess, err := h.app.repo.CreateSession(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()

	for _, a := range []storage.AttemptEntry{
		{SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.add.four_digit", Question: "What is 245,681 + 138,476? (enter a number)", Answer: "384157", Expected: "384157", Correct: true, Source: "quiz", Timestamp: now.Add(-12 * 24 * time.Hour)},
		{SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.add.four_digit", Question: "What is 418,295 + 276,849? (enter a number)", Answer: "695144", Expected: "695144", Correct: true, Source: "review", Timestamp: now.Add(-2 * 24 * time.Hour)},
	} {
		if _, err := h.app.repo.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	for _, cid := range []string{"arith.add.four_digit", "arith.sub.borrow", "arith.place.hundreds"} {
		if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID: who.ID, ConceptID: cid,
			Status: string(mastery.StatusMastered), Streak: 5, Attempts: 5,
		}); err != nil {
			t.Fatal(err)
		}
	}

	subQ := "What is 502,400 minus 168,736? (enter a number)"
	h.app.eng.SetStudyAnchorBatch(who.ID, "arith.sub.zeros", map[string]engine.Anchor{
		subQ: {Answer: "333664", Explanation: "Trade across zeros."},
	})
	ansPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.zeros", "question": subQ, "answer": "333,674",
		"elapsed": 9.5, "kp_ordinal": 3, "submission_id": "audit-sub-miss-1",
	})
	res := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(ansPayload), http.StatusOK))
	if correct, _ := res["correct"].(bool); correct {
		t.Fatalf("expected 333,674 marked wrong on 502,400 - 168,736, got %v", res)
	}
	diag, _ := res["diagnosis"].(string)
	if !strings.Contains(diag, "9 tens") || !strings.Contains(diag, "9 - 3 = 6") || strings.Contains(diag, "333664") {
		t.Fatalf("expected targeted 9-tens trade diagnosis without answer leak, got %q", diag)
	}

	prac := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/arith.sub.zeros/practice?kp_ordinal=3&count=1", "", http.StatusOK))
	items, _ := prac["questions"].([]any)
	if len(items) == 0 {
		t.Fatalf("expected fresh arith.sub.zeros KP 3 practice retry, got %v", prac)
	}
	retryQ, _ := items[0].(map[string]any)["question"].(string)
	if !strings.Contains(retryQ, " minus ") || retryQ == subQ || !engine.Grade4IndependentEvidenceQualifies("arith.sub.zeros", retryQ) {
		t.Fatalf("retry must be a fresh across-zero subtraction item, got %q", retryQ)
	}

	bmPayload, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.zeros", "kp_index": 2, "consecutive": 0, "answered": 1, "correct": 0,
		"pending_question": map[string]any{"question": retryQ, "answer_hint": "Enter one whole number.", "answer_input_mode": "numeric", "kp_ordinal": 3},
		"draft":            "2",
	})
	familyRequest(t, h, who, http.MethodPost, "/api/study/lesson-state", string(bmPayload), http.StatusOK)
	nextView := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	fam, _ := nextView["family"].(map[string]any)
	if fam["resume"] != "study" || fam["href"] != "/learn?concept=arith.sub.zeros" {
		t.Fatalf("expected Home Resume to keep arith.sub.zeros active after pause, got %v", fam)
	}
	reloaded := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/study/lesson-state?concept=arith.sub.zeros", "", http.StatusOK))
	state, _ := reloaded["state"].(map[string]any)
	pending, _ := state["pending_question"].(map[string]any)
	if pending["question"] != retryQ || state["draft"] != "2" {
		t.Fatalf("reload must preserve exact pending across-zero retry and draft, got %v", reloaded)
	}

	addRow := auditTopicRow(t, h, who.ID, "arith.add.four_digit", now.Add(time.Minute))
	subRow := auditTopicRow(t, h, who.ID, "arith.sub.zeros", now.Add(time.Minute))
	stars, _ := auditSkyMaps(t, h, who)
	if addRow.Status != "retained" || stars["arith.add.four_digit"].Tier != "golden" {
		t.Fatalf("strong addition parity failed: parent=%+v sky=%+v", addRow, stars["arith.add.four_digit"])
	}
	if subRow.Status != "practiced" || stars["arith.sub.zeros"].Tier != "charted" {
		t.Fatalf("weak subtraction must never be masked by addition: parent=%+v sky=%+v", subRow, stars["arith.sub.zeros"])
	}
}

func auditJourneyNonUnitCircleTurn(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := h.profile(t, true)
	now := time.Now().UTC()
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: who.ID, ConceptID: "geo.basic.points_lines",
		Status: string(mastery.StatusMastered), Streak: 5, Attempts: 5,
	}); err != nil {
		t.Fatal(err)
	}

	qTurn := "A spinner arrow turns through 5/12 of a full 360-degree circle. How many degrees did it turn?\n\nA) 30 degrees\n\nB) 90 degrees\n\nC) 150 degrees\n\nD) 210 degrees"
	h.app.eng.SetStudyAnchorBatch(who.ID, "geo.basic.angles", map[string]engine.Anchor{
		qTurn: {Answer: "150 degrees", Explanation: "Step 1: 360 / 12 = 30. Step 2: 5 x 30 = 150."},
	})
	ansPayload, _ := json.Marshal(map[string]any{
		"concept_id": "geo.basic.angles", "question": qTurn, "answer": "A",
		"elapsed": 7.0, "kp_ordinal": 3, "submission_id": "audit-angle-miss-1",
	})
	res := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(ansPayload), http.StatusOK))
	if correct, _ := res["correct"].(bool); correct {
		t.Fatalf("expected 30 degrees marked wrong on 5/12 turn, got %v", res)
	}
	diag, _ := res["diagnosis"].(string)
	if !strings.Contains(diag, "360 / 12 = 30") || !strings.Contains(diag, "multiply") || strings.Contains(diag, "150") {
		t.Fatalf("expected two-step non-unit circle-turn diagnosis without leaking 150, got %q", diag)
	}

	prac := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/geo.basic.angles/practice?kp_ordinal=3&count=1", "", http.StatusOK))
	items, _ := prac["questions"].([]any)
	if len(items) == 0 {
		t.Fatalf("expected fresh geo.basic.angles KP 3 retry, got %v", prac)
	}
	retryQ, _ := items[0].(map[string]any)["question"].(string)
	if (!strings.Contains(strings.ToLower(retryQ), "360-degree circle") && !strings.Contains(strings.ToLower(retryQ), "one-degree angles")) || strings.Contains(retryQ, "5/12") {
		t.Fatalf("expected fresh circle-turn retry excluding worked 5/12, got %q", retryQ)
	}

	whoDelayed := h.profile(t, true)
	sessD, err := h.app.repo.CreateSession(whoDelayed.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []storage.AttemptEntry{
		{SessionID: sessD.ID, StudentID: whoDelayed.ID, ConceptID: "geo.basic.angles", Question: qTurn, Answer: "A", Expected: "150 degrees", Correct: false, Source: "practice", Timestamp: now.Add(-11 * 24 * time.Hour)},
		{SessionID: sessD.ID, StudentID: whoDelayed.ID, ConceptID: "geo.basic.angles", Question: "A compass arrow turns through 7/12 of a full 360-degree circle. How many degrees did it turn?\n\nA) 30 degrees\n\nB) 120 degrees\n\nC) 210 degrees\n\nD) 240 degrees", Answer: "C", Expected: "210 degrees", Correct: true, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{SessionID: sessD.ID, StudentID: whoDelayed.ID, ConceptID: "geo.basic.angles", Question: "An angle turns through 210 one-degree angles. What fraction of a full circle is that turn?\n\nA) 1/12\n\nB) 1/3\n\nC) 7/12\n\nD) 2/3", Answer: "C", Expected: "7/12", Correct: true, Source: "review", Timestamp: now.Add(-12 * time.Hour)},
	} {
		if _, err := h.app.repo.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}

	row := auditTopicRow(t, h, whoDelayed.ID, "geo.basic.angles", now)
	stars, ach := auditSkyMaps(t, h, whoDelayed)
	if row.Status != "retained" || stars["geo.basic.angles"].Tier != "golden" || !ach["star_keeper"].Earned || !ach["the_comeback"].Earned {
		t.Fatalf("circle-turn miss -> fresh independent forward + delayed reverse must reach retained/golden/the_comeback: row=%+v star=%+v ach=%+v", row, stars["geo.basic.angles"], ach)
	}
}

func auditJourneyFluentFastTrackControls(t *testing.T) {
	h, _ := durableFixture(t, true)
	fast := h.profile(t, true)
	slip := h.profile(t, true)
	weak := h.profile(t, true)
	now := time.Now().UTC()

	due := now.Add(14 * 24 * time.Hour)
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: fast.ID, ConceptID: "arith.add.double",
		Status: string(mastery.StatusMastered), PlacementSeeded: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: fast.ID, ConceptID: "arith.round.thousands",
		Status: string(mastery.StatusMastered), PlacementSeeded: true, NextReviewDue: &due,
	}); err != nil {
		t.Fatal(err)
	}
	if !concepts.IsGrade4Core("arith.round.thousands") || concepts.IsGrade4Core("arith.add.double") {
		t.Fatalf("core vs foundation partition unexpected")
	}
	starsFast, _ := auditSkyMaps(t, h, fast)
	if starsFast["arith.add.double"].Tier != "charted" || starsFast["arith.round.thousands"].Tier != "charted" {
		t.Fatalf("placement-seeded skills must stay charted until independently confirmed: add=%+v round=%+v",
			starsFast["arith.add.double"], starsFast["arith.round.thousands"])
	}
	if got := auditTopicRow(t, h, fast.ID, "arith.round.thousands", now).Status; got != "untested" {
		t.Fatalf("zero-attempt placement-seeded skill must stay untested in attempt coverage, got %q", got)
	}

	// Control comparison: isolated slip + 3 fresh independent passes (meeting 75% accuracy)
	// vs repeated unresolved misses across 2 distinct questions.
	seed := func(who restartIdentity, entries []storage.AttemptEntry) {
		sess, err := h.app.repo.CreateSession(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range entries {
			a.SessionID = sess.ID
			a.StudentID = who.ID
			if _, err := h.app.repo.RecordAttempt(a); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed(slip, []storage.AttemptEntry{
		{ConceptID: "arith.round.thousands", Question: "Round 24,500 to the nearest 1,000. (enter a number)", Answer: "24000", Expected: "25000", Correct: false, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.round.thousands", Question: "Round 38,500 to the nearest 1,000. (enter a number)", Answer: "39000", Expected: "39000", Correct: true, Source: "quiz", Timestamp: now.Add(-9 * 24 * time.Hour)},
		{ConceptID: "arith.round.thousands", Question: "Round 47,600 to the nearest 1,000. (enter a number)", Answer: "48000", Expected: "48000", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
		{ConceptID: "arith.round.thousands", Question: "Round 52,300 to the nearest 1,000. (enter a number)", Answer: "52000", Expected: "52000", Correct: true, Source: "review", Timestamp: now.Add(-2 * time.Hour)},
	})
	seed(weak, []storage.AttemptEntry{
		{ConceptID: "arith.round.thousands", Question: "Round 24,500 to the nearest 1,000. (enter a number)", Answer: "24000", Expected: "25000", Correct: false, Source: "quiz", Timestamp: now.Add(-4 * 24 * time.Hour)},
		{ConceptID: "arith.round.thousands", Question: "Round 38,500 to the nearest 1,000. (enter a number)", Answer: "38000", Expected: "39000", Correct: false, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
	})

	slipRow := auditTopicRow(t, h, slip.ID, "arith.round.thousands", now)
	weakRow := auditTopicRow(t, h, weak.ID, "arith.round.thousands", now)
	starsSlip, achSlip := auditSkyMaps(t, h, slip)
	starsWeak, achWeak := auditSkyMaps(t, h, weak)
	if slipRow.Status != "retained" || starsSlip["arith.round.thousands"].Tier != "golden" || !achSlip["the_comeback"].Earned {
		t.Fatalf("isolated slip followed by fresh delayed independent recovery must reach retained/golden/the_comeback: row=%+v star=%+v", slipRow, starsSlip["arith.round.thousands"])
	}
	if weakRow.Status != "needs_check" || starsWeak["arith.round.thousands"].Tier != "charted" || achWeak["star_keeper"].Earned {
		t.Fatalf("repeated weakness must stay needs_check/charted without golden: row=%+v star=%+v", weakRow, starsWeak["arith.round.thousands"])
	}

	histSlip, _ := h.app.repo.GetAttemptsForStudent(slip.ID)
	histWeak, _ := h.app.repo.GetAttemptsForStudent(weak.ID)
	topicsSlip := grade4TopicCoverage(histSlip, now)
	topicsWeak := grade4TopicCoverage(histWeak, now)
	_, _, stanceSlip := h.app.buildGrade4Insights(slip.ID, histSlip, nil, weeklyEvidence{}, nil, nil, nil, topicsSlip, now)
	_, _, stanceWeak := h.app.buildGrade4Insights(weak.ID, histWeak, nil, weeklyEvidence{}, nil, nil, nil, topicsWeak, now)
	if stanceSlip == nil || stanceSlip.Mode != "hands_off" {
		t.Fatalf("recovered isolated slip should stay hands_off, got %+v", stanceSlip)
	}
	if stanceWeak == nil || stanceWeak.Mode != "home_check" {
		t.Fatalf("repeated unresolved weakness across 2 distinct questions should escalate to home_check, got %+v", stanceWeak)
	}
}
