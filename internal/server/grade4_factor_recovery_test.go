package server

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
)

func checkFactorDirection(t *testing.T, eng *engine.Engine) {
	t.Helper()
	const list = "List all factors of 83. Answer with numbers separated by commas."
	const target = "What is the smallest multiple of 4 that is greater than or equal to 77? (enter a number)"
	const pair = "Which pair is a factor pair of 90?\n\nA) 2 and 46\n\nB) 3 and 46\n\nC) 3 and 45\n\nD) 2 and 45"
	const multiples = "Which list contains ONLY multiples of 4?\n\nA) 28, 32, 40, 49\n\nB) 37, 46, 55, 64\n\nC) 32, 36, 44, 56\n\nD) 43, 48, 52, 60"
	const choose = "Which number is a factor of 32?\n\nA) 20\n\nB) 16\n\nC) 34\n\nD) 19"
	for _, c := range []struct{ cid, question, expected, answer, need, ban string }{
		{"arith.factor.find", pair, "2 and 45", "C", "3 x 45 = 135", "2 and 45"},
		{"arith.factor.find", pair, "2 and 45", "B", "3 x 46 = 138", "both divide"},
		{"arith.factor.multiple", multiples, "32, 36, 44, 56", "A", "4 x 12 = 48", "56"},
		{"arith.factor.multiple", multiples, "32, 36, 44, 56", "D", "43", "49"},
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
	checkParityRecovery(t, h, who)
	checkFactorRetries(t, h, who)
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

func checkParityRecovery(t *testing.T, h *restartHost, who restartIdentity) {
	t.Helper()
	session, err := h.db.CreateSession(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(-time.Minute)
	for i, c := range []struct {
		kp             int
		prompt, answer string
	}{
		{1, "Is 58 even or odd?", "Even"},
		{1, "Is 67 even or odd?", "Odd"},
		{2, "Without adding all the digits, is the sum 53 + 41 even or odd?", "Even"},
		{2, "Without adding the two numbers, is the sum 24 + 13 even or odd?", "Odd"},
		{3, "Without multiplying out the full product, is 17 x 5 even or odd?", "Odd"},
		{3, "Without multiplying out the full product, is 17 x 6 even or odd?", "Even"},
	} {
		if _, err := h.db.RecordAttempt(storage.AttemptEntry{SessionID: session.ID, StudentID: who.ID, ConceptID: "arith.factor.even_odd", Source: "practice", Question: c.prompt, Answer: c.answer, Expected: c.answer, Correct: true, Timestamp: now.Add(time.Duration(i) * time.Second)}); err != nil {
			t.Fatal(err)
		}
		for seed := 171; seed < 176; seed++ {
			path := fmt.Sprintf("/api/lessons/arith.factor.even_odd/practice?kp_ordinal=%d&count=1&focus=parity_contrast&seed=%d", c.kp, seed)
			rows, _ := auditDecodeMap(t, familyRequest(t, h, who, "GET", path, "", 200))["questions"].([]any)
			if len(rows) != 1 {
				t.Fatal("expected one recovery prompt")
			}
			item := rows[0].(map[string]any)
			q := generator.QuestionStem(item["question"].(string))
			var a, b, v int
			switch c.kp {
			case 1:
				_, err = fmt.Sscanf(q, "Is %d even or odd?", &a)
				v = a
				if a < 10 || a/10%2 == a%2 {
					t.Errorf("tens shortcut: %s", q)
				}
			case 2:
				_, err = fmt.Sscanf(q, "Without adding the two numbers, is the sum %d + %d even or odd?", &a, &b)
				v = a + b
			case 3:
				_, err = fmt.Sscanf(q, "Without multiplying out the full product, is %d x %d even or odd?", &a, &b)
				v = a * b
			}
			if err != nil || (v%2 == 0) == (c.answer == "Even") || item["answer"] != nil || item["expected"] != nil {
				t.Errorf("wrong contrast after %s: %s (parse %v)", c.prompt, q, err)
			}
		}
	}
}

// Require a fresh item with the property at issue, not just another item in
// the section. Check the actual words served, independently of generator tags.
func checkFactorRetries(t *testing.T, h *restartHost, who restartIdentity) {
	t.Helper()
	for _, c := range []struct {
		cid, focus string
		kp         int
	}{
		{"arith.factor.multiple", "inclusive_multiple", 1},
		{"arith.factor.multiple", "multiple_list", 2},
		{"arith.factor.find", "square_factors", 1},
	} {
		for seed := 11; seed <= 15; seed++ {
			path := fmt.Sprintf("/api/lessons/%s/practice?kp_ordinal=%d&focus=%s&seed=%d&count=3", c.cid, c.kp, c.focus, seed)
			items, _ := auditDecodeMap(t, familyRequest(t, h, who, "GET", path, "", 200))["questions"].([]any)
			if len(items) != 3 {
				t.Fatalf("%s returned %d items", c.focus, len(items))
			}
			seen := map[string]bool{}
			for _, v := range items {
				q := v.(map[string]any)["question"].(string)
				stem := generator.QuestionStem(q)
				if seen[stem] {
					t.Fatalf("repeated on retry: %s", stem)
				}
				seen[stem] = true
				var a, b int
				good := false
				switch c.focus {
				case "inclusive_multiple":
					_, err := fmt.Sscanf(stem, "What is the smallest multiple of %d that is greater than or equal to %d?", &a, &b)
					good = err == nil && a > 0 && b >= a && b%a == 0
				case "multiple_list":
					good = strings.HasPrefix(stem, "Which list contains ONLY multiples of ") && strings.Contains(q, "D)")
				case "square_factors":
					_, err := fmt.Sscanf(stem, "List all factors of %d.", &a)
					for i := 4; i <= 10; i++ {
						good = good || (err == nil && i*i == a)
					}
				}
				if !good {
					t.Errorf("%s missed the original demand: %s", c.focus, stem)
					break
				}
			}
		}
	}
}
