package server

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

type weeklyExample struct {
	Question   string `json:"question"`
	First      string `json:"first,omitempty"`
	Correct    *bool  `json:"correct,omitempty"`
	Assisted   bool   `json:"assisted,omitempty"`
	Correction string `json:"correction,omitempty"`
	Source     string `json:"source"`
	Date       string `json:"date,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
}
type delayedResult struct {
	Checks   int            `json:"checks"`
	InWindow int            `json:"in_window"`
	State    string         `json:"state"`
	Summary  string         `json:"summary"`
	Previous *weeklyExample `json:"previous,omitempty"`
	Latest   *weeklyExample `json:"latest,omitempty"`
	NextDue  string         `json:"next_due,omitempty"`
}

type weeklyEvidence struct {
	nextPracticeID            string                         // Only set for a direct practice pick, never a saved lesson.
	FutureAnswers             bool                           `json:"future_answers,omitempty"`
	QuizInWindow              map[quiz.LanternDimension]bool `json:"quiz_in_window"`
	WindowStart               string                         `json:"window_start"`
	AsOf                      string                         `json:"as_of"`
	Independent               int                            `json:"independent"`
	Correct                   int                            `json:"correct"`
	Helped                    int                            `json:"helped"`
	Corrections               int                            `json:"corrections"`
	Example                   *weeklyExample                 `json:"example,omitempty"`
	Method                    string                         `json:"method,omitempty"`
	MethodPrompt              string                         `json:"method_prompt,omitempty"`
	GuidedItems               int                            `json:"guided_items,omitempty"`
	Retention                 delayedResult                  `json:"retention"`
	Next                      string                         `json:"next"`
	NextReason                string                         `json:"next_reason,omitempty"`
	ResumeConceptID           string                         `json:"resume_concept_id,omitempty"`
	ResumeTitle               string                         `json:"resume_title,omitempty"`
	LanternPlacement          int                            `json:"lantern_placement,omitempty"`
	SkyEstimatedIDs           []string                       `json:"sky_estimated_ids,omitempty"`
	LanternPlacementTimestamp string                         `json:"lantern_placement_timestamp,omitempty"`
	LanternPlacementDontKnow  int                            `json:"lantern_placement_dont_know,omitempty"`
	LanternPlacementRetry     *placementRetry                `json:"lantern_placement_retry,omitempty"`
	LanternPlacementCorrect   *int                           `json:"lantern_placement_correct,omitempty"`
	DueReviewCount            int                            `json:"due_review_count,omitempty"`
	DueReviewTitles           []string                       `json:"due_review_titles,omitempty"`
	PartialHistory            bool                           `json:"partial_history,omitempty"`
	Ask                       string                         `json:"ask"`
	Offline                   string                         `json:"offline"`
}

var parentProtractorTagRe = regexp.MustCompile(`\s*\[protractor:(\d+),(\d+)\]\s*$`)

func parentQuestion(q string) string {
	if r, w, ok := quiz.LanternFactors(q); ok {
		return fmt.Sprintf("What is %d × %d?", r, w)
	}
	if m := parentProtractorTagRe.FindStringSubmatch(q); m != nil {
		base := strings.TrimSpace(parentProtractorTagRe.ReplaceAllString(q, ""))
		return fmt.Sprintf("%s (rays at %s° and %s°)", base, m[1], m[2])
	}
	return q
}
func weeklyAttempt(a storage.AttemptEntry) *weeklyExample {
	ex := &weeklyExample{Question: parentQuestion(a.Question), First: a.Answer, Correct: &a.Correct, Source: a.Source}
	if !a.Timestamp.IsZero() {
		ex.Date = a.Timestamp.UTC().Format(time.DateOnly)
		ex.Timestamp = a.Timestamp.UTC().Format(time.RFC3339)
	}
	return ex
}

// Only the specific calculation checked independently can be described as
// retained. Later misses and repeated stems remain visible. A correction or
// a quick same-day confirmation cannot provide the missing time interval.
func summarizeLantern(history []storage.AttemptEntry, seen []lanternExposure, now time.Time) weeklyEvidence {
	out := weeklyEvidence{
		Retention: delayedResult{State: "waiting", Summary: "There is no delayed result on record yet."},
		Ask:       "How could you show why your answer counts every group?",
		Offline:   "Arrange small objects in equal rows. Ask the learner to split each row and explain how to count both parts.",
	}
	start := now.Add(-7 * 24 * time.Hour)
	out.WindowStart, out.AsOf = start.UTC().Format(time.RFC3339Nano), now.UTC().Format(time.RFC3339Nano)
	recent := func(at time.Time) bool { return !at.Before(start) && !at.After(now) }
	// Use the same saved quiz rows as the skill notes and the exact cutoff
	// used for the count. Two answers on the same UTC day can straddle it.
	rows, future := lanternRowsThrough(history, now)
	out.FutureAnswers = future
	out.QuizInWindow = make(map[quiz.LanternDimension]bool)
	for dim, a := range quiz.EvidenceForLantern(rows) {
		if !a.Timestamp.IsZero() {
			out.QuizInWindow[dim] = recent(a.Timestamp)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return quiz.NewerAttempt(rows[j], rows[i]) })
	type reviewKey struct{ session, question string }
	independent := map[reviewKey]bool{}
	prior := map[[2]int]bool{}
	updates := map[string]lanternExposure{}
	var guided *weeklyExample
	for _, x := range seen {
		if x.ReviewSession != "" {
			n, w, ok := quiz.LanternProduct(x.Question)
			key := [2]int{n, w}
			independent[reviewKey{x.ReviewSession, x.Question}] = ok && !prior[key] && !x.Reported && x.Clue == nil && x.Correction == ""
			if ok {
				prior[key] = true
			}
			continue
		}
		updates[x.Question] = x
		if n, w, ok := quiz.LanternProduct(x.Question); ok {
			prior[[2]int{n, w}] = true
		}
		if x.Clue != nil && recent(time.Unix(0, x.HelpedAt)) {
			out.Helped++
			ht := time.Unix(0, x.HelpedAt).UTC()
			guided = &weeklyExample{Question: parentQuestion(x.Question), Source: "practice", Assisted: true, Correction: x.Correction, Date: ht.Format(time.DateOnly), Timestamp: ht.Format(time.RFC3339)}
		}
		if x.Correction != "" && x.Clue == nil && recent(time.Unix(0, x.CorrectedAt)) {
			out.Corrections++
		}
	}
	// Prior exposures above are ordered by issue. Only earlier attempt
	// rows may invalidate a review, never an item issued afterwards.
	clear(prior)
	var learned time.Time
	var corrected *weeklyExample
	for _, a := range rows {
		n, w, product := quiz.LanternProduct(a.Question)
		key := [2]int{n, w}
		repeated := prior[key]
		if product {
			prior[key] = true
		}
		if a.Source != "review" && a.Source != "quiz" {
			continue
		}
		dim := quiz.LanternSkill(a.Question)
		if dim == "" {
			continue
		}
		if a.Source == "review" && (!independent[reviewKey{a.SessionID, a.Question}] || repeated || dim != quiz.Calculation) {
			continue
		}
		if recent(a.Timestamp) {
			out.Independent++
			if a.Correct {
				out.Correct++
			}
			out.Example = weeklyAttempt(a)
			if x := updates[a.Question]; !a.Correct && x.Clue == nil && x.Correction != "" {
				out.Example.Correction = x.Correction
				corrected = out.Example
			}
		}
		if dim != quiz.Calculation {
			continue
		}
		if a.Source == "quiz" {
			if a.Correct {
				learned = a.Timestamp
			} else {
				learned = time.Time{}
			}
			continue
		}
		r := &out.Retention
		r.Checks++
		if recent(a.Timestamp) {
			r.InWindow++
		}
		// Both rows have already passed the existing fresh, unassisted
		// review checks. Show the comparison without guessing a cause.
		r.Previous, r.Latest = r.Latest, weeklyAttempt(a)
		switch {
		case !a.Correct:
			r.State = "needs_check"
			r.Summary = "The learner missed the later calculation. Earlier work is saved. A fresh check will help identify what needs practice."
			if r.Previous != nil && r.Previous.Correct != nil && !*r.Previous.Correct {
				r.Summary = "The learner missed both of the last two independent review calculations. A fresh check can help identify which part needs practice."
			}
			learned = time.Time{}
		case learned.IsZero():
			r.State = "waiting"
			r.Summary = "The learner solved a fresh calculation. Another check after time away will show whether the skill has lasted."
			learned = a.Timestamp
		case a.Timestamp.Sub(learned) < 7*24*time.Hour:
			r.State = "early"
			r.Summary = "The learner solved this calculation independently. It is too soon to tell whether the skill has lasted."
		default:
			r.State = "retained"
			r.Summary = "The learner solved a fresh calculation independently at least a week after first showing the skill."
		}
	}
	if !learned.IsZero() && out.Retention.Latest == nil {
		out.Retention.Summary = "A delayed retention check is still pending."
	}
	if corrected != nil {
		out.Example = corrected
	} else if guided != nil {
		out.Example = guided
	}
	return out
}

// Callers hold grade4QuizMu.
func (s *Server) lanternWeekly(id string) (weeklyEvidence, error) {
	h, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return weeklyEvidence{}, err
	}
	return s.lanternWeeklyAt(id, h, seen, time.Now().UTC())
}

// Callers hold grade4QuizMu.
func (s *Server) lanternWeeklyAt(id string, h []storage.AttemptEntry, seen []lanternExposure, now time.Time) (weeklyEvidence, error) {
	out, _, err := s.lanternWeeklyWithRec(id, h, seen, now)
	return out, err
}

func lanternPracticePromptLabel(key string) string {
	switch key {
	case "guided24":
		return "6 × 24"
	case "independent26":
		return "6 × 26"
	case "transfer24":
		return "7 × 24"
	case "context22":
		return "6 × 22"
	default:
		return "practice wall"
	}
}

func appendLanternMixedGap(next string, h []storage.AttemptEntry, seen []lanternExposure, activeConceptID string) string {
	gaps := quiz.MixedGaps(h, seen)
	if len(gaps) == 0 {
		return next
	}
	if activeConceptID == productConcept {
		return next + " In this lesson, " + skillName(quiz.LanternSkill(gaps[0])) + " still needs a fresh check."
	}
	return next + " Separately in Two-digit multiplication, " + skillName(quiz.LanternSkill(gaps[0])) + " still needs a fresh check."
}

// Callers hold grade4QuizMu.
func (s *Server) lanternWeeklyWithRec(id string, h []storage.AttemptEntry, seen []lanternExposure, now time.Time) (weeklyEvidence, *scheduler.RecommendationResponse, error) {
	out := summarizeLantern(h, seen, now)
	p, err := s.repo.GetProgress(id, productConcept)
	if err != nil {
		return out, nil, err
	}
	if p != nil && p.NextReviewDue != nil && !p.NextReviewDue.IsZero() {
		out.Retention.NextDue = p.NextReviewDue.UTC().Format(time.DateOnly)
	}
	if s.grade4 {
		lanternPlaceOK := 0
		var lastPlacement time.Time
		for _, a := range h {
			if !a.Timestamp.After(now) && a.ConceptID == productConcept && a.Source == "diagnostic" {
				out.LanternPlacement++
				if a.Timestamp.After(lastPlacement) {
					lastPlacement = a.Timestamp
					out.LanternPlacementTimestamp = lastPlacement.UTC().Format(time.RFC3339)
				}
				if a.Correct {
					lanternPlaceOK++
				}
			}
		}
		if out.LanternPlacement > 0 {
			out.LanternPlacementCorrect = &lanternPlaceOK
		}
		// Reuses the native read-only snapshot + scheduler eligibility definition
		// so due-review status and partial-history reporting never diverge from
		// what the scheduler itself sees.
		if allProgress, perr := s.repo.GetAllProgress(id); perr == nil {
			attemptCounts := make(map[string]int, len(h))
			for _, a := range h {
				if !a.Timestamp.After(now) {
					attemptCounts[a.ConceptID]++
				}
			}
			for cid, cp := range allProgress {
				if cp == nil || !concepts.IsGrade4Approved(cid) {
					continue
				}
				if (cp.Attempts > 0 || (cp.Status == "MASTERED" && !cp.PlacementSeeded)) && attemptCounts[cid] == 0 {
					out.PartialHistory = true
					break
				}
			}
		}
		if snaps, serr := s.eng.LearnerSnapshots(id); serr == nil {
			dag := s.eng.GetDAG()
			for _, c := range dag.Order() {
				if !concepts.IsGrade4Approved(c.ID) {
					continue
				}
				if scheduler.EligibilityOf(snaps, now, c).State == scheduler.StateDueForReview {
					out.DueReviewCount++
					if len(out.DueReviewTitles) < 5 {
						out.DueReviewTitles = append(out.DueReviewTitles, c.Label)
					}
				}
			}
		}
	}
	page, err := s.productPageFor(id, h)
	if err != nil {
		return out, nil, err
	}
	var latest int64
	var latestKey string
	guidedCount := 0
	wall23Counted := false
	for key, item := range page.Items {
		if !item.Done {
			continue
		}
		if key == "wall23" {
			wall23Counted = true
		}
		guidedCount++
		if item.Method != "" && item.MethodAt >= now.Add(-7*24*time.Hour).UnixNano() && item.MethodAt <= now.UnixNano() {
			if item.MethodAt > latest || (item.MethodAt == latest && key > latestKey) {
				out.Method = item.Method
				out.MethodPrompt = lanternPracticePromptLabel(key)
				latest = item.MethodAt
				latestKey = key
			}
		}
	}
	if page.Wall23Done && !wall23Counted {
		guidedCount++
	}
	out.GuidedItems = guidedCount
	_, _, active, err := s.repo.GetServerSession(storage.QuizBookmark, id)
	if err != nil {
		return out, nil, err
	}
	if paused(id, s.repo) {
		out.Next = "Lessons are paused. Saved work will be here when lessons resume."
		return out, nil, nil
	}
	if active {
		out.Next = "Resume the saved check. Completed answers are already recorded."
		return out, nil, nil
	}
	rec, err := s.studyChoice(id, nil, s.eng.RecommendNextReadOnly)
	if err != nil {
		return out, nil, err
	}
	pick := rec.Primary
	// Reuse the exact read-only Home resume decision and priority order so
	// parent guidance matches what the learner will actually open on Learn
	// while preserving due-review, quiz and prerequisite priority.
	homeView, resumeCID, resumeTitle, err := s.homeForLocked(id, pick, false)
	if err != nil {
		return out, &rec, err
	}
	switch homeView.Resume {
	case "quiz", "lesson":
		out.Next = "Resume the saved check. Completed answers are already recorded."
		return out, &rec, nil
	case "review":
		out.Next = appendLanternMixedGap("Resume the saved review check. Completed answers are already recorded.", h, seen, "")
		out.NextReason = "An unfinished review session takes priority before new lessons."
		return out, &rec, nil
	case "placement":
		out.Next = appendLanternMixedGap("Resume the starting placement check to find the right starting point.", h, seen, "")
		return out, &rec, nil
	case "followup":
		if dim, err := s.pendingLessonCheck(id, pick, seen); err != nil {
			return out, &rec, err
		} else if dim != "" {
			practice := "The learner practiced with help."
			if n, last, _ := lessonCorrections(seen, dim, ""); n > 0 && last.Clue == nil {
				practice = "The learner corrected this part in practice."
			}
			out.Next = practice + " A fresh question will check " + skillName(dim) + " independently."
			return out, &rec, nil
		}
	case "study", "practice":
		out.ResumeConceptID = resumeCID
		out.ResumeTitle = resumeTitle
		out.Next = "Resume “" + resumeTitle + "” where the learner left off."
		if pick != nil && pick.ConceptID != "" && pick.ConceptID != resumeCID {
			verb := "Learn"
			if pick.Kind == scheduler.KindPractice {
				verb = "Practice"
			}
			laterDetail := strings.TrimSuffix(strings.TrimSpace(pick.Detail), ".")
			if laterDetail != "" {
				out.NextReason = fmt.Sprintf("Saved lesson work opens first when returning to Learn. Later in Mathua's queue: %s “%s” (%s).", verb, pick.ConceptTitle, laterDetail)
			} else {
				out.NextReason = fmt.Sprintf("Saved lesson work opens first when returning to Learn. Later in Mathua's queue: %s “%s”.", verb, pick.ConceptTitle)
			}
		} else {
			out.NextReason = "Saved lesson work opens first when returning to Learn."
		}
		out.Next = appendLanternMixedGap(out.Next, h, seen, resumeCID)
		return out, &rec, nil
	}
	switch {
	case pick == nil || pick.ID == "graph":
		out.Next = "Nothing else is ready right now. The work is saved."
		if pick != nil && (pick.Badge == grade4PracticeCaughtUp || pick.Badge == "Grade 4 course complete" || pick.Badge == "Assigned Grade 4 path complete for now") && pick.Detail != "" {
			out.Next = pick.Detail
		}
	case pick.ID == "diagnostic":
		out.Next = "Start the placement check to find the right starting point."
	case pick.Kind == scheduler.KindReview && pick.ConceptID == productConcept:
		candidate, err := quiz.ReviewProduct(s.repo, id)
		if err != nil {
			return out, &rec, err
		}
		out.Next = "Review the calculation with different numbers to check what the learner remembers."
		if out.Retention.State == "needs_check" {
			out.Next = "Check the calculation with different numbers because the last answer needs another look."
		}
		if candidate == nil {
			pending, err := s.pendingFamilyReview(id, seen)
			if err != nil {
				return out, &rec, err
			}
			if pending == nil {
				out.Next = "A fresh question at this level is needed. The review is still due and earlier work is saved."
			}
		}
	case pick.Kind == scheduler.KindReview:
		out.Next = "Review “" + pick.ConceptTitle + "” to check what the learner remembers after time away."
		if pick.Detail != "" {
			out.NextReason = pick.Detail
		} else {
			out.NextReason = "Scheduled spaced review is due in the Grade 4 queue."
		}
	case pick.Kind == scheduler.KindMasteryCheck:
		out.Next = "An independent quiz is ready to check the skills the learner has practiced."
		if pick.Detail != "" {
			out.NextReason = pick.Detail
		} else {
			out.NextReason = "Practiced skills are ready for an independent check."
		}
	case pick.Kind == scheduler.KindPractice:
		out.Next = "Practice “" + pick.ConceptTitle + "” to strengthen a skill needed for the next step."
		if s.grade4 {
			out.Next = "Practice “" + pick.ConceptTitle + "” next."
			out.nextPracticeID = pick.ConceptID
		}
		if pick.Detail != "" {
			out.NextReason = pick.Detail
		} else {
			out.NextReason = "Strengthening this skill supports upcoming Grade 4 topics."
		}
	default:
		out.Next = "Learn “" + pick.ConceptTitle + "” next."
		if pick.Detail != "" {
			out.NextReason = pick.Detail
		} else {
			out.NextReason = "Ready to start next based on current placement or completed work."
		}
	}
	// A specific lesson gap can remain open when another native task
	// takes priority. Keep the two facts separate in the parent record.
	pickCID := ""
	if pick != nil {
		pickCID = pick.ConceptID
	}
	out.Next = appendLanternMixedGap(out.Next, h, seen, pickCID)
	return out, &rec, nil
}

func skillName(dim quiz.LanternDimension) string {
	switch dim {
	case quiz.Application:
		return "solving a story problem"
	case quiz.Reasoning:
		return "matching each part of a split to its count"
	case quiz.Component:
		return "multiplying by tens"
	default:
		return "the calculation"
	}
}
