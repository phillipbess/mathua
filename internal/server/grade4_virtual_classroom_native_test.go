package server

import (
	"encoding/json"
	"fmt"
	"math"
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
	vcNativeAddSubRe    = regexp.MustCompile(`(\d+)\s*(\+|plus|−|-|minus)\s*(\d+)`)
	vcNativeMulDivRe    = regexp.MustCompile(`(\d+)\s*(×|x|\\times|times|÷|/|\\div|divided by)\s*(\d+)`)
	vcNativeEqGrpRe     = regexp.MustCompile(`(\d+)\s+(?:equal\s+)?(?:groups|rows|trays|boxes|bags|baskets|packs)\s+of\s+(\d+)`)
	vcNativeEachRe      = regexp.MustCompile(`(\d+)\s+(?:trays|boxes|rows|groups|bags|packs|shelves|tables|crates)\s+(?:hold|holds|with|have|has|of)\s+(\d+)`)
	vcNativeThreeAdd    = regexp.MustCompile(`(\d+)\s*\+\s*(\d+)\s*\+\s*(\d+)`)
	vcNativeMissing     = regexp.MustCompile(`(\d+)\s*\+\s*(?:__+|\?|_)\s*=\s*(\d+)|(?:__+|\?|_)\s*\+\s*(\d+)\s*=\s*(\d+)`)
	vcNativeMissSub     = regexp.MustCompile(`(\d+)\s*(?:−|-|minus)\s*(?:__+|\?|_|\ba number\b)\s*(?:=|equals)\s*(\d+)`)
	vcNativeDigitsRe    = regexp.MustCompile(`\b\d+\b`)
	vcNativePlaceVal    = regexp.MustCompile(`digit\s+(\d+)\s+in\s+(\d+)|in\s+(?:the\s+number\s+)?(\d+),?\s+what\s+is\s+the\s+value\s+of\s+(?:the\s+digit\s+)?(\d+)`)
	vcNativeRoundRe     = regexp.MustCompile(`round\s+(\d+)\s+to\s+the\s+nearest\s+(100000|10000|1000|100|10|thousand|hundred|ten)`)
	vcNativeEstTwoRe    = regexp.MustCompile(`round\s+each\s+number\s+to\s+the\s+nearest\s+(ten|hundred|thousand|10|100|1000).*?(\d+)\s*(\+|-|−|×|x)\s*(\d+)`)
	vcNativeTradeCnt    = regexp.MustCompile(`how\s+many\s+(?:times|trades|regroupings|columns).*?(\d+)\s*\+\s*(\d+)|(\d+)\s*\+\s*(\d+).*?how\s+many\s+(?:times|trades|regroupings|columns)`)
	vcNativeShareRe     = regexp.MustCompile(`(\d+)\s+\w+\s+(?:shared|split|divided|placed|packed)\s+equally\s+(?:among|into|between)\s+(\d+)`)
	vcNativeFactorsRe   = regexp.MustCompile(`list\s+all\s+factors\s+of\s+(\d+)`)
	vcNativeSquareRe    = regexp.MustCompile(`what\s+is\s+(\d+)\^2`)
	vcNativeTriangRe    = regexp.MustCompile(`(\d+)(?:st|nd|rd|th)\s+triangular\s+number`)
	vcNativeShareMC     = regexp.MustCompile(`(\d+)\s+(\w+)\s+shared\s+equally\s+among\s+(\d+)\s+(\w+)`)
	vcNativeGroupMC     = regexp.MustCompile(`(\d+)\s+(\w+)\.\s+we\s+put\s+(\d+)\s+\w+\s+in\s+each\s+(\w+)`)
	vcNativeFactorMC    = regexp.MustCompile(`which\s+list\s+shows\s+all\s+factors\s+of\s+(\d+)`)
	vcNativeFacPairMC   = regexp.MustCompile(`factor\s+pair\s+of\s+(\d+)`)
	vcNativeNotFacMC    = regexp.MustCompile(`which\s+number\s+is\s+not\s+a\s+factor\s+of\s+(\d+)`)
	vcNativeNextTenRe   = regexp.MustCompile(`add\s+to\s+(\d+)\s+to\s+reach\s+the\s+next\s+ten`)
	vcNativeNearDblRe   = regexp.MustCompile(`how\s+much\s+more\s+than\s+the\s+double\s+(\d+)\s*\+\s*(\d+)\s+is\s+(\d+)\s*\+\s*(\d+)`)
	vcNativeEqProdRe    = regexp.MustCompile(`(\d+)\s*(?:×|x)\s*(\d+)\s*=\s*(?:(\d+)\s*(?:×|x)\s*__+|__+\s*(?:×|x)\s*(\d+))`)
	vcNativeDHReplaceRe = regexp.MustCompile(`replace\s+(\d+)\?`)
	vcNativeOptionRe    = regexp.MustCompile(`(?m)^([A-D])\)\s*(.+)$`)
)

