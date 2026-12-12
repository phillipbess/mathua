package precalculus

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

func auditW2Registry(t *testing.T) (*generator.Registry, *grader.Router) {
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

func auditW2Grade(t *testing.T, router *grader.Router, gt grader.GradingType, expected, userAnswer string) {
	t.Helper()
	res := router.Grade(gt, expected, userAnswer)
	if res.Unavailable {
		t.Skipf("grader %s unavailable", gt)
	}
	if !res.Correct {
		t.Fatalf("Router.Grade(%s, expected=%q, user=%q) rejected valid answer: %s", gt, expected, userAnswer, res.Feedback)
	}
}

func auditW2ParseLinearPoly(s string) (int, int, bool) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if !strings.Contains(cleaned, "x") {
		c, err := strconv.Atoi(cleaned)
		if err != nil {
			return 0, 0, false
		}
		return 0, c, true
	}
	parts := strings.SplitN(cleaned, "x", 2)
	mStr, cStr := parts[0], parts[1]
	var m int
	switch mStr {
	case "", "+":
		m = 1
	case "-":
		m = -1
	default:
		v, err := strconv.Atoi(mStr)
		if err != nil {
			return 0, 0, false
		}
		m = v
	}
	c := 0
	if cStr != "" {
		v, err := strconv.Atoi(cStr)
		if err != nil {
			return 0, 0, false
		}
		c = v
	}
	return m, c, true
}

func auditW2ParseFactorRoot(factor string) (int, bool) {
	re := regexp.MustCompile(`^\(x\s*([+-])\s*(\d+)\)$`)
	m := re.FindStringSubmatch(strings.TrimSpace(factor))
	if m == nil {
		return 0, false
	}
	mag, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, false
	}
	if m[1] == "-" {
		return mag, true
	}
	return -mag, true
}

func TestAudit006W2CorePartialFractions(t *testing.T) {
	reg, router := auditW2Registry(t)
	qRe := regexp.MustCompile(`\\frac\{([^}]+)\}\{(\(x\s*[+-]\s*\d+\))(\(x\s*[+-]\s*\d+\))\}`)
	killsRe := regexp.MustCompile(`setting \$x=(-?\d+)\$ kills the \$(\(x\s*[+-]\s*\d+\))\$ factor`)

	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.partial_fractions", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		qm := qRe.FindStringSubmatch(p.Question)
		if qm == nil {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		mCoef, kCoef, ok := auditW2ParseLinearPoly(qm[1])
		if !ok {
			t.Fatalf("sample %d: could not parse numerator %q", i, qm[1])
		}
		r1, ok1 := auditW2ParseFactorRoot(qm[2])
		r2, ok2 := auditW2ParseFactorRoot(qm[3])
		if !ok1 || !ok2 || r1 == r2 {
			t.Fatalf("sample %d: invalid roots %q %q", i, qm[2], qm[3])
		}
		num1 := mCoef*r1 + kCoef
		num2 := mCoef*r2 + kCoef
		if num1%(r1-r2) != 0 || num2%(r2-r1) != 0 {
			t.Fatalf("sample %d: non-integer partial fraction coefficients", i)
		}
		wantA := num1 / (r1 - r2)
		wantB := num2 / (r2 - r1)
		var wantAns string
		if wantB < 0 {
			wantAns = fmt.Sprintf("%d/%s - %d/%s", wantA, qm[2], -wantB, qm[3])
		} else {
			wantAns = fmt.Sprintf("%d/%s + %d/%s", wantA, qm[2], wantB, qm[3])
		}
		if res := (&partialFractionsGen{}).Grade(p.Answer, wantAns); !res.Correct {
			t.Fatalf("sample %d: custom grader rejected %q for %q", i, wantAns, p.Answer)
		}
		if res := router.Grade(grader.GradingExpression, p.Answer, wantAns); !res.Unavailable && !res.Correct {
			t.Fatalf("sample %d: Router.Grade rejected %q for %q", i, wantAns, p.Answer)
		}

		km := killsRe.FindStringSubmatch(p.Explanation)
		if km == nil {
			t.Fatalf("sample %d: explanation missing cover-up clause: %q", i, p.Explanation)
		}
		xVal, err := strconv.Atoi(km[1])
		if err != nil {
			t.Fatalf("sample %d: parse xVal %q: %v", i, km[1], err)
		}
		killedRoot, ok := auditW2ParseFactorRoot(km[2])
		if !ok {
			t.Fatalf("sample %d: parse killed factor %q", i, km[2])
		}
		if xVal != killedRoot {
			t.Fatalf("sample %d: setting x=%d does not kill %s (root=%d)\nQ: %s\nA: %s\nE: %s",
				i, xVal, km[2], killedRoot, p.Question, p.Answer, p.Explanation)
		}
	}
}

