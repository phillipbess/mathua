package arithmetic

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// g4PlaceThousandsKP2 serves Grade 4 (4.NBT.1) 10x place-value shift items:
// comparing the same digit in two places of one number, across two numbers or
// finding the value 10 times as great as a highlighted digit.
func g4PlaceThousandsKP2(kp int) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		return g4PlaceThousandsRatioSame(kp)
	case 1:
		return g4PlaceThousandsRatioPair(kp)
	default:
		return g4PlaceThousandsTenTimesVal(kp)
	}
}

func g4PlaceThousandsRatioSame(kp int) generator.Problem {
	units := [4]int{1000, 100, 10, 1}
	names := [4]string{"thousands", "hundreds", "tens", "ones"}
	var hi, lo int
	r := rand.Intn(10)
	switch {
	case r < 5: // 50%: adjacent places -> 10
		hi = rand.Intn(3)
		lo = hi + 1
	case r < 8: // 30%: 2 places apart -> 100
		hi = rand.Intn(2)
		lo = hi + 2
	default: // 20%: 3 places apart -> 1000
		hi, lo = 0, 3
	}
	var d, n int
	for {
		d = 2 + rand.Intn(8) // 2..9
		pool := make([]int, 0, 8)
		for x := 1; x <= 9; x++ {
			if x != d {
				pool = append(pool, x)
			}
		}
		rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		digs := [4]int{}
		pi := 0
		for i := 0; i < 4; i++ {
			if i == hi || i == lo {
				digs[i] = d
			} else {
				digs[i] = pool[pi]
				pi++
			}
		}
		n = digs[0]*1000 + digs[1]*100 + digs[2]*10 + digs[3]
		if n != 4472 {
			break
		}
	}
	ratio := units[hi] / units[lo]
	nFmt := g4FormatIntComma(n)
	hiVal, loVal := d*units[hi], d*units[lo]
	return generator.Problem{
		Question:    fmt.Sprintf("Compare the two %ds in %s. How many times as great is the value of the %d on the left as the value of the %d on the right? (enter a number)", d, nFmt, d, d),
		Answer:      strconv.Itoa(ratio),
		Explanation: fmt.Sprintf("In %s, the left %d sits in the %s place (%s) and the right %d sits in the %s place (%s). Each step left multiplies by 10, so %s / %s = %d times as great.", nFmt, d, names[hi], g4FormatIntComma(hiVal), d, names[lo], g4FormatIntComma(loVal), g4FormatIntComma(hiVal), g4FormatIntComma(loVal), ratio),
		Facts:       map[string]string{"kind": "pv_ratio_same", "n": strconv.Itoa(n), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(ratio), "value": strconv.Itoa(ratio)},
		KPOrdinal:   kp,
	}
}

