package geometry

import (
	"math"
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

var (
	reArcSectorKP1 = regexp.MustCompile(`^A sector has angle (\d+) radians and radius (\d+)\. What is its arc length\?$`)
	reArcSectorKP2 = regexp.MustCompile(`^A sector has angle (\d+) radians and radius (\d+)\. What is its area\?$`)
	reArcSectorKP3 = regexp.MustCompile(`^A sector has angle (\d+) radians\. What is the radius if the arc length is (\d+)\?$`)
	reSegmentKP1   = regexp.MustCompile(`^A segment sits inside a sector of area (\d+)\. What is the sector area\?$`)
	reSegmentKP2   = regexp.MustCompile(`^A segment sits inside a sector of radius (\d+)\. What is the radius\?$`)
	reSegmentKP3   = regexp.MustCompile(`^A segment sits inside a sector of (?:radius (\d+) and )?angle (\d+) radians\. What is the angle\?$`)
)

func sectorAngleRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func sectorAngleMustInt(t *testing.T, raw, label string) int {
	t.Helper()
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("%s: %q is not an integer: %v", label, raw, err)
	}
	return v
}

func assertValidSectorAngle(t *testing.T, concept string, kp, theta int, question string) {
	t.Helper()
	if theta < 1 || float64(theta) >= 2*math.Pi || theta > 6 {
		t.Fatalf("%s kp%d: central angle %d radians is outside (0, 2*pi): %q", concept, kp, theta, question)
	}
}

func assertSectorExactFacts(t *testing.T, concept string, kp, theta, r, sector int, question string) {
	t.Helper()
	if r <= 0 {
		t.Fatalf("%s kp%d: non-positive radius %d: %q", concept, kp, r, question)
	}
	if (theta*r*r)%2 != 0 || 2*sector != theta*r*r {
		t.Fatalf("%s kp%d: sector area %d is not exact half of theta*r^2 (%d*%d^2): %q", concept, kp, sector, theta, r, question)
	}
}

func assertNumericGradeAndSolution(t *testing.T, router *grader.Router, concept string, kp int, p generator.Problem, want int) {
	t.Helper()
	wantStr := strconv.Itoa(want)
	if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
		t.Fatalf("%s kp%d: grader rejected expected answer %q against keyed %q (%q)", concept, kp, wantStr, p.Answer, p.Question)
	}
	wrongStr := strconv.Itoa(want + 1)
	if res := router.Grade(grader.GradingNumeric, p.Answer, wrongStr); res.Correct {
		t.Fatalf("%s kp%d: grader accepted wrong answer %q against keyed %q (%q)", concept, kp, wrongStr, p.Answer, p.Question)
	}
	if p.Explanation == "" {
		t.Fatalf("%s kp%d: empty assembled explanation (%q)", concept, kp, p.Question)
	}
	if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
		t.Fatalf("%s kp%d: unresolved placeholders %v in explanation:\n%s", concept, kp, left, p.Explanation)
	}
}

func checkArcSectorProblem(t *testing.T, router *grader.Router, kp int, p generator.Problem) int {
	t.Helper()
	const id = "geo.circle.arc_sector"
	thetaFact := sectorAngleMustInt(t, p.Facts["theta"], id+" fact theta")
	rFact := sectorAngleMustInt(t, p.Facts["r"], id+" fact r")
	arcFact := sectorAngleMustInt(t, p.Facts["arc"], id+" fact arc")
	sectorFact := sectorAngleMustInt(t, p.Facts["sector"], id+" fact sector")

	var theta, r, want int
	switch kp {
	case 1:
		m := reArcSectorKP1.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp1: unexpected prompt %q", id, p.Question)
		}
		theta = sectorAngleMustInt(t, m[1], "prompt theta")
		r = sectorAngleMustInt(t, m[2], "prompt r")
		want = theta * r
	case 2:
		m := reArcSectorKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp2: unexpected prompt %q", id, p.Question)
		}
		theta = sectorAngleMustInt(t, m[1], "prompt theta")
		r = sectorAngleMustInt(t, m[2], "prompt r")
		if (theta*r*r)%2 != 0 {
			t.Fatalf("%s kp2: theta*r^2 (%d*%d^2) is odd, sector area is not an integer: %q", id, theta, r, p.Question)
		}
		want = theta * r * r / 2
	default:
		m := reArcSectorKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp3: unexpected prompt %q", id, p.Question)
		}
		theta = sectorAngleMustInt(t, m[1], "prompt theta")
		arc := sectorAngleMustInt(t, m[2], "prompt arc")
		if theta <= 0 || arc%theta != 0 {
			t.Fatalf("%s kp3: arc %d not divisible by theta %d: %q", id, arc, theta, p.Question)
		}
		r = arc / theta
		want = r
	}

	assertValidSectorAngle(t, id, kp, theta, p.Question)
	assertSectorExactFacts(t, id, kp, theta, r, sectorFact, p.Question)
	if theta != thetaFact || r != rFact || arcFact != theta*r {
		t.Fatalf("%s kp%d: facts mismatch (theta=%d/%d r=%d/%d arc=%d/%d): %q",
			id, kp, theta, thetaFact, r, rFact, arcFact, theta*r, p.Question)
	}
	assertNumericGradeAndSolution(t, router, id, kp, p, want)
	return theta
}