func TestAudit006W2CoreZerosMultiplicity(t *testing.T) {
	reg, router := auditW2Registry(t)
	qRe := regexp.MustCompile(`\(x - (-?\d+)\)\^\{(\d+)\}\(x - (-?\d+)\)\^\{(\d+)\}.*zero at \$x = (-?\d+)\$`)

	evenSeen, oddSeen := 0, 0
	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.poly.zeros_multiplicity", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		r1, err1 := strconv.Atoi(m[1])
		k1, err2 := strconv.Atoi(m[2])
		r2, err3 := strconv.Atoi(m[3])
		k2, err4 := strconv.Atoi(m[4])
		target, err5 := strconv.Atoi(m[5])
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil {
			t.Fatalf("sample %d: parse ints failed", i)
		}
		var want int
		switch target {
		case r1:
			want = k1
		case r2:
			want = k2
		default:
			t.Fatalf("sample %d: target %d not among roots %d, %d", i, target, r1, r2)
		}
		auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(want))
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)).Correct {
			t.Fatalf("sample %d: wrong answer %d accepted for %q", i, want+1, p.Answer)
		}

		lower := strings.ToLower(p.Explanation)
		if want%2 == 0 {
			evenSeen++
			if !strings.Contains(lower, "even") || strings.Contains(lower, "odd") {
				t.Fatalf("sample %d: even k=%d explanation wrong: %q", i, want, p.Explanation)
			}
		} else {
			oddSeen++
			if strings.Contains(lower, "even") || strings.Contains(lower, "rather than passing through") {
				t.Fatalf("sample %d: odd k=%d explanation falsely claims even behavior\nQ: %s\nA: %s\nE: %s",
					i, want, p.Question, p.Answer, p.Explanation)
			}
			if !strings.Contains(lower, "odd") || !strings.Contains(lower, "cross") {
				t.Fatalf("sample %d: odd k=%d explanation should state odd crossing behavior: %q", i, want, p.Explanation)
			}
		}
	}
	if evenSeen == 0 || oddSeen == 0 {
		t.Fatalf("expected both even and odd multiplicities, saw even=%d odd=%d", evenSeen, oddSeen)
	}
}

func auditW2ParseConicCoeffs(expr string) (int, int, int, int, int, int, bool) {
	s := strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	termRe := regexp.MustCompile(`([+-]?\d*)(x\^2|xy|y\^2|x|y|)`)
	var a, b, c, d, e, f int
	pos := 0
	for pos < len(s) {
		loc := termRe.FindStringSubmatchIndex(s[pos:])
		if loc == nil || loc[0] != 0 || loc[1] == 0 {
			return 0, 0, 0, 0, 0, 0, false
		}
		coefStr := s[pos+loc[2] : pos+loc[3]]
		varStr := s[pos+loc[4] : pos+loc[5]]
		pos += loc[1]
		var coef int
		switch coefStr {
		case "", "+":
			coef = 1
		case "-":
			coef = -1
		default:
			v, err := strconv.Atoi(coefStr)
			if err != nil {
				return 0, 0, 0, 0, 0, 0, false
			}
			coef = v
		}
		switch varStr {
		case "x^2":
			a += coef
		case "xy":
			b += coef
		case "y^2":
			c += coef
		case "x":
			d += coef
		case "y":
			e += coef
		case "":
			f += coef
		}
	}
	return a, b, c, d, e, f, true
}

