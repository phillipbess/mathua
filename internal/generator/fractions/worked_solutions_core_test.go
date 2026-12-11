package fractions

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newFractionsSolutionHarness(t *testing.T) (*generator.Registry, *grader.Router) {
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

func indepGCD(a, b int) int {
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

func indepLCM(a, b int) int {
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

func indepReduce(n, d int) (int, int) {
	g := indepGCD(n, d)
	return n / g, d / g
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("atoi %q: %v", s, err)
	}
	return v
}

func assertNumericGrade(t *testing.T, router *grader.Router, concept, expected, derived, wrong string) {
	t.Helper()
	if res := router.Grade(grader.GradingNumeric, expected, derived); !res.Correct {
		t.Fatalf("%s: Router.Grade rejected derived answer %q against expected %q (%s)", concept, derived, expected, res.Feedback)
	}
	if res := router.Grade(grader.GradingNumeric, expected, wrong); res.Correct {
		t.Fatalf("%s: Router.Grade accepted wrong answer %q against expected %q", concept, wrong, expected)
	}
}

func TestFracOpsDivWorkedSolutionUsesMultiplyReciprocalAndAccurateSizeCheck(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*\\div\s*\\frac\{(\d+)\}\{(\d+)\}`)
	var ltOne, eqOne, gtOne int

	for i := 0; i < 180; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.ops.div", generator.GeneratorContext{Difficulty: diff, Seed: int64(3000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		aN, aD, bN, bD := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3]), mustAtoi(t, m[4])
		rn, rd := indepReduce(aN*bD, aD*bN)
		want := fmt.Sprintf("%d/%d", rn, rd)
		assertNumericGrade(t, router, "frac.ops.div", p.Answer, want, fmt.Sprintf("%d/%d", rn+1, rd))

		if strings.Contains(p.Explanation, "dividing by the **reciprocal**") {
			t.Fatalf("false reciprocal rule in explanation:\n%s", p.Explanation)
		}
		if !strings.Contains(p.Explanation, "multiplying by the **reciprocal**") {
			t.Fatalf("missing multiplying-by-reciprocal rule in explanation:\n%s", p.Explanation)
		}
		wantProd := fmt.Sprintf("%d × %d = %d on top, and %d × %d = %d underneath", aN, bD, aN*bD, aD, bN, aD*bN)
		if !strings.Contains(p.Explanation, wantProd) {
			t.Fatalf("missing product step %q in:\n%s", wantProd, p.Explanation)
		}
		wantClose := fmt.Sprintf(`$\frac{%d}{%d}$`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing fraction %q in:\n%s", wantClose, p.Explanation)
		}
		switch {
		case bN < bD:
			ltOne++
			if !strings.Contains(p.Explanation, "less than 1") {
				t.Fatalf("expected less-than-1 check for %d/%d in:\n%s", bN, bD, p.Explanation)
			}
		case bN == bD:
			eqOne++
			if strings.Contains(p.Explanation, "under 1") || strings.Contains(p.Explanation, "less than 1") {
				t.Fatalf("false under-1 claim for equal-to-1 divisor %d/%d in:\n%s", bN, bD, p.Explanation)
			}
			if !strings.Contains(p.Explanation, "equals 1") {
				t.Fatalf("expected equals-1 check for %d/%d in:\n%s", bN, bD, p.Explanation)
			}
		default:
			gtOne++
			if strings.Contains(p.Explanation, "under 1") || strings.Contains(p.Explanation, "less than 1") {
				t.Fatalf("false under-1 claim for >1 divisor %d/%d in:\n%s", bN, bD, p.Explanation)
			}
			if !strings.Contains(p.Explanation, "greater than 1") {
				t.Fatalf("expected greater-than-1 check for %d/%d in:\n%s", bN, bD, p.Explanation)
			}
		}
	}
	if ltOne == 0 || eqOne == 0 || gtOne == 0 {
		t.Fatalf("incomplete divisor coverage: lt=%d eq=%d gt=%d", ltOne, eqOne, gtOne)
	}
}

func TestFracMixedWordWorkedSolutionSeparatesCarryAndActualDenominator(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\$\s*meters of ribbon and buy \$(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`)
	var noCarry, exactCarry, carryRem int

	for i := 0; i < 200; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.mixed.word", generator.GeneratorContext{Difficulty: diff, Seed: int64(3100 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		w1, n1, d1 := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
		w2, n2, d2 := mustAtoi(t, m[4]), mustAtoi(t, m[5]), mustAtoi(t, m[6])
		if d1 != d2 {
			t.Fatalf("mismatched denominators %d and %d in %q", d1, d2, p.Question)
		}
		den := d1
		wholeSum := w1 + w2
		fracSum := n1 + n2
		totalParts := (w1*den + n1) + (w2*den + n2)
		whole, rem := totalParts/den, totalParts%den
		want := strconv.Itoa(whole)
		if rem > 0 {
			want = fmt.Sprintf("%d %d/%d", whole, rem, den)
		}
		assertNumericGrade(t, router, "frac.mixed.word", p.Answer, want, strconv.Itoa(whole+2))

		if strings.Contains(strings.ToLower(p.Explanation), "sixteenths") {
			t.Fatalf("hardcoded sixteenths in explanation:\n%s", p.Explanation)
		}
		wantWholeEq := fmt.Sprintf("%d + %d = %d", w1, w2, wholeSum)
		if !strings.Contains(p.Explanation, wantWholeEq) {
			t.Fatalf("missing true whole sum %q in:\n%s", wantWholeEq, p.Explanation)
		}
		if whole != wholeSum {
			badWholeEq := fmt.Sprintf("%d + %d = %d.", w1, w2, whole)
			if strings.Contains(p.Explanation, badWholeEq) {
				t.Fatalf("false whole addition %q in:\n%s", badWholeEq, p.Explanation)
			}
		}
		wantFracEq := fmt.Sprintf("%d + %d = %d", n1, n2, fracSum)
		if !strings.Contains(p.Explanation, wantFracEq) {
			t.Fatalf("missing fractional sum %q in:\n%s", wantFracEq, p.Explanation)
		}
		switch {
		case fracSum < den:
			noCarry++
			wantClose := fmt.Sprintf(`$%d \frac{%d}{%d}$ meters`, whole, rem, den)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("missing closing total %q in:\n%s", wantClose, p.Explanation)
			}
		case fracSum == den:
			exactCarry++
			wantCarry := fmt.Sprintf("%d + 1 = %d", wholeSum, whole)
			if !strings.Contains(p.Explanation, wantCarry) {
				t.Fatalf("missing carry equation %q in:\n%s", wantCarry, p.Explanation)
			}
			if strings.Contains(p.Explanation, fmt.Sprintf(`\frac{0}{%d}`, den)) {
				t.Fatalf("zero numerator fraction in closing total:\n%s", p.Explanation)
			}
			wantClose := fmt.Sprintf("So the total is %d meters.", whole)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("missing integer closing total %q in:\n%s", wantClose, p.Explanation)
			}
		default:
			carryRem++
			wantCarry := fmt.Sprintf("%d + 1 = %d", wholeSum, whole)
			if !strings.Contains(p.Explanation, wantCarry) {
				t.Fatalf("missing carry equation %q in:\n%s", wantCarry, p.Explanation)
			}
			wantClose := fmt.Sprintf(`$%d \frac{%d}{%d}$ meters`, whole, rem, den)
			if !strings.Contains(p.Explanation, wantClose) {
				t.Fatalf("missing closing total %q in:\n%s", wantClose, p.Explanation)
			}
		}
	}
	if noCarry == 0 || exactCarry == 0 || carryRem == 0 {
		t.Fatalf("incomplete carry coverage: noCarry=%d exact=%d rem=%d", noCarry, exactCarry, carryRem)
	}
}

