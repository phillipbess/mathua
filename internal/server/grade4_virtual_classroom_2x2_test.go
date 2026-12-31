package server

import (
	"encoding/json"
	"fmt"
	"math/big"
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

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/generator/prealgebra"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/storage"
)

var (
	vc2x2FracPairRe  = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*\\_\\_\s*\\frac\{(\d+)\}\{(\d+)\}`)
	vc2x2FracAddSub  = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*([+\-−])\s*\\frac\{(\d+)\}\{(\d+)\}`)
	vc2x2FracOneRe   = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	vc2x2EquivDenRe  = regexp.MustCompile(`with (?:smaller )?denominator (\d+)`)
	vc2x2EquivNumRe  = regexp.MustCompile(`that has numerator (\d+)`)
	vc2x2NumLineRe   = regexp.MustCompile(`split into (\d+) equal jumps\. a point sits (\d+) jumps? to the (right of 0|left of 1)`)
	vc2x2OrderOpsRe  = regexp.MustCompile(`evaluate:\s*(\d+)\s*([+\-x×])\s*(\d+)\s*([+\-x×])\s*(\d+)`)
	vc2x2IsFactorRe  = regexp.MustCompile(`is\s+(\d+)\s+a\s+factor\s+of\s+(\d+)\?`)
	vc2x2WhichFacRe  = regexp.MustCompile(`which number is a factor of (\d+)\?`)
	vc2x2WhichMulRe  = regexp.MustCompile(`which number is a multiple of (\d+)\?`)
	vc2x2MinMultRe   = regexp.MustCompile(`smallest multiple of (\d+) that is greater than or equal to (\d+)`)
	vc2x2IsMultSelf  = regexp.MustCompile(`is (\d+) a multiple of (\d+)\?`)
	vc2x2SinceProdRe = regexp.MustCompile(`since (\d+)\s*[x×]\s*(\d+)\s*=\s*(\d+).*?describes (\d+) and (\d+)`)
	vc2x2WhyNotPrime = regexp.MustCompile(`why is (\d+) not a prime number`)
	vc2x2RoundFixRe  = regexp.MustCompile(`round (\d+) to the nearest (1000|100|10|thousand|hundred|ten)\b`)
	vc2x2TensOnesRe  = regexp.MustCompile(`(\d+) tens? and (\d+) ones?`)
	vc2x2ZeroInT0Re  = regexp.MustCompile(`what does the 0 in (\d+)0 tell you`)
	vc2x2CmpDigitRe  = regexp.MustCompile(`value of the digit (\d) in (\d+) compare with the value of the digit \d in (\d+)`)
	vc2x2SubWordRe   = regexp.MustCompile(`goal of (\d+) [a-z]+ and has (?:raised|collected|earned|saved) (\d+)`)
	vc2x2EqualPartRe = regexp.MustCompile(`(?:divided|split) into (\d+) equal parts.*?(\d+) (?:of them|part|parts|piece|pieces|slice|slices|section|sections) (?:is|are) (?:shaded|filled)`)
	vc2x2FacNotMulRe = regexp.MustCompile(`factor of (\d+) rather than a multiple`)
	vc2x2HowManyMore = regexp.MustCompile(`collected (\d+) [a-z]+ and [a-z]+ collected (\d+) [a-z]+\. how many more`)
	vc2x2GoalNeedRe  = regexp.MustCompile(`goal is (\d+) [a-z]+ and (\d+) are already`)
	vc2x2TwoCratesRe = regexp.MustCompile(`two [a-z]+ hold (\d+) [a-z]+ altogether\. one [a-z]+ holds (\d+) [a-z]+\.`)
	vc2x2CompOverRe  = regexp.MustCompile(`to add (\d+) to \d+ by compensation first add (\d+)\. how much must be subtracted`)
	vc2x2CmpWholeRe  = regexp.MustCompile(`compare\s+(.+?)\s+and\s+(.+?)\.\s+choose the symbol`)
	vc2x2ExpFormRe   = regexp.MustCompile(`write (\d+) as a sum of its nonzero place values`)
	vc2x2OrderListRe = regexp.MustCompile(`order these numbers from least to greatest:\s*([^.]+)\.`)
	vc2x2AfterAddRe  = regexp.MustCompile(`after adding (\d+) more [a-z]+ there were (\d+) [a-z]+ in all`)
	vc2x2OnlyMultRe  = regexp.MustCompile(`contains only multiples of (\d+)\?`)
	vc2x2AddGivesRe  = regexp.MustCompile(`adding (\d+) to (\d+) gives what`)
	vc2x2ElapsedRe   = regexp.MustCompile(`starts at (\d{1,2}):(\d{2}) (a\.m\.|p\.m\.) and ends at (\d{1,2}):(\d{2}) (a\.m\.|p\.m\.)`)
	vc2x2OrdRe       = regexp.MustCompile(`(\d+)(?:st|nd|rd|th)`)
	vc2x2DegRe       = regexp.MustCompile(`(?i)\b(\d+)(?:\s*(?:degrees?|°)|-degree)`)
	vc2x2PlainFracRe = regexp.MustCompile(`\b(\d+)/(\d+)\b`)
	vc2x2FirstCalcRe = regexp.MustCompile(`in the expression (\d+)\s*([+\-x×])\s*(\d+)\s*([+\-x×])\s*(\d+)`)
	vc2x2LeftExprRe  = regexp.MustCompile(`starts with (\d+) [a-z]+ and (?:packs|gives|uses|buys|removes|puts|sells) (\d+) [a-z]+ of (\d+)`)
	vc2x2TotalExprRe = regexp.MustCompile(`has (\d+) [a-z]+ [a-z]+ plus (\d+) [a-z]+ with (\d+) [a-z]+ in each`)
	vc2x2TimeBackRe  = regexp.MustCompile(`(?:finishes|ends) at (\d{1,2}):(\d{2}) (a\.m\.|p\.m\.) after lasting (\d+) minutes`)
	vc2x2TimeFwdRe   = regexp.MustCompile(`(?:starts|leaves|begins) at (\d{1,2}):(\d{2}) (a\.m\.|p\.m\.) and (?:the [a-z]+ )?lasts (\d+) minutes`)
	vc2x2DivRemRe    = regexp.MustCompile(`divide\s+(\d+)\s+by\s+(\d+)\.\s+write the quotient and remainder`)
	vc2x2DivByListRe = regexp.MustCompile(`how many of these numbers are divisible by (\d+):\s*([^?]+)\?`)
	vc2x2Div9MidRe   = regexp.MustCompile(`three-digit number (\d)_(\d) is divisible by 9`)
	vc2x2PlaceValRe  = regexp.MustCompile(`in the number (\d+) what is the value of the digit in the ([a-z-]+) place`)
	vc2x2WholeMilRe  = regexp.MustCompile(`how many whole millions are in (\d+)`)
	vc2x2ThousPerRe  = regexp.MustCompile(`in the number (\d+) (?:how many thousands are|what number is) shown in the thousands period`)
	vc2x2EvenOddOpRe = regexp.MustCompile(`\bis\s+(?:the sum\s+)?(\d+)\s*([+x×])\s*(\d+)\s+even or odd\?`)
	vc2x2ProtractRe  = regexp.MustCompile(`points to (\d+) degrees and the other ray points to (\d+) degrees`)
)

var vcPairMeasure = regexp.MustCompile(`\b(\d+)(?:-degree| degrees)\b`)
var vcPairGap = regexp.MustCompile(`\bstay \d+ feet apart\b`)

// Solve only the visible clues. A distance measured at one point does not
// establish a fixed gap, and the length of a path is not a crossing angle.
func vc2x2LinePair(q, stem string) (string, bool) {
	has := func(clue string) bool { return strings.Contains(stem, clue) }
	angle := vcPairMeasure.FindStringSubmatch(stem)
	var want string
	switch {
	case has("square corner") && !has("than a square corner"),
		len(angle) > 1 && angle[1] == "90", has("north-south") && has("east-west"),
		has("top and left edges"), has("top and right edges"), has("sides of a square meet"):
		want = "perpendicular"
	case len(angle) > 1, has("than a square corner"):
		want = "intersecting not perpendicular"
	case has("same distance apart"), has("same gap"), has("both horizontal"), has("never meet even when extended"),
		vcPairGap.MatchString(stem), has("top and bottom edges"), has("left and right sides"):
		want = "parallel"
	case has("at one end"), has("at one post"), has("at one pole"), has("different bars"),
		has("different edges"), has("different sides"), has("both beams are tilted"), has("feet long"),
		has("gap gets smaller"), has("cross like an x."):
		want = "not enough information"
	default:
		return "", false
	}
	for _, option := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
		if strings.EqualFold(strings.TrimSpace(option[2]), want) {
			return option[1], true
		}
	}
	return "", false
}

// Distinguish the two yes and two no explanations using only the
// evidence in the stem. Previously served questions can still use the
// legacy solver if the matching explanation isn't present.
func vc2x2LineReason(q, stem string) (string, bool) {
	var clue string
	switch {
	case strings.Contains(stem, "tilt slightly toward"):
		clue = "extending both lines"
	case strings.Contains(stem, "meet at a dot"):
		clue = "already meet"
	case strings.Contains(stem, "slanted") && strings.Contains(stem, "gap"):
		clue = "both lines slant"
	case strings.Contains(stem, "both vertical"):
		clue = "straight up and down"
	case strings.Contains(stem, "stay") && strings.Contains(stem, "blocks apart"):
		clue = "never meet"
	case strings.Contains(stem, "straight across") && strings.Contains(stem, "straight up"):
		clue = "horizontal"
	default:
		measure := vcPairMeasure.FindStringSubmatch(stem)
		if len(measure) < 2 {
			return "", false
		}
		clue = "without forming square"
		if measure[1] == "90" {
			clue = "slanted lines meet"
		}
	}
	for _, option := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
		if strings.Contains(strings.ToLower(option[2]), clue) {
			return option[1], true
		}
	}
	return "", false
}

