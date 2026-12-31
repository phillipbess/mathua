package arithmetic

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("arith.add.single", &addGen{minA: 1, maxA: 9, minB: 1, maxB: 9})
	reg.Register("arith.add.double", &addGen{minA: 10, maxA: 99, minB: 10, maxB: 99})
	reg.Register("arith.add.carry", &addGen{minA: 10, maxA: 99, minB: 10, maxB: 99, ensureCarry: true})
	reg.Register("arith.add.triple", &addGen{minA: 100, maxA: 999, minB: 100, maxB: 999})
	reg.Register("arith.add.word", &addWordGen{})

	reg.Register("arith.sub.single", &subGen{minA: 5, maxA: 9, minB: 1, maxB: 4})
	reg.Register("arith.sub.double", &subGen{minA: 20, maxA: 99, minB: 10, maxB: 50})
	reg.Register("arith.sub.borrow", &subBorrowGen{})
	reg.Register("arith.sub.word", &subWordGen{})

	reg.Register("arith.place.tens", &placeValueGen{max: 99, label: "tens"})
	reg.Register("arith.place.hundreds", &placeValueGen{max: 999, label: "hundreds"})
	reg.Register("arith.place.thousands", &placeValueGen{max: 9999, label: "thousands"})

	reg.Register("arith.round.tens", &roundGen{to: 10})
	reg.Register("arith.round.hundreds", &roundGen{to: 100})
	reg.Register("arith.round.thousands", &roundGen{to: 1000})

	reg.Register("arith.mult.concept", &multConceptGen{})
	reg.Register("arith.mult.2_5_10", &multByGen{factor: 0})
	reg.Register("arith.mult.tables", &multTablesGen{})
	reg.Register("arith.mult.double", &multGen{minA: 10, maxA: 99, minB: 2, maxB: 9})
	reg.Register("arith.mult.triple", &multGen{minA: 100, maxA: 999, minB: 2, maxB: 9})
	reg.Register("arith.mult.word", &multWordGen{})

	reg.Register("arith.div.concept", &divConceptGen{})
	reg.Register("arith.div.basic", &divBasicGen{})
	reg.Register("arith.div.remainder", &divRemainderGen{})
	reg.Register("arith.div.long", &divLongGen{})
	reg.Register("arith.div.word", &divWordGen{})

	reg.Register("arith.factor.find", &factorFindGen{})
	reg.Register("arith.factor.prime", &primeGen{})
	reg.Register("arith.factor.prime_fact", &primeFactGen{})
	reg.Register("arith.factor.gcf", &gcfGen{})
	reg.Register("arith.factor.lcm", &lcmGen{})
	reg.Register("arith.factor.composite", &compositeGen{})

	reg.Register("arith.exp.concept", &expConceptGen{})
	reg.Register("arith.exp.evaluate", &expEvalGen{})
	reg.Register("arith.exp.product_rule", &expProductRuleGen{})
	reg.Register("arith.exp.quotient_rule", &expQuotientRuleGen{})
	reg.Register("arith.exp.power_rule", &expPowerRuleGen{})

	reg.Register("arith.sqrt.perfect", &sqrtPerfectGen{})
	reg.Register("arith.sqrt.simplify", &sqrtSimplifyGen{})

	reg.Register("arith.neg.number_line", &negNumberLineGen{})
	reg.Register("arith.neg.add_sub", &negAddSubGen{})
	reg.Register("arith.neg.mult_div", &negMultDivGen{})

	reg.Register("arith.order_ops.basic", &orderOpsGen{parens: false, exponents: false})
	reg.Register("arith.order_ops.full", &orderOpsGen{parens: true, exponents: false})
	reg.Register("arith.order_ops.nested", &orderOpsGen{parens: true, exponents: true})

	reg.Register("arith.dec.intro", &decIntroGen{})

	registerBatch(reg)
	registerWave8(reg)
	registerWave8Remaining(reg)
	registerWave12(reg)
}

type addGen struct {
	minA, maxA  int
	minB, maxB  int
	ensureCarry bool
}

func (g *addGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var a, b int
	isDoubleNoCarry := !g.ensureCarry && g.minA == 10 && g.maxA == 99 && g.minB == 10 && g.maxB == 99
	if isDoubleNoCarry && (lanternPlacement(ctx) || ctx.Grade4) {
		// Keep ordinary two-digit addition distinct from arith.add.carry during
		// family placement and Grade 4 practice/review: two double-digit addends,
		// nontrivial ones digits and no regrouping in either column.
		for {
			if ctx.Difficulty > 0.5 {
				tensSum := 6 + rand.Intn(4)
				tensA := 2 + rand.Intn(tensSum-3)
				tensB := tensSum - tensA
				onesSum := 6 + rand.Intn(4)
				onesA := 2 + rand.Intn(onesSum-3)
				onesB := onesSum - onesA
				a = tensA*10 + onesA
				b = tensB*10 + onesB
			} else {
				tensA := 1 + rand.Intn(4)
				tensB := 1 + rand.Intn(5-tensA)
				onesA := 1 + rand.Intn(5)
				onesB := 1 + rand.Intn(6-onesA)
				a = tensA*10 + onesA
				b = tensB*10 + onesB
			}
			if !ctx.Grade4 || !((a == 24 && b == 31) || (a == 31 && b == 24)) {
				break
			}
		}
	} else {
		diffA := g.maxA - g.minA
		if diffA <= 0 {
			diffA = 1
		}
		diffB := g.maxB - g.minB
		if diffB <= 0 {
			diffB = 1
		}
		scale := int(1 + ctx.Difficulty*float64(diffA)/10)
		scale = max(scale, 1)
		a = rand.Intn(min(diffA, scale*10)) + g.minA
		b = rand.Intn(min(diffB, scale*10)) + g.minB
		if ctx.Grade4 && g.maxA == 9 && g.maxB == 9 {
			a = rand.Intn(9) + 1
			b = rand.Intn(9) + 1
			for (a == 5 && b == 4) || (a == 4 && b == 5) {
				a = rand.Intn(9) + 1
				b = rand.Intn(9) + 1
			}
		}
		if ctx.Grade4 && g.minA == 100 && g.maxA == 999 {
			for (a == 246 && b == 378) || (a == 378 && b == 246) {
				a = 100 + rand.Intn(800)
				b = 100 + rand.Intn(800)
			}
		}
		if g.ensureCarry {
			if ctx.Grade4 && ctx.KPOrdinal > 0 && !lanternPlacement(ctx) && rand.Intn(4) == 0 {
				// Mix ~25% no-trade contrasts in Grade 4 lesson practice (KP >= 1) so the learner
				// decides whether ones reach 10 instead of blindly carrying every time.
				// Independent checks (quiz, review and diagnostic at KP 0) always require a carry.
				tensA := 1 + rand.Intn(6)
				tensB := 1 + rand.Intn(8-tensA)
				onesA := 1 + rand.Intn(5)
				onesB := 1 + rand.Intn(8-onesA)
				a = tensA*10 + onesA
				b = tensB*10 + onesB
				if (a == 24 && b == 31) || (a == 31 && b == 24) {
					a += 10
				}
			} else {
				preferSingleTrade := ctx.Grade4 && ctx.KPOrdinal == 1 && !lanternPlacement(ctx) && ctx.Difficulty < 0.45
				for {
					a = (rand.Intn(9)+1)*10 + rand.Intn(9) + 1
					onesA := a % 10
					onesB := 10 - onesA + rand.Intn(onesA)
					b = (rand.Intn(9)+1)*10 + onesB
					if preferSingleTrade && a+b >= 100 {
						continue
					}
					if !ctx.Grade4 || !((a == 27 && b == 36) || (a == 36 && b == 27) || (a == 44 && b == 88) || (a == 88 && b == 44)) {
						break
					}
				}
			}
		}
	}
	expl := fmt.Sprintf("Given %d + %d. Step 1: start at %d. Step 2: count up %d → %d. Answer: %d", a, b, a, b, a+b, a+b)
	if ctx.Grade4 {
		expl = grade4AddExplanation(a, b)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d + %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a+b),
		Explanation: expl,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "sum": strconv.Itoa(a + b), "ones_a": strconv.Itoa(a % 10), "ones_b": strconv.Itoa(b % 10)},
	}
}

func g4Plural(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

func grade4AddExplanation(a, b int) string {
	sum := a + b
	if a < 10 && b < 10 {
		big, small := a, b
		if small > big {
			big, small = small, big
		}
		if sum < 10 {
			if a == b {
				return fmt.Sprintf("This is a double. Start at %d and count on %d more: %d + %d = %d.", a, b, a, b, sum)
			}
			return fmt.Sprintf("Start at the larger number %d and count on %d: %d + %d = %d (no regrouping needed).", big, small, big, small, sum)
		}
		if sum == 10 {
			return fmt.Sprintf("%d and %d make an exact 10: %d + %d = 10.", big, small, big, small)
		}
		toTen := 10 - big
		rest := small - toTen
		return fmt.Sprintf("Make a 10 from %d: %d + %d = 10, then add the remaining %d to get %d.", big, big, toTen, rest, sum)
	}
	if a < 100 && b < 100 {
		oa, ob := a%10, b%10
		ta, tb := a/10, b/10
		onesSum := oa + ob
		carry1 := onesSum / 10
		onesDigit := onesSum % 10
		tensSum := ta + tb + carry1
		if carry1 == 0 && tensSum < 10 {
			return fmt.Sprintf("Add ones: %d + %d = %d (no trade). Add tens: %d + %d = %s (%d). Together: %d + %d = %d.", oa, ob, onesSum, ta, tb, g4Plural(tensSum, "ten", "tens"), tensSum*10, tensSum*10, onesDigit, sum)
		}
		if carry1 == 1 && tensSum < 10 {
			return fmt.Sprintf("Ones: %d + %d = %d — write %d and trade 10 ones for 1 ten. Tens: %d + %d + 1 = %s. Total: %d.", oa, ob, onesSum, onesDigit, ta, tb, g4Plural(tensSum, "ten", "tens"), sum)
		}
		if carry1 == 0 {
			if tensSum%10 == 0 {
				return fmt.Sprintf("Ones: %d + %d = %d (no trade). You have %d + %d = %d tens. Trade 10 tens for 1 hundred, leaving 0 tens. With %s, that makes %d.", oa, ob, onesSum, ta, tb, tensSum, g4Plural(onesDigit, "one", "ones"), sum)
			}
			return fmt.Sprintf("Ones: %d + %d = %d (no trade). You have %d + %d = %d tens. Trade 10 tens for 1 hundred. Keep the other %s. With %s, that makes %d.", oa, ob, onesSum, ta, tb, tensSum, g4Plural(tensSum%10, "ten", "tens"), g4Plural(onesDigit, "one", "ones"), sum)
		}
		if tensSum%10 == 0 {
			return fmt.Sprintf("Ones: %d + %d = %d — keep %s and trade 10 ones for 1 ten. You have %d + %d + 1 = %d tens. Trade 10 tens for 1 hundred, leaving 0 tens. With %s, that makes %d.", oa, ob, onesSum, g4Plural(onesDigit, "one", "ones"), ta, tb, tensSum, g4Plural(onesDigit, "one", "ones"), sum)
		}
		return fmt.Sprintf("Ones: %d + %d = %d — keep %s and trade 10 ones for 1 ten. You have %d + %d + 1 = %d tens. Trade 10 tens for 1 hundred. Keep the other %s. With %s, that makes %d.", oa, ob, onesSum, g4Plural(onesDigit, "one", "ones"), ta, tb, tensSum, g4Plural(tensSum%10, "ten", "tens"), g4Plural(onesDigit, "one", "ones"), sum)
	}
	// Three-digit column breakdown: ones, tens and hundreds with every trade named (including 10 hundreds -> 1 thousand).
	oa, ob := a%10, b%10
	ta, tb := (a/10)%10, (b/10)%10
	ha, hb := a/100, b/100
	oSum := oa + ob
	c1 := oSum / 10
	tSum := ta + tb + c1
	c2 := tSum / 10
	hSum := ha + hb + c2
	oNote := fmt.Sprintf("Ones: %d + %d = %d (no trade).", oa, ob, oSum)
	if c1 > 0 {
		oNote = fmt.Sprintf("Ones: %d + %d = %d (write %d, trade 1 ten).", oa, ob, oSum, oSum%10)
	}
	tNote := fmt.Sprintf("Tens: %d + %d = %s (no trade).", ta, tb, g4Plural(tSum, "ten", "tens"))
	if c1 > 0 && c2 == 0 {
		tNote = fmt.Sprintf("Tens: %d + %d + 1 traded ten = %s (no trade).", ta, tb, g4Plural(tSum, "ten", "tens"))
	} else if c1 == 0 && c2 > 0 {
		tNote = fmt.Sprintf("Tens: %d + %d = %d tens (write %d, trade 1 hundred).", ta, tb, tSum, tSum%10)
	} else if c1 > 0 && c2 > 0 {
		tNote = fmt.Sprintf("Tens: %d + %d + 1 traded ten = %d tens (write %d, trade 1 hundred).", ta, tb, tSum, tSum%10)
	}
	hNote := fmt.Sprintf("Hundreds: %d + %d = %s.", ha, hb, g4Plural(hSum, "hundred", "hundreds"))
	if c2 > 0 && hSum < 10 {
		hNote = fmt.Sprintf("Hundreds: %d + %d + 1 traded hundred = %s.", ha, hb, g4Plural(hSum, "hundred", "hundreds"))
	} else if c2 == 0 && hSum >= 10 {
		hNote = fmt.Sprintf("Hundreds: %d + %d = %d hundreds (write %d, trade 10 hundreds for 1 thousand).", ha, hb, hSum, hSum%10)
	} else if c2 > 0 && hSum >= 10 {
		hNote = fmt.Sprintf("Hundreds: %d + %d + 1 traded hundred = %d hundreds (write %d, trade 10 hundreds for 1 thousand).", ha, hb, hSum, hSum%10)
	}
	return fmt.Sprintf("%s %s %s Total: %d.", oNote, tNote, hNote, sum)
}

type addWordGen struct{}

func (g *addWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Staged ladder: small counts → two-digit sums.
	maxN := 20
	if ctx.KPOrdinal == 1 {
		maxN = 10
	} else if ctx.KPOrdinal == 2 {
		maxN = 25
	} else if ctx.KPOrdinal == 3 {
		maxN = 50
	} else if ctx.Difficulty >= 0.7 {
		maxN = 50
	} else if ctx.Difficulty >= 0.45 {
		maxN = 35
	}
	a := rand.Intn(maxN) + 1
	b := rand.Intn(maxN) + 1
	items := []string{"apples", "marbles", "stickers", "crayons", "pencils"}
	item := items[rand.Intn(len(items))]
	return generator.Problem{
		Question:    fmt.Sprintf("You have %d %s. Your friend gives you %d more. How many do you have now?", a, item, b),
		Answer:      fmt.Sprintf("%d", a+b),
		Explanation: fmt.Sprintf("Given %d + %d %s. Step 1: start at %d. Step 2: count up %d → %d. Answer: %d %s", a, b, item, a, b, a+b, a+b, item),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "sum": strconv.Itoa(a + b), "item": item},
	}
}

