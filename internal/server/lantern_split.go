package server

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/quiz"
)

// Normalize only representation. The native tuple grader still decides
// correctness. Sort commuted factors, then move each count with its term.
func splitProductAnswer(terms [2][2]int, counts [2]string) (string, bool) {
	var pair [2]string
	for i, term := range terms {
		if term[0] < 1 || term[1] < 1 || !validLanternCount(counts[i]) {
			return "", false
		}
		if term[0] > term[1] {
			term[0], term[1] = term[1], term[0]
		}
		count, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(counts[i]), "+"), ".")
		count = strings.TrimLeft(count, "0")
		if count == "" {
			count = "0"
		}
		pair[i] = fmt.Sprintf("%d × %d: %s", term[0], term[1], count)
	}
	if pair[0] > pair[1] {
		pair[0], pair[1] = pair[1], pair[0]
	}
	return "split," + pair[0] + "," + pair[1], true
}

func lanternChoices(f quiz.LanternForm) []quiz.LanternChoice {
	if f.Dimension != quiz.Reasoning {
		return nil
	}
	n, tens, ones := f.Rows, f.Width/10*10, f.Width%10
	expressions := [][2][2]int{
		f.Split(),
		{{n, tens}, {1, ones}},
		{{n, tens / 10}, {n, ones}},
		{{1, tens}, {n, ones}},
	}
	// Shuffle the position, not the meaning. Either orientation of each
	// product and either order of the two products are equivalent.
	shuffled := rand.Perm(len(expressions))
	choices := make([]quiz.LanternChoice, len(shuffled))
	for pos, i := range shuffled {
		terms := expressions[i]
		if rand.IntN(2) == 1 {
			terms[0], terms[1] = terms[1], terms[0]
		}
		for j, t := range terms {
			if rand.IntN(2) == 1 {
				terms[j] = [2]int{t[1], t[0]}
			}
		}
		choices[pos] = quiz.LanternChoice{ID: strconv.Itoa(pos + 1), Terms: terms}
	}
	return choices
}

func lanternTerm(term [2]int) string {
	if term[0] == 1 || term[1] == 1 {
		return strconv.Itoa(term[0] * term[1])
	}
	return fmt.Sprintf("%d × %d", term[0], term[1])
}

func lanternResponse(c *quiz.LanternCheck, d quiz.LanternDraft) (string, bool) {
	if len(c.Choices) == 0 {
		return strings.TrimSpace(d.Answer), d.Choice == "" && len(d.Counts) == 0 && validLanternCount(d.Answer)
	}
	if len(d.Counts) != 2 || strings.TrimSpace(d.Answer) != "" {
		return "", false
	}
	for _, choice := range c.Choices {
		if choice.ID == d.Choice {
			return splitProductAnswer(choice.Terms, [2]string(d.Counts))
		}
	}
	return "", false
}