// vc2x2PureSolve extends vcPureSolve strictly from visible prompt text (zero
// server-key peeking) to cover multi-domain Grade 4 prompts (fractions,
// order of operations, place value and subtraction across zeros).
func vc2x2PureSolve(conceptID, rawQuestion string) (string, bool) {
	q := strings.ReplaceAll(rawQuestion, ",", "")
	low := strings.ToLower(strings.TrimSpace(q))

	// Stage 3 Atlas Slice 1 pure stem solvers (arith.word.comparison, arith.word.multi_step, prealg.func.rule).
	if conceptID == "arith.word.comparison" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			n1, _ := strconv.Atoi(nums[0])
			n2, _ := strconv.Atoi(nums[1])
			switch {
			case strings.Contains(low, "altogether"):
				return strconv.Itoa(n1 * (n2 + 1)), true
			case strings.Contains(low, "how many times as many") || strings.Contains(low, "how many times as long"):
				if n2 > 0 {
					return strconv.Itoa(n1 / n2), true
				}
			case strings.Contains(low, "how many more") || (strings.Contains(low, "how many ") && strings.Contains(low, "longer than")):
				return strconv.Itoa(n1 - n2), true
			case strings.Contains(low, "that is") && strings.Contains(low, "times as "):
				if n2 > 0 {
					return strconv.Itoa(n1 / n2), true
				}
			case strings.Contains(low, "that is") && (strings.Contains(low, "more ") || strings.Contains(low, "longer than")):
				return strconv.Itoa(n1 - n2), true
			case strings.Contains(low, "times as many") || strings.Contains(low, "times as long"):
				return strconv.Itoa(n1 * n2), true
			case strings.Contains(low, "more ") || strings.Contains(low, "longer than"):
				return strconv.Itoa(n1 + n2), true
			}
		}
	}
	if conceptID == "arith.word.multi_step" {
		if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
			stemLow := strings.SplitN(low, "\n", 2)[0]
			nums := vcNativeDigitsRe.FindAllString(stemLow, -1)
			lm := regexp.MustCompile(`let ([a-z]) be`).FindStringSubmatch(stemLow)
			pickEq := func(want string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(om[2], "×", "x")))
					if ol == want {
						return om[1], true
					}
				}
				return "", false
			}
			if lm != nil && len(nums) >= 3 {
				L := lm[1]
				switch {
				case strings.Contains(stemLow, "ships out"):
					if l, ok := pickEq(fmt.Sprintf("%s x %s - %s = %s", nums[0], nums[1], nums[2], L)); ok {
						return l, true
					}
				case strings.Contains(stemLow, "receives"):
					if l, ok := pickEq(fmt.Sprintf("%s x %s + %s = %s", nums[0], nums[1], nums[2], L)); ok {
						return l, true
					}
				case strings.Contains(stemLow, "in every one"):
					if l, ok := pickEq(fmt.Sprintf("(%s + %s) x %s = %s", nums[1], nums[2], nums[0], L)); ok {
						return l, true
					}
				case strings.Contains(stemLow, "gives away"):
					if l, ok := pickEq(fmt.Sprintf("%s - %s x %s = %s", nums[0], nums[1], nums[2], L)); ok {
						return l, true
					}
				case strings.Contains(stemLow, "brings in"):
					if l, ok := pickEq(fmt.Sprintf("%s + %s x %s = %s", nums[0], nums[1], nums[2], L)); ok {
						return l, true
					}
				case strings.Contains(stemLow, "removed") || strings.Contains(stemLow, "taken out"):
					if l, ok := pickEq(fmt.Sprintf("(%s - %s) x %s = %s", nums[1], nums[2], nums[0], L)); ok {
						return l, true
					}
				}
			}
		}
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		switch {
		case strings.Contains(low, "packs ") && strings.Contains(low, "remain?") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			return strconv.Itoa(a*b - c), true
		case strings.Contains(low, "packs ") && strings.Contains(low, "are there in all?") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			return strconv.Itoa(a*b + c), true
		case strings.Contains(low, "lantern kit") && len(nums) >= 3:
			n0, _ := strconv.Atoi(nums[0])
			n1, _ := strconv.Atoi(nums[1])
			n2, _ := strconv.Atoi(nums[2])
			if strings.Contains(low, "builder assembles") {
				return strconv.Itoa((n1 + n2) * n0), true
			}
			return strconv.Itoa((n0 + n1) * n2), true
		case strings.Contains(low, "rope coils") && len(nums) >= 4:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			d, _ := strconv.Atoi(nums[3])
			return strconv.Itoa(a*b + c*d), true
		case strings.Contains(low, "to pack all of the fish") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			if c > 0 {
				total := a + b
				ans := total / c
				if total%c > 0 {
					ans++
				}
				return strconv.Itoa(ans), true
			}
		case strings.Contains(low, "sets aside") && len(nums) >= 3:
			t0, _ := strconv.Atoi(nums[0])
			u, _ := strconv.Atoi(nums[1])
			g, _ := strconv.Atoi(nums[2])
			if g > 0 {
				return strconv.Itoa((t0 - u) / g), true
			}
		case strings.Contains(low, "shares all the markers") && len(nums) >= 3:
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			c, _ := strconv.Atoi(nums[2])
			if c > 0 {
				return strconv.Itoa((a * b) / c), true
			}
		case strings.Contains(low, "dollars are left in the budget") && len(nums) >= 5:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			qPrice, _ := strconv.Atoi(nums[4])
			return strconv.Itoa(budget - (a*p + c*qPrice)), true
		case strings.Contains(low, "dollars does the club spend altogether") && len(nums) >= 5:
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			qPrice, _ := strconv.Atoi(nums[4])
			return strconv.Itoa(a*p + c*qPrice), true
		case strings.Contains(low, "refund") && strings.Contains(low, "spend on each vest") && len(nums) >= 4:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if c > 0 {
				return strconv.Itoa((budget + a*p) / c), true
			}
		case strings.Contains(low, "spend on each vest") && len(nums) >= 4:
			budget, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			p, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if c > 0 {
				return strconv.Itoa((budget - a*p) / c), true
			}
		case strings.Contains(low, "how many meters long is each remaining piece") && len(nums) >= 4:
			t0, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if c > 0 {
				return strconv.Itoa((t0 - a*b) / c), true
			}
		case strings.Contains(low, "joins ") && strings.Contains(low, "how many meters long is each piece") && len(nums) >= 4:
			t0, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			if c > 0 {
				return strconv.Itoa((t0 + a*b) / c), true
			}
		case strings.Contains(low, "meters of rope are left") && len(nums) >= 5:
			t0, _ := strconv.Atoi(nums[0])
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			d, _ := strconv.Atoi(nums[4])
			return strconv.Itoa(t0 - (a*b + c*d)), true
		case strings.Contains(low, "meters of rope does the crew cut altogether") && len(nums) >= 5:
			a, _ := strconv.Atoi(nums[1])
			b, _ := strconv.Atoi(nums[2])
			c, _ := strconv.Atoi(nums[3])
			d, _ := strconv.Atoi(nums[4])
			return strconv.Itoa(a*b + c*d), true
		}
	}
	if conceptID == "prealg.func.rule" {
		stem := strings.SplitN(low, "\n", 2)[0]
		nums := vcNativeDigitsRe.FindAllString(stem, -1)
		if vcNativeOptionRe.MatchString(q) && strings.Contains(stem, "rule 'add ") && len(nums) >= 2 {
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			want := "every number is even"
			switch {
			case s%2 == 1 && d%2 == 0:
				want = "every number is odd"
			case s%2 == 0 && d%2 == 0:
				want = "every number is even"
			case s%2 == 1 && d%2 == 1:
				want = "alternate odd even odd even"
			default:
				want = "alternate even odd even odd"
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.Contains(strings.ToLower(strings.TrimSpace(om[2])), want) {
					return om[1], true
				}
			}
		}
		switch {
		case strings.Contains(stem, "ones digit") && len(nums) >= 2:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			if om := vc2x2OrdRe.FindStringSubmatch(stem); om != nil {
				n, _ := strconv.Atoi(om[1])
				return strconv.Itoa((s + (n-1)*d) % 10), true
			}
		case strings.Contains(stem, "rule 'add ") && len(nums) >= 2:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			if om := vc2x2OrdRe.FindStringSubmatch(stem); om != nil {
				n, _ := strconv.Atoi(om[1])
				return strconv.Itoa(s + (n-1)*d), true
			}
		case strings.Contains(stem, "rule 'subtract ") && len(nums) >= 2:
			s, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[1])
			if om := vc2x2OrdRe.FindStringSubmatch(stem); om != nil {
				n, _ := strconv.Atoi(om[1])
				return strconv.Itoa(s - (n-1)*d), true
			}
		case strings.Contains(stem, "rule 'multiply by ") && len(nums) >= 2:
			s, _ := strconv.Atoi(nums[0])
			m, _ := strconv.Atoi(nums[1])
			if om := vc2x2OrdRe.FindStringSubmatch(stem); om != nil {
				n, _ := strconv.Atoi(om[1])
				val := s
				for k := 1; k < n; k++ {
					val *= m
				}
				return strconv.Itoa(val), true
			}
		case strings.Contains(stem, "tile border") && len(nums) >= 9:
			t1, _ := strconv.Atoi(nums[0])
			d, _ := strconv.Atoi(nums[2])
			n, _ := strconv.Atoi(nums[len(nums)-1])
			return strconv.Itoa(t1 + (n-1)*d), true
		case strings.Contains(stem, "permanent corner stars") && len(nums) >= 10:
			b, _ := strconv.Atoi(nums[0])
			r, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[len(nums)-1])
			return strconv.Itoa(b + r*n), true
		case (strings.Contains(stem, "1-by-1 square") || strings.Contains(stem, "figure 1 is 1 by 1")) && len(nums) >= 1:
			n, _ := strconv.Atoi(nums[len(nums)-1])
			return strconv.Itoa(n * n), true
		case strings.Contains(stem, "tiles in every row") && len(nums) >= 2:
			k, _ := strconv.Atoi(nums[0])
			n, _ := strconv.Atoi(nums[len(nums)-1])
			return strconv.Itoa(n * k), true
		}
	}

	// 3- or 4-digit division with remainder ("Divide 539 by 4. Write the quotient and remainder...").
	if m := vc2x2DivRemRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && b > 0 && a%b != 0 {
			return fmt.Sprintf("%d R %d", a/b, a%b), true
		}
	}

	// Single-number even/odd check ("Is 47 even or odd?").
	if m := regexp.MustCompile(`^is\s+(\d+)\s+even or odd\?`).FindStringSubmatch(low); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			want := "odd"
			if n%2 == 0 {
				want = "even"
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.EqualFold(strings.TrimSpace(om[2]), want) {
					return om[1], true
				}
			}
		}
	}
	// Single-number divisibility check ("Is 345 divisible by 5?").
	if m := regexp.MustCompile(`^is\s+(\d+)\s+divisible by (\d+)\?`).FindStringSubmatch(low); m != nil {
		n, e1 := strconv.Atoi(m[1])
		d, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && d > 0 {
			want := "no"
			if n%d == 0 {
				want = "yes"
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.EqualFold(strings.TrimSpace(om[2]), want) {
					return om[1], true
				}
			}
		}
	}
	// Divisibility count ("How many of these numbers are divisible by K: ...?").
	if m := vc2x2DivByListRe.FindStringSubmatch(low); m != nil {
		d, errD := strconv.Atoi(m[1])
		if errD == nil && d > 0 {
			cnt := 0
			for _, ns := range vcNativeDigitsRe.FindAllString(m[2], -1) {
				if v, errV := strconv.Atoi(ns); errV == nil && v%d == 0 {
					cnt++
				}
			}
			return strconv.Itoa(cnt), true
		}
	}
	if m := vc2x2Div9MidRe.FindStringSubmatch(low); m != nil {
		a, _ := strconv.Atoi(m[1])
		c, _ := strconv.Atoi(m[2])
		d := (9 - (a+c)%9) % 9
		return strconv.Itoa(d), true
	}

	if conceptID == "arith.dec.add" {
		fracRe := regexp.MustCompile(`(\d+)/(100|10)\b`)
		if strings.Contains(low, "with denominator 100") {
			if m := fracRe.FindStringSubmatch(low); m != nil && m[2] == "10" {
				a, _ := strconv.Atoi(m[1])
				return fmt.Sprintf("%d/100", a*10), true
			}
		}
		if strings.Contains(low, "with denominator 10") && !strings.Contains(low, "with denominator 100") {
			if m := fracRe.FindStringSubmatch(low); m != nil && m[2] == "100" {
				a, _ := strconv.Atoi(m[1])
				return fmt.Sprintf("%d/10", a/10), true
			}
		}
		matches := fracRe.FindAllStringSubmatch(low, -1)
		if len(matches) >= 2 {
			sum := 0
			for _, m := range matches[:2] {
				v, _ := strconv.Atoi(m[1])
				if m[2] == "10" {
					sum += v * 10
				} else {
					sum += v
				}
			}
			return fmt.Sprintf("%d/100", sum), true
		}
	}
	if conceptID == "prealg.measure.convert" {
		if strings.HasPrefix(low, "complete this conversion table for ") {
			if m := regexp.MustCompile(`(\d+)\s+[a-z]+\s*=\s*(\d+)\s+[a-z]+\s*\|.*\|\s*(\d+)\s+[a-z]+\s*=\s*\?`).FindStringSubmatch(low); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				tBig, _ := strconv.Atoi(m[3])
				if a > 0 && b%a == 0 {
					return strconv.Itoa(tBig * (b / a)), true
				}
			}
			if m := regexp.MustCompile(`(\d+)\s+[a-z]+\s*=\s*(\d+)\s+[a-z]+\s*\|.*\|\s*\?\s+[a-z]+\s*=\s*(\d+)`).FindStringSubmatch(low); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				tSmall, _ := strconv.Atoi(m[3])
				if a > 0 && b%a == 0 && tSmall%(b/a) == 0 {
					return strconv.Itoa(tSmall / (b / a)), true
				}
			}
		}
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		factor := 0
		switch {
		case strings.Contains(low, "kilometers") || strings.Contains(low, " km ") || strings.Contains(low, "kilograms") || strings.Contains(low, " kg ") || strings.Contains(low, "liters") || strings.Contains(low, " l "):
			factor = 1000
		case strings.Contains(low, "centimeters") || strings.Contains(low, " cm"):
			factor = 100
		case strings.Contains(low, "ounces") || strings.Contains(low, " oz"):
			factor = 16
		case strings.Contains(low, "inches"):
			factor = 12
		case strings.Contains(low, "yards") || strings.Contains(low, " yd "):
			factor = 3
		case strings.Contains(low, "minutes") || strings.Contains(low, "seconds"):
			factor = 60
		}
		if factor > 0 {
			if strings.HasPrefix(low, "convert ") && len(nums) == 1 {
				n, _ := strconv.Atoi(nums[0])
				return strconv.Itoa(n * factor), true
			}
			if strings.HasPrefix(low, "convert ") && len(nums) == 2 {
				n, _ := strconv.Atoi(nums[0])
				extra, _ := strconv.Atoi(nums[1])
				return strconv.Itoa(n*factor + extra), true
			}
			if (strings.HasPrefix(low, "the first ") || strings.HasPrefix(low, "first ")) && len(nums) == 3 {
				// Identify which clause carries the larger unit (mixed unit).
				sep := " and the second "
				if !strings.Contains(low, sep) {
					sep = " and second "
				}
				parts := strings.SplitN(low, sep, 2)
				if len(parts) == 2 {
					firstNums := vcNativeDigitsRe.FindAllString(parts[0], -1)
					var mixedTotal, otherSmall int
					if len(firstNums) == 2 {
						a, _ := strconv.Atoi(nums[0])
						b, _ := strconv.Atoi(nums[1])
						c, _ := strconv.Atoi(nums[2])
						mixedTotal, otherSmall = a*factor+b, c
					} else {
						a, _ := strconv.Atoi(nums[0])
						b, _ := strconv.Atoi(nums[1])
						c, _ := strconv.Atoi(nums[2])
						otherSmall, mixedTotal = a, b*factor+c
					}
					if strings.Contains(low, "altogether") {
						return strconv.Itoa(mixedTotal + otherSmall), true
					}
					diff := mixedTotal - otherSmall
					if diff < 0 {
						diff = -diff
					}
					return strconv.Itoa(diff), true
				}
			}
		}
	}
	if conceptID == "stat.data.line_plot" {
		if ans, ok := vc2x2SolveLinePlot(rawQuestion); ok {
			return ans, true
		}
	}

	// Protractor & additive angle measure (KP 1, 2, 3).
	if m := vc2x2ProtractRe.FindStringSubmatch(low); m != nil {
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
	if conceptID == "geo.basic.angle_measure" {
		if m := regexp.MustCompile(`\[protractor:(\d+),(\d+)\]`).FindStringSubmatch(rawQuestion); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			diff := b - a
			if diff < 0 {
				diff = -diff
			}
			return strconv.Itoa(diff), true
		}
		if m := regexp.MustCompile(`sketch an angle of (\d+) degrees`).FindStringSubmatch(low); m != nil {
			return m[1], true
		}
		if strings.Contains(low, "combined angle") {
			degs := vc2x2DegRe.FindAllStringSubmatch(low, -1)
			if len(degs) >= 2 {
				a, _ := strconv.Atoi(degs[0][1])
				b, _ := strconv.Atoi(degs[1][1])
				return strconv.Itoa(a + b), true
			}
		}
		if strings.Contains(low, "other part") {
			degs := vc2x2DegRe.FindAllStringSubmatch(low, -1)
			if len(degs) >= 2 {
				a, _ := strconv.Atoi(degs[0][1])
				b, _ := strconv.Atoi(degs[1][1])
				if b > a {
					a, b = b, a
				}
				return strconv.Itoa(a - b), true
			}
			if len(degs) == 1 {
				p, _ := strconv.Atoi(degs[0][1])
				if strings.Contains(low, "straight") {
					return strconv.Itoa(180 - p), true
				}
				if strings.Contains(low, "right") {
					return strconv.Itoa(90 - p), true
				}
			}
		}
	}

	// Place value to millions ("value of the digit in the <place> place", whole millions, thousands period).
	if m := vc2x2PlaceValRe.FindStringSubmatch(low); m != nil {
		n, errN := strconv.Atoi(m[1])
		places := map[string]int{
			"ones": 1, "tens": 10, "hundreds": 100, "thousands": 1000,
			"ten-thousands": 10000, "hundred-thousands": 100000, "millions": 1000000,
		}
		if errN == nil {
			if place, ok := places[m[2]]; ok {
				return strconv.Itoa(((n / place) % 10) * place), true
			}
		}
	}
	if m := vc2x2WholeMilRe.FindStringSubmatch(low); m != nil {
		if n, errN := strconv.Atoi(m[1]); errN == nil {
			return strconv.Itoa(n / 1000000), true
		}
	}
	if m := vc2x2ThousPerRe.FindStringSubmatch(low); m != nil {
		if n, errN := strconv.Atoi(m[1]); errN == nil {
			return strconv.Itoa((n / 1000) % 1000), true
		}
	}

	// Same-denominator fraction addition/subtraction ("\frac{a}{d} + \frac{b}{d}"),
	// excluding Sweep Slice B fraction topics handled below (which include decompositions & word problems).
	if conceptID != "frac.add.same" && conceptID != "frac.sub.same" && !strings.Contains(low, "decomposition") {
		if m := vc2x2FracAddSub.FindStringSubmatch(q); m != nil {
			an, e1 := strconv.Atoi(m[1])
			ad, e2 := strconv.Atoi(m[2])
			bn, e3 := strconv.Atoi(m[4])
			bd, e4 := strconv.Atoi(m[5])
			if e1 == nil && e2 == nil && e3 == nil && e4 == nil && ad > 0 && ad == bd {
				num := an + bn
				if m[3] == "-" || m[3] == "−" {
					num = an - bn
				}
				return fmt.Sprintf("%d/%d", num, ad), true
			}
		}
	}

	// Two-crates missing addend ("Two crates hold A shells altogether. One crate holds B shells.").
	if m := vc2x2TwoCratesRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && a >= b {
			return strconv.Itoa(a - b), true
		}
	}

	// "Adding A to B gives what?"
	if m := vc2x2AddGivesRe.FindStringSubmatch(low); m != nil {
		a, e1 := strconv.Atoi(m[1])
		b, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil {
			return strconv.Itoa(a + b), true
		}
	}

	// Elapsed time in minutes ("starts at H1:M1 a.m./p.m. and ends at H2:M2 a.m./p.m.").
	if m := vc2x2ElapsedRe.FindStringSubmatch(low); m != nil && strings.Contains(low, "minutes") {
		toMin := func(hs, ms, ap string) int {
			h, _ := strconv.Atoi(hs)
			mm, _ := strconv.Atoi(ms)
			h %= 12
			if ap == "p.m." {
				h += 12
			}
			return h*60 + mm
		}
		t1 := toMin(m[1], m[2], m[3])
		t2 := toMin(m[4], m[5], m[6])
		if t2 >= t1 {
			return strconv.Itoa(t2 - t1), true
		}
	}

	// Fraction benchmark count ("How many of these fractions are greater than / less than 1/2?").
	if strings.Contains(low, "how many of these fractions are") && strings.Contains(low, "1/2") {
		lines := strings.SplitN(low, "\n", 2)
		if len(lines) == 2 {
			wantGT := strings.Contains(lines[0], "greater than")
			wantLT := strings.Contains(lines[0], "less than")
			cnt := 0
			for _, fm := range vc2x2PlainFracRe.FindAllStringSubmatch(lines[1], -1) {
				n, e1 := strconv.Atoi(fm[1])
				d, e2 := strconv.Atoi(fm[2])
				if e1 == nil && e2 == nil && d > 0 {
					if (wantGT && 2*n > d) || (wantLT && 2*n < d) {
						cnt++
					}
				}
			}
			return strconv.Itoa(cnt), true
		}
	}

	// Compensation overshoot ("To add K to N by compensation, first add 10. How much must be subtracted?").
	if m := vc2x2CompOverRe.FindStringSubmatch(low); m != nil {
		k, e1 := strconv.Atoi(m[1])
		added, e2 := strconv.Atoi(m[2])
		if e1 == nil && e2 == nil && added >= k {
			return strconv.Itoa(added - k), true
		}
	}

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
	if conceptID == "arith.place.thousands" {
		if m := regexp.MustCompile(`compare the two (\d)s in (\d+)\.`).FindStringSubmatch(low); m != nil {
			d := m[1][0]
			first := strings.IndexByte(m[2], d)
			last := strings.LastIndexByte(m[2], d)
			if first >= 0 && last > first {
				ratio := 1
				for i := 0; i < last-first; i++ {
					ratio *= 10
				}
				return strconv.Itoa(ratio), true
			}
		}
		if m := regexp.MustCompile(`compare the digit (\d) in (\d+) and in (\d+)\.`).FindStringSubmatch(low); m != nil {
			d := m[1][0]
			i1 := strings.IndexByte(m[2], d)
			i2 := strings.IndexByte(m[3], d)
			if i1 >= 0 && i2 >= 0 {
				p1 := len(m[2]) - 1 - i1
				p2 := len(m[3]) - 1 - i2
				if p1 > p2 {
					ratio := 1
					for i := 0; i < p1-p2; i++ {
						ratio *= 10
					}
					return strconv.Itoa(ratio), true
				}
			}
		}
		if m := regexp.MustCompile(`has value (\d+)\. what is the value of a digit \d that is 10 times as great\?`).FindStringSubmatch(low); m != nil {
			if cur, err := strconv.Atoi(m[1]); err == nil {
				return strconv.Itoa(cur * 10), true
			}
		}
		if m := regexp.MustCompile(`in (\d[\d,]*),? what is the value of a digit (\d) that is 10 times as great as the (\d) shown here\?`).FindStringSubmatch(low); m != nil {
			digits := strings.ReplaceAll(m[1], ",", "")
			d := m[3][0]
			if idx := strings.IndexByte(digits, d); idx >= 0 {
				place := 1
				for i := 0; i < len(digits)-1-idx; i++ {
					place *= 10
				}
				return strconv.Itoa(int(d-'0') * place * 10), true
			}
		}
	}
	if conceptID == "arith.place.expanded" && strings.HasPrefix(low, "write this number in standard form using digits: ") {
		body := strings.TrimPrefix(low, "write this number in standard form using digits: ")
		if end := strings.Index(body, "."); end > 0 {
			wordVals := map[string]int{
				"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
				"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
				"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
				"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
			}
			cleaned := strings.NewReplacer(",", " ", "-", " ").Replace(body[:end])
			total, current, okWords := 0, 0, true
			for _, tok := range strings.Fields(cleaned) {
				switch tok {
				case "hundred":
					current *= 100
				case "thousand":
					total += current * 1000
					current = 0
				default:
					v, ok := wordVals[tok]
					if !ok {
						okWords = false
					}
					current += v
				}
			}
			if okWords && total+current > 0 {
				return strconv.Itoa(total + current), true
			}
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

	// "How many of these numbers are prime / composite: ..."
	if strings.Contains(low, "how many of these numbers are prime") || strings.Contains(low, "how many of these numbers are composite") {
		wantComp := strings.Contains(low, "composite")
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
				if n, err := strconv.Atoi(ns); err == nil {
					if wantComp {
						if n > 1 && !isPrime(n) {
							cnt++
						}
					} else if isPrime(n) {
						cnt++
					}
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
		if m := vc2x2EvenOddOpRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil {
				res := a + b
				if m[2] == "x" || m[2] == "×" {
					res = a * b
				}
				want := "even"
				if res%2 != 0 {
					want = "odd"
				}
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.EqualFold(strings.TrimSpace(om[2]), want) {
						return om[1], true
					}
				}
			}
		}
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
		if m := vc2x2TimeBackRe.FindStringSubmatch(low); m != nil {
			h, _ := strconv.Atoi(m[1])
			mm, _ := strconv.Atoi(m[2])
			dur, _ := strconv.Atoi(m[4])
			tot := (h%12)*60 + mm
			if m[3] == "p.m." {
				tot += 12 * 60
			}
			tot -= dur
			if tot < 0 {
				tot += 24 * 60
			}
			ap := "a.m."
			if tot >= 12*60 {
				ap = "p.m."
			}
			hh := (tot / 60) % 12
			if hh == 0 {
				hh = 12
			}
			want := fmt.Sprintf("%d:%02d %s", hh, tot%60, ap)
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.EqualFold(strings.TrimSpace(om[2]), want) {
					return om[1], true
				}
			}
		}
		if m := vc2x2TimeFwdRe.FindStringSubmatch(low); m != nil {
			h, _ := strconv.Atoi(m[1])
			mm, _ := strconv.Atoi(m[2])
			dur, _ := strconv.Atoi(m[4])
			tot := (h%12)*60 + mm
			if m[3] == "p.m." {
				tot += 12 * 60
			}
			tot = (tot + dur) % (24 * 60)
			ap := "a.m."
			if tot >= 12*60 {
				ap = "p.m."
			}
			hh := (tot / 60) % 12
			if hh == 0 {
				hh = 12
			}
			want := fmt.Sprintf("%d:%02d %s", hh, tot%60, ap)
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.EqualFold(strings.TrimSpace(om[2]), want) {
					return om[1], true
				}
			}
		}
		if conceptID == "arith.order_ops.basic" && strings.Contains(low, "why does") && strings.Contains(low, "equal") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if strings.Contains(ol, "counts the") && strings.Contains(ol, "groups of") && strings.Contains(ol, "first") {
					return om[1], true
				}
			}
		}
		if conceptID == "arith.order_ops.basic" && strings.Contains(low, "do first") {
			stemLow := strings.SplitN(low, "\n", 2)[0]
			if pm := regexp.MustCompile(`\((\d+)\s*([+\-])\s*(\d+)\)`).FindStringSubmatch(stemLow); pm != nil {
				opWord := "add"
				if pm[2] == "-" {
					opWord = "subtract"
				}
				want := fmt.Sprintf("%s %s %s %s", opWord, pm[1], pm[2], pm[3])
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.Contains(strings.ToLower(om[2]), want) {
						return om[1], true
					}
				}
			}
			if m := vc2x2FirstCalcRe.FindStringSubmatch(stemLow); m != nil {
				mulA, mulB := m[1], m[3]
				if m[4] == "x" || m[4] == "×" {
					mulA, mulB = m[3], m[5]
				}
				want1 := fmt.Sprintf("multiply %s x %s", mulA, mulB)
				want2 := fmt.Sprintf("multiply %s × %s", mulA, mulB)
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(om[2])
					if strings.Contains(ol, want1) || strings.Contains(ol, want2) {
						return om[1], true
					}
				}
			}
		}
		if conceptID == "arith.order_ops.basic" && strings.Contains(low, "which expression") {
			stemLow := strings.SplitN(low, "\n", 2)[0]
			nums := vcNativeDigitsRe.FindAllString(stemLow, -1)
			pickExpr := func(want string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(om[2], "×", "x")))
					if ol == want {
						return om[1], true
					}
				}
				return "", false
			}
			if len(nums) >= 3 {
				switch {
				case strings.Contains(stemLow, "loose ") && strings.Contains(stemLow, "in each"):
					if strings.Index(stemLow, "loose ") < strings.Index(stemLow, "in each") {
						if l, ok := pickExpr(fmt.Sprintf("%s + %s x %s", nums[0], nums[1], nums[2])); ok {
							return l, true
						}
					} else {
						if l, ok := pickExpr(fmt.Sprintf("%s x %s + %s", nums[0], nums[1], nums[2])); ok {
							return l, true
						}
					}
				case strings.Contains(stemLow, "in every one"):
					if l, ok := pickExpr(fmt.Sprintf("(%s + %s) x %s", nums[1], nums[2], nums[0])); ok {
						return l, true
					}
				case strings.Contains(stemLow, "and packs ") && strings.Contains(stemLow, "each"):
					if l, ok := pickExpr(fmt.Sprintf("%s - %s x %s", nums[0], nums[1], nums[2])); ok {
						return l, true
					}
				case (strings.Contains(stemLow, "prepares ") && strings.Contains(stemLow, "removed")) || (strings.Contains(stemLow, "sets up ") && strings.Contains(stemLow, "taken out")):
					if l, ok := pickExpr(fmt.Sprintf("(%s - %s) x %s", nums[1], nums[2], nums[0])); ok {
						return l, true
					}
				case strings.Contains(stemLow, "brings in ") && strings.Contains(stemLow, "each"):
					if l, ok := pickExpr(fmt.Sprintf("%s + %s x %s", nums[0], nums[1], nums[2])); ok {
						return l, true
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
		if conceptID == "geo.triangle.types" {
			stem := strings.SplitN(low, "\n", 2)[0]
			pickOpt := func(subs ...string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					txt := strings.ToLower(strings.TrimSpace(om[2]))
					ok := true
					for _, sub := range subs {
						if !strings.Contains(txt, sub) {
							ok = false
							break
						}
					}
					if ok {
						return om[1], true
					}
				}
				return "", false
			}
			if strings.Contains(stem, "by its angles") {
				degs := vc2x2DegRe.FindAllStringSubmatch(stem, -1)
				if len(degs) >= 3 {
					maxA := 0
					has90 := false
					for _, dm := range degs[:3] {
						v, _ := strconv.Atoi(dm[1])
						if v > maxA {
							maxA = v
						}
						if v == 90 {
							has90 = true
						}
					}
					want := "acute"
					if has90 {
						want = "right"
					} else if maxA > 90 {
						want = "obtuse"
					}
					if l, ok := pickOpt(want); ok {
						return l, true
					}
				}
			}
			if strings.Contains(stem, "by its sides") || strings.Contains(stem, "by side lengths") || strings.Contains(stem, "by its side lengths") {
				nums := vcNativeDigitsRe.FindAllString(stem, -1)
				if len(nums) >= 3 {
					a, _ := strconv.Atoi(nums[0])
					b, _ := strconv.Atoi(nums[1])
					c, _ := strconv.Atoi(nums[2])
					want := "scalene"
					if a == b && b == c {
						want = "equilateral"
					} else if a == b || b == c || a == c {
						want = "isosceles"
					}
					if l, ok := pickOpt(want); ok {
						return l, true
					}
				}
			}
			if strings.Contains(stem, "which pair of names") {
				angleClass := ""
				if degs := vc2x2DegRe.FindAllStringSubmatch(stem, -1); len(degs) >= 1 {
					maxA := 0
					has90 := false
					for _, dm := range degs {
						v, _ := strconv.Atoi(dm[1])
						if v > maxA {
							maxA = v
						}
						if v == 90 {
							has90 = true
						}
					}
					switch {
					case has90:
						angleClass = "right"
					case maxA > 90:
						angleClass = "obtuse"
					default:
						angleClass = "acute"
					}
				}
				sideClass := ""
				switch {
				case strings.Contains(stem, "three equal"):
					sideClass = "equilateral"
				case strings.Contains(stem, "two equal"):
					sideClass = "isosceles"
				case strings.Contains(stem, "three unequal") || strings.Contains(stem, "no equal sides"):
					sideClass = "scalene"
				case strings.Contains(stem, "side lengths"):
					tail := stem[strings.Index(stem, "side lengths"):]
					nums := vcNativeDigitsRe.FindAllString(tail, -1)
					if len(nums) >= 3 {
						a, _ := strconv.Atoi(nums[0])
						b, _ := strconv.Atoi(nums[1])
						c, _ := strconv.Atoi(nums[2])
						sideClass = "scalene"
						if a == b && b == c {
							sideClass = "equilateral"
						} else if a == b || b == c || a == c {
							sideClass = "isosceles"
						}
					}
				}
				if angleClass != "" && sideClass != "" {
					if l, ok := pickOpt(angleClass, sideClass); ok {
						return l, true
					}
				}
			}
			if strings.Contains(stem, "two right") && strings.Contains(stem, "angles") {
				if l, ok := pickOpt("no", "never meet"); ok {
					return l, true
				}
				if l, ok := pickOpt("no", "cannot close"); ok {
					return l, true
				}
			}
			if strings.Contains(stem, "two obtuse angles") {
				if l, ok := pickOpt("no", "never meet"); ok {
					return l, true
				}
				if l, ok := pickOpt("no", "past 180"); ok {
					return l, true
				}
			}
			if strings.Contains(stem, "can an equilateral triangle ever have a 90-degree") {
				if l, ok := pickOpt("no", "acute"); ok {
					return l, true
				}
				if l, ok := pickOpt("no", "60-degree"); ok {
					return l, true
				}
			}
			if strings.Contains(stem, "one 90-degree right angle") && strings.Contains(stem, "other two angles") {
				if l, ok := pickOpt("acute"); ok {
					return l, true
				}
			}
		}
		if conceptID == "geo.quad.types" {
			stem := strings.SplitN(low, "\n", 2)[0]
			pickOpt := func(sub string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.Contains(strings.ToLower(strings.TrimSpace(om[2])), sub) {
						return om[1], true
					}
				}
				return "", false
			}
			pickExact := func(want string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if strings.ToLower(strings.TrimSpace(om[2])) == want {
						return om[1], true
					}
				}
				return "", false
			}
			switch {
			case strings.Contains(stem, "exactly one pair of parallel") || (strings.Contains(stem, "parallel top and bottom bases") && strings.Contains(stem, "not parallel")):
				if l, ok := pickExact("trapezoid"); ok {
					return l, true
				}
			case strings.Contains(stem, "4 equal sides") && strings.Contains(stem, "4 right"):
				if l, ok := pickExact("square"); ok {
					return l, true
				}
			case strings.Contains(stem, "tilt at 45 degrees") || (strings.Contains(stem, "still equal") && strings.Contains(stem, "still 90")):
				if l, ok := pickOpt("still a square"); ok {
					return l, true
				}
			case strings.Contains(stem, "4 right angles") && strings.Contains(stem, "opposite sides"):
				if l, ok := pickExact("rectangle"); ok {
					return l, true
				}
			case strings.Contains(stem, "4 equal sides") && strings.Contains(stem, "opposite sides parallel"):
				if l, ok := pickExact("rhombus"); ok {
					return l, true
				}
			case strings.Contains(stem, "two pairs of parallel sides") && strings.Contains(stem, "no right angles"):
				if l, ok := pickExact("parallelogram"); ok {
					return l, true
				}
			case strings.Contains(stem, "about squares and rectangles"):
				if l, ok := pickOpt("every square is also a rectangle"); ok {
					return l, true
				}
			case strings.Contains(stem, "about squares and rhombuses"):
				if l, ok := pickOpt("every square is also a rhombus"); ok {
					return l, true
				}
			case strings.Contains(stem, "about rectangles and parallelograms"):
				if l, ok := pickOpt("every rectangle is a parallelogram"); ok {
					return l, true
				}
			case strings.Contains(stem, "about rhombuses and parallelograms"):
				if l, ok := pickOpt("every rhombus is a parallelogram"); ok {
					return l, true
				}
			case strings.Contains(stem, "count as a rhombus"):
				if l, ok := pickOpt("all four sides of a square"); ok {
					return l, true
				}
			case strings.Contains(stem, "count as a rectangle"):
				if l, ok := pickOpt("all four corners are 90"); ok {
					return l, true
				}
			case strings.Contains(stem, "perpendicular adjacent sides"):
				if l, ok := pickExact("rectangle"); ok {
					return l, true
				}
			case strings.Contains(stem, "always has four equal side lengths"):
				if l, ok := pickExact("rhombus"); ok {
					return l, true
				}
			case strings.Contains(stem, "shared by every rectangle"):
				if l, ok := pickOpt("two pairs of parallel"); ok {
					return l, true
				}
			case strings.Contains(stem, "is every rectangle also a square"):
				if l, ok := pickOpt("adjacent sides"); ok {
					return l, true
				}
			case strings.Contains(stem, "is every rhombus also a square"):
				if l, ok := pickOpt("slanted angles"); ok {
					return l, true
				}
			case strings.Contains(stem, "is every parallelogram also a rectangle"):
				if l, ok := pickOpt("corners need not be 90"); ok {
					return l, true
				}
			case strings.Contains(stem, "is every parallelogram also a rhombus"):
				if l, ok := pickOpt("adjacent sides"); ok {
					return l, true
				}
			case strings.Contains(stem, "must its opposite sides"):
				if l, ok := pickOpt("every rhombus has parallel"); ok {
					return l, true
				}
				if l, ok := pickOpt("belongs to the parallelogram family"); ok {
					return l, true
				}
			case strings.Contains(stem, "both the rectangle family and the rhombus family"):
				if l, ok := pickExact("square"); ok {
					return l, true
				}
			case strings.Contains(stem, "not every rectangle is a square"):
				if l, ok := pickOpt("9 cm by 4 cm rectangle"); ok {
					return l, true
				}
			case strings.Contains(stem, "not every rhombus is a square"):
				if l, ok := pickOpt("60- and 120-degree"); ok {
					return l, true
				}
			case strings.Contains(stem, "not every parallelogram is a rectangle"):
				if l, ok := pickOpt("70-degree angles"); ok {
					return l, true
				}
			case strings.Contains(stem, "trapezoid differ from a parallelogram"):
				if l, ok := pickOpt("trapezoid has 1 parallel pair"); ok {
					return l, true
				}
			case strings.Contains(stem, "four 90-degree angles. which name always fits"):
				if l, ok := pickExact("rectangle"); ok {
					return l, true
				}
			case strings.Contains(stem, "every rectangle") && strings.Contains(stem, "not every rhombus"):
				if l, ok := pickOpt("four 90-degree right angles"); ok {
					return l, true
				}
			case strings.Contains(stem, "every rhombus") && strings.Contains(stem, "not every rectangle"):
				if l, ok := pickOpt("four equal side lengths"); ok {
					return l, true
				}
			case strings.Contains(stem, "can a trapezoid have a right angle"):
				if l, ok := pickOpt("one leg can meet both bases"); ok {
					return l, true
				}
			case strings.Contains(stem, "four equal sides and at least one 90-degree"):
				if l, ok := pickExact("square"); ok {
					return l, true
				}
			case strings.Contains(stem, "about squares and parallelograms"):
				if l, ok := pickOpt("every square is a parallelogram"); ok {
					return l, true
				}
			case strings.Contains(stem, "why is every rectangle also a parallelogram"):
				if l, ok := pickOpt("both opposite side pairs are parallel"); ok {
					return l, true
				}
			case strings.Contains(stem, "not every parallelogram is a rhombus"):
				if l, ok := pickOpt("9 cm by 4 cm parallelogram"); ok {
					return l, true
				}
			case strings.Contains(stem, "adjacent sides of 7 m and 7 m"):
				if l, ok := pickExact("square"); ok {
					return l, true
				}
			case strings.Contains(stem, "both a trapezoid") && strings.Contains(stem, "parallelogram"):
				if l, ok := pickOpt("1 parallel pair cannot also be 2 pairs"); ok {
					return l, true
				}
			case strings.Contains(stem, "guaranteed for every parallelogram"):
				if l, ok := pickOpt("opposite sides are equal and parallel"); ok {
					return l, true
				}
			case strings.Contains(stem, "parallelogram has one 90-degree corner"):
				if l, ok := pickOpt("all three must also be 90 degrees"); ok {
					return l, true
				}
			case strings.Contains(stem, "turns any rhombus into a square"):
				if l, ok := pickOpt("four 90-degree right angles"); ok {
					return l, true
				}
			}
		}
		if strings.Contains(low, "which number in this list is composite") {
			isComp := func(n int) bool {
				if n < 4 {
					return false
				}
				for d := 2; d*d <= n; d++ {
					if n%d == 0 {
						return true
					}
				}
				return false
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if v, verr := strconv.Atoi(strings.TrimSpace(om[2])); verr == nil && isComp(v) {
					return om[1], true
				}
			}
		}
		if strings.Contains(low, "only composite numbers") {
			isComp := func(n int) bool {
				if n < 4 {
					return false
				}
				for d := 2; d*d <= n; d++ {
					if n%d == 0 {
						return true
					}
				}
				return false
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				nums := vcNativeDigitsRe.FindAllString(om[2], -1)
				if len(nums) >= 2 {
					allComp := true
					for _, ns := range nums {
						if v, verr := strconv.Atoi(ns); verr != nil || !isComp(v) {
							allComp = false
							break
						}
					}
					if allComp {
						return om[1], true
					}
				}
			}
		}
		if (conceptID == "arith.factor.composite" || conceptID == "arith.factor.prime") && strings.Contains(low, "is ") && (strings.Contains(low, "prime or composite") || strings.Contains(low, "composite or prime")) {
			if nm := regexp.MustCompile(`is (\d+) (?:prime or composite|composite or prime)`).FindStringSubmatch(low); nm != nil {
				n, _ := strconv.Atoi(nm[1])
				isP := n >= 2
				for d := 2; d*d <= n; d++ {
					if n%d == 0 {
						isP = false
						break
					}
				}
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(strings.TrimSpace(om[2]))
					if isP {
						if ol == "prime" || (strings.HasPrefix(ol, "prime") && strings.Contains(ol, fmt.Sprintf("only 1 and %d", n))) {
							return om[1], true
						}
					} else if ol == "composite" {
						return om[1], true
					} else if fm := regexp.MustCompile(`(\d+)\s*x\s*(\d+)`).FindStringSubmatch(ol); fm != nil {
						f1, _ := strconv.Atoi(fm[1])
						f2, _ := strconv.Atoi(fm[2])
						if f1 > 1 && f2 > 1 && f1*f2 == n {
							return om[1], true
						}
					}
				}
			}
		}
		if conceptID == "arith.factor.composite" && strings.Contains(low, "factor pair proves") {
			if nm := regexp.MustCompile(`proves that (\d+) is a composite`).FindStringSubmatch(low); nm != nil {
				n, _ := strconv.Atoi(nm[1])
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(om[2])
					if fm := regexp.MustCompile(`(\d+)\s*x\s*(\d+)`).FindStringSubmatch(ol); fm != nil {
						f1, _ := strconv.Atoi(fm[1])
						f2, _ := strconv.Atoi(fm[2])
						if f1 > 1 && f2 > 1 && f1*f2 == n {
							return om[1], true
						}
					}
				}
			}
		}
		if conceptID == "arith.factor.composite" && strings.Contains(low, "what does that prove") && strings.Contains(low, "larger than") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if strings.Contains(ol, "is prime") && strings.Contains(ol, "only the factors") {
					return om[1], true
				}
			}
		}
		if conceptID == "arith.factor.composite" && strings.Contains(low, "stop checking") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if strings.Contains(ol, "prime") && strings.Contains(ol, "larger") {
					return om[1], true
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
		if m := vc2x2IsMultSelf.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[2])
			if e1 == nil && e2 == nil && b > 0 && a == b {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(om[2])
					if strings.HasPrefix(ol, "yes") && strings.Contains(ol, fmt.Sprintf("%d x 1 = %d", b, a)) {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2WhichMulRe.FindStringSubmatch(low); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n > 0 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if v, verr := strconv.Atoi(strings.TrimSpace(om[2])); verr == nil && v > 0 && v%n == 0 {
						return om[1], true
					}
				}
			}
		}
		if m := vc2x2SinceProdRe.FindStringSubmatch(low); m != nil {
			x, y := m[4], m[5]
			xi, _ := strconv.Atoi(x)
			yi, _ := strconv.Atoi(y)
			want := fmt.Sprintf("%s is a multiple of %s and %s is a factor of %s", x, y, y, x)
			if xi < yi {
				want = fmt.Sprintf("%s is a factor of %s and %s is a multiple of %s", x, y, y, x)
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.EqualFold(strings.TrimSpace(om[2]), want) {
					return om[1], true
				}
			}
		}
		if strings.Contains(low, "only a few factors yet endless positive multiples") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if strings.Contains(ol, "stay at or below") && strings.Contains(ol, "keep skip-counting upward") {
					return om[1], true
				}
			}
		}
		if strings.Contains(low, "which number in this list is prime") {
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
				if v, verr := strconv.Atoi(strings.TrimSpace(om[2])); verr == nil && isPrime(v) {
					return om[1], true
				}
			}
		}
		if m := vc2x2WhyNotPrime.FindStringSubmatch(low); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n > 3 {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					if mm := vcNativeMulDivRe.FindStringSubmatch(om[2]); mm != nil {
						a, e1 := strconv.Atoi(mm[1])
						b, e2 := strconv.Atoi(mm[3])
						if e1 == nil && e2 == nil && a > 1 && b > 1 && a*b == n {
							return om[1], true
						}
					}
				}
			}
		}
		if conceptID == "geo.basic.angles" {
			if m := regexp.MustCompile(`turns through (\d+)/(\d+) of a full 360-degree circle`).FindStringSubmatch(low); m != nil {
				num, _ := strconv.Atoi(m[1])
				den, _ := strconv.Atoi(m[2])
				if den > 0 && (360*num)%den == 0 {
					want := fmt.Sprintf("%d degrees", 360*num/den)
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if strings.EqualFold(strings.TrimSpace(om[2]), want) {
							return om[1], true
						}
					}
				}
			}
			if m := regexp.MustCompile(`turns through (\d+) one-degree angles`).FindStringSubmatch(low); m != nil {
				deg, _ := strconv.Atoi(m[1])
				if deg > 0 {
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if fm := regexp.MustCompile(`^(\d+)/(\d+)\s+of a full circle`).FindStringSubmatch(strings.ToLower(strings.TrimSpace(om[2]))); fm != nil {
							num, _ := strconv.Atoi(fm[1])
							den, _ := strconv.Atoi(fm[2])
							if den > 0 && num*360 == deg*den {
								return om[1], true
							}
						}
					}
				}
			}
			if strings.Contains(low, "type of angle") {
				want := ""
				if m := vc2x2DegRe.FindStringSubmatch(q); m != nil {
					if deg, err := strconv.Atoi(m[1]); err == nil && deg > 0 && deg <= 180 {
						switch {
						case deg < 90:
							want = "acute angle"
						case deg == 90:
							want = "right angle"
						case deg < 180:
							want = "obtuse angle"
						default:
							want = "straight angle"
						}
					}
				} else if strings.Contains(low, "half turn") || strings.Contains(low, "lies completely flat") {
					want = "straight angle"
				} else if strings.Contains(low, "quarter of a full turn") || strings.Contains(low, "quarter turn") {
					want = "right angle"
				}
				if want != "" {
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if strings.EqualFold(strings.TrimSpace(om[2]), want) {
							return om[1], true
						}
					}
				}
			} else if m := vc2x2DegRe.FindStringSubmatch(q); m != nil {
				// Angle-size reasoning: ray-length invariance keeps d; wider adds delta; closer subtracts delta.
				baseDeg, err := strconv.Atoi(m[1])
				if err == nil {
					wantVal := baseDeg
					if tm := regexp.MustCompile(`turns\s+(\d+)\s+degrees\s+(wider|closer)`).FindStringSubmatch(low); tm != nil {
						if delta, derr := strconv.Atoi(tm[1]); derr == nil {
							if tm[2] == "wider" {
								wantVal = baseDeg + delta
							} else {
								wantVal = baseDeg - delta
							}
						}
					}
					wantDeg := fmt.Sprintf("%d degrees", wantVal)
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						ol := strings.ToLower(strings.TrimSpace(om[2]))
						if ol == wantDeg {
							return om[1], true
						}
						if strings.Contains(ol, wantDeg) &&
							(strings.Contains(ol, "same measure") || strings.Contains(ol, "still ") ||
								strings.Contains(ol, "stays ") || strings.Contains(ol, "both corners measure") ||
								strings.Contains(ol, "both open to") || strings.Contains(ol, "remains ")) &&
							!strings.Contains(ol, "smaller") && !strings.Contains(ol, "larger") &&
							!strings.Contains(ol, "shrinks") && !strings.Contains(ol, "doubles") {
							return om[1], true
						}
					}
				}
			}
		}
		if conceptID == "geo.basic.points_lines" {
			stemLow := strings.SplitN(low, "\n", 2)[0]
			if strings.HasSuffix(stemLow, "which description can you be sure of?") {
				return vc2x2LinePair(q, stemLow)
			}
			if strings.HasSuffix(stemLow, "are the lines parallel?") || strings.HasSuffix(stemLow, "are they perpendicular?") {
				if letter, ok := vc2x2LineReason(q, stemLow); ok {
					return letter, true
				}
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if (strings.Contains(stemLow, "90-degree") || strings.Contains(stemLow, "square corner") || strings.Contains(stemLow, "sides of a square meet")) && strings.Contains(ol, "perpendicular") && !strings.Contains(ol, "not perpendicular") {
					return om[1], true
				}
				if strings.Contains(stemLow, "cross like an x") && !strings.Contains(stemLow, "90-degree") && strings.Contains(ol, "not perpendicular") {
					return om[1], true
				}
				if strings.Contains(stemLow, "are they perpendicular") && !strings.Contains(stemLow, "90") && (strings.Contains(ol, "not perpendicular") || strings.Contains(ol, "must form 90-degree")) {
					return om[1], true
				}
				if strings.Contains(stemLow, "tilt") && (strings.Contains(stemLow, "toward") || strings.Contains(stemLow, "closer")) && (strings.Contains(ol, "cross") || strings.Contains(ol, "meet")) && !strings.Contains(ol, "never") {
					return om[1], true
				}
				if strings.Contains(stemLow, "rectangular") && strings.Contains(stemLow, "parallel") && strings.Contains(ol, "top edge") && strings.Contains(ol, "bottom edge") {
					return om[1], true
				}
				if strings.Contains(stemLow, "rectangular") && strings.Contains(stemLow, "perpendicular") && ((strings.Contains(ol, "top edge") || strings.Contains(ol, "bottom edge")) && (strings.Contains(ol, "left edge") || strings.Contains(ol, "right edge"))) {
					return om[1], true
				}
				if (strings.Contains(stemLow, "same distance apart") || strings.Contains(stemLow, "equal distance apart") || strings.Contains(stemLow, "feet apart") || strings.Contains(stemLow, "never meet even when extended") || strings.Contains(stemLow, "never cross when extended")) && strings.Contains(ol, "parallel") {
					return om[1], true
				}
			}
		}
		if conceptID == "geo.basic.points_lines" && (strings.Contains(low, "which figure") || strings.Contains(low, "which geometric figure") || strings.Contains(low, "which basic geometric figure") || strings.Contains(low, "which of these figures") || strings.Contains(low, "models this")) {
			stemLow := strings.SplitN(low, "\n", 2)[0]
			want := ""
			if strings.Contains(stemLow, "never stops on either side") || strings.Contains(stemLow, "arrows pointing past both") || strings.Contains(stemLow, "forever in both directions") || strings.Contains(stemLow, "forever past both") || strings.Contains(stemLow, "arrowheads on both") || strings.Contains(stemLow, "0 endpoints") || strings.Contains(stemLow, "in either direction") {
				want = "line"
			} else if strings.Contains(stemLow, "without stopping") || strings.Contains(stemLow, "one endpoint") || strings.Contains(stemLow, "one direction") || strings.Contains(stemLow, "arrow only past") || strings.Contains(stemLow, "without ending") || strings.Contains(stemLow, "arrow at one end") {
				want = "ray"
			} else if (strings.Contains(stemLow, "starts at") && strings.Contains(stemLow, "ends at")) || strings.Contains(stemLow, "stops at both") || strings.Contains(stemLow, "connects corner") || (strings.Contains(stemLow, "begins at") && strings.Contains(stemLow, "stops at")) || strings.Contains(stemLow, "without sticking out past either") || strings.Contains(stemLow, "definite length") {
				want = "line segment"
			} else if strings.Contains(stemLow, "exact location") || strings.Contains(stemLow, "single spot") || strings.Contains(stemLow, "exact corner") || strings.Contains(stemLow, "exact center") || strings.Contains(stemLow, "labeled vertex") || strings.Contains(stemLow, "zero length") {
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
					if strings.EqualFold(strings.TrimSpace(om[2]), want) {
						return om[1], true
					}
				}
			}
		}
		if conceptID == "geo.basic.points_lines" && strings.Contains(low, "endpoints") {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				ol := strings.ToLower(om[2])
				if (strings.Contains(ol, "beam has 1 endpoint") && strings.Contains(ol, "plank has 2 endpoints")) ||
					(strings.Contains(ol, "ray has 1 endpoint") && strings.Contains(ol, "segment has 2 endpoints")) ||
					(strings.Contains(ol, "line has 0 endpoints") && strings.Contains(ol, "ray has 1 endpoint")) ||
					(strings.Contains(ol, "line has 0 endpoints") && strings.Contains(ol, "segment has 2 endpoints")) {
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

	if conceptID == "arith.div.long" {
		if m := vcNativeMulDivRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil && b > 0 && a%b == 0 {
				return strconv.Itoa(a / b), true
			}
		}
		if nums := vcNativeDigitsRe.FindAllString(low, -1); len(nums) == 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil {
				if b > a {
					a, b = b, a
				}
				if b > 0 && a%b == 0 {
					return strconv.Itoa(a / b), true
				}
			}
		}
	}
	if conceptID == "arith.dec.intro" {
		if m := regexp.MustCompile(`write\s+(\d+)\.(\d+)\s+as a mixed number`).FindStringSubmatch(low); m != nil {
			w := m[1]
			fracDigits := m[2]
			den := 10
			if len(fracDigits) == 2 {
				den = 100
			}
			num, err := strconv.Atoi(fracDigits)
			if err == nil {
				return fmt.Sprintf("%s %d/%d", w, num, den), true
			}
		}
		if m := regexp.MustCompile(`write\s+0\.(\d+)\s+as a fraction`).FindStringSubmatch(low); m != nil {
			fracDigits := m[1]
			den := 10
			if len(fracDigits) == 2 {
				den = 100
			}
			num, err := strconv.Atoi(fracDigits)
			if err == nil {
				return fmt.Sprintf("%d/%d", num, den), true
			}
		}
		if m := regexp.MustCompile(`write\s+(?:\\\(|[$])\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*(?:\\\)|[$])\s+as a decimal`).FindStringSubmatch(low); m != nil {
			w, _ := strconv.Atoi(m[1])
			num, _ := strconv.Atoi(m[2])
			den, _ := strconv.Atoi(m[3])
			if den == 100 {
				return fmt.Sprintf("%d.%02d", w, num), true
			}
			return fmt.Sprintf("%d.%d", w, num), true
		}
		if m := regexp.MustCompile(`write\s+(?:\\\(|[$])\s*\\frac\{(\d+)\}\{(\d+)\}\s*(?:\\\)|[$])\s+as a decimal`).FindStringSubmatch(low); m != nil {
			num, _ := strconv.Atoi(m[1])
			den, _ := strconv.Atoi(m[2])
			if den == 100 {
				return fmt.Sprintf("0.%02d", num), true
			}
			return fmt.Sprintf("0.%d", num), true
		}
		if m := regexp.MustCompile(`tick\s+(\d+)\s+past\s+(\d+)\?`).FindStringSubmatch(low); m != nil {
			return fmt.Sprintf("%s.%s", m[2], m[1]), true
		}
		if m := regexp.MustCompile(`(\d+)\s+steps?\s+past\s+(\d+)\.(\d+)\?`).FindStringSubmatch(low); m != nil {
			return fmt.Sprintf("%s.%s%s", m[2], m[3], m[1]), true
		}
		if m := regexp.MustCompile(`how many hundredths equal 0\.(\d+)\?`).FindStringSubmatch(low); m != nil {
			t, _ := strconv.Atoi(m[1])
			return strconv.Itoa(t * 10), true
		}
		if m := regexp.MustCompile(`how many tenths equal 0\.(\d+)0\?`).FindStringSubmatch(low); m != nil {
			return m[1], true
		}
	}
	if conceptID == "arith.dec.compare" {
		stem := strings.SplitN(low, "\n", 2)[0]
		decs := regexp.MustCompile(`\d+\.\d+`).FindAllString(stem, -1)
		if len(decs) >= 2 {
			a, e1 := strconv.ParseFloat(decs[0], 64)
			b, e2 := strconv.ParseFloat(decs[1], 64)
			if e1 == nil && e2 == nil {
				sym := "="
				if a-b > 1e-9 {
					sym = ">"
				} else if a-b < -1e-9 {
					sym = "<"
				}
				if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
						if strings.Contains(om[2], "("+sym+")") {
							return om[1], true
						}
					}
				}
				return sym, true
			}
		}
	}
	if conceptID == "geo.quad.perimeter" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		switch {
		case strings.Contains(low, "square") && len(nums) >= 1:
			s, _ := strconv.Atoi(nums[0])
			return strconv.Itoa(4 * s), true
		case strings.Contains(low, "what is its width") && len(nums) >= 2:
			p, _ := strconv.Atoi(nums[0])
			l, _ := strconv.Atoi(nums[1])
			return strconv.Itoa((p - 2*l) / 2), true
		case strings.Contains(low, "rectangular") && len(nums) >= 2:
			l, _ := strconv.Atoi(nums[0])
			w, _ := strconv.Atoi(nums[1])
			return strconv.Itoa(2 * (l + w)), true
		case strings.Contains(low, "side lengths") && len(nums) >= 3:
			sum := 0
			for _, ns := range nums {
				v, _ := strconv.Atoi(ns)
				sum += v
			}
			return strconv.Itoa(sum), true
		}
	}
	if conceptID == "geo.quad.area" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		switch {
		case strings.Contains(low, "l-shaped") && len(nums) >= 4:
			topW, _ := strconv.Atoi(nums[0])
			leftH, _ := strconv.Atoi(nums[1])
			botW, _ := strconv.Atoi(nums[2])
			rightH, _ := strconv.Atoi(nums[3])
			return strconv.Itoa(topW*leftH + (botW-topW)*rightH), true
		case strings.Contains(low, "both have a perimeter of") && len(nums) >= 5:
			l1, _ := strconv.Atoi(nums[1])
			w1, _ := strconv.Atoi(nums[2])
			l2, _ := strconv.Atoi(nums[3])
			w2, _ := strconv.Atoi(nums[4])
			d := l1*w1 - l2*w2
			if d < 0 {
				d = -d
			}
			return strconv.Itoa(d), true
		case strings.Contains(low, "both have an area of") && len(nums) >= 5:
			l1, _ := strconv.Atoi(nums[1])
			w1, _ := strconv.Atoi(nums[2])
			l2, _ := strconv.Atoi(nums[3])
			w2, _ := strconv.Atoi(nums[4])
			d := 2*(l1+w1) - 2*(l2+w2)
			if d < 0 {
				d = -d
			}
			return strconv.Itoa(d), true
		case strings.Contains(low, "square") && strings.Contains(low, "side length") && len(nums) >= 1:
			s, _ := strconv.Atoi(nums[0])
			return strconv.Itoa(s * s), true
		case strings.Contains(low, "what is its width") && len(nums) >= 2:
			area, _ := strconv.Atoi(nums[0])
			l, _ := strconv.Atoi(nums[1])
			if l > 0 {
				return strconv.Itoa(area / l), true
			}
		case strings.Contains(low, "rectangular") && len(nums) >= 2:
			l, _ := strconv.Atoi(nums[0])
			w, _ := strconv.Atoi(nums[1])
			return strconv.Itoa(l * w), true
		}
	}
	if conceptID == "geo.transform.symmetry" {
		if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
			stem := strings.SplitN(low, "\n", 2)[0]
			pickSym := func(subs ...string) (string, bool) {
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					ol := strings.ToLower(om[2])
					ok := true
					for _, sub := range subs {
						if !strings.Contains(ol, sub) {
							ok = false
							break
						}
					}
					if ok {
						return om[1], true
					}
				}
				return "", false
			}
			switch {
			case strings.Contains(stem, "rectangle") && !strings.Contains(stem, "neither a rectangle"):
				if l, ok := pickSym("midpoints of"); ok {
					return l, true
				}
			case strings.Contains(stem, "rhombus") && !strings.Contains(stem, "neither a rectangle"):
				if l, ok := pickSym("diagonal"); ok {
					return l, true
				}
			case strings.Contains(stem, "exactly two equal sides"):
				if l, ok := pickSym("corner between"); ok {
					return l, true
				}
				if l, ok := pickSym("between the two"); ok {
					return l, true
				}
			case strings.Contains(stem, "parallelogram"):
				if l, ok := pickSym("none"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter t"):
				if l, ok := pickSym("center of the stem", "crossbar"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter v"):
				if l, ok := pickSym("halfway between the two arms"); ok {
					return l, true
				}
				if l, ok := pickSym("point between its arms"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter m"):
				if l, ok := pickSym("center valley"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter w"):
				if l, ok := pickSym("center peak"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter y"):
				if l, ok := pickSym("along the stem", "halfway"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter c"):
				if l, ok := pickSym("back curve midpoint"); ok {
					return l, true
				}
				if l, ok := pickSym("midpoint of the curved back"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter d"):
				if l, ok := pickSym("spine midpoint"); ok {
					return l, true
				}
				if l, ok := pickSym("midpoint of the straight spine"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter e"):
				if l, ok := pickSym("middle bar"); ok {
					return l, true
				}
				if l, ok := pickSym("along the center bar"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter u"):
				if l, ok := pickSym("curve midpoint"); ok {
					return l, true
				}
				if l, ok := pickSym("midpoint of the curved bend"); ok {
					return l, true
				}
			case strings.Contains(stem, "capital letter n") || strings.Contains(stem, "capital letter f") || strings.Contains(stem, "capital letter z"):
				if l, ok := pickSym("no single fold line"); ok {
					return l, true
				}
			}
		} else {
			switch {
			case strings.Contains(low, "equilateral triangle"):
				return "3", true
			case strings.Contains(low, "plus sign") || strings.Contains(low, "four-leaf clover"):
				return "4", true
			case strings.Contains(low, "square") && !strings.Contains(low, "non-square"):
				return "4", true
			case strings.Contains(low, "regular pentagon") || strings.Contains(low, "five-pointed star"):
				return "5", true
			case strings.Contains(low, "regular hexagon") || strings.Contains(low, "six-pointed star"):
				return "6", true
			case strings.Contains(low, "regular heptagon"):
				return "7", true
			case strings.Contains(low, "regular octagon"):
				return "8", true
			case strings.Contains(low, "regular nonagon"):
				return "9", true
			case strings.Contains(low, "regular decagon"):
				return "10", true
			case strings.Contains(low, "regular hendecagon"):
				return "11", true
			case strings.Contains(low, "regular dodecagon"):
				return "12", true
			case strings.Contains(low, "non-square rectangle") || strings.Contains(low, "non-square rhombus") || strings.Contains(low, "bowtie outline") || strings.Contains(low, "stadium shape") || strings.Contains(low, "oval outline"):
				return "2", true
			case strings.Contains(low, "isosceles triangle") || strings.Contains(low, "isosceles trapezoid") || strings.Contains(low, "kite") || strings.Contains(low, "semicircle") || strings.Contains(low, "arrow sign") || strings.Contains(low, "heart outline") || strings.Contains(low, "crescent moon") || strings.Contains(low, "teardrop outline"):
				return "1", true
			case strings.Contains(low, "scalene triangle") || strings.Contains(low, "parallelogram") || strings.Contains(low, "pinwheel outline"):
				return "0", true
			case strings.Contains(low, "letter h") || strings.Contains(low, "letter i") || strings.Contains(low, "letter x") || strings.Contains(low, "letter o"):
				return "2", true
			case strings.Contains(low, "letter a") || strings.Contains(low, "letter b") || strings.Contains(low, "letter c") || strings.Contains(low, "letter d") || strings.Contains(low, "letter e") || strings.Contains(low, "letter k") || strings.Contains(low, "letter m") || strings.Contains(low, "letter t") || strings.Contains(low, "letter u") || strings.Contains(low, "letter v") || strings.Contains(low, "letter w") || strings.Contains(low, "letter y"):
				return "1", true
			case strings.Contains(low, "letter n") || strings.Contains(low, "letter z") || strings.Contains(low, "letter f") || strings.Contains(low, "letter s") || strings.Contains(low, "letter p") || strings.Contains(low, "letter q") || strings.Contains(low, "letter r") || strings.Contains(low, "letter l") || strings.Contains(low, "letter j") || strings.Contains(low, "letter g"):
				return "0", true
			}
		}
	}
	if conceptID == "frac.mixed.convert" {
		if m := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`).FindStringSubmatch(rawQuestion); m != nil && strings.Contains(low, "improper") {
			w, _ := strconv.Atoi(m[1])
			n, _ := strconv.Atoi(m[2])
			d, _ := strconv.Atoi(m[3])
			if d > 0 {
				return fmt.Sprintf("%d/%d", w*d+n, d), true
			}
		}
		if m := vc2x2FracOneRe.FindStringSubmatch(rawQuestion); m != nil && strings.Contains(low, "mixed number") {
			n, _ := strconv.Atoi(m[1])
			d, _ := strconv.Atoi(m[2])
			if d > 0 {
				return fmt.Sprintf("%d %d/%d", n/d, n%d, d), true
			}
		}
	}
	if conceptID == "arith.div.remainder" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			if b > 0 {
				return strconv.Itoa(a % b), true
			}
		}
	}
	if conceptID == "arith.div.interpret_remainder" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if len(nums) >= 2 {
			total, _ := strconv.Atoi(nums[0])
			per, _ := strconv.Atoi(nums[1])
			if per > 0 {
				if strings.Contains(low, "left over") {
					return strconv.Itoa(total % per), true
				}
				if strings.Contains(low, "needed to hold all") || strings.Contains(low, "needed for everyone") || strings.Contains(low, "needed to fit every") {
					return strconv.Itoa((total + per - 1) / per), true
				}
				return strconv.Itoa(total / per), true
			}
		}
	}
	if conceptID == "arith.div.partial_quotients" {
		nums := vcNativeDigitsRe.FindAllString(low, -1)
		if strings.Contains(low, "left to divide") && len(nums) >= 3 {
			dividend, _ := strconv.Atoi(nums[0])
			if len(nums) >= 4 {
				chunk, _ := strconv.Atoi(nums[3])
				return strconv.Itoa(dividend - chunk), true
			}
			groups, _ := strconv.Atoi(nums[1])
			per, _ := strconv.Atoi(nums[2])
			return strconv.Itoa(dividend - groups*per), true
		}
		if len(nums) >= 2 {
			dividend, _ := strconv.Atoi(nums[0])
			divisor, _ := strconv.Atoi(nums[1])
			if divisor > 0 {
				if strings.Contains(low, "remainder") {
					return strconv.Itoa(dividend % divisor), true
				}
				return strconv.Itoa(dividend / divisor), true
			}
		}
	}
	if conceptID == "arith.div.long" {
		cleanComma := strings.ReplaceAll(low, ",", "")
		nums := vcNativeDigitsRe.FindAllString(cleanComma, -1)
		if len(nums) >= 2 {
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			if b > 0 {
				if strings.Contains(low, "using the letter r") {
					return fmt.Sprintf("%d R %d", a/b, a%b), true
				}
				return strconv.Itoa(a / b), true
			}
		}
	}
	if conceptID == "arith.ops.fact_families" {
		if strings.Contains(q, "\nA)") || strings.Contains(q, "\n\nA)") {
			stem := strings.SplitN(low, "\n", 2)[0]
			nums := vcNativeDigitsRe.FindAllString(stem, -1)
			if len(nums) >= 3 {
				a, _ := strconv.Atoi(nums[0])
				b, _ := strconv.Atoi(nums[1])
				prod, _ := strconv.Atoi(nums[2])
				for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
					onums := vcNativeDigitsRe.FindAllString(om[2], -1)
					if len(onums) == 3 {
						x, _ := strconv.Atoi(onums[0])
						y, _ := strconv.Atoi(onums[1])
						z, _ := strconv.Atoi(onums[2])
						if strings.Contains(om[2], "÷") {
							if x == prod && ((y == a && z == b) || (y == b && z == a)) {
								return om[1], true
							}
						} else if (x == b && y == a && z == prod) || (x == a && y == b && z == prod) {
							return om[1], true
						}
					}
				}
			}
		} else {
			nums := vcNativeDigitsRe.FindAllString(low, -1)
			if len(nums) >= 2 {
				prod, _ := strconv.Atoi(nums[0])
				f, _ := strconv.Atoi(nums[1])
				if f > 0 && prod%f == 0 {
					return strconv.Itoa(prod / f), true
				}
			}
		}
	}
	if conceptID == "arith.money.change" {
		stem := strings.SplitN(rawQuestion, "\n", 2)[0]
		dollarMatches := regexp.MustCompile(`\$(\d+)\.(\d{2})`).FindAllStringSubmatch(stem, -1)
		if len(dollarMatches) >= 2 {
			toCents := func(m []string) int {
				d, _ := strconv.Atoi(m[1])
				c, _ := strconv.Atoi(m[2])
				return d*100 + c
			}
			paid := toCents(dollarMatches[len(dollarMatches)-1])
			cost := 0
			for i := 0; i < len(dollarMatches)-1; i++ {
				cost += toCents(dollarMatches[i])
			}
			change := paid - cost
			if strings.Contains(low, "in cents") || strings.Contains(low, "in total cents") {
				return strconv.Itoa(change), true
			}
			want := fmt.Sprintf("$%d.%02d", change/100, change%100)
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				if strings.Contains(strings.ReplaceAll(om[2], `\$`, "$"), want) {
					return om[1], true
				}
			}
		}
	}
	if conceptID == "frac.add.same" || conceptID == "frac.sub.same" {
		frMatches := vc2x2FracOneRe.FindAllStringSubmatch(rawQuestion, -1)
		if len(frMatches) >= 2 {
			d, errD := strconv.Atoi(frMatches[0][2])
			allSameDen := errD == nil && d > 0
			nums := make([]int, len(frMatches))
			for i, fm := range frMatches {
				n, e1 := strconv.Atoi(fm[1])
				di, e2 := strconv.Atoi(fm[2])
				if e1 != nil || e2 != nil || di != d {
					allSameDen = false
					break
				}
				nums[i] = n
			}
			if allSameDen {
				var res int
				switch {
				case conceptID == "frac.add.same" && strings.Contains(low, "decomposition"):
					res = nums[0]
					for _, p := range nums[1:] {
						res -= p
					}
				case conceptID == "frac.add.same" && strings.Contains(low, "more "):
					// Missing-part word problem: total - known.
					res = nums[0] - nums[1]
					if res < 0 {
						res = nums[1] - nums[0]
					}
				case conceptID == "frac.add.same":
					res = nums[0] + nums[1]
				default:
					// frac.sub.same (direct, take-away or comparison): larger - smaller.
					res = nums[0] - nums[1]
					if res < 0 {
						res = nums[1] - nums[0]
					}
				}
				if res >= 0 {
					if res == 0 {
						return "0", true
					}
					if res%d == 0 {
						return strconv.Itoa(res / d), true
					}
					return fmt.Sprintf("%d/%d", res, d), true
				}
			}
		}
	}
	if conceptID == "frac.mult.whole" {
		frMatches := vc2x2FracOneRe.FindAllStringSubmatch(rawQuestion, -1)
		if len(frMatches) == 2 && (strings.Contains(low, "question mark") || strings.Contains(low, "missing whole number")) {
			// Supports all 3 orientations: n/d = ? x 1/d, n/d = 1/d x ? and ? x 1/d = n/d.
			n1, e1 := strconv.Atoi(frMatches[0][1])
			d1, e2 := strconv.Atoi(frMatches[0][2])
			n2, e3 := strconv.Atoi(frMatches[1][1])
			d2, e4 := strconv.Atoi(frMatches[1][2])
			if e1 == nil && e2 == nil && e3 == nil && e4 == nil && d1 == d2 {
				if n2 == 1 && n1 > 0 {
					return strconv.Itoa(n1), true
				}
				if n1 == 1 && n2 > 0 {
					return strconv.Itoa(n2), true
				}
			}
		}
		if len(frMatches) == 1 {
			n, e1 := strconv.Atoi(frMatches[0][1])
			d, e2 := strconv.Atoi(frMatches[0][2])
			stripped := vc2x2FracOneRe.ReplaceAllString(rawQuestion, " ")
			ints := vcNativeDigitsRe.FindAllString(stripped, -1)
			if e1 == nil && e2 == nil && d > 0 && len(ints) == 1 {
				w, e3 := strconv.Atoi(ints[0])
				if e3 == nil && w > 0 {
					prod := w * n
					if prod%d == 0 {
						return strconv.Itoa(prod / d), true
					}
					return fmt.Sprintf("%d/%d", prod, d), true
				}
			}
		}
	}
	if conceptID == "frac.mixed.add" || conceptID == "frac.mixed.sub" {
		if m := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*([+\-])\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`).FindStringSubmatch(rawQuestion); m != nil {
			w1, e1 := strconv.Atoi(m[1])
			n1, e2 := strconv.Atoi(m[2])
			d1, e3 := strconv.Atoi(m[3])
			w2, e4 := strconv.Atoi(m[5])
			n2, e5 := strconv.Atoi(m[6])
			d2, e6 := strconv.Atoi(m[7])
			if e1 == nil && e2 == nil && e3 == nil && e4 == nil && e5 == nil && e6 == nil && d1 > 0 && d1 == d2 {
				tot := (w1*d1 + n1) + (w2*d1 + n2)
				if m[4] == "-" {
					tot = (w1*d1 + n1) - (w2*d1 + n2)
				}
				if tot > 0 {
					w, r := tot/d1, tot%d1
					if r == 0 {
						return strconv.Itoa(w), true
					}
					if w == 0 {
						return fmt.Sprintf("%d/%d", r, d1), true
					}
					return fmt.Sprintf("%d %d/%d", w, r, d1), true
				}
			}
		}
	}
	if conceptID == "arith.mult.triple" {
		if m := vcNativeMulDivRe.FindStringSubmatch(low); m != nil {
			a, e1 := strconv.Atoi(m[1])
			b, e2 := strconv.Atoi(m[3])
			if e1 == nil && e2 == nil {
				return strconv.Itoa(a * b), true
			}
		}
		if nums := vcNativeDigitsRe.FindAllString(low, -1); len(nums) == 2 {
			a, e1 := strconv.Atoi(nums[0])
			b, e2 := strconv.Atoi(nums[1])
			if e1 == nil && e2 == nil {
				return strconv.Itoa(a * b), true
			}
		}
	}

	if ans, ok := vcPureSolve(conceptID, rawQuestion); ok {
		return ans, true
	}

	// Fraction comparison KP 2 MC: valid reasoning & whole-size dependence.
	if conceptID == "frac.ops.compare" && vcNativeOptionRe.MatchString(q) {
		stem := strings.SplitN(low, "\n", 2)[0]
		opts := vcNativeOptionRe.FindAllStringSubmatch(q, -1)
		if strings.Contains(stem, "not given") || strings.Contains(stem, "unknown") || strings.Contains(stem, "neither ") {
			for _, om := range opts {
				if strings.Contains(strings.ToLower(om[2]), "cannot tell") {
					return strings.TrimSpace(om[2]), true
				}
			}
		}
		if strings.Contains(stem, "valid reason comparing") {
			// Evaluate the two fractions mathematically: filter to the true comparison
			// symbol first, then reject flawed arithmetic/misconception justifications.
			fracRe := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
			fms := fracRe.FindAllStringSubmatch(q, 2)
			if len(fms) == 2 {
				n1, _ := strconv.Atoi(fms[0][1])
				d1, _ := strconv.Atoi(fms[0][2])
				n2, _ := strconv.Atoi(fms[1][1])
				d2, _ := strconv.Atoi(fms[1][2])
				wantSym := "="
				if n1*d2 < n2*d1 {
					wantSym = "<"
				} else if n1*d2 > n2*d1 {
					wantSym = ">"
				}
				prefix := fmt.Sprintf("%d/%d %s %d/%d because ", n1, d1, wantSym, n2, d2)
				flawedClues := []string{
					" + ", " plus ", "adding ", "minus ", "multiples of",
					"only the top", "keeps part size equal", "1 piece under 1 whole",
					"one twelfth is the same size as one sixth", "one hundredth is the same size as one tenth",
					"leave 3 pieces", "lies under 1/2", "regardless of",
					"for every numerator", "on bottom", "in the denominators",
				}
				for _, om := range opts {
					txt := strings.TrimSpace(om[2])
					ol := strings.ToLower(txt)
					if !strings.HasPrefix(ol, prefix) {
						continue
					}
					reason := strings.TrimPrefix(ol, prefix)
					isFlawed := false
					for _, clue := range flawedClues {
						if strings.Contains(reason, clue) {
							isFlawed = true
							break
						}
					}
					if !isFlawed {
						return txt, true
					}
				}
			}
		}
		// Known different wholes: "<NameA> ... n1/d1 of a(n) W1-... and <NameB> ... n2/d2 of a(n) W2-..."
		wsRe := regexp.MustCompile(`^([a-z]+)\b.*?(\d+)/(\d+) of an? (\d+)-.*? and ([a-z]+)\b.*?(\d+)/(\d+) of an? (\d+)-`)
		if wm := wsRe.FindStringSubmatch(stem); wm != nil {
			nameA := wm[1]
			n1, _ := strconv.Atoi(wm[2])
			d1, _ := strconv.Atoi(wm[3])
			w1, _ := strconv.Atoi(wm[4])
			nameB := wm[5]
			n2, _ := strconv.Atoi(wm[6])
			d2, _ := strconv.Atoi(wm[7])
			w2, _ := strconv.Atoi(wm[8])
			if d1 > 0 && d2 > 0 {
				aAmt := (n1 * w1) / d1
				bAmt := (n2 * w2) / d2
				for _, om := range opts {
					ol := strings.ToLower(om[2])
					if aAmt > bAmt && strings.HasPrefix(ol, nameA+" ") {
						return strings.TrimSpace(om[2]), true
					}
					if bAmt > aAmt && strings.HasPrefix(ol, nameB+" ") {
						return strings.TrimSpace(om[2]), true
					}
					if aAmt == bAmt && strings.Contains(ol, "both amounts are equal") {
						return strings.TrimSpace(om[2]), true
					}
				}
			}
		}
	}

	// Fraction comparison ("Compare: \frac{a}{b} \_\_ \frac{c}{d} (enter <, = or >)").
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

	// Equivalent fractions (scale-up, scale-down smaller denominator or target numerator).
	if conceptID == "frac.basics.equivalent" || strings.Contains(low, "with denominator") || strings.Contains(low, "smaller denominator") || strings.Contains(low, "that has numerator") {
		fm := vc2x2FracOneRe.FindStringSubmatch(q)
		if fm != nil {
			n, e1 := strconv.Atoi(fm[1])
			d, e2 := strconv.Atoi(fm[2])
			if e1 == nil && e2 == nil && d > 0 {
				if dm := vc2x2EquivDenRe.FindStringSubmatch(low); dm != nil {
					td, e3 := strconv.Atoi(dm[1])
					if e3 == nil && td > 0 {
						if td%d == 0 {
							return fmt.Sprintf("%d/%d", n*(td/d), td), true
						}
						if d%td == 0 && n%(d/td) == 0 {
							return fmt.Sprintf("%d/%d", n/(d/td), td), true
						}
					}
				}
				if nm := vc2x2EquivNumRe.FindStringSubmatch(low); nm != nil {
					tn, e3 := strconv.Atoi(nm[1])
					if e3 == nil && n > 0 && tn%n == 0 {
						return fmt.Sprintf("%d/%d", tn, d*(tn/n)), true
					}
				}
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
							if ol == wantSub {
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
		hasBorrow := false
		for x, y := a, b; x > 0 || y > 0; x, y = x/10, y/10 {
			if (x % 10) < (y % 10) {
				hasBorrow = true
				break
			}
		}
		if a > b && b > 0 && hasBorrow {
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
		// Trigger forgot-to-reduce-tens-after-borrowing (+10) ONLY when ones borrow is required.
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
	Code                   string   `json:"code"`
	Label                  string   `json:"label"`
	Days                   int      `json:"days,omitempty"` // 0 defaults to 5 school days
	HolidayAfterDay        int      `json:"holiday_after_day,omitempty"`
	HolidayGapDays         int      `json:"holiday_gap_days,omitempty"`
	IncludeCarelessProfile bool     `json:"include_careless_profile,omitempty"`
	MaxTasksPerDay         int      `json:"max_tasks_per_day"`
	DailyItemBudget        int      `json:"daily_item_budget"` // 0 = task-count capped only (Experiments A/C)
	PlacementGoals         []string `json:"placement_goals"`
}

type vc2x2LearnerMetrics struct {
	Alias                         string         `json:"alias"`
	Profile                       string         `json:"profile"`
	Incomplete                    bool           `json:"incomplete"`
	DiagProbes                    int            `json:"diag_probes"`
	PostDiagItems                 int            `json:"post_diag_items"`
	TotalSubmittedItems           int            `json:"total_submitted_items"`
	EarnedXP                      int            `json:"earned_xp"`
	SubByDay                      []int          `json:"submissions_by_day"`
	LessonsCompleted              int            `json:"lessons_completed"`
	QuizzesCompleted              int            `json:"quizzes_completed"`
	ReviewsCompleted              int            `json:"reviews_completed"`
	PostHolidayLessonsCompleted   int            `json:"post_holiday_lessons_completed,omitempty"`
	PostHolidayReviewsCompleted   int            `json:"post_holiday_reviews_completed,omitempty"`
	CarelessSlipsTriggered        int            `json:"careless_slips_triggered,omitempty"`
	IndependentChecks             int            `json:"independent_checks_total"`
	UnseenCorrectIndChecks        int            `json:"unseen_correct_ind_checks"`
	RepeatedPromptIndChecks       int            `json:"repeated_prompt_ind_checks"`
	FirstUsefulTask               string         `json:"first_useful_task,omitempty"`
	FirstIndDay                   int            `json:"first_ind_day"`
	FirstIndItem                  int            `json:"first_ind_item"`
	RepeatAfterPerfectFriction    int            `json:"repeat_after_perfect_friction"`
	ConsecutiveRepeatAfterPerfect int            `json:"consecutive_repeat_after_perfect"`
	FrictionSameDay               int            `json:"friction_same_day"`
	FrictionSpacedDays            int            `json:"friction_spaced_days"`
	FrictionAlreadyMastered       int            `json:"friction_already_mastered"`
	FrictionBuildingMastery       int            `json:"friction_building_mastery"`
	RepeatedConcepts              map[string]int `json:"repeat_after_perfect_by_concept"`
	WeaknessErrorCounts           map[string]int `json:"weakness_error_counts,omitempty"`
	KnownMaterialItems            int            `json:"known_material_items"`
	WeaknessesInstructed          []string       `json:"weaknesses_instructed"`
	WeaknessesUnreached           []string       `json:"weaknesses_unreached"`
	UnseenCorrectAfterInst        int            `json:"unseen_correct_ind_after_instruction"`
	TargetSkillUnseenIndChecks    map[string]int `json:"target_skill_unseen_ind_checks"`
	MasteredConceptsCount         int            `json:"mastered_concepts_count"`
	UnsupportedCount              int            `json:"unsupported_count"`
	UnsupportedPrompts            []string       `json:"unsupported_prompts,omitempty"`
	Detours                       []string       `json:"detours"`
	ReportReopenExactParity       bool           `json:"report_reopen_exact_parity"`
	ReportNextConsistent          bool           `json:"report_next_consistent"`
	ReportZeroInflatedStatus      bool           `json:"report_zero_inflated_status"`
	DemonstratedOrRetainedCount   int            `json:"demonstrated_or_retained_count"`
	RetainedCount                 int            `json:"retained_count"`
	ReportedDemonstrated          []string       `json:"reported_demonstrated_topics"`
	ReportedRetained              []string       `json:"reported_retained_topics"`
	MaxReviewDueDays              float64        `json:"max_review_due_days"`
	MaxEarlyReviewDueDays         float64        `json:"max_early_review_due_days"`
	WeeklyNext                    string         `json:"weekly_next"`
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
		alias            string
		profile          string
		weaknesses       map[string]bool
		carelessD2       bool
		carelessEveryNth int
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
	if cfg.IncludeCarelessProfile {
		specs = append(specs, learnerSpec{
			alias:            "Learner 4",
			profile:          "Student D: Capable but Careless (on-level fluency with isolated single-item typos)",
			weaknesses:       map[string]bool{},
			carelessEveryNth: 14,
		})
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

	totalDays := cfg.Days
	if totalDays <= 0 {
		totalDays = 5
	}
	diagProbes := make([]int, len(specs))
	subByDay := make([][]int, len(specs))
	for i := range subByDay {
		subByDay[i] = make([]int, totalDays)
	}
	totalPostDiagItems := make([]int, len(specs))
	lessonsCompleted := make([]int, len(specs))
	quizzesCompleted := make([]int, len(specs))
	reviewsCompleted := make([]int, len(specs))
	postHolidayLessons := make([]int, len(specs))
	postHolidayReviews := make([]int, len(specs))
	carelessSlipsTriggered := make([]int, len(specs))
	lastCarelessConcept := make([]string, len(specs))
	lastCarelessAtItem := make([]int, len(specs))
	indChecks := make([]int, len(specs))
	unseenCorrectInd := make([]int, len(specs))
	repeatedPromptInd := make([]int, len(specs))
	firstUsefulTask := make([]string, len(specs))
	firstIndDay := make([]int, len(specs))
	firstIndItem := make([]int, len(specs))
	repeatedAfterPerfect := make([]int, len(specs))
	consecutiveRepeatAfterPerfect := make([]int, len(specs))
	frictionSameDay := make([]int, len(specs))
	frictionSpacedDays := make([]int, len(specs))
	frictionAlreadyMastered := make([]int, len(specs))
	frictionBuildingMastery := make([]int, len(specs))
	lastTaskKind := make([]string, len(specs))
	lastTaskCID := make([]string, len(specs))
	repeatedByConcept := make([]map[string]int, len(specs))
	lastSittingPerfect := make([]map[string]bool, len(specs))
	lastSittingDay := make([]map[string]int, len(specs))
	knownMaterialItems := make([]int, len(specs))
	instructedConcepts := make([]map[string]bool, len(specs))
	unseenCorrectAfterInst := make([]int, len(specs))
	targetSkillUnseenInd := make([]map[string]int, len(specs))
	seenNonIndPrompts := make([]map[string]map[string]bool, len(specs))
	unsupportedCount := make([]int, len(specs))
	unsupportedPrompts := make([][]string, len(specs))
	detours := make([]map[string]bool, len(specs))
	missCounts := make([]map[string]int, len(specs))
	placementKnown := make([]map[string]bool, len(specs))
	placementChallenged := make([]map[string]bool, len(specs))
	seenExclude := make([]map[string][]string, len(specs))
	carelessUsed := make([]bool, len(specs))

	for i := range specs {
		repeatedByConcept[i] = map[string]int{}
		lastSittingPerfect[i] = map[string]bool{}
		lastSittingDay[i] = map[string]int{}
		instructedConcepts[i] = map[string]bool{}
		targetSkillUnseenInd[i] = map[string]int{}
		for wc := range specs[i].weaknesses {
			targetSkillUnseenInd[i][wc] = 0
		}
		seenNonIndPrompts[i] = map[string]map[string]bool{}
		detours[i] = map[string]bool{}
		missCounts[i] = map[string]int{}
		placementKnown[i] = map[string]bool{}
		placementChallenged[i] = map[string]bool{}
		seenExclude[i] = map[string][]string{}
	}

	normPrompt := func(q string) string {
		return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(q))), " ")
	}
	markSeenNonInd := func(idx int, cid, q string) {
		if seenNonIndPrompts[idx][cid] == nil {
			seenNonIndPrompts[idx][cid] = map[string]bool{}
		}
		seenNonIndPrompts[idx][cid][normPrompt(q)] = true
	}

	drainEffects := func() {
		for round := 0; round < 5; round++ {
			if err := h.app.eng.ProcessStudyEffects("", 200); err != nil {
				t.Fatalf("%s ProcessStudyEffects: %v", cfg.Code, err)
			}
		}
	}

	// Day-based error expiry is a scripted response model for testing adaptive routing,
	// not proof that a real human learner learned from a single exposure.
	shouldTriggerWrong := func(idx, day int, cid, q, correctAns string) (string, bool) {
		sp := specs[idx]
		if sp.carelessD2 && day == 2 && !carelessUsed[idx] {
			if wrong, ok := vcStructuralMisconception(cid, q, correctAns, true); ok {
				carelessUsed[idx] = true
				carelessSlipsTriggered[idx]++
				return wrong, true
			}
		}
		if sp.carelessEveryNth > 0 && day >= 2 && totalPostDiagItems[idx]-lastCarelessAtItem[idx] >= sp.carelessEveryNth && cid != lastCarelessConcept[idx] {
			if wrong, ok := vcStructuralMisconception(cid, q, correctAns, true); ok {
				lastCarelessConcept[idx] = cid
				lastCarelessAtItem[idx] = totalPostDiagItems[idx]
				carelessSlipsTriggered[idx]++
				return wrong, true
			}
		}
		if !sp.weaknesses[cid] {
			return "", false
		}
		limit := 2
		if cid == "arith.mult.tables" || cid == "arith.mult.double" {
			limit = 1
		}
		if missCounts[idx][cid] < limit {
			if wrong, ok := vcStructuralMisconception(cid, q, correctAns, false); ok {
				missCounts[idx][cid]++
				return wrong, true
			}
		}
		return "", false
	}

	recordIndCheck := func(idx, day int, cid, q string, correct bool) {
		if cid == "arith.add.carry" && !engine.Grade4IndependentEvidenceQualifies(cid, q) {
			t.Errorf("%s Learner %d day %d independent %s check did not require carrying: %q", cfg.Code, idx+1, day, cid, q)
		}
		if !correct {
			// Subsequent independent miss (delayed review or quiz) provides
			// chronological contrary evidence so later practice is justified
			// repair rather than wasted practice on an unchallenged placement pass.
			placementChallenged[idx][cid] = true
		}
		indChecks[idx]++
		if firstIndDay[idx] == 0 {
			firstIndDay[idx] = day
			firstIndItem[idx] = totalPostDiagItems[idx]
		}
		seenBefore := seenNonIndPrompts[idx][cid] != nil && seenNonIndPrompts[idx][cid][normPrompt(q)]
		if seenBefore {
			repeatedPromptInd[idx]++
			return
		}
		if correct {
			unseenCorrectInd[idx]++
			if instructedConcepts[idx][cid] {
				unseenCorrectAfterInst[idx]++
			}
			if _, isTarget := targetSkillUnseenInd[idx][cid]; isTarget {
				targetSkillUnseenInd[idx][cid]++
			}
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
					} else if sp.weaknesses[cid] || (cid == "arith.sub.zeros" && sp.weaknesses["arith.sub.borrow"]) {
						// Strictly structural misconception only — never fall back to careless n-1
						// on a prompt that does not trigger the misconception (e.g. no-carry 15 + 21).
						// A learner who cannot borrow in two-digit subtraction (arith.sub.borrow)
						// cannot coherently ace four-digit borrowing across zeros either.
						if wrong, trig := vcStructuralMisconception(cid, question, ans, false); trig {
							ans = wrong
							wantMiss = true
							missCounts[idx][cid]++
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
					markSeenNonInd(idx, cid, question)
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

			if nextID != "diagnostic" && famResume != "placement" && firstUsefulTask[idx] == "" {
				firstUsefulTask[idx] = fmt.Sprintf("%s:%s", nextKind, nextCID)
			}

			// 2. Native Review session (defer if a saved quiz bookmark must resume first).
			if famResume == "review" || (famResume == "" && nextKind == "review") {
				lastTaskKind[idx] = "review"
				lastTaskCID[idx] = ""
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
					recordIndCheck(idx, day, rcid, rq, correct)
					if done, _ := resp["done"].(bool); done {
						doneAny = true
						break
					}
					qObj, _ = resp["next_question"].(map[string]any)
				}
				drainEffects()
				if doneAny {
					reviewsCompleted[idx]++
					if cfg.HolidayAfterDay > 0 && day > cfg.HolidayAfterDay {
						postHolidayReviews[idx]++
					}
				}
				continue
			}

			// 3. Native Mastery Check / Quiz session (including Lantern lesson check).
			if famResume == "quiz" || famResume == "lesson" || famResume == "followup" || nextKind == "mastery_check" {
				lastTaskKind[idx] = "quiz"
				lastTaskCID[idx] = ""
				body := `{}`
				isLanternQuiz := famResume == "lesson" || famResume == "followup" || strings.Contains(famHref, "lesson=lantern") || strings.Contains(famHref, "mode=lantern")
				if isLanternQuiz {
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
				for item := 0; item < 12; item++ {
					if lessonObj, ok := qStart["lesson"].(map[string]any); ok && lessonObj != nil {
						itemID, _ := lessonObj["item_id"].(string)
						prompt, _ := lessonObj["prompt"].(string)
						rowsF, _ := lessonObj["rows"].(float64)
						widthF, _ := lessonObj["width"].(float64)
						ans, choice, counts, solved := vc2x2SolveLanternLessonQuizItem(lessonObj, prompt, int(rowsF), int(widthF))
						if !solved {
							unsupportedCount[idx]++
							unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("lantern-quiz %s: %s", itemID, prompt))
							break
						}
						payload, _ := json.Marshal(map[string]any{
							"session_id": qsid, "concept_id": productConcept, "item_id": itemID,
							"question": prompt, "answer": ans, "choice": choice, "counts": counts, "elapsed": 6.0,
						})
						c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
						if c != 200 {
							t.Fatalf("%s %s lantern quiz answer failed (%d): %s", cfg.Code, sp.alias, c, raw)
						}
						subByDay[idx][day-1]++
						dayPostDiagItems++
						totalPostDiagItems[idx]++
						correct, _ := resp["correct"].(bool)
						if !correct {
							t.Fatalf("%s %s lantern quiz mismatch (%s): ans=%s choice=%s counts=%v resp=%s", cfg.Code, sp.alias, prompt, ans, choice, counts, raw)
						}
						recordIndCheck(idx, day, productConcept, prompt, correct)
						if done, _ := resp["done"].(bool); done {
							quizDone = true
							break
						}
						qStart = resp
						continue
					}
					if cid == "" {
						break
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
					recordIndCheck(idx, day, cid, question, correct)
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
				if lastSittingPerfect[idx][productConcept] {
					repeatedAfterPerfect[idx]++
					repeatedByConcept[idx][productConcept]++
					if lastSittingDay[idx][productConcept] == day {
						frictionSameDay[idx]++
					} else {
						frictionSpacedDays[idx]++
					}
					if p, err := h.db.GetProgress(st.ID, productConcept); err == nil && p != nil && p.Status == "mastered" {
						frictionAlreadyMastered[idx]++
					} else {
						frictionBuildingMastery[idx]++
					}
					if (lastTaskKind[idx] == "learn" || lastTaskKind[idx] == "practice") && lastTaskCID[idx] == productConcept {
						consecutiveRepeatAfterPerfect[idx]++
					}
				}
				lastSittingDay[idx][productConcept] = day
				lastTaskKind[idx] = nextKind
				lastTaskCID[idx] = productConcept
				sittingHadMiss := false
				lanternDone := false
				lanternAssessmentHref := ""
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
					if href, _ := lantern["assessment_href"].(string); href != "" {
						lanternAssessmentHref = href
					}
					if lStep == "" || lStep == "done" || lStep == "wall23-done" || lStep == "context-done" || lStep == "transfer-done" || lStep == "stretch-done" || lStep == "pause" {
						lanternDone = true
						break
					}
					ans, ok := vcNativeSolveLanternStep(lStep, promptStr, int(rowsF), int(widthF))
					if !ok {
						unsupportedCount[idx]++
						unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("lantern %s: %s", lStep, promptStr))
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
					instructedConcepts[idx][productConcept] = true
					markSeenNonInd(idx, productConcept, promptStr)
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
					if cfg.HolidayAfterDay > 0 && day > cfg.HolidayAfterDay {
						postHolidayLessons[idx]++
					}
					lastSittingPerfect[idx][productConcept] = !sittingHadMiss
					// Follow the visible "Take lesson check" button on the completed Lantern page
					// so learners who just finished Lantern practice can demonstrate arith.mult.double
					// independently and unlock downstream Grade 4 multiplication & division topics.
					if lanternAssessmentHref != "" {
						c, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{"purpose":"lantern"}`)
						if c == 200 {
							qsid, _ := qStart["session_id"].(string)
							lQuizDone := false
							for item := 0; item < 6; item++ {
								lessonObj, _ := qStart["lesson"].(map[string]any)
								if lessonObj == nil {
									break
								}
								itemID, _ := lessonObj["item_id"].(string)
								prompt, _ := lessonObj["prompt"].(string)
								rowsF, _ := lessonObj["rows"].(float64)
								widthF, _ := lessonObj["width"].(float64)
								ans, choice, counts, solved := vc2x2SolveLanternLessonQuizItem(lessonObj, prompt, int(rowsF), int(widthF))
								if !solved {
									unsupportedCount[idx]++
									unsupportedPrompts[idx] = append(unsupportedPrompts[idx], fmt.Sprintf("lantern-quiz %s: %s", itemID, prompt))
									break
								}
								payload, _ := json.Marshal(map[string]any{
									"session_id": qsid, "concept_id": productConcept, "item_id": itemID,
									"question": prompt, "answer": ans, "choice": choice, "counts": counts, "elapsed": 6.0,
								})
								c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
								if c != 200 {
									t.Fatalf("%s %s lantern quiz answer failed (%d): %s", cfg.Code, sp.alias, c, raw)
								}
								subByDay[idx][day-1]++
								dayPostDiagItems++
								totalPostDiagItems[idx]++
								correct, _ := resp["correct"].(bool)
								if !correct {
									t.Fatalf("%s %s lantern quiz mismatch (%s): ans=%s choice=%s counts=%v resp=%s", cfg.Code, sp.alias, prompt, ans, choice, counts, raw)
								}
								recordIndCheck(idx, day, productConcept, prompt, correct)
								if done, _ := resp["done"].(bool); done {
									lQuizDone = true
									break
								}
								qStart = resp
							}
							if lQuizDone {
								quizzesCompleted[idx]++
							}
						} else if c != 409 {
							t.Fatalf("%s %s lantern lesson check open failed (%d): %s", cfg.Code, sp.alias, c, qRaw)
						}
					}
				}
				drainEffects()
				continue
			}

			// 5. Native regular Learn / Practice matching LearnStepper (2 consecutive correct per KP).
			if (nextKind == "learn" || nextKind == "practice") && nextCID != "" {
				if lastSittingPerfect[idx][nextCID] {
					repeatedAfterPerfect[idx]++
					repeatedByConcept[idx][nextCID]++
					if lastSittingDay[idx][nextCID] == day {
						frictionSameDay[idx]++
					} else {
						frictionSpacedDays[idx]++
					}
					if p, err := h.db.GetProgress(st.ID, nextCID); err == nil && p != nil && p.Status == "mastered" {
						frictionAlreadyMastered[idx]++
					} else {
						frictionBuildingMastery[idx]++
					}
					if (lastTaskKind[idx] == "learn" || lastTaskKind[idx] == "practice") && lastTaskCID[idx] == nextCID {
						consecutiveRepeatAfterPerfect[idx]++
					}
				}
				lastSittingDay[idx][nextCID] = day
				lastTaskKind[idx] = nextKind
				lastTaskCID[idx] = nextCID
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
				stoppedForRecovery := false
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
						instructedConcepts[idx][nextCID] = true
						markSeenNonInd(idx, nextCID, question)
						subByDay[idx][day-1]++
						dayPostDiagItems++
						totalPostDiagItems[idx]++
						if isUnchallengedPlacementPractice(placementKnown[idx][nextCID], placementChallenged[idx][nextCID]) {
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
					if stoppedUnsup || stoppedForRecovery {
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
					if cfg.HolidayAfterDay > 0 && day > cfg.HolidayAfterDay {
						postHolidayLessons[idx]++
					}
					lastSittingPerfect[idx][nextCID] = !sittingHadMiss
				} else if stoppedUnsup {
					break
				}
				continue
			}

			break
		}
	}

	// Simulate Days 1..totalDays with Day 2->3 SQLite server reboot.
	for day := 1; day <= totalDays; day++ {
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
		} else if cfg.HolidayAfterDay > 0 && day == cfg.HolidayAfterDay && day < totalDays {
			gap := cfg.HolidayGapDays
			if gap <= 0 {
				gap = 10
			}
			h.db.Close()
			h = nil
			shiftHouseholdDays(t, dbPath, time.Duration(gap+1)*24*time.Hour)
			h = openVCHost(t, dbPath)
			drainEffects()
		} else if day < totalDays {
			shiftHouseholdDays(t, dbPath, 24*time.Hour)
		}
	}

	// Snapshot exact pre-reopen state (weekly.next, every progress row and every topic status)
	// so reopen parity compares actual values rather than row counts alone.
	snapshotExport := func(body map[string]any) (string, string, string) {
		w, _ := body["weekly"].(map[string]any)
		wnext, _ := w["next"].(string)
		d, _ := body["diagnostics"].(map[string]any)
		pList, _ := d["progress"].([]any)
		var progLines []string
		for _, item := range pList {
			if pm, ok := item.(map[string]any); ok {
				progLines = append(progLines, fmt.Sprintf("%v|%v|%v|%v", pm["concept_id"], pm["status"], pm["streak"], pm["attempts"]))
			}
		}
		sort.Strings(progLines)
		var topicLines []string
		if topics, ok := body["topics"].([]any); ok {
			for _, item := range topics {
				if tm, ok := item.(map[string]any); ok {
					topicLines = append(topicLines, fmt.Sprintf("%v|%v", tm["concept_id"], tm["status"]))
				}
			}
		}
		sort.Strings(topicLines)
		return wnext, strings.Join(progLines, "\n"), strings.Join(topicLines, "\n")
	}

	preNext := make([]string, len(specs))
	preProgSnap := make([]string, len(specs))
	preTopicSnap := make([]string, len(specs))
	for idx, st := range ids {
		c, body, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if c != 200 {
			t.Fatalf("%s pre-reopen export failed (%d): %s", cfg.Code, c, raw)
		}
		preNext[idx], preProgSnap[idx], preTopicSnap[idx] = snapshotExport(body)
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
		// Count ONLY non-diagnostic independent (quiz/review) correct answers when auditing
		// demonstrated/retained status claims.
		indQuizRevByConcept := map[string]int{}
		reviewCountByConcept := map[string]int{}
		for _, a := range atts {
			if a.Correct && (a.Source == "quiz" || a.Source == "review") {
				indQuizRevByConcept[a.ConceptID]++
			}
			if a.Correct && a.Source == "review" {
				reviewCountByConcept[a.ConceptID]++
			}
		}

		wnext, postProgSnap, postTopicSnap := snapshotExport(body)
		d, _ := body["diagnostics"].(map[string]any)
		pList, _ := d["progress"].([]any)
		masteredCount := 0
		maxDueDays := 0.0
		maxEarlyDueDays := 0.0
		nowRef := time.Now().UTC()
		for _, item := range pList {
			if pm, ok := item.(map[string]any); ok {
				if pm["status"] == "MASTERED" {
					masteredCount++
				}
				cid, _ := pm["concept_id"].(string)
				if dueStr, ok := pm["next_review_due"].(string); ok && dueStr != "" {
					if dueT, err := time.Parse(time.RFC3339, dueStr); err == nil {
						if days := dueT.Sub(nowRef).Hours() / 24.0; days > maxDueDays {
							maxDueDays = days
						}
						if reviewCountByConcept[cid] < 3 {
							if days := dueT.Sub(nowRef).Hours() / 24.0; days > maxEarlyDueDays {
								maxEarlyDueDays = days
							}
						}
					}
				}
			}
		}
		rec, _ := d["recommendation"].(map[string]any)
		prim, _ := rec["primary"].(map[string]any)
		reopenExactParity := wnext == preNext[idx] && postProgSnap == preProgSnap[idx] && postTopicSnap == preTopicSnap[idx]
		if !reopenExactParity {
			t.Logf("  %s %s reopenParity diff: nextEq=%v (pre=%q post=%q) progEq=%v topicEq=%v",
				cfg.Code, sp.alias, wnext == preNext[idx], preNext[idx], wnext, postProgSnap == preProgSnap[idx], postTopicSnap == preTopicSnap[idx])
		}
		nextConsistent := false
		if wnext != "" {
			if strings.Contains(wnext, "Resume the saved check") {
				nextConsistent = prim == nil
			} else if prim != nil {
				pID, _ := prim["id"].(string)
				pCID, _ := prim["concept_id"].(string)
				pTitle, _ := prim["concept_title"].(string)
				pKind, _ := prim["kind"].(string)
				nextConsistent = (pTitle != "" && strings.Contains(wnext, pTitle)) ||
					(pKind == "review" && strings.Contains(strings.ToLower(wnext), "review")) ||
					(pKind == "mastery_check" && strings.Contains(strings.ToLower(wnext), "check")) ||
					((pID == "graph" || (pCID == "" && pTitle == "")) && (strings.Contains(wnext, "Nothing else is ready right now") || (prim["detail"] != nil && prim["detail"] != "" && prim["detail"] == wnext)))
			}
		}

		zeroInflated := true
		var demoTopics, retainedTopics []string
		if topics, ok := body["topics"].([]any); ok {
			for _, item := range topics {
				tm, _ := item.(map[string]any)
				stStr, _ := tm["status"].(string)
				cid, _ := tm["concept_id"].(string)
				if stStr == "demonstrated" || stStr == "retained" {
					demoTopics = append(demoTopics, cid)
					if stStr == "retained" {
						retainedTopics = append(retainedTopics, cid)
					}
					if indQuizRevByConcept[cid] == 0 {
						zeroInflated = false
					}
				}
			}
		}
		sort.Strings(demoTopics)
		sort.Strings(retainedTopics)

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
			Alias:                         sp.alias,
			Profile:                       sp.profile,
			Incomplete:                    unsupportedCount[idx] > 0,
			DiagProbes:                    diagProbes[idx],
			PostDiagItems:                 totalPostDiagItems[idx],
			TotalSubmittedItems:           diagProbes[idx] + totalPostDiagItems[idx],
			EarnedXP:                      xp,
			SubByDay:                      subByDay[idx],
			LessonsCompleted:              lessonsCompleted[idx],
			QuizzesCompleted:              quizzesCompleted[idx],
			ReviewsCompleted:              reviewsCompleted[idx],
			PostHolidayLessonsCompleted:   postHolidayLessons[idx],
			PostHolidayReviewsCompleted:   postHolidayReviews[idx],
			CarelessSlipsTriggered:        carelessSlipsTriggered[idx],
			IndependentChecks:             indChecks[idx],
			UnseenCorrectIndChecks:        unseenCorrectInd[idx],
			RepeatedPromptIndChecks:       repeatedPromptInd[idx],
			FirstUsefulTask:               firstUsefulTask[idx],
			FirstIndDay:                   firstIndDay[idx],
			FirstIndItem:                  firstIndItem[idx],
			RepeatAfterPerfectFriction:    repeatedAfterPerfect[idx],
			ConsecutiveRepeatAfterPerfect: consecutiveRepeatAfterPerfect[idx],
			FrictionSameDay:               frictionSameDay[idx],
			FrictionSpacedDays:            frictionSpacedDays[idx],
			FrictionAlreadyMastered:       frictionAlreadyMastered[idx],
			FrictionBuildingMastery:       frictionBuildingMastery[idx],
			RepeatedConcepts:              repeatedByConcept[idx],
			WeaknessErrorCounts:           missCounts[idx],
			KnownMaterialItems:            knownMaterialItems[idx],
			WeaknessesInstructed:          weakInst,
			WeaknessesUnreached:           weakUnreach,
			UnseenCorrectAfterInst:        unseenCorrectAfterInst[idx],
			TargetSkillUnseenIndChecks:    targetSkillUnseenInd[idx],
			MasteredConceptsCount:         masteredCount,
			UnsupportedCount:              unsupportedCount[idx],
			UnsupportedPrompts:            unsupportedPrompts[idx],
			Detours:                       detList,
			ReportReopenExactParity:       reopenExactParity,
			ReportNextConsistent:          nextConsistent,
			ReportZeroInflatedStatus:      zeroInflated,
			DemonstratedOrRetainedCount:   len(demoTopics),
			RetainedCount:                 len(retainedTopics),
			ReportedDemonstrated:          demoTopics,
			ReportedRetained:              retainedTopics,
			MaxReviewDueDays:              maxDueDays,
			MaxEarlyReviewDueDays:         maxEarlyDueDays,
			WeeklyNext:                    wnext,
		}
	}

	return vc2x2ExperimentResult{Config: cfg, Learners: metrics}
}

// TestGrade4VirtualClassroom2x2Experiments runs the four controlled Week 1
// experiments (A baseline 3 tasks/day, B 18 post-diag items/day budget,
// C 3 tasks/day + multi-domain placement, D 18 post-diag items/day + multi-domain)
// against the UNMODIFIED native Mathua engine with strictly structural learner
// misconceptions (no careless fallback on non-triggering prompts).
func TestGrade4VirtualClassroom2x2Experiments(t *testing.T) {
	// Pin Grade 4 diagnostic scope guard: out-of-scope concepts must still return 400.
	guardHost := openVCHost(t, filepath.Join(t.TempDir(), "guard.db"))
	defer guardHost.db.Close()
	gc, gb, graw := vcHTTP(t, guardHost.mux, "", http.MethodPost, "/api/auth/guest", `{"name":"GuardCheck"}`)
	if gc != 200 {
		t.Fatalf("guard guest failed (%d): %s", gc, graw)
	}
	gtok, _ := gb["token"].(string)
	for _, badBody := range []string{`{"concept_ids":["calc.deriv"]}`, `{"concept_ids":["arith.mult.double","arith.neg.number_line"]}`} {
		bc, _, braw := vcHTTP(t, guardHost.mux, gtok, http.MethodPost, "/api/goal/diagnostic", badBody)
		if bc != http.StatusBadRequest {
			t.Fatalf("out-of-scope diagnostic %s returned %d, want 400: %s", badBody, bc, braw)
		}
	}

	outDir := os.Getenv("VIRTUAL_CLASSROOM_2X2_OUT")
	multiDomain := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
	configs := []vc2x2Config{
		{Code: "A", Label: "Baseline (3 tasks/day, mult placement)", MaxTasksPerDay: 3, DailyItemBudget: 0, PlacementGoals: []string{"arith.mult.double"}},
		{Code: "B", Label: "Higher item budget (18 post-diag items/day + task completion, mult placement)", MaxTasksPerDay: 12, DailyItemBudget: 18, PlacementGoals: []string{"arith.mult.double"}},
		{Code: "C", Label: "Broader placement (3 tasks/day, 4-domain placement)", MaxTasksPerDay: 3, DailyItemBudget: 0, PlacementGoals: multiDomain},
		{Code: "D", Label: "Combined (18 post-diag items/day + task completion, 4-domain placement)", MaxTasksPerDay: 12, DailyItemBudget: 18, PlacementGoals: multiDomain},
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
			if !m.ReportReopenExactParity || !m.ReportNextConsistent || !m.ReportZeroInflatedStatus {
				t.Fatalf("Exp %s %s report check failure: reopenParity=%v nextConsistent=%v zeroInflated=%v (next=%q)",
					cfg.Code, m.Alias, m.ReportReopenExactParity, m.ReportNextConsistent, m.ReportZeroInflatedStatus, m.WeeklyNext)
			}
			t.Logf("  %s | incomplete=%v diag=%d postDiag=%d total=%d xp=%d lessons=%d quizzes=%d reviews=%d indAll=%d unseenOK=%d repeatPrompt=%d (firstD=%d@#%d) frictionRepeat100%%=%d knownItems=%d weakInst=%v weakMiss=%v targetUnseenInd=%v demoOrRet=%d unsup=%d",
				m.Alias, m.Incomplete, m.DiagProbes, m.PostDiagItems, m.TotalSubmittedItems, m.EarnedXP,
				m.LessonsCompleted, m.QuizzesCompleted, m.ReviewsCompleted,
				m.IndependentChecks, m.UnseenCorrectIndChecks, m.RepeatedPromptIndChecks,
				m.FirstIndDay, m.FirstIndItem, m.RepeatAfterPerfectFriction,
				m.KnownMaterialItems, m.WeaknessesInstructed, m.WeaknessesUnreached,
				m.TargetSkillUnseenIndChecks, m.DemonstratedOrRetainedCount, m.UnsupportedCount)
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
	for _, res := range results {
		for _, m := range res.Learners {
			if m.Incomplete || m.UnsupportedCount > 0 {
				t.Errorf("Exp %s %s incomplete (unsupported=%d): %q", res.Config.Code, m.Alias, m.UnsupportedCount, m.UnsupportedPrompts)
			}
			if m.MaxReviewDueDays > 45.0 {
				t.Errorf("Exp %s %s review due clock exploded: maxDueDays=%.1f", res.Config.Code, m.Alias, m.MaxReviewDueDays)
			}
		}
	}
}

// TestGrade4VirtualClassroomWeek2Retention runs the combined 4-domain Experiment D
// profile over 12 simulated school days to verify:
//   - Zero SM-2 review-clock explosions (every next_review_due stays within FSRS bounds)
//   - Genuine "demonstrated" outcomes during Week 1-2 via interleaved closed-book checks
//   - Genuine "retained" outcomes (>= 7 days apart) by Day 12 without relaxing thresholds.
func TestGrade4VirtualClassroomWeek2Retention(t *testing.T) {
	outDir := os.Getenv("VIRTUAL_CLASSROOM_WEEK2_OUT")
	multiDomain := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
	cfg := vc2x2Config{
		Code:            "D12",
		Label:           "Week 1-2 Longitudinal (12 days, 18 post-diag items/day, 4-domain placement)",
		Days:            12,
		MaxTasksPerDay:  12,
		DailyItemBudget: 18,
		PlacementGoals:  multiDomain,
	}
	res := runVC2x2Experiment(t, cfg, outDir)
	totalDemo := 0
	totalRetained := 0
	for _, m := range res.Learners {
		t.Logf("  %s %s | incomplete=%v xp=%d lessons=%d quizzes=%d reviews=%d indAll=%d unseenOK=%d repeatPrompt=%d demoOrRet=%d (%v) retained=%d (%v) maxDueDays=%.1f unsup=%d",
			cfg.Code, m.Alias, m.Incomplete, m.EarnedXP, m.LessonsCompleted, m.QuizzesCompleted, m.ReviewsCompleted,
			m.IndependentChecks, m.UnseenCorrectIndChecks, m.RepeatedPromptIndChecks,
			m.DemonstratedOrRetainedCount, m.ReportedDemonstrated, m.RetainedCount, m.ReportedRetained,
			m.MaxReviewDueDays, m.UnsupportedCount)
		if m.Incomplete || m.UnsupportedCount > 0 {
			t.Errorf("%s %s incomplete (unsupported=%d): %q", cfg.Code, m.Alias, m.UnsupportedCount, m.UnsupportedPrompts)
		}
		if len(m.Detours) > 0 {
			t.Errorf("%s %s detours: %v", cfg.Code, m.Alias, m.Detours)
		}
		if !m.ReportReopenExactParity || !m.ReportNextConsistent || !m.ReportZeroInflatedStatus {
			t.Errorf("%s %s report failure: reopenParity=%v nextConsistent=%v zeroInflated=%v",
				cfg.Code, m.Alias, m.ReportReopenExactParity, m.ReportNextConsistent, m.ReportZeroInflatedStatus)
		}
		if m.MaxReviewDueDays > 45.0 {
			t.Errorf("%s %s review due clock exploded: maxDueDays=%.1f", cfg.Code, m.Alias, m.MaxReviewDueDays)
		}
		totalDemo += m.DemonstratedOrRetainedCount
		totalRetained += m.RetainedCount
	}
	if totalDemo == 0 {
		t.Fatalf("expected genuine demonstrated topics across 12-day Week 1-2 run, got 0")
	}
	if totalRetained == 0 {
		t.Fatalf("expected genuine >=7d retained topics by Day 12, got 0")
	}
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		if err := os.WriteFile(filepath.Join(outDir, "vc_week2_d12.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestGrade4VirtualClassroomMonth1Certification exercises Month 1 (25 school days),
// a 10-day simulated holiday/absence interruption (after Day 12 -> 35-day calendar span)
// and extended course progression across all 4 learner profiles (Advanced, On-level,
// Developing and Capable-but-Careless) against the unmodified native Mathua engine.
func TestGrade4VirtualClassroomMonth1Certification(t *testing.T) {
	outDir := os.Getenv("VIRTUAL_CLASSROOM_MONTH1_OUT")
	multiDomain := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
	cfg := vc2x2Config{
		Code:                   "M25",
		Label:                  "Month 1 Longitudinal + 10-Day Holiday (25 school days / 35 calendar days, 4 profiles)",
		Days:                   25,
		HolidayAfterDay:        12,
		HolidayGapDays:         10,
		IncludeCarelessProfile: true,
		MaxTasksPerDay:         12,
		DailyItemBudget:        18,
		PlacementGoals:         multiDomain,
	}
	res := runVC2x2Experiment(t, cfg, outDir)
	for _, m := range res.Learners {
		day1 := 0
		if len(m.SubByDay) > 0 {
			day1 = m.SubByDay[0]
		}
		t.Logf("  %s %s | incomplete=%v diag=%d day1=%d first=%s known=%d xp=%d mastered=%d lessons=%d(postHol=%d) quizzes=%d reviews=%d(postHol=%d) indAll=%d unseenOK=%d repeatPrompt=%d slips=%d friction100=%d(consec=%d sameDay=%d spaced=%d mastered=%d building=%d) weakErr=%v targetInd=%v demoOrRet=%d retained=%d maxDueDays=%.1f unsup=%d",
			cfg.Code, m.Alias, m.Incomplete, m.DiagProbes, day1, m.FirstUsefulTask, m.KnownMaterialItems, m.EarnedXP, m.MasteredConceptsCount,
			m.LessonsCompleted, m.PostHolidayLessonsCompleted, m.QuizzesCompleted,
			m.ReviewsCompleted, m.PostHolidayReviewsCompleted,
			m.IndependentChecks, m.UnseenCorrectIndChecks, m.RepeatedPromptIndChecks,
			m.CarelessSlipsTriggered, m.RepeatAfterPerfectFriction, m.ConsecutiveRepeatAfterPerfect,
			m.FrictionSameDay, m.FrictionSpacedDays, m.FrictionAlreadyMastered, m.FrictionBuildingMastery,
			m.WeaknessErrorCounts, m.TargetSkillUnseenIndChecks,
			m.DemonstratedOrRetainedCount, m.RetainedCount,
			m.MaxReviewDueDays, m.UnsupportedCount)
		if m.Incomplete || m.UnsupportedCount > 0 {
			t.Errorf("%s %s incomplete (unsupported=%d): %q", cfg.Code, m.Alias, m.UnsupportedCount, m.UnsupportedPrompts)
		}
		if len(m.Detours) > 0 {
			t.Errorf("%s %s detours: %v", cfg.Code, m.Alias, m.Detours)
		}
		if !m.ReportReopenExactParity || !m.ReportNextConsistent || !m.ReportZeroInflatedStatus {
			t.Errorf("%s %s report failure: reopenParity=%v nextConsistent=%v zeroInflated=%v",
				cfg.Code, m.Alias, m.ReportReopenExactParity, m.ReportNextConsistent, m.ReportZeroInflatedStatus)
		}
		// Keep the strict 60-day bound for concepts with < 3 spaced reviews, while
		// permitting FSRS-4.5's natural ~102-day 4th interval after 3 consecutive
		// clean spaced reviews (1d -> 6d -> 27d -> ~102d) within 35 calendar days.
		if m.MaxEarlyReviewDueDays > 60.0 || m.MaxReviewDueDays > 120.0 {
			t.Errorf("%s %s review due clock exploded: maxEarlyDueDays=%.1f maxDueDays=%.1f", cfg.Code, m.Alias, m.MaxEarlyReviewDueDays, m.MaxReviewDueDays)
		}
		if m.RetainedCount < 8 || m.DemonstratedOrRetainedCount < 20 {
			t.Errorf("%s %s insufficient longitudinal retention/demonstration: demo=%d retained=%d",
				cfg.Code, m.Alias, m.DemonstratedOrRetainedCount, m.RetainedCount)
		}
		if m.PostHolidayReviewsCompleted < 5 || m.PostHolidayLessonsCompleted < 15 {
			t.Errorf("%s %s poor post-holiday recovery: postHolReviews=%d postHolLessons=%d",
				cfg.Code, m.Alias, m.PostHolidayReviewsCompleted, m.PostHolidayLessonsCompleted)
		}
		if m.MasteredConceptsCount < 40 {
			t.Errorf("%s %s insufficient Month 1 course progression: mastered=%d", cfg.Code, m.Alias, m.MasteredConceptsCount)
		}
		if m.Alias == "Learner 1" && m.KnownMaterialItems > 0 {
			t.Errorf("%s %s wasted items on already-passed placement prerequisites: known=%d", cfg.Code, m.Alias, m.KnownMaterialItems)
		}
		if m.Alias == "Learner 4" && (m.CarelessSlipsTriggered < 15 || m.KnownMaterialItems > 0) {
			t.Errorf("%s %s capable-but-careless check failed: slips=%d known=%d", cfg.Code, m.Alias, m.CarelessSlipsTriggered, m.KnownMaterialItems)
		}
		if (m.Alias == "Learner 2" || m.Alias == "Learner 3") && len(m.WeaknessesUnreached) > 0 {
			t.Errorf("%s %s left diagnosed weakness unreached: %v", cfg.Code, m.Alias, m.WeaknessesUnreached)
		}
	}
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		if err := os.WriteFile(filepath.Join(outDir, "vc_month1_m25.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func isUnchallengedPlacementPractice(placementKnown, placementChallenged bool) bool {
	return placementKnown && !placementChallenged
}

func TestGrade4M25PlacementWasteVsPostMissRepair(t *testing.T) {
	// 1. Practice on an unchallenged placement-passed concept MUST still count as waste.
	if !isUnchallengedPlacementPractice(true, false) {
		t.Fatalf("expected unchallenged placement pass to count as wasted practice")
	}
	// 2. Practice AFTER a chronological independent miss on a placement-passed concept is justified repair.
	if isUnchallengedPlacementPractice(true, true) {
		t.Fatalf("expected post-miss repair on placement-passed concept NOT to count as waste")
	}
	// 3. Practice on a concept not passed in placement is never placement waste.
	if isUnchallengedPlacementPractice(false, false) || isUnchallengedPlacementPractice(false, true) {
		t.Fatalf("expected non-placement concept NOT to count as placement waste")
	}
}

func TestGrade4VCPureSolveTriangleTypesExhaustive(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	geometry.Register(reg)
	// Exact prompt reproduced in QA on D12 Learner 3.
	exactQ := "A triangle has side lengths 5 in, 8 in and 11 in. How is it classified by its side lengths?\nA) Isosceles triangle\nB) Scalene triangle\nC) Equilateral triangle\nD) Right triangle"
	got, ok := vc2x2PureSolve("geo.triangle.types", exactQ)
	if !ok || got != "B" {
		t.Fatalf("expected B for exact QA triangle side-lengths prompt, got %q ok=%v", got, ok)
	}
	seenStems := make(map[string]bool)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("geo.triangle.types", generator.GeneratorContext{Seed: int64(71000 + i), KPOrdinal: i % 3, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		stem := strings.SplitN(p.Question, "\n", 2)[0]
		seenStems[stem] = true
		ans, ok := vc2x2PureSolve("geo.triangle.types", p.Question)
		if !ok {
			t.Fatalf("seed %d failed pure solve on geo.triangle.types: ok=false, want %q\n%s", i, p.Answer, p.Question)
		}
		matched := strings.EqualFold(ans, strings.TrimSpace(p.Answer))
		if !matched {
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(p.Question, -1) {
				if strings.EqualFold(om[1], ans) && strings.EqualFold(strings.TrimSpace(om[2]), strings.TrimSpace(p.Answer)) {
					matched = true
					break
				}
			}
		}
		if !matched {
			t.Fatalf("seed %d wrong pure solve on geo.triangle.types: got %q, want %q\n%s", i, ans, p.Answer, p.Question)
		}
	}
	if len(seenStems) < 12 {
		t.Fatalf("expected all 12 geo.triangle.types templates to be exercised, saw %d", len(seenStems))
	}
}

func TestGrade4VCPureSolveOASlice1Exhaustive(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	prealgebra.Register(reg)
	for _, cid := range []string{"arith.word.comparison", "arith.word.multi_step", "prealg.func.rule"} {
		for kp := 0; kp <= 3; kp++ {
			for i := 0; i < 60; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{Seed: int64(82000 + kp*1000 + i), KPOrdinal: kp, Grade4: true})
				if err != nil {
					t.Fatalf("%s kp=%d err=%v", cid, kp, err)
				}
				ans, ok := vc2x2PureSolve(cid, p.Question)
				if !ok {
					t.Fatalf("%s kp=%d seed=%d unsupported:\n%s", cid, kp, i, p.Question)
				}
				matched := strings.EqualFold(ans, strings.TrimSpace(p.Answer))
				if !matched {
					for _, om := range vcNativeOptionRe.FindAllStringSubmatch(p.Question, -1) {
						if strings.EqualFold(om[1], ans) && strings.EqualFold(strings.TrimSpace(om[2]), strings.TrimSpace(p.Answer)) {
							matched = true
							break
						}
					}
				}
				if !matched {
					t.Fatalf("%s kp=%d seed=%d wrong pure solve: got %q want %q\n%s", cid, kp, i, ans, p.Answer, p.Question)
				}
			}
		}
	}
}

func vc2x2ParseFracInDen(s string, den int) (int, bool) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, " ") && strings.Contains(s, "/") {
		sp := strings.SplitN(s, " ", 2)
		w, e1 := strconv.Atoi(strings.TrimSpace(sp[0]))
		fp := strings.SplitN(strings.TrimSpace(sp[1]), "/", 2)
		n, e2 := strconv.Atoi(strings.TrimSpace(fp[0]))
		d, e3 := strconv.Atoi(strings.TrimSpace(fp[1]))
		if e1 == nil && e2 == nil && e3 == nil && d > 0 {
			return (w*d + n) * (den / d), true
		}
	}
	if strings.Contains(s, "/") {
		fp := strings.SplitN(s, "/", 2)
		n, e1 := strconv.Atoi(strings.TrimSpace(fp[0]))
		d, e2 := strconv.Atoi(strings.TrimSpace(fp[1]))
		if e1 == nil && e2 == nil && d > 0 {
			return n * (den / d), true
		}
	}
	if w, err := strconv.Atoi(s); err == nil {
		return w * den, true
	}
	return 0, false
}

func vc2x2FormatMixed(num, den int) string {
	if num%den == 0 {
		return strconv.Itoa(num / den)
	}
	a, b := num, den
	for b != 0 {
		a, b = b, a%b
	}
	rn, rd := num/a, den/a
	if rn < rd {
		return fmt.Sprintf("%d/%d", rn, rd)
	}
	return fmt.Sprintf("%d %d/%d", rn/rd, rn%rd, rd)
}

func vc2x2SolveLinePlot(q string) (string, bool) {
	// Handle KP 4 survey numerical vs categorical MC questions.
	if vcNativeOptionRe.MatchString(q) {
		lowStem := strings.ToLower(strings.SplitN(q, "\n", 2)[0])
		wantNum := strings.Contains(lowStem, "numerical data")
		wantCat := strings.Contains(lowStem, "categorical data")
		if wantNum || wantCat {
			isNumericalOpt := func(s string) bool {
				l := strings.ToLower(s)
				for _, kw := range []string{
					"number of", "minutes", "hours", "height in", "weight in", "distance in",
					"jump-rope count", "temperature in", "page count", "cost in cents",
					"ounces", "mass in grams", "length in ", "age in years", "ticket price",
					"width in inches",
				} {
					if strings.Contains(l, kw) {
						return true
					}
				}
				return false
			}
			for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q, -1) {
				num := isNumericalOpt(om[2])
				if (wantNum && num) || (wantCat && !num) {
					return strings.TrimSpace(om[2]), true
				}
			}
		}
	}
	// Handle KP 4 scaled bar graph prompts.
	if bm := regexp.MustCompile(`^Scaled bar graph \([^)]+\):\s*([^.]+)\.\s*(.+)$`).FindStringSubmatch(q); bm != nil {
		vals := map[string]int{}
		total := 0
		for _, part := range strings.Split(bm[1], "|") {
			kv := strings.SplitN(part, ":", 2)
			if len(kv) != 2 {
				continue
			}
			k := strings.TrimSpace(kv[0])
			v, err := strconv.Atoi(strings.TrimSpace(kv[1]))
			if err == nil {
				vals[k] = v
				total += v
			}
		}
		tail := bm[2]
		if strings.Contains(strings.ToLower(tail), "in all?") {
			return strconv.Itoa(total), true
		}
		if dm := regexp.MustCompile(`in ([^?]+?) than in ([^?]+)\?`).FindStringSubmatch(tail); dm != nil {
			v1, ok1 := vals[strings.TrimSpace(dm[1])]
			v2, ok2 := vals[strings.TrimSpace(dm[2])]
			if ok1 && ok2 {
				d := v1 - v2
				if d < 0 {
					d = -d
				}
				return strconv.Itoa(d), true
			}
		}
		if cm := regexp.MustCompile(`in ([^?]+?) and ([^?]+?) combined\?`).FindStringSubmatch(tail); cm != nil {
			v1, ok1 := vals[strings.TrimSpace(cm[1])]
			v2, ok2 := vals[strings.TrimSpace(cm[2])]
			if ok1 && ok2 {
				return strconv.Itoa(v1 + v2), true
			}
		}
	}
	// Handle plot construction: "Make a line plot (... by 1/<den> or by 1) for these N measurements/survey observations: a, b, ... ."
	if buildM := regexp.MustCompile(`^Make a line plot \([^)]*by (?:1/(\d+)|1)\)(?: for these \d+ (?:measurements|survey observations):|\.\s*(?:Measurements|Survey observations)\s*\(\d+\):)\s*([^.]+)\.`).FindStringSubmatch(q); buildM != nil {
		den := 1
		if buildM[1] != "" {
			den, _ = strconv.Atoi(buildM[1])
		}
		counts := map[int]int{}
		for _, tok := range strings.Split(buildM[2], ",") {
			if v, ok := vc2x2ParseFracInDen(strings.TrimSpace(tok), den); ok {
				counts[v]++
			}
		}
		if len(counts) == 0 {
			return "", false
		}
		keys := make([]int, 0, len(counts))
		for k := range counts {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			var lbl string
			switch {
			case k%den == 0:
				lbl = strconv.Itoa(k / den)
			case k < den:
				lbl = fmt.Sprintf("%d/%d", k, den)
			default:
				lbl = fmt.Sprintf("%d %d/%d", k/den, k%den, den)
			}
			parts = append(parts, fmt.Sprintf("%s:%d", lbl, counts[k]))
		}
		return strings.Join(parts, ", "), true
	}
	// Parse header: "Line plot (... by 1/<den>): <tick>: XX | ... . <question>"
	denM := regexp.MustCompile(`by 1/(\d+)\):\s*([^.]+)\.\s*(.+)$`).FindStringSubmatch(q)
	if denM == nil {
		return "", false
	}
	den, _ := strconv.Atoi(denM[1])
	entries := strings.Split(denM[2], "|")
	ask := strings.ToLower(strings.TrimSpace(denM[3]))
	type pt struct{ val, cnt int }
	pts := make([]pt, 0, len(entries))
	byVal := map[int]int{}
	totalMarks := 0
	for _, e := range entries {
		kv := strings.SplitN(strings.TrimSpace(e), ":", 2)
		if len(kv) != 2 {
			continue
		}
		v, ok := vc2x2ParseFracInDen(kv[0], den)
		if !ok {
			continue
		}
		cnt := strings.Count(strings.TrimSpace(kv[1]), "X")
		pts = append(pts, pt{v, cnt})
		byVal[v] = cnt
		totalMarks += cnt
	}
	if len(pts) == 0 {
		return "", false
	}
	sort.Slice(pts, func(i, j int) bool { return pts[i].val < pts[j].val })
	tokRe := regexp.MustCompile(`(\d+\s+\d+/\d+|\d+/\d+|\d+)\s+(?:inches|inch|feet|foot)`)

	switch {
	case strings.Contains(ask, "in all?"):
		return strconv.Itoa(totalMarks), true
	case strings.Contains(ask, "at least "):
		m := tokRe.FindStringSubmatch(ask)
		if m == nil {
			return "", false
		}
		v, ok := vc2x2ParseFracInDen(m[1], den)
		if !ok {
			return "", false
		}
		sum := 0
		for _, p := range pts {
			if p.val >= v {
				sum += p.cnt
			}
		}
		return strconv.Itoa(sum), true
	case strings.Contains(ask, "more than "):
		m := tokRe.FindStringSubmatch(ask)
		if m == nil {
			return "", false
		}
		v, ok := vc2x2ParseFracInDen(m[1], den)
		if !ok {
			return "", false
		}
		sum := 0
		for _, p := range pts {
			if p.val > v {
				sum += p.cnt
			}
		}
		return strconv.Itoa(sum), true
	case strings.Contains(ask, "less than "):
		m := tokRe.FindStringSubmatch(ask)
		if m == nil {
			return "", false
		}
		v, ok := vc2x2ParseFracInDen(m[1], den)
		if !ok {
			return "", false
		}
		sum := 0
		for _, p := range pts {
			if p.val < v {
				sum += p.cnt
			}
		}
		return strconv.Itoa(sum), true
	case strings.Contains(ask, "exactly "):
		m := tokRe.FindStringSubmatch(ask)
		if m == nil {
			return "", false
		}
		v, ok := vc2x2ParseFracInDen(m[1], den)
		if !ok {
			return "", false
		}
		return strconv.Itoa(byVal[v]), true
	case strings.Contains(ask, "difference between the longest and shortest"):
		return vc2x2FormatMixed(pts[len(pts)-1].val-pts[0].val, den), true
	case strings.Contains(ask, "combined length of the longest and shortest"):
		return vc2x2FormatMixed(pts[len(pts)-1].val+pts[0].val, den), true
	case strings.Contains(ask, "combined total length"):
		ms := tokRe.FindAllStringSubmatch(ask, -1)
		if len(ms) < 2 {
			return "", false
		}
		v1, ok1 := vc2x2ParseFracInDen(ms[0][1], den)
		v2, ok2 := vc2x2ParseFracInDen(ms[1][1], den)
		if !ok1 || !ok2 {
			return "", false
		}
		return vc2x2FormatMixed(v1*byVal[v1]+v2*byVal[v2], den), true
	case strings.Contains(ask, "difference between the total length") || strings.Contains(ask, "how much longer is the total length"):
		ms := tokRe.FindAllStringSubmatch(ask, -1)
		if len(ms) < 2 {
			return "", false
		}
		v1, ok1 := vc2x2ParseFracInDen(ms[0][1], den)
		v2, ok2 := vc2x2ParseFracInDen(ms[1][1], den)
		if !ok1 || !ok2 {
			return "", false
		}
		diff := v1*byVal[v1] - v2*byVal[v2]
		if diff < 0 {
			diff = -diff
		}
		return vc2x2FormatMixed(diff, den), true
	case strings.Contains(ask, "total length of all"):
		m := tokRe.FindStringSubmatch(ask)
		if m == nil {
			return "", false
		}
		v, ok := vc2x2ParseFracInDen(m[1], den)
		if !ok {
			return "", false
		}
		return vc2x2FormatMixed(v*byVal[v], den), true
	}
	return "", false
}

func vc2x2ParseExactRat(raw string) (*big.Rat, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.ContainsAny(s, ".eE") {
		return nil, false
	}
	fields := strings.Fields(s)
	if len(fields) == 2 {
		if strings.Contains(fields[0], "/") || strings.Count(fields[1], "/") != 1 {
			return nil, false
		}
		whole, ok := new(big.Int).SetString(fields[0], 10)
		if !ok {
			return nil, false
		}
		frac, ok := new(big.Rat).SetString(fields[1])
		if !ok || frac.Sign() <= 0 || frac.Num().Cmp(frac.Denom()) >= 0 {
			return nil, false
		}
		out := new(big.Rat).SetInt(whole)
		if strings.HasPrefix(fields[0], "-") {
			return out.Sub(out, frac), true
		}
		return out.Add(out, frac), true
	}
	if len(fields) == 1 {
		if strings.Count(fields[0], "/") > 1 {
			return nil, false
		}
		r, ok := new(big.Rat).SetString(fields[0])
		return r, ok
	}
	return nil, false
}

func vc2x2ExactRationalEqual(a, b string) bool {
	ra, okA := vc2x2ParseExactRat(a)
	rb, okB := vc2x2ParseExactRat(b)
	return okA && okB && ra.Cmp(rb) == 0
}

func TestGrade4VCPureSolveSlice2Exhaustive(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	if !vc2x2ExactRationalEqual("3 1/2", "3 2/4") || !vc2x2ExactRationalEqual("3 1/4", "3 2/8") {
		t.Fatal("exact rational helper failed positive equivalent-fraction control")
	}
	for _, neg := range [][2]string{
		{"3 1/2", "3 3/4"},
		{"3 1/4", "3 1/8"},
		{"1/0", "1/0"},
		{"3 2", "5"},
		{"1.5", "1 2/4"},
		{"4 3/2", "5 2/4"},
		{"-0 1/2", "1/2"},
	} {
		if vc2x2ExactRationalEqual(neg[0], neg[1]) {
			t.Fatalf("exact rational helper failed negative control (%q vs %q)", neg[0], neg[1])
		}
	}
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	prealgebra.Register(reg)
	statistics.Register(reg)
	geometry.Register(reg)
	for _, cid := range []string{"arith.dec.add", "prealg.measure.convert", "stat.data.line_plot", "geo.basic.angle_measure"} {
		for kp := 0; kp <= 3; kp++ {
			for i := 0; i < 60; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{Seed: int64(86000 + kp*1000 + i), KPOrdinal: kp, Grade4: true})
				if err != nil {
					t.Fatalf("%s kp=%d err=%v", cid, kp, err)
				}
				ans, ok := vc2x2PureSolve(cid, p.Question)
				if !ok {
					t.Fatalf("%s kp=%d seed=%d unsupported:\n%s", cid, kp, i, p.Question)
				}
				want := strings.TrimSpace(p.Answer)
				exactMatch := strings.EqualFold(ans, want)
				if !exactMatch && cid == "stat.data.line_plot" && !strings.Contains(strings.ToLower(p.Question), "simplest") {
					exactMatch = vc2x2ExactRationalEqual(ans, want)
				}
				if !exactMatch {
					t.Fatalf("%s kp=%d seed=%d wrong pure solve: got %q want %q\n%s", cid, kp, i, ans, p.Answer, p.Question)
				}
			}
		}
	}
}

func TestGrade4VCPureSolveSweepSliceBExhaustive(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	fractions.Register(reg)
	router := grader.NewRouter()
	cases := []struct {
		cid string
		kps []int
	}{
		{"frac.add.same", []int{0, 1, 2, 3}},
		{"frac.sub.same", []int{0, 1, 2}},
		{"frac.mult.whole", []int{0, 1, 2, 3}},
	}
	for _, tc := range cases {
		for _, kp := range tc.kps {
			for i := 0; i < 400; i++ {
				ctx := generator.GeneratorContext{Seed: int64(94000 + kp*1000 + i), Difficulty: 0.45, Grade4: true, KPOrdinal: kp}
				q, err := reg.GenerateContext(tc.cid, ctx)
				if err != nil {
					t.Fatalf("%s kp=%d generate failed: %v", tc.cid, kp, err)
				}
				ans, ok := vc2x2PureSolve(tc.cid, q.Question)
				if !ok {
					t.Fatalf("%s kp=%d unsupported prompt: %q (expected %q)", tc.cid, kp, q.Question, q.Answer)
				}
				res := router.Grade(grader.GradingNumeric, q.Answer, ans)
				if !res.Correct {
					t.Fatalf("%s kp=%d mismatch prompt=%q solved=%q expected=%q", tc.cid, kp, q.Question, ans, q.Answer)
				}
			}
		}
	}
}

// vc2x2SolveLanternLessonQuizItem solves a Lantern 3-dimension lesson check item
// strictly from its visible JSON fields (rows, width, prompt, options) without
// inspecting any server-side answer key.
func vc2x2SolveLanternLessonQuizItem(lessonObj map[string]any, prompt string, rows, width int) (string, string, []string, bool) {
	if opts, ok := lessonObj["options"].([]any); ok && len(opts) > 0 {
		if rows <= 0 || width <= 0 {
			nums := vcNativeDigitsRe.FindAllString(prompt, -1)
			if len(nums) >= 2 {
				a, _ := strconv.Atoi(nums[0])
				b, _ := strconv.Atoi(nums[1])
				if a > b {
					width, rows = a, b
				} else {
					rows, width = a, b
				}
			}
		}
		if rows > 0 && width > 10 {
			tens := (width / 10) * 10
			ones := width % 10
			t1a := fmt.Sprintf("%d × %d", rows, tens)
			t1b := fmt.Sprintf("%d × %d", tens, rows)
			t2a := fmt.Sprintf("%d × %d", rows, ones)
			t2b := fmt.Sprintf("%d × %d", ones, rows)
			for _, rawOpt := range opts {
				om, ok := rawOpt.(map[string]any)
				if !ok {
					continue
				}
				terms, _ := om["terms"].([]any)
				var counts []string
				for _, tr := range terms {
					ts, _ := tr.(string)
					switch ts {
					case t1a, t1b:
						counts = append(counts, strconv.Itoa(rows*tens))
					case t2a, t2b:
						counts = append(counts, strconv.Itoa(rows*ones))
					}
				}
				if len(counts) == 2 {
					id, _ := om["id"].(string)
					return "", id, counts, true
				}
			}
		}
		return "", "", nil, false
	}
	if rows > 0 && width > 0 {
		return strconv.Itoa(rows * width), "", nil, true
	}
	nums := vcNativeDigitsRe.FindAllString(prompt, -1)
	if len(nums) >= 2 {
		a, e1 := strconv.Atoi(nums[0])
		b, e2 := strconv.Atoi(nums[1])
		if e1 == nil && e2 == nil {
			return strconv.Itoa(a * b), "", nil, true
		}
	}
	return "", "", nil, false
}

func TestGrade4VCPureSolveUpperGrade4Exhaustive(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	fractions.Register(reg)
	geometry.Register(reg)
	prealgebra.Register(reg)
	router := grader.NewRouter()
	cases := []struct {
		cid string
		kps []int
		gt  grader.GradingType
	}{
		{"arith.dec.intro", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.dec.compare", []int{0, 1, 2}, grader.GradingComparison},
		{"geo.quad.perimeter", []int{0, 1}, grader.GradingNumeric},
		{"geo.quad.area", []int{0, 1, 2}, grader.GradingNumeric},
		{"geo.basic.points_lines", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"geo.basic.angles", []int{0, 1, 2, 3}, grader.GradingMultipleChoice},
		{"geo.quad.types", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"geo.triangle.types", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"geo.transform.symmetry", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"frac.mixed.convert", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.div.remainder", []int{0, 1}, grader.GradingNumeric},
		{"arith.div.interpret_remainder", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.div.partial_quotients", []int{0, 1, 2, 3}, grader.GradingNumeric},
		{"arith.div.long", []int{0, 1, 2, 4}, grader.GradingNumeric},
		{"arith.ops.fact_families", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.factor.multiple", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"arith.factor.prime", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"arith.factor.composite", []int{0, 1, 2}, grader.GradingMultipleChoice},
		{"arith.order_ops.basic", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.place.tens", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.time.elapsed", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.div.concept", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.money.change", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.place.thousands", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.place.expanded", []int{0, 1, 2, 3}, grader.GradingNumeric},
		{"arith.round.thousands", []int{0, 1, 2}, grader.GradingNumeric},
		{"arith.add.four_digit", []int{0, 1, 2, 3, 4}, grader.GradingNumeric},
		{"arith.sub.zeros", []int{0, 1, 2, 3}, grader.GradingNumeric},
		{"arith.word.multi_step", []int{0, 1, 2, 3, 4}, grader.GradingNumeric},
		{"prealg.measure.convert", []int{0, 1, 2, 3, 4}, grader.GradingNumeric},
	}
	for _, tc := range cases {
		for _, kp := range tc.kps {
			for i := 0; i < 120; i++ {
				ctx := generator.GeneratorContext{Seed: int64(99000 + kp*1000 + i), Difficulty: 0.45, Grade4: true, KPOrdinal: kp}
				q, err := reg.GenerateContext(tc.cid, ctx)
				if err != nil {
					t.Fatalf("%s kp=%d generate failed: %v", tc.cid, kp, err)
				}
				ans, ok := vc2x2PureSolve(tc.cid, q.Question)
				if !ok {
					t.Fatalf("%s kp=%d unsupported prompt: %q (expected %q)", tc.cid, kp, q.Question, q.Answer)
				}
				gt := tc.gt
				gradeAns := ans
				if strings.Contains(q.Question, "\nA)") || strings.Contains(q.Question, "\n\nA)") {
					gt = grader.GradingMultipleChoice
					// Map MC letter ("A".."D") to option text when generator stores text as Answer (matching engine.GradeAnswerForQuestion).
					upperAns := strings.ToUpper(strings.TrimSpace(q.Answer))
					if len(ans) == 1 && upperAns != "A" && upperAns != "B" && upperAns != "C" && upperAns != "D" {
						for _, om := range vcNativeOptionRe.FindAllStringSubmatch(q.Question, -1) {
							if strings.EqualFold(om[1], ans) {
								gradeAns = strings.TrimSpace(om[2])
								break
							}
						}
					}
				} else if tc.cid == "geo.transform.symmetry" {
					gt = grader.GradingNumeric
				}
				if tc.cid == "arith.div.long" && strings.Contains(q.Answer, " R ") {
					if !strings.EqualFold(strings.TrimSpace(ans), strings.TrimSpace(q.Answer)) {
						t.Fatalf("%s kp=%d mismatch prompt=%q solved=%q expected=%q", tc.cid, kp, q.Question, ans, q.Answer)
					}
					continue
				}
				res := router.Grade(gt, q.Answer, gradeAns)
				if !res.Correct {
					t.Fatalf("%s kp=%d mismatch prompt=%q solved=%q expected=%q", tc.cid, kp, q.Question, ans, q.Answer)
				}
			}
		}
	}
}
