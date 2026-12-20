package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// A completed practice screen cannot teach the same wall again. Reuse the
// scheduler's ordinary exclusion input only when no fresh wall is eligible.
// A quiz, a due review and an unfinished lesson always keep their place.
func (s *Server) studyNext(id string, exclude []string) (scheduler.RecommendationResponse, error) {
	return s.studyChoice(id, exclude, s.eng.RecommendNext)
}

type nextChoice func(string, []string) (scheduler.RecommendationResponse, error)

const (
	upstreamReadyDetail    = "Ready to learn, everything it needs, you have done"
	upstreamPracticeDetail = "Worth another go, this one has not stuck yet"
)

// refineGrade4RecommendationDetails replaces upstream copy in Grade 4 mode so
// provisional placement readiness is not overstated as completed mastery and a
// placement-only suggestion never claims the skill "has not stuck yet" before
// any practice attempt exists. Flag-off Mathua is untouched.
func (s *Server) refineGrade4RecommendationDetails(id string, resp *scheduler.RecommendationResponse) {
	if !s.grade4 || resp == nil {
		return
	}
	needsRewrite := func(r *scheduler.Recommendation) bool {
		if r == nil {
			return false
		}
		return (r.Kind == scheduler.KindLearn && r.Detail == upstreamReadyDetail) ||
			(r.Kind == scheduler.KindPractice && r.Detail == upstreamPracticeDetail)
	}
	needsCheck := needsRewrite(resp.Primary)
	if !needsCheck {
		for i := range resp.Alternatives {
			if needsRewrite(&resp.Alternatives[i]) {
				needsCheck = true
				break
			}
		}
	}
	if !needsCheck {
		return
	}
	dag := s.eng.GetDAG()
	progressMap, _ := s.repo.GetAllProgress(id)
	rewrite := func(r *scheduler.Recommendation) {
		if r == nil {
			return
		}
		if r.Kind == scheduler.KindPractice && r.Detail == upstreamPracticeDetail {
			if cp := progressMap[r.ConceptID]; cp != nil && cp.Attempts == 0 && (cp.PlacementSeeded || cp.IsProvisional) {
				r.Detail = "Suggested from the starting check; ready for focused practice."
			}
			return
		}
		if r.Kind != scheduler.KindLearn || r.Detail != upstreamReadyDetail {
			return
		}
		provisional := false
		if dag != nil && progressMap != nil {
			if c := dag.Concept(r.ConceptID); c != nil {
				for _, pid := range c.Prerequisites {
					if cp := progressMap[pid]; cp != nil && (cp.PlacementSeeded || cp.IsProvisional) {
						provisional = true
						break
					}
				}
			}
		}
		if provisional {
			r.Detail = "Ready to try next based on placement; earlier skills are still provisional."
		} else {
			r.Detail = "Ready to start next; prerequisites are in place."
		}
	}
	rewrite(resp.Primary)
	for i := range resp.Alternatives {
		rewrite(&resp.Alternatives[i])
	}
}

func (s *Server) studyChoice(id string, exclude []string, nextTask nextChoice) (scheduler.RecommendationResponse, error) {
	resp, err := s.studyChoiceCore(id, exclude, nextTask)
	if err == nil {
		s.refineGrade4RecommendationDetails(id, &resp)
	}
	return resp, err
}

