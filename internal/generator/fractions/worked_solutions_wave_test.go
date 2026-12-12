package fractions

import (
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newWaveSolutionHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load(filepath.Join("..", "..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func waveGCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	if a == 0 {
		return b
	}
	if b == 0 {
		return a
	}
	limit := a
	if b < limit {
		limit = b
	}
	best := 1
	for d := 2; d <= limit; d++ {
		if a%d == 0 && b%d == 0 {
			best = d
		}
	}
	return best
}

func waveLCM(a, b int) int {
	step := a
	if b > step {
		step = b
	}
	for m := step; ; m += step {
		if m%a == 0 && m%b == 0 {
			return m
		}
	}
}

func waveAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("atoi %q: %v", s, err)
	}
	return v
}

func mustFloat(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("parseFloat %q: %v", s, err)
	}
	return v
}

func assertWaveGrade(t *testing.T, router *grader.Router, concept, expected, derived, wrong string) {
	t.Helper()
	if res := router.Grade(grader.GradingNumeric, expected, derived); !res.Correct {
		t.Fatalf("%s: Router.Grade rejected %q against %q (%s)", concept, derived, expected, res.Feedback)
	}
	if res := router.Grade(grader.GradingNumeric, expected, wrong); res.Correct {
		t.Fatalf("%s: Router.Grade accepted wrong %q against %q", concept, wrong, expected)
	}
}

func TestFracPercentOfFractionWorkedSolutionMatchesEachKP(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`(\d+)\\?%\$?\s*of\s*\$?(\d+)/(\d+)`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("frac.percent.of_fraction", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(5000 + kp*100 + i)})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
			}
			pct, a, b := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
			num, den := pct*a, 100*b
			if strings.Contains(p.Explanation, "Multiplying the rate by the fraction gives") {
				t.Fatalf("kp%d false product claim in:\n%s", kp, p.Explanation)
			}
			switch kp {
			case 1:
				assertWaveGrade(t, router, "frac.percent.of_fraction/kp1", p.Answer, strconv.Itoa(num), strconv.Itoa(num+1))
				want := fmt.Sprintf("So the unsimplified numerator is %d.", num)
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp1 missing %q in:\n%s", want, p.Explanation)
				}
			case 2:
				assertWaveGrade(t, router, "frac.percent.of_fraction/kp2", p.Answer, strconv.Itoa(den), strconv.Itoa(den+1))
				want := fmt.Sprintf("So the unsimplified denominator is %d.", den)
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp2 missing %q in:\n%s", want, p.Explanation)
				}
			case 3:
				code := 0
				yesNo := "no"
				if 2*num > den {
					code = 1
					yesNo = "yes"
				}
				assertWaveGrade(t, router, "frac.percent.of_fraction/kp3", p.Answer, strconv.Itoa(code), strconv.Itoa(1-code))
				want := fmt.Sprintf("So the answer is %d (%s).", code, yesNo)
				if !strings.Contains(p.Explanation, want) {
					t.Fatalf("kp3 missing %q in:\n%s", want, p.Explanation)
				}
			}
		}
	}
}

func TestFracAsDivisionWorkedSolutionReportsMetresNotOriginalLength(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`A ribbon (\d+) metres? long is cut into (\d+) equal pieces`)
	var multiMetre int
	for i := 0; i < 120; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.as_division", generator.GeneratorContext{Difficulty: diff, Seed: int64(5400 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		a, b := waveAtoi(t, m[1]), waveAtoi(t, m[2])
		if a > 1 {
			multiMetre++
		}
		g := waveGCD(a, b)
		rn, rd := a/g, b/g
		assertWaveGrade(t, router, "frac.as_division", p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		if strings.Contains(p.Explanation, "of the original length") {
			t.Fatalf("false original-length claim in:\n%s", p.Explanation)
		}
		wantClose := fmt.Sprintf(`So each piece is $\frac{%d}{%d}$ metres.`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing %q in:\n%s", wantClose, p.Explanation)
		}
	}
	if multiMetre == 0 {
		t.Fatalf("expected multi-metre draws")
	}
}

