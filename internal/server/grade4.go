package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/quiz"
)

const productConcept = "arith.mult.double"

type practiceView struct {
	Rows    int    `json:"rows"`
	Columns int    `json:"columns"`
	Draft   string `json:"draft"`
	Model   bool   `json:"model"`
}

func productPractice(sess *quiz.Session) *practiceView {
	n := len(sess.Practice)
	if n == 0 || sess.LastConceptID != productConcept || sess.LastProblem == nil {
		return nil
	}
	last := sess.Practice[n-1]
	if last.Question != sess.LastProblem.Question {
		return nil
	}
	a, _ := strconv.Atoi(sess.LastProblem.Facts["a"])
	b, _ := strconv.Atoi(sess.LastProblem.Facts["b"])
	return &practiceView{Rows: b, Columns: a, Draft: last.Draft, Model: last.Answer != ""}
}

// A clue changes the pending item before any help crosses the wire. Only
// independent submissions fall through to the normal quiz commit.
func (s *Server) handleProductPractice(w http.ResponseWriter, sess *quiz.Session, question, answer, scratch string, clue, dontKnow bool) bool {
	p := sess.LastProblem
	if question != p.Question {
		writeError(w, "question changed, reopen the quiz", 409)
		return true
	}
	view := productPractice(sess)
	if clue {
		if view == nil {
			a, _ := strconv.Atoi(p.Facts["a"])
			b, _ := strconv.Atoi(p.Facts["b"])
			if a < 10 || a > 99 || b < 2 || b > 9 {
				writeError(w, "missing product facts", 409)
				return true
			}
			sess.Practice = append(sess.Practice, quiz.PracticeItem{Question: p.Question, Draft: answer})
			var updates []lanternExposure
			if task := sess.Product; task != nil {
				updates = append(updates, lanternExposure{ItemID: task.ID, Clue: &quiz.LanternDraft{Answer: answer}})
			}
			rotateQuizWork(sess)
			sess.Draft = quiz.LanternDraft{Answer: answer, Scratch: scratch}
			if !s.saveQuizOrReport(w, sess, false, updates...) {
				return true
			}
			view = productPractice(sess)
		}
		writeJSON(w, map[string]any{"done": false, "practice": view, "work_id": sess.WorkID, "draft": sess.Draft})
		return true
	}
	if view == nil {
		return false
	}
	if view.Model || dontKnow || strings.TrimSpace(answer) == "" {
		writeError(w, "practice response required", 409)
		return true
	}
	result := s.eng.GradeAnswerForQuestion(productConcept, p.Question, p.Answer, answer)
	if result.Unavailable {
		writeError(w, "practice grading unavailable", 503)
		return true
	}
	n := len(sess.Practice)
	var updates []lanternExposure
	if task := sess.Product; task != nil {
		updates = append(updates, lanternExposure{ItemID: task.ID, Correction: answer})
	}
	reply := map[string]any{"done": false, "practice_correct": result.Correct, "solution": p.Answer}
	if n == 1 && result.Correct {
		// Hold the rows and tens fixed. Avoid repeating a previously graded stem.
		rows, err := s.repo.GetAttemptsForStudent(sess.StudentID)
		if err != nil {
			writeError(w, "could not check previous questions", 500)
			return true
		}
		var peer *quiz.ProductTask
		if sess.Product != nil {
			exposures, err := quiz.ProductExposures(s.repo, sess.StudentID)
			if err != nil {
				writeError(w, "could not check previous products", 500)
				return true
			}
			peer = quiz.PickProduct(rows, exposures, quiz.ParallelProduct, view.Rows, view.Columns)
			if peer != nil {
				peer.AfterClue = true
				peer.Reason = peer.ReportReason()
			}
		}
		// A correct independent table check is a prerequisite for changing
		// the ones digit. A later miss on either factor order blocks reuse.
		seen := map[string]bool{p.Question: true}
		facts := quiz.TableEvidence(rows)
		for _, row := range rows {
			if row.ConceptID == productConcept {
				seen[row.Question] = true
			}
		}
		for ones := 2; ones <= 9; ones++ {
			a := view.Columns/10*10 + ones
			if sess.Product != nil && (peer == nil || a != peer.Width) {
				continue
			}
			if !quiz.EquivalentWall(view.Rows, view.Columns, a) {
				continue
			}
			if !knownProduct(facts, view.Rows, ones) {
				continue
			}
			next := arithmetic.MultiplicationProblem(a, view.Rows)
			if seen[next.Question] || seen[arithmetic.MultiplicationProblem(view.Rows, a).Question] {
				continue
			}
			next.Difficulty = p.Difficulty
			sess.Practice[n-1].Answer = answer
			sess.Product = peer
			sess.LastProblem = &next
			sess.QuestionStarted = time.Now().UTC()
			rotateQuizWork(sess)
			if !s.saveQuizOrReport(w, sess, false, updates...) {
				return true
			}
			reply["work_id"] = sess.WorkID
			reply["replacement"] = next.Question
			writeJSON(w, reply)
			return true
		}
	}
	// After two clues or an exhausted set, teach and leave this slot unscored.
	sess.Practice[n-1].Answer = answer
	rotateQuizWork(sess)
	if !s.saveQuizOrReport(w, sess, false, updates...) {
		return true
	}
	reply["work_id"] = sess.WorkID
	reply["practice"] = productPractice(sess)
	writeJSON(w, reply)
	return true
}

func equivalentWall(rows, from, to int) bool { return quiz.EquivalentWall(rows, from, to) }