type subGen struct {
	minA, maxA int
	minB, maxB int
}

func (g *subGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 && g.minA == 20 && g.maxA == 99 {
		return grade4SubDoubleProblem(ctx.KPOrdinal)
	}
	var a, b int
	var explanation string
	if ctx.Grade4 && g.minA == 5 && g.maxA == 9 {
		// The lesson gives both 9 - 3 = 6 and 6 + 3 = 9. Keep both
		// directions out of practice and the independent pool. Starting
		// at 4 keeps 31 fresh facts with a positive single-digit result.
		for {
			a = 4 + rand.Intn(6)
			b = 1 + rand.Intn(a-1)
			if a != 9 || (b != 3 && b != 6) {
				break
			}
		}
		explanation = fmt.Sprintf("Start at %d and take away %d: %d - %d = %d (check: %d + %d = %d).", a, b, a, b, a-b, a-b, b, a)
	} else {
		a = rand.Intn(g.maxA-g.minA+1) + g.minA
		bMax := a - g.minB
		if bMax < g.minB {
			bMax = a
		}
		b = rand.Intn(bMax-g.minB+1) + g.minB
		explanation = fmt.Sprintf("%d - %d = %d", a, b, a-b)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d - %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a-b),
		Explanation: explanation,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "diff": strconv.Itoa(a - b)},
	}
}

type subBorrowGen struct{}

func (g *subBorrowGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	tensA := rand.Intn(max(1, scale*2)) + 1
	// onesA stays in [1, 8] so 9-onesA is always a positive bound and onesB
	// stays a single base-10 digit in [onesA+1, 9] without overflowing to 10.
	onesA := rand.Intn(max(1, min(8, scale*2-1))) + 1
	onesB := onesA + rand.Intn(9-onesA) + 1
	tensB := rand.Intn(tensA)
	if tensB == tensA {
		tensB--
	}
	if ctx.Grade4 {
		// During KP 1 lesson practice, mix ~25% no-trade contrasts so learners
		// decide whether a trade is needed (matching arith.add.carry KP 1); KP 0
		// (Quiz/Review) always requires a real trade.
		if ctx.KPOrdinal == 1 && rand.Intn(4) == 0 {
			for {
				tensA = rand.Intn(7) + 3 // 3..9
				tensB = rand.Intn(tensA-1) + 1
				onesB = rand.Intn(8) + 1 // 1..8
				onesA = onesB + rand.Intn(10-onesB)
				aTry := tensA*10 + onesA
				bTry := tensB*10 + onesB
				if aTry == 58 && (bTry == 23 || bTry == 35) {
					continue
				}
				explNT := fmt.Sprintf("Compare the ones: %d is at least %d, so no trade is needed. Ones: %d - %d = %d. Tens: %d - %d = %d. Together: %d - %d = %d.",
					onesA, onesB, onesA, onesB, onesA-onesB, tensA, tensB, tensA-tensB, aTry, bTry, aTry-bTry)
				return generator.Problem{
					Question:    fmt.Sprintf("\\(%d - %d = ?\\)", aTry, bTry),
					Answer:      fmt.Sprintf("%d", aTry-bTry),
					Explanation: explNT,
					Facts: map[string]string{
						"a": strconv.Itoa(aTry), "b": strconv.Itoa(bTry), "diff": strconv.Itoa(aTry - bTry),
						"tens_a": strconv.Itoa(tensA), "ones_a": strconv.Itoa(onesA),
						"tens_b": strconv.Itoa(tensB), "ones_b": strconv.Itoa(onesB),
						"needs_trade": "false",
					},
				}
			}
		}
		// Keep Grade 4 arith.sub.borrow strictly 2-digit (tensA in 2..9) so
		// high Difficulty never overflows into 3-digit across-zero subtraction
		// (101..128), ramp tensA cleanly by Difficulty and exclude the worked
		// example (52 - 27) and ThinkPrompt (61 - 28).
		minTensA, maxTensA := 2, 5
		if ctx.Difficulty >= 0.7 {
			minTensA, maxTensA = 5, 9
		} else if ctx.Difficulty >= 0.4 {
			minTensA, maxTensA = 3, 9
		}
		for {
			tensA = minTensA + rand.Intn(maxTensA-minTensA+1)
			onesA = rand.Intn(8) + 1
			onesB = onesA + rand.Intn(9-onesA) + 1
			tensB = rand.Intn(tensA-1) + 1
			aTry := tensA*10 + onesA
			bTry := tensB*10 + onesB
			if (aTry == 52 && (bTry == 27 || bTry == 25)) || (aTry == 61 && (bTry == 28 || bTry == 33)) {
				continue
			}
			break
		}
	}
	a := tensA*10 + onesA
	b := tensB*10 + onesB
	expl := fmt.Sprintf("%d - %d = %d (borrowing required)", a, b, a-b)
	if ctx.Grade4 {
		onesAfter := onesA + 10
		onesDiff := onesAfter - onesB
		tensLeft := tensA - 1 - tensB
		expl = fmt.Sprintf(
			"Compare the ones: %d is less than %d, so trade 1 ten from %s for 10 ones. Now the ones column has %d + 10 = %d, and %d - %d = %d. Tens left: %d - 1 - %d = %d. Putting tens and ones together gives %d - %d = %d.",
			onesA, onesB, g4Plural(tensA, "ten", "tens"), onesA, onesAfter, onesAfter, onesB, onesDiff, tensA, tensB, tensLeft, a, b, a-b,
		)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d - %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a-b),
		Explanation: expl,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "diff": strconv.Itoa(a - b), "tens_a": strconv.Itoa(tensA), "ones_a": strconv.Itoa(onesA), "tens_b": strconv.Itoa(tensB), "ones_b": strconv.Itoa(onesB), "ones_after_borrow": strconv.Itoa(onesA + 10), "ones_diff": strconv.Itoa(onesA + 10 - onesB), "tens_left": strconv.Itoa(tensA - 1 - tensB)},
	}
}

type subWordGen struct{}

func (g *subWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*16)) + 20
	b := rand.Intn(a-1) + 1
	items := []string{"candies", "pencils", "cards", "coins", "beads"}
	item := items[rand.Intn(len(items))]
	return generator.Problem{
		Question:    fmt.Sprintf("You have %d %s. You give away %d. How many are left?", a, item, b),
		Answer:      fmt.Sprintf("%d", a-b),
		Explanation: fmt.Sprintf("%d - %d = %d %s left", a, b, a-b, item),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "diff": strconv.Itoa(a - b), "item": item},
	}
}

type placeValueGen struct {
	max   int
	label string
}

func (g *placeValueGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 && g.label == "tens" {
		return grade4PlaceTensProblem(ctx.KPOrdinal)
	}
	if ctx.Grade4 && (g.label == "hundreds" || g.label == "thousands") {
		// Pick distinct non-zero digits and ask for a digit's value WITHOUT naming
		// its place so the learner must locate the place instead of blindly appending zeros.
		digits := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
		rand.Shuffle(len(digits), func(i, j int) { digits[i], digits[j] = digits[j], digits[i] })
		if g.label == "hundreds" {
			n := digits[0]*100 + digits[1]*10 + digits[2]
			if n == 347 || n == 743 {
				n = 582
				digits[0], digits[1], digits[2] = 5, 8, 2
			}
			units := []int{100, 10, 1}
			names := []string{"hundreds", "tens", "ones"}
			idx := rand.Intn(3)
			d, u, name := digits[idx], units[idx], names[idx]
			val := d * u
			return generator.Problem{
				Question:    fmt.Sprintf("In the number %d, what is the value of the digit %d?", n, d),
				Answer:      strconv.Itoa(val),
				Explanation: fmt.Sprintf("In %d, the digit %d sits in the %s place, so its value is %d x %d = %d.", n, d, name, d, u, val),
				Facts:       map[string]string{"n": strconv.Itoa(n), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(u), "value": strconv.Itoa(val), "label": name},
			}
		}
		if ctx.KPOrdinal == 2 || (ctx.KPOrdinal == 0 && rand.Intn(10) < 4) {
			return g4PlaceThousandsKP2(2)
		}
		n := digits[0]*1000 + digits[1]*100 + digits[2]*10 + digits[3]
		if n == 4382 {
			n = 6519
			digits[0], digits[1], digits[2], digits[3] = 6, 5, 1, 9
		}
		units := []int{1000, 100, 10, 1}
		names := []string{"thousands", "hundreds", "tens", "ones"}
		idx := rand.Intn(4)
		d, u, name := digits[idx], units[idx], names[idx]
		val := d * u
		nFmt := fmt.Sprintf("%d,%03d", n/1000, n%1000)
		return generator.Problem{
			Question:    fmt.Sprintf("In the number %s, what is the value of the digit %d?", nFmt, d),
			Answer:      strconv.Itoa(val),
			Explanation: fmt.Sprintf("In %s, the digit %d sits in the %s place, so its value is %d x %d = %d.", nFmt, d, name, d, u, val),
			Facts:       map[string]string{"n": strconv.Itoa(n), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(u), "value": strconv.Itoa(val), "label": name},
		}
	}
	max := g.max
	if max <= 1 {
		max = 2
	}
	n := rand.Intn(max) + 1
	// The zero-value generator carries no label, and an empty label means the
	// tens place, so the default has to be usable rather than zero.
	placeUnit := 10
	switch g.label {
	case "hundreds":
		placeUnit = 100
	case "thousands":
		placeUnit = 1000
	}
	// A number below the place unit has no digit there: "the digit 0 is in the
	// tens place of 7" is not a question, so lift it into the place.
	if n < placeUnit {
		n += placeUnit
	}
	// A zero in the place makes the answer zero, which teaches nothing. Shift
	// to the next number whose digit there is nonzero: 7308 becomes 7310 for
	// tens, 7400 for hundreds.
	if (n/placeUnit)%10 == 0 {
		n += placeUnit - n%placeUnit
	}
	digit := (n / placeUnit) % 10
	value := digit * placeUnit
	// The stem names the digit and asks for its value. Asking for "the value of
	// the digit in the tens place" of 87 let a learner answer 8, which is the
	// digit, and be marked wrong for a question the stem did not settle.
	return generator.Problem{
		Question:    fmt.Sprintf("In the number %d, the digit %d is in the %s place. What is the value of that digit?", n, digit, g.label),
		Answer:      fmt.Sprintf("%d", value),
		Explanation: fmt.Sprintf("The %s digit is %d, value = %d x %d = %d", g.label, digit, digit, placeUnit, value),
		Facts:       map[string]string{"n": strconv.Itoa(n), "digit": strconv.Itoa(digit), "place_unit": strconv.Itoa(placeUnit), "value": strconv.Itoa(value), "label": g.label},
	}
}

