package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

var (
	auditFwdCircleRe = regexp.MustCompile(`turns through (\d+)/(\d+) of a full 360-degree circle`)
	auditRevCircleRe = regexp.MustCompile(`turns through (\d+) one-degree angles`)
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

func auditCompleteQuizAndDelayedReview(t *testing.T, h *restartHost, dbPath string, who restartIdentity, cid string) {
	t.Helper()
	if err := h.db.AwardXP(who.ID, engine.QuizGateXP, "test", "audit-quiz-gate"); err != nil {
		t.Fatal(err)
	}
	qStart := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/quiz/session", `{}`, http.StatusOK))
	qsid, _ := qStart["session_id"].(string)
	qCID, _ := qStart["concept_id"].(string)
	qText, _ := qStart["question"].(string)
	qWork, _ := qStart["work_id"].(string)
	if qsid == "" || qCID == "" {
		t.Fatalf("expected active native quiz session for %s, got %v", cid, qStart)
	}
	sawTargetQuiz := false
	for step := 0; step < 12 && qCID != ""; step++ {
		if qCID == cid {
			sawTargetQuiz = true
		}
		ans, ok := vc2x2PureSolve(qCID, qText)
		if !ok {
			t.Fatalf("vc2x2PureSolve could not solve native quiz item (%s): %q", qCID, qText)
		}
		body, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": qCID, "work_id": qWork, "answer": ans, "elapsed": 5.0,
		})
		qResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/quiz/answer", string(body), http.StatusOK))
		if okRes, _ := qResp["correct"].(bool); !okRes {
			t.Fatalf("native quiz answer marked wrong (%s): q=%q ans=%q resp=%v", qCID, qText, ans, qResp)
		}
		if done, _ := qResp["done"].(bool); done {
			break
		}
		qCID, _ = qResp["concept_id"].(string)
		qText, _ = qResp["question"].(string)
		qWork, _ = qResp["work_id"].(string)
	}
	if !sawTargetQuiz {
		t.Fatalf("native quiz did not include newly mastered %s", cid)
	}

	// Advance the SAME learner's persisted history past the native FSRS due date
	// (at least 10 days) and run a real native review session.
	progAfterQuiz, err := h.app.repo.GetProgress(who.ID, cid)
	if err != nil || progAfterQuiz == nil || progAfterQuiz.NextReviewDue == nil {
		t.Fatalf("expected native FSRS NextReviewDue after quiz for %s, got %+v err=%v", cid, progAfterQuiz, err)
	}
	shift := 10 * 24 * time.Hour
	if need := time.Until(*progAfterQuiz.NextReviewDue) + 2*time.Hour; need > shift {
		shift = need
	}
	vsyShiftHouseholdDaysStrict(t, h, dbPath, shift)
	rStart := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/reviews/session", `{}`, http.StatusOK))
	rsid, _ := rStart["session_id"].(string)
	qObj, _ := rStart["question"].(map[string]any)
	if rsid == "" || qObj == nil {
		t.Fatalf("expected native delayed review session after +10d shift, got %v", rStart)
	}
	sawTargetReview := false
	for step := 0; step < 12 && qObj != nil; step++ {
		rCID, _ := qObj["concept_id"].(string)
		rText, _ := qObj["question"].(string)
		attID, _ := qObj["attempt_id"].(string)
		if rCID == cid {
			sawTargetReview = true
		}
		ans, ok := vc2x2PureSolve(rCID, rText)
		if !ok {
			t.Fatalf("vc2x2PureSolve could not solve native review item (%s): %q", rCID, rText)
		}
		body, _ := json.Marshal(map[string]any{
			"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0,
		})
		rResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/reviews/answer", string(body), http.StatusOK))
		rRes, _ := rResp["result"].(map[string]any)
		if okRes, _ := rRes["correct"].(bool); !okRes {
			t.Fatalf("native review answer marked wrong (%s): q=%q ans=%q resp=%v", rCID, rText, ans, rResp)
		}
		if done, _ := rResp["done"].(bool); done {
			break
		}
		qObj, _ = rResp["next_question"].(map[string]any)
	}
	if !sawTargetReview {
		t.Fatalf("native delayed review did not serve %s after +10d shift", cid)
	}
}

