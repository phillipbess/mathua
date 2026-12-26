package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Exposures protect fresh forms, including ones seen with help or left
// unfinished. They cannot count as a score. Only native quiz attempts can.
const lanternSeenKey = storage.QuizExposures
const lanternCheckHref = "/goals?quiz=1&lesson=lantern"

type lanternExposure = quiz.LanternExposure

func (s *Server) lanternSeen(id string) ([]lanternExposure, error) {
	return quiz.ReadLanternExposures(s.repo, id)
}

func (s *Server) updatedLanternExposures(id string, updates []lanternExposure) (string, error) {
	seen, err := s.lanternSeen(id)
	if err != nil {
		return "", err
	}
	for _, current := range updates {
		now := time.Now().UTC().UnixNano()
		found := false
		for i, v := range seen {
			if v.ItemID != current.ItemID {
				continue
			}
			found = true
			if current.Reported {
				seen[i].Reported = true
				seen[i].Scratch = nil
			}
			if current.Clue != nil {
				seen[i].Clue = current.Clue
				seen[i].HelpedAt = now
			}
			if current.Correction != "" {
				seen[i].Correction = current.Correction
				seen[i].CorrectedAt = now
			}
			break
		}
		if !found {
			if current.Question == "" {
				return "", errors.New("no corresponding served question")
			}
			current.ServedAt = now
			seen = append(seen, current)
		}
	}
	b, err := json.Marshal(seen)
	return string(b), err
}

// This is the same admission decision for the visible link and its POST.
// Nothing in the unscored lesson bookmark can open a quiz.
func (s *Server) availableLanternForms(id string) ([]quiz.LanternForm, error) {
	forms, _, err := s.lanternFormsFor(id, s.eng.RecommendNext)
	return forms, err
}

func (s *Server) lanternFormsFor(id string, next nextChoice) ([]quiz.LanternForm, bool, error) {
	if !s.grade4 || id == "" || paused(id, s.repo) {
		return nil, false, nil
	}
	eligible, err := s.eng.EligibilityFor(id, productConcept)
	if err != nil || !eligible.Eligible || eligible.State == "mastered" || eligible.State == "due_for_review" {
		return nil, false, err
	}
	rec, err := next(id, nil)
	if err != nil || nativeTaskFirst(rec.Primary) {
		return nil, false, err
	}
	due, err := s.eng.QuizDue(id)
	if err != nil {
		return nil, false, err
	}
	if due {
		hasCandidates, err := s.eng.HasQuizCandidates(id)
		if err != nil || hasCandidates {
			return nil, false, err
		}
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, false, err
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return nil, false, err
	}
	evidence := quiz.EvidenceForLantern(rows)
	if group := quiz.LatestGrouping(rows); group.Question != "" && !group.Correct {
		return nil, false, nil
	}
	if forms, pending := mixedRecheck(rows, seen); pending {
		if len(forms) == 0 {
			return nil, false, nil
		}
		_, _, mixed := lessonCorrections(seen, forms[0].Dimension, "")
		return forms, mixed, nil
	}
	facts := quiz.TableEvidence(rows)
	questions := make(map[string]bool)
	for _, a := range rows {
		if a.ConceptID == productConcept {
			questions[a.Question] = true
		}
	}
	for _, ex := range seen {
		questions[ex.Question] = true
	}
	selected := map[quiz.LanternDimension]bool{}
	var forms []quiz.LanternForm
	for _, f := range quiz.LanternForms {
		if selected[f.Dimension] || evidence[f.Dimension].Correct {
			continue
		}
		if f.PreviouslySeen(questions) {
			continue
		}
		// A more recent relevant miss takes precedence over broad placement.
		fact := quiz.LatestTableFact(facts, f.Rows, f.Width%10)
		tens := latestProduct(rows, f.Rows, f.Width/10*10, true)
		if (fact.Question != "" && !fact.Correct) || (tens.Question != "" && !tens.Correct) {
			continue
		}
		forms = append(forms, f)
		selected[f.Dimension] = true
	}
	forms, pending := lessonRecheck(forms, seen, rows)
	return forms, pending, nil
}

// Count consecutive corrections for one skill. A mixed check starts its own
// run. Its one-question follow-up is served as a normal lesson check.
func lessonCorrections(seen []lanternExposure, dim quiz.LanternDimension, current string) (count int, last lanternExposure, fromMixed bool) {
	for i := len(seen) - 1; i >= 0; i-- {
		x := seen[i]
		if x.Reported || x.Product != nil || x.ReviewSession != "" || (current != "" && x.ItemID == current) || quiz.LanternSkill(x.Question) != dim {
			continue
		}
		if x.Correction == "" {
			break
		}
		if count == 0 {
			last = x
		}
		count++
		if x.Mixed {
			return count, last, true
		}
	}
	return count, last, false
}

