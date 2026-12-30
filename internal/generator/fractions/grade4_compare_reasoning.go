package fractions

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type g4CompareChoice struct {
	stem        string
	correct     string
	distractors [3]string
	explanation string
	facts       map[string]string
}

func buildG4CompareMC(item g4CompareChoice) generator.Problem {
	opts := []string{item.correct, item.distractors[0], item.distractors[1], item.distractors[2]}
	perm := rand.Perm(4)
	shuffled := make([]string, 4)
	correctIdx := 0
	for i, src := range perm {
		shuffled[i] = opts[src]
		if src == 0 {
			correctIdx = i
		}
	}
	letters := [4]string{"A", "B", "C", "D"}
	q := fmt.Sprintf("%s\n\nA) %s\n\nB) %s\n\nC) %s\n\nD) %s",
		item.stem, shuffled[0], shuffled[1], shuffled[2], shuffled[3])
	facts := map[string]string{"answer_letter": letters[correctIdx]}
	for k, v := range item.facts {
		facts[k] = v
	}
	return generator.Problem{
		Question:    q,
		Answer:      shuffled[correctIdx],
		Explanation: item.explanation,
		KPOrdinal:   2,
		Facts:       facts,
	}
}

type g4CompareDistractor struct {
	text string
	cue  string
}

// The reason, including a false reason paired with a true sign, determines
// the first cue. Keep these with the choices, never in client-visible facts.
const (
	checkHalf        = "Mark half on two equal strips. Does the reason place each fraction correctly? If both are on the same side of half, compare their distances from half."
	checkPieces      = "Draw two equal strips. Which strip has smaller pieces? Check how many pieces each fraction counts, too."
	checkNumerator   = "The top numbers count pieces. Are the pieces the same size? Shade both amounts on equal strips."
	checkDenominator = "The bottom number helps you find the size of each piece. How many pieces are shaded on each strip?"
	checkAlways      = "Test that rule on 1/4. Add 1 on top and 2 below. Is it still one fourth? Now check each original fraction against half."
	checkScale       = "Make equal-sized pieces. Multiply the top and bottom by the same number. Check both results against the reason."
	checkCuts        = "Shade a fraction on a strip. Cut each piece into smaller equal pieces. Does drawing those extra lines change how much is shaded?"
	checkGap         = "Look at what’s left unshaded on two equal strips. Check both the number and the size of the missing pieces."
	checkSide        = "Mark half on two equal strips. Which side of half is each shaded end on? How far from half is it?"
	checkHalfGap     = "Mark half on two equal strips. How far is each shaded end from half? Is one piece the same size on both strips?"
	checkAcross      = "Adding the two top numbers and the two bottom numbers gives two sums. To compare the fractions, place each one on a number line with half marked."
	checkSum         = "Adding the top and bottom numbers doesn’t measure the shaded amount. Shade each fraction on an equal strip and compare the lengths."
	checkDifference  = "Taking the same number away from the top and bottom can change the fraction. Compare the original fractions on equal strips."
)

// Grade4ComparisonReasonCue matches the displayed option after a shuffle.
// Saved or unfamiliar choices without a known reason get general guidance.
func Grade4ComparisonReasonCue(option string) string {
	for _, pair := range g4CompareReasonPool {
		for _, choice := range [...]g4CompareDistractor{pair.badSameSym, pair.wrong1, pair.wrong2} {
			if strings.EqualFold(option, choice.text) {
				return choice.cue
			}
		}
	}
	return ""
}

type g4CompareReasonSpec struct {
	aNum, aDen int
	bNum, bDen int
	sym        string
	correct    string
	badSameSym g4CompareDistractor
	wrong1     g4CompareDistractor
	wrong2     g4CompareDistractor
	expl       string
}

