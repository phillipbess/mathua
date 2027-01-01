package engine_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/solutions"
	"github.com/chuma-beep/mathua/internal/storage"
)

func newGrade4TestEngine(t *testing.T, enabled bool) (*engine.Engine, *generator.Registry) {
	t.Helper()
	if enabled {
		t.Setenv("MATHUA_GRADE4", "1")
	} else {
		t.Setenv("MATHUA_GRADE4", "0")
	}
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	all.Register(reg)
	sols, err := solutions.Load(filepath.Join("..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatal(err)
	}
	reg.SetSolutions(sols)
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	eng := engine.New(store, dag, reg, nil, nil)
	return eng, reg
}

func TestGrade4FormGradingRejectsUnchangedBypasses(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// 1. frac.mixed.convert: improper -> mixed must reject unchanged 8/7 and accept 1 1/7.
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", "8/7"); res.Correct {
		t.Fatalf("expected 8/7 unchanged to be rejected for mixed form, got %+v", res)
	} else if !strings.Contains(strings.ToLower(res.Feedback), "mixed number") {
		t.Fatalf("expected mixed-number guidance, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", "1 1/7"); !res.Correct {
		t.Fatalf("expected 1 1/7 accepted, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", `1 \frac{1}{7}`); !res.Correct {
		t.Fatalf("expected MathLive 1 \\frac{1}{7} accepted, got %+v", res)
	}

	// Reverse direction: mixed -> improper must reject unchanged 2 3/4 and accept 11/4.
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(2 \frac{3}{4}\) to an improper fraction.`, "11/4", "2 3/4"); res.Correct {
		t.Fatalf("expected 2 3/4 unchanged to be rejected for improper form, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(2 \frac{3}{4}\) to an improper fraction.`, "11/4", `\frac{11}{4}`); !res.Correct {
		t.Fatalf("expected \\frac{11}{4} accepted, got %+v", res)
	}

	// 2. frac.basics.equivalent: 4/6 unchanged must be rejected when scaling by 3 -> 12/18.
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", `Find an equivalent fraction to \(\frac{4}{6}\) by multiplying numerator and denominator by 3.`, "12/18", "4/6"); res.Correct {
		t.Fatalf("expected 4/6 unchanged rejected for 12/18, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", `Find an equivalent fraction to \(\frac{4}{6}\) by multiplying numerator and denominator by 3.`, "12/18", "2/3"); res.Correct {
		t.Fatalf("expected 2/3 rejected for 12/18, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", `Find an equivalent fraction to \(\frac{4}{6}\) by multiplying numerator and denominator by 3.`, "12/18", `\frac{12}{18}`); !res.Correct {
		t.Fatalf("expected \\frac{12}{18} accepted, got %+v", res)
	}

	// 3. arith.dec.intro: 2.6 unchanged must be rejected; both 2 6/10 and simplified 2 3/5 accepted.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.6 as a mixed number.", "2 6/10", "2.6"); res.Correct {
		t.Fatalf("expected 2.6 unchanged rejected, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.6 as a mixed number.", "2 6/10", "2 6/10"); !res.Correct {
		t.Fatalf("expected 2 6/10 accepted, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.6 as a mixed number.", "2 6/10", "2 3/5"); !res.Correct {
		t.Fatalf("expected valid simplified mixed form 2 3/5 accepted, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.37 as a mixed number.", "2 37/100", "2.37"); res.Correct {
		t.Fatalf("expected 2.37 unchanged rejected, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.37 as a mixed number.", "2 37/100", "2 37/100"); !res.Correct {
		t.Fatalf("expected 2 37/100 accepted, got %+v", res)
	}

	// 4. frac.basics.number_line: fraction form required, decimal rejected, equivalent fraction accepted.
	if res := eng.GradeAnswerForQuestion("frac.basics.number_line", "A number line from 0 to 1 is split into 5 equal jumps. A point sits 1 jump to the right of 0. What fraction names this point?", "1/5", "0.2"); res.Correct {
		t.Fatalf("expected decimal 0.2 rejected when fraction requested, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.number_line", "A number line from 0 to 1 is split into 4 equal jumps. A point sits 2 jumps to the left of 1. What fraction names this point?", "2/4", "1/2"); !res.Correct {
		t.Fatalf("expected equivalent fraction 1/2 accepted for 2/4, got %+v", res)
	}

	// 5. arith.div.remainder: 11 ÷ 2 -> 2 must NOT call it a counting error; must ask if another group of 2 fits.
	if res := eng.GradeAnswerForQuestion("arith.div.remainder", "What is the remainder when 11 is divided by 2?", "1", "2"); res.Correct {
		t.Fatalf("expected 2 rejected as remainder mod 2")
	} else if strings.Contains(strings.ToLower(res.Diagnosis), "one away") || !strings.Contains(res.Diagnosis, "another full group of 2") {
		t.Fatalf("unexpected remainder diagnosis: %q", res.Diagnosis)
	}
}

func TestGrade4CoherenceGeneratorsAndExplanations(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// arith.dec.compare must test real comparison (<, >, =) with zero "generated instance" boilerplate.
	ops := map[string]int{}
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("arith.dec.compare", generator.GeneratorContext{KPOrdinal: (i % 3) + 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "generated instance") {
			t.Fatalf("arith.dec.compare still has boilerplate: %q", p.Explanation)
		}
		ops[p.Facts["op"]]++
		if res := eng.GradeAnswerForQuestion("arith.dec.compare", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("arith.dec.compare failed grading own answer %q: %+v", p.Answer, res)
		}
		if res := eng.GradeAnswerForQuestion("arith.dec.compare", p.Question, p.Answer, p.Facts["op"]); !res.Correct {
			t.Fatalf("arith.dec.compare failed grading symbol %q for %q: %+v", p.Facts["op"], p.Answer, res)
		}
	}
	if ops["<"] == 0 || ops[">"] == 0 || ops["="] == 0 {
		t.Fatalf("arith.dec.compare must sample <, > and =, got %+v", ops)
	}

	// arith.ops.compensation must never show "generated instance".
	for kp := 1; kp <= 3; kp++ {
		p, err := reg.GenerateContext("arith.ops.compensation", generator.GeneratorContext{KPOrdinal: kp})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "generated instance") {
			t.Fatalf("arith.ops.compensation KP%d has boilerplate: %q", kp, p.Explanation)
		}
	}

	// arith.sub.zeros must show explicit trade steps.
	for i := 0; i < 30; i++ {
		p, err := reg.GenerateContext("arith.sub.zeros", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.Explanation, "Trade 1 hundred for 10 tens") {
			t.Fatalf("arith.sub.zeros missing explicit trade: %q", p.Explanation)
		}
	}

	// arith.div.interpret_remainder must include exact fits (remainder 0) where needed == quotient.
	exactFits := 0
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("arith.div.interpret_remainder", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["remainder"] == "0" {
			exactFits++
			if p.Answer != p.Facts["quotient"] {
				t.Fatalf("exact fit should not add 1: ans=%q facts=%+v", p.Answer, p.Facts)
			}
		}
	}
	if exactFits == 0 {
		t.Fatalf("arith.div.interpret_remainder never generated an exact fit")
	}

	// frac.basics.parts must include improper fractions (num > den) to defeat "bigger = denominator".
	impropers := 0
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("frac.basics.parts", generator.GeneratorContext{Difficulty: 0.5})
		if err != nil {
			t.Fatal(err)
		}
		n, err1 := strconv.Atoi(p.Facts["num"])
		d, err2 := strconv.Atoi(p.Facts["den"])
		if err1 != nil || err2 != nil {
			t.Fatalf("invalid num/den facts: %+v", p.Facts)
		}
		if n > d {
			impropers++
		}
	}
	if impropers == 0 {
		t.Fatalf("frac.basics.parts never sampled an improper fraction")
	}

	// frac.basics.concept must mix equal parts with unequal-parts discrimination choice items.
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		// Learn requests a batch, while Review generates a single item.
		ctx := generator.GeneratorContext{Difficulty: 0.4}
		var p generator.Problem
		if i%2 == 0 {
			batch, err := reg.BatchGenerateContext("frac.basics.concept", 1, ctx)
			if err != nil || len(batch) != 1 {
				t.Fatalf("practice batch: %v, %v", batch, err)
			}
			p = batch[0]
		} else {
			var err error
			p, err = reg.GenerateContext("frac.basics.concept", ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
		equal := p.Facts["equal"]
		seen[equal] = true
		if equal == "" {
			continue // Construct a fraction without choices.
		}
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 2 || opts["A"] == opts["B"] {
			t.Fatalf("expected two distinct choices: %q", p.Question)
		}
		for letter, option := range opts {
			want := (equal == "1") == strings.EqualFold(option, "yes")
			if eng.GradeAnswerForQuestion("frac.basics.concept", p.Question, p.Answer, letter).Correct != want {
				t.Fatalf("incorrect verdict for %s in %q", letter, p.Question)
			}
		}
	}
	if !seen["0"] || !seen["1"] || !seen[""] {
		t.Fatalf("missing equal, unequal or open fraction task: %v", seen)
	}

	for _, kp := range []int{0, 1} {
		p, err := reg.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{KPOrdinal: kp})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "by multiplying") || !strings.Contains(p.Question, "with denominator") {
			t.Fatalf("equivalent fraction prompt should ask for target denominator without giving away the factor (kp=%d): %q", kp, p.Question)
		}
		original := p.Facts["num"] + "/" + p.Facts["den"]
		if eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, original).Correct ||
			!eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, p.Answer).Correct {
			t.Fatalf("expected the requested form in %q", p.Question)
		}
	}

	// frac.ops.benchmark must include exact halves and zero decimal notes.
	sawHalf := false
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("frac.ops.benchmark", generator.GeneratorContext{Difficulty: 0.5})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "0.5.") || strings.Contains(p.Explanation, "about 0.") {
			t.Fatalf("frac.ops.benchmark still uses decimal notes: %q", p.Explanation)
		}
		if strings.Contains(p.Explanation, "equal to 1/2") {
			sawHalf = true
		}
	}
	if !sawHalf {
		t.Fatalf("frac.ops.benchmark never included an exact half")
	}

	// frac.ops.compare must avoid decimals and cross-multiplying.
	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{Difficulty: 0.5})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "cross-multiplying") || strings.Contains(p.Explanation, "works out to about") {
			t.Fatalf("frac.ops.compare still uses decimal/cross-product schema: %q", p.Explanation)
		}
	}

	// frac.add.same must never say "size of one whole".
	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("frac.add.same", generator.GeneratorContext{Difficulty: 0.5})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "size of one whole") {
			t.Fatalf("frac.add.same still calls denominator size of one whole: %q", p.Explanation)
		}
	}

	// arith.dec.intro must sample both tenths and hundredths.
	sawTenths, sawHundredths := false, false
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{Difficulty: 0.5})
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(p.Answer, "/10") {
			sawTenths = true
		}
		if strings.HasSuffix(p.Answer, "/100") {
			sawHundredths = true
		}
	}
	if !sawTenths || !sawHundredths {
		t.Fatalf("arith.dec.intro must sample both tenths and hundredths: tenths=%v hundredths=%v", sawTenths, sawHundredths)
	}
}

func TestGrade4CoherencePreservesFlagOffBehavior(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, false)
	// Flag-off retains upstream numeric equivalence on frac.mixed.convert.
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(\frac{8}{7}\) to a mixed number.`, "1 1/7", "8/7"); !res.Correct {
		t.Fatalf("flag-off altered upstream frac.mixed.convert grading: %+v", res)
	}
	// Flag-off keeps upstream arith.dec.compare integer subtraction format.
	p, err := reg.GenerateContext("arith.dec.compare", generator.GeneratorContext{KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.Question, "How much larger is") {
		t.Fatalf("flag-off altered upstream arith.dec.compare: %q", p.Question)
	}
}

func TestGrade4GeometryCoherenceAndDiagnosis(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// Inline A-D choice resolution on numeric-typed geometry concepts.
	qAngle := "An angle measures 90 degrees.\n\nA) Acute angle\n\nB) Right angle\n\nC) Obtuse angle\n\nD) Straight angle"
	if res := eng.GradeAnswerForQuestion("geo.basic.angles", qAngle, "Right angle", "B"); !res.Correct {
		t.Fatalf("expected letter B to pass geo.basic.angles: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angles", qAngle, "Right angle", "A"); res.Correct {
		t.Fatalf("expected wrong letter A to fail geo.basic.angles: %+v", res)
	}

	// The very same crossing can be a right angle or a different angle.
	// Keep "not enough information" usable for an unmeasured angle, and
	// point back to evidence without naming the key when a clue exists.
	const pairOptions = "\n\nA) Perpendicular\n\nB) Not enough information\n\nC) Parallel\n\nD) Intersecting, not perpendicular"
	for _, tc := range []struct{ clue, key, answer string }{
		{"Two straight harbor paths cross like an X.", "Not enough information", "B"},
		{"Two straight harbor paths cross like an X. One angle measures 90 degrees.", "Perpendicular", "A"},
		{"Two straight harbor paths cross like an X, making angles of 55 degrees and 125 degrees.", "Intersecting, not perpendicular", "D"},
		{"Compare the top and bottom edges of a rectangular plank.", "Parallel", "C"},
	} {
		q := tc.clue + " Which description can you be sure of?" + pairOptions
		for letter := range generator.ChoiceOptions(q) {
			r := eng.GradeAnswerForQuestion("geo.basic.points_lines", q, tc.key, letter)
			if r.Correct != (letter == tc.answer) {
				t.Fatalf("line relationship %q option %s scored incorrectly", tc.clue, letter)
			}
			if letter == tc.answer {
				continue
			}
			if r.Diagnosis == "" || strings.Contains(r.Diagnosis, "The answer is") {
				t.Fatalf("missing or revealing cue for %s on %q: %q", letter, tc.clue, r.Diagnosis)
			}
			if letter == "B" && (!strings.Contains(r.Diagnosis, "clue") || strings.Contains(strings.ToLower(r.Diagnosis), strings.ToLower(tc.key))) {
				t.Fatalf("ask which clue settles %q without revealing %q: %q", tc.clue, tc.key, r.Diagnosis)
			}
		}
	}

	// A No with a false reason is still a miss. Do not send a child
	// looking for the size of an angle which may not exist.
	const parallelRoads = "Two straight lines run east to west and stay 3 blocks apart on a map. Are they perpendicular?\n\nA) No, they meet without forming square corners\n\nB) No, they stay the same distance apart and never meet\n\nC) Yes, the slanted lines meet at square corners\n\nD) Yes, one line is horizontal and the other vertical"
	const roadKey = "No, they stay the same distance apart and never meet"
	for letter, option := range generator.ChoiceOptions(parallelRoads) {
		got := eng.GradeAnswerForQuestion("geo.basic.points_lines", parallelRoads, roadKey, letter)
		typed := eng.GradeAnswerForQuestion("geo.basic.points_lines", parallelRoads, roadKey, option)
		if got.Correct != (option == roadKey) || typed.Correct != got.Correct || typed.Diagnosis != got.Diagnosis {
			t.Fatalf("inconsistent reason for %q: %+v", option, got)
		}
		if !got.Correct && (!strings.Contains(got.Diagnosis, "meet?") || !strings.Contains(got.Diagnosis, "square corner")) {
			t.Fatalf("check for a crossing first: %q", got.Diagnosis)
		}
	}

	// Optional degree symbol and non-presumptive protractor diagnosis (both ray orders).
	qProt := "On a protractor, one ray of an angle points to 20 degrees and the other ray points to 75 degrees on the same scale. What is the measure of the angle, in degrees?"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qProt, "55", "55°"); !res.Correct {
		t.Fatalf("expected 55° to pass geo.basic.angle_measure: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qProt, "55", "75"); res.Correct || !strings.Contains(res.Diagnosis, "Does the other ray start at 0 degrees?") || strings.Contains(res.Diagnosis, "You read") {
		t.Fatalf("expected non-presumptive protractor clue, got %+v", res)
	}
	qProtRev := "On a protractor, one ray of an angle points to 115 degrees and the other ray points to 35 degrees on the same scale. What is the measure of the angle, in degrees?"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qProtRev, "80", "115"); res.Correct || !strings.Contains(res.Diagnosis, "Does the other ray start at 0 degrees?") {
		t.Fatalf("expected reversed protractor clue, got %+v", res)
	}

	// Non-presumptive perimeter misconception clues.
	qPerim := "A rectangular garden is 9 meters long and 5 meters wide. What is its perimeter, in meters?"
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerim, "28", "14"); res.Correct || !strings.Contains(res.Diagnosis, "14 m covers two sides") || strings.Contains(res.Diagnosis, "You added") {
		t.Fatalf("expected non-presumptive two-sides perimeter clue, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerim, "28", "45"); res.Correct || !strings.Contains(res.Diagnosis, "area") {
		t.Fatalf("expected area-vs-perimeter clue, got %+v", res)
	}
	qMissW := "A rectangular room has a perimeter of 30 meters and a length of 9 meters. What is its width, in meters?"
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qMissW, "6", "21"); res.Correct || !strings.Contains(res.Diagnosis, "both 9-meter lengths") {
		t.Fatalf("expected missing-width P-L clue, got %+v", res)
	}

	// Area misconception clues.
	qArea := "A rectangular floor is 8 meters long and 5 meters wide. What is its area, in square meters?"
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qArea, "40", "26"); res.Correct || !strings.Contains(res.Diagnosis, "perimeter") {
		t.Fatalf("expected perimeter-vs-area clue, got %+v", res)
	}
	qSqArea := "A square tile patio has a side length of 7 feet. What is its area, in square feet?"
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qSqArea, "49", "28"); res.Correct || !strings.Contains(res.Diagnosis, "perimeter") {
		t.Fatalf("expected square perimeter-vs-area clue, got %+v", res)
	}

	// Symmetry fold-choice grading and entire-outline misconception clues.
	qFold := "A rhombus has four 6 cm sides and angles of 60 and 120 degrees. Which fold line is a line of symmetry?\n\nA) A line joining the midpoints of two opposite sides\n\nB) A diagonal connecting two opposite corners\n\nC) A fold through just one 60-degree corner and a side midpoint\n\nD) No fold line makes the entire outline coincide"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qFold, "A diagonal connecting two opposite corners", "B"); !res.Correct {
		t.Fatalf("expected letter B to pass symmetry fold-choice: %+v", res)
	}
	qRectSym := "How many lines of symmetry does a rectangle that is 10 cm long and 4 cm wide (not a square) have?"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qRectSym, "2", "4"); res.Correct || !strings.Contains(res.Diagnosis, "whole outline") {
		t.Fatalf("expected non-square rectangle diagonal clue, got %+v", res)
	}
	qParaSym := "How many lines of symmetry does a slanted parallelogram with sides 9 m and 5 m and angles 70 and 110 degrees (neither a rectangle nor a rhombus) have?"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qParaSym, "0", "2"); res.Correct || !strings.Contains(res.Diagnosis, "entire outline") {
		t.Fatalf("expected zero-symmetry entire-outline clue, got %+v", res)
	}
}

func TestGrade4RetrospectiveBatch1To3Fixes(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. arith.add.double must never require carrying in ordinary Grade 4 practice/review, and never mention carry.
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("arith.add.double", generator.GeneratorContext{Difficulty: float64(i%2) * 0.8})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a%10+b%10 >= 10 || a/10+b/10 >= 10 {
			t.Fatalf("arith.add.double required regrouping before carry lesson: %d + %d", a, b)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "carry") {
			t.Fatalf("arith.add.double explanation mentions carry: %q", p.Explanation)
		}
	}

	// 2. arith.add.single: 8 + 1 / small sums never trigger carry instructions, and off-by-1 gets count-on cue.
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("arith.add.single", generator.GeneratorContext{Difficulty: 0.4})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "carry") {
			t.Fatalf("arith.add.single leaked carry text: %q", p.Explanation)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.add.single", `\(3 + 4 = ?\)`, "7", "6"); res.Correct || !strings.Contains(res.Diagnosis, "Start at 4 and count on 3 more") {
		t.Fatalf("expected count-on diagnosis for 3+4->6, got %+v", res)
	}

	for _, input := range []string{"9", "11"} {
		res := eng.GradeAnswerForQuestion("arith.add.single", "$3 + 7 = ?$", "10", input)
		if res.Correct || !strings.Contains(res.Diagnosis, "first jump") || strings.Contains(res.Diagnosis, "10") {
			t.Errorf("count-on cue should start with a jump and leave the result open: %q", res.Diagnosis)
		}
	}

	// 3. arith.add.carry: practice (KP 1) mixes no-trade contrasts and explains tens-to-hundreds trade when >= 100;
	// independent checks (KP 0: quiz/review/diagnostic) must always require genuine ones-column carrying.
	sawNoTrade, sawOver100 := false, false
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("arith.add.carry", generator.GeneratorContext{Difficulty: 0.7, KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a%10+b%10 < 10 {
			sawNoTrade = true
		}
		if a+b >= 100 {
			sawOver100 = true
			if !strings.Contains(p.Explanation, "1 hundred") {
				t.Fatalf("arith.add.carry %d+%d=%d missing tens-to-hundreds trade: %q", a, b, a+b, p.Explanation)
			}
		}
	}
	if !sawNoTrade || !sawOver100 {
		t.Fatalf("arith.add.carry KP 1 practice missing contrast or >=100 trade: noTrade=%v over100=%v", sawNoTrade, sawOver100)
	}
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("arith.add.carry", generator.GeneratorContext{Difficulty: 0.7, KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a%10+b%10 < 10 {
			t.Fatalf("arith.add.carry KP 0 independent draw %d served no-trade sum %d + %d (%q)", i, a, b, p.Question)
		}
	}

	// 4. arith.add.triple: targeted column-mismatch clue for 202 + 152 -> 344.
	if res := eng.GradeAnswerForQuestion("arith.add.triple", `\(202 + 152 = ?\)`, "354", "344"); res.Correct || !strings.Contains(res.Diagnosis, "tens column") {
		t.Fatalf("expected tens-column diagnosis for 202+152->344, got %+v", res)
	}

	// 4b. arith.mult.two_by_two & area_model: forgetting the two cross-boxes (tens*tens + ones*ones) gets explicit clue.
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 23 x 14? (enter a number)", "322", "212"); res.Correct || !strings.Contains(res.Diagnosis, "cross-boxes") {
		t.Fatalf("expected cross-box diagnosis for 23x14->212, got %+v", res)
	}
	// 4c. arith.factor.find KP 1 comma-separated factor set grading + KP 2 inline MC grading.
	if res := eng.GradeAnswerForQuestion("arith.factor.find", "List all factors of 20. Answer with numbers separated by commas.", "1,2,4,5,10,20", "20, 10, 5, 4, 2, 1"); !res.Correct {
		t.Fatalf("expected unordered comma factor list to pass: %+v", res)
	}
	qFactMC := "Which pair is a factor pair of 42?\n\nA) 4 and 11\n\nB) 6 and 7\n\nC) 8 and 5\n\nD) 9 and 5"
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qFactMC, "6 and 7", "B"); !res.Correct {
		t.Fatalf("expected MC letter B to pass on factor.find KP 2: %+v", res)
	}

	// 5. arith.add.four_digit, arith.ops.near_doubles, arith.div.partial_quotients: zero "generated instance" boilerplate!
	for _, cid := range []string{"arith.add.four_digit", "arith.ops.near_doubles", "arith.div.partial_quotients"} {
		for kp := 1; kp <= 3; kp++ {
			for i := 0; i < 15; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{KPOrdinal: kp})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(strings.ToLower(p.Explanation), "generated instance") {
					t.Fatalf("%s KP%d leaked generated-instance boilerplate: %q", cid, kp, p.Explanation)
				}
				if cid == "arith.add.four_digit" {
					a, _ := strconv.Atoi(p.Facts["a"])
					if a >= 10000 {
						t.Fatalf("arith.add.four_digit KP%d leaked 5-digit addend %d", kp, a)
					}
				}
			}
		}
	}

	// 6. arith.place.hundreds & thousands: never reveal place name in prompt and vary place units.
	for _, cid := range []string{"arith.place.hundreds", "arith.place.thousands"} {
		seenUnits := map[string]bool{}
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext(cid, generator.GeneratorContext{Difficulty: 0.5})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(p.Question, "is in the ") {
				t.Fatalf("%s prompt still reveals place name: %q", cid, p.Question)
			}
			seenUnits[p.Facts["place_unit"]] = true
		}
		if len(seenUnits) < 3 {
			t.Fatalf("%s did not vary across place units: %v", cid, seenUnits)
		}
	}

	// 7. arith.div.concept: never repeats worked 24 / 6 example verbatim.
	for i := 0; i < 100; i++ {
		p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["total"] == "24" && (p.Facts["groups"] == "6" || p.Facts["per_group"] == "6") {
			t.Fatalf("arith.div.concept repeated worked 24/6 example: %q", p.Question)
		}
	}

	// 8. arith.div.interpret_remainder: conceptual remainder clues only when mathematically valid.
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", "61 marbles fit 4 per jar. How many jars are needed to hold all 61 marbles?", "16", "15"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "one away") || !strings.Contains(res.Diagnosis, "leftover") {
		t.Fatalf("expected conceptual remainder clue for needed 15/16, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", "You have 61 marbles. You put 4 marbles in each jar. How many full jars can you fill?", "15", "14"); res.Correct || strings.Contains(res.Diagnosis, "leftover") {
		t.Fatalf("full-jars 14/15 must not emit false leftover-spot clue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", "63 marbles fit 9 per jar. How many jars are needed to hold all 63 marbles?", "7", "6"); res.Correct || strings.Contains(res.Diagnosis, "leftover") {
		t.Fatalf("exact-fit 6/7 must not emit false leftover-spot clue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", "63 marbles fit 9 per jar. How many jars are needed to hold all 63 marbles?", "7", "8"); res.Correct || !strings.Contains(res.Diagnosis, "0 left over") {
		t.Fatalf("exact-fit 8/7 should note 0 left over: %+v", res)
	}

	// 8b. arith.ops.near_doubles: KP1 includes reversed uncued sums; KP2 serves comparisons with both gap 1 and gap 2.
	sawRevND, sawGap1, sawGap2 := false, false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.ops.near_doubles", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p1.Question, "Use the double") {
			t.Fatalf("near_doubles KP1 still cues strategy: %q", p1.Question)
		}
		a, _ := strconv.Atoi(p1.Facts["a"])
		if strings.Contains(p1.Question, strconv.Itoa(a+1)+" + "+strconv.Itoa(a)) {
			sawRevND = true
		}
		p2, err := reg.GenerateContext("arith.ops.near_doubles", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "How much more than the double") {
			t.Fatalf("near_doubles KP2 did not serve comparison matching section title: %q", p2.Question)
		}
		if p2.Answer == "1" {
			sawGap1 = true
		}
		if p2.Answer == "2" {
			sawGap2 = true
		}
	}
	if !sawRevND || !sawGap1 || !sawGap2 {
		t.Fatalf("near_doubles missing reversed or gap variety: rev=%v gap1=%v gap2=%v", sawRevND, sawGap1, sawGap2)
	}

	// 8c. arith.mult.tables: strictly within 1..12 even at Difficulty=1.0 and excludes worked 3x4, 5x7, 6x7.
	for i := 0; i < 150; i++ {
		p, err := reg.GenerateContext("arith.mult.tables", generator.GeneratorContext{Difficulty: 1.0})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a < 1 || a > 12 || b < 1 || b > 12 {
			t.Fatalf("mult.tables out of 1..12 bounds: %d x %d", a, b)
		}
		if (a == 3 && b == 4) || (a == 4 && b == 3) || (a == 5 && b == 7) || (a == 7 && b == 5) || (a == 6 && b == 7) || (a == 7 && b == 6) {
			t.Fatalf("mult.tables leaked worked example %d x %d", a, b)
		}
	}

	// 8d. arith.add.four_digit KP2: includes column-trade checks alongside sums.
	sawTradeCheck := false
	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "require a trade") {
			sawTradeCheck = true
		}
	}
	if !sawTradeCheck {
		t.Fatalf("arith.add.four_digit KP2 never served a column-trade check")
	}

	// 9. frac.mixed.convert: KP1 stays mixed->improper and KP2 stays improper->mixed so retries keep direction.
	for i := 0; i < 30; i++ {
		p1, err := reg.GenerateContext("frac.mixed.convert", generator.GeneratorContext{KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "improper fraction") {
			t.Fatalf("frac.mixed.convert KP1 switched direction: %q", p1.Question)
		}
		p2, err := reg.GenerateContext("frac.mixed.convert", generator.GeneratorContext{KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "mixed number") {
			t.Fatalf("frac.mixed.convert KP2 switched direction: %q", p2.Question)
		}
	}

	// 10. arith.dec.compare KP3: includes different-ones pairs (e.g. 2.9 vs 3.01) so ignoring ones fails.
	sawDiffOnes := false
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("arith.dec.compare", generator.GeneratorContext{KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "Compare the ones place first") {
			sawDiffOnes = true
		}
	}
	if !sawDiffOnes {
		t.Fatalf("arith.dec.compare KP3 never served different-ones pairs")
	}
}

func TestGrade4Batch5Diagnostics(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// 1. arith.factor.find single-candidate MC suppresses "off by one" (8 vs 9) with divisibility check.
	qSingle := "Which number is NOT a factor of 36?\n\nA) 8\n\nB) 9\n\nC) 4\n\nD) 6"
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qSingle, "8", "B"); res.Correct {
		t.Fatalf("expected B (9) rejected for NOT a factor of 36")
	} else if !strings.Contains(res.Diagnosis, "divides evenly with nothing left over") || strings.Contains(strings.ToLower(res.Diagnosis), "off by one") {
		t.Fatalf("unexpected single-candidate factor.find diagnosis: %q", res.Diagnosis)
	}

	// 2. Coach a missing factor differently from a multiple. Leave the
	// complete list for the worked solution, even with shuffled choices.
	qList := "Which list shows ALL factors of 20?\n\nA) 1, 2, 4, 5, 10, 20\n\nB) 1, 2, 4, 5, 10\n\nC) 2, 4, 5, 10\n\nD) 20, 40, 60, 80"
	const fullList = "1, 2, 4, 5, 10, 20"
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qList, fullList, "A"); !res.Correct || res.Diagnosis != "" {
		t.Fatalf("expected complete factor list accepted without correction, got correct=%v diag=%q", res.Correct, res.Diagnosis)
	}
	for _, tc := range []struct{ pick, cue string }{{"B", "factor pairs"}, {"C", "factor pairs"}, {"D", "divide 20 evenly"}} {
		res := eng.GradeAnswerForQuestion("arith.factor.find", qList, fullList, tc.pick)
		if res.Correct || !strings.Contains(res.Diagnosis, tc.cue) || strings.Contains(res.Diagnosis, fullList) || strings.Contains(res.Diagnosis, "choose A") {
			t.Fatalf("expected a factor check without the keyed list for %s, got correct=%v diag=%q", tc.pick, res.Correct, res.Diagnosis)
		}
	}
	qPair := "Which pair is a factor pair of 54?\n\nA) 6 and 9\n\nB) 4 and 14\n\nC) 7 and 8\n\nD) 5 and 11"
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qPair, "6 and 9", "B"); res.Correct || !strings.Contains(res.Diagnosis, "4 x 14 = 56") || strings.Contains(res.Diagnosis, "6 and 9") || strings.Contains(res.Diagnosis, "both divide") {
		t.Fatalf("expected the selected pair product without a solution on factor pair MC miss, got correct=%v diag=%q", res.Correct, res.Diagnosis)
	}

	// 3. arith.mult.two_by_two KP 3 estimate diagnoses exact product and never fires cross-box exact-product hint.
	qEst := "A workshop packs 41 crates with 14 lanterns in each crate. Round each factor to the nearest ten to estimate the total number of lanterns. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEst, "400", "574"); res.Correct {
		t.Fatalf("expected exact product 574 rejected on rounded estimate")
	} else if !strings.Contains(res.Diagnosis, "574 is the exact product") || !strings.Contains(res.Diagnosis, "41 -> 40 and 14 -> 10") {
		t.Fatalf("expected exact-vs-estimate diagnosis, got %q", res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEst, "400", "404"); res.Correct || strings.Contains(res.Diagnosis, "cross-boxes") {
		t.Fatalf("estimate prompt must never fire exact cross-boxes diagnosis, got correct=%v diag=%q", res.Correct, res.Diagnosis)
	}
}

func TestGrade4Batch6GradingAndDiagnostics(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// 1. Unevaluated arithmetic expression copier block (evalExpression bypass defeated).
	if res := eng.GradeAnswerForQuestion("arith.order_ops.basic", "Evaluate: 5 + 3 x 4 (enter a number)", "17", "5 + 3 * 4"); res.Correct {
		t.Fatalf("expected unevaluated 5 + 3 * 4 rejected on order_ops.basic")
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.double", "What is 68 - 25? (enter a number)", "43", "68 - 25"); res.Correct {
		t.Fatalf("expected unevaluated 68 - 25 rejected on sub.double")
	}
	if res := eng.GradeAnswerForQuestion("arith.order_ops.basic", "Evaluate: 5 + 3 x 4 (enter a number)", "17", "32"); res.Correct || !strings.Contains(res.Diagnosis, "added 5 + 3 first") {
		t.Fatalf("expected left-to-right diagnosis on 5 + 3 x 4 = 32, got %+v", res)
	}

	// 2. arith.place.expanded: accepts + and commas and 4-digit thousands commas; rejects unchanged, 0-term, wrong order; KP 2 accepts 6,048 and diagnoses 648.
	qExp1 := "Write 4,305 as a sum of its nonzero place values, largest first. Skip zero digits."
	for _, good := range []string{"4000,300,5", "4000, 300, 5", "4,000, 300, 5", "4000 + 300 + 5", "4,000 + 300 + 5"} {
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExp1, "4000,300,5", good); !res.Correct {
			t.Fatalf("expanded KP 1 rejected valid %q: %+v", good, res)
		}
	}
	for _, bad := range []string{"4305", "4,305", "4000,0,300,5", "5 + 300 + 4000", "4000 + 305"} {
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExp1, "4000,300,5", bad); res.Correct {
			t.Fatalf("expanded KP 1 accepted invalid %q", bad)
		}
	}
	qExp2 := "Write 6,000 + 40 + 8 as a single whole number. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExp2, "6048", "6,048"); !res.Correct {
		t.Fatalf("expanded KP 2 rejected valid comma-formatted 6,048: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExp2, "6048", "6000 + 40 + 8"); res.Correct {
		t.Fatalf("expanded KP 2 accepted unevaluated sum")
	}
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExp2, "6048", "648"); res.Correct || !strings.Contains(res.Diagnosis, "empty place column") {
		t.Fatalf("expanded KP 2 missing dropped-zero diagnosis: %+v", res)
	}

	// 3. arith.compare.whole: KP 1 accepts >/<=/letter; KP 2 accepts thousands commas and diagnoses greatest-to-least reversal.
	qCmp2 := "Order these numbers from least to greatest: 4,630; 987; 4,603."
	for _, good := range []string{"987,4603,4630", "987, 4,603, 4,630", "987; 4,603; 4,630", "987 < 4,603 < 4,630"} {
		if res := eng.GradeAnswerForQuestion("arith.compare.whole", qCmp2, "987,4603,4630", good); !res.Correct {
			t.Fatalf("compare.whole KP 2 rejected valid %q: %+v", good, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.compare.whole", qCmp2, "987,4603,4630", "4,630, 4,603, 987"); res.Correct || !strings.Contains(res.Diagnosis, "greatest to least") {
		t.Fatalf("compare.whole KP 2 missing reversal diagnosis: %+v", res)
	}

	// 4. arith.estimate.sum: exact, add-then-round and wrong-op diagnoses.
	qEst := "Round each number to the nearest hundred first, then subtract to estimate 640 - 260. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.estimate.sum", qEst, "300", "380"); res.Correct || !strings.Contains(res.Diagnosis, "exact result") {
		t.Fatalf("estimate.sum missing exact diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.estimate.sum", qEst, "300", "400"); res.Correct || !strings.Contains(res.Diagnosis, "exact answer afterward") {
		t.Fatalf("estimate.sum missing add-then-round diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.estimate.sum", qEst, "300", "900"); res.Correct || !strings.Contains(res.Diagnosis, "adds the rounded hundreds") {
		t.Fatalf("estimate.sum missing wrong-op diagnosis: %+v", res)
	}

	// 5. arith.time.elapsed: strips min/minutes, diagnoses base-100 clock error.
	qTime := "A workshop session starts at 2:45 p.m. and ends at 3:20 p.m. How many minutes does it last? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.time.elapsed", qTime, "35", "35 min"); !res.Correct {
		t.Fatalf("time.elapsed rejected valid '35 min': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.time.elapsed", qTime, "35", "75"); res.Correct || !strings.Contains(res.Diagnosis, "60 minutes") {
		t.Fatalf("time.elapsed missing base-100 diagnosis: %+v", res)
	}

	// 6. arith.money.change: strips cents/¢, rejects $135/$2, guides $1.35 and \$1.35 -> cents, diagnoses off-by-100 with plain $.
	qMoney := `An item costs \$3.65 and is paid for with a \$5.00 bill. What is the change in cents? (enter a number)`
	for _, good := range []string{"135", "135 cents", "135¢"} {
		if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "135", good); !res.Correct {
			t.Fatalf("money.change rejected valid %q: %+v", good, res)
		}
	}
	for _, badDollar := range []string{"$135", "$135 cents", "$2"} {
		if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "135", badDollar); res.Correct {
			t.Fatalf("money.change wrongly accepted dollar-prefixed %q as cents: %+v", badDollar, res)
		}
	}
	for _, dolEquiv := range []string{"$1.35", `\$1.35`, "1.35"} {
		if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "135", dolEquiv); res.Correct || !strings.Contains(res.Feedback, "total cents") {
			t.Fatalf("money.change missing dollar-to-cents unit cue for %q: %+v", dolEquiv, res)
		}
	}
	for _, nonDollarEquiv := range []string{"1.35 cents", "$1.354"} {
		if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "135", nonDollarEquiv); res.Correct || strings.Contains(res.Feedback, "right change in dollars") {
			t.Fatalf("money.change input %q should not claim right change in dollars: %+v", nonDollarEquiv, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "135", "235"); res.Correct || !strings.Contains(res.Diagnosis, "too high") || strings.Contains(res.Diagnosis, `\$`) {
		t.Fatalf("money.change off-by-100 diagnosis missing or leaked backslash: %+v", res)
	}

	// 7. arith.ops.making_ten KP 1 diagnoses entering nextTen itself (50 instead of 3 for 47).
	qM10 := "How much do you add to 47 to reach the next ten? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.ops.making_ten", qM10, "3", "50"); res.Correct || !strings.Contains(res.Diagnosis, "50 is the next ten itself") {
		t.Fatalf("making_ten KP 1 missing nextTen diagnosis: %+v", res)
	}
}

func TestGrade4Slice3MultiplicationGeneratorAndDiagnostics(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. Generator coverage across KP 0, 1, 2, 3: zero worked-example/think-prompt echoes, interior-zero rates & all 4-digit zero shapes.
	workedExcluded := map[string]bool{"346x4": true, "408x6": true, "2305x4": true, "3204x3": true, "1250x3": true}
	kp1Zero, kp2Zero, kp0Three, kp0Four := 0, 0, 0, 0
	shapes4 := map[string]bool{}
	var kp3BigFirst, kp3SmallFirst int

	for i := 0; i < 200; i++ {
		p1, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{Seed: int64(31000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(p1.Facts["a"])
		b1, _ := strconv.Atoi(p1.Facts["b"])
		if a1 < 100 || a1 > 999 || b1 < 2 || b1 > 9 {
			t.Fatalf("KP 1 out of range: a=%d b=%d q=%q", a1, b1, p1.Question)
		}
		if workedExcluded[strconv.Itoa(a1)+"x"+strconv.Itoa(b1)] {
			t.Fatalf("KP 1 repeated worked example %dx%d", a1, b1)
		}
		if p1.Facts["has_interior_zero"] == "true" {
			kp1Zero++
		}
		if strings.Contains(strings.ToLower(p1.Explanation), "generated instance") {
			t.Fatalf("KP 1 boilerplate explanation: %q", p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{Seed: int64(32000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		if a2 < 1000 || a2 > 9999 || b2 < 2 || b2 > 9 {
			t.Fatalf("KP 2 out of range: a=%d b=%d q=%q", a2, b2, p2.Question)
		}
		if workedExcluded[strconv.Itoa(a2)+"x"+strconv.Itoa(b2)] {
			t.Fatalf("KP 2 repeated worked example %dx%d", a2, b2)
		}
		if p2.Facts["has_interior_zero"] == "true" {
			kp2Zero++
			h := (a2 / 100) % 10
			te := (a2 / 10) % 10
			switch {
			case h == 0 && te == 0:
				shapes4["X,00Z"] = true
			case h == 0:
				shapes4["X,0YZ"] = true
			case te == 0:
				shapes4["X,Y0Z"] = true
			}
		}

		p3, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{Seed: int64(33000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		b3, _ := strconv.Atoi(p3.Facts["b"])
		if workedExcluded[strconv.Itoa(a3)+"x"+strconv.Itoa(b3)] {
			t.Fatalf("KP 3 repeated worked example %dx%d", a3, b3)
		}
		if strings.Index(p3.Question, p3.Facts["b"]) < strings.Index(p3.Question, p3.Facts["a"][:1]) {
			kp3SmallFirst++
		}
		if strings.Contains(p3.Question, "packs ") || strings.Contains(p3.Question, "marks ") {
			kp3BigFirst++
		}

		p0, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{Seed: int64(30000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		a0, _ := strconv.Atoi(p0.Facts["a"])
		b0, _ := strconv.Atoi(p0.Facts["b"])
		if workedExcluded[strconv.Itoa(a0)+"x"+strconv.Itoa(b0)] {
			t.Fatalf("KP 0 repeated worked example %dx%d", a0, b0)
		}
		if a0 < 1000 {
			kp0Three++
		} else {
			kp0Four++
		}
	}
	if kp1Zero < 50 || kp2Zero < 50 {
		t.Fatalf("expected ~40%% interior zeros on KP1/KP2, got %d/200 and %d/200", kp1Zero, kp2Zero)
	}
	if !shapes4["X,0YZ"] || !shapes4["X,Y0Z"] || !shapes4["X,00Z"] {
		t.Fatalf("KP 2 missing 4-digit interior-zero shape: %+v", shapes4)
	}
	if kp0Three < 60 || kp0Four < 60 {
		t.Fatalf("KP 0 should mix 3-digit and 4-digit items, got 3-digit=%d 4-digit=%d", kp0Three, kp0Four)
	}
	if kp3BigFirst == 0 || kp3SmallFirst == 0 {
		t.Fatalf("KP 3 word problems should vary factor order, got bigFirst=%d smallFirst=%d", kp3BigFirst, kp3SmallFirst)
	}

	// 2. Copier expression block + valid comma-formatted answers on all 3 Slice 3 concepts.
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 2,305 × 4? (enter a number)", "9220", "2305 * 4"); res.Correct {
		t.Fatalf("expected unevaluated 2305 * 4 rejected on arith.mult.triple")
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 2,305 × 4? (enter a number)", "9220", "9,220"); !res.Correct {
		t.Fatalf("expected comma-formatted 9,220 accepted on arith.mult.triple: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", "In the area model for 24 × 16, what number goes in the top-left box?", "200", "20 * 10"); res.Correct {
		t.Fatalf("expected unevaluated 20 * 10 rejected on arith.mult.area_model")
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 38 × 26? (enter a number)", "988", "600 + 160 + 180 + 48"); res.Correct {
		t.Fatalf("expected unevaluated partial-product sum rejected on arith.mult.two_by_two")
	}

	// 3. Hedged misconception diagnoses for arith.mult.triple (including comma input and word problems).
	q308 := "What is 308 × 6? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q308, "1848", "228"); res.Correct || !strings.Contains(res.Diagnosis, "holds the tens place") {
		t.Fatalf("expected collapsed-zero diagnosis for 308 x 6 -> 228, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q308, "1848", "1,808"); res.Correct || !strings.Contains(res.Diagnosis, "0 tens column") {
		t.Fatalf("expected dropped-carry diagnosis for 308 x 6 -> 1,808, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q308, "1848", "314"); res.Correct || !strings.Contains(res.Diagnosis, "equal groups") {
		t.Fatalf("expected added-instead-of-multiplied diagnosis for 308 x 6 -> 314, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q308, "1848", "1800"); res.Correct || !strings.Contains(res.Diagnosis, "hundreds part") {
		t.Fatalf("expected leading-place-only diagnosis for 308 x 6 -> 1800, got %+v", res)
	}
	q3007 := "What is 3,007 × 4? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q3007, "12028", "148"); res.Correct || !strings.Contains(res.Diagnosis, "3 thousands") {
		t.Fatalf("expected full collapsed-zero diagnosis for 3,007 x 4 -> 148, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q3007, "12028", "1,228"); res.Correct || !strings.Contains(res.Diagnosis, "3 thousands") {
		t.Fatalf("expected single collapsed-zero diagnosis for 3,007 x 4 -> 1,228, got %+v", res)
	}
	q2045 := "What is 2,045 × 3? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", q2045, "6135", "6,035"); res.Correct || !strings.Contains(res.Diagnosis, "1 hundred moves into the 0 hundreds column") {
		t.Fatalf("expected singular dropped-hundreds-carry diagnosis for 2,045 x 3 -> 6,035, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 1,045 × 4? (enter a number)", "4180", "580"); res.Correct || !strings.Contains(res.Diagnosis, "1 thousand (1000)") {
		t.Fatalf("expected singular 1 thousand diagnosis for 1,045 x 4 -> 580, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 108 × 6? (enter a number)", "648", "108"); res.Correct || !strings.Contains(res.Diagnosis, "1 hundred (100)") {
		t.Fatalf("expected singular 1 hundred diagnosis for 108 x 6 -> 108, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 302 × 5? (enter a number)", "1510", "1500"); res.Correct || !strings.Contains(res.Diagnosis, "1 ten to place into the 0 tens column") {
		t.Fatalf("expected singular 1 ten diagnosis for 302 x 5 -> 1500, got %+v", res)
	}
	qWord := "A ferry makes 4 trips and carries 1,208 passengers on each trip. How many passengers is that in all? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", qWord, "4832", "1212"); res.Correct || !strings.Contains(res.Diagnosis, "equal groups") {
		t.Fatalf("expected word-problem added diagnosis for 4 trips of 1,208 -> 1212, got %+v", res)
	}

	// 4. area_model KP 1 zero-drop (gated by tens-part count so ones*ones never falsely mentions tens) & two_by_two tens*tens zero-drop.
	qAreaTT := "To multiply 24 x 16 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 24 by the tens part of 16? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAreaTT, "200", "20"); res.Correct || !strings.Contains(res.Diagnosis, "place-value zeros") {
		t.Fatalf("expected area_model KP 1 tens*tens zero-drop diagnosis, got %+v", res)
	}
	qAreaTO := "To multiply 25 x 35 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 25 by the ones part of 35? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAreaTO, "100", "10"); res.Correct || !strings.Contains(res.Diagnosis, "place-value zero") {
		t.Fatalf("expected area_model KP 1 tens*ones zero-drop diagnosis for 20*5 -> 10, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAreaTO, "100", "1"); res.Correct || res.Diagnosis != "" {
		t.Fatalf("area_model KP 1 tens*ones must NOT fire /100 zero-drop on 20*5 -> 1, got %+v", res)
	}
	qAreaOO := "To multiply 34 x 25 with an area model, split each factor into tens and ones. What number goes in the box multiplying the ones part of 34 by the ones part of 25? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAreaOO, "20", "2"); res.Correct || res.Diagnosis != "" {
		t.Fatalf("area_model KP 1 ones*ones (4*5=20 -> 2) must NEVER falsely claim multiplying tens, got %+v", res)
	}
	q2x2 := "What is 24 × 16? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", q2x2, "384", "204"); res.Correct || !strings.Contains(res.Diagnosis, "tens times tens make hundreds") {
		t.Fatalf("expected two_by_two tens*tens zero-drop diagnosis for 24x16 -> 204, got %+v", res)
	}

	// 5. Flag-off preservation: arith.mult.triple stays plain 3-digit x 1-digit with no commas or word problems.
	_, regOff := newGrade4TestEngine(t, false)
	for i := 0; i < 40; i++ {
		pOff, err := regOff.GenerateContext("arith.mult.triple", generator.GeneratorContext{Seed: int64(39000 + i), KPOrdinal: (i % 3) + 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pOff.Question, ",") || strings.Contains(pOff.Question, "ferry") || strings.Contains(pOff.Question, "crates") {
			t.Fatalf("flag-off arith.mult.triple leaked Grade 4 formatting: %q", pOff.Question)
		}
	}
}

func TestGrade4Slice4DivisionAndMixedFractions(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. arith.div.long generator coverage across KP 0, 1, 2, 3.
	divExcluded := map[string]bool{
		"536/4": true, "428/4": true, "2418/6": true, "3216/4": true,
		"1525/5": true, "624/6": true, "4028/4": true,
	}
	kp1Zero, kp2Zero, kp2Q3, kp2Q4, kp0Three, kp0Four := 0, 0, 0, 0, 0, 0
	for i := 0; i < 200; i++ {
		p1, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(41000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(p1.Facts["dividend"])
		b1, _ := strconv.Atoi(p1.Facts["divisor"])
		q1, _ := strconv.Atoi(p1.Facts["quotient"])
		if a1 < 100 || a1 > 999 || b1 < 2 || b1 > 9 || a1%b1 != 0 || a1/b1 != q1 {
			t.Fatalf("div.long KP 1 invalid: a=%d b=%d q=%d", a1, b1, q1)
		}
		if divExcluded[strconv.Itoa(a1)+"/"+strconv.Itoa(b1)] {
			t.Fatalf("div.long KP 1 echoed worked/think pair %d/%d", a1, b1)
		}
		if p1.Facts["has_quotient_zero"] == "true" {
			kp1Zero++
		}
		if strings.Contains(strings.ToLower(p1.Explanation), "bring digits down") {
			t.Fatalf("div.long leaked legacy solution: %q", p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(42000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["dividend"])
		b2, _ := strconv.Atoi(p2.Facts["divisor"])
		q2, _ := strconv.Atoi(p2.Facts["quotient"])
		if a2 < 1000 || a2 > 9999 || b2 < 2 || b2 > 9 || a2%b2 != 0 || a2/b2 != q2 {
			t.Fatalf("div.long KP 2 invalid: a=%d b=%d q=%d", a2, b2, q2)
		}
		if divExcluded[strconv.Itoa(a2)+"/"+strconv.Itoa(b2)] {
			t.Fatalf("div.long KP 2 echoed worked/think pair %d/%d", a2, b2)
		}
		if p2.Facts["has_quotient_zero"] == "true" {
			kp2Zero++
		}
		if q2 < 1000 {
			kp2Q3++
		} else {
			kp2Q4++
		}

		p0, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(40000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		a0, _ := strconv.Atoi(p0.Facts["dividend"])
		if a0 < 1000 {
			kp0Three++
		} else {
			kp0Four++
		}
	}
	if kp1Zero < 50 || kp2Zero < 50 {
		t.Fatalf("expected ~40%% interior quotient zeros on div.long KP1/KP2, got %d and %d", kp1Zero, kp2Zero)
	}
	if kp2Q3 < 30 || kp2Q4 < 30 {
		t.Fatalf("div.long KP 2 should mix 3-digit and 4-digit quotients, got q3=%d q4=%d", kp2Q3, kp2Q4)
	}
	if kp0Three < 60 || kp0Four < 60 {
		t.Fatalf("div.long KP 0 should mix 3-digit and 4-digit dividends, got d3=%d d4=%d", kp0Three, kp0Four)
	}

	// 2. arith.div.long & arith.div.partial_quotients copier block + diagnoses + comma-formatted valid answer.
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 4,028 ÷ 4? (enter a number)", "1007", "4028 / 4"); res.Correct {
		t.Fatalf("expected unevaluated 4028 / 4 rejected on arith.div.long")
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 4,028 ÷ 4? (enter a number)", "1007", "1,007"); !res.Correct {
		t.Fatalf("expected comma-formatted 1,007 accepted on arith.div.long: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 624 ÷ 6? (enter a number)", "104", "14"); res.Correct || !strings.Contains(res.Diagnosis, "14 x 6 equals 84, not 624") {
		t.Fatalf("expected multiply-back zero-quotient diagnosis for 624/6 -> 14, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 4,028 ÷ 4? (enter a number)", "1007", "107"); res.Correct || !strings.Contains(res.Diagnosis, "107 x 4 equals 428, not 4028") {
		t.Fatalf("expected single-zero drop diagnosis for 4028/4 -> 107, got %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", "Start with 148. Take out 20 groups of 6 (120). How much is left to divide? (enter a number)", "28", "148 - 120"); res.Correct {
		t.Fatalf("expected unevaluated 148 - 120 rejected on arith.div.partial_quotients")
	}

	// 3. frac.mixed.add & frac.mixed.sub form grading (copier, unregrouped, improper, decimal, unsimplified equivalent & boundaries).
	qAdd := `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{4}{5}\). Write your answer as a mixed number or whole number (for example 4 2/5).`
	for _, good := range []string{"4 2/5", `4 \frac{2}{5}`, "4 and 2/5", "4 4/10"} {
		if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", good); !res.Correct {
			t.Fatalf("frac.mixed.add rejected valid %q: %+v", good, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "2 3/5 + 1 4/5"); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("frac.mixed.add must reject unevaluated copier expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "3 7/5"); res.Correct || !strings.Contains(res.Feedback, "trade 5/5 for 1 whole") {
		t.Fatalf("frac.mixed.add must reject unregrouped 3 7/5 with trade cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "22/5"); res.Correct || !strings.Contains(res.Feedback, "mixed number") {
		t.Fatalf("frac.mixed.add must reject improper 22/5 with form cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "4.4"); res.Correct || !strings.Contains(res.Feedback, "not a decimal") {
		t.Fatalf("frac.mixed.add must reject decimal 4.4 with form cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "3 7/10"); res.Correct || !strings.Contains(res.Diagnosis, "each piece is 1/5 of 1 whole, so the denominator stays 5") {
		t.Fatalf("frac.mixed.add missing added-denominators diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAdd, "4 2/5", "3 2/5"); res.Correct || !strings.Contains(res.Diagnosis, "1 extra whole") {
		t.Fatalf("frac.mixed.add missing uncarried-whole diagnosis: %+v", res)
	}
	// Exact whole boundary on mixed add: 2 3/5 + 1 2/5 = 4
	qAddWhole := `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{2}{5}\). Write your answer as a mixed number or whole number (for example 4 2/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAddWhole, "4", "4"); !res.Correct {
		t.Fatalf("frac.mixed.add rejected exact whole 4: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAddWhole, "4", "3 5/5"); res.Correct || !strings.Contains(res.Feedback, "combine 3 + 1 to write 4") {
		t.Fatalf("frac.mixed.add must reject 3 5/5 with whole-number cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAddWhole, "4", "4 0/5"); res.Correct || !strings.Contains(res.Feedback, "write just the whole number 4") {
		t.Fatalf("frac.mixed.add must reject 4 0/5 with whole-number cue: %+v", res)
	}

	// Subtraction: borrow-from-whole + proper-fraction boundary + diagnoses
	qSub := `Subtract the mixed numbers \(4 \frac{1}{5} - 1 \frac{3}{5}\). Write your answer as a mixed number, fraction or whole number (for example 2 3/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSub, "2 3/5", "2 3/5"); !res.Correct {
		t.Fatalf("frac.mixed.sub rejected valid 2 3/5: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSub, "2 3/5", "4 1/5 - 1 3/5"); res.Correct {
		t.Fatalf("frac.mixed.sub must reject unevaluated copier expression")
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSub, "2 3/5", "3 2/5"); res.Correct || !strings.Contains(res.Diagnosis, "Trade 1 whole for 5/5 first so 4 1/5 becomes 3 + 6/5") || strings.Contains(strings.ToLower(res.Diagnosis), "if you reversed") {
		t.Fatalf("frac.mixed.sub missing regrouping diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSub, "2 3/5", "3 3/5"); res.Correct || !strings.Contains(res.Diagnosis, "4 wholes is reduced to 3 wholes") {
		t.Fatalf("frac.mixed.sub missing unreduced-whole diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSub, "2 3/5", "2 8/5"); res.Correct || !strings.Contains(res.Diagnosis, "not 10/5") || strings.Contains(res.Feedback, "trade 5/5") {
		t.Fatalf("frac.mixed.sub base-10 borrowing diagnosis/feedback mismatch: %+v", res)
	}
	// Regression: n2 == 5 addition trap (4 2/8 - 1 5/8 answered 5 7/8) must hit addition diagnosis, NOT base-10 borrow!
	qSubAddTrap := `Subtract the mixed numbers \(4 \frac{2}{8} - 1 \frac{5}{8}\). Write your answer as a mixed number, fraction or whole number (for example 2 3/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubAddTrap, "2 5/8", "5 7/8"); res.Correct || !strings.Contains(res.Diagnosis, "instead of adding") || strings.Contains(res.Diagnosis, "not 10/8") {
		t.Fatalf("frac.mixed.sub n2==5 addition trap misdiagnosed: %+v", res)
	}
	// Regression: wrong-value unregrouped answers must NOT coach a wrong final number, while exact-value 2 10/5 uses plural "wholes".
	qAddExact := `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{2}{5}\). Write your answer as a mixed number or whole number (for example 4 2/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAddExact, "4", "2 5/5"); res.Correct || strings.Contains(res.Feedback, "write 3") {
		t.Fatalf("wrong-value 2 5/5 must not coach wrong total 3: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", qAddExact, "4", "2 10/5"); res.Correct || !strings.Contains(res.Feedback, "2 wholes — combine them with 2 to write 4") {
		t.Fatalf("exact-value 2 10/5 must use plural wholes cue: %+v", res)
	}
	qSubProp := `Subtract the mixed numbers \(3 \frac{1}{5} - 2 \frac{3}{5}\). Write your answer as a mixed number, fraction or whole number (for example 2 3/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubProp, "3/5", "3/5"); !res.Correct {
		t.Fatalf("frac.mixed.sub rejected valid proper fraction 3/5: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubProp, "3/5", "0 3/5"); res.Correct || !strings.Contains(res.Feedback, "write just the fraction 3/5") {
		t.Fatalf("frac.mixed.sub must reject 0 3/5 with clean fraction cue: %+v", res)
	}
	// Singular whole word check on 2 1/5 - 1 3/5 -> 1 3/5 (reduced 2 wholes to 1 whole)
	qSubSing := `Subtract the mixed numbers \(2 \frac{1}{5} - 1 \frac{3}{5}\). Write your answer as a mixed number, fraction or whole number (for example 2 3/5).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubSing, "3/5", "1 3/5"); res.Correct || !strings.Contains(res.Diagnosis, "2 wholes is reduced to 1 whole") {
		t.Fatalf("frac.mixed.sub singular whole diagnosis mismatch: %+v", res)
	}

	// 4. Verify frac.mixed.sub never draws den=2 and both mixed ops keep Grade 4 explanations (no "Convert to improper").
	sawProperSub, sawExactWholeAdd := false, false
	for i := 0; i < 150; i++ {
		pa, err := reg.GenerateContext("frac.mixed.add", generator.GeneratorContext{Seed: int64(44000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pa.Explanation, "Convert to improper") {
			t.Fatalf("frac.mixed.add leaked legacy improper explanation: %q", pa.Explanation)
		}
		if !strings.Contains(pa.Answer, "/") {
			sawExactWholeAdd = true
		}
		ps, err := reg.GenerateContext("frac.mixed.sub", generator.GeneratorContext{Seed: int64(45000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if ps.Facts["den"] == "2" {
			t.Fatalf("frac.mixed.sub drew invalid denominator 2: %+v", ps)
		}
		if strings.Contains(ps.Explanation, "Convert to improper") {
			t.Fatalf("frac.mixed.sub leaked legacy improper explanation: %q", ps.Explanation)
		}
		if ps.Facts["whole"] == "0" {
			sawProperSub = true
		}
		ps1, err := reg.GenerateContext("frac.mixed.sub", generator.GeneratorContext{Seed: int64(45500 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if ps1.Facts["den"] == "5" && ps1.Facts["w1"] == "4" && ps1.Facts["n1"] == "3" && ps1.Facts["w2"] == "1" && ps1.Facts["n2"] == "3" {
			t.Fatalf("frac.mixed.sub KP 1 echoed worked cancellation example 4 3/5 - 1 3/5")
		}
	}
	if !sawExactWholeAdd || !sawProperSub {
		t.Fatalf("expected boundary samples: exactWholeAdd=%v properSub=%v", sawExactWholeAdd, sawProperSub)
	}

	// Regression: 4 1/3 - 2 2/3 accepts 1 2/3 and rejects improper 5/3 with mixed-number cue (zero numeric examples).
	qSubThirds := `Subtract the mixed numbers \(4 \frac{1}{3} - 2 \frac{2}{3}\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubThirds, "1 2/3", "1 2/3"); !res.Correct {
		t.Fatalf("frac.mixed.sub rejected valid 1 2/3: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qSubThirds, "1 2/3", "5/3"); res.Correct || !strings.Contains(res.Feedback, "mixed number") || strings.Contains(res.Feedback, "for example") {
		t.Fatalf("frac.mixed.sub must reject improper 5/3 without numeric example: %+v", res)
	}
	// Regression: across 1,200 KP 0 draws per operation, zero prompts print a numeric example or contain an example matching p.Answer.
	for i := 0; i < 1200; i++ {
		for _, cid := range []string{"frac.mixed.add", "frac.mixed.sub"} {
			p0, err := reg.GenerateContext(cid, generator.GeneratorContext{Seed: int64(70000 + i), KPOrdinal: 0})
			if err != nil {
				t.Fatal(err)
			}
			lowQ := strings.ToLower(p0.Question)
			if strings.Contains(lowQ, "for example") || strings.Contains(lowQ, "e.g.") || strings.Contains(p0.Question, "4 2/5") || strings.Contains(p0.Question, "2 3/5") {
				t.Fatalf("%s KP 0 printed numeric example in prompt: %q", cid, p0.Question)
			}
		}
	}

	// 5. Flag-off preservation on arith.div.long, frac.mixed.add and frac.mixed.sub.
	_, regOff := newGrade4TestEngine(t, false)
	for i := 0; i < 30; i++ {
		pDivOff, err := regOff.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(48000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pDivOff.Question, "What is ") {
			t.Fatalf("flag-off arith.div.long leaked Grade 4 format: %q", pDivOff.Question)
		}
		pAddOff, err := regOff.GenerateContext("frac.mixed.add", generator.GeneratorContext{Seed: int64(48100 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pAddOff.Question, "Write an exact whole") {
			t.Fatalf("flag-off frac.mixed.add leaked Grade 4 format: %q", pAddOff.Question)
		}
	}
}

func TestGrade4Stage3BridgeDivRemaindersAndReviewClock(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. arith.div.long KP 4 & KP 0 remainders: 3- and 4-digit dividends, divisors 3..9,
	// 0 < r < b, ~40% interior quotient zeros, zero excluded worked pairs, zero numeric examples.
	excluded := map[string]bool{
		"539/4": true, "2421/6": true, "1219/4": true, "827/4": true,
	}
	kp4Three, kp4Four, kp4Zero, kp0Rem := 0, 0, 0, 0
	for i := 0; i < 200; i++ {
		p4, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(51000 + i), KPOrdinal: 4})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p4.Facts["dividend"])
		b, _ := strconv.Atoi(p4.Facts["divisor"])
		q, _ := strconv.Atoi(p4.Facts["quotient"])
		r, _ := strconv.Atoi(p4.Facts["remainder"])
		if a < 100 || a > 9999 || b < 3 || b > 9 || r <= 0 || r >= b || q*b+r != a {
			t.Fatalf("div.long KP 4 invalid math: a=%d b=%d q=%d r=%d ans=%q", a, b, q, r, p4.Answer)
		}
		if excluded[strconv.Itoa(a)+"/"+strconv.Itoa(b)] {
			t.Fatalf("div.long KP 4 repeated excluded worked/think pair %d/%d", a, b)
		}
		lowQ := strings.ToLower(p4.Question)
		if strings.Contains(lowQ, "for example") || strings.Contains(lowQ, "e.g.") || strings.Contains(p4.Question, "134 R 3") {
			t.Fatalf("div.long KP 4 leaked numeric example in prompt: %q", p4.Question)
		}
		if p4.Facts["has_quotient_zero"] == "true" {
			kp4Zero++
		}
		if a < 1000 {
			kp4Three++
		} else {
			kp4Four++
		}

		p0, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(52000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if p0.Facts["has_remainder"] == "true" {
			kp0Rem++
		}
	}
	if kp4Three < 60 || kp4Four < 60 {
		t.Fatalf("div.long KP 4 should mix 3-digit and 4-digit dividends, got d3=%d d4=%d", kp4Three, kp4Four)
	}
	if kp4Zero < 50 {
		t.Fatalf("div.long KP 4 expected ~40%% interior quotient zeros, got %d/200", kp4Zero)
	}
	if kp0Rem < 30 || kp0Rem > 90 {
		t.Fatalf("div.long KP 0 expected ~30%% remainder items, got %d/200", kp0Rem)
	}

	// 2. Remainder form grading, copier rejection and targeted diagnoses.
	qRem := "Divide 539 by 4. Write the quotient and remainder using the letter R."
	for _, good := range []string{"134 R 3", "134 r 3", "134R3", "134  R  3"} {
		if res := eng.GradeAnswerForQuestion("arith.div.long", qRem, "134 R 3", good); !res.Correct {
			t.Fatalf("div.long KP 4 rejected valid %q: %+v", good, res)
		}
	}
	qRem4 := "Divide 4,031 by 4. Write the quotient and remainder using the letter R."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem4, "1007 R 3", "1,007 R 3"); !res.Correct {
		t.Fatalf("div.long KP 4 rejected comma-formatted 1,007 R 3: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem, "134 R 3", "539 / 4"); res.Correct || !strings.Contains(res.Feedback, "quotient and remainder using the letter R") {
		t.Fatalf("div.long KP 4 must reject copier expression with remainder cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem, "134 R 3", "133 R 7"); res.Correct || !strings.Contains(res.Feedback, "at least the divisor 4") || !strings.Contains(res.Diagnosis, "another group of 4") {
		t.Fatalf("div.long KP 4 must diagnose remainder >= divisor when uq*b+ur==a: %+v", res)
	}
	// Exact contrast: when uq*b+ur != a, never claim another group fits even if ur >= b.
	qRem8035 := "Divide 8,035 by 8. Write the quotient and remainder using the letter R."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem8035, "1004 R 3", "1004 R 8"); res.Correct ||
		strings.Contains(res.Feedback, "another group") || strings.Contains(res.Diagnosis, "another group") || strings.Contains(res.Diagnosis, "still fits") ||
		!strings.Contains(res.Diagnosis, "1,004 groups of 8 use 8,032. How much is left from 8,035?") {
		t.Fatalf("div.long KP 4 must NOT claim another group fits on 8,035 / 8 -> 1004 R 8: %+v", res)
	}
	qRem811 := "Divide 811 by 4. Write the quotient and remainder using the letter R."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem811, "202 R 3", "201 R 7"); res.Correct ||
		!strings.Contains(res.Feedback, "another group of 4 still fits") || !strings.Contains(res.Diagnosis, "another group of 4 still fits") {
		t.Fatalf("div.long KP 4 must confirm regrouping on 811 / 4 -> 201 R 7 (201*4+7=811): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem811, "202 R 3", "202 R 4"); res.Correct ||
		strings.Contains(res.Feedback, "another group") || strings.Contains(res.Diagnosis, "another group") ||
		!strings.Contains(res.Diagnosis, "202 groups of 4 use 808. How much is left from 811?") {
		t.Fatalf("div.long KP 4 must NOT claim another group fits on 811 / 4 -> 202 R 4: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem811, "202 R 3", "200 R 9"); res.Correct ||
		strings.Contains(res.Feedback, "another group") || strings.Contains(res.Diagnosis, "another group") ||
		!strings.Contains(res.Diagnosis, "200 x 4 + 9 = 809 against 811") {
		t.Fatalf("div.long KP 4 must check recomposition without false regrouping on 811 / 4 -> 200 R 9: %+v", res)
	}
	// Overflow-safety regressions: oversized user quotients must never panic, wrap negative or falsely satisfy uq*b+ur==a.
	for _, huge := range []string{"2305843009213693951 R 4", "3000000000000000000 R 4", "4611686018427388109 R 7"} {
		res := eng.GradeAnswerForQuestion("arith.div.long", qRem811, "202 R 3", huge)
		if res.Correct || strings.Contains(res.Feedback, "another group") || strings.Contains(res.Diagnosis, "another group") || strings.Contains(res.Diagnosis, "-") {
			t.Fatalf("div.long KP 4 overflow guard failed on %q: %+v", huge, res)
		}
		if res.Diagnosis != "A remainder must be smaller than 4." {
			t.Fatalf("div.long KP 4 expected safe remainder-size cue on overflow input %q, got %+v", huge, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem, "134 R 3", "134"); res.Correct || !strings.Contains(res.Feedback, "Include the remainder") || !strings.Contains(res.Diagnosis, "remainder") {
		t.Fatalf("div.long KP 4 must diagnose omitted remainder: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRem, "134 R 3", "134 R 2"); res.Correct || !strings.Contains(res.Diagnosis, "134 x 4 equals 536") {
		t.Fatalf("div.long KP 4 must diagnose wrong remainder: %+v", res)
	}
	qRemZero := "Divide 1,219 by 4. Write the quotient and remainder using the letter R."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qRemZero, "304 R 3", "34 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "34 x 4 + 3 equals 139, not 1219") {
		t.Fatalf("div.long KP 4 must diagnose dropped interior quotient zero: %+v", res)
	}

	// 3. Flag-off arith.div.long stays exact-only even when KP 4 is requested.
	_, regOff := newGrade4TestEngine(t, false)
	for i := 0; i < 20; i++ {
		pOff, err := regOff.GenerateContext("arith.div.long", generator.GeneratorContext{Seed: int64(53000 + i), KPOrdinal: 4})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pOff.Question, "letter R") || strings.Contains(pOff.Answer, "R") {
			t.Fatalf("flag-off arith.div.long leaked Grade 4 remainder format: q=%q ans=%q", pOff.Question, pOff.Answer)
		}
	}

	// 4. SM-2 review-clock explosion guard: in Grade 4 mode, repeated practice on an
	// already-mastered concept must NOT compound SM2Interval or push NextReviewDue
	// weeks/decades out, and Review #1 must follow FSRS (~3-15 days, never 45+ days).
	t.Setenv("MATHUA_GRADE4", "1")
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	engClock := engine.New(store, dag, reg, nil, nil)

	stClock, err := store.CreateStudent("ClockTest")
	if err != nil {
		t.Fatal(err)
	}
	sid := stClock.ID
	cid := "arith.add.four_digit"
	engClock.SetStudyAnchor(sid, cid, "3579")
	for i := 0; i < 6; i++ {
		if _, err := engClock.SubmitStudyAnswer(sid, cid, "3579", 5.0, ""); err != nil {
			t.Fatalf("initial mastery practice %d: %v", i, err)
		}
	}
	pInit, err := store.GetProgress(sid, cid)
	if err != nil || pInit == nil || pInit.Status != "MASTERED" || pInit.NextReviewDue == nil {
		t.Fatalf("expected MASTERED with NextReviewDue after 6 practice attempts, got %+v err=%v", pInit, err)
	}
	initDue := *pInit.NextReviewDue
	initDays := initDue.Sub(time.Now()).Hours() / 24.0
	if initDays < 0.5 || initDays > 20 {
		t.Fatalf("unexpected initial Grade 4 review interval: %.2f days (due=%s)", initDays, initDue)
	}
	for i := 0; i < 12; i++ {
		if _, err := engClock.SubmitStudyAnswer(sid, cid, "3579", 5.0, ""); err != nil {
			t.Fatalf("post-mastery practice %d: %v", i, err)
		}
	}
	pAfterPractice, err := store.GetProgress(sid, cid)
	if err != nil || pAfterPractice == nil || pAfterPractice.NextReviewDue == nil {
		t.Fatalf("GetProgress after practice: %+v err=%v", pAfterPractice, err)
	}
	if pAfterPractice.SM2Repetitions != pInit.SM2Repetitions || pAfterPractice.SM2Interval != pInit.SM2Interval {
		t.Fatalf("post-mastery practice compounded SM-2 state: init=(%d,%d) after=(%d,%d)",
			pInit.SM2Repetitions, pInit.SM2Interval, pAfterPractice.SM2Repetitions, pAfterPractice.SM2Interval)
	}
	if !pAfterPractice.NextReviewDue.Equal(initDue) {
		t.Fatalf("post-mastery practice shifted NextReviewDue from %s to %s", initDue, *pAfterPractice.NextReviewDue)
	}
	// Make the mastered concept due after 3 elapsed days and complete Review #1 via native review flow.
	threeDaysAgo := time.Now().Add(-72 * time.Hour)
	pastDue := time.Now().Add(-2 * time.Hour)
	pAfterPractice.LastReviewed = &threeDaysAgo
	pAfterPractice.NextReviewDue = &pastDue
	if err := store.UpsertProgress(pAfterPractice); err != nil {
		t.Fatal(err)
	}
	revSess, err := store.CreateSession(sid)
	if err != nil {
		t.Fatal(err)
	}
	qRev, err := engClock.NextReviewQuestion(revSess.ID, sid)
	if err != nil || qRev == nil {
		t.Fatalf("NextReviewQuestion failed: q=%+v err=%v", qRev, err)
	}
	// Solve "What is A + B? ..." from qRev.Question independently.
	parts := strings.Split(strings.ReplaceAll(qRev.Question, ",", ""), "+")
	if len(parts) != 2 {
		t.Fatalf("unexpected review prompt for %s: %q", cid, qRev.Question)
	}
	aStr := strings.Fields(parts[0])
	bStr := strings.Fields(strings.Split(parts[1], "?")[0])
	aVal, errA := strconv.Atoi(aStr[len(aStr)-1])
	bVal, errB := strconv.Atoi(bStr[0])
	if errA != nil || errB != nil {
		t.Fatalf("could not parse review prompt %q", qRev.Question)
	}
	resRev, err := engClock.SubmitAnswer(revSess.ID, sid, qRev.AttemptID, strconv.Itoa(aVal+bVal), 5.0)
	if err != nil || !resRev.Correct {
		t.Fatalf("SubmitAnswer review #1 failed: res=%+v err=%v", resRev, err)
	}
	pAfterReview, err := store.GetProgress(sid, cid)
	if err != nil || pAfterReview == nil || pAfterReview.NextReviewDue == nil {
		t.Fatalf("GetProgress after review: %+v err=%v", pAfterReview, err)
	}
	revDays := pAfterReview.NextReviewDue.Sub(time.Now()).Hours() / 24.0
	if revDays < 0.9 || revDays > 30.0 {
		t.Fatalf("Grade 4 Review #1 interval exploded outside FSRS bounds: %.2f days (due=%s, sm2Int=%d, fsrsStab=%v)",
			revDays, *pAfterReview.NextReviewDue, pAfterReview.SM2Interval, pAfterReview.FSRSStability)
	}
}

func TestGrade4Stage3AtlasSlice1OA(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	numRe := regexp.MustCompile(`\d+`)

	// 1. arith.word.comparison: balanced multiplicative vs additive contrast in KP 1 & KP 2,
	//    exact 2-digit x 1-digit / 3-digit / 1-digit + altogether in KP 3, zero worked leaks.
	compKP1Mult, compKP1Add := 0, 0
	compKP2Div, compKP2Sub := 0, 0
	compKP2JarMult, compKP2JarSub, compKP2BoxMult, compKP2BoxSub := 0, 0, 0, 0
	compKP2LenDiv, compKP2LenSub, compKP2ThatIsDiv, compKP2ThatIsSub := 0, 0, 0, 0
	compKP3Large, compKP3Total := 0, 0
	compKP3TeamKinds := map[string]int{}
	compKP3Kinds := map[string]int{}
	for i := 0; i < 300; i++ {
		p1, err := reg.GenerateContext("arith.word.comparison", generator.GeneratorContext{Seed: int64(61000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p1.Question), "times more than") {
			t.Fatalf("ambiguous phrasing 'times more than': %q", p1.Question)
		}
		if p1.Facts["kind"] == "mult_larger" {
			compKP1Mult++
		} else if p1.Facts["kind"] == "add_larger" {
			compKP1Add++
		} else {
			t.Fatalf("unexpected comparison KP 1 kind: %+v", p1.Facts)
		}

		p2, err := reg.GenerateContext("arith.word.comparison", generator.GeneratorContext{Seed: int64(62000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		isLenStory := strings.Contains(p2.Question, "blue ribbon") || strings.Contains(p2.Question, "wooden pier") ||
			strings.Contains(p2.Question, "bridge rope") || strings.Contains(p2.Question, "stone wall")
		hasThatIs := strings.Contains(p2.Question, "That is ")
		if p2.Facts["kind"] == "add_diff" {
			compKP2Sub++
			if strings.HasPrefix(p2.Question, "Jar A") {
				compKP2JarSub++
			}
			if strings.HasPrefix(p2.Question, "Box A") {
				compKP2BoxSub++
			}
			if isLenStory {
				compKP2LenSub++
			}
			if hasThatIs {
				compKP2ThatIsSub++
			}
		} else {
			compKP2Div++
			if p2.Facts["kind"] == "find_mult" && strings.HasPrefix(p2.Question, "Jar A") {
				compKP2JarMult++
			}
			if p2.Facts["kind"] == "find_mult" && strings.HasPrefix(p2.Question, "Box A") {
				compKP2BoxMult++
			}
			if isLenStory {
				compKP2LenDiv++
			}
			if hasThatIs {
				compKP2ThatIsDiv++
			}
		}
		if strings.Contains(p2.Question, "A oak") || strings.Contains(p2.Question, "a anchor") {
			t.Fatalf("comparison KP 2 grammatical article error: %q", p2.Question)
		}

		p3, err := reg.GenerateContext("arith.word.comparison", generator.GeneratorContext{Seed: int64(63000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if p3.Facts["kind"] == "total_both" {
			compKP3Total++
		} else {
			compKP3Large++
		}
		if strings.HasPrefix(p3.Question, "Team A") {
			compKP3TeamKinds[p3.Facts["kind"]]++
		}
		compKP3Kinds[p3.Facts["kind"]]++
		if nums3 := numRe.FindAllString(p3.Question, -1); len(nums3) >= 2 {
			first3, _ := strconv.Atoi(nums3[0])
			k3, _ := strconv.Atoi(nums3[1])
			if first3 < 24 || first3 > 96 || k3 < 3 || k3 > 6 || first3%k3 != 0 {
				t.Fatalf("comparison KP 3 %s violated shared 2-digit divisible pool ([24,96], k in [3,6], n1%%k==0): %v %q", p3.Facts["kind"], nums3, p3.Question)
			}
		}
	}
	if compKP1Mult < 110 || compKP1Add < 80 {
		t.Fatalf("comparison KP 1 must balance multiplicative vs additive contrast (blind mult must fail): mult=%d add=%d", compKP1Mult, compKP1Add)
	}
	if compKP2Div < 140 || compKP2Sub < 65 {
		t.Fatalf("comparison KP 2 must include additive contrast so big/small fails: div=%d sub=%d", compKP2Div, compKP2Sub)
	}
	if compKP2JarMult < 8 || compKP2JarSub < 8 || compKP2BoxMult < 8 || compKP2BoxSub < 8 {
		t.Fatalf("comparison KP 2 must share Jar and Box across both divide and subtract (no scenery cue): jarMult=%d jarSub=%d boxMult=%d boxSub=%d",
			compKP2JarMult, compKP2JarSub, compKP2BoxMult, compKP2BoxSub)
	}
	if compKP2LenDiv < 8 || compKP2LenSub < 8 || compKP2ThatIsDiv < 8 || compKP2ThatIsSub < 8 {
		t.Fatalf("comparison KP 2 must share length stories and 'That is' phrasing across both divide and subtract: lenDiv=%d lenSub=%d thatIsDiv=%d thatIsSub=%d",
			compKP2LenDiv, compKP2LenSub, compKP2ThatIsDiv, compKP2ThatIsSub)
	}
	if compKP3Large < 90 || compKP3Total < 90 || len(compKP3TeamKinds) < 3 {
		t.Fatalf("comparison KP 3 must share scenery across all 3 operations: large=%d total=%d teamKinds=%v", compKP3Large, compKP3Total, compKP3TeamKinds)
	}
	for _, k3 := range []string{"large_mult", "large_div", "total_both"} {
		if compKP3Kinds[k3] < 45 {
			t.Fatalf("comparison KP 3 under-represented kind %s: %v", k3, compKP3Kinds)
		}
	}

	// 2. arith.word.multi_step: shared ferry/workshop scenery across mul_sub and mul_add,
	//    shared budget/rope scenery in KP 3, subtotal-rounded budget estimate within $10 of exact.
	msKinds := map[string]int{}
	crateExact, crateRem := 0, 0
	ferrySub, ferryAdd := 0, 0
	for i := 0; i < 320; i++ {
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext("arith.word.multi_step", generator.GeneratorContext{Seed: int64(64000 + kp*1000 + i), KPOrdinal: kp})
			if err != nil {
				t.Fatal(err)
			}
			msKinds[p.Facts["kind"]]++
			if p.Facts["kind"] == "mul_sub" || p.Facts["kind"] == "mul_add" {
				cVal, _ := strconv.Atoi(p.Facts["c"])
				if cVal < 6 || cVal > 29 {
					t.Fatalf("multi_step KP 1 %s c=%d outside shared [6,29] range: %q", p.Facts["kind"], cVal, p.Question)
				}
			}
			if p.Facts["kind"] == "cut_split" && strings.Contains(strings.ToLower(p.Question), "jump line") {
				t.Fatalf("multi_step KP 3 cut_split leaked unique 'jump line' cue: %q", p.Question)
			}
			if p.Facts["kind"] == "mul_sub" && strings.HasPrefix(p.Question, "A ferry") {
				ferrySub++
			}
			if p.Facts["kind"] == "mul_add" && strings.HasPrefix(p.Question, "A ferry") {
				ferryAdd++
			}
			if p.Facts["kind"] == "add_div_crates" {
				if p.Facts["r"] == "0" {
					crateExact++
				} else {
					crateRem++
				}
			}
			if p.Facts["kind"] == "budget_split" || p.Facts["kind"] == "budget_split_add" || p.Facts["kind"] == "cut_split" || p.Facts["kind"] == "cut_split_add" {
				nums4 := numRe.FindAllString(p.Question, -1)
				if len(nums4) != 4 {
					t.Fatalf("multi_step KP 3 %s expected 4 numbers, got %d: %q", p.Facts["kind"], len(nums4), p.Question)
				}
				n0, _ := strconv.Atoi(nums4[0])
				n1, _ := strconv.Atoi(nums4[1])
				n2, _ := strconv.Atoi(nums4[2])
				n3, _ := strconv.Atoi(nums4[3])
				step1 := n1 * n2
				if n0-step1 <= 0 || n0+step1 > 96 || (n0-step1)%n3 != 0 || (n0+step1)%n3 != 0 {
					t.Fatalf("multi_step KP 3 %s must keep BOTH (A-B*C)/D and (A+B*C)/D exact 2-digit dividends (<=96): %v %q", p.Facts["kind"], nums4, p.Question)
				}
				if (n0-step1)/n3 == step1 || (n0+step1)/n3 == step1 {
					t.Fatalf("multi_step KP 3 %s must prevent Step 1 (B*C) from equaling final quotient: %v %q", p.Facts["kind"], nums4, p.Question)
				}
			}
			if p.Facts["kind"] == "budget_left" || p.Facts["kind"] == "budget_spent" || p.Facts["kind"] == "cut_left" || p.Facts["kind"] == "cut_used" {
				nums5 := numRe.FindAllString(p.Question, -1)
				if len(nums5) != 5 {
					t.Fatalf("multi_step KP 3 %s expected 5 numbers, got %d: %q", p.Facts["kind"], len(nums5), p.Question)
				}
				n0, _ := strconv.Atoi(nums5[0])
				n1, _ := strconv.Atoi(nums5[1])
				n2, _ := strconv.Atoi(nums5[2])
				n3, _ := strconv.Atoi(nums5[3])
				n4, _ := strconv.Atoi(nums5[4])
				sum5 := n1*n2 + n3*n4
				if sum5 >= n0 || 2*sum5 == n0 {
					t.Fatalf("multi_step KP 3 %s violated distinct left vs spent/used invariant: %v %q", p.Facts["kind"], nums5, p.Question)
				}
			}
			if p.Facts["kind"] == "budget_left" {
				if !strings.Contains(p.Question, `\$`) {
					t.Fatalf("budget_left must escape dollar signs for KaTeX: %q", p.Question)
				}
				if strings.Contains(p.Explanation, `\$-`) || strings.Contains(p.Explanation, `leaving about \$0`) {
					t.Fatalf("budget_left reasonableness estimate must stay >= $10: %q", p.Explanation)
				}
				ansInt, _ := strconv.Atoi(p.Answer)
				estLeft, _ := strconv.Atoi(p.Facts["est_left"])
				diff := estLeft - ansInt
				if diff < 0 {
					diff = -diff
				}
				if estLeft < 10 || diff > 10 {
					t.Fatalf("budget_left subtotal-rounded estimate drifted (> $10 from exact): ans=%d estLeft=%d expl=%q", ansInt, estLeft, p.Explanation)
				}
			}
		}
	}
	for _, want := range []string{"mul_sub", "mul_add", "add_mul", "two_mul_add", "add_div_crates", "sub_div_exact", "mul_div_exact"} {
		if msKinds[want] < 35 {
			t.Fatalf("multi_step missing/under-represented KP 1-2 kind %s: %v", want, msKinds)
		}
	}
	for _, want := range []string{"budget_left", "budget_spent", "budget_split", "budget_split_add", "cut_split", "cut_split_add", "cut_left", "cut_used"} {
		if msKinds[want] < 18 {
			t.Fatalf("multi_step missing/under-represented KP 3 kind %s: %v", want, msKinds)
		}
	}
	if ferrySub < 12 || ferryAdd < 12 {
		t.Fatalf("multi_step KP 1 must share ferry scenery across subtract and add: ferrySub=%d ferryAdd=%d", ferrySub, ferryAdd)
	}
	if crateExact < 15 || crateRem < 35 {
		t.Fatalf("multi_step KP 2 crates must mix exact fits and leftovers: exact=%d rem=%d", crateExact, crateRem)
	}

	// 3. prealg.func.rule: all 3 KPs, 4-choice even/odd covers all 4 options ~25% each,
	//    ones-digit uses add 5/10/15/20 with n >= 15, zero "parity" jargon.
	eoOpts := map[string]int{}
	onesCount := 0
	for i := 0; i < 240; i++ {
		p3, err := reg.GenerateContext("prealg.func.rule", generator.GeneratorContext{Seed: int64(68000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p3.Question+p3.Explanation), "parity") {
			t.Fatalf("prealg.func.rule leaked 'parity' jargon: %q", p3.Question)
		}
		if p3.Facts["kind"] == "feature_even_odd" {
			eoOpts[p3.Answer]++
		} else if p3.Facts["kind"] == "feature_ones_digit" {
			onesCount++
			n, _ := strconv.Atoi(p3.Facts["n"])
			step, _ := strconv.Atoi(p3.Facts["step"])
			if n < 15 || (step != 5 && step != 10 && step != 15 && step != 20) {
				t.Fatalf("ones_digit violated Gate 0 bounds (n>=15, step in {5,10,15,20}): %+v", p3.Facts)
			}
		} else {
			t.Fatalf("unexpected pattern KP 3 kind: %+v", p3.Facts)
		}
	}
	if len(eoOpts) != 4 || onesCount < 70 {
		t.Fatalf("pattern KP 3 expected all 4 even/odd answers and >=70 ones_digit items, got eo=%v ones=%d", eoOpts, onesCount)
	}
	for opt, cnt := range eoOpts {
		if cnt < 12 {
			t.Fatalf("pattern KP 3 even/odd option %q under-represented: %d", opt, cnt)
		}
	}

	// 4. Copier blocks, leading-$ acceptance and targeted misconception diagnoses.
	qCompM := "Pier A has 7 lanterns. Pier B has 4 times as many lanterns as Pier A. How many lanterns does Pier B have? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompM, "28", "7*4"); res.Correct || !strings.Contains(res.Feedback, "one single number") {
		t.Fatalf("comparison must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompM, "28", "11"); res.Correct || !strings.Contains(res.Diagnosis, "11 is 7 + 4") || !strings.Contains(res.Diagnosis, "equal groups (multiply)") || strings.Contains(strings.ToLower(res.Diagnosis), "added instead of") {
		t.Fatalf("comparison must coach equal groups without inferred intent: %+v", res)
	}
	qCompSub := "Box A holds 42 shells and Box B holds 7 shells. How many more shells does Box A hold than Box B? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompSub, "35", "6"); res.Correct || !strings.Contains(res.Diagnosis, "6 is 42 / 7") || !strings.Contains(res.Diagnosis, "difference") || strings.Contains(strings.ToLower(res.Diagnosis), "divided instead of") {
		t.Fatalf("comparison KP 2 must coach difference without inferred intent: %+v", res)
	}
	qCompAll := "Team A collects 9 shells. Team B collects 4 times as many shells as Team A. How many shells do both teams collect altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompAll, "45", "36"); res.Correct || !strings.Contains(res.Diagnosis, "both groups together") {
		t.Fatalf("comparison KP 3 must diagnose forgetting first group on altogether: %+v", res)
	}
	qCompSmallCont := "Jar A holds 42 shells. That is 6 times as many shells as Jar B holds. How many shells does Jar B hold? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompSmallCont, "7", "252"); res.Correct || !strings.Contains(res.Diagnosis, "divide into equal parts") {
		t.Fatalf("comparison KP 2 container find_smaller must diagnose multiplying instead of dividing: %+v", res)
	}
	qCompThatIsMore := "Jar A holds 42 shells. That is 6 more shells than Jar B holds. How many shells does Jar B hold? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", qCompThatIsMore, "36", "7"); res.Correct || !strings.Contains(res.Diagnosis, "7 is 42 / 6") || !strings.Contains(res.Diagnosis, "difference") || strings.Contains(strings.ToLower(res.Diagnosis), "divided instead of") {
		t.Fatalf("comparison KP 2 'That is ... more' must coach difference without inferred intent: %+v", res)
	}
	qFerrySub := "A ferry packs 5 crates with 10 life vests in each, then hands out 8 life vests. How many life vests remain? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qFerrySub, "42", "58"); res.Correct || !strings.Contains(res.Diagnosis, "decreases the Step 1 total") {
		t.Fatalf("multi_step ferry subtract must diagnose adding instead of subtracting: %+v", res)
	}
	qFerryAdd := "A ferry packs 5 crates with 10 life vests in each, then receives 8 more life vests. How many life vests are there in all? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qFerryAdd, "58", "42"); res.Correct || !strings.Contains(res.Diagnosis, "increases the Step 1 total") {
		t.Fatalf("multi_step ferry add must diagnose subtracting instead of adding: %+v", res)
	}

	qBudget := `A club budget has \$250. The club buys 3 helmets at \$22 each and 4 vests at \$16 each. How many dollars are left in the budget? (enter a number)`
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudget, "120", "$120"); !res.Correct {
		t.Fatalf("multi_step must accept leading $ on dollar answer: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudget, "120", "$250 - $130"); res.Correct {
		t.Fatalf("multi_step must block unevaluated dollar expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudget, "120", "130"); res.Correct || !strings.Contains(res.Diagnosis, "total amount spent") {
		t.Fatalf("multi_step budget must diagnose stopping at amount spent: %+v", res)
	}
	qBudgetSpent := `A club budget has \$250. The club buys 3 helmets at \$22 each and 4 vests at \$16 each. How many dollars does the club spend altogether? (enter a number)`
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudgetSpent, "130", "120"); res.Correct || !strings.Contains(res.Diagnosis, "left in the budget") {
		t.Fatalf("multi_step budget_spent must diagnose answering leftover instead of spent: %+v", res)
	}
	qBudgetSplit := `A club budget has \$120. The club buys 4 helmets at \$15 each and splits the remaining dollars equally to buy 5 vests. How many dollars can the club spend on each vest? (enter a number)`
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudgetSplit, "12", "60"); res.Correct || !strings.Contains(res.Diagnosis, "remaining budget after helmets") {
		t.Fatalf("multi_step budget_split must diagnose stopping at remaining budget: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudgetSplit, "12", "36"); res.Correct || !strings.Contains(res.Diagnosis, "spends money from the budget") {
		t.Fatalf("multi_step budget_split must diagnose adding instead of subtracting: %+v", res)
	}
	qBudgetSplitAdd := `A club budget has \$120. The club returns 4 helmets for a refund of \$15 each and splits the whole budget equally to buy 5 vests. How many dollars can the club spend on each vest? (enter a number)`
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudgetSplitAdd, "36", "180"); res.Correct || !strings.Contains(res.Diagnosis, "total budget after the refund") {
		t.Fatalf("multi_step budget_split_add must diagnose stopping at total budget: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudgetSplitAdd, "36", "12"); res.Correct || !strings.Contains(res.Diagnosis, "adds money back") {
		t.Fatalf("multi_step budget_split_add must diagnose subtracting instead of adding: %+v", res)
	}
	qCutSplit := "A trail crew has 60 meters of rope. The crew cuts off 3 pieces that are each 8 meters long and uses the remaining rope to cut 4 equal pieces. How many meters long is each remaining piece? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutSplit, "9", "36"); res.Correct || !strings.Contains(res.Diagnosis, "remaining rope after cutting") {
		t.Fatalf("multi_step cut_split must diagnose stopping at remaining rope: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutSplit, "9", "21"); res.Correct || !strings.Contains(res.Diagnosis, "takes length away") {
		t.Fatalf("multi_step cut_split must diagnose adding instead of subtracting: %+v", res)
	}
	qCutSplitAdd := "A trail crew has 60 meters of rope. The crew joins 3 extra pieces that are each 8 meters long and splits the total rope into 4 equal pieces. How many meters long is each piece? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutSplitAdd, "21", "84"); res.Correct || !strings.Contains(res.Diagnosis, "total rope after joining") {
		t.Fatalf("multi_step cut_split_add must diagnose stopping at total rope: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutSplitAdd, "21", "9"); res.Correct || !strings.Contains(res.Diagnosis, "adds length to the starting rope") {
		t.Fatalf("multi_step cut_split_add must diagnose subtracting instead of adding: %+v", res)
	}
	qCutLeft := "A trail crew has 52 meters of rope. The crew cuts 3 pieces that are each 4 meters long and 4 pieces that are each 5 meters long. How many meters of rope are left? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutLeft, "20", "32"); res.Correct || !strings.Contains(res.Diagnosis, "total rope cut off") {
		t.Fatalf("multi_step cut_left must diagnose stopping at total rope cut off: %+v", res)
	}
	qCutUsed := "A trail crew has 52 meters of rope. The crew cuts 3 pieces that are each 4 meters long and 4 pieces that are each 5 meters long. How many meters of rope does the crew cut altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCutUsed, "32", "20"); res.Correct || !strings.Contains(res.Diagnosis, "rope left over") {
		t.Fatalf("multi_step cut_used must diagnose answering leftover instead of cut altogether: %+v", res)
	}
	qCrate := "Two boats bring 22 fish and 17 fish. Crew members pack 6 fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qCrate, "7", "6"); res.Correct || !strings.Contains(res.Diagnosis, "36 fish") || !strings.Contains(res.Diagnosis, "?") || strings.Contains(res.Diagnosis, "1 more crate is needed") {
		t.Fatalf("multi_step crates must diagnose missing extra crate: %+v", res)
	}

	qPat := "A number pattern starts at 17 and follows the rule 'add 5'. What is the ones digit of the 28th number in the pattern? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qPat, "2", "17+5"); res.Correct {
		t.Fatalf("prealg.func.rule must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qPat, "2", "7"); res.Correct || !strings.Contains(res.Diagnosis, "odd or even") {
		t.Fatalf("prealg.func.rule ones_digit must diagnose opposite alternating digit: %+v", res)
	}
	qPatAdd := "A number pattern starts at 7 and follows the rule 'add 4'. The first three numbers are 7, 11, 15. What is the 6th number in the pattern? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qPatAdd, "27", "19"); res.Correct || !strings.Contains(res.Diagnosis, "4th number") {
		t.Fatalf("prealg.func.rule KP 1 add must diagnose stopping at 4th term: %+v", res)
	}
	qPatMul := "A number pattern starts at 4 and follows the rule 'multiply by 2'. The first three numbers are 4, 8, 16. What is the 5th number in the pattern? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qPatMul, "64", "18"); res.Correct || !strings.Contains(res.Diagnosis, "multiplies each number by 2") {
		t.Fatalf("prealg.func.rule KP 1 multiply must diagnose adding instead of multiplying: %+v", res)
	}
	qBorder := "A tile border starts with 5 squares in Figure 1 and adds 4 squares in each new figure: Figure 1 has 5 squares, Figure 2 has 9 squares and Figure 3 has 13 squares. How many squares are in Figure 6? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "25", "17"); res.Correct || !strings.Contains(res.Diagnosis, "Figure 4") {
		t.Fatalf("tile border must diagnose actual Figure 4 (17): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "25", "8"); res.Correct || strings.Contains(res.Diagnosis, "Figure 4") {
		t.Fatalf("tile border must NOT falsely diagnose t1+3 (8) as Figure 4: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "25", "29"); res.Correct || !strings.Contains(res.Diagnosis, "Figure 1 already starts") {
		t.Fatalf("tile border must diagnose off-by-1 figure (29 = exp+d): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "25", "24"); res.Correct || strings.Contains(res.Diagnosis, "Figure 1 already starts") {
		t.Fatalf("tile border must NOT misdiagnose +-1 arithmetic slip (24) as figure-count error: %+v", res)
	}

	// 5. Flag-off preservation for all 3 concepts.
	_, regOff := newGrade4TestEngine(t, false)
	pOffComp, err := regOff.GenerateContext("arith.word.comparison", generator.GeneratorContext{Seed: 7001, KPOrdinal: 1})
	if err != nil || !strings.Contains(pOffComp.Question, "One shelf holds") {
		t.Fatalf("flag-off arith.word.comparison changed: q=%q err=%v", pOffComp.Question, err)
	}
	pOffMS, err := regOff.GenerateContext("arith.word.multi_step", generator.GeneratorContext{Seed: 7002, KPOrdinal: 2})
	if err != nil || strings.Contains(pOffMS.Question, "to pack ALL") {
		t.Fatalf("flag-off arith.word.multi_step leaked Grade 4 KP 2: q=%q err=%v", pOffMS.Question, err)
	}
	pOffRule, err := regOff.GenerateContext("prealg.func.rule", generator.GeneratorContext{Seed: 7003, KPOrdinal: 2})
	if err != nil || !strings.Contains(pOffRule.Question, "linear rule") {
		t.Fatalf("flag-off prealg.func.rule changed: q=%q err=%v", pOffRule.Question, err)
	}
}

func TestGrade4Stage3AtlasSlice2(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. arith.dec.add (4.NF.5): KP 1 both directions (50/50), KP 2 both orders < 1, KP 3 mix <1 and >1.
	toH, toT := 0, 0
	tFirst, hFirst := 0, 0
	overOne, underOne := 0, 0
	for i := 0; i < 240; i++ {
		p1, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{Seed: int64(71000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if p1.Facts["kind"] == "tenths_to_hundredths" {
			toH++
		} else if p1.Facts["kind"] == "hundredths_to_tenths" {
			toT++
		} else {
			t.Fatalf("unexpected dec.add KP 1 kind: %+v", p1.Facts)
		}
		p2, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{Seed: int64(72000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if p2.Facts["order"] == "tenths_first" {
			tFirst++
		} else {
			hFirst++
		}
		p3, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{Seed: int64(73000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if p3.Facts["over_one"] == "true" {
			overOne++
		} else {
			underOne++
		}
	}
	if toH < 85 || toT < 85 || tFirst < 85 || hFirst < 85 || overOne < 100 || underOne < 60 {
		t.Fatalf("arith.dec.add balance failed: toH=%d toT=%d tFirst=%d hFirst=%d over=%d under=%d", toH, toT, tFirst, hFirst, overOne, underOne)
	}

	// Grading & diagnoses on arith.dec.add: exact denominator on KP 1, fraction/proper-mixed on KP 2-3, no decimals, no copier.
	qDecKP1 := "Write 4/10 as an equivalent fraction with denominator 100."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP1, "40/100", "4/10"); res.Correct {
		t.Fatalf("dec.add KP 1 must reject unchanged 4/10: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP1, "40/100", "0.40"); res.Correct {
		t.Fatalf("dec.add KP 1 must reject decimal 0.40: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP1, "40/100", "40/100"); !res.Correct {
		t.Fatalf("dec.add KP 1 must accept 40/100: %+v", res)
	}
	qDecKP2 := "Add: 3/10 + 14/100. Write your answer as a fraction."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP2, "44/100", "3/10 + 14/100"); res.Correct {
		t.Fatalf("dec.add KP 2 must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP2, "44/100", "0.44"); res.Correct {
		t.Fatalf("dec.add KP 2 must reject decimal: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP2, "44/100", "11/25"); !res.Correct {
		t.Fatalf("dec.add KP 2 must accept equivalent reduced fraction 11/25: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP2, "44/100", "17/110"); res.Correct || !strings.Contains(res.Diagnosis, "Tenths and hundredths are different-sized pieces") || !strings.Contains(res.Diagnosis, "How many hundredths equal 3 tenths?") || strings.Contains(strings.ToLower(res.Diagnosis), "you added") {
		t.Fatalf("dec.add KP 2 must coach tenths/hundredths pieces without inferred intent on 17/110: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP2, "44/100", "17/100"); res.Correct || !strings.Contains(res.Diagnosis, "Rewrite 3/10 as 30/100") || strings.Contains(strings.ToLower(res.Diagnosis), "you added") {
		t.Fatalf("dec.add KP 2 must diagnose unscaled 17/100 without inferred intent: %+v", res)
	}
	qDecKP3 := "Add: 7/10 + 45/100. Write your answer as a fraction."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP3, "115/100", "1 15/100"); !res.Correct {
		t.Fatalf("dec.add KP 3 must accept valid proper mixed 1 15/100: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP3, "115/100", "1 115/100"); res.Correct {
		t.Fatalf("dec.add KP 3 must reject unregrouped 1 115/100: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP3, "115/100", "4611686018427387905 15/100"); res.Correct {
		t.Fatalf("dec.add KP 3 must reject overflowing mixed whole without int64 wrap: %+v", res)
	}

	// 2. prealg.measure.convert (4.MD.1-2): balanced KP 1 x100/x1000 + double-zero extra on x1000,
	//    KP 2 time + customary, KP 3 no Step-1 == final answer, comma/unit/base-60 grading & diagnoses.
	mKinds := map[string]int{}
	placeholderCount := 0
	kp1Factor100, kp1Factor1000, kp1DoubleZero1000 := 0, 0, 0
	for i := 0; i < 300; i++ {
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext("prealg.measure.convert", generator.GeneratorContext{Seed: int64(74000 + kp*1000 + i), KPOrdinal: kp})
			if err != nil {
				t.Fatal(err)
			}
			mKinds[p.Facts["kind"]]++
			if p.Facts["kind"] == "metric_mixed" {
				ext, _ := strconv.Atoi(p.Facts["extra"])
				fac, _ := strconv.Atoi(p.Facts["factor"])
				if fac == 100 {
					kp1Factor100++
				} else if fac == 1000 {
					kp1Factor1000++
					if ext >= 2 && ext <= 9 {
						kp1DoubleZero1000++
					}
				}
				if (fac == 100 && ext < 10) || (fac == 1000 && ext < 100) {
					placeholderCount++
				}
			}
			if p.Facts["kind"] == "word_sub" {
				mt, _ := strconv.Atoi(p.Facts["mixed_total"])
				os, _ := strconv.Atoi(p.Facts["other"])
				ansVal, _ := strconv.Atoi(p.Answer)
				if mt <= 0 || os <= 0 || ansVal == mt || ansVal == os {
					t.Fatalf("measure.convert word_sub answer coincided with Step-1 or given operand: ans=%d mt=%d os=%d q=%q", ansVal, mt, os, p.Question)
				}
			}
		}
	}
	if mKinds["metric_direct"] < 50 || mKinds["metric_mixed"] < 150 || mKinds["cust_time_direct"] < 50 || mKinds["cust_time_mixed"] < 150 || mKinds["word_add"] < 100 || mKinds["word_sub"] < 100 || placeholderCount < 60 {
		t.Fatalf("prealg.measure.convert balance failed: kinds=%v placeholders=%d", mKinds, placeholderCount)
	}
	if kp1Factor100 < 65 || kp1Factor1000 < 65 || kp1DoubleZero1000 < 10 {
		t.Fatalf("prealg.measure.convert KP 1 must balance x100 vs x1000 and include 2..9 double-zero extras on x1000: f100=%d f1000=%d dz1000=%d",
			kp1Factor100, kp1Factor1000, kp1DoubleZero1000)
	}
	qMeas := "Convert 2 m 5 cm to centimeters. (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeas, "205", "2*100+5"); res.Correct {
		t.Fatalf("measure.convert must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeas, "205", "2,05"); res.Correct {
		t.Fatalf("measure.convert must reject malformed comma grouping 2,05: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeas, "205", "205 cm"); !res.Correct {
		t.Fatalf("measure.convert must accept matching target unit 205 cm: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeas, "205", "205 m"); res.Correct {
		t.Fatalf("measure.convert must reject wrong unit 205 m: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeas, "205", "25"); res.Correct || !strings.Contains(res.Diagnosis, "place-value zeros") {
		t.Fatalf("measure.convert must diagnose metric concatenation trap 25: %+v", res)
	}
	qMeasIn := "Convert 2 ft 5 in to inches. (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeasIn, "29", "29 inch"); !res.Correct {
		t.Fatalf("measure.convert must accept singular target unit 29 inch: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeasIn, "29", "29 inche"); res.Correct {
		t.Fatalf("measure.convert must reject malformed unit 29 inche: %+v", res)
	}
	qMeasTime := "Convert 3 hr 20 min to minutes. (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeasTime, "200", "320"); res.Correct || !strings.Contains(res.Diagnosis, "60") || strings.Contains(res.Diagnosis, "place-value zeros") {
		t.Fatalf("measure.convert must diagnose base-100 time error 320 with base-60 message (not place-value zeros): %+v", res)
	}
	qMeasLb := "Convert 3 lb 5 oz to ounces. (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qMeasLb, "53", "35"); res.Correct || strings.Contains(res.Diagnosis, "place-value zeros") || !strings.Contains(res.Diagnosis, "16") {
		t.Fatalf("measure.convert must diagnose customary concatenation 35 using factor 16 (not place-value zeros): %+v", res)
	}

	// 3. stat.data.line_plot (4.MD.4): all KP 1-3 kinds, uniform single denominator, no Step-1==final,
	//    symmetric two_stack_diff order, singular unit grammar, mixed-number form cues.
	lpKinds := map[string]int{}
	twoStackFirstBigger, twoStackSecondBigger := 0, 0
	for i := 0; i < 360; i++ {
		for kp := 1; kp <= 3; kp++ {
			p, err := reg.GenerateContext("stat.data.line_plot", generator.GeneratorContext{Seed: int64(77000 + kp*1000 + i), KPOrdinal: kp})
			if err != nil {
				t.Fatal(err)
			}
			lpKinds[p.Facts["kind"]]++
			if !strings.HasPrefix(p.Question, "Line plot (") && !strings.HasPrefix(p.Question, "Make a line plot (") {
				t.Fatalf("line_plot missing standard header: %q", p.Question)
			}
			if strings.Contains(p.Question, " 1 inches") || strings.Contains(p.Question, " 1 feet") || strings.Contains(p.Explanation, " 1 inches") || strings.Contains(p.Explanation, " 1 feet") {
				t.Fatalf("line_plot produced ungrammatical plural unit for 1: q=%q expl=%q", p.Question, p.Explanation)
			}
			if p.Facts["kind"] == "build_plot" {
				tm, _ := strconv.Atoi(p.Facts["total_marks"])
				if tm < 5 || tm > 7 {
					t.Fatalf("line_plot build_plot total_marks=%d outside [5,7]: %q", tm, p.Question)
				}
			}
			if p.Facts["kind"] == "two_stack_diff" {
				if p.Facts["order"] == "first_bigger" {
					twoStackFirstBigger++
				} else if p.Facts["order"] == "second_bigger" {
					twoStackSecondBigger++
				}
			}
		}
	}
	for _, want := range []string{"build_plot", "count_at_least", "count_more_than", "count_less_than", "count_exact", "count_total", "range_diff", "range_sum", "stack_total", "two_stack_sum", "two_stack_diff"} {
		if lpKinds[want] < 25 {
			t.Fatalf("stat.data.line_plot under-represented kind %s: %v", want, lpKinds)
		}
	}
	if twoStackFirstBigger < 15 || twoStackSecondBigger < 15 {
		t.Fatalf("stat.data.line_plot two_stack_diff must balance first_bigger vs second_bigger order: first=%d second=%d",
			twoStackFirstBigger, twoStackSecondBigger)
	}
	qLP := "Line plot (shell lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 3/4: X | 1 1/4: XXX | 1 3/4: XX. What is the difference between the longest and shortest shells, in inches?"
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "1 3/4 - 1/4"); res.Correct {
		t.Fatalf("line_plot must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "1 2/4"); !res.Correct {
		t.Fatalf("line_plot must accept equivalent unreduced proper mixed 1 2/4: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "5 1/2", "11/2"); !res.Correct {
		t.Fatalf("line_plot must accept equivalent improper fraction 11/2 for 5 1/2: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "5 1/2", "22/4"); !res.Correct {
		t.Fatalf("line_plot must accept equivalent unreduced improper fraction 22/4 for 5 1/2: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "5 1/2", "4 3/2"); res.Correct {
		t.Fatalf("line_plot must reject unregrouped mixed 4 3/2: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "1.5"); res.Correct {
		t.Fatalf("line_plot must reject decimal 1.5: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "2"); res.Correct || !strings.Contains(res.Diagnosis, "subtract the shortest plotted") {
		t.Fatalf("line_plot must diagnose range_diff overshoot: %+v", res)
	}
	qLPBuild := "Make a line plot (shell lengths in inches, scale 0 to 2 by 1/4) for these 5 measurements: 1/2, 1/4, 1 1/4, 1/4, 1 1/4. Place one X above the matching tick for each measurement."
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPBuild, "1/4:2, 2/4:1, 1 1/4:2", "1 1/4:2, 1/2:1, 1/4:2"); !res.Correct {
		t.Fatalf("line_plot build_plot must accept reordered equivalent fractions (1/2 == 2/4): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPBuild, "1/4:2, 2/4:1, 1 1/4:2", "1/4:2, 2/4:1, 4611686018427387905 1/4:2"); res.Correct {
		t.Fatalf("line_plot build_plot must reject int64-overflowing mixed tick: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPBuild, "1/4:2, 2/4:1, 1 1/4:2", "1/4:1"); res.Correct || !strings.Contains(res.Diagnosis, "1 X-mark,") {
		t.Fatalf("line_plot build_plot must use singular 1 X-mark when user placed 1: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPBuild, "1/4:2, 2/4:1, 1 1/4:2", "1/4:2, 2/4:1, 1 1/4:1"); res.Correct || !strings.Contains(res.Diagnosis, "4 X-marks") {
		t.Fatalf("line_plot build_plot must diagnose wrong total mark count: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPBuild, "1/4:2, 2/4:1, 1 1/4:2", "1/4:3, 2/4:1, 1 1/4:1"); res.Correct || !strings.Contains(res.Diagnosis, "stack height") {
		t.Fatalf("line_plot build_plot must diagnose wrong stack heights when total matches: %+v", res)
	}

	// 4. geo.basic.angle_measure (4.MD.6-7): unlabeled protractor + interactive angle sketching,
	//    live copier bypass closed, case-insensitive degrees, KP 2 >=90 overlap & diagnoses.
	qAngProt := "Use the protractor to measure the angle shown, in degrees. [protractor:25,110]"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngProt, "85", "110 - 25"); res.Correct {
		t.Fatalf("angle_measure must block unevaluated expression 110 - 25: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngProt, "85", "85 DEG"); !res.Correct {
		t.Fatalf("angle_measure must accept case-insensitive DEG suffix: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngProt, "85", "110"); res.Correct || !strings.Contains(res.Diagnosis, "farther ray") {
		t.Fatalf("angle_measure unlabeled protractor must diagnose reading farther ray 110: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngProt, "85", "95"); res.Correct || !strings.Contains(res.Diagnosis, "opposite side of the 180-degree protractor") {
		t.Fatalf("angle_measure unlabeled protractor must diagnose opposite-side wrong-scale 95: %+v", res)
	}
	qAngSketch := "Use the protractor to sketch an angle of 115 degrees."
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngSketch, "115", "115"); !res.Correct {
		t.Fatalf("angle_measure sketch must accept exact 115: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngSketch, "115", "65"); res.Correct || !strings.Contains(res.Diagnosis, "acute") {
		t.Fatalf("angle_measure sketch must diagnose supplementary 65 for 115: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngSketch, "115", "120"); res.Correct || !strings.Contains(res.Diagnosis, "5 degrees away") || !strings.Contains(res.Diagnosis, "120 degrees") || strings.Contains(res.Diagnosis, "adjust") {
		t.Fatalf("angle_measure sketch must diagnose near-miss 120 for 115: %+v", res)
	}
	qAngAdd := "Two angles sit side by side without overlapping. One measures 105 degrees and the other measures 35 degrees. What is the measure of the combined angle, in degrees?"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngAdd, "140", "70"); res.Correct || !strings.Contains(res.Diagnosis, "combine by adding") {
		t.Fatalf("angle_measure KP 2 must diagnose subtracting instead of adding: %+v", res)
	}
	qAngSub := "A 90-degree right angle is split into two non-overlapping angles. One part measures 28 degrees. What is the measure of the other part, in degrees?"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAngSub, "62", "118"); res.Correct || !strings.Contains(res.Diagnosis, "subtract the known part") {
		t.Fatalf("angle_measure KP 3 must diagnose adding instead of subtracting: %+v", res)
	}
	sawObtuseKP2 := 0
	kp1Meas, kp1Sketch := 0, 0
	kp0Add, kp0Sub, kp0Meas, kp0Sketch := 0, 0, 0, 0
	for i := 0; i < 240; i++ {
		p1, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Seed: int64(78500 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if p1.Facts["kind"] == "measure_protractor" {
			kp1Meas++
			if strings.Contains(p1.Question, "points to ") {
				t.Fatalf("angle_measure KP 1 measure_protractor must NOT reveal ray readings in prose: %q", p1.Question)
			}
		} else if p1.Facts["kind"] == "sketch_protractor" {
			kp1Sketch++
		} else {
			t.Fatalf("unexpected angle_measure KP 1 kind: %+v", p1.Facts)
		}
		p0, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Seed: int64(79000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		low0 := strings.ToLower(p0.Question)
		switch {
		case strings.Contains(low0, "sit side by side"):
			kp0Add++
		case strings.Contains(low0, "measure the angle shown"):
			kp0Meas++
		case strings.Contains(low0, "sketch an angle"):
			kp0Sketch++
		default:
			kp0Sub++
		}
		p2, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Seed: int64(79500 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p2.Facts["part_a"])
		b, _ := strconv.Atoi(p2.Facts["part_b"])
		if a >= 90 || b >= 90 {
			sawObtuseKP2++
		}
	}
	if kp1Meas < 85 || kp1Sketch < 85 || sawObtuseKP2 < 50 || kp0Add < 55 || kp0Sub < 55 || kp0Meas < 15 || kp0Sketch < 15 {
		t.Fatalf("angle_measure balance failed: kp1Meas=%d kp1Sketch=%d obtuseKP2=%d kp0Add=%d kp0Sub=%d kp0Meas=%d kp0Sketch=%d",
			kp1Meas, kp1Sketch, sawObtuseKP2, kp0Add, kp0Sub, kp0Meas, kp0Sketch)
	}

	// 5. Flag-off preservation for all 3 newly added concepts.
	_, regOff := newGrade4TestEngine(t, false)
	pOffDec, err := regOff.GenerateContext("arith.dec.add", generator.GeneratorContext{Seed: 8001, KPOrdinal: 1})
	if err != nil || strings.Contains(pOffDec.Question, "with denominator") {
		t.Fatalf("flag-off arith.dec.add leaked Grade 4: q=%q err=%v", pOffDec.Question, err)
	}
	pOffMeas, err := regOff.GenerateContext("prealg.measure.convert", generator.GeneratorContext{Seed: 8002, KPOrdinal: 1})
	if err != nil || strings.Contains(pOffMeas.Question, "(enter a number)") {
		t.Fatalf("flag-off prealg.measure.convert leaked Grade 4: q=%q err=%v", pOffMeas.Question, err)
	}
	pOffLP, err := regOff.GenerateContext("stat.data.line_plot", generator.GeneratorContext{Seed: 8003, KPOrdinal: 1})
	if err != nil || strings.HasPrefix(pOffLP.Question, "Line plot (") {
		t.Fatalf("flag-off stat.data.line_plot leaked Grade 4: q=%q err=%v", pOffLP.Question, err)
	}
}

func TestGrade4SweepSliceAExperienceAndGrader(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// 1. Copier / decimal bypass closed on frac.add.same, frac.sub.same, frac.mult.whole and legacy bare-numeric ops.
	if res := eng.GradeAnswerForQuestion("frac.add.same", "Add 2/8 + 3/8", "5/8", "2/8 + 3/8"); res.Correct {
		t.Fatalf("frac.add.same must block unevaluated copier expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", "Add 2/8 + 3/8", "5/8", "0.625"); res.Correct {
		t.Fatalf("frac.add.same must reject decimal 0.625: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", "Add 3/6 + 3/6", "1", "6/6"); !res.Correct {
		t.Fatalf("frac.add.same must accept equivalent fraction 6/6: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", "Subtract 7/8 - 3/8", "1/2", "7/8 - 3/8"); res.Correct {
		t.Fatalf("frac.sub.same must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", "Subtract 7/8 - 3/8", "1/2", "4/8"); !res.Correct {
		t.Fatalf("frac.sub.same must accept unreduced equivalent 4/8: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", "Compute 3 x 2/5", "6/5", "3 * 2/5"); res.Correct {
		t.Fatalf("frac.mult.whole must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", "Compute 3 x 2/5", "6/5", "1 1/5"); !res.Correct {
		t.Fatalf("frac.mult.whole must accept equivalent proper mixed 1 1/5: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", "What is 1,234 + 2,345?", "3579", "1234 + 2345"); res.Correct {
		t.Fatalf("arith.add.four_digit must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.tables", "What is 6 x 7?", "42", "6 * 7"); res.Correct {
		t.Fatalf("arith.mult.tables must block unevaluated expression: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.area", "Find the area of a 5 m by 8 m rectangle.", "40", "5 * 8"); res.Correct {
		t.Fatalf("geo.quad.area must block unevaluated expression: %+v", res)
	}

	// 2. Unit suffix acceptance on stat.data.line_plot & prealg.measure.convert, MathLive degree symbol, frac.mixed.convert regroup cue.
	qLP := "Line plot (shell lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1 3/4: XX. What is the difference between the longest and shortest shells, in inches?"
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "1 1/2 inches"); !res.Correct {
		t.Fatalf("stat.data.line_plot must accept matching unit '1 1/2 inches': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "3/2 in."); !res.Correct {
		t.Fatalf("stat.data.line_plot must accept matching dotted unit '3/2 in.': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLP, "1 1/2", "1.5 in."); res.Correct {
		t.Fatalf("stat.data.line_plot must still reject decimal '1.5 in.': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", "Convert 3 hr 20 min to minutes. (enter a number)", "200", "200 mins"); !res.Correct {
		t.Fatalf("prealg.measure.convert must accept '200 mins': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", "Convert 2 ft 7 in to inches. (enter a number)", "31", "31 in."); !res.Correct {
		t.Fatalf("prealg.measure.convert must accept '31 in.': %+v", res)
	}
	// Lone currency sign on physical measurements must earn no credit, while bare numbers, matching units and paired math wrappers stay accepted.
	for _, tc := range []struct {
		cid, q, exp, ans string
		want             bool
	}{
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$5005", false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$5,005", false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$5005 m", false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", `\$5005`, false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "5005$", false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$5005$$", false},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "5005", true},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "5005 meters", true},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$5005$", true},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", "$$5005$$", true},
		{"prealg.measure.convert", "Convert 5 km 5 m to meters. (enter a number)", "5005", `\(5005\)`, true},
		{"stat.data.line_plot", "The line plot shows ribbon lengths in inches. What is the total length in inches?", "5 1/2", "$5 1/2", false},
		{"stat.data.line_plot", "The line plot shows ribbon lengths in inches. What is the total length in inches?", "5 1/2", "$5 1/2 inches", false},
		{"stat.data.line_plot", "The line plot shows ribbon lengths in inches. What is the total length in inches?", "5 1/2", "$11/2", false},
		{"stat.data.line_plot", "The line plot shows ribbon lengths in inches. What is the total length in inches?", "5 1/2", "$5 1/2$", true},
		{"stat.data.line_plot", "The line plot shows ribbon lengths in inches. What is the total length in inches?", "5 1/2", `$\frac{11}{2}$`, true},
		{"geo.basic.angle_measure", "Use the protractor to measure the angle shown, in degrees. [protractor:25,70]", "45", "$45", false},
		{"geo.basic.angle_measure", "Use the protractor to measure the angle shown, in degrees. [protractor:25,70]", "45", "$45°", false},
		{"geo.basic.angle_measure", "Use the protractor to measure the angle shown, in degrees. [protractor:25,70]", "45", `$45^{\circ}$`, true},
	} {
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.ans)
		if res.Correct != tc.want {
			t.Fatalf("%s %q -> got correct=%v want %v (%+v)", tc.cid, tc.ans, res.Correct, tc.want, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", "Use the protractor to measure the angle shown, in degrees. [protractor:25,70]", "45", `45^{\circ}`); !res.Correct {
		t.Fatalf("geo.basic.angle_measure must accept MathLive 45^{\\circ}: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", "Convert 11/4 to a mixed number.", "2 3/4", "1 7/4"); res.Correct || !strings.Contains(res.Feedback, "regroup") || strings.Contains(res.Feedback, "whole(s)") {
		t.Fatalf("frac.mixed.convert must give warm singular regrouping cue for 1 7/4: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", "Convert 11/4 to a mixed number.", "2 3/4", "11/4"); res.Correct || strings.Contains(res.Feedback, "2 3/4") {
		t.Fatalf("frac.mixed.convert must not leak 2 3/4 example in feedback: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.35 as a mixed number.", "2 35/100", "4611686018427387906 35/100"); res.Correct {
		t.Fatalf("arith.dec.intro must reject int64 overflow mixed number: %+v", res)
	}
	// Additional copier-blocker coverage (flagship arith.mult.double + remaining Grade 4 numeric/fraction topics).
	for _, tc := range []struct{ cid, q, exp, ans string }{
		{"arith.mult.double", `24 \times 6 = ?`, "144", "24 * 6"},
		{"arith.round.hundreds", "Round 382 to the nearest hundred.", "400", "300 + 100"},
		{"arith.factor.multiple", "Find the smallest multiple of 6 that is at least 32.", "36", "6 * 6"},
		{"frac.basics.parts", "What is the numerator of 3/5?", "3", "1 + 2"},
		{"frac.basics.concept", "A bar is split into 4 equal parts, and 2 of them are filled. What fraction of the bar is filled?", "2/4", "1/4 + 1/4"},
		{"frac.basics.concept", "A bar is split into 4 equal parts, and 2 of them are filled. What fraction of the bar is filled?", "2/4", "0.5"},
	} {
		if res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.ans); res.Correct {
			t.Fatalf("%s must reject copier/decimal %q: %+v", tc.cid, tc.ans, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.concept", "A bar is split into 4 equal parts, and 2 of them are filled. What fraction of the bar is filled?", "2/4", "1/2"); !res.Correct {
		t.Fatalf("frac.basics.concept must accept equivalent fraction 1/2: %+v", res)
	}

	// 3. NextReviewQuestion + GetCurrentQuestion populate AnswerHint & AnswerInputMode,
	//    and all 74 Grade 4 AnswerFormatFor hints have zero e.g. leaks and zero Oxford commas!
	t.Setenv("MATHUA_GRADE4", "1")
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	_, reg := newGrade4TestEngine(t, true)
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	engRev := engine.New(store, dag, reg, nil, nil)
	for _, topic := range concepts.Grade4ReviewedTopics() {
		af := engRev.AnswerFormatFor(topic.ID)
		if strings.Contains(af.Hint, "e.g.") || strings.Contains(af.Hint, ", or ") || strings.Contains(af.Hint, ", and ") {
			t.Fatalf("Grade 4 AnswerFormatFor(%s) leaked example or Oxford comma: %+v", topic.ID, af)
		}
	}
	stRev, err := store.CreateStudent("SweepSliceARev")
	if err != nil {
		t.Fatal(err)
	}
	sid := stRev.ID
	past := time.Now().Add(-48 * time.Hour)
	due := time.Now().Add(-1 * time.Hour)
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID:      sid,
		ConceptID:      "arith.factor.find",
		Status:         "MASTERED",
		Streak:         10,
		Attempts:       10,
		SM2EFactor:     2.5,
		SM2Interval:    2,
		SM2Repetitions: 1,
		MasteredAt:     &past,
		LastAttempted:  &past,
		LastReviewed:   &past,
		NextReviewDue:  &due,
	}); err != nil {
		t.Fatal(err)
	}
	revSess, err := store.CreateSession(sid)
	if err != nil {
		t.Fatal(err)
	}
	qRev, err := engRev.NextReviewQuestion(revSess.ID, sid)
	if err != nil || qRev == nil {
		t.Fatalf("NextReviewQuestion failed: q=%+v err=%v", qRev, err)
	}
	if qRev.ConceptID != "arith.factor.find" || qRev.AnswerInputMode != "text" || qRev.AnswerHint == "" || strings.Contains(qRev.AnswerHint, "e.g.") {
		t.Fatalf("NextReviewQuestion must carry AnswerInputMode='text' and example-free AnswerHint for arith.factor.find: %+v", qRev)
	}
	qCur, err := engRev.GetCurrentQuestion(revSess.ID, sid)
	if err != nil || qCur == nil || qCur.AnswerInputMode != "text" || qCur.AnswerHint != qRev.AnswerHint {
		t.Fatalf("GetCurrentQuestion must preserve AnswerInputMode & AnswerHint on 409 recovery: %+v err=%v", qCur, err)
	}

	// 3b. answerExplanation surfaces "Finish the calculation" on newly copier-blocked concepts (e.g. arith.mult.tables).
	engRev.SetStudyAnchor(sid, "arith.mult.tables", "42")
	rCopier, err := engRev.SubmitStudyAnswer(sid, "arith.mult.tables", "6 * 7", 5.0, "What is 6 x 7?")
	if err != nil || rCopier.Correct || !strings.Contains(rCopier.Explanation, "Finish the calculation") {
		t.Fatalf("arith.mult.tables copier miss must surface 'Finish the calculation' in Explanation: %+v err=%v", rCopier, err)
	}

	// 4. Capable-but-careless provisional lockout protection across BOTH durable outbox
	//    (SubmitStudyAnswerWithSubmission) AND session (SubmitAnswer) paths:
	//    In Grade 4, pause after two misses. Only revisit prerequisites
	//    that teach the missing step. No-trade addition cannot teach carrying.
	//    Under flag-off, miss #1 still demotes (upstream parity).
	for _, g4 := range []bool{true, false} {
		if g4 {
			t.Setenv("MATHUA_GRADE4", "1")
		} else {
			t.Setenv("MATHUA_GRADE4", "0")
		}
		dag2, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
		if err != nil {
			t.Fatal(err)
		}
		_, reg2 := newGrade4TestEngine(t, g4)
		st2, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer st2.Close()
		e2 := engine.New(st2, dag2, reg2, nil, nil)
		targetCID := "arith.add.carry"
		c := dag2.Concept(targetCID)
		if c == nil || len(c.Prerequisites) == 0 {
			t.Fatalf("expected prereqs for %s", targetCID)
		}
		prereqCID := c.Prerequisites[0]

		// 4a. Durable outbox path (SubmitStudyAnswerWithSubmission -> outbox.go:65).
		stu, err := st2.CreateStudent("CarelessOutbox-" + strconv.FormatBool(g4))
		if err != nil {
			t.Fatal(err)
		}
		u := stu.ID
		now := time.Now()
		if err := st2.UpsertProgress(&storage.ConceptProgress{
			StudentID:       u,
			ConceptID:       prereqCID,
			Status:          "PRACTICING",
			IsProvisional:   true,
			PlacementSeeded: true,
			Streak:          2,
			Attempts:        2,
			SM2EFactor:      2.5,
			LastAttempted:   &now,
		}); err != nil {
			t.Fatal(err)
		}
		e2.SetStudyAnchor(u, targetCID, "43")
		r1, err := e2.SubmitStudyAnswerWithSubmission(u, targetCID, "33", 5.0, "28 + 15 = ?", "outbox-sub-1")
		if err != nil || r1.Correct {
			t.Fatalf("outbox g4=%v miss #1 unexpected: res=%+v err=%v", g4, r1, err)
		}
		_ = e2.ProcessStudyEffects(u, 20)
		pAfter1, err := st2.GetProgress(u, prereqCID)
		if err != nil || pAfter1 == nil {
			t.Fatal(err)
		}
		if g4 && pAfter1.Status == "LEARNING" {
			t.Fatalf("Grade 4 outbox miss #1 must NOT demote provisional prereq %s!", prereqCID)
		}
		if !g4 && pAfter1.Status != "LEARNING" {
			t.Fatalf("Flag-off outbox miss #1 must preserve upstream provisional fallback on %s (got %s)", prereqCID, pAfter1.Status)
		}
		if g4 {
			e2.SetStudyAnchor(u, targetCID, "53")
			r2, err := e2.SubmitStudyAnswerWithSubmission(u, targetCID, "43", 5.0, "38 + 15 = ?", "outbox-sub-2")
			if err != nil || r2.Correct || !r2.Halted {
				t.Fatalf("Grade 4 outbox miss #2 must halt: res=%+v err=%v", r2, err)
			}
			_ = e2.ProcessStudyEffects(u, 20)
			pAfter2, err := st2.GetProgress(u, prereqCID)
			if err != nil || pAfter2 == nil || pAfter2.Status != "PRACTICING" || !pAfter2.IsProvisional {
				t.Fatalf("two dropped tens should keep support in the carrying lesson, got %+v", pAfter2)
			}
		}

		// 4b. Session SubmitAnswer path (engine.go:1646 wasHalted + miss #1 preserve / miss #2 demote + remedial).
		//     Build a minimal 2-concept DAG (prereq -> target) so NextQuestion deterministically serves targetCID.
		miniDir := t.TempDir()
		miniJSON := fmt.Sprintf(`[
			{"id":"%s","label":"Prereq","domain":"arithmetic","subdomain":"add","grading_type":"numeric","prerequisites":[],"mastery_threshold":{"streak":5,"avg_time_seconds":10}},
			{"id":"%s","label":"Target","domain":"arithmetic","subdomain":"add","grading_type":"numeric","prerequisites":["%s"],"mastery_threshold":{"streak":5,"avg_time_seconds":10}}
		]`, prereqCID, targetCID, prereqCID)
		if err := os.WriteFile(filepath.Join(miniDir, "mini.json"), []byte(miniJSON), 0o600); err != nil {
			t.Fatal(err)
		}
		miniDAG, err := concepts.LoadDir(miniDir)
		if err != nil {
			t.Fatal(err)
		}
		eSess := engine.New(st2, miniDAG, reg2, nil, nil)
		stuS, err := st2.CreateStudent("CarelessSess-" + strconv.FormatBool(g4))
		if err != nil {
			t.Fatal(err)
		}
		uS := stuS.ID
		if err := st2.UpsertProgress(&storage.ConceptProgress{
			StudentID:       uS,
			ConceptID:       prereqCID,
			Status:          "MASTERED",
			IsProvisional:   true,
			PlacementSeeded: true,
			Streak:          5,
			Attempts:        5,
			SM2EFactor:      2.5,
			LastAttempted:   &now,
			LastReviewed:    &now,
		}); err != nil {
			t.Fatal(err)
		}
		sess, err := st2.CreateSession(uS)
		if err != nil {
			t.Fatal(err)
		}
		q1, err := eSess.NextQuestion(sess.ID, uS)
		if err != nil || q1 == nil || q1.ConceptID != targetCID {
			t.Fatalf("NextQuestion #1 unexpected: q=%+v err=%v", q1, err)
		}
		sr1, err := eSess.SubmitAnswer(sess.ID, uS, q1.AttemptID, "999999", 5.0)
		if err != nil || sr1.Correct {
			t.Fatalf("session g4=%v miss #1 unexpected: res=%+v err=%v", g4, sr1, err)
		}
		ps1, err := st2.GetProgress(uS, prereqCID)
		if err != nil || ps1 == nil {
			t.Fatal(err)
		}
		if g4 && ps1.Status == "LEARNING" {
			t.Fatalf("Grade 4 SubmitAnswer miss #1 must NOT demote provisional prereq %s!", prereqCID)
		}
		if !g4 && ps1.Status != "LEARNING" {
			t.Fatalf("Flag-off SubmitAnswer miss #1 must demote provisional prereq %s (got %s)", prereqCID, ps1.Status)
		}
		if g4 {
			q2, err := eSess.NextQuestion(sess.ID, uS)
			if err != nil || q2 == nil || q2.ConceptID != targetCID {
				t.Fatalf("NextQuestion #2 unexpected: q=%+v err=%v", q2, err)
			}
			sr2, err := eSess.SubmitAnswer(sess.ID, uS, q2.AttemptID, "999999", 5.0)
			if err != nil || sr2.Correct || !sr2.Halted {
				t.Fatalf("Grade 4 SubmitAnswer miss #2 must halt: res=%+v err=%v", sr2, err)
			}
			ps2, err := st2.GetProgress(uS, prereqCID)
			if err != nil || ps2 == nil || ps2.Status != "MASTERED" || !ps2.IsProvisional {
				t.Fatalf("two guesses do not identify a prerequisite to demote, got %+v", ps2)
			}
			foundTarget := false
			for _, id := range sr2.Remedial {
				if id == prereqCID {
					t.Fatalf("unexplained guesses queued unrelated remedy %s", id)
				}
				if id == targetCID {
					foundTarget = true
				}
			}
			if !foundTarget {
				t.Fatalf("Grade 4 SubmitAnswer miss #2 must preserve halt remedial queue including %s, got %v", targetCID, sr2.Remedial)
			}
		}
	}
}

func TestGrade4SweepSliceBFractionsAndAlignment(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. frac.add.same KP 1 (direct), KP 2 (4.NF.3b 2- and 3-part decomposition), KP 3 (4.NF.3d join + missing-part word problems).
	kindsAdd := map[string]int{}
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("frac.add.same", generator.GeneratorContext{
				Seed: int64(81000 + kp*1000 + i), Grade4: true, KPOrdinal: kp, Difficulty: 0.4,
			})
			if err != nil {
				t.Fatalf("frac.add.same KP %d err: %v", kp, err)
			}
			if strings.Contains(p.Question, "%!(") {
				t.Fatalf("frac.add.same KP %d format bug: %q", kp, p.Question)
			}
			if kp == 1 && (strings.Contains(p.Question, `\frac{2}{8} + \frac{3}{8}`) || strings.Contains(p.Question, `\frac{2}{8} + \frac{4}{8}`)) {
				t.Fatalf("frac.add.same KP 1 echoed worked example: %q", p.Question)
			}
			if k := p.Facts["kind"]; k != "" {
				kindsAdd[k]++
			}
			if res := eng.GradeAnswerForQuestion("frac.add.same", p.Question, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("frac.add.same KP %d self-grade failed: q=%q ans=%q res=%+v", kp, p.Question, p.Answer, res)
			}
		}
	}
	for _, wantKind := range []string{"decomp_2", "decomp_3", "word_join", "word_missing"} {
		if kindsAdd[wantKind] < 20 {
			t.Fatalf("frac.add.same missing balanced kind %q: %+v", wantKind, kindsAdd)
		}
	}

	// 2. frac.sub.same KP 1 (direct) & KP 2 (4.NF.3d take-away + compare word problems).
	kindsSub := map[string]int{}
	for kp := 1; kp <= 2; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("frac.sub.same", generator.GeneratorContext{
				Seed: int64(85000 + kp*1000 + i), Grade4: true, KPOrdinal: kp, Difficulty: 0.4,
			})
			if err != nil {
				t.Fatalf("frac.sub.same KP %d err: %v", kp, err)
			}
			if strings.Contains(p.Question, "%!(") {
				t.Fatalf("frac.sub.same KP %d format bug: %q", kp, p.Question)
			}
			if strings.Contains(p.Question, `\frac{7}{8}`) && strings.Contains(p.Question, `\frac{3}{8}`) {
				t.Fatalf("frac.sub.same KP %d echoed worked example 7/8 and 3/8: %q", kp, p.Question)
			}
			if k := p.Facts["kind"]; k != "" {
				kindsSub[k]++
			}
			if res := eng.GradeAnswerForQuestion("frac.sub.same", p.Question, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("frac.sub.same KP %d self-grade failed: q=%q ans=%q res=%+v", kp, p.Question, p.Answer, res)
			}
		}
	}
	for _, wantKind := range []string{"word_take", "word_cmp", "word_cmp_swap"} {
		if kindsSub[wantKind] < 15 {
			t.Fatalf("frac.sub.same missing balanced kind %q: %+v", wantKind, kindsSub)
		}
	}

	// 3. frac.mult.whole KP 1 (4.NF.4a), KP 2 (4.NF.4b) and KP 3 (4.NF.4c) + worked-example exclusion + flag-off parity.
	kindsMul := map[string]int{}
	exactWholes := 0
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("frac.mult.whole", generator.GeneratorContext{
				Seed: int64(88000 + kp*1000 + i), Grade4: true, KPOrdinal: kp, Difficulty: 0.5,
			})
			if err != nil {
				t.Fatalf("frac.mult.whole KP %d err: %v", kp, err)
			}
			if strings.Contains(p.Question, "%!(") {
				t.Fatalf("frac.mult.whole KP %d format bug: %q", kp, p.Question)
			}
			if k := p.Facts["kind"]; k != "" {
				kindsMul[k]++
			}
			if kp == 2 && !strings.Contains(p.Answer, "/") {
				exactWholes++
			}
			if res := eng.GradeAnswerForQuestion("frac.mult.whole", p.Question, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("frac.mult.whole KP %d self-grade failed: q=%q ans=%q res=%+v", kp, p.Question, p.Answer, res)
			}
		}
	}
	for _, wantKind := range []string{"unit_decomp", "unit_mul", "nonunit_mul", "word_mul"} {
		if kindsMul[wantKind] < 20 {
			t.Fatalf("frac.mult.whole missing balanced kind %q: %+v", wantKind, kindsMul)
		}
	}
	if exactWholes < 5 || exactWholes > 40 {
		t.Fatalf("frac.mult.whole KP 2 exact-whole count out of expected band (5..40): %d", exactWholes)
	}

	// 4. Optional matching unit suffixes accepted on fraction word problems; wrong units & lone $ rejected!
	qMile := `On a trail hike, you walk \(\frac{2}{6}\) mile before lunch and \(\frac{3}{6}\) mile after lunch. How many miles did you walk in all?`
	if res := eng.GradeAnswerForQuestion("frac.add.same", qMile, "5/6", "5/6 mile"); !res.Correct {
		t.Fatalf("frac.add.same must accept matching unit '5/6 mile': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", qMile, "5/6", "5/6 cups"); res.Correct {
		t.Fatalf("frac.add.same must reject mismatched unit '5/6 cups': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", qMile, "5/6", "$5/6"); res.Correct {
		t.Fatalf("frac.add.same must reject lone currency sign '$5/6': %+v", res)
	}
	qTank := `A lantern tank starts \(\frac{5}{6}\) full and burns \(\frac{2}{6}\) of a tank. What fraction of the tank is left?`
	if res := eng.GradeAnswerForQuestion("frac.sub.same", qTank, "1/2", "1/2 of the tank"); !res.Correct {
		t.Fatalf("frac.sub.same must accept matching unit '1/2 of the tank': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", qTank, "1/2", "1/2 of a tank"); !res.Correct {
		t.Fatalf("frac.sub.same must accept matching unit '1/2 of a tank': %+v", res)
	}
	qCup := `Each of 4 ferry lamps holds \(\frac{2}{5}\) cup of oil. How many cups of oil do the lamps hold altogether?`
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", qCup, "8/5", "1 3/5 cups"); !res.Correct {
		t.Fatalf("frac.mult.whole must accept equivalent mixed number with matching unit '1 3/5 cups': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", qCup, "8/5", "$8/5"); res.Correct {
		t.Fatalf("frac.mult.whole must reject lone currency sign '$8/5': %+v", res)
	}

	// 5. Targeted misconception diagnoses on frac.add.same, frac.sub.same and frac.mult.whole (including unit-suffixed misses & equal-numerator subtraction).
	if res := eng.GradeAnswerForQuestion("frac.add.same", `\(\frac{2}{6} + \frac{3}{6} =\) ?`, "5/6", "5/12"); res.Correct || !strings.Contains(res.Diagnosis, "denominator 6") {
		t.Fatalf("frac.add.same must diagnose added denominators (5/12): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", qMile, "5/6", "5/12 miles"); res.Correct || !strings.Contains(res.Diagnosis, "denominator 6") {
		t.Fatalf("frac.add.same must diagnose unit-suffixed miss ('5/12 miles'): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", `Find the missing fraction that completes the decomposition: \(\frac{7}{8} = \frac{3}{8} + \text{?}\)`, "1/2", "10/8"); res.Correct || !strings.Contains(res.Diagnosis, "missing part") {
		t.Fatalf("frac.add.same KP 2 must diagnose added numerators on decomposition: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", `Find the missing fraction in this decomposition: $\frac{8}{10} = \frac{1}{10} + \frac{6}{10} + \text{?}$`, "1/10", "7/10"); res.Correct || !strings.Contains(res.Diagnosis, "known parts add up to 7/10") {
		t.Fatalf("frac.add.same KP 2 3-part decomposition must diagnose sum of known parts (7/10): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.add.same", `You have already walked \(\frac{2}{6}\) mile of a \(\frac{5}{6}\) mile trail hike. How many more miles do you need to reach the end?`, "1/2", "7/6 miles"); res.Correct || !strings.Contains(res.Diagnosis, "reach 5/6") {
		t.Fatalf("frac.add.same KP 3 known-part-first miss must cite target 5/6: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", `\(\frac{5}{6} - \frac{2}{6} =\) ?`, "1/2", "7/6"); res.Correct || !strings.Contains(res.Diagnosis, "7/6 is the sum (5 + 2 = 7)") || strings.Contains(strings.ToLower(res.Diagnosis), "you added") {
		t.Fatalf("frac.sub.same must coach sum-vs-difference without inferred intent: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", `\(\frac{3}{8} - \frac{3}{8} =\) ?`, "0", "6/8"); res.Correct ||
		strings.Contains(res.Diagnosis, "larger") ||
		!strings.Contains(res.Diagnosis, "6/8 is the sum (3 + 3 = 6)") ||
		!strings.Contains(strings.ToLower(res.Diagnosis), "subtract") ||
		!strings.Contains(strings.ToLower(res.Diagnosis), "equal") ||
		strings.Contains(res.Diagnosis, "= 0") {
		t.Fatalf("frac.sub.same equal-numerator miss must contrast sum/subtract without saying larger/smaller or revealing 0: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", `A blue ribbon is \(\frac{5}{6}\) yard long and a red ribbon is \(\frac{2}{6}\) yard long. How many yards longer is the blue ribbon?`, "1/2", "7/6 yards"); res.Correct || !strings.Contains(res.Diagnosis, "7/6 is the sum (5 + 2 = 7)") || strings.Contains(strings.ToLower(res.Diagnosis), "you added") {
		t.Fatalf("frac.sub.same must coach unit-suffixed miss ('7/6 yards') without inferred intent: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", `\(4 \times \frac{2}{5} =\) ?`, "8/5", "8/20"); res.Correct || !strings.Contains(res.Diagnosis, "both top and bottom") {
		t.Fatalf("frac.mult.whole must diagnose multiplying both top and bottom (8/20): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", qCup, "8/5", "8/20 cups"); res.Correct || !strings.Contains(res.Diagnosis, "both top and bottom") {
		t.Fatalf("frac.mult.whole must diagnose unit-suffixed miss ('8/20 cups'): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", `\(4 \times \frac{2}{5} =\) ?`, "8/5", "6/5"); res.Correct || !strings.Contains(res.Diagnosis, "rather than adding") {
		t.Fatalf("frac.mult.whole must diagnose adding whole + numerator (6/5): %+v", res)
	}

	// 5b. Word-blindness & anti-shortcut checks on frac.add.same KP 3 and frac.mult.whole KP 1.
	wbFracRe := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	var wbHits, wbTotal, smallFirstMiss, joinAboveOne int
	for i := 0; i < 1200; i++ {
		p, err := reg.GenerateContext("frac.add.same", generator.GeneratorContext{Seed: int64(97000 + i), KPOrdinal: 3, Grade4: true, Difficulty: 0.45})
		if err != nil {
			t.Fatal(err)
		}
		frMatches := wbFracRe.FindAllStringSubmatch(p.Question, -1)
		if len(frMatches) != 2 {
			t.Fatalf("frac.add.same KP 3 expected 2 fractions: %q", p.Question)
		}
		x, _ := strconv.Atoi(frMatches[0][1])
		d, _ := strconv.Atoi(frMatches[0][2])
		y, _ := strconv.Atoi(frMatches[1][1])
		if p.Facts["kind"] == "word_missing" && x < y {
			smallFirstMiss++
		}
		if p.Facts["kind"] == "word_join" && x+y > d {
			joinAboveOne++
		}
		// Seat 3's word-blind heuristic: if x <= y -> add; else if x+y > d -> sub; else -> add.
		predKind := "word_join"
		if x > y && x+y > d {
			predKind = "word_missing"
		}
		if predKind == p.Facts["kind"] {
			wbHits++
		}
		wbTotal++
	}
	if smallFirstMiss < 180 {
		t.Fatalf("frac.add.same KP 3 word_missing must randomize known-part-first (~50%%), got %d", smallFirstMiss)
	}
	if joinAboveOne < 150 {
		t.Fatalf("frac.add.same KP 3 word_join must include sums > 1 whole to overlap missing-part range, got %d", joinAboveOne)
	}
	if float64(wbHits)/float64(wbTotal) > 0.62 {
		t.Fatalf("frac.add.same KP 3 word-blind accuracy too high: %.1f%% (%d/%d)", 100*float64(wbHits)/float64(wbTotal), wbHits, wbTotal)
	}
	var orientLHS, orientSwap, orientRHS int
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("frac.mult.whole", generator.GeneratorContext{Seed: int64(98500 + i), KPOrdinal: 1, Grade4: true, Difficulty: 0.4})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] == "unit_decomp" {
			if !strings.Contains(p.Question, `\text{?}`) {
				t.Fatalf("frac.mult.whole KP 1 must use \\text{?} for clean KaTeX spacing: %q", p.Question)
			}
			switch {
			case strings.Contains(p.Question, `= \text{?} \times`):
				orientLHS++
			case strings.Contains(p.Question, `\times \text{?}`):
				orientSwap++
			case strings.Contains(p.Question, `\text{?} \times`):
				orientRHS++
			}
		}
	}
	if orientLHS < 25 || orientSwap < 25 || orientRHS < 25 {
		t.Fatalf("frac.mult.whole KP 1 unit_decomp must balance all 3 orientations, got lhs=%d swap=%d rhs=%d", orientLHS, orientSwap, orientRHS)
	}

	// 6. Flag-off parity: frac.mult.whole, frac.add.same and frac.sub.same keep original direct equations when Grade4=false.
	_, regOff := newGrade4TestEngine(t, false)
	for _, cid := range []string{"frac.add.same", "frac.sub.same", "frac.mult.whole"} {
		pOff, err := regOff.GenerateContext(cid, generator.GeneratorContext{Seed: 42, Grade4: false, KPOrdinal: 2, Difficulty: 0.4})
		if err != nil {
			t.Fatalf("flag-off %s err: %v", cid, err)
		}
		if strings.Contains(pOff.Question, "decomposition") || strings.Contains(pOff.Question, "trail") || strings.Contains(pOff.Question, "ferry") {
			t.Fatalf("flag-off %s leaked Grade 4 prompt: %q", cid, pOff.Question)
		}
	}
}

// TestGrade4PlacementSeededSkipGuard verifies that healthy placement-seeded
// PRACTICING concepts do not pull fluent learners backwards into already-passed
// prerequisites while unmastered Grade 4 frontier work remains, while demoted
// or weak prerequisites immediately return for remediation and flag-off parity holds.
func TestGrade4PlacementSeededSkipGuard(t *testing.T) {
	setup := func(g4 bool) (*engine.Engine, *storage.SQLiteStore) {
		if g4 {
			t.Setenv("MATHUA_GRADE4", "1")
		} else {
			t.Setenv("MATHUA_GRADE4", "0")
		}
		dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
		if err != nil {
			t.Fatal(err)
		}
		_, reg := newGrade4TestEngine(t, g4)
		st, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		return engine.New(st, dag, reg, nil, nil), st
	}

	engOn, repoOn := setup(true)
	checkForwardPlacementRisk(t, engOn, repoOn, true)
	stOn, err := repoOn.CreateStudent("g4-placement-skip-on")
	if err != nil {
		t.Fatal(err)
	}
	if err := repoOn.SetDiagnosticCompleted(stOn.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	yesterday := now.Add(-24 * time.Hour)
	// 1. Healthy placement-cleared row (Attempts==0, PRACTICING, WeaknessScore<0.2) is skipped despite having highest priority (yesterday).
	for _, cp := range []*storage.ConceptProgress{
		{StudentID: stOn.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &yesterday},
		{StudentID: stOn.ID, ConceptID: "arith.add.double", Status: "PRACTICING", PlacementSeeded: false, Streak: 2, Attempts: 2, SM2EFactor: 2.5, LastAttempted: &now},
	} {
		if err := repoOn.UpsertProgress(cp); err != nil {
			t.Fatal(err)
		}
	}
	rec, err := engOn.RecommendNext(stOn.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Primary == nil || rec.Primary.ConceptID == "arith.add.single" {
		t.Fatalf("Grade 4 must not pull fluent learner back into healthy placement-cleared arith.add.single, got %+v", rec.Primary)
	}
	// 2. Negative check: PlacementSeeded with Attempts > 0 (e.g. failed diagnostic then partially practiced) MUST NOT be skipped.
	if err := repoOn.UpsertProgress(&storage.ConceptProgress{
		StudentID: stOn.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: false, WeaknessScore: 0.12, Streak: 3, Attempts: 3, SM2EFactor: 2.5, LastAttempted: &yesterday,
	}); err != nil {
		t.Fatal(err)
	}
	recPracticed, err := engOn.RecommendNext(stOn.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recPracticed.Primary == nil || recPracticed.Primary.ConceptID != "arith.add.single" {
		t.Fatalf("PlacementSeeded concept with Attempts > 0 must remain eligible and win primary, got primary=%+v alts=%+v", recPracticed.Primary, recPracticed.Alternatives)
	}
	// 3. Negative check: WeaknessScore >= 0.2 on Attempts==0 MUST NOT be skipped.
	if err := repoOn.UpsertProgress(&storage.ConceptProgress{
		StudentID: stOn.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, WeaknessScore: 0.35, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &yesterday,
	}); err != nil {
		t.Fatal(err)
	}
	recWeak, err := engOn.RecommendNext(stOn.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recWeak.Primary == nil || recWeak.Primary.ConceptID != "arith.add.single" {
		t.Fatalf("weak placement-seeded concept (weakness>=0.2) must remain eligible, got %+v", recWeak.Primary)
	}
	// 4. Negative check: Status=LEARNING (demoted prerequisite) MUST trigger immediate remediation.
	if err := repoOn.UpsertProgress(&storage.ConceptProgress{
		StudentID: stOn.ID, ConceptID: "arith.add.single", Status: "LEARNING", PlacementSeeded: true, IsProvisional: true, WeaknessScore: 0.6, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &yesterday,
	}); err != nil {
		t.Fatal(err)
	}
	recDemoted, err := engOn.RecommendNext(stOn.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recDemoted.Primary == nil || recDemoted.Primary.ConceptID != "arith.add.single" {
		t.Fatalf("demoted placement-seeded prerequisite must immediately trigger remediation, got %+v", recDemoted.Primary)
	}
	// 5. Negative check: Remedial queue membership overrides placementSkip even at Attempts==0, PRACTICING, weakness 0.
	if err := repoOn.UpsertProgress(&storage.ConceptProgress{
		StudentID: stOn.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, WeaknessScore: 0.0, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &yesterday,
	}); err != nil {
		t.Fatal(err)
	}
	if err := repoOn.EnqueueRemedial(stOn.ID, "arith.add.single"); err != nil {
		t.Fatal(err)
	}
	recRem, err := engOn.RecommendNext(stOn.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recRem.Primary == nil || recRem.Primary.ConceptID != "arith.add.single" {
		t.Fatalf("remedial-queued placement concept must remain eligible, got %+v", recRem.Primary)
	}

	// 6. Flag-off parity: identical state with MATHUA_GRADE4=0 preserves upstream behavior without Grade 4 placementSkip.
	engOff, repoOff := setup(false)
	checkForwardPlacementRisk(t, engOff, repoOff, false)
	stOff, err := repoOff.CreateStudent("g4-placement-skip-off")
	if err != nil {
		t.Fatal(err)
	}
	if err := repoOff.SetDiagnosticCompleted(stOff.ID); err != nil {
		t.Fatal(err)
	}
	for _, cp := range []*storage.ConceptProgress{
		{StudentID: stOff.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &yesterday},
		{StudentID: stOff.ID, ConceptID: "arith.add.double", Status: "PRACTICING", PlacementSeeded: false, Streak: 2, Attempts: 2, SM2EFactor: 2.5, LastAttempted: &now},
	} {
		if err := repoOff.UpsertProgress(cp); err != nil {
			t.Fatal(err)
		}
	}
	recOff, err := engOff.RecommendNext(stOff.ID, nil)
	if err != nil {
		t.Fatalf("flag-off RecommendNext failed: %v", err)
	}
	if recOff.Primary == nil || recOff.Primary.ConceptID != "arith.add.single" {
		t.Fatalf("flag-off RecommendNext must keep placement-seeded arith.add.single eligible, got primary=%+v alts=%+v", recOff.Primary, recOff.Alternatives)
	}
}

// A struggle one step back in the graph should not by itself bring a directly
// passed topic back into practice. Test each changed relationship against both versions
// of the graph. An unrelated struggle must leave even an inferred row alone.
func checkForwardPlacementRisk(t *testing.T, eng *engine.Engine, repo *storage.SQLiteStore, grade4 bool) {
	t.Helper()
	for _, edge := range []struct {
		from, to  string
		connected bool
	}{
		{"arith.add.carry", "arith.add.triple", true},
		{"arith.place.tens", "arith.place.hundreds", true},
		{"arith.mult.concept", "arith.div.concept", true},
		{"arith.mult.concept", "arith.mult.2_5_10", true},
		{"arith.add.single", "arith.place.tens", true},
		{"arith.place.hundreds", "arith.dec.intro", true},
		{"arith.add.single", "arith.mult.concept", grade4},
		{"frac.basics.parts", "arith.dec.intro", grade4},
		{"arith.div.basic", "arith.dec.intro", !grade4},
		{"arith.add.double", "arith.place.tens", !grade4},
		{"arith.add.double", "arith.place.hundreds", !grade4},
		{"arith.add.carry", "arith.mult.concept", !grade4},
		{"arith.add.triple", "arith.mult.concept", !grade4},
		{"arith.add.triple", "arith.mult.2_5_10", !grade4},
		{"arith.add.triple", "arith.div.concept", !grade4},
	} {
		for _, kind := range []string{"direct", "inferred", "attempted", "unplaced", "weak"} {
			t.Run(fmt.Sprintf("forward/%t/%s/%s/%s", grade4, edge.to, kind, edge.from), func(t *testing.T) {
				st, err := repo.CreateStudent(edge.from + "-" + edge.to + "-" + kind)
				if err != nil {
					t.Fatal(err)
				}
				due := time.Now().UTC().Truncate(time.Second).Add(24 * time.Hour)
				source := &storage.ConceptProgress{StudentID: st.ID, ConceptID: edge.from, Status: "LEARNING", Attempts: 2, WeaknessScore: 0.8}
				dest := &storage.ConceptProgress{StudentID: st.ID, ConceptID: edge.to, Status: "PRACTICING", PlacementSeeded: kind != "unplaced",
					IsProvisional: kind == "inferred", WeaknessScore: 0.10, NextReviewDue: &due}
				if kind == "attempted" {
					dest.Attempts = 1
				}
				if kind == "weak" {
					dest.WeaknessScore = 0.20
				}
				if err := repo.UpsertProgressBatch([]*storage.ConceptProgress{source, dest}); err != nil {
					t.Fatal(err)
				}
				eng.PropagateWeakness(st.ID)
				rows, err := repo.GetAllProgress(st.ID)
				if err != nil {
					t.Fatal(err)
				}
				got := rows[dest.ConceptID]
				if got == nil || got.Status != dest.Status || got.Attempts != dest.Attempts || got.PlacementSeeded != dest.PlacementSeeded ||
					got.IsProvisional != dest.IsProvisional || got.NextReviewDue == nil || !got.NextReviewDue.Equal(due) || got.MasteredAt != nil {
					t.Fatalf("evidence or independent check changed: %+v", got)
				}
				want := dest.WeaknessScore
				if edge.connected && !(grade4 && kind == "direct") {
					want = 0.24 // 0.8 x 0.3 from the real prerequisite.
				}
				if got.WeaknessScore != want || rows[edge.from] == nil || rows[edge.from].WeaknessScore != 0.8 {
					t.Errorf("%s -> %s: weakness %.3f, want %.3f with source still 0.8", edge.from, edge.to, got.WeaknessScore, want)
				}
			})
		}
	}
}

// TestGrade4ApplyGoalResultsConflictingProbes verifies that conflicting diagnostic
// evidence on one concept (e.g. a miss on 83 x 8 followed by a fast pass on 20 x 3)
// cannot overwrite the miss to low-weakness PRACTICING in Grade 4 mode, while all-fast
// passes remain placement-cleared and flag-off preserves upstream behavior.
func TestGrade4ApplyGoalResultsConflictingProbes(t *testing.T) {
	runCase := func(g4 bool, attempts []diagnostic.Attempt) (*storage.ConceptProgress, *engine.Engine, *storage.SQLiteStore, string) {
		if g4 {
			t.Setenv("MATHUA_GRADE4", "1")
		} else {
			t.Setenv("MATHUA_GRADE4", "0")
		}
		dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
		if err != nil {
			t.Fatal(err)
		}
		_, reg := newGrade4TestEngine(t, g4)
		st, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		eng := engine.New(st, dag, reg, nil, nil)
		stu, err := st.CreateStudent("g4-diag-conflict")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.SetDiagnosticCompleted(stu.ID); err != nil {
			t.Fatal(err)
		}
		sess := &diagnostic.Session{Attempts: attempts}
		if err := eng.ApplyGoalResults(stu.ID, sess); err != nil {
			t.Fatalf("ApplyGoalResults: %v", err)
		}
		prog, err := st.GetProgress(stu.ID, "arith.mult.double")
		if err != nil {
			t.Fatal(err)
		}
		return prog, eng, st, stu.ID
	}

	// 1. Exact QA blocker: miss (83 x 8 -> 643) then fast pass (20 x 3 -> 60).
	missThenPass := []diagnostic.Attempt{
		{ConceptID: "arith.mult.double", Correct: false, Fast: false},
		{ConceptID: "arith.mult.double", Correct: true, Fast: true},
	}
	p1, eng1, _, sid1 := runCase(true, missThenPass)
	if p1 == nil || p1.Status != "LEARNING" || p1.WeaknessScore < 0.2 {
		t.Fatalf("miss-then-fast-pass must land in LEARNING with weakness>=0.2, got %+v", p1)
	}
	// ApplyDiagnosticReport must not promote a weakness>=0.2 row back to PRACTICING.
	if err := eng1.ApplyDiagnosticReport(sid1, &diagnostic.DiagnosticReport{
		ConditionallyCompleted: []string{"arith.mult.double"},
	}); err != nil {
		t.Fatal(err)
	}
	p1After, err := eng1.GetProgress(sid1)
	if err != nil {
		t.Fatal(err)
	}
	if row := p1After["arith.mult.double"]; row == nil || row.Status != "LEARNING" || row.WeaknessScore < 0.2 {
		t.Fatalf("ApplyDiagnosticReport must not promote weakness>=0.2 to PRACTICING, got %+v", row)
	}

	// 2. Reverse order: fast pass then miss must match identical LEARNING / 0.35 state.
	passThenMiss := []diagnostic.Attempt{
		{ConceptID: "arith.mult.double", Correct: true, Fast: true},
		{ConceptID: "arith.mult.double", Correct: false, Fast: false},
	}
	p2, _, _, _ := runCase(true, passThenMiss)
	if p2 == nil || p2.Status != "LEARNING" || p2.WeaknessScore < 0.2 {
		t.Fatalf("fast-pass-then-miss must land in LEARNING with weakness>=0.2, got %+v", p2)
	}

	// 3. Fluent control: 2/2 fast passes stay PRACTICING / 0.1 so placementSkip works.
	allFast := []diagnostic.Attempt{
		{ConceptID: "arith.mult.double", Correct: true, Fast: true},
		{ConceptID: "arith.mult.double", Correct: true, Fast: true},
	}
	p3, _, _, _ := runCase(true, allFast)
	if p3 == nil || p3.Status != "PRACTICING" || p3.WeaknessScore >= 0.2 {
		t.Fatalf("all-fast passes must stay PRACTICING / <0.2, got %+v", p3)
	}

	// 4. All-miss control stays UNSEEN / 0.8.
	allMiss := []diagnostic.Attempt{
		{ConceptID: "arith.mult.double", Correct: false, Fast: false},
		{ConceptID: "arith.mult.double", Correct: false, Fast: false},
	}
	p4, _, _, _ := runCase(true, allMiss)
	if p4 == nil || p4.Status != "UNSEEN" || p4.WeaknessScore < 0.8 {
		t.Fatalf("all-miss probes must stay UNSEEN / 0.8, got %+v", p4)
	}

	// 5. Flag-off parity: MATHUA_GRADE4=0 preserves upstream last-attempt behavior.
	pOff, _, _, _ := runCase(false, missThenPass)
	if pOff == nil || pOff.Status != "PRACTICING" || pOff.WeaknessScore >= 0.2 {
		t.Fatalf("flag-off ApplyGoalResults must preserve upstream behavior, got %+v", pOff)
	}
}

func TestGrade4Sprint1FeedbackPartialProductsFractionsAndMoney(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	_, regOff := newGrade4TestEngine(t, false)

	// 1. arith.mult.double: real partial-product steps, tens-only for multiples of 10,
	//    and targeted misconception diagnosis for 64 x 8.
	sawNonZeroOnes, sawMultipleOf10 := false, false
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("arith.mult.double", generator.GeneratorContext{Difficulty: 0.4, Seed: int64(9100 + i)})
		if err != nil {
			t.Fatalf("arith.mult.double gen %d: %v", i, err)
		}
		if strings.Contains(p.Explanation, "Split ") && !strings.Contains(p.Explanation, "=") {
			t.Fatalf("arith.mult.double still served hollow explanation: %q", p.Explanation)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		if a%10 == 0 {
			sawMultipleOf10 = true
			if strings.Contains(strings.ToLower(p.Explanation), "tens and ones") {
				t.Fatalf("multiple-of-10 explanation falsely said tens and ones: a=%d b=%d %q", a, b, p.Explanation)
			}
		} else {
			sawNonZeroOnes = true
			tensProd := strconv.Itoa((a / 10 * 10) * b)
			onesProd := strconv.Itoa((a % 10) * b)
			if !strings.Contains(p.Explanation, tensProd) || !strings.Contains(p.Explanation, onesProd) {
				t.Fatalf("arith.mult.double missing partial products %s and %s: %q", tensProd, onesProd, p.Explanation)
			}
		}
	}
	if !sawNonZeroOnes || !sawMultipleOf10 {
		t.Fatalf("expected both non-zero ones (%v) and multiples of 10 (%v)", sawNonZeroOnes, sawMultipleOf10)
	}
	for _, tc := range []struct {
		ans  string
		want string
	}{
		{"484", "instead of multiplying 4 x 8 = 32"},
		{"480", "only the tens part"},
		{"32", "only the ones part"},
		{"80", "The left 6 in 64 means 6 tens (60). The right 4 means 4 ones."},
	} {
		res := eng.GradeAnswerForQuestion("arith.mult.double", `\(64 \times 8 = ?\)`, "512", tc.ans)
		if res.Correct || !strings.Contains(res.Diagnosis, tc.want) {
			t.Fatalf("arith.mult.double diagnosis for %s: got %q, want %q", tc.ans, res.Diagnosis, tc.want)
		}
	}
	// Tens-trade diagnosis must NOT fire when onesProd < 10 (21 x 3), and MUST catch dropped 8-ten trade (29 x 9 -> 181).
	if res := eng.GradeAnswerForQuestion("arith.mult.double", `\(21 \times 3 = ?\)`, "63", "53"); res.Correct || strings.Contains(res.Diagnosis, "tens trade") {
		t.Fatalf("21 x 3 (no tens trade) falsely claimed tens trade: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.double", `\(29 \times 9 = ?\)`, "261", "181"); res.Correct || !strings.Contains(res.Diagnosis, "tens came from multiplying the ones") || !strings.Contains(res.Diagnosis, "180 + 81") || strings.Contains(res.Diagnosis, "261") {
		t.Fatalf("29 x 9 needs the tens from the ones product without the final sum: %+v", res)
	}

	// 2. arith.sub.borrow: Grade 4 uses trade vocabulary (zero "lending"/"borrowing"); flag-off preserved.
	for i := 0; i < 20; i++ {
		p, err := reg.GenerateContext("arith.sub.borrow", generator.GeneratorContext{Difficulty: 0.4, Seed: int64(9200 + i)})
		if err != nil {
			t.Fatalf("arith.sub.borrow gen %d: %v", i, err)
		}
		low := strings.ToLower(p.Explanation)
		if strings.Contains(low, "lending") || strings.Contains(low, "borrow") || !strings.Contains(low, "trade 1 ten") {
			t.Fatalf("arith.sub.borrow Grade 4 vocabulary mismatch: %q", p.Explanation)
		}
	}
	pSubOff, err := regOff.GenerateContext("arith.sub.borrow", generator.GeneratorContext{Difficulty: 0.4, Seed: 9200})
	if err != nil || !strings.Contains(strings.ToLower(pSubOff.Explanation), "borrow") {
		t.Fatalf("flag-off arith.sub.borrow changed unexpectedly: %v %+v", err, pSubOff)
	}

	// 3. arith.money.change: $2.15 and 2.15 surface coaching directly in Diagnosis (not Feedback alone).
	qMoney := `An item costs \$17.85 and is paid for with a \$20.00 bill. What is the change in total cents? (enter a whole number of cents)`
	for _, ans := range []string{"$2.15", "2.15", `\$2.15`} {
		res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "215", ans)
		if res.Correct || !strings.Contains(res.Diagnosis, "right change in dollars") || !strings.Contains(res.Diagnosis, "total cents") {
			t.Fatalf("arith.money.change diagnosis for %q missing dollar-to-cents note: %+v", ans, res)
		}
	}

	// 4. Grade 4 fractions lead with unsimplified denominator form while still accepting simplified equivalents.
	for _, cid := range []string{"frac.add.same", "frac.sub.same", "frac.mult.whole", "frac.mixed.add", "frac.mixed.sub"} {
		for i := 0; i < 25; i++ {
			p, err := reg.GenerateContext(cid, generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9300 + i)})
			if err != nil {
				t.Fatalf("%s gen %d: %v", cid, i, err)
			}
			low := strings.ToLower(p.Explanation)
			if strings.Contains(low, "simplified:") || strings.Contains(low, "to simplify") {
				t.Fatalf("%s Grade 4 explanation still forces simplification: %q", cid, p.Explanation)
			}
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", `\(8 \times \frac{1}{10} =\) ?`, "8/10", "4/5"); !res.Correct {
		t.Fatalf("frac.mult.whole must still accept equivalent simplified 4/5 for 8/10: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", `Subtract the mixed numbers \(5 \frac{5}{10} - 3 \frac{1}{10}\).`, "2 4/10", "2 2/5"); !res.Correct {
		t.Fatalf("frac.mixed.sub must still accept equivalent simplified 2 2/5 for 2 4/10: %+v", res)
	}
}

func TestGrade4Sprint2DecimalConceptualDepth(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	_, regOff := newGrade4TestEngine(t, false)

	// Verify all 6 Grade 4 4.NF.6 representations appear across KP 1, KP 2 and mixed KP 0.
	seenKinds := map[string]bool{}
	sawSubOne, sawZeroTenths := false, false
	for _, kp := range []int{1, 2, 0} {
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9400 + kp*100 + i), KPOrdinal: kp})
			if err != nil {
				t.Fatalf("arith.dec.intro kp=%d i=%d: %v", kp, i, err)
			}
			seenKinds[p.Facts["kind"]] = true
			if strings.Contains(p.Question, "0.") || strings.HasPrefix(p.Answer, "0.") {
				sawSubOne = true
			}
			if strings.Contains(p.Question, "0.0") || strings.Contains(p.Answer, "0.0") {
				sawZeroTenths = true
			}
		}
	}
	for _, wantKind := range []string{"dec_to_frac", "frac_to_dec", "mixed_to_dec", "dec_to_mixed", "number_line_tenths", "number_line_hundredths", "equiv_hundredths", "equiv_tenths"} {
		if !seenKinds[wantKind] {
			t.Fatalf("arith.dec.intro missing 4.NF.6 representation kind %q (seen=%v)", wantKind, seenKinds)
		}
	}
	if !sawSubOne || !sawZeroTenths {
		t.Fatalf("arith.dec.intro must sample <1 decimals (%v) and 0.0x hundredths (%v)", sawSubOne, sawZeroTenths)
	}

	// Bidirectional grading + misconception diagnosis.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.07 as a fraction.", "7/100", "7/100"); !res.Correct {
		t.Fatalf("expected 7/100 accepted: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.07 as a fraction.", "7/100", "0.07"); res.Correct {
		t.Fatalf("expected decimal echo 0.07 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.07 as a fraction.", "7/100", "7/10"); res.Correct || !strings.Contains(res.Diagnosis, "denominator is 100") {
		t.Fatalf("expected 7/10 for 0.07 diagnosed: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{7}{100}\) as a decimal.`, "0.07", ".07"); !res.Correct {
		t.Fatalf("expected .07 accepted as 0.07: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{7}{100}\) as a decimal.`, "0.07", "7/100"); res.Correct {
		t.Fatalf("expected fraction echo 7/100 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{7}{100}\) as a decimal.`, "0.07", "0.7"); res.Correct || strings.Contains(res.Diagnosis, "Put a 0") || !strings.Contains(res.Diagnosis, "0.7 has 7 tenths (70 hundredths), not 7 hundredths") || !strings.Contains(res.Diagnosis, "tenths place") {
		t.Fatalf("expected 0.7 for 0.07 diagnosed without supplying 0: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.6? (enter a number)", "60", "6"); res.Correct || !strings.Contains(res.Diagnosis, "Multiply 6 by 10") || strings.Contains(res.Diagnosis, "60 hundredths") {
		t.Fatalf("expected 6 for 60 hundredths diagnosed without leaking 60: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.6? (enter a number)", "60", "60 hundredths"); !res.Correct {
		t.Fatalf("expected '60 hundredths' accepted: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.6? (enter a number)", "60", "60 tenths"); res.Correct {
		t.Fatalf("mismatched unit '60 tenths' must be rejected for hundredths question: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many tenths equal 0.60? (enter a number)", "6", "6 hundredths"); res.Correct {
		t.Fatalf("mismatched unit '6 hundredths' must be rejected for tenths question: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many tenths equal 0.60? (enter a number)", "6", "60"); res.Correct || !strings.Contains(res.Diagnosis, "Divide 60 by 10") || strings.Contains(res.Diagnosis, "6 tenths") {
		t.Fatalf("expected 60 for 6 tenths diagnosed without leaking 6: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 2.07 as a mixed number.", "2 7/100", "2 7/10"); res.Correct || !strings.Contains(res.Diagnosis, "denominator is 100, not 10") || strings.Contains(res.Diagnosis, "7/100") {
		t.Fatalf("expected 2 7/10 for 2.07 diagnosed without leaking 7/100: %+v", res)
	}

	// Flag-off parity preserved.
	pOff, err := regOff.GenerateContext("arith.dec.intro", generator.GeneratorContext{Difficulty: 0.5, Seed: 9400})
	if err != nil || !strings.Contains(pOff.Question, "as a mixed number.") {
		t.Fatalf("flag-off arith.dec.intro changed unexpectedly: %v %+v", err, pOff)
	}
}

func TestGrade4Sprint3DiagnosticPrecisionAndDifficultyRamping(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	_, regOff := newGrade4TestEngine(t, false)

	// 1. frac.ops.benchmark: single-fraction 3-choice benchmark (<, =, >), zero "How many of these",
	//    zero "comparisons are correct", exact doubling diagnosis, symbol shorthand accepted.
	seenBench := map[string]bool{}
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("frac.ops.benchmark", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9500 + i)})
		if err != nil {
			t.Fatalf("frac.ops.benchmark %d: %v", i, err)
		}
		if strings.Contains(p.Question, "How many of these") || strings.Contains(p.Explanation, "comparisons are correct") {
			t.Fatalf("frac.ops.benchmark still used count-the-list format: %q | %q", p.Question, p.Explanation)
		}
		if len(generator.ChoiceOptions(p.Question)) != 3 {
			t.Fatalf("frac.ops.benchmark expected 3 choices, got %q", p.Question)
		}
		seenBench[p.Answer] = true
	}
	if !seenBench["Less than 1/2 (<)"] || !seenBench["Equal to 1/2 (=)"] || !seenBench["Greater than 1/2 (>)"] {
		t.Fatalf("frac.ops.benchmark missing outcome class: %v", seenBench)
	}
	qBench := "Compare \\(\\frac{3}{8}\\) to \\(\\frac{1}{2}\\).\n\nA) Less than 1/2 (<)\n\nB) Equal to 1/2 (=)\n\nC) Greater than 1/2 (>)"
	if res := eng.GradeAnswerForQuestion("frac.ops.benchmark", qBench, "Less than 1/2 (<)", "<"); !res.Correct {
		t.Fatalf("frac.ops.benchmark must accept symbol shorthand '<': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.ops.benchmark", qBench, "Less than 1/2 (<)", "C"); res.Correct || !strings.Contains(res.Diagnosis, "2 x 3 = 6") {
		t.Fatalf("frac.ops.benchmark must diagnose doubling numerator on miss: %+v", res)
	}
	// Flag-off benchmark preserved.
	pBenchOff, err := regOff.GenerateContext("frac.ops.benchmark", generator.GeneratorContext{Difficulty: 0.5, Seed: 9500})
	if err != nil || !strings.Contains(pBenchOff.Question, "How many of these fractions") {
		t.Fatalf("flag-off frac.ops.benchmark changed unexpectedly: %v %+v", err, pBenchOff)
	}

	// 2. arith.mult.double difficulty progression: easy has 0 ones-to-tens trades; hard has larger carries.
	for i := 0; i < 40; i++ {
		pe, err := reg.GenerateContext("arith.mult.double", generator.GeneratorContext{Difficulty: 0.1, Seed: int64(9600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(pe.Facts["a"])
		b, _ := strconv.Atoi(pe.Facts["b"])
		if (a%10)*b >= 10 || a >= 50 || b > 4 {
			t.Fatalf("easy arith.mult.double should stay no-trade small factors, got %d x %d", a, b)
		}
		ph, err := reg.GenerateContext("arith.mult.double", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(9700 + i)})
		if err != nil {
			t.Fatal(err)
		}
		ah, _ := strconv.Atoi(ph.Facts["a"])
		bh, _ := strconv.Atoi(ph.Facts["b"])
		if ah < 46 || bh < 6 || (ah%10)*bh < 10 {
			t.Fatalf("hard arith.mult.double should use larger carry factors, got %d x %d", ah, bh)
		}
	}

	// 3. arith.add.four_digit difficulty progression: easy = 0 trades < 10000; medium = 1-2 trades < 10000; hard includes >= 10000.
	countTrades := func(x, y int) int {
		c1 := (x%10 + y%10) / 10
		c2 := ((x/10)%10 + (y/10)%10 + c1) / 10
		c3 := ((x/100)%10 + (y/100)%10 + c2) / 10
		return c1 + c2 + c3
	}
	sawCrossTenThousand := false
	for i := 0; i < 40; i++ {
		pe, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.1, Seed: int64(9800 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		ae, _ := strconv.Atoi(pe.Facts["a"])
		be, _ := strconv.Atoi(pe.Facts["b"])
		if countTrades(ae, be) != 0 || ae+be >= 10000 {
			t.Fatalf("easy arith.add.four_digit must have 0 trades and sum < 10000, got %d + %d", ae, be)
		}

		pm, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9850 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		am, _ := strconv.Atoi(pm.Facts["a"])
		bm, _ := strconv.Atoi(pm.Facts["b"])
		trm := countTrades(am, bm)
		if (trm != 1 && trm != 2) || am+bm >= 10000 {
			t.Fatalf("medium arith.add.four_digit must have 1-2 trades and sum < 10000, got %d + %d (trades=%d)", am, bm, trm)
		}

		ph, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(9900 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		ah, _ := strconv.Atoi(ph.Facts["a"])
		bh, _ := strconv.Atoi(ph.Facts["b"])
		if countTrades(ah, bh) < 2 {
			t.Fatalf("hard arith.add.four_digit must have >= 2 trades, got %d + %d", ah, bh)
		}
		if ah+bh >= 10000 {
			sawCrossTenThousand = true
		}
	}
	if !sawCrossTenThousand {
		t.Fatalf("hard arith.add.four_digit never crossed into ten-thousands")
	}
}

func TestGrade4Sprint4GradeLevelAccessibilityAndAuthoringPolish(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. Enrichment classification: arith.order_ops.basic and arith.factor.divisibility
	//    stay approved in the 74-concept catalog yet are enrichment, not core Grade 4.
	for _, cid := range []string{"arith.order_ops.basic", "arith.factor.divisibility"} {
		if !concepts.IsGrade4Approved(cid) || !concepts.IsGrade4Enrichment(cid) || concepts.IsGrade4Core(cid) {
			t.Fatalf("%s expected approved+enrichment+non-core: approved=%v enrich=%v core=%v",
				cid, concepts.IsGrade4Approved(cid), concepts.IsGrade4Enrichment(cid), concepts.IsGrade4Core(cid))
		}
	}

	// 2. geo.triangle.types conceptual properties use Grade 4 geometric reasoning (no 180-degree sum).
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("geo.triangle.types", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9920 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "180") || strings.Contains(p.Answer, "180") {
			t.Fatalf("geo.triangle.types still relied on 180-degree sum: ans=%q expl=%q", p.Answer, p.Explanation)
		}
	}
	resTri := eng.GradeAnswerForQuestion("geo.triangle.types",
		"Can a triangle ever have two obtuse angles (both greater than 90 degrees)?\n\nA) No, two obtuse corners make sides tilt outward and never meet\n\nB) Yes, two obtuse corners can meet at one sharp corner\n\nC) No, a triangle can never contain even one obtuse corner\n\nD) Yes, any scalene triangle can have two obtuse corners",
		"No, two obtuse corners make sides tilt outward and never meet", "B")
	if resTri.Correct || strings.Contains(resTri.Diagnosis, "180") {
		t.Fatalf("geo.triangle.types diagnosis must not rely on 180-degree theorem: %+v", resTri)
	}

	// 3. arith.place.millions formats 7-digit numbers with commas across all KPs.
	for kp := 1; kp <= 3; kp++ {
		p, err := reg.GenerateContext("arith.place.millions", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9950 + kp), KPOrdinal: kp})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.Question, ",") {
			t.Fatalf("arith.place.millions kp=%d missing thousands commas: %q", kp, p.Question)
		}
	}

	// 4. arith.time.elapsed KP 2 has no "from 60" or double-period "p.m.." / "a.m..".
	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("arith.time.elapsed", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9960 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "from 60") || strings.Contains(p.Explanation, "p.m..") || strings.Contains(p.Explanation, "a.m..") {
			t.Fatalf("arith.time.elapsed KP 2 typo persisted: %q", p.Explanation)
		}
	}

	// 5. arith.div.partial_quotients never lets intermediate leftover equal final quotient.
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("arith.div.partial_quotients", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(9970 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "leaving "+p.Answer+".") {
			t.Fatalf("arith.div.partial_quotients leaked leftover == quotient coincidence: %q (ans=%q)", p.Question, p.Answer)
		}
	}

	// 6. frac.basics.concept uses singular "1 of them is filled", and mixed-number stems stay concise.
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("frac.basics.concept", generator.GeneratorContext{Difficulty: 0.3, Seed: int64(9980 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "and 1 of them are filled") || (strings.HasPrefix(p.Explanation, "1 out of") && strings.Contains(p.Explanation, "are filled")) {
			t.Fatalf("frac.basics.concept singular grammar error: %q | %q", p.Question, p.Explanation)
		}
	}
	for _, cid := range []string{"frac.mixed.add", "frac.mixed.sub"} {
		p, err := reg.GenerateContext(cid, generator.GeneratorContext{Difficulty: 0.5, Seed: 9990, KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "Write an exact whole") {
			t.Fatalf("%s stem still repeats the 22-word format rule: %q", cid, p.Question)
		}
	}
}

func TestGrade4Sprint5StandardsReconciliation(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. 4.NBT.1: arith.place.thousands KP 2 covers 10x/100x/1000x ratios and 10x values.
	seenRatios := map[string]bool{}
	seenTenVal := false
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("arith.place.thousands", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(51000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] == "pv_ten_times_val" {
			seenTenVal = true
		} else {
			seenRatios[p.Answer] = true
		}
		if res := eng.GradeAnswerForQuestion("arith.place.thousands", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("place.thousands KP 2 key failed: %q -> %q (%+v)", p.Question, p.Answer, res)
		}
	}
	if !seenRatios["10"] || !seenRatios["100"] || !seenTenVal {
		t.Fatalf("4.NBT.1 missing variety: ratios=%v tenVal=%v", seenRatios, seenTenVal)
	}

	// 2. 4.NBT.2: arith.place.expanded KP 3 writes 4-6 digit words to standard form, accepts commas and diagnoses dropped zeros.
	sawZero := false
	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(52000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p.Question, "Write this number in standard form using digits:") {
			t.Fatalf("place.expanded KP 3 unexpected stem: %q", p.Question)
		}
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("place.expanded KP 3 rejected key %q: %+v", p.Answer, res)
		}
		if strings.Contains(p.Answer, "0") {
			sawZero = true
			noZero := strings.ReplaceAll(p.Answer, "0", "")
			if res := eng.GradeAnswerForQuestion("arith.place.expanded", p.Question, p.Answer, noZero); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "0") {
				t.Fatalf("place.expanded KP 3 missed dropped-zero diagnosis on %q -> %q: %+v", p.Answer, noZero, res)
			}
		}
	}
	if !sawZero {
		t.Fatalf("place.expanded KP 3 never sampled interior placeholder zero")
	}
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", "Write this number in standard form using digits: forty-two thousand, three hundred eight. (enter a number)", "42308", "42,308"); !res.Correct {
		t.Fatalf("place.expanded KP 3 must accept grouped comma answer 42,308: %+v", res)
	}

	// 3. 4.NBT.3: arith.round.thousands KP 2 rounds up to 999,999 across all 5 places (10..100,000).
	seenPlaces := map[string]bool{}
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("arith.round.thousands", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(53000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		seenPlaces[p.Facts["to"]] = true
		if res := eng.GradeAnswerForQuestion("arith.round.thousands", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("round.thousands KP 2 rejected key %q: %+v", p.Answer, res)
		}
	}
	for _, place := range []string{"10", "100", "1000", "10000", "100000"} {
		if !seenPlaces[place] {
			t.Fatalf("4.NBT.3 missing target rounding place %s: %v", place, seenPlaces)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.round.thousands", "Round 548,260 to the nearest 10,000. (enter a number)", "550000", "550,000"); !res.Correct {
		t.Fatalf("round.thousands KP 2 must accept grouped comma answer 550,000: %+v", res)
	}

	// 4. 4.NBT.4: arith.add.four_digit KP 4 is strictly 5-/6-digit addition (and sampled at KP 0),
	//    while arith.sub.zeros KP 3 is strictly 5-/6-digit subtraction across zeros (and sampled at KP 0).
	sawAddKP0Large := false
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.8, Seed: int64(54000 + i), KPOrdinal: 4})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "add_million" || !strings.Contains(p.Question, " + ") {
			t.Fatalf("add.four_digit KP 4 must stay strictly addition (same-skill retry): %q (%+v)", p.Question, p.Facts)
		}
		if !strings.Contains(p.Explanation, "ones ") || !strings.Contains(p.Explanation, "tens ") {
			t.Fatalf("add.four_digit KP 4 missing column-by-column explanation: %q", p.Explanation)
		}
		if res := eng.GradeAnswerForQuestion("arith.add.four_digit", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("add.four_digit KP 4 rejected key %q: %+v", p.Answer, res)
		}
		p0, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(54200 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if p0.Facts["kind"] == "add_million" {
			sawAddKP0Large = true
		}
	}
	if !sawAddKP0Large {
		t.Fatalf("arith.add.four_digit KP 0 never served 5-/6-digit addition in independent quiz/review")
	}
	sawSubKP0Large := false
	for i := 0; i < 1000; i++ {
		p, err := reg.GenerateContext("arith.sub.zeros", generator.GeneratorContext{Difficulty: 0.8, Seed: int64(54400 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "sub_million" || !strings.Contains(p.Question, " minus ") {
			t.Fatalf("arith.sub.zeros KP 3 must stay strictly subtraction (same-skill retry): %q (%+v)", p.Question, p.Facts)
		}
		if !engine.Grade4IndependentEvidenceQualifies("arith.sub.zeros", p.Question) {
			t.Fatalf("arith.sub.zeros KP 3 drew item without an internal-zero borrow: %q (%+v)", p.Question, p.Facts)
		}
		if i < 60 {
			if !strings.Contains(p.Explanation, "Ones:") || !strings.Contains(p.Explanation, "Trade 1 ") || !strings.Contains(p.Explanation, "−") {
				t.Fatalf("arith.sub.zeros KP 3 missing column-by-column trading explanation: %q", p.Explanation)
			}
			if res := eng.GradeAnswerForQuestion("arith.sub.zeros", p.Question, p.Answer, p.Answer); !res.Correct {
				t.Fatalf("arith.sub.zeros KP 3 rejected key %q: %+v", p.Answer, res)
			}
		}
		p0, err := reg.GenerateContext("arith.sub.zeros", generator.GeneratorContext{Difficulty: 0.8, Seed: int64(56000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if !engine.Grade4IndependentEvidenceQualifies("arith.sub.zeros", p0.Question) {
			t.Fatalf("arith.sub.zeros KP 0 drew item without an internal-zero borrow: %q (%+v)", p0.Question, p0.Facts)
		}
		if p0.Facts["kind"] == "sub_million" {
			sawSubKP0Large = true
		}
	}
	if !sawSubKP0Large {
		t.Fatalf("arith.sub.zeros KP 0 never served 5-/6-digit subtraction in independent quiz/review")
	}
	// Across-zero qualification must reject non-crossing counterexamples (including zero-containing non-crossers)
	// and accept true internal-zero borrows across direct, missing-part and word prompts.
	for _, rejectQ := range []string{
		"What is 71,271 minus 54,128? (enter a number)",
		"What is 661,417 minus 271,803? (enter a number)",
		"What is 205,200 minus 130,530? (enter a number)",
		"500 - 140 = ?",
	} {
		if engine.Grade4IndependentEvidenceQualifies("arith.sub.zeros", rejectQ) {
			t.Fatalf("Grade4IndependentEvidenceQualifies(arith.sub.zeros) must reject non-crossing %q", rejectQ)
		}
	}
	for _, acceptQ := range []string{
		"What is 208,600 minus 169,258? (enter a number)",
		"What is 502,400 minus 168,736? (enter a number)",
		"What is 4,005 minus 1,638? (enter a number)",
		"4,005 minus a number equals 2,367. What is the number? (enter a number)",
		"A fundraiser has a goal of 4,005 dollars and has raised 1,638 dollars. How many dollars are still needed? (enter a number)",
	} {
		if !engine.Grade4IndependentEvidenceQualifies("arith.sub.zeros", acceptQ) {
			t.Fatalf("Grade4IndependentEvidenceQualifies(arith.sub.zeros) must accept crossing %q", acceptQ)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", "What is 245,680 + 138,475? (enter a number)", "384155", "384,155"); !res.Correct {
		t.Fatalf("add.four_digit KP 4 must accept grouped comma answer 384,155: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 208,600 minus 169,258? (enter a number)", "39342", "39,342"); !res.Correct {
		t.Fatalf("sub.zeros KP 3 must accept grouped comma answer 39,342: %+v", res)
	}
	// Exact QA Return 2 counterexample: 208,600 - 169,258 with 39,352 must explain the tens zero-trade error.
	resSubMiss := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 208,600 minus 169,258? (enter a number)", "39342", "39,352")
	if resSubMiss.Correct || !strings.Contains(resSubMiss.Diagnosis, "tens column") || !strings.Contains(resSubMiss.Diagnosis, "9 tens") || !strings.Contains(resSubMiss.Diagnosis, "9 - 5 = 4") {
		t.Fatalf("sub.zeros KP 3 missed exact tens zero-trade diagnosis for 208,600 - 169,258 -> 39,352: %+v", resSubMiss)
	}
	// Singular grammar checks (wantD == 1 in zeroChain, top[c] == 1 in lentRight) and dual lend+borrow column.
	resSingZero := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 500,000 minus 188,888? (enter a number)", "311112", "311,122")
	if resSingZero.Correct || !strings.Contains(resSingZero.Diagnosis, "9 - 8 = 1 ten.") || strings.Contains(resSingZero.Diagnosis, "1 tens") {
		t.Fatalf("sub.zeros singular zero-chain grammar failed: %+v", resSingZero)
	}
	resSingLent := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 208,600 minus 109,258? (enter a number)", "99342", "199,342")
	if resSingLent.Correct || !strings.Contains(resSingLent.Diagnosis, "1 hundred-thousand stayed behind") || strings.Contains(resSingLent.Diagnosis, "1 hundred-thousands") {
		t.Fatalf("sub.zeros singular lent-right grammar failed: %+v", resSingLent)
	}
	resDualTrade := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 502,400 minus 168,736? (enter a number)", "333664", "333,764")
	if resDualTrade.Correct || !strings.Contains(resDualTrade.Diagnosis, "4 -> 3") || !strings.Contains(resDualTrade.Diagnosis, "13 - 7 = 6") {
		t.Fatalf("sub.zeros dual lend+borrow diagnosis failed: %+v", resDualTrade)
	}
	resAuditSub := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 502,400 minus 168,736? (enter a number)", "333664", "333,674")
	if resAuditSub.Correct || !strings.Contains(resAuditSub.Diagnosis, "9 tens") || !strings.Contains(resAuditSub.Diagnosis, "9 - 3 = 6") {
		t.Fatalf("sub.zeros tens-trade diagnosis for 502,400 - 168,736 -> 333,674 failed: %+v", resAuditSub)
	}

	// 5. 4.OA.3: arith.word.multi_step KP 4 represents stories with letter-unknown equations (4 balanced choices).
	seenLetters := map[string]bool{}
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("arith.word.multi_step", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(55000 + i), KPOrdinal: 4})
		if err != nil {
			t.Fatal(err)
		}
		if len(generator.ChoiceOptions(p.Question)) != 4 {
			t.Fatalf("word.multi_step KP 4 expected 4 MC choices: %q", p.Question)
		}
		for _, L := range []string{"= n", "= m", "= k", "= p"} {
			if strings.HasSuffix(p.Answer, L) {
				seenLetters[L] = true
			}
		}
		if res := eng.GradeAnswerForQuestion("arith.word.multi_step", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("word.multi_step KP 4 rejected key %q: %+v", p.Answer, res)
		}
	}
	if len(seenLetters) < 3 {
		t.Fatalf("4.OA.3 letter-unknown equations did not vary letters: %v", seenLetters)
	}

	// 6. 4.MD.5: geo.basic.angles KP 3 connects fractions of a 360-degree circle and 1/360 unit turns,
	//    explicitly modeling Step 1 + Step 2 on non-unit fractions in both forward and reverse directions.
	sawFracToDeg, sawDegToFrac, sawNonUnitFwd, sawNonUnitRev := false, false, false, false
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(56000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if len(generator.ChoiceOptions(p.Question)) != 4 {
			t.Fatalf("geo.basic.angles KP 3 expected 4 choices: %q", p.Question)
		}
		if strings.Contains(p.Question, "full 360-degree circle") {
			sawFracToDeg = true
			if strings.Contains(p.Explanation, "Step 2:") {
				sawNonUnitFwd = true
			}
		}
		if strings.Contains(p.Question, "1/360 of a full circle") {
			sawDegToFrac = true
			if strings.Contains(p.Explanation, "Step 2:") {
				sawNonUnitRev = true
			}
		}
		if res := eng.GradeAnswerForQuestion("geo.basic.angles", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("geo.basic.angles KP 3 rejected key %q: %+v", p.Answer, res)
		}
	}
	if !sawFracToDeg || !sawDegToFrac || !sawNonUnitFwd || !sawNonUnitRev {
		t.Fatalf("4.MD.5 missing circle-turn or two-step non-unit coverage: fwd=%v rev=%v nonUnitFwd=%v nonUnitRev=%v", sawFracToDeg, sawDegToFrac, sawNonUnitFwd, sawNonUnitRev)
	}

	// 7. 4.MD.1: prealg.measure.convert KP 4 serves forward and reverse conversion tables.
	sawFwd, sawRev := false, false
	for i := 0; i < 60; i++ {
		p, err := reg.GenerateContext("prealg.measure.convert", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(57000 + i), KPOrdinal: 4})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] == "table_forward" {
			sawFwd = true
		}
		if p.Facts["kind"] == "table_reverse" {
			sawRev = true
		}
		if res := eng.GradeAnswerForQuestion("prealg.measure.convert", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("prealg.measure.convert KP 4 rejected key %q: %+v", p.Answer, res)
		}
	}
	if !sawFwd || !sawRev {
		t.Fatalf("4.MD.1 missing table direction: fwd=%v rev=%v", sawFwd, sawRev)
	}

	// 8. Regression checks for Sprint 5 review findings:
	//    - geo.basic.angles KP 3 must NEVER fire KP 2 ray-length diagnosis.
	//    - arith.place.thousands KP 2 must NEVER fire KP 1 "places to the right" diagnosis and rejects "0,010".
	//    - prealg.measure.convert KP 4 accepts matching optional units ("84 in", "7 ft") and excludes worked 5 ft & 6 ft.
	qCircle := "A compass needle turns through 1/4 of a full 360-degree circle. How many degrees did it turn?\n\nA) 45 degrees\n\nB) 90 degrees\n\nC) 120 degrees\n\nD) 180 degrees"
	diagCircle := engine.Grade4Diagnose("geo.basic.angles", qCircle, "multiple_choice", "90 degrees", "C")
	if strings.Contains(strings.ToLower(diagCircle), "arms") || !strings.Contains(diagCircle, "360") {
		t.Fatalf("geo.basic.angles KP 3 fired wrong diagnosis via Grade4Diagnose: %q", diagCircle)
	}
	resCircle := eng.GradeAnswerForQuestion("geo.basic.angles", qCircle, "90 degrees", "C")
	if resCircle.Correct || strings.Contains(strings.ToLower(resCircle.Diagnosis), "arms") || !strings.Contains(resCircle.Diagnosis, "360") {
		t.Fatalf("geo.basic.angles KP 3 live diagnosis mismatch: %+v", resCircle)
	}
	// Exact QA Return 3 counterexample: 5/12 of a 360-degree circle with 30 degrees chosen
	// must model the two-step reasoning (360 / 12 = 30, then multiply by 5) without leaking 150.
	qNonUnit := "A spinner arrow turns through 5/12 of a full 360-degree circle. How many degrees did it turn?\n\nA) 30 degrees\n\nB) 90 degrees\n\nC) 150 degrees\n\nD) 210 degrees"
	resNonUnit := eng.GradeAnswerForQuestion("geo.basic.angles", qNonUnit, "150 degrees", "A")
	if resNonUnit.Correct || !strings.Contains(resNonUnit.Diagnosis, "360 / 12 = 30") || !strings.Contains(resNonUnit.Diagnosis, "multiply") || strings.Contains(resNonUnit.Diagnosis, "150") {
		t.Fatalf("geo.basic.angles KP 3 non-unit 5/12 miss diagnosis mismatch: %+v", resNonUnit)
	}
	qPVRatio := "Compare the two 6s in 6,624. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)"
	diagPV := engine.Grade4Diagnose("arith.place.thousands", qPVRatio, "numeric", "10", "100")
	if strings.Contains(strings.ToLower(diagPV), "places to the right") || !strings.Contains(strings.ToLower(diagPV), "steps") {
		t.Fatalf("arith.place.thousands KP 2 fired wrong KP 1 diagnosis: %q", diagPV)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.thousands", qPVRatio, "10", "0,010"); res.Correct {
		t.Fatalf("arith.place.thousands must reject malformed leading-zero comma '0,010': %+v", res)
	}
	qTblFwd := "Complete this conversion table for feet and inches: 1 ft = 12 in | 2 ft = 24 in | 3 ft = 36 in | 7 ft = ? in. What number replaces ? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblFwd, "84", "84 in"); !res.Correct {
		t.Fatalf("prealg.measure.convert KP 4 forward must accept matching optional unit '84 in': %+v", res)
	}
	qTblRev := "Complete this conversion table for feet and inches: 1 ft = 12 in | 2 ft = 24 in | 3 ft = 36 in | ? ft = 84 in. What number replaces ? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblRev, "7", "7 ft"); !res.Correct {
		t.Fatalf("prealg.measure.convert KP 4 reverse must accept matching optional unit '7 ft': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblRev, "7", "7 in"); res.Correct {
		t.Fatalf("prealg.measure.convert KP 4 reverse must reject wrong unit '7 in': %+v", res)
	}

	// 9. Flag-off (MATHUA_GRADE4=0) parity: none of the new Grade 4 KPs leak when disabled.
	_, regOff := newGrade4TestEngine(t, false)
	if pOff, err := regOff.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: 58001, KPOrdinal: 3}); err != nil || strings.Contains(pOff.Question, "standard form using digits") {
		t.Fatalf("flag-off arith.place.expanded leaked KP 3: q=%q err=%v", pOff.Question, err)
	}
	if pOff, err := regOff.GenerateContext("arith.round.thousands", generator.GeneratorContext{Seed: 58002, KPOrdinal: 2}); err != nil || !strings.Contains(pOff.Question, "nearest 1000") {
		t.Fatalf("flag-off arith.round.thousands leaked KP 2: q=%q err=%v", pOff.Question, err)
	}
	if pOff, err := regOff.GenerateContext("prealg.measure.convert", generator.GeneratorContext{Seed: 58003, KPOrdinal: 4}); err != nil || strings.Contains(pOff.Question, "conversion table") {
		t.Fatalf("flag-off prealg.measure.convert leaked KP 4: q=%q err=%v", pOff.Question, err)
	}
}

func TestGrade4InstructionalEngineAuditKP0Delivery(t *testing.T) {
	_, reg := newGrade4TestEngine(t, true)
	_, regOff := newGrade4TestEngine(t, false)

	// 1. frac.ops.compare KP 0 stays symbolic for fast CAT placement while KP 2 is served via KPOrdinal 2
	// (matching quiz.go:103-107 and engine.go:1027-1033).
	for i := 0; i < 40; i++ {
		p0, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(61000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p0.Question, "\n\nA) ") {
			t.Fatalf("frac.ops.compare KP 0 (CAT default) must remain symbolic, got MC %q", p0.Question)
		}
		pOff, err := regOff.GenerateContext("frac.ops.compare", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(61500 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pOff.Question, "\n\nA) ") {
			t.Fatalf("flag-off frac.ops.compare KP 0 leaked Grade 4 KP 2 reasoning: %q", pOff.Question)
		}
	}

	// 2. arith.mult.triple and arith.div.long KP 0 mix direct computation with KP 3 word problems (and KP 4 remainders).
	mulWord, mulDirect := 0, 0
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(62000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(p.Question, "What is ") {
			mulDirect++
		} else {
			mulWord++
		}
	}
	if mulDirect < 100 || mulWord < 25 {
		t.Fatalf("arith.mult.triple KP 0 must mix direct and KP 3 word problems, got direct=%d word=%d", mulDirect, mulWord)
	}

	divWord, divRem, divDirect := 0, 0, 0
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.div.long", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(63000 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case p.Facts["has_remainder"] == "true":
			divRem++
		case strings.HasPrefix(p.Question, "Divide ") || strings.HasPrefix(p.Question, "What is "):
			divDirect++
		default:
			divWord++
		}
	}
	if divDirect < 60 || divWord < 20 || divRem < 30 || divRem > 90 {
		t.Fatalf("arith.div.long KP 0 must mix direct, KP 3 word and KP 4 remainder items, got direct=%d word=%d rem=%d", divDirect, divWord, divRem)
	}

	// 3. geo.basic.angles KP 3 stamps circle_turn, non_unit and direction Facts; KP 0 serves 25% circle turns (both directions).
	nuFwd, nuRev, kp0Rev := 0, 0, 0
	for i := 0; i < 200; i++ {
		p3, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(64000 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if p3.Facts["circle_turn"] != "true" {
			t.Fatalf("geo.basic.angles KP 3 missing circle_turn fact: %+v", p3.Facts)
		}
		if p3.Facts["non_unit"] == "true" && p3.Facts["direction"] == "forward" {
			nuFwd++
		}
		if p3.Facts["non_unit"] == "true" && p3.Facts["direction"] == "reverse" {
			nuRev++
		}
		p0, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(64500 + i), KPOrdinal: 0})
		if err != nil {
			t.Fatal(err)
		}
		if p0.Facts["circle_turn"] == "true" && p0.Facts["direction"] == "reverse" {
			kp0Rev++
		}
	}
	if nuFwd < 20 || nuRev < 20 || kp0Rev < 10 {
		t.Fatalf("geo.basic.angles circle-turn distribution too sparse: nuFwd=%d nuRev=%d kp0Rev=%d", nuFwd, nuRev, kp0Rev)
	}
}

func TestGrade4InstructionalEngineAuditDiagnoses(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)

	// 1. arith.round.thousands KP 1 & KP 2 diagnoses across all 5 rounding places (including 12,345 -> 10,000 advisory).
	roundCases := []struct {
		q, exp, ans, wantSub string
	}{
		{"Round 4,355 to the nearest 10. (enter a number)", "4360", "4350", "midpoint 4,355"},
		{"Round 28,430 to the nearest 100. (enter a number)", "28400", "28500", "midpoint 28,450 between 28,400 and 28,500"},
		{"Round 12,345 to the nearest 1,000. (enter a number)", "12000", "10000", "nearest 10,000 instead of the nearest 1,000"},
		{"Round 348,260 to the nearest 10,000. (enter a number)", "350000", "348000", "nearest 1,000 instead of the nearest 10,000"},
		{"Round 672,400 to the nearest 100,000. (enter a number)", "700000", "600000", "midpoint 650,000 between 600,000 and 700,000"},
		{"Round 342,600 to the nearest 100,000. (enter a number)", "300000", "0", "midpoint 350,000"},
		{"Round 30,955 to the nearest 10. (enter a number)", "30960", "30900", "30,955 sits right at the midpoint"},
	}
	for _, tc := range roundCases {
		res := eng.GradeAnswerForQuestion("arith.round.thousands", tc.q, tc.exp, tc.ans)
		if res.Correct || !strings.Contains(res.Diagnosis, tc.wantSub) || strings.Contains(res.Diagnosis, "nearest 1000000") {
			t.Fatalf("round diagnosis mismatch for %q (%s): got %+v, want %q", tc.q, tc.ans, res, tc.wantSub)
		}
	}

	// 2. arith.word.multi_step KP 4 equation-matching ("each group" wording) and KP 1 two_mul_add diagnoses.
	qEqParen := "A bakery fills 7 trays, placing 4 large rolls and 3 small rolls in every one. Let n be the total number of rolls. Which equation finds n?\n\nA) 4 x 7 - 3 = n\n\nB) 4 x 7 + 3 = n\n\nC) (4 + 3) x 7 = n\n\nD) (4 + 7) x 3 = n"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qEqParen, "(4 + 3) x 7 = n", "B"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "parentheses") || !strings.Contains(strings.ToLower(res.Diagnosis), "each group") {
		t.Fatalf("word.multi_step KP 4 missing parentheses diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qEqParen, "(4 + 3) x 7 = n", "D"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "inside each group") || strings.Contains(strings.ToLower(res.Diagnosis), "box or tray") {
		t.Fatalf("word.multi_step KP 4 wrong parenthesized pair diagnosis: %+v", res)
	}
	qEqSign := "A bakery packs 4 trays with 7 rolls in each, then ships out 3 rolls. Let n be the number of rolls left. Which equation finds n?\n\nA) 4 x 7 - 3 = n\n\nB) 4 x 7 + 3 = n\n\nC) (4 + 3) x 7 = n\n\nD) (4 + 7) x 3 = n"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qEqSign, "4 x 7 - 3 = n", "B"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "subtraction") {
		t.Fatalf("word.multi_step KP 4 sign flip diagnosis: %+v", res)
	}
	qTwoMul := "A harbor store sells 4 packs of 6 rope coils and 3 boxes of 5 rope coils. How many rope coils were sold in all? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qTwoMul, "39", "24"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "only one group") {
		t.Fatalf("word.multi_step KP 1 two_mul_add diagnosis: %+v", res)
	}

	// 3. prealg.measure.convert KP 4 conversion table (forward & reverse) and direct single-unit diagnoses.
	qTblFwd := "Complete this conversion table for hours and minutes: 1 hr = 60 min | 2 hr = 120 min | 3 hr = 180 min | 5 hr = ? min. What number replaces ? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblFwd, "300", "65"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "multiplies") {
		t.Fatalf("measure.convert KP 4 forward add-trap diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblFwd, "300", "500"); res.Correct || !strings.Contains(res.Diagnosis, "60, not 100") {
		t.Fatalf("measure.convert KP 4 forward 60-vs-100 diagnosis: %+v", res)
	}
	qTblRev := "Complete this conversion table for hours and minutes: 1 hr = 60 min | 2 hr = 120 min | 3 hr = 180 min | ? hr = 300 min. What number replaces ? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qTblRev, "5", "18000 hrs"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "divide 300 by 60") {
		t.Fatalf("measure.convert KP 4 reverse multiply-trap diagnosis: %+v", res)
	}
	qDirect := "Convert 4 meters to centimeters. (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qDirect, "400", "40"); res.Correct || !strings.Contains(res.Diagnosis, "100 centimeters") {
		t.Fatalf("measure.convert KP 1 direct single-unit diagnosis: %+v", res)
	}

	// 4. arith.place.expanded KP 3 symmetric zero-insertion/deletion invariant (graded value first).
	qWordZero := "Write this number in standard form using digits: three hundred five thousand, seventy-four. (enter a number)"
	for _, eqAns := range []string{"305074", "305,074"} {
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", qWordZero, "305074", eqAns); !res.Correct {
			t.Fatalf("place.expanded KP 3 valid equivalent %q rejected: %+v", eqAns, res)
		}
	}
	for _, dropAns := range []string{"30574", "305,74", "305, 74", "3574"} {
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", qWordZero, "305074", dropAns); res.Correct || !strings.Contains(res.Diagnosis, "placeholder 0") {
			t.Fatalf("place.expanded KP 3 real zero omission failed for %q: %+v", dropAns, res)
		}
	}
	for _, noZeroCase := range []struct{ q, exp, ans string }{
		{"Write this number in standard form using digits: fifty-six thousand, seven hundred eighty-nine. (enter a number)", "56789", "5789"},
		{"Write this number in standard form using digits: fifty-six thousand, seven hundred eighty-nine. (enter a number)", "56789", "567899"},
		{"Write this number in standard form using digits: seven hundred seventy-six thousand, seven hundred twenty-eight. (enter a number)", "776728", "123"},
		{"Write this number in standard form using digits: six hundred sixteen thousand, fifty. (enter a number)", "616050", "1234567"},
		{"Write this number in standard form using digits: forty-two thousand, three hundred eight. (enter a number)", "42308", "42803"},
		{qWordZero, "305074", "30584"},
		{qWordZero, "305074", "3050084"},
		{qWordZero, "305074", "three hundred"},
	} {
		res := eng.GradeAnswerForQuestion("arith.place.expanded", noZeroCase.q, noZeroCase.exp, noZeroCase.ans)
		if res.Correct || strings.Contains(res.Diagnosis, "placeholder 0") || strings.Contains(res.Diagnosis, "extra zeros") || !strings.Contains(res.Diagnosis, "thousands group") {
			t.Fatalf("place.expanded KP 3 must not invent a zero cue for %q -> %q: %+v", noZeroCase.exp, noZeroCase.ans, res)
		}
	}
	for _, extraAns := range []string{"3050074", "305,0074"} {
		if res := eng.GradeAnswerForQuestion("arith.place.expanded", qWordZero, "305074", extraAns); res.Correct || !strings.Contains(res.Diagnosis, "extra zeros") {
			t.Fatalf("place.expanded KP 3 genuine extra-zero diagnosis failed for %q: %+v", extraAns, res)
		}
	}
	qMill := "How many whole millions are in 4,500,000? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.place.millions", qMill, "4", "40"); res.Correct || strings.Contains(res.Diagnosis, "one place-value column") || !strings.Contains(res.Diagnosis, "millions period") {
		t.Fatalf("place.millions KP 2 must not be shadowed by KP 1 column message: %+v", res)
	}

	// 5. arith.dec.intro KP 1 digit-swap advisory (34/100 -> 0.43) and KP 2 number-line diagnoses.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{34}{100}\) as a decimal.`, "0.34", "0.43"); res.Correct || strings.Contains(res.Diagnosis, "not 3 tenths") || !strings.Contains(res.Diagnosis, "0.43 has 4 tenths and 3 hundredths. Which digit counts tenths") {
		t.Fatalf("dec.intro KP 1 digit-swap diagnosis (34/100 -> 0.43): %+v", res)
	}
	qTenthsOne := "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?"
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qTenthsOne, "0.1", "1"); res.Correct || strings.Contains(res.Diagnosis, "decimal point after") || !strings.Contains(res.Diagnosis, "1 counts 1 whole unit, not 1 tenth.") {
		t.Fatalf("dec.intro KP 2 singular tenths diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qTenthsOne, "0.1", "0.2"); res.Correct || !strings.Contains(res.Diagnosis, "count 1 tenth forward") {
		t.Fatalf("dec.intro KP 2 singular tenths fallback grammar: %+v", res)
	}
	qHundLine := "A number line from 1.3 to 1.4 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 1.3?"
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qHundLine, "1.34", "0.34"); res.Correct || strings.Contains(res.Diagnosis, "Keep the whole number") || !strings.Contains(res.Diagnosis, "0.34 sits below 1.3") {
		t.Fatalf("dec.intro KP 2 hundredths dropped-whole diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qHundLine, "1.34", "1.7"); res.Correct || !strings.Contains(res.Diagnosis, "1 hundredth (0.01)") {
		t.Fatalf("dec.intro KP 2 hundredths added-to-tenths diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qHundLine, "1.34", "4"); res.Correct || strings.Contains(res.Diagnosis, "Keep 1 before") || !strings.Contains(res.Diagnosis, "4 counts 4 whole units, not 4 hundredths.") {
		t.Fatalf("dec.intro KP 2 hundredths bare whole-unit diagnosis: %+v", res)
	}
	qHundOne := "A number line from 1.3 to 1.4 is split into 10 equal hundredths steps. Which decimal sits 1 step past 1.3?"
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qHundOne, "1.31", "1.35"); res.Correct || !strings.Contains(res.Diagnosis, "1 hundredth step") || strings.Contains(res.Diagnosis, "1 hundredths") {
		t.Fatalf("dec.intro KP 2 singular hundredth step grammar: %+v", res)
	}
}

func assertNoInferredIntent(t *testing.T, label, diag string) {
	t.Helper()
	low := strings.ToLower(diag)
	for _, banned := range []string{
		"you added", "you multiplied", "you changed", "you forgot",
		"you sketched", "you traded", "you are converting",
		"added instead of", "subtracted instead of", "divided instead of", "multiplied instead of",
	} {
		if strings.Contains(low, banned) {
			t.Fatalf("%s diagnosis asserted inferred intent (%q): %q", label, banned, diag)
		}
	}
}

// TestGrade4Step2RuleAuditSymmetricBoundaries verifies the Step 2 whole-course
// feedback rule audit under Core Tenet 11: graded value first, valid equivalents,
// true target errors, inverse directions, unrelated same-shape counterexamples,
// mixed/ambiguous collisions and zero inferred-intent language.
func TestGrade4Step2RuleAuditSymmetricBoundaries(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	t.Run("FractionsAndPlaceValue", func(t *testing.T) { testStep2FractionsAndPlaceValue(t, eng) })
	t.Run("MultDivAndReasoning", func(t *testing.T) { testStep2MultDivAndReasoning(t, eng) })
	t.Run("GeometryAddAndDecimals", func(t *testing.T) { testStep2GeometryAndDecimals(t, eng) })
}

func testStep2FractionsAndPlaceValue(t *testing.T, eng *engine.Engine) {
	// 1. arith.dec.add (Data acceptance contrast on 3/10 + 14/100 + KP 1 sibling).
	qDec := "Add: 3/10 + 14/100. Write your answer as a fraction."
	for _, okAns := range []string{"44/100", "11/25"} {
		if res := eng.GradeAnswerForQuestion("arith.dec.add", qDec, "44/100", okAns); !res.Correct {
			t.Fatalf("dec.add must accept valid equivalent %q: %+v", okAns, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDec, "44/100", "0.44"); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "fraction") || !strings.Contains(strings.ToLower(res.Feedback), "fraction") {
		t.Fatalf("dec.add decimal form 0.44 must surface fraction guidance in both feedback and diagnosis: %+v", res)
	}
	for _, wrongDen110 := range []string{"17/110", "18/110"} {
		res := eng.GradeAnswerForQuestion("arith.dec.add", qDec, "44/100", wrongDen110)
		if res.Correct || !strings.Contains(res.Diagnosis, "Tenths and hundredths are different-sized pieces") || !strings.Contains(res.Diagnosis, "How many hundredths equal 3 tenths?") {
			t.Fatalf("dec.add %s expected non-attributing tenths/hundredths guidance: %+v", wrongDen110, res)
		}
		assertNoInferredIntent(t, "dec.add "+wrongDen110, res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 4/10 + 1/100. Write your answer as a fraction.", "41/100", "5/110"); res.Correct || !strings.Contains(res.Diagnosis, "How many hundredths equal 4 tenths?") {
		t.Fatalf("dec.add 4/10 + 1/100 -> 5/110 guidance: %+v", res)
	} else {
		assertNoInferredIntent(t, "dec.add 5/110", res.Diagnosis)
	}
	qDecKP1 := "Write 4/10 as an equivalent fraction with denominator 100."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qDecKP1, "40/100", "4/100"); res.Correct || !strings.Contains(res.Diagnosis, "numerator stayed 4") {
		t.Fatalf("dec.add KP 1 unscaled numerator diagnosis: %+v", res)
	} else {
		assertNoInferredIntent(t, "dec.add KP1", res.Diagnosis)
	}

	// 2. frac.mixed.sub collision guard (2*(n2-n1) == d) + unambiguous sibling.
	qMixCol := `Subtract the mixed numbers \(4 \frac{1}{6} - 1 \frac{4}{6}\).`
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qMixCol, "2 3/6", "2 1/2"); !res.Correct {
		t.Fatalf("frac.mixed.sub must accept equivalent 2 1/2: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", qMixCol, "2 3/6", "3 3/6"); res.Correct || !strings.Contains(res.Diagnosis, "leaving 3 wholes") || strings.Contains(strings.ToLower(res.Diagnosis), "if you reversed") {
		t.Fatalf("frac.mixed.sub ambiguous 4 1/6 - 1 4/6 -> 3 3/6 must give neutral regrouping cue: %+v", res)
	}

	// 3. frac.basics.parts: form cue on "3/4", swap cue on "4", zero false off-by-one on "2".
	qParts := `In the fraction \(\frac{3}{4}\), what is the numerator?`
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", qParts, "3", "3"); !res.Correct {
		t.Fatalf("frac.basics.parts must accept 3: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", qParts, "3", "3/4"); res.Correct || strings.Contains(res.Feedback, "Finish the calculation") || !strings.Contains(res.Feedback, "single whole number") {
		t.Fatalf("frac.basics.parts 3/4 must not claim Finish the calculation: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", "What is the numerator of 3/5?", "3", "1 + 2"); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("frac.basics.parts arithmetic expression 1 + 2 must keep Finish the calculation cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", "What is the numerator of 3/5?", "3", "5"); res.Correct || !strings.Contains(res.Diagnosis, "5 is the denominator") {
		t.Fatalf("frac.basics.parts plain-text fraction prompt 3/5 -> 5 must coach denominator vs numerator: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", qParts, "3", "4"); res.Correct || !strings.Contains(res.Diagnosis, "4 is the denominator") || !strings.Contains(res.Diagnosis, "equal parts in one whole") || strings.Contains(strings.ToLower(res.Diagnosis), "off by one") {
		t.Fatalf("frac.basics.parts 4 must coach denominator as equal parts in one whole (never off by one): %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.parts", qParts, "3", "2"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "off by one") {
		t.Fatalf("frac.basics.parts 2 must not fall through to off-by-one: %+v", res)
	}

	// 4. frac.add.same / frac.sub.same observable wording + arith.place.expanded spacing + arith.round.thousands 6-digit.
	if res := eng.GradeAnswerForQuestion("frac.add.same", `Complete the decomposition: \(\frac{5}{8} = \frac{2}{8} + \text{?}\)`, "3/8", "7/8"); res.Correct || !strings.Contains(res.Diagnosis, "7/8 is the sum") {
		t.Fatalf("frac.add.same observable diagnosis: %+v", res)
	} else {
		assertNoInferredIntent(t, "frac.add.same", res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", `Subtract: \(\frac{5}{8} - \frac{2}{8}\)`, "3/8", "7/8"); res.Correct || !strings.Contains(res.Diagnosis, "7/8 is the sum") {
		t.Fatalf("frac.sub.same observable diagnosis: %+v", res)
	} else {
		assertNoInferredIntent(t, "frac.sub.same", res.Diagnosis)
	}
	qExpSpace := "Write this number in standard form using digits: three hundred five thousand, seventy-four. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", qExpSpace, "305074", "305, 074"); res.Correct || !strings.Contains(res.Diagnosis, "commas and spacing") || strings.Contains(res.Diagnosis, "305") {
		t.Fatalf("place.expanded matching digits with bad spacing must give spacing cue without leak: %+v", res)
	}
	qRound6 := "Round 234,600 to the nearest 1,000. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.round.thousands", qRound6, "235000", "5000"); res.Correct || strings.Contains(res.Diagnosis, "ten-thousands digit") || !strings.Contains(res.Diagnosis, "higher place-value digits") {
		t.Fatalf("round.thousands 6-digit dropped prefix must not say ten-thousands digit only: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.thousands", "What is the value of the digit 5 in 5,200? (enter a number)", "5000", "500"); res.Correct || !strings.Contains(res.Diagnosis, "factor of 10") {
		t.Fatalf("place.thousands factor of 10 valid case: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.thousands", "What is the value of the digit 5 in 15? (enter a number)", "15", "1"); res.Correct || strings.Contains(res.Diagnosis, "factor of 10") {
		t.Fatalf("place.thousands non-multiple-of-10 must not trigger factor of 10 via truncation: %+v", res)
	}
}

func testStep2MultDivAndReasoning(t *testing.T, eng *engine.Engine) {
	// 1. arith.mult.double: Lantern 1-digit-first operand order, positional tens/ones wording (22 x 2, 2 x 22, 23 x 2, 33 x 3) + carry collision guard.
	if res := eng.GradeAnswerForQuestion("arith.mult.double", "4 × 23 = ?", "92", "83"); res.Correct || !strings.Contains(res.Diagnosis, "instead of multiplying 3 x 4 = 12") {
		t.Fatalf("mult.double Lantern 4 x 23 -> 83 must hit diagnosis: %+v", res)
	} else {
		assertNoInferredIntent(t, "mult.double 4x23", res.Diagnosis)
	}
	for _, posCase := range []struct{ q, exp, ans, want string }{
		{`\(22 \times 2 = ?\)`, "44", "8", "The left 2 in 22 means 2 tens (20). The right 2 means 2 ones."},
		{"2 × 22 = ?", "44", "8", "The left 2 in 22 means 2 tens (20). The right 2 means 2 ones."},
		{`\(23 \times 2 = ?\)`, "46", "10", "The left 2 in 23 means 2 tens (20). The right 3 means 3 ones."},
		{`\(33 \times 3 = ?\)`, "99", "18", "The left 3 in 33 means 3 tens (30). The right 3 means 3 ones."},
		{`\(11 \times 3 = ?\)`, "33", "6", "The left 1 in 11 means 1 ten (10). The right 1 means 1 one."},
	} {
		res := eng.GradeAnswerForQuestion("arith.mult.double", posCase.q, posCase.exp, posCase.ans)
		if res.Correct || !strings.Contains(res.Diagnosis, posCase.want) || strings.Contains(res.Diagnosis, "not 2") {
			t.Fatalf("mult.double positional wording failed for %s -> %s: %+v", posCase.q, posCase.ans, res)
		}
		assertNoInferredIntent(t, "mult.double pos "+posCase.q, res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.double", `\(25 \times 3 = ?\)`, "75", "65"); res.Correct || !strings.Contains(res.Diagnosis, "traded tens") || strings.Contains(res.Diagnosis, "instead of multiplying") {
		t.Fatalf("mult.double 25 x 3 -> 65 carry collision must not claim added instead of multiplying: %+v", res)
	} else {
		assertNoInferredIntent(t, "mult.double 25x3", res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.double", `\(24 \times 6 = ?\)`, "144", "124"); res.Correct || !strings.Contains(res.Diagnosis, "traded tens") {
		t.Fatalf("mult.double 24 x 6 -> 124 carry collision guard: %+v", res)
	}

	// 2. arith.mult.two_by_two / area_model corner-vs-tens-zero collision (14 x 15 -> 120).
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 14 x 15? (enter a number)", "210", "120"); res.Correct || !strings.Contains(res.Diagnosis, "four partial products") || !strings.Contains(res.Diagnosis, "tens times tens make hundreds") {
		t.Fatalf("mult.two_by_two 14 x 15 -> 120 collision must cover both tens x tens and cross-boxes: %+v", res)
	}

	// 3. arith.word.multi_step integer-division exact-divisibility guard.
	qVest := "A club has a $100 budget. It buys 4 helmets at $7 each and spends the rest equally on 3 vests. How many dollars can it spend on each vest? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qVest, "24", "42"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "adding to it") {
		t.Fatalf("word.multi_step non-divisible (100+28)/3=42 must not emit false sign cue: %+v", res)
	}
	qRefund := "A club has a $25 budget. It gets a refund for 4 helmets at $7 each and spends the rest equally on 3 vests. How many dollars can it spend on each vest? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qRefund, "17", "0"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "subtracting from it") {
		t.Fatalf("word.multi_step truncated 0 must not emit false refund sign cue: %+v", res)
	}

	// 4. prealg.measure.convert reverse table: exact multiplying vs general sub > targetSmall.
	qRevTbl := "Complete this conversion table for meters and centimeters: 1 m = 100 cm | 2 m = 200 cm | 3 m = 300 cm | ? m = 400 cm. What number replaces ? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qRevTbl, "4", "40000"); res.Correct || !strings.Contains(res.Diagnosis, "40000 equals 400 x 100") || !strings.Contains(res.Diagnosis, "divide 400 by 100") {
		t.Fatalf("measure.convert reverse exact multiply 40000: %+v", res)
	} else {
		assertNoInferredIntent(t, "measure.convert 40000", res.Diagnosis)
	}
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qRevTbl, "4", "500"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "multiplying") || !strings.Contains(res.Diagnosis, "divide 400 by 100") {
		t.Fatalf("measure.convert reverse unrelated 500 must not claim multiplying: %+v", res)
	} else {
		assertNoInferredIntent(t, "measure.convert 500", res.Diagnosis)
	}

	// 5. arith.div.long remainder valid, remainder >= divisor and missing remainder.
	qDivRem := "Divide 417 by 4. Write the quotient and remainder (for example 12 R 3)."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qDivRem, "104 R 1", "104 R 1"); !res.Correct {
		t.Fatalf("div.long must accept 104 R 1: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qDivRem, "104 R 1", "103 R 5"); res.Correct || !strings.Contains(res.Diagnosis, "at least the divisor 4") {
		t.Fatalf("div.long remainder >= divisor diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qDivRem, "104 R 1", "14 R 1"); res.Correct || !strings.Contains(res.Diagnosis, "0 belongs in the quotient") {
		t.Fatalf("div.long dropped quotient zero diagnosis: %+v", res)
	}
}

func testStep2GeometryAndDecimals(t *testing.T, eng *engine.Engine) {
	// 1. arith.add.four_digit extra leading digit must not say "0 + 0 = 0".
	qAdd4 := "What is 4,235 + 3,142? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", qAdd4, "7377", "17377"); res.Correct || strings.Contains(res.Diagnosis, "0 + 0 = 0") || !strings.Contains(res.Diagnosis, "did not trade") {
		t.Fatalf("add.four_digit extra leading digit 17377 must not say 0 + 0 = 0: %+v", res)
	}

	// 2. geo.triangle.types equilateral 90-degree question must not give off-topic two-right-angles cue.
	qTriEq := "Can an equilateral triangle ever have a 90-degree right angle?\n\nA) Yes, an equilateral triangle can have one 90-degree corner\n\nB) No, three equal sides make three equal acute corners\n\nC) Yes, if all three sides are 90 cm long\n\nD) No, equilateral triangles have four sides"
	if res := eng.GradeAnswerForQuestion("geo.triangle.types", qTriEq, "No, three equal sides make three equal acute corners", "A"); res.Correct || strings.Contains(res.Diagnosis, "two 90-degree corners") || !strings.Contains(res.Diagnosis, "equilateral triangle") {
		t.Fatalf("geo.triangle.types equilateral 90-degree miss gave off-topic cue: %+v", res)
	}

	// 3. arith.dec.intro 3-decimal rounding collision (0.704 for 7/100) + nextW number line.
	qDecHund := `Write \(\frac{7}{100}\) as a decimal.`
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qDecHund, "0.07", "0.704"); res.Correct || strings.Contains(res.Diagnosis, "has 7 tenths") {
		t.Fatalf("dec.intro 0.704 must not falsely claim 7 tenths via rounding collision: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qDecHund, "0.07", "0.7"); res.Correct || !strings.Contains(res.Diagnosis, "has 7 tenths") {
		t.Fatalf("dec.intro exact 0.7 must still fire tenths-vs-hundredths cue: %+v", res)
	}
	qDecWrap := "A number line from 1.9 to 2.0 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 1.9?"
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", qDecWrap, "1.94", "0.94"); res.Correct || !strings.Contains(res.Diagnosis, "1.9 to 2.0") || strings.Contains(res.Diagnosis, "1.9 to 1.0") {
		t.Fatalf("dec.intro number line 1.9 to 2.0 must use nextW=2: %+v", res)
	}

	// 4. geo.basic.angle_measure observable sketch phrasing.
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", "Sketch an angle of 60 degrees on the protractor.", "60", "120"); res.Correct || !strings.Contains(res.Diagnosis, "The sketched ray sits at 120 degrees") {
		t.Fatalf("geo.basic.angle_measure observable sketch diagnosis: %+v", res)
	} else {
		assertNoInferredIntent(t, "geo.basic.angle_measure", res.Diagnosis)
	}
}

// TestGrade4TripleMultPositionalAndFallbackGuards verifies the 2a279c71 QA
// returns: positional hundreds/ones wording for repeated and distinct digits
// in arith.mult.triple, midpoint coaching for arith.round.hundreds, strictly
// observable shared Grade 4 fallback guidance without causal off-by-one claims
// and preserved standard-mode (MATHUA_GRADE4=0) fallback behavior.
func TestGrade4TripleMultPositionalAndFallbackGuards(t *testing.T) {
	engOn, regOn := newGrade4TestEngine(t, true)
	engOff, regOff := newGrade4TestEngine(t, false)

	// 1. arith.mult.triple repeated and distinct digits name hundreds and ones by position.
	for _, tc := range []struct {
		q, exp, wrong, want string
	}{
		{"What is 101 x 4?", "404", "44", "the left 1 means 1 hundred (100), the 0 holds the tens place and the right 1 means 1 one"},
		{"What is 303 x 2?", "606", "66", "the left 3 means 3 hundreds (300), the 0 holds the tens place and the right 3 means 3 ones"},
		{"What is 2 x 303?", "606", "66", "the left 3 means 3 hundreds (300), the 0 holds the tens place and the right 3 means 3 ones"},
		{"What is 606 x 6?", "3636", "396", "the left 6 means 6 hundreds (600), the 0 holds the tens place and the right 6 means 6 ones"},
		{"What is 308 x 6?", "1848", "228", "the left 3 means 3 hundreds (300), the 0 holds the tens place and the right 8 means 8 ones"},
	} {
		res := engOn.GradeAnswerForQuestion("arith.mult.triple", tc.q, tc.exp, tc.wrong)
		if res.Correct || !strings.Contains(res.Diagnosis, tc.want) || strings.Contains(res.Diagnosis, "still stands for") {
			t.Fatalf("arith.mult.triple %s -> %s got %+v", tc.q, tc.wrong, res)
		}
		assertNoInferredIntent(t, tc.q, res.Diagnosis)
		if ok := engOn.GradeAnswerForQuestion("arith.mult.triple", tc.q, tc.exp, tc.exp); !ok.Correct || ok.Diagnosis != "" {
			t.Fatalf("arith.mult.triple %s correct %s failed: %+v", tc.q, tc.exp, ok)
		}
	}

	// 2. arith.round.hundreds coaches multiples and midpoint rather than off-by-one.
	qRoundH := "Round 462 to the nearest 100."
	for _, wrong := range []string{"499", "501"} {
		res := engOn.GradeAnswerForQuestion("arith.round.hundreds", qRoundH, "500", wrong)
		if res.Correct || !strings.Contains(res.Diagnosis, "400 and 500") || !strings.Contains(res.Diagnosis, "midpoint 450") || strings.Contains(strings.ToLower(res.Diagnosis), "off by one") {
			t.Fatalf("arith.round.hundreds %s -> %s got %+v", qRoundH, wrong, res)
		}
		assertNoInferredIntent(t, "round_hundreds", res.Diagnosis)
	}
	if ok := engOn.GradeAnswerForQuestion("arith.round.hundreds", qRoundH, "500", "500"); !ok.Correct || ok.Diagnosis != "" {
		t.Fatalf("arith.round.hundreds correct 500 failed: %+v", ok)
	}
	for i := 0; i < 40; i++ {
		pOn, err := regOn.GenerateContext("arith.round.hundreds", generator.GeneratorContext{Difficulty: 0.5, Grade4: true})
		if err != nil || !strings.Contains(pOn.Explanation, "midpoint") || pOn.Facts["remainder"] == "0" {
			t.Fatalf("Grade 4 arith.round.hundreds draw %d must exclude exact hundreds and teach midpoint: err=%v facts=%v expl=%q", i, err, pOn.Facts, pOn.Explanation)
		}
	}
	pOff, err := regOff.GenerateContext("arith.round.hundreds", generator.GeneratorContext{Difficulty: 0.5, Grade4: false})
	if err != nil || strings.Contains(pOff.Explanation, "midpoint") {
		t.Fatalf("flag-off arith.round.hundreds explanation must preserve upstream behavior: err=%v expl=%q", err, pOff.Explanation)
	}

	// 3. Shared Grade 4 fallback: observable distance on both sides, silent on unrelated slip, flag-off unchanged.
	for _, tc := range []struct {
		cid, q, exp, lo, hi, other string
	}{
		{"arith.mult.tables", "What is 5 x 6?", "30", "29", "31", "24"},
		{"arith.add.carry", "What is 49 + 78?", "127", "126", "128", "110"},
		{"arith.div.basic", "What is 15 / 3?", "5", "4", "6", "9"},
	} {
		for _, near := range []string{tc.lo, tc.hi} {
			res := engOn.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, near)
			low := strings.ToLower(res.Diagnosis)
			if res.Correct || !strings.Contains(res.Diagnosis, "1 away from the correct value") || strings.Contains(low, "off by one") || strings.Contains(low, "count or a boundary") {
				t.Fatalf("Grade 4 fallback %s %s -> %s got %+v", tc.cid, tc.q, near, res)
			}
			assertNoInferredIntent(t, tc.cid, res.Diagnosis)
		}
		if ok := engOn.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.exp); !ok.Correct || ok.Diagnosis != "" {
			t.Fatalf("Grade 4 fallback %s correct %s failed: %+v", tc.cid, tc.exp, ok)
		}
		if rel := engOn.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.other); rel.Correct || rel.Diagnosis != "" {
			t.Fatalf("Grade 4 fallback %s unrelated %s must stay silent: %+v", tc.cid, tc.other, rel)
		}
	}
	if offRes := engOff.GradeAnswerForQuestion("arith.mult.tables", "What is 5 x 6?", "30", "29"); offRes.Correct || !strings.Contains(offRes.Diagnosis, "off by one") {
		t.Fatalf("flag-off fallback must preserve native grader.Diagnose: %+v", offRes)
	}
}

func TestGrade4TeacherV2PolishRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. Mixed-number add/sub stems state exact expected form ("proper fraction" on subtraction)
	// and preserve correct mixed, below-one proper-fraction and whole-number results while
	// coaching improper and unregrouped entries.
	qMixAdd := `Add the mixed numbers \(4 \frac{2}{8} + 3 \frac{3}{8}\). Write your answer as a mixed number (or whole number).`
	qMixSub := `Subtract the mixed numbers \(5 \frac{5}{8} - 2 \frac{7}{8}\). Write your answer as a mixed number, proper fraction or whole number.`
	qMixSubProper := `Subtract the mixed numbers \(3 \frac{1}{5} - 2 \frac{3}{5}\). Write your answer as a mixed number, proper fraction or whole number.`
	qMixSubWhole := `Subtract the mixed numbers \(4 \frac{3}{8} - 2 \frac{3}{8}\). Write your answer as a mixed number, proper fraction or whole number.`
	for _, good := range []struct{ cid, q, exp, ans string }{
		{"frac.mixed.sub", qMixSub, "2 6/8", "2 6/8"},
		{"frac.mixed.sub", qMixSub, "2 6/8", "2 3/4"},
		{"frac.mixed.sub", qMixSubProper, "3/5", "3/5"},
		{"frac.mixed.sub", qMixSubProper, "3/5", "6/10"},
		{"frac.mixed.sub", qMixSubWhole, "2", "2"},
		{"frac.mixed.add", qMixAdd, "7 5/8", "7 5/8"},
	} {
		if res := eng.GradeAnswerForQuestion(good.cid, good.q, good.exp, good.ans); !res.Correct {
			t.Fatalf("%s %s -> %s must grade correct: %+v", good.cid, good.exp, good.ans, res)
		}
	}
	for _, tc := range []struct {
		cid, q, exp, ans, wantSub string
	}{
		{"frac.mixed.add", qMixAdd, "7 5/8", "61/8", "61/8 has the right value, now trade 56/8 for 7 wholes to write it as a mixed number."},
		{"frac.mixed.sub", qMixSub, "2 6/8", "22/8", "22/8 has the right value, now trade 16/8 for 2 wholes to write it as a mixed number."},
		{"frac.mixed.add", `Add the mixed numbers \(4 \frac{6}{8} + 3 \frac{6}{8}\). Write your answer as a mixed number (or whole number).`, "8 4/8", "7 12/8", "trade 8/8 for 1 whole"},
	} {
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.ans)
		if res.Correct || !strings.Contains(res.Feedback, tc.wantSub) {
			t.Fatalf("%s %s -> %s: got %+v, want feedback containing %q", tc.cid, tc.exp, tc.ans, res, tc.wantSub)
		}
	}
	for _, tc := range []struct{ cid, wantInstr string }{
		{"frac.mixed.add", "Write your answer as a mixed number (or whole number)."},
		{"frac.mixed.sub", "Write your answer as a mixed number, proper fraction or whole number."},
	} {
		for i := 0; i < 20; i++ {
			p, err := reg.GenerateContext(tc.cid, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 1, Grade4: true})
			if err != nil || !strings.Contains(p.Question, tc.wantInstr) {
				t.Fatalf("%s stem missing exact instruction %q: err=%v q=%q", tc.cid, tc.wantInstr, err, p.Question)
			}
		}
	}

	// 2. Line-plot answers keep meaningful plot denominators without "(simplified: ...)" while accepting reduced & improper equivalents.
	unreducedSeen := 0
	for _, kp := range []int{2, 3} {
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext("stat.data.line_plot", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp, Grade4: true})
			if err != nil {
				t.Fatalf("stat.data.line_plot kp=%d err=%v", kp, err)
			}
			if strings.Contains(strings.ToLower(p.Explanation), "simplified:") {
				t.Fatalf("stat.data.line_plot kp=%d still shows simplified: in %q", kp, p.Explanation)
			}
			if strings.Contains(p.Answer, "/8") || strings.Contains(p.Answer, "/4") {
				if strings.HasSuffix(p.Answer, "2/8") || strings.HasSuffix(p.Answer, "4/8") || strings.HasSuffix(p.Answer, "6/8") || strings.HasSuffix(p.Answer, "2/4") {
					unreducedSeen++
				}
			}
		}
	}
	if unreducedSeen == 0 {
		t.Fatal("expected unreduced plot-denominator answers (e.g. 2/4, 2/8, 6/8) on stat.data.line_plot")
	}
	qPlot := "Line plot (shell lengths in inches, scale 0 to 2 by 1/8): 1 1/8: X | 1 5/8: X. What is the combined length of the longest and shortest shells, in inches?"
	for _, equiv := range []string{"2 6/8", "2 3/4", "22/8"} {
		if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qPlot, "2 6/8", equiv); !res.Correct {
			t.Fatalf("stat.data.line_plot rejected valid equivalent %q: %+v", equiv, res)
		}
	}

	// 3. Benchmark fractions stay in CCSS Grade 4 denominators {3, 4, 5, 6, 8, 10, 12} with half-of explanations on even denominators.
	allowedBenchDen := map[string]bool{"3": true, "4": true, "5": true, "6": true, "8": true, "10": true, "12": true}
	halfOfSeen := 0
	for i := 0; i < 250; i++ {
		p, err := reg.GenerateContext("frac.ops.benchmark", generator.GeneratorContext{Difficulty: 0.5, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		if !allowedBenchDen[p.Facts["den"]] {
			t.Fatalf("frac.ops.benchmark used out-of-standard denominator %q in %q", p.Facts["den"], p.Question)
		}
		if strings.Contains(p.Explanation, "Half of ") {
			halfOfSeen++
		}
	}
	if halfOfSeen == 0 {
		t.Fatal("expected even-denominator benchmark explanations to mention Half of")
	}

	// 4. Equivalent fractions vary across entry and upper-tier forms while matching
	// each form's requested numerator/denominator, cross-product equivalence and grading.
	eqKinds := map[string]bool{}
	for i := 0; i < 240; i++ {
		p, err := reg.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{Difficulty: 0.5, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		kind := p.Facts["kind"]
		eqKinds[kind] = true
		switch kind {
		case "scale_down":
			if !strings.Contains(p.Question, "with smaller denominator "+p.Facts["eq_den"]) {
				t.Fatalf("frac.basics.equivalent scale_down missing smaller denominator phrase: %q", p.Question)
			}
		case "missing_denominator":
			if !strings.Contains(p.Question, "that has numerator "+p.Facts["eq_num"]) {
				t.Fatalf("frac.basics.equivalent missing_denominator missing numerator phrase: %q", p.Question)
			}
		default:
			if !strings.Contains(p.Question, "with denominator "+p.Facts["eq_den"]) {
				t.Fatalf("frac.basics.equivalent (%s) missing denominator phrase: %q", kind, p.Question)
			}
		}
		origNum, e1 := strconv.Atoi(p.Facts["num"])
		origDen, e2 := strconv.Atoi(p.Facts["den"])
		eqNum, e3 := strconv.Atoi(p.Facts["eq_num"])
		eqDen, e4 := strconv.Atoi(p.Facts["eq_den"])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || origDen <= 0 || eqDen <= 0 || origNum*eqDen != eqNum*origDen {
			t.Fatalf("frac.basics.equivalent invalid equivalence facts %v for %q", p.Facts, p.Question)
		}
		wantAns := fmt.Sprintf("%d/%d", eqNum, eqDen)
		if p.Answer != wantAns {
			t.Fatalf("frac.basics.equivalent (%s) answer = %q, want %q for %q", kind, p.Answer, wantAns, p.Question)
		}
		if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("frac.basics.equivalent failed to grade own answer %q for %q", p.Answer, p.Question)
		}
		// Incorrect-form control: repeating the unscaled starting fraction must not earn credit.
		origFrac := fmt.Sprintf("%d/%d", origNum, origDen)
		if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, origFrac); res.Correct {
			t.Fatalf("frac.basics.equivalent wrongly credited unscaled original %q for %q", origFrac, p.Question)
		}
	}
	for _, wantKind := range []string{"strip", "number_line", "missing_numerator", "scale_down", "missing_denominator", "tenths_hundredths"} {
		if !eqKinds[wantKind] {
			t.Fatalf("frac.basics.equivalent missing kind %q in %v", wantKind, eqKinds)
		}
	}
	qMissNum := `Write the equivalent fraction with denominator 12 that completes \(\frac{3}{4} = \frac{?}{12}\).`
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qMissNum, "9/12", "9"); res.Correct || !strings.Contains(res.Feedback, "9 is the right numerator") || !strings.Contains(res.Feedback, "denominator 12") {
		t.Fatalf("frac.basics.equivalent bare numerator form cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qMissNum, "9/12", "11/12"); res.Correct || !strings.Contains(res.Diagnosis, "Adding 8 to top and bottom") {
		t.Fatalf("frac.basics.equivalent missing_numerator additive diagnosis missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qMissNum, "9/12", "3/12"); res.Correct || !strings.Contains(res.Diagnosis, "numerator stayed 3") {
		t.Fatalf("frac.basics.equivalent missing_numerator unscaled-numerator diagnosis missing: %+v", res)
	}

	// 4b. arith.div.interpret_remainder diagnoses bare remainder (including 0 on exact fit),
	// Q R r notation, q on needed and q+1 on exact fit without leaking the quotient.
	qBoats := "There are 25 passengers, and each boat holds 6 passengers. At least how many boats are needed for everyone?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoats, "5", "1"); res.Correct || !strings.Contains(res.Diagnosis, "1 is the leftover amount") || strings.Contains(res.Diagnosis, " 5") {
		t.Fatalf("interpret_remainder bare-remainder diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoats, "5", "0"); res.Correct || strings.Contains(res.Diagnosis, "0 is left over") {
		t.Fatalf("interpret_remainder nonzero problem should not claim 0 is left over: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoats, "5", "4 R 1"); res.Correct || !strings.Contains(res.Diagnosis, "not a quotient with R") {
		t.Fatalf("interpret_remainder Q R r diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoats, "5", "4"); res.Correct || !strings.Contains(res.Diagnosis, "4 full groups hold 24") {
		t.Fatalf("interpret_remainder full-groups diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoats, "5", "5"); !res.Correct {
		t.Fatalf("interpret_remainder correct answer 5 rejected: %+v", res)
	}
	qBoatsExactNeeded := "There are 24 passengers, and each boat holds 6 passengers. At least how many boats are needed for everyone?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactNeeded, "4", "0"); res.Correct || !strings.Contains(res.Diagnosis, "0 is left over") || !strings.Contains(res.Diagnosis, "full groups of 6 fit in 24") || strings.Contains(res.Diagnosis, " 4") {
		t.Fatalf("interpret_remainder exact-fit needed 0 diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactNeeded, "4", "5"); res.Correct || !strings.Contains(res.Diagnosis, "divides evenly") || !strings.Contains(res.Diagnosis, "0 left over") || !strings.Contains(res.Diagnosis, "Do you need an extra group?") || strings.Contains(res.Diagnosis, " 4") {
		t.Fatalf("interpret_remainder exact-fit needed q+1 diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactNeeded, "4", "4"); !res.Correct {
		t.Fatalf("interpret_remainder exact-fit needed correct answer 4 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactNeeded, "4", "4 R 0"); res.Correct || !strings.Contains(res.Diagnosis, "not a quotient with R") {
		t.Fatalf("interpret_remainder exact-fit needed Q R 0 diagnosis unexpected: %+v", res)
	}
	qBoatsExactFull := "There are 24 passengers, and each boat holds 6 passengers. How many completely full boats can be filled?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactFull, "4", "0"); res.Correct || !strings.Contains(res.Diagnosis, "0 is left over") || !strings.Contains(res.Diagnosis, "full groups of 6 fit in 24") || strings.Contains(res.Diagnosis, " 4") {
		t.Fatalf("interpret_remainder exact-fit full 0 diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactFull, "4", "5"); res.Correct || !strings.Contains(res.Diagnosis, "divides evenly") || !strings.Contains(res.Diagnosis, "0 left over") || !strings.Contains(res.Diagnosis, "Can you fill an extra group?") || strings.Contains(res.Diagnosis, " 4") {
		t.Fatalf("interpret_remainder exact-fit full q+1 diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactFull, "4", "4"); !res.Correct {
		t.Fatalf("interpret_remainder exact-fit full correct answer 4 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsExactFull, "4", "4 R 0"); res.Correct || !strings.Contains(res.Diagnosis, "not a quotient with R") {
		t.Fatalf("interpret_remainder exact-fit full Q R 0 diagnosis unexpected: %+v", res)
	}
	qBoatsFull := "There are 25 passengers, and each boat holds 6 passengers. How many completely full boats can be filled?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsFull, "4", "5"); res.Correct || !strings.Contains(res.Diagnosis, "completely full groups of 6") {
		t.Fatalf("interpret_remainder full-only diagnosis unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsFull, "4", "1"); res.Correct || !strings.Contains(res.Diagnosis, "1 is the leftover amount") || strings.Contains(res.Diagnosis, " 4") {
		t.Fatalf("interpret_remainder full-only bare-remainder diagnosis leaked exp or missed cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsFull, "4", "4"); !res.Correct {
		t.Fatalf("interpret_remainder full-only correct answer 4 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qBoatsFull, "4", "4 R 1"); res.Correct || !strings.Contains(res.Diagnosis, "not a quotient with R") {
		t.Fatalf("interpret_remainder full-only Q R 1 diagnosis unexpected: %+v", res)
	}
	// Nonzero remainder equal to expected answer: keep correct answer accepted and coaching accurate.
	qRemEqExpNeeded := "There are 22 passengers, and each boat holds 6 passengers. At least how many boats are needed for everyone?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qRemEqExpNeeded, "4", "4"); !res.Correct {
		t.Fatalf("interpret_remainder rem==exp needed answer 4 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qRemEqExpNeeded, "4", "3"); res.Correct || !strings.Contains(res.Diagnosis, "3 full groups hold 18") {
		t.Fatalf("interpret_remainder rem==exp needed q diagnosis unexpected: %+v", res)
	}
	qRemEqExpFull := "There are 21 passengers, and each boat holds 6 passengers. How many completely full boats can be filled?"
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qRemEqExpFull, "3", "3"); !res.Correct {
		t.Fatalf("interpret_remainder rem==exp full answer 3 rejected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.interpret_remainder", qRemEqExpFull, "3", "4"); res.Correct || !strings.Contains(res.Diagnosis, "completely full groups of 6") {
		t.Fatalf("interpret_remainder rem==exp full q+1 diagnosis unexpected: %+v", res)
	}

	// 5. Grammar ("an 80-degree angle" across all buildRayLength modes), club refund clarity and rounding midpoint phrasing.
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 2, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, " a 8") || strings.Contains(p.Question, " a 11-") || strings.Contains(p.Question, " a 18-") {
			t.Fatalf("geo.basic.angles grammar slip: %q", p.Question)
		}
	}
	refundClarified := false
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.word.multi_step", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 3, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "refund") {
			if !strings.Contains(p.Question, "adds the refund to its budget") {
				t.Fatalf("arith.word.multi_step refund prompt still ambiguous: %q", p.Question)
			}
			refundClarified = true
		}
	}
	if !refundClarified {
		t.Fatal("expected to sample clarified refund prompt in arith.word.multi_step")
	}
	roundMid := eng.GradeAnswerForQuestion("arith.round.thousands", "Round 30,955 to the nearest 10. (enter a number)", "30960", "30900")
	if roundMid.Correct || strings.Contains(roundMid.Diagnosis, "Compare 30955 with the midpoint 30955") || !strings.Contains(roundMid.Diagnosis, "30,955 sits right at the midpoint") {
		t.Fatalf("rounding midpoint diagnosis regression: %+v", roundMid)
	}
}

func TestGrade4ExperienceSprintProgressionAndReviewCap(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	all.Register(reg)
	sols, err := solutions.Load(filepath.Join("..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatal(err)
	}
	reg.SetSolutions(sols)
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	diagEng := diagnostic.NewEngine(dag, reg)
	eng := engine.New(store, dag, reg, nil, nil)

	st, err := eng.CreateStudent("Experience Sprint Learner")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Answering 2/2 placement questions right on arith.place.hundreds (even
	// slowly past 2x the fast threshold through a real diagnostic session whose
	// report places the concept in ConditionallyCompleted) clears it as
	// non-provisional PRACTICING / weakness 0.1 so a downstream miss on
	// arith.sub.zeros must NOT back-propagate 0.5 weakness onto it or schedule
	// it back as lesson #2.
	diagSess := diagEng.StartWithPathFocus(
		[]*concepts.Concept{dag.Concept("arith.place.hundreds"), dag.Concept("arith.sub.zeros")},
		[]string{"arith.sub.zeros"},
	)
	for step := 0; step < 6; step++ {
		_, cid, err := diagEng.NextQuestion(diagSess)
		if err != nil {
			t.Fatalf("NextQuestion step %d: %v", step, err)
		}
		if cid == "" {
			break
		}
		if cid == "arith.place.hundreds" {
			diagEng.RecordAnswerTimed(diagSess, cid, true, 17.0, 8.0)
		} else {
			diagEng.RecordAnswerTimed(diagSess, cid, false, 12.0, 8.0)
		}
	}
	preReport := diagEng.Report(diagSess)
	foundConditional := false
	placeConcept := dag.Concept("arith.place.hundreds")
	for _, raw := range preReport.ConditionallyCompleted {
		if raw == "arith.place.hundreds" || (placeConcept != nil && raw == placeConcept.Label) {
			foundConditional = true
			break
		}
	}
	if !foundConditional {
		t.Fatalf("expected slow 2/2 placement on arith.place.hundreds to enter ConditionallyCompleted (belief=%.4f), got %v", diagSess.Belief("arith.place.hundreds"), preReport.ConditionallyCompleted)
	}
	if err := eng.ApplyGoalResults(st.ID, diagSess); err != nil {
		t.Fatalf("ApplyGoalResults: %v", err)
	}
	if err := store.SetDiagnosticCompleted(st.ID); err != nil {
		t.Fatal(err)
	}
	progBefore, err := eng.GetProgress(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	ph := progBefore["arith.place.hundreds"]
	if ph == nil || ph.Status != "PRACTICING" || ph.WeaknessScore >= 0.2 || ph.IsProvisional {
		t.Fatalf("arith.place.hundreds after 2/2 careful placement = %+v, want non-provisional PRACTICING with weakness < 0.2", ph)
	}
	// Also seed an unprobed inferred provisional prerequisite (IsProvisional=true,
	// like arith.add.carry on a developing learner who was never probed on it)
	// with a struggling downstream dependent (arith.add.triple) to verify that
	// inferred provisional prerequisites STILL receive backward weakness propagation.
	nowSeed := time.Now().UTC()
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID:       st.ID,
		ConceptID:       "arith.add.carry",
		Status:          "PRACTICING",
		PlacementSeeded: true,
		IsProvisional:   true,
		WeaknessScore:   0.1,
		LastAttempted:   &nowSeed,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID:     st.ID,
		ConceptID:     "arith.add.triple",
		Status:        "LEARNING",
		Attempts:      2,
		WeaknessScore: 0.8,
		LastAttempted: &nowSeed,
	}); err != nil {
		t.Fatal(err)
	}
	eng.PropagateWeakness(st.ID)
	progAfter, err := eng.GetProgress(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ph2 := progAfter["arith.place.hundreds"]; ph2 == nil || ph2.WeaknessScore >= 0.2 {
		t.Fatalf("PropagateWeakness overwrote directly placement-passed arith.place.hundreds: %+v", ph2)
	}
	if ac := progAfter["arith.add.carry"]; ac == nil || ac.WeaknessScore < 0.35 {
		t.Fatalf("PropagateWeakness failed to surface unprobed inferred provisional arith.add.carry: %+v", ac)
	}

	// 2. Post-break daily review cap: with 10 due reviews and eligible new work,
	// RecommendNext leads with Review before 6 reviews today and yields to
	// non-review Learn/Practice once 6 reviews have been completed today.
	past := time.Now().UTC().Add(-48 * time.Hour)
	dueIDs := []string{
		"arith.add.single", "arith.sub.single", "arith.add.double", "arith.add.carry",
		"arith.add.triple", "arith.add.four_digit", "arith.mult.concept", "arith.mult.2_5_10",
		"arith.mult.tables", "arith.round.hundreds",
	}
	for _, cid := range dueIDs {
		if err := store.UpsertProgress(&storage.ConceptProgress{
			StudentID:     st.ID,
			ConceptID:     cid,
			Status:        "MASTERED",
			Attempts:      5,
			Streak:        5,
			WeaknessScore: 0.05,
			MasteredAt:    &past,
			LastReviewed:  &past,
			LastAttempted: &past,
			NextReviewDue: &past,
		}); err != nil {
			t.Fatal(err)
		}
	}
	recBefore, err := eng.RecommendNext(st.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recBefore.Primary == nil || recBefore.Primary.Kind != "review" {
		t.Fatalf("expected review first before daily cap, got %+v", recBefore.Primary)
	}
	sess, err := store.CreateSession(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 0; i < engine.Grade4DailyReviewCap; i++ {
		if _, err := store.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID,
			StudentID: st.ID,
			ConceptID: dueIDs[i],
			Source:    "review",
			Question:  fmt.Sprintf("Review item %d", i+1),
			Answer:    "1",
			Expected:  "1",
			Correct:   true,
			Timestamp: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if got := eng.Grade4ReviewsToday(st.ID, time.Now()); got != engine.Grade4DailyReviewCap {
		t.Fatalf("Grade4ReviewsToday = %d, want %d", got, engine.Grade4DailyReviewCap)
	}
	recAfter, err := eng.RecommendNext(st.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if recAfter.Primary == nil || recAfter.Primary.Kind == "review" {
		t.Fatalf("expected RecommendNext to yield to non-review work after %d reviews today, got %+v", engine.Grade4DailyReviewCap, recAfter.Primary)
	}

	// 3. Fresh review prompt dedup avoids repeating a recently answered question.
	st2, err := eng.CreateStudent("Fresh Review Dedup")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID:     st2.ID,
		ConceptID:     "arith.add.triple",
		Status:        "MASTERED",
		Attempts:      5,
		Streak:        5,
		MasteredAt:    &past,
		LastReviewed:  &past,
		LastAttempted: &past,
		NextReviewDue: &past,
	}); err != nil {
		t.Fatal(err)
	}
	s1, err := store.CreateSession(st2.ID)
	if err != nil {
		t.Fatal(err)
	}
	q1, err := eng.NextReviewQuestion(s1.ID, st2.ID)
	if err != nil || q1 == nil {
		t.Fatalf("first NextReviewQuestion failed: q=%+v err=%v", q1, err)
	}
	if _, err := store.RecordAttempt(storage.AttemptEntry{
		SessionID: s1.ID,
		StudentID: st2.ID,
		ConceptID: "arith.add.triple",
		Source:    "review",
		Question:  q1.Question,
		Answer:    "100",
		Expected:  "100",
		Correct:   true,
		Timestamp: now,
	}); err != nil {
		t.Fatal(err)
	}
	s2, err := store.CreateSession(st2.ID)
	if err != nil {
		t.Fatal(err)
	}
	q2, err := eng.NextReviewQuestion(s2.ID, st2.ID)
	if err != nil || q2 == nil {
		t.Fatalf("second NextReviewQuestion failed: q=%+v err=%v", q2, err)
	}
	if strings.TrimSpace(q2.Question) == strings.TrimSpace(q1.Question) {
		t.Fatalf("NextReviewQuestion repeated already-correct prompt %q", q1.Question)
	}
}

// TestGrade4CooldownRemedialSkipsDirectPlacementClearedPrereq verifies LIVE-01:
// after repeated misses and cooldown on arith.sub.zeros, directly placement-passed
// non-provisional prerequisites (arith.place.hundreds) are neither enqueued for
// remediation nor recommended ahead of genuine placement uncertainty (frac.ops.compare),
// while inferred provisional prerequisites (arith.sub.borrow) still remediate.
func TestGrade4CooldownRemedialSkipsDirectPlacementClearedPrereq(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	all.Register(reg)
	sols, err := solutions.Load(filepath.Join("..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatal(err)
	}
	reg.SetSolutions(sols)
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	eng := engine.New(store, dag, reg, nil, nil)
	st, err := eng.CreateStudent("LIVE-01 Recovery Routing")
	if err != nil {
		t.Fatal(err)
	}

	diagEng := diagnostic.NewEngine(dag, reg)
	diagSess := diagEng.StartWithPathFocus(
		[]*concepts.Concept{dag.Concept("arith.place.hundreds"), dag.Concept("arith.sub.zeros"), dag.Concept("frac.ops.compare")},
		[]string{"arith.sub.zeros"},
	)
	fracSeen := 0
	for step := 0; step < 8; step++ {
		_, cid, err := diagEng.NextQuestion(diagSess)
		if err != nil || cid == "" {
			if err != nil {
				t.Fatalf("NextQuestion step %d: %v", step, err)
			}
			break
		}
		switch cid {
		case "arith.place.hundreds":
			diagEng.RecordAnswerTimed(diagSess, cid, true, 17.0, 8.0)
		case "frac.ops.compare":
			diagEng.RecordAnswerTimed(diagSess, cid, fracSeen == 0, 9.0, 8.0)
			fracSeen++
		default:
			diagEng.RecordAnswerTimed(diagSess, cid, false, 12.0, 8.0)
		}
	}
	if err := eng.ApplyGoalResults(st.ID, diagSess); err != nil {
		t.Fatalf("ApplyGoalResults: %v", err)
	}
	if err := store.SetDiagnosticCompleted(st.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	allProg, err := eng.GetProgress(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	ph := allProg["arith.place.hundreds"]
	if ph == nil || !ph.PlacementSeeded || ph.IsProvisional || ph.Status != "PRACTICING" || ph.WeaknessScore >= 0.2 {
		t.Fatalf("expected directly placement-passed non-provisional arith.place.hundreds, got %+v", ph)
	}
	// Mark other placement-seeded prerequisite closure rows as cleared so only
	// arith.sub.zeros (cooled down), arith.sub.borrow (inferred provisional)
	// and frac.ops.compare (1/2 uncertain) compete.
	for cid, p := range allProg {
		if cid == "arith.sub.zeros" || cid == "arith.sub.borrow" || cid == "frac.ops.compare" || cid == "arith.place.hundreds" || p == nil || p.Status != "UNSEEN" {
			continue
		}
		p.Status, p.WeaknessScore, p.LastAttempted = "PRACTICING", 0.1, &now
		if err := store.UpsertProgress(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "arith.sub.borrow", Status: "PRACTICING",
		PlacementSeeded: true, IsProvisional: true, WeaknessScore: 0.1, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}

	// Four consecutive borrowing-across-zero misses on arith.sub.zeros trigger halt, remedial enqueue and daily cooldown.
	for i := 0; i < 4; i++ {
		eng.SetStudyAnchor(st.ID, "arith.sub.zeros", fmt.Sprintf("%d", 275-i))
		res, err := eng.SubmitStudyAnswerWithSubmission(st.ID, "arith.sub.zeros", fmt.Sprintf("%d", 375-i), 6.0, fmt.Sprintf("400 - %d = ?", 125+i), fmt.Sprintf("live01-sub-%d", i+1))
		if err != nil || res.Correct {
			t.Fatalf("miss %d unexpected: res=%+v err=%v", i+1, res, err)
		}
	}
	if err := eng.ProcessStudyEffects(st.ID, 50); err != nil {
		t.Fatalf("ProcessStudyEffects: %v", err)
	}
	rem, err := store.GetRemedialQueue(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	hasBorrow := false
	for _, cid := range rem {
		if cid == "arith.place.hundreds" {
			t.Fatalf("directly placement-passed arith.place.hundreds must not be enqueued: %v", rem)
		}
		hasBorrow = hasBorrow || cid == "arith.sub.borrow"
	}
	if !hasBorrow {
		t.Fatalf("expected inferred provisional arith.sub.borrow in remedial queue, got %v", rem)
	}
	for i, q := range []struct{ prompt, ans string }{{"52 - 17 = ?", "35"}, {"64 - 28 = ?", "36"}} {
		eng.SetStudyAnchor(st.ID, "arith.sub.borrow", q.ans)
		if res, err := eng.SubmitStudyAnswerWithSubmission(st.ID, "arith.sub.borrow", q.ans, 6.0, q.prompt, fmt.Sprintf("live01-borrow-%d", i+1)); err != nil || !res.Correct {
			t.Fatalf("borrow recovery %d unexpected: res=%+v err=%v", i+1, res, err)
		}
	}
	if err := eng.ProcessStudyEffects(st.ID, 50); err != nil {
		t.Fatalf("ProcessStudyEffects after borrow recovery: %v", err)
	}
	// Even with a pre-existing remedial_queue row, RecommendNext must skip arith.place.hundreds.
	if err := store.EnqueueRemedial(st.ID, "arith.place.hundreds"); err != nil {
		t.Fatal(err)
	}
	rec, err := eng.RecommendNext(st.ID, nil)
	if err != nil || rec.Primary == nil || rec.Primary.ConceptID != "frac.ops.compare" {
		t.Fatalf("expected RecommendNext to pick frac.ops.compare after cooldown recovery, got rec=%+v err=%v", rec.Primary, err)
	}
}

func TestGrade4Tier1PracticeQualityRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, regOff := newGrade4TestEngine(t, false)

	// T1-01: Shared sign-flip fallback never leaks the expected answer in Grade 4; flag-off unchanged.
	for _, tc := range []struct{ cid, q, exp, neg string }{
		{"arith.sub.borrow", `\(62 - 28 = ?\)`, "34", "-34"},
		{"arith.add.carry", `\(38 + 47 = ?\)`, "85", "-85"},
		{"arith.mult.tables", "What is 5 x 6?", "30", "-30"},
	} {
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.neg)
		if res.Correct || strings.Contains(res.Diagnosis, tc.exp) || !strings.Contains(res.Diagnosis, "opposite sign") {
			t.Fatalf("T1-01 sign-flip leak on %s: %+v", tc.cid, res)
		}
	}
	if off := engOff.GradeAnswerForQuestion("arith.mult.tables", "What is 5 x 6?", "30", "-30"); off.Correct || !strings.Contains(off.Diagnosis, "sign flipped") {
		t.Fatalf("T1-01 flag-off sign-flip changed unexpectedly: %+v", off)
	}

	// T1-02: Zero first-cue expected-answer leaks across arith.dec.intro, frac.ops.compare, frac.mixed.add, arith.add.four_digit KP 3.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{5}{100}\) as a decimal.`, "0.05", "0.5"); res.Correct || strings.Contains(res.Diagnosis, "0.05") || strings.Contains(res.Diagnosis, "Put a 0") || !strings.Contains(res.Diagnosis, "not 5 hundredths") || !strings.Contains(res.Diagnosis, "tenths place") {
		t.Fatalf("T1-02 dec.intro 0.05<-0.5 leaked or missed cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", `Write \(\frac{4}{10}\) as a decimal.`, "0.4", "0.04"); res.Correct || strings.Contains(res.Diagnosis, ": 0.4") || !strings.Contains(res.Diagnosis, "tenths place") {
		t.Fatalf("T1-02 dec.intro 0.4<-0.04 leaked or missed cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.05 as a fraction.", "5/100", "5/10"); res.Correct || strings.Contains(res.Diagnosis, "5/100") || !strings.Contains(res.Diagnosis, "denominator is 100") {
		t.Fatalf("T1-02 dec.intro 5/100<-5/10 leaked or missed cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.4? (enter a number)", "40", "4"); res.Correct || strings.Contains(res.Diagnosis, "40") || !strings.Contains(res.Diagnosis, "Multiply 4 by 10") {
		t.Fatalf("T1-02 dec.intro 40<-4 leaked or missed cue: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many tenths equal 0.40? (enter a number)", "4", "40"); res.Correct || strings.Contains(res.Diagnosis, "equal 4") || !strings.Contains(res.Diagnosis, "Divide 40 by 10") {
		t.Fatalf("T1-02 dec.intro 4<-40 leaked or missed cue: %+v", res)
	}
	for _, wrongSym := range []string{"<", ">"} {
		if res := eng.GradeAnswerForQuestion("frac.ops.compare", `Compare: \(\frac{3}{6} \_\_ \frac{5}{10}\) (enter <, = or >)`, "=", wrongSym); res.Correct || strings.Contains(res.Diagnosis, "(=)") || strings.Contains(strings.ToLower(res.Diagnosis), "both equal") || !strings.Contains(res.Diagnosis, "double each numerator in 3/6 and 5/10") {
			t.Fatalf("T1-02 frac.ops.compare equal halves (%s) leaked equality or missed doubling cue: %+v", wrongSym, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.ops.compare", `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`, "<", ">"); res.Correct || strings.Contains(res.Diagnosis, "less than") {
		t.Fatalf("T1-02 frac.ops.compare hundredths leaked verdict: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.ops.compare", `Compare: \(\frac{3}{5} \_\_ \frac{5}{8}\) (enter <, = or >)`, "<", ">"); res.Correct || strings.Contains(res.Diagnosis, "24/40") || !strings.Contains(res.Diagnosis, "denominator 40") {
		t.Fatalf("T1-02 frac.ops.compare LCM leaked scaled numerators: %+v", res)
	}
	qUnknownWhole := "Maya ate 2/3 of a fruit tart and Noah ate 3/5 of a different fruit tart. The tart sizes are not given. Who ate the larger amount of tart?\n\nA) Maya\n\nB) Noah\n\nC) Cannot tell without knowing both whole sizes\n\nD) Equal"
	if res := eng.GradeAnswerForQuestion("frac.ops.compare", qUnknownWhole, "Cannot tell without knowing both whole sizes", "A"); res.Correct || strings.Contains(strings.ToLower(res.Diagnosis), "cannot tell") {
		t.Fatalf("T1-02 frac.ops.compare unknown-whole leaked answer: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.ops.compare", `Compare: \(\frac{2}{3} \_\_ \frac{3}{4}\) (enter <, = or >)`, "<", "<="); res.Correct || !strings.Contains(res.Diagnosis, "single comparison symbol") {
		t.Fatalf("T1-02 frac.ops.compare <= dead-end: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{4}{5}\).`, "4 2/5", "3 2/5"); res.Correct || strings.Contains(res.Diagnosis, "= 4") || !strings.Contains(res.Diagnosis, "extra whole") {
		t.Fatalf("T1-02 frac.mixed.add uncarried whole leaked = 4: %+v", res)
	}
	qAdd4Est := "Round each number to the nearest hundred. About how much is 4875 + 2348 altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", qAdd4Est, "7200", "7223"); res.Correct || !strings.Contains(res.Diagnosis, "exact sum") || strings.Contains(res.Diagnosis, "4,900") {
		t.Fatalf("T1-02 arith.add.four_digit KP 3 exact-sum trap leaked or missed: %+v", res)
	}
	// Data 02 guard: when exact sum equals estimate, never call it a mistake.
	qAdd4EstEq := "Round each number to the nearest hundred. About how much is 1240 + 3460 altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", qAdd4EstEq, "4700", "4700"); !res.Correct || res.Diagnosis != "" {
		t.Fatalf("Data 02 exact==estimate must be accepted cleanly: %+v", res)
	}
	qAdd4EstCtrl := "Round each number to the nearest hundred. About how much is 1250 + 3400 altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", qAdd4EstCtrl, "4700", "4700"); !res.Correct {
		t.Fatalf("Data 02 1250+3400 estimate 4700 must be accepted: %+v", res)
	}

	// T1-03: Unfair story unit rejection (arith.dec.add), expression shortcut (arith.dec.intro KP 2) and fundraiser currency (arith.sub.zeros).
	qRain := "A rain gauge collects 7/10 inch of rain in the morning and 55/100 inch in the afternoon. How much rain did the gauge collect altogether? Write your answer as a fraction."
	for _, valid := range []string{"125/100", "125/100 inches", "125/100 in.", "1 25/100 inch"} {
		if res := eng.GradeAnswerForQuestion("arith.dec.add", qRain, "125/100", valid); !res.Correct {
			t.Fatalf("T1-03a dec.add rain story must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qRain, "125/100", "125/100 meters"); res.Correct {
		t.Fatalf("T1-03a dec.add rain story must reject mismatched unit meters: %+v", res)
	}
	qRibbon := "A lantern ribbon has a 7/10-meter strip joined to a 55/100-meter strip. What is the total length of the ribbon, in meters? Write your answer as a fraction."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qRibbon, "125/100", "1 25/100 meters"); !res.Correct {
		t.Fatalf("T1-03a dec.add meter story must accept meters: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qRibbon, "125/100", "125/100 km"); res.Correct {
		t.Fatalf("T1-03a dec.add meter story must reject mismatched unit km: %+v", res)
	}
	qRunner := "A trail runner covers 7/10 kilometer before resting and 55/100 kilometer after resting. What total distance did the runner cover, in kilometers? Write your answer as a fraction."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qRunner, "125/100", "125/100 km"); !res.Correct {
		t.Fatalf("T1-03a dec.add kilometer story must accept km: %+v", res)
	}
	for _, expr := range []string{"4*10", "40+0"} {
		if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.4? (enter a number)", "40", expr); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
			t.Fatalf("T1-03b dec.intro must block expression %q: %+v", expr, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many tenths equal 0.40? (enter a number)", "4", "40/10"); res.Correct || !strings.Contains(res.Feedback, "whole number") {
		t.Fatalf("T1-03b dec.intro must reject fraction/division 40/10: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many tenths equal 0.40? (enter a number)", "4", "40-36"); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T1-03b dec.intro must block expression 40-36: %+v", res)
	}
	qFund := "A fundraiser has a goal of 3,000 dollars and has raised 1,458 dollars. How many dollars are still needed?"
	for _, valid := range []string{"1542", "1,542", "$1,542", "1,542 dollars", "$1542", "1542 dollars"} {
		if res := eng.GradeAnswerForQuestion("arith.sub.zeros", qFund, "1542", valid); !res.Correct {
			t.Fatalf("T1-03c sub.zeros fundraiser must accept %q: %+v", valid, res)
		}
	}

	// T1-04a + Data 03: arith.sub.borrow Grade 4 stays strictly 2-digit across high Difficulty, excludes worked/ThinkPrompt,
	// mixes KP 1 no-trade contrasts while KP 0 stays 100% borrow; flag-off unchanged.
	kp1NoTrade, kp1Borrow := 0, 0
	for i := 0; i < 200; i++ {
		pHigh, err := reg.GenerateContext("arith.sub.borrow", generator.GeneratorContext{Difficulty: 1.0, Seed: int64(81000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		aVal, _ := strconv.Atoi(pHigh.Facts["a"])
		bVal, _ := strconv.Atoi(pHigh.Facts["b"])
		if aVal < 20 || aVal > 99 || bVal < 10 || bVal >= aVal {
			t.Fatalf("T1-04a sub.borrow KP 0 overflowed 2-digit bounds at diff=1.0: %d - %d", aVal, bVal)
		}
		if (aVal == 52 && bVal == 27) || (aVal == 61 && bVal == 28) {
			t.Fatalf("T1-04a sub.borrow leaked worked/ThinkPrompt pair: %d - %d", aVal, bVal)
		}
		if aVal%10 >= bVal%10 {
			t.Fatalf("T1-04a sub.borrow KP 0 must always require a trade: %d - %d", aVal, bVal)
		}
		pKP1, err := reg.GenerateContext("arith.sub.borrow", generator.GeneratorContext{Difficulty: 0.8, KPOrdinal: 1, Seed: int64(82000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(pKP1.Facts["a"])
		b1, _ := strconv.Atoi(pKP1.Facts["b"])
		if a1 < 20 || a1 > 99 {
			t.Fatalf("T1-04a sub.borrow KP 1 overflowed 2-digit bounds: %d - %d", a1, b1)
		}
		if pKP1.Facts["needs_trade"] == "false" {
			kp1NoTrade++
		} else {
			kp1Borrow++
		}
	}
	if kp1NoTrade < 20 || kp1Borrow < 100 {
		t.Fatalf("T1-04a sub.borrow KP 1 no-trade contrast balance unexpected: noTrade=%d borrow=%d", kp1NoTrade, kp1Borrow)
	}
	if pOff, err := regOff.GenerateContext("arith.sub.borrow", generator.GeneratorContext{Difficulty: 0.5, Seed: 81000}); err != nil || !strings.Contains(strings.ToLower(pOff.Explanation), "borrowing") {
		t.Fatalf("T1-04a flag-off sub.borrow changed unexpectedly: err=%v p=%+v", err, pOff)
	}

	// T1-04b + Data 01: arith.dec.add KP 1 bounded to 1..19 (<= 200/100) with both proper and 1-to-2-whole,
	// and legacy saved 290/100 and 590/100 items still grade cleanly.
	kp1Proper, kp1Improper := 0, 0
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{KPOrdinal: 1, Seed: int64(83000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		aVal, _ := strconv.Atoi(p.Facts["a"])
		if aVal < 1 || aVal > 19 || aVal == 10 {
			t.Fatalf("T1-04b dec.add KP 1 a=%d exceeds 2-whole hundred-grid capacity: %q", aVal, p.Question)
		}
		if aVal < 10 {
			kp1Proper++
		} else {
			kp1Improper++
		}
	}
	if kp1Proper < 80 || kp1Improper < 40 {
		t.Fatalf("T1-04b dec.add KP 1 proper/improper mix unexpected: proper=%d improper=%d", kp1Proper, kp1Improper)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Write 29/10 as an equivalent fraction with denominator 100.", "290/100", "290/100"); !res.Correct {
		t.Fatalf("Data 01 legacy 290/100 must still grade: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Write 590/100 as an equivalent fraction with denominator 10.", "59/10", "59/10"); !res.Correct {
		t.Fatalf("Data 01 legacy 590/100 must still grade: %+v", res)
	}

	// T1-05 + Data 03: arith.add.carry, arith.sub.borrow, frac.mixed.convert, arith.dec.intro, arith.dec.add, frac.mixed.add/sub, arith.sub.zeros, arith.add.four_digit.
	if res := eng.GradeAnswerForQuestion("arith.add.carry", `\(67 + 18 = ?\)`, "85", "75"); res.Correct || !strings.Contains(res.Diagnosis, "trade 10 ones for 1 ten") {
		t.Fatalf("Data 03 add.carry 67+18->75 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.add.carry", `\(38 + 47 = ?\)`, "85", "715"); res.Correct || !strings.Contains(res.Diagnosis, "ones digit") {
		t.Fatalf("T1-05 add.carry unregrouped 715 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.add.carry", `\(24 + 35 = ?\)`, "59", "69"); res.Correct || !strings.Contains(res.Diagnosis, "no extra ten") {
		t.Fatalf("T1-05 add.carry blind carry on no-trade cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.borrow", `\(41 - 33 = ?\)`, "8", "18"); res.Correct || !strings.Contains(res.Diagnosis, "reduces 4 tens by 1") {
		t.Fatalf("Data 03 sub.borrow 41-33->18 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.borrow", `\(62 - 28 = ?\)`, "34", "46"); res.Correct || !strings.Contains(res.Diagnosis, "Trade 1 ten") {
		t.Fatalf("T1-05 sub.borrow reversal 46 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.borrow", `\(58 - 23 = ?\)`, "35", "25"); res.Correct || !strings.Contains(res.Diagnosis, "no trade") {
		t.Fatalf("T1-05 sub.borrow no-trade contrast cue missing: %+v", res)
	}
	qConv1 := `Convert \(3 \frac{2}{5}\) to an improper fraction.`
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv1, "17/5", "17"); res.Correct || !strings.Contains(res.Diagnosis, "right numerator") || !strings.Contains(res.Diagnosis, "denominator 5") {
		t.Fatalf("T1-05 frac.mixed.convert bare numerator 17 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv1, "17/5", "11/5"); res.Correct || !strings.Contains(res.Diagnosis, "not by the numerator") {
		t.Fatalf("T1-05 frac.mixed.convert w*n+d cue missing: %+v", res)
	}
	qConv2 := `Convert \(\frac{13}{5}\) to a mixed number.`
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv2, "2 3/5", "2 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "denominator 5") {
		t.Fatalf("T1-05 frac.mixed.convert 2 R 3 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv2, "2 3/5", "3 2/5"); res.Correct || !strings.Contains(res.Diagnosis, "whole count") {
		t.Fatalf("T1-05 frac.mixed.convert swapped 3 2/5 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.47 as a fraction.", "47/100", "47/10"); res.Correct || !strings.Contains(res.Diagnosis, "denominator is 100") {
		t.Fatalf("T1-05 dec.intro 47/10 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.4? (enter a number)", "40", "0.40"); res.Correct || !strings.Contains(res.Diagnosis, "whole number") {
		t.Fatalf("T1-05 dec.intro 0.40 form cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 7/10 + 45/100. Write your answer as a fraction.", "115/100", "1 15/10"); res.Correct || !strings.Contains(res.Diagnosis, "keep denominator 100") {
		t.Fatalf("T1-05 dec.add wrong mixed 1 15/10 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 3/10 + 14/100. Write your answer as a fraction.", "44/100", "0.44"); res.Correct || res.Diagnosis != res.Feedback {
		t.Fatalf("T1-05 dec.add decimal feedback/diagnosis must align for UI dedup: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{4}{5}\).`, "4 2/5", "4 7/5"); res.Correct || !strings.Contains(res.Diagnosis, "subtract 5 from 7") {
		t.Fatalf("T1-05 frac.mixed.add 4 7/5 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.add", `Add the mixed numbers \(2 \frac{3}{5} + 1 \frac{2}{5}\).`, "4", "3"); res.Correct || !strings.Contains(res.Diagnosis, "1 extra whole") {
		t.Fatalf("T1-05 frac.mixed.add exact-whole dropped carry 3 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", `Subtract the mixed numbers \(3 \frac{1}{5} - 2 \frac{3}{5}\).`, "3/5", "2/5"); res.Correct || !strings.Contains(res.Diagnosis, "Trade 1 whole") {
		t.Fatalf("T1-05 frac.mixed.sub proper-fraction boundary 2/5 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.sub", `Subtract the mixed numbers \(5 \frac{1}{8} - 2 \frac{5}{8}\).`, "2 4/8", "3 1/2"); res.Correct || !strings.Contains(res.Diagnosis, "Trade 1 whole") {
		t.Fatalf("T1-05 frac.mixed.sub simplified wrong mixed 3 1/2 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 400 minus 158?", "242", "1242"); res.Correct || !strings.Contains(res.Diagnosis, "number of digits") {
		t.Fatalf("T1-05 sub.zeros extra leading digit 1242 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.zeros", "What is 502,400 - 168,735?", "333665", "466335"); res.Correct || !strings.Contains(res.Diagnosis, "reversed the digits") {
		t.Fatalf("T1-05 sub.zeros 6-digit flip-digits cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.add.four_digit", "What is 4,512 + 2,348?", "6860", "2164"); res.Correct || !strings.Contains(res.Diagnosis, "instead of subtracting") {
		t.Fatalf("T1-05 add.four_digit |a-b| subtraction cue missing: %+v", res)
	}

	// T1-07 (Data 02): arith.add.four_digit KP 2 generates all 0/1/2/3 trades (incl. propagated carries)
	// and KP 3 generates exact hundreds (00) and midpoint boundaries (49/50/51).
	seenTrades := map[string]int{}
	seenExactH, seenMid50, seen49, seen51 := 0, 0, 0, 0
	for i := 0; i < 240; i++ {
		p2, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(84000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		seenTrades[p2.Answer]++
		p3, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(85000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		b3, _ := strconv.Atoi(p3.Facts["b"])
		for _, v := range []int{a3 % 100, b3 % 100} {
			switch v {
			case 0:
				seenExactH++
			case 49:
				seen49++
			case 50:
				seenMid50++
			case 51:
				seen51++
			}
		}
	}
	for _, k := range []string{"0", "1", "2", "3"} {
		if seenTrades[k] < 20 {
			t.Fatalf("Data 02 add.four_digit KP 2 missing trade count %s: %v", k, seenTrades)
		}
	}
	if seenExactH < 10 || seenMid50 < 10 || seen49 < 10 || seen51 < 10 {
		t.Fatalf("Data 02 add.four_digit KP 3 missing boundary endings: 00=%d 49=%d 50=%d 51=%d", seenExactH, seen49, seenMid50, seen51)
	}

	// T1-08 (Data 04): arith.dec.add KP 3 generates exact 100/100 in both orders and gives clean form guidance on "1".
	exactTenthsFirst, exactHundFirst := 0, 0
	for i := 0; i < 240; i++ {
		p, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(86000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["exact_one"] == "true" {
			if p.Answer != "100/100" {
				t.Fatalf("Data 04 exact_one expected 100/100, got %+v", p)
			}
			idx10 := strings.Index(p.Question, "/10")
			idx100 := strings.Index(p.Question, "/100")
			if idx10 >= 0 && idx100 >= 0 && idx10 < idx100 {
				exactTenthsFirst++
			} else {
				exactHundFirst++
			}
		}
	}
	if exactTenthsFirst < 5 || exactHundFirst < 5 {
		t.Fatalf("Data 04 dec.add KP 3 exact-whole 100/100 missing in either order: tFirst=%d hFirst=%d", exactTenthsFirst, exactHundFirst)
	}
	qExactOne := "Add: 4/10 + 60/100. Write your answer as a fraction."
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qExactOne, "100/100", "100/100"); !res.Correct {
		t.Fatalf("Data 04 4/10+60/100 must accept 100/100: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qExactOne, "100/100", "64/110"); res.Correct || !strings.Contains(res.Diagnosis, "different-sized pieces") {
		t.Fatalf("Data 04 64/110 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qExactOne, "100/100", "64/100"); res.Correct || !strings.Contains(res.Diagnosis, "different-sized pieces") {
		t.Fatalf("Data 04 64/100 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", qExactOne, "100/100", "1"); res.Correct || !strings.Contains(res.Feedback, "equals 1 whole") || strings.Contains(res.Feedback, "100/100") || res.Diagnosis != res.Feedback {
		t.Fatalf("Data 04 whole-number 1 form guidance unexpected: %+v", res)
	}

	// Reviewer Must-Fix & Minor controls:
	// (a) KP 1 mixed-number entry on arith.dec.add must never coach "Keep denominator 100" when denominator 10 is asked.
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Write 110/100 as an equivalent fraction with denominator 10.", "11/10", "1 1/10"); res.Correct || !strings.Contains(res.Diagnosis, "denominator 10, not a mixed number") {
		t.Fatalf("KP 1 mixed-number coaching mismatch on denominator 10: %+v", res)
	}
	// (b) Unary minus on arith.dec.intro KP 2 routes to sign-flip diagnosis rather than "Finish the calculation"; fraction 40/100 matches form cue.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.4? (enter a number)", "40", "-40"); res.Correct || strings.Contains(res.Feedback, "Finish the calculation") || !strings.Contains(res.Diagnosis, "opposite sign") {
		t.Fatalf("dec.intro KP 2 unary -40 unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "How many hundredths equal 0.4? (enter a number)", "40", "40/100"); res.Correct || strings.Contains(res.Feedback, "Finish the calculation") || !strings.Contains(res.Feedback, "whole number") {
		t.Fatalf("dec.intro KP 2 fraction 40/100 unexpected: %+v", res)
	}
	// (c) frac.mixed.convert plain prompt guard (no "0 by 0") and singular "1 whole".
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", "Convert 13/5 to a mixed number.", "2 3/5", "3 2/5"); res.Correct || strings.Contains(res.Diagnosis, "0 by 0") || !strings.Contains(res.Diagnosis, "13 by 5") {
		t.Fatalf("frac.mixed.convert plain prompt unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", `Convert \(1 \frac{2}{5}\) to an improper fraction.`, "7/5", "5/5"); res.Correct || strings.Contains(res.Diagnosis, "1 wholes") || !strings.Contains(res.Diagnosis, "1 whole") {
		t.Fatalf("frac.mixed.convert singular 1 whole unexpected: %+v", res)
	}
	// (d) arith.sub.zeros dollar-formatted miss diagnosis + MathLive \$ acceptance.
	if res := eng.GradeAnswerForQuestion("arith.sub.zeros", qFund, "1542", `\$1,542`); !res.Correct {
		t.Fatalf("sub.zeros MathLive escaped dollar must be accepted: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.zeros", qFund, "1542", "$4,458"); res.Correct || !strings.Contains(res.Diagnosis, "4458 is the sum") {
		t.Fatalf("sub.zeros dollar-formatted sum miss diagnosis missing: %+v", res)
	}
	// (e) arith.sub.borrow ambiguous onesB-onesA==5 collision and singular "1 one".
	if res := eng.GradeAnswerForQuestion("arith.sub.borrow", `\(63 - 28 = ?\)`, "35", "45"); res.Correct || strings.Contains(res.Diagnosis, "instead of subtracting") || !strings.Contains(res.Diagnosis, "reducing 6 tens by 1") {
		t.Fatalf("sub.borrow ambiguous 63-28->45 must stay neutral: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.borrow", `\(41 - 33 = ?\)`, "8", "12"); res.Correct || strings.Contains(res.Diagnosis, "1 ones") || !strings.Contains(res.Diagnosis, "1 one") {
		t.Fatalf("sub.borrow singular 1 one unexpected: %+v", res)
	}

	// 7338ce95 Codex + fourth-grade teacher HOLD contrasts:
	// (1) arith.dec.add mixed-number cues distinguish below, exactly and above 1 whole (never assuming a trade on 64/100).
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 4/10 + 24/100. Write your answer as a fraction.", "64/100", "1 4/10"); res.Correct || strings.Contains(res.Diagnosis, "after trading") || !strings.Contains(res.Diagnosis, "whether there are 100 hundredths") {
		t.Fatalf("HOLD-1 dec.add below-1 mixed cue falsely assumed trade: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 4/10 + 60/100. Write your answer as a fraction.", "100/100", "1 4/10"); res.Correct || strings.Contains(res.Diagnosis, "after trading") || !strings.Contains(res.Diagnosis, "whether any hundredths are left over") {
		t.Fatalf("HOLD-1 dec.add exact-1 mixed cue unexpected: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.add", "Add: 4/10 + 84/100. Write your answer as a fraction.", "124/100", "1 4/10"); res.Correct || !strings.Contains(res.Diagnosis, "keep denominator 100") {
		t.Fatalf("HOLD-1 dec.add above-1 mixed cue unexpected: %+v", res)
	}
	// (3) frac.mixed.convert Q R r validates division arithmetic and remainder bounds before affirming.
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv2, "2 3/5", "3 R 2"); res.Correct || strings.Contains(res.Diagnosis, "You already divided") || !strings.Contains(res.Diagnosis, "3 x 5 + 2 = 17, not 13") {
		t.Fatalf("HOLD-3 frac.mixed.convert 3 R 2 must not affirm wrong division: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv2, "2 3/5", "2 R 6"); res.Correct || strings.Contains(res.Diagnosis, "You already divided") || !strings.Contains(res.Diagnosis, "smaller than the denominator 5") {
		t.Fatalf("HOLD-3 frac.mixed.convert 2 R 6 must reject remainder >= divisor: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.mixed.convert", qConv2, "2 3/5", "2 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "You already divided") || !strings.Contains(res.Diagnosis, "denominator 5") {
		t.Fatalf("HOLD-3 frac.mixed.convert valid 2 R 3 must preserve format guidance: %+v", res)
	}
	// (4) arith.dec.intro 3.47 answered 3 47/10 gets place-value diagnosis while strict grading still rejects it.
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 3.47 as a mixed number.", "3 47/100", "3 47/10"); res.Correct || !strings.Contains(res.Diagnosis, "3.47 has two digits after the decimal point (hundredths), so the denominator is 100, not 10.") {
		t.Fatalf("HOLD-4 dec.intro 3.47 <- 3 47/10 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.intro", "Write 0.47 as a fraction.", "47/100", "47/10"); res.Correct || !strings.Contains(res.Diagnosis, "0.47 has two digits after the decimal point (hundredths), so the denominator is 100, not 10.") {
		t.Fatalf("HOLD-4 dec.intro 0.47 <- 47/10 contrast cue missing: %+v", res)
	}
	// (5) arith.dec.add KP 3 trailing-zero hundredths numerators appear below, equal to and above 100/100
	// across both orders and both story and bare items (destroying the ends-in-0 -> 100/100 shortcut).
	tzBelow, tzEqual, tzAbove := 0, 0, 0
	tzBelowTF, tzBelowHF, tzAboveTF, tzAboveHF := 0, 0, 0, 0
	tzNonEqBare, tzNonEqStory := 0, 0
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(87000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		bVal, _ := strconv.Atoi(p.Facts["b"])
		sumVal, _ := strconv.Atoi(p.Facts["sum_num"])
		if bVal%10 != 0 {
			continue
		}
		idx10 := strings.Index(p.Question, "/10")
		idx100 := strings.Index(p.Question, "/100")
		isTF := idx10 >= 0 && idx100 >= 0 && idx10 < idx100
		switch {
		case sumVal < 100:
			tzBelow++
			if isTF {
				tzBelowTF++
			} else {
				tzBelowHF++
			}
		case sumVal == 100:
			tzEqual++
		default:
			tzAbove++
			if isTF {
				tzAboveTF++
			} else {
				tzAboveHF++
			}
		}
		if sumVal != 100 {
			if p.Facts["kind"] == "add_cross_one_bare" {
				tzNonEqBare++
			} else {
				tzNonEqStory++
			}
		}
	}
	if tzBelow < 20 || tzEqual < 50 || tzAbove < 40 || tzBelowTF < 5 || tzBelowHF < 5 || tzAboveTF < 10 || tzAboveHF < 10 || tzNonEqBare < 15 || tzNonEqStory < 30 {
		t.Fatalf("HOLD-5 dec.add KP 3 trailing-zero distribution still predictive: below=%d(tf=%d,hf=%d) eq=%d above=%d(tf=%d,hf=%d) bare=%d story=%d",
			tzBelow, tzBelowTF, tzBelowHF, tzEqual, tzAbove, tzAboveTF, tzAboveHF, tzNonEqBare, tzNonEqStory)
	}
}

func TestGrade4Tier2PracticeQualityRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, regOff := newGrade4TestEngine(t, false)

	// T2-02: Currency forms on arith.word.multi_step (and non-money $ guard),
	// matching story units on arith.mult.triple / arith.mult.two_by_two and ASCII "24 x 16" blocking.
	qBudget := `A club budget has \$200. The club buys 2 helmets at \$15 each and 3 vests at \$20 each. How many dollars are left in the budget? (enter a number)`
	for _, valid := range []string{"110", "$110", `\$110`, "110 dollars", "$110.00", "$110 dollars"} {
		if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudget, "110", valid); !res.Correct {
			t.Fatalf("T2-02 multi_step budget must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qBudget, "110", "90 dollars"); res.Correct || !strings.Contains(res.Diagnosis, "total amount spent") {
		t.Fatalf("T2-02 multi_step dollar-formatted miss cue missing: %+v", res)
	}
	qVests := "A ferry packs 4 crates with 12 life vests in each, then hands out 9 life vests. How many life vests remain? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qVests, "39", "$39"); res.Correct {
		t.Fatalf("T2-02 multi_step non-money story must reject $39: %+v", res)
	}
	qFerry := "A ferry makes 4 trips and carries 1,208 passengers on each trip. How many passengers is that in all? (enter a number)"
	for _, valid := range []string{"4832", "4,832", "4832 passengers", "4,832 passengers"} {
		if res := eng.GradeAnswerForQuestion("arith.mult.triple", qFerry, "4832", valid); !res.Correct {
			t.Fatalf("T2-02 mult.triple story must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", qFerry, "4832", "4832 lanterns"); res.Correct {
		t.Fatalf("T2-02 mult.triple story must reject mismatched unit lanterns: %+v", res)
	}
	qLanterns := "A workshop packs 34 crates with 28 lanterns in each crate. How many lanterns are there in total? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qLanterns, "952", "952 lanterns"); !res.Correct {
		t.Fatalf("T2-02 mult.two_by_two KP 2 must accept matching unit lanterns: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qLanterns, "952", "952 passengers"); res.Correct {
		t.Fatalf("T2-02 mult.two_by_two KP 2 must reject mismatched unit passengers: %+v", res)
	}
	qEstLanterns := "A workshop packs 37 crates with 24 lanterns in each crate. Round each factor to the nearest ten to estimate the total number of lanterns. (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEstLanterns, "800", "800 lanterns"); !res.Correct {
		t.Fatalf("T2-02 mult.two_by_two KP 3 must accept matching unit lanterns: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 24 x 16? (enter a number)", "384", "24 x 16"); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T2-02 ASCII 24 x 16 expression must give form cue: %+v", res)
	}

	// T2-03: arith.div.partial_quotients diagnoses + unscaffolded KP 0 + KP 3 no parenthesized product giveaway.
	qPQ1 := "Divide 117 by 6 using partial quotients. What is the whole-number quotient? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1, "19", "19 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "without R") {
		t.Fatalf("T2-03 partial_quotients KP 1 19 R 3 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1, "19", "10"); res.Correct || !strings.Contains(res.Diagnosis, "first tens chunk") {
		t.Fatalf("T2-03 partial_quotients KP 1 tens-only cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1, "19", "9"); res.Correct || !strings.Contains(res.Diagnosis, "9 groups of 6 is 54") || strings.Contains(res.Diagnosis, "you took out") || strings.Contains(res.Diagnosis, "19") {
		t.Fatalf("T2-03 partial_quotients unscaffolded KP 1 9 must avoid unobserved attribution and leak: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1, "19", "3"); res.Correct || !strings.Contains(res.Diagnosis, "leftover remainder") {
		t.Fatalf("T2-03 partial_quotients KP 1 bare-remainder cue missing: %+v", res)
	}
	// Ambiguous ones-digit == remainder contrast on unscaffolded 74 / 6 = 12 R 2.
	qPQ1Amb := "Divide 74 by 6 using partial quotients. What is the whole-number quotient? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1Amb, "12", "2"); res.Correct || !strings.Contains(res.Diagnosis, "Are you counting full groups or leftovers?") || strings.Contains(res.Diagnosis, "you took out") || strings.Contains(res.Diagnosis, "12") {
		t.Fatalf("T2-03 partial_quotients unscaffolded ambiguous 74/6<-2 must stay neutral without unobserved attribution: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1Amb, "12", "12"); !res.Correct {
		t.Fatalf("T2-03 partial_quotients 74/6<-12 must be accepted: %+v", res)
	}
	// Scaffolded KP 1 prompt that explicitly supplies the first step.
	qPQ1Scaf := "To divide 117 by 6 using partial quotients, first take away 10 groups of 6 (60), leaving 57. How many total groups of 6 fit in 117? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1Scaf, "19", "9"); res.Correct || !strings.Contains(res.Diagnosis, "already took out 10 groups of 6") || strings.Contains(res.Diagnosis, "you took out") || strings.Contains(res.Diagnosis, "19") {
		t.Fatalf("T2-03 partial_quotients scaffolded KP 1 9 cue mismatch: %+v", res)
	}
	qPQ1ScafAmb := "To divide 74 by 6 using partial quotients, first take away 10 groups of 6 (60), leaving 14. How many total groups of 6 fit in 74? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ1ScafAmb, "12", "2"); res.Correct || !strings.Contains(res.Diagnosis, "Are you counting full groups or leftovers?") || !strings.Contains(res.Diagnosis, "10 groups already taken out") || strings.Contains(res.Diagnosis, "12") {
		t.Fatalf("T2-03 partial_quotients scaffolded ambiguous 74/6<-2 cue mismatch: %+v", res)
	}
	qPQ2 := "Using partial quotients to divide 117 by 6, what is the remainder after taking out all full groups of 6? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ2, "3", "6"); res.Correct || !strings.Contains(res.Diagnosis, "smaller than 6") {
		t.Fatalf("T2-03 partial_quotients KP 2 rem>=div cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ2, "3", "19"); res.Correct || !strings.Contains(res.Diagnosis, "whole-number quotient") {
		t.Fatalf("T2-03 partial_quotients KP 2 quotient cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ2, "3", "57"); res.Correct || !strings.Contains(res.Diagnosis, "first 10 groups") {
		t.Fatalf("T2-03 partial_quotients KP 2 leftover cue missing: %+v", res)
	}
	// Remainder 1 answered 0 must not leak 1 via "1 away".
	qPQ2Rem1 := "Using partial quotients to divide 49 by 4, what is the remainder after taking out all full groups of 4? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ2Rem1, "1", "0"); res.Correct || strings.Contains(res.Diagnosis, "1 away") {
		t.Fatalf("T2-03 partial_quotients KP 2 rem=1<-0 must not leak via 1 away: %+v", res)
	}
	qPQ3 := "Start with 117. Take out 10 groups of 6. How much is left to divide? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ3, "57", "60"); res.Correct || !strings.Contains(res.Diagnosis, "amount taken out") {
		t.Fatalf("T2-03 partial_quotients KP 3 removed-chunk cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.partial_quotients", qPQ3, "57", "177"); res.Correct || !strings.Contains(res.Diagnosis, "adds instead") {
		t.Fatalf("T2-03 partial_quotients KP 3 sum cue missing: %+v", res)
	}
	for i := 0; i < 60; i++ {
		p0, err := reg.GenerateContext("arith.div.partial_quotients", generator.GeneratorContext{KPOrdinal: 0, Seed: int64(91000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p0.Question, "first take away") || strings.Contains(p0.Question, "How much is left to divide?") {
			t.Fatalf("T2-03 partial_quotients KP 0 leaked scaffolded prompt: %q", p0.Question)
		}
		p3, err := reg.GenerateContext("arith.div.partial_quotients", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(91100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(p3.Question, " (enter a number)") {
			t.Fatalf("T2-03 partial_quotients KP 3 missing expected '(enter a number)' suffix: %q", p3.Question)
		}
		body := strings.TrimSuffix(p3.Question, " (enter a number)")
		if strings.ContainsAny(body, "()") {
			t.Fatalf("T2-03 partial_quotients KP 3 body still leaks parenthesized giveaway: %q", p3.Question)
		}
	}

	// T2-04: arith.div.long KP 4 wrong-quotient arithmetic check, KP 1-3 a+b / hundreds+tens / hundreds-zero wording.
	qDivRem := "Divide 419 by 4. Write the quotient and remainder using the letter R."
	if res := eng.GradeAnswerForQuestion("arith.div.long", qDivRem, "104 R 3", "103 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "103 x 4 + 3 = 415, not 419") {
		t.Fatalf("T2-04 div.long KP 4 103 R 3 arithmetic check missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", qDivRem, "104 R 3", "100 R 3"); res.Correct || !strings.Contains(res.Diagnosis, "hundreds chunk") {
		t.Fatalf("T2-04 div.long KP 4 100 R 3 lead-chunk cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 536 ÷ 4? (enter a number)", "134", "130"); res.Correct || !strings.Contains(res.Diagnosis, "Keep dividing the remaining 16 by 4") {
		t.Fatalf("T2-04 div.long KP 1 hundreds+tens stop cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 536 ÷ 4? (enter a number)", "134", "540"); res.Correct || !strings.Contains(res.Diagnosis, "instead of adding") {
		t.Fatalf("T2-04 div.long a+b cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.long", "What is 4,028 ÷ 4? (enter a number)", "1007", "107"); res.Correct || !strings.Contains(res.Diagnosis, "100 groups of 4") {
		t.Fatalf("T2-04 div.long hundreds-place zero should say 100 groups: %+v", res)
	}

	// T2-05: Dead-end diagnoses across area_model, two_by_two, triple, comparison and multi_step.
	qAM1 := "To multiply 27 x 14 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 27 by the ones part of 14? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAM1, "80", "378"); res.Correct || !strings.Contains(res.Diagnosis, "full product") {
		t.Fatalf("T2-05 area_model KP 1 full-product cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAM1, "80", "70"); res.Correct || !strings.Contains(res.Diagnosis, "different box") {
		t.Fatalf("T2-05 area_model KP 1 wrong-box cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.area_model", qAM1, "80", "24"); res.Correct || !strings.Contains(res.Diagnosis, "rather than adding") {
		t.Fatalf("T2-05 area_model KP 1 added-parts cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 24 x 16? (enter a number)", "384", "168"); res.Correct || !strings.Contains(res.Diagnosis, "1 ten means multiplying by 10") {
		t.Fatalf("T2-05 two_by_two missing tens-row zero 168 singular cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 24 x 16? (enter a number)", "384", "96"); res.Correct || !strings.Contains(res.Diagnosis, "2 tens means multiplying by 20") {
		t.Fatalf("T2-05 two_by_two missing tens-row zero (swapped factor) 96 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 34 x 28? (enter a number)", "952", "196"); res.Correct || !strings.Contains(res.Diagnosis, "3 tens means multiplying by 30") {
		t.Fatalf("T2-05 two_by_two missing tens-row zero (swapped factor) 196 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", "What is 24 x 16? (enter a number)", "384", "40"); res.Correct || !strings.Contains(res.Diagnosis, "multiplication") {
		t.Fatalf("T2-05 two_by_two added factors 40 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEstLanterns, "800", "80"); res.Correct || !strings.Contains(res.Diagnosis, "place-value zeros") {
		t.Fatalf("T2-05 two_by_two KP 3 dropped zero 80 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEstLanterns, "800", "600"); res.Correct || !strings.Contains(res.Diagnosis, "ones digit when rounding") {
		t.Fatalf("T2-05 two_by_two KP 3 wrong-direction rounding 600 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEstLanterns, "800", "900"); res.Correct || !strings.Contains(res.Diagnosis, "ones digit when rounding") {
		t.Fatalf("T2-05 two_by_two KP 3 opposite-direction rounding 900 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.two_by_two", qEstLanterns, "800", "960"); res.Correct || !strings.Contains(res.Diagnosis, "Round BOTH factors") {
		t.Fatalf("T2-05 two_by_two KP 3 single-factor rounding 960 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 347 × 4? (enter a number)", "1388", "1368"); res.Correct || !strings.Contains(res.Diagnosis, "tens column") {
		t.Fatalf("T2-05 mult.triple non-zero carry 1368 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.triple", "What is 308 × 6? (enter a number)", "1848", "18048"); res.Correct || !strings.Contains(res.Diagnosis, "extra 0") {
		t.Fatalf("T2-05 mult.triple 308x6->18048 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", "Jar A holds 36 shells and Jar B holds 9 shells. How many times as many shells does Jar A hold as Jar B? (enter a number)", "4", "324"); res.Correct || !strings.Contains(res.Diagnosis, "divide") {
		t.Fatalf("T2-05 word.comparison find_mult 324 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.comparison", "Jar A holds 36 shells and Jar B holds 9 shells. How many more shells does Jar A hold than Jar B? (enter a number)", "27", "45"); res.Correct || !strings.Contains(res.Diagnosis, "subtract") {
		t.Fatalf("T2-05 word.comparison add_diff 45 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", qVests, "39", "7"); res.Correct || !strings.Contains(res.Diagnosis, "multiply 4 x 12") {
		t.Fatalf("T2-05 word.multi_step mul_sub 7 cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.word.multi_step", "Two boats bring 29 fish and 18 fish. Crew members pack 6 fish into each crate. How many crates are needed to pack ALL of the fish?", "8", "5"); res.Correct || !strings.Contains(res.Diagnosis, "leftover number of fish") {
		t.Fatalf("T2-05 word.multi_step crates bare remainder 5 cue missing: %+v", res)
	}

	// T2-06: two_by_two KP 3 midpoint ties (ones==5), mult.triple trailing-zero factors and flag-off parity.
	seenMid5 := 0
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(92000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		aVal, _ := strconv.Atoi(p.Facts["a"])
		bVal, _ := strconv.Atoi(p.Facts["b"])
		if aVal%10 == 5 || bVal%10 == 5 {
			seenMid5++
		}
	}
	if seenMid5 < 10 {
		t.Fatalf("T2-06 two_by_two KP 3 missing ones==5 midpoint ties: got %d/120", seenMid5)
	}
	seenTrailZero := 0
	for i := 0; i < 160; i++ {
		p, err := reg.GenerateContext("arith.mult.triple", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(93000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		aVal, _ := strconv.Atoi(p.Facts["a"])
		if aVal%10 == 0 {
			seenTrailZero++
		}
	}
	if seenTrailZero < 10 {
		t.Fatalf("T2-06 mult.triple KP 2 missing trailing-zero factors: got %d/160", seenTrailZero)
	}
	if pOff, err := regOff.GenerateContext("arith.div.partial_quotients", generator.GeneratorContext{KPOrdinal: 3, Seed: 91100}); err != nil || pOff.Question == "" {
		t.Fatalf("T2-06 flag-off partial_quotients failed: err=%v p=%+v", err, pOff)
	}
	if res := engOff.GradeAnswerForQuestion("arith.mult.triple", qFerry, "4832", "4832"); !res.Correct {
		t.Fatalf("T2-06 flag-off numeric grading parity failed: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.mult.triple", qFerry, "4832", "4832 passengers"); res.Correct {
		t.Fatalf("T2-06 flag-off must not activate Grade 4 story-unit stripping: %+v", res)
	}
}

func TestGrade4Tier3APracticeQualityRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, _ := newGrade4TestEngine(t, false)

	// T3A-03: Fair matching-unit grading and mismatched-unit rejection across 7 topics.
	qPerim := "A rectangular garden is 11 meters long and 4 meters wide. What is its perimeter, in meters? (enter a number)"
	for _, valid := range []string{"30", "30 m", "30 m.", "30 meters"} {
		if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerim, "30", valid); !res.Correct {
			t.Fatalf("T3A-03 perimeter must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerim, "30", "30 cm"); res.Correct {
		t.Fatalf("T3A-03 perimeter must reject mismatched unit cm: %+v", res)
	}
	// Feet perimeter must accept ft/feet and reject m/meters even though "perimeter" contains "meter".
	qPerimFt := "A square wooden dock has a side length of 8 feet. What is its perimeter, in feet? (enter a number)"
	for _, valid := range []string{"32", "32 ft", "32 feet"} {
		if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerimFt, "32", valid); !res.Correct {
			t.Fatalf("T3A-03 feet perimeter must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerimFt, "32", "32 m"); res.Correct {
		t.Fatalf("T3A-03 feet perimeter must reject mismatched unit m: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPerimFt, "32", "64 ft"); res.Correct || !strings.Contains(res.Diagnosis, "square's area") {
		t.Fatalf("T3A-03 feet perimeter wrong unit-suffixed answer must diagnose: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("geo.quad.perimeter", qPerim, "30", "30 m"); res.Correct {
		t.Fatalf("T3A-03 flag-off must not strip perimeter units: %+v", res)
	}

	qArea := "A rectangular floor is 8 meters long and 5 meters wide. What is its area, in square meters? (enter a number)"
	for _, valid := range []string{"40", "40 sq m", "40 square meters", "40 m²", "40 m^2"} {
		if res := eng.GradeAnswerForQuestion("geo.quad.area", qArea, "40", valid); !res.Correct {
			t.Fatalf("T3A-03 area must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qArea, "40", "40 m"); res.Correct {
		t.Fatalf("T3A-03 area must reject linear unit m on square meters: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qArea, "40", "8*5 m^2"); res.Correct || !strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T3A-03 area must still block unevaluated expression 8*5 m^2: %+v", res)
	}
	qAreaWidth := "A rectangular rug has an area of 56 square feet and a length of 8 feet. What is its width, in feet? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qAreaWidth, "7", "7 ft"); !res.Correct {
		t.Fatalf("T3A-03 area missing width must accept 7 ft: %+v", res)
	}

	qSym := "How many lines of symmetry does a regular hexagon (6 equal sides and 6 equal angles) have? (enter a number)"
	for _, valid := range []string{"6", "6 lines", "6 lines of symmetry"} {
		if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSym, "6", valid); !res.Correct {
			t.Fatalf("T3A-03 symmetry must accept %q: %+v", valid, res)
		}
	}

	qAng := "Use the protractor to measure the angle shown, in degrees. [protractor:30,85]"
	for _, valid := range []string{"55", "55 deg.", "55 degs"} {
		if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAng, "55", valid); !res.Correct {
			t.Fatalf("T3A-03 angle_measure must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAng, "55", `85^{\circ}`); res.Correct || !strings.Contains(res.Diagnosis, "85 degrees is where the farther ray sits") {
		t.Fatalf("T3A-03 angle_measure MathLive miss must diagnose: %+v", res)
	}

	qBar := "Scaled bar graph (books read by fourth graders, scale by 4): Mon=12 | Tue=6 | Wed=8 | Thu=16. Use the graph below. How many more books are in Mon than in Tue?"
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qBar, "6", "6 books"); !res.Correct {
		t.Fatalf("T3A-03 scaled bar graph must accept 6 books: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qBar, "6", "6 apples"); res.Correct {
		t.Fatalf("T3A-03 scaled bar graph must reject mismatched noun apples: %+v", res)
	}
	qLPCount := "Line plot (shell lengths in inches, 1/4: XX | 1: XXX). How many shells measure at least 1 inch? (enter a number)"
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPCount, "3", "3 shells"); !res.Correct {
		t.Fatalf("T3A-03 line_plot count must accept 3 shells: %+v", res)
	}

	qTime := "A workshop session starts at 3:45 p.m. and ends at 4:20 p.m. How many minutes does it last? (enter a number)"
	for _, valid := range []string{"35", "35 min.", "35 mins."} {
		if res := eng.GradeAnswerForQuestion("arith.time.elapsed", qTime, "35", valid); !res.Correct {
			t.Fatalf("T3A-03 time.elapsed must accept %q: %+v", valid, res)
		}
	}

	qMoney := `An item costs \$3.45 and is paid for with a \$5.00 bill. What is the change in total cents? (enter a whole number of cents)`
	for _, valid := range []string{"155", "155 cents", "155 cents."} {
		if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "155", valid); !res.Correct {
			t.Fatalf("T3A-03 money.change must accept %q: %+v", valid, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "155", "$155"); res.Correct || !strings.Contains(res.Feedback, "without a dollar sign") {
		t.Fatalf("T3A-03 money.change must reject $155: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.money.change", qMoney, "155", "$1.55"); res.Correct || !strings.Contains(res.Feedback, "right change in dollars") {
		t.Fatalf("T3A-03 money.change $1.55 must keep dollar coaching: %+v", res)
	}

	// T3A-04: First-cue leak removal and inclusive isosceles consistency.
	qSymN := "How many lines of symmetry does the block capital letter N have? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSymN, "0", "1"); res.Correct || strings.Contains(res.Diagnosis, "0 lines") || res.Diagnosis == "" {
		t.Fatalf("T3A-04 symmetry letter N must not leak 0 lines: %+v", res)
	}
	qSymRect := "How many lines of symmetry does a non-square rectangle have? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSymRect, "2", "4"); res.Correct || strings.Contains(res.Diagnosis, "only 2") || !strings.Contains(res.Diagnosis, "overhanging") {
		t.Fatalf("T3A-04 symmetry rectangle must not leak 2: %+v", res)
	}
	qPLPerp := "Two straight harbor paths cross like an X, making four 90-degree corners. How are these two paths related?\n\nA) Perpendicular lines\nB) Parallel lines\nC) Intersecting, not perpendicular\nD) Opposite rays"
	if res := eng.GradeAnswerForQuestion("geo.basic.points_lines", qPLPerp, "Perpendicular lines", "C"); res.Correct || !strings.Contains(res.Diagnosis, "Intersecting lines must cross") {
		t.Fatalf("T3A-04 points_lines Intersecting not perpendicular must route to intersecting cue: %+v", res)
	}
	qEqRight := "Can an equilateral triangle ever have a 90-degree right angle?\n\nA) No, three equal sides make three equal acute corners\nB) Yes, an equilateral triangle can have one 90-degree corner\nC) Yes, two angles can be 90 degrees\nD) Only when tilted"
	if res := eng.GradeAnswerForQuestion("geo.triangle.types", qEqRight, "No, three equal sides make three equal acute corners", "B"); res.Correct || strings.Contains(res.Diagnosis, "never a 90-degree") || strings.Contains(res.Diagnosis, "acute") || res.Diagnosis == "" {
		t.Fatalf("T3A-04 triangle equilateral 90-deg must not leak answer: %+v", res)
	}
	qEqIso := "A triangle has side lengths 7 cm, 7 cm and 7 cm. What is its most specific name by its side lengths?\n\nA) Equilateral triangle\nB) Isosceles triangle\nC) Scalene triangle\nD) Right triangle"
	if res := eng.GradeAnswerForQuestion("geo.triangle.types", qEqIso, "Equilateral triangle", "B"); res.Correct || !strings.Contains(res.Diagnosis, "at least 2 equal sides") {
		t.Fatalf("T3A-04 triangle inclusive isosceles cue mismatch: %+v", res)
	}

	// T3A-05: Dead-end diagnosis closures across geometry, measurement and data.
	qPoly := "A triangular sail has side lengths of 5 m, 8 m and 11 m. What is its perimeter, in meters? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.quad.perimeter", qPoly, "24", "13"); res.Correct || !strings.Contains(res.Diagnosis, "every outside side length") {
		t.Fatalf("T3A-05 perimeter polygon dropped-side cue missing: %+v", res)
	}
	qLShape := "An L-shaped patio has right-angle corners. Top width: 5 feet. Left height: 7 feet. Bottom width: 9 feet. Right height: 3 feet. What is its total area, in square feet? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qLShape, "47", "62"); res.Correct || !strings.Contains(res.Diagnosis, "double-counts") {
		t.Fatalf("T3A-05 L-shape overlap double-count cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.quad.area", qLShape, "47", "32"); res.Correct || !strings.Contains(res.Diagnosis, "perimeter") {
		t.Fatalf("T3A-05 L-shape true-perimeter cue missing: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSym, "6", "3"); res.Correct || !strings.Contains(res.Diagnosis, "both kinds of symmetry lines") {
		t.Fatalf("T3A-05 symmetry KP 2 positive count cue missing: %+v", res)
	}
	qSymMC := "A non-square rectangle has sides 8 cm and 4 cm. Which fold line is a line of symmetry?\n\nA) A line joining midpoints of opposite sides\nB) A diagonal connecting opposite corners\nC) None\nD) A line through one corner"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSymMC, "A line joining midpoints of opposite sides", "B"); res.Correct || !strings.Contains(res.Diagnosis, "overhang") || !strings.Contains(res.Diagnosis, "non-square rectangle") {
		t.Fatalf("T3A-05 symmetry KP 1 MC rectangle diagonal cue missing: %+v", res)
	}
	// T3A-R2: Parallelogram prompt mentioning "neither a rectangle nor a rhombus" must not misroute to rectangle or rhombus cues.
	qSymPara := "A parallelogram has side lengths 14 cm, 7 cm, 14 cm and 7 cm with angles 75 and 105 degrees (neither a rectangle nor a rhombus). Which fold line makes the entire outline coincide?\n\nA) None: no fold matches the whole outline\nB) Folding along the diagonal between the two 75-degree corners\nC) A line joining midpoints of the two 14 cm opposite sides\nD) A line joining midpoints of the two 7 cm opposite sides"
	for _, pick := range []string{"B", "C", "D"} {
		if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSymPara, "None: no fold matches the whole outline", pick); res.Correct || !strings.Contains(res.Diagnosis, "slanted corners and unequal side lengths") || strings.Contains(strings.ToLower(res.Diagnosis), "rectangle") || strings.Contains(strings.ToLower(res.Diagnosis), "rhombus") {
			t.Fatalf("T3A-R2 parallelogram pick %s misrouted: %+v", pick, res)
		}
	}
	// T3A-R3: Rhombus midline miss must neither generalize slanted corners to all rhombuses nor give away the diagonal.
	qSymRhom := "A rhombus has four 6 cm sides and angles of 75 and 105 degrees. Which fold line is a line of symmetry?\n\nA) A diagonal connecting two opposite corners\nB) A midline connecting two opposite side centers\nC) A slant from one 75-degree corner to a midpoint\nD) None: no fold matches the whole outline"
	if res := eng.GradeAnswerForQuestion("geo.transform.symmetry", qSymRhom, "A diagonal connecting two opposite corners", "B"); res.Correct || !strings.Contains(res.Diagnosis, "which corners would meet") || strings.Contains(strings.ToLower(res.Diagnosis), "diagonal") || strings.Contains(strings.ToLower(res.Diagnosis), "opposite corners") || strings.Contains(strings.ToLower(res.Diagnosis), "slanted") {
		t.Fatalf("T3A-R3 rhombus midline cue mismatch or leak: %+v", res)
	}
	qAng90 := "A 90-degree right angle is split into two non-overlapping parts. One part measures 28 degrees. What is the other part? (enter a number)"
	if res := eng.GradeAnswerForQuestion("geo.basic.angle_measure", qAng90, "62", "152"); res.Correct || !strings.Contains(res.Diagnosis, "90 degrees, not 180") {
		t.Fatalf("T3A-05 angle_measure 90-vs-180 cue missing: %+v", res)
	}
	qConvStep1 := "The first wooden plank measures 2 m 35 cm and the second wooden plank measures 180 cm. What is their combined total in centimeters altogether? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.measure.convert", qConvStep1, "415", "235"); res.Correct || !strings.Contains(res.Diagnosis, "Finish Step 2") {
		t.Fatalf("T3A-05 measure.convert KP 3 Step-1 cue missing: %+v", res)
	}
	qLPStack := "Line plot (shell lengths in inches, 1/4: XX | 1 3/4: XX). What is the total length of all shells that measure 1 3/4 inches?"
	if res := eng.GradeAnswerForQuestion("stat.data.line_plot", qLPStack, "3 2/4", "2"); res.Correct ||
		!strings.Contains(res.Diagnosis, "Count the X-marks") || !strings.Contains(res.Diagnosis, "length") || !strings.Contains(res.Diagnosis, "once for each X-mark") {
		t.Fatalf("T3A-05 line_plot stack_total count-vs-length cue missing: %+v", res)
	}
	qTimeMC := "Music practice starts at 4:45 p.m. and lasts 30 minutes. What time does it end?\n\nA) 5:15 p.m.\nB) 4:55 p.m.\nC) 5:05 p.m.\nD) 5:25 p.m."
	if res := eng.GradeAnswerForQuestion("arith.time.elapsed", qTimeMC, "5:15 p.m.", "B"); res.Correct || !strings.Contains(res.Diagnosis, "Check the hour") {
		t.Fatalf("T3A-05 time.elapsed KP 2 MC wrong-hour cue missing: %+v", res)
	}
	qMoneyMC := "A compass costs \\$6.35. Paid with a \\$10.00 bill, how much change should be returned?\n\nA) \\$3.65\nB) \\$4.65\nC) \\$2.65\nD) \\$3.55"
	if res := eng.GradeAnswerForQuestion("arith.money.change", qMoneyMC, `\$3.65`, "B"); res.Correct || !strings.Contains(res.Diagnosis, "whole dollars") || strings.Contains(res.Diagnosis, "$1.00 too high") {
		t.Fatalf("T3A-05 money.change KP 2 MC should ask for a count without giving the adjustment: %+v", res)
	}
	qMoneyMC1 := "A compass costs \\$6.35. Paid with a \\$10.00 bill, how much change should be returned?\n\nA) \\$3.65\nB) \\$4.75\nC) \\$2.75\nD) \\$2.55"
	if res := eng.GradeAnswerForQuestion("arith.money.change", qMoneyMC1, `\$3.65`, "B"); res.Correct || strings.Contains(res.Diagnosis, "both item prices") || !strings.Contains(res.Diagnosis, "Count up from the price") {
		t.Fatalf("T3A-05 money.change single-item MC must not say both item prices: %+v", res)
	}

	// T3A-06: Generator shortcut defenses, Grade-4-accessible reverse lb/oz, den==4 borrow and sub-$1 change.
	for i := 0; i < 80; i++ {
		pPL, err := reg.GenerateContext("geo.basic.points_lines", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(94000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pPL.Question, "Non-crossing rays") || strings.Contains(pPL.Question, "Slanted crossing lines") {
			t.Fatalf("T3A-06 points_lines KP 2 leaked old distractor fingerprint: %q", pPL.Question)
		}
	}
	for i := 0; i < 120; i++ {
		pM, err := reg.GenerateContext("prealg.measure.convert", generator.GeneratorContext{KPOrdinal: 4, Seed: int64(94200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if pM.Facts["kind"] == "table_reverse" && pM.Facts["from"] == "lb" {
			if pM.Answer != "4" && pM.Answer != "6" {
				t.Fatalf("T3A-06 measure.convert KP 4 lb/oz reverse exceeded table doubling: ans=%s q=%q", pM.Answer, pM.Question)
			}
		}
	}
	seenSubDollar := 0
	for i := 0; i < 160; i++ {
		pMC, err := reg.GenerateContext("arith.money.change", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(94400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pMC.Question, `\$0.`) {
			seenSubDollar++
		}
	}
	if seenSubDollar < 5 {
		t.Fatalf("T3A-06 money.change KP 2 missing sub-$1.00 change items: got %d/160", seenSubDollar)
	}
	seenBorrow4 := 0
	for i := 0; i < 120; i++ {
		pLP, err := reg.GenerateContext("stat.data.line_plot", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(94600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if pLP.Facts["den"] == "4" && strings.Contains(pLP.Question, "3/4:") && strings.Contains(pLP.Question, "1 2/4:") {
			seenBorrow4++
		}
	}
	if seenBorrow4 < 5 {
		t.Fatalf("T3A-06 line_plot KP 2 den==4 missing borrow across 1 whole: got %d/120", seenBorrow4)
	}
}

func TestGrade4Tier3BPracticeQualityRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, regOff := newGrade4TestEngine(t, false)

	// T3B-02: Leading unary sign diagnosed (including MathLive "-\frac{5}{8}" spacing), while binary op stays blocked.
	qSub := `\(\frac{7}{8} - \frac{2}{8} =\) ?`
	for _, negAns := range []string{"-5/8", `-\frac{5}{8}`} {
		if res := eng.GradeAnswerForQuestion("frac.sub.same", qSub, "5/8", negAns); res.Correct ||
			strings.Contains(res.Feedback, "Finish the calculation") ||
			!strings.Contains(res.Diagnosis, "Subtract the smaller fraction") {
			t.Fatalf("T3B-02 frac.sub.same %q should diagnose cleanly: %+v", negAns, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", qSub, "5/8", "7/8 - 2/8"); res.Correct ||
		!strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T3B-02 frac.sub.same binary expression must stay blocked: %+v", res)
	}

	// T3B-02: arith.place.thousands KP 2 ratio accepts "10 times", "10x", "10×" and rejects wrong values with coaching.
	qRatio := "Compare the two 6s in 6,624. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)"
	for _, okAns := range []string{"10", "10 times", "10x", "10×", "10 times as great."} {
		if res := eng.GradeAnswerForQuestion("arith.place.thousands", qRatio, "10", okAns); !res.Correct {
			t.Fatalf("T3B-02 place.thousands ratio rejected valid %q: %+v", okAns, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.place.thousands", qRatio, "10", "100 times"); res.Correct || !strings.Contains(res.Diagnosis, "place-value steps") {
		t.Fatalf("T3B-02 place.thousands wrong ratio missing cue: %+v", res)
	}

	// T3B-02: Strict commas on millions, round.hundreds and expanded KP 2/3 + period units on millions.
	qMilCount := "How many whole millions are in 3,425,618? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.place.millions", qMilCount, "3", "3 million"); !res.Correct {
		t.Fatalf("T3B-02 place.millions rejected '3 million': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.millions", "In 4,215,608, what is the value of the digit 4?", "4000000", "4000,000"); res.Correct || !strings.Contains(res.Feedback, "comma placement") || res.Diagnosis != "" {
		t.Fatalf("T3B-02 place.millions malformed comma 4000,000 should surface comma feedback without math diagnosis: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.place.expanded", "Write this number in standard form using digits: forty-two thousand, three hundred eight. (enter a number)", "42308", "042,308"); res.Correct || !strings.Contains(res.Feedback, "comma placement") {
		t.Fatalf("T3B-02 place.expanded KP 3 accepted malformed leading-zero comma 042,308: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.round.hundreds", "Round 382 to the nearest 100.", "400", "0,400"); res.Correct || !strings.Contains(res.Feedback, "comma placement") || res.Diagnosis != "" {
		t.Fatalf("T3B-02 round.hundreds malformed comma 0,400 should surface comma feedback without math diagnosis: %+v", res)
	}

	// T3B-02: Natural factor lists on arith.factor.find KP 1 (no example leak, rejects duplicates without false missing-factor diagnosis).
	qFac := "List all factors of 20. Answer with numbers separated by commas."
	for _, okAns := range []string{"1, 2, 4, 5, 10, 20", "1, 2, 4, 5, 10 and 20.", "(1 2 4 5 10 20)", "20, 1, 10, 2, 5, 4"} {
		if res := eng.GradeAnswerForQuestion("arith.factor.find", qFac, "1,2,4,5,10,20", okAns); !res.Correct {
			t.Fatalf("T3B-02 factor.find rejected valid list %q: %+v", okAns, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qFac, "1,2,4,5,10,20", "1, 2, 2, 4, 5, 10, 20"); res.Correct || !strings.Contains(res.Feedback, "only once") || res.Diagnosis != "" {
		t.Fatalf("T3B-02 factor.find duplicate factor should surface only-once feedback cleanly: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.factor.find", qFac, "1,2,4,5,10,20", "abc"); res.Correct || strings.Contains(res.Feedback, "1,2,3,6") || res.Diagnosis != "" {
		t.Fatalf("T3B-02 factor.find bad input should surface format feedback without example leak: %+v", res)
	}

	// T3B-02: prealg.func.rule KP 2 strips only the asked count noun.
	qBorder := "A tile border starts with 4 squares in Figure 1 and adds 3 squares each step. Figure 1: 4. Figure 2: 7. Figure 3: 10. How many squares are in Figure 5? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "16", "16 squares"); !res.Correct {
		t.Fatalf("T3B-02 func.rule border rejected '16 squares': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qBorder, "16", "16 tiles"); res.Correct {
		t.Fatalf("T3B-02 func.rule border should not accept mismatched '16 tiles': %+v", res)
	}
	qSqTiles := "Each tile figure is a square. Figure 1 is 1 by 1 (1 tile). Figure 2 is 2 by 2 (4 tiles). Figure 3 is 3 by 3 (9 tiles). How many tiles are in Figure 7? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qSqTiles, "49", "49 tiles."); !res.Correct {
		t.Fatalf("T3B-02 func.rule square rejected '49 tiles.': %+v", res)
	}
	qStars := "A lantern banner has 2 permanent corner stars plus 4 stars on each panel. Figure 1: 6 stars. Figure 2: 10 stars. Figure 3: 14 stars. How many stars are on Figure 5 (5 panels)? (enter a number)"
	if res := eng.GradeAnswerForQuestion("prealg.func.rule", qStars, "22", "22 stars"); !res.Correct {
		t.Fatalf("T3B-02 func.rule banner rejected '22 stars': %+v", res)
	}

	// T3B-03 / HOLD R1-R3: Non-leaking first cues on frac.mult.whole (all 3 orientations), frac.sub.same equal differences and midpoint ties.
	if res := eng.GradeAnswerForQuestion("frac.mult.whole", `\(4 \times \frac{2}{5} =\) ?`, "8/5", "6/5"); res.Correct || strings.Contains(res.Diagnosis, "= 8") {
		t.Fatalf("T3B-03 frac.mult.whole leaked '= 8': %+v", res)
	}
	unitDecompStems := []string{
		`What whole number replaces the question mark? \(\frac{3}{8} = \text{?} \times \frac{1}{8}\)`,
		`What whole number replaces the question mark? \(\frac{3}{8} = \frac{1}{8} \times \text{?}\)`,
		`What whole number replaces the question mark? \(\text{?} \times \frac{1}{8} = \frac{3}{8}\)`,
	}
	for _, stem := range unitDecompStems {
		if okRes := eng.GradeAnswerForQuestion("frac.mult.whole", stem, "3", "3"); !okRes.Correct {
			t.Fatalf("T3B-R1 unit_decomp rejected keyed answer 3 for %q: %+v", stem, okRes)
		}
		for _, wrong := range []string{"8", "2", "3/8"} {
			res := eng.GradeAnswerForQuestion("frac.mult.whole", stem, "3", wrong)
			if res.Correct || !strings.Contains(res.Diagnosis, "make 3/8") || strings.Contains(strings.ToLower(res.Diagnosis), "make the numerator") {
				t.Fatalf("T3B-R1 unit_decomp cue mismatch for %q ans=%q: %+v", stem, wrong, res)
			}
		}
	}
	if res := eng.GradeAnswerForQuestion("frac.sub.same", `\(\frac{2}{8} - \frac{2}{8} =\) ?`, "0", "4/8"); res.Correct ||
		strings.Contains(res.Diagnosis, "= 0") ||
		!strings.Contains(res.Diagnosis, "4/8 is the sum (2 + 2 = 4)") ||
		!strings.Contains(strings.ToLower(res.Diagnosis), "subtract") ||
		!strings.Contains(strings.ToLower(res.Diagnosis), "equal") {
		t.Fatalf("T3B-R2 frac.sub.same equal difference leaked 0 or lost sum/subtract contrast: %+v", res)
	}
	if okRes := eng.GradeAnswerForQuestion("frac.sub.same", `\(\frac{2}{8} - \frac{2}{8} =\) ?`, "0", "0"); !okRes.Correct {
		t.Fatalf("T3B-R2 frac.sub.same rejected keyed 0: %+v", okRes)
	}
	for _, tieCase := range []struct {
		concept, q, exp, wrong, wantBounds, forbidReveal string
	}{
		{"arith.round.thousands", "Round 24,500 to the nearest 1,000.", "25000", "24000", "24,000 and 25,000", "round up to 25,000"},
		{"arith.round.hundreds", "Round 450 to the nearest 100.", "500", "400", "400 and 500", "round up to 500"},
	} {
		if okRes := eng.GradeAnswerForQuestion(tieCase.concept, tieCase.q, tieCase.exp, tieCase.exp); !okRes.Correct {
			t.Fatalf("T3B-R3 midpoint tie rejected keyed answer %s: %+v", tieCase.exp, okRes)
		}
		res := eng.GradeAnswerForQuestion(tieCase.concept, tieCase.q, tieCase.exp, tieCase.wrong)
		if res.Correct || !strings.Contains(res.Diagnosis, tieCase.wantBounds) || !strings.Contains(res.Diagnosis, "midpoint rule") || strings.Contains(strings.ToLower(res.Diagnosis), tieCase.forbidReveal) {
			t.Fatalf("T3B-R3 midpoint tie leaked result or dropped bounds for %q: %+v", tieCase.q, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.round.thousands", "Round 42,600 to the nearest 1,000.", "43000", "42001"); res.Correct || !strings.Contains(res.Diagnosis, "midpoint 42,500") {
		t.Fatalf("T3B-03 round.thousands to==1000 dead-end still empty: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.round.hundreds", "Round 462 to the nearest 100.", "500", "400"); res.Correct || strings.Contains(res.Diagnosis, "round up") || strings.Contains(res.Diagnosis, "higher multiple") || !strings.Contains(res.Diagnosis, "midpoint 450") || !strings.Contains(res.Diagnosis, "closer") {
		t.Fatalf("T3B-03 round.hundreds leaked 'round up to 500': %+v", res)
	}

	// T3B-04..06: Dead-end diagnosis closures across Fractions, Place Value, Comparison, Factors and Patterns.
	diagCases := []struct {
		concept, q, exp, ans, wantSub string
	}{
		{"frac.basics.concept", "A plank is cut into 6 pieces of different sizes. You paint 3 of them. Does counting the pieces prove that 3/6 of the plank is painted?\n\nA) no\n\nB) yes", "no", "B", "different sizes"},
		{"frac.basics.concept", "A bar is split into 6 equal parts, and 2 of them are filled. What fraction of the bar is filled?", "2/6", "4/6", "unfilled parts"},
		{"frac.basics.parts", `In the fraction \(\frac{3}{8}\), what is the numerator?`, "3", "5", "top number"},
		{"frac.basics.number_line", "A number line from 0 to 1 is split into 6 equal jumps. A point sits 2 jumps to the right of 0. What fraction names this point?", "2/6", "2/7", "tick marks"},
		{"frac.add.same", `\(\frac{3}{8} + \frac{2}{8} =\) ?`, "5/8", "1 1/8", "denominator unchanged"},
		{"frac.sub.same", `\(\frac{7}{8} - \frac{2}{8} =\) ?`, "5/8", "5/0", "Never subtract the denominators"},
		{"frac.mult.whole", `What whole number replaces the question mark? \(\frac{5}{8} = \text{?} \times \frac{1}{8}\)`, "5", "8", "denominator"},
		{"frac.mult.whole", `\(4 \times \frac{2}{5} =\) ?`, "8/5", "4 2/5", "mixed number"},
		{"frac.mult.whole", `\(4 \times \frac{2}{5} =\) ?`, "8/5", "2/20", "not the denominator"},
		{"arith.place.tens", "What number equals 4 tens and 15 ones?\n\nA) 55\n\nB) 415\n\nC) 45\n\nD) 65", "55", "B", "glue the digits"},
		{"arith.place.hundreds", "In the number 508, what is the value of the digit 0?", "0", "10", "which place the digit 0 sits in"},
		{"arith.place.thousands", "In the number 6,519, what is the value of the digit 6?", "6000", "1000", "place unit"},
		{"arith.compare.whole", "Compare 985 and 1,024. Choose the symbol that makes 985 ___ 1,024 true.\n\nA) less than (<)\n\nB) greater than (>)\n\nC) equal to (=)", "less than (<)", "B", "number of digits"},
		{"arith.compare.whole", "Order these numbers from least to greatest: 1,420; 915; 1,085. Enter them separated by commas (for example 985, 1024, 4280).", "915,1085,1420", "1085,1420,915", "3-digit number"},
		{"arith.factor.even_odd", "Without adding all the digits, is the sum 23 + 35 even or odd?\n\nA) Even\n\nB) Odd", "Even", "B", "leftover singles"},
		{"arith.factor.find", qFac, "1,2,4,5,10,20", "1, 2, 3, 4, 5, 10, 20", "does not divide 20 evenly"},
		{"arith.factor.multiple", "What is the smallest multiple of 6 that is greater than or equal to 36? (enter a number)", "36", "42", "already an exact multiple"},
		{"arith.factor.prime", "Is 21 prime or composite?\n\nA) Composite\n\nB) Prime", "Composite", "B", "exactly two distinct factors"},
		{"arith.factor.divisibility", "Is 124 divisible by 6?\n\nA) No\n\nB) Yes", "No", "B", "both tests"},
		{"prealg.func.rule", "A number pattern starts at 7 and follows the rule 'add 4'. Which statement is true about the numbers in this pattern?\n\nA) Every number is odd\n\nB) Every number is even\n\nC) The numbers alternate odd, even, odd, even\n\nD) The numbers alternate even, odd, even, odd", "Every number is odd", "B", "first four or five"},
	}
	for _, tc := range diagCases {
		res := eng.GradeAnswerForQuestion(tc.concept, tc.q, tc.exp, tc.ans)
		if res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), strings.ToLower(tc.wantSub)) {
			t.Fatalf("T3B diag mismatch for %s (%q): got %+v, want %q", tc.concept, tc.ans, res, tc.wantSub)
		}
	}

	// T3B-07: Generator Grade 4 denominator pool, worked exclusions and no stem giveaway.
	allowedDens := map[string]bool{"2": true, "3": true, "4": true, "5": true, "6": true, "8": true, "10": true, "12": true}
	for i := 0; i < 120; i++ {
		pC, err := reg.GenerateContext("frac.basics.concept", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(96000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if !allowedDens[pC.Facts["parts"]] {
			t.Fatalf("T3B-07 frac.basics.concept served off-grade denominator %s: %q", pC.Facts["parts"], pC.Question)
		}
		if pC.Facts["parts"] == "5" && pC.Facts["filled"] == "3" {
			t.Fatalf("T3B-07 frac.basics.concept echoed worked 3/5: %q", pC.Question)
		}
		pP, err := reg.GenerateContext("frac.basics.parts", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(96200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if !allowedDens[pP.Facts["den"]] {
			t.Fatalf("T3B-07 frac.basics.parts served off-grade denominator %s: %q", pP.Facts["den"], pP.Question)
		}
		if (pP.Facts["num"] == "3" && pP.Facts["den"] == "4") || (pP.Facts["num"] == "4" && pP.Facts["den"] == "3") {
			t.Fatalf("T3B-07 frac.basics.parts echoed worked 3/4 or 4/3: %q", pP.Question)
		}
		pT, err := reg.GenerateContext("arith.place.thousands", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(96400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(pT.Question), "has value ") {
			t.Fatalf("T3B-07 place.thousands KP 2 leaked 'has value' stem giveaway: %q", pT.Question)
		}
		pF, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{KPOrdinal: 1, Seed: int64(96600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if pF.Facts["n"] == "16" {
			t.Fatalf("T3B-07 factor.find KP 1 echoed worked square 16: %q", pF.Question)
		}
	}

	// Flag-off parity: Grade 4 off keeps default behavior unaffected.
	if resOff := engOff.GradeAnswerForQuestion("arith.place.thousands", qRatio, "10", "10 times"); resOff.Correct {
		t.Fatalf("flag-off place.thousands should not run Grade 4 unit stripper")
	}
	if _, err := regOff.GenerateContext("frac.basics.concept", generator.GeneratorContext{Difficulty: 0.9, Seed: 96001}); err != nil {
		t.Fatalf("flag-off frac.basics.concept failed: %v", err)
	}
}

func TestGrade4Tier3CPracticeQualityRepairs(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, _ := newGrade4TestEngine(t, false)

	// T3C-01: Generators: add.single reaches 9, mult.concept bounded & no (3,8),
	// near_doubles bounded 3..12 & uncued KP 0, compensation excludes 47/90 & reaches 91..98 & uncued KP 0,
	// making_ten KP 0 uncued 2-digit sums, doubling_halving KP 3 strictly mental math,
	// worked exclusions on mult.2_5_10, div.basic, div.remainder, order_ops.basic.
	sawNine := false
	for i := 0; i < 160; i++ {
		pA, err := reg.GenerateContext("arith.add.single", generator.GeneratorContext{Seed: int64(97000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(pA.Question, "9") {
			sawNine = true
		}
		pMC, err := reg.GenerateContext("arith.mult.concept", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(97100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		gVal, _ := strconv.Atoi(pMC.Facts["groups"])
		pVal, _ := strconv.Atoi(pMC.Facts["per_group"])
		if gVal < 2 || gVal > 9 || pVal < 2 || pVal > 9 || (gVal == 3 && pVal == 8) || (gVal == 8 && pVal == 3) {
			t.Fatalf("T3C-01 mult.concept out of Grade 4 bounds or echoed 3x8: %q", pMC.Question)
		}
		pND0, err := reg.GenerateContext("arith.ops.near_doubles", generator.GeneratorContext{KPOrdinal: 0, Seed: int64(97200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		ndA, _ := strconv.Atoi(pND0.Facts["a"])
		if ndA < 3 || ndA > 12 || ndA == 7 || ndA == 8 || strings.Contains(pND0.Question, "How much more") {
			t.Fatalf("T3C-01 near_doubles KP 0 out of bounds or binary gap: a=%d q=%q", ndA, pND0.Question)
		}
		pComp0, err := reg.GenerateContext("arith.ops.compensation", generator.GeneratorContext{KPOrdinal: 0, Seed: int64(97300 + i)})
		if err != nil {
			t.Fatal(err)
		}
		cA, _ := strconv.Atoi(pComp0.Facts["a"])
		if cA == 47 || cA == 90 || cA%10 == 0 || strings.Contains(pComp0.Question, "How much must") || strings.Contains(pComp0.Question, "Adding 10 to") {
			t.Fatalf("T3C-01 compensation KP 0 leaked scaffold or worked echo: a=%d q=%q", cA, pComp0.Question)
		}
		pM10, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{KPOrdinal: 0, Seed: int64(97400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		m10A, _ := strconv.Atoi(pM10.Facts["a"])
		if m10A < 16 || m10A >= 90 || m10A == 28 || strings.Contains(pM10.Question, "leftover") || strings.Contains(pM10.Question, "reach the next ten") {
			t.Fatalf("T3C-01 making_ten KP 0 leaked sub-step or out-of-range a=%d: %q", m10A, pM10.Question)
		}
		pDH3, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(97500 + i)})
		if err != nil {
			t.Fatal(err)
		}
		dA, _ := strconv.Atoi(pDH3.Facts["a"])
		dB, _ := strconv.Atoi(pDH3.Facts["b"])
		evenF, fiveF := dA, dB
		if evenF%2 != 0 {
			evenF, fiveF = dB, dA
		}
		if !(fiveF == 5 || evenF/2 <= 12 || (fiveF == 25 && evenF%4 == 0)) {
			t.Fatalf("T3C-01 doubling_halving KP 3 served non-mental pair %d x %d: %q", dA, dB, pDH3.Question)
		}
		p2510, err := reg.GenerateContext("arith.mult.2_5_10", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(97600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p2510.Question, `2 \times 10`) || strings.Contains(p2510.Question, `5 \times 4`) || strings.Contains(p2510.Question, `10 \times 2`) {
			t.Fatalf("T3C-01 mult.2_5_10 echoed worked fact: %q", p2510.Question)
		}
		pDB, err := reg.GenerateContext("arith.div.basic", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(97700 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if pDB.Facts["dividend"] == "42" && (pDB.Facts["divisor"] == "6" || pDB.Facts["divisor"] == "7") {
			t.Fatalf("T3C-01 div.basic echoed worked 42/6 or 42/7: %q", pDB.Question)
		}
		pDR, err := reg.GenerateContext("arith.div.remainder", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(97800 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if (pDR.Facts["dividend"] == "23" && pDR.Facts["divisor"] == "4") || (pDR.Facts["dividend"] == "29" && pDR.Facts["divisor"] == "5") {
			t.Fatalf("T3C-01 div.remainder echoed worked 23/4 or 29/5: %q", pDR.Question)
		}
	}
	if !sawNine {
		t.Fatalf("T3C-01 arith.add.single never generated a 9 across 160 draws")
	}
	saw90s := false
	for i := 0; i < 80; i++ {
		pC3, err := reg.GenerateContext("arith.ops.compensation", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(97900 + i)})
		if err != nil {
			t.Fatal(err)
		}
		cA, _ := strconv.Atoi(pC3.Facts["a"])
		if cA == 47 || cA == 90 {
			t.Fatalf("T3C-01 compensation KP 3 echoed %d: %q", cA, pC3.Question)
		}
		if cA >= 91 && cA <= 98 {
			saw90s = true
		}
	}
	if !saw90s {
		t.Fatalf("T3C-01 compensation KP 3 never sampled 91..98 regrouping boundary")
	}

	// T3C-02: Leading minus diagnosed (not op-blocked), div.concept unit stripping, div.remainder R form cue.
	qSubStory := "Maya collected 25 shells and Leo collected 68 shells. How many more shells did Leo collect than Maya? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.sub.double", qSubStory, "43", "-43"); res.Correct ||
		strings.Contains(res.Feedback, "Finish the calculation") ||
		!strings.Contains(res.Diagnosis, "not negative") {
		t.Fatalf("T3C-02 sub.double -43 should diagnose order cleanly: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.double", "What is 68 - 25? (enter a number)", "43", "68 - 25"); res.Correct ||
		!strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T3C-02 sub.double binary expression must stay blocked: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.double", qSubStory, "43", "-43 - 10"); res.Correct ||
		!strings.Contains(res.Feedback, "Finish the calculation") {
		t.Fatalf("T3C-02 sub.double '-43 - 10' binary expression must stay blocked: %+v", res)
	}
	qDivC := "We have 20 lights. We put 4 lights in each row. How many rows do we need?"
	if res := eng.GradeAnswerForQuestion("arith.div.concept", qDivC, "5", "5 rows"); !res.Correct {
		t.Fatalf("T3C-02 div.concept rejected '5 rows': %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.div.concept", qDivC, "5", "5 lights"); res.Correct {
		t.Fatalf("T3C-02 div.concept must reject mismatched unit '5 lights': %+v", res)
	}
	qDivRem := "What is the remainder when 39 is divided by 7?"
	if res := eng.GradeAnswerForQuestion("arith.div.remainder", qDivRem, "4", "5 R 4"); res.Correct ||
		!strings.Contains(res.Feedback, "without R") || res.Diagnosis != "" {
		t.Fatalf("T3C-02 div.remainder '5 R 4' should surface clean R form cue: %+v", res)
	}

	// T3C-03: Binary-domain leak elimination and dead-end diagnoses across Tier 3C topics.
	qNDGap := `How much more than the double \(11 + 11\) is \(11 + 13\)? (enter a number)`
	if res := eng.GradeAnswerForQuestion("arith.ops.near_doubles", qNDGap, "2", "1"); res.Correct ||
		strings.Contains(strings.ToLower(res.Diagnosis), "1 away") ||
		!strings.Contains(res.Diagnosis, "how far apart") {
		t.Fatalf("T3C-03 near_doubles KP 2 leaked '1 away' or missing cue: %+v", res)
	}
	qCompKP1 := "To add 8 to 35 by compensation, first add 10. How much must be subtracted? (enter a number)"
	if res := eng.GradeAnswerForQuestion("arith.ops.compensation", qCompKP1, "2", "1"); res.Correct ||
		strings.Contains(strings.ToLower(res.Diagnosis), "1 away") ||
		!strings.Contains(res.Diagnosis, "Compare the number being added with 10") {
		t.Fatalf("T3C-03 compensation KP 1 leaked '1 away' or missing cue: %+v", res)
	}

	diagCases := []struct {
		concept, q, exp, ans, wantSub string
	}{
		{"arith.add.single", `What is \(8 + 3\)?`, "11", "5", "difference between 8 and 3"},
		{"arith.add.double", `What is \(24 + 32\)?`, "56", "46", "tens column"},
		{"arith.sub.double", "What is 68 - 25? (enter a number)", "43", "33", "tens column"},
		{"arith.add.triple", `What is \(645 + 789\)?`, "1434", "1,334", "hundreds column"},
		{"arith.add.missing_addend", "34 + ___ = 79. What number goes in the blank? (enter a number)", "45", "35", "tens difference"},
		{"arith.ops.making_ten", "Bridge to the next ten to find 38 + 7. (enter a number)", "45", "40", "reaches the next ten"},
		{"arith.ops.near_doubles", `What is \(9 + 11\)? (enter a number)`, "20", "18", "is the double"},
		{"arith.ops.compensation", `What is \(54+8\)? (enter a number)`, "62", "66", "overshoots 8 by 2"},
		{"arith.ops.fact_families", "In a fact family, the product is 42 and one factor is 6. What is the other factor? (enter a number)", "7", "252", "already the product"},
		{"arith.ops.fact_families", "The equation 6 x 12 = 72 belongs to a fact family. Which other equation belongs to the same fact family?\n\nA) 72 ÷ 6 = 12\n\nB) 72 ÷ 8 = 9\n\nC) 6 ÷ 72 = 12\n\nD) 72 - 6 = 66", "72 ÷ 6 = 12", "B", "exact same two factors"},
		{"arith.ops.doubling_halving", "Use doubling and halving to compute 16 x 25. What is the product? (enter a number)", "400", "1,600", "factor of 4"},
		{"arith.estimate.sum", "Round each number to the nearest hundred first, then add to estimate 782 + 681. (enter a number)", "1500", "1,463", "exact result"},
		{"arith.estimate.sum", "Round each number to the nearest hundred first, then add to estimate 782 + 681. (enter a number)", "1500", "1400", "tens digit against 5"},
		{"arith.mult.concept", "4 groups of 6 = ?", "24", "10", "adds the group count to the group size"},
		{"arith.mult.2_5_10", `\(5 \times 7 = ?\)`, "35", "12", "is the sum 5 + 7"},
		{"arith.mult.tables", `\(6 \times 7 = ?\)`, "42", "13", "is the sum 6 + 7"},
		{"arith.div.concept", qDivC, "5", "80", "already the total"},
		{"arith.div.concept", "We have 20 lights shared equally among 5 rows. What does 20 ÷ 5 = 4 count?\n\nA) 4 lights per row\n\nB) 4 rows of lights\n\nC) 4 extra lights\n\nD) 4 total lights", "4 lights per row", "B", "already given in the story"},
		{"arith.div.basic", `\(56 \div 8 = ?\)`, "7", "448", "Check the division sign"},
		{"arith.div.remainder", qDivRem, "4", "5", "number of full groups"},
		{"arith.order_ops.basic", "Evaluate: 20 - 3 x 4 (enter a number)", "8", "12", "only the multiplication step"},
		{"arith.order_ops.basic", "In the expression 5 + 3 x 4, which calculation must you do first?\n\nA) Multiply 3 x 4 = 12\n\nB) Add 5 + 3 = 8\n\nC) Multiply 5 x 4 = 20\n\nD) Add 5 + 4 = 9", "Multiply 3 x 4 = 12", "B", "Without parentheses"},
	}
	for _, tc := range diagCases {
		res := eng.GradeAnswerForQuestion(tc.concept, tc.q, tc.exp, tc.ans)
		if res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), strings.ToLower(tc.wantSub)) {
			t.Fatalf("T3C-03 diag mismatch for %s (%q): got %+v, want %q", tc.concept, tc.ans, res, tc.wantSub)
		}
	}

	// Preserve Sentinel silent slip on arith.mult.tables (5 x 6 -> 24 stays empty diagnosis).
	if res := eng.GradeAnswerForQuestion("arith.mult.tables", "What is 5 x 6?", "30", "24"); res.Correct || res.Diagnosis != "" {
		t.Fatalf("T3C-03 mult.tables silent slip contract broken: %+v", res)
	}

	// Regression checks: making_ten KP 2 never falls through to KP 3 sum cues; sub.double decade boundary never falsely claims tens digit matches.
	qM10KP2 := "To add 27 + 8 by making the next ten, you split 8 into one part that reaches the next ten and a leftover part. What is the leftover part? (enter a number)"
	for _, bad := range []string{"30", "15"} {
		res := eng.GradeAnswerForQuestion("arith.ops.making_ten", qM10KP2, "5", bad)
		if res.Correct || !strings.Contains(res.Diagnosis, "leftover part") || strings.Contains(res.Diagnosis, "reaches the next ten, yet") {
			t.Fatalf("T3C-03 making_ten KP 2 fell through to KP 3 cue on %q: %+v", bad, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.sub.double", "What is 73 - 23? (enter a number)", "50", "49"); res.Correct || strings.Contains(res.Diagnosis, "tens digit matches") {
		t.Fatalf("T3C-03 sub.double 73-23=50 answered 49 must not falsely claim tens digit matches: %+v", res)
	}

	// HOLD R1-R2 controls: mult.concept distinguishes single-add from repeated grouping (with 2x2=4 control)
	// and div.concept contrasts total-d and total+d with matching units across grouping and sharing without banning repeated operations.
	if ok22 := eng.GradeAnswerForQuestion("arith.mult.concept", "2 groups of 2 = ?", "4", "4"); !ok22.Correct || ok22.Diagnosis != "" {
		t.Fatalf("T3C-R1 mult.concept 2 groups of 2 = 4 must pass cleanly: %+v", ok22)
	}
	if ok34 := eng.GradeAnswerForQuestion("arith.mult.concept", "3 groups of 4 = ?", "12", "12"); !ok34.Correct || ok34.Diagnosis != "" {
		t.Fatalf("T3C-R1 mult.concept 3 groups of 4 = 12 must pass cleanly: %+v", ok34)
	}
	if res := eng.GradeAnswerForQuestion("arith.mult.concept", "3 groups of 4 = ?", "12", "7"); res.Correct ||
		strings.Contains(strings.ToLower(res.Diagnosis), "not addition") ||
		!strings.Contains(res.Diagnosis, "3 + 4 adds the group count to the group size") ||
		!strings.Contains(res.Diagnosis, "Count 4 a total of 3 times") {
		t.Fatalf("T3C-R1 mult.concept 3x4->7 cue mismatch: %+v", res)
	}
	qDivShare := "We have 20 lights shared equally among 4 rows. How many lights are in each row?"
	for _, tc := range []struct {
		q, ans, wantSub, forbidSub string
	}{
		{qDivC, "16", "16 lights remain after filling 1 row of 4", "not addition"},
		{qDivC, "24", "24 combines 20 lights with 4 lights per row", "remain after"},
		{qDivShare, "16", "16 lights remain after giving 1 light to each of the 4 rows", "not subtraction"},
		{qDivShare, "24", "24 combines 20 lights with 4 rows", "remain after"},
	} {
		res := eng.GradeAnswerForQuestion("arith.div.concept", tc.q, "5", tc.ans)
		lowD := strings.ToLower(res.Diagnosis)
		if res.Correct || !strings.Contains(res.Diagnosis, tc.wantSub) || strings.Contains(lowD, tc.forbidSub) || strings.Contains(lowD, "not addition") || strings.Contains(lowD, "not subtraction") {
			t.Fatalf("T3C-R2 div.concept cue mismatch for %q ans=%q: %+v", tc.q, tc.ans, res)
		}
	}

	// Flag-off parity: Grade 4 off keeps default behavior unaffected.
	if resOff := engOff.GradeAnswerForQuestion("arith.div.concept", qDivC, "5", "5 rows"); resOff.Correct {
		t.Fatalf("flag-off div.concept should not run Grade 4 unit stripper")
	}
}

var g4SubZerosNumRe = regexp.MustCompile(`\d{1,3}(?:,\d{3})+|\d+`)

func parseG4SubZerosFact(question, answer string) (whole, part1, part2 int, ok bool) {
	rawNums := g4SubZerosNumRe.FindAllString(question, -1)
	if len(rawNums) != 2 {
		return 0, 0, 0, false
	}
	a, errA := strconv.Atoi(strings.ReplaceAll(rawNums[0], ",", ""))
	b, errB := strconv.Atoi(strings.ReplaceAll(rawNums[1], ",", ""))
	ans, errAns := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(answer), ",", ""))
	if errA != nil || errB != nil || errAns != nil {
		return 0, 0, 0, false
	}
	return a, b, ans, true
}

func matchesTaughtSubZerosFact(question, answer string) (string, bool) {
	whole, p1, p2, ok := parseG4SubZerosFact(question, answer)
	if !ok {
		return "", false
	}
	if p1 > p2 {
		p1, p2 = p2, p1
	}
	taught := []struct {
		label            string
		w, small, larger int
	}{
		{"{400,158,242}", 400, 158, 242},
		{"{3000,1458,1542}", 3000, 1458, 1542},
		{"{502400,168735,333665}", 502400, 168735, 333665},
	}
	for _, tf := range taught {
		if whole == tf.w && p1 == tf.small && p2 == tf.larger {
			return tf.label, true
		}
	}
	return "", false
}

func TestGrade4BlindReviewHoldRepairsAndSentinelGuards(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// Deterministic Sentinel detector unit checks: both orientations of every
	// taught subtraction-across-zeros fact must trigger, while benign large
	// numbers sharing digit substrings (400,766 minus 331,158 = 69,608) and
	// legitimate pairs with the same whole (400 - 164 = 236) must pass cleanly.
	forbiddenChecks := []struct {
		q, ans, want string
	}{
		{"What is 400 minus 158? (enter a number)", "242", "{400,158,242}"},
		{"What is 400 minus 242? (enter a number)", "158", "{400,158,242}"},
		{"400 minus a number equals 158. What is the number? (enter a number)", "242", "{400,158,242}"},
		{"400 minus a number equals 242. What is the number? (enter a number)", "158", "{400,158,242}"},
		{"What is 3,000 minus 1,458? (enter a number)", "1542", "{3000,1458,1542}"},
		{"3,000 minus a number equals 1,542. What is the number? (enter a number)", "1458", "{3000,1458,1542}"},
		{"What is 502,400 minus 168,735? (enter a number)", "333665", "{502400,168735,333665}"},
		{"What is 502,400 minus 333,665? (enter a number)", "168735", "{502400,168735,333665}"},
	}
	for _, tc := range forbiddenChecks {
		if got, hit := matchesTaughtSubZerosFact(tc.q, tc.ans); !hit || got != tc.want {
			t.Fatalf("M1 Sentinel detector missed taught fact %s on q=%q ans=%q (hit=%v got=%q)", tc.want, tc.q, tc.ans, hit, got)
		}
	}
	benignChecks := []struct {
		q, ans string
	}{
		{"What is 400,766 minus 331,158? (enter a number)", "69608"},
		{"What is 400 minus 164? (enter a number)", "236"},
		{"3,000 minus a number equals 1,425. What is the number? (enter a number)", "1575"},
	}
	for _, tc := range benignChecks {
		if got, hit := matchesTaughtSubZerosFact(tc.q, tc.ans); hit {
			t.Fatalf("M1 Sentinel detector false alarm %s on benign q=%q ans=%q", got, tc.q, tc.ans)
		}
	}

	// Sentinel M1 guard: arith.sub.zeros must never serve authored worked-example
	// facts {400,158,242}, {3000,1458,1542} or {502400,168735,333665} in either
	// orientation across KP 1, KP 2, KP 3 or KP 0, while still serving other
	// legitimate pairs with the same wholes (400 and 3,000).
	sawValid400KP1, sawValid400KP2, sawValid3000KP2 := false, false, false
	for _, kp := range []int{0, 1, 2, 3} {
		for i := 0; i < 600; i++ {
			p, err := reg.GenerateContext("arith.sub.zeros", generator.GeneratorContext{
				Difficulty: 0.35 + float64(i%3)*0.25,
				Seed:       int64(91000 + kp*1000 + i),
				KPOrdinal:  kp,
			})
			if err != nil {
				t.Fatal(err)
			}
			whole, p1, p2, ok := parseG4SubZerosFact(p.Question, p.Answer)
			if !ok || p1+p2 != whole {
				t.Fatalf("M1 Sentinel: arith.sub.zeros KP %d unparseable or inconsistent fact: q=%q ans=%q", kp, p.Question, p.Answer)
			}
			if factLabel, hit := matchesTaughtSubZerosFact(p.Question, p.Answer); hit {
				t.Fatalf("M1 Sentinel: arith.sub.zeros KP %d leaked taught %s fact: q=%q ans=%q", kp, factLabel, p.Question, p.Answer)
			}
			if kp == 1 && whole == 400 {
				sawValid400KP1 = true
			}
			if kp == 2 && whole == 400 {
				sawValid400KP2 = true
			}
			if kp == 2 && whole == 3000 {
				sawValid3000KP2 = true
			}
		}
	}
	if !sawValid400KP1 || !sawValid400KP2 || !sawValid3000KP2 {
		t.Fatalf("M1 positive controls missing (400/3,000 non-worked pairs must stay reachable): kp1_400=%v kp2_400=%v kp2_3000=%v", sawValid400KP1, sawValid400KP2, sawValid3000KP2)
	}

	// M2 + m5 guard: frac.basics.equivalent never uses the ?/d single-numerator trap,
	// uses a whole-fraction prompt for missing_numerator and distributes base fractions
	// without over-sampling 1/2.
	baseCounts := make(map[string]int)
	kindCounts := make(map[string]int)
	const eqDraws = 660
	for i := 0; i < eqDraws; i++ {
		p, err := reg.GenerateContext("frac.basics.equivalent", generator.GeneratorContext{
			Difficulty: 0.4,
			Seed:       int64(97000 + i),
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, `\frac{?}`) {
			t.Fatalf("M2: frac.basics.equivalent still contains ?/d trap: %q", p.Question)
		}
		kindCounts[p.Facts["kind"]]++
		if p.Facts["kind"] == "missing_numerator" && !strings.HasPrefix(p.Question, "Write a fraction equal to ") {
			t.Fatalf("M2: unexpected missing_numerator prompt: %q", p.Question)
		}
		baseKey := p.Facts["num"] + "/" + p.Facts["den"]
		baseCounts[baseKey]++
		if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("M2: frac.basics.equivalent rejected own full answer %q on %q", p.Answer, p.Question)
		}
	}
	if len(baseCounts) < 11 {
		t.Fatalf("m5: expected all 11 reduced base fractions in frac.basics.equivalent, got %d (%v)", len(baseCounts), baseCounts)
	}
	if baseCounts["1/2"] > eqDraws/6 {
		t.Fatalf("m5: 1/2 over-represented in frac.basics.equivalent (%d/%d): %v", baseCounts["1/2"], eqDraws, baseCounts)
	}
	for _, k := range []string{"strip", "number_line", "missing_numerator"} {
		if kindCounts[k] == 0 {
			t.Fatalf("M2: missing frac.basics.equivalent kind %q in %v", k, kindCounts)
		}
	}
	// Grader checks on the new whole-fraction stem: 4/8 passes, 3/8 and 2/4 fail with accurate cues.
	qEq := `Write a fraction equal to \(\frac{1}{2}\) with denominator 8.`
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qEq, "4/8", "4/8"); !res.Correct {
		t.Fatalf("M2: expected 4/8 to pass on %q: %+v", qEq, res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qEq, "4/8", "3/8"); res.Correct {
		t.Fatalf("M2: expected 3/8 to fail on %q: %+v", qEq, res)
	}
	if res := eng.GradeAnswerForQuestion("frac.basics.equivalent", qEq, "4/8", "2/4"); res.Correct || !strings.Contains(res.Feedback, "value matches") {
		t.Fatalf("M2: expected 2/4 to fail with equivalent-value scaling cue on %q: %+v", qEq, res)
	}

	t.Run("ReviewSkipsPriorMissedPrompt", func(t *testing.T) {
		const missedStem = "A spinner arrow turns through 7/12 of a full 360-degree circle. How many degrees did it turn?"
		const missedRecorded = missedStem + "\n\nA) 30 degrees\n\nB) 120 degrees\n\nC) 210 degrees\n\nD) 240 degrees"
		const missedShuffled = missedStem + "\n\nA) 135 degrees\n\nB) 270 degrees\n\nC) 210 degrees\n\nD) 225 degrees"
		const freshPrompt = "A clock dial hand turns through 2/3 of a full 360-degree circle. How many degrees did it turn?\n\nA) 72 degrees\n\nB) 120 degrees\n\nC) 240 degrees\n\nD) 270 degrees"

		runCase := func(t *testing.T, grade4 bool, recordPriorMiss bool) *engine.Question {
			t.Helper()
			if grade4 {
				t.Setenv("MATHUA_GRADE4", "1")
			} else {
				t.Setenv("MATHUA_GRADE4", "0")
			}
			dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
			if err != nil {
				t.Fatal(err)
			}
			store, err := storage.NewSQLiteStore(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { store.Close() })
			reg := generator.NewRegistry()
			calls := 0
			reg.Register("geo.basic.angles", reviewSeqGen{
				fn: func() generator.Problem {
					calls++
					if calls == 1 {
						return generator.Problem{Question: missedShuffled, Answer: "210 degrees", Explanation: "7 x 30 = 210."}
					}
					return generator.Problem{Question: freshPrompt, Answer: "240 degrees", Explanation: "2 x 120 = 240."}
				},
			})
			e := engine.New(store, dag, reg, nil, nil)
			st, err := store.CreateStudent("review-fresh-miss")
			if err != nil {
				t.Fatal(err)
			}
			past := time.Now().UTC().Add(-48 * time.Hour)
			due := time.Now().UTC().Add(-1 * time.Hour)
			if err := store.UpsertProgress(&storage.ConceptProgress{
				StudentID: st.ID, ConceptID: "geo.basic.points_lines",
				Status: "MASTERED", Streak: 5, Attempts: 5, MasteredAt: &past, LastAttempted: &past,
			}); err != nil {
				t.Fatal(err)
			}
			if err := store.UpsertProgress(&storage.ConceptProgress{
				StudentID: st.ID, ConceptID: "geo.basic.angles",
				Status: "MASTERED", Streak: 5, Attempts: 6,
				SM2EFactor: 2.5, SM2Interval: 2, SM2Repetitions: 1,
				MasteredAt: &past, LastAttempted: &past, LastReviewed: &past, NextReviewDue: &due,
			}); err != nil {
				t.Fatal(err)
			}
			sess, err := store.CreateSession(st.ID)
			if err != nil {
				t.Fatal(err)
			}
			if recordPriorMiss {
				if _, err := store.RecordAttempt(storage.AttemptEntry{
					SessionID: sess.ID, StudentID: st.ID, ConceptID: "geo.basic.angles",
					Question: missedRecorded, Answer: "A", Expected: "210 degrees",
					Correct: false, Source: "practice", Timestamp: past,
				}); err != nil {
					t.Fatal(err)
				}
			}
			q, err := e.NextReviewQuestion(sess.ID, st.ID)
			if err != nil || q == nil {
				t.Fatalf("NextReviewQuestion(grade4=%v, priorMiss=%v): q=%+v err=%v", grade4, recordPriorMiss, q, err)
			}
			return q
		}

		// Grade 4 with a prior missed practice prompt must skip the disclosed stem
		// (even with shuffled options) and serve the fresh review item.
		if q := runCase(t, true, true); q.Question != freshPrompt {
			t.Fatalf("Grade 4 review repeated previously missed stem: got %q, want %q", q.Question, freshPrompt)
		}
		// Nearby valid control: a learner with no prior attempt still gets the first draw.
		if q := runCase(t, true, false); q.Question != missedShuffled {
			t.Fatalf("Grade 4 review without prior miss should serve first draw: got %q", q.Question)
		}
		// Flag-off control: upstream review generation remains untouched.
		if q := runCase(t, false, true); q.Question != missedShuffled {
			t.Fatalf("flag-off review must stay unchanged: got %q", q.Question)
		}
	})
}

type reviewSeqGen struct {
	fn func() generator.Problem
}

func (g reviewSeqGen) Generate(generator.GeneratorContext) generator.Problem {
	return g.fn()
}

// TestGrade4AnswerIntegrityFormatAndGradingSentinel locks EU-01 end to end across
// all 74 approved Grade 4 topics:
//   - Every whole-number, money and remainder concept never advertises fractions
//     in AnswerFormatFor under Grade 4 mode.
//   - Valid whole numbers, comma-formatted numbers and equivalent trailing-zero
//     decimals (42, 65,103, 17,000, 189.0) are accepted.
//   - Disallowed fraction forms (84/2, 83/2, 65103/1, 65104/1) and arithmetic
//     expressions (21 * 2, 80027 - 14924) are rejected without expression bypass.
//   - Fraction and decimal concepts continue advertising fraction/mixed forms.
//   - Flag-off (MATHUA_GRADE4=0) AnswerFormatFor remains untouched.
func TestGrade4AnswerIntegrityFormatAndGradingSentinel(t *testing.T) {
	dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
	if err != nil {
		t.Fatal(err)
	}
	_, reg := newGrade4TestEngine(t, true)
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	t.Setenv("MATHUA_GRADE4", "1")
	engG4 := engine.New(store, dag, reg, nil, nil)
	t.Setenv("MATHUA_GRADE4", "0")
	engOff := engine.New(store, dag, reg, nil, nil)

	// Use the actual anchored verdict. Equal values can still be the wrong
	// requested form, and an identical form needs no extra explanation.
	t.Run("fraction_format_before_submission", func(t *testing.T) {
		const plank = "A plank is cut into 8 pieces of different sizes. You paint 4 of them. Does counting the pieces prove that 4/8 of the plank is painted?\n\nA) no\n\nB) yes"
		const cid = "frac.basics.concept"
		if f := engG4.AnswerFormatForQuestion(cid, plank); f.Hint != "Tap an option or type its letter." || f.InputMode != "text" || f == engOff.AnswerFormatForQuestion(cid, plank) {
			t.Errorf("choice must override the concept's numeric format for Grade 4: %+v", f)
		}
		if !engG4.GradeAnswerForQuestion(cid, plank, "no", "A").Correct || engG4.GradeAnswerForQuestion(cid, plank, "no", "B").Correct {
			t.Error("the visible letters must grade against the served choices")
		}
		for _, tc := range []struct{ id, question, key, decimal, equivalent string }{
			{"frac.add.same", "1/5 + 3/5 = ?", "4/5", "0.8", "8/10"},
			{"frac.sub.same", "3/4 - 1/4 = ?", "2/4", "0.5", "1/2"},
			{"frac.mult.whole", "2 times 1/5", "2/5", "0.4", "4/10"},
			{"frac.basics.concept", "What fraction of 4 equal parts is 3 parts?", "3/4", "0.75", "6/8"},
		} {
			form := engG4.AnswerFormatForQuestion(tc.id, tc.question)
			hint := form.Hint
			if form.InputMode != "text" || !strings.Contains(hint, "whole number") || !strings.Contains(hint, "fraction") || !strings.Contains(hint, "mixed number") ||
				hint == engOff.AnswerFormatForQuestion(tc.id, tc.question).Hint {
				t.Errorf("%s: fraction format unclear or leaked into flag-off: %q", tc.id, hint)
			}
			for _, input := range []string{tc.key, tc.equivalent, tc.decimal} {
				got := engG4.GradeAnswerForQuestion(tc.id, tc.question, tc.key, input)
				if got.Correct != (input != tc.decimal) {
					t.Errorf("%s: changed grading for %q: %+v", tc.id, input, got)
				}
			}
		}
	})

	for i, tc := range []struct {
		id, question, key, answer, link string
		correct                         bool
	}{
		{"frac.mixed.convert", "Convert 20/8 to a mixed number.", "2 4/8", "2 1/2", "2 1/2 = 2 4/8.", true},
		{"frac.mixed.convert", "Convert 2 2/6 to an improper fraction.", "14/6", "7/3", "7/3 = 14/6.", true},
		{"frac.mixed.sub", "Subtract the mixed numbers 6 4/12 - 3 1/12.", "3 3/12", "3 1/4", "3 1/4 = 3 3/12.", true},
		{"frac.mixed.convert", "Convert 20/8 to a mixed number.", "2 4/8", "2 4/8", "", true},
		{"frac.mixed.convert", "Convert 14/4 to a mixed number.", "3 2/4", "7/2", "", false},
		{"frac.mixed.convert", "Convert 14/4 to a mixed number.", "3 2/4", "3 1/4", "", false},
	} {
		st, err := store.CreateStudent(fmt.Sprintf("Form contrast %d", i))
		if err != nil {
			t.Fatal(err)
		}
		work := "Worked answer: " + tc.key
		engG4.SetStudyAnchorBatch(st.ID, tc.id, map[string]engine.Anchor{tc.question: {Answer: tc.key, Explanation: work}})
		got, err := engG4.SubmitStudyAnswer(st.ID, tc.id, tc.answer, 7, tc.question)
		if err != nil || got.Correct != tc.correct || !strings.Contains(got.Explanation, work) {
			t.Fatalf("form grade or working changed on %q: %+v %v", tc.answer, got, err)
		}
		if tc.link != "" && !strings.HasPrefix(got.Explanation, tc.link) {
			t.Errorf("missing connection %q before %q", tc.link, got.Explanation)
		}
		if strings.Contains(got.Explanation, "Both show the same amount.") != (tc.link != "") {
			t.Errorf("misplaced equivalence on %q: %q", tc.answer, got.Explanation)
		}
	}

	// 1. All 74 topics: advertised hints match grader expectations.
	topics := append([]concepts.Grade4Topic{{ID: "arith.mult.double"}}, concepts.Grade4ReviewedTopics()...)
	for _, topic := range topics {
		af := engG4.AnswerFormatFor(topic.ID)
		hintLower := strings.ToLower(af.Hint)
		if (topic.ID == "frac.basics.number_line" || topic.ID == "frac.basics.equivalent") && af.Hint != "Answer with a fraction." {
			t.Errorf("%s requires a fraction but advertises %q", topic.ID, af.Hint)
		}
		if engine.IsGrade4WholeNumberConcept(topic.ID) {
			if strings.Contains(hintLower, "fraction") || strings.Contains(hintLower, "mixed number") {
				t.Fatalf("EU-01 Sentinel: whole-number concept %s advertises fraction hint %q", topic.ID, af.Hint)
			}
		}
		if topic.ID == "arith.money.change" || topic.ID == "arith.div.remainder" || topic.ID == "arith.div.long" {
			if strings.Contains(hintLower, "fraction") {
				t.Fatalf("EU-01 Sentinel: %s must not advertise fraction hint %q", topic.ID, af.Hint)
			}
		}
	}
	if got := engG4.AnswerFormatFor("arith.mult.double").Hint; got != "Answer with a whole number." {
		t.Fatalf("EU-01 Sentinel: arith.mult.double hint = %q, want whole-number hint", got)
	}
	if got := engG4.AnswerFormatFor("arith.sub.zeros").Hint; got != "Answer with a whole number." {
		t.Fatalf("EU-01 Sentinel: arith.sub.zeros hint = %q, want whole-number hint", got)
	}
	if got := engG4.AnswerFormatFor("arith.dec.add").Hint; !strings.Contains(strings.ToLower(got), "fraction") {
		t.Fatalf("EU-01 Sentinel: arith.dec.add should keep fraction/mixed hint, got %q", got)
	}
	if got := engOff.AnswerFormatFor("arith.mult.double").Hint; !strings.Contains(strings.ToLower(got), "fraction") {
		t.Fatalf("EU-01 Sentinel: flag-off arith.mult.double hint must stay unchanged, got %q", got)
	}

	// 2. Exact EU-01 grader contracts and controls.
	cases := []struct {
		label       string
		cid         string
		question    string
		expected    string
		submitted   string
		wantCorrect bool
	}{
		{"mult_plain_42", "arith.mult.double", "What is 21 × 2?", "42", "42", true},
		{"mult_decimal_zero", "arith.mult.double", "What is 21 × 2?", "42", "42.0", true},
		{"mult_equiv_frac_blocked", "arith.mult.double", "What is 21 × 2?", "42", "84/2", false},
		{"mult_wrong_frac_blocked", "arith.mult.double", "What is 21 × 2?", "42", "83/2", false},
		{"mult_wrong_neighbor", "arith.mult.double", "What is 21 × 2?", "42", "43", false},
		{"mult_expr_bypass_blocked", "arith.mult.double", "What is 21 × 2?", "42", "21 * 2", false},
		{"sub_plain_65103", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65103", true},
		{"sub_comma_65103", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65,103", true},
		{"sub_decimal_zero", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65103.0", true},
		{"sub_equiv_frac_blocked", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65103/1", false},
		{"sub_wrong_frac_blocked", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65104/1", false},
		{"sub_wrong_neighbor", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "65104", false},
		{"sub_expr_bypass_blocked", "arith.sub.zeros", "What is 80,027 minus 14,924?", "65103", "80027 - 14924", false},
		{"round_comma_17000", "arith.round.thousands", "Round 16,800 to the nearest 1,000.", "17000", "17,000", true},
		{"add_trailing_zero_189", "arith.add.triple", "What is 125 + 64?", "189", "189.0", true},
		{"exp_kp2_comma_6048", "arith.place.expanded", "Write 6,000 + 40 + 8 as a single whole number. (enter a number)", "6048", "6,048", true},
		{"exp_kp2_plain_6048", "arith.place.expanded", "Write 6,000 + 40 + 8 as a single whole number. (enter a number)", "6048", "6048", true},
		{"exp_kp2_frac_6048_1", "arith.place.expanded", "Write 6,000 + 40 + 8 as a single whole number. (enter a number)", "6048", "6048/1", false},
		{"exp_kp2_frac_6049_1", "arith.place.expanded", "Write 6,000 + 40 + 8 as a single whole number. (enter a number)", "6048", "6049/1", false},
		{"exp_kp2_wrong_6049", "arith.place.expanded", "Write 6,000 + 40 + 8 as a single whole number. (enter a number)", "6048", "6,049", false},
		{"exp_kp1_list_ok", "arith.place.expanded", "Write the nonzero place values of 4,305.", "4000,300,5", "4,000 + 300 + 5", true},
	}
	for _, tc := range cases {
		res := engG4.GradeAnswerForQuestion(tc.cid, tc.question, tc.expected, tc.submitted)
		if res.Correct != tc.wantCorrect {
			t.Fatalf("EU-01 Sentinel [%s]: GradeAnswerForQuestion(%s, %q, %q) = %+v, want correct=%v",
				tc.label, tc.cid, tc.expected, tc.submitted, res, tc.wantCorrect)
		}
	}

	// 3. Mixed-format topic prompt-level alignment (R1):
	//    arith.place.expanded KP 2/3 and stat.data.line_plot scaled bar graphs must
	//    advertise whole-number form and classify as whole-number prompts, while
	//    KP 1 comma lists and fractional line plots keep their list/fraction forms.
	qExpKP2 := "Write 6,000 + 40 + 8 as a single whole number. (enter a number)"
	if !engine.IsGrade4WholeNumberPrompt("arith.place.expanded", qExpKP2) {
		t.Fatalf("EU-01 R1: expected arith.place.expanded KP2 to classify as whole-number prompt")
	}
	if af := engG4.AnswerFormatForQuestion("arith.place.expanded", qExpKP2); af.Hint != "Answer with a whole number." || af.InputMode != "numeric" {
		t.Fatalf("EU-01 R1: arith.place.expanded KP2 AnswerFormatForQuestion = %+v, want whole-number numeric", af)
	}
	if afOff := engOff.AnswerFormatForQuestion("arith.place.expanded", qExpKP2); afOff.Hint == "Answer with a whole number." {
		t.Fatalf("EU-01 R1: flag-off arith.place.expanded KP2 must stay unchanged, got %+v", afOff)
	}
	for _, kp := range []int{1, 2, 3} {
		p, perr := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(74100 + kp),
			KPOrdinal:  kp,
		})
		if perr != nil {
			t.Fatal(perr)
		}
		isWN := engine.IsGrade4WholeNumberPrompt("arith.place.expanded", p.Question)
		af := engG4.AnswerFormatForQuestion("arith.place.expanded", p.Question)
		if kp == 1 {
			if isWN || strings.Contains(strings.ToLower(af.Hint), "whole number") {
				t.Fatalf("EU-01 R1: arith.place.expanded KP1 must keep list format, got isWN=%v af=%+v q=%q", isWN, af, p.Question)
			}
		} else {
			if !isWN || af.Hint != "Answer with a whole number." {
				t.Fatalf("EU-01 R1: arith.place.expanded KP%d sibling must require whole number, got isWN=%v af=%+v q=%q", kp, isWN, af, p.Question)
			}
			if res := engG4.GradeAnswerForQuestion("arith.place.expanded", p.Question, p.Answer, p.Answer+"/1"); res.Correct {
				t.Fatalf("EU-01 R1: arith.place.expanded KP%d sibling must reject fraction %s/1", kp, p.Answer)
			}
		}
	}
	qScaledBar := "Scaled bar graph (each bar = 5 books): Room A has 3 bars. How many books?"
	if !engine.IsGrade4WholeNumberPrompt("stat.data.line_plot", qScaledBar) || engG4.AnswerFormatForQuestion("stat.data.line_plot", qScaledBar).Hint != "Answer with a whole number." {
		t.Fatalf("EU-01 R1: stat.data.line_plot scaled bar graph must advertise whole-number form")
	}
	qPlotCount := "Line plot (ribbon lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1/2: X | 1: XXX | 1 3/4: XX. How many ribbons measure at least 1/2 inch? (enter a number)"
	if !engine.IsGrade4WholeNumberPrompt("stat.data.line_plot", qPlotCount) || engG4.AnswerFormatForQuestion("stat.data.line_plot", qPlotCount).Hint != "Answer with a whole number." {
		t.Fatalf("EU-01 R1: stat.data.line_plot KP1 count prompt must advertise whole-number form")
	}
	if res := engG4.GradeAnswerForQuestion("stat.data.line_plot", qPlotCount, "6", "6/1"); res.Correct {
		t.Fatalf("EU-01 R1: stat.data.line_plot KP1 count prompt must reject fraction 6/1")
	}
	if res := engG4.GradeAnswerForQuestion("stat.data.line_plot", qPlotCount, "6", "6"); !res.Correct {
		t.Fatalf("EU-01 R1: stat.data.line_plot KP1 count prompt must accept whole number 6")
	}
	qFracPlot := "What is the difference between the longest and shortest ribbon on the line plot?"
	if engine.IsGrade4WholeNumberPrompt("stat.data.line_plot", qFracPlot) {
		t.Fatalf("EU-01 R1: fractional line plot prompt must not be classified as whole-number-only")
	}
	for prompt, want := range map[string]string{
		"A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 7 steps past 0.0?": "Write a decimal.",
		"Write 0.87 as a fraction.":    "Write your answer as a fraction.",
		"Write 4.2 as a mixed number.": "Write a mixed number.",
		"Write 7/10 as a decimal.":     "Write a decimal.",
	} {
		if f := engG4.AnswerFormatForQuestion("arith.dec.intro", prompt); f.Hint != want || f.InputMode != "text" {
			t.Errorf("%s: got %+v, want %s with text input", prompt, f, want)
		}
	}
	qDecCount := "How many hundredths equal 0.4? (enter a number)"
	if !engine.IsGrade4WholeNumberPrompt("arith.dec.intro", qDecCount) || engG4.AnswerFormatForQuestion("arith.dec.intro", qDecCount).Hint != "Answer with a whole number." {
		t.Fatalf("EU-01 R1: arith.dec.intro KP2 how many hundredths must advertise whole-number form")
	}
	if res := engG4.GradeAnswerForQuestion("arith.dec.intro", qDecCount, "40", "40/1"); res.Correct {
		t.Fatalf("EU-01 R1: arith.dec.intro KP2 how many hundredths must reject fraction 40/1")
	}
	if res := engG4.GradeAnswerForQuestion("arith.dec.intro", qDecCount, "40", "40"); !res.Correct {
		t.Fatalf("EU-01 R1: arith.dec.intro KP2 how many hundredths must accept whole number 40")
	}
	// A single skill has exact divisions and two-part answers. A phone must
	// offer the letter R only when the learner needs both fields.
	const long = "Divide 4,518 by 7. Write the quotient and remainder using the letter R."
	pair := engG4.AnswerFormatForQuestion("arith.div.long", long)
	if pair.InputMode != "text" || pair.Hint != "Write the quotient, the letter R and the remainder." ||
		engine.IsGrade4WholeNumberPrompt("arith.div.long", long) {
		t.Fatalf("wrong two-part answer format: %+v", pair)
	}
	if engOff.AnswerFormatForQuestion("arith.div.long", long) != engOff.AnswerFormatFor("arith.div.long") {
		t.Fatal("family division format applied outside Grade 4")
	}
	for cid, question := range map[string]string{
		"arith.div.long":      "What is 530 ÷ 5? (enter a number)",
		"arith.div.remainder": "What is the remainder when 52 is divided by 8?",
	} {
		format := engG4.AnswerFormatForQuestion(cid, question)
		if !engine.IsGrade4WholeNumberPrompt(cid, question) || format.InputMode != "numeric" || format.Hint != "Answer with a whole number." {
			t.Errorf("wrong single-part answer format for %s: %+v", cid, format)
		}
	}
	for _, input := range []string{"645 R 3", "645 R 4", "645 R 7", "644 R 3"} {
		if got := engG4.GradeAnswerForQuestion("arith.div.long", long, "645 R 3", input); got.Correct != (input == "645 R 3") {
			t.Errorf("unexpected verdict for %s: %+v", input, got)
		}
	}
	qDecConvert := "Write 0.4 as a fraction."
	if engine.IsGrade4WholeNumberPrompt("arith.dec.intro", qDecConvert) {
		t.Fatalf("EU-01 R1: arith.dec.intro decimal-to-fraction conversion must not be whole-number-only")
	}

	// 4. DIV-01: arith.div.concept numeric prompts must accept the lesson's own
	//    full unit wording ("rows of lights" on grouping, "lights in each row"
	//    and "lights per row" on sharing) while rejecting opposite units, wrong
	//    counts, unrelated words and unevaluated expressions and keeping
	//    multiple-choice and flag-off behavior unchanged.
	t.Run("div_concept_full_unit_wording", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			kp          int
			wantSub     string
			goodPhrases func(q string) []string
			badPhrases  func(q, wrong string) []string
		}{
			{
				name:    "sharing",
				kp:      1,
				wantSub: "how many lights",
				goodPhrases: func(q string) []string {
					return []string{q, q + " lights", q + " lights per row", q + " lights in each row", q + "  Lights In Each Row."}
				},
				badPhrases: func(q, wrong string) []string {
					return []string{
						q + " rows", q + " rows of lights",
						wrong + " lights in each row", wrong + " lights per row",
						q + " extra lights", q + " total lights", q + " apples",
					}
				},
			},
			{
				name:    "grouping",
				kp:      2,
				wantSub: "how many rows",
				goodPhrases: func(q string) []string {
					return []string{q, q + " rows", q + " rows of lights", q + "  Rows of Lights."}
				},
				badPhrases: func(q, wrong string) []string {
					return []string{
						q + " lights", q + " lights per row", q + " lights in each row",
						wrong + " rows of lights", wrong + " rows",
						q + " extra lights", q + " total lights", q + " apples",
					}
				},
			},
		} {
			// Pair actual generated unit-choice answer text with actual generated numeric prompts.
			choiceAnswers := map[string]string{}
			numericPrompts := map[string]generator.Problem{}
			for seed := int64(51000); seed < 51400; seed++ {
				p, perr := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{
					Difficulty: 0.5, Seed: seed, KPOrdinal: tc.kp,
				})
				if perr != nil {
					t.Fatal(perr)
				}
				if strings.Contains(p.Question, "What does ") {
					// Choice answer is e.g. "4 lights per row" or "4 rows of lights".
					parts := strings.SplitN(strings.TrimSpace(p.Answer), " ", 2)
					if len(parts) == 2 {
						if _, ok := choiceAnswers[parts[0]]; !ok {
							choiceAnswers[parts[0]] = p.Answer
						}
					}
				} else if strings.Contains(strings.ToLower(p.Question), tc.wantSub) {
					if _, ok := numericPrompts[p.Answer]; !ok {
						numericPrompts[p.Answer] = p
					}
				}
			}
			paired := 0
			for quot, p := range numericPrompts {
				choiceText, ok := choiceAnswers[quot]
				if !ok {
					continue
				}
				paired++
				qInt, err := strconv.Atoi(quot)
				if err != nil {
					t.Fatalf("%s non-int quotient %q", tc.name, quot)
				}
				wrong := strconv.Itoa(qInt + 1)
				if res := engG4.GradeAnswerForQuestion("arith.div.concept", p.Question, p.Answer, choiceText); !res.Correct {
					t.Fatalf("DIV-01 %s rejected its own unit-choice wording %q for %q: %+v", tc.name, choiceText, p.Question, res)
				}
				for _, good := range tc.goodPhrases(quot) {
					if res := engG4.GradeAnswerForQuestion("arith.div.concept", p.Question, p.Answer, good); !res.Correct {
						t.Fatalf("DIV-01 %s rejected valid answer %q for %q: %+v", tc.name, good, p.Question, res)
					}
				}
				for _, bad := range tc.badPhrases(quot, wrong) {
					if res := engG4.GradeAnswerForQuestion("arith.div.concept", p.Question, p.Answer, bad); res.Correct {
						t.Fatalf("DIV-01 %s accepted invalid answer %q for %q: %+v", tc.name, bad, p.Question, res)
					}
				}
				// Unevaluated expressions with or without unit phrases must stay uncredited.
				nums := regexp.MustCompile(`\d+`).FindAllString(p.Question, 2)
				if len(nums) == 2 {
					exprs := []string{
						nums[0] + "/" + nums[1],
						nums[0] + " ÷ " + nums[1],
						nums[0] + " / " + nums[1] + " " + strings.SplitN(choiceText, " ", 2)[1],
						nums[0] + " ÷ " + nums[1] + " " + strings.SplitN(choiceText, " ", 2)[1],
					}
					if tc.name == "sharing" {
						exprs = append(exprs, nums[0]+" ÷ "+nums[1]+" lights in each row")
					}
					for _, expr := range exprs {
						if res := engG4.GradeAnswerForQuestion("arith.div.concept", p.Question, p.Answer, expr); res.Correct {
							t.Fatalf("DIV-01 %s accepted unevaluated expression %q for %q", tc.name, expr, p.Question)
						}
					}
				}
			}
			if paired < 5 {
				t.Fatalf("DIV-01 %s expected >=5 generated choice-to-numeric pairs, got %d", tc.name, paired)
			}
		}

		// Exact reported blind-learner cases + flag-off parity + MC preservation.
		qGroup := "We have 20 lights. We put 5 lights in each row. How many rows do we need?"
		qShare := "We have 20 lights shared equally among 5 rows. How many lights are in each row?"
		if !engG4.GradeAnswerForQuestion("arith.div.concept", qGroup, "4", "4 rows of lights").Correct {
			t.Fatal("DIV-01 failed on 4 rows of lights")
		}
		if !engG4.GradeAnswerForQuestion("arith.div.concept", qShare, "4", "4 lights in each row").Correct {
			t.Fatal("DIV-01 failed on 4 lights in each row")
		}
		if engOff.GradeAnswerForQuestion("arith.div.concept", qGroup, "4", "4 rows of lights").Correct ||
			engOff.GradeAnswerForQuestion("arith.div.concept", qShare, "4", "4 lights in each row").Correct {
			t.Fatal("DIV-01 leaked unit stripping into MATHUA_GRADE4=0")
		}
		if !engOff.GradeAnswerForQuestion("arith.div.concept", qGroup, "4", "4").Correct {
			t.Fatal("DIV-01 broke bare numeric grading under MATHUA_GRADE4=0")
		}
		qMC := "We have 20 lights. We put 5 lights in each row. What does 20 ÷ 5 = 4 count?\n\nA) 4 rows of lights\n\nB) 4 lights per row\n\nC) 4 total lights\n\nD) 4 extra lights"
		if !engG4.GradeAnswerForQuestion("arith.div.concept", qMC, "4 rows of lights", "A").Correct ||
			engG4.GradeAnswerForQuestion("arith.div.concept", qMC, "4 rows of lights", "B").Correct {
			t.Fatal("DIV-01 changed multiple-choice grading behavior")
		}
	})
}
