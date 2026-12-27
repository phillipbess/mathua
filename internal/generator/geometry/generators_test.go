package geometry

import (
	"fmt"
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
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

func TestPointsLinesGen(t *testing.T)     { fuzzGen(t, &pointsLinesGen{}) }
func TestAngleTypesGen(t *testing.T)      { fuzzGen(t, &angleTypesGen{}) }
func TestAngleMeasureGen(t *testing.T)    { fuzzGen(t, &angleMeasureGen{}) }
func TestComplementaryGen(t *testing.T)   { fuzzGen(t, &complementaryGen{}) }
func TestVerticalAnglesGen(t *testing.T)  { fuzzGen(t, &verticalAnglesGen{}) }
func TestTriangleTypesGen(t *testing.T)   { fuzzGen(t, &triangleTypesGen{}) }
func TestTriangleAnglesGen(t *testing.T)  { fuzzGen(t, &triangleAnglesGen{}) }
func TestTriangleAreaGen(t *testing.T)    { fuzzGen(t, &triangleAreaGen{}) }
func TestPythagoreanGen(t *testing.T)     { fuzzGen(t, &pythagoreanGen{}) }
func TestPythagoreanWordGen(t *testing.T) { fuzzGen(t, &pythagoreanWordGen{}) }
func TestQuadTypesGen(t *testing.T)       { fuzzGen(t, &quadTypesGen{}) }
func TestQuadAreaGen(t *testing.T)        { fuzzGen(t, &quadAreaGen{}) }
func TestQuadPerimGen(t *testing.T)       { fuzzGen(t, &quadPerimGen{}) }
func TestCirclePartsGen(t *testing.T)     { fuzzGen(t, &circlePartsGen{}) }
func TestCircumferenceGen(t *testing.T)   { fuzzGen(t, &circumferenceGen{}) }
func TestCircleAreaGen(t *testing.T)      { fuzzGen(t, &circleAreaGen{}) }
func TestCoordPlotGen(t *testing.T)       { fuzzGen(t, &coordPlotGen{}) }
func TestCoordDistanceGen(t *testing.T)   { fuzzGen(t, &coordDistanceGen{}) }
func TestCoordMidpointGen(t *testing.T)   { fuzzGen(t, &coordMidpointGen{}) }
func TestVolumeGen(t *testing.T)          { fuzzGen(t, &volumeGen{}) }
func TestSurfaceAreaGen(t *testing.T)     { fuzzGen(t, &surfaceAreaGen{}) }
func TestCoordLinesGen(t *testing.T)      { fuzzGen(t, &coordLinesGen{}) }
func TestCoordPolarGen(t *testing.T)      { fuzzGen(t, &coordPolarGen{}) }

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

func TestCircleAnswersCarryTwoDecimalPlaces(t *testing.T) {
	cases := []struct {
		name string
		gen  generator.Generator
		rate float64
	}{
		{"circumference", &circumferenceGen{}, 2},
		{"area", &circleAreaGen{}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				p := tc.gen.Generate(generator.GeneratorContext{Difficulty: rand.Float64(), Seed: rand.Int63()})
				if !strings.Contains(p.Question, "two decimal places") {
					t.Fatalf("question does not state the precision: %q", p.Question)
				}
				if !strings.Contains(p.Answer, ".") || len(p.Answer)-strings.Index(p.Answer, ".") != 3 {
					t.Fatalf("answer %q does not carry two decimal places", p.Answer)
				}
				got, err := strconv.ParseFloat(p.Answer, 64)
				if err != nil {
					t.Fatalf("answer %q does not parse: %v", p.Answer, err)
				}
				r, err := strconv.Atoi(p.Facts["r"])
				if err != nil {
					t.Fatalf("fact r = %q does not parse", p.Facts["r"])
				}
				want := 3.14 * float64(r*r)
				if tc.rate == 2 {
					want = 2 * 3.14 * float64(r)
				}
				if diff := got - want; diff > 0.005 || diff < -0.005 {
					t.Fatalf("answer %q does not match the exact value %.4f", p.Answer, want)
				}
			}
		})
	}
}

