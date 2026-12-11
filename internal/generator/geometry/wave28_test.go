package geometry

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func wave28IDs() []string {
	return []string{
		"geo.coord.vector", "geo.coord.dot", "geo.coord.parametric_line",
		"geo.coord.normal_line", "geo.coord.equation_circle",
		"geo.coord.rotated_conic", "geo.coord.polar_curve",
		"geo.coord.area_polygon", "geo.coord.line_intersection",
		"geo.coord.three_d",
		"geo.circle.thales", "geo.circle.arc_sector", "geo.circle.segment_area",
		"geo.circle.common_tangents", "geo.circle.orthogonal",
		"geo.circle.inversion", "geo.circle.nine_point", "geo.circle.euler_line",
		"geo.solid.tetrahedron", "geo.solid.octahedron", "geo.solid.platonic",
		"geo.solid.oblique_prism", "geo.solid.composite_volume",
		"geo.solid.cavalieri", "geo.solid.rotation_volume",
		"geo.solid.truncated_cone",
		"geo.polygon.apothem", "geo.polygon.star",
		"geo.polygon.constructible", "geo.polygon.quadrilateral_area",
		"geo.transform.homothety", "geo.transform.glide",
		"geo.transform.group",
	}
}

func wave28Registry(t *testing.T) *generator.Registry {
	t.Helper()
	reg := generator.NewRegistry()
	Register(reg)
	return reg
}

func wave28Fact(t *testing.T, p generator.Problem, key string) int {
	t.Helper()
	v, err := strconv.Atoi(p.Facts[key])
	if err != nil {
		t.Fatalf("%s: fact %q = %q is not an integer\nfacts: %v", p.Question, key, p.Facts[key], p.Facts)
	}
	return v
}