func TestFracDivWordWorkedSolutionSeparatesRawDenominatorAndReduction(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\$\s*liters of juice\. Each glass holds \$\\frac\{(\d+)\}\{(\d+)\}`)
	var reducedCount, alreadyCount int

	for i := 0; i < 150; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.div.word", generator.GeneratorContext{Difficulty: diff, Seed: int64(3200 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		aN, aD, bN, bD := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3]), mustAtoi(t, m[4])
		rawN, rawD := aN*bD, aD*bN
		g := indepGCD(rawN, rawD)
		rn, rd := rawN/g, rawD/g
		want := fmt.Sprintf("%d/%d", rn, rd)
		assertNumericGrade(t, router, "frac.div.word", p.Answer, want, fmt.Sprintf("%d/%d", rn+1, rd))

		wantMult := fmt.Sprintf("%d × %d = %d on top, and %d × %d = %d underneath", aN, bD, rawN, aD, bN, rawD)
		if !strings.Contains(p.Explanation, wantMult) {
			t.Fatalf("missing raw multiplication step %q in:\n%s", wantMult, p.Explanation)
		}
		if g > 1 {
			reducedCount++
			badDenEq := fmt.Sprintf("%d × %d = %d underneath", aD, bN, rd)
			if strings.Contains(p.Explanation, badDenEq) {
				t.Fatalf("false denominator equation %q in:\n%s", badDenEq, p.Explanation)
			}
			wantRed := fmt.Sprintf(`common factor %d`, g)
			if !strings.Contains(p.Explanation, wantRed) {
				t.Fatalf("missing reduction factor %q in:\n%s", wantRed, p.Explanation)
			}
		} else {
			alreadyCount++
			if !strings.Contains(p.Explanation, "already in lowest terms") {
				t.Fatalf("missing already-reduced step in:\n%s", p.Explanation)
			}
		}
		wantClose := fmt.Sprintf(`$\frac{%d}{%d}$`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing fraction %q in:\n%s", wantClose, p.Explanation)
		}
	}
	if reducedCount == 0 || alreadyCount == 0 {
		t.Fatalf("incomplete reduction coverage: reduced=%d already=%d", reducedCount, alreadyCount)
	}
}

func TestFracAddDiffWorkedSolutionReflectsActualLCMConversions(t *testing.T) {
	checkFracDiffDenWorkedSolution(t, "frac.add.diff", "+", 3300)
}

func TestFracSubDiffWorkedSolutionReflectsActualLCMConversions(t *testing.T) {
	checkFracDiffDenWorkedSolution(t, "frac.sub.diff", "-", 3450)
}

func checkFracDiffDenWorkedSolution(t *testing.T, concept, op string, seedBase int64) {
	t.Helper()
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}\s*([+\-])\s*\\frac\{(\d+)\}\{(\d+)\}`)
	var aAlready, bAlready, bothScaled, zeroDiff, posDiff int

	for i := 0; i < 240; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext(concept, generator.GeneratorContext{Difficulty: diff, Seed: seedBase + int64(i)})
		if err != nil {
			t.Fatalf("%s generate: %v", concept, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil || m[3] != op {
			t.Fatalf("%s unexpected question: %q", concept, p.Question)
		}
		aN, aD, bN, bD := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[4]), mustAtoi(t, m[5])
		cm := indepLCM(aD, bD)
		aS, bS := aN*(cm/aD), bN*(cm/bD)
		rawN := aS + bS
		if op == "-" {
			rawN = aS - bS
		}
		rn, rd := indepReduce(rawN, cm)
		assertNumericGrade(t, router, concept, p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		if aD != cm {
			if strings.Contains(p.Explanation, fmt.Sprintf(`$\frac{%d}{%d}$ is already over %d`, aN, aD, cm)) ||
				strings.Contains(p.Explanation, fmt.Sprintf(`$\frac{%d}{%d}$ stays as it is`, aN, aD)) {
				t.Fatalf("%s false unchanged claim for %d/%d over LCM %d:\n%s", concept, aN, aD, cm, p.Explanation)
			}
		}
		switch {
		case aD == cm:
			aAlready++
			wantStep := fmt.Sprintf(`$\frac{%d}{%d}$ is already over %d, and $\frac{%d}{%d}$ becomes $\frac{%d}{%d}$`, aN, aD, cm, bN, bD, bS, cm)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("%s missing a-already step %q in:\n%s", concept, wantStep, p.Explanation)
			}
		case bD == cm:
			bAlready++
			wantStep := fmt.Sprintf(`$\frac{%d}{%d}$ becomes $\frac{%d}{%d}$, and $\frac{%d}{%d}$ is already over %d`, aN, aD, aS, cm, bN, bD, cm)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("%s missing b-already step %q in:\n%s", concept, wantStep, p.Explanation)
			}
		default:
			bothScaled++
			wantStep := fmt.Sprintf(`$\frac{%d}{%d}$ becomes $\frac{%d}{%d}$, and $\frac{%d}{%d}$ becomes $\frac{%d}{%d}$`, aN, aD, aS, cm, bN, bD, bS, cm)
			if !strings.Contains(p.Explanation, wantStep) {
				t.Fatalf("%s missing both-scaled step %q in:\n%s", concept, wantStep, p.Explanation)
			}
		}
		if op == "-" {
			if rawN == 0 {
				zeroDiff++
				if strings.Contains(strings.ToLower(p.Explanation), "positive") {
					t.Fatalf("frac.sub.diff claims positive on zero difference (%d/%d - %d/%d):\n%s", aN, aD, bN, bD, p.Explanation)
				}
				if !strings.Contains(p.Explanation, "subtracting gives 0") {
					t.Fatalf("frac.sub.diff missing zero-difference step:\n%s", p.Explanation)
				}
			} else {
				posDiff++
			}
		}
	}
	if aAlready == 0 || bAlready == 0 || bothScaled == 0 {
		t.Fatalf("%s incomplete LCM coverage: a=%d b=%d both=%d", concept, aAlready, bAlready, bothScaled)
	}
	if op == "-" && (zeroDiff == 0 || posDiff == 0) {
		t.Fatalf("frac.sub.diff incomplete sign coverage: zero=%d pos=%d", zeroDiff, posDiff)
	}
}

