package server

import (
	"net/http"

	"github.com/chuma-beep/mathua/internal/quiz"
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
	byQuestion := map[string]quiz.LanternDimension{}
	for _, f := range quiz.LanternForms {
		byQuestion[f.Prompt()] = f.Dimension
	}
	var notes []lanternDimensionNote
	for _, dim := range []quiz.LanternDimension{quiz.Calculation, quiz.Reasoning, quiz.Application} {
		note := lanternDimensionNote{Dimension: dim, Status: "unknown"}
		if latest, found := evidence[dim]; found {
			note.Question = latest.Question
			note.First = latest.Answer
			note.Status = "missed"
			if latest.Correct {
				note.Status = "demonstrated"
			}
		}
		for _, row := range attempts {
			if row.ConceptID == productConcept && row.Source == "quiz" && byQuestion[row.Question] == dim {
				note.Attempts++
			}
		}
		for _, ex := range seen {
			if byQuestion[ex.Question] != dim {
				continue
			}
			if ex.Clue != nil {
				note.Helped++
			} else if ex.Correction != "" {
				note.Corrections++
			}
		}
		notes = append(notes, note)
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
	notes, err := s.lanternEvidenceNotes(req.StudentID)
	if err != nil {
		writeError(w, "Could not read progress.", 500)
		return
	}
	writeJSON(w, map[string]any{"dimensions": notes})
}
