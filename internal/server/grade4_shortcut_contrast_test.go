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

// Independent arithmetic oracles below never call production contrast helpers.
var (
	indepFracRe = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	indepDecRe  = regexp.MustCompile(`\b(\d+)\.(\d+)\b`)
	indepIntRe  = regexp.MustCompile(`\b(\d+)\b`)
	indepOrdRe  = regexp.MustCompile(`Evaluate:\s*\d+\s*[+-]\s*\d+\s*x\s*\d+`)
)

// indepClassifyFracCompare classifies a fraction comparison prompt using exact
// integer cross-products. Returns ("agrees"|"reversal"|"unequal_eq"|"equal_num", sign).
func indepClassifyFracCompare(q string) (string, string, bool) {
	m := indepFracRe.FindAllStringSubmatch(generator.QuestionStem(q), 2)
	if len(m) < 2 {
		return "", "", false
	}
	n1, _ := strconv.Atoi(m[0][1])
	d1, _ := strconv.Atoi(m[0][2])
	n2, _ := strconv.Atoi(m[1][1])
	d2, _ := strconv.Atoi(m[1][2])
	if d1 <= 0 || d2 <= 0 {
		return "", "", false
	}
	lhs, rhs := n1*d2, n2*d1
	sign := "="
	if lhs > rhs {
		sign = ">"
	} else if lhs < rhs {
		sign = "<"
	}
	if n1 == n2 {
		return "equal_num", sign, true
	}
	if lhs == rhs {
		return "unequal_eq", sign, true
	}
	ruleSign := "<"
	if n1 > n2 {
		ruleSign = ">"
	}
	if ruleSign == sign {
		return "agrees", sign, true
	}
	return "reversal", sign, true
}

func indepFracPairKey(q string) string {
	m := indepFracRe.FindAllStringSubmatch(generator.QuestionStem(q), 2)
	if len(m) < 2 {
		return ""
	}
	a := m[0][1] + "/" + m[0][2]
	b := m[1][1] + "/" + m[1][2]
	if a > b {
		a, b = b, a
	}
	return a + "|" + b
}

func indepFracPairQualifies(q0, q1 string) bool {
	c0, _, ok0 := indepClassifyFracCompare(q0)
	c1, _, ok1 := indepClassifyFracCompare(q1)
	if !ok0 || !ok1 {
		return false
	}
	isContra := func(c string) bool { return c == "reversal" || c == "unequal_eq" }
	return isContra(c0) || isContra(c1)
}

func indepClassifyDecCompare(q string) (string, string, bool) {
	stem := generator.QuestionStem(q)
	if nl := strings.IndexByte(stem, '\n'); nl >= 0 {
		stem = stem[:nl]
	}
	m := indepDecRe.FindAllStringSubmatch(stem, 2)
	if len(m) < 2 {
		return "", "", false
	}
	parse := func(w, f string) (int, int) {
		wv, _ := strconv.Atoi(w)
		fv, _ := strconv.Atoi(f)
		if len(f) == 1 {
			fv *= 10
		}
		return len(f), wv*100 + fv
	}
	l1, v1 := parse(m[0][1], m[0][2])
	l2, v2 := parse(m[1][1], m[1][2])
	sign := "="
	if v1 > v2 {
		sign = ">"
	} else if v1 < v2 {
		sign = "<"
	}
	if l1 == l2 {
		return "same_len", sign, true
	}
	if v1 == v2 {
		return "trailing_eq", sign, true
	}
	if (l1 < l2 && v1 > v2) || (l1 > l2 && v1 < v2) {
		return "shorter_larger", sign, true
	}
	return "longer_larger", sign, true
}

func indepDecPairDefeatsBothLengthRules(q0, q1 string) bool {
	c0, _, ok0 := indepClassifyDecCompare(q0)
	c1, _, ok1 := indepClassifyDecCompare(q1)
	if !ok0 || !ok1 {
		return false
	}
	if c0 == "trailing_eq" || c1 == "trailing_eq" {
		return true
	}
	// Longer-is-larger fails when at least one item is shorter_larger;
	// shorter-is-larger fails when at least one item is longer_larger or same_len.
	defeatsLonger := c0 == "shorter_larger" || c1 == "shorter_larger"
	defeatsShorter := c0 == "longer_larger" || c1 == "longer_larger" || c0 == "same_len" || c1 == "same_len"
	return defeatsLonger && defeatsShorter
}

