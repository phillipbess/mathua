package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/storage"
)

// This bookmark holds only the current teaching prompt. All of these
// prompts are practice. Only assessments can add independent quiz evidence.
const lanternBookmark = "study_lantern"

func tableEvidence(rows []storage.AttemptEntry) map[string]storage.AttemptEntry {
	facts := map[string]storage.AttemptEntry{}
	for _, row := range rows {
		if row.ConceptID == "arith.mult.tables" && row.Source == "quiz" && newerTableAttempt(row, facts[row.Question]) {
			facts[row.Question] = row
		}
	}
	return facts
}

func knownProduct(facts map[string]storage.AttemptEntry, a, b int) bool {
	f := facts[arithmetic.MultiplicationProblem(a, b).Question]
	rev := facts[arithmetic.MultiplicationProblem(b, a).Question]
	if newerTableAttempt(rev, f) {
		f = rev
	}
	return f.Correct
}

// The cursor records the teaching prompt, never a pass for a prerequisite.
type lanternPage struct {
	Step           string `json:"step"`
	First          string `json:"first,omitempty"`
	Rows           int    `json:"rows,omitempty"`
	Width          int    `json:"width,omitempty"`
	Assisted       bool   `json:"assisted,omitempty"`
	Repaired       bool   `json:"repaired,omitempty"`
	ExampleShown   bool   `json:"example_shown,omitempty"`
	Wall23Done     bool   `json:"wall23_done,omitempty"`
	Wall23First    string `json:"wall23_first,omitempty"`
	Wall23Assisted bool   `json:"wall23_assisted,omitempty"`
	Wall23Repaired bool   `json:"wall23_repaired,omitempty"`
}

type wallCheck struct {
	step        string
	rows, width int
}

var wallFacts = []wallCheck{{"groups", 3, 4}, {"fact2", 6, 2}, {"fact3", 6, 3}, {"fact4", 6, 4}, {"fact6", 6, 6}}

func latestProduct(rows []storage.AttemptEntry, a, b int, quizOnly bool) storage.AttemptEntry {
	direct := arithmetic.MultiplicationProblem(a, b).Question
	reverse := arithmetic.MultiplicationProblem(b, a).Question
	var latest storage.AttemptEntry
	for _, r := range rows {
		if (!quizOnly || r.Source == "quiz") && r.ConceptID == productConcept && (r.Question == direct || r.Question == reverse) && newerTableAttempt(r, latest) {
			latest = r
		}
	}
	return latest
}

// Check only the missing components of this worked example. The lesson
// bookmark skips questions already handled in this sitting, including on reload.
func (s *Server) nextWallCheck(rows []storage.AttemptEntry, after string) string {
	facts := tableEvidence(rows)
	var groups storage.AttemptEntry
	for _, r := range rows {
		if r.ConceptID == "arith.mult.concept" && r.Source == "quiz" && newerTableAttempt(r, groups) {
			groups = r
		}
	}
	for _, f := range wallFacts {
		if after != "" {
			if f.step == after {
				after = ""
			}
			continue
		}
		if f.step == "groups" {
			if !groups.Correct {
				return f.step
			}
			continue
		}
		if !knownProduct(facts, f.rows, f.width) {
			return f.step
		}
	}
	tens := latestProduct(rows, 6, 20, true)
	if tens.Correct {
		return "amber"
	}
	if tens.Question == "" {
		return "tens"
	}
	if s.countedTens(tens.Answer) {
		return "units"
	}
	return "bundles"
}

func (s *Server) countedTens(answer string) bool {
	p := arithmetic.MultiplicationProblem(6, 2)
	return s.eng.GradeAnswerForQuestion(productConcept, p.Question, p.Answer, answer).Correct
}

func (s *Server) countedAddedOnes(answer string) bool {
	return s.eng.GradeAnswerForQuestion(productConcept, "120 + 3 = ?", "123", answer).Correct
}

// Derive display dimensions from the same authored prompt used for grading.
func (p lanternPage) display() lanternPage {
	switch p.Step {
	case "wall23", "wall23-meaning", "wall23-amber", "wall23-total", "wall23-done":
		p.Rows = 6
		p.Width = 23
		return p
	}
	for _, f := range wallFacts {
		if p.Step == f.step || p.Step == "model-"+f.step || p.Step == "retry-"+f.step {
			p.Rows = f.rows
			p.Width = f.width
		}
	}
	return p
}

