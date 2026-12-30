package fractions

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

func TestFracConceptGen(t *testing.T)      { fuzzGen(t, &fracConceptGen{}) }
func TestFracPartsGen(t *testing.T)        { fuzzGen(t, &fracPartsGen{}) }
func TestFracNumberLineGen(t *testing.T)   { fuzzGen(t, &fracNumberLineGen{}) }
func TestFracEquivalentGen(t *testing.T)   { fuzzGen(t, &fracEquivalentGen{}) }
func TestFracSimplifyGen(t *testing.T)     { fuzzGen(t, &fracSimplifyGen{}) }
func TestFracCompareGen(t *testing.T)      { fuzzGen(t, &fracCompareGen{}) }
func TestFracBenchmarkGen(t *testing.T)    { fuzzGen(t, &fracBenchmarkGen{}) }
func TestFracToDecimalGen(t *testing.T)    { fuzzGen(t, &fracToDecimalGen{}) }
func TestFracOpSameDenGen(t *testing.T)    { fuzzGen(t, &fracOpSameDenGen{}) }
func TestFracOpDiffDenGen(t *testing.T)    { fuzzGen(t, &fracOpDiffDenGen{}) }
func TestFracWordGen(t *testing.T)         { fuzzGen(t, &fracWordGen{}) }
func TestFracMultGen(t *testing.T)         { fuzzGen(t, &fracMultGen{}) }
func TestFracDivGen(t *testing.T)          { fuzzGen(t, &fracDivGen{}) }
func TestFracMixedConvertGen(t *testing.T) { fuzzGen(t, &fracMixedConvertGen{}) }
func TestFracMixedOpGen(t *testing.T)      { fuzzGen(t, &fracMixedOpGen{}) }

func TestFracBenchmarkHasMoreThanThreePairs(t *testing.T) {
	g := &fracBenchmarkGen{}
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		seen[p.Question] = true
	}
	if len(seen) < 8 {
		t.Fatalf("expected a wider benchmark pool, got %d distinct questions", len(seen))
	}
}

func TestOfUnitNamesTheMeasuringUnit(t *testing.T) {
	g := &ofUnitGen{}
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if strings.Contains(p.Question, "of its parts") {
			t.Fatalf("question still uses the vague 'parts' wording: %q", p.Question)
		}
		named := false
		for _, unit := range []string{"minute", "cent", "hour", "centimetre"} {
			if strings.Contains(p.Question, unit) {
				named = true
				break
			}
		}
		if !named {
			t.Fatalf("question does not name a measurable unit: %q", p.Question)
		}
		if !strings.Contains(p.Answer, "/") {
			t.Fatalf("answer is not a fraction: %q", p.Answer)
		}
	}
}

func TestFracMixedOpNamesTheNotation(t *testing.T) {
	g := &fracMixedOpGen{}
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if !strings.Contains(p.Question, "mixed numbers") {
			t.Fatalf("expected the question to name mixed numbers, got %q", p.Question)
		}
		if !strings.Contains(p.Question, "Add") && !strings.Contains(p.Question, "Subtract") {
			t.Fatalf("expected an explicit operation, got %q", p.Question)
		}
	}
}
func TestFracMixedMultGen(t *testing.T) { fuzzGen(t, &fracMixedMultGen{}) }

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

// The bar was drawn as "X X _ _ _" inside math delimiters, where the spaces
// collapse and the underscores become subscripts, so the learner was asked what
// fraction of a bar they could not see. The question now says the counts.
func TestFractionConceptAsksInWords(t *testing.T) {
	g := &fracConceptGen{}
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), Seed: rand.Int63()})
		if strings.Contains(p.Question, "X X") || strings.Contains(p.Question, "\\(") {
			t.Fatalf("question still draws a bar: %q", p.Question)
		}
		if !strings.Contains(p.Question, "equal parts") {
			t.Fatalf("question does not describe the parts: %q", p.Question)
		}
		if p.Answer != p.Facts["filled"]+"/"+p.Facts["parts"] {
			t.Fatalf("answer %q does not match facts %v", p.Answer, p.Facts)
		}
	}
}

// TestRibbonIsNeverCutIntoItsOwnLength pins the degenerate draw. When the piece
// count equalled the length the generator served "a ribbon 1 metres long cut
// into 1 equal pieces" and answered 1/1, which is not a fraction exercise.
func TestRibbonIsNeverCutIntoItsOwnLength(t *testing.T) {
	g := &asDivisionGen{}
	for i := 0; i < 300; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), Seed: rand.Int63()})
		length := p.Facts["length"]
		pieces := p.Facts["pieces"]
		if length == pieces {
			t.Fatalf("ribbon %s metres is cut into %s pieces: %q", length, pieces, p.Question)
		}
		if strings.Contains(p.Question, "1 metres") {
			t.Fatalf("singular length reads as plural: %q", p.Question)
		}
	}
}