func TestAudit006W2CoreConicGeneral(t *testing.T) {
	reg, router := auditW2Registry(t)
	qRe := regexp.MustCompile(`For the conic (.+) = 0, what is the discriminant`)

	const samples = 300
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.conic.general", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		a, b, c, d, e, f, ok := auditW2ParseConicCoeffs(m[1])
		if !ok {
			t.Fatalf("sample %d: could not parse conic %q", i, m[1])
		}
		disc := b*b - 4*a*c
		auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(disc))
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(disc+1)).Correct {
			t.Fatalf("sample %d: wrong discriminant accepted", i)
		}
		det4 := 4*a*c*f + b*d*e - a*e*e - b*b*f - c*d*d
		if det4 == 0 {
			t.Fatalf("sample %d: degenerate conic det(M)=0\nQ: %s\nA: %s\nE: %s",
				i, p.Question, p.Answer, p.Explanation)
		}
		if disc < 0 && a*det4 >= 0 {
			t.Fatalf("sample %d: empty conic (disc=%d, A*4det(M)=%d >= 0)\nQ: %s\nA: %s\nE: %s",
				i, disc, a*det4, p.Question, p.Answer, p.Explanation)
		}
		wantKind := "ellipse"
		switch {
		case disc > 0:
			wantKind = "hyperbola"
		case disc == 0:
			wantKind = "parabola"
		case a == c && b == 0:
			wantKind = "circle"
		}
		if !strings.Contains(p.Explanation, wantKind) {
			t.Fatalf("sample %d: explanation missing classification %q: %q", i, wantKind, p.Explanation)
		}
	}
}

func TestAudit006W2CorePiecewise(t *testing.T) {
	reg, router := auditW2Registry(t)
	qRe := regexp.MustCompile(`(?s)(\d+)x\s*([+-]\d+)\s*&\s*x<(-?\d+)\s*\\\\\s*(\d+)x\^2-1\s*&\s*(-?\d+)\s*\\le x \\le\s*(-?\d+)\s*\\\\\s*(\d+)x\s*([+-]\d+)\s*&\s*x>(-?\d+).*Find \$f\((-?\d+)\)\$`)
	badNegPow := regexp.MustCompile(`\\cdot-\d+\^2`)

	negMiddleSeen := 0
	const samples = 180
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.func.piecewise", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		vals := make([]int, 10)
		for j := 0; j < 10; j++ {
			v, err := strconv.Atoi(m[j+1])
			if err != nil {
				t.Fatalf("sample %d: parse int %q: %v", i, m[j+1], err)
			}
			vals[j] = v
		}
		a1, c1, b1, a2, b2, a3, c3, x := vals[0], vals[1], vals[2], vals[3], vals[5], vals[6], vals[7], vals[9]
		var want int
		switch {
		case x < b1:
			want = a1*x + c1
		case x > b2:
			want = a3*x + c3
		default:
			want = a2*x*x - 1
		}
		wantStr := strconv.Itoa(want)
		if res := (&piecewiseGen{}).Grade(p.Answer, wantStr); !res.Correct {
			t.Fatalf("sample %d: custom grader rejected %q for %q", i, wantStr, p.Answer)
		}
		auditW2Grade(t, router, grader.GradingNumeric, p.Answer, wantStr)

		if x >= b1 && x <= b2 && x < 0 {
			negMiddleSeen++
			if badNegPow.MatchString(p.Explanation) {
				t.Fatalf("sample %d: unparenthesized negative square in explanation\nQ: %s\nA: %s\nE: %s",
					i, p.Question, p.Answer, p.Explanation)
			}
			wantTerm := fmt.Sprintf("(%d)^2", x)
			if !strings.Contains(p.Explanation, wantTerm) {
				t.Fatalf("sample %d: explanation missing parenthesized %s: %q", i, wantTerm, p.Explanation)
			}
		}
	}
	if negMiddleSeen == 0 {
		t.Fatal("expected at least one negative middle-branch draw")
	}
}