type roundGen struct {
	to int
}

func grade4WorkedRoundingTarget(n int) bool {
	switch n {
	case 4320, 4680, 4500, 24500, 24680, 49950, 49962, 545000, 548260:
		return true
	}
	return false
}

func (g *roundGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	to := g.to
	if to <= 0 {
		to = 1
	}
	if ctx.Grade4 && to == 1000 {
		if ctx.KPOrdinal == 2 || (ctx.KPOrdinal == 0 && rand.Intn(5) < 2) {
			return g4RoundAnyPlaceKP2(2)
		}
		// Grade 4 (4.NBT.3): round 4-digit and 5-digit numbers to the nearest 1,000,
		// including exact midpoint ties (XX,500 ~12%) and boundary crossings (e.g. 19,640 -> 20,000),
		// excluding targets and marked midpoints from both sections.
		fmtThousands := func(v int) string {
			return fmt.Sprintf("%d,%03d", v/1000, v%1000)
		}
		useFiveDigit := ctx.Difficulty >= 0.45 || rand.Intn(2) == 0
		var n int
		for {
			var th int
			if useFiveDigit {
				th = 10 + rand.Intn(89) // 10..98 so hi stays <= 99,000 (5 digits clean)
			} else {
				th = 1 + rand.Intn(8) // 1..8
			}
			var rem int
			if rand.Intn(8) == 0 {
				rem = 500 // deliberate midpoint tie check (~12.5%)
			} else {
				rem = 1 + rand.Intn(999)
				if rem == 500 {
					rem = 510
				}
			}
			n = th*1000 + rem
			if grade4WorkedRoundingTarget(n) {
				continue
			}
			break
		}
		lo := (n / 1000) * 1000
		hi := lo + 1000
		mid := lo + 500
		rem := n % 1000
		rounded := lo
		var expl string
		if rem == 500 {
			rounded = hi
			expl = fmt.Sprintf("%s sits between %s and %s, right at the midpoint %s. By the midpoint rule, round up to %s.", fmtThousands(n), fmtThousands(lo), fmtThousands(hi), fmtThousands(mid), fmtThousands(hi))
		} else if rem > 500 {
			rounded = hi
			expl = fmt.Sprintf("%s sits between %s and %s, above the midpoint %s (hundreds digit %d is 5 or greater), so round up to %s.", fmtThousands(n), fmtThousands(lo), fmtThousands(hi), fmtThousands(mid), rem/100, fmtThousands(hi))
		} else {
			expl = fmt.Sprintf("%s sits between %s and %s, below the midpoint %s (hundreds digit %d is less than 5), so round down to %s.", fmtThousands(n), fmtThousands(lo), fmtThousands(hi), fmtThousands(mid), rem/100, fmtThousands(lo))
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Round %s to the nearest 1,000.", fmtThousands(n)),
			Answer:      strconv.Itoa(rounded),
			Explanation: expl,
			Facts:       map[string]string{"n": strconv.Itoa(n), "to": "1000", "rounded": strconv.Itoa(rounded), "remainder": strconv.Itoa(rem), "lo": strconv.Itoa(lo), "hi": strconv.Itoa(hi), "midpoint": strconv.Itoa(mid)},
		}
	}
	lo := to
	hi := to * 10
	n := rand.Intn(hi-lo) + lo
	rounded := int(math.Round(float64(n)/float64(to))) * to
	expl := fmt.Sprintf("%d rounded to nearest %d is %d.", n, to, rounded)
	if ctx.Grade4 && to == 100 {
		for n%100 == 0 || n == 342 || n == 368 || n == 350 {
			n = rand.Intn(hi-lo) + lo
		}
		rounded = int(math.Round(float64(n)/float64(to))) * to
		lowH := (n / 100) * 100
		highH := lowH + 100
		midH := lowH + 50
		rem := n % 100
		switch {
		case rem == 50:
			expl = fmt.Sprintf("%d sits between %d and %d, right at the midpoint %d. By the midpoint rule, round up to %d.", n, lowH, highH, midH, highH)
		case rem > 50:
			expl = fmt.Sprintf("%d sits between %d and %d, above the midpoint %d, so the nearer hundred is %d.", n, lowH, highH, midH, highH)
		default:
			expl = fmt.Sprintf("%d sits between %d and %d, below the midpoint %d, so the nearer hundred is %d.", n, lowH, highH, midH, lowH)
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Round %d to the nearest %d.", n, to),
		Answer:      fmt.Sprintf("%d", rounded),
		Explanation: expl,
		Facts:       map[string]string{"n": strconv.Itoa(n), "to": strconv.Itoa(to), "rounded": strconv.Itoa(rounded), "remainder": strconv.Itoa(n % to)},
	}
}

// Only the initial family path samples these skills together. Keep placement
// operands separate from the full range used by study and assessment.
func lanternPlacement(ctx generator.GeneratorContext) bool {
	return ctx.PlacementGoal == "arith.mult.double" && os.Getenv("MATHUA_GRADE4") == "1"
}

type multConceptGen struct{}

func (g *multConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var a, b int
	if lanternPlacement(ctx) {
		// Keep equal groups within familiar facts on both probes.
		if ctx.Difficulty > 0.5 {
			a, b = 5+rand.Intn(4), 6+rand.Intn(4)
		} else {
			a, b = 2+rand.Intn(3), 3+rand.Intn(4)
		}
	} else if ctx.Grade4 {
		// Grade 4 entry multiplication stays within equal-groups facts (2..6 -> 2..9)
		// and excludes worked example 3 groups of 8.
		hi := 6
		if ctx.Difficulty >= 0.5 {
			hi = 9
		}
		for {
			a = 2 + rand.Intn(hi-1)
			b = 2 + rand.Intn(hi-1)
			if !((a == 3 && b == 8) || (a == 8 && b == 3)) {
				break
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		a = rand.Intn(max(4, scale*3)) + 2
		b = rand.Intn(max(4, scale*3)) + 2
	}
	return generator.Problem{
		Question:    fmt.Sprintf("%d groups of %d = ?", a, b),
		Answer:      fmt.Sprintf("%d", a*b),
		Explanation: fmt.Sprintf("%d groups of %d means %d x %d = %d", a, b, a, b, a*b),
		Facts:       map[string]string{"groups": strconv.Itoa(a), "per_group": strconv.Itoa(b), "total": strconv.Itoa(a * b)},
	}
}

type multByGen struct {
	factor int
}

func (g *multByGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var f, n int
	if lanternPlacement(ctx) {
		// Sample a different table on the follow-up. A question like
		// 10 times 19 belongs beyond the prerequisite facts through 12.
		if ctx.Difficulty > 0.5 {
			f, n = 5, 7+rand.Intn(6)
		} else {
			f, n = []int{2, 10}[rand.Intn(2)], 2+rand.Intn(5)
		}
	} else if ctx.Grade4 {
		// Grade 4: full 2, 5 and 10 tables from d=0 upward (avoids 1x/2x collapse at d=0),
		// excluding worked diagram facts 2 x 10, 5 x 4 and 10 x 2.
		for {
			f = []int{2, 5, 10}[rand.Intn(3)]
			if ctx.Difficulty >= 0.5 {
				n = 3 + rand.Intn(10) // 3..12
			} else {
				n = 2 + rand.Intn(8) // 2..9
			}
			if !((f == 2 && n == 10) || (f == 5 && n == 4) || (f == 10 && n == 2)) {
				break
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		f = []int{2, 5, 10}[rand.Intn(3)]
		n = rand.Intn(max(1, scale*2)) + 1
		if ctx.Difficulty > 0.5 {
			n = rand.Intn(20) + 1
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\times %d = ?\\)", f, n),
		Answer:      fmt.Sprintf("%d", f*n),
		Explanation: fmt.Sprintf("%d x %d = %d", f, n, f*n),
		Facts:       map[string]string{"factor": strconv.Itoa(f), "n": strconv.Itoa(n), "total": strconv.Itoa(f * n)},
	}
}

type multTablesGen struct{}

func (g *multTablesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if lanternPlacement(ctx) {
		// Neither identity facts nor a repeat of the low tier can show
		// readiness to use the upper half of the table.
		if ctx.Difficulty > 0.5 {
			return MultiplicationProblem(6+rand.Intn(7), 7+rand.Intn(6))
		}
		return MultiplicationProblem(3+rand.Intn(4), 3+rand.Intn(4))
	}
	scale := int(1 + ctx.Difficulty*5)
	maxFactor := min(12, max(2, scale*2))
	a := rand.Intn(maxFactor) + 1
	b := rand.Intn(maxFactor) + 1
	if ctx.Grade4 {
		// Grade 4: staged difficulty ladder (2..6 -> 3..9 -> 4..12) avoiding trivial 1x1..2x2 at d=0.
		lo, hi := 2, 6
		if ctx.Difficulty >= 0.7 {
			lo, hi = 4, 12
		} else if ctx.Difficulty >= 0.4 {
			lo, hi = 3, 9
		}
		isWorked := func(x, y int) bool {
			return (x == 3 && y == 4) || (x == 4 && y == 3) ||
				(x == 5 && y == 7) || (x == 7 && y == 5) ||
				(x == 6 && y == 7) || (x == 7 && y == 6)
		}
		switch ctx.RetryFocus {
		case "mult_tables_upper":
			for {
				a = 6 + rand.Intn(7)
				b = 7 + rand.Intn(6)
				if rand.Intn(2) == 1 {
					a, b = b, a
				}
				if !isWorked(a, b) {
					break
				}
			}
		case "mult_tables_lower":
			for {
				a = 2 + rand.Intn(8)
				b = 2 + rand.Intn(8)
				if (min(a, b) < 6 || max(a, b) < 7) && !isWorked(a, b) {
					break
				}
			}
		default:
			a = lo + rand.Intn(hi-lo+1)
			b = lo + rand.Intn(hi-lo+1)
			for isWorked(a, b) {
				a = lo + rand.Intn(hi-lo+1)
				b = lo + rand.Intn(hi-lo+1)
			}
		}
		p := MultiplicationProblem(a, b)
		p.Explanation = fmt.Sprintf("%s of %d gives %d x %d = %d.", g4Plural(a, "group", "groups"), b, a, b, a*b)
		return p
	}
	return MultiplicationProblem(a, b)
}

type multGen struct {
	minA, maxA int
	minB, maxB int
}

func g4MultDoubleExplanation(a, b int) string {
	total := a * b
	tens := (a / 10) * 10
	ones := a % 10
	if ones == 0 {
		return fmt.Sprintf("%d is %s with 0 extra ones. Multiply %d x %d = %d.", a, g4Plural(a/10, "ten", "tens"), a, b, total)
	}
	tensProd := tens * b
	onesProd := ones * b
	return fmt.Sprintf("Break %d into %d + %d. Multiply each part by %d: %d x %d = %d and %d x %d = %d. Add the two parts: %d + %d = %d.",
		a, tens, ones, b, tens, b, tensProd, ones, b, onesProd, tensProd, onesProd, total)
}

func drawGrade4MultDoubleFactors(diff float64) (int, int) {
	switch {
	case diff < 0.35:
		// Easy: no ones-to-tens trade (or clean multiples of 10), smaller factors.
		for {
			tens := 1 + rand.Intn(4) // 10..40
			ones := rand.Intn(5)     // 0..4
			b := 2 + rand.Intn(3)    // 2..4
			a := tens*10 + ones
			if ones*b < 10 && !(a == 23 && b == 6) {
				return a, b
			}
		}
	case diff < 0.7:
		// Medium: moderate factors with a single ones-to-tens trade (plus ~12% multiples of 10).
		if rand.Intn(8) == 0 {
			for {
				tens := 2 + rand.Intn(7) // 20..80
				b := 3 + rand.Intn(5)    // 3..7
				if !((tens == 5 || tens == 2) && b == 6) {
					return tens * 10, b
				}
			}
		}
		for {
			a := 14 + rand.Intn(46) // 14..59
			b := 3 + rand.Intn(5)   // 3..7
			if a%10 != 0 && (a%10)*b >= 10 && !(a == 23 && b == 6) {
				return a, b
			}
		}
	default:
		// Hard: larger two-digit factors (46..98) x (6..9) requiring carries.
		for {
			a := 46 + rand.Intn(53) // 46..98
			b := 6 + rand.Intn(4)   // 6..9
			if a%10 != 0 && (a%10)*b >= 10 {
				return a, b
			}
		}
	}
}

func (g *multGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if g.minA == 10 && lanternPlacement(ctx) {
		// Sample the opening two-digit skill without using a basic fact,
		// a worked wall or one of the lesson assessment forms.
		var a, b int
		if ctx.Difficulty > 0.5 {
			a, b = 25+rand.Intn(3), 7+rand.Intn(3)
		} else {
			a, b = 21+rand.Intn(2), 2+rand.Intn(4)
		}
		p := MultiplicationProblem(a, b)
		if ctx.Grade4 {
			p.Explanation = g4MultDoubleExplanation(a, b)
		}
		return p
	}
	if ctx.Grade4 && g.minA == 100 && g.maxA == 999 {
		return grade4MultTripleProblem(ctx.KPOrdinal)
	}
	if ctx.Grade4 && g.minA == 10 && g.maxA == 99 {
		a, b := drawGrade4MultDoubleFactors(ctx.Difficulty)
		p := MultiplicationProblem(a, b)
		p.Explanation = g4MultDoubleExplanation(a, b)
		return p
	}
	a := rand.Intn(g.maxA-g.minA+1) + g.minA
	b := rand.Intn(g.maxB-g.minB+1) + g.minB
	return MultiplicationProblem(a, b)
}

func g4FormatIntComma(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func g4MultTripleExcluded(a, b int) bool {
	return (a == 346 && b == 4) ||
		(a == 408 && b == 6) ||
		(a == 2305 && b == 4) ||
		(a == 3204 && b == 3) ||
		(a == 1250 && b == 3)
}

func g4HasInteriorZero(a int) bool {
	if a >= 100 && a < 1000 {
		return (a/10)%10 == 0 && a%10 != 0
	}
	if a >= 1000 && a < 10000 {
		h := (a / 100) % 10
		t := (a / 10) % 10
		o := a % 10
		return o != 0 && (h == 0 || t == 0)
	}
	return false
}

func g4MultTripleExplanation(a, b int) string {
	total := a * b
	var parts []string
	var prods []string
	if a >= 1000 {
		th := (a / 1000) * 1000
		h := ((a / 100) % 10) * 100
		t := ((a / 10) % 10) * 10
		o := a % 10
		parts = append(parts, fmt.Sprintf("%s x %d = %s", g4FormatIntComma(th), b, g4FormatIntComma(th*b)))
		prods = append(prods, g4FormatIntComma(th*b))
		if h == 0 {
			parts = append(parts, fmt.Sprintf("0 hundreds x %d = 0", b))
		} else {
			parts = append(parts, fmt.Sprintf("%s x %d = %s", g4FormatIntComma(h), b, g4FormatIntComma(h*b)))
			prods = append(prods, g4FormatIntComma(h*b))
		}
		if t == 0 {
			parts = append(parts, fmt.Sprintf("0 tens x %d = 0", b))
		} else {
			parts = append(parts, fmt.Sprintf("%d x %d = %s", t, b, g4FormatIntComma(t*b)))
			prods = append(prods, g4FormatIntComma(t*b))
		}
		if o > 0 {
			parts = append(parts, fmt.Sprintf("%d x %d = %d", o, b, o*b))
			prods = append(prods, strconv.Itoa(o*b))
		}
	} else {
		h := (a / 100) * 100
		t := ((a / 10) % 10) * 10
		o := a % 10
		parts = append(parts, fmt.Sprintf("%d x %d = %s", h, b, g4FormatIntComma(h*b)))
		prods = append(prods, g4FormatIntComma(h*b))
		if t == 0 {
			parts = append(parts, fmt.Sprintf("0 tens x %d = 0", b))
		} else {
			parts = append(parts, fmt.Sprintf("%d x %d = %d", t, b, t*b))
			prods = append(prods, strconv.Itoa(t*b))
		}
		if o > 0 {
			parts = append(parts, fmt.Sprintf("%d x %d = %d", o, b, o*b))
			prods = append(prods, strconv.Itoa(o*b))
		}
	}
	return fmt.Sprintf("Split %s by place value and multiply each part by %d: %s. Add the partial products: %s = %s.",
		g4FormatIntComma(a), b, strings.Join(parts, "; "), strings.Join(prods, " + "), g4FormatIntComma(total))
}

func g4DrawThreeDigitFactor(wantZero bool) int {
	h := 1 + rand.Intn(9)
	o := 1 + rand.Intn(9)
	if wantZero {
		return h*100 + o
	}
	t := 1 + rand.Intn(9)
	if rand.Intn(4) == 0 {
		o = 0
	}
	return h*100 + t*10 + o
}

func g4DrawFourDigitFactor(wantZero bool) int {
	th := 1 + rand.Intn(9)
	o := 1 + rand.Intn(9)
	if wantZero {
		switch rand.Intn(3) {
		case 0: // X,0YZ
			t := 1 + rand.Intn(9)
			return th*1000 + t*10 + o
		case 1: // X,Y0Z
			h := 1 + rand.Intn(9)
			return th*1000 + h*100 + o
		default: // X,00Z
			return th*1000 + o
		}
	}
	h := 1 + rand.Intn(9)
	t := 1 + rand.Intn(9)
	if rand.Intn(4) == 0 {
		o = 0
	}
	return th*1000 + h*100 + t*10 + o
}

// grade4MultTripleProblem serves Grade 4 (4.NBT.5) 3- and 4-digit by 1-digit
// multiplication split by KP:
//   - KP 1: 3-digit x 1-digit (~40% interior zero, e.g. 308 x 6)
//   - KP 2: 4-digit x 1-digit (~40% interior zero across X,0YZ / X,Y0Z / X,00Z)
//   - KP 3: 3- and 4-digit x 1-digit equal-groups word problems with varied factor order
//   - KP 0 (Quiz/Review/Diagnostic): 40% direct 3-digit, 35% direct 4-digit and 25% word problems (~40% interior zero)
func grade4MultTripleProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		pick := rand.Intn(20)
		switch {
		case pick < 8:
			mode = 1
		case pick < 15:
			mode = 2
		default:
			mode = 3
		}
	}
	wantZero := rand.Intn(5) < 2 // 40% interior zero so focus=interior_zero always finds fresh draws
	var a, b int
	for {
		switch mode {
		case 1:
			a = g4DrawThreeDigitFactor(wantZero)
			b = 2 + rand.Intn(8) // 2..9
		case 2:
			a = g4DrawFourDigitFactor(wantZero)
			b = 2 + rand.Intn(8) // 2..9
		default:
			if rand.Intn(2) == 0 {
				a = g4DrawThreeDigitFactor(wantZero)
			} else {
				a = g4DrawFourDigitFactor(wantZero)
			}
			b = 3 + rand.Intn(6) // 3..8
		}
		if !g4MultTripleExcluded(a, b) {
			break
		}
	}
	total := a * b
	hasZero := "false"
	if g4HasInteriorZero(a) {
		hasZero = "true"
	}
	facts := map[string]string{
		"a":                 strconv.Itoa(a),
		"b":                 strconv.Itoa(b),
		"total":             strconv.Itoa(total),
		"has_interior_zero": hasZero,
	}
	expl := g4MultTripleExplanation(a, b)
	if mode == 3 {
		aStr := g4FormatIntComma(a)
		templates := []string{
			fmt.Sprintf("A ferry makes %d trips and carries %s passengers on each trip. How many passengers is that in all? (enter a number)", b, aStr),
			fmt.Sprintf("A harbor warehouse packs %s lanterns into each of %d shipping crates. How many lanterns are packed in all? (enter a number)", aStr, b),
			fmt.Sprintf("There are %d supply boats with %s meters of rope coiled on each boat. How many meters of rope are there altogether? (enter a number)", b, aStr),
			fmt.Sprintf("Each of %d observatory towers holds %s glass lenses. How many glass lenses are in all the towers? (enter a number)", b, aStr),
			fmt.Sprintf("A trail crew marks %s feet of path on each of %d days. How many feet of path did the crew mark in total? (enter a number)", aStr, b),
		}
		return generator.Problem{
			Question:    templates[rand.Intn(len(templates))],
			Answer:      strconv.Itoa(total),
			Explanation: expl,
			Facts:       facts,
			KPOrdinal:   kp,
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("What is %s × %d? (enter a number)", g4FormatIntComma(a), b),
		Answer:      strconv.Itoa(total),
		Explanation: expl,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

// MultiplicationProblem renders the same problem for an authored pair of factors.
func MultiplicationProblem(a, b int) generator.Problem {
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\times %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a*b),
		Explanation: fmt.Sprintf("%d x %d = %d", a, b, a*b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "total": strconv.Itoa(a * b)},
	}
}

type multWordGen struct{}

func (g *multWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(1, scale*2)) + 1
	b := rand.Intn(max(1, scale*2)) + 1
	items := []string{"stickers", "cards", "beads", "coins", "marbles"}
	item := items[rand.Intn(len(items))]
	return generator.Problem{
		Question:    fmt.Sprintf("You have %d bags with %d %s each. How many %s in total?", a, b, item, item),
		Answer:      fmt.Sprintf("%d", a*b),
		Explanation: fmt.Sprintf("%d x %d = %d %s", a, b, a*b, item),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "total": strconv.Itoa(a * b), "item": item},
	}
}

type divConceptGen struct{}

func (g *divConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		var groups, per, total int
		for {
			groups = rand.Intn(7) + 2 // 2..8
			per = rand.Intn(7) + 2    // 2..8
			if per == groups {
				per = (per-2+1)%7 + 2
			}
			total = groups * per
			if !(total == 24 && (groups == 6 || per == 6)) && !(total == 18 && (groups == 3 || per == 3)) {
				break
			}
		}
		grouping := false
		switch ctx.KPOrdinal {
		case 1:
			grouping = false
		case 2:
			grouping = true
		default:
			grouping = rand.Intn(2) == 1
		}
		// Mix numeric division with explicit unit-meaning discrimination so a
		// learner cannot pass by dividing blindly without knowing what the
		// quotient counts.
		askUnit := rand.Intn(2) == 1
		if askUnit {
			var qStem, ans, unit, meaning, expl string
			var opts []string
			if grouping {
				meaning = "grouping"
				unit = "rows"
				ans = fmt.Sprintf("%d rows of lights", groups)
				qStem = fmt.Sprintf("We have %d lights. We put %d lights in each row. What does %d ÷ %d = %d count?", total, per, total, per, groups)
				extraOpt := fmt.Sprintf("%d extra lights", groups)
				if rand.Intn(2) == 0 {
					extraOpt = fmt.Sprintf("%d leftover lights", groups)
				}
				totalOpt := fmt.Sprintf("%d total lights", groups)
				if rand.Intn(2) == 0 {
					totalOpt = fmt.Sprintf("%d lights in total", groups)
				}
				opts = []string{
					fmt.Sprintf("%d rows of lights", groups),
					fmt.Sprintf("%d lights per row", groups),
					extraOpt,
					totalOpt,
				}
				expl = fmt.Sprintf("We already know there are %d lights in each row, so %d ÷ %d = %d counts %d rows of lights.", per, total, per, groups, groups)
			} else {
				meaning = "sharing"
				unit = "lights per row"
				ans = fmt.Sprintf("%d lights per row", per)
				qStem = fmt.Sprintf("We have %d lights shared equally among %d rows. What does %d ÷ %d = %d count?", total, groups, total, groups, per)
				extraOpt := fmt.Sprintf("%d extra lights", per)
				if rand.Intn(2) == 0 {
					extraOpt = fmt.Sprintf("%d leftover lights", per)
				}
				totalOpt := fmt.Sprintf("%d total lights", per)
				if rand.Intn(2) == 0 {
					totalOpt = fmt.Sprintf("%d lights in total", per)
				}
				opts = []string{
					fmt.Sprintf("%d lights per row", per),
					fmt.Sprintf("%d rows of lights", per),
					extraOpt,
					totalOpt,
				}
				expl = fmt.Sprintf("We already know there are %d equal rows, so %d ÷ %d = %d counts %d lights per row.", groups, total, groups, per, per)
			}
			rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
			q := fmt.Sprintf("%s\n\nA) %s\n\nB) %s\n\nC) %s\n\nD) %s", qStem, opts[0], opts[1], opts[2], opts[3])
			return generator.Problem{
				Question:    q,
				Answer:      ans,
				Explanation: expl,
				Facts: map[string]string{
					"total":     strconv.Itoa(total),
					"groups":    strconv.Itoa(groups),
					"per_group": strconv.Itoa(per),
					"meaning":   meaning,
					"unit":      unit,
					"kind":      "unit",
				},
				KPOrdinal: ctx.KPOrdinal,
			}
		}
		if grouping {
			return generator.Problem{
				Question:    fmt.Sprintf("We have %d lights. We put %d lights in each row. How many rows do we need?", total, per),
				Answer:      strconv.Itoa(groups),
				Explanation: fmt.Sprintf("%d lights with %d lights in each row fill %d rows (%d ÷ %d = %d).", total, per, groups, total, per, groups),
				Facts: map[string]string{
					"total":     strconv.Itoa(total),
					"groups":    strconv.Itoa(groups),
					"per_group": strconv.Itoa(per),
					"meaning":   "grouping",
					"unit":      "rows",
					"kind":      "numeric",
				},
				KPOrdinal: ctx.KPOrdinal,
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("We have %d lights shared equally among %d rows. How many lights are in each row?", total, groups),
			Answer:      strconv.Itoa(per),
			Explanation: fmt.Sprintf("%d lights shared equally among %d rows give %d lights per row (%d ÷ %d = %d).", total, groups, per, total, groups, per),
			Facts: map[string]string{
				"total":     strconv.Itoa(total),
				"groups":    strconv.Itoa(groups),
				"per_group": strconv.Itoa(per),
				"meaning":   "sharing",
				"unit":      "lights per row",
				"kind":      "numeric",
			},
			KPOrdinal: ctx.KPOrdinal,
		}
	}
	a := rand.Intn(5) + 2
	b := rand.Intn(5) + 2
	total := a * b
	return generator.Problem{
		Question:    fmt.Sprintf("You have %d items. You split them into %d equal groups. How many in each group?", total, a),
		Answer:      fmt.Sprintf("%d", b),
		Explanation: fmt.Sprintf("%d / %d = %d in each group", total, a, b),
		Facts:       map[string]string{"total": strconv.Itoa(total), "groups": strconv.Itoa(a), "per_group": strconv.Itoa(b)},
	}
}

type divBasicGen struct{}

func (g *divBasicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var a, b int
	if ctx.Grade4 {
		// Grade 4: staged basic division ladder (2..6 -> 2..9 -> 3..12) avoiding 1÷1..4÷2 collapse at d=0.
		lo, hi := 2, 6
		if ctx.Difficulty >= 0.7 {
			lo, hi = 3, 12
		} else if ctx.Difficulty >= 0.4 {
			lo, hi = 2, 9
		}
		for {
			b = lo + rand.Intn(hi-lo+1)
			q := lo + rand.Intn(hi-lo+1)
			if !((b == 6 && q == 7) || (b == 7 && q == 6)) {
				a = b * q
				break
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		b = rand.Intn(max(1, scale*2)) + 1
		a = b * (rand.Intn(max(1, scale*2)) + 1)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\div %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a/b),
		Explanation: fmt.Sprintf("%d / %d = %d", a, b, a/b),
		Facts:       map[string]string{"dividend": strconv.Itoa(a), "divisor": strconv.Itoa(b), "quotient": strconv.Itoa(a / b)},
	}
}

type divRemainderGen struct{}

// The question asks for the remainder alone. It used to ask for "Q R" and
// grade it with a regex, which needs a letter between two numbers: a phone
// keypad cannot type R, so the answer box collected nothing and the report
// arrived with an empty answer. A remainder is one integer, so the numeric
// keypad is enough and this generator needs no Grade method of its own.
func (g *divRemainderGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var b, r, a int
	if ctx.Grade4 {
		// Grade 4: divisors 4..8 -> 4..9 -> 5..12 so remainder 1 stays ~22% and never spikes
		// (eliminates b=2/3 remainder-1 bias and scales cleanly with Difficulty).
		minDiv, maxDiv := 4, 8
		if ctx.Difficulty >= 0.7 {
			minDiv, maxDiv = 5, 12
		} else if ctx.Difficulty >= 0.4 {
			minDiv, maxDiv = 4, 9
		}
		for {
			b = minDiv + rand.Intn(maxDiv-minDiv+1)
			r = rand.Intn(b-1) + 1
			q := 2 + rand.Intn(8) // 2..9
			a = b*q + r
			if !((a == 23 && b == 4) || (a == 29 && b == 5)) {
				break
			}
		}
	} else {
		// Staged ladder: small divisor → larger divisor and quotient.
		divMax := 5
		if ctx.KPOrdinal == 1 {
			divMax = 5
		} else if ctx.KPOrdinal == 2 {
			divMax = 8
		} else if ctx.KPOrdinal == 3 {
			divMax = 12
		} else if ctx.Difficulty >= 0.7 {
			divMax = 12
		} else if ctx.Difficulty >= 0.45 {
			divMax = 8
		}
		b = rand.Intn(divMax-1) + 2
		r = rand.Intn(b-1) + 1
		a = b*(rand.Intn(divMax)+1) + r
	}
	return generator.Problem{
		Question:    fmt.Sprintf("What is the remainder when %d is divided by %d?", a, b),
		Answer:      strconv.Itoa(r),
		Explanation: fmt.Sprintf("%d divided by %d is %d with %d left over: %d × %d = %d, and %d − %d = %d.", a, b, a/b, r, b, a/b, (a/b)*b, a, (a/b)*b, r),
		Facts:       map[string]string{"dividend": strconv.Itoa(a), "divisor": strconv.Itoa(b), "quotient": strconv.Itoa(a / b), "remainder": strconv.Itoa(r), "used": strconv.Itoa((a / b) * b)},
	}
}

type divLongGen struct{}

func (g *divLongGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return grade4DivLongProblem(ctx.KPOrdinal)
	}
	scale := int(1 + ctx.Difficulty*5)
	b := rand.Intn(max(1, scale*2)) + 2
	q := rand.Intn(50) + 10
	a := b * q
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\div %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", q),
		Explanation: fmt.Sprintf("Given %d ÷ %d. Step 1: ask how many %ds fit in %d. Step 2: %d × %d = %d. Answer: %d", a, b, b, a, b, q, a, q),
		Facts:       map[string]string{"dividend": strconv.Itoa(a), "divisor": strconv.Itoa(b), "quotient": strconv.Itoa(q)},
	}
}

func g4DivLongExcluded(a, b int) bool {
	return (a == 536 && b == 4) ||
		(a == 428 && b == 4) ||
		(a == 2418 && b == 6) ||
		(a == 3216 && b == 4) ||
		(a == 1525 && b == 5) ||
		(a == 624 && b == 6) ||
		(a == 4028 && b == 4) ||
		(a == 539 && b == 4) ||
		(a == 2421 && b == 6) ||
		(a == 1219 && b == 4) ||
		(a == 827 && b == 4) ||
		(a == 258 && b == 6)
}

func g4HasQuotientZero(q int) bool {
	if q < 100 {
		return false
	}
	s := strconv.Itoa(q)
	return s[len(s)-1] != '0' && strings.Contains(s[1:len(s)-1], "0")
}

func g4DrawDivLongPair(fourDigit, wantZero bool) (int, int, int) {
	for tries := 0; tries < 500; tries++ {
		b := 2 + rand.Intn(8) // 2..9
		var q int
		if !fourDigit {
			if wantZero {
				maxH := 999 / (b * 100)
				if maxH < 1 {
					continue
				}
				h := 1 + rand.Intn(maxH)
				o := 1 + rand.Intn(9)
				q = h*100 + o
			} else {
				minQ := (102 + b - 1) / b
				if minQ < 21 {
					minQ = 21
				}
				maxQ := 998 / b
				if maxQ <= minQ {
					continue
				}
				q = minQ + rand.Intn(maxQ-minQ+1)
				if q%10 == 0 || g4HasQuotientZero(q) {
					continue
				}
			}
			a := b * q
			if a >= 102 && a <= 999 && !g4DivLongExcluded(a, b) {
				return a, b, q
			}
		} else {
			// Mix 3-digit quotients (leading digit < divisor, e.g. 2,418 / 6 = 403)
			// and 4-digit quotients (leading digit >= divisor, e.g. 4,028 / 4 = 1,007).
			want4Q := rand.Intn(2) == 0 && b <= 8
			if wantZero {
				if want4Q {
					maxTh := 9999 / (b * 1000)
					if maxTh < 1 {
						want4Q = false
					} else {
						th := 1 + rand.Intn(maxTh)
						o := 1 + rand.Intn(9)
						switch rand.Intn(3) {
						case 0: // th,0to
							t := 1 + rand.Intn(9)
							q = th*1000 + t*10 + o
						case 1: // th,h0o
							h := 1 + rand.Intn(9)
							q = th*1000 + h*100 + o
						default: // th,00o
							q = th*1000 + o
						}
					}
				}
				if !want4Q {
					minH := (1000 / (b * 100)) + 1
					if b*minH*100 < 1000 {
						minH++
					}
					maxH := 9
					if minH > maxH {
						continue
					}
					h := minH + rand.Intn(maxH-minH+1)
					o := 1 + rand.Intn(9)
					q = h*100 + o
				}
			} else {
				minQ := (1004 + b - 1) / b
				maxQ := 9996 / b
				if want4Q && maxQ >= 1111 {
					lo := max(minQ, 1111)
					q = lo + rand.Intn(maxQ-lo+1)
				} else {
					hi := min(maxQ, 999)
					if hi <= minQ {
						hi = maxQ
					}
					q = minQ + rand.Intn(hi-minQ+1)
				}
				if q%10 == 0 || g4HasQuotientZero(q) {
					continue
				}
			}
			a := b * q
			if a >= 1004 && a <= 9999 && !g4DivLongExcluded(a, b) {
				return a, b, q
			}
		}
	}
	if fourDigit {
		if wantZero {
			return 2121, 7, 303
		}
		return 2544, 6, 424
	}
	if wantZero {
		return 318, 3, 106
	}
	return 372, 3, 124
}

func g4DivLongExplanation(a, b, q int) string {
	var chunks []string
	var parts []string
	rem := a
	if q >= 1000 {
		th := (q / 1000) * 1000
		if th > 0 {
			used := th * b
			rem -= used
			chunks = append(chunks, fmt.Sprintf("%s groups of %d (%s), leaving %s", g4FormatIntComma(th), b, g4FormatIntComma(used), g4FormatIntComma(rem)))
			parts = append(parts, g4FormatIntComma(th))
		}
	}
	if q >= 100 {
		h := ((q / 100) % 10) * 100
		if h == 0 {
			chunks = append(chunks, fmt.Sprintf("0 hundreds (since %d is smaller than 100 groups of %d)", rem, b))
		} else {
			used := h * b
			rem -= used
			chunks = append(chunks, fmt.Sprintf("%s groups of %d (%s), leaving %s", g4FormatIntComma(h), b, g4FormatIntComma(used), g4FormatIntComma(rem)))
			parts = append(parts, g4FormatIntComma(h))
		}
	}
	t := ((q / 10) % 10) * 10
	if t == 0 && q >= 100 {
		chunks = append(chunks, fmt.Sprintf("0 tens (since %d is smaller than 10 groups of %d)", rem, b))
	} else if t > 0 {
		used := t * b
		rem -= used
		chunks = append(chunks, fmt.Sprintf("%d groups of %d (%d), leaving %d", t, b, used, rem))
		parts = append(parts, strconv.Itoa(t))
	}
	if o := q % 10; o > 0 {
		used := o * b
		rem -= used
		groupWord := "groups"
		if o == 1 {
			groupWord = "group"
		}
		chunks = append(chunks, fmt.Sprintf("%d %s of %d (%d), leaving 0", o, groupWord, b, used))
		parts = append(parts, strconv.Itoa(o))
	}
	return fmt.Sprintf("Take out place-value chunks of %d from %s: %s. Combine the quotient parts: %s = %s (check: %s x %d = %s).",
		b, g4FormatIntComma(a), strings.Join(chunks, "; "), strings.Join(parts, " + "), g4FormatIntComma(q), g4FormatIntComma(q), b, g4FormatIntComma(a))
}

func g4DrawDivLongRemainderPair(fourDigit, wantZero bool) (int, int, int, int) {
	for tries := 0; tries < 500; tries++ {
		// Use divisors 3..9 so remainders vary across 1..b-1 instead of spiking on 1.
		b := 3 + rand.Intn(7)
		var q int
		if !fourDigit {
			if wantZero {
				maxH := (999 - (b - 1)) / (b * 100)
				if maxH < 1 {
					continue
				}
				h := 1 + rand.Intn(maxH)
				o := 1 + rand.Intn(9)
				q = h*100 + o
			} else {
				minQ := (103 + b - 1) / b
				if minQ < 21 {
					minQ = 21
				}
				maxQ := (999 - (b - 1)) / b
				if maxQ <= minQ {
					continue
				}
				q = minQ + rand.Intn(maxQ-minQ+1)
				if q%10 == 0 || g4HasQuotientZero(q) {
					continue
				}
			}
			r := 1 + rand.Intn(b-1)
			a := b*q + r
			if a >= 103 && a <= 999 && !g4DivLongExcluded(a, b) {
				return a, b, q, r
			}
		} else {
			want4Q := rand.Intn(2) == 0 && b <= 8
			if wantZero {
				if want4Q {
					maxTh := (9999 - (b - 1)) / (b * 1000)
					if maxTh < 1 {
						want4Q = false
					} else {
						th := 1 + rand.Intn(maxTh)
						o := 1 + rand.Intn(9)
						switch rand.Intn(3) {
						case 0:
							t := 1 + rand.Intn(9)
							q = th*1000 + t*10 + o
						case 1:
							h := 1 + rand.Intn(9)
							q = th*1000 + h*100 + o
						default:
							q = th*1000 + o
						}
					}
				}
				if !want4Q {
					minH := (1000 / (b * 100)) + 1
					if b*minH*100 < 1000 {
						minH++
					}
					if minH > 9 {
						continue
					}
					h := minH + rand.Intn(9-minH+1)
					o := 1 + rand.Intn(9)
					q = h*100 + o
				}
			} else {
				minQ := (1005 + b - 1) / b
				maxQ := (9999 - (b - 1)) / b
				if want4Q && maxQ >= 1111 {
					lo := max(minQ, 1111)
					q = lo + rand.Intn(maxQ-lo+1)
				} else {
					hi := min(maxQ, 999)
					if hi <= minQ {
						hi = maxQ
					}
					q = minQ + rand.Intn(hi-minQ+1)
				}
				if q%10 == 0 || g4HasQuotientZero(q) {
					continue
				}
			}
			r := 1 + rand.Intn(b-1)
			a := b*q + r
			if a >= 1005 && a <= 9999 && !g4DivLongExcluded(a, b) {
				return a, b, q, r
			}
		}
	}
	if fourDigit {
		if wantZero {
			return 2124, 7, 303, 3
		}
		return 2549, 6, 424, 5
	}
	if wantZero {
		return 419, 4, 104, 3
	}
	return 377, 3, 125, 2
}

func g4DivLongRemainderExplanation(a, b, q, r int) string {
	var chunks []string
	var parts []string
	rem := a
	if q >= 1000 {
		th := (q / 1000) * 1000
		if th > 0 {
			used := th * b
			rem -= used
			chunks = append(chunks, fmt.Sprintf("%s groups of %d (%s), leaving %s", g4FormatIntComma(th), b, g4FormatIntComma(used), g4FormatIntComma(rem)))
			parts = append(parts, g4FormatIntComma(th))
		}
	}
	if q >= 100 {
		h := ((q / 100) % 10) * 100
		if h == 0 {
			chunks = append(chunks, fmt.Sprintf("0 hundreds (since %d is smaller than 100 groups of %d)", rem, b))
		} else {
			used := h * b
			rem -= used
			chunks = append(chunks, fmt.Sprintf("%s groups of %d (%s), leaving %s", g4FormatIntComma(h), b, g4FormatIntComma(used), g4FormatIntComma(rem)))
			parts = append(parts, g4FormatIntComma(h))
		}
	}
	t := ((q / 10) % 10) * 10
	if t == 0 && q >= 100 {
		chunks = append(chunks, fmt.Sprintf("0 tens (since %d is smaller than 10 groups of %d)", rem, b))
	} else if t > 0 {
		used := t * b
		rem -= used
		chunks = append(chunks, fmt.Sprintf("%d groups of %d (%d), leaving %d", t, b, used, rem))
		parts = append(parts, strconv.Itoa(t))
	}
	if o := q % 10; o > 0 {
		used := o * b
		rem -= used
		groupWord := "groups"
		if o == 1 {
			groupWord = "group"
		}
		chunks = append(chunks, fmt.Sprintf("%d %s of %d (%d), leaving %d", o, groupWord, b, used, rem))
		parts = append(parts, strconv.Itoa(o))
	}
	return fmt.Sprintf("Take out place-value chunks of %d from %s: %s. Because %d is smaller than %d, %d is the remainder. Combine the quotient parts: %s = %s, giving %s R %d (check: %s x %d + %d = %s).",
		b, g4FormatIntComma(a), strings.Join(chunks, "; "), r, b, r, strings.Join(parts, " + "), g4FormatIntComma(q), g4FormatIntComma(q), r, g4FormatIntComma(q), b, r, g4FormatIntComma(a))
}

func grade4DivLongProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 4 {
		// KP 0 mixes 25% 3-digit exact, 25% 4-digit exact, 20% word problems and 30% remainders.
		pick := rand.Intn(20)
		switch {
		case pick < 5:
			mode = 1
		case pick < 10:
			mode = 2
		case pick < 14:
			mode = 3
		default:
			mode = 4
		}
	}
	wantZero := rand.Intn(5) < 2 // 40% interior zero in quotient
	if mode == 4 {
		fourDigit := rand.Intn(2) == 0
		a, b, q, r := g4DrawDivLongRemainderPair(fourDigit, wantZero)
		hasZero := "false"
		if g4HasQuotientZero(q) {
			hasZero = "true"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Divide %s by %d. Write the quotient and remainder using the letter R.", g4FormatIntComma(a), b),
			Answer:      fmt.Sprintf("%d R %d", q, r),
			Explanation: g4DivLongRemainderExplanation(a, b, q, r),
			Facts: map[string]string{
				"dividend":          strconv.Itoa(a),
				"divisor":           strconv.Itoa(b),
				"quotient":          strconv.Itoa(q),
				"remainder":         strconv.Itoa(r),
				"has_quotient_zero": hasZero,
				"has_remainder":     "true",
			},
			KPOrdinal: kp,
		}
	}
	fourDigit := mode == 2 || (mode == 3 && rand.Intn(2) == 0)
	a, b, q := g4DrawDivLongPair(fourDigit, wantZero)
	hasZero := "false"
	if g4HasQuotientZero(q) {
		hasZero = "true"
	}
	facts := map[string]string{
		"dividend":          strconv.Itoa(a),
		"divisor":           strconv.Itoa(b),
		"quotient":          strconv.Itoa(q),
		"has_quotient_zero": hasZero,
	}
	expl := g4DivLongExplanation(a, b, q)
	if mode == 3 {
		aStr := g4FormatIntComma(a)
		templates := []string{
			fmt.Sprintf("A ferry depot splits %s life jackets equally across %d boats. How many life jackets go on each boat? (enter a number)", aStr, b),
			fmt.Sprintf("Across %d lighthouse shelves, a keeper arranges %s glass bulbs equally. How many bulbs sit on each shelf? (enter a number)", b, aStr),
			fmt.Sprintf("A trail team packs %s trail markers into bags of %d markers each. How many full bags can the team make? (enter a number)", aStr, b),
			fmt.Sprintf("There are %d equal crates holding %s lantern batteries in total. How many batteries are in each crate? (enter a number)", b, aStr),
			fmt.Sprintf("A shipyard divides %s feet of rope into %d equal coils. How many feet long is each coil? (enter a number)", aStr, b),
		}
		return generator.Problem{
			Question:    templates[rand.Intn(len(templates))],
			Answer:      strconv.Itoa(q),
			Explanation: expl,
			Facts:       facts,
			KPOrdinal:   kp,
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("What is %s ÷ %d? (enter a number)", g4FormatIntComma(a), b),
		Answer:      strconv.Itoa(q),
		Explanation: expl,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

type divWordGen struct{}

func (g *divWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	b := rand.Intn(max(1, scale*2)) + 2
	q := rand.Intn(12) + 1
	a := b * q
	items := []string{"cookies", "cards", "pencils", "marbles", "coins"}
	item := items[rand.Intn(len(items))]
	people := []string{"friends", "classmates", "teammates", "siblings"}
	person := people[rand.Intn(len(people))]
	return generator.Problem{
		Question:    fmt.Sprintf("You have %d %s shared equally among %d %s. How many does each person get?", a, item, b, person),
		Answer:      fmt.Sprintf("%d", q),
		Explanation: fmt.Sprintf("%d / %d = %d %s per person", a, b, q, item),
		Facts:       map[string]string{"total": strconv.Itoa(a), "people": strconv.Itoa(b), "quotient": strconv.Itoa(q), "item": item, "person": person},
	}
}

type factorFindGen struct{}

func parseFactorSet(s string) map[int]bool {
	out := make(map[int]bool)
	parts := strings.Split(s, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out[n] = true
	}
	return out
}

func (g *factorFindGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return grade4FactorFindProblem(ctx.KPOrdinal, ctx.RetryFocus)
	}
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(max(10, scale*10)) + 10
	var factors []int
	for i := 1; i <= n; i++ {
		if n%i == 0 {
			factors = append(factors, i)
		}
	}
	fStr := make([]string, len(factors))
	for i, f := range factors {
		fStr[i] = strconv.Itoa(f)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("List all factors of %d. Answer with numbers separated by commas.", n),
		Answer:      strings.Join(fStr, ","),
		Explanation: fmt.Sprintf("Factors of %d: %v", n, factors),
		Facts:       map[string]string{"n": strconv.Itoa(n), "factors": strings.Join(fStr, ", ")},
	}
}

func (g *factorFindGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Numbers separated by commas, e.g. 1, 2, 4, 8", InputMode: "text"}
}

func (g *factorFindGen) Grade(expected, answer string) grader.Result {
	eSet := parseFactorSet(expected)
	aSet := parseFactorSet(answer)
	if eSet == nil || aSet == nil {
		return grader.Result{Correct: false, Score: 0, Feedback: "Enter factors separated by commas, e.g. 1,2,3,6"}
	}
	if len(eSet) != len(aSet) {
		return grader.Result{Correct: false, Score: 0, Feedback: "Incorrect number of factors"}
	}
	for k := range eSet {
		if !aSet[k] {
			return grader.Result{Correct: false, Score: 0, Feedback: "Incorrect"}
		}
	}
	return grader.Result{Correct: true, Score: 1}
}

type primeGen struct{}

func (g *primeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return grade4PrimeProblem(ctx.KPOrdinal)
	}
	return primeProblem()
}

type primeFactGen struct{}

func (g *primeFactGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	n := rand.Intn(scale*20) + 2
	factors := primeFactors(n)
	fStr := make([]string, len(factors))
	for i, f := range factors {
		fStr[i] = strconv.Itoa(f)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Find the prime factorization of %d. Enter the factors separated by commas, smallest first.", n),
		Answer:      strings.Join(fStr, ","),
		Explanation: fmt.Sprintf("%d = %s", n, strings.Join(fStr, " x ")),
		Facts:       map[string]string{"n": strconv.Itoa(n), "factors": strings.Join(fStr, " × ")},
	}
}

func primeFactors(n int) []int {
	var f []int
	for i := 2; i*i <= n; i++ {
		for n%i == 0 {
			f = append(f, i)
			n /= i
		}
	}
	if n > 1 {
		f = append(f, n)
	}
	return f
}

type gcfGen struct{}

func (g *gcfGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	upper := max(20, scale*10)
	a := rand.Intn(upper-9) + 10
	b := rand.Intn(upper-9) + 10
	// Reported 434 and 435: uniform draws landed on pairs of primes (25 and 19,
	// 22 and 17) twice in a row, so the answer was 1 and the learner was not
	// finding a factor at all. Retry until the pair shares one and is not the
	// same number twice.
	for tries := 0; tries < 100 && (a == b || mathutil.GCD(a, b) == 1); tries++ {
		a = rand.Intn(upper-9) + 10
		b = rand.Intn(upper-9) + 10
	}
	if a == b || mathutil.GCD(a, b) == 1 {
		// Unreachable with the retry above; keep the invariant anyway.
		b = 2 * a
	}
	result := mathutil.GCD(a, b)
	return generator.Problem{
		Question:    fmt.Sprintf("Find the GCF of %d and %d.", a, b),
		Answer:      fmt.Sprintf("%d", result),
		Explanation: fmt.Sprintf("GCF(%d, %d) = %d", a, b, result),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "gcd": strconv.Itoa(result)},
	}
}

type lcmGen struct{}

func (g *lcmGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(max(4, scale*4)) + 2
	b := rand.Intn(max(4, scale*4)) + 2
	l := a * b / mathutil.GCD(a, b)
	return generator.Problem{
		Question:    fmt.Sprintf("Find the LCM of %d and %d.", a, b),
		Answer:      fmt.Sprintf("%d", l),
		Explanation: fmt.Sprintf("LCM(%d, %d) = %d", a, b, l),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "lcm": strconv.Itoa(l), "gcd": strconv.Itoa(mathutil.GCD(a, b))},
	}
}

