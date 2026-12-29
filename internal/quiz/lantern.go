package quiz

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/storage"
)

const LanternConcept = "arith.mult.double"

// ProductTask records why these two operands were selected within a
// concept already chosen by Mathua. Proof references native attempt IDs.
type ProductTask struct {
	ID          string
	Version     int
	Rows, Width int
	Reason      string
	Proof       []int64
	Origin      int64
	AfterClue   bool
}

type LanternDimension string

const (
	Calculation LanternDimension = "calculation"
	Reasoning   LanternDimension = "reasoning"
	Application LanternDimension = "application"
	Component   LanternDimension = "component"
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
		if f.Unit() == "books" {
			return fmt.Sprintf("Each of %d shelves holds %d books. How many books are there altogether?", f.Rows, f.Width)
		}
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
		if f.mixedOnly() {
			return "books"
		}
		return "muffins"
	}
	return ""
}

// Reusing the same quantities in reverse order or as a different story
// would give away a previously seen product.
func (f LanternForm) PreviouslySeen(questions map[string]bool) bool {
	if questions[f.Prompt()] {
		return true
	}
	for q, seen := range questions {
		if r, w, ok := LanternProduct(q); seen && ok && r == f.Rows && w == f.Width {
			return true
		}
	}
	return false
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
	Scratch string   `json:"scratch,omitempty"`
	Answer  string   `json:"answer,omitempty"`
	Choice  string   `json:"choice,omitempty"`
	Counts  []string `json:"counts,omitempty"`
}

type LanternCheck struct {
	Forms     []LanternForm
	ItemID    string
	Choices   []LanternChoice
	Guided    bool
	AfterMiss bool
	LastMiss  string `json:",omitempty"`
	Mixed     bool   `json:",omitempty"`
}

// A property of native quiz attempts, never of completed practice, elapsed
// time, the number of taps or the score of an unrelated item.
type LanternEvidence map[LanternDimension]storage.AttemptEntry

// Constructors use parenthesized math. Mathua's registry normalizes
// those delimiters to dollars. Both formats occur in saved history.
func mathStem(q string) string {
	if len(q) >= 2 && q[0] == '$' && q[len(q)-1] == '$' {
		return q[1 : len(q)-1]
	}
	if strings.HasPrefix(q, "\\(") && strings.HasSuffix(q, "\\)") {
		return q[2 : len(q)-2]
	}
	return q
}

// LanternFactors keeps the original order so a private record can
// show exactly which problem the learner saw.
func LanternFactors(question string) (rows, width int, ok bool) {
	q := strings.ReplaceAll(mathStem(question), "\\times", "×")
	if n, _ := fmt.Sscanf(q, "%d × %d = ?", &rows, &width); n != 2 || q != fmt.Sprintf("%d × %d = ?", rows, width) {
		return 0, 0, false
	}
	return rows, width, true
}

// LanternProduct reads Mathua's exact product stems in either order.
// A tens check (20 × 6) only establishes a component of a split product.
func LanternProduct(question string) (rows, width int, ok bool) {
	rows, width, ok = LanternFactors(question)
	if !ok {
		return 0, 0, false
	}
	if rows > width {
		rows, width = width, rows
	}
	return rows, width, rows >= 2 && rows <= 9 && width >= 10 && width <= 99
}

func LanternSkill(question string) LanternDimension {
	if _, width, ok := LanternProduct(question); ok && width%10 >= 2 {
		return Calculation
	}
	for _, f := range LanternForms {
		if f.Prompt() == question {
			return f.Dimension
		}
	}
	for _, f := range MixedForms {
		if f.Prompt() == question {
			return f.Dimension
		}
	}
	return ""
}

func (e LanternEvidence) Observe(a storage.AttemptEntry) {
	if a.ConceptID != LanternConcept || a.Source != "quiz" {
		return
	}
	dim := LanternSkill(a.Question)
	if dim == "" {
		return
	}
	prev, found := e[dim]
	if !found || a.Timestamp.After(prev.Timestamp) || (a.Timestamp.Equal(prev.Timestamp) && a.ID > prev.ID) {
		e[dim] = a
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
	if c, asked := e[Component]; asked && !c.Correct {
		return false
	}
	return e[Calculation].Correct && e[Reasoning].Correct && e[Application].Correct
}

func (f LanternForm) PartialCounts() [2]string {
	parts := f.Split()
	return [2]string{strconv.Itoa(parts[0][0] * parts[0][1]), strconv.Itoa(parts[1][0] * parts[1][1])}
}
