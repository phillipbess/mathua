package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/storage"
)

type familyLearnerSummary struct {
	StudentID   string `json:"student_id"`
	ProfileCode string `json:"profile_code"`
	Name        string `json:"name"`
	Attempts    int    `json:"attempts"`
	RecentTopic string `json:"recent_topic,omitempty"`
	LastActive  string `json:"last_active,omitempty"`
	HasProgress bool   `json:"has_progress"`
	HasPending  bool   `json:"has_pending"`
}

// familyProfileCode derives a stable, non-private short tag from student_id so
// parents can tell apart matching Guest profiles across refreshes and row
// reorderings without exposing raw identifiers.
func familyProfileCode(studentID string) string {
	sum := sha256.Sum256([]byte("nightfall-profile-tag:" + studentID))
	return fmt.Sprintf("%02X%02X", sum[0], sum[1])
}

func (s *Server) isRecoverableFamilyLearner(studentID string) (*storage.Student, bool, error) {
	sid := strings.TrimSpace(studentID)
	if sid == "" {
		return nil, false, nil
	}
	st, err := s.repo.GetStudent(sid)
	if err != nil || st == nil {
		return nil, false, err
	}
	role, err := s.repo.GetStudentRole(sid)
	if err != nil {
		return nil, false, err
	}
	if role != storage.RoleStudent {
		return nil, false, nil
	}
	if st.PasswordHash != "" || strings.TrimSpace(st.Email) != "" || strings.TrimSpace(st.Username) != "" || strings.TrimSpace(st.GoogleID) != "" {
		return nil, false, nil
	}
	ids, err := s.repo.ListIdentities(sid)
	if err != nil {
		return nil, false, err
	}
	if len(ids) > 0 {
		return nil, false, nil
	}
	return st, true, nil
}

func (s *Server) handleFamilyLearners(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !s.grade4 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	actor, _ := r.Context().Value(authStudentKey{}).(string)
	if actor == "" || r.Context().Value(authRoleKey{}) != storage.RoleOwner {
		writeError(w, "Parent access required.", http.StatusForbidden)
		return
	}
	users, err := s.repo.SearchAdminUsers("", 200, 0)
	if err != nil {
		writeError(w, "Could not list learner profiles.", http.StatusInternalServerError)
		return
	}
	learners := make([]familyLearnerSummary, 0, len(users))
	for _, u := range users {
		if u.Role != storage.RoleStudent {
			continue
		}
		st, ok, err := s.isRecoverableFamilyLearner(u.ID)
		if err != nil {
			writeError(w, "Could not verify learner profiles.", http.StatusInternalServerError)
			return
		}
		if !ok || st == nil {
			continue
		}
		attempts, err := s.repo.GetAttemptsForStudent(st.ID)
		if err != nil {
			writeError(w, "Could not read learner activity.", http.StatusInternalServerError)
			return
		}
		progress, err := s.repo.GetAllProgress(st.ID)
		if err != nil {
			writeError(w, "Could not read learner progress.", http.StatusInternalServerError)
			return
		}
		var latest time.Time
		var latestAttemptAt time.Time
		var latestConceptID string
		for _, a := range attempts {
			if a.Timestamp.After(latest) {
				latest = a.Timestamp
			}
			if a.ConceptID != "" && (latestConceptID == "" || !a.Timestamp.Before(latestAttemptAt)) {
				latestAttemptAt = a.Timestamp
				latestConceptID = a.ConceptID
			}
		}
		for _, p := range progress {
			if p != nil && p.LastAttempted != nil && p.LastAttempted.After(latest) {
				latest = *p.LastAttempted
			}
		}
		hasPending := false
		if store, err := s.loadGrade4LessonStore(st.ID); err == nil && store != nil {
			for _, rec := range store.Concepts {
				if isActiveGrade4Bookmark(rec) {
					hasPending = true
					break
				}
			}
		}
		if !hasPending {
			_, _, hasPending, _ = s.repo.GetServerSession(storage.QuizBookmark, st.ID)
		}
		if !hasPending {
			if raw, _, found, err := s.repo.GetServerSession(lanternBookmark, st.ID); err == nil && found {
				var p lanternPage
				if json.Unmarshal([]byte(raw), &p) == nil {
					switch p.Step {
					case "", "done", "return", "wall23-done", "transfer-done", "context-done", "stretch-done":
					default:
						hasPending = true
					}
				}
			}
		}
		hasProgress := len(attempts) > 0 || len(progress) > 0 || hasPending
		if latest.IsZero() && !st.CreatedAt.IsZero() {
			latest = st.CreatedAt
		}
		name := strings.TrimSpace(st.Name)
		if name == "" {
			name = "Learner"
		}
		recentTopic := ""
		if latestConceptID != "" && s.eng != nil && s.eng.GetDAG() != nil {
			if c := s.eng.GetDAG().Concept(latestConceptID); c != nil {
				recentTopic = strings.TrimSpace(c.Label)
			}
		}
		item := familyLearnerSummary{
			StudentID:   st.ID,
			ProfileCode: familyProfileCode(st.ID),
			Name:        name,
			Attempts:    len(attempts),
			RecentTopic: recentTopic,
			HasProgress: hasProgress,
			HasPending:  hasPending,
		}
		if !latest.IsZero() {
			item.LastActive = latest.UTC().Format(time.RFC3339)
		}
		learners = append(learners, item)
	}
	sort.Slice(learners, func(i, j int) bool {
		if learners[i].HasProgress != learners[j].HasProgress {
			return learners[i].HasProgress
		}
		if learners[i].Attempts != learners[j].Attempts {
			return learners[i].Attempts > learners[j].Attempts
		}
		if learners[i].LastActive != learners[j].LastActive {
			return learners[i].LastActive > learners[j].LastActive
		}
		return learners[i].StudentID < learners[j].StudentID
	})
	writeJSON(w, map[string]any{"learners": learners})
}

func (s *Server) handleFamilyRecover(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !s.grade4 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	actor, _ := r.Context().Value(authStudentKey{}).(string)
	if actor == "" || r.Context().Value(authRoleKey{}) != storage.RoleOwner {
		writeError(w, "Parent access required.", http.StatusForbidden)
		return
	}
	var req struct {
		StudentID string `json:"student_id"`
	}
	if decodeJSON(w, r, &req) != nil || strings.TrimSpace(req.StudentID) == "" {
		writeError(w, "Choose a learner profile.", http.StatusBadRequest)
		return
	}
	sid := strings.TrimSpace(req.StudentID)
	st, ok, err := s.isRecoverableFamilyLearner(sid)
	if err != nil {
		writeError(w, "Could not verify learner profile.", http.StatusInternalServerError)
		return
	}
	if !ok || st == nil {
		writeError(w, "Only saved learner profiles can be restored here.", http.StatusForbidden)
		return
	}
	token, err := auth.IssueGuestToken(st.ID)
	if err != nil {
		writeError(w, "Could not restore learner session.", http.StatusInternalServerError)
		return
	}
	if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
		ActorID:    actor,
		Action:     "family_recover",
		EntityType: "learner_profile",
		EntityID:   st.ID,
	}); err != nil {
		writeError(w, "Could not record profile recovery.", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"student_id": st.ID,
		"name":       st.Name,
		"token":      token,
	})
}
