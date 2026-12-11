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

func newLiveTrigRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func newTrigRouter(t *testing.T) *grader.Router {
	t.Helper()
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return router
}

func assertTrigNumericGrade(t *testing.T, router *grader.Router, want, got, wrong int, ctx string) {
	t.Helper()
	wantStr := strconv.Itoa(want)
	gotStr := strconv.Itoa(got)
	wrongStr := strconv.Itoa(wrong)
	if gotStr != wantStr {
		t.Fatalf("%s: answer = %q, want %q", ctx, gotStr, wantStr)
	}
	if !router.Grade(grader.GradingNumeric, wantStr, gotStr).Correct {
		t.Fatalf("%s: router rejected valid answer %q", ctx, gotStr)
	}
	if router.Grade(grader.GradingNumeric, wantStr, wrongStr).Correct {
		t.Fatalf("%s: router accepted wrong answer %q for expected %q", ctx, wrongStr, wantStr)
	}
}

func mustTrigAtoi(t *testing.T, s, label string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("parse %s %q: %v", label, s, err)
	}
	return v
}

func chebTIndependent(n, x int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	prev, cur := 1, x
	for k := 2; k <= n; k++ {
		prev, cur = cur, 2*x*cur-prev
	}
	return cur
}

func chebUIndependent(n, x int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return 2 * x
	}
	prev, cur := 1, 2*x
	for k := 2; k <= n; k++ {
		prev, cur = cur, 2*x*cur-prev
	}
	return cur
}

func parseLabeledItems(t *testing.T, q string) []string {
	t.Helper()
	re := regexp.MustCompile(`\(([a-h])\) `)
	locs := re.FindAllStringIndex(q, -1)
	if len(locs) != 8 {
		t.Fatalf("expected 8 labeled items in %q, got %d", q, len(locs))
	}
	items := make([]string, 0, len(locs))
	for i, loc := range locs {
		start := loc[1]
		end := len(q)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		} else if idx := strings.Index(q[start:], "(enter a number)"); idx >= 0 {
			end = start + idx
		}
		items = append(items, strings.TrimSpace(q[start:end]))
	}
	return items
}

func TestPhaseShiftWorkedSolutionMatchesInsideSign(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)
	rePrompt := regexp.MustCompile(`What is the phase shift of \$y = (\d+)\\sin\((\d+)x ([+-]) (\d+)\^\{\\circ\}\)\$, in degrees\?`)

	seenPlus, seenMinus := 0, 0
	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("trig.graph.phase_shift", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(3000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		m := rePrompt.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected prompt: %q", p.Question)
		}
		b := mustTrigAtoi(t, m[2], "b")
		sign := m[3]
		c := mustTrigAtoi(t, m[4], "c")
		rhs := c
		if sign == "+" {
			seenPlus++
			rhs = -c
		} else {
			seenMinus++
		}
		wantShift := rhs / b
		wantInside := fmt.Sprintf("constant inside is $%s%d^{\\circ}$", sign, c)
		badInside := fmt.Sprintf("constant inside is $%d^{\\circ}$", rhs)
		wantEq := fmt.Sprintf("$%dx = %d^{\\circ}$", b, rhs)
		if strings.Contains(p.Explanation, badInside) {
			t.Fatalf("sign inversion in phase shift explanation (%q):\n%s", p.Question, p.Explanation)
		}
		if !strings.Contains(p.Explanation, wantInside) || !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("missing %q or %q:\n%s", wantInside, wantEq, p.Explanation)
		}
		assertTrigNumericGrade(t, router, wantShift, mustTrigAtoi(t, p.Answer, "answer"), -wantShift, p.Question)
	}
	if seenPlus == 0 || seenMinus == 0 {
		t.Fatalf("did not cover both signs: plus=%d minus=%d", seenPlus, seenMinus)
	}
}

