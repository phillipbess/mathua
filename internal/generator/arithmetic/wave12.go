package arithmetic

// Wave 12 arithmetic concepts. Every answer is an integer and every operand
// needed to recompute it is published in Facts.

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave12(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"arith.add.three_addends":       "add_three",
		"arith.add.four_digit":          "add_four",
		"arith.add.regroup_twice":       "add_regroup",
		"arith.sub.four_digit":          "sub_four",
		"arith.sub.regroup_twice":       "sub_regroup",
		"arith.sub.missing_subtrahend":  "sub_missing",
		"arith.mult.three_by_two":       "mult_three_two",
		"arith.mult.powers_ten":         "mult_powers",
		"arith.mult.three_by_three":     "mult_three_three",
		"arith.div.three_digit_divisor": "div_three",
		"arith.div.average":             "div_average",
		"arith.div.missing_dividend":    "div_missing",
		"arith.estimate.compatible":     "estimate_compatible",
		"arith.estimate.reasonableness": "estimate_reason",
		"arith.order_ops.exponents":     "order_exponents",
		"arith.neg.temperature":         "neg_temperature",
		"arith.neg.elevation":           "neg_elevation",
		"arith.order_ops.brackets":      "order_brackets",
		"arith.order_ops.negatives":     "order_negatives",
		"arith.word.unit_rate":          "word_unit_rate",
		"arith.word.comparison":         "word_comparison",
		"arith.dec.compare":             "dec_compare",
		"arith.dec.add":                 "dec_add",
		"arith.money.total":             "money_total",
		"arith.money.discount":          "money_discount",
		"arith.money.unit_price":        "money_unit_price",
		"arith.time.convert":            "time_convert",
		"arith.time.duration":           "time_duration",
		"arith.time.pace":               "time_pace",
		"arith.factor.divisor_count":    "divisor_count",
	} {
		reg.Register(id, &w12Gen{kind: kind})
	}
}

type w12Gen struct{ kind string }

func (g *w12Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "add_three":
		return w12AddThree(kp)
	case "add_four":
		if ctx.Grade4 && (ctx.KPOrdinal == 0 || ctx.KPOrdinal == 4) {
			return w12AddFour(ctx.KPOrdinal, true, ctx.Difficulty)
		}
		return w12AddFour(kp, ctx.Grade4, ctx.Difficulty)
	case "add_regroup":
		return w12AddRegroup(kp)
	case "sub_four":
		return w12SubFour(kp)
	case "sub_regroup":
		return w12SubRegroup(kp)
	case "sub_missing":
		return w12SubMissing(kp)
	case "mult_three_two":
		return w12MultThreeTwo(kp)
	case "mult_powers":
		return w12MultPowers(kp)
	case "mult_three_three":
		return w12MultThreeThree(kp)
	case "div_three":
		return w12DivThree(kp)
	case "div_average":
		return w12DivAverage(kp)
	case "div_missing":
		return w12DivMissing(kp)
	case "estimate_compatible":
		return w12EstimateCompatible(kp)
	case "estimate_reason":
		return w12EstimateReason(kp)
	case "order_exponents":
		return w12OrderExponents(kp)
	case "neg_temperature":
		return w12NegTemperature(kp)
	case "neg_elevation":
		return w12NegElevation(kp)
	case "order_brackets":
		return w12OrderBrackets(kp)
	case "order_negatives":
		return w12OrderNegatives(kp)
	case "word_unit_rate":
		return w12WordUnitRate(kp)
	case "word_comparison":
		if ctx.Grade4 {
			return w12WordComparison(ctx.KPOrdinal, true)
		}
		return w12WordComparison(kp, false)
	case "dec_compare":
		return w12DecCompare(kp, ctx.Grade4)
	case "dec_add":
		if ctx.Grade4 {
			return grade4TenthsHundredths(ctx.KPOrdinal, ctx.RetryFocus)
		}
		return w12DecAdd(kp)
	case "money_total":
		return w12MoneyTotal(kp)
	case "money_discount":
		return w12MoneyDiscount(kp)
	case "money_unit_price":
		return w12MoneyUnitPrice(kp)
	case "time_convert":
		return w12TimeConvert(kp)
	case "time_duration":
		return w12TimeDuration(kp)
	case "time_pace":
		return w12TimePace(kp)
	case "divisor_count":
		return w12DivisorCount(kp)
	}
	return generator.Problem{Question: "What is 2 + 2? (enter a number)", Answer: "4", Explanation: "2 + 2 = 4.", KPOrdinal: kp}
}

