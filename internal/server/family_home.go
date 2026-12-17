package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
)

const grade4LessonBookmark = "grade4_lesson_progress"

type grade4PendingQuestion struct {
	Question        string `json:"question"`
	AnswerHint      string `json:"answer_hint,omitempty"`
	AnswerInputMode string `json:"answer_input_mode,omitempty"`
	GradingType     string `json:"grading_type,omitempty"`
	KPOrdinal       int    `json:"kp_ordinal,omitempty"`
}

type grade4LessonBookmarkState struct {
	ConceptID       string                 `json:"concept_id"`
	KPIndex         int                    `json:"kp_index"`
	Consecutive     int                    `json:"consecutive"`
	Answered        int                    `json:"answered"`
	Correct         int                    `json:"correct"`
	PendingQuestion *grade4PendingQuestion `json:"pending_question,omitempty"`
	Draft           string                 `json:"draft,omitempty"`
	ClientSeq       int64                  `json:"client_seq,omitempty"`
	Cleared         bool                   `json:"cleared,omitempty"`
	UpdatedAt       string                 `json:"updated_at,omitempty"`
}

func (s *Server) loadGrade4LessonRecord(id string) (*grade4LessonBookmarkState, error) {
	raw, _, found, err := s.repo.GetServerSession(grade4LessonBookmark, id)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return nil, err
	}
	var st grade4LessonBookmarkState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, nil
	}
	return &st, nil
}

func (s *Server) loadGrade4LessonState(id string) (*grade4LessonBookmarkState, error) {
	st, err := s.loadGrade4LessonRecord(id)
	if err != nil || st == nil || st.Cleared {
		return nil, err
	}
	hasPending := st.PendingQuestion != nil && strings.TrimSpace(st.PendingQuestion.Question) != ""
	if st.ConceptID == "" || st.ConceptID == productConcept || (st.KPIndex <= 0 && st.Answered <= 0 && !hasPending) {
		return nil, nil
	}
	return st, nil
}

