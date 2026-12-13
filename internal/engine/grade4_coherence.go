package engine

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/grader"
)

var (
	g4LatexFracRe    = regexp.MustCompile(`\\(?:d|t)?frac\{(-?\d+)\}\{(-?\d+)\}`)
	g4PlainFracRe    = regexp.MustCompile(`^(-?\d+)\s*/\s*(\d+)$`)
	g4MixedRe        = regexp.MustCompile(`^(-?\d+)\s+(\d+)\s*/\s*(\d+)$`)
	g4ChoiceBlockRe  = regexp.MustCompile(`\n\nA\)\s+`)
	g4DivRemainderRe = regexp.MustCompile(`divided by (\d+)`)
)

// g4CleanMath strips outer math delimiters and normalizes MathLive \frac{a}{b}
// into a/b so form checks work identically for typed text and MathLive output.
func g4CleanMath(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, `\(`)
	s = strings.TrimSuffix(s, `\)`)
	s = strings.TrimPrefix(s, `\[`)
	s = strings.TrimSuffix(s, `\]`)
	s = strings.Trim(s, "$")
	s = strings.ReplaceAll(s, `\ `, " ")
	s = strings.ReplaceAll(s, `\,`, " ")
	s = g4LatexFracRe.ReplaceAllString(s, " $1/$2 ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func g4ParseSimpleFraction(s string) (num, den int64, ok bool) {
	c := g4CleanMath(s)
	m := g4PlainFracRe.FindStringSubmatch(c)
	if m == nil {
		return 0, 0, false
	}
	n, err1 := strconv.ParseInt(m[1], 10, 64)
	d, err2 := strconv.ParseInt(m[2], 10, 64)
	if err1 != nil || err2 != nil || d <= 0 {
		return 0, 0, false
	}
	return n, d, true
}

