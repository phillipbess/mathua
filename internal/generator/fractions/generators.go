package fractions

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

func Register(reg *generator.Registry) {
	reg.Register("frac.basics.concept", &fracConceptGen{})
	reg.Register("frac.basics.parts", &fracPartsGen{})
	reg.Register("frac.basics.number_line", &fracNumberLineGen{})
	reg.Register("frac.basics.equivalent", &fracEquivalentGen{})
	reg.Register("frac.ops.simplify", &fracSimplifyGen{})
	reg.Register("frac.ops.compare", &fracCompareGen{})
	reg.Register("frac.ops.benchmark", &fracBenchmarkGen{})
	reg.Register("frac.ops.to_decimal", &fracToDecimalGen{})

	reg.Register("frac.add.same", &fracOpSameDenGen{op: "+"})
	reg.Register("frac.sub.same", &fracOpSameDenGen{op: "-"})
	reg.Register("frac.add.diff", &fracOpDiffDenGen{op: "+"})
	reg.Register("frac.sub.diff", &fracOpDiffDenGen{op: "-"})
	reg.Register("frac.add.word", &fracWordGen{op: "+"})
	reg.Register("frac.ops.mult", &fracMultGen{wholeMul: false})
	reg.Register("frac.mult.whole", &fracMultGen{wholeMul: true})
	reg.Register("frac.ops.div", &fracDivGen{wholeDiv: false})
	reg.Register("frac.div.whole", &fracDivGen{wholeDiv: true})
	reg.Register("frac.mixed.convert", &fracMixedConvertGen{})
	reg.Register("frac.mixed.add", &fracMixedOpGen{op: "+"})
	reg.Register("frac.mixed.sub", &fracMixedOpGen{op: "-"})
	reg.Register("frac.mixed.mult", &fracMixedMultGen{})
	reg.Register("frac.sub.word", &fracSubWordGen{})
	reg.Register("frac.mult.word", &fracMultWordGen{})
	reg.Register("frac.div.word", &fracDivWordGen{})
	reg.Register("frac.mixed.word", &fracMixedWordGen{})
	reg.Register("frac.compare.word", &fracCompareWordGen{})
	registerFoundations(reg)
	registerSkills(reg)
	registerApplications(reg)
	reg.Register("frac.ops.negative", &fracBridgeGen{kind: "negative"})
	reg.Register("frac.ops.repeating_decimal", &fracBridgeGen{kind: "repeating"})
	reg.Register("frac.mixed.borrow", &fracBridgeGen{kind: "mixed_borrow"})
	reg.Register("frac.ops.estimate", &fracBridgeGen{kind: "estimate"})
	reg.Register("frac.word.multi_step", &fracBridgeGen{kind: "word_multi_step"})
	reg.Register("frac.div.by_whole", &fracBridgeGen{kind: "div_by_whole"})
	reg.Register("frac.compare.forms", &fracBridgeGen{kind: "compare_forms"})
	registerWave8(reg)
	registerWave8Remaining(reg)
	registerWave9(reg)
	registerWave9Remaining(reg)
	registerWave10(reg)
}

func fracStr(num, den int) string { return fmt.Sprintf("%d/%d", num, den) }
func mixStr(whole, num, den int) string {
	if whole == 0 {
		return fracStr(num, den)
	}
	return fmt.Sprintf("%d %d/%d", whole, num, den)
}

func lcm(a, b int) int { return a * b / mathutil.GCD(a, b) }

// opIng is the word form of an operator, so authored prose can say "you are
// adding" without branching on the symbol in the schema.
func opIng(op string) string {
	if op == "-" {
		return "subtracting"
	}
	return "adding"
}

func reduce(num, den int) (int, int) {
	g := mathutil.GCD(num, den)
	return num / g, den / g
}

func toMixed(num, den int) (int, int, int) {
	whole := num / den
	rem := num % den
	return whole, rem, den
}

type fracConceptGen struct{}

// The bar used to be drawn as text, "X X _ _ _" inside \(…\), which is not a
// picture: math mode collapses the spaces, the underscores become subscripts,
// and the learner saw "X _ _ _ _ _ _" with no bar to count. Words carry the
// same information and survive every renderer, so the question states the
// parts and how many are filled.
func (g *fracConceptGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(1, scale*2)) + 3
	num := rand.Intn(max(1, den-2)) + 1
	if ctx.Grade4 && rand.Intn(3) != 0 {
		// Both kinds use the same yes/no control. The learner has to consider
		// the size of the pieces, even when the painted count is half the total.
		sizes, equal, answer, other := "different sizes", "0", "no", "yes"
		expl := "Could the painted pieces be the smallest ones? With unequal pieces the count alone cannot tell how much of the plank is painted."
		if rand.Intn(2) == 0 {
			sizes, equal, answer, other = "the same size", "1", "yes", "no"
			expl = fmt.Sprintf("Each piece is 1/%d of the plank. The painted count is %d, so %d/%d of the plank is painted.", den, num, num, den)
		}
		stem := fmt.Sprintf("A plank is cut into %d pieces of %s. You paint %d of them. Does counting the pieces prove that %d/%d of the plank is painted?", den, sizes, num, num, den)
		p := generator.MultipleChoice(stem, answer, other)
		p.Explanation = expl
		p.Facts = map[string]string{"filled": strconv.Itoa(num), "parts": strconv.Itoa(den), "equal": equal}
		return p
	}
	return generator.Problem{
		Question:    fmt.Sprintf("A bar is split into %d equal parts, and %d of them are filled. What fraction of the bar is filled?", den, num),
		Answer:      fracStr(num, den),
		Explanation: fmt.Sprintf("%d out of %d equal parts are filled, so the fraction is %d/%d.", num, den, num, den),
		Facts:       map[string]string{"filled": strconv.Itoa(num), "parts": strconv.Itoa(den)},
	}
}

type fracPartsGen struct{}

func (g *fracPartsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(1, scale*2)) + 2
	num := rand.Intn(max(1, den-2)) + 1
	if ctx.Grade4 {
		// Mix proper and improper fractions (with num != den) so "pick the
		// larger number for denominator" fails half the time.
		if rand.Intn(2) == 1 {
			num = den + rand.Intn(6) + 1
		} else {
			if den < 3 {
				den = 3
			}
			num = rand.Intn(den-1) + 1
		}
	}
	pick := rand.Intn(2)
	if pick == 0 {
		return generator.Problem{
			Question:    fmt.Sprintf("In the fraction \\(\\frac{%d}{%d}\\), what is the denominator?", num, den),
			Answer:      strconv.Itoa(den),
			Explanation: fmt.Sprintf("The denominator is the bottom number (%d): it tells how many equal parts make 1 whole.", den),
			Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("In the fraction \\(\\frac{%d}{%d}\\), what is the numerator?", num, den),
		Answer:      strconv.Itoa(num),
		Explanation: fmt.Sprintf("The numerator is the top number (%d): it tells how many equal parts we count.", num),
		Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den)},
	}
}

