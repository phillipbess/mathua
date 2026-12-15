package arithmetic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// grade4WordComparison serves Grade 4 (4.OA.1-2) multiplicative comparisons
// contrasted against additive comparisons behind ctx.Grade4.
// KP 1: find larger amount (55% "times as many" vs 45% "more than" contrast).
// KP 2: find multiplier (35%), find smaller amount (30%) vs "How many more?"
//
//	additive contrast on cleanly divisible pairs (35%) so big/small fails.
//
// KP 3: 2-digit x 1-digit & 3-digit / 1-digit comparisons (50%) and
//
//	two-step "altogether" comparisons (50%).
//
// KP 0: mixed review/quiz across KP 1, 2 and 3.
func grade4WordComparison(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	isExcluded := func(a, b int) bool {
		// Worked examples and Think First pairs: (6,4), (5,3), (35,5), (48,6), (45,5), (14,3), (12,3).
		switch {
		case (a == 6 && b == 4) || (a == 4 && b == 6):
			return true
		case (a == 5 && b == 3) || (a == 3 && b == 5):
			return true
		case (a == 35 && b == 5) || (a == 48 && b == 6) || (a == 45 && b == 5):
			return true
		case (a == 14 && b == 3) || (a == 12 && b == 3) || (a == 24 && b == 6):
			return true
		}
		return false
	}

	switch mode {
	case 1:
		type compStory struct {
			nameA, nameB, unit, verb, morePhrase, timesPhrase string
		}
		stories := []compStory{
			{"Pier A", "Pier B", "lanterns", "has", "more lanterns than", "times as many lanterns as"},
			{"Crate A", "Crate B", "compasses", "holds", "more compasses than", "times as many compasses as"},
			{"Trail A", "Trail B", "miles", "is", "miles longer than", "times as long as"},
			{"Shelf A", "Shelf B", "books", "holds", "more books than", "times as many books as"},
			{"Basket A", "Basket B", "shells", "holds", "more shells than", "times as many shells as"},
		}
		st := stories[rand.Intn(len(stories))]
		var base, k int
		for {
			base = w12R(3, 12)
			k = w12R(3, 9)
			if base != k && !isExcluded(base, k) {
				break
			}
		}
		// 55% multiplicative ("times as many"), 45% additive ("more than").
		isMult := rand.Intn(20) < 11
		reverseOrder := rand.Intn(2) == 0
		var q, expl, kind string
		var ans int
		if isMult {
			kind = "mult_larger"
			ans = base * k
			if st.verb == "is" {
				if reverseOrder {
					q = fmt.Sprintf("%s is %d %s %s. %s is %d %s long. How long is %s in %s? (enter a number)",
						st.nameB, k, st.timesPhrase, st.nameA, st.nameA, base, st.unit, st.nameB, st.unit)
				} else {
					q = fmt.Sprintf("%s is %d %s long. %s is %d %s %s. How long is %s in %s? (enter a number)",
						st.nameA, base, st.unit, st.nameB, k, st.timesPhrase, st.nameA, st.nameB, st.unit)
				}
			} else {
				if reverseOrder {
					q = fmt.Sprintf("%s %s %d %s %s. %s %s %d %s. How many %s does %s have? (enter a number)",
						st.nameB, st.verb, k, st.timesPhrase, st.nameA, st.nameA, st.verb, base, st.unit, st.unit, st.nameB)
				} else {
					q = fmt.Sprintf("%s %s %d %s. %s %s %d %s %s. How many %s does %s have? (enter a number)",
						st.nameA, st.verb, base, st.unit, st.nameB, st.verb, k, st.timesPhrase, st.nameA, st.unit, st.nameB)
				}
			}
			expl = fmt.Sprintf("'%d times as many/long' means %d equal bars of %d: %d x %d = %d.", k, k, base, k, base, ans)
		} else {
			kind = "add_larger"
			ans = base + k
			if st.verb == "is" {
				if reverseOrder {
					q = fmt.Sprintf("%s is %d %s %s. %s is %d %s long. How long is %s in %s? (enter a number)",
						st.nameB, k, st.morePhrase, st.nameA, st.nameA, base, st.unit, st.nameB, st.unit)
				} else {
					q = fmt.Sprintf("%s is %d %s long. %s is %d %s %s. How long is %s in %s? (enter a number)",
						st.nameA, base, st.unit, st.nameB, k, st.morePhrase, st.nameA, st.nameB, st.unit)
				}
			} else {
				if reverseOrder {
					q = fmt.Sprintf("%s %s %d %s %s. %s %s %d %s. How many %s does %s have? (enter a number)",
						st.nameB, st.verb, k, st.morePhrase, st.nameA, st.nameA, st.verb, base, st.unit, st.unit, st.nameB)
				} else {
					q = fmt.Sprintf("%s %s %d %s. %s %s %d %s %s. How many %s does %s have? (enter a number)",
						st.nameA, st.verb, base, st.unit, st.nameB, st.verb, k, st.morePhrase, st.nameA, st.unit, st.nameB)
				}
			}
			expl = fmt.Sprintf("'%d more/longer' adds %d to %d rather than making equal groups: %d + %d = %d.", k, k, base, base, k, ans)
		}
		f := map[string]string{
			"kind":   kind,
			"base":   strconv.Itoa(base),
			"k":      strconv.Itoa(k),
			"answer": strconv.Itoa(ans),
		}
		return w12P(mode, q, strconv.Itoa(ans), expl, f)

	case 2:
		var smaller, k, larger int
		for {
			smaller = w12R(3, 12)
			k = w12R(3, 9)
			larger = smaller * k
			if smaller != k && !isExcluded(larger, smaller) && !isExcluded(larger, k) {
				break
			}
		}
		// 35% find multiplier, 30% find smaller, 35% additive "How many more?" contrast on divisible pair!
		roll := rand.Intn(20)
		var q, expl, kind string
		var ans int
		switch {
		case roll < 7:
			kind = "find_mult"
			ans = k
			items := []string{"shells", "blocks", "stickers", "marbles", "beads"}
			item := items[rand.Intn(len(items))]
			q = fmt.Sprintf("Jar A holds %d %s and Jar B holds %d %s. How many times as many %s does Jar A hold as Jar B? (enter a number)",
				larger, item, smaller, item, item)
			expl = fmt.Sprintf("Split %d into equal groups of %d: %d / %d = %d, so Jar A holds %d times as many %s as Jar B.",
				larger, smaller, larger, smaller, ans, ans, item)
		case roll < 13:
			kind = "find_smaller"
			ans = smaller
			type lenStory struct{ big, small, unit string }
			lens := []lenStory{
				{"blue ribbon", "red ribbon", "inches"},
				{"wooden pier", "footbridge", "feet"},
				{"bridge rope", "dock rope", "meters"},
				{"stone wall", "garden bench", "feet"},
			}
			ls := lens[rand.Intn(len(lens))]
			q = fmt.Sprintf("A %s is %d %s long. That is %d times as long as a %s. How long is the %s in %s? (enter a number)",
				ls.big, larger, ls.unit, k, ls.small, ls.small, ls.unit)
			expl = fmt.Sprintf("%d equals %d equal bars of the %s. Divide into %d equal parts: %d / %d = %d %s.",
				larger, k, ls.small, k, larger, k, ans, ls.unit)
		default:
			kind = "add_diff"
			ans = larger - smaller
			items := []string{"shells", "blocks", "coins", "marbles", "cards"}
			item := items[rand.Intn(len(items))]
			q = fmt.Sprintf("Box A holds %d %s and Box B holds %d %s. How many more %s does Box A hold than Box B? (enter a number)",
				larger, item, smaller, item, item)
			expl = fmt.Sprintf("'How many more' asks for the difference, not equal groups. Subtract: %d - %d = %d %s.",
				larger, smaller, ans, item)
		}
		f := map[string]string{
			"kind":    kind,
			"larger":  strconv.Itoa(larger),
			"smaller": strconv.Itoa(smaller),
			"k":       strconv.Itoa(k),
			"answer":  strconv.Itoa(ans),
		}
		return w12P(mode, q, strconv.Itoa(ans), expl, f)

	default:
		// KP 3: 50% larger-number multiplicative comparison (2-digit x 1-digit OR 3-digit / 1-digit exact),
		// 50% two-step total-of-both ("altogether" = base * (k + 1)).
		roll := rand.Intn(4)
		var q, expl, kind string
		var ans, base, k, larger int
		switch roll {
		case 0:
			// 2-digit x 1-digit find larger
			kind = "large_mult"
			for {
				base = w12R(13, 46)
				k = w12R(3, 8)
				if !isExcluded(base, k) {
					break
				}
			}
			ans = base * k
			larger = ans
			q = fmt.Sprintf("The east dock stores %d crates. The west dock stores %d times as many crates as the east dock. How many crates does the west dock store? (enter a number)",
				base, k)
			expl = fmt.Sprintf("Make %d equal groups of %d: %d x %d = %d crates.", k, base, k, base, ans)
		case 1:
			// 3-digit / 1-digit exact find smaller
			kind = "large_div"
			for {
				base = w12R(14, 38)
				k = w12R(3, 8)
				larger = base * k
				if larger >= 102 && !isExcluded(base, k) {
					break
				}
			}
			ans = base
			q = fmt.Sprintf("A cargo ship weighs %d tons. That is %d times as heavy as a harbor tugboat. How many tons does the harbor tugboat weigh? (enter a number)",
				larger, k)
			expl = fmt.Sprintf("Split %d tons into %d equal groups: %d / %d = %d tons.", larger, k, larger, k, ans)
		default:
			// Two-step total-of-both ("altogether")
			kind = "total_both"
			for {
				base = w12R(6, 26)
				k = w12R(2, 6)
				if !isExcluded(base, k) {
					break
				}
			}
			larger = base * k
			ans = base + larger
			items := []string{"shells", "compasses", "maps", "beads", "lanterns"}
			item := items[rand.Intn(len(items))]
			q = fmt.Sprintf("Team A collected %d %s. Team B collected %d times as many %s as Team A. How many %s did the two teams collect altogether? (enter a number)",
				base, item, k, item, item)
			expl = fmt.Sprintf("First find Team B: %d x %d = %d %s. Then add both teams together: %d + %d = %d %s (that is %d equal bars of %d).",
				k, base, larger, item, base, larger, ans, item, k+1, base)
		}
		f := map[string]string{
			"kind":   kind,
			"base":   strconv.Itoa(base),
			"k":      strconv.Itoa(k),
			"larger": strconv.Itoa(larger),
			"answer": strconv.Itoa(ans),
		}
		return w12P(mode, q, strconv.Itoa(ans), expl, f)
	}
}

