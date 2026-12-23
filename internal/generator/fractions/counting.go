package fractions

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type fracVerdict struct {
	label string
	yes   bool
	note  string
}

const fracDraw = 8

func countFracVerdicts(lead string, pool []fracVerdict) generator.Problem {
	var yes, no []fracVerdict
	for _, v := range pool {
		if v.yes {
			yes = append(yes, v)
		} else {
			no = append(no, v)
		}
	}
	var count int
	var chosen []fracVerdict
	var question string
	for attempt := 0; attempt < 40; attempt++ {
		count = rand.Intn(fracDraw + 1)
		if count > len(yes) {
			count = len(yes)
		}
		if fracDraw-count > len(no) {
			count = fracDraw - len(no)
		}
		rand.Shuffle(len(yes), func(i, j int) { yes[i], yes[j] = yes[j], yes[i] })
		rand.Shuffle(len(no), func(i, j int) { no[i], no[j] = no[j], no[i] })
		chosen = append(append([]fracVerdict{}, yes[:count]...), no[:fracDraw-count]...)
		rand.Shuffle(len(chosen), func(i, j int) { chosen[i], chosen[j] = chosen[j], chosen[i] })
		parts := make([]string, len(chosen))
		for i, v := range chosen {
			parts[i] = fmt.Sprintf("(%c) %s", 'a'+i, v.label)
		}
		question = fmt.Sprintf("%s\n%s\n(enter a number)", lead, strings.Join(parts, "\n"))
		if !strings.Contains(question, fmt.Sprint(count)) {
			break
		}
	}
	notes := make([]string, len(chosen))
	for i, v := range chosen {
		verdict := "false"
		if v.yes {
			verdict = "true"
		}
		notes[i] = fmt.Sprintf("%s: %s. %s", v.label, verdict, v.note)
	}
	return generator.Problem{
		Question:    question,
		Answer:      fmt.Sprint(count),
		Explanation: fmt.Sprintf("Exactly %d of the %d comparisons are correct.\n%s", count, fracDraw, strings.Join(notes, "\n")),
		Facts:       map[string]string{"count": fmt.Sprint(count)},
	}
}