func (s *Server) studyChoiceCore(id string, exclude []string, nextTask nextChoice) (scheduler.RecommendationResponse, error) {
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
			enrichmentCount := 0
			for _, topic := range concepts.Grade4ReviewedTopics() {
				if concepts.IsGrade4Enrichment(topic.ID) {
					enrichmentCount++
				}
			}
			masteredInScope := 0
			masteredNonEnrichment := 0
			placementCoreScheduled := 0
			placementCorePlacementOnly := 0
			placementFoundations := 0
			for cid, p := range progress {
				if p == nil || !concepts.IsGrade4Approved(cid) {
					continue
				}
				if mastery.Status(p.Status) == mastery.StatusMastered {
					masteredInScope++
					if !concepts.IsGrade4Enrichment(cid) {
						masteredNonEnrichment++
					}
				} else if concepts.IsGrade4Enrichment(cid) {
					// Optional enrichment topics (Grade 5 order of operations and
					// 3/6/9 divisibility rules) stay available without blocking
					// core Grade 4 completion or counting as earlier foundations.
					continue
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
			requiredCount := approvedCount - enrichmentCount
			enrichmentOpen := enrichmentCount - (masteredInScope - masteredNonEnrichment)
			if enrichmentOpen < 0 {
				enrichmentOpen = 0
			}
			if masteredInScope >= approvedCount {
				needing := s.grade4MasteredNeedingCheck(id, progress)
				primary.Badge = "Grade 4 course complete"
				primary.Detail = formatGrade4CompleteDetail(approvedCount, needing)
				return
			}
			if masteredNonEnrichment+placementCoreScheduled+placementCorePlacementOnly+placementFoundations >= requiredCount {
				needing := s.grade4MasteredNeedingCheck(id, progress)
				primary.Badge = "Assigned Grade 4 path complete for now"
				primary.Detail = formatGrade4AssignedPathDetail(
					masteredInScope, approvedCount, placementCoreScheduled, placementCorePlacementOnly, placementFoundations, enrichmentOpen, needing,
				)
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

// grade4MasteredNeedingCheck returns titles of approved Grade 4 topics (including
// arith.mult.double / Lantern) that hold engine MASTERED credit yet currently
// show needs_check or mixed independent evidence.
func (s *Server) grade4MasteredNeedingCheck(id string, progress map[string]*storage.ConceptProgress) []string {
	if s.repo == nil {
		return nil
	}
	attempts, err := s.repo.GetAttemptsForStudent(id)
	if err != nil || len(attempts) == 0 {
		return nil
	}
	now := time.Now().UTC()
	var titles []string
	if lp := progress[productConcept]; lp != nil && mastery.Status(lp.Status) == mastery.StatusMastered {
		seen, _ := s.lanternSeen(id)
		lanternNeeds := summarizeLantern(attempts, seen, now).Retention.State == "needs_check"
		if !lanternNeeds {
			for _, note := range lanternNotesAt(attempts, seen, now) {
				if note.Status == "missed" {
					lanternNeeds = true
					break
				}
			}
		}
		if lanternNeeds {
			title := "Two-digit multiplication"
			if dag := s.eng.GetDAG(); dag != nil {
				if c := dag.Concept(productConcept); c != nil && strings.TrimSpace(c.Label) != "" {
					title = c.Label
				}
			}
			titles = append(titles, title)
		}
	}
	for _, t := range grade4TopicCoverage(attempts, now) {
		if t.Status != "needs_check" && t.Status != "mixed" {
			continue
		}
		if p := progress[t.ConceptID]; p != nil && mastery.Status(p.Status) == mastery.StatusMastered {
			titles = append(titles, t.Title)
		}
	}
	return titles
}

func formatGrade4NeedList(titles []string) string {
	if len(titles) <= 3 {
		return strings.Join(titles, "; ")
	}
	return fmt.Sprintf("%s +%d more", strings.Join(titles[:3], "; "), len(titles)-3)
}

func grade4Plural(n int, singular, pluralWord string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, pluralWord)
}

func grade4Verb(n int, singular, pluralWord string) string {
	if n == 1 {
		return singular
	}
	return pluralWord
}

func formatGrade4CompleteDetail(approvedCount int, needing []string) string {
	if len(needing) > 0 {
		return fmt.Sprintf("All %d Grade 4 topics hold course credit, though %s currently %s a fresh check (%s). Spaced reviews will recheck what needs another look, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review).",
			approvedCount,
			grade4Plural(len(needing), "topic", "topics"),
			grade4Verb(len(needing), "needs", "need"),
			formatGrade4NeedList(needing))
	}
	return "Every approved Grade 4 topic is mastered. Spaced reviews will keep them sharp, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review)."
}

func formatGrade4AssignedPathDetail(masteredInScope, approvedCount, coreScheduled, corePlacementOnly, foundations, enrichmentOpen int, needing []string) string {
	const g5Note = "Spaced reviews will keep mastered skills sharp, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review)."
	const g5RecheckNote = "Spaced reviews will recheck what needs another look, and moving beyond Grade 4 is a parent decision (later catalog topics have not been through this Grade 4 review)."
	creditLead := fmt.Sprintf("%d of %d Grade 4 topics are mastered", masteredInScope, approvedCount)
	endNote := g5Note
	if len(needing) > 0 {
		creditLead = fmt.Sprintf("%d of %d Grade 4 topics hold course credit, though %d currently %s a fresh check (%s)",
			masteredInScope, approvedCount, len(needing), grade4Verb(len(needing), "needs", "need"), formatGrade4NeedList(needing))
		endNote = g5RecheckNote
	}
	enrichNote := ""
	if enrichmentOpen > 0 {
		enrichNote = fmt.Sprintf(" %d optional enrichment %s %s available without blocking Grade 4 completion.",
			enrichmentOpen, grade4Verb(enrichmentOpen, "topic", "topics"), grade4Verb(enrichmentOpen, "remains", "remain"))
	}
	switch {
	case coreScheduled > 0:
		parts := fmt.Sprintf("%s. %s from the starting check %s scheduled for light spaced confirmation",
			creditLead, grade4Plural(coreScheduled, "core skill", "core skills"), grade4Verb(coreScheduled, "is", "are"))
		if corePlacementOnly > 0 && foundations > 0 {
			return fmt.Sprintf("%s; %s and %s rest on placement.%s",
				parts, grade4Plural(corePlacementOnly, "other core skill", "other core skills"), grade4Plural(foundations, "earlier foundation", "earlier foundations"), enrichNote)
		}
		if corePlacementOnly > 0 {
			return fmt.Sprintf("%s; %s %s on placement.%s",
				parts, grade4Plural(corePlacementOnly, "other core skill", "other core skills"), grade4Verb(corePlacementOnly, "rests", "rest"), enrichNote)
		}
		if foundations > 0 {
			return fmt.Sprintf("%s and %s %s on placement.%s",
				parts, grade4Plural(foundations, "earlier foundation", "earlier foundations"), grade4Verb(foundations, "rests", "rest"), enrichNote)
		}
		return parts + "." + enrichNote
	case corePlacementOnly > 0:
		if len(needing) > 0 {
			if foundations > 0 {
				return fmt.Sprintf("%s; %s and %s rest on placement.%s %s",
					creditLead, grade4Plural(corePlacementOnly, "core skill", "core skills"), grade4Plural(foundations, "earlier foundation", "earlier foundations"), enrichNote, endNote)
			}
			return fmt.Sprintf("%s; %s %s on placement.%s %s",
				creditLead, grade4Plural(corePlacementOnly, "core skill", "core skills"), grade4Verb(corePlacementOnly, "rests", "rest"), enrichNote, endNote)
		}
		if foundations > 0 {
			return fmt.Sprintf("%s (%s and %s rest on placement).%s %s",
				creditLead, grade4Plural(corePlacementOnly, "core skill", "core skills"), grade4Plural(foundations, "earlier foundation", "earlier foundations"), enrichNote, endNote)
		}
		return fmt.Sprintf("%s (%s %s on placement).%s %s",
			creditLead, grade4Plural(corePlacementOnly, "core skill", "core skills"), grade4Verb(corePlacementOnly, "rests", "rest"), enrichNote, endNote)
	default:
		if foundations == 0 {
			if len(needing) > 0 {
				return fmt.Sprintf("%s.%s %s", creditLead, enrichNote, endNote)
			}
			return fmt.Sprintf("All core Grade 4 topics are mastered (%d of %d mastered).%s %s",
				masteredInScope, approvedCount, enrichNote, endNote)
		}
		if len(needing) > 0 {
			return fmt.Sprintf("%s; %s %s on placement.%s %s",
				creditLead, grade4Plural(foundations, "earlier foundation", "earlier foundations"), grade4Verb(foundations, "rests", "rest"), enrichNote, endNote)
		}
		return fmt.Sprintf("All core Grade 4 topics are mastered (%d of %d mastered; %s %s on placement).%s %s",
			masteredInScope, approvedCount, grade4Plural(foundations, "earlier foundation", "earlier foundations"), grade4Verb(foundations, "rests", "rest"), enrichNote, endNote)
	}
}