func TestFracMixedAddCarryWorkedSolutionBranchesAccuratelyOnCarry(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`(\d+) (\d+)/(\d+) \+ (\d+) (\d+)/(\d+)`)
	var carryZero, carryOne int
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext("frac.mixed.add_carry", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(5600 + kp*100 + i)})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
			}
			w1, a, b := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
			w2, c, d := waveAtoi(t, m[4]), waveAtoi(t, m[5]), waveAtoi(t, m[6])
			l := waveLCM(b, d)
			fracNum := a*(l/b) + c*(l/d)
			carry := fracNum / l
			rem := fracNum % l
			whole := w1 + w2 + carry
			wantVals := []int{carry, whole, rem}
			want := wantVals[kp-1]
			assertWaveGrade(t, router, "frac.mixed.add_carry", p.Answer, strconv.Itoa(want), strconv.Itoa(want+2))

			if carry == 0 {
				carryZero++
				if strings.Contains(p.Explanation, "reaches or passes one whole") {
					t.Fatalf("false carry-0 claim in:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("The carry is 0 because %d is less than %d", fracNum, l)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("missing no-carry step %q in:\n%s", wantStep, p.Explanation)
				}
			} else {
				carryOne++
				wantStep := fmt.Sprintf("The carry is %d because %d is at least %d", carry, fracNum, l)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("missing carry step %q in:\n%s", wantStep, p.Explanation)
				}
			}
		}
	}
	if carryZero == 0 || carryOne == 0 {
		t.Fatalf("incomplete carry coverage: zero=%d one=%d", carryZero, carryOne)
	}
}

func TestFracOpsNegativeKP2ExplanationMatchesNegativeReducedAnswer(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`What is minus (\d+)/(\d+) times (\d+)/(\d+)\?`)
	var reducedCount int
	for i := 0; i < 100; i++ {
		p, err := reg.GenerateContext("frac.ops.negative", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(6000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		a, b, c, d := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4])
		rawN, rawD := a*c, b*d
		g := waveGCD(rawN, rawD)
		rn, rd := rawN/g, rawD/g
		want := fmt.Sprintf("-%d/%d", rn, rd)
		if rd == 1 {
			want = fmt.Sprintf("-%d", rn)
		}
		assertWaveGrade(t, router, "frac.ops.negative/kp2", p.Answer, want, fmt.Sprintf("%d/%d", rn, rd))

		if g > 1 {
			reducedCount++
		}
		badPositive := fmt.Sprintf("count one negative factor: %d/%d.", rawN, rawD)
		if strings.Contains(p.Explanation, badPositive) {
			t.Fatalf("positive unreduced explanation %q in:\n%s", badPositive, p.Explanation)
		}
		if !strings.HasSuffix(p.Explanation, want+".") {
			t.Fatalf("explanation does not end with %q:\n%s", want+".", p.Explanation)
		}
	}
	if reducedCount == 0 {
		t.Fatalf("expected reducible products")
	}
}

func TestFracSubMissingMinuendWorkedSolutionClosesOnNumerator(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re1 := regexp.MustCompile(`Solve x - (\d+)/(\d+) = (\d+)/(\d+)\. What is the numerator of x over (\d+)\?`)
	re3 := regexp.MustCompile(`Solve x - (\d+)/(\d+) = (\d+)\. What is the numerator of x over (\d+)\?`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("frac.sub.missing_minuend", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(6200 + kp*100 + i)})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			var want, den int
			if kp < 3 {
				m := re1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
				}
				a, b, c, d := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4])
				den = waveAtoi(t, m[5])
				if kp == 1 {
					want = a + c
				} else {
					want = a*d + c*b
				}
			} else {
				m := re3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected question: %q", p.Question)
				}
				a, b, w := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
				den = waveAtoi(t, m[4])
				want = w*b + a
			}
			assertWaveGrade(t, router, "frac.sub.missing_minuend", p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
			if strings.Contains(p.Explanation, fmt.Sprintf("So the missing minuend is %d.", want)) {
				t.Fatalf("kp%d equates numerator with minuend in:\n%s", kp, p.Explanation)
			}
			wantClose := fmt.Sprintf("So the numerator of the missing minuend over %d is %d.", den, want)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("kp%d missing %q in:\n%s", kp, wantClose, p.Explanation)
			}
		}
	}
}

func TestFracSubMissingSubtrahendWorkedSolutionClosesOnNumerator(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re1 := regexp.MustCompile(`Solve (\d+)/(\d+) - x = (\d+)/(\d+)\. What is the numerator of x over (\d+)\?`)
	re3 := regexp.MustCompile(`Solve (\d+)/(\d+) - x = (\d+)\. What is the numerator of x over (\d+)\?`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("frac.sub.missing_subtrahend", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(6600 + kp*100 + i)})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			var want, den int
			if kp < 3 {
				m := re1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp%d unexpected question: %q", kp, p.Question)
				}
				a, b, c, d := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4])
				den = waveAtoi(t, m[5])
				if kp == 1 {
					want = a - c
				} else {
					want = a*d - c*b
				}
			} else {
				m := re3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected question: %q", p.Question)
				}
				a, b, w := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
				den = waveAtoi(t, m[4])
				want = a - w*b
			}
			assertWaveGrade(t, router, "frac.sub.missing_subtrahend", p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
			if strings.Contains(p.Explanation, fmt.Sprintf("So the missing subtrahend is %d.", want)) {
				t.Fatalf("kp%d equates numerator with subtrahend in:\n%s", kp, p.Explanation)
			}
			wantClose := fmt.Sprintf("So the numerator of the missing subtrahend over %d is %d.", den, want)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("kp%d missing %q in:\n%s", kp, wantClose, p.Explanation)
			}
		}
	}
}