// TestGrade4InstructionalEngineAuditContrastingJourneys executes the three
// contrasting native journeys specified in the Instructional Engine Audit
// through real HTTP routes, SQLite persistence, native placement CAT,
// native quiz/review scheduling, parent coverage and Living Night Sky.
func TestGrade4InstructionalEngineAuditContrastingJourneys(t *testing.T) {
	t.Run("A_StrongAddition_WeakSubtractionAcrossZeros", auditJourneyStrongAddWeakSub)
	t.Run("B_NonUnitCircleTurn_SameLearnerRetryAndDelayedReview", auditJourneyNonUnitCircleTurn)
	t.Run("C_FluentFastTrack_NativePlacement_AndSlipVsWeaknessControls", auditJourneyFluentFastTrackControls)
}

func auditJourneyStrongAddWeakSub(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "audit-a.db")
	h := openRestartHost(t, dbPath, true)
	t.Cleanup(func() { h.db.Close() })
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

	// Restart the server cleanly and verify exact pending across-zero subtraction retry survives reload.
	h.db.Close()
	h = openRestartHost(t, dbPath, true)
	nextView := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	fam, _ := nextView["family"].(map[string]any)
	if fam["resume"] != "study" || fam["href"] != "/learn?concept=arith.sub.zeros" {
		t.Fatalf("expected Home Resume to keep arith.sub.zeros active after server restart, got %v", fam)
	}
	reloaded := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/study/lesson-state?concept=arith.sub.zeros", "", http.StatusOK))
	state, _ := reloaded["state"].(map[string]any)
	pending, _ := state["pending_question"].(map[string]any)
	if pending["question"] != retryQ || state["draft"] != "2" {
		t.Fatalf("restart must preserve exact pending across-zero retry and draft, got %v", reloaded)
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
	dbPath := filepath.Join(t.TempDir(), "audit-b.db")
	h := openRestartHost(t, dbPath, true)
	t.Cleanup(func() { h.db.Close() })
	who := h.profile(t, true)
	if err := h.app.repo.UpsertProgress(&storage.ConceptProgress{
		StudentID: who.ID, ConceptID: "geo.basic.points_lines",
		Status: string(mastery.StatusMastered), Streak: 5, Attempts: 5,
	}); err != nil {
		t.Fatal(err)
	}

	// Realistic live non-unit target 7/12 (5/12 is reserved for the worked example).
	qTurn := "A spinner arrow turns through 7/12 of a full 360-degree circle. How many degrees did it turn?\n\nA) 30 degrees\n\nB) 120 degrees\n\nC) 210 degrees\n\nD) 240 degrees"
	h.app.eng.SetStudyAnchorBatch(who.ID, "geo.basic.angles", map[string]engine.Anchor{
		qTurn: {Answer: "210 degrees", Explanation: "Step 1: 360 / 12 = 30. Step 2: 7 x 30 = 210."},
	})
	missPayload, _ := json.Marshal(map[string]any{
		"concept_id": "geo.basic.angles", "question": qTurn, "answer": "A",
		"elapsed": 7.0, "kp_ordinal": 3, "submission_id": "audit-angle-miss-1",
	})
	res := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(missPayload), http.StatusOK))
	if correct, _ := res["correct"].(bool); correct {
		t.Fatalf("expected 30 degrees marked wrong on 7/12 turn, got %v", res)
	}
	diag, _ := res["diagnosis"].(string)
	if !strings.Contains(diag, "360 / 12 = 30") || !strings.Contains(diag, "multiply") || strings.Contains(diag, "210") {
		t.Fatalf("expected two-step non-unit circle-turn diagnosis without leaking 210, got %q", diag)
	}

	// Targeted retry focus MUST preserve a fresh non-unit forward turn (never dropping to 1/3 or 1/4).
	retryURL := "/api/lessons/geo.basic.angles/practice?kp_ordinal=3&focus=non_unit_circle_turn&count=5&exclude=" + url.QueryEscape(qTurn)
	prac := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, retryURL, "", http.StatusOK))
	items, _ := prac["questions"].([]any)
	if len(items) < 3 {
		t.Fatalf("expected >=3 fresh non-unit forward circle-turn retries, got %v", prac)
	}
	var retryQuestions []string
	for _, rawItem := range items {
		rq, _ := rawItem.(map[string]any)["question"].(string)
		m := auditFwdCircleRe.FindStringSubmatch(rq)
		if m == nil || strings.Contains(rq, "7/12") {
			t.Fatalf("non_unit_circle_turn retry must be a fresh forward fraction turn excluding 7/12, got %q", rq)
		}
		num, _ := strconv.Atoi(m[1])
		if num <= 1 {
			t.Fatalf("non_unit_circle_turn retry dropped to unit fraction %s/%s: %q", m[1], m[2], rq)
		}
		retryQuestions = append(retryQuestions, rq)
	}

	// Verify reverse-direction non-unit focus as well (360 % deg != 0).
	revPrac := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/geo.basic.angles/practice?kp_ordinal=3&focus=non_unit_circle_turn_reverse&count=3", "", http.StatusOK))
	revItems, _ := revPrac["questions"].([]any)
	if len(revItems) == 0 {
		t.Fatalf("expected fresh non-unit reverse circle-turn retries, got %v", revPrac)
	}
	var revQuestions []string
	for _, rawItem := range revItems {
		rq, _ := rawItem.(map[string]any)["question"].(string)
		m := auditRevCircleRe.FindStringSubmatch(rq)
		if m == nil {
			t.Fatalf("non_unit_circle_turn_reverse must return one-degree reverse prompt, got %q", rq)
		}
		deg, _ := strconv.Atoi(m[1])
		if deg <= 0 || 360%deg == 0 {
			t.Fatalf("non_unit_circle_turn_reverse dropped to unit degree %d: %q", deg, rq)
		}
		revQuestions = append(revQuestions, rq)
	}

	// SAME learner solves exactly 5 fresh non-unit retries natively (using verified reverse
	// turns to top up whenever forward dedupe returns <5 items) so geo.basic.angles is
	// deterministically ready for the native Mastery Check quiz + delayed review.
	practicePool := append(append([]string{}, retryQuestions...), revQuestions...)
	const targetRetries = 5
	if len(practicePool) < targetRetries {
		t.Fatalf("expected >=%d combined fresh non-unit retries, got %d", targetRetries, len(practicePool))
	}
	for i := 0; i < targetRetries; i++ {
		rq := practicePool[i]
		ans, ok := vc2x2PureSolve("geo.basic.angles", rq)
		if !ok {
			t.Fatalf("vc2x2PureSolve could not solve retry %q", rq)
		}
		pBody, _ := json.Marshal(map[string]any{
			"concept_id": "geo.basic.angles", "question": rq, "answer": ans,
			"elapsed": 6.0, "kp_ordinal": 3, "submission_id": fmt.Sprintf("audit-angle-pass-%d", i+1),
		})
		pResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(pBody), http.StatusOK))
		if okRes, _ := pResp["correct"].(bool); !okRes {
			t.Fatalf("fresh non-unit retry %d marked wrong: q=%q ans=%q resp=%v", i+1, rq, ans, pResp)
		}
	}
	auditCompleteQuizAndDelayedReview(t, h, dbPath, who, "geo.basic.angles")

	row := auditTopicRow(t, h, who.ID, "geo.basic.angles", time.Now().UTC().Add(time.Minute))
	stars, ach := auditSkyMaps(t, h, who)
	if row.Status != "retained" || stars["geo.basic.angles"].Tier != "golden" || !ach["star_keeper"].Earned || !ach["the_comeback"].Earned {
		t.Fatalf("same-learner miss -> non-unit retry -> native quiz -> +10d native review must reach retained/golden/the_comeback: row=%+v star=%+v ach=%+v",
			row, stars["geo.basic.angles"], ach)
	}
}