type fracNumberLineGen struct{}

func (g *fracNumberLineGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		dens := []int{3, 4, 5, 6, 8, 10}
		var den int
		rightOfZero := rand.Intn(2) == 0
		if rightOfZero {
			var jumps int
			for {
				den = dens[rand.Intn(len(dens))]
				jumps = rand.Intn(den-1) + 1
				// Exclude the worked example (3/4) from Grade 4 practice.
				if !(den == 4 && jumps == 3) {
					break
				}
			}
			jumpWord := "jumps"
			if jumps == 1 {
				jumpWord = "jump"
			}
			return generator.Problem{
				Question:    fmt.Sprintf("A number line from 0 to 1 is split into %d equal jumps. A point sits %d %s to the right of 0. What fraction names this point?", den, jumps, jumpWord),
				Answer:      fracStr(jumps, den),
				Explanation: fmt.Sprintf("Splitting 0 to 1 into %d equal jumps makes each jump 1/%d. Stepping %d %s right from 0 lands on %d/%d.", den, den, jumps, jumpWord, jumps, den),
				Facts:       map[string]string{"num": strconv.Itoa(jumps), "den": strconv.Itoa(den), "direction": "right_of_zero"},
			}
		}
		var back, pos int
		for {
			den = dens[rand.Intn(len(dens))]
			back = rand.Intn(den-1) + 1
			pos = den - back
			// Exclude the worked example (1 jump left of 1 = 3/4) from Grade 4 practice.
			if !(den == 4 && pos == 3) {
				break
			}
		}
		jumpWord := "jumps"
		if back == 1 {
			jumpWord = "jump"
		}
		return generator.Problem{
			Question:    fmt.Sprintf("A number line from 0 to 1 is split into %d equal jumps. A point sits %d %s to the left of 1. What fraction names this point?", den, back, jumpWord),
			Answer:      fracStr(pos, den),
			Explanation: fmt.Sprintf("1 whole equals %d/%d on this number line. Stepping %d %s left from %d/%d lands on %d/%d.", den, den, back, jumpWord, den, den, pos, den),
			Facts:       map[string]string{"num": strconv.Itoa(pos), "den": strconv.Itoa(den), "back": strconv.Itoa(back), "direction": "left_of_one"},
		}
	}
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(3, scale*2)) + 2
	num := rand.Intn(den-1) + 1
	dec := fmt.Sprintf("%.2f", float64(num)/float64(den))
	facts := map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den), "dec": dec}
	expl := fmt.Sprintf("%d/%d = %s, located between 0 and 1.", num, den, dec)
	if (num*100)%den == 0 {
		facts["exact_dec"] = "1"
	} else {
		facts["approx_dec"] = "1"
		expl = fmt.Sprintf("%d/%d rounds to %s at two decimal places, located between 0 and 1.", num, den, dec)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Where is \\(\\frac{%d}{%d}\\) on a number line from 0 to 1?", num, den),
		Answer:      dec,
		Explanation: expl,
		Facts:       facts,
	}
}

type fracEquivalentGen struct{}

func (g *fracEquivalentGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var den, num, mult int
	if ctx.Grade4 {
		// Grade 4 (4.NF.1): genuine variety from d=0 upward (avoids 2-question collapse at d=0).
		dens := []int{2, 3, 4, 5, 6}
		maxMult := 4
		if ctx.Difficulty >= 0.5 {
			maxMult = 5
		}
		for {
			den = dens[rand.Intn(len(dens))]
			num = rand.Intn(den-1) + 1
			if mathutil.GCD(num, den) > 1 {
				continue
			}
			mult = rand.Intn(maxMult-1) + 2 // 2..maxMult
			// Exclude the worked example (2/3 -> 4/6) from Grade 4 practice.
			if den*mult <= 24 && !(den == 3 && num == 2 && mult == 2) {
				break
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		den = rand.Intn(max(1, scale*2)) + 2
		num = rand.Intn(max(1, den-2)) + 1
		mult = rand.Intn(max(1, scale)) + 2
	}
	goal := fracStr(num*mult, den*mult)
	expl := fmt.Sprintf("%d/%d x %d/%d = %d/%d", num, den, mult, mult, num*mult, den*mult)
	if ctx.Grade4 {
		// In Grade 4 practice and independent checks, the learner must find the scale factor.
		return generator.Problem{
			Question:    fmt.Sprintf("A strip has \\(\\frac{%d}{%d}\\) shaded. Write the same amount as a fraction with denominator %d.", num, den, den*mult),
			Answer:      goal,
			Explanation: fmt.Sprintf("How many new pieces replace each old piece? %d ÷ %d = %d. The shaded count becomes %d × %d, so the same amount is %d/%d.", den*mult, den, mult, num, mult, num*mult, den*mult),
			Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den), "mult": strconv.Itoa(mult), "eq_num": strconv.Itoa(num * mult), "eq_den": strconv.Itoa(den * mult)},
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Find an equivalent fraction to \\(\\frac{%d}{%d}\\) by multiplying numerator and denominator by %d.", num, den, mult),
		Answer:      goal,
		Explanation: expl,
		Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den), "mult": strconv.Itoa(mult), "eq_num": strconv.Itoa(num * mult), "eq_den": strconv.Itoa(den * mult)},
	}
}

type fracSimplifyGen struct{}

func (g *fracSimplifyGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(1, scale*3)) + 4
	factor := rand.Intn(max(1, scale)) + 2
	for den%factor != 0 {
		den++
	}
	if den <= factor {
		den += factor
	}
	maxNum := den/factor - 1
	num := (rand.Intn(maxNum) + 1) * factor
	n, d := reduce(num, den)
	return generator.Problem{
		Question:    fmt.Sprintf("Simplify: \\(\\frac{%d}{%d}\\)", num, den),
		Answer:      fracStr(n, d),
		Explanation: fmt.Sprintf("Divide numerator and denominator by %d: %d/%d = %d/%d", mathutil.GCD(num, den), num, den, n, d),
		Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den), "gcd": strconv.Itoa(mathutil.GCD(num, den)), "out_num": strconv.Itoa(n), "out_den": strconv.Itoa(d)},
	}
}

type fracCompareGen struct{}

