package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/generator/prealgebra"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func openF8Host(t *testing.T, dbPath string, grade4 bool) *restartHost {
	t.Helper()
	d, planner := cachedGrade4Graph(t)
	if grade4 {
		t.Setenv("MATHUA_GRADE4", "1")
	} else {
		t.Setenv("MATHUA_GRADE4", "0")
	}
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	fractions.Register(reg)
	geometry.Register(reg)
	prealgebra.Register(reg)
	statistics.Register(reg)
	reg.SetGrade4(grade4)
	loader := cachedRepoLessons(t)
	db, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(db, d, reg, loader, planner), db, auth.New(db))
	s.writeLimiter = newRateLimiter(100000, 100000, time.Second, "")
	mux := http.NewServeMux()
	s.Register(mux)
	return &restartHost{db: db, app: s, mux: mux}
}

func completeF8Placement(t *testing.T, h *restartHost, token, goalsJSON string) {
	t.Helper()
	_, dStart, _ := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic", goalsJSON)
	dsid, _ := dStart["session_id"].(string)
	cid, _ := dStart["concept_id"].(string)
	wid, _ := dStart["work_id"].(string)
	for i := 0; i < 40 && cid != ""; i++ {
		pl, _ := json.Marshal(map[string]any{"session_id": dsid, "concept_id": cid, "work_id": wid, "answer": "999999", "elapsed": 4.0})
		_, resp, _ := vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/diagnostic/answer", string(pl))
		if done, _ := resp["done"].(bool); done {
			break
		}
		cid, _ = resp["concept_id"].(string)
		wid, _ = resp["work_id"].(string)
	}
	_, _, _ = vcHTTP(t, h.mux, token, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid))
}

func runStruggle40PracticeRound(
	t *testing.T,
	h *restartHost,
	token, conceptID, subPrefix string,
	seedBase int,
) (items, hits int) {
	t.Helper()
	for step := 0; step < 5; step++ {
		url := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&seed=%d", conceptID, seedBase+step)
		_, pr, _ := vcHTTP(t, h.mux, token, http.MethodGet, url, "")
		qs, _ := pr["questions"].([]any)
		if len(qs) == 0 {
			break
		}
		qq := qs[0].(map[string]any)["question"].(string)
		ans := "999999"
		if step >= 3 {
			ans, _ = vc2x2PureSolve(conceptID, qq)
		}
		pl, _ := json.Marshal(map[string]any{
			"concept_id": conceptID, "answer": ans, "question": qq,
			"elapsed": 5.0, "submission_id": fmt.Sprintf("%s-s%d", subPrefix, step), "kp_ordinal": 1,
		})
		sc, resp, sr := vcHTTP(t, h.mux, token, http.MethodPost, "/api/study/answer", string(pl))
		if sc != 200 {
			t.Fatalf("study failed (%d): %s", sc, sr)
		}
		items++
		if ok, _ := resp["correct"].(bool); ok {
			hits++
		}
		if cooled, _ := resp["cooldown_active"].(bool); cooled {
			break
		}
	}
	return items, hits
}

type struggle40State struct {
	practiceTotal           int
	practiceCorrect         int
	firstCheckDay           int
	firstCheckXP            int
	quizDays                map[int]int
	forcedOneIndMiss        bool
	missedIndConcept        string
	missedIndDay            int
	repairedAfterIndMiss    bool
	repairDay               int
	recheckedAfterRepairDay int
	recoveredDays           map[string]int
	checkedDays             map[string]int
}

func (s *struggle40State) runQuizTask(t *testing.T, h *restartHost, st restartIdentity, day int) int {
	t.Helper()
	if s.firstCheckDay == 0 {
		s.firstCheckDay = day
		s.firstCheckXP, _ = h.app.eng.QuizXPSince(st.ID)
	}
	s.quizDays[day]++
	qc, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qc != 200 {
		t.Fatalf("day %d quiz open failed (%d): %s", day, qc, qRaw)
	}
	qsid, _ := qStart["session_id"].(string)
	qcid, _ := qStart["concept_id"].(string)
	qq, _ := qStart["question"].(string)
	qwid, _ := qStart["work_id"].(string)
	items := 0
	for item := 0; item < 6 && qcid != ""; item++ {
		ans, _ := vc2x2PureSolve(qcid, qq)
		if !s.forcedOneIndMiss {
			s.forcedOneIndMiss = true
			s.missedIndConcept = qcid
			s.missedIndDay = day
			ans = "999999"
		} else if qcid == s.missedIndConcept && day == s.missedIndDay {
			ans = "999999"
		}
		pl, _ := json.Marshal(map[string]any{
			"session_id": qsid, "concept_id": qcid, "work_id": qwid,
			"answer": ans, "elapsed": 5.0,
		})
		_, resp, _ := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(pl))
		items++
		if _, ok := s.checkedDays[qcid]; !ok {
			s.checkedDays[qcid] = day
		}
		if s.repairedAfterIndMiss && qcid == s.missedIndConcept && day >= s.repairDay && s.recheckedAfterRepairDay == 0 {
			s.recheckedAfterRepairDay = day
		}
		if done, _ := resp["done"].(bool); done {
			break
		}
		qcid, _ = resp["concept_id"].(string)
		qq, _ = resp["question"].(string)
		qwid, _ = resp["work_id"].(string)
	}
	if s.forcedOneIndMiss && !s.repairedAfterIndMiss && s.missedIndConcept != "" && day == s.missedIndDay {
		n, hits := runStruggle40PracticeRound(t, h, st.Token, s.missedIndConcept, fmt.Sprintf("s40-rep-d%d", day), 7000)
		items += n
		s.practiceTotal += n
		s.practiceCorrect += hits
		if hits >= 2 {
			s.repairedAfterIndMiss = true
			s.repairDay = day
		}
	}
	return items
}

