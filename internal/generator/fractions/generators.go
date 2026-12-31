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
	if ctx.Grade4 {
		// Grade 4 denominator pool {2, 3, 4, 5, 6, 8, 10, 12} with full 1..den-1
		// range, excluding the lesson worked example 3/5.
		g4Dens := []int{2, 3, 4, 5, 6, 8, 10, 12}
		for {
			den = g4Dens[rand.Intn(len(g4Dens))]
			num = rand.Intn(den-1) + 1
			if !(den == 5 && num == 3) {
				break
			}
		}
	}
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
	verb := "are"
	if ctx.Grade4 && num == 1 {
		verb = "is"
	}
	return generator.Problem{
		Question:    fmt.Sprintf("A bar is split into %d equal parts, and %d of them %s filled. What fraction of the bar is filled?", den, num, verb),
		Answer:      fracStr(num, den),
		Explanation: fmt.Sprintf("%d out of %d equal parts %s filled, so the fraction is %d/%d.", num, den, verb, num, den),
		Facts:       map[string]string{"filled": strconv.Itoa(num), "parts": strconv.Itoa(den)},
	}
}

type fracPartsGen struct{}

func (g *fracPartsGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(1, scale*2)) + 2
	num := rand.Intn(max(1, den-2)) + 1
	if ctx.Grade4 {
		// Grade 4 denominator pool {2, 3, 4, 5, 6, 8, 10, 12}; mix proper and
		// improper fractions (with num != den) so "pick the larger number for
		// denominator" fails half the time, excluding worked 3/4 and 4/3.
		g4Dens := []int{2, 3, 4, 5, 6, 8, 10, 12}
		for {
			den = g4Dens[rand.Intn(len(g4Dens))]
			if rand.Intn(2) == 1 {
				num = den + rand.Intn(6) + 1
			} else {
				if den < 3 {
					den = 3
				}
				num = rand.Intn(den-1) + 1
			}
			if !((num == 3 && den == 4) || (num == 4 && den == 3)) {
				break
			}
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
		// Grade 4 (4.NF.1): sample uniformly over reduced base fractions so 1/2
		// is not over-represented relative to thirds, fourths, fifths and sixths.
		bases := [][2]int{
			{1, 2}, {1, 3}, {2, 3}, {1, 4}, {3, 4},
			{1, 5}, {2, 5}, {3, 5}, {4, 5}, {1, 6}, {5, 6},
		}
		maxMult := 4
		if ctx.Difficulty >= 0.5 {
			maxMult = 5
		}
		for {
			pair := bases[rand.Intn(len(bases))]
			num, den = pair[0], pair[1]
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
		// Grade 4 (4.NF.1): vary representations (strip, number line and missing-numerator equation)
		// while always requiring the learner to find the scale factor themselves.
		targetDen := den * mult
		facts := map[string]string{
			"num": strconv.Itoa(num), "den": strconv.Itoa(den),
			"mult": strconv.Itoa(mult), "eq_num": strconv.Itoa(num * mult), "eq_den": strconv.Itoa(targetDen),
		}
		var q, g4Expl string
		if ctx.Difficulty >= 0.5 {
			switch rand.Intn(4) {
			case 0:
				facts["kind"] = "scale_down"
				q = fmt.Sprintf("A strip has \\(\\frac{%d}{%d}\\) shaded. Write an equivalent fraction with smaller denominator %d.", num*mult, targetDen, den)
				g4Expl = fmt.Sprintf("To change denominator %d into smaller denominator %d, divide by %d (%d ÷ %d = %d). Divide the numerator by %d too: %d ÷ %d = %d, giving %d/%d.", targetDen, den, mult, targetDen, den, mult, mult, num*mult, mult, num, num, den)
				return generator.Problem{
					Question:    q,
					Answer:      fracStr(num, den),
					Explanation: g4Expl,
					Facts: map[string]string{
						"num": strconv.Itoa(num * mult), "den": strconv.Itoa(targetDen),
						"mult": strconv.Itoa(mult), "eq_num": strconv.Itoa(num), "eq_den": strconv.Itoa(den),
						"kind": "scale_down",
					},
				}
			case 1:
				facts["kind"] = "missing_denominator"
				q = fmt.Sprintf("Write a fraction equal to \\(\\frac{%d}{%d}\\) that has numerator %d.", num, den, num*mult)
				g4Expl = fmt.Sprintf("To change numerator %d into %d, multiply by %d (%d ÷ %d = %d). Multiply the denominator by %d too: %d × %d = %d, giving %d/%d.", num, num*mult, mult, num*mult, num, mult, mult, den, mult, targetDen, num*mult, targetDen)
				return generator.Problem{
					Question:    q,
					Answer:      goal,
					Explanation: g4Expl,
					Facts:       facts,
				}
			case 2:
				if rand.Intn(2) == 0 {
					tNum := 1 + rand.Intn(9)
					return generator.Problem{
						Question:    fmt.Sprintf("Write a fraction equal to \\(\\frac{%d}{10}\\) with denominator 100.", tNum),
						Answer:      fracStr(tNum*10, 100),
						Explanation: fmt.Sprintf("Splitting each tenth into 10 hundredths multiplies both parts by 10: %d × 10 = %d and 10 × 10 = 100, giving %d/100.", tNum, tNum*10, tNum*10),
						Facts: map[string]string{
							"num": strconv.Itoa(tNum), "den": "10", "mult": "10",
							"eq_num": strconv.Itoa(tNum * 10), "eq_den": "100", "kind": "tenths_hundredths",
						},
					}
				}
			}
		}
		switch rand.Intn(3) {
		case 0:
			facts["kind"] = "strip"
			q = fmt.Sprintf("A strip has \\(\\frac{%d}{%d}\\) shaded. Write the same amount as a fraction with denominator %d.", num, den, targetDen)
			g4Expl = fmt.Sprintf("How many new pieces replace each old piece? %d ÷ %d = %d. The shaded count becomes %d × %d, so the same amount is %d/%d.", targetDen, den, mult, num, mult, num*mult, targetDen)
		case 1:
			facts["kind"] = "number_line"
			q = fmt.Sprintf("A point sits at \\(\\frac{%d}{%d}\\) on a number line from 0 to 1. Write the fraction with denominator %d that names the same point.", num, den, targetDen)
			g4Expl = fmt.Sprintf("Splitting each 1/%d jump into %d smaller jumps gives %d equal jumps (%d ÷ %d = %d). Multiplying %d × %d = %d lands at %d/%d on the same point.", den, mult, targetDen, targetDen, den, mult, num, mult, num*mult, num*mult, targetDen)
		default:
			facts["kind"] = "missing_numerator"
			q = fmt.Sprintf("Write a fraction equal to \\(\\frac{%d}{%d}\\) with denominator %d.", num, den, targetDen)
			g4Expl = fmt.Sprintf("To change denominator %d into %d, multiply by %d (%d ÷ %d = %d). Multiply the numerator by %d too: %d × %d = %d, giving %d/%d.", den, targetDen, mult, targetDen, den, mult, mult, num, mult, num*mult, num*mult, targetDen)
		}
		return generator.Problem{
			Question:    q,
			Answer:      goal,
			Explanation: g4Expl,
			Facts:       facts,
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
	if ctx.Grade4 && ctx.KPOrdinal == 2 {
		return grade4FracCompareReasoningProblem()
	}
	var aNum, aDen, bNum, bDen int
	if ctx.Grade4 {
		// Grade 4 (NC.4.NF.2): compare two proper fractions with different
		// denominators so retries stay on cross-denominator reasoning rather
		// than dropping to trivial same-denominator integer comparisons,
		// include ~12% genuine equivalent pairs (=) alongside < and > and
		// never repeat the worked-example pairs (1/3 vs 1/4, 2/3 vs 3/4, 2/4 vs 3/6).
		dens := []int{2, 3, 4, 5, 6, 8}
		if ctx.Difficulty >= 0.5 {
			dens = []int{3, 4, 5, 6, 8, 10, 12}
		}
		isWorkedComparePair := func(an, ad, bn, bd int) bool {
			return (an == 1 && ad == 3 && bn == 1 && bd == 4) ||
				(an == 1 && ad == 4 && bn == 1 && bd == 3) ||
				(an == 2 && ad == 3 && bn == 3 && bd == 4) ||
				(an == 3 && ad == 4 && bn == 2 && bd == 3) ||
				(an == 2 && ad == 4 && bn == 3 && bd == 6) ||
				(an == 3 && ad == 6 && bn == 2 && bd == 4)
		}
		if ctx.Difficulty >= 0.5 && rand.Intn(100) < 18 {
			// NC.4.NF.2 denominator 100 paired with tenths or friendly benchmarks
			// (2, 4, 5, 10) across <, = and > without messy high-LCD combinations.
			type fracPair struct{ an, ad, bn, bd int }
			if rand.Intn(4) == 0 {
				eq100 := []fracPair{
					{1, 10, 10, 100}, {2, 10, 20, 100}, {3, 10, 30, 100},
					{4, 10, 40, 100}, {5, 10, 50, 100}, {6, 10, 60, 100},
					{7, 10, 70, 100}, {8, 10, 80, 100}, {9, 10, 90, 100},
					{1, 2, 50, 100}, {1, 4, 25, 100}, {3, 4, 75, 100},
					{1, 5, 20, 100}, {2, 5, 40, 100}, {3, 5, 60, 100}, {4, 5, 80, 100},
				}
				pick := eq100[rand.Intn(len(eq100))]
				if rand.Intn(2) == 0 {
					aNum, aDen, bNum, bDen = pick.an, pick.ad, pick.bn, pick.bd
				} else {
					aNum, aDen, bNum, bDen = pick.bn, pick.bd, pick.an, pick.ad
				}
			} else {
				var baseNum, baseDen int
				if rand.Intn(3) == 0 {
					benchmarks := [][2]int{{1, 2}, {1, 4}, {3, 4}, {1, 5}, {2, 5}, {3, 5}, {4, 5}}
					bm := benchmarks[rand.Intn(len(benchmarks))]
					baseNum, baseDen = bm[0], bm[1]
				} else {
					baseDen = 10
					baseNum = rand.Intn(9) + 1
				}
				eqH := (baseNum * 100) / baseDen
				offsets := []int{-15, -12, -10, -5, 5, 10, 12, 15}
				var hCands []int
				for _, off := range offsets {
					h := eqH + off
					if h >= 5 && h <= 95 && h != eqH {
						hCands = append(hCands, h)
					}
				}
				h := hCands[rand.Intn(len(hCands))]
				if rand.Intn(2) == 0 {
					aNum, aDen, bNum, bDen = baseNum, baseDen, h, 100
				} else {
					aNum, aDen, bNum, bDen = h, 100, baseNum, baseDen
				}
			}
		}
		if aDen == 0 && rand.Intn(25) < 3 {
			// Draw a genuine cross-denominator proper equivalent pair (=).
			type fracPair struct{ an, ad, bn, bd int }
			var eqPairs []fracPair
			for _, ad := range dens {
				for _, bd := range dens {
					if ad == bd {
						continue
					}
					for an := 1; an < ad; an++ {
						if (an*bd)%ad != 0 {
							continue
						}
						bn := (an * bd) / ad
						if bn <= 0 || bn >= bd || isWorkedComparePair(an, ad, bn, bd) {
							continue
						}
						eqPairs = append(eqPairs, fracPair{an, ad, bn, bd})
					}
				}
			}
			if len(eqPairs) > 0 {
				pick := eqPairs[rand.Intn(len(eqPairs))]
				aNum, aDen, bNum, bDen = pick.an, pick.ad, pick.bn, pick.bd
			}
		}
		if aDen == 0 {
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
	if aNum*bDen == bNum*aDen {
		ans = "="
	} else if bv > av {
		ans = "<"
	}
	expl := fmt.Sprintf("%d/%d = %.3f, %d/%d = %.3f, so %d/%d %s %d/%d", aNum, aDen, av, bNum, bDen, bv, aNum, aDen, ans, bNum, bDen)
	if ctx.Grade4 {
		switch {
		case ans == "=" && 2*aNum == aDen:
			expl = fmt.Sprintf("Both fractions equal 1/2 of the same whole (%d is half of %d and %d is half of %d), so %d/%d = %d/%d.", aNum, aDen, bNum, bDen, aNum, aDen, bNum, bDen)
		case ans == "=":
			cm := lcm(aDen, bDen)
			aS := aNum * (cm / aDen)
			bS := bNum * (cm / bDen)
			switch {
			case aDen == cm && bDen != cm:
				expl = fmt.Sprintf("Use denominator %d: keep %d/%d and rewrite %d/%d = %d/%d, so %d/%d = %d/%d.", cm, aNum, aDen, bNum, bDen, bS, cm, aNum, aDen, bNum, bDen)
			case bDen == cm && aDen != cm:
				expl = fmt.Sprintf("Use denominator %d: rewrite %d/%d = %d/%d and keep %d/%d, so %d/%d = %d/%d.", cm, aNum, aDen, aS, cm, bNum, bDen, aNum, aDen, bNum, bDen)
			default:
				expl = fmt.Sprintf("Rewrite with common denominator %d: both %d/%d and %d/%d equal %d/%d on the same whole, so %d/%d = %d/%d.", cm, aNum, aDen, bNum, bDen, aS, cm, aNum, aDen, bNum, bDen)
			}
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
			switch {
			case aDen == cm && bDen != cm:
				expl = fmt.Sprintf("Use denominator %d: keep %d/%d and rewrite %d/%d = %d/%d. Since %d %s %d, %d/%d %s %d/%d.", cm, aNum, aDen, bNum, bDen, bS, cm, aS, ans, bS, aNum, aDen, ans, bNum, bDen)
			case bDen == cm && aDen != cm:
				expl = fmt.Sprintf("Use denominator %d: rewrite %d/%d = %d/%d and keep %d/%d. Since %d %s %d, %d/%d %s %d/%d.", cm, aNum, aDen, aS, cm, bNum, bDen, aS, ans, bS, aNum, aDen, ans, bNum, bDen)
			default:
				expl = fmt.Sprintf("Rewrite with common denominator %d: %d/%d = %d/%d and %d/%d = %d/%d. Since %d %s %d, %d/%d %s %d/%d.", cm, aNum, aDen, aS, cm, bNum, bDen, bS, cm, aS, ans, bS, aNum, aDen, ans, bNum, bDen)
			}
		}
	}
	prompt := fmt.Sprintf("Compare: \\(\\frac{%d}{%d} \\_\\_ \\frac{%d}{%d}\\) (enter > or <)", aNum, aDen, bNum, bDen)
	if ctx.Grade4 {
		prompt = fmt.Sprintf("Compare: \\(\\frac{%d}{%d} \\_\\_ \\frac{%d}{%d}\\) (enter <, = or >)", aNum, aDen, bNum, bDen)
	}
	return generator.Problem{
		Question:    prompt,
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
	if ctx.Grade4 {
		if g.op == "+" {
			return g.generateGrade4Add(ctx)
		}
		return g.generateGrade4Sub(ctx)
	}
	scale := int(1 + ctx.Difficulty*5)
	den := rand.Intn(max(1, scale*2)) + 3
	a := rand.Intn(max(1, den-2)) + 1
	var b int
	if g.op == "+" {
		b = rand.Intn(den-a) + 1
	} else {
		b = rand.Intn(a) + 1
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
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} %s \\frac{%d}{%d} =\\) ?", a, den, g.op, b, den),
		Answer:      ans,
		Explanation: expl,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "op": g.op, "op_ing": opIng(g.op), "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(rn), "out_den": strconv.Itoa(rd)},
	}
}

func (g *fracOpSameDenGen) generateGrade4Add(ctx generator.GeneratorContext) generator.Problem {
	dens := []int{4, 5, 6, 8, 10, 12}
	if ctx.Difficulty >= 0.5 {
		dens = []int{5, 6, 8, 10, 12}
	}
	mode := ctx.KPOrdinal
	if mode < 1 || mode > 3 {
		roll := rand.Intn(20)
		switch {
		case roll < 11:
			mode = 1
		case roll < 16:
			mode = 2
		default:
			mode = 3
		}
	}

	switch mode {
	case 2:
		// 4.NF.3b: Decompose a fraction into a sum of fractions with the same denominator
		// in more than one way (50% 2-part decomposition, 50% 3-part decomposition).
		var den, total, a, b, missing int
		threePart := rand.Intn(2) == 1
		for {
			den = dens[rand.Intn(len(dens))]
			if threePart {
				if den < 5 {
					continue
				}
				total = rand.Intn(den-3) + 4 // 4..den
				a = rand.Intn(total-2) + 1
				b = rand.Intn(total-a-1) + 1
				missing = total - a - b
				// Exclude all permutations of worked examples: 5/8 = 1/8 + 1/8 + 3/8 and 7/8 = 2/8 + 2/8 + 3/8.
				if den == 8 && ((total == 5 && ((a == 1 && (b == 1 || b == 3)) || (a == 3 && b == 1))) ||
					(total == 7 && ((a == 2 && (b == 2 || b == 3)) || (a == 3 && b == 2)))) {
					continue
				}
			} else {
				total = rand.Intn(den-2) + 3 // 3..den
				a = rand.Intn(total-1) + 1
				missing = total - a
				// Exclude worked examples: 5/8 = 2/8 + 3/8, 6/8 = 2/8 + 4/8 and 7/8 = 3/8 + 4/8.
				if den == 8 && ((total == 5 && (a == 2 || a == 3)) || (total == 6 && (a == 2 || a == 4)) || (total == 7 && (a == 3 || a == 4))) {
					continue
				}
			}
			break
		}
		ans := fmt.Sprintf("%d/%d", missing, den)
		if threePart {
			q := fmt.Sprintf("Find the missing fraction in this decomposition: \\(\\frac{%d}{%d} = \\frac{%d}{%d} + \\frac{%d}{%d} + \\text{?}\\)", total, den, a, den, b, den)
			expl := fmt.Sprintf("All parts have denominator %d. The known parts add to %d/%d + %d/%d = %d/%d, so the missing part is %d/%d - %d/%d = %d/%d.",
				den, a, den, b, den, a+b, den, total, den, a+b, den, missing, den)
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: 2,
				Facts: map[string]string{"kind": "decomp_3", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "missing": strconv.Itoa(missing), "out_num": strconv.Itoa(missing), "out_den": strconv.Itoa(den)},
			}
		}
		q := fmt.Sprintf("Find the missing fraction that completes the decomposition: \\(\\frac{%d}{%d} = \\frac{%d}{%d} + \\text{?}\\)", total, den, a, den)
		expl := fmt.Sprintf("Both sides count parts of size 1/%d. Since %d + %d = %d, the missing fraction is %d/%d.", den, a, missing, total, missing, den)
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: 2,
			Facts: map[string]string{"kind": "decomp_2", "total": strconv.Itoa(total), "a": strconv.Itoa(a), "den": strconv.Itoa(den), "missing": strconv.Itoa(missing), "out_num": strconv.Itoa(missing), "out_den": strconv.Itoa(den)},
		}

	case 3:
		// 4.NF.3d: Same-denominator fraction word problems with 4 shared sceneries across
		// BOTH join-total (55%) and missing-part (45%), unified nouns, overlapping operand ranges
		// and 50/50 argument order in missing-part stories so word-blind guessing stays near baseline.
		type fracStory struct {
			joinFmt, missBigFirstFmt, missSmallFirstFmt, unit string
		}
		stories := []fracStory{
			{
				joinFmt:           "On a trail hike, you walk \\(\\frac{%d}{%d}\\) mile before lunch and \\(\\frac{%d}{%d}\\) mile after lunch. How many miles did you walk in all?",
				missBigFirstFmt:   "A trail hike is \\(\\frac{%d}{%d}\\) mile long. You have already walked \\(\\frac{%d}{%d}\\) mile. How many more miles do you need to reach the end?",
				missSmallFirstFmt: "You have already walked \\(\\frac{%d}{%d}\\) mile of a \\(\\frac{%d}{%d}\\) mile trail hike. How many more miles do you need to reach the end?",
				unit:              "mile",
			},
			{
				joinFmt:           "A harbor lantern uses \\(\\frac{%d}{%d}\\) cup of oil on Monday and \\(\\frac{%d}{%d}\\) cup of oil on Tuesday. How many cups of oil did it use in all?",
				missBigFirstFmt:   "A harbor lantern holds \\(\\frac{%d}{%d}\\) cup of oil when ready. You have poured \\(\\frac{%d}{%d}\\) cup of oil so far. How many more cups of oil do you need to add?",
				missSmallFirstFmt: "You have poured \\(\\frac{%d}{%d}\\) cup of oil into a harbor lantern that needs \\(\\frac{%d}{%d}\\) cup of oil when ready. How many more cups of oil do you need to add?",
				unit:              "cup",
			},
			{
				joinFmt:           "You join a \\(\\frac{%d}{%d}\\) yard strip of ribbon with a \\(\\frac{%d}{%d}\\) yard strip of ribbon. What is the combined length of ribbon in yards?",
				missBigFirstFmt:   "A craft project needs \\(\\frac{%d}{%d}\\) yard of ribbon in all. You already have a \\(\\frac{%d}{%d}\\) yard strip of ribbon. How many more yards of ribbon do you need?",
				missSmallFirstFmt: "You already have a \\(\\frac{%d}{%d}\\) yard strip of ribbon for a craft project that needs \\(\\frac{%d}{%d}\\) yard of ribbon in all. How many more yards of ribbon do you need?",
				unit:              "yard",
			},
			{
				joinFmt:           "A recipe combines \\(\\frac{%d}{%d}\\) cup of flour with another \\(\\frac{%d}{%d}\\) cup of flour. How many cups of flour is that altogether?",
				missBigFirstFmt:   "A recipe needs \\(\\frac{%d}{%d}\\) cup of flour in all. You have scooped \\(\\frac{%d}{%d}\\) cup of flour so far. How many more cups of flour do you still need?",
				missSmallFirstFmt: "You have scooped \\(\\frac{%d}{%d}\\) cup of flour for a recipe that needs \\(\\frac{%d}{%d}\\) cup of flour in all. How many more cups of flour do you still need?",
				unit:              "cup",
			},
		}
		st := stories[rand.Intn(len(stories))]
		joinMode := rand.Intn(20) < 11
		switch ctx.RetryFocus {
		case "frac_word_missing":
			joinMode = false
		case "frac_word_join":
			joinMode = true
		}
		var den, a, b, result int
		if joinMode {
			for {
				den = dens[rand.Intn(len(dens))]
				// Allow sums below, equal to and above 1 whole (4.NF.3d) so a+b>den overlaps missing-part draws.
				a = rand.Intn(den-1) + 1
				b = rand.Intn(den-1) + 1
				if a == b && rand.Intn(3) != 0 {
					continue
				}
				if den == 8 && ((a == 2 && b == 3) || (a == 3 && b == 2) || (a == 2 && b == 4) || (a == 4 && b == 2) || (a == 3 && b == 4) || (a == 4 && b == 3)) {
					continue
				}
				break
			}
			result = a + b
			ans := fmt.Sprintf("%d/%d", result, den)
			expl := fmt.Sprintf("Combine the two parts with denominator %d: %d/%d + %d/%d = %d/%d.", den, a, den, b, den, result, den)
			if result == den {
				ans = "1"
				expl = fmt.Sprintf("Combine the two parts with denominator %d: %d/%d + %d/%d = %d/%d = 1 whole %s.", den, a, den, b, den, result, den, st.unit)
			} else if result > den {
				w, rem := result/den, result%den
				if rem == 0 {
					ans = strconv.Itoa(w)
					expl = fmt.Sprintf("Combine the two parts with denominator %d: %d/%d + %d/%d = %d/%d = %d.", den, a, den, b, den, result, den, w)
				} else {
					expl += fmt.Sprintf(" That also equals %d %d/%d.", w, rem, den)
				}
			}
			return generator.Problem{
				Question: fmt.Sprintf(st.joinFmt, a, den, b, den), Answer: ans, Explanation: expl, KPOrdinal: 3,
				Facts: map[string]string{"kind": "word_join", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "out_num": strconv.Itoa(result), "out_den": strconv.Itoa(den)},
			}
		}
		for {
			den = dens[rand.Intn(len(dens))]
			a = rand.Intn(den-2) + 2 // total: 2..den-1 (or den)
			if rand.Intn(6) == 0 {
				a = den
			}
			b = rand.Intn(a-1) + 1 // already: 1..a-1
			if den == 8 && ((a == 7 && (b == 3 || b == 4)) || (a == 5 && (b == 2 || b == 3)) || (a == 6 && (b == 2 || b == 4))) {
				continue
			}
			break
		}
		result = a - b
		ans := fmt.Sprintf("%d/%d", result, den)
		expl := fmt.Sprintf("You need to reach %d/%d and already have %d/%d. Find the missing part: %d/%d - %d/%d = %d/%d.", a, den, b, den, a, den, b, den, result, den)
		q := fmt.Sprintf(st.missBigFirstFmt, a, den, b, den)
		if rand.Intn(2) == 1 {
			q = fmt.Sprintf(st.missSmallFirstFmt, b, den, a, den)
		}
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: 3,
			Facts: map[string]string{"kind": "word_missing", "total": strconv.Itoa(a), "part": strconv.Itoa(b), "den": strconv.Itoa(den), "out_num": strconv.Itoa(result), "out_den": strconv.Itoa(den)},
		}

	default:
		// KP 1 (4.NF.3a): Direct like-denominator addition (~12% exact-1 boundary, ~88% proper sums).
		var den, a, b int
		for {
			den = dens[rand.Intn(len(dens))]
			if rand.Intn(8) == 0 {
				a = rand.Intn(den-1) + 1
				b = den - a
			} else {
				a = rand.Intn(den-2) + 1
				b = rand.Intn(den-1-a) + 1
			}
			// Exclude worked examples 2/8 + 3/8, 2/8 + 4/8 and 3/8 + 4/8.
			if den == 8 && ((a == 2 && b == 3) || (a == 3 && b == 2) || (a == 2 && b == 4) || (a == 4 && b == 2) || (a == 3 && b == 4) || (a == 4 && b == 3)) {
				continue
			}
			break
		}
		result := a + b
		ans := fmt.Sprintf("%d/%d", result, den)
		var expl string
		if result == den {
			ans = "1"
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). Add the numerators: %d + %d = %d, giving %d/%d = 1 whole.", den, den, a, b, result, result, den)
		} else {
			expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). Add the numerators: %d + %d = %d, giving %d/%d.", den, den, a, b, result, result, den)
		}
		return generator.Problem{
			Question:    fmt.Sprintf("\\(\\frac{%d}{%d} + \\frac{%d}{%d} =\\) ?", a, den, b, den),
			Answer:      ans,
			Explanation: expl,
			KPOrdinal:   1,
			Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "op": "+", "op_ing": "adding", "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(result), "out_den": strconv.Itoa(den)},
		}
	}
}

