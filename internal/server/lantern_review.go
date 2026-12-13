package server

import (
	"fmt"
	"net/http"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/storage"
)

const waitForFreshReview = "Your work is saved. We need a fresh question before we check this skill again."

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
	if x == nil {
		return false
	}
	q, err := s.eng.GetCurrentQuestion(x.ReviewSession, id)
	if err != nil || q == nil || !q.FamilyCheck || q.Question != x.Question || q.AttemptID != x.ItemID {
		writeError(w, "Your check needs to reopen.", 409)
		return true
	}
	writeJSON(w, startSessionRes{StudentID: id, SessionID: x.ReviewSession, Question: q})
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
	if q == nil || !q.FamilyCheck {
		return nil
	}
	active, err := s.repo.GetActiveSession(session)
	if err != nil {
		return err
	}
	if active == nil || active.StudentID != id || active.AttemptID != q.AttemptID || !active.IsReview || active.Question != q.Question {
		return fmt.Errorf("review question was not saved")
	}
	data, err := s.updatedLanternExposures(id, []lanternExposure{{ItemID: q.AttemptID, Question: q.Question, ReviewSession: session}})
	if err != nil {
		return err
	}
	return s.repo.UpsertServerSession(storage.QuizExposures, id, data, "")
}
