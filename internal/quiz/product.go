package quiz

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Scratch is unscored working space scoped to one open item.
type LanternScratch struct {
	Text     string `json:"text"`
	Revision uint64 `json:"revision"`
}

type LanternExposure struct {
	Scratch       *LanternScratch `json:",omitempty"`
	Question      string
	ItemID        string
	Clue          *LanternDraft `json:",omitempty"`
	Correction    string        `json:",omitempty"`
	Product       *ProductTask  `json:",omitempty"`
	Mixed         bool          `json:",omitempty"`
	Reported      bool          `json:",omitempty"`
	ReviewSession string        `json:",omitempty"`
	ServedAt      int64         `json:",omitempty"`
	HelpedAt      int64         `json:",omitempty"`
	CorrectedAt   int64         `json:",omitempty"`
}

func ReadLanternExposures(repo storage.Repository, id string) ([]LanternExposure, error) {
	raw, _, found, err := repo.GetServerSession(storage.QuizExposures, id)
	if err != nil || !found {
		return nil, err
	}
	var seen []LanternExposure
	if err := json.Unmarshal([]byte(raw), &seen); err != nil {
		return nil, err
	}
	return seen, nil
}

func NewerAttempt(a, b storage.AttemptEntry) bool {
	return a.Timestamp.After(b.Timestamp) || (a.Timestamp.Equal(b.Timestamp) && a.ID > b.ID)
}

// Keep the tens, number of partial products and regrouping demands stable.
// A zero or unit ones digit has no distinct peer in the same decade.
func EquivalentWall(rows, from, to int) bool {
	return from != to && from/10 == to/10 && from%10 >= 2 && to%10 >= 2 &&
		(from%10*rows >= 10) == (to%10*rows >= 10) && from*rows/100 == to*rows/100
}

func TableEvidence(rows []storage.AttemptEntry) map[string]storage.AttemptEntry {
	facts := map[string]storage.AttemptEntry{}
	for _, row := range rows {
		if row.ConceptID != "arith.mult.tables" || row.Source != "quiz" {
			continue
		}
		if a, b, ok := LanternFactors(row.Question); ok {
			key := arithmetic.MultiplicationProblem(a, b).Question
			if NewerAttempt(row, facts[key]) {
				facts[key] = row
			}
		}
	}
	return facts
}

func LatestTableFact(facts map[string]storage.AttemptEntry, a, b int) storage.AttemptEntry {
	f := facts[arithmetic.MultiplicationProblem(a, b).Question]
	rev := facts[arithmetic.MultiplicationProblem(b, a).Question]
	if NewerAttempt(rev, f) {
		f = rev
	}
	return f
}

// Native three-digit addition generates two three-digit addends. For these
// walls an equivalent item combines a multiple of ten with tens and ones,
// without regrouping. Match the served operands, never just a concept label.
func ComparableLanternSum(q string, a, b int, equivalent bool) bool {
	q = mathStem(q)
	var x, y int
	if n, _ := fmt.Sscanf(q, "%d + %d = ?", &x, &y); n != 2 || q != fmt.Sprintf("%d + %d = ?", x, y) {
		return false
	}
	if x == a && y == b || y == a && x == b {
		return true
	}
	if !equivalent {
		return false
	}
	if y%10 == 0 {
		x, y = y, x
	}
	return x >= 110 && x < 1000 && x%10 == 0 && x%100 != 0 && y >= 11 && y < 1000 &&
		y%10 != 0 && y/10%10 != 0 && x%100+y%100 < 100 && x+y < 1000
}

// The scheduler chooses a concept. Within a ready product check we can use
// exact independent facts to constrain the existing multiplication generator.
type ProductDemand int

const (
	IndependentProduct ProductDemand = iota
	ParallelProduct
	HigherTens
)

// An exact miss stays open until that sum is independently corrected.
// A comparable three-digit sum with nonzero tens and ones is useful
// evidence when the native generator never serves that exact pair.
func supportedCombine(history []storage.AttemptEntry, a, b int) storage.AttemptEntry {
	var exact, analogue storage.AttemptEntry
	for _, r := range history {
		if r.Source != "quiz" || (!strings.HasPrefix(r.ConceptID, "arith.add.") && r.ConceptID != LanternConcept) {
			continue
		}
		if ComparableLanternSum(r.Question, a, b, false) {
			if NewerAttempt(r, exact) {
				exact = r
			}
			continue
		}
		if r.ConceptID == "arith.add.triple" && a >= 100 && b >= 10 && a%100+b < 100 && NewerAttempt(r, analogue) && ComparableLanternSum(r.Question, a, b, true) {
			analogue = r
		}
	}
	if exact.Question != "" && (!exact.Correct || !NewerAttempt(analogue, exact) || analogue.Correct) {
		return exact
	}
	return analogue
}

