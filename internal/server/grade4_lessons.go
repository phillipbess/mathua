package server

import (
	"time"

	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/storage"
)

type reviewedTopicSummary struct {
	ConceptID   string `json:"concept_id"`
	Title       string `json:"title"`
	Status      string `json:"status"`
	Independent int    `json:"independent"`
	Correct     int    `json:"correct"`
	Practice    int    `json:"practice"`
	Placement   int    `json:"placement"`
	Date        string `json:"date,omitempty"`
}

var grade4Batch1TopicOrder = []struct {
	id    string
	title string
}{
	{"arith.add.single", "Single-digit addition"},
	{"arith.add.double", "Two-digit addition"},
	{"arith.add.carry", "Addition with carrying"},
	{"arith.add.triple", "Three-digit addition"},
	{"arith.add.four_digit", "Four-digit addition"},
	{"arith.mult.concept", "Equal groups and multiplication"},
	{"arith.mult.2_5_10", "Multiplying by 2, 5 and 10"},
	{"arith.mult.tables", "Times tables 1 to 12"},
}

func grade4TopicCoverage(history []storage.AttemptEntry, now time.Time) []reviewedTopicSummary {
	out := make([]reviewedTopicSummary, 0, len(grade4Batch1TopicOrder))
	for _, topic := range grade4Batch1TopicOrder {
		row := reviewedTopicSummary{ConceptID: topic.id, Title: topic.title, Status: "untested"}
		var latestIndep *storage.AttemptEntry
		var latestAny time.Time
		for i := range history {
			a := history[i]
			if a.ConceptID != topic.id || a.Timestamp.After(now) {
				continue
			}
			if a.Timestamp.After(latestAny) {
				latestAny = a.Timestamp
			}
			switch a.Source {
			case "quiz", "review":
				row.Independent++
				if a.Correct {
					row.Correct++
				}
				if latestIndep == nil || !a.Timestamp.Before(latestIndep.Timestamp) {
					cp := a
					latestIndep = &cp
				}
			case "diagnostic":
				row.Placement++
			case "practice":
				row.Practice++
			}
		}
		switch {
		case latestIndep != nil && latestIndep.Correct:
			row.Status = "demonstrated"
			if !latestIndep.Timestamp.IsZero() {
				row.Date = latestIndep.Timestamp.UTC().Format(time.DateOnly)
			}
		case latestIndep != nil:
			row.Status = "needs_check"
			if !latestIndep.Timestamp.IsZero() {
				row.Date = latestIndep.Timestamp.UTC().Format(time.DateOnly)
			}
		case row.Practice > 0:
			row.Status = "practiced"
			if !latestAny.IsZero() {
				row.Date = latestAny.UTC().Format(time.DateOnly)
			}
		case row.Placement > 0:
			row.Status = "placement"
			if !latestAny.IsZero() {
				row.Date = latestAny.UTC().Format(time.DateOnly)
			}
		}
		out = append(out, row)
	}
	return out
}

type grade4LessonKP struct {
	Label         string          `json:"label"`
	Section       string          `json:"section"`
	Subgoals      []string        `json:"subgoals"`
	WorkedExample string          `json:"worked_example"`
	Assets        []lessons.Asset `json:"assets"`
	Visual        *lessons.Visual `json:"visual,omitempty"`
}

type grade4LessonSpec struct {
	ConceptID        string
	KPs              []grade4LessonKP
	Diagram          string
	DiagramAlt       string
	DiagramMaxHeight int
}

