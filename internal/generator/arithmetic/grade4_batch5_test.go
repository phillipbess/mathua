package arithmetic

import (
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

	// 1. arith.factor.even_odd: KP 1 even count, KP 2 sum MC, KP 3 product MC, zero "parity" jargon.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "How many of these numbers are even") {
			t.Fatalf("even_odd KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(strings.ToLower(p1.Question+" "+p1.Explanation), "parity") {
			t.Fatalf("even_odd KP 1 leaked parity jargon: %q | %q", p1.Question, p1.Explanation)
		}

		p2, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5160 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		opts2 := generator.ChoiceOptions(p2.Question)
		if !strings.Contains(p2.Question, "is the sum") || len(opts2) != 4 {
			t.Fatalf("even_odd KP 2 expected sum MC: %q", p2.Question)
		}
		ev2, od2 := 0, 0
		for _, o := range opts2 {
			if strings.HasPrefix(o, "Even,") {
				ev2++
			} else if strings.HasPrefix(o, "Odd,") {
				od2++
			}
		}
		if ev2 != 2 || od2 != 2 {
			t.Fatalf("even_odd KP 2 choices must balance 2 Even vs 2 Odd (defeat prefix exploit), got %d/%d: %q", ev2, od2, p2.Question)
		}

		p3, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(5220 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		opts3 := generator.ChoiceOptions(p3.Question)
		if !strings.Contains(p3.Question, "Without multiplying out") || len(opts3) != 4 {
			t.Fatalf("even_odd KP 3 expected product MC: %q", p3.Question)
		}
		if strings.Contains(p3.Question, "3 x 4") || strings.Contains(p3.Question, "4 x 3") || strings.Contains(p3.Question, "3 x 5") || strings.Contains(p3.Question, "5 x 3") {
			t.Fatalf("even_odd KP 3 echoed worked product: %q", p3.Question)
		}
		ev3, od3 := 0, 0
		for _, o := range opts3 {
			if strings.HasPrefix(o, "Even,") {
				ev3++
			} else if strings.HasPrefix(o, "Odd,") {
				od3++
			}
		}
		if ev3 != 2 || od3 != 2 {
			t.Fatalf("even_odd KP 3 choices must balance 2 Even vs 2 Odd, got %d/%d: %q", ev3, od3, p3.Question)
		}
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

	// 4. arith.factor.prime: KP 1 counts primes with odd composites, KP 2 tests 1/2/odd-composites MC.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.prime", generator.GeneratorContext{Seed: int64(5500 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "How many of these numbers are prime:") {
			t.Fatalf("factor.prime KP 1 unexpected prompt: %q", p1.Question)
		}
		ans, err := strconv.Atoi(p1.Answer)
		if err != nil || ans < 1 || ans > 3 {
			t.Fatalf("factor.prime KP 1 unexpected count %q for %q", p1.Answer, p1.Question)
		}
	}
	primeBatch, err := reg.BatchGenerateContext("arith.factor.prime", 6, generator.GeneratorContext{Seed: 5590, KPOrdinal: 2})
	if err != nil || len(primeBatch) != 6 {
		t.Fatalf("factor.prime KP 2 expected 6 unique MC stems, got %d err=%v", len(primeBatch), err)
	}

	// 5. arith.factor.composite: KP 1 defeats upstream size shortcut (small primes <25 AND large composites >50).
	sawSmallPrime, sawLargeComp := false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.factor.composite", generator.GeneratorContext{Seed: int64(5600 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "How many of these numbers are composite:") {
			t.Fatalf("factor.composite KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Explanation, "17 has only") || strings.Contains(p1.Explanation, "19 has only") || strings.Contains(p1.Explanation, "23 has only") {
			sawSmallPrime = true
		}
		if strings.Contains(p1.Explanation, "51 =") || strings.Contains(p1.Explanation, "55 =") || strings.Contains(p1.Explanation, "57 =") || strings.Contains(p1.Explanation, "63 =") {
			sawLargeComp = true
		}
	}
	if !sawSmallPrime || !sawLargeComp {
		t.Fatalf("factor.composite KP 1 failed overlapping-size check: smallPrime=%v largeComp=%v", sawSmallPrime, sawLargeComp)
	}
	compBatch, err := reg.BatchGenerateContext("arith.factor.composite", 6, generator.GeneratorContext{Seed: 5690, KPOrdinal: 2})
	if err != nil || len(compBatch) != 6 {
		t.Fatalf("factor.composite KP 2 expected 6 unique MC stems, got %d err=%v", len(compBatch), err)
	}

	// 6. arith.factor.divisibility: KP 1 (2/5/10), KP 2 (unique missing digit for 9), KP 3 (by 6).
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.factor.divisibility", generator.GeneratorContext{Seed: int64(5700 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "divisible by 2:") && !strings.Contains(p1.Question, "divisible by 5:") && !strings.Contains(p1.Question, "divisible by 10:") {
			t.Fatalf("divisibility KP 1 leaked non-2/5/10 divisor: %q", p1.Question)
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
		if !strings.Contains(p3.Question, "divisible by 6:") {
			t.Fatalf("divisibility KP 3 expected by-6 prompt: %q", p3.Question)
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

	// 8. arith.mult.two_by_two: KP 1 direct 2x2 with 4 partial products, KP 2 word problem, no 2-digit division.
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
	}

	// 9. arith.ops.doubling_halving: KP 1 equivalent rewrite MC, KP 2 curated even x 5-ending products (no 12x25).
	dhBatch, err := reg.BatchGenerateContext("arith.ops.doubling_halving", 6, generator.GeneratorContext{Seed: 6100, KPOrdinal: 1})
	if err != nil || len(dhBatch) != 6 {
		t.Fatalf("doubling_halving KP 1 expected 6 unique MC stems, got %d err=%v", len(dhBatch), err)
	}
	for i := 0; i < 60; i++ {
		p2, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(6160 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p2.Question, "12 x 25") || strings.Contains(p2.Question, "25 x 12") {
			t.Fatalf("doubling_halving KP 2 echoed worked 12 x 25: %q", p2.Question)
		}
		if !strings.Contains(p2.Explanation, "Halve ") || !strings.Contains(p2.Explanation, "double ") {
			t.Fatalf("doubling_halving KP 2 missing concrete halve/double steps: %q", p2.Explanation)
		}
	}

	// 10. arith.ops.fact_families: KP 1 missing factor (no spoiled answer), KP 2 matching equation MC (no 6x8=48).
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
		if len(generator.ChoiceOptions(p2.Question)) != 4 || !strings.Contains(p2.Question, "EXACT same fact family") {
			t.Fatalf("fact_families KP 2 expected 4-choice MC: %q", p2.Question)
		}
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
