package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/quiz"
)

func (s *Server) serveLanternForm(sess *quiz.Session, updates ...lanternExposure) error {
	c := sess.Lantern
	f := c.Forms[sess.Index]
	item := newUUID()
	p := arithmetic.MultiplicationProblem(f.Width, f.Rows)
	p.Question = f.Prompt()
	if f.Dimension == quiz.Reasoning {
		p.Answer, _ = splitProductAnswer(f.Split(), f.PartialCounts())
	}
	rotateQuizWork(sess)
	c.Choices = lanternChoices(f)
	c.ItemID = item
	c.Guided, c.AfterMiss, c.LastMiss = false, false, ""
	sess.LastProblem = &p
	sess.LastConceptID = productConcept
	sess.QuestionStarted = time.Now().UTC()
	return s.persistQuiz(sess, false, append(updates, lanternExposure{Question: p.Question, ItemID: item, Mixed: c.Mixed})...)
}

func currentLanternIndex(sess *quiz.Session) int {
	pos := sess.Index
	if sess.Lantern.AfterMiss {
		pos--
	}
	return pos
}

func guideLanternForm(f quiz.LanternForm) string {
	return guideLanternFormWithMiss(f, "")
}

// guideLanternFormWithMiss gives targeted post-verdict story coaching only
// after an independent miss has already been committed. A live independent
// item never calls this helper, and scoring is never altered.
func guideLanternFormWithMiss(f quiz.LanternForm, missed string) string {
	split := f.Split()
	tens, ones := split[0][1], split[1][1]
	switch f.Dimension {
	case quiz.Component:
		return fmt.Sprintf("Each group has %d tens. Count the tens in all %d groups, then write how many ones that makes.", tens/10, f.Rows)
	case quiz.Application:
		if missed != "" {
			if sub, err := strconv.Atoi(strings.TrimSpace(strings.ReplaceAll(missed, ",", ""))); err == nil {
				tensOnly := f.Rows * tens
				if sub == tensOnly+ones {
					if f.Unit() == "books" {
						return fmt.Sprintf("Each shelf has %d and %d more. How many shelves have those extra %d?", tens, ones, ones)
					}
					return fmt.Sprintf("Each tray has %d and %d more. How many trays have those extra %d?", tens, ones, ones)
				}
				if sub == tensOnly {
					if f.Unit() == "books" {
						return fmt.Sprintf("%d counts %d books on each of the %d shelves. Now include the %d extra books on each shelf.", tensOnly, tens, f.Rows, ones)
					}
					return fmt.Sprintf("%d counts %d muffins on each of the %d trays. Now include the %d extra muffins on each tray.", tensOnly, tens, f.Rows, ones)
				}
			}
		}
		if f.Unit() == "books" {
			return fmt.Sprintf("Each shelf has %d books. Count %d books on every shelf, then include the other %d books on each shelf.", f.Width, tens, ones)
		}
		return fmt.Sprintf("There are %d equal trays. Count the muffins in groups of %d first, then count the %d extra muffins on each tray.", f.Rows, tens, ones)
	case quiz.Reasoning:
		return fmt.Sprintf("Split each row into %d lights and %d lights. Each row has both parts. Count each part across all %d rows.", tens, ones, f.Rows)
	default:
		return fmt.Sprintf("Break %d into %d and %d. Find %d groups of each part, then add the two counts.", f.Width, tens, ones, f.Rows)
	}
}

// Give a smaller example in the same units as the question, only in
// unscored practice. Whole tens do not need a split into two products.
func smallerLessonExample(f quiz.LanternForm) (map[string]string, string) {
	example := map[string]string{
		"title": "3 × 12", "split": "12 = 10 + 2",
		"tens": "3 × 10 = 30", "ones": "3 × 2 = 6", "total": "30 + 6 = 36",
	}
	parts := f.Split()
	tens, ones := parts[0][1], parts[1][1]
	switch f.Dimension {
	case quiz.Component:
		return map[string]string{
			"title": "3 × 20", "split": "20 is 2 tens",
			"tens": "3 × 2 tens = 6 tens", "ones": "6 tens = 60 ones", "total": "3 × 20 = 60",
		}, guideLanternForm(f)
	case quiz.Application:
		if f.Unit() == "books" {
			example["title"] = "3 shelves of 12 books"
			return example, fmt.Sprintf("Now try %d shelves of %d books. Count %d books on each shelf, then %d more on each shelf. Add the two counts.", f.Rows, f.Width, tens, ones)
		}
		example["title"] = "3 trays of 12 muffins"
		return example, fmt.Sprintf("Now try %d trays of %d. Count %d muffins on each tray, then %d more on each tray. Add the two counts.", f.Rows, f.Width, tens, ones)
	case quiz.Reasoning:
		example["title"] = "3 rows of 12 lights"
		return example, fmt.Sprintf("Now split each row of %d into %d and %d. Count each part across all %d rows.", f.Width, tens, ones, f.Rows)
	default:
		return example, fmt.Sprintf("Now try %d × %d. Multiply %d and %d by %d, then add your two answers.", f.Rows, f.Width, tens, ones, f.Rows)
	}
}