func TestGrade4ShortcutSequenceContrastsSentinel(t *testing.T) {
	t.Run("frac-compare-oracle-and-batches", checkFracCompareSequenceSentinel)
	t.Run("frac-compare-reload-and-miss", checkFracCompareReloadAndMissSentinel)
	t.Run("sibling-sequence-contrasts", checkSiblingShortcutContrastsSentinel)
	t.Run("direct-placement-shortcut-contrast", checkDirectPlacementShortcutContrast)
	t.Run("flag-off-parity", checkShortcutContrastFlagOffParity)
}

func checkFracCompareSequenceSentinel(t *testing.T) {
	// Fail-first negative controls: independent oracle must reject the exact
	// reproduced shortcut escapes and equal-numerator-only pairs.
	if indepFracPairQualifies(`Compare: \(\frac{5}{8} \_\_ \frac{3}{5}\)`, `Compare: \(\frac{1}{2} \_\_ \frac{2}{3}\)`) {
		t.Fatal("independent oracle failed to reject reproduced Edge seed 72719 pair")
	}
	if indepFracPairQualifies(`Compare: \(\frac{1}{3} \_\_ \frac{3}{4}\)`, `Compare: \(\frac{4}{6} \_\_ \frac{1}{3}\)`) {
		t.Fatal("independent oracle failed to reject all-favorable pair")
	}
	if indepFracPairQualifies(`Compare: \(\frac{3}{4} \_\_ \frac{3}{8}\)`, `Compare: \(\frac{1}{2} \_\_ \frac{2}{3}\)`) {
		t.Fatal("independent oracle treated equal-numerator pair as direct contradiction")
	}
	if !indepFracPairQualifies(`Compare: \(\frac{5}{8} \_\_ \frac{3}{5}\)`, `Compare: \(\frac{3}{5} \_\_ \frac{4}{8}\)`) {
		t.Fatal("independent oracle rejected valid strict-reversal contrast")
	}
	if !indepFracPairQualifies(`Compare: \(\frac{5}{8} \_\_ \frac{3}{5}\)`, `Compare: \(\frac{4}{8} \_\_ \frac{3}{5}\)`) {
		t.Fatal("independent oracle rejected valid reversed-direction contrast")
	}
	if !indepFracPairQualifies(`Compare: \(\frac{1}{2} \_\_ \frac{2}{3}\)`, `Compare: \(\frac{2}{5} \_\_ \frac{4}{10}\)`) {
		t.Fatal("independent oracle rejected valid unequal-numerator equality contrast")
	}

	h, _ := durableFixture(t, true)
	who := decisionLearner(t, h, "frac.ops.compare")
	for _, diff := range []string{"0.4", "0.7"} {
		item0Agree, item0Contra := 0, 0
		item1AgreeWhen0Contra := 0
		agreeSameSign, agreeDiffSign := 0, 0
		contraSigns := map[string]int{}
		for i := 0; i < 80; i++ {
			seed := 41000 + i*37
			path := fmt.Sprintf("/api/lessons/frac.ops.compare/practice?count=2&kp_ordinal=1&difficulty=%s&seed=%d", diff, seed)
			qs := decisionPractice(t, h, who, path)
			if len(qs) < 2 {
				t.Fatalf("diff=%s seed=%d returned %d questions", diff, seed, len(qs))
			}
			c0, s0, ok0 := indepClassifyFracCompare(qs[0])
			c1, s1, ok1 := indepClassifyFracCompare(qs[1])
			if !ok0 || !ok1 {
				t.Fatalf("unparsed frac.ops.compare pair: %q | %q", qs[0], qs[1])
			}
			if !indepFracPairQualifies(qs[0], qs[1]) {
				t.Fatalf("diff=%s seed=%d escaped bigger-numerator shortcut: %q (%s) + %q (%s)", diff, seed, qs[0], c0, qs[1], c1)
			}
			if c0 == "agrees" {
				item0Agree++
				if s0 == s1 {
					agreeSameSign++
				} else {
					agreeDiffSign++
				}
			}
			if c0 == "reversal" || c0 == "unequal_eq" {
				item0Contra++
				if c1 == "agrees" {
					item1AgreeWhen0Contra++
				}
			}
			if c1 == "reversal" || c1 == "unequal_eq" {
				contraSigns[s1]++
			} else if c0 == "reversal" || c0 == "unequal_eq" {
				contraSigns[s0]++
			}
		}
		if item0Agree == 0 || item0Contra == 0 {
			t.Fatalf("diff=%s item 0 lost variation: agree=%d contra=%d", diff, item0Agree, item0Contra)
		}
		if item1AgreeWhen0Contra == 0 {
			t.Fatalf("diff=%s item 1 became predictable counter-shortcut when item 0 already contradicted", diff)
		}
		if agreeSameSign == 0 || agreeDiffSign == 0 {
			t.Fatalf("diff=%s agreeing item 0 showed sign-alternation bias: same=%d diff=%d", diff, agreeSameSign, agreeDiffSign)
		}
		if contraSigns["<"] == 0 || contraSigns[">"] == 0 || contraSigns["="] == 0 {
			t.Fatalf("diff=%s direct contradictions lacked <, > and = variety: %v", diff, contraSigns)
		}
	}
}