// g4CompareReasonPool covers 28 distinct fraction pairs (10 =, 9 <, 9 >) across
// all NC.4.NF.2 denominators (including 100) where every question has a strict
// 2-vs-2 symbol split across the four options: two options carry the true
// comparison symbol (one with valid reasoning, one with flawed reasoning) and
// two carry a false symbol. This separates correct symbol selection from
// supported mathematical justification.
var g4CompareReasonPool = []g4CompareReasonSpec{
	// 8 equal pairs (4 paired with >, 4 paired with <; including uncued 3/6 = 5/10).
	// Every distractor is mathematically false (no valid repeated-addition or
	// mediant scaling), no option uses commas and core vocabulary (both, each,
	// 1/2, half, under, over, below, past, multiplying, cutting, splitting,
	// equals) is shared across both keys and distractors.
	{
		// #1: correct strictly longest (c > b)
		aNum: 3, aDen: 6, bNum: 5, bDen: 10, sym: "=",
		correct:    "3/6 = 5/10 because both fractions equal 1/2 of the same whole",
		badSameSym: g4CompareDistractor{"3/6 = 5/10 because each fraction lies under 1/2 of the whole", checkHalf},
		wrong1:     g4CompareDistractor{"3/6 > 5/10 because sixths are bigger pieces than tenths", checkPieces},
		wrong2:     g4CompareDistractor{"3/6 > 5/10 because 3/6 is over 1/2 while 5/10 is below half", checkHalf},
		expl:       "On the same whole, 3 is half of 6 and 5 is half of 10, so 3/6 = 1/2 = 5/10.",
	},
	{
		// #2: correct middle, c > b
		aNum: 4, aDen: 8, bNum: 5, bDen: 10, sym: "=",
		correct:    "4/8 = 5/10 because each fraction equals half of the whole",
		badSameSym: g4CompareDistractor{"4/8 = 5/10 because adding 1 on top and 2 below always works", checkAlways},
		wrong1:     g4CompareDistractor{"4/8 < 5/10 because each part of 5/10 beats each part of 4/8", checkPieces},
		wrong2:     g4CompareDistractor{"4/8 < 5/10 because 4/8 is below half and 5/10 is past half", checkHalf},
		expl:       "On the same whole, 4 is half of 8 and 5 is half of 10, so 4/8 = 1/2 = 5/10.",
	},
	{
		// #3: compare a new piece with an original piece.
		aNum: 3, aDen: 6, bNum: 6, bDen: 12, sym: "=",
		correct:    "3/6 = 6/12 because multiplying both 3 and 6 by 2 makes 6/12",
		badSameSym: g4CompareDistractor{"3/6 = 6/12 because one twelfth is the same size as one sixth", checkPieces},
		wrong1:     g4CompareDistractor{"3/6 < 6/12 because multiplying by 2 doubles the shaded amount", checkCuts},
		wrong2:     g4CompareDistractor{"3/6 < 6/12 because splitting into twelve parts adds more value", checkCuts},
		expl:       "Cut each sixth into 2 equal parts. A twelfth is half as big as a sixth. Now 6 twelfths cover the same amount as 3 sixths. Both numbers double, so 3/6 = 6/12.",
	},
	{
		// #4: correct middle, c < b
		aNum: 2, aDen: 3, bNum: 8, bDen: 12, sym: "=",
		correct:    "2/3 = 8/12 because splitting each third into 4 equal parts makes 8/12",
		badSameSym: g4CompareDistractor{"2/3 = 8/12 because adding 6 to both 2 and 3 keeps value equal", checkScale},
		wrong1:     g4CompareDistractor{"2/3 < 8/12 because multiplying by 4 makes a fraction 4 times bigger", checkCuts},
		wrong2:     g4CompareDistractor{"2/3 < 8/12 because splitting into twelfths makes each part larger", checkPieces},
		expl:       "Splitting each third into 4 equal pieces gives 4 times as many parts: (2 x 4)/(3 x 4) = 8/12.",
	},
	{
		// #5: correct strictly shortest (c < b)
		aNum: 3, aDen: 4, bNum: 9, bDen: 12, sym: "=",
		correct:    "3/4 = 9/12 because multiplying 3 and 4 by 3 makes 9/12",
		badSameSym: g4CompareDistractor{"3/4 = 9/12 because each fraction sits 1 piece under 1 whole", checkGap},
		wrong1:     g4CompareDistractor{"3/4 > 9/12 because cutting into twelfths shrinks the total amount", checkCuts},
		wrong2:     g4CompareDistractor{"3/4 > 9/12 because fourths are larger pieces than twelfths", checkPieces},
		expl:       "Splitting each fourth into 3 equal pieces gives (3 x 3)/(4 x 3) = 9/12 on the same whole.",
	},
	{
		// #6: correct middle, c > b
		aNum: 2, aDen: 5, bNum: 4, bDen: 10, sym: "=",
		correct:    "2/5 = 4/10 because cutting each fifth into 2 equal parts makes 4/10",
		badSameSym: g4CompareDistractor{"2/5 = 4/10 because multiplying only the top keeps the value equal", checkScale},
		wrong1:     g4CompareDistractor{"2/5 < 4/10 because 4/10 is past half while 2/5 is below half", checkHalf},
		wrong2:     g4CompareDistractor{"2/5 < 4/10 because cutting into tenths makes the whole amount double", checkCuts},
		expl:       "Cutting each fifth in half doubles both numerator and denominator: (2 x 2)/(5 x 2) = 4/10.",
	},
	{
		// #7: correct middle, c < b
		aNum: 3, aDen: 5, bNum: 6, bDen: 10, sym: "=",
		correct:    "3/5 = 6/10 because splitting each fifth into 2 equal parts gives 6/10",
		badSameSym: g4CompareDistractor{"3/5 = 6/10 because both fractions leave 3 pieces unshaded in 1 whole", checkGap},
		wrong1:     g4CompareDistractor{"3/5 > 6/10 because 3/5 is above half while 6/10 is below half", checkHalf},
		wrong2:     g4CompareDistractor{"3/5 > 6/10 because cutting each fifth into tenths loses shaded area", checkCuts},
		expl:       "Splitting each fifth into 2 equal parts gives (3 x 2)/(5 x 2) = 6/10 on the same whole.",
	},
	{
		// #8: correct strictly shortest (c < b)
		aNum: 3, aDen: 4, bNum: 6, bDen: 8, sym: "=",
		correct:    "3/4 = 6/8 because multiplying 3 and 4 by 2 makes 6/8",
		badSameSym: g4CompareDistractor{"3/4 = 6/8 because both denominators are multiples of 4", checkDenominator},
		wrong1:     g4CompareDistractor{"3/4 > 6/8 because splitting fourths into eighths lowers the value", checkCuts},
		wrong2:     g4CompareDistractor{"3/4 > 6/8 because 3/4 equals 6/8 plus two extra eighths", checkScale},
		expl:       "Cutting each fourth in half gives twice as many pieces: (3 x 2)/(4 x 2) = 6/8.",
	},

	// 8 less-than pairs (4 paired with >, 4 paired with =), strict NC.4.NF.2 denominators.
	{
		// #9: correct strictly longest (c > b)
		aNum: 3, aDen: 8, bNum: 2, bDen: 3, sym: "<",
		correct:    "3/8 < 2/3 because 3/8 is under 1/2 and 2/3 is over 1/2",
		badSameSym: g4CompareDistractor{"3/8 < 2/3 because 3 + 2 is less than 8 + 3", checkAcross},
		wrong1:     g4CompareDistractor{"3/8 > 2/3 because 3/8 is over 1/2 and 2/3 is under 1/2", checkHalf},
		wrong2:     g4CompareDistractor{"3/8 > 2/3 because each eighth beats each third", checkPieces},
		expl:       "Use 1/2 as a benchmark: 3/8 < 4/8 = 1/2 while 2/3 = 4/6 > 3/6 = 1/2, so 3/8 < 2/3.",
	},
	{
		// #10: correct middle, c > b
		aNum: 2, aDen: 5, bNum: 5, bDen: 8, sym: "<",
		correct:    "2/5 < 5/8 because 2/5 is below half and 5/8 is past half",
		badSameSym: g4CompareDistractor{"2/5 < 5/8 because 2 + 5 is smaller than 5 + 8", checkAcross},
		wrong1:     g4CompareDistractor{"2/5 = 5/8 because multiplying 2 and 5 by 2 gives 5/8", checkScale},
		wrong2:     g4CompareDistractor{"2/5 = 5/8 because each fraction sits 3 parts under 1 whole", checkGap},
		expl:       "Use 1/2 as a benchmark: 2/5 < 1/2 (since 2 x 2 = 4 < 5) while 5/8 > 1/2 (since 2 x 5 = 10 > 8), so 2/5 < 5/8.",
	},
	{
		// #11: correct middle, c < b
		aNum: 3, aDen: 10, bNum: 4, bDen: 6, sym: "<",
		correct:    "3/10 < 4/6 because 3/10 is under 1/2 while 4/6 is over 1/2",
		badSameSym: g4CompareDistractor{"3/10 < 4/6 because 3 is smaller than 4 regardless of piece size", checkNumerator},
		wrong1:     g4CompareDistractor{"3/10 > 4/6 because 3/10 is past half while 4/6 is below half", checkHalf},
		wrong2:     g4CompareDistractor{"3/10 > 4/6 because each tenth is bigger than each sixth", checkPieces},
		expl:       "Use 1/2 as a benchmark: 3/10 < 5/10 = 1/2 while 4/6 > 3/6 = 1/2, so 3/10 < 4/6.",
	},
	{
		// #12: correct strictly longest (c > b)
		aNum: 3, aDen: 8, bNum: 3, bDen: 5, sym: "<",
		correct:    "3/8 < 3/5 because both take 3 parts and eighths are smaller",
		badSameSym: g4CompareDistractor{"3/8 < 3/5 because 3 plus 8 is more than 3 plus 5", checkSum},
		wrong1:     g4CompareDistractor{"3/8 > 3/5 because both take 3 parts and 8 is larger than 5", checkPieces},
		wrong2:     g4CompareDistractor{"3/8 > 3/5 because each eighth beats each fifth in size", checkPieces},
		expl:       "Both fractions have 3 pieces, and cutting the same whole into 8 parts makes smaller pieces than 5 parts, so 3/8 < 3/5.",
	},
	{
		// #13: correct middle, c < b
		aNum: 2, aDen: 8, bNum: 2, bDen: 5, sym: "<",
		correct:    "2/8 < 2/5 because each takes 2 parts and eighths are smaller",
		badSameSym: g4CompareDistractor{"2/8 < 2/5 because 8 minus 2 leaves a bigger gap than 5 minus 2", checkGap},
		wrong1:     g4CompareDistractor{"2/8 = 2/5 because both take 2 pieces from the same whole", checkNumerator},
		wrong2:     g4CompareDistractor{"2/8 = 2/5 because both fractions are below 1/2 on the number line", checkHalf},
		expl:       "Both fractions take 2 pieces, and eighths are smaller pieces than fifths on the same whole, so 2/8 < 2/5.",
	},
	{
		// #14: correct strictly shortest (c < b)
		aNum: 5, aDen: 12, bNum: 2, bDen: 3, sym: "<",
		correct:    "5/12 < 2/3 because 2/3 equals 8/12 above 5/12",
		badSameSym: g4CompareDistractor{"5/12 < 2/3 because adding 5 and 12 beats adding 2 and 3", checkSum},
		wrong1:     g4CompareDistractor{"5/12 > 2/3 because 2/3 equals 4/12 which is under 5/12", checkScale},
		wrong2:     g4CompareDistractor{"5/12 > 2/3 because 5 shaded pieces beat 2 of any size", checkNumerator},
		expl:       "Rewrite 2/3 in twelfths: 2/3 = 8/12. Since 5/12 < 8/12, we have 5/12 < 2/3.",
	},
	{
		// #15: correct middle, c > b
		aNum: 4, aDen: 10, bNum: 3, bDen: 5, sym: "<",
		correct:    "4/10 < 3/5 because 3/5 equals 6/10 which is over 4/10",
		badSameSym: g4CompareDistractor{"4/10 < 3/5 because 4 + 10 is greater than 3 + 5", checkSum},
		wrong1:     g4CompareDistractor{"4/10 = 3/5 because 3/5 equals 4/10 on the same whole", checkScale},
		wrong2:     g4CompareDistractor{"4/10 = 3/5 because each fraction sits one piece from half", checkSide},
		expl:       "Rewrite 3/5 in tenths: 3/5 = 6/10. Since 4/10 < 6/10, we have 4/10 < 3/5.",
	},
	{
		// #16: correct strictly shortest (c < b)
		aNum: 5, aDen: 8, bNum: 3, bDen: 4, sym: "<",
		correct:    "5/8 < 3/4 because 3/4 equals 6/8 above 5/8",
		badSameSym: g4CompareDistractor{"5/8 < 3/4 because 5 plus 8 is larger than 3 plus 4", checkSum},
		wrong1:     g4CompareDistractor{"5/8 = 3/4 because 3/4 equals 5/8 when cut into eighths", checkScale},
		wrong2:     g4CompareDistractor{"5/8 = 3/4 because both are one piece above half", checkHalfGap},
		expl:       "Rewrite 3/4 in eighths: 3/4 = 6/8. Since 5/8 < 6/8, we have 5/8 < 3/4.",
	},

	// 8 greater-than pairs (4 paired with <, 4 paired with =), strict NC.4.NF.2 denominators.
	{
		// #17: correct middle, c < b
		aNum: 5, aDen: 8, bNum: 2, bDen: 5, sym: ">",
		correct:    "5/8 > 2/5 because 5/8 is over 1/2 while 2/5 is under 1/2",
		badSameSym: g4CompareDistractor{"5/8 > 2/5 because 8 is larger than 5 in the denominators", checkDenominator},
		wrong1:     g4CompareDistractor{"5/8 = 2/5 because both sit above 1/2 on the same whole", checkHalf},
		wrong2:     g4CompareDistractor{"5/8 = 2/5 because subtracting 3 from 5 and 8 gives 2/5", checkDifference},
		expl:       "Use 1/2 as a benchmark: 5/8 > 4/8 = 1/2 while 2/5 < 1/2, so 5/8 > 2/5.",
	},
	{
		// #18: correct strictly longest (c > b)
		aNum: 3, aDen: 5, bNum: 4, bDen: 10, sym: ">",
		correct:    "3/5 > 4/10 because 3/5 equals 6/10 which is greater than 4/10",
		badSameSym: g4CompareDistractor{"3/5 > 4/10 because fifths beat tenths for every numerator", checkPieces},
		wrong1:     g4CompareDistractor{"3/5 < 4/10 because 3/5 equals 3/10 which is under 4/10", checkScale},
		wrong2:     g4CompareDistractor{"3/5 < 4/10 because 4 shaded parts always beat 3", checkNumerator},
		expl:       "Rewrite 3/5 in tenths: 3/5 = 6/10. Since 6/10 > 4/10, we have 3/5 > 4/10.",
	},
	{
		// #19: correct strictly longest (c > b)
		aNum: 5, aDen: 8, bNum: 5, bDen: 12, sym: ">",
		correct:    "5/8 > 5/12 because both take 5 parts and eighths are larger",
		badSameSym: g4CompareDistractor{"5/8 > 5/12 because 5 + 8 is less than 5 + 12", checkSum},
		wrong1:     g4CompareDistractor{"5/8 < 5/12 because both take 5 parts and 12 beats 8", checkPieces},
		wrong2:     g4CompareDistractor{"5/8 < 5/12 because each twelfth is larger than each eighth", checkPieces},
		expl:       "Both fractions have 5 pieces, and eighths are larger pieces than twelfths on the same whole, so 5/8 > 5/12.",
	},
	{
		// #20: correct middle, c > b
		aNum: 5, aDen: 6, bNum: 5, bDen: 8, sym: ">",
		correct:    "5/6 > 5/8 because each takes 5 parts and sixths are larger",
		badSameSym: g4CompareDistractor{"5/6 > 5/8 because 5 + 6 is less than 5 + 8", checkSum},
		wrong1:     g4CompareDistractor{"5/6 = 5/8 because both take 5 pieces of the same whole", checkNumerator},
		wrong2:     g4CompareDistractor{"5/6 = 5/8 because both fractions lie above half on the number line", checkHalf},
		expl:       "Both fractions take 5 pieces, and sixths are larger pieces than eighths, so 5/6 > 5/8.",
	},
	{
		// #21: correct strictly longest (c > b)
		aNum: 3, aDen: 4, bNum: 7, bDen: 12, sym: ">",
		correct:    "3/4 > 7/12 because 3/4 rewrites as 9/12 which is greater than 7/12",
		badSameSym: g4CompareDistractor{"3/4 > 7/12 because fourths beat twelfths for every numerator", checkPieces},
		wrong1:     g4CompareDistractor{"3/4 < 7/12 because 3/4 equals 6/12 which is under 7/12", checkScale},
		wrong2:     g4CompareDistractor{"3/4 < 7/12 because 7 shaded pieces always beat 3", checkNumerator},
		expl:       "Rewrite 3/4 in twelfths: 3/4 = 9/12. Since 9/12 > 7/12, we have 3/4 > 7/12.",
	},
	{
		// #22: correct middle, c > b
		aNum: 5, aDen: 6, bNum: 7, bDen: 12, sym: ">",
		correct:    "5/6 > 7/12 because 5/6 matches 10/12 above 7/12",
		badSameSym: g4CompareDistractor{"5/6 > 7/12 because 5 + 6 is less than 7 + 12", checkSum},
		wrong1:     g4CompareDistractor{"5/6 = 7/12 because multiplying 5 and 6 by 2 gives 7/12", checkScale},
		wrong2:     g4CompareDistractor{"5/6 = 7/12 because both fractions lie past 1/2 on the line", checkHalf},
		expl:       "Rewrite 5/6 in twelfths: 5/6 = 10/12. Since 10/12 > 7/12, we have 5/6 > 7/12.",
	},
	{
		// #23: correct strictly longest (c > b)
		aNum: 7, aDen: 10, bNum: 1, bDen: 3, sym: ">",
		correct:    "7/10 > 1/3 because 7/10 is above 1/2 and 1/3 is below 1/2",
		badSameSym: g4CompareDistractor{"7/10 > 1/3 because 10 is larger than 3 on bottom", checkDenominator},
		wrong1:     g4CompareDistractor{"7/10 = 1/3 because both sit under 1/2 on the number line", checkHalf},
		wrong2:     g4CompareDistractor{"7/10 = 1/3 because both sit above half on the number line", checkHalf},
		expl:       "Use 1/2 as a benchmark: 7/10 > 5/10 = 1/2 while 1/3 < 1/2, so 7/10 > 1/3.",
	},
	{
		// #24: correct strictly shortest (c < b)
		aNum: 4, aDen: 6, bNum: 3, bDen: 8, sym: ">",
		correct:    "4/6 > 3/8 because 4/6 is past half and 3/8 is below half",
		badSameSym: g4CompareDistractor{"4/6 > 3/8 because 4 is bigger than 3 regardless of part size", checkNumerator},
		wrong1:     g4CompareDistractor{"4/6 < 3/8 because 4/6 is under 1/2 while 3/8 is over 1/2", checkHalf},
		wrong2:     g4CompareDistractor{"4/6 < 3/8 because each eighth is bigger than each sixth", checkPieces},
		expl:       "Use 1/2 as a benchmark: 4/6 > 3/6 = 1/2 while 3/8 < 4/8 = 1/2, so 4/6 > 3/8.",
	},
	// 4 denominator-100 pairs (2 =, 1 <, 1 >) completing NC.4.NF.2 coverage.
	{
		// #25: correct middle, c > b
		aNum: 3, aDen: 10, bNum: 30, bDen: 100, sym: "=",
		correct:    "3/10 = 30/100 because 3 tenths equals 30 hundredths on the same whole",
		badSameSym: g4CompareDistractor{"3/10 = 30/100 because both denominators are multiples of 10", checkDenominator},
		wrong1:     g4CompareDistractor{"3/10 < 30/100 because 30 hundredths is over 1/2 while 3 tenths is under 1/2", checkHalf},
		wrong2:     g4CompareDistractor{"3/10 < 30/100 because cutting into hundredths makes the shaded amount bigger", checkCuts},
		expl:       "Cutting each tenth into 10 equal parts multiplies both numerator and denominator by 10: 3/10 = 30/100.",
	},
	{
		// #26: correct strictly shortest (c < b)
		aNum: 6, aDen: 10, bNum: 60, bDen: 100, sym: "=",
		correct:    "6/10 = 60/100 because multiplying 6 and 10 by 10 makes 60/100",
		badSameSym: g4CompareDistractor{"6/10 = 60/100 because one hundredth is the same size as one tenth", checkPieces},
		wrong1:     g4CompareDistractor{"6/10 > 60/100 because splitting tenths into hundredths lowers the value", checkCuts},
		wrong2:     g4CompareDistractor{"6/10 > 60/100 because 6/10 is over 1/2 while 60/100 is below half", checkHalf},
		expl:       "Cut each tenth into 10 equal parts. Each piece is smaller. Now 10 hundredths make one tenth. So 60 hundredths cover the same amount as 6 tenths. Multiply both numbers by 10 to get 6/10 = 60/100.",
	},
	{
		// #27: correct middle, c < b
		aNum: 4, aDen: 10, bNum: 45, bDen: 100, sym: "<",
		correct:    "4/10 < 45/100 because 4/10 equals 40/100 below 45/100",
		badSameSym: g4CompareDistractor{"4/10 < 45/100 because 4 is smaller than 45 regardless of piece size", checkNumerator},
		wrong1:     g4CompareDistractor{"4/10 > 45/100 because tenths beat hundredths for every numerator", checkPieces},
		wrong2:     g4CompareDistractor{"4/10 > 45/100 because 4/10 equals 50/100 above 45/100", checkScale},
		expl:       "Rewrite 4/10 in hundredths: 4/10 = 40/100. Since 40/100 < 45/100, we have 4/10 < 45/100.",
	},
	{
		// #28: correct strictly longest (c > b)
		aNum: 7, aDen: 10, bNum: 65, bDen: 100, sym: ">",
		correct:    "7/10 > 65/100 because 7/10 equals 70/100 which is greater than 65/100",
		badSameSym: g4CompareDistractor{"7/10 > 65/100 because tenths beat hundredths for every numerator", checkPieces},
		wrong1:     g4CompareDistractor{"7/10 = 65/100 because multiplying 7 and 10 by 10 gives 65/100", checkScale},
		wrong2:     g4CompareDistractor{"7/10 = 65/100 because both fractions lie past 1/2 on the number line", checkHalf},
		expl:       "Rewrite 7/10 in hundredths: 7/10 = 70/100. Since 70/100 > 65/100, we have 7/10 > 65/100.",
	},
}

