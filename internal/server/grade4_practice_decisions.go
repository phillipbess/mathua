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
	"place_tens_named":                 {"arith.place.tens", 1},
	"place_tens_other":                 {"arith.place.tens", 1},
	"place_hundreds_named":             {"arith.place.hundreds", 1},
	"place_hundreds_tens":              {"arith.place.hundreds", 1},
	"place_hundreds_ones":              {"arith.place.hundreds", 1},
	"place_thousands_named":            {"arith.place.thousands", 1},
	"place_thousands_hundreds":         {"arith.place.thousands", 1},
	"place_thousands_tens":             {"arith.place.thousands", 1},
	"place_thousands_ones":             {"arith.place.thousands", 1},
	"place_thousands_ratio_10":         {"arith.place.thousands", 2},
	"place_thousands_ratio_100":        {"arith.place.thousands", 2},
	"place_thousands_ratio_1000":       {"arith.place.thousands", 2},
	"place_thousands_ten_times_val":    {"arith.place.thousands", 2},
	"place_millions_named":             {"arith.place.millions", 1},
	"place_millions_hundred_thousands": {"arith.place.millions", 1},
	"place_millions_ten_thousands":     {"arith.place.millions", 1},
	"place_millions_thousands":         {"arith.place.millions", 1},
	"place_millions_hundreds":          {"arith.place.millions", 1},
	"place_millions_tens":              {"arith.place.millions", 1},
	"place_millions_ones":              {"arith.place.millions", 1},
	"mult_tables_upper":                {"arith.mult.tables", 1},
	"mult_tables_lower":                {"arith.mult.tables", 1},
	"div_sharing_unit":                 {"arith.div.concept", 1},
	"div_sharing_calc":                 {"arith.div.concept", 1},
	"div_grouping_unit":                {"arith.div.concept", 2},
	"div_grouping_calc":                {"arith.div.concept", 2},
	"frac_parts_numerator":             {"frac.basics.parts", 1},
	"frac_parts_denominator":           {"frac.basics.parts", 1},
	"frac_compare_contrast":            {"frac.ops.compare", 1},
	"compare_reason":                   {"frac.ops.compare", 2},
	"whole_size":                       {"frac.ops.compare", 2},
	"whole_unknown":                    {"frac.ops.compare", 2},
	"frac_benchmark_contrast":          {"frac.ops.benchmark", 1},
	"turn_fixed":                       {"geo.basic.angles", 2},
	"turn_wider":                       {"geo.basic.angles", 2},
	"turn_closer":                      {"geo.basic.angles", 2},
	"measure_protractor":               {"geo.basic.angle_measure", 1},
	"sketch_protractor":                {"geo.basic.angle_measure", 1},
	"start_time":                       {"arith.time.elapsed", 2},
	"finish_time":                      {"arith.time.elapsed", 2},
	"two_prices":                       {"arith.money.change", 2},
	"perimeter_side":                   {"geo.quad.perimeter", 1},
	"area_side":                        {"geo.quad.area", 2},
	"compare_areas":                    {"geo.quad.area", 2},
	"compare_perimeters":               {"geo.quad.area", 2},
	"l_shape":                          {"geo.quad.area", 2},
	"word_add":                         {"prealg.measure.convert", 3},
	"word_sub":                         {"prealg.measure.convert", 3},
	"range_sum":                        {"stat.data.line_plot", 2},
	"range_diff":                       {"stat.data.line_plot", 2},
	"two_stack_sum":                    {"stat.data.line_plot", 3},
	"two_stack_diff":                   {"stat.data.line_plot", 3},
	"build_whole_plot":                 {"stat.data.line_plot", 4},
	"bar_graph":                        {"stat.data.line_plot", 4},
	"survey_question":                  {"stat.data.line_plot", 4},
	"precedence":                       {"arith.order_ops.basic", 1},
	"exact_fit":                        {"arith.div.interpret_remainder", 2},
	"extra_group":                      {"arith.div.interpret_remainder", 2},
	"mult_larger":                      {"arith.word.comparison", 1},
	"add_larger":                       {"arith.word.comparison", 1},
	"find_mult":                        {"arith.word.comparison", 2},
	"find_smaller":                     {"arith.word.comparison", 2},
	"add_diff":                         {"arith.word.comparison", 2},
	"add_smaller":                      {"arith.word.comparison", 2},
	"large_mult":                       {"arith.word.comparison", 3},
	"large_div":                        {"arith.word.comparison", 3},
	"total_both":                       {"arith.word.comparison", 3},
	"mul_sub":                          {"arith.word.multi_step", 1},
	"mul_add":                          {"arith.word.multi_step", 1},
	"add_mul":                          {"arith.word.multi_step", 1},
	"two_mul_add":                      {"arith.word.multi_step", 1},
	"crates_exact":                     {"arith.word.multi_step", 2},
	"crates_extra":                     {"arith.word.multi_step", 2},
	"sub_div_exact":                    {"arith.word.multi_step", 2},
	"mul_div_exact":                    {"arith.word.multi_step", 2},
	"amount_left":                      {"arith.word.multi_step", 3},
	"amount_used":                      {"arith.word.multi_step", 3},
	"share_less":                       {"arith.word.multi_step", 3},
	"share_more":                       {"arith.word.multi_step", 3},
	"each_plus":                        {"arith.word.multi_step", 4},
	"each_minus":                       {"arith.word.multi_step", 4},
	"total_plus":                       {"arith.word.multi_step", 4},
	"total_minus":                      {"arith.word.multi_step", 4},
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
	case "arith.place.tens":
		if kp == 1 && p.Facts["label"] != "" {
			if p.Facts["label"] == "tens" {
				role = "place_tens_named"
			} else {
				role = "place_tens_other"
			}
		}
	case "arith.place.hundreds":
		if kp == 1 {
			switch p.Facts["label"] {
			case "hundreds":
				role = "place_hundreds_named"
			case "tens":
				role = "place_hundreds_tens"
			case "ones":
				role = "place_hundreds_ones"
			}
		}
	case "arith.place.thousands":
		if kp == 1 {
			switch p.Facts["label"] {
			case "thousands":
				role = "place_thousands_named"
			case "hundreds":
				role = "place_thousands_hundreds"
			case "tens":
				role = "place_thousands_tens"
			case "ones":
				role = "place_thousands_ones"
			}
		} else if kp == 2 {
			switch p.Facts["kind"] {
			case "pv_ratio_same", "pv_ratio_pair":
				switch p.Facts["place_unit"] {
				case "10":
					role = "place_thousands_ratio_10"
				case "100":
					role = "place_thousands_ratio_100"
				case "1000":
					role = "place_thousands_ratio_1000"
				}
			case "pv_ten_times_val":
				role = "place_thousands_ten_times_val"
			}
		}
	case "arith.place.millions":
		if kp == 1 {
			switch p.Facts["label"] {
			case "millions":
				role = "place_millions_named"
			case "hundred-thousands":
				role = "place_millions_hundred_thousands"
			case "ten-thousands":
				role = "place_millions_ten_thousands"
			case "thousands":
				role = "place_millions_thousands"
			case "hundreds":
				role = "place_millions_hundreds"
			case "tens":
				role = "place_millions_tens"
			case "ones":
				role = "place_millions_ones"
			}
		}
	case "arith.mult.tables":
		if kp == 1 {
			if a, b, ok := g4ParseMultTablesFactors(p.Question, p.Facts); ok {
				if min(a, b) >= 6 && max(a, b) >= 7 {
					role = "mult_tables_upper"
				} else {
					role = "mult_tables_lower"
				}
			}
		}
	case "arith.div.concept":
		switch kp {
		case 1:
			if p.Facts["kind"] == "unit" {
				role = "div_sharing_unit"
			} else if p.Facts["kind"] == "numeric" {
				role = "div_sharing_calc"
			}
		case 2:
			if p.Facts["kind"] == "unit" {
				role = "div_grouping_unit"
			} else if p.Facts["kind"] == "numeric" {
				role = "div_grouping_calc"
			}
		}
	case "geo.basic.angles":
		role = p.Facts["change"]
	case "geo.basic.angle_measure":
		role = p.Facts["kind"]
	case "frac.basics.parts":
		if kp == 1 {
			low := strings.ToLower(p.Question)
			if strings.Contains(low, "what is the numerator?") {
				role = "frac_parts_numerator"
			} else if strings.Contains(low, "what is the denominator?") {
				role = "frac_parts_denominator"
			}
		}
	case "frac.ops.compare":
		if kp == 1 {
			if g4FracCompareDirectContradiction(p.Question, p.Facts) {
				role = "frac_compare_contrast"
			}
		} else {
			role = p.Facts["kind"]
			// A calculation with known wholes cannot be repaired by saying
			// there isn't enough information, or vice versa.
			if role == "whole_size" && p.Facts["outcome"] == "unknown" {
				role = "whole_unknown"
			}
		}
	case "frac.ops.benchmark":
		if kp == 1 && g4FracBenchmarkDirectContradiction(p.Question, p.Facts) {
			role = "frac_benchmark_contrast"
		}
	case "arith.time.elapsed":
		role = p.Facts["unknown"]
	case "arith.money.change":
		// A single price still exercises counting up, but skips finding
		// the total. Only preserve that extra step when it was present.
		if p.Facts["items"] == "2" {
			role = "two_prices"
		}
	case "geo.quad.perimeter":
		if p.Facts["length"] != "" && p.Facts["width"] != "" {
			role = "perimeter_side"
		}
	case "geo.quad.area":
		// Only section 2 asks for a missing side of a rectangle. The
		// section check below excludes direct section 1 area calculations.
		switch p.Facts["shape"] {
		case "rectangle":
			role = "area_side"
		case "fixed_perimeter":
			role = "compare_areas"
		case "fixed_area":
			role = "compare_perimeters"
		case "l_shape":
			role = "l_shape"
		}
	case "prealg.measure.convert":
		role = p.Facts["kind"]
	case "stat.data.line_plot":
		kind := p.Facts["kind"]
		switch {
		case strings.HasPrefix(kind, "bar_"):
			role = "bar_graph"
		case strings.HasPrefix(kind, "survey_"):
			role = "survey_question"
		default:
			// A two-stack task still requires a one-stack total, so a
			// missed single stack can recover in ordinary mixed practice.
			role = kind
		}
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

var g4StoryPrice = regexp.MustCompile(`\$[0-9]+\.[0-9]{2}\b`)
var g4StoryNumber = regexp.MustCompile(`\b[0-9]+\b`)
var g4ComparisonChange = regexp.MustCompile(`\b([0-9]+) (times as |more |[a-z]+ longer than )`)

// Saved stems and client exclusions do not carry generator facts. Preserve
// the role of each operand even when the story gives the comparison first.
func g4StoryCalcKey(concept, question string) string {
	if concept == "arith.money.change" {
		prices := g4StoryPrice.FindAllString(generator.QuestionStem(question), 4)
		if len(prices) != 3 {
			return ""
		}
		a, b, bill := prices[0], prices[1], prices[2]
		return "change:" + bill + "-" + min(a, b) + "-" + max(a, b)
	}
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