func (s *Server) lanternPrompt(id string) (lanternPage, []storage.AttemptEntry, error) {
	return s.lanternPromptForMode(id, "")
}

func (s *Server) lanternPromptForMode(id, mode string) (lanternPage, []storage.AttemptEntry, error) {
	var page lanternPage
	if id == "" {
		return page, nil, nil
	}
	if s.quizActive(id) {
		return lanternPage{Step: "quiz"}, nil, nil
	}
	el, err := s.eng.EligibilityFor(id, productConcept)
	if err != nil || !el.Eligible {
		return page, nil, err
	}
	if el.State == "mastered" || el.State == "due_for_review" {
		return lanternPage{Step: "return"}, nil, nil
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return page, nil, err
	}
	data, _, found, err := s.repo.GetServerSession(lanternBookmark, id)
	if err != nil {
		return page, nil, err
	}
	if found {
		err = json.Unmarshal([]byte(data), &page)
		if err != nil {
			return page, nil, err
		}
	}
	// Do not show the held-out item or its example again after assessment.
	if latestProduct(rows, 26, 6, false).Question != "" {
		return lanternPage{Step: "return"}, nil, nil
	}
	if found && page.Step == "wall23-done" && mode == "1" {
		rec, err := s.eng.RecommendNext(id, nil)
		if err == nil && rec.Primary != nil && rec.Primary.Kind == "review" {
			return lanternPage{Step: "return"}, rows, nil
		}
		page.Wall23Done = true
		if page.Wall23First == "" {
			page.Wall23First = page.First
		}
		if page.Assisted {
			page.Wall23Assisted = true
		}
		if page.Repaired {
			page.Wall23Repaired = true
		}
		page.First = ""
		page.Assisted = false
		page.Repaired = false
		page.Step = s.nextWallCheck(rows, "")
		saved, err := json.Marshal(page)
		if err != nil {
			return lanternPage{}, nil, err
		}
		if err := s.repo.UpsertServerSession(lanternBookmark, id, string(saved), ""); err != nil {
			return lanternPage{}, nil, err
		}
		return page, rows, nil
	}
	if !found || page.Step == "" {
		if mode == "wall" && latestProduct(rows, 23, 6, false).Question != "" {
			return lanternPage{Step: "return"}, rows, nil
		}
		step := s.nextWallCheck(rows, "")
		if mode == "wall" && step == "amber" && !page.ExampleShown {
			page.Step = "wall23"
			saved, err := json.Marshal(page)
			if err != nil {
				return lanternPage{}, nil, err
			}
			if err := s.repo.UpsertServerSession(lanternBookmark, id, string(saved), ""); err != nil {
				return lanternPage{}, nil, err
			}
		} else {
			if mode == "1" && step == "amber" && !page.ExampleShown {
				page.ExampleShown = true
				saved, err := json.Marshal(page)
				if err != nil {
					return lanternPage{}, nil, err
				}
				if err := s.repo.UpsertServerSession(lanternBookmark, id, string(saved), ""); err != nil {
					return lanternPage{}, nil, err
				}
			}
			page.Step = step
		}
	}
	return page, rows, nil
}

func (s *Server) handleLanternGuide(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, "POST required", 405)
		return
	}
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "student identity required", 401)
		return
	}
	var req struct{ Step, Answer string }
	if decodeJSON(w, r, &req) != nil || len(req.Answer) > 64 || strings.TrimSpace(req.Answer) == "" {
		writeError(w, "invalid practice response", 400)
		return
	}
	s.lanternMu.Lock()
	defer s.lanternMu.Unlock()
	page, rows, err := s.lanternPromptForMode(id, "")
	if err != nil {
		writeError(w, "could not read practice", 500)
		return
	}
	if page.Step == "" {
		writeError(w, "lesson unavailable", 409)
		return
	}
	if req.Step != page.Step {
		writeJSON(w, map[string]any{"lantern": page.display()})
		return
	}
	// Explanations are navigation only. No model or practice answer enters
	// the native scored submission path.
	correct, ok := s.advanceWall(&page, rows, req.Answer)
	if !ok {
		writeError(w, "invalid practice action", 400)
		return
	}
	data, err := json.Marshal(page)
	if err != nil || s.repo.UpsertServerSession(lanternBookmark, id, string(data), "") != nil {
		writeError(w, "could not save practice", 500)
		return
	}
	writeJSON(w, map[string]any{"correct": correct, "lantern": page.display()})
}