func TestFracComplexWorkedSolutionClosesWithReducedFraction(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	reComplex := regexp.MustCompile(`\\dfrac\{\\frac\{(\d+)\}\{(\d+)\}\}\{\\frac\{(\d+)\}\{(\d+)\}\}`)
	var cRed, cIrr int

	for i := 0; i < 150; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.complex", generator.GeneratorContext{Difficulty: diff, Seed: int64(3600 + i)})
		if err != nil {
			t.Fatalf("frac.complex generate: %v", err)
		}
		m := reComplex.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected complex question: %q", p.Question)
		}
		a, b, c, d := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3]), mustAtoi(t, m[4])
		rawN, rawD := a*d, b*c
		g := indepGCD(rawN, rawD)
		rn, rd := rawN/g, rawD/g
		assertNumericGrade(t, router, "frac.complex", p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		wantClose := fmt.Sprintf(`simplifies to $\frac{%d}{%d}$.`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("frac.complex missing reduced close %q in:\n%s", wantClose, p.Explanation)
		}
		if g > 1 {
			cRed++
			if strings.Contains(p.Explanation, "is already in lowest terms after reducing") {
				t.Fatalf("frac.complex false lowest-terms claim for %d/%d:\n%s", rawN, rawD, p.Explanation)
			}
			badClose := fmt.Sprintf(`simplifies to $\frac{%d}{%d}$.`, rawN, rawD)
			if strings.Contains(p.Explanation, badClose) {
				t.Fatalf("frac.complex closed with unreduced %q:\n%s", badClose, p.Explanation)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf(`common factor %d`, g)) {
				t.Fatalf("frac.complex missing reduction factor %d in:\n%s", g, p.Explanation)
			}
		} else {
			cIrr++
			if !strings.Contains(p.Explanation, "already in lowest terms") {
				t.Fatalf("frac.complex missing already-reduced note:\n%s", p.Explanation)
			}
		}
	}
	if cRed == 0 || cIrr == 0 {
		t.Fatalf("frac.complex incomplete coverage: red=%d irr=%d", cRed, cIrr)
	}
}