type g4WholeSizeSpec struct {
	stem    string
	nameA   string
	nameB   string
	outcome string // "a", "b", "equal", "unknown"
	expl    string
}

// g4WholeSizePool covers 32 scenarios split evenly (8 each) across all four
// outcomes: unknown whole sizes (cannot compare actual amounts from fraction
// symbols alone) vs known different whole sizes where A > B, B > A or A = B.
var g4WholeSizePool = []g4WholeSizeSpec{
	// 8 unknown whole sizes (including equivalent and unequal fractions; avoids worked pizza example).
	{
		stem:  "Maya ate 2/3 of a fruit tart and Noah ate 3/5 of a different fruit tart. The tart sizes are not given. Who ate the larger amount of tart?",
		nameA: "Maya", nameB: "Noah", outcome: "unknown",
		expl: "Without knowing the sizes of the two fruit tarts, 3/5 of a large tart could be more than 2/3 of a tiny tart. We cannot tell without knowing both whole sizes.",
	},
	{
		stem:  "Eli drank 2/3 of a water bottle and Tessa drank 1/2 of a different water bottle. The bottle sizes are unknown. Who drank the larger amount?",
		nameA: "Eli", nameB: "Tessa", outcome: "unknown",
		expl: "Fractions compare actual amounts directly only when they refer to the same-size whole. Because the two bottle sizes are unknown, we cannot tell who drank more.",
	},
	{
		stem:  "Jada painted 3/6 of one wooden fence and Leo painted 5/10 of another wooden fence. The fence lengths are not given. Who painted the larger length?",
		nameA: "Jada", nameB: "Leo", outcome: "unknown",
		expl: "As numbers, 3/6 = 5/10 = 1/2, yet the two fences might have different lengths. Without knowing both fence lengths, we cannot tell who painted more.",
	},
	{
		stem:  "Sam read 1/4 of a chapter book and Nora read 3/4 of a different chapter book. The page counts are not given. Who read more pages?",
		nameA: "Sam", nameB: "Nora", outcome: "unknown",
		expl: "One fourth of a 400-page book (100 pages) is more than three fourths of an 80-page book (60 pages). Without knowing both whole sizes, we cannot tell.",
	},
	{
		stem:  "Priya used 2/5 of a bag of trail mix and Owen used 4/5 of a different bag of trail mix. The bag weights are unknown. Who used more trail mix?",
		nameA: "Priya", nameB: "Owen", outcome: "unknown",
		expl: "As numbers, 4/5 > 2/5, yet the actual trail mix weights depend on each bag. For example, 2/5 of a 25-ounce bag is 10 ounces while 4/5 of a 10-ounce bag is 8 ounces, and swapping bags reverses who used more. Because the bag weights are unknown, we cannot tell who used more.",
	},
	{
		stem:  "Ava mowed 1/2 of one yard and Caleb mowed 2/4 of a different yard. The yard areas are not given. Who mowed the larger area?",
		nameA: "Ava", nameB: "Caleb", outcome: "unknown",
		expl: "Both fractions equal 1/2, yet one yard could be much larger than the other. We cannot tell without knowing both whole sizes.",
	},
	{
		stem:  "Mateo cut 5/8 of a ribbon roll and Chloe cut 3/8 of a different ribbon roll. The roll lengths are not given. Who cut the longer piece?",
		nameA: "Mateo", nameB: "Chloe", outcome: "unknown",
		expl: "As numbers, 5/8 > 3/8, yet the actual piece lengths depend on each roll. With 16-inch and 8-inch rolls, 5/8 of 16 is 10 inches and 3/8 of 8 is 3 inches; swapping rolls gives 5 inches and 6 inches. Without knowing both roll lengths, we cannot tell who cut more.",
	},
	{
		stem:  "Zoe filled 4/6 of a pitcher and Liam filled 2/3 of another pitcher. The pitcher sizes are not given. Who poured more water?",
		nameA: "Zoe", nameB: "Liam", outcome: "unknown",
		expl: "Although 4/6 and 2/3 are equivalent fractions, the two pitchers may hold different amounts. We cannot tell without knowing both whole sizes.",
	},

	// 8 known different wholes where first person has the larger actual amount.
	{
		stem:  "Maya cut 1/2 of an 8-inch ribbon and Noah cut 1/4 of a 12-inch ribbon. Who has the larger amount of ribbon?",
		nameA: "Maya", nameB: "Noah", outcome: "a",
		expl: "Both whole sizes are known: Maya cut 1/2 of 8 = 4 inches and Noah cut 1/4 of 12 = 3 inches. Since 4 > 3, Maya has the larger amount.",
	},
	{
		stem:  "Eli walked 1/3 of an 18-mile trail and Tessa walked 1/2 of a 10-mile trail. Who walked the larger distance?",
		nameA: "Eli", nameB: "Tessa", outcome: "a",
		expl: "Even though 1/3 < 1/2, the wholes are known: Eli walked 1/3 of 18 = 6 miles and Tessa walked 1/2 of 10 = 5 miles. Since 6 > 5, Eli walked farther.",
	},
	{
		stem:  "Jada used 1/4 of a 20-foot rope and Leo used 2/3 of a 6-foot rope. Who used the larger length of rope?",
		nameA: "Jada", nameB: "Leo", outcome: "a",
		expl: "Find each actual length: Jada used 1/4 of 20 = 5 feet and Leo used 2/3 of 6 = 4 feet. Since 5 > 4, Jada used the larger length.",
	},
	{
		stem:  "Sam read 3/4 of a 12-page booklet and Nora read 1/2 of a 16-page booklet. Who read the larger number of pages?",
		nameA: "Sam", nameB: "Nora", outcome: "a",
		expl: "Find each actual count: Sam read 3/4 of 12 = 9 pages and Nora read 1/2 of 16 = 8 pages. Since 9 > 8, Sam read more pages.",
	},
	{
		stem:  "Priya poured 2/5 of a 25-cup cooler and Owen poured 3/4 of a 12-cup jug. Who poured the larger amount?",
		nameA: "Priya", nameB: "Owen", outcome: "a",
		expl: "Find each actual amount: Priya poured 2/5 of 25 = 10 cups and Owen poured 3/4 of 12 = 9 cups. Since 10 > 9, Priya poured more.",
	},
	{
		stem:  "Ava painted 1/2 of a 14-foot wall and Caleb painted 3/4 of an 8-foot wall. Who painted the larger length?",
		nameA: "Ava", nameB: "Caleb", outcome: "a",
		expl: "Find each actual length: Ava painted 1/2 of 14 = 7 feet and Caleb painted 3/4 of 8 = 6 feet. Since 7 > 6, Ava painted more.",
	},
	{
		stem:  "Mateo picked 2/3 of a 15-pound crate and Chloe picked 3/4 of a 12-pound crate. Who picked the larger weight?",
		nameA: "Mateo", nameB: "Chloe", outcome: "a",
		expl: "Find each actual weight: Mateo picked 2/3 of 15 = 10 pounds and Chloe picked 3/4 of 12 = 9 pounds. Since 10 > 9, Mateo picked more.",
	},
	{
		stem:  "Zoe watered 1/5 of a 30-foot garden bed and Liam watered 1/2 of a 10-foot garden bed. Who watered the larger length?",
		nameA: "Zoe", nameB: "Liam", outcome: "a",
		expl: "Find each actual length: Zoe watered 1/5 of 30 = 6 feet and Liam watered 1/2 of 10 = 5 feet. Since 6 > 5, Zoe watered more.",
	},

	// 8 known different wholes where second person has the larger actual amount.
	{
		stem:  "Maya cut 1/2 of a 10-inch ribbon and Noah cut 1/3 of an 18-inch ribbon. Who has the larger amount of ribbon?",
		nameA: "Maya", nameB: "Noah", outcome: "b",
		expl: "Both whole sizes are known: Maya cut 1/2 of 10 = 5 inches and Noah cut 1/3 of 18 = 6 inches. Since 6 > 5, Noah has the larger amount.",
	},
	{
		stem:  "Eli walked 3/4 of an 8-mile trail and Tessa walked 1/2 of a 14-mile trail. Who walked the larger distance?",
		nameA: "Eli", nameB: "Tessa", outcome: "b",
		expl: "Find each actual distance: Eli walked 3/4 of 8 = 6 miles and Tessa walked 1/2 of 14 = 7 miles. Since 7 > 6, Tessa walked farther.",
	},
	{
		stem:  "Jada used 2/3 of a 9-foot rope and Leo used 1/2 of a 16-foot rope. Who used the larger length of rope?",
		nameA: "Jada", nameB: "Leo", outcome: "b",
		expl: "Find each actual length: Jada used 2/3 of 9 = 6 feet and Leo used 1/2 of 16 = 8 feet. Since 8 > 6, Leo used more.",
	},
	{
		stem:  "Sam read 3/5 of a 10-page booklet and Nora read 1/4 of a 28-page booklet. Who read the larger number of pages?",
		nameA: "Sam", nameB: "Nora", outcome: "b",
		expl: "Find each actual count: Sam read 3/5 of 10 = 6 pages and Nora read 1/4 of 28 = 7 pages. Since 7 > 6, Nora read more.",
	},
	{
		stem:  "Priya poured 3/4 of an 8-cup jug and Owen poured 2/5 of a 20-cup cooler. Who poured the larger amount?",
		nameA: "Priya", nameB: "Owen", outcome: "b",
		expl: "Find each actual amount: Priya poured 3/4 of 8 = 6 cups and Owen poured 2/5 of 20 = 8 cups. Since 8 > 6, Owen poured more.",
	},
	{
		stem:  "Ava painted 2/3 of a 6-foot wall and Caleb painted 1/4 of a 20-foot wall. Who painted the larger length?",
		nameA: "Ava", nameB: "Caleb", outcome: "b",
		expl: "Find each actual length: Ava painted 2/3 of 6 = 4 feet and Caleb painted 1/4 of 20 = 5 feet. Since 5 > 4, Caleb painted more.",
	},
	{
		stem:  "Mateo picked 3/4 of a 12-pound crate and Chloe picked 2/3 of an 18-pound crate. Who picked the larger weight?",
		nameA: "Mateo", nameB: "Chloe", outcome: "b",
		expl: "Find each actual weight: Mateo picked 3/4 of 12 = 9 pounds and Chloe picked 2/3 of 18 = 12 pounds. Since 12 > 9, Chloe picked more.",
	},
	{
		stem:  "Zoe watered 1/2 of an 8-foot garden bed and Liam watered 1/4 of a 24-foot garden bed. Who watered the larger length?",
		nameA: "Zoe", nameB: "Liam", outcome: "b",
		expl: "Find each actual length: Zoe watered 1/2 of 8 = 4 feet and Liam watered 1/4 of 24 = 6 feet. Since 6 > 4, Liam watered more.",
	},

	// 8 known different wholes where both actual amounts are equal.
	{
		stem:  "Maya cut 1/2 of a 6-inch ribbon and Noah cut 1/4 of a 12-inch ribbon. Who has the larger amount of ribbon?",
		nameA: "Maya", nameB: "Noah", outcome: "equal",
		expl: "Find each actual length: Maya cut 1/2 of 6 = 3 inches and Noah cut 1/4 of 12 = 3 inches. Both amounts are equal.",
	},
	{
		stem:  "Eli walked 2/3 of a 9-mile trail and Tessa walked 1/2 of a 12-mile trail. Who walked the larger distance?",
		nameA: "Eli", nameB: "Tessa", outcome: "equal",
		expl: "Find each actual distance: Eli walked 2/3 of 9 = 6 miles and Tessa walked 1/2 of 12 = 6 miles. Both amounts are equal.",
	},
	{
		stem:  "Jada used 3/4 of an 8-foot rope and Leo used 1/2 of a 12-foot rope. Who used the larger length of rope?",
		nameA: "Jada", nameB: "Leo", outcome: "equal",
		expl: "Find each actual length: Jada used 3/4 of 8 = 6 feet and Leo used 1/2 of 12 = 6 feet. Both amounts are equal.",
	},
	{
		stem:  "Sam read 1/3 of a 12-page booklet and Nora read 1/4 of a 16-page booklet. Who read the larger number of pages?",
		nameA: "Sam", nameB: "Nora", outcome: "equal",
		expl: "Find each actual count: Sam read 1/3 of 12 = 4 pages and Nora read 1/4 of 16 = 4 pages. Both amounts are equal.",
	},
	{
		stem:  "Priya poured 2/5 of a 15-cup cooler and Owen poured 3/4 of an 8-cup jug. Who poured the larger amount?",
		nameA: "Priya", nameB: "Owen", outcome: "equal",
		expl: "Find each actual amount: Priya poured 2/5 of 15 = 6 cups and Owen poured 3/4 of 8 = 6 cups. Both amounts are equal.",
	},
	{
		stem:  "Ava painted 1/2 of a 10-foot wall and Caleb painted 1/4 of a 20-foot wall. Who painted the larger length?",
		nameA: "Ava", nameB: "Caleb", outcome: "equal",
		expl: "Find each actual length: Ava painted 1/2 of 10 = 5 feet and Caleb painted 1/4 of 20 = 5 feet. Both amounts are equal.",
	},
	{
		stem:  "Mateo picked 3/5 of a 15-pound crate and Chloe picked 3/4 of a 12-pound crate. Who picked the larger weight?",
		nameA: "Mateo", nameB: "Chloe", outcome: "equal",
		expl: "Find each actual weight: Mateo picked 3/5 of 15 = 9 pounds and Chloe picked 3/4 of 12 = 9 pounds. Both amounts are equal.",
	},
	{
		stem:  "Zoe watered 1/3 of an 18-foot garden bed and Liam watered 2/5 of a 15-foot garden bed. Who watered the larger length?",
		nameA: "Zoe", nameB: "Liam", outcome: "equal",
		expl: "Find each actual length: Zoe watered 1/3 of 18 = 6 feet and Liam watered 2/5 of 15 = 6 feet. Both amounts are equal.",
	},
}

