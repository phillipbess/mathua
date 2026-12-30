package geometry

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

// Each set of choices must be equally likely under all four keys.
// Count the complete uniform pool before checking practice and review.
func TestGrade4LineRelationshipChoices(t *testing.T) {
	menus := map[string]map[string]int{}
	seen := map[string]string{}
	for _, item := range grade4LinePairs {
		p := makeG4Choice(item)
		options := generator.ChoiceOptions(p.Question)
		got := []string{options["A"], options["B"], options["C"], options["D"]}
		sort.Strings(got)
		key := strings.Join(got, "|")
		if len(options) != 4 || p.Explanation == "" || !slices.Contains(got, p.Answer) {
			t.Fatalf("incomplete line item: %s", p.Question)
		}
		if menus[key] == nil {
			menus[key] = map[string]int{}
		}
		if strings.Contains(p.Question, "tilt slightly toward each other") &&
			(strings.Contains(p.Answer, "beyond the drawing") || strings.Contains(p.Explanation, "beyond the drawing")) {
			t.Fatalf("the frame boundary is unknown: %s, %s", p.Answer, p.Explanation)
		}
		menus[key][p.Answer]++
		stem := generator.QuestionStem(p.Question)
		if stem == "" || seen[stem] != "" {
			t.Fatalf("empty or repeated line relationship: %q", stem)
		}
		seen[stem] = p.Answer
	}
	if len(seen) < 52 || len(menus) != 3 {
		t.Fatalf("expected classifications and both reasoning sets: %d prompts, %d sets", len(seen), len(menus))
	}
	for menu, hits := range menus {
		choices := strings.Split(menu, "|")
		for _, choice := range choices {
			if len(hits) != 4 || hits[choice] != hits[choices[0]] {
				t.Fatalf("options reveal the answer without the stem: %s, keys %v", menu, hits)
			}
		}
	}
	// Check the normal paths too. The exact count above carries the
	// balance guarantee. The sample catches a biased production picker.
	for _, section := range []int{2, 0} {
		classified := 0
		counts := map[string]int{}
		for i := 0; i < 2000; i++ {
			p := grade4PointsLinesProblem(section)
			stem := generator.QuestionStem(p.Question)
			if section == 0 && seen[stem] == "" && !strings.Contains(strings.ToLower(p.Question), "perpendicular") {
				continue // section 1 figures in mixed review
			}
			if seen[stem] != p.Answer {
				t.Fatalf("unexpected answer for %q", stem)
			}
			if slices.Contains(grade4LineRelations[:], p.Answer) {
				counts[p.Answer]++
				classified++
			}
		}
		for _, key := range grade4LineRelations {
			if classified < 600 || 100*counts[key] < 15*classified || 100*counts[key] > 35*classified {
				t.Fatalf("section %d has a predictable classification: %v", section, counts)
			}
		}
	}
}

