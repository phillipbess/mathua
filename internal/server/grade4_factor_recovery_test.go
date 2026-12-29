package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
)

func checkFactorDirection(t *testing.T, eng *engine.Engine) {
	t.Helper()
	const list = "List all factors of 83. Answer with numbers separated by commas."
	const target = "What is the smallest multiple of 4 that is greater than or equal to 77? (enter a number)"
	const choose = "Which number is a factor of 32?\n\nA) 20\n\nB) 16\n\nC) 34\n\nD) 19"
	for _, c := range []struct{ cid, question, expected, answer, need, ban string }{
		{"arith.factor.find", list, "1,83", "83,166,249", "multiples of 83", "1, 83"},
		{"arith.factor.find", list, "1,83", "83,167,249", "larger than 83", "multiples of 83"},
		{"arith.factor.multiple", target, "80", "2", "factor of 4", "80"},
		{"arith.factor.multiple", target, "80", "3", "less than 77", "factor of 4"},
		{"arith.factor.multiple", target, "80", "4", "less than 77", "not a multiple"},
		{"arith.factor.multiple", choose, "16", "C", "positive multiples", "16"},
	} {
		r := eng.GradeAnswerForQuestion(c.cid, c.question, c.expected, c.answer)
		if r.Correct || !strings.Contains(r.Diagnosis, c.need) || strings.Contains(r.Diagnosis, c.ban) || strings.Contains(strings.ToLower(r.Diagnosis), "you thought") {
			t.Errorf("%q: need %q without %q, got %q", c.answer, c.need, c.ban, r.Diagnosis)
		}
	}
	if !eng.GradeAnswerForQuestion("arith.factor.find", list, "1,83", "83,1").Correct || !eng.GradeAnswerForQuestion("arith.factor.multiple", target, "80", "80").Correct {
		t.Fatal("correct factor or multiple rejected")
	}
}

func TestGrade4FactorContrastSentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	who := quietQueueLearner(t, h)
	checkFactorDirection(t, h.app.eng)
	reg := generator.NewRegistry()
	genall.Register(reg)
	primeSeen := map[int]bool{}
	for i := 0; i < 800; i++ {
		p, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{Grade4: true, KPOrdinal: 1, Seed: int64(177000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if _, err := fmt.Sscanf(p.Question, "List all factors of %d.", &n); err != nil || n < 10 || n > 100 {
			t.Fatal("bad factor generator")
		}
		prime := true
		firstTooBig := 2
		for ; firstTooBig*firstTooBig <= n; firstTooBig++ {
			if n%firstTooBig == 0 {
				prime = false
			}
		}
		if !prime {
			if strings.Contains(p.Explanation, "only pair") {
				t.Fatalf("false prime %d", n)
			}
			continue
		}
		if primeSeen[n] {
			continue
		}
		primeSeen[n] = true
		bound := fmt.Sprintf("%d x %d = %d", firstTooBig, firstTooBig, firstTooBig*firstTooBig)
		if !strings.Contains(p.Explanation, bound) || !strings.Contains(p.Explanation, fmt.Sprintf("2 through %d", firstTooBig-1)) {
			t.Errorf("prime %d has no valid stopping check: %s", n, p.Explanation)
		}
	}
	if !primeSeen[83] || len(primeSeen) != 21 {
		t.Fatalf("wanted all 21 primes from 11 to 97: %d", len(primeSeen))
	}
	for _, c := range []struct {
		cid, focus string
		kp         int
	}{{"arith.factor.even_odd", "ones_contrast", 1}, {"arith.factor.multiple", "factor_contrast", 2}} {
		for seed := 101; seed <= 105; seed++ {
			path := fmt.Sprintf("/api/lessons/%s/practice?kp_ordinal=%d&focus=%s&count=3&seed=%d", c.cid, c.kp, c.focus, seed)
			rows, _ := auditDecodeMap(t, familyRequest(t, h, who, "GET", path, "", 200))["questions"].([]any)
			if len(rows) != 3 {
				t.Fatalf("%s produced %d retries", c.focus, len(rows))
			}
			seen := map[string]bool{}
			for _, raw := range rows {
				q := raw.(map[string]any)["question"].(string)
				stem := generator.QuestionStem(q)
				if seen[stem] {
					t.Fatalf("repeat %s", stem)
				}
				seen[stem] = true
				var n int
				if c.focus == "ones_contrast" {
					if _, err := fmt.Sscanf(stem, "Is %d even or odd?", &n); err != nil || n < 10 || n > 99 || n/10%2 == n%2 {
						t.Fatalf("tens digit can answer %q", q)
					}
					continue
				}
				if _, err := fmt.Sscanf(stem, "Which number is a factor of %d?", &n); err != nil || n <= 0 {
					t.Fatalf("wrong factor contrast %q", q)
				}
				hits := 0
				for _, choice := range generator.ChoiceOptions(q) {
					var v int
					if _, err := fmt.Sscanf(choice, "%d", &v); err != nil || v <= 0 {
						t.Fatalf("invalid factor choice %s", choice)
					}
					if n%v == 0 {
						hits++
						if 2*v == n {
							t.Fatalf("halving can answer %q", q)
						}
					}
				}
				if hits != 1 {
					t.Fatalf("need one factor in %q", q)
				}
			}
		}
	}
}
