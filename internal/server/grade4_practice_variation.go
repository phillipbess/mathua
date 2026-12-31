package server

import (
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

func g4ProblemDecisionTag(p generator.Problem) string {
	for _, key := range []string{"kind", "mode", "label", "direction", "op"} {
		if v := strings.TrimSpace(p.Facts[key]); v != "" {
			return key + ":" + strings.ToLower(v)
		}
	}
	return ""
}

func g4NormPracticeAnswer(p generator.Problem) string {
	return strings.ToLower(strings.TrimSpace(p.Answer))
}

// g4DiversifyPracticeBatch selects up to count problems from candidates while
// keeping the lead priority item first and avoiding back-to-back identical
// answers or decision tags whenever the candidate pool offers variety.
// Depleted or single-answer pools always fall back to the remaining items so
// batch length never shrinks.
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
		prev := out[len(out)-1]
		prevAns := g4NormPracticeAnswer(prev)
		prevTag := g4ProblemDecisionTag(prev)
		bestIdx := -1
		bestTier := 99
		for i, cand := range candidates {
			if used[i] {
				continue
			}
			ansDiff := prevAns != "" && g4NormPracticeAnswer(cand) != prevAns
			candTag := g4ProblemDecisionTag(cand)
			tagDiff := prevTag != "" && candTag != "" && candTag != prevTag
			tier := 3
			switch {
			case ansDiff && tagDiff:
				tier = 0
			case ansDiff:
				tier = 1
			case tagDiff:
				tier = 2
			}
			if tier < bestTier {
				bestTier = tier
				bestIdx = i
				if tier == 0 {
					break
				}
			}
		}
		if bestIdx < 0 {
			break
		}
		used[bestIdx] = true
		out = append(out, candidates[bestIdx])
	}
	return out
}
