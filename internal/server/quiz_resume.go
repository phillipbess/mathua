package server

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// The session is a bookmark, not a parallel score. Only IDs are restored
// from the original order. Concepts still come from the installed graph.
type quizBookmark struct {
	Version               int
	ID, StudentID, WorkID string
	ConceptIDs            []string
	Index                 int
	Attempts              []quiz.Attempt
	Practice              []quiz.PracticeItem
	Problem               *generator.Problem
	QuestionStarted       time.Time
	Difficulties          map[string]float64
	Lantern               *quiz.LanternCheck
	Product               *quiz.ProductTask `json:",omitempty"`
	Draft                 quiz.LanternDraft
	Checksum              string
}

func (b quizBookmark) checksum() string {
	b.Checksum = ""
	data, _ := json.Marshal(b)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func encodeQuizBookmark(q *quiz.Session) (string, error) {
	b := quizBookmark{
		Version: 1, ID: q.ID, StudentID: q.StudentID, WorkID: q.WorkID, Index: q.Index,
		Attempts: q.Attempts, Practice: q.Practice, Problem: q.LastProblem,
		QuestionStarted: q.QuestionStarted, Difficulties: q.Difficulties, Lantern: q.Lantern, Draft: q.Draft,
		Product: q.Product,
	}
	for _, c := range q.Order {
		b.ConceptIDs = append(b.ConceptIDs, c.ID)
	}
	b.Checksum = b.checksum()
	raw, err := json.Marshal(b)
	return string(raw), err
}

var errQuizBookmark = errors.New("quiz bookmark expired or incompatible")

func (s *Server) decodeQuizBookmark(id, raw string) (*quiz.Session, error) {
	var b quizBookmark
	if json.Unmarshal([]byte(raw), &b) != nil || b.Version != 1 || b.StudentID != id || b.ID == "" || b.WorkID == "" ||
		b.Index < 0 || len(b.ConceptIDs) > quiz.QuizSize || b.Problem == nil || b.Problem.Question == "" || b.QuestionStarted.IsZero() ||
		b.Checksum != b.checksum() {
		return nil, errQuizBookmark
	}
	idx := b.Index
	if c := b.Lantern; c != nil {
		if c.AfterMiss {
			idx--
		}
		if c.ItemID == "" || len(c.Forms) != len(b.ConceptIDs) || idx < 0 || idx >= len(c.Forms) ||
			c.Forms[idx].Prompt() != b.Problem.Question || b.ConceptIDs[idx] != productConcept ||
			(c.Guided && len(b.Practice) == 0) || (!c.Guided && c.AfterMiss) {
			return nil, errQuizBookmark
		}
	}
	if idx < 0 || idx >= len(b.ConceptIDs) {
		return nil, errQuizBookmark
	}
	q := &quiz.Session{ID: b.ID, StudentID: id, WorkID: b.WorkID, Index: b.Index, Attempts: b.Attempts, Practice: b.Practice,
		LastProblem: b.Problem, LastConceptID: b.ConceptIDs[idx], QuestionStarted: b.QuestionStarted,
		Difficulties: b.Difficulties, Lantern: b.Lantern, Draft: b.Draft, Product: b.Product}
	for _, cid := range b.ConceptIDs {
		concept := s.eng.GetDAG().Concept(cid)
		if concept == nil {
			return nil, errQuizBookmark
		}
		q.Order = append(q.Order, concept)
	}
	return q, nil
}

func (s *Server) forgetQuiz(sess *quiz.Session) {
	s.mu.Lock()
	delete(s.quizSessions, sess.ID)
	delete(s.quizCreated, sess.ID)
	s.mu.Unlock()
}

func rotateQuizWork(sess *quiz.Session) {
	sess.WorkID = newUUID()
	if p := sess.Product; p != nil && sess.LastConceptID == productConcept && p.ID == "" {
		p.ID = sess.WorkID
	}
	sess.Draft = quiz.LanternDraft{}
}

// The caller holds grade4QuizMu. On any ambiguous write discard only the
// in-memory copy. The next request recovers the actual committed state.
func (s *Server) persistQuiz(sess *quiz.Session, closeRun bool, updates ...lanternExposure) (err error) {
	if !s.grade4 || sess.StudentID == "" {
		return nil
	}
	defer func() {
		if err != nil || closeRun {
			s.forgetQuiz(sess)
		}
	}()
	st, ok := s.repo.(storage.QuizCheckpointStore)
	if !ok {
		return errors.New("quiz storage unavailable")
	}
	var change storage.QuizCheckpoint
	if closeRun {
		change.FinishRoutine = (sess.Lantern == nil || sess.Lantern.Mixed) && len(sess.Attempts) > 0
	} else {
		change.Active, err = encodeQuizBookmark(sess)
		if err != nil {
			return err
		}
	}
	if p := sess.Product; p != nil && sess.LastConceptID == productConcept && !closeRun && sess.WorkID == p.ID {
		updates = append(updates, lanternExposure{ItemID: p.ID, Question: sess.LastProblem.Question, Product: p})
	}
	if len(updates) > 0 {
		change.Exposures, err = s.updatedLanternExposures(sess.StudentID, updates)
		if err != nil {
			return err
		}
	}
	return st.SaveQuizCheckpoint(sess.StudentID, change)
}

func (s *Server) saveQuizOrReport(w http.ResponseWriter, sess *quiz.Session, closeRun bool, updates ...lanternExposure) bool {
	if err := s.persistQuiz(sess, closeRun, updates...); err != nil {
		writeError(w, "Your check needs to reopen. Please try again.", 500)
		return false
	}
	return true
}

// A process can die after the native submission commits but before the
// browser sees its successor. Recover only the verdict for that exact
// server-owned item. Never submit the learner's draft a second time.
func (s *Server) recoverQuizAnswer(sess *quiz.Session) (bool, error) {
	op, item := "routine_quiz", sess.WorkID
	if c := sess.Lantern; c != nil {
		if c.Guided {
			return false, nil
		}
		op, item = "lesson_quiz", c.ItemID
	} else if productPractice(sess) != nil {
		return false, nil
	}
	st, ok := s.repo.(storage.StudySubmissionStore)
	if !ok {
		return false, errors.New("answer history unavailable")
	}
	row, err := st.GetStudySubmission(sess.StudentID, op, item)
	if err != nil || row == nil {
		return false, err
	}
	var answer struct {
		Correct *bool `json:"correct"`
	}
	if json.Unmarshal([]byte(row.ResponseJSON), &answer) != nil || answer.Correct == nil {
		return false, errQuizBookmark
	}
	q := quiz.NewEngine(s.eng.GetDAG(), s.eng.GetGeneratorRegistry())
	q.RecordAnswer(sess, sess.LastConceptID, *answer.Correct)
	if sess.Lantern != nil && !*answer.Correct {
		beginLanternCorrection(sess, "")
		return false, s.persistQuiz(sess, false)
	}
	pruned := false
	if sess.Lantern == nil {
		_, pruned = s.pruneCooledQuizSlots(sess, sess.StudentID, true)
	}
	if q.IsComplete(sess) {
		// A final routine answer removes its bookmark in the answer transaction,
		// unless a protective break pruned the remaining queued items after commit.
		if sess.Lantern == nil && !pruned {
			return false, errQuizBookmark
		}
		return true, s.persistQuiz(sess, true)
	}
	if sess.Lantern != nil {
		return false, s.serveLanternForm(sess)
	}
	if _, _, err := s.nextDistinctQuizQuestion(q, sess); err != nil {
		return false, err
	}
	rotateQuizWork(sess)
	return false, s.persistQuiz(sess, false)
}

func (s *Server) loadFamilyQuiz(id string) (*quiz.Session, error) {
	if !s.grade4 || id == "" {
		return nil, nil
	}
	s.mu.Lock()
	live := s.liveQuizSessionLocked(id)
	s.mu.Unlock()
	if live != nil {
		return live, nil
	}
	raw, expires, found, err := s.repo.GetServerSession(storage.QuizBookmark, id)
	if err != nil || !found {
		return nil, err
	}
	if expires != "" {
		until, e := time.Parse(time.RFC3339Nano, expires)
		if e != nil || !until.After(time.Now()) {
			return nil, errQuizBookmark
		}
	}
	sess, err := s.decodeQuizBookmark(id, raw)
	if err != nil {
		return nil, err
	}
	ended, err := s.recoverQuizAnswer(sess)
	if err != nil || ended {
		return nil, err
	}
	s.mu.Lock()
	s.quizSessions[sess.ID] = sess
	s.quizCreated[sess.ID] = time.Now()
	s.mu.Unlock()
	return sess, nil
}

func (s *Server) restoreQuizForRequest(w http.ResponseWriter, id string) bool {
	if _, err := s.loadFamilyQuiz(id); err != nil {
		if errors.Is(err, errQuizBookmark) {
			// Keep a private copy for recovery. Do not repeatedly route the
			// learner to an unreadable bookmark or fabricate a completion.
			raw, _, found, readErr := s.repo.GetServerSession(storage.QuizBookmark, id)
			if found && readErr == nil && s.repo.UpsertServerSession(storage.QuizBookmark+"-recovery", id, raw, "") == nil {
				_ = s.repo.DeleteServerSession(storage.QuizBookmark, id)
			}
			writeError(w, "This check can’t reopen. Return to Learn. No new answer was recorded.", 410)
		} else {
			writeError(w, "Could not reopen your check. Please try again.", 503)
		}
		return false
	}
	return true
}

// pruneCooledQuizSlots removes Grade 4 concepts currently on a protective break
// from the ungraded tail of an open routine quiz while preserving answered items.
// Caller holds grade4QuizMu (or owns the session exclusively during recovery).
func (s *Server) pruneCooledQuizSlots(sess *quiz.Session, studentID string, includeCurrent bool) (currentCooled, changed bool) {
	if !s.grade4 || studentID == "" || sess == nil || sess.Lantern != nil {
		return false, false
	}
	return pruneCooledQuizSlotsWithSet(sess, s.eng.Grade4CooledDownConcepts(studentID, time.Now()), includeCurrent)
}

func pruneCooledQuizSlotsWithSet(sess *quiz.Session, cooled map[string]bool, includeCurrent bool) (currentCooled, changed bool) {
	if sess == nil || sess.Lantern != nil || len(cooled) == 0 {
		return false, false
	}
	sess.Lock()
	defer sess.Unlock()
	start := sess.Index
	if start < 0 {
		start = 0
	}
	if start > len(sess.Order) {
		start = len(sess.Order)
	}
	if start < len(sess.Order) && cooled[sess.Order[start].ID] {
		currentCooled = true
	} else if sess.LastConceptID != "" && cooled[sess.LastConceptID] {
		currentCooled = true
	}
	filterFrom := start
	if !includeCurrent {
		filterFrom = min(start+1, len(sess.Order))
	}
	kept := make([]*concepts.Concept, 0, len(sess.Order))
	kept = append(kept, sess.Order[:filterFrom]...)
	for _, c := range sess.Order[filterFrom:] {
		if cooled[c.ID] {
			changed = true
			continue
		}
		kept = append(kept, c)
	}
	if changed {
		sess.Order = kept
	}
	return currentCooled, changed
}

func (s *Server) hasCommittedRoutineQuizSubmission(studentID, workID string) bool {
	if !s.grade4 || studentID == "" || workID == "" {
		return false
	}
	st, ok := s.repo.(storage.StudySubmissionStore)
	if !ok {
		return false
	}
	row, err := st.GetStudySubmission(studentID, "routine_quiz", workID)
	return err == nil && row != nil
}

// advanceOrClosePrunedQuiz advances a routine quiz whose current item entered a
// protective break onto the next eligible item, or closes it cleanly when none
// remain (preserving any prior committed answers). Caller holds grade4QuizMu.
func (s *Server) advanceOrClosePrunedQuiz(w http.ResponseWriter, sess *quiz.Session, studentID string, writeResume bool) (closed, ok bool) {
	qEng := quiz.NewEngine(s.eng.GetDAG(), s.eng.GetGeneratorRegistry())
	if qEng.IsComplete(sess) {
		sess.Lock()
		sess.LastProblem = nil
		sess.LastConceptID = ""
		answered := len(sess.Attempts)
		correct := 0
		for _, a := range sess.Attempts {
			if a.Correct {
				correct++
			}
		}
		sess.Unlock()
		if !s.saveQuizOrReport(w, sess, true) {
			return true, false
		}
		if writeResume {
			writeJSON(w, map[string]interface{}{
				"session_id":       sess.ID,
				"done":             true,
				"grade4":           true,
				"answered":         answered,
				"correct_count":    correct,
				"retake_available": s.quizRetakeAvailable(studentID),
			})
		}
		return true, true
	}
	prob, cid, err := s.nextDistinctQuizQuestion(qEng, sess)
	if err != nil || prob == nil || cid == "" {
		s.forgetQuiz(sess)
		writeError(w, "failed to get next quiz question", 500)
		return false, false
	}
	rotateQuizWork(sess)
	if !s.saveQuizOrReport(w, sess, false) {
		return false, false
	}
	if writeResume {
		s.writeQuizSessionStart(w, sess, studentID)
	}
	return false, true
}

func validQuizDraft(sess *quiz.Session, d quiz.LanternDraft) bool {
	if utf8.RuneCountInString(d.Scratch) > 1000 || len(d.Answer) > 4096 || len(d.Counts) > 2 || len(d.Choice) > 32 {
		return false
	}
	for _, v := range d.Counts {
		if len(v) > maxLanternCountLen {
			return false
		}
	}
	c := sess.Lantern
	if c == nil || len(c.Choices) == 0 {
		return d.Choice == "" && len(d.Counts) == 0 && (c == nil || len(d.Answer) <= 512)
	}
	if d.Answer != "" {
		return false
	}
	if d.Choice == "" {
		return true
	}
	for _, o := range c.Choices {
		if d.Choice == o.ID {
			return true
		}
	}
	return false
}

func (s *Server) handleQuizDraft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		writeError(w, "POST required", 405)
		return
	}
	var req struct {
		SessionID string             `json:"session_id"`
		WorkID    string             `json:"work_id"`
		Draft     *quiz.LanternDraft `json:"draft"`
	}
	if decodeJSON(w, r, &req) != nil || req.WorkID == "" || req.SessionID == "" || req.Draft == nil {
		writeError(w, "Draft required.", 400)
		return
	}
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "Start with your own profile.", 401)
		return
	}
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	sess, err := s.loadFamilyQuiz(id)
	if err != nil {
		writeError(w, "Could not check your saved work.", 503)
		return
	}
	if sess == nil || sess.ID != req.SessionID || sess.WorkID != req.WorkID {
		writeError(w, "This question has changed. Reopen your check.", 409)
		return
	}
	if (sess.Lantern == nil || len(sess.Lantern.Choices) == 0) && len(req.Draft.Counts) == 2 && req.Draft.Counts[0] == "" && req.Draft.Counts[1] == "" {
		req.Draft.Counts = nil
	}
	if !validQuizDraft(sess, *req.Draft) {
		writeError(w, "Check the length of your work.", 400)
		return
	}
	sess.Draft = *req.Draft
	if s.saveQuizOrReport(w, sess, false) {
		writeJSON(w, map[string]bool{"saved": true})
	}
}