func w12R(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func w12P(o int, q, a, ex string, f map[string]string) generator.Problem {
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w12I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w12AddThree(kp int) generator.Problem {
	var a, b, c int
	switch kp {
	case 1:
		a, b, c = w12R(10, 99), w12R(10, 99), w12R(10, 99)
	case 2:
		a, b, c = w12R(100, 999), w12R(100, 999), w12R(100, 999)
	default:
		a, b, c = w12R(1000, 9999), w12R(1000, 9999), w12R(1000, 9999)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	w12I(f, "c", c)
	sum := a + b + c
	return w12P(kp, fmt.Sprintf("What is %d + %d + %d? (enter a number)", a, b, c),
		strconv.Itoa(sum), fmt.Sprintf("%d + %d = %d, then %d + %d = %d.", a, b, a+b, a+b, c, sum), f)
}

func drawG4AddFourPair(diff float64, isWorked func(int, int) bool) (int, int) {
	countTrades := func(x, y int) int {
		c1 := (x%10 + y%10) / 10
		c2 := ((x/10)%10 + (y/10)%10 + c1) / 10
		c3 := ((x/100)%10 + (y/100)%10 + c2) / 10
		return c1 + c2 + c3
	}
	switch {
	case diff < 0.35:
		// Easy: 0 column trades, sum strictly < 10,000.
		for {
			ka := w12R(1, 7)
			kb := w12R(1, 9-ka)
			ha := w12R(0, 8)
			hb := w12R(0, 9-ha)
			ta := w12R(0, 8)
			tb := w12R(0, 9-ta)
			oa := w12R(1, 8)
			ob := w12R(1, 9-oa)
			a := ka*1000 + ha*100 + ta*10 + oa
			b := kb*1000 + hb*100 + tb*10 + ob
			if !isWorked(a, b) && a+b < 10000 && countTrades(a, b) == 0 {
				return a, b
			}
		}
	case diff < 0.7:
		// Medium: 1 or 2 column trades, sum strictly < 10,000.
		for {
			a, b := w12R(1150, 6899), w12R(1150, 6899)
			tr := countTrades(a, b)
			if !isWorked(a, b) && a+b < 10000 && (tr == 1 || tr == 2) {
				return a, b
			}
		}
	default:
		// Hard: 2 or 3 column trades, ~50% crossing into ten-thousands (>= 10,000).
		wantCross := rand.Intn(2) == 0
		for {
			a, b := w12R(2150, 8899), w12R(2150, 8899)
			tr := countTrades(a, b)
			if !isWorked(a, b) && tr >= 2 && (a+b >= 10000) == wantCross {
				return a, b
			}
		}
	}
}

func w12AddFour(kp int, g4 bool, diff float64) generator.Problem {
	var a, b int
	if g4 {
		isWorked := func(x, y int) bool {
			return (x == 2648 && y == 1527) || (x == 1527 && y == 2648) ||
				(x == 4875 && y == 2348) || (x == 2348 && y == 4875) ||
				(x == 3864 && y == 2329) || (x == 2329 && y == 3864)
		}
		// Keep each KP strictly on one decision (KP 1 exact 4-digit sum, KP 2 trade count,
		// KP 3 rounded-hundreds estimate, KP 4 5- and 6-digit addition up to 1,000,000).
		// Independent review/quiz (kp == 0) assesses exact addition across both 4-digit and 5-/6-digit sums.
		mode := kp
		if mode == 4 {
			return g4MultiDigitAddMillionKP4(4)
		}
		if mode == 0 && rand.Intn(4) == 0 {
			return g4MultiDigitAddMillionKP4(1)
		}
		if mode < 1 || mode > 3 {
			mode = 1
		}
		switch mode {
		case 1:
			a, b = drawG4AddFourPair(diff, isWorked)
		case 2:
			// Reachable 0, 1, 2 and 3 trade counts (25% each), including propagated carries
			// (e.g. 1999 + 1001 = 3 trades) and zero-trade controls (e.g. 1234 + 2345).
			targetTrades := rand.Intn(4)
			countTrades := func(x, y int) int {
				c1 := (x%10 + y%10) / 10
				c2 := ((x/10)%10 + (y/10)%10 + c1) / 10
				c3 := ((x/100)%10 + (y/100)%10 + c2) / 10
				return c1 + c2 + c3
			}
			for {
				if targetTrades == 0 {
					ka := w12R(1, 7)
					kb := w12R(1, 9-ka)
					ha := w12R(0, 8)
					hb := w12R(0, 9-ha)
					ta := w12R(0, 8)
					tb := w12R(0, 9-ta)
					oa := w12R(1, 8)
					ob := w12R(1, 9-oa)
					a = ka*1000 + ha*100 + ta*10 + oa
					b = kb*1000 + hb*100 + tb*10 + ob
				} else if targetTrades == 3 && rand.Intn(3) == 0 {
					// Include propagated carries through 9s (like 1999 + 1001).
					ka := w12R(1, 5)
					kb := w12R(1, 8-ka)
					oa := w12R(5, 9)
					ob := w12R(10-oa, 9)
					a = ka*1000 + 990 + oa
					b = kb*1000 + ob
				} else {
					a, b = w12R(1150, 4899), w12R(1150, 4899)
				}
				if !isWorked(a, b) && a+b < 10000 && countTrades(a, b) == targetTrades {
					break
				}
			}
		default:
			// Include exact hundreds (00) and midpoint boundaries (49, 50, 51) alongside
			// general 4-digit rounding pairs (never both exact hundreds simultaneously).
			boundaryTails := []int{0, 49, 50, 51}
			for {
				if rand.Intn(5) < 2 {
					tA := boundaryTails[rand.Intn(len(boundaryTails))]
					tB := w12R(1, 99)
					if rand.Intn(2) == 0 {
						tB = boundaryTails[rand.Intn(len(boundaryTails))]
					}
					a = w12R(11, 88)*100 + tA
					b = w12R(11, 88)*100 + tB
				} else {
					a, b = w12R(1100, 8899), w12R(1100, 8899)
				}
				if !isWorked(a, b) && (a%100 != 0 || b%100 != 0) {
					break
				}
			}
		}
		sum := a + b
		oa, ob := a%10, b%10
		ta, tb := (a/10)%10, (b/10)%10
		ha, hb := (a/100)%10, (b/100)%10
		ka, kb := a/1000, b/1000
		oS := oa + ob
		c1 := oS / 10
		tS := ta + tb + c1
		c2 := tS / 10
		hS := ha + hb + c2
		c3 := hS / 10
		kS := ka + kb + c3
		estA := ((a + 50) / 100) * 100
		estB := ((b + 50) / 100) * 100
		est := estA + estB
		f := map[string]string{}
		w12I(f, "a", a)
		w12I(f, "b", b)
		switch mode {
		case 2:
			trades := c1 + c2 + c3
			return w12P(kp, fmt.Sprintf("When adding %d + %d column by column, how many columns (ones, tens or hundreds) require a trade to the next place? (enter 0, 1, 2 or 3)", a, b), strconv.Itoa(trades),
				fmt.Sprintf("Check each place from right to left: ones %d + %d = %d (trade %d), tens %d + %d + %d = %d (trade %d), hundreds %d + %d + %d = %d (trade %d). Total columns with a trade: %d.",
					oa, ob, oS, c1, ta, tb, c1, tS, c2, ha, hb, c2, hS, c3, trades), f)
		case 3:
			return w12P(kp, fmt.Sprintf("Round each number to the nearest hundred. About how much is %d + %d altogether? (enter a number)", a, b), strconv.Itoa(est),
				fmt.Sprintf("%d rounds to %d and %d rounds to %d. Add the rounded hundreds: %d + %d = %d.", a, estA, b, estB, estA, estB, est), f)
		default:
			kNote := fmt.Sprintf("thousands %d + %d + %d = %d", ka, kb, c3, kS)
			if kS >= 10 {
				kNote = fmt.Sprintf("thousands %d + %d + %d = %d (write %d in the thousands place and trade 10 thousands for 1 ten-thousand)", ka, kb, c3, kS, kS%10)
			}
			expl := fmt.Sprintf("Add column by column from right to left: ones %d + %d = %d, tens %d + %d + %d = %d, hundreds %d + %d + %d = %d, %s. Exact sum: %d (close to the hundreds estimate %d + %d = %d).",
				oa, ob, oS, ta, tb, c1, tS, ha, hb, c2, hS, kNote, sum, estA, estB, est)
			return w12P(mode, fmt.Sprintf("What is %d + %d? (enter a number)", a, b), strconv.Itoa(sum), expl, f)
		}
	}
	switch kp {
	case 1:
		a, b = w12R(1000, 9999), w12R(100, 999)
	case 2:
		a, b = w12R(1000, 9999), w12R(1000, 9999)
	default:
		a, b = w12R(10000, 99999), w12R(1000, 9999)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d + %d? (enter a number)", a, b),
		strconv.Itoa(a+b), fmt.Sprintf("Line up the places and add: %d + %d = %d.", a, b, a+b), f)
}

func w12AddRegroup(kp int) generator.Problem {
	maxHead := 4
	if kp >= 2 {
		maxHead = 8
	}
	if kp >= 3 {
		maxHead = 9
	}
	h1, h2 := w12R(1, maxHead), w12R(1, maxHead)
	t1, t2 := w12R(5, 9), w12R(5, 9)
	u1, u2 := w12R(5, 9), w12R(5, 9)
	a := h1*100 + t1*10 + u1
	b := h2*100 + t2*10 + u2
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d + %d? (enter a number)", a, b),
		strconv.Itoa(a+b), fmt.Sprintf("The units add to %d, so carry one ten. The tens add to %d plus the carry, so carry one hundred. The total is %d.", u1+u2, t1+t2, a+b), f)
}

func w12SubFour(kp int) generator.Problem {
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(1000, 9999), w12R(100, 999)
	case 2:
		a, b = w12R(2000, 9999), w12R(1000, 1999)
	default:
		a, b = w12R(20000, 99999), w12R(1000, 9999)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d - %d? (enter a number)", a, b),
		strconv.Itoa(a-b), fmt.Sprintf("Subtract place by place: %d - %d = %d.", a, b, a-b), f)
}

func w12SubRegroup(kp int) generator.Problem {
	head := 2
	if kp >= 2 {
		head = 5
	}
	if kp >= 3 {
		head = 9
	}
	h := w12R(head, 9)
	t1, t2 := w12R(1, 4), w12R(5, 9)
	u1, u2 := w12R(1, 4), w12R(5, 9)
	a := h*100 + t1*10 + u1
	b := t2*10 + u2
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d - %d? (enter a number)", a, b),
		strconv.Itoa(a-b), fmt.Sprintf("The units need a borrow and the tens need a borrow too. After regrouping, %d - %d = %d.", a, b, a-b), f)
}

