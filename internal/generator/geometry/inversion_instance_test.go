package geometry

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

var (
	reInvKP1Prompt = regexp.MustCompile(`^Inversion in a circle of radius (\d+) sends a point at distance (\d+) to the reciprocal distance scaled by R squared\. What is the image distance\?$`)
	reInvKP2Prompt = regexp.MustCompile(`^An inverted point has squared radius (\d+)\. What is that value\?$`)
	reInvKP3Prompt = regexp.MustCompile(`^An inversion circle has radius (\d+)\. What is the radius\?$`)

	reInvSolSetup  = regexp.MustCompile(`A point at distance (\d+) is inverted in a circle of radius (\d+|\[\[R\]\])\.`)
	reInvSolStep1  = regexp.MustCompile(`The squared radius is (\d+|\[\[R\]\]) squared, which is (\d+)\.`)
	reInvSolStep2  = regexp.MustCompile(`The image distance is (\d+) divided by (\d+), which is (\d+)\.`)
	reInvSolAnswer = regexp.MustCompile(`The image lies at distance (\d+)\.`)
)

type parsedInversionSolution struct {
	d         int
	hasRadius bool
	radius    int
	stepR     int
	stepR2    int
	stepDivR2 int
	stepDivD  int
	stepImage int
	ansImage  int
}

type derivedInversion struct {
	r2    int
	image int
}

func mustAtoiGroup(t *testing.T, raw, label string) int {
	t.Helper()
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("parse %s %q: %v", label, raw, err)
	}
	return v
}

func parseInversionSolution(t *testing.T, explanation string) parsedInversionSolution {
	t.Helper()
	if unresolved := solutions.Unresolved(explanation); len(unresolved) > 0 {
		t.Fatalf("worked solution leaked placeholders %v:\n%s", unresolved, explanation)
	}
	setup := reInvSolSetup.FindStringSubmatch(explanation)
	if len(setup) != 3 {
		t.Fatalf("worked solution missing setup line:\n%s", explanation)
	}
	step1 := reInvSolStep1.FindStringSubmatch(explanation)
	if len(step1) != 3 {
		t.Fatalf("worked solution missing squared-radius step:\n%s", explanation)
	}
	step2 := reInvSolStep2.FindStringSubmatch(explanation)
	if len(step2) != 4 {
		t.Fatalf("worked solution missing image-distance step:\n%s", explanation)
	}
	ans := reInvSolAnswer.FindStringSubmatch(explanation)
	if len(ans) != 2 {
		t.Fatalf("worked solution missing closing answer:\n%s", explanation)
	}
	out := parsedInversionSolution{
		d:         mustAtoiGroup(t, setup[1], "setup d"),
		stepR2:    mustAtoiGroup(t, step1[2], "step1 r2"),
		stepDivR2: mustAtoiGroup(t, step2[1], "step2 r2"),
		stepDivD:  mustAtoiGroup(t, step2[2], "step2 d"),
		stepImage: mustAtoiGroup(t, step2[3], "step2 image"),
		ansImage:  mustAtoiGroup(t, ans[1], "closing image"),
	}
	if setup[2] != "[[R]]" {
		out.hasRadius = true
		out.radius = mustAtoiGroup(t, setup[2], "setup radius")
		out.stepR = mustAtoiGroup(t, step1[1], "step1 radius")
	}
	return out
}

func checkInversionSolution(t *testing.T, p generator.Problem, sol parsedInversionSolution, wantR, wantD int) derivedInversion {
	t.Helper()
	if wantR <= 0 || wantD <= 0 {
		t.Fatalf("non-positive parameters R=%d d=%d\nquestion: %s", wantR, wantD, p.Question)
	}
	wantR2 := wantR * wantR
	if wantR2%wantD != 0 {
		t.Fatalf("R^2=%d is not divisible by d=%d\nquestion: %s", wantR2, wantD, p.Question)
	}
	wantImage := wantR2 / wantD
	if sol.d != wantD || (sol.hasRadius && sol.radius != wantR) {
		t.Fatalf("worked solution setup (d=%d, radius=%d, rendered=%v) disagrees with expected (d=%d, R=%d)\nquestion: %s\nanswer: %s\nexplanation:\n%s",
			sol.d, sol.radius, sol.hasRadius, wantD, wantR, p.Question, p.Answer, p.Explanation)
	}
	if sol.stepR2 != wantR2 || (sol.hasRadius && sol.stepR != wantR) {
		t.Fatalf("worked solution squared radius says r2=%d, want %d^2=%d\nquestion: %s\nanswer: %s\nexplanation:\n%s",
			sol.stepR2, wantR, wantR2, p.Question, p.Answer, p.Explanation)
	}
	if sol.stepDivR2 != wantR2 || sol.stepDivD != wantD || sol.stepImage != wantImage || sol.ansImage != wantImage {
		t.Fatalf("worked solution image step says %d / %d = %d (closing %d), want %d / %d = %d\nquestion: %s\nanswer: %s\nexplanation:\n%s",
			sol.stepDivR2, sol.stepDivD, sol.stepImage, sol.ansImage, wantR2, wantD, wantImage, p.Question, p.Answer, p.Explanation)
	}
	return derivedInversion{r2: wantR2, image: wantImage}
}

