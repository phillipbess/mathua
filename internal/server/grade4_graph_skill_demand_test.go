package server

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/fire"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/repetition"
	"github.com/chuma-beep/mathua/internal/storage"
)

func seedProvisionalPrereqs(t *testing.T, h *restartHost, studentID string, prereqs []string, weakness float64) {
	t.Helper()
	for _, pid := range prereqs {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:       studentID,
			ConceptID:       pid,
			Status:          "PRACTICING",
			WeaknessScore:   weakness,
			PlacementSeeded: true,
			IsProvisional:   true,
			LastAttempted:   nil,
			SM2EFactor:      2.5,
		}); err != nil {
			t.Fatalf("seed provisional %s: %v", pid, err)
		}
	}
}

func submitStudyJSON(t *testing.T, h *restartHost, who restartIdentity, conceptID, question, answer, submissionID string, kpOrdinal int) map[string]any {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"concept_id":    conceptID,
		"question":      question,
		"answer":        answer,
		"elapsed":       8.5,
		"kp_ordinal":    kpOrdinal,
		"submission_id": submissionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(payload), http.StatusOK)
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decode study answer: %v (%s)", err, raw)
	}
	return out
}

func anchorAnswerFor(t *testing.T, h *restartHost, studentID, conceptID, question string) string {
	t.Helper()
	key := studentID + "|" + conceptID
	blob, _, found, err := h.db.GetServerSession("study_expected", key)
	if err != nil || !found {
		t.Fatalf("missing persisted study anchor for %s: found=%v err=%v", key, found, err)
	}
	var m map[string]engine.Anchor
	if err := json.Unmarshal([]byte(blob), &m); err != nil {
		t.Fatalf("decode anchor blob: %v", err)
	}
	a, ok := m[question]
	if !ok || a.Answer == "" {
		t.Fatalf("anchor missing question %q", question)
	}
	return a.Answer
}

var (
	kitPanesRe      = regexp.MustCompile(`(\d+) top panes and (\d+) side panes`)
	kitCountFirstRe = regexp.MustCompile(`assembles (\d+) lantern kits`)
	kitCountLastRe  = regexp.MustCompile(`needed for (\d+) kits`)
	cratesFishRe    = regexp.MustCompile(`bring (\d+) fish and (\d+) fish.*pack (\d+) fish`)
)

func parseKitSubtotalAndTotal(t *testing.T, q string) (int, int) {
	t.Helper()
	pm := kitPanesRe.FindStringSubmatch(q)
	if pm == nil {
		t.Fatalf("not a kit add_mul prompt: %q", q)
	}
	a, _ := strconv.Atoi(pm[1])
	b, _ := strconv.Atoi(pm[2])
	var c int
	if cm := kitCountFirstRe.FindStringSubmatch(q); cm != nil {
		c, _ = strconv.Atoi(cm[1])
	} else if cm := kitCountLastRe.FindStringSubmatch(q); cm != nil {
		c, _ = strconv.Atoi(cm[1])
	} else {
		t.Fatalf("missing kit count in %q", q)
	}
	return a + b, (a + b) * c
}

func parseCratesFullAndTotal(t *testing.T, q string) (int, int) {
	t.Helper()
	m := cratesFishRe.FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("not a crates fish prompt: %q", q)
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	per, _ := strconv.Atoi(m[3])
	full := (a + b) / per
	rem := (a + b) % per
	if rem > 0 {
		return full, full + 1
	}
	return full, full
}

// The labels here describe the task a learner has to solve, not a
// possible calculation suggested by a worked example on the same page.
func assertGrade4DemandContrasts(t *testing.T) {
	h, reboot := durableFixture(t, true)
	for _, tc := range []struct {
		cid, q, yes, no string
	}{
		{"arith.dec.intro", "Write 0.51 as a fraction.", "frac.basics.parts", "arith.div.basic"},
		{"arith.dec.intro", "Write \\(4 \\frac{3}{10}\\) as a decimal.", "frac.basics.parts", "arith.div.basic"},
		{"arith.dec.intro", "How many hundredths equal 0.8? (enter a number)", "arith.place.hundreds", "frac.basics.parts"},
		{"arith.dec.intro", "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 3 past 0?", "arith.place.hundreds", "frac.basics.parts"},
		{"frac.mult.whole", "What whole number replaces the question mark? $\\frac{3}{8} = ? \\times \\frac{1}{8}$", "frac.basics.parts", "arith.mult.tables"},
		{"frac.mult.whole", "3/8 = 1/8 x ?", "frac.basics.parts", "frac.add.same"},
		{"frac.mult.whole", "$\\frac{1}{8} \\times 3 =$ ?", "frac.basics.parts", "arith.mult.tables"},
		{"frac.mult.whole", "$4 \\times \\frac{2}{5} =$ ?", "arith.mult.tables", "frac.add.same"},
		{"frac.mult.whole", "A baker makes 8 batches of muffins using $\\frac{4}{10}$ cup of oats per batch. How many cups of oats are used in all?", "arith.mult.tables", "frac.add.same"},
		{"arith.money.change", "An item costs \\$4.85 and is paid for with a \\$5.00 bill. What is the change in total cents?", "arith.dec.intro", "arith.sub.zeros"},
		{"arith.money.change", "A rope coil costs \\$3.45 and a hook costs \\$4.65. Paid with a \\$20.00 bill, how much change should be returned?", "arith.add.carry", "arith.sub.zeros"},
		{"arith.ops.compensation", "To add 8 to 54 by compensation, first add 10. How much must be subtracted?", "arith.ops.making_ten", "arith.add.double"},
		{"arith.ops.compensation", "What is $54+8$?", "arith.add.carry", "arith.add.double"},
		{"arith.ops.compensation", "Adding 10 to 54 gives what?", "arith.add.double", "arith.ops.making_ten"},
		{"arith.ops.doubling_halving", "Without changing the product, 94 x 45 = ___ x 90. What number goes in the blank?", "", "arith.mult.tables"},
		{"arith.mult.area_model", "To multiply 44 x 35 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 44 by the tens part of 35?", "arith.mult.tables", "arith.mult.double"},
		{"arith.mult.area_model", "To multiply 44 x 35 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 44 by the ones part of 35?", "arith.mult.double", "arith.mult.two_by_two"},
		{"arith.div.partial_quotients", "To divide 113 by 5 using partial quotients, first take away 20 groups of 5 (100), leaving 13. How many total groups of 5 fit in 113?", "arith.div.basic", "arith.mult.double"},
		{"arith.div.partial_quotients", "To divide 113 by 5 using partial quotients, first take away 20 groups of 5 (100), leaving 13. How many total groups of 5 fit in 113?", "arith.div.basic", "arith.sub.double"},
		{"arith.mult.double", "$34 \\times 2 = ?$", "arith.mult.tables", "arith.add.carry"},
		{"arith.mult.double", "$38 \\times 3 = ?$", "arith.add.carry", "arith.add.triple"},
		{"arith.mult.two_by_two", "What is 12 x 13? (enter a number)", "arith.mult.double", "arith.add.carry"},
		{"arith.mult.two_by_two", "What is 38 x 29? (enter a number)", "arith.add.carry", "arith.estimate.sum"},
		{"arith.mult.two_by_two", "Round each factor to the nearest ten to estimate 26 x 29.", "arith.round.thousands", "arith.add.carry"},
		{"geo.triangle.types", "A triangle has side lengths 6 cm, 6 cm and 6 cm. What is its most specific name by its side lengths?", "", "geo.basic.angles"},
		{"geo.triangle.types", "A triangle has angles measuring 90 degrees, 35 degrees and 55 degrees. How is it classified by its angles?", "geo.basic.angles", "geo.quad.types"},
		{"geo.quad.perimeter", "A triangular sail has side lengths of 4 feet, 6 feet and 8 feet. What is its perimeter, in feet?", "arith.add.single", "geo.quad.types"},
		{"stat.data.line_plot", "Line plot (strips in feet, scale 0 to 1 by 1/8): 2/8: XX | 3/8: XXX. How many strips are shown on the line plot in all?", "", "frac.basics.number_line"},
		{"stat.data.line_plot", "Make a line plot (strips in feet, scale 0 to 1 by 1/8). Measurements (3): 1/8, 3/8, 1/8. Stack one X above each matching tick.", "frac.basics.number_line", "frac.mixed.add"},
		{"stat.data.line_plot", "Line plot (shells in inches, scale 1 to 2 by 1/8): 1: XX | 1 1/8: XXX. What is the total length of all shells that measure 1 inch?", "", "frac.mixed.add"},
		{"stat.data.line_plot", "Line plot (shells in inches, scale 1 to 2 by 1/8): 1: XX | 1 1/8: XXX. What is the total length of all shells that measure 1 1/8 inches?", "frac.mixed.add", "frac.mixed.sub"},
		{"arith.div.partial_quotients", "Start with 169. Take out 20 groups of 7. How much is left to divide? (enter a number)", "arith.mult.double", "arith.div.remainder"},
		{"arith.order_ops.basic", "A studio has 5 crates with 4 lanterns in each, plus 3 loose lanterns. Which expression matches the total?", "", "arith.mult.tables"},
		{"prealg.func.rule", "A number pattern starts at 66 and follows the rule 'subtract 10'. The first three numbers are 66, 56, 46. What is the 6th number?", "arith.sub.double", "arith.sub.borrow"},
		{"prealg.func.rule", "A number pattern starts at 33 and follows the rule 'add 10'. What is the ones digit of the 27th number?", "arith.place.tens", "arith.factor.even_odd"},
		{"arith.time.elapsed", "A science club starts at 6:35 p.m. and lasts 35 minutes. What time does it finish?", "arith.add.carry", "arith.sub.double"},
		{"arith.round.thousands", "Round 157,494 to the nearest 10,000. (enter a number)", "arith.place.thousands", "arith.round.hundreds"},
		{"prealg.measure.convert", "Convert 4 kilometers to meters. (enter a number)", "arith.place.thousands", "arith.mult.double"},
	} {
		got := h.app.eng.Grade4ProblemSkillDemand(tc.cid, 0, generator.Problem{Question: tc.q})
		if (tc.yes != "" && !slices.Contains(got, tc.yes)) || slices.Contains(got, tc.no) {
			t.Errorf("%s %q: want %q, forbid %q, got %v", tc.cid, tc.q, tc.yes, tc.no, got)
		}
	}
	for _, tc := range []struct {
		cid, pre string
		digits   int
		lock     bool
	}{
		{"arith.add.carry", "arith.add.double", 0, false},
		{"arith.add.triple", "arith.add.carry", 100, true},
	} {
		who := h.profile(t, true)
		pres := h.app.eng.GetDAG().Concept(tc.cid).Prerequisites
		seedProvisionalPrereqs(t, h, who.ID, pres, 0.1)
		for i := 0; i < 2; i++ {
			if i == 1 {
				h = reboot()
			}
			a, b := tc.digits+28+i*10, tc.digits+15
			q := fmt.Sprintf("%d + %d = ?", a, b)
			h.app.eng.SetStudyAnchorBatch(who.ID, tc.cid, map[string]engine.Anchor{q: {Answer: strconv.Itoa(a + b)}})
			r := submitStudyJSON(t, h, who, tc.cid, q, strconv.Itoa(a+b-10), fmt.Sprintf("ten-%d", i), 1)
			if (r["halted"] == true) != (i == 1) {
				t.Fatalf("wrong halt after %s: %v", q, r)
			}
			for _, id := range pres {
				p, err := h.db.GetProgress(who.ID, id)
				want := tc.lock && i == 1 && id == tc.pre
				if err != nil || p == nil || (p.Status == "LEARNING") != want {
					t.Errorf("%s dropped ten: %s lock want %v, got %+v", q, id, want, p)
				}
			}
		}
	}
}

func assertGrade4FreshStart(t *testing.T) {
	h, reboot := durableFixture(t, true)
	const topic, base = "arith.add.triple", "arith.add.carry"
	pre := h.app.eng.GetDAG().Concept(topic).Prerequisites
	student := func() restartIdentity {
		who := h.profile(t, true)
		seedProvisionalPrereqs(t, h, who.ID, pre, 0.1)
		return who
	}
	practice := func(who restartIdentity, cid string, a, b int, answer string, wantHalt bool) {
		t.Helper()
		q := fmt.Sprintf("%d + %d = ?", a, b)
		h.app.eng.SetStudyAnchorBatch(who.ID, cid, map[string]engine.Anchor{q: {Answer: strconv.Itoa(a + b)}})
		id := fmt.Sprintf("repair-%d-%d", a, b)
		result := submitStudyJSON(t, h, who, cid, q, answer, id, 1)
		if result["correct"] != (answer == strconv.Itoa(a+b)) || (result["halted"] == true) != wantHalt {
			t.Errorf("%s after repair: expected halt %v, got %v (correct %v)", q, wantHalt, result["halted"], result["correct"])
		}
	}
	who := student()
	practice(who, topic, 128, 115, "233", false)
	practice(who, base, 28, 15, "43", false)
	practice(who, topic, 138, 115, "243", false)
	h = reboot()
	practice(who, topic, 148, 115, "253", true)

	// An independent quiz is neither the missing second practice problem
	// nor a reason to lock a foundation on unrelated guesses.
	for _, route := range []string{"routine", "timed"} {
		u := student()
		practice(u, topic, 128, 115, "233", false)
		for i, answer := range []string{"243", "9999"} {
			var err error
			q, key := fmt.Sprintf("%d + 115 = ?", 138+10*i), strconv.Itoa(253+10*i)
			id := fmt.Sprintf("graph-%s-%d", route, i)
			if route == "routine" {
				_, err = h.app.eng.SubmitRoutineQuizItem(u.ID, "graph-quiz", id, topic, q, key, answer, nil, 8, false, false)
			} else {
				_, err = h.app.eng.SubmitTimedQuizAnswer(u.ID, topic, answer, key, 8, q, nil, id)
			}
			if err != nil {
				t.Fatalf("%s quiz: %v", route, err)
			}
			if err := h.app.eng.ProcessStudyEffects(u.ID, 20); err != nil {
				t.Fatal(err)
			}
			for _, cid := range pre {
				p, err := h.db.GetProgress(u.ID, cid)
				if err != nil || p == nil || p.Status != "PRACTICING" || p.WeaknessScore != 0.1 {
					t.Fatalf("%s quiz %d locked or penalized %s without two matching quiz misses: %+v (%v)", route, i+1, cid, p, err)
				}
			}
		}
	}
}

