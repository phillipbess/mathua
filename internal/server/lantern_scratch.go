package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

type scratchRequest struct {
	Scope    string  `json:"scope"`
	Item     string  `json:"item"`
	Text     *string `json:"text"`
	Revision uint64  `json:"revision"`
}

const grade4LessonScratchKind = "grade4_lesson_scratch"

type lessonScratchBook struct {
	Items map[string]*quiz.LanternScratch `json:"items"`
	Order []string                        `json:"order"`
}

func (s *Server) handleLessonScratch(w http.ResponseWriter, id string, req scratchRequest) {
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	book := lessonScratchBook{Items: map[string]*quiz.LanternScratch{}}
	if raw, _, found, err := s.repo.GetServerSession(grade4LessonScratchKind, id); err != nil {
		writeError(w, "Could not open working space.", 500)
		return
	} else if found && raw != "" {
		_ = json.Unmarshal([]byte(raw), &book)
		if book.Items == nil {
			book.Items = map[string]*quiz.LanternScratch{}
		}
	}
	field := book.Items[req.Item]
	updateScratch(w, req, &field, func() error {
		book.Items[req.Item] = field
		filtered := make([]string, 0, len(book.Order)+1)
		for _, k := range book.Order {
			if k != req.Item {
				filtered = append(filtered, k)
			}
		}
		filtered = append(filtered, req.Item)
		if len(filtered) > 12 {
			for _, old := range filtered[:len(filtered)-12] {
				delete(book.Items, old)
			}
			filtered = filtered[len(filtered)-12:]
		}
		book.Order = filtered
		data, err := json.Marshal(book)
		if err != nil {
			return err
		}
		return s.repo.UpsertServerSession(grade4LessonScratchKind, id, string(data), "")
	})
}

// An omitted text field reads the active draft. An explicit empty string
// clears it. Never store a draft against a client-provided profile or key.
func (s *Server) handleLanternScratch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !s.grade4 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, "POST required", 405)
		return
	}
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "Open your profile first.", 401)
		return
	}
	var req scratchRequest
	if decodeJSON(w, r, &req) != nil || req.Item == "" || len(req.Item) > 144 || (req.Text != nil && utf8.RuneCountInString(*req.Text) > 1000) {
		writeError(w, "Check the length of your working.", 400)
		return
	}
	switch req.Scope {
	case "lesson":
		s.handleLessonScratch(w, id, req)
	case "practice":
		s.lanternMu.Lock()
		defer s.lanternMu.Unlock()
		page, err := s.productPage(id)
		if err == nil && page.Step == "" {
			page, _, err = s.lanternPromptForMode(id, "")
		}
		if err != nil {
			writeError(w, "Could not open working space.", 500)
			return
		}
		shown := page.display()
		if !isNumericLanternStep(shown.Step) || req.Item != fmt.Sprintf("%s|%d|%d|%d", shown.Step, shown.Revision, shown.Rows, shown.Width) {
			writeError(w, "Reopen the current problem.", 409)
			return
		}
		updateScratch(w, req, &page.Scratch, func() error { return s.saveLanternPage(id, page) })
	case "review":
		s.grade4QuizMu.Lock()
		defer s.grade4QuizMu.Unlock()
		seen, err := s.lanternSeen(id)
		if err != nil {
			writeError(w, "Could not read working space.", 500)
			return
		}
		x, err := s.pendingFamilyReview(id, seen)
		if err != nil {
			writeError(w, "Could not read the current question.", 500)
			return
		}
		if x == nil || x.ItemID != req.Item {
			writeError(w, "Reopen the current review.", 409)
			return
		}
		updateScratch(w, req, &x.Scratch, func() error { return s.saveReviewScratch(id, seen) })
	default:
		writeError(w, "Unknown task.", 400)
	}
}

func updateScratch(w http.ResponseWriter, req scratchRequest, field **quiz.LanternScratch, store func() error) {
	if *field == nil {
		*field = &quiz.LanternScratch{}
	}
	note := *field
	if req.Text != nil && *req.Text != note.Text {
		if req.Revision != note.Revision {
			writeError(w, "Reopen the current question.", 409)
			return
		}
		note.Text = *req.Text
		note.Revision++
		if err := store(); err != nil {
			writeError(w, "Could not save your working.", 500)
			return
		}
	}
	writeJSON(w, note)
}

func (s *Server) saveReviewScratch(id string, seen []lanternExposure) error {
	data, err := json.Marshal(seen)
	if err != nil {
		return err
	}
	return s.repo.UpsertServerSession(storage.QuizExposures, id, string(data), "")
}

func (s *Server) clearReviewScratch(id, item string) error {
	seen, err := s.lanternSeen(id)
	if err != nil {
		return err
	}
	for i := len(seen) - 1; i >= 0; i-- {
		if seen[i].ItemID == item && seen[i].Scratch != nil {
			seen[i].Scratch = nil
			return s.saveReviewScratch(id, seen)
		}
	}
	return nil
}