func auditW2FormatHundredths(n int) string {
	whole := n / 100
	frac := n % 100
	if frac == 0 {
		return strconv.Itoa(whole)
	}
	if frac%10 == 0 {
		return fmt.Sprintf("%d.%d", whole, frac/10)
	}
	return fmt.Sprintf("%d.%02d", whole, frac)
}

func TestAudit006W2CoreExpContinuous(t *testing.T) {
	reg, router := auditW2Registry(t)
	case0Re := regexp.MustCompile(`With \$r = 0\.0(\d)\$ and \$t = (\d+)\$, what is the exponent \$rt\$\?`)
	case1Re := regexp.MustCompile(`principal \$P = (\d+)\$\. What is \$A\(0\)\$\?`)
	case2Re := regexp.MustCompile(`exponent is \$(0\.0\d)t\$\. What is the annual rate \$r\$`)

	case0Seen := 0
	const samples = 300
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.exp.continuous", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		switch {
		case case0Re.MatchString(p.Question):
			case0Seen++
			m := case0Re.FindStringSubmatch(p.Question)
			rPct, err1 := strconv.Atoi(m[1])
			years, err2 := strconv.Atoi(m[2])
			if err1 != nil || err2 != nil {
				t.Fatalf("sample %d: parse r,t failed", i)
			}
			wantExact := auditW2FormatHundredths(rPct * years)
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, wantExact)
			if p.Answer != wantExact {
				t.Fatalf("sample %d: float noise in Answer=%q, want exact %q\nQ: %s\nE: %s",
					i, p.Answer, wantExact, p.Question, p.Explanation)
			}
			wantClause := fmt.Sprintf("equals %s.", wantExact)
			if !strings.Contains(p.Explanation, wantClause) {
				t.Fatalf("sample %d: float noise or mismatch in Explanation=%q, want %q", i, p.Explanation, wantClause)
			}
		case case1Re.MatchString(p.Question):
			m := case1Re.FindStringSubmatch(p.Question)
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, m[1])
		case case2Re.MatchString(p.Question):
			m := case2Re.FindStringSubmatch(p.Question)
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, m[1])
		default:
			t.Fatalf("sample %d: unrecognized prompt %q", i, p.Question)
		}
	}
	if case0Seen == 0 {
		t.Fatal("expected case 0 draws for precalc.exp.continuous")
	}
}

func TestAudit006W2CoreParametricGraph(t *testing.T) {
	reg, router := auditW2Registry(t)
	itemRe := regexp.MustCompile(`\([a-z]\) \$([^$]+)\$`)
	isParabola := map[string]bool{
		`x = t,\ y = t^2`:           true,
		`x = t^2,\ y = t`:           true,
		`x = t + h,\ y = (t + h)^2`: true,
		`x = t^2 + h,\ y = t`:       true,
		`x = kt,\ y = k^2 t^2`:      true,
		`x = k t^2,\ y = k t`:       true,
		`x = (t + h)^2,\ y = t + h`: true,
		`x = t^2,\ y = kt`:          true,
		`x = t,\ y = kt`:            false,
		`x = a\cos t,\ y = a\sin t`: false,
		`x = a\cos t,\ y = b\sin t`: false,
		`x = a\sec t,\ y = b\tan t`: false,
		`x = t,\ y = t^n`:           false,
		`x = t,\ y = e^t`:           false,
		`x = t\cos t,\ y = t\sin t`: false,
		`x = a,\ y = t`:             false,
	}

	kt2Seen := 0
	const samples = 120
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.parametric.graph", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		matches := itemRe.FindAllStringSubmatch(p.Question, -1)
		if len(matches) == 0 {
			t.Fatalf("sample %d: no parameterizations parsed from %q", i, p.Question)
		}
		want := 0
		hasKT2 := false
		for _, m := range matches {
			okVal, known := isParabola[m[1]]
			if !known {
				t.Fatalf("sample %d: unknown parameterization %q", i, m[1])
			}
			if okVal {
				want++
			}
			if m[1] == `x = k t^2,\ y = k t` {
				hasKT2 = true
			}
		}
		auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(want))
		if hasKT2 {
			kt2Seen++
			if strings.Contains(p.Explanation, "x = y^2/k, a parabola opening rightward.") {
				t.Fatalf("sample %d: explanation unconditionally claims x=y^2/k opens rightward\nQ: %s\nA: %s\nE: %s",
					i, p.Question, p.Answer, p.Explanation)
			}
			if !strings.Contains(p.Explanation, "k > 0") || !strings.Contains(p.Explanation, "k < 0") {
				t.Fatalf("sample %d: explanation for x=kt^2, y=kt must distinguish k > 0 and k < 0: %q", i, p.Explanation)
			}
		}
	}
	if kt2Seen == 0 {
		t.Fatal("expected at least one draw containing x = k t^2, y = k t")
	}
}