func sameRegrouping(rows, from, to int) bool {
	// Splitting the ones into tens and ones, adding with a carry across a
	// hundred and changing the length of the answer are separate demands.
	carry := func(width int) bool { return (rows*(width/10*10))%100+rows*(width%10) >= 100 }
	return (from/10*10*rows >= 100) == (to/10*10*rows >= 100) && (from%10*rows >= 10) == (to%10*rows >= 10) && carry(from) == carry(to) && (from*rows >= 100) == (to*rows >= 100)
}

func productFits(mode ProductDemand, anchorRows, anchorWidth, rows, width int) bool {
	if width%10 < 2 || width/10 < 2 || rows < 2 || rows > 9 || width > 99 {
		return false
	}
	switch mode {
	case IndependentProduct:
		return true
	case ParallelProduct:
		return rows == anchorRows && EquivalentWall(rows, anchorWidth, width) && sameRegrouping(rows, anchorWidth, width)
	case HigherTens:
		return rows == anchorRows && width/10 > anchorWidth/10 && sameRegrouping(rows, anchorWidth, width)
	}
	return false
}

func readyForProducts(e LanternEvidence) bool {
	return e[Reasoning].Correct && e[Application].Correct
}

func LatestGrouping(history []storage.AttemptEntry) storage.AttemptEntry {
	var groups storage.AttemptEntry
	for _, r := range history {
		if r.ConceptID == "arith.mult.concept" && r.Source == "quiz" && NewerAttempt(r, groups) {
			groups = r
		}
	}
	return groups
}

func PickProduct(history []storage.AttemptEntry, seen []LanternExposure, mode ProductDemand, anchorRows, anchorWidth int) *ProductTask {
	e := EvidenceForLantern(history)
	if !readyForProducts(e) {
		return nil
	}
	if mode == HigherTens && !e.Complete() {
		return nil
	}
	table := TableEvidence(history)
	groups := LatestGrouping(history)
	used := map[[2]int]bool{}
	tens := map[[2]int]storage.AttemptEntry{}
	for _, r := range history {
		if r.ConceptID != LanternConcept {
			continue
		}
		rows, width, ok := LanternProduct(r.Question)
		if !ok {
			continue
		}
		pair := [2]int{rows, width}
		used[pair] = true
		if r.Source == "quiz" && width%10 == 0 && NewerAttempt(r, tens[pair]) {
			tens[pair] = r
		}
	}
	if !groups.Correct {
		return nil
	}
	for _, x := range seen {
		if r, w, ok := LanternProduct(x.Question); ok {
			used[[2]int{r, w}] = true
		}
	}
	// Keep the finite assessment bank separate from the routine pool.
	for _, f := range LanternForms {
		used[[2]int{f.Rows, f.Width}] = true
	}
	for _, f := range MixedForms {
		used[[2]int{f.Rows, f.Width}] = true
	}
	// The demonstration and the existing guided, transfer and story walls
	// are reserved for instruction, even before those steps have opened.
	for _, pair := range [][2]int{{6, 23}, {6, 24}, {6, 26}, {7, 24}, {6, 22}, {3, 12}} {
		used[pair] = true
	}

	// Once multiplying by tens into hundreds is established, another
	// decade can use that evidence plus the exact corresponding digit
	// fact. Never generalise past a direct miss for that decade.
	if mode == HigherTens {
		var known storage.AttemptEntry
		for key, t := range tens {
			if key[0] == anchorRows && key[1]*anchorRows >= 100 && NewerAttempt(t, known) {
				known = t
			}
		}
		if known.Correct {
			for d := 2; d <= 9; d++ {
				key := [2]int{anchorRows, d * 10}
				if _, tested := tens[key]; !tested && anchorRows*d >= 10 && LatestTableFact(table, anchorRows, d).Correct {
					tens[key] = known
				}
			}
		}
	}
	var candidates []*ProductTask
	for pair, t := range tens {
		rows, decade := pair[0], pair[1]
		if !t.Correct {
			continue
		}
		digit := LatestTableFact(table, rows, decade/10)
		if !digit.Correct {
			continue
		}
		for u := 2; u <= 9; u++ {
			width := decade + u
			if mode == IndependentProduct {
				// Do not follow a miss with a different multiplier, an extra
				// regrouping step or an arbitrary increase in place value.
				if last := e[Calculation]; last.Question != "" {
					if ar, aw, ok := LanternProduct(last.Question); ok && (!last.Correct && (!EquivalentWall(rows, aw, width) || ar != rows) || !sameRegrouping(ar, aw, width)) {
						continue
					}
				}
			}
			if used[[2]int{rows, width}] || !productFits(mode, anchorRows, anchorWidth, rows, width) {
				continue
			}
			unit := LatestTableFact(table, rows, u)
			if !unit.Correct {
				continue
			}
			addition := supportedCombine(history, rows*decade, rows*u)
			if !addition.Correct {
				continue
			}
			proof := []int64{e[Reasoning].ID, e[Application].ID, groups.ID, t.ID, unit.ID, addition.ID}
			if digit.ID != unit.ID {
				proof = append(proof, digit.ID)
			}
			task := &ProductTask{Version: 1, Rows: rows, Width: width, Proof: proof}
			switch mode {
			case IndependentProduct:
				task.Reason = "A fresh calculation checks familiar parts after independent reasoning and a story problem."
			case ParallelProduct:
				// Matching the difficulty says nothing about help. Delayed reviews
				// and practice after a clue both use this selection rule.
				task.Reason = "A fresh calculation checks the same skill with different numbers."
			case HigherTens:
				task.Origin = e[Calculation].ID
				task.Proof = append(task.Proof, task.Origin)
				task.Reason = task.ReportReason()
			}
			candidates = append(candidates, task)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	// Prefer the nearest tens demand. Within it use the simpler sum first,
	// then a stable order so a new process cannot shuffle the choice.
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.Width/10 != b.Width/10 {
			return a.Width/10 < b.Width/10
		}
		simpleA, simpleB := a.Rows*(a.Width%10)%10 == 0, b.Rows*(b.Width%10)%10 == 0
		// When the tens increase, keep the other partial product as small
		// as possible. For the initial check, prefer an easier round sum.
		if mode == IndependentProduct && simpleA != simpleB {
			return simpleA
		}
		if a.Rows != b.Rows {
			return a.Rows < b.Rows
		}
		return a.Width < b.Width
	})
	return candidates[0]
}

