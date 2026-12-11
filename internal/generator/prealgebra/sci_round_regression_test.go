package prealgebra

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

func newSciRoundFixture(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

// exactRatToDecimal formats a terminating non-negative rational with at most
// maxDecimals fractional digits, stripping trailing zeros and avoiding float64.
func exactRatToDecimal(r *big.Rat, maxDecimals int) string {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(maxDecimals)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(scale))
	if !scaled.IsInt() {
		return r.RatString()
	}
	q := new(big.Int)
	rem := new(big.Int)
	q.QuoRem(scaled.Num(), scale, rem)
	if rem.Sign() == 0 {
		return q.String()
	}
	frac := fmt.Sprintf("%0*s", maxDecimals, rem.String())
	frac = strings.TrimRight(frac, "0")
	return q.String() + "." + frac
}

// exactNormalizeSci converts a positive exact decimal string (without e/E)
// into normalized scientific notation (coeffStr, exp) with 1 <= coeff < 10.
func exactNormalizeSci(dec string) (string, int, bool) {
	if strings.ContainsAny(dec, "eE") {
		return "", 0, false
	}
	parts := strings.SplitN(dec, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	digits := intPart + fracPart
	firstNonZero := -1
	for i, r := range digits {
		if r != '0' {
			firstNonZero = i
			break
		}
	}
	if firstNonZero < 0 {
		return "", 0, false
	}
	exp := len(intPart) - 1 - firstNonZero
	sig := strings.TrimRight(digits[firstNonZero:], "0")
	coeff := sig[:1]
	if len(sig) > 1 {
		coeff += "." + sig[1:]
	}
	return coeff, exp, true
}

// exactRoundHalfUpHundredths parses a non-negative decimal string using pure
// string and integer operations, returning the exact thousandths digit and
// round-half-up hundredths string ("W.DD").
func exactRoundHalfUpHundredths(dec string) (int, string, bool) {
	parts := strings.SplitN(dec, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, "", false
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if len(frac) < 3 {
		frac += strings.Repeat("0", 3-len(frac))
	}
	d1 := int64(frac[0] - '0')
	d2 := int64(frac[1] - '0')
	d3 := int64(frac[2] - '0')
	hundredths := whole*100 + d1*10 + d2
	if d3 >= 5 {
		hundredths++
	}
	return int(d3), fmt.Sprintf("%d.%02d", hundredths/100, hundredths%100), true
}

func TestSciNotationNormalizedDecimalAndClosingSchema(t *testing.T) {
	reg, router := newSciRoundFixture(t)
	gen, err := reg.Get("arith.exp.sci_notation")
	if err != nil {
		t.Fatalf("arith.exp.sci_notation not registered: %v", err)
	}
	gg, ok := gen.(generator.GradedGenerator)
	if !ok {
		t.Fatal("arith.exp.sci_notation does not implement GradedGenerator")
	}
	reToStd := regexp.MustCompile(`^Write \$([0-9]+(?:\.[0-9]+)?) \\times 10\^\{(-?\d+)\}\$ as a standard number\.$`)
	reToSci := regexp.MustCompile(`^Write ([0-9eE.+\-]+) in scientific notation \(type like 3\.7x10\^4\)\.$`)
	ten := big.NewRat(10, 1)
	one := big.NewRat(1, 1)

	for _, diff := range []float64{1.0, 0.8, 0.6, 0.4, 0.2, 0.0} {
		for seed := int64(1); seed <= 80; seed++ {
			p, err := reg.GenerateContext("arith.exp.sci_notation", generator.GeneratorContext{Difficulty: diff, Seed: seed})
			if err != nil {
				t.Fatalf("generate diff=%.1f seed=%d: %v", diff, seed, err)
			}
			label := fmt.Sprintf("arith.exp.sci_notation diff=%.1f seed=%d", diff, seed)
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("%s: leaked placeholder in %q", label, p.Explanation)
			}
			if m := reToStd.FindStringSubmatch(p.Question); m != nil {
				cRat, ok := new(big.Rat).SetString(m[1])
				if !ok || cRat.Cmp(one) < 0 || cRat.Cmp(ten) >= 0 {
					t.Fatalf("%s: non-normalized prompt coefficient %q in %q", label, m[1], p.Question)
				}
				exp, _ := strconv.Atoi(m[2])
				val := new(big.Rat).Set(cRat)
				pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(absInt(exp))), nil)
				if exp >= 0 {
					val.Mul(val, new(big.Rat).SetInt(pow))
				} else {
					val.Quo(val, new(big.Rat).SetInt(pow))
				}
				wantStd := exactRatToDecimal(val, absInt(exp)+2)
				if strings.ContainsAny(p.Answer, "eE") || p.Answer != wantStd {
					t.Fatalf("%s: prompt %q answered %q, want standard decimal %q", label, p.Question, p.Answer, wantStd)
				}
				if res := gg.Grade(p.Answer, wantStd); !res.Correct {
					t.Fatalf("%s: custom grader rejected exact %q for %q: %+v", label, wantStd, p.Answer, res)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, wantStd); !res.Correct {
					t.Fatalf("%s: Router.Grade rejected exact %q for %q: %+v", label, wantStd, p.Answer, res)
				}
				if !strings.Contains(p.Explanation, "So the value is "+wantStd+".") {
					t.Fatalf("%s: rendered explanation %q missing closing %q", label, p.Explanation, wantStd)
				}
				continue
			}
			m := reToSci.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("%s: unexpected prompt %q", label, p.Question)
			}
			wantCoeff, wantExp, ok := exactNormalizeSci(m[1])
			if !ok {
				t.Fatalf("%s: prompt %q contains non-standard number %q", label, p.Question, m[1])
			}
			wantSci := fmt.Sprintf("%sx10^%d", wantCoeff, wantExp)
			if p.Answer != wantSci {
				t.Fatalf("%s: prompt %q answered %q, want normalized %q", label, p.Question, p.Answer, wantSci)
			}
			if res := gg.Grade(p.Answer, wantSci); !res.Correct {
				t.Fatalf("%s: custom grader rejected true scientific notation %q for key %q: %+v", label, wantSci, p.Answer, res)
			}
			wrongSci := fmt.Sprintf("%sx10^%d", wantCoeff, wantExp+1)
			if res := gg.Grade(p.Answer, wrongSci); res.Correct {
				t.Fatalf("%s: custom grader accepted wrong exponent %q for key %q", label, wrongSci, p.Answer)
			}
			if !strings.Contains(p.Explanation, "So the value is "+wantSci+".") {
				t.Fatalf("%s: rendered explanation %q contradicts scientific answer %q", label, p.Explanation, wantSci)
			}
		}
	}
}

