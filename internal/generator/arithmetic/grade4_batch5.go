package arithmetic

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type g4ArithChoice struct {
	stem        string
	correct     string
	distractors [3]string
	explanation string
}

func makeG4ArithChoice(kp int, item g4ArithChoice) generator.Problem {
	p := generator.MultipleChoice(item.stem, item.correct, item.distractors[0], item.distractors[1], item.distractors[2])
	p.Explanation = item.explanation
	p.Facts = map[string]string{"answer": item.correct}
	p.KPOrdinal = kp
	return p
}

// grade4EvenOddProblem serves Grade 4 even/odd reasoning split strictly by KP:
// KP 1 counts even numbers by ones digit, KP 2 predicts sum even/odd without
// adding tens, KP 3 predicts product even/odd and KP 0 (Review/Quiz) mixes all.
func grade4EvenOddProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	switch mode {
	case 1:
		used := map[int]bool{}
		nums := make([]int, 4)
		evens := []string{}
		count := 0
		for i := range nums {
			var v int
			for {
				v = 12 + rand.Intn(87) // 12..98
				if !used[v] {
					used[v] = true
					break
				}
			}
			nums[i] = v
			if v%2 == 0 {
				count++
				evens = append(evens, strconv.Itoa(v))
			}
		}
		summary := "None of the four numbers end in 0, 2, 4, 6 or 8, so 0 are even."
		if count == 1 {
			summary = fmt.Sprintf("Only %s ends in 0, 2, 4, 6 or 8, so 1 of the four is even.", evens[0])
		} else if count > 1 {
			summary = fmt.Sprintf("The numbers ending in 0, 2, 4, 6 or 8 are %s, so %d of the four are even.", strings.Join(evens, ", "), count)
		}
		return arithProb(kp,
			fmt.Sprintf("How many of these numbers are even: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]),
			strconv.Itoa(count),
			"Tens always split into pairs, so check only the ones digit. "+summary)
	case 2:
		// Balanced 50/50 Even/Odd 2-choice predictions (25% odd+odd, 25% even+even,
		// 50% even+odd) with full reasoning in Explanation so neither choice-only
		// cues nor input-only classifiers can bypass predicting the sum's parity.
		a := 12 + rand.Intn(76)
		b := 12 + rand.Intn(76)
		if rand.Intn(2) == 0 {
			// Even outcome: split evenly between odd+odd and even+even.
			if rand.Intn(2) == 0 {
				if a%2 == 0 {
					a++
				}
				if b%2 == 0 {
					b++
				}
				p := generator.MultipleChoice(
					fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
					"Even", "Odd",
				)
				p.Explanation = fmt.Sprintf("Both %d and %d are odd (1 left over each). Those two leftovers form a new pair, so %d + %d = %d is even.", a, b, a, b, a+b)
				p.KPOrdinal = kp
				return p
			}
			if a%2 != 0 {
				a++
			}
			if b%2 != 0 {
				b++
			}
			p := generator.MultipleChoice(
				fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
				"Even", "Odd",
			)
			p.Explanation = fmt.Sprintf("Both %d and %d are even (0 left over), so putting their pairs together leaves 0 left over: %d + %d = %d is even.", a, b, a, b, a+b)
			p.KPOrdinal = kp
			return p
		}
		// Odd outcome: one even and one odd (randomly ordered).
		if a%2 != 0 {
			a++
		}
		if b%2 == 0 {
			b++
		}
		if rand.Intn(2) == 0 {
			a, b = b, a
		}
		p := generator.MultipleChoice(
			fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
			"Odd", "Even",
		)
		p.Explanation = fmt.Sprintf("One addend is even (0 left over) and the other is odd (1 left over), so 1 remains unpaired: %d + %d = %d is odd.", a, b, a+b)
		p.KPOrdinal = kp
		return p
	default:
		// Balanced 50/50 Odd/Even 2-choice predictions (50% odd*odd, 25% even*odd,
		// 25% even*even) with full reasoning in Explanation; odd+odd (Even) vs
		// odd*odd (Odd) forces genuine prediction using the operation.
		wantOdd := rand.Intn(2) == 0
		evenCase := rand.Intn(2) // 0: even*odd, 1: even*even
		var a, b int
		for {
			a = 3 + rand.Intn(17)
			b = 3 + rand.Intn(17)
			if wantOdd {
				if a%2 == 0 {
					a++
				}
				if b%2 == 0 {
					b++
				}
			} else if evenCase == 0 {
				if a%2 != 0 {
					a++
				}
				if b%2 == 0 {
					b++
				}
				if rand.Intn(2) == 0 {
					a, b = b, a
				}
			} else {
				if a%2 != 0 {
					a++
				}
				if b%2 != 0 {
					b++
				}
			}
			isWorked := (a == 3 && b == 4) || (a == 4 && b == 3) || (a == 3 && b == 5) || (a == 5 && b == 3) || (a == 4 && b == 7) || (a == 7 && b == 4)
			if !isWorked {
				break
			}
		}
		if wantOdd {
			p := generator.MultipleChoice(
				fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
				"Odd", "Even",
			)
			p.Explanation = fmt.Sprintf("Both %d and %d are odd. An odd number of odd groups cannot split into pairs, so %d x %d = %d is odd.", a, b, a, b, a*b)
			p.KPOrdinal = kp
			return p
		}
		if evenCase == 0 {
			p := generator.MultipleChoice(
				fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
				"Even", "Odd",
			)
			p.Explanation = fmt.Sprintf("Whenever at least one factor is even, you can pair objects inside each group or pair whole groups two at a time with 0 left over, so %d x %d = %d is even.", a, b, a*b)
			p.KPOrdinal = kp
			return p
		}
		p := generator.MultipleChoice(
			fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
			"Even", "Odd",
		)
		p.Explanation = fmt.Sprintf("Both %d and %d are even, so their product %d x %d = %d splits evenly by 2 and is even.", a, b, a, b, a*b)
		p.KPOrdinal = kp
		return p
	}
}

