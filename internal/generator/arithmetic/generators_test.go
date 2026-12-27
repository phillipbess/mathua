package arithmetic

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func fuzzGen(t *testing.T, gen generator.Generator) {
	t.Helper()
	for i := 0; i < 100; i++ {
		d := rand.Float64()
		p := gen.Generate(generator.GeneratorContext{Difficulty: d})
		if p.Question == "" || p.Answer == "" || p.Explanation == "" {
			t.Errorf("empty field at difficulty=%.2f: q=%q a=%q e=%q", d, p.Question, p.Answer, p.Explanation)
		}
	}
}

func TestAddGen(t *testing.T)        { fuzzGen(t, &addGen{}) }
func TestAddWordGen(t *testing.T)    { fuzzGen(t, &addWordGen{}) }
func TestSubGen(t *testing.T)        { fuzzGen(t, &subGen{}) }
func TestSubBorrowGen(t *testing.T)  { fuzzGen(t, &subBorrowGen{}) }
func TestSubWordGen(t *testing.T)    { fuzzGen(t, &subWordGen{}) }
func TestPlaceValueGen(t *testing.T) { fuzzGen(t, &placeValueGen{}) }

// The stem used to ask for "the value of the digit in the tens place" of 87,
// which reads as 8 and expected 80. It now names the digit and asks for its
// value, so the question has one reading. It also never names a digit that the
// number does not have, which the old draw could do: "the digit 0 is in the
// tens place of 7".
func TestPlaceValueNamesTheDigitItAsksAbout(t *testing.T) {
	for _, label := range []string{"tens", "hundreds", "thousands"} {
		gen := &placeValueGen{max: 9999, label: label}
		for i := 0; i < 200; i++ {
			p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
			digit := p.Facts["digit"]
			if digit == "0" {
				t.Fatalf("%s: named digit 0 in %q", label, p.Question)
			}
			want := "the digit " + digit + " is in the " + label + " place"
			if !strings.Contains(p.Question, want) {
				t.Fatalf("%s: question %q does not contain %q", label, p.Question, want)
			}
			if p.Answer != p.Facts["value"] {
				t.Fatalf("%s: answer %q is not the value %q", label, p.Answer, p.Facts["value"])
			}
			if !strings.HasSuffix(p.Question, "?") {
				t.Fatalf("%s: question %q lost its question mark", label, p.Question)
			}
		}
	}
}
func TestGrade4WorkedRoundingTargets(t *testing.T) {
	for _, n := range []int{4320, 4680, 4500, 24500, 24680, 49950, 49962, 545000, 548260} {
		if !grade4WorkedRoundingTarget(n) {
			t.Errorf("taught rounding value %d could appear in practice", n)
		}
	}
	for _, n := range []int{4499, 4501, 24501, 49949, 49951, 49961, 49963, 546000} {
		if grade4WorkedRoundingTarget(n) {
			t.Errorf("nearby independent value %d excluded", n)
		}
	}
}