func TestWave28AnswersAreIntegers(t *testing.T) {
	reg := wave28Registry(t)
	for _, id := range wave28IDs() {
		gen, err := reg.Get(id)
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		for kp := 1; kp <= 3; kp++ {
			for i := 0; i < 8; i++ {
				p := gen.Generate(generator.GeneratorContext{KPOrdinal: kp})
				if _, err := strconv.Atoi(p.Answer); err != nil {
					t.Fatalf("%s kp%d: answer %q is not an integer", id, kp, p.Answer)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: facts answer %q does not match %q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Explanation == "" {
					t.Fatalf("%s kp%d: empty explanation", id, kp)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s kp%d: ordinal %d", id, kp, p.KPOrdinal)
				}
			}
		}
	}
}

func TestWave28QuestionVariety(t *testing.T) {
	reg := wave28Registry(t)
	for _, id := range wave28IDs() {
		gen, err := reg.Get(id)
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for i := 0; i < 12; i++ {
				seen[gen.Generate(generator.GeneratorContext{KPOrdinal: kp}).Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 12 draws", id, kp, len(seen))
			}
		}
	}
}

type wave28Case struct {
	id   string
	want func(t *testing.T, p generator.Problem, kp int) int
}

func TestWave28AnswersRecompute(t *testing.T) {
	reg := wave28Registry(t)
	cases := []wave28Case{
		{"geo.coord.vector", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "sq")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "b")
		}},
		{"geo.coord.dot", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "dot")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "b")
		}},
		{"geo.coord.parametric_line", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "x")
			}
			if kp == 2 {
				return wave28Fact(t, p, "dx")
			}
			return wave28Fact(t, p, "t")
		}},
		{"geo.coord.normal_line", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "sq")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "c")
		}},
		{"geo.coord.equation_circle", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "r2")
			}
			if kp == 2 {
				return wave28Fact(t, p, "r")
			}
			return wave28Fact(t, p, "h") + wave28Fact(t, p, "k")
		}},
		{"geo.coord.rotated_conic", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "trace")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "c")
		}},
		{"geo.coord.polar_curve", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "r")
			}
			if kp == 2 {
				return wave28Fact(t, p, "twoa")
			}
			return 2
		}},
		{"geo.coord.area_polygon", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "twice")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "b")
		}},
		{"geo.coord.line_intersection", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "det")
			}
			if kp == 2 {
				return wave28Fact(t, p, "slope")
			}
			return 1
		}},
		{"geo.coord.three_d", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "sq")
			}
			if kp == 2 {
				return wave28Fact(t, p, "dx")
			}
			return wave28Fact(t, p, "dy")
		}},
		{"geo.circle.thales", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "r")
			}
			if kp == 2 {
				return wave28Fact(t, p, "d")
			}
			return 2
		}},
		{"geo.circle.arc_sector", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "arc")
			}
			if kp == 2 {
				return wave28Fact(t, p, "sector")
			}
			return wave28Fact(t, p, "r")
		}},
		{"geo.circle.segment_area", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "sector")
			}
			if kp == 2 {
				return wave28Fact(t, p, "r")
			}
			return wave28Fact(t, p, "theta")
		}},
		{"geo.circle.common_tangents", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "sum")
			}
			if kp == 2 {
				return wave28Fact(t, p, "tangents")
			}
			return wave28Fact(t, p, "d")
		}},
		{"geo.circle.orthogonal", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "d2")
			}
			if kp == 2 {
				return wave28Fact(t, p, "sum")
			}
			return wave28Fact(t, p, "r1")
		}},
		{"geo.circle.inversion", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "image")
			}
			if kp == 2 {
				return wave28Fact(t, p, "r2")
			}
			return wave28Fact(t, p, "R")
		}},
		{"geo.circle.nine_point", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "r9")
			}
			if kp == 2 {
				return wave28Fact(t, p, "R")
			}
			return 2
		}},
		{"geo.circle.euler_line", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "ratio")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "b")
		}},
		{"geo.solid.tetrahedron", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "faces")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "edges")
		}},
		{"geo.solid.octahedron", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "e")
			}
			if kp == 2 {
				return wave28Fact(t, p, "v")
			}
			return wave28Fact(t, p, "f")
		}},
		{"geo.solid.platonic", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "f")
			}
			if kp == 2 {
				return 5
			}
			return 1
		}},
		{"geo.solid.oblique_prism", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "volume")
			}
			if kp == 2 {
				return wave28Fact(t, p, "base")
			}
			return wave28Fact(t, p, "height")
		}},
		{"geo.solid.composite_volume", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "total")
			}
			if kp == 2 {
				return wave28Fact(t, p, "v1")
			}
			return wave28Fact(t, p, "v2") + wave28Fact(t, p, "v3")
		}},
		{"geo.solid.cavalieri", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "count")
			}
			if kp == 2 {
				return 0
			}
			return 1
		}},
		{"geo.solid.rotation_volume", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "r2h")
			}
			if kp == 2 {
				return wave28Fact(t, p, "r2")
			}
			return wave28Fact(t, p, "h")
		}},
		{"geo.solid.truncated_cone", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "factor")
			}
			if kp == 2 {
				return wave28Fact(t, p, "volume")
			}
			return wave28Fact(t, p, "h")
		}},
		{"geo.polygon.apothem", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "a")
			}
			if kp == 2 {
				return wave28Fact(t, p, "n")
			}
			return wave28Fact(t, p, "area")
		}},
		{"geo.polygon.star", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "k")
			}
			if kp == 2 {
				return wave28Fact(t, p, "n")
			}
			return wave28Fact(t, p, "g")
		}},
		{"geo.polygon.constructible", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return 5
			}
			if kp == 2 {
				return wave28Fact(t, p, "n")
			}
			return wave28Fact(t, p, "primes")
		}},
		{"geo.polygon.quadrilateral_area", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "area")
			}
			if kp == 2 {
				return wave28Fact(t, p, "a")
			}
			return wave28Fact(t, p, "b")
		}},
		{"geo.transform.homothety", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "image")
			}
			if kp == 2 {
				return wave28Fact(t, p, "k")
			}
			return wave28Fact(t, p, "d")
		}},
		{"geo.transform.glide", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave28Fact(t, p, "d")
			}
			if kp == 2 {
				return wave28Fact(t, p, "n")
			}
			return 2
		}},
		{"geo.transform.group", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave28Fact(t, p, "n")
			if kp == 1 {
				return n
			}
			if kp == 2 {
				return 2 * n
			}
			return 2
		}},
	}

	if len(cases) != len(wave28IDs()) {
		t.Fatalf("case table has %d entries, want %d", len(cases), len(wave28IDs()))
	}
	for _, tc := range cases {
		gen, err := reg.Get(tc.id)
		if err != nil {
			t.Fatalf("%s: %v", tc.id, err)
		}
		for kp := 1; kp <= 3; kp++ {
			for i := 0; i < 6; i++ {
				p := gen.Generate(generator.GeneratorContext{KPOrdinal: kp})
				want := tc.want(t, p, kp)
				got, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("%s kp%d: answer %q", tc.id, kp, p.Answer)
				}
				if got != want {
					t.Fatalf("%s kp%d: answer %d, want %d\nquestion: %s\nfacts: %v", tc.id, kp, got, want, p.Question, p.Facts)
				}
			}
		}
	}
}