// grade4FracCompareReasoningProblem generates KP 2 problems for frac.ops.compare
// (NC.4.NF.2): uncued equality/order justification (50%) and whole-size reasoning
// distinguishing unknown wholes from known different wholes (50%).
func grade4FracCompareReasoningProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		sp := g4CompareReasonPool[rand.Intn(len(g4CompareReasonPool))]
		stem := fmt.Sprintf("On the same whole, which statement gives a valid reason comparing \\(\\frac{%d}{%d}\\) and \\(\\frac{%d}{%d}\\)?",
			sp.aNum, sp.aDen, sp.bNum, sp.bDen)
		return buildG4CompareMC(g4CompareChoice{
			stem:        stem,
			correct:     sp.correct,
			distractors: [3]string{sp.badSameSym.text, sp.wrong1.text, sp.wrong2.text},
			explanation: sp.expl,
			facts: map[string]string{
				"kind":  "compare_reason",
				"a_num": strconv.Itoa(sp.aNum),
				"a_den": strconv.Itoa(sp.aDen),
				"b_num": strconv.Itoa(sp.bNum),
				"b_den": strconv.Itoa(sp.bDen),
				"op":    sp.sym,
			},
		})
	}
	ws := g4WholeSizePool[rand.Intn(len(g4WholeSizePool))]
	optA := fmt.Sprintf("%s has the larger amount", ws.nameA)
	optB := fmt.Sprintf("%s has the larger amount", ws.nameB)
	optEq := "Both amounts are equal"
	optUnk := "Cannot tell without knowing both whole sizes"
	var correct string
	var dists [3]string
	switch ws.outcome {
	case "a":
		correct = optA
		dists = [3]string{optB, optEq, optUnk}
	case "b":
		correct = optB
		dists = [3]string{optA, optEq, optUnk}
	case "equal":
		correct = optEq
		dists = [3]string{optA, optB, optUnk}
	default:
		correct = optUnk
		dists = [3]string{optA, optB, optEq}
	}
	return buildG4CompareMC(g4CompareChoice{
		stem:        ws.stem,
		correct:     correct,
		distractors: dists,
		explanation: ws.expl,
		facts: map[string]string{
			"kind":    "whole_size",
			"outcome": ws.outcome,
		},
	})
}
