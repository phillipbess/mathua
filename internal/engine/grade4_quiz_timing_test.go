package engine

import (
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

func f8DayTime(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.Local)
}

func TestGrade4F8AssessmentTimingSentinel(t *testing.T) {
	t.Run("first_check_deadline_oldest_priority_and_holiday_pause", testF8FirstCheckAndHolidayPause)
	t.Run("recovery_two_day_deadline_split_quiz_and_cooldown_safety", testF8RecoveryAndCooldownSafety)
	t.Run("diagnostic_and_unrecovered_miss_guards", testF8DiagnosticAndUnrecoveredMissGuards)
	t.Run("cooldown_excludes_daily_and_prolonged_fillers_until_expiry", testF8CooldownExcludesFillersUntilExpiry)
	t.Run("post_mastery_recovery_with_prior_independent_history", testF8PostMasteryRecoveryHistory)
	t.Run("flag_off_preserves_strict_xp_gate", testF8FlagOffPreservesStrictXPGate)
}

func testF8FirstCheckAndHolidayPause(t *testing.T) {
	base := map[string]float64{
		"arith.mult.area_model": 0.0,
		"arith.add.triple":      0.20,
		"frac.ops.benchmark":    0.0,
	}
	// Practice area_model cleanly on Day 1 (Dec 1) and benchmark on Day 2 (Dec 2).
	// Active study continues on Days 2, 3, 4; then a 10-day holiday passes (Dec 5..14).
	attempts := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 10)},
		{ID: 2, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 10)},
		{ID: 3, ConceptID: "frac.ops.benchmark", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 10)},
		{ID: 4, ConceptID: "frac.ops.benchmark", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 10)},
		{ID: 5, ConceptID: "arith.add.triple", Source: TaskReview, Correct: true, Timestamp: f8DayTime(2026, 12, 3, 10)},
		{ID: 6, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 10)},
	}

	// Still Day 4 (3 subsequent active days since Day 1): not overdue yet,
	// but approaching area_model already outranks already-reviewed add.triple (0.20).
	d4 := computeGrade4QuizTiming(attempts, base, f8DayTime(2026, 12, 4, 15))
	if d4.evidenceQuizDue {
		t.Fatalf("day 4 (3 active days elapsed) must not trigger overdue admission early: %+v", d4)
	}
	if d4.scores["arith.mult.area_model"] <= d4.scores["arith.add.triple"] {
		t.Fatalf("approaching unchecked area_model (%.2f) must outrank reviewed add.triple (%.2f)",
			d4.scores["arith.mult.area_model"], d4.scores["arith.add.triple"])
	}

	// Holiday check: jumping 10 calendar days ahead with zero attempts adds only 1 active day
	// (Dec 15 is the 4th subsequent active day after Dec 1 -> area_model overdue, benchmark at 3d not yet).
	d5 := computeGrade4QuizTiming(attempts, base, f8DayTime(2026, 12, 15, 10))
	if !d5.evidenceQuizDue || !d5.overdue["arith.mult.area_model"] || d5.overdue["frac.ops.benchmark"] {
		t.Fatalf("expected only area_model overdue on 4th active day after holiday, got due=%v overdue=%v",
			d5.evidenceQuizDue, d5.overdue)
	}
	// One active day later (Dec 16): both overdue, and older area_model strictly outranks benchmark.
	attempts = append(attempts, storage.AttemptEntry{
		ID: 7, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 15, 11),
	})
	d6 := computeGrade4QuizTiming(attempts, base, f8DayTime(2026, 12, 16, 10))
	if !d6.overdue["arith.mult.area_model"] || !d6.overdue["frac.ops.benchmark"] {
		t.Fatalf("expected both overdue on Dec 16, got %v", d6.overdue)
	}
	if d6.scores["arith.mult.area_model"] <= d6.scores["frac.ops.benchmark"] {
		t.Fatalf("older overdue area_model (%.3f) must outrank newer overdue benchmark (%.3f)",
			d6.scores["arith.mult.area_model"], d6.scores["frac.ops.benchmark"])
	}

	// Completing a non-Lantern quiz today suppresses a second sub-50-XP quiz on the same day.
	sameDayQuiz := append(attempts, storage.AttemptEntry{
		ID: 8, ConceptID: "arith.add.triple", Source: TaskQuiz, Correct: true, Timestamp: f8DayTime(2026, 12, 16, 10),
	})
	d6After := computeGrade4QuizTiming(sameDayQuiz, base, f8DayTime(2026, 12, 16, 12))
	if d6After.evidenceQuizDue {
		t.Fatalf("expected at most one evidence-triggered quiz per local day")
	}
}