func TestFracReciprocalWorkedSolutionClosesWithReducedFraction(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	reRecip := regexp.MustCompile(`reciprocal of \$\\frac\{(\d+)\}\{(\d+)\}\$`)
	var rRed, rIrr int
	for i := 0; i < 150; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.reciprocal", generator.GeneratorContext{Difficulty: diff, Seed: int64(3800 + i)})
		if err != nil {
			t.Fatalf("frac.reciprocal generate: %v", err)
		}
		m := reRecip.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected reciprocal question: %q", p.Question)
		}
		a, b := mustAtoi(t, m[1]), mustAtoi(t, m[2])
		g := indepGCD(b, a)
		rn, rd := b/g, a/g
		assertNumericGrade(t, router, "frac.reciprocal", p.Answer, fmt.Sprintf("%d/%d", rn, rd), fmt.Sprintf("%d/%d", rn+1, rd))

		wantClose := fmt.Sprintf(`reciprocal in lowest terms is $\frac{%d}{%d}$.`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("frac.reciprocal missing reduced close %q in:\n%s", wantClose, p.Explanation)
		}
		if g > 1 {
			rRed++
			badClose := fmt.Sprintf(`reciprocal is $\frac{%d}{%d}$.`, b, a)
			if strings.Contains(p.Explanation, badClose) {
				t.Fatalf("frac.reciprocal closed with unreduced %q:\n%s", badClose, p.Explanation)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf(`common factor %d`, g)) {
				t.Fatalf("frac.reciprocal missing reduction factor %d in:\n%s", g, p.Explanation)
			}
		} else {
			rIrr++
		}
	}
	if rRed == 0 || rIrr == 0 {
		t.Fatalf("frac.reciprocal incomplete coverage: red=%d irr=%d", rRed, rIrr)
	}
}

