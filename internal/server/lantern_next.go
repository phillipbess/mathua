package server

import (
	"fmt"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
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

func (s *Server) studyChoice(id string, exclude []string, nextTask nextChoice) (scheduler.RecommendationResponse, error) {
	effective := exclude
	if s.grade4 {
		offGrade := concepts.Grade4ExcludedIDs(s.eng.GetDAG())
		if len(offGrade) > 0 {
			effective = make([]string, 0, len(exclude)+len(offGrade))
			effective = append(effective, exclude...)
			effective = append(effective, offGrade...)
		}
	}
	resp, err := nextTask(id, effective)
	if err != nil || !s.grade4 || id == "" || resp.Primary == nil {
		return resp, err
	}
	if resp.Primary.ID == "graph" {
		s.refineGrade4EndState(id, resp.Primary, "")
		return resp, nil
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
		s.refineGrade4EndState(id, next.Primary, page.Step)
	}
	return next, err
}

// refineGrade4EndState distinguishes genuinely mastering every approved Grade 4
// topic from temporarily waiting for the next eligible task or daily cap reset.
func (s *Server) refineGrade4EndState(id string, primary *scheduler.Recommendation, lanternStep string) {
	if primary == nil || primary.ID != "graph" {
		return
	}
	if concepts.HasGrade4Catalog(s.eng.GetDAG()) {
		if progress, err := s.eng.GetProgress(id); err == nil {
			approvedCount := len(concepts.Grade4ReviewedTopics()) + 1
			masteredInScope := 0
			placementCoreScheduled := 0
			placementCorePlacementOnly := 0
			placementFoundations := 0
			for cid, p := range progress {
				if p == nil || !concepts.IsGrade4Approved(cid) {
					continue
				}
				if mastery.Status(p.Status) == mastery.StatusMastered {
					masteredInScope++
				} else if p.PlacementSeeded && mastery.Status(p.Status) == mastery.StatusPracticing && p.WeaknessScore < 0.2 &&
					(p.Attempts == 0 || (p.LastReviewed != nil && p.NextReviewDue != nil && p.NextReviewDue.After(*p.LastReviewed))) {
					if concepts.IsGrade4Core(cid) {
						if p.NextReviewDue != nil {
							placementCoreScheduled++
						} else {
							placementCorePlacementOnly++
						}
					} else {
						placementFoundations++
					}
				}
			}
			if masteredInScope >= approvedCount {
				primary.Badge = "Grade 4 course complete"
				primary.Detail = "Every approved Grade 4 topic is mastered. Spaced reviews will keep them sharp, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review)."
				return
			}
			if masteredInScope+placementCoreScheduled+placementCorePlacementOnly+placementFoundations >= approvedCount {
				primary.Badge = "Assigned Grade 4 path complete for now"
				plural := func(n int, singular, pluralWord string) string {
					if n == 1 {
						return fmt.Sprintf("%d %s", n, singular)
					}
					return fmt.Sprintf("%d %s", n, pluralWord)
				}
				verbIs := func(n int) string {
					if n == 1 {
						return "is"
					}
					return "are"
				}
				verbRests := func(n int) string {
					if n == 1 {
						return "rests"
					}
					return "rest"
				}
				const g5Note = "Spaced reviews will keep mastered skills sharp, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review)."
				switch {
				case placementCoreScheduled > 0:
					parts := fmt.Sprintf("%d of %d Grade 4 topics are mastered. %s from the starting check %s scheduled for light spaced confirmation",
						masteredInScope, approvedCount, plural(placementCoreScheduled, "core skill", "core skills"), verbIs(placementCoreScheduled))
					if placementCorePlacementOnly > 0 && placementFoundations > 0 {
						primary.Detail = fmt.Sprintf("%s; %s and %s rest on placement.",
							parts,
							plural(placementCorePlacementOnly, "other core skill", "other core skills"),
							plural(placementFoundations, "earlier foundation", "earlier foundations"))
					} else if placementCorePlacementOnly > 0 {
						primary.Detail = fmt.Sprintf("%s; %s %s on placement.",
							parts, plural(placementCorePlacementOnly, "other core skill", "other core skills"), verbRests(placementCorePlacementOnly))
					} else if placementFoundations > 0 {
						primary.Detail = fmt.Sprintf("%s and %s %s on placement.",
							parts, plural(placementFoundations, "earlier foundation", "earlier foundations"), verbRests(placementFoundations))
					} else {
						primary.Detail = parts + "."
					}
				case placementCorePlacementOnly > 0:
					if placementFoundations > 0 {
						primary.Detail = fmt.Sprintf("%d of %d Grade 4 topics are mastered (%s and %s rest on placement). %s",
							masteredInScope, approvedCount,
							plural(placementCorePlacementOnly, "core skill", "core skills"),
							plural(placementFoundations, "earlier foundation", "earlier foundations"),
							g5Note)
					} else {
						primary.Detail = fmt.Sprintf("%d of %d Grade 4 topics are mastered (%s %s on placement). %s",
							masteredInScope, approvedCount,
							plural(placementCorePlacementOnly, "core skill", "core skills"),
							verbRests(placementCorePlacementOnly),
							g5Note)
					}
				default:
					primary.Detail = fmt.Sprintf("All core Grade 4 topics are mastered (%d of %d mastered; %s %s on placement). %s",
						masteredInScope, approvedCount,
						plural(placementFoundations, "earlier foundation", "earlier foundations"),
						verbRests(placementFoundations),
						g5Note)
				}
				return
			}
		}
	}
	// Excluding the only available exercise or hitting today's practice cap is
	// not evidence of completing the Grade 4 course.
	primary.Badge = "Practice complete for now"
	primary.Detail = "There isn’t another task ready yet. You can take a break."
	if lanternStep == "pause" {
		primary.Badge = "A good place to pause"
	}
}