func testF8RecoveryAndCooldownSafety(t *testing.T) {
	base := map[string]float64{
		"arith.add.carry":       0.10,
		"arith.mult.area_model": 0.0,
		"arith.sub.borrow":      0.50,
	}
	// carry misses in quiz on Day 1, gets a same-day split 1/2 quiz hit (must NOT clear repair need),
	// then repairs on Day 2 (2 correct practice). area_model is overdue unchecked (4 days).
	attempts := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 3, ConceptID: "arith.add.carry", Source: TaskQuiz, Correct: false, Question: "48 + 37 = ?", Timestamp: f8DayTime(2026, 12, 1, 10)},
		{ID: 4, ConceptID: "arith.add.carry", Source: TaskQuiz, Correct: true, Question: "29 + 18 = ?", Timestamp: f8DayTime(2026, 12, 1, 10)},
		{ID: 5, ConceptID: "arith.add.carry", Source: "practice", Correct: true, Question: "56 + 27 = ?", Timestamp: f8DayTime(2026, 12, 2, 10)},
		{ID: 6, ConceptID: "arith.add.carry", Source: "practice", Correct: true, Question: "64 + 19 = ?", Timestamp: f8DayTime(2026, 12, 2, 10)},
		{ID: 7, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 3, 10)},
	}
	// Day 4 (Dec 4): carry is 2 active days after Day 2 repair -> overdue recovered (1.60+).
	d4 := computeGrade4QuizTiming(attempts, base, f8DayTime(2026, 12, 4, 10))
	if !d4.evidenceQuizDue || !d4.overdue["arith.add.carry"] {
		t.Fatalf("expected repaired carry to trigger 2-day recovery deadline on Day 4, got %+v", d4)
	}
	if d4.scores["arith.add.carry"] < Grade4QuizRecoveryOverdueFloor {
		t.Fatalf("expected carry score >= %.2f, got %.2f", Grade4QuizRecoveryOverdueFloor, d4.scores["arith.add.carry"])
	}
	// On Day 5 both are overdue, and recovered carry outranks ordinary overdue area_model.
	attempts = append(attempts, storage.AttemptEntry{
		ID: 8, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 11),
	})
	d5 := computeGrade4QuizTiming(attempts, base, f8DayTime(2026, 12, 5, 10))
	if d5.scores["arith.add.carry"] <= d5.scores["arith.mult.area_model"] {
		t.Fatalf("overdue recovered carry (%.2f) must outrank ordinary overdue area_model (%.2f)",
			d5.scores["arith.add.carry"], d5.scores["arith.mult.area_model"])
	}

	// Protective cooldown guard: 4 consecutive misses today on borrow cannot trigger evidenceQuizDue.
	coolAttempts := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 3, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 4, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 5, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 9)},
		{ID: 6, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 5, 9)},
		{ID: 7, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 5, 9)},
		{ID: 8, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 5, 9)},
		{ID: 9, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 5, 9)},
	}
	cool := computeGrade4QuizTiming(coolAttempts, map[string]float64{"arith.sub.borrow": 0.6}, f8DayTime(2026, 12, 5, 10))
	if cool.evidenceQuizDue || cool.overdue["arith.sub.borrow"] {
		t.Fatalf("cooled-down concept must not trigger evidence quiz: %+v", cool)
	}
	// Next morning (Dec 6) with zero recovery: daily cooldown expired, yet unrecovered miss must
	// still block overdue quiz admission until the learner actually repairs the skill.
	nextMorning := computeGrade4QuizTiming(coolAttempts, map[string]float64{"arith.sub.borrow": 0.6}, f8DayTime(2026, 12, 6, 10))
	if nextMorning.evidenceQuizDue || nextMorning.overdue["arith.sub.borrow"] {
		t.Fatalf("next morning after cooldown without recovery must not trigger overdue quiz: %+v", nextMorning)
	}

	// Single unfinished practice attempt must never trigger overdue check.
	single := computeGrade4QuizTiming([]storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 3, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 4, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 9)},
	}, map[string]float64{"arith.mult.area_model": 0.0}, f8DayTime(2026, 12, 5, 10))
	if single.evidenceQuizDue || single.overdue["arith.mult.area_model"] {
		t.Fatalf("single unfinished practice item must not trigger overdue quiz: %+v", single)
	}
}

