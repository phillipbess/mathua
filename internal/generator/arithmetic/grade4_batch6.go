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

	// KP 2: parameterized 3-mode generator (>120 distinct stems, rank-balanced
	// numbers and matched-length statements with zero length or min/max giveaways).
	switch rand.Intn(3) {
	case 0:
		// Trade 10 ones into an extra ten: "What number equals T tens and (10+O) ones?"
		// Exclude worked example 2 tens and 13 ones (33).
		var t, o int
		for {
			t = 2 + rand.Intn(6) // 2..7
			o = 1 + rand.Intn(9) // 1..9
			if !(t == 2 && o == 3) {
				break
			}
		}
		ans := (t+1)*10 + o
		// Rank-balanced distractors around ans:
		// smaller: t*10+o (forgot trade), (t-1)*10+o; larger: (t+2)*10+o, t*100+10+o (concatenated).
		var dVals [3]int
		switch rand.Intn(4) {
		case 0: // ans smallest among 1 smaller? Actually use 3 larger so ans is rank 0
			dVals = [3]int{(t+2)*10 + o, (t+3)*10 + o, t*100 + 10 + o}
		case 1: // rank 1 (1 smaller, 2 larger)
			dVals = [3]int{t*10 + o, (t+2)*10 + o, t*100 + 10 + o}
		case 2: // rank 2 (2 smaller, 1 larger)
			dVals = [3]int{(t-1)*10 + o, t*10 + o, t*100 + 10 + o}
		default: // rank 3 (3 smaller)
			dVals = [3]int{(t-1)*10 + o, t*10 + o, t + 10 + o}
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("What number equals %d tens and %d ones?", t, 10+o),
			correct:     strconv.Itoa(ans),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("Trade 10 of the %d ones for 1 extra ten: %d tens + 1 ten + %s = %d tens and %s = %d.", 10+o, t, g4Plural(o, "one", "ones"), t+1, g4Plural(o, "one", "ones"), ans),
		})
	case 1:
		// Compose tens and ones: "Which number has T tens and O ones?"
		var t, o int
		for {
			t = 2 + rand.Intn(7) // 2..8
			o = 1 + rand.Intn(9) // 1..9
			if t != o && !(t == 4 && o == 7) && !(t == 7 && o == 4) {
				break
			}
		}
		ans := t*10 + o
		rev := o*10 + t
		used := map[int]bool{ans: true, rev: true}
		dVals := []int{rev}
		// Pick two extra plausible distractors balancing ranks below and above ans.
		cands := []int{t + o, t * 10, (t-1)*10 + o, (t+1)*10 + o, t*100 + o}
		rand.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, v := range cands {
			if v > 0 && !used[v] && len(dVals) < 3 {
				used[v] = true
				dVals = append(dVals, v)
			}
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number has %s and %s?", g4Plural(t, "ten", "tens"), g4Plural(o, "one", "ones")),
			correct:     strconv.Itoa(ans),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("%s equals %d and %s equals %d, so %d + %d = %d (whereas %d has %s and %s).", g4Plural(t, "ten", "tens"), t*10, g4Plural(o, "one", "ones"), o, t*10, o, ans, rev, g4Plural(o, "ten", "tens"), g4Plural(t, "one", "ones")),
		})
	default:
		// Compare the same digit in two reversed 2-digit numbers with a symmetric
		// 2x2 option grid ({d*10, d} x {d*10, d}) and 50/50 order flip so neither
		// digit-length pattern nor position reveals the key without reading the stem.
		var d, a int
		for {
			d = 2 + rand.Intn(8) // 2..9
			a = 1 + rand.Intn(9) // 1..9
			if d != a && !(d == 4 && a == 7) && !(d == 7 && a == 4) {
				break
			}
		}
		n1 := d*10 + a
		n2 := a*10 + d
		v1, v2 := d*10, d
		p1, p2 := "tens", "ones"
		if rand.Intn(2) == 0 {
			n1, n2 = n2, n1
			v1, v2 = d, d*10
			p1, p2 = "ones", "tens"
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:    fmt.Sprintf("How does the value of the digit %d in %d compare with the value of the digit %d in %d?", d, n1, d, n2),
			correct: fmt.Sprintf("In %d it is worth %d; in %d it is worth %d", n1, v1, n2, v2),
			distractors: [3]string{
				fmt.Sprintf("In %d it is worth %d; in %d it is worth %d", n1, v2, n2, v1),
				fmt.Sprintf("In %d it is worth %d; in %d it is worth %d", n1, d*10, n2, d*10),
				fmt.Sprintf("In %d it is worth %d; in %d it is worth %d", n1, d, n2, d),
			},
			explanation: fmt.Sprintf("Place determines value: in %d the %d sits in the %s place (%d), whereas in %d the %d sits in the %s place (%d).", n1, d, p1, v1, n2, d, p2, v2),
		})
	}
}