func exactIntSqrt(n int) (int, bool) {
	if n <= 0 {
		return 0, false
	}
	root := int(math.Round(math.Sqrt(float64(n))))
	return root, root*root == n
}

func checkInversionGrading(t *testing.T, router *grader.Router, p generator.Problem, wantAnswer int) {
	t.Helper()
	learnerCorrect := strconv.Itoa(wantAnswer)
	if res := router.Grade(grader.GradingNumeric, p.Answer, learnerCorrect); !res.Correct {
		t.Fatalf("grader rejected derived answer %q against key %q (feedback: %s)\nquestion: %s",
			learnerCorrect, p.Answer, res.Feedback, p.Question)
	}
	learnerWrong := strconv.Itoa(wantAnswer + 1)
	if res := router.Grade(grader.GradingNumeric, p.Answer, learnerWrong); res.Correct {
		t.Fatalf("grader accepted wrong answer %q against key %q\nquestion: %s",
			learnerWrong, p.Answer, p.Question)
	}
}

func TestNewCircleInversionInstanceValidation(t *testing.T) {
	invalidCases := []struct {
		name     string
		radius   int
		distance int
	}{
		{"zero radius", 0, 1},
		{"negative radius", -4, 2},
		{"zero distance", 4, 0},
		{"negative distance", 4, -2},
		{"both non-positive", 0, 0},
		{"non-divisible 3^2 by 2", 3, 2},
		{"non-divisible 5^2 by 3", 5, 3},
		{"non-divisible 6^2 by 5", 6, 5},
		{"squared radius overflow", math.MaxInt, 1},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			inst, err := newCircleInversionInstance(tc.radius, tc.distance)
			if err == nil {
				t.Fatalf("newCircleInversionInstance(%d, %d) succeeded with %+v, want error", tc.radius, tc.distance, inst)
			}
		})
	}

	validCases := []struct {
		name      string
		radius    int
		distance  int
		wantR2    int
		wantImage int
	}{
		{"unit circle", 1, 1, 1, 1},
		{"radius multiple of distance", 8, 2, 64, 32},
		{"distance divides r2 but not radius", 6, 4, 36, 9},
		{"upper draw bound", 400, 20, 160000, 8000},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			inst, err := newCircleInversionInstance(tc.radius, tc.distance)
			if err != nil {
				t.Fatalf("newCircleInversionInstance(%d, %d) failed: %v", tc.radius, tc.distance, err)
			}
			if inst.radius != tc.radius || inst.distance != tc.distance || inst.r2 != tc.wantR2 || inst.image != tc.wantImage {
				t.Fatalf("got %+v, want radius=%d distance=%d r2=%d image=%d",
					inst, tc.radius, tc.distance, tc.wantR2, tc.wantImage)
			}
			facts := inst.facts()
			wantFacts := map[string]string{
				"R":      strconv.Itoa(tc.radius),
				"radius": strconv.Itoa(tc.radius),
				"r2":     strconv.Itoa(tc.wantR2),
				"d":      strconv.Itoa(tc.distance),
				"image":  strconv.Itoa(tc.wantImage),
			}
			for key, want := range wantFacts {
				if facts[key] != want {
					t.Fatalf("fact %q = %q, want %q", key, facts[key], want)
				}
			}
		})
	}

	// Verify lowercase [[radius]] schema compatibility alongside live facts.
	dir := t.TempDir()
	schemaJSON := `{
  "concept": "geo.circle.inversion",
  "setup": "A point at distance [[d]] is inverted in a circle of radius [[radius]].",
  "steps": [
    {"fact": "r2", "say": "The squared radius is [[radius]] squared, which is [[r2]]."},
    {"fact": "image", "say": "The image distance is [[r2]] divided by [[d]], which is [[image]]."}
  ],
  "answer": "The image lies at distance [[image]]."
}`
	if err := os.WriteFile(filepath.Join(dir, "geo.circle.inversion.json"), []byte(schemaJSON), 0o600); err != nil {
		t.Fatalf("write lowercase radius schema: %v", err)
	}
	loader, err := solutions.Load(dir)
	if err != nil {
		t.Fatalf("load lowercase radius schema: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	p, err := reg.GenerateContext("geo.circle.inversion", generator.GeneratorContext{
		KPOrdinal:  1,
		Difficulty: 0.5,
		Seed:       1001,
	})
	if err != nil {
		t.Fatalf("generate with lowercase radius schema: %v", err)
	}
	if strings.Contains(p.Explanation, "[[") {
		t.Fatalf("lowercase radius schema leaked placeholder:\n%s", p.Explanation)
	}
	m := reInvKP1Prompt.FindStringSubmatch(p.Question)
	if len(m) != 3 {
		t.Fatalf("unexpected prompt %q", p.Question)
	}
	promptR := mustAtoiGroup(t, m[1], "prompt R")
	promptD := mustAtoiGroup(t, m[2], "prompt d")
	sol := parseInversionSolution(t, p.Explanation)
	if !sol.hasRadius {
		t.Fatalf("expected rendered integer radius in lowercase schema:\n%s", p.Explanation)
	}
	checkInversionSolution(t, p, sol, promptR, promptD)
}