func g4PlaceThousandsRatioPair(kp int) generator.Problem {
	units := [4]int{1000, 100, 10, 1}
	names := [4]string{"thousands", "hundreds", "tens", "ones"}
	hi, lo := 0, 1
	switch rand.Intn(5) {
	case 0:
		hi, lo = 0, 1 // 1000 vs 100 -> 10
	case 1:
		hi, lo = 1, 2 // 100 vs 10 -> 10
	case 2:
		hi, lo = 2, 3 // 10 vs 1 -> 10
	case 3:
		hi, lo = 0, 2 // 1000 vs 10 -> 100
	default:
		hi, lo = 1, 3 // 100 vs 1 -> 100
	}
	buildWithDigitAt := func(d, idx int) int {
		pool := make([]int, 0, 8)
		for x := 1; x <= 9; x++ {
			if x != d {
				pool = append(pool, x)
			}
		}
		rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		digs := [4]int{}
		pi := 0
		for i := 0; i < 4; i++ {
			if i == idx {
				digs[i] = d
			} else {
				digs[i] = pool[pi]
				pi++
			}
		}
		return digs[0]*1000 + digs[1]*100 + digs[2]*10 + digs[3]
	}
	var d, nBig, nSmall int
	for {
		d = 2 + rand.Intn(8)
		nBig = buildWithDigitAt(d, hi)
		nSmall = buildWithDigitAt(d, lo)
		if nBig != nSmall && !(nBig == 7352 && nSmall == 1748) {
			break
		}
	}
	ratio := units[hi] / units[lo]
	bigFmt, smallFmt := g4FormatIntComma(nBig), g4FormatIntComma(nSmall)
	hiVal, loVal := d*units[hi], d*units[lo]
	return generator.Problem{
		Question:    fmt.Sprintf("Compare the digit %d in %s and in %s. How many times as great is the value of the %d in %s as in %s? (enter a number)", d, bigFmt, smallFmt, d, bigFmt, smallFmt),
		Answer:      strconv.Itoa(ratio),
		Explanation: fmt.Sprintf("In %s, the %d sits in the %s place (%s). In %s, the %d sits in the %s place (%s). %s / %s = %d times as great.", bigFmt, d, names[hi], g4FormatIntComma(hiVal), smallFmt, d, names[lo], g4FormatIntComma(loVal), g4FormatIntComma(hiVal), g4FormatIntComma(loVal), ratio),
		Facts:       map[string]string{"kind": "pv_ratio_pair", "a": strconv.Itoa(nBig), "b": strconv.Itoa(nSmall), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(ratio), "value": strconv.Itoa(ratio)},
		KPOrdinal:   kp,
	}
}

func g4PlaceThousandsTenTimesVal(kp int) generator.Problem {
	digits := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	rand.Shuffle(len(digits), func(i, j int) { digits[i], digits[j] = digits[j], digits[i] })
	n := digits[0]*1000 + digits[1]*100 + digits[2]*10 + digits[3]
	if n == 4382 {
		digits[0], digits[1], digits[2], digits[3] = 6, 5, 1, 9
		n = 6519
	}
	units := [4]int{1000, 100, 10, 1}
	names := [4]string{"thousands", "hundreds", "tens", "ones"}
	leftNames := [4]string{"ten-thousands", "thousands", "hundreds", "tens"}
	idx := 1 + rand.Intn(3) // hundreds, tens or ones -> shifts left to thousands, hundreds or tens
	d, u := digits[idx], units[idx]
	curVal := d * u
	ans := curVal * 10
	nFmt := g4FormatIntComma(n)
	return generator.Problem{
		Question:    fmt.Sprintf("In %s, what is the value of a digit %d that is 10 times as great as the %d shown here? (enter a number)", nFmt, d, d),
		Answer:      strconv.Itoa(ans),
		Explanation: fmt.Sprintf("Moving %d one place left from the %s place to the %s place multiplies its value by 10: %s x 10 = %s.", d, names[idx], leftNames[idx], g4FormatIntComma(curVal), g4FormatIntComma(ans)),
		Facts:       map[string]string{"kind": "pv_ten_times_val", "n": strconv.Itoa(n), "digit": strconv.Itoa(d), "place_unit": strconv.Itoa(u * 10), "value": strconv.Itoa(ans)},
		KPOrdinal:   kp,
	}
}

// g4NumberToWords converts an integer in [1, 999999] into clear Grade 4 English
// word form without "and" (e.g. 42308 -> "forty-two thousand, three hundred eight").
func g4NumberToWords(n int) string {
	ones := []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
		"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens := []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
	below1000 := func(x int) string {
		var parts []string
		if h := x / 100; h > 0 {
			parts = append(parts, ones[h]+" hundred")
		}
		rem := x % 100
		if rem > 0 {
			if rem < 20 {
				parts = append(parts, ones[rem])
			} else {
				t, o := rem/10, rem%10
				if o > 0 {
					parts = append(parts, tens[t]+"-"+ones[o])
				} else {
					parts = append(parts, tens[t])
				}
			}
		}
		return strings.Join(parts, " ")
	}
	th := n / 1000
	rem := n % 1000
	if th > 0 && rem > 0 {
		return below1000(th) + " thousand, " + below1000(rem)
	}
	if th > 0 {
		return below1000(th) + " thousand"
	}
	return below1000(rem)
}