type compositeGen struct{}

func (g *compositeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return grade4CompositeProblem(ctx.KPOrdinal)
	}
	return compositeProblem()
}

type expConceptGen struct{}

func (g *expConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Difficulty still sets the size of the base, but the exponent reaches 5 so
	// that equal bases are not the only thing separating two draws.
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(3+scale*2) + 2
	exp := rand.Intn(4) + 2
	return generator.Problem{
		Question:    fmt.Sprintf("What is the value of \\(%d^{%d}\\)?", base, exp),
		Answer:      fmt.Sprintf("%d", mathutil.IntPow(base, exp)),
		Explanation: fmt.Sprintf("\\(%d^{%d} = %s = %d\\)", base, exp, strings.Repeat(fmt.Sprintf("%d \\times ", base), exp-1)+fmt.Sprintf("%d", base), mathutil.IntPow(base, exp)),
		Facts:       map[string]string{"base": strconv.Itoa(base), "exp": strconv.Itoa(exp), "value": strconv.Itoa(mathutil.IntPow(base, exp))},
	}
}

type expEvalGen struct{}

func (g *expEvalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(max(1, scale*2)) + 2
	exp := rand.Intn(max(1, scale)) + 1
	if ctx.Difficulty > 0.5 {
		exp = rand.Intn(max(1, scale)) + 3
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d^{%d} =\\) ?", base, exp),
		Answer:      fmt.Sprintf("%d", mathutil.IntPow(base, exp)),
		Explanation: fmt.Sprintf("\\(%d^{%d} = %d\\)", base, exp, mathutil.IntPow(base, exp)),
		Facts:       map[string]string{"base": strconv.Itoa(base), "exp": strconv.Itoa(exp), "value": strconv.Itoa(mathutil.IntPow(base, exp))},
	}
}

