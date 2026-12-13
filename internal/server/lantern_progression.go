package server

import (
	"encoding/json"
	"fmt"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

const productLearnHref = "/learn?concept=arith.mult.double"

func (s *Server) productPage(id string) (lanternPage, error) {
	return s.productPageFor(id, nil)
}

// Take lesson check is available during practice. A saved warm-up cannot
// cover the next assignment once all three independent skills are on record.
// Derive this on read so older profiles keep their work and need no migration.
func (s *Server) productPageFor(id string, rows []storage.AttemptEntry) (p lanternPage, err error) {
	raw, _, found, err := s.repo.GetServerSession(lanternBookmark, id)
	if err != nil || !found {
		return p, err
	}
	if err = json.Unmarshal([]byte(raw), &p); err != nil {
		return p, err
	}
	switch p.Step {
	case "", "return", "stretch", "stretch-done", "done", "transfer-done", "context-done":
		return p, nil
	}
	if rows == nil {
		rows, err = s.repo.GetAttemptsForStudent(id)
		if err != nil {
			return p, err
		}
	}
	if quiz.EvidenceForLantern(rows).Complete() {
		p.Step = "return"
	}
	return p, nil
}

func (s *Server) productStretch(id string, rows []storage.AttemptEntry) (*quiz.ProductTask, error) {
	return s.productStretchFor(id, rows, s.eng.RecommendNext)
}

func (s *Server) productStretchFor(id string, rows []storage.AttemptEntry, nextTask nextChoice) (*quiz.ProductTask, error) {
	e := quiz.EvidenceForLantern(rows)
	if !e.Complete() || paused(id, s.repo) {
		return nil, nil
	}
	r, w, ok := quiz.LanternProduct(e[quiz.Calculation].Question)
	if !ok {
		return nil, nil
	}
	rec, err := nextTask(id, nil)
	if err != nil || rec.Primary == nil || rec.Primary.ConceptID != productConcept ||
		(rec.Primary.Kind != "learn" && rec.Primary.Kind != "practice") {
		return nil, err
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return nil, err
	}
	page, err := s.productPageFor(id, rows)
	if err != nil {
		return nil, err
	}
	switch page.Step {
	case "", "return", "done", "transfer-done", "context-done", "stretch", "stretch-done":
	default:
		return nil, nil
	}
	for _, q := range page.Previous {
		seen = append(seen, lanternExposure{Question: q})
	}
	if old := page.Stretch; old != nil {
		if old.Origin != e[quiz.Calculation].ID {
			seen = append(seen, lanternExposure{Question: fmt.Sprintf("%d × %d = ?", old.Rows, old.Width)})
		} else if page.Step == "stretch-done" {
			return nil, nil
		}
	}
	return quiz.PickProduct(rows, seen, quiz.HigherTens, r, w), nil
}

type productDecision struct {
	Reason   string `json:"reason"`
	Question string `json:"question,omitempty"`
	Assisted bool   `json:"assisted"`
	First    string `json:"first,omitempty"`
}

// A scheduled product may use a graduated practice wall. A saved wall
// cannot displace a newer native assignment or an unfinished repair.
func (s *Server) selectStretchPage(id string, p *lanternPage, history []storage.AttemptEntry) (bool, error) {
	next, err := s.productStretch(id, history)
	if err != nil {
		return false, err
	}
	if p.Stretch != nil {
		if p.Step == "stretch" && next != nil && p.Stretch.Version == next.Version && p.Stretch.Origin == next.Origin && next.Width == p.Width && next.Rows == p.Rows {
			return true, nil
		}
		if next == nil || p.Stretch.Origin == next.Origin {
			*p = lanternPage{Step: "return"}
			s.populateNextAction(id, p)
			return true, nil
		}
		p.Previous = append(p.Previous, fmt.Sprintf("%d × %d = ?", p.Rows, p.Width))
		if p.Items != nil {
			p.Items[fmt.Sprintf("wall%dby%d", p.Rows, p.Width)] = p.Items["stretch"]
			delete(p.Items, "stretch")
		}
	}
	if next == nil {
		// Returning via a bookmark must not start the example over once
		// all three independent checks are already on record.
		if (p.Step == "" || p.Step == "return") && quiz.EvidenceForLantern(history).Complete() {
			*p = lanternPage{Step: "return"}
			s.populateNextAction(id, p)
			return true, nil
		}
		return false, nil
	}
	p.resetItemState()
	p.Stretch = next
	p.Rows, p.Width = next.Rows, next.Width
	// Reserve revision space for edits on this assignment. A stale
	// answer after a hint must not match the very next attempt ID.
	p.Revision = uint64(next.Origin) << 16
	p.Step = "stretch"
	p.Result = ""
	return true, s.saveLanternPage(id, *p)
}

func (s *Server) productDecisionFor(id string) (*productDecision, error) {
	p, err := s.productPage(id)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, err
	}
	latest := quiz.EvidenceForLantern(rows)[quiz.Calculation]
	seen, err := s.lanternSeen(id)
	if err != nil {
		return nil, err
	}
	for i := len(seen) - 1; i >= 0; i-- {
		ex := seen[i]
		if ex.Product == nil || ex.Reported {
			continue
		}
		if ex.Clue != nil {
			return &productDecision{Reason: "The learner asked for help. That answer counted as practice and earned no independent credit.", Assisted: true}, nil
		}
		if latest.Question != ex.Question {
			return &productDecision{Reason: ex.Product.ReportReason(), Question: fmt.Sprintf("What is %d × %d?", ex.Product.Rows, ex.Product.Width), Assisted: ex.Product.AfterClue}, nil
		}
		break
	}
	if p.Stretch != nil && p.Stretch.Origin == latest.ID {
		return &productDecision{Reason: p.Stretch.ReportReason(), Question: fmt.Sprintf("%d rows of %d lights. How many lights altogether?", p.Rows, p.Width), First: latest.Answer}, nil
	}
	return nil, nil
}
