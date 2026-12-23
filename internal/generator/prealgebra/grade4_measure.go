package prealgebra

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// grade4MeasureConvert serves Grade 4 (4.MD.1-2) within-system measurement
// conversions (metric, customary and time) behind ctx.Grade4.
//
// KP 1: Metric larger-to-smaller (km->m, m->cm, kg->g, L->mL), direct + mixed-unit
//
//	including placeholder-zero traps (e.g. 2 m 5 cm = 205 cm, 3 km 45 m = 3045 m).
//
// KP 2: Customary & time larger-to-smaller (ft->in, yd->ft, lb->oz, hr->min, min->sec),
//
//	direct + mixed-unit with single-digit multiplier (honest to arith.mult.double).
//
// KP 3: Two-step measurement word problems (4.MD.2) with identical setups contrasting
//
//	add ("altogether") vs. subtract ("longer / heavier / more") and randomized order.
func grade4MeasureConvert(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 4 {
		mode = 1 + rand.Intn(4)
	}

	type unitPair struct {
		bigLabel   string
		smallLabel string
		bigShort   string
		smallShort string
		factor     int
		noun       string
		cmpWord    string
	}

	metricUnits := []unitPair{
		{"kilometers", "meters", "km", "m", 1000, "trail section", "longer"},
		{"meters", "centimeters", "m", "cm", 100, "wooden plank", "longer"},
		{"kilograms", "grams", "kg", "g", 1000, "supply crate", "heavier"},
		{"liters", "milliliters", "L", "mL", 1000, "water jug", "more"},
	}

	custTimeUnits := []unitPair{
		{"feet", "inches", "ft", "in", 12, "harbor beam", "longer"},
		{"yards", "feet", "yd", "ft", 3, "dock line", "longer"},
		{"pounds", "ounces", "lb", "oz", 16, "anchor bag", "heavier"},
		{"hours", "minutes", "hr", "min", 60, "ferry shift", "longer"},
		{"minutes", "seconds", "min", "sec", 60, "signal timer", "longer"},
	}

	switch mode {
	case 1:
		// Balance metric conversion factors 50/50 between x100 (m->cm) and x1000 ({km->m, kg->g, L->mL})
		// so ignoring units and guessing x1000 never exceeds 50%.
		var u unitPair
		if rand.Intn(2) == 0 {
			u = metricUnits[1] // m -> cm (factor 100)
		} else {
			thous := []unitPair{metricUnits[0], metricUnits[2], metricUnits[3]}
			u = thous[rand.Intn(len(thous))]
		}
		if rand.Intn(3) == 0 {
			// Direct whole-unit metric conversion (n in 2..9)
			n := 2 + rand.Intn(8)
			ans := n * u.factor
			q := fmt.Sprintf("Convert %d %s to %s. (enter a number)", n, u.bigLabel, u.smallLabel)
			expl := fmt.Sprintf("1 %s equals %d %s, so multiply %d x %d = %d %s.",
				u.bigShort, u.factor, u.smallLabel, n, u.factor, ans, u.smallLabel)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "metric_direct", "big": strconv.Itoa(n), "extra": "0",
					"factor": strconv.Itoa(u.factor), "from": u.bigShort, "to": u.smallShort,
					"answer": strconv.Itoa(ans),
				},
			}
		}
		// Mixed-unit metric conversion with placeholder-zero traps across BOTH factor 100 and factor 1000
		// (including single-digit extra 2..9 on factor 1000 like 3 km 5 m = 3,005 m so extra <= 9 never leaks factor 100).
		var n, extra int
		for {
			n = 2 + rand.Intn(7) // 2..8
			if u.factor == 100 {
				if rand.Intn(2) == 0 {
					extra = 2 + rand.Intn(8) // 2..9 cm -> placeholder zero (e.g. 205 cm)
				} else {
					extra = 12 + rand.Intn(83) // 12..94 cm
				}
				if n == 3 && extra == 40 {
					continue // worked example
				}
				if n == 4 && extra == 5 {
					continue // ThinkPrompt
				}
			} else {
				r := rand.Intn(3)
				if r == 0 {
					extra = 2 + rand.Intn(8) // 2..9 -> double placeholder zero (e.g. 3,005 m)
				} else if r == 1 {
					extra = 15 + rand.Intn(80) // 15..94 -> single placeholder zero (e.g. 3,045 m)
				} else {
					extra = (12 + rand.Intn(82)) * 10 // 120..930
				}
				if n == 2 && extra == 50 {
					continue // worked example
				}
			}
			break
		}
		ans := n*u.factor + extra
		q := fmt.Sprintf("Convert %d %s %d %s to %s. (enter a number)", n, u.bigShort, extra, u.smallShort, u.smallLabel)
		expl := fmt.Sprintf("First convert %d %s: %d x %d = %d %s. Then add the extra %d %s: %d + %d = %d %s.",
			n, u.bigShort, n, u.factor, n*u.factor, u.smallShort, extra, u.smallShort, n*u.factor, extra, ans, u.smallLabel)
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "metric_mixed", "big": strconv.Itoa(n), "extra": strconv.Itoa(extra),
				"factor": strconv.Itoa(u.factor), "from": u.bigShort, "to": u.smallShort,
				"answer": strconv.Itoa(ans),
			},
		}

	case 2:
		// Weight time (factor 60) as 1/4 alongside ft->in, yd->ft and lb->oz so factor 60 is balanced.
		var u unitPair
		switch rand.Intn(4) {
		case 0:
			u = custTimeUnits[0] // ft -> in
		case 1:
			u = custTimeUnits[1] // yd -> ft
		case 2:
			u = custTimeUnits[2] // lb -> oz
		default:
			u = custTimeUnits[3+rand.Intn(2)] // hr -> min or min -> sec
		}
		if rand.Intn(3) == 0 {
			// Direct customary or time conversion (n in 2..9, strictly 2-digit x 1-digit)
			n := 2 + rand.Intn(8)
			ans := n * u.factor
			q := fmt.Sprintf("Convert %d %s to %s. (enter a number)", n, u.bigLabel, u.smallLabel)
			expl := fmt.Sprintf("1 %s equals %d %s, so multiply %d x %d = %d %s.",
				u.bigShort, u.factor, u.smallLabel, n, u.factor, ans, u.smallLabel)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "cust_time_direct", "big": strconv.Itoa(n), "extra": "0",
					"factor": strconv.Itoa(u.factor), "from": u.bigShort, "to": u.smallShort,
					"answer": strconv.Itoa(ans),
				},
			}
		}
		var n, extra int
		for {
			n = 2 + rand.Intn(6) // 2..7
			switch u.factor {
			case 3:
				extra = 1 + rand.Intn(2) // 1..2 ft
			case 12:
				extra = 1 + rand.Intn(11) // 1..11 in
			case 16:
				extra = 1 + rand.Intn(15) // 1..15 oz
			default: // 60
				if rand.Intn(3) == 0 {
					extra = 1 + rand.Intn(9) // 1..9
				} else {
					extra = 12 + rand.Intn(43) // 12..54
				}
			}
			if (u.bigShort == "ft" && n == 2 && extra == 7) || (u.bigShort == "hr" && n == 3 && extra == 20) {
				continue // worked examples
			}
			if u.bigShort == "lb" && n == 3 && extra == 4 {
				continue // ThinkPrompt
			}
			break
		}
		ans := n*u.factor + extra
		q := fmt.Sprintf("Convert %d %s %d %s to %s. (enter a number)", n, u.bigShort, extra, u.smallShort, u.smallLabel)
		expl := fmt.Sprintf("First convert %d %s: %d x %d = %d %s. Then add the extra %d %s: %d + %d = %d %s.",
			n, u.bigShort, n, u.factor, n*u.factor, u.smallShort, extra, u.smallShort, n*u.factor, extra, ans, u.smallLabel)
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "cust_time_mixed", "big": strconv.Itoa(n), "extra": strconv.Itoa(extra),
				"factor": strconv.Itoa(u.factor), "from": u.bigShort, "to": u.smallShort,
				"answer": strconv.Itoa(ans),
			},
		}

	case 4:
		// KP 4 (4.MD.1): Measurement conversion tables across metric, customary and time.
		// Mixes forward lookup (60%: N big = ? small) and reverse lookup (40%: ? big = M small).
		allUnits := append(append([]unitPair{}, metricUnits...), custTimeUnits...)
		u := allUnits[rand.Intn(len(allUnits))]
		anchors := [][3]int{{1, 2, 3}, {2, 4, 6}, {1, 3, 5}}
		rowSet := anchors[rand.Intn(len(anchors))]
		var target int
		for {
			target = 4 + rand.Intn(6) // 4..9
			if target == rowSet[0] || target == rowSet[1] || target == rowSet[2] {
				continue
			}
			if u.bigShort == "ft" && (target == 5 || target == 6) {
				continue // worked examples (5 ft = 60 in and 6 ft = 72 in)
			}
			break
		}
		targetSmall := target * u.factor
		tbl := fmt.Sprintf("%d %s = %d %s | %d %s = %d %s | %d %s = %d %s",
			rowSet[0], u.bigShort, rowSet[0]*u.factor, u.smallShort,
			rowSet[1], u.bigShort, rowSet[1]*u.factor, u.smallShort,
			rowSet[2], u.bigShort, rowSet[2]*u.factor, u.smallShort)
		if rand.Intn(10) < 6 {
			q := fmt.Sprintf("Complete this conversion table for %s and %s: %s | %d %s = ? %s. What number replaces ? (enter a number)",
				u.bigLabel, u.smallLabel, tbl, target, u.bigShort, u.smallShort)
			expl := fmt.Sprintf("Each 1 %s equals %d %s in the table, so %d %s = %d x %d = %d %s.",
				u.bigShort, u.factor, u.smallLabel, target, u.bigShort, target, u.factor, targetSmall, u.smallShort)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(targetSmall), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "table_forward", "big": strconv.Itoa(target), "factor": strconv.Itoa(u.factor),
					"from": u.bigShort, "to": u.smallShort, "answer": strconv.Itoa(targetSmall),
				},
			}
		}
		if u.bigShort == "lb" {
			// Keep lb/oz reverse lookups Grade-4 accessible via doubling a shown
			// table row (2 lb = 32 oz -> 4 lb = 64 oz or 3 lb = 48 oz -> 6 lb = 96 oz)
			// rather than requiring Grade 5 two-digit division by 16.
			rowSet = [3]int{1, 2, 3}
			baseRow := 2
			if rand.Intn(2) == 0 {
				baseRow = 3
			}
			target = baseRow * 2
			targetSmall = target * u.factor
			tbl = fmt.Sprintf("%d %s = %d %s | %d %s = %d %s | %d %s = %d %s",
				rowSet[0], u.bigShort, rowSet[0]*u.factor, u.smallShort,
				rowSet[1], u.bigShort, rowSet[1]*u.factor, u.smallShort,
				rowSet[2], u.bigShort, rowSet[2]*u.factor, u.smallShort)
			q := fmt.Sprintf("Complete this conversion table for %s and %s: %s | ? %s = %d %s. What number replaces ? (enter a number)",
				u.bigLabel, u.smallLabel, tbl, u.bigShort, targetSmall, u.smallShort)
			expl := fmt.Sprintf("In the table, %d %s = %d %s. Doubling %d %s gives %d %s, so doubling %d %s gives %d %s.",
				baseRow, u.bigShort, baseRow*u.factor, u.smallShort, baseRow*u.factor, u.smallShort, targetSmall, u.smallShort, baseRow, u.bigShort, target, u.bigShort)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(target), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "table_reverse", "big": strconv.Itoa(target), "factor": strconv.Itoa(u.factor),
					"from": u.bigShort, "to": u.smallShort, "answer": strconv.Itoa(target),
				},
			}
		}
		q := fmt.Sprintf("Complete this conversion table for %s and %s: %s | ? %s = %d %s. What number replaces ? (enter a number)",
			u.bigLabel, u.smallLabel, tbl, u.bigShort, targetSmall, u.smallShort)
		expl := fmt.Sprintf("Each 1 %s equals %d %s in the table, so divide %d by %d: %d / %d = %d %s.",
			u.bigShort, u.factor, u.smallLabel, targetSmall, u.factor, targetSmall, u.factor, target, u.bigShort)
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(target), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "table_reverse", "big": strconv.Itoa(target), "factor": strconv.Itoa(u.factor),
				"from": u.bigShort, "to": u.smallShort, "answer": strconv.Itoa(target),
			},
		}

	default:
		// KP 3: Two-step measurement stories (4.MD.2).
		// Sample unit, mixed quantity, single-unit quantity and presentation order ONCE BEFORE
		// flipping 50/50 between add ("altogether") and subtract ("longer/heavier/more").
		pool := []unitPair{
			metricUnits[0],   // km / m
			metricUnits[1],   // m / cm
			metricUnits[2],   // kg / g
			metricUnits[3],   // L / mL
			custTimeUnits[0], // ft / in
			custTimeUnits[2], // lb / oz
			custTimeUnits[3], // hr / min
		}
		u := pool[rand.Intn(len(pool))]
		var bigVal, extraVal, mixedTotal, otherSmall int
		for {
			bigVal = 2 + rand.Intn(4) // 2..5
			switch u.factor {
			case 1000:
				if rand.Intn(2) == 0 {
					extraVal = 25 + rand.Intn(70) // placeholder zero: 25..94
				} else {
					extraVal = (12 + rand.Intn(75)) * 10 // 120..860
				}
				mixedTotal = bigVal*1000 + extraVal
				if rand.Intn(2) == 0 {
					otherSmall = (8 + rand.Intn(bigVal*10-10)) * 100 // smaller than mixed
				} else {
					otherSmall = mixedTotal + (4+rand.Intn(12))*100 // larger than mixed
				}
			case 100:
				if rand.Intn(2) == 0 {
					extraVal = 4 + rand.Intn(6) // 4..9 cm
				} else {
					extraVal = 15 + rand.Intn(75) // 15..89 cm
				}
				mixedTotal = bigVal*100 + extraVal
				if rand.Intn(2) == 0 {
					otherSmall = 65 + rand.Intn(mixedTotal-85)
				} else {
					otherSmall = mixedTotal + 25 + rand.Intn(140)
				}
			case 60:
				extraVal = 5 + rand.Intn(45)
				mixedTotal = bigVal*60 + extraVal
				if rand.Intn(2) == 0 {
					otherSmall = 35 + rand.Intn(mixedTotal-55)
				} else {
					otherSmall = mixedTotal + 20 + rand.Intn(85)
				}
			case 16:
				extraVal = 2 + rand.Intn(13)
				mixedTotal = bigVal*16 + extraVal
				if rand.Intn(2) == 0 {
					otherSmall = 18 + rand.Intn(mixedTotal-28)
				} else {
					otherSmall = mixedTotal + 12 + rand.Intn(32)
				}
			default: // 12 (ft/in)
				extraVal = 2 + rand.Intn(9)
				mixedTotal = bigVal*12 + extraVal
				if rand.Intn(2) == 0 {
					otherSmall = 14 + rand.Intn(mixedTotal-22)
				} else {
					otherSmall = mixedTotal + 10 + rand.Intn(28)
				}
			}
			diff := mixedTotal - otherSmall
			if diff < 0 {
				diff = -diff
			}
			if diff >= 12 && diff != mixedTotal && diff != otherSmall && otherSmall >= 14 && mixedTotal+otherSmall <= 9500 {
				// Exclude worked example (2 m 35 cm and 180 cm) and ThinkPrompt (2 L 50 mL and 1800 mL)
				if u.bigShort == "m" && bigVal == 2 && extraVal == 35 && otherSmall == 180 {
					continue
				}
				if u.bigShort == "L" && bigVal == 2 && extraVal == 50 && otherSmall == 1800 {
					continue
				}
				break
			}
		}

		mixedStr := fmt.Sprintf("%d %s %d %s", bigVal, u.bigShort, extraVal, u.smallShort)
		otherStr := fmt.Sprintf("%d %s", otherSmall, u.smallShort)
		mixedFirst := rand.Intn(2) == 0
		var labelA, labelB string
		if mixedFirst {
			labelA, labelB = mixedStr, otherStr
		} else {
			labelA, labelB = otherStr, mixedStr
		}

		// Verb phrasing matched cleanly to unit type
		verbA := "measures"
		if u.bigShort == "kg" || u.bigShort == "lb" {
			verbA = "weighs"
		} else if u.bigShort == "L" {
			verbA = "holds"
		} else if u.bigShort == "hr" {
			verbA = "lasts"
		}

		if rand.Intn(2) == 0 {
			ans := mixedTotal + otherSmall
			q := fmt.Sprintf("The first %s %s %s and the second %s %s %s. What is their combined total in %s altogether? (enter a number)",
				u.noun, verbA, labelA, u.noun, verbA, labelB, u.smallLabel)
			expl := fmt.Sprintf("Step 1: Convert %s to %s: %d x %d + %d = %d %s. Step 2: Add both amounts in %s: %d + %d = %d %s.",
				mixedStr, u.smallLabel, bigVal, u.factor, extraVal, mixedTotal, u.smallShort, u.smallLabel, mixedTotal, otherSmall, ans, u.smallLabel)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "word_add", "big": strconv.Itoa(bigVal), "extra": strconv.Itoa(extraVal),
					"factor": strconv.Itoa(u.factor), "mixed_total": strconv.Itoa(mixedTotal),
					"other": strconv.Itoa(otherSmall), "from": u.bigShort, "to": u.smallShort,
					"answer": strconv.Itoa(ans),
				},
			}
		}

		hi, lo := mixedTotal, otherSmall
		if lo > hi {
			hi, lo = lo, hi
		}
		ans := hi - lo
		q := fmt.Sprintf("The first %s %s %s and the second %s %s %s. How many %s %s is the larger %s than the smaller one? (enter a number)",
			u.noun, verbA, labelA, u.noun, verbA, labelB, u.smallLabel, u.cmpWord, u.noun)
		expl := fmt.Sprintf("Step 1: Convert %s to %s: %d x %d + %d = %d %s. Step 2: Subtract the smaller amount from the larger amount: %d - %d = %d %s.",
			mixedStr, u.smallLabel, bigVal, u.factor, extraVal, mixedTotal, u.smallShort, hi, lo, ans, u.smallLabel)
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "word_sub", "big": strconv.Itoa(bigVal), "extra": strconv.Itoa(extraVal),
				"factor": strconv.Itoa(u.factor), "mixed_total": strconv.Itoa(mixedTotal),
				"other": strconv.Itoa(otherSmall), "from": u.bigShort, "to": u.smallShort,
				"answer": strconv.Itoa(ans),
			},
		}
	}
}
