package server

import (
	"fmt"
	mathrand "math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/generator"
)

var (
	g4DecTokenRe = regexp.MustCompile(`\b(\d+)\.(\d+)\b`)
	g4BenchRe    = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	g4EvenOddNum = regexp.MustCompile(`\b(\d+)\b`)
)

// g4ParseFracCompare extracts (n1, d1, n2, d2) from a fraction comparison
// prompt or its authored facts. Only positive denominators are valid.
func g4ParseFracCompare(question string, facts map[string]string) (int, int, int, int, bool) {
	if facts != nil && facts["a_num"] != "" && facts["a_den"] != "" && facts["b_num"] != "" && facts["b_den"] != "" {
		n1, e1 := strconv.Atoi(facts["a_num"])
		d1, e2 := strconv.Atoi(facts["a_den"])
		n2, e3 := strconv.Atoi(facts["b_num"])
		d2, e4 := strconv.Atoi(facts["b_den"])
		if e1 == nil && e2 == nil && e3 == nil && e4 == nil && d1 > 0 && d2 > 0 {
			return n1, d1, n2, d2, true
		}
	}
	matches := g4FracPairLatexRe.FindAllStringSubmatch(generator.QuestionStem(question), 2)
	if len(matches) < 2 {
		return 0, 0, 0, 0, false
	}
	n1, e1 := strconv.Atoi(matches[0][1])
	d1, e2 := strconv.Atoi(matches[0][2])
	n2, e3 := strconv.Atoi(matches[1][1])
	d2, e4 := strconv.Atoi(matches[1][2])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || d1 <= 0 || d2 <= 0 {
		return 0, 0, 0, 0, false
	}
	return n1, d1, n2, d2, true
}

// g4FracCompareDirectContradiction reports whether a fraction comparison pair
// directly contradicts the strict bigger-numerator shortcut using exact integer
// cross-products. Equal numerators leave the shortcut undefined and return false.
func g4FracCompareDirectContradiction(question string, facts map[string]string) bool {
	n1, d1, n2, d2, ok := g4ParseFracCompare(question, facts)
	if !ok || n1 == n2 {
		return false
	}
	lhs := n1 * d2
	rhs := n2 * d1
	if lhs == rhs {
		return true
	}
	return (n1 > n2 && lhs < rhs) || (n1 < n2 && lhs > rhs)
}

// g4ParseDecCompare parses two decimal tokens on the first line into exact
// integer hundredths and decimal digit counts.
func g4ParseDecCompare(question string) (aLen, bLen, aH, bH int, ok bool) {
	stem := generator.QuestionStem(question)
	if nl := strings.IndexByte(stem, '\n'); nl >= 0 {
		stem = stem[:nl]
	}
	m := g4DecTokenRe.FindAllStringSubmatch(stem, 2)
	if len(m) < 2 {
		return 0, 0, 0, 0, false
	}
	toH := func(wStr, fStr string) (int, int, bool) {
		w, errW := strconv.Atoi(wStr)
		if errW != nil || len(fStr) == 0 || len(fStr) > 2 {
			return 0, 0, false
		}
		f, errF := strconv.Atoi(fStr)
		if errF != nil {
			return 0, 0, false
		}
		if len(fStr) == 1 {
			f *= 10
		}
		return len(fStr), w*100 + f, true
	}
	al, ah, okA := toH(m[0][1], m[0][2])
	bl, bh, okB := toH(m[1][1], m[1][2])
	if !okA || !okB {
		return 0, 0, 0, 0, false
	}
	return al, bl, ah, bh, true
}

// g4DecCompareClass classifies a decimal comparison by relative fractional
// digit length and value using exact integer hundredths:
// "trailing_eq" (unequal lengths, equal values), "shorter_larger",
// "longer_larger", "same_len" or "".
func g4DecCompareClass(question string) string {
	aLen, bLen, aH, bH, ok := g4ParseDecCompare(question)
	if !ok {
		return ""
	}
	if aLen == bLen {
		return "same_len"
	}
	if aH == bH {
		return "trailing_eq"
	}
	if (aLen < bLen && aH > bH) || (aLen > bLen && aH < bH) {
		return "shorter_larger"
	}
	return "longer_larger"
}

// g4DecCompareDirectContradiction reports whether a decimal comparison directly
// contradicts "more digits after the decimal point means larger" (shorter
// decimal is larger or trailing-zero equality).
func g4DecCompareDirectContradiction(question string) bool {
	c := g4DecCompareClass(question)
	return c == "shorter_larger" || c == "trailing_eq"
}

// g4DecCompareNotShorter reports whether a decimal comparison directly
// contradicts "fewer digits after the decimal point means larger" (longer
// decimal is larger or trailing-zero equality).
func g4DecCompareNotShorter(question string) bool {
	c := g4DecCompareClass(question)
	return c == "longer_larger" || c == "trailing_eq"
}

