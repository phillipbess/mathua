package server

import (
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
)

// A completed practice screen cannot teach the same wall again. Reuse the
// scheduler's ordinary exclusion input only when no fresh wall is eligible.
// A quiz, a due review and an unfinished lesson always keep their place.
func (s *Server) studyNext(id string, exclude []string) (scheduler.RecommendationResponse, error) {
	return s.studyChoice(id, exclude, s.eng.RecommendNext)
}

type nextChoice func(string, []string) (scheduler.RecommendationResponse, error)

// Off-grade concepts kept out of required Grade 4 recommendations while
// preserving the native course catalog and flag-off behavior.
var grade4ExcludedConcepts = []string{
	"arith.exp.concept",
	"arith.exp.evaluate",
	"arith.order_ops.full",
	"arith.order_ops.nested",
	"geo.basic.complementary",
	"geo.basic.vertical",
	"arith.place.powers_ten",
	"arith.place.binary",
	"arith.place.base_five",
	"arith.place.roman",
	"arith.place.tally",
	// Evidenced Stage 1 out-of-scope detours with zero reviewed Grade 4 dependents.
	"arith.neg.number_line",
	"arith.factor.square_numbers",
	"arith.factor.triangular_numbers",
	"arith.add.regroup_twice",
	"arith.add.three_addends",
	"arith.add.word",
	"arith.money.total",
	"arith.mult.triple",
	"arith.mult.word",
	"arith.mult.lattice",
	"arith.mult.partial_products",
	"arith.mult.three_by_two",
	"arith.mult.three_by_three",
}

func (s *Server) studyChoice(id string, exclude []string, nextTask nextChoice) (scheduler.RecommendationResponse, error) {
	effective := exclude
	if s.grade4 {
		effective = make([]string, 0, len(exclude)+len(grade4ExcludedConcepts))
		effective = append(effective, exclude...)
		effective = append(effective, grade4ExcludedConcepts...)
	}
	resp, err := nextTask(id, effective)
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
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return resp, err
	}
	page, err := s.productPageFor(id, rows)
	if err != nil {
		return resp, err
	}
	switch page.Step {
	case "", "return", "stretch", "stretch-done", "done", "context-done", "transfer-done", "pause":
	default:
		return resp, nil
	}
	if wall, err := s.productStretchFor(id, rows, nextTask); err != nil || wall != nil {
		return resp, err
	}
	switch page.Step {
	case "", "return":
		if !quiz.EvidenceForLantern(rows).Complete() {
			return resp, nil
		}
	case "stretch", "stretch-done":
		// No fresh question or the saved question is no longer eligible.
	case "pause":
		if _, ready := s.selectUnlockedFromPause(rows, &page); ready {
			return resp, nil
		}
	default:
		if _, ready := s.selectNextTransferStep(rows, &page); ready {
			return resp, nil
		}
	}

	// Excluding a concept can reorder the whole recommendation, even
	// dropping a ready quiz behind a different prerequisite. If only
	// an alternative is finished, keep the native primary and its reason.
	if !isWall(*resp.Primary) {
		available := make([]scheduler.Recommendation, 0, len(resp.Alternatives))
		for _, alternative := range resp.Alternatives {
			if !isWall(alternative) {
				available = append(available, alternative)
			}
		}
		resp.Alternatives = available
		return resp, nil
	}
	next, err := nextTask(id, append(effective, productConcept))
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
