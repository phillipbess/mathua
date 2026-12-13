package quiz

import (
	"fmt"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/storage"
)

const LanternConcept = "arith.mult.double"

type LanternDimension string

const (
	Calculation LanternDimension = "calculation"
	Reasoning   LanternDimension = "reasoning"
	Application LanternDimension = "application"
)

// LanternForm identifies an authored problem by its actual factors. The
// displayed question is the stable link to the native attempt history.
type LanternForm struct {
	Dimension   LanternDimension
	Rows, Width int
}

// The small, reviewed bank is deliberately disjoint from worked and guided
// examples. Keep the same tens demand within a dimension.
var LanternForms = []LanternForm{
	{Calculation, 4, 23}, {Calculation, 3, 24}, {Calculation, 3, 26}, {Calculation, 4, 24},
	{Reasoning, 5, 26}, {Reasoning, 5, 24}, {Reasoning, 5, 28}, {Reasoning, 5, 23},
	{Application, 7, 22}, {Application, 8, 22}, {Application, 9, 22}, {Application, 8, 23},
}

func (f LanternForm) Prompt() string {
	switch f.Dimension {
	case Reasoning:
		return fmt.Sprintf("There are %d rows of %d lights. Which expression counts all the lights by splitting each row into tens and ones?", f.Rows, f.Width)
	case Application:
		return fmt.Sprintf("Each of %d trays holds %d muffins. How many muffins are there altogether?", f.Rows, f.Width)
	default:
		return fmt.Sprintf("%d × %d = ?", f.Rows, f.Width)
	}
}

func (f LanternForm) Unit() string {
	switch f.Dimension {
	case Reasoning:
		return "lights"
	case Application:
		return "muffins"
	}
	return ""
}

// Reusing the same quantities in reverse order or as a different story
// would give away a previously seen product.
func (f LanternForm) PreviouslySeen(questions map[string]bool) bool {
	return questions[f.Prompt()] ||
		questions[arithmetic.MultiplicationProblem(f.Rows, f.Width).Question] ||
		questions[arithmetic.MultiplicationProblem(f.Width, f.Rows).Question] ||
		questions[fmt.Sprintf("%d × %d = ?", f.Rows, f.Width)] ||
		questions[fmt.Sprintf("%d × %d = ?", f.Width, f.Rows)]
}

func (f LanternForm) Split() [2][2]int {
	return [2][2]int{{f.Rows, f.Width / 10 * 10}, {f.Rows, f.Width % 10}}
}

// The choice binds both quantities. Show each independently of the order
// chosen for the factors or the two partial products.
type LanternChoice struct {
	ID    string
	Terms [2][2]int
}

type LanternDraft struct {
	Answer string   `json:"answer,omitempty"`
	Choice string   `json:"choice,omitempty"`
	Counts []string `json:"counts,omitempty"`
}

type LanternCheck struct {
	Forms     []LanternForm
	ItemID    string
	Choices   []LanternChoice
	Draft     LanternDraft
	Guided    bool
	AfterMiss bool
	// Pending means the prior item was committed but its successor has
	// not yet been stored. Never grade the old answer against a new slot.
	Pending bool
}

// A property of native quiz attempts, never of completed practice, elapsed
// time, the number of taps or the score of an unrelated item.
type LanternEvidence map[LanternDimension]storage.AttemptEntry

func (e LanternEvidence) Observe(a storage.AttemptEntry) {
	if a.ConceptID != LanternConcept || a.Source != "quiz" {
		return
	}
	for _, f := range LanternForms {
		if a.Question != f.Prompt() {
			continue
		}
		prev, found := e[f.Dimension]
		if !found || a.Timestamp.After(prev.Timestamp) || (a.Timestamp.Equal(prev.Timestamp) && a.ID > prev.ID) {
			e[f.Dimension] = a
		}
		return
	}
}

func EvidenceForLantern(attempts []storage.AttemptEntry) LanternEvidence {
	e := LanternEvidence{}
	for _, a := range attempts {
		e.Observe(a)
	}
	return e
}

func (e LanternEvidence) Complete() bool {
	return e[Calculation].Correct && e[Reasoning].Correct && e[Application].Correct
}

func (f LanternForm) PartialCounts() [2]string {
	parts := f.Split()
	return [2]string{strconv.Itoa(parts[0][0] * parts[0][1]), strconv.Itoa(parts[1][0] * parts[1][1])}
}
