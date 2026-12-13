package server

import (
	"fmt"
	"strconv"
	"testing"
)

func TestGrade4EquivalentAdditionEvidence(t *testing.T) {
	for _, tc := range []struct {
		a, b  int
		ready bool
	}{
		{130, 124, true}, {124, 130, true}, {250, 132, true}, {130, 24, true},
		{120, 28, true}, {104, 125, false}, {180, 126, false}, {150, 120, false}, {20, 12, false}, {400, 124, false},
	} {
		t.Run(fmt.Sprintf("%d_plus_%d", tc.a, tc.b), func(t *testing.T) {
			s, mux, tok, id := fullGraphEligibleFixture(t)
			seedGroupsFact(t, s, id)
			seedTens(t, s, id, "120")
			seedTableProduct(t, s, id, 6, 2)
			q := fmt.Sprintf("\\(%d + %d = ?\\)", tc.a, tc.b)
			total := strconv.Itoa(tc.a + tc.b)
			seedQuizResponse(t, s, id, "arith.add.triple", q, total, total)
			_, p, _ := openLanternMode(t, mux, tok, "1")
			if (p.Step == "context") != tc.ready {
				t.Errorf("got %s, expected context %v", p.Step, tc.ready)
			}
			if !tc.ready {
				return
			}
			// A later miss must outweigh the earlier equivalent success.
			seedQuizResponse(t, s, id, "arith.add.triple", q, total, "0")
			_, p, _ = openLanternMode(t, mux, tok, "1")
			if p.Step == "context" {
				t.Error("ignored newer miss")
			}
		})
	}
}
