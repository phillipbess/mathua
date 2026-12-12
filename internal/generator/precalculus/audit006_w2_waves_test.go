package precalculus

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func auditW2WavesRegistry(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func auditW2WavesGrade(t *testing.T, router *grader.Router, expected, userAnswer string) {
	t.Helper()
	res := router.Grade(grader.GradingNumeric, expected, userAnswer)
	if !res.Correct {
		t.Fatalf("Router.Grade(numeric, expected=%q, user=%q) rejected valid answer: %s", expected, userAnswer, res.Feedback)
	}
}

func auditW2WavesGCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func auditW2WavesParseLinear(s string) (int, int, bool) {
	c := strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	parts := strings.SplitN(c, "x", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	var m int
	switch parts[0] {
	case "", "+":
		m = 1
	case "-":
		m = -1
	default:
		v, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, false
		}
		m = v
	}
	b := 0
	if parts[1] != "" {
		v, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, false
		}
		b = v
	}
	return m, b, true
}

func TestAudit006W2WavesSeriesBound(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	kp2Re := regexp.MustCompile(`ratio (?:r = )?1/(\d+)\..*over (\d+)\?`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.seq.series_bound", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 2,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := kp2Re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: parse failed %q", i, p.Question)
		}
		k, err1 := strconv.Atoi(m[1])
		den, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil || k != den {
			t.Fatalf("sample %d: inconsistent denominator k=%q den=%q", i, m[1], m[2])
		}
		auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(k-1))
		if strings.Contains(p.Explanation, "1 minus 1/r") || strings.Contains(p.Explanation, "(r-1)/r") {
			t.Fatalf("sample %d: variable collision in explanation\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		wantFrac := fmt.Sprintf("%d/%d", k-1, k)
		if !strings.Contains(p.Explanation, wantFrac) {
			t.Fatalf("sample %d: explanation missing %s: %q", i, wantFrac, p.Explanation)
		}
	}
}

func TestAudit006W2WavesOneToOne(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.func.one_to_one", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 1,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		want := "1"
		if strings.Contains(p.Question, "^2") || strings.Contains(p.Question, "|") {
			want = "0"
		}
		auditW2WavesGrade(t, router, p.Answer, want)
		if strings.Contains(p.Explanation, "a cubic and a nonzero linear") {
			t.Fatalf("sample %d: false universal claim about general cubics\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		if !strings.Contains(strings.ToLower(p.Explanation), "monotonic") {
			t.Fatalf("sample %d: explanation must qualify monotonic cubic: %q", i, p.Explanation)
		}
	}
}

func TestAudit006W2WavesConicPolar(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	qRe := regexp.MustCompile(`\$r=(\d+)/\((\d+)\+(\d*)\\cos\\theta\)\$`)

	fracSeen := 0
	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.conic.polar", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: parse failed %q", i, p.Question)
		}
		num, err1 := strconv.Atoi(m[1])
		den, err2 := strconv.Atoi(m[2])
		en := 1
		if m[3] != "" {
			v, err3 := strconv.Atoi(m[3])
			if err3 != nil {
				t.Fatalf("sample %d: parse en %q: %v", i, m[3], err3)
			}
			en = v
		}
		if err1 != nil || err2 != nil || num%en != 0 {
			t.Fatalf("sample %d: parse ints failed", i)
		}
		wantD := num / en
		auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(wantD))
		if den > 1 {
			fracSeen++
			falseClaim := fmt.Sprintf("ed=%d", num)
			if strings.Contains(p.Explanation, falseClaim) && !strings.Contains(p.Explanation, fmt.Sprintf("ed=%d/%d", num, den)) {
				t.Fatalf("sample %d: false ed claim for e_den=%d\nQ: %s\nA: %s\nE: %s", i, den, p.Question, p.Answer, p.Explanation)
			}
			wantED := fmt.Sprintf("ed=%d/%d", num, den)
			if !strings.Contains(p.Explanation, wantED) {
				t.Fatalf("sample %d: explanation missing %s: %q", i, wantED, p.Explanation)
			}
		}
	}
	if fracSeen == 0 {
		t.Fatal("expected at least one draw with e_den > 1")
	}
}