func auditJourneyFluentFastTrackControls(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "audit-c.db")
	h := openRestartHost(t, dbPath, true)
	t.Cleanup(func() { h.db.Close() })
	fTok, fID := quizGuest(t, h.mux)
	fast := restartIdentity{fID, fTok}
	slip := h.profile(t, true)
	weak := h.profile(t, true)
	now := time.Now().UTC()

	// Run the REAL native CAT placement diagnostic and goal plan for the fluent fast-track learner.
	dStart := auditDecodeMap(t, familyRequest(t, h, fast, http.MethodPost, "/api/goal/diagnostic",
		`{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`, http.StatusOK))
	dsid, _ := dStart["session_id"].(string)
	dCID, _ := dStart["concept_id"].(string)
	dQ, _ := dStart["question"].(string)
	dWork, _ := dStart["work_id"].(string)
	probes := 0
	for ; probes < 30 && dCID != ""; probes++ {
		ans, ok := vc2x2PureSolve(dCID, dQ)
		if !ok {
			t.Fatalf("vc2x2PureSolve could not solve native CAT probe (%s): %q", dCID, dQ)
		}
		body, _ := json.Marshal(map[string]any{
			"session_id": dsid, "concept_id": dCID, "work_id": dWork, "answer": ans, "elapsed": 4.0,
		})
		resp := auditDecodeMap(t, familyRequest(t, h, fast, http.MethodPost, "/api/goal/diagnostic/answer", string(body), http.StatusOK))
		if okRes, _ := resp["correct"].(bool); !okRes {
			t.Fatalf("native CAT probe answer marked wrong (%s): q=%q ans=%q resp=%v", dCID, dQ, ans, resp)
		}
		dCID, _ = resp["concept_id"].(string)
		dQ, _ = resp["question"].(string)
		dWork, _ = resp["work_id"].(string)
	}
	familyRequest(t, h, fast, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid), http.StatusOK)

	progMap, err := h.app.repo.GetAllProgress(fast.ID)
	if err != nil {
		t.Fatal(err)
	}
	starsFast, _ := auditSkyMaps(t, h, fast)
	foundationsNoDue, coreScheduled := 0, 0
	for cid, p := range progMap {
		if p == nil || !p.PlacementSeeded || (p.Status != string(mastery.StatusPracticing) && p.Status != string(mastery.StatusMastered)) {
			continue
		}
		if starsFast[cid].Tier != "charted" {
			t.Fatalf("placement-seeded %s must stay charted on Sky until independently confirmed, got %+v", cid, starsFast[cid])
		}
		if concepts.IsGrade4Core(cid) && cid != productConcept {
			if p.NextReviewDue == nil || p.NextReviewDue.Sub(now) < 13*24*time.Hour {
				t.Fatalf("placement-seeded core %s missing native delayed confirmation review: %+v", cid, p)
			}
			coreScheduled++
		} else if !concepts.IsGrade4Core(cid) && concepts.IsGrade4Approved(cid) {
			if p.NextReviewDue != nil {
				t.Fatalf("placement-seeded foundation %s must not schedule compulsory review: %+v", cid, p)
			}
			foundationsNoDue++
		}
	}
	if probes == 0 || foundationsNoDue == 0 || coreScheduled == 0 {
		t.Fatalf("native fast-track placement did not exercise both foundation skipping and core confirmation: probes=%d found=%d core=%d",
			probes, foundationsNoDue, coreScheduled)
	}
	nextFast := auditDecodeMap(t, familyRequest(t, h, fast, http.MethodGet, "/api/next", "", http.StatusOK))
	if prim, _ := nextFast["primary"].(map[string]any); prim == nil || prim["conceptId"] == "" {
		t.Fatalf("native fast-track /api/next did not advance to frontier: %v", nextFast)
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
		t.Fatalf("isolated slip recovery must reach retained/golden/the_comeback: row=%+v star=%+v", slipRow, starsSlip["arith.round.thousands"])
	}
	if weakRow.Status != "needs_check" || starsWeak["arith.round.thousands"].Tier != "charted" || achWeak["star_keeper"].Earned {
		t.Fatalf("repeated weakness must stay needs_check/charted without golden: row=%+v star=%+v", weakRow, starsWeak["arith.round.thousands"])
	}
	histSlip, _ := h.app.repo.GetAttemptsForStudent(slip.ID)
	histWeak, _ := h.app.repo.GetAttemptsForStudent(weak.ID)
	_, _, stanceSlip := h.app.buildGrade4Insights(slip.ID, histSlip, nil, &weeklyEvidence{}, nil, nil, nil, grade4TopicCoverage(histSlip, now), now)
	_, _, stanceWeak := h.app.buildGrade4Insights(weak.ID, histWeak, nil, &weeklyEvidence{}, nil, nil, nil, grade4TopicCoverage(histWeak, now), now)
	if stanceSlip == nil || stanceSlip.Mode != "hands_off" {
		t.Fatalf("recovered isolated slip should stay hands_off, got %+v", stanceSlip)
	}
	if stanceWeak == nil || stanceWeak.Mode != "home_check" {
		t.Fatalf("repeated unresolved weakness should escalate to home_check, got %+v", stanceWeak)
	}
}

