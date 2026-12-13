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

var grade4ReviewedTopicOrder = []struct {
	id    string
	title string
}{
	// Batch 1: Lantern Observatory foundation and four-digit addition
	{"arith.add.single", "Single-digit addition"},
	{"arith.add.double", "Two-digit addition"},
	{"arith.add.carry", "Addition with carrying"},
	{"arith.add.triple", "Three-digit addition"},
	{"arith.add.four_digit", "Four-digit addition"},
	{"arith.mult.concept", "Equal groups and multiplication"},
	{"arith.mult.2_5_10", "Multiplying by 2, 5 and 10"},
	{"arith.mult.tables", "Times tables 1 to 12"},
	// Batch 2: Counting House Complete
	{"arith.place.hundreds", "Place value to hundreds"},
	{"arith.place.thousands", "Place value to thousands"},
	{"arith.place.millions", "Place value to millions"},
	{"arith.round.hundreds", "Rounding to the nearest hundred"},
	{"arith.round.thousands", "Rounding to the nearest thousand"},
	{"arith.sub.borrow", "Subtraction with regrouping"},
	{"arith.sub.zeros", "Subtracting across zeros"},
	{"arith.ops.compensation", "Addition by compensation"},
	{"arith.ops.near_doubles", "Near-double addition"},
	// Batch 2: Ferry Harbor division
	{"arith.div.concept", "Division as sharing and grouping"},
	{"arith.div.basic", "Basic division facts"},
	{"arith.div.remainder", "Division with remainders"},
	{"arith.div.interpret_remainder", "Interpreting remainders in context"},
	{"arith.div.partial_quotients", "Division with partial quotients"},
}