func TestRoundGen(t *testing.T)           { fuzzGen(t, &roundGen{}) }
func TestMultConceptGen(t *testing.T)     { fuzzGen(t, &multConceptGen{}) }
func TestMultByGen(t *testing.T)          { fuzzGen(t, &multByGen{}) }
func TestMultTablesGen(t *testing.T)      { fuzzGen(t, &multTablesGen{}) }
func TestMultGen(t *testing.T)            { fuzzGen(t, &multGen{}) }
func TestMultWordGen(t *testing.T)        { fuzzGen(t, &multWordGen{}) }
func TestDivConceptGen(t *testing.T)      { fuzzGen(t, &divConceptGen{}) }
func TestDivBasicGen(t *testing.T)        { fuzzGen(t, &divBasicGen{}) }
func TestDivRemainderGen(t *testing.T)    { fuzzGen(t, &divRemainderGen{}) }
func TestDivLongGen(t *testing.T)         { fuzzGen(t, &divLongGen{}) }
func TestDivWordGen(t *testing.T)         { fuzzGen(t, &divWordGen{}) }
func TestFactorFindGen(t *testing.T)      { fuzzGen(t, &factorFindGen{}) }
func TestPrimeGen(t *testing.T)           { fuzzGen(t, &primeGen{}) }
func TestPrimeFactGen(t *testing.T)       { fuzzGen(t, &primeFactGen{}) }
func TestGcfGen(t *testing.T)             { fuzzGen(t, &gcfGen{}) }
func TestLcmGen(t *testing.T)             { fuzzGen(t, &lcmGen{}) }
func TestCompositeGen(t *testing.T)       { fuzzGen(t, &compositeGen{}) }
func TestExpConceptGen(t *testing.T)      { fuzzGen(t, &expConceptGen{}) }
func TestExpEvalGen(t *testing.T)         { fuzzGen(t, &expEvalGen{}) }
func TestExpProductRuleGen(t *testing.T)  { fuzzGen(t, &expProductRuleGen{}) }
func TestExpQuotientRuleGen(t *testing.T) { fuzzGen(t, &expQuotientRuleGen{}) }
func TestExpPowerRuleGen(t *testing.T)    { fuzzGen(t, &expPowerRuleGen{}) }
func TestSqrtPerfectGen(t *testing.T)     { fuzzGen(t, &sqrtPerfectGen{}) }
func TestSqrtSimplifyGen(t *testing.T)    { fuzzGen(t, &sqrtSimplifyGen{}) }
func TestNegNumberLineGen(t *testing.T)   { fuzzGen(t, &negNumberLineGen{}) }
func TestNegAddSubGen(t *testing.T)       { fuzzGen(t, &negAddSubGen{}) }
func TestNegMultDivGen(t *testing.T)      { fuzzGen(t, &negMultDivGen{}) }
func TestOrderOpsGen(t *testing.T)        { fuzzGen(t, &orderOpsGen{}) }
func TestDecIntroGen(t *testing.T)        { fuzzGen(t, &decIntroGen{}) }

var decZeroTenthsRe = regexp.MustCompile(`Write \d+\.0 as a mixed number\.`)
var decZeroNumerRe = regexp.MustCompile(`\\frac\{0\}\{`)

// A mixed number needs a real fractional part: tenths == 0 produced
// "Write 2.0 as a mixed number" with answer "2 0/10" (degenerate).
func TestDecIntroGen_NonzeroTenths(t *testing.T) {
	g := &decIntroGen{}
	for i := 0; i < 500; i++ {
		d := rand.Float64()
		p := g.Generate(generator.GeneratorContext{Difficulty: d})
		if decZeroTenthsRe.MatchString(p.Question) {
			t.Fatalf("degenerate zero-tenths question at difficulty=%.2f: %q", d, p.Question)
		}
		if decZeroNumerRe.MatchString(p.Explanation) {
			t.Fatalf("zero-numerator fraction in explanation at difficulty=%.2f: %q", d, p.Explanation)
		}
	}
}

func TestFuzz(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range reg.Concepts() {
		gen, _ := reg.Get(id)
		t.Run(id, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				d := rand.Float64()
				p := gen.Generate(generator.GeneratorContext{Difficulty: d})
				if p.Question == "" || p.Answer == "" || p.Explanation == "" {
					t.Fatalf("empty field at difficulty=%.2f for %s: q=%q a=%q", d, id, p.Question, p.Answer)
				}
			}
		})
	}
}

