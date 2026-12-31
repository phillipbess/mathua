package engine

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/grader"
)

var (
	g4LatexFracRe          = regexp.MustCompile(`\\(?:d|t)?frac\{(-?\d+)\}\{(-?\d+)\}`)
	g4PlainFracRe          = regexp.MustCompile(`^(-?\d+)\s*/\s*(\d+)$`)
	g4PlainFracGlobalRe    = regexp.MustCompile(`\b(\d+)\s*/\s*(\d+)\b`)
	g4ChoiceOptLineRe      = regexp.MustCompile(`(?m)^([A-D])\)\s*(.+)$`)
	g4MixedRe              = regexp.MustCompile(`^(-?\d+)\s+(\d+)\s*/\s*(\d+)$`)
	g4ChoiceBlockRe        = regexp.MustCompile(`\n\nA\)\s+`)
	g4DivRemainderRe       = regexp.MustCompile(`divided by (\d+)`)
	g4RectPerimRe          = regexp.MustCompile(`(\d+) meters long and (\d+) meters wide`)
	g4RectMissingPerimRe   = regexp.MustCompile(`perimeter of (\d+) meters and a length of (\d+) meters`)
	g4RectAreaMissingRe    = regexp.MustCompile(`an area of (\d+) square (?:feet|meters) and a length of (\d+) (?:feet|meters)`)
	g4SquareSideRe         = regexp.MustCompile(`side length of (\d+) (?:feet|meters)`)
	g4ProtractorRe         = regexp.MustCompile(`points to (\d+) degrees and the other ray points to (\d+) degrees`)
	g4ProtractorTagRe      = regexp.MustCompile(`\[protractor:(\d+),(\d+)\]`)
	g4SketchAngleRe        = regexp.MustCompile(`(?i)sketch an angle of (\d+) degrees`)
	g4AddPairRe            = regexp.MustCompile(`(\d+)\s*\+\s*(\d+)`)
	g4AddCommaPairRe       = regexp.MustCompile(`([\d,]+)\s*\+\s*([\d,]+)`)
	g4MultPairRe           = regexp.MustCompile(`([\d,]+)\s*(?:x|×|\\times)\s*([\d,]+)`)
	g4InterpNumsRe         = regexp.MustCompile(`(\d+)`)
	g4CommaNumsRe          = regexp.MustCompile(`\d+(?:,\d{3})*`)
	g4DigitsCommaRe        = regexp.MustCompile(`^\d+(?:,\d{3})*$`)
	g4ArithOpRe            = regexp.MustCompile(`[+\-\x{2212}*\x{00d7}\x{00b7}/\x{00f7}^()]`)
	g4AsciiMultExprRe      = regexp.MustCompile(`(?i)^\s*\d+(?:,\d{3})*\s*x\s*\d+(?:,\d{3})*\s*$`)
	g4MixedOpRe            = regexp.MustCompile(`[+\-\x{2212}*\x{00d7}\x{00b7}\x{00f7}^()]`)
	g4MixedAndRe           = regexp.MustCompile(`(?i)^(-?\d+)\s+and\s+(\d+)\s*/\s*(\d+)$`)
	g4MixedPairRe          = regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*([+\-])\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`)
	g4MixedSingleRe        = regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`)
	g4DivPairRe            = regexp.MustCompile(`([\d,]+)\s*(?:÷|\\div|/)\s*([\d,]+)`)
	g4DivByPairRe          = regexp.MustCompile(`(?i)divide\s+([\d,]+)\s+by\s+(\d+)`)
	g4QuotRemRe            = regexp.MustCompile(`(?i)^\s*([\d,]+)\s*r\s*(\d+)\s*$`)
	g4TimePairRe           = regexp.MustCompile(`(\d+):(\d{2})\s+(?:a\.m\.|p\.m\.).*?(\d+):(\d{2})\s+(?:a\.m\.|p\.m\.)`)
	g4MoneyPairRe          = regexp.MustCompile(`\\?\$(\d+)\.(\d{2}).*?\\?\$(\d+)\.00`)
	g4OrderAddRightRe      = regexp.MustCompile(`Evaluate:\s+(\d+)\s*\+\s*(\d+)\s*x\s*(\d+)`)
	g4OrderSubRightRe      = regexp.MustCompile(`Evaluate:\s+(\d+)\s*-\s*(\d+)\s*x\s*(\d+)`)
	g4OrderMulLeftRe       = regexp.MustCompile(`Evaluate:\s+(\d+)\s*x\s*(\d+)\s*\+\s*(\d+)`)
	g4OrderMulSubLeftRe    = regexp.MustCompile(`Evaluate:\s+(\d+)\s*x\s*(\d+)\s*-\s*(\d+)`)
	g4PlaceTensRe          = regexp.MustCompile(`In the number (\d+), what is the value of the digit (\d+)\?`)
	g4EstPairRe            = regexp.MustCompile(`estimate (\d+)\s*([+\-])\s*(\d+)`)
	g4SubPairRe            = regexp.MustCompile(`What is (\d+)\s*-\s*(\d+)\?`)
	g4SubSinglePairRe      = regexp.MustCompile(`(\d+)\s*(?:-|−)\s*(\d+)`)
	g4MakeTenJumpRe        = regexp.MustCompile(`add to (\d+) to reach the next ten`)
	g4FracNumLineRe        = regexp.MustCompile(`split into (\d+) equal jumps\. A point sits (\d+) jumps? to the (right of 0|left of 1)`)
	g4FracEquivMultRe      = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}.*?multiplying numerator and denominator by (\d+)`)
	g4FracEquivDenRe       = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}.*?denominator (\d+)`)
	g4FracEquivDenBeforeRe = regexp.MustCompile(`denominator (\d+).*?\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	g4FracComparePairRe    = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}.*?\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	g4SubZerosDirectRe     = regexp.MustCompile(`What is ([\d,]+)\s*(?:minus|-|−)\s*([\d,]+)\?`)
	g4SubZerosMissingRe    = regexp.MustCompile(`^([\d,]+) minus a number equals ([\d,]+)\.`)
	g4SubZerosWordRe       = regexp.MustCompile(`goal of ([\d,]+) dollars and has raised ([\d,]+) dollars`)
	g4RoundAnyRe           = regexp.MustCompile(`Round ([\d,]+) to the nearest ([\d,]+)\b`)
	g4OneDegAnglesRe       = regexp.MustCompile(`turns through (\d+) one-degree angles`)
	g4TableUnitRe          = regexp.MustCompile(`\?\s+([a-z]+)\b`)
	g4TableRowForwardRe    = regexp.MustCompile(`\|\s*(\d+)\s+[a-zA-Z]+\s*=\s*\?\s+[a-zA-Z]+`)
	g4TableRowReverseRe    = regexp.MustCompile(`\|\s*\?\s+[a-zA-Z]+\s*=\s*([\d,]+)\s+[a-zA-Z]+`)
	g4DecLineTenthsRe      = regexp.MustCompile(`from (\d+) to (\d+) is split into 10 equal tenths\. Which decimal sits at tick (\d+) past (\d+)`)
	g4DecLineHundRe        = regexp.MustCompile(`from (\d+)\.(\d) to (\d+)\.(\d) is split into 10 equal hundredths steps\. Which decimal sits (\d+) steps? past (\d+)\.(\d)`)
	g4PlaceDigitValRe      = regexp.MustCompile(`In the number ([\d,]+), what is the value of the digit (\d)\?`)
	g4PlaceNamedValRe      = regexp.MustCompile(`In the number ([\d,]+), what is the value of the digit in the ([a-z-]+) place\?`)
	g4PlaceRatioDigitRe    = regexp.MustCompile(`Compare the (?:two (\d)s|digit (\d)) in `)
	g4DecComparePairRe     = regexp.MustCompile(`Compare\s+(\d+\.\d+)\s+(?:and|___|\\_\\_)\s+(\d+\.\d+)`)
	g4StandaloneIntRe      = regexp.MustCompile(`\b(\d+)\b`)
	g4LShapeRe             = regexp.MustCompile(`(?i)top width(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:a\s+)?left height(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:a\s+)?bottom width(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:and\s+a\s+)?right height(?:\s+of|:)\s*(\d+)\s*feet`)
	g4ClockHourRe          = regexp.MustCompile(`\b(\d{1,2}):\d{2}\b`)
	g4DollarCentsRe        = regexp.MustCompile(`\\?\$(\d+)\.(\d{2})`)
)

func g4IsASCIIByteDigit(b byte) bool { return b >= '0' && b <= '9' }

// g4FmtInt formats an integer with thousands commas when abs(n) >= 1,000.
// It converts to string first so math.MinInt never overflows or recurses.
func g4FmtInt(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out strings.Builder
	if neg {
		out.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if rem < len(s) {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

// g4Recompose computes uq*b + ur for non-negative uq, ur and b > 0, returning
// ok=false if the product or sum would overflow signed int.
func g4Recompose(uq, b, ur int) (int, bool) {
	if uq < 0 || ur < 0 || b <= 0 {
		return 0, false
	}
	if uq > (math.MaxInt-ur)/b {
		return 0, false
	}
	return uq*b + ur, true
}

var g4GroupedCommaIntRe = regexp.MustCompile(`^[1-9]\d{0,2}(?:,\d{3})+$`)

// g4StripGroupedCommas removes valid thousands separators from a single whole-number
// answer (e.g. "42,308" -> "42308", "550,000" -> "550000") without altering lists
// or malformed comma placements.
func g4StripGroupedCommas(s string) string {
	trimmed := strings.TrimSpace(s)
	if g4GroupedCommaIntRe.MatchString(trimmed) {
		return strings.ReplaceAll(trimmed, ",", "")
	}
	return g4Strip4DigitThousands(s)
}

// g4Strip4DigitThousands removes commas inside 4-digit thousands literals
// (e.g. "4,000, 300, 5" -> "4000, 300, 5" and "1,042,4,603" -> "1042,4603")
// while leaving list commas after multi-digit numbers ("4000,300,5") intact.
func g4Strip4DigitThousands(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == ',' && i >= 1 && g4IsASCIIByteDigit(s[i-1]) &&
			(i == 1 || !g4IsASCIIByteDigit(s[i-2])) &&
			i+3 < len(s) && g4IsASCIIByteDigit(s[i+1]) && g4IsASCIIByteDigit(s[i+2]) && g4IsASCIIByteDigit(s[i+3]) &&
			(i+4 == len(s) || !g4IsASCIIByteDigit(s[i+4])) {
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// g4StripCompareWholeThousands strips thousands commas inside 4-, 5- and
// 6-digit numbers in an ordered list without merging adjacent list items.
func g4StripCompareWholeThousands(s, exp string) string {
	expCommas := strings.Count(exp, ",")
	if strings.Count(s, ",") <= expCommas && !strings.ContainsAny(s, ";<>") {
		return g4Strip4DigitThousands(s)
	}
	var b strings.Builder
	b.Grow(len(s))
	digitsInToken := 0
	for i := 0; i < len(s); i++ {
		if g4IsASCIIByteDigit(s[i]) {
			digitsInToken++
			b.WriteByte(s[i])
			continue
		}
		if s[i] == ',' && digitsInToken >= 1 && digitsInToken <= 3 &&
			i+3 < len(s) && g4IsASCIIByteDigit(s[i+1]) && g4IsASCIIByteDigit(s[i+2]) && g4IsASCIIByteDigit(s[i+3]) &&
			(i+4 == len(s) || !g4IsASCIIByteDigit(s[i+4])) {
			continue
		}
		digitsInToken = 0
		b.WriteByte(s[i])
	}
	return b.String()
}

func g4Round100(n int) int {
	return ((n + 50) / 100) * 100
}

// g4CleanMath strips paired outer math delimiters and normalizes MathLive
// \frac{a}{b} into a/b so form checks work identically for typed text and
// MathLive output without stripping an unpaired leading currency sign ("$5005").
func g4CleanMath(s string) string {
	s = strings.TrimSpace(s)
	for {
		switch {
		case len(s) >= 4 && strings.HasPrefix(s, "$$") && strings.HasSuffix(s, "$$"):
			s = strings.TrimSpace(s[2 : len(s)-2])
		case len(s) >= 2 && strings.HasPrefix(s, "$") && strings.HasSuffix(s, "$"):
			s = strings.TrimSpace(s[1 : len(s)-1])
		case len(s) >= 4 && strings.HasPrefix(s, `\(`) && strings.HasSuffix(s, `\)`):
			s = strings.TrimSpace(s[2 : len(s)-2])
		case len(s) >= 4 && strings.HasPrefix(s, `\[`) && strings.HasSuffix(s, `\]`):
			s = strings.TrimSpace(s[2 : len(s)-2])
		default:
			goto unwrapped
		}
	}
unwrapped:
	s = strings.ReplaceAll(s, `\ `, " ")
	s = strings.ReplaceAll(s, `\,`, " ")
	s = strings.ReplaceAll(s, `^{\circ}`, "°")
	s = strings.ReplaceAll(s, `^\circ`, "°")
	s = strings.ReplaceAll(s, `\circ`, "°")
	s = g4LatexFracRe.ReplaceAllString(s, " $1/$2 ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func g4ParseSimpleFraction(s string) (num, den int64, ok bool) {
	c := g4CleanMath(s)
	m := g4PlainFracRe.FindStringSubmatch(c)
	if m == nil {
		return 0, 0, false
	}
	n, err1 := strconv.ParseInt(m[1], 10, 64)
	d, err2 := strconv.ParseInt(m[2], 10, 64)
	if err1 != nil || err2 != nil || d <= 0 {
		return 0, 0, false
	}
	return n, d, true
}

func g4ParseRawMixedNumber(s string) (whole, num, den int64, ok bool) {
	c := g4CleanMath(s)
	if m := g4MixedAndRe.FindStringSubmatch(c); m != nil {
		c = m[1] + " " + m[2] + "/" + m[3]
	}
	m := g4MixedRe.FindStringSubmatch(c)
	if m == nil {
		return 0, 0, 0, false
	}
	w, err1 := strconv.ParseInt(m[1], 10, 64)
	n, err2 := strconv.ParseInt(m[2], 10, 64)
	d, err3 := strconv.ParseInt(m[3], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || w < 0 || n < 0 || d <= 0 {
		return 0, 0, 0, false
	}
	return w, n, d, true
}

func g4ParseMixedNumber(s string) (whole, num, den int64, ok bool) {
	w, n, d, ok := g4ParseRawMixedNumber(s)
	if !ok || w <= 0 || n <= 0 || n >= d {
		return 0, 0, 0, false
	}
	return w, n, d, true
}

func g4ParseRat(s string) (*big.Rat, bool) {
	c := g4CleanMath(s)
	if w, n, d, ok := g4ParseMixedNumber(c); ok {
		return g4MixedRat(w, n, d), true
	}
	if n, d, ok := g4ParseSimpleFraction(c); ok {
		return big.NewRat(n, d), true
	}
	r, ok := new(big.Rat).SetString(c)
	if !ok {
		return nil, false
	}
	return r, true
}

func g4IsComparisonToken(s string) bool {
	switch strings.TrimSpace(s) {
	case "<", ">", "=", "<=", ">=":
		return true
	}
	return false
}

// g4CleanComparison normalizes a standalone comparison symbol (including
// MathLive/LaTeX \lt, \gt, \le, \ge, \leq, \geq) only when the entire input is
// a single valid operator with no mixed symbols or trailing suffixes such as
// "><" or ">7".
func g4CleanComparison(s string) string {
	c := strings.TrimSpace(g4CleanMath(s))
	switch c {
	case "<", `\lt`, "&lt;":
		return "<"
	case ">", `\gt`, "&gt;":
		return ">"
	case "=":
		return "="
	case "<=", `\le`, `\leq`, "≤":
		return "<="
	case ">=", `\ge`, `\geq`, "≥":
		return ">="
	default:
		return ""
	}
}

func g4GradeExactComparison(expected, answer string) grader.Result {
	eVal := g4CleanComparison(expected)
	if eVal == "" {
		return grader.Result{Correct: false, Score: 0, Feedback: "Invalid comparison operator"}
	}
	aVal := g4CleanComparison(answer)
	if aVal == "" {
		return grader.Result{Correct: false, Score: 0, Feedback: "Invalid comparison operator"}
	}
	if eVal == aVal {
		return grader.Result{Correct: true, Score: 1}
	}
	return grader.Result{Correct: false, Score: 0, Feedback: "Incorrect comparison"}
}

// g4MixedRat computes w + n/d using arbitrary-precision big.Int so huge
// user-typed whole parts can never wrap mod 2^64 to match a small answer.
func g4MixedRat(w, n, d int64) *big.Rat {
	num := new(big.Int).Mul(big.NewInt(w), big.NewInt(d))
	num.Add(num, big.NewInt(n))
	return new(big.Rat).SetFrac(num, big.NewInt(d))
}

// g4ParseLinePlotCounts parses a line-plot frequency answer such as
// "1/4:3, 1 1/4:2, 1 3/4:1" (or "1/4: XXX | 1 1/4: XX") into a canonical
// rational-key -> positive count map so equivalent ticks (e.g. 2/4 and 1/2)
// and any tick order match honestly.
func g4ParseLinePlotCounts(raw string) (map[string]int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, false
	}
	sep := ","
	if strings.Contains(s, "|") {
		sep = "|"
	}
	parts := strings.Split(s, sep)
	out := make(map[string]int, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.Split(part, ":")
		if len(kv) != 2 {
			return nil, false
		}
		tickRat, ok := g4ParseRat(g4CleanMath(strings.TrimSpace(kv[0])))
		if !ok || tickRat.Sign() < 0 {
			return nil, false
		}
		valStr := strings.TrimSpace(kv[1])
		var cnt int
		if valStr != "" && strings.Trim(strings.ToUpper(valStr), "X ") == "" {
			cnt = strings.Count(strings.ToUpper(valStr), "X")
		} else {
			v, err := strconv.Atoi(valStr)
			if err != nil || v < 0 {
				return nil, false
			}
			cnt = v
		}
		if cnt == 0 {
			continue
		}
		key := tickRat.RatString()
		if _, dup := out[key]; dup {
			return nil, false
		}
		out[key] = cnt
	}
	return out, true
}

// IsGrade4WholeNumberConcept reports whether cid expects a single whole-number
// answer under Grade 4 mode (never a fraction or unevaluated expression).
func IsGrade4WholeNumberConcept(cid string) bool {
	switch cid {
	case "arith.order_ops.basic", "arith.add.single", "arith.add.double", "arith.add.carry",
		"arith.add.triple", "arith.add.four_digit", "arith.sub.single", "arith.sub.double",
		"arith.sub.borrow", "arith.sub.zeros", "arith.ops.making_ten", "arith.ops.near_doubles",
		"arith.ops.compensation", "arith.ops.doubling_halving", "arith.ops.fact_families",
		"arith.add.missing_addend", "arith.estimate.sum", "arith.time.elapsed",
		"arith.place.tens", "arith.place.hundreds", "arith.place.thousands",
		"arith.place.millions", "arith.round.hundreds", "arith.round.thousands",
		"arith.mult.concept", "arith.mult.2_5_10", "arith.mult.tables", "arith.mult.double",
		"arith.mult.triple", "arith.mult.area_model", "arith.mult.two_by_two",
		"arith.div.concept", "arith.div.basic", "arith.div.interpret_remainder",
		"arith.div.partial_quotients",
		"arith.factor.even_odd", "arith.factor.multiple", "arith.factor.prime",
		"arith.factor.composite", "arith.factor.divisibility",
		"arith.word.comparison", "arith.word.multi_step", "prealg.func.rule",
		"prealg.measure.convert", "frac.basics.parts", "geo.basic.angle_measure",
		"geo.quad.perimeter", "geo.quad.area", "geo.transform.symmetry":
		return true
	default:
		return false
	}
}

func isGrade4NoExprConcept(cid string) bool {
	return IsGrade4WholeNumberConcept(cid) ||
		cid == "arith.money.change" ||
		cid == "arith.div.remainder" ||
		cid == "arith.div.long"
}

// IsGrade4WholeNumberPrompt reports whether a specific Grade 4 prompt requires
// a single whole number, including single-number sections of mixed-format topics
// (arith.place.expanded KP 2/3, stat.data.line_plot count/scaled-bar prompts
// and arith.dec.intro KP 2 place-value count prompts).
func IsGrade4WholeNumberPrompt(cid, question string) bool {
	if g4ChoiceBlockRe.MatchString(question) {
		return false
	}
	if IsGrade4WholeNumberConcept(cid) {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(question))
	switch cid {
	case "arith.div.long":
		return strings.Contains(lower, "(enter a number)") && !strings.Contains(lower, "quotient and remainder")
	case "arith.div.remainder":
		return strings.Contains(lower, "remainder when")
	case "arith.place.expanded":
		return strings.Contains(lower, "single whole number") || strings.Contains(lower, "standard form using digits")
	case "stat.data.line_plot":
		return strings.HasPrefix(lower, "scaled bar graph (") || strings.Contains(lower, "how many ")
	case "arith.dec.intro":
		return strings.Contains(lower, "how many hundredths") || strings.Contains(lower, "how many tenths")
	default:
		return false
	}
}

// grade4GradeAnswer applies Grade 4 form-fidelity and choice-routing rules when
// e.grade4 is enabled. It returns (result, true) when it handled grading, or
// (zero, false) to fall through to Mathua's standard grader unchanged.
func (e *Engine) grade4GradeAnswer(conceptID, question, expectedAnswer, userAnswer string) (grader.Result, bool) {
	exp := strings.TrimSpace(expectedAnswer)
	ans := strings.TrimSpace(userAnswer)
	if ans == "" {
		return grader.Result{Correct: false, Score: 0, Feedback: "Answer must not be empty"}, true
	}

	// Inline A) B) C) D) options on Grade 4 conceptual/comparison items route
	// cleanly to choice or comparison grading rather than numeric parsing.
	if g4ChoiceBlockRe.MatchString(question) {
		if g4IsComparisonToken(exp) {
			return g4GradeExactComparison(exp, ans), true
		}
		if conceptID == "arith.dec.compare" || conceptID == "arith.compare.whole" {
			switch g4CleanComparison(ans) {
			case ">":
				ans = "greater than (>)"
			case "<":
				ans = "less than (<)"
			case "=":
				ans = "equal to (=)"
			}
		}
		if conceptID == "frac.ops.benchmark" {
			switch g4CleanComparison(ans) {
			case ">":
				ans = "Greater than 1/2 (>)"
			case "<":
				ans = "Less than 1/2 (<)"
			case "=":
				ans = "Equal to 1/2 (=)"
			}
		}
		if conceptID == "arith.money.change" && strings.HasPrefix(exp, `\$`) && strings.HasPrefix(ans, "$") {
			ans = `\` + ans
		}
		return e.gr.Grade(grader.GradingMultipleChoice, exp, ans), true
	}
	if g4IsComparisonToken(exp) {
		return g4GradeExactComparison(exp, ans), true
	}

	// Block unevaluated arithmetic expressions (defeats numericGrader's evalExpression
	// copier bypass where typing "5 + 3 * 4" or "68 - 25" verbatim earns credit).
	if isGrade4NoExprConcept(conceptID) {
		cleaned := g4CleanMath(ans)
		if conceptID == "geo.quad.area" {
			if strippedArea, ok := g4StripGeoUnit(conceptID, question, cleaned); ok {
				cleaned = strippedArea
			}
		} else if conceptID == "arith.place.thousands" {
			if strippedPlace, ok := g4StripPlaceUnit(conceptID, question, cleaned); ok {
				cleaned = strippedPlace
			}
		}
		opCheck := cleaned
		if strings.HasPrefix(opCheck, "+") && len(opCheck) > 1 && g4IsASCIIByteDigit(opCheck[1]) {
			opCheck = opCheck[1:]
		} else if conceptID == "arith.sub.single" || conceptID == "arith.sub.double" || conceptID == "arith.add.missing_addend" {
			if strings.HasPrefix(opCheck, "−") {
				rest := strings.TrimSpace(opCheck[len("−"):])
				if len(rest) > 0 && g4IsASCIIByteDigit(rest[0]) {
					opCheck = rest
				}
			} else if strings.HasPrefix(opCheck, "-") {
				rest := strings.TrimSpace(opCheck[1:])
				if len(rest) > 0 && g4IsASCIIByteDigit(rest[0]) {
					opCheck = rest
				}
			}
		}
		if g4ArithOpRe.MatchString(opCheck) || ((conceptID == "arith.mult.triple" || conceptID == "arith.mult.area_model" || conceptID == "arith.mult.two_by_two") && g4AsciiMultExprRe.MatchString(opCheck)) {
			fb := "Finish the calculation to write one single number."
			if conceptID == "frac.basics.parts" && strings.Contains(cleaned, "/") {
				fb = "Write just the single whole number asked for (not the whole fraction)."
			} else if conceptID == "arith.div.long" && strings.Contains(exp, " R ") {
				fb = "Finish the calculation to write the quotient and remainder using the letter R."
			}
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: fb,
			}, true
		}
	}

	switch conceptID {
	case "arith.div.long":
		if strings.Contains(exp, " R ") {
			cleaned := g4CleanMath(ans)
			expM := g4QuotRemRe.FindStringSubmatch(exp)
			if expM == nil {
				return grader.Result{}, false
			}
			expQ, _ := strconv.Atoi(strings.ReplaceAll(expM[1], ",", ""))
			expR, _ := strconv.Atoi(expM[2])
			var a, b int
			if m := g4DivByPairRe.FindStringSubmatch(question); m != nil {
				a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
				b, _ = strconv.Atoi(m[2])
			}
			if uM := g4QuotRemRe.FindStringSubmatch(cleaned); uM != nil {
				uq, errQ := strconv.Atoi(strings.ReplaceAll(uM[1], ",", ""))
				ur, errR := strconv.Atoi(uM[2])
				if errQ == nil && errR == nil {
					if uq == expQ && ur == expR {
						return grader.Result{Correct: true, Score: 1}, true
					}
					if sum, ok := g4Recompose(uq, b, ur); ok && ur >= b && sum == a {
						return grader.Result{
							Correct:  false,
							Score:    0,
							Feedback: fmt.Sprintf("The remainder %d is at least the divisor %d — another group of %d still fits!", ur, b, b),
						}, true
					}
					return grader.Result{Correct: false, Score: 0, Feedback: "Check the quotient and remainder."}, true
				}
			}
			if uInt, err := strconv.Atoi(strings.ReplaceAll(cleaned, ",", "")); err == nil {
				if uInt == expQ {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: "Include the remainder too: write the quotient, the letter R and the remainder.",
					}, true
				}
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "Write both the quotient and the remainder using the letter R.",
				}, true
			}
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Write the quotient, the letter R and the remainder.",
			}, true
		}
		return grader.Result{}, false

	case "frac.basics.equivalent":
		eNum, eDen, eOK := g4ParseSimpleFraction(exp)
		if !eOK {
			return grader.Result{}, false
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(ans)
		if uOK && uNum == eNum && uDen == eDen {
			return grader.Result{Correct: true, Score: 1}, true
		}
		if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(big.NewRat(eNum, eDen)) == 0 {
			feedback := "The value matches. Which factor turns the original denominator into the one you need? Multiply the top by that factor too."
			if strings.Contains(question, "smaller denominator") {
				feedback = "The value matches. Divide both the top and bottom by the same factor to reach the smaller denominator."
			} else if strings.Contains(question, "that has numerator") {
				feedback = "The value matches. Which factor turns the original numerator into the one you need? Multiply the bottom by that factor too."
			} else if strings.Contains(question, "multiplying numerator and denominator by") {
				feedback = "The value matches. Multiply both numerator and denominator by the factor in the question."
			}
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: feedback,
			}, true
		}
		if uInt, err := strconv.ParseInt(g4CleanMath(ans), 10, 64); err == nil {
			if strings.Contains(question, "that has numerator") && uInt == eDen {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: fmt.Sprintf("%d is the right denominator. Write the full fraction with numerator %d.", eDen, eNum),
				}, true
			}
			if !strings.Contains(question, "that has numerator") && uInt == eNum {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: fmt.Sprintf("%d is the right numerator. Write the full fraction with denominator %d.", eNum, eDen),
				}, true
			}
		}
		if strings.Contains(question, "smaller denominator") {
			return grader.Result{Correct: false, Score: 0, Feedback: "The denominator got smaller. Divide both the top and bottom by the same factor."}, true
		}
		if strings.Contains(question, "that has numerator") {
			return grader.Result{Correct: false, Score: 0, Feedback: "What changed on the top? Use the same factor on the bottom."}, true
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "What changed on the bottom? Use the same factor on the top."}, true

	case "frac.mixed.add", "frac.mixed.sub":
		cleaned := g4CleanMath(ans)
		if g4MixedOpRe.MatchString(cleaned) {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Finish the calculation to write one single mixed number, fraction or whole number.",
			}, true
		}
		expRat, expOK := g4ParseRat(exp)
		if !expOK {
			return grader.Result{}, false
		}
		// Check raw mixed form first so unregrouped ("3 7/5", "3 5/5") and zero-part ("4 0/5", "0 3/5") get exact form cues.
		if uw, un, ud, isRawMixed := g4ParseRawMixedNumber(cleaned); isRawMixed {
			uRat := g4MixedRat(uw, un, ud)
			if un == 0 {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: fmt.Sprintf("0/%d adds no fraction part — write just the whole number %d.", ud, uw),
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			if uw == 0 {
				if uRat.Cmp(expRat) == 0 && un < ud {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: fmt.Sprintf("With 0 wholes, write just the fraction %d/%d.", un, ud),
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			if un == ud {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: fmt.Sprintf("%d/%d makes 1 whole — combine %d + 1 to write %d.", un, ud, uw, uw+1),
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			if un > ud {
				if uRat.Cmp(expRat) == 0 {
					extraW := un / ud
					remN := un % ud
					if remN == 0 {
						return grader.Result{
							Correct:  false,
							Score:    0,
							Feedback: fmt.Sprintf("%d/%d makes %d wholes — combine them with %d to write %d.", un, ud, extraW, uw, uw+extraW),
						}, true
					}
					if extraW == 1 {
						return grader.Result{
							Correct:  false,
							Score:    0,
							Feedback: fmt.Sprintf("%d/%d is at least 1 whole — trade %d/%d for 1 whole and keep the leftover fraction part.", un, ud, ud, ud),
						}, true
					}
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: fmt.Sprintf("%d/%d is at least %d wholes — trade %d/%d for %d wholes and keep the leftover fraction part.", un, ud, extraW, extraW*ud, ud, extraW),
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			// Proper mixed number (uw > 0, 0 < un < ud): accepts simplified OR unsimplified equivalent!
			if uRat.Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
		}
		// Whole-number expected answer (e.g. "4" or "3").
		if expRat.IsInt() {
			if uInt, err := strconv.ParseInt(strings.ReplaceAll(cleaned, ",", ""), 10, 64); err == nil {
				if big.NewRat(uInt, 1).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: fmt.Sprintf("That equals %s, yet write it as the whole number %s.", expRat.Num().String(), expRat.Num().String()),
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
		}
		// Proper-fraction expected answer (0 < expRat < 1, e.g. 3 1/5 - 2 3/5 = 3/5).
		if expRat.Sign() > 0 && expRat.Cmp(big.NewRat(1, 1)) < 0 {
			if un, ud, isFrac := g4ParseSimpleFraction(cleaned); isFrac {
				if un > 0 && un < ud && big.NewRat(un, ud).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator."}, true
			}
			if strings.Contains(cleaned, ".") {
				if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: "Write your answer as a proper fraction, not a decimal.",
					}, true
				}
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
		}
		// Mixed-number expected answer (> 1, non-integer): reject equivalent improper fraction or decimal with warm form cue.
		if un, ud, isFrac := g4ParseSimpleFraction(cleaned); isFrac {
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
				extraW := un / ud
				wholeWord := "wholes"
				if extraW == 1 {
					wholeWord = "whole"
				}
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: fmt.Sprintf("%d/%d has the right value, now trade %d/%d for %d %s to write it as a mixed number.", un, ud, extraW*ud, ud, extraW, wholeWord),
				}, true
			}
		}
		if strings.Contains(cleaned, ".") {
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "Write your answer as a mixed number, not a decimal.",
				}, true
			}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true

	case "stat.data.line_plot":
		lowQ := strings.ToLower(question)
		if strings.HasPrefix(lowQ, "make a line plot (") {
			expCounts, expOK := g4ParseLinePlotCounts(exp)
			if !expOK {
				return grader.Result{}, false
			}
			userCounts, userOK := g4ParseLinePlotCounts(ans)
			if !userOK || len(userCounts) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "Place X-marks on the line plot for every measurement in the list.",
				}, true
			}
			if len(userCounts) == len(expCounts) {
				allMatch := true
				for k, v := range expCounts {
					if userCounts[k] != v {
						allMatch = false
						break
					}
				}
				if allMatch {
					return grader.Result{Correct: true, Score: 1}, true
				}
			}
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Check that each measurement in the list has one matching X-mark above its tick.",
			}, true
		}
		cleaned := g4CleanMath(ans)
		if g4MixedOpRe.MatchString(cleaned) {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Finish the calculation to write one single number, fraction or mixed number.",
			}, true
		}
		expRat, expOK := g4ParseRat(exp)
		if !expOK {
			return grader.Result{}, false
		}
		// Whole-number count questions ("How many ...") accept whole integers with optional matching count noun.
		if strings.Contains(lowQ, "how many ") && expRat.IsInt() {
			countCleaned, _ := g4StripLinePlotCountNoun(lowQ, cleaned)
			if uInt, err := strconv.ParseInt(countCleaned, 10, 64); err == nil && big.NewRat(uInt, 1).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			fb := "Count the matching X-marks and enter one whole number."
			if strings.HasPrefix(lowQ, "scaled bar graph (") {
				fb = "Check the bar graph scale and enter one whole number."
			}
			return grader.Result{Correct: false, Score: 0, Feedback: fb}, true
		}
		// Strip optional matching length unit suffix ("inches", "inch", "in", "in.", "feet", "foot", "ft", "ft.")
		// before decimal/rational parsing so "1 1/2 inches" and "3 ft." earn full credit.
		var unitSuffixes []string
		if strings.Contains(lowQ, "inches") || strings.Contains(lowQ, "inch") {
			unitSuffixes = []string{"inches.", "inches", "inch.", "inch", "in.", "in"}
		} else if strings.Contains(lowQ, "feet") || strings.Contains(lowQ, "foot") {
			unitSuffixes = []string{"feet.", "feet", "foot.", "foot", "ft.", "ft"}
		}
		if len(unitSuffixes) > 0 {
			lowCleaned := strings.ToLower(cleaned)
			for _, suf := range unitSuffixes {
				if strings.HasSuffix(lowCleaned, " "+suf) || strings.HasSuffix(lowCleaned, suf) {
					cand := strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
					if cand != "" {
						cleaned = cand
						break
					}
				}
			}
		}
		// Length questions accept any mathematically equivalent whole (when exact), simple
		// fraction (e.g. 11/2 or 22/4) or proper mixed number (e.g. 5 1/2 or 5 2/4),
		// while rejecting decimals and unregrouped mixed forms (e.g. 4 3/2 or 0 3/4).
		if strings.Contains(cleaned, ".") {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Write the length as a whole number, fraction or mixed number, not a decimal.",
			}, true
		}
		if uw, un, ud, isRawMixed := g4ParseRawMixedNumber(cleaned); isRawMixed {
			uRat := g4MixedRat(uw, un, ud)
			if uw == 0 || un == 0 || un >= ud {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: "Write the length cleanly as a whole number, simple fraction or proper mixed number.",
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
			}
			if uRat.Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and fraction parts."}, true
		}
		if uNum, uDen, isFrac := g4ParseSimpleFraction(cleaned); isFrac {
			if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the plotted values and fraction arithmetic."}, true
		}
		if uInt, err := strconv.ParseInt(cleaned, 10, 64); err == nil {
			if big.NewRat(uInt, 1).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Check the plotted values and fraction arithmetic."}, true

	case "frac.add.same", "frac.sub.same", "frac.mult.whole", "frac.basics.concept":
		cleaned := g4CleanMath(ans)
		if conceptID != "frac.basics.concept" {
			cleaned = g4StripFracUnit(question, cleaned)
		}
		opCheck := cleaned
		if strings.HasPrefix(opCheck, "−") {
			rest := strings.TrimSpace(opCheck[len("−"):])
			if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
				opCheck = rest
			}
		} else if len(opCheck) > 1 && (opCheck[0] == '-' || opCheck[0] == '+') {
			rest := strings.TrimSpace(opCheck[1:])
			if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
				opCheck = rest
			}
		}
		if g4MixedOpRe.MatchString(opCheck) {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Finish the calculation to write one single fraction, mixed number or whole number.",
			}, true
		}
		if strings.Contains(cleaned, ".") {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Write your answer as a fraction, mixed number or whole number, not a decimal.",
			}, true
		}
		expRat, expOK := g4ParseRat(exp)
		if !expOK {
			return grader.Result{}, false
		}
		if uw, un, ud, isRawMixed := g4ParseRawMixedNumber(cleaned); isRawMixed {
			uRat := g4MixedRat(uw, un, ud)
			if uw == 0 || un == 0 || un >= ud {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: "Write the result cleanly as a whole number, simple fraction or proper mixed number.",
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator."}, true
			}
			if uRat.Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator."}, true
		}
		if uNum, uDen, isFrac := g4ParseSimpleFraction(cleaned); isFrac {
			if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator."}, true
		}
		if uInt, err := strconv.ParseInt(cleaned, 10, 64); err == nil {
			if big.NewRat(uInt, 1).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator."}, true

	case "frac.mixed.convert":
		if ew, en, ed, isMixed := g4ParseMixedNumber(exp); isMixed {
			expRat := g4MixedRat(ew, en, ed)
			if uw, un, ud, uMixed := g4ParseMixedNumber(ans); uMixed {
				if g4MixedRat(uw, un, ud).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole number and leftover fraction parts."}, true
			}
			if uw, un, ud, isRawMixed := g4ParseRawMixedNumber(ans); isRawMixed && un >= ud {
				if g4MixedRat(uw, un, ud).Cmp(expRat) == 0 {
					wholeWord := "extra wholes"
					if un/ud == 1 {
						wholeWord = "extra whole"
					}
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: fmt.Sprintf("%d/%d is at least 1 whole — regroup the %s so the fraction part is smaller than 1.", un, ud, wholeWord),
					}, true
				}
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "That has the same value, yet it is not written as a mixed number. Write the whole number and the leftover proper fraction.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Divide the top by the bottom to write the whole number and the leftover fraction."}, true
		}
		if eNum, eDen, isImp := g4ParseSimpleFraction(exp); isImp {
			expRat := big.NewRat(eNum, eDen)
			if uNum, uDen, uFrac := g4ParseSimpleFraction(ans); uFrac {
				if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Multiply the whole number by the denominator and add the numerator."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "The value matches. Count all the parts and write one improper fraction.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Multiply the whole number by the denominator and add the numerator."}, true
		}

	case "arith.dec.intro":
		cleaned := g4CleanMath(ans)
		if ew, en, ed, isMixed := g4ParseMixedNumber(exp); isMixed {
			expRat := g4MixedRat(ew, en, ed)
			if uw, un, ud, uMixed := g4ParseMixedNumber(cleaned); uMixed {
				if g4MixedRat(uw, un, ud).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the whole part and the fraction part over 10 or 100."}, true
			}
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "That has the same value, yet it is not written as a mixed number. Keep the whole number and write the decimal part as a fraction over 10 or 100 (for example, 2 3/10).",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Keep the whole number and write the tenths or hundredths as a fraction."}, true
		}
		if eNum, eDen, isFrac := g4ParseSimpleFraction(exp); isFrac {
			expRat := big.NewRat(eNum, eDen)
			if uNum, uDen, uFrac := g4ParseSimpleFraction(cleaned); uFrac {
				if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check the numerator and denominator (use 10 for tenths and 100 for hundredths)."}, true
			}
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "That has the same value, yet it is not written as a fraction. Write the decimal part over 10 or 100.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Write the decimal as a fraction over 10 or 100."}, true
		}
		if strings.Contains(exp, ".") {
			expRat, expOK := g4ParseRat(exp)
			if !expOK {
				return grader.Result{}, false
			}
			if strings.Contains(cleaned, "/") {
				return grader.Result{Correct: false, Score: 0, Feedback: "Write this value as a decimal using a decimal point (for example, 0.07 or 2.3)."}, true
			}
			if g4MixedOpRe.MatchString(cleaned) {
				return grader.Result{Correct: false, Score: 0, Feedback: "Write one single decimal number."}, true
			}
			decAns := cleaned
			if strings.HasPrefix(decAns, ".") {
				decAns = "0" + decAns
			}
			if uRat, ok := g4ParseRat(decAns); ok && !strings.Contains(decAns, "/") {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Check each place value: the first place after the decimal point is tenths and the second is hundredths."}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Write your answer as a decimal number."}, true
		}
		// Whole-number place-value equivalence prompts ("How many hundredths equal 0.6?").
		lowQ := strings.ToLower(question)
		lowUnit := strings.ToLower(cleaned)
		wantHundredths := strings.Contains(lowQ, "how many hundredths")
		wantTenths := strings.Contains(lowQ, "how many tenths")
		for _, suf := range []string{"hundredths", "hundredth"} {
			if strings.HasSuffix(lowUnit, suf) {
				if wantTenths {
					return grader.Result{Correct: false, Score: 0, Feedback: "The question asks for tenths, not hundredths."}, true
				}
				if wantHundredths {
					cleaned = strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
				}
				break
			}
		}
		lowUnit = strings.ToLower(cleaned)
		for _, suf := range []string{"tenths", "tenth"} {
			if strings.HasSuffix(lowUnit, suf) {
				if wantHundredths {
					return grader.Result{Correct: false, Score: 0, Feedback: "The question asks for hundredths, not tenths."}, true
				}
				if wantTenths {
					cleaned = strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
				}
				break
			}
		}
		if wantHundredths || wantTenths {
			if _, _, isFrac := g4ParseSimpleFraction(cleaned); isFrac {
				unitWord := "hundredths"
				if wantTenths {
					unitWord = "tenths"
				}
				return grader.Result{Correct: false, Score: 0, Feedback: fmt.Sprintf("Write a whole number counting how many %s (not a decimal or fraction).", unitWord)}, true
			}
			noSign := strings.TrimPrefix(strings.TrimPrefix(cleaned, "-"), "−")
			if g4ArithOpRe.MatchString(noSign) {
				return grader.Result{Correct: false, Score: 0, Feedback: "Finish the calculation to write one single number."}, true
			}
		}
		if cleaned != "" && cleaned != ans {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "arith.dec.add":
		cleaned := g4StripFracUnit(question, g4CleanMath(ans))
		if g4MixedOpRe.MatchString(cleaned) {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Finish the calculation to write one single fraction.",
			}, true
		}
		if strings.Contains(cleaned, ".") {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "Write your answer as a fraction, not a decimal.",
			}, true
		}
		eNum, eDen, eOK := g4ParseSimpleFraction(exp)
		if !eOK {
			return grader.Result{}, false
		}
		// KP 1: equivalent tenths <-> hundredths requires the exact requested denominator.
		if strings.Contains(question, "with denominator 100") || strings.Contains(question, "with denominator 10") {
			uNum, uDen, uOK := g4ParseSimpleFraction(cleaned)
			if uOK && uNum == eNum && uDen == eDen {
				return grader.Result{Correct: true, Score: 1}, true
			}
			if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(big.NewRat(eNum, eDen)) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: fmt.Sprintf("The value matches, yet write the equivalent fraction with denominator %d.", eDen),
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Multiply or divide both numerator and denominator by 10 to reach the target denominator."}, true
		}
		// KP 2 & KP 3: accept any equivalent fraction (e.g. 34/100, 17/50, 115/100, 23/20)
		// and valid proper mixed numbers (e.g. 1 15/100 or 1 3/20 when > 1), while rejecting
		// unregrouped mixed forms like 1 115/100 or 0 34/100.
		expRat := big.NewRat(eNum, eDen)
		if uw, un, ud, isRawMixed := g4ParseRawMixedNumber(cleaned); isRawMixed {
			uRat := g4MixedRat(uw, un, ud)
			if uw == 0 || un == 0 || un >= ud {
				if uRat.Cmp(expRat) == 0 {
					return grader.Result{
						Correct:  false,
						Score:    0,
						Feedback: "Write the sum as a clean fraction over 100 or a proper mixed number.",
					}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Rewrite tenths as hundredths first, then add the numerators over 100."}, true
			}
			if uRat.Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Rewrite tenths as hundredths first, then add the numerators over 100."}, true
		}
		if uNum, uDen, uOK := g4ParseSimpleFraction(cleaned); uOK {
			if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
				return grader.Result{Correct: true, Score: 1}, true
			}
		}
		if uRat, ok := g4ParseRat(cleaned); ok && uRat.Cmp(expRat) == 0 {
			return grader.Result{
				Correct:  false,
				Score:    0,
				Feedback: "That equals 1 whole, yet the question asks for a fraction. Write 1 whole with denominator 100 or 10.",
			}, true
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Rewrite tenths as hundredths first, then add the numerators over 100."}, true

	case "prealg.measure.convert":
		cleaned := strings.TrimSpace(g4CleanMath(ans))
		// Strip optional matching target unit only (explicit singular/plural/short suffixes; never accept wrong unit!).
		type unitSpec struct {
			targetWord string
			shortTok   string
			suffixes   []string
		}
		unitSpecs := []unitSpec{
			{"kilometers", "km", []string{"kilometers", "kilometer", "km.", "km"}},
			{"centimeters", "cm", []string{"centimeters", "centimeter", "cm.", "cm"}},
			{"milliliters", "ml", []string{"milliliters", "milliliter", "ml.", "ml"}},
			{"kilograms", "kg", []string{"kilograms", "kilogram", "kg.", "kg"}},
			{"liters", "l", []string{"liters", "liter", "l.", "l"}},
			{"meters", "m", []string{"meters", "meter", "m.", "m"}},
			{"grams", "g", []string{"grams", "gram", "g.", "g"}},
			{"inches", "in", []string{"inches", "inch", "in.", "in"}},
			{"yards", "yd", []string{"yards", "yard", "yds.", "yds", "yd.", "yd"}},
			{"feet", "ft", []string{"feet", "foot", "ft.", "ft"}},
			{"pounds", "lb", []string{"pounds", "pound", "lbs.", "lbs", "lb.", "lb"}},
			{"ounces", "oz", []string{"ounces", "ounce", "oz.", "oz"}},
			{"hours", "hr", []string{"hours", "hour", "hrs.", "hrs", "hr.", "hr", "h.", "h"}},
			{"minutes", "min", []string{"minutes", "minute", "mins.", "mins", "min.", "min"}},
			{"seconds", "sec", []string{"seconds", "second", "secs.", "secs", "sec.", "sec", "s.", "s"}},
		}
		lowQ := strings.ToLower(question)
		lowAns := strings.ToLower(cleaned)
		stripped := cleaned
		tableUnit := ""
		if tm := g4TableUnitRe.FindStringSubmatch(lowQ); tm != nil {
			tableUnit = tm[1]
		}
		for _, us := range unitSpecs {
			matchedTarget := false
			if tableUnit != "" {
				matchedTarget = tableUnit == us.shortTok
			} else {
				matchedTarget = strings.Contains(lowQ, "to "+us.targetWord) || strings.Contains(lowQ, "in "+us.targetWord) || strings.Contains(lowQ, "many "+us.targetWord)
			}
			if matchedTarget {
				for _, suf := range us.suffixes {
					if strings.HasSuffix(lowAns, " "+suf) || strings.HasSuffix(lowAns, suf) {
						cand := strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
						if cand != "" && g4DigitsCommaRe.MatchString(cand) {
							stripped = cand
							break
						}
					}
				}
				break
			}
		}
		// Validate thousands-comma placement BEFORE stripping commas so "2,05" / "2,0,5" / ",205," are rejected.
		if !g4DigitsCommaRe.MatchString(stripped) {
			return grader.Result{Correct: false, Score: 0, Feedback: "Enter one whole number (with optional matching unit)."}, true
		}
		noComma := strings.ReplaceAll(stripped, ",", "")
		return e.gr.Grade(grader.GradingNumeric, exp, noComma), true

	case "geo.basic.angle_measure":
		cleaned := strings.TrimSpace(g4CleanMath(ans))
		lowC := strings.ToLower(cleaned)
		for _, suf := range []string{"degrees.", "degrees", "degree.", "degree", "degs.", "degs", "deg.", "deg", "°"} {
			if strings.HasSuffix(lowC, suf) {
				cleaned = strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
				lowC = strings.ToLower(cleaned)
			}
		}
		if cleaned != ans && cleaned != "" {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "geo.quad.perimeter", "geo.quad.area", "geo.transform.symmetry":
		cleaned := strings.TrimSpace(g4CleanMath(ans))
		if stripped, ok := g4StripGeoUnit(conceptID, question, cleaned); ok {
			return e.gr.Grade(grader.GradingNumeric, exp, g4StripGroupedCommas(stripped)), true
		}
		return grader.Result{}, false

	case "arith.place.expanded":
		cleaned := g4CleanMath(ans)
		if strings.Contains(exp, ",") {
			// KP 1: Nonzero place values largest first; accept commas OR plus signs
			// and safely strip 4-digit thousands commas (e.g. 4,000 + 300 + 5).
			norm := g4Strip4DigitThousands(cleaned)
			sepRe := regexp.MustCompile(`[\s,+;]+`)
			rawParts := sepRe.Split(strings.TrimSpace(norm), -1)
			var parts []string
			for _, p := range rawParts {
				if p != "" {
					parts = append(parts, p)
				}
			}
			expParts := strings.Split(exp, ",")
			if len(parts) == 1 {
				return grader.Result{Correct: false, Score: 0, Feedback: "Write each nonzero place value separately, largest first (for example 4000, 300, 5 or 4000 + 300 + 5)."}, true
			}
			for _, p := range parts {
				if p == "0" {
					return grader.Result{Correct: false, Score: 0, Feedback: "Skip zero digits when writing nonzero place values."}, true
				}
			}
			if len(parts) == len(expParts) {
				exact := true
				for i := range expParts {
					if parts[i] != expParts[i] {
						exact = false
						break
					}
				}
				if exact {
					return grader.Result{Correct: true, Score: 1}, true
				}
				// Check whether the learner gave all right parts in the wrong order.
				wantSet := map[string]int{}
				gotSet := map[string]int{}
				for _, p := range expParts {
					wantSet[p]++
				}
				for _, p := range parts {
					gotSet[p]++
				}
				sameMultiset := len(wantSet) == len(gotSet)
				for k, v := range wantSet {
					if gotSet[k] != v {
						sameMultiset = false
						break
					}
				}
				if sameMultiset {
					return grader.Result{Correct: false, Score: 0, Feedback: "All the nonzero place values are there, yet put them largest first."}, true
				}
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Split every nonzero place separately (thousands, hundreds, tens and ones), largest first."}, true
		}
		// KP 2 & KP 3: Recombine expanded sum or word form into one whole number (reject unevaluated "+").
		if g4ArithOpRe.MatchString(cleaned) {
			return grader.Result{Correct: false, Score: 0, Feedback: "Finish adding the place values to write one single whole number."}, true
		}
		if strings.Contains(cleaned, ",") {
			if g4GroupedCommaIntRe.MatchString(cleaned) {
				return e.gr.Grade(grader.GradingNumeric, exp, strings.ReplaceAll(cleaned, ",", "")), true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check your comma placement (group digits in threes from the right without leading zeros)."}, true
		}
		return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true

	case "arith.add.four_digit", "arith.sub.zeros", "arith.round.hundreds", "arith.round.thousands", "arith.place.thousands", "arith.place.millions":
		cleaned := g4CleanMath(ans)
		strippedUnit := false
		if conceptID == "arith.sub.zeros" {
			if c, stripped := g4StripDollarUnit(question, cleaned); stripped {
				cleaned = c
				strippedUnit = true
			}
		} else if conceptID == "arith.place.thousands" || conceptID == "arith.place.millions" {
			if c, stripped := g4StripPlaceUnit(conceptID, question, cleaned); stripped {
				cleaned = c
				strippedUnit = true
			}
		}
		if strings.Contains(cleaned, ",") {
			if g4GroupedCommaIntRe.MatchString(cleaned) {
				return e.gr.Grade(grader.GradingNumeric, exp, strings.ReplaceAll(cleaned, ",", "")), true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check your comma placement (group digits in threes from the right without leading zeros)."}, true
		}
		if strippedUnit {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "arith.factor.find":
		if g4ChoiceBlockRe.MatchString(question) || !strings.Contains(exp, ",") {
			return grader.Result{}, false
		}
		gotNums, hasDup, ok := g4ParseFactorList(ans)
		if !ok || len(gotNums) == 0 {
			return grader.Result{Correct: false, Score: 0, Feedback: "Enter whole numbers separated by commas."}, true
		}
		if hasDup {
			return grader.Result{Correct: false, Score: 0, Feedback: "List each factor only once, separated by commas."}, true
		}
		expParts := strings.Split(exp, ",")
		if len(gotNums) == len(expParts) {
			wantSet := make(map[int]bool, len(expParts))
			for _, ep := range expParts {
				if v, err := strconv.Atoi(strings.TrimSpace(ep)); err == nil {
					wantSet[v] = true
				}
			}
			allMatch := len(wantSet) == len(gotNums)
			for _, gv := range gotNums {
				if !wantSet[gv] {
					allMatch = false
					break
				}
			}
			if allMatch {
				return grader.Result{Correct: true, Score: 1}, true
			}
		}
		return grader.Result{Correct: false, Score: 0, Feedback: "Enter all whole-number factors separated by commas."}, true

	case "prealg.func.rule":
		if g4ChoiceBlockRe.MatchString(question) {
			return grader.Result{}, false
		}
		cleaned := g4CleanMath(ans)
		strippedUnit := false
		if c, stripped := g4StripPatternNoun(question, cleaned); stripped {
			cleaned = c
			strippedUnit = true
		}
		if strings.Contains(cleaned, ",") {
			if g4GroupedCommaIntRe.MatchString(cleaned) {
				return e.gr.Grade(grader.GradingNumeric, exp, strings.ReplaceAll(cleaned, ",", "")), true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Check your comma placement (group digits in threes from the right without leading zeros)."}, true
		}
		if strippedUnit {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "arith.div.concept":
		if g4ChoiceBlockRe.MatchString(question) {
			return grader.Result{}, false
		}
		cleaned := g4CleanMath(ans)
		if c, stripped := g4StripDivConceptUnit(question, cleaned); stripped {
			return e.gr.Grade(grader.GradingNumeric, exp, c), true
		}
		return grader.Result{}, false

	case "arith.div.remainder":
		cleaned := strings.TrimSpace(g4CleanMath(ans))
		if g4RemFormRe.MatchString(cleaned) {
			return grader.Result{Correct: false, Score: 0, Feedback: "This question asks only for the leftover remainder. Enter just one whole number without R."}, true
		}
		return grader.Result{}, false

	case "arith.compare.whole":
		// KP 2: Order 3 whole numbers least to greatest; strip thousands commas
		// safely (4-, 5- and 6-digit) and accept commas, semicolons or "<" separators.
		norm := g4StripCompareWholeThousands(g4CleanMath(ans), exp)
		norm = strings.NewReplacer(";", ",", "<", ",").Replace(norm)
		return e.gr.Grade(grader.GradingTuple, exp, norm), true

	case "arith.time.elapsed":
		cleaned := g4CleanMath(ans)
		low := strings.ToLower(cleaned)
		for _, suf := range []string{"minutes.", "minutes", "minute.", "minute", "mins.", "mins", "min.", "min"} {
			if strings.HasSuffix(low, suf) {
				preIdx := len(low) - len(suf) - 1
				if preIdx >= 0 && low[preIdx] >= 'a' && low[preIdx] <= 'z' {
					continue
				}
				cleaned = strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
				break
			}
		}
		if cleaned != "" && cleaned != ans {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "arith.money.change":
		// Check for a currency dollar prefix ("$135", "$1.35", "\$1.35") on the
		// raw input BEFORE g4CleanMath strips outer "$" delimiters so "$135"
		// (135 dollars) is never accepted as 135 cents. Strip trailing "cents."
		// before checking for a decimal point so "155 cents." is accepted.
		rawTrim := strings.TrimSpace(ans)
		hasDollarPrefix := strings.HasPrefix(rawTrim, `\$`) || (strings.HasPrefix(rawTrim, "$") && !strings.HasSuffix(rawTrim, "$"))
		rawNoCents := rawTrim
		if !hasDollarPrefix {
			lowRaw := strings.ToLower(rawTrim)
			for _, suf := range []string{"cents.", "cent.", "cents", "cent", "¢"} {
				if strings.HasSuffix(lowRaw, suf) {
					preIdx := len(lowRaw) - len(suf) - 1
					if preIdx >= 0 && lowRaw[preIdx] >= 'a' && lowRaw[preIdx] <= 'z' {
						continue
					}
					rawNoCents = strings.TrimSpace(rawTrim[:len(rawTrim)-len(suf)])
					break
				}
			}
		}
		if hasDollarPrefix || strings.Contains(rawNoCents, ".") {
			dolStr := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawTrim, `\$`), "$"))
			lowDol := strings.ToLower(dolStr)
			hasCentsSuffix := false
			for _, suf := range []string{"dollars.", "dollars", "dollar.", "dollar", "cents.", "cents", "cent.", "cent", "¢"} {
				if strings.HasSuffix(lowDol, suf) {
					if strings.HasPrefix(suf, "cent") || suf == "¢" {
						hasCentsSuffix = true
					}
					dolStr = strings.TrimSpace(dolStr[:len(dolStr)-len(suf)])
					break
				}
			}
			if !hasCentsSuffix && strings.Contains(dolStr, ".") {
				if v, err := strconv.ParseFloat(dolStr, 64); err == nil {
					if expInt, errE := strconv.Atoi(exp); errE == nil && math.Abs(v*100-float64(expInt)) < 1e-6 {
						return grader.Result{Correct: false, Score: 0, Feedback: "That is the right change in dollars. Convert dollars and cents to total cents (100 cents = $1.00)."}, true
					}
				}
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Write the change as a whole number of cents without a dollar sign (100 cents = $1.00)."}, true
		}
		cleaned := g4CleanMath(rawNoCents)
		if cleaned != "" && cleaned != ans {
			return e.gr.Grade(grader.GradingNumeric, exp, cleaned), true
		}
		return grader.Result{}, false

	case "arith.mult.triple", "arith.mult.two_by_two":
		cleaned := g4CleanMath(ans)
		if stripped, ok := g4StripMultStoryUnit(question, cleaned); ok {
			return e.gr.Grade(grader.GradingNumeric, exp, g4StripGroupedCommas(stripped)), true
		}
		return grader.Result{}, false

	case "arith.word.multi_step":
		cleaned := g4CleanMath(ans)
		if cleanDol, stripped := g4StripDollarUnit(question, cleaned); stripped {
			if strings.HasSuffix(cleanDol, ".00") {
				cleanDol = strings.TrimSuffix(cleanDol, ".00")
			}
			cleanDol = strings.TrimSpace(g4StripGroupedCommas(cleanDol))
			if cleanDol != "" {
				if _, err := strconv.Atoi(cleanDol); err == nil {
					return e.gr.Grade(grader.GradingNumeric, exp, cleanDol), true
				}
			}
		}
		return grader.Result{}, false

	case "frac.basics.number_line":
		if eNum, eDen, isFrac := g4ParseSimpleFraction(exp); isFrac {
			expRat := big.NewRat(eNum, eDen)
			if uNum, uDen, uFrac := g4ParseSimpleFraction(ans); uFrac {
				if big.NewRat(uNum, uDen).Cmp(expRat) == 0 {
					return grader.Result{Correct: true, Score: 1}, true
				}
				return grader.Result{Correct: false, Score: 0, Feedback: "Count the equal jumps from 0 and put that count over the total jumps from 0 to 1."}, true
			}
			if uRat, ok := g4ParseRat(ans); ok && uRat.Cmp(expRat) == 0 {
				return grader.Result{
					Correct:  false,
					Score:    0,
					Feedback: "Write this point's address as a fraction (like 3/4) using the jumps from 0 to 1.",
				}, true
			}
			return grader.Result{Correct: false, Score: 0, Feedback: "Write the point's location as a fraction (like 3/4)."}, true
		}
	}

	return grader.Result{}, false
}

// Rebuild only the numeric parts. Preserve each original denominator to
// connect an accepted simplification to the steps in the worked example.
func g4FractionDisplay(s string) (string, *big.Rat) {
	if w, n, d, ok := g4ParseMixedNumber(s); ok {
		return fmt.Sprintf("%d %d/%d", w, n, d), g4MixedRat(w, n, d)
	}
	if n, d, ok := g4ParseSimpleFraction(s); ok {
		return fmt.Sprintf("%d/%d", n, d), big.NewRat(n, d)
	}
	if n, err := strconv.ParseInt(g4CleanMath(s), 10, 64); err == nil && n >= 0 {
		return strconv.FormatInt(n, 10), big.NewRat(n, 1)
	}
	return "", nil
}

// Learn and Review display the explanation. Keep the specific form cue
// alongside the working when the submitted value alone is insufficient.
func (e *Engine) answerExplanation(id, explanation string, result grader.Result, submitted, expected string) string {
	if e.grade4 && result.Correct && submitted != expected &&
		(strings.HasPrefix(id, "frac.") || id == "arith.dec.intro" || id == "arith.dec.add" || id == "stat.data.line_plot") {
		from, a := g4FractionDisplay(submitted)
		to, b := g4FractionDisplay(expected)
		if a != nil && b != nil && from != to && a.Cmp(b) == 0 {
			link := fmt.Sprintf("%s = %s. Both show the same amount.", from, to)
			return strings.TrimSpace(link + "\n\n" + explanation)
		}
	}
	if explanation == "" {
		return result.Feedback
	}
	if e.grade4 && !result.Correct && result.Feedback != "" && result.Feedback != explanation &&
		result.Feedback != "Incorrect" && result.Feedback != "Incorrect choice" &&
		!strings.HasPrefix(result.Feedback, "Could not parse numeric") &&
		!strings.HasPrefix(result.Feedback, "Mismatch at position ") && !strings.HasPrefix(result.Feedback, "Expected ") {
		if strings.HasPrefix(result.Feedback, "Finish the calculation") {
			return result.Feedback + "\n\n" + explanation
		}
		switch id {
		case "frac.basics.equivalent", "frac.mixed.convert", "arith.dec.intro", "frac.basics.number_line",
			"arith.place.expanded", "arith.compare.whole", "arith.order_ops.basic", "arith.sub.single", "arith.sub.double",
			"arith.sub.zeros", "arith.ops.making_ten", "arith.add.missing_addend", "arith.estimate.sum", "arith.time.elapsed",
			"arith.money.change", "arith.place.tens", "arith.place.hundreds", "arith.place.thousands",
			"arith.place.millions", "arith.round.hundreds", "arith.round.thousands",
			"arith.mult.triple", "arith.mult.area_model", "arith.mult.two_by_two",
			"arith.div.partial_quotients", "arith.div.remainder",
			"arith.word.comparison", "arith.word.multi_step", "prealg.func.rule",
			"arith.dec.add", "prealg.measure.convert", "geo.basic.angle_measure":
			return result.Feedback + "\n\n" + explanation
		case "arith.factor.find":
			if result.Feedback != "Enter all whole-number factors separated by commas." {
				return result.Feedback + "\n\n" + explanation
			}
		case "arith.div.long":
			if result.Feedback != "Check the quotient and remainder." &&
				!strings.HasPrefix(result.Feedback, "The remainder ") &&
				!strings.HasPrefix(result.Feedback, "Include the remainder too:") {
				return result.Feedback + "\n\n" + explanation
			}
		case "frac.mixed.add", "frac.mixed.sub", "frac.add.same", "frac.sub.same", "frac.mult.whole", "frac.basics.concept":
			if result.Feedback != "Check the whole number and fraction parts." && result.Feedback != "Check the numerator and denominator." {
				return result.Feedback + "\n\n" + explanation
			}
		case "stat.data.line_plot":
			if result.Feedback != "Check the whole number and fraction parts." &&
				result.Feedback != "Check the plotted values and fraction arithmetic." &&
				result.Feedback != "Count the matching X-marks and enter one whole number." &&
				result.Feedback != "Check the bar graph scale and enter one whole number." &&
				result.Feedback != "Check that each measurement in the list has one matching X-mark above its tick." {
				return result.Feedback + "\n\n" + explanation
			}
		}
	}
	return explanation
}

// g4HasWord reports whether word appears as a standalone ASCII-letter token in low.
func g4HasWord(low, word string) bool {
	if word == "" {
		return false
	}
	for start := 0; start < len(low); {
		idx := strings.Index(low[start:], word)
		if idx < 0 {
			return false
		}
		pos := start + idx
		end := pos + len(word)
		beforeOK := pos == 0 || !(low[pos-1] >= 'a' && low[pos-1] <= 'z')
		afterOK := end == len(low) || !(low[end] >= 'a' && low[end] <= 'z')
		if beforeOK && afterOK {
			return true
		}
		start = pos + 1
	}
	return false
}

// g4StripGeoUnit strips a single optional matching unit suffix for Grade 4
// perimeter, area (including square units like m^2 and sq ft) and symmetry.
func g4StripGeoUnit(conceptID, question, cleaned string) (string, bool) {
	lowQ := strings.ToLower(question)
	lowC := strings.ToLower(strings.TrimSpace(cleaned))
	orig := strings.TrimSpace(cleaned)
	var suffixes []string
	switch conceptID {
	case "geo.quad.perimeter":
		switch {
		case g4HasWord(lowQ, "centimeters") || g4HasWord(lowQ, "centimeter") || g4HasWord(lowQ, "cm"):
			suffixes = []string{"centimeters.", "centimeters", "centimeter.", "centimeter", "cm.", "cm"}
		case g4HasWord(lowQ, "meters") || g4HasWord(lowQ, "meter") || g4HasWord(lowQ, "m"):
			suffixes = []string{"meters.", "meters", "meter.", "meter", "m.", "m"}
		case g4HasWord(lowQ, "feet") || g4HasWord(lowQ, "foot") || g4HasWord(lowQ, "ft"):
			suffixes = []string{"feet.", "feet", "foot.", "foot", "ft.", "ft"}
		case g4HasWord(lowQ, "inches") || g4HasWord(lowQ, "inch") || strings.Contains(lowQ, "in."):
			suffixes = []string{"inches.", "inches", "inch.", "inch", "in.", "in"}
		}
	case "geo.quad.area":
		switch {
		case strings.Contains(lowQ, "in square meters") || strings.Contains(lowQ, "in sq m"):
			suffixes = []string{"square meters.", "square meters", "square meter.", "square meter", "sq. m.", "sq. m", "sq m.", "sq m", "m²", "m^2"}
		case strings.Contains(lowQ, "in square feet") || strings.Contains(lowQ, "in sq ft"):
			suffixes = []string{"square feet.", "square feet", "square foot.", "square foot", "sq. ft.", "sq. ft", "sq ft.", "sq ft", "ft²", "ft^2"}
		case strings.Contains(lowQ, "in meters") || strings.Contains(lowQ, "more meters"):
			suffixes = []string{"meters.", "meters", "meter.", "meter", "m.", "m"}
		case strings.Contains(lowQ, "in feet") || strings.Contains(lowQ, "more feet"):
			suffixes = []string{"feet.", "feet", "foot.", "foot", "ft.", "ft"}
		case strings.Contains(lowQ, "square meters") || strings.Contains(lowQ, "sq m"):
			suffixes = []string{"square meters.", "square meters", "square meter.", "square meter", "sq. m.", "sq. m", "sq m.", "sq m", "m²", "m^2"}
		case strings.Contains(lowQ, "square feet") || strings.Contains(lowQ, "sq ft"):
			suffixes = []string{"square feet.", "square feet", "square foot.", "square foot", "sq. ft.", "sq. ft", "sq ft.", "sq ft", "ft²", "ft^2"}
		case g4HasWord(lowQ, "meters") || g4HasWord(lowQ, "meter") || g4HasWord(lowQ, "m"):
			suffixes = []string{"meters.", "meters", "meter.", "meter", "m.", "m"}
		case g4HasWord(lowQ, "feet") || g4HasWord(lowQ, "foot") || g4HasWord(lowQ, "ft"):
			suffixes = []string{"feet.", "feet", "foot.", "foot", "ft.", "ft"}
		}
	case "geo.transform.symmetry":
		suffixes = []string{"lines of symmetry.", "lines of symmetry", "line of symmetry.", "line of symmetry", "lines.", "lines", "line.", "line"}
	}
	for _, suf := range suffixes {
		if strings.HasSuffix(lowC, suf) {
			preIdx := len(lowC) - len(suf) - 1
			if preIdx >= 0 && lowC[preIdx] >= 'a' && lowC[preIdx] <= 'z' {
				continue
			}
			cand := strings.TrimSpace(orig[:len(orig)-len(suf)])
			if cand != "" {
				return cand, true
			}
		}
	}
	return orig, false
}

// g4StripLinePlotCountNoun strips a single optional matching count noun suffix
// on whole-number "How many ..." line plot and scaled bar graph questions.
func g4StripLinePlotCountNoun(lowQ, cleaned string) (string, bool) {
	orig := strings.TrimSpace(cleaned)
	lowC := strings.ToLower(orig)
	type countNoun struct {
		keywords []string
		suffixes []string
	}
	nouns := []countNoun{
		{[]string{"shells", "shell"}, []string{"shells.", "shells", "shell.", "shell"}},
		{[]string{"strips", "strip"}, []string{"strips.", "strips", "strip.", "strip"}},
		{[]string{"pieces", "piece"}, []string{"pieces.", "pieces", "piece.", "piece"}},
		{[]string{"twigs", "twig"}, []string{"twigs.", "twigs", "twig.", "twig"}},
		{[]string{"books", "book"}, []string{"books.", "books", "book.", "book"}},
		{[]string{"cans", "can"}, []string{"cans.", "cans", "can.", "can"}},
		{[]string{"laps", "lap"}, []string{"laps.", "laps", "lap.", "lap"}},
		{[]string{"stickers", "sticker"}, []string{"stickers.", "stickers", "sticker.", "sticker"}},
		{[]string{"ribbons", "ribbon"}, []string{"ribbons.", "ribbons", "ribbon.", "ribbon"}},
		{[]string{"pencils", "pencil"}, []string{"pencils.", "pencils", "pencil.", "pencil"}},
		{[]string{"students", "student"}, []string{"students.", "students", "student.", "student"}},
		{[]string{"pets", "pet"}, []string{"pets.", "pets", "pet.", "pet"}},
		{[]string{"goals", "goal"}, []string{"goals.", "goals", "goal.", "goal"}},
		{[]string{"x-marks", "x-mark", "marks", "mark"}, []string{"x-marks.", "x-marks", "x-mark.", "x-mark", "marks.", "marks", "mark.", "mark"}},
	}
	for _, n := range nouns {
		hasKW := false
		for _, kw := range n.keywords {
			if g4HasWord(lowQ, kw) {
				hasKW = true
				break
			}
		}
		if !hasKW {
			continue
		}
		for _, suf := range n.suffixes {
			if strings.HasSuffix(lowC, suf) {
				preIdx := len(lowC) - len(suf) - 1
				if preIdx >= 0 && lowC[preIdx] >= 'a' && lowC[preIdx] <= 'z' {
					continue
				}
				cand := strings.TrimSpace(orig[:len(orig)-len(suf)])
				if cand != "" {
					return cand, true
				}
			}
		}
	}
	return orig, false
}

// g4StripDollarUnit strips optional leading "$"/"\$" and trailing "dollar(s)"
// when question asks about dollars.
func g4StripDollarUnit(question, cleaned string) (string, bool) {
	if !strings.Contains(strings.ToLower(question), "dollar") {
		return cleaned, false
	}
	c := strings.TrimSpace(cleaned)
	stripped := false
	if strings.HasPrefix(c, `\$`) {
		c = strings.TrimSpace(c[2:])
		stripped = true
	} else if strings.HasPrefix(c, "$") {
		c = strings.TrimSpace(c[1:])
		stripped = true
	}
	lowC := strings.ToLower(c)
	for _, suf := range []string{"dollars", "dollar"} {
		if strings.HasSuffix(lowC, suf) {
			cand := strings.TrimSpace(c[:len(c)-len(suf)])
			if cand != "" {
				c = cand
				stripped = true
			}
			break
		}
	}
	return c, stripped
}

// g4StripMultStoryUnit strips a single optional story noun suffix when that
// unit keyword appears in question (never accepting a mismatched unit).
func g4StripMultStoryUnit(question, cleaned string) (string, bool) {
	lowQ := strings.ToLower(question)
	type storyUnitSpec struct {
		keywords []string
		suffixes []string
	}
	units := []storyUnitSpec{
		{[]string{"passengers", "passenger"}, []string{"passengers", "passenger"}},
		{[]string{"lanterns", "lantern"}, []string{"lanterns", "lantern"}},
		{[]string{"meters of rope", "meters", "meter"}, []string{"meters of rope", "meter of rope", "meters", "meter", "m.", "m"}},
		{[]string{"glass lenses", "lenses", "lens"}, []string{"glass lenses", "glass lens", "lenses", "lens"}},
		{[]string{"feet of path", "feet", "foot"}, []string{"feet of path", "foot of path", "feet", "foot", "ft.", "ft"}},
		{[]string{"garden tiles", "tiles", "tile"}, []string{"garden tiles", "garden tile", "tiles", "tile"}},
		{[]string{"notebooks", "notebook"}, []string{"notebooks", "notebook"}},
		{[]string{"muffins", "muffin"}, []string{"muffins", "muffin"}},
	}
	lowC := strings.ToLower(strings.TrimSpace(cleaned))
	origC := strings.TrimSpace(cleaned)
	for _, us := range units {
		matchedQ := false
		for _, kw := range us.keywords {
			if strings.Contains(lowQ, kw) {
				matchedQ = true
				break
			}
		}
		if !matchedQ {
			continue
		}
		for _, suf := range us.suffixes {
			if strings.HasSuffix(lowC, suf) {
				preIdx := len(lowC) - len(suf) - 1
				if preIdx >= 0 && lowC[preIdx] >= 'a' && lowC[preIdx] <= 'z' {
					continue
				}
				cand := strings.TrimSpace(origC[:len(origC)-len(suf)])
				if cand != "" {
					return cand, true
				}
			}
		}
	}
	return cleaned, false
}

// g4StripFracUnit strips a single optional unit suffix matching a unit keyword
// present in question (preserving lone currency signs and mismatched units).
func g4StripFracUnit(question, cleaned string) string {
	lowQ := strings.ToLower(question)
	type fracUnitSpec struct {
		keywords []string
		suffixes []string
	}
	fracUnits := []fracUnitSpec{
		{[]string{"kilometer", "kilometers"}, []string{"kilometers", "kilometer", "km.", "km"}},
		{[]string{"meter", "meters"}, []string{"meters", "meter", "m.", "m"}},
		{[]string{"mile", "miles"}, []string{"miles", "mile", "mi.", "mi"}},
		{[]string{"cup", "cups"}, []string{"cups", "cup"}},
		{[]string{"yard", "yards"}, []string{"yards", "yard", "yds.", "yds", "yd.", "yd"}},
		{[]string{"tank", "tanks"}, []string{"of the tank", "of a tank", "tanks", "tank"}},
		{[]string{"foot", "feet"}, []string{"feet", "foot", "ft.", "ft"}},
		{[]string{"inch", "inches"}, []string{"inches", "inch", "in.", "in"}},
	}
	lowC := strings.ToLower(cleaned)
	for _, us := range fracUnits {
		matchedQ := false
		for _, kw := range us.keywords {
			if strings.Contains(lowQ, kw) {
				matchedQ = true
				break
			}
		}
		if !matchedQ {
			continue
		}
		for _, suf := range us.suffixes {
			if strings.HasSuffix(lowC, suf) {
				preIdx := len(lowC) - len(suf) - 1
				if preIdx >= 0 && lowC[preIdx] >= 'a' && lowC[preIdx] <= 'z' {
					continue
				}
				cand := strings.TrimSpace(cleaned[:len(cleaned)-len(suf)])
				if cand != "" {
					return cand
				}
			}
		}
		break
	}
	return cleaned
}

// g4ChoiceText resolves a submitted multiple-choice letter (A-D) or text answer
// to the lowercase option text inside question, returning "" on empty input.
func g4ChoiceText(question, ans string) string {
	raw := strings.TrimSpace(ans)
	if raw == "" {
		return ""
	}
	letter := strings.ToUpper(strings.TrimRight(raw, ")."))
	if len(letter) == 1 && letter[0] >= 'A' && letter[0] <= 'D' {
		for _, m := range g4ChoiceOptLineRe.FindAllStringSubmatch(question, -1) {
			if m[1] == letter {
				return strings.ToLower(strings.TrimSpace(m[2]))
			}
		}
	}
	return strings.ToLower(raw)
}

// Read only the selected option. Never infer a strategy or name a different
// option in a first cue. Unknown shapes retain the general guidance.
func g4FactorChoiceCue(question, answer string) string {
	choice := g4ChoiceText(question, answer)
	matched := false
	for _, row := range g4ChoiceOptLineRe.FindAllStringSubmatch(question, -1) {
		if strings.EqualFold(strings.TrimSpace(row[2]), choice) {
			matched = true
			break
		}
	}
	if !matched {
		return ""
	}
	var n, a, b int
	if _, err := fmt.Sscanf(question, "Which list shows ALL factors of %d?", &n); err == nil && n >= 2 && n <= 100 {
		for _, raw := range strings.Split(choice, ",") {
			v, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || v < 1 {
				return ""
			}
			if n%v != 0 {
				return fmt.Sprintf("Try %d from the list. Does it divide %d evenly?", v, n)
			}
		}
		return fmt.Sprintf("Which factor pairs make %d? Check that the list includes both numbers in every pair.", n)
	}
	if _, err := fmt.Sscanf(question, "Which pair is a factor pair of %d?", &n); err == nil && n >= 2 && n <= 100 {
		if _, err := fmt.Sscanf(choice, "%d and %d", &a, &b); err != nil || a < 1 || b < 1 || a > 101 || b > 101 || a*b == n {
			return ""
		}
		lead := "A factor pair must multiply to the target."
		if n%a == 0 && n%b == 0 {
			lead = fmt.Sprintf("These numbers both divide %d. A pair has one more test.", n)
		}
		return fmt.Sprintf("%s %d x %d = %d. Does that product equal %d?", lead, a, b, a*b, n)
	}
	if _, err := fmt.Sscanf(question, "Which list contains ONLY multiples of %d?", &n); err == nil && n >= 2 && n <= 100 {
		for _, raw := range strings.Split(choice, ",") {
			v, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || v < 1 || v > 10000 {
				return ""
			}
			if v%n != 0 {
				return fmt.Sprintf("Check %d. %d x %d = %d, with %d left over. Does every number in this list divide evenly by %d?", v, n, v/n, v-v%n, v%n, n)
			}
		}
	}
	return ""
}

func g4CountedUnit(n int, sing, plur string) string {
	if n == 1 {
		return "1 " + sing
	}
	return fmt.Sprintf("%d %s", n, plur)
}

// Keep neutral support out of Diagnosis. Parent reports use repeated
// diagnoses to identify patterns, even on unrelated wrong answers.
func g4PracticeStrategy(id, question string) string {
	if question == "" || g4ChoiceBlockRe.MatchString(question) {
		return ""
	}
	lowQ := strings.ToLower(question)
	switch id {
	case "arith.add.carry":
		if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
			left, right := m[1], m[2]
			return fmt.Sprintf("Start in the ones column with %s + %s. Can you trade 10 ones for a ten? Count each ten once.", left[len(left)-1:], right[len(right)-1:])
		}
	case "arith.mult.tables", "arith.mult.2_5_10":
		if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
			if id == "arith.mult.2_5_10" {
				return fmt.Sprintf("Start at zero and make %s jumps of %s. Where do you land?", m[2], m[1])
			}
			return fmt.Sprintf("Count by %s from zero. Use one jump for each group. Where do you land?", m[2])
		}
	case "arith.div.basic":
		if m := g4DivBasicRe.FindStringSubmatch(question); m != nil {
			return fmt.Sprintf("Try a multiplication fact. How many groups of %s make %s?", m[2], m[1])
		}
	case "arith.mult.area_model", "arith.mult.two_by_two":
		if strings.Contains(lowQ, "what number goes in") {
			return "Trace the two sides of the requested box. What place value does each side show? Multiply just those parts."
		}
		if strings.Contains(lowQ, "round each factor") {
			return "Check each factor's ones digit. If it is halfway between two tens, what is the rounding rule? Multiply the two rounded numbers."
		}
		return "Split each factor into tens and ones. Check the four small products. Did you include each one once?"
	case "arith.mult.triple":
		return "Start with the ones. What carries into the tens column? Check each place, including any zero."
	case "arith.div.partial_quotients":
		if strings.Contains(lowQ, "left to divide") {
			return "Find how much the groups took away. Subtract that amount from the starting number. What is left?"
		}
		if strings.Contains(lowQ, "remainder") {
			return "After you take out the full groups, is there enough left to make another group?"
		}
		return "Take out groups in chunks. How many groups did you take out in each step? Add the group counts."
	case "arith.div.long":
		return "Multiply the quotient by the divisor and add any remainder. Does that give the starting number?"
	case "arith.div.interpret_remainder":
		if strings.Contains(lowQ, "left over") {
			return "Multiply the full groups by the size of one group. How many are left over from the starting total?"
		}
		if strings.Contains(lowQ, " full ") {
			return "Multiply your group count by the size of one group. Is there enough for every group to be full? Could you fill one more?"
		}
		return "Multiply your group count by the size of one group. Is there room for the whole amount? If so, would one fewer group still work?"
	case "arith.order_ops.basic":
		return "Find the multiplication sign. Work out that product first. What operation is left?"
	case "arith.word.comparison":
		switch {
		case strings.Contains(lowQ, "altogether"):
			return "Draw a bar for each amount. Which bar has several equal parts? Which bars do you need for the total?"
		case strings.Contains(lowQ, "how many times"):
			return "Draw the shorter bar. How many copies of it would cover the longer bar?"
		case strings.Contains(lowQ, "times as"):
			if strings.Contains(lowQ, "that is") {
				return "The larger amount is given. Split its bar into equal parts. What does one part stand for?"
			}
			return "Which amount tells you the size of one part? Draw that bar again for each equal part."
		case strings.Contains(lowQ, "that is"):
			return "Draw the larger amount. Mark the extra part at the end. How long is the rest?"
		case strings.Contains(lowQ, "how many more") || strings.Contains(lowQ, "how many ") && strings.Contains(lowQ, "longer than"):
			return "Line up two bars at the same end. How much of the longer bar sticks out?"
		default:
			return "Draw the starting amount and the extra part. How much does the whole bar show?"
		}
	case "arith.word.multi_step":
		switch {
		case strings.Contains(lowQ, "to pack all of the fish"):
			return "Find how many fish the boats bring in all. Can your crates hold them all? If so, would one fewer crate still work?"
		case strings.Contains(lowQ, "sets aside"):
			return "How many rolls are left after setting some aside? Share just those rolls among the baskets."
		case strings.Contains(lowQ, "shares all the markers"):
			return "Find the total in the boxes. Then share that total equally among the tables."
		case strings.Contains(lowQ, "each vest") || strings.Contains(lowQ, "each remaining piece") || strings.Contains(lowQ, "long is each piece"):
			return "Draw the starting amount. Does it grow or shrink before you split it? Share the new amount into equal parts."
		case strings.Contains(lowQ, "left in the budget") || strings.Contains(lowQ, "rope are left"):
			return "Work out each amount used. How much of the starting amount is still left?"
		case strings.Contains(lowQ, "spend altogether") || strings.Contains(lowQ, "cut altogether") || strings.Contains(lowQ, "harbor store sells"):
			return "Find the amount for each set. Which two amounts belong in the total?"
		case strings.Contains(lowQ, "lantern kit"):
			return "Find what goes into one kit first. How many copies of that whole kit do you need?"
		case strings.Contains(lowQ, "packs "):
			return "Find how many are packed first. Does the next event increase or decrease that number?"
		}
		return "What does the question ask you to find? Label the result of your first step. How will you use it next?"
	}
	return ""
}

// Grade4Diagnose deterministically classifies a Grade 4 miss from the stored
// concept, question, grading type, expected answer and learner submission.
// Pure and read-only so parent reports and owner exports can derive mistake
// patterns on demand without duplicating diagnosis strings in storage.
func Grade4Diagnose(conceptID, question string, gradingType grader.GradingType, expected, answer string) string {
	return grade4Diagnose(conceptID, question, gradingType, expected, answer)
}

// grade4Diagnose refines post-grading miss diagnosis when e.grade4 is enabled
// so we never assert an unwarranted generic "counting error" on remainders.
func grade4Diagnose(conceptID, question string, gradingType grader.GradingType, expected, answer string) string {
	trimmedAns := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(answer, "degrees"), "degree"), "°"))
	trimmedAns = strings.TrimSpace(trimmedAns)
	switch conceptID {
	case "arith.add.single":
		sub, err := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				big, small := a, b
				if small > big {
					big, small = small, big
				}
				if sub == big-small && big-small != exp {
					return fmt.Sprintf("%d is the difference between %d and %d. Check the plus sign and add the two numbers together.", sub, big, small)
				}
				if small > 0 && (sub == exp-1 || sub == exp+1) {
					return fmt.Sprintf("Start at %d and count on %d more. Start with zero jumps. Your first jump lands on the next number.", big, small)
				}
				return fmt.Sprintf("Start at %d and count on %d more to find the sum.", big, small)
			}
		}
		return ""

	case "arith.sub.single":
		sub, err := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(trimmedAns, "−", "-"), " ", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if sub < 0 {
				return "Start from the larger number and take away the smaller number so the difference is not negative."
			}
			if m := g4SubSinglePairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if sub == a+b {
					return fmt.Sprintf("%d adds %d and %d together. Start at %d and take away %d instead.", sub, a, b, a, b)
				}
				if b > 0 && sub > a {
					return fmt.Sprintf("Can taking away %d from %d leave more than %d? Start at %d and count back %d.", b, a, a, a, b)
				}
				if sub == exp-1 || sub == exp+1 {
					return fmt.Sprintf("Start at %d and count back %d to check where you land.", a, b)
				}
				return fmt.Sprintf("Start at %d and count back %d, or ask what number plus %d makes %d.", a, b, b, a)
			}
		}
		return ""

	case "arith.add.double":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				diff := a - b
				if diff < 0 {
					diff = -diff
				}
				if sub == diff && diff != exp {
					return fmt.Sprintf("%d is the difference between %d and %d. Check the plus sign and add tens with tens and ones with ones.", sub, a, b)
				}
				if sub == exp-10 || sub == exp+10 {
					return "The ones digit matches. Recheck the tens column by adding the two tens parts carefully."
				}
				if sub%10 == exp%10 && sub/10 != exp/10 {
					return "The ones digit matches. Check the tens column by adding the two tens digits."
				}
				if sub/10 == exp/10 && sub%10 != exp%10 {
					return "The tens digit matches. Check the ones column by adding the two ones digits."
				}
				return "Split each number into tens and ones, add tens with tens and ones with ones, then combine."
			}
		}
		return ""

	case "frac.basics.concept":
		if g4ChoiceBlockRe.MatchString(question) {
			if strings.Contains(strings.ToLower(question), "different sizes") {
				return "When the pieces have different sizes, painting only the smallest pieces gives a different amount than painting the largest ones. Counting shaded pieces over total pieces alone cannot establish the fraction when the parts differ in size."
			}
			return "When every piece is the exact same size, each piece is an equal unit fraction of the whole, so counting shaded pieces over total pieces names the fraction."
		}
		cleanA := strings.TrimSpace(g4CleanMath(trimmedAns))
		if _, errI := strconv.ParseInt(cleanA, 10, 64); errI == nil {
			return "Write a fraction with the filled parts on top and the total equal parts on the bottom."
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(cleanA)
		eNum, eDen, eOK := g4ParseSimpleFraction(strings.TrimSpace(expected))
		if uOK && eOK {
			if uNum == eDen && uDen == eNum {
				return fmt.Sprintf("%d/%d puts the total equal parts on top. Put the filled parts on top and the total equal parts on the bottom.", uNum, uDen)
			}
			if uDen == eDen && uNum == eDen-eNum && uNum != eNum {
				return "Count the filled parts for the numerator, not the unfilled parts left over."
			}
		}
		return "Count the filled parts for the top number (numerator) and all equal parts of the whole bar for the bottom number (denominator)."

	case "frac.add.same":
		cleanA := g4StripFracUnit(question, trimmedAns)
		if strings.HasPrefix(cleanA, "-") || strings.HasPrefix(cleanA, "−") {
			return "Adding positive fractions gives a positive amount."
		}
		if _, _, _, isRawMixed := g4ParseRawMixedNumber(cleanA); isRawMixed {
			return "Check the total number of equal parts in the numerator first, and keep the denominator unchanged."
		}
		if subInt, errI := strconv.ParseInt(cleanA, 10, 64); errI == nil {
			expRat, expOK := g4ParseRat(strings.TrimSpace(expected))
			if expOK && expRat.IsInt() {
				frMatches := g4LatexFracRe.FindAllStringSubmatch(question, -1)
				if len(frMatches) == 0 {
					frMatches = g4PlainFracGlobalRe.FindAllStringSubmatch(question, -1)
				}
				if len(frMatches) == 2 {
					a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
					d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
					b, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
					d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
					if d1 == d2 && d1 > 0 {
						if subInt == a+b && subInt != expRat.Num().Int64() {
							return fmt.Sprintf("%d counts parts of size 1/%d, not whole units. Keep denominator %d or group every %d parts into 1 whole.", subInt, d1, d1, d1)
						}
						return fmt.Sprintf("Count how many parts of size 1/%d you have altogether, then see how many full wholes (%d/%d each) they make.", d1, d1, d1)
					}
				} else if len(frMatches) >= 1 {
					d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
					if d1 > 0 {
						return fmt.Sprintf("Count how many parts of size 1/%d you have altogether, then see how many full wholes (%d/%d each) they make.", d1, d1, d1)
					}
				}
				return "Add the parts together and see how many full wholes they make."
			}
			return "Include the denominator too so your answer names the size of the parts as a fraction."
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(cleanA)
		if !uOK {
			return ""
		}
		frMatches := g4LatexFracRe.FindAllStringSubmatch(question, -1)
		if len(frMatches) == 2 {
			a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
			d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
			b, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
			d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
			if d1 == d2 && d1 > 0 {
				if strings.Contains(question, "decomposition") || strings.Contains(question, "more ") {
					target := a
					if b > target {
						target = b
					}
					if uDen == d1 && uNum == a+b {
						return fmt.Sprintf("%d/%d is the sum of %d/%d and %d/%d; find the missing part needed to reach %d/%d.", uNum, d1, a, d1, b, d1, target, d1)
					}
					if uDen == 2*d1 && uNum == a+b {
						return fmt.Sprintf("Keep denominator %d unchanged and find the missing part needed to reach %d/%d.", d1, target, d1)
					}
					return fmt.Sprintf("Find how many more parts with denominator %d are needed to reach %d/%d.", d1, target, d1)
				}
				if uDen == 2*d1 && uNum == a+b {
					return fmt.Sprintf("Keep the denominator %d the same — adding %d + %d = %d shrinks every piece into smaller parts.", d1, d1, d1, 2*d1)
				}
				diff := a - b
				if diff < 0 {
					diff = -diff
				}
				if uDen == d1 && uNum == diff && diff != a+b {
					return fmt.Sprintf("Check the operation: combine the numerators by adding while keeping denominator %d unchanged.", d1)
				}
				return fmt.Sprintf("Add only the numerators and keep denominator %d unchanged.", d1)
			}
		} else if len(frMatches) == 3 && strings.Contains(question, "decomposition") {
			total, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
			d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
			p1, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
			d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
			p2, _ := strconv.ParseInt(frMatches[2][1], 10, 64)
			d3, _ := strconv.ParseInt(frMatches[2][2], 10, 64)
			if d1 > 0 && d1 == d2 && d2 == d3 {
				if uDen == d1 && uNum == p1+p2 {
					return fmt.Sprintf("Those known parts add up to %d/%d — now subtract from %d/%d to find the missing part.", p1+p2, d1, total, d1)
				}
				if uDen == d1 && uNum == total+p1+p2 {
					return fmt.Sprintf("Subtract the known parts from %d/%d instead of adding every numerator together.", total, d1)
				}
				if uDen == 2*d1 || uDen == 3*d1 {
					return fmt.Sprintf("Keep denominator %d unchanged and subtract the known parts from %d/%d.", d1, total, d1)
				}
				return fmt.Sprintf("Add the known numerators first, then find how many more parts with denominator %d reach %d/%d.", d1, total, d1)
			}
		}
		return ""

	case "frac.sub.same":
		cleanA := g4StripFracUnit(question, trimmedAns)
		if strings.HasPrefix(cleanA, "-") || strings.HasPrefix(cleanA, "−") {
			return "Subtract the smaller fraction from the larger fraction here, keeping the denominator unchanged."
		}
		if strings.HasSuffix(cleanA, "/0") {
			return "Never subtract the denominators to get 0. Keep the denominator the same because the piece size does not change."
		}
		if _, _, _, isRawMixed := g4ParseRawMixedNumber(cleanA); isRawMixed {
			return "Check the numerators when subtracting fractions with the same denominator, and keep the denominator unchanged."
		}
		if subInt, errI := strconv.ParseInt(cleanA, 10, 64); errI == nil {
			expRat, expOK := g4ParseRat(strings.TrimSpace(expected))
			if expOK && expRat.IsInt() {
				frMatches := g4LatexFracRe.FindAllStringSubmatch(question, -1)
				if len(frMatches) == 0 {
					frMatches = g4PlainFracGlobalRe.FindAllStringSubmatch(question, -1)
				}
				if expRat.Sign() == 0 {
					if len(frMatches) == 2 {
						a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
						d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
						b, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
						d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
						if d1 == d2 && d1 > 0 {
							return fmt.Sprintf("Compare the two fractions: you start with %d/%d and take away %d/%d. How many parts remain?", a, d1, b, d2)
						}
					}
					return "Compare the two fractions you are subtracting. How many parts remain?"
				}
				if len(frMatches) == 2 {
					a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
					d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
					b, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
					d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
					if d1 == d2 && d1 > 0 {
						if subInt == a-b && subInt != expRat.Num().Int64() {
							return fmt.Sprintf("%d counts the remaining parts of size 1/%d, not whole units. Keep denominator %d or group every %d parts into 1 whole.", subInt, d1, d1, d1)
						}
						return fmt.Sprintf("Find how many parts of size 1/%d remain after subtracting, then see how many full wholes (%d/%d each) they make.", d1, d1, d1)
					}
				}
				return "Find how many parts remain after subtracting, then see how many full wholes they make."
			}
			return "Include the denominator too so your answer names the fraction."
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(cleanA)
		if !uOK {
			return ""
		}
		frMatches := g4LatexFracRe.FindAllStringSubmatch(question, -1)
		if len(frMatches) == 2 {
			a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
			d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
			b, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
			d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
			if d1 == d2 && d1 > 0 {
				if uDen == d1 && uNum == a+b {
					if a == b {
						return fmt.Sprintf("%d/%d is the sum (%d + %d = %d). Here both fractions are equal; subtract instead and check what remains after taking away all %d/%d.", uNum, d1, a, b, a+b, a, d1)
					}
					return fmt.Sprintf("%d/%d is the sum (%d + %d = %d). Subtract the smaller numerator from the larger one and keep denominator %d.", uNum, d1, a, b, a+b, d1)
				}
				if uDen == 2*d1 {
					return fmt.Sprintf("Keep denominator %d unchanged instead of adding the denominators.", d1)
				}
				return fmt.Sprintf("Subtract only the numerators and keep denominator %d unchanged.", d1)
			}
		}
		return ""

	case "frac.mult.whole":
		cleanA := g4StripFracUnit(question, trimmedAns)
		if strings.HasPrefix(cleanA, "-") || strings.HasPrefix(cleanA, "−") {
			return "Multiplying positive groups of a fraction gives a positive amount."
		}
		frMatches := g4LatexFracRe.FindAllStringSubmatch(question, -1)
		if len(frMatches) == 0 {
			frMatches = g4PlainFracGlobalRe.FindAllStringSubmatch(question, -1)
		}
		if len(frMatches) == 2 {
			n1, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
			d1, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
			n2, _ := strconv.ParseInt(frMatches[1][1], 10, 64)
			d2, _ := strconv.ParseInt(frMatches[1][2], 10, 64)
			if d1 == d2 && d1 > 0 {
				targetNum := n1
				if n1 == 1 && n2 > 1 {
					targetNum = n2
				}
				if _, _, isFrac := g4ParseSimpleFraction(cleanA); isFrac {
					return fmt.Sprintf("The question asks for the whole number of 1/%d copies that make %d/%d, not the fraction itself.", d1, targetNum, d1)
				}
				if subInt, errI := strconv.ParseInt(cleanA, 10, 64); errI == nil && subInt == d1 {
					return fmt.Sprintf("%d is the denominator (how many equal parts make one whole). Count how many copies of 1/%d make %d/%d.", d1, d1, targetNum, d1)
				}
				return fmt.Sprintf("Count how many copies of 1/%d make %d/%d.", d1, targetNum, d1)
			}
		}
		if len(frMatches) == 1 {
			a, _ := strconv.ParseInt(frMatches[0][1], 10, 64)
			d, _ := strconv.ParseInt(frMatches[0][2], 10, 64)
			cleanedQ := g4PlainFracGlobalRe.ReplaceAllString(g4LatexFracRe.ReplaceAllString(question, " "), " ")
			var whole int64
			for _, tok := range g4StandaloneIntRe.FindAllStringSubmatch(cleanedQ, -1) {
				if v, err := strconv.ParseInt(tok[1], 10, 64); err == nil && v >= 2 && v <= 12 {
					whole = v
					break
				}
			}
			if _, _, _, isRawMixed := g4ParseRawMixedNumber(cleanA); isRawMixed {
				return "Multiplying a whole number by a fraction means repeated groups of that fraction, not sticking the whole number in front as a mixed number."
			}
			if subInt, errI := strconv.ParseInt(cleanA, 10, 64); errI == nil {
				if whole >= 2 && d > 0 && subInt == whole*a {
					return fmt.Sprintf("Keep the denominator %d under your numerator so the answer names the fraction of parts.", d)
				}
				expRat, expOK := g4ParseRat(strings.TrimSpace(expected))
				if expOK && expRat.IsInt() {
					if whole >= 2 && d > 0 {
						partWord := fmt.Sprintf("%d parts", a)
						if a == 1 {
							partWord = "1 part"
						}
						return fmt.Sprintf("Count the total parts of size 1/%d across %d equal groups (%d groups of %s), then see how many full wholes (%d/%d each) they make.", d, whole, whole, partWord, d, d)
					}
					if d > 0 {
						return fmt.Sprintf("Count the total parts of size 1/%d across all equal groups, then see how many full wholes (%d/%d each) they make.", d, d, d)
					}
					return "Count the total parts across all equal groups, then see how many full wholes they make."
				}
				return fmt.Sprintf("Include denominator %d so your answer names the fraction of parts.", d)
			}
			uNum, uDen, uOK := g4ParseSimpleFraction(cleanA)
			if uOK && whole >= 2 && d > 0 {
				if uNum == whole*a && uDen == whole*d {
					return fmt.Sprintf("Multiplying both top and bottom by %d gives %d/%d = %d/%d (still just 1 group!). Multiply only the numerator by %d and keep denominator %d.", whole, uNum, uDen, a, d, whole, d)
				}
				if uDen == d && uNum == whole+a {
					return fmt.Sprintf("There are %d equal groups of %d/%d, so multiply %d by the numerator %d rather than adding %d + %d, and keep denominator %d.", whole, a, d, whole, a, whole, a, d)
				}
				if uNum == a && uDen == whole*d {
					return fmt.Sprintf("Multiply the numerator by %d, not the denominator. Multiplying the denominator shrinks each piece instead of making %d equal groups.", whole, whole)
				}
				return fmt.Sprintf("Multiply the whole number by the numerator and keep denominator %d unchanged.", d)
			}
		}
		return ""

	case "frac.basics.number_line":
		uNum, uDen, uOK := g4ParseSimpleFraction(trimmedAns)
		eNum, eDen, eOK := g4ParseSimpleFraction(strings.TrimSpace(expected))
		if !uOK || !eOK {
			return "Count the equal jumps from 0 to 1 for the denominator, then count jumps from 0 to the marked point for the numerator."
		}
		if m := g4FracNumLineRe.FindStringSubmatch(question); m != nil {
			den, _ := strconv.ParseInt(m[1], 10, 64)
			steps, _ := strconv.ParseInt(m[2], 10, 64)
			dir := m[3]
			// Check counting from 0 on a left-of-1 prompt before off-by-1 so den=3, back=1 gets the exact cause.
			if dir == "left of 1" && uDen == den && uNum == steps && uNum != eNum {
				jumpWord := "jumps"
				if steps == 1 {
					jumpWord = "jump"
				}
				return fmt.Sprintf("%d/%d is %d %s to the right of 0. Here the point sits %d %s to the left of 1 (%d/%d).", uNum, uDen, steps, jumpWord, steps, jumpWord, den, den)
			}
			if uNum == eDen && uDen == eNum {
				return fmt.Sprintf("%d/%d puts the total equal jumps on top. Put the jumps from 0 on top and the %d equal jumps from 0 to 1 on the bottom.", uNum, uDen, den)
			}
			if uDen == den-1 || uDen == den+1 {
				return "Count the equal spaces (jumps) from 0 to 1 carefully rather than counting the tick marks. The denominator is the number of equal jumps from 0 to 1."
			}
			if uDen == eDen && (uNum == eNum-1 || uNum == eNum+1) {
				return fmt.Sprintf("Check your jump count carefully on the %d-part line between 0 and 1.", den)
			}
			return fmt.Sprintf("Count the %d equal jumps from 0 to 1 for the denominator, then count the jumps from 0 to the marked point.", den)
		}
		return ""

	case "frac.basics.equivalent":
		uNum, uDen, uOK := g4ParseSimpleFraction(trimmedAns)
		eNum, eDen, eOK := g4ParseSimpleFraction(strings.TrimSpace(expected))
		if !uOK || !eOK {
			return ""
		}
		// Avoid duplicating grade4GradeAnswer feedback when the value already matches.
		if big.NewRat(uNum, uDen).Cmp(big.NewRat(eNum, eDen)) == 0 {
			return ""
		}
		var a, b, targetDen, mult int64
		if m := g4FracEquivMultRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.ParseInt(m[1], 10, 64)
			b, _ = strconv.ParseInt(m[2], 10, 64)
			mult, _ = strconv.ParseInt(m[3], 10, 64)
			targetDen = b * mult
		} else if m := g4FracEquivDenRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.ParseInt(m[1], 10, 64)
			b, _ = strconv.ParseInt(m[2], 10, 64)
			targetDen, _ = strconv.ParseInt(m[3], 10, 64)
			if b > 0 && targetDen%b == 0 {
				mult = targetDen / b
			}
		} else if m := g4FracEquivDenBeforeRe.FindStringSubmatch(question); m != nil {
			targetDen, _ = strconv.ParseInt(m[1], 10, 64)
			a, _ = strconv.ParseInt(m[2], 10, 64)
			b, _ = strconv.ParseInt(m[3], 10, 64)
			if b > 0 && targetDen%b == 0 {
				mult = targetDen / b
			}
		}
		if b <= 0 || targetDen <= 0 || mult <= 0 {
			return ""
		}
		// Catch both additive misconceptions: adding mult to top and bottom, or adding (targetDen - b) to top.
		if mult > 0 && uNum == a+mult && uDen == b+mult {
			return fmt.Sprintf("Adding %d to top and bottom gives %d/%d, which changes the fraction's size. Multiply both %d and %d by %d instead.", mult, uNum, uDen, a, b, mult)
		}
		if diff := targetDen - b; diff > 0 && uDen == targetDen && uNum == a+diff {
			return fmt.Sprintf("Adding %d to top and bottom gives %d/%d, which changes the shaded amount. Multiply both parts of %d/%d by %d instead.", diff, uNum, uDen, a, b, mult)
		}
		if uDen == targetDen && uNum == a {
			return fmt.Sprintf("The denominator scaled from %d to %d (times %d), yet the numerator stayed %d. Multiply the numerator by %d too.", b, targetDen, mult, a, mult)
		}
		if uNum == eNum && uDen == b {
			return fmt.Sprintf("The numerator scaled to %d (times %d), yet the denominator stayed %d. Multiply the denominator by %d too.", eNum, mult, b, mult)
		}
		return ""

	case "frac.ops.compare":
		if g4ChoiceBlockRe.MatchString(question) {
			lowQ := strings.ToLower(question)
			if strings.Contains(lowQ, "not given") || strings.Contains(lowQ, "unknown") || strings.Contains(lowQ, "neither ") {
				return "Fractions compare actual amounts directly only when both refer to the same-size whole. Do you know the size of both wholes here?"
			}
			if strings.Contains(lowQ, "valid reason comparing") {
				if cue := fractions.Grade4ComparisonReasonCue(g4ChoiceText(question, trimmedAns)); cue != "" {
					return cue
				}
				return "Compare the shaded lengths on two equal strips. Does the reason explain the sign?"
			}
			return "Find each actual amount from its own whole size first, then compare those two measurements."
		}
		cleanCmp := g4CleanComparison(trimmedAns)
		if cleanCmp != "<" && cleanCmp != ">" && cleanCmp != "=" {
			if trimmedAns == "" {
				return ""
			}
			return "Choose one single comparison symbol: <, = or >."
		}
		trimmedAns = cleanCmp
		m := g4FracComparePairRe.FindStringSubmatch(question)
		if m == nil {
			return ""
		}
		aNum, _ := strconv.ParseInt(m[1], 10, 64)
		aDen, _ := strconv.ParseInt(m[2], 10, 64)
		bNum, _ := strconv.ParseInt(m[3], 10, 64)
		bDen, _ := strconv.ParseInt(m[4], 10, 64)
		if aDen <= 0 || bDen <= 0 {
			return ""
		}
		gcd := func(x, y int64) int64 {
			for y != 0 {
				x, y = y, x%y
			}
			if x == 0 {
				return 1
			}
			return x
		}
		lcmDen := (aDen / gcd(aDen, bDen)) * bDen
		straddlesHalf := (aNum*2 < aDen && bNum*2 >= bDen) ||
			(aNum*2 > aDen && bNum*2 <= bDen) ||
			(bNum*2 < bDen && aNum*2 >= aDen) ||
			(bNum*2 > bDen && aNum*2 <= aDen)
		hundredthsHint := func(equal bool) string {
			if aDen == 100 && bDen > 0 && 100%bDen == 0 {
				bH := bNum * (100 / bDen)
				if equal {
					return fmt.Sprintf("Check %d/%d and %d/%d: rewriting %d/%d in hundredths gives %d/100. Now compare %d/100 and %d/100.", aNum, aDen, bNum, bDen, bNum, bDen, bH, aNum, bH)
				}
				return fmt.Sprintf("Rewrite %d/%d in hundredths: %d/%d = %d/100. Now compare %d/100 and %d/100.", bNum, bDen, bNum, bDen, bH, aNum, bH)
			}
			if bDen == 100 && aDen > 0 && 100%aDen == 0 {
				aH := aNum * (100 / aDen)
				if equal {
					return fmt.Sprintf("Check %d/%d and %d/%d: rewriting %d/%d in hundredths gives %d/100. Now compare %d/100 and %d/100.", aNum, aDen, bNum, bDen, aNum, aDen, aH, aH, bNum)
				}
				return fmt.Sprintf("Rewrite %d/%d in hundredths: %d/%d = %d/100. Now compare %d/100 and %d/100.", aNum, aDen, aNum, aDen, aH, aH, bNum)
			}
			return ""
		}
		switch {
		case aNum*bDen == bNum*aDen:
			if h := hundredthsHint(true); h != "" {
				return h
			}
			if aNum*2 == aDen && bNum*2 == bDen {
				return fmt.Sprintf("Compare each fraction to 1/2: double each numerator in %d/%d and %d/%d and compare with its denominator.", aNum, aDen, bNum, bDen)
			}
			return fmt.Sprintf("Try rewriting both with denominator %d and compare the numerators.", lcmDen)
		case aNum == bNum && aDen != bDen:
			pieceWord := "pieces"
			if aNum == 1 {
				pieceWord = "piece"
			}
			return fmt.Sprintf("Both fractions take %d %s. Cutting the same whole into more equal parts makes each piece smaller, so compare piece sizes before choosing <, = or >.", aNum, pieceWord)
		case aDen == bDen && aNum != bNum:
			return fmt.Sprintf("Both fractions have the same denominator (%d), so each piece is the same size. Compare %d and %d directly.", aDen, aNum, bNum)
		case aNum < aDen && bNum >= bDen:
			rel := "is greater than 1 whole"
			if bNum == bDen {
				rel = "equals 1 whole"
			}
			return fmt.Sprintf("Compare against 1 whole: %d/%d is less than 1 whole while %d/%d %s.", aNum, aDen, bNum, bDen, rel)
		case aNum >= aDen && bNum < bDen:
			rel := "is greater than 1 whole"
			if aNum == aDen {
				rel = "equals 1 whole"
			}
			return fmt.Sprintf("Compare against 1 whole: %d/%d %s while %d/%d is less than 1 whole.", aNum, aDen, rel, bNum, bDen)
		case aDen == 100 || bDen == 100:
			if h := hundredthsHint(false); h != "" {
				return h
			}
			return fmt.Sprintf("Rewrite %d/%d and %d/%d with a common denominator (%d) to compare them.", aNum, aDen, bNum, bDen, lcmDen)
		case (aNum*2 == aDen) != (bNum*2 == bDen):
			halfNum, halfDen, otherNum, otherDen := aNum, aDen, bNum, bDen
			if bNum*2 == bDen {
				halfNum, halfDen, otherNum, otherDen = bNum, bDen, aNum, aDen
			}
			if halfNum == 1 && halfDen == 2 {
				return fmt.Sprintf("One amount is already half. On a strip the same size, where would %d/%d land compared with halfway?", otherNum, otherDen)
			}
			return fmt.Sprintf("%d/%d is already equal to half. On a strip the same size, where would %d/%d land compared with halfway?", halfNum, halfDen, otherNum, otherDen)
		case trimmedAns == "=":
			if straddlesHalf {
				return fmt.Sprintf("%d/%d and %d/%d are not equal on the same whole: compare both to 1/2.", aNum, aDen, bNum, bDen)
			}
			return fmt.Sprintf("%d/%d and %d/%d are not equal on the same whole: rewrite both with denominator %d to compare.", aNum, aDen, bNum, bDen, lcmDen)
		default:
			if straddlesHalf {
				return fmt.Sprintf("Compare both fractions to 1/2 on the same whole to order %d/%d and %d/%d.", aNum, aDen, bNum, bDen)
			}
			return fmt.Sprintf("Rewrite %d/%d and %d/%d with denominator %d to compare.", aNum, aDen, bNum, bDen, lcmDen)
		}

	case "arith.add.four_digit":
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "columns need a trade") || strings.Contains(lowQ, "how many columns") || strings.Contains(lowQ, "columns require") {
			return "Check ones, tens and hundreds from right to left. Remember to add any traded 1 into the very next column."
		}
		if strings.Contains(lowQ, "round each") || strings.Contains(lowQ, "about how much") || strings.Contains(lowQ, "estimate") {
			if m := g4AddCommaPairRe.FindStringSubmatch(question); m != nil {
				a, e1 := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
				b, e2 := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
				if e1 == nil && e2 == nil {
					estA := ((a + 50) / 100) * 100
					estB := ((b + 50) / 100) * 100
					if subEst, errS := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", "")); errS == nil && subEst == a+b && subEst != estA+estB {
						return fmt.Sprintf("%s is the exact sum. Round each number to the nearest hundred first, then add the rounded hundreds.", g4FmtInt(subEst))
					}
					return fmt.Sprintf("Check the last two digits of %s and %s to round each number to the nearest hundred first, then add the two rounded hundreds.",
						g4FmtInt(a), g4FmtInt(b))
				}
			}
			return "Round each four-digit number to the nearest hundred first, then add the rounded hundreds."
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err == nil && errE == nil && sub != exp {
			var a, b int
			if m := g4AddCommaPairRe.FindStringSubmatch(question); m != nil {
				a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
				b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
			}
			if a > 0 && b > 0 && a+b == exp {
				diffAB := a - b
				if diffAB < 0 {
					diffAB = -diffAB
				}
				if sub == diffAB {
					return fmt.Sprintf("Check the plus sign: add %s and %s instead of subtracting.", g4FmtInt(a), g4FmtInt(b))
				}
				placeNames := []string{"ones", "tens", "hundreds", "thousands", "ten-thousands", "hundred-thousands"}
				nextPlace := []string{"ten", "hundred", "thousand", "ten-thousand", "hundred-thousand", "million"}
				carry := 0
				pa, pb, pe, ps := a, b, exp, sub
				for col := 0; col < 6; col++ {
					da, db := pa%10, pb%10
					de, ds := pe%10, ps%10
					colSum := da + db + carry
					if ds != de {
						if col == 4 && da == 0 && db == 0 && carry == 1 {
							return "Check the ten-thousands place: the thousands traded 1 ten-thousand."
						}
						if da == 0 && db == 0 && carry == 0 && ds != 0 {
							if col >= 1 {
								return fmt.Sprintf("Check the %s place: the %s did not trade into the %s place.", placeNames[col], placeNames[col-1], placeNames[col])
							}
							return "Check the ones column: both addends end in 0, so what digit belongs in the ones place?"
						}
						if carry == 1 && (da+db)%10 == ds {
							if colSum >= 10 {
								return fmt.Sprintf("Check the %s column: the %s traded 1, so add %d + %d + 1 = %d (write %d and trade 1 %s).",
									placeNames[col], placeNames[col-1], da, db, colSum, colSum%10, nextPlace[col])
							}
							return fmt.Sprintf("Check the %s column: the %s traded 1, so add %d + %d + 1 = %d.",
								placeNames[col], placeNames[col-1], da, db, colSum)
						}
						if colSum >= 10 {
							if carry == 1 {
								return fmt.Sprintf("Check the %s column: %d + %d + 1 traded makes %d (write %d and trade 1 %s).",
									placeNames[col], da, db, colSum, colSum%10, nextPlace[col])
							}
							return fmt.Sprintf("Check the %s column: %d + %d = %d (write %d and trade 1 %s).",
								placeNames[col], da, db, colSum, colSum%10, nextPlace[col])
						}
						if carry == 1 {
							return fmt.Sprintf("Check the %s column including the traded 1 from the %s: %d + %d + 1 = %d.",
								placeNames[col], placeNames[col-1], da, db, colSum)
						}
						return fmt.Sprintf("Check the %s column: %d + %d = %d.", placeNames[col], da, db, colSum)
					}
					carry = colSum / 10
					pa, pb, pe, ps = pa/10, pb/10, pe/10, ps/10
				}
				if ps != pe {
					return "Check the highest place value: your sum has a different number of digits than expected."
				}
			}
		}
		return ""

	case "arith.add.carry":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err == nil && errE == nil && sub != exp {
			if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if a > 0 && b > 0 && a+b == exp {
					onesA, onesB := a%10, b%10
					tensA, tensB := a/10, b/10
					if onesA+onesB >= 10 && sub == exp-10 {
						return fmt.Sprintf("Check the tens column: %d + %d makes %d ones, so trade 10 ones for 1 ten and add that traded ten.", onesA, onesB, onesA+onesB)
					}
					if onesA+onesB >= 10 && sub == (tensA+tensB)*100+(onesA+onesB) {
						return fmt.Sprintf("Write only the ones digit of %d + %d in the ones place and trade 10 ones for 1 ten.", onesA, onesB)
					}
					if onesA+onesB < 10 && sub == exp+10 {
						return fmt.Sprintf("Check the ones column: %d + %d is less than 10, so no extra ten trades into the tens place.", onesA, onesB)
					}
					diffAB := a - b
					if diffAB < 0 {
						diffAB = -diffAB
					}
					if sub == diffAB {
						return fmt.Sprintf("Check the plus sign: add %d and %d instead of subtracting.", a, b)
					}
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.sub.borrow":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err == nil && errE == nil && sub != exp {
			if m := g4SubSinglePairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if a > b && a-b == exp {
					onesA, onesB := a%10, b%10
					tensA, tensB := a/10, b/10
					onesWord := func(n int) string {
						if n == 1 {
							return "1 one"
						}
						return fmt.Sprintf("%d ones", n)
					}
					tensWord := func(n int) string {
						if n == 1 {
							return "1 ten"
						}
						return fmt.Sprintf("%d tens", n)
					}
					coverVerb := func(n int) string {
						if n == 1 {
							return "already covers"
						}
						return "already cover"
					}
					if sub == a+b {
						return fmt.Sprintf("%d is the sum %d + %d. Subtract %d from %d instead.", sub, a, b, b, a)
					}
					isReversal := onesA < onesB && sub == (tensA-tensB)*10+(onesB-onesA)
					isUnreduced := onesA < onesB && sub == exp+10
					if isReversal && isUnreduced {
						return fmt.Sprintf("Check the ones and tens columns: %s cannot cover %s, so trade 1 ten into the ones (reducing %s by 1) before subtracting.", onesWord(onesA), onesWord(onesB), tensWord(tensA))
					}
					if isReversal {
						return fmt.Sprintf("Check the ones column: can %s cover %s? Trade 1 ten for 10 ones first instead of subtracting %d - %d.", onesWord(onesA), onesWord(onesB), onesB, onesA)
					}
					if isUnreduced {
						return fmt.Sprintf("Check the ones and tens columns: %d is less than %d, so trading 1 ten into the ones reduces %s by 1.", onesA, onesB, tensWord(tensA))
					}
					if onesA >= onesB && sub == exp-10 {
						return fmt.Sprintf("Check the ones column: %s %s %s, so no trade from the tens is needed.", onesWord(onesA), coverVerb(onesA), onesWord(onesB))
					}
					if sub >= 0 {
						if sub > a {
							return fmt.Sprintf("Can taking away %d from %d leave more than %d? Check whether the ones column needs a trade from the tens first.", b, a, a)
						}
						if onesA == onesB && sub%10 != 0 {
							return fmt.Sprintf("Both numbers have %d in the ones place, so no trade from the tens is needed. What digit belongs in the ones place when you subtract %d from %d?", onesA, onesB, onesA)
						}
						if onesA >= onesB {
							if sub%10 == exp%10 && sub/10 != exp/10 {
								return fmt.Sprintf("The ones digit matches and %s %s %s (no trade needed). Recheck the tens column (%s minus %s).", onesWord(onesA), coverVerb(onesA), onesWord(onesB), tensWord(tensA), tensWord(tensB))
							}
							if exp >= 10 && sub >= 10 && sub/10 == exp/10 && sub%10 != exp%10 {
								return fmt.Sprintf("The tens digit matches and %s %s %s (no trade needed). Recheck the ones column (%d minus %d).", onesWord(onesA), coverVerb(onesA), onesWord(onesB), onesA, onesB)
							}
							return fmt.Sprintf("Check the ones column first: %s %s %s, so subtract ones and tens without trading.", onesWord(onesA), coverVerb(onesA), onesWord(onesB))
						}
						if sub%10 == exp%10 && sub/10 != exp/10 {
							return fmt.Sprintf("The ones digit matches. After trading 1 ten from %s into the ones, recheck the tens column.", tensWord(tensA))
						}
						if exp >= 10 && sub >= 10 && sub/10 == exp/10 && sub%10 != exp%10 {
							return fmt.Sprintf("The tens digit matches after trading 1 ten into the ones. Recheck the ones column (%d minus %d).", onesA+10, onesB)
						}
						return fmt.Sprintf("Check the ones column first: %s cannot cover %s, so trade 1 ten for 10 ones (reducing %s by 1) before subtracting.", onesWord(onesA), onesWord(onesB), tensWord(tensA))
					}
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.add.triple":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				diff := a - b
				if diff < 0 {
					diff = -diff
				}
				if sub == diff && diff != exp {
					return fmt.Sprintf("%d is the difference between %d and %d. Check the plus sign and add place by place from ones to hundreds.", sub, a, b)
				}
				if sub%10 == exp%10 && (sub/10)%10 != (exp/10)%10 {
					c1 := (a%10 + b%10) / 10
					ta, tb := (a/10)%10, (b/10)%10
					tensWord := func(n int) string {
						if n == 1 {
							return "1 ten"
						}
						return fmt.Sprintf("%d tens", n)
					}
					if c1 > 0 {
						return fmt.Sprintf("The ones digit (%d) matches. Check the tens column including the traded ten: %s + %s + 1 ten.", exp%10, tensWord(ta), tensWord(tb))
					}
					return fmt.Sprintf("The ones digit (%d) matches. Check the tens column: %s + %s.", exp%10, tensWord(ta), tensWord(tb))
				}
				if sub%100 == exp%100 && sub/100 != exp/100 {
					return fmt.Sprintf("The tens and ones (%02d) match. Check the hundreds column and any traded hundred.", exp%100)
				}
				if sub%10 != exp%10 {
					return fmt.Sprintf("Start in the ones column: check %d + %d and trade 10 ones for 1 ten if needed.", a%10, b%10)
				}
			}
		}
		return ""

	case "arith.factor.even_odd":
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "sum ") {
			return "Check the ones digits (or leftover singles) of both addends: two single leftovers pair up to make an even sum, while one leftover stays odd."
		}
		if strings.Contains(lowQ, " x ") {
			return "Check whether either factor is even: one even factor lets all objects pair up cleanly, so a product is odd only when both factors are odd."
		}
		return "Look only at the ones digit: even numbers end in 0, 2, 4, 6 or 8 (0 left over), and odd numbers end in 1, 3, 5, 7 or 9 (1 left over)."

	case "arith.factor.find":
		if g4ChoiceBlockRe.MatchString(question) {
			if cue := g4FactorChoiceCue(question, answer); cue != "" {
				return cue
			}
			if strings.Contains(question, "NOT a factor") {
				return "Check which choice does NOT divide evenly: a number that divides evenly with nothing left over is a factor, and this question asks which number is NOT a factor."
			}
			if strings.Contains(question, "Which number is") || strings.HasPrefix(question, "Is ") {
				return "Check whether the number divides evenly with nothing left over."
			}
			return ""
		}
		if m := g4StandaloneIntRe.FindStringSubmatch(question); m != nil {
			n, _ := strconv.Atoi(m[1])
			if n >= 2 {
				gotNums, hasDup, ok := g4ParseFactorList(answer)
				if !ok || len(gotNums) == 0 {
					return ""
				}
				// Describe the list only when every entry supports the pattern.
				allMultiples := len(gotNums) > 1 && !hasDup
				for _, v := range gotNums {
					if v%n != 0 {
						allMultiples = false
						break
					}
				}
				if allMultiples {
					return fmt.Sprintf("These numbers are multiples of %d. Skip-counting by %d gives multiples. Which numbers divide %d evenly?", n, n, n)
				}
				gotSet := make(map[int]bool, len(gotNums))
				for _, v := range gotNums {
					gotSet[v] = true
					if v > n {
						return fmt.Sprintf("%d is larger than %d (a factor of %d cannot be larger than %d). Test factor pairs from 1 upward.", v, n, n, n)
					}
					if n%v != 0 {
						return fmt.Sprintf("%d does not divide %d evenly with 0 remainder. Test whole numbers from 1 upward and keep only exact factor pairs.", v, n)
					}
				}
				if hasDup {
					return ""
				}
				if !gotSet[1] || !gotSet[n] {
					return fmt.Sprintf("Remember to include both 1 and %d: 1 x %d is always the first factor pair.", n, n)
				}
				for _, v := range gotNums {
					if !gotSet[n/v] {
						return fmt.Sprintf("Every working divisor gives a factor pair: check the partner of %d when multiplying to make %d.", v, n)
					}
				}
				return fmt.Sprintf("Keep testing whole numbers from 1 upward until the factor pairs meet so no factor of %d is missed.", n)
			}
		}
		return ""

	case "arith.factor.multiple":
		stemLow := strings.ToLower(strings.SplitN(question, "\n\nA)", 2)[0])
		if g4ChoiceBlockRe.MatchString(question) {
			if cue := g4FactorChoiceCue(question, answer); cue != "" {
				return cue
			}
			if strings.Contains(stemLow, "multiple of") && !strings.Contains(stemLow, "not a multiple") && !strings.Contains(stemLow, "factor") {
				return "A positive multiple comes from skip-counting by the number (multiplying by 1, 2, 3 and onward) so it divides evenly with 0 remainder."
			}
			if strings.Contains(stemLow, "factor of") && !strings.Contains(stemLow, "multiple") {
				return "A factor divides the number evenly. To find positive multiples, skip-count by the number starting with the number itself."
			}
			return "Factors divide a number evenly. To find positive multiples, skip-count by the number starting with the number itself."
		}
		sub, errS := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		nums := g4CommaNumsRe.FindAllString(question, -1)
		if errS == nil && errE == nil && len(nums) >= 2 {
			m, _ := strconv.Atoi(nums[0])
			n, _ := strconv.Atoi(nums[1])
			if m > 0 && n > 0 {
				if sub > 0 && sub < m && m%sub == 0 && sub < n {
					return fmt.Sprintf("%d is a factor of %d. To find a multiple, skip-count by %d. Where do you first reach or pass %d?", sub, m, m, n)
				}
				if sub < n {
					return fmt.Sprintf("%d is less than %d. The question asks for a multiple of %d that is greater than or equal to %d.", sub, n, m, n)
				}
				if sub%m != 0 {
					return fmt.Sprintf("%d is not a multiple of %d. Skip-count by %d until you land at or just above %d.", sub, m, m, n)
				}
				if sub > exp && n%m == 0 {
					return fmt.Sprintf("%d is a multiple of %d, yet check whether %d itself is already an exact multiple of %d.", sub, m, n, m)
				}
				if sub > exp {
					return fmt.Sprintf("%d is a multiple of %d, yet there is a smaller multiple of %d that is already at least %d.", sub, m, m, n)
				}
				return fmt.Sprintf("Skip-count by %d to find the first multiple at or above %d.", m, n)
			}
		}
		return "Skip-count by the given number to find the smallest multiple at or above the target."

	case "arith.factor.prime", "arith.factor.composite":
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "zero prime") {
			return "Check every number in the set: 1 is neither prime nor composite; 2 is prime (the only even prime); composite numbers have a factor pair beyond 1 and themselves."
		}
		if strings.Contains(lowQ, "only prime") {
			return "Every number in the list must have exactly two distinct factors (1 and itself). Watch out for 1 (not prime) and odd composites with a hidden factor pair."
		}
		if strings.Contains(lowQ, "only composite") {
			return "Every number in the list must have a factor pair with both factors greater than 1. Watch out for 1 (neither prime nor composite) and prime numbers like 2."
		}
		if strings.Contains(lowQ, "not a prime") || strings.Contains(lowQ, "proves that") || strings.Contains(lowQ, "not divisible by 2 or 3") {
			return "Check the multiplication carefully: a composite number equals a x b with both factors greater than 1, while a prime has only 1 and itself (test small prime divisors like 3, 5 and 7)."
		}
		return "A prime number has exactly two distinct factors (1 and itself), while a composite number has a factor pair with both factors greater than 1. Test small divisors like 2, 3, 5 and 7 even for odd numbers."

	case "arith.factor.divisibility":
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "divisible by 6") {
			return "A number is divisible by 6 only when it passes both tests: it must be even (divisible by 2) and its digit sum must be divisible by 3."
		}
		if strings.Contains(lowQ, "missing middle digit") {
			if sub, errS := strconv.Atoi(trimmedAns); errS == nil && (sub < 0 || sub > 9) {
				return "Enter a single digit from 0 to 9 for the missing middle place."
			}
			return "For divisibility by 9, add all three digits together: choose the middle digit so the total digit sum lands on a multiple of 9."
		}
		return "Check only the ones digit: divisible by 2 ends in 0, 2, 4, 6 or 8; divisible by 5 ends in 0 or 5; divisible by 10 ends in 0."

	case "arith.mult.triple":
		cleanT, _ := g4StripMultStoryUnit(question, trimmedAns)
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanT, ",", ""))
		if err != nil {
			return ""
		}
		var n1, n2 int
		if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
			n1, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			n2, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		} else if nums := g4CommaNumsRe.FindAllString(question, -1); len(nums) >= 2 {
			n1, _ = strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			n2, _ = strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
		}
		a, b := n1, n2
		if b > a {
			a, b = b, a
		}
		if a < 100 || b < 2 || b > 9 || sub == a*b {
			return ""
		}
		if sub == a+b {
			return fmt.Sprintf("This problem asks for %d equal groups of %d (multiplication), not %d + %d.", b, a, a, b)
		}
		// Check collapsed interior zeros (both full strip like 3,007 -> 37 and single zero strip like 3,007 -> 307 or 2,045 -> 245).
		aStr := strconv.Itoa(a)
		if strings.Contains(aStr[1:len(aStr)-1], "0") {
			collapsedFull, _ := strconv.Atoi(strings.ReplaceAll(aStr, "0", ""))
			collapsedOne, _ := strconv.Atoi(strings.Replace(aStr, "0", "", 1))
			if (collapsedFull > 0 && collapsedFull != a && sub == collapsedFull*b) ||
				(collapsedOne > 0 && collapsedOne != a && sub == collapsedOne*b) {
				if a >= 1000 {
					th := a / 1000
					unit := "thousands"
					if th == 1 {
						unit = "thousand"
					}
					return fmt.Sprintf("Check what each digit stands for in %s: the zero holds a place, so the leading digit %d stands for %d %s (%d).", g4FmtInt(a), th, th, unit, th*1000)
				}
				h := a / 100
				o := a % 10
				hUnit := "hundreds"
				if h == 1 {
					hUnit = "hundred"
				}
				oUnit := "ones"
				if o == 1 {
					oUnit = "one"
				}
				return fmt.Sprintf("Check what each digit stands for in %d: the left %d means %d %s (%d), the 0 holds the tens place and the right %d means %d %s.", a, h, h, hUnit, h*100, o, o, oUnit)
			}
			// Check dropped carry into a 0 column (e.g., 308 x 6 -> 1,808 where 8 x 6 = 48 trades 4 tens into the 0 tens place).
			if a < 1000 && (a/10)%10 == 0 && (a%10)*b >= 10 {
				droppedCarry := (a/100)*100*b + ((a % 10) * b % 10)
				if sub == droppedCarry {
					onesProd := (a % 10) * b
					tensCarry := onesProd / 10
					tenWord := "tens"
					if tensCarry == 1 {
						tenWord = "ten"
					}
					return fmt.Sprintf("Check the trade from the ones column: %d x %d = %d gives %d %s to place into the 0 tens column, not 0.", a%10, b, onesProd, tensCarry, tenWord)
				}
				concatZero, errCZ := strconv.Atoi(fmt.Sprintf("%d0%d", (a/100)*b, (a%10)*b))
				if errCZ == nil && sub == concatZero {
					return fmt.Sprintf("When %d x %d = %d trades into the 0 tens place, write the tens digit in that tens place instead of placing an extra 0 in front of it.", a%10, b, (a%10)*b)
				}
			}
			if a >= 1000 && (a/10)%10 == 0 && (a%10)*b >= 10 {
				droppedCarry := (a/100)*100*b + ((a % 10) * b % 10)
				if sub == droppedCarry {
					onesProd := (a % 10) * b
					tensCarry := onesProd / 10
					tenWord := "tens"
					if tensCarry == 1 {
						tenWord = "ten"
					}
					return fmt.Sprintf("Check the trade from the ones column: %d x %d = %d sends %d %s into the 0 tens column.", a%10, b, onesProd, tensCarry, tenWord)
				}
			}
			if a >= 1000 && (a/100)%10 == 0 && ((a/10)%10)*b+((a%10)*b)/10 >= 10 {
				tensCarry := (((a/10)%10)*b + ((a%10)*b)/10) / 10
				droppedH := (a/1000)*1000*b + (((a % 100) * b) % 100)
				if sub == droppedH {
					hWord := "hundreds move"
					if tensCarry == 1 {
						hWord = "hundred moves"
					}
					return fmt.Sprintf("Check the trade from the tens column: %d %s into the 0 hundreds column instead of staying 0.", tensCarry, hWord)
				}
			}
		}
		leadPlace := 100
		leadName := "hundreds"
		if a >= 1000 {
			leadPlace = 1000
			leadName = "thousands"
		}
		leadVal := (a / leadPlace) * leadPlace
		rest := a - leadVal
		if sub == leadVal*b {
			return fmt.Sprintf("%d is only %d x %d (the %s part). Still multiply and add the remaining %d x %d.", sub, leadVal, b, leadName, rest, b)
		}
		if rest > 0 && sub == leadVal*b+rest {
			return fmt.Sprintf("Check every place value: %d multiplies the remaining %d as well, not only the %d.", b, rest, leadVal)
		}
		if rest > 0 && sub == (leadVal/10)*b+rest*b {
			return fmt.Sprintf("Check the %s partial product: %s x %d keeps its place-value zeros.", leadName, g4FmtInt(leadVal), b)
		}
		if a%10 > 0 && sub == (a-a%10)*b {
			return fmt.Sprintf("Remember to include the ones partial product (%d x %d) and add it to the total.", a%10, b)
		}
		// General carry misses in 3- or 4-digit x 1-digit multiplication.
		onesCarry := ((a % 10) * b) / 10
		tensProd := ((a/10)%10)*b + onesCarry
		tensCarry := tensProd / 10
		hundProd := ((a/100)%10)*b + tensCarry
		hundCarry := hundProd / 10
		if onesCarry > 0 && sub == a*b-onesCarry*10 {
			return fmt.Sprintf("Check the tens column: %d x %d = %d trades %d into the tens place.", a%10, b, (a%10)*b, onesCarry)
		}
		if tensCarry > 0 && sub == a*b-tensCarry*100 {
			return fmt.Sprintf("Check the hundreds column: the tens column traded %d into the hundreds place.", tensCarry)
		}
		if a >= 1000 && hundCarry > 0 && sub == a*b-hundCarry*1000 {
			return fmt.Sprintf("Check the thousands column: the hundreds column traded %d into the thousands place.", hundCarry)
		}
		if onesCarry > 0 && tensCarry > 0 && sub == a*b-onesCarry*10-tensCarry*100 {
			return "Check your trades from right to left: remember to add each traded amount into the next place."
		}
		return g4DiagnoseFallback(gradingType, expected, cleanT)

	case "arith.mult.two_by_two", "arith.mult.area_model":
		cleanM, _ := g4StripMultStoryUnit(question, trimmedAns)
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanM, ",", ""))
		if err == nil {
			var a, b int
			if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
				a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
				b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
			} else if nums := g4CommaNumsRe.FindAllString(question, -1); len(nums) >= 2 {
				a, _ = strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
				b, _ = strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
			}
			if strings.Contains(question, "What number goes in") {
				expVal, expErr := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
				tensCount := strings.Count(strings.ToLower(question), "tens part")
				if expErr == nil && sub > 0 && sub != expVal {
					if expVal >= 10 && tensCount == 2 && expVal%100 == 0 && (sub == expVal/10 || sub == expVal/100) {
						return "Check the place value of the factors in that box: multiplying tens includes the place-value zeros (not just the front digits)."
					}
					if expVal >= 10 && tensCount == 1 && expVal%10 == 0 && sub == expVal/10 {
						return "Check the place value of the factors in that box: multiplying by tens keeps the place-value zero (not just the front digits)."
					}
					if a >= 11 && b >= 11 && a < 100 && b < 100 {
						aT, aO := (a/10)*10, a%10
						bT, bO := (b/10)*10, b%10
						if sub == a*b {
							return fmt.Sprintf("%d is the full product %d x %d. Enter only the single box asked for in the question.", sub, a, b)
						}
						if sub == aT*bT || sub == aT*bO || sub == aO*bT || sub == aO*bO {
							return "That matches a different box of the area model. Check which part of each factor belongs in the requested box."
						}
						if sub == a*bO || sub == a*bT || sub == aT*b || sub == aO*b {
							return "Split BOTH factors into tens and ones first, then multiply only the two requested parts."
						}
						if sub == aT+bT || sub == aT+bO || sub == aO+bT || sub == aO+bO {
							return "Multiply the two parts for that box rather than adding them."
						}
					}
				}
				return g4DiagnoseFallback(gradingType, expected, cleanM)
			}
			if strings.Contains(question, "Round each factor") {
				if a >= 11 && b >= 11 && a < 100 && b < 100 {
					rA := ((a + 5) / 10) * 10
					rB := ((b + 5) / 10) * 10
					est := rA * rB
					if sub == est {
						return ""
					}
					if sub == a*b && sub != est {
						return fmt.Sprintf("%d is the exact product. Here round each factor to the nearest ten first (%d -> %d and %d -> %d), then multiply the rounded tens.", sub, a, rA, b, rB)
					}
					if est%100 == 0 && (sub == est/10 || sub == est/100) {
						return "Check the place-value zeros when multiplying rounded tens: tens times tens make hundreds."
					}
					if sub == rA+rB || sub == a+b {
						return "Multiply the two rounded tens to estimate equal groups rather than adding them."
					}
					if sub == rA*b || sub == a*rB {
						return "Round BOTH factors to the nearest ten before multiplying."
					}
					flA, ceA := (a/10)*10, ((a/10)+1)*10
					flB, ceB := (b/10)*10, ((b/10)+1)*10
					if sub == flA*rB || sub == ceA*rB || sub == rA*flB || sub == rA*ceB || sub == flA*flB || sub == ceA*ceB || sub == flA*ceB || sub == ceA*flB {
						return "Check each factor's ones digit when rounding to the nearest ten (0 to 4 rounds down, 5 to 9 rounds up)."
					}
				}
				return g4DiagnoseFallback(gradingType, expected, cleanM)
			}
			if a >= 11 && b >= 11 && a < 100 && b < 100 && a%10 != 0 && b%10 != 0 {
				aT, aO := (a/10)*10, a%10
				bT, bO := (b/10)*10, b%10
				onlyCorners := aT*bT + aO*bO
				droppedTensZero := (aT*bT)/10 + aT*bO + aO*bT + aO*bO
				missingTensRowZeroA := a*bO + a*(b/10)
				missingTensRowZeroB := b*aO + b*(a/10)
				if onlyCorners == droppedTensZero && sub == onlyCorners {
					return fmt.Sprintf("Check all four partial products: %d x %d = %d (tens times tens make hundreds), plus both cross-boxes %d x %d and %d x %d.", aT, bT, aT*bT, aT, bO, aO, bT)
				}
				if sub == onlyCorners {
					return fmt.Sprintf("%d equals %d + %d (tens x tens plus ones x ones). Check the two cross-boxes: %d x %d and %d x %d.", sub, aT*bT, aO*bO, aT, bO, aO, bT)
				}
				if sub == droppedTensZero {
					return fmt.Sprintf("Check the tens x tens box: %d x %d is %d (tens times tens make hundreds), not %d.", aT, bT, aT*bT, (aT*bT)/10)
				}
				tensWord := func(t int) string {
					if t == 1 {
						return "1 ten"
					}
					return fmt.Sprintf("%d tens", t)
				}
				if sub == missingTensRowZeroA {
					return fmt.Sprintf("Check the tens-digit row: multiplying by %s means multiplying by %d (keep the place-value 0), not by %d.", tensWord(b/10), bT, b/10)
				}
				if sub == missingTensRowZeroB {
					return fmt.Sprintf("Check the tens-digit row: multiplying by %s means multiplying by %d (keep the place-value 0), not by %d.", tensWord(a/10), aT, a/10)
				}
				if sub == a+b {
					return fmt.Sprintf("%d is %d + %d. This problem calls for multiplication (%d x %d), not addition.", sub, a, b, a, b)
				}
				if sub == a*b-aT*bO || sub == a*b-aO*bT {
					return fmt.Sprintf("Make sure all four partial products are included: %d x %d, %d x %d, %d x %d and %d x %d.", aT, bT, aO, bT, aT, bO, aO, bO)
				}
				if sub == a*b-aO*bO {
					return fmt.Sprintf("Remember to include the ones x ones partial product (%d x %d) in your total.", aO, bO)
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, cleanM)

	case "arith.div.partial_quotients":
		cleanPQ := g4CleanMath(trimmedAns)
		lowQ := strings.ToLower(question)
		if (strings.Contains(lowQ, "whole-number quotient") || strings.Contains(lowQ, "total groups")) && g4QuotRemRe.MatchString(cleanPQ) {
			return "Write only the whole-number quotient (without R or the remainder)."
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanPQ, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil || sub == exp {
			return ""
		}
		nums := g4CommaNumsRe.FindAllString(question, -1)
		if strings.Contains(lowQ, "left to divide") && len(nums) >= 3 {
			dividend, _ := strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			groups, _ := strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
			div, _ := strconv.Atoi(strings.ReplaceAll(nums[2], ",", ""))
			removed := groups * div
			if sub == removed {
				return fmt.Sprintf("%d is the amount taken out (%d x %d), not what is left to divide. Subtract %d from %d.", removed, groups, div, removed, dividend)
			}
			if sub == groups {
				return fmt.Sprintf("%d is the number of groups taken out. First find %d x %d, then subtract from %d.", groups, groups, div, dividend)
			}
			if sub == dividend+removed {
				return fmt.Sprintf("%d adds instead of subtracting. Taking out %d groups of %d decreases %d.", sub, groups, div, dividend)
			}
			return g4DiagnoseFallback(gradingType, expected, cleanPQ)
		}
		if len(nums) >= 2 {
			dividend, _ := strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			div, _ := strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
			if div > 0 && dividend >= div {
				q := dividend / div
				rem := dividend % div
				tensChunk := (q / 10) * 10
				onesChunk := q % 10
				if strings.Contains(lowQ, "remainder") {
					if sub < 0 {
						return fmt.Sprintf("A remainder cannot be negative. Find how many are left over after taking out all full groups of %d from %d.", div, dividend)
					}
					if sub == q && sub != exp {
						return fmt.Sprintf("%d is the whole-number quotient (number of full groups), not the leftover remainder.", q)
					}
					if tensChunk > 0 && sub == dividend-tensChunk*div {
						return fmt.Sprintf("%d is what remained after the first %d groups of %d. Keep taking out full groups of %d until less than %d is left.", sub, tensChunk, div, div, div)
					}
					if sub >= div {
						return fmt.Sprintf("A remainder must be smaller than %d (another group of %d still fits).", div, div)
					}
					return fmt.Sprintf("Check how many are left over after subtracting all full groups of %d from %d.", div, dividend)
				}
				hasFirstStep := strings.Contains(lowQ, "first take away")
				firstGroups := 0
				if hasFirstStep && len(nums) >= 3 {
					firstGroups, _ = strconv.Atoi(strings.ReplaceAll(nums[2], ",", ""))
				}
				if tensChunk > 0 && sub == tensChunk {
					return fmt.Sprintf("%d is only the first tens chunk (%d x %d = %d). Keep dividing what is left and add the partial quotients.", tensChunk, tensChunk, div, tensChunk*div)
				}
				if tensChunk > 0 && onesChunk > 0 && sub == onesChunk && sub == rem {
					if hasFirstStep && firstGroups > 0 {
						return fmt.Sprintf("Are you counting full groups or leftovers? Combine the %d groups already taken out with any more full groups of %d.", firstGroups, div)
					}
					return fmt.Sprintf("Are you counting full groups or leftovers? Try taking out a friendly tens chunk of %d, then combine all the full groups.", div)
				}
				if tensChunk > 0 && onesChunk > 0 && sub == onesChunk {
					if hasFirstStep && firstGroups > 0 && firstGroups == tensChunk {
						return fmt.Sprintf("The problem already took out %d groups of %d first. Combine those %d groups with any extra full groups of %d from what is left.", firstGroups, div, firstGroups, div)
					}
					grpWord := "groups"
					if sub == 1 {
						grpWord = "group"
					}
					return fmt.Sprintf("%d %s of %d is %d, which leaves more full groups of %d in %d. Try taking out a friendly tens chunk of %d and combine all the full groups.", sub, grpWord, div, sub*div, div, dividend, div)
				}
				if sub == rem && sub != exp {
					return fmt.Sprintf("%d is the leftover remainder, not the whole-number quotient.", rem)
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, cleanPQ)

	case "arith.div.long":
		if strings.Contains(strings.TrimSpace(expected), " R ") {
			expM := g4QuotRemRe.FindStringSubmatch(strings.TrimSpace(expected))
			m := g4DivByPairRe.FindStringSubmatch(question)
			if expM == nil || m == nil {
				return ""
			}
			expQ, _ := strconv.Atoi(strings.ReplaceAll(expM[1], ",", ""))
			expR, _ := strconv.Atoi(expM[2])
			a, _ := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			b, _ := strconv.Atoi(m[2])
			if a < 100 || b < 2 || expQ*b+expR != a {
				return ""
			}
			cleanAns := g4CleanMath(trimmedAns)
			if uM := g4QuotRemRe.FindStringSubmatch(cleanAns); uM != nil {
				uq, errQ := strconv.Atoi(strings.ReplaceAll(uM[1], ",", ""))
				ur, errR := strconv.Atoi(uM[2])
				if errQ == nil && errR == nil {
					recomp, recompOK := g4Recompose(uq, b, ur)
					if ur >= b && recompOK && recomp == a {
						return fmt.Sprintf("The remainder %d is at least the divisor %d — another group of %d still fits!", ur, b, b)
					}
					expStr := strconv.Itoa(expQ)
					if ur < b && recompOK && len(expStr) >= 3 && strings.Contains(expStr[1:len(expStr)-1], "0") {
						colFull, _ := strconv.Atoi(strings.ReplaceAll(expStr, "0", ""))
						colOne, _ := strconv.Atoi(strings.Replace(expStr, "0", "", 1))
						if (colFull > 0 && colFull != expQ && uq == colFull) || (colOne > 0 && colOne != expQ && uq == colOne) {
							chunkSize := 10
							if len(expStr) == 4 && expStr[1] == '0' {
								chunkSize = 100
							}
							return fmt.Sprintf("%d x %d + %d equals %d, not %d. Check whether a 0 belongs in the quotient when what is left is too small to make a full chunk in that place (like %d groups of %d).", uq, b, ur, recomp, a, chunkSize, b)
						}
					}
					if uq == expQ && ur != expR {
						if ur >= b {
							return fmt.Sprintf("%s groups of %d use %s. How much is left from %s? A remainder must be smaller than %d.", g4FmtInt(expQ), b, g4FmtInt(expQ*b), g4FmtInt(a), b)
						}
						return fmt.Sprintf("%s x %d equals %s, so subtract %s - %s to find the remainder.", g4FmtInt(expQ), b, g4FmtInt(expQ*b), g4FmtInt(a), g4FmtInt(expQ*b))
					}
					if ur >= b {
						if !recompOK {
							return fmt.Sprintf("A remainder must be smaller than %d.", b)
						}
						return fmt.Sprintf("Check %s x %d + %d = %s against %s — and remember a remainder must be smaller than %d.", g4FmtInt(uq), b, ur, g4FmtInt(recomp), g4FmtInt(a), b)
					}
					leadPlace := 100
					leadName := "hundreds"
					if expQ >= 1000 {
						leadPlace = 1000
						leadName = "thousands"
					}
					leadVal := (expQ / leadPlace) * leadPlace
					if leadVal > 0 && uq == leadVal && uq != expQ {
						remChunk := a - leadVal*b
						return fmt.Sprintf("%s accounts only for the %s chunk (%s x %d = %s). Keep dividing the remaining %s by %d.", g4FmtInt(uq), leadName, g4FmtInt(leadVal), b, g4FmtInt(leadVal*b), g4FmtInt(remChunk), b)
					}
					if recompOK && recomp != a {
						return fmt.Sprintf("Check your division: %s x %d + %d = %s, not %s.", g4FmtInt(uq), b, ur, g4FmtInt(recomp), g4FmtInt(a))
					}
				}
				return ""
			}
			if uInt, err := strconv.Atoi(strings.ReplaceAll(cleanAns, ",", "")); err == nil && uInt == expQ {
				return fmt.Sprintf("%d x %d equals %d, not %d — find how much is left over and include the remainder using the letter R.", expQ, b, expQ*b, a)
			}
			return ""
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil {
			return ""
		}
		var a, b int
		if m := g4DivPairRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		} else if nums := g4CommaNumsRe.FindAllString(question, -1); len(nums) >= 2 {
			n1, _ := strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			n2, _ := strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
			a, b = n1, n2
			if b > a {
				a, b = b, a
			}
		}
		if a < 100 || b < 2 || a/b != exp {
			return ""
		}
		if sub == a*b {
			return fmt.Sprintf("This problem divides %d by %d instead of multiplying %d x %d.", a, b, a, b)
		}
		if sub == a-b {
			return fmt.Sprintf("Check the operation: divide %d by %d instead of subtracting %d - %d.", a, b, a, b)
		}
		if sub == a+b {
			return fmt.Sprintf("Check the operation: divide %s by %d instead of adding %s + %d.", g4FmtInt(a), b, g4FmtInt(a), b)
		}
		expStr := strconv.Itoa(exp)
		if len(expStr) >= 3 && strings.Contains(expStr[1:len(expStr)-1], "0") {
			colFull, _ := strconv.Atoi(strings.ReplaceAll(expStr, "0", ""))
			colOne, _ := strconv.Atoi(strings.Replace(expStr, "0", "", 1))
			if (colFull > 0 && colFull != exp && sub == colFull) || (colOne > 0 && colOne != exp && sub == colOne) {
				chunkSize := 10
				if len(expStr) == 4 && expStr[1] == '0' {
					chunkSize = 100
				}
				return fmt.Sprintf("%d x %d equals %d, not %d. Check whether a 0 belongs in the quotient when what is left is too small to make a full chunk in that place (like %d groups of %d).", sub, b, sub*b, a, chunkSize, b)
			}
		}
		leadPlace := 100
		leadName := "hundreds"
		if exp >= 1000 {
			leadPlace = 1000
			leadName = "thousands"
		}
		leadVal := (exp / leadPlace) * leadPlace
		if leadVal > 0 && sub == leadVal && sub != exp {
			rem := a - leadVal*b
			return fmt.Sprintf("%d accounts only for the %s chunk (%d x %d = %d). Keep dividing the remaining %d by %d.", sub, leadName, leadVal, b, leadVal*b, rem, b)
		}
		if exp >= 100 && exp%10 != 0 && sub == (exp/10)*10 {
			rem := a - sub*b
			return fmt.Sprintf("%s accounts for the larger chunks (%s x %d = %s). Keep dividing the remaining %d by %d.", g4FmtInt(sub), g4FmtInt(sub), b, g4FmtInt(sub*b), rem, b)
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "frac.mixed.add", "frac.mixed.sub":
		m := g4MixedPairRe.FindStringSubmatch(question)
		if m == nil {
			return ""
		}
		w1, _ := strconv.ParseInt(m[1], 10, 64)
		n1, _ := strconv.ParseInt(m[2], 10, 64)
		d, _ := strconv.ParseInt(m[3], 10, 64)
		op := m[4]
		w2, _ := strconv.ParseInt(m[5], 10, 64)
		n2, _ := strconv.ParseInt(m[6], 10, 64)
		if d <= 0 {
			return ""
		}
		wholeWord := func(v int64) string {
			if v == 1 {
				return "1 whole"
			}
			return fmt.Sprintf("%d wholes", v)
		}
		uw, un, ud, isRawMixed := g4ParseRawMixedNumber(trimmedAns)
		if op == "+" {
			if isRawMixed {
				if uw == w1+w2 && un == n1+n2 && ud == 2*d {
					return fmt.Sprintf("Check the denominator: each piece is 1/%d of 1 whole, so the denominator stays %d (do not add %d + %d).", d, d, d, d)
				}
				if n1+n2 > d && uw == w1+w2 && big.NewRat(un, ud).Cmp(big.NewRat((n1+n2)%d, d)) == 0 {
					return fmt.Sprintf("Check the whole-number sum: %d/%d + %d/%d = %d/%d trades %d/%d for 1 extra whole. Remember to add that 1 extra whole to %d + %d.", n1, d, n2, d, n1+n2, d, d, d, w1, w2)
				}
				if n1+n2 > d && uw == w1+w2+1 && un == n1+n2 && ud == d {
					return fmt.Sprintf("After trading %d/%d for 1 extra whole, subtract %d from %d to find the leftover fraction numerator.", d, d, d, n1+n2)
				}
				if n1+n2 > d && d != 10 && uw == w1+w2+1 && ud == d && un == (n1+n2)-10 && un != (n1+n2)%d {
					return fmt.Sprintf("Check how many pieces make 1 whole here: with denominator %d, trading 1 whole takes %d/%d, not 10/%d.", d, d, d, d)
				}
			}
			if n1+n2 == d {
				if subInt, errI := strconv.ParseInt(trimmedAns, 10, 64); errI == nil && subInt == w1+w2 {
					return fmt.Sprintf("Remember the fraction parts: %d/%d + %d/%d = %d/%d makes 1 extra whole to add to %d + %d.", n1, d, n2, d, d, d, w1, w2)
				}
			}
			if uRat, ok := g4ParseRat(trimmedAns); ok {
				numDiff := (w1*d + n1) - (w2*d + n2)
				if numDiff < 0 {
					numDiff = -numDiff
				}
				if numDiff > 0 && uRat.Cmp(big.NewRat(numDiff, d)) == 0 {
					return fmt.Sprintf("Check the plus sign: add %d %d/%d and %d %d/%d instead of subtracting.", w1, n1, d, w2, n2, d)
				}
			}
			return ""
		}
		// Subtraction diagnoses
		if isRawMixed {
			if ud == 2*d && (uw == w1-w2 || uw == w1-1-w2) {
				return fmt.Sprintf("Check the denominator: each piece is 1/%d of 1 whole, so the denominator stays %d.", d, d)
			}
			if n1 < n2 && uw == w1-w2 && ud > 0 && big.NewRat(un, ud).Cmp(big.NewRat(n2-n1, d)) == 0 {
				if n2-n1 == (n1+d)-n2 {
					return fmt.Sprintf("Can %d/%d cover %d/%d? Trade 1 whole from %s into %d/%d (leaving %s) before subtracting %d/%d.", n1, d, n2, d, wholeWord(w1), d, d, wholeWord(w1-1), n2, d)
				}
				return fmt.Sprintf("Can %d/%d cover %d/%d? Trade 1 whole for %d/%d first so %d %d/%d becomes %d + %d/%d, then subtract.", n1, d, n2, d, d, d, w1, n1, d, w1-1, n1+d, d)
			}
			if n1 < n2 && uw == w1-w2 && ud > 0 && big.NewRat(un, ud).Cmp(big.NewRat((n1+d)-n2, d)) == 0 {
				return fmt.Sprintf("Check the whole number: after trading 1 whole into %d/%d, %s is reduced to %s.", d, d, wholeWord(w1), wholeWord(w1-1))
			}
			if n1 < n2 && d != 10 && ud == d && (uw == w1-1-w2 || uw == w1-w2) && un == (n1+10)-n2 && un != n2-n1 && un != (n1+d)-n2 {
				return fmt.Sprintf("Check how many pieces make 1 whole here: with denominator %d, trading 1 whole adds %d/%d, not 10/%d.", d, d, d, d)
			}
			if n1 >= n2 && uw == w1-w2 && un == n1+n2 && ud == d {
				return fmt.Sprintf("Check the minus sign on the fractions: subtract %d/%d from %d/%d instead of adding them.", n2, d, n1, d)
			}
			if n1 >= n2 && uw == w1-1-w2 && ud > 0 && big.NewRat(un, ud).Cmp(big.NewRat(n1-n2, d)) == 0 {
				return fmt.Sprintf("%d/%d already covers %d/%d, so no trade from %s is needed.", n1, d, n2, d, wholeWord(w1))
			}
			if uw == w1+w2 && (un == n1+n2 || (n1+n2 > d && un == (n1+n2)%d)) && ud == d {
				return fmt.Sprintf("Check the minus sign: subtract %d %d/%d from %d %d/%d instead of adding.", w2, n2, d, w1, n1, d)
			}
		} else if n1 < n2 && w1 == w2+1 {
			if uNum, uDen, uFrac := g4ParseSimpleFraction(trimmedAns); uFrac && uDen > 0 {
				if big.NewRat(uNum, uDen).Cmp(big.NewRat(n2-n1, d)) == 0 {
					return fmt.Sprintf("Can %d/%d cover %d/%d? Trade 1 whole for %d/%d first so %d %d/%d becomes %d + %d/%d, then subtract.", n1, d, n2, d, d, d, w1, n1, d, w1-1, n1+d, d)
				}
				if d != 10 && uDen == d && uNum == (n1+10)-n2 && uNum != (n1+d)-n2 {
					return fmt.Sprintf("Check how many pieces make 1 whole here: with denominator %d, trading 1 whole adds %d/%d, not 10/%d.", d, d, d, d)
				}
				if uDen == d && uNum >= d {
					return fmt.Sprintf("Check the numerator after trading 1 whole for %d/%d: subtract %d from %d.", d, d, n2, n1+d)
				}
			}
		}
		if uRat, ok := g4ParseRat(trimmedAns); ok {
			sumRat := big.NewRat((w1+w2)*d+n1+n2, d)
			if uRat.Cmp(sumRat) == 0 {
				return fmt.Sprintf("Check the minus sign: subtract %d %d/%d from %d %d/%d instead of adding.", w2, n2, d, w1, n1, d)
			}
		}
		return ""

	case "frac.mixed.convert":
		cleaned := g4CleanMath(trimmedAns)
		wholeWord := func(v int64) string {
			if v == 1 {
				return "1 whole"
			}
			return fmt.Sprintf("%d wholes", v)
		}
		if ew, en, ed, eMixed := g4ParseMixedNumber(expected); eMixed {
			var qNum, qDen int64
			if m := g4LatexFracRe.FindStringSubmatch(question); m != nil {
				qNum, _ = strconv.ParseInt(m[1], 10, 64)
				qDen, _ = strconv.ParseInt(m[2], 10, 64)
			} else if m := g4PlainFracGlobalRe.FindStringSubmatch(question); m != nil {
				qNum, _ = strconv.ParseInt(m[1], 10, 64)
				qDen, _ = strconv.ParseInt(m[2], 10, 64)
			}
			if qNum <= 0 || qDen <= 0 {
				qNum, qDen = ew*ed+en, ed
			}
			if m := g4QuotRemRe.FindStringSubmatch(cleaned); m != nil {
				uq, errQ := strconv.ParseInt(strings.ReplaceAll(m[1], ",", ""), 10, 64)
				ur, errR := strconv.ParseInt(m[2], 10, 64)
				if errQ == nil && errR == nil {
					if ur >= qDen {
						return fmt.Sprintf("A remainder must be smaller than the denominator %d (another whole fits inside %d). Recheck %d divided by %d, then write the leftover as a fraction over %d instead of using R.", qDen, ur, qNum, qDen, qDen)
					}
					if uq != qNum/qDen || ur != qNum%qDen {
						if uq >= 0 && uq <= (math.MaxInt64-ur)/qDen {
							return fmt.Sprintf("Check your division first: %d x %d + %d = %d, not %d. Then write the leftover remainder as a fraction with denominator %d instead of using R.", uq, qDen, ur, uq*qDen+ur, qNum, qDen)
						}
						return fmt.Sprintf("Check your division of %d by %d first, then write the leftover remainder as a fraction with denominator %d instead of using R.", qNum, qDen, qDen)
					}
					return fmt.Sprintf("You already divided into wholes and a remainder. Write the remainder as a fraction with denominator %d instead of using R.", qDen)
				}
			}
			if uw, un, ud, isRaw := g4ParseRawMixedNumber(cleaned); isRaw && qNum > 0 && qDen > 0 {
				if ew != en && uw == en && un == ew && ud == ed {
					return fmt.Sprintf("Check which number is the whole count and which is left over when dividing %d by %d.", qNum, qDen)
				}
				if uw == ew && un == qNum && ud == qDen {
					return fmt.Sprintf("Use only the leftover remainder in the fraction part, not the original numerator %d.", qNum)
				}
			}
			return ""
		}
		if eNum, eDen, eImp := g4ParseSimpleFraction(expected); eImp {
			if subInt, errI := strconv.ParseInt(cleaned, 10, 64); errI == nil && subInt == eNum {
				return fmt.Sprintf("%d is the right numerator. Write the full improper fraction with denominator %d.", eNum, eDen)
			}
			if m := g4MixedSingleRe.FindStringSubmatch(question); m != nil {
				w, _ := strconv.ParseInt(m[1], 10, 64)
				n, _ := strconv.ParseInt(m[2], 10, 64)
				d, _ := strconv.ParseInt(m[3], 10, 64)
				if uNum, uDen, uFrac := g4ParseSimpleFraction(cleaned); uFrac && uDen == d {
					if uNum == w*n+d && uNum != eNum {
						return fmt.Sprintf("Multiply the whole number (%d) by the denominator (%d), not by the numerator (%d), then add %d.", w, d, n, n)
					}
					if uNum == w+n && uNum != eNum {
						return fmt.Sprintf("Each whole holds %d parts: multiply %d by %d before adding %d.", d, w, d, n)
					}
					if uNum == w*d && uNum != eNum {
						return fmt.Sprintf("%d/%d counts the parts in %s. Remember to add the extra %d/%d.", w*d, d, wholeWord(w), n, d)
					}
					if uNum == w+n+d && uNum != eNum {
						return fmt.Sprintf("Multiply %s by %d parts per whole instead of adding the three numbers, then add %d.", wholeWord(w), d, n)
					}
				}
			}
		}
		return ""

	case "arith.div.interpret_remainder":
		if g4QuotRemRe.MatchString(trimmedAns) {
			return "Write one whole number for the count asked in the question, not a quotient with R."
		}
		sub, err := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil {
			low := strings.ToLower(question)
			nums := g4InterpNumsRe.FindAllString(question, -1)
			if len(nums) >= 2 {
				total, err1 := strconv.Atoi(nums[0])
				per, err2 := strconv.Atoi(nums[1])
				if err1 == nil && err2 == nil && per > 0 && total >= per {
					q := total / per
					rem := total % per
					if strings.Contains(low, "left over") && exp == rem {
						if sub == q || sub == q+1 {
							return fmt.Sprintf("%d counts groups, not leftovers. Multiply %d full groups of %d and check how many of the %d are left over.", sub, q, per, total)
						}
						return ""
					}
					isFullOnly := strings.Contains(low, "how many full") || strings.Contains(low, "completely full") || strings.Contains(low, "can be filled")
					if !isFullOnly && rem > 0 && exp == q+1 && sub == q {
						return fmt.Sprintf("%d full groups hold %d, leaving %d still outside. Does that leftover need one more?", q, q*per, rem)
					}
					if (isFullOnly || rem == 0) && exp == q && sub == q+1 {
						if rem == 0 && isFullOnly {
							return fmt.Sprintf("%d divides evenly into groups of %d with 0 left over. Can you fill an extra group?", total, per)
						}
						if rem == 0 {
							return fmt.Sprintf("%d divides evenly into groups of %d with 0 left over. Do you need an extra group?", total, per)
						}
						return fmt.Sprintf("This question asks only for completely full groups of %d; the %d left over cannot fill another group.", per, rem)
					}
					if sub == rem && sub != exp && sub != q {
						if rem == 0 {
							return fmt.Sprintf("0 is left over, not the number of groups. How many full groups of %d fit in %d?", per, total)
						}
						return fmt.Sprintf("%d is the leftover amount, not the number of groups. Divide %d by %d to find how many full groups fit, then check what the question asks.", rem, total, per)
					}
				}
			}
		}
		return ""

	case "arith.div.remainder":
		if g4RemFormRe.MatchString(strings.TrimSpace(g4CleanMath(trimmedAns))) {
			return ""
		}
		sub, err2 := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err2 != nil || errE != nil || sub == exp {
			return ""
		}
		if mFull := g4DivRemainderFullRe.FindStringSubmatch(question); mFull != nil {
			a, _ := strconv.Atoi(mFull[1])
			div, _ := strconv.Atoi(mFull[2])
			if div > 0 {
				if sub >= div {
					return fmt.Sprintf("Check whether another full group of %d fits inside %d, because a remainder must be smaller than %d.", div, sub, div)
				}
				q := a / div
				if sub == q && q != exp {
					return fmt.Sprintf("%d is the number of full groups of %d (the quotient). The question asks for the leftover remainder after taking out %d groups of %d.", q, div, q, div)
				}
				if sub == 0 {
					return fmt.Sprintf("%d does not divide evenly by %d. Find how many are left over after making full groups of %d.", a, div, div)
				}
				return fmt.Sprintf("Find the largest multiple of %d at or below %d, then check how many are left over.", div, a)
			}
		} else if m := g4DivRemainderRe.FindStringSubmatch(question); m != nil {
			div, err1 := strconv.Atoi(m[1])
			if err1 == nil && div > 0 && sub >= div {
				return fmt.Sprintf("Check whether another full group of %d fits inside %d, because a remainder must be smaller than %d.", div, sub, div)
			}
		}
		return ""

	case "arith.mult.concept":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4MultConceptRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if sub == a+b {
					return fmt.Sprintf("%d + %d adds the group count to the group size. Count %d a total of %d times.", a, b, b, a)
				}
				if sub == (a-1)*b || sub == (a+1)*b || sub == a*(b-1) || sub == a*(b+1) {
					return fmt.Sprintf("Recount the equal groups carefully: %d groups of %d means adding %d a total of %d times.", a, b, b, a)
				}
				return fmt.Sprintf("Count %d equal groups with %d in each group by multiplying %d by %d.", a, b, a, b)
			}
		}
		return ""

	case "arith.mult.2_5_10":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if sub == a+b {
					return fmt.Sprintf("%d is the sum %d + %d. Check the multiplication sign and skip-count equal groups instead.", sub, a, b)
				}
				if (a == 10 || b == 10) && sub%10 != 0 {
					return "Every multiple of 10 ends in 0."
				}
				if (a == 5 || b == 5) && sub%5 != 0 {
					return "Every multiple of 5 ends in 0 or 5."
				}
				if (a == 2 || b == 2) && sub%2 != 0 {
					return "Every multiple of 2 is an even number."
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.mult.tables":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if sub == a+b {
					return fmt.Sprintf("%d is the sum %d + %d. Check the multiplication sign and find %d equal groups of %d.", sub, a, b, a, b)
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.div.concept":
		if g4ChoiceBlockRe.MatchString(question) {
			chosen := strings.ToLower(g4ChoiceText(question, trimmedAns))
			if strings.Contains(chosen, "extra") || strings.Contains(chosen, "leftover") || strings.Contains(chosen, "total") {
				return "The quotient counts equal groups or items per group, not extra or total items. Reread what the problem asks."
			}
			return "Check which count is already given in the story (the number of rows or the lights in each row). The quotient counts the other quantity."
		}
		cleanDC := trimmedAns
		if c, stripped := g4StripDivConceptUnit(question, cleanDC); stripped {
			cleanDC = c
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanDC, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			nums := g4InterpNumsRe.FindAllString(question, -1)
			if len(nums) >= 2 {
				total, _ := strconv.Atoi(nums[0])
				d, _ := strconv.Atoi(nums[1])
				if d > total {
					total, d = d, total
				}
				if d > 0 {
					if sub == total*d {
						return fmt.Sprintf("%d multiplies %d by %d. Here %d is already the total being split into equal groups, so divide instead.", sub, total, d, total)
					}
					if sub == total-d {
						lowQ := strings.ToLower(question)
						if strings.Contains(lowQ, "how many rows") {
							return fmt.Sprintf("%d lights remain after filling 1 row of %d. How many rows can you fill with all %d lights?", sub, d, total)
						}
						if strings.Contains(lowQ, "how many lights") || strings.Contains(lowQ, "shared equally") {
							return fmt.Sprintf("%d lights remain after giving 1 light to each of the %d rows. How many lights does each row get from all %d lights?", sub, d, total)
						}
						return fmt.Sprintf("%d is what remains after taking out 1 group of %d. Find how many equal groups of %d make all %d.", sub, d, d, total)
					}
					if sub == total+d {
						lowQ := strings.ToLower(question)
						if strings.Contains(lowQ, "how many rows") {
							return fmt.Sprintf("%d combines %d lights with %d lights per row, yet %d is already the total number of lights. How many rows of %d can you fill?", sub, total, d, total, d)
						}
						if strings.Contains(lowQ, "how many lights") || strings.Contains(lowQ, "shared equally") {
							return fmt.Sprintf("%d combines %d lights with %d rows, yet %d is already the total number of lights. How many lights go into each of the %d equal rows?", sub, total, d, total, d)
						}
						return fmt.Sprintf("%d is %d + %d, yet %d is already the total being split into equal groups of %d.", sub, total, d, total, d)
					}
					if sub == d && d != exp {
						return fmt.Sprintf("%d is the number already given in the story. Divide %d by %d to find the missing count.", d, total, d)
					}
					return fmt.Sprintf("Divide the total (%d) into equal groups using %d.", total, d)
				}
			}
		}
		return ""

	case "arith.div.basic":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4DivBasicRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if sub == a*b {
					return fmt.Sprintf("%d multiplies %d by %d. Check the division sign and find how many groups of %d fit in %d.", sub, a, b, b, a)
				}
				if sub == a-b || sub == a+b {
					return fmt.Sprintf("Check the division sign: find what number times %d equals %d.", b, a)
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.ops.near_doubles":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err != nil || errE != nil || sub == exp {
			return ""
		}
		if strings.Contains(question, "How much more than the double") {
			pairs := g4AddPairRe.FindAllStringSubmatch(question, -1)
			if len(pairs) >= 2 {
				a, _ := strconv.Atoi(pairs[0][1])
				l, _ := strconv.Atoi(pairs[1][1])
				r, _ := strconv.Atoi(pairs[1][2])
				if sub == 2*a || sub == l+r {
					return "The question asks how much more the near double is than the double, not the full sum. Compare the two addends."
				}
			}
			return "Compare the two addends in the near double to the matching double: how far apart are the two numbers?"
		}
		if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
			l, _ := strconv.Atoi(m[1])
			r, _ := strconv.Atoi(m[2])
			lo, hi := l, r
			if lo > hi {
				lo, hi = hi, lo
			}
			gap := hi - lo
			if sub == 2*lo {
				return fmt.Sprintf("%d is the double %d + %d. Remember to add the extra %d.", sub, lo, lo, gap)
			}
			if sub == 2*hi {
				return fmt.Sprintf("%d is the larger double %d + %d. Step back %d to match %d + %d.", sub, hi, hi, gap, l, r)
			}
			return fmt.Sprintf("Start from the nearby double %d + %d and add the gap between %d and %d.", lo, lo, lo, hi)
		}
		return ""

	case "arith.ops.compensation":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err != nil || errE != nil || sub == exp {
			return ""
		}
		if strings.Contains(question, "How much must be subtracted") {
			return "Compare the number being added with 10: how much extra does adding 10 put on?"
		}
		if strings.Contains(question, "Adding 10 to ") {
			return "Adding 10 increases the tens place by 1 while keeping the ones digit the same (regrouping 10 tens into 1 hundred from the 90s)."
		}
		if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
			l, _ := strconv.Atoi(m[1])
			r, _ := strconv.Atoi(m[2])
			a, delta := l, r
			if delta > a {
				a, delta = delta, a
			}
			if delta >= 7 && delta <= 9 {
				over := 10 - delta
				if sub == a+10 {
					return fmt.Sprintf("%d adds 10 to %d. Because %d is %d less than 10, remember to step back %d.", sub, a, delta, over, over)
				}
				if sub == a+10+over {
					return fmt.Sprintf("Adding 10 overshoots %d by %d, so subtract %d from %d instead of adding %d more.", delta, over, over, a+10, over)
				}
				if sub == a-delta {
					return fmt.Sprintf("%d subtracts %d from %d. Check the plus sign: add 10 first, then step back %d.", sub, delta, a, over)
				}
				return fmt.Sprintf("Try jumping forward 10 from %d first, then stepping back %d because %d is %d below 10.", a, over, delta, over)
			}
		}
		return ""

	case "arith.ops.fact_families":
		if g4ChoiceBlockRe.MatchString(question) {
			return "Every equation in a fact family must use the exact same two factors and their product, with the product first when dividing."
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			nums := g4InterpNumsRe.FindAllString(question, -1)
			if len(nums) >= 2 {
				prod, _ := strconv.Atoi(nums[0])
				a, _ := strconv.Atoi(nums[1])
				if a > prod {
					prod, a = a, prod
				}
				if a > 0 {
					if sub == prod*a {
						return fmt.Sprintf("%d multiplies %d by %d. Because %d is already the product, divide %d by %d to find the missing factor.", sub, prod, a, prod, prod, a)
					}
					if sub == prod-a || sub == prod+a {
						return fmt.Sprintf("Fact families link multiplication and division, not addition or subtraction. Divide %d by %d to find the missing factor.", prod, a)
					}
					if sub == a || sub == prod {
						return fmt.Sprintf("%d is already given in the problem. Find the other factor that multiplies with %d to make %d.", sub, a, prod)
					}
					return fmt.Sprintf("Think of the related multiplication fact: %d times what number equals %d?", a, prod)
				}
			}
		}
		return ""

	case "arith.ops.doubling_halving":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err != nil || errE != nil || sub == exp {
			return ""
		}
		if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			evenF, fiveF := a, b
			if evenF%2 != 0 {
				evenF, fiveF = b, a
			}
			prod := a * b
			if strings.Contains(question, "What number should replace") || strings.Contains(question, "What number goes in the blank") {
				if sub == prod {
					return "The question asks for the replacement factor, not the final product."
				}
				if sub == evenF*2 || sub == evenF || sub == fiveF {
					return "Change the two factors in opposite directions: when one factor is halved, the other must be doubled (and when one is doubled, the other must be halved)."
				}
				return "Check which factor was halved or doubled, then apply the opposite change to the other factor."
			}
			if sub == prod*4 || (prod%4 == 0 && sub == prod/4) {
				return "Changing both factors in the same direction changes the product by a factor of 4. Halve one factor and double the other so the product stays equal."
			}
			if sub == prod*2 || (prod%2 == 0 && sub == prod/2) {
				return "Changing only one factor changes the product by a factor of 2. Halve one factor and double the other so the product stays equal."
			}
			return "Halve the even factor and double the factor ending in 5 to make a simpler multiplication with the same product."
		}
		return ""

	case "geo.basic.angle_measure":
		trimmedAns = strings.TrimSpace(g4CleanMath(trimmedAns))
		lowC := strings.ToLower(trimmedAns)
		for _, suf := range []string{"degrees.", "degrees", "degree.", "degree", "degs.", "degs", "deg.", "deg", "°"} {
			if strings.HasSuffix(lowC, suf) {
				trimmedAns = strings.TrimSpace(trimmedAns[:len(trimmedAns)-len(suf)])
				lowC = strings.ToLower(trimmedAns)
			}
		}
		if m := g4ProtractorTagRe.FindStringSubmatch(question); m != nil {
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[2])
			sub, err3 := strconv.Atoi(trimmedAns)
			if err1 == nil && err2 == nil && err3 == nil {
				lo, hi := a, b
				if lo > hi {
					lo, hi = hi, lo
				}
				delta := hi - lo
				if sub == hi && sub != delta {
					return fmt.Sprintf("%d degrees is where the farther ray sits when 0 degrees is flat. Align 0 degrees with one ray or find the turn between both rays.", hi)
				}
				if sub == lo && sub != delta {
					return fmt.Sprintf("%d degrees is where the closer ray sits on the scale. Align 0 degrees with one ray or find the turn between both rays.", lo)
				}
				if sub == lo+hi && sub != delta {
					return fmt.Sprintf("%d degrees is the sum of both scale marks. Find the turn between the two rays on the same scale.", sub)
				}
				if sub == 180-delta && sub != delta {
					return fmt.Sprintf("%d degrees is the turn on the opposite side of the 180-degree protractor. Check whether this angle is acute (less than 90 degrees) or obtuse (greater than 90 degrees).", sub)
				}
				if (sub == 180-hi || sub == 180-lo) && sub != delta {
					return "Check that both rays are read on the same protractor scale (either both inner or both outer), then find the turn between them."
				}
				if sub != delta {
					return "Align 0 degrees with one ray or subtract the smaller scale mark from the larger mark on the same scale."
				}
			}
		}
		if m := g4SketchAngleRe.FindStringSubmatch(question); m != nil {
			target, err1 := strconv.Atoi(m[1])
			sub, err2 := strconv.Atoi(trimmedAns)
			if err1 == nil && err2 == nil && sub != target {
				if sub == 180-target {
					return fmt.Sprintf("The sketched ray sits at %s. Check whether a %d-degree angle is acute (less than 90 degrees) or obtuse (greater than 90 degrees) and read from 0 degrees along the fixed ray.", g4CountedUnit(sub, "degree", "degrees"), target)
				}
				diff := target - sub
				if diff < 0 {
					diff = -diff
				}
				if diff <= 15 {
					return fmt.Sprintf("Your ray is at %s. The %d-degree mark is %s away. Is the angle you drew bigger or smaller than the one you need?", g4CountedUnit(sub, "degree", "degrees"), target, g4CountedUnit(diff, "degree", "degrees"))
				}
				return fmt.Sprintf("Your sketched ray sits at %s. Count along the scale starting at 0 degrees on the fixed ray to reach %s.", g4CountedUnit(sub, "degree", "degrees"), g4CountedUnit(target, "degree", "degrees"))
			}
		}
		if m := g4ProtractorRe.FindStringSubmatch(question); m != nil {
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[2])
			sub, err3 := strconv.Atoi(trimmedAns)
			if err1 == nil && err2 == nil && err3 == nil {
				lo, hi := a, b
				if lo > hi {
					lo, hi = hi, lo
				}
				if sub == hi {
					return fmt.Sprintf("%d degrees is where the farther ray crosses the scale. Does the other ray start at 0 degrees? Find the turn between %d and %d degrees.", hi, lo, hi)
				}
				if sub == lo {
					return fmt.Sprintf("%d degrees is where the closer ray crosses the scale. Find the turn between %d and %d degrees on the same scale.", lo, lo, hi)
				}
				if sub == lo+hi {
					return fmt.Sprintf("%d degrees is the sum of both scale marks. Find the turn between %d and %d degrees on the same scale.", sub, lo, hi)
				}
				if sub != hi-lo {
					return fmt.Sprintf("Subtract the smaller scale mark (%d) from the larger scale mark (%d) on the same scale.", lo, hi)
				}
			}
		}
		if sub, err := strconv.Atoi(trimmedAns); err == nil {
			nums := g4CommaNumsRe.FindAllString(question, -1)
			lowQ := strings.ToLower(question)
			if strings.Contains(lowQ, "sit side by side") && len(nums) >= 2 {
				a, _ := strconv.Atoi(nums[0])
				b, _ := strconv.Atoi(nums[1])
				diff := a - b
				if diff < 0 {
					diff = -diff
				}
				if sub == diff && sub != a+b {
					return "Side-by-side non-overlapping angles combine by adding, not subtracting."
				}
				if sub != a+b {
					return fmt.Sprintf("Side-by-side non-overlapping angles combine by adding. Recheck %d + %d.", a, b)
				}
			}
			if (strings.Contains(lowQ, "90-degree right angle") || strings.Contains(lowQ, "180-degree straight angle") || strings.Contains(lowQ, "combined angle measures") || strings.Contains(lowQ, "larger angle measuring")) && len(nums) >= 2 {
				total, _ := strconv.Atoi(nums[0])
				part, _ := strconv.Atoi(nums[1])
				if sub == total+part {
					return fmt.Sprintf("Both parts make up the whole %d-degree angle — subtract the known part (%d) from %d instead of adding.", total, part, total)
				}
				if total == 90 && sub == 180-part {
					return fmt.Sprintf("A right angle measures 90 degrees, not 180 degrees. Subtract %d from 90.", part)
				}
				if total == 180 && part < 90 && sub == 90-part {
					return fmt.Sprintf("A straight angle measures 180 degrees, not 90 degrees. Subtract %d from 180.", part)
				}
				if sub != total-part {
					return fmt.Sprintf("Subtract the known part (%d) from the whole angle (%d).", part, total)
				}
			}
		}
		return ""

	case "geo.quad.perimeter":
		cleanPerim, _ := g4StripGeoUnit(conceptID, question, g4CleanMath(trimmedAns))
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanPerim, ",", ""))
		if err == nil {
			if m := g4RectPerimRe.FindStringSubmatch(question); m != nil {
				l, _ := strconv.Atoi(m[1])
				w, _ := strconv.Atoi(m[2])
				if sub == l+w {
					return fmt.Sprintf("%d m covers two sides (%d m and %d m). Which sides are still missing?", sub, l, w)
				}
				if sub == l*w && sub != 2*(l+w) {
					return fmt.Sprintf("%d matches %d x %d, which is the area inside. Perimeter measures the distance around all four outside edges.", sub, l, w)
				}
				if (sub == 2*l+w || sub == l+2*w) && sub != 2*(l+w) {
					return fmt.Sprintf("%d counts only three of the four sides. A rectangle has two lengths (%d) and two widths (%d) around the outside.", sub, l, w)
				}
				if sub != 2*(l+w) {
					return fmt.Sprintf("Perimeter walks around all four outside sides of the %d by %d rectangle (two lengths and two widths).", l, w)
				}
			}
			if m := g4RectMissingPerimRe.FindStringSubmatch(question); m != nil {
				p, _ := strconv.Atoi(m[1])
				l, _ := strconv.Atoi(m[2])
				if sub == p-l {
					return fmt.Sprintf("%d - %d still leaves the second length plus both widths. Take away both %d-meter lengths first, then split the rest into two equal widths.", p, l, l)
				}
				if sub == p-2*l {
					return fmt.Sprintf("%d m is the combined length of both widths together. How long is one width?", sub)
				}
				if p%2 == 0 && sub == p/2 && sub != (p-2*l)/2 {
					return fmt.Sprintf("Half the perimeter (%d) equals one length plus one width. Subtract the known length (%d) to find one width.", p/2, l)
				}
				if sub == p+l || sub == p+2*l {
					return fmt.Sprintf("The width is part of the total perimeter (%d). Subtract both %d-meter lengths from %d rather than adding.", p, l, p)
				}
				if sub != (p-2*l)/2 {
					return fmt.Sprintf("Take away both %d-meter lengths from the total perimeter (%d), then divide what is left by 2 for one width.", l, p)
				}
			}
			if m := g4SquareSideRe.FindStringSubmatch(question); m != nil {
				s, _ := strconv.Atoi(m[1])
				if sub == s*s && sub != 4*s {
					return fmt.Sprintf("%d matches %d x %d, which is the square's area inside. Perimeter walks around all 4 equal outside sides.", sub, s, s)
				}
				if (sub == 2*s || sub == 3*s || sub == s+4) && sub != 4*s {
					return fmt.Sprintf("A square has 4 equal outside sides of %d. Add all 4 sides (or multiply 4 x %d) for the perimeter.", s, s)
				}
				if sub != 4*s {
					return fmt.Sprintf("Perimeter of a square adds all 4 equal outside sides of %d.", s)
				}
			}
			lowQ := strings.ToLower(question)
			if strings.Contains(lowQ, "side lengths") {
				nums := g4CommaNumsRe.FindAllString(question, -1)
				expVal, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
				if errE == nil && len(nums) >= 3 && sub != expVal {
					sides := make([]int, 0, len(nums))
					sum := 0
					prod := 1
					prodValid := true
					for _, rawN := range nums {
						v, e := strconv.Atoi(strings.ReplaceAll(rawN, ",", ""))
						if e == nil {
							sides = append(sides, v)
							sum += v
							if prodValid && v > 0 && prod <= 1_000_000_000/v {
								prod *= v
							} else {
								prodValid = false
							}
						}
					}
					if sum == expVal {
						if prodValid && sub == prod && sub != expVal {
							return "Perimeter adds all outside side lengths together rather than multiplying them."
						}
						for _, sv := range sides {
							if sub == expVal-sv {
								return "Check that every outside side length in the problem is included in your sum."
							}
						}
					}
					return "Add every outside side length around the polygon to find its perimeter."
				}
			}
		}
		return ""

	case "geo.quad.area":
		cleanArea, _ := g4StripGeoUnit(conceptID, question, g4CleanMath(trimmedAns))
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanArea, ",", ""))
		if err == nil {
			if m := g4RectPerimRe.FindStringSubmatch(question); m != nil {
				l, _ := strconv.Atoi(m[1])
				w, _ := strconv.Atoi(m[2])
				if sub == 2*(l+w) && sub != l*w {
					return fmt.Sprintf("%d is the perimeter around all four outside sides. Area counts the square tiles covering the inside (%d rows of %d).", sub, w, l)
				}
				if sub == l+w && sub != l*w {
					return fmt.Sprintf("%d is the sum of one length and one width. How many square tiles fill %d rows of %d?", sub, w, l)
				}
				if sub != l*w {
					return fmt.Sprintf("Area counts all the square tiles covering the inside: %d rows of %d tiles (%d x %d). Recheck that multiplication.", w, l, l, w)
				}
			}
			if m := g4SquareSideRe.FindStringSubmatch(question); m != nil {
				s, _ := strconv.Atoi(m[1])
				if sub == 4*s && sub != s*s {
					return fmt.Sprintf("%d is the perimeter around the outside of a %d-foot square. Area counts the square tiles covering the inside.", sub, s)
				}
				if sub != s*s {
					return fmt.Sprintf("Area of a %d-by-%d square counts %d rows of %d square tiles (%d x %d). Recheck that multiplication.", s, s, s, s, s, s)
				}
			}
			if m := g4RectAreaMissingRe.FindStringSubmatch(question); m != nil {
				areaVal, _ := strconv.Atoi(m[1])
				l, _ := strconv.Atoi(m[2])
				if l > 0 && sub != areaVal/l {
					return fmt.Sprintf("Since length x width = area, divide %d by %d to find the missing width.", areaVal, l)
				}
			}
			if m := g4LShapeRe.FindStringSubmatch(question); m != nil {
				topW, _ := strconv.Atoi(m[1])
				leftH, _ := strconv.Atoi(m[2])
				botW, _ := strconv.Atoi(m[3])
				rightH, _ := strconv.Atoi(m[4])
				wingW := botW - topW
				expArea := topW*leftH + wingW*rightH
				if sub == botW*leftH {
					return fmt.Sprintf("That multiplies the full outer box (%d x %d = %d), which counts the empty corner. Split the L-shape into two smaller rectangles (%d x %d and %d x %d) and add their areas.", botW, leftH, sub, topW, leftH, wingW, rightH)
				}
				if sub == topW*leftH+botW*rightH && sub != expArea {
					return fmt.Sprintf("Using %d for the right wing double-counts the bottom-left overlap. Subtract %d from %d to find the right wing's width before multiplying by %d.", botW, topW, botW, rightH)
				}
				if (sub == topW*leftH || (wingW > 0 && sub == wingW*rightH) || sub == botW*rightH) && sub != expArea {
					return "That is the area of only one part of the L-shape. Split the L-shape into two non-overlapping rectangles and add both areas."
				}
				if sub == 2*(botW+leftH) && sub != expArea {
					return fmt.Sprintf("%d is the perimeter around the outside of the L-shape. Area splits the inside into two rectangles and adds their square units.", sub)
				}
				if sub == topW+leftH+botW+rightH {
					return "Adding edge lengths finds distance around the outside, not area. Split the L-shape into two rectangles and add their areas."
				}
				if sub != expArea {
					return "Split the L-shape into two non-overlapping rectangles, multiply length x width for each part, then add both areas."
				}
			}
			if strings.Contains(strings.ToLower(question), "both have a perimeter of") {
				return "Find each garden's area separately (length x width), then subtract the smaller area from the larger area."
			}
			if strings.Contains(strings.ToLower(question), "both have an area of") {
				return "Find each patio's perimeter separately (2 x (length + width)), then subtract the smaller perimeter from the larger perimeter."
			}
		}
		return ""

	case "geo.transform.symmetry":
		lowQ := strings.ToLower(question)
		if g4ChoiceBlockRe.MatchString(question) {
			chosen := g4ChoiceText(question, trimmedAns)
			if chosen == "" {
				return ""
			}
			if strings.Contains(lowQ, "parallelogram") && !strings.HasPrefix(chosen, "none") {
				return "Test whether the slanted corners and unequal side lengths actually land directly on top of each other along that fold."
			}
			if strings.Contains(lowQ, "rectangle") && !strings.Contains(lowQ, "neither a rectangle") && strings.Contains(chosen, "diagonal") {
				return "Check the corners when folding a non-square rectangle corner to corner: the corners overhang instead of landing directly on top of each other."
			}
			if strings.Contains(lowQ, "rhombus") && !strings.Contains(lowQ, "nor a rhombus") && strings.Contains(chosen, "midline") {
				return "If you fold this shape along your line, which corners would meet? Would every edge match?"
			}
			return "Picture folding the entire outline along that line: every edge, bar and corner must land directly on top of the other half."
		}
		cleanSym, _ := g4StripGeoUnit(conceptID, question, g4CleanMath(trimmedAns))
		sub, err := strconv.Atoi(cleanSym)
		if err == nil {
			if expected == "2" && strings.Contains(lowQ, "rectangle") && sub == 4 {
				return "A square has 4 lines of symmetry, yet folding a non-square rectangle along a diagonal leaves corners overhanging so the whole outline does not match up. Recount only the folds where the entire outline matches."
			}
			if expected == "0" && sub > 0 {
				return "A line of symmetry requires the entire outline (every edge and corner) to land directly on top of itself when folded. Test whether any straight fold actually makes both halves match up."
			}
			if expInt, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil && expInt > 0 && sub != expInt {
				if sub == 0 {
					return "Test straight folds through the center of this figure: at least one fold lands the entire outline directly on top of itself."
				}
				if expInt == 2 && sub == 4 {
					return "Check the diagonal folds carefully: because this figure is longer in one direction than the other, diagonal folds leave parts overhanging."
				}
				if expInt >= 4 && expInt%2 == 0 && sub == expInt/2 {
					return "Check both kinds of symmetry lines: folds through opposite corners or tips and folds through opposite midpoints or gaps."
				}
				return "Test each possible straight fold line through the figure and count every fold where the whole outline matches up."
			}
		}
		return ""

	case "arith.sub.zeros":
		strippedSub, _ := g4StripDollarUnit(question, trimmedAns)
		subStr := strings.ReplaceAll(strippedSub, ",", "")
		expStr := strings.ReplaceAll(strings.TrimSpace(expected), ",", "")
		sub, errS := strconv.Atoi(subStr)
		exp, errE := strconv.Atoi(expStr)
		if errS != nil || errE != nil || sub == exp {
			return ""
		}
		var a, b int
		var isMissing, isWord bool
		if m := g4SubZerosDirectRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		} else if m := g4SubZerosMissingRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
			isMissing = true
		} else if m := g4SubZerosWordRe.FindStringSubmatch(question); m != nil {
			a, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
			b, _ = strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
			isWord = true
		}
		if a <= 0 || b <= 0 || a-b != exp {
			return ""
		}
		if sub == a+b {
			if isMissing {
				return fmt.Sprintf("%d is the sum %d + %d. Subtract the known part from %d instead (%d − %d).", sub, a, b, a, a, b)
			}
			if isWord {
				return fmt.Sprintf("%d is the sum %d + %d. Find how much more brings the amount raised to the goal by subtracting %d from %d.", sub, a, b, b, a)
			}
			return fmt.Sprintf("%d is the sum %d + %d. The question asks for %d minus %d, so subtract %d from %d instead.", sub, a, b, a, b, b, a)
		}
		if sub < 0 {
			return "Check the sign: subtracting a smaller number from a larger number gives a positive answer."
		}
		// Flip-digits trap (any digit length across zeros): subtracting smaller digit from larger without trading.
		absDiff := func(x, y int) int {
			if x >= y {
				return x - y
			}
			return y - x
		}
		flipAns := 0
		for pa, pb, mult := a, b, 1; pa > 0 || pb > 0; pa, pb, mult = pa/10, pb/10, mult*10 {
			flipAns += absDiff(pa%10, pb%10) * mult
		}
		if sub == flipAns && flipAns != exp {
			if a%10 < b%10 {
				unit := "ones"
				if a%10 == 1 {
					unit = "one"
				}
				return fmt.Sprintf("Can %d %s cover %d? If you reversed the digits in a column, trade across the zeros first so the top digit is big enough.", a%10, unit, b%10)
			}
			if (a/10)%10 < (b/10)%10 {
				tTop := (a / 10) % 10
				unit := "tens"
				if tTop == 1 {
					unit = "ten"
				}
				return fmt.Sprintf("Can %d %s cover %d? If you reversed the digits in a column, trade across the zeros first so the top digit is big enough.", tTop, unit, (b/10)%10)
			}
			return "Check each column from the right. If you reversed the digits in a column, trade across the zeros first so the top digit is big enough."
		}
		if a < 10000 {
			// Forgot to reduce the leading place after trading (off by +100 on 3-digit or +1,000 on 4-digit).
			if a >= 1000 && sub == exp+1000 {
				return "Your answer is 1,000 too high. Check whether you reduced the thousands digit by 1 after trading 1 thousand into the hundreds."
			}
			if a < 1000 && sub == exp+100 {
				return "Your answer is 100 too high. Check whether you reduced the hundreds digit by 1 after trading 1 hundred into the tens."
			}
			// Left a middle zero as 10 instead of 9 after passing 1 to the right.
			if sub == exp+10 || (a >= 1000 && (sub == exp+100 || sub == exp+110)) {
				return "Watch the middle zero: after trading into a zero column to make 10 and trading 1 to the column on its right, 9 stays behind, not 10."
			}
		}
		return g4DiagnoseMultiDigitSub(a, b, sub)

	case "arith.round.hundreds", "arith.round.thousands":
		return g4DiagnoseRoundAnyPlace(question, expected, trimmedAns)

	case "arith.place.hundreds", "arith.place.thousands", "arith.place.millions":
		cleanP := trimmedAns
		if c, stripped := g4StripPlaceUnit(conceptID, question, cleanP); stripped {
			cleanP = c
		}
		subStr := strings.ReplaceAll(cleanP, ",", "")
		expStr := strings.ReplaceAll(strings.TrimSpace(expected), ",", "")
		sub, errS := strconv.Atoi(subStr)
		exp, errE := strconv.Atoi(expStr)
		if errS != nil || errE != nil || sub == exp {
			return ""
		}
		if strings.Contains(question, "How many whole millions") {
			if sub == exp*1000000 && exp > 0 {
				return "The question asks how many whole millions, not the expanded value. Write just the count from the millions period."
			}
			return "Read only the digits in the millions period (to the left of the first comma) to count how many whole millions are shown."
		}
		if strings.Contains(question, "shown in the thousands period") {
			if sub == exp*1000 && exp > 0 {
				return "The question asks how many thousands are shown in the middle period. Write just the count from the thousands period."
			}
			return "Read the three-digit group in the middle thousands period (between the two commas) to count the thousands shown there."
		}
		digitMatch := g4PlaceDigitValRe.FindStringSubmatch(question)
		if digitMatch != nil {
			d, _ := strconv.Atoi(digitMatch[2])
			if d == 0 {
				return fmt.Sprintf("Find which place the digit 0 sits in within %s, then work out what that many units in that place are worth.", digitMatch[1])
			}
			if d > 0 && exp > d && sub == d {
				return fmt.Sprintf("%d is the digit itself. Multiply %d by its place unit to get what it is worth.", d, d)
			}
			if d > 1 && exp > d && sub > 0 && sub == exp/d {
				return fmt.Sprintf("%s is the place unit, not the value of the digit %d. Multiply %d by %s.", g4FmtInt(sub), d, d, g4FmtInt(sub))
			}
		}
		namedMatch := g4PlaceNamedValRe.FindStringSubmatch(question)
		if namedMatch != nil {
			if sub > 0 && sub < 10 && exp >= 10 && exp%sub == 0 {
				ratio := exp / sub
				for ratio >= 10 && ratio%10 == 0 {
					ratio /= 10
				}
				if ratio == 1 {
					return fmt.Sprintf("%d is the digit in the %s place, not its value. Multiply %d by that place unit.", sub, namedMatch[2], sub)
				}
			}
		}
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "how many times as great") {
			if rm := g4PlaceRatioDigitRe.FindStringSubmatch(question); rm != nil {
				dig := rm[1]
				if dig == "" {
					dig = rm[2]
				}
				return fmt.Sprintf("Find what each %s is worth in its place, count the place-value steps between them and find how many of the smaller value fit in the larger value.", dig)
			}
			return "Find what each matching digit is worth in its place, count the place-value steps between them and find how many of the smaller value fit in the larger value."
		}
		if strings.Contains(lowQ, "that is 10 times as great") {
			return "Find the digit's current place value, then multiply by 10 (move it one place to the left)."
		}
		if (exp >= 10 && exp%10 == 0 && sub == exp/10) || (exp > 0 && sub == exp*10) {
			return "Your answer is off by one place-value column (a factor of 10). Count the places to the right of the digit carefully."
		}
		if (exp >= 100 && exp%100 == 0 && sub == exp/100) || (exp > 0 && sub == exp*100) ||
			(exp >= 1000 && exp%1000 == 0 && sub == exp/1000) || (exp > 0 && sub == exp*1000) {
			return "Check how many places sit to the right of the digit: each place to the right adds one 0 to its value."
		}
		if digitMatch != nil {
			return fmt.Sprintf("Find which place the digit %s sits in within %s, then multiply %s by what each unit in that place is worth.", digitMatch[2], digitMatch[1], digitMatch[2])
		}
		if namedMatch != nil {
			return fmt.Sprintf("Locate the %s place in %s, read which digit sits there and multiply it by what each unit in that place is worth.", namedMatch[2], namedMatch[1])
		}
		return "Find the digit's place in the number, then multiply that digit by what each unit in that place is worth."

	case "arith.place.tens":
		if g4ChoiceBlockRe.MatchString(question) {
			lowQ := strings.ToLower(question)
			chosen := strings.TrimSpace(g4ChoiceText(question, trimmedAns))
			if strings.Contains(lowQ, "what number equals ") {
				nums := g4CommaNumsRe.FindAllString(question, -1)
				if len(nums) >= 2 {
					tVal, _ := strconv.Atoi(nums[0])
					oVal, _ := strconv.Atoi(nums[1])
					cVal, errC := strconv.Atoi(chosen)
					if errC == nil && oVal >= 10 {
						if cVal == tVal*100+oVal {
							return "Do not glue the digits side by side. Trade 10 ones for 1 extra ten, then combine the tens and leftover ones."
						}
						if cVal == tVal*10+(oVal-10) {
							return "Remember to trade 10 of the ones for 1 extra ten and add it to the tens."
						}
					}
				}
				return "Trade 10 ones for 1 extra ten, then combine the total tens with the leftover ones."
			}
			if strings.Contains(lowQ, "which number has ") {
				nums := g4CommaNumsRe.FindAllString(question, -1)
				if len(nums) >= 2 {
					tVal, _ := strconv.Atoi(nums[0])
					oVal, _ := strconv.Atoi(nums[1])
					if cVal, errC := strconv.Atoi(chosen); errC == nil && cVal == oVal*10+tVal {
						return "Watch the place order: the tens digit goes on the left and the ones digit goes on the right."
					}
				}
				return "Match the tens digit on the left and the ones digit on the right."
			}
			return "Check which place the digit sits in for each number: tens place is worth groups of 10, while ones place is worth single ones."
		}
		sub, err := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil {
			if m := g4PlaceTensRe.FindStringSubmatch(question); m != nil {
				d, _ := strconv.Atoi(m[2])
				if exp == d*10 && sub == d {
					unit := "tens"
					if d == 1 {
						unit = "ten"
					}
					return fmt.Sprintf("%d is the digit itself. Because %d sits in the tens place, it stands for %d %s.", d, d, d, unit)
				}
				if exp == d && sub == d*10 {
					return fmt.Sprintf("%d sits in the ones place, not the tens place.", d)
				}
			}
			return "Check whether the asked digit sits in the tens place (worth groups of 10) or the ones place (worth single ones)."
		}
		return ""

	case "arith.place.expanded":
		if strings.Contains(expected, ",") {
			return ""
		}
		if expInt, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil {
			expDigits := strconv.Itoa(expInt)
			rawNoSep := strings.NewReplacer(",", "", " ", "").Replace(strings.TrimSpace(trimmedAns))
			allDigits := len(rawNoSep) > 0
			for _, r := range rawNoSep {
				if r < '0' || r > '9' {
					allDigits = false
					break
				}
			}
			if allDigits && g4ZeroInsertionRestores(rawNoSep, expDigits) {
				return "Check for a missing placeholder 0: put 0 in every empty place column so each digit stays in its true column."
			}
			if allDigits && g4ZeroInsertionRestores(expDigits, rawNoSep) {
				return "Check for extra zeros: place each digit in its own place column (each period holds three digits)."
			}
			if allDigits && rawNoSep == expDigits {
				return "Check the commas and spacing: write one whole number with three digits after the comma and no spaces inside it."
			}
			if strings.Contains(strings.ToLower(question), "in standard form using digits") {
				return "Read the thousands group before the comma first, then fill all three places after the comma (hundreds, tens and ones)."
			}
			return "Drop each expanded part into its matching place column (thousands, hundreds, tens and ones), and write 0 in any empty column."
		}
		return ""

	case "arith.compare.whole":
		if g4ChoiceBlockRe.MatchString(question) {
			if strings.Contains(question, "+") {
				return "Combine the expanded sum into one standard number first, then compare place by place from left to right."
			}
			nums := g4CommaNumsRe.FindAllString(question, -1)
			if len(nums) >= 2 {
				d1 := len(strings.ReplaceAll(nums[0], ",", ""))
				d2 := len(strings.ReplaceAll(nums[1], ",", ""))
				if d1 != d2 {
					if d1 <= 4 && d2 <= 4 {
						return "Compare the number of digits first: a 4-digit number has thousands, while a 3-digit number has 0 thousands."
					}
					return "Compare the number of digits first: a whole number with more digits has a larger leading place value."
				}
			}
			return "Compare place by place from left to right starting at the largest place value to find the first place where the digits differ."
		}
		expParts := strings.Split(strings.TrimSpace(expected), ",")
		norm := g4StripCompareWholeThousands(g4CleanMath(answer), expected)
		norm = strings.NewReplacer(";", ",", "<", ",", ">", ",").Replace(norm)
		rawGot := strings.Split(norm, ",")
		var gotParts []string
		for _, p := range rawGot {
			p = strings.TrimSpace(p)
			if p != "" {
				gotParts = append(gotParts, p)
			}
		}
		if len(expParts) == 3 && len(gotParts) == 3 {
			if gotParts[0] == expParts[2] && gotParts[1] == expParts[1] && gotParts[2] == expParts[0] {
				return "That lists the numbers from greatest to least. Check the prompt: order them from least to greatest."
			}
			if len(expParts[0]) < len(expParts[1]) && gotParts[0] != expParts[0] {
				if len(expParts[0]) == 3 && len(expParts[1]) == 4 {
					return "Compare digit counts first: a 3-digit number has 0 thousands, so it is smaller than any 4-digit number."
				}
				return "Compare digit counts first: a whole number with fewer digits is always smaller than one with more digits."
			}
			wantSet := map[string]int{expParts[0]: 1, expParts[1]: 1, expParts[2]: 1}
			sameTriple := true
			for _, gp := range gotParts {
				if wantSet[gp] == 0 {
					sameTriple = false
					break
				}
				wantSet[gp]--
			}
			if sameTriple {
				return "Compare the two out-of-order numbers from left to right starting at the largest place value to see which is smaller."
			}
		}
		return "Order all three given numbers from smallest to largest, separated by commas."

	case "arith.estimate.sum":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4EstPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				op := m[2]
				b, _ := strconv.Atoi(m[3])
				ra, rb := g4Round100(a), g4Round100(b)
				exact := a + b
				other := ra - rb
				if op == "-" {
					exact = a - b
					other = ra + rb
				}
				if sub == exact {
					return fmt.Sprintf("%d is the exact result. Round each number to the nearest hundred first (%d -> %d and %d -> %d), then combine the rounded hundreds.", sub, a, ra, b, rb)
				}
				if sub == g4Round100(exact) && sub != exp {
					return fmt.Sprintf("That rounds the exact answer afterward. Round each number to the nearest hundred first (%d -> %d and %d -> %d), then combine.", a, ra, b, rb)
				}
				if sub == other {
					if op == "-" {
						return fmt.Sprintf("%d adds the rounded hundreds (%d + %d). Check the minus sign — subtract the rounded hundreds instead.", sub, ra, rb)
					}
					return fmt.Sprintf("%d subtracts the rounded hundreds (%d - %d). Check the plus sign — add the rounded hundreds instead.", sub, ra, rb)
				}
				if sub%100 == 0 {
					return "Check each number's tens digit against 5 (halfway at 50) to round both numbers to the nearest hundred before combining."
				}
				if op == "-" {
					return "Numbers rounded to the nearest hundred end in 00. Check the last two digits, round each number to the nearest hundred first, then subtract the rounded hundreds."
				}
				return "Numbers rounded to the nearest hundred end in 00. Check the last two digits, round each number to the nearest hundred first, then add the rounded hundreds."
			}
		}
		return ""

	case "arith.add.missing_addend":
		sub, err := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(trimmedAns, "−", "-"), " ", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if sub < 0 {
				return "Subtract the smaller known part from the larger whole total so the missing addend is not negative."
			}
			nums := g4InterpNumsRe.FindAllString(question, -1)
			if len(nums) >= 2 {
				n1, _ := strconv.Atoi(nums[0])
				n2, _ := strconv.Atoi(nums[1])
				if sub == n1+n2 {
					return fmt.Sprintf("%d adds %d and %d together. Because one number is already the whole total, subtract the known part from the whole instead.", sub, n1, n2)
				}
			}
			if sub == exp-10 || sub == exp+10 {
				return "The ones digit matches. Recheck the tens difference between the whole total and the known part."
			}
			if sub/10 == exp/10 && (sub == exp-1 || sub == exp+1) {
				return "The tens digit matches. Recheck the ones difference between the whole total and the known part."
			}
		}
		return ""

	case "arith.ops.making_ten":
		sub, err := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if m := g4MakeTenJumpRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				nextTen := a + (10 - a%10)
				if sub == nextTen {
					return fmt.Sprintf("%d is the next ten itself. How much do you add to %d to land on %d?", nextTen, a, nextTen)
				}
				return fmt.Sprintf("Find how much to add to %d to reach the next ten (%d).", a, nextTen)
			}
			if strings.Contains(question, "leftover part") {
				if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
					a, _ := strconv.Atoi(m[1])
					b, _ := strconv.Atoi(m[2])
					need := 10 - (a % 10)
					if sub == need {
						return fmt.Sprintf("%d is the first jump that reaches %d. Now find how much of %d is left over after taking %d.", need, a+need, b, need)
					}
					if sub == a+b {
						return fmt.Sprintf("%d is the full sum. Here enter only the leftover part of %d after bridging to %d.", sub, b, a+need)
					}
					return fmt.Sprintf("First find the jump from %d to %d, then take that jump away from %d to find the leftover part.", a, a+need, b)
				}
				return ""
			}
			if m := g4AddPairRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				need := 10 - (a % 10)
				nextTen := a + need
				if sub == nextTen {
					return fmt.Sprintf("%d reaches the next ten, yet there is still a leftover part of %d to add.", nextTen, b)
				}
				if sub == nextTen+b {
					return fmt.Sprintf("Take the first jump (%d) out of %d before adding the leftover above %d.", need, b, nextTen)
				}
				if sub == exp-10 || sub == exp+10 {
					return "Check the tens place after bridging through the next ten."
				}
				if sub == exp-1 || sub == exp+1 {
					return "Recheck the leftover part after hopping to the next ten."
				}
			}
		}
		return ""

	case "arith.sub.double":
		sub, err := strconv.Atoi(strings.ReplaceAll(strings.ReplaceAll(trimmedAns, "−", "-"), " ", ""))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil && sub != exp {
			if sub < 0 {
				return "Subtract the smaller number from the larger number so the difference is not negative."
			}
			var a, b int
			if m := g4SubPairRe.FindStringSubmatch(question); m != nil {
				a, _ = strconv.Atoi(m[1])
				b, _ = strconv.Atoi(m[2])
			} else if nums := g4InterpNumsRe.FindAllString(question, -1); len(nums) >= 2 {
				n1, _ := strconv.Atoi(nums[0])
				n2, _ := strconv.Atoi(nums[1])
				a, b = n1, n2
				if b > a {
					a, b = b, a
				}
			}
			if a > 0 && b > 0 {
				if sub == a+b {
					return fmt.Sprintf("%d is the sum %d + %d. Subtract the smaller number from the larger number instead.", sub, a, b)
				}
				if a%10 == b%10 && exp%10 == 0 && sub == exp/10 {
					return fmt.Sprintf("The ones match (%d - %d = 0), so keep the 0 in the ones place instead of dropping it.", a%10, b%10)
				}
			}
			if sub == exp-10 || sub == exp+10 {
				return "The ones digit matches. Check the tens column (no trade from the tens is needed here)."
			}
			if sub/10 == exp/10 && (sub == exp-1 || sub == exp+1) {
				return "The tens digit matches. Recheck the ones subtraction carefully."
			}
			if a > 0 && b > 0 && a-b == exp {
				tensWord := func(n int) string {
					if n == 1 {
						return "1 ten"
					}
					return fmt.Sprintf("%d tens", n)
				}
				if sub > a {
					return fmt.Sprintf("Can taking away %d from %d leave more than %d? Subtract tens from tens and ones from ones.", b, a, a)
				}
				if a%10 == b%10 && sub%10 != 0 {
					return fmt.Sprintf("Both numbers have %d in the ones place. What digit belongs in the ones place when you subtract %d from %d?", a%10, b%10, a%10)
				}
				if sub%10 == exp%10 && sub/10 != exp/10 {
					return fmt.Sprintf("The ones digit matches. Recheck the tens column (%s minus %s, with no trade needed here).", tensWord(a/10), tensWord(b/10))
				}
				if exp >= 10 && sub >= 10 && sub/10 == exp/10 && sub%10 != exp%10 {
					return fmt.Sprintf("The tens digit matches. Recheck the ones column (%d minus %d).", a%10, b%10)
				}
				return fmt.Sprintf("Subtract the ones (%d minus %d) and the tens (%s minus %s) separately; no trade from the tens is needed here.", a%10, b%10, tensWord(a/10), tensWord(b/10))
			}
		}
		return ""

	case "arith.order_ops.basic":
		if g4ChoiceBlockRe.MatchString(question) {
			stemLow := strings.ToLower(strings.SplitN(question, "\n\nA)", 2)[0])
			chosen := strings.ToLower(g4ChoiceText(question, trimmedAns))
			expLow := strings.ToLower(strings.TrimSpace(expected))
			if strings.Contains(stemLow, "which calculation must you do first") {
				if strings.Contains(stemLow, "(") {
					return "Parentheses always come first, even before multiplying outside them. Check the operation inside the parentheses."
				}
				return "Without parentheses, multiply the equal groups first before adding or subtracting."
			}
			expParen := strings.Contains(expLow, "(")
			gotParen := strings.Contains(chosen, "(")
			if expParen && !gotParen {
				return "In this story, the addition or subtraction happens inside every group, so put it in parentheses before multiplying."
			}
			if !expParen && gotParen {
				return "Parentheses repeat that addition or subtraction across every group. Here, multiply the equal groups first and add or subtract the separate amount once."
			}
			if (strings.Contains(expLow, "-") && strings.Contains(chosen, "+")) || (strings.Contains(expLow, "+") && strings.Contains(chosen, "-")) {
				return "Check whether the story adds more items or removes items, and match the plus or minus sign."
			}
			return "Check which two numbers belong inside each group and which operation matches the story."
		}
		sub, err := strconv.Atoi(trimmedAns)
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && (errE != nil || sub != exp) {
			if m := g4OrderAddRightRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				c, _ := strconv.Atoi(m[3])
				if sub == (a+b)*c {
					return fmt.Sprintf("%d added %d + %d first, then multiplied by %d. Multiply the equal groups (%d x %d) first, then add %d.", sub, a, b, c, b, c, a)
				}
				if sub == b*c {
					return fmt.Sprintf("%d is only the multiplication step (%d x %d). Now finish adding %d.", sub, b, c, a)
				}
			}
			if m := g4OrderSubRightRe.FindStringSubmatch(question); m != nil {
				d, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				c, _ := strconv.Atoi(m[3])
				if sub == (d-b)*c {
					return fmt.Sprintf("%d subtracted %d - %d first, then multiplied by %d. Multiply the equal groups (%d x %d) first, then subtract from %d.", sub, d, b, c, b, c, d)
				}
				if sub == b*c {
					return fmt.Sprintf("%d is only the multiplication step (%d x %d). Now subtract that product from %d.", sub, b, c, d)
				}
				if sub == d+b*c {
					return fmt.Sprintf("Multiply %d x %d first, then check the minus sign and subtract from %d instead of adding.", b, c, d)
				}
			}
			if m := g4OrderMulLeftRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				c, _ := strconv.Atoi(m[3])
				if sub == a*(b+c) {
					return fmt.Sprintf("%d added %d + %d before multiplying. Multiply the equal groups (%d x %d) first, then add %d.", sub, b, c, a, b, c)
				}
				if sub == a*b {
					return fmt.Sprintf("%d is only the multiplication step (%d x %d). Now finish adding %d.", sub, a, b, c)
				}
			}
			if m := g4OrderMulSubLeftRe.FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				c, _ := strconv.Atoi(m[3])
				if sub == a*(b-c) {
					return fmt.Sprintf("%d subtracted %d - %d before multiplying. Multiply the equal groups (%d x %d) first, then subtract %d.", sub, b, c, a, b, c)
				}
				if sub == a*b {
					return fmt.Sprintf("%d is only the multiplication step (%d x %d). Now finish subtracting %d.", sub, a, b, c)
				}
			}
		}
		return ""

	case "arith.time.elapsed":
		lowQ := strings.ToLower(question)
		if g4ChoiceBlockRe.MatchString(question) {
			chosen := g4ChoiceText(question, trimmedAns)
			if chosen == "" {
				return ""
			}
			qHM := g4ClockHourRe.FindStringSubmatch(question)
			cHM := g4ClockHourRe.FindStringSubmatch(chosen)
			if strings.Contains(lowQ, "starts at") {
				if qHM != nil && cHM != nil && qHM[1] == cHM[1] {
					return "Check the hour: crossing :00 moves into the next hour. Bridge to :00 first (60 minutes per hour), then add the remaining minutes."
				}
				return "Bridge forward to the next whole hour (:00) first using 60 minutes per hour, then add the leftover minutes."
			}
			if strings.Contains(lowQ, "ends at") {
				if qHM != nil && cHM != nil && qHM[1] == cHM[1] {
					return "Check the hour: counting back past :00 moves into the previous hour. Step back to :00 first, then subtract the remaining minutes from 60."
				}
				return "Count back to :00 first, then step back the remaining minutes from 60 into the previous hour."
			}
			return ""
		}
		cleanTime := strings.TrimSpace(g4CleanMath(trimmedAns))
		lowTime := strings.ToLower(cleanTime)
		for _, suf := range []string{"minutes.", "minutes", "minute.", "minute", "mins.", "mins", "min.", "min"} {
			if strings.HasSuffix(lowTime, suf) {
				preIdx := len(lowTime) - len(suf) - 1
				if preIdx >= 0 && lowTime[preIdx] >= 'a' && lowTime[preIdx] <= 'z' {
					continue
				}
				cleanTime = strings.TrimSpace(cleanTime[:len(cleanTime)-len(suf)])
				break
			}
		}
		sub, err := strconv.Atoi(strings.TrimSpace(cleanTime))
		if err == nil {
			if m := g4TimePairRe.FindStringSubmatch(question); m != nil {
				sH, _ := strconv.Atoi(m[1])
				sM, _ := strconv.Atoi(m[2])
				eH, _ := strconv.Atoi(m[3])
				eM, _ := strconv.Atoi(m[4])
				if eH > sH {
					base100 := (eH*100 + eM) - (sH*100 + sM)
					if sub == base100 {
						return fmt.Sprintf("%d treats an hour like 100 minutes. An hour has 60 minutes: bridge from %d:%02d to %d:00 first, then add %d minutes.", sub, sH, sM, eH, eM)
					}
					minDiff := sM - eM
					if minDiff < 0 {
						minDiff = -minDiff
					}
					if sub == minDiff && sub != (60-sM)+eM {
						return fmt.Sprintf("Notice the hour changed from %d to %d: bridge to %d:00 first instead of subtracting only the minute digits.", sH, eH, eH)
					}
					if eM > 0 && sub == 60-sM && sub != (60-sM)+eM {
						return fmt.Sprintf("%d minutes bridges only to %d:00. Remember to add the %d minutes past %d:00.", sub, eH, eM, eH)
					}
					if sub == sM+eM && sub != (60-sM)+eM {
						return fmt.Sprintf("Do not add %d and %d directly. Bridge from %d:%02d to %d:00 first (60 minutes per hour), then add %d minutes.", sM, eM, sH, sM, eH, eM)
					}
					if sub != (60-sM)+eM {
						return fmt.Sprintf("Bridge from %d:%02d to %d:00 first (60 minutes per hour), then add %d minutes.", sH, sM, eH, eM)
					}
				} else if eH == sH && sub != eM-sM {
					if sub == sM+eM {
						return fmt.Sprintf("Both times are in the same hour: subtract %d from %d instead of adding.", sM, eM)
					}
					return fmt.Sprintf("Both times are in the same hour: find how many minutes pass from :%02d to :%02d.", sM, eM)
				}
			}
		}
		return ""

	case "arith.word.comparison":
		sub, err := strconv.Atoi(strings.ReplaceAll(trimmedAns, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil {
			return ""
		}
		nums := g4CommaNumsRe.FindAllString(question, -1)
		if len(nums) >= 2 {
			n1, _ := strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			n2, _ := strconv.Atoi(strings.ReplaceAll(nums[1], ",", ""))
			lowQ := strings.ToLower(question)
			switch {
			case strings.Contains(lowQ, "altogether"):
				if sub == n1*n2 {
					return "That is only the larger group's amount. Remember to add both groups together for the altogether total."
				}
				if sub == n1+n2 {
					return fmt.Sprintf("%d is %d + %d. 'Times as many' means equal groups first (multiply), then add both groups together.", sub, n1, n2)
				}
				if sub == n1+(n1+n2) {
					return fmt.Sprintf("'Times as many' means equal groups (%d x %d), not adding %d more, before adding both groups together.", n1, n2, n2)
				}
				if n2 > 0 && n1%n2 == 0 && sub == n1/n2 {
					return fmt.Sprintf("Check which group is larger: multiply %d by %d first, then add both groups together.", n1, n2)
				}
			case strings.Contains(lowQ, "how many times as many") || strings.Contains(lowQ, "how many times as long"):
				if sub == n1-n2 {
					return fmt.Sprintf("%d is the difference %d - %d. 'How many times as many/long' asks how many equal groups fit (divide), not the difference.", sub, n1, n2)
				}
				if sub == n1*n2 {
					return fmt.Sprintf("%d multiplies %d x %d. 'How many times as many/long' asks how many groups of %d fit in %d (divide).", sub, n1, n2, n2, n1)
				}
			case strings.Contains(lowQ, "how many more") || (strings.Contains(lowQ, "how many ") && strings.Contains(lowQ, "longer than")):
				if n2 > 0 && n1%n2 == 0 && sub == n1/n2 {
					return fmt.Sprintf("%d is %d / %d. 'How many more/longer' asks for the difference between the two amounts (subtract), not times as many.", sub, n1, n2)
				}
				if sub == n1+n2 {
					return fmt.Sprintf("%d is the sum %d + %d. 'How many more/longer' asks for the difference between %d and %d (subtract).", sub, n1, n2, n1, n2)
				}
			case strings.Contains(lowQ, "that is") && strings.Contains(lowQ, "times as "):
				if sub == n1*n2 {
					return "Check which item is smaller: the given amount is already the larger one, so divide into equal parts instead of multiplying."
				}
				if sub == n1-n2 {
					return fmt.Sprintf("%d is the difference %d - %d. 'Times as many/long' compares equal groups (divide), not a difference.", sub, n1, n2)
				}
			case strings.Contains(lowQ, "that is") && (strings.Contains(lowQ, "more ") || strings.Contains(lowQ, "longer than")):
				if n2 > 0 && n1%n2 == 0 && sub == n1/n2 {
					return fmt.Sprintf("%d is %d / %d. 'More/longer' compares by difference (subtract), not equal groups.", sub, n1, n2)
				}
				if sub == n1+n2 {
					return "Check which item is smaller: the given amount is already the larger one, so subtract instead of adding."
				}
			case strings.Contains(lowQ, "times as many") || strings.Contains(lowQ, "times as long"):
				if sub == n1+n2 {
					return fmt.Sprintf("%d is %d + %d. 'Times as many/long' means equal groups (multiply), not adding on.", sub, n1, n2)
				}
				if exp == n1*n2 && (sub == exp+n1 || sub == exp+n2) {
					return "Which amount does the question ask for? Would you count both amounts or just the larger one?"
				}
			case strings.Contains(lowQ, "more ") || strings.Contains(lowQ, "longer than"):
				if sub == n1*n2 {
					return fmt.Sprintf("%d is %d x %d. 'More/longer' adds a single extra amount rather than making equal groups.", sub, n1, n2)
				}
				diff := n1 - n2
				if diff < 0 {
					diff = -diff
				}
				if sub == diff && exp == n1+n2 {
					return fmt.Sprintf("Check which group has more: add %d and %d instead of subtracting.", n1, n2)
				}
			}
		}
		return g4DiagnoseFallback(gradingType, expected, answer)

	case "arith.word.multi_step":
		if g4ChoiceBlockRe.MatchString(question) {
			return g4DiagnoseMultiStepEquation(question, expected, trimmedAns)
		}
		cleanM, strippedDol := g4StripDollarUnit(question, trimmedAns)
		if strippedDol && strings.HasSuffix(cleanM, ".00") {
			cleanM = strings.TrimSuffix(cleanM, ".00")
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanM, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil {
			return ""
		}
		nums := g4CommaNumsRe.FindAllString(question, -1)
		lowQ := strings.ToLower(question)
		switch {
		case strings.Contains(lowQ, "harbor store sells") && len(nums) >= 4:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			d, _ := strconv.Atoi(nums[3])
			if sub == a*b || sub == c*d {
				return "That finds only one group of coils. Multiply the packs and the boxes separately, then add both products together."
			}
			if sub == a+b+c+d {
				return "Each pack and each box holds equal groups, so multiply inside each group first before adding the two totals."
			}
			return "Use three steps: multiply packs by coils per pack, multiply boxes by coils per box, then add both products."
		case strings.Contains(lowQ, "packs ") && strings.Contains(lowQ, "remain?") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			if sub == a*b {
				return "That finishes Step 1 (total packed), not the final question — now subtract the items removed."
			}
			if sub == a*b+c {
				return "Check Step 2: removing items decreases the Step 1 total rather than increasing it."
			}
			if sub == a+b-c || sub == a+b+c {
				return fmt.Sprintf("Step 1 has %d equal groups of %d (multiply %d x %d), not %d + %d.", a, b, a, b, a, b)
			}
		case strings.Contains(lowQ, "packs ") && strings.Contains(lowQ, "are there in all?") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			if sub == a*b {
				return "That finishes Step 1 (total packed) — now add the extra items received."
			}
			if sub == a*b-c {
				return "Check Step 2: receiving more items increases the Step 1 total rather than decreasing it."
			}
			if sub == a+b+c || sub == a+b-c {
				return fmt.Sprintf("Step 1 has %d equal groups of %d (multiply %d x %d), not %d + %d.", a, b, a, b, a, b)
			}
		case strings.Contains(lowQ, "lantern kit") && len(nums) >= 3:
			n0, _ := strconv.Atoi(nums[0])
			n1, _ := strconv.Atoi(nums[1])
			n2, _ := strconv.Atoi(nums[2])
			a, b, c := n0, n1, n2
			if strings.Contains(lowQ, "builder assembles") {
				c, a, b = n0, n1, n2
			}
			if sub == a+b {
				return "That is the number of panes for 1 kit — now multiply by the number of kits."
			}
			if sub == a+b*c || sub == a*c+b {
				return "Every kit needs BOTH top panes and side panes — add the panes in 1 kit first, then multiply by the number of kits."
			}
		case strings.Contains(lowQ, "to pack all of the fish") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			total := a + b
			if sub == total {
				return "That is the Step 1 total number of fish — now divide by the crate size to find how many crates are needed."
			}
			if c > 0 {
				qVal, rem := total/c, total%c
				if rem > 0 && sub == qVal {
					return fmt.Sprintf("Packing %d fish fills %s. That leaves %d fish. Is there room for the rest?", qVal*c, g4CountedUnit(qVal, "crate", "crates"), rem)
				}
				if rem == 0 && sub == qVal+1 {
					return fmt.Sprintf("%d divides evenly by %d with 0 left over. Would another crate have any fish in it?", total, c)
				}
				if sub == rem && sub != exp {
					return fmt.Sprintf("%d is the leftover number of fish, not the number of crates. Divide %d by %d to find how many crates are needed.", rem, total, c)
				}
				if sub == total*c {
					return fmt.Sprintf("Divide the %d total fish into groups of %d per crate instead of multiplying.", total, c)
				}
			}
		case strings.Contains(lowQ, "sets aside") && len(nums) >= 3:
			total, _ := strconv.Atoi(nums[0])
			u, _ := strconv.Atoi(nums[1])
			g, _ := strconv.Atoi(nums[2])
			if sub == total-u {
				return "That finishes Step 1 (rolls left to pack) — now divide equally among the baskets."
			}
			if g > 0 && total%g == 0 && sub == total/g {
				return "Remember to subtract the rolls set aside for display before dividing among the baskets."
			}
		case strings.Contains(lowQ, "shares all the markers") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			if sub == a*b {
				return "That finishes Step 1 (total markers) — now divide equally among the tables."
			}
			if sub == a*b*c {
				return fmt.Sprintf("Sharing %d total markers equally among %d tables calls for division, not multiplying by %d.", a*b, c, c)
			}
		case strings.Contains(lowQ, "dollars are left in the budget") && len(nums) >= 5:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			qPrice, _ := strconv.Atoi(nums[4])
			spent := a*p + c*qPrice
			if sub == spent {
				return "That is the total amount spent — now subtract the amount spent from the budget to see how many dollars are left."
			}
			if sub == a*p || sub == c*qPrice {
				return "That is only one of the two purchases. Add both purchases together, then subtract the total spent from the budget."
			}
			if sub == budget+spent {
				return "Check reasonableness: buying gear spends money from the budget, so less than the starting budget should remain."
			}
			if sub == budget-a*p || sub == budget-c*qPrice {
				return "Remember to subtract BOTH purchases (helmets and vests) from the budget."
			}
		case strings.Contains(lowQ, "dollars does the club spend altogether") && len(nums) >= 5:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			qPrice, _ := strconv.Atoi(nums[4])
			spent := a*p + c*qPrice
			if sub == budget-spent {
				return "That is the amount left in the budget — the question asks how many dollars the club spends altogether."
			}
			if sub == a*p || sub == c*qPrice {
				return "Remember to add BOTH purchases (helmets and vests) to find the total spent altogether."
			}
		case strings.Contains(lowQ, "refund") && strings.Contains(lowQ, "spend on each vest") && len(nums) >= 4:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if sub == budget+a*p {
				return "That is the total budget after the refund — now divide equally among the vests."
			}
			if sub == a*p {
				return "That is only the refund amount — add it to the starting budget and then divide among the vests."
			}
			if c > 0 && budget-a*p > 0 && (budget-a*p)%c == 0 && sub == (budget-a*p)/c {
				return "A refund adds money back into the budget rather than subtracting from it."
			}
		case strings.Contains(lowQ, "spend on each vest") && len(nums) >= 4:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if sub == budget-a*p {
				return "That is the remaining budget after helmets — now divide equally among the vests."
			}
			if sub == a*p {
				return "That is only the cost of the helmets — subtract from the budget and then divide among the vests."
			}
			if c > 0 && budget+a*p > 0 && (budget+a*p)%c == 0 && sub == (budget+a*p)/c {
				return "Buying helmets spends money from the budget rather than adding to it."
			}
		case strings.Contains(lowQ, "how many meters long is each remaining piece") && len(nums) >= 4:
			total, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if sub == total-a*b {
				return "That is the remaining rope after cutting — now divide equally among the remaining pieces."
			}
			if sub == a*b {
				return "That is only the length cut off in Step 1 — subtract from the total rope and then divide among the remaining pieces."
			}
			if c > 0 && total+a*b > 0 && (total+a*b)%c == 0 && sub == (total+a*b)/c {
				return "Cutting off rope takes length away from the starting rope rather than adding to it."
			}
		case strings.Contains(lowQ, "joins ") && strings.Contains(lowQ, "how many meters long is each piece") && len(nums) >= 4:
			total, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if sub == total+a*b {
				return "That is the total rope after joining the extra pieces — now divide equally among the pieces."
			}
			if sub == a*b {
				return "That is only the added rope length — add it to the starting rope and then divide equally."
			}
			if c > 0 && total-a*b > 0 && (total-a*b)%c == 0 && sub == (total-a*b)/c {
				return "Joining extra pieces adds length to the starting rope rather than subtracting from it."
			}
		case strings.Contains(lowQ, "meters of rope are left") && len(nums) >= 5:
			total, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			d, _ := strconv.Atoi(nums[4])
			used := a*b + c*d
			if sub == used {
				return "That is the total rope cut off — now subtract from the starting length to see how many meters are left."
			}
			if sub == total-a*b || sub == total-c*d {
				return "Remember to subtract BOTH sets of cut pieces from the starting rope."
			}
			if sub == a*b || sub == c*d {
				return "That is only one set of cut pieces. Add both cut lengths together, then subtract from the starting rope."
			}
		case strings.Contains(lowQ, "meters of rope does the crew cut altogether") && len(nums) >= 5:
			total, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			d, _ := strconv.Atoi(nums[4])
			used := a*b + c*d
			if sub == total-used {
				return "That is the rope left over — the question asks how many meters the crew cuts altogether."
			}
			if sub == a*b || sub == c*d {
				return "Remember to add BOTH sets of cut pieces to find the total rope cut altogether."
			}
		}
		return g4DiagnoseFallback(gradingType, expected, cleanM)

	case "prealg.func.rule":
		if g4ChoiceBlockRe.MatchString(question) {
			return "Write the first four or five numbers. Mark each one odd or even. Do the marks stay the same or change each time? Check which comes first."
		}
		cleanPat := trimmedAns
		if c, stripped := g4StripPatternNoun(question, cleanPat); stripped {
			cleanPat = c
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(cleanPat, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil || sub == exp {
			return ""
		}
		nums := g4CommaNumsRe.FindAllString(question, -1)
		lowQ := strings.ToLower(question)
		switch {
		case strings.Contains(lowQ, "ones digit") && len(nums) >= 3:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			if sub >= 10 {
				return "The question asks for the ones digit only — a single digit from 0 to 9."
			}
			if d%10 == 5 && sub == (exp+5)%10 {
				return "Check whether the target position is odd or even — odd positions keep the starting ones digit and even positions shift by 5."
			}
			if d%10 == 5 {
				return "Write the first four ones digits. Which digits repeat? Is the position you need odd or even?"
			}
			if d%10 == 0 && sub != s%10 {
				return fmt.Sprintf("Adding %d adds 0 to the ones place every step, so every term keeps the same ones digit as %d.", d, s)
			}
		case strings.Contains(lowQ, "rule 'add ") && len(nums) >= 6:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[5])
			if n >= 5 && sub == s+3*d {
				return "That is the 4th number in the pattern — keep applying the rule until you reach the requested position."
			}
			if sub == exp-d || sub == exp+d {
				return "Count the positions carefully from the 1st number — check whether you stopped one step early or went one step too far."
			}
		case strings.Contains(lowQ, "rule 'subtract ") && len(nums) >= 6:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[5])
			if n >= 5 && sub == s-3*d {
				return "That is the 4th number in the pattern — keep subtracting until you reach the requested position."
			}
			if sub == exp-d || sub == exp+d {
				return "Count the positions carefully from the 1st number — check whether you stopped one step early or went one step too far."
			}
		case strings.Contains(lowQ, "rule 'multiply by ") && len(nums) >= 6:
			s, _ := strconv.Atoi(nums[0])
			m, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[5])
			t3 := s * m * m
			if sub == t3+m {
				return fmt.Sprintf("This rule multiplies each number by %d rather than adding %d.", m, m)
			}
			if n == 5 && sub == t3*m {
				return "That is the 4th number in the pattern — multiply one more time to reach the 5th number."
			}
		case strings.Contains(lowQ, "permanent corner stars") && len(nums) >= 9:
			b, _ := strconv.Atoi(nums[0])
			r, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[len(nums)-1])
			if sub == r*n {
				return fmt.Sprintf("Remember the %d permanent corner stars that stay on every banner, plus %d panels of %d.", b, n, r)
			}
			if sub == b+4*r && n >= 5 {
				return "That is Figure 4 — keep going until you reach the requested figure."
			}
		case strings.Contains(lowQ, "tile border") && len(nums) >= 10:
			t1, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[2])
			if sub == t1+3*d {
				return "That is Figure 4 — keep adding squares until you reach the requested figure."
			}
			if sub == exp-d || sub == exp+d {
				return "Check the figure number carefully — Figure 1 already starts with the first count, so count the steps after Figure 1."
			}
		case strings.Contains(lowQ, "1-by-1 square") || strings.Contains(lowQ, "figure 1 is 1 by 1"):
			n, _ := strconv.Atoi(nums[len(nums)-1])
			if sub == 9+5*(n-3) {
				return "Square figures grow by larger jumps each time (+3, +5, +7, ...) — multiply the figure's rows by its columns."
			}
			return "Each square figure has side length equal to its figure number. Multiply rows by columns to count the total squares."
		case strings.Contains(lowQ, "tiles in every row") || (strings.Contains(lowQ, "wide") && strings.Contains(lowQ, "tall")):
			return "Multiply the number of rows by the number of tiles in each row to count the total tiles."
		}
		return "Write out the terms step by step from the starting number or Figure 1 and check the requested position."

	case "arith.dec.add":
		cleaned := g4StripFracUnit(question, g4CleanMath(trimmedAns))
		if strings.Contains(cleaned, ".") {
			return "Write your answer as a fraction, not a decimal."
		}
		lowQ := strings.ToLower(question)
		if _, _, ud, isRawMixed := g4ParseRawMixedNumber(cleaned); isRawMixed {
			if strings.Contains(lowQ, "with denominator 100") {
				return "Write one single fraction with denominator 100, not a mixed number."
			}
			if strings.Contains(lowQ, "with denominator 10") {
				return "Write one single fraction with denominator 10, not a mixed number."
			}
			if eNum, eDen, eOK := g4ParseSimpleFraction(expected); eOK && eDen == 100 {
				if eNum < 100 {
					return "Rewrite the tenths as hundredths and add over 100 first. Check whether there are 100 hundredths to make 1 whole here."
				}
				if eNum == 100 {
					return "Rewrite the tenths as hundredths and add over 100 first. Check whether any hundredths are left over past 1 whole."
				}
			}
			if ud == 10 {
				return "Rewrite the tenths as hundredths first, and keep denominator 100 for any leftover hundredths past 1 whole (100/100)."
			}
			return "Rewrite the tenths as hundredths and add over 100 first, then check how many hundredths remain past 1 whole (100/100)."
		}
		if subInt, errI := strconv.ParseInt(cleaned, 10, 64); errI == nil {
			if strings.Contains(lowQ, "with denominator 100") {
				return "Write a full fraction with denominator 100, not just the numerator."
			}
			if strings.Contains(lowQ, "with denominator 10") {
				return "Write a full fraction with denominator 10, not just the numerator."
			}
			if eNum, eDen, eOK := g4ParseSimpleFraction(expected); eOK && eDen > 0 && big.NewRat(subInt, 1).Cmp(big.NewRat(eNum, eDen)) == 0 {
				return "That equals 1 whole, yet the question asks for a fraction. Write 1 whole with denominator 100 or 10."
			}
			return "Write your answer as a fraction with denominator 100, not a whole number."
		}
		uNum, uDen, uOK := g4ParseSimpleFraction(cleaned)
		if !uOK {
			return ""
		}
		if strings.Contains(lowQ, "with denominator 100") || strings.Contains(lowQ, "with denominator 10") {
			nums := g4CommaNumsRe.FindAllString(question, -1)
			if len(nums) >= 3 {
				origNum, _ := strconv.ParseInt(nums[0], 10, 64)
				origDen, _ := strconv.ParseInt(nums[1], 10, 64)
				targetDen, _ := strconv.ParseInt(nums[2], 10, 64)
				if uDen == targetDen && uNum == origNum {
					return fmt.Sprintf("The denominator changed to %d while the numerator stayed %d. Multiply or divide both top and bottom by 10 to keep the same value.", targetDen, origNum)
				}
				if targetDen == 10 && origDen == 100 && uNum == origNum*10 {
					return "Going from hundredths (100) to tenths (10) divides by 10 rather than multiplying by 10."
				}
				if targetDen == 10 && origDen == 100 && uDen == 100 && uNum == origNum/10 {
					return "The numerator was divided by 10; divide the denominator 100 by 10 too so the denominator is 10."
				}
				if targetDen == 100 && origDen == 10 && origNum > 0 && uDen == 10 {
					return "Write the equivalent fraction with denominator 100 (multiply both top and bottom by 10)."
				}
				if targetDen == 100 && origDen == 10 && uDen == 100 && uNum == origNum*100 {
					return "Each tenth equals 10 hundredths (not 100). Multiply both top and bottom by 10."
				}
				if targetDen == 100 && origDen == 10 && uDen == 100 && (uNum == origNum+10 || uNum == origNum+90) {
					return "Scale equivalent fractions by multiplying both top and bottom by 10, not by adding."
				}
			}
			return ""
		}
		// KP 2 & KP 3 sum diagnoses: find the tenths numerator a and hundredths numerator b.
		fracRe := regexp.MustCompile(`(\d+)/(100|10)\b`)
		matches := fracRe.FindAllStringSubmatch(question, -1)
		if len(matches) >= 2 {
			var a, b int64
			for _, m := range matches[:2] {
				v, _ := strconv.ParseInt(m[1], 10, 64)
				if m[2] == "10" {
					a = v
				} else {
					b = v
				}
			}
			if a > 0 && b > 0 {
				tenthsWord := fmt.Sprintf("%d tenths", a)
				if a == 1 {
					tenthsWord = "1 tenth"
				}
				if uDen == 110 {
					return fmt.Sprintf("Tenths and hundredths are different-sized pieces. How many hundredths equal %s? Rewrite %d/10 as hundredths before adding, keeping denominator 100.", tenthsWord, a)
				}
				if uDen == 10 {
					return "Keep denominator 100 after rewriting tenths as hundredths."
				}
				if uNum == a+b && uDen == 100 {
					return fmt.Sprintf("Tenths and hundredths are different-sized pieces. How many hundredths equal %s? Rewrite %d/10 as %d/100 before adding %d/100.", tenthsWord, a, a*10, b)
				}
				if uNum == a+10*b && uDen == 100 {
					return fmt.Sprintf("Only the tenths fraction (%d/10) scales by 10. %d/100 is already in hundredths.", a, b)
				}
			}
		}
		return ""

	case "prealg.measure.convert":
		noUnit := strings.TrimRight(strings.TrimSpace(g4CleanMath(trimmedAns)), ".")
		for _, tok := range []string{"kilometers", "kilometer", "centimeters", "centimeter", "milliliters", "milliliter", "kilograms", "kilogram", "liters", "liter", "meters", "meter", "grams", "gram", "inches", "inch", "yards", "yard", "feet", "foot", "pounds", "pound", "ounces", "ounce", "hours", "hour", "minutes", "minute", "seconds", "second", "mins", "secs", "yds", "lbs", "hrs", "km", "cm", "ml", "kg", "yd", "ft", "lb", "oz", "hr", "min", "sec", "in", "m", "g", "l", "s", "h"} {
			if strings.HasSuffix(strings.ToLower(noUnit), tok) {
				cand := strings.TrimSpace(noUnit[:len(noUnit)-len(tok)])
				if g4DigitsCommaRe.MatchString(cand) {
					noUnit = cand
					break
				}
			}
		}
		sub, err := strconv.Atoi(strings.ReplaceAll(noUnit, ",", ""))
		exp, errE := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(expected), ",", ""))
		if err != nil || errE != nil {
			return ""
		}
		nums := g4CommaNumsRe.FindAllString(question, -1)
		lowQ := strings.ToLower(question)
		factor := 0
		switch {
		case strings.Contains(lowQ, "kilometers") || strings.Contains(lowQ, " km ") || strings.Contains(lowQ, "kilograms") || strings.Contains(lowQ, " kg ") || strings.Contains(lowQ, "liters") || strings.Contains(lowQ, " l "):
			factor = 1000
		case strings.Contains(lowQ, "centimeters") || strings.Contains(lowQ, " cm"):
			factor = 100
		case strings.Contains(lowQ, "ounces") || strings.Contains(lowQ, " oz"):
			factor = 16
		case strings.Contains(lowQ, "inches"):
			factor = 12
		case strings.Contains(lowQ, "yards") || strings.Contains(lowQ, " yd "):
			factor = 3
		case strings.Contains(lowQ, "minutes") || strings.Contains(lowQ, "seconds"):
			factor = 60
		}
		if strings.HasPrefix(lowQ, "complete this conversion table") && factor > 0 {
			return g4DiagnoseMeasureTable(question, factor, sub)
		}
		if strings.HasPrefix(lowQ, "convert ") && len(nums) == 1 && factor > 0 {
			n, _ := strconv.Atoi(strings.ReplaceAll(nums[0], ",", ""))
			if sub == n+factor {
				return fmt.Sprintf("Convert larger units to smaller units by multiplying (%d x %d), not adding.", n, factor)
			}
			if factor == 60 && sub == n*100 {
				return fmt.Sprintf("Time uses groups of 60, not 100. Multiply %d by 60.", n)
			}
			if factor == 1000 && sub == n*100 {
				return "Check the conversion factor: 1,000 (not 100) smaller units make 1 larger unit."
			}
			if factor == 100 && sub == n*10 {
				return "Check the conversion factor: 100 centimeters (not 10) make 1 meter."
			}
			return fmt.Sprintf("Each 1 larger unit holds %d smaller units, so multiply %d by %d.", factor, n, factor)
		}
		if strings.HasPrefix(lowQ, "convert ") && len(nums) == 2 && factor > 0 {
			n, _ := strconv.Atoi(nums[0])
			extra, _ := strconv.Atoi(nums[1])
			concat, _ := strconv.Atoi(nums[0] + nums[1])
			if factor == 60 && sub == n*100+extra {
				return "Time uses groups of 60, not 100 — multiply by 60 first, then add the extra units."
			}
			if sub == n*factor {
				return fmt.Sprintf("That converts the larger unit only (%d) — remember to add the extra %d.", n*factor, extra)
			}
			if sub == concat && concat != exp {
				if factor == 100 || factor == 1000 {
					return fmt.Sprintf("Watch the place-value zeros — convert %d first (%d x %d = %d), then add %d.", n, n, factor, n*factor, extra)
				}
				return fmt.Sprintf("Do not place the numbers side by side — convert %d first (%d x %d = %d), then add %d.", n, n, factor, n*factor, extra)
			}
			if factor == 1000 && sub == n*100+extra {
				return "Check the conversion factor: 1,000 (not 100) smaller units make 1 larger unit."
			}
			if factor == 100 && sub == n*10+extra {
				return "Check the conversion factor: 100 centimeters (not 10) make 1 meter."
			}
			return fmt.Sprintf("Convert the larger unit first (%d x %d), then add the extra %d.", n, factor, extra)
		}
		if (strings.HasPrefix(lowQ, "the first ") || strings.HasPrefix(lowQ, "first ")) && len(nums) == 3 && factor > 0 {
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			m1, o1 := a*factor+b, c
			m2, o2 := b*factor+c, a
			diff1 := m1 - o1
			if diff1 < 0 {
				diff1 = -diff1
			}
			diff2 := m2 - o2
			if diff2 < 0 {
				diff2 = -diff2
			}
			if strings.Contains(lowQ, "altogether") {
				if (m1+o1 == exp && sub == diff1) || (m2+o2 == exp && sub == diff2) {
					return "The question asks for the combined total altogether: add after converting to the same unit."
				}
				if (m1+o1 == exp && sub == m1) || (m2+o2 == exp && sub == m2) {
					return "That converts the mixed amount only. Finish Step 2 by adding the other amount."
				}
				return "Convert the mixed measurement into the smaller unit first, then add both amounts together."
			} else if strings.Contains(lowQ, "than the smaller") {
				if (diff1 == exp && sub == m1+o1) || (diff2 == exp && sub == m2+o2) {
					return "The question asks how much larger one amount is than the other: subtract after converting to the same unit."
				}
				if (diff1 == exp && sub == m1) || (diff2 == exp && sub == m2) {
					return "That converts the mixed amount only. Finish Step 2 by subtracting the smaller amount from the larger amount."
				}
				return "Convert the mixed measurement into the smaller unit first, then subtract the smaller amount from the larger amount."
			}
		}
		return ""

	case "stat.data.line_plot":
		lowQ := strings.ToLower(question)
		if g4ChoiceBlockRe.MatchString(question) {
			if strings.Contains(lowQ, "numerical data") {
				return "Numerical data comes from counting or measuring with numbers. Look for the question whose answers are numbers rather than categories or words."
			}
			if strings.Contains(lowQ, "categorical data") {
				return "Categorical data sorts answers into named groups or labels. Look for the question whose answers are words or categories rather than counts or measurements."
			}
			return ""
		}
		if strings.HasPrefix(lowQ, "scaled bar graph (") {
			return "Check the bar graph scale first, read the exact height of each named bar, then add or subtract carefully."
		}
		if strings.HasPrefix(lowQ, "make a line plot (") {
			expCounts, expOK := g4ParseLinePlotCounts(expected)
			userCounts, userOK := g4ParseLinePlotCounts(trimmedAns)
			if expOK && userOK {
				expTot, userTot := 0, 0
				for _, v := range expCounts {
					expTot += v
				}
				for _, v := range userCounts {
					userTot += v
				}
				if userTot != expTot {
					markWord := "X-marks"
					if userTot == 1 {
						markWord = "X-mark"
					}
					check := "Which stack is missing an X?"
					if userTot > expTot {
						check = "Which stack has an extra X?"
					}
					return fmt.Sprintf("You placed %d %s, but there are %d measurements in the list. Match each X to a measurement. %s", userTot, markWord, expTot, check)
				}
				return fmt.Sprintf("You placed all %d X-marks, yet at least one stack height does not match the list: count how many times each value appears.", expTot)
			}
			return ""
		}
		cleaned := g4CleanMath(trimmedAns)
		countCleaned, _ := g4StripLinePlotCountNoun(lowQ, cleaned)
		if strings.Contains(lowQ, "at least") || strings.Contains(lowQ, "more than") || strings.Contains(lowQ, "less than") {
			sub, errS := strconv.Atoi(countCleaned)
			exp, errE := strconv.Atoi(strings.TrimSpace(expected))
			if errS == nil && errE == nil && sub != exp {
				if strings.Contains(lowQ, "at least") && sub < exp {
					return "'At least' includes marks right on that value as well as every mark to its right."
				}
				if strings.Contains(lowQ, "more than") && sub > exp {
					return "'More than' counts only marks strictly to the right: do not include marks right on that value."
				}
				if strings.Contains(lowQ, "less than") && sub > exp {
					return "'Less than' counts only marks strictly to the left: do not include marks right on that value."
				}
				return "Recheck each X-mark that fits the condition on the line plot and count each X once."
			}
			return ""
		}
		if strings.Contains(lowQ, "how many ") {
			if sub, errS := strconv.Atoi(countCleaned); errS == nil {
				if exp, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil && sub != exp {
					return "Count each X-mark above the matching tick (or across the whole plot) carefully."
				}
			}
		}
		// Strip optional matching length unit before rational diagnosis.
		lenCleaned := cleaned
		lowLen := strings.ToLower(lenCleaned)
		for _, suf := range []string{"inches.", "inches", "inch.", "inch", "in.", "in", "feet.", "feet", "foot.", "foot", "ft.", "ft"} {
			if strings.HasSuffix(lowLen, suf) {
				preIdx := len(lowLen) - len(suf) - 1
				if preIdx >= 0 && lowLen[preIdx] >= 'a' && lowLen[preIdx] <= 'z' {
					continue
				}
				cand := strings.TrimSpace(lenCleaned[:len(lenCleaned)-len(suf)])
				if cand != "" {
					lenCleaned = cand
					break
				}
			}
		}
		uRat, uOK := g4ParseRat(lenCleaned)
		expRat, eOK := g4ParseRat(expected)
		if uOK && eOK && uRat.Cmp(expRat) != 0 {
			if strings.Contains(lowQ, "difference between the longest and shortest") {
				if uRat.Cmp(expRat) > 0 {
					return "Read the labels under the first and last stacks. Then subtract the shortest plotted length from the longest."
				}
				return "Find the longest and shortest plotted lengths. Subtract carefully. Trade 1 whole if needed."
			}
			if strings.Contains(lowQ, "combined length of the longest and shortest") {
				if uRat.Cmp(expRat) < 0 {
					return "The question asks for the combined length: add the shortest and longest plotted measurements."
				}
				return "Add the longest and shortest plotted measurements carefully, trading into a whole if the fraction reaches 1."
			}
			const stackTotal = "For each stack, add the length at its tick once for each X-mark. "
			if strings.Contains(lowQ, "difference between the total length") || strings.Contains(lowQ, "how much longer is the total length") {
				return stackTotal + "To find the difference between the two groups, subtract the smaller total from the larger."
			}
			if strings.Contains(lowQ, "combined total length") {
				return stackTotal + "For the combined total length, add the two totals."
			}
			if strings.Contains(lowQ, "total length of all") {
				const addLengths = "Add the length at that tick once for each X-mark."
				if uRat.IsInt() && uRat.Cmp(expRat) < 0 {
					return "Count the X-marks above that tick. " + addLengths
				}
				return addLengths
			}
		}
		return ""

	case "frac.ops.benchmark":
		if g4ChoiceBlockRe.MatchString(question) {
			if fm := g4LatexFracRe.FindStringSubmatch(question); fm != nil {
				n, e1 := strconv.Atoi(fm[1])
				d, e2 := strconv.Atoi(fm[2])
				if e1 == nil && e2 == nil && d > 0 {
					return fmt.Sprintf("Double the numerator of %d/%d: 2 x %d = %d. Compare %d to the denominator %d to see whether %d/%d is less than, equal to or greater than 1/2.", n, d, n, 2*n, 2*n, d, n, d)
				}
			}
			return ""
		}
		sub, errS := strconv.Atoi(g4CleanMath(trimmedAns))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if errS == nil && errE == nil && sub != exp {
			lowQ := strings.ToLower(question)
			wantLess := strings.Contains(lowQ, "less than")
			matches := g4PlainFracGlobalRe.FindAllStringSubmatch(question, -1)
			var exactHalves []string
			lessCnt, greaterCnt := 0, 0
			for _, m := range matches {
				n, _ := strconv.Atoi(m[1])
				d, _ := strconv.Atoi(m[2])
				if n == 1 && d == 2 {
					continue
				}
				if d <= 0 {
					continue
				}
				switch {
				case 2*n < d:
					lessCnt++
				case 2*n > d:
					greaterCnt++
				default:
					exactHalves = append(exactHalves, fmt.Sprintf("%d/%d", n, d))
				}
			}
			if len(exactHalves) > 0 && sub == exp+len(exactHalves) {
				return fmt.Sprintf("Check %s carefully: doubling the numerator equals the denominator, so it equals 1/2 (neither less than 1/2 nor greater than 1/2).", exactHalves[0])
			}
			compCnt := greaterCnt
			if !wantLess {
				compCnt = lessCnt
			}
			if sub == compCnt && compCnt != exp {
				return "Check whether the question asks for fractions less than 1/2 or greater than 1/2. Double each numerator and compare it with the denominator."
			}
			return "To test each fraction against 1/2, double the numerator and compare it with the denominator: smaller means less than 1/2, equal means 1/2 and larger means greater than 1/2."
		}
		return ""

	case "geo.basic.points_lines":
		chosen := g4ChoiceText(question, trimmedAns)
		if chosen == "" {
			return ""
		}
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "which pair of edges") {
			return "Trace both edges on the rectangle. Do they share a square corner or stay across from each other without meeting?"
		}
		stem, _, _ := strings.Cut(lowQ, "\n")
		switch {
		case strings.Contains(stem, "are the lines parallel"):
			return "Picture the lines going on in both directions. Does the gap between the lines stay the same?"
		case strings.Contains(stem, "are they perpendicular"):
			return "Do the lines meet? If they do, does the angle match a square corner?"
		}
		isPairQ := strings.Contains(lowQ, "how are ") || strings.Contains(lowQ, "what kind of lines") || strings.Contains(lowQ, "how does ")
		switch {
		case chosen == "not enough information":
			return "Look for a clue about the gap or the angle where the lines meet. What can the shape itself tell you?"
		case strings.Contains(chosen, "endpoint"):
			return "Check each figure's ends carefully: an arrow keeps going forever (not an endpoint), while each stopping dot counts as 1 endpoint."
		case strings.Contains(chosen, "line segment"):
			return "A line segment stops at 2 fixed endpoints and has a definite length. Check how many endpoints and arrows this figure has."
		case chosen == "ray" || strings.Contains(chosen, "non-crossing ray") || strings.Contains(chosen, "non-touching ray") || strings.Contains(chosen, "opposite non-touching") || strings.Contains(chosen, "opposite ray"):
			if isPairQ {
				return "Check whether the prompt describes two lines or segments rather than rays, then test whether they stay equally spaced, cross at a 90-degree corner or cross at a slanted angle."
			}
			return "A ray starts at 1 endpoint and extends forever in one direction. Check how many endpoints and arrows this figure has."
		case chosen == "line":
			return "A line has 0 endpoints and continues straight forever in both opposite directions."
		case chosen == "point":
			return "A point names one exact location with zero length and zero width."
		case strings.Contains(chosen, "parallel"):
			return "Parallel lines stay the same distance apart and never cross. Check whether these lines meet at a point or stay equally spaced."
		case strings.Contains(chosen, "intersecting") || strings.Contains(chosen, "slanted crossing"):
			return "Intersecting lines must cross at a point. First check whether these lines ever meet, and if they do, check whether they form a 90-degree square corner."
		case strings.Contains(chosen, "perpendicular"):
			return "Perpendicular lines must meet at a 90-degree square corner. First check whether these lines ever meet, and if they do, check whether the corner is 90 degrees."
		}
		return ""

	case "geo.basic.angles":
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "full 360-degree circle") {
			if fm := g4PlainFracGlobalRe.FindStringSubmatch(question); fm != nil {
				num, e1 := strconv.Atoi(fm[1])
				den, e2 := strconv.Atoi(fm[2])
				if e1 == nil && e2 == nil && den > 0 && 360%den == 0 {
					unitDeg := 360 / den
					if num > 1 {
						chosen := g4ChoiceText(question, trimmedAns)
						if chosen == fmt.Sprintf("%d degrees", unitDeg) || strings.TrimSpace(trimmedAns) == strconv.Itoa(unitDeg) {
							return fmt.Sprintf("%d degrees is only 1/%d of a full circle (360 / %d = %d). For %d/%d of a circle, multiply that one-part turn by %d.", unitDeg, den, den, unitDeg, num, den, num)
						}
						return fmt.Sprintf("Use two steps: first find 1/%d of a full circle (360 / %d = %d degrees), then multiply by %d for %d/%d of a full circle.", den, den, unitDeg, num, num, den)
					}
					return fmt.Sprintf("A full circle has 360 degrees. Divide 360 by %d to find 1/%d of a full circle.", den, den)
				}
			}
			return "A full circle has 360 degrees. Split 360 into equal parts by the denominator, then multiply by the numerator."
		}
		if strings.Contains(lowQ, "one-degree angles") {
			if m := g4OneDegAnglesRe.FindStringSubmatch(lowQ); m != nil {
				if deg, err := strconv.Atoi(m[1]); err == nil && deg > 0 {
					return fmt.Sprintf("Compare %d degrees to a full 360-degree circle (%d/360). Test a fraction by dividing 360 by its denominator to find one part, then multiplying by the numerator to see whether it reaches %d degrees.", deg, deg, deg)
				}
			}
			return "Each one-degree angle is 1/360 of a full circle. Divide 360 by each choice's denominator to find one part, then multiply by its numerator."
		}
		// The choice label includes the degree unit. Stripping it first
		// turns a tapped "65 degrees" into an unrecognized bare number.
		chosen := g4ChoiceText(question, answer)
		if chosen == "" {
			return ""
		}
		switch {
		case strings.Contains(chosen, "degrees") || strings.Contains(chosen, "drops to") || strings.Contains(chosen, "grows to") || strings.Contains(chosen, "turns to") || strings.Contains(chosen, "opens to") || strings.Contains(chosen, "open to"):
			if strings.Contains(lowQ, "wider") {
				return "Turning one ray wider increases the opening between the rays. Add the extra turn to the starting angle measure."
			}
			if strings.Contains(lowQ, "closer") {
				return "Turning one arm closer decreases the opening between the rays. Subtract the turn from the starting angle measure."
			}
			return "Trace the direction of each ray from the corner. Did the opening change, or just how far the rays are drawn?"
		case strings.Contains(chosen, "acute"):
			return "An acute angle must be strictly less than a 90-degree square corner. Compare this turn carefully to 90 degrees."
		case strings.Contains(chosen, "right"):
			return "A right angle is an exact 90-degree quarter turn. Even 1 degree smaller or larger is not a right angle."
		case strings.Contains(chosen, "obtuse"):
			return "An obtuse angle sits strictly between 90 degrees and 180 degrees. Compare this turn with both 90 degrees and a flat 180-degree half turn."
		case strings.Contains(chosen, "straight"):
			return "A straight angle is an exact 180-degree half turn lying completely flat."
		}
		return ""

	case "geo.triangle.types":
		chosen := g4ChoiceText(question, trimmedAns)
		if chosen == "" {
			return ""
		}
		lowQ := strings.ToLower(question)
		// Use the stem alone. Wrong choices can mention a different property.
		stem, _, _ := strings.Cut(lowQ, "\n")
		switch {
		case strings.Contains(stem, "equilateral") && (strings.HasPrefix(chosen, "yes,") || strings.HasPrefix(chosen, "no,")):
			return "In an equilateral triangle, all three sides are equal, so all three corners must have the exact same size. Test what happens if all three corners tried to be 90 degrees."
		case strings.Contains(stem, "two right"):
			return "Draw a base. At each end, draw a ray above the base to make a square corner. If you extend the rays, can they meet to close a triangle?"
		case strings.Contains(stem, "two obtuse"):
			return "Draw a base. At each end, draw a ray above the base to make an angle wider than a square corner. If you extend the rays, can they meet to close a triangle?"
		case strings.Contains(stem, "what must be true about its other two angles"):
			return "Draw a base with a square corner at one end. Try a square corner or a wider one at the other end. Can the sides meet to close the triangle?"
		}
		sideOnly := strings.Contains(lowQ, "by its side lengths")
		angleOnly := strings.Contains(lowQ, "by its angles")
		triAngleKind := func(s string) string {
			switch {
			case strings.Contains(s, "right"):
				return "right"
			case strings.Contains(s, "acute"):
				return "acute"
			case strings.Contains(s, "obtuse"):
				return "obtuse"
			}
			return ""
		}
		triSideKind := func(s string) string {
			switch {
			case strings.Contains(s, "equilateral"):
				return "equilateral"
			case strings.Contains(s, "isosceles"):
				return "isosceles"
			case strings.Contains(s, "scalene"):
				return "scalene"
			}
			return ""
		}
		diagTriAngle := func(kind string) string {
			switch kind {
			case "right":
				return "A right triangle requires one exact 90-degree corner. Check the angle measures given in the problem."
			case "acute":
				return "An acute triangle requires all three angles to be strictly less than 90 degrees. Check the largest angle."
			case "obtuse":
				return "An obtuse triangle requires one angle strictly greater than 90 degrees. Check whether any angle passes 90 degrees."
			}
			return ""
		}
		expText := g4ChoiceText(question, expected)
		eAng, eSide := triAngleKind(expText), triSideKind(expText)
		diagTriSide := func(kind string) string {
			switch kind {
			case "equilateral":
				return "An equilateral triangle requires all 3 sides to have the exact same length. Count how many side lengths match."
			case "isosceles":
				if eSide == "equilateral" {
					return "With all 3 sides equal, this triangle has at least 2 equal sides (isosceles), yet there is a more specific name for 3 equal sides."
				}
				return "An isosceles triangle has at least two equal sides. Count how many side lengths match."
			case "scalene":
				return "A scalene triangle has three unequal side lengths. Check whether any two sides are equal."
			}
			return ""
		}
		cAng, cSide := triAngleKind(chosen), triSideKind(chosen)
		if sideOnly {
			if cAng != "" && cSide == "" {
				return "Right, acute and obtuse describe corner angles. This question asks about side lengths. How many side lengths match?"
			}
			if cSide != "" {
				return diagTriSide(cSide)
			}
		}
		if angleOnly {
			if cSide != "" && cAng == "" {
				return "Equilateral, isosceles and scalene describe side lengths. This question asks about angles. Compare the largest angle to 90 degrees."
			}
			if cAng != "" {
				return diagTriAngle(cAng)
			}
		}
		if cAng != "" && cSide != "" {
			if cSide == eSide && cAng != eAng {
				return diagTriAngle(cAng)
			}
			if cAng == eAng && cSide != eSide {
				return diagTriSide(cSide)
			}
			return "Check both parts of the name separately: compare the largest angle to 90 degrees, then count how many side lengths are equal."
		}
		if cSide != "" {
			return diagTriSide(cSide)
		}
		if cAng != "" {
			return diagTriAngle(cAng)
		}
		return ""

	case "geo.quad.types":
		chosen := g4ChoiceText(question, trimmedAns)
		if chosen == "" {
			return ""
		}
		lowQ := strings.ToLower(question)
		if strings.Contains(lowQ, "can a trapezoid") {
			return "Test with a quick sketch: keep one pair of parallel sides and see what corner angles are possible when the other two sides are not parallel."
		}
		if strings.Contains(lowQ, "turns any rhombus") {
			return "A rhombus already has 4 equal sides. Check what extra corner-angle rule a square requires."
		}
		if strings.Contains(lowQ, "other three corners") {
			return "In a parallelogram, opposite angles are equal and adjacent angles add to 180 degrees. Check what one 90-degree corner forces on the rest."
		}
		if strings.HasPrefix(chosen, "yes,") ||
			strings.HasPrefix(chosen, "no,") ||
			strings.Contains(lowQ, "why does every") ||
			strings.Contains(lowQ, "why is every") ||
			strings.Contains(lowQ, "always true") ||
			strings.Contains(lowQ, "always has") ||
			strings.Contains(lowQ, "property is shared") ||
			strings.Contains(lowQ, "guaranteed for every") ||
			strings.Contains(lowQ, "counterexample") ||
			strings.Contains(lowQ, "which statement") ||
			strings.Contains(lowQ, "true for every") ||
			strings.Contains(lowQ, "always fits") ||
			strings.Contains(lowQ, "belongs to both") {
			return "Test the statement with a quick counterexample sketch: compare the side lengths, the four corner angles and the number of parallel side pairs."
		}
		if strings.Contains(lowQ, "one pair of parallel") || strings.Contains(lowQ, "not parallel") {
			return "Count the pairs of parallel sides given here. Check whether the shape you chose requires two parallel pairs or only one."
		}
		switch {
		case strings.Contains(chosen, "non-square"):
			return "Check whether the given side lengths and angles rule out that non-square option by testing both side equality and corner angles."
		case strings.Contains(chosen, "square"):
			return "A square requires both 4 equal sides and 4 right (90-degree) corners. Check whether both rules hold."
		case strings.Contains(chosen, "rectangle"):
			return "A rectangle requires 4 right (90-degree) corners. Check whether all four corners are 90 degrees and whether a more specific name fits."
		case strings.Contains(chosen, "rhombus"):
			return "A rhombus requires all 4 sides to have equal length. Check the side lengths and whether the corners are 90 degrees."
		case strings.Contains(chosen, "trapezoid"):
			return "Count the pairs of parallel sides carefully. Shapes with two parallel pairs differ from shapes with only one parallel pair."
		default:
			if strings.Contains(lowQ, "tilt") || strings.Contains(lowQ, "rotat") || strings.Contains(lowQ, "45 degrees") || strings.Contains(lowQ, "hung") {
				return "Check all three quadrilateral properties (parallel pairs, equal side lengths and 90-degree corners). Rotating a figure never changes its shape name."
			}
			return "Check all three quadrilateral properties: parallel pairs, equal side lengths and 90-degree corners."
		}

	case "arith.dec.compare":
		if !g4ChoiceBlockRe.MatchString(question) {
			if cleanCmp := g4CleanComparison(trimmedAns); cleanCmp != "<" && cleanCmp != ">" && cleanCmp != "=" {
				if trimmedAns == "" {
					return ""
				}
				return "Choose one single comparison symbol: <, = or >."
			}
		}
		if m := g4DecComparePairRe.FindStringSubmatch(question); m != nil {
			parseHundredths := func(raw string) (int, bool) {
				parts := strings.Split(raw, ".")
				if len(parts) != 2 || len(parts[1]) == 0 || len(parts[1]) > 2 {
					return 0, false
				}
				w, errW := strconv.Atoi(parts[0])
				f, errF := strconv.Atoi(parts[1])
				if errW != nil || errF != nil || w < 0 || f < 0 {
					return 0, false
				}
				if len(parts[1]) == 1 {
					f *= 10
				}
				return w*100 + f, true
			}
			leftH, okL := parseHundredths(m[1])
			rightH, okR := parseHundredths(m[2])
			if okL && okR {
				if leftH == rightH {
					return "A zero at the end adds zero hundredths. Does that change the amount?"
				}
				if leftH/100 != rightH/100 {
					lOne, rOne := leftH/100, rightH/100
					lWord, rWord := "ones", "ones"
					if lOne == 1 {
						lWord = "one"
					}
					if rOne == 1 {
						rWord = "one"
					}
					return fmt.Sprintf("Compare the ones place first: %d %s versus %d %s.", lOne, lWord, rOne, rWord)
				}
				if leftH%100 < 10 || rightH%100 < 10 {
					return "Look just after the point. A zero there means zero tenths."
				}
				return "Line up the decimal points. Which place is different first?"
			}
		}
		return "Line up the decimal points. Which place is different first?"

	case "arith.dec.intro":
		cleaned := g4CleanMath(trimmedAns)
		if strings.Contains(expected, ".") && !strings.Contains(cleaned, "/") {
			if expVal, errE := strconv.ParseFloat(strings.TrimSpace(expected), 64); errE == nil {
				if subVal, errS := strconv.ParseFloat(cleaned, 64); errS == nil {
					// Catch 0.7 for 0.07 (or 2.7 for 2.07) placeholder-zero error.
					expWhole := int(math.Floor(expVal + 1e-9))
					expCents := int(math.Round((expVal - float64(expWhole)) * 100))
					subWhole := int(math.Floor(subVal + 1e-9))
					exactCents := math.Abs(subVal*100-math.Round(subVal*100)) < 1e-6
					subCents := int(math.Round((subVal - float64(subWhole)) * 100))
					if exactCents && expWhole == subWhole && expCents > 0 && expCents < 10 && subCents == expCents*10 {
						return fmt.Sprintf("%s has %s (%s), not %s. What digit holds the tenths place when there are no tenths?", cleaned, g4CountedUnit(expCents, "tenth", "tenths"), g4CountedUnit(expCents*10, "hundredth", "hundredths"), g4CountedUnit(expCents, "hundredth", "hundredths"))
					}
					if exactCents && expWhole == subWhole && expCents >= 10 && expCents%10 == 0 && subCents == expCents/10 {
						return fmt.Sprintf("%s has %s, not %s (%s). Check the tenths place right after the decimal point.", cleaned, g4CountedUnit(subCents, "hundredth", "hundredths"), g4CountedUnit(expCents/10, "tenth", "tenths"), g4CountedUnit(expCents, "hundredth", "hundredths"))
					}
					if !exactCents && expWhole == subWhole && expCents >= 10 && math.Abs(subVal*1000-float64(expWhole*1000+expCents)) < 1e-6 {
						return "Two digits after the decimal point already reach hundredths; no extra 0 is needed in the tenths place."
					}
					if exactCents && expWhole == subWhole && expCents >= 10 && expCents%10 != 0 {
						expT, expH := expCents/10, expCents%10
						subT, subH := subCents/10, subCents%10
						if expT != expH && subT == expH && subH == expT {
							return fmt.Sprintf("Check the order of the digits after the decimal point: %s has %s and %s. Which digit counts tenths and which digit counts hundredths?",
								cleaned, g4CountedUnit(subT, "tenth", "tenths"), g4CountedUnit(subH, "hundredth", "hundredths"))
						}
					}
				}
			}
		}
		if ew, en, ed, eMixed := g4ParseMixedNumber(expected); eMixed {
			if uw, un, ud, uMixed := g4ParseRawMixedNumber(cleaned); uMixed && ew == uw {
				if ed == 100 && ud == 10 && un == en && en < 10 {
					return fmt.Sprintf("%d.0%d has 0 tenths and %s, so the denominator is 100, not 10.", ew, en, g4CountedUnit(int(en), "hundredth", "hundredths"))
				}
				if ed == 100 && ud == 10 && un == en && en >= 10 {
					return fmt.Sprintf("%d.%d has two digits after the decimal point (hundredths), so the denominator is 100, not 10.", ew, en)
				}
				if ed == 100 && ud == 100 && en < 10 && un == en*10 {
					return fmt.Sprintf("%d.0%d has 0 tenths and %s, not %s.", ew, en, g4CountedUnit(int(en), "hundredth", "hundredths"), g4CountedUnit(int(un), "hundredth", "hundredths"))
				}
				if ed == 10 && ud == 100 && un == en {
					return fmt.Sprintf("%d.%d has %d in the tenths place, so the denominator is 10, not 100.", ew, en, en)
				}
				if ed == 100 && ud == 100 && un > 0 && un != en {
					return fmt.Sprintf("The whole number %d and denominator 100 match. How many hundredths are shown after the decimal point?", ew)
				}
				if ed == 10 && ud == 10 && un > 0 && un != en {
					return fmt.Sprintf("The whole number %d and denominator 10 match. How many tenths are shown after the decimal point?", ew)
				}
			}
		}
		if eNum, eDen, eFrac := g4ParseSimpleFraction(expected); eFrac {
			if uNum, uDen, uFrac := g4ParseSimpleFraction(cleaned); uFrac {
				if eDen == 100 && uDen == 10 && uNum == eNum && eNum < 10 {
					return fmt.Sprintf("0.0%d has 0 tenths and %s, so the denominator is 100, not 10.", eNum, g4CountedUnit(int(eNum), "hundredth", "hundredths"))
				}
				if eDen == 100 && uDen == 10 && uNum == eNum && eNum >= 10 {
					return fmt.Sprintf("0.%d has two digits after the decimal point (hundredths), so the denominator is 100, not 10.", eNum)
				}
				if eDen == 100 && uDen == 100 && eNum < 10 && uNum == eNum*10 {
					return fmt.Sprintf("0.0%d has 0 tenths and %s, not %s.", eNum, g4CountedUnit(int(eNum), "hundredth", "hundredths"), g4CountedUnit(int(uNum), "hundredth", "hundredths"))
				}
				if eDen == 10 && uDen == 100 && uNum == eNum {
					return fmt.Sprintf("0.%d has %d in the tenths place, so the denominator is 10, not 100.", eNum, eNum)
				}
				if eDen == 100 && uDen == 100 && uNum > 0 && uNum != eNum {
					return "The denominator 100 matches. How many hundredths are shown after the decimal point?"
				}
				if eDen == 10 && uDen == 10 && uNum > 0 && uNum != eNum {
					return "The denominator 10 matches. How many tenths are shown after the decimal point?"
				}
			}
		}
		if strings.Contains(question, "How many hundredths equal 0.") {
			if strings.Contains(cleaned, ".") || strings.Contains(cleaned, "/") {
				return "Write a whole number counting how many hundredths (not a decimal or fraction)."
			}
			numPart := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(cleaned), "hundredths"), "hundredth"))
			if sub, err := strconv.Atoi(numPart); err == nil {
				if exp, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil {
					if exp == sub*10 {
						return fmt.Sprintf("0.%d is %s, and each tenth holds 10 hundredths. Multiply %d by 10 to count the hundredths.", sub, g4CountedUnit(sub, "tenth", "tenths"), sub)
					}
					if sub == exp*10 {
						return "Each tenth holds 10 hundredths (not 100). Multiply the tenths digit by 10."
					}
					if sub < 0 {
						return g4DiagnoseFallback(gradingType, expected, answer)
					}
					if exp >= 10 && exp%10 == 0 {
						return fmt.Sprintf("Line up the decimal places: each tenth holds 10 hundredths. How many hundredths make %s?", g4CountedUnit(exp/10, "tenth", "tenths"))
					}
				}
			}
			if strings.HasPrefix(cleaned, "-") || strings.HasPrefix(cleaned, "−") {
				return g4DiagnoseFallback(gradingType, expected, answer)
			}
			return "Line up the decimal places: each tenth holds 10 hundredths."
		}
		if strings.Contains(question, "How many tenths equal 0.") {
			if strings.Contains(cleaned, ".") || strings.Contains(cleaned, "/") {
				return "Write a whole number counting how many tenths (not a decimal or fraction)."
			}
			numPart := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(cleaned), "tenths"), "tenth"))
			if sub, err := strconv.Atoi(numPart); err == nil {
				if exp, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil {
					if sub == exp*10 {
						return fmt.Sprintf("0.%d0 is %d hundredths, and every 10 hundredths make 1 tenth. Divide %d by 10 to count the tenths.", exp, sub, sub)
					}
					if sub < 0 {
						return g4DiagnoseFallback(gradingType, expected, answer)
					}
					if exp > 0 {
						return fmt.Sprintf("Line up the decimal places: every 10 hundredths make 1 tenth. How many tenths make %d hundredths?", exp*10)
					}
				}
			}
			if strings.HasPrefix(cleaned, "-") || strings.HasPrefix(cleaned, "−") {
				return g4DiagnoseFallback(gradingType, expected, answer)
			}
			return "Line up the decimal places: every 10 hundredths make 1 tenth."
		}
		if d := g4DiagnoseDecIntroNumberLine(question, expected, cleaned); d != "" {
			return d
		}
		if strings.HasPrefix(cleaned, "-") || strings.HasPrefix(cleaned, "−") {
			return g4DiagnoseFallback(gradingType, expected, answer)
		}
		return ""

	case "frac.basics.parts":
		sub, errS := strconv.Atoi(strings.TrimSpace(g4CleanMath(trimmedAns)))
		if errS != nil {
			return ""
		}
		var num, den int
		if m := g4LatexFracRe.FindStringSubmatch(question); m != nil {
			num, _ = strconv.Atoi(m[1])
			den, _ = strconv.Atoi(m[2])
		} else if m := g4PlainFracGlobalRe.FindStringSubmatch(question); m != nil {
			num, _ = strconv.Atoi(m[1])
			den, _ = strconv.Atoi(m[2])
		}
		lowQ := strings.ToLower(question)
		if num > 0 && den > 0 && num != den {
			if strings.Contains(lowQ, "numerator") && sub == den {
				return fmt.Sprintf("%d is the denominator (bottom number, equal parts in one whole). The numerator is the top number.", den)
			}
			if strings.Contains(lowQ, "denominator") && sub == num {
				return fmt.Sprintf("%d is the numerator (top number, counted parts). The denominator is the bottom number.", num)
			}
		}
		if strings.Contains(lowQ, "numerator") {
			return "The numerator is the top number of the fraction (how many equal parts are counted)."
		}
		if strings.Contains(lowQ, "denominator") {
			return "The denominator is the bottom number of the fraction (how many equal parts make 1 whole)."
		}
		return ""

	case "arith.mult.double":
		if m := g4MultPairRe.FindStringSubmatch(question); m != nil {
			a, errA := strconv.Atoi(m[1])
			b, errB := strconv.Atoi(m[2])
			sub, errS := strconv.Atoi(strings.TrimSpace(g4CleanMath(trimmedAns)))
			if errA == nil && errB == nil && b >= 10 && b <= 99 && a >= 2 && a <= 9 {
				a, b = b, a
			}
			if errA == nil && errB == nil && errS == nil && a >= 10 && a <= 99 && b >= 2 && b <= 9 {
				tens := (a / 10) * 10
				ones := a % 10
				tensProd := tens * b
				onesProd := ones * b
				total := a * b
				if ones > 0 {
					if sub == tensProd+ones {
						if onesProd >= 10 && onesProd%10 == ones {
							return fmt.Sprintf("%d equals %d x %d + %d. Multiply the ones part (%d x %d = %d) and include the traded tens when adding %d + %d.", sub, tens, b, ones, ones, b, onesProd, tensProd, onesProd)
						}
						return fmt.Sprintf("%d equals %d x %d + %d instead of multiplying %d x %d = %d. Multiply both parts, then add %d + %d.", sub, tens, b, ones, ones, b, onesProd, tensProd, onesProd)
					}
					if sub == tensProd {
						return fmt.Sprintf("%d is only the tens part (%d x %d). Remember to add the ones part (%d x %d = %d).", sub, tens, b, ones, b, onesProd)
					}
					if sub == onesProd {
						return fmt.Sprintf("%d is only the ones part (%d x %d). Remember to add the tens part (%d x %d = %d).", sub, ones, b, tens, b, tensProd)
					}
					if sub == (a/10)*b+onesProd {
						tensWord := fmt.Sprintf("%d tens", a/10)
						if a/10 == 1 {
							tensWord = "1 ten"
						}
						onesWord := fmt.Sprintf("%d ones", ones)
						if ones == 1 {
							onesWord = "1 one"
						}
						return fmt.Sprintf("The left %d in %d means %s (%d). The right %d means %s. Multiply %d x %d = %d and %d x %d = %d, then add.", a/10, a, tensWord, tens, ones, onesWord, tens, b, tensProd, ones, b, onesProd)
					}
					diff := sub - total
					if diff < 0 {
						diff = -diff
					}
					if onesProd >= 10 && (sub == tensProd+(onesProd%10) || (diff > 0 && diff%10 == 0 && diff <= (onesProd/10)*10)) {
						return fmt.Sprintf("Line up %d + %d. How many tens came from multiplying the ones? Add those tens to the first part and include the ones left.", tensProd, onesProd)
					}
					return fmt.Sprintf("Break %d into %d + %d, multiply each part by %d (%d x %d = %d and %d x %d = %d), then add the two parts.", a, tens, ones, b, tens, b, tensProd, ones, b, onesProd)
				}
				tensWord := fmt.Sprintf("%d tens", a/10)
				if a/10 == 1 {
					tensWord = "1 ten"
				}
				return fmt.Sprintf("%d means %s. How many tens do you have after multiplying by %d? Write that value in ones.", a, tensWord, b)
			}
		}
		return ""

	case "arith.money.change":
		if g4ChoiceBlockRe.MatchString(question) {
			chosen := g4ChoiceText(question, trimmedAns)
			if chosen == "" {
				return ""
			}
			expChoice := g4ChoiceText(question, expected)
			if expChoice == "" {
				expChoice = expected
			}
			cm := g4DollarCentsRe.FindStringSubmatch(chosen)
			em := g4DollarCentsRe.FindStringSubmatch(expChoice)
			if cm != nil && em != nil {
				cDol, _ := strconv.Atoi(cm[1])
				cCen, _ := strconv.Atoi(cm[2])
				eDol, _ := strconv.Atoi(em[1])
				eCen, _ := strconv.Atoi(em[2])
				cTot := cDol*100 + cCen
				eTot := eDol*100 + eCen
				if cTot == eTot+100 || cTot == eTot-100 {
					return "Start at the total price. Count up to a whole dollar if needed. How many more whole dollars, if any, reach the bill?"
				}
				if cTot == eTot+10 || cTot == eTot-10 {
					return "Check the cents needed to reach the next whole dollar (100 cents = $1.00)."
				}
			}
			stemOnly := strings.SplitN(question, "\n\nA)", 2)[0]
			if strings.Count(stemOnly, "$") >= 3 {
				return "Add both item prices first, then count up to the next whole dollar and up to the bill."
			}
			return "Count up from the price to the next whole dollar first, then count the remaining dollars to the bill."
		}
		rawTrim := strings.TrimSpace(trimmedAns)
		hasDollarPrefix := strings.HasPrefix(rawTrim, `\$`) || (strings.HasPrefix(rawTrim, "$") && !strings.HasSuffix(rawTrim, "$"))
		rawNoCents := rawTrim
		if !hasDollarPrefix {
			lowRaw := strings.ToLower(rawTrim)
			for _, suf := range []string{"cents.", "cent.", "cents", "cent", "¢"} {
				if strings.HasSuffix(lowRaw, suf) {
					preIdx := len(lowRaw) - len(suf) - 1
					if preIdx >= 0 && lowRaw[preIdx] >= 'a' && lowRaw[preIdx] <= 'z' {
						continue
					}
					rawNoCents = strings.TrimSpace(rawTrim[:len(rawTrim)-len(suf)])
					break
				}
			}
		}
		if hasDollarPrefix || strings.Contains(rawNoCents, ".") {
			dolStr := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawTrim, `\$`), "$"))
			lowDol := strings.ToLower(dolStr)
			hasCentsSuffix := false
			for _, suf := range []string{"dollars.", "dollars", "dollar.", "dollar", "cents.", "cents", "cent.", "cent", "¢"} {
				if strings.HasSuffix(lowDol, suf) {
					if strings.HasPrefix(suf, "cent") || suf == "¢" {
						hasCentsSuffix = true
					}
					dolStr = strings.TrimSpace(dolStr[:len(dolStr)-len(suf)])
					break
				}
			}
			if !hasCentsSuffix && strings.Contains(dolStr, ".") {
				if v, err := strconv.ParseFloat(dolStr, 64); err == nil {
					if expInt, errE := strconv.Atoi(strings.TrimSpace(expected)); errE == nil && math.Abs(v*100-float64(expInt)) < 1e-6 {
						return "That is the right change in dollars. Convert dollars and cents to total cents (100 cents = $1.00)."
					}
				}
			}
			return "Write the change as a whole number of cents without a dollar sign (100 cents = $1.00)."
		}
		sub, err := strconv.Atoi(strings.TrimSpace(g4CleanMath(rawNoCents)))
		exp, errE := strconv.Atoi(strings.TrimSpace(expected))
		if err == nil && errE == nil {
			if m := g4MoneyPairRe.FindStringSubmatch(question); m != nil {
				pDol, _ := strconv.Atoi(m[1])
				pCen, _ := strconv.Atoi(m[2])
				bill, _ := strconv.Atoi(m[3])
				priceCents := pDol*100 + pCen
				if sub == exp+100 || sub == exp-100 {
					direction := "low"
					if sub > exp {
						direction = "high"
					}
					return fmt.Sprintf("That change is too %s. Start at $%d.%02d. Count up to a whole dollar if needed. How many more whole dollars, if any, reach $%d.00?", direction, pDol, pCen, bill)
				}
				if sub == bill*100+priceCents {
					return fmt.Sprintf("%d adds the price and the bill together. Count up from $%d.%02d to $%d.00 to find the change.", sub, pDol, pCen, bill)
				}
				if sub == priceCents && sub != exp {
					return fmt.Sprintf("%s is the item's price, not the change. Count up from $%d.%02d to $%d.00.", g4CountedUnit(sub, "cent", "cents"), pDol, pCen, bill)
				}
				if sub == 100-pCen && exp >= 100 {
					return fmt.Sprintf("%s reaches only the next dollar ($%d.00). Keep counting up to the $%d.00 bill.", g4CountedUnit(sub, "cent", "cents"), pDol+1, bill)
				}
				if sub == exp+10 || sub == exp-10 {
					if pDol+1 == bill {
						return fmt.Sprintf("How many cents take you from $%d.%02d to $%d.00? Count up in tens and ones.", pDol, pCen, bill)
					}
					return fmt.Sprintf("Check the cents needed to make 100: %d + %d = 100 cents.", pCen, 100-pCen)
				}
				if sub != exp {
					if pDol+1 == bill {
						return fmt.Sprintf("Count up from $%d.%02d to $%d.00 (100 cents = $1.00) to find the change in cents.", pDol, pCen, bill)
					}
					return fmt.Sprintf("Count up from $%d.%02d to $%d.00 first (100 cents = $1.00), then add the remaining dollars in hundreds of cents.", pDol, pCen, pDol+1)
				}
			}
		}
		return ""
	}
	if g4ChoiceBlockRe.MatchString(question) {
		return ""
	}
	return g4DiagnoseFallback(gradingType, expected, answer)
}

// g4DiagnoseFallback delegates to grader.Diagnose for Grade 4 fallback
// concepts while replacing generic causal "off by one" attribution with
// strictly observable Grade 4 guidance. Standard mode (MATHUA_GRADE4=0)
// calls grader.Diagnose directly and stays unchanged.
func g4DiagnoseFallback(gradingType grader.GradingType, expected, answer string) string {
	raw := grader.Diagnose(gradingType, expected, answer)
	if raw == "" {
		return ""
	}
	low := strings.ToLower(raw)
	if strings.Contains(low, "off by one") || strings.Contains(low, "exactly one away") {
		return "This answer is 1 away from the correct value. Recheck each step of your calculation."
	}
	if strings.Contains(low, "sign flipped") {
		return "Check the sign: your number has the opposite sign."
	}
	if strings.Contains(low, "fewer decimal places") {
		return "Check the decimal places in your answer carefully."
	}
	return raw
}

// g4DiagnoseMultiDigitSub pinpoints the rightmost mismatched column in a
// multi-digit subtraction a - b and explains the exact regrouping/zero-chain
// trade in that column without revealing the full final difference.
func g4DiagnoseMultiDigitSub(a, b, sub int) string {
	exp := a - b
	if a <= b || exp <= 0 || sub == exp || sub < 0 {
		return ""
	}
	places := [6]string{"ones", "tens", "hundreds", "thousands", "ten-thousands", "hundred-thousands"}
	sing := [6]string{"one", "ten", "hundred", "thousand", "ten-thousand", "hundred-thousand"}
	plural := func(n int, s, p string) string {
		if n == 1 {
			return fmt.Sprintf("1 %s", s)
		}
		return fmt.Sprintf("%d %s", n, p)
	}
	var origTop, top, bot [6]int
	cols := 0
	for va, vb := a, b; va > 0 && cols < 6; va, vb, cols = va/10, vb/10, cols+1 {
		origTop[cols] = va % 10
		top[cols] = va % 10
		bot[cols] = vb % 10
	}
	var zeroChain [6]bool
	var borrowedInto [6]bool
	var lentRight [6]bool
	for c := 0; c < cols; c++ {
		if top[c] < bot[c] {
			donor := c + 1
			for donor < cols && top[donor] == 0 {
				donor++
			}
			if donor >= cols {
				return ""
			}
			top[donor]--
			lentRight[donor] = true
			for k := donor - 1; k > c; k-- {
				top[k] = 9
				zeroChain[k] = true
			}
			top[c] += 10
			borrowedInto[c] = true
		}
	}
	p := 1
	for c := 0; c < cols; c++ {
		wantD := (exp / p) % 10
		gotD := (sub / p) % 10
		if gotD != wantD {
			if zeroChain[c] && c > 0 && c+1 < cols {
				return fmt.Sprintf("Check the %s column: trading 1 %s gave 10 %s, and trading 1 %s to the %s left 9 %s (not 10). Subtract 9 - %d = %s.",
					places[c], sing[c+1], places[c], sing[c], places[c-1], places[c], bot[c], plural(wantD, sing[c], places[c]))
			}
			if borrowedInto[c] && lentRight[c] && c > 0 && c+1 < cols {
				return fmt.Sprintf("Check the %s column: trading 1 %s to the %s (%d -> %d) and trading 1 %s for 10 %s gives %d %s to subtract %d from (%d - %d = %d).",
					places[c], sing[c], places[c-1], origTop[c], origTop[c]-1, sing[c+1], places[c], top[c], places[c], bot[c], top[c], bot[c], wantD)
			}
			if borrowedInto[c] && c+1 < cols {
				return fmt.Sprintf("Check the %s column: after trading 1 %s for 10 %s, %d %s are ready to subtract %d from (%d - %d = %d).",
					places[c], sing[c+1], places[c], top[c], places[c], bot[c], top[c], bot[c], wantD)
			}
			if lentRight[c] && c > 0 {
				return fmt.Sprintf("Check the %s column: after trading 1 %s to the %s, %s stayed behind. Subtract %d - %d = %d.",
					places[c], sing[c], places[c-1], plural(top[c], sing[c], places[c]), top[c], bot[c], wantD)
			}
			return fmt.Sprintf("Check the %s column: subtract %d - %d = %d.", places[c], top[c], bot[c], wantD)
		}
		p *= 10
	}
	if sub >= p {
		return "Check the number of digits in your answer: a difference cannot be larger than the starting number."
	}
	return ""
}

// g4DiagnoseRoundAnyPlace diagnoses rounding misses across nearest 10, 100,
// 1,000, 10,000 and 100,000 for arith.round.hundreds and arith.round.thousands.
func g4DiagnoseRoundAnyPlace(question, expected, trimmedAns string) string {
	subStr := strings.ReplaceAll(trimmedAns, ",", "")
	expStr := strings.ReplaceAll(strings.TrimSpace(expected), ",", "")
	sub, errS := strconv.Atoi(subStr)
	exp, errE := strconv.Atoi(expStr)
	if errS != nil || errE != nil || sub == exp {
		return ""
	}
	m := g4RoundAnyRe.FindStringSubmatch(question)
	if m == nil {
		return ""
	}
	n, errN := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	to, errT := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	if errN != nil || errT != nil || to < 10 || n < to {
		return ""
	}
	lo := (n / to) * to
	hi := lo + to
	mid := lo + to/2
	rem := n % to
	nS, toS, loS, hiS, midS, subS := g4FmtInt(n), g4FmtInt(to), g4FmtInt(lo), g4FmtInt(hi), g4FmtInt(mid), g4FmtInt(sub)
	midCue := func() string {
		if rem == to/2 {
			return fmt.Sprintf("%s sits right at the midpoint between %s and %s. Check which way the midpoint rule rounds.", nS, loS, hiS)
		}
		return fmt.Sprintf("Compare %s with the midpoint %s between %s and %s.", nS, midS, loS, hiS)
	}
	if rem == 0 {
		return fmt.Sprintf("%s is already an exact multiple of %s, so rounding to the nearest %s keeps it unchanged.", nS, toS, toS)
	}
	if rem == to/2 && sub == lo {
		return fmt.Sprintf("%s sits right at the midpoint %s between %s and %s. Check which way the midpoint rule rounds.", nS, midS, loS, hiS)
	}
	if (rem > to/2 && sub == lo) || (rem < to/2 && sub == hi) {
		return fmt.Sprintf("Is %s before or past the midpoint %s between %s and %s? Which end is closer?", nS, midS, loS, hiS)
	}
	if sub > 0 && n >= to*10 && sub == exp%(to*10) && sub != exp {
		dropLo := lo % (to * 10)
		dropHi := dropLo + to
		if to == 1000 && n < 100000 {
			return fmt.Sprintf("Keep the ten-thousands digit when rounding %s: it sits between %s and %s, not between %s and %s.", nS, loS, hiS, g4FmtInt(dropLo), g4FmtInt(dropHi))
		}
		return fmt.Sprintf("Keep the higher place-value digits when rounding %s: it sits between %s and %s, not between %s and %s.", nS, loS, hiS, g4FmtInt(dropLo), g4FmtInt(dropHi))
	}
	// Independently check all allowed Grade 4 rounding places so answers rounded
	// to a non-adjacent place (for example 315,000 when asked for nearest 100,000)
	// receive exact feedback, while ambiguous multi-place matches stay neutral.
	var matchedPlaces []int
	for _, place := range []int{10, 100, 1000, 10000, 100000, 1000000} {
		if place == to || place > n*2 {
			continue
		}
		rounded := ((n + place/2) / place) * place
		if rounded > 0 && rounded != exp && rounded != n && sub == rounded {
			matchedPlaces = append(matchedPlaces, place)
		}
	}
	if len(matchedPlaces) == 1 {
		place := matchedPlaces[0]
		if to == 1000 && place == 100 {
			hundredsDigit := (n / 100) % 10
			return fmt.Sprintf("%s rounds to the nearest hundred. To round to the nearest 1,000 (%s or %s), compare the hundreds digit (%d) with 5 or compare %s with the midpoint %s.", subS, loS, hiS, hundredsDigit, nS, midS)
		}
		return fmt.Sprintf("%s rounds to the nearest %s instead of the nearest %s. %s", subS, g4FmtInt(place), toS, midCue())
	}
	if len(matchedPlaces) > 1 {
		return fmt.Sprintf("This question asks for the nearest %s. %s", toS, midCue())
	}
	if rem == to/2 {
		return fmt.Sprintf("Find the two multiples of %s around %s (%s and %s). %s sits right at the midpoint. Check which way the midpoint rule rounds.", toS, nS, loS, hiS, nS)
	}
	return fmt.Sprintf("Find the two multiples of %s around %s (%s and %s), then compare %s with the midpoint %s.", toS, nS, loS, hiS, nS, midS)
}

// g4StripPlaceUnit strips optional matching wording suffixes on place-value
// ratio and period-count prompts (e.g. "10 times", "10x", "3 million", "425 thousands").
func g4StripPlaceUnit(conceptID, question, cleaned string) (string, bool) {
	lowQ := strings.ToLower(question)
	var suffixes []string
	switch {
	case conceptID == "arith.place.thousands" && strings.Contains(lowQ, "how many times as great"):
		suffixes = []string{"times as great.", "times as great", "times.", "times", "x.", "x", "×.", "×"}
	case conceptID == "arith.place.millions" && strings.Contains(question, "How many whole millions"):
		suffixes = []string{"whole millions.", "whole millions", "whole million.", "whole million", "millions.", "millions", "million.", "million"}
	case conceptID == "arith.place.millions" && strings.Contains(question, "shown in the thousands period"):
		suffixes = []string{"thousands.", "thousands", "thousand.", "thousand"}
	default:
		return cleaned, false
	}
	orig := strings.TrimSpace(cleaned)
	low := strings.ToLower(orig)
	for _, suf := range suffixes {
		if strings.HasSuffix(low, suf) {
			preIdx := len(low) - len(suf) - 1
			if preIdx >= 0 && low[preIdx] >= 'a' && low[preIdx] <= 'z' {
				continue
			}
			base := strings.TrimSpace(low[:len(low)-len(suf)])
			if len(orig) == len(low) {
				base = strings.TrimSpace(orig[:len(orig)-len(suf)])
			}
			if base != "" {
				return base, true
			}
		}
	}
	return cleaned, false
}

// g4ParseFactorList parses natural Grade 4 factor lists accepting commas,
// semicolons, spaces, "and", optional trailing period and outer brackets.
func g4ParseFactorList(ans string) ([]int, bool, bool) {
	s := strings.TrimSpace(g4CleanMath(ans))
	s = strings.TrimRight(s, ".")
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '(' && s[len(s)-1] == ')') || (s[0] == '[' && s[len(s)-1] == ']') || (s[0] == '{' && s[len(s)-1] == '}') {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
	}
	if s == "" {
		return nil, false, false
	}
	s = strings.NewReplacer(",", " ", ";", " ", "&", " ").Replace(s)
	fields := strings.Fields(s)
	var nums []int
	seen := make(map[int]bool, len(fields))
	hasDup := false
	for _, tok := range fields {
		if strings.EqualFold(tok, "and") {
			continue
		}
		tok = strings.TrimRight(tok, ".")
		v, err := strconv.Atoi(tok)
		if err != nil || v <= 0 {
			return nil, false, false
		}
		if seen[v] {
			hasDup = true
		}
		seen[v] = true
		nums = append(nums, v)
	}
	return nums, hasDup, len(nums) > 0
}

// g4StripPatternNoun strips an optional matching count noun on prealg.func.rule
// shape-pattern prompts (stars, tiles or squares) only when asked by the prompt.
func g4StripPatternNoun(question, cleaned string) (string, bool) {
	lowQ := strings.ToLower(question)
	var suffixes []string
	switch {
	case strings.Contains(lowQ, "how many stars"):
		suffixes = []string{"stars.", "stars", "star.", "star"}
	case strings.Contains(lowQ, "how many squares"):
		suffixes = []string{"squares.", "squares", "square.", "square"}
	case strings.Contains(lowQ, "how many tiles"):
		suffixes = []string{"tiles.", "tiles", "tile.", "tile"}
	case g4HasWord(lowQ, "star") || g4HasWord(lowQ, "stars"):
		suffixes = []string{"stars.", "stars", "star.", "star"}
	case g4HasWord(lowQ, "square") || g4HasWord(lowQ, "squares"):
		suffixes = []string{"squares.", "squares", "square.", "square"}
	case g4HasWord(lowQ, "tile") || g4HasWord(lowQ, "tiles"):
		suffixes = []string{"tiles.", "tiles", "tile.", "tile"}
	default:
		return cleaned, false
	}
	orig := strings.TrimSpace(cleaned)
	low := strings.ToLower(orig)
	for _, suf := range suffixes {
		if strings.HasSuffix(low, suf) {
			preIdx := len(low) - len(suf) - 1
			if preIdx >= 0 && low[preIdx] >= 'a' && low[preIdx] <= 'z' {
				continue
			}
			base := strings.TrimSpace(low[:len(low)-len(suf)])
			if len(orig) == len(low) {
				base = strings.TrimSpace(orig[:len(orig)-len(suf)])
			}
			if base != "" {
				return base, true
			}
		}
	}
	return cleaned, false
}

var (
	g4RemFormRe          = regexp.MustCompile(`(?i)^(?:\d+\s*)?r\s*\d+$`)
	g4DivRemainderFullRe = regexp.MustCompile(`(?i)when\s+(\d+)\s+is\s+divided\s+by\s+(\d+)`)
	g4MultConceptRe      = regexp.MustCompile(`(?i)(\d+)\s+groups\s+of\s+(\d+)`)
	g4DivBasicRe         = regexp.MustCompile(`(\d+)\s*(?:\\div|÷|/)\s*(\d+)`)
)

// g4StripDivConceptUnit strips an optional matching trailing unit phrase on
// arith.div.concept numeric prompts (rows, rows of lights, lights, lights per
// row or lights in each row), strictly matching the prompt's asked quantity.
func g4StripDivConceptUnit(question, cleaned string) (string, bool) {
	lowQ := strings.ToLower(question)
	var suffixes []string
	switch {
	case strings.Contains(lowQ, "how many rows"):
		suffixes = []string{
			"rows of lights.", "rows of lights", "row of lights.", "row of lights",
			"rows.", "rows", "row.", "row",
		}
	case strings.Contains(lowQ, "how many lights"):
		suffixes = []string{
			"lights in each row.", "lights in each row", "light in each row.", "light in each row",
			"lights per row.", "lights per row", "light per row.", "light per row",
			"lights.", "lights", "light.", "light",
		}
	default:
		return cleaned, false
	}
	orig := strings.Join(strings.Fields(cleaned), " ")
	low := strings.ToLower(orig)
	for _, suf := range suffixes {
		if strings.HasSuffix(low, suf) {
			preIdx := len(low) - len(suf) - 1
			if preIdx >= 0 && low[preIdx] >= 'a' && low[preIdx] <= 'z' {
				continue
			}
			base := strings.TrimSpace(low[:len(low)-len(suf)])
			if len(orig) == len(low) {
				base = strings.TrimSpace(orig[:len(orig)-len(suf)])
			}
			if base != "" {
				return base, true
			}
		}
	}
	return cleaned, false
}

// g4DiagnoseMultiStepEquation coaches letter-unknown equation-matching misses
// in arith.word.multi_step KP 4 without revealing the answer key.
func g4DiagnoseMultiStepEquation(question, expected, trimmedAns string) string {
	chosen := strings.ToLower(g4ChoiceText(question, trimmedAns))
	expChoice := strings.ToLower(strings.TrimSpace(expected))
	if chosen == "" {
		return "Match each step of the story in order: decide whether the groups are multiplied first or whether two numbers belong together inside every group."
	}
	expParen := strings.Contains(expChoice, "(")
	gotParen := strings.Contains(chosen, "(")
	if expParen != gotParen {
		return "Does the change happen in each group or just once in the whole story? What would repeat if you used parentheses?"
	}
	if expParen && gotParen {
		return "Check which two numbers belong inside each group: put those two inside the parentheses, then multiply by the number of groups."
	}
	if (strings.Contains(expChoice, "-") && strings.Contains(chosen, "+")) ||
		(strings.Contains(expChoice, "+") && strings.Contains(chosen, "-")) {
		return "Picture the items before and after the change. Are there more or fewer now? Would addition or subtraction show that change?"
	}
	return "Match each number and operation to what happens in the story: check which numbers form equal groups and whether the second step adds or subtracts."
}

// g4DiagnoseMeasureTable coaches forward and reverse conversion-table misses
// in prealg.measure.convert KP 4.
func g4DiagnoseMeasureTable(question string, factor, sub int) string {
	if fm := g4TableRowForwardRe.FindStringSubmatch(question); fm != nil {
		target, _ := strconv.Atoi(fm[1])
		if target > 0 {
			if sub == target+factor {
				return fmt.Sprintf("A conversion table multiplies by the same unit rule in every row, not adds (%d groups of %d).", target, factor)
			}
			if factor == 60 && sub == target*100 {
				return fmt.Sprintf("Time uses groups of 60, not 100. Multiply %d by 60.", target)
			}
			if factor == 1000 && sub == target*100 {
				return "Check the table rule: each larger unit equals 1,000 smaller units, not 100."
			}
			if factor == 100 && sub == target*10 {
				return "Check the table rule: each larger unit equals 100 smaller units, not 10."
			}
			return fmt.Sprintf("Find the 1-unit rule in the table (multiply by %d), then multiply %d by %d.", factor, target, factor)
		}
	}
	if rm := g4TableRowReverseRe.FindStringSubmatch(question); rm != nil {
		targetSmall, _ := strconv.Atoi(strings.ReplaceAll(rm[1], ",", ""))
		if targetSmall > 0 {
			if sub == targetSmall*factor {
				return fmt.Sprintf("%d equals %d x %d. Converting from a smaller unit to a larger unit divides: divide %d by %d.", sub, targetSmall, factor, targetSmall, factor)
			}
			if sub > targetSmall {
				return fmt.Sprintf("Converting from a smaller unit to a larger unit gives a smaller count than %d: divide %d by %d.", targetSmall, targetSmall, factor)
			}
			return fmt.Sprintf("Use the table rule (%d smaller units for each 1 larger unit) in reverse: divide %d by %d.", factor, targetSmall, factor)
		}
	}
	return fmt.Sprintf("Use the table rule: multiply by %d going from larger to smaller units, or divide by %d going back to larger units.", factor, factor)
}

// g4DiagnoseDecIntroNumberLine coaches KP 2 decimal number-line misses and
// general KP 1 fraction/mixed-to-decimal misses in arith.dec.intro.
func g4DiagnoseDecIntroNumberLine(question, expected, cleaned string) string {
	plural := func(n int, s, p string) string {
		if n == 1 {
			return fmt.Sprintf("1 %s", s)
		}
		return fmt.Sprintf("%d %s", n, p)
	}
	subVal, errS := strconv.ParseFloat(cleaned, 64)
	validSub := errS == nil && !math.IsNaN(subVal) && !math.IsInf(subVal, 0)
	if m := g4DecLineTenthsRe.FindStringSubmatch(question); m != nil {
		whole, _ := strconv.Atoi(m[1])
		nextW, _ := strconv.Atoi(m[2])
		t, _ := strconv.Atoi(m[3])
		if whole == 0 && t == 1 {
			if validSub && math.Abs(subVal-1.0) < 1e-9 {
				return "1 counts 1 whole unit, not 1 tenth. On the line from 0 to 1, 1 of the 10 equal jumps is 1 tenth. Which decimal place records tenths?"
			}
			return "On the line from 0 to 1, each of the 10 equal jumps is 1 tenth. Starting at 0, count 1 tenth forward and check which decimal place records tenths."
		}
		if validSub {
			if math.Abs(subVal-float64(t)) < 1e-9 && t > 0 && t != whole {
				return fmt.Sprintf("%d counts %s, not %s. On the line from %d to %d, each of the 10 equal jumps is 1 tenth (0.1). Start at %d and count forward.", t, plural(t, "whole unit", "whole units"), plural(t, "tenth", "tenths"), whole, nextW, whole)
			}
			if whole > 0 && subVal < float64(whole) {
				return fmt.Sprintf("This number line starts at %d, not 0 (%s sits below %d). Each of the 10 equal jumps between %d and %d is 1 tenth (0.1). Start at %d and count forward.", whole, cleaned, whole, whole, nextW, whole)
			}
		}
		return fmt.Sprintf("Each tick between %d and %d adds 0.1 (one tenth). Start at %d and count %s forward.", whole, nextW, whole, plural(t, "tenth", "tenths"))
	}
	if m := g4DecLineHundRe.FindStringSubmatch(question); m != nil {
		whole, _ := strconv.Atoi(m[1])
		t, _ := strconv.Atoi(m[2])
		nextW, _ := strconv.Atoi(m[3])
		nextT, _ := strconv.Atoi(m[4])
		h, _ := strconv.Atoi(m[5])
		if whole == 0 && t == 0 && h == 1 {
			if validSub && math.Abs(subVal-1.0) < 1e-9 {
				return "1 counts 1 whole unit, not 1 hundredth. Between 0.0 and 0.1, each of the 10 equal steps is 1 hundredth. Which decimal place records a single hundredth past 0?"
			}
			return "Between 0.0 and 0.1, each of the 10 equal steps is 1 hundredth. Starting at 0.0, which decimal place records 1 hundredth step?"
		}
		if validSub {
			startVal := float64(whole) + float64(t)/10.0
			if math.Abs(subVal-(startVal+float64(h)/10.0)) < 1e-9 {
				return fmt.Sprintf("From %d.%d to %s is %s, not %s. Between %d.%d and %d.%d, each of the 10 equal steps is 1 hundredth (0.01). Start at %d.%d and count forward by hundredths.", whole, t, cleaned, plural(h, "tenth", "tenths"), plural(h, "hundredth", "hundredths"), whole, t, nextW, nextT, whole, t)
			}
			if math.Abs(subVal-float64(h)) < 1e-9 && h > 0 && h != whole {
				return fmt.Sprintf("%d counts %s, not %s. Between %d.%d and %d.%d, each of the 10 equal steps is 1 hundredth (0.01). Start at %d.%d and count forward by hundredths.", h, plural(h, "whole unit", "whole units"), plural(h, "hundredth", "hundredths"), whole, t, nextW, nextT, whole, t)
			}
			if (whole > 0 || t > 0) && subVal < startVal-1e-9 {
				return fmt.Sprintf("%s sits below %d.%d, but this number line runs from %d.%d to %d.%d. Each of the 10 equal steps is 1 hundredth (0.01). Start at %d.%d and count forward.", cleaned, whole, t, whole, t, nextW, nextT, whole, t)
			}
		}
		return fmt.Sprintf("Each of the 10 equal steps between %d.%d and %d.%d is 1 hundredth (0.01). Start at %d.%d (%d.%d0) and count %s forward.", whole, t, nextW, nextT, whole, t, whole, t, plural(h, "hundredth step", "hundredths steps"))
	}
	negInput := strings.HasPrefix(cleaned, "-") || strings.HasPrefix(cleaned, "−")
	if !negInput && strings.Contains(expected, ".") && !strings.Contains(cleaned, "/") && validSub && subVal >= 0 {
		if expVal, errE := strconv.ParseFloat(strings.TrimSpace(expected), 64); errE == nil {
			expWhole := int(math.Floor(expVal + 1e-9))
			subWhole := int(math.Floor(subVal + 1e-9))
			if expWhole > 0 && subWhole == 0 {
				return fmt.Sprintf("Keep the whole number %d before the decimal point, then write the fraction part after the decimal point.", expWhole)
			}
			if expWhole == 0 && subWhole > 0 {
				return "This fraction is less than 1 whole. Check what belongs before the decimal point when there are no whole units."
			}
			return "Match each place after the decimal point: the first place is tenths (out of 10) and the second place is hundredths (out of 100)."
		}
	}
	if !negInput && strings.Contains(expected, "/") && strings.Contains(cleaned, "/") {
		if strings.Contains(strings.TrimSpace(expected), " ") && !strings.Contains(strings.TrimSpace(cleaned), " ") {
			return ""
		}
		return "Count how many digits sit after the decimal point: 1 digit means tenths (denominator 10) and 2 digits mean hundredths (denominator 100)."
	}
	return ""
}

// g4ZeroInsertionRestores reports whether inserting one or more '0' digits
// into got reproduces exp exactly (so got genuinely omitted placeholder zeros
// rather than dropping nonzero digits or writing wrong place values).
func g4ZeroInsertionRestores(got, exp string) bool {
	if len(got) == 0 || len(got) >= len(exp) {
		return false
	}
	gb, eb := []byte(got), []byte(exp)
	gi := 0
	for _, ch := range eb {
		if gi < len(gb) && gb[gi] == ch {
			gi++
			continue
		}
		if ch != '0' {
			return false
		}
	}
	return gi == len(gb)
}