// TestGrade4Step3RetryFocusEndpoints verifies the three newly closed priority
// same-skill retry focuses (midpoint_tie across KP 2 rounding places, left_of_1
// on frac.basics.number_line and exact_fit on arith.div.interpret_remainder).
func TestGrade4Step3RetryFocusEndpoints(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "audit-focus.db")
	h := openRestartHost(t, dbPath, true)
	t.Cleanup(func() { h.db.Close() })
	who := h.profile(t, true)
	dag := h.app.eng.GetDAG()
	seen := map[string]bool{}
	var unlock func(string)
	unlock = func(cid string) {
		for _, p := range dag.PrereqsOf(cid) {
			if seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			unlock(p.ID)
			seedQuizLearned(t, h.db, who.ID, p.ID, string(mastery.StatusMastered), 0)
		}
	}
	for _, target := range []string{"arith.round.thousands", "frac.basics.number_line", "arith.div.interpret_remainder"} {
		unlock(target)
	}

	// 1. arith.round.thousands KP 2 midpoint_tie across all 5 rounding places.
	roundRe := regexp.MustCompile(`Round ([\d,]+) to the nearest ([\d,]+)`)
	rBody := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/arith.round.thousands/practice?kp_ordinal=2&focus=midpoint_tie&count=4", "", http.StatusOK))
	rItems, _ := rBody["questions"].([]any)
	if len(rItems) < 3 {
		t.Fatalf("expected >=3 midpoint_tie retries on KP 2, got %v", rBody)
	}
	for _, raw := range rItems {
		q, _ := raw.(map[string]any)["question"].(string)
		m := roundRe.FindStringSubmatch(q)
		if m == nil {
			t.Fatalf("midpoint_tie returned non-rounding prompt: %q", q)
		}
		n, _ := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
		to, _ := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		if to < 10 || n%to != to/2 {
			t.Fatalf("midpoint_tie KP 2 returned non-midpoint %d nearest %d: %q", n, to, q)
		}
	}

	// 2. frac.basics.number_line left_of_1.
	nlBody := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/frac.basics.number_line/practice?focus=left_of_1&count=3", "", http.StatusOK))
	nlItems, _ := nlBody["questions"].([]any)
	if len(nlItems) < 2 {
		t.Fatalf("expected >=2 left_of_1 retries, got %v", nlBody)
	}
	for _, raw := range nlItems {
		q, _ := raw.(map[string]any)["question"].(string)
		if !strings.Contains(strings.ToLower(q), "to the left of 1") {
			t.Fatalf("left_of_1 returned non-left-of-1 prompt: %q", q)
		}
	}

	// 3. arith.div.interpret_remainder KP 2 exact_fit (remainder == 0 on "needed").
	numRe := regexp.MustCompile(`\d+`)
	remBody := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/lessons/arith.div.interpret_remainder/practice?focus=exact_fit&count=3", "", http.StatusOK))
	remItems, _ := remBody["questions"].([]any)
	if len(remItems) < 2 {
		t.Fatalf("expected >=2 exact_fit retries, got %v", remBody)
	}
	for _, raw := range remItems {
		q, _ := raw.(map[string]any)["question"].(string)
		nums := numRe.FindAllString(q, -1)
		lowQ := strings.ToLower(q)
		if (!strings.Contains(lowQ, "needed to hold all") && !strings.Contains(lowQ, "needed for everyone") && !strings.Contains(lowQ, "needed to fit every")) || len(nums) < 2 {
			t.Fatalf("exact_fit returned wrong prompt: %q", q)
		}
		tot, _ := strconv.Atoi(nums[0])
		per, _ := strconv.Atoi(nums[1])
		if per <= 0 || tot%per != 0 {
			t.Fatalf("exact_fit returned non-exact division %d/%d: %q", tot, per, q)
		}
	}
}

