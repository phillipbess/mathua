package trigonometry

import (
	"math"
	"regexp"
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Report 456: a triangle whose sides meet at 180 degrees has zero height, and
// interior angles must stay strictly inside (0, 180) with area (1/2) r^2 sin(theta).
func TestSegmentAreaTriangleRespectsAngle(t *testing.T) {
	g := &trigBridgeGen{kind: "segment_area"}
	re := regexp.MustCompile(`two sides of length (\d+) meeting at (\d+) degrees`)
	for i := 0; i < 400; i++ {
		p := g.Generate(generator.GeneratorContext{KPOrdinal: 2})
		m := re.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("unexpected segment area question: %q", p.Question)
		}
		r, _ := strconv.Atoi(m[1])
		angle, _ := strconv.Atoi(m[2])
		if angle <= 0 || angle >= 180 {
			t.Fatalf("%q uses non-interior triangle angle %d", p.Question, angle)
		}
		want := int(math.Round(0.5 * float64(r*r) * math.Sin(float64(angle)*math.Pi/180)))
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("%q answered %s, want %d", p.Question, p.Answer, want)
		}
	}
}