// grade4PlaceExpandedProblem serves Grade 4 (4.NBT.2) expanded form split by KP:
// KP 1 expands a 4-digit number (2, 3 or 4 nonzero digits, excluding worked
// 4,305 and 6,048), KP 2 recombines expanded form (including missing places)
// into a single whole number and KP 0 mixes both.
func grade4PlaceExpandedProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	if mode == 3 {
		return g4PlaceExpandedWordsKP3(3)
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
// grade4CompareWholeUpperCmp serves upper Grade 4 (4.NBT.2) multi-digit whole
// number comparisons up to 999,999 when difficulty >= 0.5.
func grade4CompareWholeUpperCmp(kp int) generator.Problem {
	var leftLabel, rightLabel, op, reason string
	var leftVal, rightVal int
	switch rand.Intn(5) {
	case 0: // Digit-count trap: 5-digit starting with 8 or 9 vs 6-digit starting with 1 or 2.
		small := (8+rand.Intn(2))*10000 + (1+rand.Intn(8))*1000 + rand.Intn(900)
		big := (1+rand.Intn(2))*100000 + rand.Intn(9000)
		leftVal, rightVal = small, big
		if rand.Intn(2) == 0 {
			leftVal, rightVal = rightVal, leftVal
		}
		leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
		if leftVal < rightVal {
			op = "<"
			reason = fmt.Sprintf("%s has 5 digits while %s has 6 digits, so %s < %s.", leftLabel, rightLabel, leftLabel, rightLabel)
		} else {
			op = ">"
			reason = fmt.Sprintf("%s has 6 digits while %s has 5 digits, so %s > %s.", leftLabel, rightLabel, leftLabel, rightLabel)
		}
	case 1: // Same hundred-thousands, swapped ten-thousands and thousands.
		ht := 2 + rand.Intn(7)
		d1 := 1 + rand.Intn(8)
		d2 := 1 + rand.Intn(8)
		for d2 == d1 {
			d2 = 1 + rand.Intn(8)
		}
		tail := (1 + rand.Intn(8)) * 100
		leftVal = ht*100000 + d1*10000 + d2*1000 + tail
		rightVal = ht*100000 + d2*10000 + d1*1000 + tail
		leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
		if leftVal < rightVal {
			op = "<"
			reason = fmt.Sprintf("Both have %d hundred-thousands, so compare ten-thousands: %d0,000 < %d0,000, giving %s < %s.", ht, d1, d2, leftLabel, rightLabel)
		} else {
			op = ">"
			reason = fmt.Sprintf("Both have %d hundred-thousands, so compare ten-thousands: %d0,000 > %d0,000, giving %s > %s.", ht, d1, d2, leftLabel, rightLabel)
		}
	case 2: // Same hundred-thousands and ten-thousands, later-place hundreds/tens swap.
		lead := (10 + rand.Intn(85)) * 10000
		th := 1 + rand.Intn(8)
		d1 := 1 + rand.Intn(8)
		d2 := 1 + rand.Intn(8)
		for d2 == d1 {
			d2 = 1 + rand.Intn(8)
		}
		leftVal = lead + th*1000 + d1*100 + d2*10
		rightVal = lead + th*1000 + d2*100 + d1*10
		leftLabel, rightLabel = g4CommaInt(leftVal), g4CommaInt(rightVal)
		if leftVal < rightVal {
			op = "<"
			reason = fmt.Sprintf("The thousands period matches, so compare hundreds: %d00 < %d00, giving %s < %s.", d1, d2, leftLabel, rightLabel)
		} else {
			op = ">"
			reason = fmt.Sprintf("The thousands period matches, so compare hundreds: %d00 > %d00, giving %s > %s.", d1, d2, leftLabel, rightLabel)
		}
	case 3: // True 6-digit expanded-vs-standard equality.
		ht := 2 + rand.Intn(7)
		th := 1 + rand.Intn(8)
		h := 1 + rand.Intn(8)
		val := ht*100000 + th*1000 + h*100
		expStr := fmt.Sprintf("%s + %s + %d", g4CommaInt(ht*100000), g4CommaInt(th*1000), h*100)
		stdStr := g4CommaInt(val)
		leftVal, rightVal = val, val
		if rand.Intn(2) == 0 {
			leftLabel, rightLabel = stdStr, expStr
		} else {
			leftLabel, rightLabel = expStr, stdStr
		}
		op = "="
		reason = fmt.Sprintf("Combine the expanded form: %s = %s, so both sides have the exact same value (%s = %s).", expStr, stdStr, leftLabel, rightLabel)
	default: // False 6-digit expanded trap (ten-thousands vs thousands).
		ht := 2 + rand.Intn(7)
		d := 1 + rand.Intn(8)
		bigVal := ht*100000 + d*10000
		smallVal := ht*100000 + d*1000
		expSmall := fmt.Sprintf("%s + %s", g4CommaInt(ht*100000), g4CommaInt(d*1000))
		if rand.Intn(2) == 0 {
			leftVal, rightVal = bigVal, smallVal
			leftLabel, rightLabel = g4CommaInt(bigVal), expSmall
			op = ">"
			reason = fmt.Sprintf("%s equals %s (not %s). Comparing ten-thousands: %d0,000 > 0, so %s > %s.", expSmall, g4CommaInt(smallVal), g4CommaInt(bigVal), d, leftLabel, rightLabel)
		} else {
			leftVal, rightVal = smallVal, bigVal
			leftLabel, rightLabel = expSmall, g4CommaInt(bigVal)
			op = "<"
			reason = fmt.Sprintf("%s equals %s (not %s). Comparing ten-thousands: 0 < %d0,000, so %s < %s.", expSmall, g4CommaInt(smallVal), g4CommaInt(bigVal), d, leftLabel, rightLabel)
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

// grade4CompareWholeUpperOrder serves upper Grade 4 (4.NBT.2) ordering of three
// 5- and 6-digit numbers up to 999,999 when difficulty >= 0.5.
func grade4CompareWholeUpperOrder(kp int) generator.Problem {
	ht := 2 + rand.Intn(7)
	d1 := 1 + rand.Intn(8)
	d2 := 1 + rand.Intn(8)
	for d2 == d1 {
		d2 = 1 + rand.Intn(8)
	}
	var nums []int
	if rand.Intn(2) == 0 {
		nums = []int{
			(8+rand.Intn(2))*10000 + d1*1000 + 400,
			100000 + d1*1000 + 200,
			100000 + d2*10000 + 200,
		}
	} else {
		nums = []int{
			ht*100000 + d1*10000 + d2*1000 + 500,
			ht*100000 + d2*10000 + d1*1000 + 500,
			ht*100000 + d1*1000 + d2*100,
		}
	}
	ordered := append([]int(nil), nums...)
	sort.Ints(ordered)
	perms := [][3]int{{0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	perm := perms[rand.Intn(len(perms))]
	shown := []int{ordered[perm[0]], ordered[perm[1]], ordered[perm[2]]}
	answer := fmt.Sprintf("%d,%d,%d", ordered[0], ordered[1], ordered[2])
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

func grade4CompareWholeProblem(kp int, difficulty float64) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if difficulty >= 0.5 {
		if mode == 1 {
			return grade4CompareWholeUpperCmp(kp)
		}
		return grade4CompareWholeUpperOrder(kp)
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
// 382 + 419, 684 - 219 and 718 - 289) and KP 0 mixes both.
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
		if (a == 684 && b == 219) || (a == 718 && b == 289) {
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
// KP 3 computes the bridged sum (tens digits 3, 6) and KP 0 serves uncued two-digit bridging sums.
func grade4MakingTenProblem(kp int) generator.Problem {
	if kp == 0 {
		// Independent Review/Quiz (KP 0): serve 100% uncued two-digit bridging sums
		// below 90 (no crossing-hundreds surprises, excluding worked 28) instead of sub-steps.
		var pool0 [][2]int
		for tens := 1; tens <= 8; tens++ {
			for ones := 6; ones <= 9; ones++ {
				a := tens*10 + ones
				if a == 28 {
					continue
				}
				need := 10 - ones
				for b := need + 1; b <= 9; b++ {
					pool0 = append(pool0, [2]int{a, b})
				}
			}
		}
		pair := pool0[rand.Intn(len(pool0))]
		a, b := pair[0], pair[1]
		need := 10 - (a % 10)
		left := b - need
		nextTen := a + need
		sum := a + b
		return generator.Problem{
			Question:    fmt.Sprintf("What is %d + %d? (enter a number)", a, b),
			Answer:      strconv.Itoa(sum),
			Explanation: fmt.Sprintf("Bridge to %d: %d + %d = %d. Then add the remaining %d (%d - %d = %d): %d + %d = %d.", nextTen, a, need, nextTen, left, b, need, left, nextTen, left, sum),
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "need": strconv.Itoa(need), "leftover": strconv.Itoa(left), "sum": strconv.Itoa(sum), "answer": strconv.Itoa(sum)},
			KPOrdinal:   kp,
		}
	}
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
		if (a == 68 && (b == 25 || b == 43)) || (a == 79 && (b == 34 || b == 45)) || (a == 64 && (b == 24 || b == 40)) {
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
		p := arithProb(kp, q, strconv.Itoa(res), expl)
		if r < 2 {
			p.Facts["product_position"] = "right"
		}
		return p
	}

	// KP 2: parameterized 3-mode generator (>150 distinct stems) with neutral
	// multi-target option families so every option shape is a genuine answer
	// across matched stories and 2x2 first-step grids (zero structural shortcuts).
	switch rand.Intn(3) {
	case 0:
		// Join-family stories sharing the exact same 2-vs-2 expression family across all 4 targets:
		// a + b x c, a x b + c, (a + b) x c and (a + c) x b.
		type joinScene struct{ place, item, box string }
		scenes := []joinScene{
			{"A studio", "lanterns", "crates"},
			{"A craft table", "beads", "trays"},
			{"A bakery", "rolls", "baskets"},
			{"A garden shed", "bulbs", "packs"},
			{"A classroom", "markers", "boxes"},
		}
		sc := scenes[rand.Intn(len(scenes))]
		var a, b, c int
		for {
			a = 3 + rand.Intn(9) // 3..11
			b = 2 + rand.Intn(6) // 2..7
			c = 3 + rand.Intn(6) // 3..8
			if a == b || b == c || a == c || (a == 3 && b == 4 && c == 2) {
				continue
			}
			// Require all 4 expression choices to evaluate to strictly distinct totals
			// so no distractor can accidentally tie the correct expression's value.
			v1, v2, v3, v4 := a+b*c, a*b+c, (a+b)*c, (a+c)*b
			if v1 != v2 && v1 != v3 && v1 != v4 && v2 != v3 && v2 != v4 && v3 != v4 {
				break
			}
		}
		eAddMul := fmt.Sprintf("%d + %d x %d", a, b, c)
		eMulAdd := fmt.Sprintf("%d x %d + %d", a, b, c)
		eParenAB := fmt.Sprintf("(%d + %d) x %d", a, b, c)
		eParenAC := fmt.Sprintf("(%d + %d) x %d", a, c, b)
		switch rand.Intn(4) {
		case 0:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s has %d loose %s plus %d %s with %d %s in each. Which expression matches the total?", sc.place, a, sc.item, b, sc.box, c, sc.item),
				correct:     eAddMul,
				distractors: [3]string{eMulAdd, eParenAB, eParenAC},
				explanation: fmt.Sprintf("The %d %s hold %d x %d = %d %s, and adding the %d loose %s gives %s = %d.", b, sc.box, b, c, b*c, sc.item, a, sc.item, eAddMul, a+b*c),
			})
		case 1:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s packs %d %s, putting %d large %s and %d small %s in every one. Which expression matches the total?", sc.place, c, sc.box, a, sc.item, b, sc.item),
				correct:     eParenAB,
				distractors: [3]string{eAddMul, eMulAdd, eParenAC},
				explanation: fmt.Sprintf("Each of the %d %s holds (%d + %d) = %d %s, so %d equal groups give %s = %d.", c, sc.box, a, b, a+b, sc.item, c, eParenAB, (a+b)*c),
			})
		case 2:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s has %d %s with %d %s in each, plus %d loose %s. Which expression matches the total?", sc.place, a, sc.box, b, sc.item, c, sc.item),
				correct:     eMulAdd,
				distractors: [3]string{eAddMul, eParenAB, eParenAC},
				explanation: fmt.Sprintf("The %d %s hold %d x %d = %d %s, and adding the %d loose %s gives %s = %d.", a, sc.box, a, b, a*b, sc.item, c, sc.item, eMulAdd, a*b+c),
			})
		default:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s fills %d %s, placing %d plain %s and %d special %s in every one. Which expression matches the total?", sc.place, b, sc.box, a, sc.item, c, sc.item),
				correct:     eParenAC,
				distractors: [3]string{eAddMul, eMulAdd, eParenAB},
				explanation: fmt.Sprintf("Each of the %d %s holds (%d + %d) = %d %s, so %d equal groups give %s = %d.", b, sc.box, a, c, a+c, sc.item, b, eParenAC, (a+c)*b),
			})
		}
	case 1:
		// Take-away / comparison stories sharing the exact same 2-vs-2 expression family across all 4 targets:
		// d - b x c, d + b x c, (d - b) x c and (d - c) x b.
		type takeScene struct{ actor, item, box string }
		scenes := []takeScene{
			{"A baker", "muffins", "boxes"},
			{"A librarian", "books", "shelves"},
			{"A farmer", "apples", "baskets"},
			{"A painter", "tiles", "trays"},
			{"A scout", "badges", "packs"},
		}
		sc := scenes[rand.Intn(len(scenes))]
		var d, b, c int
		for {
			b = 2 + rand.Intn(5) // 2..6
			c = 3 + rand.Intn(6) // 3..8
			if b == c {
				continue
			}
			d = b*c + 5 + rand.Intn(22)
			if d == b || d == c || (d == 20 && ((b == 3 && c == 4) || (b == 4 && c == 3))) {
				continue
			}
			// Require all 4 expression choices to evaluate to strictly distinct totals.
			v1, v2, v3, v4 := d-b*c, d+b*c, (d-b)*c, (d-c)*b
			if v1 != v2 && v1 != v3 && v1 != v4 && v2 != v3 && v2 != v4 && v3 != v4 {
				break
			}
		}
		eSubMul := fmt.Sprintf("%d - %d x %d", d, b, c)
		eAddMul := fmt.Sprintf("%d + %d x %d", d, b, c)
		eParenDB := fmt.Sprintf("(%d - %d) x %d", d, b, c)
		eParenDC := fmt.Sprintf("(%d - %d) x %d", d, c, b)
		switch rand.Intn(4) {
		case 0:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s starts with %d %s and packs %d %s of %d %s each. Which expression gives how many %s are left?", sc.actor, d, sc.item, b, sc.box, c, sc.item, sc.item),
				correct:     eSubMul,
				distractors: [3]string{eAddMul, eParenDB, eParenDC},
				explanation: fmt.Sprintf("First find how many %s were packed (%d x %d = %d), then subtract from %d: %s = %d.", sc.item, b, c, b*c, d, eSubMul, d-b*c),
			})
		case 1:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s prepares %d %s. Each starts with %d %s and has %d %s removed. Which expression gives the total %s remaining across all %s?", sc.actor, c, sc.box, d, sc.item, b, sc.item, sc.item, sc.box),
				correct:     eParenDB,
				distractors: [3]string{eSubMul, eAddMul, eParenDC},
				explanation: fmt.Sprintf("Each of the %d %s keeps (%d - %d) = %d %s, so across all %d %s that is %s = %d.", c, sc.box, d, b, d-b, sc.item, c, sc.box, eParenDB, (d-b)*c),
			})
		case 2:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s starts with %d %s and brings in %d more %s of %d %s each. Which expression gives the total %s now?", sc.actor, d, sc.item, b, sc.box, c, sc.item, sc.item),
				correct:     eAddMul,
				distractors: [3]string{eSubMul, eParenDB, eParenDC},
				explanation: fmt.Sprintf("The new %s add %d x %d = %d %s to the starting %d, giving %s = %d.", sc.box, b, c, b*c, sc.item, d, eAddMul, d+b*c),
			})
		default:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s sets up %d %s. Each starts with %d %s and has %d %s taken out. Which expression gives the total %s left across all %s?", sc.actor, b, sc.box, d, sc.item, c, sc.item, sc.item, sc.box),
				correct:     eParenDC,
				distractors: [3]string{eSubMul, eAddMul, eParenDB},
				explanation: fmt.Sprintf("Each of the %d %s keeps (%d - %d) = %d %s, so across all %d %s that is %s = %d.", b, sc.box, d, c, d-c, sc.item, b, sc.box, eParenDC, (d-c)*b),
			})
		}
	default:
		// First-step identification with strict 2x2 Cartesian grids ({pair1, pair2} x {op1, op2})
		// where every single option in the grid is the true answer for one of the 4 expressions.
		if rand.Intn(2) == 0 {
			var a, b, c int
			for {
				a = 3 + rand.Intn(9) // 3..11
				b = 2 + rand.Intn(7) // 2..8
				c = 2 + rand.Intn(7) // 2..8
				if a != b && b != c && a != c {
					break
				}
			}
			mAB := fmt.Sprintf("Multiply %d x %d = %d", a, b, a*b)
			mBC := fmt.Sprintf("Multiply %d x %d = %d", b, c, b*c)
			aAB := fmt.Sprintf("Add %d + %d = %d", a, b, a+b)
			aBC := fmt.Sprintf("Add %d + %d = %d", b, c, b+c)
			switch rand.Intn(4) {
			case 0: // a + b x c -> Multiply b x c
				return makeG4ArithChoice(kp, g4ArithChoice{
					stem:        fmt.Sprintf("In the expression %d + %d x %d, which calculation must you do first?", a, b, c),
					correct:     mBC,
					distractors: [3]string{mAB, aAB, aBC},
					explanation: fmt.Sprintf("Without parentheses, multiply equal groups first: %d x %d = %d, then add %d to get %d.", b, c, b*c, a, a+b*c),
				})
			case 1: // (a + b) x c -> Add a + b
				return makeG4ArithChoice(kp, g4ArithChoice{
					stem:        fmt.Sprintf("In the expression (%d + %d) x %d, which calculation must you do first?", a, b, c),
					correct:     aAB,
					distractors: [3]string{mAB, mBC, aBC},
					explanation: fmt.Sprintf("Parentheses group %d + %d = %d first, and then you multiply by %d to get %d.", a, b, a+b, c, (a+b)*c),
				})
			case 2: // a x b + c -> Multiply a x b
				return makeG4ArithChoice(kp, g4ArithChoice{
					stem:        fmt.Sprintf("In the expression %d x %d + %d, which calculation must you do first?", a, b, c),
					correct:     mAB,
					distractors: [3]string{mBC, aAB, aBC},
					explanation: fmt.Sprintf("Without parentheses, multiply equal groups first: %d x %d = %d, then add %d to get %d.", a, b, a*b, c, a*b+c),
				})
			default: // a x (b + c) -> Add b + c
				return makeG4ArithChoice(kp, g4ArithChoice{
					stem:        fmt.Sprintf("In the expression %d x (%d + %d), which calculation must you do first?", a, b, c),
					correct:     aBC,
					distractors: [3]string{mAB, mBC, aAB},
					explanation: fmt.Sprintf("Parentheses group %d + %d = %d first, and then you multiply %d x %d = %d.", b, c, b+c, a, b+c, a*(b+c)),
				})
			}
		}
		// Subtraction/multiplication 2x2 grid: {pairs (d,b), (b,c)} x {Multiply, Subtract},
		// with d > b > c >= 2 so every subtraction is strictly positive.
		var d, b, c int
		for {
			c = 2 + rand.Intn(4) // 2..5
			b = c + 2 + rand.Intn(4)
			d = b*c + 4 + rand.Intn(14)
			if d > b && b > c && d < 60 {
				break
			}
		}
		mDB := fmt.Sprintf("Multiply %d x %d = %d", d, b, d*b)
		mBC := fmt.Sprintf("Multiply %d x %d = %d", b, c, b*c)
		sDB := fmt.Sprintf("Subtract %d - %d = %d", d, b, d-b)
		sBC := fmt.Sprintf("Subtract %d - %d = %d", b, c, b-c)
		switch rand.Intn(4) {
		case 0: // d - b x c -> Multiply b x c
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("In the expression %d - %d x %d, which calculation must you do first?", d, b, c),
				correct:     mBC,
				distractors: [3]string{mDB, sDB, sBC},
				explanation: fmt.Sprintf("Without parentheses, multiply equal groups first (%d x %d = %d), then subtract from %d to get %d.", b, c, b*c, d, d-b*c),
			})
		case 1: // (d - b) x c -> Subtract d - b
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("In the expression (%d - %d) x %d, which calculation must you do first?", d, b, c),
				correct:     sDB,
				distractors: [3]string{mDB, mBC, sBC},
				explanation: fmt.Sprintf("Parentheses group %d - %d = %d first, and then you multiply by %d to get %d.", d, b, d-b, c, (d-b)*c),
			})
		case 2: // d x b - c -> Multiply d x b
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("In the expression %d x %d - %d, which calculation must you do first?", d, b, c),
				correct:     mDB,
				distractors: [3]string{mBC, sDB, sBC},
				explanation: fmt.Sprintf("Without parentheses, multiply %d x %d = %d first, then subtract %d to get %d.", d, b, d*b, c, d*b-c),
			})
		default: // d x (b - c) -> Subtract b - c
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("In the expression %d x (%d - %d), which calculation must you do first?", d, b, c),
				correct:     sBC,
				distractors: [3]string{mDB, mBC, sDB},
				explanation: fmt.Sprintf("Parentheses group %d - %d = %d first, and then you multiply %d x %d = %d.", b, c, b-c, d, b-c, d*(b-c)),
			})
		}
	}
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

	// KP 2: parameterized forward and backward clock-time problems across an hour
	// boundary (>150 distinct stems, balanced distractors above and below target).
	fmtClock := func(totMin int, mer string) string {
		h := totMin / 60
		m := totMin % 60
		return fmt.Sprintf("%d:%02d %s", h, m, mer)
	}
	mer := "p.m."
	if rand.Intn(2) == 0 {
		mer = "a.m."
	}
	if rand.Intn(2) == 0 {
		// Forward across hour boundary.
		scenes := []struct{ name, verb string }{
			{"A ferry ride", "arrive"},
			{"Music practice", "end"},
			{"A trail walk", "finish"},
			{"An art workshop", "end"},
			{"A science club", "finish"},
		}
		sc := scenes[rand.Intn(len(scenes))]
		var sH, sM, dur int
		for {
			sH = 1 + rand.Intn(9)     // 1..9 -> end in 2..10
			sM = 30 + rand.Intn(6)*5  // 30..55
			dur = 20 + rand.Intn(7)*5 // 20..50
			if sM+dur >= 65 && sM+dur <= 95 && !(sH == 2 && sM == 45 && dur == 35) && !(sH == 4 && sM == 40 && dur == 35) {
				break
			}
		}
		startTot := sH*60 + sM
		ansTot := startTot + dur
		toHour := 60 - sM
		rem := dur - toHour
		// Generate 3 distinct plausible clock distractors spanning below and above ansTot,
		// guaranteeing at least one distractor stays in the end hour (sH+1) so the hour never leaks the answer.
		offsets := []int{-15, -10, -5, 5, 10, 15, 20, -20}
		rand.Shuffle(len(offsets), func(i, j int) { offsets[i], offsets[j] = offsets[j], offsets[i] })
		used := map[int]bool{ansTot: true, startTot: true}
		dTots := make([]int, 0, 3)
		for _, off := range offsets {
			v := ansTot + off
			if v >= (sH+1)*60 && v < 12*60 && !used[v] {
				used[v] = true
				dTots = append(dTots, v)
				break
			}
		}
		for _, off := range offsets {
			v := ansTot + off
			if v >= 60 && v < 12*60 && !used[v] {
				used[v] = true
				dTots = append(dTots, v)
				if len(dTots) == 3 {
					break
				}
			}
		}
		p := makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s starts at %s and lasts %d minutes. What time does it %s?", sc.name, fmtClock(startTot, mer), dur, sc.verb),
			correct:     fmtClock(ansTot, mer),
			distractors: [3]string{fmtClock(dTots[0], mer), fmtClock(dTots[1], mer), fmtClock(dTots[2], mer)},
			explanation: fmt.Sprintf("Bridge %d minutes from %s to %d:00 %s, then add the remaining %d minutes (%d - %d = %d) to reach %s", toHour, fmtClock(startTot, mer), sH+1, mer, rem, dur, toHour, rem, fmtClock(ansTot, mer)),
		})
		p.Facts["unknown"] = "finish_time"
		return p
	}
	// Backward across hour boundary (find start time).
	scenes := []string{"A puzzle club", "A painting class", "A boat race", "A chess match", "A library tour"}
	sc := scenes[rand.Intn(len(scenes))]
	var eH, eM, dur int
	for {
		eH = 2 + rand.Intn(9)     // 2..10 -> start in 1..9
		eM = 5 + rand.Intn(5)*5   // 5..25
		dur = 25 + rand.Intn(6)*5 // 25..50
		if dur > eM && dur-eM <= 45 && !(eH == 3 && eM == 20 && dur == 35) && !(eH == 5 && eM == 15 && dur == 35) {
			break
		}
	}
	endTot := eH*60 + eM
	ansTot := endTot - dur
	rem := dur - eM
	offsets := []int{-20, -15, -10, -5, 5, 10, 15, 20}
	rand.Shuffle(len(offsets), func(i, j int) { offsets[i], offsets[j] = offsets[j], offsets[i] })
	used := map[int]bool{ansTot: true, endTot: true}
	dTots := make([]int, 0, 3)
	ansHour := ansTot / 60
	for _, off := range offsets {
		v := ansTot + off
		if v >= ansHour*60 && v < (ansHour+1)*60 && v >= 60 && v < 12*60 && !used[v] {
			used[v] = true
			dTots = append(dTots, v)
			break
		}
	}
	for _, off := range offsets {
		v := ansTot + off
		if v >= 60 && v < 12*60 && !used[v] {
			used[v] = true
			dTots = append(dTots, v)
			if len(dTots) == 3 {
				break
			}
		}
	}
	p := makeG4ArithChoice(kp, g4ArithChoice{
		stem:        fmt.Sprintf("%s ends at %s after lasting %d minutes. What time did it start?", sc, fmtClock(endTot, mer), dur),
		correct:     fmtClock(ansTot, mer),
		distractors: [3]string{fmtClock(dTots[0], mer), fmtClock(dTots[1], mer), fmtClock(dTots[2], mer)},
		explanation: fmt.Sprintf("Count back %d minutes from %s to %d:00 %s, then count back the remaining %d minutes (%d - %d = %d) from %d:00 %s to reach %s", eM, fmtClock(endTot, mer), eH, mer, rem, dur, eM, rem, eH, mer, fmtClock(ansTot, mer)),
	})
	p.Facts["unknown"] = "start_time"
	return p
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
			Question:    fmt.Sprintf("An item costs \\$%d.%02d and is paid for with a \\$%d.00 bill. What is the change in total cents? (enter a whole number of cents)", pDol, pCen, bill),
			Answer:      strconv.Itoa(change),
			Explanation: expl,
			Facts:       map[string]string{"price": strconv.Itoa(priceCents), "paid": strconv.Itoa(bill * 100), "change": strconv.Itoa(change), "answer": strconv.Itoa(change)},
			KPOrdinal:   kp,
		}
	}

	// KP 2: parameterized single-item and two-item dollar-and-cents change (>150
	// distinct stems, rank-balanced distractors so min/max shortcuts fail).
	fmtMoney := func(cents int) string {
		return fmt.Sprintf(`\$%d.%02d`, cents/100, cents%100)
	}
	pickDistractors := func(change, billCents int) [3]string {
		// Build plausible error offsets both below and above change, then balance rank 0..3.
		cands := []int{change - 100, change + 100, change - 10, change + 10, change - 110, change + 110, change - 90, change + 90}
		var below, above []int
		for _, v := range cands {
			if v > 15 && v < billCents && v != change {
				if v < change {
					below = append(below, v)
				} else {
					above = append(above, v)
				}
			}
		}
		rand.Shuffle(len(below), func(i, j int) { below[i], below[j] = below[j], below[i] })
		rand.Shuffle(len(above), func(i, j int) { above[i], above[j] = above[j], above[i] })
		maxRank := min(3, len(below))
		minRank := max(0, 3-len(above))
		rank := minRank
		if maxRank > minRank {
			rank = minRank + rand.Intn(maxRank-minRank+1)
		}
		dVals := append(append([]int{}, below[:rank]...), above[:3-rank]...)
		return [3]string{fmtMoney(dVals[0]), fmtMoney(dVals[1]), fmtMoney(dVals[2])}
	}
	if rand.Intn(2) == 0 {
		// Single-item purchase with $10.00 or $20.00 bill.
		goods := []string{"A compass", "A sketchbook", "A brass whistle", "A lantern kit", "A canvas pack", "A field journal"}
		item := goods[rand.Intn(len(goods))]
		bill := 10
		if rand.Intn(2) == 0 {
			bill = 20
		}
		centsPool := []int{15, 22, 28, 35, 42, 45, 58, 62, 68, 72, 78, 84, 85}
		pCen := centsPool[rand.Intn(len(centsPool))]
		pDol := 3 + rand.Intn(bill-5) // leaves at least $1.15 change and $3+ price
		if rand.Intn(5) == 0 {
			pDol = bill - 1 // ~20% sub-$1.00 change ($0.xx)
		}
		price := pDol*100 + pCen
		change := bill*100 - price
		toNext := 100 - pCen
		nextDol := pDol + 1
		extraDol := bill - nextDol
		var expl string
		if extraDol == 0 {
			expl = fmt.Sprintf("Count up from %s to %s: +%d cents reaches %s, giving %s.", fmtMoney(price), fmtMoney(bill*100), toNext, fmtMoney(bill*100), fmtMoney(change))
		} else {
			expl = fmt.Sprintf("Count up from %s: +%d cents reaches %s, then +%s reaches %s, giving %s.", fmtMoney(price), toNext, fmtMoney(nextDol*100), fmtMoney(extraDol*100), fmtMoney(bill*100), fmtMoney(change))
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s costs %s. Paid with a %s bill, how much change should be returned?", item, fmtMoney(price), fmtMoney(bill*100)),
			correct:     fmtMoney(change),
			distractors: pickDistractors(change, bill*100),
			explanation: expl,
		})
	}
	// Two-item combined purchase with $10.00 or $20.00 bill.
	pairs := [][2]string{
		{"A notebook", "a pen"},
		{"A lantern bulb", "a battery"},
		{"A map", "a pouch"},
		{"A brush", "a paint tin"},
		{"A rope coil", "a hook"},
	}
	pr := pairs[rand.Intn(len(pairs))]
	bill := 10
	if rand.Intn(2) == 0 {
		bill = 20
	}
	c5 := []int{15, 20, 25, 30, 35, 40, 45, 55, 60, 65, 70, 75, 80, 85}
	var p1, p2, total, change int
	for {
		maxD := bill/2 - 1
		p1 = (1+rand.Intn(maxD))*100 + c5[rand.Intn(len(c5))]
		p2 = (1+rand.Intn(maxD))*100 + c5[rand.Intn(len(c5))]
		total = p1 + p2
		change = bill*100 - total
		if change >= 120 && total%100 != 0 {
			break
		}
	}
	toNext := 100 - (total % 100)
	nextDol := total/100 + 1
	extraDol := bill - nextDol
	p := makeG4ArithChoice(kp, g4ArithChoice{
		stem:        fmt.Sprintf("%s costs %s and %s costs %s. Paid with a %s bill, how much change should be returned?", pr[0], fmtMoney(p1), pr[1], fmtMoney(p2), fmtMoney(bill*100)),
		correct:     fmtMoney(change),
		distractors: pickDistractors(change, bill*100),
		explanation: fmt.Sprintf("Add both items first: %s + %s = %s. Count up to %s: +%d cents reaches %s, then +%s gives %s.", fmtMoney(p1), fmtMoney(p2), fmtMoney(total), fmtMoney(bill*100), toNext, fmtMoney(nextDol*100), fmtMoney(extraDol*100), fmtMoney(change)),
	})
	if kp == 2 {
		p.Facts["items"] = "2"
	}
	return p
}