func (s *Server) writeLanternQuestion(w http.ResponseWriter, sess *quiz.Session, feedback string, correct *bool) {
	c := sess.Lantern
	index := currentLanternIndex(sess)
	f := c.Forms[index]
	state := map[string]any{"phase": "question", "position": index + 1, "total": len(c.Forms), "item_id": c.ItemID, "prompt": f.Prompt(), "unit": f.Unit()}
	state["work_id"] = sess.WorkID
	if c.Mixed {
		state["mixed"] = true
	}
	if !c.Guided && (sess.Draft.Answer != "" || sess.Draft.Choice != "" || len(sess.Draft.Counts) > 0 || sess.Draft.Scratch != "") {
		state["draft"] = sess.Draft
	}
	if c.Guided {
		state["phase"] = "practice"
		state["draft"] = sess.Draft
		missed := ""
		if c.AfterMiss {
			missed = c.LastMiss
		}
		state["guidance"] = guideLanternFormWithMiss(f, missed)
		if !c.Mixed {
			seen, err := s.lanternSeen(sess.StudentID)
			if err != nil {
				writeError(w, "We could not reopen practice. Please try again.", 503)
				return
			}
			if n, _, _ := lessonCorrections(seen, f.Dimension, c.ItemID); n > 0 {
				state["example"], state["guidance"] = smallerLessonExample(f)
			}
		}
	}
	if len(c.Choices) > 0 {
		options := make([]map[string]any, 0, len(c.Choices))
		for _, o := range c.Choices {
			options = append(options, map[string]any{"id": o.ID, "terms": [2]string{lanternTerm(o.Terms[0]), lanternTerm(o.Terms[1])}})
		}
		state["options"] = options
	}
	out := map[string]any{"session_id": sess.ID, "concept_id": productConcept, "grade4": true, "closed_book": !c.Guided, "lesson": state, "done": false}
	if feedback != "" {
		out["feedback"] = feedback
	}
	if correct != nil {
		out["correct"] = *correct
	}
	writeJSON(w, out)
}

func invalidLessonInput(w http.ResponseWriter, split bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if split {
		writeJSON(w, map[string]any{"invalid_split": true, "error": "Choose an expression and enter one whole number for each part."})
	} else {
		writeJSON(w, map[string]any{"invalid_count": true, "error": "Enter one whole number."})
	}
}

func beginLanternCorrection(sess *quiz.Session, missed string) {
	c := sess.Lantern
	c.Guided, c.AfterMiss, c.LastMiss = true, true, strings.TrimSpace(missed)
	rotateQuizWork(sess)
	sess.Practice = append(sess.Practice, quiz.PracticeItem{Question: sess.LastProblem.Question})
}