func TestSciNotationOpsNormalizedExactAndConsistentSteps(t *testing.T) {
	reg, _ := newSciRoundFixture(t)
	gen, err := reg.Get("arith.sci_notation.ops")
	if err != nil {
		t.Fatalf("arith.sci_notation.ops not registered: %v", err)
	}
	gg, ok := gen.(generator.GradedGenerator)
	if !ok {
		t.Fatal("arith.sci_notation.ops does not implement GradedGenerator")
	}
	re := regexp.MustCompile(`^\$\(([0-9.]+) \\times 10\^\{(-?\d+)\}\) \\times \(([0-9.]+) \\times 10\^\{(-?\d+)\}\) =\$ \? \(in scientific notation\)$`)
	ten := big.NewRat(10, 1)
	one := big.NewRat(1, 1)

	for _, diff := range []float64{1.0, 0.8, 0.6, 0.4, 0.2, 0.0} {
		for seed := int64(1); seed <= 80; seed++ {
			p, err := reg.GenerateContext("arith.sci_notation.ops", generator.GeneratorContext{Difficulty: diff, Seed: seed})
			if err != nil {
				t.Fatalf("generate diff=%.1f seed=%d: %v", diff, seed, err)
			}
			label := fmt.Sprintf("arith.sci_notation.ops diff=%.1f seed=%d", diff, seed)
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("%s: unexpected prompt %q", label, p.Question)
			}
			aRat, okA := new(big.Rat).SetString(m[1])
			bRat, okB := new(big.Rat).SetString(m[3])
			if !okA || !okB || aRat.Cmp(one) < 0 || aRat.Cmp(ten) >= 0 || bRat.Cmp(one) < 0 || bRat.Cmp(ten) >= 0 {
				t.Fatalf("%s: non-normalized factor in prompt %q", label, p.Question)
			}
			ea, _ := strconv.Atoi(m[2])
			eb, _ := strconv.Atoi(m[4])
			rawProd := new(big.Rat).Mul(aRat, bRat)
			rawProdStr := exactRatToDecimal(rawProd, 2)
			rawExp := ea + eb

			normProd := new(big.Rat).Set(rawProd)
			normExp := rawExp
			carried := false
			for normProd.Cmp(ten) >= 0 {
				normProd.Quo(normProd, ten)
				normExp++
				carried = true
			}
			wantCoeff := exactRatToDecimal(normProd, 3)
			wantAns := fmt.Sprintf("%s × 10^%d", wantCoeff, normExp)
			if p.Answer != wantAns {
				t.Fatalf("%s: prompt %q answered %q, want exact %q", label, p.Question, p.Answer, wantAns)
			}
			learner := fmt.Sprintf("%sx10^%d", wantCoeff, normExp)
			if res := gg.Grade(p.Answer, learner); !res.Correct {
				t.Fatalf("%s: custom grader rejected exact %q for %q: %+v", label, learner, p.Answer, res)
			}
			wrong := fmt.Sprintf("%sx10^%d", wantCoeff, normExp+1)
			if res := gg.Grade(p.Answer, wrong); res.Correct {
				t.Fatalf("%s: custom grader accepted wrong exponent %q for %q", label, wrong, p.Answer)
			}
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("%s: leaked placeholder in %q", label, p.Explanation)
			}
			wantExpSum := fmt.Sprintf("%d + %d = %d.", ea, eb, rawExp)
			if !strings.Contains(p.Explanation, wantExpSum) {
				t.Fatalf("%s: explanation %q missing true exponent sum %q", label, p.Explanation, wantExpSum)
			}
			wantRawStep := fmt.Sprintf("%s × %s = %s.", m[1], m[3], rawProdStr)
			if !strings.Contains(p.Explanation, wantRawStep) {
				t.Fatalf("%s: explanation %q missing true coefficient product %q", label, p.Explanation, wantRawStep)
			}
			if carried && !strings.Contains(p.Explanation, fmt.Sprintf("rewrite %s × 10^%d as %s", rawProdStr, rawExp, wantAns)) {
				t.Fatalf("%s: explanation %q missing normalization carry step for %s", label, p.Explanation, wantAns)
			}
			if !strings.Contains(p.Explanation, "The result is "+wantAns+".") {
				t.Fatalf("%s: explanation %q missing closing %q", label, p.Explanation, wantAns)
			}
		}
	}
}