type expProductRuleGen struct{}

func (g *expProductRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(max(3, scale*2)) + 2
	e1 := rand.Intn(max(3, scale*2)) + 1
	e2 := rand.Intn(max(3, scale*2)) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Simplify: \\(%d^{%d} \\times %d^{%d}\\)", base, e1, base, e2),
		Answer:      fmt.Sprintf("%d^%d", base, e1+e2),
		Explanation: fmt.Sprintf("\\(%d^{%d} \\times %d^{%d} = %d^{%d+%d} = %d^{%d}\\)", base, e1, base, e2, base, e1, e2, base, e1+e2),
		Facts:       map[string]string{"base": strconv.Itoa(base), "e1": strconv.Itoa(e1), "e2": strconv.Itoa(e2), "sum_exp": strconv.Itoa(e1 + e2)},
	}
}

type expQuotientRuleGen struct{}

func (g *expQuotientRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(max(3, scale*2)) + 2
	e1 := rand.Intn(max(3, scale*2)) + 3
	e2 := rand.Intn(max(2, scale/2+1)) + 1
	if e2 >= e1 {
		e1 = e2 + 1
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Simplify: \\(\\frac{%d^{%d}}{%d^{%d}}\\)", base, e1, base, e2),
		Answer:      fmt.Sprintf("%d^%d", base, e1-e2),
		Explanation: fmt.Sprintf("\\(\\frac{%d^{%d}}{%d^{%d}} = %d^{%d-%d} = %d^{%d}\\)", base, e1, base, e2, base, e1, e2, base, e1-e2),
		Facts:       map[string]string{"base": strconv.Itoa(base), "e1": strconv.Itoa(e1), "e2": strconv.Itoa(e2), "diff_exp": strconv.Itoa(e1 - e2)},
	}
}