func (s *Server) handleGrade4LessonState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.grade4LessonMu.Lock()
	defer s.grade4LessonMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		rec, err := s.loadGrade4LessonRecord(id)
		if err != nil {
			writeError(w, "Could not load saved lesson position.", http.StatusInternalServerError)
			return
		}
		wantConcept := strings.TrimSpace(r.URL.Query().Get("concept"))
		if rec == nil || rec.Cleared {
			resp := map[string]any{"active": false}
			if rec != nil && rec.ClientSeq > 0 && (wantConcept == "" || rec.ConceptID == wantConcept) {
				resp["client_seq"] = rec.ClientSeq
			}
			writeJSON(w, resp)
			return
		}
		hasPending := rec.PendingQuestion != nil && strings.TrimSpace(rec.PendingQuestion.Question) != ""
		if rec.ConceptID == "" || rec.ConceptID == productConcept || (rec.KPIndex <= 0 && rec.Answered <= 0 && !hasPending) || (wantConcept != "" && rec.ConceptID != wantConcept) {
			writeJSON(w, map[string]any{"active": false})
			return
		}
		writeJSON(w, map[string]any{"active": true, "state": rec})
	case http.MethodPost:
		var req grade4LessonBookmarkState
		if decodeJSON(w, r, &req) != nil {
			writeError(w, "Invalid lesson state.", http.StatusBadRequest)
			return
		}
		req.ConceptID = strings.TrimSpace(req.ConceptID)
		if req.ConceptID == "" || req.ConceptID == productConcept || s.eng.GetDAG().Concept(req.ConceptID) == nil {
			writeError(w, "Unknown lesson.", http.StatusBadRequest)
			return
		}
		if req.KPIndex < 0 {
			req.KPIndex = 0
		}
		if req.Consecutive < 0 {
			req.Consecutive = 0
		}
		if req.Answered < 0 {
			req.Answered = 0
		}
		if req.Correct < 0 {
			req.Correct = 0
		}
		if req.Correct > req.Answered {
			req.Correct = req.Answered
		}
		if req.ClientSeq < 0 {
			req.ClientSeq = 0
		}
		if req.PendingQuestion != nil {
			req.PendingQuestion.Question = strings.TrimSpace(req.PendingQuestion.Question)
			if req.PendingQuestion.Question == "" {
				req.PendingQuestion = nil
			} else if len(req.PendingQuestion.Question) > 4000 {
				req.PendingQuestion.Question = req.PendingQuestion.Question[:4000]
			}
		}
		if len(req.Draft) > 200 {
			req.Draft = req.Draft[:200]
		}
		if req.PendingQuestion == nil {
			req.Draft = ""
		}
		if req.KPIndex == 0 && req.Answered == 0 && req.PendingQuestion == nil {
			writeJSON(w, map[string]any{"saved": false})
			return
		}
		prev, err := s.loadGrade4LessonRecord(id)
		if err != nil {
			writeError(w, "Could not load saved lesson position.", http.StatusInternalServerError)
			return
		}
		if prev != nil && prev.ConceptID == req.ConceptID {
			if prev.Cleared {
				if req.ClientSeq > 0 && prev.ClientSeq > 0 && req.ClientSeq <= prev.ClientSeq {
					writeJSON(w, map[string]any{"saved": false, "stale": true})
					return
				}
			} else {
				posRegressed := req.KPIndex < prev.KPIndex ||
					(req.KPIndex == prev.KPIndex && req.Answered < prev.Answered) ||
					(req.KPIndex == prev.KPIndex && req.Answered == prev.Answered && req.Correct < prev.Correct)
				seqRegressed := req.ClientSeq > 0 && prev.ClientSeq > 0 && req.ClientSeq < prev.ClientSeq
				if posRegressed || seqRegressed {
					writeJSON(w, map[string]any{"saved": false, "stale": true, "state": prev})
					return
				}
			}
			if req.ClientSeq == 0 && prev.ClientSeq > 0 {
				req.ClientSeq = prev.ClientSeq
			}
		}
		req.Cleared = false
		req.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		raw, err := json.Marshal(req)
		if err != nil {
			writeError(w, "Could not encode lesson state.", http.StatusInternalServerError)
			return
		}
		if err := s.repo.UpsertServerSession(grade4LessonBookmark, id, string(raw), ""); err != nil {
			writeError(w, "Could not save lesson state.", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"saved": true, "state": req})
	case http.MethodDelete:
		wantConcept := strings.TrimSpace(r.URL.Query().Get("concept"))
		var reqSeq int64
		if rawSeq := strings.TrimSpace(r.URL.Query().Get("client_seq")); rawSeq != "" {
			if parsed, perr := strconv.ParseInt(rawSeq, 10, 64); perr == nil && parsed > 0 {
				reqSeq = parsed
			}
		}
		prev, _ := s.loadGrade4LessonRecord(id)
		if wantConcept != "" && prev != nil && !prev.Cleared && prev.ConceptID != wantConcept {
			writeJSON(w, map[string]any{"cleared": false})
			return
		}
		tombConcept := wantConcept
		if tombConcept == "" && prev != nil {
			tombConcept = prev.ConceptID
		}
		if reqSeq > 0 && prev != nil && !prev.Cleared && prev.ConceptID == tombConcept && reqSeq < prev.ClientSeq {
			writeJSON(w, map[string]any{"cleared": false, "stale": true})
			return
		}
		tombSeq := reqSeq
		if prev != nil && prev.ConceptID == tombConcept && prev.ClientSeq > tombSeq {
			tombSeq = prev.ClientSeq
		}
		if tombSeq > 0 && tombConcept != "" {
			tomb := grade4LessonBookmarkState{
				ConceptID: tombConcept,
				ClientSeq: tombSeq,
				Cleared:   true,
				UpdatedAt: time.Now().UTC().Format(time.RFC3339),
			}
			if raw, merr := json.Marshal(tomb); merr == nil {
				_ = s.repo.UpsertServerSession(grade4LessonBookmark, id, string(raw), "")
				writeJSON(w, map[string]any{"cleared": true})
				return
			}
		}
		_ = s.repo.DeleteServerSession(grade4LessonBookmark, id)
		writeJSON(w, map[string]any{"cleared": true})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Require the same authenticated learner on every placement operation.
// Keep duplicate Begin clicks and a late answer from racing /goal/plan.
func (s *Server) familyPlacement(next http.HandlerFunc) http.HandlerFunc {
	return s.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		s.grade4PlacementMu.Lock()
		defer s.grade4PlacementMu.Unlock()
		next(w, r)
	})
}

func (s *Server) familyPlacementID(id string) (string, error) {
	local, ok := s.repo.(interface{ LatestDiagnosticID(string) (string, error) })
	if !ok {
		return "", nil
	}
	return local.LatestDiagnosticID(id)
}

// A saved activity is a continuation, not an alternate recommendation.
// Keep the native head intact and never include IDs, grades, solutions,
// typed answers or a private method on the arrival screen.
type familyHome struct {
	Resume  string `json:"resume,omitempty"`
	Href    string `json:"href,omitempty"`
	Title   string `json:"title,omitempty"`
	Lit     bool   `json:"lit,omitempty"`
	Waiting bool   `json:"waiting,omitempty"`
	Guided  bool   `json:"guided,omitempty"`
}

func (s *Server) writeFamilyHome(w http.ResponseWriter, id string, rec scheduler.RecommendationResponse) {
	w.Header().Set("Cache-Control", "private, no-store")
	view, err := s.homeFor(id, rec.Primary)
	if err != nil {
		writeError(w, "We could not reopen your work. Please try again.", 503)
		return
	}
	writeJSON(w, struct {
		scheduler.RecommendationResponse
		Family familyHome `json:"family"`
	}{rec, view})
}