func TestDecRoundExactHalfUpAndThirdDigit(t *testing.T) {
	reg, router := newSciRoundFixture(t)
	re := regexp.MustCompile(`^Round (\d+(?:\.\d+)?) to the nearest hundredth \(2 decimal places\)\.$`)
	seenHalfway := 0

	for _, diff := range []float64{0.0, 0.2, 0.4, 0.6, 0.8, 1.0} {
		for seed := int64(1); seed <= 400; seed++ {
			p, err := reg.GenerateContext("dec.ops.round", generator.GeneratorContext{Difficulty: diff, Seed: seed})
			if err != nil {
				t.Fatalf("generate diff=%.1f seed=%d: %v", diff, seed, err)
			}
			label := fmt.Sprintf("dec.ops.round diff=%.1f seed=%d", diff, seed)
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("%s: unexpected prompt %q", label, p.Question)
			}
			wantThird, wantRounded, ok := exactRoundHalfUpHundredths(m[1])
			if !ok {
				t.Fatalf("%s: could not parse decimal %q", label, m[1])
			}
			if wantThird == 5 {
				seenHalfway++
			}
			if p.Answer != wantRounded {
				t.Fatalf("%s: prompt %q answered %q, want exact round-half-up %q", label, p.Question, p.Answer, wantRounded)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantRounded); !res.Correct {
				t.Fatalf("%s: Router.Grade rejected exact %q for %q: %+v", label, wantRounded, p.Answer, res)
			}
			// Construct a learner answer off by +0.01 using pure integer arithmetic.
			parts := strings.SplitN(wantRounded, ".", 2)
			w, _ := strconv.Atoi(parts[0])
			f, _ := strconv.Atoi(parts[1])
			wrongCents := w*100 + f + 1
			wrongAns := fmt.Sprintf("%d.%02d", wrongCents/100, wrongCents%100)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wrongAns); res.Correct {
				t.Fatalf("%s: Router.Grade accepted off-by-0.01 answer %q for %q", label, wrongAns, p.Answer)
			}
			wantThirdStr := strconv.Itoa(wantThird)
			if p.Facts["third"] != wantThirdStr {
				t.Fatalf("%s: prompt %q published third=%q, want %q", label, p.Question, p.Facts["third"], wantThirdStr)
			}
			if strings.Contains(p.Explanation, "[[") {
				t.Fatalf("%s: leaked placeholder in %q", label, p.Explanation)
			}
			if !strings.Contains(p.Explanation, "Here it is "+wantThirdStr+".") {
				t.Fatalf("%s: explanation %q missing true third digit %q", label, p.Explanation, wantThirdStr)
			}
			if !strings.Contains(p.Explanation, "is "+wantRounded+".") {
				t.Fatalf("%s: explanation %q missing rounded result %q", label, p.Explanation, wantRounded)
			}
		}
	}
	if seenHalfway < 100 {
		t.Fatalf("expected substantial halfway coverage, saw only %d halfway draws", seenHalfway)
	}
}