func checkFracCompareReloadAndMissSentinel(t *testing.T) {
	h, reboot := durableFixture(t, true)
	const topic = "frac.ops.compare"
	recordPractice := func(who restartIdentity, q, expected string, correct bool) {
		t.Helper()
		sess, err := h.db.CreateSession(who.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{
			SessionID: sess.ID, StudentID: who.ID, ConceptID: topic, Source: "practice",
			Question: q, Answer: expected, Expected: expected, Correct: correct,
			Timestamp: time.Now().Add(-time.Second),
		}); err != nil {
			t.Fatal(err)
		}
	}

	// 1. After an agreeing or equal-numerator first item, shortcut_contrast must
	// serve a direct contradiction across reload, spanning <, > and =.
	for _, first := range []struct {
		name, q, exp string
	}{
		{"agrees", `Compare: \(\frac{5}{8} \_\_ \frac{3}{5}\) (enter <, = or >)`, ">"},
		{"equal-num", `Compare: \(\frac{3}{4} \_\_ \frac{3}{8}\) (enter <, = or >)`, ">"},
	} {
		who := decisionLearner(t, h, topic)
		recordPractice(who, first.q, first.exp, true)
		h = reboot()
		signs := map[string]int{}
		for i := 0; i < 30; i++ {
			path := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=shortcut_contrast&seed=%d&exclude=%s",
				topic, 51000+i*19, url.QueryEscape(first.q))
			qs := decisionPractice(t, h, who, path)
			c, s, ok := indepClassifyFracCompare(qs[0])
			if !ok || (c != "reversal" && c != "unequal_eq") {
				t.Fatalf("after %s, shortcut_contrast served non-contradiction %q (%s)", first.name, qs[0], c)
			}
			signs[s]++
		}
		if signs["<"] == 0 || signs[">"] == 0 {
			t.Fatalf("after %s, shortcut_contrast lacked both strict reversal directions: %v", first.name, signs)
		}
	}

	// 2. After an already-contradicting first item, shortcut_contrast leaves item 2
	// varied (both agreeing and contradicting pairs appear, avoiding counter-shortcuts).
	whoFree := decisionLearner(t, h, topic)
	contraQ := `Compare: \(\frac{3}{5} \_\_ \frac{4}{8}\) (enter <, = or >)`
	recordPractice(whoFree, contraQ, ">", true)
	seenAgree := 0
	for i := 0; i < 24; i++ {
		path := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=shortcut_contrast&seed=%d&exclude=%s",
			topic, 52000+i*23, url.QueryEscape(contraQ))
		qs := decisionPractice(t, h, whoFree, path)
		c, _, ok := indepClassifyFracCompare(qs[0])
		if !ok {
			t.Fatalf("unparsed follow-up %q", qs[0])
		}
		if c == "agrees" {
			seenAgree++
		}
	}
	if seenAgree == 0 {
		t.Fatal("shortcut_contrast constrained item 2 even after item 1 already contradicted")
	}

	// 3. After missing a direct contradiction, focus=frac_compare_contrast serves only
	// fresh direct contradictions and excludes the missed pair in either order.
	whoMiss := decisionLearner(t, h, topic)
	for i := 0; i < 20; i++ {
		path := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=frac_compare_contrast&seed=%d&exclude=%s",
			topic, 53000+i*29, url.QueryEscape(contraQ))
		qs := decisionPractice(t, h, whoMiss, path)
		c, _, ok := indepClassifyFracCompare(qs[0])
		if !ok || (c != "reversal" && c != "unequal_eq") {
			t.Fatalf("frac_compare_contrast retry served non-contradiction %q (%s)", qs[0], c)
		}
		if indepFracPairKey(qs[0]) == indepFracPairKey(contraQ) {
			t.Fatalf("frac_compare_contrast repeated excluded pair in same or swapped order: %q", qs[0])
		}
	}

	// 4. Cross-KP guard: a KP 2 compare_reason attempt must not trigger KP 1 contrast,
	// and non-contradicting KP 1 prompts must still resolve to KP 1 in g4AssessmentRoleAndKP.
	whoKP2 := decisionLearner(t, h, topic)
	recordPractice(whoKP2, `On the same whole, which statement gives a valid reason comparing \(\frac{3}{4}\) and \(\frac{5}{8}\)?`, "A", true)
	if got := h.app.shortcutPracticeFollowUp(whoKP2.ID, topic, 1); got != "" {
		t.Fatalf("KP 2 compare_reason leaked into KP 1 shortcut follow-up: %q", got)
	}
	agreeQ := `Compare: \(\frac{5}{8} \_\_ \frac{3}{5}\) (enter <, = or >)`
	if r, kp := g4AssessmentRoleAndKP(topic, agreeQ, ">"); r != "" || kp != 1 {
		t.Fatalf("non-contradiction KP 1 prompt mapped to (%q, %d), want (\"\", 1)", r, kp)
	}
	if r, kp := g4AssessmentRoleAndKP("frac.ops.benchmark", `Compare \(\frac{3}{4}\) to \(\frac{1}{2}\).`, "Greater than 1/2 (>)"); r != "" || kp != 1 {
		t.Fatalf("non-contradiction benchmark KP 1 prompt mapped to (%q, %d), want (\"\", 1)", r, kp)
	}

	// 5. Existing same_numerator focus remains intact for equal-numerator misses.
	qsSame := decisionPractice(t, h, whoMiss, "/api/lessons/frac.ops.compare/practice?count=2&kp_ordinal=1&difficulty=0.4&focus=same_numerator&seed=54001")
	for _, q := range qsSame {
		c, _, ok := indepClassifyFracCompare(q)
		if !ok || c != "equal_num" {
			t.Fatalf("same_numerator focus broken: got %q (%s)", q, c)
		}
	}
}