func (s *struggle40State) runReviewTask(t *testing.T, h *restartHost, token string, day int) int {
	t.Helper()
	_, rStart, _ := vcHTTP(t, h.mux, token, http.MethodPost, "/api/reviews/session", `{}`)
	rsid, _ := rStart["session_id"].(string)
	qObj, _ := rStart["question"].(map[string]any)
	items := 0
	for item := 0; item < 6 && qObj != nil; item++ {
		rcid, _ := qObj["concept_id"].(string)
		rq, _ := qObj["question"].(string)
		attID, _ := qObj["attempt_id"].(string)
		ans, _ := vc2x2PureSolve(rcid, rq)
		pl, _ := json.Marshal(map[string]any{"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0})
		_, resp, _ := vcHTTP(t, h.mux, token, http.MethodPost, "/api/reviews/answer", string(pl))
		items++
		if _, ok := s.checkedDays[rcid]; !ok {
			s.checkedDays[rcid] = day
		}
		if s.repairedAfterIndMiss && rcid == s.missedIndConcept && day >= s.repairDay && s.recheckedAfterRepairDay == 0 {
			s.recheckedAfterRepairDay = day
		}
		qObj, _ = resp["next_question"].(map[string]any)
	}
	return items
}

func TestGrade4F8LiveTimingAndPersistentDifficultySentinel(t *testing.T) {
	t.Run("interleaving_preserves_overdue_slots_4_and_5", testF8InterleavingOverdueSlots)
	t.Run("scores_next_and_quiz_session_agree_with_flag_off_control", testF8ScoresNextAndQuizParity)
	t.Run("fifth_profile_persistent_40pct_accuracy_without_lantern", testF8FifthProfilePersistent40Pct)
}

func testF8InterleavingOverdueSlots(t *testing.T) {
	mk := func(id string) *concepts.Concept { return &concepts.Concept{ID: id} }
	picked := []*concepts.Concept{mk("c0"), mk("c1"), mk("c2"), mk("c3"), mk("c4")}

	// 0 overdue: keeps [c0, c1, c2, c0, c1] so top skills get 2 confirming checks.
	def := grade4InterleaveQuizConceptsWithOverdue(picked, nil)
	if len(def) != 5 || def[0].ID != "c0" || def[3].ID != "c0" || def[4].ID != "c1" {
		t.Fatalf("default interleaving drifted: %v", def)
	}

	// 4 overdue: preserves all 4 overdue concepts plus 1 confirming check [c0, c1, c2, c3, c0].
	over4 := map[string]bool{"c0": true, "c1": true, "c2": true, "c3": true}
	got4 := grade4InterleaveQuizConceptsWithOverdue(picked, over4)
	if len(got4) != 5 || got4[0].ID != "c0" || got4[1].ID != "c1" || got4[2].ID != "c2" || got4[3].ID != "c3" || got4[4].ID != "c0" {
		t.Fatalf("4-overdue interleaving dropped an overdue topic: %v", got4)
	}

	// 5 overdue: preserves all 5 distinct overdue concepts [c0, c1, c2, c3, c4].
	over5 := map[string]bool{"c0": true, "c1": true, "c2": true, "c3": true, "c4": true}
	got5 := grade4InterleaveQuizConceptsWithOverdue(picked, over5)
	if len(got5) != 5 || got5[3].ID != "c3" || got5[4].ID != "c4" {
		t.Fatalf("5-overdue interleaving dropped slots 4 or 5: %v", got5)
	}

	// Lantern single-slot preservation alongside 4 overdue concepts.
	withLantern := []*concepts.Concept{mk("c0"), mk("c1"), mk("c2"), mk("c3"), mk(quiz.LanternConcept)}
	gotL := grade4InterleaveQuizConceptsWithOverdue(withLantern, over4)
	lanternCount := 0
	for _, c := range gotL {
		if c.ID == quiz.LanternConcept {
			lanternCount++
		}
	}
	if len(gotL) != 5 || lanternCount > 1 || gotL[3].ID != "c3" {
		t.Fatalf("expected Lantern single-slot and 4 overdue concepts preserved, got %v", gotL)
	}
}

func testF8ScoresNextAndQuizParity(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_agree.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)

	c, b, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"F8Agree"}`)
	if c != 200 {
		t.Fatalf("guest failed (%d): %s", c, raw)
	}
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.mult.double","arith.sub.zeros"]}`)

	// Day 1: miss then recover (2 right) on arith.add.single (far below 50 XP).
	for step := 0; step < 3; step++ {
		_, pr, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, fmt.Sprintf("/api/lessons/arith.add.single/practice?count=1&kp_ordinal=1&seed=%d", 900+step), "")
		qq := pr["questions"].([]any)[0].(map[string]any)["question"].(string)
		ans := "999"
		if step >= 1 {
			ans, _ = vc2x2PureSolve("arith.add.single", qq)
		}
		pl, _ := json.Marshal(map[string]any{
			"concept_id": "arith.add.single", "answer": ans, "question": qq,
			"elapsed": 4.0, "submission_id": fmt.Sprintf("f8a-d1-%d", step), "kp_ordinal": 1,
		})
		if sc, _, sr := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(pl)); sc != 200 {
			t.Fatalf("study answer failed (%d): %s", sc, sr)
		}
	}
	// Guided practice alone must never earn independent credit.
	atts, _ := h.db.GetAttemptsForStudent(st.ID)
	for _, a := range atts {
		if a.ConceptID == "arith.add.single" && (a.Source == engine.TaskQuiz || a.Source == engine.TaskReview) {
			t.Fatalf("guided practice must not create independent quiz/review credit: %+v", a)
		}
	}

	// Day 2: another active day on a second skill (bucketResume candidate too).
	shiftHouseholdDays(t, dbPath, 24*time.Hour)
	_, pr2, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/arith.sub.single/practice?count=1&kp_ordinal=1&seed=910", "")
	qq2 := pr2["questions"].([]any)[0].(map[string]any)["question"].(string)
	ans2, _ := vc2x2PureSolve("arith.sub.single", qq2)
	pl2, _ := json.Marshal(map[string]any{
		"concept_id": "arith.sub.single", "answer": ans2, "question": qq2,
		"elapsed": 4.0, "submission_id": "f8a-d2-0", "kp_ordinal": 1,
	})
	vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(pl2))

	// Day 3 (2 subsequent active days after Day 1 recovery, XP << 50):
	shiftHouseholdDays(t, dbPath, 24*time.Hour)

	// Flag-OFF check on the exact same durable DB must keep QuizDue=false and return 409.
	h.db.Close()
	hOff := openF8Host(t, dbPath, false)
	_, scOff, _ := vcHTTP(t, hOff.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOff["quiz_due"] == true {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 must keep quiz_due=false below 50 XP, got %v", scOff)
	}
	if qCode, _, qRaw := vcHTTP(t, hOff.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`); qCode != http.StatusConflict {
		hOff.db.Close()
		t.Fatalf("MATHUA_GRADE4=0 expected 409 below 50 XP, got %d: %s", qCode, qRaw)
	}
	hOff.db.Close()

	// Flag-ON check: /api/scores, /api/next and POST /api/quiz/session must all agree.
	hOn := openF8Host(t, dbPath, true)
	defer hOn.db.Close()
	_, scOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/scores/"+st.ID, "")
	if scOn["quiz_due"] != true {
		t.Fatalf("MATHUA_GRADE4=1 expected /api/scores quiz_due=true at 2-day recovery deadline, got %v", scOn)
	}
	_, nextOn, _ := vcHTTP(t, hOn.mux, st.Token, http.MethodGet, "/api/next", "")
	prim, _ := nextOn["primary"].(map[string]any)
	if prim == nil || prim["kind"] != "mastery_check" {
		t.Fatalf("MATHUA_GRADE4=1 expected /api/next primary=mastery_check ahead of bucketResume, got %+v", prim)
	}
	qCode, qStart, qRaw := vcHTTP(t, hOn.mux, st.Token, http.MethodPost, "/api/quiz/session", `{}`)
	if qCode != 200 || qStart["concept_id"] != "arith.add.single" {
		t.Fatalf("expected 200 quiz starting with recovered arith.add.single, got %d: %s", qCode, qRaw)
	}
}

func testF8FifthProfilePersistent40Pct(t *testing.T) {
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "f8_struggle40.db")
	t.Setenv("MATHUA_GRADE4", "1")
	h := openVCHost(t, dbPath)
	defer h.db.Close()

	_, b, _ := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"Struggle40"}`)
	st := restartIdentity{ID: b["student_id"].(string), Token: b["token"].(string)}
	completeF8Placement(t, h, st.Token, `{"concept_ids":["arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`)

	s := &struggle40State{
		quizDays:      map[int]int{},
		recoveredDays: map[string]int{},
		checkedDays:   map[string]int{},
	}
	for day := 1; day <= 10; day++ {
		if day > 1 {
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
		}
		s.runDay(t, h, st, day)
	}
	s.assertInvariants(t, h, st.ID)
}