func w12SubMissing(kp int) generator.Problem {
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(30, 99), w12R(10, 29)
	case 2:
		a, b = w12R(300, 999), w12R(100, 299)
	default:
		a, b = w12R(3000, 9999), w12R(1000, 2999)
	}
	c := a - b
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "c", c)
	return w12P(kp, fmt.Sprintf("%d - ? = %d. What is the missing number? (enter a number)", a, c),
		strconv.Itoa(b), fmt.Sprintf("Subtract the result from the starting number: %d - %d = %d.", a, c, b), f)
}

func w12MultThreeTwo(kp int) generator.Problem {
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(100, 999), w12R(10, 49)
	case 2:
		a, b = w12R(100, 999), w12R(50, 99)
	default:
		a, b = w12R(1000, 9999), w12R(10, 99)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d x %d? (enter a number)", a, b),
		strconv.Itoa(a*b), fmt.Sprintf("Split %d into tens and units, multiply each part by %d, then add: %d x %d = %d.", b, a, a, b, a*b), f)
}

func w12MultPowers(kp int) generator.Problem {
	var n, k int
	switch kp {
	case 1:
		n, k = w12R(2, 99), 1
	case 2:
		n, k = w12R(2, 99), 2
	default:
		n, k = w12R(2, 999), 3
	}
	p := 1
	for i := 0; i < k; i++ {
		p *= 10
	}
	f := map[string]string{}
	w12I(f, "n", n)
	w12I(f, "k", k)
	return w12P(kp, fmt.Sprintf("What is %d x %d? (enter a number)", n, p),
		strconv.Itoa(n*p), fmt.Sprintf("Multiplying by %d appends %d zero(s): %d x %d = %d.", p, k, n, p, n*p), f)
}

