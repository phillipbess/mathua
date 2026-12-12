package fractions

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newTier2Registry(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func isExactHalfInteger(r *big.Rat) bool {
	twice := new(big.Rat).Mul(r, big.NewRat(2, 1))
	if !twice.IsInt() {
		return false
	}
	num := new(big.Int).Abs(twice.Num())
	return new(big.Int).Mod(num, big.NewInt(2)).Cmp(big.NewInt(1)) == 0
}

func nearestIntFromNonTie(t *testing.T, r *big.Rat) int {
	t.Helper()
	if isExactHalfInteger(r) {
		t.Fatalf("rational %s is an exact half-integer tie", r.RatString())
	}
	if r.Sign() < 0 {
		t.Fatalf("expected non-negative rational, got %s", r.RatString())
	}
	shifted := new(big.Rat).Add(r, big.NewRat(1, 2))
	q := new(big.Int).Quo(shifted.Num(), shifted.Denom())
	return int(q.Int64())
}

func floorRat(r *big.Rat) int {
	q := new(big.Int).Quo(r.Num(), r.Denom())
	return int(q.Int64())
}

func assertGradeAcceptsAndRejects(t *testing.T, router *grader.Router, label, expected, good, bad string) {
	t.Helper()
	if res := router.Grade(grader.GradingNumeric, expected, good); !res.Correct {
		t.Fatalf("%s: expected=%q rejected valid learner answer %q (%s)", label, expected, good, res.Feedback)
	}
	if res := router.Grade(grader.GradingNumeric, expected, bad); res.Correct {
		t.Fatalf("%s: expected=%q accepted wrong learner answer %q", label, expected, bad)
	}
}

func TestFracCompareFormsKP3StrictlyPositive(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`By how many hundredths is (\d+)/(\d+) greater than 0\.(\d{2})\?`)
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("frac.compare.forms", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(3000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		a := mustAtoi(t, m[1])
		b := mustAtoi(t, m[2])
		d := mustAtoi(t, m[3])
		diff := new(big.Rat).Sub(big.NewRat(int64(a), int64(b)), big.NewRat(int64(d), 100))
		if diff.Sign() <= 0 {
			t.Fatalf("prompt asks how much greater %d/%d is than 0.%02d, but difference is %s", a, b, d, diff.RatString())
		}
		hundredths := new(big.Rat).Mul(diff, big.NewRat(100, 1))
		if !hundredths.IsInt() {
			t.Fatalf("difference %s is not an integer number of hundredths", diff.RatString())
		}
		want := int(hundredths.Num().Int64())
		wantStr := strconv.Itoa(want)
		if p.Answer != wantStr {
			t.Fatalf("%q: got answer %q, want %q", p.Question, p.Answer, wantStr)
		}
		if strings.Contains(p.Explanation, "-") {
			t.Fatalf("explanation contains negative sign for positive difference: %q", p.Explanation)
		}
		assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, wantStr, strconv.Itoa(-want))
	}
}

func TestFracAddWordNeverExceedsOneWholePizza(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`You eat \$\\frac\{(\d+)\}\{(\d+)\}\$ of a pizza\. Your friend eats \$\\frac\{(\d+)\}\{(\d+)\}\$\.`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}
	for _, diff := range diffs {
		for i := 0; i < 80; i++ {
			p, err := reg.GenerateContext("frac.add.word", generator.GeneratorContext{
				Difficulty: diff,
				Seed:       int64(4000 + i),
			})
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected prompt: %q", p.Question)
			}
			aNum := mustAtoi(t, m[1])
			aDen := mustAtoi(t, m[2])
			bNum := mustAtoi(t, m[3])
			bDen := mustAtoi(t, m[4])
			sum := new(big.Rat).Add(big.NewRat(int64(aNum), int64(aDen)), big.NewRat(int64(bNum), int64(bDen)))
			if sum.Cmp(big.NewRat(1, 1)) > 0 {
				t.Fatalf("pizza sum %d/%d + %d/%d = %s exceeds one whole pizza", aNum, aDen, bNum, bDen, sum.RatString())
			}
			want := fmt.Sprintf("%s/%s", sum.Num().String(), sum.Denom().String())
			if p.Answer != want {
				t.Fatalf("%q: got answer %q, want %q", p.Question, p.Answer, want)
			}
			if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
				t.Fatalf("unresolved placeholders %v in %q", left, p.Explanation)
			}
			wantTex := fmt.Sprintf(`\frac{%s}{%s}`, sum.Num().String(), sum.Denom().String())
			if !strings.Contains(p.Explanation, wantTex) {
				t.Fatalf("rendered solution missing reduced answer %q: %q", wantTex, p.Explanation)
			}
			bad := fmt.Sprintf("%d/%s", sum.Num().Int64()+1, sum.Denom().String())
			assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, want, bad)
		}
	}
}