// g4DecCompareKP3NotShorter matches KP 3 items that defeat "shorter is larger"
// while preserving whole-number place-value comparisons (longer_larger,
// trailing_eq or same_len whole-number-differs items).
func g4DecCompareKP3NotShorter(question string) bool {
	c := g4DecCompareClass(question)
	return c == "longer_larger" || c == "trailing_eq" || c == "same_len"
}

// g4FracBenchmarkDirectContradiction reports whether a benchmark-1/2 prompt
// contradicts "numerator > 1 means greater than 1/2" (numerator >= 2 and value <= 1/2).
func g4FracBenchmarkDirectContradiction(question string, facts map[string]string) bool {
	var n, d int
	var ok bool
	if facts != nil && facts["num"] != "" && facts["den"] != "" {
		vn, e1 := strconv.Atoi(facts["num"])
		vd, e2 := strconv.Atoi(facts["den"])
		if e1 == nil && e2 == nil && vd > 0 {
			n, d, ok = vn, vd, true
		}
	}
	if !ok {
		m := g4BenchRe.FindStringSubmatch(generator.QuestionStem(question))
		if m == nil {
			return false
		}
		vn, e1 := strconv.Atoi(m[1])
		vd, e2 := strconv.Atoi(m[2])
		if e1 != nil || e2 != nil || vd <= 0 {
			return false
		}
		n, d = vn, vd
	}
	return n >= 2 && 2*n <= d
}

// g4InterpretRemKP2Role classifies a KP 2 "needed" remainder story into
// exact_fit (remainder 0) or extra_group (nonzero remainder).
func g4InterpretRemKP2Role(question string, facts map[string]string) string {
	if facts != nil && facts["mode"] == "needed" && facts["remainder"] != "" {
		if facts["remainder"] == "0" {
			return "exact_fit"
		}
		return "extra_group"
	}
	stem := generator.QuestionStem(question)
	if !strings.Contains(stem, " are needed ") {
		return ""
	}
	nums := g4StoryNumber.FindAllString(stem, 2)
	if len(nums) < 2 {
		return ""
	}
	tot, e1 := strconv.Atoi(nums[0])
	per, e2 := strconv.Atoi(nums[1])
	if e1 != nil || e2 != nil || per <= 0 {
		return ""
	}
	if tot%per == 0 {
		return "exact_fit"
	}
	return "extra_group"
}

// g4EvenOddKP1IsOppositeParity reports whether an even/odd KP 1 prompt uses a
// two-digit number whose tens and ones digits have opposite parity.
func g4EvenOddKP1IsOppositeParity(question string, facts map[string]string) bool {
	if facts != nil && facts["value"] != "" {
		if n, err := strconv.Atoi(facts["value"]); err == nil {
			return n >= 10 && n <= 99 && (n/10)%2 != n%2
		}
	}
	m := g4EvenOddNum.FindStringSubmatch(generator.QuestionStem(question))
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	return err == nil && n >= 10 && n <= 99 && (n/10)%2 != n%2
}

// g4SequenceContrastFocus returns the required second-item focus when the first
// item in a qualifying pair did not directly contradict the section's dominant
// shortcut rule. Returns "" when item 1 already contradicted so item 2 stays varied.
func g4SequenceContrastFocus(concept string, kp int, question string, facts map[string]string) string {
	switch concept {
	case "frac.ops.compare":
		if kp == 1 && !g4FracCompareDirectContradiction(question, facts) {
			return "frac_compare_contrast"
		}
	case "arith.dec.compare":
		switch g4DecCompareClass(question) {
		case "trailing_eq":
			return ""
		case "longer_larger", "same_len":
			if kp >= 1 && kp <= 3 {
				return "dec_compare_not_longer"
			}
		case "shorter_larger":
			if kp == 1 || kp == 2 {
				return "dec_compare_not_shorter"
			}
			if kp == 3 {
				return "dec_compare_kp3_not_shorter"
			}
		}
	case "frac.ops.benchmark":
		if kp == 1 && !g4FracBenchmarkDirectContradiction(question, facts) {
			return "frac_benchmark_contrast"
		}
	case "arith.div.interpret_remainder":
		if kp == 2 {
			switch g4InterpretRemKP2Role(question, facts) {
			case "exact_fit":
				return "extra_group"
			case "extra_group":
				return "exact_fit"
			}
		}
	case "arith.order_ops.basic":
		if kp == 1 && !g4OrderOpsRe.MatchString(generator.QuestionStem(question)) {
			return "precedence"
		}
	case "arith.factor.even_odd":
		if kp == 1 && !g4EvenOddKP1IsOppositeParity(question, facts) {
			return "ones_contrast"
		}
	}
	return ""
}

func g4FracCompareCalcKey(question string) string {
	n1, d1, n2, d2, ok := g4ParseFracCompare(question, nil)
	if !ok {
		return ""
	}
	a := fmt.Sprintf("%d/%d", n1, d1)
	b := fmt.Sprintf("%d/%d", n2, d2)
	if a > b {
		a, b = b, a
	}
	return "fcmp:" + a + "|" + b
}

type g4BatchContrastOpts struct {
	conceptID    string
	kp           int
	diff         float64
	seed         int64
	excluded     map[string]bool
	excludedCalc map[string]bool
	recent       map[string]bool
	recentCalc   map[string]bool
}