func (s *Server) homeFor(id string, head *scheduler.Recommendation) (familyHome, error) {
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	var view familyHome
	p, err := s.productPage(id)
	if err != nil {
		return view, err
	}
	view.Lit = p.Wall23Done || p.Step == "wall23-done" || p.Step == "done" || p.Step == "transfer-done" || p.Step == "context-done" || p.Step == "stretch-done"
	active, err := s.loadFamilyQuiz(id)
	if errors.Is(err, errQuizBookmark) {
		// The normal quiz opener owns recovery of a damaged bookmark.
		view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
		return view, nil
	}
	if err != nil {
		return view, err
	}
	if active != nil {
		view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
		if check := active.Lantern; check != nil {
			view.Guided = check.Guided
			if !check.Mixed {
				view.Resume, view.Href = "lesson", lanternCheckHref+"&resume=1"
			}
		} else {
			view.Guided = productPractice(active) != nil
		}
		return view, nil
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return view, err
	}
	pending, err := s.pendingFamilyReview(id, seen)
	if err != nil {
		return view, err
	}
	if pending != nil {
		view.Resume, view.Href = "review", "/review?resume=1"
		return view, nil
	}
	if sid, err := s.familyPlacementID(id); err != nil {
		return view, err
	} else if sid != "" {
		view.Resume, view.Href = "placement", "/onboard"
		return view, nil
	}
	if dim, err := s.pendingLessonCheck(id, head, seen); err != nil {
		return view, err
	} else if dim != "" {
		view.Resume, view.Href = "followup", lanternCheckHref
		return view, nil
	}
	if head == nil || head.ID == "diagnostic" || head.ID == "paused" || head.ID == "graph" {
		return view, nil
	}
	if head.Kind == scheduler.KindReview && head.ConceptID == productConcept {
		next, err := quiz.ReviewProduct(s.repo, id)
		view.Waiting = next == nil
		return view, err
	}
	if head.Kind != scheduler.KindPractice && head.Kind != scheduler.KindLearn {
		return view, nil
	}
	switch p.Step {
	case "", "return", "quiz", "pause", "done", "wall23-done", "context-done", "transfer-done", "stretch-done":
	default:
		// Continue a live, eligible wall even when the next new lesson
		// has changed. Never displace a due review, quiz or prerequisite.
		if head.ConceptID == productConcept {
			view.Resume, view.Href = "practice", head.Action.Href
		} else if head.Kind == scheduler.KindLearn || head.Reason != scheduler.ReasonPrerequisite {
			// A new lesson may itself be a prerequisite for a later
			// topic. Eligibility tells us whether this wall is locked.
			el, err := s.eng.EligibilityFor(id, productConcept)
			if err != nil {
				return view, err
			}
			if el.Eligible && el.State != "mastered" && el.State != "due_for_review" {
				view.Resume, view.Href = "practice", productLearnHref
			}
		}
	}
	if view.Resume == "" && (head.Kind == scheduler.KindLearn || head.Reason != scheduler.ReasonPrerequisite) {
		s.grade4LessonMu.Lock()
		st, err := s.loadGrade4LessonState(id)
		s.grade4LessonMu.Unlock()
		if err != nil {
			return view, err
		} else if st != nil && (st.KPIndex > 0 || st.Answered > 0 || strings.TrimSpace(st.Draft) != "") {
			el, err := s.eng.EligibilityFor(id, st.ConceptID)
			if err != nil {
				return view, err
			}
			if el.Eligible && el.State != "mastered" && el.State != "due_for_review" {
				view.Resume = "study"
				view.Href = "/learn?concept=" + st.ConceptID
				if c := s.eng.GetDAG().Concept(st.ConceptID); c != nil {
					view.Title = c.Label
				}
			} else {
				s.grade4LessonMu.Lock()
				cur, curErr := s.loadGrade4LessonRecord(id)
				if curErr == nil && cur != nil && !cur.Cleared && cur.ConceptID == st.ConceptID {
					if cur.ClientSeq > 0 {
						tomb := grade4LessonBookmarkState{
							ConceptID: cur.ConceptID,
							ClientSeq: cur.ClientSeq,
							Cleared:   true,
							UpdatedAt: time.Now().UTC().Format(time.RFC3339),
						}
						if raw, merr := json.Marshal(tomb); merr == nil {
							_ = s.repo.UpsertServerSession(grade4LessonBookmark, id, string(raw), "")
						}
					} else {
						_ = s.repo.DeleteServerSession(grade4LessonBookmark, id)
					}
				}
				s.grade4LessonMu.Unlock()
			}
		}
	}
	return view, nil
}
