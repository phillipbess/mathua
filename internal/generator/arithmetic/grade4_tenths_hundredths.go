package arithmetic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// grade4TenthsHundredths serves Grade 4 (4.NF.5) equivalent tenths/hundredths
// and adding fractions with denominators 10 and 100 behind ctx.Grade4.
//
// KP 1: Rewrite tenths as hundredths AND hundredths as tenths (50/50 contrast
//
//	so blind x10 fails; requires full equivalent fraction with exact target denominator).
//
// KP 2: Add tenths + hundredths with sum < 1 (randomized order, single- and two-digit hundredths).
// KP 3: Add tenths + hundredths across 1 whole (mix of sum < 1 and sum > 1, bare + story).
func grade4TenthsHundredths(kp int, retryFocus string) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}

	switch mode {
	case 1:
		// 50/50 tenths -> hundredths vs. hundredths -> tenths across proper (1..9, 60%)
		// and 1-to-2-whole improper tenths (11..19, 40%) so every item fits on the 1- or
		// 2-whole 10x10 hundred-grid workbench -> 24 distinct items (12 per direction).
		// Exclude worked examples (3/10=30/100, 4/10=40/100, 70/100=7/10, 12/10=120/100,
		// 140/100=14/10) and ThinkPrompt (5/10) symmetrically in both directions.
		proper := []int{1, 2, 6, 8, 9}
		improper := []int{11, 13, 15, 16, 17, 18, 19}
		var a int
		if rand.Intn(5) < 3 {
			a = proper[rand.Intn(len(proper))]
		} else {
			a = improper[rand.Intn(len(improper))]
		}
		toHundredths := rand.Intn(2) == 0
		switch retryFocus {
		case "dec_rename_to_hundredths":
			toHundredths = true
		case "dec_rename_to_tenths":
			toHundredths = false
		}
		if toHundredths {
			q := fmt.Sprintf("Write %d/10 as an equivalent fraction with denominator 100.", a)
			ans := fmt.Sprintf("%d/100", a*10)
			expl := fmt.Sprintf("Each tenth splits into 10 hundredths. Multiply both numerator and denominator by 10: %d/10 = (%d x 10)/(10 x 10) = %d/100.", a, a, a*10)
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "tenths_to_hundredths", "a": strconv.Itoa(a),
					"num": strconv.Itoa(a * 10), "den": "100", "answer": ans,
				},
			}
		}
		q := fmt.Sprintf("Write %d/100 as an equivalent fraction with denominator 10.", a*10)
		ans := fmt.Sprintf("%d/10", a)
		expl := fmt.Sprintf("Every 10 hundredths make 1 tenth. Divide both numerator and denominator by 10: %d/100 = (%d / 10)/(100 / 10) = %d/10.", a*10, a*10, a)
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "hundredths_to_tenths", "a": strconv.Itoa(a),
				"num": strconv.Itoa(a), "den": "10", "answer": ans,
			},
		}

	case 2:
		// Add tenths + hundredths with sum < 1 (randomized order, single- and two-digit hundredths).
		// Exclude worked examples: 3/10 + 4/100 and 4/10 + 25/100.
		var a, b, total int
		for {
			a = w12R(1, 8)
			if rand.Intn(3) == 0 {
				b = w12R(1, 9)
			} else {
				b = w12R(11, 89)
				if b%10 == 0 {
					b++
				}
			}
			total = a*10 + b
			if total >= 100 {
				continue
			}
			if (a == 3 && b == 4) || (a == 4 && b == 25) || (a == 2 && b == 7) {
				continue
			}
			break
		}
		ans := fmt.Sprintf("%d/100", total)
		var q, expl, order string
		if rand.Intn(2) == 0 {
			order = "tenths_first"
			q = fmt.Sprintf("Add: %d/10 + %d/100. Write your answer as a fraction.", a, b)
			expl = fmt.Sprintf("First rewrite %d/10 as hundredths: %d/10 = %d/100. Then add the numerators over 100: %d/100 + %d/100 = %d/100.",
				a, a, a*10, a*10, b, total)
		} else {
			order = "hundredths_first"
			q = fmt.Sprintf("Add: %d/100 + %d/10. Write your answer as a fraction.", b, a)
			expl = fmt.Sprintf("First rewrite %d/10 as hundredths: %d/10 = %d/100. Then add the numerators over 100: %d/100 + %d/100 = %d/100.",
				a, a, a*10, b, a*10, total)
		}
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "add_under_one", "order": order,
				"a": strconv.Itoa(a), "b": strconv.Itoa(b),
				"sum_num": strconv.Itoa(total), "answer": ans,
			},
		}

	default:
		// KP 3: Mix 50% sum > 1, 30% sum < 1 and 20% exact 1 whole (100/100, e.g. 4/10 + 60/100),
		// across bare sums and word stories, with randomized addend order in all three buckets.
		// Include trailing-zero hundredths (e.g. 4/10 + 50/100, 4/10 + 70/100) in both < 1 and
		// > 1 buckets so a trailing 0 in the hundredths numerator never predicts 100/100.
		roll := rand.Intn(10)
		var a, b, total int
		switch {
		case roll < 5:
			wantTrailingZero := rand.Intn(10) < 3
			for {
				a = w12R(4, 9)
				if wantTrailingZero {
					b = w12R(2, 9) * 10
				} else {
					b = w12R(15, 95)
					if b%10 == 0 {
						b++
					}
				}
				total = a*10 + b
				if total <= 100 || total >= 190 {
					continue
				}
				if (a == 7 && b == 45) || (a == 6 && b == 55) {
					continue
				}
				break
			}
		case roll < 7:
			a = w12R(1, 9)
			b = (10 - a) * 10
			total = 100
		default:
			wantTrailingZero := rand.Intn(10) < 3
			for {
				a = w12R(2, 7)
				if wantTrailingZero {
					b = w12R(1, 7) * 10
				} else {
					b = w12R(11, 79)
					if b%10 == 0 {
						b++
					}
				}
				total = a*10 + b
				if total < 50 || total >= 100 {
					continue
				}
				if (a == 4 && b == 25) || (a == 3 && b == 4) {
					continue
				}
				break
			}
		}
		ans := fmt.Sprintf("%d/100", total)
		tenthsFirst := rand.Intn(2) == 0
		firstStr := fmt.Sprintf("%d/10", a)
		secondStr := fmt.Sprintf("%d/100", b)
		if !tenthsFirst {
			firstStr, secondStr = secondStr, firstStr
		}
		type story struct{ setup, unit, ask string }
		stories := []story{
			{"A rain gauge collects %s inch of rain in the morning and %s inch in the afternoon.", "inch", "How much rain did the gauge collect altogether? Write your answer as a fraction."},
			{"A lantern ribbon has a %s-meter strip joined to a %s-meter strip.", "meter", "What is the total length of the ribbon, in meters? Write your answer as a fraction."},
			{"A trail runner covers %s kilometer before resting and %s kilometer after resting.", "kilometer", "What total distance did the runner cover, in kilometers? Write your answer as a fraction."},
		}
		var q, kind string
		if rand.Intn(3) == 0 {
			kind = "add_cross_one_bare"
			q = fmt.Sprintf("Add: %s + %s. Write your answer as a fraction.", firstStr, secondStr)
		} else {
			kind = "add_cross_one_story"
			st := stories[rand.Intn(len(stories))]
			q = fmt.Sprintf(st.setup+" "+st.ask, firstStr, secondStr)
		}
		var expl string
		if total > 100 {
			expl = fmt.Sprintf("Rewrite %d/10 as %d/100 so both fractions share denominator 100. Add the numerators: %d/100 + %d/100 = %d/100 (or 1 %d/100).",
				a, a*10, a*10, b, total, total-100)
		} else if total == 100 {
			expl = fmt.Sprintf("Rewrite %d/10 as %d/100 so both fractions share denominator 100. Add the numerators: %d/100 + %d/100 = 100/100 (1 whole).",
				a, a*10, a*10, b)
		} else {
			expl = fmt.Sprintf("Rewrite %d/10 as %d/100 so both fractions share denominator 100. Add the numerators: %d/100 + %d/100 = %d/100.",
				a, a*10, a*10, b, total)
		}
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": kind, "a": strconv.Itoa(a), "b": strconv.Itoa(b),
				"sum_num": strconv.Itoa(total), "over_one": strconv.FormatBool(total > 100),
				"exact_one": strconv.FormatBool(total == 100),
				"answer":    ans,
			},
		}
	}
}