func w12MultThreeThree(kp int) generator.Problem {
	var a, b int
	// Every ordinal stays inside three digits. The lesson is titled
	// "Multiplying two three-digit numbers" and a fourth digit contradicted it
	// (report 502); the ordinals climb by band instead.
	switch kp {
	case 1:
		a, b = w12R(100, 399), w12R(100, 399)
	case 2:
		a, b = w12R(400, 699), w12R(400, 699)
	default:
		a, b = w12R(700, 999), w12R(700, 999)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d x %d? (enter a number)", a, b),
		strconv.Itoa(a*b), fmt.Sprintf("Use partial products: %d x %d = %d.", a, b, a*b), f)
}

func w12DivThree(kp int) generator.Problem {
	var d, q int
	switch kp {
	case 1:
		d, q = w12R(100, 499), w12R(2, 9)
	case 2:
		d, q = w12R(100, 999), w12R(10, 99)
	default:
		d, q = w12R(100, 999), w12R(100, 999)
	}
	dividend := d * q
	f := map[string]string{}
	w12I(f, "dividend", dividend)
	w12I(f, "divisor", d)
	return w12P(kp, fmt.Sprintf("What is %d / %d? (enter a number)", dividend, d),
		strconv.Itoa(q), fmt.Sprintf("Because %d x %d = %d, the quotient is %d.", d, q, dividend, q), f)
}

func w12DivAverage(kp int) generator.Problem {
	var m, s int
	switch kp {
	case 1:
		m, s = w12R(10, 40), 2
	case 2:
		m, s = w12R(40, 120), 6
	default:
		m, s = w12R(120, 400), 15
	}
	n1, n2, n3, n4 := m-s, m-s/2, m+s/2, m+s
	if s < 4 {
		n1, n2, n3, n4 = m-2, m-1, m+1, m+2
	}
	f := map[string]string{}
	w12I(f, "n1", n1)
	w12I(f, "n2", n2)
	w12I(f, "n3", n3)
	w12I(f, "n4", n4)
	sum := n1 + n2 + n3 + n4
	return w12P(kp, fmt.Sprintf("What is the mean of %d, %d, %d and %d? (enter a number)", n1, n2, n3, n4),
		strconv.Itoa(m), fmt.Sprintf("The four numbers add to %d. Dividing by 4 gives %d.", sum, m), f)
}

func w12DivMissing(kp int) generator.Problem {
	var d, q int
	switch kp {
	case 1:
		d, q = w12R(2, 9), w12R(2, 9)
	case 2:
		d, q = w12R(10, 99), w12R(2, 9)
	default:
		d, q = w12R(100, 999), w12R(10, 99)
	}
	r := w12R(0, d-1)
	dividend := d*q + r
	f := map[string]string{}
	w12I(f, "divisor", d)
	w12I(f, "quotient", q)
	w12I(f, "remainder", r)
	return w12P(kp, fmt.Sprintf("A division has divisor %d, quotient %d and remainder %d. What is the dividend? (enter a number)", d, q, r),
		strconv.Itoa(dividend), fmt.Sprintf("Multiply the divisor by the quotient, then add the remainder: %d x %d + %d = %d.", d, q, r, dividend), f)
}

func w12EstimateCompatible(kp int) generator.Problem {
	var friendly, q int
	switch kp {
	case 1:
		friendly, q = w12R(2, 9)*10, w12R(10, 99)
	case 2:
		friendly, q = w12R(2, 9)*100, w12R(10, 99)
	default:
		friendly, q = w12R(2, 9)*100, w12R(100, 999)
	}
	delta := w12R(1, 4)
	if rand.Intn(2) == 0 {
		delta = -delta
	}
	divisor := friendly + delta
	if divisor <= 1 {
		divisor = friendly + 1
	}
	dividend := friendly * q
	// Show the division a learner can do in their head. "Since 740 / 20 = 37"
	// assumes exactly the step being asked for; cancelling the same zeros from
	// both numbers makes it visible.
	scale := 10
	if friendly >= 100 {
		scale = 100
	}
	f := map[string]string{}
	w12I(f, "dividend", dividend)
	w12I(f, "divisor", divisor)
	w12I(f, "friendly", friendly)
	return w12P(kp, fmt.Sprintf("Estimate %d / %d by using the compatible number %d. What is the estimated quotient? (enter a number)", dividend, divisor, friendly),
		strconv.Itoa(q), fmt.Sprintf("Treat the divisor as %d. %d / %d is the same as %d / %d, which is %d, so the estimate is %d.", friendly, dividend, friendly, dividend/scale, friendly/scale, q, q), f)
}