func assertLegacyQueuedRecovery(t *testing.T) {
	// A pre-upgrade answer can have committed just before shutdown.
	// Its delayed effects carry a topic and a list of candidate lessons,
	// without evidence of which prerequisite was missed.
	h, reboot := durableFixture(t, true)
	type oldAnswer struct{ question, answer, expected string }
	for _, tc := range []struct {
		topic, supported string
		pair             [2]oldAnswer
	}{
		{"arith.word.multi_step", "", [2]oldAnswer{
			{"A team assembles 4 lantern kits. Each kit needs 5 top panes and 16 side panes. How many panes do the kits need in all?", "21", "84"},
			{"A team assembles 3 lantern kits. Each kit needs 7 top panes and 15 side panes. How many panes do the kits need in all?", "22", "66"},
		}},
		{"arith.add.triple", "arith.add.carry", [2]oldAnswer{
			{"128 + 115 = ?", "233", "243"}, {"138 + 115 = ?", "243", "253"},
		}},
	} {
		who := h.profile(t, true)
		pre := h.app.eng.GetDAG().Concept(tc.topic).Prerequisites
		seedProvisionalPrereqs(t, h, who.ID, pre, 0.1)
		session, err := h.db.CreateSession(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		for i, row := range tc.pair {
			var effects []storage.StudyEffectInput
			if i == 1 {
				queue, err := json.Marshal(map[string][]string{"concept_ids": append(slices.Clone(pre), tc.topic)})
				if err != nil {
					t.Fatal(err)
				}
				effects = []storage.StudyEffectInput{
					{Effect: "provisional_fallback", PayloadJSON: fmt.Sprintf("{\"concept_id\":%q}", tc.topic)},
					{Effect: "remedial", PayloadJSON: string(queue)},
				}
			}
			id := fmt.Sprintf("upgrade-answer-%d", i)
			_, err := h.db.CommitStudySubmission(storage.StudySubmissionCommit{
				StudentID: who.ID, SubmissionID: id, Operation: "study", RequestHash: id, ResponseJSON: "{\"correct\":false}",
				Attempt: storage.AttemptEntry{
					SessionID: session.ID, StudentID: who.ID, ConceptID: tc.topic,
					Question: row.question, Answer: row.answer, Expected: row.expected,
					Source: "practice", ElapsedSeconds: 12, Timestamp: time.Now().UTC(),
				},
				Effects: effects,
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		h = reboot()
		if err := h.app.eng.ProcessStudyEffects(who.ID, 20); err != nil {
			t.Fatal(err)
		}
		rem, err := h.db.GetRemedialQueue(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, cid := range pre {
			p, err := h.db.GetProgress(who.ID, cid)
			want := cid == tc.supported
			if err != nil || p == nil || (p.Status == "LEARNING") != want || (!want && p.WeaknessScore != 0.1) || slices.Contains(rem, cid) != want {
				t.Errorf("legacy effect for %s after restart: want intervention %v, got %+v and %v", cid, want, p, rem)
			}
		}
		rows, err := h.db.GetRecentAttemptsForConcept(who.ID, tc.topic, 5)
		if err != nil || len(rows) != 2 || rows[0].Answer != tc.pair[0].answer || rows[1].Answer != tc.pair[1].answer {
			t.Fatalf("stored attempts changed on upgrade: %+v, %v", rows, err)
		}
	}
}

func assertGrade4EntryRoute(t *testing.T, h *restartHost, cid string, ready []string, missing string) {
	t.Helper()
	// A full-graph fixture pre-clears the very foundations held back here.
	token, id := quizGuest(t, h.mux)
	if err := h.db.SetDiagnosticCompleted(id); err != nil {
		t.Fatal(err)
	}
	who := restartIdentity{ID: id, Token: token}
	seedProvisionalPrereqs(t, h, who.ID, ready, 0.1)
	raw := familyRequest(t, h, who, http.MethodGet, "/api/lessons/"+cid+"/readiness", "", http.StatusOK)
	var state engine.ConceptEligibility
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		t.Fatal(err)
	}
	var waiting []string
	for _, p := range state.Prerequisites {
		if !p.Met {
			waiting = append(waiting, p.ConceptID)
		}
	}
	if state.Eligible != (missing == "") || strings.Join(waiting, ",") != missing {
		t.Errorf("%s with %v ready, want missing %q: %s", cid, ready, missing, raw)
	}
	status := http.StatusOK
	if missing != "" {
		status = http.StatusForbidden
	}
	familyRequest(t, h, who, http.MethodGet, "/api/lessons/"+cid+"/practice?kp_ordinal=1&count=1", "", status)
}

// One prepared child and one child with only the unrelated column skill.
// Check readiness, practice, and the narrower set of skills actually exercised.
func assertGrade4EarlyEntry(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	opening := engine.Grade4EntryLayeringSkills(dag)
	for _, tc := range []struct {
		cid, need string
		unrelated []string
		uses      bool
	}{
		{"arith.place.tens", "arith.add.single", []string{"arith.add.double"}, false},
		{"arith.place.hundreds", "arith.place.tens", []string{"arith.add.double"}, true},
		{"arith.mult.concept", "arith.add.single", []string{"arith.add.triple", "arith.add.carry"}, false},
		{"arith.mult.2_5_10", "arith.mult.concept", []string{"arith.add.triple"}, true},
		{"arith.div.concept", "arith.mult.concept", []string{"arith.add.triple"}, true},
	} {
		t.Run(tc.cid, func(t *testing.T) {
			c := dag.Concept(tc.cid)
			want := []string{tc.need}
			if !slices.Equal(c.Prerequisites, want) || !slices.Equal(c.KeyPrerequisites, want) {
				t.Errorf("require %s, got prerequisites %v and priority %v", tc.need, c.Prerequisites, c.KeyPrerequisites)
			}
			var exercised []string
			if tc.uses {
				exercised = want
			}
			if !slices.Equal(c.Encompasses, exercised) || !slices.Equal(opening[tc.cid], exercised) {
				t.Errorf("want %v exercised, got encompasses %v and opening %v", exercised, c.Encompasses, opening[tc.cid])
			}
			t.Run("prepared", func(t *testing.T) { assertGrade4EntryRoute(t, h, tc.cid, want, "") })
			t.Run("needs_foundation", func(t *testing.T) { assertGrade4EntryRoute(t, h, tc.cid, tc.unrelated, tc.need) })
		})
	}
}

// A child looking for change in Sky needs to read prices first. Naming
// hundredths uses fraction parts. Reciting division facts cannot replace it.
func assertGrade4DecimalEntry(t *testing.T) {
	h, _ := durableFixture(t, true)
	const cid = "arith.dec.intro"
	const parts = "frac.basics.parts"
	const hundreds = "arith.place.hundreds"
	const division = "arith.div.basic"
	dag := h.app.eng.GetDAG()
	decimal := dag.Concept(cid)
	for field, ids := range map[string][]string{
		"prerequisites": decimal.Prerequisites, "priority": decimal.KeyPrerequisites,
		"encompasses": decimal.Encompasses, "opening": engine.Grade4EntryLayeringSkills(dag)[cid],
	} {
		if len(ids) != 2 || !slices.Contains(ids, hundreds) || !slices.Contains(ids, parts) {
			t.Errorf("%s: decimal entry needs place value and fraction parts, got %v", field, ids)
		}
	}
	if !slices.Contains(dag.Concept("arith.money.change").Prerequisites, cid) ||
		!slices.Contains(dag.Concept("arith.div.remainder").Prerequisites, division) {
		t.Fatal("money still needs decimal notation and remainders still need division")
	}
	for _, tc := range []struct {
		name    string
		ready   []string
		missing string
	}{
		{"school_fair", []string{hundreds, parts}, ""},
		{"facts_without_parts", []string{hundreds, division}, parts},
		{"parts_without_place_value", []string{parts, division}, hundreds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertGrade4EntryRoute(t, h, cid, tc.ready, tc.missing)
		})
	}
	hint := h.app.eng.GradeAnswerForQuestion(cid, "Write \\(\\frac{7}{100}\\) as a decimal.", "0.07", "0.7")
	if hint.Correct || !strings.Contains(strings.ToLower(hint.Diagnosis), "hundredth") {
		t.Errorf("expected a place-value cue for 0.7: %+v", hint)
	}
}

func TestGrade4GraphSkillDemandAndRecoverySentinel(t *testing.T) {
	t.Run("early_entry", assertGrade4EarlyEntry)
	t.Run("decimal_entry_requires_parts_not_division_fluency", assertGrade4DecimalEntry)
	t.Run("G5_queued_effects_from_a_previous_build", assertLegacyQueuedRecovery)
	t.Run("G1_repair_resets_the_pair_and_quizzes_do_not_supply_practice", assertGrade4FreshStart)
	t.Run("Grade4_demand_controls", assertGrade4DemandContrasts)
	const topic = "arith.word.multi_step"
	prereqs := []string{
		"arith.mult.double",
		"arith.div.interpret_remainder",
		"arith.sub.zeros",
		"arith.add.triple",
	}

	t.Run("G1_add_mul_one_kit_subtotals_preserve_all_provisional_prereqs_across_restart", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		who := h.profile(t, true)
		seedProvisionalPrereqs(t, h, who.ID, prereqs, 0.1)

		qs := decisionPractice(t, h, who, "/api/lessons/"+topic+"/practice?count=2&kp_ordinal=1&focus=add_mul&seed=7101")
		if len(qs) < 2 {
			t.Fatalf("expected 2 add_mul prompts, got %v", qs)
		}
		sub1, _ := parseKitSubtotalAndTotal(t, qs[0])
		sub2, _ := parseKitSubtotalAndTotal(t, qs[1])

		r1 := submitStudyJSON(t, h, who, topic, qs[0], strconv.Itoa(sub1), "g1-sub-1", 1)
		if r1["correct"] != false || r1["halted"] == true {
			t.Fatalf("expected ordinary first miss, got %v", r1)
		}
		if r1["practice_focus"] != "add_mul" {
			t.Fatalf("expected practice_focus=add_mul, got %v", r1["practice_focus"])
		}

		// Restart between Miss 1 and Miss 2 to prove durable consecutive-miss tracking.
		h = reboot()
		r2 := submitStudyJSON(t, h, who, topic, qs[1], strconv.Itoa(sub2), "g1-sub-2", 1)
		if r2["correct"] != false || r2["halted"] != true {
			t.Fatalf("expected second miss to halt with calm support, got %v", r2)
		}
		if blocked, ok := r2["blocked_prerequisites"].([]any); ok && len(blocked) > 0 {
			t.Fatalf("one-kit subtotals must not block prerequisites, got %v", blocked)
		}
		for _, pid := range prereqs {
			p, err := h.db.GetProgress(who.ID, pid)
			if err != nil || p == nil {
				t.Fatalf("load %s: %v", pid, err)
			}
			if p.Status != "PRACTICING" || p.WeaknessScore > 0.15 {
				t.Fatalf("one-kit subtotals poisoned %s: status=%s weakness=%.2f", pid, p.Status, p.WeaknessScore)
			}
		}
		el, err := h.app.eng.EligibilityFor(who.ID, topic)
		if err != nil || !el.Eligible {
			t.Fatalf("expected %s unlocked for another grouping opportunity, got eligible=%v err=%v", topic, el != nil && el.Eligible, err)
		}

		// Post-restart PropagateWeakness must still leave all four untouched.
		h = reboot()
		h.app.eng.PropagateWeakness(who.ID)
		for _, pid := range prereqs {
			p, _ := h.db.GetProgress(who.ID, pid)
			if p == nil || p.Status != "PRACTICING" || p.WeaknessScore > 0.15 {
				t.Fatalf("post-restart PropagateWeakness poisoned %s: %+v", pid, p)
			}
		}
	})

	t.Run("G1_crates_extra_unrelated_guesses_do_not_isolate_leftovers", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		who := h.profile(t, true)
		seedProvisionalPrereqs(t, h, who.ID, prereqs, 0.1)

		qs := decisionPractice(t, h, who, "/api/lessons/"+topic+"/practice?count=2&kp_ordinal=2&focus=crates_extra&seed=7201")
		if len(qs) < 2 {
			t.Fatalf("expected 2 crates_extra prompts, got %v", qs)
		}
		submitStudyJSON(t, h, who, topic, qs[0], "1", "g1-guess-1", 2)
		h = reboot()
		r2 := submitStudyJSON(t, h, who, topic, qs[1], "1", "g1-guess-2", 2)
		if r2["halted"] != true {
			t.Fatalf("expected second miss to halt, got %v", r2)
		}
		if blocked, ok := r2["blocked_prerequisites"].([]any); ok && len(blocked) > 0 {
			t.Fatalf("unrelated guess 1 must not lock prerequisites, got %v", blocked)
		}
		for _, pid := range prereqs {
			p, _ := h.db.GetProgress(who.ID, pid)
			if p == nil || p.Status != "PRACTICING" || p.WeaknessScore > 0.15 {
				t.Fatalf("unrelated guess poisoned %s: %+v", pid, p)
			}
		}
	})

	t.Run("G1_crates_extra_full_crates_answers_isolate_remainders_only_across_restart", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		who := h.profile(t, true)
		seedProvisionalPrereqs(t, h, who.ID, prereqs, 0.1)

		// Different boat loads can still present the same division.
		// Select an actual change of demand for both positive controls.
		distinctCrates := func(student restartIdentity, seed int) [2]string {
			t.Helper()
			path := fmt.Sprintf("/api/lessons/%s/practice?count=6&kp_ordinal=2&focus=crates_extra&seed=%d", topic, seed)
			batch := decisionPractice(t, h, student, path)
			var first string
			for i, q := range batch {
				m := cratesFishRe.FindStringSubmatch(q)
				if m == nil {
					t.Fatalf("unexpected crate prompt %q", q)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				exercise := fmt.Sprintf("%d/%s", a+b, m[3])
				if i == 0 {
					first = exercise
				} else if first != exercise {
					return [2]string{batch[0], q}
				}
			}
			t.Fatal("no distinct divisions in the practice batch")
			return [2]string{}
		}
		qs := distinctCrates(who, 7201)
		full1, _ := parseCratesFullAndTotal(t, qs[0])
		full2, _ := parseCratesFullAndTotal(t, qs[1])

		submitStudyJSON(t, h, who, topic, qs[0], strconv.Itoa(full1), "g1-full-1", 2)
		h = reboot()
		r2 := submitStudyJSON(t, h, who, topic, qs[1], strconv.Itoa(full2), "g1-full-2", 2)
		if r2["halted"] != true {
			t.Fatalf("expected second full-crates miss to halt, got %v", r2)
		}

		pRem, _ := h.db.GetProgress(who.ID, "arith.div.interpret_remainder")
		if pRem == nil || pRem.Status != "LEARNING" || pRem.WeaknessScore < 0.75 {
			t.Fatalf("expected arith.div.interpret_remainder demoted on two full-crates misses, got %+v", pRem)
		}
		for _, unrelated := range []string{"arith.mult.double", "arith.sub.zeros", "arith.add.triple"} {
			pu, _ := h.db.GetProgress(who.ID, unrelated)
			if pu == nil || pu.Status != "PRACTICING" || pu.WeaknessScore > 0.15 {
				t.Fatalf("unrelated %s changed on full-crates misses: %+v", unrelated, pu)
			}
		}

		// Eligibility blocks ONLY arith.div.interpret_remainder.
		el, err := h.app.eng.EligibilityFor(who.ID, topic)
		if err != nil || el.Eligible {
			t.Fatalf("expected %s locked behind arith.div.interpret_remainder, got eligible=%v err=%v", topic, el != nil && el.Eligible, err)
		}
		for _, p := range el.Prerequisites {
			if p.ConceptID == "arith.div.interpret_remainder" && p.Met {
				t.Fatalf("expected arith.div.interpret_remainder unmet")
			}
			if p.ConceptID != "arith.div.interpret_remainder" && !p.Met {
				t.Fatalf("unrelated prerequisite %s must stay met, got %+v", p.ConceptID, p)
			}
		}

		// G5: identical replay after the lock recovers the committed 200 response
		// with no extra row; conflicting payload returns 409; brand-new ID returns 403.
		rReplayLocked := submitStudyJSON(t, h, who, topic, qs[1], strconv.Itoa(full2), "g1-full-2", 2)
		if rReplayLocked["halted"] != true {
			t.Fatalf("identical replay after lock must return original halted response, got %v", rReplayLocked)
		}
		conflictPayload, _ := json.Marshal(map[string]any{
			"concept_id": topic, "question": qs[1], "answer": "999",
			"elapsed": 8.5, "kp_ordinal": 2, "submission_id": "g1-full-2",
		})
		familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(conflictPayload), http.StatusConflict)
		newWhileLockedPayload, _ := json.Marshal(map[string]any{
			"concept_id": topic, "question": qs[1], "answer": strconv.Itoa(full2),
			"elapsed": 8.5, "kp_ordinal": 2, "submission_id": "g1-new-while-locked",
		})
		familyRequest(t, h, who, http.MethodPost, "/api/study/answer", string(newWhileLockedPayload), http.StatusForbidden)
		attemptsBeforeRepair, _ := h.db.GetAttemptsForStudent(who.ID)
		if len(attemptsBeforeRepair) != 2 {
			t.Fatalf("expected exactly 2 persisted attempts after locked replay/conflict/new, got %d", len(attemptsBeforeRepair))
		}

		// Complete two correct repair answers on arith.div.interpret_remainder, then
		// return to arith.word.multi_step (across restart) and verify the very first
		// fresh miss does NOT immediately halt.
		nowSeed := time.Now().UTC()
		for _, dep := range []string{"arith.div.concept", "arith.div.basic", "arith.div.remainder"} {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: who.ID, ConceptID: dep, Status: "MASTERED",
				Attempts: 6, Streak: 6, LastAttempted: &nowSeed, MasteredAt: &nowSeed, SM2EFactor: 2.5,
			}); err != nil {
				t.Fatal(err)
			}
		}
		repQs := decisionPractice(t, h, who, "/api/lessons/arith.div.interpret_remainder/practice?count=2&kp_ordinal=2&seed=7210")
		for idx, rq := range repQs {
			ans := anchorAnswerFor(t, h, who.ID, "arith.div.interpret_remainder", rq)
			rr := submitStudyJSON(t, h, who, "arith.div.interpret_remainder", rq, ans, fmt.Sprintf("g5-repair-%d", idx), 2)
			if rr["correct"] != true {
				t.Fatalf("repair %d expected correct, got %v", idx, rr)
			}
		}
		h = reboot()
		qsAfterRepair := decisionPractice(t, h, who, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=2&focus=crates_extra&seed=7215")
		fullAfter, _ := parseCratesFullAndTotal(t, qsAfterRepair[0])
		rFirstFresh := submitStudyJSON(t, h, who, topic, qsAfterRepair[0], strconv.Itoa(fullAfter), "g5-first-after-repair", 2)
		if rFirstFresh["correct"] != false || rFirstFresh["halted"] == true {
			t.Fatalf("first fresh miss after completed repair must not halt: %v", rFirstFresh)
		}

		// Direct evidence protection: a directly placement-cleared prerequisite is never demoted.
		whoDirect := h.profile(t, true)
		seedProvisionalPrereqs(t, h, whoDirect.ID, prereqs, 0.1)
		now := time.Now().UTC()
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:       whoDirect.ID,
			ConceptID:       "arith.div.interpret_remainder",
			Status:          "PRACTICING",
			WeaknessScore:   0.1,
			PlacementSeeded: true,
			IsProvisional:   false,
			Attempts:        1,
			Streak:          1,
			LastAttempted:   &now,
			SM2EFactor:      2.5,
		}); err != nil {
			t.Fatal(err)
		}
		qsd := distinctCrates(whoDirect, 7203)
		f1, _ := parseCratesFullAndTotal(t, qsd[0])
		f2, _ := parseCratesFullAndTotal(t, qsd[1])
		submitStudyJSON(t, h, whoDirect, topic, qsd[0], strconv.Itoa(f1), "g1-dir-1", 2)
		submitStudyJSON(t, h, whoDirect, topic, qsd[1], strconv.Itoa(f2), "g1-dir-2", 2)
		pDir, _ := h.db.GetProgress(whoDirect.ID, "arith.div.interpret_remainder")
		if pDir == nil || pDir.Status != "PRACTICING" || pDir.WeaknessScore > 0.15 {
			t.Fatalf("direct placement evidence was overwritten: %+v", pDir)
		}
	})

	t.Run("G1_ambiguous_guesses_and_non_isolating_misses_preserve_halt_without_demotion", func(t *testing.T) {
		h, _ := durableFixture(t, true)

		assertNoPrereqDemotion := func(name, cid string, kp int, pSeed []string, items [2]struct{ q, exp, ans string }) {
			t.Helper()
			who := h.profile(t, true)
			seedProvisionalPrereqs(t, h, who.ID, pSeed, 0.1)
			for idx, it := range items {
				h.app.eng.SetStudyAnchorBatch(who.ID, cid, map[string]engine.Anchor{
					it.q: {
						Answer:         it.exp,
						Explanation:    "Check the steps.",
						SkillDemand:    h.app.eng.Grade4ProblemSkillDemand(cid, kp, generator.Problem{Question: it.q, Answer: it.exp, KPOrdinal: kp}),
						HasSkillDemand: true,
					},
				})
				res := submitStudyJSON(t, h, who, cid, it.q, it.ans, fmt.Sprintf("g1-nodem-%s-%d", name, idx+1), kp)
				if res["correct"] != false {
					t.Fatalf("%s miss %d unexpectedly graded correct: %v", name, idx+1, res)
				}
				if idx == 1 {
					if res["halted"] != true {
						t.Fatalf("%s miss 2 must preserve halt, got %v", name, res)
					}
					if blocked, ok := res["blocked_prerequisites"].([]any); ok && len(blocked) > 0 {
						t.Fatalf("%s miss 2 must not block prerequisites, got %v", name, blocked)
					}
				}
			}
			for _, pid := range pSeed {
				p, _ := h.db.GetProgress(who.ID, pid)
				if p == nil || p.Status != "PRACTICING" || p.WeaknessScore > 0.15 {
					t.Fatalf("%s falsely demoted %s: %+v", name, pid, p)
				}
			}
			rem, _ := h.db.GetRemedialQueue(who.ID)
			if len(rem) != 0 {
				t.Fatalf("%s falsely enqueued remedial %v", name, rem)
			}
		}

		// 1. arith.add.four_digit KP3 estimates answered with exact sums must NOT lock arith.add.triple.
		assertNoPrereqDemotion("four_digit_kp3_estimate_exact_sums", "arith.add.four_digit", 3,
			[]string{"arith.add.triple"},
			[2]struct{ q, exp, ans string }{
				{"Round each number to the nearest hundred. About how much is 2273 + 6130 altogether? (enter a number)", "8400", "8403"},
				{"Round each number to the nearest hundred. About how much is 6842 + 3697 altogether? (enter a number)", "10500", "10539"},
			})

		// 2. geo.basic.angles circle turns must NOT lock geo.basic.points_lines.
		assertNoPrereqDemotion("angles_circle_turns", "geo.basic.angles", 3,
			[]string{"geo.basic.points_lines"},
			[2]struct{ q, exp, ans string }{
				{"A compass needle turns through 2/3 of a full 360-degree circle. How many degrees did it turn?", "240 degrees", "120 degrees"},
				{"A spinner arrow turns through 3/8 of a full 360-degree circle. How many degrees did it turn?", "135 degrees", "45 degrees"},
			})

		// 3. arith.mult.tables off-by-one slips on 9x6 and 9x3 must NOT lock 2s/5s/10s or mult.concept.
		assertNoPrereqDemotion("mult_tables_off_by_one", "arith.mult.tables", 1,
			[]string{"arith.mult.2_5_10", "arith.mult.concept"},
			[2]struct{ q, exp, ans string }{
				{`\(9 \times 6 = ?\)`, "54", "53"},
				{`\(9 \times 3 = ?\)`, "27", "26"},
			})

		// 4. arith.add.triple rounded-hundreds answers on non-carrying sums must NOT lock single or double addition.
		assertNoPrereqDemotion("add_triple_rounded_hundreds", "arith.add.triple", 1,
			[]string{"arith.add.single", "arith.add.double", "arith.add.carry"},
			[2]struct{ q, exp, ans string }{
				{"What is 441 + 337? (enter a number)", "778", "700"},
				{"What is 102 + 203? (enter a number)", "305", "300"},
			})

		// 5. stat.data.line_plot arbitrary guesses 999/999 must NOT lock frac.basics.number_line or mixed ops.
		whoLP := h.profile(t, true)
		lpPrereqs := []string{"frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub"}
		seedProvisionalPrereqs(t, h, whoLP.ID, lpPrereqs, 0.1)
		qsLP := decisionPractice(t, h, whoLP, "/api/lessons/stat.data.line_plot/practice?count=2&kp_ordinal=1&seed=7251")
		if len(qsLP) < 2 {
			t.Fatalf("expected 2 line plot KP1 prompts, got %v", qsLP)
		}
		submitStudyJSON(t, h, whoLP, "stat.data.line_plot", qsLP[0], "999", "g1-lp-1", 1)
		rLP2 := submitStudyJSON(t, h, whoLP, "stat.data.line_plot", qsLP[1], "999", "g1-lp-2", 1)
		if rLP2["halted"] != true {
			t.Fatalf("line plot miss 2 must preserve halt, got %v", rLP2)
		}
		for _, pid := range lpPrereqs {
			pu, _ := h.db.GetProgress(whoLP.ID, pid)
			if pu == nil || pu.Status != "PRACTICING" || pu.WeaknessScore > 0.15 {
				t.Fatalf("line plot 999/999 guess falsely demoted %s: %+v", pid, pu)
			}
		}

		// 6. Non-distinct repeated question on crates_extra must NOT lock even with full-crates answer.
		whoSame := h.profile(t, true)
		seedProvisionalPrereqs(t, h, whoSame.ID, prereqs, 0.1)
		qSame := decisionPractice(t, h, whoSame, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=2&focus=crates_extra&seed=7252")[0]
		fullSame, _ := parseCratesFullAndTotal(t, qSame)
		submitStudyJSON(t, h, whoSame, topic, qSame, strconv.Itoa(fullSame), "g1-same-1", 2)
		submitStudyJSON(t, h, whoSame, topic, qSame, strconv.Itoa(fullSame), "g1-same-2", 2)
		pSame, _ := h.db.GetProgress(whoSame.ID, "arith.div.interpret_remainder")
		if pSame == nil || pSame.Status != "PRACTICING" || pSame.WeaknessScore > 0.15 {
			t.Fatalf("identical repeated prompt must not trigger two-distinct-response lock: %+v", pSame)
		}

		// Fresh fixture so per-host guest creation rate limit stays untouched.
		h, _ = durableFixture(t, true)

		// A new surface or order of addends alone is not fresh evidence.
		assertNoPrereqDemotion("two_loads_same_division", topic, 2, prereqs,
			[2]struct{ q, exp, ans string }{
				{"Two boats bring 20 fish and 15 fish. Crew members pack 6 fish into each crate. How many crates are needed to pack ALL of the fish?", "6", "5"},
				{"Two boats bring 19 fish and 16 fish. Crew members pack 6 fish into each crate. How many crates are needed to pack ALL of the fish?", "6", "5"},
			})
		assertNoPrereqDemotion("swapped_addends", "arith.add.triple", 1, []string{"arith.add.single", "arith.add.double", "arith.add.carry"},
			[2]struct{ q, exp, ans string }{
				{"128 + 115 = ?", "243", "233"},
				{"115 + 128 = ?", "243", "233"},
			})

		// 7. arith.add.carry non-concordant proximity slips (-7 and +1) must NOT lock arith.add.double.
		assertNoPrereqDemotion("add_carry_proximity_slips", "arith.add.carry", 1,
			[]string{"arith.add.double"},
			[2]struct{ q, exp, ans string }{
				{"What is 28 + 96? (enter a number)", "124", "117"},
				{"What is 43 + 97? (enter a number)", "140", "141"},
			})

		// 8. arith.add.four_digit no-trade sums (-530 and +870) must NOT lock arith.add.triple.
		assertNoPrereqDemotion("four_digit_no_trade_arbitrary_multiples_of_10", "arith.add.four_digit", 1,
			[]string{"arith.add.triple"},
			[2]struct{ q, exp, ans string }{
				{"What is 4461 + 3124? (enter a number)", "7585", "7055"},
				{"What is 3868 + 1131? (enter a number)", "4999", "5869"},
			})

		// 9. arith.add.triple hundred-trade-only sums answered -10 must NOT lock arith.add.carry,
		// while omitting the actual traded hundred (-100) DOES isolate arith.add.carry alone.
		assertNoPrereqDemotion("add_triple_wrong_carry_column", "arith.add.triple", 1,
			[]string{"arith.add.single", "arith.add.double", "arith.add.carry"},
			[2]struct{ q, exp, ans string }{
				{"What is 174 + 451? (enter a number)", "625", "615"},
				{"What is 131 + 477? (enter a number)", "608", "598"},
			})
		whoRealCarry := h.profile(t, true)
		seedProvisionalPrereqs(t, h, whoRealCarry.ID, []string{"arith.add.single", "arith.add.double", "arith.add.carry"}, 0.1)
		for idx, it := range [2]struct{ q, exp, ans string }{
			{"What is 174 + 451? (enter a number)", "625", "525"},
			{"What is 131 + 477? (enter a number)", "608", "508"},
		} {
			h.app.eng.SetStudyAnchorBatch(whoRealCarry.ID, "arith.add.triple", map[string]engine.Anchor{
				it.q: {Answer: it.exp, Explanation: "Trade 10 tens for 1 hundred.", HasSkillDemand: true, SkillDemand: []string{"arith.add.carry", "arith.add.double"}},
			})
			submitStudyJSON(t, h, whoRealCarry, "arith.add.triple", it.q, it.ans, fmt.Sprintf("g1-realcarry-%d", idx+1), 1)
		}
		if pC, _ := h.db.GetProgress(whoRealCarry.ID, "arith.add.carry"); pC == nil || pC.Status != "LEARNING" {
			t.Fatalf("expected actual omitted-hundred carry to demote arith.add.carry, got %+v", pC)
		}
		for _, okID := range []string{"arith.add.single", "arith.add.double"} {
			if pU, _ := h.db.GetProgress(whoRealCarry.ID, okID); pU == nil || pU.Status != "PRACTICING" {
				t.Fatalf("omitted-hundred carry must not demote %s: %+v", okID, pU)
			}
		}

		// 10. arith.sub.zeros wrong-direction (-100) must NOT lock arith.sub.borrow.
		assertNoPrereqDemotion("sub_zeros_wrong_direction", "arith.sub.zeros", 1,
			[]string{"arith.sub.borrow", "arith.place.hundreds"},
			[2]struct{ q, exp, ans string }{
				{"What is 400 - 125? (enter a number)", "275", "175"},
				{"What is 500 - 136? (enter a number)", "364", "264"},
			})

		// 11. arith.div.interpret_remainder full quotient on needs-extra shows division succeeded
		// and must NOT demote arith.div.remainder.
		assertNoPrereqDemotion("interpret_remainder_full_quotient_keeps_division", "arith.div.interpret_remainder", 1,
			[]string{"arith.div.concept", "arith.div.basic", "arith.div.remainder"},
			[2]struct{ q, exp, ans string }{
				{"29 students ride in vans that hold 4 students each. How many vans are needed?", "8", "7"},
				{"35 campers ride in boats that hold 6 campers each. How many boats are needed?", "6", "5"},
			})
	})

	t.Run("G2_shadow_ledger_precision_no_inflation_and_course_sweep_contrasts", func(t *testing.T) {
		h, reboot := durableFixture(t, true)

		// 1. add_mul kit problem + replay across restart.
		whoKit := h.profile(t, true)
		seedProvisionalPrereqs(t, h, whoKit.ID, prereqs, 0.1)
		qs := decisionPractice(t, h, whoKit, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=1&focus=add_mul&seed=7301")
		subtotal, total := parseKitSubtotalAndTotal(t, qs[0])
		r1 := submitStudyJSON(t, h, whoKit, topic, qs[0], strconv.Itoa(total), "g2-kit-1", 1)
		if r1["correct"] != true {
			t.Fatalf("expected correct add_mul answer, got %v", r1)
		}
		h = reboot()
		rReplay := submitStudyJSON(t, h, whoKit, topic, qs[0], strconv.Itoa(total), "g2-kit-1", 1)
		if rReplay["correct"] != true {
			t.Fatalf("expected replayed correct response, got %v", rReplay)
		}
		for _, unexercised := range []string{"arith.div.interpret_remainder", "arith.sub.borrow", "arith.sub.zeros"} {
			acc, _ := h.db.AccountOf(whoKit.ID, unexercised, 0)
			if acc.RetainedUnits != 0 {
				t.Fatalf("unexercised %s got %d units on add_mul", unexercised, acc.RetainedUnits)
			}
		}
		target, other := "arith.mult.double", "arith.mult.tables"
		if subtotal < 10 {
			target, other = other, target
		}
		for skill, want := range map[string]int64{target: engine.Grade4ShadowUnitPerSkill, other: 0} {
			acc, err := h.db.AccountOf(whoKit.ID, skill, 0)
			if err != nil || acc.RetainedUnits != want {
				t.Fatalf("kit %q: %s expected %d units, got %d (%v)", qs[0], skill, want, acc.RetainedUnits, err)
			}
		}
		for _, pid := range prereqs {
			p, _ := h.db.GetProgress(whoKit.ID, pid)
			if p == nil || p.Status != "PRACTICING" || p.WeaknessScore > 0.15 || p.NextReviewDue != nil {
				t.Fatalf("correct control altered %s: %+v", pid, p)
			}
		}
		attempts, _ := h.db.GetAttemptsForStudent(whoKit.ID)
		if len(attempts) != 1 {
			t.Fatalf("expected 1 persisted attempt after replay, got %d", len(attempts))
		}

		// 2. Survey question and whole-number bar graph must never credit mixed addition or fractional number line.
		for _, focus := range []string{"survey_question", "bar_graph"} {
			who := decisionLearner(t, h, "stat.data.line_plot")
			q := decisionPractice(t, h, who, "/api/lessons/stat.data.line_plot/practice?count=1&kp_ordinal=4&focus="+focus+"&seed=7310")[0]
			ans := anchorAnswerFor(t, h, who.ID, "stat.data.line_plot", q)
			res := submitStudyJSON(t, h, who, "stat.data.line_plot", q, ans, "g2-"+focus, 4)
			if res["correct"] != true {
				t.Fatalf("%s expected correct, got %v", focus, res)
			}
			for _, bad := range []string{"frac.mixed.add", "frac.mixed.sub", "frac.basics.number_line"} {
				acc, _ := h.db.AccountOf(who.ID, bad, 0)
				if acc.RetainedUnits != 0 {
					t.Fatalf("%s falsely credited %s with %d units", focus, bad, acc.RetainedUnits)
				}
			}
		}

		// KP1 includes both reading a fractional tick and simply counting
		// all the X marks. Check the actual served form, then force both
		// directions on the same plot as a deterministic regression.
		const lp = "stat.data.line_plot"
		const plot = "Line plot (ribbon strips in feet, scale 0 to 1 by 1/8): 2/8: XX | 3/8: XXX. "
		for _, item := range []struct{ question, answer string }{
			{},
			{plot + "How many strips measure exactly 3/8 foot? (enter a number)", "3"},
			{plot + "How many strips are shown on the line plot in all? (enter a number)", "5"},
		} {
			student := decisionLearner(t, h, lp)
			q, key := item.question, item.answer
			if q == "" {
				q = decisionPractice(t, h, student, "/api/lessons/"+lp+"/practice?count=1&kp_ordinal=1&seed=7320")[0]
				key = anchorAnswerFor(t, h, student.ID, lp, q)
			} else {
				h.app.eng.SetStudyAnchorBatch(student.ID, lp, map[string]engine.Anchor{q: {Answer: key}})
			}
			res := submitStudyJSON(t, h, student, lp, q, key, "g2-lp1", 1)
			if res["correct"] != true {
				t.Fatalf("line plot control not scored correct: %s", q)
			}
			want := engine.Grade4ShadowUnitPerSkill
			if strings.Contains(q, "shown on the line plot in all") {
				want = 0
			}
			for skill, units := range map[string]int64{"frac.basics.number_line": want, "frac.mixed.add": 0} {
				acc, err := h.db.AccountOf(student.ID, skill, 0)
				if err != nil || acc.RetainedUnits != units {
					t.Fatalf("plot %q gave %s %d units, want %d (%v)", q, skill, acc.RetainedUnits, units, err)
				}
			}
		}

		// Keep the separate contexts below independent of the plot profiles
		// and within the normal per-host limit for guest creation.
		h, _ = durableFixture(t, true)
		// 4. Metric conversion KP1/KP3 must never credit arith.time.elapsed.
		whoMetric := decisionLearner(t, h, "prealg.measure.convert")
		qMet := decisionPractice(t, h, whoMetric, "/api/lessons/prealg.measure.convert/practice?count=1&kp_ordinal=1&seed=7330")[0]
		ansMet := anchorAnswerFor(t, h, whoMetric.ID, "prealg.measure.convert", qMet)
		submitStudyJSON(t, h, whoMetric, "prealg.measure.convert", qMet, ansMet, "g2-met", 1)
		accTime, _ := h.db.AccountOf(whoMetric.ID, "arith.time.elapsed", 0)
		if accTime.RetainedUnits != 0 {
			t.Fatalf("metric conversion falsely credited arith.time.elapsed with %d units", accTime.RetainedUnits)
		}

		// 5. Equation selection (KP 4) must not credit subtraction or remainder execution.
		whoEq := decisionLearner(t, h, topic)
		qEq := decisionPractice(t, h, whoEq, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=4&seed=7340")[0]
		ansEq := anchorAnswerFor(t, h, whoEq.ID, topic, qEq)
		submitStudyJSON(t, h, whoEq, topic, qEq, ansEq, "g2-eq", 4)
		for _, bad := range []string{"arith.sub.borrow", "arith.sub.zeros", "arith.div.interpret_remainder", "arith.mult.double"} {
			acc, _ := h.db.AccountOf(whoEq.ID, bad, 0)
			if acc.RetainedUnits != 0 {
				t.Fatalf("equation selection falsely credited %s with %d units", bad, acc.RetainedUnits)
			}
		}

		// 6. Crates exact fit vs crates with leftovers.
		whoExact := decisionLearner(t, h, topic)
		qExact := decisionPractice(t, h, whoExact, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=2&focus=crates_exact&seed=7350")[0]
		ansExact := anchorAnswerFor(t, h, whoExact.ID, topic, qExact)
		submitStudyJSON(t, h, whoExact, topic, qExact, ansExact, "g2-exact", 2)
		if acc, _ := h.db.AccountOf(whoExact.ID, "arith.div.interpret_remainder", 0); acc.RetainedUnits != 0 {
			t.Fatalf("exact-fit crates falsely credited arith.div.interpret_remainder with %d units", acc.RetainedUnits)
		}
		if acc, _ := h.db.AccountOf(whoExact.ID, "arith.sub.borrow", 0); acc.RetainedUnits != 0 {
			t.Fatalf("exact-fit crates falsely credited arith.sub.borrow with %d units", acc.RetainedUnits)
		}

		whoExtra := decisionLearner(t, h, topic)
		qExtra := decisionPractice(t, h, whoExtra, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=2&focus=crates_extra&seed=7351")[0]
		ansExtra := anchorAnswerFor(t, h, whoExtra.ID, topic, qExtra)
		submitStudyJSON(t, h, whoExtra, topic, qExtra, ansExtra, "g2-extra", 2)
		if acc, _ := h.db.AccountOf(whoExtra.ID, "arith.div.interpret_remainder", 0); acc.RetainedUnits != engine.Grade4ShadowUnitPerSkill {
			t.Fatalf("extra-crate problem expected %d units on arith.div.interpret_remainder, got %d", engine.Grade4ShadowUnitPerSkill, acc.RetainedUnits)
		}
		if acc, _ := h.db.AccountOf(whoExtra.ID, "arith.sub.borrow", 0); acc.RetainedUnits != 0 {
			t.Fatalf("extra-crate problem falsely credited arith.sub.borrow with %d units", acc.RetainedUnits)
		}

		// 7. Money spent vs money remaining (KP 3 amount_used vs amount_left).
		whoSpent := decisionLearner(t, h, topic)
		qSpent := decisionPractice(t, h, whoSpent, "/api/lessons/"+topic+"/practice?count=1&kp_ordinal=3&focus=amount_used&seed=7360")[0]
		ansSpent := anchorAnswerFor(t, h, whoSpent.ID, topic, qSpent)
		submitStudyJSON(t, h, whoSpent, topic, qSpent, ansSpent, "g2-spent", 3)
		for _, bad := range []string{"arith.sub.zeros", "arith.sub.borrow", "arith.div.interpret_remainder"} {
			if acc, _ := h.db.AccountOf(whoSpent.ID, bad, 0); acc.RetainedUnits != 0 {
				t.Fatalf("amount_used falsely credited %s with %d units", bad, acc.RetainedUnits)
			}
		}

		// 8. Addition without a trade vs with a trade (arith.add.triple).
		whoNoTrade := decisionLearner(t, h, "arith.add.triple")
		qNoTrade := `\(231 + 145 = ?\)`
		h.app.eng.SetStudyAnchorBatch(whoNoTrade.ID, "arith.add.triple", map[string]engine.Anchor{
			qNoTrade: {
				Answer:         "376",
				Explanation:    "231 + 145 = 376",
				SkillDemand:    h.app.eng.Grade4ProblemSkillDemand("arith.add.triple", 1, generator.Problem{Question: qNoTrade, Answer: "376", Facts: map[string]string{"a": "231", "b": "145"}}),
				HasSkillDemand: true,
			},
		})
		submitStudyJSON(t, h, whoNoTrade, "arith.add.triple", qNoTrade, "376", "g2-notrade", 1)
		if acc, _ := h.db.AccountOf(whoNoTrade.ID, "arith.add.carry", 0); acc.RetainedUnits != 0 {
			t.Fatalf("no-trade 231+145 falsely credited arith.add.carry with %d units", acc.RetainedUnits)
		}
		if acc, _ := h.db.AccountOf(whoNoTrade.ID, "arith.add.double", 0); acc.RetainedUnits != engine.Grade4ShadowUnitPerSkill {
			t.Fatalf("no-trade 231+145 expected %d on arith.add.double, got %d", engine.Grade4ShadowUnitPerSkill, acc.RetainedUnits)
		}

		whoTrade := decisionLearner(t, h, "arith.add.triple")
		qTrade := `\(278 + 145 = ?\)`
		h.app.eng.SetStudyAnchorBatch(whoTrade.ID, "arith.add.triple", map[string]engine.Anchor{
			qTrade: {
				Answer:         "423",
				Explanation:    "278 + 145 = 423",
				SkillDemand:    h.app.eng.Grade4ProblemSkillDemand("arith.add.triple", 1, generator.Problem{Question: qTrade, Answer: "423", Facts: map[string]string{"a": "278", "b": "145"}}),
				HasSkillDemand: true,
			},
		})
		submitStudyJSON(t, h, whoTrade, "arith.add.triple", qTrade, "423", "g2-trade", 1)
		if acc, _ := h.db.AccountOf(whoTrade.ID, "arith.add.carry", 0); acc.RetainedUnits != engine.Grade4ShadowUnitPerSkill {
			t.Fatalf("trade 278+145 expected %d on arith.add.carry, got %d", engine.Grade4ShadowUnitPerSkill, acc.RetainedUnits)
		}

		// 9. Interim-review sibling guards (no blanket fallback leaks + direction/punctuation/scale accuracy).
		for _, tc := range []struct {
			name      string
			concept   string
			kp        int
			problem   generator.Problem
			wantAny   []string
			forbidAll []string
		}{
			{
				name:      "equal_groups_no_triple_add",
				concept:   "arith.mult.concept",
				kp:        1,
				problem:   generator.Problem{Question: "There are 6 groups of 9 stars. How many stars in all?", Answer: "54"},
				forbidAll: []string{"arith.add.triple", "arith.add.carry"},
			},
			{
				name:      "division_sharing_no_triple_add",
				concept:   "arith.div.concept",
				kp:        1,
				problem:   generator.Problem{Question: "28 lights are shared equally across 7 rows. How many lights per row?", Answer: "4"},
				wantAny:   []string{"arith.mult.concept"},
				forbidAll: []string{"arith.add.triple"},
			},
			{
				name:      "place_tens_no_addition",
				concept:   "arith.place.tens",
				kp:        1,
				problem:   generator.Problem{Question: "In the number 76, what is the value of the digit 7? (enter a number)", Answer: "70"},
				forbidAll: []string{"arith.add.double", "arith.add.single"},
			},
			{
				name:      "symmetry_letter_O_no_polygon_classes",
				concept:   "geo.transform.symmetry",
				kp:        2,
				problem:   generator.Problem{Question: "How many lines of symmetry does the tall block letter O have?", Answer: "2"},
				forbidAll: []string{"geo.triangle.types", "geo.quad.types"},
			},
			{
				name:      "mixed_convert_improper_to_mixed_kp2",
				concept:   "frac.mixed.convert",
				kp:        2,
				problem:   generator.Problem{Question: "Convert 37/6 to a mixed number.", Answer: "6 1/6"},
				wantAny:   []string{"arith.div.remainder"},
				forbidAll: []string{"arith.mult.tables"},
			},
			{
				name:      "compare_areas_given_equal_perimeter_single_digit_uses_tables_not_double",
				concept:   "geo.quad.area",
				kp:        2,
				problem:   generator.Problem{Question: "Two gardens have equal perimeter of 24 m: 8 m by 4 m and 7 m by 5 m. What is the difference between their areas in square meters?", Answer: "3", Facts: map[string]string{"shape": "fixed_perimeter", "l1": "8", "w1": "4", "l2": "7", "w2": "5"}},
				wantAny:   []string{"arith.mult.tables"},
				forbidAll: []string{"geo.quad.perimeter", "arith.mult.double"},
			},
			{
				name:      "mult_tables_7x9_abstains_from_2_5_10",
				concept:   "arith.mult.tables",
				kp:        1,
				problem:   generator.Problem{Question: `\(7 \times 9 = ?\)`, Answer: "63", Facts: map[string]string{"a": "7", "b": "9"}},
				forbidAll: []string{"arith.mult.2_5_10", "arith.mult.concept"},
			},
			{
				name:      "mult_tables_5x8_credits_2_5_10",
				concept:   "arith.mult.tables",
				kp:        1,
				problem:   generator.Problem{Question: `\(5 \times 8 = ?\)`, Answer: "40", Facts: map[string]string{"a": "5", "b": "8"}},
				wantAny:   []string{"arith.mult.2_5_10"},
				forbidAll: []string{"arith.mult.concept"},
			},
			{
				name:      "estimate_sum_no_exact_triple_add",
				concept:   "arith.estimate.sum",
				kp:        1,
				problem:   generator.Problem{Question: "Round 7,213 and 1,170 to the nearest hundred, then add to estimate.", Answer: "8400"},
				wantAny:   []string{"arith.round.hundreds"},
				forbidAll: []string{"arith.add.triple", "arith.add.four_digit"},
			},
			{
				name:      "four_digit_kp3_estimate_no_exact_triple_add",
				concept:   "arith.add.four_digit",
				kp:        3,
				problem:   generator.Problem{Question: "Round each number to the nearest hundred. About how much is 8500 + 5313 altogether? (enter a number)", Answer: "13800", Facts: map[string]string{"a": "8500", "b": "5313"}},
				wantAny:   []string{"arith.round.hundreds"},
				forbidAll: []string{"arith.add.triple", "arith.add.carry"},
			},
			{
				name:      "trade_count_no_exact_triple_add",
				concept:   "arith.add.four_digit",
				kp:        2,
				problem:   generator.Problem{Question: "In 4,875 + 2,348, how many columns require a trade?", Answer: "3", Facts: map[string]string{"a": "4875", "b": "2348"}},
				wantAny:   []string{"arith.add.carry"},
				forbidAll: []string{"arith.add.triple"},
			},
			{
				name:      "hours_to_minutes_no_elapsed_time_no_qmark_div",
				concept:   "prealg.measure.convert",
				kp:        2,
				problem:   generator.Problem{Question: "Convert 3 hours to minutes? (enter a number)", Answer: "180", Facts: map[string]string{"kind": "cust_time_direct", "from": "hr", "factor": "60"}},
				wantAny:   []string{"arith.mult.double"},
				forbidAll: []string{"arith.time.elapsed", "arith.div.basic"},
			},
			{
				name:      "bar_graph_scale_not_operand",
				concept:   "stat.data.line_plot",
				kp:        4,
				problem:   generator.Problem{Question: "A bar graph uses a scale of 2. How many more books were read on Monday (16 books on Monday) than Tuesday (12 books on Tuesday)?", Answer: "4", Facts: map[string]string{"kind": "bar_diff"}},
				wantAny:   []string{"arith.sub.double"},
				forbidAll: []string{"frac.mixed.add", "frac.basics.number_line", "arith.sub.borrow"},
			},
		} {
			got := h.app.eng.Grade4ProblemSkillDemand(tc.concept, tc.kp, tc.problem)
			gotSet := map[string]bool{}
			for _, id := range got {
				gotSet[id] = true
			}
			for _, want := range tc.wantAny {
				if !gotSet[want] {
					t.Errorf("%s: missing expected skill %s in %v", tc.name, want, got)
				}
			}
			for _, bad := range tc.forbidAll {
				if gotSet[bad] {
					t.Errorf("%s: forbidden skill %s appeared in %v", tc.name, bad, got)
				}
			}
		}

		// 10. Real generated-form and later-section shadow checks (no hand-authored stand-ins).
		reg := generator.NewRegistry()
		genall.Register(reg)
		hasSkill := func(list []string, id string) bool {
			for _, x := range list {
				if x == id {
					return true
				}
			}
			return false
		}

		// Generated arith.add.four_digit KP 3 estimate.
		foundFourDigitEst := false
		for seed := int64(9001); seed < 9020; seed++ {
			p, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Grade4: true, KPOrdinal: 3, Seed: seed, Difficulty: 0.6})
			if err == nil && p.Question != "" {
				foundFourDigitEst = true
				got := h.app.eng.Grade4ProblemSkillDemand("arith.add.four_digit", 3, p)
				if hasSkill(got, "arith.add.triple") || hasSkill(got, "arith.add.carry") || !hasSkill(got, "arith.round.hundreds") {
					t.Fatalf("generated arith.add.four_digit KP3 estimate bad demand: q=%q got=%v", p.Question, got)
				}
				break
			}
		}
		if !foundFourDigitEst {
			t.Fatalf("did not generate arith.add.four_digit KP3 estimate")
		}

		// Generated geo.basic.angles KP 3 forward and reverse circle turns must NOT credit geo.basic.points_lines.
		seenTurnDir := map[string]bool{}
		for seed := int64(9100); seed < 9180 && len(seenTurnDir) < 2; seed++ {
			p, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Grade4: true, KPOrdinal: 3, Seed: seed, Difficulty: 0.6})
			if err != nil {
				continue
			}
			dir := p.Facts["direction"]
			if dir != "forward" && dir != "reverse" {
				continue
			}
			seenTurnDir[dir] = true
			got := h.app.eng.Grade4ProblemSkillDemand("geo.basic.angles", 3, p)
			if hasSkill(got, "geo.basic.points_lines") {
				t.Fatalf("generated circle turn (%s) falsely credited geo.basic.points_lines: q=%q got=%v", dir, p.Question, got)
			}
		}
		if !seenTurnDir["forward"] || !seenTurnDir["reverse"] {
			t.Fatalf("did not see both forward and reverse generated circle turns: %v", seenTurnDir)
		}

		// Generated frac.mixed.sub (including borrow) must NEVER credit frac.mixed.add.
		for seed := int64(9200); seed < 9230; seed++ {
			p, err := reg.GenerateContext("frac.mixed.sub", generator.GeneratorContext{Grade4: true, KPOrdinal: 2, Seed: seed, Difficulty: 0.7})
			if err != nil {
				continue
			}
			got := h.app.eng.Grade4ProblemSkillDemand("frac.mixed.sub", 2, p)
			if hasSkill(got, "frac.mixed.add") || !hasSkill(got, "frac.sub.same") {
				t.Fatalf("generated frac.mixed.sub bad demand: q=%q got=%v", p.Question, got)
			}
		}

		// Generated frac.ops.compare same-numerator vs cross-denominator equivalence.
		seenSameNum, seenEquiv := false, false
		for seed := int64(9300); seed < 9500 && (!seenSameNum || !seenEquiv); seed++ {
			p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{Grade4: true, KPOrdinal: 1, Seed: seed, Difficulty: 0.55})
			if err != nil {
				continue
			}
			got := h.app.eng.Grade4ProblemSkillDemand("frac.ops.compare", 1, p)
			if p.Facts["a_num"] != "" && p.Facts["a_num"] == p.Facts["b_num"] {
				seenSameNum = true
				if hasSkill(got, "frac.basics.equivalent") {
					t.Fatalf("same-numerator compare falsely credited frac.basics.equivalent: q=%q got=%v", p.Question, got)
				}
			} else if hasSkill(got, "frac.basics.equivalent") {
				seenEquiv = true
			}
		}
		if !seenSameNum || !seenEquiv {
			t.Fatalf("expected both same-numerator (%v) and equivalence (%v) generated frac.ops.compare items", seenSameNum, seenEquiv)
		}

		// Generated geo.quad.area KP 2: fixed_perimeter single-digit vs fixed_area direction.
		seenSingleFP, seenFA := false, false
		for seed := int64(9600); seed < 9900 && (!seenSingleFP || !seenFA); seed++ {
			p, err := reg.GenerateContext("geo.quad.area", generator.GeneratorContext{Grade4: true, KPOrdinal: 2, Seed: seed, Difficulty: 0.5})
			if err != nil {
				continue
			}
			got := h.app.eng.Grade4ProblemSkillDemand("geo.quad.area", 2, p)
			if p.Facts["shape"] == "fixed_perimeter" {
				l1, _ := strconv.Atoi(p.Facts["l1"])
				w1, _ := strconv.Atoi(p.Facts["w1"])
				l2, _ := strconv.Atoi(p.Facts["l2"])
				w2, _ := strconv.Atoi(p.Facts["w2"])
				if l1 < 10 && w1 < 10 && l2 < 10 && w2 < 10 {
					seenSingleFP = true
					if hasSkill(got, "arith.mult.double") || hasSkill(got, "geo.quad.perimeter") || !hasSkill(got, "arith.mult.tables") {
						t.Fatalf("single-digit fixed_perimeter area bad demand: q=%q facts=%v got=%v", p.Question, p.Facts, got)
					}
				}
			}
			if p.Facts["shape"] == "fixed_area" {
				seenFA = true
				if !hasSkill(got, "geo.quad.perimeter") || hasSkill(got, "arith.mult.double") || hasSkill(got, "arith.mult.tables") {
					t.Fatalf("fixed_area perimeter contrast bad demand: q=%q got=%v", p.Question, got)
				}
			}
		}
		if !seenSingleFP || !seenFA {
			t.Fatalf("expected both single-digit fixed_perimeter (%v) and fixed_area (%v) items", seenSingleFP, seenFA)
		}

		// Generated arith.dec.add KP 3: add_cross_one_story AND add_cross_one_bare must both carry full demand.
		seenStory, seenBare := false, false
		for seed := int64(10000); seed < 10200 && (!seenStory || !seenBare); seed++ {
			p, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{Grade4: true, KPOrdinal: 3, Seed: seed, Difficulty: 0.7})
			if err != nil {
				continue
			}
			got := h.app.eng.Grade4ProblemSkillDemand("arith.dec.add", 3, p)
			if p.Facts["kind"] == "add_cross_one_story" {
				seenStory = true
				if !hasSkill(got, "frac.basics.equivalent") || !hasSkill(got, "frac.add.same") || !hasSkill(got, "arith.dec.intro") {
					t.Fatalf("add_cross_one_story missed demand: q=%q got=%v", p.Question, got)
				}
			}
			if p.Facts["kind"] == "add_cross_one_bare" {
				seenBare = true
				if !hasSkill(got, "frac.basics.equivalent") || !hasSkill(got, "frac.add.same") || !hasSkill(got, "arith.dec.intro") {
					t.Fatalf("add_cross_one_bare missed demand: q=%q got=%v", p.Question, got)
				}
			}
		}
		if !seenStory || !seenBare {
			t.Fatalf("expected both add_cross_one_story (%v) and add_cross_one_bare (%v)", seenStory, seenBare)
		}

		// Real generated stat.data.line_plot KP 4 bar_more without val1/val2 in Facts.
		seenBarMore := false
		for seed := int64(10300); seed < 10500 && !seenBarMore; seed++ {
			p, err := reg.GenerateContext("stat.data.line_plot", generator.GeneratorContext{Grade4: true, KPOrdinal: 4, Seed: seed, Difficulty: 0.5})
			if err != nil || p.Facts["kind"] != "bar_more" {
				continue
			}
			seenBarMore = true
			got := h.app.eng.Grade4ProblemSkillDemand("stat.data.line_plot", 4, p)
			if hasSkill(got, "frac.mixed.add") || hasSkill(got, "frac.basics.number_line") {
				t.Fatalf("real bar_more falsely credited fraction skills: q=%q got=%v", p.Question, got)
			}
			if !hasSkill(got, "arith.sub.double") && !hasSkill(got, "arith.sub.borrow") && !hasSkill(got, "arith.sub.zeros") && !hasSkill(got, "arith.sub.single") {
				t.Fatalf("real bar_more without val1/val2 missed subtraction demand: q=%q facts=%v got=%v", p.Question, p.Facts, got)
			}
		}
		if !seenBarMore {
			t.Fatalf("did not generate real bar_more item in stat.data.line_plot KP4")
		}
	})

	t.Run("CourseWide_74_topics_skill_demand_validity_and_dedup", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		reg := generator.NewRegistry()
		genall.Register(reg)
		dag := h.app.eng.GetDAG()
		seenTopics, sections := 0, 0
		entry := engine.Grade4EntryLayeringSkills(dag)
		for _, c := range dag.Order() {
			if !concepts.IsGrade4Approved(c.ID) {
				continue
			}
			seenTopics++
			// The reviewed section count often differs from the generic catalogue.
			lesson, exists := grade4LessonSpecFor(c.ID)
			n := len(lesson.KPs)
			if !exists || n == 0 {
				t.Fatalf("no reviewed section for %s", c.ID)
			}
			for kp := 1; kp <= n; kp++ {
				sections++
				for sample := 0; sample < 16; sample++ {
					p, err := reg.GenerateContext(c.ID, generator.GeneratorContext{Grade4: true, KPOrdinal: kp, Seed: int64(15262 + kp*180 + sample), Difficulty: float64(sample%8+1) / 9})
					if err != nil || p.Question == "" {
						t.Fatalf("generate %s section %d: %v", c.ID, kp, err)
					}
					got := h.app.eng.Grade4ProblemSkillDemand(c.ID, kp, p)
					if kp == 1 {
						for _, s := range entry[c.ID] {
							if !slices.Contains(got, s) {
								t.Errorf("%s: bonus %s without demand in %q", c.ID, s, p.Question)
							}
						}
					}
					for i, id := range got {
						if id == c.ID || slices.Contains(got[:i], id) || !concepts.IsGrade4Approved(id) || dag.Concept(id) == nil {
							t.Fatalf("invalid demand %s: %v", c.ID, got)
						}
					}
					// A pre-upgrade bookmark has no private generator facts. It
					// may give less detail but must not invent an operation.
					old := engine.Grade4QuestionSkillDemand(dag, c.ID, 0, p.Question, g4PracticeDecision(c.ID, kp, p))
					for _, id := range old {
						if !slices.Contains(got, id) {
							t.Errorf("%s: legacy item gained %s (%v -> %v) %q", c.ID, id, got, old, p.Question)
						}
					}
					if int64(len(got))*engine.Grade4ShadowUnitPerSkill > repetition.Micro*2 {
						t.Fatalf("%s demand fan-out unexpectedly large: %v", c.ID, got)
					}
				}
			}
		}
		if engine.Grade4ShadowUnitPerSkill <= 0 || engine.Grade4ShadowUnitPerSkill*4 > repetition.Micro {
			t.Fatal("shadow unit out of bounds")
		}
		if seenTopics != len(grade4ReviewedLessons)+1 || seenTopics != 74 || sections != 156 {
			t.Fatalf("incomplete graph coverage, topics=%d sections=%d", seenTopics, sections)
		}
	})

	t.Run("Ranking_layering_bonus_and_soft_confusable_tie_preference_at_api_next", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		dag := h.app.eng.GetDAG()
		now := time.Now().UTC()
		masterAllExcept := func(t *testing.T, h *restartHost, studentID string, open map[string]bool, weak map[string]float64) {
			sess, err := h.db.CreateSession(studentID)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range dag.Order() {
				if !concepts.IsGrade4Approved(c.ID) || open[c.ID] {
					continue
				}
				w := weak[c.ID]
				st := "MASTERED"
				mAt := &now
				placed := false
				if w >= 0.5 {
					st = "PRACTICING"
					mAt = nil
					placed = true
					// Two practice rows today match the daily served cap so the two open
					// new lessons compete head-to-head while the weak prerequisite still
					// satisfies prereqsMet for downstream topics.
					for k := 0; k < 2; k++ {
						if _, err := h.db.RecordAttempt(storage.AttemptEntry{
							SessionID: sess.ID, StudentID: studentID, ConceptID: c.ID,
							Answer: "1", Expected: "2", Correct: false, ElapsedSeconds: 5,
							Timestamp: now, Source: "practice",
						}); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := h.db.UpsertProgress(&storage.ConceptProgress{
					StudentID:       studentID,
					ConceptID:       c.ID,
					Status:          st,
					Attempts:        6,
					Streak:          6,
					WeaknessScore:   w,
					PlacementSeeded: placed,
					LastAttempted:   &now,
					LastReviewed:    &now,
					MasteredAt:      mAt,
					SM2EFactor:      2.5,
				}); err != nil {
					t.Fatal(err)
				}
			}
		}
		nextPrimary := func(who restartIdentity) (string, []string) {
			raw := familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK)
			var resp struct {
				Primary struct {
					ConceptID string `json:"conceptId"`
				} `json:"primary"`
				Alternatives []struct {
					ConceptID string `json:"conceptId"`
				} `json:"alternatives"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatalf("decode /api/next: %v (%s)", err, raw)
			}
			alts := make([]string, 0, len(resp.Alternatives))
			for _, a := range resp.Alternatives {
				alts = append(alts, a.ConceptID)
			}
			return resp.Primary.ConceptID, alts
		}

		// R1a: arith.time.elapsed weakness 0.59 vs 0.61 must NOT flip Home from arith.money.change to prealg.measure.convert.
		whoLow := h.profile(t, true)
		masterAllExcept(t, h, whoLow.ID, map[string]bool{"arith.money.change": true, "prealg.measure.convert": true}, map[string]float64{"arith.time.elapsed": 0.59})
		pLow, _ := nextPrimary(whoLow)

		whoHigh := h.profile(t, true)
		masterAllExcept(t, h, whoHigh.ID, map[string]bool{"arith.money.change": true, "prealg.measure.convert": true}, map[string]float64{"arith.time.elapsed": 0.61})
		pHigh, _ := nextPrimary(whoHigh)
		if pLow != "arith.money.change" || pHigh != "arith.money.change" {
			t.Fatalf("elapsed-time weakness flipped /api/next to unit conversion: 0.59->%s 0.61->%s", pLow, pHigh)
		}

		// A count-all question in section 1 does not need a fractional tick.
		for _, pair := range [][2]string{
			{"stat.data.line_plot", "frac.basics.number_line"},
			{"geo.triangle.types", "geo.basic.angles"},
			{"geo.quad.perimeter", "geo.quad.types"},
			{"arith.mult.two_by_two", "arith.add.carry"},
		} {
			k, weak := pair[0], pair[1]
			if ids := engine.Grade4EntryLayeringSkills(dag)[k]; slices.Contains(ids, weak) {
				t.Fatalf("%s: not every entry prompt exercises %s", k, weak)
			}
		}
		whoPlot := h.profile(t, true)
		masterAllExcept(t, h, whoPlot.ID, map[string]bool{"arith.money.change": true, "stat.data.line_plot": true}, map[string]float64{"frac.basics.number_line": 0.61})
		if pPlot, _ := nextPrimary(whoPlot); pPlot != "arith.money.change" {
			t.Fatalf("count-only plot may not get an automatic fractional-line bonus: %s", pPlot)
		}
		// A lesson whose opening always uses fractional parts retains its boost.
		whoPos := h.profile(t, true)
		masterAllExcept(t, h, whoPos.ID, map[string]bool{"arith.money.change": true, "frac.ops.compare": true}, map[string]float64{"frac.basics.parts": 0.61})
		if pPos, _ := nextPrimary(whoPos); pPos != "frac.ops.compare" {
			t.Fatalf("positive control lost justified layering on fraction comparison: got %s", pPos)
		}
		// Negative control — frac.mixed.add weakness 0.61 must NOT flip to stat.data.line_plot (KP 1 has no mixed add).
		whoNeg := h.profile(t, true)
		masterAllExcept(t, h, whoNeg.ID, map[string]bool{"arith.money.change": true, "stat.data.line_plot": true}, map[string]float64{"frac.mixed.add": 0.61})
		if pNeg, _ := nextPrimary(whoNeg); pNeg != "arith.money.change" {
			t.Fatalf("mixed-addition weakness falsely flipped /api/next to stat.data.line_plot: got %s", pNeg)
		}
		// Negative control — arith.div.interpret_remainder weakness 0.61 must NOT flip to arith.word.multi_step (KP 1 has no remainder).
		whoRemNeg := h.profile(t, true)
		masterAllExcept(t, h, whoRemNeg.ID, map[string]bool{"arith.time.elapsed": true, "arith.word.multi_step": true}, map[string]float64{"arith.div.interpret_remainder": 0.61})
		if pRemNeg, _ := nextPrimary(whoRemNeg); pRemNeg != "arith.time.elapsed" {
			t.Fatalf("remainder weakness falsely flipped /api/next to arith.word.multi_step: got %s", pRemNeg)
		}

		// Opening a lesson and returning to an estimate are different decisions.
		// Moving across the weak-skill threshold must not lift a later section
		// that does not require the exact calculation from the first one.
		for _, tc := range []struct {
			topic, weak string
			section     int
		}{
			{"arith.add.four_digit", "arith.add.triple", 2},
			{"arith.add.four_digit", "arith.add.triple", 3},
			{"arith.mult.two_by_two", "arith.mult.double", 3},
		} {
			t.Run(fmt.Sprintf("resume_%s_%d", tc.topic, tc.section), func(t *testing.T) {
				if !slices.Contains(engine.Grade4EntryLayeringSkills(dag)[tc.topic], tc.weak) {
					t.Fatal("missing positive control for opening skill")
				}
				h, _ := durableFixture(t, true)
				who := h.profile(t, true)
				masterAllExcept(t, h, who.ID, map[string]bool{tc.topic: true}, map[string]float64{tc.weak: 0.59})
				if err := h.db.UpsertProgress(&storage.ConceptProgress{
					StudentID: who.ID, ConceptID: tc.topic, Status: "PRACTICING",
					Attempts: 4, Streak: 4, WeaknessScore: 0.1, LastAttempted: &now,
				}); err != nil {
					t.Fatal(err)
				}
				url := fmt.Sprintf("/api/lessons/%s/practice?kp_ordinal=%d&count=1&seed=185", tc.topic, tc.section)
				q := decisionPractice(t, h, who, url)[0]
				if slices.Contains(engine.Grade4QuestionSkillDemand(dag, tc.topic, tc.section, q, ""), tc.weak) {
					t.Fatalf("control unexpectedly exercises %s: %s", tc.weak, q)
				}
				body := fmt.Sprintf(`{"concept_id":%q,"kp_index":%d,"pending_question":{"question":%q}}`, tc.topic, tc.section-1, q)
				familyRequest(t, h, who, http.MethodPost, "/api/study/lesson-state", body, http.StatusOK)
				var prior float64
				for _, score := range []float64{0.59, 0.61} {
					progress, err := h.db.GetProgress(who.ID, tc.weak)
					if err != nil || progress == nil {
						t.Fatalf("missing control: %v", err)
					}
					progress.WeaknessScore = score
					if err := h.db.UpsertProgress(progress); err != nil {
						t.Fatal(err)
					}
					raw := familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK)
					var out struct {
						Primary struct {
							ID       string  `json:"conceptId"`
							Priority float64 `json:"priority"`
						}
						Family struct{ Href string }
					}
					if err := json.Unmarshal([]byte(raw), &out); err != nil || out.Primary.ID != tc.topic || out.Family.Href != "/learn?concept="+tc.topic {
						t.Fatalf("resume changed: %+v, %v", out, err)
					}
					// computePriority accrues 0.5 points per day between the
					// two live requests. Allow sub-millipoint clock drift.
					if score > 0.6 && math.Abs(out.Primary.Priority-prior) > 0.001 {
						t.Errorf("later section received an opening bonus: %s %.6f -> %.6f", q, prior, out.Primary.Priority)
					}
					prior = out.Primary.Priority
				}
			})
		}

		// R2: Soft confusable-pair tie preference between comparable new lessons, with NO blanket ban.
		whoPair := h.profile(t, true)
		masterAllExcept(t, h, whoPair.ID, map[string]bool{"geo.quad.area": true, "geo.transform.symmetry": true}, nil)
		recent := now.Add(time.Minute)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:     whoPair.ID,
			ConceptID:     "geo.quad.perimeter",
			Status:        "MASTERED",
			Attempts:      6,
			Streak:        6,
			LastAttempted: &recent,
			LastReviewed:  &recent,
			MasteredAt:    &recent,
			SM2EFactor:    2.5,
		}); err != nil {
			t.Fatal(err)
		}
		pPair, _ := nextPrimary(whoPair)
		if pPair != "geo.transform.symmetry" {
			t.Fatalf("expected non-confusable comparable new lesson geo.transform.symmetry first after geo.quad.perimeter, got %s", pPair)
		}

		// A genuine in-progress resume on geo.quad.area must NOT be displaced by the soft tie-breaker.
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:     whoPair.ID,
			ConceptID:     "geo.quad.area",
			Status:        "LEARNING",
			Attempts:      1,
			Streak:        1,
			WeaknessScore: 0.1,
			LastAttempted: &now,
			SM2EFactor:    2.5,
		}); err != nil {
			t.Fatal(err)
		}
		if pRes, _ := nextPrimary(whoPair); pRes != "geo.quad.area" {
			t.Fatalf("soft spacing must not displace an in-progress resume on geo.quad.area: got %s", pRes)
		}

		// When geo.quad.area is the ONLY new lesson open, it must still be served as Primary.
		whoSolo := h.profile(t, true)
		masterAllExcept(t, h, whoSolo.ID, map[string]bool{"geo.quad.area": true}, nil)
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID:     whoSolo.ID,
			ConceptID:     "geo.quad.perimeter",
			Status:        "MASTERED",
			Attempts:      6,
			Streak:        6,
			LastAttempted: &recent,
			LastReviewed:  &recent,
			MasteredAt:    &recent,
			SM2EFactor:    2.5,
		}); err != nil {
			t.Fatal(err)
		}
		if pSolo, _ := nextPrimary(whoSolo); pSolo != "geo.quad.area" {
			t.Fatalf("only available new lesson geo.quad.area was banned: got %s", pSolo)
		}
	})

	t.Run("G26_compact_placement_finishes_goal_prereq_second_probe", func(t *testing.T) {
		// Drive the real HTTP starting-check serving, grading, planning, readiness,
		// /api/next and server-restart path on untouched fresh guests (zero manual
		// progress seeding or unrelated overrides).
		const goalsBody = `{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`
		mulFactorsRe := regexp.MustCompile(`(\d+)\s*(?:\\times|[×x*])\s*(\d+)`)
		parseMulFactors := func(q string) (int, int, bool) {
			m := mulFactorsRe.FindStringSubmatch(q)
			if m == nil {
				return 0, 0, false
			}
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[2])
			if e1 != nil || e2 != nil {
				return 0, 0, false
			}
			return a, b, true
		}

		runRealPlacement := func(t *testing.T, h *restartHost, who restartIdentity, policy func(cid, q string, tableProbe int) bool) (probes int, tableQuestions []string, probeOrder []string) {
			t.Helper()
			raw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic", goalsBody, http.StatusOK)
			var start struct {
				SessionID string `json:"session_id"`
				ConceptID string `json:"concept_id"`
				Question  string `json:"question"`
				WorkID    string `json:"work_id"`
				Done      bool   `json:"done"`
			}
			if err := json.Unmarshal([]byte(raw), &start); err != nil {
				t.Fatalf("decode start: %v (%s)", err, raw)
			}
			sid, cid, q, workID, done := start.SessionID, start.ConceptID, start.Question, start.WorkID, start.Done
			tableSeen := 0
			for !done && cid != "" && probes < 25 {
				probes++
				probeOrder = append(probeOrder, cid)
				if cid == "arith.mult.tables" {
					tableSeen++
					tableQuestions = append(tableQuestions, q)
				}
				wantRight := policy(cid, q, tableSeen)
				ans := "999999"
				if wantRight {
					if solved, ok := vc2x2PureSolve(cid, q); ok {
						ans = solved
					} else {
						t.Fatalf("solver could not solve %s: %q", cid, q)
					}
				}
				payload, _ := json.Marshal(map[string]any{
					"session_id": sid, "concept_id": cid, "answer": ans,
					"elapsed": 4, "work_id": workID,
				})
				ansRaw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/answer", string(payload), http.StatusOK)
				var resp struct {
					Done      bool   `json:"done"`
					NextID    string `json:"next_concept_id"`
					NextQ     string `json:"next_question"`
					NextWork  string `json:"next_work_id"`
					ConceptID string `json:"concept_id"`
					Question  string `json:"question"`
					WorkID    string `json:"work_id"`
				}
				if err := json.Unmarshal([]byte(ansRaw), &resp); err != nil {
					t.Fatalf("decode answer: %v (%s)", err, ansRaw)
				}
				done = resp.Done
				cid = resp.NextID
				if cid == "" {
					cid = resp.ConceptID
				}
				q = resp.NextQ
				if q == "" {
					q = resp.Question
				}
				workID = resp.NextWork
				if workID == "" {
					workID = resp.WorkID
				}
			}
			planBody, _ := json.Marshal(map[string]any{"session_id": sid})
			familyRequest(t, h, who, http.MethodPost, "/api/goal/plan", string(planBody), http.StatusOK)
			return probes, tableQuestions, probeOrder
		}

		readinessOf := func(t *testing.T, h *restartHost, who restartIdentity, cid string) (bool, []string, []string) {
			t.Helper()
			raw := familyRequest(t, h, who, http.MethodGet, "/api/lessons/"+cid+"/readiness", "", http.StatusOK)
			var resp struct {
				Ready    bool `json:"ready"`
				Eligible bool `json:"eligible"`
				Weak     []struct {
					ID string `json:"id"`
				} `json:"weak"`
				Missing []struct {
					ID string `json:"id"`
				} `json:"missing"`
				Prerequisites []struct {
					ConceptID string `json:"conceptId"`
					Met       bool   `json:"met"`
					State     string `json:"state"`
				} `json:"prerequisites"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatalf("decode readiness: %v (%s)", err, raw)
			}
			unmet := make([]string, 0, len(resp.Prerequisites))
			for _, p := range resp.Prerequisites {
				if !p.Met {
					unmet = append(unmet, p.ConceptID)
				}
			}
			banner := make([]string, 0, len(resp.Weak)+len(resp.Missing))
			for _, w := range resp.Weak {
				banner = append(banner, w.ID)
			}
			for _, m := range resp.Missing {
				banner = append(banner, m.ID)
			}
			return resp.Eligible, unmet, banner
		}

		primaryNext := func(t *testing.T, h *restartHost, who restartIdentity) (string, string) {
			t.Helper()
			raw := familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK)
			var resp struct {
				Primary struct {
					ConceptID string `json:"conceptId"`
				} `json:"primary"`
				Family struct {
					Href string `json:"href"`
				} `json:"family"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatalf("decode /api/next: %v (%s)", err, raw)
			}
			return resp.Primary.ConceptID, resp.Family.Href
		}

		// 1. G26a exact split-result profile (untouched guest, real served probes):
		// miss both arith.mult.double probes, pass lower arith.mult.tables probe 1,
		// verify upper arith.mult.tables probe 2 immediately follows and miss it,
		// answer all other served prompts right. Before AND after server restart,
		// arith.mult.double must stay locked behind arith.mult.tables and /api/next
		// must surface arith.mult.tables first (never Lantern).
		unthrottledFixture := func(t *testing.T) (*restartHost, func() *restartHost) {
			t.Helper()
			dbPath := filepath.Join(t.TempDir(), "g26a.db")
			h := openUnthrottledRestartHost(t, dbPath)
			reopen := func() *restartHost {
				if h != nil && h.db != nil {
					_ = h.db.Close()
				}
				h = openUnthrottledRestartHost(t, dbPath)
				return h
			}
			t.Cleanup(func() {
				if h != nil && h.db != nil {
					_ = h.db.Close()
				}
			})
			return h, reopen
		}

		t.Run("split_tables_blocks_lantern_before_and_after_restart", func(t *testing.T) {
			h, reopen := unthrottledFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			probes, tableQs, order := runRealPlacement(t, h, who, func(cid, _ string, tableProbe int) bool {
				if cid == "arith.mult.double" {
					return false
				}
				if cid == "arith.mult.tables" {
					return tableProbe == 1
				}
				return true
			})
			if probes > 20 {
				t.Fatalf("split profile exceeded compact 20-probe budget: %d", probes)
			}
			if len(tableQs) != 2 {
				t.Fatalf("expected 2 real arith.mult.tables probes (lower then upper), got %d: %v", len(tableQs), tableQs)
			}
			var tableIdx []int
			for i, c := range order {
				if c == "arith.mult.tables" {
					tableIdx = append(tableIdx, i)
				}
			}
			if len(tableIdx) != 2 || tableIdx[1] != tableIdx[0]+1 {
				t.Fatalf("expected upper arith.mult.tables probe immediately after lower probe, got indices %v in %v", tableIdx, order)
			}
			a1, b1, ok1 := parseMulFactors(tableQs[0])
			a2, b2, ok2 := parseMulFactors(tableQs[1])
			if !ok1 || !ok2 || a1 > 6 || b1 > 6 || min(a2, b2) < 6 || max(a2, b2) < 7 {
				t.Fatalf("expected lower-tier probe 1 (<=6x6) then upper-tier probe 2 (min>=6, max>=7), got %q then %q", tableQs[0], tableQs[1])
			}
			// Completed placement must return 409 on both POST /api/goal/diagnostic and ?resume=1 without mutating progress.
			for _, path := range []string{"/api/goal/diagnostic", "/api/goal/diagnostic?resume=1"} {
				staleCode, _, staleRaw := vcHTTP(t, h.mux, who.Token, http.MethodPost, path, `{"concept_ids":["arith.mult.double"]}`)
				if staleCode != http.StatusConflict {
					t.Fatalf("completed placement POST %s returned %d, want 409: %s", path, staleCode, staleRaw)
				}
			}
			// Negative control: brand-new learner with ?resume=1 gets 404 without creating a diagnostic session.
			freshTok, freshID := quizGuest(t, h.mux)
			freshCode, _, freshRaw := vcHTTP(t, h.mux, freshTok, http.MethodPost, "/api/goal/diagnostic?resume=1", `{"concept_ids":["arith.mult.double"]}`)
			if freshCode != http.StatusNotFound {
				t.Fatalf("brand-new learner POST /api/goal/diagnostic?resume=1 returned %d, want 404: %s", freshCode, freshRaw)
			}
			if sid, err := h.app.familyPlacementID(freshID); err != nil || sid != "" {
				t.Fatalf("resume=1 on brand-new learner created a diagnostic session: sid=%q err=%v", sid, err)
			}
			checkSplit := func(phase string) {
				pt, err := h.db.GetProgress(who.ID, "arith.mult.tables")
				if err != nil {
					t.Fatal(err)
				}
				if pt == nil || pt.Status != "LEARNING" || pt.WeaknessScore < 0.3 {
					t.Fatalf("%s: expected arith.mult.tables LEARNING >=0.3, got %+v", phase, pt)
				}
				elig, unmet, banner := readinessOf(t, h, who, "arith.mult.double")
				if elig {
					t.Fatalf("%s: arith.mult.double opened despite unresolved split arith.mult.tables (unmet=%v banner=%v)", phase, unmet, banner)
				}
				hasTables := func(list []string) bool {
					for _, m := range list {
						if m == "arith.mult.tables" {
							return true
						}
					}
					return false
				}
				if !hasTables(unmet) || !hasTables(banner) {
					t.Fatalf("%s: arith.mult.double readiness unmet=%v banner=%v did not cite arith.mult.tables", phase, unmet, banner)
				}
				gotCID, gotHref := primaryNext(t, h, who)
				if gotCID != "arith.mult.tables" || strings.Contains(gotHref, "lantern") || strings.Contains(gotHref, "arith.mult.double") {
					t.Fatalf("%s: expected /api/next = arith.mult.tables (not Lantern), got primary=%s href=%q", phase, gotCID, gotHref)
				}
			}
			checkSplit("before-restart")
			h = reopen()
			checkSplit("after-restart")
		})

		// 2. Both-wrong control: missing both arith.mult.tables probes locks Lantern and surfaces tables.
		t.Run("both_wrong_tables_locks_lantern", func(t *testing.T) {
			h, reopen := unthrottledFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			_, tableQs, _ := runRealPlacement(t, h, who, func(cid, _ string, _ int) bool {
				return cid != "arith.mult.double" && cid != "arith.mult.tables"
			})
			if len(tableQs) == 0 {
				t.Fatal("both-wrong control never probed arith.mult.tables")
			}
			h = reopen()
			if elig, _, _ := readinessOf(t, h, who, "arith.mult.double"); elig {
				t.Fatal("arith.mult.double opened despite 0/2 arith.mult.tables")
			}
			if got, href := primaryNext(t, h, who); got != "arith.mult.tables" || strings.Contains(href, "lantern") {
				t.Fatalf("both-wrong control expected /api/next = arith.mult.tables, got %s (%q)", got, href)
			}
		})

		// 3. Both-right control: passing both arith.mult.tables probes beneath 0/2 arith.mult.double unlocks Lantern.
		t.Run("both_right_tables_unlocks_lantern", func(t *testing.T) {
			h, reopen := unthrottledFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			_, tableQs, _ := runRealPlacement(t, h, who, func(cid, _ string, _ int) bool {
				return cid != "arith.mult.double"
			})
			if len(tableQs) != 2 {
				t.Fatalf("both-right control expected 2 arith.mult.tables probes, got %d", len(tableQs))
			}
			h = reopen()
			if elig, unmet, _ := readinessOf(t, h, who, "arith.mult.double"); !elig {
				t.Fatalf("both-right control wrongly blocked arith.mult.double: unmet=%v", unmet)
			}
		})

		// 4. Fluent control: all-right guest finishes compact placement without probing
		// tables, accelerates unprobed tables to provisional PRACTICING and keeps Lantern open.
		t.Run("fluent_compact_control", func(t *testing.T) {
			h, _ := unthrottledFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			probes, tableQs, _ := runRealPlacement(t, h, who, func(_, _ string, _ int) bool { return true })
			if probes > 12 {
				t.Fatalf("fluent learner spent too many probes: %d", probes)
			}
			if len(tableQs) != 0 {
				t.Fatalf("fluent learner unexpectedly probed arith.mult.tables: %v", tableQs)
			}
			pf, err := h.db.GetProgress(who.ID, "arith.mult.tables")
			if err != nil {
				t.Fatal(err)
			}
			if pf == nil || pf.Status != "PRACTICING" || !pf.IsProvisional {
				t.Fatalf("fluent learner expected provisional PRACTICING on unprobed arith.mult.tables, got %+v", pf)
			}
			if elig, unmet, _ := readinessOf(t, h, who, "arith.mult.double"); !elig {
				t.Fatalf("fluent learner had arith.mult.double blocked: %v", unmet)
			}
		})

		// 5. All-weak control: missing everything stays within the 20-probe budget and locks Lantern.
		t.Run("all_weak_within_budget_locks_lantern", func(t *testing.T) {
			h, reopen := unthrottledFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			probes, tableQs, _ := runRealPlacement(t, h, who, func(_, _ string, _ int) bool { return false })
			if probes > 20 {
				t.Fatalf("all-weak control exceeded 20 probes: %d", probes)
			}
			if len(tableQs) == 0 {
				t.Fatal("all-weak control never reached arith.mult.tables")
			}
			h = reopen()
			if elig, _, _ := readinessOf(t, h, who, "arith.mult.double"); elig {
				t.Fatal("all-weak control unlocked arith.mult.double")
			}
		})

		// 6. Budget-preservation control: a deeper already-known foundation beneath a
		// non-goal failure (arith.mult.2_5_10 beneath arith.mult.tables) passing
		// probe 1 must not force a redundant second probe at the expense of other strands.
		t.Run("non_goal_foundation_preserves_budget", func(t *testing.T) {
			h, _ := durableFixture(t, true)
			dag := h.app.eng.GetDAG()
			reg := generator.NewRegistry()
			genall.Register(reg)
			diagEng := diagnostic.NewEngine(dag, reg)
			goals := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
			sessBudget := diagEng.StartWithPathFocus(dag.Order(), goals)
			sessBudget.SetMaxQuestions(20)
			diagEng.RecordAnswerTimed(sessBudget, "arith.mult.tables", false, 6, 8)
			diagEng.RecordAnswerTimed(sessBudget, "arith.mult.tables", false, 6, 8)
			diagEng.RecordAnswerTimed(sessBudget, "arith.mult.2_5_10", true, 4, 8)
			_, nextBudgetCID, err := diagEng.NextQuestion(sessBudget)
			if err != nil {
				t.Fatalf("compact NextQuestion after deeper foundation pass: %v", err)
			}
			if nextBudgetCID == "arith.mult.2_5_10" {
				t.Fatalf("deeper non-goal prerequisite arith.mult.2_5_10 burned an extra probe instead of switching strands")
			}
		})

		// 7. Flag-off parity and non-stranding negative control:
		// - Directly probed LEARNING placement rows keep pre-existing reachability when
		//   MATHUA_GRADE4=0 and block their dependent only when MATHUA_GRADE4=1.
		// - Under MATHUA_GRADE4=1, an already-started LEARNING row never strands the
		//   learner from continuing that skill itself or opening unrelated topics, and
		//   an unprobed PlacementSeeded ancestor still opens its dependent.
		t.Run("flag_off_and_started_learning_non_stranding_controls", func(t *testing.T) {
			checkMode := func(flag string, wantGoalEligible bool) {
				t.Helper()
				t.Setenv("MATHUA_GRADE4", flag)
				dag, err := concepts.Build([]concepts.Concept{
					{ID: "pre", Label: "Pre", Domain: "arith", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
					{ID: "goal", Label: "Goal", Domain: "arith", GradingType: "numeric", Prerequisites: []string{"pre"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
					{ID: "unprobed_pre", Label: "Unprobed Pre", Domain: "arith", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
					{ID: "unrelated_goal", Label: "Unrelated Goal", Domain: "arith", GradingType: "numeric", Prerequisites: []string{"unprobed_pre"}, MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
				})
				if err != nil {
					t.Fatal(err)
				}
				db, err := storage.NewSQLiteStore(":memory:")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = db.Close() })
				st, err := db.CreateStudent("Parity-" + flag)
				if err != nil {
					t.Fatal(err)
				}
				sid := st.ID
				now := time.Now().UTC()
				if err := db.UpsertProgress(&storage.ConceptProgress{
					StudentID: sid, ConceptID: "pre", Status: "LEARNING",
					Attempts: 2, WeaknessScore: 0.35, PlacementSeeded: true,
					LastAttempted: &now,
				}); err != nil {
					t.Fatal(err)
				}
				if err := db.UpsertProgress(&storage.ConceptProgress{
					StudentID: sid, ConceptID: "unprobed_pre", Status: "UNSEEN",
					PlacementSeeded: true,
				}); err != nil {
					t.Fatal(err)
				}
				eng := engine.New(db, dag, generator.NewRegistry(), nil, nil)
				elGoal, err := eng.EligibilityFor(sid, "goal")
				if err != nil {
					t.Fatal(err)
				}
				if elGoal.Eligible != wantGoalEligible {
					t.Fatalf("MATHUA_GRADE4=%s: EligibilityFor(goal) = %v, want %v", flag, elGoal.Eligible, wantGoalEligible)
				}
				elPre, err := eng.EligibilityFor(sid, "pre")
				if err != nil {
					t.Fatal(err)
				}
				if !elPre.Eligible {
					t.Fatalf("MATHUA_GRADE4=%s: started LEARNING row stranded its own topic pre", flag)
				}
				elUnrel, err := eng.EligibilityFor(sid, "unrelated_goal")
				if err != nil {
					t.Fatal(err)
				}
				if !elUnrel.Eligible {
					t.Fatalf("MATHUA_GRADE4=%s: started LEARNING row on pre wrongly blocked unrelated_goal (unprobed_pre)", flag)
				}
			}
			checkMode("0", true)
			checkMode("1", false)
		})

		// 8. Upper-tables assessment recovery (7 x 11 vs 9 x 4 / 3 x 5 / 6 x 6 / swapped 11 x 7):
		// Missing an upper-tables fact in assessment must open practice with a fresh upper-tables
		// fact and hold recovery until a fresh different upper-tables fact succeeds. Missing a
		// lower-tier fact (6 x 6) must not force upper-only practice.
		t.Run("split_upper_tables_recovery_after_placement", func(t *testing.T) {
			h, reopen := unthrottledFixture(t)
			who := decisionLearner(t, h, "arith.mult.tables")
			sess, err := h.db.CreateSession(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			for _, a := range []storage.AttemptEntry{
				{
					SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.mult.tables",
					Question: `\(5 \times 6 = ?\)`, Answer: "30", Expected: "30", Correct: true,
					Source: "diagnostic", Timestamp: now.Add(-2 * time.Minute),
				},
				{
					SessionID: sess.ID, StudentID: who.ID, ConceptID: "arith.mult.tables",
					Question: `\(7 \times 11 = ?\)`, Answer: "70", Expected: "77", Correct: false,
					Source: "diagnostic", Timestamp: now.Add(-1 * time.Minute),
				},
			} {
				if _, err := h.db.RecordAttempt(a); err != nil {
					t.Fatal(err)
				}
			}
			for seed := 101; seed <= 112; seed++ {
				qs := decisionPractice(t, h, who, fmt.Sprintf("/api/lessons/arith.mult.tables/practice?count=3&kp_ordinal=1&difficulty=0.4&seed=%d", seed))
				if len(qs) == 0 {
					t.Fatalf("seed %d returned no practice questions", seed)
				}
				a, b, ok := parseMulFactors(qs[0])
				if !ok || min(a, b) < 6 || max(a, b) < 7 {
					t.Fatalf("seed %d after 7x11 miss served non-upper opener %q", seed, qs[0])
				}
				if (a == 7 && b == 11) || (a == 11 && b == 7) {
					t.Fatalf("seed %d repeated missed fact 7x11 as %q", seed, qs[0])
				}
			}
			// Submitting lower facts (9x4, 3x5), 6x6 or swapped 11x7 must keep practice_recovery_focus active.
			submitPractice := func(q, ans, subID string) string {
				t.Helper()
				d := 0.4
				h.app.eng.SetStudyAnchorBatch(who.ID, "arith.mult.tables", map[string]engine.Anchor{
					q: {Answer: ans, Explanation: ans, Difficulty: &d},
				})
				body, _ := json.Marshal(map[string]any{
					"concept_id": "arith.mult.tables", "question": q, "answer": ans,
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
					t.Fatalf("expected %q = %s to score right: %s", q, ans, raw)
				}
				return resp.PracticeRecoveryFocus
			}
			for idx, item := range [][2]string{
				{`\(9 \times 4 = ?\)`, "36"},
				{`\(3 \times 5 = ?\)`, "15"},
				{`\(6 \times 6 = ?\)`, "36"},
				{`\(11 \times 7 = ?\)`, "77"},
			} {
				if got := submitPractice(item[0], item[1], fmt.Sprintf("ut-hold-%d", idx)); got != "mult_tables_upper" {
					t.Fatalf("submitting %s must keep practice_recovery_focus=mult_tables_upper, got %q", item[0], got)
				}
			}
			h = reopen()
			// Fresh upper-tables fact (8 x 9) clears recovery cleanly.
			if got := submitPractice(`\(8 \times 9 = ?\)`, "72", "ut-clear-1"); got != "" {
				t.Fatalf("fresh upper-tables success 8x9 must clear practice_recovery_focus, got %q", got)
			}

			// Negative control: missing 6 x 6 does NOT force upper-only recovery.
			whoLower := decisionLearner(t, h, "arith.mult.tables")
			sessL, err := h.db.CreateSession(whoLower.ID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessL.ID, StudentID: whoLower.ID, ConceptID: "arith.mult.tables",
				Question: `\(6 \times 6 = ?\)`, Answer: "35", Expected: "36", Correct: false,
				Source: "diagnostic", Timestamp: now.Add(-1 * time.Minute),
			}); err != nil {
				t.Fatal(err)
			}
			sawLowerOpener := false
			for seed := 201; seed <= 230; seed++ {
				qs := decisionPractice(t, h, whoLower, fmt.Sprintf("/api/lessons/arith.mult.tables/practice?count=1&kp_ordinal=1&difficulty=0.4&seed=%d", seed))
				if len(qs) > 0 {
					if a, b, ok := parseMulFactors(qs[0]); ok && (min(a, b) < 6 || max(a, b) < 7) {
						sawLowerOpener = true
						break
					}
				}
			}
			if !sawLowerOpener {
				t.Fatal("6x6 miss control wrongly suppressed lower-tier practice openers")
			}

			// R1 two-miss recovery: two disclosed upper-table misses (7 x 8 in quiz,
			// 8 x 9 in review) must not clear each other. Both exposed facts (and
			// their swapped forms) stay excluded at draw time and hold recovery until
			// a genuinely fresh upper-table fact succeeds. A different fact with the
			// same numeric result (6 x 12 = 72) counts as fresh, and a later miss
			// after a real recovery starts its own independent episode.
			whoTwo := decisionLearner(t, h, "arith.mult.tables")
			sessTwo, err := h.db.CreateSession(whoTwo.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, rec := range []storage.AttemptEntry{
				{
					SessionID: sessTwo.ID, StudentID: whoTwo.ID, ConceptID: "arith.mult.tables",
					Question: `\(7 \times 8 = ?\)`, Answer: "50", Expected: "56", Correct: false,
					Source: "quiz", Timestamp: now.Add(-3 * time.Minute),
				},
				{
					SessionID: sessTwo.ID, StudentID: whoTwo.ID, ConceptID: "arith.mult.tables",
					Question: `\(8 \times 9 = ?\)`, Answer: "50", Expected: "72", Correct: false,
					Source: "review", Timestamp: now.Add(-2 * time.Minute),
				},
			} {
				if _, err := h.db.RecordAttempt(rec); err != nil {
					t.Fatal(err)
				}
			}
			for seed := 301; seed <= 324; seed++ {
				qs := decisionPractice(t, h, whoTwo, fmt.Sprintf("/api/lessons/arith.mult.tables/practice?count=2&kp_ordinal=1&difficulty=0.5&seed=%d", seed))
				if len(qs) == 0 {
					t.Fatalf("two-miss upper-tables seed %d returned empty", seed)
				}
				a, b, ok := parseMulFactors(qs[0])
				if !ok || min(a, b) < 6 || max(a, b) < 7 {
					t.Fatalf("two-miss upper-tables seed %d returned non-upper opener %q", seed, qs[0])
				}
				if (min(a, b) == 7 && max(a, b) == 8) || (min(a, b) == 8 && max(a, b) == 9) {
					t.Fatalf("two-miss upper-tables seed %d repeated exposed assessment fact %q", seed, qs[0])
				}
			}
			submitFor := func(whoL restartIdentity, cid string, kp int, q, ans, sid string) string {
				t.Helper()
				h.app.eng.SetStudyAnchorBatch(whoL.ID, cid, map[string]engine.Anchor{
					q: {Answer: ans, Explanation: "Check."},
				})
				body, _ := json.Marshal(map[string]any{
					"concept_id": cid, "question": q, "answer": ans,
					"elapsed": 5.0, "kp_ordinal": kp, "submission_id": sid,
				})
				raw := familyRequest(t, h, whoL, http.MethodPost, "/api/study/answer", string(body), http.StatusOK)
				var resp struct {
					Correct               bool   `json:"correct"`
					PracticeRecoveryFocus string `json:"practice_recovery_focus"`
				}
				if err := json.Unmarshal([]byte(raw), &resp); err != nil {
					t.Fatalf("decode study answer: %v (%s)", err, raw)
				}
				if !resp.Correct {
					t.Fatalf("expected %q = %s to score right: %s", q, ans, raw)
				}
				return resp.PracticeRecoveryFocus
			}
			// Answering both disclosed facts (and a swapped factor) must keep recovery active.
			for idx, item := range [][2]string{
				{`\(7 \times 8 = ?\)`, "56"},
				{`\(8 \times 9 = ?\)`, "72"},
				{`\(9 \times 8 = ?\)`, "72"},
			} {
				if got := submitFor(whoTwo, "arith.mult.tables", 1, item[0], item[1], fmt.Sprintf("ut-two-hold-%d", idx)); got != "mult_tables_upper" {
					t.Fatalf("two-miss disclosed answer %s cleared recovery prematurely: got %q want mult_tables_upper", item[0], got)
				}
			}
			h = reopen()
			// Legitimate different upper fact with the same numeric result (6 x 12 = 72) clears cleanly.
			if got := submitFor(whoTwo, "arith.mult.tables", 1, `\(6 \times 12 = ?\)`, "72", "ut-two-same-result-clear"); got != "" {
				t.Fatalf("different upper fact 6x12=72 must clear two-miss recovery, got %q", got)
			}
			// A later miss after a real recovery starts its own independent episode:
			// 7 x 8 from the earlier resolved episode is now fresh for a new 8 x 9 miss.
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: sessTwo.ID, StudentID: whoTwo.ID, ConceptID: "arith.mult.tables",
				Question: `\(8 \times 9 = ?\)`, Answer: "50", Expected: "72", Correct: false,
				Source: "review", Timestamp: time.Now().UTC(),
			}); err != nil {
				t.Fatal(err)
			}
			if got := submitFor(whoTwo, "arith.mult.tables", 1, `\(8 \times 9 = ?\)`, "72", "ut-new-ep-hold"); got != "mult_tables_upper" {
				t.Fatalf("new independent 8x9 miss must stay active after repeating 8x9, got %q", got)
			}
			if got := submitFor(whoTwo, "arith.mult.tables", 1, `\(7 \times 8 = ?\)`, "56", "ut-new-ep-clear"); got != "" {
				t.Fatalf("prior resolved fact 7x8 must clear a new independent 8x9 miss, got %q", got)
			}

			// Non-table shared-decision contrast: two missed tens-place prompts on
			// arith.place.thousands KP 1 must not clear each other.
			whoPlace := decisionLearner(t, h, "arith.place.thousands")
			sessP, err := h.db.CreateSession(whoPlace.ID)
			if err != nil {
				t.Fatal(err)
			}
			pvQ1 := "In the number 1,297, what is the value of the digit 9?"
			pvQ2 := "In the number 4,362, what is the value of the digit 6?"
			for _, rec := range []storage.AttemptEntry{
				{
					SessionID: sessP.ID, StudentID: whoPlace.ID, ConceptID: "arith.place.thousands",
					Question: pvQ1, Answer: "9", Expected: "90", Correct: false,
					Source: "review", Timestamp: now.Add(-3 * time.Minute),
				},
				{
					SessionID: sessP.ID, StudentID: whoPlace.ID, ConceptID: "arith.place.thousands",
					Question: pvQ2, Answer: "6", Expected: "60", Correct: false,
					Source: "review", Timestamp: now.Add(-2 * time.Minute),
				},
			} {
				if _, err := h.db.RecordAttempt(rec); err != nil {
					t.Fatal(err)
				}
			}
			for seed := 401; seed <= 416; seed++ {
				qs := decisionPractice(t, h, whoPlace, fmt.Sprintf("/api/lessons/arith.place.thousands/practice?count=2&kp_ordinal=1&difficulty=0.5&seed=%d", seed))
				if len(qs) == 0 || qs[0] == pvQ1 || qs[0] == pvQ2 {
					t.Fatalf("two-miss place thousands seed %d repeated exposed prompt: %v", seed, qs)
				}
			}
			if got := submitFor(whoPlace, "arith.place.thousands", 1, pvQ1, "90", "pv-two-hold-1"); got != "place_thousands_tens" {
				t.Fatalf("first disclosed tens answer cleared recovery: got %q", got)
			}
			if got := submitFor(whoPlace, "arith.place.thousands", 1, pvQ2, "60", "pv-two-hold-2"); got != "place_thousands_tens" {
				t.Fatalf("second disclosed tens answer cleared recovery: got %q", got)
			}
			if got := submitFor(whoPlace, "arith.place.thousands", 1, "In the number 5,148, what is the value of the digit 4?", "40", "pv-two-clear"); got != "" {
				t.Fatalf("fresh tens answer must clear two-miss place recovery, got %q", got)
			}
		})
	})

	// G3: Shadow FIRe isolation, matched FIRe-off vs FIRe-shadow live parity and assisted-answer exclusion.
	t.Run("G3_shadow_fire_parity_and_assisted_isolation", func(t *testing.T) {
		duePast := time.Now().UTC().AddDate(0, 0, -2).Truncate(time.Second)
		runMatched := func(mode fire.Mode) (status string, streak, attempts int, due string, litStars int, primaryCID string, shadowCarry int64, shadowDouble int64) {
			t.Helper()
			h, reopen := durableFixture(t, true)
			engine.WithFIReMode(mode)(h.app.eng)
			who := decisionLearner(t, h, "arith.add.triple")
			other := decisionLearner(t, h, "arith.add.triple")
			for _, st := range []restartIdentity{who, other} {
				if err := h.db.UpsertProgress(&storage.ConceptProgress{
					StudentID: st.ID, ConceptID: "arith.add.carry", Status: "MASTERED",
					Streak: 3, Attempts: 4, NextReviewDue: &duePast, SM2EFactor: 2.5,
				}); err != nil {
					t.Fatal(err)
				}
			}
			// 1. Trade sum 278 + 145 (direct credit to carry) + duplicate submission replay (must credit once).
			d := 0.5
			tradeQ := `\(278 + 145 = ?\)`
			noTradeQ := `\(231 + 145 = ?\)`
			h.app.eng.SetStudyAnchorBatch(who.ID, "arith.add.triple", map[string]engine.Anchor{
				tradeQ:   {Answer: "423", Explanation: "423", Difficulty: &d, SkillDemand: []string{"arith.add.carry"}, HasSkillDemand: true},
				noTradeQ: {Answer: "376", Explanation: "376", Difficulty: &d, SkillDemand: []string{"arith.add.double"}, HasSkillDemand: true},
			})
			submitStudyJSON(t, h, who, "arith.add.triple", tradeQ, "423", "g3-trade-1", 1)
			submitStudyJSON(t, h, who, "arith.add.triple", tradeQ, "423", "g3-trade-1", 1) // duplicate replay
			submitStudyJSON(t, h, who, "arith.add.triple", noTradeQ, "376", "g3-notrade-1", 1)
			submitStudyJSON(t, h, who, "arith.add.triple", tradeQ, "400", "g3-miss-1", 1) // explicit miss -> zero credit

			h = reopen()
			engine.WithFIReMode(mode)(h.app.eng)
			if err := h.app.eng.ProcessStudyEffects(who.ID, 50); err != nil {
				t.Fatal(err)
			}
			// Dry run must never move a live due date.
			if _, err := h.app.eng.FIReDryRun(time.Now().UTC()); err != nil {
				t.Fatal(err)
			}
			// Two-learner isolation: other learner must have zero credit from who.
			if accOther, _ := h.db.AccountOf(other.ID, "arith.add.carry", 0); accOther.RetainedUnits != 0 {
				t.Fatalf("mode=%s cross-learner spillover: other got %d units", mode, accOther.RetainedUnits)
			}
			pCarry, _ := h.db.GetProgress(who.ID, "arith.add.carry")
			if pCarry == nil || pCarry.NextReviewDue == nil || pCarry.NextReviewDue.Unix() != duePast.Unix() {
				t.Fatalf("mode=%s shadow FIRe mutated live due date: got %+v want %v", mode, pCarry, duePast)
			}
			pTriple, _ := h.db.GetProgress(who.ID, "arith.add.triple")
			sky, err := h.app.buildGrade4Sky(who.ID, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			_, prim := grade4Home(t, h, who)
			accCarry, _ := h.db.AccountOf(who.ID, "arith.add.carry", 0)
			accDouble, _ := h.db.AccountOf(who.ID, "arith.add.double", 0)
			return pTriple.Status, pTriple.Streak, pTriple.Attempts, pCarry.NextReviewDue.UTC().Format(time.RFC3339), sky.LitStars, prim.ConceptID, accCarry.RetainedUnits, accDouble.RetainedUnits
		}
		offStatus, offStreak, offAtt, offDue, offStars, offNext, offCarry, offDouble := runMatched(fire.Off)
		shStatus, shStreak, shAtt, shDue, shStars, shNext, shCarry, shDouble := runMatched(fire.Shadow)
		if offStatus != shStatus || offStreak != shStreak || offAtt != shAtt || offDue != shDue || offStars != shStars || offNext != shNext {
			t.Fatalf("FIRe off vs shadow live parity diverged: off=(%s,%d,%d,%s,%d,%s) shadow=(%s,%d,%d,%s,%d,%s)",
				offStatus, offStreak, offAtt, offDue, offStars, offNext, shStatus, shStreak, shAtt, shDue, shStars, shNext)
		}
		if offCarry != 0 || offDouble != 0 {
			t.Fatalf("fire.Off allocated shadow units: carry=%d double=%d", offCarry, offDouble)
		}
		if shCarry != engine.Grade4ShadowUnitPerSkill || shDouble != engine.Grade4ShadowUnitPerSkill {
			t.Fatalf("fire.Shadow expected exact 1x quarter unit each (carry=%d double=%d, want %d)", shCarry, shDouble, engine.Grade4ShadowUnitPerSkill)
		}
	})

	// G4: Fluency timing audit: missing/zero elapsed uses neutral timing (no false fast bonus
	// or slow penalty), slow correct stays mathematically correct, fast wrong/dont_know never
	// get speed bonuses and extra_time accommodations are respected.
	t.Run("G4_fluency_timing_neutral_and_accommodations", func(t *testing.T) {
		h, _ := durableFixture(t, true)
		dag := h.app.eng.GetDAG()
		reg := h.app.eng.GetGeneratorRegistry()
		const target = "arith.add.single"
		runOne := func(elapsed float64, correct, dontKnow bool, extraTime float64) (belief float64, fast bool) {
			st, err := h.db.CreateStudent("Timing-Learner")
			if err != nil {
				t.Fatal(err)
			}
			if extraTime > 1.0 {
				if err := h.db.UpdateSettings(st.ID, fmt.Sprintf(`{"time_multiplier":%.1f}`, extraTime)); err != nil {
					t.Fatal(err)
				}
			}
			diagEng := diagnostic.NewEngine(dag, reg)
			sess := diagEng.StartWithPathFocus(dag.Order(), []string{target})
			sess.StudentID = st.ID
			if dontKnow {
				h.app.eng.SubmitDiagnosticDontKnow(sess, target, elapsed, 10.0)
			} else {
				h.app.eng.SubmitDiagnosticAnswerTimed(sess, target, correct, elapsed, 10.0)
			}
			sess.Lock()
			last := sess.Attempts[len(sess.Attempts)-1]
			sess.Unlock()
			if !dontKnow && last.Correct != correct {
				t.Fatalf("correctness altered by elapsed=%v: got %v want %v", elapsed, last.Correct, correct)
			}
			return sess.Belief(target), last.Fast
		}
		fastB, fastFlag := runOne(2.0, true, false, 1.0)
		zeroB, zeroFlag := runOne(0.0, true, false, 1.0)
		neutralB, neutralFlag := runOne(-2.0, true, false, 1.0)
		slowB, slowFlag := runOne(45.0, true, false, 1.0)
		accomB, _ := runOne(25.0, true, false, 2.0)
		plain25B, _ := runOne(25.0, true, false, 1.0)
		fastWrongB, _ := runOne(2.0, false, false, 1.0)
		slowWrongB, _ := runOne(45.0, false, false, 1.0)
		dkB, dkFlag := runOne(2.0, false, true, 1.0)

		if !fastFlag || slowFlag {
			t.Fatalf("expected fast=true at 2s (%v) and fast=false at 45s (%v)", fastFlag, slowFlag)
		}
		if zeroFlag || neutralFlag || math.Abs(zeroB-neutralB) > 1e-9 {
			t.Fatalf("missing/zero elapsed must use neutral timing (no false fast bonus): zero=(b=%.4f fast=%v) neutral=(b=%.4f fast=%v)",
				zeroB, zeroFlag, neutralB, neutralFlag)
		}
		if !(fastB > zeroB && zeroB > slowB) {
			t.Fatalf("expected fastB (%.4f) > neutral/zeroB (%.4f) > slowB (%.4f)", fastB, zeroB, slowB)
		}
		if accomB <= plain25B {
			t.Fatalf("2x extra_time accommodation did not protect 25s answer: accom=%.4f plain=%.4f", accomB, plain25B)
		}
		if math.Abs(fastWrongB-slowWrongB) > 1e-9 || dkFlag || math.Abs(dkB-slowWrongB) > 1e-9 {
			t.Fatalf("wrong or dont_know answer altered by speed: fastWrong=%.4f slowWrong=%.4f dk=(%.4f fast=%v)", fastWrongB, slowWrongB, dkB, dkFlag)
		}
	})
}