func TestGradianWorkedSolutionMatchesActualScalePair(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)
	reGradToDeg := regexp.MustCompile(`Convert (\d+) gradians to degrees, using 100 gradians = 90 degrees\.`)
	reDegToGradKP2 := regexp.MustCompile(`Convert (\d+) degrees to gradians, using 90 degrees = 100 gradians\.`)
	reDegToGradKP3 := regexp.MustCompile(`Convert (\d+) degrees to gradians\.`)

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("trig.basics.gradian", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(4000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			if strings.Contains(p.Explanation, "scales that pair by") {
				t.Fatalf("kp%d kept false 100:90 scaling claim:\n%s", kp, p.Explanation)
			}
			got := mustTrigAtoi(t, p.Answer, "answer")
			switch kp {
			case 1:
				m := reGradToDeg.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected prompt: %q", p.Question)
				}
				grad := mustTrigAtoi(t, m[1], "grad")
				k := grad / 10
				want := 9 * k
				wantStep := fmt.Sprintf("%d × 9 = %d degrees", k, want)
				if !strings.Contains(p.Explanation, "10 gradians equal 9 degrees") || !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 missing 10:9 pair or %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			case 2:
				m := reDegToGradKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected prompt: %q", p.Question)
				}
				deg := mustTrigAtoi(t, m[1], "deg")
				k := deg / 9
				want := 10 * k
				wantStep := fmt.Sprintf("%d × 10 = %d gradians", k, want)
				if !strings.Contains(p.Explanation, "10 gradians equal 9 degrees") || !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp2 missing 10:9 pair or %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			default:
				m := reDegToGradKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				deg := mustTrigAtoi(t, m[1], "deg")
				k := deg / 45
				want := 50 * k
				wantStep := fmt.Sprintf("%d × 50 = %d gradians", k, want)
				if !strings.Contains(p.Explanation, "50 gradians equal 45 degrees") || !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp3 missing 50:45 pair or %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			}
		}
	}
}