func (g *fracCompareGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var aNum, aDen, bNum, bDen int
	if ctx.Grade4 {
		// Grade 4 (4.NF.2): compare two proper fractions with different
		// denominators so retries stay on cross-denominator reasoning rather
		// than dropping to trivial same-denominator integer comparisons, and
		// never repeat the worked-example pairs (1/3 vs 1/4, 2/3 vs 3/4).
		dens := []int{2, 3, 4, 5, 6, 8}
		if ctx.Difficulty >= 0.5 {
			dens = []int{3, 4, 5, 6, 8, 10, 12}
		}
		isWorkedComparePair := func(an, ad, bn, bd int) bool {
			return (an == 1 && ad == 3 && bn == 1 && bd == 4) ||
				(an == 1 && ad == 4 && bn == 1 && bd == 3) ||
				(an == 2 && ad == 3 && bn == 3 && bd == 4) ||
				(an == 3 && ad == 4 && bn == 2 && bd == 3)
		}
		for {
			aDen = dens[rand.Intn(len(dens))]
			bDen = dens[rand.Intn(len(dens))]
			if aDen == bDen {
				continue
			}
			aNum = rand.Intn(aDen-1) + 1
			bNum = rand.Intn(bDen-1) + 1
			if aNum*bDen == bNum*aDen || isWorkedComparePair(aNum, aDen, bNum, bDen) {
				continue
			}
			break
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		aNum = rand.Intn(max(1, scale*2)) + 1
		aDen = rand.Intn(max(1, scale*2)) + 2
		bNum = rand.Intn(max(1, scale*2)) + 1
		bDen = rand.Intn(max(1, scale*2)) + 2
		for aNum*bDen == bNum*aDen {
			bNum = rand.Intn(max(1, scale*2)) + 1
		}
	}
	av := float64(aNum) / float64(aDen)
	bv := float64(bNum) / float64(bDen)
	ans := ">"
	if bv > av {
		ans = "<"
	}
	expl := fmt.Sprintf("%d/%d = %.3f, %d/%d = %.3f, so %d/%d %s %d/%d", aNum, aDen, av, bNum, bDen, bv, aNum, aDen, ans, bNum, bDen)
	if ctx.Grade4 {
		switch {
		case aNum < aDen && bNum >= bDen:
			expl = fmt.Sprintf("Use 1 whole as a benchmark: %d/%d is less than 1 while %d/%d is at least 1, so %d/%d < %d/%d.", aNum, aDen, bNum, bDen, aNum, aDen, bNum, bDen)
		case aNum >= aDen && bNum < bDen:
			expl = fmt.Sprintf("Use 1 whole as a benchmark: %d/%d is at least 1 while %d/%d is less than 1, so %d/%d > %d/%d.", aNum, aDen, bNum, bDen, aNum, aDen, bNum, bDen)
		case aDen == bDen:
			expl = fmt.Sprintf("Both fractions have denominator %d (same-size parts). Since %d %s %d, %d/%d %s %d/%d.", aDen, aNum, ans, bNum, aNum, aDen, ans, bNum, bDen)
		case aNum == bNum:
			pieceWord := "pieces"
			if aNum == 1 {
				pieceWord = "piece"
			}
			expl = fmt.Sprintf("Both fractions take %d %s, and a smaller denominator makes larger pieces. So %d/%d %s %d/%d.", aNum, pieceWord, aNum, aDen, ans, bNum, bDen)
		case 2*aNum < aDen && 2*bNum > bDen:
			expl = fmt.Sprintf("Use 1/2 as a benchmark: 2 × %d = %d < %d (so %d/%d < 1/2) while 2 × %d = %d > %d (so %d/%d > 1/2). Therefore %d/%d < %d/%d.", aNum, 2*aNum, aDen, aNum, aDen, bNum, 2*bNum, bDen, bNum, bDen, aNum, aDen, bNum, bDen)
		case 2*aNum > aDen && 2*bNum < bDen:
			expl = fmt.Sprintf("Use 1/2 as a benchmark: 2 × %d = %d > %d (so %d/%d > 1/2) while 2 × %d = %d < %d (so %d/%d < 1/2). Therefore %d/%d > %d/%d.", aNum, 2*aNum, aDen, aNum, aDen, bNum, 2*bNum, bDen, bNum, bDen, aNum, aDen, bNum, bDen)
		default:
			cm := lcm(aDen, bDen)
			aS := aNum * (cm / aDen)
			bS := bNum * (cm / bDen)
			expl = fmt.Sprintf("Rewrite with common denominator %d: %d/%d = %d/%d and %d/%d = %d/%d. Since %d %s %d, %d/%d %s %d/%d.", cm, aNum, aDen, aS, cm, bNum, bDen, bS, cm, aS, ans, bS, aNum, aDen, ans, bNum, bDen)
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Compare: \\(\\frac{%d}{%d} \\_\\_ \\frac{%d}{%d}\\) (enter > or <)", aNum, aDen, bNum, bDen),
		Answer:      ans,
		Explanation: expl,
		Facts:       map[string]string{"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen), "a_val": fmt.Sprintf("%.3f", av), "b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen), "b_val": fmt.Sprintf("%.3f", bv), "op": ans},
	}
}

type fracBenchmarkGen struct{}

func (g *fracBenchmarkGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return benchmarkProblem(ctx.Grade4)
}

type fracToDecimalGen struct{}

func (g *fracToDecimalGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	den := []int{2, 4, 5, 8, 10, 20, 25}[rand.Intn(7)]
	num := rand.Intn(max(1, scale*2)) + 1
	dec := float64(num) / float64(den)
	return generator.Problem{
		Question:    fmt.Sprintf("Convert \\(\\frac{%d}{%d}\\) to a decimal.", num, den),
		Answer:      fmt.Sprintf("%g", dec),
		Explanation: fmt.Sprintf("%d / %d = %g", num, den, dec),
		Facts:       map[string]string{"num": strconv.Itoa(num), "den": strconv.Itoa(den), "dec": fmt.Sprintf("%g", dec)},
	}
}

type fracOpSameDenGen struct{ op string }

func (g *fracOpSameDenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var den, a, b int
	if ctx.Grade4 {
		// Grade 4 (4.NF.3): standard denominators 4..12 with real non-trivial
		// answers across all difficulties (eliminates 88.5% zeros on subtraction
		// and 43% whole-1 spikes on addition at d=0).
		dens := []int{4, 5, 6, 8, 10, 12}
		if ctx.Difficulty >= 0.5 {
			dens = []int{5, 6, 8, 10, 12}
		}
		den = dens[rand.Intn(len(dens))]
		if g.op == "+" {
			// Keep ~12% exact 1-whole boundary checks and ~88% proper-fraction sums.
			if rand.Intn(8) == 0 {
				a = rand.Intn(den-1) + 1
				b = den - a
			} else {
				a = rand.Intn(den-2) + 1
				b = rand.Intn(den-1-a) + 1
			}
		} else {
			// Keep ~10% exact-zero boundary checks and ~90% positive differences.
			if rand.Intn(10) == 0 {
				a = rand.Intn(den-1) + 1
				b = a
			} else {
				a = rand.Intn(den-2) + 2 // 2..den-1
				b = rand.Intn(a-1) + 1   // 1..a-1 => a - b >= 1
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		den = rand.Intn(max(1, scale*2)) + 3
		a = rand.Intn(max(1, den-2)) + 1
		if g.op == "+" {
			b = rand.Intn(den-a) + 1
		} else {
			b = rand.Intn(a) + 1
		}
	}
	var result int
	if g.op == "+" {
		result = a + b
	} else {
		result = a - b
	}
	rn, rd := reduce(result, den)
	ans := fmt.Sprintf("%d/%d", rn, rd)
	expl := fmt.Sprintf("(%d %s %d)/%d = %d/%d", a, g.op, b, den, rn, rd)
	if ctx.Grade4 {
		verb := "Add"
		if g.op == "-" {
			verb = "Subtract"
		}
		if result == 0 {
			ans = "0"
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). %s the numerators: %d %s %d = 0, leaving 0/%d = 0.", den, den, verb, a, g.op, b, den)
		} else if result == den {
			ans = "1"
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). %s the numerators: %d %s %d = %d, giving %d/%d = 1 whole.", den, den, verb, a, g.op, b, result, result, den)
		} else if gDiv := mathutil.GCD(result, den); gDiv > 1 {
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). %s the numerators: %d %s %d = %d, giving %d/%d. Divide top and bottom by %d to simplify: %d/%d = %d/%d.", den, den, verb, a, g.op, b, result, result, den, gDiv, result, den, rn, rd)
		} else {
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). %s the numerators: %d %s %d = %d, giving %d/%d.", den, den, verb, a, g.op, b, result, result, den)
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} %s \\frac{%d}{%d} =\\) ?", a, den, g.op, b, den),
		Answer:      ans,
		Explanation: expl,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "op": g.op, "op_ing": opIng(g.op), "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracOpDiffDenGen struct{ op string }

