package engine

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/repetition"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Grade4ShadowUnitPerSkill is the conservative fractional shadow credit
// allocated to each actually exercised prerequisite skill on a correct
// Grade 4 practice attempt (0.25 of one implicit repetition). Keeping each
// target strictly below repetition.Micro prevents narrowing a concept's
// targets from inflating credit on the remaining skill.
const Grade4ShadowUnitPerSkill int64 = repetition.Micro / 4

var (
	g4DemandIntRe        = regexp.MustCompile(`\d+(?:,\d{3})*`)
	g4DemandOrderRe      = regexp.MustCompile(`(\d+)\s*(?:x|×)\s*(\d+)`)
	g4DemandTickRe       = regexp.MustCompile(`(?:^|\|)\s*((?:\d+ )?\d+(?:/\d+)?):\s*X+`)
	g4DemandSelectedRe   = regexp.MustCompile(`(?:that measure| at) ((?:\d+ )?\d+(?:/\d+)?)\b`)
	g4DemandFracRe       = regexp.MustCompile(`(?:\\frac\{(\d+)\}\{(\d+)\}|(\d+)/(\d+))`)
	g4DemandMixedRe      = regexp.MustCompile(`(\d+)\s+(?:\\frac\{(\d+)\}\{(\d+)\}|(\d+)/(\d+))`)
	g4DemandKitPanesRe   = regexp.MustCompile(`(\d+) top panes and (\d+) side panes`)
	g4DemandKitFirstRe   = regexp.MustCompile(`assembles (\d+) lantern kits`)
	g4DemandKitLastRe    = regexp.MustCompile(`needed for (\d+) kits`)
	g4DemandPriceRe      = regexp.MustCompile(`\\?\$(\d+)\.(\d{2})`)
	g4DemandCratesFishRe = regexp.MustCompile(`bring (\d+) fish and (\d+) fish.*pack (\d+) fish`)
	g4DemandTableRevRe   = regexp.MustCompile(`\|\s*\?\s+[a-zA-Z]+`)
	g4DemandBarNamedRe   = regexp.MustCompile(`\b(\d+)\s+(?:books|students|votes|apples|pages|birds|miles|shells|stickers|tickets|points|minutes|pencils)\s+(?:on|in|for|at)\b`)
	g4DemandBarEntryRe   = regexp.MustCompile(`([^:|.]+?):\s*(\d+)`)
	g4DemandDimsByRe     = regexp.MustCompile(`(\d+)\s*(?:m|ft|cm|in|yd|meters?|feet|inches?|yards?)\s+by\s+(\d+)\s*(?:m|ft|cm|in|yd|meters?|feet|inches?|yards?)`)
)

func g4ParseInt(raw string) (int, bool) {
	clean := strings.ReplaceAll(strings.TrimSpace(raw), ",", "")
	if clean == "" {
		return 0, false
	}
	n, err := strconv.Atoi(clean)
	if err != nil {
		return 0, false
	}
	return n, true
}

func g4ExtractInts(s string) []int {
	stem := generator.QuestionStem(s)
	if idx := strings.Index(stem, "\nA)"); idx > 0 {
		stem = stem[:idx]
	}
	matches := g4DemandIntRe.FindAllString(stem, -1)
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		if v, ok := g4ParseInt(m); ok {
			out = append(out, v)
		}
	}
	return out
}

func g4AddCarries(a, b int) bool {
	for a > 0 && b > 0 {
		if a%10+b%10 >= 10 {
			return true
		}
		a, b = a/10, b/10
	}
	return false
}

func g4SubBorrows(a, b int) bool {
	if a < b || b < 0 {
		return false
	}
	for b > 0 {
		if a%10 < b%10 {
			return true
		}
		a, b = a/10, b/10
	}
	return false
}

func g4SubTradesAcrossZero(a, b int) bool {
	if a < b || b < 0 {
		return false
	}
	borrow := 0
	for a > 0 || b > 0 {
		da := a%10 - borrow
		db := b % 10
		if da < db {
			next := a / 10
			if next > 0 && next%10 == 0 {
				return true
			}
			borrow = 1
		} else {
			borrow = 0
		}
		a /= 10
		b /= 10
	}
	return false
}

func g4AddSkills(a, b int) []string {
	var out []string
	if a >= 1000 || b >= 1000 {
		out = append(out, "arith.add.four_digit")
		if g4AddCarries(a, b) {
			out = append(out, "arith.add.carry")
		}
		return out
	}
	if a >= 100 || b >= 100 {
		out = append(out, "arith.add.triple")
		if g4AddCarries(a, b) {
			out = append(out, "arith.add.carry")
		}
		return out
	}
	if a < 10 && b < 10 {
		return []string{"arith.add.single"}
	}
	if g4AddCarries(a, b) {
		return []string{"arith.add.carry"}
	}
	return []string{"arith.add.double"}
}

func g4SubSkills(a, b int) []string {
	if b > a {
		a, b = b, a
	}
	if a < 10 && b < 10 {
		return []string{"arith.sub.single"}
	}
	if g4SubTradesAcrossZero(a, b) {
		return []string{"arith.sub.zeros"}
	}
	if g4SubBorrows(a, b) {
		return []string{"arith.sub.borrow"}
	}
	return []string{"arith.sub.double"}
}

func g4MulSkill(a, b int) string {
	if a >= 100 || b >= 100 {
		return "arith.mult.triple"
	}
	if a >= 10 && b >= 10 {
		return "arith.mult.two_by_two"
	}
	if a >= 10 || b >= 10 {
		return "arith.mult.double"
	}
	return "arith.mult.tables"
}

