package engine

import (
	"sort"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	// Grade4FirstCheckTargetDays bounds how many subsequent active local study days
	// a completed practiced skill can wait before its first independent check.
	Grade4FirstCheckTargetDays = 4
	// Grade4RecoveryCheckTargetDays bounds how many subsequent active local study
	// days a recovered misconception can wait before fresh independent verification.
	Grade4RecoveryCheckTargetDays = 2
	// Grade4QuizOverdueFloor places overdue unchecked skills strictly above normal
	// [0, 1] weakness scores so oldest overdue work cannot be starved by tie-breaks.
	Grade4QuizOverdueFloor = 1.30
	// Grade4QuizRecoveryOverdueFloor places overdue recovered misconceptions above
	// ordinary overdue unchecked skills.
	Grade4QuizRecoveryOverdueFloor = 1.60
)

type grade4QuizTiming struct {
	scores          map[string]float64
	overdue         map[string]bool
	evidenceQuizDue bool
}

type g4AttemptMark struct {
	seen bool
	ts   time.Time
	id   int64
}

func g4AfterMark(ts time.Time, id int64, m g4AttemptMark) bool {
	if !m.seen {
		return true
	}
	if !ts.Equal(m.ts) {
		return ts.After(m.ts)
	}
	return id > m.id
}

type g4ConceptTimingState struct {
	pracCorrect      int
	firstReadyDay    int
	indCount         int
	lastMiss         g4AttemptMark
	lastMissDay      int
	postMissCorrect  int
	recoveryDay      int
	verifiedPostMiss bool
}

func sortGrade4Attempts(attempts []storage.AttemptEntry) []storage.AttemptEntry {
	sorted := make([]storage.AttemptEntry, len(attempts))
	copy(sorted, attempts)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].Timestamp.Equal(sorted[j].Timestamp) {
			return sorted[i].Timestamp.Before(sorted[j].Timestamp)
		}
		return sorted[i].ID < sorted[j].ID
	})
	return sorted
}