// Check all 17 x 16 cases including the unchanged-angle variants. A child
// can legitimately get 15 distinct items without seeing a shorter arm.
func TestGrade4AngleChangePool(t *testing.T) {
	measures := regexp.MustCompile(`(\d+)(?:-degree| degrees)`)
	counts := map[string]int{}
	stems := map[string]string{}
	for _, set := range grade4AngleSets {
		seen := map[string]bool{}
		ranks := [4]int{}
		for mode := 0; mode < grade4RayModes; mode++ {
			item := grade4RayChoice(set, mode)
			deg := measures.FindAllStringSubmatch(item.stem, -1)
			if len(deg) == 0 || item.explanation == "" || seen[item.stem] {
				t.Fatalf("missing or duplicate angle: %s", item.stem)
			}
			seen[item.stem] = true
			// Different option sets can legitimately share a stem. They
			// must agree on the answer, and the batch still deduplicates.
			if prev := stems[item.stem]; prev != "" && prev != item.correct {
				t.Fatalf("contradictory angle answers for %q", item.stem)
			}
			stems[item.stem] = item.correct
			options := makeG4Choice(item)
			all := generator.ChoiceOptions(options.Question)
			rankSet := map[string]bool{}
			for _, text := range all {
				rankSet[text] = true
			}
			for n := 0; n < 4; n++ {
				if !rankSet[fmt.Sprintf("%d degrees", set.v0+n*set.step)] {
					t.Fatalf("options vary with the key: %s", options.Question)
				}
			}
			want, _ := strconv.Atoi(deg[0][1])
			kind := "turn_fixed"
			switch {
			case strings.Contains(item.stem, "shortens both arms"):
				counts["shorter"]++
			case strings.Contains(item.stem, "twice as far"), strings.Contains(item.stem, "three times as long"):
				counts["longer"]++
			case len(deg) == 2:
				step, _ := strconv.Atoi(deg[1][1])
				switch {
				case strings.Contains(item.stem, "wider"):
					kind, want = "turn_wider", want+step
				case strings.Contains(item.stem, "closer"):
					kind, want = "turn_closer", want-step
				default:
					t.Fatalf("no direction: %s", item.stem)
				}
				counts[kind]++
			default:
				t.Fatalf("unrecognized change: %s", item.stem)
			}
			rank := (want - set.v0) / set.step
			if rank < 0 || rank > 3 || set.v0+rank*set.step != want ||
				item.correct != fmt.Sprintf("%d degrees", want) || item.facts["change"] != kind {
				t.Fatalf("inconsistent turn: %s, got %s, want %d", item.stem, item.correct, want)
			}
			ranks[rank]++
		}
		if ranks != [4]int{4, 4, 4, 4} {
			t.Fatalf("predictable angle rank: %v", ranks)
		}
	}
	if len(stems) != 219 || counts["shorter"] != 51 || counts["longer"] != 85 ||
		counts["turn_wider"] != 68 || counts["turn_closer"] != 68 {
		t.Fatalf("incomplete angle pool (%d distinct stems): %v", len(stems), counts)
	}
	// Make sure the live input path can reach the unchanged shorter
	// example too, without forcing one in every small batch.
	short := 0
	for i := 0; i < 600; i++ {
		p := grade4AngleTypesProblem(2)
		stem := generator.QuestionStem(p.Question)
		if stems[stem] != p.Answer {
			t.Fatalf("unexpected ray problem: %s", p.Question)
		}
		if strings.Contains(stem, "shortens both arms") {
			short++
		}
	}
	if short < 45 || short > 195 {
		t.Fatalf("unexpected number of shortening items: %d of 600", short)
	}
}