// g4PlaceExpandedWordsKP3 serves Grade 4 (4.NBT.2) reading and writing
// multi-digit numbers (4 to 6 digits, emphasizing interior placeholder zeros)
// from word form to standard numerals.
func g4PlaceExpandedWordsKP3(kp int) generator.Problem {
	var n int
	for {
		switch rand.Intn(6) {
		case 0: // 4-digit with placeholder zero in hundreds or tens (e.g. 8,019 or 5,407)
			th := 1 + rand.Intn(9)
			if rand.Intn(2) == 0 {
				n = th*1000 + 1 + rand.Intn(99)
			} else {
				n = th*1000 + (1+rand.Intn(9))*100 + 1 + rand.Intn(9)
			}
		case 1: // 5-digit with interior zero (e.g. 42,308 or 70,065)
			th := 10 + rand.Intn(89)
			if rand.Intn(2) == 0 {
				n = th*1000 + (1+rand.Intn(9))*100 + 1 + rand.Intn(9)
			} else {
				n = th*1000 + 1 + rand.Intn(99)
			}
		case 2: // 5-digit general
			n = (10+rand.Intn(89))*1000 + (1+rand.Intn(9))*100 + (1+rand.Intn(9))*10 + 1 + rand.Intn(9)
		case 3: // 6-digit with interior zeros in both periods (e.g. 305,074)
			th := (1+rand.Intn(9))*100 + 1 + rand.Intn(9)
			n = th*1000 + 1 + rand.Intn(99)
		case 4: // 6-digit with zero in hundreds or tens
			th := (1+rand.Intn(9))*100 + (1+rand.Intn(9))*10 + rand.Intn(10)
			if rand.Intn(2) == 0 {
				n = th*1000 + 1 + rand.Intn(99)
			} else {
				n = th*1000 + (1+rand.Intn(9))*100 + 1 + rand.Intn(9)
			}
		default: // 6-digit full nonzero
			th := (1+rand.Intn(9))*100 + (1+rand.Intn(9))*10 + 1 + rand.Intn(9)
			n = th*1000 + (1+rand.Intn(9))*100 + (1+rand.Intn(9))*10 + 1 + rand.Intn(9)
		}
		if n != 42308 && n != 305074 && n != 4305 && n != 6048 {
			break
		}
	}
	words := g4NumberToWords(n)
	nFmt := g4FormatIntComma(n)
	th, rem := n/1000, n%1000
	expl := fmt.Sprintf("Read each period into its three-digit slot: %d in the thousands period and %03d in the ones period (keeping 0 in any empty place) gives %s.", th, rem, nFmt)
	return generator.Problem{
		Question:    fmt.Sprintf("Write this number in standard form using digits: %s. (enter a number)", words),
		Answer:      strconv.Itoa(n),
		Explanation: expl,
		Facts:       map[string]string{"kind": "words_to_standard", "n": strconv.Itoa(n), "words": words, "answer": strconv.Itoa(n)},
		KPOrdinal:   kp,
	}
}