func w12EstimateReason(kp int) generator.Problem {
	var a, b, unit int
	switch kp {
	case 1:
		a, b, unit = w12R(100, 999), w12R(100, 999), 100
	case 2:
		a, b, unit = w12R(1000, 9999), w12R(1000, 9999), 1000
	default:
		a, b, unit = w12R(10000, 99999), w12R(10000, 99999), 10000
	}
	round := func(n int) int {
		return ((n + unit/2) / unit) * unit
	}
	est := round(a) + round(b)
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	w12I(f, "unit", unit)
	return w12P(kp, fmt.Sprintf("Estimate %d + %d by rounding each number to the nearest %d. What is the estimated sum? (enter a number)", a, b, unit),
		strconv.Itoa(est), fmt.Sprintf("%d rounds to %d and %d rounds to %d, so the estimate is %d.", a, round(a), b, round(b), est), f)
}

func w12OrderExponents(kp int) generator.Problem {
	var a, b, c, d int
	var answer int
	var q, ex string
	switch kp {
	case 1:
		a, b, c, d = w12R(1, 20), w12R(2, 5), w12R(2, 3), 0
		p := 1
		for i := 0; i < c; i++ {
			p *= b
		}
		answer = a + p
		q = fmt.Sprintf("What is %d + %d^%d? (enter a number)", a, b, c)
		ex = fmt.Sprintf("The power first: %d^%d = %d. Then %d + %d = %d.", b, c, p, a, p, answer)
	case 2:
		a, b, c, d = w12R(10, 40), w12R(2, 5), w12R(2, 3), w12R(2, 6)
		p := 1
		for i := 0; i < c; i++ {
			p *= b
		}
		answer = a + p*d
		q = fmt.Sprintf("What is %d + %d^%d x %d? (enter a number)", a, b, c, d)
		ex = fmt.Sprintf("The power first: %d^%d = %d. Then %d x %d = %d, and %d + %d = %d.", b, c, p, p, d, p*d, a, p*d, answer)
	default:
		a, b, c, d = w12R(2, 9), w12R(2, 9), w12R(2, 3), w12R(1, 50)
		base := a + b
		p := 1
		for i := 0; i < c; i++ {
			p *= base
		}
		answer = p - d
		q = fmt.Sprintf("What is (%d + %d)^%d - %d? (enter a number)", a, b, c, d)
		ex = fmt.Sprintf("Brackets first: %d + %d = %d. Then %d^%d = %d, and %d - %d = %d.", a, b, base, base, c, p, p, d, answer)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	w12I(f, "c", c)
	w12I(f, "d", d)
	return w12P(kp, q, strconv.Itoa(answer), ex, f)
}

func w12NegTemperature(kp int) generator.Problem {
	var start, change int
	switch kp {
	case 1:
		start, change = w12R(-10, 10), w12R(-10, 10)
	case 2:
		start, change = w12R(-30, 30), w12R(-20, 20)
	default:
		start, change = w12R(-40, 5), w12R(5, 30)
	}
	f := map[string]string{}
	w12I(f, "start", start)
	w12I(f, "change", change)
	return w12P(kp, fmt.Sprintf("The temperature starts at %d degrees and changes by %d degrees. What is the final temperature? (enter a number)", start, change),
		strconv.Itoa(start+change), fmt.Sprintf("%d + (%d) = %d.", start, change, start+change), f)
}

func w12NegElevation(kp int) generator.Problem {
	var high, low int
	switch kp {
	case 1:
		high, low = w12R(0, 100), w12R(-100, -1)
	case 2:
		high, low = w12R(100, 500), w12R(-400, -100)
	default:
		high, low = w12R(1000, 8000), w12R(-500, -50)
	}
	depth := -low
	f := map[string]string{}
	w12I(f, "high", high)
	w12I(f, "low", low)
	w12I(f, "depth", depth)
	return w12P(kp, fmt.Sprintf("A peak is %d metres above sea level and a valley is %d metres below sea level. How many metres apart are they? (enter a number)", high, depth),
		strconv.Itoa(high-low), fmt.Sprintf("The valley is %d metres below sea level, which is an elevation of %d metres. Subtract the lower elevation from the higher one: %d - (%d) = %d.", depth, low, high, low, high-low), f)
}

func w12OrderBrackets(kp int) generator.Problem {
	var a, b, c, d int
	switch kp {
	case 1:
		a, b, c, d = w12R(2, 9), w12R(2, 9), w12R(2, 5), w12R(1, 9)
	case 2:
		a, b, c, d = w12R(10, 40), w12R(10, 40), w12R(2, 9), w12R(5, 40)
	default:
		a, b, c, d = w12R(20, 90), w12R(20, 90), w12R(3, 12), w12R(10, 90)
	}
	answer := (a+b)*c - d
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	w12I(f, "c", c)
	w12I(f, "d", d)
	return w12P(kp, fmt.Sprintf("What is (%d + %d) x %d - %d? (enter a number)", a, b, c, d),
		strconv.Itoa(answer), fmt.Sprintf("Brackets first: %d + %d = %d. Then %d x %d = %d, and %d - %d = %d.", a, b, a+b, a+b, c, (a+b)*c, (a+b)*c, d, answer), f)
}

func w12OrderNegatives(kp int) generator.Problem {
	a, b, c, d := w12R(1, 20), w12R(1, 20), w12R(2, 9), w12R(1, 20)
	var answer int
	var q, ex string
	switch kp {
	case 1:
		answer = -a + b*c - d
		q = fmt.Sprintf("What is -%d + %d x %d - %d? Use the order of operations. (enter a number)", a, b, c, d)
		ex = fmt.Sprintf("Multiply first: %d x %d = %d. Then -%d + %d - %d = %d.", b, c, b*c, a, b*c, d, answer)
	case 2:
		answer = (a-b)*c + d
		q = fmt.Sprintf("What is (%d - %d) x %d + %d? (enter a number)", a, b, c, d)
		ex = fmt.Sprintf("Brackets first: %d - %d = %d. Then %d x %d + %d = %d.", a, b, a-b, a-b, c, d, answer)
	default:
		answer = a - (b+c)*d
		q = fmt.Sprintf("What is %d - (%d + %d) x %d? (enter a number)", a, b, c, d)
		ex = fmt.Sprintf("Brackets first: %d + %d = %d. Then %d x %d = %d, and %d - %d = %d.", b, c, b+c, b+c, d, (b+c)*d, a, (b+c)*d, answer)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	w12I(f, "c", c)
	w12I(f, "d", d)
	return w12P(kp, q, strconv.Itoa(answer), ex, f)
}

func w12WordUnitRate(kp int) generator.Problem {
	var n, unit int
	switch kp {
	case 1:
		n, unit = w12R(2, 6), w12R(5, 40)
	case 2:
		n, unit = w12R(3, 12), w12R(10, 90)
	default:
		n, unit = w12R(5, 20), w12R(50, 400)
	}
	cost := n * unit
	f := map[string]string{}
	w12I(f, "items", n)
	w12I(f, "cost", cost)
	return w12P(kp, fmt.Sprintf("%d identical items cost %d cents. What is the cost of one item in cents? (enter a number)", n, cost),
		strconv.Itoa(unit), fmt.Sprintf("Divide the total cost by the number of items: %d / %d = %d cents.", cost, n, unit), f)
}

func w12WordComparison(kp int, g4 bool) generator.Problem {
	if g4 {
		return grade4WordComparison(kp)
	}
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(20, 99), w12R(1, 19)
	case 2:
		a, b = w12R(100, 999), w12R(10, 99)
	default:
		a, b = w12R(1000, 9999), w12R(100, 999)
	}
	f := map[string]string{}
	w12I(f, "first", a)
	w12I(f, "second", b)
	return w12P(kp, fmt.Sprintf("One shelf holds %d books and another holds %d books. How many more books does the first shelf hold? (enter a number)", a, b),
		strconv.Itoa(a-b), fmt.Sprintf("Subtract the smaller count from the larger: %d - %d = %d.", a, b, a-b), f)
}

func w12DecCompare(kp int, g4 bool) generator.Problem {
	if g4 {
		type decPair struct {
			leftStr, rightStr string
			leftH, rightH     int
		}
		var pair decPair
		isWorkedDec := func(l, r string) bool {
			key := l + "|" + r
			switch key {
			case "0.4|0.38", "0.38|0.4", "0.07|0.7", "0.7|0.07", "0.5|0.50", "0.50|0.5",
				"2.9|3.01", "3.01|2.9", "2.4|2.39", "2.39|2.4", "1.8|1.80", "1.80|1.8":
				return true
			}
			return false
		}
		for attempt := 0; attempt < 12; attempt++ {
			switch kp {
			case 1:
				// Tenths versus hundredths (~12.5% trailing-zero equality boundary check,
				// ~43.75% shorter-decimal larger and ~43.75% longer-decimal larger so
				// neither "more digits" nor "fewer digits" shortcuts can pass KP 1).
				t := w12R(2, 8)
				if rand.Intn(8) == 0 {
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("0.%d", t), fmt.Sprintf("0.%d0", t), t * 10, t * 10}
					} else {
						pair = decPair{fmt.Sprintf("0.%d0", t), fmt.Sprintf("0.%d", t), t * 10, t * 10}
					}
				} else {
					var other int
					if rand.Intn(2) == 0 {
						other = t*10 - w12R(1, 9)
					} else {
						other = t*10 + w12R(1, 9)
					}
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("0.%d", t), fmt.Sprintf("0.%02d", other), t * 10, other}
					} else {
						pair = decPair{fmt.Sprintf("0.%02d", other), fmt.Sprintf("0.%d", t), other, t * 10}
					}
				}
			case 2:
				// Zero-tenths and mixed hundredths traps (~12.5% equality boundary check, ~87.5% genuine < / >).
				if rand.Intn(8) == 0 {
					t := w12R(1, 9)
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("0.%d0", t), fmt.Sprintf("0.%d", t), t * 10, t * 10}
					} else {
						pair = decPair{fmt.Sprintf("0.%d", t), fmt.Sprintf("0.%d0", t), t * 10, t * 10}
					}
				} else if rand.Intn(2) == 0 {
					d := w12R(1, 9)
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("0.0%d", d), fmt.Sprintf("0.%d", d), d, d * 10}
					} else {
						pair = decPair{fmt.Sprintf("0.%d", d), fmt.Sprintf("0.0%d", d), d * 10, d}
					}
				} else {
					t := w12R(2, 8)
					h := t*10 + w12R(1, 9)
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("0.%02d", h), fmt.Sprintf("0.%d", t), h, t * 10}
					} else {
						pair = decPair{fmt.Sprintf("0.%d", t), fmt.Sprintf("0.%02d", h), t * 10, h}
					}
				}
			default:
				// Place-by-place comparison with whole numbers, tenths and hundredths (~12.5% equality check).
				w := w12R(1, 6)
				t := w12R(2, 8)
				if rand.Intn(8) == 0 {
					if rand.Intn(2) == 0 {
						pair = decPair{fmt.Sprintf("%d.%d", w, t), fmt.Sprintf("%d.%d0", w, t), w*100 + t*10, w*100 + t*10}
					} else {
						pair = decPair{fmt.Sprintf("%d.%d0", w, t), fmt.Sprintf("%d.%d", w, t), w*100 + t*10, w*100 + t*10}
					}
				} else {
					switch rand.Intn(3) {
					case 0:
						other := t*10 - w12R(1, 9)
						if rand.Intn(2) == 0 {
							pair = decPair{fmt.Sprintf("%d.%d", w, t), fmt.Sprintf("%d.%02d", w, other), w*100 + t*10, w*100 + other}
						} else {
							pair = decPair{fmt.Sprintf("%d.%02d", w, other), fmt.Sprintf("%d.%d", w, t), w*100 + other, w*100 + t*10}
						}
					case 1:
						d := w12R(1, 9)
						if rand.Intn(2) == 0 {
							pair = decPair{fmt.Sprintf("%d.0%d", w, d), fmt.Sprintf("%d.%d", w, d), w*100 + d, w*100 + d*10}
						} else {
							pair = decPair{fmt.Sprintf("%d.%d", w, d), fmt.Sprintf("%d.0%d", w, d), w*100 + d*10, w*100 + d}
						}
					default:
						hiWhole := w + 1
						bigDec := w12R(75, 98)
						smallDec := w12R(1, 19)
						if bigDec%10 == 0 {
							bigDec = 85
						}
						loStr := fmt.Sprintf("%d.%02d", w, bigDec)
						if rand.Intn(2) == 0 {
							loStr = fmt.Sprintf("%d.9", w)
							bigDec = 90
						}
						hiStr := fmt.Sprintf("%d.%02d", hiWhole, smallDec)
						if rand.Intn(2) == 0 {
							pair = decPair{loStr, hiStr, w*100 + bigDec, hiWhole*100 + smallDec}
						} else {
							pair = decPair{hiStr, loStr, hiWhole*100 + smallDec, w*100 + bigDec}
						}
					}
				}
			}
			if !isWorkedDec(pair.leftStr, pair.rightStr) {
				break
			}
		}
		op := "="
		ans := "equal to (=)"
		if pair.leftH > pair.rightH {
			op = ">"
			ans = "greater than (>)"
		} else if pair.leftH < pair.rightH {
			op = "<"
			ans = "less than (<)"
		}
		cue := "Line up the decimal points. Which place is different first?"
		if op == "=" {
			cue = "A zero at the end adds zero hundredths. Does that change the amount?"
		} else if pair.leftH/100 != pair.rightH/100 {
			lOne, rOne := pair.leftH/100, pair.rightH/100
			lWord, rWord := "ones", "ones"
			if lOne == 1 {
				lWord = "one"
			}
			if rOne == 1 {
				rWord = "one"
			}
			cue = fmt.Sprintf("Compare the ones place first: %d %s versus %d %s.", lOne, lWord, rOne, rWord)
		} else if pair.leftH%100 < 10 || pair.rightH%100 < 10 {
			cue = "Look just after the point. A zero there means zero tenths."
		}
		hundredthsWord := func(n int) string {
			if n == 1 {
				return "1 hundredth"
			}
			return fmt.Sprintf("%d hundredths", n)
		}
		expl := cue + fmt.Sprintf(" Write both in hundredths: %s = %s and %s = %s. Since %d %s %d, %s %s %s.",
			pair.leftStr, hundredthsWord(pair.leftH), pair.rightStr, hundredthsWord(pair.rightH), pair.leftH, op, pair.rightH, pair.leftStr, op, pair.rightStr)
		f := map[string]string{
			"a":      strconv.Itoa(pair.leftH),
			"b":      strconv.Itoa(pair.rightH),
			"left":   pair.leftStr,
			"right":  pair.rightStr,
			"op":     op,
			"answer": ans,
		}
		q := fmt.Sprintf("Compare %s and %s. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)", pair.leftStr, pair.rightStr)
		return w12P(kp, q, ans, expl, f)
	}
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(2, 9)*10, w12R(1, 8)*10
	case 2:
		a, b = w12R(11, 99), w12R(1, 10)
	default:
		a, b = w12R(50, 99), w12R(5, 49)
	}
	if a < b {
		a, b = b, a
	}
	if a == b {
		a++
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("How much larger is %d hundredths than %d hundredths? Enter the difference in hundredths. (enter a number)", a, b),
		strconv.Itoa(a-b), fmt.Sprintf("Subtract: %d - %d = %d hundredths.", a, b, a-b), f)
}

