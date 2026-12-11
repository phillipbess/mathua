package complex

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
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

func TestConceptGen(t *testing.T)   { fuzzGen(t, &conceptGen{}) }
func TestAddSubGen(t *testing.T)    { fuzzGen(t, &addSubGen{}) }
func TestMultGen(t *testing.T)      { fuzzGen(t, &multGen{}) }
func TestConjugateGen(t *testing.T) { fuzzGen(t, &conjugateGen{}) }
func TestDivideGen(t *testing.T)    { fuzzGen(t, &divideGen{}) }
func TestPolarGen(t *testing.T)     { fuzzGen(t, &polarGen{}) }

func TestPolarGenExactAngles(t *testing.T) {
	gen := &polarGen{}
	validAngles := map[string]bool{
		"0": true, "90": true, "180": true, "270": true,
	}
	for i := 0; i < 100; i++ {
		p := gen.Generate(generator.GeneratorContext{Difficulty: float64(i%20) / 19.0})
		if p.Question == "" || p.Answer == "" || p.Explanation == "" {
			t.Fatalf("empty field: q=%q a=%q", p.Question, p.Answer)
		}
		if strings.Contains(p.Answer, "cos") {
			found := false
			for ang := range validAngles {
				if strings.Contains(p.Answer, ang+"°") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("polar answer %q uses non-exact angle", p.Answer)
			}
		}
	}
}
func TestDeMoivreGen(t *testing.T) { fuzzGen(t, &deMoivreGen{}) }

func TestDeMoivreExplanationRaisesModulusToN(t *testing.T) {
	gen := &deMoivreGen{}
	for _, diff := range []float64{0.0, 0.25, 0.5, 0.75, 1.0} {
		for i := 0; i < 10; i++ {
			p := gen.Generate(generator.GeneratorContext{Difficulty: diff})
			var r, deg, deg2, n int
			parsed, err := fmt.Sscanf(p.Question, `\([%d(\cos %d^{\circ} + i\sin %d^{\circ})]^{%d} =\) ?`, &r, &deg, &deg2, &n)
			if err != nil || parsed != 4 || deg != deg2 || r < 2 || n < 2 {
				t.Fatalf("diff=%.2f draw=%d: could not parse question %q (parsed=%d err=%v)", diff, i, p.Question, parsed, err)
			}
			wantR := 1
			for j := 0; j < n; j++ {
				wantR *= r
			}
			wantDeg := (deg * n) % 360
			var wantAns string
			switch wantDeg {
			case 0:
				wantAns = fmtComplex(wantR, 0)
			case 90:
				wantAns = fmtComplex(0, wantR)
			case 180:
				wantAns = fmtComplex(-wantR, 0)
			case 270:
				wantAns = fmtComplex(0, -wantR)
			default:
				wantAns = fmt.Sprintf("%d(cos %d° + i sin %d°)", wantR, wantDeg, wantDeg)
			}
			if p.Answer != wantAns {
				t.Fatalf("diff=%.2f draw=%d: answer = %q, want %q (question: %s)", diff, i, p.Answer, wantAns, p.Question)
			}
			wantExp := fmt.Sprintf(
				"[%d(cos %d° + i sin %d°)]^%d = %d^%d(cos %d×%d° + i sin %d×%d°) = %d(cos %d° + i sin %d°) = %s",
				r, deg, deg, n, r, n, deg, n, deg, n, wantR, wantDeg, wantDeg, wantAns,
			)
			if p.Explanation != wantExp {
				t.Fatalf("diff=%.2f draw=%d:\ngot:  %q\nwant: %q", diff, i, p.Explanation, wantExp)
			}
		}
	}
}
func TestRootsGen(t *testing.T)        { fuzzGen(t, &rootsGen{}) }
func TestExponentialGen(t *testing.T)  { fuzzGen(t, &exponentialGen{}) }
func TestInequalitiesGen(t *testing.T) { fuzzGen(t, &inequalitiesGen{}) }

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