func TestCircleInversionInstancePromptDerivedOracle(t *testing.T) {
	solutionsDir := filepath.Join("..", "..", "..", "data", "lessons", "solutions")
	loader, err := solutions.Load(solutionsDir)
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	router := grader.NewRouter()
	t.Cleanup(router.Close)

	const drawsPerKP = 100
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < drawsPerKP; i++ {
			seed := int64(kp*1000 + i + 1)
			p, err := reg.GenerateContext("geo.circle.inversion", generator.GeneratorContext{
				KPOrdinal:  kp,
				Difficulty: 0.5,
				Seed:       seed,
			})
			if err != nil {
				t.Fatalf("kp%d seed %d: generate: %v", kp, seed, err)
			}
			sol := parseInversionSolution(t, p.Explanation)
			switch kp {
			case 1:
				m := reInvKP1Prompt.FindStringSubmatch(p.Question)
				if len(m) != 3 {
					t.Fatalf("kp1 seed %d: unexpected prompt %q", seed, p.Question)
				}
				promptR := mustAtoiGroup(t, m[1], "prompt R")
				promptD := mustAtoiGroup(t, m[2], "prompt d")
				derived := checkInversionSolution(t, p, sol, promptR, promptD)
				checkInversionGrading(t, router, p, derived.image)
			case 2:
				m := reInvKP2Prompt.FindStringSubmatch(p.Question)
				if len(m) != 2 {
					t.Fatalf("kp2 seed %d: unexpected prompt %q", seed, p.Question)
				}
				promptR2 := mustAtoiGroup(t, m[1], "prompt r2")
				inferredR2 := sol.d * sol.ansImage
				inferredR, ok := exactIntSqrt(inferredR2)
				if !ok {
					t.Fatalf("kp2 seed %d: d*image=%d is not a perfect square\nquestion: %s\nanswer: %s\nexplanation:\n%s",
						seed, inferredR2, p.Question, p.Answer, p.Explanation)
				}
				derived := checkInversionSolution(t, p, sol, inferredR, sol.d)
				if promptR2 != derived.r2 {
					t.Fatalf("kp2 seed %d: prompt squared radius %d != R^2 %d\nquestion: %s\nanswer: %s\nexplanation:\n%s",
						seed, promptR2, derived.r2, p.Question, p.Answer, p.Explanation)
				}
				checkInversionGrading(t, router, p, promptR2)
			case 3:
				m := reInvKP3Prompt.FindStringSubmatch(p.Question)
				if len(m) != 2 {
					t.Fatalf("kp3 seed %d: unexpected prompt %q", seed, p.Question)
				}
				promptR := mustAtoiGroup(t, m[1], "prompt R")
				checkInversionSolution(t, p, sol, promptR, sol.d)
				checkInversionGrading(t, router, p, promptR)
			}
		}
	}
}