// The question used to ask for "Q R" and grade it with a regex, so a learner on
// a phone keypad could not type the letter and the report arrived with an empty
// answer. The answer is now the remainder alone, which has to stay a single
// integer below the divisor.
func TestRemainderAnswerIsTheRemainder(t *testing.T) {
	g := &divRemainderGen{}
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), Seed: rand.Int63()})
		if !strings.Contains(p.Question, "remainder") {
			t.Fatalf("question does not ask for a remainder: %q", p.Question)
		}
		if !regexp.MustCompile(`^\d+$`).MatchString(p.Answer) {
			t.Fatalf("answer %q is not a bare integer", p.Answer)
		}
		divisor, _ := strconv.Atoi(p.Facts["divisor"])
		dividend, _ := strconv.Atoi(p.Facts["dividend"])
		quotient, _ := strconv.Atoi(p.Facts["quotient"])
		remainder, _ := strconv.Atoi(p.Answer)
		if remainder >= divisor || remainder < 1 {
			t.Fatalf("remainder %d out of range for divisor %d", remainder, divisor)
		}
		if divisor*quotient+remainder != dividend {
			t.Fatalf("%d x %d + %d != %d", divisor, quotient, remainder, dividend)
		}
	}
}

// The answer must be fully simplified and must round-trip through the grader.
// sqrt(100) used to be served as "5 sqrt(4)", and 10 was rejected.
func TestSqrtSimplifyAnswerIsFullySimplified(t *testing.T) {
	gen := &sqrtSimplifyGen{}
	nRe := regexp.MustCompile(`\\sqrt\{(\d+)\}`)
	for i := 0; i < 200; i++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		m := nRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("question prints no radicand: %q", p.Question)
		}
		n, _ := strconv.Atoi(m[1])
		coef, rad, ok := sqrtParts(p.Answer)
		if !ok {
			t.Fatalf("answer %q is not a coefficient and a radical", p.Answer)
		}
		if coef*coef*rad != n {
			t.Fatalf("answer %q does not equal sqrt(%d)", p.Answer, n)
		}
		for f := 2; f*f <= rad; f++ {
			if rad%(f*f) == 0 {
				t.Fatalf("answer %q leaves a square factor %d inside the radical", p.Answer, f*f)
			}
		}
		if got := gen.Grade(p.Answer, p.Answer); !got.Correct {
			t.Fatalf("answer %q does not grade as itself", p.Answer)
		}
	}
}

func TestSqrtSimplifyAcceptsTheFormsALearnerTypes(t *testing.T) {
	gen := &sqrtSimplifyGen{}
	for _, answer := range []string{"5 sqrt(2)", "5sqrt(2)", "5\u221a2", `5\sqrt{2}`, " sqrt(2) "} {
		expected := "5 sqrt(2)"
		if strings.Contains(answer, "sqrt") && !strings.Contains(answer, "5") {
			expected = "sqrt(2)"
		}
		if got := gen.Grade(expected, answer); !got.Correct {
			t.Errorf("grade(%q, %q) = incorrect", expected, answer)
		}
	}
	if got := gen.Grade("5 sqrt(2)", "5 sqrt(3)"); got.Correct {
		t.Error("a different radical graded correct")
	}
	if got := gen.Grade("5 sqrt(2)", "10"); got.Correct {
		t.Error("10 graded correct for 5 sqrt(2)")
	}
}

// TestSqrtSimplifyReadsTheRadicalMathliveWrites pins the transport shape. The
// math field writes an empty radical as sqrt(), so "3sqrt()2" reached the
// grader and was rejected as malformed (report 233).
func TestSqrtSimplifyReadsTheRadicalMathliveWrites(t *testing.T) {
	cases := map[string]bool{
		"3sqrt()2":   true,
		"3 sqrt(2)":  true,
		"3\\sqrt{2}": true,
		"3\u221a2":   true,
		"seventeen":  false,
	}
	for answer, want := range cases {
		coef, rad, ok := sqrtParts(answer)
		if ok != want {
			t.Fatalf("sqrtParts(%q) ok = %v, want %v", answer, ok, want)
		}
		if want && (coef != 3 || rad != 2) {
			t.Fatalf("sqrtParts(%q) = %d sqrt(%d), want 3 sqrt(2)", answer, coef, rad)
		}
	}
}