func checkDecCompareSequenceSentinel(t *testing.T, h *restartHost) {
	t.Helper()
	// Fail-first controls: independent decimal oracle rejects both length-rule escapes
	// (including reproduced 0.6 > 0.56 + 0.41 < 0.5) and accepts trailing ties and
	// opposite-length winners.
	if indepDecPairDefeatsBothLengthRules("Compare 0.6 and 0.56.", "Compare 0.41 and 0.5.") {
		t.Fatal("independent decimal oracle failed to reject reproduced shorter-wins pair 0.6>0.56 + 0.41<0.5")
	}
	if indepDecPairDefeatsBothLengthRules("Compare 0.77 and 0.7.", "Compare 0.8 and 0.84.") {
		t.Fatal("independent decimal oracle failed to reject longer-wins pair 0.77>0.7 + 0.8<0.84")
	}
	if !indepDecPairDefeatsBothLengthRules("Compare 0.6 and 0.56.", "Compare 0.5 and 0.50.") {
		t.Fatal("independent decimal oracle rejected valid trailing-zero tie contrast")
	}
	if !indepDecPairDefeatsBothLengthRules("Compare 0.6 and 0.56.", "Compare 0.8 and 0.84.") {
		t.Fatal("independent decimal oracle rejected valid opposite-length winners contrast")
	}
	whoDec := decisionLearner(t, h, "arith.dec.compare")
	for _, kp := range []int{1, 2, 3} {
		decSigns := map[string]int{}
		sameSign, diffSign := 0, 0
		for i := 0; i < 80; i++ {
			path := fmt.Sprintf("/api/lessons/arith.dec.compare/practice?count=2&kp_ordinal=%d&difficulty=0.4&seed=%d", kp, 61000+i*31)
			qs := decisionPractice(t, h, whoDec, path)
			c0, s0, ok0 := indepClassifyDecCompare(qs[0])
			c1, s1, ok1 := indepClassifyDecCompare(qs[1])
			if !ok0 || !ok1 {
				t.Fatalf("dec.compare KP %d unparsed: %q | %q", kp, qs[0], qs[1])
			}
			if !indepDecPairDefeatsBothLengthRules(qs[0], qs[1]) {
				t.Fatalf("dec.compare KP %d seed %d escaped a strict length rule: %q (%s) + %q (%s)", kp, 61000+i*31, qs[0], c0, qs[1], c1)
			}
			decSigns[s1]++
			if c0 == "shorter_larger" || c0 == "longer_larger" {
				if s0 == s1 {
					sameSign++
				} else {
					diffSign++
				}
			}
		}
		if decSigns["<"] == 0 || decSigns[">"] == 0 || decSigns["="] == 0 {
			t.Fatalf("dec.compare KP %d item 1 lacked <, > and = variety: %v", kp, decSigns)
		}
		if sameSign == 0 || diffSign == 0 {
			t.Fatalf("dec.compare KP %d showed fixed-sign bias: same=%d diff=%d", kp, sameSign, diffSign)
		}
	}
	whoDecShort := decisionLearner(t, h, "arith.dec.compare")
	sessDS, err := h.db.CreateSession(whoDecShort.ID)
	if err != nil {
		t.Fatal(err)
	}
	shortQ := "Compare 0.6 and 0.56. Choose >, < or =."
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessDS.ID, StudentID: whoDecShort.ID, ConceptID: "arith.dec.compare", Source: "practice",
		Question: shortQ, Answer: "greater than (>)", Expected: "greater than (>)", Correct: true,
		Timestamp: time.Now().Add(-time.Second),
	}); err != nil {
		t.Fatal(err)
	}
	shortFollowSigns := map[string]int{}
	for i := 0; i < 24; i++ {
		qs := decisionPractice(t, h, whoDecShort, fmt.Sprintf("/api/lessons/arith.dec.compare/practice?count=1&kp_ordinal=1&difficulty=0.4&focus=shortcut_contrast&seed=%d&exclude=%s", 66000+i*17, url.QueryEscape(shortQ)))
		c, s, ok := indepClassifyDecCompare(qs[0])
		if !ok || (c != "longer_larger" && c != "trailing_eq") {
			t.Fatalf("after shorter_larger, shortcut_contrast served %q (%s)", qs[0], c)
		}
		shortFollowSigns[s]++
	}
	if shortFollowSigns["<"] == 0 || shortFollowSigns[">"] == 0 {
		t.Fatalf("after shorter_larger, shortcut_contrast lacked < and > variety: %v", shortFollowSigns)
	}
}

func checkSiblingShortcutContrastsSentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	checkDecCompareSequenceSentinel(t, h)

	// 2. frac.ops.benchmark KP 1: 0% "numerator > 1 means > 1/2" escape.
	whoBench := decisionLearner(t, h, "frac.ops.benchmark")
	for i := 0; i < 40; i++ {
		path := fmt.Sprintf("/api/lessons/frac.ops.benchmark/practice?count=2&kp_ordinal=1&difficulty=0.4&seed=%d", 62000+i*31)
		qs := decisionPractice(t, h, whoBench, path)
		isBenchC := func(q string) bool {
			m := indepFracRe.FindStringSubmatch(generator.QuestionStem(q))
			if m == nil {
				return false
			}
			n, _ := strconv.Atoi(m[1])
			d, _ := strconv.Atoi(m[2])
			return n >= 2 && 2*n <= d
		}
		if !isBenchC(qs[0]) && !isBenchC(qs[1]) {
			t.Fatalf("frac.ops.benchmark escaped num>1 shortcut: %q + %q", qs[0], qs[1])
		}
	}

	// 3. arith.div.interpret_remainder KP 2: every opening pair contrasts exact_fit and extra_group.
	whoRem := decisionLearner(t, h, "arith.div.interpret_remainder")
	for _, diff := range []string{"0.4", "0.7"} {
		for i := 0; i < 40; i++ {
			path := fmt.Sprintf("/api/lessons/arith.div.interpret_remainder/practice?count=2&kp_ordinal=2&difficulty=%s&seed=%d", diff, 63000+i*31)
			qs := decisionPractice(t, h, whoRem, path)
			remZero := func(q string) bool {
				ns := indepIntRe.FindAllString(generator.QuestionStem(q), 2)
				if len(ns) < 2 {
					return false
				}
				tot, _ := strconv.Atoi(ns[0])
				per, _ := strconv.Atoi(ns[1])
				return per > 0 && tot%per == 0
			}
			if remZero(qs[0]) == remZero(qs[1]) {
				t.Fatalf("interpret_remainder KP 2 diff=%s failed exact_fit vs extra_group contrast: %q + %q", diff, qs[0], qs[1])
			}
		}
	}

	// 4. arith.order_ops.basic KP 1: every opening pair includes a right-hand multiplication precedence item.
	whoOrd := decisionLearner(t, h, "arith.order_ops.basic")
	for i := 0; i < 40; i++ {
		path := fmt.Sprintf("/api/lessons/arith.order_ops.basic/practice?count=2&kp_ordinal=1&difficulty=0.4&seed=%d", 64000+i*31)
		qs := decisionPractice(t, h, whoOrd, path)
		if !indepOrdRe.MatchString(generator.QuestionStem(qs[0])) && !indepOrdRe.MatchString(generator.QuestionStem(qs[1])) {
			t.Fatalf("order_ops.basic KP 1 escaped left-to-right rule: %q + %q", qs[0], qs[1])
		}
	}

	// 5. arith.factor.even_odd KP 1: every opening pair includes opposite tens/ones parity with balanced Even/Odd.
	whoEO := decisionLearner(t, h, "arith.factor.even_odd")
	oppEven, oppOdd := 0, 0
	for i := 0; i < 40; i++ {
		path := fmt.Sprintf("/api/lessons/arith.factor.even_odd/practice?count=2&kp_ordinal=1&difficulty=0.4&seed=%d", 65000+i*31)
		qs := decisionPractice(t, h, whoEO, path)
		checkOpp := func(q string) (bool, bool) {
			m := indepIntRe.FindStringSubmatch(generator.QuestionStem(q))
			if m == nil {
				return false, false
			}
			n, _ := strconv.Atoi(m[1])
			return n >= 10 && n <= 99 && (n/10)%2 != n%2, n%2 == 0
		}
		o0, e0 := checkOpp(qs[0])
		o1, e1 := checkOpp(qs[1])
		if !o0 && !o1 {
			t.Fatalf("even_odd KP 1 escaped first-digit rule: %q + %q", qs[0], qs[1])
		}
		if o1 {
			if e1 {
				oppEven++
			} else {
				oppOdd++
			}
		} else if o0 {
			if e0 {
				oppEven++
			} else {
				oppOdd++
			}
		}
	}
	if oppEven == 0 || oppOdd == 0 {
		t.Fatalf("even_odd KP 1 opposite-parity items lost Even/Odd balance: even=%d odd=%d", oppEven, oppOdd)
	}
}