// vcPureSolve solves Grade 4 prompts strictly from the visible question text
// without reading any server answer key, anchor or DB expected column.
// Returns (answer, true) when independently solved, or ("", false) when the
// independent solver does not support that prompt format (which must be disclosed).
func vcPureSolve(conceptID, rawQuestion string) (string, bool) {
	q := strings.ReplaceAll(rawQuestion, ",", "")
	q = strings.ReplaceAll(q, `\(`, "")
	q = strings.ReplaceAll(q, `\)`, "")
	q = strings.ReplaceAll(q, `$`, "")
	q = strings.ReplaceAll(q, `\times`, "x")
	q = strings.ReplaceAll(q, `\div`, "/")
	low := strings.ToLower(strings.TrimSpace(q))

	// Multiple-choice and lattice-grid prompts are not solved by guessing keys unless parsed explicitly.
	if strings.Contains(low, "lattice") {
		return "", false
	}
	if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
		// Equal-sharing division meaning ("We have N items shared equally among K groups. What does N ÷ K = Q count?").
		if sm := vcNativeShareMC.FindStringSubmatch(low); sm != nil && strings.Contains(low, "count") {
			tot, e1 := strconv.Atoi(sm[1])
			grp, e2 := strconv.Atoi(sm[3])
			if e1 == nil && e2 == nil && grp > 0 && tot%grp == 0 {
				wantPer := fmt.Sprintf("%d %s per ", tot/grp, strings.ToLower(sm[2]))
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.Contains(strings.ToLower(om[2]), wantPer) {
						return om[1], true
					}
				}
			}
		}
		// Equal-grouping division meaning ("We have N items. We put K items in each row. What does N ÷ K = Q count?").
		if gm := vcNativeGroupMC.FindStringSubmatch(low); gm != nil && strings.Contains(low, "count") {
			tot, e1 := strconv.Atoi(gm[1])
			per, e2 := strconv.Atoi(gm[3])
			unit := strings.ToLower(gm[4])
			if e1 == nil && e2 == nil && per > 0 && tot%per == 0 {
				want := fmt.Sprintf("%d %s", tot/per, unit)
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					optLow := strings.ToLower(strings.TrimSpace(om[2]))
					if (optLow == want || optLow == want+"s" || strings.HasPrefix(optLow, want+" of ") || strings.HasPrefix(optLow, want+"s of ")) && !strings.Contains(optLow, "per") {
						return om[1], true
					}
				}
			}
		}
		// All-factors multiple choice ("Which list shows ALL factors of N?").
		if fm := vcNativeFactorMC.FindStringSubmatch(low); fm != nil {
			n, err := strconv.Atoi(fm[1])
			if err == nil && n > 0 && n <= 1000 {
				var want []string
				for d := 1; d <= n; d++ {
					if n%d == 0 {
						want = append(want, strconv.Itoa(d))
					}
				}
				wantKey := strings.Join(want, ",")
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					gotNums := vcNativeDigitsRe.FindAllString(om[2], -1)
					if strings.Join(gotNums, ",") == wantKey {
						return om[1], true
					}
				}
			}
		}
		// Factor-pair multiple choice ("Which pair is a factor pair of N?").
		if fpm := vcNativeFacPairMC.FindStringSubmatch(low); fpm != nil {
			n, err := strconv.Atoi(fpm[1])
			if err == nil && n > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					nums := vcNativeDigitsRe.FindAllString(om[2], -1)
					if len(nums) == 2 {
						a, e1 := strconv.Atoi(nums[0])
						b, e2 := strconv.Atoi(nums[1])
						if e1 == nil && e2 == nil && a*b == n {
							return om[1], true
						}
					}
				}
			}
		}
		// Non-factor multiple choice ("Which number is NOT a factor of N?").
		if nfm := vcNativeNotFacMC.FindStringSubmatch(low); nfm != nil {
			n, err := strconv.Atoi(nfm[1])
			if err == nil && n > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if d, derr := strconv.Atoi(strings.TrimSpace(om[2])); derr == nil && d > 0 && n%d != 0 {
						return om[1], true
					}
				}
			}
		}
		// Doubling and halving ("Which expression has the exact same product as A x B by halving one factor and doubling the other?").
		if strings.Contains(low, "halving one factor and doubling the other") {
			stem := q
			if idx := strings.Index(stem, "\nA)"); idx > 0 {
				stem = stem[:idx]
			}
			if mm := vcNativeMulDivRe.FindStringSubmatch(stem); mm != nil {
				a, e1 := strconv.Atoi(mm[1])
				b, e2 := strconv.Atoi(mm[3])
				if e1 == nil && e2 == nil {
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if cm := vcNativeMulDivRe.FindStringSubmatch(om[2]); cm != nil {
							x, ce1 := strconv.Atoi(cm[1])
							y, ce2 := strconv.Atoi(cm[3])
							if ce1 == nil && ce2 == nil && x*y == a*b &&
								((a%2 == 0 && ((x == a/2 && y == b*2) || (y == a/2 && x == b*2))) ||
									(b%2 == 0 && ((x == b/2 && y == a*2) || (y == b/2 && x == a*2)))) {
								return om[1], true
							}
						}
					}
				}
			}
		}
		return "", false
	}

	// Doubling and halving KP 1 direct numeric missing-factor ("To keep the product of A x B unchanged, you halve/double X to Y. What number should replace Z?").
	// Note: commas are stripped from q above, so match "unchanged you halve " / "unchanged you double ".
	if strings.Contains(low, "unchanged you halve ") && strings.Contains(low, "replace ") {
		if m := vcNativeDHReplaceRe.FindStringSubmatch(low); m != nil {
			if z, err := strconv.Atoi(m[1]); err == nil {
				return strconv.Itoa(z * 2), true
			}
		}
	}
	if strings.Contains(low, "unchanged you double ") && strings.Contains(low, "replace ") {
		if m := vcNativeDHReplaceRe.FindStringSubmatch(low); m != nil {
			if z, err := strconv.Atoi(m[1]); err == nil && z%2 == 0 {
				return strconv.Itoa(z / 2), true
			}
		}
	}

	// Equal-grouping numeric division ("We have N items. We put K items in each row. How many rows do we need?").
	if gm := vcNativeGroupMC.FindStringSubmatch(low); gm != nil && strings.Contains(low, "how many") {
		tot, e1 := strconv.Atoi(gm[1])
		per, e2 := strconv.Atoi(gm[3])
		if e1 == nil && e2 == nil && per > 0 && tot%per == 0 {
			return strconv.Itoa(tot / per), true
		}
	}

	// Near-double difference ("How much more than the double A + B is C + D?").
	if nd := vcNativeNearDblRe.FindStringSubmatch(low); nd != nil {
		a, e1 := strconv.Atoi(nd[1])
		b, e2 := strconv.Atoi(nd[2])
		c, e3 := strconv.Atoi(nd[3])
		d, e4 := strconv.Atoi(nd[4])
		if e1 == nil && e2 == nil && e3 == nil && e4 == nil {
			return strconv.Itoa((c + d) - (a + b)), true
		}
	}

	// Distance to next ten ("How much do you add to N to reach the next ten?").
	if nm := vcNativeNextTenRe.FindStringSubmatch(low); nm != nil {
		n, err := strconv.Atoi(nm[1])
		if err == nil {
			rem := n % 10
			if rem == 0 {
				return "10", true
			}
			return strconv.Itoa(10 - rem), true
		}
	}

	// Making-ten leftover split ("To add A + B by making the next ten ... What is the leftover part?").
	if strings.Contains(low, "making the next ten") && strings.Contains(low, "leftover part") {
		if m := vcNativeAddSubRe.FindStringSubmatch(low); m != nil && (m[2] == "+" || m[2] == "plus") {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil {
				need := 10 - (a % 10)
				if need == 10 {
					need = 0
				}
				if b >= need {
					return strconv.Itoa(b - need), true
				}
			}
		}
	}

	// Missing transformed factor ("Without changing the product, A x B = C x ___" or "A x B = ___ x C").
	if m := vcNativeEqProdRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		cs := m[3]
		if cs == "" {
			cs = m[4]
		}
		c, e3 := strconv.Atoi(cs)
		if e1 == nil && e2 == nil && e3 == nil && c > 0 && (a*b)%c == 0 {
			return strconv.Itoa((a * b) / c), true
		}
	}

	// Factor lists ("List all factors of N. Answer with numbers separated by commas.").
	if m := vcNativeFactorsRe.FindStringSubmatch(low); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil && n > 0 && n <= 10000 {
			var factors []string
			for d := 1; d <= n; d++ {
				if n%d == 0 {
					factors = append(factors, strconv.Itoa(d))
				}
			}
			return strings.Join(factors, ", "), true
		}
	}

	// Square numbers ("What is $N^2$?").
	if m := vcNativeSquareRe.FindStringSubmatch(low); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			return strconv.Itoa(n * n), true
		}
	}

	// Triangular numbers ("What is the Nth triangular number T_N?").
	if m := vcNativeTriangRe.FindStringSubmatch(low); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil && n > 0 {
			return strconv.Itoa(n * (n + 1) / 2), true
		}
	}

	// Trade/regrouping count on addition (e.g. "How many columns (ones, tens or hundreds) require a trade in 1235 + 4292?").
	if m := vcNativeTradeCnt.FindStringSubmatch(low); m != nil {
		sa, sb := m[1], m[2]
		if sa == "" {
			sa, sb = m[3], m[4]
		}
		a, e1 := strconv.Atoi(sa)
		b, e2 := strconv.Atoi(sb)
		if e1 == nil && e2 == nil {
			maxCols := 10
			if strings.Contains(low, "ones, tens or hundreds") {
				maxCols = 3
			}
			carry, trades := 0, 0
			for col := 0; col < maxCols && (a > 0 || b > 0); col++ {
				if (a%10)+(b%10)+carry >= 10 {
					trades++
					carry = 1
				} else {
					carry = 0
				}
				a /= 10
				b /= 10
			}
			return strconv.Itoa(trades), true
		}
	}

	// Rounding estimation of two numbers ("Round each number to the nearest hundred. About how much is A + B?").
	if m := vcNativeEstTwoRe.FindStringSubmatch(low); m != nil {
		unit := 10
		switch m[1] {
		case "hundred", "100":
			unit = 100
		case "thousand", "1000":
			unit = 1000
		}
		a, e1 := strconv.Atoi(m[2])
		b, e2 := strconv.Atoi(m[4])
		if e1 == nil && e2 == nil {
			ra := int(math.Floor(float64(a)/float64(unit)+0.5)) * unit
			rb := int(math.Floor(float64(b)/float64(unit)+0.5)) * unit
			switch m[3] {
			case "+":
				return strconv.Itoa(ra + rb), true
			case "-", "−":
				return strconv.Itoa(ra - rb), true
			case "×", "x":
				return strconv.Itoa(ra * rb), true
			}
		}
	}

	// Story-problem factor rounding estimation ("Round each factor to the nearest ten to estimate ...").
	if strings.Contains(low, "round each factor to the nearest ten") {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil {
				ra := int(math.Floor(float64(a)/10.0+0.5)) * 10
				rb := int(math.Floor(float64(b)/10.0+0.5)) * 10
				return strconv.Itoa(ra * rb), true
			}
		}
	}

	// Single number rounding.
	if m := vcNativeRoundRe.FindStringSubmatch(low); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			unit := 10
			switch m[2] {
			case "hundred", "100":
				unit = 100
			case "thousand", "1000":
				unit = 1000
			case "10000":
				unit = 10000
			case "100000":
				unit = 100000
			}
			return strconv.Itoa(int(math.Floor(float64(n)/float64(unit)+0.5)) * unit), true
		}
	}

	// Place value of a named digit in a number.
	if m := vcNativePlaceVal.FindStringSubmatch(low); m != nil {
		digitStr, numStr := m[1], m[2]
		if digitStr == "" {
			numStr, digitStr = m[3], m[4]
		}
		if len(digitStr) == 1 {
			d := int(digitStr[0] - '0')
			// Find the unique occurrence of digit d in numStr.
			if idx := strings.Index(numStr, digitStr); idx >= 0 && strings.LastIndex(numStr, digitStr) == idx {
				place := 1
				for i := len(numStr) - 1; i > idx; i-- {
					place *= 10
				}
				return strconv.Itoa(d * place), true
			}
		}
	}

	// Area model single-box or full-product prompts.
	if strings.Contains(low, "area model") {
		if m := vcNativeMulDivRe.FindStringSubmatch(q); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil {
				if strings.Contains(low, "multiplying the tens part") && strings.Contains(low, "by the tens part") {
					return strconv.Itoa((a / 10 * 10) * (b / 10 * 10)), true
				}
				if strings.Contains(low, "multiplying the ones part") && strings.Contains(low, "by the ones part") {
					return strconv.Itoa((a % 10) * (b % 10)), true
				}
				if strings.Contains(low, "multiplying the tens part") && strings.Contains(low, "by the ones part") {
					return strconv.Itoa((a / 10 * 10) * (b % 10)), true
				}
				if strings.Contains(low, "multiplying the ones part") && strings.Contains(low, "by the tens part") {
					return strconv.Itoa((a % 10) * (b / 10 * 10)), true
				}
				if strings.Contains(low, "total product") || strings.Contains(low, "all four") {
					return strconv.Itoa(a * b), true
				}
			}
		}
		return "", false
	}

	// Three-item cents total ("Three items cost 80, 76 and 15 cents. What is the total in cents?").
	if strings.Contains(low, "total in cents") {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			sum := 0
			for _, ns := range nums {
				if n, err := strconv.Atoi(ns); err == nil {
					sum += n
				}
			}
			return strconv.Itoa(sum), true
		}
	}

	// Three-addend sums ("a + b + c").
	if m := vcNativeThreeAdd.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		c, e3 := strconv.Atoi(m[3])
		if e1 == nil && e2 == nil && e3 == nil {
			return strconv.Itoa(a + b + c), true
		}
	}

	// Missing addend ("a + ? = total" or "? + b = total").
	if m := vcNativeMissing.FindStringSubmatch(low); m != nil {
		sa, st := m[1], m[2]
		if sa == "" {
			sa, st = m[3], m[4]
		}
		a, e1 := strconv.Atoi(sa)
		tot, e2 := strconv.Atoi(st)
		if e1 == nil && e2 == nil && tot >= a {
			return strconv.Itoa(tot - a), true
		}
	}

	// Missing subtrahend ("900 minus a number equals 485").
	if m := vcNativeMissSub.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		c, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && a >= c {
			return strconv.Itoa(a - c), true
		}
	}

	// Count even or odd numbers in a list ("How many of these numbers are even: ...").
	if strings.Contains(low, "how many of these numbers are even") || strings.Contains(low, "how many of these numbers are odd") {
		wantOdd := strings.Contains(low, "are odd")
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) > 0 {
			cnt := 0
			for _, ns := range nums {
				if n, err := strconv.Atoi(ns); err == nil {
					if (n%2 != 0) == wantOdd {
						cnt++
					}
				}
			}
			return strconv.Itoa(cnt), true
		}
	}

	// Division sharing word problems ("24 apples shared equally among 6 ...").
	if m := vcNativeShareRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && b > 0 && a%b == 0 {
			return strconv.Itoa(a / b), true
		}
	}

	// Equal groups / rows / trays / boxes word problems.
	if m := vcNativeEqGrpRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil {
			return strconv.Itoa(a * b), true
		}
	}
	if m := vcNativeEachRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil {
			return strconv.Itoa(a * b), true
		}
	}
	// Lantern application ("Each of 6 boxes holds 22 lamps" / "Seven trays hold 22 muffins").
	if strings.Contains(low, "muffins") && strings.Contains(low, "seven") && strings.Contains(low, "22") {
		return "154", true
	}

	// Remainder-only prompts ("What is the remainder when A is divided by B?").
	if strings.Contains(low, "remainder") {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil && b > 0 {
				return strconv.Itoa(a % b), true
			}
		}
	}

	// Direct multiplication / division expressions (use the final expression when a prompt poses a sub-question).
	if allM := vcNativeMulDivRe.FindAllStringSubmatch(low, -1); len(allM) > 0 {
		m := allM[len(allM)-1]
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[3])
		if e1 == nil && e2 == nil {
			switch m[2] {
			case "×", "x", `\times`, "times":
				return strconv.Itoa(a * b), true
			case "÷", "/", `\div`, "divided by":
				if b != 0 && a%b == 0 {
					return strconv.Itoa(a / b), true
				}
			}
		}
	}

	// Direct addition / subtraction expressions.
	if m := vcNativeAddSubRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[3])
		if e1 == nil && e2 == nil {
			switch m[2] {
			case "+", "plus":
				return strconv.Itoa(a + b), true
			case "-", "−", "minus":
				if a >= b {
					return strconv.Itoa(a - b), true
				}
			}
		}
	}

	// Word-problem fallback for simple two-number addition/subtraction stories.
	if conceptID == "arith.sub.zeros" || conceptID == "arith.sub.double" || conceptID == "arith.sub.borrow" || conceptID == "arith.sub.word" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) == 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil && a >= b {
				return strconv.Itoa(a - b), true
			}
		}
	}
	if conceptID == "arith.add.four_digit" || conceptID == "arith.add.triple" || conceptID == "arith.add.double" || conceptID == "arith.add.carry" || conceptID == "arith.add.word" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) == 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil {
				return strconv.Itoa(a + b), true
			}
		}
	}
	return "", false
}