// grade4FactorFindProblem serves Grade 4 (4.OA.4) factor finding split by KP:
// KP 1 lists all factors (reusing factorFindGen.Grade, excluding worked 24 & 18),
// KP 2 checks factor pairs and non-factors via MC and KP 0 mixes both.
func grade4FactorFindProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		// Full Grade 4 (4.OA.4) range 10..100 excluding worked 18 and 24 (and KP 2 fixed 20, 36, 42, 45).
		var pool []int
		for n := 10; n <= 100; n++ {
			switch n {
			case 18, 20, 24, 36, 42, 45:
				continue
			}
			pool = append(pool, n)
		}
		n := pool[rand.Intn(len(pool))]
		var factors []int
		var pairs []string
		for i := 1; i*i <= n; i++ {
			if n%i == 0 {
				if i == n/i {
					pairs = append(pairs, fmt.Sprintf("%d x %d (list %d once)", i, i, i))
				} else {
					pairs = append(pairs, fmt.Sprintf("%d x %d", i, n/i))
				}
			}
		}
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
			Explanation: fmt.Sprintf("Test factor pairs from 1 upward until pairs meet: %s. All factors of %d: %s.", strings.Join(pairs, ", "), n, strings.Join(fStr, ", ")),
			Facts:       map[string]string{"n": strconv.Itoa(n), "factors": strings.Join(fStr, ", ")},
			KPOrdinal:   kp,
		}
	}

	items := []g4ArithChoice{
		{
			stem:        "Which number is NOT a factor of 36?",
			correct:     "8",
			distractors: [3]string{"4", "6", "9"},
			explanation: "36 / 4 = 9, 36 / 6 = 6 and 36 / 9 = 4 with no remainder, while 36 / 8 = 4 with remainder 4, so 8 is not a factor of 36.",
		},
		{
			stem:        "Which pair is a factor pair of 42?",
			correct:     "6 and 7",
			distractors: [3]string{"4 and 11", "8 and 5", "9 and 5"},
			explanation: "6 x 7 = 42 with no remainder, whereas 4 x 11 = 44, 8 x 5 = 40 and 9 x 5 = 45.",
		},
		{
			stem:        "Is 8 a factor of 44?",
			correct:     "No, because 44 / 8 leaves a remainder of 4",
			distractors: [3]string{"No, because 8 is only a factor of single-digit numbers", "Yes, because both 8 and 44 are even", "Yes, because 4 is a factor of both 8 and 44"},
			explanation: "Being even or sharing a factor of 4 is not enough — a factor must divide evenly with 0 remainder. 44 / 8 = 5 remainder 4, so 8 is not a factor of 44.",
		},
		{
			stem:        "Which number is a factor of 45?",
			correct:     "15",
			distractors: [3]string{"6", "10", "90"},
			explanation: "15 x 3 = 45, so 15 divides 45 evenly. 90 is a multiple of 45 (larger than 45), and 6 and 10 leave remainders.",
		},
		{
			stem:        "Which list shows ALL factors of 20?",
			correct:     "1, 2, 4, 5, 10, 20",
			distractors: [3]string{"2, 4, 5, 10", "1, 2, 4, 5, 10", "20, 40, 60, 80"},
			explanation: "The factor pairs of 20 are 1 x 20, 2 x 10 and 4 x 5, giving all 6 factors: 1, 2, 4, 5, 10 and 20.",
		},
		{
			stem:        "Which pair is a factor pair of 54?",
			correct:     "6 and 9",
			distractors: [3]string{"4 and 14", "7 and 8", "5 and 11"},
			explanation: "6 x 9 = 54 with no remainder, whereas 4 x 14 = 56, 7 x 8 = 56 and 5 x 11 = 55.",
		},
	}
	if rand.Intn(10) < 3 {
		return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
	}
	// Programmatic Grade 4 (4.OA.4) factor-pair and non-factor checks across 16..96.
	composites := []int{
		16, 20, 21, 22, 26, 27, 28, 30, 32, 33, 34, 35, 36, 38, 39, 40, 42, 44, 45, 46, 48,
		49, 50, 51, 52, 54, 55, 56, 57, 58, 60, 62, 63, 64, 65, 66, 68, 69, 70, 72, 74, 75,
		76, 77, 78, 80, 81, 82, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96,
	}
	n := composites[rand.Intn(len(composites))]
	var properFactors []int
	var nonFactors []int
	for d := 2; d <= n/2 && d <= 24; d++ {
		if n%d == 0 {
			properFactors = append(properFactors, d)
		} else {
			nonFactors = append(nonFactors, d)
		}
	}
	if len(properFactors) >= 3 && len(nonFactors) >= 1 && rand.Intn(2) == 0 {
		nf := nonFactors[rand.Intn(len(nonFactors))]
		perm := rand.Perm(len(properFactors))
		f1, f2, f3 := properFactors[perm[0]], properFactors[perm[1]], properFactors[perm[2]]
		rem := n % nf
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number is NOT a factor of %d?", n),
			correct:     strconv.Itoa(nf),
			distractors: [3]string{strconv.Itoa(f1), strconv.Itoa(f2), strconv.Itoa(f3)},
			explanation: fmt.Sprintf("%d, %d and %d divide %d evenly with no remainder, while %d / %d leaves a remainder of %d, so %d is not a factor of %d.", f1, f2, f3, n, n, nf, rem, nf, n),
		})
	}
	a := properFactors[rand.Intn(len(properFactors))]
	b := n / a
	if a > b {
		a, b = b, a
	}
	// Build a strict 2x2 Cartesian pair grid ({a, a2} x {b, b2}) where only a*b == n,
	// with independently randomized offset signs so (a, b) is NOT biased toward (min, min),
	// and rejecting commutative duplicates (e.g. "7 and 8" vs "8 and 7" when a == b).
	daList := []int{1, -1, 2, -2, 3}
	if rand.Intn(2) == 0 {
		daList = []int{-1, 1, -2, 2, 3}
	}
	dbList := []int{1, -1, 2, -2, 3}
	if rand.Intn(2) == 0 {
		dbList = []int{-1, 1, -2, 2, 3}
	}
	var a2, b2 int
	for _, da := range daList {
		candA := a + da
		if candA < 2 || candA == a {
			continue
		}
		for _, db := range dbList {
			candB := b + db
			if candB < 2 || candB == b || candA*b == n || a*candB == n || candA*candB == n {
				continue
			}
			// Prevent unordered commutative duplicates across the 4 pairs (a,b), (a,candB), (candA,b), (candA,candB).
			if (a == b && candA == candB) || (candA == b && candB == a) || (a == candB && candA == b) {
				continue
			}
			a2, b2 = candA, candB
			break
		}
		if a2 > 0 {
			break
		}
	}
	var badPairs [3]string
	if a2 > 0 && b2 > 0 {
		badPairs = [3]string{
			fmt.Sprintf("%d and %d", a, b2),
			fmt.Sprintf("%d and %d", a2, b),
			fmt.Sprintf("%d and %d", a2, b2),
		}
	} else {
		used := map[string]bool{fmt.Sprintf("%d and %d", a, b): true}
		idx := 0
		for fa := 2; idx < 3 && fa <= 20; fa++ {
			for fb := fa; idx < 3 && fb <= 24; fb++ {
				if fa*fb == n {
					continue
				}
				cand := fmt.Sprintf("%d and %d", fa, fb)
				if !used[cand] {
					used[cand] = true
					badPairs[idx] = cand
					idx++
				}
			}
		}
	}
	return makeG4ArithChoice(kp, g4ArithChoice{
		stem:        fmt.Sprintf("Which pair is a factor pair of %d?", n),
		correct:     fmt.Sprintf("%d and %d", a, b),
		distractors: badPairs,
		explanation: fmt.Sprintf("%d x %d = %d with no remainder, so %d and %d form a factor pair of %d.", a, b, n, a, b, n),
	})
}

