package statistics

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
)

// formatGrade4Tick formats a non-negative fraction n/den using uniform
// denominator den (no mixed denominators within the same plot):
// whole numbers print as integers ("0", "1", "2"), proper fractions print as
// "n/den" ("3/8") and values > 1 print as "w r/den" ("1 3/8").
func formatGrade4Tick(n, den int) string {
	if n%den == 0 {
		return strconv.Itoa(n / den)
	}
	if n < den {
		return fmt.Sprintf("%d/%d", n, den)
	}
	return fmt.Sprintf("%d %d/%d", n/den, n%den, den)
}

// formatGrade4MixedAnswer preserves the plot's meaningful denominator in the
// displayed Grade 4 answer (matching like-denominator fraction conventions):
// whole -> integer, < 1 -> proper fraction with plot denominator, > 1 -> mixed
// number with plot denominator (the grader still accepts equivalent simplified
// or improper forms).
func formatGrade4MixedAnswer(n, den int) string {
	return formatGrade4Tick(n, den)
}

func formatGrade4Reduced(n, den int) string {
	if n%den == 0 {
		return strconv.Itoa(n / den)
	}
	g := mathutil.GCD(n, den)
	rn, rd := n/g, den/g
	if rn < rd {
		return fmt.Sprintf("%d/%d", rn, rd)
	}
	return fmt.Sprintf("%d %d/%d", rn/rd, rn%rd, rd)
}

func formatGrade4Unit(n, den int, plural string) string {
	if n <= den {
		if plural == "inches" {
			return "inch"
		}
		if plural == "feet" {
			return "foot"
		}
	}
	return plural
}

func formatGrade4Noun(n int, plural string) string {
	if n == 1 && strings.HasSuffix(plural, "s") {
		return strings.TrimSuffix(plural, "s")
	}
	return plural
}

func formatGrade4StepResult(n, den int, ans string) string {
	reduced := formatGrade4Reduced(n, den)
	if ans == reduced {
		return ans
	}
	return fmt.Sprintf("%s (also equivalent to %s)", ans, reduced)
}

type lpSample struct {
	subject   string
	noun      string
	unit      string
	den       int
	loNum     int // scale start in units of 1/den (always multiple of den)
	hiNum     int // scale end in units of 1/den (always loNum + 8, so <= 9 ticks!)
	ticks     []int
	counts    map[int]int
	totalMark int
}

// sampleGrade4LinePlot creates a uniform-denominator fractional line plot
// (either 0..2 by 1/4, 0..1 by 1/8 or 1..2 by 1/8 — always exactly 9 axis
// ticks) with at least one empty endpoint tick so min/max must come from
// plotted X-marks rather than the axis endpoints.
func sampleGrade4LinePlot(allowZeroToTwoFourth, requireOverOneSpan bool) lpSample {
	type theme struct{ subject, noun, unit string }
	themes := []theme{
		{"shell lengths", "shells", "inches"},
		{"ribbon strips", "strips", "feet"},
		{"sea-glass pieces", "pieces", "inches"},
		{"driftwood twigs", "twigs", "feet"},
	}
	th := themes[rand.Intn(len(themes))]

	var den, loNum, hiNum int
	if requireOverOneSpan {
		if rand.Intn(2) == 0 {
			den, loNum, hiNum = 4, 0, 8 // 0 to 2 by 1/4 (9 ticks)
		} else {
			den, loNum, hiNum = 8, 8, 16 // 1 to 2 by 1/8 (9 ticks)
		}
	} else {
		pick := rand.Intn(3)
		if !allowZeroToTwoFourth && pick == 0 {
			pick = 1 + rand.Intn(2)
		}
		switch pick {
		case 0:
			den, loNum, hiNum = 4, 0, 8 // 0 to 2 by 1/4
		case 1:
			den, loNum, hiNum = 8, 0, 8 // 0 to 1 by 1/8
		default:
			den, loNum, hiNum = 8, 8, 16 // 1 to 2 by 1/8
		}
	}

	// Choose 4 or 5 distinct interior ticks strictly > 0, leaving at least one
	// endpoint empty (never populate loNum when loNum == 0; always skip at least
	// one of loNum or hiNum).
	candidates := make([]int, 0, 7)
	for t := loNum + 1; t < hiNum; t++ {
		candidates = append(candidates, t)
	}
	// Optionally include hiNum half the time (while loNum stays empty!)
	if rand.Intn(2) == 0 {
		candidates = append(candidates, hiNum)
	}
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	numTicks := 4
	if len(candidates) >= 5 && rand.Intn(2) == 0 {
		numTicks = 5
	}
	chosen := append([]int(nil), candidates[:numTicks]...)
	sort.Ints(chosen)

	// When requireOverOneSpan on 0..2 by 1/4, ensure min < 1 and max > 1,
	// mixing genuine borrow across 1 whole (1 1/4 - 2/4 or 1 2/4 - 3/4) with direct subtraction.
	if requireOverOneSpan && den == 4 {
		if rand.Intn(2) == 0 {
			if rand.Intn(2) == 0 {
				chosen = []int{2, 3, 4, 5}
			} else {
				chosen = []int{3, 4, 5, 6}
			}
		} else {
			chosen = []int{1 + rand.Intn(2), 3, 5, 6 + rand.Intn(2)}
			if chosen[0] == chosen[1] {
				chosen[0] = 1
			}
			if chosen[2] == chosen[3] {
				chosen[3] = 7
			}
			sort.Ints(chosen)
		}
	}

	counts := make(map[int]int, len(chosen))
	total := 0
	for _, t := range chosen {
		c := 1 + rand.Intn(3) // 1..3 marks (keep stacks compact and honest to repeated addition)
		counts[t] = c
		total += c
	}

	return lpSample{
		subject:   th.subject,
		noun:      th.noun,
		unit:      th.unit,
		den:       den,
		loNum:     loNum,
		hiNum:     hiNum,
		ticks:     chosen,
		counts:    counts,
		totalMark: total,
	}
}