// g4RoundAnyPlaceKP2 serves Grade 4 (4.NBT.3) rounding multi-digit numbers up
// to 999,999 to any named place (nearest 10, 100, 1,000, 10,000 or 100,000).
func g4RoundAnyPlaceKP2(kp int) generator.Problem {
	places := []struct {
		to       int
		decName  string
		decScale int
		minN     int
		maxN     int
	}{
		{10, "ones", 1, 1200, 98900},
		{100, "tens", 10, 1200, 98900},
		{1000, "hundreds", 100, 12000, 899000},
		{10000, "thousands", 1000, 12000, 899000},
		{100000, "ten-thousands", 10000, 110000, 899000},
	}
	spec := places[rand.Intn(len(places))]
	to := spec.to
	var n int
	for {
		baseCount := spec.minN/to + rand.Intn((spec.maxN-spec.minN)/to+1)
		base := baseCount * to
		var rem int
		if rand.Intn(7) == 0 {
			rem = to / 2 // exact midpoint tie
		} else {
			rem = 1 + rand.Intn(to-1)
			if rem == to/2 {
				rem++
			}
		}
		n = base + rem
		if n != 548260 && n != 545000 && n != 49962 && n != 49950 && n != 4320 && n != 4680 && n != 4500 && n != 24680 && n < 999000 {
			break
		}
	}
	lo := (n / to) * to
	hi := lo + to
	mid := lo + to/2
	rem := n % to
	decDigit := (n / spec.decScale) % 10
	rounded := lo
	var expl string
	if rem == to/2 {
		rounded = hi
		expl = fmt.Sprintf("%s sits between %s and %s, right at the midpoint %s. By the midpoint rule, round up to %s.", g4FormatIntComma(n), g4FormatIntComma(lo), g4FormatIntComma(hi), g4FormatIntComma(mid), g4FormatIntComma(hi))
	} else if rem > to/2 {
		rounded = hi
		expl = fmt.Sprintf("%s sits between %s and %s, above the midpoint %s (%s digit %d is 5 or greater), so round up to %s.", g4FormatIntComma(n), g4FormatIntComma(lo), g4FormatIntComma(hi), g4FormatIntComma(mid), spec.decName, decDigit, g4FormatIntComma(hi))
	} else {
		expl = fmt.Sprintf("%s sits between %s and %s, below the midpoint %s (%s digit %d is less than 5), so round down to %s.", g4FormatIntComma(n), g4FormatIntComma(lo), g4FormatIntComma(hi), g4FormatIntComma(mid), spec.decName, decDigit, g4FormatIntComma(lo))
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Round %s to the nearest %s. (enter a number)", g4FormatIntComma(n), g4FormatIntComma(to)),
		Answer:      strconv.Itoa(rounded),
		Explanation: expl,
		Facts:       map[string]string{"kind": "round_any_place", "n": strconv.Itoa(n), "to": strconv.Itoa(to), "rounded": strconv.Itoa(rounded), "remainder": strconv.Itoa(rem), "lo": strconv.Itoa(lo), "hi": strconv.Itoa(hi), "midpoint": strconv.Itoa(mid)},
		KPOrdinal:   kp,
	}
}

// g4ExplainAddColumnSteps formats column-by-column addition with explicit
// regrouping trades from ones through hundred-thousands.
func g4ExplainAddColumnSteps(a, b int) string {
	places := [6]string{"ones", "tens", "hundreds", "thousands", "ten-thousands", "hundred-thousands"}
	sing := [6]string{"one", "ten", "hundred", "thousand", "ten-thousand", "hundred-thousand"}
	sum := a + b
	maxVal := sum
	cols := 0
	for v := maxVal; v > 0 && cols < 6; v /= 10 {
		cols++
	}
	var steps []string
	carry := 0
	for c := 0; c < cols; c++ {
		p := 1
		for k := 0; k < c; k++ {
			p *= 10
		}
		da, db := (a/p)%10, (b/p)%10
		s := da + db + carry
		var part string
		if s >= 10 && c+1 < 6 {
			if carry > 0 {
				part = fmt.Sprintf("%s %d + %d + 1 = %d (write %d, trade 1 %s)", places[c], da, db, s, s%10, sing[c+1])
			} else {
				part = fmt.Sprintf("%s %d + %d = %d (write %d, trade 1 %s)", places[c], da, db, s, s%10, sing[c+1])
			}
			carry = 1
		} else {
			if carry > 0 {
				part = fmt.Sprintf("%s %d + %d + 1 = %d", places[c], da, db, s)
			} else {
				part = fmt.Sprintf("%s %d + %d = %d", places[c], da, db, s)
			}
			carry = 0
		}
		steps = append(steps, part)
	}
	estA := ((a + 500) / 1000) * 1000
	estB := ((b + 500) / 1000) * 1000
	return fmt.Sprintf("Add from right to left:\n- %s.\nExact sum: %s (close to %s + %s = %s).",
		strings.Join(steps, ".\n- "), g4FormatIntComma(sum), g4FormatIntComma(estA), g4FormatIntComma(estB), g4FormatIntComma(estA+estB))
}