func TestAddDoubleSumsAreCorrect(t *testing.T) {
	for _, ensureCarry := range []bool{false, true} {
		gen := &addGen{minA: 10, maxA: 99, minB: 10, maxB: 99, ensureCarry: ensureCarry}
		pattern := regexp.MustCompile(`\\\((\d+) \+ (\d+) = \?\\\)`)
		for i := 0; i < 500; i++ {
			p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
			m := pattern.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("question does not match the addition form: %q", p.Question)
			}
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if want := strconv.Itoa(a + b); p.Answer != want {
				t.Fatalf("%d + %d answered %q, want %q", a, b, p.Answer, want)
			}
			if p.Facts["sum"] != p.Answer || p.Facts["a"] != m[1] || p.Facts["b"] != m[2] {
				t.Fatalf("facts disagree with the printed sum: %+v for %q", p.Facts, p.Question)
			}
		}
	}
}

func testIsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func TestCompositeProblemCountsComposites(t *testing.T) {
	pattern := regexp.MustCompile(`\((\w)\) (\d+)`)
	for i := 0; i < 200; i++ {
		p := compositeProblem()
		matches := pattern.FindAllStringSubmatch(p.Question, -1)
		if len(matches) != 8 {
			t.Fatalf("expected eight candidates, got %d in %q", len(matches), p.Question)
		}
		composites := 0
		for _, m := range matches {
			n, _ := strconv.Atoi(m[2])
			if !testIsPrime(n) {
				composites++
			}
		}
		if want := strconv.Itoa(composites); p.Answer != want {
			t.Fatalf("question %q answered %q, but %d listed numbers are composite", p.Question, p.Answer, composites)
		}
		if p.Facts["count"] != p.Answer {
			t.Fatalf("count fact %q disagrees with answer %q", p.Facts["count"], p.Answer)
		}
	}
}

func TestDivisibilityHidesTheMissingDigit(t *testing.T) {
	gen := &arithBridgeGen{kind: "divisibility"}
	pattern := regexp.MustCompile(`The three-digit number (\d)_(\d) is divisible by 9`)
	for i := 0; i < 200; i++ {
		p := gen.Generate(generator.GeneratorContext{KPOrdinal: 2})
		m := pattern.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("question does not show one missing digit: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		c, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(p.Answer)
		if (a+d+c)%9 != 0 {
			t.Fatalf("a=%d d=%d c=%d is not divisible by 9", a, d, c)
		}
	}
}

func TestNegNumberLineHasEnoughVariety(t *testing.T) {
	g := &negNumberLineGen{}
	seen := map[string]struct{}{}
	for i := 0; i < 300; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.4})
		if p.Answer == "0" {
			t.Fatalf("opposite of zero served: %q", p.Question)
		}
		seen[p.Question] = struct{}{}
	}
	if len(seen) < 8 {
		t.Fatalf("only %d distinct prompts at difficulty 0.4, want at least 8", len(seen))
	}
}

func TestGrade4WallProducts(t *testing.T) {
	for width := 10; width <= 99; width++ {
		for rows := 2; rows <= 9; rows++ {
			p := MultiplicationProblem(width, rows)
			blue, amber := 0, 0
			for i := 0; i < rows; i++ {
				blue += width - width%10
				amber += width % 10
			}
			expected := strconv.Itoa(blue + amber)
			if p.Answer != expected || p.Facts["total"] != expected || p.Facts["a"] != strconv.Itoa(width) || p.Facts["b"] != strconv.Itoa(rows) {
				t.Fatalf("%d rows of %d: got %+v, want %d blue and %d amber", rows, width, p, blue, amber)
			}
		}
	}
}