func TestInversionSquaredRadiusMatchesR(t *testing.T) {
	reg := wave28SolutionsRegistry(t)

	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 20; i++ {
			p, err := reg.GenerateContext("geo.circle.inversion", generator.GeneratorContext{
				Difficulty: 0.5,
				KPOrdinal:  kp,
				Seed:       int64(kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			r := wave28Fact(t, p, "R")
			d := wave28Fact(t, p, "d")
			r2 := wave28Fact(t, p, "r2")
			img := wave28Fact(t, p, "image")

			wantR2 := r * r
			if r2 != wantR2 {
				t.Fatalf("kp%d draw %d: fact r2 = %d, want R*R = %d (R=%d, d=%d)", kp, i, r2, wantR2, r, d)
			}
			if wantR2%d != 0 || img != wantR2/d {
				t.Fatalf("kp%d draw %d: fact image = %d, want %d/%d = %d", kp, i, img, wantR2, d, wantR2/d)
			}

			var wantAns int
			switch kp {
			case 1:
				wantAns = wantR2 / d
			case 2:
				wantAns = wantR2
			default:
				wantAns = r
			}
			if p.Answer != strconv.Itoa(wantAns) {
				t.Fatalf("kp%d draw %d: answer = %q, want %d", kp, i, p.Answer, wantAns)
			}
			wantStep1 := "which is " + strconv.Itoa(wantR2) + "."
			wantStep2 := "divided by " + strconv.Itoa(d) + ", which is " + strconv.Itoa(wantR2/d) + "."
			if !strings.Contains(p.Explanation, wantStep1) || !strings.Contains(p.Explanation, wantStep2) {
				t.Fatalf("kp%d draw %d: rendered explanation missing consistent r2=%d / image=%d:\n%s",
					kp, i, wantR2, wantR2/d, p.Explanation)
			}
		}
	}
}

func wave28SolutionsRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := wave28Registry(t)
	reg.SetSolutions(loader)
	return reg
}

func TestWave28EulerLinePromptAndRenderedSolution(t *testing.T) {
	reg := wave28SolutionsRegistry(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("geo.circle.euler_line", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(7100 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
				t.Fatalf("kp%d draw %d: unresolved placeholder in explanation:\n%s", kp, i, p.Explanation)
			}
			var want int
			switch kp {
			case 1:
				var r int
				if n, _ := fmt.Sscanf(p.Question, "A triangle has circumradius %d.", &r); n != 1 || r < 1 {
					t.Fatalf("kp1 draw %d: unexpected prompt %q", i, p.Question)
				}
				if strings.Contains(p.Question, fmt.Sprintf("in the ratio %d to 1", r)) {
					t.Fatalf("kp1 draw %d: prompt prints circumradius %d as the Euler line ratio: %q", i, r, p.Question)
				}
				if !strings.Contains(p.Explanation, fmt.Sprintf("circumradius %d", r)) {
					t.Fatalf("kp1 draw %d: explanation missing circumradius %d:\n%s", i, r, p.Explanation)
				}
				want = 2
			case 2:
				if n, _ := fmt.Sscanf(p.Question, "An Euler line triangle has first segment length %d.", &want); n != 1 {
					t.Fatalf("kp2 draw %d: unexpected prompt %q", i, p.Question)
				}
			default:
				if n, _ := fmt.Sscanf(p.Question, "An Euler line triangle has second segment length %d.", &want); n != 1 {
					t.Fatalf("kp3 draw %d: unexpected prompt %q", i, p.Question)
				}
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("kp%d draw %d: answer = %q, want %d (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
			if !strings.Contains(p.Explanation, "ratio 2 to 1") {
				t.Fatalf("kp%d draw %d: explanation must state ratio 2 to 1:\n%s", kp, i, p.Explanation)
			}
			wantClose := fmt.Sprintf("answer is %d.", want)
			if !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("kp%d draw %d: explanation must end with %q:\n%s", kp, i, wantClose, p.Explanation)
			}
		}
	}
}

func TestWave28TetrahedronRenderedSolution(t *testing.T) {
	reg := wave28SolutionsRegistry(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("geo.solid.tetrahedron", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(7500 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
				t.Fatalf("kp%d draw %d: unresolved placeholder in explanation:\n%s", kp, i, p.Explanation)
			}
			var edge int
			if n, _ := fmt.Sscanf(p.Question, "A regular tetrahedron has edge %d.", &edge); n != 1 || edge < 1 {
				t.Fatalf("kp%d draw %d: unexpected prompt %q", kp, i, p.Question)
			}
			want := 4
			if kp == 2 {
				want = edge
			} else if kp == 3 {
				want = 6
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("kp%d draw %d: answer = %q, want %d (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
			if edge != 4 && strings.Contains(p.Explanation, fmt.Sprintf("%d vertices", edge)) {
				t.Fatalf("kp%d draw %d: explanation treats edge length %d as vertex count:\n%s", kp, i, edge, p.Explanation)
			}
			for _, snippet := range []string{
				fmt.Sprintf("edge length %d", edge),
				"4 vertices",
				"4 faces",
				"6 edges",
			} {
				if !strings.Contains(p.Explanation, snippet) {
					t.Fatalf("kp%d draw %d: explanation missing %q:\n%s", kp, i, snippet, p.Explanation)
				}
			}
			wantClose := fmt.Sprintf("The answer is %d.", want)
			if !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("kp%d draw %d: explanation must end with %q:\n%s", kp, i, wantClose, p.Explanation)
			}
		}
	}
}

func TestWave28DotProductRenderedSolution(t *testing.T) {
	reg := wave28SolutionsRegistry(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("geo.coord.dot", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(7900 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
				t.Fatalf("kp%d draw %d: unresolved placeholder in explanation:\n%s", kp, i, p.Explanation)
			}
			var a, b int
			if n, _ := fmt.Sscanf(p.Question, "Two vectors are (%d,0) and (%d,0).", &a, &b); n != 2 {
				t.Fatalf("kp%d draw %d: unexpected prompt %q", kp, i, p.Question)
			}
			dot := a*b + 0*0
			want := dot
			if kp == 2 {
				want = a
			} else if kp == 3 {
				want = b
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("kp%d draw %d: answer = %q, want %d (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
			wantFirst := fmt.Sprintf("first component product is %d times %d = %d", a, b, dot)
			wantSecond := "second component product is 0 times 0 = 0"
			if !strings.Contains(p.Explanation, wantFirst) || !strings.Contains(p.Explanation, wantSecond) {
				t.Fatalf("kp%d draw %d: explanation component products wrong (want %q and %q):\n%s", kp, i, wantFirst, wantSecond, p.Explanation)
			}
			wantClose := fmt.Sprintf("The answer is %d.", want)
			if !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("kp%d draw %d: explanation must end with %q:\n%s", kp, i, wantClose, p.Explanation)
			}
		}
	}
}

func TestWave28SegmentAreaRenderedSolution(t *testing.T) {
	reg := wave28SolutionsRegistry(t)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 40; i++ {
			p, err := reg.GenerateContext("geo.circle.segment_area", generator.GeneratorContext{
				KPOrdinal: kp,
				Seed:      int64(8300 + kp*100 + i),
			})
			if err != nil {
				t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
			}
			if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "]]") {
				t.Fatalf("kp%d draw %d: unresolved placeholder in explanation:\n%s", kp, i, p.Explanation)
			}
			if strings.Contains(p.Explanation, "over 360") || strings.Contains(p.Explanation, "degrees") {
				t.Fatalf("kp%d draw %d: explanation uses degrees/360 for radian angle:\n%s", kp, i, p.Explanation)
			}
			var want, wantR int
			switch kp {
			case 1:
				if n, _ := fmt.Sscanf(p.Question, "A segment sits inside a sector of area %d.", &want); n != 1 {
					t.Fatalf("kp1 draw %d: unexpected prompt %q", i, p.Question)
				}
			case 2:
				if n, _ := fmt.Sscanf(p.Question, "A segment sits inside a sector of radius %d.", &want); n != 1 {
					t.Fatalf("kp2 draw %d: unexpected prompt %q", i, p.Question)
				}
			default:
				if n, _ := fmt.Sscanf(p.Question, "A segment sits inside a sector of radius %d and angle %d radians.", &wantR, &want); n != 2 {
					t.Fatalf("kp3 draw %d: unexpected prompt %q", i, p.Question)
				}
			}
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("kp%d draw %d: answer = %q, want %d (Q: %s)", kp, i, p.Answer, want, p.Question)
			}
			var r, theta, formulaR, formulaTheta, sector int
			nSetup, _ := fmt.Sscanf(p.Explanation, "A segment sits inside a sector of radius %d and central angle %d radians.", &r, &theta)
			if nSetup != 2 || r < 2 || r%2 != 0 || theta < 1 || theta > 6 {
				t.Fatalf("kp%d draw %d: could not parse radius and radian angle from explanation:\n%s", kp, i, p.Explanation)
			}
			formulaLine := fmt.Sprintf("(1/2)(%d^2)(%d) = ", r, theta)
			idx := strings.Index(p.Explanation, formulaLine)
			if idx < 0 {
				t.Fatalf("kp%d draw %d: explanation missing radian sector formula %q:\n%s", kp, i, formulaLine, p.Explanation)
			}
			if n, _ := fmt.Sscanf(p.Explanation[idx:], "(1/2)(%d^2)(%d) = %d.", &formulaR, &formulaTheta, &sector); n != 3 {
				t.Fatalf("kp%d draw %d: could not parse sector area formula:\n%s", kp, i, p.Explanation)
			}
			if 2*sector != formulaTheta*formulaR*formulaR {
				t.Fatalf("kp%d draw %d: sector formula mismatch: 2*%d != %d*%d^2", kp, i, sector, formulaTheta, formulaR)
			}
			if (kp == 1 && sector != want) || (kp == 2 && r != want) || (kp == 3 && (theta != want || r != wantR)) {
				t.Fatalf("kp%d draw %d: explanation values (r=%d, theta=%d, sector=%d) disagree with prompt value %d", kp, i, r, theta, sector, want)
			}
			wantClose := fmt.Sprintf("answer is %d.", want)
			if !strings.HasSuffix(strings.TrimSpace(p.Explanation), wantClose) {
				t.Fatalf("kp%d draw %d: explanation must end with %q:\n%s", kp, i, wantClose, p.Explanation)
			}
		}
	}
}
