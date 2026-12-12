package linalg

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func setupAudit006Wave24Harness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func parseW24AuditInt(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

// isPrimePower independently checks whether q = p^k for a prime p and k >= 1.
func isPrimePower(q int) bool {
	if q < 2 {
		return false
	}
	p := 0
	for d := 2; d*d <= q; d++ {
		if q%d == 0 {
			p = d
			break
		}
	}
	if p == 0 {
		return true
	}
	for q%p == 0 {
		q /= p
	}
	return q == 1
}

func TestAudit006DirectSumSummandWithinAmbientDim(t *testing.T) {
	reg, router := setupAudit006Wave24Harness(t)
	re := regexp.MustCompile(`A space of dimension (\d+) is the direct sum of a space of dimension (\d+) and a complement\.`)

	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("linalg.func.direct_sum", generator.GeneratorContext{
			Difficulty: 0.7,
			KPOrdinal:  1,
			Seed:       int64(1009 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if len(m) != 3 {
			t.Fatalf("draw %d: could not parse dimensions from %q", i, p.Question)
		}
		ambient := parseW24AuditInt(t, m[1])
		summand := parseW24AuditInt(t, m[2])
		if summand < 1 || summand >= ambient {
			t.Fatalf("draw %d: impossible direct sum with summand %d >= ambient %d (answer=%q): q=%q",
				i, summand, ambient, p.Answer, p.Question)
		}
		want := ambient - summand
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("draw %d: graded %q rejected complement dim %d: q=%q", i, p.Answer, want, p.Question)
		}
		if p.Facts["n"] != strconv.Itoa(ambient) || p.Facts["m"] != strconv.Itoa(summand) {
			t.Fatalf("draw %d: facts n=%q m=%q disagree with prompt (%d, %d)", i, p.Facts["n"], p.Facts["m"], ambient, summand)
		}
	}
}

func TestAudit006PfaffianValidFiniteFieldOrders(t *testing.T) {
	reg, router := setupAudit006Wave24Harness(t)
	kp2Re := regexp.MustCompile(`alternating matrix of order (\d+) over a field of (\d+) elements`)
	kp3Re := regexp.MustCompile(`alternating matrix of order (\d+) over a field of (\d+) elements is squared`)

	t.Run("kp2", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("linalg.ml.pfaffian", generator.GeneratorContext{
				Difficulty: 0.3,
				KPOrdinal:  2,
				Seed:       int64(1001 + i),
			})
			if err != nil {
				t.Fatalf("kp2 draw %d: generate: %v", i, err)
			}
			m := kp2Re.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("kp2 draw %d: could not parse order and field size from %q", i, p.Question)
			}
			order := parseW24AuditInt(t, m[1])
			q := parseW24AuditInt(t, m[2])
			if !isPrimePower(q) {
				t.Fatalf("kp2 draw %d: non-existent finite field of order %d: q=%q", i, q, p.Question)
			}
			if order <= 0 || order%2 != 0 {
				t.Fatalf("kp2 draw %d: order %d is not a positive even integer", i, order)
			}
			want := 1
			for k := 1; k <= order-1; k += 2 {
				want *= k
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("kp2 draw %d: graded %q rejected double factorial %d: q=%q", i, p.Answer, want, p.Question)
			}
			if p.Facts["q"] != strconv.Itoa(q) {
				t.Fatalf("kp2 draw %d: fact q=%q != prompt q=%d", i, p.Facts["q"], q)
			}
		}
	})

	t.Run("kp3", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("linalg.ml.pfaffian", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  3,
				Seed:       int64(1008 + i),
			})
			if err != nil {
				t.Fatalf("kp3 draw %d: generate: %v", i, err)
			}
			m := kp3Re.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("kp3 draw %d: could not parse order and field size from %q", i, p.Question)
			}
			q := parseW24AuditInt(t, m[2])
			if !isPrimePower(q) {
				t.Fatalf("kp3 draw %d: non-existent finite field of order %d: q=%q", i, q, p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, "2"); !res.Correct {
				t.Fatalf("kp3 draw %d: graded %q rejected 2: q=%q", i, p.Answer, p.Question)
			}
			if p.Facts["q"] != strconv.Itoa(q) {
				t.Fatalf("kp3 draw %d: fact q=%q != prompt q=%d", i, p.Facts["q"], q)
			}
		}
	})
}

