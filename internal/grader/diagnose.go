package grader

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
)

var plainDecimalRe = regexp.MustCompile(`^-?\d+\.\d+$`)

// Diagnose names the mistake, when the submitted answer makes it determinable
// from the expected one. It is a description of what happened, never a hint
// about what to do: it is only ever produced after an answer has been graded,
// and it never influences Correct.
//
// Returning "" is the normal case and means "nothing here we can state with
// certainty". Anything guessed from a fuzzy distance would be worse than
// silence, a learner told the wrong reason for a mistake learns the wrong
// lesson, which is the opposite of what an explanation is for.
func Diagnose(gradingType GradingType, expected, answer string) string {
	if strings.TrimSpace(answer) == "" {
		return ""
	}
	switch gradingType {
	case GradingNumeric:
		return diagnoseNumeric(expected, answer)
	case GradingComparison:
		return diagnoseComparison(expected, answer)
	case GradingTuple, GradingOrdering:
		return diagnoseSequence(expected, answer)
	default:
		return ""
	}
}

// diagnoseNumeric reports the mistakes that are visible in the numbers alone:
// a sign dropped, a count off by one, or an answer that is the right number
// rounded to fewer decimal places.
func diagnoseNumeric(expected, answer string) string {
	e, _, eOK := parseNumeric(normalise(expected))
	a, _, aOK := parseNumeric(normalise(answer))
	if !eOK || !aOK {
		return ""
	}
	if e == a {
		// Equal to within tolerance, the numeric grader already called this
		// correct. Nothing to diagnose.
		return ""
	}
	switch {
	case e == -a:
		return fmt.Sprintf("You have the right number with the sign flipped, the answer is %s.", strings.TrimSpace(expected))
	case math.Abs(e-a) == 1:
		return "You are exactly one away, so a count or a boundary is off by one."
	}
	// Fewer decimal places only means premature rounding when both values are
	// plain decimals and the submission equals expected rounded to that precision.
	if isRoundedDecimal(expected, answer) {
		return fmt.Sprintf("That is the answer rounded to fewer decimal places than it needs, %s keeps them.", strings.TrimSpace(expected))
	}
	return ""
}

func normalizeDecimal(s string) string {
	s = normalise(strings.TrimSpace(s))
	if strings.HasPrefix(s, "-.") {
		return "-0." + s[2:]
	}
	if strings.HasPrefix(s, ".") {
		return "0" + s
	}
	return s
}

func isRoundedDecimal(expected, answer string) bool {
	eStr := normalizeDecimal(expected)
	aStr := normalizeDecimal(answer)
	if !plainDecimalRe.MatchString(eStr) || !plainDecimalRe.MatchString(aStr) {
		return false
	}
	eDec := decimalsOf(eStr)
	aDec := decimalsOf(aStr)
	if aDec <= 0 || aDec >= eDec || eDec > 100 {
		return false
	}
	eRat, ok := new(big.Rat).SetString(eStr)
	if !ok {
		return false
	}
	aRat, ok := new(big.Rat).SetString(aStr)
	if !ok {
		return false
	}
	diff := new(big.Rat).Sub(eRat, aRat)
	diff.Abs(diff)
	// |e - a| <= 1 / (2 * 10^aDec) holds iff a is a nearest aDec-place decimal
	// to e (covering half-up, half-down and half-to-even tie-breaking).
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(aDec)), nil)
	scale.Mul(scale, big.NewInt(2))
	diff.Mul(diff, new(big.Rat).SetInt(scale))
	return diff.Cmp(big.NewRat(1, 1)) <= 0
}

// diagnoseComparison names the direction when > and < are reversed.
func diagnoseComparison(expected, answer string) string {
	e := strings.TrimSpace(expected)
	a := strings.TrimSpace(answer)
	flipped := map[string]string{">": "<", "<": ">"}
	if want, ok := flipped[e]; ok && a == want {
		return fmt.Sprintf("The comparison goes the other way round, it should be %s, not %s.", e, a)
	}
	return ""
}

// diagnoseSequence names the position, when exactly one of several values is
// wrong. Knowing which one is off is the difference between a fixable mistake
// and a shrug.
func diagnoseSequence(expected, answer string) string {
	e := splitValues(expected)
	a := splitValues(answer)
	if len(e) == 0 || len(e) != len(a) {
		return ""
	}
	var wrong []int
	for i := range e {
		if normalise(e[i]) != normalise(a[i]) {
			wrong = append(wrong, i)
		}
	}
	if len(wrong) == 0 {
		return ""
	}
	if isPermutation(e, a) {
		return "You have the correct values, but they must be entered in the requested order."
	}
	if len(wrong) != 1 {
		return ""
	}
	return fmt.Sprintf("Only the %s value is wrong; the rest match.", ordinal(wrong[0]+1))
}

func isPermutation(e, a []string) bool {
	if len(e) != len(a) || len(e) < 2 {
		return false
	}
	counts := make(map[string]int, len(e))
	for _, v := range e {
		counts[normalise(v)]++
	}
	for _, v := range a {
		nv := normalise(v)
		counts[nv]--
		if counts[nv] < 0 {
			return false
		}
	}
	return true
}

func splitValues(s string) []string {
	s = strings.Trim(strings.TrimSpace(s), "()[]")
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func ordinal(n int) string {
	switch {
	case n%100 >= 11 && n%100 <= 13:
		return fmt.Sprintf("%dth", n)
	default:
		switch n % 10 {
		case 1:
			return fmt.Sprintf("%dst", n)
		case 2:
			return fmt.Sprintf("%dnd", n)
		case 3:
			return fmt.Sprintf("%drd", n)
		default:
			return fmt.Sprintf("%dth", n)
		}
	}
}

func decimalsOf(s string) int {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, ".") {
		return 0
	}
	return len(s) - strings.Index(s, ".") - 1
}
