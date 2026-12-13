package server

import (
	"encoding/json"

	"github.com/chuma-beep/mathua/internal/scheduler"
)

// A completed practice screen cannot teach the same wall again. Reuse the
// scheduler's ordinary exclusion input only when no fresh wall is eligible.
// A quiz, a due review and an unfinished lesson always keep their place.
func (s *Server) studyNext(id string, exclude []string) (scheduler.RecommendationResponse, error) {
	resp, err := s.eng.RecommendNext(id, exclude)
	if err != nil || !s.grade4 || id == "" || resp.Primary == nil {
		return resp, err
	}
	isWall := func(r scheduler.Recommendation) bool {
		return r.ConceptID == productConcept && (r.Kind == scheduler.KindLearn || r.Kind == scheduler.KindPractice)
	}
	hasWall := isWall(*resp.Primary)
	for _, a := range resp.Alternatives {
		hasWall = hasWall || isWall(a)
	}
	if !hasWall {
		return resp, nil
	}
	raw, _, ok, err := s.repo.GetServerSession(lanternBookmark, id)
	if err != nil || !ok {
		return resp, err
	}
	var page lanternPage
	if err = json.Unmarshal([]byte(raw), &page); err != nil {
		return resp, err
	}
	switch page.Step {
	case "done", "context-done", "transfer-done", "pause":
	default:
		return resp, nil
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return resp, err
	}
	if page.Step == "pause" {
		if _, ready := s.selectUnlockedFromPause(rows, &page); ready {
			return resp, nil
		}
	} else if _, ready := s.selectNextTransferStep(rows, &page); ready {
		return resp, nil
	}

	next, err := s.eng.RecommendNext(id, append(exclude, productConcept))
	if err == nil && next.Primary != nil && next.Primary.ID == "graph" {
		// Excluding the only available exercise is not evidence of mastery.
		next.Primary.Badge = "Practice complete for now"
		next.Primary.Detail = "There isn’t another task ready yet. You can take a break."
		if page.Step == "pause" {
			next.Primary.Badge = "A good place to pause"
		}
	}
	return next, err
}