type expPowerRuleGen struct{}

func (g *expPowerRuleGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	base := rand.Intn(max(3, scale*2)) + 2
	e1 := rand.Intn(max(3, scale*2)) + 1
	e2 := rand.Intn(max(3, scale*2)) + 1
	return generator.Problem{
		Question:    fmt.Sprintf("Simplify: \\((%d^{%d})^{%d}\\)", base, e1, e2),
		Answer:      fmt.Sprintf("%d^%d", base, e1*e2),
		Explanation: fmt.Sprintf("\\((%d^{%d})^{%d} = %d^{%d \\times %d} = %d^{%d}\\)", base, e1, e2, base, e1, e2, base, e1*e2),
		Facts:       map[string]string{"base": strconv.Itoa(base), "e1": strconv.Itoa(e1), "e2": strconv.Itoa(e2), "prod_exp": strconv.Itoa(e1 * e2)},
	}
}

type sqrtPerfectGen struct{}

func (g *sqrtPerfectGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	r := rand.Intn(max(1, scale*2)) + 1
	if ctx.Difficulty > 0.5 {
		r = rand.Intn(20) + 1
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\sqrt{%d} =\\) ?", r*r),
		Answer:      fmt.Sprintf("%d", r),
		Explanation: fmt.Sprintf("\\(\\sqrt{%d} = %d\\) because \\(%d \\times %d = %d\\)", r*r, r, r, r, r*r),
		Facts:       map[string]string{"r": strconv.Itoa(r), "radicand": strconv.Itoa(r * r)},
	}
}