const LanternBookmark = "study_lantern"

// Reuse the chosen concept's prerequisite. A self-contained authored
// generator without table facts keeps its own sequence.
func UsesProductEvidence(c *concepts.Concept) bool {
	return c.ID == LanternConcept && slices.Contains(c.Prerequisites, "arith.mult.tables")
}

// Instructional exposures disqualify previously seen operand pairs, including
// an open practice draft. They can never be used as proof of a skill.
func ProductExposures(repo storage.Repository, id string) ([]LanternExposure, error) {
	seen, err := ReadLanternExposures(repo, id)
	if err != nil {
		return nil, err
	}
	raw, _, found, err := repo.GetServerSession(LanternBookmark, id)
	if err != nil || !found {
		return seen, err
	}
	var page struct {
		Stretch  *ProductTask `json:"stretch_plan"`
		Previous []string     `json:"previous_walls"`
	}
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		return nil, err
	}
	for _, q := range page.Previous {
		seen = append(seen, LanternExposure{Question: q})
	}
	if p := page.Stretch; p != nil {
		seen = append(seen, LanternExposure{Question: arithmetic.MultiplicationProblem(p.Width, p.Rows).Question})
	}
	return seen, nil
}

// The scheduler and the quiz builder must agree when the supported pool
// has run out. Preserve earned XP and return the next native recommendation.
func RoutineProduct(repo storage.Repository, id string) (*ProductTask, error) {
	history, err := repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, err
	}
	if !readyForProducts(EvidenceForLantern(history)) {
		return nil, nil
	}
	seen, err := ProductExposures(repo, id)
	if err != nil {
		return nil, err
	}
	return PickProduct(history, seen, IndependentProduct, 0, 0), nil
}

// ReportReason uses the recorded decision even when a saved task contains
// older wording. Leave the saved task and learner responses untouched.
func (p ProductTask) ReportReason() string {
	switch {
	case p.AfterClue:
		return "The learner used a clue, so that answer counted as practice. The next check uses familiar facts with different numbers."
	case p.Origin != 0:
		return "The learner answered independently after demonstrating reasoning and application. The next wall changes the tens and uses familiar parts."
	default:
		return p.Reason
	}
}

// ReviewExplanation models the split on a fresh confirmation. The total
// comes from the existing generator, as it does for the grade.
func (p ProductTask) ReviewExplanation(total string) string {
	f := LanternForm{Dimension: Calculation, Rows: p.Rows, Width: p.Width}
	parts, counts := f.Split(), f.PartialCounts()
	return fmt.Sprintf("%d × %d = %d × %d\nTurn the array. The total stays the same.\nThink of %d rows of %d. Split each row.\n%d = %d + %d\n%d × %d = %s\n%d × %d = %s\n%s + %s = %s",
		p.Width, p.Rows, p.Rows, p.Width, p.Rows, p.Width, p.Width, parts[0][1], parts[1][1],
		p.Rows, parts[0][1], counts[0], p.Rows, parts[1][1], counts[1], counts[0], counts[1], total)
}

// The native scheduler already established that a review is due. Keep
// the arithmetic demand of the last demonstrated calculation and protect
// previously seen items, including the one that triggered a confirmation.
func ReviewProduct(repo storage.Repository, id string) (*ProductTask, error) {
	history, err := repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, err
	}
	e := EvidenceForLantern(history)
	if !e.Complete() {
		return nil, nil
	}
	r, w, ok := LanternProduct(e[Calculation].Question)
	if !ok {
		return nil, nil
	}
	seen, err := ProductExposures(repo, id)
	if err != nil {
		return nil, err
	}
	return PickProduct(history, seen, ParallelProduct, r, w), nil
}