func TestFracEstimateSumExcludesHalfIntegerTies(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`Estimate (\d+)/(\d+) \+ (\d+)/(\d+) by rounding to the nearest whole number\.`)
	for _, kp := range []int{1, 3} {
		for i := 0; i < 300; i++ {
			p, err := reg.GenerateContext("frac.add.estimate_sum", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(5000 + i),
			})
			if err != nil {
				t.Fatalf("generate kp%d: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected prompt: %q", kp, p.Question)
			}
			sum := new(big.Rat).Add(
				big.NewRat(int64(mustAtoi(t, m[1])), int64(mustAtoi(t, m[2]))),
				big.NewRat(int64(mustAtoi(t, m[3])), int64(mustAtoi(t, m[4]))),
			)
			if isExactHalfInteger(sum) {
				t.Fatalf("kp%d drew exact half-integer tie: %q (sum = %s)", kp, p.Question, sum.RatString())
			}
			want := nearestIntFromNonTie(t, sum)
			wantStr := strconv.Itoa(want)
			if p.Answer != wantStr {
				t.Fatalf("kp%d %q: got %q, want %q", kp, p.Question, p.Answer, wantStr)
			}
			assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, wantStr, strconv.Itoa(want+1))
		}
	}
}

func TestFracEstimateProductKP3ExcludesHalfTie(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`Estimate (\d+)/(\d+) times (\d+)/(\d+) as a whole number\.`)
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("frac.mult.estimate_product", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(6000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		prod := new(big.Rat).Mul(
			big.NewRat(int64(mustAtoi(t, m[1])), int64(mustAtoi(t, m[2]))),
			big.NewRat(int64(mustAtoi(t, m[3])), int64(mustAtoi(t, m[4]))),
		)
		if isExactHalfInteger(prod) {
			t.Fatalf("drew exact 1/2 tie: %q (product = %s)", p.Question, prod.RatString())
		}
		want := nearestIntFromNonTie(t, prod)
		wantStr := strconv.Itoa(want)
		if p.Answer != wantStr {
			t.Fatalf("%q: got %q, want %q", p.Question, p.Answer, wantStr)
		}
		assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, wantStr, strconv.Itoa(want+2))
	}
}