func waitAfterCorrections(n int, at int64, rows []storage.AttemptEntry) bool {
	return n > 1 && !slices.ContainsFunc(rows, func(row storage.AttemptEntry) bool {
		// Learn records a graded answer as practice. Guided corrections
		// live in the bookmark and never create an attempt.
		return row.Timestamp.After(time.Unix(0, at)) && (row.Source == "practice" || row.Source == "quiz" || row.Source == "review")
	})
}

// A pause after two corrections applies to the skill just practiced.
func mixedRecheck(rows []storage.AttemptEntry, seen []lanternExposure) ([]quiz.LanternForm, bool) {
	return quiz.MixedFollowUp(rows, seen, func(dim quiz.LanternDimension) bool {
		n, last, mixed := lessonCorrections(seen, dim, "")
		return mixed && waitAfterCorrections(n, last.CorrectedAt, rows)
	})
}

// A corrected answer leaves its dimension open. Continue with one
// eligible, unseen form in teaching order. After a second correction,
// teach a smaller example and let Mathua give other work before another
// check. Refreshing the page is not another attempt.
func lessonRecheck(forms []quiz.LanternForm, seen []lanternExposure, rows []storage.AttemptEntry) ([]quiz.LanternForm, bool) {
	for _, f := range forms {
		n, last, mixed := lessonCorrections(seen, f.Dimension, "")
		if n == 0 || mixed {
			continue
		}
		if waitAfterCorrections(n, last.CorrectedAt, rows) {
			return nil, false
		}
		return []quiz.LanternForm{f}, true
	}
	return forms, false
}

// Direct entry and the home card must yield to the same native tasks.
func nativeTaskFirst(head *scheduler.Recommendation) bool {
	return head == nil || head.ID == "paused" || head.ID == "diagnostic" ||
		head.Kind == scheduler.KindReview || head.Kind == scheduler.KindMasteryCheck ||
		(head.Kind == scheduler.KindPractice && head.Reason == scheduler.ReasonPrerequisite)
}

// A pending correction is a continuation of an eligible lesson. The
// parent's read-only forecast and the home card share this decision.
func (s *Server) pendingLessonCheck(id string, head *scheduler.Recommendation, seen []lanternExposure) (quiz.LanternDimension, error) {
	if nativeTaskFirst(head) {
		return "", nil
	}
	for _, x := range seen {
		if x.Correction == "" || x.Product != nil || x.Reported || x.ReviewSession != "" {
			continue
		}
		forms, pending, err := s.lanternFormsFor(id, s.eng.RecommendNextReadOnly)
		if err != nil || !pending || len(forms) == 0 {
			return "", err
		}
		return forms[0].Dimension, nil
	}
	return "", nil
}

func (s *Server) displayLantern(id string, page lanternPage) lanternPage {
	page.AssessmentHref, page.AssessmentLabel = "", ""
	if page.Step == "quiz" {
		s.mu.Lock()
		active := s.liveQuizSessionLocked(id)
		if active != nil && active.Lantern != nil {
			page.NextHref = lanternCheckHref + "&resume=1"
			page.NextLabel = "Resume lesson check"
		}
		s.mu.Unlock()
	} else if page.Step != "return" {
		if forms, err := s.availableLanternForms(id); err == nil && len(forms) > 0 {
			page.AssessmentHref = lanternCheckHref
			page.AssessmentLabel = "Take lesson check"
		}
	}
	return page.display()
}

func (s *Server) startLanternAssessment(w http.ResponseWriter, id string) {
	if id == "" {
		writeError(w, "Start with your own profile.", 401)
		return
	}
	forms, err := s.availableLanternForms(id)
	if err != nil {
		writeError(w, "Could not check lesson progress.", 500)
		return
	}
	if len(forms) == 0 {
		writeError(w, "Your next task is on Learn.", 409)
		return
	}
	s.startLanternForms(w, id, forms, false)
}

func (s *Server) startLanternForms(w http.ResponseWriter, id string, forms []quiz.LanternForm, mixed bool) {
	// One native quiz slot for each chosen dimension of the same concept.
	q := quiz.NewEngine(s.eng.GetDAG(), s.eng.GetGeneratorRegistry())
	order := make([]*concepts.Concept, len(forms))
	for i := range order {
		order[i] = s.eng.GetDAG().Concept(productConcept)
	}
	sess := q.Start(order)
	sess.StudentID = id
	sess.ID = newUUID()
	sess.Lantern = &quiz.LanternCheck{Forms: forms, Mixed: mixed}
	if err := s.serveLanternForm(sess); err != nil {
		writeError(w, "Could not save this question.", 500)
		return
	}
	s.mu.Lock()
	s.quizSessions[sess.ID] = sess
	s.quizCreated[sess.ID] = time.Now()
	s.mu.Unlock()
	s.writeQuizSessionStart(w, sess, id)
}
