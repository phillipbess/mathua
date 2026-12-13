package server

import (
	"strings"
	"testing"
)

func TestGrade4LanternCount(t *testing.T) {
	// Zero and ordinary wrong numbers are well-formed responses. Only the
	// native grader decides whether the number answers the question.
	for _, text := range []string{"0", "18", "123", "138", "+138", "0138", " 138 ", "138.0", "138.0000"} {
		if !validLanternCount(text) {
			t.Errorf("rejected whole count %q", text)
		}
	}
	for _, text := range []string{
		"", " ", ".", "138.", "1 38", "1,38", "1.38", "18.00.0", "-138", "138 lights",
		"6×23", "6*23", "120+18", "138/1", "1.38e2", "137.99999999999",
		"138.000000000000000001", "NaN", strings.Repeat("3", 65),
	} {
		if validLanternCount(text) {
			t.Errorf("accepted incomplete or non-count response %q", text)
		}
	}
}
