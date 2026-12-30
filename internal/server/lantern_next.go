package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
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
				r.Detail = "Ready for focused practice."
			}
			return
		}
		if r.Kind != scheduler.KindLearn || r.Detail != upstreamReadyDetail {
			return
		}
		if dag != nil && progressMap != nil {
			if c := dag.Concept(r.ConceptID); c != nil {
				for _, pid := range c.Prerequisites {
					if cp := progressMap[pid]; cp != nil && (cp.PlacementSeeded || cp.IsProvisional) {
						// Name one real connection. Placement can be inferred, so
						// never claim a correct response on the earlier skill.
						r.Detail = "The starting check suggests this lesson is ready to try."
						if skill := dag.Concept(pid); skill != nil && skill.Label != "" {
							r.Detail = fmt.Sprintf("This lesson builds on “%s”. The starting check suggests it’s ready to try.", skill.Label)
						}
						return
					}
				}
			}
		}
		r.Detail = "Ready to start next; prerequisites are in place."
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

// lanternPracticeAvailable is shared by Home and prerequisite guidance.
// The ability to open a saved wall does not imply another round exists.
func (s *Server) lanternPracticeAvailable(id string, nextTask nextChoice) (bool, string, error) {
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return false, "", err
	}
	page, err := s.productPageFor(id, rows)
	if err != nil {
		return false, "", err
	}
	switch page.Step {
	case "", "return", "stretch", "stretch-done", "done", "context-done", "transfer-done", "pause":
	default:
		return true, page.Step, nil
	}
	if wall, err := s.productStretchFor(id, rows, nextTask); err != nil || wall != nil {
		return wall != nil, page.Step, err
	}
	switch page.Step {
	case "", "return":
		if !quiz.EvidenceForLantern(rows).Complete() {
			return true, page.Step, nil
		}
	case "stretch", "stretch-done":
		// No fresh question or the saved question is no longer eligible.
	case "pause":
		if _, ready := s.selectUnlockedFromPause(rows, &page); ready {
			return true, page.Step, nil
		}
	default:
		if _, ready := s.selectNextTransferStep(rows, &page); ready {
			return true, page.Step, nil
		}
	}
	return false, page.Step, nil
}