// grade4FactorMultipleProblem serves Grade 4 (4.OA.4) multiples split by KP:
// KP 1 finds the smallest multiple >= n by skip-counting (no floor() jargon),
// KP 2 tells factors and multiples apart via MC and KP 0 mixes both.
func grade4FactorMultipleProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		m := 3 + rand.Intn(7) // 3..9
		var n int
		if rand.Intn(4) == 0 {
			// ~25% exact multiple so "always jump higher" fails (excluding worked m=6, n=30).
			for {
				k := 3 + rand.Intn(7)
				n = m * k
				if !(m == 6 && n == 30) {
					break
				}
			}
		} else {
			for {
				n = 14 + rand.Intn(65) // 14..78
				if n%m != 0 && !(m == 6 && n == 32) {
					break
				}
			}
		}
		if n%m == 0 {
			k := n / m
			return arithProb(kp,
				fmt.Sprintf("What is the smallest multiple of %d that is greater than or equal to %d? (enter a number)", m, n),
				strconv.Itoa(n),
				fmt.Sprintf("%d = %d x %d is already an exact multiple of %d, so %d itself is the smallest multiple greater than or equal to %d.", n, m, k, m, n, n))
		}
		k := n / m
		below := m * k
		next := m * (k + 1)
		return arithProb(kp,
			fmt.Sprintf("What is the smallest multiple of %d that is greater than or equal to %d? (enter a number)", m, n),
			strconv.Itoa(next),
			fmt.Sprintf("Skip-count by %d: %d x %d = %d (still below %d), and the next multiple is %d x %d = %d.", m, m, k, below, n, m, k+1, next))
	}

	// KP 2: parameterized 4-mode generator (>150 distinct stems, balanced lengths
	// and balanced numeric ranks so neither longest/shortest nor min/max shortcuts work).
	switch rand.Intn(4) {
	case 0:
		// Which number is a multiple of m? Distractors span both below and above ans evenly.
		m := 4 + rand.Intn(9) // 4..12
		k := 3 + rand.Intn(8) // 3..10
		ans := m * k
		rank := rand.Intn(4) // 0=smallest .. 3=largest
		used := map[int]bool{ans: true}
		below := make([]int, 0, rank)
		above := make([]int, 0, 3-rank)
		for guard := 0; len(below) < rank && guard < 120; guard++ {
			v := 2 + rand.Intn(max(2, ans-2))
			if v%m != 0 && !used[v] {
				used[v] = true
				below = append(below, v)
			}
		}
		for guard := 0; len(above) < 3-rank && guard < 120; guard++ {
			v := ans + 1 + rand.Intn(24)
			if v%m != 0 && !used[v] {
				used[v] = true
				above = append(above, v)
			}
		}
		dVals := append(below, above...)
		for v := ans + 1; len(dVals) < 3; v++ {
			if v%m != 0 && !used[v] {
				used[v] = true
				dVals = append(dVals, v)
			}
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number is a multiple of %d?", m),
			correct:     strconv.Itoa(ans),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("Skip-counting by %d reaches %d x %d = %d. None of the other choices divides evenly by %d.", m, m, k, ans, m),
		})
	case 1:
		// Which number is a factor of N? Mix smaller non-factors and larger non-factors/multiples across all 4 ranks.
		targets := []int{24, 28, 30, 32, 36, 40, 42, 45, 48, 54, 56, 60, 63, 64, 72}
		n := targets[rand.Intn(len(targets))]
		var facs []int
		for d := 5; d <= n/2; d++ {
			if n%d != 0 {
				continue
			}
			snf := 0
			for v := 2; v < d; v++ {
				if n%v != 0 {
					snf++
				}
			}
			if snf >= 2 {
				facs = append(facs, d)
			}
		}
		ans := facs[rand.Intn(len(facs))]
		// Pick target rank 0..3 when enough smaller non-factors exist.
		var smallNonFac []int
		for v := 2; v < ans; v++ {
			if n%v != 0 {
				smallNonFac = append(smallNonFac, v)
			}
		}
		maxRank := min(3, len(smallNonFac))
		rank := rand.Intn(maxRank + 1)
		rand.Shuffle(len(smallNonFac), func(i, j int) { smallNonFac[i], smallNonFac[j] = smallNonFac[j], smallNonFac[i] })
		used := map[int]bool{ans: true}
		dVals := make([]int, 0, 3)
		for i := 0; i < rank; i++ {
			used[smallNonFac[i]] = true
			dVals = append(dVals, smallNonFac[i])
		}
		for guard := 0; len(dVals) < 3 && guard < 120; guard++ {
			v := ans + 1 + rand.Intn(n)
			if n%v != 0 && !used[v] {
				used[v] = true
				dVals = append(dVals, v)
			}
		}
		for v := n + 1; len(dVals) < 3; v++ {
			if n%v != 0 && !used[v] {
				used[v] = true
				dVals = append(dVals, v)
			}
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number is a factor of %d?", n),
			correct:     strconv.Itoa(ans),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("%d fits evenly inside %d (%d x %d = %d), so %d is a factor of %d.", ans, n, ans, n/ans, n, ans, n),
		})
	case 2:
		// Which list contains ONLY multiples of m? Match span, starting window (>= 10),
		// final-value rank (0..3) and equal-spacing probability (25% on key and each
		// distractor) so rank, spacing, gap size and digit width carry no blind shortcut.
		m := 4 + rand.Intn(8) // 4..11
		minFirstK := (10 + m - 1) / m
		minK4 := minFirstK + 8
		k4Span := 4
		if m == 7 {
			k4Span = 3
		}
		k4 := minK4 + rand.Intn(k4Span)
		pickGapSet := func(end int) [4]int {
			switch rand.Intn(4) {
			case 0:
				return [4]int{end - 6, end - 4, end - 2, end} // evenly spaced (25%)
			case 1:
				return [4]int{end - 5, end - 4, end - 2, end}
			case 2:
				return [4]int{end - 5, end - 3, end - 2, end}
			default:
				return [4]int{end - 6, end - 5, end - 3, end}
			}
		}
		ks := pickGapSet(k4)
		keyNums := [4]int{m * ks[0], m * ks[1], m * ks[2], m * ks[3]}
		keySet := map[int]bool{keyNums[0]: true, keyNums[1]: true, keyNums[2]: true, keyNums[3]: true}
		c4 := keyNums[3]

		// Decide how many distractors end strictly below c4 (0..3) and shuffle which slot is below.
		rank := rand.Intn(4)
		below := [3]bool{}
		for i := 0; i < rank; i++ {
			below[i] = true
		}
		rand.Shuffle(3, func(i, j int) { below[i], below[j] = below[j], below[i] })

		fmtList := func(a [4]int) string {
			return fmt.Sprintf("%d, %d, %d, %d", a[0], a[1], a[2], a[3])
		}
		usedLists := map[string]bool{fmtList(keyNums): true}
		distFirstCounts := map[int]int{}
		distLastCounts := map[int]int{}
		var dStrs [3]string

		buildEvenWrongStep := func(wantBelow bool) ([4]int, bool) {
			for guard := 0; guard < 80; guard++ {
				step := 2*m + 1
				if rand.Intn(2) == 0 {
					step = 2*m - 1
				}
				var last int
				if wantBelow {
					last = c4 - 1 - rand.Intn(2*m)
				} else {
					last = c4 + 1 + rand.Intn(2*m)
				}
				cand := [4]int{last - 3*step, last - 2*step, last - step, last}
				if cand[0] < 10 {
					continue
				}
				if (cand[0] != keyNums[0] && distFirstCounts[cand[0]] >= 2) ||
					(cand[3] != keyNums[3] && distLastCounts[cand[3]] >= 2) {
					continue
				}
				allMult := cand[0]%m == 0 && cand[1]%m == 0 && cand[2]%m == 0 && cand[3]%m == 0
				if !allMult && !usedLists[fmtList(cand)] {
					return cand, true
				}
			}
			return [4]int{}, false
		}

		// Unevenly-spaced near-multiple lists (3 multiples + 1 near-miss) using the same
		// gap templates as the key so span, first-number rank and digit widths align.
		buildNearList := func(wantBelow bool) [4]int {
			for guard := 0; guard < 200; guard++ {
				var endK int
				if wantBelow {
					endK = k4 - 1 - rand.Intn(2) // k4-2 .. k4-1
				} else {
					endK = k4 + 1 + rand.Intn(2) // k4+1 .. k4+2
				}
				picked := pickGapSet(endK)
				cand := [4]int{m * picked[0], m * picked[1], m * picked[2], m * picked[3]}
				badIdx := rand.Intn(4)
				off := 1 + rand.Intn(m-1)
				if rand.Intn(2) == 0 {
					cand[badIdx] += off
				} else {
					cand[badIdx] -= off
				}
				if cand[0] < 10 || !(cand[0] < cand[1] && cand[1] < cand[2] && cand[2] < cand[3]) {
					continue
				}
				if wantBelow && cand[3] >= c4 {
					continue
				}
				if !wantBelow && cand[3] <= c4 {
					continue
				}
				if (cand[0] != keyNums[0] && distFirstCounts[cand[0]] >= 2) ||
					(cand[3] != keyNums[3] && distLastCounts[cand[3]] >= 2) {
					continue
				}
				shared := 0
				for _, v := range cand {
					if keySet[v] {
						shared++
					}
				}
				if shared > 1 && guard < 140 {
					continue
				}
				if !usedLists[fmtList(cand)] {
					return cand
				}
			}
			// Deterministic safe fallback respecting wantBelow, cand[0] >= 10 and uniqueness.
			for shift := 1; shift <= 12; shift++ {
				var cand [4]int
				if wantBelow {
					last := c4 - shift
					if last%m == 0 {
						last--
					}
					cand = [4]int{last - 6*m, last - 4*m, last - 2*m, last}
				} else {
					last := c4 + shift
					if last%m == 0 {
						last++
					}
					cand = [4]int{last - 6*m, last - 4*m, last - 2*m, last}
				}
				if cand[0] >= 10 && !usedLists[fmtList(cand)] &&
					!(cand[0] != keyNums[0] && distFirstCounts[cand[0]] >= 2) &&
					!(cand[3] != keyNums[3] && distLastCounts[cand[3]] >= 2) {
					return cand
				}
			}
			if wantBelow {
				return [4]int{c4 - 6*m - 1, c4 - 4*m - 1, c4 - 2*m - 1, c4 - 1}
			}
			return [4]int{c4 - 6*m + 1, c4 - 4*m + 1, c4 - 2*m + 1, c4 + 1}
		}

		for di := 0; di <= 2; di++ {
			if rand.Intn(4) == 0 {
				if cand, ok := buildEvenWrongStep(below[di]); ok {
					usedLists[fmtList(cand)] = true
					distFirstCounts[cand[0]]++
					distLastCounts[cand[3]]++
					dStrs[di] = fmtList(cand)
					continue
				}
			}
			cand := buildNearList(below[di])
			usedLists[fmtList(cand)] = true
			distFirstCounts[cand[0]]++
			distLastCounts[cand[3]]++
			dStrs[di] = fmtList(cand)
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which list contains ONLY multiples of %d?", m),
			correct:     fmtList(keyNums),
			distractors: dStrs,
			explanation: fmt.Sprintf("%d = %d x %d, %d = %d x %d, %d = %d x %d and %d = %d x %d. Each other list contains a number not divisible by %d.",
				keyNums[0], m, ks[0], keyNums[1], m, ks[1], keyNums[2], m, ks[2], keyNums[3], m, ks[3], m),
		})
	default:
		// Strict 2x2 factor-vs-multiple relationship grid ({multiple, factor} x {multiple, factor})
		// holding identical number order across all 4 options, matching 2-digit width on both
		// compared numbers (10 <= a < prod <= 99) and flipping stem order 50/50 so neither digit
		// width, character-masked length nor number order reveals the key without knowing the words.
		var a, b int
		for {
			a = 10 + rand.Intn(23) // 10..32
			b = 2 + rand.Intn(8)   // 2..9
			if a*b <= 99 {
				break
			}
		}
		prod := a * b
		first, second := prod, a
		correct := fmt.Sprintf("%d is a multiple of %d and %d is a factor of %d", first, second, second, first)
		d1 := fmt.Sprintf("%d is a factor of %d and %d is a multiple of %d", first, second, second, first)
		if rand.Intn(2) == 0 {
			first, second = a, prod
			correct = fmt.Sprintf("%d is a factor of %d and %d is a multiple of %d", first, second, second, first)
			d1 = fmt.Sprintf("%d is a multiple of %d and %d is a factor of %d", first, second, second, first)
		}
		d2 := fmt.Sprintf("%d is a multiple of %d and %d is a multiple of %d", first, second, second, first)
		d3 := fmt.Sprintf("%d is a factor of %d and %d is a factor of %d", first, second, second, first)
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Since %d x %d = %d, which statement correctly describes %d and %d?", a, b, prod, first, second),
			correct:     correct,
			distractors: [3]string{d1, d2, d3},
			explanation: fmt.Sprintf("Factors divide evenly into a number (%d divides %d), while multiples come from skip-counting (%d = %d x %d is a multiple of %d).", a, prod, prod, a, b, a),
		})
	}
}