func w12DecAdd(kp int) generator.Problem {
	var a, b int
	switch kp {
	case 1:
		a, b = w12R(1, 9)*10, w12R(1, 9)*10
	case 2:
		a, b = w12R(11, 99), w12R(11, 99)
	default:
		a, b = w12R(100, 999), w12R(100, 999)
	}
	f := map[string]string{}
	w12I(f, "a", a)
	w12I(f, "b", b)
	return w12P(kp, fmt.Sprintf("What is %d hundredths plus %d hundredths? Enter the sum in hundredths. (enter a number)", a, b),
		strconv.Itoa(a+b), fmt.Sprintf("%d + %d = %d hundredths.", a, b, a+b), f)
}

func w12MoneyTotal(kp int) generator.Problem {
	var p1, p2, p3 int
	switch kp {
	case 1:
		p1, p2, p3 = w12R(5, 99), w12R(5, 99), w12R(5, 99)
	case 2:
		p1, p2, p3 = w12R(100, 999), w12R(100, 999), w12R(100, 999)
	default:
		p1, p2, p3 = w12R(1000, 9999), w12R(1000, 9999), w12R(1000, 9999)
	}
	f := map[string]string{}
	w12I(f, "p1", p1)
	w12I(f, "p2", p2)
	w12I(f, "p3", p3)
	total := p1 + p2 + p3
	return w12P(kp, fmt.Sprintf("Three items cost %d, %d and %d cents. What is the total in cents? (enter a number)", p1, p2, p3),
		strconv.Itoa(total), fmt.Sprintf("%d + %d + %d = %d cents.", p1, p2, p3, total), f)
}

