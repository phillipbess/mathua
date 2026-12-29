package server

import (
	"regexp"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// A miss can narrow one normal practice draw to the same mathematical
// decision. Never apply the focus to placement, independent work or a
// different section. KP ordinals are one-based here.
type g4DecisionSection struct {
	concept string
	kp      int
}

var g4Decisions = map[string]g4DecisionSection{
	"precedence":    {"arith.order_ops.basic", 1},
	"exact_fit":     {"arith.div.interpret_remainder", 2},
	"extra_group":   {"arith.div.interpret_remainder", 2},
	"mult_larger":   {"arith.word.comparison", 1},
	"add_larger":    {"arith.word.comparison", 1},
	"find_mult":     {"arith.word.comparison", 2},
	"find_smaller":  {"arith.word.comparison", 2},
	"add_diff":      {"arith.word.comparison", 2},
	"add_smaller":   {"arith.word.comparison", 2},
	"large_mult":    {"arith.word.comparison", 3},
	"large_div":     {"arith.word.comparison", 3},
	"total_both":    {"arith.word.comparison", 3},
	"mul_sub":       {"arith.word.multi_step", 1},
	"mul_add":       {"arith.word.multi_step", 1},
	"add_mul":       {"arith.word.multi_step", 1},
	"two_mul_add":   {"arith.word.multi_step", 1},
	"crates_exact":  {"arith.word.multi_step", 2},
	"crates_extra":  {"arith.word.multi_step", 2},
	"sub_div_exact": {"arith.word.multi_step", 2},
	"mul_div_exact": {"arith.word.multi_step", 2},
	"amount_left":   {"arith.word.multi_step", 3},
	"amount_used":   {"arith.word.multi_step", 3},
	"share_less":    {"arith.word.multi_step", 3},
	"share_more":    {"arith.word.multi_step", 3},
	"each_plus":     {"arith.word.multi_step", 4},
	"each_minus":    {"arith.word.multi_step", 4},
	"total_plus":    {"arith.word.multi_step", 4},
	"total_minus":   {"arith.word.multi_step", 4},
}

func g4DecisionApplies(focus, concept string, kp int) bool {
	d, ok := g4Decisions[focus]
	return ok && d.concept == concept && d.kp == kp
}

// Use the authored facts before rendering. Only the grading response gets
// the role. The next ungraded question must not disclose its operation.
func g4PracticeDecision(concept string, kp int, p generator.Problem) string {
	var role string
	switch concept {
	case "arith.order_ops.basic":
		if p.Facts["product_position"] == "right" {
			role = "precedence"
		}
	case "arith.div.interpret_remainder":
		if p.Facts["mode"] == "needed" && p.Facts["remainder"] != "" {
			role = "extra_group"
			if p.Facts["remainder"] == "0" {
				role = "exact_fit"
			}
		}
	case "arith.word.comparison":
		role = p.Facts["kind"]
		if role == "add_diff" && p.Facts["unknown"] == "smaller" {
			role = "add_smaller"
		}
	case "arith.word.multi_step":
		role = g4MultiStepDecision(kp, p.Facts)
	}
	if !g4DecisionApplies(role, concept, kp) {
		return ""
	}
	return role
}

func g4MultiStepDecision(kp int, facts map[string]string) string {
	if kp == 4 {
		// Use the actual correct equation independent of shuffled letters.
		equation := facts["answer"]
		switch {
		case strings.HasPrefix(equation, "(") && strings.Contains(equation, " + "):
			return "each_plus"
		case strings.HasPrefix(equation, "(") && strings.Contains(equation, " - "):
			return "each_minus"
		case strings.Contains(equation, " + "):
			return "total_plus"
		case strings.Contains(equation, " - "):
			return "total_minus"
		}
		return ""
	}
	switch facts["kind"] {
	case "add_div_crates":
		if facts["r"] == "0" {
			return "crates_exact"
		}
		return "crates_extra"
	case "budget_left", "cut_left":
		return "amount_left"
	case "budget_spent", "cut_used":
		return "amount_used"
	case "budget_split", "cut_split":
		return "share_less"
	case "budget_split_add", "cut_split_add":
		return "share_more"
	}
	return facts["kind"]
}

var g4StoryNumber = regexp.MustCompile(`\b[0-9]+\b`)
var g4ComparisonChange = regexp.MustCompile(`\b([0-9]+) (times as |more |[a-z]+ longer than )`)

// Saved stems and client exclusions do not carry generator facts. Preserve
// the role of each operand even when the story gives the comparison first.
func g4StoryCalcKey(concept, question string) string {
	numbers := g4StoryNumber.FindAllString(question, 3)
	if len(numbers) != 2 {
		return ""
	}
	a, b := numbers[0], numbers[1]
	if concept == "arith.div.interpret_remainder" {
		if strings.Contains(question, " full ") {
			return "full:" + a + "/" + b
		}
		if strings.Contains(question, " are needed ") {
			return "needed:" + a + "/" + b
		}
		return ""
	}
	change := g4ComparisonChange.FindStringSubmatch(question)
	if change == nil {
		if strings.Contains(question, "How many times") {
			return "times:" + a + "/" + b
		}
		return "gap:" + a + "-" + b
	}
	op := "+"
	if change[2] == "times as " {
		op = "*"
	}
	role := "larger"
	if strings.Contains(question, "That is ") {
		role = "smaller"
	} else if strings.Contains(question, "altogether?") {
		role = "total"
	}
	if a == change[1] {
		a, b = b, a
	}
	return role + ":" + a + op + b
}