func g4ExplainPrimeOrComposite(n int) (isPrime bool, note string) {
	if n < 2 {
		return false, fmt.Sprintf("%d has only 1 factor (neither prime nor composite).", n)
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false, fmt.Sprintf("%d = %d x %d (composite).", n, d, n/d)
		}
	}
	return true, fmt.Sprintf("%d has only factors 1 and %d (prime).", n, n)
}

// grade4PrimeProblem serves Grade 4 (4.OA.4) prime identification split by KP:
// KP 1 counts primes among 4 numbers including tricky odd composites (excluding
// worked 13 and 15), KP 2 tests applied sets and proofs for 1, 2 and odd
// composites and KP 0 mixes both.
func grade4PrimeProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		primes := []int{3, 5, 7, 11, 17, 19, 23, 29, 31, 37, 41, 43, 47}
		oddComps := []int{9, 21, 25, 27, 33, 35, 39, 45}
		evenComps := []int{4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 26, 28}
		wantPrimes := 1 + rand.Intn(3) // 1, 2 or 3 primes
		used := map[int]bool{}
		nums := make([]int, 0, 4)
		for len(nums) < wantPrimes {
			v := primes[rand.Intn(len(primes))]
			if !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		// Always include at least one tricky odd composite so "odd = prime" fails.
		for len(nums) < 4 {
			src := oddComps
			if wantPrimes <= 2 && len(nums) == 3 && rand.Intn(2) == 0 {
				src = evenComps
			}
			v := src[rand.Intn(len(src))]
			if !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		rand.Shuffle(len(nums), func(i, j int) { nums[i], nums[j] = nums[j], nums[i] })
		notes := make([]string, len(nums))
		for i, v := range nums {
			_, notes[i] = g4ExplainPrimeOrComposite(v)
		}
		return arithProb(kp,
			fmt.Sprintf("How many of these numbers are prime: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]),
			strconv.Itoa(wantPrimes),
			fmt.Sprintf("A prime number has exactly 2 distinct factors (1 and itself). %s Total prime numbers: %d.", strings.Join(notes, " "), wantPrimes))
	}

	// KP 2: parameterized 4-mode generator (>150 distinct stems, rank-balanced
	// numbers and length-balanced explanations so neither maxNum nor longest-option works).
	allPrimes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73}
	oddComps := []int{9, 15, 21, 25, 27, 33, 35, 39, 45, 49, 51, 55, 57, 63, 65, 69, 75, 77, 81, 85, 87, 91}
	switch rand.Intn(4) {
	case 0:
		// Which number in this list is prime? Balance target across all 4 sorted ranks (0..3).
		rank := rand.Intn(4)
		nonPrimes := append([]int{1}, oddComps...)
		var pVal int
		var below, above []int
		for guard := 0; guard < 120; guard++ {
			pVal = allPrimes[2+rand.Intn(len(allPrimes)-2)] // 5..73
			below, above = below[:0], above[:0]
			for _, np := range nonPrimes {
				if np < pVal {
					below = append(below, np)
				} else if np > pVal {
					above = append(above, np)
				}
			}
			if len(below) >= rank && len(above) >= 3-rank {
				break
			}
		}
		rand.Shuffle(len(below), func(i, j int) { below[i], below[j] = below[j], below[i] })
		rand.Shuffle(len(above), func(i, j int) { above[i], above[j] = above[j], above[i] })
		dVals := append(append([]int{}, below[:rank]...), above[:3-rank]...)
		all4 := append([]int{pVal}, dVals...)
		sort.Ints(all4)
		_, pNote := g4ExplainPrimeOrComposite(pVal)
		_, d0Note := g4ExplainPrimeOrComposite(dVals[0])
		_, d1Note := g4ExplainPrimeOrComposite(dVals[1])
		_, d2Note := g4ExplainPrimeOrComposite(dVals[2])
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number in this list is prime: %d, %d, %d or %d?", all4[0], all4[1], all4[2], all4[3]),
			correct:     strconv.Itoa(pVal),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("%s %s %s %s", pNote, d0Note, d1Note, d2Note),
		})
	case 1:
		// Which list contains ONLY prime numbers? Four equal-format 3-number lists.
		ps := append([]int(nil), allPrimes[:16]...)
		rand.Shuffle(len(ps), func(i, j int) { ps[i], ps[j] = ps[j], ps[i] })
		cList := []int{ps[0], ps[1], ps[2]}
		sort.Ints(cList)
		oc := append([]int(nil), oddComps[:12]...)
		rand.Shuffle(len(oc), func(i, j int) { oc[i], oc[j] = oc[j], oc[i] })
		d1 := []int{1, ps[3], ps[4]}
		d2 := []int{ps[5], oc[0], ps[6]}
		d3 := []int{ps[7], oc[1], ps[8]}
		sort.Ints(d1)
		sort.Ints(d2)
		sort.Ints(d3)
		fmt3 := func(s []int) string { return fmt.Sprintf("%d, %d, %d", s[0], s[1], s[2]) }
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        "Which list contains ONLY prime numbers?",
			correct:     fmt3(cList),
			distractors: [3]string{fmt3(d1), fmt3(d2), fmt3(d3)},
			explanation: fmt.Sprintf("%s each have exactly two distinct factors. In the other lists, 1 is neither prime nor composite, and %d and %d are composite.", fmt3(cList), oc[0], oc[1]),
		})
	case 2:
		// Which set contains ZERO prime numbers? Four equal-format 3-number lists (includes 2 as even-prime trap).
		oc := append([]int(nil), oddComps[:14]...)
		rand.Shuffle(len(oc), func(i, j int) { oc[i], oc[j] = oc[j], oc[i] })
		cList := []int{1, oc[0], oc[1]}
		sort.Ints(cList)
		pTrap := allPrimes[3+rand.Intn(10)]
		pTrap2 := allPrimes[3+rand.Intn(10)]
		for pTrap2 == pTrap {
			pTrap2 = allPrimes[3+rand.Intn(10)]
		}
		d1 := []int{2, oc[2], oc[3]}
		d2 := []int{1, pTrap, oc[4]}
		d3 := []int{oc[5], pTrap2, oc[6]}
		sort.Ints(d1)
		sort.Ints(d2)
		sort.Ints(d3)
		fmt3 := func(s []int) string { return fmt.Sprintf("%d, %d, %d", s[0], s[1], s[2]) }
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        "Which set contains ZERO prime numbers?",
			correct:     fmt3(cList),
			distractors: [3]string{fmt3(d1), fmt3(d2), fmt3(d3)},
			explanation: fmt.Sprintf("1 is neither prime nor composite, and %d and %d are composite, so %s has zero primes. In the other sets, 2, %d and %d are prime.", oc[0], oc[1], fmt3(cList), pTrap, pTrap2),
		})
	default:
		// Why is N NOT a prime number? Parallel equal-length factorization proofs (must check multiplication).
		type oddFact struct {
			n, a, b  int
			f1a, f1b int
			f2a, f2b int
		}
		pool := []oddFact{
			{21, 3, 7, 4, 5, 2, 11},
			{27, 3, 9, 4, 7, 6, 4},
			{33, 3, 11, 4, 8, 5, 7},
			{35, 5, 7, 4, 9, 3, 12},
			{39, 3, 13, 4, 9, 5, 8},
			{45, 5, 9, 6, 7, 4, 11},
			{49, 7, 7, 6, 8, 5, 9},
			{51, 3, 17, 7, 7, 6, 8},
			{55, 5, 11, 7, 8, 6, 9},
			{57, 3, 19, 7, 8, 6, 9},
			{63, 7, 9, 6, 11, 5, 12},
			{65, 5, 13, 7, 9, 8, 8},
			{69, 3, 23, 7, 10, 8, 9},
			{77, 7, 11, 8, 9, 6, 13},
			{81, 9, 9, 7, 11, 8, 10},
			{85, 5, 17, 7, 12, 9, 9},
			{87, 3, 29, 7, 12, 8, 11},
			{91, 7, 13, 8, 11, 9, 10},
		}
		it := pool[rand.Intn(len(pool))]
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:    fmt.Sprintf("Why is %d NOT a prime number even though it is odd?", it.n),
			correct: fmt.Sprintf("Because %d = %d x %d, giving more than two factors", it.n, it.a, it.b),
			distractors: [3]string{
				fmt.Sprintf("Because %d = %d x %d, giving more than two factors", it.n, it.f1a, it.f1b),
				fmt.Sprintf("Because %d = %d x %d, giving more than two factors", it.n, it.f2a, it.f2b),
				fmt.Sprintf("Because %d has only the two factors 1 and %d", it.n, it.n),
			},
			explanation: fmt.Sprintf("Check the multiplication: %d x %d = %d, so %d has factors beyond 1 and itself and is composite.", it.a, it.b, it.n, it.n),
		})
	}
}