func grade4UnverifiedRecoveredConcepts(attempts []storage.AttemptEntry, now time.Time) map[string]bool {
	if len(attempts) == 0 {
		return nil
	}
	loc := now.Location()
	if loc == nil {
		loc = time.Local
	}
	sorted := sortGrade4Attempts(attempts)
	states, _, _ := collectGrade4QuizTimingStates(sorted, nil, loc, now.In(loc).Format("2006-01-02"))
	out := make(map[string]bool)
	for cid, st := range states {
		if st.lastMiss.seen && st.postMissCorrect >= 2 && !st.verifiedPostMiss && st.recoveryDay >= 0 {
			out[cid] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func applyGrade4UnverifiedMissFloor(attempts []storage.AttemptEntry, out map[string]float64) {
	// Exponential weakness decay during a recovered practice lesson can drop
	// an actually missed concept below a never-missed placement prerequisite.
	// Give unverified post-miss candidates a read-only quiz priority floor
	// below active weakness (0.35) and above never-missed noise until an
	// independent quiz or review check succeeds after the latest miss.
	lastMiss := make(map[string]g4AttemptMark, len(out))
	lastIndOK := make(map[string]g4AttemptMark, len(out))
	for _, a := range attempts {
		if _, ok := out[a.ConceptID]; !ok {
			continue
		}
		if !a.Correct {
			if g4AfterMark(a.Timestamp, a.ID, lastMiss[a.ConceptID]) {
				lastMiss[a.ConceptID] = g4AttemptMark{seen: true, ts: a.Timestamp, id: a.ID}
			}
			continue
		}
		if (a.Source == TaskQuiz || a.Source == TaskReview) && Grade4IndependentEvidenceQualifies(a.ConceptID, a.Question) {
			if g4AfterMark(a.Timestamp, a.ID, lastIndOK[a.ConceptID]) {
				lastIndOK[a.ConceptID] = g4AttemptMark{seen: true, ts: a.Timestamp, id: a.ID}
			}
		}
	}
	const unverifiedMissQuizFloor = 0.25
	for cid, miss := range lastMiss {
		if !miss.seen {
			continue
		}
		ind := lastIndOK[cid]
		if ind.seen && g4AfterMark(ind.ts, ind.id, miss) {
			continue
		}
		if out[cid] < unverifiedMissQuizFloor {
			out[cid] = unverifiedMissQuizFloor
		}
	}
}

func collectGrade4QuizTimingStates(
	sorted []storage.AttemptEntry,
	base map[string]float64,
	loc *time.Location,
	todayKey string,
) (map[string]*g4ConceptTimingState, int, bool) {
	dayIndex := make(map[string]int)
	dayCount := 0
	ensureDay := func(key string) int {
		if idx, ok := dayIndex[key]; ok {
			return idx
		}
		dayIndex[key] = dayCount
		dayCount++
		return dayCount - 1
	}

	completedQuizToday := false
	states := make(map[string]*g4ConceptTimingState, len(base))
	for _, a := range sorted {
		if a.Timestamp.IsZero() {
			continue
		}
		if a.Source != "practice" && a.Source != TaskQuiz && a.Source != TaskReview {
			continue
		}
		dayKey := a.Timestamp.In(loc).Format("2006-01-02")
		dIdx := ensureDay(dayKey)
		if a.Source == TaskQuiz && a.ConceptID != quiz.LanternConcept && dayKey == todayKey {
			completedQuizToday = true
		}
		if base != nil {
			if _, ok := base[a.ConceptID]; !ok {
				continue
			}
		}
		st := states[a.ConceptID]
		if st == nil {
			st = &g4ConceptTimingState{firstReadyDay: -1, lastMissDay: -1, recoveryDay: -1}
			states[a.ConceptID] = st
		}
		applyGrade4TimingAttempt(st, a, dIdx)
	}
	return states, ensureDay(todayKey), completedQuizToday
}

func applyGrade4TimingAttempt(st *g4ConceptTimingState, a storage.AttemptEntry, dIdx int) {
	if a.Source == "practice" {
		if a.Correct {
			st.pracCorrect++
			if st.pracCorrect == 2 && st.firstReadyDay < 0 {
				st.firstReadyDay = dIdx
			}
			if st.lastMiss.seen && !st.verifiedPostMiss {
				st.postMissCorrect++
				if st.postMissCorrect == 2 && st.recoveryDay < 0 {
					st.recoveryDay = dIdx
				}
			}
			return
		}
		st.lastMiss = g4AttemptMark{seen: true, ts: a.Timestamp, id: a.ID}
		st.lastMissDay = dIdx
		st.postMissCorrect = 0
		st.recoveryDay = -1
		st.verifiedPostMiss = false
		return
	}
	if a.Source != TaskQuiz && a.Source != TaskReview {
		return
	}
	st.indCount++
	if !a.Correct {
		st.lastMiss = g4AttemptMark{seen: true, ts: a.Timestamp, id: a.ID}
		st.lastMissDay = dIdx
		st.postMissCorrect = 0
		st.recoveryDay = -1
		st.verifiedPostMiss = false
		return
	}
	if !st.lastMiss.seen || !Grade4IndependentEvidenceQualifies(a.ConceptID, a.Question) {
		return
	}
	if g4AfterMark(a.Timestamp, a.ID, st.lastMiss) && (st.postMissCorrect >= 2 || (st.lastMissDay >= 0 && dIdx > st.lastMissDay)) {
		st.verifiedPostMiss = true
	}
}

func scoreGrade4QuizTimingState(st *g4ConceptTimingState, score float64, todayIdx int) (float64, bool) {
	overdue := false
	unrecoveredMiss := st.lastMiss.seen && !st.verifiedPostMiss && st.postMissCorrect < 2
	// 1. Unchecked practiced skill (completed >= 2 correct practice items, 0 independent checks),
	// unless the learner currently has an unrecovered miss that still needs guided repair first.
	if !unrecoveredMiss && st.indCount == 0 && st.firstReadyDay >= 0 {
		elapsed := todayIdx - st.firstReadyDay
		if elapsed >= Grade4FirstCheckTargetDays {
			bonus := min(0.25, float64(elapsed)*0.01)
			score = max(score, Grade4QuizOverdueFloor+bonus)
			overdue = true
		} else if elapsed >= 2 {
			score = max(score, 0.45+float64(elapsed)*0.05)
		} else {
			score = max(score, 0.26)
		}
	}
	// 2. Recovered misconception (>= 2 correct practice answers after latest miss, unverified).
	if st.lastMiss.seen && st.postMissCorrect >= 2 && !st.verifiedPostMiss && st.recoveryDay >= 0 {
		elapsed := todayIdx - st.recoveryDay
		if elapsed >= Grade4RecoveryCheckTargetDays {
			bonus := min(0.25, float64(elapsed)*0.02)
			score = max(score, Grade4QuizRecoveryOverdueFloor+bonus)
			overdue = true
		} else if elapsed >= 1 {
			score = max(score, 0.85)
		} else {
			score = max(score, 0.30)
		}
	}
	return score, overdue
}

// computeGrade4QuizTiming derives Grade 4 independent-check priorities and
// overdue admission strictly from durable attempt history and active local study
// days (pausing naturally across holidays, weekends and parent pauses).
func computeGrade4QuizTiming(attempts []storage.AttemptEntry, base map[string]float64, now time.Time) grade4QuizTiming {
	out := grade4QuizTiming{
		scores:  make(map[string]float64, len(base)),
		overdue: make(map[string]bool),
	}
	for cid, w := range base {
		out.scores[cid] = w
	}
	if len(base) == 0 || len(attempts) == 0 {
		return out
	}

	loc := now.Location()
	if loc == nil {
		loc = time.Local
	}
	sorted := sortGrade4Attempts(attempts)

	todayKey := now.In(loc).Format("2006-01-02")
	states, todayIdx, completedQuizToday := collectGrade4QuizTimingStates(sorted, base, loc, todayKey)
	dailyCooldown, _, stallCooldown := grade4PracticeCooldowns(sorted, now)

	// Protective breaks (daily retry cooldown and 7-day stall backoff) exclude the
	// concept from Grade 4 quiz selection altogether, including as a mixed-quiz filler.
	for cid := range out.scores {
		if dailyCooldown[cid] || stallCooldown[cid] {
			delete(out.scores, cid)
		}
	}
	for cid, st := range states {
		if dailyCooldown[cid] || stallCooldown[cid] {
			continue
		}
		score, isOverdue := scoreGrade4QuizTimingState(st, out.scores[cid], todayIdx)
		out.scores[cid] = score
		if isOverdue {
			out.overdue[cid] = true
		}
	}

	if !completedQuizToday && len(out.overdue) > 0 {
		out.evidenceQuizDue = true
	}
	return out
}

// Grade4OverdueQuizConcepts returns the eligible concepts whose Grade 4
// independent-check deadline has arrived (read-only).
func (e *Engine) Grade4OverdueQuizConcepts(studentID string) map[string]bool {
	if !e.grade4 || studentID == "" {
		return nil
	}
	progress, err := e.repo.GetAllProgress(studentID)
	if err != nil || len(progress) == 0 {
		return nil
	}
	_, timing := e.quizCandidateWeaknessWithTiming(studentID, progress)
	if len(timing.overdue) == 0 {
		return nil
	}
	return timing.overdue
}
