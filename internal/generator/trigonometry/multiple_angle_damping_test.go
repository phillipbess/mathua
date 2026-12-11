package trigonometry_test

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/trigonometry"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func newTrigTestHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	reg := generator.NewRegistry()
	trigonometry.Register(reg)
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func parseRational(t *testing.T, s string) float64 {
	t.Helper()
	if numStr, denStr, ok := strings.Cut(s, "/"); ok {
		num, err1 := strconv.Atoi(numStr)
		den, err2 := strconv.Atoi(denStr)
		if err1 != nil || err2 != nil || den == 0 {
			t.Fatalf("invalid rational %q", s)
		}
		return float64(num) / float64(den)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("invalid number %q: %v", s, err)
	}
	return v
}

// countTrigRootsOnHalfOpenTurn independently enumerates solutions of
// fn(b*x) = rhs on [0, 360) degrees by sampling a uniform grid and counting
// periodic local minima of |fn(b*x) - rhs| that reach zero within tolerance.
func countTrigRootsOnHalfOpenTurn(fn string, b int, rhs float64) int {
	const steps = 36000
	vals := make([]float64, steps)
	for i := 0; i < steps; i++ {
		deg := 360.0 * float64(i) / float64(steps)
		rad := float64(b) * deg * math.Pi / 180.0
		var v float64
		if fn == "cos" {
			v = math.Cos(rad)
		} else {
			v = math.Sin(rad)
		}
		vals[i] = math.Abs(v - rhs)
	}
	roots := 0
	for i := 0; i < steps; i++ {
		prev := vals[(i+steps-1)%steps]
		next := vals[(i+1)%steps]
		if vals[i] <= prev && vals[i] < next && vals[i] < 1e-2 {
			roots++
		}
	}
	return roots
}

func TestMultipleAngleIndependentOracle(t *testing.T) {
	reg, router := newTrigTestHarness(t)
	t.Run("KP1", func(t *testing.T) { verifyMultipleAngleKP1(t, reg, router) })
	t.Run("KP2", func(t *testing.T) { verifyMultipleAngleKP2(t, reg, router) })
	t.Run("KP3", func(t *testing.T) { verifyMultipleAngleKP3(t, reg, router) })
}

func verifyMultipleAngleKP1(t *testing.T, reg *generator.Registry, router *grader.Router) {
	t.Helper()
	kp1Re := regexp.MustCompile(`sin x = (\d+)/(\d+) and cos x = (\d+)/(\d+)`)
	for draw := 0; draw < 120; draw++ {
		p1, err := reg.GenerateContext("trig.eq.multiple_angle", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 1})
		if err != nil {
			t.Fatalf("kp1 generate: %v", err)
		}
		m1 := kp1Re.FindStringSubmatch(p1.Question)
		if m1 == nil {
			t.Fatalf("kp1 unexpected question: %q", p1.Question)
		}
		a, _ := strconv.Atoi(m1[1])
		c1, _ := strconv.Atoi(m1[2])
		b, _ := strconv.Atoi(m1[3])
		c2, _ := strconv.Atoi(m1[4])
		sinX := float64(a) / float64(c1)
		cosX := float64(b) / float64(c2)
		if math.Abs(sinX*sinX+cosX*cosX-1) > 1e-12 {
			t.Fatalf("kp1 impossible sin/cos pair in %q: sin^2+cos^2 = %.6f", p1.Question, sinX*sinX+cosX*cosX)
		}
		x := math.Atan2(sinX, cosX)
		wantSin2x := math.Sin(2 * x)
		if res := router.Grade(grader.GradingNumeric, p1.Answer, strconv.FormatFloat(wantSin2x, 'f', 6, 64)); !res.Correct {
			t.Fatalf("kp1 grader rejected exact sin(2x)=%.6f for expected %q (%q)", wantSin2x, p1.Answer, p1.Question)
		}
		if res := router.Grade(grader.GradingNumeric, p1.Answer, fmt.Sprintf("%.2f", wantSin2x)); !res.Correct {
			t.Fatalf("kp1 grader rejected rounded sin(2x)=%.2f for expected %q (%q)", wantSin2x, p1.Answer, p1.Question)
		}
		wantFrac := fmt.Sprintf("%d/%d", a, c1)
		if !strings.Contains(p1.Explanation, wantFrac) {
			t.Fatalf("kp1 explanation %q missing true ratio %s", p1.Explanation, wantFrac)
		}
	}
}