func (g *fracOpSameDenGen) generateGrade4Sub(ctx generator.GeneratorContext) generator.Problem {
	dens := []int{4, 5, 6, 8, 10, 12}
	if ctx.Difficulty >= 0.5 {
		dens = []int{5, 6, 8, 10, 12}
	}
	mode := ctx.KPOrdinal
	if mode < 1 || mode > 2 {
		if rand.Intn(10) < 7 {
			mode = 1
		} else {
			mode = 2
		}
	}

	if mode == 2 {
		// 4.NF.3d: Same-denominator subtraction & comparison word problems on 4 shared sceneries.
		type subStory struct {
			takeFmt, cmpBigFirstFmt, cmpSmallFirstFmt string
		}
		stories := []subStory{
			{
				takeFmt:          "A lantern tank starts \\(\\frac{%d}{%d}\\) full and burns \\(\\frac{%d}{%d}\\) of a tank. What fraction of the tank is left?",
				cmpBigFirstFmt:   "Two identical lantern tanks: Tank A is \\(\\frac{%d}{%d}\\) full and Tank B is \\(\\frac{%d}{%d}\\) full. How much fuller is Tank A than Tank B?",
				cmpSmallFirstFmt: "Two identical lantern tanks: Tank A is \\(\\frac{%d}{%d}\\) full and Tank B is \\(\\frac{%d}{%d}\\) full. How much fuller is the fuller tank?",
			},
			{
				takeFmt:          "A ribbon is \\(\\frac{%d}{%d}\\) yard long. You cut off \\(\\frac{%d}{%d}\\) yard for a bow. How many yards of ribbon are left?",
				cmpBigFirstFmt:   "A blue ribbon is \\(\\frac{%d}{%d}\\) yard long and a red ribbon is \\(\\frac{%d}{%d}\\) yard long. How many yards longer is the blue ribbon?",
				cmpSmallFirstFmt: "A blue ribbon is \\(\\frac{%d}{%d}\\) yard long and a red ribbon is \\(\\frac{%d}{%d}\\) yard long. How many yards longer is the longer ribbon?",
			},
			{
				takeFmt:          "You have \\(\\frac{%d}{%d}\\) mile left on a trail and walk \\(\\frac{%d}{%d}\\) mile before stopping. How many miles remain?",
				cmpBigFirstFmt:   "North Trail is \\(\\frac{%d}{%d}\\) mile long and South Trail is \\(\\frac{%d}{%d}\\) mile long. How many miles longer is North Trail?",
				cmpSmallFirstFmt: "North Trail is \\(\\frac{%d}{%d}\\) mile long and South Trail is \\(\\frac{%d}{%d}\\) mile long. How many miles longer is the longer trail?",
			},
			{
				takeFmt:          "A pitcher holds \\(\\frac{%d}{%d}\\) cup of broth. You pour out \\(\\frac{%d}{%d}\\) cup into a bowl. How many cups remain in the pitcher?",
				cmpBigFirstFmt:   "Bowl A holds \\(\\frac{%d}{%d}\\) cup of soup and Bowl B holds \\(\\frac{%d}{%d}\\) cup of soup. How many more cups of soup does Bowl A hold?",
				cmpSmallFirstFmt: "Bowl A holds \\(\\frac{%d}{%d}\\) cup of soup and Bowl B holds \\(\\frac{%d}{%d}\\) cup of soup. How many more cups of soup are in the bowl with more soup?",
			},
		}
		st := stories[rand.Intn(len(stories))]
		var den, a, b int
		for {
			den = dens[rand.Intn(len(dens))]
			a = rand.Intn(den-2) + 2 // 2..den-1
			b = rand.Intn(a-1) + 1   // 1..a-1
			if den == 8 && a == 7 && (b == 3 || b == 4) {
				continue
			}
			break
		}
		result := a - b
		ans := fmt.Sprintf("%d/%d", result, den)
		var q, kind string
		switch rand.Intn(4) {
		case 0, 1:
			kind = "word_take"
			q = fmt.Sprintf(st.takeFmt, a, den, b, den)
		case 2:
			kind = "word_cmp"
			q = fmt.Sprintf(st.cmpBigFirstFmt, a, den, b, den)
		default:
			kind = "word_cmp_swap"
			q = fmt.Sprintf(st.cmpSmallFirstFmt, b, den, a, den)
		}
		expl := fmt.Sprintf("Subtract the smaller numerator from the larger numerator while keeping denominator %d: %d/%d - %d/%d = %d/%d.", den, a, den, b, den, result, den)
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: 2,
			Facts: map[string]string{"kind": kind, "a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "out_num": strconv.Itoa(result), "out_den": strconv.Itoa(den)},
		}
	}

	// KP 1 (4.NF.3a): Direct like-denominator subtraction (~10% exact-0 boundary, ~90% positive).
	var den, a, b int
	for {
		den = dens[rand.Intn(len(dens))]
		if rand.Intn(10) == 0 {
			a = rand.Intn(den-1) + 1
			b = a
		} else {
			a = rand.Intn(den-2) + 2
			b = rand.Intn(a-1) + 1
		}
		if den == 8 && a == 7 && (b == 3 || b == 4) {
			continue
		}
		break
	}
	result := a - b
	ans := fmt.Sprintf("%d/%d", result, den)
	var expl string
	if result == 0 {
		ans = "0"
		expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). Subtract the numerators: %d - %d = 0, leaving 0/%d = 0.", den, den, a, b, den)
	} else {
		expl = fmt.Sprintf("Both fractions count equal parts of size 1/%d (the denominator %d tells how many equal parts make 1 whole). Subtract the numerators: %d - %d = %d, giving %d/%d.", den, den, a, b, result, result, den)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("\\(\\frac{%d}{%d} - \\frac{%d}{%d} =\\) ?", a, den, b, den),
		Answer:      ans,
		Explanation: expl,
		KPOrdinal:   1,
		Facts:       map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "den": strconv.Itoa(den), "op": "-", "op_ing": "subtracting", "raw_num": strconv.Itoa(result), "raw_den": strconv.Itoa(den), "out_num": strconv.Itoa(result), "out_den": strconv.Itoa(den)},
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
	if g.wholeMul && ctx.Grade4 {
		return g.generateGrade4WholeMul(ctx)
	}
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

