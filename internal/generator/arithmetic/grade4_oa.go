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
		// Worked examples, Think First pairs and their reverse fact families:
		// {24,4,6}, {15,3,5}, {35,5,7}, {48,6,8}, {45,5,9}, {42,3,14}, {36,3,12}, {60,6,10}, {84,6,14}, {56,4,14}.
		x, y := a, b
		if x > y {
			x, y = y, x
		}
		switch {
		case (x == 4 && y == 6) || (x == 4 && y == 24) || (x == 6 && y == 24):
			return true
		case (x == 3 && y == 5) || (x == 3 && y == 15) || (x == 5 && y == 15):
			return true
		case (x == 5 && y == 7) || (x == 5 && y == 35) || (x == 7 && y == 35):
			return true
		case (x == 6 && y == 8) || (x == 6 && y == 48) || (x == 8 && y == 48):
			return true
		case (x == 5 && y == 9) || (x == 5 && y == 45) || (x == 9 && y == 45):
			return true
		case (x == 3 && y == 14) || (x == 3 && y == 42) || (x == 14 && y == 42):
			return true
		case (x == 3 && y == 12) || (x == 3 && y == 36) || (x == 12 && y == 36):
			return true
		case (x == 6 && y == 10) || (x == 6 && y == 60) || (x == 10 && y == 60):
			return true
		case (x == 6 && y == 14) || (x == 6 && y == 84) || (x == 14 && y == 84):
			return true
		case (x == 4 && y == 14) || (x == 4 && y == 56) || (x == 14 && y == 56):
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
		// Shared container AND length story pools across find_mult, find_smaller
		// and add_diff (including 3-sentence "That is ..." additive contrasts) so
		// no noun, unit or sentence count predicts divide vs. subtract.
		containers := []string{"Jar", "Box", "Crate", "Shelf"}
		items := []string{"shells", "blocks", "stickers", "marbles", "beads"}
		cont := containers[rand.Intn(len(containers))]
		item := items[rand.Intn(len(items))]
		type lenStory struct{ big, small, unit string }
		lens := []lenStory{
			{"blue ribbon", "red ribbon", "inches"},
			{"wooden pier", "footbridge", "feet"},
			{"bridge rope", "dock rope", "meters"},
			{"stone wall", "garden bench", "feet"},
		}
		ls := lens[rand.Intn(len(lens))]
		useLength := rand.Intn(3) == 0
		// 35% find multiplier, 30% find smaller, 35% additive contrast on divisible pair.
		roll := rand.Intn(20)
		var q, expl, kind string
		var askSmaller bool
		var ans int
		switch {
		case roll < 7:
			kind = "find_mult"
			ans = k
			if useLength {
				q = fmt.Sprintf("A %s is %d %s long and a %s is %d %s long. How many times as long is the %s as the %s? (enter a number)",
					ls.big, larger, ls.unit, ls.small, smaller, ls.unit, ls.big, ls.small)
				expl = fmt.Sprintf("Split %d into equal groups of %d: %d / %d = %d, so the %s is %d times as long as the %s.",
					larger, smaller, larger, smaller, ans, ls.big, ans, ls.small)
			} else {
				q = fmt.Sprintf("%s A holds %d %s and %s B holds %d %s. How many times as many %s does %s A hold as %s B? (enter a number)",
					cont, larger, item, cont, smaller, item, item, cont, cont)
				expl = fmt.Sprintf("Split %d into equal groups of %d: %d / %d = %d, so %s A holds %d times as many %s as %s B.",
					larger, smaller, larger, smaller, ans, cont, ans, item, cont)
			}
		case roll < 13:
			kind = "find_smaller"
			ans = smaller
			if useLength {
				q = fmt.Sprintf("A %s is %d %s long. That is %d times as long as a %s. How long is the %s in %s? (enter a number)",
					ls.big, larger, ls.unit, k, ls.small, ls.small, ls.unit)
				expl = fmt.Sprintf("%d equals %d equal bars of the %s. Divide into %d equal parts: %d / %d = %d %s.",
					larger, k, ls.small, k, larger, k, ans, ls.unit)
			} else {
				q = fmt.Sprintf("%s A holds %d %s. That is %d times as many %s as %s B holds. How many %s does %s B hold? (enter a number)",
					cont, larger, item, k, item, cont, item, cont)
				expl = fmt.Sprintf("%d equals %d equal bars of %s B. Divide into %d equal parts: %d / %d = %d %s.",
					larger, k, cont, k, larger, k, ans, item)
			}
		default:
			kind = "add_diff"
			if rand.Intn(2) == 0 {
				// 3-sentence "That is ..." additive contrast matching find_smaller's exact sentence pattern.
				askSmaller = true
				ans = larger - k
				if useLength {
					q = fmt.Sprintf("A %s is %d %s long. That is %d %s longer than a %s. How long is the %s in %s? (enter a number)",
						ls.big, larger, ls.unit, k, ls.unit, ls.small, ls.small, ls.unit)
					expl = fmt.Sprintf("'%d %s longer' means a difference of %d, not equal groups. Subtract: %d - %d = %d %s.",
						k, ls.unit, k, larger, k, ans, ls.unit)
				} else {
					q = fmt.Sprintf("%s A holds %d %s. That is %d more %s than %s B holds. How many %s does %s B hold? (enter a number)",
						cont, larger, item, k, item, cont, item, cont)
					expl = fmt.Sprintf("'%d more' means a difference of %d, not equal groups. Subtract: %d - %d = %d %s.",
						k, k, larger, k, ans, item)
				}
			} else {
				ans = larger - smaller
				if useLength {
					q = fmt.Sprintf("A %s is %d %s long and a %s is %d %s long. How many %s longer than the %s is the %s? (enter a number)",
						ls.big, larger, ls.unit, ls.small, smaller, ls.unit, ls.unit, ls.small, ls.big)
					expl = fmt.Sprintf("'How many %s longer' asks for the difference, not equal groups. Subtract: %d - %d = %d %s.",
						ls.unit, larger, smaller, ans, ls.unit)
				} else {
					q = fmt.Sprintf("%s A holds %d %s and %s B holds %d %s. How many more %s does %s A hold than %s B? (enter a number)",
						cont, larger, item, cont, smaller, item, item, cont, cont)
					expl = fmt.Sprintf("'How many more' asks for the difference, not equal groups. Subtract: %d - %d = %d %s.",
						larger, smaller, ans, item)
				}
			}
		}
		f := map[string]string{
			"kind":    kind,
			"larger":  strconv.Itoa(larger),
			"smaller": strconv.Itoa(smaller),
			"k":       strconv.Itoa(k),
			"answer":  strconv.Itoa(ans),
		}
		if askSmaller {
			f["unknown"] = "smaller"
		}
		return w12P(mode, q, strconv.Itoa(ans), expl, f)

	default:
		// KP 3: 50% larger-number multiplicative comparison (25% 2-digit x 1-digit, 25% 2-digit / 1-digit exact),
		// 50% two-step total-of-both ("altogether" = n1 + n1 * k).
		// Sample (n1, k) from ONE shared 2-digit divisible pool BEFORE branching on roll so
		// neither magnitude, digit count, divisibility nor scenery predicts the operation,
		// while staying 100% honest to the arith.mult.double and arith.div.partial_quotients prerequisites.
		type kp3Story struct{ nameA, nameB, plural, verbS, verb, item string }
		stories := []kp3Story{
			{"Team A", "Team B", "teams", "collects", "collect", "shells"},
			{"Dock A", "Dock B", "docks", "stores", "store", "crates"},
			{"Depot A", "Depot B", "depots", "packs", "pack", "lanterns"},
			{"Shelf A", "Shelf B", "shelves", "holds", "hold", "maps"},
		}
		st := stories[rand.Intn(len(stories))]
		var n1, k, qVal int
		for {
			k = w12R(3, 6)
			qVal = w12R(6, 24)
			n1 = qVal * k
			if n1 >= 24 && n1 <= 96 && !isExcluded(qVal, k) && !isExcluded(n1, k) {
				break
			}
		}
		roll := rand.Intn(4)
		var q, expl, kind string
		var ans, base, larger int
		switch roll {
		case 0:
			// 2-digit x 1-digit find larger
			kind = "large_mult"
			base = n1
			ans = base * k
			larger = ans
			q = fmt.Sprintf("%s %s %d %s. %s %s %d times as many %s as %s. How many %s does %s %s? (enter a number)",
				st.nameA, st.verbS, base, st.item, st.nameB, st.verbS, k, st.item, st.nameA, st.item, st.nameB, st.verb)
			expl = fmt.Sprintf("Make %d equal groups of %d: %d x %d = %d %s.", k, base, k, base, ans, st.item)
		case 1:
			// 2-digit / 1-digit exact find smaller
			kind = "large_div"
			base = qVal
			larger = n1
			ans = base
			q = fmt.Sprintf("%s %s %d %s. That is %d times as many %s as %s %s. How many %s does %s %s? (enter a number)",
				st.nameA, st.verbS, larger, st.item, k, st.item, st.nameB, st.verbS, st.item, st.nameB, st.verb)
			expl = fmt.Sprintf("Split %d %s into %d equal groups: %d / %d = %d %s.", larger, st.item, k, larger, k, ans, st.item)
		default:
			// Two-step total-of-both ("altogether")
			kind = "total_both"
			base = n1
			larger = base * k
			ans = base + larger
			q = fmt.Sprintf("%s %s %d %s. %s %s %d times as many %s as %s. How many %s do both %s %s altogether? (enter a number)",
				st.nameA, st.verbS, base, st.item, st.nameB, st.verbS, k, st.item, st.nameA, st.item, st.plural, st.verb)
			expl = fmt.Sprintf("First find %s: %d x %d = %d %s. Then add both %s together: %d + %d = %d %s (that is %d equal bars of %d).",
				st.nameB, k, base, larger, st.item, st.plural, base, larger, ans, st.item, k+1, base)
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
	if mode < 1 || mode > 4 {
		mode = 1 + rand.Intn(4)
	}
	if mode == 4 {
		return g4MultiStepLetterEquationKP4(4)
	}
	switch mode {
	case 1:
		// 4 genuinely distinct two-step forms (~25% each), all 1-digit x 1- or 2-digit.
		// Shared pack stories across mul_sub and mul_add so scenery never cues Step 2.
		type packStory struct {
			actor, container, item, subVerb, addVerb string
		}
		packStories := []packStory{
			{"A ferry", "crates", "life vests", "hands out", "receives"},
			{"A workshop", "trays", "brass gears", "uses", "receives"},
			{"A harbor depot", "boxes", "signal lamps", "ships out", "receives"},
		}
		roll := rand.Intn(4)
		switch roll {
		case 0:
			// a * b - c (exact same (a, b, c) distribution as mul_add)
			ps := packStories[rand.Intn(len(packStories))]
			var a, b, c int
			for {
				a = w12R(3, 8)
				b = w12R(7, 18)
				cMax := a*b - 6
				if cMax > 29 {
					cMax = 29
				}
				c = w12R(6, cMax)
				if !(a == 4 && b == 12 && c == 9) && !(a == 5 && b == 14 && c == 12) {
					break
				}
			}
			step1 := a * b
			ans := step1 - c
			q := fmt.Sprintf("%s packs %d %s with %d %s in each, then %s %d %s. How many %s remain? (enter a number)",
				ps.actor, a, ps.container, b, ps.item, ps.subVerb, c, ps.item, ps.item)
			expl := fmt.Sprintf("Step 1: %d x %d = %d %s packed. Step 2: %d - %d = %d %s remain. Check: %d + %d = %d.",
				a, b, step1, ps.item, step1, c, ans, ps.item, ans, c, step1)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "mul_sub", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "step1": strconv.Itoa(step1), "answer": strconv.Itoa(ans)},
			}
		case 1:
			// a * b + c (exact same stories and (a, b, c) distribution as mul_sub!)
			ps := packStories[rand.Intn(len(packStories))]
			a := w12R(3, 8)
			b := w12R(7, 18)
			cMax := a*b - 6
			if cMax > 29 {
				cMax = 29
			}
			c := w12R(6, cMax)
			step1 := a * b
			ans := step1 + c
			q := fmt.Sprintf("%s packs %d %s with %d %s in each, then %s %d more %s. How many %s are there in all? (enter a number)",
				ps.actor, a, ps.container, b, ps.item, ps.addVerb, c, ps.item, ps.item)
			expl := fmt.Sprintf("Step 1: %d x %d = %d %s packed. Step 2: %d + %d = %d %s in all. Check: %d - %d = %d.",
				a, b, step1, ps.item, step1, c, ans, ps.item, ans, c, step1)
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
		// KP 3: Number-count-invariant AND scenery-invariant 3-step plans across BOTH
		// club-budget and trail-rope stories:
		// - 5 numbers (A, B, C, D, E): 50% remaining A-(B*C+D*E) vs. 50% total spent/cut B*C+D*E
		//   on the exact same (A, B, C, D, E) distribution and identical first two sentences.
		// - 4 numbers (A, B, C, D): 50% subtract-then-divide (A-B*C)/D vs. 50% add-then-divide (A+B*C)/D
		//   with BOTH A and B*C divisible by D so even divisibility testing cannot tell the operation!
		// Budget estimates round the two subtotals half-up to the nearest $10 so |estLeft - ans| <= $10 always.
		roll := rand.Intn(4)
		switch roll {
		case 0:
			// 5-number club budget: identical setup -> 50% budget_left vs. 50% budget_spent
			var a, p, c, qPrice, sub1, sub2, spent, est1, est2, estSpent, budget, left int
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
				sub1 = a * p
				sub2 = c * qPrice
				spent = sub1 + sub2
				est1 = ((sub1 + 5) / 10) * 10
				est2 = ((sub2 + 5) / 10) * 10
				estSpent = est1 + est2
				floorVal := spent
				if estSpent > floorVal {
					floorVal = estSpent
				}
				budget = ((floorVal / 50) + 1) * 50
				if budget-spent < 12 || budget-estSpent < 10 {
					budget += 50
				}
				if budget > 400 || 2*spent == budget {
					continue
				}
				if budget == 200 && a == 3 && p == 28 && c == 4 && qPrice == 15 {
					continue
				}
				if budget == 150 && a == 4 && p == 18 && c == 2 && qPrice == 12 {
					continue
				}
				left = budget - spent
				break
			}
			if rand.Intn(2) == 0 {
				q := fmt.Sprintf("A club budget has \\$%d. The club buys %d helmets at \\$%d each and %d vests at \\$%d each. How many dollars are left in the budget? (enter a number)",
					budget, a, p, c, qPrice)
				expl := fmt.Sprintf("Step 1: %d x \\$%d = \\$%d for helmets. Step 2: %d x \\$%d = \\$%d for vests, so \\$%d + \\$%d = \\$%d spent. Step 3: \\$%d - \\$%d = \\$%d left. Reasonableness check: \\$%d is about \\$%d and \\$%d is about \\$%d, leaving about \\$%d. Check: \\$%d + \\$%d = \\$%d.",
					a, p, sub1, c, qPrice, sub2, sub1, sub2, spent, budget, spent, left, sub1, est1, sub2, est2, budget-estSpent, spent, left, budget)
				return generator.Problem{
					Question: q, Answer: strconv.Itoa(left), Explanation: expl, KPOrdinal: mode,
					Facts: map[string]string{"kind": "budget_left", "budget": strconv.Itoa(budget), "a": strconv.Itoa(a), "p": strconv.Itoa(p), "c": strconv.Itoa(c), "q": strconv.Itoa(qPrice), "spent": strconv.Itoa(spent), "est_left": strconv.Itoa(budget - estSpent), "answer": strconv.Itoa(left)},
				}
			}
			q := fmt.Sprintf("A club budget has \\$%d. The club buys %d helmets at \\$%d each and %d vests at \\$%d each. How many dollars does the club spend altogether? (enter a number)",
				budget, a, p, c, qPrice)
			expl := fmt.Sprintf("Step 1: %d x \\$%d = \\$%d for helmets. Step 2: %d x \\$%d = \\$%d for vests. Step 3: \\$%d + \\$%d = \\$%d spent altogether. Reasonableness check: \\$%d is about \\$%d and \\$%d is about \\$%d, so spending is about \\$%d (well within the \\$%d budget).",
				a, p, sub1, c, qPrice, sub2, sub1, sub2, spent, sub1, est1, sub2, est2, estSpent, budget)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(spent), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "budget_spent", "budget": strconv.Itoa(budget), "a": strconv.Itoa(a), "p": strconv.Itoa(p), "c": strconv.Itoa(c), "q": strconv.Itoa(qPrice), "spent": strconv.Itoa(spent), "est_spent": strconv.Itoa(estSpent), "answer": strconv.Itoa(spent)},
			}
		case 1:
			// 4-number club budget: BOTH (B - a*p)/c and (B + a*p)/c are exact 2-digit / 1-digit integers (tot <= 96)
			// honest to arith.div.interpret_remainder, with qSub != a*p and qAdd != a*p so Step 1 never equals the answer.
			var a, p, c, qSub, qAdd, rem, tot, budget int
			for {
				c = w12R(3, 6)
				a = w12R(2, 4)
				if a == c {
					continue
				}
				p = w12R(8, 15)
				if (a*p)%c != 0 || a*p < 16 || a*p > 36 {
					continue
				}
				qSub = w12R(4, 12)
				rem = c * qSub
				budget = a*p + rem
				tot = budget + a*p
				if budget >= 40 && tot <= 96 {
					qAdd = tot / c
					if qSub != a*p && qAdd != a*p {
						break
					}
				}
			}
			if rand.Intn(2) == 0 {
				q := fmt.Sprintf("A club budget has \\$%d. The club buys %d helmets at \\$%d each and splits the remaining dollars equally to buy %d vests. How many dollars can the club spend on each vest? (enter a number)",
					budget, a, p, c)
				expl := fmt.Sprintf("Step 1: %d x \\$%d = \\$%d for helmets. Step 2: \\$%d - \\$%d = \\$%d remaining. Step 3: \\$%d / %d = \\$%d per vest. Check: \\$%d + %d x \\$%d = \\$%d.",
					a, p, a*p, budget, a*p, rem, rem, c, qSub, a*p, c, qSub, budget)
				return generator.Problem{
					Question: q, Answer: strconv.Itoa(qSub), Explanation: expl, KPOrdinal: mode,
					Facts: map[string]string{"kind": "budget_split", "budget": strconv.Itoa(budget), "a": strconv.Itoa(a), "p": strconv.Itoa(p), "c": strconv.Itoa(c), "rem": strconv.Itoa(rem), "answer": strconv.Itoa(qSub)},
				}
			}
			q := fmt.Sprintf("A club starts with \\$%d. The club returns %d helmets for a refund of \\$%d each, adds the refund to its budget and splits the new total equally to buy %d vests. How many dollars can the club spend on each vest? (enter a number)",
				budget, a, p, c)
			expl := fmt.Sprintf("Step 1: %d x \\$%d = \\$%d refunded. Step 2: \\$%d + \\$%d = \\$%d total budget. Step 3: \\$%d / %d = \\$%d per vest. Check: %d x \\$%d - \\$%d = \\$%d.",
				a, p, a*p, budget, a*p, tot, tot, c, qAdd, c, qAdd, a*p, budget)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(qAdd), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "budget_split_add", "budget": strconv.Itoa(budget), "a": strconv.Itoa(a), "p": strconv.Itoa(p), "c": strconv.Itoa(c), "tot": strconv.Itoa(tot), "answer": strconv.Itoa(qAdd)},
			}
		case 2:
			// 4-number trail rope: BOTH (T - a*b)/c and (T + a*b)/c are exact 2-digit / 1-digit integers (tot <= 96)
			// honest to arith.div.interpret_remainder, with qSub != a*b and qAdd != a*b so Step 1 never equals the answer.
			var a, b, c, qSub, qAdd, rem, tot, total int
			for {
				c = w12R(3, 6)
				a = w12R(2, 5)
				b = w12R(4, 10)
				if c == a || c == b {
					continue
				}
				if (a*b)%c != 0 || a*b < 12 || a*b > 36 {
					continue
				}
				qSub = w12R(4, 12)
				rem = c * qSub
				total = a*b + rem
				tot = total + a*b
				if total >= 36 && tot <= 96 {
					qAdd = tot / c
					if qSub != a*b && qAdd != a*b {
						break
					}
				}
			}
			if rand.Intn(2) == 0 {
				q := fmt.Sprintf("A trail crew has %d meters of rope. The crew cuts off %d pieces that are each %d meters long and uses the remaining rope to cut %d equal pieces. How many meters long is each remaining piece? (enter a number)",
					total, a, b, c)
				expl := fmt.Sprintf("Step 1: %d x %d = %d meters cut. Step 2: %d - %d = %d meters left. Step 3: %d / %d = %d meters per piece. Check: %d + %d x %d = %d meters.",
					a, b, a*b, total, a*b, rem, rem, c, qSub, a*b, c, qSub, total)
				return generator.Problem{
					Question: q, Answer: strconv.Itoa(qSub), Explanation: expl, KPOrdinal: mode,
					Facts: map[string]string{"kind": "cut_split", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "rem": strconv.Itoa(rem), "answer": strconv.Itoa(qSub)},
				}
			}
			q := fmt.Sprintf("A trail crew has %d meters of rope. The crew joins %d extra pieces that are each %d meters long and splits the total rope into %d equal pieces. How many meters long is each piece? (enter a number)",
				total, a, b, c)
			expl := fmt.Sprintf("Step 1: %d x %d = %d meters added. Step 2: %d + %d = %d meters in all. Step 3: %d / %d = %d meters per piece. Check: %d x %d - %d = %d meters.",
				a, b, a*b, total, a*b, tot, tot, c, qAdd, c, qAdd, a*b, total)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(qAdd), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "cut_split_add", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "tot": strconv.Itoa(tot), "answer": strconv.Itoa(qAdd)},
			}
		default:
			// 5-number trail rope: identical setup -> 50% cut_left vs. 50% cut_used
			var a, b, c, d, cut1, cut2, used, total, left int
			for {
				a = w12R(3, 7)
				c = w12R(2, 6)
				if a == c {
					continue
				}
				b = w12R(6, 14)
				d = w12R(5, 13)
				if b == d {
					continue
				}
				cut1 = a * b
				cut2 = c * d
				used = cut1 + cut2
				total = ((used / 20) + 1) * 20
				if total-used < 10 {
					total += 20
				}
				if total <= 200 && 2*used != total {
					left = total - used
					break
				}
			}
			if rand.Intn(2) == 0 {
				q := fmt.Sprintf("A trail crew has %d meters of rope. The crew cuts %d pieces that are each %d meters long and %d pieces that are each %d meters long. How many meters of rope are left? (enter a number)",
					total, a, b, c, d)
				expl := fmt.Sprintf("Step 1: %d x %d = %d meters in the first group. Step 2: %d x %d = %d meters in the second group, so %d + %d = %d meters cut. Step 3: %d - %d = %d meters left. Check: %d + %d = %d.",
					a, b, cut1, c, d, cut2, cut1, cut2, used, total, used, left, used, left, total)
				return generator.Problem{
					Question: q, Answer: strconv.Itoa(left), Explanation: expl, KPOrdinal: mode,
					Facts: map[string]string{"kind": "cut_left", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "used": strconv.Itoa(used), "answer": strconv.Itoa(left)},
				}
			}
			q := fmt.Sprintf("A trail crew has %d meters of rope. The crew cuts %d pieces that are each %d meters long and %d pieces that are each %d meters long. How many meters of rope does the crew cut altogether? (enter a number)",
				total, a, b, c, d)
			expl := fmt.Sprintf("Step 1: %d x %d = %d meters in the first group. Step 2: %d x %d = %d meters in the second group. Step 3: %d + %d = %d meters cut altogether (leaving %d meters of the %d-meter rope).",
				a, b, cut1, c, d, cut2, cut1, cut2, used, left, total)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(used), Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{"kind": "cut_used", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d), "used": strconv.Itoa(used), "answer": strconv.Itoa(used)},
			}
		}
	}
}