func (s *struggle40State) runDay(t *testing.T, h *restartHost, st restartIdentity, day int) {
	t.Helper()
	for task, dayItems := 1, 0; task <= 6 && dayItems < 10; task++ {
		_, nextBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/next", "")
		primary, _ := nextBody["primary"].(map[string]any)
		if primary == nil {
			break
		}
		kind, _ := primary["kind"].(string)
		nextCID, _ := primary["conceptId"].(string)
		if nextCID == productConcept {
			t.Fatalf("day %d: early struggling 40%% learner should not hit Lantern early path", day)
		}
		switch kind {
		case "mastery_check":
			dayItems += s.runQuizTask(t, h, st, day)
		case "review":
			dayItems += s.runReviewTask(t, h, st.Token, day)
		case "learn", "practice":
			if nextCID == "" {
				continue
			}
			n, hits := runStruggle40PracticeRound(t, h, st.Token, nextCID, fmt.Sprintf("s40-d%d-t%d", day, task), day*100+task*10)
			dayItems += n
			s.practiceTotal += n
			s.practiceCorrect += hits
			if hits >= 2 {
				if _, ok := s.recoveredDays[nextCID]; !ok {
					s.recoveredDays[nextCID] = day
				}
				if s.forcedOneIndMiss && nextCID == s.missedIndConcept && day >= s.missedIndDay && !s.repairedAfterIndMiss {
					s.repairedAfterIndMiss = true
					s.repairDay = day
				}
			}
		}
	}
}