func g4ParseMixedNumber(s string) (whole, num, den int64, ok bool) {
	c := g4CleanMath(s)
	m := g4MixedRe.FindStringSubmatch(c)
	if m == nil {
		return 0, 0, 0, false
	}
	w, err1 := strconv.ParseInt(m[1], 10, 64)
	n, err2 := strconv.ParseInt(m[2], 10, 64)
	d, err3 := strconv.ParseInt(m[3], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || w <= 0 || n <= 0 || d <= 0 || n >= d {
		return 0, 0, 0, false
	}
	return w, n, d, true
}

func g4ParseRat(s string) (*big.Rat, bool) {
	c := g4CleanMath(s)
	if w, n, d, ok := g4ParseMixedNumber(c); ok {
		return big.NewRat(w*d+n, d), true
	}
	if n, d, ok := g4ParseSimpleFraction(c); ok {
		return big.NewRat(n, d), true
	}
	r, ok := new(big.Rat).SetString(c)
	if !ok {
		return nil, false
	}
	return r, true
}

func g4IsComparisonToken(s string) bool {
	switch strings.TrimSpace(s) {
	case "<", ">", "=", "<=", ">=":
		return true
	}
	return false
}

// grade4GradeAnswer applies Grade 4 form-fidelity and choice-routing rules when
// e.grade4 is enabled. It returns (result, true) when it handled grading, or
// (zero, false) to fall through to Mathua's standard grader unchanged.
func (e *Engine) grade4GradeAnswer(conceptID, question, expectedAnswer, userAnswer string) (grader.Result, bool) {
	exp := strings.TrimSpace(expectedAnswer)
	ans := strings.TrimSpace(userAnswer)
	if ans == "" {
		return grader.Result{Correct: false, Score: 0, Feedback: "Answer must not be empty"}, true
	}

	// Inline A) B) C) D) options on Grade 4 conceptual/comparison items route
	// cleanly to choice or comparison grading rather than numeric parsing.
	if g4ChoiceBlockRe.MatchString(question) {
		if g4IsComparisonToken(exp) {
			return e.gr.Grade(grader.GradingComparison, exp, g4CleanMath(ans)), true
		}
		if conceptID == "arith.dec.compare" {
			switch g4CleanMath(ans) {
			case ">":
				ans = "greater than (>)"
			case "<":
				ans = "less than (<)"
			case "=":
				ans = "equal to (=)"
			}
		}
		return e.gr.Grade(grader.GradingMultipleChoice, exp, ans), true
	}
	if conceptID == "arith.dec.compare" && g4IsComparisonToken(exp) {
		return e.gr.Grade(grader.GradingComparison, exp, ans), true
	}

	switch conceptID {
	case "frac.basics.equivalent":
		eNum, eDen, eOK := g4ParseSimpleFraction(exp)
		if !eOK {
			return grader.Result{}, false
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(ans)
		if uOK && uNum == eNum && uDen == eDen {
			return grader.Result{Correct: true, Score: 1}, true
		}
		if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(big.NewRat(eNum, eDen)) == 0 {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "The value matches. Which factor turns the original denominator into the one you need? Multiply the top by that factor too.",
			}, true
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "What changed on the bottom? Use the same factor on the top."}, true

	case "frac.mixed.convert":
		if ew, en, ed, isMixed := g4ParseMixedNumber(exp); isMixed {
			expRat := big.NewRat(ew*ed+en, ed)
			if uw, un, ud, uMixed := g4ParseMixedNumber(ans); uMixed {
				if big.NewRat(uw*ud+un, ud).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and leftover fraction parts."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "That has the same value, yet it is not written as a mixed number. Write the whole number and the leftover proper fraction (for example, 2 3/4).",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Divide the top by the bottom to write the whole number and the leftover fraction."}, true
		}
		if eNum, eDen, isImp := g4ParseSimpleFraction(exp); isImp {
			expRat := big.NewRat(eNum, eDen)
			if uNum, uDen, uFrac := g4ParseSimpleFraction(ans); uFrac {
				if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Multiply the whole number by the denominator and add the numerator."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "The value matches. Count all the parts and write one improper fraction.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Multiply the whole number by the denominator and add the numerator."}, true
		}

	case "arith.dec.intro":
		if ew, en, ed, isMixed := g4ParseMixedNumber(exp); isMixed {
			expRat := big.NewRat(ew*ed+en, ed)
			if uw, un, ud, uMixed := g4ParseMixedNumber(ans); uMixed {
				if big.NewRat(uw*ud+un, ud).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole part and the fraction part over 10 or 100."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "That has the same value, yet it is not written as a mixed number. Keep the whole number and write the decimal part as a fraction over 10 or 100 (for example, 2 3/10).",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Keep the whole number and write the tenths or hundredths as a fraction."}, true
		}

	case "frac.basics.number_line":
		if eNum, eDen, isFrac := g4ParseSimpleFraction(exp); isFrac {
			expRat := big.NewRat(eNum, eDen)
			if uNum, uDen, uFrac := g4ParseSimpleFraction(ans); uFrac {
				if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Count the equal jumps from 0 and put that count over the total jumps from 0 to 1."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "Write this point's address as a fraction (like 3/4) using the jumps from 0 to 1.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Write the point's location as a fraction (like 3/4)."}, true
		}
	}

	return grader.Result{}, false
}

// Learn and Review display the explanation. Keep the specific form cue
// alongside the working when the submitted value alone is insufficient.
func (e *Engine) answerExplanation(id string, explanation string, result grader.Result) string {
	if explanation == "" {
		return result.Feedback
	}
	if e.grade4 && !result.Correct && result.Feedback != "" && result.Feedback != explanation {
		switch id {
		case "frac.basics.equivalent", "frac.mixed.convert", "arith.dec.intro", "frac.basics.number_line":
			return result.Feedback + "\n\n" + explanation
		}
	}
	return explanation
}

// grade4Diagnose refines post-grading miss diagnosis when e.grade4 is enabled
// so we never assert an unwarranted generic "counting error" on remainders.
func grade4Diagnose(conceptID, question string, gradingType grader.GradingType, expected, answer string) string {
	if conceptID == "arith.div.remainder" {
		m := g4DivRemainderRe.FindStringSubmatch(question)
		if m != nil {
			div, err1 := strconv.Atoi(m[1])
			sub, err2 := strconv.Atoi(strings.TrimSpace(answer))
			if err1 == nil && err2 == nil && div > 0 && sub >= div {
				return fmt.Sprintf("Check whether another full group of %d fits inside %d — a remainder must be smaller than %d.", div, sub, div)
			}
		}
		return ""
	}
	return grader.Diagnose(gradingType, expected, answer)
}