// Check the four existing generators through the registry so the explanation,
// facts and served difficulty take the same path as the actual starting check.
func TestGrade4PlacementOperands(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	const goal = "arith.mult.double"
	reg := generator.NewRegistry()
	Register(reg)
	for _, tc := range []struct {
		id, left, right        string
		difficulty             float64
		minA, maxA, minB, maxB int
	}{
		{"arith.mult.concept", "groups", "per_group", 0.3, 2, 4, 3, 6},
		{"arith.mult.concept", "groups", "per_group", 0.6, 5, 8, 6, 9},
		{"arith.mult.2_5_10", "factor", "n", 0.3, 2, 10, 2, 6},
		{"arith.mult.2_5_10", "factor", "n", 0.6, 5, 5, 7, 12},
		{"arith.mult.tables", "a", "b", 0.3, 3, 6, 3, 6},
		{"arith.mult.tables", "a", "b", 0.6, 6, 12, 7, 12},
		{goal, "a", "b", 0.3, 21, 22, 2, 5},
		{goal, "a", "b", 0.6, 25, 27, 7, 9},
	} {
		ctx := generator.GeneratorContext{Difficulty: tc.difficulty, PlacementGoal: goal}
		for i := 0; i < 200; i++ {
			p, err := reg.GenerateContext(tc.id, ctx)
			if err != nil {
				t.Fatal(err)
			}
			a, _ := strconv.Atoi(p.Facts[tc.left])
			b, _ := strconv.Atoi(p.Facts[tc.right])
			if a < tc.minA || a > tc.maxA || b < tc.minB || b > tc.maxB ||
				(tc.left == "factor" && a != 2 && a != 5 && a != 10) {
				t.Fatalf("%s at %g gave %s", tc.id, tc.difficulty, p.Question)
			}
			total := 0
			for j := 0; j < b; j++ {
				total += a
			}
			if p.Answer != strconv.Itoa(total) || p.Facts["total"] != p.Answer || p.Difficulty == nil || *p.Difficulty != ctx.Difficulty {
				t.Fatalf("inconsistent generated problem %+v", p)
			}
		}
	}
}

func TestGrade4PlacementScope(t *testing.T) {
	ctx := generator.GeneratorContext{Difficulty: 0.6, PlacementGoal: "arith.mult.double"}
	t.Setenv("MATHUA_GRADE4", "0")
	if lanternPlacement(ctx) {
		t.Fatal("ordinary diagnostic opted into family selection")
	}
	t.Setenv("MATHUA_GRADE4", "1")
	if !lanternPlacement(ctx) {
		t.Fatal("missing family scope")
	}
	for _, target := range []string{"", "arith.mult.tables", "arith.add.double"} {
		ctx.PlacementGoal = target
		if lanternPlacement(ctx) {
			t.Fatalf("unrelated goal %q used family multiplication", target)
		}
	}
}

func TestGrade4PlacementAddDoubleNoCarry(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	Register(reg)
	pattern := regexp.MustCompile(`\$(\d+) \+ (\d+) = \?\$`)

	for _, tc := range []struct {
		difficulty     float64
		minSum, maxSum int
		minTensSum     int
		maxTensSum     int
		minOnesSum     int
		maxOnesSum     int
	}{
		{0.3, 22, 56, 2, 5, 2, 6},
		{0.6, 66, 99, 6, 9, 6, 9},
	} {
		ctx := generator.GeneratorContext{Difficulty: tc.difficulty, PlacementGoal: "arith.mult.double"}
		seen := make(map[[2]int]bool)
		for i := 0; i < 500; i++ {
			p, err := reg.GenerateContext("arith.add.double", ctx)
			if err != nil {
				t.Fatal(err)
			}
			m := pattern.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected question form: %q", p.Question)
			}
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if a < 10 || a > 99 || b < 10 || b > 99 {
				t.Fatalf("difficulty %g drew non-double-digit addends: %s", tc.difficulty, p.Question)
			}
			onesA, onesB := a%10, b%10
			tensA, tensB := a/10, b/10
			if onesA == 0 || onesB == 0 {
				t.Fatalf("difficulty %g drew trivial ones digit: %s", tc.difficulty, p.Question)
			}
			if onesA+onesB >= 10 || tensA+tensB >= 10 {
				t.Fatalf("difficulty %g required regrouping in arith.add.double: %s", tc.difficulty, p.Question)
			}
			sum := a + b
			if sum < tc.minSum || sum > tc.maxSum ||
				tensA+tensB < tc.minTensSum || tensA+tensB > tc.maxTensSum ||
				onesA+onesB < tc.minOnesSum || onesA+onesB > tc.maxOnesSum {
				t.Fatalf("difficulty %g out of tier bounds: %s (sum %d)", tc.difficulty, p.Question, sum)
			}
			if p.Answer != strconv.Itoa(sum) ||
				p.Facts["a"] != strconv.Itoa(a) ||
				p.Facts["b"] != strconv.Itoa(b) ||
				p.Facts["sum"] != strconv.Itoa(sum) ||
				p.Facts["ones_a"] != strconv.Itoa(onesA) ||
				p.Facts["ones_b"] != strconv.Itoa(onesB) ||
				p.Difficulty == nil || *p.Difficulty != ctx.Difficulty {
				t.Fatalf("inconsistent problem metadata: %+v", p)
			}
			seen[[2]int{a, b}] = true
		}
		if len(seen) < 50 {
			t.Fatalf("difficulty %g lacked variety: only %d distinct pairs in 500 draws", tc.difficulty, len(seen))
		}
	}
}

