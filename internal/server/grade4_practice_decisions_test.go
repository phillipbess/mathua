package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/storage"
)

// A new object can describe the same turn. Even after all seven non-unit
// turns have been seen, a one-question retry can avoid the most recent one.
func verifyExhaustedCircleTurns(t *testing.T) {
	const topic = "geo.basic.angles"
	turn := regexp.MustCompile(`turns through [0-9/]+ `)
	for _, tc := range []struct {
		focus, question string
		values          []string
		freshSeed       int
	}{
		{"non_unit_circle_turn", "A spinner arrow turns through %s of a full 360-degree circle. How many degrees did it turn?",
			[]string{"3/8", "2/5", "7/12", "3/5", "5/8", "2/3", "3/4"}, 8716},
		{"non_unit_circle_turn_reverse", "A clock dial hand turns through %s one-degree angles (each is 1/360 of a full circle). What fraction of a full circle is that turn?",
			[]string{"135", "144", "210", "216", "225", "240", "270"}, 8685},
	} {
		h, reboot := durableFixture(t, true)
		who := decisionLearner(t, h, topic)
		inDirection := func(q string) bool {
			got := turn.FindString(q)
			return got != "" && strings.Contains(got, "/") == (tc.focus == "non_unit_circle_turn")
		}
		for i, last := range tc.values {
			path := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=3&focus=%s&seed=%d", topic, tc.focus, 7191*(i+8))
			exclusions := url.Values{}
			for j := 1; j <= len(tc.values); j++ {
				value := tc.values[(i+j)%len(tc.values)]
				exclusions.Add("exclude", fmt.Sprintf(tc.question, value))
			}
			got := decisionPractice(t, h, who, path+"&"+exclusions.Encode())
			if len(got) != 1 || !inDirection(got[0]) || strings.Contains(got[0], "turns through "+last+" ") {
				t.Errorf("%s retry after %s should be one different turn, got %v", tc.focus, last, got)
			}
		}
		// With a fresh bank and no client exclusions, the saved practice
		// answer still rules out the same turn under another object's name.
		prefix := fmt.Sprintf("/api/lessons/%s/practice?count=3&kp_ordinal=3&focus=%s&difficulty=0.55&seed=", topic, tc.focus)
		first := decisionPractice(t, h, who, prefix+"4420")[0]
		decisionSubmission(t, h, who, topic, first)
		h = reboot()
		for _, q := range decisionPractice(t, h, who, prefix+strconv.Itoa(tc.freshSeed)) {
			if !inDirection(first) || !inDirection(q) || turn.FindString(q) == turn.FindString(first) {
				t.Errorf("turn repeated on restart from %q to %q", first, q)
			}
		}
	}
}

// Change the nouns or clause order without making the arithmetic fresh.
// Conversely an equal result alone must not suppress a different question.
func verifyPracticeStoryFreshness(t *testing.T) {
	t.Run("turns", verifyExhaustedCircleTurns)
	const money = "arith.money.change"
	const purchase = "A rope costs \\$9.45 and a hook costs \\$4.75. Paid with a \\$20.00 bill, how much change should be returned?\n\nA) \\$5.70\n\nB) \\$5.80"
	if g4PracticeCalcKey(money, "A map costs $2.50. Paid with a $5.00 bill, how much change?\n\nA) $2.50") != "" {
		t.Fatal("counted an answer choice as a second item")
	}
	const packing = "arith.div.interpret_remainder"
	const comparison = "arith.word.comparison"
	const trays = "You need to pack 30 muffins. Each tray holds 6 muffins. At least how many trays are needed to fit every muffin?"
	const campers = "There are 30 campers, and each van holds 6 campers. At least how many vans are needed for everyone?"
	const full = "There are 30 students, and each table holds 6 students. How many completely full tables can be filled?"
	const grow = "Shelf A holds 6 books. Shelf B holds 7 times as many books as Shelf A. How many books does Shelf B have?"
	const reverse = "Pier B has 7 times as many lanterns as Pier A. Pier A has 6 lanterns. How many lanterns does Pier B have?"
	const add = "Crate A holds 12 compasses. Crate B holds 9 more compasses than Crate A. How many compasses does Crate B have?"
	const longer = "Trail B is 9 miles longer than Trail A. Trail A is 12 miles long. How long is Trail B in miles?"
	const fraction = "frac.add.same"
	const firstSum = `$\frac{1}{5} + \frac{3}{5} =$ ?`
	for _, pair := range []struct {
		topic, a, b string
		same        bool
	}{
		{packing, trays, campers, true}, {packing, full, trays, false},
		{money, purchase, "A pen costs $4.75 and a book costs $9.45. Paid with a $20.00 bill, how much change?", true},
		{money, purchase, "A pen costs $4.85 and a book costs $9.35. Paid with a $20.00 bill, how much change?", false},
		{money, purchase, "A pen costs $4.75 and a book costs $9.45. Paid with a $50.00 bill, how much change?", false},
		{fraction, firstSum, `\(\frac{3}{5} + \frac{1}{5} =\) ?`, true},
		{fraction, firstSum, `$\frac{2}{5} + \frac{2}{5} =$ ?`, false},
		{fraction, firstSum, `$\frac{1}{8} + \frac{3}{8} =$ ?`, false},
		{packing, trays, "You have 40 pencils. Each box holds 8 pencils. How many boxes are needed to hold all of them?", false},
		{comparison, grow, reverse, true}, {comparison, add, longer, true},
		{comparison, grow, "Shelf A holds 7 books. Shelf B holds 6 times as many books as Shelf A. How many books does Shelf B have?", false},
		{comparison, grow, "Shelf A holds 6 books. Shelf B holds 7 more books than Shelf A. How many books does Shelf B have?", false},
		{comparison, grow, "Shelf A holds 6 books. Shelf B holds 7 times as many books as Shelf A. How many books do both shelves hold altogether?", false},
	} {
		a, b := g4PracticeCalcKey(pair.topic, pair.a), g4PracticeCalcKey(pair.topic, pair.b)
		if a == "" || b == "" || (a == b) != pair.same {
			t.Fatalf("story identity %q vs %q, expected equal=%v: %q / %q", a, b, pair.same, pair.a, pair.b)
		}
	}
	for _, tc := range []struct {
		topic         string
		kp            int
		focus         string
		first, second int
	}{
		{packing, 2, "exact_fit", 9325, 17148},
		{comparison, 1, "mult_larger", 696858, 707590},
		{comparison, 1, "add_larger", 698222, 708954},
		{fraction, 1, "", 1913, 23901},
	} {
		t.Run(tc.focus, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who := decisionLearner(t, h, tc.topic)
			prefix := fmt.Sprintf("/api/lessons/%s/practice?count=3&kp_ordinal=%d&difficulty=0.55", tc.topic, tc.kp)
			seed := fmt.Sprintf("&seed=%d&focus=%s", tc.first, tc.focus)
			first := decisionPractice(t, h, who, prefix+seed)[0]
			key := g4PracticeCalcKey(tc.topic, first)
			if key == "" {
				t.Fatal("no matched calculation")
			}
			// First with client exclusions only. Then use the same served item
			// after a miss, service restart and loss of the local history.
			check := func(path string) {
				qs := decisionPractice(t, h, who, path)
				seen := map[string]bool{key: true}
				if len(qs) < 2 {
					t.Fatalf("insufficient retry alternatives for %q", first)
				}
				for _, q := range qs {
					next := g4PracticeCalcKey(tc.topic, q)
					if next == "" || seen[next] {
						t.Fatalf("repeated calculation on %q: %q", first, qs)
					}
					seen[next] = true
				}
			}
			check(prefix + seed + "&exclude=" + url.QueryEscape(first))
			if got := decisionSubmission(t, h, who, tc.topic, first); got != tc.focus {
				t.Fatalf("unexpected decision %s", got)
			}
			h = reboot()
			check(prefix + seed)
			for _, f := range []string{"", tc.focus} {
				check(prefix + fmt.Sprintf("&seed=%d&focus=%s", tc.second, f))
			}
			if tc.topic == packing {
				// With the finite exact-fit pool exhausted a valid contrast is still
				// required. Repeating a calculation is preferable to stranding a child.
				exclusions := url.Values{}
				for size := 3; size <= 9; size++ {
					for groups := 3; groups <= 10; groups++ {
						exclusions.Add("exclude", fmt.Sprintf("There are %d campers, and each van holds %d campers. At least how many vans are needed for everyone?", size*groups, size))
					}
				}
				batch := decisionPractice(t, h, who, prefix+seed+"&"+exclusions.Encode())
				if len(batch) != 3 {
					t.Errorf("exhausted practice requested three questions, got %d", len(batch))
				}
				for _, q := range batch {
					checkPackingDecision(t, tc.focus, q)
				}
				// Learn asks for one targeted retry. Change only the last
				// exclusion and keep that calculation out of the first slot.
				exclusions.Add("exclude", batch[0])
				single := strings.Replace(prefix, "count=3", "count=1", 1)
				retry := decisionPractice(t, h, who, single+seed+"&"+exclusions.Encode())
				if len(retry) != 1 {
					t.Errorf("exhausted retry requested one question, got %d", len(retry))
				}
				checkPackingDecision(t, tc.focus, retry[0])
				if g4PracticeCalcKey(packing, retry[0]) == g4PracticeCalcKey(packing, batch[0]) {
					t.Errorf("exhausted retry repeated the last calculation despite alternatives")
				}
			}
		})
	}
}

// Judge the exercise from what it asks, independent of the generator tags.
type practiceDecisionCase struct {
	topic         string
	section       int
	role          string
	promptPattern string
}

var arithmeticDecisions = []practiceDecisionCase{
	{"arith.place.tens", 1, "place_tens_named", "what is the value of the digit"},
	{"arith.place.tens", 1, "place_tens_other", "what is the value of the digit"},
	{"arith.place.hundreds", 1, "place_hundreds_named", "what is the value of the digit"},
	{"arith.place.hundreds", 1, "place_hundreds_tens", "what is the value of the digit"},
	{"arith.place.hundreds", 1, "place_hundreds_ones", "what is the value of the digit"},
	{"arith.place.thousands", 1, "place_thousands_named", "what is the value of the digit"},
	{"arith.place.thousands", 1, "place_thousands_hundreds", "what is the value of the digit"},
	{"arith.place.thousands", 1, "place_thousands_tens", "what is the value of the digit"},
	{"arith.place.thousands", 1, "place_thousands_ones", "what is the value of the digit"},
	{"arith.place.thousands", 2, "place_thousands_ratio_10", "How many times as great"},
	{"arith.place.thousands", 2, "place_thousands_ratio_100", "How many times as great"},
	{"arith.place.thousands", 2, "place_thousands_ratio_1000", "How many times as great"},
	{"arith.place.thousands", 2, "place_thousands_ten_times_val", "what is the value of a digit"},
	{"arith.place.millions", 1, "place_millions_named", "value of the digit in the millions place"},
	{"arith.place.millions", 1, "place_millions_hundred_thousands", "value of the digit in the hundred-thousands place"},
	{"arith.place.millions", 1, "place_millions_ten_thousands", "value of the digit in the ten-thousands place"},
	{"arith.place.millions", 1, "place_millions_thousands", "value of the digit in the thousands place"},
	{"arith.place.millions", 1, "place_millions_hundreds", "value of the digit in the hundreds place"},
	{"arith.place.millions", 1, "place_millions_tens", "value of the digit in the tens place"},
	{"arith.place.millions", 1, "place_millions_ones", "value of the digit in the ones place"},
	{"arith.mult.tables", 1, "mult_tables_upper", `\\times`},
	{"arith.mult.tables", 1, "mult_tables_lower", `\\times`},
	{"arith.div.concept", 1, "div_sharing_unit", "shared equally among [0-9]+ rows\\. What does"},
	{"arith.div.concept", 1, "div_sharing_calc", "shared equally among [0-9]+ rows\\. How many lights"},
	{"arith.div.concept", 2, "div_grouping_unit", "lights in each row\\. What does"},
	{"arith.div.concept", 2, "div_grouping_calc", "lights in each row\\. How many rows"},
	{"frac.basics.parts", 1, "frac_parts_numerator", "what is the numerator\\?"},
	{"frac.basics.parts", 1, "frac_parts_denominator", "what is the denominator\\?"},
	{"frac.ops.compare", 1, "frac_compare_contrast", `\\frac\{[0-9]+\}\{[0-9]+\}`},
	{"frac.ops.benchmark", 1, "frac_benchmark_contrast", `\\frac\{[0-9]+\}\{[0-9]+\}`},
	{"arith.order_ops.basic", 1, "precedence", `^Evaluate: [0-9]+ [+-] [0-9]+ x [0-9]+`},
	{"frac.ops.compare", 2, "compare_reason", "which statement gives a valid reason comparing"},
	{"frac.ops.compare", 2, "whole_size", "\\bWho "},
	{"frac.ops.compare", 2, "whole_unknown", "not given|unknown"},
	{"arith.div.interpret_remainder", 2, "exact_fit", " are needed "},
	{"arith.div.interpret_remainder", 2, "extra_group", " are needed "},
	{"arith.word.comparison", 1, "mult_larger", " times as "},
	{"arith.word.comparison", 1, "add_larger", " more | longer than "},
	{"arith.word.comparison", 2, "find_mult", "How many times"},
	{"arith.word.comparison", 2, "find_smaller", "That is [0-9]+ times as "},
	{"arith.word.comparison", 2, "add_diff", "How many (more |[a-z]+ longer than )"},
	{"arith.word.comparison", 2, "add_smaller", "That is [0-9]+ (more |[a-z]+ longer than )"},
	{"arith.word.comparison", 3, "large_mult", " [0-9]+ times as many .*How many [a-z]+ does"},
	{"arith.word.comparison", 3, "large_div", "That is [0-9]+ times as "},
	{"arith.word.comparison", 3, "total_both", "altogether"},
	{"arith.word.multi_step", 1, "mul_sub", " remain[?]"},
	{"arith.word.multi_step", 1, "mul_add", " are there in all"},
	{"arith.word.multi_step", 1, "add_mul", "top panes"},
	{"arith.word.multi_step", 1, "two_mul_add", "rope coils"},
	{"arith.word.multi_step", 2, "crates_exact", "crates are needed"},
	{"arith.word.multi_step", 2, "crates_extra", "crates are needed"},
	{"arith.word.multi_step", 2, "sub_div_exact", "sets aside"},
	{"arith.word.multi_step", 2, "mul_div_exact", "shares all the markers"},
	{"arith.word.multi_step", 3, "amount_left", "are left"},
	{"arith.word.multi_step", 3, "amount_used", "(spend|cut) altogether"},
	{"arith.word.multi_step", 3, "share_less", "splits the remaining|each remaining piece"},
	{"arith.word.multi_step", 3, "share_more", "refund|joins [0-9]+ extra"},
	{"arith.word.multi_step", 4, "each_plus", "in every one"},
	{"arith.word.multi_step", 4, "each_minus", "Each starts with"},
	{"arith.word.multi_step", 4, "total_plus", "then receives|brings in"},
	{"arith.word.multi_step", 4, "total_minus", "then ships out|gives away"},
}

func decisionLearner(t *testing.T, h *restartHost, topic string) restartIdentity {
	t.Helper()
	student := h.profile(t, true)
	el, err := h.app.eng.EligibilityFor(student.ID, topic)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, p := range el.Prerequisites {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{StudentID: student.ID, ConceptID: p.ConceptID, Status: "MASTERED", Attempts: 6, Streak: 6, LastAttempted: &now, MasteredAt: &now}); err != nil {
			t.Fatal(err)
		}
	}
	return student
}

