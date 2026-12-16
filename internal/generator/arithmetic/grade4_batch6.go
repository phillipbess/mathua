package arithmetic

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func g4CommaInt(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%d,%03d", n/1000, n%1000)
	}
	return strconv.Itoa(n)
}

// grade4PlaceTensProblem serves Grade 4 tens-and-ones place value split by KP:
// KP 1 asks for the value of a named digit in a 2-digit number WITHOUT naming
// its place (~50% tens, ~50% ones), excluding worked 47/74 and KP 2 numbers.
// KP 2 tests comparing and composing tens/ones (including trading 10 ones).
func grade4PlaceTensProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		// Exclude worked 47, 74, 33 and every 2-digit number appearing in KP 2 MC.
		reserved := map[int]bool{
			47: true, 74: true, 33: true,
			36: true, 63: true, 52: true, 25: true, 44: true, 58: true, 29: true, 92: true, 60: true,
		}
		var t, o, n int
		for {
			t = 1 + rand.Intn(9)
			o = 1 + rand.Intn(9)
			n = t*10 + o
			if t != o && !reserved[n] {
				break
			}
		}
		askTens := rand.Intn(2) == 0
		d, u, name, val := o, 1, "ones", o
		expl := fmt.Sprintf("In %d, the digit %d sits in the ones place (%s = %d).", n, d, g4Plural(d, "one", "ones"), val)
		if askTens {
			d, u, name, val = t, 10, "tens", t*10
			expl = fmt.Sprintf("In %d, the digit %d sits in the tens place (%s = %d).", n, d, g4Plural(d, "ten", "tens"), val)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("In the number %d, what is the value of the digit %d? (enter a number)", n, d),
			Answer:      strconv.Itoa(val),
			Explanation: expl,
			Facts:       map[string]string{"n": strconv.Itoa(n), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(u), "value": strconv.Itoa(val), "label": name},
			KPOrdinal:   kp,
		}
	}

	items := []g4ArithChoice{
		{
			stem:        "How does the value of the digit 6 in 63 compare with the value of the digit 6 in 36?",
			correct:     "In 63 it is worth 60; in 36 it is worth 6",
			distractors: [3]string{"In 63 it is worth 6; in 36 it is worth 60", "Both 6s have the exact same place value of 6", "In 63 the 6 is worth 63 and in 36 the 6 is worth 36"},
			explanation: "Place determines value: in 63 the 6 is in the tens place (6 tens = 60), whereas in 36 the 6 is in the ones place (6 ones = 6).",
		},
		{
			stem:        "Which number has 5 tens and 2 ones?",
			correct:     "52",
			distractors: [3]string{"25", "7", "50"},
			explanation: "5 tens equals 50 and 2 ones equals 2, so 50 + 2 = 52 (whereas 25 has 2 tens and 5 ones).",
		},
		{
			stem:        "What number equals 3 tens and 14 ones?",
			correct:     "44",
			distractors: [3]string{"34", "134", "314"},
			explanation: "Trade 10 of the 14 ones for 1 extra ten: 3 tens + 1 ten + 4 ones = 4 tens and 4 ones = 44.",
		},
		{
			stem:        "What number equals 4 tens and 18 ones?",
			correct:     "58",
			distractors: [3]string{"418", "22", "48"},
			explanation: "Trade 10 of the 18 ones for 1 extra ten: 4 tens + 1 ten + 8 ones = 5 tens and 8 ones = 58.",
		},
		{
			stem:        "What does the 0 in 60 tell you?",
			correct:     "There are 6 tens and 0 ones, keeping 6 in the tens place",
			distractors: [3]string{"There are 0 tens and 6 ones, so the number is just 6", "You can drop the 0 and keep the same value because 0 means nothing", "There are 60 single tens bundled together inside the number"},
			explanation: "The 0 holds the ones place (0 ones) so the 6 sits in the tens place with value 60.",
		},
		{
			stem:        "Which number is made from 2 tens and 9 ones?",
			correct:     "29",
			distractors: [3]string{"92", "209", "290"},
			explanation: "2 tens equals 20 and 9 ones equals 9, giving 20 + 9 = 29 (whereas 92 has 9 tens and 2 ones).",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
}

// grade4PlaceExpandedProblem serves Grade 4 (4.NBT.2) expanded form split by KP:
// KP 1 expands a 4-digit number (2, 3 or 4 nonzero digits, excluding worked
// 4,305 and 6,048), KP 2 recombines expanded form (including missing places)
// into a single whole number and KP 0 mixes both.
func grade4PlaceExpandedProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	// Partition thousands digit by KP (KP 1 odd: 1,3,5,7,9; KP 2 even: 2,4,6,8)
	// so KP 1 and KP 2 share zero 4-digit numbers.
	oddTh := []int{1, 3, 5, 7, 9}
	evenTh := []int{2, 4, 6, 8}
	drawNumber := func() int {
		for {
			shape := rand.Intn(10)
			th := oddTh[rand.Intn(len(oddTh))]
			if mode == 2 {
				th = evenTh[rand.Intn(len(evenTh))]
			}
			h := 1 + rand.Intn(9)
			t := 1 + rand.Intn(9)
			o := 1 + rand.Intn(9)
			switch {
			case shape < 2: // 20%: 2 nonzero digits (e.g. 5,008 or 7,400 or 6,030)
				switch rand.Intn(3) {
				case 0:
					h, t = 0, 0
				case 1:
					t, o = 0, 0
				default:
					h, o = 0, 0
				}
			case shape < 6: // 40%: 3 nonzero digits (missing hundreds, tens or ones)
				switch rand.Intn(3) {
				case 0:
					h = 0
				case 1:
					t = 0
				default:
					o = 0
				}
			default: // 40%: all 4 nonzero digits
			}
			n := th*1000 + h*100 + t*10 + o
			if n != 4305 && n != 6048 {
				return n
			}
		}
	}
	n := drawNumber()
	_, texts := expandedParts(n)
	commaParts := make([]string, len(texts))
	for i, s := range texts {
		v, _ := strconv.Atoi(s)
		commaParts[i] = g4CommaInt(v)
	}
	nFmt := g4CommaInt(n)
	if mode == 1 {
		ans := strings.Join(texts, ",")
		return generator.Problem{
			Question:    fmt.Sprintf("Write %s as a sum of its nonzero place values, largest first. Skip zero digits. Enter the values separated by commas or plus signs (for example 4000, 300, 5 or 4000 + 300 + 5).", nFmt),
			Answer:      ans,
			Explanation: fmt.Sprintf("Read each nonzero place in %s from left to right: %s.", nFmt, strings.Join(commaParts, " + ")),
			Facts:       map[string]string{"n": strconv.Itoa(n), "parts": ans, "expanded": strings.Join(texts, " + ")},
			KPOrdinal:   kp,
		}
	}
	sumExpr := strings.Join(commaParts, " + ")
	return generator.Problem{
		Question:    fmt.Sprintf("Write %s as a single whole number. (enter a number)", sumExpr),
		Answer:      strconv.Itoa(n),
		Explanation: fmt.Sprintf("Place each value in its column (%s, %s, %s, %s), keeping 0 in any empty column: %s = %s.", g4Plural(n/1000, "thousand", "thousands"), g4Plural((n/100)%10, "hundred", "hundreds"), g4Plural((n/10)%10, "ten", "tens"), g4Plural(n%10, "one", "ones"), sumExpr, nFmt),
		Facts:       map[string]string{"n": strconv.Itoa(n), "expanded": strings.Join(texts, " + "), "answer": strconv.Itoa(n)},
		KPOrdinal:   kp,
	}
}