func openUnthrottledRestartHost(t *testing.T, dbPath string) *restartHost {
	t.Helper()
	h := openRestartHost(t, dbPath, true)
	h.app.writeLimiter = newRateLimiter(100000, 100000, time.Second, "")
	mux := http.NewServeMux()
	h.app.Register(mux)
	h.mux = mux
	return h
}

func auditStep3DriveTask(t *testing.T, h *restartHost, dbPath string, who restartIdentity, weakCID string, interrupted *bool, sawFeedback *bool, sawGuidedNoIndCredit *bool) (*restartHost, string) {
	t.Helper()
	next := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	prim, _ := next["primary"].(map[string]any)
	fam, _ := next["family"].(map[string]any)
	kind, _ := prim["kind"].(string)
	cid, _ := prim["conceptId"].(string)
	resume, _ := fam["resume"].(string)

	if resume == "review" || (resume == "" && kind == "review") {
		rStart := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/reviews/session", `{}`, http.StatusOK))
		rsid, _ := rStart["session_id"].(string)
		qObj, _ := rStart["question"].(map[string]any)
		for step := 0; step < 8 && qObj != nil; step++ {
			rCID, _ := qObj["concept_id"].(string)
			rText, _ := qObj["question"].(string)
			attID, _ := qObj["attempt_id"].(string)
			ans, ok := vc2x2PureSolve(rCID, rText)
			if !ok {
				t.Fatalf("pure solve review (%s): %q", rCID, rText)
			}
			body, _ := json.Marshal(map[string]any{"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0})
			rResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/reviews/answer", string(body), http.StatusOK))
			if done, _ := rResp["done"].(bool); done {
				break
			}
			qObj, _ = rResp["next_question"].(map[string]any)
		}
		return h, "review"
	}
	if resume == "quiz" || (resume == "" && kind == "mastery_check") {
		qStart := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/quiz/session", `{}`, http.StatusOK))
		qsid, _ := qStart["session_id"].(string)
		qCID, _ := qStart["concept_id"].(string)
		qText, _ := qStart["question"].(string)
		qWork, _ := qStart["work_id"].(string)
		for step := 0; step < 12 && qCID != ""; step++ {
			ans, ok := vc2x2PureSolve(qCID, qText)
			if !ok {
				t.Fatalf("pure solve quiz (%s): %q", qCID, qText)
			}
			body, _ := json.Marshal(map[string]any{"session_id": qsid, "concept_id": qCID, "work_id": qWork, "answer": ans, "elapsed": 5.0})
			qResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/quiz/answer", string(body), http.StatusOK))
			if done, _ := qResp["done"].(bool); done {
				break
			}
			qCID, _ = qResp["concept_id"].(string)
			qText, _ = qResp["question"].(string)
			qWork, _ = qResp["work_id"].(string)
		}
		return h, "quiz"
	}
	if cid == "" {
		return h, "idle"
	}
	if cid == productConcept {
		lBody, _ := json.Marshal(map[string]any{"step": "done", "prompt": "complete"})
		familyRequest(t, h, who, http.MethodPost, "/api/study/lantern", string(lBody), http.StatusOK)
		return h, "lantern"
	}
	prac := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, fmt.Sprintf("/api/lessons/%s/practice?count=6", cid), "", http.StatusOK))
	items, _ := prac["questions"].([]any)
	for i, raw := range items {
		q, _ := raw.(map[string]any)["question"].(string)
		ans, ok := vc2x2PureSolve(cid, q)
		if !ok {
			t.Fatalf("pure solve practice (%s): %q", cid, q)
		}
		if cid == weakCID && !*interrupted {
			if wrong, trig := vcStructuralMisconception(cid, q, ans, false); trig {
				pMiss, _ := json.Marshal(map[string]any{"concept_id": cid, "question": q, "answer": wrong, "elapsed": 7.0, "submission_id": newUUID()})
				mResp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(pMiss), http.StatusOK))
				if diag, _ := mResp["diagnosis"].(string); diag != "" {
					*sawFeedback = true
				}
				if i+1 < len(items) {
					nextQ, _ := items[i+1].(map[string]any)["question"].(string)
					stBody, _ := json.Marshal(map[string]any{
						"concept_id": cid, "kp_index": 0, "consecutive": 0, "answered": 1, "correct": 0,
						"pending_question": map[string]any{"question": nextQ}, "draft": "123",
					})
					familyRequest(t, h, who, http.MethodPost, "/api/study/lesson-state", string(stBody), http.StatusOK)
					h.db.Close()
					h = openUnthrottledRestartHost(t, dbPath)
					t.Cleanup(func() { h.db.Close() })
					resumed := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/study/lesson-state?concept_id="+cid, "", http.StatusOK))
					stObj, _ := resumed["state"].(map[string]any)
					pq, _ := stObj["pending_question"].(map[string]any)
					if pq == nil || pq["question"] != nextQ || stObj["draft"] != "123" {
						t.Fatalf("unseeded interruption restart lost pending retry: %v", resumed)
					}
					*interrupted = true
					// Refresh server study anchors after restart (matching client resume fetch).
					return h, "interrupted:" + cid
				}
			}
		}
		pBody, _ := json.Marshal(map[string]any{"concept_id": cid, "question": q, "answer": ans, "elapsed": 5.0, "submission_id": newUUID()})
		familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(pBody), http.StatusOK)
		if cid == weakCID && !*sawGuidedNoIndCredit {
			row := auditTopicRow(t, h, who.ID, weakCID, time.Now().UTC().Add(time.Minute))
			stars, _ := auditSkyMaps(t, h, who)
			if row.Status == "demonstrated" || row.Status == "retained" || stars[weakCID].Tier == "starlit" || stars[weakCID].Tier == "golden" {
				t.Fatalf("assisted/guided practice must never earn independent credit: row=%+v star=%+v", row, stars[weakCID])
			}
			*sawGuidedNoIndCredit = true
		}
	}
	return h, "practice:" + cid
}