func TestFracAddMissingAddendWorkedSolutionDistinguishesNumeratorAndWhole(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re1 := regexp.MustCompile(`Find the missing numerator: (\d+)/(\d+) \+ x/(\d+) = (\d+)/(\d+)`)
	re2 := regexp.MustCompile(`Solve (\d+)/(\d+) \+ x = (\d+)/(\d+)\. What is the numerator of x over the common denominator (\d+)\?`)
	re3 := regexp.MustCompile(`Find the whole number: w \+ (\d+)/(\d+) = (\d+)/(\d+)`)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("frac.add.missing_addend", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(7000 + kp*100 + i)})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			switch kp {
			case 1:
				m := re1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected question: %q", p.Question)
				}
				a, b, c := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[4])
				want := c - a
				assertWaveGrade(t, router, "frac.add.missing_addend/kp1", p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
				if strings.Contains(p.Explanation, fmt.Sprintf("So the missing addend is %d.", want)) {
					t.Fatalf("kp1 equates numerator with addend in:\n%s", p.Explanation)
				}
				wantClose := fmt.Sprintf("So the numerator of the missing addend over %d is %d.", b, want)
				if !strings.Contains(p.Explanation, wantClose) {
					t.Fatalf("kp1 missing %q in:\n%s", wantClose, p.Explanation)
				}
			case 2:
				m := re2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected question: %q", p.Question)
				}
				a, b, c, d, den := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4]), waveAtoi(t, m[5])
				want := c*b - a*d
				assertWaveGrade(t, router, "frac.add.missing_addend/kp2", p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
				if strings.Contains(p.Explanation, fmt.Sprintf("So the missing addend is %d.", want)) {
					t.Fatalf("kp2 equates numerator with addend in:\n%s", p.Explanation)
				}
				wantClose := fmt.Sprintf("So the numerator of the missing addend over %d is %d.", den, want)
				if !strings.Contains(p.Explanation, wantClose) {
					t.Fatalf("kp2 missing %q in:\n%s", wantClose, p.Explanation)
				}
			case 3:
				m := re3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected question: %q", p.Question)
				}
				a, b, c := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
				want := (c - a) / b
				assertWaveGrade(t, router, "frac.add.missing_addend/kp3", p.Answer, strconv.Itoa(want), strconv.Itoa(want+1))
				wantClose := fmt.Sprintf("So the missing whole-number addend is %d.", want)
				if !strings.Contains(p.Explanation, wantClose) {
					t.Fatalf("kp3 missing %q in:\n%s", wantClose, p.Explanation)
				}
			}
		}
	}
}

func TestFracMixedEstimateKP3ExplainsComparisonNotWholeEstimate(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`Is (\d+) (\d+)/(\d+) \+ (\d+) (\d+)/(\d+) greater than (\d+)\?`)
	var yesCount, noCount int
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("frac.mixed.estimate", generator.GeneratorContext{KPOrdinal: 3, Seed: int64(7400 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		w1, a, b := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3])
		w2, c, d, thr := waveAtoi(t, m[4]), waveAtoi(t, m[5]), waveAtoi(t, m[6]), waveAtoi(t, m[7])
		l := waveLCM(b, d)
		fracNum := a*(l/b) + c*(l/d)
		code := 0
		yesNo := "no"
		if (w1+w2)*l+fracNum > thr*l {
			code = 1
			yesNo = "yes"
			yesCount++
		} else {
			noCount++
		}
		assertWaveGrade(t, router, "frac.mixed.estimate/kp3", p.Answer, strconv.Itoa(code), strconv.Itoa(1-code))

		if strings.Contains(p.Explanation, "nearest whole number is reported") ||
			strings.Contains(p.Explanation, fmt.Sprintf("So the estimate is %d.", code)) {
			t.Fatalf("KP3 renders nearest-whole-number estimate prose:\n%s", p.Explanation)
		}
		wantClose := fmt.Sprintf("So the answer is %d (%s).", code, yesNo)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("KP3 missing %q in:\n%s", wantClose, p.Explanation)
		}
	}
	if yesCount == 0 || noCount == 0 {
		t.Fatalf("incomplete comparison coverage: yes=%d no=%d", yesCount, noCount)
	}
}

