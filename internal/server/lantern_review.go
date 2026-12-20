package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/storage"
)

const waitForFreshReview = "Your work is saved. We need a fresh question before we check this skill again."
const grade4ActiveReviewKey = "grade4_review_active"

type reviewOutcomeItem struct {
	ConceptID   string `json:"concept_id"`
	ConceptName string `json:"concept_name"`
	Correct     bool   `json:"correct"`
}

type grade4ActiveReviewRef struct {
	SessionID string `json:"session_id"`
	AttemptID string `json:"attempt_id"`
	ConceptID string `json:"concept_id"`
	Question  string `json:"question"`
}

func (s *Server) reviewSessionOutcomes(studentID, sessionID string) []reviewOutcomeItem {
	if !s.grade4 || studentID == "" || sessionID == "" {
		return nil
	}
	attempts, err := s.repo.GetAttemptsForStudent(studentID)
	if err != nil || len(attempts) == 0 {
		return nil
	}
	matched := make([]storage.AttemptEntry, 0, 4)
	for _, a := range attempts {
		if a.SessionID == sessionID && a.Source == "review" {
			matched = append(matched, a)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	sort.SliceStable(matched, func(i, j int) bool {
		if !matched[i].Timestamp.Equal(matched[j].Timestamp) {
			return matched[i].Timestamp.Before(matched[j].Timestamp)
		}
		if matched[i].ID > 0 && matched[j].ID > 0 && matched[i].ID != matched[j].ID {
			return matched[i].ID < matched[j].ID
		}
		return false
	})
	dag := s.eng.GetDAG()
	out := make([]reviewOutcomeItem, 0, len(matched))
	for _, a := range matched {
		name := a.ConceptID
		if c := dag.Concept(a.ConceptID); c != nil && strings.TrimSpace(c.Label) != "" {
			name = c.Label
		}
		out = append(out, reviewOutcomeItem{
			ConceptID:   a.ConceptID,
			ConceptName: name,
			Correct:     a.Correct,
		})
	}
	return out
}

func (s *Server) pendingGrade4Review(id string) (*grade4ActiveReviewRef, error) {
	return s.pendingGrade4ReviewState(id, true)
}

func (s *Server) pendingGrade4ReviewState(id string, pruneStale bool) (*grade4ActiveReviewRef, error) {
	if !s.grade4 || id == "" {
		return nil, nil
	}
	raw, _, found, err := s.repo.GetServerSession(grade4ActiveReviewKey, id)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return nil, err
	}
	var ref grade4ActiveReviewRef
	if err := json.Unmarshal([]byte(raw), &ref); err != nil || ref.SessionID == "" || ref.AttemptID == "" {
		if pruneStale {
			_ = s.repo.DeleteServerSession(grade4ActiveReviewKey, id)
		}
		return nil, nil
	}
	active, err := s.repo.GetActiveSession(ref.SessionID)
	if err != nil {
		return nil, err
	}
	if active == nil || active.StudentID != id || !active.IsReview || active.Answered || active.AttemptID != ref.AttemptID {
		if pruneStale {
			_ = s.repo.DeleteServerSession(grade4ActiveReviewKey, id)
		}
		return nil, nil
	}
	return &ref, nil
}

func (s *Server) clearGrade4ActiveReview(id string) {
	if !s.grade4 || id == "" {
		return
	}
	_ = s.repo.DeleteServerSession(grade4ActiveReviewKey, id)
}

// A review shares the native active session and the existing exposure
// ledger. Reloading it must not reveal a second question for the same turn.
// Callers hold grade4QuizMu while reading or changing that ledger.
func (s *Server) resumeFamilyReview(w http.ResponseWriter, id string) bool {
	live, err := s.loadFamilyQuiz(id)
	if err != nil || live != nil {
		writeError(w, "Reopen your current check on Learn.", 409)
		return true
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		writeError(w, "Could not read saved work.", 500)
		return true
	}
	x, err := s.pendingFamilyReview(id, seen)
	if err != nil {
		writeError(w, "Could not reopen the check.", 500)
		return true
	}
	if x != nil {
		q, err := s.eng.GetCurrentQuestion(x.ReviewSession, id)
		if err != nil || q == nil || !q.FamilyCheck || q.Question != x.Question || q.AttemptID != x.ItemID {
			writeError(w, "Your check needs to reopen.", 409)
			return true
		}
		s.recordGrade4TaskLifecycle(id, "task_resumed", "review", "review", q.ConceptID, x.ReviewSession, q.Question, true)
		writeJSON(w, startSessionRes{
			StudentID:      id,
			SessionID:      x.ReviewSession,
			Question:       q,
			ReviewOutcomes: s.reviewSessionOutcomes(id, x.ReviewSession),
		})
		return true
	}
	ref, err := s.pendingGrade4Review(id)
	if err != nil {
		writeError(w, "Could not reopen the check.", 500)
		return true
	}
	if ref == nil {
		return false
	}
	q, err := s.eng.GetCurrentQuestion(ref.SessionID, id)
	if err != nil || q == nil || !q.IsReview || q.AttemptID != ref.AttemptID || q.Question != ref.Question {
		s.clearGrade4ActiveReview(id)
		return false
	}
	s.recordGrade4TaskLifecycle(id, "task_resumed", "review", "review", q.ConceptID, ref.SessionID, q.Question, true)
	writeJSON(w, startSessionRes{
		StudentID:      id,
		SessionID:      ref.SessionID,
		Question:       q,
		ReviewOutcomes: s.reviewSessionOutcomes(id, ref.SessionID),
	})
	return true
}

func (s *Server) pendingFamilyReview(id string, seen []lanternExposure) (*lanternExposure, error) {
	for i := len(seen) - 1; i >= 0; i-- {
		x := &seen[i]
		if x.ReviewSession == "" {
			continue
		}
		if x.Reported {
			return nil, nil
		}
		active, err := s.repo.GetActiveSession(x.ReviewSession)
		if err != nil {
			return nil, err
		}
		if active == nil || active.StudentID != id || !active.IsReview || active.Answered || active.AttemptID != x.ItemID {
			return nil, nil
		}
		return x, nil
	}
	return nil, nil
}

func (s *Server) rememberFamilyReview(id, session string, q *engine.Question) error {
	if q == nil {
		s.clearGrade4ActiveReview(id)
		return nil
	}
	if !s.grade4 && !q.FamilyCheck {
		return nil
	}
	active, err := s.repo.GetActiveSession(session)
	if err != nil {
		return err
	}
	if active == nil || active.StudentID != id || active.AttemptID != q.AttemptID || !active.IsReview || active.Question != q.Question {
		return fmt.Errorf("review question was not saved")
	}
	if s.grade4 {
		raw, err := json.Marshal(grade4ActiveReviewRef{
			SessionID: session,
			AttemptID: q.AttemptID,
			ConceptID: q.ConceptID,
			Question:  q.Question,
		})
		if err != nil {
			return err
		}
		if err := s.repo.UpsertServerSession(grade4ActiveReviewKey, id, string(raw), ""); err != nil {
			return err
		}
	}
	if !q.FamilyCheck {
		return nil
	}
	data, err := s.updatedLanternExposures(id, []lanternExposure{{ItemID: q.AttemptID, Question: q.Question, ReviewSession: session}})
	if err != nil {
		return err
	}
	return s.repo.UpsertServerSession(storage.QuizExposures, id, data, "")
}