// TestGrade4Step3ContinuousMilestoneVerification runs a completely unseeded
// brand-new guest (zero pre-seeded progress, zero AwardXP, zero outcome
// injection) through native CAT placement, a persistent across-zero weakness,
// real mid-lesson server-restart interruption, guided credit isolation, native
// quizzes, simulated day shifts, delayed reviews and owner-export reconciliation.
func TestGrade4Step3ContinuousMilestoneVerification(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "audit-step3-continuous.db")
	h := openUnthrottledRestartHost(t, dbPath)
	defer func() { h.db.Close() }()

	_, ownerTok, who := createExplainabilityOwnerAndLearner(t, h, "auditstep3owner", "Continuous Learner")
	const weakCID = "arith.sub.zeros"

	// 1. Real native CAT placement with zero pre-seeded state; miss arith.sub.zeros structurally.
	dStart := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic",
		`{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`, http.StatusOK))
	dsid, _ := dStart["session_id"].(string)
	dCID, _ := dStart["concept_id"].(string)
	dQ, _ := dStart["question"].(string)
	dWork, _ := dStart["work_id"].(string)
	for probe := 0; probe < 30 && dCID != ""; probe++ {
		ans, ok := vc2x2PureSolve(dCID, dQ)
		if !ok {
			t.Fatalf("pure solve CAT (%s): %q", dCID, dQ)
		}
		if dCID == weakCID {
			if wrong, trig := vcStructuralMisconception(dCID, dQ, ans, false); trig {
				ans = wrong
			}
		}
		body, _ := json.Marshal(map[string]any{"session_id": dsid, "concept_id": dCID, "work_id": dWork, "answer": ans, "elapsed": 4.0})
		resp := auditDecodeMap(t, familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/answer", string(body), http.StatusOK))
		if done, _ := resp["done"].(bool); done {
			break
		}
		dCID, _ = resp["concept_id"].(string)
		dQ, _ = resp["question"].(string)
		dWork, _ = resp["work_id"].(string)
	}
	familyRequest(t, h, who, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid), http.StatusOK)

	// 2. Drive purely via native /api/next across simulated days (advance time only).
	interrupted, sawFeedback, sawGuidedNoIndCredit := false, false, false
	for day := 1; day <= 35; day++ {
		for task := 0; task < 5; task++ {
			var kind string
			h, kind = auditStep3DriveTask(t, h, dbPath, who, weakCID, &interrupted, &sawFeedback, &sawGuidedNoIndCredit)
			if kind == "idle" {
				break
			}
		}
		vsyShiftHouseholdDaysStrict(t, h, dbPath, 24*time.Hour)
	}
	if !interrupted || !sawFeedback || !sawGuidedNoIndCredit {
		t.Fatalf("continuous profile did not complete interruption/feedback/guided-credit checks: interrupted=%v fb=%v noCredit=%v",
			interrupted, sawFeedback, sawGuidedNoIndCredit)
	}

	// 3. Target-specific reconciliation across SQLite attempts, real owner JSON export,
	//    parent report and Living Night Sky (strict equality, no loose || assertions).
	auditStep3VerifyTargetEvidence(t, h, ownerTok, who, weakCID)
}