func g4CleanSkillIDs(dag *concepts.DAG, selfID string, raw []string) []string {
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, id := range raw {
		if id == "" || id == selfID || seen[id] {
			continue
		}
		if dag != nil && dag.Concept(id) == nil {
			continue
		}
		if dag != nil && concepts.HasGrade4Catalog(dag) && !concepts.IsGrade4Approved(id) {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// Grade4ProblemSkillDemand resolves the canonical Grade 4 skill IDs actually
// exercised by a served generator problem. Both targeted recovery and shadow
// implicit credit read from this single derivation. Ambiguous or conceptual
// prompts return an empty slice rather than guessing from topic-level edges.
func Grade4ProblemSkillDemand(dag *concepts.DAG, conceptID string, kpOrdinal int, p generator.Problem) []string {
	ord := kpOrdinal
	if p.KPOrdinal > 0 {
		ord = p.KPOrdinal
	}
	return grade4SkillDemand(dag, conceptID, ord, p.Question, "", p.Facts)
}

// Grade4QuestionSkillDemand resolves the canonical Grade 4 skill IDs exercised
// by a persisted question text when generator facts are not available (for
// example after restart or when scanning saved attempts).
func Grade4QuestionSkillDemand(dag *concepts.DAG, conceptID string, kpOrdinal int, question, practiceFocus string) []string {
	return grade4SkillDemand(dag, conceptID, kpOrdinal, question, practiceFocus, nil)
}

func grade4SkillDemand(dag *concepts.DAG, conceptID string, kpOrdinal int, question, practiceFocus string, facts map[string]string) []string {
	raw := grade4RawSkillDemand(conceptID, kpOrdinal, question, practiceFocus, facts)
	return g4CleanSkillIDs(dag, conceptID, raw)
}

// grade4RawSkillDemand maps each Grade 4 served item strictly to the skills
// that the item itself requires. Unlisted or ambiguous items default to nil
// rather than falling back to topic-level Encompasses or Prerequisites.
func grade4RawSkillDemand(conceptID string, kpOrdinal int, question, practiceFocus string, facts map[string]string) []string {
	stem := generator.QuestionStem(question)
	lower := strings.ToLower(stem)
	kind := ""
	if facts != nil {
		kind = facts["kind"]
	}

	switch conceptID {
	// --- Multi-step & word problems ---
	case "arith.word.multi_step":
		return g4MultiStepSkillDemand(kpOrdinal, stem, lower, practiceFocus, facts)

	case "arith.word.comparison":
		return g4WordComparisonSkillDemand(stem, lower, practiceFocus, facts)

	// --- Data & measurement ---
	case "stat.data.line_plot":
		return g4LinePlotSkillDemand(kpOrdinal, stem, lower, practiceFocus, facts)

	case "prealg.measure.convert":
		return g4MeasureConvertSkillDemand(stem, lower, practiceFocus, facts)

	case "prealg.func.rule":
		return g4PatternRuleSkillDemand(kpOrdinal, stem, lower, facts)

	// --- Whole-number addition & subtraction ---
	case "arith.add.double":
		return []string{"arith.add.single"}

	case "arith.add.carry":
		return []string{"arith.add.double", "arith.add.single"}

	case "arith.add.triple":
		if strings.Contains(lower, "round each number") || strings.Contains(lower, "about how much") || strings.Contains(lower, "estimate") {
			if strings.Contains(lower, "thousand") {
				return []string{"arith.round.thousands", "arith.round.hundreds"}
			}
			return []string{"arith.round.hundreds"}
		}
		if strings.Contains(lower, "how many columns") {
			if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok && g4AddCarries(pair[0], pair[1]) {
				return []string{"arith.add.carry"}
			}
			return nil
		}
		if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok {
			if g4AddCarries(pair[0], pair[1]) {
				return []string{"arith.add.carry", "arith.add.double"}
			}
			return []string{"arith.add.double", "arith.add.single"}
		}
		return nil

	case "arith.add.four_digit":
		// KP 3 estimation prompts under arith.add.four_digit exercise rounding,
		// not exact three-digit addition or carrying.
		if strings.Contains(lower, "round each number") || strings.Contains(lower, "about how much") || strings.Contains(lower, "estimate") {
			if strings.Contains(lower, "thousand") {
				return []string{"arith.round.thousands", "arith.round.hundreds"}
			}
			return []string{"arith.round.hundreds"}
		}
		// Counting traded columns exercises carrying judgment, not exact 3-digit sum execution.
		if strings.Contains(lower, "how many columns") {
			if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok && g4AddCarries(pair[0], pair[1]) {
				return []string{"arith.add.carry"}
			}
			return nil
		}
		if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok {
			if g4AddCarries(pair[0], pair[1]) {
				return []string{"arith.add.triple", "arith.add.carry"}
			}
			return []string{"arith.add.triple"}
		}
		return nil

	case "arith.add.missing_addend":
		return []string{"arith.sub.double"}

	case "arith.sub.single":
		return []string{"arith.add.single"}

	case "arith.sub.double":
		return []string{"arith.sub.single"}

	case "arith.sub.borrow":
		return []string{"arith.sub.double", "arith.sub.single"}

	case "arith.sub.zeros":
		if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok {
			if g4SubBorrows(pair[0], pair[1]) {
				return []string{"arith.sub.borrow", "arith.place.hundreds"}
			}
			return []string{"arith.sub.double", "arith.place.hundreds"}
		}
		return []string{"arith.sub.borrow", "arith.place.hundreds"}

	// --- Rounding & estimation ---
	case "arith.round.hundreds":
		return []string{"arith.place.hundreds"}

	case "arith.round.thousands":
		to, known := g4ParseInt(facts["to"])
		if !known {
			target := strings.SplitN(lower, "nearest ", 2)
			if len(target) == 2 {
				if ns := g4ExtractInts(target[1]); len(ns) > 0 {
					to = ns[0]
				}
			}
		}
		switch to {
		case 10:
			return []string{"arith.place.tens"}
		case 100:
			return []string{"arith.place.hundreds", "arith.round.hundreds"}
		case 1000, 10000, 100000:
			return []string{"arith.place.thousands"}
		}
		return nil

	case "arith.estimate.sum":
		// The rounding place is explicit. A four-digit operand alone never
		// establishes that the learner rounded to thousands.
		if strings.Contains(lower, "nearest thousand") || strings.Contains(lower, "nearest 1,000") {
			return []string{"arith.round.thousands"}
		}
		if strings.Contains(lower, "nearest hundred") || strings.Contains(lower, "nearest 100") {
			return []string{"arith.round.hundreds"}
		}
		return nil

	// --- Place value & comparison (never credit arithmetic addition) ---
	case "arith.place.tens":
		return nil

	case "arith.place.hundreds":
		return []string{"arith.place.tens"}

	case "arith.place.thousands":
		return []string{"arith.place.hundreds"}

	case "arith.place.millions":
		return []string{"arith.place.thousands"}

	case "arith.place.expanded":
		return []string{"arith.place.thousands", "arith.place.hundreds"}

	case "arith.compare.whole":
		return []string{"arith.place.thousands", "arith.place.hundreds"}

	// --- Mental math & order of operations ---
	case "arith.ops.making_ten", "arith.ops.near_doubles":
		return []string{"arith.add.single"}

	case "arith.ops.compensation":
		// Finding the adjustment (10 - 8) is different from doing
		// the full addition. A complete sum need not use compensation.
		if strings.Contains(lower, "by compensation") && strings.Contains(lower, "must be subtracted") {
			return []string{"arith.ops.making_ten"}
		}
		if ns := g4ExtractInts(stem); len(ns) == 2 {
			return g4AddSkills(ns[0], ns[1])
		}
		return nil

	case "arith.ops.doubling_halving":
		// Identifying a matching double or half does not require
		// computing the original product.
		if strings.Contains(lower, "what is the product") {
			return []string{"arith.mult.tables"}
		}
		return nil

	case "arith.ops.fact_families":
		hasMul := strings.Contains(stem, "×") || strings.Contains(stem, `\times`) || strings.Contains(lower, "multiply")
		hasDiv := strings.Contains(stem, "÷") || strings.Contains(stem, `\div`) || strings.Contains(lower, "divide")
		if hasMul && !hasDiv {
			return []string{"arith.mult.tables"}
		}
		if hasDiv && !hasMul {
			return []string{"arith.div.basic"}
		}
		if hasMul && hasDiv {
			return []string{"arith.mult.tables", "arith.div.basic"}
		}
		return nil

	case "arith.order_ops.basic":
		// Selecting an expression or the first operation is not computing
		// the product or the final sum.
		if !strings.HasPrefix(lower, "evaluate:") {
			return nil
		}
		m := g4DemandOrderRe.FindStringSubmatch(lower)
		if len(m) == 0 {
			return nil
		}
		a, _ := g4ParseInt(m[1])
		b, _ := g4ParseInt(m[2])
		nums := g4ExtractInts(stem)
		if len(nums) != 3 {
			return nil
		}
		other := nums[0] + nums[1] + nums[2] - a - b
		if strings.ContainsAny(stem, "-−") {
			return append(g4SubSkills(a*b, other), g4MulSkill(a, b))
		}
		return append(g4AddSkills(a*b, other), g4MulSkill(a, b))

	case "arith.time.elapsed":
		// Hours use groups of 60. Never infer subtraction from a question
		// asking for the finish time.
		v := g4ExtractInts(stem)
		if len(v) == 3 && (strings.Contains(lower, "lasts ") || strings.Contains(lower, "after lasting")) {
			if facts["unknown"] == "finish_time" || strings.Contains(lower, "starts at") {
				return g4AddSkills(v[1], v[2])
			}
			if v[2] > v[1] {
				v[1] += 60
			}
			return g4SubSkills(v[1], v[2])
		}
		if len(v) == 4 {
			if v[2] != v[0] {
				v[3] += 60
			}
			return g4SubSkills(v[3], v[1])
		}
		return nil

	case "arith.money.change":
		prices := g4DemandPriceRe.FindAllStringSubmatch(stem, 4)
		if len(prices) != 2 && len(prices) != 3 {
			return nil
		}
		// Counting up to the payment works too. The amount of change
		// cannot tell us the child subtracted across zeroes.
		skills := []string{"arith.dec.intro"}
		if len(prices) == 3 {
			skills = append(skills, g4AddSkills(g4PriceCents(prices[0]), g4PriceCents(prices[1]))...)
		}
		return skills

	// --- Multiplication & division (never inherit unrelated 3-digit addition) ---
	case "arith.mult.concept":
		return nil

	case "arith.mult.2_5_10":
		return []string{"arith.mult.concept"}

	case "arith.mult.tables":
		// Only credit 2s/5s/10s when an actual factor is 2, 5 or 10; upper-table
		// facts like 7 x 9 abstain safely rather than assuming 2s/5s/10s.
		if pair, ok := g4FactOrStemPair(facts, "a", "b", stem); ok {
			is2510 := func(n int) bool { return n == 2 || n == 5 || n == 10 }
			if is2510(pair[0]) || is2510(pair[1]) {
				return []string{"arith.mult.2_5_10"}
			}
		}
		return nil

	case "arith.mult.double":
		pair, ok := g4FactOrStemPair(facts, "a", "b", stem)
		if !ok {
			return nil
		}
		a, b := max(pair[0], pair[1]), min(pair[0], pair[1])
		skills := []string{"arith.mult.tables"}
		// Only the actual addition of the partial products can exercise
		// carrying in addition. A multi-digit product alone is insufficient.
		if g4AddCarries((a/10)*10*b, (a%10)*b) {
			skills = append(skills, "arith.add.carry")
		}
		return skills

	case "arith.mult.area_model":
		if strings.Count(lower, "tens part of") == 2 {
			// The tens by tens box scales one multiplication fact.
			return []string{"arith.mult.tables"}
		}
		return []string{"arith.mult.double"}

	case "arith.mult.triple":
		return []string{"arith.mult.double", "arith.mult.tables"}

	case "arith.mult.two_by_two":
		if facts["estimate"] != "" || strings.Contains(lower, "nearest ten") {
			return []string{"arith.round.thousands", "arith.mult.tables"}
		}
		pair, ok := g4FactOrStemPair(facts, "a", "b", stem)
		if !ok {
			return nil
		}
		a, b := pair[0], pair[1]
		skills := []string{"arith.mult.double"}
		if g4AddCarries(a*(b/10)*10, a*(b%10)) {
			skills = append(skills, "arith.add.carry")
		}
		return skills

	case "arith.div.concept":
		return []string{"arith.mult.concept"}

	case "arith.div.basic":
		return []string{"arith.mult.tables", "arith.div.concept"}

	case "arith.div.remainder":
		return []string{"arith.div.basic", "arith.sub.single"}

	case "arith.div.interpret_remainder":
		if facts != nil && facts["remainder"] != "" {
			if facts["remainder"] == "0" {
				return []string{"arith.div.basic", "arith.div.concept"}
			}
			return []string{"arith.div.remainder", "arith.div.basic"}
		}
		if practiceFocus == "exact_fit" {
			return []string{"arith.div.basic", "arith.div.concept"}
		}
		nums := g4ExtractInts(stem)
		if len(nums) >= 2 && nums[1] > 0 {
			if nums[0]%nums[1] == 0 {
				return []string{"arith.div.basic", "arith.div.concept"}
			}
			return []string{"arith.div.remainder", "arith.div.basic"}
		}
		return nil

	case "arith.div.partial_quotients":
		if strings.Contains(lower, "first take away") && strings.Contains(lower, "leaving ") {
			// Both the partial product and the difference are given.
			return []string{"arith.div.basic"}
		}
		if strings.Contains(lower, "take out ") && strings.Contains(lower, "left to divide") {
			// The size of the first group of multiples is given. Nothing
			// here yet asks for the final quotient or its remainder.
			ns := g4ExtractInts(stem)
			if len(ns) != 3 || ns[0] < ns[1]*ns[2] {
				return nil
			}
			return append(g4SubSkills(ns[0], ns[1]*ns[2]), g4MulSkill(ns[1], ns[2]))
		}
		pair, ok := g4FactOrStemPair(facts, "dividend", "divisor", stem)
		if !ok || pair[1] <= 0 {
			return nil
		}
		d, v := pair[0], pair[1]
		skills := []string{"arith.div.basic"}
		if strings.Contains(lower, "what is the remainder") {
			skills = append(skills, "arith.div.remainder")
		}
		if chunk := d / v / 10 * 10; chunk > 0 {
			skills = append(skills, g4MulSkill(chunk, v))
			skills = append(skills, g4SubSkills(d, chunk*v)...)
		}
		return skills
	case "arith.div.long":
		// In a long-division step the divisor multiplies one quotient
		// digit, even when the dividend has four digits.
		skills := []string{"arith.div.basic"}
		if strings.Contains(lower, "remainder") {
			skills = append(skills, "arith.div.remainder")
		}
		return skills

	// --- Factors & multiples ---
	case "arith.factor.even_odd":
		return []string{"arith.place.tens"}

	case "arith.factor.find":
		return []string{"arith.mult.tables"}

	case "arith.factor.multiple":
		return []string{"arith.mult.tables", "arith.factor.find"}

	case "arith.factor.prime", "arith.factor.composite":
		return []string{"arith.factor.find", "arith.mult.tables"}

	case "arith.factor.divisibility":
		return []string{"arith.factor.find", "arith.place.tens"}

	// --- Fractions & decimals ---
	case "frac.basics.concept":
		return []string{"arith.div.concept"}

	case "frac.basics.parts":
		return []string{"frac.basics.concept"}

	case "frac.basics.number_line":
		return []string{"frac.basics.parts", "frac.basics.concept"}

	case "frac.basics.equivalent":
		return []string{"frac.basics.parts", "arith.mult.tables"}

	case "frac.ops.compare":
		if kind == "whole_size" || kind == "whole_unknown" || practiceFocus == "whole_size" || practiceFocus == "whole_unknown" {
			return []string{"frac.basics.parts"}
		}
		if an, ad, bn, bd, ok := g4ParseFracPair(stem, facts); ok && ad > 0 && bd > 0 {
			// Same-numerator piece comparisons, same-denominator comparisons and
			// clear 1/2 or 1-whole benchmark separations do not require fraction equivalence.
			if an == bn || ad == bd {
				return []string{"frac.basics.parts"}
			}
			if (an < ad && bn >= bd) || (an >= ad && bn < bd) {
				return []string{"frac.basics.parts"}
			}
			if (2*an < ad && 2*bn > bd) || (2*an > ad && 2*bn < bd) {
				return []string{"frac.basics.parts"}
			}
			return []string{"frac.basics.equivalent", "frac.basics.parts"}
		}
		return nil

	case "frac.ops.benchmark":
		// Doubling a numerator is sufficient for a benchmark comparison.
		return []string{"frac.ops.compare"}

	case "frac.add.same":
		return []string{"frac.basics.parts"}

	case "frac.sub.same":
		return []string{"frac.basics.parts"}

	case "frac.mixed.convert":
		dir := ""
		if facts != nil {
			dir = facts["direction"]
		}
		switch dir {
		case "improper_to_mixed":
			return []string{"frac.basics.parts", "arith.div.remainder"}
		case "mixed_to_improper":
			return []string{"frac.basics.parts", "arith.mult.tables"}
		}
		// Never guess direction from kpOrdinal; inspect what the stem asks to produce.
		if strings.Contains(lower, "mixed number") || strings.Contains(lower, "as a mixed") {
			return []string{"frac.basics.parts", "arith.div.remainder"}
		}
		if strings.Contains(lower, "improper fraction") || strings.Contains(lower, "fraction greater than 1") {
			return []string{"frac.basics.parts", "arith.mult.tables"}
		}
		return nil

	case "frac.mixed.add":
		if facts != nil {
			n1, ok1 := g4ParseInt(facts["n1"])
			n2, ok2 := g4ParseInt(facts["n2"])
			den, okD := g4ParseInt(facts["den"])
			if ok1 && ok2 && okD && den > 0 {
				if n1+n2 >= den {
					return []string{"frac.add.same", "frac.mixed.convert"}
				}
				return []string{"frac.add.same"}
			}
		}
		mixed := g4DemandMixedRe.FindAllStringSubmatch(stem, 2)
		if len(mixed) == 2 {
			n1, den1 := g4MixedNumDen(mixed[0])
			n2, _ := g4MixedNumDen(mixed[1])
			if den1 > 0 {
				if n1+n2 >= den1 {
					return []string{"frac.add.same", "frac.mixed.convert"}
				}
				return []string{"frac.add.same"}
			}
		}
		return []string{"frac.add.same"}

	case "frac.mixed.sub":
		// Mixed-number subtraction never exercises mixed-number addition.
		return []string{"frac.sub.same"}

	case "frac.mult.whole":
		return g4WholeFractionSkills(stem, facts)

	case "arith.dec.intro":
		// Reading or writing the numerator and denominator is specific to
		// conversions. A decimal tick or count alone gives no such evidence.
		switch kind {
		case "dec_to_frac", "frac_to_dec", "mixed_to_dec", "dec_to_mixed":
			return []string{"arith.place.hundreds", "frac.basics.parts"}
		case "":
			// Bookmarks from before the graph update contain only the stem.
			if strings.HasPrefix(lower, "write ") && (strings.Contains(lower, " as a fraction") ||
				strings.Contains(lower, " as a mixed number") || strings.Contains(lower, " as a decimal")) {
				return []string{"arith.place.hundreds", "frac.basics.parts"}
			}
		}
		return []string{"arith.place.hundreds"}

	case "arith.dec.compare":
		return []string{"arith.dec.intro"}

	case "arith.dec.add":
		if kind == "tenths_to_hundredths" || kind == "hundredths_to_tenths" ||
			(kind == "" && strings.Contains(lower, "equivalent fraction")) {
			return []string{"frac.basics.equivalent", "arith.dec.intro"}
		}
		if strings.HasPrefix(kind, "add_") || strings.Contains(stem, "+") ||
			((strings.Contains(stem, "/10") && strings.Contains(stem, "/100")) &&
				(strings.Contains(lower, "altogether") || strings.Contains(lower, "total") || strings.Contains(lower, "joined"))) {
			return []string{"frac.basics.equivalent", "frac.add.same", "arith.dec.intro"}
		}
		return nil

	// --- Geometry ---
	case "geo.basic.points_lines":
		return nil

	case "geo.basic.angles":
		// Circle turns (forward degree finds and reverse one-degree fraction finds)
		// and ray-opening turns do not exercise points and lines.
		if (facts != nil && (facts["circle_turn"] == "true" || facts["direction"] == "forward" || facts["direction"] == "reverse")) ||
			strings.Contains(lower, "one-degree") || strings.Contains(lower, "full circle") || strings.Contains(lower, "360-degree") {
			return nil
		}
		if facts != nil && (facts["change"] == "turn_wider" || facts["change"] == "turn_closer") {
			return nil
		}
		if strings.Contains(lower, "turns ") && (strings.Contains(lower, "wider") || strings.Contains(lower, "closer")) {
			return nil
		}
		if (facts != nil && (facts["change"] == "longer" || facts["change"] == "shorter")) ||
			strings.Contains(lower, "ray") || strings.Contains(lower, "vertex") ||
			strings.Contains(lower, "acute") || strings.Contains(lower, "obtuse") ||
			strings.Contains(lower, "right angle") || strings.Contains(lower, "straight angle") {
			return []string{"geo.basic.points_lines"}
		}
		return nil

	case "geo.basic.angle_measure":
		return []string{"geo.basic.angles"}

	case "geo.triangle.types", "geo.quad.types":
		if strings.Contains(lower, "degree") || strings.Contains(lower, "right angle") || strings.Contains(lower, "by its angles") || strings.Contains(lower, "90°") {
			return []string{"geo.basic.angles"}
		}
		if strings.Contains(lower, "parallel") {
			return []string{"geo.basic.points_lines"}
		}
		return nil

	case "geo.quad.perimeter":
		ns := g4ExtractInts(stem)
		switch {
		case strings.Contains(lower, "triang") && len(ns) == 3:
			return append(g4AddSkills(ns[0], ns[1]), g4AddSkills(ns[0]+ns[1], ns[2])...)
		case strings.Contains(lower, "square") && len(ns) == 1:
			return []string{"geo.quad.types", g4MulSkill(4, ns[0])}
		case strings.Contains(lower, "rectangular") && len(ns) == 2:
			if strings.Contains(lower, "its width") || strings.Contains(lower, "its length") {
				return append(g4SubSkills(ns[0]/2, ns[1]), "geo.quad.types")
			}
			return append(g4AddSkills(ns[0], ns[1]), "geo.quad.types")
		}
		return nil

	case "geo.quad.area":
		return g4QuadAreaSkillDemand(stem, lower, practiceFocus, facts)

	case "geo.transform.symmetry":
		// Only attribute triangle or quadrilateral classification when the
		// figure is actually a triangle or quadrilateral; block letters like O
		// or non-polygon icons return nil.
		hasTri := strings.Contains(lower, "triangle")
		hasQuad := strings.Contains(lower, "rectangle") || strings.Contains(lower, "square") ||
			strings.Contains(lower, "rhombus") || strings.Contains(lower, "trapezoid") ||
			strings.Contains(lower, "parallelogram") || strings.Contains(lower, "kite") ||
			strings.Contains(lower, "quadrilateral")
		if hasTri && !hasQuad {
			return []string{"geo.triangle.types"}
		}
		if hasQuad && !hasTri {
			return []string{"geo.quad.types"}
		}
		if hasTri && hasQuad {
			return []string{"geo.triangle.types", "geo.quad.types"}
		}
		return nil
	}

	// Safe empty default: never guess from coarse topic-level links.
	return nil
}

func g4MultiStepSkillDemand(kpOrdinal int, stem, lower, practiceFocus string, facts map[string]string) []string {
	// KP 4 asks the learner to select a matching equation rather than execute
	// multi-digit arithmetic or remainder interpretation.
	if kpOrdinal == 4 || strings.Contains(lower, "which equation") ||
		practiceFocus == "each_plus" || practiceFocus == "each_minus" ||
		practiceFocus == "total_plus" || practiceFocus == "total_minus" ||
		(facts != nil && (strings.Contains(facts["answer"], "=") || strings.Contains(facts["answer"], " n"))) {
		return nil
	}
	kind := ""
	if facts != nil {
		kind = facts["kind"]
	}
	if kind == "" {
		kind = g4InferMultiStepKind(stem, lower, practiceFocus)
	}
	nums := g4ExtractInts(stem)

	switch kind {
	case "add_mul":
		var a, b, c int
		if facts != nil {
			a, _ = g4ParseInt(facts["a"])
			b, _ = g4ParseInt(facts["b"])
			c, _ = g4ParseInt(facts["c"])
		}
		if a == 0 || b == 0 || c == 0 {
			if pm := g4DemandKitPanesRe.FindStringSubmatch(stem); pm != nil {
				a, _ = g4ParseInt(pm[1])
				b, _ = g4ParseInt(pm[2])
			}
			if cm := g4DemandKitFirstRe.FindStringSubmatch(stem); cm != nil {
				c, _ = g4ParseInt(cm[1])
			} else if cm := g4DemandKitLastRe.FindStringSubmatch(stem); cm != nil {
				c, _ = g4ParseInt(cm[1])
			}
		}
		if a > 0 && b > 0 && c > 0 {
			skills := []string{g4MulSkill(a+b, c)}
			return append(skills, g4AddSkills(a, b)...)
		}
		return []string{"arith.mult.double", "arith.add.double"}

	case "mul_add":
		a, b, c := g4ThreeInts(facts, "a", "b", "c", nums)
		if a > 0 && b > 0 && c > 0 {
			skills := []string{g4MulSkill(a, b)}
			return append(skills, g4AddSkills(a*b, c)...)
		}
		return []string{"arith.mult.double", "arith.add.double"}

	case "mul_sub":
		a, b, c := g4ThreeInts(facts, "a", "b", "c", nums)
		if a > 0 && b > 0 && c > 0 {
			skills := []string{g4MulSkill(a, b)}
			return append(skills, g4SubSkills(a*b, c)...)
		}
		return []string{"arith.mult.double", "arith.sub.borrow"}

	case "two_mul_add":
		a, b, c := g4ThreeInts(facts, "a", "b", "c", nums)
		d := 0
		if facts != nil {
			d, _ = g4ParseInt(facts["d"])
		} else if len(nums) >= 4 {
			d = nums[3]
		}
		skills := []string{"arith.mult.tables"}
		if a > 0 && b > 0 && c > 0 && d > 0 {
			skills = append(skills, g4AddSkills(a*b, c*d)...)
		} else {
			skills = append(skills, "arith.add.double")
		}
		return skills

	case "add_div_crates":
		a, b, c := g4ThreeInts(facts, "a", "b", "c", nums)
		if (a == 0 || b == 0 || c == 0) && g4DemandCratesFishRe.MatchString(stem) {
			m := g4DemandCratesFishRe.FindStringSubmatch(stem)
			a, _ = g4ParseInt(m[1])
			b, _ = g4ParseInt(m[2])
			c, _ = g4ParseInt(m[3])
		}
		var skills []string
		if a > 0 && b > 0 {
			skills = append(skills, g4AddSkills(a, b)...)
		} else {
			skills = append(skills, "arith.add.double")
		}
		hasRem := false
		if facts != nil && facts["r"] != "" {
			hasRem = facts["r"] != "0"
		} else if practiceFocus == "crates_extra" {
			hasRem = true
		} else if practiceFocus == "crates_exact" {
			hasRem = false
		} else if a > 0 && b > 0 && c > 0 {
			hasRem = (a+b)%c != 0
		}
		if hasRem {
			skills = append(skills, "arith.div.interpret_remainder")
		} else {
			skills = append(skills, "arith.div.basic")
		}
		return skills

	case "sub_div_exact":
		total, u, _ := g4ThreeInts(facts, "total", "u", "g", nums)
		var skills []string
		if total > 0 && u > 0 {
			skills = append(skills, g4SubSkills(total, u)...)
		} else {
			skills = append(skills, "arith.sub.double")
		}
		return append(skills, "arith.div.basic")

	case "mul_div_exact":
		a, b, _ := g4ThreeInts(facts, "a", "b", "c", nums)
		if a > 0 && b > 0 {
			return []string{g4MulSkill(a, b), "arith.div.basic"}
		}
		return []string{"arith.mult.tables", "arith.div.basic"}

	case "budget_spent", "cut_used":
		a, p, c, q := g4FiveStepOperands(facts, nums)
		skills := []string{g4MulSkill(a, p), g4MulSkill(c, q)}
		if a > 0 && p > 0 && c > 0 && q > 0 {
			skills = append(skills, g4AddSkills(a*p, c*q)...)
		} else {
			skills = append(skills, "arith.add.double")
		}
		return skills

	case "budget_left", "cut_left":
		budget := 0
		if facts != nil {
			budget, _ = g4ParseInt(facts["budget"])
			if budget == 0 {
				budget, _ = g4ParseInt(facts["total"])
			}
		} else if len(nums) >= 1 {
			budget = nums[0]
		}
		a, p, c, q := g4FiveStepOperands(facts, nums)
		skills := []string{g4MulSkill(a, p), g4MulSkill(c, q)}
		spent := a*p + c*q
		if a > 0 && p > 0 && c > 0 && q > 0 {
			skills = append(skills, g4AddSkills(a*p, c*q)...)
		}
		if budget > 0 && spent > 0 && budget >= spent {
			skills = append(skills, g4SubSkills(budget, spent)...)
		} else {
			skills = append(skills, "arith.sub.borrow")
		}
		return skills

	case "budget_split", "cut_split":
		budget, a, p := g4FourStepOperands(facts, nums)
		skills := []string{g4MulSkill(a, p)}
		if budget > 0 && a > 0 && p > 0 && budget >= a*p {
			skills = append(skills, g4SubSkills(budget, a*p)...)
		} else {
			skills = append(skills, "arith.sub.double")
		}
		return append(skills, "arith.div.basic")

	case "budget_split_add", "cut_split_add":
		budget, a, p := g4FourStepOperands(facts, nums)
		skills := []string{g4MulSkill(a, p)}
		if budget > 0 && a > 0 && p > 0 {
			skills = append(skills, g4AddSkills(budget, a*p)...)
		} else {
			skills = append(skills, "arith.add.double")
		}
		return append(skills, "arith.div.basic")
	}
	return nil
}

func g4InferMultiStepKind(stem, lower, practiceFocus string) string {
	switch practiceFocus {
	case "add_mul", "mul_add", "mul_sub", "two_mul_add", "sub_div_exact", "mul_div_exact":
		return practiceFocus
	case "crates_extra", "crates_exact":
		return "add_div_crates"
	case "amount_left":
		if strings.Contains(lower, "budget") {
			return "budget_left"
		}
		return "cut_left"
	case "amount_used":
		if strings.Contains(lower, "budget") {
			return "budget_spent"
		}
		return "cut_used"
	case "share_less":
		if strings.Contains(lower, "budget") {
			return "budget_split"
		}
		return "cut_split"
	case "share_more":
		if strings.Contains(lower, "budget") {
			return "budget_split_add"
		}
		return "cut_split_add"
	}
	switch {
	case strings.Contains(lower, "top panes and") && strings.Contains(lower, "side panes"):
		return "add_mul"
	case strings.Contains(lower, "rope coils"):
		return "two_mul_add"
	case strings.Contains(lower, "pack all of the fish"):
		return "add_div_crates"
	case strings.Contains(lower, "sets aside") && strings.Contains(lower, "equally into"):
		return "sub_div_exact"
	case strings.Contains(lower, "shares all the markers equally"):
		return "mul_div_exact"
	case strings.Contains(lower, "left in the budget"):
		return "budget_left"
	case strings.Contains(lower, "spend altogether"):
		return "budget_spent"
	case strings.Contains(lower, "meters of rope are left"):
		return "cut_left"
	case strings.Contains(lower, "crew cut altogether"):
		return "cut_used"
	case strings.Contains(lower, "splits the remaining dollars"):
		return "budget_split"
	case strings.Contains(lower, "adds the refund"):
		return "budget_split_add"
	case strings.Contains(lower, "remaining rope to cut"):
		return "cut_split"
	case strings.Contains(lower, "joins") && strings.Contains(lower, "splits the total rope"):
		return "cut_split_add"
	case strings.Contains(lower, "remain?"):
		return "mul_sub"
	case strings.Contains(lower, "in all?"):
		return "mul_add"
	}
	return ""
}

func g4BarGraphOperands(stem string, facts map[string]string) (int, int, bool) {
	if facts != nil {
		if a, okA := g4ParseInt(facts["val1"]); okA {
			if b, okB := g4ParseInt(facts["val2"]); okB {
				return a, b, true
			}
		}
		if a, okA := g4ParseInt(facts["a"]); okA {
			if b, okB := g4ParseInt(facts["b"]); okB {
				return a, b, true
			}
		}
	}
	// Parse real generated "Scaled bar graph (...): Room A: 20 | Room B: 10 ..."
	// headers and match the exact two categories asked in the question sentence,
	// ignoring the "scale by N" clause completely.
	if idx := strings.Index(stem, "):"); idx >= 0 {
		rest := stem[idx+2:]
		dotIdx := strings.Index(rest, ".")
		if dotIdx > 0 {
			header := rest[:dotIdx]
			questionPart := rest[dotIdx+1:]
			type catVal struct {
				name string
				val  int
			}
			var entries []catVal
			for _, part := range strings.Split(header, "|") {
				m := g4DemandBarEntryRe.FindStringSubmatch(strings.TrimSpace(part))
				if m == nil {
					continue
				}
				name := strings.TrimSpace(m[1])
				v, ok := g4ParseInt(m[2])
				if name != "" && ok {
					entries = append(entries, catVal{name: name, val: v})
				}
			}
			qLower := strings.ToLower(questionPart)
			var matched []int
			for _, e := range entries {
				if strings.Contains(qLower, strings.ToLower(e.name)) {
					matched = append(matched, e.val)
				}
			}
			if len(matched) == 2 {
				return matched[0], matched[1], true
			}
		}
	}
	// Parse explicit bar values rather than grabbing a graph scale number.
	named := g4DemandBarNamedRe.FindAllStringSubmatch(stem, 4)
	if len(named) >= 2 {
		a, okA := g4ParseInt(named[0][1])
		b, okB := g4ParseInt(named[1][1])
		if okA && okB {
			return a, b, true
		}
	}
	return 0, 0, false
}

func g4BarGraphAllValues(stem string) []int {
	idx := strings.Index(stem, "):")
	if idx < 0 {
		return nil
	}
	rest := stem[idx+2:]
	dotIdx := strings.Index(rest, ".")
	if dotIdx <= 0 {
		return nil
	}
	var vals []int
	for _, part := range strings.Split(rest[:dotIdx], "|") {
		m := g4DemandBarEntryRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			continue
		}
		if v, ok := g4ParseInt(m[2]); ok {
			vals = append(vals, v)
		}
	}
	return vals
}

// Identifying three eighths as three unit pieces is not a table fact.
// Only multiply when there are multiple groups of multiple pieces. No
// format here requires actually adding a list of like fractions.
func g4WholeFractionSkills(stem string, facts map[string]string) []string {
	parts := []string{"frac.basics.parts"}
	n, okN := g4ParseInt(facts["num"])
	w, okW := g4ParseInt(facts["whole"])
	if !okN || !okW {
		f := g4DemandFracRe.FindAllStringSubmatch(stem, 2)
		if len(f) == 0 {
			return nil
		}
		if len(f) != 1 {
			return parts
		}
		n, _ = g4ParseInt(f[0][1] + f[0][3])
		outside := g4ExtractInts(strings.Replace(stem, f[0][0], "", 1))
		if len(outside) == 1 {
			w = outside[0]
		}
	}
	if facts["kind"] != "unit_decomp" && n > 1 && w > 1 {
		return append(parts, "arith.mult.tables")
	}
	return parts
}

func g4ParseFracPair(stem string, facts map[string]string) (int, int, int, int, bool) {
	if facts != nil {
		an, ok1 := g4ParseInt(facts["a_num"])
		ad, ok2 := g4ParseInt(facts["a_den"])
		bn, ok3 := g4ParseInt(facts["b_num"])
		bd, ok4 := g4ParseInt(facts["b_den"])
		if ok1 && ok2 && ok3 && ok4 {
			return an, ad, bn, bd, true
		}
	}
	matches := g4DemandFracRe.FindAllStringSubmatch(stem, 2)
	if len(matches) < 2 {
		return 0, 0, 0, 0, false
	}
	readPair := func(m []string) (int, int, bool) {
		if m[1] != "" {
			n, ok1 := g4ParseInt(m[1])
			d, ok2 := g4ParseInt(m[2])
			return n, d, ok1 && ok2
		}
		n, ok1 := g4ParseInt(m[3])
		d, ok2 := g4ParseInt(m[4])
		return n, d, ok1 && ok2
	}
	an, ad, okA := readPair(matches[0])
	bn, bd, okB := readPair(matches[1])
	if !okA || !okB {
		return 0, 0, 0, 0, false
	}
	return an, ad, bn, bd, true
}

func g4QuadAreaSkillDemand(stem, lower, practiceFocus string, facts map[string]string) []string {
	shape := ""
	if facts != nil {
		shape = facts["shape"]
	}
	// Fixed-area / compare-perimeters prompts exercise perimeter addition, never area multiplication.
	if shape == "fixed_area" || practiceFocus == "compare_perimeters" ||
		strings.Contains(lower, "greater perimeter") || strings.Contains(lower, "larger perimeter") ||
		strings.Contains(lower, "smaller perimeter") || strings.Contains(lower, "longer perimeter") ||
		strings.Contains(lower, "feet of perimeter") || strings.Contains(lower, "longer-border") {
		skills := []string{"geo.quad.types", "geo.quad.perimeter"}
		l1, w1, l2, w2, ok := g4QuadContrastDims(stem, facts)
		if ok {
			skills = append(skills, g4AddSkills(l1+w1, l1+w1)...)
			skills = append(skills, g4AddSkills(l2+w2, l2+w2)...)
		} else {
			skills = append(skills, "arith.add.double")
		}
		return skills
	}
	// Fixed-perimeter / compare-areas prompts exercise multiplication sized to
	// the actual rectangle dimensions (e.g. 8 x 4 vs 7 x 5 uses arith.mult.tables,
	// never arith.mult.double).
	if shape == "fixed_perimeter" || practiceFocus == "compare_areas" ||
		strings.Contains(lower, "larger garden cover") || strings.Contains(lower, "more square") {
		l1, w1, l2, w2, ok := g4QuadContrastDims(stem, facts)
		if !ok {
			return nil
		}
		skills := []string{"geo.quad.types", g4MulSkill(l1, w1), g4MulSkill(l2, w2)}
		skills = append(skills, g4SubSkills(l1*w1, l2*w2)...)
		return skills
	}
	// Missing width or length from area divides area by the known side.
	if strings.Contains(lower, "what is its width") || strings.Contains(lower, "what is its length") {
		area, known := 0, 0
		if facts != nil {
			area, _ = g4ParseInt(facts["area"])
			known, _ = g4ParseInt(facts["base"])
		}
		if area == 0 || known == 0 {
			nums := g4ExtractInts(stem)
			if len(nums) >= 2 {
				area, known = nums[0], nums[1]
			}
		}
		if area > 0 && known > 0 && known <= 12 && area/known <= 12 {
			return []string{"geo.quad.types", "arith.div.basic"}
		}
		if area > 0 && known > 0 {
			return []string{"geo.quad.types", "arith.div.partial_quotients"}
		}
		return nil
	}
	if shape == "l_shape" || strings.Contains(lower, "l-shaped") {
		ns := g4ExtractInts(stem)
		if len(ns) != 4 || ns[2] <= ns[0] {
			return nil
		}
		top, left, wing, right := ns[0], ns[1], ns[2]-ns[0], ns[3]
		skills := []string{"geo.quad.types", g4MulSkill(top, left), g4MulSkill(wing, right)}
		return append(skills, g4AddSkills(top*left, wing*right)...)
	}
	if shape == "rectangle" || shape == "square" || strings.Contains(lower, "area") {
		var l, w int
		if facts != nil {
			l, _ = g4ParseInt(facts["base"])
			w, _ = g4ParseInt(facts["height"])
		}
		if l == 0 || w == 0 {
			nums := g4ExtractInts(stem)
			if shape == "square" || strings.Contains(lower, "square tile") || strings.Contains(lower, "side length of") {
				if len(nums) >= 1 {
					l, w = nums[0], nums[0]
				}
			} else if len(nums) >= 2 {
				l, w = nums[0], nums[1]
			}
		}
		if l > 0 && w > 0 {
			return []string{"geo.quad.types", g4MulSkill(l, w)}
		}
	}
	return nil
}

func g4QuadContrastDims(stem string, facts map[string]string) (int, int, int, int, bool) {
	if facts != nil {
		l1, ok1 := g4ParseInt(facts["l1"])
		w1, ok2 := g4ParseInt(facts["w1"])
		l2, ok3 := g4ParseInt(facts["l2"])
		w2, ok4 := g4ParseInt(facts["w2"])
		if ok1 && ok2 && ok3 && ok4 {
			return l1, w1, l2, w2, true
		}
	}
	ms := g4DemandDimsByRe.FindAllStringSubmatch(stem, 2)
	if len(ms) == 2 {
		l1, ok1 := g4ParseInt(ms[0][1])
		w1, ok2 := g4ParseInt(ms[0][2])
		l2, ok3 := g4ParseInt(ms[1][1])
		w2, ok4 := g4ParseInt(ms[1][2])
		if ok1 && ok2 && ok3 && ok4 {
			return l1, w1, l2, w2, true
		}
	}
	return 0, 0, 0, 0, false
}

func g4LinePlotSkillDemand(kpOrdinal int, stem, lower, practiceFocus string, facts map[string]string) []string {
	kind := ""
	if facts != nil {
		kind = facts["kind"]
	}
	if kind == "" {
		kind = practiceFocus
	}
	// KP 4: whole-number plots, bar graphs and survey design never exercise
	// fractional number lines or mixed-number fraction arithmetic.
	if strings.HasPrefix(kind, "survey_") || kind == "survey_question" ||
		strings.Contains(lower, "numerical data") || strings.Contains(lower, "categorical data") ||
		strings.Contains(lower, "survey question") {
		return nil
	}
	if kind == "build_whole_plot" || (strings.HasPrefix(lower, "make a line plot") && !strings.Contains(lower, "by 1/")) {
		return nil
	}
	if strings.HasPrefix(kind, "bar_") || kind == "bar_graph" || strings.Contains(lower, "bar graph") ||
		(kpOrdinal == 4 && !strings.Contains(lower, "by 1/")) {
		if kind == "bar_total" || strings.Contains(lower, "in all") || strings.Contains(lower, "altogether") {
			if vals := g4BarGraphAllValues(stem); len(vals) >= 2 {
				sum := vals[0]
				var skills []string
				for _, v := range vals[1:] {
					skills = append(skills, g4AddSkills(sum, v)...)
					sum += v
				}
				return skills
			}
		}
		a, b, ok := g4BarGraphOperands(stem, facts)
		if !ok {
			return nil
		}
		if kind == "bar_more" || kind == "bar_fewer" ||
			strings.Contains(lower, "more") || strings.Contains(lower, "fewer") || strings.Contains(lower, "difference") {
			return g4SubSkills(a, b)
		}
		if kind == "bar_two_sum" || strings.Contains(lower, "combined") || strings.Contains(lower, "in all") || strings.Contains(lower, "altogether") || strings.Contains(lower, "total") {
			return g4AddSkills(a, b)
		}
		return nil
	}
	// The plot's scale alone does not tell us which computation was requested.
	// Read only the endpoints or stacks named by this item. This also works
	// for old bookmarks that no longer have generator metadata.
	if kind == "count_total" || strings.Contains(lower, "shown on the line plot in all") {
		return nil
	}
	if !strings.Contains(lower, "line plot") {
		return nil
	}
	if kind == "build_plot" || strings.HasPrefix(lower, "make a line plot") {
		return []string{"frac.basics.number_line"}
	}
	header, task := "", ""
	if _, body, found := strings.Cut(lower, "):"); found {
		header, task, _ = strings.Cut(body, ". ")
	}
	labels := []string{}
	if strings.Contains(task, "longest and shortest") {
		ticks := g4DemandTickRe.FindAllStringSubmatch(strings.ToUpper(header), -1)
		if len(ticks) > 1 {
			labels = []string{ticks[0][1], ticks[len(ticks)-1][1]}
		}
	} else if strings.Contains(task, "length of all") {
		for _, match := range g4DemandSelectedRe.FindAllStringSubmatch(task, -1) {
			labels = append(labels, match[1])
		}
	} else if strings.Contains(lower, " by 1/") {
		return []string{"frac.basics.number_line"}
	}
	sawFraction, mixed := false, false
	for _, v := range labels {
		sawFraction = sawFraction || strings.Contains(v, "/")
		mixed = mixed || strings.Contains(v, " ")
	}
	if !sawFraction {
		return nil
	}
	add, sub := "frac.add.same", "frac.sub.same"
	if mixed {
		add, sub = "frac.mixed.add", "frac.mixed.sub"
	}
	skills := []string{"frac.basics.number_line"}
	if strings.Contains(task, "difference") {
		skills = append(skills, sub)
		if strings.Contains(task, "longest and shortest") {
			return skills
		}
	}
	return append(skills, add)
}

func g4MeasureConvertSkillDemand(stem, lower, practiceFocus string, facts map[string]string) []string {
	kind := ""
	from := ""
	factor := 0
	if facts != nil {
		kind = facts["kind"]
		from = facts["from"]
		factor, _ = g4ParseInt(facts["factor"])
	}
	if from == "" {
		switch {
		case strings.Contains(lower, "kilometer") || strings.Contains(lower, " km"):
			from = "km"
			factor = 1000
		case strings.Contains(lower, "kilogram") || strings.Contains(lower, " kg"):
			from = "kg"
			factor = 1000
		case strings.Contains(lower, "liter") || strings.Contains(stem, " L ") || strings.Contains(stem, " mL"):
			from = "L"
			factor = 1000
		case strings.Contains(lower, "centimeter") || strings.Contains(lower, " cm"):
			from = "m"
			factor = 100
		case strings.Contains(lower, "yard") || strings.Contains(lower, " yd"):
			from = "yd"
			factor = 3
		case strings.Contains(lower, "pound") || strings.Contains(lower, " lb"):
			from = "lb"
			factor = 16
		case strings.Contains(lower, "feet") || strings.Contains(lower, " ft"):
			from = "ft"
			factor = 12
		case strings.Contains(lower, "hour") || strings.Contains(lower, " hr") || strings.Contains(lower, "minute") || strings.Contains(lower, " min"):
			from = "hr"
			factor = 60
		}
	}
	var skills []string
	// Only actual reverse conversion tables ("| ? ft = 36 in") require division;
	// a question mark at the end of a sentence never implies division.
	if factor != 100 && factor != 1000 {
		switch {
		case kind == "table_reverse" || g4DemandTableRevRe.MatchString(stem):
			if factor <= 12 {
				skills = append(skills, "arith.div.basic")
			}
		case factor == 3:
			skills = append(skills, "arith.mult.tables")
		case factor > 0:
			skills = append(skills, "arith.mult.double")
		}
	}
	// Converting hours to minutes is pure multiplication by 60, not clock
	// elapsed-time interval reasoning (arith.time.elapsed).
	switch from {
	case "km", "kg", "L":
		skills = append(skills, "arith.place.thousands")
	case "m":
		skills = append(skills, "arith.place.hundreds")
	}

	isWordAdd := kind == "word_add" || practiceFocus == "word_add" || strings.Contains(lower, "combined total") || strings.Contains(lower, "altogether")
	isWordSub := kind == "word_sub" || practiceFocus == "word_sub" || strings.Contains(lower, "longer is") || strings.Contains(lower, "heavier is") || strings.Contains(lower, "more is")
	if isWordAdd || isWordSub {
		mixed, mok := g4ParseInt(facts["mixed_total"])
		other, ook := g4ParseInt(facts["other"])
		if (!mok || !ook) && factor > 0 {
			if nums := g4ExtractInts(stem); len(nums) == 3 {
				// Only use an unambiguous mixed unit adjacent to the larger unit.
				parts := strings.SplitN(stem, " and the second ", 2)
				if len(parts) == 2 {
					switch len(g4ExtractInts(parts[0])) {
					case 1:
						mixed, other = nums[1]*factor+nums[2], nums[0]
						mok, ook = true, true
					case 2:
						mixed, other = nums[0]*factor+nums[1], nums[2]
						mok, ook = true, true
					}
				}
			}
		}
		if mok && ook {
			if isWordAdd {
				skills = append(skills, g4AddSkills(mixed, other)...)
			} else {
				skills = append(skills, g4SubSkills(mixed, other)...)
			}
		}
	}
	return skills
}

func g4WordComparisonSkillDemand(stem, lower, practiceFocus string, facts map[string]string) []string {
	kind := ""
	if facts != nil {
		kind = facts["kind"]
	}
	if kind == "" {
		kind = practiceFocus
	}
	nums := g4ExtractInts(stem)
	switch kind {
	case "mult_larger":
		a, b := 0, 0
		if facts != nil {
			a, _ = g4ParseInt(facts["base"])
			b, _ = g4ParseInt(facts["k"])
		} else if len(nums) >= 2 {
			a, b = nums[0], nums[1]
		}
		if a > 0 && b > 0 {
			return []string{g4MulSkill(a, b)}
		}
		return []string{"arith.mult.tables"}
	case "add_larger":
		a, b := 0, 0
		if facts != nil {
			a, _ = g4ParseInt(facts["base"])
			b, _ = g4ParseInt(facts["k"])
		} else if len(nums) >= 2 {
			a, b = nums[0], nums[1]
		}
		if a > 0 && b > 0 {
			return g4AddSkills(a, b)
		}
		return []string{"arith.add.double"}
	case "find_mult", "find_smaller":
		return []string{"arith.div.basic"}
	case "add_diff", "add_smaller":
		if facts != nil {
			hi, _ := g4ParseInt(facts["larger"])
			lo, _ := g4ParseInt(facts["smaller"])
			if facts["unknown"] == "smaller" {
				lo, _ = g4ParseInt(facts["k"])
			}
			if hi > 0 && lo > 0 {
				return g4SubSkills(hi, lo)
			}
		} else if len(nums) >= 2 {
			return g4SubSkills(nums[0], nums[1])
		}
		return nil
	case "large_mult":
		return []string{"arith.mult.double"}
	case "large_div":
		return []string{"arith.div.partial_quotients", "arith.div.basic"}
	case "total_both":
		if len(nums) == 2 {
			a, k := nums[0], nums[1]
			return append(g4AddSkills(a, a*k), g4MulSkill(a, k))
		}
		return nil
	}
	return nil
}

func g4PatternRuleSkillDemand(kpOrdinal int, stem, lower string, facts map[string]string) []string {
	kind := facts["kind"]
	if kind == "feature_ones_digit" || strings.Contains(lower, "ones digit") {
		return []string{"arith.place.tens"}
	}
	if kind == "feature_even_odd" || strings.Contains(lower, "even") || strings.Contains(lower, "odd") || strings.Contains(lower, "which statement is true about the numbers") {
		return []string{"arith.factor.even_odd"}
	}
	if kind == "shape_square" || kind == "shape_rect" || strings.Contains(lower, "how many tiles are in figure") {
		return []string{"arith.mult.tables"}
	}
	ns := g4ExtractInts(stem)
	if len(ns) < 2 {
		return nil
	}
	if kind == "shape_panels" || strings.Contains(lower, "permanent corner stars") {
		n := ns[len(ns)-1]
		return append(g4AddSkills(ns[0], ns[1]*n), g4MulSkill(ns[1], n))
	}
	// Start at the last supplied term and count only the missing steps.
	step, n := ns[1], ns[len(ns)-1]
	x := ns[len(ns)-2]
	if n < 4 || n > 12 || len(ns) < 6 {
		return nil
	}
	var skills []string
	for pos := 4; pos <= n; pos++ {
		switch {
		case strings.Contains(lower, "subtract"):
			if x < step {
				return nil
			}
			skills = append(skills, g4SubSkills(x, step)...)
			x -= step
		case strings.Contains(lower, "multiply"):
			skills = append(skills, g4MulSkill(x, step))
			x *= step
		case strings.Contains(lower, "add"):
			skills = append(skills, g4AddSkills(x, step)...)
			x += step
		default:
			return nil
		}
	}
	return skills
}

func g4FactOrStemPair(facts map[string]string, k1, k2, stem string) ([2]int, bool) {
	if facts != nil {
		a, okA := g4ParseInt(facts[k1])
		b, okB := g4ParseInt(facts[k2])
		if okA && okB {
			return [2]int{a, b}, true
		}
	}
	nums := g4ExtractInts(stem)
	if len(nums) >= 2 {
		return [2]int{nums[0], nums[1]}, true
	}
	return [2]int{}, false
}

func g4ThreeInts(facts map[string]string, k1, k2, k3 string, nums []int) (int, int, int) {
	if facts != nil {
		a, okA := g4ParseInt(facts[k1])
		b, okB := g4ParseInt(facts[k2])
		c, okC := g4ParseInt(facts[k3])
		if okA && okB && okC {
			return a, b, c
		}
	}
	if len(nums) >= 3 {
		return nums[0], nums[1], nums[2]
	}
	return 0, 0, 0
}

func g4FiveStepOperands(facts map[string]string, nums []int) (int, int, int, int) {
	if facts != nil {
		a, _ := g4ParseInt(facts["a"])
		p, _ := g4ParseInt(facts["p"])
		if p == 0 {
			p, _ = g4ParseInt(facts["b"])
		}
		c, _ := g4ParseInt(facts["c"])
		q, _ := g4ParseInt(facts["q"])
		if q == 0 {
			q, _ = g4ParseInt(facts["d"])
		}
		if a > 0 && p > 0 && c > 0 && q > 0 {
			return a, p, c, q
		}
	}
	if len(nums) >= 5 {
		return nums[1], nums[2], nums[3], nums[4]
	}
	return 0, 0, 0, 0
}

func g4FourStepOperands(facts map[string]string, nums []int) (int, int, int) {
	if facts != nil {
		budget, _ := g4ParseInt(facts["budget"])
		if budget == 0 {
			budget, _ = g4ParseInt(facts["total"])
		}
		a, _ := g4ParseInt(facts["a"])
		p, _ := g4ParseInt(facts["p"])
		if p == 0 {
			p, _ = g4ParseInt(facts["b"])
		}
		if budget > 0 && a > 0 && p > 0 {
			return budget, a, p
		}
	}
	if len(nums) >= 3 {
		return nums[0], nums[1], nums[2]
	}
	return 0, 0, 0
}

func g4PriceCents(submatch []string) int {
	if len(submatch) < 3 {
		return 0
	}
	d, _ := g4ParseInt(submatch[1])
	c, _ := g4ParseInt(submatch[2])
	return d*100 + c
}

func g4MixedNumDen(submatch []string) (int, int) {
	if len(submatch) < 6 {
		return 0, 0
	}
	if submatch[2] != "" {
		n, _ := g4ParseInt(submatch[2])
		d, _ := g4ParseInt(submatch[3])
		return n, d
	}
	n, _ := g4ParseInt(submatch[4])
	d, _ := g4ParseInt(submatch[5])
	return n, d
}

func g4NoBorrowSub(a, b int) int {
	res := 0
	place := 1
	for a > 0 || b > 0 {
		d := a%10 - b%10
		if d < 0 {
			d = -d
		}
		res += d * place
		place *= 10
		a /= 10
		b /= 10
	}
	return res
}

func g4NonEmptySubsetSum(vals []int, target int) bool {
	if target <= 0 || len(vals) == 0 {
		return false
	}
	var dfs func(idx, rem int, picked bool) bool
	dfs = func(idx, rem int, picked bool) bool {
		if rem == 0 && picked {
			return true
		}
		if rem < 0 || idx >= len(vals) {
			return false
		}
		if dfs(idx+1, rem-vals[idx], true) {
			return true
		}
		return dfs(idx+1, rem, picked)
	}
	return dfs(0, target, false)
}

// Recompute the sum column by column. A carry lost at one place can
// prevent the next one, so subsets of carries from the correct sum
// cannot simply be subtracted as if they were independent.
func g4OmittedCarryMatch(a, b, ans, expected int) bool {
	if a < 0 || b < 0 || a+b != expected || ans <= 0 || ans >= expected {
		return false
	}
	carry := 0
	for a > 0 || b > 0 {
		total := a%10 + b%10 + carry
		if total%10 != ans%10 {
			return false
		}
		a, b, ans = a/10, b/10, ans/10
		carry = total / 10
		if carry == 1 && ans%10 == (a%10+b%10)%10 {
			carry = 0
		}
	}
	return ans == carry
}

func g4BorrowedFromPlaces(a, b int) []int {
	if a < b || b < 0 {
		return nil
	}
	var places []int
	seen := make(map[int]bool)
	addPlace := func(p int) {
		if !seen[p] {
			seen[p] = true
			places = append(places, p)
		}
	}
	borrow := 0
	place := 1
	origA := a
	for a > 0 || b > 0 {
		da := a%10 - borrow
		db := b % 10
		if da < db {
			addPlace(place * 10)
			chainPlace := place * 10
			remA := origA / chainPlace
			for remA > 0 && remA%10 == 0 {
				chainPlace *= 10
				addPlace(chainPlace)
				remA /= 10
			}
			borrow = 1
		} else {
			borrow = 0
		}
		a /= 10
		b /= 10
		place *= 10
	}
	return places
}

// g4BorrowColumnMatch reports whether ansInt reflects an authentic borrowing
// mistake on a - b = expInt: either digit-by-digit subtraction without trading
// or exceeding expInt by one or more exact columns from which a - b borrowed.
func g4BorrowColumnMatch(a, b, ansInt, expInt int) bool {
	if a < b || a-b != expInt || !g4SubBorrows(a, b) || ansInt == expInt {
		return false
	}
	if ansInt == g4NoBorrowSub(a, b) {
		return true
	}
	if ansInt <= expInt {
		return false
	}
	return g4NonEmptySubsetSum(g4BorrowedFromPlaces(a, b), ansInt-expInt)
}

// Grade4ImplicatedPrereqsForMiss determines which direct prerequisites of
// conceptID are genuinely implicated by a wrong learner response on a specific
// served item. It defaults safely to nil so ambiguous guesses, off-by-one slips,
// step-1 subtotals, exact sums on estimates and possible supporting skills keep
// targeted fresh retry and halt without demoting prerequisites or enqueuing
// remedial work.
func Grade4ImplicatedPrereqsForMiss(dag *concepts.DAG, conceptID string, kpOrdinal int, question, answer, expected, practiceFocus string, demand []string) []string {
	if dag == nil {
		return nil
	}
	c := dag.Concept(conceptID)
	if c == nil || len(c.Prerequisites) == 0 {
		return nil
	}
	// Possible demand is a ceiling, never sufficient evidence of
	// difficulty. A candidate also must teach the specific missing move.
	filterDirect := func(id string) []string {
		if slices.Contains(c.Prerequisites, id) && slices.Contains(demand, id) {
			return []string{id}
		}
		return nil
	}

	stem := generator.QuestionStem(question)
	lower := strings.ToLower(stem)
	ansInt, ansOK := g4ParseInt(answer)
	expInt, expOK := g4ParseInt(expected)

	switch conceptID {
	case "arith.word.multi_step":
		kind := g4InferMultiStepKind(stem, lower, practiceFocus)
		switch kind {
		case "add_div_crates":
			if m := g4DemandCratesFishRe.FindStringSubmatch(stem); m != nil {
				a, _ := g4ParseInt(m[1])
				b, _ := g4ParseInt(m[2])
				per, _ := g4ParseInt(m[3])
				if per > 0 && (a+b)%per != 0 {
					fullCrates := (a + b) / per
					if ansOK && ansInt == fullCrates {
						return filterDirect("arith.div.interpret_remainder")
					}
				}
			}
			return nil

		case "budget_left", "cut_left":
			if !ansOK || !expOK {
				return nil
			}
			nums := g4ExtractInts(stem)
			if len(nums) >= 5 {
				budget := nums[0]
				spent := nums[1]*nums[2] + nums[3]*nums[4]
				if ansInt == spent || ansInt == budget {
					return nil
				}
				if g4SubTradesAcrossZero(budget, spent) && g4BorrowColumnMatch(budget, spent, ansInt, expInt) {
					return filterDirect("arith.sub.zeros")
				}
			}
			return nil

		default:
			return nil
		}

	case "arith.div.interpret_remainder":
		// Entering the full quotient or remainder on a needs-extra item shows
		// the learner divided correctly and only needs practice interpreting
		// the extra group inside this topic rather than demoting division.
		return nil

	case "arith.add.carry":
		// The prerequisite teaches only addition without a trade. Keep
		// missing-ten support in this lesson, where the trade is taught.
		return nil

	case "arith.add.triple":
		// Only exact three-digit addition omitting an actual traded unit in
		// the column(s) that carried isolates arith.add.carry.
		if !ansOK || !expOK || strings.Contains(lower, "how many columns") ||
			strings.Contains(lower, "round each number") || strings.Contains(lower, "about how much") || strings.Contains(lower, "estimate") {
			return nil
		}
		nums := g4ExtractInts(stem)
		if len(nums) >= 2 && g4OmittedCarryMatch(nums[0], nums[1], ansInt, expInt) {
			return filterDirect("arith.add.carry")
		}
		return nil

	case "arith.add.four_digit":
		// KP 3 estimation prompts, KP 2 trade-count prompts and unrelated or
		// no-trade misses never lock three-digit addition. Only omitting an
		// actual traded unit on exact four-digit addition implicates arith.add.triple.
		if !ansOK || !expOK || strings.Contains(lower, "how many columns") ||
			strings.Contains(lower, "round each number") || strings.Contains(lower, "about how much") || strings.Contains(lower, "estimate") {
			return nil
		}
		nums := g4ExtractInts(stem)
		if len(nums) >= 2 && g4OmittedCarryMatch(nums[0], nums[1], ansInt, expInt) {
			return filterDirect("arith.add.triple")
		}
		return nil

	case "arith.sub.zeros":
		if !ansOK || !expOK {
			return nil
		}
		nums := g4ExtractInts(stem)
		if len(nums) >= 2 && g4BorrowColumnMatch(nums[0], nums[1], ansInt, expInt) {
			return filterDirect("arith.sub.borrow")
		}
		return nil
	}

	// Safe empty default across all other Grade 4 topics: keep targeted fresh
	// retry and halt without demoting prerequisites or enqueuing remedial work.
	return nil
}

// Grade4EntryLayeringSkills returns the underlying skills genuinely exercised
// in Section 1 (the entry section) of each approved Grade 4 topic. It uses a
// safe empty default so uncertain or multi-branch topics never attract a
// layering bonus for a skill their entry section does not guarantee.
func Grade4EntryLayeringSkills(dag *concepts.DAG) map[string][]string {
	if dag == nil || !concepts.HasGrade4Catalog(dag) {
		return nil
	}
	verifiedEntry := map[string][]string{
		"arith.add.double":              {"arith.add.single"},
		"arith.add.carry":               {"arith.add.double"},
		"arith.add.triple":              {"arith.add.double"},
		"arith.add.four_digit":          {"arith.add.triple"},
		"arith.sub.single":              {"arith.add.single"},
		"arith.sub.double":              {"arith.sub.single"},
		"arith.sub.borrow":              {"arith.sub.double"},
		"arith.sub.zeros":               {"arith.sub.borrow", "arith.place.hundreds"},
		"arith.place.hundreds":          {"arith.place.tens"},
		"arith.place.thousands":         {"arith.place.hundreds"},
		"arith.place.millions":          {"arith.place.thousands"},
		"arith.place.expanded":          {"arith.place.thousands", "arith.place.hundreds"},
		"arith.compare.whole":           {"arith.place.thousands", "arith.place.hundreds"},
		"arith.round.hundreds":          {"arith.place.hundreds"},
		"arith.mult.2_5_10":             {"arith.mult.concept"},
		"arith.mult.double":             {"arith.mult.tables"},
		"arith.mult.triple":             {"arith.mult.double", "arith.mult.tables"},
		"arith.mult.two_by_two":         {"arith.mult.double"},
		"arith.div.concept":             {"arith.mult.concept"},
		"arith.div.basic":               {"arith.mult.tables", "arith.div.concept"},
		"arith.div.remainder":           {"arith.div.basic"},
		"arith.div.interpret_remainder": {"arith.div.basic"},
		"arith.factor.find":             {"arith.mult.tables"},
		"arith.factor.multiple":         {"arith.mult.tables", "arith.factor.find"},
		"arith.factor.prime":            {"arith.factor.find"},
		"arith.factor.composite":        {"arith.factor.find"},
		"frac.basics.concept":           {"arith.div.concept"},
		"frac.basics.parts":             {"frac.basics.concept"},
		"frac.basics.number_line":       {"frac.basics.parts"},
		"frac.basics.equivalent":        {"frac.basics.parts", "arith.mult.tables"},
		"frac.ops.compare":              {"frac.basics.parts"},
		"frac.add.same":                 {"frac.basics.parts"},
		"frac.sub.same":                 {"frac.basics.parts"},
		"frac.mixed.convert":            {"frac.basics.parts"},
		"frac.mixed.add":                {"frac.add.same"},
		"frac.mixed.sub":                {"frac.sub.same"},
		"frac.mult.whole":               {"frac.basics.parts"},
		"arith.dec.intro":               {"arith.place.hundreds", "frac.basics.parts"},
		"arith.dec.compare":             {"arith.dec.intro"},
		"arith.dec.add":                 {"arith.dec.intro", "frac.basics.equivalent"},
		"geo.basic.angle_measure":       {"geo.basic.angles"},
		"geo.quad.area":                 {"geo.quad.types"},
	}
	out := make(map[string][]string, 74)
	for _, c := range dag.Order() {
		if !concepts.IsGrade4Approved(c.ID) {
			continue
		}
		if skills, ok := verifiedEntry[c.ID]; ok {
			out[c.ID] = g4CleanSkillIDs(dag, c.ID, skills)
		} else {
			out[c.ID] = []string{}
		}
	}
	return out
}

// Compare the actual prior attempt with this submission. A replay, a
// rewrapped prompt or a commuted copy of the same sum is a single example.
func g4DistinctRecoveryItems(cid, q1, q2 string) bool {
	a, b := Grade4PromptKey(q1), Grade4PromptKey(q2)
	if a == "" || b == "" || a == b {
		return false
	}
	v, w := g4ExtractInts(a), g4ExtractInts(b)
	if len(v) == 0 || len(w) == 0 {
		return false
	}
	switch cid {
	case "arith.add.triple", "arith.add.four_digit":
		slices.Sort(v)
		slices.Sort(w)
	case "arith.word.multi_step":
		if g4DemandCratesFishRe.MatchString(a) && g4DemandCratesFishRe.MatchString(b) && len(v) == 3 && len(w) == 3 {
			// Changing how many fish arrive on each boat need not change
			// the division the child has to interpret.
			return v[0]+v[1] != w[0]+w[1] || v[2] != w[2]
		}
	}
	return !slices.Equal(v, w)
}

func (e *Engine) g4MissSkills(a storage.AttemptEntry, focus string, demand []string, served bool) []string {
	if a.Correct || a.Question == "" {
		return nil
	}
	if !served {
		if anchor, ok := e.studyAnchorFor(a.StudentID, a.ConceptID, a.Question); ok && a.Source == "practice" {
			focus, demand, served = anchor.PracticeFocus, anchor.SkillDemand, anchor.HasSkillDemand
		}
		if !served {
			demand = Grade4QuestionSkillDemand(e.dag, a.ConceptID, 0, a.Question, focus)
		}
	}
	return Grade4ImplicatedPrereqsForMiss(e.dag, a.ConceptID, 0, a.Question, a.Answer, a.Expected, focus, demand)
}

// The assessment keeps its own halt and scoring rules. A reason to
// revisit a foundation needs agreement on two different attempts from
// the same route. Never infer a missing skill from a lone response.
func (e *Engine) grade4MatchedRecovery(cur, prev storage.AttemptEntry, ga gradedAttempt) []string {
	if prev.Correct || cur.Correct || prev.ConceptID != cur.ConceptID || !g4DistinctRecoveryItems(cur.ConceptID, cur.Question, prev.Question) {
		return nil
	}
	first := e.g4MissSkills(prev, "", nil, false)
	if len(first) == 0 {
		return nil
	}
	second := e.g4MissSkills(cur, ga.practiceFocus, ga.skillDemand, ga.hasSkillDemand)
	for _, id := range first {
		if slices.Contains(second, id) {
			return []string{id}
		}
	}
	return nil
}

// A correct practice answer on an immediate prerequisite is a fresh
// start. Use row IDs because a repair and the return can share a timestamp.
// Read only the relevant tail of each prerequisite, including when several
// later quiz or review answers would otherwise hide the repair.
func (e *Engine) grade4LastDirectRepair(studentID, conceptID string, after, before int64) (int64, error) {
	var repair int64
	for _, p := range e.dag.PrereqsOf(conceptID) {
		for limit := 8; ; limit *= 2 {
			rows, err := e.repo.GetRecentAttemptsForConcept(studentID, p.ID, limit)
			if err != nil {
				return 0, err
			}
			for i := len(rows) - 1; i >= 0; i-- {
				r := rows[i]
				if r.ID > max(after, repair) && (before == 0 || r.ID < before) &&
					r.Correct && (r.Source == "" || r.Source == "practice") {
					repair = r.ID
				}
			}
			if len(rows) < limit || rows[0].ID <= max(after, repair) {
				break
			}
		}
	}
	return repair, nil
}

// Use the same durable history on both sides of a restart. Only prior
// practice on this topic determines the practice pause. Review and quiz
// attempts must never supply a missing lesson attempt or vice versa.
func (e *Engine) grade4Recovery(cur storage.AttemptEntry, ga gradedAttempt, misses int, recordedID int64) (int, []string, bool) {
	if !e.grade4 || e.dag == nil || e.repo == nil || !concepts.IsGrade4Approved(cur.ConceptID) {
		return misses, nil, false
	}
	if cur.Source != "practice" && misses < 2 {
		return misses, nil, true
	}
	limit := 12
	var prev storage.AttemptEntry
	prior := 0
	for {
		rows, err := e.repo.GetRecentAttemptsForConcept(cur.StudentID, cur.ConceptID, limit)
		if err != nil {
			return misses, nil, true
		}
		prior = 0
		stop := false
		var repair int64
		for i := len(rows) - 1; i >= 0; i-- {
			r := rows[i]
			if recordedID != 0 && r.ID >= recordedID {
				continue
			}
			if r.Source != cur.Source && !(r.Source == "" && cur.Source == "practice") {
				continue
			}
			if r.Correct {
				stop = true
				break
			}
			if prior == 0 {
				prev = r
				repair, err = e.grade4LastDirectRepair(cur.StudentID, cur.ConceptID, rows[0].ID, recordedID)
				if err != nil {
					return misses, nil, true
				}
			}
			if repair != 0 && r.ID <= repair {
				stop = true
				break
			}
			prior++
			if cur.Source != "practice" {
				stop = true
				break
			}
		}
		if stop || len(rows) < limit {
			break
		}
		// An even-sized truncated window must not permanently turn every
		// later miss into the first one. Read farther only on long runs.
		limit *= 2
	}
	if cur.Source == "practice" {
		misses = 1 + prior%2
	}
	if misses < 2 || prior == 0 {
		return misses, nil, true
	}
	return misses, e.grade4MatchedRecovery(cur, prev, ga), true
}

// A provisional skill should not acquire a weak score from an ambiguous
// attempt just because it happens to be an ancestor. Preserve the original
// progress-only fallback for learners without any actual question evidence.
func (e *Engine) grade4ImplicatedPrereqsFromHistory(studentID, conceptID string) (map[string]bool, bool) {
	if !e.grade4 || e.dag == nil || e.repo == nil || !concepts.IsGrade4Approved(conceptID) {
		return nil, false
	}
	rows, err := e.repo.GetRecentAttemptsForConcept(studentID, conceptID, 8)
	if err != nil {
		return nil, true
	}
	var last storage.AttemptEntry
	for i := len(rows) - 1; i >= 0; i-- {
		a := rows[i]
		if a.Source == "diagnostic" || a.Question == "" {
			continue
		}
		if last.Question == "" {
			if a.Correct {
				return nil, true
			}
			last = a
			continue
		}
		if a.Source != last.Source {
			continue
		}
		repair, err := e.grade4LastDirectRepair(studentID, conceptID, a.ID, 0)
		if err != nil || repair != 0 {
			return nil, true
		}
		allowed := make(map[string]bool)
		for _, id := range e.grade4MatchedRecovery(last, a, gradedAttempt{}) {
			allowed[id] = true
		}
		return allowed, true
	}
	return nil, last.Question != ""
}