func TestFracMixedEstimateKP1AndKP2ExcludeHalfIntegerTies(t *testing.T) {
	reg, router := newTier2Registry(t)
	reSum := regexp.MustCompile(`Estimate (\d+) (\d+)/(\d+) \+ (\d+) (\d+)/(\d+) as a whole number\.`)
	reDiff := regexp.MustCompile(`Estimate the absolute difference between (\d+) (\d+)/(\d+) and (\d+) (\d+)/(\d+) as a whole number\.`)
	for i := 0; i < 300; i++ {
		p1, err := reg.GenerateContext("frac.mixed.estimate", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 1, Seed: int64(7000 + i),
		})
		if err != nil {
			t.Fatalf("generate kp1: %v", err)
		}
		m1 := reSum.FindStringSubmatch(p1.Question)
		if m1 == nil {
			t.Fatalf("kp1 unexpected prompt: %q", p1.Question)
		}
		v1 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m1[1])), 1), big.NewRat(int64(mustAtoi(t, m1[2])), int64(mustAtoi(t, m1[3]))))
		v2 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m1[4])), 1), big.NewRat(int64(mustAtoi(t, m1[5])), int64(mustAtoi(t, m1[6]))))
		sum := new(big.Rat).Add(v1, v2)
		if isExactHalfInteger(sum) {
			t.Fatalf("kp1 drew exact half-integer tie: %q (sum = %s)", p1.Question, sum.RatString())
		}
		want1 := nearestIntFromNonTie(t, sum)
		if p1.Answer != strconv.Itoa(want1) {
			t.Fatalf("kp1 %q: got %q, want %d", p1.Question, p1.Answer, want1)
		}
		assertGradeAcceptsAndRejects(t, router, p1.Question, p1.Answer, strconv.Itoa(want1), strconv.Itoa(want1+1))

		p2, err := reg.GenerateContext("frac.mixed.estimate", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 2, Seed: int64(7500 + i),
		})
		if err != nil {
			t.Fatalf("generate kp2: %v", err)
		}
		m2 := reDiff.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 unexpected prompt: %q", p2.Question)
		}
		u1 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m2[1])), 1), big.NewRat(int64(mustAtoi(t, m2[2])), int64(mustAtoi(t, m2[3]))))
		u2 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m2[4])), 1), big.NewRat(int64(mustAtoi(t, m2[5])), int64(mustAtoi(t, m2[6]))))
		diff := new(big.Rat).Abs(new(big.Rat).Sub(u1, u2))
		if isExactHalfInteger(diff) {
			t.Fatalf("kp2 drew exact half-integer tie: %q (diff = %s)", p2.Question, diff.RatString())
		}
		want2 := nearestIntFromNonTie(t, diff)
		if p2.Answer != strconv.Itoa(want2) {
			t.Fatalf("kp2 %q: got %q, want %d", p2.Question, p2.Answer, want2)
		}
		assertGradeAcceptsAndRejects(t, router, p2.Question, p2.Answer, strconv.Itoa(want2), strconv.Itoa(want2+1))
	}
}

func TestFracDivMeasurementClarifiesCompletePieces(t *testing.T) {
	reg, router := newTier2Registry(t)
	reKP1 := regexp.MustCompile(`How many complete 1/(\d+) pieces fit into (\d+) (\d+)/(\d+)\?`)
	reKP2 := regexp.MustCompile(`How many complete 2/(\d+) pieces fit into (\d+) (\d+)/(\d+)\?`)
	rawGen := &w10Gen{kind: "div_measurement"}
	for i := 0; i < 200; i++ {
		p1, err := reg.GenerateContext("frac.div.measurement", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 1, Seed: int64(8000 + i),
		})
		if err != nil {
			t.Fatalf("generate kp1: %v", err)
		}
		m1 := reKP1.FindStringSubmatch(p1.Question)
		if m1 == nil {
			t.Fatalf("kp1 prompt missing complete-piece wording: %q", p1.Question)
		}
		c1, w1, a1, b1 := mustAtoi(t, m1[1]), mustAtoi(t, m1[2]), mustAtoi(t, m1[3]), mustAtoi(t, m1[4])
		qty1 := new(big.Rat).Add(big.NewRat(int64(w1), 1), big.NewRat(int64(a1), int64(b1)))
		want1 := floorRat(new(big.Rat).Quo(qty1, big.NewRat(1, int64(c1))))
		if p1.Answer != strconv.Itoa(want1) {
			t.Fatalf("kp1 %q: got %q, want %d", p1.Question, p1.Answer, want1)
		}
		if !strings.Contains(p1.Explanation, "complete pieces") {
			t.Fatalf("kp1 rendered explanation missing complete pieces: %q", p1.Explanation)
		}
		assertGradeAcceptsAndRejects(t, router, p1.Question, p1.Answer, strconv.Itoa(want1), strconv.Itoa(want1+1))

		p2, err := reg.GenerateContext("frac.div.measurement", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 2, Seed: int64(8500 + i),
		})
		if err != nil {
			t.Fatalf("generate kp2: %v", err)
		}
		m2 := reKP2.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 prompt missing complete-piece wording: %q", p2.Question)
		}
		c2, w2, a2, b2 := mustAtoi(t, m2[1]), mustAtoi(t, m2[2]), mustAtoi(t, m2[3]), mustAtoi(t, m2[4])
		if c2 < 3 {
			t.Fatalf("kp2 drew degenerate 2/%d piece size in %q", c2, p2.Question)
		}
		qty2 := new(big.Rat).Add(big.NewRat(int64(w2), 1), big.NewRat(int64(a2), int64(b2)))
		want2 := floorRat(new(big.Rat).Quo(qty2, big.NewRat(2, int64(c2))))
		if p2.Answer != strconv.Itoa(want2) {
			t.Fatalf("kp2 %q: got %q, want %d", p2.Question, p2.Answer, want2)
		}
		if !strings.Contains(p2.Explanation, "complete pieces") {
			t.Fatalf("kp2 rendered explanation missing complete pieces: %q", p2.Explanation)
		}
		assertGradeAcceptsAndRejects(t, router, p2.Question, p2.Answer, strconv.Itoa(want2), strconv.Itoa(want2+1))

		raw1 := rawGen.Generate(generatorContext(1))
		raw2 := rawGen.Generate(generatorContext(2))
		if !strings.Contains(raw1.Explanation, "complete pieces") || !strings.Contains(raw2.Explanation, "complete pieces") {
			t.Fatalf("Go fallback explanation missing complete pieces: kp1=%q kp2=%q", raw1.Explanation, raw2.Explanation)
		}
	}
}