// grade4CompositeProblem serves Grade 4 (4.OA.4) composite identification split
// by KP: KP 1 counts composites across overlapping sizes 16..91 including 77
// and 91 (defeating both size and 2/3/5-only shortcuts while excluding worked
// 21, 29, 39, 49 and 53), KP 2 proves composite vs prime on tricky numbers and
// KP 0 mixes both.
func grade4CompositeProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		// Overlapping range 16..91 for BOTH primes and composites (excluding worked 21, 29, 39, 49, 53).
		primes := []int{17, 19, 23, 31, 37, 41, 43, 47, 59, 61, 67, 71, 73, 79, 83, 89}
		comps := []int{16, 18, 22, 25, 27, 33, 35, 42, 45, 51, 55, 57, 63, 77, 91}
		compsSeven := []int{77, 91}
		wantComps := 1 + rand.Intn(3) // 1, 2 or 3 composites
		used := map[int]bool{}
		nums := make([]int, 0, 4)
		if rand.Intn(2) == 0 {
			// Include 77 = 7x11 or 91 = 7x13 regularly so checking only 2, 3 and 5 fails.
			v := compsSeven[rand.Intn(len(compsSeven))]
			used[v] = true
			nums = append(nums, v)
		}
		for len(nums) < wantComps {
			v := comps[rand.Intn(len(comps))]
			if !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		for len(nums) < 4 {
			v := primes[rand.Intn(len(primes))]
			if !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		rand.Shuffle(len(nums), func(i, j int) { nums[i], nums[j] = nums[j], nums[i] })
		notes := make([]string, len(nums))
		for i, v := range nums {
			_, notes[i] = g4ExplainPrimeOrComposite(v)
		}
		return arithProb(kp,
			fmt.Sprintf("How many of these numbers are composite: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]),
			strconv.Itoa(wantComps),
			fmt.Sprintf("A composite number has more than 2 factors (it splits into a x b with both > 1). %s Total composite numbers: %d.", strings.Join(notes, " "), wantComps))
	}

	// KP 2: parameterized 4-mode generator (>150 distinct stems, balanced ranks
	// and balanced prime/composite verdicts so size and length shortcuts fail).
	allPrimes := []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97}
	oddComps := []int{9, 15, 21, 25, 27, 33, 35, 39, 45, 49, 51, 55, 57, 63, 65, 69, 75, 77, 81, 85, 87, 91}
	switch rand.Intn(4) {
	case 0:
		// Which number in this list is composite? Balance composite across all 4 sorted ranks (0..3).
		rank := rand.Intn(4)
		nonComps := append([]int{1}, allPrimes...)
		var cVal int
		var below, above []int
		for guard := 0; guard < 120; guard++ {
			cVal = oddComps[rand.Intn(len(oddComps))]
			below, above = below[:0], above[:0]
			for _, nc := range nonComps {
				if nc < cVal {
					below = append(below, nc)
				} else if nc > cVal {
					above = append(above, nc)
				}
			}
			if len(below) >= rank && len(above) >= 3-rank {
				break
			}
		}
		rand.Shuffle(len(below), func(i, j int) { below[i], below[j] = below[j], below[i] })
		rand.Shuffle(len(above), func(i, j int) { above[i], above[j] = above[j], above[i] })
		dVals := append(append([]int{}, below[:rank]...), above[:3-rank]...)
		all4 := append([]int{cVal}, dVals...)
		sort.Ints(all4)
		_, cNote := g4ExplainPrimeOrComposite(cVal)
		_, d0Note := g4ExplainPrimeOrComposite(dVals[0])
		_, d1Note := g4ExplainPrimeOrComposite(dVals[1])
		_, d2Note := g4ExplainPrimeOrComposite(dVals[2])
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        fmt.Sprintf("Which number in this list is composite: %d, %d, %d or %d?", all4[0], all4[1], all4[2], all4[3]),
			correct:     strconv.Itoa(cVal),
			distractors: [3]string{strconv.Itoa(dVals[0]), strconv.Itoa(dVals[1]), strconv.Itoa(dVals[2])},
			explanation: fmt.Sprintf("%s %s %s %s", cNote, d0Note, d1Note, d2Note),
		})
	case 1:
		// Which list contains ONLY composite numbers? Four equal-format 3-number lists.
		cs := append([]int(nil), oddComps...)
		rand.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
		cList := []int{cs[0], cs[1], cs[2]}
		sort.Ints(cList)
		pTrap := allPrimes[6+rand.Intn(12)]
		d1 := []int{1, cs[3], cs[4]}
		d2 := []int{2, cs[5], cs[6]}
		d3 := []int{cs[7], pTrap, cs[8]}
		sort.Ints(d1)
		sort.Ints(d2)
		sort.Ints(d3)
		fmt3 := func(s []int) string { return fmt.Sprintf("%d, %d, %d", s[0], s[1], s[2]) }
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:        "Which list contains ONLY composite numbers?",
			correct:     fmt3(cList),
			distractors: [3]string{fmt3(d1), fmt3(d2), fmt3(d3)},
			explanation: fmt.Sprintf("Every number in %s splits into factors greater than 1. In the other lists, 1 is neither prime nor composite, and 2 and %d are prime.", fmt3(cList), pTrap),
		})
	case 2:
		// Balanced 50% composite / 50% prime: "N is not divisible by 2 or 3. Is N prime or composite?"
		if rand.Intn(2) == 0 {
			type compCase struct {
				n, a, b  int
				f1a, f1b int
			}
			pool := []compCase{
				{25, 5, 5, 4, 6},
				{35, 5, 7, 4, 9},
				{49, 7, 7, 6, 8},
				{55, 5, 11, 7, 8},
				{65, 5, 13, 7, 9},
				{77, 7, 11, 8, 9},
				{85, 5, 17, 9, 9},
				{91, 7, 13, 8, 11},
				{95, 5, 19, 8, 12},
			}
			it := pool[rand.Intn(len(pool))]
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("%d is not divisible by 2 or 3. Is %d prime or composite?", it.n, it.n),
				correct: fmt.Sprintf("Composite, because %d = %d x %d", it.n, it.a, it.b),
				distractors: [3]string{
					fmt.Sprintf("Composite, because %d = %d x %d", it.n, it.f1a, it.f1b),
					fmt.Sprintf("Prime, because %d has only 1 and %d", it.n, it.n),
					fmt.Sprintf("Prime, because 2 and 3 do not divide %d", it.n),
				},
				explanation: fmt.Sprintf("Keep checking factors past 2 and 3: %d = %d x %d, so %d has more than two factors and is composite.", it.n, it.a, it.b, it.n),
			})
		}
		type primeCase struct {
			n        int
			f1a, f1b int
			f2a, f2b int
		}
		pool := []primeCase{
			{29, 4, 7, 3, 9},
			{31, 4, 8, 5, 6},
			{37, 5, 7, 4, 9},
			{41, 6, 7, 5, 8},
			{43, 6, 7, 5, 9},
			{47, 6, 8, 5, 9},
			{53, 7, 7, 6, 9},
			{59, 7, 8, 6, 10},
			{61, 7, 9, 6, 10},
			{67, 7, 9, 8, 8},
			{71, 7, 10, 8, 9},
			{73, 8, 9, 7, 10},
			{79, 8, 10, 7, 11},
			{83, 9, 9, 7, 12},
			{89, 9, 10, 8, 11},
		}
		it := pool[rand.Intn(len(pool))]
		stop := 2
		for stop*stop <= it.n {
			stop++
		}
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:    fmt.Sprintf("%d is not divisible by 2 or 3. Is %d prime or composite?", it.n, it.n),
			correct: fmt.Sprintf("Prime, because %d has only 1 and %d", it.n, it.n),
			distractors: [3]string{
				fmt.Sprintf("Composite, because %d = %d x %d", it.n, it.f1a, it.f1b),
				fmt.Sprintf("Composite, because %d = %d x %d", it.n, it.f2a, it.f2b),
				fmt.Sprintf("Prime, because 2 and 3 do not divide %d", it.n),
			},
			explanation: fmt.Sprintf("Checking factors from 2 up to %d finds none that divide %d evenly. The next pair would start at %d x %d = %d, which is already bigger than %d, so %d has only 1 and %d as factors and is prime.", stop-1, it.n, stop, stop, stop*stop, it.n, it.n, it.n),
		})
	default:
		// Which factor pair proves N is composite? Four equal-format "a x b" choices.
		type pairCase struct {
			n, a, b  int
			d1a, d1b int
			d2a, d2b int
			d3a, d3b int
		}
		pool := []pairCase{
			{27, 3, 9, 4, 7, 5, 5, 6, 4},
			{33, 3, 11, 4, 8, 5, 7, 6, 5},
			{35, 5, 7, 4, 9, 6, 6, 3, 12},
			{39, 3, 13, 5, 8, 4, 10, 6, 6},
			{45, 5, 9, 6, 7, 4, 11, 5, 8},
			{49, 7, 7, 6, 8, 5, 10, 4, 12},
			{51, 3, 17, 7, 7, 6, 8, 4, 13},
			{55, 5, 11, 7, 8, 6, 9, 4, 14},
			{57, 3, 19, 7, 8, 6, 9, 5, 11},
			{63, 7, 9, 6, 10, 8, 8, 5, 13},
			{65, 5, 13, 7, 9, 8, 8, 6, 11},
			{69, 3, 23, 7, 10, 8, 9, 6, 11},
			{75, 5, 15, 7, 11, 8, 9, 6, 12},
			{77, 7, 11, 8, 9, 6, 13, 7, 10},
			{81, 9, 9, 7, 11, 8, 10, 6, 13},
			{85, 5, 17, 7, 12, 9, 9, 8, 11},
			{87, 3, 29, 7, 12, 8, 11, 9, 10},
			{91, 7, 13, 8, 11, 9, 10, 6, 15},
			{93, 3, 31, 7, 13, 8, 12, 9, 10},
			{95, 5, 19, 7, 13, 8, 12, 9, 11},
		}
		it := pool[rand.Intn(len(pool))]
		return makeG4ArithChoice(kp, g4ArithChoice{
			stem:    fmt.Sprintf("Which factor pair proves that %d is a composite number?", it.n),
			correct: fmt.Sprintf("%d x %d", it.a, it.b),
			distractors: [3]string{
				fmt.Sprintf("%d x %d", it.d1a, it.d1b),
				fmt.Sprintf("%d x %d", it.d2a, it.d2b),
				fmt.Sprintf("%d x %d", it.d3a, it.d3b),
			},
			explanation: fmt.Sprintf("%d x %d = %d uses two whole numbers greater than 1, proving %d is composite.", it.a, it.b, it.n, it.n),
		})
	}
}

