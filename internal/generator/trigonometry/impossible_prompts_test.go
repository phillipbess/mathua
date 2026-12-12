package trigonometry

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newLiveTrigHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func assertCleanExplanation(t *testing.T, concept string, p generator.Problem) {
	t.Helper()
	if strings.TrimSpace(p.Explanation) == "" {
		t.Fatalf("%s: empty rendered explanation for %q", concept, p.Question)
	}
	if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
		t.Fatalf("%s: unresolved placeholder in explanation: %q", concept, p.Explanation)
	}
}

func TestEvenOddKP3CscInValidRange(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`Suppose (sin|tan|csc|cot)\(a\) = (-?\d+)/(\d+)\. What is (sin|tan|csc|cot)\(-a\)\?`)
	sawCsc := false

	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("trig.ident.even_odd", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
		})
		if err != nil {
			t.Fatalf("generate trig.ident.even_odd: %v", err)
		}
		assertCleanExplanation(t, "trig.ident.even_odd", p)
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		if m[1] != m[4] {
			t.Fatalf("mismatched function names in prompt: %q", p.Question)
		}
		num, _ := strconv.Atoi(m[2])
		den, _ := strconv.Atoi(m[3])
		if den <= 0 {
			t.Fatalf("non-positive denominator in %q", p.Question)
		}
		val := float64(num) / float64(den)
		if m[1] == "csc" {
			sawCsc = true
			if math.Abs(val) < 1 {
				t.Fatalf("impossible csc value |%d/%d| < 1 in prompt %q", num, den, p.Question)
			}
		}
		if m[1] == "sin" && math.Abs(val) > 1 {
			t.Fatalf("impossible sin value |%d/%d| > 1 in prompt %q", num, den, p.Question)
		}

		wantStr := strconv.FormatFloat(-val, 'f', -1, 64)
		if !router.Grade(grader.GradingNumeric, p.Answer, wantStr).Correct {
			t.Fatalf("%q: expected %q rejected learner %q", p.Question, p.Answer, wantStr)
		}
		wrongStr := strconv.FormatFloat(val, 'f', -1, 64)
		if router.Grade(grader.GradingNumeric, p.Answer, wrongStr).Correct {
			t.Fatalf("%q: expected %q wrongly accepted opposite-sign %q", p.Question, p.Answer, wrongStr)
		}
		wantExp := fmt.Sprintf("-%.1f", val)
		if !strings.Contains(p.Explanation, wantExp) {
			t.Fatalf("%q: explanation %q missing %q", p.Question, p.Explanation, wantExp)
		}
	}
	if !sawCsc {
		t.Fatalf("expected csc to appear in trig.ident.even_odd KP3 draws")
	}
}

func TestSegmentAreaKP2ValidInteriorTriangleAngle(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`A triangle has two sides of length (\d+) meeting at (\d+) degrees\. What is its area\?`)

	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("trig.basics.segment_area", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
		})
		if err != nil {
			t.Fatalf("generate trig.basics.segment_area: %v", err)
		}
		assertCleanExplanation(t, "trig.basics.segment_area", p)
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		r, _ := strconv.Atoi(m[1])
		angle, _ := strconv.Atoi(m[2])
		if r <= 0 || angle <= 0 || angle >= 180 {
			t.Fatalf("invalid triangle geometry r=%d angle=%d in %q", r, angle, p.Question)
		}
		exact := 0.5 * float64(r*r) * math.Sin(float64(angle)*math.Pi/180)
		want := int(math.Round(exact))
		if math.Abs(exact-float64(want)) > 1e-9 || want <= 0 {
			t.Fatalf("%q: non-integer or non-positive exact area %.6f", p.Question, exact)
		}
		if !router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("%q: expected %q rejected learner %d", p.Question, p.Answer, want)
		}
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)).Correct {
			t.Fatalf("%q: expected %q wrongly accepted %d", p.Question, p.Answer, want+1)
		}
		if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
			t.Fatalf("%q: explanation %q missing %d", p.Question, p.Explanation, want)
		}
	}
}

func checkSphericalCosineSide(t *testing.T, q string, aDeg, bDeg, cDeg int) {
	t.Helper()
	toRad := math.Pi / 180
	a, b, c := float64(aDeg)*toRad, float64(bDeg)*toRad, float64(cDeg)*toRad
	cosSide := (math.Cos(a) + math.Cos(b)*math.Cos(c)) / (math.Sin(b) * math.Sin(c))
	if math.IsNaN(cosSide) || cosSide <= -1 || cosSide >= 1 {
		t.Fatalf("%q: spherical side cosine %.6f outside (-1, 1)", q, cosSide)
	}
}