func (s *struggle40State) assertInvariants(t *testing.T, h *restartHost, studentID string) {
	t.Helper()
	acc := float64(s.practiceCorrect) / float64(max(1, s.practiceTotal))
	t.Logf("Struggle40: practice=%d/%d (%.1f%%) firstCheckDay=%d(xp=%d) missed=%s@d%d repair@d%d recheck@d%d quizDays=%v",
		s.practiceCorrect, s.practiceTotal, acc*100, s.firstCheckDay, s.firstCheckXP, s.missedIndConcept, s.missedIndDay, s.repairDay, s.recheckedAfterRepairDay, s.quizDays)

	if acc < 0.30 || acc > 0.55 {
		t.Fatalf("expected ~40%% achieved practice accuracy in [30%%, 55%%], got %.1f%% (%d/%d)", acc*100, s.practiceCorrect, s.practiceTotal)
	}
	if s.firstCheckDay == 0 || s.firstCheckDay > 3 {
		t.Fatalf("expected first independent check within 2 active days of Day 1 recovery (<= Day 3), got Day %d", s.firstCheckDay)
	}
	if s.firstCheckXP >= 50 {
		t.Fatalf("expected first check to arrive below 50 XP gate for 40%% learner, got xp=%d", s.firstCheckXP)
	}
	for dy, count := range s.quizDays {
		if count > 1 {
			t.Fatalf("day %d ran %d sub-50-XP quizzes on the same day (max 1 allowed)", dy, count)
		}
	}
	if !s.repairedAfterIndMiss || s.recheckedAfterRepairDay == 0 || s.recheckedAfterRepairDay-s.repairDay > 2 {
		t.Fatalf("missed independent skill %s (d%d) repair (d%d) -> recheck (d%d) exceeded 2 active days",
			s.missedIndConcept, s.missedIndDay, s.repairDay, s.recheckedAfterRepairDay)
	}
	for cid, recDay := range s.recoveredDays {
		if recDay <= 8 {
			chkDay, ok := s.checkedDays[cid]
			if !ok || chkDay-recDay > 2 {
				t.Fatalf("recovered skill %s (day %d) waited too long for check (day %d, ok=%v)", cid, recDay, chkDay, ok)
			}
		}
	}
	progs, _ := h.db.GetAllProgress(studentID)
	for _, p := range progs {
		if p.Status == "MASTERED" {
			if _, verified := s.checkedDays[p.ConceptID]; !verified {
				t.Fatalf("unverified skill %s was falsely marked MASTERED", p.ConceptID)
			}
		}
	}
}