// grade4DivisibilityProblem serves Grade 4 divisibility rules split by KP:
// KP 1 uses ones-digit rules (2, 5, 10), KP 2 uses the digit-sum rule for 9
// (unique missing digit), KP 3 combines 2 and 3 for divisibility by 6 and KP 0
// mixes all three.
func grade4DivisibilityProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	switch mode {
	case 1:
		div := []int{2, 5, 10}[rand.Intn(3)]
		used := map[int]bool{135: true, 234: true, 126: true}
		want := 1 + rand.Intn(3) // 1..3 qualifying
		nums := make([]int, 0, 4)
		for len(nums) < want {
			v := 105 + rand.Intn(890)
			if v%div == 0 && !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		for len(nums) < 4 {
			v := 105 + rand.Intn(890)
			if v%div != 0 && !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		rand.Shuffle(len(nums), func(i, j int) { nums[i], nums[j] = nums[j], nums[i] })
		var hits []string
		for _, v := range nums {
			if v%div == 0 {
				hits = append(hits, strconv.Itoa(v))
			}
		}
		rule := "ends in 0, 2, 4, 6 or 8"
		if div == 5 {
			rule = "ends in 0 or 5"
		} else if div == 10 {
			rule = "ends in 0"
		}
		return arithProb(kp,
			fmt.Sprintf("How many of these numbers are divisible by %d: %d, %d, %d and %d? (enter a number)", div, nums[0], nums[1], nums[2], nums[3]),
			strconv.Itoa(want),
			fmt.Sprintf("Every ten is divisible by 2, 5 and 10, so check only the ones digit: a number is divisible by %d when it %s. Qualifying: %s (%d total).", div, rule, strings.Join(hits, ", "), want))
	case 2:
		var a, c int
		for {
			a = 1 + rand.Intn(9)
			c = rand.Intn(10)
			// Skip (a+c)%9 == 0 (both 0 and 9 would be valid) and worked 2_4 / 4_8.
			if (a+c)%9 != 0 && !(a == 2 && c == 4) && !(a == 4 && c == 8) {
				break
			}
		}
		d := 9 - (a+c)%9
		sum := a + d + c
		return arithProb(kp,
			fmt.Sprintf("The three-digit number %d_%d is divisible by 9. What is the missing middle digit? (enter a single digit)", a, c),
			strconv.Itoa(d),
			fmt.Sprintf("For divisibility by 9, the digit sum must be a multiple of 9. The known digits add to %d + %d = %d. Adding %d reaches %d (a multiple of 9), so the missing digit is %d.", a, c, a+c, d, sum, d))
	default:
		used := map[int]bool{234: true, 126: true}
		want := 1 + rand.Intn(3)
		nums := make([]int, 0, 4)
		for len(nums) < want {
			v := 36 + rand.Intn(260)
			if v%6 == 0 && !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		for len(nums) < 4 {
			v := 36 + rand.Intn(260)
			if v%6 != 0 && !used[v] {
				used[v] = true
				nums = append(nums, v)
			}
		}
		rand.Shuffle(len(nums), func(i, j int) { nums[i], nums[j] = nums[j], nums[i] })
		notes := make([]string, len(nums))
		for i, v := range nums {
			dsum := v/100 + (v/10)%10 + v%10
			if v%6 == 0 {
				notes[i] = fmt.Sprintf("%d is even and digit sum %d divides by 3 (yes).", v, dsum)
			} else if v%2 != 0 {
				notes[i] = fmt.Sprintf("%d is odd (no).", v)
			} else {
				notes[i] = fmt.Sprintf("%d is even, yet digit sum %d does not divide by 3 (no).", v, dsum)
			}
		}
		return arithProb(kp,
			fmt.Sprintf("How many of these numbers are divisible by 6: %d, %d, %d and %d? (enter a number)", nums[0], nums[1], nums[2], nums[3]),
			strconv.Itoa(want),
			fmt.Sprintf("Divisibility by 6 requires passing BOTH the 2 rule (even) AND the 3 rule (digit sum divisible by 3). %s Total: %d.", strings.Join(notes, " "), want))
	}
}

// grade4AreaModelProblem serves Grade 4 (4.NBT.5) distributive area-model
// multiplication split by KP: KP 1 finds one partial-product box, KP 2 adds
// all four boxes for the total product and KP 0 mixes both (excluding worked
// 24 x 16 and 38 x 26).
func grade4AreaModelProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	var a, b int
	for {
		a = 12 + rand.Intn(37) // 12..48
		b = 12 + rand.Intn(27) // 12..38
		if a%10 == 0 || b%10 == 0 {
			continue
		}
		if (a == 24 && b == 16) || (a == 16 && b == 24) || (a == 38 && b == 26) || (a == 26 && b == 38) || (a == 23 && b == 14) || (a == 14 && b == 23) {
			continue
		}
		break
	}
	aT, aO := (a/10)*10, a%10
	bT, bO := (b/10)*10, b%10
	p1, p2, p3, p4 := aT*bT, aO*bT, aT*bO, aO*bO
	total := a * b
	f := map[string]string{
		"a": strconv.Itoa(a), "b": strconv.Itoa(b),
		"a_tens": strconv.Itoa(aT), "a_ones": strconv.Itoa(aO),
		"b_tens": strconv.Itoa(bT), "b_ones": strconv.Itoa(bO),
		"product": strconv.Itoa(total),
	}
	if mode == 1 {
		// Require decomposing the place values (tens x tens, ones x tens or tens x ones — never trivial 1-digit ones x ones).
		type boxSpec struct {
			desc string
			x, y int
			val  int
		}
		boxes := []boxSpec{
			{fmt.Sprintf("the tens part of %d by the tens part of %d", a, b), aT, bT, p1},
			{fmt.Sprintf("the ones part of %d by the tens part of %d", a, b), aO, bT, p2},
			{fmt.Sprintf("the tens part of %d by the ones part of %d", a, b), aT, bO, p3},
		}
		box := boxes[rand.Intn(len(boxes))]
		return generator.Problem{
			Question:    fmt.Sprintf("To multiply %d x %d with an area model, split each factor into tens and ones. What number goes in the box multiplying %s? (enter a number)", a, b, box.desc),
			Answer:      strconv.Itoa(box.val),
			Explanation: fmt.Sprintf("Split %d = %d + %d and %d = %d + %d. Multiplying %s gives %d x %d = %d.", a, aT, aO, b, bT, bO, box.desc, box.x, box.y, box.val),
			Facts:       f,
			KPOrdinal:   kp,
		}
	}
	return generator.Problem{
		Question:    fmt.Sprintf("An area model splits %d x %d into four boxes: %d x %d, %d x %d, %d x %d and %d x %d. What is the total product? (enter a number)", a, b, aT, bT, aO, bT, aT, bO, aO, bO),
		Answer:      strconv.Itoa(total),
		Explanation: fmt.Sprintf("Compute all four boxes: %d x %d = %d, %d x %d = %d, %d x %d = %d and %d x %d = %d. Add all four: %d + %d + %d + %d = %d.", aT, bT, p1, aO, bT, p2, aT, bO, p3, aO, bO, p4, p1, p2, p3, p4, total),
		Facts:       f,
		KPOrdinal:   kp,
	}
}

// grade4TwoByTwoProblem serves Grade 4 (4.NBT.5) two-digit by two-digit
// multiplication split strictly by KP: KP 1 direct exact product, KP 2 word
// exact product, KP 3 rounded-tens word estimate and KP 0 mixes all three.
func grade4TwoByTwoProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		// Independent review/quiz (kp == 0) assesses exact 2x2 multiplication
		// (direct or word problem) rather than rounding estimation alone.
		mode = 1 + rand.Intn(2)
	}
	var a, b int
	for {
		if mode == 1 {
			a = 12 + rand.Intn(37) // 12..48
			b = 12 + rand.Intn(37)
		} else {
			a = 12 + rand.Intn(37) // 12..48
			b = 12 + rand.Intn(27) // 12..38
		}
		if a%10 == 0 || b%10 == 0 {
			continue
		}
		if mode == 3 && (a%10 == 5 || b%10 == 5) {
			continue
		}
		if (a == 38 && b == 26) || (a == 26 && b == 38) || (a == 24 && b == 16) || (a == 16 && b == 24) || (a == 38 && b == 23) || (a == 23 && b == 38) || (a == 23 && b == 14) || (a == 14 && b == 23) {
			continue
		}
		break
	}
	aT, aO := (a/10)*10, a%10
	bT, bO := (b/10)*10, b%10
	p1, p2, p3, p4 := aT*bT, aO*bT, aT*bO, aO*bO
	total := a * b
	expl := fmt.Sprintf("Split %d = %d + %d and %d = %d + %d. Compute all four partial products: %d x %d = %d, %d x %d = %d, %d x %d = %d and %d x %d = %d. Add them: %d + %d + %d + %d = %d.",
		a, aT, aO, b, bT, bO, aT, bT, p1, aO, bT, p2, aT, bO, p3, aO, bO, p4, p1, p2, p3, p4, total)
	f := map[string]string{
		"a": strconv.Itoa(a), "b": strconv.Itoa(b),
		"product": strconv.Itoa(total), "answer": strconv.Itoa(total),
	}
	if mode == 1 {
		return generator.Problem{
			Question:    fmt.Sprintf("What is %d x %d? (enter a number)", a, b),
			Answer:      strconv.Itoa(total),
			Explanation: expl,
			Facts:       f,
			KPOrdinal:   kp,
		}
	}
	contexts := []struct{ verb, group, prep, item string }{
		{"packs", "crates", "in each crate", "lanterns"},
		{"lays", "rows", "in each row", "garden tiles"},
		{"fills", "shelves", "on each shelf", "notebooks"},
		{"bakes", "trays", "on each tray", "muffins"},
	}
	c := contexts[rand.Intn(len(contexts))]
	if mode == 2 {
		return generator.Problem{
			Question:    fmt.Sprintf("A workshop %s %d %s with %d %s %s. How many %s are there in total? (enter a number)", c.verb, a, c.group, b, c.item, c.prep, c.item),
			Answer:      strconv.Itoa(total),
			Explanation: fmt.Sprintf("Multiply %d x %d. %s", a, b, expl),
			Facts:       f,
			KPOrdinal:   kp,
		}
	}
	rA := ((a + 5) / 10) * 10
	rB := ((b + 5) / 10) * 10
	est := rA * rB
	f["estimate"] = strconv.Itoa(est)
	f["answer"] = strconv.Itoa(est)
	return generator.Problem{
		Question:    fmt.Sprintf("A workshop %s %d %s with %d %s %s. Round each factor to the nearest ten to estimate the total number of %s. (enter a number)", c.verb, a, c.group, b, c.item, c.prep, c.item),
		Answer:      strconv.Itoa(est),
		Explanation: fmt.Sprintf("Round %d to %d and %d to %d. Multiply the rounded tens: %d x %d = %d. (The exact product is %d x %d = %d.)", a, rA, b, rB, rA, rB, est, a, b, total),
		Facts:       f,
		KPOrdinal:   kp,
	}
}