func TestSphericalPolarKP3ValidSphericalTriangleAngles(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`A spherical triangle has angles (\d+), (\d+) and (\d+) degrees\.`)

	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("trig.spherical.polar", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
		})
		if err != nil {
			t.Fatalf("generate trig.spherical.polar: %v", err)
		}
		assertCleanExplanation(t, "trig.spherical.polar", p)
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		if a <= 0 || a >= 180 || b <= 0 || b >= 180 || c <= 0 || c >= 180 {
			t.Fatalf("%q: angle outside (0, 180)", p.Question)
		}
		if a+b+c <= 180 || a+b+c >= 540 {
			t.Fatalf("%q: spherical angle sum %d not in (180, 540)", p.Question, a+b+c)
		}
		if a+b-c >= 180 || b+c-a >= 180 || c+a-b >= 180 {
			t.Fatalf("%q: spherical angle triangle inequality violated", p.Question)
		}
		checkSphericalCosineSide(t, p.Question, a, b, c)
		checkSphericalCosineSide(t, p.Question, b, c, a)
		checkSphericalCosineSide(t, p.Question, c, a, b)

		pa, pb, pc := 180-a, 180-b, 180-c
		want := pa + pb + pc
		if want <= 0 || want >= 360 {
			t.Fatalf("%q: polar perimeter %d not in (0, 360)", p.Question, want)
		}
		if !router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("%q: expected %q rejected learner %d", p.Question, p.Answer, want)
		}
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)).Correct {
			t.Fatalf("%q: expected %q wrongly accepted %d", p.Question, p.Answer, want+1)
		}
		if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
			t.Fatalf("%q: explanation %q missing %d", p.Question, p.Explanation, want)
		}
	}
}

func TestSphericalRightKP1StrictlySphericalAngles(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`A right spherical triangle has angles A = (\d+) degrees and B = (\d+) degrees besides the right angle\.`)

	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("trig.spherical.right", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  1,
		})
		if err != nil {
			t.Fatalf("generate trig.spherical.right: %v", err)
		}
		assertCleanExplanation(t, "trig.spherical.right", p)
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if a <= 0 || a >= 180 || b <= 0 || b >= 180 {
			t.Fatalf("%q: angle outside (0, 180)", p.Question)
		}
		if a+b <= 90 || a+b >= 270 || a-b >= 90 || b-a >= 90 {
			t.Fatalf("%q: non-spherical right triangle angles A=%d B=%d (A+B=%d)", p.Question, a, b, a+b)
		}
		toRad := math.Pi / 180
		cosHyp := (1 / math.Tan(float64(a)*toRad)) * (1 / math.Tan(float64(b)*toRad))
		if math.IsNaN(cosHyp) || cosHyp <= -1 || cosHyp >= 1 {
			t.Fatalf("%q: Napier cos(c)=%.6f outside (-1, 1)", p.Question, cosHyp)
		}
		want := a + b
		if !router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("%q: expected %q rejected learner %d", p.Question, p.Answer, want)
		}
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)).Correct {
			t.Fatalf("%q: expected %q wrongly accepted %d", p.Question, p.Answer, want+1)
		}
		if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
			t.Fatalf("%q: explanation %q missing %d", p.Question, p.Explanation, want)
		}
	}
}

func TestSignedAngleKP3StrictlyPositiveCoterminal(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`An angle measures -(\d+) degrees\. Give its smallest positive coterminal angle in \[0, 360\)\.`)

	for i := 0; i < 800; i++ {
		p, err := reg.GenerateContext("trig.basics.signed", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
		})
		if err != nil {
			t.Fatalf("generate trig.basics.signed: %v", err)
		}
		assertCleanExplanation(t, "trig.basics.signed", p)
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		k, _ := strconv.Atoi(m[1])
		if k <= 0 || k%360 == 0 {
			t.Fatalf("%q: -%d is a multiple of 360 and has no positive coterminal angle in [0, 360)", p.Question, k)
		}
		// Independent oracle: add full 360-degree turns until strictly positive.
		want := -k
		for want <= 0 {
			want += 360
		}
		if want <= 0 || want >= 360 || (want+k)%360 != 0 {
			t.Fatalf("%q: computed coterminal angle %d invalid", p.Question, want)
		}
		if !router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("%q: expected %q rejected learner %d", p.Question, p.Answer, want)
		}
		if router.Grade(grader.GradingNumeric, p.Answer, "0").Correct {
			t.Fatalf("%q: expected %q wrongly accepted 0", p.Question, p.Answer)
		}
		if !strings.Contains(p.Explanation, strconv.Itoa(want)) {
			t.Fatalf("%q: explanation %q missing %d", p.Question, p.Explanation, want)
		}
	}
}

func TestConditionalKP2NonDegenerateTriangle(t *testing.T) {
	reg, router := newLiveTrigHarness(t)
	re := regexp.MustCompile(`In a triangle A \+ B \+ C = 180 degrees\. If A = (\d+) and B = (\d+), give C\.`)

	for i := 0; i < 40000; i++ {
		p, err := reg.GenerateContext("trig.ident.conditional", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  2,
		})
		if err != nil {
			t.Fatalf("generate trig.ident.conditional: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c := 180 - a - b
		if a <= 0 || b <= 0 || a+b >= 180 || c <= 0 {
			t.Fatalf("%q: degenerate triangle A=%d B=%d C=%d", p.Question, a, b, c)
		}
		if i < 200 || a == 90 || b == 90 {
			assertCleanExplanation(t, "trig.ident.conditional", p)
			if !router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(c)).Correct {
				t.Fatalf("%q: expected %q rejected learner %d", p.Question, p.Answer, c)
			}
			if router.Grade(grader.GradingNumeric, p.Answer, "0").Correct {
				t.Fatalf("%q: expected %q wrongly accepted 0", p.Question, p.Answer)
			}
			if !strings.Contains(p.Explanation, strconv.Itoa(c)) {
				t.Fatalf("%q: explanation %q missing %d", p.Question, p.Explanation, c)
			}
		}
	}
}
