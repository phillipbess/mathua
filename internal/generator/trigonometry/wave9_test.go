package trigonometry

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestWave9TrigAnswers(t *testing.T) {
	for _, kind := range w9TestKinds {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 40; draw++ {
				p := (&w9TrigGen{kind: kind}).Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if p.KPOrdinal != kp {
					t.Fatalf("%s kp%d: ordinal %d", kind, kp, p.KPOrdinal)
				}
				if kind == "hyperbolic_addition" {
					want := w9TestHyperbolicAnswer(t, kp, p)
					if p.Answer != want {
						t.Fatalf("%s kp%d: answer %s, want %s\nquestion: %s\nfacts: %v", kind, kp, p.Answer, want, p.Question, p.Facts)
					}
					continue
				}
				want := w9TestAnswer(t, kind, kp, p)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d: answer %s, want %d\nquestion: %s\nfacts: %v", kind, kp, p.Answer, want, p.Question, p.Facts)
				}
			}
		}
	}
}

func w9TestRat(t *testing.T, p generator.Problem, key string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(p.Facts[key])
	if !ok {
		t.Fatalf("%s: fact %q = %q is not a rational\nfacts: %v", p.Question, key, p.Facts[key], p.Facts)
	}
	return r
}

func w9TestHyperbolicAnswer(t *testing.T, kp int, p generator.Problem) string {
	t.Helper()
	if kp == 3 {
		s1, c1 := w9TestRat(t, p, "s1"), w9TestRat(t, p, "c1")
		s2, c2 := w9TestRat(t, p, "s2"), w9TestRat(t, p, "c2")
		return new(big.Rat).Add(new(big.Rat).Mul(s1, c2), new(big.Rat).Mul(c1, s2)).RatString()
	}
	s, c := w9TestRat(t, p, "s"), w9TestRat(t, p, "c")
	if kp == 1 {
		return new(big.Rat).Mul(big.NewRat(2, 1), new(big.Rat).Mul(s, c)).RatString()
	}
	return new(big.Rat).Add(new(big.Rat).Mul(c, c), new(big.Rat).Mul(s, s)).RatString()
}

func TestWave9TrigDiversity(t *testing.T) {
	for _, kind := range w9TestKinds {
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for draw := 0; draw < 200; draw++ {
				p := (&w9TrigGen{kind: kind}).Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				seen[p.Answer] = true
			}
			if len(seen) < 5 {
				t.Errorf("%s kp%d: only %d distinct answers in 200 draws: %v", kind, kp, len(seen), seen)
			}
		}
	}
}

var w9TestKinds = []string{
	"factoring", "reciprocal", "mixed_angles", "extraneous", "absolute",
	"higher_derivatives", "taylor", "power_integrals", "damping", "envelope",
	"beats", "catenary", "gudermannian", "hyperbolic_addition",
	"hyperbolic_integral", "spherical_right", "spherical_polar",
	"spherical_polygon", "gradian", "signed", "conditional", "tangent_triple",
}

func w9TestInt(t *testing.T, p generator.Problem, key string) int {
	t.Helper()
	v, err := strconv.Atoi(p.Facts[key])
	if err != nil {
		t.Fatalf("%s: fact %q = %q is not an integer\nfacts: %v", p.Question, key, p.Facts[key], p.Facts)
	}
	return v
}

func w9TestDegrees(rad float64) int { return int(math.Round(rad * 180 / math.Pi)) }