func TestFracUnitDecomposeWorkedSolutionSubtractsHalfAccuratelyForAllK(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`The fraction \$\\frac\{(\d+)\}\{(\d+)\}\$ can be written as \$\\frac\{1\}\{2\} \+ \\frac\{1\}\{k\}\$`)
	var oddK, evenK int

	for i := 0; i < 120; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.unit_decompose", generator.GeneratorContext{Difficulty: diff, Seed: int64(4000 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		tN, tD := mustAtoi(t, m[1]), mustAtoi(t, m[2])
		cm := indepLCM(tD, 2)
		tS := tN * (cm / tD)
		hS := cm / 2
		diffN := tS - hS
		rn, rd := indepReduce(diffN, cm)
		if rn != 1 {
			t.Fatalf("expected unit fraction 1/k from %d/%d - 1/2, got %d/%d", tN, tD, rn, rd)
		}
		k := rd
		want := fmt.Sprintf("%d/1", k)
		assertNumericGrade(t, router, "frac.unit_decompose", p.Answer, want, fmt.Sprintf("%d/1", k+1))

		if strings.Contains(p.Explanation, "Matching denominators gives $2k =") {
			t.Fatalf("false 2k = target_den claim in:\n%s", p.Explanation)
		}
		wantSub := fmt.Sprintf(`$\frac{%d}{%d} - \frac{%d}{%d} = \frac{%d}{%d}$`, tS, cm, hS, cm, diffN, cm)
		if !strings.Contains(p.Explanation, wantSub) {
			t.Fatalf("missing subtraction equation %q in:\n%s", wantSub, p.Explanation)
		}
		if k%2 == 0 {
			evenK++
		} else {
			oddK++
		}
		wantClose := fmt.Sprintf(`$k = %d$`, k)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing %q in:\n%s", wantClose, p.Explanation)
		}
	}
	if oddK == 0 || evenK == 0 {
		t.Fatalf("incomplete parity coverage: odd=%d even=%d", oddK, evenK)
	}
}

func TestFracSubWholeWorkedSolutionRewritesWholeOverDenominator(t *testing.T) {
	reg, router := newFractionsSolutionHarness(t)
	re := regexp.MustCompile(`Subtract:\s*\$(\d+)\s*-\s*\\frac\{(\d+)\}\{(\d+)\}\$`)
	var redCount, irrCount, wGt1 int

	for i := 0; i < 150; i++ {
		diff := float64(i%6) / 5.0
		p, err := reg.GenerateContext("frac.sub.whole", generator.GeneratorContext{Difficulty: diff, Seed: int64(4200 + i)})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		w, a, b := mustAtoi(t, m[1]), mustAtoi(t, m[2]), mustAtoi(t, m[3])
		if w > 1 {
			wGt1++
		}
		wholeNum := w * b
		rawNum := wholeNum - a
		g := indepGCD(rawNum, b)
		rn, rd := rawNum/g, b/g
		want := fmt.Sprintf("%d/%d", rn, rd)
		assertNumericGrade(t, router, "frac.sub.whole", p.Answer, want, fmt.Sprintf("%d/%d", rn+1, rd))

		if strings.Contains(p.Explanation, "whose numerator and denominator are equal") {
			t.Fatalf("false whole-number definition in:\n%s", p.Explanation)
		}
		wantRewrite := fmt.Sprintf(`$\frac{%d}{%d}$`, wholeNum, b)
		if !strings.Contains(p.Explanation, wantRewrite) {
			t.Fatalf("missing whole-number rewrite %q in:\n%s", wantRewrite, p.Explanation)
		}
		wantSub := fmt.Sprintf("%d − %d = %d", wholeNum, a, rawNum)
		if !strings.Contains(p.Explanation, wantSub) {
			t.Fatalf("missing numerator subtraction %q in:\n%s", wantSub, p.Explanation)
		}
		if g > 1 {
			redCount++
			if !strings.Contains(p.Explanation, fmt.Sprintf("common factor %d", g)) {
				t.Fatalf("missing reduction factor %d in:\n%s", g, p.Explanation)
			}
		} else {
			irrCount++
		}
		wantClose := fmt.Sprintf(`So the difference is $\frac{%d}{%d}$.`, rn, rd)
		if !strings.Contains(p.Explanation, wantClose) {
			t.Fatalf("missing closing %q in:\n%s", wantClose, p.Explanation)
		}
	}
	if redCount == 0 || irrCount == 0 || wGt1 == 0 {
		t.Fatalf("incomplete coverage: red=%d irr=%d wGt1=%d", redCount, irrCount, wGt1)
	}
}