func TestAudit006W2WavesPiecewiseOperations(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	defRe := regexp.MustCompile(`\$f\(x\)=([^$]+)\$ for \$x<0\$, \$f\(x\)=([^$]+)\$ for \$x\\ge0\$, \$g\(x\)=([^$]+)\$ for \$x<1\$ and \$g\(x\)=([^$]+)\$ for \$x\\ge1\$`)
	xKP2Re := regexp.MustCompile(`what is \$f\((-?\d+)\)g\((-?\d+)\)\$\?`)
	xKP3Re := regexp.MustCompile(`applies at \$x=(-?\d+)\$\?`)

	const samples = 120
	for i := 0; i < samples; i++ {
		for _, kp := range []int{2, 3} {
			p, err := reg.GenerateContext("precalc.func.piecewise_operations", generator.GeneratorContext{
				Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: kp,
			})
			if err != nil {
				t.Fatalf("sample %d kp%d generate: %v", i, kp, err)
			}
			if strings.Contains(p.Question, "For the same piecewise functions") {
				t.Fatalf("sample %d kp%d: dangling reference in prompt\nQ: %s\nA: %s\nE: %s", i, kp, p.Question, p.Answer, p.Explanation)
			}
			dm := defRe.FindStringSubmatch(p.Question)
			if dm == nil {
				t.Fatalf("sample %d kp%d: missing full definitions of f and g\nQ: %s", i, kp, p.Question)
			}
			a, b, ok1 := auditW2WavesParseLinear(dm[1])
			c, d, ok2 := auditW2WavesParseLinear(dm[2])
			e, f2, ok3 := auditW2WavesParseLinear(dm[3])
			g, h, ok4 := auditW2WavesParseLinear(dm[4])
			if !ok1 || !ok2 || !ok3 || !ok4 {
				t.Fatalf("sample %d kp%d: could not parse linear branches %v", i, kp, dm[1:])
			}
			if kp == 2 {
				xm := xKP2Re.FindStringSubmatch(p.Question)
				if xm == nil || xm[1] != xm[2] {
					t.Fatalf("sample %d kp2: could not parse x in %q", i, p.Question)
				}
				x, err := strconv.Atoi(xm[1])
				if err != nil {
					t.Fatalf("sample %d kp2: parse x: %v", i, err)
				}
				fv := a*x + b
				if x >= 0 {
					fv = c*x + d
				}
				gv := e*x + f2
				if x >= 1 {
					gv = g*x + h
				}
				auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(fv*gv))
			} else {
				xm := xKP3Re.FindStringSubmatch(p.Question)
				if xm == nil {
					t.Fatalf("sample %d kp3: could not parse x in %q", i, p.Question)
				}
				x, err := strconv.Atoi(xm[1])
				if err != nil {
					t.Fatalf("sample %d kp3: parse x: %v", i, err)
				}
				want := "3"
				if x < 0 {
					want = "1"
				} else if x < 1 {
					want = "2"
				}
				auditW2WavesGrade(t, router, p.Answer, want)
			}
		}
	}
}

func TestAudit006W2WavesExpFitting(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	kp1Re := regexp.MustCompile(`multiplies by 2 each step\. After (\d+) steps the value has multiplied by 2 to`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.exp.fitting", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 1,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := kp1Re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: KP1 omits constant multiplier 2\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		auditW2WavesGrade(t, router, p.Answer, m[1])
	}
}

func TestAudit006W2WavesFibonacci(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	kp3Re := regexp.MustCompile(`F\(k\) = F\(k-1\) \+ F\(k-2\).*up to F\((\d+)\)`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.seq.fibonacci", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		if strings.Contains(p.Question, "initial terms before the recurrence starts") {
			t.Fatalf("sample %d: contradictory KP3 prompt\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		m := kp3Re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: KP3 prompt missing clear 2-term recurrence: %q", i, p.Question)
		}
		target, err := strconv.Atoi(m[1])
		if err != nil || target < 3 {
			t.Fatalf("sample %d: target index %q must be >= 3", i, m[1])
		}
		auditW2WavesGrade(t, router, p.Answer, "2")
	}
}

func TestAudit006W2WavesEndBehavior(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	kp1Re := regexp.MustCompile(`degree (\d+) with a positive leading coefficient`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.func.end_behavior", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 1,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		if strings.Contains(p.Question, "fall in opposite directions") {
			t.Fatalf("sample %d: broken phrasing in KP1\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		m := kp1Re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: KP1 omits positive leading coefficient\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		deg, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("sample %d: parse deg: %v", i, err)
		}
		want := "0"
		if deg%2 == 0 {
			want = "1"
		}
		auditW2WavesGrade(t, router, p.Answer, want)
	}
}

func TestAudit006W2WavesExpInequality(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)

	const samples = 120
	for i := 0; i < samples; i++ {
		p1, err := reg.GenerateContext("precalc.exp.inequality", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 1,
		})
		if err != nil {
			t.Fatalf("sample %d kp1 generate: %v", i, err)
		}
		if !strings.Contains(p1.Question, "and 0 for no") {
			t.Fatalf("sample %d kp1: omits 'and 0 for no'\nQ: %s\nA: %s\nE: %s", i, p1.Question, p1.Answer, p1.Explanation)
		}
		auditW2WavesGrade(t, router, p1.Answer, "0")

		p3, err := reg.GenerateContext("precalc.exp.inequality", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d kp3 generate: %v", i, err)
		}
		if !strings.Contains(p3.Question, "positive horizontal line") || !strings.Contains(p3.Question, "c > 0") {
			t.Fatalf("sample %d kp3: omits positive horizontal line y = c (c > 0)\nQ: %s\nA: %s\nE: %s", i, p3.Question, p3.Answer, p3.Explanation)
		}
		auditW2WavesGrade(t, router, p3.Answer, "1")
	}
}

