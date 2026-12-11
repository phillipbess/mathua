package geometry

import (
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

const polarEps = 1e-9

var (
	polarToRectQuestionRe = regexp.MustCompile(`^Convert \\\(\(r=(-?\d+), \\theta=(-?\d+)\^\{\\circ\}\)\\\) to rectangular coordinates\.$`)
	rectToPolarQuestionRe = regexp.MustCompile(`^Convert \\\(\((-?\d+),(-?\d+)\)\\\) to polar coordinates \\\(.*\\\)\.$`)
	rectAnswerRe          = regexp.MustCompile(`^\((-?\d+),(-?\d+)\)$`)
	polarAnswerRe         = regexp.MustCompile(`^\((-?\d+),(-?\d+)°\)$`)
	divByZeroLatexRe      = regexp.MustCompile(`\\frac\{[^}]*\}\{0\}`)
)

func TestCoordPolarConversionsAreExact(t *testing.T) {
	gen := &coordPolarGen{}
	router := grader.NewRouter()
	defer router.Close()

	stems := make(map[string]bool)
	seenAngles := make(map[int]bool)
	seenPolarToRect := false
	seenRectToPolar := false

	for i := 0; i < 600; i++ {
		p := gen.Generate(generator.GeneratorContext{
			Difficulty: float64(i%10) / 10.0,
			Seed:       int64(i + 1),
		})
		stems[p.Question] = true

		if m := polarToRectQuestionRe.FindStringSubmatch(p.Question); m != nil {
			seenPolarToRect = true
			seenAngles[verifyPolarToRect(t, router, p, m)] = true
			continue
		}
		if m := rectToPolarQuestionRe.FindStringSubmatch(p.Question); m != nil {
			seenRectToPolar = true
			seenAngles[verifyRectToPolar(t, router, p, m)] = true
			continue
		}
		t.Fatalf("unrecognized question format: %q", p.Question)
	}

	if !seenPolarToRect || !seenRectToPolar {
		t.Fatalf("expected both directions, got polarToRect=%v rectToPolar=%v", seenPolarToRect, seenRectToPolar)
	}
	for _, angle := range []int{0, 90, 180, 270} {
		if !seenAngles[angle] {
			t.Errorf("never observed cardinal angle %d degrees", angle)
		}
	}
	if len(stems) <= 24 {
		t.Errorf("distinct stems = %d, want > 24", len(stems))
	}
}

func verifyPolarToRect(t *testing.T, router *grader.Router, p generator.Problem, m []string) int {
	t.Helper()
	r, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatalf("parse r in %q: %v", p.Question, err)
	}
	theta, err := strconv.Atoi(m[2])
	if err != nil {
		t.Fatalf("parse theta in %q: %v", p.Question, err)
	}
	am := rectAnswerRe.FindStringSubmatch(p.Answer)
	if am == nil {
		t.Fatalf("unexpected rectangular answer format %q for %q", p.Answer, p.Question)
	}
	gotX, _ := strconv.Atoi(am[1])
	gotY, _ := strconv.Atoi(am[2])

	rad := float64(theta) * math.Pi / 180.0
	exactX := float64(r) * math.Cos(rad)
	exactY := float64(r) * math.Sin(rad)
	if math.Abs(exactX-float64(gotX)) > polarEps || math.Abs(exactY-float64(gotY)) > polarEps {
		t.Fatalf("inexact polar-to-rectangular conversion: q=%q answer=%q exact=(%.6f,%.6f)", p.Question, p.Answer, exactX, exactY)
	}
	if math.Abs(math.Hypot(float64(gotX), float64(gotY))-float64(r)) > polarEps {
		t.Fatalf("radius mismatch: q=%q answer=%q hypot=%.6f want=%d", p.Question, p.Answer, math.Hypot(float64(gotX), float64(gotY)), r)
	}

	wantX := int(math.Round(exactX))
	wantY := int(math.Round(exactY))
	res := router.Grade(grader.GradingTuple, p.Answer, fmt.Sprintf("(%d,%d)", wantX, wantY))
	if !res.Correct {
		t.Fatalf("router rejected exact rectangular answer (%d,%d) against %q: %+v", wantX, wantY, p.Answer, res)
	}
	wrong := router.Grade(grader.GradingTuple, p.Answer, fmt.Sprintf("(%d,%d)", wantX+1, wantY))
	if wrong.Correct {
		t.Fatalf("router accepted wrong rectangular answer (%d,%d) against %q", wantX+1, wantY, p.Answer)
	}
	checkPolarFacts(t, p, r, theta, wantX, wantY)
	return theta
}

