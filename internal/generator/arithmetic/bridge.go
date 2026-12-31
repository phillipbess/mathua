package arithmetic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// arithBridgeGen serves the concepts added by the 2026 content expansion.
// Every branch returns a number, and every knowledge point asks a different
// question rather than repeating the same shape with new digits.
type arithBridgeGen struct{ kind string }

func arithOrdinal(ctx generator.GeneratorContext) int {
	if ctx.KPOrdinal >= 1 && ctx.KPOrdinal <= 3 {
		return ctx.KPOrdinal
	}
	return 1 + rand.Intn(3)
}

func arithProb(o int, q, a, e string) generator.Problem {
	return generator.Problem{
		Question:    q,
		Answer:      a,
		Explanation: e,
		Facts:       map[string]string{"answer": a},
		KPOrdinal:   o,
	}
}

func (g *arithBridgeGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	o := arithOrdinal(ctx)
	switch g.kind {
	case "mult_two_by_two":
		if ctx.Grade4 {
			return grade4TwoByTwoProblem(ctx.KPOrdinal, ctx.Difficulty)
		}
		switch o {
		case 1:
			a := 12 + rand.Intn(87)
			b := 12 + rand.Intn(87)
			return arithProb(o, fmt.Sprintf("What is %d times %d? (enter a number)", a, b), strconv.Itoa(a*b), fmt.Sprintf("Split both factors: %d x %d = %d.", a, b, a*b))
		case 2:
			a := 12 + rand.Intn(40)
			b := 12 + rand.Intn(40)
			return arithProb(o, fmt.Sprintf("A number times %d equals %d. What is the number? (enter a number)", a, a*b), strconv.Itoa(b), fmt.Sprintf("Divide the product by the known factor: %d / %d = %d.", a*b, a, b))
		default:
			a := 12 + rand.Intn(30)
			b := 12 + rand.Intn(30)
			return arithProb(o, fmt.Sprintf("A warehouse has %d crates with %d items in each crate. How many items are there in total? (enter a number)", a, b), strconv.Itoa(a*b), fmt.Sprintf("Multiply crates by items per crate: %d x %d = %d.", a, b, a*b))
		}
	case "div_two_digit":
		switch o {
		case 1:
			b := 12 + rand.Intn(29)
			q := 3 + rand.Intn(10)
			return arithProb(o, fmt.Sprintf("What is %d divided by %d? (enter a number)", b*q, b), strconv.Itoa(q), fmt.Sprintf("The divisor times the quotient gives the dividend: %d x %d = %d.", b, q, b*q))
		case 2:
			b := 12 + rand.Intn(29)
			q := 4 + rand.Intn(10)
			return arithProb(o, fmt.Sprintf("A number divided by %d equals %d. What is the number? (enter a number)", b, q), strconv.Itoa(b*q), fmt.Sprintf("Multiply the divisor by the quotient: %d x %d = %d.", b, q, b*q))
		default:
			b := 12 + rand.Intn(29)
			q := 3 + rand.Intn(8)
			r := 1 + rand.Intn(b-1)
			return arithProb(o, fmt.Sprintf("What is the remainder when %d is divided by %d? (enter a number)", b*q+r, b), strconv.Itoa(r), fmt.Sprintf("%d = %d x %d + %d, so the remainder is %d.", b*q+r, b, q, r, r))
		}
	case "divisibility":
		if ctx.Grade4 {
			return grade4DivisibilityProblem(ctx.KPOrdinal)
		}
		switch o {
		case 1:
			m := []int{2, 3, 4, 5, 6, 9, 10}[rand.Intn(7)]
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 20 + rand.Intn(280)
				if nums[i]%m == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("How many of these numbers are divisible by %d: %d, %d, %d and %d? (enter a number)", m, nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("Check each number against the divisibility rule for %d. Exactly %d of the four are divisible.", m, count))
		case 2:
			a := 1 + rand.Intn(9)
			// Skip (a+c)%9 == 0 because both 0 and 9 would then be valid digits.
			c := rand.Intn(10)
			if (a+c)%9 == 0 {
				c = (c + 1) % 10
				if (a+c)%9 == 0 {
					c = (c + 1) % 10
				}
			}
			d := 9 - (a+c)%9
			return arithProb(o, fmt.Sprintf("The three-digit number %d_%d is divisible by 9. What is the missing digit? (enter a number)", a, c), strconv.Itoa(d), fmt.Sprintf("The digit sum must be a multiple of 9. With digit %d the sum is %d.", d, a+d+c))
		default:
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 30 + rand.Intn(270)
				if nums[i]%6 == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("How many of these numbers are divisible by 6: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("A number is divisible by 6 when it is divisible by both 2 and 3. Exactly %d of the four qualify.", count))
		}
	case "sub_zeros":
		g4 := ctx.Grade4
		fmtComma := func(n int) string {
			if n >= 1000 {
				return fmt.Sprintf("%d,%03d", n/1000, n%1000)
			}
			return strconv.Itoa(n)
		}
		explainSubZeros := func(a, b int) string {
			diff := a - b
			if a >= 1000 {
				th := a / 1000
				aO := a % 10
				bTh, bH, bT, bO := b/1000, (b/100)%10, (b/10)%10, b%10
				topOnes := 10 + aO
				return fmt.Sprintf("Trade 1 thousand for 10 hundreds. Trade 1 hundred for 10 tens and 1 ten for 10 ones so %s becomes %s, 9 hundreds, 9 tens and %d ones (%s + 900 + 90 + %d = %s). Subtract each column: %d − %d = %s, 9 − %d = %s, 9 − %d = %s and %d − %d = %s, giving %s. Check: %s + %s = %s.",
					fmtComma(a), g4Plural(th-1, "thousand", "thousands"), topOnes, fmtComma((th-1)*1000), topOnes, fmtComma(a),
					topOnes, bO, g4Plural(topOnes-bO, "one", "ones"),
					bT, g4Plural(9-bT, "ten", "tens"),
					bH, g4Plural(9-bH, "hundred", "hundreds"),
					th-1, bTh, g4Plural(th-1-bTh, "thousand", "thousands"),
					fmtComma(diff), fmtComma(diff), fmtComma(b), fmtComma(a))
			}
			h := a / 100
			bH, bT, bO := b/100, (b/10)%10, b%10
			if bO == 0 {
				return fmt.Sprintf("Trade 1 hundred for 10 tens so %d becomes %s and 10 tens. Subtract: 0 − 0 = 0 ones, 10 − %d = %s and %d − %d = %s, giving %d. Check: %d + %d = %d.",
					a, g4Plural(h-1, "hundred", "hundreds"), bT, g4Plural(10-bT, "ten", "tens"), h-1, bH, g4Plural(h-1-bH, "hundred", "hundreds"), diff, diff, b, a)
			}
			return fmt.Sprintf("Trade 1 hundred for 10 tens, then 1 ten for 10 ones so %d becomes %s, 9 tens and 10 ones (%d + 90 + 10 = %d). Subtract: 10 − %d = %s, 9 − %d = %s and %d − %d = %s, giving %d. Check: %d + %d = %d.",
				a, g4Plural(h-1, "hundred", "hundreds"), (h-1)*100, a, bO, g4Plural(10-bO, "one", "ones"), bT, g4Plural(9-bT, "ten", "tens"), h-1, bH, g4Plural(h-1-bH, "hundred", "hundreds"), diff, diff, b, a)
		}
		drawG4SubZeros := func() (int, int) {
			useFourDigit := ctx.Difficulty >= 0.45 || rand.Intn(2) == 0
			for {
				var a, b int
				if useFourDigit {
					th := 2 + rand.Intn(8) // 2..9
					if rand.Intn(2) == 0 {
						// Round thousand (e.g. 3,000 - 1,467)
						a = th * 1000
						bTh := rand.Intn(th) // 0..th-1
						bH := 1 + rand.Intn(9)
						bT := 1 + rand.Intn(9)
						bO := 1 + rand.Intn(9)
						b = bTh*1000 + bH*100 + bT*10 + bO
					} else {
						// Double interior zeros (e.g. 4,005 - 1,638) with ones borrow forced across both zeros.
						aO := 1 + rand.Intn(5) // 1..5
						a = th*1000 + aO
						bTh := rand.Intn(th)
						bH := 1 + rand.Intn(9)
						bT := 1 + rand.Intn(9)
						bO := aO + 1 + rand.Intn(9-aO) // strictly > aO so ones must trade through tens and hundreds
						b = bTh*1000 + bH*100 + bT*10 + bO
					}
					if a == 3000 && (b == 1458 || b == 1542) {
						continue
					}
				} else {
					a = 100 * (3 + rand.Intn(7)) // 300..900
					bH := rand.Intn(a/100 - 1)   // 0..(h-2) or up to h-1
					if bH == 0 && rand.Intn(2) == 0 {
						bH = 1
					}
					bT := 1 + rand.Intn(9)
					bO := 1 + rand.Intn(9)
					b = bH*100 + bT*10 + bO
					if b >= a-10 || (a == 400 && (b == 158 || b == 242)) {
						continue
					}
				}
				if b > 0 && b < a && g4SubCrossesInternalZero(a, b) && g4SubCrossesInternalZero(a, a-b) {
					return a, b
				}
			}
		}
		if g4 {
			if ctx.KPOrdinal == 3 {
				return g4MultiDigitSubMillionKP3(3)
			}
			if ctx.KPOrdinal == 0 {
				// Independent review/quiz mixes 3-/4-digit across zeros, missing part,
				// fundraiser story and 5-/6-digit subtraction up to 1,000,000.
				r := rand.Intn(10)
				switch {
				case r < 4:
					o = 1
				case r < 6:
					o = 2
				case r < 7:
					o = 4 // fundraiser word problem
				default:
					return g4MultiDigitSubMillionKP3(3)
				}
			}
			switch o {
			case 1:
				a, b := drawG4SubZeros()
				return arithProb(o, fmt.Sprintf("What is %s minus %s? (enter a number)", fmtComma(a), fmtComma(b)), strconv.Itoa(a-b), explainSubZeros(a, b))
			case 2:
				a, b := drawG4SubZeros()
				c := a - b
				if (a == 400 && (c == 242 || c == 158)) || (a == 3000 && (c == 1458 || c == 1542)) {
					a, b = 500, 164
					c = a - b
				}
				expl := fmt.Sprintf("Subtract %s − %s to find the missing part. %s", fmtComma(a), fmtComma(c), explainSubZeros(a, c))
				return arithProb(o, fmt.Sprintf("%s minus a number equals %s. What is the number? (enter a number)", fmtComma(a), fmtComma(c)), strconv.Itoa(b), expl)
			default:
				a, b := drawG4SubZeros()
				return arithProb(o, fmt.Sprintf("A fundraiser has a goal of %s dollars and has raised %s dollars. How many dollars are still needed? (enter a number)", fmtComma(a), fmtComma(b)), strconv.Itoa(a-b), explainSubZeros(a, b))
			}
		}
		switch o {
		case 1:
			a := 100 * (2 + rand.Intn(8))
			b := 11 + rand.Intn(a-20)
			expl := fmt.Sprintf("Borrow through the zeros, then subtract: %d - %d = %d.", a, b, a-b)
			return arithProb(o, fmt.Sprintf("What is %d minus %d? (enter a number)", a, b), strconv.Itoa(a-b), expl)
		case 2:
			a := 100 * (2 + rand.Intn(8))
			c := 11 + rand.Intn(a-20)
			expl := fmt.Sprintf("The missing subtrahend is %d - %d = %d.", a, c, a-c)
			return arithProb(o, fmt.Sprintf("%d minus a number equals %d. What is the number? (enter a number)", a, c), strconv.Itoa(a-c), expl)
		default:
			a := 100 * (3 + rand.Intn(7))
			b := 100 + rand.Intn(a-100)
			expl := fmt.Sprintf("Subtract the amount raised from the goal: %d - %d = %d.", a, b, a-b)
			return arithProb(o, fmt.Sprintf("A fundraiser has a goal of %d dollars and has raised %d dollars. How many dollars are still needed? (enter a number)", a, b), strconv.Itoa(a-b), expl)
		}
	case "fact_families":
		if ctx.Grade4 {
			return grade4FactFamiliesProblem(ctx.KPOrdinal)
		}
		switch o {
		case 1:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("What is %d times %d? (enter a number)", a, b), strconv.Itoa(a*b), fmt.Sprintf("The fact family for %d and %d has product %d.", a, b, a*b))
		case 2:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("In the fact family with product %d and one factor %d, what is the other factor? (enter a number)", a*b, a), strconv.Itoa(b), fmt.Sprintf("Divide the product by the known factor: %d / %d = %d.", a*b, a, b))
		default:
			a := 2 + rand.Intn(11)
			b := 2 + rand.Intn(11)
			return arithProb(o, fmt.Sprintf("Using the fact family of %d and %d, what is %d divided by %d? (enter a number)", a, b, a*b, b), strconv.Itoa(a), fmt.Sprintf("The related division is %d / %d = %d.", a*b, b, a))
		}
	case "place_millions":
		fmtMil := func(n int) string {
			return fmt.Sprintf("%d,%03d,%03d", n/1000000, (n/1000)%1000, n%1000)
		}
		switch o {
		case 1:
			n := 1000000 + rand.Intn(8999999)
			places := []int{1000000, 100000, 10000, 1000, 100, 10, 1}
			names := []string{"millions", "hundred-thousands", "ten-thousands", "thousands", "hundreds", "tens", "ones"}
			i := rand.Intn(7)
			d := (n / places[i]) % 10
			facts := map[string]string{
				"answer":     strconv.Itoa(d * places[i]),
				"n":          strconv.Itoa(n),
				"digit":      strconv.Itoa(d),
				"place_unit": strconv.Itoa(places[i]),
				"value":      strconv.Itoa(d * places[i]),
				"label":      names[i],
			}
			if ctx.Grade4 {
				nFmt := fmtMil(n)
				p := arithProb(o, fmt.Sprintf("In the number %s, what is the value of the digit in the %s place? (enter a number)", nFmt, names[i]), strconv.Itoa(d*places[i]), fmt.Sprintf("In %s, the digit in the %s place is %d and its place is worth %s, so its value is %s.", nFmt, names[i], d, g4FormatIntComma(places[i]), g4FormatIntComma(d*places[i])))
				p.Facts = facts
				return p
			}
			p := arithProb(o, fmt.Sprintf("In the number %d, what is the value of the digit in the %s place? (enter a number)", n, names[i]), strconv.Itoa(d*places[i]), fmt.Sprintf("The digit is %d and its place is worth %d, so its value is %d.", d, places[i], d*places[i]))
			p.Facts = facts
			return p
		case 2:
			n := 1000000 + rand.Intn(8999999)
			if ctx.Grade4 {
				nFmt := fmtMil(n)
				return arithProb(o, fmt.Sprintf("How many whole millions are in %s? (enter a number)", nFmt), strconv.Itoa(n/1000000), fmt.Sprintf("In %s, the millions period is the leading digit, which is %d.", nFmt, n/1000000))
			}
			return arithProb(o, fmt.Sprintf("How many whole millions are in %d? (enter a number)", n), strconv.Itoa(n/1000000), fmt.Sprintf("The millions period is the leading digit, which is %d.", n/1000000))
		default:
			n := 1000000 + rand.Intn(8999999)
			th := (n / 1000) % 1000
			if ctx.Grade4 {
				nFmt := fmtMil(n)
				unit := "thousands"
				if th == 1 {
					unit = "thousand"
				}
				return arithProb(o, fmt.Sprintf("In the number %s, what number is shown in the thousands period (the middle group between the commas)? (enter a number)", nFmt), strconv.Itoa(th), fmt.Sprintf("Group the digits in threes from the right (%s); the middle group shows %03d, which is %d %s.", nFmt, th, th, unit))
			}
			return arithProb(o, fmt.Sprintf("In the number %d, what is the three-digit number formed by the thousands period? (enter a number)", n), strconv.Itoa(th), fmt.Sprintf("Group the digits in threes from the right; the thousands period is %03d.", th))
		}
	case "missing_addend":
		if ctx.Grade4 {
			return grade4MissingAddendProblem(ctx.KPOrdinal)
		}
		switch o {
		case 1:
			a := 2 + rand.Intn(48)
			b := 2 + rand.Intn(48)
			return arithProb(o, fmt.Sprintf("%d plus what number equals %d? (enter a number)", a, a+b), strconv.Itoa(b), fmt.Sprintf("Subtract the known addend from the total: %d - %d = %d.", a+b, a, b))
		case 2:
			a := 100 + rand.Intn(800)
			b := 20 + rand.Intn(80)
			return arithProb(o, fmt.Sprintf("%d plus what number equals %d? (enter a number)", a, a+b), strconv.Itoa(b), fmt.Sprintf("Use the inverse operation: %d - %d = %d.", a+b, a, b))
		default:
			need := 20 + rand.Intn(70)
			have := 3 + rand.Intn(need-3)
			return arithProb(o, fmt.Sprintf("A team needs %d points and has scored %d. How many more points does it need? (enter a number)", need, have), strconv.Itoa(need-have), fmt.Sprintf("The missing addend is %d - %d = %d.", need, have, need-have))
		}
	case "estimate_quotient":
		return estimateQuotientProblem(o)
	case "factor_multiple":
		if ctx.Grade4 {
			return grade4FactorMultipleProblem(ctx.KPOrdinal, ctx.RetryFocus)
		}
		switch o {
		case 1:
			m := 3 + rand.Intn(9)
			n := 10 + rand.Intn(80)
			next := m * ((n + m - 1) / m)
			return arithProb(o, fmt.Sprintf("What is the smallest multiple of %d that is greater than or equal to %d? (enter a number)", m, n), strconv.Itoa(next), fmt.Sprintf("Divide %d by %d and round up, then multiply back: the next multiple is %d.", n, m, next))
		case 2:
			m := 3 + rand.Intn(8)
			lo := 10 + rand.Intn(40)
			hi := lo + 20 + rand.Intn(60)
			count := hi/m - (lo-1)/m
			return arithProb(o, fmt.Sprintf("How many multiples of %d lie between %d and %d inclusive? (enter a number)", m, lo, hi), strconv.Itoa(count), fmt.Sprintf("The count is floor(%d/%d) minus floor(%d/%d), which is %d.", hi, m, lo-1, m, count))
		default:
			a := 2 + rand.Intn(8)
			b := 3 + rand.Intn(9)
			lcm := a / mathutil.GCD(a, b) * b
			return arithProb(o, fmt.Sprintf("What is the least common multiple of %d and %d? (enter a number)", a, b), strconv.Itoa(lcm), fmt.Sprintf("The smallest positive common multiple of %d and %d is %d.", a, b, lcm))
		}
	case "neg_compare":
		switch o {
		case 1:
			a := -(1 + rand.Intn(30))
			b := -(1 + rand.Intn(30))
			if a == b {
				b--
			}
			larger := a
			if b > a {
				larger = b
			}
			return arithProb(o, fmt.Sprintf("Which is larger, %d or %d? (enter the larger number)", a, b), strconv.Itoa(larger), fmt.Sprintf("On the number line %d lies to the right of %d, so %d is larger.", larger, a+b-larger, larger))
		case 2:
			k := -(1 + rand.Intn(20))
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = -30 + rand.Intn(60)
				if nums[i] < k {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("How many of these numbers are less than %d: %d, %d, %d and %d? (enter a number)", k, nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("A number is less than %d when it lies further left. Exactly %d of the four qualify.", k, count))
		default:
			a := -(1 + rand.Intn(20))
			return arithProb(o, fmt.Sprintf("What is the largest integer that is less than %d? (enter a number)", a), strconv.Itoa(a-1), fmt.Sprintf("The integers decrease to the left, so the largest integer below %d is %d.", a, a-1))
		}
	case "even_odd":
		if ctx.Grade4 {
			return grade4EvenOddProblem(ctx.KPOrdinal)
		}
		switch o {
		case 1:
			nums := make([]int, 4)
			count := 0
			for i := range nums {
				nums[i] = 10 + rand.Intn(90)
				if nums[i]%2 == 0 {
					count++
				}
			}
			return arithProb(o, fmt.Sprintf("How many of these numbers are even: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]), strconv.Itoa(count), fmt.Sprintf("A number is even when its last digit is 0, 2, 4, 6 or 8. Exactly %d of the four are even.", count))
		case 2:
			a := 10 + rand.Intn(90)
			b := 10 + rand.Intn(90)
			parity := (a + b) % 2
			return arithProb(o, fmt.Sprintf("Is the sum %d + %d even or odd? Enter 0 for even and 1 for odd. (enter a number)", a, b), strconv.Itoa(parity), fmt.Sprintf("The parities are %d and %d, so the sum has parity %d.", a%2, b%2, parity))
		default:
			a := 10 + rand.Intn(90)
			b := 10 + rand.Intn(90)
			parity := (a * b) % 2
			return arithProb(o, fmt.Sprintf("Is the product %d times %d even or odd? Enter 0 for even and 1 for odd. (enter a number)", a, b), strconv.Itoa(parity), fmt.Sprintf("A product is odd only when both factors are odd, so the parity is %d.", parity))
		}
	case "standard_form":
		switch o {
		case 1:
			a := 2 + rand.Intn(8)
			b := 1 + rand.Intn(9)
			n := 3 + rand.Intn(5)
			val := (a*10 + b) * intPow10(n-1)
			return arithProb(o, fmt.Sprintf("What is %d.%d times 10 to the power %d in ordinary form? (enter a number)", a, b, n), strconv.Itoa(val), fmt.Sprintf("Move the decimal point %d places right: %d.%d becomes %d.", n, a, b, val))
		case 2:
			a := 2 + rand.Intn(8)
			b := 1 + rand.Intn(9)
			n := 3 + rand.Intn(5)
			val := (a*10 + b) * intPow10(n-1)
			return arithProb(o, fmt.Sprintf("What power of ten belongs in the standard form of %d? Write the number as %d.%d times ten to that power. (enter a number)", val, a, b), strconv.Itoa(n), fmt.Sprintf("The decimal point moves %d places left, so the exponent is %d.", n, n))
		default:
			n := 2 + rand.Intn(6)
			return arithProb(o, fmt.Sprintf("Write 0.%0*d as a power of ten. What is the exponent? (enter a number)", n, 1), strconv.Itoa(-n), fmt.Sprintf("The decimal point moves %d places right, so the exponent is minus %d.", n, n))
		}
	}
	return generator.Problem{}
}

func estimateQuotientProblem(o int) generator.Problem {
	switch o {
	case 1:
		a, b, a0, b0 := 412, 18, 400, 20
		for attempt := 0; attempt < 64; attempt++ {
			candB := 12 + rand.Intn(18)
			q := 4 + rand.Intn(20)
			// Keep the dividend above 100 so "nearest hundred" is meaningful
			// and the estimate is not rounded down to zero.
			candA := 100 + candB*q + rand.Intn(candB)
			if candA%100 == 50 || candB%10 == 5 {
				continue
			}
			candB0 := 10 * ((candB + 5) / 10)
			candA0 := 100 * ((candA + 50) / 100)
			if candB0 > 0 && candA0 > 0 && candA0%candB0 == 0 && (candA != candA0 || candB != candB0) {
				a, b, a0, b0 = candA, candB, candA0, candB0
				break
			}
		}
		est := a0 / b0
		return arithProb(o,
			fmt.Sprintf("Estimate %d divided by %d by rounding the dividend to the nearest hundred and the divisor to the nearest ten. What quotient do you get? (enter a number)", a, b),
			strconv.Itoa(est),
			fmt.Sprintf("%d rounds to %d and %d rounds to %d, so %d divided by %d is about %d divided by %d, which equals %d.", a, a0, b, b0, a, b, a0, b0, est))
	case 2:
		a, b, a0, b0 := 242, 19, 240, 20
		for attempt := 0; attempt < 64; attempt++ {
			candB := 11 + rand.Intn(20)
			q := 3 + rand.Intn(15)
			candA := candB*q + rand.Intn(candB)
			if candA%10 == 5 || candB%10 == 5 {
				continue
			}
			candB0 := 10 * ((candB + 5) / 10)
			candA0 := 10 * ((candA + 5) / 10)
			if candB0 > 0 && candA0 > 0 && candA0%candB0 == 0 && (candA != candA0 || candB != candB0) {
				a, b, a0, b0 = candA, candB, candA0, candB0
				break
			}
		}
		est := a0 / b0
		return arithProb(o,
			fmt.Sprintf("Estimate %d divided by %d by rounding both numbers to the nearest ten. What is the estimated quotient? (enter a number)", a, b),
			strconv.Itoa(est),
			fmt.Sprintf("Rounding gives %d and %d. Their quotient is %d.", a0, b0, est))
	default:
		b := 12 + rand.Intn(20)
		q := 5 + rand.Intn(20)
		return arithProb(o,
			fmt.Sprintf("What is the exact quotient when %d is divided by %d? (enter a number)", b*q, b),
			strconv.Itoa(q),
			fmt.Sprintf("The product %d x %d is %d, so the quotient is %d.", b, q, b*q, q))
	}
}

func intPow10(n int) int {
	v := 1
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}