func expectedCanonicalMixed(r *big.Rat) (string, string) {
	if r.IsInt() {
		s := r.Num().String()
		return s, s
	}
	q := new(big.Int).Quo(r.Num(), r.Denom())
	rem := new(big.Int).Rem(r.Num(), r.Denom())
	if q.Sign() == 0 {
		return fmt.Sprintf("%s/%s", rem.String(), r.Denom().String()),
			fmt.Sprintf(`$\frac{%s}{%s}$`, rem.String(), r.Denom().String())
	}
	return fmt.Sprintf("%s %s/%s", q.String(), rem.String(), r.Denom().String()),
		fmt.Sprintf(`$%s \frac{%s}{%s}$`, q.String(), rem.String(), r.Denom().String())
}

func TestFracMixedAddAndSubCanonicalReducedOutputs(t *testing.T) {
	reg, router := newTier2Registry(t)
	reQ := regexp.MustCompile(`(Add|Subtract) the mixed numbers \$(\d+) \\frac\{(\d+)\}\{(\d+)\} ([+-]) (\d+) \\frac\{(\d+)\}\{(\d+)\}\$\.`)
	reDiv := regexp.MustCompile(`(\d+) ÷ (\d+) is (\d+) with (\d+) left over\.`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}
	for _, cid := range []string{"frac.mixed.add", "frac.mixed.sub"} {
		for _, diff := range diffs {
			for i := 0; i < 80; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{
					Difficulty: diff,
					Seed:       int64(9000 + i),
				})
				if err != nil {
					t.Fatalf("%s generate: %v", cid, err)
				}
				m := reQ.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("%s unexpected prompt: %q", cid, p.Question)
				}
				v1 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m[2])), 1), big.NewRat(int64(mustAtoi(t, m[3])), int64(mustAtoi(t, m[4]))))
				v2 := new(big.Rat).Add(big.NewRat(int64(mustAtoi(t, m[6])), 1), big.NewRat(int64(mustAtoi(t, m[7])), int64(mustAtoi(t, m[8]))))
				var res *big.Rat
				if m[5] == "+" {
					res = new(big.Rat).Add(v1, v2)
				} else {
					res = new(big.Rat).Sub(v1, v2)
				}
				wantAns, wantTex := expectedCanonicalMixed(res)
				if p.Answer != wantAns {
					t.Fatalf("%s %q: got answer %q, want canonical %q", cid, p.Question, p.Answer, wantAns)
				}
				if strings.HasPrefix(p.Answer, "0 ") {
					t.Fatalf("%s emitted leading-zero mixed answer %q", cid, p.Answer)
				}
				if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
					t.Fatalf("%s unresolved placeholders %v in %q", cid, left, p.Explanation)
				}
				if strings.Contains(p.Explanation, `\frac{0}{`) || strings.Contains(p.Explanation, `$0 \frac{`) {
					t.Fatalf("%s rendered non-canonical mixed form in explanation: %q", cid, p.Explanation)
				}
				if strings.Contains(p.Explanation, "so + the tops") {
					t.Fatalf("%s rendered operator symbol as verb: %q", cid, p.Explanation)
				}
				if dm := reDiv.FindStringSubmatch(p.Explanation); dm != nil {
					dividend, divisor := mustAtoi(t, dm[1]), mustAtoi(t, dm[2])
					quot, rem := mustAtoi(t, dm[3]), mustAtoi(t, dm[4])
					if dividend/divisor != quot || dividend%divisor != rem {
						t.Fatalf("%s false division claim in explanation: %q", cid, dm[0])
					}
				}
				if !strings.Contains(p.Explanation, wantTex+".") {
					t.Fatalf("%s rendered explanation missing canonical answer %q: %q", cid, wantTex+".", p.Explanation)
				}
				if strings.Contains(p.Explanation, `\$`) {
					t.Fatalf("%s rendered over-escaped dollar signs: %q", cid, p.Explanation)
				}
				wrong := new(big.Rat).Add(res, big.NewRat(1, 1))
				wrongAns, wrongTex := expectedCanonicalMixed(wrong)
				if wrongTex == "" {
					t.Fatalf("%s empty wrong LaTeX for %s", cid, wrong.RatString())
				}
				assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, wantAns, wrongAns)
			}
		}
	}
}