func TestGrade4PlacementAddDoublePreservesOtherPaths(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	pattern := regexp.MustCompile(`\$(\d+) \+ (\d+) = \?\$`)
	parseAdd := func(t *testing.T, id string, ctx generator.GeneratorContext) (int, int) {
		t.Helper()
		p, err := reg.GenerateContext(id, ctx)
		if err != nil {
			t.Fatal(err)
		}
		m := pattern.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s unexpected question: %q", id, p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if p.Answer != strconv.Itoa(a+b) {
			t.Fatalf("%s wrong answer %q for %d + %d", id, p.Answer, a, b)
		}
		return a, b
	}

	// Family multiplication placement still keeps arith.add.carry carrying,
	// and keeps single/triple addition in their original digit ranges.
	t.Setenv("MATHUA_GRADE4", "1")
	for _, diff := range []float64{0.3, 0.6} {
		ctx := generator.GeneratorContext{Difficulty: diff, PlacementGoal: "arith.mult.double"}
		for i := 0; i < 200; i++ {
			a, b := parseAdd(t, "arith.add.carry", ctx)
			if a < 10 || a > 99 || b < 10 || b > 99 || (a%10)+(b%10) < 10 {
				t.Fatalf("arith.add.carry at %g lost ones carry: %d + %d", diff, a, b)
			}
			sa, sb := parseAdd(t, "arith.add.single", ctx)
			if sa < 1 || sa > 9 || sb < 1 || sb > 9 {
				t.Fatalf("arith.add.single out of range: %d + %d", sa, sb)
			}
			ta, tb := parseAdd(t, "arith.add.triple", ctx)
			if ta < 100 || ta > 999 || tb < 100 || tb > 999 {
				t.Fatalf("arith.add.triple out of range: %d + %d", ta, tb)
			}
		}
	}

	// Unrelated placement goals, practice/quiz (empty goal) and flag-off keep full native range (including carries).
	for _, tc := range []struct {
		name string
		flag string
		goal string
	}{
		{"flag_off", "0", "arith.mult.double"},
		{"practice_or_quiz", "1", ""},
		{"other_goal_tables", "1", "arith.mult.tables"},
		{"other_goal_add_double", "1", "arith.add.double"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MATHUA_GRADE4", tc.flag)
			ctx := generator.GeneratorContext{Difficulty: 0.6, PlacementGoal: tc.goal}
			carries := 0
			for i := 0; i < 300; i++ {
				a, b := parseAdd(t, "arith.add.double", ctx)
				if a < 10 || a > 99 || b < 10 || b > 99 {
					t.Fatalf("%s out of range: %d + %d", tc.name, a, b)
				}
				if (a%10)+(b%10) >= 10 || (a/10)+(b/10) >= 10 {
					carries++
				}
			}
			if carries == 0 {
				t.Fatalf("%s unexpectedly suppressed carries in ordinary arith.add.double", tc.name)
			}
		})
	}
}

