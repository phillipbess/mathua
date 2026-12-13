package geometry

import (
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestGrade4GeometryGeneratorsAndFlagOff(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	reg.SetGrade4(true)

	// 1. geo.basic.points_lines: Grade 4 4.G.1 with parallel/perpendicular, no plane/skew jargon,
	// no copied 50-degree worked example and contrasting 90-degree X crossing.
	sawParallel, sawPerp, sawCross90 := false, false, false
	for i := 0; i < 100; i++ {
		p, err := reg.GenerateContext("geo.basic.points_lines", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		for _, banned := range []string{"coplanar", "collinear", "skew", "zero-dimensional", "50 degrees"} {
			if strings.Contains(lower, banned) {
				t.Fatalf("points_lines leaked banned/copied term %q: %s", banned, p.Question)
			}
		}
		if strings.Contains(lower, "parallel") {
			sawParallel = true
		}
		if strings.Contains(lower, "perpendicular") {
			sawPerp = true
		}
		if strings.Contains(lower, "cross like an x") && strings.Contains(lower, "90-degree") {
			sawCross90 = true
		}
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 4 {
			t.Fatalf("points_lines expected 4 choices, got %d: %q", len(opts), p.Question)
		}
	}
	if !sawParallel || !sawPerp || !sawCross90 {
		t.Fatalf("points_lines missing required contrast: parallel=%v perp=%v cross90=%v", sawParallel, sawPerp, sawCross90)
	}

	// 2. geo.basic.angles: 4-option choices, exact 90/180 boundaries, no Grade 7 complementary/vertical terms.
	sawRight, sawStraight, sawBoundary := false, false, false
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		for _, banned := range []string{"complementary", "supplementary", "vertical angles", "linear pair"} {
			if strings.Contains(lower, banned) {
				t.Fatalf("angles leaked Grade 7 term %q: %s", banned, p.Question)
			}
		}
		if p.Answer == "Right angle" {
			sawRight = true
		}
		if p.Answer == "Straight angle" {
			sawStraight = true
		}
		if strings.Contains(p.Question, "89 degrees") || strings.Contains(p.Question, "91 degrees") || strings.Contains(p.Question, "179 degrees") {
			sawBoundary = true
		}
		if len(generator.ChoiceOptions(p.Question)) != 4 {
			t.Fatalf("angles expected 4 choices: %q", p.Question)
		}
	}
	if !sawRight || !sawStraight || !sawBoundary {
		t.Fatalf("angles missing key categories/boundaries: right=%v straight=%v boundary=%v", sawRight, sawStraight, sawBoundary)
	}

	// 3. geo.basic.angle_measure: non-zero protractor (both ray orders) and additive angles, zero copied examples.
	sawProtractorFwd, sawProtractorRev, sawAdd, sawSplit := false, false, false, false
	for i := 0; i < 160; i++ {
		p, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(300 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		for _, banned := range []string{"complementary", "supplementary", "generated instance", "two-scale"} {
			if strings.Contains(lower, banned) {
				t.Fatalf("angle_measure leaked banned term %q: %s | %s", banned, p.Question, p.Explanation)
			}
		}
		if strings.Contains(p.Question, "20 degrees") && strings.Contains(p.Question, "75 degrees") {
			t.Fatalf("angle_measure copied worked 20/75 example verbatim: %s", p.Question)
		}
		if strings.Contains(p.Question, " 35 degrees") && strings.Contains(p.Question, " 55 degrees") {
			t.Fatalf("angle_measure copied worked 35+55 example verbatim: %s", p.Question)
		}
		ans, err := strconv.Atoi(p.Answer)
		if err != nil || ans <= 0 || ans >= 180 {
			t.Fatalf("invalid angle_measure answer %q for %q", p.Answer, p.Question)
		}
		if strings.Contains(lower, "protractor") {
			if strings.Index(p.Question, p.Facts["start"]+" degrees") < strings.Index(p.Question, p.Facts["end"]+" degrees") {
				sawProtractorFwd = true
			} else {
				sawProtractorRev = true
			}
		}
		if strings.Contains(lower, "combined angle") {
			sawAdd = true
		}
		if strings.Contains(lower, "other part") {
			sawSplit = true
		}
	}
	if !sawProtractorFwd || !sawProtractorRev || !sawAdd || !sawSplit {
		t.Fatalf("angle_measure missing variants: fwd=%v rev=%v add=%v split=%v", sawProtractorFwd, sawProtractorRev, sawAdd, sawSplit)
	}

	// 4. geo.triangle.types: covers right triangles and sides without impossible 6,6,9+100 triangle.
	sawRightTri, sawSides := false, false
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("geo.triangle.types", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "6 cm, 6 cm and 9 cm") && strings.Contains(p.Question, "100") {
			t.Fatalf("impossible 6-6-9 triangle with 100 degree angle: %q", p.Question)
		}
		if len(generator.ChoiceOptions(p.Question)) != 4 {
			t.Fatalf("triangle.types expected 4 choices: %q", p.Question)
		}
		if strings.Contains(p.Answer, "Right") {
			sawRightTri = true
		}
		if strings.Contains(p.Answer, "Scalene") || strings.Contains(p.Answer, "Isosceles") || strings.Contains(p.Answer, "Equilateral") {
			sawSides = true
		}
	}
	if !sawRightTri || !sawSides {
		t.Fatalf("triangle.types missing angle/side variety: right=%v sides=%v", sawRightTri, sawSides)
	}

	// 5. geo.quad.types: rotated square uses unambiguous distractors (never bare Trapezoid on a square).
	sawTiltedSquare, sawHierarchy := false, false
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("geo.quad.types", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(500 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		if strings.Contains(lower, "congruent") || strings.Contains(lower, "bisect") {
			t.Fatalf("quad.types leaked high-school vocabulary: %s", p.Question)
		}
		if p.Answer == "Still a square" {
			sawTiltedSquare = true
			if strings.Contains(strings.ToLower(p.Question), "trapezoid") {
				t.Fatalf("rotated square item still includes ambiguous trapezoid option: %q", p.Question)
			}
		}
		if strings.Contains(p.Answer, "Every square is also") {
			sawHierarchy = true
		}
	}
	if !sawTiltedSquare || !sawHierarchy {
		t.Fatalf("quad.types missing tilted square or hierarchy: tilted=%v hierarchy=%v", sawTiltedSquare, sawHierarchy)
	}

	// 6. geo.quad.perimeter: rectangle, square, missing width and polygon; never area == perimeter.
	sawSquareP, sawMissingW, sawPolyP := false, false, false
	for i := 0; i < 100; i++ {
		p, err := reg.GenerateContext("geo.quad.perimeter", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		ans, err := strconv.Atoi(p.Answer)
		if err != nil || ans <= 0 {
			t.Fatalf("invalid perimeter answer %q for %q", p.Answer, p.Question)
		}
		if strings.Contains(p.Question, "square wooden dock") {
			sawSquareP = true
		}
		if strings.Contains(p.Question, "What is its width") {
			sawMissingW = true
		}
		if strings.Contains(p.Question, "triangular sail") || strings.Contains(p.Question, "four-sided garden bed") {
			sawPolyP = true
		}
	}
	if !sawSquareP || !sawMissingW || !sawPolyP {
		t.Fatalf("quad.perimeter missing variants: square=%v missingW=%v poly=%v", sawSquareP, sawMissingW, sawPolyP)
	}

	// 7. geo.quad.area: rectangle, square and missing width; zero parallelograms in Grade 4.
	sawSquareA, sawMissingA := false, false
	for i := 0; i < 90; i++ {
		p, err := reg.GenerateContext("geo.quad.area", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(700 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		if strings.Contains(lower, "parallelogram") {
			t.Fatalf("quad.area leaked Grade 6 parallelogram in Grade 4 mode: %s | %s", p.Question, p.Explanation)
		}
		if strings.Contains(p.Question, "square tile patio") {
			sawSquareA = true
		}
		if strings.Contains(p.Question, "What is its width") {
			sawMissingA = true
		}
	}
	if !sawSquareA || !sawMissingA {
		t.Fatalf("quad.area missing variants: square=%v missingW=%v", sawSquareA, sawMissingA)
	}

	// 8. geo.transform.symmetry: candidate-fold choices + unambiguous counts (including 0 and 2),
	// zero rotational/identity group order and no bare square count echo.
	sawZero, sawRectTwo, sawFoldChoice := false, false, false
	for i := 0; i < 140; i++ {
		p, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(800 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(p.Question + " " + p.Explanation)
		if strings.Contains(lower, "rotational") || strings.Contains(lower, "identity") {
			t.Fatalf("symmetry leaked high-school group/rotation symmetry: %s", p.Question)
		}
		if strings.Contains(lower, "how many lines of symmetry does a square") {
			t.Fatalf("symmetry echoes bare square count: %s", p.Question)
		}
		if len(generator.ChoiceOptions(p.Question)) == 4 {
			sawFoldChoice = true
		}
		if p.Answer == "0" {
			sawZero = true
		}
		if p.Answer == "2" && strings.Contains(lower, "not a square") {
			sawRectTwo = true
		}
	}
	if !sawZero || !sawRectTwo || !sawFoldChoice {
		t.Fatalf("symmetry missing required variety: zero=%v rect2=%v foldChoice=%v", sawZero, sawRectTwo, sawFoldChoice)
	}

	// Flag-off parity check: standalone registry keeps original upstream behavior.
	offReg := generator.NewRegistry()
	Register(offReg)
	offReg.SetSolutions(loader)
	pOff, err := offReg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pOff.Question, "How many of these statements about angles are true?") {
		t.Fatalf("flag-off geo.basic.angles changed unexpectedly: %q", pOff.Question)
	}
}
