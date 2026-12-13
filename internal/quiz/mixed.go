package quiz

import (
	"slices"

	"github.com/chuma-beep/mathua/internal/storage"
)

// The numeric item comes from the normal selected routine product.
// These quantities are reserved for the other parts of a mixed check
// and the fresh follow-up after a miss. All belong to the same native
// skill, including the simpler check on multiplying by a whole ten.
var MixedForms = []LanternForm{
	{Reasoning, 5, 27}, {Reasoning, 5, 29},
	{Application, 7, 23}, {Application, 7, 28},
	{Component, 8, 20}, {Component, 9, 20},
}

func (f LanternForm) mixedOnly() bool { return slices.Contains(MixedForms, f) }

func mixedCandidates(history []storage.AttemptEntry, seen []LanternExposure) map[LanternDimension]LanternForm {
	pool := make(map[LanternDimension]LanternForm)
	if !LatestGrouping(history).Correct {
		return pool
	}
	questions := map[string]bool{}
	facts := TableEvidence(history)
	tens := map[int]storage.AttemptEntry{}
	for _, r := range history {
		if r.ConceptID != LanternConcept {
			continue
		}
		questions[r.Question] = true
		if n, w, ok := LanternProduct(r.Question); ok && r.Source == "quiz" && w == 20 && NewerAttempt(r, tens[n]) {
			tens[n] = r
		}
	}
	for _, ex := range seen {
		questions[ex.Question] = true
	}
	for _, f := range MixedForms {
		if _, found := pool[f.Dimension]; found || f.PreviouslySeen(questions) {
			continue
		}
		if !LatestTableFact(facts, f.Rows, f.Width/10).Correct {
			continue
		}
		if f.Dimension != Component {
			if !tens[f.Rows].Correct || !LatestTableFact(facts, f.Rows, f.Width%10).Correct {
				continue
			}
			if !supportedCombine(history, f.Rows*20, f.Rows*(f.Width%10)).Correct {
				continue
			}
		}
		pool[f.Dimension] = f
	}
	return pool
}

// Only an earned product check after prior acquisition can become a
// mixed check. Do not insert extra work into the first demonstration.
func MixedSequence(h []storage.AttemptEntry, seen []LanternExposure, task *ProductTask, reverse bool) []LanternForm {
	if task == nil || !EvidenceForLantern(h).Complete() {
		return nil
	}
	for _, x := range seen {
		if x.Mixed && !x.Reported {
			return nil
		}
	}
	pool := mixedCandidates(h, seen)
	if len(pool) != 3 {
		return nil
	}
	c := LanternForm{Calculation, task.Rows, task.Width}
	t, r, a := pool[Component], pool[Reasoning], pool[Application]
	if reverse {
		return []LanternForm{a, t, c, r}
	}
	return []LanternForm{c, t, r, a}
}

// MixedGaps keeps the original questions in order, including those for
// which no suitable fresh question is available. A correction is practice.
func MixedGaps(history []storage.AttemptEntry, seen []LanternExposure) []string {
	e := EvidenceForLantern(history)
	var gaps []string
	for i, x := range seen {
		if !x.Mixed || x.Reported {
			continue
		}
		dim := LanternSkill(x.Question)
		if dim == "" {
			continue
		}
		a, found := e[dim]
		// Some native attempts are stored with second precision. A fresh
		// served item still follows the clue within that same second.
		later := func(y LanternExposure) bool {
			return !y.Reported && y.Clue == nil && y.Question == a.Question
		}
		if found && a.Correct && (x.Clue == nil || slices.ContainsFunc(seen[i+1:], later)) {
			continue
		}
		gaps = append(gaps, x.Question)
	}
	return gaps
}

// MixedFollowUp selects one eligible dimension. A calculation can depend
// on an explanation or story that still needs checking later in the list.
func MixedFollowUp(history []storage.AttemptEntry, seen []LanternExposure, waiting func(LanternDimension) bool) ([]LanternForm, bool) {
	gaps := MixedGaps(history, seen)
	var candidates map[LanternDimension]LanternForm
	for _, question := range gaps {
		dim := LanternSkill(question)
		if waiting != nil && waiting(dim) {
			continue
		}
		if dim == Calculation {
			r, w, ok := LanternProduct(question)
			if ok {
				if p := PickProduct(history, seen, ParallelProduct, r, w); p != nil {
					return []LanternForm{{Calculation, p.Rows, p.Width}}, true
				}
			}
			continue
		}
		if candidates == nil {
			candidates = mixedCandidates(history, seen)
		}
		if f, ok := candidates[dim]; ok {
			return []LanternForm{f}, true
		}
	}
	return nil, len(gaps) > 0
}