func TestAudit006W2CoreObliqueAsymptote(t *testing.T) {
	reg, router := auditW2Registry(t)
	qRe := regexp.MustCompile(`\\frac\{(\d+)x\^2 \+ (-?\d+)x \+ (-?\d+)\}\{x \+ (\d+)\}`)

	const samples = 300
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.rational.oblique_asymptote", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := qRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse prompt %q", i, p.Question)
		}
		a, err1 := strconv.Atoi(m[1])
		b, err2 := strconv.Atoi(m[2])
		c, err3 := strconv.Atoi(m[3])
		d, err4 := strconv.Atoi(m[4])
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			t.Fatalf("sample %d: parse ints failed", i)
		}
		rem := a*d*d - b*d + c
		if rem == 0 {
			t.Fatalf("sample %d: removable-hole degeneracy (x+%d divides %dx^2+%dx+%d)\nQ: %s\nA: %s\nE: %s",
				i, d, a, b, c, p.Question, p.Answer, p.Explanation)
		}
		auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(a))
		if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(a+1)).Correct {
			t.Fatalf("sample %d: wrong slope %d accepted", i, a+1)
		}
	}
}

func TestAudit006W2CorePolarCoordinates(t *testing.T) {
	reg, router := auditW2Registry(t)
	ptRe := regexp.MustCompile(`\((-?\s*\d+(?:\.\d+)?),\s*(-?\s*\d+(?:\.\d+)?)\)`)

	angleSeen := 0
	const samples = 300
	for i := 0; i < samples; i++ {
		p, err := reg.GenerateContext("precalc.polar.coordinates", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		m := ptRe.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("sample %d: could not parse point from %q", i, p.Question)
		}
		x, err1 := strconv.ParseFloat(strings.ReplaceAll(m[1], " ", ""), 64)
		y, err2 := strconv.ParseFloat(strings.ReplaceAll(m[2], " ", ""), 64)
		if err1 != nil || err2 != nil {
			t.Fatalf("sample %d: parse coordinates failed", i)
		}
		if strings.Contains(p.Question, `\theta`) && strings.Contains(p.Question, "degrees") {
			angleSeen++
			if !strings.Contains(p.Question, `0^{\circ} \le \theta < 360^{\circ}`) {
				t.Fatalf("sample %d: angle prompt omits 0^circ <= theta < 360^circ range\nQ: %s\nA: %s\nE: %s",
					i, p.Question, p.Answer, p.Explanation)
			}
			deg := math.Atan2(y, x) * 180 / math.Pi
			if deg < 0 {
				deg += 360
			}
			wantDeg := strconv.Itoa(int(math.Round(deg)))
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, wantDeg)
			if res := (&polarCoordsGen{}).Grade(p.Answer, wantDeg); !res.Correct {
				t.Fatalf("sample %d: custom grader rejected %q for %q", i, wantDeg, p.Answer)
			}
		} else {
			r := math.Hypot(x, y)
			wantR := fmt.Sprintf("%.2f", r)
			if math.Abs(r-math.Round(r)) < 1e-6 {
				wantR = strconv.Itoa(int(math.Round(r)))
			}
			if res := (&polarCoordsGen{}).Grade(p.Answer, wantR); !res.Correct {
				t.Fatalf("sample %d: custom grader rejected r=%q for %q", i, wantR, p.Answer)
			}
		}
	}
	if angleSeen == 0 {
		t.Fatal("expected polar angle prompts")
	}
}