func checkSegmentAreaProblem(t *testing.T, router *grader.Router, kp int, p generator.Problem) int {
	t.Helper()
	const id = "geo.circle.segment_area"
	thetaFact := sectorAngleMustInt(t, p.Facts["theta"], id+" fact theta")
	rFact := sectorAngleMustInt(t, p.Facts["r"], id+" fact r")
	sectorFact := sectorAngleMustInt(t, p.Facts["sector"], id+" fact sector")

	var want int
	switch kp {
	case 1:
		m := reSegmentKP1.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp1: unexpected prompt %q", id, p.Question)
		}
		area := sectorAngleMustInt(t, m[1], "prompt area")
		if area != sectorFact {
			t.Fatalf("%s kp1: prompt area %d differs from fact sector %d", id, area, sectorFact)
		}
		want = area
	case 2:
		m := reSegmentKP2.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp2: unexpected prompt %q", id, p.Question)
		}
		r := sectorAngleMustInt(t, m[1], "prompt r")
		if r != rFact {
			t.Fatalf("%s kp2: prompt r %d differs from fact r %d", id, r, rFact)
		}
		want = r
	default:
		m := reSegmentKP3.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("%s kp3: unexpected prompt %q", id, p.Question)
		}
		if m[1] != "" {
			r := sectorAngleMustInt(t, m[1], "prompt r")
			if r != rFact {
				t.Fatalf("%s kp3: prompt r %d differs from fact r %d", id, r, rFact)
			}
		}
		theta := sectorAngleMustInt(t, m[2], "prompt theta")
		if theta != thetaFact {
			t.Fatalf("%s kp3: prompt theta %d differs from fact theta %d", id, theta, thetaFact)
		}
		want = theta
	}

	assertValidSectorAngle(t, id, kp, thetaFact, p.Question)
	assertSectorExactFacts(t, id, kp, thetaFact, rFact, sectorFact, p.Question)
	assertNumericGradeAndSolution(t, router, id, kp, p, want)
	return thetaFact
}

func TestArcSectorAndSegmentAnglesStrictlyUnderTwoPi(t *testing.T) {
	reg := sectorAngleRegistry(t)
	router := grader.NewRouter()
	defer router.Close()

	concepts := []struct {
		id    string
		check func(t *testing.T, router *grader.Router, kp int, p generator.Problem) int
	}{
		{id: "geo.circle.arc_sector", check: checkArcSectorProblem},
		{id: "geo.circle.segment_area", check: checkSegmentAreaProblem},
	}

	for _, tc := range concepts {
		t.Run(tc.id, func(t *testing.T) {
			seenAngles := map[int]bool{}
			for kp := 1; kp <= 3; kp++ {
				for i := 0; i < 120; i++ {
					p, err := reg.GenerateContext(tc.id, generator.GeneratorContext{
						Difficulty: 0.5,
						KPOrdinal:  kp,
						Seed:       int64(1000 + kp*1000 + i),
					})
					if err != nil {
						t.Fatalf("%s kp%d: generate: %v", tc.id, kp, err)
					}
					theta := tc.check(t, router, kp, p)
					seenAngles[theta] = true
				}
			}
			for angle := 1; angle <= 6; angle++ {
				if !seenAngles[angle] {
					t.Fatalf("%s: expected integer radian angle %d to appear across draws, saw %v", tc.id, angle, seenAngles)
				}
			}
		})
	}
}
