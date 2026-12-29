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

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Change the nouns or clause order without making the arithmetic fresh.
// Conversely an equal result alone must not suppress a different question.
func verifyPracticeStoryFreshness(t *testing.T) {
	const packing = "arith.div.interpret_remainder"
	const comparison = "arith.word.comparison"
	const trays = "You need to pack 30 muffins. Each tray holds 6 muffins. At least how many trays are needed to fit every muffin?"
	const campers = "There are 30 campers, and each van holds 6 campers. At least how many vans are needed for everyone?"
	const full = "There are 30 students, and each table holds 6 students. How many completely full tables can be filled?"
	const grow = "Shelf A holds 6 books. Shelf B holds 7 times as many books as Shelf A. How many books does Shelf B have?"
	const reverse = "Pier B has 7 times as many lanterns as Pier A. Pier A has 6 lanterns. How many lanterns does Pier B have?"
	const add = "Crate A holds 12 compasses. Crate B holds 9 more compasses than Crate A. How many compasses does Crate B have?"
	const longer = "Trail B is 9 miles longer than Trail A. Trail A is 12 miles long. How long is Trail B in miles?"
	for _, pair := range []struct {
		topic, a, b string
		same        bool
	}{
		{packing, trays, campers, true}, {packing, full, trays, false},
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
				for _, q := range decisionPractice(t, h, who, prefix+seed+"&"+exclusions.Encode()) {
					checkPackingDecision(t, tc.focus, q)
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
	{"arith.order_ops.basic", 1, "precedence", `^Evaluate: [0-9]+ [+-] [0-9]+ x [0-9]+`},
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
			Correct *bool
			Focus   string `json:"practice_focus"`
		}
		if err := json.Unmarshal([]byte(raw), &answer); err != nil || answer.Correct == nil || *answer.Correct {
			t.Fatalf("miss not recorded: %v", err)
		}
		if i == 0 {
			first = answer.Focus
		} else if answer.Focus != first {
			t.Fatal("role changed on replay")
		}
	}
	return first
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

// Every practice role must have its own learner-visible task control.
// Do not pass an empty, duplicated or silently reduced set.
func TestGrade4PracticeDecisionRecoverySentinel(t *testing.T) {
	cases := arithmeticDecisions
	if len(cases) != 28 || len(g4Decisions) != len(cases) {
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
					if tc.role == "large_mult" && strings.Contains(stem, "That is ") {
						t.Fatal("asked for the smaller amount")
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
