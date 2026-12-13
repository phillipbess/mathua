package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/quiz"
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
	if !s.grade4 || id == "" || paused(id, s.repo) {
		return nil, nil
	}
	eligible, err := s.eng.EligibilityFor(id, productConcept)
	if err != nil || !eligible.Eligible || eligible.State == "mastered" || eligible.State == "due_for_review" {
		return nil, err
	}
	rec, err := s.eng.RecommendNext(id, nil)
	if err != nil || rec.Primary == nil {
		return nil, err
	}
	if rec.Primary.Kind == "review" || rec.Primary.Kind == "mastery_check" || rec.Primary.ID == "diagnostic" {
		return nil, nil
	}
	due, err := s.eng.QuizDue(id)
	if err != nil {
		return nil, err
	}
	if due {
		hasCandidates, err := s.eng.HasQuizCandidates(id)
		if err != nil || hasCandidates {
			return nil, err
		}
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, err
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return nil, err
	}
	evidence := quiz.EvidenceForLantern(rows)
	if group := quiz.LatestGrouping(rows); group.Question != "" && !group.Correct {
		return nil, nil
	}
	if forms, pending := quiz.MixedFollowUp(rows, seen); pending {
		return forms, nil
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
	return forms, nil
}

func (s *Server) displayLantern(id string, page lanternPage) lanternPage {
	page.AssessmentHref, page.AssessmentLabel = "", ""
	if page.Step == "quiz" {
		s.mu.Lock()
		active := s.liveQuizSessionLocked(id)
		if active != nil && active.Lantern != nil {
			page.NextHref = lanternCheckHref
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