func TestCrossComparePrintedProductsMatchFacts(t *testing.T) {
	g := &crossCompareGen{}
	re := regexp.MustCompile(`\\\((\d+) \\times (\d+) - (\d+) \\times (\d+)\\\)`)
	for i := 0; i < 500; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("question does not show the cross products: %q", p.Question)
		}
		nums := make([]int, 4)
		for j, raw := range m[1:] {
			v, err := strconv.Atoi(raw)
			if err != nil {
				t.Fatalf("parse %q: %v", raw, err)
			}
			nums[j] = v
		}
		if got, want := strconv.Itoa(nums[0]*nums[1]), p.Facts["left"]; got != want {
			t.Fatalf("printed first product is %s, facts say %s: %q", got, want, p.Question)
		}
		if got, want := strconv.Itoa(nums[2]*nums[3]), p.Facts["right"]; got != want {
			t.Fatalf("printed second product is %s, facts say %s: %q", got, want, p.Question)
		}
		if want := p.Facts["difference"] + "/1"; p.Answer != want {
			t.Fatalf("answer %q, want %q", p.Answer, want)
		}
	}
}

func TestFracSubWordNamesTheWholeCake(t *testing.T) {
	g := &fracSubWordGen{}
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if !strings.Contains(p.Question, "of the whole cake") {
			t.Fatalf("question does not say the subtrahend is of the whole cake: %q", p.Question)
		}
		if !strings.Contains(p.Question, "How much of the whole cake is left?") {
			t.Fatalf("question does not state the quantity being asked for: %q", p.Question)
		}
	}
}

func TestEquivalentScaleAsksForTheNumerator(t *testing.T) {
	gen := &equivalentScaleGen{}
	denPattern := regexp.MustCompile(`denominator (\d+)`)
	for i := 0; i < 200; i++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if strings.Contains(p.Answer, "/") {
			t.Fatalf("answer should be a numerator, got %q", p.Answer)
		}
		m := denPattern.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("question does not state the denominator: %q", p.Question)
		}
		if p.Facts["out_den"] != m[1] {
			t.Fatalf("out_den %q does not match the requested denominator %q", p.Facts["out_den"], m[1])
		}
		if p.Facts["out_num"] != p.Answer || p.Facts["numerator"] != p.Answer {
			t.Fatalf("answer %q disagrees with facts %+v", p.Answer, p.Facts)
		}
	}
}

func TestCompareWordQuestionIsNotRunOn(t *testing.T) {
	gen := &fracCompareWordGen{}
	for i := 0; i < 100; i++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if !strings.Contains(p.Question, "\n(a) ") || !strings.Contains(p.Question, "\n(h) ") {
			t.Fatalf("question items should each start on a new line: %q", p.Question)
		}
		if !strings.Contains(p.Question, "Alice ate more than Bob") {
			t.Fatalf("question does not state the comparison: %q", p.Question)
		}
		if strings.Contains(p.Question, ".:") || strings.Contains(p.Explanation, ".:") {
			t.Fatalf("double punctuation remains: question %q explanation %q", p.Question, p.Explanation)
		}
	}
}

func TestMixedMultiplicationShowsReducedPartsAndFormat(t *testing.T) {
	gen := &fracMixedMultGen{}
	for i := 0; i < 200; i++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
		den, _ := strconv.Atoi(p.Facts["den"])
		n1, _ := strconv.Atoi(p.Facts["n1"])
		n2, _ := strconv.Atoi(p.Facts["n2"])
		if gcdInt(n1, den) != 1 || gcdInt(n2, den) != 1 {
			t.Fatalf("fractional parts are not reduced: %s of %s in %q", p.Facts["n1"], p.Facts["den"], p.Question)
		}
		if !strings.Contains(p.Question, "enter an improper fraction such as") {
			t.Fatalf("question does not state the answer format: %q", p.Question)
		}
	}
}

