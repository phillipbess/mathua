package arithmetic

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestGrade4Batch5GeneratorsAndKPIsolation(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	reg.SetGrade4(true)

	// 1. arith.factor.even_odd: KP 1 single-number Even/Odd, KP 2 sum Even/Odd prediction, KP 3 product Even/Odd prediction, zero "parity" jargon.
	sawSingleEven, sawSingleOdd := false, false
	sawSumEven, sawSumOdd, sawSumOddOdd := false, false, false
	sawProdEven, sawProdOdd, sawProdOddOdd := false, false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		opts1 := generator.ChoiceOptions(p1.Question)
		if !strings.HasPrefix(p1.Question, "Is ") || !strings.Contains(p1.Question, "even or odd?") || len(opts1) != 2 {
			t.Fatalf("even_odd KP 1 expected single-number 2-choice Even/Odd prompt: %q", p1.Question)
		}
		if p1.Answer == "Even" {
			sawSingleEven = true
		} else if p1.Answer == "Odd" {
			sawSingleOdd = true
		} else {
			t.Fatalf("even_odd KP 1 unexpected answer %q", p1.Answer)
		}
		if strings.Contains(strings.ToLower(p1.Question+" "+p1.Explanation), "parity") {
			t.Fatalf("even_odd KP 1 leaked parity jargon: %q | %q", p1.Question, p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5160 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		opts2 := generator.ChoiceOptions(p2.Question)
		if !strings.Contains(p2.Question, "is the sum") || len(opts2) != 2 {
			t.Fatalf("even_odd KP 2 expected 2-choice Even/Odd sum MC: %q", p2.Question)
		}
		if opts2["A"] != "Even" && opts2["B"] != "Even" || opts2["A"] != "Odd" && opts2["B"] != "Odd" {
			t.Fatalf("even_odd KP 2 options must be exact Even/Odd pair, got %v", opts2)
		}
		if p2.Answer == "Even" {
			sawSumEven = true
			if strings.Contains(p2.Explanation, "are odd") {
				sawSumOddOdd = true
			}
		} else if p2.Answer == "Odd" {
			sawSumOdd = true
		} else {
			t.Fatalf("even_odd KP 2 unexpected answer %q", p2.Answer)
		}

		p3, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5240 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		opts3 := generator.ChoiceOptions(p3.Question)
		if !strings.Contains(p3.Question, "Without multiplying out") || len(opts3) != 2 {
			t.Fatalf("even_odd KP 3 expected 2-choice Even/Odd product MC: %q", p3.Question)
		}
		if strings.Contains(p3.Question, " 3 x 4 ") || strings.Contains(p3.Question, " 4 x 3 ") || strings.Contains(p3.Question, " 3 x 5 ") || strings.Contains(p3.Question, " 5 x 3 ") || strings.Contains(p3.Question, " 4 x 7 ") || strings.Contains(p3.Question, " 7 x 4 ") {
			t.Fatalf("even_odd KP 3 echoed worked product: %q", p3.Question)
		}
		if opts3["A"] != "Even" && opts3["B"] != "Even" || opts3["A"] != "Odd" && opts3["B"] != "Odd" {
			t.Fatalf("even_odd KP 3 options must be exact Even/Odd pair, got %v", opts3)
		}
		if p3.Answer == "Even" {
			sawProdEven = true
		} else if p3.Answer == "Odd" {
			sawProdOdd = true
			if strings.Contains(p3.Explanation, "are odd") {
				sawProdOddOdd = true
			}
		} else {
			t.Fatalf("even_odd KP 3 unexpected answer %q", p3.Answer)
		}
	}
	if !sawSingleEven || !sawSingleOdd || !sawSumEven || !sawSumOdd || !sawSumOddOdd || !sawProdEven || !sawProdOdd || !sawProdOddOdd {
		t.Fatalf("even_odd must cover both outcomes and contrasting odd+odd (Even) vs odd*odd (Odd): single=%v/%v sum=%v/%v/%v prod=%v/%v/%v",
			sawSingleEven, sawSingleOdd, sawSumEven, sawSumOdd, sawSumOddOdd, sawProdEven, sawProdOdd, sawProdOddOdd)
	}

	// 2. arith.factor.find: KP 1 lists factors (no 24/18 worked echo, no Go slice brackets), KP 2 MC checks factor pairs.
	if f := (&factorFindGen{}).AnswerFormat(); f.InputMode != "text" || !strings.Contains(strings.ToLower(f.Hint), "comma") {
		t.Fatalf("factorFindGen must request text input mode with comma hint for touch devices, got %+v", f)
	}
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{Seed: int64(5300 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p1.Question, "List all factors of ") {
			t.Fatalf("factor.find KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Question, "of 24.") || strings.Contains(p1.Question, "of 18.") {
			t.Fatalf("factor.find KP 1 echoed worked 24 or 18: %q", p1.Question)
		}
		if strings.Contains(p1.Explanation, "[") {
			t.Fatalf("factor.find KP 1 leaked Go slice syntax: %q", p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{Seed: int64(5360 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(generator.ChoiceOptions(p2.Question)) != 4 {
			t.Fatalf("factor.find KP 2 expected 4-choice MC: %q", p2.Question)
		}
		if strings.Contains(strings.ToLower(p2.Question), "stop testing") {
			t.Fatalf("factor.find KP 2 leaked mixed stopping-rule question: %q", p2.Question)
		}
	}

	// 3. arith.factor.multiple: KP 1 next multiple (no floor() jargon, includes exact multiples), KP 2 factor vs multiple MC.
	sawExactMult := false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.factor.multiple", generator.GeneratorContext{Seed: int64(5400 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(p1.Explanation), "floor(") {
			t.Fatalf("factor.multiple KP 1 leaked floor(): %q", p1.Explanation)
		}
		if strings.Contains(p1.Explanation, "already an exact multiple") {
			sawExactMult = true
		}
	}
	if !sawExactMult {
		t.Fatalf("factor.multiple KP 1 never sampled an exact multiple boundary case")
	}
	multBatch, err := reg.BatchGenerateContext("arith.factor.multiple", 5, generator.GeneratorContext{Seed: 5490, KPOrdinal: 2})
	if err != nil || len(multBatch) != 5 {
		t.Fatalf("factor.multiple KP 2 expected 5 unique MC stems, got %d err=%v", len(multBatch), err)
	}

	// 4. arith.factor.prime: KP 1 single-number Prime/Composite with odd composites, KP 2 tests 1/2/odd-composites MC.
	sawPrimeKP1, sawCompKP1 := false, false
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.prime", generator.GeneratorContext{Seed: int64(5500 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p1.Question, "Is ") || !strings.Contains(p1.Question, "prime or composite?") || len(generator.ChoiceOptions(p1.Question)) != 2 {
			t.Fatalf("factor.prime KP 1 expected single-number Prime/Composite prompt: %q", p1.Question)
		}
		if p1.Answer == "Prime" {
			sawPrimeKP1 = true
		} else if p1.Answer == "Composite" {
			sawCompKP1 = true
		} else {
			t.Fatalf("factor.prime KP 1 unexpected answer %q for %q", p1.Answer, p1.Question)
		}
	}
	if !sawPrimeKP1 || !sawCompKP1 {
		t.Fatalf("factor.prime KP 1 must sample both Prime and Composite: %v/%v", sawPrimeKP1, sawCompKP1)
	}
	primeBatch, err := reg.BatchGenerateContext("arith.factor.prime", 6, generator.GeneratorContext{Seed: 5590, KPOrdinal: 2})
	if err != nil || len(primeBatch) != 6 {
		t.Fatalf("factor.prime KP 2 expected 6 unique MC stems, got %d err=%v", len(primeBatch), err)
	}

	// 5. arith.factor.composite: KP 1 single-number Composite/Prime defeats upstream size shortcut AND 2/3/5-only shortcut (77 or 91 must appear).
	sawSmallPrime, sawLargeComp, sawPastFive := false, false, false
	for i := 0; i < 120; i++ {
		p1, err := reg.GenerateContext("arith.factor.composite", generator.GeneratorContext{Seed: int64(5600 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p1.Question, "Is ") || !strings.Contains(p1.Question, "composite or prime?") || len(generator.ChoiceOptions(p1.Question)) != 2 {
			t.Fatalf("factor.composite KP 1 expected single-number Composite/Prime prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Explanation, "17 has only") || strings.Contains(p1.Explanation, "19 has only") || strings.Contains(p1.Explanation, "23 has only") {
			sawSmallPrime = true
		}
		if strings.Contains(p1.Explanation, "51 =") || strings.Contains(p1.Explanation, "55 =") || strings.Contains(p1.Explanation, "57 =") || strings.Contains(p1.Explanation, "63 =") || strings.Contains(p1.Explanation, "77 =") || strings.Contains(p1.Explanation, "91 =") {
			sawLargeComp = true
		}
		if strings.Contains(p1.Explanation, "77 = 7 x 11") || strings.Contains(p1.Explanation, "91 = 7 x 13") {
			sawPastFive = true
		}
	}
	if !sawSmallPrime || !sawLargeComp || !sawPastFive {
		t.Fatalf("factor.composite KP 1 failed overlapping-size / past-5 check: smallPrime=%v largeComp=%v pastFive=%v", sawSmallPrime, sawLargeComp, sawPastFive)
	}
	compBatch, err := reg.BatchGenerateContext("arith.factor.composite", 6, generator.GeneratorContext{Seed: 5690, KPOrdinal: 2})
	if err != nil || len(compBatch) != 6 {
		t.Fatalf("factor.composite KP 2 expected 6 unique MC stems, got %d err=%v", len(compBatch), err)
	}

	// 6. arith.factor.divisibility: KP 1 (single-number 2/5/10 Yes/No), KP 2 (unique missing digit for 9), KP 3 (single-number by 6 Yes/No).
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.divisibility", generator.GeneratorContext{Seed: int64(5700 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if (!strings.Contains(p1.Question, "divisible by 2?") && !strings.Contains(p1.Question, "divisible by 5?") && !strings.Contains(p1.Question, "divisible by 10?")) || len(generator.ChoiceOptions(p1.Question)) != 2 {
			t.Fatalf("divisibility KP 1 expected single-number 2/5/10 Yes/No prompt: %q", p1.Question)
		}

		p2, err := reg.GenerateContext("arith.factor.divisibility", generator.GeneratorContext{Seed: int64(5760 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		d, err := strconv.Atoi(p2.Answer)
		if err != nil || d < 1 || d > 8 {
			t.Fatalf("divisibility KP 2 missing digit must be unique 1..8, got %q for %q", p2.Answer, p2.Question)
		}

		p3, err := reg.GenerateContext("arith.factor.divisibility", generator.GeneratorContext{Seed: int64(5820 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p3.Question, "divisible by 6?") || len(generator.ChoiceOptions(p3.Question)) != 2 {
			t.Fatalf("divisibility KP 3 expected single-number by-6 Yes/No prompt: %q", p3.Question)
		}
	}

	// 7. arith.mult.area_model: KP 1 single box, KP 2 sum of all 4 boxes, never worked 24x16 or 38x26.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.mult.area_model", generator.GeneratorContext{Seed: int64(5900 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "What number goes in the box multiplying") {
			t.Fatalf("area_model KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Question, "24 x 16") || strings.Contains(p1.Question, "38 x 26") {
			t.Fatalf("area_model KP 1 echoed worked pair: %q", p1.Question)
		}

		p2, err := reg.GenerateContext("arith.mult.area_model", generator.GeneratorContext{Seed: int64(5960 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "What is the total product?") {
			t.Fatalf("area_model KP 2 unexpected prompt: %q", p2.Question)
		}
	}

	// 8. arith.mult.two_by_two: KP 1 direct 2x2, KP 2 word problem, KP 3 rounded-tens estimate.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{Seed: int64(6000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(p1.Question, "What is ") || !strings.Contains(p1.Explanation, "four partial products") {
			t.Fatalf("two_by_two KP 1 unexpected prompt/expl: %q | %q", p1.Question, p1.Explanation)
		}
		p2, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{Seed: int64(6060 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "How many ") {
			t.Fatalf("two_by_two KP 2 expected word context: %q", p2.Question)
		}
		p3, err := reg.GenerateContext("arith.mult.two_by_two", generator.GeneratorContext{Seed: int64(6090 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		est, err := strconv.Atoi(p3.Answer)
		if err != nil || est%100 != 0 || !strings.Contains(p3.Question, "Round each factor to the nearest ten") {
			t.Fatalf("two_by_two KP 3 expected rounded-tens estimate multiple of 100, got ans=%q q=%q", p3.Answer, p3.Question)
		}
	}

	// 9. arith.ops.doubling_halving: 3 completely disjoint pair sets across KP 1 (rewrite MC), KP 2 (missing factor blank), KP 3 (mental product).
	dhBatch, err := reg.BatchGenerateContext("arith.ops.doubling_halving", 6, generator.GeneratorContext{Seed: 6100, KPOrdinal: 1})
	if err != nil || len(dhBatch) != 6 {
		t.Fatalf("doubling_halving KP 1 expected 6 unique MC stems, got %d err=%v", len(dhBatch), err)
	}
	normPair := func(a, b string) string {
		ai, _ := strconv.Atoi(a)
		bi, _ := strconv.Atoi(b)
		if ai > bi {
			ai, bi = bi, ai
		}
		return strconv.Itoa(ai) + "x" + strconv.Itoa(bi)
	}
	setA := map[string]bool{
		normPair("16", "25"): true,
		normPair("14", "5"):  true,
		normPair("18", "15"): true,
		normPair("24", "25"): true,
		normPair("28", "5"):  true,
		normPair("16", "35"): true,
		normPair("12", "25"): true,
	}
	setB := map[string]bool{}
	for i := 0; i < 60; i++ {
		p2, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(6160 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "What number goes in the blank?") {
			t.Fatalf("doubling_halving KP 2 expected missing-factor blank: %q", p2.Question)
		}
		k2 := normPair(p2.Facts["a"], p2.Facts["b"])
		if setA[k2] {
			t.Fatalf("doubling_halving KP 2 overlapped KP 1 / worked pair %s: %q", k2, p2.Question)
		}
		setB[k2] = true
	}
	for i := 0; i < 60; i++ {
		p3, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(6190 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		k3 := normPair(p3.Facts["a"], p3.Facts["b"])
		if setA[k3] || setB[k3] {
			t.Fatalf("doubling_halving KP 3 overlapped KP 1/KP 2/worked pair %s: %q", k3, p3.Question)
		}
		if !strings.Contains(p3.Explanation, "Halve ") || !strings.Contains(p3.Explanation, "double ") {
			t.Fatalf("doubling_halving KP 3 missing concrete halve/double steps: %q", p3.Explanation)
		}
	}

	dhBatch2, err := reg.BatchGenerateContext("arith.ops.doubling_halving", 8, generator.GeneratorContext{Seed: 6150, KPOrdinal: 2})
	if err != nil || len(dhBatch2) != 8 {
		t.Fatalf("doubling_halving KP 2 expected 8 unique canonical stems, got %d err=%v", len(dhBatch2), err)
	}
	seenB := map[string]bool{}
	for _, p := range dhBatch2 {
		k := normPair(p.Facts["a"], p.Facts["b"])
		if seenB[k] {
			t.Fatalf("doubling_halving KP 2 batch repeated unordered pair %s: %q", k, p.Question)
		}
		seenB[k] = true
	}
	dhBatch3, err := reg.BatchGenerateContext("arith.ops.doubling_halving", 8, generator.GeneratorContext{Seed: 6180, KPOrdinal: 3})
	if err != nil || len(dhBatch3) != 8 {
		t.Fatalf("doubling_halving KP 3 expected 8 unique canonical stems, got %d err=%v", len(dhBatch3), err)
	}
	seenC := map[string]bool{}
	for _, p := range dhBatch3 {
		k := normPair(p.Facts["a"], p.Facts["b"])
		if seenC[k] {
			t.Fatalf("doubling_halving KP 3 batch repeated unordered pair %s: %q", k, p.Question)
		}
		seenC[k] = true
	}

	// 10. arith.ops.fact_families: KP 1 missing factor, KP 2 matching equation MC defeating "starts with product" shortcut.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.ops.fact_families", generator.GeneratorContext{Seed: int64(6200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "What is the other factor?") {
			t.Fatalf("fact_families KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Question, "product is 48 and one factor is 6") || strings.Contains(p1.Question, "product is 48 and one factor is 8") {
			t.Fatalf("fact_families KP 1 echoed worked 6x8=48: %q", p1.Question)
		}

		p2, err := reg.GenerateContext("arith.ops.fact_families", generator.GeneratorContext{Seed: int64(6260 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		opts2 := generator.ChoiceOptions(p2.Question)
		if len(opts2) != 4 || !strings.Contains(p2.Question, "EXACT same fact family") {
			t.Fatalf("fact_families KP 2 expected 4-choice MC: %q", p2.Question)
		}
		// Extract product from stem ("... = PROD belongs") and assert >= 2 choices start with "PROD ÷".
		eqIdx := strings.Index(p2.Question, " = ")
		belIdx := strings.Index(p2.Question, " belongs")
		prodStr := p2.Question[eqIdx+3 : belIdx]
		prodDivCount := 0
		for _, o := range opts2 {
			if strings.HasPrefix(o, prodStr+" ÷ ") {
				prodDivCount++
			}
		}
		if prodDivCount < 2 {
			t.Fatalf("fact_families KP 2 must include >=2 divisions starting with product %s to defeat shortcut, got %d: %q", prodStr, prodDivCount, p2.Question)
		}
		mulCount, divCount := 0, 0
		for _, o := range opts2 {
			if strings.Contains(o, " x ") {
				mulCount++
			}
			if strings.Contains(o, " ÷ ") {
				divCount++
			}
		}
		if mulCount != 2 || divCount != 2 {
			t.Fatalf("fact_families KP 2 must keep exact 2x2 operator symmetry, got mul=%d div=%d: %q", mulCount, divCount, p2.Question)
		}
	}
	seenFF := map[string]bool{}
	ffByOptSet := map[string]map[string]bool{}
	for i := 0; i < 600; i++ {
		p2, err := reg.GenerateContext("arith.ops.fact_families", generator.GeneratorContext{Seed: int64(72000 + i), KPOrdinal: 2, Grade4: true})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p2.Question, "6 x 8 = 48") || strings.Contains(p2.Question, "8 x 6 = 48") {
			t.Fatalf("fact_families KP 2 echoed worked 6x8=48: %q", p2.Question)
		}
		seenFF[generator.QuestionStem(p2.Question)] = true
		opts := generator.ChoiceOptions(p2.Question)
		var sortedOpts []string
		// Verify all 4 choices are mathematically true equations from 4 disjoint factor pairs
		// (closing the stem-blind multiplication/division result-matching shortcut completely).
		seenPairs := map[string]bool{}
		var mulResults, divResults []int
		var mulFirsts []int
		for _, o := range opts {
			sortedOpts = append(sortedOpts, o)
			var x, y, z int
			if n, _ := fmt.Sscanf(o, "%d ÷ %d = %d", &x, &y, &z); n == 3 {
				if y == 0 || y*z != x {
					t.Fatalf("fact_families KP 2 non-true division option %q in %q", o, p2.Question)
				}
				lo, hi := y, z
				if lo > hi {
					lo, hi = hi, lo
				}
				pk := fmt.Sprintf("%d,%d", lo, hi)
				if seenPairs[pk] {
					t.Fatalf("fact_families KP 2 reused factor pair %s across options in %q", pk, p2.Question)
				}
				seenPairs[pk] = true
				divResults = append(divResults, z)
			} else if n, _ := fmt.Sscanf(o, "%d x %d = %d", &x, &y, &z); n == 3 {
				if x*y != z {
					t.Fatalf("fact_families KP 2 non-true multiplication option %q in %q", o, p2.Question)
				}
				lo, hi := x, y
				if lo > hi {
					lo, hi = hi, lo
				}
				pk := fmt.Sprintf("%d,%d", lo, hi)
				if seenPairs[pk] {
					t.Fatalf("fact_families KP 2 reused factor pair %s across options in %q", pk, p2.Question)
				}
				seenPairs[pk] = true
				mulResults = append(mulResults, z)
				mulFirsts = append(mulFirsts, x)
			} else {
				t.Fatalf("fact_families KP 2 unparseable option %q", o)
			}
		}
		for _, dr := range divResults {
			for _, mr := range mulResults {
				if dr == mr {
					t.Fatalf("fact_families KP 2 division result matched multiplication result in %q", p2.Question)
				}
			}
			for _, mf := range mulFirsts {
				if dr == mf {
					t.Fatalf("fact_families KP 2 division result matched multiplication first factor in %q", p2.Question)
				}
			}
		}
		sort.Strings(sortedOpts)
		key := strings.Join(sortedOpts, " | ")
		if ffByOptSet[key] == nil {
			ffByOptSet[key] = map[string]bool{}
		}
		ansText := opts[p2.Answer]
		if ansText == "" {
			ansText = p2.Answer
		}
		ffByOptSet[key][ansText] = true
	}
	if len(seenFF) < 45 {
		t.Fatalf("fact_families KP 2 distinct stems = %d, want >= 45", len(seenFF))
	}
	multiKeySets := 0
	for _, ansSet := range ffByOptSet {
		if len(ansSet) >= 2 {
			multiKeySets++
		}
	}
	if multiKeySets == 0 {
		t.Fatalf("expected identical fact_families KP 2 option sets to map to multiple keys across stems")
	}

	// Flag-off parity: upstream generators keep original behavior when Grade4 is false.
	offReg := generator.NewRegistry()
	Register(offReg)
	offReg.SetSolutions(loader)
	pOff, err := offReg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: 42, KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pOff.Question, "Use the double of") {
		t.Fatalf("flag-off doubling_halving changed unexpectedly: %q", pOff.Question)
	}
	pAreaOff, err := offReg.GenerateContext("arith.mult.area_model", generator.GeneratorContext{Seed: 42, KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pAreaOff.Question, "A rectangle has side lengths") {
		t.Fatalf("flag-off area_model changed unexpectedly: %q", pAreaOff.Question)
	}
}