func (g *fracOpDiffDenGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Staged ladder: small dens → medium → large LCMs that need simplifying.
	denMax := 6
	if ctx.Difficulty >= 0.7 {
		denMax = 12
	} else if ctx.Difficulty >= 0.45 {
		denMax = 9
	}
	aDen := rand.Intn(denMax-2) + 2
	bDen := rand.Intn(denMax-2) + 2
	for aDen == bDen {
		bDen = rand.Intn(denMax-2) + 2
	}
	cm := lcm(aDen, bDen)
	aNum := rand.Intn(aDen-1) + 1
	bNum := rand.Intn(bDen-1) + 1
	aScaled := aNum * (cm / aDen)
	bScaled := bNum * (cm / bDen)
	var result int
	if g.op == "+" {
		result = aScaled + bScaled
	} else {
		if aScaled < bScaled {
			aNum, bNum = bNum, aNum
			aDen, bDen = bDen, aDen
			aScaled, bScaled = bScaled, aScaled
		}
		result = aScaled - bScaled
	}
	rn, rd := reduce(result, cm)
	facts := map[string]string{
		"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen),
		"b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen),
		"op": g.op, "op_ing": opIng(g.op),
		"lcm": strconv.Itoa(cm), "a_scaled": strconv.Itoa(aScaled), "b_scaled": strconv.Itoa(bScaled),
		"raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(cm),
		"out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd),
	}
	switch {
	case aDen == cm:
		facts["a_already_lcm"] = "1"
	case bDen == cm:
		facts["b_already_lcm"] = "1"
	default:
		facts["both_scaled"] = "1"
	}
	if g.op == "-" {
		if result == 0 {
			facts["diff_zero"] = "1"
		} else {
			facts["diff_positive"] = "1"
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} %s \\frac{%d}{%d} =\\) ?", aNum, aDen, g.op, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("Given %d/%d %s %d/%d. Step 1: common denominator LCM(%d,%d)=%d. Step 2: convert to %d/%d %s %d/%d. Step 3: combine = %d/%d. Answer: %d/%d", aNum, aDen, g.op, bNum, bDen, aDen, bDen, cm, aScaled, cm, g.op, bScaled, cm, rn, rd, rn, rd),
		Facts:       facts,
	}
}

type fracWordGen struct{ op string }