func verifyMultipleAngleKP2(t *testing.T, reg *generator.Registry, router *grader.Router) {
	t.Helper()
	kp2Re := regexp.MustCompile(`How many solutions does (sin|cos)\((\d+)x\) = 0 have in the interval \[0, 360\) degrees`)
	for draw := 0; draw < 120; draw++ {
		p2, err := reg.GenerateContext("trig.eq.multiple_angle", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 2})
		if err != nil {
			t.Fatalf("kp2 generate: %v", err)
		}
		m2 := kp2Re.FindStringSubmatch(p2.Question)
		if m2 == nil {
			t.Fatalf("kp2 unexpected question: %q", p2.Question)
		}
		fn := m2[1]
		b, _ := strconv.Atoi(m2[2])
		want := countTrigRootsOnHalfOpenTurn(fn, b, 0)
		if res := router.Grade(grader.GradingNumeric, p2.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("kp2 %q: expected %q rejected independent root count %d", p2.Question, p2.Answer, want)
		}
		if res := router.Grade(grader.GradingNumeric, p2.Answer, strconv.Itoa(b)); res.Correct {
			t.Fatalf("kp2 %q: accepted half-count %d instead of %d", p2.Question, b, want)
		}
		if !strings.Contains(p2.Explanation, fmt.Sprintf("%d solutions", want)) {
			t.Fatalf("kp2 explanation %q does not match %d solutions", p2.Explanation, want)
		}
	}
}

func verifyMultipleAngleKP3(t *testing.T, reg *generator.Registry, router *grader.Router) {
	t.Helper()
	kp3Re := regexp.MustCompile(`How many solutions does sin\((\d+)x\) = (-?\d+(?:/\d+)?) have in the interval \[0, 360\) degrees`)
	seenLess, seenEqual, seenGreater := false, false, false
	for draw := 0; draw < 120; draw++ {
		p3, err := reg.GenerateContext("trig.eq.multiple_angle", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 3})
		if err != nil {
			t.Fatalf("kp3 generate: %v", err)
		}
		m3 := kp3Re.FindStringSubmatch(p3.Question)
		if m3 == nil {
			t.Fatalf("kp3 unexpected question: %q", p3.Question)
		}
		b, _ := strconv.Atoi(m3[1])
		rhs := parseRational(t, m3[2])
		switch {
		case math.Abs(rhs) < 1:
			seenLess = true
		case math.Abs(rhs) == 1:
			seenEqual = true
		default:
			seenGreater = true
		}
		want := countTrigRootsOnHalfOpenTurn("sin", b, rhs)
		if res := router.Grade(grader.GradingNumeric, p3.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("kp3 %q: expected %q rejected independent root count %d", p3.Question, p3.Answer, want)
		}
		if res := router.Grade(grader.GradingNumeric, p3.Answer, strconv.Itoa(want+1)); res.Correct {
			t.Fatalf("kp3 %q: accepted wrong count %d instead of %d", p3.Question, want+1, want)
		}
		if !strings.Contains(p3.Explanation, fmt.Sprintf("%d solutions", want)) {
			t.Fatalf("kp3 explanation %q contradicts answer %d", p3.Explanation, want)
		}
		if math.Abs(rhs) >= 1 && strings.Contains(p3.Explanation, "< 1") {
			t.Fatalf("kp3 explanation %q falsely claims |%s| < 1", p3.Explanation, m3[2])
		}
	}
	if !seenLess || !seenEqual || !seenGreater {
		t.Fatalf("kp3 did not exercise all regimes: |c|<1=%v |c|=1=%v |c|>1=%v", seenLess, seenEqual, seenGreater)
	}
}

func TestDampingKP3IndependentOracle(t *testing.T) {
	reg, router := newTrigTestHarness(t)
	re := regexp.MustCompile(`e\^\(-kt\)\. Give the exponent at t = (\d+) when k = (\d+)\.`)

	for draw := 0; draw < 120; draw++ {
		p, err := reg.GenerateContext("trig.graph.damping", generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 3})
		if err != nil {
			t.Fatalf("damping kp3 generate: %v", err)
		}
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected damping kp3 question: %q", p.Question)
		}
		tv, _ := strconv.Atoi(m[1])
		kv, _ := strconv.Atoi(m[2])
		envelope := math.Exp(-float64(kv) * float64(tv))
		if !(envelope > 0 && envelope < 1) {
			t.Fatalf("damped envelope must decay in (0, 1), got %v", envelope)
		}
		want := int(math.Round(math.Log(envelope)))
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("damping kp3 %q: expected %q rejected negative exponent %d", p.Question, p.Answer, want)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(-want)); res.Correct {
			t.Fatalf("damping kp3 %q: accepted positive exponent %d instead of %d", p.Question, -want, want)
		}
		wantTail := fmt.Sprintf("The answer is %d.", want)
		if !strings.Contains(p.Explanation, wantTail) {
			t.Fatalf("damping kp3 rendered explanation %q missing %q", p.Explanation, wantTail)
		}
	}
}