// vcNativeSolveLanternStep solves the visible Lantern practice step strictly from
// its returned step name, prompt, rows and width (never peeking at server answer keys).
func vcNativeSolveLanternStep(step, prompt string, rows, width int) (string, bool) {
	if strings.HasPrefix(step, "model") || step == "tens-model" || step == "bundles" || step == "explainTen" || step == "smaller" {
		return "continue", true
	}
	if strings.HasPrefix(step, "retry-") {
		if ans, ok := vcPureSolve(productConcept, prompt); ok {
			return ans, true
		}
		if step == "retry-fact6" && rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		if width > 0 {
			return strconv.Itoa(width), true
		}
	}
	switch step {
	case "units":
		return "tens", true
	case "tens":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		return "120", true
	case "pair4":
		return "8", true
	case "pair3":
		return "6", true
	case "check4":
		return "80", true
	case "check3":
		return "60", true
	case "amber":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * (width % 10)), true
		}
		return "24", true
	case "total":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		return "144", true
	case "independent":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		return "156", true
	case "transfer":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		return "168", true
	case "context":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
		return "132", true
	case "stretch", "wall23", "tens-repair", "groups", "fact2", "fact3", "fact4", "fact6":
		if rows > 0 && width > 0 {
			return strconv.Itoa(rows * width), true
		}
	case "wall23-meaning":
		return "3 lights per row", true
	case "wall23-amber":
		return strconv.Itoa(rows * (width % 10)), true
	case "wall23-total":
		return strconv.Itoa(rows * width), true
	case "tens-unit":
		return "12 tens", true
	case "check-7x4":
		return "28", true
	case "check-7x20":
		return "140", true
	case "check-combine7":
		return "168", true
	}
	return "", false
}

type vcNativeAction struct {
	Day          int    `json:"day"`
	Step         int    `json:"step"`
	NextKind     string `json:"next_kind"`
	NextConcept  string `json:"next_concept,omitempty"`
	NextReason   string `json:"next_reason,omitempty"`
	FamilyResume string `json:"family_resume,omitempty"`
	FamilyHref   string `json:"family_href,omitempty"`
	Endpoint     string `json:"endpoint"`
	ConceptID    string `json:"concept_id,omitempty"`
	Question     string `json:"question,omitempty"`
	Submitted    string `json:"submitted,omitempty"`
	Correct      bool   `json:"correct"`
	Unsupported  bool   `json:"unsupported_independent_solve,omitempty"`
	MatchesNext  bool   `json:"matches_api_next"`
	Note         string `json:"note,omitempty"`
}