// grade4MultiStepWord serves Grade 4 (4.OA.3) multi-step whole-number word
// problems across all four operations, remainder interpretation and budget/rope
// unknowns with reasonableness checks behind ctx.Grade4.
func grade4MultiStepWord(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	switch mode {
	case 1:
		// 4 genuinely distinct two-step forms (~25% each), all 1-digit x 1- or 2-digit.
		roll := rand.Intn(4)
		switch roll {
		case 0:
			// a * b - c
			var a, b, c int
			for {
				a = w12R(3, 8)
				b = w12R(7, 18)
				c = w12R(5, a*b-6)
				if !(a == 4 && b == 12 && c == 9) && !(a == 5 && b == 14 && c == 12) {
					break
				}
			}
			step1 := a * b
			ans := step1 - c
			q := fmt.Sprintf("A ferry packs %d crates with %d life vests in each crate, then hands out %d life vests. How many life vests remain? (enter a number)", a, b, c)
			expl := fmt.Sprintf("Step 1: %d x %d = %d life vests packed. Step 2: %d - %d = %d life vests remain. Reasonableness check: %d is smaller than %d.",
				a, b, step1, step1, c, ans, ans, step1)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "mul_sub", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "step1": strconv.Itoa(step1), "answer": strconv.Itoa(ans)},
			}
		case 1:
			// a * b + c
			a := w12R(3, 8)
			b := w12R(7, 18)
			c := w12R(6, 29)
			step1 := a * b
			ans := step1 + c
			q := fmt.Sprintf("A workshop builds %d trays of %d brass gears each and already has %d loose gears in a bin. How many gears are there in all? (enter a number)", a, b, c)
			expl := fmt.Sprintf("Step 1: %d x %d = %d gears on trays. Step 2: %d + %d = %d gears in all. Reasonableness check: %d is larger than %d.",
				a, b, step1, step1, c, ans, ans, step1)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "mul_add", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "step1": strconv.Itoa(step1), "answer": strconv.Itoa(ans)},
			}
		case 2:
			// (a + b) * c with varied mention order
			var a, b, c int
			for {
				a = w12R(4, 14)
				b = w12R(4, 14)
				c = w12R(3, 8)
				if a != b && a+b <= 26 && !((a == 6 && b == 5) || (a == 5 && b == 6)) {
					break
				}
			}
			step1 := a + b
			ans := step1 * c
			var q string
			if rand.Intn(2) == 0 {
				q = fmt.Sprintf("Each lantern kit uses %d top panes and %d side panes. How many glass panes are needed for %d kits? (enter a number)", a, b, c)
			} else {
				q = fmt.Sprintf("A builder assembles %d lantern kits. Each kit uses %d top panes and %d side panes. How many glass panes are needed in all? (enter a number)", c, a, b)
			}
			expl := fmt.Sprintf("Step 1: %d + %d = %d panes per kit. Step 2: %d x %d = %d panes in all. Reasonableness check: %d kits of %d must be more than %d x %d.",
				a, b, step1, step1, c, ans, c, step1, c, a)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "add_mul", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "step1": strconv.Itoa(step1), "answer": strconv.Itoa(ans)},
			}
		default:
			// a * b + c * d (clean times-table factors)
			var a, b, c, d int
			for {
				a, b = w12R(3, 9), w12R(3, 9)
				c, d = w12R(3, 9), w12R(3, 9)
				if a != c && b != d {
					break
				}
			}
			p1, p2 := a*b, c*d
			ans := p1 + p2
			q := fmt.Sprintf("A harbor store sells %d packs of %d rope coils and %d boxes of %d rope coils. How many rope coils were sold in all? (enter a number)", a, b, c, d)
			expl := fmt.Sprintf("Step 1: %d x %d = %d coils from packs. Step 2: %d x %d = %d coils from boxes. Step 3: %d + %d = %d coils in all.",
				a, b, p1, c, d, p2, p1, p2, ans)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "two_mul_add", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "answer": strconv.Itoa(ans)},
			}
		}

	case 2:
		// 3 distinct two-step division forms (~33% each), ALL dividends <= 99 (honest to arith.div.interpret_remainder).
		roll := rand.Intn(3)
		switch roll {
		case 0:
			// (a + b) / c crates needed (65% remainder > 0 -> q+1, 35% exact fit -> q)
			var a, b, c, total, qVal, rem int
			exactFit := rand.Intn(20) < 7
			for {
				c = w12R(4, 9)
				qVal = w12R(4, 10)
				if exactFit {
					rem = 0
				} else {
					rem = w12R(1, c-1)
				}
				total = c*qVal + rem
				if total < 24 || total > 95 {
					continue
				}
				a = w12R(8, total-8)
				b = total - a
				if a != b &&
					!((a == 29 && b == 18 && c == 6) || (a == 18 && b == 29 && c == 6)) &&
					!((a == 23 && b == 19 && c == 8) || (a == 19 && b == 23 && c == 8)) {
					break
				}
			}
			ans := qVal
			if rem > 0 {
				ans = qVal + 1
			}
			q := fmt.Sprintf("Two boats bring %d fish and %d fish. Crew members pack %d fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)", a, b, c)
			var expl string
			if rem > 0 {
				expl = fmt.Sprintf("Step 1: %d + %d = %d fish. Step 2: %d / %d = %d R %d. %d full crates hold %d fish, leaving %d unpacked, so 1 more crate is needed: %d crates.",
					a, b, total, total, c, qVal, rem, qVal, qVal*c, rem, ans)
			} else {
				expl = fmt.Sprintf("Step 1: %d + %d = %d fish. Step 2: %d / %d = %d evenly with 0 left over, so no extra crate is needed: %d crates.",
					a, b, total, total, c, qVal, ans)
			}
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "add_div_crates", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "total": strconv.Itoa(total), "q": strconv.Itoa(qVal), "r": strconv.Itoa(rem), "answer": strconv.Itoa(ans)},
			}
		case 1:
			// (T - U) / G exact, T <= 99
			var g, qVal, rem, u, total int
			for {
				g = w12R(3, 9)
				qVal = w12R(4, 11)
				rem = g * qVal
				if rem > 84 {
					continue
				}
				u = w12R(6, 99-rem)
				total = rem + u
				if total <= 99 {
					break
				}
			}
			q := fmt.Sprintf("A bakery makes %d rolls, sets aside %d rolls for display and packs the rest equally into %d baskets. How many rolls go in each basket? (enter a number)", total, u, g)
			expl := fmt.Sprintf("Step 1: %d - %d = %d rolls to pack. Step 2: %d / %d = %d rolls per basket. Reasonableness check: %d x %d + %d = %d.",
				total, u, rem, rem, g, qVal, qVal, g, u, total)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(qVal), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "sub_div_exact", "total": strconv.Itoa(total), "u": strconv.Itoa(u), "g": strconv.Itoa(g), "step1": strconv.Itoa(rem), "answer": strconv.Itoa(qVal)},
			}
		default:
			// (a * b) / c exact, a*b <= 96, c != a && c != b && c >= 3
			var a, b, c, total, ans int
			for {
				a = w12R(3, 9)
				b = w12R(4, 12)
				total = a * b
				if total > 96 {
					continue
				}
				c = w12R(3, 9)
				if c == a || c == b || total%c != 0 {
					continue
				}
				ans = total / c
				if ans >= 3 {
					break
				}
			}
			q := fmt.Sprintf("A school buys %d boxes with %d markers in each box and shares all the markers equally among %d tables. How many markers does each table get? (enter a number)", a, b, c)
			expl := fmt.Sprintf("Step 1: %d x %d = %d markers in all. Step 2: %d / %d = %d markers per table. Reasonableness check: %d x %d = %d.",
				a, b, total, total, c, ans, ans, c, total)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "mul_div_exact", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "step1": strconv.Itoa(total), "answer": strconv.Itoa(ans)},
			}
		}

	default:
		// KP 3: 50% budget remaining B - (a*p + c*q), 50% cut-then-split (T - a*b) / c (exact, dividend <= 96).
		if rand.Intn(2) == 0 {
			var a, p, c, qPrice, spent, estSpent, budget, ans int
			for {
				a = w12R(2, 6)
				c = w12R(2, 6)
				if a == c {
					continue
				}
				p = w12R(12, 29)
				qPrice = w12R(11, 26)
				if p == qPrice {
					continue
				}
				spent = a*p + c*qPrice
				estSpent = a*((p+5)/10*10) + c*((qPrice+5)/10*10)
				// Pick a clean round budget (multiple of 50 or 100) cleanly above both exact and rounded spending.
				floorVal := spent
				if estSpent > floorVal {
					floorVal = estSpent
				}
				budget = ((floorVal / 50) + 1) * 50
				if budget-spent < 12 || budget-estSpent < 10 {
					budget += 50
				}
				if budget > 400 {
					continue
				}
				if budget == 200 && a == 3 && p == 28 && c == 4 && qPrice == 15 {
					continue
				}
				if budget == 150 && a == 4 && p == 18 && c == 2 && qPrice == 12 {
					continue
				}
				ans = budget - spent
				break
			}
			q := fmt.Sprintf("A club budget has \\$%d. The club buys %d helmets at \\$%d each and %d vests at \\$%d each. How many dollars are left in the budget? (enter a number)",
				budget, a, p, c, qPrice)
			expl := fmt.Sprintf("Step 1: %d x \\$%d = \\$%d for helmets. Step 2: %d x \\$%d = \\$%d for vests, so \\$%d + \\$%d = \\$%d spent. Step 3: \\$%d - \\$%d = \\$%d left. Reasonableness check: spending is close to \\$%d, so about \\$%d should remain.",
				a, p, a*p, c, qPrice, c*qPrice, a*p, c*qPrice, spent, budget, spent, ans, estSpent, budget-estSpent)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "budget_left", "budget": strconv.Itoa(budget), "a": strconv.Itoa(a), "p": strconv.Itoa(p), "c": strconv.Itoa(c), "q": strconv.Itoa(qPrice), "spent": strconv.Itoa(spent), "answer": strconv.Itoa(ans)},
			}
		}
		var a, b, c, qVal, rem, total int
		for {
			a = w12R(3, 7)
			b = w12R(4, 9)
			c = w12R(3, 8)
			if c == a || c == b {
				continue
			}
			qVal = w12R(4, 11)
			rem = c * qVal
			if rem > 96 {
				continue
			}
			total = a*b + rem
			if total <= 150 {
				break
			}
		}
		q := fmt.Sprintf("A trail crew has %d meters of rope. The crew cuts %d pieces that are each %d meters long and uses the remaining rope to make %d equal jump lines. How many meters long is each jump line? (enter a number)",
			total, a, b, c)
		expl := fmt.Sprintf("Step 1: %d x %d = %d meters cut. Step 2: %d - %d = %d meters left. Step 3: %d / %d = %d meters per jump line. Reasonableness check: %d + %d x %d = %d meters.",
			a, b, a*b, total, a*b, rem, rem, c, qVal, a*b, c, qVal, total)
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(qVal), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{"kind": "cut_split", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "rem": strconv.Itoa(rem), "answer": strconv.Itoa(qVal)},
		}
	}
}