// Keep the scheduler's eligibility verdict intact. Report a temporary reason
// that an otherwise eligible prerequisite cannot offer practice right now.
func (s *Server) grade4PrerequisiteActions(id string, el *engine.ConceptEligibility) {
	if !s.grade4 || id == "" || el.Eligible {
		return
	}
	cooled := s.eng.Grade4CooledDownConcepts(id, time.Now())
	for i := range el.Prerequisites {
		p := &el.Prerequisites[i]
		if p.Met || !p.Eligible {
			continue
		}
		if cooled[p.ConceptID] {
			p.PracticeHold = "cooldown"
		} else if p.ConceptID == productConcept {
			available, step, err := s.lanternPracticeAvailable(id, s.eng.RecommendNext)
			if err != nil {
				p.PracticeHold = "unavailable"
			} else if !available {
				// A completed wall can still have an unused independent check.
				// Use the same admission rule as the actual quiz POST.
				forms, _, admissionErr := s.lanternFormsFor(id, s.eng.RecommendNextReadOnly)
				switch {
				case admissionErr != nil:
					p.PracticeHold = "unavailable"
				case len(forms) > 0:
					p.PracticeHold = "check_ready"
				case step == "" || step == "return" || step == "pause" || step == "stretch":
					p.PracticeHold = "unavailable"
				default:
					p.PracticeHold = "round_complete"
				}
			}
		}
	}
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
	available, step, err := s.lanternPracticeAvailable(id, nextTask)
	if err != nil || available {
		return resp, err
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
		s.refineGrade4EndState(id, next.Primary, step)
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
			if masteredNonEnrichment+placementCoreScheduled+placementCorePlacementOnly+placementFoundations >= requiredCount {
				proof := s.grade4EndEvidenceFor(id, progress)
				if masteredInScope == approvedCount && proof.available && proof.confirmed == approvedCount && len(proof.needing) == 0 {
					primary.Badge = "Grade 4 course complete"
					primary.Detail = "You’ve shown every Grade 4 skill on your own. " + grade4ParentDecision
					return
				}
				primary.Badge = "Assigned Grade 4 path complete for now"
				if masteredInScope >= approvedCount || !proof.available {
					primary.Badge = grade4PracticeCaughtUp
				}
				primary.Detail = formatGrade4AssignedPathDetail(approvedCount, placementCoreScheduled, placementCorePlacementOnly, placementFoundations, enrichmentOpen, proof)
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

// The queue can run out of assignments after practice alone. Use the same
// current evidence as the report. A permanent star by itself survives a miss.
type grade4EndEvidence struct {
	confirmed int
	needing   []string
	available bool
}

func (s *Server) grade4EndEvidenceFor(id string, progress map[string]*storage.ConceptProgress) grade4EndEvidence {
	if s.repo == nil {
		return grade4EndEvidence{}
	}
	attempts, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return grade4EndEvidence{}
	}
	now := time.Now().UTC()
	result := grade4EndEvidence{available: true}
	groups, _ := groupSkyAttempts(attempts, now)
	tier, _, _ := evaluatePermanentLanternStar(groups[productConcept], seen, progress[productConcept])
	lanternNeeds := summarizeLantern(attempts, seen, now).Retention.State == "needs_check"
	for _, note := range lanternNotesAt(attempts, seen, now) {
		if note.Status == "missed" {
			lanternNeeds = true
			break
		}
	}
	if lanternNeeds {
		title := "Two-digit multiplication"
		if c := s.eng.GetDAG().Concept(productConcept); c != nil && strings.TrimSpace(c.Label) != "" {
			title = c.Label
		}
		result.needing = append(result.needing, title)
	} else if tier == "starlit" || tier == "golden" {
		result.confirmed++
	}
	for _, topic := range grade4TopicCoverage(attempts, now) {
		switch topic.Status {
		case "demonstrated", "retained":
			result.confirmed++
		case "needs_check", "mixed":
			result.needing = append(result.needing, topic.Title)
		}
	}
	return result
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

const grade4PracticeCaughtUp = "Grade 4 practice is caught up"
const grade4ParentDecision = "Moving beyond Grade 4 is a parent decision."

func formatGrade4AssignedPathDetail(approved, scheduled, placement, foundations, enrichment int, proof grade4EndEvidence) string {
	parts := []string{}
	if !proof.available {
		parts = append(parts, "Your practice is saved. Check your progress again later.")
	} else if proof.confirmed == 0 {
		parts = append(parts, "Your practice is saved. Fresh checks show which skills you can use on your own.")
	} else {
		parts = append(parts, fmt.Sprintf("You’ve shown %d of %d skills on your own.", proof.confirmed, approved))
	}
	if n := len(proof.needing); n > 0 {
		parts = append(parts, fmt.Sprintf("%s currently %s a fresh check (%s).",
			grade4Plural(n, "topic", "topics"), grade4Verb(n, "needs", "need"), formatGrade4NeedList(proof.needing)))
	}
	if scheduled > 0 {
		parts = append(parts, fmt.Sprintf("%s from the starting check %s scheduled for another look.", grade4Plural(scheduled, "core skill", "core skills"), grade4Verb(scheduled, "is", "are")))
	}
	var placed []string
	if placement > 0 {
		placed = append(placed, grade4Plural(placement, "core skill", "core skills"))
	}
	if foundations > 0 {
		placed = append(placed, grade4Plural(foundations, "earlier foundation", "earlier foundations"))
	}
	if len(placed) > 0 {
		parts = append(parts, fmt.Sprintf("%s %s based on the starting check.", strings.Join(placed, " and "), grade4Verb(placement+foundations, "is", "are")))
	}
	if enrichment > 0 {
		parts = append(parts, fmt.Sprintf("%s %s available without blocking Grade 4 completion.",
			grade4Plural(enrichment, "optional enrichment topic", "optional enrichment topics"), grade4Verb(enrichment, "remains", "remain")))
	}
	return strings.Join(append(parts, grade4ParentDecision), " ")
}