func checkDirectPlacementShortcutContrast(t *testing.T) {
	for _, cid := range []string{"frac.ops.compare", "arith.dec.compare"} {
		h, _ := durableFixture(t, true)
		for run := 0; run < 10; run++ {
			tok, uid := addFullGraphZeroXPGuest(t, h.app, h.mux)
			who := restartIdentity{uid, tok}
			startBody := fmt.Sprintf(`{"concept_ids":[%q]}`, cid)
			raw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic", startBody, 200)
			var resp struct {
				SessionID string `json:"session_id"`
				ConceptID string `json:"concept_id"`
				Question  string `json:"question"`
				WorkID    string `json:"work_id"`
				Done      bool   `json:"done"`
			}
			if err := json.Unmarshal([]byte(raw), &resp); err != nil {
				t.Fatal(err)
			}
			targetProbes := 0
			var targetQuestions []string
			for !resp.Done && targetProbes < 4 {
				if resp.ConceptID == cid {
					targetProbes++
					targetQuestions = append(targetQuestions, resp.Question)
				}
				sess := h.app.loadDiagnosticSession(resp.SessionID)
				if sess == nil || sess.LastProblem == nil {
					t.Fatalf("missing diagnostic problem on %s run %d", cid, run)
				}
				ansBody, _ := json.Marshal(map[string]any{
					"session_id": resp.SessionID,
					"concept_id": resp.ConceptID,
					"work_id":    resp.WorkID,
					"answer":     sess.LastProblem.Answer,
					"elapsed":    3.0,
				})
				nextRaw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/answer", string(ansBody), 200)
				var ansResp struct {
					Done      bool   `json:"done"`
					ConceptID string `json:"concept_id"`
					Question  string `json:"question"`
					WorkID    string `json:"work_id"`
				}
				if err := json.Unmarshal([]byte(nextRaw), &ansResp); err != nil {
					t.Fatal(err)
				}
				resp.Done = ansResp.Done
				resp.ConceptID = ansResp.ConceptID
				resp.Question = ansResp.Question
				resp.WorkID = ansResp.WorkID
				if targetProbes >= 2 && resp.ConceptID != cid {
					break
				}
			}
			if targetProbes == 0 {
				t.Fatalf("targeted diagnostic for %s never probed target", cid)
			}
			if cid == "frac.ops.compare" {
				hadContra := false
				for _, q := range targetQuestions {
					if c, _, ok := indepClassifyFracCompare(q); ok && (c == "reversal" || c == "unequal_eq") {
						hadContra = true
					}
				}
				if !hadContra {
					t.Fatalf("targeted diagnostic for %s run %d cleared with zero direct contradiction: %v", cid, run, targetQuestions)
				}
			} else if len(targetQuestions) == 1 {
				c, _, ok := indepClassifyDecCompare(targetQuestions[0])
				if !ok || (c != "shorter_larger" && c != "trailing_eq") {
					t.Fatalf("targeted diagnostic for %s run %d single probe failed direct contrast: %v", cid, run, targetQuestions)
				}
			} else if !indepDecPairDefeatsBothLengthRules(targetQuestions[0], targetQuestions[1]) {
				t.Fatalf("targeted diagnostic for %s run %d failed bidirectional decimal contrast: %v", cid, run, targetQuestions)
			}
		}
	}
}