func decisionPractice(t *testing.T, h *restartHost, student restartIdentity, path string) []string {
	t.Helper()
	raw := familyRequest(t, h, student, http.MethodGet, path, "", http.StatusOK)
	var body struct{ Questions []struct{ Question string } }
	if strings.Contains(raw, `"practice_focus"`) || strings.Contains(raw, `"expected_answer"`) {
		t.Fatal("ungraded question contained grading metadata")
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Questions) == 0 {
		t.Fatalf("no questions from %s (%v)", path, err)
	}
	var out []string
	for _, p := range body.Questions {
		out = append(out, p.Question)
	}
	return out
}

func decisionSubmission(t *testing.T, h *restartHost, student restartIdentity, topic, q string) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"concept_id": topic, "question": q, "answer": "99999", "elapsed": 4, "submission_id": "decision-miss"})
	if err != nil {
		t.Fatal(err)
	}
	var first string
	for i := 0; i < 2; i++ {
		raw := familyRequest(t, h, student, http.MethodPost, "/api/study/answer", string(data), 200)
		var answer struct {
			Correct     *bool
			Focus       string `json:"practice_focus"`
			Explanation string
		}
		if err := json.Unmarshal([]byte(raw), &answer); err != nil || answer.Correct == nil || *answer.Correct {
			t.Fatalf("miss not recorded: %v", err)
		}
		if i == 0 {
			first = answer.Focus
			if topic == "arith.word.multi_step" {
				checkStoryPlan(t, first, answer.Explanation)
			}
		} else if answer.Focus != first {
			t.Fatal("role changed on replay")
		}
	}
	return first
}

// Compare each served first-section format with the plan shown to a learner.
// The two-product story still needs a sum after the two subtotals.
func checkStoryPlan(t *testing.T, role, explanation string) {
	t.Helper()
	switch role {
	case "mul_sub", "mul_add", "add_mul", "two_mul_add":
	default:
		return
	}
	spec, ok := grade4LessonSpecFor("arith.word.multi_step")
	if !ok || len(spec.KPs) == 0 {
		t.Fatal("missing first story section")
	}
	kp := spec.KPs[0]
	for _, heading := range []string{kp.Label, kp.Section} {
		if !strings.Contains(heading, "two") || !strings.Contains(heading, "three") {
			t.Errorf("%s: heading must allow both plan lengths, got %q", role, heading)
		}
	}
	guide := strings.ToLower(strings.Join(kp.Subgoals, " "))
	if !strings.Contains(guide, "third step") || !strings.Contains(guide, "add") {
		t.Errorf("%s: no help combining two subtotals in %q", role, guide)
	}
	if !strings.Contains(explanation, "Step 2") || strings.Contains(explanation, "Step 3") != (role == "two_mul_add") {
		t.Errorf("%s: unexpected solution length in %q", role, explanation)
	}
}

func checkPackingDecision(t *testing.T, role, prompt string) {
	t.Helper()
	switch role {
	case "exact_fit", "extra_group", "crates_exact", "crates_extra":
		var ns []int
		for _, s := range regexp.MustCompile(`[0-9]+`).FindAllString(prompt, -1) {
			n, _ := strconv.Atoi(s)
			ns = append(ns, n)
		}
		if strings.HasPrefix(role, "crates_") && len(ns) == 3 {
			ns = []int{ns[0] + ns[1], ns[2]}
		}
		if len(ns) != 2 || ns[1] < 1 || (ns[0]%ns[1] == 0) != (role == "exact_fit" || role == "crates_exact") {
			t.Fatalf("wrong packing decision for %s: %q", role, prompt)
		}
	}
}

var measurementDecisions = []practiceDecisionCase{
	{"geo.basic.angles", 2, "turn_fixed", "without turning|without changing their directions"},
	{"geo.basic.angles", 2, "turn_wider", "degrees wider"},
	{"geo.basic.angles", 2, "turn_closer", "degrees closer"},
	{"geo.basic.angle_measure", 1, "measure_protractor", "to measure the angle shown"},
	{"geo.basic.angle_measure", 1, "sketch_protractor", "to sketch an angle of"},
	{"arith.time.elapsed", 2, "start_time", " ends at .*What time did it start"},
	{"arith.time.elapsed", 2, "finish_time", " starts at .* and lasts "},
	{"arith.money.change", 2, "two_prices", " costs .* and .* costs .*Paid with a .* bill"},
	{"geo.quad.perimeter", 1, "perimeter_side", "has a perimeter of .*What is its width"},
	{"geo.quad.area", 2, "area_side", "has an area of .*What is its width"},
	{"geo.quad.area", 2, "compare_areas", "both have a perimeter of .*more square meters"},
	{"geo.quad.area", 2, "compare_perimeters", "both have an area of .*more feet of perimeter"},
	{"geo.quad.area", 2, "l_shape", "L-shaped patio"},
	{"prealg.measure.convert", 3, "word_add", "combined total"},
	{"prealg.measure.convert", 3, "word_sub", "than the smaller"},
	{"stat.data.line_plot", 2, "range_sum", "combined length of the longest"},
	{"stat.data.line_plot", 2, "range_diff", "difference between the longest"},
	{"stat.data.line_plot", 3, "two_stack_sum", "combined total length"},
	{"stat.data.line_plot", 3, "two_stack_diff", "difference between the total length"},
	{"stat.data.line_plot", 4, "build_whole_plot", "Make a line plot .*survey observations"},
	{"stat.data.line_plot", 4, "bar_graph", "Scaled bar graph"},
	{"stat.data.line_plot", 4, "survey_question", "Which survey question"},
}

// Count independently of the generator and grader. The lesson models three
// trades. Two successful copies of that key (or a just-shown correction)
// must not finish this section, but ordinary answers can still repeat.
func checkTradeContrast(t *testing.T) {
	const topic = "arith.add.four_digit"
	prediction := grade4ReviewedLessons[topic].KPs[0].ThinkPrompt
	if strings.Contains(prediction, "8 + 7") || strings.Contains(prediction, "6 + 5") ||
		strings.Contains(prediction, "ones and hundreds") || !strings.Contains(prediction, "trade") {
		t.Error("the lesson and parent prediction must leave the trade columns for the learner to find")
	}
	const path = "/api/lessons/" + topic + "/practice?count=1&kp_ordinal=2&difficulty=0.55"
	h, _ := durableFixture(t, true)
	trades := func(prompt string) int {
		var a, b int
		if n, err := fmt.Sscanf(prompt, "When adding %d + %d column by column,", &a, &b); err != nil || n != 2 {
			t.Fatalf("unexpected trade question %q", prompt)
		}
		count := 0
		for place := 10; place <= 1000; place *= 10 {
			if a%place+b%place >= place {
				count++
			}
		}
		return count
	}
	for _, tc := range []struct {
		name, correction, first string
		contrast                bool
	}{
		{"model", "", "2999 + 6001", true},
		{"after miss", "3999 + 4004", "2999 + 6001", true},
		{"different correction", "3189 + 4012", "3199 + 4001", true},
		{"new count", "3999 + 4004", "3199 + 4001", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			who := decisionLearner(t, h, topic)
			session, err := h.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			record := func(pair string, correct bool, when time.Time) int {
				q := "When adding " + pair + " column by column, how many columns (ones, tens or hundreds) require a trade to the next place? (enter 0, 1, 2 or 3)"
				want := trades(q)
				given := strconv.Itoa(want)
				if !correct {
					given = "1"
				}
				if _, err := h.db.RecordAttempt(storage.AttemptEntry{
					SessionID: session.ID, StudentID: who.ID, ConceptID: topic, Source: "practice",
					Question: q, Answer: given, Expected: strconv.Itoa(want), Correct: correct, Timestamp: when,
				}); err != nil {
					t.Fatal(err)
				}
				return want
			}
			now := time.Now().Add(-time.Minute)
			if tc.correction != "" {
				record(tc.correction, false, now)
				q := decisionPractice(t, h, who, path+"&focus=regroup&seed=211")[0]
				if trades(q) == 0 {
					t.Fatalf("regrouping retry lost the trade: %q", q)
				}
			}
			first := record(tc.first, true, now.Add(time.Second))
			seen := map[int]int{}
			for seed := 151; seed < 215; seed++ {
				q := decisionPractice(t, h, who, path+"&focus=trade_contrast&seed="+strconv.Itoa(seed))[0]
				seen[trades(q)]++
			}
			if (seen[first] == 0) != tc.contrast || len(seen) < 3 || seen[0] == 0 {
				t.Fatalf("first=%d contrast=%v, follow-up counts %v", first, tc.contrast, seen)
			}
		})
	}
}

// A shown remainder must not supply both successes. Keep ordinary repeats
// possible so changing the last digit is not a strategy for passing.
func TestGrade4RemainderContrastSentinel(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	const topic = "arith.div.remainder"
	const path = "/api/lessons/" + topic + "/practice?count=1&kp_ordinal=1&difficulty=0.55"
	const prompt = "What is the remainder when %d is divided by %d?"
	h, _ := durableFixture(t, true)
	for _, tc := range []struct {
		name          string
		missed, first int
		change        bool
	}{
		{"corrected one", 17, 13, true},
		{"corrected two", 18, 14, true},
		{"worked three", 0, 15, true},
		{"ordinary repeat", 0, 13, false},
		{"different correction", 17, 14, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			who := decisionLearner(t, h, topic)
			session, err := h.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().Add(-time.Minute)
			record := func(a, b, given int, when time.Time) {
				t.Helper()
				if _, err := h.db.RecordAttempt(storage.AttemptEntry{
					SessionID: session.ID, StudentID: who.ID, ConceptID: topic, Source: "practice",
					Question: fmt.Sprintf(prompt, a, b), Answer: strconv.Itoa(given),
					Expected: strconv.Itoa(a % b), Correct: given == a%b, Timestamp: when,
				}); err != nil {
					t.Fatal(err)
				}
			}
			if tc.missed > 0 {
				record(tc.missed, 4, 4, now)
			}
			first := tc.first % 6
			record(tc.first, 6, first, now.Add(time.Second))
			seen := map[int]int{}
			for seed := 101; seed < 165; seed++ {
				q := decisionPractice(t, h, who, path+"&focus=remainder_contrast&seed="+strconv.Itoa(seed))[0]
				var a, b int
				if n, err := fmt.Sscanf(q, prompt, &a, &b); err != nil || n != 2 || b < 2 {
					t.Fatalf("invalid remainder problem %q", q)
				}
				seen[a%b]++
			}
			if len(seen) < 3 || (seen[first] == 0) != tc.change {
				t.Fatalf("first=%d must change=%v, next remainders %v", first, tc.change, seen)
			}
		})
	}
}

// A correct first answer should leave room for the other decision in
// the two practice slots. A miss still gets a retry of the missed role.
func checkAnglePair(t *testing.T) {
	const angles = "geo.basic.angles"
	forward := g4PracticeCalcKey(angles, "A spinner arrow turns through 3/8 of a full 360-degree circle.")
	reverse := g4PracticeCalcKey(angles, "A dial turns through 135 one-degree angles (each is 1/360 of a full circle).")
	if forward == "" || forward != reverse || forward == g4PracticeCalcKey(angles, "A dial turns through 144 one-degree angles.") {
		t.Error("keep the next turn fresh when the known quantity swaps sides")
	}
	const measure = "geo.basic.angle_measure"
	const read = "Use the protractor to measure the angle shown, in degrees. [protractor:35,75]"
	const draw = "Use the protractor to sketch an angle of 60 degrees."
	const sum = "Two angles sit side by side without overlapping. One measures %d degrees and the other measures %d degrees. What is the measure of the combined angle, in degrees?"
	base := g4PracticeCalcKey(measure, fmt.Sprintf(sum, 40, 120))
	if base == "" || base != g4PracticeCalcKey(measure, fmt.Sprintf(sum, 120, 40)) ||
		base == g4PracticeCalcKey(measure, fmt.Sprintf(sum, 60, 100)) || g4PracticeCalcKey(measure, read) != "" {
		t.Error("combine the same angle parts in either order, without excluding unrelated pairs or instruments")
	}
	h, _ := durableFixture(t, true)
	for _, tc := range []struct {
		name, topic string
		kp          int
		first, want string
	}{
		{"wider", angles, 2, "A weather vane opens to a 44-degree angle, then one ray turns 24 degrees wider away from the other ray. What is the angle's measure now?", "without turning|without changing their directions"},
		{"closer", angles, 2, "One arm turns 15 degrees closer toward the other arm.", "without turning|without changing their directions"},
		{"fixed", angles, 2, "A spotlight beam opens to a 75-degree angle and shines twice as far across the harbor without turning. What is the angle's measure now?", "degrees wider|degrees closer"},
		{"unit", angles, 3, "A spinner arrow turns through 1/5 of a full 360-degree circle. How many degrees did it turn?", "turns through [2-9][0-9]*/[0-9]+ of a full"},
		{"reverse", angles, 3, "A spinner arrow turns through 120 one-degree angles (each is 1/360 of a full circle). What fraction of a full circle is that turn?", "turns through [2-9][0-9]*/[0-9]+ of a full"},
		{"nonunit", angles, 3, "A spinner arrow turns through 3/8 of a full 360-degree circle. How many degrees did it turn?", "turns through"},
		{"read", measure, 1, read, "to sketch an angle of"},
		{"sketch", measure, 1, draw, "to measure the angle shown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			who := decisionLearner(t, h, tc.topic)
			session, err := h.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: session.ID, StudentID: who.ID, ConceptID: tc.topic, Source: "practice",
				Question: tc.first, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			want := regexp.MustCompile(tc.want)
			seen := map[string]bool{}
			prefix := fmt.Sprintf("/api/lessons/%s/practice?kp_ordinal=%d&count=1&focus=angle_contrast&seed=", tc.topic, tc.kp)
			for seed := 191; seed < 223; seed++ {
				q := decisionPractice(t, h, who, prefix+strconv.Itoa(seed))[0]
				if !want.MatchString(q) {
					t.Fatalf("after %q got %q", tc.first, q)
				}
				for _, s := range []string{"degrees wider", "degrees closer", "one-degree angles", "/"} {
					if strings.Contains(q, s) {
						seen[s] = true
					}
				}
			}
			if tc.name == "fixed" && (!seen["degrees wider"] || !seen["degrees closer"]) {
				t.Fatalf("missing wider/closer variation: %v", seen)
			}
			if tc.name == "nonunit" && !seen["one-degree angles"] {
				t.Fatal("a reverse conversion must remain reachable")
			}
		})
	}
}