// Rephrasing the same incorrect equivalence gives away two choices at once.
func TestGrade4CompareDistinctReasoning(t *testing.T) {
	fraction := regexp.MustCompile(`[0-9]+/[0-9]+`)
	for _, item := range g4CompareReasonPool {
		_, a, _ := strings.Cut(item.wrong1.text, " because ")
		_, b, _ := strings.Cut(item.wrong2.text, " because ")
		left, right := fraction.FindAllString(a, -1), fraction.FindAllString(b, -1)
		if a == b || (len(left) >= 2 && strings.Join(left, ",") == strings.Join(right, ",")) {
			t.Errorf("check repeated fraction reasoning %q and %q", a, b)
		}
	}
}

func TestGrade4CompareExplanationAndWholeSizeIntegrity(t *testing.T) {
	// Distinguish new pieces being equal to each other from each new
	// piece being the same size as an original piece.
	for _, c := range []struct {
		num, from, to               int
		falseReason, smaller, equal string
	}{
		{3, 6, 12, "one twelfth is the same size as one sixth", "half as big as a sixth", "same amount"},
		{6, 10, 100, "one hundredth is the same size as one tenth", "10 hundredths make one tenth", "same amount"},
	} {
		found := false
		for _, item := range g4CompareReasonPool {
			if item.aNum != c.num || item.aDen != c.from || item.bDen != c.to || item.sym != "=" {
				continue
			}
			found = true
			if !strings.Contains(item.badSameSym.text, c.falseReason) || !strings.Contains(item.expl, c.smaller) ||
				!strings.Contains(item.expl, c.equal) || item.aNum*item.bDen != item.bNum*item.aDen {
				t.Errorf("ambiguous piece size or missing explanation for %s", item.badSameSym.text)
			}
		}
		if !found {
			t.Errorf("missing same-whole split from %d to %d", c.from, c.to)
		}
	}
	g := &fracCompareGen{}
	selfRewrite := regexp.MustCompile(`\b(\d+)/(\d+)\s*=\s*(\d+)/(\d+)\b`)
	var sawKeepLeft, sawKeepRight, sawBothConvert, sawEqual int
	for i := 0; i < 600; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.6, Grade4: true, Seed: int64(71000 + i)})
		for _, m := range selfRewrite.FindAllStringSubmatch(p.Explanation, -1) {
			if m[1] == m[3] && m[2] == m[4] {
				t.Fatalf("redundant self-rewrite %q in explanation: %q (q=%q)", m[0], p.Explanation, p.Question)
			}
		}
		if strings.Contains(p.Explanation, "keep ") {
			if strings.Contains(p.Explanation, " and rewrite ") {
				sawKeepLeft++
			}
			if strings.Contains(p.Explanation, " and keep ") {
				sawKeepRight++
			}
		}
		if strings.Contains(p.Explanation, "Rewrite with common denominator ") {
			sawBothConvert++
		}
		if p.Answer == "=" {
			sawEqual++
		}
	}
	if sawKeepLeft == 0 || sawKeepRight == 0 || sawBothConvert == 0 || sawEqual == 0 {
		t.Fatalf("missing Grade 4 compare explanation variants: keepLeft=%d keepRight=%d both=%d eq=%d",
			sawKeepLeft, sawKeepRight, sawBothConvert, sawEqual)
	}

	// Verify unknown-whole explanations distinguish number comparison from
	// comparing actual amounts on different wholes, preserving all 32 keys.
	counts := map[string]int{}
	for _, ws := range g4WholeSizePool {
		counts[ws.outcome]++
		if ws.outcome != "unknown" {
			continue
		}
		low := strings.ToLower(ws.expl)
		for _, bad := range []string{"only on equal-length", "works only when both"} {
			if strings.Contains(low, bad) {
				t.Fatalf("unknown-whole explanation conflates number comparison with whole size (%q): %q", bad, ws.expl)
			}
		}
		if strings.Contains(ws.stem, "5/8 of a ribbon roll") {
			for _, want := range []string{"5/8 > 3/8", "16-inch and 8-inch", "10 inches", "3 inches", "5 inches", "6 inches"} {
				if !strings.Contains(ws.expl, want) {
					t.Fatalf("ribbon roll explanation missing %q: %q", want, ws.expl)
				}
			}
		}
		if strings.Contains(ws.stem, "2/5 of a bag of trail mix") {
			for _, want := range []string{"4/5 > 2/5", "25-ounce", "10-ounce", "swapping bags"} {
				if !strings.Contains(ws.expl, want) {
					t.Fatalf("trail mix bag explanation missing %q: %q", want, ws.expl)
				}
			}
		}
	}
	for _, outcome := range []string{"unknown", "a", "b", "equal"} {
		if counts[outcome] != 8 {
			t.Fatalf("whole-size pool outcome %q has %d items, want 8", outcome, counts[outcome])
		}
	}
}