func TestGrade4SymmetryCountPool(t *testing.T) {
	seen := map[string]bool{}
	letters := map[byte]bool{}
	const prefix = "How many lines of symmetry does the block capital letter "
	for i, group := range grade4SymmetryCountPools {
		if len(group) == 0 {
			t.Fatalf("empty symmetry count group %d", i)
		}
		for _, p := range group {
			stem := generator.QuestionStem(p.prompt)
			if seen[stem] || stem == "" || p.why == "" || min(p.lines, 3) != i {
				t.Fatalf("duplicate, incomplete or misclassified symmetry entry in group %d: %+v", i, p)
			}
			seen[stem] = true
			if rest, ok := strings.CutPrefix(stem, prefix); ok {
				if rest == "" || !strings.Contains("BCDEFGHIJKLMNOPQRTUVWXYZ", rest[:1]) || letters[rest[0]] {
					t.Fatalf("worked, invalid or repeated symmetry letter: %s", stem)
				}
				letters[rest[0]] = true
			}
		}
	}
	if len(seen) != 41 || len(letters) != 24 {
		t.Fatalf("expected 41 distinct symmetry prompts including 24 unworked letters, got %d and %d", len(seen), len(letters))
	}
}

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
	sawParallel, sawPerp := false, false
	// One narrow X-crossing can legitimately be absent in mixed review.
	// Check the actual right-angle contrast directly in the live pool.
	sawCross90 := false
	for _, item := range grade4LinePairs {
		if item.correct == "Perpendicular" && strings.Contains(item.stem, "cross like an X") && strings.Contains(item.stem, "90-degree") {
			sawCross90 = true
		}
	}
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
	sawProtractorMeasure, sawProtractorSketch, sawAdd, sawSplit := false, false, false, false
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
		if strings.Contains(lower, "measure the angle shown") {
			if strings.Contains(lower, "points to ") {
				t.Fatalf("angle_measure unlabeled protractor must not print ray readings in prose: %q", p.Question)
			}
			sawProtractorMeasure = true
		}
		if strings.Contains(lower, "sketch an angle") {
			sawProtractorSketch = true
		}
		if strings.Contains(lower, "combined angle") {
			sawAdd = true
		}
		if strings.Contains(lower, "other part") {
			sawSplit = true
		}
	}
	if !sawProtractorMeasure || !sawProtractorSketch || !sawAdd || !sawSplit {
		t.Fatalf("angle_measure missing variants: measure=%v sketch=%v add=%v split=%v", sawProtractorMeasure, sawProtractorSketch, sawAdd, sawSplit)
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

	// 8. geo.transform.symmetry: candidate-fold choices + fresh unpictured counts (including 0 and 2),
	// zero rotational/identity group order and no bare square count echo.
	sawZero, sawTwo, sawFoldChoice := false, false, false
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
		if p.Answer == "2" {
			sawTwo = true
		}
	}
	if !sawZero || !sawTwo || !sawFoldChoice {
		t.Fatalf("symmetry missing required variety: zero=%v two=%v foldChoice=%v", sawZero, sawTwo, sawFoldChoice)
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

func TestGrade4GeometryKPIsolationAndFreshness(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	reg.SetGrade4(true)

	// 1. geo.basic.points_lines: KP 1 strictly figures, KP 2 strictly parallel/perpendicular pairs.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("geo.basic.points_lines", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		lower1 := strings.ToLower(p1.Question)
		if strings.Contains(lower1, "parallel") || strings.Contains(lower1, "perpendicular") || strings.Contains(lower1, "cross like an x") {
			t.Fatalf("points_lines KP 1 leaked line-pair vocabulary/decision: %q", p1.Question)
		}
		if strings.Contains(lower1, "goes on forever in both directions with no endpoints") || strings.Contains(lower1, "how many endpoints does line") {
			t.Fatalf("points_lines KP 1 echoed bare definition or copied endpoint count: %q", p1.Question)
		}
		p2, err := reg.GenerateContext("geo.basic.points_lines", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1200 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		lower2 := strings.ToLower(p2.Question)
		if !strings.Contains(lower2, "parallel") && !strings.Contains(lower2, "perpendicular") {
			t.Fatalf("points_lines KP 2 leaked figure-only decision: %q", p2.Question)
		}
	}

	// 2. geo.basic.angles: KP 1 strictly turn classification (never bare 90/180 or ray length);
	// KP 2 strictly ray-length invariance with fresh shortening/lengthening variants; batch dedups by stem.
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1300 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		lower1 := strings.ToLower(p1.Question)
		if strings.Contains(lower1, "an angle measures 90 degrees") || strings.Contains(lower1, "an angle measures 180 degrees") {
			t.Fatalf("geo.basic.angles KP 1 echoed bare 90/180 definition: %q", p1.Question)
		}
		if strings.Contains(lower1, "shortens both arms") || strings.Contains(lower1, "three times as long") || strings.Contains(lower1, "extend one ray") {
			t.Fatalf("geo.basic.angles KP 1 leaked ray-length item: %q", p1.Question)
		}
	}
	rayBatch, err := reg.BatchGenerateContext("geo.basic.angles", 15, generator.GeneratorContext{Difficulty: 0.5, Seed: 1350, KPOrdinal: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(rayBatch) != 15 {
		t.Fatalf("geo.basic.angles KP 2 expected 15 distinct ray-length items, got %d", len(rayBatch))
	}
	seenAngleStems := map[string]bool{}
	// The exhaustive pool check covers each change independently.
	for _, p2 := range rayBatch {
		stem := generator.QuestionStem(p2.Question)
		if seenAngleStems[stem] {
			t.Fatalf("geo.basic.angles KP 2 batch repeated stem with shuffled choices: %q", stem)
		}
		seenAngleStems[stem] = true
		if strings.Contains(strings.ToLower(stem), "what type of angle") {
			t.Fatalf("geo.basic.angles KP 2 leaked turn-classification item: %q", stem)
		}
	}
	turnBatch, err := reg.BatchGenerateContext("geo.basic.angles", 6, generator.GeneratorContext{Difficulty: 0.5, Seed: 1360, KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	seenTurnStems := map[string]bool{}
	for _, p1 := range turnBatch {
		stem := generator.QuestionStem(p1.Question)
		if seenTurnStems[stem] {
			t.Fatalf("geo.basic.angles KP 1 batch repeated stem with shuffled choices: %q", stem)
		}
		seenTurnStems[stem] = true
	}

	// 3. geo.basic.angle_measure: KP 1 protractor, KP 2 combine/add, KP 3 missing-part subtract.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1400 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ToLower(p1.Question), "protractor") || p1.KPOrdinal != 1 {
			t.Fatalf("angle_measure KP 1 leaked non-protractor prompt or wrong KPOrdinal=%d: %q", p1.KPOrdinal, p1.Question)
		}
		p2, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1500 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ToLower(p2.Question), "combined angle") || p2.KPOrdinal != 2 {
			t.Fatalf("angle_measure KP 2 leaked non-combine prompt or wrong KPOrdinal=%d: %q", p2.KPOrdinal, p2.Question)
		}
		p3, err := reg.GenerateContext("geo.basic.angle_measure", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1550 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ToLower(p3.Question), "other part") || p3.KPOrdinal != 3 {
			t.Fatalf("angle_measure KP 3 leaked non-subtract prompt or wrong KPOrdinal=%d: %q", p3.KPOrdinal, p3.Question)
		}
	}

	// 4. geo.quad.types: KP 1 strictly naming from properties, KP 2 strictly hierarchy/shared traits.
	for i := 0; i < 60; i++ {
		p1, err := reg.GenerateContext("geo.quad.types", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1600 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p1.Question, "most specific name") && !strings.Contains(p1.Question, "What is it called?") {
			t.Fatalf("quad.types KP 1 leaked hierarchy prompt: %q", p1.Question)
		}
		p2, err := reg.GenerateContext("geo.quad.types", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1700 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p2.Question, "most specific name") || strings.Contains(p2.Question, "What is it called?") {
			t.Fatalf("quad.types KP 2 leaked property-naming prompt: %q", p2.Question)
		}
	}
	quadBatch, err := reg.BatchGenerateContext("geo.quad.types", 6, generator.GeneratorContext{Difficulty: 0.5, Seed: 1750, KPOrdinal: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(quadBatch) != 6 {
		t.Fatalf("quad.types KP 2 expected 6 distinct hierarchy prompts, got %d", len(quadBatch))
	}
	seenQuadStems := map[string]bool{}
	for _, pq := range quadBatch {
		stem := generator.QuestionStem(pq.Question)
		if seenQuadStems[stem] {
			t.Fatalf("quad.types KP 2 repeated stem with shuffled choices: %q", stem)
		}
		seenQuadStems[stem] = true
	}

	// 5. geo.quad.area: KP 1 strictly direct area, KP 2 covers missing-width,
	// L-shape rectilinear area and fixed-perimeter/fixed-area contrasts (NC.4.MD.3).
	sawMissingWidth := 0
	sawLShape := 0
	sawFixedPerimeter := 0
	sawFixedArea := 0
	for i := 0; i < 120; i++ {
		p1, err := reg.GenerateContext("geo.quad.area", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1800 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p1.Question, "What is its width") || p1.Facts["shape"] == "l_shape" || p1.Facts["shape"] == "fixed_perimeter" || p1.Facts["shape"] == "fixed_area" {
			t.Fatalf("quad.area KP 1 leaked KP 2 decision: %q (facts=%v)", p1.Question, p1.Facts)
		}
		p2, err := reg.GenerateContext("geo.quad.area", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(1900 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case strings.Contains(p2.Question, "What is its width"):
			sawMissingWidth++
		case p2.Facts["shape"] == "l_shape" && strings.Contains(p2.Question, "L-shaped"):
			sawLShape++
		case p2.Facts["shape"] == "fixed_perimeter" && strings.Contains(p2.Question, "perimeter"):
			sawFixedPerimeter++
		case p2.Facts["shape"] == "fixed_area" && strings.Contains(p2.Question, "area"):
			sawFixedArea++
		default:
			t.Fatalf("quad.area KP 2 emitted unexpected family: %q (facts=%v)", p2.Question, p2.Facts)
		}
	}
	if sawMissingWidth == 0 || sawLShape == 0 || sawFixedPerimeter == 0 || sawFixedArea == 0 {
		t.Fatalf("quad.area KP 2 missing expected NC.4.MD.3 family: missingWidth=%d lShape=%d fixedPerim=%d fixedArea=%d",
			sawMissingWidth, sawLShape, sawFixedPerimeter, sawFixedArea)
	}

	// 6. geo.transform.symmetry: KP 1 strictly candidate folds, KP 2 strictly fresh unpictured counts (no diagram/worked echoes or unbridged kites).
	for i := 0; i < 80; i++ {
		p1, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(2000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(generator.ChoiceOptions(p1.Question)) != 4 {
			t.Fatalf("symmetry KP 1 expected 4 fold choices: %q", p1.Question)
		}
		p2, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(2100 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(generator.ChoiceOptions(p2.Question)) != 0 {
			t.Fatalf("symmetry KP 2 expected numeric count prompt, got choices: %q", p2.Question)
		}
		lower2 := strings.ToLower(p2.Question + " " + p2.Explanation)
		for _, banned := range []string{"equilateral", "regular pentagon", "rectangle", "rhombus", "parallelogram", "scalene", "exactly two equal sides", "kite", "vertical fold", "horizontal fold"} {
			if strings.Contains(lower2, banned) {
				t.Fatalf("symmetry KP 2 leaked copied/unbridged/orientation-unsafe wording %q: %s | %s", banned, p2.Question, p2.Explanation)
			}
		}
		if strings.Contains(p2.Question, "letter H") && !strings.Contains(p2.Question, "centered halfway between their ends") {
			t.Fatalf("symmetry KP 2 letter H must specify equal side bars and centered crossbar: %q", p2.Question)
		}
	}
}

// TestGrade4RC1PoolSizesShortcutsAndSymmetryBalance verifies the final RC-1
// geometry content upgrades: >=30 distinct stems for points_lines KP 1 and
// quad.types KP 2, uniform "%d degrees" turn-vs-invariance angle items with
// balanced numeric ranks and balanced symmetry KP 2 answer counts ("1" <= 35%).
func TestGrade4RC1PoolSizesShortcutsAndSymmetryBalance(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetGrade4(true)

	// 1. Pool sizes >= 30 for geo.basic.points_lines KP 1 and geo.quad.types KP 2.
	for _, tc := range []struct {
		id     string
		kp     int
		minLen int
	}{
		{"geo.basic.points_lines", 1, 32},
		{"geo.quad.types", 2, 30},
	} {
		seen := map[string]bool{}
		for i := 0; i < 400; i++ {
			p, err := reg.GenerateContext(tc.id, generator.GeneratorContext{Difficulty: 0.5, Seed: int64(31000 + i), KPOrdinal: tc.kp, Grade4: true})
			if err != nil {
				t.Fatalf("%s kp=%d: %v", tc.id, tc.kp, err)
			}
			seen[generator.QuestionStem(p.Question)] = true
		}
		if len(seen) < tc.minLen {
			t.Fatalf("%s KP %d distinct stems = %d, want >= %d", tc.id, tc.kp, len(seen), tc.minLen)
		}
	}

	// 2. geo.basic.angles KP 2: uniform "%d degrees" options, equally-spaced
	//    shared option sets across invariance and wider/closer turns, zero worked
	//    45-degree echo, balanced ranks (1..4) and defeated wider=max / closer=min
	//    and stem-blind doubling/spacing shortcuts.
	rankCounts := [4]int{}
	sawInvariance, sawWider, sawCloser := 0, 0, 0
	widerMaxHits, closerMinHits := 0, 0
	widerNextAboveHits, closerNextBelowHits := 0, 0
	optSetKeys := map[string]map[int]bool{}
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("geo.basic.angles", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(32000 + i), KPOrdinal: 2, Grade4: true})
		if err != nil {
			t.Fatalf("angles kp2: %v", err)
		}
		if strings.Contains(p.Question, "Stays at") || strings.Contains(p.Question, "Both open to") {
			t.Fatalf("angles KP 2 still exposes wording shortcut: %q", p.Question)
		}
		if strings.Contains(p.Question, "45-degree") {
			t.Fatalf("angles KP 2 echoed worked 45-degree example: %q", p.Question)
		}
		lowerAE := strings.ToLower(p.Question + " " + p.Explanation)
		for _, badRayPhrase := range []string{"shortening the rays", "extends both rays", "extending the rays", "rays stretch"} {
			if strings.Contains(lowerAE, badRayPhrase) {
				t.Fatalf("angles KP 2 contradicted infinite rays with %q: %s | %s", badRayPhrase, p.Question, p.Explanation)
			}
		}
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 4 {
			t.Fatalf("angles KP 2 expected 4 options, got %d: %q", len(opts), p.Question)
		}
		vals := make([]int, 0, 4)
		ansVal := -1
		for letter, opt := range opts {
			var v int
			if _, err := fmt.Sscanf(opt, "%d degrees", &v); err != nil || fmt.Sprintf("%d degrees", v) != opt {
				t.Fatalf("angles KP 2 option %q does not match uniform '%%d degrees' format", opt)
			}
			vals = append(vals, v)
			if opt == p.Answer || letter == p.Answer {
				ansVal = v
			}
		}
		if ansVal < 0 {
			t.Fatalf("angles KP 2 answer %q not matched in options %v", p.Answer, opts)
		}
		sorted := append([]int(nil), vals...)
		sort.Ints(sorted)
		step := sorted[1] - sorted[0]
		if step <= 0 || sorted[2]-sorted[1] != step || sorted[3]-sorted[2] != step {
			t.Fatalf("angles KP 2 options %v must be equally spaced to defeat doubling/spacing cues", sorted)
		}
		setKey := fmt.Sprintf("%d,%d,%d,%d", sorted[0], sorted[1], sorted[2], sorted[3])
		if optSetKeys[setKey] == nil {
			optSetKeys[setKey] = map[int]bool{}
		}
		optSetKeys[setKey][ansVal] = true
		rank := 0
		for _, v := range vals {
			if v < ansVal {
				rank++
			}
		}
		rankCounts[rank]++
		var startDeg int
		if idx := strings.Index(p.Question, "-degree"); idx > 0 {
			prefix := p.Question[:idx]
			if sp := strings.LastIndex(prefix, " "); sp >= 0 {
				startDeg, _ = strconv.Atoi(prefix[sp+1:])
			}
		}
		switch {
		case strings.Contains(p.Question, "turns ") && strings.Contains(p.Question, "wider"):
			sawWider++
			if rank == 3 {
				widerMaxHits++
			}
			if ansVal == startDeg+step {
				widerNextAboveHits++
			}
		case strings.Contains(p.Question, "turns ") && strings.Contains(p.Question, "closer"):
			sawCloser++
			if rank == 0 {
				closerMinHits++
			}
			if ansVal == startDeg-step {
				closerNextBelowHits++
			}
		default:
			sawInvariance++
		}
	}
	if sawInvariance < 220 || sawWider < 100 || sawCloser < 100 {
		t.Fatalf("angles KP 2 unbalanced invariance/turn mix: inv=%d wider=%d closer=%d", sawInvariance, sawWider, sawCloser)
	}
	for r, c := range rankCounts {
		if c < 100 || c > 210 {
			t.Fatalf("angles KP 2 numeric rank %d unbalanced: %d/600 (all=%v)", r+1, c, rankCounts)
		}
	}
	if widerMaxHits*100 > sawWider*40 {
		t.Fatalf("angles KP 2 wider=max shortcut still too high: %d/%d", widerMaxHits, sawWider)
	}
	if closerMinHits*100 > sawCloser*40 {
		t.Fatalf("angles KP 2 closer=min shortcut still too high: %d/%d", closerMinHits, sawCloser)
	}
	if widerNextAboveHits*100 > sawWider*65 {
		t.Fatalf("angles KP 2 wider=next-above shortcut still too high: %d/%d", widerNextAboveHits, sawWider)
	}
	if closerNextBelowHits*100 > sawCloser*65 {
		t.Fatalf("angles KP 2 closer=next-below shortcut still too high: %d/%d", closerNextBelowHits, sawCloser)
	}
	setsWithAll4Keys := 0
	for _, ks := range optSetKeys {
		if len(ks) == 4 {
			setsWithAll4Keys++
		}
	}
	if setsWithAll4Keys < 10 {
		t.Fatalf("expected shared angle option sets to map to all 4 keys across stems, got only %d sets", setsWithAll4Keys)
	}

	// 3. geo.transform.symmetry KP 2: "1" answer share <= 35% (balanced across 0, 1, 2, 4+).
	symCounts := map[string]int{}
	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{Difficulty: 0.5, Seed: int64(33000 + i), KPOrdinal: 2, Grade4: true})
		if err != nil {
			t.Fatalf("symmetry kp2: %v", err)
		}
		symCounts[p.Answer]++
	}
	if symCounts["1"] > 140 {
		t.Fatalf("symmetry KP 2 answer '1' still skewed: %d/400 (counts=%v)", symCounts["1"], symCounts)
	}
	if symCounts["0"] < 60 || symCounts["2"] < 60 {
		t.Fatalf("symmetry KP 2 missing 0/2 bucket balance: counts=%v", symCounts)
	}
}