func w12MoneyDiscount(kp int) generator.Problem {
	var price int
	switch kp {
	case 1:
		price = w12R(1, 20) * 100
	case 2:
		price = w12R(10, 100) * 100
	default:
		price = w12R(50, 500) * 100
	}
	percents := []int{10, 20, 25, 50}
	percent := percents[rand.Intn(len(percents))]
	discount := price * percent / 100
	f := map[string]string{}
	w12I(f, "price", price)
	w12I(f, "percent", percent)
	return w12P(kp, fmt.Sprintf("An item costs %d cents and is discounted by %d percent. What is the discount in cents? (enter a number)", price, percent),
		strconv.Itoa(discount), fmt.Sprintf("%d percent of %d cents is %d x %d / 100 = %d cents.", percent, price, price, percent, discount), f)
}

func w12MoneyUnitPrice(kp int) generator.Problem {
	var n, unit int
	switch kp {
	case 1:
		n, unit = w12R(2, 6), w12R(50, 300)
	case 2:
		n, unit = w12R(3, 12), w12R(100, 800)
	default:
		n, unit = w12R(5, 20), w12R(200, 2500)
	}
	total := n * unit
	f := map[string]string{}
	w12I(f, "total", total)
	w12I(f, "items", n)
	return w12P(kp, fmt.Sprintf("%d items cost %d cents in total. What is the unit price in cents? (enter a number)", n, total),
		strconv.Itoa(unit), fmt.Sprintf("Divide the total by the count: %d / %d = %d cents.", total, n, unit), f)
}