type sqrtSimplifyGen struct{}

// The answer is a coefficient and a radical, e.g. 5 sqrt(2). A numeric keypad
// cannot produce it, which is what the two "formatting" reports were about.
func (g *sqrtSimplifyGen) AnswerFormat() generator.AnswerFormat {
	return generator.AnswerFormat{Hint: "Coefficient and radical, e.g. 5 sqrt(2)", InputMode: "text"}
}

var sqrtPartsRe = regexp.MustCompile(`^(-?\d*)sqrt\(?(\d+)\)?$`)

// sqrtParts reads the forms a learner actually writes: "5 sqrt(2)",
// "5sqrt(2)", "5√2", "5\sqrt{2}" and "sqrt(2)". The grader used to require
// exactly "a sqrt(b)", so a learner who computed a perfect square and typed the
// integer, 12 for sqrt(144), was told they were wrong (reports 138 and 221).
func sqrtParts(s string) (coef, rad int, ok bool) {
	v := strings.ToLower(strings.TrimSpace(s))
	v = strings.NewReplacer("\\", "", "{", "", "}", "", " ", "", "\u221a", "sqrt").Replace(v)
	// MathLive writes a radical as sqrt() while the radicand is being typed, so
	// a learner who tapped the radical template and then the digits submitted
	// "3sqrt()2" and was told their answer was malformed (report 233).
	v = strings.ReplaceAll(v, "sqrt()", "sqrt")
	m := sqrtPartsRe.FindStringSubmatch(v)
	if m == nil {
		return 0, 0, false
	}
	coef = 1
	if m[1] != "" && m[1] != "-" {
		parsed, err := strconv.Atoi(m[1])
		if err != nil {
			return 0, 0, false
		}
		coef = parsed
	} else if m[1] == "-" {
		coef = -1
	}
	rad, err := strconv.Atoi(m[2])
	if err != nil || rad < 2 {
		return 0, 0, false
	}
	return coef, rad, true
}

// squareFreeFactors are the radicands this generator may leave inside the
// radical. Every one is square-free, so the answer cannot be simplified
// further. Before this the remainder was drawn at random, so sqrt(100) was
// served with the answer "5 sqrt(4)": not simplified, and 10, the value a
// learner computes, was rejected as unparseable.
var squareFreeFactors = []int{2, 3, 5, 6, 7, 10, 11, 13}

func (g *sqrtSimplifyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	perfects := []int{2, 3, 4, 5, 6}
	square := perfects[rand.Intn(len(perfects))]
	pool := minInt(len(squareFreeFactors), 2+scale)
	b := squareFreeFactors[rand.Intn(pool)]
	n := square * square * b
	return generator.Problem{
		Question:    fmt.Sprintf("Simplify: \\(\\sqrt{%d}\\)", n),
		Answer:      fmt.Sprintf("%d sqrt(%d)", square, b),
		Explanation: fmt.Sprintf("\\(\\sqrt{%d} = \\sqrt{%d \\times %d} = \\sqrt{%d} \\times \\sqrt{%d} = %d \\sqrt{%d}\\)", n, square*square, b, square*square, b, square, b),
		Facts:       map[string]string{"n": strconv.Itoa(n), "square": strconv.Itoa(square), "b": strconv.Itoa(b)},
	}
}

func (g *sqrtSimplifyGen) Grade(expected, answer string) grader.Result {
	eCoef, eRad, eOK := sqrtParts(expected)
	aCoef, aRad, aOK := sqrtParts(answer)
	if !eOK || !aOK {
		return grader.Result{Correct: false, Score: 0, Feedback: "Expected format: a sqrt(b) (e.g. 3 sqrt(2))"}
	}
	if eCoef == aCoef && eRad == aRad {
		return grader.Result{Correct: true, Score: 1}
	}
	return grader.Result{Correct: false, Score: 0, Feedback: "Incorrect"}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type negNumberLineGen struct{}

func (g *negNumberLineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// At difficulty 0.4 the old range held only five non-zero prompts, so the
	// next question repeated the one before it. A wider band keeps the
	// arithmetic trivial while giving the feed room.
	scale := int(3 + ctx.Difficulty*9)
	a := rand.Intn(2*scale+1) - scale
	// 0 is its own opposite, trivial and confusing; use a non-zero value.
	if a == 0 {
		a = 1
	}
	return generator.Problem{
		Question:    fmt.Sprintf("What is the opposite of %d?", a),
		Answer:      fmt.Sprintf("%d", -a),
		Explanation: fmt.Sprintf("The opposite of %d is %d.", a, -a),
		Facts:       map[string]string{"a": strconv.Itoa(a), "opposite": strconv.Itoa(-a)},
	}
}

type negAddSubGen struct{}

func (g *negAddSubGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	if ctx.KPOrdinal == 1 {
		scale = 1
	} else if ctx.KPOrdinal == 2 {
		scale = 3
	} else if ctx.KPOrdinal == 3 {
		scale = 5
	}
	a := rand.Intn(scale*4) - scale*2
	b := rand.Intn(scale*2) - scale
	facts := map[string]string{
		"a":     strconv.Itoa(a),
		"b":     strconv.Itoa(b),
		"sum":   strconv.Itoa(a + b),
		"b_neg": strconv.Itoa(-b),
	}
	switch {
	case b < 0:
		facts["neg_size"] = strconv.Itoa(-b)
	case b > 0:
		facts["pos_b"] = strconv.Itoa(b)
	default:
		facts["zero_b"] = "0"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d + (%d) = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a+b),
		Explanation: fmt.Sprintf("%d + (%d) = %d", a, b, a+b),
		Facts:       facts,
	}
}

type negMultDivGen struct{}

func (g *negMultDivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	a := rand.Intn(scale*2) - scale
	if a == 0 {
		a = 1
	}
	b := rand.Intn(scale*2) - scale
	if b == 0 {
		b = -1
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\times %d = ?\\)", a, b),
		Answer:      fmt.Sprintf("%d", a*b),
		Explanation: fmt.Sprintf("(%d) x (%d) = %d", a, b, a*b),
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "product": strconv.Itoa(a * b)},
	}
}

type orderOpsGen struct {
	parens    bool
	exponents bool
}