// grade4CompareWholeProblem serves Grade 4 (4.NBT.2) whole-number comparison
// split strictly by KP: KP 1 compares tricky pairs with <, > or = (including
// digit-count traps, same-leading-digit swaps, true expanded = AND false
// expanded traps so "+ means =" fails), KP 2 orders 3 tricky numbers least to
// greatest and KP 0 mixes both.
func grade4CompareWholeProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		var leftLabel, rightLabel, op, reason string
		var leftVal, rightVal int
		switch rand.Intn(5) {
		case 0: // Digit-count trap: 3-digit starting with 8 or 9 vs 4-digit starting with 1 or 2.
			for {
				small := (8+rand.Intn(2))*100 + 10 + rand.Intn(89)
				big := (1+rand.Intn(2))*1000 + rand.Intn(90)
				if !(small == 985 && big == 1024) {
					leftVal, rightVal = small, big
					break
				}
			}
			if rand.Intn(2) == 0 {
				leftVal, rightVal = rightVal, leftVal
			}
			leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
			if leftVal < rightVal {
				op = "<"
				reason = fmt.Sprintf("%s has 3 digits (0 thousands) while %s has 4 digits (%s), so %s < %s.", leftLabel, rightLabel, g4Plural(rightVal/1000, "thousand", "thousands"), leftLabel, rightLabel)
			} else {
				op = ">"
				reason = fmt.Sprintf("%s has 4 digits (%s) while %s has 3 digits (0 thousands), so %s > %s.", leftLabel, g4Plural(leftVal/1000, "thousand", "thousands"), rightLabel, leftLabel, rightLabel)
			}
		case 1: // Same thousands, swapped hundreds and tens.
			var th, d1, d2 int
			for {
				th = 2 + rand.Intn(7)
				d1 = 1 + rand.Intn(8)
				d2 = 1 + rand.Intn(8)
				if d1 == d2 {
					continue
				}
				leftVal = th*1000 + d1*100 + d2*10
				rightVal = th*1000 + d2*100 + d1*10
				if !((leftVal == 4820 && rightVal == 4280) || (leftVal == 4280 && rightVal == 4820)) {
					break
				}
			}
			leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
			if leftVal < rightVal {
				op = "<"
				reason = fmt.Sprintf("Both have %d thousands, so compare hundreds: %d00 < %d00, giving %s < %s.", th, d1, d2, leftLabel, rightLabel)
			} else {
				op = ">"
				reason = fmt.Sprintf("Both have %d thousands, so compare hundreds: %d00 > %d00, giving %s > %s.", th, d1, d2, leftLabel, rightLabel)
			}
		case 2: // Same thousands and hundreds, different tens/ones.
			th := 2 + rand.Intn(7)
			h := 1 + rand.Intn(8)
			t1 := rand.Intn(9)
			t2 := rand.Intn(9)
			for t2 == t1 {
				t2 = rand.Intn(9)
			}
			leftVal = th*1000 + h*100 + t1*10 + t2
			rightVal = th*1000 + h*100 + t2*10 + t1
			leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
			if leftVal < rightVal {
				op = "<"
				reason = fmt.Sprintf("Thousands (%d) and hundreds (%d) match, so compare tens: %d < %d, giving %s < %s.", th, h, t1*10, t2*10, leftLabel, rightLabel)
			} else {
				op = ">"
				reason = fmt.Sprintf("Thousands (%d) and hundreds (%d) match, so compare tens: %d > %d, giving %s > %s.", th, h, t1*10, t2*10, leftLabel, rightLabel)
			}
		case 3: // True expanded-vs-standard equality (excluding worked 3,400 = 3,000 + 400).
			var th, d int
			for {
				th = 2 + rand.Intn(7)
				d = 1 + rand.Intn(9)
				if !(th == 3 && d == 4) {
					break
				}
			}
			useTens := rand.Intn(2) == 0
			var val int
			var expStr string
			if useTens {
				val = th*1000 + d*10
				expStr = fmt.Sprintf("%s + %d", g4CommaInt(th*1000), d*10)
			} else {
				val = th*1000 + d*100
				expStr = fmt.Sprintf("%s + %d", g4CommaInt(th*1000), d*100)
			}
			stdStr := g4CommaInt(val)
			leftVal, rightVal = val, val
			if rand.Intn(2) == 0 {
				leftLabel, rightLabel = stdStr, expStr
			} else {
				leftLabel, rightLabel = expStr, stdStr
			}
			op = "="
			reason = fmt.Sprintf("Combine the expanded form: %s = %s, so both sides have the exact same value (%s = %s).", expStr, stdStr, leftLabel, rightLabel)
		default: // False expanded-vs-standard trap (defeats "+ means =").
			var th, d int
			for {
				th = 2 + rand.Intn(7)
				d = 1 + rand.Intn(9)
				if !(th == 3 && d == 4) {
					break
				}
			}
			bigVal := th*1000 + d*100
			smallVal := th*1000 + d*10
			expSmall := fmt.Sprintf("%s + %d", g4CommaInt(th*1000), d*10)
			expBig := fmt.Sprintf("%s + %d", g4CommaInt(th*1000), d*100)
			if rand.Intn(2) == 0 {
				// Standard big vs expanded small (or swapped: expanded small vs standard big).
				if rand.Intn(2) == 0 {
					leftVal, rightVal = bigVal, smallVal
					leftLabel, rightLabel = g4CommaInt(bigVal), expSmall
					op = ">"
					reason = fmt.Sprintf("%s equals %s (not %s). Comparing hundreds: %d00 > 0, so %s > %s.", expSmall, g4CommaInt(smallVal), g4CommaInt(bigVal), d, leftLabel, rightLabel)
				} else {
					leftVal, rightVal = smallVal, bigVal
					leftLabel, rightLabel = expSmall, g4CommaInt(bigVal)
					op = "<"
					reason = fmt.Sprintf("%s equals %s (not %s). Comparing hundreds: 0 < %d00, so %s < %s.", expSmall, g4CommaInt(smallVal), g4CommaInt(bigVal), d, leftLabel, rightLabel)
				}
			} else {
				// Standard small vs expanded big (or swapped: expanded big vs standard small).
				if rand.Intn(2) == 0 {
					leftVal, rightVal = smallVal, bigVal
					leftLabel, rightLabel = g4CommaInt(smallVal), expBig
					op = "<"
					reason = fmt.Sprintf("%s equals %s (not %s). Comparing hundreds: 0 < %d00, so %s < %s.", expBig, g4CommaInt(bigVal), g4CommaInt(smallVal), d, leftLabel, rightLabel)
				} else {
					leftVal, rightVal = bigVal, smallVal
					leftLabel, rightLabel = expBig, g4CommaInt(smallVal)
					op = ">"
					reason = fmt.Sprintf("%s equals %s (not %s). Comparing hundreds: %d00 > 0, so %s > %s.", expBig, g4CommaInt(bigVal), g4CommaInt(smallVal), d, leftLabel, rightLabel)
				}
			}
		}
		choiceMap := map[string]string{">": "greater than (>)", "<": "less than (<)", "=": "equal to (=)"}
		correct := choiceMap[op]
		var others []string
		for _, k := range []string{">", "<", "="} {
			if k != op {
				others = append(others, choiceMap[k])
			}
		}
		p := generator.MultipleChoice(
			fmt.Sprintf("Compare %s and %s. Choose the symbol that makes %s ___ %s true.", leftLabel, rightLabel, leftLabel, rightLabel),
			correct, others[0], others[1],
		)
		p.Explanation = reason
		p.Facts = map[string]string{"left": leftLabel, "right": rightLabel, "op": op, "answer": correct}
		p.KPOrdinal = kp
		return p
	}

	// KP 2: Order 3 tricky whole numbers least to greatest (semicolon display avoids comma collision).
	var nums []int
	if rand.Intn(2) == 0 {
		// Digit-count trap inside the triple: 3-digit 8xx/9xx with two 4-digit 1xxx/2xxx numbers.
		for {
			a := (8+rand.Intn(2))*100 + 10 + rand.Intn(89)
			b := 1000 + 10 + rand.Intn(89)
			c := 1000 + 100*(1+rand.Intn(4)) + rand.Intn(89)
			if !(a == 985 && b == 1024) && b != c {
				nums = []int{a, b, c}
				break
			}
		}
	} else {
		// Same-thousands swap inside the triple.
		for {
			th := 2 + rand.Intn(7)
			d1 := 1 + rand.Intn(8)
			d2 := 1 + rand.Intn(8)
			if d1 == d2 {
				continue
			}
			a := th*1000 + d1*100 + d2*10 + 3
			b := th*1000 + d2*100 + d1*10 + 3
			c := th*1000 + d1*10 + d2
			if a != b && b != c && a != c && a != 4820 && b != 4820 {
				nums = []int{a, b, c}
				break
			}
		}
	}
	ordered := append([]int(nil), nums...)
	sort.Ints(ordered)
	// Pick uniformly from all 5 non-ascending permutations (defeats "always reverse").
	perms := [][3]int{{0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	perm := perms[rand.Intn(len(perms))]
	shown := []int{ordered[perm[0]], ordered[perm[1]], ordered[perm[2]]}
	ansParts := []string{strconv.Itoa(ordered[0]), strconv.Itoa(ordered[1]), strconv.Itoa(ordered[2])}
	answer := strings.Join(ansParts, ",")
	display := fmt.Sprintf("%s; %s; %s", g4CommaInt(shown[0]), g4CommaInt(shown[1]), g4CommaInt(shown[2]))
	orderedDisp := fmt.Sprintf("%s, %s, %s", g4CommaInt(ordered[0]), g4CommaInt(ordered[1]), g4CommaInt(ordered[2]))
	return generator.Problem{
		Question:    fmt.Sprintf("Order these numbers from least to greatest: %s. Enter them separated by commas (for example 985, 1024, 4280).", display),
		Answer:      answer,
		Explanation: fmt.Sprintf("Compare digit counts first, then place by place from left to right: %s < %s < %s (so %s).", g4CommaInt(ordered[0]), g4CommaInt(ordered[1]), g4CommaInt(ordered[2]), orderedDisp),
		Facts:       map[string]string{"numbers": display, "ordered": answer, "answer": answer},
		KPOrdinal:   kp,
	}
}

// grade4EstimateSumProblem serves Grade 4 (4.OA.3) rounding-to-hundreds
// estimation split by KP: KP 1 estimates sums, KP 2 estimates differences
// (always guarding a ± b != ra ± rb, excluding x00, x50 ties and worked
// 382 + 419 and 684 - 219) and KP 0 mixes both.
func grade4EstimateSumProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	draw3 := func() int {
		for {
			n := 111 + rand.Intn(779) // 111..889 (keeps rounded values cleanly 100..900)
			rem := n % 100
			if rem == 0 || rem == 50 {
				continue
			}
			return n
		}
	}
	var a, b, ra, rb int
	if mode == 1 {
		for {
			a, b = draw3(), draw3()
			if (a == 382 && b == 419) || (a == 419 && b == 382) {
				continue
			}
			ra, rb = roundTo(a, 100), roundTo(b, 100)
			if a+b != ra+rb {
				break
			}
		}
		est := ra + rb
		return generator.Problem{
			Question:    fmt.Sprintf("Round each number to the nearest hundred first, then add to estimate %d + %d. (enter a number)", a, b),
			Answer:      strconv.Itoa(est),
			Explanation: fmt.Sprintf("Round %d to %d and %d to %d. Add the rounded hundreds: %d + %d = %d. (The exact sum is %d.)", a, ra, b, rb, ra, rb, est, a+b),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "operation": "add", "rounded_a": strconv.Itoa(ra), "rounded_b": strconv.Itoa(rb), "estimate": strconv.Itoa(est)},
			KPOrdinal:   kp,
		}
	}
	for {
		a, b = draw3(), draw3()
		if a < b {
			a, b = b, a
		}
		if a == 684 && b == 219 {
			continue
		}
		ra, rb = roundTo(a, 100), roundTo(b, 100)
		if ra > rb && a-b != ra-rb {
			break
		}
	}
	est := ra - rb
	return generator.Problem{
		Question:    fmt.Sprintf("Round each number to the nearest hundred first, then subtract to estimate %d - %d. (enter a number)", a, b),
		Answer:      strconv.Itoa(est),
		Explanation: fmt.Sprintf("Round %d to %d and %d to %d. Subtract the rounded hundreds: %d - %d = %d. (The exact difference is %d.)", a, ra, b, rb, ra, rb, est, a-b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "operation": "subtract", "rounded_a": strconv.Itoa(ra), "rounded_b": strconv.Itoa(rb), "estimate": strconv.Itoa(est)},
		KPOrdinal:   kp,
	}
}