func (g *fracWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// Staged ladder mirrors frac.add.diff dens so word problems scale too.
	denMax := 6
	if ctx.Difficulty >= 0.7 {
		denMax = 12
	} else if ctx.Difficulty >= 0.45 {
		denMax = 9
	}
	aDen := rand.Intn(denMax-2) + 2
	bDen := rand.Intn(denMax-2) + 2
	for aDen == bDen {
		bDen = rand.Intn(denMax-2) + 2
	}
	cm := lcm(aDen, bDen)
	var aNum, bNum, aS, bS int
	for {
		aNum = rand.Intn(aDen-1) + 1
		bNum = rand.Intn(bDen-1) + 1
		aS = aNum * (cm / aDen)
		bS = bNum * (cm / bDen)
		if aS+bS < cm {
			break
		}
	}
	result := aS + bS
	rn, rd := reduce(result, cm)
	return generator.Problem{
		Question:    fmt.Sprintf("You eat \\(\\frac{%d}{%d}\\) of a pizza. Your friend eats \\(\\frac{%d}{%d}\\). How much pizza was eaten total?", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("Given %d/%d + %d/%d. Step 1: common denominator LCM(%d,%d)=%d → %d/%d + %d/%d. Step 2: add tops = %d/%d. Answer: %d/%d of the pizza", aNum, aDen, bNum, bDen, aDen, bDen, cm, aS, cm, bS, cm, rn, rd, rn, rd),
		Facts:       map[string]string{"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen), "b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen), "lcm": strconv.Itoa(cm), "a_scaled": strconv.Itoa(aS), "b_scaled": strconv.Itoa(bS), "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(cm), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracMultGen struct{ wholeMul bool }

func (g *fracMultGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	if g.wholeMul {
		whole := rand.Intn(max(2, scale*2)) + 2
		den := rand.Intn(max(3, scale*2)) + 2
		num := rand.Intn(den-1) + 1
		rn, rd := reduce(num*whole, den)
		w, r, d := toMixed(rn, rd)
		if r == 0 {
			return generator.Problem{
				Question:    fmt.Sprintf("\\(%d \\times \\frac{%d}{%d} =\\) ?", whole, num, den),
				Answer:      strconv.Itoa(w),
				Explanation: fmt.Sprintf("%d x %d/%d = %d/%d = %d", whole, num, den, whole*num, den, w),
				Facts:       map[string]string{"whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "raw_num": strconv.Itoa(whole * num), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd), "whole_part": strconv.Itoa(w)},
			}
		}
		return generator.Problem{
			Question:    fmt.Sprintf("\\(%d \\times \\frac{%d}{%d} =\\) ?", whole, num, den),
			Answer:      fmt.Sprintf("%d/%d", rn, rd),
			Explanation: fmt.Sprintf("%d x %d/%d = %d/%d = %s", whole, num, den, whole*num, den, mixStr(w, r, d)),
			Facts:       map[string]string{"whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "raw_num": strconv.Itoa(whole * num), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd), "whole_part": strconv.Itoa(w), "rem": strconv.Itoa(r), "rem_den": strconv.Itoa(d)},
		}
	}
	aNum := rand.Intn(max(3, scale*2)) + 1
	aDen := rand.Intn(max(3, scale*2)) + 2
	bNum := rand.Intn(max(3, scale*2)) + 1
	bDen := rand.Intn(max(3, scale*2)) + 2
	rn, rd := reduce(aNum*bNum, aDen*bDen)
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} \\times \\frac{%d}{%d} =\\) ?", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("(%d x %d)/(%d x %d) = %d/%d", aNum, bNum, aDen, bDen, rn, rd),
		Facts:       map[string]string{"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen), "b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen), "raw_num": strconv.Itoa(aNum * bNum), "raw_den": strconv.Itoa(aDen * bDen), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracDivGen struct{ wholeDiv bool }

func (g *fracDivGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	if g.wholeDiv {
		whole := rand.Intn(max(2, scale*2)) + 2
		aNum := rand.Intn(max(3, scale*2)) + 1
		aDen := rand.Intn(max(3, scale*2)) + 2
		rn, rd := reduce(aNum, aDen*whole)
		return generator.Problem{
			Question:    fmt.Sprintf("\\(\\frac{%d}{%d} \\div %d =\\) ?", aNum, aDen, whole),
			Answer:      fmt.Sprintf("%d/%d", rn, rd),
			Explanation: fmt.Sprintf("%d/%d / %d = %d/(%d x %d) = %d/%d", aNum, aDen, whole, aNum, aDen, whole, rn, rd),
			Facts:       map[string]string{"num": strconv.Itoa(aNum), "den": strconv.Itoa(aDen), "whole": strconv.Itoa(whole), "raw_num": strconv.Itoa(aNum), "raw_den": strconv.Itoa(aDen * whole), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
		}
	}
	aNum := rand.Intn(max(3, scale*2)) + 1
	aDen := rand.Intn(max(3, scale*2)) + 2
	bNum := rand.Intn(max(3, scale*2)) + 1
	bDen := rand.Intn(max(3, scale*2)) + 2
	rn, rd := reduce(aNum*bDen, aDen*bNum)
	facts := map[string]string{
		"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen),
		"b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen),
		"flipped_num": strconv.Itoa(bDen), "flipped_den": strconv.Itoa(bNum),
		"raw_num": strconv.Itoa(aNum * bDen), "raw_den": strconv.Itoa(aDen * bNum),
		"out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd),
	}
	switch {
	case bNum < bDen:
		facts["divisor_lt_one"] = "1"
	case bNum == bDen:
		facts["divisor_eq_one"] = "1"
	default:
		facts["divisor_gt_one"] = "1"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} \\div \\frac{%d}{%d} =\\) ?", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("Flip and multiply: %d/%d x %d/%d = %d/%d", aNum, aDen, bDen, bNum, rn, rd),
		Facts:       facts,
	}
}

type fracMixedConvertGen struct{}

func (g *fracMixedConvertGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	var whole, den, num int
	if ctx.Grade4 {
		// Grade 4 (4.NF.3): rich denominators and wholes from d=0 upward (excl worked 2 3/4).
		dens := []int{2, 3, 4, 5, 6, 8}
		maxWhole := 4
		if ctx.Difficulty >= 0.5 {
			dens = []int{3, 4, 5, 6, 8, 10}
			maxWhole = 6
		}
		for {
			whole = rand.Intn(maxWhole) + 1
			den = dens[rand.Intn(len(dens))]
			num = rand.Intn(den-1) + 1
			if !(whole == 2 && num == 3 && den == 4) {
				break
			}
		}
	} else {
		scale := int(1 + ctx.Difficulty*5)
		whole = rand.Intn(max(1, scale*2)) + 1
		den = rand.Intn(max(1, scale*2)) + 2
		num = rand.Intn(den-1) + 1
	}
	pick := rand.Intn(2)
	if ctx.Grade4 {
		switch ctx.KPOrdinal {
		case 1:
			pick = 0 // KP 1 stays strictly mixed -> improper so retries repair the same direction.
		case 2:
			pick = 1 // KP 2 stays strictly improper -> mixed so retries repair the same direction.
		}
	}
	if pick == 0 {
		improper := whole*den + num
		return generator.Problem{
			Question:    fmt.Sprintf("Convert \\(%d \\frac{%d}{%d}\\) to an improper fraction.", whole, num, den),
			Answer:      fmt.Sprintf("%d/%d", improper, den),
			Explanation: fmt.Sprintf("Given %d %d/%d. Step 1: multiply whole part: %d × %d = %d. Step 2: add numerator: %d + %d = %d. Answer: %d/%d", whole, num, den, whole, den, whole*den, whole*den, num, improper, improper, den),
			Facts:       map[string]string{"whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "scaled": strconv.Itoa(whole * den), "improper": strconv.Itoa(improper), "rem": strconv.Itoa(num), "rem_den": strconv.Itoa(den)},
		}
	}
	improper := whole*den + num
	w, r, d := toMixed(improper, den)
	return generator.Problem{
		Question:    fmt.Sprintf("Convert \\(\\frac{%d}{%d}\\) to a mixed number.", improper, den),
		Answer:      fmt.Sprintf("%d %d/%d", w, r, d),
		Explanation: fmt.Sprintf("Given %d/%d. Step 1: divide: %d ÷ %d = %d remainder %d. Step 2: whole part %d, fraction %d/%d. Answer: %d %d/%d", improper, den, improper, den, w, r, w, r, d, w, r, d),
		Facts:       map[string]string{"improper": strconv.Itoa(improper), "den": strconv.Itoa(den), "whole": strconv.Itoa(w), "rem": strconv.Itoa(r), "rem_den": strconv.Itoa(d), "num": strconv.Itoa(r), "scaled": strconv.Itoa(w * den)},
	}
}

func formatMixedAnswer(w, r, d int) (string, string) {
	if r == 0 {
		s := strconv.Itoa(w)
		return s, s
	}
	if w == 0 {
		return fracStr(r, d), fmt.Sprintf(`$\frac{%d}{%d}$`, r, d)
	}
	return fmt.Sprintf("%d %d/%d", w, r, d), fmt.Sprintf(`$%d \frac{%d}{%d}$`, w, r, d)
}

type fracMixedOpGen struct{ op string }

func (g *fracMixedOpGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	if ctx.Grade4 {
		return grade4MixedOpProblem(g.op, ctx.KPOrdinal)
	}
	scale := int(1 + ctx.Difficulty*5)
	w1 := rand.Intn(max(1, scale)) + 1
	w2 := rand.Intn(max(1, scale)) + 1
	den := rand.Intn(max(1, scale*2)) + 2
	n1 := rand.Intn(den-1) + 1
	n2 := rand.Intn(den-1) + 1
	aImproper := w1*den + n1
	bImproper := w2*den + n2
	var result int
	if g.op == "+" {
		result = aImproper + bImproper
	} else {
		if aImproper < bImproper {
			n1, n2 = n2, n1
			w1, w2 = w2, w1
			aImproper, bImproper = bImproper, aImproper
		}
		result = aImproper - bImproper
	}
	w, rawRem, d := toMixed(result, den)
	r := 0
	reduceGCD := 1
	if rawRem > 0 {
		reduceGCD = mathutil.GCD(rawRem, den)
		r, d = reduce(rawRem, den)
	}
	verb := "Add"
	if g.op == "-" {
		verb = "Subtract"
	}
	// Report 276 read 2 1/5 as 2 times 1/5. Naming the operands as mixed
	// numbers states the convention the notation already carries.
	question := fmt.Sprintf("%s the mixed numbers \\(%d \\frac{%d}{%d} %s %d \\frac{%d}{%d}\\).", verb, w1, n1, den, g.op, w2, n2, den)
	answer, answerTex := formatMixedAnswer(w, r, d)
	facts := map[string]string{
		"w1":         strconv.Itoa(w1),
		"n1":         strconv.Itoa(n1),
		"w2":         strconv.Itoa(w2),
		"n2":         strconv.Itoa(n2),
		"den":        strconv.Itoa(den),
		"op":         g.op,
		"op_ing":     opIng(g.op),
		"a_improper": strconv.Itoa(aImproper),
		"b_improper": strconv.Itoa(bImproper),
		"result":     strconv.Itoa(result),
		"whole":      strconv.Itoa(w),
		"raw_rem":    strconv.Itoa(rawRem),
		"rem":        strconv.Itoa(r),
		"rem_den":    strconv.Itoa(d),
		"answer_tex": answerTex,
	}
	if reduceGCD > 1 {
		facts["reduce_gcd"] = strconv.Itoa(reduceGCD)
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: fmt.Sprintf("Convert to improper: %d/%d %s %d/%d = %d/%d = %s", aImproper, den, g.op, bImproper, den, result, den, answer),
		Facts:       facts,
	}
}

func g4MixedAddExcluded(w1, n1, w2, n2, den int) bool {
	pair := func(aW, aN, bW, bN, d int) bool {
		return den == d && ((w1 == aW && n1 == aN && w2 == bW && n2 == bN) || (w1 == bW && n1 == bN && w2 == aW && n2 == aN))
	}
	return pair(1, 2, 2, 3, 8) || pair(2, 3, 1, 4, 5) || pair(1, 5, 2, 4, 6)
}

func g4MixedSubExcluded(w1, n1, w2, n2, den int) bool {
	return (den == 6 && w1 == 4 && n1 == 5 && w2 == 1 && n2 == 2) ||
		(den == 5 && w1 == 4 && n1 == 3 && w2 == 1 && n2 == 3) ||
		(den == 5 && w1 == 4 && n1 == 1 && w2 == 1 && n2 == 3) ||
		(den == 8 && w1 == 5 && n1 == 2 && w2 == 1 && n2 == 5)
}

func g4WholeWord(n int) string {
	if n == 1 {
		return "1 whole"
	}
	return fmt.Sprintf("%d wholes", n)
}

func grade4MixedOpProblem(op string, kp int) generator.Problem {
	noTwoDens := []int{3, 4, 5, 6, 8, 10, 12}
	allDens := []int{2, 3, 4, 5, 6, 8, 10, 12}
	var w1, n1, w2, n2, den int

	if op == "+" {
		regroup := kp == 2
		if kp < 1 || kp > 2 {
			regroup = rand.Intn(10) < 7 // KP 0: 70% regrouping, 30% no regrouping
		}
		for {
			w1 = 1 + rand.Intn(4)
			w2 = 1 + rand.Intn(4)
			if !regroup {
				den = noTwoDens[rand.Intn(len(noTwoDens))]
				n1 = 1 + rand.Intn(den-2)
				n2 = 1 + rand.Intn(den-1-n1)
			} else if rand.Intn(5) == 0 {
				// ~20% exact-whole regrouping (n1 + n2 == den)
				den = allDens[rand.Intn(len(allDens))]
				n1 = 1 + rand.Intn(den-1)
				n2 = den - n1
			} else {
				den = noTwoDens[rand.Intn(len(noTwoDens))]
				n1 = 2 + rand.Intn(den-2)
				minN2 := den - n1 + 1
				n2 = minN2 + rand.Intn(den-minN2)
			}
			if !g4MixedAddExcluded(w1, n1, w2, n2, den) {
				break
			}
		}
		fracSum := n1 + n2
		carry := fracSum / den
		rawRem := fracSum % den
		whole := w1 + w2 + carry
		r, d := 0, den
		reduceGCD := 1
		if rawRem > 0 {
			reduceGCD = mathutil.GCD(rawRem, den)
			r, d = reduce(rawRem, den)
		}
		answer, answerTex := formatMixedAnswer(whole, r, d)
		var expl string
		if carry == 0 {
			if reduceGCD > 1 {
				expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and keep the denominator %d while adding the numerators (%d/%d + %d/%d = %d/%d). Combine to get %d %d/%d (simplified: %s).",
					w1, w2, w1+w2, den, n1, den, n2, den, fracSum, den, whole, rawRem, den, answer)
			} else {
				expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and keep the denominator %d while adding the numerators (%d/%d + %d/%d = %d/%d). Together that makes %s.",
					w1, w2, w1+w2, den, n1, den, n2, den, fracSum, den, answer)
			}
		} else if rawRem == 0 {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and add the like-denominator fractions (%d/%d + %d/%d = %d/%d). Since %d/%d equals 1 whole, combine %d + 1 = %d.",
				w1, w2, w1+w2, n1, den, n2, den, fracSum, den, den, den, w1+w2, whole)
		} else if reduceGCD > 1 {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and add the fractions (%d/%d + %d/%d = %d/%d). Trade %d/%d for 1 whole (%d/%d = 1 %d/%d), then combine: %d + 1 %d/%d = %d %d/%d (simplified: %s).",
				w1, w2, w1+w2, n1, den, n2, den, fracSum, den, den, den, fracSum, den, rawRem, den, w1+w2, rawRem, den, whole, rawRem, den, answer)
		} else {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and add the fractions (%d/%d + %d/%d = %d/%d). Trade %d/%d for 1 whole (%d/%d = 1 %d/%d), then combine: %d + 1 %d/%d = %s.",
				w1, w2, w1+w2, n1, den, n2, den, fracSum, den, den, den, fracSum, den, rawRem, den, w1+w2, rawRem, den, answer)
		}
		facts := map[string]string{
			"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1),
			"w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2),
			"den": strconv.Itoa(den), "op": "+",
			"whole": strconv.Itoa(whole), "raw_rem": strconv.Itoa(rawRem),
			"rem": strconv.Itoa(r), "rem_den": strconv.Itoa(d),
			"answer_tex":    answerTex,
			"needs_regroup": strconv.FormatBool(carry > 0),
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Add the mixed numbers \\(%d \\frac{%d}{%d} + %d \\frac{%d}{%d}\\). Write an exact whole as a whole number; otherwise write a mixed number.", w1, n1, den, w2, n2, den),
			Answer:      answer,
			Explanation: expl,
			Facts:       facts,
			KPOrdinal:   kp,
		}
	}

	// Subtraction (4.NF.3c): denominators strictly in {3, 4, 5, 6, 8, 10, 12} (never 2).
	borrow := kp == 2
	if kp < 1 || kp > 2 {
		borrow = rand.Intn(10) < 7 // KP 0: 70% borrow-from-whole, 30% no borrow
	}
	for {
		den = noTwoDens[rand.Intn(len(noTwoDens))]
		w2 = 1 + rand.Intn(3)
		if !borrow {
			if rand.Intn(7) == 0 {
				// ~14% exact-whole subtraction (n1 == n2); keep whole difference >= 2 to avoid trivial "1" spikes
				w1 = w2 + 2 + rand.Intn(3)
				n1 = 1 + rand.Intn(den-1)
				n2 = n1
			} else {
				w1 = w2 + 1 + rand.Intn(3)
				n1 = 2 + rand.Intn(den-2)
				n2 = 1 + rand.Intn(n1-1)
			}
		} else {
			n1 = 1 + rand.Intn(den-2)
			n2 = n1 + 1 + rand.Intn(den-1-n1)
			if rand.Intn(7) == 0 {
				// ~14% proper-fraction boundary (w1 == w2 + 1 => 0 wholes left after borrow)
				w1 = w2 + 1
			} else {
				w1 = w2 + 2 + rand.Intn(3)
			}
		}
		if !g4MixedSubExcluded(w1, n1, w2, n2, den) {
			break
		}
	}
	var whole, rawRem int
	if !borrow {
		whole = w1 - w2
		rawRem = n1 - n2
	} else {
		whole = (w1 - 1) - w2
		rawRem = (n1 + den) - n2
	}
	r, d := 0, den
	reduceGCD := 1
	if rawRem > 0 {
		reduceGCD = mathutil.GCD(rawRem, den)
		r, d = reduce(rawRem, den)
	}
	answer, answerTex := formatMixedAnswer(whole, r, d)
	var expl string
	if !borrow {
		if rawRem == 0 {
			expl = fmt.Sprintf("Subtract the fractions (%d/%d - %d/%d = 0) and subtract the wholes (%d - %d = %d), leaving %d.",
				n1, den, n2, den, w1, w2, whole, whole)
		} else if reduceGCD > 1 {
			expl = fmt.Sprintf("Since %d/%d >= %d/%d, subtract the fractions (%d/%d - %d/%d = %d/%d) and subtract the wholes (%d - %d = %d). That gives %d %d/%d (simplified: %s).",
				n1, den, n2, den, n1, den, n2, den, rawRem, den, w1, w2, whole, whole, rawRem, den, answer)
		} else {
			expl = fmt.Sprintf("Since %d/%d >= %d/%d, subtract the fractions (%d/%d - %d/%d = %d/%d) and subtract the wholes (%d - %d = %d). Together that leaves %s.",
				n1, den, n2, den, n1, den, n2, den, rawRem, den, w1, w2, whole, answer)
		}
	} else {
		tradedW := w1 - 1
		tradedN := n1 + den
		if whole == 0 {
			if reduceGCD > 1 {
				expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d %d/%d. Subtract the wholes (%d - %d = 0) and fractions (%d/%d - %d/%d = %d/%d, simplified: %s).",
					n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, tradedN, den, n2, den, rawRem, den, answer)
			} else {
				expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d %d/%d. Subtract the wholes (%d - %d = 0) and fractions (%d/%d - %d/%d = %s).",
					n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, tradedN, den, n2, den, answer)
			}
		} else if reduceGCD > 1 {
			expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d %d/%d. Subtract the wholes (%d - %d = %d) and fractions (%d/%d - %d/%d = %d/%d) to get %d %d/%d (simplified: %s).",
				n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, whole, tradedN, den, n2, den, rawRem, den, whole, rawRem, den, answer)
		} else {
			expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d %d/%d. Subtract the wholes (%d - %d = %d) and fractions (%d/%d - %d/%d = %d/%d), leaving %s.",
				n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, whole, tradedN, den, n2, den, rawRem, den, answer)
		}
	}
	facts := map[string]string{
		"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1),
		"w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2),
		"den": strconv.Itoa(den), "op": "-",
		"whole": strconv.Itoa(whole), "raw_rem": strconv.Itoa(rawRem),
		"rem": strconv.Itoa(r), "rem_den": strconv.Itoa(d),
		"answer_tex":   answerTex,
		"needs_borrow": strconv.FormatBool(borrow),
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Subtract the mixed numbers \\(%d \\frac{%d}{%d} - %d \\frac{%d}{%d}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.", w1, n1, den, w2, n2, den),
		Answer:      answer,
		Explanation: expl,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}

type fracMixedMultGen struct{}

func (g *fracMixedMultGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	w1 := rand.Intn(max(2, scale*2)) + 1
	w2 := rand.Intn(max(2, scale*2)) + 1
	den := rand.Intn(max(3, scale*2)) + 2
	n1 := rand.Intn(den-1) + 1
	for gcdInt(n1, den) != 1 {
		n1 = rand.Intn(den-1) + 1
	}
	n2 := rand.Intn(den-1) + 1
	for gcdInt(n2, den) != 1 {
		n2 = rand.Intn(den-1) + 1
	}
	aImp := w1*den + n1
	bImp := w2*den + n2
	num := aImp * bImp
	denSq := den * den
	rn, rd := reduce(num, denSq)
	w, r, d := toMixed(rn, rd)
	return generator.Problem{
		Question:    fmt.Sprintf("\\(%d \\frac{%d}{%d} \\times %d \\frac{%d}{%d} = ?\\) (enter an improper fraction such as 17/7)", w1, n1, den, w2, n2, den),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("(%d/%d) x (%d/%d) = %d/%d = %s", aImp, den, bImp, den, rn, rd, mixStr(w, r, d)),
		Facts:       map[string]string{"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1), "w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2), "den": strconv.Itoa(den), "a_improper": strconv.Itoa(aImp), "b_improper": strconv.Itoa(bImp), "raw_num": strconv.Itoa(num), "raw_den": strconv.Itoa(denSq), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracSubWordGen struct{}

func (g *fracSubWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	aDen := rand.Intn(max(1, scale*2)) + 3
	bDen := rand.Intn(max(1, scale*2)) + 2
	for aDen == bDen {
		bDen = rand.Intn(max(1, scale*2)) + 2
	}
	cm := lcm(aDen, bDen)
	aNum := rand.Intn(aDen-1) + 1
	bNum := rand.Intn(bDen-1) + 1
	aS := aNum * (cm / aDen)
	bS := bNum * (cm / bDen)
	if aS < bS {
		aNum, bNum = bNum, aNum
		aDen, bDen = bDen, aDen
		aS, bS = bS, aS
	}
	result := aS - bS
	rn, rd := reduce(result, cm)
	return generator.Problem{
		Question:    fmt.Sprintf("You had \\(\\frac{%d}{%d}\\) of a cake and gave away \\(\\frac{%d}{%d}\\) of the whole cake. How much of the whole cake is left?", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("%d/%d - %d/%d = %d/%d", aNum, aDen, bNum, bDen, rn, rd),
		Facts:       map[string]string{"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen), "b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen), "lcm": strconv.Itoa(cm), "a_scaled": strconv.Itoa(aS), "b_scaled": strconv.Itoa(bS), "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(cm), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracMultWordGen struct{}

func (g *fracMultWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	aNum := rand.Intn(max(3, scale*2)) + 1
	aDen := rand.Intn(max(3, scale*2)) + 2
	bNum := rand.Intn(max(3, scale*2)) + 1
	bDen := rand.Intn(max(3, scale*2)) + 2
	rn, rd := reduce(aNum*bNum, aDen*bDen)
	return generator.Problem{
		Question:    fmt.Sprintf("A recipe needs \\(\\frac{%d}{%d}\\) cup of sugar per serving. You make \\(\\frac{%d}{%d}\\) servings. How much sugar total?", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("%d/%d x %d/%d = %d/%d cups", aNum, aDen, bNum, bDen, rn, rd),
		Facts:       map[string]string{"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen), "b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen), "raw_num": strconv.Itoa(aNum * bNum), "raw_den": strconv.Itoa(aDen * bDen), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

type fracDivWordGen struct{}

func (g *fracDivWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	aNum := rand.Intn(max(3, scale*2)) + 1
	aDen := rand.Intn(max(3, scale*2)) + 2
	bNum := rand.Intn(max(3, scale*2)) + 1
	bDen := rand.Intn(max(3, scale*2)) + 2
	rawNum, rawDen := aNum*bDen, aDen*bNum
	gVal := mathutil.GCD(rawNum, rawDen)
	rn, rd := rawNum/gVal, rawDen/gVal
	facts := map[string]string{
		"a_num": strconv.Itoa(aNum), "a_den": strconv.Itoa(aDen),
		"b_num": strconv.Itoa(bNum), "b_den": strconv.Itoa(bDen),
		"flipped_num": strconv.Itoa(bDen), "flipped_den": strconv.Itoa(bNum),
		"raw_num": strconv.Itoa(rawNum), "raw_den": strconv.Itoa(rawDen),
		"out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd),
	}
	if gVal > 1 {
		facts["reduce_gcd"] = strconv.Itoa(gVal)
	} else {
		facts["already_reduced"] = "1"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("You have \\(\\frac{%d}{%d}\\) liters of juice. Each glass holds \\(\\frac{%d}{%d}\\) liters. How many glasses' worth of juice is that? (enter an exact fraction such as 5/2)", aNum, aDen, bNum, bDen),
		Answer:      fmt.Sprintf("%d/%d", rn, rd),
		Explanation: fmt.Sprintf("%d/%d ÷ %d/%d = %d/%d", aNum, aDen, bNum, bDen, rn, rd),
		Facts:       facts,
	}
}

type fracMixedWordGen struct{}

func (g *fracMixedWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	w1 := rand.Intn(max(1, scale)) + 1
	den := rand.Intn(max(1, scale*2)) + 3
	n1 := rand.Intn(den-1) + 1
	w2 := rand.Intn(max(1, scale)) + 1
	n2 := rand.Intn(den-1) + 1
	aImp := w1*den + n1
	bImp := w2*den + n2
	result := aImp + bImp
	w, r, d := toMixed(result, den)
	wholeSum := w1 + w2
	fracSum := n1 + n2
	facts := map[string]string{
		"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1),
		"w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2),
		"den": strconv.Itoa(den), "whole_sum": strconv.Itoa(wholeSum), "frac_sum": strconv.Itoa(fracSum),
		"whole": strconv.Itoa(w), "rem": strconv.Itoa(r), "rem_den": strconv.Itoa(d),
	}
	switch {
	case fracSum < den:
		facts["no_carry"] = "1"
	case fracSum == den:
		facts["exact_carry"] = "1"
	default:
		facts["carry_with_rem"] = "1"
	}
	if r == 0 {
		facts["total_display"] = strconv.Itoa(w)
		return generator.Problem{
			Question:    fmt.Sprintf("You have \\(%d \\frac{%d}{%d}\\) meters of ribbon and buy \\(%d \\frac{%d}{%d}\\) more. Total?", w1, n1, den, w2, n2, den),
			Answer:      strconv.Itoa(w),
			Explanation: fmt.Sprintf("%d %d/%d + %d %d/%d = %d meters", w1, n1, den, w2, n2, den, w),
			Facts:       facts,
		}
	}
	facts["total_display"] = fmt.Sprintf("$%d \\frac{%d}{%d}$", w, r, d)
	return generator.Problem{
		Question:    fmt.Sprintf("You have \\(%d \\frac{%d}{%d}\\) meters of ribbon and buy \\(%d \\frac{%d}{%d}\\) more. Total?", w1, n1, den, w2, n2, den),
		Answer:      fmt.Sprintf("%d %d/%d", w, r, d),
		Explanation: fmt.Sprintf("%d %d/%d + %d %d/%d = %d %d/%d", w1, n1, den, w2, n2, den, w, r, d),
		Facts:       facts,
	}
}

type fracCompareWordGen struct{}

func (g *fracCompareWordGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	return compareWordProblem()
}