func checkShortcutContrastFlagOffParity(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	h, _ := durableFixture(t, true)
	who := decisionLearner(t, h, "frac.ops.compare")
	h.app.grade4 = false
	h.app.eng.GetGeneratorRegistry().SetGrade4(false)
	// Flag-off endpoint must ignore Grade 4 shortcut_contrast and keep native
	// (enter > or <) format identically with or without the focus parameter.
	withFocus := familyRequest(t, h, who, http.MethodGet,
		"/api/lessons/frac.ops.compare/practice?count=2&kp_ordinal=1&difficulty=0.4&focus=shortcut_contrast&seed=72719", "", 200)
	withoutFocus := familyRequest(t, h, who, http.MethodGet,
		"/api/lessons/frac.ops.compare/practice?count=2&kp_ordinal=1&difficulty=0.4&seed=72719", "", 200)
	var b1, b2 struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal([]byte(withFocus), &b1); err != nil || len(b1.Questions) != 2 {
		t.Fatalf("flag-off practice with focus failed: %v %s", err, withFocus)
	}
	if err := json.Unmarshal([]byte(withoutFocus), &b2); err != nil || len(b2.Questions) != 2 {
		t.Fatalf("flag-off practice without focus failed: %v %s", err, withoutFocus)
	}
	for i := 0; i < 2; i++ {
		if b1.Questions[i].Question != b2.Questions[i].Question {
			t.Fatalf("flag-off shortcut_contrast changed output[%d]: %q vs %q", i, b1.Questions[i].Question, b2.Questions[i].Question)
		}
		if !strings.Contains(b1.Questions[i].Question, "(enter > or <)") {
			t.Fatalf("flag-off lost native prompt format: %q", b1.Questions[i].Question)
		}
	}
}
