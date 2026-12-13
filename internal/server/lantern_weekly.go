package server

import (
	"fmt"
	"sort"
	"time"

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
}
type delayedResult struct {
	State   string         `json:"state"`
	Summary string         `json:"summary"`
	Latest  *weeklyExample `json:"latest,omitempty"`
	NextDue string         `json:"next_due,omitempty"`
}

type weeklyEvidence struct {
	Independent int            `json:"independent"`
	Correct     int            `json:"correct"`
	Helped      int            `json:"helped"`
	Corrections int            `json:"corrections"`
	Example     *weeklyExample `json:"example,omitempty"`
	Method      string         `json:"method,omitempty"`
	Retention   delayedResult  `json:"retention"`
	Next        string         `json:"next"`
	Ask         string         `json:"ask"`
	Offline     string         `json:"offline"`
}

func parentQuestion(q string) string {
	if r, w, ok := quiz.LanternFactors(q); ok {
		return fmt.Sprintf("What is %d × %d?", r, w)
	}
	return q
}
func weeklyAttempt(a storage.AttemptEntry) *weeklyExample {
	return &weeklyExample{Question: parentQuestion(a.Question), First: a.Answer, Correct: &a.Correct, Source: a.Source, Date: a.Timestamp.UTC().Format(time.DateOnly)}
}

// Only the specific calculation checked independently can be described as
// retained. Later misses and repeated stems remain visible. A correction or
// a quick same-day confirmation cannot provide the missing time interval.
func summarizeLantern(history []storage.AttemptEntry, seen []lanternExposure, now time.Time) weeklyEvidence {
	out := weeklyEvidence{
		Retention: delayedResult{State: "waiting", Summary: "There is no delayed result on record yet."},
		Ask:       "How could you show why your answer counts every group?",
		Offline:   "Arrange small objects in equal rows. Ask her to split each row and tell you how she could count the two parts.",
	}
	start := now.Add(-7 * 24 * time.Hour)
	recent := func(at time.Time) bool { return !at.Before(start) && !at.After(now) }
	var rows []storage.AttemptEntry
	for _, a := range history {
		if a.ConceptID == productConcept && !a.Timestamp.After(now) {
			rows = append(rows, a)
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
			guided = &weeklyExample{Question: parentQuestion(x.Question), Source: "practice", Assisted: true, Correction: x.Correction, Date: time.Unix(0, x.HelpedAt).UTC().Format(time.DateOnly)}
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
		r.Latest = weeklyAttempt(a)
		switch {
		case !a.Correct:
			r.State = "needs_check"
			r.Summary = "She missed the later calculation. Her earlier work is saved. A fresh check will help locate the gap."
			learned = time.Time{}
		case learned.IsZero():
			r.State = "waiting"
			r.Summary = "She solved the fresh calculation. We need another check after time away before calling it retained."
			learned = a.Timestamp
		case a.Timestamp.Sub(learned) < 7*24*time.Hour:
			r.State = "early"
			r.Summary = "She solved this calculation independently. It is too soon to call it retained."
		default:
			r.State = "retained"
			r.Summary = "She retained this calculation skill on a fresh independent question at least a week after demonstrating it."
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

func (s *Server) lanternWeekly(id string) (weeklyEvidence, error) {
	h, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return weeklyEvidence{}, err
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return weeklyEvidence{}, err
	}
	now := time.Now().UTC()
	out := summarizeLantern(h, seen, now)
	p, err := s.repo.GetProgress(id, productConcept)
	if err != nil {
		return out, err
	}
	if p != nil && p.NextReviewDue != nil && !p.NextReviewDue.IsZero() {
		out.Retention.NextDue = p.NextReviewDue.UTC().Format(time.DateOnly)
	}
	page, err := s.productPageFor(id, h)
	if err != nil {
		return out, err
	}
	var latest int64
	for _, item := range page.Items {
		if item.Method != "" && item.MethodAt > latest && item.MethodAt >= now.Add(-7*24*time.Hour).UnixNano() && item.MethodAt <= now.UnixNano() {
			out.Method = item.Method
			latest = item.MethodAt
		}
	}
	_, _, active, err := s.repo.GetServerSession(storage.QuizBookmark, id)
	if err != nil {
		return out, err
	}
	if paused(id, s.repo) {
		out.Next = "Lessons are paused. Her saved work will be here when lessons resume."
		return out, nil
	}
	if active {
		out.Next = "Resume the saved check. Her completed answers are already recorded."
		return out, nil
	}
	rec, err := s.studyChoice(id, nil, s.eng.RecommendNextReadOnly)
	if err != nil {
		return out, err
	}
	pick := rec.Primary
	if dim, err := s.pendingLessonCheck(id, pick, seen); err != nil {
		return out, err
	} else if dim != "" {
		out.Next = "She practiced with help. A fresh question will let her try " + skillName(dim) + " on her own."
		return out, nil
	}
	switch {
	case pick == nil || pick.ID == "graph":
		out.Next = "Nothing else is ready right now. Her work is saved."
	case pick.ID == "diagnostic":
		out.Next = "Start the placement check to find the right starting point."
	case pick.Kind == scheduler.KindReview && pick.ConceptID == productConcept:
		candidate, err := quiz.ReviewProduct(s.repo, id)
		if err != nil {
			return out, err
		}
		out.Next = "Review the calculation with different numbers to check what she remembers."
		if out.Retention.State == "needs_check" {
			out.Next = "Check the calculation with different numbers because the last answer needs another look."
		}
		if candidate == nil {
			pending, err := s.pendingFamilyReview(id, seen)
			if err != nil {
				return out, err
			}
			if pending == nil {
				out.Next = "A fresh question at this level is needed. The review is still due and her earlier work is saved."
			}
		}
	case pick.Kind == scheduler.KindReview:
		out.Next = "Review “" + pick.ConceptTitle + "” to check what she remembers after time away."
	case pick.Kind == scheduler.KindMasteryCheck:
		out.Next = "An independent quiz is ready to check the skills she has practiced."
	case pick.Kind == scheduler.KindPractice:
		out.Next = "Practice “" + pick.ConceptTitle + "” to strengthen a skill she needs for the next step."
	default:
		out.Next = "Learn “" + pick.ConceptTitle + "” because the skills it builds on are ready."
	}
	// A specific lesson gap can remain open when another native task
	// takes priority. Keep the two facts separate in the parent record.
	if forms, pending := quiz.MixedFollowUp(h, seen); pending && len(forms) > 0 {
		out.Next += " In this lesson, " + skillName(forms[0].Dimension) + " still needs a fresh check."
	}
	return out, nil
}

func skillName(dim quiz.LanternDimension) string {
	switch dim {
	case quiz.Application:
		return "solving a story problem"
	case quiz.Reasoning:
		return "explaining the two parts"
	case quiz.Component:
		return "multiplying by tens"
	default:
		return "the calculation"
	}
}