// Reviewed Batch 1 Grade 4 lessons for the eight routes Mathua actually
// assigns around Lantern Observatory. Flag-off Mathua never calls this.
var grade4ReviewedLessons = map[string]grade4LessonSpec{
	"arith.add.four_digit": {
		ConceptID:        "arith.add.four_digit",
		Diagram:          "/diagrams/arithmetic/add-four-digit-nightfall.svg",
		DiagramAlt:       "Place-value chart for 2,648 plus 1,527 equals 4,175. Ones: 8 plus 7 makes 15, keep 5 and trade 1 ten. Tens: 4 plus 2 plus 1 makes 7. Hundreds: 6 plus 5 makes 11, keep 1 and trade 1 thousand. Thousands: 2 plus 1 plus 1 makes 4.",
		DiagramMaxHeight: 410,
		KPs: []grade4LessonKP{
			{
				Label:   "Add four-digit numbers by place value",
				Section: "Add four-digit numbers by place value",
				Subgoals: []string{
					"Line up ones, tens, hundreds and thousands",
					"Trade 10 of any place for 1 of the next place to the left",
					"Check that the sum is close to a quick estimate",
				},
				WorkedExample: "The Counting House logs 2,648 brass pins in the morning and 1,527 more in the afternoon. How many brass pins are there altogether?\n\nLine up the places and add from right to left:\n- **Ones:** $8 + 7 = 15$. Write $5$ ones and trade $10$ ones for $1$ ten.\n- **Tens:** $4 + 2 + 1 = 7$ tens ($70$). No trade needed.\n- **Hundreds:** $6 + 5 = 11$ hundreds. Write $1$ hundred and trade $10$ hundreds for $1$ thousand.\n- **Thousands:** $2 + 1 + 1 = 4$ thousands ($4{,}000$).\n\nSo $2{,}648 + 1{,}527 = 4{,}175$ brass pins.\n\n**Quick check:** $2{,}600 + 1{,}500 = 4{,}100$, which is close to $4{,}175$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Check trades across columns",
				Section: "Check trades across columns",
				Subgoals: []string{
					"Notice which columns reach 10 or more",
					"Include each traded 1 in the very next column",
					"Estimate with rounded hundreds or thousands to check reasonableness",
				},
				WorkedExample: "Whenever one place reaches $10$ or more, ten of that place equal one of the next place to the left: $10$ ones make $1$ ten, $10$ tens make $1$ hundred and $10$ hundreds make $1$ thousand.\n\nBefore moving on, ask whether the total makes sense next to the two starting numbers.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.add.single": {
		ConceptID:        "arith.add.single",
		Diagram:          "/diagrams/arithmetic/add-single-nightfall.svg",
		DiagramAlt:       "Five blue circles and four amber diamonds in one row numbered 1 to 9, showing 5 plus 4 equals 9.",
		DiagramMaxHeight: 260,
		KPs: []grade4LessonKP{
			{
				Label:   "Count on to add single-digit numbers",
				Section: "Count on to add single-digit numbers",
				Subgoals: []string{
					"Start from the larger addend",
					"Count on by the second number",
					"Check that changing the order gives the same sum",
				},
				WorkedExample: "There are $5$ blue shells and $4$ amber shells on the shore. How many shells are there altogether?\n\nStart at $5$ and count on $4$ more: $6, 7, 8, 9$.\n\nSo $5 + 4 = 9$. Putting the groups in either order gives the same total: $4 + 5 = 9$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.add.double": {
		ConceptID:        "arith.add.double",
		Diagram:          "/diagrams/arithmetic/add-double-nightfall.svg",
		DiagramAlt:       "Aligned tens and ones columns showing 24 plus 31 equals 55, with 20 plus 30 equals 50 and 4 plus 1 equals 5.",
		DiagramMaxHeight: 330,
		KPs: []grade4LessonKP{
			{
				Label:   "Add tens with tens and ones with ones",
				Section: "Add tens with tens and ones with ones",
				Subgoals: []string{
					"Add the tens parts together",
					"Add the ones parts together",
					"Combine the tens and ones to find the sum",
				},
				WorkedExample: "Find $24 + 31$.\n\nSplit each number into tens and ones:\n- **Tens:** $20 + 30 = 50$ ($2$ tens plus $3$ tens make $5$ tens).\n- **Ones:** $4 + 1 = 5$ (less than $10$, so no trade is needed).\n\nCombine the two parts: $50 + 5 = 55$, so $24 + 31 = 55$.\n\n**Estimate check:** $20 + 30 = 50$, which is close to $55$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.add.carry": {
		ConceptID:        "arith.add.carry",
		Diagram:          "/diagrams/arithmetic/add-carry-nightfall.svg",
		DiagramAlt:       "Side-by-side comparison of 24 plus 31 equals 55 with no trade because 4 plus 1 is less than 10, next to 27 plus 36 equals 63 where 7 plus 6 equals 13 trades 10 ones for 1 ten.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Trade 10 ones for 1 ten",
				Section: "Trade 10 ones for 1 ten",
				Subgoals: []string{
					"Check whether the ones sum is 10 or more",
					"Keep the leftover ones and trade 10 ones for 1 ten",
					"Add the traded ten with the other tens",
				},
				WorkedExample: "Compare $24 + 31$ and $27 + 36$:\n- In $24 + 31$, the ones make $4 + 1 = 5$. Because $5$ is less than $10$, no trade is needed and $24 + 31 = 55$.\n- In $27 + 36$, the ones make $7 + 6 = 13$. Keep $3$ ones and trade $10$ ones for $1$ ten.\n- Now add all the tens: $2 + 3 + 1 = 6$ tens ($60$).\n\nTogether, $60 + 3 = 63$, so $27 + 36 = 63$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.add.triple": {
		ConceptID:        "arith.add.triple",
		Diagram:          "/diagrams/arithmetic/add-triple-nightfall.svg",
		DiagramAlt:       "Three-column place-value chart for 246 plus 378 equals 624. Ones: 6 plus 8 makes 14, keep 4 and carry 1 ten. Tens: 4 plus 7 plus 1 makes 12, keep 2 and carry 1 hundred. Hundreds: 2 plus 3 plus 1 makes 6.",
		DiagramMaxHeight: 390,
		KPs: []grade4LessonKP{
			{
				Label:   "Add three-digit numbers with regrouping",
				Section: "Add three-digit numbers with regrouping",
				Subgoals: []string{
					"Add ones first and trade 10 ones for 1 ten when needed",
					"Add tens plus any traded ten and trade 10 tens for 1 hundred when needed",
					"Add hundreds plus any traded hundred",
				},
				WorkedExample: "Find $246 + 378$ by adding one place at a time from right to left:\n- **Ones:** $6 + 8 = 14$. Write $4$ ones and trade $10$ ones for $1$ ten.\n- **Tens:** $4 + 7 + 1 = 12$ tens. Write $2$ tens and trade $10$ tens for $1$ hundred.\n- **Hundreds:** $2 + 3 + 1 = 6$ hundreds.\n\nSo $246 + 378 = 624$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.concept": {
		ConceptID:        "arith.mult.concept",
		Diagram:          "/diagrams/arithmetic/mult-concept-nightfall.svg",
		DiagramAlt:       "Three equal rows of 8 blue circles totaling 24 circles, labeled 8 per row and 8 plus 8 plus 8 equals 3 times 8 equals 24.",
		DiagramMaxHeight: 310,
		KPs: []grade4LessonKP{
			{
				Label:   "Count equal rows with multiplication",
				Section: "Count equal rows with multiplication",
				Subgoals: []string{
					"Count how many equal groups or rows there are",
					"Count how many objects are in each group",
					"Connect repeated addition to multiplication",
				},
				WorkedExample: "Multiplication is a fast way to count equal groups.\n\nLook at $3$ rows with $8$ lights in each row:\n- As repeated addition: $8 + 8 + 8 = 24$.\n- As multiplication: $3 \\times 8 = 24$.\n\nHere $3$ and $8$ are the **factors** and $24$ is the **product**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.2_5_10": {
		ConceptID:        "arith.mult.2_5_10",
		Diagram:          "/diagrams/arithmetic/mult-2-5-10-nightfall.svg",
		DiagramAlt:       "Start at 0 on each number line. Ten jumps of 2 land on 2, 4, 6, 8, 10, 12, 14, 16, 18 and 20. Four jumps of 5 land on 5, 10, 15 and 20. Two jumps of 10 land on 10 and 20.",
		DiagramMaxHeight: 480,
		KPs: []grade4LessonKP{
			{
				Label:   "Count by 2s, 5s and 10s",
				Section: "Count by 2s, 5s and 10s",
				Subgoals: []string{
					"Match jumps on a number line to a multiplication fact",
					"Use doubling for 2s, 0-or-5 endings for 5s and tens for 10s",
					"Check how different jump sizes reach the same total of 20",
				},
				WorkedExample: "Equal jumps on a number line show how multiplication builds a total. Three different jump sizes can all land on $20$:\n- **Count by 2:** $10$ jumps of $2$ make $10 \\times 2 = 20$. Every multiple of $2$ is even.\n- **Count by 5:** $4$ jumps of $5$ make $4 \\times 5 = 20$. Every multiple of $5$ ends in $0$ or $5$.\n- **Count by 10:** $2$ jumps of $10$ make $2 \\times 10 = 20$. Every multiple of $10$ ends in $0$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.tables": {
		ConceptID:        "arith.mult.tables",
		Diagram:          "/diagrams/arithmetic/mult-tables-nightfall.svg",
		DiagramAlt:       "Multiplication table from 1 to 12 with 3 times 4 equals 12 highlighted in light blue and 4 times 3 equals 12 highlighted in brass.",
		DiagramMaxHeight: 466,
		KPs: []grade4LessonKP{
			{
				Label:   "Use multiplication facts and turn-around partners",
				Section: "Use multiplication facts and turn-around partners",
				Subgoals: []string{
					"Read a fact by matching its row and column",
					"Use the partner fact when factors switch order",
					"Build harder facts from nearby facts you already know",
				},
				WorkedExample: "Every multiplication fact has a turn-around partner with the same product:\n- $3$ rows of $4$ make $3 \\times 4 = 12$.\n- $4$ rows of $3$ make $4 \\times 3 = 12$.\n\nKnowing one fact gives you its partner automatically. If a fact feels tricky, step from a nearby fact you know (for example, $6 \\times 7$ is one more group of $7$ than $5 \\times 7 = 35$, so $35 + 7 = 42$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
}

func grade4LessonSpecFor(conceptID string) (grade4LessonSpec, bool) {
	spec, ok := grade4ReviewedLessons[conceptID]
	return spec, ok
}
