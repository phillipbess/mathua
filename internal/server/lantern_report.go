package server

import (
	"errors"

	"github.com/chuma-beep/mathua/internal/storage"
)

// The native report is already saved. Never trust the client to identify
// the owner, retire another question or silently reverse an existing score.
// The same lock serializes submissions, drafts, reports and reopen.
func (s *Server) holdReportedProblem(id string, req reportCreateReq) (bool, error) {
	if req.SessionID == "" || req.AttemptID == "" || req.Question == "" {
		return false, nil
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return false, err
	}
	for _, x := range seen {
		if x.ItemID != req.AttemptID || x.Question != req.Question || x.Clue != nil || x.Correction != "" {
			continue
		}
		if req.Source == "review" && x.ReviewSession == req.SessionID {
			if x.Reported {
				return true, nil
			}
			current, err := s.eng.GetCurrentQuestion(req.SessionID, id)
			if err != nil || current == nil || !current.FamilyCheck || current.AttemptID != x.ItemID || current.Question != x.Question {
				return false, err
			}
			x.Reported = true
			ledger, err := s.updatedLanternExposures(id, []lanternExposure{x})
			if err != nil {
				return false, err
			}
			err = s.eng.HoldFamilyReview(id, req.SessionID, x.ItemID, ledger)
			return err == nil, err
		}
		if req.Source != "quiz" || x.ReviewSession != "" {
			continue
		}
		q, err := s.loadFamilyQuiz(id)
		if err != nil || q == nil || q.ID != req.SessionID || q.StudentID != id || q.LastProblem == nil || q.LastProblem.Question != x.Question || q.LastConceptID != productConcept {
			return false, err
		}
		if c := q.Lantern; c != nil {
			if c.ItemID != x.ItemID || c.AfterMiss || c.Guided {
				return false, nil
			}
		} else if q.WorkID != x.ItemID || q.Product == nil || productPractice(q) != nil {
			return false, nil
		}
		store, ok := s.repo.(storage.QuizCheckpointStore)
		if !ok {
			return false, errors.New("quiz storage unavailable")
		}
		x.Reported = true
		ledger, err := s.updatedLanternExposures(id, []lanternExposure{x})
		if err != nil {
			return false, err
		}
		// This is not a quiz completion. Preserve every earlier attempt
		// and leave the earned quiz opportunity available on Learn.
		if err = store.SaveQuizCheckpoint(id, storage.QuizCheckpoint{Exposures: ledger}); err != nil {
			return false, err
		}
		s.forgetQuiz(q)
		return true, nil
	}
	return false, nil
}