// grade4DoublingHalvingProblem serves Grade 4 doubling-and-halving multiplication
// split strictly across three disjoint pair sets (zero overlap including worked
// 12 x 25): KP 1 enters the replacement factor directly after halving or doubling,
// KP 2 fills the missing transformed factor blank, KP 3 computes mental products
// and KP 0 mixes all.
func grade4DoublingHalvingProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	// Build three strictly disjoint pools of (evenF, fiveF) pairs across Grade 4
	// mental-math range (evenF in 12..96, fiveF in {5, 15, 25, 35, 45}), excluding
	// worked 12 x 25 so KP 1, KP 2 and KP 3 never reuse a pair.
	type dhPair struct {
		evenF, fiveF int
		idx          int
	}
	fives := []int{5, 15, 25, 35, 45}
	var setA, setB, setC []dhPair
	isPinnedA := func(e, f int) bool {
		return (e == 16 && f == 25) || (e == 14 && f == 5) || (e == 18 && f == 15) ||
			(e == 24 && f == 25) || (e == 28 && f == 5) || (e == 16 && f == 35)
	}
	pairIdx := 0
	for evenF := 12; evenF <= 96; evenF += 2 {
		if evenF%10 == 0 {
			continue
		}
		for _, fiveF := range fives {
			if evenF == 12 && fiveF == 25 {
				continue
			}
			p := dhPair{evenF: evenF, fiveF: fiveF, idx: pairIdx}
			if isPinnedA(evenF, fiveF) {
				setA = append(setA, p)
				pairIdx++
				continue
			}
			switch pairIdx % 3 {
			case 0:
				setA = append(setA, p)
			case 1:
				setB = append(setB, p)
			default:
				setC = append(setC, p)
			}
			pairIdx++
		}
	}

	if mode == 1 {
		p := setA[rand.Intn(len(setA))]
		evenF, fiveF := p.evenF, p.fiveF
		h, d := evenF/2, fiveF*2
		prod := evenF * fiveF
		flipOrder := (p.idx/2)%2 == 1
		left, right := evenF, fiveF
		if flipOrder {
			left, right = fiveF, evenF
		}
		// Direct numeric missing-factor response (reusing whole-number input) so no
		// choice-only or trailing-zero distractor shortcut can bypass the math.
		var q, expl string
		var ans int
		if p.idx%2 == 0 {
			ans = d
			q = fmt.Sprintf("To keep the product of %d x %d unchanged, you halve %d to %d. What number should replace %d? (enter a number)", left, right, evenF, h, fiveF)
			expl = fmt.Sprintf("Halving %d to %d means you must double %d to %d so the product stays equal: %d x %d = %d x %d = %d.", evenF, h, fiveF, d, left, right, h, d, prod)
		} else {
			ans = h
			q = fmt.Sprintf("To keep the product of %d x %d unchanged, you double %d to %d. What number should replace %d? (enter a number)", left, right, fiveF, d, evenF)
			expl = fmt.Sprintf("Doubling %d to %d means you must halve %d to %d so the product stays equal: %d x %d = %d x %d = %d.", fiveF, d, evenF, h, left, right, h, d, prod)
		}
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(ans),
			Explanation: expl,
			Facts:       map[string]string{"a": strconv.Itoa(evenF), "b": strconv.Itoa(fiveF), "answer": strconv.Itoa(ans), "product": strconv.Itoa(prod)},
			KPOrdinal:   kp,
		}
	}
	if mode == 2 {
		p := setB[rand.Intn(len(setB))]
		evenF, fiveF := p.evenF, p.fiveF
		flipOrder := (p.idx/3)%2 == 1
		askHalved := (p.idx/6)%2 == 0
		left, right := evenF, fiveF
		if flipOrder {
			left, right = fiveF, evenF
		}
		h1, d1 := evenF/2, fiveF*2
		prod := evenF * fiveF
		var q string
		var ans int
		if askHalved {
			ans = h1
			q = fmt.Sprintf("Without changing the product, %d x %d = ___ x %d. What number goes in the blank? (enter a number)", left, right, d1)
		} else {
			ans = d1
			q = fmt.Sprintf("Without changing the product, %d x %d = %d x ___. What number goes in the blank? (enter a number)", left, right, h1)
		}
		return generator.Problem{
			Question:    q,
			Answer:      strconv.Itoa(ans),
			Explanation: fmt.Sprintf("Halve %d to %d and double %d to %d so the product stays equal: %d x %d = %d x %d = %d. So %d goes in the blank.", evenF, h1, fiveF, d1, left, right, h1, d1, prod, ans),
			Facts:       map[string]string{"a": strconv.Itoa(evenF), "b": strconv.Itoa(fiveF), "answer": strconv.Itoa(ans), "product": strconv.Itoa(prod)},
			KPOrdinal:   kp,
		}
	}

	p := setC[rand.Intn(len(setC))]
	evenF, fiveF := p.evenF, p.fiveF
	flipOrder := (p.idx/3)%2 == 1
	left, right := evenF, fiveF
	if flipOrder {
		left, right = fiveF, evenF
	}
	h1, d1 := evenF/2, fiveF*2
	prod := evenF * fiveF
	expl := fmt.Sprintf("Halve %d to %d and double %d to %d: %d x %d = %d x %d = %d.", evenF, h1, fiveF, d1, left, right, h1, d1, prod)
	if h1%2 == 0 && d1 == 50 {
		expl = fmt.Sprintf("Halve %d to %d and double %d to %d (%d x %d). Do it once more: %d x %d = %d.", evenF, h1, fiveF, d1, h1, d1, h1/2, d1*2, prod)
	}
	return generator.Problem{
		Question:    fmt.Sprintf("Use doubling and halving to compute %d x %d. What is the product? (enter a number)", left, right),
		Answer:      strconv.Itoa(prod),
		Explanation: expl,
		Facts:       map[string]string{"a": strconv.Itoa(left), "b": strconv.Itoa(right), "product": strconv.Itoa(prod)},
		KPOrdinal:   kp,
	}
}