func (s lpSample) header() string {
	parts := make([]string, len(s.ticks))
	for i, t := range s.ticks {
		parts[i] = fmt.Sprintf("%s: %s", formatGrade4Tick(t, s.den), strings.Repeat("X", s.counts[t]))
	}
	return fmt.Sprintf("Line plot (%s in %s, scale %s to %s by 1/%d): %s.",
		s.subject, s.unit,
		formatGrade4Tick(s.loNum, s.den),
		formatGrade4Tick(s.hiNum, s.den),
		s.den,
		strings.Join(parts, " | "))
}

// grade4LinePlot serves Grade 4 (4.MD.4 / NC.4.MD.4) fractional line plots
// (KP 1–3, halves, fourths and eighths) and whole-number survey design,
// observation collection and scaled bar graph interpretation (KP 4) behind ctx.Grade4.
func grade4LinePlot(kp int) generator.Problem {
	mode := kp
	if mode < 1 || mode > 4 {
		mode = 1 + rand.Intn(4)
	}
	if mode == 4 {
		return grade4WholeNumberDataProblem(mode)
	}

	switch mode {
	case 1:
		// KP 1: 40% make a line plot from raw unsorted measurements (4.MD.4 construction),
		// 60% read and count X-marks across 5 balanced contrasts (>=, >, <, ==, total).
		if rand.Intn(5) < 2 {
			s := sampleGrade4LinePlot(true, false)
			// Keep 3 or 4 ticks and strictly 5..7 total measurements with at least one
			// repeated value so plotting is engaging, compact on mobile and never copies
			// the worked example.
			maxTicks := 3 + rand.Intn(2)
			ticks := append([]int(nil), s.ticks...)
			if len(ticks) > maxTicks {
				ticks = ticks[:maxTicks]
			}
			counts := make(map[int]int, len(ticks))
			for _, t := range ticks {
				counts[t] = 1
			}
			targetTotal := 5 + rand.Intn(3) // 5, 6 or 7 measurements
			for total := len(ticks); total < targetTotal; total++ {
				// Pick a tick with count < 3 so stack heights stay in 1..3.
				pick := rand.Intn(len(ticks))
				for tries := 0; tries < len(ticks) && counts[ticks[pick]] >= 3; tries++ {
					pick = (pick + 1) % len(ticks)
				}
				counts[ticks[pick]]++
			}
			// Exclude exact worked example (0..2 by 1/4: 1/4:2, 2/4:1, 1:3, 1 3/4:2)
			// without changing targetTotal (stays in 5..7).
			if s.den == 4 && len(ticks) == 4 && ticks[0] == 1 && ticks[1] == 2 && ticks[2] == 4 && ticks[3] == 7 &&
				counts[1] == 2 && counts[2] == 1 && counts[4] == 3 {
				counts[2] = 2
				counts[4] = 2
			}
			raw := make([]string, 0, targetTotal)
			ansParts := make([]string, 0, len(ticks))
			for _, t := range ticks {
				lbl := formatGrade4Tick(t, s.den)
				c := counts[t]
				ansParts = append(ansParts, fmt.Sprintf("%s:%d", lbl, c))
				for k := 0; k < c; k++ {
					raw = append(raw, lbl)
				}
			}
			rand.Shuffle(len(raw), func(i, j int) { raw[i], raw[j] = raw[j], raw[i] })
			ans := strings.Join(ansParts, ", ")
			q := fmt.Sprintf("Make a line plot (%s in %s, scale %s to %s by 1/%d). Measurements (%d): %s. Stack one X above each matching tick.",
				s.subject, s.unit,
				formatGrade4Tick(s.loNum, s.den),
				formatGrade4Tick(s.hiNum, s.den),
				s.den, len(raw), strings.Join(raw, ", "))
			expl := fmt.Sprintf("Count how many times each measurement appears in the list and stack that many X-marks above its tick: %s.", ans)
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "build_plot", "den": strconv.Itoa(s.den),
					"total_marks": strconv.Itoa(len(raw)), "answer": ans,
				},
			}
		}
		s := sampleGrade4LinePlot(true, false)
		// Pick an interior plotted tick V (always >= 1 X-mark, never min or max) so
		// >= V, > V and < V all produce non-trivial, distinct counts.
		vIdx := 1 + rand.Intn(len(s.ticks)-2)
		v := s.ticks[vIdx]
		vStr := formatGrade4Tick(v, s.den)
		vUnit := formatGrade4Unit(v, s.den, s.unit)
		hdr := s.header()

		kindIdx := rand.Intn(5)
		var q, expl, kind string
		var ans int
		switch kindIdx {
		case 0:
			kind = "count_at_least"
			for _, t := range s.ticks {
				if t >= v {
					ans += s.counts[t]
				}
			}
			q = fmt.Sprintf("%s How many %s measure at least %s %s? (enter a number)", hdr, s.noun, vStr, vUnit)
			expl = fmt.Sprintf("'At least %s' includes %s and every mark to its right. Counting all X-marks at or above %s gives %d %s.", vStr, vStr, vStr, ans, formatGrade4Noun(ans, s.noun))
		case 1:
			kind = "count_more_than"
			for _, t := range s.ticks {
				if t > v {
					ans += s.counts[t]
				}
			}
			q = fmt.Sprintf("%s How many %s measure more than %s %s? (enter a number)", hdr, s.noun, vStr, vUnit)
			expl = fmt.Sprintf("'More than %s' counts only marks strictly to the right of %s (do not include %s itself). That gives %d %s.", vStr, vStr, vStr, ans, formatGrade4Noun(ans, s.noun))
		case 2:
			kind = "count_less_than"
			for _, t := range s.ticks {
				if t < v {
					ans += s.counts[t]
				}
			}
			q = fmt.Sprintf("%s How many %s measure less than %s %s? (enter a number)", hdr, s.noun, vStr, vUnit)
			expl = fmt.Sprintf("'Less than %s' counts only marks strictly to the left of %s (do not include %s itself). That gives %d %s.", vStr, vStr, vStr, ans, formatGrade4Noun(ans, s.noun))
		case 3:
			kind = "count_exact"
			ans = s.counts[v]
			verb := "are"
			if ans == 1 {
				verb = "is"
			}
			q = fmt.Sprintf("%s How many %s measure exactly %s %s? (enter a number)", hdr, s.noun, vStr, vUnit)
			expl = fmt.Sprintf("Count the X-marks stacked directly above %s on the line plot: there %s %d %s.", vStr, verb, ans, formatGrade4Noun(ans, s.noun))
		default:
			kind = "count_total"
			ans = s.totalMark
			q = fmt.Sprintf("%s How many %s are shown on the line plot in all? (enter a number)", hdr, s.noun)
			expl = fmt.Sprintf("Add the number of X-marks above every tick on the line plot to get %d %s in all.", ans, formatGrade4Noun(ans, s.noun))
		}
		return generator.Problem{
			Question: q, Answer: strconv.Itoa(ans), Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": kind, "den": strconv.Itoa(s.den), "target": vStr,
				"total_marks": strconv.Itoa(s.totalMark), "answer": strconv.Itoa(ans),
			},
		}

	case 2:
		// KP 2: Sample ONE uniform plot (min > 0, empty endpoint guaranteed) BEFORE
		// flipping 50/50 between difference (max - min) and sum (max + min) of the
		// longest and shortest plotted measurements.
		s := sampleGrade4LinePlot(true, true)
		minT := s.ticks[0]
		maxT := s.ticks[len(s.ticks)-1]
		// Exclude worked example (1/4 to 1 3/4 with min=1/4, max=1 3/4)
		if s.den == 4 && minT == 1 && maxT == 7 {
			minT = 2
			s.ticks[0] = 2
			s.counts = map[int]int{2: 2, 3: 1, 5: 3, 7: 2}
		}
		hdr := s.header()
		minStr := formatGrade4Tick(minT, s.den)
		maxStr := formatGrade4Tick(maxT, s.den)

		if rand.Intn(2) == 0 {
			diff := maxT - minT
			ans := formatGrade4MixedAnswer(diff, s.den)
			q := fmt.Sprintf("%s What is the difference between the longest and shortest %s, in %s?", hdr, s.noun, s.unit)
			expl := fmt.Sprintf("The longest plotted mark is at %s and the shortest plotted mark is at %s. Subtract: %s - %s = %s %s.",
				maxStr, minStr, maxStr, minStr, formatGrade4StepResult(diff, s.den, ans), formatGrade4Unit(diff, s.den, s.unit))
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "range_diff", "den": strconv.Itoa(s.den),
					"min": minStr, "max": maxStr, "answer": ans,
				},
			}
		}
		sum := maxT + minT
		ans := formatGrade4MixedAnswer(sum, s.den)
		q := fmt.Sprintf("%s What is the combined length of the longest and shortest %s, in %s?", hdr, s.noun, s.unit)
		expl := fmt.Sprintf("The longest plotted mark is at %s and the shortest plotted mark is at %s. Add: %s + %s = %s %s.",
			maxStr, minStr, maxStr, minStr, formatGrade4StepResult(sum, s.den, ans), formatGrade4Unit(sum, s.den, s.unit))
		return generator.Problem{
			Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
			Facts: map[string]string{
				"kind": "range_sum", "den": strconv.Itoa(s.den),
				"min": minStr, "max": maxStr, "answer": ans,
			},
		}

	default:
		// KP 3: Multi-mark fractional line-plot totals and group comparisons (3 balanced kinds):
		// 0: total length of all marks at one value (2..4 marks, repeated addition)
		// 1: combined total length of two named tick groups
		// 2: difference between total lengths of two named tick groups (prevents blind sum-all)
		s := sampleGrade4LinePlot(true, false)
		// Ensure at least two ticks have counts >= 2 and distinct group totals
		i1, i2 := 0, len(s.ticks)-1
		s.counts[s.ticks[i1]] = 2 + rand.Intn(2) // 2..3
		s.counts[s.ticks[i2]] = 2 + rand.Intn(2) // 2..3
		tot1 := s.ticks[i1] * s.counts[s.ticks[i1]]
		tot2 := s.ticks[i2] * s.counts[s.ticks[i2]]
		if tot1 == tot2 {
			s.counts[s.ticks[i2]] = 3
			tot2 = s.ticks[i2] * s.counts[s.ticks[i2]]
		}
		if tot1 > tot2 {
			i1, i2 = i2, i1
			tot1, tot2 = tot2, tot1
		}
		// Guard against Step-1 == final-answer coincidence (tot2 == 2*tot1 => tot2 - tot1 == tot1).
		if tot2 == 2*tot1 {
			if s.counts[s.ticks[i2]] == 2 {
				s.counts[s.ticks[i2]] = 3
			} else if s.counts[s.ticks[i1]] == 2 {
				s.counts[s.ticks[i1]] = 3
			} else {
				s.counts[s.ticks[i1]] = 2
			}
			tot1 = s.ticks[i1] * s.counts[s.ticks[i1]]
			tot2 = s.ticks[i2] * s.counts[s.ticks[i2]]
			if tot1 > tot2 {
				i1, i2 = i2, i1
				tot1, tot2 = tot2, tot1
			}
		}
		v1, v2 := s.ticks[i1], s.ticks[i2]
		c1, c2 := s.counts[v1], s.counts[v2]
		v1Str, v2Str := formatGrade4Tick(v1, s.den), formatGrade4Tick(v2, s.den)
		v1Unit, v2Unit := formatGrade4Unit(v1, s.den, s.unit), formatGrade4Unit(v2, s.den, s.unit)
		hdr := s.header()

		switch rand.Intn(3) {
		case 0:
			// Single-stack total (use v2 with count 2..3)
			ans := formatGrade4MixedAnswer(tot2, s.den)
			q := fmt.Sprintf("%s What is the total length of all %s that measure %s %s?", hdr, s.noun, v2Str, v2Unit)
			expl := fmt.Sprintf("There are %d X-marks at %s. Add %s %d times: %s %s.",
				c2, v2Str, v2Str, c2, formatGrade4StepResult(tot2, s.den, ans), formatGrade4Unit(tot2, s.den, s.unit))
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "stack_total", "den": strconv.Itoa(s.den),
					"tick": v2Str, "count": strconv.Itoa(c2), "answer": ans,
				},
			}
		case 1:
			// Combined total of two named stacks (randomize order 50/50)
			comb := tot1 + tot2
			ans := formatGrade4MixedAnswer(comb, s.den)
			firstStr, firstUnit, secondStr, secondUnit := v1Str, v1Unit, v2Str, v2Unit
			if rand.Intn(2) == 0 {
				firstStr, firstUnit, secondStr, secondUnit = v2Str, v2Unit, v1Str, v1Unit
			}
			q := fmt.Sprintf("%s What is the combined total length of all %s at %s %s and all %s at %s %s?",
				hdr, s.noun, firstStr, firstUnit, s.noun, secondStr, secondUnit)
			expl := fmt.Sprintf("At %s there are %d marks totaling %s. At %s there are %d marks totaling %s. Add them: %s + %s = %s %s.",
				v1Str, c1, formatGrade4Tick(tot1, s.den), v2Str, c2, formatGrade4Tick(tot2, s.den),
				formatGrade4Tick(tot1, s.den), formatGrade4Tick(tot2, s.den), formatGrade4StepResult(comb, s.den, ans), formatGrade4Unit(comb, s.den, s.unit))
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "two_stack_sum", "den": strconv.Itoa(s.den),
					"tick1": v1Str, "tick2": v2Str, "answer": ans,
				},
			}
		default:
			// Difference between total lengths of two named stacks (symmetric wording + 50/50 order
			// matching two_stack_sum so tick order never signals sum vs. difference!)
			diff := tot2 - tot1
			ans := formatGrade4MixedAnswer(diff, s.den)
			firstStr, firstUnit, secondStr, secondUnit := v1Str, v1Unit, v2Str, v2Unit
			orderTag := "second_bigger"
			if rand.Intn(2) == 0 {
				firstStr, firstUnit, secondStr, secondUnit = v2Str, v2Unit, v1Str, v1Unit
				orderTag = "first_bigger"
			}
			q := fmt.Sprintf("%s What is the difference between the total length of all %s at %s %s and the total length of all %s at %s %s?",
				hdr, s.noun, firstStr, firstUnit, s.noun, secondStr, secondUnit)
			expl := fmt.Sprintf("At %s there are %d marks totaling %s. At %s there are %d marks totaling %s. Subtract: %s - %s = %s %s.",
				v2Str, c2, formatGrade4Tick(tot2, s.den), v1Str, c1, formatGrade4Tick(tot1, s.den),
				formatGrade4Tick(tot2, s.den), formatGrade4Tick(tot1, s.den), formatGrade4StepResult(diff, s.den, ans), formatGrade4Unit(diff, s.den, s.unit))
			return generator.Problem{
				Question: q, Answer: ans, Explanation: expl, KPOrdinal: mode,
				Facts: map[string]string{
					"kind": "two_stack_diff", "den": strconv.Itoa(s.den), "order": orderTag,
					"tick1": v1Str, "tick2": v2Str, "answer": ans,
				},
			}
		}
	}
}