func (s *Server) advanceWall(page *lanternPage, history []storage.AttemptEntry, answer string) (bool, bool) {
	step := page.Step
	rows, width := 6, 0
	var next, miss string
	switch step {
	case "units":
		if answer != "tens" && answer != "lights" {
			return false, false
		}
		page.Assisted = true
		page.Step = "bundles"
		if answer == "lights" {
			page.Step = "explainTen"
		}
		return answer == "tens", true
	case "bundles", "explainTen", "smaller":
		if answer != "continue" {
			return false, false
		}
		page.Assisted = true
		page.Step = "pause"
		facts := tableEvidence(history)
		// Never use a previously served product as an unaided repair check.
		// If neither component is known, check one fact instead of guessing.
		for _, candidate := range []struct {
			rows        int
			step, probe string
		}{{4, "check4", "pair4"}, {3, "check3", "pair3"}} {
			if (step == "smaller" && candidate.rows == 4) || latestProduct(history, candidate.rows, 20, false).Question != "" {
				continue
			}
			if knownProduct(facts, candidate.rows, 2) {
				page.Step = candidate.step
				break
			}
			if page.Step == "pause" {
				page.Step = candidate.probe
			}
		}
		return true, true
	case "pair4":
		rows, width, next, miss = 4, 2, "check4", "pause"
	case "pair3":
		rows, width, next, miss = 3, 2, "check3", "pause"
	case "tens":
		width, next, miss = 20, "amber", "bundles"
	case "check4":
		rows, width, next, miss = 4, 20, "amber", "smaller"
	case "check3":
		rows, width, next, miss = 3, 20, "amber", "pause"
	case "amber":
		width, next = 4, "total"
	case "total":
		width, next = 24, "independent"
	case "independent":
		width, next = 26, "done"
		if page.First == "" {
			page.First = strings.TrimSpace(answer)
		}
	case "wall23":
		width, next = 23, "wall23-done"
		if page.First == "" {
			page.First = strings.TrimSpace(answer)
		}
	case "wall23-meaning":
		if answer != "columns" && answer != "per_row" && answer != "whole_wall" {
			return false, false
		}
		page.Assisted = true
		page.Repaired = true
		if answer == "columns" || answer == "per_row" {
			page.Step = "wall23-amber"
			return true, true
		}
		return false, true
	case "wall23-amber":
		width, next = 3, "wall23-total"
		page.Assisted = true
		page.Repaired = true
	case "wall23-total":
		width, next = 23, "wall23-done"
		page.Assisted = true
		page.Repaired = true
	default:
		for _, f := range wallFacts {
			switch step {
			case f.step:
				rows, width, next, miss = f.rows, f.width, s.nextWallCheck(history, f.step), "model-"+f.step
			case "model-" + f.step:
				if answer != "continue" {
					return false, false
				}
				page.Step = "retry-" + f.step
				return true, true
			case "retry-" + f.step:
				// Ask for the missing group size with the visual removed.
				rows, width, next, miss = 1, f.width, s.nextWallCheck(history, f.step), "pause"
			}
		}
		if width == 0 {
			return false, false
		}
	}
	p := arithmetic.MultiplicationProblem(rows, width)
	grade := s.eng.GradeAnswerForQuestion(productConcept, p.Question, p.Answer, answer)
	if grade.Unavailable {
		return false, false
	}
	if grade.Correct {
		page.Step = next
		if next == "wall23-done" {
			page.Wall23Done = true
			page.Wall23First = page.First
			page.Wall23Assisted = page.Assisted
			page.Wall23Repaired = page.Repaired
		}
	} else {
		page.Assisted = true
		if step == "tens" && s.countedTens(answer) {
			miss = "units"
		}
		if step == "wall23" && s.countedAddedOnes(answer) {
			miss = "wall23-meaning"
			page.Repaired = true
		}
		if miss != "" {
			page.Step = miss
		}
	}
	return grade.Correct, true
}
