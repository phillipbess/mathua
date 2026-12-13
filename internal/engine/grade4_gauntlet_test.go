package engine_test

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

var (
	gauntletChoiceRe  = regexp.MustCompile(`\n\nA\)\s+`)
	gauntletGenderRe  = regexp.MustCompile(`\b(?:he|she|his|her|him|himself|herself)\b`)
	gauntletLatexFrac = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	gauntletMixedFrac = regexp.MustCompile(`(\d+)\s+\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	gauntletDecNumRe  = regexp.MustCompile(`\b(\d+\.\d+)\b`)
	gauntletInt4Re    = regexp.MustCompile(`\b(\d,\d{3}|\d{4})\b`)
	gauntletEvalRe    = regexp.MustCompile(`(?:Evaluate:|find|What is)\s+(\d+\s*[+\-x]\s*\d+(?:\s*[+\-x]\s*\d+)?)`)
)

// gauntletNormPair canonicalizes an unordered integer pair (a, b) so reversed
// operands ("14x5" vs "5x14") always collide in cross-section overlap checks.
func gauntletNormPair(a, b int) string {
	if a > b {
		a, b = b, a
	}
	return strconv.Itoa(a) + "x" + strconv.Itoa(b)
}

// gauntletCheckNoOverlap fails if any pair in next appears in prior (regardless of order).
func gauntletCheckNoOverlap(prior, next [][2]int) error {
	seen := make(map[string]bool, len(prior))
	for _, p := range prior {
		seen[gauntletNormPair(p[0], p[1])] = true
	}
	for _, p := range next {
		k := gauntletNormPair(p[0], p[1])
		if seen[k] {
			return fmt.Errorf("cross-section memorizer leak: pair %d x %d (%s) repeated across sections", p[0], p[1], k)
		}
	}
	return nil
}

// gauntletCheckPrefixBalance fails when a 4-option MC item exposes a lone
// binary prefix (e.g. 1 "Yes," vs 2+ "No,") or a 1-vs-3 leading-word split
// where the lone leading word is the correct answer (e.g. 1 "Multiply" vs 3 "Add").
func gauntletCheckPrefixBalance(opts map[string]string, correctAnswer string) error {
	if len(opts) != 4 {
		return nil
	}
	pairs := [][2]string{
		{"Even,", "Odd,"},
		{"Yes,", "No,"},
		{"Prime,", "Composite,"},
	}
	for _, pair := range pairs {
		c0, c1 := 0, 0
		for _, text := range opts {
			if strings.HasPrefix(text, pair[0]) {
				c0++
			} else if strings.HasPrefix(text, pair[1]) {
				c1++
			}
		}
		if c0+c1 >= 3 && (c0 == 1 || c1 == 1) {
			return fmt.Errorf("pattern-hunter binary prefix imbalance (%s=%d, %s=%d): %v", pair[0], c0, pair[1], c1, opts)
		}
	}
	firstWords := map[string]int{}
	leadWord := func(s string) string {
		fields := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
		if len(fields) < 3 {
			return ""
		}
		return strings.TrimRight(fields[0], ",:")
	}
	for _, text := range opts {
		if w := leadWord(text); w != "" {
			firstWords[w]++
		}
	}
	if len(firstWords) == 2 {
		ansWord := leadWord(correctAnswer)
		if ansWord != "" && firstWords[ansWord] == 1 {
			return fmt.Errorf("pattern-hunter 1-vs-3 leading-word giveaway (correct %q=1): %v", ansWord, opts)
		}
	}
	return nil
}

// gauntletCheckLetterBalance fails if an MC generator biases one choice letter
// beyond 60% across repeated draws (unshuffled answer key).
func gauntletCheckLetterBalance(counts map[string]int, total int) error {
	if total < 20 {
		return nil
	}
	for letter, c := range counts {
		if float64(c)/float64(total) > 0.60 {
			return fmt.Errorf("pattern-hunter letter bias: %q held %d/%d answers", letter, c, total)
		}
	}
	return nil
}

// gauntletCheckCopier verifies that submitting an unchanged source expression
// earns zero credit on transformation concepts.
func gauntletCheckCopier(grade func(expected, submitted string) grader.Result, expected, copied string) error {
	if copied == "" || copied == expected {
		return nil
	}
	res := grade(expected, copied)
	if res.Correct {
		return fmt.Errorf("copier bypass succeeded: submitted unchanged %q for expected %q", copied, expected)
	}
	return nil
}

// gauntletCheckConfusedMC verifies that a wrong MC submission never triggers
// generic numeric "off by one" diagnosis or "generated instance" boilerplate.
func gauntletCheckConfusedMC(res grader.Result, explanation string) error {
	if res.Correct {
		return fmt.Errorf("confused-learner wrong MC answer was graded correct")
	}
	lowDiag := strings.ToLower(res.Diagnosis)
	if strings.Contains(lowDiag, "off by one") || strings.Contains(lowDiag, "exactly one away") {
		return fmt.Errorf("confused-learner MC miss fired numeric off-by-one diagnosis: %q", res.Diagnosis)
	}
	lowExp := strings.ToLower(explanation)
	if strings.Contains(lowExp, "generated instance") || strings.Contains(lowExp, "fraction or a sine") {
		return fmt.Errorf("boilerplate leaked into explanation: %q", explanation)
	}
	return nil
}

func gauntletExtractCopierInput(conceptID, question string) string {
	switch conceptID {
	case "frac.basics.equivalent":
		if m := gauntletLatexFrac.FindStringSubmatch(question); m != nil {
			return m[1] + "/" + m[2]
		}
	case "frac.mixed.convert":
		if m := gauntletMixedFrac.FindStringSubmatch(question); m != nil {
			return m[1] + " " + m[2] + "/" + m[3]
		}
		if m := gauntletLatexFrac.FindStringSubmatch(question); m != nil {
			return m[1] + "/" + m[2]
		}
	case "arith.dec.intro":
		if m := gauntletDecNumRe.FindStringSubmatch(question); m != nil {
			return m[1]
		}
	case "arith.place.expanded":
		if strings.Contains(question, "nonzero place values") {
			if m := gauntletInt4Re.FindStringSubmatch(question); m != nil {
				return strings.ReplaceAll(m[1], ",", "")
			}
		}
		if strings.Contains(question, "single whole number") {
			if i := strings.Index(question, "Write "); i >= 0 {
				if j := strings.Index(question, " as a single"); j > i+6 {
					return strings.ReplaceAll(question[i+6:j], ",", "")
				}
			}
		}
	case "arith.estimate.sum":
		if m := regexp.MustCompile(`estimate (\d+\s*[+\-]\s*\d+)`).FindStringSubmatch(question); m != nil {
			return m[1]
		}
	case "arith.order_ops.basic", "arith.sub.double", "arith.ops.making_ten":
		if m := gauntletEvalRe.FindStringSubmatch(question); m != nil {
			return strings.ReplaceAll(m[1], "x", "*")
		}
	}
	return ""
}

// TestGrade4GauntletMutationSelfTest proves the Nightfall Gauntlet catches
// deliberately injected defects from historical Batches 1 to 5.
func TestGrade4GauntletMutationSelfTest(t *testing.T) {
	// Mutation 1: Copier bypass (accepting unchanged 8/7 for mixed form).
	brokenGrader := func(expected, submitted string) grader.Result {
		return grader.Result{Correct: true, Score: 1}
	}
	if err := gauntletCheckCopier(brokenGrader, "1 1/7", "8/7"); err == nil {
		t.Fatalf("mutation 1 (copier bypass) escaped gauntlet")
	}

	// Mutation 2: Pattern Hunter binary prefix imbalance (1 Even vs 3 Odd).
	imbalanced := map[string]string{
		"A": "Even, because both factors are even",
		"B": "Odd, because one factor is odd",
		"C": "Odd, because all products are odd",
		"D": "Odd, because multiplying makes odd",
	}
	if err := gauntletCheckPrefixBalance(imbalanced, "Even, because both factors are even"); err == nil {
		t.Fatalf("mutation 2 (prefix imbalance) escaped gauntlet")
	}

	// Mutation 3: Unshuffled MC answer key (always letter A).
	if err := gauntletCheckLetterBalance(map[string]int{"A": 40}, 40); err == nil {
		t.Fatalf("mutation 3 (letter bias) escaped gauntlet")
	}

	// Mutation 4: Reversed-pair cross-section memorizer leak (14x5 vs 5x14).
	if err := gauntletCheckNoOverlap([][2]int{{14, 5}, {16, 25}}, [][2]int{{5, 14}, {22, 5}}); err == nil {
		t.Fatalf("mutation 4 (reversed-pair overlap) escaped gauntlet")
	}

	// Mutation 5: Confused Learner MC miss triggering "off by one" diagnosis.
	if err := gauntletCheckConfusedMC(grader.Result{
		Correct:   false,
		Diagnosis: "You are exactly one away, so a count or a boundary is off by one.",
	}, "Check factors."); err == nil {
		t.Fatalf("mutation 5 (MC off-by-one misfire) escaped gauntlet")
	}

	// Mutation 6: Unevaluated expression copier bypass + extractor non-empty proof.
	extracted := gauntletExtractCopierInput("arith.order_ops.basic", "Evaluate: 5 + 3 x 4 (enter a number)")
	if extracted != "5 + 3 * 4" {
		t.Fatalf("mutation 6 copier extractor drifted: got %q", extracted)
	}
	if err := gauntletCheckCopier(brokenGrader, "17", extracted); err == nil {
		t.Fatalf("mutation 6 (unevaluated expression copier) escaped gauntlet")
	}

	// Mutation 7: 1-Yes / 2-No / 1-Other prefix leak and 1-vs-3 leading-word split.
	if err := gauntletCheckPrefixBalance(map[string]string{
		"A": "Yes, because opposite sides are parallel",
		"B": "No, only right angles are parallel",
		"C": "No, only one pair is parallel",
		"D": "Only if tilted at 45 degrees",
	}, "Yes, because opposite sides are parallel"); err == nil {
		t.Fatalf("mutation 7a (1-Yes/2-No/1-Other leak) escaped gauntlet")
	}
	if err := gauntletCheckPrefixBalance(map[string]string{
		"A": "Multiply 6 x 4 = 24, then add 9",
		"B": "Add 4 + 9 = 13, then multiply by 6",
		"C": "Add 6 + 9 = 15, then multiply by 4",
		"D": "Add 6 + 4 + 9 to get 19",
	}, "Multiply 6 x 4 = 24, then add 9"); err == nil {
		t.Fatalf("mutation 7b (1-vs-3 leading-word split) escaped gauntlet")
	}
}

// TestGrade4NightfallGauntlet exercises the automated Nightfall Gauntlet across
// Grade 4 reviewed concepts (Gates A, C, D and G): self-grading integrity,
// zero boilerplate/gendered pronouns, Copier, Pattern Hunter, Memorizer and
// Confused Learner checks.
func TestGrade4NightfallGauntlet(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// Concept -> KPs to sweep through the automated gauntlet.
	targets := []struct {
		id  string
		kps []int
	}{
		// Batch 1 & 2 core routes
		{"arith.add.single", []int{1}},
		{"arith.add.double", []int{1, 2}},
		{"arith.add.carry", []int{1}},
		{"arith.add.triple", []int{1}},
		{"arith.add.four_digit", []int{1, 2}},
		{"arith.mult.concept", []int{1}},
		{"arith.mult.2_5_10", []int{1}},
		{"arith.mult.tables", []int{1}},
		{"arith.sub.borrow", []int{1}},
		{"arith.sub.zeros", []int{1}},
		{"arith.div.concept", []int{1, 2}},
		{"arith.div.basic", []int{1}},
		{"arith.div.remainder", []int{1}},
		{"arith.div.interpret_remainder", []int{1, 2}},
		{"arith.div.partial_quotients", []int{1, 2}},
		{"arith.place.hundreds", []int{1}},
		{"arith.place.thousands", []int{1}},
		{"arith.place.millions", []int{1}},
		{"arith.round.hundreds", []int{1}},
		{"arith.round.thousands", []int{1}},
		{"arith.ops.near_doubles", []int{1, 2}},
		{"arith.ops.compensation", []int{1, 2}},
		// Batch 3 fractions & decimals
		{"frac.basics.concept", []int{1}},
		{"frac.basics.parts", []int{1}},
		{"frac.basics.number_line", []int{1}},
		{"frac.basics.equivalent", []int{1, 2}},
		{"frac.ops.benchmark", []int{1}},
		{"frac.ops.compare", []int{1}},
		{"frac.add.same", []int{1}},
		{"frac.sub.same", []int{1}},
		{"frac.mixed.convert", []int{1, 2}},
		{"frac.mult.whole", []int{1}},
		{"arith.dec.intro", []int{1}},
		{"arith.dec.compare", []int{1, 2, 3}},
		// Batch 4 geometry
		{"geo.basic.points_lines", []int{1, 2}},
		{"geo.basic.angles", []int{1, 2}},
		{"geo.basic.angle_measure", []int{1, 2}},
		{"geo.quad.types", []int{1, 2}},
		{"geo.triangle.types", []int{1, 2}},
		{"geo.quad.perimeter", []int{1, 2}},
		{"geo.quad.area", []int{1, 2}},
		{"geo.transform.symmetry", []int{1, 2}},
		// Batch 5 Clockwork Gardens
		{"arith.factor.even_odd", []int{1, 2, 3}},
		{"arith.factor.find", []int{1, 2}},
		{"arith.factor.multiple", []int{1, 2}},
		{"arith.factor.prime", []int{1, 2}},
		{"arith.factor.composite", []int{1, 2}},
		{"arith.factor.divisibility", []int{1, 2, 3}},
		{"arith.mult.area_model", []int{1, 2}},
		{"arith.mult.two_by_two", []int{1, 2, 3}},
		{"arith.ops.doubling_halving", []int{1, 2, 3}},
		{"arith.ops.fact_families", []int{1, 2}},
		// Batch 6 Counting House & Surveyor's Trail Finale
		{"arith.place.tens", []int{1, 2}},
		{"arith.place.expanded", []int{1, 2}},
		{"arith.compare.whole", []int{1, 2}},
		{"arith.estimate.sum", []int{1, 2}},
		{"arith.add.missing_addend", []int{1, 2}},
		{"arith.ops.making_ten", []int{1, 2, 3}},
		{"arith.sub.double", []int{1, 2}},
		{"arith.order_ops.basic", []int{1, 2}},
		{"arith.time.elapsed", []int{1, 2}},
		{"arith.money.change", []int{1, 2}},
	}

	const seedsPerKP = 24
	for _, tc := range targets {
		t.Run(tc.id, func(t *testing.T) {
			for _, kp := range tc.kps {
				mcLetterCounts := map[string]int{}
				mcTotal := 0
				for i := 0; i < seedsPerKP; i++ {
					p, err := reg.GenerateContext(tc.id, generator.GeneratorContext{
						Seed:      int64(90000 + kp*100 + i),
						KPOrdinal: kp,
					})
					if err != nil {
						t.Fatalf("KP %d generate: %v", kp, err)
					}
					if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" {
						t.Fatalf("KP %d empty question/answer: %+v", kp, p)
					}
					lowAll := strings.ToLower(p.Question + " " + p.Explanation)
					if strings.Contains(lowAll, "generated instance") || strings.Contains(lowAll, "fraction or a sine") {
						t.Fatalf("KP %d boilerplate leaked: q=%q exp=%q", kp, p.Question, p.Explanation)
					}
					if m := gauntletGenderRe.FindString(lowAll); m != "" {
						t.Fatalf("KP %d gendered pronoun %q leaked: q=%q exp=%q", kp, m, p.Question, p.Explanation)
					}
					// Gate A: self-grading integrity.
					selfRes := eng.GradeAnswerForQuestion(tc.id, p.Question, p.Answer, p.Answer)
					if !selfRes.Correct {
						t.Fatalf("KP %d own answer rejected: q=%q ans=%q res=%+v", kp, p.Question, p.Answer, selfRes)
					}

					// Gate C (Copier): unchanged source expression must fail on transformation concepts.
					if copied := gauntletExtractCopierInput(tc.id, p.Question); copied != "" {
						err := gauntletCheckCopier(func(exp, sub string) grader.Result {
							return eng.GradeAnswerForQuestion(tc.id, p.Question, exp, sub)
						}, p.Answer, copied)
						if err != nil {
							t.Fatalf("KP %d %v (q=%q)", kp, err, p.Question)
						}
					}

					// Gate C (Pattern Hunter) + Gate D (Confused Learner) on MC items.
					if gauntletChoiceRe.MatchString(p.Question) {
						opts := generator.ChoiceOptions(p.Question)
						if len(opts) < 2 {
							t.Fatalf("KP %d malformed MC options: %q", kp, p.Question)
						}
						if err := gauntletCheckPrefixBalance(opts, p.Answer); err != nil {
							t.Fatalf("KP %d %v (q=%q)", kp, err, p.Question)
						}
						// Locate correct letter and test EVERY wrong letter (not just one).
						var rightLetter string
						var wrongLetters []string
						for letter, text := range opts {
							if strings.EqualFold(strings.TrimSpace(text), strings.TrimSpace(p.Answer)) || strings.EqualFold(letter, strings.TrimSpace(p.Answer)) {
								rightLetter = letter
							} else {
								wrongLetters = append(wrongLetters, letter)
							}
						}
						if rightLetter != "" {
							mcLetterCounts[rightLetter]++
							mcTotal++
						}
						for _, wl := range wrongLetters {
							wrongRes := eng.GradeAnswerForQuestion(tc.id, p.Question, p.Answer, wl)
							if err := gauntletCheckConfusedMC(wrongRes, p.Explanation); err != nil {
								t.Fatalf("KP %d %v (q=%q wrong=%s)", kp, err, p.Question, wl)
							}
						}
					}
				}
				if err := gauntletCheckLetterBalance(mcLetterCounts, mcTotal); err != nil {
					t.Fatalf("KP %d %v", kp, err)
				}
			}
		})
	}

	// Gate C (Memorizer): verify cross-KP pair disjointness on doubling_halving via engine-level check.
	var dhKP2Pairs, dhKP3Pairs [][2]int
	for i := 0; i < 40; i++ {
		p2, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(95000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		dhKP2Pairs = append(dhKP2Pairs, [2]int{a2, b2})

		p3, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(95100 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		b3, _ := strconv.Atoi(p3.Facts["b"])
		dhKP3Pairs = append(dhKP3Pairs, [2]int{a3, b3})
	}
	dhWorkedAndA := [][2]int{{12, 25}, {16, 25}, {14, 5}, {18, 15}, {24, 25}, {28, 5}, {16, 35}}
	if err := gauntletCheckNoOverlap(dhWorkedAndA, dhKP2Pairs); err != nil {
		t.Fatalf("doubling_halving KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(dhWorkedAndA, dhKP3Pairs); err != nil {
		t.Fatalf("doubling_halving KP 1/3: %v", err)
	}
	if err := gauntletCheckNoOverlap(dhKP2Pairs, dhKP3Pairs); err != nil {
		t.Fatalf("doubling_halving KP 2/3: %v", err)
	}

	// Gate C (Memorizer): verify cross-KP disjointness on making_ten across KP 1, KP 2 and KP 3.
	var mtKP1, mtKP2, mtKP3 [][2]int
	for i := 0; i < 40; i++ {
		p1, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(p1.Facts["a"])
		mtKP1 = append(mtKP1, [2]int{a1, 0})
		p2, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96100 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		mtKP2 = append(mtKP2, [2]int{a2, 0})
		p3, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96200 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		mtKP3 = append(mtKP3, [2]int{a3, 0})
	}
	if err := gauntletCheckNoOverlap(mtKP1, mtKP2); err != nil {
		t.Fatalf("making_ten KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(mtKP1, mtKP3); err != nil {
		t.Fatalf("making_ten KP 1/3: %v", err)
	}
	if err := gauntletCheckNoOverlap(mtKP2, mtKP3); err != nil {
		t.Fatalf("making_ten KP 2/3: %v", err)
	}

	// Gate C (Memorizer): verify cross-KP disjointness on factor.find, place.tens and place.expanded.
	var ffKP1, ptKP1, peKP1, peKP2 [][2]int
	for i := 0; i < 60; i++ {
		pf, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{Seed: int64(97000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		nf, _ := strconv.Atoi(pf.Facts["n"])
		ffKP1 = append(ffKP1, [2]int{nf, 0})

		pt, err := reg.GenerateContext("arith.place.tens", generator.GeneratorContext{Seed: int64(97100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		nt, _ := strconv.Atoi(pt.Facts["n"])
		ptKP1 = append(ptKP1, [2]int{nt, 0})

		pe1, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(97200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		n1, _ := strconv.Atoi(pe1.Facts["n"])
		peKP1 = append(peKP1, [2]int{n1, 0})

		pe2, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(97300 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		n2, _ := strconv.Atoi(pe2.Facts["n"])
		peKP2 = append(peKP2, [2]int{n2, 0})
	}
	if err := gauntletCheckNoOverlap([][2]int{{18, 0}, {20, 0}, {24, 0}, {36, 0}, {42, 0}, {45, 0}}, ffKP1); err != nil {
		t.Fatalf("factor.find KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap([][2]int{{33, 0}, {36, 0}, {44, 0}, {47, 0}, {52, 0}, {58, 0}, {60, 0}, {63, 0}, {74, 0}, {81, 0}}, ptKP1); err != nil {
		t.Fatalf("place.tens KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(peKP1, peKP2); err != nil {
		t.Fatalf("place.expanded KP 1/2: %v", err)
	}
	_ = engine.Engine{} // keep explicit package check
}