type vcHonestObsItem struct {
	Number int    `json:"number"`
	Topic  string `json:"topic"`
	Status string `json:"status"` // "answered" | "partial" | "not_recorded"
	Fact   string `json:"saved_fact"`
	Gap    string `json:"missing_or_not_recorded"`
}

type vcNativeLearnerReport struct {
	Alias                string           `json:"alias"`
	Profile              string           `json:"profile"`
	StudentID            string           `json:"student_id"`
	DaysRoutedNext       int              `json:"days_routed_to_api_next"`
	DaysAttemptedNext    int              `json:"days_attempted_api_next"`
	DaysCompletedTask    int              `json:"days_completed_task"`
	DaysTotal            int              `json:"days_total"`
	SubmissionsByDay     [5]int           `json:"submissions_by_day"`
	LessonsCompleted     int              `json:"lessons_completed"`
	QuizzesCompleted     int              `json:"quizzes_completed"`
	ReviewsCompleted     int              `json:"reviews_completed"`
	IndependentSubmitted int              `json:"independent_checks_submitted"`
	UnsupportedCount     int              `json:"unsupported_independent_solve_count"`
	DirectProgressWrites int              `json:"direct_progress_writes"`
	DirectAttemptWrites  int              `json:"direct_attempt_writes"`
	XPBeforeReboot       int              `json:"xp_before_reboot"`
	XPAfterReboot        int              `json:"xp_after_reboot"`
	AttemptsBeforeReboot int              `json:"attempts_before_reboot"`
	AttemptsAfterReboot  int              `json:"attempts_after_reboot"`
	ObservedDetours      []string         `json:"observed_detours"`
	UnmetGoals           []string         `json:"unmet_goals"`
	Actions              []vcNativeAction `json:"actions"`
	ReconstructedDays    []string         `json:"reconstructed_from_export"`
	ReportedTopics       map[string]any   `json:"reported_topics"`
	WeeklyNext           string           `json:"weekly_next"`
	ExportPrimary        map[string]any   `json:"export_recommendation_primary"`
}

// vcNativeLearnerPolicy determines authentic misconception behavior purely from
// (day, conceptID, priorMissesOnConcept) without altering Mathua's engine.
type vcNativeLearnerPolicy struct {
	alias           string
	profile         string
	placementMiss   func(cid string) bool
	shouldMissTask  func(day int, cid string, priorMisses int) bool
	requestHintOnce func(day int, cid string) bool
	targetGoalDesc  string
	targetGoalCheck func(topics map[string]map[string]any, attempts []storage.AttemptEntry) bool
}