func TestGrade4DivConceptDualMeanings(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)

	t.Run("flag_on_kp1_partitive", func(t *testing.T) {
		seenKind := map[string]int{}
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{KPOrdinal: 1, Grade4: true})
			if err != nil {
				t.Fatal(err)
			}
			total, _ := strconv.Atoi(p.Facts["total"])
			groups, _ := strconv.Atoi(p.Facts["groups"])
			per, _ := strconv.Atoi(p.Facts["per_group"])
			if groups == per || groups*per != total {
				t.Fatalf("unexpected factors for sharing: %+v", p.Facts)
			}
			seenKind[p.Facts["kind"]]++
			if p.Facts["kind"] == "unit" {
				want := strconv.Itoa(per) + " lights per row"
				if p.Answer != want || !strings.Contains(p.Question, "\n\nA) ") {
					t.Fatalf("KP1 unit item mismatch: ans=%q want=%q q=%q", p.Answer, want, p.Question)
				}
			} else {
				if p.Answer != strconv.Itoa(per) {
					t.Fatalf("KP1 sharing answer=%q want per_group=%d (%s)", p.Answer, per, p.Question)
				}
				if !strings.Contains(p.Question, "How many lights are in each row?") || p.Facts["unit"] != "lights per row" || !strings.Contains(p.Explanation, "lights per row") {
					t.Fatalf("KP1 missing sharing wording or unit: q=%q exp=%q facts=%+v", p.Question, p.Explanation, p.Facts)
				}
			}
		}
		if seenKind["numeric"] == 0 || seenKind["unit"] == 0 {
			t.Fatalf("KP1 must mix numeric and unit-discrimination items: %+v", seenKind)
		}
	})

	t.Run("flag_on_kp2_quotitive", func(t *testing.T) {
		seenKind := map[string]int{}
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{KPOrdinal: 2, Grade4: true})
			if err != nil {
				t.Fatal(err)
			}
			total, _ := strconv.Atoi(p.Facts["total"])
			groups, _ := strconv.Atoi(p.Facts["groups"])
			per, _ := strconv.Atoi(p.Facts["per_group"])
			if groups == per || groups*per != total {
				t.Fatalf("unexpected factors for grouping: %+v", p.Facts)
			}
			seenKind[p.Facts["kind"]]++
			if p.Facts["kind"] == "unit" {
				want := strconv.Itoa(groups) + " rows of lights"
				if p.Answer != want || !strings.Contains(p.Question, "\n\nA) ") {
					t.Fatalf("KP2 unit item mismatch: ans=%q want=%q q=%q", p.Answer, want, p.Question)
				}
			} else {
				if p.Answer != strconv.Itoa(groups) {
					t.Fatalf("KP2 grouping answer=%q want groups=%d (%s)", p.Answer, groups, p.Question)
				}
				if !strings.Contains(p.Question, "How many rows do we need?") || p.Facts["unit"] != "rows" || !strings.Contains(p.Explanation, "rows") {
					t.Fatalf("KP2 missing grouping wording or unit: q=%q exp=%q facts=%+v", p.Question, p.Explanation, p.Facts)
				}
			}
		}
		if seenKind["numeric"] == 0 || seenKind["unit"] == 0 {
			t.Fatalf("KP2 must mix numeric and unit-discrimination items: %+v", seenKind)
		}
	})

	t.Run("flag_on_mixed_serves_both", func(t *testing.T) {
		seen := map[string]int{}
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{Difficulty: 0.5, Grade4: true})
			if err != nil {
				t.Fatal(err)
			}
			seen[p.Facts["meaning"]]++
		}
		if seen["sharing"] == 0 || seen["grouping"] == 0 {
			t.Fatalf("mixed quiz must sample both meanings, got %+v", seen)
		}
	})

	t.Run("flag_off_preserves_upstream", func(t *testing.T) {
		for i := 0; i < 50; i++ {
			p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{KPOrdinal: 2, Grade4: false})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(p.Question, "You split them into") {
				t.Fatalf("flag-off altered upstream divConceptGen: %q", p.Question)
			}
		}
	})
}