func (g *orderOpsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 && !g.parens && !g.exponents {
		return grade4OrderOpsBasicProblem(ctx.KPOrdinal)
	}
	scale := int(1 + ctx.Difficulty*5)
	if ctx.KPOrdinal == 1 {
		scale = 1
	} else if ctx.KPOrdinal == 2 {
		scale = 3
	} else if ctx.KPOrdinal == 3 {
		scale = 5
	}
	a := rand.Intn(scale*2) + 1
	b := rand.Intn(scale*2) + 1
	// A multiplier of 1 makes the multiplication disappear: "2 + (1)^3 x 1"
	// and "(1 + 1) x 1" were both reported. Start at 2.
	c := rand.Intn(max(2, scale+1)) + 2
	var q string
	var result int
	// e and shape are hoisted so one authored schema can cover all three
	// shapes; e is 0 when the drawn expression has no power in it.
	e := 0
	shape := "flat"
	if !g.parens && !g.exponents {
		// 3 + 4 x 2
		q = fmt.Sprintf("%d + %d \\times %d", a, b, c)
		result = a + b*c
	} else if g.parens && !g.exponents {
		shape = "brackets"
		// (1 + 1) x 1 was reported as a primitive question repeated for a
		// whole mastery set; keep both addends above 1 so the parentheses do
		// real work.
		a = rand.Intn(scale*2) + 2
		b = rand.Intn(scale*2) + 2
		q = fmt.Sprintf("(%d + %d) \\times %d", a, b, c)
		result = (a + b) * c
	} else {
		shape = "nested"
		e = rand.Intn(3) + 2
		// Both the base and the multiplier were allowed to be 1, so the
		// exponent and the multiplication both did nothing: 2 + (1)^3 x 1.
		b = rand.Intn(max(1, scale)) + 2
		q = fmt.Sprintf("%d + (%d)^%d \\times %d", a, b, e, c)
		result = a + mathutil.IntPow(b, e)*c
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Evaluate: \\(%s\\)", q),
		Answer:      fmt.Sprintf("%d", result),
		Explanation: fmt.Sprintf("%s = %d (PEMDAS)", q, result),
		Facts:       map[string]string{"q": q, "result": strconv.Itoa(result), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "e": strconv.Itoa(e), "shape": shape},
	}
}

type decIntroGen struct{}

func generateGrade4DecIntroKP2(retryFocus string) generator.Problem {
	branch := rand.Intn(3)
	switch retryFocus {
	case "dec_line_tenths", "dec_line_tenths_nonzero":
		branch = 0
	case "dec_line_hundredths", "dec_line_hundredths_nonzero":
		branch = 1
	case "dec_count_hundredths", "dec_count_tenths":
		branch = 2
	}
	switch branch {
	case 0:
		// Tenths number line (0 to 1 or whole to whole+1), excluding worked 0.7.
		var whole, t int
		for {
			if retryFocus == "dec_line_tenths_nonzero" {
				whole = 1 + rand.Intn(4)
			} else {
				whole = 0
				if rand.Intn(2) == 1 {
					whole = 1 + rand.Intn(4)
				}
			}
			t = 1 + rand.Intn(9)
			if !(whole == 0 && t == 7) {
				break
			}
		}
		ans := fmt.Sprintf("%d.%d", whole, t)
		return generator.Problem{
			Question:    fmt.Sprintf("A number line from %d to %d is split into 10 equal tenths. Which decimal sits at tick %d past %d?", whole, whole+1, t, whole),
			Answer:      ans,
			Explanation: fmt.Sprintf("Each tick between %d and %d is 1/10 (0.1). Counting %s past %d lands at %s.", whole, whole+1, g4Plural(t, "tenth", "tenths"), whole, ans),
			Facts:       map[string]string{"kind": "number_line_tenths", "whole": strconv.Itoa(whole), "tenths": strconv.Itoa(t)},
			KPOrdinal:   2,
		}
	case 1:
		// Hundredths number line between consecutive tenths, excluding worked 0.65.
		var whole, t, h int
		for {
			whole = 0
			if rand.Intn(3) == 0 {
				whole = 1 + rand.Intn(3)
			}
			t = rand.Intn(9) // 0..8 so next tenth is t+1 <= 9
			h = 1 + rand.Intn(9)
			if retryFocus == "dec_line_hundredths_nonzero" && whole == 0 && t == 0 {
				continue
			}
			if !(whole == 0 && t == 6 && h == 5) {
				break
			}
		}
		ans := fmt.Sprintf("%d.%d%d", whole, t, h)
		return generator.Problem{
			Question:    fmt.Sprintf("A number line from %d.%d to %d.%d is split into 10 equal hundredths steps. Which decimal sits %s past %d.%d?", whole, t, whole, t+1, g4Plural(h, "step", "steps"), whole, t),
			Answer:      ans,
			Explanation: fmt.Sprintf("Each step between %d.%d (%d.%d0) and %d.%d (%d.%d0) is 1/100 (0.01). Moving %s past %d.%d0 lands at %s.", whole, t, whole, t, whole, t+1, whole, t+1, g4Plural(h, "hundredth", "hundredths"), whole, t, ans),
			Facts:       map[string]string{"kind": "number_line_hundredths", "whole": strconv.Itoa(whole), "tenths": strconv.Itoa(t), "hundredths": strconv.Itoa(h)},
			KPOrdinal:   2,
		}
	default:
		// Place-value equivalence between tenths and hundredths, excluding worked 0.6 = 0.60.
		t := 1 + rand.Intn(9)
		for t == 1 || t == 6 || t == 7 {
			t = 1 + rand.Intn(9)
		}
		wantHundredths := rand.Intn(2) == 0
		if retryFocus == "dec_count_hundredths" {
			wantHundredths = true
		} else if retryFocus == "dec_count_tenths" {
			wantHundredths = false
		}
		if wantHundredths {
			return generator.Problem{
				Question:    fmt.Sprintf("How many hundredths equal 0.%d? (enter a number)", t),
				Answer:      strconv.Itoa(t * 10),
				Explanation: fmt.Sprintf("Each tenth equals 10 hundredths, so 0.%d = %d/10 = %d/100 = 0.%d0, which is %d hundredths.", t, t, t*10, t, t*10),
				Facts:       map[string]string{"kind": "equiv_hundredths", "tenths": strconv.Itoa(t), "hundredths": strconv.Itoa(t * 10)},
				KPOrdinal:   2,
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("How many tenths equal 0.%d0? (enter a number)", t),
			Answer:      strconv.Itoa(t),
			Explanation: fmt.Sprintf("Every 10 hundredths make 1 tenth, so 0.%d0 = %d/100 = %d/10 = 0.%d, which is %s.", t, t*10, t, t, g4Plural(t, "tenth", "tenths")),
			Facts:       map[string]string{"kind": "equiv_tenths", "tenths": strconv.Itoa(t), "hundredths": strconv.Itoa(t * 10)},
			KPOrdinal:   2,
		}
	}
}

func generateGrade4DecIntro(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 2 {
		if rand.Intn(10) < 6 {
			kp = 1
		} else {
			kp = 2
		}
	}
	if kp == 2 {
		return generateGrade4DecIntroKP2(ctx.RetryFocus)
	}

	// KP 1: Bidirectional tenths/hundredths conversions across decimals < 1 and >= 1.
	drawFracPart := func(avoidWorkedSubOne bool) (num, den int, decPart string) {
		for {
			roll := rand.Intn(10)
			switch {
			case roll < 4:
				t := 1 + rand.Intn(9)
				num, den, decPart = t, 10, strconv.Itoa(t)
			case roll < 7:
				h := 1 + rand.Intn(9)
				num, den, decPart = h, 100, fmt.Sprintf("0%d", h)
			default:
				h := 11 + rand.Intn(89)
				if h%10 == 0 {
					h++
				}
				num, den, decPart = h, 100, fmt.Sprintf("%02d", h)
			}
			if avoidWorkedSubOne && ((den == 10 && (num == 1 || num == 3 || num == 6 || num == 7)) || (den == 100 && (num == 1 || num == 7 || num == 43))) {
				continue
			}
			return num, den, decPart
		}
	}

	kp1Branch := rand.Intn(4)
	switch ctx.RetryFocus {
	case "dec_write_decimal":
		kp1Branch = 1 + rand.Intn(2)
	case "dec_write_fraction":
		kp1Branch = rand.Intn(2) * 3
	}
	switch kp1Branch {
	case 0:
		// Decimal < 1 -> fraction (excluding worked 0.1, 0.01, 0.3, 0.07, 0.43, 0.6, 0.7).
		num, den, decPart := drawFracPart(true)
		unitPhrase := g4Plural(num, "tenth", "tenths")
		if den == 100 {
			unitPhrase = g4Plural(num, "hundredth", "hundredths")
		}
		expl := fmt.Sprintf("There are 0 wholes and %s, so 0.%s = %d/%d.", unitPhrase, decPart, num, den)
		if den == 100 && num < 10 {
			expl = fmt.Sprintf("The 0 in the tenths place means 0 tenths and %s, so 0.%s = %d/100 (not %d/10).", unitPhrase, decPart, num, num)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Write 0.%s as a fraction.", decPart),
			Answer:      fmt.Sprintf("%d/%d", num, den),
			Explanation: expl,
			Facts:       map[string]string{"kind": "dec_to_frac", "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
			KPOrdinal:   1,
		}
	case 1:
		// Fraction < 1 -> decimal (excluding worked 1/10, 1/100, 3/10, 7/100, 43/100, 6/10, 7/10).
		num, den, decPart := drawFracPart(true)
		expl := fmt.Sprintf("%d/%d has 0 wholes and %s, so it is written 0.%s.", num, den, g4Plural(num, "tenth", "tenths"), decPart)
		if den == 100 {
			expl = fmt.Sprintf("%d/100 is %s (%s and %s), so it is written 0.%s.", num, g4Plural(num, "hundredth", "hundredths"), g4Plural(num/10, "tenth", "tenths"), g4Plural(num%10, "hundredth", "hundredths"), decPart)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Write \\(\\frac{%d}{%d}\\) as a decimal.", num, den),
			Answer:      fmt.Sprintf("0.%s", decPart),
			Explanation: expl,
			Facts:       map[string]string{"kind": "frac_to_dec", "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
			KPOrdinal:   1,
		}
	case 2:
		// Mixed number -> decimal (excluding worked 2.3, 2.37, 2.07).
		ones := 1 + rand.Intn(5)
		num, den, decPart := drawFracPart(false)
		for ones == 2 && ((den == 10 && num == 3) || (den == 100 && (num == 37 || num == 7))) {
			ones = 1 + rand.Intn(5)
		}
		expl := fmt.Sprintf("Keep the whole number %d before the decimal point and write %d/%d as .%s: %d %d/%d = %d.%s.", ones, num, den, decPart, ones, num, den, ones, decPart)
		return generator.Problem{
			Question:    fmt.Sprintf("Write \\(%d \\frac{%d}{%d}\\) as a decimal.", ones, num, den),
			Answer:      fmt.Sprintf("%d.%s", ones, decPart),
			Explanation: expl,
			Facts:       map[string]string{"kind": "mixed_to_dec", "ones": strconv.Itoa(ones), "num": strconv.Itoa(num), "den": strconv.Itoa(den)},
			KPOrdinal:   1,
		}
	default:
		// Decimal >= 1 -> mixed number (excluding worked 2.3, 2.37, 2.07).
		ones := 1 + rand.Intn(5)
		num, den, decPart := drawFracPart(false)
		for ones == 2 && ((den == 10 && num == 3) || (den == 100 && (num == 37 || num == 7))) {
			ones = 1 + rand.Intn(5)
		}
		place := "tenths"
		if den == 100 {
			place = "hundredths"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Write %d.%s as a mixed number.", ones, decPart),
			Answer:      fmt.Sprintf("%d %d/%d", ones, num, den),
			Explanation: fmt.Sprintf("Keep the whole number %d. Write the part after the point over %d to show %s. %d.%s = %d %d/%d.", ones, den, place, ones, decPart, ones, num, den),
			Facts:       map[string]string{"kind": "dec_to_mixed", "ones": strconv.Itoa(ones), place: strconv.Itoa(num)},
			KPOrdinal:   1,
		}
	}
}

func (g *decIntroGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return generateGrade4DecIntro(ctx)
	}
	scale := int(1 + ctx.Difficulty*5)
	ones := rand.Intn(max(1, scale)) + 1
	// Tenths digit is never zero: a mixed number needs a real fractional
	// part ("Write 2.0 as a mixed number" with answer "2 0/10" is degenerate).
	tenths := rand.Intn(max(1, scale*2)) + 1
	if tenths > 9 {
		tenths = 9
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Write %d.%d as a mixed number.", ones, tenths),
		Answer:      fmt.Sprintf("%d %d/10", ones, tenths),
		Explanation: fmt.Sprintf("\\(%d.%d = %d\\ \\text{and}\\ \\frac{%d}{10}\\)", ones, tenths, ones, tenths),
		Facts:       map[string]string{"ones": strconv.Itoa(ones), "tenths": strconv.Itoa(tenths)},
	}
}