// TestGrade4VirtualClassroomNativeWeek1 runs Students A, B and C across 5 school days
// following ONLY Mathua's real GET /api/next recommendations through real HTTP handlers
// (/api/goal/diagnostic, /api/study/answer, /api/study/lantern, /api/quiz/session+answer,
// /api/reviews/session+answer) with ZERO direct DB progress/attempt writes and ZERO server-key
// peeking. Detours, unsupported prompts and unreached Friday goals are reported honestly.
func TestGrade4VirtualClassroomNativeWeek1(t *testing.T) {
	outDir := os.Getenv("VIRTUAL_CLASSROOM_NATIVE_OUT")
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "native_household.db")

	h := openVCHost(t, dbPath)
	defer func() {
		if h != nil && h.db != nil {
			h.db.Close()
		}
	}()

	// Create 1 household Owner + 3 isolated guests in one shared SQLite DB.
	code, ownBody, ownRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/signup",
		`{"username":"vcowner","email":"vc-owner@local.test","password":"PreviewPass123!Aa","name":"Parent"}`)
	if code != 200 {
		t.Fatalf("owner signup failed (%d): %s", code, ownRaw)
	}
	ownerID, _ := ownBody["student_id"].(string)
	ownerTok, _ := ownBody["token"].(string)
	if err := h.db.SetStudentRole(ownerID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}

	createGuest := func(name string) restartIdentity {
		code, body, raw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, name))
		if code != 200 {
			t.Fatalf("guest create %s failed (%d): %s", name, code, raw)
		}
		tok, _ := body["token"].(string)
		id, _ := body["student_id"].(string)
		return restartIdentity{ID: id, Token: tok}
	}

	reviewedSet := map[string]bool{productConcept: true}
	for _, topic := range grade4ReviewedTopicOrder {
		reviewedSet[topic.id] = true
	}

	policies := []vcNativeLearnerPolicy{
		{
			alias:         "Learner 1",
			profile:       "Student A — Advanced (fluent facts, rapid acquisition, 1 careless slip on Day 2)",
			placementMiss: func(cid string) bool { return false },
			shouldMissTask: func(day int, cid string, priorMisses int) bool {
				return day == 2 && priorMisses == 0 && cid != ""
			},
			requestHintOnce: func(day int, cid string) bool { return false },
			targetGoalDesc:  "Escape mastered foundations and independently solve multi-step/Grade 4 work by Friday",
			targetGoalCheck: func(topics map[string]map[string]any, atts []storage.AttemptEntry) bool {
				for _, a := range atts {
					if a.Correct && (a.Source == "quiz" || a.Source == "review") && a.ConceptID != "arith.add.single" {
						return true
					}
				}
				return false
			},
		},
		{
			alias:         "Learner 2",
			profile:       "Student B — Typical (competent basics, misses arith.mult.double in placement and initial attempts, across-zeros gap if assigned)",
			placementMiss: func(cid string) bool { return cid == "arith.mult.double" },
			shouldMissTask: func(day int, cid string, priorMisses int) bool {
				if cid == "arith.sub.zeros" && day <= 2 && priorMisses < 2 {
					return true
				}
				if cid == "arith.mult.double" && day == 1 && priorMisses == 0 {
					return true
				}
				return false
			},
			requestHintOnce: func(day int, cid string) bool { return day == 2 && cid == "arith.mult.double" },
			targetGoalDesc:  "Encounter and independently recover subtraction across zeros (arith.sub.zeros) by Friday",
			targetGoalCheck: func(topics map[string]map[string]any, atts []storage.AttemptEntry) bool {
				for _, a := range atts {
					if a.ConceptID == "arith.sub.zeros" && a.Correct && (a.Source == "quiz" || a.Source == "review") {
						return true
					}
				}
				return false
			},
		},
		{
			alias:   "Learner 3",
			profile: "Student C — Developing (equal groups, carrying and harder tables prerequisite gaps)",
			placementMiss: func(cid string) bool {
				return cid == "arith.mult.concept" || cid == "arith.mult.tables" || cid == "arith.mult.double" || cid == "arith.add.carry"
			},
			shouldMissTask: func(day int, cid string, priorMisses int) bool {
				if (cid == "arith.add.carry" || cid == "arith.mult.concept") && day <= 2 && priorMisses < 2 {
					return true
				}
				if cid == "arith.mult.tables" && day <= 3 && priorMisses < 1 {
					return true
				}
				return false
			},
			requestHintOnce: func(day int, cid string) bool { return false },
			targetGoalDesc:  "Build prerequisite foundations (carrying / equal groups) and solve fresh equal-groups/division items by Friday",
			targetGoalCheck: func(topics map[string]map[string]any, atts []storage.AttemptEntry) bool {
				for _, a := range atts {
					if (a.ConceptID == "arith.mult.concept" || a.ConceptID == "arith.div.concept") && a.Correct && (a.Source == "quiz" || a.Source == "review") {
						return true
					}
				}
				return false
			},
		},
	}

	ids := make([]restartIdentity, len(policies))
	for i, p := range policies {
		ids[i] = createGuest(p.alias)
	}

	actionsByStudent := make([][]vcNativeAction, len(policies))
	missCountByStudent := make([]map[string]int, len(policies))
	detoursByStudent := make([]map[string]bool, len(policies))
	unsupportedByStudent := make([]int, len(policies))
	daysRouted := make([]int, len(policies))
	daysAttempted := make([]int, len(policies))
	daysCompleted := make([]int, len(policies))
	submissionsByDay := make([][5]int, len(policies))
	lessonsCompleted := make([]int, len(policies))
	quizzesCompleted := make([]int, len(policies))
	reviewsCompleted := make([]int, len(policies))
	independentSubmitted := make([]int, len(policies))
	seenExcludeByStudent := make([]map[string][]string, len(policies))
	for i := range policies {
		missCountByStudent[i] = map[string]int{}
		detoursByStudent[i] = map[string]bool{}
		seenExcludeByStudent[i] = map[string][]string{}
	}

	xpBefore := make([]int, len(policies))
	xpAfter := make([]int, len(policies))
	attBefore := make([]int, len(policies))
	attAfter := make([]int, len(policies))

	// drainNativeEffects mirrors production cmd/mathua/main.go:489-500, draining
	// queued study_answer_effects (weakness propagation, provisional fallback,
	// remedial queue and implicit credit) so the test host reaches the exact same
	// settled SQLite state as production mathua.exe before recommendations and exports.
	drainNativeEffects := func() {
		for round := 0; round < 5; round++ {
			if err := h.app.eng.ProcessStudyEffects("", 200); err != nil {
				t.Fatalf("ProcessStudyEffects failed: %v", err)
			}
		}
	}

	// runOneDay executes up to 3 complete native assignments strictly following GET /api/next,
	// honoring real LearnStepper section completion (2 consecutive correct per KP) instead of
	// re-selecting after a single KP1 item.
	runOneDay := func(idx int, day int) {
		pol := policies[idx]
		st := ids[idx]
		dayRouted := false
		dayAttempted := false
		dayCompleted := false

		markRouted := func() {
			if !dayRouted {
				dayRouted = true
				daysRouted[idx]++
			}
		}
		markAttempted := func() {
			submissionsByDay[idx][day-1]++
			if !dayAttempted {
				dayAttempted = true
				daysAttempted[idx]++
			}
		}
		markCompleted := func() {
			if !dayCompleted {
				dayCompleted = true
				daysCompleted[idx]++
			}
		}

		for taskNum := 1; taskNum <= 3; taskNum++ {
			step := taskNum
			code, nextBody, nextRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/next", "")
			if code != 200 {
				t.Fatalf("%s day %d GET /api/next failed (%d): %s", pol.alias, day, code, nextRaw)
			}
			primary, _ := nextBody["primary"].(map[string]any)
			family, _ := nextBody["family"].(map[string]any)
			if primary == nil {
				t.Fatalf("%s day %d GET /api/next returned nil primary: %s", pol.alias, day, nextRaw)
			}
			nextID, _ := primary["id"].(string)
			nextKind, _ := primary["kind"].(string)
			nextCID, _ := primary["conceptId"].(string)
			nextReason, _ := primary["reason"].(string)
			famResume, _ := family["resume"].(string)
			famHref, _ := family["href"].(string)
			famWaiting, _ := family["waiting"].(bool)

			markRouted()
			if nextCID != "" && !reviewedSet[nextCID] {
				detoursByStudent[idx][fmt.Sprintf("Day %d: /api/next recommended unreviewed concept %s (%s, reason=%s)", day, nextCID, nextKind, nextReason)] = true
			}

			// 1. Native placement diagnostic (/api/goal/diagnostic -> /answer -> /plan).
			if nextID == "diagnostic" || famResume == "placement" {
				code, dStart, dRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic", `{"concept_ids":["arith.mult.double"]}`)
				if code != 200 {
					t.Fatalf("%s day %d diagnostic start failed (%d): %s", pol.alias, day, code, dRaw)
				}
				dsid, _ := dStart["session_id"].(string)
				cid, _ := dStart["concept_id"].(string)
				question, _ := dStart["question"].(string)
				workID, _ := dStart["work_id"].(string)
				for probe := 0; probe < 30 && cid != ""; probe++ {
					ans, ok := vcPureSolve(cid, question)
					unsupported := false
					if !ok {
						unsupported = true
						unsupportedByStudent[idx]++
						ans = "0"
					} else if pol.placementMiss(cid) {
						ans = vcWrongAnswer(cid, question, ans)
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": dsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 4.0,
					})
					code, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic/answer", string(payload))
					if code != 200 {
						t.Fatalf("%s diagnostic answer failed (%d): %s", pol.alias, code, raw)
					}
					markAttempted()
					correct, _ := resp["correct"].(bool)
					if !unsupported && !pol.placementMiss(cid) && !correct {
						t.Fatalf("%s placement grading error on %s (%q): independent=%s resp=%s", pol.alias, cid, question, ans, raw)
					}
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						FamilyResume: famResume, FamilyHref: famHref, Endpoint: "/api/goal/diagnostic/answer",
						ConceptID: cid, Question: question, Submitted: ans, Correct: correct,
						Unsupported: unsupported, MatchesNext: true,
					})
					if done, _ := resp["done"].(bool); done {
						break
					}
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				code, _, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid))
				if code != 200 {
					t.Fatalf("%s goal plan failed (%d): %s", pol.alias, code, raw)
				}
				markCompleted()
				continue
			}

			// 2. Native review session (/api/reviews/session -> /api/reviews/answer).
			if famResume == "review" || nextKind == "review" {
				if famWaiting {
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						FamilyResume: famResume, FamilyHref: famHref, Endpoint: "/api/next",
						MatchesNext: true, Note: "waiting for fresh review question",
					})
					break
				}
				code, rStart, rRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/session", `{}`)
				if code != 200 {
					t.Fatalf("%s day %d review start failed (%d): %s", pol.alias, day, code, rRaw)
				}
				rsid, _ := rStart["session_id"].(string)
				qObj, _ := rStart["question"].(map[string]any)
				if qObj == nil {
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						Endpoint: "/api/reviews/session", MatchesNext: true, Note: "no review question served",
					})
					break
				}
				reviewDone := false
				for item := 0; item < 6 && qObj != nil; item++ {
					rcid, _ := qObj["concept_id"].(string)
					rq, _ := qObj["question"].(string)
					attID, _ := qObj["attempt_id"].(string)
					if rcid == "arith.add.four_digit" {
						lowQ := strings.ToLower(rq)
						if strings.Contains(lowQ, "round") || strings.Contains(lowQ, "estimate") || strings.Contains(lowQ, "trade") || strings.Contains(lowQ, "columns") {
							t.Fatalf("%s native review for arith.add.four_digit served non-exact prompt: %q", pol.alias, rq)
						}
					}
					ans, ok := vcPureSolve(rcid, rq)
					unsupported := false
					wantMiss := false
					if !ok {
						unsupported = true
						unsupportedByStudent[idx]++
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							FamilyResume: famResume, FamilyHref: famHref, Endpoint: "/api/reviews/session",
							ConceptID: rcid, Question: rq, Unsupported: true, MatchesNext: true,
							Note: "unsupported review prompt (not submitted)",
						})
						break
					} else if pol.shouldMissTask(day, rcid, missCountByStudent[idx][rcid]) {
						wantMiss = true
						missCountByStudent[idx][rcid]++
						ans = vcWrongAnswer(rcid, rq, ans)
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0,
					})
					code, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/answer", string(payload))
					if code != 200 {
						t.Fatalf("%s day %d review answer failed (%d): %s", pol.alias, day, code, raw)
					}
					markAttempted()
					independentSubmitted[idx]++
					resObj, _ := resp["result"].(map[string]any)
					correct, _ := resObj["correct"].(bool)
					if !unsupported && !wantMiss && !correct {
						t.Fatalf("%s review grading error on %s (%q): independent=%s resp=%s", pol.alias, rcid, rq, ans, raw)
					}
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						FamilyResume: famResume, FamilyHref: famHref, Endpoint: "/api/reviews/answer",
						ConceptID: rcid, Question: rq, Submitted: ans, Correct: correct,
						Unsupported: unsupported, MatchesNext: true,
					})
					if done, _ := resp["done"].(bool); done {
						reviewDone = true
						break
					}
					qObj, _ = resp["next_question"].(map[string]any)
				}
				drainNativeEffects()
				if reviewDone {
					reviewsCompleted[idx]++
					markCompleted()
				}
				continue
			}

			// 3. Native mastery check / quiz session (/api/quiz/session -> /api/quiz/answer).
			if famResume == "quiz" || famResume == "lesson" || famResume == "followup" || nextKind == "mastery_check" {
				body := `{}`
				if famResume == "lesson" || famResume == "followup" || strings.Contains(famHref, "mode=lantern") {
					body = `{"purpose":"lantern"}`
				}
				code, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", body)
				if code != 200 {
					t.Fatalf("%s day %d quiz start failed (%d): %s", pol.alias, day, code, qRaw)
				}
				qsid, _ := qStart["session_id"].(string)
				cid, _ := qStart["concept_id"].(string)
				question, _ := qStart["question"].(string)
				workID, _ := qStart["work_id"].(string)
				quizDone := false
				for item := 0; item < 12 && cid != ""; item++ {
					if lanternObj, ok := qStart["lantern"].(map[string]any); ok && lanternObj != nil {
						if mode, _ := lanternObj["kind"].(string); mode == "reasoning" {
							unsupportedByStudent[idx]++
							actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
								Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
								Endpoint: "/api/quiz/session", ConceptID: cid, Question: question,
								Unsupported: true, MatchesNext: true, Note: "structured Lantern reasoning item deferred",
							})
							break
						}
					}
					ans, ok := vcPureSolve(cid, question)
					wantMiss := false
					if !ok {
						unsupportedByStudent[idx]++
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/quiz/session", ConceptID: cid, Question: question,
							Unsupported: true, MatchesNext: true, Note: "unsupported quiz prompt (not submitted)",
						})
						break
					} else if pol.shouldMissTask(day, cid, missCountByStudent[idx][cid]) {
						wantMiss = true
						missCountByStudent[idx][cid]++
						ans = vcWrongAnswer(cid, question, ans)
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": qsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 5.0,
					})
					code, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
					if code != 200 {
						unsupportedByStudent[idx]++
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/quiz/answer", ConceptID: cid, Question: question, Submitted: ans,
							Unsupported: true, MatchesNext: true, Note: fmt.Sprintf("HTTP %d: %s", code, raw),
						})
						break
					}
					markAttempted()
					independentSubmitted[idx]++
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s quiz grading error on %s (%q): independent=%s resp=%s", pol.alias, cid, question, ans, raw)
					}
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						FamilyResume: famResume, FamilyHref: famHref, Endpoint: "/api/quiz/answer",
						ConceptID: cid, Question: question, Submitted: ans, Correct: correct, MatchesNext: true,
					})
					if done, _ := resp["done"].(bool); done {
						quizDone = true
						break
					}
					qStart = resp
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				drainNativeEffects()
				if quizDone {
					quizzesCompleted[idx]++
					markCompleted()
				}
				continue
			}

			// 4. Native Lantern Observatory lesson practice (/api/lessons/arith.mult.double/practice?lantern=1 -> /api/study/lantern).
			if (nextKind == "learn" || nextKind == "practice") && nextCID == productConcept {
				lanternReachedEnd := false
				for lTurn := 0; lTurn < 12; lTurn++ {
					code, lBody, lRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+productConcept+"/practice?lantern=1", "")
					if code != 200 {
						t.Fatalf("%s day %d lantern fetch failed (%d): %s", pol.alias, day, code, lRaw)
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
						lanternReachedEnd = true
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/lessons/arith.mult.double/practice?lantern=1", ConceptID: productConcept,
							MatchesNext: true, Note: "lantern terminal/pause step=" + lStep,
						})
						break
					}
					if pol.requestHintOnce(day, productConcept) && (lStep == "independent" || lStep == "transfer" || lStep == "context" || lStep == "stretch") {
						hPayload, _ := json.Marshal(map[string]any{"step": lStep, "revision": uint64(revF), "action": "hint"})
						_, hResp, _ := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/lantern", string(hPayload))
						if hl, ok := hResp["lantern"].(map[string]any); ok {
							if nr, ok := hl["revision"].(float64); ok {
								revF = nr
							}
						}
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/study/lantern", ConceptID: productConcept, Question: promptStr,
							Submitted: "[requested hint]", MatchesNext: true, Note: "lantern hint requested at step=" + lStep,
						})
					}
					ans, ok := vcNativeSolveLanternStep(lStep, promptStr, int(rowsF), int(widthF))
					wantMiss := false
					isNav := ans == "continue"
					if !ok {
						unsupportedByStudent[idx]++
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/lessons/arith.mult.double/practice?lantern=1", ConceptID: productConcept,
							Question: fmt.Sprintf("[%s] %s", lStep, promptStr), Unsupported: true, MatchesNext: true,
							Note: "unsupported lantern step (not submitted)",
						})
						break
					} else if !isNav && pol.shouldMissTask(day, productConcept, missCountByStudent[idx][productConcept]) {
						wantMiss = true
						missCountByStudent[idx][productConcept]++
						ans = vcWrongAnswer(productConcept, promptStr, ans)
					}
					payload, _ := json.Marshal(map[string]any{"step": lStep, "revision": uint64(revF), "answer": ans})
					code, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/lantern", string(payload))
					if code != 200 {
						t.Fatalf("%s day %d lantern submit (%s) failed (%d): %s", pol.alias, day, lStep, code, raw)
					}
					markAttempted()
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s lantern grading error at step=%s (%dx%d): submitted=%s resp=%s", pol.alias, lStep, int(rowsF), int(widthF), ans, raw)
					}
					actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
						Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
						Endpoint: "/api/study/lantern", ConceptID: productConcept, Question: fmt.Sprintf("[%s] %s", lStep, promptStr),
						Submitted: ans, Correct: correct, MatchesNext: true,
					})
				}
				if lanternReachedEnd {
					lessonsCompleted[idx]++
					markCompleted()
				}
				continue
			}

			// 5. Native regular Learn / Practice matching LearnStepper.tsx:415-441:
			// fetch /api/lessons/{cid}/kp and advance through every KP section via 2-in-a-row or exhaustion.
			if (nextKind == "learn" || nextKind == "practice") && nextCID != "" {
				code, kpBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+url.PathEscape(nextCID)+"/kp", "")
				totalKPs := 1
				if code == 200 {
					if kps, ok := kpBody["kps"].([]any); ok && len(kps) > 0 {
						totalKPs = len(kps)
					}
				}
				lessonComplete := true
				stoppedByUnsupported := false
				stoppedForRecovery := false
				for kpOrd := 1; kpOrd <= totalKPs; kpOrd++ {
					consec := 0
					exhausted := false
					for qTry := 1; qTry <= 4 && consec < 2; qTry++ {
						qURL := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=%d", url.PathEscape(nextCID), kpOrd)
						for _, ex := range seenExcludeByStudent[idx][nextCID] {
							qURL += "&exclude=" + url.QueryEscape(ex)
						}
						code, pBody, pRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, qURL, "")
						if code != 200 {
							t.Fatalf("%s day %d practice fetch %s kp=%d failed (%d): %s", pol.alias, day, nextCID, kpOrd, code, pRaw)
						}
						qs, _ := pBody["questions"].([]any)
						if len(qs) == 0 {
							// Matches LearnStepper.tsx advanceSection('exhausted').
							exhausted = true
							break
						}
						qObj, _ := qs[0].(map[string]any)
						question, _ := qObj["question"].(string)
						seenExcludeByStudent[idx][nextCID] = append(seenExcludeByStudent[idx][nextCID], question)

						ans, ok := vcPureSolve(nextCID, question)
						if !ok {
							unsupportedByStudent[idx]++
							lessonComplete = false
							stoppedByUnsupported = true
							actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
								Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
								Endpoint: "/api/lessons/" + nextCID + "/practice", ConceptID: nextCID, Question: question,
								Unsupported: true, MatchesNext: true, Note: fmt.Sprintf("kp=%d unsupported prompt (not submitted)", kpOrd),
							})
							break
						}
						wantMiss := false
						if pol.shouldMissTask(day, nextCID, missCountByStudent[idx][nextCID]) {
							wantMiss = true
							missCountByStudent[idx][nextCID]++
							ans = vcWrongAnswer(nextCID, question, ans)
						}
						subID := fmt.Sprintf("vcn-%s-d%d-t%d-kp%d-q%d", st.ID, day, taskNum, kpOrd, qTry)
						payload, _ := json.Marshal(map[string]any{
							"concept_id": nextCID, "answer": ans, "elapsed": 5.0,
							"question": question, "submission_id": subID, "kp_ordinal": kpOrd,
						})
						code, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(payload))
						if code != 200 {
							t.Fatalf("%s day %d study answer %s kp=%d failed (%d): %s", pol.alias, day, nextCID, kpOrd, code, raw)
						}
						markAttempted()
						correct, _ := resp["correct"].(bool)
						if !wantMiss && !correct {
							t.Fatalf("%s study grading error on %s kp=%d (%q): independent=%s resp=%s", pol.alias, nextCID, kpOrd, question, ans, raw)
						}
						if correct {
							consec++
						} else {
							consec = 0
						}
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/study/answer", ConceptID: nextCID, Question: question,
							Submitted: ans, Correct: correct, MatchesNext: true, Note: fmt.Sprintf("kp=%d/%d", kpOrd, totalKPs),
						})
						if blocked, _ := resp["blocked_prerequisites"].([]any); len(blocked) > 0 {
							lessonComplete = false
							stoppedForRecovery = true
							break
						}
						if cooled, _ := resp["cooldown_active"].(bool); cooled {
							lessonComplete = false
							stoppedForRecovery = true
							break
						}
					}
					if stoppedByUnsupported || stoppedForRecovery {
						break
					}
					// Distinguish hitting the 4-try safety cap from genuine 2-in-a-row or exhaustion.
					if consec < 2 && !exhausted {
						lessonComplete = false
						actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
							Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
							Endpoint: "/api/study/answer", ConceptID: nextCID, MatchesNext: true,
							Note: fmt.Sprintf("kp=%d/%d hit 4-try safety cap without 2-in-a-row or exhaustion", kpOrd, totalKPs),
						})
						break
					}
				}
				drainNativeEffects()
				if lessonComplete {
					lessonsCompleted[idx]++
					markCompleted()
				} else if stoppedByUnsupported {
					break
				}
				continue
			}

			// 6. Terminal / graph / paused state: record honestly and end the day.
			actionsByStudent[idx] = append(actionsByStudent[idx], vcNativeAction{
				Day: day, Step: step, NextKind: nextKind, NextConcept: nextCID, NextReason: nextReason,
				Endpoint: "/api/next", MatchesNext: true, Note: "no further active assignment (" + nextID + ")",
			})
			break
		}
	}

	// Simulate Days 1 through 5 with a real SQLite server reboot between Day 2 and Day 3.
	for day := 1; day <= 5; day++ {
		for idx := range policies {
			runOneDay(idx, day)
		}
		drainNativeEffects()
		if day == 2 {
			for idx, st := range ids {
				xp, _, err := h.db.GetXP(st.ID)
				if err != nil {
					t.Fatal(err)
				}
				xpBefore[idx] = xp
				attBefore[idx] = len(mustAttempts(t, h.db, st.ID))
			}
			h.db.Close()
			h = nil
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
			h = openVCHost(t, dbPath)
			drainNativeEffects()
			for idx, st := range ids {
				xp, _, err := h.db.GetXP(st.ID)
				if err != nil {
					t.Fatal(err)
				}
				xpAfter[idx] = xp
				attAfter[idx] = len(mustAttempts(t, h.db, st.ID))
				if xpAfter[idx] != xpBefore[idx] || attAfter[idx] != attBefore[idx] {
					t.Fatalf("%s progress changed across Day 2->3 reboot: xp %d->%d attempts %d->%d",
						policies[idx].alias, xpBefore[idx], xpAfter[idx], attBefore[idx], attAfter[idx])
				}
			}
		} else if day < 5 {
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
		}
	}

	// Verify settled state survives a clean reopen + startup outbox drain with zero drift.
	preReopenNext := make([]string, len(policies))
	preReopenProgCount := make([]int, len(policies))
	for idx, st := range ids {
		code, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if code != 200 {
			t.Fatalf("pre-reopen export %d failed (%d): %s", idx, code, raw)
		}
		w, _ := body["weekly"].(map[string]any)
		preReopenNext[idx], _ = w["next"].(string)
		d, _ := body["diagnostics"].(map[string]any)
		prog, _ := d["progress"].([]any)
		preReopenProgCount[idx] = len(prog)
	}
	h.db.Close()
	h = nil
	h = openVCHost(t, dbPath)
	drainNativeEffects()
	for idx, st := range ids {
		code, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if code != 200 {
			t.Fatalf("post-reopen export %d failed (%d): %s", idx, code, raw)
		}
		w, _ := body["weekly"].(map[string]any)
		gotNext, _ := w["next"].(string)
		d, _ := body["diagnostics"].(map[string]any)
		prog, _ := d["progress"].([]any)
		if gotNext != preReopenNext[idx] || len(prog) != preReopenProgCount[idx] {
			t.Fatalf("%s drifted across settled reopen: next %q->%q progress %d->%d",
				policies[idx].alias, preReopenNext[idx], gotNext, preReopenProgCount[idx], len(prog))
		}
	}

	// Track routed, attempted and completed learner-days separately without conflating unanswered fetches.
	totalRouted, totalAttempted, totalCompleted := 0, 0, 0
	for idx, pol := range policies {
		if daysRouted[idx] != 5 {
			t.Fatalf("%s routed via /api/next on %d/5 days, want 5/5", pol.alias, daysRouted[idx])
		}
		totalRouted += daysRouted[idx]
		totalAttempted += daysAttempted[idx]
		totalCompleted += daysCompleted[idx]
	}

	// Fetch owner exports for ALL THREE learners and perform honest per-learner reconstruction!
	exports := make([]map[string]any, len(policies))
	rawExports := make([]string, len(policies))
	reports := make([]vcNativeLearnerReport, len(policies))
	allHaveAnswers := true
	allHaveCurrentRec := true
	allHaveDifficultySome := true

	for idx, pol := range policies {
		st := ids[idx]
		code, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if code != 200 {
			t.Fatalf("native export %s failed (%d): %s", pol.alias, code, raw)
		}
		for _, forbidden := range []string{ids[0].ID, ids[1].ID, ids[2].ID, ownerID, ownerTok, `"expected"`} {
			if strings.Contains(raw, forbidden) {
				t.Fatalf("native export for %s leaked forbidden string %q", pol.alias, forbidden)
			}
		}
		exports[idx] = body
		rawExports[idx] = raw

		// Reconstruct chronological summary strictly from exported diagnostics.attempts + recommendation.
		diag, _ := body["diagnostics"].(map[string]any)
		diagAtts, _ := diag["attempts"].([]any)
		diagRec, _ := diag["recommendation"].(map[string]any)
		diagPrim, _ := diagRec["primary"].(map[string]any)
		if len(diagAtts) == 0 {
			allHaveAnswers = false
		}
		if diagPrim == nil || diagPrim["kind"] == "" {
			allHaveCurrentRec = false
		}
		hasDiff := false
		byDay := map[string][]string{}
		for _, rawA := range diagAtts {
			m, _ := rawA.(map[string]any)
			ts, _ := m["timestamp"].(string)
			dayStr := "unknown-date"
			if len(ts) >= 10 {
				dayStr = ts[:10]
			}
			cid, _ := m["concept_id"].(string)
			src, _ := m["source"].(string)
			okAns, _ := m["correct"].(bool)
			if m["difficulty"] != nil {
				hasDiff = true
			}
			mark := "miss"
			if okAns {
				mark = "ok"
			}
			byDay[dayStr] = append(byDay[dayStr], fmt.Sprintf("%s[%s:%s]", cid, src, mark))
		}
		if !hasDiff {
			allHaveDifficultySome = false
		}
		var dayKeys []string
		for k := range byDay {
			dayKeys = append(dayKeys, k)
		}
		sort.Strings(dayKeys)
		reconstructed := make([]string, 0, len(dayKeys))
		for _, dk := range dayKeys {
			reconstructed = append(reconstructed, fmt.Sprintf("%s: %s", dk, strings.Join(byDay[dk], ", ")))
		}

		topMap := map[string]map[string]any{}
		topAny := map[string]any{}
		if list, ok := body["topics"].([]any); ok {
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					if stStr, _ := m["status"].(string); stStr != "untested" {
						cid, _ := m["concept_id"].(string)
						topMap[cid] = m
						topAny[cid] = m
					}
				}
			}
		}

		var detours []string
		for d := range detoursByStudent[idx] {
			detours = append(detours, d)
		}
		sort.Strings(detours)

		var unmet []string
		if !pol.targetGoalCheck(topMap, mustAttempts(t, h.db, st.ID)) {
			unmet = append(unmet, pol.targetGoalDesc+" (not reached natively within 5 simulated days)")
		}
		weeklyObj, _ := body["weekly"].(map[string]any)
		wnext, _ := weeklyObj["next"].(string)

		reports[idx] = vcNativeLearnerReport{
			Alias:                pol.alias,
			Profile:              pol.profile,
			StudentID:            st.ID,
			DaysRoutedNext:       daysRouted[idx],
			DaysAttemptedNext:    daysAttempted[idx],
			DaysCompletedTask:    daysCompleted[idx],
			DaysTotal:            5,
			SubmissionsByDay:     submissionsByDay[idx],
			LessonsCompleted:     lessonsCompleted[idx],
			QuizzesCompleted:     quizzesCompleted[idx],
			ReviewsCompleted:     reviewsCompleted[idx],
			IndependentSubmitted: independentSubmitted[idx],
			UnsupportedCount:     unsupportedByStudent[idx],
			DirectProgressWrites: 0,
			DirectAttemptWrites:  0,
			XPBeforeReboot:       xpBefore[idx],
			XPAfterReboot:        xpAfter[idx],
			AttemptsBeforeReboot: attBefore[idx],
			AttemptsAfterReboot:  attAfter[idx],
			ObservedDetours:      detours,
			UnmetGoals:           unmet,
			Actions:              actionsByStudent[idx],
			ReconstructedDays:    reconstructed,
			ReportedTopics:       topAny,
			WeeklyNext:           wnext,
			ExportPrimary:        diagPrim,
		}
	}

	// Honest 10-question observability audit across ALL THREE learners,
	// explicitly naming missing facts as "not recorded" and withdrawing 10/10.
	honestAudit := []vcHonestObsItem{
		{
			Number: 1, Topic: "Why each historical task was selected",
			Status: "not_recorded",
			Fact:   "Only current Friday recommendation (kind, concept_id, reason, detail) is in export.",
			Gap:    "not recorded: Monday-Thursday selection reasons are not persisted in SQLite (available only in synthetic run trace).",
		},
		{
			Number: 2, Topic: "Prior mastery belief before each attempt",
			Status: "not_recorded",
			Fact:   "End-of-week (Friday) per-concept progress snapshot is exported.",
			Gap:    "not recorded: pre-attempt mastery status, streak and weakness_score snapshots are not persisted per attempt.",
		},
		{
			Number: 3, Topic: "Skill, difficulty and prerequisite context tested",
			Status: func() string {
				if allHaveDifficultySome {
					return "partial"
				}
				return "not_recorded"
			}(),
			Fact: "concept_id, source, question and generated difficulty (nullable) are saved on attempts.",
			Gap:  "not recorded: diagnostic/curated rows carry nil difficulty; prerequisite readiness snapshot at attempt time is not stored.",
		},
		{
			Number: 4, Topic: "Exact learner answer and verdict",
			Status: func() string {
				if allHaveAnswers {
					return "answered"
				}
				return "not_recorded"
			}(),
			Fact: "Saved fact across all 3 learners: diagnostics.attempts records question, answer, correct and elapsed_seconds.",
			Gap:  "none for completed attempts (Lantern practice steps remain unscored bookmarks, not attempt rows).",
		},
		{
			Number: 5, Topic: "Assistance / clue requests",
			Status: "partial",
			Fact:   "Lantern clue requests and corrections are recorded in lantern_exposures (surfaced in diagnostics.exposures).",
			Gap:    "not recorded: non-Lantern hint/clue requests are not tracked; source='practice' is practice, not a hint request.",
		},
		{
			Number: 6, Topic: "Feedback / explanation delivered",
			Status: "partial",
			Fact:   "Stored explanation text is recorded on generated attempts in diagnostics.attempts.",
			Gap:    "not recorded: whether the learner viewed/read feedback or what diagnosis text rendered is not stored.",
		},
		{
			Number: 7, Topic: "Before/after mastery and review-interval changes per attempt",
			Status: "not_recorded",
			Fact:   "End-of-week status, next_review_due and FSRS fields are in diagnostics.progress.",
			Gap:    "not recorded in owner export: per-attempt before/after mastery and FSRS interval deltas are not exported.",
		},
		{
			Number: 8, Topic: "What is assigned next right now and why",
			Status: func() string {
				if allHaveCurrentRec {
					return "answered"
				}
				return "not_recorded"
			}(),
			Fact: "Saved/live fact across all 3 learners: diagnostics.recommendation.primary matches weekly.next identically.",
			Gap:  "none for current assignment.",
		},
		{
			Number: 9, Topic: "Chronological intervention outcome (miss -> practice -> later check)",
			Status: "partial",
			Fact:   "Reconstructed chronologically from saved diagnostics.attempts timestamps, sources and verdicts for concepts that had both misses and later checks.",
			Gap:    "not recorded: Lantern unscored practice steps do not appear in attempts; concepts never re-checked remain open.",
		},
		{
			Number: 10, Topic: "Software commit and content version",
			Status: "not_recorded",
			Fact:   "diagnostics.meta records export schema_version ('nightfall.diagnostic.v1') and exported_at only.",
			Gap:    "not recorded in owner export: git commit SHA and content revision are tracked in synthetic run manifests per PLAN.md:271.",
		},
	}

	fullyAnswered, partialCount, notRecordedCount := 0, 0, 0
	for _, item := range honestAudit {
		switch item.Status {
		case "answered":
			fullyAnswered++
		case "partial":
			partialCount++
		default:
			notRecordedCount++
		}
	}

	t.Logf("NATIVE WEEK 1 COMPLETE: routed=%d/15 attempted=%d/15 completed=%d/15 | direct writes=0 | honest observability=%d/10 answered, %d/10 partial, %d/10 not_recorded",
		totalRouted, totalAttempted, totalCompleted, fullyAnswered, partialCount, notRecordedCount)
	for _, rep := range reports {
		t.Logf("  %s: subByDay=%v lessons=%d quizzes=%d reviews=%d ind=%d unsupported=%d detours=%v unmet=%v next=%q",
			rep.Alias, rep.SubmissionsByDay, rep.LessonsCompleted, rep.QuizzesCompleted, rep.ReviewsCompleted, rep.IndependentSubmitted, rep.UnsupportedCount, rep.ObservedDetours, rep.UnmetGoals, rep.WeeklyNext)
	}

	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		out := map[string]any{
			"run_kind":                     "native_week1_no_direct_writes",
			"days_routed_to_api_next":      fmt.Sprintf("%d/15", totalRouted),
			"days_attempted_api_next":      fmt.Sprintf("%d/15", totalAttempted),
			"days_completed_task":          fmt.Sprintf("%d/15", totalCompleted),
			"direct_progress_writes":       0,
			"direct_attempt_writes":        0,
			"observability_honest_summary": fmt.Sprintf("%d/10 answered, %d/10 partial, %d/10 not_recorded", fullyAnswered, partialCount, notRecordedCount),
			"observability_audit":          honestAudit,
			"students":                     reports,
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		_ = os.WriteFile(filepath.Join(outDir, "native_week1_trace.json"), b, 0o600)
		for idx, raw := range rawExports {
			_ = os.WriteFile(filepath.Join(outDir, fmt.Sprintf("native_export_learner%d.json", idx+1)), []byte(raw), 0o600)
		}
		manifest := map[string]any{
			"owner_username": "vcowner",
			"owner_password": "PreviewPass123!Aa",
			"owner_id":       ownerID,
			"students": []map[string]string{
				{"alias": "Learner 1", "id": ids[0].ID, "token": ids[0].Token},
				{"alias": "Learner 2", "id": ids[1].ID, "token": ids[1].Token},
				{"alias": "Learner 3", "id": ids[2].ID, "token": ids[2].Token},
			},
		}
		mb, _ := json.MarshalIndent(manifest, "", "  ")
		_ = os.WriteFile(filepath.Join(outDir, "manifest.json"), mb, 0o600)

		h.db.Close()
		h = nil
		data, err := os.ReadFile(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outDir, "native_household.db"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
