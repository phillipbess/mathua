package server

import (
	"errors"
	"net/http"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
)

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
	return view, nil
}