func TestGrade4SevenReturnsArithmetic(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetGrade4(true)

	// 1. arith.add.carry: explicit second trade through 100 and exclude worked 44+88.
	sawOver100 := false
	for i := 0; i < 160; i++ {
		p, err := reg.GenerateContext("arith.add.carry", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(3100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "44 + 88") || strings.Contains(p.Question, "88 + 44") {
			t.Fatalf("arith.add.carry echoed worked 44+88: %q", p.Question)
		}
		if strings.Contains(p.Explanation, "trade 10 tens for 1 hundred and") {
			t.Fatalf("arith.add.carry still uses value-changing trade wording: %q", p.Explanation)
		}
		sum, _ := strconv.Atoi(p.Answer)
		if sum >= 100 {
			sawOver100 = true
			if !strings.Contains(p.Explanation, "Trade 10 tens for 1 hundred") {
				t.Fatalf("arith.add.carry sum>=100 missing explicit tens-to-hundred trade: %q", p.Explanation)
			}
		}
	}
	if !sawOver100 {
		t.Fatalf("arith.add.carry never generated sum>=100 in 160 draws")
	}

	// 2. arith.add.four_digit: strict 3-KP isolation (KP 1 exact sums, KP 2 trade counts, KP 3 rounded hundreds estimate).
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(3200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p1.Question, "What is ") {
			t.Fatalf("four_digit KP 1 leaked non-sum prompt: %q", p1.Question)
		}
		if sum, _ := strconv.Atoi(p1.Answer); sum >= 10000 && !strings.Contains(p1.Explanation, "1 ten-thousand") {
			t.Fatalf("four_digit sum>=10000 missing ten-thousand trade wording: %q", p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(3300 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "require a trade") {
			t.Fatalf("four_digit KP 2 leaked non-trade-count prompt: %q", p2.Question)
		}

		p3, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(3400 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p3.Question, "Round each number to the nearest hundred") {
			t.Fatalf("four_digit KP 3 leaked non-estimate prompt: %q", p3.Question)
		}
		est, err := strconv.Atoi(p3.Answer)
		if err != nil || est%100 != 0 {
			t.Fatalf("four_digit KP 3 estimate not multiple of 100: ans=%q q=%q", p3.Answer, p3.Question)
		}
	}

	// 3. arith.div.partial_quotients: KP 3 stays strictly on intermediate leftover (never switching to group count).
	for i := 0; i < 60; i++ {
		p3, err := reg.GenerateContext("arith.div.partial_quotients", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(3500 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p3.Question, "How much is left to divide?") {
			t.Fatalf("partial_quotients KP 3 switched unknown away from leftover: %q", p3.Question)
		}
	}

	// 4. arith.mult.tables: never emits ungrammatical "1 groups of".
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("arith.mult.tables", generator.GeneratorContext{Difficulty: 0.2, Seed: int64(3600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Explanation, "1 groups of") {
			t.Fatalf("mult.tables emitted ungrammatical singular plural: %q", p.Explanation)
		}
	}
}

// Check the explanation directly so a random draw cannot miss an equal pair.
func TestGrade4CountOnOrderAndDoubles(t *testing.T) {
	for a := 1; a <= 9; a++ {
		for b := 1; b <= 9; b++ {
			text := strings.ToLower(grade4AddExplanation(a, b))
			if a == b && (strings.Contains(text, "larger") || strings.Contains(text, "smaller")) {
				t.Errorf("%d + %d has no larger or smaller addend: %q", a, b, text)
			}
			if a+b >= 10 {
				continue
			}
			big, small := strconv.Itoa(max(a, b)), strconv.Itoa(min(a, b))
			if !strings.Contains(text, big+" + "+small+" = "+strconv.Itoa(a+b)) ||
				!strings.Contains(text, "count on "+small) {
				t.Errorf("%d + %d needs a matching count-on and sum: %q", a, b, text)
			}
			if a != b && !strings.Contains(text, "larger number "+big) {
				t.Errorf("%d + %d must start with the larger addend: %q", a, b, text)
			}
		}
	}
}