// g4ExplainSubColumnSteps formats exact column-by-column subtraction and
// zero-chain regrouping trades from ones through hundred-thousands.
func g4ExplainSubColumnSteps(a, b int) string {
	places := [6]string{"ones", "tens", "hundreds", "thousands", "ten-thousands", "hundred-thousands"}
	placesCap := [6]string{"Ones", "Tens", "Hundreds", "Thousands", "Ten-thousands", "Hundred-thousands"}
	sing := [6]string{"one", "ten", "hundred", "thousand", "ten-thousand", "hundred-thousand"}
	var top, bot [6]int
	cols := 0
	for va, vb := a, b; va > 0 && cols < 6; va, vb, cols = va/10, vb/10, cols+1 {
		top[cols] = va % 10
		bot[cols] = vb % 10
	}
	var steps []string
	for c := 0; c < cols; c++ {
		var tradeNote string
		if top[c] < bot[c] {
			donor := c + 1
			for donor < cols && top[donor] == 0 {
				donor++
			}
			top[donor]--
			if donor == c+1 {
				tradeNote = fmt.Sprintf("Trade 1 %s for 10 %s (%s left). ", sing[donor], places[c], g4Plural(top[donor], sing[donor], places[donor]))
			} else {
				var chain []string
				chain = append(chain, fmt.Sprintf("Trade 1 %s for 10 %s (%s left)", sing[donor], places[donor-1], g4Plural(top[donor], sing[donor], places[donor])))
				for k := donor - 1; k > c; k-- {
					top[k] = 9
					chain = append(chain, fmt.Sprintf("Trade 1 %s for 10 %s (9 %s left)", sing[k], places[k-1], places[k]))
				}
				tradeNote = strings.Join(chain, ". ") + ". "
			}
			top[c] += 10
		}
		steps = append(steps, fmt.Sprintf("%s%s: %d − %d = %d", tradeNote, placesCap[c], top[c], bot[c], top[c]-bot[c]))
	}
	diff := a - b
	return fmt.Sprintf("Subtract from right to left:\n- %s.\nExact difference: %s. Check: %s + %s = %s.",
		strings.Join(steps, ".\n- "), g4FormatIntComma(diff), g4FormatIntComma(diff), g4FormatIntComma(b), g4FormatIntComma(a))
}