func w9TestAnswer(t *testing.T, kind string, kp int, p generator.Problem) int {
	t.Helper()
	switch kind {
	case "factoring":
		n := w9TestInt(t, p, "N")
		switch kp {
		case 1:
			return 4 * n
		case 2:
			return 2 * n
		default:
			return 2 * n
		}
	case "reciprocal":
		if kp == 1 {
			return w9TestInt(t, p, "a")
		}
		return w9TestInt(t, p, "b")
	case "mixed_angles":
		m, n := w9TestInt(t, p, "m"), w9TestInt(t, p, "N")
		if kp == 3 {
			return m * n
		}
		return 2 * m * n
	case "extraneous":
		return 2 * w9TestInt(t, p, "N")
	case "absolute":
		n := w9TestInt(t, p, "N")
		if kp == 1 {
			return 4 * n
		}
		return 2 * n
	case "higher_derivatives":
		a := w9TestInt(t, p, "a")
		switch kp {
		case 1:
			return -a * a * a
		case 2:
			return a * a * a * a
		default:
			return 2 * a
		}
	case "taylor":
		if kp == 3 {
			a := w9TestInt(t, p, "a")
			return a * a * a
		}
		n := w9TestInt(t, p, "n")
		// The branch asks for either the factorial denominator or the exponent
		// of x, and the facts say which the answer belongs to.
		if p.Facts["want"] == "exponent" {
			if kp == 1 {
				return 2*n + 1
			}
			return 2 * n
		}
		if kp == 1 {
			return w9Fact(2*n + 1)
		}
		return w9Fact(2 * n)
	case "power_integrals":
		n := w9TestInt(t, p, "n")
		if kp == 2 {
			return w9DoubleFact(n)
		}
		if kp == 3 {
			// The question asks for the reduced numerator of (n-1)!!/n!!.
			num, den := w9DoubleFact(n-1), w9DoubleFact(n)
			return num / gcd(num, den)
		}
		return w9DoubleFact(n - 1)
	case "damping":
		switch kp {
		case 1:
			return w9TestInt(t, p, "m")
		case 2:
			return 1 << w9TestInt(t, p, "m")
		default:
			return -w9TestInt(t, p, "k") * w9TestInt(t, p, "t")
		}
	case "envelope":
		a, b := w9TestInt(t, p, "a"), w9TestInt(t, p, "b")
		switch kp {
		case 1:
			return a + b
		case 2:
			return a - b
		default:
			return 2 * b
		}
	case "beats":
		switch kp {
		case 1:
			return w9TestInt(t, p, "f2") - w9TestInt(t, p, "f1")
		case 2:
			return w9TestInt(t, p, "f") * w9TestInt(t, p, "m")
		default:
			return 10 * (w9TestInt(t, p, "f2") - w9TestInt(t, p, "f1"))
		}
	case "catenary":
		a := float64(w9TestInt(t, p, "a"))
		switch kp {
		case 1:
			return int(math.Round(a * math.Cosh(1)))
		case 2:
			return int(math.Round(a * math.Cosh(0.5)))
		default:
			return int(math.Round(2 * a * math.Sinh(1)))
		}
	case "gudermannian":
		x := float64(w9TestInt(t, p, "x"))
		switch kp {
		case 1:
			return int(math.Round(math.Sinh(x)))
		case 2:
			return w9TestDegrees(2*math.Atan(math.Exp(x)) - math.Pi/2)
		default:
			return w9TestInt(t, p, "x")
		}
	case "hyperbolic_integral":
		a := float64(w9TestInt(t, p, "a"))
		switch kp {
		case 1:
			return int(math.Round(math.Sinh(a)))
		case 2:
			return int(math.Round(math.Cosh(a) - 1))
		default:
			return w9TestInt(t, p, "a")
		}
	case "spherical_right":
		switch kp {
		case 1:
			return w9TestInt(t, p, "A") + w9TestInt(t, p, "B")
		case 2:
			a := float64(w9TestInt(t, p, "a")) * math.Pi / 180
			b := float64(w9TestInt(t, p, "b")) * math.Pi / 180
			return w9TestDegrees(math.Acos(math.Cos(a) * math.Cos(b)))
		default:
			a := float64(w9TestInt(t, p, "a")) * math.Pi / 180
			b := float64(w9TestInt(t, p, "B")) * math.Pi / 180
			return w9TestDegrees(math.Acos(math.Cos(a) * math.Sin(b)))
		}
	case "spherical_polar":
		switch kp {
		case 1:
			return 180 - w9TestInt(t, p, "a")
		case 2:
			return 180 - w9TestInt(t, p, "A")
		default:
			return 540 - (w9TestInt(t, p, "A") + w9TestInt(t, p, "B") + w9TestInt(t, p, "C"))
		}
	case "spherical_polygon":
		n := w9TestInt(t, p, "n")
		return n*w9TestInt(t, p, "A") - (n-2)*180
	case "gradian":
		k := w9TestInt(t, p, "k")
		switch kp {
		case 1:
			return 9 * k
		case 2:
			return 10 * k
		default:
			return 10 * (45 * k) / 9
		}
	case "signed":
		k := w9TestInt(t, p, "k")
		switch kp {
		case 1:
			return 360 - k
		case 2:
			return k
		default:
			return (360 - k%360) % 360
		}
	case "conditional":
		switch kp {
		case 1:
			return 90 - w9TestInt(t, p, "A")
		case 2:
			return 180 - w9TestInt(t, p, "A") - w9TestInt(t, p, "B")
		default:
			return 90 - w9TestInt(t, p, "B")
		}
	case "tangent_triple":
		n := w9TestInt(t, p, "n")
		switch kp {
		case 1:
			return 3*n*n - 1
		case 2:
			return n * (n*n - 3)
		default:
			return 3*n - n*n*n
		}
	}
	return 0
}

func TestFactoringKP3CountsDistinctSinAndCosRoots(t *testing.T) {
	gen := &w9TrigGen{kind: "factoring"}
	for draw := 0; draw < 40; draw++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: 3})
		var upper int
		nParsed, err := fmt.Sscanf(p.Question, "The equation (sin x - 1)(cos x - 1) = 0 is solved on [0, %d degrees).", &upper)
		if err != nil || nParsed != 1 || upper <= 0 || upper%360 != 0 {
			t.Fatalf("draw %d: could not parse interval upper bound from %q (err=%v)", draw, p.Question, err)
		}
		// Count roots directly across [0, upper) at 1-degree resolution; sin(x)=1
		// and cos(x)=1 only attain 1 at integer multiples of 90 degrees.
		want := 0
		for deg := 0; deg < upper; deg++ {
			rad := float64(deg) * math.Pi / 180.0
			if math.Abs((math.Sin(rad)-1)*(math.Cos(rad)-1)) < 1e-9 {
				want++
			}
		}
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("draw %d: [0, %d) answer = %q, want %d (question: %s)", draw, upper, p.Answer, want, p.Question)
		}
		if p.Facts["answer"] != p.Answer {
			t.Fatalf("draw %d: fact answer = %q, want %q", draw, p.Facts["answer"], p.Answer)
		}
		if strings.Contains(strings.ToLower(p.Explanation), "coincide") {
			t.Fatalf("draw %d: explanation falsely claims roots coincide: %q", draw, p.Explanation)
		}
	}
}