// grade4MissingAddendProblem serves Grade 4 part-whole missing addends split by
// KP using STRICTLY no-carry / no-borrow pairs (respecting prereqs add.double
// and sub.double without smuggled add.carry/sub.borrow), alternating blank
// position in KP 1 and varying story structures in KP 2.
func grade4MissingAddendProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	var a, b int
	for {
		ta := 1 + rand.Intn(7) // 1..7
		tb := 1 + rand.Intn(8-ta)
		oa := 1 + rand.Intn(8) // 1..8
		ob := 1 + rand.Intn(9-oa)
		a = ta*10 + oa
		b = tb*10 + ob
		if a == b {
			continue
		}
		if (a == 34 && b == 45) || (a == 45 && b == 34) || (a == 42 && b == 26) || (a == 26 && b == 42) {
			continue
		}
		break
	}
	total := a + b
	if mode == 1 {
		if rand.Intn(2) == 0 {
			return arithProb(kp,
				fmt.Sprintf("%d + ___ = %d. What number goes in the blank? (enter a number)", a, total),
				strconv.Itoa(b),
				fmt.Sprintf("Subtract the known part from the whole: %d - %d = %d. Check: %d + %d = %d.", total, a, b, a, b, total))
		}
		return arithProb(kp,
			fmt.Sprintf("___ + %d = %d. What number goes in the blank? (enter a number)", b, total),
			strconv.Itoa(a),
			fmt.Sprintf("Subtract the known part from the whole: %d - %d = %d. Check: %d + %d = %d.", total, b, a, a, b, total))
	}
	switch rand.Intn(3) {
	case 0: // Change-unknown
		return arithProb(kp,
			fmt.Sprintf("A workshop goal is %d lanterns and %d are already finished. How many more lanterns are needed to reach the goal? (enter a number)", total, a),
			strconv.Itoa(b),
			fmt.Sprintf("Find the missing part by subtracting the finished lanterns from the goal: %d - %d = %d. Check: %d + %d = %d.", total, a, b, a, b, total))
	case 1: // Start-unknown
		return arithProb(kp,
			fmt.Sprintf("A shelf started with some notebooks. After adding %d more notebooks, there were %d notebooks in all. How many notebooks were on the shelf at the start? (enter a number)", b, total),
			strconv.Itoa(a),
			fmt.Sprintf("Subtract the added notebooks from the final total: %d - %d = %d. Check: %d + %d = %d.", total, b, a, a, b, total))
	default: // Part-part-whole
		return arithProb(kp,
			fmt.Sprintf("Two crates hold %d shells altogether. One crate holds %d shells. How many shells are in the other crate? (enter a number)", total, a),
			strconv.Itoa(b),
			fmt.Sprintf("Subtract the known crate from the total: %d - %d = %d. Check: %d + %d = %d.", total, a, b, a, b, total))
	}
}

