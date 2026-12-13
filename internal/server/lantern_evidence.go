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

func (s *Server) lanternReportHistory(id string) ([]storage.AttemptEntry, []lanternExposure, error) {
	attempts, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, nil, err
	}
	seen, err := s.lanternSeen(id)
	return attempts, seen, err
}

// A local clock can move backwards. Keep every saved row, but only use
// answers through the report time when choosing quiz and review examples.
func lanternRowsThrough(history []storage.AttemptEntry, now time.Time) (rows []storage.AttemptEntry, future bool) {
	for _, a := range history {
		if a.ConceptID != productConcept {
			continue
		}
		if a.Timestamp.After(now) {
			if a.Source == "quiz" || a.Source == "review" {
				future = true
			}
			continue
		}
		rows = append(rows, a)
	}
	return rows, future
}

func (s *Server) lanternEvidenceNotes(id string) ([]lanternDimensionNote, error) {
	history, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return nil, err
	}
	return lanternNotesAt(history, seen, time.Now().UTC()), nil
}

func lanternNotesAt(history []storage.AttemptEntry, seen []lanternExposure, now time.Time) []lanternDimensionNote {
	attempts, _ := lanternRowsThrough(history, now)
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
			if row.Source == "quiz" && quiz.LanternSkill(row.Question) == dim {
				note.Attempts++
			}
		}
		for _, ex := range seen {
			if quiz.LanternSkill(ex.Question) != dim {
				continue
			}
			if ex.Clue != nil && ex.HelpedAt <= now.UnixNano() {
				note.Helped++
			} else if ex.Clue == nil && ex.Correction != "" && ex.CorrectedAt <= now.UnixNano() {
				note.Corrections++
			}
		}
		if dim != quiz.Component || note.Attempts+note.Helped > 0 {
			notes = append(notes, note)
		}
	}
	return notes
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
	history, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	notes := lanternNotesAt(history, seen, now)
	decision, err := s.productDecisionFor(id)
	if err != nil {
		return nil, err
	}
	weekly, err := s.lanternWeeklyAt(id, history, seen, now)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"dimensions": notes, "weekly": weekly, "topics": grade4TopicCoverage(history, now)}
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