func grade4TopicCoverage(history []storage.AttemptEntry, now time.Time) []reviewedTopicSummary {
	out := make([]reviewedTopicSummary, 0, len(grade4ReviewedTopicOrder))
	for _, topic := range grade4ReviewedTopicOrder {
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

// Reviewed Grade 4 lessons across Batch 1 (Lantern Observatory routes) and
// Batch 2 (Counting House Complete and Ferry Harbor division). Flag-off Mathua
// never calls this.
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
					"Start with the larger number",
					"Count on by the other number",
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
	// Batch 2: Counting House Complete
	"arith.place.hundreds": {
		ConceptID:        "arith.place.hundreds",
		Diagram:          "/diagrams/arithmetic/place-hundreds-nightfall.svg",
		DiagramAlt:       "Three place-value columns showing 347 equals 300 plus 40 plus 7: 3 hundreds worth 300, 4 tens worth 40 and 7 ones worth 7, with 10 ones trading for 1 ten and 10 tens trading for 1 hundred.",
		DiagramMaxHeight: 350,
		KPs: []grade4LessonKP{
			{
				Label:   "Find the value of digits in three-digit numbers",
				Section: "Find the value of digits in three-digit numbers",
				Subgoals: []string{
					"Tell apart a digit and its place value",
					"Multiply the digit by 1, 10 or 100 for its place",
					"Use 10-for-1 trading between ones, tens and hundreds",
				},
				WorkedExample: "Look at the number $347$ in the Counting House ledger:\n- The digit **$3$** is in the **hundreds** place, so its value is $3 \\times 100 = 300$.\n- The digit **$4$** is in the **tens** place, so its value is $4 \\times 10 = 40$.\n- The digit **$7$** is in the **ones** place, so its value is $7 \\times 1 = 7$.\n\nTogether, $347 = 300 + 40 + 7$. Every $10$ ones trade for $1$ ten and every $10$ tens trade for $1$ hundred.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.place.thousands": {
		ConceptID:        "arith.place.thousands",
		Diagram:          "/diagrams/arithmetic/place-thousands-nightfall.svg",
		DiagramAlt:       "Four-column place-value chart for 4,382 showing thousands digit 4 worth 4,000, hundreds digit 3 worth 300, tens digit 8 worth 80 and ones digit 2 worth 2.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Read place values up to thousands",
				Section: "Read place values up to thousands",
				Subgoals: []string{
					"Name the ones, tens, hundreds and thousands places from right to left",
					"Find the value of a digit by multiplying by its place unit",
					"Remember that each place to the left is 10 times as great",
				},
				WorkedExample: "In $4{,}382$, each place to the left is worth $10$ times as much as the place to its right:\n- **Thousands:** digit $4$ has value $4 \\times 1{,}000 = 4{,}000$.\n- **Hundreds:** digit $3$ has value $3 \\times 100 = 300$.\n- **Tens:** digit $8$ has value $8 \\times 10 = 80$.\n- **Ones:** digit $2$ has value $2 \\times 1 = 2$.\n\nSo $4{,}382 = 4{,}000 + 300 + 80 + 2$. When asked for the **value** of the digit $4$ in the thousands place, write $4{,}000$ (not just $4$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.place.millions": {
		ConceptID:        "arith.place.millions",
		Diagram:          "/diagrams/arithmetic/place-millions-nightfall.svg",
		DiagramAlt:       "Three place-value periods for 3,425,618: millions period with 3 worth 3,000,000, thousands period with 425 where 4 is worth 400,000 and ones period with 618.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Find digit values up to millions",
				Section: "Find digit values up to millions",
				Subgoals: []string{
					"Group digits in threes from the right into ones, thousands and millions periods",
					"Match each place inside a period to its value",
					"Multiply the digit by its place unit to find its value",
				},
				WorkedExample: "Commas group a large number into three-digit **periods** from the right. Look at $3{,}425{,}618$:\n- **Millions period:** $3$ means $3 \\times 1{,}000{,}000 = 3{,}000{,}000$.\n- **Thousands period:** $425$ holds $4$ hundred-thousands ($400{,}000$), $2$ ten-thousands ($20{,}000$) and $5$ thousands ($5{,}000$).\n- **Ones period:** $618$ holds $6$ hundreds ($600$), $1$ ten ($10$) and $8$ ones ($8$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Read whole millions in seven-digit numbers",
				Section: "Read whole millions in seven-digit numbers",
				Subgoals: []string{
					"Locate the millions place to the left of the thousands period",
					"Read the leading digit as the count of whole millions",
				},
				WorkedExample: "In $3{,}425{,}618$, the digit to the left of the first six places is $3$, so there are **$3$** whole millions in $3{,}425{,}618$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Read the thousands period",
				Section: "Read the thousands period",
				Subgoals: []string{
					"Count three places from the right to skip the ones period",
					"Read the next three digits together as the thousands period",
				},
				WorkedExample: "In $3{,}425{,}618$, the last three digits ($618$) form the ones period. The next three digits ($425$) form the **thousands period**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.round.hundreds": {
		ConceptID:        "arith.round.hundreds",
		Diagram:          "/diagrams/arithmetic/round-hundreds-nightfall.svg",
		DiagramAlt:       "Number line from 300 to 400 with midpoint 350 marked. 342 lies below 350 and rounds down to 300. 368 lies above 350 and rounds up to 400.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Round to the nearest hundred",
				Section: "Round to the nearest hundred",
				Subgoals: []string{
					"Find the two hundreds on either side of the number",
					"Locate the midpoint ending in 50",
					"Round down below the midpoint and up at or above the midpoint",
				},
				WorkedExample: "Both $342$ and $368$ sit between $300$ and $400$, with midpoint **$350$**:\n- $342$ is less than $350$ (its tens digit is $4$), so $342$ rounds down to **$300$**.\n- $368$ is greater than $350$ (its tens digit is $6$), so $368$ rounds up to **$400$**.\n- Right at the midpoint $350$, we round up to **$400$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.round.thousands": {
		ConceptID:        "arith.round.thousands",
		Diagram:          "/diagrams/arithmetic/round-thousands-nightfall.svg",
		DiagramAlt:       "Number line from 4,000 to 5,000 with midpoint 4,500 marked. 4,320 lies below 4,500 and rounds down to 4,000. 4,680 lies above 4,500 and rounds up to 5,000.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Round to the nearest thousand",
				Section: "Round to the nearest thousand",
				Subgoals: []string{
					"Find the two thousands on either side of the number",
					"Compare the number with the midpoint ending in 500",
					"Round down below the midpoint and up at or above the midpoint",
				},
				WorkedExample: "Both $4{,}320$ and $4{,}680$ sit between $4{,}000$ and $5{,}000$, with midpoint **$4{,}500$**:\n- $4{,}320$ is below $4{,}500$ (its hundreds digit $3$ is less than $5$), so $4{,}320$ rounds down to **$4{,}000$**.\n- $4{,}680$ is above $4{,}500$ (its hundreds digit $6$ is $5$ or greater), so $4{,}680$ rounds up to **$5{,}000$**.\n- Right at the midpoint $4{,}500$, we round up to **$5{,}000$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.sub.borrow": {
		ConceptID:        "arith.sub.borrow",
		Diagram:          "/diagrams/arithmetic/sub-borrow-nightfall.svg",
		DiagramAlt:       "Left panel shows 58 minus 23 equals 35 with no trade needed. Right panel shows 52 minus 27 equals 25 by trading 1 ten for 10 ones so 5 tens and 2 ones become 4 tens and 12 ones.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Trade 1 ten for 10 ones when subtracting",
				Section: "Trade 1 ten for 10 ones when subtracting",
				Subgoals: []string{
					"Check whether the top ones digit is large enough to subtract directly",
					"Trade 1 ten for 10 ones when the top ones digit is smaller",
					"Add the difference back to check your answer",
				},
				WorkedExample: "Compare $58 - 23$ and $52 - 27$:\n- In $58 - 23$, $8 \\ge 3$, so no trade is needed: $8 - 3 = 5$ and $5 - 2 = 3$, giving **$35$**.\n- In $52 - 27$, $2 < 7$, so trade $1$ ten for $10$ ones. Now $52$ is written as **$4$ tens and $12$ ones** (still $52$!).\n- Subtract each column: $12 - 7 = 5$ ones and $4 - 2 = 2$ tens, giving **$25$**.\n\n**Check by adding back:** $25 + 27 = 52$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.sub.zeros": {
		ConceptID:        "arith.sub.zeros",
		Diagram:          "/diagrams/arithmetic/sub-zeros-nightfall.svg",
		DiagramAlt:       "Two-step trade of 400 into 3 hundreds, 9 tens and 10 ones, followed by column subtraction 400 minus 158 equals 242, checked by 242 plus 158 equals 400.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Regroup across zeros without changing value",
				Section: "Regroup across zeros without changing value",
				Subgoals: []string{
					"Trade 1 hundred for 10 tens first",
					"Trade 1 of those tens for 10 ones so 9 tens stay",
					"Subtract ones, tens and hundreds and check by adding back",
				},
				WorkedExample: "Find $400 - 158$. There are $0$ tens and $0$ ones to trade from, so move left to the hundreds:\n1. Trade $1$ hundred for $10$ tens: $400 = 3$ hundreds $+ 10$ tens.\n2. Trade $1$ ten for $10$ ones: $400 = 3$ hundreds $+ 9$ tens $+ 10$ ones ($300 + 90 + 10 = 400$).\n3. Subtract each column: $10 - 8 = 2$ ones, $9 - 5 = 4$ tens and $3 - 1 = 2$ hundreds.\n\nSo $400 - 158 = 242$. **Check:** $242 + 158 = 400$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Find a missing part from a round hundred",
				Section: "Find a missing part from a round hundred",
				Subgoals: []string{
					"Subtract the known part from the starting hundred",
					"Verify that the two parts add back to the starting hundred",
				},
				WorkedExample: "If $400$ minus a missing number equals $242$, subtract $400 - 242$ to find the missing part: $400 - 242 = 158$.\n\n**Check:** $242 + 158 = 400$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.ops.compensation": {
		ConceptID:        "arith.ops.compensation",
		Diagram:          "/diagrams/arithmetic/ops-compensation-nightfall.svg",
		DiagramAlt:       "Number line starting at 47, jumping forward 10 to 57, then stepping back 1 to 56, showing 47 plus 9 equals 47 plus 10 minus 1 equals 56.",
		DiagramMaxHeight: 330,
		KPs: []grade4LessonKP{
			{
				Label:   "Measure the overshoot when adding 10",
				Section: "Measure the overshoot when adding 10",
				Subgoals: []string{
					"Compare the number you want to add with 10",
					"Find how much extra adding 10 puts on",
				},
				WorkedExample: "Numbers like $9$, $8$ and $7$ sit just below $10$:\n- Adding $10$ instead of $9$ adds **$1$** too much ($10 - 9 = 1$).\n- Adding $10$ instead of $8$ adds **$2$** too much ($10 - 8 = 2$).\n- Adding $10$ instead of $7$ adds **$3$** too much ($10 - 7 = 3$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Add 7, 8 or 9 by adding 10 and stepping back",
				Section: "Add 7, 8 or 9 by adding 10 and stepping back",
				Subgoals: []string{
					"Add 10 first for an easy jump",
					"Subtract the extra amount so the sum stays exact",
				},
				WorkedExample: "Find $47 + 9$ by compensation:\n1. Add $10$: $47 + 10 = 57$.\n2. Because $10$ is $1$ more than $9$, subtract $1$: $57 - 1 = 56$.\n\nSo $47 + 9 = 56$. In the same way, $47 + 8 = 47 + 10 - 2 = 57 - 2 = 55$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Make the quick plus-10 jump",
				Section: "Make the quick plus-10 jump",
				Subgoals: []string{
					"Add 1 ten while keeping the ones digit unchanged",
					"Regroup 10 tens into 1 hundred when starting in the 90s",
				},
				WorkedExample: "Adding $10$ adds $1$ ten while keeping the ones digit the same: $47 + 10 = 57$.\n\nWhen a number already has $9$ tens, adding $1$ ten makes $10$ tens, which regroup into $1$ hundred: $90 + 10 = 100$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.ops.near_doubles": {
		ConceptID:        "arith.ops.near_doubles",
		Diagram:          "/diagrams/arithmetic/ops-near-doubles-nightfall.svg",
		DiagramAlt:       "Two rows of lantern lights showing 7 blue circles above 7 blue circles forming the double 7 plus 7 equals 14, plus 1 amber diamond to make 7 plus 8 equals 15.",
		DiagramMaxHeight: 320,
		KPs: []grade4LessonKP{
			{
				Label:   "Use a known double to add neighboring numbers",
				Section: "Use a known double to add neighboring numbers",
				Subgoals: []string{
					"Spot two numbers that are 1 apart",
					"Double the smaller number and add 1",
					"Remember the same sum works in either order",
				},
				WorkedExample: "Look at $7 + 8$. Because $8$ is just $1$ more than $7$, split $8$ into $7 + 1$:\n- Start with the double of the smaller number: $7 + 7 = 14$.\n- Add the extra $1$: $14 + 1 = 15$.\n\nSo $7 + 8 = 15$ and $8 + 7 = 15$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Compare a near double to its double",
				Section: "Compare a near double to its double",
				Subgoals: []string{
					"Check the difference between the two addends",
					"See that consecutive numbers always total 1 more than the smaller double",
				},
				WorkedExample: "For any number $a$, the sum $a + (a + 1)$ is always **$1$** more than the double $2 \\times a$. For example, $8 + 9 = 8 + 8 + 1 = 16 + 1 = 17$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Batch 2: Ferry Harbor division
	"arith.div.concept": {
		ConceptID:        "arith.div.concept",
		Diagram:          "/diagrams/arithmetic/div-concept-nightfall.svg",
		DiagramAlt:       "Left panel shows 24 blue lights shared equally into 6 rows with 4 lights per row. Right panel shows 24 amber lights placed 6 per row making 4 rows. Both match 24 divided by 6 equals 4 with different units.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Sharing into equal groups",
				Section: "Sharing into equal groups",
				Subgoals: []string{
					"Find the total count and the number of equal rows",
					"Divide to find how many lights belong in each row",
					"Name the answer with the right unit (lights per row)",
				},
				WorkedExample: "**Sharing:** We have $24$ lights shared equally among $6$ rows. How many lights are in each row?\n\nShare $24$ equally across $6$ rows: $24 \\div 6 = 4$ **lights per row**.\n\n**Check:** $6$ rows $\\times 4$ lights per row $= 24$ lights.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Grouping by a fixed size",
				Section: "Grouping by a fixed size",
				Subgoals: []string{
					"Find the total count and how many lights go in each row",
					"Divide to find how many rows are needed",
					"Name the answer with the right unit (rows)",
				},
				WorkedExample: "**Grouping:** We have $24$ lights. We put $6$ lights in each row. How many rows do we need?\n\nCount groups of $6$ out of $24$: $24 \\div 6 = 4$ **rows**.\n\nNotice both stories use $24 \\div 6 = 4$, yet the unit changes: sharing finds **lights per row** while grouping finds **rows**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.div.basic": {
		ConceptID:        "arith.div.basic",
		Diagram:          "/diagrams/arithmetic/div-basic-nightfall.svg",
		DiagramAlt:       "An array of 6 rows and 7 columns containing 42 blue lantern lights, linking 6 times 7 equals 42 with 42 divided by 6 equals 7 and 42 divided by 7 equals 6.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Connect division facts to multiplication",
				Section: "Connect division facts to multiplication",
				Subgoals: []string{
					"Turn a division question into a missing-factor multiplication question",
					"Use the fact family to check the quotient",
				},
				WorkedExample: "Division undoes multiplication. To solve $42 \\div 6$, ask: *$6$ times what number makes $42$?*\n\nBecause $6 \\times 7 = 42$, we know **$42 \\div 6 = 7$** and **$42 \\div 7 = 6$**.\n\n**Check:** multiply your answer by the divisor ($7 \\times 6 = 42$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.div.remainder": {
		ConceptID:        "arith.div.remainder",
		Diagram:          "/diagrams/arithmetic/div-remainder-nightfall.svg",
		DiagramAlt:       "Five full groups of 4 blue circles totaling 20 circles plus 3 amber diamonds left over in a separate tray, showing 23 equals 5 times 4 plus 3 with remainder 3 less than 4.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Find what is left over after making full groups",
				Section: "Find what is left over after making full groups",
				Subgoals: []string{
					"Find the largest multiple of the divisor that fits inside the total",
					"Subtract that multiple from the total to get the remainder",
					"Check that the remainder is smaller than the divisor",
				},
				WorkedExample: "Find the remainder when $23$ is divided by $4$:\n1. Count full groups of $4$: $5 \\times 4 = 20$ fits inside $23$ ($6 \\times 4 = 24$ is too big).\n2. Subtract the $20$ used lights from $23$: $23 - 20 = 3$.\n\nSo $23 \\div 4 = 5$ with **remainder $3$** (check: $3 < 4$). When a question asks for the remainder, enter just the leftover amount: **$3$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.div.interpret_remainder": {
		ConceptID:        "arith.div.interpret_remainder",
		Diagram:          "/diagrams/arithmetic/div-interpret-remainder-nightfall.svg",
		DiagramAlt:       "Six full ferry boats holding 8 passengers each (48 total) plus 5 waiting passengers on the dock, showing 53 divided by 8 gives 6 full boats or 7 boats needed so everyone can cross.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "When only full groups count",
				Section: "When only full groups count",
				Subgoals: []string{
					"Divide to find the full groups and the leftover remainder",
					"Check whether the question asks only for full groups",
					"Keep just the quotient when leftovers cannot make a full group",
				},
				WorkedExample: "At Ferry Harbor, $53$ passengers line up and each boat holds $8$ passengers. First divide: $6 \\times 8 = 48$ with $53 - 48 = 5$ left over.\n\nIf the question asks **how many full boats can be filled**, only complete groups of $8$ count. The $5$ waiting passengers do not fill another boat, so the answer is **$6$** full boats.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "When everyone or every item must fit",
				Section: "When everyone or every item must fit",
				Subgoals: []string{
					"Divide to find the full groups and any leftover items",
					"Notice when leftovers still need a container or boat",
					"Add 1 to the quotient only when leftovers remain",
				},
				WorkedExample: "Using the same $53$ passengers and $8$ per boat ($6 \\times 8 = 48$, remainder $5$):\n\nIf the question asks **how many boats are needed to carry all $53$ passengers**, those $5$ waiting passengers need $1$ more boat. So $6 + 1 = 7$ boats are needed. If no passengers remain (remainder $0$), no extra boat is added.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.div.partial_quotients": {
		ConceptID:        "arith.div.partial_quotients",
		Diagram:          "/diagrams/arithmetic/div-partial-quotients-nightfall.svg",
		DiagramAlt:       "A bar of 98 split into 10 groups of 6 (60), 6 groups of 6 (36) and 2 left over, plus a subtraction ladder showing 98 minus 60 equals 38, 38 minus 36 equals 2, quotient 10 plus 6 equals 16 and remainder 2.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Take out friendly chunks to find the quotient",
				Section: "Take out friendly chunks to find the quotient",
				Subgoals: []string{
					"Subtract an easy multiple of the divisor such as 10 groups",
					"Repeat with smaller multiples until what remains is less than the divisor",
					"Add the group counts to find the final quotient",
				},
				WorkedExample: "Divide $98 \\div 6$ using partial quotients:\n1. Take **$10$** groups of $6$: $10 \\times 6 = 60$. Subtract: $98 - 60 = 38$ left.\n2. Take **$6$** groups of $6$: $6 \\times 6 = 36$. Subtract: $38 - 36 = 2$ left.\n3. Add the groups: $10 + 6 = 16$.\n\nSo the final quotient is **$16$** with remainder **$2$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Find the remainder when subtracting stops",
				Section: "Find the remainder when subtracting stops",
				Subgoals: []string{
					"Stop subtracting once the leftover is smaller than the divisor",
					"Read that final leftover as the remainder",
				},
				WorkedExample: "In $98 \\div 6$, after taking $10$ groups ($60$) and $6$ groups ($36$), only **$2$** is left. Because $2 < 6$, no more full groups of $6$ can be taken, so the remainder is **$2$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Check partial quotients by multiplying back",
				Section: "Check partial quotients by multiplying back",
				Subgoals: []string{
					"Multiply the divisor by the final quotient",
					"Add the remainder to confirm you reach the starting dividend",
				},
				WorkedExample: "For $98 \\div 6$, multiplying the divisor by the quotient gives $6 \\times 16 = 96$. Adding the remainder $2$ gives $96 + 2 = 98$, confirming the work.",
				Assets:        []lessons.Asset{},
			},
		},
	},
}

func grade4LessonSpecFor(conceptID string) (grade4LessonSpec, bool) {
	spec, ok := grade4ReviewedLessons[conceptID]
	return spec, ok
}