// grade4MakingTenProblem serves Grade 4 making-ten / bridging-to-next-ten
// across three completely disjoint pools (excluding worked 8 + 7 and 28 + 7):
// KP 1 finds the jump to the next ten (tens digits 0, 1, 4), KP 2 finds the
// leftover part of b after bridging (tens digits 2, 5; b > need && left != need),
// KP 3 computes the bridged sum (tens digits 3, 6) and KP 0 mixes all three.
func grade4MakingTenProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	switch mode {
	case 1:
		// Disjoint Pool A: tens = 0 or tens % 3 == 1 up to 79 (ones 6..9, excludes worked 8 and 28) -> 111 distinct items.
		var poolA []int
		for tens := 0; tens <= 79; tens++ {
			if tens != 0 && tens%3 != 1 {
				continue
			}
			for ones := 6; ones <= 9; ones++ {
				v := tens*10 + ones
				if v == 8 || v == 28 {
					continue
				}
				poolA = append(poolA, v)
			}
		}
		a := poolA[rand.Intn(len(poolA))]
		need := 10 - (a % 10)
		nextTen := a + need
		return generator.Problem{
			Question:    fmt.Sprintf("How much do you add to %d to reach the next ten? (enter a number)", a),
			Answer:      strconv.Itoa(need),
			Explanation: fmt.Sprintf("The next ten after %d is %d. Counting up: %d + %d = %d, so you add %d.", a, nextTen, a, need, nextTen, need),
			Facts:       map[string]string{"a": strconv.Itoa(a), "need": strconv.Itoa(need), "next_ten": strconv.Itoa(nextTen), "answer": strconv.Itoa(need)},
			KPOrdinal:   kp,
		}
	case 2:
		// Disjoint Pool B: tens % 3 == 2 up to 29 (ones 6..9, b > need and leftover != need, excludes worked 28) -> 180+ distinct items.
		var poolB [][2]int
		for tens := 2; tens <= 29; tens += 3 {
			for ones := 6; ones <= 9; ones++ {
				a := tens*10 + ones
				if a == 28 {
					continue
				}
				need := 10 - ones
				for b := need + 1; b <= 9; b++ {
					if b-need == need {
						continue
					}
					poolB = append(poolB, [2]int{a, b})
				}
			}
		}
		pair := poolB[rand.Intn(len(poolB))]
		a, b := pair[0], pair[1]
		need := 10 - (a % 10)
		left := b - need
		nextTen := a + need
		return generator.Problem{
			Question:    fmt.Sprintf("To add %d + %d by making the next ten, you split %d into one part that reaches the next ten and a leftover part. What is the leftover part? (enter a number)", a, b, b),
			Answer:      strconv.Itoa(left),
			Explanation: fmt.Sprintf("%d needs %d to reach %d (%d + %d = %d). Split %d = %d + %d, leaving %d to add above %d.", a, need, nextTen, a, need, nextTen, b, need, left, left, nextTen),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "need": strconv.Itoa(need), "leftover": strconv.Itoa(left), "answer": strconv.Itoa(left)},
			KPOrdinal:   kp,
		}
	default:
		// Disjoint Pool C: tens % 3 == 0 from 3 to 30 (ones 6..9, b > need) -> 200+ distinct items.
		var poolC [][2]int
		for tens := 3; tens <= 30; tens += 3 {
			for ones := 6; ones <= 9; ones++ {
				a := tens*10 + ones
				need := 10 - ones
				for b := need + 1; b <= 9; b++ {
					poolC = append(poolC, [2]int{a, b})
				}
			}
		}
		pair := poolC[rand.Intn(len(poolC))]
		a, b := pair[0], pair[1]
		need := 10 - (a % 10)
		left := b - need
		nextTen := a + need
		sum := a + b
		return generator.Problem{
			Question:    fmt.Sprintf("Bridge to the next ten to find %d + %d. (enter a number)", a, b),
			Answer:      strconv.Itoa(sum),
			Explanation: fmt.Sprintf("Bridge to %d: %d + %d = %d. Then add the remaining %d (%d - %d = %d): %d + %d = %d.", nextTen, a, need, nextTen, left, b, need, left, nextTen, left, sum),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "need": strconv.Itoa(need), "leftover": strconv.Itoa(left), "sum": strconv.Itoa(sum), "answer": strconv.Itoa(sum)},
			KPOrdinal:   kp,
		}
	}
}