func w12TimeConvert(kp int) generator.Problem {
	var h, m int
	switch kp {
	case 1:
		h, m = w12R(1, 5), w12R(0, 59)
	case 2:
		h, m = w12R(6, 12), w12R(0, 59)
	default:
		h, m = w12R(13, 48), w12R(0, 59)
	}
	f := map[string]string{}
	w12I(f, "hours", h)
	w12I(f, "minutes", m)
	total := h*60 + m
	return w12P(kp, fmt.Sprintf("How many minutes are in %d hours and %d minutes? (enter a number)", h, m),
		strconv.Itoa(total), fmt.Sprintf("%d hours is %d minutes, and adding %d gives %d minutes.", h, h*60, m, total), f)
}

func w12TimeDuration(kp int) generator.Problem {
	var start, end int
	switch kp {
	case 1:
		start = w12R(0, 300)
		end = start + w12R(20, 180)
	case 2:
		start = w12R(300, 900)
		end = start + w12R(30, 240)
	default:
		dur := w12R(45, 300)
		start = w12R(600, 1439-dur)
		end = start + dur
	}
	f := map[string]string{}
	w12I(f, "start", start)
	w12I(f, "end", end)
	return w12P(kp, fmt.Sprintf("An activity starts at minute %d of the day and ends at minute %d. How many minutes does it last? (enter a number)", start, end),
		strconv.Itoa(end-start), fmt.Sprintf("Subtract the start from the end: %d - %d = %d minutes.", end, start, end-start), f)
}

func w12TimePace(kp int) generator.Problem {
	var distance, pace int
	switch kp {
	case 1:
		distance, pace = w12R(2, 6), w12R(5, 15)
	case 2:
		distance, pace = w12R(5, 15), w12R(4, 12)
	default:
		distance, pace = w12R(10, 42), w12R(3, 10)
	}
	minutes := distance * pace
	f := map[string]string{}
	w12I(f, "minutes", minutes)
	w12I(f, "distance", distance)
	return w12P(kp, fmt.Sprintf("A runner covers %d kilometres in %d minutes. What is the pace in minutes per kilometre? (enter a number)", distance, minutes),
		strconv.Itoa(pace), fmt.Sprintf("Divide the time by the distance: %d / %d = %d minutes per kilometre.", minutes, distance, pace), f)
}

func w12DivisorCount(kp int) generator.Problem {
	var n int
	switch kp {
	case 1:
		n = w12R(12, 60)
	case 2:
		n = w12R(61, 200)
	default:
		n = w12R(201, 1000)
	}
	divisors := w12Divisors(n)
	f := map[string]string{}
	w12I(f, "n", n)
	return w12P(kp, fmt.Sprintf("How many positive divisors does %d have? (enter a number)", n),
		strconv.Itoa(len(divisors)), fmt.Sprintf("The divisors of %d are %s, so there are %d.", n, w12JoinDivisors(divisors), len(divisors)), f)
}

// w12Divisors lists the positive divisors of n in ascending order. Report 492
// asked for the list itself: the pairing rule alone left a wrong answer with
// nothing concrete to check.
func w12Divisors(n int) []int {
	var low, high []int
	for i := 1; i*i <= n; i++ {
		if n%i == 0 {
			low = append(low, i)
			if i*i != n {
				high = append(high, n/i)
			}
		}
	}
	for i := len(high) - 1; i >= 0; i-- {
		low = append(low, high[i])
	}
	return low
}

// w12JoinDivisors follows the house list style: commas between items, "and"
// before the last, no Oxford comma.
func w12JoinDivisors(divisors []int) string {
	parts := make([]string, len(divisors))
	for i, d := range divisors {
		parts[i] = strconv.Itoa(d)
	}
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}