// grade4FactFamiliesProblem serves Grade 4 multiplication/division fact families
// split strictly by KP (zero spoiled answers, excluding worked 6 x 8 = 48):
// KP 1 finds the missing factor from a product and one factor, KP 2 identifies
// the equation belonging to the exact same fact family (always including true
// divisions starting with the same product but different factors to defeat the
// "starts with product" shortcut) and KP 0 mixes both.
func grade4FactFamiliesProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 2 {
		mode = 1 + rand.Intn(2)
	}
	if mode == 1 {
		var a, b int
		for {
			a = 3 + rand.Intn(10) // 3..12
			b = 3 + rand.Intn(10)
			if a != b && !((a == 6 && b == 8) || (a == 8 && b == 6)) {
				break
			}
		}
		prod := a * b
		return arithProb(kp,
			fmt.Sprintf("In a multiplication and division fact family, the product is %d and one factor is %d. What is the other factor? (enter a number)", prod, a),
			strconv.Itoa(b),
			fmt.Sprintf("Because %d x %d = %d, the related division %d ÷ %d = %d gives the missing factor %d.", a, b, prod, prod, a, b, b))
	}

	// Curated products with >= 2 distinct non-equal factor pairs (56 stems,
	// excluding worked 48 = 6x8). Every choice set uses exact 2-vs-2 operator
	// (2 x, 2 ÷) and token symmetry so odd-one-out shortcuts fail while keeping
	// >= 2 divisions starting with prod.
	type ffGroup struct {
		prod  int
		pairs [][2]int
	}
	groups := []ffGroup{
		{12, [][2]int{{3, 4}, {6, 2}}},
		{18, [][2]int{{6, 3}, {2, 9}}},
		{20, [][2]int{{4, 5}, {10, 2}}},
		{24, [][2]int{{3, 8}, {6, 4}, {2, 12}}},
		{28, [][2]int{{4, 7}, {14, 2}}},
		{30, [][2]int{{5, 6}, {10, 3}, {2, 15}}},
		{32, [][2]int{{4, 8}, {16, 2}}},
		{36, [][2]int{{9, 4}, {3, 12}, {18, 2}}},
		{40, [][2]int{{5, 8}, {10, 4}, {2, 20}}},
		{42, [][2]int{{6, 7}, {14, 3}, {2, 21}}},
		{45, [][2]int{{5, 9}, {15, 3}}},
		{48, [][2]int{{4, 12}, {3, 16}, {2, 24}}},
		{54, [][2]int{{6, 9}, {18, 3}}},
		{56, [][2]int{{7, 8}, {14, 4}}},
		{60, [][2]int{{12, 5}, {6, 10}, {4, 15}, {3, 20}}},
		{64, [][2]int{{4, 16}, {2, 32}}},
		{72, [][2]int{{8, 9}, {12, 6}, {4, 18}, {3, 24}}},
		{80, [][2]int{{8, 10}, {16, 5}, {4, 20}}},
		{84, [][2]int{{7, 12}, {6, 14}, {4, 21}}},
		{90, [][2]int{{9, 10}, {6, 15}, {5, 18}}},
		{96, [][2]int{{8, 12}, {6, 16}, {4, 24}}},
	}
	grp := groups[rand.Intn(len(groups))]
	idx := rand.Intn(len(grp.pairs))
	altIdx := (idx + 1 + rand.Intn(len(grp.pairs)-1)) % len(grp.pairs)
	a, b := grp.pairs[idx][0], grp.pairs[idx][1]
	c, d := grp.pairs[altIdx][0], grp.pairs[altIdx][1]
	if rand.Intn(2) == 0 {
		c, d = d, c
	}
	prod := grp.prod

	var correct string
	var distractors [3]string
	switch rand.Intn(3) {
	case 0:
		correct = fmt.Sprintf("%d ÷ %d = %d", prod, a, b)
		distractors = [3]string{
			fmt.Sprintf("%d ÷ %d = %d", prod, c, d),
			fmt.Sprintf("%d x %d = %d", a, prod, b),
			fmt.Sprintf("%d x %d = %d", c, d, prod),
		}
	case 1:
		correct = fmt.Sprintf("%d ÷ %d = %d", prod, b, a)
		distractors = [3]string{
			fmt.Sprintf("%d ÷ %d = %d", prod, d, c),
			fmt.Sprintf("%d x %d = %d", b, prod, a),
			fmt.Sprintf("%d x %d = %d", d, c, prod),
		}
	default:
		correct = fmt.Sprintf("%d x %d = %d", b, a, prod)
		distractors = [3]string{
			fmt.Sprintf("%d x %d = %d", c, d, prod),
			fmt.Sprintf("%d ÷ %d = %d", prod, a, d),
			fmt.Sprintf("%d ÷ %d = %d", prod, c, b),
		}
	}
	return makeG4ArithChoice(kp, g4ArithChoice{
		stem:        fmt.Sprintf("The equation %d x %d = %d belongs to a fact family. Which other equation belongs to the EXACT same fact family?", a, b, prod),
		correct:     correct,
		distractors: distractors,
		explanation: fmt.Sprintf("The four equations in this fact family use only %d, %d and %d with multiplication and division: %d x %d = %d, %d x %d = %d, %d ÷ %d = %d and %d ÷ %d = %d. Equations using %d and %d belong to a different fact family.",
			a, b, prod, a, b, prod, b, a, prod, prod, a, b, prod, b, a, c, d),
	})
}