// grade4SubDoubleProblem serves Grade 4 two-digit subtraction WITHOUT regrouping
// (prerequisite of arith.sub.borrow), regularly sampling onesA == onesB (0 ones
// placeholder) and onesB == 0 while excluding worked 68 - 25, 79 - 34 and 64 - 24.
func grade4SubDoubleProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	var a, b int
	for {
		tA := 3 + rand.Intn(7) // 3..9
		tB := 1 + rand.Intn(tA-1)
		var oA, oB int
		switch rand.Intn(5) {
		case 0: // 20%: matching ones -> 0 in ones place (e.g. 73 - 23 = 50)
			oA = 1 + rand.Intn(9)
			oB = oA
		case 1: // 20%: subtracting exact tens (e.g. 86 - 30 = 56)
			oA = 1 + rand.Intn(9)
			oB = 0
		default: // 60%: ordinary no-borrow (oA > oB >= 1)
			oA = 2 + rand.Intn(8)
			oB = 1 + rand.Intn(oA-1)
		}
		a = tA*10 + oA
		b = tB*10 + oB
		if (a == 68 && b == 25) || (a == 79 && b == 34) || (a == 64 && b == 24) {
			continue
		}
		break
	}
	tA, oA := a/10, a%10
	tB, oB := b/10, b%10
	diff := a - b
	expl := fmt.Sprintf("Subtract ones (%d - %d = %d) and tens (%d0 - %d0 = %d0). Combine: %d0 + %d = %d.", oA, oB, oA-oB, tA, tB, tA-tB, tA-tB, oA-oB, diff)
	f := map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "diff": strconv.Itoa(diff), "answer": strconv.Itoa(diff)}
	if mode == 1 {
		return generator.Problem{
			Question:    fmt.Sprintf("What is %d - %d? (enter a number)", a, b),
			Answer:      strconv.Itoa(diff),
			Explanation: expl,
			Facts:       f,
			KPOrdinal:   kp,
		}
	}
	if rand.Intn(5) < 2 {
		// 40%: Comparison story with smaller number listed FIRST so blind "first - second" fails.
		return generator.Problem{
			Question:    fmt.Sprintf("Maya collected %d shells and Leo collected %d shells. How many more shells did Leo collect than Maya? (enter a number)", b, a),
			Answer:      strconv.Itoa(diff),
			Explanation: fmt.Sprintf("Compare the larger amount to the smaller amount: %d - %d. %s", a, b, expl),
			Facts:       f,
			KPOrdinal:   kp,
		}
	}
	contexts := []struct{ place, item, action string }{
		{"A shelf holds", "books", "are checked out"},
		{"A garden tray holds", "seed packets", "are planted"},
		{"A studio rack holds", "lanterns", "are moved to the ridge"},
	}
	c := contexts[rand.Intn(len(contexts))]
	return generator.Problem{
		Question:    fmt.Sprintf("%s %d %s. Then %d %s %s. How many %s are left? (enter a number)", c.place, a, c.item, b, c.item, c.action, c.item),
		Answer:      strconv.Itoa(diff),
		Explanation: fmt.Sprintf("Subtract %d - %d. %s", a, b, expl),
		Facts:       f,
		KPOrdinal:   kp,
	}
}