func TestChebyshevFirstKindWorkedSolutionOmitsPhantomX(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)
	reKP1 := regexp.MustCompile(`what is \$T_\{(\d+)\}\((-?\d+)\)\$\?`)
	reKP2 := regexp.MustCompile(`What is \$T_\{(\d+)\}\(-1\)\$\?`)
	reKP3 := regexp.MustCompile(`What is the leading coefficient of \$T_\{(\d+)\}\(x\)\$\?`)

	for _, kp := range []int{2, 3, 1} {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("trig.adv.chebyshev", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(5000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			got := mustTrigAtoi(t, p.Answer, "answer")
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected prompt: %q", p.Question)
				}
				n, x := mustTrigAtoi(t, m[1], "n"), mustTrigAtoi(t, m[2], "x")
				want := chebTIndependent(n, x)
				wantStep := fmt.Sprintf("T_%d(%d) = %d", n, x, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 missing %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected prompt: %q", p.Question)
				}
				n := mustTrigAtoi(t, m[1], "n")
				want := 1
				if n%2 == 1 {
					want = -1
				}
				if strings.Contains(p.Explanation, "The evaluation point is") {
					t.Fatalf("kp2 leaked unused random x:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("T_%d(-1) = (-1)^%d = %d", n, n, want)
				if !strings.Contains(p.Explanation, wantStep) || p.Facts["x"] != "-1" {
					t.Fatalf("kp2 missing %q or wrong x=%q:\n%s", wantStep, p.Facts["x"], p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, -want, p.Question)
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				n := mustTrigAtoi(t, m[1], "n")
				want := 1 << (n - 1)
				if strings.Contains(p.Explanation, "The evaluation point is") {
					t.Fatalf("kp3 leaked phantom evaluation point:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("2^%d = %d", n-1, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp3 missing %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			}
		}
	}
}

func TestChebyshevSecondKindWorkedSolutionOmitsPhantomX(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)
	reKP1 := regexp.MustCompile(`what is \$U_\{(\d+)\}\((-?\d+)\)\$\?`)
	reKP2 := regexp.MustCompile(`What is the leading coefficient of \$U_\{(\d+)\}\(x\)\$\?`)
	reKP3 := regexp.MustCompile(`What is \$U_\{(\d+)\}\(-1\)\$\?`)

	for _, kp := range []int{2, 3, 1} {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("trig.adv.chebyshev_second", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(6000 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			got := mustTrigAtoi(t, p.Answer, "answer")
			switch kp {
			case 1:
				m := reKP1.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp1 unexpected prompt: %q", p.Question)
				}
				n, x := mustTrigAtoi(t, m[1], "n"), mustTrigAtoi(t, m[2], "x")
				want := chebUIndependent(n, x)
				wantStep := fmt.Sprintf("U_%d(%d) = %d", n, x, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp1 missing %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			case 2:
				m := reKP2.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp2 unexpected prompt: %q", p.Question)
				}
				n := mustTrigAtoi(t, m[1], "n")
				want := 1 << n
				if strings.Contains(p.Explanation, "Read ") || strings.Contains(p.Explanation, "publishes ") {
					t.Fatalf("kp2 leaked phantom x boilerplate:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("2^%d = %d", n, want)
				if !strings.Contains(p.Explanation, wantStep) {
					t.Fatalf("kp2 missing %q:\n%s", wantStep, p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, want+1, p.Question)
			default:
				m := reKP3.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				n := mustTrigAtoi(t, m[1], "n")
				want := n + 1
				if n%2 == 1 {
					want = -(n + 1)
				}
				if strings.Contains(p.Explanation, "Read ") || strings.Contains(p.Explanation, "publishes ") {
					t.Fatalf("kp3 leaked contradictory x boilerplate:\n%s", p.Explanation)
				}
				wantStep := fmt.Sprintf("U_%d(-1) = (-1)^%d × %d = %d", n, n, n+1, want)
				if !strings.Contains(p.Explanation, wantStep) || p.Facts["x"] != "-1" {
					t.Fatalf("kp3 missing %q or wrong x=%q:\n%s", wantStep, p.Facts["x"], p.Explanation)
				}
				assertTrigNumericGrade(t, router, want, got, -want, p.Question)
			}
		}
	}
}

func TestInverseTrigArctanRangeExplainsHorizontalAsymptotes(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)
	truth := map[string]bool{
		"arcsin has domain [-1, 1]":                               true,
		"arccos has range [0, pi]":                                true,
		"arctan has range (-pi/2, pi/2)":                          true,
		"arcsin(sin x) = x only on [-pi/2, pi/2]":                 true,
		"arctan is defined for every real number":                 true,
		"arccos is decreasing on [-1, 1]":                         true,
		"arcsin is an odd function":                               true,
		"arctan has horizontal asymptotes y = pi/2 and y = -pi/2": true,
		"arcsin has range [0, pi]":                                false,
		"arccos has domain [-pi/2, pi/2]":                         false,
		"arctan has range all real numbers":                       false,
		"arcsin is defined for every real number":                 false,
		"arccos is an odd function":                               false,
		"every inverse trigonometric function has period 2pi":     false,
		"arcsin(sin x) = x for every real x":                      false,
		"arctan has a vertical asymptote at x = pi/2":             false,
	}

	seenTarget := 0
	for i := 0; i < 150; i++ {
		p, err := reg.GenerateContext("trig.adv.inverse", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(7000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		items := parseLabeledItems(t, p.Question)
		wantCount := 0
		hasTarget := false
		for _, item := range items {
			ok, known := truth[item]
			if !known {
				t.Fatalf("unexpected statement in prompt: %q", item)
			}
			if ok {
				wantCount++
			}
			if item == "arctan has range (-pi/2, pi/2)" {
				hasTarget = true
			}
		}
		assertTrigNumericGrade(t, router, wantCount, mustTrigAtoi(t, p.Answer, "answer"), wantCount+1, p.Question)
		if hasTarget {
			seenTarget++
			if strings.Contains(p.Explanation, "between the two vertical asymptotes") {
				t.Fatalf("explanation falsely calls arctan asymptotes vertical:\n%s", p.Explanation)
			}
			wantNote := "arctan has range (-pi/2, pi/2): yes, The principal tangent inverse stays strictly between its horizontal asymptotes y = -pi/2 and y = pi/2."
			if !strings.Contains(p.Explanation, wantNote) {
				t.Fatalf("explanation missing %q:\n%s", wantNote, p.Explanation)
			}
		}
	}
	if seenTarget < 20 {
		t.Fatalf("expected target statement at least 20 times, got %d", seenTarget)
	}
}

func evalHyperbolicIdentityIndependent(stmt string) (bool, bool) {
	x, y := 0.7, 0.4
	sx, cx, tx := math.Sinh(x), math.Cosh(x), math.Tanh(x)
	sy, cy := math.Sinh(y), math.Cosh(y)
	sechx := 1.0 / cx
	eq := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

	switch stmt {
	case "cosh^2 x - sinh^2 x = 1":
		return eq(cx*cx-sx*sx, 1), true
	case "sinh(x+y) = sinh x cosh y + cosh x sinh y":
		return eq(math.Sinh(x+y), sx*cy+cx*sy), true
	case "cosh(x+y) = cosh x cosh y + sinh x sinh y":
		return eq(math.Cosh(x+y), cx*cy+sx*sy), true
	case "sinh 2x = 2 sinh x cosh x":
		return eq(math.Sinh(2*x), 2*sx*cx), true
	case "cosh 2x = cosh^2 x + sinh^2 x":
		return eq(math.Cosh(2*x), cx*cx+sx*sx), true
	case "cosh 2x = 2 cosh^2 x - 1":
		return eq(math.Cosh(2*x), 2*cx*cx-1), true
	case "tanh x = sinh x / cosh x":
		return eq(tx, sx/cx), true
	case "sech^2 x = 1 - tanh^2 x":
		return eq(sechx*sechx, 1-tx*tx), true
	case "cosh^2 x + sinh^2 x = 1":
		return eq(cx*cx+sx*sx, 1), true
	case "sinh(x+y) = sinh x cosh y - cosh x sinh y":
		return eq(math.Sinh(x+y), sx*cy-cx*sy), true
	case "cosh(x+y) = cosh x cosh y - sinh x sinh y":
		return eq(math.Cosh(x+y), cx*cy-sx*sy), true
	case "sinh 2x = sinh x cosh x":
		return eq(math.Sinh(2*x), sx*cx), true
	case "cosh 2x = cosh^2 x - sinh^2 x":
		return eq(math.Cosh(2*x), cx*cx-sx*sx), true
	case "tanh x = cosh x / sinh x":
		return eq(tx, cx/sx), true
	case "sech^2 x = 1 + tanh^2 x":
		return eq(sechx*sechx, 1+tx*tx), true
	case "cosh^2 x - sinh^2 x = 0":
		return eq(cx*cx-sx*sx, 0), true
	default:
		return false, false
	}
}

func TestHyperbolicIdentitiesSinhSumDoesNotMisstateCircularSine(t *testing.T) {
	reg := newLiveTrigRegistry(t)
	router := newTrigRouter(t)

	seenTarget := 0
	for i := 0; i < 150; i++ {
		p, err := reg.GenerateContext("trig.hyperbolic.identities", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(8000 + i),
		})
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		items := parseLabeledItems(t, p.Question)
		wantCount := 0
		hasTarget := false
		for _, item := range items {
			ok, known := evalHyperbolicIdentityIndependent(item)
			if !known {
				t.Fatalf("unexpected hyperbolic identity in prompt: %q", item)
			}
			if ok {
				wantCount++
			}
			if item == "sinh(x+y) = sinh x cosh y - cosh x sinh y" {
				hasTarget = true
			}
		}
		assertTrigNumericGrade(t, router, wantCount, mustTrigAtoi(t, p.Answer, "answer"), wantCount+1, p.Question)
		if hasTarget {
			seenTarget++
			if strings.Contains(p.Explanation, "That is the circular sine formula") {
				t.Fatalf("explanation falsely attributes minus sign to circular sin(x+y):\n%s", p.Explanation)
			}
			wantNote := "sinh(x+y) = sinh x cosh y - cosh x sinh y: no, The minus sign belongs to sinh(x-y); both sinh(x+y) and circular sin(x+y) add."
			if !strings.Contains(p.Explanation, wantNote) {
				t.Fatalf("explanation missing %q:\n%s", wantNote, p.Explanation)
			}
		}
	}
	if seenTarget < 20 {
		t.Fatalf("expected target identity at least 20 times, got %d", seenTarget)
	}
}
