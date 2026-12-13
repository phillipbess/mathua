package server

import "strings"

// Counts need a stated total. The generic math grader can evaluate expressions,
// including a copy of the question. Check the input form before grading so a
// formatting issue never becomes a learner attempt. Do not round via float64.
func validLanternCount(raw string) bool {
	if len(raw) > 64 {
		return false
	}
	value := strings.TrimPrefix(strings.TrimSpace(raw), "+")
	whole, fraction, decimal := strings.Cut(value, ".")
	if whole == "" || (decimal && (fraction == "" || strings.Trim(fraction, "0") != "")) {
		return false
	}
	for _, digit := range whole {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