func benchmarkProblem(g4 bool) generator.Problem {
	if g4 {
		// Grade 4 (4.NF.2): Focused single-fraction benchmark judgment against 1/2
		// using CCSS Grade 4 denominators {3, 4, 5, 6, 8, 10, 12} (excluding worked
		// examples 3/8, 4/8 and 5/8).
		type g4BenchFrac struct {
			num, den int
		}
		isWorkedBench := func(n, d int) bool {
			return (d == 8 && (n == 3 || n == 4 || n == 5)) || (d == 5 && n == 3)
		}
		var lessPool, equalPool, greaterPool []g4BenchFrac
		for _, d := range []int{3, 4, 5, 6, 8, 10, 12} {
			for n := 1; n < d; n++ {
				if isWorkedBench(n, d) {
					continue
				}
				switch {
				case 2*n < d:
					lessPool = append(lessPool, g4BenchFrac{n, d})
				case 2*n == d:
					equalPool = append(equalPool, g4BenchFrac{n, d})
				default:
					greaterPool = append(greaterPool, g4BenchFrac{n, d})
				}
			}
		}
		const (
			optLess    = "Less than 1/2 (<)"
			optEqual   = "Equal to 1/2 (=)"
			optGreater = "Greater than 1/2 (>)"
		)
		var f g4BenchFrac
		var correct, d1, d2, expl string
		switch rand.Intn(3) {
		case 0:
			f = lessPool[rand.Intn(len(lessPool))]
			correct, d1, d2 = optLess, optEqual, optGreater
			if f.den%2 == 0 {
				expl = fmt.Sprintf("Half of %d is %d, and %d is less than %d (check: 2 x %d = %d < %d), so %d/%d is less than 1/2.",
					f.den, f.den/2, f.num, f.den/2, f.num, 2*f.num, f.den, f.num, f.den)
			} else {
				expl = fmt.Sprintf("Double the numerator of %d/%d: 2 x %d = %d, which is less than %d, so %d/%d is less than 1/2.",
					f.num, f.den, f.num, 2*f.num, f.den, f.num, f.den)
			}
		case 1:
			f = equalPool[rand.Intn(len(equalPool))]
			correct, d1, d2 = optEqual, optLess, optGreater
			expl = fmt.Sprintf("Half of %d is %d (and 2 x %d = %d), so %d/%d is equal to 1/2 (an exact half).",
				f.den, f.den/2, f.num, 2*f.num, f.num, f.den)
		default:
			f = greaterPool[rand.Intn(len(greaterPool))]
			correct, d1, d2 = optGreater, optLess, optEqual
			if f.den%2 == 0 {
				expl = fmt.Sprintf("Half of %d is %d, and %d is greater than %d (check: 2 x %d = %d > %d), so %d/%d is greater than 1/2.",
					f.den, f.den/2, f.num, f.den/2, f.num, 2*f.num, f.den, f.num, f.den)
			} else {
				expl = fmt.Sprintf("Double the numerator of %d/%d: 2 x %d = %d, which is greater than %d, so %d/%d is greater than 1/2.",
					f.num, f.den, f.num, 2*f.num, f.den, f.num, f.den)
			}
		}
		stems := []string{
			fmt.Sprintf("Compare \\(\\frac{%d}{%d}\\) to \\(\\frac{1}{2}\\).", f.num, f.den),
			fmt.Sprintf("Is \\(\\frac{%d}{%d}\\) less than \\(\\frac{1}{2}\\), equal to \\(\\frac{1}{2}\\) or greater than \\(\\frac{1}{2}\\)?", f.num, f.den),
			fmt.Sprintf("On a 0-to-1 number line, how does \\(\\frac{%d}{%d}\\) compare to \\(\\frac{1}{2}\\)?", f.num, f.den),
		}
		p := generator.MultipleChoice(stems[rand.Intn(len(stems))], correct, d1, d2)
		p.Explanation = expl
		p.Facts = map[string]string{
			"num": strconv.Itoa(f.num),
			"den": strconv.Itoa(f.den),
		}
		p.KPOrdinal = 1
		return p
	}
	lead := "How many of these fractions are less than 1/2?"
	less := true
	if rand.Intn(2) == 1 {
		lead = "How many of these fractions are greater than 1/2?"
		less = false
	}
	low := []fracVerdict{
		{label: "1/3", note: "1/3 is about 0.33, below 0.5."},
		{label: "2/5", note: "2/5 is 0.4, below 0.5."},
		{label: "3/7", note: "3/7 is about 0.43, below 0.5."},
		{label: "4/9", note: "4/9 is about 0.44, below 0.5."},
		{label: "5/11", note: "5/11 is about 0.45, below 0.5."},
		{label: "3/8", note: "3/8 is 0.375, below 0.5."},
		{label: "2/7", note: "2/7 is about 0.29, below 0.5."},
		{label: "4/10", note: "4/10 is 0.4, below 0.5."},
	}
	high := []fracVerdict{
		{label: "2/3", note: "2/3 is about 0.67, above 0.5."},
		{label: "3/5", note: "3/5 is 0.6, above 0.5."},
		{label: "4/7", note: "4/7 is about 0.57, above 0.5."},
		{label: "5/9", note: "5/9 is about 0.56, above 0.5."},
		{label: "6/11", note: "6/11 is about 0.55, above 0.5."},
		{label: "5/8", note: "5/8 is 0.625, above 0.5."},
		{label: "5/7", note: "5/7 is about 0.71, above 0.5."},
		{label: "6/10", note: "6/10 is 0.6, above 0.5."},
	}
	pool := make([]fracVerdict, 0, 16)
	if less {
		for _, v := range low {
			v.yes = true
			pool = append(pool, v)
		}
		for _, v := range high {
			v.yes = false
			pool = append(pool, v)
		}
	} else {
		for _, v := range high {
			v.yes = true
			pool = append(pool, v)
		}
		for _, v := range low {
			v.yes = false
			pool = append(pool, v)
		}
	}
	return countFracVerdicts(lead, pool)
}

func compareWordProblem() generator.Problem {
	// Eight statements are true because Alice ate more, and eight are false
	// because Bob did. The helper draws the answer before choosing, so all nine
	// counts appear.
	truePairs := [][4]int{
		{3, 4, 1, 2},
		{2, 3, 1, 3},
		{5, 8, 1, 2},
		{3, 5, 1, 4},
		{7, 10, 2, 5},
		{4, 5, 1, 3},
		{5, 6, 2, 3},
		{7, 8, 3, 4},
	}
	falsePairs := [][4]int{
		{1, 3, 2, 3},
		{1, 2, 3, 4},
		{2, 5, 3, 5},
		{1, 4, 5, 8},
		{2, 7, 3, 7},
		{3, 10, 4, 10},
		{1, 5, 3, 8},
		{2, 9, 5, 9},
	}
	pool := make([]fracVerdict, 0, 16)
	for _, p := range truePairs {
		pool = append(pool, fracVerdict{
			label: fmt.Sprintf("Alice %d/%d, Bob %d/%d", p[0], p[1], p[2], p[3]),
			yes:   true,
			note:  fmt.Sprintf("%d/%d is greater than %d/%d.", p[0], p[1], p[2], p[3]),
		})
	}
	for _, p := range falsePairs {
		pool = append(pool, fracVerdict{
			label: fmt.Sprintf("Alice %d/%d, Bob %d/%d", p[0], p[1], p[2], p[3]),
			yes:   false,
			note:  fmt.Sprintf("%d/%d is less than %d/%d, so Bob ate more.", p[0], p[1], p[2], p[3]),
		})
	}
	return countFracVerdicts("How many of these statements say Alice ate more than Bob?", pool)
}
