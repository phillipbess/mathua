package arithmetic

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestGrade4Batch6GeneratorsAndKPIsolation(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	reg.SetGrade4(true)

	// 1. arith.place.tens: KP 1 samples both tens and ones (excl worked 47/74/33 and KP 2 numbers); KP 2 has 6 unique MC stems.
	sawTens, sawOnes := false, false
	reservedTens := map[string]bool{"47": true, "74": true, "33": true, "36": true, "63": true, "52": true, "25": true, "44": true, "58": true, "29": true, "92": true, "60": true}
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.place.tens", generator.GeneratorContext{Seed: int64(7100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if reservedTens[p1.Facts["n"]] {
			t.Fatalf("place.tens KP 1 overlapped worked/KP 2 number %s: %q", p1.Facts["n"], p1.Question)
		}
		if p1.Facts["label"] == "tens" {
			sawTens = true
		} else if p1.Facts["label"] == "ones" {
			sawOnes = true
		}
	}
	if !sawTens || !sawOnes {
		t.Fatalf("place.tens KP 1 must sample both tens and ones places: tens=%v ones=%v", sawTens, sawOnes)
	}
	tensBatch, err := reg.BatchGenerateContext("arith.place.tens", 6, generator.GeneratorContext{Seed: 7190, KPOrdinal: 2})
	if err != nil || len(tensBatch) != 6 {
		t.Fatalf("place.tens KP 2 expected 6 unique MC stems, got %d err=%v", len(tensBatch), err)
	}

	// 2. arith.place.expanded: KP 1 mixes 2/3/4 nonzero parts (odd thousands, excl 4305, 6048); KP 2 recombines (even thousands -> zero cross-KP overlap).
	saw2, saw3, saw4 := false, false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(7200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if p1.Facts["n"] == "4305" || p1.Facts["n"] == "6048" {
			t.Fatalf("place.expanded KP 1 echoed worked number: %q", p1.Question)
		}
		parts := strings.Split(p1.Answer, ",")
		switch len(parts) {
		case 2:
			saw2 = true
		case 3:
			saw3 = true
		case 4:
			saw4 = true
		default:
			t.Fatalf("place.expanded KP 1 unexpected part count %d: ans=%q", len(parts), p1.Answer)
		}

		p2, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(7280 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if p2.Facts["n"] == "4305" || p2.Facts["n"] == "6048" {
			t.Fatalf("place.expanded KP 2 echoed worked number: %q", p2.Question)
		}
		if strings.Contains(p2.Answer, ",") || !strings.Contains(p2.Question, "single whole number") {
			t.Fatalf("place.expanded KP 2 unexpected prompt/ans: %q | %q", p2.Question, p2.Answer)
		}
	}
	if !saw2 || !saw3 || !saw4 {
		t.Fatalf("place.expanded KP 1 must mix 2, 3 and 4 nonzero parts: 2=%v 3=%v 4=%v", saw2, saw3, saw4)
	}

	// 3. arith.compare.whole: KP 1 mixes <, >, = AND false expanded "+" traps on BOTH left and right; KP 2 uses semicolons.
	sawLT, sawGT, sawEQ, sawFalsePlusLeft, sawFalsePlusRight := false, false, false, false, false
	for i := 0; i < 120; i++ {
		p1, err := reg.GenerateContext("arith.compare.whole", generator.GeneratorContext{Seed: int64(7300 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p1.Explanation, " 00 <") || strings.Contains(p1.Explanation, "> 00,") {
			t.Fatalf("compare.whole KP 1 emitted malformed 00 tens: %q", p1.Explanation)
		}
		op := p1.Facts["op"]
		switch op {
		case "<":
			sawLT = true
		case ">":
			sawGT = true
		case "=":
			sawEQ = true
		}
		if strings.Contains(p1.Facts["left"], " + ") && op != "=" {
			sawFalsePlusLeft = true
		}
		if strings.Contains(p1.Facts["right"], " + ") && op != "=" {
			sawFalsePlusRight = true
		}
		p2, err := reg.GenerateContext("arith.compare.whole", generator.GeneratorContext{Seed: int64(7400 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "; ") {
			t.Fatalf("compare.whole KP 2 must separate displayed numbers with semicolons: %q", p2.Question)
		}
	}
	if !sawLT || !sawGT || !sawEQ || !sawFalsePlusLeft || !sawFalsePlusRight {
		t.Fatalf("compare.whole KP 1 missing coverage: <=%v >=%v ==%v falsePlusL=%v falsePlusR=%v", sawLT, sawGT, sawEQ, sawFalsePlusLeft, sawFalsePlusRight)
	}

	// 4. arith.estimate.sum: KP 1 sums, KP 2 differences, NEVER a±b == ra±rb, NEVER x00 or x50.
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.estimate.sum", generator.GeneratorContext{Seed: int64(7500 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(p1.Facts["a"])
		b1, _ := strconv.Atoi(p1.Facts["b"])
		est1, _ := strconv.Atoi(p1.Answer)
		if a1%100 == 0 || a1%100 == 50 || b1%100 == 0 || b1%100 == 50 || a1+b1 == est1 {
			t.Fatalf("estimate.sum KP 1 bad boundary/exact-equals-estimate: a=%d b=%d est=%d", a1, b1, est1)
		}
		if (a1 == 382 && b1 == 419) || (a1 == 419 && b1 == 382) {
			t.Fatalf("estimate.sum KP 1 echoed worked 382+419")
		}

		p2, err := reg.GenerateContext("arith.estimate.sum", generator.GeneratorContext{Seed: int64(7580 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		est2, _ := strconv.Atoi(p2.Answer)
		if a2%100 == 0 || a2%100 == 50 || b2%100 == 0 || b2%100 == 50 || a2-b2 == est2 || est2 <= 0 {
			t.Fatalf("estimate.sum KP 2 bad boundary/exact-equals-estimate: a=%d b=%d est=%d", a2, b2, est2)
		}
		if (a2 == 684 && b2 == 219) || (a2 == 718 && b2 == 289) {
			t.Fatalf("estimate.sum KP 2 echoed worked example %d-%d", a2, b2)
		}
	}

	// 5. arith.add.missing_addend: strictly no-carry / no-borrow, alternates blank left & right in KP 1.
	sawBlankFirst, sawBlankSecond := false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.add.missing_addend", generator.GeneratorContext{Seed: int64(7600 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(p1.Question, "___ + ") {
			sawBlankFirst = true
		} else if strings.Contains(p1.Question, " + ___ = ") {
			sawBlankSecond = true
		} else {
			t.Fatalf("missing_addend KP 1 unexpected prompt: %q", p1.Question)
		}
		if strings.Contains(p1.Question, "34") && strings.Contains(p1.Question, "79") {
			t.Fatalf("missing_addend KP 1 echoed worked 34+45=79: %q", p1.Question)
		}
		p2, err := reg.GenerateContext("arith.add.missing_addend", generator.GeneratorContext{Seed: int64(7680 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p2.Question, "?") {
			t.Fatalf("missing_addend KP 2 unexpected prompt: %q", p2.Question)
		}
	}
	if !sawBlankFirst || !sawBlankSecond {
		t.Fatalf("missing_addend KP 1 must alternate blank position: first=%v second=%v", sawBlankFirst, sawBlankSecond)
	}

	// 6. arith.ops.making_ten: 3 completely disjoint pools (tens digits 0/1/4 vs 2/5 vs 3/6), KP 2 b > need && left != need.
	seenA := map[string]bool{"8": true, "28": true}
	seenB := map[string]bool{}
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(7700 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p1.Question, "(") && !strings.Contains(p1.Question, "(enter") {
			t.Fatalf("making_ten KP 1 leaked target ten in parentheses: %q", p1.Question)
		}
		seenA[p1.Facts["a"]] = true

		p2, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(7760 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		need2, _ := strconv.Atoi(p2.Facts["need"])
		left2, _ := strconv.Atoi(p2.Facts["leftover"])
		if b2 <= need2 || left2 <= 0 || left2 == need2 {
			t.Fatalf("making_ten KP 2 invalid split a=%d b=%d need=%d left=%d", a2, b2, need2, left2)
		}
		if seenA[p2.Facts["a"]] {
			t.Fatalf("making_ten KP 2 overlapped KP 1/worked a=%s", p2.Facts["a"])
		}
		seenB[p2.Facts["a"]] = true

		p3, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(7820 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if seenA[p3.Facts["a"]] || seenB[p3.Facts["a"]] {
			t.Fatalf("making_ten KP 3 overlapped KP 1/2/worked a=%s", p3.Facts["a"])
		}
	}

	// 7. arith.sub.double: strictly no regrouping (onesA >= onesB), samples onesA == onesB and onesB == 0, comparison smaller-first in KP 2.
	sawZeroOnes, sawTensSub, sawSmallFirst := false, false, false
	for i := 0; i < 100; i++ {
		p1, err := reg.GenerateContext("arith.sub.double", generator.GeneratorContext{Seed: int64(7900 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p1.Facts["a"])
		b, _ := strconv.Atoi(p1.Facts["b"])
		if a%10 < b%10 || a/10 <= b/10 {
			t.Fatalf("sub.double KP 1 violated no-borrow invariant: %d - %d", a, b)
		}
		if a%10 == b%10 {
			sawZeroOnes = true
		}
		if b%10 == 0 {
			sawTensSub = true
		}
		p2, err := reg.GenerateContext("arith.sub.double", generator.GeneratorContext{Seed: int64(8000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		if a2%10 < b2%10 {
			t.Fatalf("sub.double KP 2 violated no-borrow invariant: %d - %d", a2, b2)
		}
		if strings.Contains(p2.Question, "How many more shells did Leo collect") {
			sawSmallFirst = true
		}
	}
	if !sawZeroOnes || !sawTensSub || !sawSmallFirst {
		t.Fatalf("sub.double missing boundary coverage: zeroOnes=%v tensSub=%v smallFirst=%v", sawZeroOnes, sawTensSub, sawSmallFirst)
	}

	// 8. arith.order_ops.basic: balances 50% mul-right (a+b*c, d-b*c) and 50% mul-left (a*b+c, a*b-c); zero PEMDAS jargon; 6 unique KP 2 MC stems.
	sawAddR, sawSubR, sawMulAddL, sawMulSubL := false, false, false, false
	for i := 0; i < 120; i++ {
		p1, err := reg.GenerateContext("arith.order_ops.basic", generator.GeneratorContext{Seed: int64(8100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToUpper(p1.Question+" "+p1.Explanation), "PEMDAS") {
			t.Fatalf("order_ops.basic leaked PEMDAS jargon: %q | %q", p1.Question, p1.Explanation)
		}
		xIdx := strings.Index(p1.Question, " x ")
		pIdx := strings.Index(p1.Question, " + ")
		mIdx := strings.Index(p1.Question, " - ")
		if mIdx >= 0 && mIdx < xIdx {
			sawSubR = true
		} else if mIdx >= 0 && xIdx < mIdx {
			sawMulSubL = true
		} else if pIdx >= 0 && xIdx < pIdx {
			sawMulAddL = true
		} else {
			sawAddR = true
		}
	}
	if !sawAddR || !sawSubR || !sawMulAddL || !sawMulSubL {
		t.Fatalf("order_ops.basic KP 1 must mix all 4 shapes: addR=%v subR=%v mulAddL=%v mulSubL=%v", sawAddR, sawSubR, sawMulAddL, sawMulSubL)
	}
	ooBatch, err := reg.BatchGenerateContext("arith.order_ops.basic", 6, generator.GeneratorContext{Seed: 8190, KPOrdinal: 2})
	if err != nil || len(ooBatch) != 6 {
		t.Fatalf("order_ops.basic KP 2 expected 6 unique MC stems, got %d err=%v", len(ooBatch), err)
	}

	// 9. arith.time.elapsed: 12-hour a.m./p.m. hours 1..10, multiples of 5, both crossing and within-hour, excl 2:45->3:20.
	sawCross, sawSame := false, false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.time.elapsed", generator.GeneratorContext{Seed: int64(8200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		sH, _ := strconv.Atoi(p1.Facts["start_h"])
		sM, _ := strconv.Atoi(p1.Facts["start_m"])
		eH, _ := strconv.Atoi(p1.Facts["end_h"])
		eM, _ := strconv.Atoi(p1.Facts["end_m"])
		if sH < 1 || sH > 10 || sM%5 != 0 || eM%5 != 0 || sM == 0 || eM == 0 {
			t.Fatalf("time.elapsed KP 1 boundary violation: %d:%02d -> %d:%02d", sH, sM, eH, eM)
		}
		if sH == 2 && sM == 45 && eH == 3 && eM == 20 {
			t.Fatalf("time.elapsed KP 1 echoed worked 2:45->3:20")
		}
		if eH > sH {
			sawCross = true
		} else {
			sawSame = true
		}
	}
	if !sawCross || !sawSame {
		t.Fatalf("time.elapsed KP 1 must sample both crossing and within-hour: cross=%v same=%v", sawCross, sawSame)
	}
	timeBatch, err := reg.BatchGenerateContext("arith.time.elapsed", 6, generator.GeneratorContext{Seed: 8290, KPOrdinal: 2})
	if err != nil || len(timeBatch) != 6 {
		t.Fatalf("time.elapsed KP 2 expected 6 unique MC stems, got %d err=%v", len(timeBatch), err)
	}

	// 10. arith.money.change: realistic $5/$10/$20 bills, change 15..295 cents, includes non-quarter prices, escaped \$ in stems.
	sawNonQuarter := false
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("arith.money.change", generator.GeneratorContext{Seed: int64(8300 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		ch, _ := strconv.Atoi(p1.Answer)
		if ch < 15 || ch > 295 {
			t.Fatalf("money.change KP 1 out of realistic 15..295 cents range: %d (%q)", ch, p1.Question)
		}
		if ch%25 != 0 {
			sawNonQuarter = true
		}
		if !strings.Contains(p1.Question, `\$`) {
			t.Fatalf("money.change KP 1 must escape currency dollar signs for KatexContent: %q", p1.Question)
		}
	}
	if !sawNonQuarter {
		t.Fatalf("money.change KP 1 never sampled a non-quarter price")
	}
	moneyBatch, err := reg.BatchGenerateContext("arith.money.change", 6, generator.GeneratorContext{Seed: 8390, KPOrdinal: 2})
	if err != nil || len(moneyBatch) != 6 {
		t.Fatalf("money.change KP 2 expected 6 unique MC stems, got %d err=%v", len(moneyBatch), err)
	}

	// Flag-off parity: upstream generators keep original behavior when Grade4 is false.
	offReg := generator.NewRegistry()
	Register(offReg)
	offReg.SetSolutions(loader)
	pTimeOff, err := offReg.GenerateContext("arith.time.elapsed", generator.GeneratorContext{Seed: 42, KPOrdinal: 2})
	if err != nil || !strings.Contains(pTimeOff.Question, "minutes after midnight") {
		t.Fatalf("flag-off time.elapsed changed unexpectedly: %v %+v", err, pTimeOff)
	}
	pOrderOff, err := offReg.GenerateContext("arith.order_ops.basic", generator.GeneratorContext{Seed: 42, KPOrdinal: 1})
	if err != nil || !strings.Contains(pOrderOff.Explanation, "PEMDAS") {
		t.Fatalf("flag-off order_ops.basic changed unexpectedly: %v %+v", err, pOrderOff)
	}
}