// g4EnsureBatchShortcutContrast preserves item 0 as drawn and ensures item 1
// directly contradicts the shortcut rule whenever item 0 did not. When item 0
// already contradicted, item 1 stays unconstrained to avoid counter-shortcuts.
func g4EnsureBatchShortcutContrast(reg *generator.Registry, opts g4BatchContrastOpts, fresh, candidates []generator.Problem) []generator.Problem {
	if len(fresh) < 2 {
		return fresh
	}
	needFocus := g4SequenceContrastFocus(opts.conceptID, opts.kp, fresh[0].Question, fresh[0].Facts)
	if needFocus == "" || g4MatchesRetryFocus(needFocus, fresh[1]) {
		return fresh
	}
	leadStem := generator.QuestionStem(fresh[0].Question)
	leadCalc := g4CandidateCalcKey(opts.conceptID, fresh[0].Question)
	pickFrom := func(pool []generator.Problem) (generator.Problem, bool) {
		var unseenAny, recentAny []generator.Problem
		for _, p := range pool {
			if !g4MatchesRetryFocus(needFocus, p) {
				continue
			}
			stem := generator.QuestionStem(p.Question)
			calcKey := g4CandidateCalcKey(opts.conceptID, p.Question)
			if stem == leadStem || (leadCalc != "" && calcKey == leadCalc) {
				continue
			}
			if opts.excluded[p.Question] || opts.excluded[stem] || (calcKey != "" && opts.excludedCalc[calcKey]) {
				continue
			}
			if opts.recent[stem] || (calcKey != "" && opts.recentCalc[calcKey]) {
				recentAny = append(recentAny, p)
				continue
			}
			unseenAny = append(unseenAny, p)
		}
		choose := func(list []generator.Problem) generator.Problem {
			if len(list) == 1 || opts.seed == 0 {
				return list[0]
			}
			rng := mathrand.New(mathrand.NewSource(opts.seed ^ 0x6c29))
			return list[rng.Intn(len(list))]
		}
		if len(unseenAny) > 0 {
			return choose(unseenAny), true
		}
		if len(recentAny) > 0 {
			return choose(recentAny), true
		}
		return generator.Problem{}, false
	}
	chosen, ok := pickFrom(candidates)
	if !ok && reg != nil {
		for attempt := 0; attempt < 12 && !ok; attempt++ {
			bSeed := opts.seed
			if bSeed != 0 {
				bSeed += int64((attempt + 1) * 997)
			}
			batch, err := reg.BatchGenerateContext(opts.conceptID, 20, generator.GeneratorContext{
				Difficulty: opts.diff, Seed: bSeed, KPOrdinal: opts.kp, RetryFocus: needFocus,
			})
			if err != nil {
				break
			}
			chosen, ok = pickFrom(batch)
		}
	}
	if !ok {
		return fresh
	}
	chosenStem := generator.QuestionStem(chosen.Question)
	chosenCalc := g4CandidateCalcKey(opts.conceptID, chosen.Question)
	out := make([]generator.Problem, 0, len(fresh))
	out = append(out, fresh[0], chosen)
	for _, p := range fresh[1:] {
		if len(out) >= len(fresh) {
			break
		}
		st := generator.QuestionStem(p.Question)
		ck := g4CandidateCalcKey(opts.conceptID, p.Question)
		if st == chosenStem || (chosenCalc != "" && ck == chosenCalc) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// shortcutPracticeFollowUp inspects the learner's latest graded practice item
// for the section and returns the required contrast focus when that item did
// not directly contradict the shortcut rule.
func (s *Server) shortcutPracticeFollowUp(id, concept string, kp int) string {
	if id == "" || kp <= 0 {
		return ""
	}
	rows, err := s.repo.GetRecentAttemptsForConcept(id, concept, 1)
	if err != nil || len(rows) != 1 || !rows[0].Correct || rows[0].Source != "practice" || rows[0].Timestamp.After(time.Now()) {
		return ""
	}
	q := generator.QuestionStem(rows[0].Question)
	// Guard against cross-section attempts from a different KP of the same topic.
	switch concept {
	case "frac.ops.compare":
		if kp != 1 || !strings.HasPrefix(q, "Compare:") {
			return ""
		}
	case "arith.dec.compare":
		if kp < 1 || kp > 3 || !strings.HasPrefix(q, "Compare ") {
			return ""
		}
	case "frac.ops.benchmark":
		if kp != 1 || !g4BenchRe.MatchString(q) {
			return ""
		}
	case "arith.div.interpret_remainder":
		if kp != 2 || !strings.Contains(q, " are needed ") {
			return ""
		}
	case "arith.order_ops.basic":
		if kp != 1 || !strings.HasPrefix(q, "Evaluate:") {
			return ""
		}
	case "arith.factor.even_odd":
		if kp != 1 || !strings.HasPrefix(q, "Is ") {
			return ""
		}
	default:
		return ""
	}
	return g4SequenceContrastFocus(concept, kp, q, nil)
}