func TestFracDivByWholeKP3UsesProperUnitFraction(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`A recipe uses 1/(\d+) of a bag of flour and is made in (\d+) equal batches\.`)
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("frac.div.by_whole", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 3, Seed: int64(10000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		a, n := mustAtoi(t, m[1]), mustAtoi(t, m[2])
		if a < 2 {
			t.Fatalf("drew degenerate 1/%d of a bag in %q", a, p.Question)
		}
		want := new(big.Rat).Quo(big.NewRat(1, int64(a)), big.NewRat(int64(n), 1))
		if p.Answer != want.RatString() {
			t.Fatalf("%q: got %q, want %q", p.Question, p.Answer, want.RatString())
		}
		bad := big.NewRat(1, int64(a*n+1)).RatString()
		assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, want.RatString(), bad)
	}
}

func TestFracSubMissingSubtrahendKP2AndKP3NonDegenerate(t *testing.T) {
	reg, router := newTier2Registry(t)
	reKP2 := regexp.MustCompile(`Solve (\d+)/(\d+) - x = (\d+)/(\d+)\. What is the numerator of x over (\d+)\?`)
	reKP3 := regexp.MustCompile(`Solve (\d+)/(\d+) - x = (\d+)\. What is the numerator of x over (\d+)\?`)
	for i := 0; i < 200; i++ {
		p2, err := reg.GenerateContext("frac.sub.missing_subtrahend", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 2, Seed: int64(11000 + i),
		})
		if err != nil {
			t.Fatalf("generate kp2: %v", err)
		}
		m2 := reKP2.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 unexpected prompt: %q", p2.Question)
		}
		a2, b2, c2, d2, den2 := mustAtoi(t, m2[1]), mustAtoi(t, m2[2]), mustAtoi(t, m2[3]), mustAtoi(t, m2[4]), mustAtoi(t, m2[5])
		if b2 < 3 || a2 >= b2 {
			t.Fatalf("kp2 drew degenerate fraction %d/%d in %q", a2, b2, p2.Question)
		}
		x2 := new(big.Rat).Sub(big.NewRat(int64(a2), int64(b2)), big.NewRat(int64(c2), int64(d2)))
		num2 := new(big.Rat).Mul(x2, big.NewRat(int64(den2), 1))
		if x2.Sign() <= 0 || !num2.IsInt() {
			t.Fatalf("kp2 invalid x=%s over %d in %q", x2.RatString(), den2, p2.Question)
		}
		want2 := num2.Num().String()
		if p2.Answer != want2 {
			t.Fatalf("kp2 %q: got %q, want %q", p2.Question, p2.Answer, want2)
		}
		assertGradeAcceptsAndRejects(t, router, p2.Question, p2.Answer, want2, strconv.Itoa(int(num2.Num().Int64())+1))

		p3, err := reg.GenerateContext("frac.sub.missing_subtrahend", generator.GeneratorContext{
			Difficulty: 0.5, KPOrdinal: 3, Seed: int64(11500 + i),
		})
		if err != nil {
			t.Fatalf("generate kp3: %v", err)
		}
		m3 := reKP3.FindStringSubmatch(p3.Question)
		if m3 == nil {
			t.Fatalf("kp3 unexpected prompt: %q", p3.Question)
		}
		a3, b3, w3, den3 := mustAtoi(t, m3[1]), mustAtoi(t, m3[2]), mustAtoi(t, m3[3]), mustAtoi(t, m3[4])
		if w3 < 1 || a3 <= w3*b3 || a3%b3 == 0 {
			t.Fatalf("kp3 drew degenerate prompt (a=%d, b=%d, w=%d): %q", a3, b3, w3, p3.Question)
		}
		x3 := new(big.Rat).Sub(big.NewRat(int64(a3), int64(b3)), big.NewRat(int64(w3), 1))
		num3 := new(big.Rat).Mul(x3, big.NewRat(int64(den3), 1))
		if x3.Sign() <= 0 || !num3.IsInt() {
			t.Fatalf("kp3 invalid x=%s over %d in %q", x3.RatString(), den3, p3.Question)
		}
		want3 := num3.Num().String()
		if p3.Answer != want3 {
			t.Fatalf("kp3 %q: got %q, want %q", p3.Question, p3.Answer, want3)
		}
		assertGradeAcceptsAndRejects(t, router, p3.Question, p3.Answer, want3, strconv.Itoa(int(num3.Num().Int64())+1))
	}
}