func (s *Server) answerLanternAssessment(w http.ResponseWriter, sess *quiz.Session, item, question string, draft quiz.LanternDraft, clue bool, elapsed float64) {
	c := sess.Lantern
	if c.ItemID != item || sess.LastProblem.Question != question {
		writeError(w, "This question has changed. Reopen your check.", 409)
		return
	}
	if len(draft.Choice) > 32 || len(draft.Counts) > 2 || len(draft.Answer) > 512 {
		invalidLessonInput(w, len(c.Choices) > 0)
		return
	}
	for _, n := range draft.Counts {
		if len(n) > maxLanternCountLen {
			invalidLessonInput(w, true)
			return
		}
	}
	if clue {
		if !c.Guided {
			if !validQuizDraft(sess, draft) {
				invalidLessonInput(w, len(c.Choices) > 0)
				return
			}
			c.Guided = true
			rotateQuizWork(sess)
			sess.Draft = draft
			sess.Practice = append(sess.Practice, quiz.PracticeItem{Question: question, Draft: draft.Answer})
			if !s.saveQuizOrReport(w, sess, false, lanternExposure{ItemID: item, Clue: &draft}) {
				return
			}
		}
		s.writeLanternQuestion(w, sess, "", nil)
		return
	}
	var updates []lanternExposure
	answer, valid := lanternResponse(c, draft)
	if !valid {
		invalidLessonInput(w, len(c.Choices) > 0)
		return
	}
	expected := sess.LastProblem.Answer
	q := quiz.NewEngine(s.eng.GetDAG(), s.eng.GetGeneratorRegistry())
	feedback := "Previous answer correct."
	if c.Guided {
		grade := s.eng.GradeAnswerForQuestion(productConcept, question, expected, answer)
		if grade.Unavailable {
			writeError(w, "We couldn’t check that answer. Please try again.", 503)
			return
		}
		if !grade.Correct {
			sess.Draft = draft
			if !s.saveQuizOrReport(w, sess, false) {
				return
			}
			s.writeLanternQuestion(w, sess, "Check each part and try again.", nil)
			return
		}
		updates = append(updates, lanternExposure{ItemID: item, Correction: answer})
		sess.Practice[len(sess.Practice)-1].Answer = answer
		if !c.AfterMiss {
			q.SkipQuestion(sess)
		}
		feedback = "Practice complete."
	} else {
		elapsed = effectiveAnswerElapsed(elapsed, sess.QuestionElapsed(time.Now()))
		if elapsed < MinAnswerSeconds {
			writeError(w, "Give the question a moment and try again.", 400)
			return
		}
		beforeStatus, beforeDue := "UNSEEN", ""
		if s.grade4 && sess.StudentID != "" {
			if bp, berr := s.repo.GetProgress(sess.StudentID, productConcept); berr == nil {
				beforeStatus, beforeDue = grade4ProgressSnapshot(bp)
			}
		}
		result, err := s.eng.SubmitLanternCheck(sess.StudentID, c.ItemID, question, expected, answer, elapsed)
		if err != nil || result == nil || result.Ungraded {
			s.forgetQuiz(sess)
			writeError(w, "Could not save your answer. Please try again.", 503)
			return
		}
		if s.grade4 && sess.StudentID != "" && !result.Replayed && result.AttemptRowID > 0 {
			afterStatus, afterDue := beforeStatus, beforeDue
			if ap, aerr := s.repo.GetProgress(sess.StudentID, productConcept); aerr == nil {
				afterStatus, afterDue = grade4ProgressSnapshot(ap)
			}
			// Reflect strictly what answerLanternAssessment / writeLanternQuestion
			// sends on the wire: on a miss it opens guided correction with coaching
			// guidance ("Let’s work through this one together."); on a correct answer
			// it sends no instructional feedback or diagnosis.
			fbIncluded := !result.Correct
			intervention := "none"
			if !result.Correct {
				intervention = "coaching_feedback"
			}
			s.recordGrade4AttemptDiag(
				sess.StudentID, "quiz", productConcept, sess.ID, c.ItemID, question,
				result.AttemptRowID, beforeStatus, beforeDue, afterStatus, afterDue,
				result.Correct, result.Ungraded, false, fbIncluded, "none", intervention, nil,
			)
		}
		q.RecordAnswer(sess, productConcept, result.Correct)
		if !result.Correct {
			// The first response is already committed. A correction can never
			// overwrite it, score a second result or duplicate the original post.
			beginLanternCorrection(sess, answer)
			if !s.saveQuizOrReport(w, sess, false) {
				return
			}
			s.writeLanternQuestion(w, sess, "Let’s work through this one together.", &result.Correct)
			return
		}
	}
	wasIndependent := !c.Guided
	var correct *bool
	if wasIndependent {
		correct = &wasIndependent
	}
	if q.IsComplete(sess) {
		if !s.saveQuizOrReport(w, sess, true, updates...) {
			return
		}
		guidance := "Your answers are saved. Let’s see what’s next."
		if len(sess.Practice) > 0 {
			guidance = "You worked through a tricky part. Your practice is saved."
		}
		completion := map[string]any{
			"phase": "complete", "position": len(c.Forms), "total": len(c.Forms), "guidance": guidance, "next_href": "/learn", "next_label": "Back to Learn",
		}
		if c.Mixed {
			completion["mixed"] = true
			if forms, err := s.availableLanternForms(sess.StudentID); err == nil && len(forms) == 1 {
				completion["guidance"] = "You worked through a tricky part. We’ll check it again with a fresh question."
				completion["next_href"], completion["next_label"] = lanternCheckHref, "Try one fresh question"
			}
		}
		out := map[string]any{"done": true, "session_id": sess.ID, "concept_id": productConcept, "feedback": feedback, "lesson": completion}
		if correct != nil {
			out["correct"] = *correct
		}
		writeJSON(w, out)
		return
	}
	if err := s.serveLanternForm(sess, updates...); err != nil {
		writeError(w, "Your work is saved. Reopen your check for the next question.", 500)
		return
	}
	s.writeLanternQuestion(w, sess, feedback, correct)
}
