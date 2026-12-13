package server

import (
	"net/http"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// A projection of the learner's own attempt rows. Read separately from
// the learner flow and never attach this material to a share link.
type lanternDimensionNote struct {
	Dimension   quiz.LanternDimension `json:"dimension"`
	Status      string                `json:"status"`
	Attempts    int                   `json:"attempts"`
	Helped      int                   `json:"helped"`
	Corrections int                   `json:"corrections"`
	Question    string                `json:"question,omitempty"`
	Date        string                `json:"date,omitempty"`
	First       string                `json:"first,omitempty"`
}

func (s *Server) lanternEvidenceNotes(id string) ([]lanternDimensionNote, error) {
	attempts, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, err
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return nil, err
	}
	evidence := quiz.EvidenceForLantern(attempts)
	var notes []lanternDimensionNote
	for _, dim := range []quiz.LanternDimension{quiz.Calculation, quiz.Reasoning, quiz.Application, quiz.Component} {
		note := lanternDimensionNote{Dimension: dim, Status: "unknown"}
		if latest, found := evidence[dim]; found {
			note.Question = parentQuestion(latest.Question)
			note.First = latest.Answer
			if !latest.Timestamp.IsZero() {
				note.Date = latest.Timestamp.UTC().Format(time.DateOnly)
			}
			note.Status = "missed"
			if latest.Correct {
				note.Status = "demonstrated"
			}
		}
		for _, row := range attempts {
			if row.ConceptID == productConcept && row.Source == "quiz" && quiz.LanternSkill(row.Question) == dim {
				note.Attempts++
			}
		}
		for _, ex := range seen {
			if quiz.LanternSkill(ex.Question) != dim {
				continue
			}
			if ex.Clue != nil {
				note.Helped++
			} else if ex.Correction != "" {
				note.Corrections++
			}
		}
		if dim != quiz.Component || note.Attempts+note.Helped > 0 {
			notes = append(notes, note)
		}
	}
	return notes, nil
}

func (s *Server) handleLanternEvidence(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		writeError(w, "POST required", 405)
		return
	}
	var req struct {
		StudentID string `json:"student_id"`
	}
	if decodeJSON(w, r, &req) != nil || req.StudentID == "" {
		writeError(w, "Choose a profile.", 400)
		return
	}
	if student, err := s.repo.GetStudent(req.StudentID); err != nil || student == nil {
		writeError(w, "Profile unavailable.", 404)
		return
	}
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	body, err := s.familyRecord(req.StudentID, r.Context().Value(authRoleKey{}) == storage.RoleOwner)
	if err != nil {
		writeError(w, "Could not read progress.", 500)
		return
	}
	writeJSON(w, body)
}

func (s *Server) familyRecord(id string, owner bool) (map[string]any, error) {
	notes, err := s.lanternEvidenceNotes(id)
	if err != nil {
		return nil, err
	}
	decision, err := s.productDecisionFor(id)
	if err != nil {
		return nil, err
	}
	weekly, err := s.lanternWeekly(id)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"dimensions": notes, "weekly": weekly}
	if decision != nil {
		body["decision"] = decision
	}
	if owner {
		controls, err := s.familyControls(id)
		if err != nil {
			return nil, err
		}
		body["controls"] = controls
	}
	return body, nil
}