// g4MultiDigitAddMillionKP4 serves Grade 4 (4.NBT.4) fluent 5- and 6-digit
// addition up to 1,000,000 inside arith.add.four_digit KP 4 with explicit
// column-by-column trading explanations.
func g4MultiDigitAddMillionKP4(kp int) generator.Problem {
	countAddTrades := func(a, b int) int {
		trades, carry := 0, 0
		for p := 1; p <= 100000; p *= 10 {
			s := (a/p)%10 + (b/p)%10 + carry
			if s >= 10 {
				trades++
				carry = 1
			} else {
				carry = 0
			}
		}
		return trades
	}
	sixDigit := rand.Intn(2) == 0
	var a, b int
	for {
		if sixDigit {
			a = 115000 + rand.Intn(470000)
			b = 115000 + rand.Intn(390000)
		} else {
			a = 12500 + rand.Intn(75000)
			b = 12500 + rand.Intn(75000)
		}
		if a+b <= 999999 && countAddTrades(a, b) >= 2 && !(a == 245680 && b == 138475) && !(a == 138475 && b == 245680) {
			break
		}
	}
	sum := a + b
	return generator.Problem{
		Question:    fmt.Sprintf("What is %s + %s? (enter a number)", g4FormatIntComma(a), g4FormatIntComma(b)),
		Answer:      strconv.Itoa(sum),
		Explanation: g4ExplainAddColumnSteps(a, b),
		Facts:       map[string]string{"kind": "add_million", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": strconv.Itoa(sum)},
		KPOrdinal:   kp,
	}
}

// g4SubCrossesInternalZero reports whether subtracting b from a requires an
// actual borrow through at least one internal zero digit in a (some power
// p = 10, 100, ... < a where (a/p)%10 == 0 and a%p < b%p).
func g4SubCrossesInternalZero(a, b int) bool {
	if a <= b || b <= 0 {
		return false
	}
	for p := 10; p < a; p *= 10 {
		if (a/p)%10 == 0 && a%p < b%p {
			return true
		}
	}
	return false
}

// g4MultiDigitSubMillionKP3 serves Grade 4 (4.NBT.4) fluent 5- and 6-digit
// subtraction across zeros up to 1,000,000 inside arith.sub.zeros KP 3 and
// KP 0 with explicit column-by-column trading steps and same-skill retries.
func g4MultiDigitSubMillionKP3(kp int) generator.Problem {
	countSubTrades := func(a, b int) int {
		trades, borrow := 0, 0
		for p := 1; p <= 100000; p *= 10 {
			da := (a/p)%10 - borrow
			db := (b / p) % 10
			if da < db {
				trades++
				borrow = 1
			} else {
				borrow = 0
			}
		}
		return trades
	}
	sixDigit := rand.Intn(2) == 0
	var a, b int
	for {
		if sixDigit {
			switch rand.Intn(4) {
			case 0:
				a = (2+rand.Intn(7))*100000 + (1+rand.Intn(8))*1000 + (1+rand.Intn(8))*100 // e.g. 502,400
			case 1:
				a = (2+rand.Intn(7))*100000 + (1+rand.Intn(8))*100 + rand.Intn(90) // e.g. 400,305
			case 2:
				a = (2+rand.Intn(7))*100000 + (1+rand.Intn(8))*10000 + (1+rand.Intn(8))*100 + (1 + rand.Intn(6)) // e.g. 430,204
			default:
				a = (2+rand.Intn(7))*100000 + (1+rand.Intn(8))*10000 + (1 + rand.Intn(45)) // e.g. 540,023
			}
			b = 115000 + rand.Intn(a-150000)
		} else {
			switch rand.Intn(3) {
			case 0:
				a = (3+rand.Intn(6))*10000 + (1+rand.Intn(8))*100 // e.g. 40,500
			case 1:
				a = (3+rand.Intn(6))*10000 + (1 + rand.Intn(45)) // e.g. 60,024
			default:
				a = (3+rand.Intn(6))*10000 + (1+rand.Intn(8))*1000 + rand.Intn(45) // e.g. 74,032
			}
			b = 11500 + rand.Intn(a-15000)
		}
		if a > b && g4SubCrossesInternalZero(a, b) && countSubTrades(a, b) >= 2 && !(a == 502400 && (b == 168735 || b == 333665)) {
			break
		}
	}
	diff := a - b
	return generator.Problem{
		Question:    fmt.Sprintf("What is %s minus %s? (enter a number)", g4FormatIntComma(a), g4FormatIntComma(b)),
		Answer:      strconv.Itoa(diff),
		Explanation: g4ExplainSubColumnSteps(a, b),
		Facts:       map[string]string{"kind": "sub_million", "a": strconv.Itoa(a), "b": strconv.Itoa(b), "answer": strconv.Itoa(diff)},
		KPOrdinal:   kp,
	}
}

// g4MultiStepLetterEquationKP4 serves Grade 4 (4.OA.3) representing multi-step
// word problems with an equation containing a letter for the unknown quantity.
// Uses two 2x2-symmetric 4-story families so every choice shares the exact same
// numbers and unknown letter (25% stem-blind baseline).
func g4MultiStepLetterEquationKP4(kp int) generator.Problem {
	letters := []string{"n", "m", "k", "p"}
	L := letters[rand.Intn(len(letters))]
	if rand.Intn(2) == 0 {
		type scene struct{ actor, item, box string }
		scenes := []scene{
			{"A harbor depot", "signal lamps", "crates"},
			{"A bakery", "rolls", "trays"},
			{"A workshop", "brass gears", "boxes"},
			{"A school library", "storybooks", "bins"},
		}
		sc := scenes[rand.Intn(len(scenes))]
		var a, b, c int
		for {
			a = 3 + rand.Intn(7) // 3..9
			b = 4 + rand.Intn(9) // 4..12
			c = 2 + rand.Intn(7) // 2..8
			if a == b || b == c || a == c || (a == 4 && b == 12 && c == 9) || (a == 9 && b == 12 && c == 4) || c >= a*b-2 {
				continue
			}
			v1, v2, v3, v4 := a*b-c, a*b+c, (a+c)*b, (a+b)*c
			if v1 != v2 && v1 != v3 && v1 != v4 && v2 != v3 && v2 != v4 && v3 != v4 {
				break
			}
		}
		eqSub := fmt.Sprintf("%d x %d - %d = %s", a, b, c, L)
		eqAdd := fmt.Sprintf("%d x %d + %d = %s", a, b, c, L)
		eqParAC := fmt.Sprintf("(%d + %d) x %d = %s", a, c, b, L)
		eqParAB := fmt.Sprintf("(%d + %d) x %d = %s", a, b, c, L)
		switch rand.Intn(4) {
		case 0:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s packs %d %s with %d %s in each, then ships out %d %s. Let %s be the number of %s left. Which equation finds %s?", sc.actor, a, sc.box, b, sc.item, c, sc.item, L, sc.item, L),
				correct:     eqSub,
				distractors: [3]string{eqAdd, eqParAC, eqParAB},
				explanation: fmt.Sprintf("First multiply %d x %d = %d packed, then subtract %d shipped out: %s, so %s = %d.", a, b, a*b, c, eqSub, L, a*b-c),
			})
		case 1:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s packs %d %s with %d %s in each, then receives %d extra %s. Let %s be the total number of %s now. Which equation finds %s?", sc.actor, a, sc.box, b, sc.item, c, sc.item, L, sc.item, L),
				correct:     eqAdd,
				distractors: [3]string{eqSub, eqParAC, eqParAB},
				explanation: fmt.Sprintf("First multiply %d x %d = %d packed, then add %d extra: %s, so %s = %d.", a, b, a*b, c, eqAdd, L, a*b+c),
			})
		case 2:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s fills %d %s, placing %d large %s and %d small %s in every one. Let %s be the total number of %s. Which equation finds %s?", sc.actor, b, sc.box, a, sc.item, c, sc.item, L, sc.item, L),
				correct:     eqParAC,
				distractors: [3]string{eqSub, eqAdd, eqParAB},
				explanation: fmt.Sprintf("Each of the %d %s holds (%d + %d) = %d %s, so multiply by %d: %s, giving %s = %d.", b, sc.box, a, c, a+c, sc.item, b, eqParAC, L, (a+c)*b),
			})
		default:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:        fmt.Sprintf("%s fills %d %s, placing %d plain %s and %d painted %s in every one. Let %s be the total number of %s. Which equation finds %s?", sc.actor, c, sc.box, a, sc.item, b, sc.item, L, sc.item, L),
				correct:     eqParAB,
				distractors: [3]string{eqSub, eqAdd, eqParAC},
				explanation: fmt.Sprintf("Each of the %d %s holds (%d + %d) = %d %s, so multiply by %d: %s, giving %s = %d.", c, sc.box, a, b, a+b, sc.item, c, eqParAB, L, (a+b)*c),
			})
		}
	}
	type takeScene struct{ actor, item, box string }
	scenes := []takeScene{
		{"A scout troop", "badges", "packs"},
		{"A camp kitchen", "apples", "baskets"},
		{"A studio", "tiles", "trays"},
		{"A book club", "books", "shelves"},
	}
	sc := scenes[rand.Intn(len(scenes))]
	var d, b, c int
	for {
		b = 2 + rand.Intn(5)
		c = 3 + rand.Intn(6)
		if b == c {
			continue
		}
		d = b*c + 5 + rand.Intn(18)
		if d == b || d == c || (d == 35 && b == 4 && c == 6) {
			continue
		}
		v1, v2, v3, v4 := d-b*c, d+b*c, (d-b)*c, (d-c)*b
		if v1 != v2 && v1 != v3 && v1 != v4 && v2 != v3 && v2 != v4 && v3 != v4 {
			break
		}
	}
	eqSub := fmt.Sprintf("%d - %d x %d = %s", d, b, c, L)
	eqAdd := fmt.Sprintf("%d + %d x %d = %s", d, b, c, L)
	eqParDB := fmt.Sprintf("(%d - %d) x %d = %s", d, b, c, L)
	eqParDC := fmt.Sprintf("(%d - %d) x %d = %s", d, c, b, L)
	switch rand.Intn(4) {
	case 0:
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s starts with %d %s and gives away %d %s of %d %s each. Let %s be the number of %s left. Which equation finds %s?", sc.actor, d, sc.item, b, sc.box, c, sc.item, L, sc.item, L),
			correct:     eqSub,
			distractors: [3]string{eqAdd, eqParDB, eqParDC},
			explanation: fmt.Sprintf("First find %d x %d = %d given away, then subtract from %d: %s, so %s = %d.", b, c, b*c, d, eqSub, L, d-b*c),
		})
	case 1:
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s starts with %d %s and brings in %d new %s of %d %s each. Let %s be the total number of %s now. Which equation finds %s?", sc.actor, d, sc.item, b, sc.box, c, sc.item, L, sc.item, L),
			correct:     eqAdd,
			distractors: [3]string{eqSub, eqParDB, eqParDC},
			explanation: fmt.Sprintf("First find %d x %d = %d added, then add to %d: %s, so %s = %d.", b, c, b*c, d, eqAdd, L, d+b*c),
		})
	case 2:
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s sets up %d %s. Each starts with %d %s and has %d %s removed. Let %s be the total %s remaining across all %s. Which equation finds %s?", sc.actor, c, sc.box, d, sc.item, b, sc.item, L, sc.item, sc.box, L),
			correct:     eqParDB,
			distractors: [3]string{eqSub, eqAdd, eqParDC},
			explanation: fmt.Sprintf("Each of the %d %s keeps (%d - %d) = %d %s, so multiply by %d: %s, giving %s = %d.", c, sc.box, d, b, d-b, sc.item, c, eqParDB, L, (d-b)*c),
		})
	default:
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("%s prepares %d %s. Each starts with %d %s and has %d %s taken out. Let %s be the total %s left across all %s. Which equation finds %s?", sc.actor, b, sc.box, d, sc.item, c, sc.item, L, sc.item, sc.box, L),
			correct:     eqParDC,
			distractors: [3]string{eqSub, eqAdd, eqParDB},
			explanation: fmt.Sprintf("Each of the %d %s keeps (%d - %d) = %d %s, so multiply by %d: %s, giving %s = %d.", b, sc.box, d, c, d-c, sc.item, b, eqParDC, L, (d-c)*b),
		})
	}
}