func TestVerticalAngles_ReadOffAvoidance(t *testing.T) {
	gen := &verticalAnglesGen{}
	for i := 0; i < 500; i++ {
		p := gen.Generate(generator.GeneratorContext{
			Difficulty: rand.Float64(),
			Seed:       int64(i*37 + 11),
		})
		ans := strings.TrimSpace(p.Answer)
		// Check that the numerical answer does not appear verbatim in the stem
		pattern := `(^|\D)` + ans + `(\D|$)`
		if matched, _ := regexp.MatchString(pattern, p.Question); matched {
			t.Fatalf("draw %d: vertical angles question %q prints answer %q in stem", i, p.Question, ans)
		}
	}
}

func TestPythagoreanRenderedSolutionMatchesPrompt(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	seenLeg, seenHyp := 0, 0
	for i := 0; i < 80; i++ {
		p, err := reg.GenerateContext("geo.triangle.pythagorean", generator.GeneratorContext{
			Difficulty: float64(i%10) / 9.0,
			Seed:       int64(3000 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		var x, y int
		if n, _ := fmt.Sscanf(p.Question, "Right triangle: hypotenuse $= %d$ and one leg $= %d$.", &x, &y); n == 2 {
			seenLeg++
			wantSq := x*x - y*y
			want := int(math.Round(math.Sqrt(float64(wantSq))))
			if wantSq <= 0 || want*want != wantSq {
				t.Fatalf("draw %d: invalid missing-leg prompt %q", i, p.Question)
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("draw %d: answer = %q, want %d (Q: %s)", i, p.Answer, want, p.Question)
			}
			if p.Facts["leg_sq"] != strconv.Itoa(wantSq) {
				t.Fatalf("draw %d: fact leg_sq = %q, want %d", i, p.Facts["leg_sq"], wantSq)
			}
			wantStep := fmt.Sprintf("the square root of %d is %d.", wantSq, want)
			wantClose := fmt.Sprintf("The missing length is %d.", want)
			if !strings.Contains(p.Explanation, wantStep) || !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("draw %d: rendered explanation disagrees with missing leg %d:\n%s", i, want, p.Explanation)
			}
			continue
		}
		if n, _ := fmt.Sscanf(p.Question, "Right triangle: legs $= %d$ and %d.", &x, &y); n == 2 {
			seenHyp++
			wantSq := x*x + y*y
			want := int(math.Round(math.Sqrt(float64(wantSq))))
			if want*want != wantSq {
				t.Fatalf("draw %d: invalid missing-hyp prompt %q", i, p.Question)
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("draw %d: answer = %q, want %d (Q: %s)", i, p.Answer, want, p.Question)
			}
			wantStep := fmt.Sprintf("the square root of %d is %d.", wantSq, want)
			wantClose := fmt.Sprintf("The missing length is %d.", want)
			if !strings.Contains(p.Explanation, wantStep) || !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("draw %d: rendered explanation disagrees with hypotenuse %d:\n%s", i, want, p.Explanation)
			}
			continue
		}
		t.Fatalf("draw %d: unrecognized prompt format %q", i, p.Question)
	}
	if seenLeg == 0 || seenHyp == 0 {
		t.Fatalf("expected both branches, got leg=%d hyp=%d", seenLeg, seenHyp)
	}
}

func TestGrade4QuadDistinctExclusions(t *testing.T) {
	exclusion := regexp.MustCompile(`No ([a-z]+) is (?:ever )?a ([a-z]+)`)
	seen := map[string]bool{}
	for i := 0; i < 1200; i++ {
		q := grade4QuadTypesProblem(2).Question
		stem, _, _ := strings.Cut(q, "\n")
		if seen[stem] {
			continue
		}
		seen[stem] = true
		pairs := map[[2]string]bool{}
		for _, m := range exclusion.FindAllStringSubmatch(q, -1) {
			if pairs[[2]string{m[2], m[1]}] {
				t.Errorf("%s repeats the exclusion of %s and %s in reverse", stem, m[1], m[2])
			}
			pairs[[2]string{m[1], m[2]}] = true
		}
	}
	if len(seen) < 30 {
		t.Fatalf("only exercised %d distinct stems", len(seen))
	}
}