func TestAudit006W2WavesPartialFractionsQuadratic(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	quadRe := regexp.MustCompile(`\$x\^2([+-]\d*) ?x\+(\d+)\$`)
	badNegSq := regexp.MustCompile(`\$-(\d+)\^2`)

	negPSeen := 0
	const samples = 180
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.partial_fractions.quadratic", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := quadRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse quadratic from %q", i, p.Question)
		}
		var pv int
		switch m[1] {
		case "+":
			pv = 1
		case "-":
			pv = -1
		default:
			v, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("sample %d: parse p %q: %v", i, m[1], err)
			}
			pv = v
		}
		q, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("sample %d: parse q %q: %v", i, m[2], err)
		}
		disc := pv*pv - 4*q
		if disc >= 0 {
			t.Fatalf("sample %d: reducible quadratic labeled irreducible (p=%d, q=%d, disc=%d)\nQ: %s\nA: %s\nE: %s",
				i, pv, q, disc, p.Question, p.Answer, p.Explanation)
		}
		auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(disc))
		if pv < 0 {
			negPSeen++
			if badNegSq.MatchString(p.Explanation) {
				t.Fatalf("sample %d: unparenthesized negative square in explanation\nQ: %s\nA: %s\nE: %s",
					i, p.Question, p.Answer, p.Explanation)
			}
			wantTerm := fmt.Sprintf("(%d)^2", pv)
			if !strings.Contains(p.Explanation, wantTerm) {
				t.Fatalf("sample %d: explanation missing %s: %q", i, wantTerm, p.Explanation)
			}
		}
	}
	if negPSeen == 0 {
		t.Fatal("expected at least one negative p draw")
	}
}

func TestAudit006W2WavesAsymptoteIntersection(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	qRe := regexp.MustCompile(`\$f\(x\)=[^$]+([+-]\d+)/\(x([+-]\d+)\)\$.*signed vertical offset \$f\((-?\d+)\)-y\((-?\d+)\)\$`)

	negOffSeen := 0
	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.rational.asymptote_intersection", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		if strings.Contains(p.Question, "how far above") {
			t.Fatalf("sample %d: ambiguous 'how far above' phrasing\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil || m[3] != m[4] {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		k, err1 := strconv.Atoi(m[1])
		shift, err2 := strconv.Atoi(m[2])
		x0, err3 := strconv.Atoi(m[3])
		if err1 != nil || err2 != nil || err3 != nil {
			t.Fatalf("sample %d: parse ints failed", i)
		}
		denom := x0 + shift
		if denom == 0 || k%denom != 0 {
			t.Fatalf("sample %d: non-integer offset k=%d denom=%d", i, k, denom)
		}
		want := k / denom
		if want < 0 {
			negOffSeen++
		}
		auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(want))
	}
	if negOffSeen == 0 {
		t.Fatal("expected negative vertical offset draws")
	}
}

func TestAudit006W2WavesSlope(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	qRe := regexp.MustCompile(`rises (\d+) units over a run of (\d+) units`)

	const samples = 180
	for i := 0; i < samples; i++ {
		for _, kp := range []int{1, 2} {
			p, err := reg.GenerateContext("precalc.analytic.slope", generator.GeneratorContext{
				Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: kp,
			})
			if err != nil {
				t.Fatalf("sample %d kp%d generate: %v", i, kp, err)
			}
			m := qRe.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("sample %d kp%d: parse failed %q", i, kp, p.Question)
			}
			rise, err1 := strconv.Atoi(m[1])
			run, err2 := strconv.Atoi(m[2])
			if err1 != nil || err2 != nil {
				t.Fatalf("sample %d kp%d: parse ints failed", i, kp)
			}
			if auditW2WavesGCD(rise, run) != 1 || run < 2 {
				t.Fatalf("sample %d kp%d: non-coprime or trivial slope (%d/%d)\nQ: %s\nA: %s\nE: %s",
					i, kp, rise, run, p.Question, p.Answer, p.Explanation)
			}
			want := rise
			if kp == 2 {
				want = run
			}
			auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(want))
		}
	}
}

func TestAudit006W2WavesExpPH(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	qRe := regexp.MustCompile(`A pH decrease of (\d+) units multiplies`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.exp.ph", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 3,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: KP3 omits direction 'decrease'\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		auditW2WavesGrade(t, router, p.Answer, m[1])
	}
}

func TestAudit006W2WavesEffectiveRate(t *testing.T) {
	reg, router := auditW2WavesRegistry(t)
	qRe := regexp.MustCompile(`nominal rate of (\d+)% is split evenly across (\d+) compounding periods.*reduced fraction of a percent`)

	const samples = 180
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.exp.effective_rate", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(1000 + i), KPOrdinal: 2,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: ambiguous KP2 prompt\nQ: %s\nA: %s\nE: %s", i, p.Question, p.Answer, p.Explanation)
		}
		r, err1 := strconv.Atoi(m[1])
		n, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil {
			t.Fatalf("sample %d: parse ints failed", i)
		}
		if auditW2WavesGCD(r, n) != 1 || n < 2 {
			t.Fatalf("sample %d: non-coprime rate/period (%d/%d)", i, r, n)
		}
		auditW2WavesGrade(t, router, p.Answer, strconv.Itoa(n))
	}
}