func verifyRectToPolar(t *testing.T, router *grader.Router, p generator.Problem, m []string) int {
	t.Helper()
	x, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatalf("parse x in %q: %v", p.Question, err)
	}
	y, err := strconv.Atoi(m[2])
	if err != nil {
		t.Fatalf("parse y in %q: %v", p.Question, err)
	}
	am := polarAnswerRe.FindStringSubmatch(p.Answer)
	if am == nil {
		t.Fatalf("unexpected polar answer format %q for %q", p.Answer, p.Question)
	}
	gotR, _ := strconv.Atoi(am[1])
	gotTheta, _ := strconv.Atoi(am[2])
	if gotR <= 0 || gotTheta < 0 || gotTheta >= 360 {
		t.Fatalf("polar answer out of range: q=%q answer=%q", p.Question, p.Answer)
	}

	exactR := math.Hypot(float64(x), float64(y))
	exactTheta := math.Atan2(float64(y), float64(x)) * 180.0 / math.Pi
	if exactTheta < 0 {
		exactTheta += 360.0
	}
	if math.Abs(exactR-float64(gotR)) > polarEps || math.Abs(exactTheta-float64(gotTheta)) > polarEps {
		t.Fatalf("inexact rectangular-to-polar conversion: q=%q answer=%q exact=(%.6f,%.6f)", p.Question, p.Answer, exactR, exactTheta)
	}
	rad := float64(gotTheta) * math.Pi / 180.0
	if math.Abs(float64(gotR)*math.Cos(rad)-float64(x)) > polarEps || math.Abs(float64(gotR)*math.Sin(rad)-float64(y)) > polarEps {
		t.Fatalf("polar answer does not reconstruct (%d,%d): answer=%q", x, y, p.Answer)
	}

	checkRectToPolarExplanation(t, p, x, y)

	wantR := int(math.Round(exactR))
	wantTheta := int(math.Round(exactTheta))
	for _, submission := range []string{
		fmt.Sprintf("(%d,%d°)", wantR, wantTheta),
		fmt.Sprintf("(%d,%d)", wantR, wantTheta),
	} {
		res := router.Grade(grader.GradingTuple, p.Answer, submission)
		if !res.Correct {
			t.Fatalf("router rejected exact polar answer %q against %q: %+v", submission, p.Answer, res)
		}
	}
	wrong := router.Grade(grader.GradingTuple, p.Answer, fmt.Sprintf("(%d,%d)", wantR, (wantTheta+90)%360))
	if wrong.Correct {
		t.Fatalf("router accepted wrong polar answer against %q", p.Answer)
	}
	checkPolarFacts(t, p, wantR, wantTheta, x, y)
	return wantTheta
}

func checkRectToPolarExplanation(t *testing.T, p generator.Problem, x, y int) {
	t.Helper()
	if divByZeroLatexRe.MatchString(p.Explanation) {
		t.Fatalf("explanation divides by zero for q=%q: %q", p.Question, p.Explanation)
	}
	if strings.Contains(p.Explanation, `\arctan`) {
		t.Fatalf("explanation uses arctan fallback on axis point q=%q: %q", p.Question, p.Explanation)
	}
	if x < 0 {
		want := fmt.Sprintf("(%d)^{2}", x)
		if !strings.Contains(p.Explanation, want) {
			t.Fatalf("negative x square not parenthesized (%q) in %q", want, p.Explanation)
		}
	}
	if y < 0 {
		want := fmt.Sprintf("(%d)^{2}", y)
		if !strings.Contains(p.Explanation, want) || strings.Contains(p.Explanation, fmt.Sprintf("+%d^{2}", y)) {
			t.Fatalf("negative y square not parenthesized (%q) in %q", want, p.Explanation)
		}
	}
}

func checkPolarFacts(t *testing.T, p generator.Problem, r, theta, x, y int) {
	t.Helper()
	want := map[string]string{
		"r":     strconv.Itoa(r),
		"theta": strconv.Itoa(theta),
		"x":     strconv.Itoa(x),
		"y":     strconv.Itoa(y),
	}
	for k, v := range want {
		if got := p.Facts[k]; got != v {
			t.Fatalf("fact %q = %q, want %q for q=%q", k, got, v, p.Question)
		}
	}
}

func TestCoordPolarSolutionSchemaResolves(t *testing.T) {
	loader, err := solutions.Load(filepath.Join("..", "..", "..", "data", "lessons", "solutions"))
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)

	for i := 0; i < 40; i++ {
		p, err := reg.GenerateContext("geo.coord.polar", generator.GeneratorContext{
			Difficulty: rand.Float64(),
			Seed:       int64(i + 1),
		})
		if err != nil {
			t.Fatalf("generate geo.coord.polar: %v", err)
		}
		if strings.Contains(p.Explanation, "[[") {
			t.Fatalf("leaked placeholder in rendered explanation: %q", p.Explanation)
		}
		if !strings.Contains(p.Explanation, "Polar coordinates describe a point") {
			t.Fatalf("expected schema explanation to resolve, got fallback: %q", p.Explanation)
		}
	}
}