func TestAudit006W2CoreConicRotated(t *testing.T) {
	reg, router := auditW2Registry(t)
	kp1Re := regexp.MustCompile(`For the conic (-?\d+)x\^2 \+ \((-?\d+)\)xy \+ (-?\d+)y\^2 = 1`)
	kp2Re := regexp.MustCompile(`the discriminant is (-?\d+)\. What type is it\?`)
	kp3Re := regexp.MustCompile(`tan\(2 theta\) = ([^.]+)\. What is 2 theta in degrees`)

	tanVal := map[string]float64{
		"0":          0,
		"1":          1,
		"-1":         -1,
		"sqrt(3)":    math.Sqrt(3),
		"-sqrt(3)":   -math.Sqrt(3),
		"sqrt(3)/3":  math.Sqrt(3) / 3,
		"-sqrt(3)/3": -math.Sqrt(3) / 3,
	}

	kp3Seen := 0
	const samples = 300
	for i := 0; i < samples; i++ {
		kp := (i % 3) + 1
		p, err := reg.GenerateContext("precalc.conic.rotated", generator.GeneratorContext{
			Difficulty: float64(i%3) * 0.5,
			Seed:       int64(1000 + i),
			KPOrdinal:  kp,
		})
		if err != nil {
			t.Fatalf("sample %d generate: %v", i, err)
		}
		switch kp {
		case 1:
			m := kp1Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("sample %d KP1: parse failed %q", i, p.Question)
			}
			a, err1 := strconv.Atoi(m[1])
			b, err2 := strconv.Atoi(m[2])
			c, err3 := strconv.Atoi(m[3])
			if err1 != nil || err2 != nil || err3 != nil {
				t.Fatalf("sample %d KP1: parse ints failed", i)
			}
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(b*b-4*a*c))
		case 2:
			m := kp2Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("sample %d KP2: parse failed %q", i, p.Question)
			}
			disc, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("sample %d KP2: parse disc failed", i)
			}
			want := "1"
			if disc == 0 {
				want = "2"
			} else if disc > 0 {
				want = "3"
			}
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, want)
		case 3:
			kp3Seen++
			m := kp3Re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("sample %d KP3: parse failed %q", i, p.Question)
			}
			tv, ok := tanVal[strings.TrimSpace(m[1])]
			if !ok {
				t.Fatalf("sample %d KP3: unknown tan value %q", i, m[1])
			}
			if tv == 0 {
				t.Fatalf("sample %d KP3: ambiguous boundary tan(2 theta)=0 generated\nQ: %s\nA: %s\nE: %s",
					i, p.Question, p.Answer, p.Explanation)
			}
			var roots []int
			for deg := 0; deg <= 180; deg++ {
				if deg == 90 {
					continue
				}
				if math.Abs(math.Tan(float64(deg)*math.Pi/180)-tv) < 1e-9 {
					roots = append(roots, deg)
				}
			}
			if len(roots) != 1 || roots[0] <= 0 || roots[0] >= 180 {
				t.Fatalf("sample %d KP3: expected unique angle in (0, 180) for tan=%s, got %v", i, m[1], roots)
			}
			auditW2Grade(t, router, grader.GradingNumeric, p.Answer, strconv.Itoa(roots[0]))
		}
	}
	if kp3Seen == 0 {
		t.Fatal("expected KP3 draws for precalc.conic.rotated")
	}
}
