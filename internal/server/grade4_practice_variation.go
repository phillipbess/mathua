package server

import (
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

// g4ProblemDecisionTag returns the structural task or decision tag of a
// problem without inspecting answer values or comparison symbols ("op"), so
// ordinary practice batches diversify task structure without making answers
// predictable from the previous question.
func g4ProblemDecisionTag(p generator.Problem) string {
	for _, key := range []string{"kind", "mode", "label", "direction"} {
		if v := strings.TrimSpace(p.Facts[key]); v != "" {
			return key + ":" + strings.ToLower(v)
		}
	}
	return ""
}

// g4DiversifyPracticeBatch selects up to count problems from candidates while
// keeping the lead priority item first and preferring a different structural
// decision tag when the pool offers variety. It never penalizes equal answers
// so same-answer neighbors remain naturally possible on binary and comparison
// topics. Depleted or single-tag pools fall back to remaining items in order
// so batch length never shrinks.
func g4DiversifyPracticeBatch(candidates []generator.Problem, count int) []generator.Problem {
	if count <= 0 || len(candidates) == 0 {
		return nil
	}
	limit := min(count, len(candidates))
	if limit == 1 {
		return candidates[:1]
	}
	used := make([]bool, len(candidates))
	out := make([]generator.Problem, 0, limit)
	out = append(out, candidates[0])
	used[0] = true

	for len(out) < limit {
		prevTag := g4ProblemDecisionTag(out[len(out)-1])
		bestIdx := -1
		fallbackIdx := -1
		for i, cand := range candidates {
			if used[i] {
				continue
			}
			if fallbackIdx < 0 {
				fallbackIdx = i
			}
			candTag := g4ProblemDecisionTag(cand)
			if prevTag != "" && candTag != "" && candTag != prevTag {
				bestIdx = i
				break
			}
		}
		pick := bestIdx
		if pick < 0 {
			pick = fallbackIdx
		}
		if pick < 0 {
			break
		}
		used[pick] = true
		out = append(out, candidates[pick])
	}
	return out
}
