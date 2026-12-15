package prealgebra

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func g4Ordinal(n int) string {
	if n%100 >= 11 && n%100 <= 13 {
		return fmt.Sprintf("%dth", n)
	}
	switch n % 10 {
	case 1:
		return fmt.Sprintf("%dst", n)
	case 2:
		return fmt.Sprintf("%dnd", n)
	case 3:
		return fmt.Sprintf("%drd", n)
	default:
		return fmt.Sprintf("%dth", n)
	}
}

// grade4PatternRule serves Grade 4 (4.OA.5) number patterns, growing shape/tile
// patterns and unexplicit pattern feature analysis (even/odd behavior and
// far-term ones-digit prediction) behind ctx.Grade4.
func grade4PatternRule(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 3 {
		mode = 1 + rand.Intn(3)
	}
	switch mode {
	case 1:
		// KP 1: Follow a stated number rule to find the nth term (n >= 4).
		roll := rand.Intn(3)
		switch roll {
		case 0:
			// Add d
			var s, d, n int
			for {
				s = 2 + rand.Intn(23)
				d = 3 + rand.Intn(10)
				n = 5 + rand.Intn(3) // 5, 6, 7
				if !(s == 4 && d == 6) && !(s == 5 && d == 4) {
					break
				}
			}
			t2, t3 := s+d, s+2*d
			ans := s + (n-1)*d
			q := fmt.Sprintf("A number pattern starts at %d and follows the rule 'add %d'. The first three numbers are %d, %d, %d. What is the %s number in the pattern? (enter a number)",
				s, d, s, t2, t3, g4Ordinal(n))
			expl := fmt.Sprintf("Keep adding %d one step at a time: 1st is %d, 2nd is %d and 3rd is %d. After %d jumps of +%d from %d, the %s number is %d.",
				d, s, t2, t3, n-1, d, s, g4Ordinal(n), ans)
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "num_add", "start": strconv.Itoa(s), "step": strconv.Itoa(d), "n": strconv.Itoa(n),
			})
		case 1:
			// Subtract d (stays >= 4 and crosses tens cleanly)
			var s, d, n, ans int
			for {
				d = 3 + rand.Intn(9)
				n = 5 + rand.Intn(2) // 5, 6
				ans = 4 + rand.Intn(22)
				s = ans + (n-1)*d
				if s <= 98 && !(s == 65 && d == 7) {
					break
				}
			}
			t2, t3 := s-d, s-2*d
			q := fmt.Sprintf("A number pattern starts at %d and follows the rule 'subtract %d'. The first three numbers are %d, %d, %d. What is the %s number in the pattern? (enter a number)",
				s, d, s, t2, t3, g4Ordinal(n))
			expl := fmt.Sprintf("Subtract %d at each step: 1st is %d, 2nd is %d and 3rd is %d. After %d jumps of -%d from %d, the %s number is %d.",
				d, s, t2, t3, n-1, d, s, g4Ordinal(n), ans)
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "num_sub", "start": strconv.Itoa(s), "step": strconv.Itoa(d), "n": strconv.Itoa(n),
			})
		default:
			// Multiply by 2 (max 96) or multiply by 3 (max 81, stays strictly inside arith.mult.double).
			var s, m, n int
			for {
				if rand.Intn(5) < 3 {
					m = 2
					s = 1 + rand.Intn(6)
					n = 4 + rand.Intn(2) // 4 or 5
				} else {
					m = 3
					s = 1 + rand.Intn(3)
					n = 4
				}
				if !(s == 2 && m == 3) && !(s == 3 && m == 2) {
					break
				}
			}
			t2, t3 := s*m, s*m*m
			ans := t3 * m
			if n == 5 {
				ans *= m
			}
			q := fmt.Sprintf("A number pattern starts at %d and follows the rule 'multiply by %d'. The first three numbers are %d, %d, %d. What is the %s number in the pattern? (enter a number)",
				s, m, s, t2, t3, g4Ordinal(n))
			expl := fmt.Sprintf("Multiply by %d each step: 1st is %d, 2nd is %d, 3rd is %d, 4th is %d", m, s, t2, t3, t3*m)
			if n == 5 {
				expl += fmt.Sprintf(", 5th is %d.", ans)
			} else {
				expl += "."
			}
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "num_mul", "start": strconv.Itoa(s), "step": strconv.Itoa(m), "n": strconv.Itoa(n),
			})
		}

	case 2:
		// KP 2: Growing shape & tile patterns with explicit geometric rule in words.
		roll := rand.Intn(3)
		switch roll {
		case 0:
			// Tile border: Figure 1 starts with t1 squares, adds d squares each figure -> t1 + d*(n-1).
			var t1, d, n int
			for {
				t1 = 3 + rand.Intn(7)
				d = 2 + rand.Intn(5)
				n = 5 + rand.Intn(3) // 5, 6, 7
				if !(t1 == 3 && d == 2) {
					break
				}
			}
			t2, t3 := t1+d, t1+2*d
			ans := t1 + (n-1)*d
			q := fmt.Sprintf("A tile border starts with %d squares in Figure 1 and adds %d squares in each new figure: Figure 1 has %d squares, Figure 2 has %d squares and Figure 3 has %d squares. How many squares are in Figure %d? (enter a number)",
				t1, d, t1, t2, t3, n)
			expl := fmt.Sprintf("Start at %d squares and add %d for each step after Figure 1: %d + %d x %d = %d squares.",
				t1, d, t1, n-1, d, ans)
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "shape_border", "t1": strconv.Itoa(t1), "step": strconv.Itoa(d), "n": strconv.Itoa(n),
			})
		case 1:
			// Base + repeating panels: b permanent corner stars + r stars per panel -> b + r*n.
			var b, r, n int
			for {
				b = 2 + rand.Intn(5)
				r = 2 + rand.Intn(5)
				n = 5 + rand.Intn(3) // 5, 6, 7
				if !(b == 2 && r == 4) && !(b == 1 && r == 3) {
					break
				}
			}
			f1, f2, f3 := b+r, b+2*r, b+3*r
			ans := b + r*n
			q := fmt.Sprintf("A lantern banner has %d permanent corner stars plus %d stars on each panel: Figure 1 (1 panel) has %d stars, Figure 2 (2 panels) has %d stars and Figure 3 (3 panels) has %d stars. How many stars are on Figure %d (%d panels)? (enter a number)",
				b, r, f1, f2, f3, n, n)
			expl := fmt.Sprintf("Count the %d permanent corner stars plus %d panels of %d stars: %d + %d x %d = %d stars.",
				b, n, r, b, n, r, ans)
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "shape_panels", "base": strconv.Itoa(b), "step": strconv.Itoa(r), "n": strconv.Itoa(n),
			})
		default:
			// 50% n-by-n square tiles, 50% n rows of k rectangle tiles.
			if rand.Intn(2) == 0 {
				n := 6 + rand.Intn(4) // 6, 7, 8, 9 (worked example is 5)
				ans := n * n
				q := fmt.Sprintf("Each tile figure is a square: Figure 1 is a 1-by-1 square (1 tile), Figure 2 is a 2-by-2 square (4 tiles) and Figure 3 is a 3-by-3 square (9 tiles). How many tiles are in Figure %d? (enter a number)", n)
				expl := fmt.Sprintf("Figure %d is a %d-by-%d square, so it holds %d x %d = %d tiles.", n, n, n, n, n, ans)
				return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
					"kind": "shape_square", "n": strconv.Itoa(n),
				})
			}
			var k, n int
			for {
				k = 3 + rand.Intn(7)
				n = 5 + rand.Intn(4) // 5, 6, 7, 8
				if !(k == 4 && n == 5) {
					break
				}
			}
			ans := n * k
			q := fmt.Sprintf("Each tile figure has %d tiles in every row: Figure 1 has 1 row (%d tiles), Figure 2 has 2 rows (%d tiles) and Figure 3 has 3 rows (%d tiles). How many tiles are in Figure %d? (enter a number)",
				k, k, 2*k, 3*k, n)
			expl := fmt.Sprintf("Figure %d has %d rows of %d tiles: %d x %d = %d tiles.", n, n, k, n, k, ans)
			return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
				"kind": "shape_rect", "k": strconv.Itoa(k), "n": strconv.Itoa(n),
			})
		}

	default:
		// KP 3 (4.OA.5 unexplicit feature analysis):
		// 50% 4-choice even/odd behavior across all 4 (start, step) combos at 25% each
		//     with IDENTICAL 4 shuffled options and NO pre-listed term giveaway.
		// 50% pure numeric far-term ones-digit prediction (add 5, 10, 15 or 20; 2-digit start; n in 15..48).
		if rand.Intn(2) == 0 {
			combo := rand.Intn(4) // 0=odd+even, 1=even+even, 2=odd+odd, 3=even+odd
			wantStartOdd := combo == 0 || combo == 2
			wantStepOdd := combo == 2 || combo == 3
			var s, d int
			for {
				s = 3 + rand.Intn(26)
				d = 2 + rand.Intn(12)
				if (s%2 == 1) != wantStartOdd || (d%2 == 1) != wantStepOdd {
					continue
				}
				if (s == 7 && d == 4) || (s == 3 && d == 5) || (s == 6 && d == 3) {
					continue
				}
				break
			}
			opts := [4]string{
				"Every number is odd",
				"Every number is even",
				"The numbers alternate odd, even, odd, even",
				"The numbers alternate even, odd, even, odd",
			}
			correct := opts[combo]
			var distractors []string
			for i, o := range opts {
				if i != combo {
					distractors = append(distractors, o)
				}
			}
			stem := fmt.Sprintf("A number pattern starts at %d and follows the rule 'add %d'. Which statement is true about the numbers in this pattern?", s, d)
			p := generator.MultipleChoice(stem, correct, distractors[0], distractors[1], distractors[2])
			t1, t2, t3, t4 := s, s+d, s+2*d, s+3*d
			switch combo {
			case 0:
				p.Explanation = fmt.Sprintf("The first four numbers are %d, %d, %d, %d. Adding an even number (%d) to an odd number always gives an odd number, so every number is odd.", t1, t2, t3, t4, d)
			case 1:
				p.Explanation = fmt.Sprintf("The first four numbers are %d, %d, %d, %d. Adding an even number (%d) to an even number always gives an even number, so every number is even.", t1, t2, t3, t4, d)
			case 2:
				p.Explanation = fmt.Sprintf("The first four numbers are %d, %d, %d, %d. Adding an odd number (%d) switches even and odd every step, starting with odd %d, so the numbers alternate odd, even, odd, even.", t1, t2, t3, t4, d, t1)
			default:
				p.Explanation = fmt.Sprintf("The first four numbers are %d, %d, %d, %d. Adding an odd number (%d) switches even and odd every step, starting with even %d, so the numbers alternate even, odd, even, odd.", t1, t2, t3, t4, d, t1)
			}
			p.KPOrdinal = mode
			p.Facts = map[string]string{
				"kind": "feature_even_odd", "start": strconv.Itoa(s), "step": strconv.Itoa(d), "answer": correct,
			}
			return p
		}
		rules := []int{5, 10, 15, 20}
		d := rules[rand.Intn(len(rules))]
		var s, n int
		for {
			s = 11 + rand.Intn(39) // 11..49
			n = 15 + rand.Intn(34) // 15..48
			if (s == 14 && d == 5 && n == 20) || (s == 18 && d == 10 && n == 30) {
				continue
			}
			break
		}
		ans := (s + (n-1)*d) % 10
		q := fmt.Sprintf("A number pattern starts at %d and follows the rule 'add %d'. What is the ones digit of the %s number in the pattern? (enter a number)",
			s, d, g4Ordinal(n))
		var expl string
		if d%10 == 0 {
			expl = fmt.Sprintf("Adding %d adds 0 to the ones place every time, so every number ends in %d. The %s number has ones digit %d.",
				d, s%10, g4Ordinal(n), ans)
		} else {
			d1 := s % 10
			d2 := (s + 5) % 10
			posWord := "even"
			if n%2 == 1 {
				posWord = "odd"
			}
			expl = fmt.Sprintf("First four numbers: %d, %d, %d, %d. Adding %d makes the ones digit switch back and forth between %d (odd positions) and %d (even positions). Position %d is %s, so its ones digit is %d.",
				s, s+d, s+2*d, s+3*d, d, d1, d2, n, posWord, ans)
		}
		return w11bP(mode, q, strconv.Itoa(ans), expl, map[string]string{
			"kind": "feature_ones_digit", "start": strconv.Itoa(s), "step": strconv.Itoa(d), "n": strconv.Itoa(n),
		})
	}
}