func testF8DiagnosticAndUnrecoveredMissGuards(t *testing.T) {
	// Diagnostic probe on Dec 2 must NOT count as an active study day even when it touches
	// a candidate concept, so Dec 5 is only the 3rd subsequent active day (not 4th).
	diagAttempts := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.mult.area_model", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 3, ConceptID: "arith.mult.area_model", Source: "diagnostic", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 4, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 5, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 9)},
	}
	diag := computeGrade4QuizTiming(diagAttempts, map[string]float64{"arith.mult.area_model": 0.0}, f8DayTime(2026, 12, 5, 9))
	if diag.evidenceQuizDue || diag.overdue["arith.mult.area_model"] {
		t.Fatalf("diagnostic probe must not advance active study days: %+v", diag)
	}

	// Interleaved miss [Correct, Wrong, Wrong, Wrong, Correct] leaves postMissCorrect=1 (<2),
	// so it must NOT trigger an overdue quiz until a real 2-hit recovery completes.
	interleaved := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 3, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 4, ConceptID: "arith.sub.borrow", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 5, ConceptID: "arith.sub.borrow", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 6, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 7, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 8, ConceptID: "arith.add.triple", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 4, 9)},
	}
	unrec := computeGrade4QuizTiming(interleaved, map[string]float64{"arith.sub.borrow": 0.4}, f8DayTime(2026, 12, 5, 9))
	if unrec.evidenceQuizDue || unrec.overdue["arith.sub.borrow"] {
		t.Fatalf("unrecovered miss with only 1 post-miss hit must not trigger overdue quiz: %+v", unrec)
	}
}

func testF8CooldownExcludesFillersUntilExpiry(t *testing.T) {
	base := map[string]float64{
		"arith.add.single": 0.25,
		"arith.sub.single": 0.40,
		"arith.place.tens": 0.15,
	}
	// Day 1: addition recovered. Day 2: subtraction + place.tens practiced.
	// Day 3: subtraction hits daily cooldown (4 misses today).
	daily := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.add.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 2, ConceptID: "arith.add.single", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 3, ConceptID: "arith.add.single", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 1, 9)},
		{ID: 4, ConceptID: "arith.sub.single", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 5, ConceptID: "arith.place.tens", Source: "practice", Correct: true, Timestamp: f8DayTime(2026, 12, 2, 9)},
		{ID: 6, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 7, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 8, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 3, 9)},
		{ID: 9, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 3, 9)},
	}
	d3 := computeGrade4QuizTiming(daily, base, f8DayTime(2026, 12, 3, 12))
	if !d3.evidenceQuizDue || !d3.overdue["arith.add.single"] {
		t.Fatalf("expected addition to stay overdue during subtraction break: %+v", d3)
	}
	if _, present := d3.scores["arith.sub.single"]; present {
		t.Fatalf("daily cooled subtraction must be removed from candidate scores: %v", d3.scores)
	}
	if _, healthy := d3.scores["arith.place.tens"]; !healthy {
		t.Fatalf("healthy filler place.tens must remain eligible: %v", d3.scores)
	}
	// Next morning (Dec 4): daily break expired -> subtraction returns to scores, still not overdue.
	d4 := computeGrade4QuizTiming(daily, base, f8DayTime(2026, 12, 4, 9))
	if _, present := d4.scores["arith.sub.single"]; !present || d4.overdue["arith.sub.single"] {
		t.Fatalf("expected subtraction to return after daily break without becoming overdue: %+v", d4)
	}

	// Prolonged stall break: 4 misses Dec 3 + 4 misses Dec 4 -> excluded on Dec 5 (within 7d),
	// then restored on Dec 12 (8 days after Dec 4).
	prolonged := append(append([]storage.AttemptEntry{}, daily...),
		storage.AttemptEntry{ID: 10, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 4, 9)},
		storage.AttemptEntry{ID: 11, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 4, 9)},
		storage.AttemptEntry{ID: 12, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 4, 9)},
		storage.AttemptEntry{ID: 13, ConceptID: "arith.sub.single", Source: "practice", Correct: false, Timestamp: f8DayTime(2026, 12, 4, 9)},
	)
	d5 := computeGrade4QuizTiming(prolonged, base, f8DayTime(2026, 12, 5, 9))
	if _, present := d5.scores["arith.sub.single"]; present {
		t.Fatalf("prolonged stall subtraction must stay excluded on Dec 5: %v", d5.scores)
	}
	d12 := computeGrade4QuizTiming(prolonged, base, f8DayTime(2026, 12, 12, 10))
	if _, present := d12.scores["arith.sub.single"]; !present || d12.overdue["arith.sub.single"] {
		t.Fatalf("expected subtraction to return after 7-day stall expiry without overdue: %+v", d12)
	}
}