func TestFracOpsSimplifyAlwaysDrawsProperReducibleFraction(t *testing.T) {
	reg, router := newTier2Registry(t)
	re := regexp.MustCompile(`Simplify: \$\\frac\{(\d+)\}\{(\d+)\}\$`)
	diffs := []float64{0.0, 0.25, 0.5, 0.75, 1.0}
	for _, diff := range diffs {
		for i := 0; i < 80; i++ {
			p, err := reg.GenerateContext("frac.ops.simplify", generator.GeneratorContext{
				Difficulty: diff,
				Seed:       int64(12000 + i),
			})
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("unexpected prompt: %q", p.Question)
			}
			num, den := mustAtoi(t, m[1]), mustAtoi(t, m[2])
			if num <= 0 || num >= den {
				t.Fatalf("drew non-proper fraction %d/%d in %q", num, den, p.Question)
			}
			g := new(big.Int).GCD(nil, nil, big.NewInt(int64(num)), big.NewInt(int64(den)))
			if g.Int64() < 2 {
				t.Fatalf("drew already-reduced fraction %d/%d in %q", num, den, p.Question)
			}
			reduced := big.NewRat(int64(num), int64(den))
			want := fmt.Sprintf("%s/%s", reduced.Num().String(), reduced.Denom().String())
			if p.Answer != want {
				t.Fatalf("%q: got %q, want %q", p.Question, p.Answer, want)
			}
			if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
				t.Fatalf("unresolved placeholders %v in %q", left, p.Explanation)
			}
			wantTex := fmt.Sprintf(`\frac{%s}{%s}`, reduced.Num().String(), reduced.Denom().String())
			if !strings.Contains(p.Explanation, wantTex) {
				t.Fatalf("rendered explanation missing reduced form %q: %q", wantTex, p.Explanation)
			}
			bad := fmt.Sprintf("%d/%s", reduced.Num().Int64()+1, reduced.Denom().String())
			assertGradeAcceptsAndRejects(t, router, p.Question, p.Answer, want, bad)
		}
	}
}
