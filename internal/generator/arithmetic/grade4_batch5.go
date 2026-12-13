package arithmetic

import (
	"fmt"
	"math/rand"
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
		kind := rand.Intn(3) // 0: odd+odd, 1: even+even, 2: even+odd
		a := 12 + rand.Intn(76)
		b := 12 + rand.Intn(76)
		switch kind {
		case 0:
			if a%2 == 0 {
				a++
			}
			if b%2 == 0 {
				b++
			}
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
				correct: "Even, because the two leftover single ones pair up into a new pair",
				distractors: [3]string{
					"Even, because every sum of two two-digit numbers is always even",
					"Odd, because adding two odd numbers always stays odd",
					"Odd, because both ones digits are odd",
				},
				explanation: fmt.Sprintf("Both %d and %d are odd (1 left over each). Those two leftovers form a new pair, so %d + %d = %d is even.", a, b, a, b, a+b),
			})
		case 1:
			if a%2 != 0 {
				a++
			}
			if b%2 != 0 {
				b++
			}
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
				correct: "Even, because both numbers already split into complete pairs with 0 left over",
				distractors: [3]string{
					"Even, because every sum of two two-digit numbers is always even",
					"Odd, because two even numbers combine into an odd number",
					"Odd, because adding two even numbers creates one leftover single",
				},
				explanation: fmt.Sprintf("Both %d and %d are even (0 left over), so putting their pairs together leaves 0 left over: %d + %d = %d is even.", a, b, a, b, a+b),
			})
		default:
			if a%2 != 0 {
				a++
			}
			if b%2 == 0 {
				b++
			}
			if rand.Intn(2) == 0 {
				a, b = b, a
			}
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without adding all the digits, is the sum %d + %d even or odd?", a, b),
				correct: "Odd, because one number has 1 leftover one with no partner from the even number",
				distractors: [3]string{
					"Odd, because every sum of two two-digit numbers is odd",
					"Even, because an even number always turns any sum even",
					"Even, because pairing the two addends always leaves 0 left over",
				},
				explanation: fmt.Sprintf("One addend is even (0 left over) and the other is odd (1 left over), so 1 remains unpaired: %d + %d = %d is odd.", a, b, a+b),
			})
		}
	default:
		kind := rand.Intn(3) // 0: odd*odd, 1: even*odd, 2: even*even
		var a, b int
		for {
			a = 3 + rand.Intn(17)
			b = 3 + rand.Intn(17)
			switch kind {
			case 0:
				if a%2 == 0 {
					a++
				}
				if b%2 == 0 {
					b++
				}
			case 1:
				if a%2 != 0 {
					a++
				}
				if b%2 == 0 {
					b++
				}
				if rand.Intn(2) == 0 {
					a, b = b, a
				}
			default:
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
		switch kind {
		case 0:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
				correct: "Odd, because an odd number of odd groups leaves one leftover unpaired",
				distractors: [3]string{
					"Odd, because every product of two numbers is odd",
					"Even, because two odd numbers pair up when multiplied just like in addition",
					"Even, because multiplying always produces an even number",
				},
				explanation: fmt.Sprintf("Both %d and %d are odd. An odd number of odd groups cannot split into pairs, so %d x %d = %d is odd.", a, b, a, b, a*b),
			})
		case 1:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
				correct: "Even, because an even factor lets you pair objects inside each group or pair whole groups two at a time",
				distractors: [3]string{
					"Even, because multiplying any two whole numbers always gives an even product",
					"Odd, because one factor is odd so the product must stay odd",
					"Odd, because multiplying by an odd number always leaves 1 left over",
				},
				explanation: fmt.Sprintf("Whenever at least one factor is even, you can pair objects inside each group or pair whole groups two at a time with 0 left over, so %d x %d = %d is even.", a, b, a*b),
			})
		default:
			return makeG4ArithChoice(kp, g4ArithChoice{
				stem:    fmt.Sprintf("Without multiplying out the full product, is %d x %d even or odd?", a, b),
				correct: "Even, because both factors split cleanly into pairs",
				distractors: [3]string{
					"Even, because every product of two whole numbers is always even",
					"Odd, because multiplying two even numbers switches them to odd",
					"Odd, because both factors are greater than 2",
				},
				explanation: fmt.Sprintf("Both %d and %d are even, so their product %d x %d = %d splits evenly by 2 and is even.", a, b, a, b, a*b),
			})
		}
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
		// Curated Grade 4 numbers excluding worked 24 and 18 (and 20, 36, 42, 45 reserved for KP 2).
		pool := []int{12, 14, 15, 16, 21, 22, 25, 26, 27, 28, 30, 32, 33, 35, 40, 48}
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
			correct:     "No, because 8 x 5 = 40 and 8 x 6 = 48, leaving a remainder of 4",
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
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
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

	items := []g4ArithChoice{
		{
			stem:        "Since 7 x 4 = 28, which statement correctly describes 28 and 7?",
			correct:     "28 is a multiple of 7, and 7 is a factor of 28",
			distractors: [3]string{"7 is a multiple of 28, and 28 is a factor of 7", "Both 7 and 28 are factors of 7", "28 is a factor of 7 because 28 is larger"},
			explanation: "Factors divide evenly into a number (7 divides 28), while multiples come from skip-counting by a number (28 = 7 x 4 is a multiple of 7).",
		},
		{
			stem:        "Which number is a multiple of 8?",
			correct:     "56",
			distractors: [3]string{"4", "2", "52"},
			explanation: "Skip-counting by 8 reaches 8 x 7 = 56. 2 and 4 are factors of 8 (smaller than 8), and 52 is not divisible by 8.",
		},
		{
			stem:        "Which number is a factor of 30 rather than a multiple of 30?",
			correct:     "6",
			distractors: [3]string{"60", "90", "120"},
			explanation: "6 fits evenly inside 30 (6 x 5 = 30), making 6 a factor of 30. 60, 90 and 120 are multiples of 30.",
		},
		{
			stem:        "Is 9 a multiple of 9?",
			correct:     "Yes, because 9 x 1 = 9 is the very first positive multiple of 9",
			distractors: [3]string{"Yes, because every odd number is a multiple of 9", "No, because a multiple must always be strictly larger than 9", "No, because 9 is only a factor of 9 and never a multiple"},
			explanation: "Every nonzero whole number is both a factor and the first positive multiple of itself (9 x 1 = 9). Zero is also a multiple because 9 x 0 = 0.",
		},
		{
			stem:        "Which list contains ONLY multiples of 9?",
			correct:     "18, 27, 45, 63",
			distractors: [3]string{"1, 3, 9", "9, 18, 29, 36", "3, 9, 18, 27"},
			explanation: "18 = 9 x 2, 27 = 9 x 3, 45 = 9 x 5 and 63 = 9 x 7. Notice 1 and 3 are factors of 9, not multiples of 9.",
		},
		{
			stem:        "Why does 6 have only a few factors yet endless positive multiples?",
			correct:     "Factors of 6 must stay at or below 6, while positive multiples of 6 keep skip-counting upward forever",
			distractors: [3]string{"Because 6 is an even number", "Factors can be larger than 6 while positive multiples stop at 60", "Every number actually has the same count of factors and positive multiples"},
			explanation: "Factors divide evenly into 6 (only 1, 2, 3 and 6), whereas positive multiples (6, 12, 18, 24...) continue without end (and 0 = 6 x 0 is also a multiple).",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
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

	items := []g4ArithChoice{
		{
			stem:        "Which list contains ONLY prime numbers?",
			correct:     "2, 11, 19",
			distractors: [3]string{"1, 3, 5", "2, 9, 17", "5, 11, 21"},
			explanation: "2, 11 and 19 each have exactly two distinct factors. In the other lists, 1 is neither prime nor composite, 9 = 3 x 3 and 21 = 3 x 7.",
		},
		{
			stem:        "A surveyor writes four sets of whole numbers. Which set contains ONLY prime numbers?",
			correct:     "7, 23, 31",
			distractors: [3]string{"1, 7, 11", "7, 21, 31", "17, 27, 37"},
			explanation: "7, 23 and 31 each have only 1 and themselves as factors. 1 has only one factor, 21 = 3 x 7 and 27 = 3 x 9.",
		},
		{
			stem:        "Which set contains ZERO prime numbers?",
			correct:     "1, 9, 25",
			distractors: [3]string{"2, 9, 25", "1, 19, 25", "4, 11, 25"},
			explanation: "1 is neither prime nor composite, 9 = 3 x 3 and 25 = 5 x 5, so 1, 9, 25 has zero primes. In the other sets, 2, 19 and 11 are prime.",
		},
		{
			stem:        "Which number in this list is prime: 1, 27, 33 or 37?",
			correct:     "37",
			distractors: [3]string{"1", "27", "33"},
			explanation: "37 has only 1 and 37 as factors. 1 has only one factor (neither prime nor composite), 27 = 3 x 9 and 33 = 3 x 11.",
		},
		{
			stem:        "Why is 27 NOT a prime number even though it is odd?",
			correct:     "Because 27 = 3 x 9, giving it more than two factors (1, 3, 9 and 27)",
			distractors: [3]string{"Because 27 is larger than 20", "Because 27 ends in 7", "Actually 27 IS prime because all odd numbers are prime"},
			explanation: "Being odd does not guarantee a number is prime. Because 27 = 3 x 9, it has four factors and is composite.",
		},
		{
			stem:        "Why is 51 NOT a prime number?",
			correct:     "Because 51 splits into 30 + 21 = 3 x 17, giving it four factors",
			distractors: [3]string{"Because 51 ends in 1", "Because no number above 50 is prime", "Actually 51 IS prime because 2 and 5 do not divide it"},
			explanation: "Break 51 into friendly multiples of 3: 30 + 21 = 3 x 10 + 3 x 7 = 3 x 17. Having factors 1, 3, 17 and 51 makes 51 composite.",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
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

	items := []g4ArithChoice{
		{
			stem:        "35 is not divisible by 2 or 3. Is 35 prime or composite?",
			correct:     "Composite, because 35 = 5 x 7",
			distractors: [3]string{"Composite, because every number larger than 30 is composite", "Prime, because neither 2 nor 3 divides it", "Prime, because it is an odd number"},
			explanation: "Always keep checking past 2 and 3. Because 35 = 5 x 7, it has four factors (1, 5, 7 and 35), so it is composite.",
		},
		{
			stem:        "77 is not divisible by 2, 3 or 5. Is 77 prime or composite?",
			correct:     "Composite, because 77 = 7 x 11",
			distractors: [3]string{"Composite, because both digits are equal", "Prime, because 2, 3 and 5 all fail", "Prime, because 7 is a prime digit"},
			explanation: "Checking only 2, 3 and 5 is not enough for numbers past 48. Testing 7 reveals 77 = 7 x 11, so 77 is composite.",
		},
		{
			stem:        "57 is odd and does not end in 5. Is 57 prime or composite?",
			correct:     "Composite, because 57 = 30 + 27 = 3 x 19",
			distractors: [3]string{"Composite, because every number ending in 7 is composite", "Prime, because it is odd and does not end in 5", "Prime, because 7 does not divide 57"},
			explanation: "Split 57 into friendly multiples of 3: 30 + 27 = 3 x 10 + 3 x 9 = 3 x 19, proving 57 has four factors and is composite.",
		},
		{
			stem:        "37 is not divisible by 2, 3 or 5, and 7 x 7 = 49 is larger than 37. What does that prove?",
			correct:     "37 is prime, with only the factors 1 and 37",
			distractors: [3]string{"37 is prime only because it ends in 7", "37 is composite because 7 x 7 is larger", "37 is composite until tested against 11 and 13"},
			explanation: "If 37 had any factor pair other than 1 x 37, the smaller factor would be 6 or less. Since 2, 3 and 5 all fail, 37 is prime.",
		},
		{
			stem:        "Which list contains ONLY composite numbers?",
			correct:     "25, 33, 51",
			distractors: [3]string{"1, 25, 33", "25, 31, 51", "2, 25, 33"},
			explanation: "25 = 5 x 5, 33 = 3 x 11 and 51 = 3 x 17 are all composite. 1 is neither prime nor composite, 31 is prime and 2 is prime.",
		},
		{
			stem:        "Which number in this list is composite: 1, 2, 31 or 63?",
			correct:     "63",
			distractors: [3]string{"1", "2", "31"},
			explanation: "63 = 7 x 9 has more than two factors, so 63 is composite. 1 is neither prime nor composite, and 2 and 31 are prime.",
		},
	}
	return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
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
		if (a == 24 && b == 16) || (a == 16 && b == 24) || (a == 38 && b == 26) || (a == 26 && b == 38) {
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
		mode = 1 + rand.Intn(3)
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
		if (a == 38 && b == 26) || (a == 26 && b == 38) || (a == 24 && b == 16) || (a == 16 && b == 24) || (a == 38 && b == 23) || (a == 23 && b == 38) {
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
// 12 x 25): KP 1 chooses the equivalent rewrite MC, KP 2 fills the missing
// transformed factor blank, KP 3 computes mental products and KP 0 mixes all.
func grade4DoublingHalvingProblem(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	if mode == 1 {
		// Disjoint Set A: 16x25, 14x5, 18x15, 24x25, 28x5, 16x35.
		items := []g4ArithChoice{
			{
				stem:        "Which expression has the exact same product as 16 x 25 by halving one factor and doubling the other?",
				correct:     "8 x 50",
				distractors: [3]string{"32 x 50", "8 x 12", "14 x 27"},
				explanation: "Halving 16 gives 8 and doubling 25 gives 50, keeping the product identical: 16 x 25 = 8 x 50 = 400. Doubling both (32 x 50) makes it four times as large.",
			},
			{
				stem:        "Which expression has the exact same product as 14 x 5 by halving one factor and doubling the other?",
				correct:     "7 x 10",
				distractors: [3]string{"28 x 10", "7 x 2", "12 x 7"},
				explanation: "Halve 14 to 7 and double 5 to 10: 14 x 5 = 7 x 10 = 70.",
			},
			{
				stem:        "Which expression has the exact same product as 18 x 15 by halving one factor and doubling the other?",
				correct:     "9 x 30",
				distractors: [3]string{"36 x 30", "9 x 7", "16 x 17"},
				explanation: "Halve 18 to 9 and double 15 to 30: 18 x 15 = 9 x 30 = 270.",
			},
			{
				stem:        "Which expression has the exact same product as 24 x 25 by halving one factor and doubling the other?",
				correct:     "12 x 50",
				distractors: [3]string{"48 x 50", "12 x 12", "22 x 27"},
				explanation: "Halving 24 gives 12 and doubling 25 gives 50: 24 x 25 = 12 x 50 = 600.",
			},
			{
				stem:        "Which expression has the exact same product as 28 x 5 by halving one factor and doubling the other?",
				correct:     "14 x 10",
				distractors: [3]string{"56 x 10", "14 x 2", "26 x 7"},
				explanation: "Halve 28 to 14 and double 5 to 10: 28 x 5 = 14 x 10 = 140.",
			},
			{
				stem:        "Which expression has the exact same product as 16 x 35 by halving one factor and doubling the other?",
				correct:     "8 x 70",
				distractors: [3]string{"32 x 70", "8 x 17", "14 x 37"},
				explanation: "Halve 16 to 8 and double 35 to 70: 16 x 35 = 8 x 70 = 560.",
			},
		}
		return makeG4ArithChoice(kp, items[rand.Intn(len(items))])
	}
	if mode == 2 {
		// Disjoint Set B (zero overlap with Set A, Set C or worked 12x25).
		// Each pair has a fixed factor order and blank side so stem dedup prevents
		// retrying the exact same pair with the blank flipped or factors swapped.
		type dhBlankSpec struct {
			evenF, fiveF int
			flipOrder    bool
			askHalved    bool
		}
		pairsB := []dhBlankSpec{
			{16, 5, false, true},
			{18, 5, true, false},
			{24, 5, false, false},
			{14, 15, true, true},
			{24, 15, false, true},
			{28, 25, true, false},
			{32, 25, false, true},
			{12, 35, true, false},
		}
		spec := pairsB[rand.Intn(len(pairsB))]
		evenF, fiveF := spec.evenF, spec.fiveF
		left, right := evenF, fiveF
		if spec.flipOrder {
			left, right = fiveF, evenF
		}
		h1, d1 := evenF/2, fiveF*2
		prod := evenF * fiveF
		var q string
		var ans int
		if spec.askHalved {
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

	// Disjoint Set C (zero overlap with Set A, Set B or worked 12x25).
	// Fixed factor order per pair guarantees stem dedup blocks swapped-factor retries.
	type dhComputeSpec struct {
		evenF, fiveF int
		flipOrder    bool
	}
	pairsC := []dhComputeSpec{
		{22, 5, false}, {26, 5, true}, {36, 5, false},
		{16, 15, true}, {22, 15, false},
		{36, 25, true},
		{14, 35, false}, {18, 35, true},
	}
	spec := pairsC[rand.Intn(len(pairsC))]
	evenF, fiveF := spec.evenF, spec.fiveF
	left, right := evenF, fiveF
	if spec.flipOrder {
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

	// Curated products with >= 2 distinct non-equal factor pairs (excluding worked 48 = 6x8).
	// Fixed canonical order per pair mixes smaller-first and larger-first while
	// ensuring stem dedup never retries the same fact family with reversed factors.
	type ffGroup struct {
		prod  int
		pairs [][2]int
	}
	groups := []ffGroup{
		{12, [][2]int{{3, 4}, {6, 2}}},
		{18, [][2]int{{6, 3}, {2, 9}}},
		{20, [][2]int{{4, 5}, {10, 2}}},
		{24, [][2]int{{3, 8}, {6, 4}, {2, 12}}},
		{30, [][2]int{{5, 6}, {10, 3}}},
		{36, [][2]int{{9, 4}, {3, 12}}},
		{40, [][2]int{{5, 8}, {10, 4}}},
		{60, [][2]int{{12, 5}, {6, 10}}},
		{72, [][2]int{{8, 9}, {12, 6}}},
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
			fmt.Sprintf("%d x %d = %d", c, d, prod),
			fmt.Sprintf("%d ÷ %d = %d", a, prod, b),
		}
	case 1:
		correct = fmt.Sprintf("%d ÷ %d = %d", prod, b, a)
		distractors = [3]string{
			fmt.Sprintf("%d ÷ %d = %d", prod, c, d),
			fmt.Sprintf("%d x %d = %d", c, d, prod),
			fmt.Sprintf("%d ÷ %d = %d", b, prod, a),
		}
	default:
		correct = fmt.Sprintf("%d x %d = %d", b, a, prod)
		distractors = [3]string{
			fmt.Sprintf("%d ÷ %d = %d", prod, c, d),
			fmt.Sprintf("%d ÷ %d = %d", prod, d, c),
			fmt.Sprintf("%d x %d = %d", c, d, prod),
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