// G22-G23: short two-success rounds contrast places, pair division unit and
// calculation prompts with varying quotients and require regrouping after a
// no-trade opening success while keeping first draws random and credit intact.
func checkShortRoundCoverage(t *testing.T) {
	h, _ := durableFixture(t, true)

	// 1. Place value KP 1 (tens, hundreds, thousands, millions): both orders.
	for _, tc := range []struct {
		topic, name string
		unit        int
		namedQ      string
		namedExp    string
		otherQ      string
		otherExp    string
	}{
		{
			"arith.place.tens", "tens", 10,
			"In the number 62, what is the value of the digit 6? (enter a number)", "60",
			"In the number 62, what is the value of the digit 2? (enter a number)", "2",
		},
		{
			"arith.place.hundreds", "hundreds", 100,
			"In the number 635, what is the value of the digit 6?", "600",
			"In the number 635, what is the value of the digit 5?", "5",
		},
		{
			"arith.place.thousands", "thousands", 1000,
			"In the number 6,352, what is the value of the digit 6?", "6000",
			"In the number 6,352, what is the value of the digit 2?", "2",
		},
		{
			"arith.place.millions", "millions", 1000000,
			"In the number 6,421,358, what is the value of the digit in the millions place? (enter a number)", "6000000",
			"In the number 6,421,358, what is the value of the digit in the tens place? (enter a number)", "50",
		},
	} {
		t.Run("place_"+tc.name, func(t *testing.T) {
			isNamedPrompt := func(q, exp string) bool {
				if tc.topic == "arith.place.millions" {
					return strings.Contains(strings.ToLower(q), "in the millions place")
				}
				v, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(exp), ",", ""))
				return err == nil && v >= tc.unit && v < tc.unit*10
			}
			// After non-named first success -> second must ask named place.
			whoOther := decisionLearner(t, h, tc.topic)
			sessOther, err := h.db.CreateSession(whoOther.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessOther.ID, StudentID: whoOther.ID, ConceptID: tc.topic, Source: "practice",
				Question: tc.otherQ, Answer: tc.otherExp, Expected: tc.otherExp, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 301; seed < 311; seed++ {
				q := decisionPractice(t, h, whoOther, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=%d", tc.topic, seed))[0]
				exp := anchorAnswerFor(t, h, whoOther.ID, tc.topic, q)
				if !isNamedPrompt(q, exp) {
					t.Fatalf("%s after non-named success must ask %s place, got q=%q exp=%q", tc.topic, tc.name, q, exp)
				}
			}
			// After named first success -> second must ask a different place.
			whoNamed := decisionLearner(t, h, tc.topic)
			sessNamed, err := h.db.CreateSession(whoNamed.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessNamed.ID, StudentID: whoNamed.ID, ConceptID: tc.topic, Source: "practice",
				Question: tc.namedQ, Answer: tc.namedExp, Expected: tc.namedExp, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 321; seed < 331; seed++ {
				q := decisionPractice(t, h, whoNamed, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=%d", tc.topic, seed))[0]
				exp := anchorAnswerFor(t, h, whoNamed.ID, tc.topic, q)
				if isNamedPrompt(q, exp) {
					t.Fatalf("%s after named success must contrast with another place, got q=%q exp=%q", tc.topic, q, exp)
				}
			}
		})
	}

	// 1b. G22a: missing a specific non-named place (tens AND a distinct lower
	// position so a hardcoded tens retry would fail) must retry that exact
	// missed position with a fresh number, then contrast with the named place.
	hPlaceMiss, rebootPlace := durableFixture(t, true)
	for _, tc := range []struct {
		topic     string
		role      string
		placeWord string
		placeUnit int
		namedWord string
		namedUnit int
	}{
		{"arith.place.hundreds", "place_hundreds_tens", "tens", 10, "hundreds", 100},
		{"arith.place.hundreds", "place_hundreds_ones", "ones", 1, "hundreds", 100},
		{"arith.place.thousands", "place_thousands_tens", "tens", 10, "thousands", 1000},
		{"arith.place.thousands", "place_thousands_hundreds", "hundreds", 100, "thousands", 1000},
		{"arith.place.millions", "place_millions_tens", "tens", 10, "millions", 1000000},
		{"arith.place.millions", "place_millions_ten_thousands", "ten-thousands", 10000, "millions", 1000000},
	} {
		t.Run("g22a_"+tc.role, func(t *testing.T) {
			who := decisionLearner(t, hPlaceMiss, tc.topic)
			first := decisionPractice(t, hPlaceMiss, who, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&focus=%s&seed=741", tc.topic, tc.role))[0]
			gotRole := decisionSubmission(t, hPlaceMiss, who, tc.topic, first)
			if gotRole != tc.role {
				t.Fatalf("expected exact place retry role %q for %q, got %q", tc.role, first, gotRole)
			}
			// Simulate reload before requesting the focused retry.
			if tc.role == "place_hundreds_tens" {
				hPlaceMiss = rebootPlace()
			}
			isPlace := func(q, exp string, word string, unit int) bool {
				if tc.topic == "arith.place.millions" {
					return strings.Contains(strings.ToLower(q), "in the "+word+" place")
				}
				v, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(exp), ",", ""))
				if err != nil {
					return false
				}
				if v == 0 {
					// Zero-valued digit: verify its position inside the number string.
					return strings.Contains(q, "digit 0")
				}
				return v >= unit && v < unit*10
			}
			var retryQ, retryExp string
			for seed := 760; seed < 784; seed++ {
				q := decisionPractice(t, hPlaceMiss, who, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&focus=%s&seed=%d&exclude=%s", tc.topic, gotRole, seed, url.QueryEscape(first)))[0]
				exp := anchorAnswerFor(t, hPlaceMiss, who.ID, tc.topic, q)
				if generator.QuestionStem(q) == generator.QuestionStem(first) {
					t.Fatalf("%s retry repeated exact missed prompt %q", tc.role, q)
				}
				if !isPlace(q, exp, tc.placeWord, tc.placeUnit) {
					t.Fatalf("%s retry drifted off %s place: q=%q exp=%q", tc.role, tc.placeWord, q, exp)
				}
				if retryQ == "" {
					retryQ, retryExp = q, exp
				}
			}
			// Answer the exact-place retry correctly -> second success must contrast with named place.
			ansBody, _ := json.Marshal(map[string]any{"concept_id": tc.topic, "question": retryQ, "answer": retryExp, "elapsed": 4, "submission_id": "g22a-fix-" + tc.role})
			resRaw := familyRequest(t, hPlaceMiss, who, http.MethodPost, "/api/study/answer", string(ansBody), http.StatusOK)
			if !strings.Contains(resRaw, `"correct":true`) {
				t.Fatalf("retry submission did not pass: %s", resRaw)
			}
			for seed := 800; seed < 812; seed++ {
				q := decisionPractice(t, hPlaceMiss, who, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=%d", tc.topic, seed))[0]
				exp := anchorAnswerFor(t, hPlaceMiss, who.ID, tc.topic, q)
				if !isPlace(q, exp, tc.namedWord, tc.namedUnit) {
					t.Fatalf("%s after exact retry must contrast with %s place, got q=%q exp=%q", tc.role, tc.namedWord, q, exp)
				}
			}
		})
	}

	// 1c. PV-01: returning from an assessment miss (Timed Quiz/Quiz, Review or
	// Starting Check) to Learn with no injected focus must open on a different
	// number testing the exact missed place, then contrast on the second draw.
	// Saved unrelated prompts survive restart without satisfying the missed place,
	// and resolved, correct, stale or KP-2 misses never hijack ordinary variety.
	t.Run("pv01_assessment_miss_to_learn_recovery", func(t *testing.T) {
		hPV, rebootPV := durableFixture(t, true)
		ownerTok, owner, err := hPV.app.auth.Signup("Parent", "pv01owner", "Synthetic-Only-947!")
		if err != nil {
			t.Fatal(err)
		}
		if err := hPV.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
			t.Fatal(err)
		}
		ownerID := restartIdentity{ID: owner.ID, Token: ownerTok}

		isUnit := func(exp string, unit int) bool {
			v, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(exp), ",", ""))
			return err == nil && v >= unit && v < unit*10
		}

		// Paired equal 0/1 histories (tens via quiz vs hundreds via review vs tens via diagnostic), no injected focus.
		for _, tc := range []struct {
			name    string
			source  string
			missedQ string
			exp     string
			wrong   string
			unit    int
		}{
			{"quiz_tens", "quiz", "In the number 1,297, what is the value of the digit 9?", "90", "9", 10},
			{"review_hundreds", "review", "In the number 9,827, what is the value of the digit 8?", "800", "8", 100},
			{"diagnostic_tens", "diagnostic", "In the number 3,219, what is the value of the digit 1?", "10", "1", 10},
		} {
			who := decisionLearner(t, hPV, "arith.place.thousands")
			sess, err := hPV.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.place.thousands", Source: tc.source,
				Question: tc.missedQ, Answer: tc.wrong, Expected: tc.exp, Correct: false, Timestamp: time.Now().Add(-5 * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			var firstQ, firstExp string
			for seed := 101; seed <= 112; seed++ {
				qs := decisionPractice(t, hPV, who, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=3&kp_ordinal=1&seed=%d", seed))
				exp := anchorAnswerFor(t, hPV, who.ID, "arith.place.thousands", qs[0])
				if generator.QuestionStem(qs[0]) == generator.QuestionStem(tc.missedQ) {
					t.Fatalf("PV-01 %s repeated exact missed assessment number: %q", tc.name, qs[0])
				}
				if !isUnit(exp, tc.unit) {
					t.Fatalf("PV-01 %s ordinary opener missed target unit %d on seed %d: q=%q exp=%q", tc.name, tc.unit, seed, qs[0], exp)
				}
				if firstQ == "" {
					firstQ, firstExp = qs[0], exp
				}
			}
			// Complete fresh recovery -> next place_contrast must ask thousands, and parent keeps independent vs practice separate.
			if tc.name == "quiz_tens" {
				b1, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": firstQ, "answer": firstExp, "elapsed": 4, "submission_id": "pv01-rec-1"})
				if raw := familyRequest(t, hPV, who, http.MethodPost, "/api/study/answer", string(b1), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
					t.Fatalf("PV-01 recovery answer failed: %s", raw)
				}
				contrastQ := decisionPractice(t, hPV, who, "/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=141")[0]
				contrastExp := anchorAnswerFor(t, hPV, who.ID, "arith.place.thousands", contrastQ)
				if !isUnit(contrastExp, 1000) {
					t.Fatalf("PV-01 after resolving tens must contrast with thousands, got q=%q exp=%q", contrastQ, contrastExp)
				}
				b2, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": contrastQ, "answer": contrastExp, "elapsed": 4, "submission_id": "pv01-rec-2"})
				if raw := familyRequest(t, hPV, who, http.MethodPost, "/api/study/answer", string(b2), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
					t.Fatalf("PV-01 contrast answer failed: %s", raw)
				}
				// Resolved miss must NOT revive on a subsequent fresh draw (ordinary variety returns).
				sawNonTens := false
				for seed := 151; seed <= 170; seed++ {
					q := decisionPractice(t, hPV, who, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&seed=%d", seed))[0]
					if !isUnit(anchorAnswerFor(t, hPV, who.ID, "arith.place.thousands", q), 10) {
						sawNonTens = true
						break
					}
				}
				if !sawNonTens {
					t.Fatal("PV-01 revived resolved tens assessment miss")
				}
				evReq, _ := json.Marshal(map[string]any{"student_id": who.ID})
				evRaw := familyRequest(t, hPV, ownerID, http.MethodPost, "/api/admin/lantern/evidence", string(evReq), http.StatusOK)
				var ev struct {
					Topics []struct {
						ConceptID          string `json:"concept_id"`
						Practice           int    `json:"practice"`
						PracticeCorrect    int    `json:"practice_correct"`
						Independent        int    `json:"independent"`
						IndependentCorrect int    `json:"independent_correct"`
					} `json:"topics"`
				}
				if err := json.Unmarshal([]byte(evRaw), &ev); err != nil {
					t.Fatalf("decode PV-01 evidence: %v", err)
				}
				found := false
				for _, tp := range ev.Topics {
					if tp.ConceptID == "arith.place.thousands" {
						found = true
						if tp.Independent != 1 || tp.IndependentCorrect != 0 || tp.Practice != 2 || tp.PracticeCorrect != 2 {
							t.Fatalf("PV-01 parent evidence mismatch: %+v", tp)
						}
					}
				}
				if !found {
					t.Fatalf("PV-01 arith.place.thousands missing from parent evidence")
				}
			}
		}

		// Two-row Starting Check history (place-followup.json): missed tens (1 in 3,219 -> 1)
		// followed by a correct thousands probe (6 in 6,831 -> 6000) MUST still open on fresh
		// tens (12/12, seeds 101-112). Equal-score control changing ONLY the second probe to
		// tens (3 in 6,831 -> 30) resolves tens and retains ordinary place variety.
		whoDiagDiff := decisionLearner(t, hPV, "arith.place.thousands")
		sessDD, err := hPV.db.CreateSession(whoDiagDiff.ID)
		if err != nil {
			t.Fatal(err)
		}
		diagMissQ := "In the number 3,219, what is the value of the digit 1?"
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDD.ID, StudentID: whoDiagDiff.ID, ConceptID: "arith.place.thousands", Source: "diagnostic",
			Question: diagMissQ, Answer: "1", Expected: "10", Correct: false, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDD.ID, StudentID: whoDiagDiff.ID, ConceptID: "arith.place.thousands", Source: "diagnostic",
			Question: "In the number 6,831, what is the value of the digit 6?", Answer: "6000", Expected: "6000", Correct: true, Timestamp: time.Now().UTC().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		var diagRecQ, diagRecExp string
		for seed := 101; seed <= 112; seed++ {
			qs := decisionPractice(t, hPV, whoDiagDiff, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=3&kp_ordinal=1&seed=%d", seed))
			exp := anchorAnswerFor(t, hPV, whoDiagDiff.ID, "arith.place.thousands", qs[0])
			if generator.QuestionStem(qs[0]) == generator.QuestionStem(diagMissQ) {
				t.Fatalf("PV-01 two-row diagnostic repeated exact missed number: %q", qs[0])
			}
			if !isUnit(exp, 10) {
				t.Fatalf("PV-01 two-row diagnostic (thousands pass after tens miss) failed to open on tens on seed %d: q=%q exp=%q", seed, qs[0], exp)
			}
			if diagRecQ == "" {
				diagRecQ, diagRecExp = qs[0], exp
			}
		}
		// Answering that fresh tens item right resolves the UTC diagnostic miss and contrasts with thousands.
		bDiagRec, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": diagRecQ, "answer": diagRecExp, "elapsed": 4, "submission_id": "pv01-diag-rec-1"})
		if raw := familyRequest(t, hPV, whoDiagDiff, http.MethodPost, "/api/study/answer", string(bDiagRec), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
			t.Fatalf("PV-01 two-row diagnostic recovery answer failed: %s", raw)
		}
		diagContrastQ := decisionPractice(t, hPV, whoDiagDiff, "/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=145")[0]
		diagContrastExp := anchorAnswerFor(t, hPV, whoDiagDiff.ID, "arith.place.thousands", diagContrastQ)
		if !isUnit(diagContrastExp, 1000) {
			t.Fatalf("PV-01 two-row diagnostic after resolving tens must contrast with thousands, got q=%q exp=%q", diagContrastQ, diagContrastExp)
		}

		whoDiagSame := decisionLearner(t, hPV, "arith.place.thousands")
		sessDS, err := hPV.db.CreateSession(whoDiagSame.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDS.ID, StudentID: whoDiagSame.ID, ConceptID: "arith.place.thousands", Source: "diagnostic",
			Question: diagMissQ, Answer: "1", Expected: "10", Correct: false, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDS.ID, StudentID: whoDiagSame.ID, ConceptID: "arith.place.thousands", Source: "diagnostic",
			Question: "In the number 6,831, what is the value of the digit 3?", Answer: "30", Expected: "30", Correct: true, Timestamp: time.Now().UTC().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		diagSamePlaces := map[int]bool{}
		for seed := 101; seed <= 130; seed++ {
			q := decisionPractice(t, hPV, whoDiagSame, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV, whoDiagSame.ID, "arith.place.thousands", q)
			for _, u := range []int{1, 10, 100, 1000} {
				if isUnit(exp, u) {
					diagSamePlaces[u] = true
				}
			}
		}
		if len(diagSamePlaces) < 2 {
			t.Fatalf("PV-01 equal-score same-place diagnostic control lost ordinary variety: %v", diagSamePlaces)
		}

		// Saved unrelated pending prompt (ones) survives restart and answering it right
		// does NOT satisfy the unresolved tens assessment miss: place_contrast must ask tens next.
		whoSaved := decisionLearner(t, hPV, "arith.place.thousands")
		sessS, err := hPV.db.CreateSession(whoSaved.ID)
		if err != nil {
			t.Fatal(err)
		}
		onesQ := "In the number 4,125, what is the value of the digit 5?"
		d := 0.4
		hPV.app.eng.SetStudyAnchorBatch(whoSaved.ID, "arith.place.thousands", map[string]engine.Anchor{
			onesQ: {Answer: "5", Explanation: "5 ones = 5.", Difficulty: &d},
		})
		saveBody, _ := json.Marshal(map[string]any{
			"concept_id": "arith.place.thousands", "kp_index": 0, "consecutive": 0, "answered": 0, "correct": 0,
			"pending_question": map[string]any{"question": onesQ}, "client_seq": 1,
		})
		familyRequest(t, hPV, whoSaved, http.MethodPost, "/api/study/lesson-state", string(saveBody), http.StatusOK)
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessS.ID, StudentID: whoSaved.ID, ConceptID: "arith.place.thousands", Source: "quiz",
			Question: "In the number 1,297, what is the value of the digit 9?", Answer: "9", Expected: "90", Correct: false, Timestamp: time.Now().Add(-2 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		hPV = rebootPV()
		stRaw := familyRequest(t, hPV, whoSaved, http.MethodGet, "/api/study/lesson-state?concept=arith.place.thousands", "", http.StatusOK)
		if !strings.Contains(stRaw, "4,125") {
			t.Fatalf("PV-01 saved pending prompt lost across restart: %s", stRaw)
		}
		hPV.app.eng.SetStudyAnchorBatch(whoSaved.ID, "arith.place.thousands", map[string]engine.Anchor{
			onesQ: {Answer: "5", Explanation: "5 ones = 5.", Difficulty: &d},
		})
		ansOnes, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": onesQ, "answer": "5", "elapsed": 4, "submission_id": "pv01-saved-ones"})
		if raw := familyRequest(t, hPV, whoSaved, http.MethodPost, "/api/study/answer", string(ansOnes), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
			t.Fatalf("PV-01 saved ones answer failed: %s", raw)
		}
		for seed := 201; seed <= 212; seed++ {
			q := decisionPractice(t, hPV, whoSaved, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&focus=place_contrast&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV, whoSaved.ID, "arith.place.thousands", q)
			if generator.QuestionStem(q) == "In the number 1,297, what is the value of the digit 9?" {
				t.Fatalf("PV-01 saved-pending follow-up repeated missed assessment number: %q", q)
			}
			if !isUnit(exp, 10) {
				t.Fatalf("PV-01 saved unrelated ones prompt silently satisfied tens miss: got q=%q exp=%q", q, exp)
			}
		}

		// Controls: correct assessment, stale (>14d) assessment miss and KP 2 ratio miss retain ordinary variety.
		for _, ctrl := range []struct {
			name    string
			q       string
			exp     string
			ans     string
			correct bool
			age     time.Duration
		}{
			{"correct_assessment", "In the number 1,297, what is the value of the digit 9?", "90", "90", true, 5 * time.Minute},
			{"stale_miss", "In the number 1,297, what is the value of the digit 9?", "90", "9", false, 15 * 24 * time.Hour},
			{"kp2_ratio_miss", "In 5,485, how many times greater is the value of the first 5 than the second 5?", "1000", "10", false, 5 * time.Minute},
		} {
			whoC := decisionLearner(t, hPV, "arith.place.thousands")
			sessC, err := hPV.db.CreateSession(whoC.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessC.ID, StudentID: whoC.ID, ConceptID: "arith.place.thousands", Source: "quiz",
				Question: ctrl.q, Answer: ctrl.ans, Expected: ctrl.exp, Correct: ctrl.correct, Timestamp: time.Now().Add(-ctrl.age),
			}); err != nil {
				t.Fatal(err)
			}
			placesSeen := map[int]bool{}
			for seed := 301; seed <= 330; seed++ {
				q := decisionPractice(t, hPV, whoC, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&seed=%d", seed))[0]
				exp := anchorAnswerFor(t, hPV, whoC.ID, "arith.place.thousands", q)
				for _, u := range []int{1, 10, 100, 1000} {
					if isUnit(exp, u) {
						placesSeen[u] = true
					}
				}
			}
			if len(placesSeen) < 2 {
				t.Fatalf("PV-01 control %s lost ordinary place variety: %v", ctrl.name, placesSeen)
			}
		}

		// Millions zero-digit / ten-thousands assessment miss recovery.
		whoMil := decisionLearner(t, hPV, "arith.place.millions")
		sessM, err := hPV.db.CreateSession(whoMil.ID)
		if err != nil {
			t.Fatal(err)
		}
		milMiss := "In the number 4,502,318, what is the value of the digit in the ten-thousands place? (enter a number)"
		if _, err := hPV.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessM.ID, StudentID: whoMil.ID, ConceptID: "arith.place.millions", Source: "review",
			Question: milMiss, Answer: "10000", Expected: "0", Correct: false, Timestamp: time.Now().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		for seed := 401; seed <= 410; seed++ {
			qs := decisionPractice(t, hPV, whoMil, fmt.Sprintf("/api/lessons/arith.place.millions/practice?count=3&kp_ordinal=1&seed=%d", seed))
			if !strings.Contains(strings.ToLower(qs[0]), "in the ten-thousands place") {
				t.Fatalf("PV-01 millions ten-thousands opener drifted: %q", qs[0])
			}
			if generator.QuestionStem(qs[0]) == generator.QuestionStem(milMiss) {
				t.Fatalf("PV-01 millions repeated exact missed number: %q", qs[0])
			}
		}

		// Flag-off parity: with Grade 4 disabled, assessment history does not force
		// a Grade 4 place-value focus on ordinary practice.
		hOff, _ := durableFixture(t, true)
		hOff.app.grade4 = false
		whoOff := decisionLearner(t, hOff, "arith.place.thousands")
		sessOff, err := hOff.db.CreateSession(whoOff.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hOff.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessOff.ID, StudentID: whoOff.ID, ConceptID: "arith.place.thousands", Source: "quiz",
			Question: "In the number 1,297, what is the value of the digit 9?", Answer: "9", Expected: "90", Correct: false, Timestamp: time.Now().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		sawNonTensOff := false
		for seed := 501; seed <= 515; seed++ {
			q := decisionPractice(t, hOff, whoOff, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=1&seed=%d", seed))[0]
			if !isUnit(anchorAnswerFor(t, hOff, whoOff.ID, "arith.place.thousands", q), 10) {
				sawNonTensOff = true
				break
			}
		}
		if !sawNonTensOff {
			t.Fatal("PV-01 leaked Grade 4 assessment place-recovery into flag-off practice")
		}
	})

	// 1d. PV-03: arith.place.thousands KP 2 ratio-distance recovery (in-lesson
	// and from Review/Quiz/Starting Check), rejecting same-numeral 100 from
	// ten-times-value tasks or different ratio distances, preserving saved
	// unrelated KP 2 prompts across restart and keeping contrast non-repeating.
	t.Run("pv03_thousands_kp2_ratio_recovery", func(t *testing.T) {
		hPV3, rebootPV3 := durableFixture(t, true)
		ownerTok, owner, err := hPV3.app.auth.Signup("Parent", "pv03owner", "Synthetic-Only-947!")
		if err != nil {
			t.Fatal(err)
		}
		if err := hPV3.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
			t.Fatal(err)
		}
		ownerID := restartIdentity{ID: owner.ID, Token: ownerTok}

		isRatioDist := func(q, exp string, ratio int) bool {
			return strings.Contains(strings.ToLower(q), "how many times") &&
				strings.TrimSpace(exp) == strconv.Itoa(ratio)
		}
		tenTimes100Q := "In 5,216, what is the value of a digit 1 that is 10 times as great as the 1 shown here? (enter a number)"

		// A. In-lesson practice miss on ratio-100: must return exact practice_focus,
		// serve fresh ratio-100 comparisons (never ten-times-value producing 100)
		// and contrast with a non-100 answer after recovery.
		whoIn := decisionLearner(t, hPV3, "arith.place.thousands")
		d := 0.4
		// Draw real served KP 2 ratio-100 item to confirm real anchor sets PracticeFocus.
		var realRatio100Q string
		for seed := 210; seed < 260 && realRatio100Q == ""; seed++ {
			for _, q := range decisionPractice(t, hPV3, whoIn, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=6&kp_ordinal=2&seed=%d", seed)) {
				if isRatioDist(q, anchorAnswerFor(t, hPV3, whoIn.ID, "arith.place.thousands", q), 100) {
					realRatio100Q = q
					break
				}
			}
		}
		if realRatio100Q == "" {
			t.Fatal("PV-03 could not draw real ratio-100 KP 2 prompt")
		}
		missInBody, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": realRatio100Q, "answer": "10", "elapsed": 4, "submission_id": "pv03-in-miss"})
		missInRaw := familyRequest(t, hPV3, whoIn, http.MethodPost, "/api/study/answer", string(missInBody), http.StatusOK)
		if !strings.Contains(missInRaw, `"practice_focus":"place_thousands_ratio_100"`) {
			t.Fatalf("PV-03 in-lesson ratio-100 miss did not emit place_thousands_ratio_100: %s", missInRaw)
		}
		var retryInQ string
		for seed := 261; seed <= 272; seed++ {
			q := decisionPractice(t, hPV3, whoIn, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_thousands_ratio_100&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV3, whoIn.ID, "arith.place.thousands", q)
			if generator.QuestionStem(q) == generator.QuestionStem(realRatio100Q) {
				t.Fatalf("PV-03 in-lesson retry repeated missed ratio-100 stem: %q", q)
			}
			if !isRatioDist(q, exp, 100) {
				t.Fatalf("PV-03 in-lesson retry drifted from ratio-100 comparison: q=%q exp=%q", q, exp)
			}
			if retryInQ == "" {
				retryInQ = q
			}
		}
		passInBody, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": retryInQ, "answer": "100", "elapsed": 4, "submission_id": "pv03-in-pass"})
		if raw := familyRequest(t, hPV3, whoIn, http.MethodPost, "/api/study/answer", string(passInBody), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
			t.Fatalf("PV-03 in-lesson ratio-100 recovery failed: %s", raw)
		}
		for seed := 273; seed <= 284; seed++ {
			q := decisionPractice(t, hPV3, whoIn, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_contrast&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV3, whoIn.ID, "arith.place.thousands", q)
			if strings.TrimSpace(exp) == "100" {
				t.Fatalf("PV-03 KP 2 place_contrast repeated answer 100 after ratio-100 success: q=%q exp=%q", q, exp)
			}
		}

		// A2. KP 2 place_contrast never repeats the first numeric answer across
		// ten-times-value (10, 100 and 1000) or ratio (10 and 1000) openers.
		hPV3C, _ := durableFixture(t, true)
		for _, ctc := range []struct {
			name string
			q    string
			exp  string
		}{
			{"ten_times_10", "In 5,261, what is the value of a digit 1 that is 10 times as great as the 1 shown here? (enter a number)", "10"},
			{"ten_times_100", tenTimes100Q, "100"},
			{"ten_times_1000", "In 5,126, what is the value of a digit 1 that is 10 times as great as the 1 shown here? (enter a number)", "1000"},
			{"ratio_10", "Compare the two 4s in 1,443. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)", "10"},
			{"ratio_1000", "Compare the two 8s in 8,328. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)", "1000"},
		} {
			whoC := decisionLearner(t, hPV3C, "arith.place.thousands")
			sessC, err := hPV3C.db.CreateSession(whoC.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hPV3C.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessC.ID, StudentID: whoC.ID, ConceptID: "arith.place.thousands", Source: "practice",
				Question: ctc.q, Answer: ctc.exp, Expected: ctc.exp, Correct: true, Timestamp: time.Now().UTC().Add(-time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 285; seed <= 296; seed++ {
				q := decisionPractice(t, hPV3C, whoC, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_contrast&seed=%d", seed))[0]
				exp := anchorAnswerFor(t, hPV3C, whoC.ID, "arith.place.thousands", q)
				if strings.TrimSpace(exp) == ctc.exp {
					t.Fatalf("PV-03 %s place_contrast repeated answer %s on seed %d: q=%q exp=%q", ctc.name, ctc.exp, seed, q, exp)
				}
			}
		}

		// B. Assessment misses (Review 6,268 ratio-100, Quiz 2,719 vs 9,123 ratio-100,
		// Diagnostic 8,328 ratio-1000, Review 1,443 ratio-10) with NO injected focus.
		for _, tc := range []struct {
			name    string
			source  string
			missedQ string
			exp     string
			wrong   string
			ratio   int
		}{
			{"review_ratio_100", "review", "Compare the two 6s in 6,268. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)", "100", "10", 100},
			{"quiz_pair_ratio_100", "quiz", "Compare the digit 2 in 2,719 and in 9,123. How many times as great is the value of the 2 in 2,719 as in 9,123? (enter a number)", "100", "10", 100},
			{"diagnostic_ratio_1000", "diagnostic", "Compare the two 8s in 8,328. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)", "1000", "10", 1000},
			{"review_ratio_10", "review", "Compare the two 4s in 1,443. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)", "10", "100", 10},
		} {
			who := decisionLearner(t, hPV3, "arith.place.thousands")
			sess, err := hPV3.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.place.thousands", Source: tc.source,
				Question: tc.missedQ, Answer: tc.wrong, Expected: tc.exp, Correct: false, Timestamp: time.Now().UTC().Add(-5 * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			var firstQ string
			for seed := 211; seed <= 222; seed++ {
				qs := decisionPractice(t, hPV3, who, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=3&kp_ordinal=2&seed=%d", seed))
				exp := anchorAnswerFor(t, hPV3, who.ID, "arith.place.thousands", qs[0])
				if generator.QuestionStem(qs[0]) == generator.QuestionStem(tc.missedQ) {
					t.Fatalf("PV-03 %s repeated exact missed comparison: %q", tc.name, qs[0])
				}
				if !isRatioDist(qs[0], exp, tc.ratio) {
					t.Fatalf("PV-03 %s ordinary KP 2 opener missed ratio %d on seed %d: q=%q exp=%q", tc.name, tc.ratio, seed, qs[0], exp)
				}
				if firstQ == "" {
					firstQ = qs[0]
				}
			}
			if tc.name == "review_ratio_100" {
				// Complete fresh ratio-100 -> contrast non-100 -> parent keeps independent 0/1 separate from guided 2/2.
				b1, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": firstQ, "answer": "100", "elapsed": 4, "submission_id": "pv03-rev-1"})
				if raw := familyRequest(t, hPV3, who, http.MethodPost, "/api/study/answer", string(b1), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
					t.Fatalf("PV-03 review recovery answer failed: %s", raw)
				}
				cQ := decisionPractice(t, hPV3, who, "/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_contrast&seed=231")[0]
				cExp := anchorAnswerFor(t, hPV3, who.ID, "arith.place.thousands", cQ)
				if strings.TrimSpace(cExp) == "100" {
					t.Fatalf("PV-03 review contrast repeated 100: q=%q exp=%q", cQ, cExp)
				}
				b2, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": cQ, "answer": cExp, "elapsed": 4, "submission_id": "pv03-rev-2"})
				if raw := familyRequest(t, hPV3, who, http.MethodPost, "/api/study/answer", string(b2), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
					t.Fatalf("PV-03 review contrast answer failed: %s", raw)
				}
				evReq, _ := json.Marshal(map[string]any{"student_id": who.ID})
				evRaw := familyRequest(t, hPV3, ownerID, http.MethodPost, "/api/admin/lantern/evidence", string(evReq), http.StatusOK)
				var ev struct {
					Topics []struct {
						ConceptID          string `json:"concept_id"`
						Practice           int    `json:"practice"`
						PracticeCorrect    int    `json:"practice_correct"`
						Independent        int    `json:"independent"`
						IndependentCorrect int    `json:"independent_correct"`
					} `json:"topics"`
				}
				if err := json.Unmarshal([]byte(evRaw), &ev); err != nil {
					t.Fatalf("decode PV-03 evidence: %v", err)
				}
				found := false
				for _, tp := range ev.Topics {
					if tp.ConceptID == "arith.place.thousands" {
						found = true
						if tp.Independent != 1 || tp.IndependentCorrect != 0 || tp.Practice != 2 || tp.PracticeCorrect != 2 {
							t.Fatalf("PV-03 parent evidence mismatch: %+v", tp)
						}
					}
				}
				if !found {
					t.Fatal("PV-03 arith.place.thousands missing from parent evidence")
				}
			}
		}

		// C. Equal-score controls:
		// (1) Same numeral 100 from ten-times-value does NOT resolve missed ratio-100.
		whoWrongOp := decisionLearner(t, hPV3, "arith.place.thousands")
		sessWO, err := hPV3.db.CreateSession(whoWrongOp.ID)
		if err != nil {
			t.Fatal(err)
		}
		q6268 := "Compare the two 6s in 6,268. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)"
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessWO.ID, StudentID: whoWrongOp.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: q6268, Answer: "10", Expected: "100", Correct: false, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessWO.ID, StudentID: whoWrongOp.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: tenTimes100Q, Answer: "100", Expected: "100", Correct: true, Timestamp: time.Now().UTC().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		for seed := 211; seed <= 222; seed++ {
			q := decisionPractice(t, hPV3, whoWrongOp, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=3&kp_ordinal=2&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV3, whoWrongOp.ID, "arith.place.thousands", q)
			if !isRatioDist(q, exp, 100) {
				t.Fatalf("PV-03 ten-times-value 100 falsely resolved ratio-100 miss on seed %d: q=%q exp=%q", seed, q, exp)
			}
		}

		// (2) Different ratio distance (10) does NOT resolve missed ratio-100.
		whoDiffDist := decisionLearner(t, hPV3, "arith.place.thousands")
		sessDD, err := hPV3.db.CreateSession(whoDiffDist.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDD.ID, StudentID: whoDiffDist.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: q6268, Answer: "10", Expected: "100", Correct: false, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessDD.ID, StudentID: whoDiffDist.ID, ConceptID: "arith.place.thousands", Source: "practice",
			Question: "Compare the two 4s in 1,443. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)",
			Answer:   "10", Expected: "10", Correct: true, Timestamp: time.Now().UTC().Add(-2 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		for seed := 211; seed <= 222; seed++ {
			q := decisionPractice(t, hPV3, whoDiffDist, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_contrast&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV3, whoDiffDist.ID, "arith.place.thousands", q)
			if !isRatioDist(q, exp, 100) {
				t.Fatalf("PV-03 ratio-10 success falsely resolved ratio-100 miss on seed %d: q=%q exp=%q", seed, q, exp)
			}
		}

		// (3) Same-score already-resolved control (fresh ratio-100 right on 7,375) retains ordinary KP 2 variety.
		whoResolved := decisionLearner(t, hPV3, "arith.place.thousands")
		sessRes, err := hPV3.db.CreateSession(whoResolved.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessRes.ID, StudentID: whoResolved.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: q6268, Answer: "10", Expected: "100", Correct: false, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessRes.ID, StudentID: whoResolved.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: "Compare the two 7s in 7,375. How many times as great is the value of the 7 on the left as the value of the 7 on the right? (enter a number)",
			Answer:   "100", Expected: "100", Correct: true, Timestamp: time.Now().UTC().Add(-3 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		sawNonRatio100 := false
		for seed := 211; seed <= 235; seed++ {
			q := decisionPractice(t, hPV3, whoResolved, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&seed=%d", seed))[0]
			if !isRatioDist(q, anchorAnswerFor(t, hPV3, whoResolved.ID, "arith.place.thousands", q), 100) {
				sawNonRatio100 = true
				break
			}
		}
		if !sawNonRatio100 {
			t.Fatal("PV-03 already-resolved ratio-100 history lost ordinary KP 2 variety")
		}

		// D. Saved unrelated KP 2 pending item (ten-times-value 100) survives restart
		// and answering it right does NOT satisfy missed ratio-100.
		whoSaved2 := decisionLearner(t, hPV3, "arith.place.thousands")
		sessS2, err := hPV3.db.CreateSession(whoSaved2.ID)
		if err != nil {
			t.Fatal(err)
		}
		hPV3.app.eng.SetStudyAnchorBatch(whoSaved2.ID, "arith.place.thousands", map[string]engine.Anchor{
			tenTimes100Q: {Answer: "100", Explanation: "10 x 10 = 100.", Difficulty: &d},
		})
		saveBody2, _ := json.Marshal(map[string]any{
			"concept_id": "arith.place.thousands", "kp_index": 1, "consecutive": 0, "answered": 2, "correct": 2,
			"pending_question": map[string]any{"question": tenTimes100Q}, "client_seq": 1,
		})
		familyRequest(t, hPV3, whoSaved2, http.MethodPost, "/api/study/lesson-state", string(saveBody2), http.StatusOK)
		if _, err := hPV3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessS2.ID, StudentID: whoSaved2.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: q6268, Answer: "10", Expected: "100", Correct: false, Timestamp: time.Now().UTC().Add(-2 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		hPV3 = rebootPV3()
		stRaw2 := familyRequest(t, hPV3, whoSaved2, http.MethodGet, "/api/study/lesson-state?concept=arith.place.thousands", "", http.StatusOK)
		if !strings.Contains(stRaw2, "5,216") {
			t.Fatalf("PV-03 saved KP 2 pending prompt lost across restart: %s", stRaw2)
		}
		hPV3.app.eng.SetStudyAnchorBatch(whoSaved2.ID, "arith.place.thousands", map[string]engine.Anchor{
			tenTimes100Q: {Answer: "100", Explanation: "10 x 10 = 100.", Difficulty: &d},
		})
		ansTen100, _ := json.Marshal(map[string]any{"concept_id": "arith.place.thousands", "question": tenTimes100Q, "answer": "100", "elapsed": 4, "submission_id": "pv03-saved-100"})
		if raw := familyRequest(t, hPV3, whoSaved2, http.MethodPost, "/api/study/answer", string(ansTen100), http.StatusOK); !strings.Contains(raw, `"correct":true`) {
			t.Fatalf("PV-03 saved ten-times-100 answer failed: %s", raw)
		}
		for seed := 241; seed <= 252; seed++ {
			q := decisionPractice(t, hPV3, whoSaved2, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&focus=place_contrast&seed=%d", seed))[0]
			exp := anchorAnswerFor(t, hPV3, whoSaved2.ID, "arith.place.thousands", q)
			if generator.QuestionStem(q) == generator.QuestionStem(q6268) {
				t.Fatalf("PV-03 saved-pending follow-up repeated missed 6,268: %q", q)
			}
			if !isRatioDist(q, exp, 100) {
				t.Fatalf("PV-03 saved ten-times-value 100 silently satisfied ratio-100 miss: q=%q exp=%q", q, exp)
			}
		}

		// D2. Streak-1 saved-unrelated boundary (both KP 2 and KP 1):
		// When a learner already has 1 success, misses a different role in Review,
		// then returns and answers their saved unrelated pending item right,
		// POST /api/study/answer emits practice_recovery_focus so Learn holds completion
		// until a fresh matching item (excluding the missed prompt) is solved.
		// Control: if the saved pending item already matches the missed demand,
		// practice_recovery_focus is NOT emitted.
		for _, tc := range []struct {
			name         string
			concept      string
			kp           int
			firstQ       string
			firstExp     string
			missedQ      string
			missedExp    string
			missedAns    string
			pendingQ     string
			pendingExp   string
			wantRecovery string
		}{
			{
				name:         "kp2_unrelated_pending_holds_for_ratio_10",
				concept:      "arith.place.thousands",
				kp:           2,
				firstQ:       "In 3,984, what is the value of a digit 8 that is 10 times as great as the 8 shown here? (enter a number)",
				firstExp:     "800",
				missedQ:      "Compare the two 8s in 4,881. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
				missedExp:    "10",
				missedAns:    "100",
				pendingQ:     "Compare the two 3s in 9,323. How many times as great is the value of the 3 on the left as the value of the 3 on the right? (enter a number)",
				pendingExp:   "100",
				wantRecovery: "place_thousands_ratio_10",
			},
			{
				name:         "kp2_exact_overlap_holds_for_fresh_ratio_10",
				concept:      "arith.place.thousands",
				kp:           2,
				firstQ:       "In 3,984, what is the value of a digit 8 that is 10 times as great as the 8 shown here? (enter a number)",
				firstExp:     "800",
				missedQ:      "Compare the two 8s in 4,881. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
				missedExp:    "10",
				missedAns:    "100",
				pendingQ:     "Compare the two 8s in 4,881. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
				pendingExp:   "10",
				wantRecovery: "place_thousands_ratio_10",
			},
			{
				name:         "kp2_matching_pending_control_clears",
				concept:      "arith.place.thousands",
				kp:           2,
				firstQ:       "In 3,984, what is the value of a digit 8 that is 10 times as great as the 8 shown here? (enter a number)",
				firstExp:     "800",
				missedQ:      "Compare the two 8s in 4,881. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)",
				missedExp:    "10",
				missedAns:    "100",
				pendingQ:     "Compare the two 4s in 1,443. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)",
				pendingExp:   "10",
				wantRecovery: "",
			},
			{
				name:         "kp1_unrelated_pending_holds_for_tens",
				concept:      "arith.place.thousands",
				kp:           1,
				firstQ:       "In the number 4,125, what is the value of the digit 5?",
				firstExp:     "5",
				missedQ:      "In the number 1,297, what is the value of the digit 9?",
				missedExp:    "90",
				missedAns:    "9",
				pendingQ:     "In the number 6,853, what is the value of the digit 6?",
				pendingExp:   "6000",
				wantRecovery: "place_thousands_tens",
			},
			{
				name:         "kp1_matching_pending_control_clears",
				concept:      "arith.place.thousands",
				kp:           1,
				firstQ:       "In the number 4,125, what is the value of the digit 5?",
				firstExp:     "5",
				missedQ:      "In the number 1,297, what is the value of the digit 9?",
				missedExp:    "90",
				missedAns:    "9",
				pendingQ:     "In the number 6,842, what is the value of the digit 4?",
				pendingExp:   "40",
				wantRecovery: "",
			},
			{
				name:         "pv04_tens_exact_overlap_holds_for_fresh_ones",
				concept:      "arith.place.tens",
				kp:           1,
				firstQ:       "In the number 79, what is the value of the digit 7? (enter a number)",
				firstExp:     "70",
				missedQ:      "In the number 95, what is the value of the digit 5? (enter a number)",
				missedExp:    "5",
				missedAns:    "50",
				pendingQ:     "In the number 95, what is the value of the digit 5? (enter a number)",
				pendingExp:   "5",
				wantRecovery: "place_tens_other",
			},
			{
				name:         "pv04_tens_different_stem_control_clears",
				concept:      "arith.place.tens",
				kp:           1,
				firstQ:       "In the number 79, what is the value of the digit 7? (enter a number)",
				firstExp:     "70",
				missedQ:      "In the number 16, what is the value of the digit 1? (enter a number)",
				missedExp:    "10",
				missedAns:    "1",
				pendingQ:     "In the number 94, what is the value of the digit 9? (enter a number)",
				pendingExp:   "90",
				wantRecovery: "",
			},
			{
				name:         "pv04_tens_same_value_different_number_clears",
				concept:      "arith.place.tens",
				kp:           1,
				firstQ:       "In the number 79, what is the value of the digit 7? (enter a number)",
				firstExp:     "70",
				missedQ:      "In the number 95, what is the value of the digit 5? (enter a number)",
				missedExp:    "5",
				missedAns:    "50",
				pendingQ:     "In the number 85, what is the value of the digit 5? (enter a number)",
				pendingExp:   "5",
				wantRecovery: "",
			},
		} {
			hB, _ := durableFixture(t, true)
			whoB := decisionLearner(t, hB, tc.concept)
			sessB, err := hB.db.CreateSession(whoB.ID)
			if err != nil {
				t.Fatal(err)
			}
			// Prior streak-1 practice success.
			if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessB.ID, StudentID: whoB.ID, ConceptID: tc.concept, Source: "practice",
				Question: tc.firstQ, Answer: tc.firstExp, Expected: tc.firstExp, Correct: true, Timestamp: time.Now().UTC().Add(-4 * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			// Intervening Review miss while pendingQ is saved in Learn.
			if _, err := hB.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessB.ID, StudentID: whoB.ID, ConceptID: tc.concept, Source: "review",
				Question: tc.missedQ, Answer: tc.missedAns, Expected: tc.missedExp, Correct: false, Timestamp: time.Now().UTC().Add(-2 * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			hB.app.eng.SetStudyAnchorBatch(whoB.ID, tc.concept, map[string]engine.Anchor{
				tc.pendingQ: {Answer: tc.pendingExp, Explanation: "Checked.", Difficulty: &d},
			})
			subBody, _ := json.Marshal(map[string]any{
				"concept_id": tc.concept, "question": tc.pendingQ, "answer": tc.pendingExp,
				"elapsed": 4, "submission_id": "pv03-d2-" + tc.name,
			})
			subRaw := familyRequest(t, hB, whoB, http.MethodPost, "/api/study/answer", string(subBody), http.StatusOK)
			var subResp struct {
				Correct               bool   `json:"correct"`
				PracticeRecoveryFocus string `json:"practice_recovery_focus"`
			}
			if err := json.Unmarshal([]byte(subRaw), &subResp); err != nil {
				t.Fatalf("PV-03 %s decode answer: %v", tc.name, err)
			}
			if !subResp.Correct || subResp.PracticeRecoveryFocus != tc.wantRecovery {
				t.Fatalf("PV-03 %s got correct=%v recovery=%q, want true / %q (raw=%s)", tc.name, subResp.Correct, subResp.PracticeRecoveryFocus, tc.wantRecovery, subRaw)
			}
			// Idempotent replay must preserve the exact same recovery focus.
			replayRaw := familyRequest(t, hB, whoB, http.MethodPost, "/api/study/answer", string(subBody), http.StatusOK)
			var replayResp struct {
				PracticeRecoveryFocus string `json:"practice_recovery_focus"`
			}
			if err := json.Unmarshal([]byte(replayRaw), &replayResp); err != nil || replayResp.PracticeRecoveryFocus != tc.wantRecovery {
				t.Fatalf("PV-03 %s replay recovery=%q, want %q", tc.name, replayResp.PracticeRecoveryFocus, tc.wantRecovery)
			}
			if tc.wantRecovery != "" {
				// Fetching the requested recovery role must exclude the missed Review stem and match the role.
				recQ := decisionPractice(t, hB, whoB, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=%d&focus=%s&seed=311", tc.concept, tc.kp, tc.wantRecovery))[0]
				recExp := anchorAnswerFor(t, hB, whoB.ID, tc.concept, recQ)
				if generator.QuestionStem(recQ) == generator.QuestionStem(tc.missedQ) {
					t.Fatalf("PV-03 %s recovery fetch repeated missed Review stem: %q", tc.name, recQ)
				}
				// Answering that fresh recovery item right clears practice_recovery_focus.
				finBody, _ := json.Marshal(map[string]any{
					"concept_id": tc.concept, "question": recQ, "answer": recExp,
					"elapsed": 4, "submission_id": "pv03-d2-fin-" + tc.name,
				})
				finRaw := familyRequest(t, hB, whoB, http.MethodPost, "/api/study/answer", string(finBody), http.StatusOK)
				var finResp struct {
					Correct               bool   `json:"correct"`
					PracticeRecoveryFocus string `json:"practice_recovery_focus"`
				}
				if err := json.Unmarshal([]byte(finRaw), &finResp); err != nil || !finResp.Correct || finResp.PracticeRecoveryFocus != "" {
					t.Fatalf("PV-03 %s final recovery did not clear: %+v", tc.name, finResp)
				}
			}
		}

		// E. Flag-off parity: with Grade 4 disabled, assessment history does not force KP 2 ratio recovery.
		hOff3, _ := durableFixture(t, true)
		hOff3.app.grade4 = false
		whoOff3 := decisionLearner(t, hOff3, "arith.place.thousands")
		sessOff3, err := hOff3.db.CreateSession(whoOff3.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hOff3.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sessOff3.ID, StudentID: whoOff3.ID, ConceptID: "arith.place.thousands", Source: "review",
			Question: q6268, Answer: "10", Expected: "100", Correct: false, Timestamp: time.Now().UTC().Add(-2 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
		sawNon100Off := false
		for seed := 501; seed <= 515; seed++ {
			q := decisionPractice(t, hOff3, whoOff3, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=1&kp_ordinal=2&seed=%d", seed))[0]
			if !isRatioDist(q, anchorAnswerFor(t, hOff3, whoOff3.ID, "arith.place.thousands", q), 100) {
				sawNon100Off = true
				break
			}
		}
		if !sawNon100Off {
			t.Fatal("PV-03 leaked Grade 4 KP 2 ratio recovery into flag-off practice")
		}
	})

	// 2. Division concept KP 1 (sharing) and KP 2 (grouping): pair unit and
	// calculation in both orders, vary quotient after miss or hit, keep choice
	// letters varied.
	hDiv, _ := durableFixture(t, true)
	for _, tc := range []struct {
		name     string
		kp       int
		unitRole string
		unitQ    string
		calcQ    string
		calcExp  string
	}{
		{
			"sharing", 1, "div_sharing_unit",
			"We have 12 lights shared equally among 6 rows. What does 12 ÷ 6 = 2 count?",
			"We have 12 lights shared equally among 6 rows. How many lights are in each row?", "2",
		},
		{
			"grouping", 2, "div_grouping_unit",
			"We have 12 lights. We put 6 lights in each row. What does 12 ÷ 6 = 2 count?",
			"We have 12 lights. We put 6 lights in each row. How many rows do we need?", "2",
		},
	} {
		t.Run("div_"+tc.name, func(t *testing.T) {
			// Unit first -> calc second with quotient != 2.
			whoU := decisionLearner(t, hDiv, "arith.div.concept")
			sessU, err := hDiv.db.CreateSession(whoU.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hDiv.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessU.ID, StudentID: whoU.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.unitQ, Answer: "A", Expected: "A", Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 401; seed < 417; seed++ {
				q := decisionPractice(t, hDiv, whoU, fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=1&kp_ordinal=%d&focus=div_contrast&seed=%d", tc.kp, seed))[0]
				if strings.Contains(q, "What does ") {
					t.Fatalf("div %s after unit success must serve calculation, got %q", tc.name, q)
				}
				if g4DivConceptQuotient(q) == "2" {
					t.Fatalf("div %s calc contrast repeated quotient 2: %q", tc.name, q)
				}
			}
			// Calc first -> unit second with quotient != 2 and varied choice letters.
			whoC := decisionLearner(t, hDiv, "arith.div.concept")
			sessC, err := hDiv.db.CreateSession(whoC.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hDiv.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessC.ID, StudentID: whoC.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.calcQ, Answer: tc.calcExp, Expected: tc.calcExp, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			unitAnswers := map[string]bool{}
			for seed := 421; seed < 445; seed++ {
				q := decisionPractice(t, hDiv, whoC, fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=1&kp_ordinal=%d&focus=div_contrast&seed=%d", tc.kp, seed))[0]
				if !strings.Contains(q, "What does ") {
					t.Fatalf("div %s after calc success must serve unit prompt, got %q", tc.name, q)
				}
				if g4DivConceptQuotient(q) == "2" {
					t.Fatalf("div %s unit contrast repeated quotient 2: %q", tc.name, q)
				}
				exp := anchorAnswerFor(t, hDiv, whoC.ID, "arith.div.concept", q)
				for letter, opt := range generator.ChoiceOptions(q) {
					if opt == exp {
						unitAnswers[letter] = true
					}
				}
			}
			if len(unitAnswers) < 2 {
				t.Fatalf("div %s unit choices collapsed to one letter: %v", tc.name, unitAnswers)
			}
			// Genuine miss on unit with quotient 2 -> fresh unit retry with quotient != 2.
			whoMiss := decisionLearner(t, hDiv, "arith.div.concept")
			sessM, err := hDiv.db.CreateSession(whoMiss.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hDiv.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessM.ID, StudentID: whoMiss.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.unitQ, Answer: "B", Expected: "A", Correct: false, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 451; seed < 467; seed++ {
				q := decisionPractice(t, hDiv, whoMiss, fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=1&kp_ordinal=%d&focus=%s&seed=%d", tc.kp, tc.unitRole, seed))[0]
				if !strings.Contains(q, "What does ") || g4DivConceptQuotient(q) == "2" {
					t.Fatalf("div %s unit miss retry must stay unit with fresh quotient != 2, got %q", tc.name, q)
				}
			}
		})
	}

	// 2b. G23a: an earlier printed unit equation (e.g. 6 ÷ 2 = 3 in sharing or
	// 48 ÷ 6 = 8 in grouping) must never return as the numeric calculation after
	// an intervening unit correction, both with client exclusions and after reload
	// without client exclusions, while allowing a different pair with the same quotient.
	hDivG23, rebootDiv := durableFixture(t, true)
	for _, tc := range []struct {
		name      string
		kp        int
		missedQ   string
		retryQ    string
		forbidKey string
		sameQ     string
	}{
		{
			"sharing", 1,
			"We have 6 lights shared equally among 2 rows. What does 6 ÷ 2 = 3 count?",
			"We have 16 lights shared equally among 8 rows. What does 16 ÷ 8 = 2 count?",
			"div:6/2", "3",
		},
		{
			"grouping", 2,
			"We have 48 lights. We put 6 lights in each row. What does 48 ÷ 6 = 8 count?",
			"We have 12 lights. We put 3 lights in each row. What does 12 ÷ 3 = 4 count?",
			"div:48/6", "8",
		},
	} {
		t.Run("g23a_"+tc.name, func(t *testing.T) {
			who := decisionLearner(t, hDivG23, "arith.div.concept")
			sess, err := hDivG23.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.missedQ, Answer: "B", Expected: "A", Correct: false, Timestamp: now.Add(-2 * time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.retryQ, Answer: "A", Expected: "A", Correct: true, Timestamp: now.Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			if tc.name == "grouping" {
				hDivG23 = rebootDiv()
			}
			sawDifferentPairSameQuotient := false
			for _, withExclude := range []bool{true, false} {
				for seed := 900; seed < 960; seed++ {
					path := fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=1&kp_ordinal=%d&focus=div_contrast&seed=%d", tc.kp, seed)
					if withExclude {
						path += "&exclude=" + url.QueryEscape(tc.missedQ) + "&exclude=" + url.QueryEscape(tc.retryQ)
					}
					q := decisionPractice(t, hDivG23, who, path)[0]
					if strings.Contains(q, "What does ") {
						t.Fatalf("g23a %s expected numeric calculation after unit retry, got %q", tc.name, q)
					}
					ck := g4PracticeCalcKey("arith.div.concept", q)
					if ck == tc.forbidKey {
						t.Fatalf("g23a %s repeated earlier printed unit fact %s (withExclude=%v): %q", tc.name, tc.forbidKey, withExclude, q)
					}
					if g4DivConceptQuotient(q) == tc.sameQ && ck != tc.forbidKey {
						sawDifferentPairSameQuotient = true
					}
				}
			}
			if !sawDifferentPairSameQuotient {
				t.Fatalf("g23a %s over-blocked distinct pairs that share quotient %s", tc.name, tc.sameQ)
			}
		})
	}

	// 2c. G23a across sections (sharing -> grouping): a fact printed on a Section 1
	// sharing card (e.g. 6 ÷ 2 = 3) must never return as a Section 2 grouping
	// numeric calculation (with or without client exclusions), while allowing
	// different pairs with quotient 3 AND preserving genuine grouping unit contrasts.
	t.Run("g23a_cross_section_sharing_to_grouping", func(t *testing.T) {
		who := decisionLearner(t, hDivG23, "arith.div.concept")
		sess, err := hDivG23.db.CreateSession(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		sharingUnit := "We have 6 lights shared equally among 2 rows. What does 6 ÷ 2 = 3 count?"
		sharingCalc := "We have 20 lights shared equally among 4 rows. How many lights are in each row?"
		now := time.Now()
		if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
			Question: sharingUnit, Answer: "A", Expected: "A", Correct: true, Timestamp: now.Add(-2 * time.Second),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
			Question: sharingCalc, Answer: "5", Expected: "5", Correct: true, Timestamp: now.Add(-time.Second),
		}); err != nil {
			t.Fatal(err)
		}
		divPair := func(q string) string {
			m := g4DivNumPairRe.FindStringSubmatch(generator.QuestionStem(q))
			if m == nil {
				return ""
			}
			return m[1] + "/" + m[2]
		}
		for _, withExclude := range []bool{true, false} {
			sawDiffPairSameQuotient := false
			sawUnitContrast := false
			for seed := 1100; seed < 1220; seed++ {
				path := fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=3&kp_ordinal=2&seed=%d", seed)
				if withExclude {
					path += "&exclude=" + url.QueryEscape(sharingUnit) + "&exclude=" + url.QueryEscape(sharingCalc)
				}
				qs := decisionPractice(t, hDivG23, who, path)
				for _, q := range qs {
					pair := divPair(q)
					isUnit := strings.Contains(q, "What does ")
					if !isUnit && (pair == "6/2" || pair == "20/4") {
						t.Fatalf("g23a cross-section grouping numeric repeated Section 1 fact %s (withExclude=%v): %q", pair, withExclude, q)
					}
					if !isUnit && g4DivConceptQuotient(q) == "3" && pair != "6/2" {
						sawDiffPairSameQuotient = true
					}
					if isUnit && (pair == "6/2" || pair == "20/4") {
						sawUnitContrast = true
					}
				}
			}
			if !sawDiffPairSameQuotient {
				t.Fatalf("g23a cross-section (withExclude=%v) over-blocked distinct grouping pairs sharing quotient 3", withExclude)
			}
			if !sawUnitContrast {
				t.Fatalf("g23a cross-section (withExclude=%v) over-blocked genuine grouping unit contrast for 6/2 or 20/4", withExclude)
			}
		}
	})

	// 2d. G23a across a local day boundary: when the earlier unit miss happened on a
	// previous day (outside recentPracticeStems) and stays rendered on the page as a
	// restored correction, passing it in exclude must block the same total/divisor on
	// the numeric contrast while preserving distinct pairs with the same quotient.
	for _, tc := range []struct {
		name    string
		kp      int
		missedQ string
		retryQ  string
		forbid  string
		sameQ   string
	}{
		{
			"grouping", 2,
			"We have 10 lights. We put 2 lights in each row. What does 10 ÷ 2 = 5 count?",
			"We have 32 lights. We put 4 lights in each row. What does 32 ÷ 4 = 8 count?",
			"10/2", "5",
		},
		{
			"sharing", 1,
			"We have 14 lights shared equally among 7 rows. What does 14 ÷ 7 = 2 count?",
			"We have 30 lights shared equally among 5 rows. What does 30 ÷ 5 = 6 count?",
			"14/7", "2",
		},
	} {
		t.Run("g23a_prior_day_restored_"+tc.name, func(t *testing.T) {
			who := decisionLearner(t, hDivG23, "arith.div.concept")
			sess, err := hDivG23.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			// First miss occurred yesterday (outside today's recentPracticeStems window).
			if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.missedQ, Answer: "B", Expected: "A", Correct: false, Timestamp: now.Add(-24 * time.Hour),
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := hDivG23.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.div.concept", Source: "practice",
				Question: tc.retryQ, Answer: "A", Expected: "A", Correct: true, Timestamp: now.Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			divPair := func(q string) string {
				m := g4DivNumPairRe.FindStringSubmatch(generator.QuestionStem(q))
				if m == nil {
					return ""
				}
				return m[1] + "/" + m[2]
			}
			sawDiffPairSameQuotient := false
			for seed := 1250; seed < 1370; seed++ {
				path := fmt.Sprintf("/api/lessons/arith.div.concept/practice?count=1&kp_ordinal=%d&focus=div_contrast&seed=%d&exclude=%s&exclude=%s",
					tc.kp, seed, url.QueryEscape(tc.missedQ), url.QueryEscape(tc.retryQ))
				q := decisionPractice(t, hDivG23, who, path)[0]
				if strings.Contains(q, "What does ") {
					t.Fatalf("g23a prior-day %s expected numeric calc, got %q", tc.name, q)
				}
				pair := divPair(q)
				if pair == tc.forbid {
					t.Fatalf("g23a prior-day %s repeated restored correction fact %s: %q", tc.name, tc.forbid, q)
				}
				if g4DivConceptQuotient(q) == tc.sameQ && pair != tc.forbid {
					sawDiffPairSameQuotient = true
				}
			}
			if !sawDiffPairSameQuotient {
				t.Fatalf("g23a prior-day %s over-blocked distinct pairs with quotient %s", tc.name, tc.sameQ)
			}
		})
	}

	// 2e. DIV-01: real HTTP submission of the lesson's own full unit phrases
	// ("rows of lights" on grouping, "lights in each row" on sharing) scores once
	// per item with zero spurious break and reconciles in SQLite and parent evidence,
	// while opposite units fail and a genuine four-miss run still triggers cooldown.
	t.Run("div01_full_unit_submission_and_parent_evidence", func(t *testing.T) {
		hDiv01, _ := durableFixture(t, true)
		ownerTok, owner, err := hDiv01.app.auth.Signup("Parent", "div01owner", "Synthetic-Only-947!")
		if err != nil {
			t.Fatal(err)
		}
		if err := hDiv01.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
			t.Fatal(err)
		}
		ownerID := restartIdentity{ID: owner.ID, Token: ownerTok}

		whoGood := decisionLearner(t, hDiv01, "arith.div.concept")
		goodItems := []struct {
			q, exp, ans string
		}{
			{"We have 15 lights. We put 3 lights in each row. How many rows do we need?", "5", "5 rows of lights"},
			{"We have 30 lights. We put 5 lights in each row. How many rows do we need?", "6", "6 rows of lights"},
			{"We have 24 lights. We put 8 lights in each row. How many rows do we need?", "3", "3 rows of lights"},
			{"We have 42 lights. We put 7 lights in each row. How many rows do we need?", "6", "6 rows of lights"},
			{"We have 20 lights shared equally among 5 rows. How many lights are in each row?", "4", "4 lights in each row"},
		}
		anchors := make(map[string]engine.Anchor, len(goodItems))
		for _, it := range goodItems {
			d := 0.5
			anchors[it.q] = engine.Anchor{Answer: it.exp, Explanation: it.exp, Difficulty: &d}
		}
		hDiv01.app.eng.SetStudyAnchorBatch(whoGood.ID, "arith.div.concept", anchors)
		for idx, it := range goodItems {
			body, _ := json.Marshal(map[string]any{
				"concept_id": "arith.div.concept", "question": it.q, "answer": it.ans,
				"elapsed": 4, "submission_id": fmt.Sprintf("div01-good-%d", idx),
			})
			raw := familyRequest(t, hDiv01, whoGood, http.MethodPost, "/api/study/answer", string(body), http.StatusOK)
			var resp struct {
				Correct        bool `json:"correct"`
				CooldownActive bool `json:"cooldown_active"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatalf("decode study answer: %v (%s)", err, raw)
			}
			if !resp.Correct || resp.CooldownActive {
				t.Fatalf("DIV-01 full phrase %q failed or cooled down: %s", it.ans, raw)
			}
		}
		readyRaw := familyRequest(t, hDiv01, whoGood, http.MethodGet, "/api/lessons/arith.div.concept/readiness", "", http.StatusOK)
		var readyResp struct {
			CooldownActive bool `json:"cooldown_active"`
		}
		if err := json.Unmarshal([]byte(readyRaw), &readyResp); err != nil {
			t.Fatalf("decode readiness: %v (%s)", err, readyRaw)
		}
		if readyResp.CooldownActive {
			t.Fatalf("DIV-01 valid phrases triggered cooldown: %s", readyRaw)
		}
		evReq, _ := json.Marshal(map[string]any{"student_id": whoGood.ID})
		evRaw := familyRequest(t, hDiv01, ownerID, http.MethodPost, "/api/admin/lantern/evidence", string(evReq), http.StatusOK)
		var ev struct {
			Topics []struct {
				ConceptID       string `json:"concept_id"`
				Practice        int    `json:"practice"`
				PracticeCorrect int    `json:"practice_correct"`
				Independent     int    `json:"independent"`
			} `json:"topics"`
		}
		if err := json.Unmarshal([]byte(evRaw), &ev); err != nil {
			t.Fatalf("decode parent evidence: %v (%s)", err, evRaw)
		}
		foundTopic := false
		for _, tp := range ev.Topics {
			if tp.ConceptID == "arith.div.concept" {
				foundTopic = true
				if tp.Practice != 5 || tp.PracticeCorrect != 5 || tp.Independent != 0 {
					t.Fatalf("DIV-01 parent evidence mismatch: %+v", tp)
				}
			}
		}
		if !foundTopic {
			t.Fatalf("DIV-01 arith.div.concept missing from parent evidence: %s", evRaw)
		}

		// Opposite units fail and 4 genuine misses still trigger cooldown.
		whoBad := decisionLearner(t, hDiv01, "arith.div.concept")
		badItems := []struct {
			q, exp, ans string
		}{
			{"We have 20 lights. We put 5 lights in each row. How many rows do we need?", "4", "4 lights in each row"},
			{"We have 20 lights shared equally among 5 rows. How many lights are in each row?", "4", "4 rows of lights"},
			{"We have 15 lights. We put 3 lights in each row. How many rows do we need?", "5", "6 rows of lights"},
			{"We have 30 lights. We put 5 lights in each row. How many rows do we need?", "6", "7 rows of lights"},
		}
		badAnchors := make(map[string]engine.Anchor, len(badItems))
		for _, it := range badItems {
			d := 0.5
			badAnchors[it.q] = engine.Anchor{Answer: it.exp, Explanation: it.exp, Difficulty: &d}
		}
		hDiv01.app.eng.SetStudyAnchorBatch(whoBad.ID, "arith.div.concept", badAnchors)
		var lastCooldown bool
		for idx, it := range badItems {
			body, _ := json.Marshal(map[string]any{
				"concept_id": "arith.div.concept", "question": it.q, "answer": it.ans,
				"elapsed": 4, "submission_id": fmt.Sprintf("div01-bad-%d", idx),
			})
			raw := familyRequest(t, hDiv01, whoBad, http.MethodPost, "/api/study/answer", string(body), http.StatusOK)
			var resp struct {
				Correct        bool `json:"correct"`
				CooldownActive bool `json:"cooldown_active"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatalf("decode bad answer: %v (%s)", err, raw)
			}
			if resp.Correct {
				t.Fatalf("DIV-01 control %q wrongly passed: %s", it.ans, raw)
			}
			lastCooldown = resp.CooldownActive
		}
		if !lastCooldown {
			t.Fatal("DIV-01 four genuine misses failed to trigger protective cooldown")
		}
	})

	// 3. Regrouping KP 1 (carry, triple, borrow): require regrouping after a
	// no-trade success, keep ordinary mix after a trade success and prefer a
	// single-trade opening carry at low difficulty while retaining two-trade sums.
	hReg, _ := durableFixture(t, true)
	for _, tc := range []struct {
		topic      string
		noTradeQ   string
		noTradeExp string
		tradeQ     string
		tradeExp   string
	}{
		{"arith.add.carry", `\(24 + 31 = ?\)`, "55", `\(28 + 15 = ?\)`, "43"},
		{"arith.add.triple", `\(123 + 234 = ?\)`, "357", `\(248 + 175 = ?\)`, "423"},
		{"arith.sub.borrow", `\(58 - 23 = ?\)`, "35", `\(52 - 27 = ?\)`, "25"},
	} {
		t.Run("regroup_"+tc.topic, func(t *testing.T) {
			whoNT := decisionLearner(t, hReg, tc.topic)
			sessNT, err := hReg.db.CreateSession(whoNT.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hReg.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessNT.ID, StudentID: whoNT.ID, ConceptID: tc.topic, Source: "practice",
				Question: tc.noTradeQ, Answer: tc.noTradeExp, Expected: tc.noTradeExp, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			for seed := 501; seed < 517; seed++ {
				q := decisionPractice(t, hReg, whoNT, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=regroup_contrast&seed=%d", tc.topic, seed))[0]
				if !g4QuestionNeedsRegroup(tc.topic, q) {
					t.Fatalf("%s after no-trade success must serve a trade item, got %q", tc.topic, q)
				}
			}
			// Negative control: after a trade success, regroup_contrast stays open
			// to ordinary mixed practice rather than forcing regrouping again.
			whoTrade := decisionLearner(t, hReg, tc.topic)
			sessTrade, err := hReg.db.CreateSession(whoTrade.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hReg.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessTrade.ID, StudentID: whoTrade.ID, ConceptID: tc.topic, Source: "practice",
				Question: tc.tradeQ, Answer: tc.tradeExp, Expected: tc.tradeExp, Correct: true, Timestamp: time.Now().Add(-time.Second),
			}); err != nil {
				t.Fatal(err)
			}
			if got := hReg.app.regroupPracticeFollowUp(whoTrade.ID, tc.topic, 1); got != "" {
				t.Fatalf("%s after trade success must not force regrouping, got follow-up %q", tc.topic, got)
			}
			sawNoTradeAfterTrade := false
			for seed := 601; seed < 681; seed++ {
				q := decisionPractice(t, hReg, whoTrade, fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=regroup_contrast&seed=%d", tc.topic, seed))[0]
				if !g4QuestionNeedsRegroup(tc.topic, q) {
					sawNoTradeAfterTrade = true
					break
				}
			}
			if !sawNoTradeAfterTrade {
				t.Fatalf("%s after trade success unexpectedly suppressed ordinary no-trade items", tc.topic)
			}
			// Opening carry preference at low difficulty vs two-trade reachability at higher difficulty.
			if tc.topic == "arith.add.carry" {
				sawTwoTradeHigh := false
				for seed := 531; seed < 571; seed++ {
					qLow := decisionPractice(t, hReg, whoNT, fmt.Sprintf("/api/lessons/arith.add.carry/practice?count=1&kp_ordinal=1&difficulty=0.35&focus=regroup&seed=%d", seed))[0]
					expLow, _ := strconv.Atoi(anchorAnswerFor(t, hReg, whoNT.ID, "arith.add.carry", qLow))
					if expLow >= 100 {
						t.Fatalf("low-difficulty opening carry should prefer single-trade (<100), got %q = %d", qLow, expLow)
					}
					qHigh := decisionPractice(t, hReg, whoNT, fmt.Sprintf("/api/lessons/arith.add.carry/practice?count=1&kp_ordinal=1&difficulty=0.6&focus=regroup&seed=%d", seed))[0]
					if expHigh, _ := strconv.Atoi(anchorAnswerFor(t, hReg, whoNT.ID, "arith.add.carry", qHigh)); expHigh >= 100 {
						sawTwoTradeHigh = true
					}
				}
				if !sawTwoTradeHigh {
					t.Fatal("two-trade carrying (>=100) disappeared at higher difficulty")
				}
			}
		})
	}
}

// Every practice role must have its own learner-visible task control.
// Do not pass an empty, duplicated or silently reduced set.
func TestGrade4PracticeDecisionRecoverySentinel(t *testing.T) {
	t.Run("angle-pair", checkAnglePair)
	t.Run("trade-count", checkTradeContrast)
	t.Run("short-round-coverage", checkShortRoundCoverage)
	t.Run("course-wide-assessment-recovery", checkCourseWideAssessmentRecovery)
	t.Run("shortcut-sequence-contrasts", checkShortcutSequenceContrasts)
	cases := append(append([]practiceDecisionCase{}, arithmeticDecisions...), measurementDecisions...)
	if len(cases) != 83 || len(g4Decisions) != len(cases) {
		t.Fatalf("decision coverage: %d cases for %d active roles", len(cases), len(g4Decisions))
	}
	seen := make(map[string]bool)
	for _, tc := range cases {
		if seen[tc.role] || !g4DecisionApplies(tc.role, tc.topic, tc.section) || tc.promptPattern == "" {
			t.Fatalf("duplicate, unscoped or missing decision control for %+v", tc)
		}
		seen[tc.role] = true
	}
	verifyPracticeDecisions(t, cases)
}

// Exercise the same practice endpoint, durable key, submit, replay and
// bookmark as Learn. Each fresh learner supplies just one practice miss.
func verifyPracticeDecisions(t *testing.T, cases []practiceDecisionCase) {
	for i, tc := range cases {
		t.Run(tc.role, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who := decisionLearner(t, h, tc.topic)
			path := fmt.Sprintf("/api/lessons/%s/practice?count=3&kp_ordinal=%d&difficulty=0.4&seed=%d&focus=%s", tc.topic, tc.section, 70691+i, tc.role)
			qs := decisionPractice(t, h, who, path)
			if tc.role == "exact_fit" {
				// A stale focus can only fill in a missing ordinal. It must
				// never displace an explicit request to count full groups.
				full := strings.Replace(path, "kp_ordinal=2", "kp_ordinal=1", 1)
				for _, stem := range decisionPractice(t, h, who, full) {
					if !strings.Contains(stem, " full ") {
						t.Fatalf("exact-fit focus overrode section 1: %q", stem)
					}
				}
			}
			if len(qs) < 2 {
				t.Fatalf("insufficient variation for %s", tc.role)
			}
			if i == 0 {
				h = reboot()
			}
			got := decisionSubmission(t, h, who, tc.topic, qs[0])
			if got != tc.role {
				t.Fatalf("graded role %q, want %q for %q", got, tc.role, qs[0])
			}
			save := func(kp, seq int) string {
				b, _ := json.Marshal(map[string]any{"concept_id": tc.topic, "kp_index": kp, "consecutive": 0, "answered": 1, "correct": 0, "section_misses": 1, "retry_focus": got, "client_seq": seq})
				if !strings.Contains(familyRequest(t, h, who, http.MethodPost, "/api/study/lesson-state", string(b), 200), `"saved":true`) {
					t.Fatal("could not persist decision bookmark")
				}
				if i == 0 && seq == 2 {
					h = reboot()
				}
				state := familyRequest(t, h, who, http.MethodGet, "/api/study/lesson-state?concept="+tc.topic, "", 200)
				var book struct {
					State struct {
						Focus string `json:"retry_focus"`
					}
				}
				if err := json.Unmarshal([]byte(state), &book); err != nil {
					t.Fatal(err)
				}
				return book.State.Focus
			}
			if tc.section > 1 && save(0, 1) != "" {
				t.Fatal("focus crossed sections")
			}
			if saved := save(tc.section-1, 2); saved != tc.role {
				t.Fatalf("lost saved decision %s", tc.role)
			}
			// Revisit the same pool with and without local history.
			again := decisionPractice(t, h, who, path)
			excluded := decisionPractice(t, h, who, path+"&exclude="+url.QueryEscape(qs[0]))
			re := regexp.MustCompile(tc.promptPattern)
			for _, batch := range [][]string{qs, again, excluded} {
				for _, q := range batch {
					stem := generator.QuestionStem(q)
					if !re.MatchString(stem) {
						t.Fatalf("served wrong decision %q: %q", tc.role, stem)
					}
					if tc.role == "whole_size" && (strings.Contains(stem, "not given") || strings.Contains(stem, "unknown")) {
						t.Fatalf("replaced a calculation with an unknown-whole question: %s", stem)
					}
					if tc.role == "large_mult" && strings.Contains(stem, "That is ") {
						t.Fatal("asked for the smaller amount")
					}
					if tc.role == "mult_tables_upper" || tc.role == "mult_tables_lower" {
						a, b, ok := g4ParseMultTablesFactors(stem, nil)
						isUpper := ok && min(a, b) >= 6 && max(a, b) >= 7
						if !ok || isUpper != (tc.role == "mult_tables_upper") {
							t.Fatalf("role %s served wrong factor tier: %q", tc.role, stem)
						}
					}
					checkPackingDecision(t, tc.role, stem)
				}
			}
			for _, q := range append(again, excluded...) {
				if generator.QuestionStem(q) == generator.QuestionStem(qs[0]) {
					t.Fatalf("repeated the corrected question %q", q)
				}
			}
		})
	}
}

func checkCourseWideAssessmentRecovery(t *testing.T) {
	submitStudy := func(t *testing.T, h *restartHost, who restartIdentity, topic, q, ans, subID string) string {
		t.Helper()
		d := 0.5
		h.app.eng.SetStudyAnchorBatch(who.ID, topic, map[string]engine.Anchor{
			q: {Answer: ans, Explanation: ans, Difficulty: &d},
		})
		body, _ := json.Marshal(map[string]any{
			"concept_id": topic, "question": q, "answer": ans,
			"elapsed": 5, "submission_id": subID,
		})
		raw := familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(body), http.StatusOK)
		var resp struct {
			Correct               bool   `json:"correct"`
			PracticeRecoveryFocus string `json:"practice_recovery_focus"`
		}
		if err := json.Unmarshal([]byte(raw), &resp); err != nil {
			t.Fatalf("decode study answer: %v (%s)", err, raw)
		}
		if !resp.Correct {
			t.Fatalf("expected %s %q = %s right: %s", topic, q, ans, raw)
		}
		return resp.PracticeRecoveryFocus
	}

	// 1. Regrouping topics (carry, triple, borrow, four_digit KP 1) recover fresh regrouping
	// after an assessment miss, reject swapped or no-trade clearance, keep no-trade misses
	// unconstrained and never apply regroup to arith.add.four_digit KP 3 estimation.
	t.Run("regrouping", func(t *testing.T) {
		for _, tc := range []struct {
			topic     string
			missedQ   string
			missedExp string
			sameFactQ string
			sameFactA string
			noTradeQ  string
			noTradeA  string
			freshQ    string
			freshA    string
		}{
			{"arith.add.carry", `\(28 + 15 = ?\)`, "43", `\(15 + 28 = ?\)`, "43", `\(24 + 31 = ?\)`, "55", `\(29 + 14 = ?\)`, "43"},
			{"arith.add.triple", `\(375 + 157 = ?\)`, "532", `\(157 + 375 = ?\)`, "532", `\(123 + 234 = ?\)`, "357", `\(248 + 175 = ?\)`, "423"},
			{"arith.sub.borrow", `\(52 - 27 = ?\)`, "25", `\(52 - 27 = ?\)`, "25", `\(58 - 23 = ?\)`, "35", `\(63 - 28 = ?\)`, "35"},
			{"arith.add.four_digit", `\(4,875 + 2,348 = ?\)`, "7223", `\(2,348 + 4,875 = ?\)`, "7223", `\(1,234 + 2,345 = ?\)`, "3579", `\(3,678 + 2,549 = ?\)`, "6227"},
		} {
			h, reboot := durableFixture(t, true)
			who := decisionLearner(t, h, tc.topic)
			sess, err := h.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sess.ID, StudentID: who.ID, ConceptID: tc.topic,
				Question: tc.missedQ, Answer: "1", Expected: tc.missedExp, Correct: false,
				Source: "review", Timestamp: time.Now().UTC().Add(-time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			missedKey := g4PracticeCalcKey(tc.topic, tc.missedQ)
			for seed := 301; seed <= 308; seed++ {
				qs := decisionPractice(t, h, who, fmt.Sprintf("/api/lessons/%s/practice?count=2&kp_ordinal=1&difficulty=0.2&seed=%d", tc.topic, seed))
				if len(qs) == 0 || !g4QuestionNeedsRegroup(tc.topic, qs[0]) {
					t.Fatalf("%s seed %d did not open with regrouping: %v", tc.topic, seed, qs)
				}
				if missedKey != "" && g4PracticeCalcKey(tc.topic, qs[0]) == missedKey {
					t.Fatalf("%s seed %d repeated disclosed fact %q as %q", tc.topic, seed, tc.missedQ, qs[0])
				}
			}
			if got := submitStudy(t, h, who, tc.topic, tc.noTradeQ, tc.noTradeA, "reg-nt"); got != "regroup" {
				t.Fatalf("%s no-trade %q cleared regroup recovery: got %q", tc.topic, tc.noTradeQ, got)
			}
			if got := submitStudy(t, h, who, tc.topic, tc.sameFactQ, tc.sameFactA, "reg-same"); got != "regroup" {
				t.Fatalf("%s same/swapped fact %q cleared regroup recovery: got %q", tc.topic, tc.sameFactQ, got)
			}
			h = reboot()
			if tc.topic == "arith.add.four_digit" {
				estQs := decisionPractice(t, h, who, "/api/lessons/arith.add.four_digit/practice?count=1&kp_ordinal=3&difficulty=0.4&seed=411")
				if len(estQs) == 0 || !strings.Contains(strings.ToLower(estQs[0]), "round") {
					t.Fatalf("arith.add.four_digit KP 3 estimation disrupted by KP 1 regroup miss: %v", estQs)
				}
			}
			if got := submitStudy(t, h, who, tc.topic, tc.freshQ, tc.freshA, "reg-fresh"); got != "" {
				t.Fatalf("%s fresh regrouping %q failed to clear recovery: got %q", tc.topic, tc.freshQ, got)
			}

			// Negative control: missing a no-trade assessment item must NOT force regroup recovery.
			whoNT := decisionLearner(t, h, tc.topic)
			sessNT, err := h.db.CreateSession(whoNT.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessNT.ID, StudentID: whoNT.ID, ConceptID: tc.topic,
				Question: tc.noTradeQ, Answer: "1", Expected: tc.noTradeA, Correct: false,
				Source: "quiz", Timestamp: time.Now().UTC().Add(-time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			if got := submitStudy(t, h, whoNT, tc.topic, tc.noTradeQ, tc.noTradeA, "reg-ctrl"); got != "" {
				t.Fatalf("%s no-trade miss wrongly triggered practice_recovery_focus=%q", tc.topic, got)
			}
		}
	})

	// 2. Division meanings, remainder interpretation, Group B decimals/fractions and multi-decision stories.
	isFreshDivSharingUnitOpener := func(q, excludedCalcKey string) bool {
		if !strings.Contains(q, "shared equally among") || !strings.Contains(q, "What does ") {
			return false
		}
		key := g4PracticeCalcKey("arith.div.concept", q)
		return key != "" && key != excludedCalcKey
	}
	t.Run("multi_decision_and_group_b", func(t *testing.T) {
		// Deterministic controls for div_sharing_unit opener matching:
		// exact ordered pair 48/6 fails, valid sharing contrast 48/8 passes,
		// wrong meaning (grouping) and numeric-only prompts fail.
		for _, ctrl := range []struct {
			label string
			q     string
			want  bool
		}{
			{"same_48_6_sharing_rejected", "We have 48 lights shared equally among 6 rows. What does 48 ÷ 6 = 8 count?\n\nA) 8 lights per row\n\nB) 8 rows of lights\n\nC) 8 extra lights\n\nD) 8 total lights", false},
			{"valid_48_8_sharing_accepted", "We have 48 lights shared equally among 8 rows. What does 48 ÷ 8 = 6 count?\n\nA) 6 lights per row\n\nB) 6 rows of lights\n\nC) 6 extra lights\n\nD) 6 total lights", true},
			{"wrong_48_8_grouping_rejected", "We have 48 lights. We put 8 lights in each row. What does 48 ÷ 8 = 6 count?\n\nA) 6 rows of lights\n\nB) 6 lights per row\n\nC) 6 extra lights\n\nD) 6 total lights", false},
			{"numeric_sharing_rejected", "We have 40 lights shared equally among 5 rows. How many lights are in each row?", false},
		} {
			if got := isFreshDivSharingUnitOpener(ctrl.q, "div:48/6"); got != ctrl.want {
				t.Fatalf("div_sharing_unit opener control %s: got %v want %v for %q", ctrl.label, got, ctrl.want, ctrl.q)
			}
		}
		for _, tc := range []struct {
			name        string
			topic       string
			kp          int
			wantRole    string
			missedQ     string
			missedExp   string
			wrongRoleQ  string
			wrongRoleA  string
			sameFactQ   string
			sameFactA   string
			freshQ      string
			freshA      string
			openerCheck func(string) bool
		}{
			{
				name:       "div_sharing_unit",
				topic:      "arith.div.concept",
				kp:         1,
				wantRole:   "div_sharing_unit",
				missedQ:    "We have 48 lights shared equally among 6 rows. What does 48 ÷ 6 = 8 count?\n\nA) 8 lights per row\n\nB) 8 rows of lights\n\nC) 8 extra lights\n\nD) 8 total lights",
				missedExp:  "8 lights per row",
				wrongRoleQ: "We have 40 lights shared equally among 5 rows. How many lights are in each row?",
				wrongRoleA: "8",
				sameFactQ:  "We have 48 lights shared equally among 6 rows. What does 48 ÷ 6 = 8 count?\n\nA) 8 lights per row\n\nB) 8 rows of lights\n\nC) 8 extra lights\n\nD) 8 total lights",
				sameFactA:  "8 lights per row",
				freshQ:     "We have 40 lights shared equally among 5 rows. What does 40 ÷ 5 = 8 count?\n\nA) 8 lights per row\n\nB) 8 rows of lights\n\nC) 8 extra lights\n\nD) 8 total lights",
				freshA:     "8 lights per row",
				openerCheck: func(q string) bool {
					return isFreshDivSharingUnitOpener(q, "div:48/6")
				},
			},
			{
				name:       "remainder_extra_group",
				topic:      "arith.div.interpret_remainder",
				kp:         2,
				wantRole:   "extra_group",
				missedQ:    "There are 26 campers, and each van holds 6 campers. At least how many vans are needed for everyone?",
				missedExp:  "5",
				wrongRoleQ: "There are 30 campers, and each van holds 6 campers. At least how many vans are needed for everyone?",
				wrongRoleA: "5",
				sameFactQ:  "You need to pack 26 muffins. Each tray holds 6 muffins. At least how many trays are needed to fit every muffin?",
				sameFactA:  "5",
				freshQ:     "There are 29 campers, and each van holds 6 campers. At least how many vans are needed for everyone?",
				freshA:     "5",
				openerCheck: func(q string) bool {
					return strings.Contains(q, " are needed ") && g4PracticeCalcKey("arith.div.interpret_remainder", q) != "needed:26/6"
				},
			},
			{
				name:       "frac_word_missing",
				topic:      "frac.add.same",
				kp:         3,
				wantRole:   "frac_word_missing",
				missedQ:    `A craft project needs \(\frac{7}{8}\) yard of ribbon in all. You already have a \(\frac{3}{8}\) yard strip of ribbon. How many more yards of ribbon do you need?`,
				missedExp:  "4/8",
				wrongRoleQ: `You hiked \(\frac{2}{8}\) mile in the morning and \(\frac{3}{8}\) mile after lunch. How many miles did you hike in all?`,
				wrongRoleA: "5/8",
				sameFactQ:  `A trail hike is \(\frac{7}{8}\) mile long. You have already walked \(\frac{3}{8}\) mile. How many more miles do you need to reach the end?`,
				sameFactA:  "4/8",
				freshQ:     `A recipe needs \(\frac{7}{8}\) cup of flour in all. You have scooped \(\frac{2}{8}\) cup of flour so far. How many more cups of flour do you still need?`,
				freshA:     "5/8",
				openerCheck: func(q string) bool {
					return strings.Contains(q, "How many more ") && g4PracticeCalcKey("frac.add.same", q) != "frac_missing:7-3/8"
				},
			},
			{
				name:       "dec_line_hundredths_nonzero",
				topic:      "arith.dec.intro",
				kp:         2,
				wantRole:   "dec_line_hundredths_nonzero",
				missedQ:    "A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. What decimal is at tick 9?",
				missedExp:  "0.59",
				wrongRoleQ: "How many tenths equal 0.70? (enter a number)",
				wrongRoleA: "7",
				sameFactQ:  "A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. What decimal is at tick 9?",
				sameFactA:  "0.59",
				freshQ:     "A number line from 1.2 to 1.3 is split into 10 equal hundredths steps. What decimal is at tick 4?",
				freshA:     "1.24",
				openerCheck: func(q string) bool {
					return strings.Contains(q, "10 equal hundredths steps") && !strings.Contains(q, "from 0.0 to") && !strings.Contains(q, "from 0.5 to 0.6 is split into 10 equal hundredths steps. What decimal is at tick 9?")
				},
			},
			{
				name:       "dec_rename_to_tenths",
				topic:      "arith.dec.add",
				kp:         1,
				wantRole:   "dec_rename_to_tenths",
				missedQ:    "Write 70/100 as an equivalent fraction with denominator 10.",
				missedExp:  "7/10",
				wrongRoleQ: "Write 4/10 as an equivalent fraction with denominator 100.",
				wrongRoleA: "40/100",
				sameFactQ:  "Write 70/100 as an equivalent fraction with denominator 10.",
				sameFactA:  "7/10",
				freshQ:     "Write 30/100 as an equivalent fraction with denominator 10.",
				freshA:     "3/10",
				openerCheck: func(q string) bool {
					return strings.Contains(q, "with denominator 10.") && !strings.Contains(q, "Write 70/100 ")
				},
			},
			{
				name:       "area_l_shape",
				topic:      "geo.quad.area",
				kp:         2,
				wantRole:   "l_shape",
				missedQ:    "An L-shaped patio is made from a 6 m by 4 m rectangle and a 3 m by 2 m rectangle. What is its total area in square meters?",
				missedExp:  "30",
				wrongRoleQ: "A rectangle has an area of 24 square meters and a length of 6 meters. What is its width in meters?",
				wrongRoleA: "4",
				sameFactQ:  "An L-shaped patio is made from a 6 m by 4 m rectangle and a 3 m by 2 m rectangle. What is its total area in square meters?",
				sameFactA:  "30",
				freshQ:     "An L-shaped patio is made from a 7 m by 3 m rectangle and a 4 m by 2 m rectangle. What is its total area in square meters?",
				freshA:     "29",
				openerCheck: func(q string) bool {
					return strings.Contains(q, "L-shaped patio") && !strings.Contains(q, "6 m by 4 m rectangle and a 3 m by 2 m")
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h, _ := durableFixture(t, true)
				who := decisionLearner(t, h, tc.topic)
				sess, err := h.db.CreateSession(who.ID)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := h.db.RecordAttempt(storage.AttemptEntry{
					SessionID: sess.ID, StudentID: who.ID, ConceptID: tc.topic,
					Question: tc.missedQ, Answer: "999", Expected: tc.missedExp, Correct: false,
					Source: "review", Timestamp: time.Now().UTC().Add(-time.Minute),
				}); err != nil {
					t.Fatal(err)
				}
				for seed := 501; seed <= 506; seed++ {
					qs := decisionPractice(t, h, who, fmt.Sprintf("/api/lessons/%s/practice?count=2&kp_ordinal=%d&difficulty=0.5&seed=%d", tc.topic, tc.kp, seed))
					if len(qs) == 0 || !tc.openerCheck(qs[0]) {
						t.Fatalf("%s seed %d wrong opener %v", tc.name, seed, qs)
					}
				}
				if got := submitStudy(t, h, who, tc.topic, tc.wrongRoleQ, tc.wrongRoleA, tc.name+"-wrong"); got != tc.wantRole {
					t.Fatalf("%s unrelated role %q cleared recovery: got %q want %q", tc.name, tc.wrongRoleQ, got, tc.wantRole)
				}
				if got := submitStudy(t, h, who, tc.topic, tc.sameFactQ, tc.sameFactA, tc.name+"-same"); got != tc.wantRole {
					t.Fatalf("%s same/disclosed fact %q cleared recovery: got %q want %q", tc.name, tc.sameFactQ, got, tc.wantRole)
				}
				if got := submitStudy(t, h, who, tc.topic, tc.freshQ, tc.freshA, tc.name+"-fresh"); got != "" {
					t.Fatalf("%s fresh matching item %q failed to clear recovery: got %q", tc.name, tc.freshQ, got)
				}
			})
		}
	})

	// 3. Exhaustive 81-role parser parity: every generated prompt for every registered
	// g4Decisions role must round-trip through g4AssessmentRoleAndKP with exact role and KP,
	// plus non-decision mixed-section prompts must return ("", kp) and four_digit KP 4 must stay isolated from KP 1.
	t.Run("exhaustive_81_role_parser_and_mixed_sections", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		reg := h.app.eng.GetGeneratorRegistry()
		allCases := append(append([]practiceDecisionCase{}, arithmeticDecisions...), measurementDecisions...)
		for i, tc := range allCases {
			found := 0
			for attempt := 0; attempt < 20 && found < 2; attempt++ {
				batch, err := reg.BatchGenerateContext(tc.topic, 12, generator.GeneratorContext{
					Grade4: true, Difficulty: 0.5, Seed: int64(81000 + i*31 + attempt*7), KPOrdinal: tc.section, RetryFocus: tc.role,
				})
				if err != nil {
					t.Fatalf("generate %s (%s): %v", tc.topic, tc.role, err)
				}
				for _, p := range batch {
					if g4PracticeDecision(tc.topic, tc.section, p) != tc.role {
						continue
					}
					gotRole, gotKP := g4AssessmentRoleAndKP(tc.topic, p.Question, p.Answer)
					if gotRole != tc.role || gotKP != tc.section {
						t.Fatalf("g4AssessmentRoleAndKP(%s, %q, %q) = (%q, %d), want (%q, %d)",
							tc.topic, p.Question, p.Answer, gotRole, gotKP, tc.role, tc.section)
					}
					found++
					if found >= 2 {
						break
					}
				}
			}
			if found < 2 {
				t.Fatalf("could not generate 2 matching prompts for %s#%d %s", tc.topic, tc.section, tc.role)
			}
		}
		// Non-decision mixed-section prompts return ("", kp) so studyRecoveryFocus still checks that section.
		for _, tc := range []struct {
			topic, q string
			wantKP   int
		}{
			{"arith.order_ops.basic", "Evaluate: 4 x 5 + 3", 1},
			{"arith.money.change", "A pen costs $2.50. Paid with a $5.00 bill, how much change should be returned?", 2},
			{"arith.money.change", "An item costs $2.50 and is paid for with a $5.00 bill. What is the change in total cents? (enter a whole number of cents)", 0},
			{"geo.quad.perimeter", "A rectangle has length 8 m and width 5 m. What is its perimeter in meters?", 1},
			{"stat.data.line_plot", "Find the total length of all the ribbons in the 3/4-inch stack.", 3},
		} {
			if r, kp := g4AssessmentRoleAndKP(tc.topic, tc.q, "10"); r != "" || kp != tc.wantKP {
				t.Fatalf("mixed-section non-decision %s %q -> (%q, %d), want (\"\", %d)", tc.topic, tc.q, r, kp, tc.wantKP)
			}
		}
		// arith.add.four_digit KP 4 (5-/6-digit) stays isolated from KP 1 (4-digit).
		if r, kp := g4AssessmentRoleAndKP("arith.add.four_digit", `\(48,750 + 23,480 = ?\)`, "72230"); r != "regroup" || kp != 4 {
			t.Fatalf("four_digit KP 4 mapped to (%q, %d), want (regroup, 4)", r, kp)
		}
		if r, kp := g4AssessmentRoleAndKP("arith.add.four_digit", `\(4,875 + 2,348 = ?\)`, "7223"); r != "regroup" || kp != 1 {
			t.Fatalf("four_digit KP 1 mapped to (%q, %d), want (regroup, 1)", r, kp)
		}
	})
}
