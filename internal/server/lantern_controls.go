package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/storage"
)

type parentControls struct {
	PausedUntil     string `json:"paused_until,omitempty"`
	PlacementSeeded bool   `json:"placement_seeded,omitempty"`
}

func isFuturePauseDate(raw string) bool {
	end, err := time.ParseInLocation(time.DateOnly, raw, time.Local)
	if err != nil {
		return false
	}
	now := time.Now().In(time.Local)
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	return end.After(today)
}

func (s *Server) familyPauseDate(id string) (string, error) {
	raw, err := s.repo.GetSettings(id)
	if err != nil {
		return "", err
	}
	var settings struct {
		Until string `json:"pause_until"`
	}
	if err = json.Unmarshal([]byte(raw), &settings); err != nil {
		return "", err
	}
	if !isFuturePauseDate(settings.Until) {
		return "", nil
	}
	return settings.Until, nil
}

func (s *Server) familyControls(id string) (parentControls, error) {
	var state parentControls
	date, err := s.familyPauseDate(id)
	if err != nil {
		return state, err
	}
	state.PausedUntil = date
	p, err := s.repo.GetProgress(id, productConcept)
	if err != nil {
		return state, err
	}
	state.PlacementSeeded = p != nil && p.PlacementSeeded && p.Attempts == 0 && p.LastAttempted == nil && p.MasteredAt == nil && p.LastReviewed == nil
	return state, nil
}

func (s *Server) handleLanternControls(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		writeError(w, "POST required", 405)
		return
	}
	actor, _ := r.Context().Value(authStudentKey{}).(string)
	if actor == "" || r.Context().Value(authRoleKey{}) != storage.RoleOwner {
		writeError(w, "Parent access required.", 403)
		return
	}
	var req struct {
		ID     string `json:"student_id"`
		Action string `json:"action"`
		Until  string `json:"until"`
	}
	if decodeJSON(w, r, &req) != nil || req.ID == "" {
		writeError(w, "Choose a profile.", 400)
		return
	}
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	if student, err := s.repo.GetStudent(req.ID); err != nil || student == nil {
		writeError(w, "Profile unavailable.", 404)
		return
	}
	var action string
	switch req.Action {
	case "export":
		body, history, seen, rec, now, err := s.familyRecordWithDiag(req.ID, true)
		if err != nil {
			writeError(w, "Could not read the record.", 500)
			return
		}
		if diag, err := s.familyDiagnostics(req.ID, history, seen, rec, now); err == nil && diag != nil {
			body["diagnostics"] = diag
			topics, _ := body["topics"].([]reviewedTopicSummary)
			strands, _ := body["strands"].([]grade4StrandSummary)
			courseWeekly, _ := body["course_weekly"].(*grade4CourseWeekly)
			var dag *concepts.DAG
			if s.eng != nil {
				dag = s.eng.GetDAG()
			}
			if sum := summarizeGrade4ExportData(topics, diag, strands, courseWeekly, history, dag, now); sum != nil {
				body["summary"] = sum
			}
		}
		// Export the learning record only. Account details, answer keys,
		// learner identifiers and upcoming decision prompts never leave storage.
		if d, ok := body["decision"].(*productDecision); ok && d != nil {
			d.Question = ""
			d.First = ""
		}
		if _, err = s.repo.RecordAdminAudit(storage.AdminAuditRecord{ActorID: actor, Action: storage.ActionFamilyExport, EntityType: "lesson_progress", EntityID: req.ID}); err != nil {
			writeError(w, "Could not record the export.", 500)
			return
		}
		writeJSON(w, body)
		return
	case "pause":
		if !isFuturePauseDate(req.Until) {
			writeError(w, "Choose a future date.", 400)
			return
		}
		action = storage.ActionFamilyPause
	case "resume":
		action = storage.ActionFamilyResume
	case "clear_placement":
		action = storage.ActionFamilyPlacement
	default:
		writeError(w, "Unknown control.", 400)
		return
	}
	repo, ok := s.repo.(storage.FamilyControlStore)
	if !ok {
		writeError(w, "Parent controls unavailable.", 503)
		return
	}
	err := repo.SetFamilyControl(actor, req.ID, productConcept, action, req.Until)
	if errors.Is(err, storage.ErrFamilyConflict) {
		writeError(w, "Check this profile again. Saved work has been preserved.", 409)
		return
	}
	if err != nil {
		writeError(w, "No changes saved.", 500)
		return
	}
	// Refresh the same snapshot as opening the report. A new weekly next
	// step alone leaves the previous Ask at home advice on screen.
	if s.grade4 {
		if record, readErr := s.familyRecord(req.ID, true); readErr == nil {
			writeJSON(w, record)
			return
		}
	}
	controls, err := s.familyControls(req.ID)
	if err != nil {
		writeError(w, "Please reopen this record.", 500)
		return
	}
	response := map[string]any{"controls": controls}
	if current, err := s.lanternWeekly(req.ID); err == nil {
		response["weekly"] = current
	}
	writeJSON(w, response)
}

// Pausing affects starts and grading, including a bookmarked route. A child
// can still save a draft, sign out or report a problem while paused.
func (s *Server) pausedFamilyTask(w http.ResponseWriter, r *http.Request, id string) bool {
	if !s.grade4 || id == "" {
		return false
	}
	path := r.URL.Path
	switch path {
	case "/api/goal/plan", "/api/study/scratch", "/api/quiz/session", "/api/quiz/answer", "/api/quiz/skip",
		"/api/study/answer", "/api/study/lantern", "/api/reviews/session", "/api/reviews/answer",
		"/api/timed-quiz/session", "/api/timed-quiz/answer":
	default:
		if !strings.HasPrefix(path, "/api/goal/diagnostic") && !(strings.HasPrefix(path, "/api/lessons/") && (strings.HasSuffix(path, "/practice") || strings.HasSuffix(path, "/kp"))) {
			return false
		}
	}
	date, err := s.familyPauseDate(id)
	if err != nil {
		writeError(w, "Could not check your learning settings.", 500)
		return true
	}
	if date == "" {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":        "Lessons are paused. Your work is saved.",
		"code":         "FAMILY_PAUSED",
		"paused_until": date,
	})
	return true
}

func (s *Server) keepFamilyPause(id string, settings map[string]any) error {
	for k := range settings {
		if strings.EqualFold(k, "pause_until") {
			delete(settings, k)
		}
	}
	date, err := s.familyPauseDate(id)
	if date != "" {
		settings["pause_until"] = date
	}
	return err
}
