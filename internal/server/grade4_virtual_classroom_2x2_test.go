package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

var (
	vc2x2FracPairRe  = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*\\_\\_\s*\\frac\{(\d+)\}\{(\d+)\}`)
	vc2x2FracOneRe   = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	vc2x2EquivDenRe  = regexp.MustCompile(`with denominator (\d+)`)
	vc2x2NumLineRe   = regexp.MustCompile(`split into (\d+) equal jumps\. a point sits (\d+) jumps? to the (right of 0|left of 1)`)
	vc2x2OrderOpsRe  = regexp.MustCompile(`evaluate:\s*(\d+)\s*([+\-x×])\s*(\d+)\s*([+\-x×])\s*(\d+)`)
	vc2x2IsFactorRe  = regexp.MustCompile(`is\s+(\d+)\s+a\s+factor\s+of\s+(\d+)\?`)
	vc2x2WhichFacRe  = regexp.MustCompile(`which number is a factor of (\d+)\?`)
	vc2x2MinMultRe   = regexp.MustCompile(`smallest multiple of (\d+) that is greater than or equal to (\d+)`)
	vc2x2RoundFixRe  = regexp.MustCompile(`round (\d+) to the nearest (1000|100|10|thousand|hundred|ten)\b`)
	vc2x2TensOnesRe  = regexp.MustCompile(`(\d+) tens and (\d+) ones`)
	vc2x2ZeroInT0Re  = regexp.MustCompile(`what does the 0 in (\d+)0 tell you`)
	vc2x2CmpDigitRe  = regexp.MustCompile(`value of the digit (\d) in (\d+) compare with the value of the digit \d in (\d+)`)
	vc2x2SubWordRe   = regexp.MustCompile(`goal of (\d+) [a-z]+ and has (?:raised|collected|earned|saved) (\d+)`)
	vc2x2EqualPartRe = regexp.MustCompile(`(?:divided|split) into (\d+) equal parts.*?(\d+) (?:of them|part|parts|piece|pieces|slice|slices|section|sections) (?:is|are) (?:shaded|filled)`)
	vc2x2FacNotMulRe = regexp.MustCompile(`factor of (\d+) rather than a multiple`)
	vc2x2HowManyMore = regexp.MustCompile(`collected (\d+) [a-z]+ and [a-z]+ collected (\d+) [a-z]+\. how many more`)
	vc2x2GoalNeedRe  = regexp.MustCompile(`goal is (\d+) [a-z]+ and (\d+) are already`)
	vc2x2CmpWholeRe  = regexp.MustCompile(`compare\s+(.+?)\s+and\s+(.+?)\.\s+choose the symbol`)
	vc2x2ExpFormRe   = regexp.MustCompile(`write (\d+) as a sum of its nonzero place values`)
	vc2x2OrderListRe = regexp.MustCompile(`order these numbers from least to greatest:\s*([^.]+)\.`)
	vc2x2AfterAddRe  = regexp.MustCompile(`after adding (\d+) more [a-z]+ there were (\d+) [a-z]+ in all`)
	vc2x2OnlyMultRe  = regexp.MustCompile(`contains only multiples of (\d+)\?`)
)

// vc2x2PureSolve extends vcPureSolve strictly from visible prompt text (zero
// server-key peeking) to cover multi-domain Grade 4 prompts (fractions,
// order of operations, place value and subtraction across zeros).
func vc2x2PureSolve(conceptID, rawQuestion string) (string, bool) {
	q := strings.ReplaceAll(rawQuestion, ",", "")
	low := strings.ToLower(strings.TrimSpace(q))

	// Expanded form BEFORE vcPureSolve so the "(for example 4000 + 300 + 5)" hint is not added by vcNativeThreeAdd.
	if m := vc2x2ExpFormRe.FindStringSubmatch(low); m != nil {
		s := m[1]
		var parts []string
		for i := 0; i < len(s); i++ {
			d := int(s[i] - '0')
			if d == 0 {
				continue
			}
			place := 1
			for j := len(s) - 1; j > i; j-- {
				place *= 10
			}
			parts = append(parts, strconv.Itoa(d*place))
		}
		if len(parts) > 0 {
			return strings.Join(parts, ", "), true
		}
	}
	if conceptID == "arith.place.expanded" && (strings.Contains(low, "standard") || strings.Contains(low, "single whole number")) {
		stem := strings.SplitN(low, "enter", 2)[0]
		nums := vcNativeDigitsRe.FindAllString(stem, -1)
		if len(nums) >= 2 {
			sum := 0
			for _, ns := range nums {
				if v, err := strconv.Atoi(ns); err == nil {
					sum += v
				}
			}
			return strconv.Itoa(sum), true
		}
	}

	// Order whole numbers least to greatest.
	if m := vc2x2OrderListRe.FindStringSubmatch(low); m != nil {
		nums := vcNativeDigitsRe.FindAllString(m[1], -1)
		if len(nums) >= 2 {
			vals := make([]int, 0, len(nums))
			for _, ns := range nums {
				if v, err := strconv.Atoi(ns); err == nil {
					vals = append(vals, v)
				}
			}
			sort.Ints(vals)
			out := make([]string, len(vals))
			for i, v := range vals {
				out[i] = strconv.Itoa(v)
			}
			return strings.Join(out, ", "), true
		}
	}

	// Missing start ("After adding A more ..., there were B ... in all").
	if m := vc2x2AfterAddRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && b >= a {
			return strconv.Itoa(b - a), true
		}
	}

	// Check order-of-operations BEFORE vcPureSolve so "Evaluate: 38 - 7 x 4" does
	// not get grabbed by the single-operator multiplication regex.
	if m := vc2x2OrderOpsRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[3])
		c, e3 := strconv.Atoi(m[5])
		if e1 == nil && e2 == nil && e3 == nil {
			op1, op2 := m[2], m[4]
			isMul := func(op string) bool { return op == "x" || op == "×" }
			if isMul(op1) && !isMul(op2) {
				v := a * b
				if op2 == "+" {
					return strconv.Itoa(v + c), true
				}
				return strconv.Itoa(v - c), true
			}
			if !isMul(op1) && isMul(op2) {
				v := b * c
				if op1 == "+" {
					return strconv.Itoa(a + v), true
				}
				return strconv.Itoa(a - v), true
			}
		}
	}

	// Rounding (check 1000 before 100 before 10 so "1000" is never truncated to "10").
	if m := vc2x2RoundFixRe.FindStringSubmatch(low); m != nil && !strings.Contains(low, "each number") {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			unit := 10
			switch m[2] {
			case "1000", "thousand":
				unit = 1000
			case "100", "hundred":
				unit = 100
			}
			return strconv.Itoa(((n + unit/2) / unit) * unit), true
		}
	}

	// Smallest multiple of K >= M.
	if m := vc2x2MinMultRe.FindStringSubmatch(low); m != nil {
		k, e1 := strconv.Atoi(m[1])
		minVal, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && k > 0 {
			return strconv.Itoa(((minVal + k - 1) / k) * k), true
		}
	}

	// "How many of these numbers are prime: ..."
	if strings.Contains(low, "how many of these numbers are prime") {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) > 0 {
			isPrime := func(n int) bool {
				if n < 2 {
					return false
				}
				for d := 2; d*d <= n; d++ {
					if n%d == 0 {
						return false
					}
				}
				return true
			}
			cnt := 0
			for _, ns := range nums {
				if n, err := strconv.Atoi(ns); err == nil && isPrime(n) {
					cnt++
				}
			}
			return strconv.Itoa(cnt), true
		}
	}

	// Difference word problems ("Maya collected A shells and Leo collected B shells. How many more...").
	if m := vc2x2HowManyMore.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil {
			diff := b - a
			if diff < 0 {
				diff = -diff
			}
			return strconv.Itoa(diff), true
		}
	}
	if m := vc2x2GoalNeedRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && a >= b {
			return strconv.Itoa(a - b), true
		}
	}

	// Multiple-choice helpers for factors, place-value tens and points/lines.
	if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
		if m := vc2x2FacNotMulRe.FindStringSubmatch(low); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if d, derr := strconv.Atoi(strings.TrimSpace(om[2])); derr == nil && d > 0 && d < n && n%d == 0 {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2CmpWholeRe.FindStringSubmatch(low); m != nil {
			evalSum := func(expr string) (int, bool) {
				parts := strings.Split(expr, "+")
				tot := 0
				for _, p := range parts {
					v, err := strconv.Atoi(strings.TrimSpace(p))
					if err != nil {
						return 0, false
					}
					tot += v
				}
				return tot, true
			}
			lhs, ok1 := evalSum(m[1])
			rhs, ok2 := evalSum(m[2])
			if ok1 && ok2 {
				sym := "="
				if lhs > rhs {
					sym = ">"
				} else if lhs < rhs {
					sym = "<"
				}
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.Contains(om[2], sym) {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2OnlyMultRe.FindStringSubmatch(low); m != nil {
			k, err := strconv.Atoi(m[1])
			if err == nil && k > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					nums := vcNativeDigitsRe.FindAllString(om[2], -1)
					if len(nums) >= 2 {
						allOK := true
						for _, ns := range nums {
							v, verr := strconv.Atoi(ns)
							if verr != nil || v == 0 || v%k != 0 {
								allOK = false
								break
							}
						}
						if allOK {
							return om[1], true
						}
					}
				}
			}
		}
		if strings.Contains(low, "only prime numbers") || strings.Contains(low, "zero prime numbers") {
			wantZero := strings.Contains(low, "zero prime numbers")
			isPrime := func(n int) bool {
				if n < 2 {
					return false
				}
				for d := 2; d*d <= n; d++ {
					if n%d == 0 {
						return false
					}
				}
				return true
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				nums := vcNativeDigitsRe.FindAllString(om[2], -1)
				if len(nums) >= 2 {
					okOpt := true
					for _, ns := range nums {
						v, verr := strconv.Atoi(ns)
						if verr != nil || isPrime(v) == wantZero {
							okOpt = false
							break
						}
					}
					if okOpt {
						return om[1], true
					}
				}
			}
		}
		if conceptID == "geo.basic.points_lines" && (strings.Contains(low, "90-degree") || strings.Contains(low, "are the lines parallel")) {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if strings.Contains(low, "90-degree") && strings.Contains(ol, "perpendicular") && !strings.Contains(ol, "not perpendicular") {
					return om[1], true
				}
				if strings.Contains(low, "tilt slightly toward") && strings.Contains(ol, "extending the lines makes them cross") {
					return om[1], true
				}
			}
		}
		if conceptID == "geo.basic.points_lines" && (strings.Contains(low, "which figure") || strings.Contains(low, "models this")) {
			want := ""
			if strings.Contains(low, "never stops on either side") || strings.Contains(low, "arrows pointing past both") || strings.Contains(low, "forever in both directions") {
				want = "line"
			} else if strings.Contains(low, "without stopping") || strings.Contains(low, "one endpoint") {
				want = "ray"
			} else if strings.Contains(low, "starts at") && strings.Contains(low, "ends at") {
				want = "line segment"
			} else if strings.Contains(low, "exact location") || strings.Contains(low, "single spot") {
				want = "point"
			}
			if want != "" {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.EqualFold(strings.TrimSpace(om[2]), want) {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2WhichFacRe.FindStringSubmatch(low); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if d, derr := strconv.Atoi(strings.TrimSpace(om[2])); derr == nil && d > 0 && n%d == 0 {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2TensOnesRe.FindStringSubmatch(low); m != nil {
			tens, e1 := strconv.Atoi(m[1])
			ones, e2 := strconv.Atoi(m[2])
			if e1 == nil && e2 == nil {
				want := strconv.Itoa(tens*10 + ones)
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.TrimSpace(om[2]) == want {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2ZeroInT0Re.FindStringSubmatch(low); m != nil {
			want := fmt.Sprintf("%s tens and 0 ones", m[1])
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.Contains(strings.ToLower(om[2]), want) {
					return om[1], true
				}
			}
		}
		if m := vc2x2CmpDigitRe.FindStringSubmatch(low); m != nil {
			d, n1, n2 := m[1], m[2], m[3]
			valIn := func(numStr string) int {
				idx := strings.Index(numStr, d)
				if idx < 0 {
					return -1
				}
				place := 1
				for i := len(numStr) - 1; i > idx; i-- {
					place *= 10
				}
				return int(d[0]-'0') * place
			}
			v1, v2 := valIn(n1), valIn(n2)
			if v1 >= 0 && v2 >= 0 {
				want := fmt.Sprintf("in %s it is worth %d; in %s it is worth %d", n1, v1, n2, v2)
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.Contains(strings.ToLower(om[2]), want) {
						return om[1], true
					}
				}
			}
		}
		if conceptID == "geo.basic.points_lines" && strings.Contains(low, "endpoints") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if (strings.Contains(ol, "beam has 1 endpoint") && strings.Contains(ol, "plank has 2 endpoints")) ||
					(strings.Contains(ol, "ray has 1 endpoint") && strings.Contains(ol, "line segment has 2 endpoints")) {
					return om[1], true
				}
			}
		}
	}

	// Factor yes/no MC ("Is A a factor of B?").
	if m := vc2x2IsFactorRe.FindStringSubmatch(low); m != nil && (strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)")) {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && a > 0 {
			isFac := b%a == 0
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(strings.TrimSpace(om[2]))
				if isFac && strings.HasPrefix(ol, "yes") && (strings.Contains(ol, strconv.Itoa(b/a)) || strings.Contains(ol, "no remainder") || strings.Contains(ol, "evenly")) {
					return om[1], true
				}
				if !isFac && strings.HasPrefix(ol, "no") && strings.Contains(ol, "remainder") {
					return om[1], true
				}
			}
		}
	}

	if ans, ok := vcPureSolve(conceptID, rawQuestion); ok {
		return ans, true
	}

	// Fraction comparison ("Compare: \frac{a}{b} \_\_ \frac{c}{d} (enter > or <)").
	if m := vc2x2FracPairRe.FindStringSubmatch(q); m != nil {
		an, e1 := strconv.Atoi(m[1])
		ad, e2 := strconv.Atoi(m[2])
		bn, e3 := strconv.Atoi(m[3])
		bd, e4 := strconv.Atoi(m[4])
		if e1 == nil && e2 == nil && e3 == nil && e4 == nil && ad > 0 && bd > 0 {
			lhs, rhs := an*bd, bn*ad
			if lhs > rhs {
				return ">", true
			}
			if lhs < rhs {
				return "<", true
			}
			return "=", true
		}
	}

	// Equivalent fractions ("A strip has \frac{a}{b} shaded. Write the same amount as a fraction with denominator D.").
	if conceptID == "frac.basics.equivalent" || strings.Contains(low, "with denominator") {
		fm := vc2x2FracOneRe.FindStringSubmatch(q)
		dm := vc2x2EquivDenRe.FindStringSubmatch(low)
		if fm != nil && dm != nil {
			n, e1 := strconv.Atoi(fm[1])
			d, e2 := strconv.Atoi(fm[2])
			td, e3 := strconv.Atoi(dm[1])
			if e1 == nil && e2 == nil && e3 == nil && d > 0 && td%d == 0 {
				return fmt.Sprintf("%d/%d", n*(td/d), td), true
			}
		}
	}

	// Fraction number line ("split into D equal jumps. A point sits S jump(s) to the right of 0 / left of 1").
	if m := vc2x2NumLineRe.FindStringSubmatch(low); m != nil {
		den, e1 := strconv.Atoi(m[1])
		steps, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && den > 0 {
			num := steps
			if strings.Contains(m[3], "left of 1") {
				num = den - steps
			}
			return fmt.Sprintf("%d/%d", num, den), true
		}
	}

	// Fraction parts (numerator / denominator of \frac{a}{b}).
	if fm := vc2x2FracOneRe.FindStringSubmatch(q); fm != nil {
		if strings.Contains(low, "numerator") && !strings.Contains(low, "denominator") {
			return fm[1], true
		}
		if strings.Contains(low, "denominator") && !strings.Contains(low, "numerator") {
			return fm[2], true
		}
	}

	// Fraction concept: equal parts yes/no MC or shaded fraction.
	if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
		if conceptID == "frac.basics.concept" {
			want := ""
			if strings.Contains(low, "not equal") || strings.Contains(low, "unequal") || strings.Contains(low, "different sizes") {
				want = "no"
			} else if strings.Contains(low, "equal parts") || strings.Contains(low, "same size") {
				want = "yes"
			}
			if want != "" {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.EqualFold(strings.TrimSpace(om[2]), want) {
						return om[1], true
					}
				}
			}
		}
		// Fraction benchmark MC ("less than 1/2", "equal to 1/2", "greater than 1/2" or closer to 0, 1/2, 1).
		if conceptID == "frac.ops.benchmark" {
			if fm := vc2x2FracOneRe.FindStringSubmatch(q); fm != nil {
				n, e1 := strconv.Atoi(fm[1])
				d, e2 := strconv.Atoi(fm[2])
				if e1 == nil && e2 == nil && d > 0 {
					val := float64(n) / float64(d)
					var wantSub string
					if strings.Contains(low, "closer to") {
						d0 := val
						dHalf := val - 0.5
						if dHalf < 0 {
							dHalf = -dHalf
						}
						d1 := 1.0 - val
						if d0 <= dHalf && d0 <= d1 {
							wantSub = "0"
						} else if d1 < dHalf {
							wantSub = "1"
						} else {
							wantSub = "1/2"
						}
					} else if 2*n < d {
						wantSub = "less than"
					} else if 2*n == d {
						wantSub = "equal to"
					} else {
						wantSub = "greater than"
					}
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						ol := strings.ToLower(strings.TrimSpace(om[2]))
						if wantSub == "0" || wantSub == "1" || wantSub == "1/2" {
							if ol == wantSub || strings.Contains(ol, wantSub) {
								return om[1], true
							}
						} else if strings.Contains(ol, wantSub) {
							return om[1], true
						}
					}
				}
			}
		}
		// Whole-number or decimal comparison MC ("greater than (>)", "less than (<)", "equal to (=)").
		if conceptID == "arith.compare.whole" || conceptID == "arith.dec.compare" {
			nums := vcNativeDigitsRe.FindAllString(strings.SplitN(q, "\nA)", 2)[0], -1)
			if len(nums) == 2 {
				a, e1 := strconv.Atoi(nums[0])
				b, e2 := strconv.Atoi(nums[1])
				if e1 == nil && e2 == nil {
					sym := "="
					if a > b {
						sym = ">"
					} else if a < b {
						sym = "<"
					}
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if strings.Contains(om[2], sym) {
							return om[1], true
						}
					}
				}
			}
		}
		return "", false
	}

	if m := vc2x2EqualPartRe.FindStringSubmatch(low); m != nil {
		return m[2] + "/" + m[1], true
	}

	// Order of operations ("Evaluate: a op1 b op2 c").
	if m := vc2x2OrderOpsRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[3])
		c, e3 := strconv.Atoi(m[5])
		if e1 == nil && e2 == nil && e3 == nil {
			op1, op2 := m[2], m[4]
			isMul := func(op string) bool { return op == "x" || op == "×" }
			if isMul(op1) && !isMul(op2) {
				v := a * b
				if op2 == "+" {
					return strconv.Itoa(v + c), true
				}
				return strconv.Itoa(v - c), true
			}
			if !isMul(op1) && isMul(op2) {
				v := b * c
				if op1 == "+" {
					return strconv.Itoa(a + v), true
				}
				return strconv.Itoa(a - v), true
			}
		}
	}

	return "", false
}

// vcStructuralMisconception produces a mathematically plausible learner error
// ONLY when the actual problem structure triggers that misconception (never
// hallucinating a carrying mistake on a no-carry prompt like 42 + 14).
// Returns (wrongAnswer, true) when triggered, or ("", false) when the prompt
// does not contain the triggering structure.
func vcStructuralMisconception(conceptID, question, correctAns string, careless bool) (string, bool) {
	q := strings.ReplaceAll(question, ",", "")
	q = strings.ReplaceAll(q, `\(`, "")
	q = strings.ReplaceAll(q, `\)`, "")
	low := strings.ToLower(strings.TrimSpace(q))

	if careless {
		if n, err := strconv.Atoi(strings.TrimSpace(correctAns)); err == nil && n > 2 {
			return strconv.Itoa(n - 1), true
		}
		return "", false
	}

	switch conceptID {
	case "arith.add.carry":
		// Trigger "drops the carried ten" ONLY when ones digits actually sum to >= 10.
		if m := vcNativeAddSubRe.FindStringSubmatch(low); m != nil && (m[2] == "+" || m[2] == "plus") {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil && (a%10)+(b%10) >= 10 {
				wrong := a + b - 10
				if wrong >= 0 && strconv.Itoa(wrong) != correctAns {
					return strconv.Itoa(wrong), true
				}
			}
		}
		return "", false

	case "arith.sub.zeros":
		// Trigger across-zeros borrow error ONLY when a column genuinely requires borrowing.
		var a, b int
		if m := vcNativeAddSubRe.FindStringSubmatch(low); m != nil && (m[2] == "-" || m[2] == "−" || m[2] == "minus") {
			a, _ = strconv.Atoi(m[1])
			b, _ = strconv.Atoi(m[3])
		} else if m := vcNativeMissSub.FindStringSubmatch(low); m != nil {
			a, _ = strconv.Atoi(m[1])
			b, _ = strconv.Atoi(m[2])
		} else if m := vc2x2SubWordRe.FindStringSubmatch(low); m != nil {
			a, _ = strconv.Atoi(m[1])
			b, _ = strconv.Atoi(m[2])
		}
		if a > b && b > 0 && ((a%10) < (b%10) || ((a/10)%10) < ((b/10)%10)) {
			bump := 100
			if a >= 1000 {
				bump = 1000
			}
			wrong := (a - b) + bump
			if strconv.Itoa(wrong) != correctAns {
				return strconv.Itoa(wrong), true
			}
		}
		return "", false

	case "arith.sub.borrow":
		// Trigger smaller-from-larger flip ONLY when ones borrow is required.
		if m := vcNativeAddSubRe.FindStringSubmatch(low); m != nil && (m[2] == "-" || m[2] == "−" || m[2] == "minus") {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil && a > b && (a%10) < (b%10) {
				wrong := (a - b) + 10
				if strconv.Itoa(wrong) != correctAns {
					return strconv.Itoa(wrong), true
				}
			}
		}
		return "", false

	case "arith.mult.concept":
		// Additive confusion: adds groups + size instead of multiplying (only when a, b >= 2).
		if m := vcNativeEqGrpRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[2])
			if e1 == nil && e2 == nil && a >= 2 && b >= 2 && a+b != a*b {
				return strconv.Itoa(a + b), true
			}
		}
		if m := vcNativeMulDivRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil && a >= 2 && b >= 2 && a+b != a*b {
				return strconv.Itoa(a + b), true
			}
		}
		return "", false

	case "arith.mult.tables":
		// Harder-table slip ONLY when max(a, b) >= 6 and min(a, b) >= 3.
		if m := vcNativeMulDivRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil && min(a, b) >= 3 && max(a, b) >= 6 {
				wrong := (a - 1) * b
				if strconv.Itoa(wrong) != correctAns {
					return strconv.Itoa(wrong), true
				}
			}
		}
		return "", false

	case "arith.mult.double":
		// Tens-only partial product trap when width has a nonzero ones digit.
		if m := vcNativeMulDivRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil {
				rows, width := min(a, b), max(a, b)
				if rows >= 2 && width >= 11 && width%10 > 0 {
					wrong := rows*(width/10*10) + (width % 10)
					if strconv.Itoa(wrong) != correctAns {
						return strconv.Itoa(wrong), true
					}
				}
			}
		}
		return "", false

	case "arith.round.thousands":
		// Midpoint tie-down trap ONLY on exact midpoint ties (n % 1000 == 500).
		if m := vcNativeRoundRe.FindStringSubmatch(low); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n%1000 == 500 {
				return strconv.Itoa((n / 1000) * 1000), true
			}
		}
		return "", false

	case "frac.ops.compare":
		// Larger-denominator trap ONLY on same-numerator pairs.
		if m := vc2x2FracPairRe.FindStringSubmatch(q); m != nil {
			an, _ := strconv.Atoi(m[1])
			ad, _ := strconv.Atoi(m[2])
			bn, _ := strconv.Atoi(m[3])
			bd, _ := strconv.Atoi(m[4])
			if an == bn && ad != bd {
				if correctAns == ">" {
					return "<", true
				}
				return ">", true
			}
		}
		return "", false
	}
	return "", false
}

type vc2x2Config struct {
	Code            string   `json:"code"`
	Label           string   `json:"label"`
	MaxTasksPerDay  int      `json:"max_tasks_per_day"`
	DailyItemBudget int      `json:"daily_item_budget"` // 0 = task-count capped only (Experiments A/C)
	PlacementGoals  []string `json:"placement_goals"`
}

type vc2x2LearnerMetrics struct {
	Alias                    string         `json:"alias"`
	Profile                  string         `json:"profile"`
	DiagProbes               int            `json:"diag_probes"`
	EarnedXP                 int            `json:"earned_xp"`
	SubByDay                 [5]int         `json:"submissions_by_day"`
	LessonsCompleted         int            `json:"lessons_completed"`
	QuizzesCompleted         int            `json:"quizzes_completed"`
	ReviewsCompleted         int            `json:"reviews_completed"`
	IndependentChecks        int            `json:"independent_checks"`
	FirstIndDay              int            `json:"first_ind_day"`
	FirstIndItem             int            `json:"first_ind_item"`
	RepeatedAfterPerfect     int            `json:"repeated_lessons_after_perfect"`
	RepeatedConcepts         map[string]int `json:"repeated_after_perfect_by_concept"`
	KnownMaterialItems       int            `json:"known_material_items"`
	WeaknessesInstructed     []string       `json:"weaknesses_instructed"`
	WeaknessesUnreached      []string       `json:"weaknesses_unreached"`
	FreshIndAfterInstruction int            `json:"fresh_ind_after_instruction"`
	MasteredConceptsCount    int            `json:"mastered_concepts_count"`
	UnsupportedCount         int            `json:"unsupported_count"`
	UnsupportedPrompts       []string       `json:"unsupported_prompts,omitempty"`
	Detours                  []string       `json:"detours"`
	ReportNextMatchesPrimary bool           `json:"report_next_matches_primary"`
	ReportReopenZeroDrift    bool           `json:"report_reopen_zero_drift"`
	ReportNoInflatedClaims   bool           `json:"report_no_inflated_claims"`
	ReportedDemonstrated     []string       `json:"reported_demonstrated_topics"`
	WeeklyNext               string         `json:"weekly_next"`
}

type vc2x2ExperimentResult struct {
	Config   vc2x2Config           `json:"config"`
	Learners []vc2x2LearnerMetrics `json:"learners"`
}

func runVC2x2Experiment(t *testing.T, cfg vc2x2Config, outDir string) vc2x2ExperimentResult {
	t.Helper()
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "vc2x2_"+cfg.Code+".db")
	h := openVCHost(t, dbPath)
	defer func() {
		if h != nil && h.db != nil {
			h.db.Close()
		}
	}()

	code, ownBody, ownRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/signup",
		`{"username":"vcowner","email":"vc-owner@local.test","password":"PreviewPass123!Aa","name":"Parent"}`)
	if code != 200 {
		t.Fatalf("%s owner signup failed (%d): %s", cfg.Code, code, ownRaw)
	}
	ownerID, _ := ownBody["student_id"].(string)
	ownerTok, _ := ownBody["token"].(string)
	if err := h.db.SetStudentRole(ownerID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}

	reviewedSet := map[string]bool{productConcept: true}
	for _, topic := range grade4ReviewedTopicOrder {
		reviewedSet[topic.id] = true
	}

	type learnerSpec struct {
		alias      string
		profile    string
		weaknesses map[string]bool
		carelessD2 bool
	}
	specs := []learnerSpec{
		{
			alias:      "Learner 1",
			profile:    "Student A — Advanced (fluent across domains, 1 careless slip on Day 2)",
			weaknesses: map[string]bool{},
			carelessD2: true,
		},
		{
			alias:      "Learner 2",
			profile:    "Student B — Typical (competent basics, gaps in arith.mult.double and arith.sub.zeros)",
			weaknesses: map[string]bool{"arith.mult.double": true, "arith.sub.zeros": true},
		},
		{
			alias:      "Learner 3",
			profile:    "Student C — Developing (prerequisite gaps in arith.add.carry, arith.mult.concept, arith.mult.tables, arith.mult.double, arith.sub.borrow)",
			weaknesses: map[string]bool{"arith.add.carry": true, "arith.mult.concept": true, "arith.mult.tables": true, "arith.mult.double": true, "arith.sub.borrow": true},
		},
	}

	ids := make([]restartIdentity, len(specs))
	for i, sp := range specs {
		c, b, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, sp.alias))
		if c != 200 {
			t.Fatalf("%s guest %s failed (%d): %s", cfg.Code, sp.alias, c, raw)
		}
		tok, _ := b["token"].(string)
		id, _ := b["student_id"].(string)
		ids[i] = restartIdentity{ID: id, Token: tok}
	}

	diagProbes := make([]int, len(specs))
	subByDay := make([][5]int, len(specs))
	totalPostDiagItems := make([]int, len(specs))
	lessonsCompleted := make([]int, len(specs))
	quizzesCompleted := make([]int, len(specs))
	reviewsCompleted := make([]int, len(specs))
	indChecks := make([]int, len(specs))
	firstIndDay := make([]int, len(specs))
	firstIndItem := make([]int, len(specs))
	repeatedAfterPerfect := make([]int, len(specs))
	repeatedByConcept := make([]map[string]int, len(specs))
	lastSittingPerfect := make([]map[string]bool, len(specs))
	knownMaterialItems := make([]int, len(specs))
	instructedConcepts := make([]map[string]bool, len(specs))
	freshIndAfterInst := make([]int, len(specs))
	unsupportedCount := make([]int, len(specs))
	unsupportedPrompts := make([][]string, len(specs))
	detours := make([]map[string]bool, len(specs))
	missCounts := make([]map[string]int, len(specs))
	placementKnown := make([]map[string]bool, len(specs))
	seenExclude := make([]map[string][]string, len(specs))
	carelessUsed := make([]bool, len(specs))

	for i := range specs {
		repeatedByConcept[i] = map[string]int{}
		lastSittingPerfect[i] = map[string]bool{}
		instructedConcepts[i] = map[string]bool{}
		detours[i] = map[string]bool{}
		missCounts[i] = map[string]int{}
		placementKnown[i] = map[string]bool{}
		seenExclude[i] = map[string][]string{}
	}

	drainEffects := func() {
		for round := 0; round < 5; round++ {
			if err := h.app.eng.ProcessStudyEffects("", 200); err != nil {
				t.Fatalf("%s ProcessStudyEffects: %v", cfg.Code, err)
			}
		}
	}

	shouldTriggerWrong := func(idx, day int, cid, q, correctAns string) (string, bool) {
		sp := specs[idx]
		if sp.carelessD2 && day == 2 && !carelessUsed[idx] {
			if wrong, ok := vcStructuralMisconception(cid, q, correctAns, true); ok {
				carelessUsed[idx] = true
				return wrong, true
			}
		}
		if !sp.weaknesses[cid] {
			return "", false
		}
		// Developing/typical learners make at most 2 structurally-triggered mistakes
		// per weak concept during early Days 1-2 (Day 1-3 for tables) before learning it.
		limit := 2
		maxDay := 2
		if cid == "arith.mult.tables" {
			limit = 1
			maxDay = 3
		}
		if cid == "arith.mult.double" {
			limit = 1
			maxDay = 1
		}
		if day <= maxDay && missCounts[idx][cid] < limit {
			if wrong, ok := vcStructuralMisconception(cid, q, correctAns, false); ok {
				missCounts[idx][cid]++
				return wrong, true
			}
		}
		return "", false
	}

	recordIndCheck := func(idx, day int, cid string, correct bool) {
		indChecks[idx]++
		if firstIndDay[idx] == 0 {
			firstIndDay[idx] = day
			firstIndItem[idx] = totalPostDiagItems[idx]
		}
		if correct && instructedConcepts[idx][cid] {
			freshIndAfterInst[idx]++
		}
	}

	diagGoalsJSON, _ := json.Marshal(map[string]any{"concept_ids": cfg.PlacementGoals})

	runOneDay := func(idx, day int) {
		sp := specs[idx]
		st := ids[idx]
		dayPostDiagItems := 0
		maxTasks := cfg.MaxTasksPerDay
		if cfg.DailyItemBudget > 0 && maxTasks < 12 {
			maxTasks = 12
		}

		for taskNum := 1; taskNum <= maxTasks; taskNum++ {
			if cfg.DailyItemBudget > 0 && dayPostDiagItems >= cfg.DailyItemBudget {
				break
			}
			c, nextBody, nextRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/next", "")
			if c != 200 {
				t.Fatalf("%s %s day %d GET /api/next failed (%d): %s", cfg.Code, sp.alias, day, c, nextRaw)
			}
			primary, _ := nextBody["primary"].(map[string]any)
			family, _ := nextBody["family"].(map[string]any)
			if primary == nil {
				break
			}
			nextID, _ := primary["id"].(string)
			nextKind, _ := primary["kind"].(string)
			nextCID, _ := primary["conceptId"].(string)
			nextReason, _ := primary["reason"].(string)
			famResume, _ := family["resume"].(string)
			famHref, _ := family["href"].(string)
			famWaiting, _ := family["waiting"].(bool)

			if nextCID != "" && !reviewedSet[nextCID] {
				detours[idx][fmt.Sprintf("Day %d: %s (%s, %s)", day, nextCID, nextKind, nextReason)] = true
			}

			// 1. Placement diagnostic.
			if nextID == "diagnostic" || famResume == "placement" {
				c, dStart, dRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic", string(diagGoalsJSON))
				if c != 200 {
					t.Fatalf("%s %s diagnostic start failed (%d): %s", cfg.Code, sp.alias, c, dRaw)
				}
				dsid, _ := dStart["session_id"].(string)
				cid, _ := dStart["concept_id"].(string)
				question, _ := dStart["question"].(string)
				workID, _ := dStart["work_id"].(string)
				for probe := 0; probe < 50 && cid != ""; probe++ {
					ans, ok := vc2x2PureSolve(cid, question)
					unsupported := false
					wantMiss := false
					if !ok {
						unsupported = true
						unsupportedCount[idx]++
						unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("diag %s: %s", cid, question))
						ans = "0"
					} else if sp.weaknesses[cid] {
						if wrong, trig := vcStructuralMisconception(cid, question, ans, false); trig {
							ans = wrong
							wantMiss = true
						} else if wrong, trig := vcStructuralMisconception(cid, question, ans, true); trig {
							ans = wrong
							wantMiss = true
						}
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": dsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 4.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic/answer", string(payload))
					if c != 200 {
						t.Fatalf("%s %s diagnostic answer failed (%d): %s", cfg.Code, sp.alias, c, raw)
					}
					diagProbes[idx]++
					subByDay[idx][day-1]++
					correct, _ := resp["correct"].(bool)
					if !unsupported && !wantMiss && !correct {
						t.Fatalf("%s %s placement grading mismatch on %s (%q): ans=%s resp=%s", cfg.Code, sp.alias, cid, question, ans, raw)
					}
					if correct && !sp.weaknesses[cid] {
						placementKnown[idx][cid] = true
					}
					if done, _ := resp["done"].(bool); done {
						break
					}
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				c, _, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid))
				if c != 200 {
					t.Fatalf("%s %s goal plan failed (%d): %s", cfg.Code, sp.alias, c, raw)
				}
				drainEffects()
				continue
			}

			// 2. Native Review session.
			if famResume == "review" || nextKind == "review" {
				if famWaiting {
					break
				}
				c, rStart, rRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/session", `{}`)
				if c != 200 {
					t.Fatalf("%s %s review start failed (%d): %s", cfg.Code, sp.alias, c, rRaw)
				}
				rsid, _ := rStart["session_id"].(string)
				qObj, _ := rStart["question"].(map[string]any)
				if qObj == nil {
					break
				}
				doneAny := false
				for item := 0; item < 6 && qObj != nil; item++ {
					rcid, _ := qObj["concept_id"].(string)
					rq, _ := qObj["question"].(string)
					attID, _ := qObj["attempt_id"].(string)
					ans, ok := vc2x2PureSolve(rcid, rq)
					if !ok {
						unsupportedCount[idx]++
						unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("review %s: %s", rcid, rq))
						break
					}
					wantMiss := false
					if wrong, trig := shouldTriggerWrong(idx, day, rcid, rq, ans); trig {
						ans = wrong
						wantMiss = true
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/answer", string(payload))
					if c != 200 {
						t.Fatalf("%s %s review answer failed (%d): %s", cfg.Code, sp.alias, c, raw)
					}
					subByDay[idx][day-1]++
					dayPostDiagItems++
					totalPostDiagItems[idx]++
					resObj, _ := resp["result"].(map[string]any)
					correct, _ := resObj["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s %s review grading mismatch on %s (%q): ans=%s resp=%s", cfg.Code, sp.alias, rcid, rq, ans, raw)
					}
					recordIndCheck(idx, day, rcid, correct)
					if done, _ := resp["done"].(bool); done {
						doneAny = true
						break
					}
					qObj, _ = resp["next_question"].(map[string]any)
				}
				drainEffects()
				if doneAny {
					reviewsCompleted[idx]++
				}
				continue
			}

			// 3. Native Mastery Check / Quiz session.
			if famResume == "quiz" || famResume == "lesson" || famResume == "followup" || nextKind == "mastery_check" {
				body := `{}`
				if famResume == "lesson" || famResume == "followup" || strings.Contains(famHref, "mode=lantern") {
					body = `{"purpose":"lantern"}`
				}
				c, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", body)
				if c != 200 {
					t.Fatalf("%s %s quiz start failed (%d): %s", cfg.Code, sp.alias, c, qRaw)
				}
				qsid, _ := qStart["session_id"].(string)
				cid, _ := qStart["concept_id"].(string)
				question, _ := qStart["question"].(string)
				workID, _ := qStart["work_id"].(string)
				quizDone := false
				for item := 0; item < 12 && cid != ""; item++ {
					if lanternObj, ok := qStart["lantern"].(map[string]any); ok && lanternObj != nil {
						if mode, _ := lanternObj["kind"].(string); mode == "reasoning" {
							unsupportedCount[idx]++
							break
						}
					}
					ans, ok := vc2x2PureSolve(cid, question)
					if !ok {
						unsupportedCount[idx]++
						unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("quiz %s: %s", cid, question))
						break
					}
					wantMiss := false
					if wrong, trig := shouldTriggerWrong(idx, day, cid, question, ans); trig {
						ans = wrong
						wantMiss = true
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": qsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 5.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
					if c != 200 {
						unsupportedCount[idx]++
						break
					}
					subByDay[idx][day-1]++
					dayPostDiagItems++
					totalPostDiagItems[idx]++
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s %s quiz grading mismatch on %s (%q): ans=%s resp=%s", cfg.Code, sp.alias, cid, question, ans, raw)
					}
					recordIndCheck(idx, day, cid, correct)
					if done, _ := resp["done"].(bool); done {
						quizDone = true
						break
					}
					qStart = resp
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				drainEffects()
				if quizDone {
					quizzesCompleted[idx]++
				}
				continue
			}

			// 4. Native Lantern Observatory practice.
			if (nextKind == "learn" || nextKind == "practice") && nextCID == productConcept {
				instructedConcepts[idx][productConcept] = true
				if lastSittingPerfect[idx][productConcept] {
					repeatedAfterPerfect[idx]++
					repeatedByConcept[idx][productConcept]++
				}
				sittingHadMiss := false
				lanternDone := false
				for lTurn := 0; lTurn < 12; lTurn++ {
					c, lBody, lRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+productConcept+"/practice?lantern=1", "")
					if c != 200 {
						t.Fatalf("%s %s lantern fetch failed (%d): %s", cfg.Code, sp.alias, c, lRaw)
					}
					lantern, _ := lBody["lantern"].(map[string]any)
					if lantern == nil {
						break
					}
					lStep, _ := lantern["step"].(string)
					rowsF, _ := lantern["rows"].(float64)
					widthF, _ := lantern["width"].(float64)
					revF, _ := lantern["revision"].(float64)
					promptStr, _ := lantern["prompt"].(string)
					if lStep == "" || lStep == "done" || lStep == "wall23-done" || lStep == "context-done" || lStep == "transfer-done" || lStep == "stretch-done" || lStep == "pause" {
						lanternDone = true
						break
					}
					ans, ok := vcNativeSolveLanternStep(lStep, promptStr, int(rowsF), int(widthF))
					if !ok {
						unsupportedCount[idx]++
						break
					}
					wantMiss := false
					if ans != "continue" && sp.weaknesses[productConcept] && day == 1 && missCounts[idx][productConcept] == 0 {
						if lStep == "fact6" || lStep == "total" || lStep == "independent" {
							missCounts[idx][productConcept]++
							wantMiss = true
							ans = "12"
							if ans == strconv.Itoa(int(rowsF)*int(widthF)) {
								ans = "10"
							}
						}
					}
					payload, _ := json.Marshal(map[string]any{"step": lStep, "revision": uint64(revF), "answer": ans})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/lantern", string(payload))
					if c != 200 {
						t.Fatalf("%s %s lantern submit failed (%d): %s", cfg.Code, sp.alias, c, raw)
					}
					subByDay[idx][day-1]++
					dayPostDiagItems++
					totalPostDiagItems[idx]++
					correct, _ := resp["correct"].(bool)
					if !correct {
						sittingHadMiss = true
					}
					if !wantMiss && !correct {
						t.Fatalf("%s %s lantern grading mismatch step=%s: ans=%s resp=%s", cfg.Code, sp.alias, lStep, ans, raw)
					}
				}
				if lanternDone {
					lessonsCompleted[idx]++
					lastSittingPerfect[idx][productConcept] = !sittingHadMiss
				}
				drainEffects()
				continue
			}

			// 5. Native regular Learn / Practice matching LearnStepper (2 consecutive correct per KP).
			if (nextKind == "learn" || nextKind == "practice") && nextCID != "" {
				if lastSittingPerfect[idx][nextCID] {
					repeatedAfterPerfect[idx]++
					repeatedByConcept[idx][nextCID]++
				}
				instructedConcepts[idx][nextCID] = true
				c, kpBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+url.PathEscape(nextCID)+"/kp", "")
				totalKPs := 1
				if c == 200 {
					if kps, ok := kpBody["kps"].([]any); ok && len(kps) > 0 {
						totalKPs = len(kps)
					}
				}
				lessonComplete := true
				sittingHadMiss := false
				stoppedUnsup := false
				for kpOrd := 1; kpOrd <= totalKPs; kpOrd++ {
					consec := 0
					exhausted := false
					for qTry := 1; qTry <= 4 && consec < 2; qTry++ {
						qURL := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=%d", url.PathEscape(nextCID), kpOrd)
						for _, ex := range seenExclude[idx][nextCID] {
							qURL += "&exclude=" + url.QueryEscape(ex)
						}
						c, pBody, pRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, qURL, "")
						if c != 200 {
							t.Fatalf("%s %s practice fetch %s kp=%d failed (%d): %s", cfg.Code, sp.alias, nextCID, kpOrd, c, pRaw)
						}
						qs, _ := pBody["questions"].([]any)
						if len(qs) == 0 {
							exhausted = true
							break
						}
						qObj, _ := qs[0].(map[string]any)
						question, _ := qObj["question"].(string)
						seenExclude[idx][nextCID] = append(seenExclude[idx][nextCID], question)
						if len(seenExclude[idx][nextCID]) > 20 {
							seenExclude[idx][nextCID] = seenExclude[idx][nextCID][len(seenExclude[idx][nextCID])-20:]
						}

						ans, ok := vc2x2PureSolve(nextCID, question)
						if !ok {
							unsupportedCount[idx]++
							unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("study %s kp=%d: %s", nextCID, kpOrd, question))
							lessonComplete = false
							stoppedUnsup = true
							break
						}
						wantMiss := false
						if wrong, trig := shouldTriggerWrong(idx, day, nextCID, question, ans); trig {
							ans = wrong
							wantMiss = true
						}
						subID := fmt.Sprintf("vc2x2-%s-%s-d%d-t%d-kp%d-q%d", cfg.Code, st.ID, day, taskNum, kpOrd, qTry)
						payload, _ := json.Marshal(map[string]any{
							"concept_id": nextCID, "answer": ans, "elapsed": 5.0,
							"question": question, "submission_id": subID, "kp_ordinal": kpOrd,
						})
						c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(payload))
						if c != 200 {
							t.Fatalf("%s %s study answer %s failed (%d): %s", cfg.Code, sp.alias, nextCID, c, raw)
						}
						subByDay[idx][day-1]++
						dayPostDiagItems++
						totalPostDiagItems[idx]++
						if placementKnown[idx][nextCID] {
							knownMaterialItems[idx]++
						}
						correct, _ := resp["correct"].(bool)
						if !wantMiss && !correct {
							t.Fatalf("%s %s study grading mismatch %s kp=%d (%q): ans=%s resp=%s", cfg.Code, sp.alias, nextCID, kpOrd, question, ans, raw)
						}
						if correct {
							consec++
						} else {
							consec = 0
							sittingHadMiss = true
						}
					}
					if stoppedUnsup {
						break
					}
					if consec < 2 && !exhausted {
						lessonComplete = false
						break
					}
				}
				drainEffects()
				if lessonComplete {
					lessonsCompleted[idx]++
					lastSittingPerfect[idx][nextCID] = !sittingHadMiss
				} else if stoppedUnsup {
					break
				}
				continue
			}

			break
		}
	}

	// Simulate Days 1-5 with Day 2->3 SQLite server reboot.
	for day := 1; day <= 5; day++ {
		for idx := range specs {
			runOneDay(idx, day)
		}
		drainEffects()
		if day == 2 {
			h.db.Close()
			h = nil
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
			h = openVCHost(t, dbPath)
			drainEffects()
		} else if day < 5 {
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
		}
	}

	// Verify reopen zero drift & parent report fidelity across all 3 learners.
	preNext := make([]string, len(specs))
	preProg := make([]int, len(specs))
	for idx, st := range ids {
		c, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if c != 200 {
			t.Fatalf("%s pre-reopen export failed (%d): %s", cfg.Code, c, raw)
		}
		w, _ := body["weekly"].(map[string]any)
		preNext[idx], _ = w["next"].(string)
		d, _ := body["diagnostics"].(map[string]any)
		p, _ := d["progress"].([]any)
		preProg[idx] = len(p)
	}
	h.db.Close()
	h = nil
	h = openVCHost(t, dbPath)
	drainEffects()

	metrics := make([]vc2x2LearnerMetrics, len(specs))
	for idx, sp := range specs {
		st := ids[idx]
		c, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if c != 200 {
			t.Fatalf("%s post-reopen export failed (%d): %s", cfg.Code, c, raw)
		}
		if outDir != "" {
			_ = os.MkdirAll(outDir, 0o755)
			_ = os.WriteFile(filepath.Join(outDir, fmt.Sprintf("exp_%s_learner%d_export.json", cfg.Code, idx+1)), []byte(raw), 0o600)
		}

		xp, _, err := h.db.GetXP(st.ID)
		if err != nil {
			t.Fatal(err)
		}
		atts := mustAttempts(t, h.db, st.ID)
		indByConcept := map[string]int{}
		for _, a := range atts {
			if a.Correct && (a.Source == "quiz" || a.Source == "review" || a.Source == "diagnostic") {
				indByConcept[a.ConceptID]++
			}
		}

		w, _ := body["weekly"].(map[string]any)
		wnext, _ := w["next"].(string)
		d, _ := body["diagnostics"].(map[string]any)
		pList, _ := d["progress"].([]any)
		masteredCount := 0
		for _, item := range pList {
			if pm, ok := item.(map[string]any); ok && pm["status"] == "MASTERED" {
				masteredCount++
			}
		}
		rec, _ := d["recommendation"].(map[string]any)
		prim, _ := rec["primary"].(map[string]any)
		zeroDrift := wnext == preNext[idx] && len(pList) == preProg[idx]
		nextMatch := wnext != "" && ((prim != nil && prim["kind"] != "") || strings.Contains(wnext, "Resume the saved check"))

		noInflated := true
		var demoTopics []string
		if topics, ok := body["topics"].([]any); ok {
			for _, item := range topics {
				tm, _ := item.(map[string]any)
				stStr, _ := tm["status"].(string)
				cid, _ := tm["concept_id"].(string)
				if stStr == "demonstrated" || stStr == "retained" {
					demoTopics = append(demoTopics, cid)
					if indByConcept[cid] == 0 {
						noInflated = false
					}
				}
			}
		}
		sort.Strings(demoTopics)

		var weakInst, weakUnreach []string
		for wc := range sp.weaknesses {
			if instructedConcepts[idx][wc] {
				weakInst = append(weakInst, wc)
			} else {
				weakUnreach = append(weakUnreach, wc)
			}
		}
		sort.Strings(weakInst)
		sort.Strings(weakUnreach)

		var detList []string
		for dm := range detours[idx] {
			detList = append(detList, dm)
		}
		sort.Strings(detList)

		metrics[idx] = vc2x2LearnerMetrics{
			Alias:                    sp.alias,
			Profile:                  sp.profile,
			DiagProbes:               diagProbes[idx],
			EarnedXP:                 xp,
			SubByDay:                 subByDay[idx],
			LessonsCompleted:         lessonsCompleted[idx],
			QuizzesCompleted:         quizzesCompleted[idx],
			ReviewsCompleted:         reviewsCompleted[idx],
			IndependentChecks:        indChecks[idx],
			FirstIndDay:              firstIndDay[idx],
			FirstIndItem:             firstIndItem[idx],
			RepeatedAfterPerfect:     repeatedAfterPerfect[idx],
			RepeatedConcepts:         repeatedByConcept[idx],
			KnownMaterialItems:       knownMaterialItems[idx],
			WeaknessesInstructed:     weakInst,
			WeaknessesUnreached:      weakUnreach,
			FreshIndAfterInstruction: freshIndAfterInst[idx],
			MasteredConceptsCount:    masteredCount,
			UnsupportedCount:         unsupportedCount[idx],
			UnsupportedPrompts:       unsupportedPrompts[idx],
			Detours:                  detList,
			ReportNextMatchesPrimary: nextMatch,
			ReportReopenZeroDrift:    zeroDrift,
			ReportNoInflatedClaims:   noInflated,
			ReportedDemonstrated:     demoTopics,
			WeeklyNext:               wnext,
		}
	}

	return vc2x2ExperimentResult{Config: cfg, Learners: metrics}
}

// TestGrade4VirtualClassroom2x2Experiments runs the four controlled Week 1
// experiments (A baseline, B 15-minute duration, C multi-domain placement,
// D combined) against the UNMODIFIED native Mathua engine with structurally
// triggered learner misconceptions.
func TestGrade4VirtualClassroom2x2Experiments(t *testing.T) {
	outDir := os.Getenv("VIRTUAL_CLASSROOM_2X2_OUT")
	multiDomain := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
	configs := []vc2x2Config{
		{Code: "A", Label: "Baseline (3 tasks/day, mult placement)", MaxTasksPerDay: 3, DailyItemBudget: 0, PlacementGoals: []string{"arith.mult.double"}},
		{Code: "B", Label: "Realistic duration (15 min / 18 items/day, mult placement)", MaxTasksPerDay: 12, DailyItemBudget: 18, PlacementGoals: []string{"arith.mult.double"}},
		{Code: "C", Label: "Broader placement (3 tasks/day, multi-domain placement)", MaxTasksPerDay: 3, DailyItemBudget: 0, PlacementGoals: multiDomain},
		{Code: "D", Label: "Combined (15 min / 18 items/day, multi-domain placement)", MaxTasksPerDay: 12, DailyItemBudget: 18, PlacementGoals: multiDomain},
	}

	results := make([]vc2x2ExperimentResult, 0, len(configs))
	for _, cfg := range configs {
		res := runVC2x2Experiment(t, cfg, outDir)
		results = append(results, res)
		t.Logf("=== EXP %s: %s ===", cfg.Code, cfg.Label)
		for _, m := range res.Learners {
			if len(m.Detours) > 0 {
				t.Fatalf("Exp %s %s had out-of-scope detours: %v", cfg.Code, m.Alias, m.Detours)
			}
			if !m.ReportReopenZeroDrift || !m.ReportNextMatchesPrimary || !m.ReportNoInflatedClaims {
				t.Fatalf("Exp %s %s report fidelity failure: drift=%v next=%v inflated=%v",
					cfg.Code, m.Alias, m.ReportReopenZeroDrift, m.ReportNextMatchesPrimary, m.ReportNoInflatedClaims)
			}
			t.Logf("  %s | diag=%d xp=%d lessons=%d quizzes=%d reviews=%d ind=%d (firstD=%d@#%d) repeatAfter100%%=%d (%v) knownItems=%d weakInst=%v weakMiss=%v freshIndAfterInst=%d mastered=%d unsup=%d",
				m.Alias, m.DiagProbes, m.EarnedXP, m.LessonsCompleted, m.QuizzesCompleted, m.ReviewsCompleted,
				m.IndependentChecks, m.FirstIndDay, m.FirstIndItem, m.RepeatedAfterPerfect, m.RepeatedConcepts,
				m.KnownMaterialItems, m.WeaknessesInstructed, m.WeaknessesUnreached,
				m.FreshIndAfterInstruction, m.MasteredConceptsCount, m.UnsupportedCount)
			if len(m.UnsupportedPrompts) > 0 {
				limit := len(m.UnsupportedPrompts)
				if limit > 3 {
					limit = 3
				}
				t.Logf("    sample unsupported: %q", m.UnsupportedPrompts[:limit])
			}
		}
	}

	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		b, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(filepath.Join(outDir, "vc_2x2_matrix.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