func auditStep3VerifyTargetEvidence(t *testing.T, h *restartHost, ownerTok string, who restartIdentity, weakCID string) {
	t.Helper()
	expCode, _, expRaw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, who.ID))
	if expCode != http.StatusOK {
		t.Fatalf("continuous owner export failed (%d): %s", expCode, expRaw)
	}
	expSummary, err := SummarizeGrade4Export([]byte(expRaw))
	if err != nil {
		t.Fatalf("SummarizeGrade4Export failed: %v", err)
	}
	if expSummary.DiagnosticCoverage.LinkedAttempts == 0 || expSummary.DiagnosticCoverage.UnknownProvenanceAttempts != 0 {
		t.Fatalf("continuous export summary coverage invalid: %+v", expSummary.DiagnosticCoverage)
	}

	hist, err := h.app.repo.GetAttemptsForStudent(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	attByCID := make(map[string]int)
	var targetMisses int
	var firstInd, lastInd time.Time
	indPrompts := map[string]bool{}
	indTemplates := map[string]bool{}
	for _, a := range hist {
		attByCID[a.ConceptID]++
		if a.ConceptID != weakCID {
			continue
		}
		tmpl := grade4PromptTemplateKey(a.Question)
		if !a.Correct {
			targetMisses++
		}
		if a.Source == "quiz" || a.Source == "review" {
			if a.Correct {
				indPrompts[strings.TrimSpace(a.Question)] = true
				if tmpl != "" {
					indTemplates[tmpl] = true
				}
				if firstInd.IsZero() || a.Timestamp.Before(firstInd) {
					firstInd = a.Timestamp
				}
				if a.Timestamp.After(lastInd) {
					lastInd = a.Timestamp
				}
			}
		}
	}
	span := lastInd.Sub(firstInd)
	if targetMisses == 0 || len(indPrompts) < 2 || span < 7*24*time.Hour {
		t.Fatalf("target %s missing delayed independent recovery: misses=%d freshInd=%d span=%v", weakCID, targetMisses, len(indPrompts), span)
	}

	// Reconcile parent row, Living Night Sky and owner export LearningJourneys strictly.
	now := time.Now().UTC().Add(time.Minute)
	row := auditTopicRow(t, h, who.ID, weakCID, now)
	stars, ach := auditSkyMaps(t, h, who)
	if row.Status != "retained" || stars[weakCID].Tier != "golden" || !ach["the_comeback"].Earned || !ach["star_keeper"].Earned {
		t.Fatalf("target %s delayed recovery must align strictly as retained/golden/the_comeback/star_keeper: row=%+v star=%+v ach=%+v",
			weakCID, row, stars[weakCID], ach)
	}
	foundJourney := false
	for _, j := range expSummary.LearningJourneys {
		if j.ConceptID != weakCID {
			continue
		}
		foundJourney = true
		if j.DelayedRetention != "retained" || j.JourneyStage != "delayed_retention" {
			t.Fatalf("target %s export journey mismatch: %+v", weakCID, j)
		}
		if len(indTemplates) >= 2 && j.TransferEvidence != "prompt_variation_unverified" {
			t.Fatalf("target %s had %d distinct independent templates but TransferEvidence=%q",
				weakCID, len(indTemplates), j.TransferEvidence)
		}
		if len(indTemplates) < 2 && j.TransferEvidence == "prompt_variation_unverified" {
			t.Fatalf("target %s claimed prompt_variation_unverified with only %d independent template: ind=%v journey=%+v",
				weakCID, len(indTemplates), indTemplates, j)
		}
		t.Logf("target %s reconciled: misses=%d freshInd=%d span=%.1fd templates=%d transfer=%s status=%s sky=%s",
			weakCID, targetMisses, len(indPrompts), span.Hours()/24.0, len(indTemplates), j.TransferEvidence, row.Status, stars[weakCID].Tier)
	}
	if !foundJourney {
		t.Fatalf("owner export LearningJourneys missing target %s", weakCID)
	}

	// Verify untouched/unreviewed skills stay honest (never inflated to starlit or golden).
	checkedHonest := 0
	for cid, star := range stars {
		if attByCID[cid] == 0 {
			if star.Tier == "starlit" || star.Tier == "golden" {
				t.Fatalf("unattempted skill %s must not inflate to %s on Sky", cid, star.Tier)
			}
			checkedHonest++
		}
	}
	if checkedHonest == 0 {
		t.Fatalf("expected unattempted skills to verify honest non-inflated Sky status")
	}
}