func TestFracOfFractionWorkedSolutionRespectsImproperFactors(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`What is \$\\frac\{(\d+)\}\{(\d+)\}\$ of \$\\frac\{(\d+)\}\{(\d+)\}\$`)
	var properPairs, improperPairs int
	for i := 0; i < 160; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.of_fraction", generator.GeneratorContext{Difficulty: diff, Seed: int64(7600 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		a, b, c, d := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4])
		rawN, rawD := a*c, b*d
		g := waveGCD(rawN, rawD)
		rn, rd := rawN/g, rawD/g
		assertWaveGrade(t, router, "frac.of_fraction", p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		if a < b && c < d {
			properPairs++
			if !strings.Contains(p.Explanation, "smaller than either factor") {
				t.Fatalf("proper pair %d/%d * %d/%d missing smaller-factor check:\n%s", a, b, c, d, p.Explanation)
			}
		} else {
			improperPairs++
			if strings.Contains(p.Explanation, "smaller than either fraction") || strings.Contains(p.Explanation, "smaller than either factor") {
				t.Fatalf("improper pair %d/%d * %d/%d falsely claims smaller than either:\n%s", a, b, c, d, p.Explanation)
			}
			if !strings.Contains(p.Explanation, "not smaller than both factors") {
				t.Fatalf("improper pair missing accurate check:\n%s", p.Explanation)
			}
		}
	}
	if properPairs == 0 || improperPairs == 0 {
		t.Fatalf("incomplete factor coverage: proper=%d improper=%d", properPairs, improperPairs)
	}
}

func TestFracMultCancelActuallySharesCommonFactorBetweenNumeratorAndDenominator(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`Multiply \$\\frac\{(\d+)\}\{(\d+)\} \\times \\frac\{(\d+)\}\{(\d+)\}\$`)
	for i := 0; i < 150; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.mult.cancel", generator.GeneratorContext{Difficulty: diff, Seed: int64(7800 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		a, b, c, d := waveAtoi(t, m[1]), waveAtoi(t, m[2]), waveAtoi(t, m[3]), waveAtoi(t, m[4])
		gCB := waveGCD(c, b)
		if gCB <= 1 {
			t.Fatalf("second numerator %d and first denominator %d share no factor > 1 in %q", c, b, p.Question)
		}
		rawN, rawD := a*c, b*d
		gAll := waveGCD(rawN, rawD)
		rn, rd := rawN/gAll, rawD/gAll
		assertWaveGrade(t, router, "frac.mult.cancel", p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		wantStep := fmt.Sprintf("Divide both %d and %d by %d before multiplying", c, b, gCB)
		if !strings.Contains(p.Explanation, wantStep) {
			t.Fatalf("missing cancel step %q in:\n%s", wantStep, p.Explanation)
		}
		wantClose := fmt.Sprintf(`So the product in lowest terms is $\frac{%d}{%d}$.`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing %q in:\n%s", wantClose, p.Explanation)
		}
	}
}

func TestFracBasicsNumberLineDistinguishesExactAndRoundedDecimals(t *testing.T) {
	reg, router := newWaveSolutionHarness(t)
	re := regexp.MustCompile(`Where is \$\\frac\{(\d+)\}\{(\d+)\}\$ on a number line from 0 to 1\?`)
	var exactCount, approxCount int
	for i := 0; i < 160; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.basics.number_line", generator.GeneratorContext{Difficulty: diff, Seed: int64(8000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		num, den := waveAtoi(t, m[1]), waveAtoi(t, m[2])
		rounded := fmt.Sprintf("%.2f", float64(num)/float64(den))
		if math.Abs(float64(num)/float64(den)-mustFloat(t, p.Answer)) > 0.0050001 {
			t.Fatalf("answer %q not within 0.005 of %d/%d", p.Answer, num, den)
		}
		assertWaveGrade(t, router, "frac.basics.number_line", p.Answer, rounded, "1.50")

		if strings.Contains(p.Explanation, "rather than an approximation") {
			t.Fatalf("false non-approximation claim in:\n%s", p.Explanation)
		}
		if (num*100)%den == 0 {
			exactCount++
			assertWaveGrade(t, router, "frac.basics.number_line/exact", p.Answer, fmt.Sprintf("%d/%d", num, den), "1.50")
			want := fmt.Sprintf(`$\frac{%d}{%d}$ equals %s exactly`, num, den, rounded)
			if !strings.Contains(p.Explanation, want) {
				t.Fatalf("missing exact step %q in:\n%s", want, p.Explanation)
			}
		} else {
			approxCount++
			want := fmt.Sprintf(`$\frac{%d}{%d}$ rounds to %s at two decimal places`, num, den, rounded)
			if !strings.Contains(p.Explanation, want) {
				t.Fatalf("missing rounded step %q in:\n%s", want, p.Explanation)
			}
		}
	}
	if exactCount == 0 || approxCount == 0 {
		t.Fatalf("incomplete exactness coverage: exact=%d approx=%d", exactCount, approxCount)
	}
}