func (g *fracMultGen) generateGrade4WholeMul(ctx generator.GeneratorContext) generator.Problem {
	dens := []int{3, 4, 5, 6, 8, 10, 12}
	mode := ctx.KPOrdinal
	if mode < 1 || mode > 3 {
		roll := rand.Intn(20)
		switch {
		case roll < 6:
			mode = 1
		case roll < 15:
			mode = 2
		default:
			mode = 3
		}
	}
	isWorked := func(w, num, den int) bool {
		return (w == 3 && num == 2 && den == 5) ||
			(w == 4 && num == 1 && den == 2) ||
			(w == 5 && num == 1 && den == 8) ||
			(w == 4 && num == 2 && den == 3) ||
			(w == 3 && num == 3 && den == 4) ||
			(w == 6 && num == 2 && den == 3)
	}

	switch mode {
	case 1:
		// 4.NF.4a: Understand a/b as a multiple of 1/b (50% unit-fraction product w x 1/d,
		// 50% unit-fraction decomposition n/d = ? x 1/d).
		if rand.Intn(2) == 0 {
			var den, n int
			for {
				den = dens[rand.Intn(len(dens))]
				n = rand.Intn(8) + 2 // 2..9
				if n == den || isWorked(n, 1, den) {
					continue
				}
				break
			}
			var q string
			switch rand.Intn(3) {
			case 0:
				q = fmt.Sprintf("What whole number replaces the question mark? \\(\\frac{%d}{%d} = \\text{?} \\times \\frac{1}{%d}\\)", n, den, den)
			case 1:
				q = fmt.Sprintf("What whole number replaces the question mark? \\(\\frac{%d}{%d} = \\frac{1}{%d} \\times \\text{?}\\)", n, den, den)
			default:
				q = fmt.Sprintf("What whole number replaces the question mark? \\(\\text{?} \\times \\frac{1}{%d} = \\frac{%d}{%d}\\)", den, n, den)
			}
			expl := fmt.Sprintf("%d/%d means %d equal copies of 1/%d, so %d/%d = %d × 1/%d.", n, den, n, den, n, den, n, den)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(n), Explanation: expl, KPOrdinal: 1,
				Facts: map[string]string{"kind": "unit_decomp", "whole": strconv.Itoa(n), "num": "1", "den": strconv.Itoa(den)},
			}
		}
		var whole, den int
		for {
			den = dens[rand.Intn(len(dens))]
			whole = rand.Intn(8) + 2 // 2..9
			if isWorked(whole, 1, den) {
				continue
			}
			break
		}
		w, rem := whole/den, whole%den
		q := fmt.Sprintf("\\(%d \\times \\frac{1}{%d} =\\) ?", whole, den)
		if rand.Intn(2) == 1 {
			q = fmt.Sprintf("\\(\\frac{1}{%d} \\times %d =\\) ?", den, whole)
		}
		if rem == 0 {
			return generator.Problem{
				Question:    q,
				Answer:      strconv.Itoa(w),
				Explanation: fmt.Sprintf("%d groups of 1/%d make %d/%d = %d.", whole, den, whole, den, w),
				KPOrdinal:   1,
				Facts:       map[string]string{"kind": "unit_mul", "whole": strconv.Itoa(whole), "num": "1", "den": strconv.Itoa(den), "out_num": strconv.Itoa(whole), "out_den": strconv.Itoa(den), "whole_part": strconv.Itoa(w)},
			}
		}
		expl := fmt.Sprintf("%d groups of 1/%d make %d/%d.", whole, den, whole, den)
		if w > 0 {
			expl += fmt.Sprintf(" That also equals %s.", mixStr(w, rem, den))
		}
		return generator.Problem{
			Question: q, Answer: fmt.Sprintf("%d/%d", whole, den), Explanation: expl, KPOrdinal: 1,
			Facts: map[string]string{"kind": "unit_mul", "whole": strconv.Itoa(whole), "num": "1", "den": strconv.Itoa(den), "out_num": strconv.Itoa(whole), "out_den": strconv.Itoa(den)},
		}

	case 3:
		// 4.NF.4c: Word problems multiplying a fraction by a whole number across 4 shared sceneries.
		type mulStory struct {
			wFirstFmt, fFirstFmt, unit string
		}
		stories := []mulStory{
			{
				wFirstFmt: "Each of %d ferry lamps holds \\(\\frac{%d}{%d}\\) cup of oil. How many cups of oil do the lamps hold altogether?",
				fFirstFmt: "One ferry lamp holds \\(\\frac{%d}{%d}\\) cup of oil. How many cups of oil do %d identical lamps hold altogether?",
				unit:      "cup",
			},
			{
				wFirstFmt: "A hiker completes %d laps around a \\(\\frac{%d}{%d}\\) mile loop. How many miles does the hiker walk in all?",
				fFirstFmt: "One lap around a harbor loop is \\(\\frac{%d}{%d}\\) mile long. How many miles do %d full laps cover?",
				unit:      "mile",
			},
			{
				wFirstFmt: "You cut %d matching ribbon strips that are each \\(\\frac{%d}{%d}\\) yard long. What is the total length in yards?",
				fFirstFmt: "Each banner tie uses \\(\\frac{%d}{%d}\\) yard of ribbon. How many yards of ribbon do %d ties need?",
				unit:      "yard",
			},
			{
				wFirstFmt: "A baker makes %d batches of muffins using \\(\\frac{%d}{%d}\\) cup of oats per batch. How many cups of oats are used in all?",
				fFirstFmt: "One batch of muffins uses \\(\\frac{%d}{%d}\\) cup of oats. How many cups of oats do %d batches use?",
				unit:      "cup",
			},
		}
		st := stories[rand.Intn(len(stories))]
		var whole, den, num int
		for {
			den = dens[rand.Intn(len(dens))]
			whole = rand.Intn(7) + 2 // 2..8
			num = rand.Intn(den-1) + 1
			if isWorked(whole, num, den) {
				continue
			}
			break
		}
		var q string
		if rand.Intn(2) == 0 {
			q = fmt.Sprintf(st.wFirstFmt, whole, num, den)
		} else {
			q = fmt.Sprintf(st.fFirstFmt, num, den, whole)
		}
		rawNum := whole * num
		w, rem := rawNum/den, rawNum%den
		if rem == 0 {
			return generator.Problem{
				Question:    q,
				Answer:      strconv.Itoa(w),
				Explanation: fmt.Sprintf("Multiply %d equal groups of %d/%d: (%d × %d)/%d = %d/%d = %d.", whole, num, den, whole, num, den, rawNum, den, w),
				KPOrdinal:   3,
				Facts:       map[string]string{"kind": "word_mul", "whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "out_num": strconv.Itoa(rawNum), "out_den": strconv.Itoa(den), "whole_part": strconv.Itoa(w)},
			}
		}
		expl := fmt.Sprintf("Multiply %d equal groups of %d/%d: (%d × %d)/%d = %d/%d.", whole, num, den, whole, num, den, rawNum, den)
		if w > 0 {
			expl += fmt.Sprintf(" That also equals %s.", mixStr(w, rem, den))
		}
		return generator.Problem{
			Question: q, Answer: fmt.Sprintf("%d/%d", rawNum, den), Explanation: expl, KPOrdinal: 3,
			Facts: map[string]string{"kind": "word_mul", "whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "out_num": strconv.Itoa(rawNum), "out_den": strconv.Itoa(den)},
		}

	default:
		// KP 2 (4.NF.4b): Multiply any non-unit proper fraction by a whole number (~15% exact wholes).
		var whole, den, num int
		wantWhole := rand.Intn(7) == 0
		for {
			den = dens[rand.Intn(len(dens))]
			whole = rand.Intn(8) + 2   // 2..9
			num = rand.Intn(den-2) + 2 // 2..den-1 (non-unit!)
			if isWorked(whole, num, den) {
				continue
			}
			isExactWhole := (whole*num)%den == 0
			if wantWhole && !isExactWhole {
				continue
			}
			if !wantWhole && isExactWhole {
				continue
			}
			break
		}
		rawNum := whole * num
		w, rem := rawNum/den, rawNum%den
		q := fmt.Sprintf("\\(%d \\times \\frac{%d}{%d} =\\) ?", whole, num, den)
		if rand.Intn(2) == 1 {
			q = fmt.Sprintf("\\(\\frac{%d}{%d} \\times %d =\\) ?", num, den, whole)
		}
		if rem == 0 {
			return generator.Problem{
				Question:    q,
				Answer:      strconv.Itoa(w),
				Explanation: fmt.Sprintf("Multiply the whole number by the numerator and keep denominator %d: (%d × %d)/%d = %d/%d = %d.", den, whole, num, den, rawNum, den, w),
				KPOrdinal:   2,
				Facts:       map[string]string{"kind": "nonunit_mul", "whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "out_num": strconv.Itoa(rawNum), "out_den": strconv.Itoa(den), "whole_part": strconv.Itoa(w)},
			}
		}
		expl := fmt.Sprintf("Multiply the whole number by the numerator and keep denominator %d: (%d × %d)/%d = %d/%d.", den, whole, num, den, rawNum, den)
		if w > 0 {
			expl += fmt.Sprintf(" That also equals %s.", mixStr(w, rem, den))
		}
		return generator.Problem{
			Question: q, Answer: fmt.Sprintf("%d/%d", rawNum, den), Explanation: expl, KPOrdinal: 2,
			Facts: map[string]string{"kind": "nonunit_mul", "whole": strconv.Itoa(whole), "num": strconv.Itoa(num), "den": strconv.Itoa(den), "out_num": strconv.Itoa(rawNum), "out_den": strconv.Itoa(den)},
		}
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
		// Grade 4 (4.NF.3): rich denominators and wholes from d=0 upward (excl worked 2 3/4 and 3 2/5).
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
			if !(whole == 2 && num == 3 && den == 4) && !(whole == 3 && num == 2 && den == 5) {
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
		answer, answerTex := formatMixedAnswer(whole, rawRem, den)
		var expl string
		if carry == 0 {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and keep the denominator %d while adding the numerators (%d/%d + %d/%d = %d/%d). Together that makes %s.",
				w1, w2, w1+w2, den, n1, den, n2, den, fracSum, den, answer)
		} else if rawRem == 0 {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and add the like-denominator fractions (%d/%d + %d/%d = %d/%d). Since %d/%d equals 1 whole, combine %d + 1 = %d.",
				w1, w2, w1+w2, n1, den, n2, den, fracSum, den, den, den, w1+w2, whole)
		} else {
			expl = fmt.Sprintf("Add the wholes (%d + %d = %d) and add the fractions (%d/%d + %d/%d = %d/%d). Trade %d/%d for 1 whole (%d/%d = 1 %d/%d), then combine: %d + 1 %d/%d = %s.",
				w1, w2, w1+w2, n1, den, n2, den, fracSum, den, den, den, fracSum, den, rawRem, den, w1+w2, rawRem, den, answer)
		}
		facts := map[string]string{
			"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1),
			"w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2),
			"den": strconv.Itoa(den), "op": "+",
			"whole": strconv.Itoa(whole), "raw_rem": strconv.Itoa(rawRem),
			"rem": strconv.Itoa(rawRem), "rem_den": strconv.Itoa(den),
			"answer_tex":    answerTex,
			"needs_regroup": strconv.FormatBool(carry > 0),
		}
		return generator.Problem{
			Question:    fmt.Sprintf("Add the mixed numbers \\(%d \\frac{%d}{%d} + %d \\frac{%d}{%d}\\). Write your answer as a mixed number (or whole number).", w1, n1, den, w2, n2, den),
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
	answer, answerTex := formatMixedAnswer(whole, rawRem, den)
	var expl string
	if !borrow {
		if rawRem == 0 {
			expl = fmt.Sprintf("Subtract the fractions (%d/%d - %d/%d = 0) and subtract the wholes (%d - %d = %d), leaving %d.",
				n1, den, n2, den, w1, w2, whole, whole)
		} else {
			expl = fmt.Sprintf("Since %d/%d >= %d/%d, subtract the fractions (%d/%d - %d/%d = %d/%d) and subtract the wholes (%d - %d = %d). Together that leaves %s.",
				n1, den, n2, den, n1, den, n2, den, rawRem, den, w1, w2, whole, answer)
		}
	} else {
		tradedW := w1 - 1
		tradedN := n1 + den
		if whole == 0 {
			expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d + %d/%d. Subtract the wholes (%d - %d = 0) and fractions (%d/%d - %d/%d = %s).",
				n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, tradedN, den, n2, den, answer)
		} else {
			expl = fmt.Sprintf("Because %d/%d < %d/%d, trade 1 whole from %s for %d/%d: %d %d/%d becomes %d + %d/%d. Subtract the wholes (%d - %d = %d) and fractions (%d/%d - %d/%d = %d/%d), leaving %s.",
				n1, den, n2, den, g4WholeWord(w1), den, den, w1, n1, den, tradedW, tradedN, den, tradedW, w2, whole, tradedN, den, n2, den, rawRem, den, answer)
		}
	}
	facts := map[string]string{
		"w1": strconv.Itoa(w1), "n1": strconv.Itoa(n1),
		"w2": strconv.Itoa(w2), "n2": strconv.Itoa(n2),
		"den": strconv.Itoa(den), "op": "-",
		"whole": strconv.Itoa(whole), "raw_rem": strconv.Itoa(rawRem),
		"rem": strconv.Itoa(rawRem), "rem_den": strconv.Itoa(den),
		"answer_tex":   answerTex,
		"needs_borrow": strconv.FormatBool(borrow),
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Subtract the mixed numbers \\(%d \\frac{%d}{%d} - %d \\frac{%d}{%d}\\). Write your answer as a mixed number, proper fraction or whole number.", w1, n1, den, w2, n2, den),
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