// grade4OrderOpsBasicProblem serves Grade 4 two-step order of operations split
// by KP (zero PEMDAS jargon): KP 1 mixes a + b x c (~40%), no-borrow d - b x c
// (~35%) and a x b + c (~25%) so both left-to-right and right-to-left shortcuts
// fail; KP 2 matches equal-groups stories and first-step reasoning via MC.
func grade4OrderOpsBasicProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		// Balance 50% mul-right (a + b x c, d - b x c) and 50% mul-left (a x b + c, a x b - c)
		// so neither left-to-right nor right-to-left shortcuts can reliably pass.
		r := rand.Intn(4)
		var q, expl string
		var res int
		switch r {
		case 0: // 25%: a + b x c (defeats left-to-right)
			var a, b, c int
			for {
				a = 2 + rand.Intn(14)
				b = 2 + rand.Intn(7)
				c = 2 + rand.Intn(7)
				if (a == 3 && ((b == 4 && c == 2) || (b == 2 && c == 4))) ||
					(a == 5 && ((b == 4 && c == 6) || (b == 6 && c == 4))) ||
					(a == 7 && ((b == 5 && c == 3) || (b == 3 && c == 5))) ||
					(a == 2 && ((b == 5 && c == 4) || (b == 4 && c == 5))) {
					continue
				}
				break
			}
			prod := b * c
			res = a + prod
			q = fmt.Sprintf("Evaluate: %d + %d x %d (enter a number)", a, b, c)
			expl = fmt.Sprintf("Multiply the equal groups first: %d x %d = %d. Then add %d: %d + %d = %d.", b, c, prod, a, a, prod, res)
		case 1: // 25%: d - b x c (strictly no-borrow; defeats left-to-right)
			var d, b, c, prod int
			for {
				b = 2 + rand.Intn(6)
				c = 2 + rand.Intn(6)
				prod = b * c
				if prod >= 40 {
					continue
				}
				minT := prod/10 + 1
				tD := minT + rand.Intn(max(1, 6-minT))
				oProd := prod % 10
				oD := oProd + rand.Intn(10-oProd)
				d = tD*10 + oD
				if (d == 20 && ((b == 3 && c == 4) || (b == 4 && c == 3))) ||
					(d == 38 && ((b == 3 && c == 6) || (b == 6 && c == 3))) ||
					(d == 29 && ((b == 2 && c == 4) || (b == 4 && c == 2))) {
					continue
				}
				if d > prod {
					break
				}
			}
			res = d - prod
			q = fmt.Sprintf("Evaluate: %d - %d x %d (enter a number)", d, b, c)
			expl = fmt.Sprintf("Multiply the equal groups first: %d x %d = %d. Then subtract from %d: %d - %d = %d.", b, c, prod, d, d, prod, res)
		case 2: // 25%: a x b + c (defeats right-to-left)
			var a, b, c int
			for {
				a = 2 + rand.Intn(7)
				b = 2 + rand.Intn(7)
				c = 2 + rand.Intn(14)
				if (c == 3 && ((a == 4 && b == 2) || (a == 2 && b == 4))) ||
					(c == 9 && ((a == 6 && b == 4) || (a == 4 && b == 6))) {
					continue
				}
				break
			}
			prod := a * b
			res = prod + c
			q = fmt.Sprintf("Evaluate: %d x %d + %d (enter a number)", a, b, c)
			expl = fmt.Sprintf("Multiply the equal groups first: %d x %d = %d. Then add %d: %d + %d = %d.", a, b, prod, c, prod, c, res)
		default: // 25%: a x b - c (strictly no-borrow; defeats right-to-left)
			var a, b, c, prod int
			for {
				a = 3 + rand.Intn(6) // 3..8
				b = 3 + rand.Intn(6) // 3..8
				prod = a * b
				if prod < 15 || prod%10 < 2 {
					continue
				}
				c = 2 + rand.Intn(prod%10-1)
				if c < b {
					break
				}
			}
			res = prod - c
			q = fmt.Sprintf("Evaluate: %d x %d - %d (enter a number)", a, b, c)
			expl = fmt.Sprintf("Multiply the equal groups first: %d x %d = %d. Then subtract %d: %d - %d = %d.", a, b, prod, c, prod, c, res)
		}
		return arithProb(kp, q, strconv.Itoa(res), expl)
	}

	items := []g4ArithChoice{
		{
			stem:        "A studio has 5 loose lanterns plus 4 crates with 6 lanterns in each crate. Which expression matches the total?",
			correct:     "5 + 4 x 6",
			distractors: [3]string{"(5 + 4) x 6", "5 x 4 + 6", "5 + 4 + 6"},
			explanation: "The 4 crates hold 4 x 6 = 24 lanterns, and adding the 5 loose lanterns gives 5 + 4 x 6 = 29.",
		},
		{
			stem:        "In the expression 7 + 5 x 3, which calculation must you do first?",
			correct:     "Multiply 5 x 3 = 15, then add 7 to get 22",
			distractors: [3]string{"Add 7 + 5 = 12, then multiply by 3 to get 36", "Add 7 + 3 = 10, then multiply by 5 to get 50", "Multiply 7 x 3 = 21, then add 5 to get 26"},
			explanation: "Multiplication builds 5 groups of 3 (15) before the 7 loose ones are added: 7 + 15 = 22.",
		},
		{
			stem:        "A baker starts with 38 muffins and packs 3 boxes of 6 muffins each. Which expression gives how many muffins are left?",
			correct:     "38 - 3 x 6",
			distractors: [3]string{"(38 - 3) x 6", "38 + 3 x 6", "38 - 3 - 6"},
			explanation: "First find how many muffins were packed (3 x 6 = 18), then subtract from 38: 38 - 3 x 6 = 20.",
		},
		{
			stem:        "In the expression 6 x 4 + 9, which calculation must you do first?",
			correct:     "Multiply 6 x 4 = 24, then add 9 to get 33",
			distractors: [3]string{"Multiply 4 x 9 = 36, then add 6 to get 42", "Add 4 + 9 = 13, then multiply by 6 to get 78", "Add 6 + 9 = 15, then multiply by 4 to get 60"},
			explanation: "Always multiply equal groups first even when multiplication is on the left: 6 x 4 = 24, then 24 + 9 = 33.",
		},
		{
			stem:        "Why does 2 + 5 x 4 equal 22 instead of 28?",
			correct:     "Because 5 x 4 = 20 counts the 5 groups of 4 first, then adds the 2 loose ones",
			distractors: [3]string{"Because you always start from the right side on every expression", "Because 2 + 5 = 7 and 7 x 4 = 22", "Because addition can never come before multiplication in any story"},
			explanation: "Only the 5 is multiplied by 4 (5 x 4 = 20). Adding 2 + 5 first wrongly multiplies the 2 loose ones by 4 as well.",
		},
		{
			stem:        "In the expression 29 - 2 x 4, which calculation must you do first?",
			correct:     "Multiply 2 x 4 = 8, then subtract from 29 to get 21",
			distractors: [3]string{"Subtract 29 - 2 = 27, then multiply by 4 to get 108", "Subtract 29 - 4 = 25, then multiply by 2 to get 50", "Multiply 29 x 4 = 116, then subtract 2"},
			explanation: "Find the equal groups first (2 x 4 = 8), then subtract from 29: 29 - 8 = 21.",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
}

// grade4TimeElapsedProblem serves Grade 4 (4.MD.2) elapsed time split by KP:
// KP 1 finds elapsed minutes between two 12-hour a.m./p.m. times (multiples of
// 5 in hours 1..10, nonzero minutes, ~70% crossing an hour, ~30% within an hour,
// excluding worked 2:45 -> 3:20); KP 2 finds end or start clock time across an
// hour boundary via 4-choice MC (3 forward + 3 backward).
func grade4TimeElapsedProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		mer := "p.m."
		if rand.Intn(2) == 0 {
			mer = "a.m."
		}
		var sH, sM, eH, eM, dur int
		cross := rand.Intn(10) < 7
		if cross {
			for {
				sH = 1 + rand.Intn(10)   // 1..10 -> eH in 2..11 (never crosses 12)
				sM = 30 + rand.Intn(6)*5 // 30, 35, 40, 45, 50, 55
				eM = 5 + rand.Intn(5)*5  // 5, 10, 15, 20, 25
				eH = sH + 1
				dur = (60 - sM) + eM
				isReserved := (sH == 2 && sM == 45 && eH == 3 && eM == 20) ||
					(sH == 1 && sM == 35 && eH == 2 && eM == 20) ||
					(sH == 4 && sM == 40 && eH == 5 && eM == 15) ||
					(sH == 9 && sM == 50 && eH == 10 && eM == 15) ||
					(sH == 3 && sM == 40 && eH == 4 && eM == 15) ||
					(sH == 6 && sM == 30 && eH == 7 && eM == 10) ||
					(sH == 9 && sM == 35 && eH == 10 && eM == 20)
				if dur <= 55 && !isReserved {
					break
				}
			}
			toHour := 60 - sM
			return generator.Problem{
				Question:    fmt.Sprintf("A workshop session starts at %d:%02d %s and ends at %d:%02d %s How many minutes does it last? (enter a number)", sH, sM, mer, eH, eM, mer),
				Answer:      strconv.Itoa(dur),
				Explanation: fmt.Sprintf("Bridge to %d:00 %s first (%d minutes from %d:%02d to %d:00), then add %d minutes to %d:%02d: %d + %d = %d minutes.", eH, mer, toHour, sH, sM, eH, eM, eH, eM, toHour, eM, dur),
				Facts:       map[string]string{"start_h": strconv.Itoa(sH), "start_m": strconv.Itoa(sM), "end_h": strconv.Itoa(eH), "end_m": strconv.Itoa(eM), "duration": strconv.Itoa(dur), "answer": strconv.Itoa(dur)},
				KPOrdinal:   kp,
			}
		}
		sH = 1 + rand.Intn(10)
		sM = 5 + rand.Intn(7)*5 // 5..35
		dur = 10 + rand.Intn(4)*5
		if sM+dur > 55 {
			dur = 15
		}
		eH, eM = sH, sM+dur
		return generator.Problem{
			Question:    fmt.Sprintf("A workshop session starts at %d:%02d %s and ends at %d:%02d %s How many minutes does it last? (enter a number)", sH, sM, mer, eH, eM, mer),
			Answer:      strconv.Itoa(dur),
			Explanation: fmt.Sprintf("Both times are in the %d o'clock hour, so subtract the minutes: %d - %d = %d minutes.", sH, eM, sM, dur),
			Facts:       map[string]string{"start_h": strconv.Itoa(sH), "start_m": strconv.Itoa(sM), "end_h": strconv.Itoa(eH), "end_m": strconv.Itoa(eM), "duration": strconv.Itoa(dur), "answer": strconv.Itoa(dur)},
			KPOrdinal:   kp,
		}
	}

	items := []g4ArithChoice{
		{
			stem:        "A ferry leaves at 1:35 p.m. and the ride lasts 45 minutes. What time does the ferry arrive?",
			correct:     "2:20 p.m.",
			distractors: [3]string{"2:10 p.m.", "2:45 p.m.", "3:10 p.m."},
			explanation: "Bridge 25 minutes from 1:35 p.m. to 2:00 p.m., then add the remaining 20 minutes (45 - 25 = 20) to reach 2:20 p.m.",
		},
		{
			stem:        "Music practice starts at 4:40 p.m. and lasts 35 minutes. What time does practice end?",
			correct:     "5:15 p.m.",
			distractors: [3]string{"4:05 p.m.", "5:05 p.m.", "5:25 p.m."},
			explanation: "Bridge 20 minutes from 4:40 p.m. to 5:00 p.m., then add the remaining 15 minutes (35 - 20 = 15) to reach 5:15 p.m.",
		},
		{
			stem:        "A trail walk starts at 9:50 a.m. and lasts 25 minutes. What time does the walk finish?",
			correct:     "10:15 a.m.",
			distractors: [3]string{"9:25 a.m.", "9:35 a.m.", "10:05 a.m."},
			explanation: "Bridge 10 minutes from 9:50 a.m. to 10:00 a.m., then add the remaining 15 minutes (25 - 10 = 15) to reach 10:15 a.m.",
		},
		{
			stem:        "A puzzle club ends at 4:15 p.m. after lasting 35 minutes. What time did the club start?",
			correct:     "3:40 p.m.",
			distractors: [3]string{"3:50 p.m.", "4:40 p.m.", "4:50 p.m."},
			explanation: "Count back 15 minutes from 4:15 p.m. to 4:00 p.m., then count back the remaining 20 minutes (35 - 15 = 20) from 60 to 3:40 p.m.",
		},
		{
			stem:        "A painting class finishes at 7:10 p.m. after lasting 40 minutes. What time did the class start?",
			correct:     "6:30 p.m.",
			distractors: [3]string{"6:20 p.m.", "6:50 p.m.", "7:50 p.m."},
			explanation: "Count back 10 minutes from 7:10 p.m. to 7:00 p.m., then count back the remaining 30 minutes (40 - 10 = 30) from 60 to 6:30 p.m.",
		},
		{
			stem:        "A boat race ends at 10:20 a.m. after lasting 45 minutes. What time did the race start?",
			correct:     "9:35 a.m.",
			distractors: [3]string{"8:25 a.m.", "8:35 a.m.", "9:25 a.m."},
			explanation: "Count back 20 minutes from 10:20 a.m. to 10:00 a.m., then count back the remaining 25 minutes (45 - 20 = 25) from 60 to 9:35 a.m.",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
}

// grade4MoneyChangeProblem serves Grade 4 (4.MD.2) making change split by KP:
// KP 1 gives realistic whole-dollar bills ($5, $10, $20) with change strictly
// in 15..295 cents (including non-quarter prices, .x5 and .x0 boundaries,
// excluding worked $3.65/$5 and $6.75/$10); KP 2 tests dollar-and-cents change
// on single-item and two-item purchases via 4-choice MC.
func grade4MoneyChangeProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		bills := []int{5, 10, 20}
		centsPool := []int{15, 20, 32, 35, 40, 43, 55, 62, 68, 70, 78, 84, 85, 92, 95}
		var bill, priceCents, change int
		for {
			bill = bills[rand.Intn(len(bills))]
			dollarsBelow := 1 + rand.Intn(3) // 1, 2 or 3 dollars below bill -> price ends in non-zero cents
			pDol := bill - dollarsBelow
			pCen := centsPool[rand.Intn(len(centsPool))]
			priceCents = pDol*100 + pCen
			change = bill*100 - priceCents
			if change < 15 || change > 295 {
				continue
			}
			if (bill == 5 && priceCents == 365) || (bill == 10 && priceCents == 675) {
				continue
			}
			break
		}
		pDol, pCen := priceCents/100, priceCents%100
		toNextDollar := 100 - pCen
		nextDollar := pDol + 1
		extraDollars := bill - nextDollar
		var expl string
		if extraDollars == 0 {
			expl = fmt.Sprintf("Count up from \\$%d.%02d to \\$%d.00: %d cents reaches \\$%d.00 (since %d + %d = 100). Change: %d cents.", pDol, pCen, bill, toNextDollar, bill, pCen, toNextDollar, change)
		} else {
			expl = fmt.Sprintf("Count up to the next dollar: \\$%d.%02d + %d cents = \\$%d.00. Then add \\$%d.00 (%d cents) to reach \\$%d.00. Total change: %d + %d = %d cents.",
				pDol, pCen, toNextDollar, nextDollar, extraDollars, extraDollars*100, bill, toNextDollar, extraDollars*100, change)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("An item costs \\$%d.%02d and is paid for with a \\$%d.00 bill. What is the change in cents? (enter a number)", pDol, pCen, bill),
			Answer:      strconv.Itoa(change),
			Explanation: expl,
			Facts:       map[string]string{"price": strconv.Itoa(priceCents), "paid": strconv.Itoa(bill * 100), "change": strconv.Itoa(change), "answer": strconv.Itoa(change)},
			KPOrdinal:   kp,
		}
	}

	items := []g4ArithChoice{
		{
			stem:        "A notebook costs \\$5.35 and a pen costs \\$3.40. Paid with a \\$10.00 bill, how much change should be returned?",
			correct:     `\$1.25`,
			distractors: [3]string{`\$2.25`, `\$3.25`, `\$3.70`},
			explanation: "First add both items: \\$5.35 + \\$3.40 = \\$8.75. Count up to \\$10.00: +25 cents to \\$9.00, then +\\$1.00 to \\$10.00, giving \\$1.25.",
		},
		{
			stem:        "A compass costs \\$6.45. Paid with a \\$10.00 bill, how much change should be returned?",
			correct:     `\$3.55`,
			distractors: [3]string{`\$2.45`, `\$2.55`, `\$3.45`},
			explanation: "Count up from \\$6.45: +55 cents reaches \\$7.00 (45 + 55 = 100), then +\\$3.00 reaches \\$10.00, giving \\$3.55.",
		},
		{
			stem:        "A lantern bulb costs \\$3.80 and a battery costs \\$2.50. Paid with a \\$10.00 bill, how much change should be returned?",
			correct:     `\$3.70`,
			distractors: [3]string{`\$1.25`, `\$2.25`, `\$3.25`},
			explanation: "Add both items first: \\$3.80 + \\$2.50 = \\$6.30. Count up to \\$10.00: +70 cents reaches \\$7.00, then +\\$3.00 reaches \\$10.00, giving \\$3.70.",
		},
		{
			stem:        "A sketchbook costs \\$7.28. Paid with a \\$10.00 bill, how much change should be returned?",
			correct:     `\$2.72`,
			distractors: [3]string{`\$2.82`, `\$3.72`, `\$3.82`},
			explanation: "Count up from \\$7.28: +72 cents reaches \\$8.00 (28 + 72 = 100), then +\\$2.00 reaches \\$10.00, giving \\$2.72.",
		},
		{
			stem:        "A map costs \\$4.60 and a pouch costs \\$3.15. Paid with a \\$10.00 bill, how much change should be returned?",
			correct:     `\$2.25`,
			distractors: [3]string{`\$1.25`, `\$3.25`, `\$3.70`},
			explanation: "Add both items first: \\$4.60 + \\$3.15 = \\$7.75. Count up to \\$10.00: +25 cents reaches \\$8.00, then +\\$2.00 reaches \\$10.00, giving \\$2.25.",
		},
		{
			stem:        "A brass whistle costs \\$14.35. Paid with a \\$20.00 bill, how much change should be returned?",
			correct:     `\$5.65`,
			distractors: [3]string{`\$4.65`, `\$6.35`, `\$6.65`},
			explanation: "Count up from \\$14.35: +65 cents reaches \\$15.00 (35 + 65 = 100), then +\\$5.00 reaches \\$20.00, giving \\$5.65.",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
}