func testF8PostMasteryRecoveryHistory(t *testing.T) {
	// Exact R2 sequence: prior review/quiz passes, day 17 quiz miss, day 21 practice miss + 4 hits.
	attempts := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.place.thousands", Source: TaskReview, Correct: true, Question: "What is the value of the digit 6 in 6,412?", Timestamp: f8DayTime(2026, 12, 13, 10)},
		{ID: 2, ConceptID: "arith.place.thousands", Source: TaskReview, Correct: true, Question: "What is the value of the digit 4 in 3,412?", Timestamp: f8DayTime(2026, 12, 17, 9)},
		{ID: 3, ConceptID: "arith.place.thousands", Source: TaskQuiz, Correct: true, Question: "What is the value of the digit 8 in 8,215?", Timestamp: f8DayTime(2026, 12, 17, 10)},
		{ID: 4, ConceptID: "arith.place.thousands", Source: TaskQuiz, Correct: false, Question: "What is the value of the digit 7 in 5,742?", Timestamp: f8DayTime(2026, 12, 17, 10)},
		{ID: 5, ConceptID: "arith.place.thousands", Source: "practice", Correct: false, Question: "What is the value of the digit 5 in 5,193?", Timestamp: f8DayTime(2026, 12, 21, 10)},
		{ID: 6, ConceptID: "arith.place.thousands", Source: "practice", Correct: true, Question: "What is the value of the digit 3 in 3,841?", Timestamp: f8DayTime(2026, 12, 21, 10)},
		{ID: 7, ConceptID: "arith.place.thousands", Source: "practice", Correct: true, Question: "What is the value of the digit 9 in 2,941?", Timestamp: f8DayTime(2026, 12, 21, 10)},
		{ID: 8, ConceptID: "arith.place.thousands", Source: "practice", Correct: true, Question: "What is the value of the digit 2 in 7,281?", Timestamp: f8DayTime(2026, 12, 21, 10)},
		{ID: 9, ConceptID: "arith.place.thousands", Source: "practice", Correct: true, Question: "What is the value of the digit 6 in 1,682?", Timestamp: f8DayTime(2026, 12, 21, 10)},
		{ID: 10, ConceptID: "arith.add.single", Source: "practice", Correct: true, Question: "3 + 4 = ?", Timestamp: f8DayTime(2026, 12, 22, 10)},
	}
	rec := grade4UnverifiedRecoveredConcepts(attempts, f8DayTime(2026, 12, 23, 10))
	if !rec["arith.place.thousands"] {
		t.Fatalf("expected post-mastery recovered arith.place.thousands to be flagged, got %v", rec)
	}
	// A later qualifying independent pass clears the obligation.
	cleared := append(attempts, storage.AttemptEntry{
		ID: 11, ConceptID: "arith.place.thousands", Source: TaskQuiz, Correct: true,
		Question: "What is the value of the digit 4 in 4,918?", Timestamp: f8DayTime(2026, 12, 23, 11),
	})
	recAfter := grade4UnverifiedRecoveredConcepts(cleared, f8DayTime(2026, 12, 24, 10))
	if recAfter["arith.place.thousands"] {
		t.Fatalf("expected qualifying post-recovery quiz pass to clear recovery obligation, got %v", recAfter)
	}
}

func testF8FlagOffPreservesStrictXPGate(t *testing.T) {
	for _, g4 := range []bool{false, true} {
		eng := testEngine(t)
		eng.grade4 = g4
		st, err := eng.repo.CreateStudent("F8FlagCheck")
		if err != nil {
			t.Fatal(err)
		}
		sess, err := eng.repo.CreateSession(st.ID)
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		if err := eng.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: "a", Status: string(mastery.StatusPracticing),
			Attempts: 2, Streak: 2, WeaknessScore: 0.0, LastAttempted: &now,
		}); err != nil {
			t.Fatal(err)
		}
		for i, d := range []int{-4, -4, -3, -2, -1} {
			c := "a"
			if i >= 2 {
				c = "b"
			}
			if _, err := eng.repo.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: st.ID, ConceptID: c, Source: "practice", Correct: true,
				Question: "3 + 4 = ?", Answer: "7", Expected: "7",
				Timestamp: now.AddDate(0, 0, d),
			}); err != nil {
				t.Fatal(err)
			}
		}
		due, err := eng.QuizDue(st.ID)
		if err != nil {
			t.Fatal(err)
		}
		if g4 && !due {
			t.Fatalf("Grade 4 ON: expected overdue practiced concept to open QuizDue at 0 XP")
		}
		if !g4 && due {
			t.Fatalf("Grade 4 OFF: expected strict QuizGateXP (50) to keep QuizDue=false at 0 XP")
		}
	}
}