func TestAudit006AlternatingValidFiniteFieldOrders(t *testing.T) {
	reg, router := setupAudit006Wave24Harness(t)
	re := regexp.MustCompile(`An alternating (\d+)-form over a field of (\d+) elements has how many orderings of its (\d+) arguments\?`)

	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("linalg.ml.alternating", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1001 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if len(m) != 4 {
			t.Fatalf("draw %d: could not parse k and field size from %q", i, p.Question)
		}
		k := parseW24AuditInt(t, m[1])
		q := parseW24AuditInt(t, m[2])
		k2 := parseW24AuditInt(t, m[3])
		if k != k2 {
			t.Fatalf("draw %d: mismatched arities %d vs %d in %q", i, k, k2, p.Question)
		}
		if !isPrimePower(q) {
			t.Fatalf("draw %d: non-existent finite field of order %d: q=%q", i, q, p.Question)
		}
		fact := 1
		for j := 2; j <= k; j++ {
			fact *= j
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(fact)); !res.Correct {
			t.Fatalf("draw %d: graded %q rejected %d!=%d: q=%q", i, p.Answer, k, fact, p.Question)
		}
		if p.Facts["q"] != strconv.Itoa(q) {
			t.Fatalf("draw %d: fact q=%q != prompt q=%d", i, p.Facts["q"], q)
		}
	}
}

func TestAudit006ForwardErrorKP2AsksQuestion(t *testing.T) {
	reg, router := setupAudit006Wave24Harness(t)
	re := regexp.MustCompile(`norm of a solution with (\d+) entries\.`)

	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("linalg.stab.forward_error", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1001 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		if !strings.Contains(p.Question, "?") {
			t.Fatalf("draw %d: KP2 prompt is a bare declarative sentence with no question: %q", i, p.Question)
		}
		if !strings.Contains(strings.ToLower(p.Question), "how many entries") {
			t.Fatalf("draw %d: KP2 prompt does not ask how many entries enter the norm: %q", i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if len(m) != 2 {
			t.Fatalf("draw %d: could not parse entry count from %q", i, p.Question)
		}
		n := parseW24AuditInt(t, m[1])
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(n)); !res.Correct {
			t.Fatalf("draw %d: graded %q rejected entry count %d: q=%q", i, p.Answer, n, p.Question)
		}
	}
}

func TestAudit006WedgeKP3RequiresAtLeastTwoVectors(t *testing.T) {
	reg, router := setupAudit006Wave24Harness(t)
	re := regexp.MustCompile(`A wedge of (\d+) vectors in a (\d+)-dimensional space`)

	for i := 0; i < 240; i++ {
		p, err := reg.GenerateContext("linalg.ml.wedge", generator.GeneratorContext{
			Difficulty: 0.9,
			KPOrdinal:  3,
			Seed:       int64(1005 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		if strings.Contains(p.Question, "of 1 vectors") {
			t.Fatalf("draw %d: ungrammatical and impossible 1-vector wedge: %q", i, p.Question)
		}
		m := re.FindStringSubmatch(p.Question)
		if len(m) != 3 {
			t.Fatalf("draw %d: could not parse k and n from %q", i, p.Question)
		}
		k := parseW24AuditInt(t, m[1])
		n := parseW24AuditInt(t, m[2])
		if k < 2 || k > n {
			t.Fatalf("draw %d: invalid wedge arity k=%d for ambient dim n=%d (need 2 <= k <= n): q=%q", i, k, n, p.Question)
		}
		if p.Facts["k"] != strconv.Itoa(k) || p.Facts["n"] != strconv.Itoa(n) {
			t.Fatalf("draw %d: facts k=%q n=%q disagree with prompt (%d, %d)", i, p.Facts["k"], p.Facts["n"], k, n)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, "0"); !res.Correct {
			t.Fatalf("draw %d: graded %q rejected 0: q=%q", i, p.Answer, p.Question)
		}
	}
}
