package server

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
)

func checkGrade4LessonInventoryAndDiagrams(t *testing.T, jargonRe *regexp.Regexp) {
	t.Helper()
	if len(grade4ReviewedLessons) != 73 {
		t.Fatalf("expected 73 non-Lantern reviewed lessons in grade4ReviewedLessons, got %d", len(grade4ReviewedLessons))
	}
	sectionCount := 0
	for cid, spec := range grade4ReviewedLessons {
		if !concepts.IsGrade4Approved(cid) {
			t.Fatalf("unapproved topic %s in grade4ReviewedLessons", cid)
		}
		if len(spec.KPs) == 0 {
			t.Fatalf("topic %s has zero sections", cid)
		}
		if m := jargonRe.FindString(spec.DiagramAlt); m != "" {
			t.Fatalf("%s DiagramAlt contains adult textbook jargon %q", cid, m)
		}
		if strings.HasPrefix(spec.Diagram, "/diagrams/") {
			svgPath := filepath.Join("..", "..", "web", "next-app", "public", filepath.FromSlash(strings.TrimPrefix(spec.Diagram, "/")))
			raw, err := os.ReadFile(svgPath)
			if err != nil {
				t.Fatalf("%s missing lesson diagram %s: %v", cid, svgPath, err)
			}
			if m := jargonRe.FindString(string(raw)); m != "" {
				t.Fatalf("%s diagram %s contains adult textbook jargon %q", cid, spec.Diagram, m)
			}
		}
		for i, kp := range spec.KPs {
			sectionCount++
			if strings.TrimSpace(kp.WorkedExample) == "" || len(kp.Subgoals) == 0 {
				t.Fatalf("%s KP %d missing worked example or subgoals", cid, i+1)
			}
			joined := kp.Label + "\n" + kp.Section + "\n" + kp.ThinkPrompt + "\n" + kp.WorkedExample + "\n" + strings.Join(kp.Subgoals, "\n")
			if m := jargonRe.FindString(joined); m != "" {
				t.Fatalf("%s KP %d contains adult textbook jargon %q", cid, i+1, m)
			}
		}
	}
	if sectionCount < 150 {
		t.Fatalf("expected full Grade 4 section coverage, got %d", sectionCount)
	}
}

// TestGrade4TeachingToPracticeAlignmentSentinel audits all 74 approved Grade 4
// topics, 156 sections and lesson diagrams to ensure worked examples cover
// required practice jumps (including 1-, 2- and 3-place 10x/100x/1,000x shifts
// in arith.place.thousands KP 2), use age-appropriate fourth-grade wording
// without adult textbook jargon and keep thousands-period prompts unambiguous.
func TestGrade4TeachingToPracticeAlignmentSentinel(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	genall.Register(reg)
	reg.SetGrade4(true)

	jargonRe := regexp.MustCompile(`(?i)\b(coincides?|intermediate quantity|minuend|subtrahend|multiplicand|collinear|bijection)\b`)
	checkGrade4LessonInventoryAndDiagrams(t, jargonRe)

	// arith.place.thousands KP 2 must model 1-step (10x), 2-step (100x) and 3-step (1,000x) jumps.
	pt := grade4ReviewedLessons["arith.place.thousands"]
	if len(pt.KPs) < 2 {
		t.Fatalf("arith.place.thousands missing KP 2")
	}
	kp2Text := pt.KPs[1].WorkedExample + "\n" + strings.Join(pt.KPs[1].Subgoals, "\n")
	for _, want := range []string{"10", "100", "1,000"} {
		alt := strings.ReplaceAll(want, ",", "{,}")
		if !strings.Contains(kp2Text, want) && !strings.Contains(kp2Text, alt) {
			t.Fatalf("arith.place.thousands KP 2 must explicitly model %s-times jump; got:\n%s", want, kp2Text)
		}
	}
	seenRatios := map[string]bool{}
	for seed := int64(1); seed <= 90; seed++ {
		p, err := reg.GenerateContext("arith.place.thousands", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 2, Difficulty: 0.6, Seed: seed,
		})
		if err != nil {
			t.Fatalf("generate arith.place.thousands KP 2: %v", err)
		}
		if p.Answer == "10" || p.Answer == "100" || p.Answer == "1000" {
			seenRatios[p.Answer] = true
		}
	}
	for _, ratio := range []string{"10", "100", "1000"} {
		if !seenRatios[ratio] {
			t.Fatalf("arith.place.thousands KP 2 practice never produced ratio %s: %v", ratio, seenRatios)
		}
	}

	// geo.transform.symmetry generated prompts and explanations must avoid "coincide".
	for seed := int64(1); seed <= 80; seed++ {
		for kp := 1; kp <= 2; kp++ {
			p, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{
				Grade4: true, KPOrdinal: kp, Difficulty: 0.5, Seed: seed,
			})
			if err != nil {
				t.Fatalf("generate geo.transform.symmetry kp=%d: %v", kp, err)
			}
			if m := jargonRe.FindString(p.Question + "\n" + p.Explanation); m != "" {
				t.Fatalf("geo.transform.symmetry kp=%d seed=%d contains jargon %q", kp, seed, m)
			}
		}
	}

	// arith.place.millions KP 3 must clearly specify the middle group between commas and stay solvable.
	for seed := int64(1); seed <= 25; seed++ {
		p, err := reg.GenerateContext("arith.place.millions", generator.GeneratorContext{
			Grade4: true, KPOrdinal: 3, Difficulty: 0.5, Seed: seed,
		})
		if err != nil {
			t.Fatalf("generate arith.place.millions KP 3: %v", err)
		}
		if !strings.Contains(p.Question, "middle group between the commas") {
			t.Fatalf("arith.place.millions KP 3 prompt must clarify the middle group between commas: %q", p.Question)
		}
		ans, ok := vc2x2PureSolve("arith.place.millions", p.Question)
		if !ok || ans != p.Answer {
			t.Fatalf("vc2x2PureSolve mismatch on arith.place.millions KP 3: q=%q got=%q(%v) want=%q", p.Question, ans, ok, p.Answer)
		}
	}

	// Flag-off control: arith.place.millions KP 3 keeps upstream wording when Grade4=false.
	regOff := generator.NewRegistry()
	genall.Register(regOff)
	pOff, err := regOff.GenerateContext("arith.place.millions", generator.GeneratorContext{
		Grade4: false, KPOrdinal: 3, Difficulty: 0.5, Seed: 7,
	})
	if err != nil {
		t.Fatalf("flag-off arith.place.millions KP 3: %v", err)
	}
	if strings.Contains(pOff.Question, "middle group between the commas") {
		t.Fatalf("flag-off arith.place.millions KP 3 must preserve upstream wording, got %q", pOff.Question)
	}
}
