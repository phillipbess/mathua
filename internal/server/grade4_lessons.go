package server

import (
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/storage"
)

type topicMissExample struct {
	Question  string `json:"question"`
	Answer    string `json:"answer"`
	Source    string `json:"source"`
	Date      string `json:"date,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Pattern   string `json:"pattern,omitempty"`
	Rushed    bool   `json:"rushed,omitempty"`
}

type reviewedTopicSummary struct {
	ConceptID                  string             `json:"concept_id"`
	Title                      string             `json:"title"`
	Strand                     string             `json:"strand,omitempty"`
	Status                     string             `json:"status"`
	Independent                int                `json:"independent"`
	Correct                    int                `json:"correct"`
	RecentStreak               int                `json:"recent_streak,omitempty"`
	SameDayRecovery            bool               `json:"same_day_recovery,omitempty"`
	Practice                   int                `json:"practice"`
	PracticeCorrect            *int               `json:"practice_correct,omitempty"`
	Placement                  int                `json:"placement"`
	PlacementDontKnow          int                `json:"placement_dont_know,omitempty"`
	PlacementRetry             *placementRetry    `json:"placement_retry,omitempty"`
	PlacementCorrect           *int               `json:"placement_correct,omitempty"`
	Date                       string             `json:"date,omitempty"`
	Timestamp                  string             `json:"timestamp,omitempty"`
	MissCount                  int                `json:"miss_count,omitempty"`
	DistinctMissCount          int                `json:"distinct_miss_count,omitempty"`
	UnresolvedIndepDistinct    int                `json:"unresolved_indep_distinct,omitempty"`
	UnresolvedPracticeConsec   int                `json:"unresolved_practice_consec,omitempty"`
	UnresolvedPracticeDistinct int                `json:"unresolved_practice_distinct,omitempty"`
	ObservedPattern            string             `json:"observed_pattern,omitempty"`
	ObservedPatternQuestions   int                `json:"observed_pattern_questions,omitempty"`
	RecentMisses               []topicMissExample `json:"recent_misses,omitempty"`
	BlockedBy                  []string           `json:"blocked_by,omitempty"`
	NextReviewDue              string             `json:"next_review_due,omitempty"`
	RecallState                string             `json:"recall_state,omitempty"`
	PlacementSeeded            bool               `json:"placement_seeded,omitempty"`
	IsProvisional              bool               `json:"is_provisional,omitempty"`
	DontKnowCount              int                `json:"dont_know_count,omitempty"`
	RushedMissCount            int                `json:"rushed_miss_count,omitempty"`
	AvgResponseSec             float64            `json:"avg_response_sec,omitempty"`
}

var grade4ReviewedTopicOrder = func() []struct {
	id    string
	title string
} {
	topics := concepts.Grade4ReviewedTopics()
	out := make([]struct {
		id    string
		title string
	}, len(topics))
	for i, topic := range topics {
		out[i] = struct {
			id    string
			title string
		}{id: topic.ID, title: topic.Title}
	}
	return out
}()

func grade4TopicItemKey(question string) string {
	return engine.Grade4PromptKey(question)
}

// grade4IsBinaryChoiceItem reports whether an independent item has only two
// response options (for example Even/Odd, Yes/No or < vs >), where two lucky
// answers happen 25% of the time by chance and require three fresh successes.
func grade4IsBinaryChoiceItem(conceptID, question string) bool {
	if conceptID == "arith.factor.even_odd" || conceptID == "frac.ops.compare" {
		return true
	}
	opts := generator.ChoiceOptions(question)
	if len(opts) == 2 {
		return true
	}
	low := strings.ToLower(question)
	if conceptID == "arith.ops.near_doubles" && strings.Contains(low, "how much more than the double") {
		return true
	}
	if conceptID == "arith.add.four_digit" && (strings.Contains(low, "columns need a trade") || strings.Contains(low, "how many columns") || strings.Contains(low, "columns require")) {
		return true
	}
	return strings.Contains(low, "< or >") || strings.Contains(low, "even or odd") || strings.Contains(low, "yes or no")
}

type grade4TopicEval struct {
	Status           string
	Independent      int
	Correct          int
	Placement        int
	PlacementCorrect int
	Practice         int
	PracticeCorrect  int
	RecentStreak     int
	SameDayRecovery  bool
	Date             string
	Timestamp        string
}

// grade4FilterTopicAttempts drops non-qualifying independent passes, counts
// source buckets and sorts the retained attempts chronologically.
func grade4FilterTopicAttempts(conceptID string, raw []storage.AttemptEntry) ([]storage.AttemptEntry, grade4TopicEval, time.Time) {
	ev := grade4TopicEval{Status: "untested"}
	all := make([]storage.AttemptEntry, 0, len(raw))
	var latestAny time.Time
	for _, a := range raw {
		if (a.Source == "quiz" || a.Source == "review") && a.Correct && !engine.Grade4IndependentEvidenceQualifies(conceptID, a.Question) {
			continue
		}
		all = append(all, a)
		if a.Timestamp.After(latestAny) {
			latestAny = a.Timestamp
		}
		switch a.Source {
		case "quiz", "review":
			ev.Independent++
			if a.Correct {
				ev.Correct++
			}
		case "diagnostic":
			ev.Placement++
			if a.Correct {
				ev.PlacementCorrect++
			}
		case "practice":
			ev.Practice++
			if a.Correct {
				ev.PracticeCorrect++
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if !all[i].Timestamp.Equal(all[j].Timestamp) {
			return all[i].Timestamp.Before(all[j].Timestamp)
		}
		return all[i].ID > 0 && all[j].ID > 0 && all[i].ID < all[j].ID
	})
	return all, ev, latestAny
}

// grade4EvaluateTopicAttempts evaluates one topic's attempt history under the
// canonical Grade 4 independent-evidence and retention rules. Shared by parent
// coverage and Living Night Sky star progression so first earning agrees 100%.
func grade4EvaluateTopicAttempts(conceptID string, raw []storage.AttemptEntry) grade4TopicEval {
	all, ev, latestAny := grade4FilterTopicAttempts(conceptID, raw)
	if ev.Independent == 0 {
		if ev.Practice > 0 {
			ev.Status = "practiced"
		} else if ev.Placement > 0 {
			ev.Status = "placement"
		}
		if ev.Status != "untested" && !latestAny.IsZero() {
			ev.Date = latestAny.UTC().Format(time.DateOnly)
			ev.Timestamp = latestAny.UTC().Format(time.RFC3339)
		}
		return ev
	}
	type indepItem struct {
		entry  storage.AttemptEntry
		fresh  bool
		allIdx int
	}
	seen := make(map[string]bool)
	indep := make([]indepItem, 0, ev.Independent)
	lastAnyMissIdx, qualIndep, qualCorrect := -1, 0, 0
	var lastAnyMissTS, lastIndepMissTS time.Time
	for idx, a := range all {
		key := grade4TopicItemKey(a.Question)
		fresh := key != "" && !seen[key]
		if key != "" {
			seen[key] = true
		}
		if !a.Correct && (a.Source == "quiz" || a.Source == "review" || a.Source == "practice") {
			lastAnyMissIdx = idx
			if !a.Timestamp.IsZero() {
				lastAnyMissTS = a.Timestamp
			}
			if a.Source == "quiz" || a.Source == "review" {
				lastIndepMissTS = a.Timestamp
			}
		}
		if a.Source == "quiz" || a.Source == "review" {
			indep = append(indep, indepItem{entry: a, fresh: fresh, allIdx: idx})
			if !a.Correct {
				qualIndep++
			} else if fresh {
				qualIndep++
				qualCorrect++
			}
		}
	}
	latest := indep[len(indep)-1].entry
	if !latest.Timestamp.IsZero() {
		ev.Date = latest.Timestamp.UTC().Format(time.DateOnly)
		ev.Timestamp = latest.Timestamp.UTC().Format(time.RFC3339)
	}
	streakStart := len(indep)
	for streakStart > 0 && indep[streakStart-1].entry.Correct {
		streakStart--
	}
	ev.RecentStreak = len(indep) - streakStart
	freshInStreak, freshNonBinary, delayedFresh := 0, 0, false
	var earliestFresh time.Time
	for _, item := range indep[streakStart:] {
		if item.allIdx <= lastAnyMissIdx || !item.fresh {
			continue
		}
		freshInStreak++
		if !grade4IsBinaryChoiceItem(conceptID, item.entry.Question) {
			freshNonBinary++
		}
		ts := item.entry.Timestamp
		sameFailedSitting := !lastIndepMissTS.IsZero() && !ts.IsZero() && ts.Sub(lastIndepMissTS) <= 10*time.Minute
		if !ts.IsZero() && !sameFailedSitting {
			if earliestFresh.IsZero() {
				earliestFresh = ts
			} else if ts.Sub(earliestFresh) >= 7*24*time.Hour {
				delayedFresh = true
			}
		}
	}
	requiredFresh := 2
	if freshNonBinary < 2 {
		requiredFresh = 3
	}
	switch {
	case !latest.Correct:
		ev.Status = "needs_check"
	case ev.Independent == 1:
		ev.Status = "early_check"
	case ev.RecentStreak < 2 || ev.Correct*4 < ev.Independent*3 || (qualIndep > 0 && qualCorrect*4 < qualIndep*3):
		ev.Status = "mixed"
	case freshInStreak < requiredFresh:
		ev.Status = "limited"
	case delayedFresh:
		ev.Status = "retained"
	default:
		ev.Status = "demonstrated"
	}
	if latest.Correct && lastAnyMissIdx >= 0 && indep[len(indep)-1].allIdx > lastAnyMissIdx && !delayedFresh && ev.RecentStreak >= 2 && freshInStreak >= requiredFresh && !lastAnyMissTS.IsZero() && !latest.Timestamp.IsZero() {
		if delta := latest.Timestamp.Sub(lastAnyMissTS); delta >= 0 && delta < 24*time.Hour {
			ev.SameDayRecovery = true
		}
	}
	return ev
}

func grade4TopicCoverage(history []storage.AttemptEntry, now time.Time) []reviewedTopicSummary {
	byConcept := make(map[string][]storage.AttemptEntry, len(grade4ReviewedTopicOrder))
	for i := range history {
		a := history[i]
		if a.Timestamp.After(now) {
			continue
		}
		byConcept[a.ConceptID] = append(byConcept[a.ConceptID], a)
	}
	out := make([]reviewedTopicSummary, 0, len(grade4ReviewedTopicOrder))
	for _, topic := range grade4ReviewedTopicOrder {
		ev := grade4EvaluateTopicAttempts(topic.id, byConcept[topic.id])
		var placementCorrectPtr, practiceCorrectPtr *int
		if ev.Placement > 0 {
			v := ev.PlacementCorrect
			placementCorrectPtr = &v
		}
		if ev.Practice > 0 {
			v := ev.PracticeCorrect
			practiceCorrectPtr = &v
		}
		out = append(out, reviewedTopicSummary{
			ConceptID: topic.id, Title: topic.title, Independent: ev.Independent, Correct: ev.Correct,
			Placement: ev.Placement, PlacementCorrect: placementCorrectPtr, Practice: ev.Practice, PracticeCorrect: practiceCorrectPtr, RecentStreak: ev.RecentStreak,
			SameDayRecovery: ev.SameDayRecovery, Status: ev.Status, Date: ev.Date, Timestamp: ev.Timestamp,
		})
	}
	return out
}

type grade4LessonKP struct {
	Label         string          `json:"label"`
	Section       string          `json:"section"`
	Subgoals      []string        `json:"subgoals"`
	ThinkPrompt   string          `json:"think_prompt,omitempty"`
	DiagramFirst  bool            `json:"diagram_first,omitempty"` // Only for a chart that works this very prediction.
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

// Reviewed Grade 4 lessons across Batch 1 (Lantern Observatory routes),
// Batch 2 (Counting House Complete and Ferry Harbor division) and Batch 3
// (Fraction Pier fractions and decimals). Flag-off Mathua never calls this.
//
// Grade 4 Instructional Standard (all new and revised lessons):
//  1. Spark curiosity: open with a crisp mathematical question or puzzle.
//  2. Build intuition: pair the diagram so the "why" is immediately visible.
//  3. Teach explicitly: concise, mathematically exact worked example.
//  4. Let the learner work: move cleanly into independent practice.
//  5. Respond intelligently: name and dismantle the key Grade 4 misconception.
//  6. Prove independence: rely on Mathua's native practice, quiz and review.
var grade4ReviewedLessons = map[string]grade4LessonSpec{
	"arith.add.four_digit": {
		ConceptID:        "arith.add.four_digit",
		Diagram:          "/diagrams/arithmetic/add-four-digit-nightfall.svg",
		DiagramAlt:       "Place-value chart for 2,648 plus 1,527 equals 4,175. Ones: 8 plus 7 makes 15, keep 5 and trade 1 ten. Tens: 4 plus 2 plus 1 makes 7. Hundreds: 6 plus 5 makes 11, keep 1 and trade 1 thousand. Thousands: 2 plus 1 plus 1 makes 4.",
		DiagramMaxHeight: 410,
		KPs: []grade4LessonKP{
			{
				Label:        "Add four-digit numbers by place value",
				Section:      "Add four-digit numbers by place value",
				DiagramFirst: true,
				ThinkPrompt:  "Before adding 2,648 + 1,527, is the total closer to 3,000 or 4,000? Check each column from right to left. Which columns will need a trade?",
				Subgoals: []string{
					"Line up ones, tens, hundreds and thousands",
					"Trade 10 of any place for 1 of the next place to the left",
					"Check that the sum is close to a quick estimate",
				},
				WorkedExample: "Follow the place-value chart above for **$2{,}648 + 1{,}527$** from right to left:\n- **Ones:** $8 + 7 = 15$. Write $5$ and trade $10$ ones for $1$ ten.\n- **Tens:** $4 + 2 + 1 = 7$ tens. No trade needed.\n- **Hundreds:** $6 + 5 = 11$. Write $1$ and trade $10$ hundreds for $1$ thousand.\n- **Thousands:** $2 + 1 + 1 = 4$ thousands.\n\nTotal: **$2{,}648 + 1{,}527 = 4{,}175$**.\n\n**Quick check:** $2{,}600 + 1{,}500 = 4{,}100$, right next to $4{,}175$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Count column trades across places",
				Section:     "Count column trades across places",
				ThinkPrompt: "In 4,875 + 2,348, look at the ones, tens and hundreds from right to left. How many of those three columns will reach 10 or more after you include any traded 1?",
				Subgoals: []string{
					"Check ones, tens and hundreds from right to left for sums of 10 or more",
					"Include each traded 1 in the very next column when counting trades",
				},
				WorkedExample: "Before finding the exact sum of $4{,}875 + 2{,}348$, how many columns (ones, tens or hundreds) will reach $10$ or more and require a trade?\n\nCheck right to left:\n- **Ones:** $5 + 8 = 13$ (trade $1$ ten — column $1$).\n- **Tens:** $7 + 4 + 1 = 12$ (trade $1$ hundred — column $2$).\n- **Hundreds:** $8 + 3 + 1 = 12$ (trade $1$ thousand — column $3$).\n\nAll **$3$** columns trade, giving $7{,}223$. If thousands also reach $10$ or more (such as $17$ thousands), write $7$ in the thousands place and trade $10$ thousands for $1$ ten-thousand.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Estimate four-digit sums by rounding to hundreds",
				Section:     "Estimate four-digit sums by rounding to hundreds",
				ThinkPrompt: "Without adding every digit of 3,864 + 2,329, round each number to the nearest hundred first. Should the sum sit closer to 5,000 or 6,200?",
				Subgoals: []string{
					"Round each four-digit addend to the nearest hundred",
					"Add the rounded hundreds to estimate the total before or after exact work",
				},
				WorkedExample: "Round each addend in $3{,}864 + 2{,}329$ to the nearest hundred first:\n- $3{,}864$ is closer to **$3{,}900$** ($64 \\ge 50$ rounds up).\n- $2{,}329$ is closer to **$2{,}300$** ($29 < 50$ rounds down).\n\nAdd the rounded hundreds: **$3{,}900 + 2{,}300 = 6{,}200$**, which sits right next to the exact sum $6{,}193$ (much closer to $6{,}200$ than $5{,}000$)!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Add multi-digit numbers up to 1,000,000",
				Section:     "Add multi-digit numbers up to 1,000,000",
				ThinkPrompt: "Before adding 245,680 + 138,475, round each number to the nearest ten-thousand: should the total sit closer to 390,000 or 490,000?",
				Subgoals: []string{
					"Line up matching places from ones to hundred-thousands",
					"Trade 10 of any place for 1 of the next place to the left whenever a column reaches 10 or more",
					"Check that the exact sum sits close to a quick ten-thousands estimate",
				},
				WorkedExample: "The exact same place-value trading works all the way up to **$1{,}000{,}000$**. Follow **$245{,}680 + 138{,}475$** right to left:\n- **Ones:** $0 + 5 = 5$.\n- **Tens:** $8 + 7 = 15$ (write $5$, trade $1$ hundred).\n- **Hundreds:** $6 + 4 + 1 = 11$ (write $1$, trade $1$ thousand).\n- **Thousands:** $5 + 8 + 1 = 14$ (write $4$, trade $1$ ten-thousand).\n- **Ten-thousands:** $4 + 3 + 1 = 8$.\n- **Hundred-thousands:** $2 + 1 = 3$.\n\nTotal: **$245{,}680 + 138{,}475 = 384{,}155$** (rounding each addend to the nearest ten-thousand gives $250{,}000 + 140{,}000 = 390{,}000$, close to the exact sum and much closer to $390{,}000$ than $490{,}000$).",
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
				Label:       "Count on to add single-digit numbers",
				Section:     "Count on to add single-digit numbers",
				ThinkPrompt: "There are 5 blue shells and 4 amber shells on the shore. How many shells are there altogether?",
				Subgoals: []string{
					"Start with the larger number. If they are equal, start with either one.",
					"Count on by the other number",
					"Check that changing the order gives the same sum",
				},
				WorkedExample: "Start at $5$ blue shells and count on $4$ amber shells: $6, 7, 8, 9$.\n\nSo $5 + 4 = 9$ shells altogether. Putting the groups in either order gives the same total: $4 + 5 = 9$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.sub.single": {
		ConceptID:        "arith.sub.single",
		Diagram:          "/diagrams/arithmetic/sub-single-nightfall.svg",
		DiagramAlt:       "Nine circles in one row numbered 1 to 9. Six blue circles stay and three amber circles are crossed out, showing 9 minus 3 equals 6 and check 6 plus 3 equals 9.",
		DiagramMaxHeight: 260,
		KPs: []grade4LessonKP{
			{
				Label:       "Subtract single-digit numbers",
				Section:     "Subtract single-digit numbers",
				ThinkPrompt: "Nine lanterns hang along the pier and 3 are taken inside. How many stay outside? Could the answer be larger than 9?",
				Subgoals: []string{
					"Start with the whole amount and take away the second number",
					"Count back or find the missing part that adds back to the start",
					"You can check your answer by adding back what you took away",
				},
				WorkedExample: "No, taking away $3$ lanterns from $9$ leaves fewer lanterns. Start at $9$ and take away $3$ ($8, 7, 6$): **$9 - 3 = 6$**.\n\n**Addition check:** Subtraction undoes addition, so **$6 + 3 = 9$**. Thinking \"what plus $3$ makes $9$?\" finds the difference cleanly and prevents adding by mistake.",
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
				ThinkPrompt:   "Before computing $24 + 31$, look at the ones digits ($4$ and $1$). Do they reach $10$, or can you add tens with tens and ones with ones directly?",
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
					"When tens also reach 10 or more, trade 10 tens for 1 hundred and keep the remaining tens",
				},
				ThinkPrompt:   "Before adding 27 + 36, look at the ones digits (7 and 6). Will the sum have 5 tens or 6 tens? Why?",
				WorkedExample: "Compare $24 + 31$ and $27 + 36$:\n- In $24 + 31$, the ones make $4 + 1 = 5$. Because $5$ is less than $10$, no trade is needed and $24 + 31 = 55$.\n- In $27 + 36$, the ones make $7 + 6 = 13$. Keep $3$ ones and trade $10$ ones for $1$ ten. Now add the tens: $2 + 3 + 1 = 6$ tens, and $6$ tens make $60$. Together, $27 + 36 = 63$.\n\nWhat if the tens also reach $10$ or more, as in $44 + 88$? First, $4 + 8 = 12$ ones: keep $2$ ones and trade $10$ ones for $1$ ten. Now you have $4 + 8 + 1 = 13$ tens. Trade $10$ tens for $1$ hundred and keep the other $3$ tens. With $2$ ones, that makes **$132$**.",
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
				ThinkPrompt:   "Before adding $246 + 378$, will the hundreds digit be $5$ or $6$? Check whether the ones and tens will trade forward.",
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
				ThinkPrompt:   "A wall holds $3$ equal rows with $8$ lights in each row. Why is the total not $3 + 8 = 11$, and how does multiplication count it?",
				WorkedExample: "A wall holds $3$ equal rows with $8$ lights in each row. Can you find the total faster than counting every light one by one?\n\nYes — multiplication counts equal groups in one step:\n- As repeated addition: $8 + 8 + 8 = 24$.\n- As multiplication: $3 \\times 8 = 24$.\n\nHere $3$ and $8$ are the **factors** and $24$ is the **product**.",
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
		DiagramAlt:       "Top panel compares 3 rows of 4 blue dots (3 times 4 equals 12) beside 4 rows of 3 amber dots (4 times 3 equals 12). Bottom panel builds 6 times 7 equals 42 by adding one row of 7 to 5 rows of 7 (35).",
		DiagramMaxHeight: 390,
		KPs: []grade4LessonKP{
			{
				Label:   "Use multiplication facts and turn-around partners",
				Section: "Use multiplication facts and turn-around partners",
				Subgoals: []string{
					"Use the partner fact when factors switch order",
					"Build harder facts from nearby facts you already know",
					"Recall facts from 1 to 12 without copying from a chart",
				},
				WorkedExample: "If you already know $3 \\times 4 = 12$, do you have to memorize $4 \\times 3$ as a brand-new fact?\n\nNo! Turning the array keeps the exact same total:\n- $3$ rows of $4$ make $3 \\times 4 = 12$.\n- $4$ rows of $3$ make $4 \\times 3 = 12$.\n\nIf a harder fact feels tricky, step from a nearby fact you know: $6 \\times 7$ is one more group of $7$ than $5 \\times 7 = 35$, so $35 + 7 = 42$.",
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
				ThinkPrompt:   "Both $347$ and $743$ use the exact same three digits — why is the $3$ worth so much more in $347$?",
				WorkedExample: "In $743$, the $3$ means just $3$ ones. Move it to the hundreds place and its value changes. In $347$:\n- The digit **$3$** sits in the **hundreds** place, so its value is $3 \\times 100 = 300$.\n- The digit **$4$** sits in the **tens** place, so its value is $4 \\times 10 = 40$.\n- The digit **$7$** sits in the **ones** place, so its value is $7 \\times 1 = 7$.\n\nTogether, $347 = 300 + 40 + 7$. Every $10$ ones trade for $1$ ten and every $10$ tens trade for $1$ hundred.",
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
				ThinkPrompt:   "In $4{,}382$, why is the $4$ worth $4{,}000$ while the $2$ is worth only $2$?",
				WorkedExample: "Each place to the left is worth **$10$ times** as much as the place to its right:\n- **Thousands:** digit $4$ has value $4 \\times 1{,}000 = 4{,}000$.\n- **Hundreds:** digit $3$ has value $3 \\times 100 = 300$.\n- **Tens:** digit $8$ has value $8 \\times 10 = 80$.\n- **Ones:** digit $2$ has value $2 \\times 1 = 2$.\n\nSo $4{,}382 = 4{,}000 + 300 + 80 + 2$. Always locate which place a digit sits in before finding its value.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Compare digits using the 10-times place-value rule",
				Section:     "Compare digits using the 10-times place-value rule",
				ThinkPrompt: "In 4,472, the same digit 4 appears twice side by side. How many times as great is the 4 in the thousands place as the 4 in the hundreds place?",
				Subgoals: []string{
					"Count how many place steps separate the same digit in one or two numbers",
					"Multiply by 10 for each step to the left (1 step is 10 times, 2 steps is 100 times and 3 steps is 1,000 times)",
				},
				WorkedExample: "Every single step left in a base-ten number multiplies a digit's value by **$10$**:\n- In **$4{,}472$**, the left $4$ is worth **$4{,}000$** and the right $4$ is worth **$400$**. One step left means $4{,}000$ is **$10$ times** as great as $400$.\n- In **$1{,}748$**, the $7$ is worth **$700$**. In **$7{,}352$**, the $7$ is one place farther left. Now it is worth **$7{,}000$**, **$10$ times** as much. Moving $2$ steps left (from tens to thousands) makes it **$100$ times** as great.\n- Moving $3$ steps left (from ones to thousands) makes a digit **$1{,}000$ times** as great: for example, the $5$ in $4{,}325$ ($5$) compared to the $5$ in $5{,}148$ ($5{,}000$).",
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
				ThinkPrompt:   "Try reading $3425618$ at a glance without commas — hard to spot the millions, right? Why do we group large numbers into threes from the right?",
				WorkedExample: "Commas separate each three-digit **period** so every digit's job stands out immediately. In $3{,}425{,}618$:\n- **Millions period:** $3$ means $3 \\times 1{,}000{,}000 = 3{,}000{,}000$.\n- **Thousands period:** $425$ holds $4$ hundred-thousands ($400{,}000$), $2$ ten-thousands ($20{,}000$) and $5$ thousands ($5{,}000$).\n- **Ones period:** $618$ holds $6$ hundreds ($600$), $1$ ten ($10$) and $8$ ones ($8$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Read whole millions in seven-digit numbers",
				Section: "Read whole millions in seven-digit numbers",
				Subgoals: []string{
					"Locate the millions place to the left of the thousands period",
					"Read the leading digit as the count of whole millions",
				},
				ThinkPrompt:   "In $3{,}425{,}618$, which digit tells you how many whole millions are in the number, and how many places sit to its right?",
				WorkedExample: "Start with $3{,}425{,}618$. Count the six places on the right ($425{,}618$). The $3$ just to their left tells us there are **$3$ whole millions**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Read the thousands period",
				Section: "Read the thousands period",
				Subgoals: []string{
					"Count three places from the right to skip the ones period",
					"Read the middle group as the count of thousands, including leading zeros",
				},
				ThinkPrompt:   "Which three digits form the thousands period in $3{,}425{,}618$? What does $018$ mean in $4{,}018{,}085$?",
				WorkedExample: "Skip the last three digits (the ones period). The middle three digits form the **thousands period**: $425$ in $3{,}425{,}618$ means **$425$** thousands, and $018$ in $4{,}018{,}085$ means **$18$** thousands.",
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
				ThinkPrompt:   "Between $300$ and $400$, is $342$ closer to $300$ or $400$, and which way does the exact midpoint $350$ round?",
				WorkedExample: "A ship logs $342$ crates and another logs $368$ crates. Which hundred is each closer to — and what breaks the tie right in the middle at **$350$**?\n\nBoth numbers sit between $300$ and $400$, with midpoint **$350$**:\n- $342$ lies below $350$ (only $42$ past $300$, yet $58$ below $400$), so $342$ rounds down to **$300$**.\n- $368$ lies above $350$ (only $32$ below $400$), so $368$ rounds up to **$400$**.\n- Right at the tie $350$, the rule rounds up to **$400$**.",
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
				ThinkPrompt:   "A cargo ship carries $24{,}680$ pounds of gear. Which two thousands sit on either side of $24{,}680$ — and which one is closer?",
				WorkedExample: "$24{,}680$ sits between **$24{,}000$** and **$25{,}000$**, with midpoint **$24{,}500$**. Because $24{,}680$ is above $24{,}500$ (its hundreds digit $6$ is $5$ or greater), it rounds up to **$25{,}000$**.\n\nLook at the number line in the diagram between $4{,}000$ and $5{,}000$ (midpoint **$4{,}500$**):\n- $4{,}320$ sits below $4{,}500$ in the diagram (hundreds digit $3 < 5$), so $4{,}320$ rounds down to **$4{,}000$**.\n- $4{,}680$ sits above $4{,}500$ in the diagram (hundreds digit $6 \\ge 5$), so $4{,}680$ rounds up to **$5{,}000$**.\n- Right at the midpoint $4{,}500$, the tie rule rounds up to **$5{,}000$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Round multi-digit numbers to any place up to 100,000",
				Section:     "Round multi-digit numbers to any place up to 100,000",
				ThinkPrompt: "If you round 548,260 to the nearest 10,000 instead of the nearest 1,000, which digit decides whether it rounds up or down?",
				Subgoals: []string{
					"Find the two neighboring multiples of the named place (10, 100, 1,000, 10,000 or 100,000)",
					"Check the digit directly to the right of the rounding place and replace every smaller place with 0",
				},
				WorkedExample: "The same midpoint rule works for **any** place up to $100{,}000$:\n- **Nearest $10{,}000$ ($548{,}260$):** It sits between $540{,}000$ and $550{,}000$ (midpoint $545{,}000$). Its thousands digit $8 \\ge 5$, so it rounds up to **$550{,}000$**.\n- **Nearest $100$ with carry ($49{,}962$):** It sits between $49{,}900$ and $50{,}000$ (midpoint $49{,}950$). Because $62 > 50$, rounding up rolls over into **$50{,}000$**.",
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
				ThinkPrompt:   "Before solving 61 - 28, look at the ones digits (1 and 8). Why can the answer not end with 7 in the ones place from 8 - 1?",
				WorkedExample: "In $61 - 28$, the $1$ in the ones place is too small to take away $8$. Trade a ten for $10$ ones. Now $11 - 8 = 3$ ones are left. Switching the digits would change the problem.\n\nCompare $58 - 23$ and $52 - 27$:\n- In $58 - 23$, $8 \\ge 3$, so no trade is needed: $8 - 3 = 5$ and $5 - 2 = 3$, giving **$35$**.\n- In $52 - 27$, $2 < 7$, so trade $1$ ten for $10$ ones. Now $52$ is written as **$4$ tens and $12$ ones** (still $52$!).\n- Subtract each column: $12 - 7 = 5$ ones and $4 - 2 = 2$ tens, giving **$25$**.\n\n**Check by adding back:** $25 + 27 = 52$.",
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
					"Trade across zeros one place at a time so every middle zero becomes 9",
					"Check that the traded columns still add up to the starting number",
					"Subtract each column and check by adding back",
				},
				ThinkPrompt:   "To solve $3{,}000 - 1{,}458$, rewrite $3{,}000$ as $2$ thousands, $9$ hundreds, $9$ tens and $10$ ones. Did $3{,}000$ shrink or stay equal?",
				WorkedExample: "It stayed **exact**! Trading across zeros never changes the total value. Look at the diagram for **$400 - 158$**:\n- Trade $1$ hundred for $10$ tens, then $1$ ten for $10$ ones. Now $400$ is **$3$ hundreds, $9$ tens and $10$ ones**. Check: $300 + 90 + 10 = 400$.\n- Subtract each column: $10 - 8 = 2$, $9 - 5 = 4$ and $3 - 1 = 2$. So **$400 - 158 = 242$**. Check: $242 + 158 = 400$.\n\nNow use the same chain on **$3{,}000 - 1{,}458$**:\n1. Trade $1$ thousand $\\to 10$ hundreds, $1$ hundred $\\to 10$ tens and $1$ ten $\\to 10$ ones. That gives **$2$ thousands, $9$ hundreds, $9$ tens and $10$ ones**. Check: $2{,}000 + 900 + 90 + 10 = 3{,}000$.\n2. Subtract: $10 - 8 = 2$, $9 - 5 = 4$, $9 - 4 = 5$ and $2 - 1 = 1$. The answer is **$1{,}542$**. Check: $1{,}542 + 1{,}458 = 3{,}000$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Find a missing part across zeros",
				Section: "Find a missing part across zeros",
				Subgoals: []string{
					"Subtract the known part from the starting number",
					"Verify that the two parts add back to the starting number",
				},
				ThinkPrompt:   "If $400$ minus a missing number equals $242$, should you add or subtract $400$ and $242$ to find the missing part?",
				WorkedExample: "Subtract the known part from the whole: $400 - 242 = 158$.\n\n**Check:** $242 + 158 = 400$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Subtract multi-digit numbers up to 1,000,000 across zeros",
				Section:     "Subtract multi-digit numbers up to 1,000,000 across zeros",
				ThinkPrompt: "In $502{,}400 - 168{,}735$, both the ones and tens are $0$. After trading $1$ hundred for $10$ tens and $1$ ten for $10$ ones, how many tens stay behind?",
				Subgoals: []string{
					"Trade across zeros one column at a time so each middle zero leaves 9 behind",
					"Track every reduced column carefully from ones through hundred-thousands",
					"Check every subtraction by adding the difference back to the smaller number",
				},
				WorkedExample: "Work through **$502{,}400 - 168{,}735$** from right to left:\n- **Ones & tens:** Trade $1$ hundred ($4 \\to 3$) for $10$ tens. Then trade $1$ ten ($10 \\to 9$) for $10$ ones. Ones: $10 - 5 = \\mathbf{5}$. Tens: $9 - 3 = \\mathbf{6}$.\n- **Hundreds:** $3 < 7$, so trade $1$ thousand ($2 \\to 1$) for $10$ hundreds. Hundreds: $13 - 7 = \\mathbf{6}$.\n- **Thousands & ten-thousands:** $1 < 8$ and ten-thousands is $0$. Trade $1$ hundred-thousand ($5 \\to 4$) for $10$ ten-thousands. Then trade $1$ ten-thousand ($10 \\to 9$) for $10$ thousands. Thousands: $11 - 8 = \\mathbf{3}$. Ten-thousands: $9 - 6 = \\mathbf{3}$.\n- **Hundred-thousands:** $4 - 1 = \\mathbf{3}$.\n\nAnswer: **$502{,}400 - 168{,}735 = 333{,}665$**. Check: $333{,}665 + 168{,}735 = 502{,}400$.",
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
				ThinkPrompt:   "If you want to add $9$, $8$ or $7$ and you add $10$ instead, how much too far did you jump each time?",
				WorkedExample: "Numbers like $9$, $8$ and $7$ sit just below $10$:\n- Adding $10$ instead of $9$ adds **$1$** too much ($10 - 9 = 1$).\n- Adding $10$ instead of $8$ adds **$2$** too much ($10 - 8 = 2$).\n- Adding $10$ instead of $7$ adds **$3$** too much ($10 - 7 = 3$).\n\nIn the diagram, adding $10$ instead of $9$ overshoots by $1$, so the first jump adds $+10$ from $47$ to $57$ and then steps back $1$ to $56$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Add 7, 8 or 9 by adding 10 and stepping back",
				Section: "Add 7, 8 or 9 by adding 10 and stepping back",
				Subgoals: []string{
					"Add 10 first for an easy jump",
					"Subtract the extra amount so the sum stays exact",
				},
				ThinkPrompt:   "To work out $47 + 7$, you jump to $57$. Where should you land after you fix the jump?",
				WorkedExample: "The diagram shows $47 + 9 = 56$. This time you want $47 + 7$.\n\nStart with the same jump of $10$ to $57$. The jump was $3$ too far because $10 - 7 = 3$. Step back $3$ to land on $54$.\n\nCheck: $47 + 7 = 47 + 10 - 3 = 57 - 3 = 54$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Make the quick plus-10 jump",
				Section: "Make the quick plus-10 jump",
				Subgoals: []string{
					"Add 1 ten while keeping the ones digit unchanged",
					"Regroup 10 tens into 1 hundred when starting in the 90s",
				},
				ThinkPrompt:   "When you add $10$ to $47$, the ones digit stays $7$. What happens to the tens place when you add $10$ to $90$?",
				WorkedExample: "Adding $10$ to $47$ grows the tens digit by $1$ while keeping the ones digit $7$ ($47 + 10 = 57$). What happens when you start in the 90s and add $10$ to **$90$**?\n\nBecause $90$ already has $9$ tens, adding $1$ ten makes **$10$ tens**, which regroup into **$1$ hundred**: $90 + 10 = 100$.",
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
				ThinkPrompt:   "If you know $7 + 7 = 14$, how can that one fact give you $7 + 8$ and $8 + 7$ without counting on?",
				WorkedExample: "How can knowing $7 + 7 = 14$ unlock $7 + 8$ and $8 + 7$ without counting on your fingers?\n\nBecause $8$ is just $1$ more than $7$, split $8$ into $7 + 1$:\n- Start with the double of the smaller number: $7 + 7 = 14$.\n- Add the extra $1$: $14 + 1 = 15$.\n\nSo $7 + 8 = 15$ and $8 + 7 = 15$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Compare a near double to its double",
				Section: "Compare a near double to its double",
				Subgoals: []string{
					"Check how far apart the two addends are (1 apart or 2 apart)",
					"Add that exact gap to the smaller double in either order",
				},
				ThinkPrompt:   "How much more than the double $8 + 8$ is $8 + 10$, and how does that differ from $8 + 9$?",
				WorkedExample: "What if two numbers are $2$ apart instead of $1$ apart — like $8 + 10$ versus $8 + 9$?\n\nCheck the gap between the two addends and add it to the smaller double:\n- $8 + 9$ is **$1$** more than $8 + 8 = 16$, giving **$17$**.\n- $8 + 10$ is **$2$** more than $8 + 8 = 16$, giving **$18$**.",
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
				ThinkPrompt:   "You share 24 lights equally among 6 rows. Then you arrange 24 lights with 6 in each row. What does the 4 in $24 \\div 6 = 4$ count each time?",
				WorkedExample: "Two harbor keepers both write $24 \\div 6 = 4$ in the logbook, yet one draws $6$ rows of $4$ lights and the other draws $4$ rows of $6$ lights. How can both be right?\n\n**Sharing:** We have $24$ lights shared equally among $6$ rows. How many lights are in each row?\n\nShare $24$ equally across $6$ rows: $24 \\div 6 = 4$ **lights per row**.\n\n**Check:** $6$ rows $\\times 4$ lights per row $= 24$ lights.",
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
				ThinkPrompt:   "You pack 23 lanterns into crates that hold 4 each. If you have 4 full crates and 7 lanterns left, have you filled every crate you can?",
				WorkedExample: "You pack $23$ lanterns into crates of $4$ and write \"$4$ full crates with $7$ left over.\" Why can't $7$ ever be the remainder when dividing by $4$?\n\nBecause $7$ still holds **another full crate of $4$**!\n1. Find the largest multiple of $4$ inside $23$: $5 \\times 4 = 20$ fits ($6 \\times 4 = 24$ is too big).\n2. Subtract the $20$ packed lanterns: $23 - 20 = 3$.\n\nSo $23 \\div 4$ gives $5$ full crates with **remainder $3$** (always smaller than the divisor: $3 < 4$). When asked for the remainder, enter just the leftover amount: **$3$**.",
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
				ThinkPrompt:   "Each boat seats 8 passengers. With 53 passengers, will the number of full boats tell you how many boats everyone needs? Why?",
				WorkedExample: "At Ferry Harbor tonight, $53$ passengers line up and each boat holds $8$ seats. Six illuminated boats fill up — and $5$ passengers are still standing on the dock. The captain says, \"Six boats are full, so we are ready to leave!\" Is the captain right?\n\nCheck the math first: $6 \\times 8 = 48$ passengers aboard, with $53 - 48 = 5$ still waiting.\n\nSame division, different questions:\n- **How many boats are completely full?** **$6$** full boats (the $5$ waiting passengers cannot fill another boat of $8$).\n- **How many boats do we need to take everyone home?** **$7$** boats (so the captain is NOT ready to leave everyone behind!).\n\nWhen a question asks only for **full** boats or bags, keep just the quotient (**$6$**).",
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
				ThinkPrompt:   "24 campers ride in vans that hold 6 campers each, and 25 campers ride in the same size vans. Why does one group need 4 vans while the other needs 5?",
				WorkedExample: "With $6$ seats per van, $24$ campers fill $4$ vans. For $25$ campers, the last camper needs a seat in a fifth van. That makes $5$ vans.\n\nLook back at the $53$ passengers and $8$ seats per boat ($6 \\times 8 = 48$, remainder $5$): those $5$ passengers standing on the dock still need a ride home!\n\nWhen a question asks **how many boats or boxes are needed to hold everyone**, any leftover amount needs $1$ more boat: $6 + 1 = 7$ boats. If no passengers remain (remainder $0$), no extra boat is added.",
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
				Label:       "Take out friendly chunks to find the quotient",
				Section:     "Take out friendly chunks to find the quotient",
				ThinkPrompt: "Before dividing 98 by 6, how many groups of 6 can you remove cleanly in one easy chunk? Should the quotient land under 10 or between 10 and 20?",
				Subgoals: []string{
					"Subtract an easy multiple of the divisor such as 10 groups",
					"Repeat with smaller multiples until what remains is less than the divisor",
					"Add the group counts to find the final quotient",
				},
				WorkedExample: "Take out friendly chunks of $6$ from **$98$** one piece at a time:\n1. Take **$10$** groups of $6$: $10 \\times 6 = 60$. Subtract: $98 - 60 = 38$ left.\n2. Take **$6$** more groups of $6$: $6 \\times 6 = 36$. Subtract: $38 - 36 = 2$ left.\n3. Add your partial quotients: $10 + 6 = 16$.\n\nSo $98 \\div 6$ gives **$16$** with remainder **$2$**. Check: $16 \\times 6 + 2 = 98$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find the remainder when subtracting stops",
				Section:     "Find the remainder when subtracting stops",
				ThinkPrompt: "While dividing 75 by 4, you remove 10 groups of 4 (40) and then 8 groups of 4 (32), leaving 3. Can you take out another full group of 4, or does subtracting stop there?",
				Subgoals: []string{
					"Stop subtracting once the leftover is smaller than the divisor",
					"Read that final leftover as the remainder",
				},
				WorkedExample: "In **$75 \\div 4$**, $10$ groups of $4$ make $40$ and $8$ more groups make $32$. Removing $40 + 32 = 72$ leaves **$3$**. Because $3 < 4$, no more full groups of $4$ can fit, so subtracting stops and the remainder is **$3$** (quotient $18$, remainder $3$).\n\nThe diagram shows the same rule on **$98 \\div 6$**: after removing $60$ and $36$, only **$2$** is left ($2 < 6$), so the remainder is **$2$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find what is left after removing a tens chunk",
				Section:     "Find what is left after removing a tens chunk",
				ThinkPrompt: "To start 86 ÷ 5, you take out 10 groups of 5 (50). Is 50 the amount left to divide, or what step tells you how much remains?",
				Subgoals: []string{
					"Multiply the friendly tens chunk by the divisor to see how much it removes",
					"Subtract that chunk from the starting total to find what remains to divide",
				},
				WorkedExample: "In **$86 \\div 5$**, $10$ groups of $5$ equals **$50$** — that is the amount you **removed**, not what remains! Subtract to find what is left to divide: **$86 - 50 = 36$**.\n\nIn the diagram for **$98 \\div 6$**, removing $10$ groups of $6$ ($60$) leaves **$98 - 60 = 38$** still to divide.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.div.long": {
		ConceptID:        "arith.div.long",
		Diagram:          "/diagrams/arithmetic/div-long-nightfall.svg",
		DiagramAlt:       "Place-value chunking strip for 2,418 divided by 6 showing 400 groups of 6 equals 2,400 leaving 18, 0 tens because 18 is less than 60 and 3 groups of 6 equals 18 leaving 0, giving quotient 403.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Divide a three-digit number by a one-digit number",
				Section:     "Divide a three-digit number by a one-digit number",
				ThinkPrompt: "Before dividing 536 by 4, should the quotient land near 13 or near 130? And in 428 ÷ 4, why must you keep a 0 in the tens place after removing 400?",
				Subgoals: []string{
					"Divide a three-digit number by one digit using place-value chunks and estimate how many digits the answer will have",
					"Record 0 in any place value that is too small to make a full chunk",
				},
				WorkedExample: "The diagram shows how place-value chunking solves **$2{,}418 \\div 6 = 403$** by breaking it into $400$ groups ($2{,}400$), $0$ tens and $3$ ones ($18$). Use that exact same place-value chunking on three-digit numbers:\n\n1. **All nonzero digits ($536 \\div 4$):** $100 \\times 4 = 400$, so the quotient is above $100$ (near $130$, not $13$!).\n   - Hundreds: $100$ groups of $4$ ($400$), leaving $536 - 400 = 136$.\n   - Tens: $30$ groups of $4$ ($120$), leaving $136 - 120 = 16$.\n   - Ones: $4$ groups of $4$ ($16$), leaving $0$.\n   - Combine: $100 + 30 + 4 = \\mathbf{134}$ (check: $134 \\times 4 = 536$).\n\n2. **Zero in the quotient ($428 \\div 4$):**\n   - Hundreds: $100$ groups of $4$ ($400$), leaving $28$.\n   - Tens: $28$ is smaller than $10 \\times 4 = 40$, so there are **$0$ tens**!\n   - Ones: $7$ groups of $4$ ($28$), leaving $0$.\n   - Combine: $100 + 0 + 7 = \\mathbf{107}$ (watch out: dropping the $0$ gives $17$, and $17 \\times 4 = 68$, not $428$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Divide a four-digit number by a one-digit number",
				Section:     "Divide a four-digit number by a one-digit number",
				ThinkPrompt: "Before dividing 3,216 by 4, would you expect about 80 or 800? Which two leading digits tell you how many hundreds fit?",
				Subgoals: []string{
					"Divide a four-digit number by one digit and estimate how many digits the answer will have (compare 3,216 ÷ 4 = 804 with 4,028 ÷ 4 = 1,007)",
					"Keep every interior zero in the quotient and check by multiplying back",
				},
				WorkedExample: "For **$3{,}216 \\div 4$**, read the first two digits as **$32$ hundreds**: $800 \\times 4 = 3{,}200$, so the quotient lands around **$800$**, not $80$! Only $16$ remains ($16 < 40$, so **$0$ tens**), and $4 \\times 4 = 16$, giving $800 + 0 + 4 = \\mathbf{804}$.\n\nLook at the diagram for **$2{,}418 \\div 6$**:\n- Hundreds: $400$ groups of $6$ ($2{,}400$), leaving $18$.\n- Tens: $18 < 60$, so **$0$ tens**.\n- Ones: $3$ groups of $6$ ($18$), leaving $0$.\n- Combine: $400 + 0 + 3 = \\mathbf{403}$ (check: $403 \\times 6 = 2{,}418$; dropping the $0$ gives $43 \\times 6 = 258$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve three- and four-digit division word problems",
				Section:     "Solve three- and four-digit division word problems",
				ThinkPrompt: "A ferry depot splits 1,525 life jackets equally across 5 boats. Should you multiply 1,525 × 5 or divide 1,525 ÷ 5? Estimate the quotient before computing.",
				Subgoals: []string{
					"Spot equal sharing or equal groups in the story regardless of number order",
					"Compute the exact quotient by place-value chunks and check by multiplying back",
				},
				WorkedExample: "Splitting **$1{,}525$ life jackets** equally across **$5$ boats** calls for division: **$1{,}525 \\div 5$**.\n- Estimate first: $300 \\times 5 = 1{,}500$, so each boat gets just over $300$ jackets.\n- Take out chunks: $300$ groups of $5$ ($1{,}500$) leaves $25$; $25 < 50$ gives **$0$ tens**; $5$ groups of $5$ ($25$) leaves $0$.\n- Total: $300 + 0 + 5 = \\mathbf{305}$ life jackets per boat (check: $305 \\times 5 = 1{,}525$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Divide three- and four-digit numbers with remainders",
				Section:     "Divide three- and four-digit numbers with remainders",
				ThinkPrompt: "In 1,219 ÷ 4, after taking out 1,200 (300 groups of 4), 19 remains. When dividing by 4, can the remainder ever be 4 or larger? What quotient and remainder do you expect?",
				Subgoals: []string{
					"Take out place-value chunks until what is left is smaller than the divisor",
					"Write the quotient and remainder using R and check with quotient × divisor + remainder = dividend",
				},
				WorkedExample: "Use the same place-value chunks, then keep whatever is smaller than the divisor as the **remainder**:\n\n1. **Zero in the quotient with a remainder ($1{,}219 \\div 4$):**\n   - Hundreds: $300$ groups of $4$ ($1{,}200$), leaving $19$.\n   - Tens: $19 < 40$, so **$0$ tens**.\n   - Ones: $4$ groups of $4$ ($16$), leaving **$3$** ($3 < 4$, so no more full groups fit).\n   - Combine: **$304\\text{ R }3$** (check: $304 \\times 4 + 3 = 1{,}216 + 3 = 1{,}219$).\n\n2. **Three-digit dividend with a remainder ($539 \\div 4$):** $100 \\times 4 = 400$ (leaves $139$), $30 \\times 4 = 120$ (leaves $19$), $4 \\times 4 = 16$ (leaves $3 < 4$), giving **$134\\text{ R }3$** (check: $134 \\times 4 + 3 = 539$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Batch 3: Fraction Pier
	"frac.basics.concept": {
		ConceptID:        "frac.basics.concept",
		Diagram:          "/diagrams/arithmetic/frac-concept-nightfall.svg",
		DiagramAlt:       "Top bar shows 5 equal parts with 3 shaded blue making 3/5. Bottom bar shows 5 unequal parts with 3 tiny parts shaded amber, illustrating why counting pieces alone cannot determine the fraction when parts are unequal.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Name equal parts of a whole as a fraction",
				Section: "Name equal parts of a whole as a fraction",
				Subgoals: []string{
					"Check whether the whole is split into equal-sized parts",
					"See why counting pieces alone cannot name a fraction when parts are unequal",
					"When parts are equal, count filled parts over total parts",
				},
				ThinkPrompt:   "A strip is cut into $5$ pieces and $3$ are shaded, but the pieces are different sizes. Can you be sure $\\frac{3}{5}$ of the strip is shaded?",
				WorkedExample: "A carpenter cuts a plank into $5$ pieces, paints $3$ of them and claims $\\frac{3}{5}$ of the plank is painted. What if the pieces have different sizes — can counting $3$ out of $5$ pieces alone prove it is $\\frac{3}{5}$?\n\nNo! Counting shaded pieces over total pieces only names $\\frac{3}{5}$ when every part is the **exact same size**. With unequal sizes, counting alone cannot tell whether the painted area is $\\frac{3}{5}$ (it could be much less — or even match by chance).\n\nWhen a bar is split into **$5$ equal parts** and **$3$** are filled, each piece is $\\frac{1}{5}$ of the whole, so $3$ filled pieces make **$\\frac{3}{5}$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.basics.parts": {
		ConceptID:        "frac.basics.parts",
		Diagram:          "/diagrams/arithmetic/frac-parts-nightfall.svg",
		DiagramAlt:       "The fraction 3/4 with 3 labeled as numerator (how many parts we have) and 4 labeled as denominator (equal parts in 1 whole), above a 4-part bar with 3 parts shaded.",
		DiagramMaxHeight: 340,
		KPs: []grade4LessonKP{
			{
				Label:   "Tell apart the numerator and denominator",
				Section: "Tell apart the numerator and denominator",
				Subgoals: []string{
					"Read the top number as the numerator (parts we count)",
					"Read the bottom number as the denominator (equal parts in 1 whole)",
				},
				ThinkPrompt:   "The fractions $\\frac{3}{4}$ and $\\frac{4}{3}$ use the exact same digits. Which one is less than $1$ whole, and how do you know from the top and bottom numbers?",
				WorkedExample: "Two harbor signs use the exact same digits $3$ and $4$: one reads $\\frac{3}{4}$ and the other reads $\\frac{4}{3}$. Why do they name completely different amounts?\n\nPosition tells each number's job. In $\\frac{3}{4}$:\n- **Denominator (bottom):** **$4$** names the size of each piece — $4$ equal parts make $1$ whole (and a denominator is never $0$).\n- **Numerator (top):** **$3$** counts how many of those fourths we have.\n\nSo $\\frac{3}{4}$ is $3$ parts out of $4$ equal parts (less than $1$ whole), while $\\frac{4}{3}$ is $4$ thirds (more than $1$ whole).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.basics.number_line": {
		ConceptID:        "frac.basics.number_line",
		Diagram:          "/diagrams/arithmetic/frac-number-line-nightfall.svg",
		DiagramAlt:       "Number line from 0 to 1 split into 4 equal jumps of 1/4, labeled 0, 1/4, 2/4, 3/4 and 4/4 = 1, showing 3 jumps right of 0 and 1 jump left of 1 both land on 3/4.",
		DiagramMaxHeight: 350,
		KPs: []grade4LessonKP{
			{
				Label:   "Locate a fraction between 0 and 1 on a number line",
				Section: "Locate a fraction between 0 and 1 on a number line",
				Subgoals: []string{
					"Count the equal jumps from 0 to 1 to find the denominator",
					"Count jumps right from 0 to name the point as a fraction",
					"Use 1 whole = d/d to count jumps left from 1",
				},
				ThinkPrompt:   "A trail from $0$ to $1$ is split into $4$ equal jumps. A lantern post stands **$1$ jump to the left of $1$**. Without counting up from $0$, what fraction names that spot?",
				WorkedExample: "Because $1$ whole sits at **$\\frac{4}{4}$**, stepping $1$ jump left from $1$ lands on **$\\frac{3}{4}$** — the exact same spot as stepping $3$ jumps right from $0$ ($\\frac{1}{4}, \\frac{2}{4}, \\mathbf{\\frac{3}{4}}$).\n\nBoth ways name the same address: **$\\frac{3}{4}$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.basics.equivalent": {
		ConceptID:        "frac.basics.equivalent",
		Diagram:          "/diagrams/arithmetic/frac-equivalent-nightfall.svg",
		DiagramAlt:       "Two equal-length fraction bars aligned vertically: the top bar has 2 of 3 equal parts shaded blue and the bottom bar has 4 of 6 equal parts shaded amber, ending at the same vertical line to show 2/3 equals 4/6.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Build equivalent fractions by multiplying top and bottom",
				Section: "Build equivalent fractions by multiplying top and bottom",
				Subgoals: []string{
					"Multiply or divide both numerator and denominator by the same nonzero whole number",
					"See that the shaded amount of the whole stays identical",
				},
				ThinkPrompt:   "Maya eats $\\frac{2}{3}$ of a harbor cake. Leo cuts an identical cake into $6$ equal slices and eats $\\frac{4}{6}$. Leo claims $\\frac{4}{6}$ is more cake because $4$ and $6$ are bigger numbers than $2$ and $3$. Is Leo right?",
				WorkedExample: "Look at the aligned bars: **no!** Splitting each third into $2$ smaller slices doubles the total slices ($3 \\times 2 = 6$). It also doubles the shaded slices ($2 \\times 2 = 4$). The amount of cake never changes:\n\n$$\\frac{2}{3} = \\frac{2 \\times 2}{3 \\times 2} = \\frac{4}{6}$$\n\nWhat if you only know the new denominator is $6$? Find how many pieces replace each third: $6 \\div 3 = 2$. So $2$ shaded thirds become $2 \\times 2 = 4$ shaded sixths. The amount stays the same.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.ops.compare": {
		ConceptID:        "frac.ops.compare",
		Diagram:          "/diagrams/arithmetic/frac-compare-nightfall.svg",
		DiagramAlt:       "Two equal-length bars split into twelfths: the top bar shows 2/3 equals 8/12 shaded blue and the bottom bar shows 3/4 equals 9/12 shaded mint, proving 2/3 is less than 3/4.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Compare two fractions on the same whole",
				Section: "Compare two fractions on the same whole",
				Subgoals: []string{
					"Rewrite fractions with a common denominator when part sizes differ",
					"Compare numerators once the parts are the same size",
					"Write < when the first fraction is smaller, = when equal and > when larger",
				},
				ThinkPrompt:   "Two identical bars are cut into equal pieces: one into $3$ pieces and one into $4$ pieces. You get $1$ piece. Even though $4$ is bigger than $3$, which piece is larger — $\\frac{1}{3}$ or $\\frac{1}{4}$?",
				WorkedExample: "**$\\frac{1}{3} > \\frac{1}{4}$!** More equal pieces mean each piece is smaller, so one third is larger than one fourth.\n\nLook at the two equal bars in the diagram for **$\\frac{2}{3} < \\frac{3}{4}$**. Both are $1$ piece short of a full bar. Since the missing $\\frac{1}{4}$ is smaller than the missing $\\frac{1}{3}$, $\\frac{3}{4}$ is closer to $1$ whole. Cut both bars into **twelfths** to prove it:\n- $\\frac{2}{3} = \\frac{8}{12}$ (blue) and $\\frac{3}{4} = \\frac{9}{12}$ (mint).\n- Because $8 < 9$, we know $\\frac{8}{12} < \\frac{9}{12}$. So **$\\frac{2}{3} < \\frac{3}{4}$** (by $\\frac{1}{12}$).\n- Watch for **equal fractions ($=$)** too: on the same whole, $\\frac{2}{4} = \\frac{3}{6}$ because both equal $\\frac{1}{2}$.\n\n**Shortcuts:** Check $\\frac{1}{2}$ first. If one fraction is below $\\frac{1}{2}$ and the other is above $\\frac{1}{2}$, you know right away. With the same numerator, the smaller denominator makes bigger pieces. Otherwise, cut both bars into a common denominator.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Explain fraction comparisons and check the whole",
				Section: "Explain fraction comparisons and check the whole",
				Subgoals: []string{
					"Support a <, = or > comparison with equivalent fractions, benchmarks or piece sizes",
					"Check whether two fractions refer to the same whole or known whole sizes before ordering actual amounts",
				},
				ThinkPrompt:   "One friend eats $\\frac{1}{2}$ of a $6$-inch sandwich and another eats $\\frac{1}{2}$ of a $12$-inch sandwich. Both ate $\\frac{1}{2}$, so did they eat the same length of sandwich?",
				WorkedExample: "**No!** Half of a $6$-inch sandwich is **$3$ inches**, while half of a $12$-inch sandwich is **$6$ inches**. As numbers, $\\frac{1}{2} = \\frac{1}{2}$, yet fraction symbols alone compare actual amounts only when **the wholes are the same size**.\n- **Same whole:** $\\frac{2}{4} = \\frac{3}{6}$ because both equal $\\frac{1}{2}$ (not because $2 + 1 = 3$ and $4 + 2 = 6$). Multiplying top and bottom by the same nonzero number keeps the value equal.\n- **Unknown whole sizes:** If two pizzas have unknown sizes, we **cannot tell** whether $\\frac{3}{4}$ of one is more than $\\frac{1}{2}$ of the other.\n- **Known different whole sizes:** Find each actual amount first. For example, $\\frac{1}{4}$ of a $16$-inch ribbon is $4$ inches. That is **longer** than $\\frac{1}{2}$ of a $6$-inch ribbon ($3$ inches).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.ops.benchmark": {
		ConceptID:        "frac.ops.benchmark",
		Diagram:          "/diagrams/arithmetic/frac-benchmark-nightfall.svg",
		DiagramAlt:       "Number line from 0 to 1 with benchmark 1/2 marked at the center. 3/8 lies to the left of 1/2 because 2 times 3 equals 6 is less than 8, while 5/8 lies to the right of 1/2 because 2 times 5 equals 10 is greater than 8.",
		DiagramMaxHeight: 350,
		KPs: []grade4LessonKP{
			{
				Label:   "Compare fractions against the benchmark 1/2",
				Section: "Compare fractions against the benchmark 1/2",
				Subgoals: []string{
					"Double the numerator and compare with the denominator",
					"Tell when a fraction is below 1/2, equal to 1/2 or above 1/2",
				},
				ThinkPrompt:   "Without drawing a bar, is 3/5 less than 1/2, equal to 1/2 or greater than 1/2? How does doubling 3 help you decide?",
				WorkedExample: "Can you tell whether $\\frac{3}{5}$ is more or less than $\\frac{1}{2}$ without drawing a bar or dividing?\n\nYes! Two exact halves make $1$ whole, so just **double the numerator** and compare with the denominator (works for both even and odd denominators):\n- **$\\frac{3}{8}$:** $2 \\times 3 = 6 < 8$, so $\\frac{3}{8} < \\frac{1}{2}$.\n- **$\\frac{5}{8}$:** $2 \\times 5 = 10 > 8$, so $\\frac{5}{8} > \\frac{1}{2}$.\n- **$\\frac{3}{5}$:** $2 \\times 3 = 6 > 5$, so $\\frac{3}{5} > \\frac{1}{2}$.\n- **$\\frac{4}{8}$:** $2 \\times 4 = 8$, so $\\frac{4}{8} = \\frac{1}{2}$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.add.same": {
		ConceptID:        "frac.add.same",
		Diagram:          "/diagrams/arithmetic/frac-add-same-nightfall.svg",
		DiagramAlt:       "An 8-part bar with 2 eighths shaded blue and 3 more eighths shaded amber, totaling 5 eighths out of 8 equal parts to show 2/8 plus 3/8 equals 5/8.",
		DiagramMaxHeight: 350,
		KPs: []grade4LessonKP{
			{
				Label:       "Add fractions with the same denominator",
				Section:     "Add fractions with the same denominator",
				ThinkPrompt: "You walk 2/8 of a pier and then 3/8 more. A friend adds tops and bottoms to get 5/16. Why must 5/16 be wrong — is 5/16 more or less than half the pier?",
				Subgoals: []string{
					"Add the numerators to count the total parts",
					"Keep the same denominator because the part size did not change",
				},
				WorkedExample: "Look at the 8-part bar in the diagram: $\\frac{5}{16}$ is LESS than half even though $2$ eighths $+ 3$ eighths is over half! Adding the denominators shrank every piece from eighths into tiny sixteenths.\n\nJust like $2$ apples $+ 3$ apples $= 5$ apples, $2$ eighths $+ 3$ eighths $= 5$ eighths:\n\n$$\\frac{2}{8} + \\frac{3}{8} = \\frac{2 + 3}{8} = \\frac{5}{8}$$\n\nKeep the denominator **$8$** when you add. For example, $\\frac{2}{8} + \\frac{4}{8} = \\frac{6}{8}$ (which is also equivalent to $\\frac{3}{4}$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Decompose a fraction into same-denominator parts",
				Section:     "Decompose a fraction into same-denominator parts",
				ThinkPrompt: "Earlier we saw 5/8 = 2/8 + 3/8. Can you also break 5/8 into THREE same-denominator parts (like 1/8 + 1/8 + ?), and what must the numerators add up to?",
				Subgoals: []string{
					"Break a fraction into two or more same-denominator parts whose numerators sum to the original numerator",
					"Find a missing fraction in a decomposition by subtracting the known numerators from the total numerator",
				},
				WorkedExample: "You can **decompose** (break apart) **$\\frac{5}{8}$** into eighths in more than one way. The numerators must add to $5$:\n- Two parts (shown in the diagram): **$\\frac{5}{8} = \\frac{2}{8} + \\frac{3}{8}$** (since $2 + 3 = 5$).\n- Three parts: **$\\frac{5}{8} = \\frac{1}{8} + \\frac{1}{8} + \\frac{3}{8}$** (since $1 + 1 + 3 = 5$).\n- To solve **$\\frac{7}{8} = \\frac{2}{8} + \\frac{2}{8} + \\text{?}$**, add the known numerators ($2 + 2 = 4$), then find how many more eighths reach $7$: $7 - 4 = 3$, so the missing fraction is **$\\frac{3}{8}$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve same-denominator fraction addition word problems",
				Section:     "Solve same-denominator fraction addition word problems",
				ThinkPrompt: "A trail is 7/8 mile long and you have walked 3/8 mile. Should you add 7/8 + 3/8 or find the missing part needed to reach 7/8?",
				Subgoals: []string{
					"Decide whether the story combines two parts or asks for a missing part to reach a total",
					"Add or find the missing numerator while keeping the denominator unchanged",
				},
				WorkedExample: "Read whether the story joins two parts or fills the gap to a total:\n1. **Combine two parts:** Walking $\\frac{2}{8}$ mile before lunch and $\\frac{3}{8}$ mile after lunch gives $\\frac{2}{8} + \\frac{3}{8} = \\mathbf{\\frac{5}{8}}$ mile in all.\n2. **Reach a target (missing part):** On a $\\frac{7}{8}$-mile trail after walking $\\frac{3}{8}$ mile, the remaining gap is $\\frac{7}{8} - \\frac{3}{8} = \\mathbf{\\frac{4}{8}}$ mile (also equivalent to $\\frac{1}{2}$ mile; check: $\\frac{3}{8} + \\frac{4}{8} = \\frac{7}{8}$!).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.sub.same": {
		ConceptID:        "frac.sub.same",
		Diagram:          "/diagrams/arithmetic/frac-sub-same-nightfall.svg",
		DiagramAlt:       "An 8-part bar starting with 7 eighths, removing 3 eighths marked with cross lines and leaving 4 eighths shaded blue, showing 7/8 minus 3/8 equals 4/8 equals 1/2.",
		DiagramMaxHeight: 350,
		KPs: []grade4LessonKP{
			{
				Label:       "Subtract fractions with the same denominator",
				Section:     "Subtract fractions with the same denominator",
				ThinkPrompt: "A lantern tank starts 7/8 full and burns 3/8 of a tank. If someone subtracts denominators too (8 − 8 = 0), they get 4/0. Why must the 8 stay untouched?",
				Subgoals: []string{
					"Subtract the numerators while keeping the denominator the same",
					"Check that the answer makes sense on the same-size equal parts",
				},
				WorkedExample: "Look at the 8-part bar in the diagram: the denominator $8$ names the **unit size** (eighths), not how many pieces remain. Crossing out $3$ eighths from $7$ eighths leaves $4$ eighths:\n\n$$\\frac{7}{8} - \\frac{3}{8} = \\frac{4}{8}$$\n\nYou can leave the answer as $\\frac{4}{8}$ (or note it is equivalent to $\\frac{1}{2}$ of the tank).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve same-denominator fraction subtraction word problems",
				Section:     "Solve same-denominator fraction subtraction word problems",
				ThinkPrompt: "Ribbon A is 3/8 yard long and Ribbon B is 7/8 yard long. Which ribbon is longer, and how do you find how much longer it is?",
				Subgoals: []string{
					"Find the starting or larger fraction before subtracting",
					"Subtract the numerators and keep the denominator the same",
				},
				WorkedExample: "Both take-away and comparison stories use subtraction on the same whole:\n1. **Take away:** Starting with $\\frac{7}{8}$ tank and burning $\\frac{3}{8}$ tank leaves $\\frac{7}{8} - \\frac{3}{8} = \\mathbf{\\frac{4}{8}}$ tank (also equivalent to $\\frac{1}{2}$).\n2. **Compare two lengths:** Between $\\frac{3}{8}$ yard and $\\frac{7}{8}$ yard, put the **larger** fraction first: $\\frac{7}{8} - \\frac{3}{8} = \\mathbf{\\frac{4}{8}}$ yard longer.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.mixed.convert": {
		ConceptID:        "frac.mixed.convert",
		Diagram:          "/diagrams/arithmetic/frac-mixed-convert-nightfall.svg",
		DiagramAlt:       "Three 4-part bars showing 2 whole bars (8 fourths) shaded blue and 3 fourths shaded amber for 11 fourths total, with side-by-side conversion steps between 2 3/4 and 11/4.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Convert mixed numbers to improper fractions",
				Section: "Convert mixed numbers to improper fractions",
				Subgoals: []string{
					"Turn each whole unit into equal parts matching the denominator",
					"Add the remaining fractional parts to write one improper fraction",
				},
				ThinkPrompt:   "Each whole pie has 4 fourths. How many fourths are in $2\\frac{3}{4}$ pies?",
				WorkedExample: "One harbor baker logs **$2\\frac{3}{4}$** pies and another logs **$\\frac{11}{4}$** pies. Did one of them miscount?\n\nNo — they counted the exact same pies! Each whole pie equals $\\frac{4}{4}$, so $2$ whole pies hold $2 \\times 4 = 8$ fourths. Add the $3$ extra fourths to get $8 + 3 = 11$ fourths: **$2\\frac{3}{4} = \\frac{11}{4}$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Convert improper fractions to mixed numbers",
				Section: "Convert improper fractions to mixed numbers",
				Subgoals: []string{
					"Divide the numerator by the denominator to find the whole units",
					"Write the leftover parts over the original denominator as a proper fraction",
				},
				ThinkPrompt:   "If you have $\\frac{17}{5}$ pies, how many whole pies can you make? How many fifths will be left?",
				WorkedExample: "Now reverse the conversion on a new baker's log: how many whole pies and leftover fifths are inside **$\\frac{17}{5}$**?\n\nDivide the $17$ fifths into groups of $5$ (since $\\frac{5}{5} = 1$ whole pie). You get $3$ whole pies ($3 \\times 5 = 15$ fifths) with remainder $2$ fifths, so **$\\frac{17}{5} = 3\\frac{2}{5}$** (typed `3 2/5`).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.mult.whole": {
		ConceptID:        "frac.mult.whole",
		Diagram:          "/diagrams/arithmetic/frac-mult-whole-nightfall.svg",
		DiagramAlt:       "Three separate groups of 2 fifths shown above two 5-part bars combining them into 5/5 (1 whole) plus 1/5 to make 6/5.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:       "See a fraction as a multiple of a unit fraction",
				Section:     "See a fraction as a multiple of a unit fraction",
				ThinkPrompt: "How many 1/8 pieces does it take to build 5/8, and how could you write 5/8 as a multiplication expression using 1/8?",
				Subgoals: []string{
					"Write a fraction as equal copies of its unit fraction",
					"Multiply a unit fraction by a whole number while keeping the denominator",
				},
				WorkedExample: "Every fraction counts equal copies of a **unit fraction**:\n- **$\\frac{5}{8} = 5 \\times \\frac{1}{8}$** (five copies of $\\frac{1}{8}$).\n- Multiplying a unit fraction by a whole number counts how many unit pieces you have: **$5 \\times \\frac{1}{8} = \\frac{5}{8}$** and **$4 \\times \\frac{1}{2} = \\frac{4}{2} = 2$**.\n\nIn the next section, the diagram combines $3$ groups of $2$ fifths ($3 \\times \\frac{2}{5} = \\frac{6}{5}$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Multiply any fraction by a whole number",
				Section:     "Multiply any fraction by a whole number",
				ThinkPrompt: "Three ferry lamps each hold 2/5 cup of oil. Will three lamps need more than 1 full cup, and why does 3 × 2/5 stay in fifths instead of fifteenths?",
				Subgoals: []string{
					"Multiply the whole number by the numerator and keep the denominator unchanged",
					"Write equivalent improper fractions, mixed numbers or whole numbers cleanly",
				},
				WorkedExample: "If someone multiplies both top and bottom of $\\frac{2}{5}$ by $3$, they get $\\frac{6}{15}$, which equals $\\frac{2}{5}$ again. Multiplying by $3$ cannot leave you with the oil from just one lamp! Look at the diagram for **$3 \\times \\frac{2}{5}$**:\n\n$$3 \\times \\frac{2}{5} = \\frac{2}{5} + \\frac{2}{5} + \\frac{2}{5} = \\frac{3 \\times 2}{5} = \\frac{6}{5} = 1\\frac{1}{5}$$\n\nMultiply only the numerator by the whole number and keep denominator $5$ (order does not change the product: $\\frac{2}{5} \\times 3 = \\frac{6}{5}$). When it divides evenly, write a whole number: **$6 \\times \\frac{2}{3} = \\frac{12}{3} = 4$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve fraction-by-whole word problems",
				Section:     "Solve fraction-by-whole word problems",
				ThinkPrompt: "A baker makes 4 batches of muffins using 2/3 cup of oats per batch. Will 4 batches take more or less than 2 full cups?",
				Subgoals: []string{
					"Spot equal fractional groups in a story regardless of number order",
					"Multiply the number of groups by the numerator, keep the denominator and check reasonableness",
				},
				WorkedExample: "Four equal batches of **$\\frac{2}{3}$ cup** mean **$4 \\times \\frac{2}{3}$**:\n- **Estimate first:** Each batch is more than $\\frac{1}{2}$ cup, so $4$ batches must be **more than $2$ cups**.\n- **Compute:** $4 \\times \\frac{2}{3} = \\frac{4 \\times 2}{3} = \\mathbf{\\frac{8}{3}}$ cups (or **$2\\frac{2}{3}$ cups** — right above $2$ cups!).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.mixed.add": {
		ConceptID:        "frac.mixed.add",
		Diagram:          "/diagrams/arithmetic/frac-mixed-add-nightfall.svg",
		DiagramAlt:       "Three whole bars plus 3 fifths and 4 fifths make 7 fifths. Trading 5 fifths into 1 extra whole leaves 2 fifths, giving 4 and 2 fifths.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Add mixed numbers without regrouping",
				Section:     "Add mixed numbers without regrouping",
				ThinkPrompt: "Before adding 1 2/8 + 2 3/8, will the fraction parts stay under 1 whole, and why does the denominator stay 8 instead of becoming 16?",
				Subgoals: []string{
					"Add the whole numbers together and add the like-denominator numerators together",
					"Keep the denominator unchanged because the size of each equal piece stays the same",
				},
				WorkedExample: "Add **$1\\frac{2}{8} + 2\\frac{3}{8}$** by combining matching parts:\n- Wholes: $1 + 2 = 3$\n- Eighths: $\\frac{2}{8} + \\frac{3}{8} = \\frac{5}{8}$ (both count eighths, so the denominator stays **$8$**, never $8 + 8 = 16$!)\n\nBecause $\\frac{5}{8} < 1$, no regrouping is needed: **$1\\frac{2}{8} + 2\\frac{3}{8} = 3\\frac{5}{8}$** (typed `3 5/8`).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Add mixed numbers by regrouping fractions into a whole",
				Section:     "Add mixed numbers by regrouping fractions into a whole",
				ThinkPrompt: "Before adding 1 5/6 + 2 4/6, will the sum be under 4 or over 4? How do the two fraction parts tell you?",
				Subgoals: []string{
					"Notice when the fraction sum reaches or passes 1 whole",
					"Trade one full denominator of pieces into 1 extra whole and keep the leftover fraction",
				},
				WorkedExample: "For **$1\\frac{5}{6} + 2\\frac{4}{6}$**, wholes give $1 + 2 = 3$, and the sixths give $\\frac{5}{6} + \\frac{4}{6} = \\frac{9}{6}$ — more than $1$ whole! Trading $\\frac{6}{6} = 1$ whole puts the sum **over $4$**: $3 + 1\\frac{3}{6} = \\mathbf{4\\frac{3}{6}}$ (or simplified $4\\frac{1}{2}$).\n\n**Another example in fifths.** In the diagram, $2\\frac{3}{5} + 1\\frac{4}{5}$ gives $3$ wholes and $\\frac{7}{5}$. Trade $\\frac{5}{5}$ for a whole to get **$4\\frac{2}{5}$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"frac.mixed.sub": {
		ConceptID:        "frac.mixed.sub",
		Diagram:          "/diagrams/arithmetic/frac-mixed-sub-nightfall.svg",
		DiagramAlt:       "Four and 1 fifth trades 1 whole into 5 fifths to become 3 and 6 fifths. Subtracting 1 and 3 fifths leaves 2 and 3 fifths.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Subtract mixed numbers without trading a whole",
				Section:     "Subtract mixed numbers without trading a whole",
				ThinkPrompt: "Before subtracting 4 5/6 − 1 2/6, do you already have enough sixths to take away 2/6 without breaking open a whole?",
				Subgoals: []string{
					"Compare the two fraction parts first to decide whether you have enough pieces",
					"Subtract the wholes and subtract the like-denominator numerators",
				},
				WorkedExample: "Check the fraction parts of **$4\\frac{5}{6} - 1\\frac{2}{6}$** first: since $\\frac{5}{6} \\ge \\frac{2}{6}$, you already have enough sixths!\n- Wholes: $4 - 1 = 3$\n- Sixths: $\\frac{5}{6} - \\frac{2}{6} = \\frac{3}{6}$\n\nTogether that leaves **$3\\frac{3}{6}$** (or simplified **$3\\frac{1}{2}$**). If both fraction parts match (like $4\\frac{3}{5} - 1\\frac{3}{5}$), the fractions cancel to $0$, leaving just the whole number **$3$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Subtract mixed numbers by trading 1 whole into equal parts",
				Section:     "Subtract mixed numbers by trading 1 whole into equal parts",
				ThinkPrompt: "In 5 2/8 − 1 5/8, can you take 5/8 from 2/8 right away? If you trade 1 whole into eighths, how many eighths do you have before subtracting?",
				Subgoals: []string{
					"Trade one whole for as many equal pieces as the denominator tells you (for tenths, 10 tenths) when the first fraction is smaller",
					"Reduce the whole number by 1, then subtract both the wholes and the fraction parts",
				},
				WorkedExample: "In **$5\\frac{2}{8} - 1\\frac{5}{8}$**, you cannot take $\\frac{5}{8}$ from $\\frac{2}{8}$ right away. Trade **$1$ whole $= \\frac{8}{8}$** from $5$ wholes:\n- $5\\frac{2}{8} = 4 + \\frac{8}{8} + \\frac{2}{8} = 4 + \\frac{10}{8}$ (now you have **$10$ eighths**!)\n- Subtract: $(4 - 1) = 3$ wholes and $\\frac{10}{8} - \\frac{5}{8} = \\frac{5}{8}$, giving **$3\\frac{5}{8}$**.\n\n**Another example in fifths.** In the diagram, $4\\frac{1}{5} - 1\\frac{3}{5}$ needs a trade. Rewrite the first number as $3 + \\frac{6}{5}$, then subtract to get **$2\\frac{3}{5}$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.dec.intro": {
		ConceptID:        "arith.dec.intro",
		Diagram:          "/diagrams/arithmetic/dec-intro-nightfall.svg",
		DiagramAlt:       "Two full 10-part bars shaded blue representing 2 ones plus 3 tenths shaded amber in a third 10-part bar, paired with a place-value chart showing 2.3 equals 2 3/10.",
		DiagramMaxHeight: 360,
		KPs: []grade4LessonKP{
			{
				Label:   "Connect decimals and fractions in both directions",
				Section: "Connect decimals and fractions in both directions",
				Subgoals: []string{
					"Read the first place after the decimal point as tenths (1/10) and the second as hundredths (1/100)",
					"Convert both ways between decimals (such as 0.07 or 2.3) and fractions or mixed numbers (7/100 or 2 3/10)",
					"Keep placeholder zeros so 7/100 becomes 0.07 rather than 0.7",
				},
				ThinkPrompt:   "Compare 0.1 and 0.01. How does the zero just after the decimal point change the value of the 1?",
				WorkedExample: "A rain gauge at the pier reads **$2.3$** inches. Each place to the right of the decimal point splits the unit into $10$ smaller equal parts:\n- **$0.1 = \\frac{1}{10}$** (one tenth) and **$0.01 = \\frac{1}{100}$** (one hundredth).\n- **Decimal to fraction or mixed number:** $0.43 = \\frac{43}{100}$, $0.07 = \\frac{7}{100}$, $2.3 = 2\\frac{3}{10}$ and $2.37 = 2\\frac{37}{100}$.\n- **Fraction or mixed number to decimal:** $\\frac{7}{100} = 0.07$ ($0$ tenths and $7$ hundredths), $\\frac{3}{10} = 0.3$ and $2\\frac{7}{100} = 2.07$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Locate decimals on a number line and rename tenths as hundredths",
				Section: "Locate decimals on a number line and rename tenths as hundredths",
				Subgoals: []string{
					"Find a decimal on a number line divided into 10 equal tenths or 10 equal hundredths steps",
					"Explain why 0.6 equals 0.60 because 6 tenths equal 60 hundredths",
				},
				ThinkPrompt:   "On a number line zoomed in between 0.6 and 0.7 with 10 equal steps, what decimal sits halfway at step 5?",
				WorkedExample: "Zooming in on a number line shows how tenths and hundredths fit together:\n- Between $0$ and $1$, $10$ equal steps mark tenths: step $7$ is **$0.7$** ($\\frac{7}{10}$).\n- Between $0.6$ ($0.60$) and $0.7$ ($0.70$), $10$ equal steps mark hundredths: step $5$ past $0.6$ is **$0.65$**.\n- Because each tenth holds $10$ hundredths, **$0.6 = \\frac{6}{10} = \\frac{60}{100} = 0.60$** ($60$ hundredths).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.dec.compare": {
		ConceptID:        "arith.dec.compare",
		Diagram:          "/diagrams/arithmetic/dec-compare-nightfall.svg",
		DiagramAlt:       "Two 10-by-10 hundredths grids side by side: the left grid shades 40 hundredths (0.4 = 0.40) in blue and the right grid shades 38 hundredths (0.38) in amber, showing 0.40 is greater than 0.38 by 2 hundredths.",
		DiagramMaxHeight: 380,
		KPs: []grade4LessonKP{
			{
				Label:   "Compare decimals using hundredths",
				Section: "Compare decimals using hundredths",
				Subgoals: []string{
					"Write tenths as equivalent hundredths (for example, 0.4 = 0.40)",
					"Compare the counts of hundredths instead of counting digits",
					"Choose >, < or = honestly in either order",
				},
				ThinkPrompt:   "Which timer shows more time, 0.4 seconds or 0.38 seconds? Think about how many hundredths each decimal holds.",
				WorkedExample: "Two harbor timers read **$0.4$** seconds and **$0.38$** seconds. Because $38$ looks bigger than $4$, is $0.38$ larger than $0.4$?\n\nLook at the two $10 \\times 10$ hundredths grids — **no!**\n- $0.4$ is $4$ full tenths columns, which equals **$40$ hundredths** ($0.40$).\n- $0.38$ is **$38$ hundredths**.\n\nSo **$0.4 > 0.38$** (and in reversed order, **$0.38 < 0.4$**). Always compare matching place values, never the number of digits.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Watch zero tenths and trailing zeros",
				Section: "Watch zero tenths and trailing zeros",
				Subgoals: []string{
					"Tell apart 0.07 (7 hundredths) and 0.7 (70 hundredths)",
					"See why decimals like 0.5 and 0.50 name the same amount",
				},
				ThinkPrompt:   "Compare 0.07, 0.7 and 0.70. Which two are equal? Which one is only a tenth as much?",
				WorkedExample: "Compare **$0.07$** and **$0.7$** — why does one zero in front of the $7$ change the value tenfold?\n- $0.07$ has $0$ tenths and $7$ hundredths (**$7$ hundredths**).\n- $0.7 = 0.70$ has $7$ tenths (**$70$ hundredths**).\n\nSo **$0.07 < 0.7$**. By contrast, a trailing zero after the decimal point keeps the value identical: **$0.5 = 0.50$** (both equal $50$ hundredths).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Compare place by place from left to right",
				Section: "Compare place by place from left to right",
				Subgoals: []string{
					"Compare ones first, then tenths, then hundredths",
					"Rewrite matching decimal places to verify >, < or =",
				},
				ThinkPrompt:   "Which is greater, 2.9 or 3.01? Which place lets you decide right away?",
				WorkedExample: "Compare **$2.9$** and **$3.01$** first, then **$2.4$** and **$2.39$** without guessing from decimal length:\n1. **Ones first:** In **$2.9$ vs $3.01$**, $2$ ones is less than $3$ ones, so **$2.9 < 3.01$** right away (even though $90 > 01$!).\n2. **When ones tie ($2.4$ vs $2.39$):** Compare tenths and hundredths — $2.4$ has $40$ hundredths while $2.39$ has $39$ hundredths, so **$2.4 > 2.39$**.\n3. **Trailing zeros:** **$1.8 = 1.80$** (both equal $1$ and $80$ hundredths).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Batch 4: Geometry Dock (Star Compass and Surveyor's Trail)
	"geo.basic.points_lines": {
		ConceptID:        "geo.basic.points_lines",
		Diagram:          "/diagrams/arithmetic/geo-points-lines-nightfall.svg",
		DiagramAlt:       "Four top cards show point A as a single dot, segment AB with two endpoints, ray AB with one endpoint and one arrow plus line AB with arrows both ways. Two bottom cards show parallel lines keeping the same gap and perpendicular lines crossing at a 90 degree corner.",
		DiagramMaxHeight: 390,
		KPs: []grade4LessonKP{
			{
				Label:       "Tell points, segments, rays and lines apart",
				Section:     "Tell points, segments, rays and lines apart",
				ThinkPrompt: "A stretched jump rope ends at two handles, while a flashlight beam starts at the bulb and shines straight outward. How do their endpoints differ?",
				Subgoals: []string{
					"Count endpoints: 2 for a segment, 1 for a ray and 0 for a line",
					"Match real-world edges and beams to points, segments, rays and lines",
				},
				WorkedExample: "A stretched dock rope is tied between cleat $P$ and cleat $Q$, while a compass heading starts at pier marker $K$ and points straight due east across the open sea forever. Do both match the same geometric figure?\n\nCount the endpoints:\n- **Point:** a single named position with no size.\n- **Line segment:** **$2$ endpoints** and a fixed length you can measure (like a tight rope between two cleats).\n- **Ray:** **$1$ endpoint**, continuing straight forever in one direction (like a compass heading from one marker).\n- **Line:** **$0$ endpoints**, continuing straight forever in both directions (arrows on both ends).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Tell parallel, perpendicular and intersecting lines apart",
				Section:     "Tell parallel, perpendicular and intersecting lines apart",
				ThinkPrompt: "Two straight lines cross like an X at 50 degrees instead of a square corner. Are they perpendicular, or just intersecting?",
				Subgoals: []string{
					"Spot parallel lines that keep the exact same gap forever",
					"Spot perpendicular lines that cross at an exact 90-degree corner",
					"Tell apart intersecting lines (like 50 degrees) from perpendicular lines (exact 90-degree square corners)",
				},
				WorkedExample: "Two drawn cables never touch inside a small map window, while two map guidelines cross like an X at $50^\\circ$. Are the cables automatically parallel and the guidelines perpendicular?\n\nThe map ends too soon to tell if the cables stay the same distance apart. Check the diagram for these clues.\n- **Parallel lines** stay the exact same distance apart forever, even when extended past the diagram.\n- **Perpendicular lines** cross at an exact **$90^\\circ$ square corner**. Crossing at $50^\\circ$ makes intersecting lines, not perpendicular lines.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.basic.angles": {
		ConceptID:        "geo.basic.angles",
		Diagram:          "/diagrams/arithmetic/geo-angles-nightfall.svg",
		DiagramAlt:       "Four angle cards compare turns to a 90 degree square corner: acute 45 degrees is smaller than 90, right 90 degrees is an exact square corner, obtuse 130 degrees opens wider than 90 and less than 180 and straight 180 degrees forms a flat half turn.",
		DiagramMaxHeight: 390,
		KPs: []grade4LessonKP{
			{
				Label:       "Classify angles by comparing to 90 and 180 degrees",
				Section:     "Classify angles by comparing to 90 and 180 degrees",
				ThinkPrompt: "An angle measures 130 degrees. Is it narrower or wider than a square corner? What kind of angle is it?",
				Subgoals: []string{
					"Use 90 degrees (right) and 180 degrees (straight) as exact benchmarks",
					"Classify turns close to 90 or 180 degrees without guessing from appearance",
				},
				WorkedExample: "A ship's compass turns from North partway toward South. How can you classify any turn accurately without guessing by eye?\n\nCompare every turn against two exact landmarks (quarter turn and half turn):\n- **Acute:** strictly between $0^\\circ$ and $90^\\circ$ (like $45^\\circ$).\n- **Right:** exactly **$90^\\circ$** (a quarter turn, marked with a square corner).\n- **Obtuse:** strictly between $90^\\circ$ and $180^\\circ$ (like $130^\\circ$).\n- **Straight:** exactly **$180^\\circ$** (a half turn forming a straight line).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Separate angle turn from drawn arm length",
				Section:     "Separate angle turn from drawn arm length",
				ThinkPrompt: "If you draw the two arms of a 45-degree angle twice as long without turning them, does the angle stay 45 degrees or double to 90 degrees?",
				Subgoals: []string{
					"See an angle as the amount of turn, never how long its arms are drawn",
					"See that drawing longer or shorter arms without turning keeps the angle the same",
				},
				WorkedExample: "Suppose two $45^\\circ$ angles sit side by side. You draw the second angle's arms twice as long without turning them. Did the angle grow to $90^\\circ$?\n\n**No!** A ray goes on forever. An angle measures only the **amount of turn** between its two rays, never how long the drawn lines look. Longer or shorter arms keep the angle at **$45^\\circ$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Connect degrees to fractions of a 360-degree circle",
				Section:     "Connect degrees to fractions of a 360-degree circle",
				ThinkPrompt: "A full circle is split into 360 tiny one-degree turns. How can finding 1/12 of 360 first help you find how many degrees are in 5/12 of a circle?",
				Subgoals: []string{
					"Know that a 1-degree angle is 1/360 of a full circle",
					"Find a unit fraction of 360 degrees by dividing, then multiply by the numerator for non-unit fractions",
					"Convert degree turns back into fractions of a full 360-degree circle",
				},
				WorkedExample: "A full circle holds **$360$** equal one-degree turns, so **$1^\\circ$** is **$\\frac{1}{360}$** of a full turn:\n- **Unit fraction to degrees:** $\\frac{1}{6}$ of a full circle is $360 \\div 6 = \\mathbf{60^\\circ}$.\n- **Non-unit fraction ($\\frac{5}{12}$ of a circle):** Use two steps:\n  1. Find one twelfth ($\\frac{1}{12}$): $360 \\div 12 = \\mathbf{30^\\circ}$.\n  2. Multiply by $5$: $5 \\times 30^\\circ = \\mathbf{150^\\circ}$.\n- **Degrees back to a fraction:** $60$ one-degree turns is $\\frac{60}{360} = \\mathbf{\\frac{1}{6}}$ of a circle. And $150$ one-degree turns is $150 \\div 30 = 5$ twelfths, or **$\\frac{5}{12}$** of a circle.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.basic.angle_measure": {
		ConceptID:        "geo.basic.angle_measure",
		Diagram:          "/diagrams/arithmetic/geo-angle-measure-nightfall.svg",
		DiagramAlt:       "Top panel shows a protractor with one ray at 20 degrees and the other at 75 degrees for a 55 degree turn (75 minus 20). Bottom panel shows a 90 degree corner split into 35 degrees and 55 degrees.",
		DiagramMaxHeight: 410,
		KPs: []grade4LessonKP{
			{
				Label:       "Measure and sketch angles on a protractor",
				Section:     "Measure and sketch angles on a protractor",
				ThinkPrompt: "One ray points to 20 degrees and the other to 75 degrees on the same scale. Is the angle 75 degrees or smaller? Why?",
				Subgoals: []string{
					"Align 0 degrees with one ray or subtract the smaller scale mark from the larger mark on the same scale",
					"When sketching an angle from 0 degrees, check whether the target is acute (less than 90 degrees) or obtuse (greater than 90 degrees) so you read the right side of the scale",
				},
				WorkedExample: "Look at the protractor in the diagram. One ray points to **$20^\\circ$** and the other points to **$75^\\circ$** on the same scale. Is this angle $75^\\circ$?\n\nNo! Reading $75^\\circ$ directly only works when the first ray starts at $0^\\circ$. Subtract the smaller mark from the larger mark on the same scale:\n\n$$75^\\circ - 20^\\circ = 55^\\circ$$\n\nTo **sketch** an angle from $0^\\circ$, follow that scale to the target tick. Check whether the angle should be acute ($< 90^\\circ$) or obtuse ($> 90^\\circ$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Combine side-by-side non-overlapping angles",
				Section:     "Combine side-by-side non-overlapping angles",
				ThinkPrompt: "A ray turns 38 degrees, then 27 degrees farther in the same direction. How far does it turn in all?",
				Subgoals: []string{
					"Add non-overlapping adjacent angle parts to find the total turn",
					"Check that the combined turn is larger than either individual part",
				},
				WorkedExample: "The bottom picture in the diagram shows two parts of a turn. They meet at one corner and do not overlap.\n\nUse the same idea with new angles. First turn $38^\\circ$. Then turn another $27^\\circ$ in the same direction. Add the two turns:\n\n$$38^\\circ + 27^\\circ = 65^\\circ$$\n\nThe whole turn is larger than either part.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find a missing angle part by subtracting",
				Section:     "Find a missing angle part by subtracting",
				ThinkPrompt: "A ray splits a 90-degree corner. One part measures 32 degrees. How big is the other part?",
				Subgoals: []string{
					"Find the whole angle (90 degrees, 180 degrees or a given total)",
					"Subtract the known part from the whole angle to find the missing part",
				},
				WorkedExample: "The diagram shows a right angle split into two parts. This time, one part is $32^\\circ$. Both parts must fit inside the same $90^\\circ$ corner.\n\nSubtract the part you know from the whole:\n\n$$90^\\circ - 32^\\circ = 58^\\circ$$\n\nCheck: $32^\\circ + 58^\\circ = 90^\\circ$. You can subtract a known part from a $180^\\circ$ straight angle in the same way.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.triangle.types": {
		ConceptID:        "geo.triangle.types",
		Diagram:          "/diagrams/arithmetic/geo-triangle-types-nightfall.svg",
		DiagramAlt:       "Top row shows an asymmetric acute triangle drawn to 65, 55 and 60 degrees, a rotated right triangle with a 90 degree box at the top and an obtuse triangle drawn to 120 degrees. Bottom row shows equilateral (3 ticks), isosceles (2 ticks) and scalene (sides 4, 6 and 7) triangles.",
		DiagramMaxHeight: 400,
		KPs: []grade4LessonKP{
			{
				Label:       "Classify triangles by angles and by side lengths",
				Section:     "Classify triangles by angles and by side lengths",
				ThinkPrompt: "If you turn a right triangle so its 90-degree square corner points straight up like a roof peak, is it still a right triangle?",
				Subgoals: []string{
					"Spot a right triangle by its one 90-degree corner even when rotated",
					"Tell apart acute (all three < 90), right (one = 90) and obtuse (one > 90) triangles",
					"Classify sides as equilateral (3 equal), isosceles (at least 2 equal) or scalene (0 equal)",
				},
				WorkedExample: "Turn a right triangle so its $90^\\circ$ square corner points straight up like a roof peak. Is it still a right triangle?\n\n**Yes!** Rotating a triangle never changes its angles or side lengths. Every triangle earns two independent names:\n- **By angles:** **Acute** if all three angles are $< 90^\\circ$ (like $89^\\circ, 51^\\circ, 40^\\circ$); **Right** if one angle is exactly $90^\\circ$; **Obtuse** if one angle is $> 90^\\circ$ (like $120^\\circ, 35^\\circ, 25^\\circ$). A triangle can have at most one right or obtuse angle.\n- **By sides:** **Equilateral** ($3$ equal sides), **Isosceles** (at least $2$ equal sides, like $5, 5, 8$) or **Scalene** ($0$ equal sides, like $4, 6, 7$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.quad.types": {
		ConceptID:        "geo.quad.types",
		Diagram:          "/diagrams/arithmetic/geo-quad-types-nightfall.svg",
		DiagramAlt:       "Five quadrilaterals with geometric markings: trapezoid with one parallel pair, parallelogram with two parallel pairs, rectangle with four right angles, rhombus with four equal sides and square with both four equal sides and four right angles.",
		DiagramMaxHeight: 410,
		KPs: []grade4LessonKP{
			{
				Label:       "Name quadrilaterals by sides, parallel pairs and right angles",
				Section:     "Name quadrilaterals by sides, parallel pairs and right angles",
				ThinkPrompt: "A harbor plaque has 4 equal sides. Is it automatically a square, or could it be a rhombus with slanted corners?",
				Subgoals: []string{
					"Check parallel pairs, right-angle corners and equal side lengths",
					"Remember that turning a shape never changes its name",
				},
				WorkedExample: "A harbor plaque has $4$ equal sides. Is it automatically a square — or could it be a rhombus with slanted corners?\n\nCheck the side lengths, parallel pairs and corner angles, never the tilt:\n- **Trapezoid:** in our tasks, a quadrilateral with **exactly one** pair of parallel sides (two parallel pairs earn the more specific name parallelogram).\n- **Parallelogram:** **2 pairs** of parallel sides.\n- **Rectangle:** **4 right ($90^\\circ$) angles** (and 2 pairs of parallel equal opposite sides).\n- **Rhombus:** **4 equal sides** (and 2 pairs of parallel sides; corners may slant).\n- **Square:** **4 equal sides AND 4 right angles** (turning a shape onto a corner never changes its angles or side lengths).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Compare shared traits in the quadrilateral family",
				Section:     "Compare shared traits in the quadrilateral family",
				ThinkPrompt: "Every rectangle has two pairs of parallel opposite sides. Does that mean every parallelogram is also a rectangle, or only the other way around?",
				Subgoals: []string{
					"Test whether one shape meets every requirement of a broader family",
					"Tell apart what is always true from what is only sometimes true",
				},
				WorkedExample: "Every rectangle has two pairs of parallel opposite sides. Does that mean every parallelogram is also a rectangle, or only the other way around?\n\nUse the diagram and the **rule checklist and counterexample** test:\n- **Always true:** Every **rectangle** meets every requirement of a parallelogram ($2$ pairs of parallel opposite sides), so every rectangle belongs inside the parallelogram family.\n- **Counterexample:** A slanted $7\\text{ m}$ by $3\\text{ m}$ parallelogram with $70^\\circ$ and $110^\\circ$ corners has two parallel pairs yet no $90^\\circ$ corners, so **not every parallelogram is a rectangle**.\n\nUse that same checklist for any pair of families: check whether the first shape satisfies EVERY rule of the second family, or try to sketch a counterexample.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.quad.perimeter": {
		ConceptID:        "geo.quad.perimeter",
		Diagram:          "/diagrams/arithmetic/geo-quad-perimeter-nightfall.svg",
		DiagramAlt:       "Top panel shows an 8 by 5 meter rectangle with glowing outside rim totaling 26 meters. Bottom panel solves a missing width when perimeter is 30 meters and length is 9 meters by subtracting both 9 meter lengths (18) and dividing 12 by 2 for 6 meters.",
		DiagramMaxHeight: 390,
		KPs: []grade4LessonKP{
			{
				Label:   "Find perimeter and missing sides by walking all edges",
				Section: "Find perimeter and missing sides by walking all edges",
				Subgoals: []string{
					"Add every outside side of a rectangle, square or polygon",
					"Use 4 times the side for a square and 2 times (length + width) for a rectangle",
					"Find a missing width by subtracting both lengths from the perimeter, then dividing by 2",
				},
				ThinkPrompt:   "A garden has a perimeter of 30 m and a length of 9 m. Why would subtracting 9 m just once give too large a width?",
				WorkedExample: "A rectangular garden has a perimeter of **$30\\text{ m}$** and a length of **$9\\text{ m}$**. Why isn't the width $30 - 9 = 21\\text{ m}$?\n\nBecause perimeter walks **all four outside edges** — a rectangle has **two** lengths and **two** widths!\n- **Finding perimeter ($8\\text{ m}$ by $5\\text{ m}$):** $8 + 5 + 8 + 5 = 2 \\times (8 + 5) = \\mathbf{26\\text{ m}}$. For a square of side $7\\text{ ft}$, all $4$ sides are equal: $4 \\times 7 = \\mathbf{28\\text{ ft}}$.\n- **Finding a missing width ($P = 30\\text{ m}$, $L = 9\\text{ m}$):** Take away **both** lengths ($9 + 9 = 18\\text{ m}$), leaving $30 - 18 = 12\\text{ m}$ for the two equal widths. Divide by $2$: **$12 \\div 2 = 6\\text{ m}$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.quad.area": {
		ConceptID:        "geo.quad.area",
		Diagram:          "/diagrams/arithmetic/geo-quad-area-nightfall.svg",
		DiagramAlt:       "Top panel shows a 6 by 4 tiled rectangle holding 24 square meters. Bottom panel contrasts a 4 by 4 square (perimeter 16 m, area 16 sq m) and a 6 by 2 rectangle (same perimeter 16 m, smaller area 12 sq m).",
		DiagramMaxHeight: 400,
		KPs: []grade4LessonKP{
			{
				Label:   "Find rectangle and square area by counting tiles",
				Section: "Find rectangle and square area by counting tiles",
				Subgoals: []string{
					"Count square tiles covering the inside as length times width",
					"Keep area (square units inside) distinct from perimeter (edge distance outside)",
				},
				ThinkPrompt:   "Two garden beds each use 16 m of fence. One is 4 m by 4 m. The other is 6 m by 2 m. Which covers more ground?",
				WorkedExample: "Two garden beds both use **$16\\text{ m}$** of border fence — a $4 \\times 4$ square and a $6 \\times 2$ rectangle. Must they hold the same number of square tiles inside?\n\nLook at the bottom of the diagram — **no!** The $4 \\times 4$ square holds $4 \\times 4 = \\mathbf{16}$ square meters, while the $6 \\times 2$ rectangle holds only $6 \\times 2 = \\mathbf{12}$ square meters.\n\n**Area** measures the square tiles covering the **inside**:\n- **Rectangle:** $\\text{Area} = \\text{length} \\times \\text{width}$ (so $6 \\times 4 = \\mathbf{24}$ square meters).\n- **Square of side $s$:** $s \\times s$ square units.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Missing sides, L-shapes and area vs perimeter",
				Section: "Missing sides, L-shapes and area vs perimeter",
				Subgoals: []string{
					"Divide area by the known side length to find a missing side",
					"Split an L-shaped rectilinear figure into two non-overlapping rectangles and add their areas",
					"Compare two rectangles with the same perimeter or the same area",
				},
				ThinkPrompt:   "A floor has an area of 56 square feet and a length of 8 feet. Which operation finds its width?",
				WorkedExample: "Three ways area and perimeter connect in fourth grade:\n- **Missing side ($A = 56\\text{ sq ft}$, $L = 8\\text{ ft}$):** Since $\\text{length} \\times \\text{width} = \\text{area}$, divide: **$56 \\div 8 = 7$ ft**.\n- **L-shape** (top $4$ ft, left $7$ ft, bottom $9$ ft, right $3$ ft): Split it into two rectangles. Left rectangle: $4 \\times 7 = 28$ sq ft. Right wing width is $9 - 4 = 5$ ft and height is $3$ ft, giving $5 \\times 3 = 15$ sq ft. Add them: **$28 + 15 = 43$ sq ft**.\n- **Same area, different perimeter:** Compare two $24$ sq ft patios. A $6 \\times 4$ patio has perimeter $20$ ft. An $8 \\times 3$ patio has perimeter $22$ ft. Same area inside, yet $22 - 20 = 2$ ft more border.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"geo.transform.symmetry": {
		ConceptID:        "geo.transform.symmetry",
		Diagram:          "/diagrams/arithmetic/geo-symmetry-nightfall.svg",
		DiagramAlt:       "Four shapes testing fold lines: a 6 by 3 non-square rectangle has 2 opposite-midpoint folds with an X on its failing diagonal, a 60 and 120 degree rhombus has 2 working diagonals, a 5 by 5 by 8 isosceles triangle has 1 vertex-to-midpoint fold and an 8 by 5 slanted parallelogram that is neither a rectangle nor a rhombus has 0 lines of symmetry.",
		DiagramMaxHeight: 400,
		KPs: []grade4LessonKP{
			{
				Label:       "Test candidate fold lines so the whole outline matches up",
				Section:     "Test candidate fold lines so the whole outline matches up",
				ThinkPrompt: "If you fold a 6 by 3 paper rectangle corner to corner along its diagonal, do the corners land directly on top of each other or overhang?",
				Subgoals: []string{
					"Require the entire outline (every edge and corner) to match up when folded",
					"Describe folds by corners and midpoints so the rule stays true when rotated",
				},
				WorkedExample: "Cut a $6 \\times 3$ rectangle from paper and fold it corner-to-corner along its diagonal. Both halves are identical triangles, so is that diagonal a line of symmetry?\n\n**No!** A **line of symmetry** requires the **entire folded outline** (every edge and every corner) to land directly on top of the other half. Along a $6 \\times 3$ rectangle's diagonal, the corners overhang!\n- **Non-square rectangle:** **$2$** lines joining the **midpoints of opposite sides** (vertical and horizontal in this picture; diagonals miss).\n- **Non-square rhombus ($4$ equal sides, e.g. $60^\\circ / 120^\\circ$):** **$2$** lines along its **two diagonals** matching all four equal sides and opposite corners.\n- **Triangle with exactly two equal sides ($5, 5, 8$):** **$1$** line from the **vertex between the equal sides to the midpoint of the opposite side** (vertical in this upright picture).\n- **Scalene triangle or a slanted parallelogram that is neither a rectangle nor a rhombus:** **$0$** lines because no fold makes the entire outline match up.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Count lines of symmetry across polygons and letters",
				Section:     "Count lines of symmetry across polygons and letters",
				ThinkPrompt: "Picture folding the block capital letters A and S down the middle. Which letter's halves land directly on top of each other?",
				Subgoals: []string{
					"Apply the whole-outline fold test to regular polygons and symmetric block letters",
					"Notice that a regular polygon with n equal sides and angles has n lines of symmetry",
				},
				WorkedExample: "How can you count lines of symmetry without a picture? Test every fold on the whole outline:\n- **Regular polygons ($n$ equal sides and $n$ equal angles):** Each matching fold lands the whole shape on itself, giving **$n$** lines. A regular pentagon has **$5$** lines (each from a corner to the midpoint of the opposite side).\n- **Block letters:** Picture folding the whole letter. **A** has **$1$** line straight down the middle. **S** has **$0$** lines because any fold flips its curves the wrong way.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Batch 5: Clockwork Gardens (Factors, Multiples & Multi-Digit Multiplication)
	"arith.factor.even_odd": {
		ConceptID:        "arith.factor.even_odd",
		Diagram:          "/diagrams/arithmetic/factor-even-odd-nightfall.svg",
		DiagramAlt:       "Top panels show 8 lanterns in 4 pairs with 0 left over (even) and 7 lanterns in 3 pairs plus 1 leftover (odd). Bottom panel shows 5 plus 7 joining two leftover lanterns into a sixth pair, proving odd plus odd equals even.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Tell even and odd numbers apart by pairs",
				Section: "Tell even and odd numbers apart by pairs",
				Subgoals: []string{
					"See even numbers as complete pairs with 0 left over and odd numbers as pairs plus 1",
					"Use the ones digit (0, 2, 4, 6 or 8) because every ten already splits into 5 pairs",
				},
				ThinkPrompt:   "In $78$, the tens digit $7$ is odd. Is $78$ odd or even, and which digit decides?",
				WorkedExample: "In $78$, the tens digit $7$ is odd — so is $78$ odd or even?\n\n**Even!** Each group of $10$ lanterns makes $5$ pairs with $0$ left over. Only the **ones digit** can leave a single unpaired lantern:\n- **Even** ($0$ left over): ends in **$0, 2, 4, 6$ or $8$** (like $8$ and $78$).\n- **Odd** ($1$ left over): ends in **$1, 3, 5, 7$ or $9$** (like $7$ and $79$).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Predict whether a sum is even or odd",
				Section: "Predict whether a sum is even or odd",
				Subgoals: []string{
					"Track the leftover single ones instead of adding full numbers",
					"See why odd plus odd pairs up the two single leftovers into an even sum",
				},
				ThinkPrompt:   "Put $8$ lanterns and $7$ lanterns together. Will $8 + 7$ be even or odd? Think in pairs.",
				WorkedExample: "Look at the top of the diagram. All $8$ lanterns have partners. Among the $7$ lanterns, one is left alone. Joining the sets still leaves one alone. So $8 + 7 = 15$ is **odd**.\n\nWhat changes in the bottom picture? In $5 + 7$, each group has one leftover. Those $2$ lanterns make a new pair.\n- **Odd + Odd = Even** ($1 + 1 = 2$ leftovers form a pair).\n- **Even + Even = Even** (every lantern already has a partner).\n- **Even + Odd = Odd** (one lantern is left).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Predict whether a product is even or odd",
				Section: "Predict whether a product is even or odd",
				Subgoals: []string{
					"Notice that one even factor lets you pair inside each group or pair whole groups two at a time",
					"See why a product is odd only when both factors are odd",
				},
				ThinkPrompt:   "When you multiply an odd number by an even number like $3 \\times 4$, will the product be odd or even? Why?",
				WorkedExample: "Does **$3 \\times 4$** produce an odd number because $3$ is odd — or an even number because $4$ is even?\n\n**Even ($12$)!** If each group has an even number (like $3$ groups of $4$), pair inside each group. If there is an even number of groups (like $4$ groups of $7$), match the whole groups two at a time so their single leftovers pair up! Whenever **either** factor is even, the product is even. Only **odd $\\times$ odd** (such as $3 \\times 5 = 15$) leaves an unpaired leftover and stays **odd**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.factor.find": {
		ConceptID:        "arith.factor.find",
		Diagram:          "/diagrams/arithmetic/factor-find-nightfall.svg",
		DiagramAlt:       "Factor rainbow for 24 linking 1 with 24, 2 with 12, 3 with 8 and 4 with 6, showing all 8 factors in order and stopping once 5 fails and 6 is already found.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find all factor pairs in order",
				Section: "Find all factor pairs in order",
				Subgoals: []string{
					"Test numbers from 1 upward and write both partners of each working pair",
					"Stop testing once the next number is already paired with a smaller factor",
				},
				ThinkPrompt:   "As you list factor pairs of $24$ starting from $1 \\times 24$, how can you tell when you have found every factor and can stop testing?",
				WorkedExample: "How can you be $100\\%$ sure you did not miss a single factor of **$24$** without testing every number up to $24$?\n\nBuild a **factor rainbow** in order from $1$ upward — write both numbers in each pair. If the two numbers match, list that factor once:\n- $1 \\times 24 = 24$\n- $2 \\times 12 = 24$\n- $3 \\times 8 = 24$\n- $4 \\times 6 = 24$\n- Try $5$. When you divide $24$ by $5$, you have $4$ left over. So **$5$ is not a factor of $24$**. Next is $6$, already paired with $4$ — **STOP!**\n\nWhat if the pairs have not met yet? Multiply the next number to try by itself. If that product is bigger than your target, you can stop. Any new pair would be too big.\n\nRead along the rainbow: **$1, 2, 3, 4, 6, 8, 12, 24$** (and for a square like $16 = 4 \\times 4$, list $4$ once).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Verify factor pairs and non-factors",
				Section: "Verify factor pairs and non-factors",
				Subgoals: []string{
					"Require exact division with 0 remainder for a factor",
					"Check that a factor of N is always less than or equal to N",
				},
				ThinkPrompt:   "Both $4$ and $18$ are even numbers. Does that automatically make $4$ a factor of $18$?",
				WorkedExample: "Both $4$ and $18$ are even — does that make $4$ a factor of $18$?\n\n**No!** Being even is not enough: a factor must divide with **$0$ remainder**. Since $4 \\times 4 = 16$ and $4 \\times 5 = 20$, $18 \\div 4$ leaves remainder $2$. The exact factor pairs of $18$ are $1 \\times 18$, $2 \\times 9$ and $3 \\times 6$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.factor.multiple": {
		ConceptID:        "arith.factor.multiple",
		Diagram:          "/diagrams/arithmetic/factor-multiple-nightfall.svg",
		DiagramAlt:       "Top panel shows the 6 factors of 12 fitting inside 12. Bottom panel shows positive multiples of 12 skip-counting outward from 12 to 24, 36, 48 and beyond, noting that 0 is also a multiple because 12 times 0 equals 0.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Skip-count to find the next multiple",
				Section: "Skip-count to find the next multiple",
				Subgoals: []string{
					"Generate positive multiples of a number by multiplying by 1, 2, 3 and onward",
					"Keep the number itself when it is already an exact multiple",
				},
				ThinkPrompt:   "Chimes ring every $12$ minutes starting at minute $12$. If you arrive at minute $32$, when is the first chime you hear?",
				WorkedExample: "Chimes ring every **$12$ minutes**. You arrive at minute **$32$**.\n\nFollow the jumps along the bottom panel of the diagram. Skip-count by $12$: $12, 24, 36, 48$.\n- The chime at $24$ has already rung. The next one is at **$36$** because $12 \\times 3 = 36$.\n- Minute $32$ falls between $24$ and $36$. So $36$ is the smallest multiple of $12$ at or after $32$.\n- What if you arrive right at $24$? You hear that chime because $12 \\times 2 = 24$. You can stop there.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Tell factors and multiples apart",
				Section: "Tell factors and multiples apart",
				Subgoals: []string{
					"Remember that factors of N divide into N (at or below N)",
					"Remember that positive multiples of N skip-count outward from N (at or above N)",
				},
				ThinkPrompt:   "Is $26$ a factor of $13$ or a multiple of $13$? Could $13$ itself be both?",
				WorkedExample: "The diagram shows two lists for $12$. Try the same idea with $13$.\n\n- Skip-count by $13$: $13, 26, 39$. Since $13 \\times 2 = 26$, **$26$ is a multiple** of $13$.\n- A factor must fit into $13$ in whole groups. Even one group of $26$ is too big.\n- **$13$ belongs to both lists.** It fits once, and $13 \\times 1 = 13$ makes it the first positive multiple of itself.\n\nZero is a multiple too. With zero groups, $13 \\times 0 = 0$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.factor.prime": {
		ConceptID:        "arith.factor.prime",
		Diagram:          "/diagrams/arithmetic/factor-prime-nightfall.svg",
		DiagramAlt:       "Four cards compare 13 (prime, only one row of 13 or one column of 13), 15 (composite, 3 by 5 array), 2 (only even prime with factors 1 and 2) and 1 (neither prime nor composite with only 1 factor).",
		DiagramMaxHeight: 380,
		KPs: []grade4LessonKP{
			{
				Label:   "Find prime numbers by testing factor pairs",
				Section: "Find prime numbers by testing factor pairs",
				Subgoals: []string{
					"Define a prime number as having exactly two distinct factors: 1 and itself",
					"Test odd numbers for hidden factor pairs instead of assuming odd means prime",
				},
				ThinkPrompt:   "Can you arrange 13 dots in at least 2 equal rows with at least 2 dots per row? What about 15 dots?",
				WorkedExample: "Both **$13$** and **$15$** are odd. Can you pack all the dots into at least $2$ equal rows with at least $2$ dots in each row?\n\nLook at the top two cards:\n- **$13$** only makes $1 \\times 13$ or $13 \\times 1$. It has **exactly $2$ distinct factors** ($1$ and $13$), so **$13$ is prime**.\n- **$15$** packs neatly into a **$3 \\times 5$** rectangle. It has $4$ factors ($1, 3, 5, 15$), so **$15$ is composite**, not prime!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Handle special cases: 1, 2 and tricky odd composites",
				Section: "Handle special cases: 1, 2 and tricky odd composites",
				Subgoals: []string{
					"Explain why 2 is the only even prime number",
					"Explain why 1 is neither prime nor composite (only 1 factor)",
				},
				ThinkPrompt:   "Why is $2$ prime even though it is even, and why is $1$ neither prime nor composite?",
				WorkedExample: "Look at the bottom two cards of the diagram. Why is **$2$** prime while **$1$** is neither prime nor composite?\n\nCount each number's **distinct factors**:\n- **$2$** has **exactly $2$ distinct factors** ($1$ and $2$), so **$2$ is prime**. It is the **only** even prime because every larger even number ($4, 6, 8\\ldots$) also divides by $2$.\n- **$1$** has **only $1$ factor** (just $1$). Because it does not have two distinct factors, **$1$ is neither prime nor composite**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.factor.composite": {
		ConceptID:        "arith.factor.composite",
		Diagram:          "/diagrams/arithmetic/factor-composite-nightfall.svg",
		DiagramAlt:       "Left panel tests 49 against 2, 3, 5 and 7, discovering 7 times 7 equals 49 (composite with 3 factors). Right panel tests 29 against 2, 3 and 5 and stops because 6 times 6 exceeds 29 (prime).",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find composite numbers past 2, 3 and 5",
				Section: "Find composite numbers past 2, 3 and 5",
				Subgoals: []string{
					"Define a composite number as having 3 or more factors (a x b with both > 1)",
					"Test divisibility carefully rather than guessing from whether a number looks large",
				},
				ThinkPrompt:   "Neither $29$ nor $49$ divides evenly by $2$, $3$ or $5$. Are both numbers prime, or does one have a hidden factor pair?",
				WorkedExample: "Compare **$29$** and **$49$** — neither is divisible by $2$, $3$ or $5$. Does that mean both are prime?\n\n**No!** Keep checking past $5$:\n- For **$49$**, try $7$: **$7 \\times 7 = 49$**! That gives $3$ factors ($1, 7, 49$), proving **$49$ is composite**.\n- For **$29$**, $2, 3$ and $5$ all fail, and $6 \\times 6 = 36 > 29$, so no larger pair can exist — **$29$ is prime**.\n\nNever judge prime vs. composite by size alone: larger numbers like $53$ can be prime while smaller numbers like $21 = 3 \\times 7$ are composite.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Prove a number is composite with a factor pair",
				Section: "Prove a number is composite with a factor pair",
				Subgoals: []string{
					"Find one factor pair a x b (both > 1) to prove a number is composite",
					"Know when to stop testing small prime divisors to prove a number is prime",
				},
				ThinkPrompt:   "To prove $39$ is composite, do you need to list every factor of $39$, or is one factor pair with both factors greater than $1$ enough?",
				WorkedExample: "How much evidence does it take to prove an unfamiliar number like **$39$** is composite — do you need every single factor, or just one working pair?\n\nJust **one** factor pair whose factors are both greater than $1$! Splitting $39 = 30 + 9 = 3 \\times 13$ proves $39$ has at least four factors ($1, 3, 13, 39$), so it is composite. Test small prime divisors in order ($2, 3, 5, 7\\ldots$) and stop once the divisor times itself passes your number. And remember: **$1$** has only $1$ factor, so $1$ is neither prime nor composite.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.factor.divisibility": {
		ConceptID:        "arith.factor.divisibility",
		Diagram:          "/diagrams/arithmetic/factor-divisibility-nightfall.svg",
		DiagramAlt:       "Top panel shows ones-digit rules for 2, 5 and 10 because every ten equals 2 times 5. Bottom panel shows digit sum 2 plus 3 plus 4 equals 9 for 234 (divisible by 3, 9 and 6).",
		DiagramMaxHeight: 380,
		KPs: []grade4LessonKP{
			{
				Label:   "Use ones-digit rules for 2, 5 and 10",
				Section: "Use ones-digit rules for 2, 5 and 10",
				Subgoals: []string{
					"Check only the ones digit because every ten is already divisible by 2, 5 and 10",
					"Match 0, 2, 4, 6, 8 for 2; 0 or 5 for 5; and 0 only for 10",
				},
				ThinkPrompt:   "Can you tell whether $135$ divides evenly by $2$, $5$ or $10$ by checking only its ones digit?",
				WorkedExample: "Can you tell whether **$135$** divides evenly by $2$, $5$ or $10$ without doing long division?\n\nSplit off the tens: $135 = 130 + 5$. Because every ten ($10 = 2 \\times 5$) already divides cleanly by $2$, $5$ and $10$, **only the ones digit matters**:\n- **By $2$:** ends in $0, 2, 4, 6$ or $8$ ($135$ ends in $5$, so no).\n- **By $5$:** ends in $0$ or $5$ ($135$ ends in $5$, so **yes**).\n- **By $10$:** ends in $0$ ($135$ ends in $5$, so no).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Use digit-sum rules for 3 and 9",
				Section: "Use digit-sum rules for 3 and 9",
				Subgoals: []string{
					"Add all digits of a number to test divisibility by 3 and 9",
					"Choose a missing digit so the total digit sum lands on a multiple of 9",
				},
				ThinkPrompt:   "For $234$, the digits add to $2 + 3 + 4 = 9$. Why does that digit sum test divisibility by both $3$ and $9$?",
				WorkedExample: "Look at the bottom panel of the diagram: why does adding the digits of **$234$** ($2 + 3 + 4 = 9$) tell you whether $9$ divides $234$?\n\nBecause $100 = 99 + 1$ and $10 = 9 + 1$! Every hundred and every ten leaves $1$ extra past a multiple of $9$. So the leftovers equal the **digit sum**: $2 + 3 + 4 = 9$, which divides by both $3$ and $9$.\n\nNow try a missing digit: what middle digit makes **$4\\_8$** divisible by $9$? Add the known digits: $4 + 8 = 12$. The next multiple of $9$ is **$18$**, and $18 - 12 = \\mathbf{6}$, giving **$468$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Combine rules to test divisibility by 6",
				Section: "Combine rules to test divisibility by 6",
				Subgoals: []string{
					"Check both evenness (by 2) and digit sum (by 3) for divisibility by 6",
					"Reject numbers that pass only one of the two tests",
				},
				ThinkPrompt:   "The number $124$ is even and $135$ has a digit sum of $9$. Which one (if either) is divisible by $6$, and what two tests must pass?",
				WorkedExample: "Look at both panels of the diagram: what makes **$126$** divisible by **$6$**, while $135$ and $124$ are not?\n\nSince $6 = 2 \\times 3$, a number is divisible by **$6$** only when it passes **BOTH** tests:\n1. **Even** (ends in $0, 2, 4, 6$ or $8$): $126$ passes; $135$ fails.\n2. **Digit sum divisible by $3$:** $1 + 2 + 6 = 9$ (multiple of $3$), so **$126$ passes both!** By contrast, $124$ is even yet $1 + 2 + 4 = 7$, so $6$ does not divide $124$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.triple": {
		ConceptID:        "arith.mult.triple",
		Diagram:          "/diagrams/arithmetic/mult-triple-nightfall.svg",
		DiagramAlt:       "Place-value area strip for 2,305 times 4 split into 2,000, 300, 0 tens and 5 across the top by 4 down the side, showing partial products 8,000, 1,200, 0 and 20 summing to 9,220.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Multiply a three-digit number by a one-digit number",
				Section:     "Multiply a three-digit number by a one-digit number",
				ThinkPrompt: "Before computing 346 × 4, should the product land closer to 120 or 1,200? And in 408 × 6, what happens to the tens place when 8 × 6 = 48?",
				Subgoals: []string{
					"Split the three-digit factor into hundreds, tens and ones",
					"Multiply every place-value part by the one-digit factor and combine all partial products",
				},
				WorkedExample: "The diagram shows our place-value strip on **$2{,}305 \\times 4 = 9{,}220$**, where every digit keeps its own column (including the $0$ tens). Start with **three** columns on three-digit numbers:\n\n1. **All nonzero digits ($346 \\times 4$):** Split $346 = 300 + 40 + 6$.\n   - $300 \\times 4 = 1{,}200$\n   - $40 \\times 4 = 160$\n   - $6 \\times 4 = 24$\n   - Add all three: $1{,}200 + 160 + 24 = \\mathbf{1{,}384}$.\n\n2. **Interior zero ($408 \\times 6$):** Just like the $0$ tens column in the diagram, the $0$ holds the tens place so the $4$ still means **$400$**, not $40$!\n   - $400 \\times 6 = 2{,}400$\n   - $0 \\times 6 = 0$\n   - $8 \\times 6 = 48$ (those $4$ tens fill the empty tens column!)\n   - Total: $2{,}400 + 0 + 48 = \\mathbf{2{,}448}$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Multiply a four-digit number by a one-digit number",
				Section:     "Multiply a four-digit number by a one-digit number",
				ThinkPrompt: "Before multiplying 3,204 by 3, would you expect about 900 or 9,000? Which digit tells you most about the size, and what does the 0 hold open?",
				Subgoals: []string{
					"Keep every place value clear through thousands, hundreds, tens and ones (including interior zeros)",
					"Multiply each place-value part by the one-digit factor and add the partial products carefully",
				},
				WorkedExample: "For **$3{,}204 \\times 3$**, the leading **$3$** sits in the **thousands** place ($3{,}000 \\times 3 = 9{,}000$), so the product lands around **$9{,}000$**, not $900$, and the $0$ holds the **tens** place open: $9{,}000 + 600 + 0 + 12 = \\mathbf{9{,}612}$.\n\nThe diagram shows the same split on **$2{,}305 \\times 4$** ($2{,}000 + 300 + 0 + 5$):\n- Thousands: $2{,}000 \\times 4 = \\mathbf{8{,}000}$\n- Hundreds: $300 \\times 4 = \\mathbf{1{,}200}$\n- Tens: $0 \\times 4 = \\mathbf{0}$\n- Ones: $5 \\times 4 = \\mathbf{20}$\n\nLine up the place values and add: $8{,}000 + 1{,}200 + 0 + 20 = \\mathbf{9{,}220}$. Watch out: dropping the $0$ turns $2{,}305$ into $235$, giving only $940$ — keep every zero so the $2$ stays $2{,}000$ and the $3$ stays $300$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve three- and four-digit multiplication word problems",
				Section:     "Solve three- and four-digit multiplication word problems",
				ThinkPrompt: "A harbor ferry makes 3 trips with 1,250 passengers on each trip. Should you add 1,250 + 3 or multiply 1,250 × 3? Estimate the total before computing.",
				Subgoals: []string{
					"Spot equal groups in the story regardless of which number appears first",
					"Compute the exact total using partial products or another valid strategy",
				},
				WorkedExample: "Three equal trips of **$1{,}250$ passengers** call for multiplication: **$1{,}250 \\times 3$**.\n- Estimate first: $1{,}000 \\times 3 = 3{,}000$, so the exact total must be above $3{,}000$.\n- Split $1{,}250 = 1{,}000 + 200 + 50 + 0$:\n  - $1{,}000 \\times 3 = 3{,}000$\n  - $200 \\times 3 = 600$\n  - $50 \\times 3 = 150$\n- Total: $3{,}000 + 600 + 150 = \\mathbf{3{,}750}$ passengers.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.area_model": {
		ConceptID:        "arith.mult.area_model",
		Diagram:          "/diagrams/arithmetic/mult-area-model-nightfall.svg",
		DiagramAlt:       "Proportional area model for 24 times 16 split into 20 plus 4 across and 10 plus 6 down, showing four partial-product boxes 200, 40, 120 and 24 summing to 384.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Find a partial-product box inside an area model",
				Section:     "Find a partial-product box inside an area model",
				ThinkPrompt: "To multiply 24 × 16, why is the answer NOT just 20 × 10 + 4 × 6 = 224? Which parts of the rectangle would be left out?",
				Subgoals: []string{
					"Split each two-digit factor into its tens part and ones part",
					"Multiply the matching row header and column header to fill one box",
				},
				WorkedExample: "Look at the rectangle in the diagram for **$24 \\times 16$**! Splitting $24 = 20 + 4$ across the top and $16 = 10 + 6$ down the side cuts the rectangle into **four** boxes, not two:\n- Top-left: $20 \\times 10 = \\mathbf{200}$\n- Top-right: $4 \\times 10 = \\mathbf{40}$\n- Bottom-left: $20 \\times 6 = \\mathbf{120}$\n- Bottom-right: $4 \\times 6 = \\mathbf{24}$\n\nEach box multiplies its own top part by its own side part — skipping the two cross-boxes ($40$ and $120$) would leave $160$ tiles uncounted!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Combine all four area boxes into the total product",
				Section:     "Combine all four area boxes into the total product",
				ThinkPrompt: "For 23 × 14, the four boxes are 200, 30, 80 and 12. Will the total be above or below 300? Which boxes convince you?",
				Subgoals: []string{
					"Compute all four partial products (tens x tens, ones x tens, tens x ones, ones x ones)",
					"Add all four boxes together to find the complete product",
				},
				WorkedExample: "For **$23 \\times 14$**, just combining $200 + 80 + 30 = 310$ already puts the total **above $300$**! Adding row by row gives $(200 + 30) + (80 + 12) = 230 + 92 = \\mathbf{322}$.\n\nThe same row-by-row addition works on **$24 \\times 16$** in the diagram:\n- Top row: $200 + 40 = 240$\n- Bottom row: $120 + 24 = 144$\n- Total: **$240 + 144 = 384$**.\n\nEvery part of the first number multiplies every part of the second number.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.mult.two_by_two": {
		ConceptID:        "arith.mult.two_by_two",
		Diagram:          "/diagrams/arithmetic/mult-two-by-two-nightfall.svg",
		DiagramAlt:       "Top panel shows the 30 plus 8 by 20 plus 6 area model with boxes 600, 160, 180 and 48. Bottom-left panel stacks the four partial products vertically summing to 988. Bottom-right panel shows the quick estimate 40 times 25 equals 1,000.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Multiply two-digit numbers to find the total",
				Section:     "Multiply two-digit numbers to find the total",
				ThinkPrompt: "Before finding 38 × 26 exactly, should the answer land closer to 650 or 1,000? How can you tell quickly?",
				Subgoals: []string{
					"Find the exact product of two two-digit numbers using four partial products or another valid method",
					"Line up place values when adding partial products to keep every digit accurate",
				},
				WorkedExample: "Estimate **$38 \\times 26$** first using friendly nearby numbers ($40 \\times 25 = 1{,}000$), so $650$ is way too low! One reliable way to compute the exact total is to split $38 = 30 + 8$ and $26 = 20 + 6$ and stack all **four** partial products:\n- $30 \\times 20 = 600$\n- $8 \\times 20 = 160$\n- $30 \\times 6 = 180$\n- $8 \\times 6 = 48$\n\nAdd all four: $600 + 160 + 180 + 48 = \\mathbf{988}$, right next to our estimate of $1{,}000$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve two-digit multiplication word problems",
				Section:     "Solve two-digit multiplication word problems",
				ThinkPrompt: "A garden workshop packs 38 crates with 26 lanterns in each crate. Why does this call for multiplication rather than 38 + 26?",
				Subgoals: []string{
					"Find the number of equal groups and items per group in the story",
					"Compute the exact total product using any valid two-digit method",
				},
				WorkedExample: "Thirty-eight equal crates of **$26$ lanterns** each call for multiplication: **$38 \\times 26$**. Adding all four partial products ($600 + 160 + 180 + 48$) gives **$988$ lanterns**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Estimate two-digit products by rounding to tens",
				Section:     "Estimate two-digit products by rounding to tens",
				ThinkPrompt: "A workshop packs 38 crates with 23 lanterns in each crate. Without finding all four partial products, what rounded tens problem gives a fast estimate?",
				Subgoals: []string{
					"Round each two-digit factor to the nearest ten",
					"Multiply the rounded tens to estimate whether an exact total is reasonable",
				},
				WorkedExample: "Round each factor in **$38 \\times 23$** to the nearest ten first:\n- $38$ rounds to **$40$**\n- $23$ rounds to **$20$**\n\nMultiply the rounded tens: **$40 \\times 20 = 800$ lanterns** (close to the exact total $874$!).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.ops.doubling_halving": {
		ConceptID:        "arith.ops.doubling_halving",
		Diagram:          "/diagrams/arithmetic/ops-doubling-halving-nightfall.svg",
		DiagramAlt:       "Three true-scale equal-area rectangles transform 12 by 25 into 6 by 50 and then 3 by 100 equals 300 by cutting height in half and doubling width each step.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Rewrite a product by halving one factor and doubling the other",
				Section: "Rewrite a product by halving one factor and doubling the other",
				Subgoals: []string{
					"Halve an even factor and double the other factor to keep the product identical",
					"Avoid doubling both factors or halving both factors",
				},
				ThinkPrompt:   "In $12 \\times 25$, if you double $25$ to $50$, what must you do to $12$ so the product stays unchanged?",
				WorkedExample: "Can you turn **$12 \\times 25$** into a mental-math problem with zeros — without changing its answer?\n\nLook at the rectangle in the diagram: cut its height of $12$ **in half** ($6$) and slide the two halves side by side to **double** its width ($50$). The area never changed!\n\n$$12 \\times 25 = 6 \\times 50 = 3 \\times 100 = 300$$\n\nAlways change the two factors in **opposite** directions (halve one, double the other) — doubling both would multiply the answer by $4$!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Find the missing factor after doubling and halving",
				Section: "Find the missing factor after doubling and halving",
				Subgoals: []string{
					"See which factor was doubled or halved in the rewritten product",
					"Apply the opposite change (halve or double) to the other factor to keep the product equal",
				},
				ThinkPrompt:   "In $12 \\times 25 = \\_\\_ \\times 50$, why would doubling $12$ to $24$ make the product way too big?",
				WorkedExample: "Suppose you want to rewrite **$12 \\times 25 = \\_\\_ \\times 50$** without changing the product. What number belongs in the blank?\n\nNotice $25$ was **doubled** to $50$, so you must **halve** $12$ to keep the area equal: $12 \\div 2 = \\mathbf{6}$, giving $12 \\times 25 = 6 \\times 50$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Compute products mentally by doubling and halving",
				Section: "Compute products mentally by doubling and halving",
				Subgoals: []string{
					"Spot an even factor paired with a factor ending in 5",
					"Halve the even factor and double the 5-ending factor to reach a clean multiple of 10 or 100",
				},
				ThinkPrompt:   "Why does pairing an even factor like $12$ with a factor ending in $5$ like $25$ make doubling and halving so fast?",
				WorkedExample: "When is doubling and halving fastest — why does an **even** factor paired with a factor ending in **$5$** unlock instant mental math?\n\nBecause halving the even factor and doubling the $5$-ending factor turns the $5$ into a clean **$0$**! For **$12 \\times 25$**:\n1. Halve $12 \\to 6$ and double $25 \\to 50$ ($6 \\times 50$).\n2. Do it once more: halve $6 \\to 3$ and double $50 \\to 100$ (**$3 \\times 100 = 300$**).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.ops.fact_families": {
		ConceptID:        "arith.ops.fact_families",
		Diagram:          "/diagrams/arithmetic/ops-fact-families-nightfall.svg",
		DiagramAlt:       "Left panel shows a 6 by 8 dot array totaling 48. Right panel shows a fact-family triangle with 48 at the top and 6 and 8 at the bottom corners, linked to 6 times 8, 8 times 6, 48 divided by 6 and 48 divided by 8.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find a missing factor using a fact family",
				Section: "Find a missing factor using a fact family",
				Subgoals: []string{
					"Connect a product and one factor to the missing factor by division",
					"Verify the missing factor by multiplying back to the product",
				},
				ThinkPrompt:   "If a product is $48$ and one factor is $6$, which operation finds the missing factor?",
				WorkedExample: "Look at the $6 \\times 8 = 48$ array in the diagram. Someone covers the **$8$** on the triangle, leaving product **$48$** at the top and factor **$6$** in the corner. How do you find the hidden number?\n\nMultiplication builds the product ($6 \\times ? = 48$), and **division unpacks it**: **$48 \\div 6 = 8$**. Check by multiplying back: $6 \\times 8 = 48$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Match equations in the same fact family",
				Section: "Match equations in the same fact family",
				Subgoals: []string{
					"Keep the same three numbers (two factors and their product) across all four facts",
					"Use only multiplication and division, with the product always as the dividend when dividing",
				},
				ThinkPrompt:   "Both $48 \\div 4 = 12$ and $48 \\div 6 = 8$ are true equations. Why does only one belong in the same fact family as $6 \\times 8 = 48$?",
				WorkedExample: "Which division facts belong with **$6 \\times 8 = 48$**? Could $6 \\div 48$ give $8$?\n\n**No!** One $6 \\times 8$ array gives **exactly four** equations using **$6$, $8$ and $48$**:\n- $6 \\times 8 = 48$ and $8 \\times 6 = 48$\n- $48 \\div 6 = 8$ and $48 \\div 8 = 6$\n\nWatch out for impostors:\n- $48 \\div 4 = 12$ is true, yet it uses different factors ($4$ and $12$).\n- $6 \\div 48$ puts the wrong number first. Start with the total, $48$.\nEvery fact in the family must use the **same three numbers** ($6$, $8$ and $48$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Batch 6: Counting House & Surveyor's Trail Finale
	"arith.place.tens": {
		ConceptID:        "arith.place.tens",
		Diagram:          "/diagrams/arithmetic/place-tens-nightfall.svg",
		DiagramAlt:       "Left card shows 47 with 4 ten-rods and 7 ones cubes (40 plus 7). Right card shows 74 with 7 ten-rods and 4 ones cubes (70 plus 4). Same digits in different places give different values.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find the value of a digit in tens or ones",
				Section: "Find the value of a digit in tens or ones",
				Subgoals: []string{
					"Locate whether a digit sits in the tens place or the ones place",
					"Read a tens digit as bundles of 10 and a ones digit as single ones",
				},
				ThinkPrompt:   "Both $47$ and $74$ use the digits $4$ and $7$. Why is $74$ worth so much more than $47$?",
				WorkedExample: "Both **$47$** and **$74$** use the exact same two digits, $4$ and $7$ — why is $74$ worth so much more than $47$?\n\nLook at the two trays in the diagram:\n- In **$47$**, the $4$ sits in the **tens** place ($4$ rods = **$40$**) and the $7$ sits in the **ones** place ($7$ single cubes = **$7$**).\n- In **$74$**, the $7$ moves to the **tens** place (**$70$**) and the $4$ moves to the **ones** place (**$4$**).\n\nAlways check **which place** the asked digit sits in before finding its value!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Compose and compare tens and ones",
				Section: "Compose and compare tens and ones",
				Subgoals: []string{
					"Combine bundles of ten and single ones into a two-digit number",
					"Trade 10 ones for 1 extra ten whenever there are 10 or more ones",
				},
				ThinkPrompt:   "If you have $2$ tens and $13$ ones, is the number $213$ or $33$? What happens when $10$ ones trade for a ten?",
				WorkedExample: "What number do you get from **$2$ tens and $13$ ones** — is it $213$ or $33$?\n\nBundle $10$ of the $13$ single ones into **$1$ extra ten-rod**:\n- $2$ tens $+ 1$ new ten $= 3$ tens ($30$)\n- $3$ single ones stay left over ($3$)\n\nTogether that makes **$30 + 3 = 33$** — never just glue the digits into $213$!",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.place.expanded": {
		ConceptID:        "arith.place.expanded",
		Diagram:          "/diagrams/arithmetic/place-expanded-nightfall.svg",
		DiagramAlt:       "Top chart splits 4,305 into 4 thousands (4,000), 3 hundreds (300), 0 tens (empty placeholder) and 5 ones (5). Bottom bar shows 6,000 plus 40 plus 8 equals 6,048 with 0 holding the empty hundreds column.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Write a multi-digit number in expanded form",
				Section: "Write a multi-digit number in expanded form",
				Subgoals: []string{
					"Write the value of each nonzero digit from largest place to smallest",
					"Skip any place whose digit is 0",
				},
				ThinkPrompt:   "The number $4{,}305$ has four digits, yet its expanded form only has three parts. Why?",
				WorkedExample: "In **$4{,}305$**, why does the expanded sum have **three** parts instead of four?\n\nRead each place-value column in the chart from left to right:\n- $4$ thousands $= \\mathbf{4{,}000}$\n- $3$ hundreds $= \\mathbf{300}$\n- $0$ tens — empty column, so skip it\n- $5$ ones $= \\mathbf{5}$\n\nWrite the nonzero values largest first: **$4{,}000 + 300 + 5$** (or `4000, 300, 5`).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Combine expanded form into standard form",
				Section: "Combine expanded form into standard form",
				Subgoals: []string{
					"Place each value into its matching place column",
					"Write 0 in every empty column so digits keep their true values",
				},
				ThinkPrompt:   "When you combine $6{,}000 + 40 + 8$ into one number, why is $648$ wrong?",
				WorkedExample: "What single number equals **$6{,}000 + 40 + 8$** — why is **$648$** wrong?\n\nDrop each value into its column:\n- Thousands: **$6$**\n- Hundreds: **empty -> write $0$!**\n- Tens: **$4$**\n- Ones: **$8$**\n\nKeeping the $0$ placeholder gives **$6{,}048$** (if you drop the $0$, $6$ shrinks from $6{,}000$ to $600$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Read and write multi-digit numbers from words",
				Section:     "Read and write multi-digit numbers from words",
				ThinkPrompt: "When you write 'forty-two thousand, three hundred eight' in digits, why does a 0 belong in the tens place?",
				Subgoals: []string{
					"Split word names at the word 'thousand' into the thousands period and ones period",
					"Fill all three digits of the ones period, writing 0 in any unnamed place",
				},
				WorkedExample: "Break number names at the comma after **thousand**:\n- **Forty-two thousand, three hundred eight:** thousands period is **$42$** and ones period is **$308$** ($0$ tens), giving **$42{,}308$**.\n- **Three hundred five thousand, seventy-four:** thousands period is **$305$** and ones period is **$074$** ($0$ hundreds), giving **$305{,}074$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.compare.whole": {
		ConceptID:        "arith.compare.whole",
		Diagram:          "/diagrams/arithmetic/compare-whole-nightfall.svg",
		DiagramAlt:       "Left panel aligns 985 and 1,024 showing 0 thousands is less than 1 thousand (985 less than 1,024). Right panel aligns 4,820 and 4,280 showing 4 thousands tie and 8 hundreds beats 2 hundreds (4,820 greater than 4,280).",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Compare two whole numbers by place value",
				Section: "Compare two whole numbers by place value",
				Subgoals: []string{
					"Compare total digits first — more digits means a larger place value",
					"When digit counts tie, compare from the largest place value left to right and check expanded sums",
				},
				ThinkPrompt:   "The number $985$ starts with $9$ and $1{,}024$ starts with $1$. Which number is greater, and what should you check before comparing first digits?",
				WorkedExample: "**$985$** starts with $9$ and **$1{,}024$** starts with $1$ — so why is $1{,}024$ larger?\n\nAlign the place columns in the diagram:\n1. **Digit count first:** $1{,}024$ has **$1$ thousand**, while $985$ has **$0$ thousands**, so **$985 < 1{,}024$**.\n2. **Same digits -> left to right:** For **$4{,}820$** vs **$4{,}280$**, both have $4$ thousands, so check hundreds: $800 > 200$, giving **$4{,}820 > 4{,}280$**.\n3. **Expanded forms:** Combine first! $3{,}000 + 400 = 3{,}400$ (equal!), whereas $3{,}000 + 40 = 3{,}040 < 3{,}400$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Order three whole numbers from least to greatest",
				Section: "Order three whole numbers from least to greatest",
				Subgoals: []string{
					"Group numbers by digit count before comparing digits inside each group",
					"List the final numbers strictly from smallest to largest",
				},
				ThinkPrompt:   "Before ordering $4{,}820$, $985$ and $4{,}280$ from least to greatest, which number can you place first just by counting digits?",
				WorkedExample: "How do you order **$4{,}820$; $985$; $4{,}280$** from **least to greatest**? Which two numbers have the same number of digits?\n\n1. Spot the shortest number first: **$985$** has only 3 digits, so it is smallest.\n2. Compare the two 4-digit numbers at the first differing place: $4{,}280$ has $2$ hundreds while $4{,}820$ has $8$ hundreds, so **$4{,}280 < 4{,}820$**.\n\nLeast to greatest: **$985, 4{,}280, 4{,}820$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.estimate.sum": {
		ConceptID:        "arith.estimate.sum",
		Diagram:          "/diagrams/arithmetic/estimate-sum-nightfall.svg",
		DiagramAlt:       "Top number line plots 382 and 419 both rounding to 400 for estimated sum 400 plus 400 equals 800. Bottom number line plots 219 rounding to 200 and 684 rounding to 700 for estimated difference 700 minus 200 equals 500.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Estimate a sum by rounding to the nearest hundred",
				Section: "Estimate a sum by rounding to the nearest hundred",
				Subgoals: []string{
					"Round each three-digit addend to its nearest hundred first",
					"Add the rounded hundreds to get a fast reasonableness check",
				},
				ThinkPrompt:   "Before adding $382 + 419$ exactly, what nearest hundred does each addend round to, and is the estimated sum closer to $700$ or $800$?",
				WorkedExample: "Before adding **$382 + 419$** exactly, about how large should the sum be — close to $700$ or close to $800$?\n\nRound **each number first** on the top number line:\n- $382$ is past $350$, so it rounds up to **$400$**.\n- $419$ is below $450$, so it rounds down to **$400$**.\n\nAdd the rounded hundreds: **$400 + 400 = 800$** (the exact sum is $801$, confirming our estimate!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Estimate a difference by rounding to the nearest hundred",
				Section: "Estimate a difference by rounding to the nearest hundred",
				Subgoals: []string{
					"Round each three-digit number to its nearest hundred first",
					"Subtract the rounded hundreds and check the minus sign",
				},
				ThinkPrompt:   "Before subtracting $718 - 289$ exactly, what nearest hundred does each number round to, and is the estimated difference closer to $400$ or $500$?",
				WorkedExample: "Before subtracting **$718 - 289$** exactly, round each number to the nearest hundred first:\n- $718$ is below $750$, so it rounds down to **$700$**.\n- $289$ is past $250$, so it rounds up to **$300$**.\n\nSubtract the rounded hundreds: **$700 - 300 = 400$** (near the exact difference $429$). Notice this uses the same round-first pattern shown on the bottom number line in the diagram for $684 - 219$: $700 - 200 = 500$ (exact difference $465$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.add.missing_addend": {
		ConceptID:        "arith.add.missing_addend",
		Diagram:          "/diagrams/arithmetic/add-missing-addend-nightfall.svg",
		DiagramAlt:       "Top proportional bar model shows total 79 split into 34 and missing part 45 (79 minus 34 equals 45). Bottom proportional bar model shows total 68 split into missing part 42 and 26 (68 minus 26 equals 42).",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find a missing addend in an addition equation",
				Section: "Find a missing addend in an addition equation",
				Subgoals: []string{
					"See the sum as the whole and the given addend as one part",
					"Subtract the known part from the whole regardless of which addend is blank",
				},
				ThinkPrompt:   "In $34 + \\_\\_\\_ = 79$, is the missing number smaller than $79$ or larger than $79$, and why?",
				WorkedExample: "In **$34 + \\_\\_\\_ = 79$**, why would adding $79 + 34$ give an impossible answer?\n\nLook at the top bar model: **$79$ is already the whole bar**, and $34$ is one part inside it! To reveal the hidden part, **subtract the known part from the whole**:\n$$79 - 34 = \\mathbf{45}$$\n\nCheck by adding back: $34 + 45 = 79$. Putting the blank first (**$\\_\\_\\_ + 26 = 68$**) works the exact same way: **$68 - 26 = 42$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Solve part-whole missing-addend word problems",
				Section: "Solve part-whole missing-addend word problems",
				Subgoals: []string{
					"Find the whole total and the known part in the story",
					"Subtract to find the missing part and check by adding",
				},
				ThinkPrompt:   "A shelf gets $26$ more notebooks to reach $68$ notebooks in all. Even though the story says adding, why do we subtract to find the starting number?",
				WorkedExample: "A shelf started with some notebooks. After adding **$26$ more notebooks**, there were **$68$ notebooks** in all. How many notebooks were there at the start?\n\nThe story describes $\\_\\_\\_ + 26 = 68$. Even though the story says \"adding\", $68$ is the **final total**, so subtract the known part: **$68 - 26 = 42$ notebooks**. Check: $42 + 26 = 68$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.ops.making_ten": {
		ConceptID:        "arith.ops.making_ten",
		Diagram:          "/diagrams/arithmetic/ops-making-ten-nightfall.svg",
		DiagramAlt:       "Two proportional number lines show splitting 7 into 2 plus 5. Top line hops 8 plus 2 to 10 then plus 5 to 15. Bottom line hops 28 plus 2 to 30 then plus 5 to 35.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Find the jump to the next ten",
				Section: "Find the jump to the next ten",
				Subgoals: []string{
					"Spot the next multiple of 10 above the starting number",
					"Use the ones partner to 10 to find the exact jump",
				},
				ThinkPrompt:   "How much do you add to $8$ to reach $10$, and does $28$ need the same jump to reach $30$?",
				WorkedExample: "How much do you add to **$8$** to reach $10$ — and how does that exact same fact help you bridge **$28$** to **$30$**?\n\nBecause **$8 + 2 = 10$**, ANY number ending in $8$ needs **$2$** to reach the next ten:\n- $8 + \\mathbf{2} = 10$\n- $28 + \\mathbf{2} = 30$\n\nCheck the ones digit first to see the exact jump to the next ten.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Split the second addend to bridge to the next ten",
				Section: "Split the second addend to bridge to the next ten",
				Subgoals: []string{
					"Take the part needed to reach the next ten from the second addend",
					"Find the leftover part that remains to add above that ten",
				},
				ThinkPrompt:   "For $28 + 9$, split the $9$ to reach $30$ first. How much do you use? How much is left?",
				WorkedExample: "The bottom number line starts at $28$. The first hop is still $28 + 2 = 30$.\n\nThis time we have $9$ to add. Use $2$ of the $9$ for that hop. That leaves $9 - 2 = 7$ for the next hop.\n\nCheck the split: $2 + 7 = 9$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Add mentally by bridging through the next ten",
				Section: "Add mentally by bridging through the next ten",
				Subgoals: []string{
					"Hop to the next clean ten first",
					"Add the leftover ones cleanly to that ten",
				},
				ThinkPrompt:   "What two hops take you from $35$ to the answer for $35 + 8$? Stop at a ten on the way.",
				WorkedExample: "Start at $35$. The next ten is $40$.\n\n1. Hop $5$ to reach it: $35 + 5 = 40$.\n2. You have used $5$ of the $8$. That leaves $8 - 5 = 3$. Hop $3$ more: $40 + 3 = 43$.\n\nYou added $5 + 3 = 8$ in all. So $35 + 8 = 43$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.sub.double": {
		ConceptID:        "arith.sub.double",
		Diagram:          "/diagrams/arithmetic/sub-double-nightfall.svg",
		DiagramAlt:       "Left box shows 6 ten-rods with 2 crossed out leaving 4 tens (40). Right box shows 8 ones cubes with 5 crossed out leaving 3 ones (3), giving 68 minus 25 equals 43. Footer reminds 64 minus 24 equals 40 keeping the 0 placeholder.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Subtract two-digit numbers without regrouping",
				Section: "Subtract two-digit numbers without regrouping",
				Subgoals: []string{
					"Subtract ones from ones and tens from tens when each top digit is at least as large",
					"Keep 0 in the ones place whenever the ones digits cancel out",
				},
				ThinkPrompt:   "In $64 - 24$, the ones digits match ($4 - 4 = 0$). Why must the answer keep a $0$ in the ones place?",
				WorkedExample: "How can you subtract **$68 - 25$** cleanly in two place-value steps?\n\nLook at the rods and cubes in the diagram:\n- **Ones:** $8 - 5 = \\mathbf{3}$\n- **Tens:** $60 - 20 = \\mathbf{40}$\n- **Combine:** $40 + 3 = \\mathbf{43}$ (check: $43 + 25 = 68$).\n\nWatch the zero-ones case: for **$64 - 24$**, the ones cancel ($4 - 4 = 0$) and $60 - 20 = 40$, so keep the **$0$** placeholder to write **$40$** (not $4$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Solve two-digit subtraction word problems",
				Section: "Solve two-digit subtraction word problems",
				Subgoals: []string{
					"Decide which quantity is the larger total before subtracting",
					"Check take-away and how-many-more stories by adding back",
				},
				ThinkPrompt:   "Maya has $34$ shells and Leo has $79$ shells. Even though $34$ appears first in the sentence, which number do you start from when finding how many more?",
				WorkedExample: "Maya collected **$34$ shells** and Leo collected **$79$ shells**. How many more shells did Leo collect than Maya?\n\nNotice the smaller number came **first** in the sentence! To find how many more, subtract the smaller count from the larger count:\n- Ones: $9 - 4 = 5$\n- Tens: $70 - 30 = 40$\n- Total difference: **$45$ shells** (check: $34 + 45 = 79$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.order_ops.basic": {
		ConceptID:        "arith.order_ops.basic",
		Diagram:          "/diagrams/arithmetic/order-ops-basic-nightfall.svg",
		DiagramAlt:       "Top panel shows 3 loose teal lanterns plus 4 brass crates each holding 2 amber lanterns, totaling 3 plus 8 equals 11 (not 7 times 2 equals 14). Bottom panel shows 20 minus 3 times 4 equals 20 minus 12 equals 8.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:   "Evaluate two-step expressions with multiplication first",
				Section: "Evaluate two-step expressions with multiplication first",
				Subgoals: []string{
					"Multiply equal groups before adding or subtracting loose ones",
					"Apply multiplication first whether it sits on the left or on the right",
				},
				ThinkPrompt:   "A pier has 3 loose lanterns and 4 crates of 2 lanterns each. Is $3 + 4 \\times 2$ equal to 14 or 11?",
				WorkedExample: "Does **$3 + 4 \\times 2$** equal **$14$** or **$11$**?\n\nLook at the lantern picture: there are **$3$ loose lanterns** plus **$4$ crates of $2$ lanterns**!\n- Multiply the crates first: $4 \\times 2 = \\mathbf{8}$ lanterns.\n- Then add the $3$ loose lanterns: $3 + 8 = \\mathbf{11}$ (the exact same total as $4 \\times 2 + 3 = 11$!).\n\nAdding $3 + 4$ first would wrongly turn the $3$ loose lanterns into $3$ full crates ($7 \\times 2 = 14$). Subtraction works the same way: **$20 - 3 \\times 4 = 20 - 12 = 8$**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:   "Match equal-groups stories to two-step expressions",
				Section: "Match equal-groups stories to two-step expressions",
				Subgoals: []string{
					"Connect equal groups in a story to the multiplication term",
					"Decide whether to multiply first or use parentheses to group addition or subtraction inside every equal group",
				},
				ThinkPrompt:   "A table holds 20 lanterns. We pack away 3 crates of 4. Which expression tells how many are left on the table, $20 - 3 \\times 4$ or $(20 - 3) \\times 4$?",
				WorkedExample: "A table holds **$20$ lanterns**, and **$3$ crates of $4$ lanterns** are packed away. Why does **$20 - 3 \\times 4$** match this story instead of $(20 - 3) \\times 4$?\n\nOnly the $3$ crates hold $4$ lanterns each ($3 \\times 4 = 12$ packed away), leaving $20 - 12 = 8$ lanterns on the table. Subtracting $20 - 3$ first mixes loose lanterns with whole crates!\n\nNow compare when parentheses **do** belong: **$3$ crates each start with $20$ lanterns**, and **$4$ lanterns are taken from every crate**. First find what stays in one crate, **$20 - 4 = 16$**. The parentheses tell you to do that step first. Then count all $3$ crates: **$(20 - 4) \\times 3 = 48$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.time.elapsed": {
		ConceptID:        "arith.time.elapsed",
		Diagram:          "/diagrams/arithmetic/time-elapsed-nightfall.svg",
		DiagramAlt:       "Proportional timeline from 2:45 p.m. to 3:20 p.m. First hop bridges 15 minutes to 3:00 p.m. Second hop adds 20 minutes to 3:20 p.m. Total elapsed time is 35 minutes because 1 hour equals 60 minutes.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Find elapsed minutes by bridging to the next hour",
				Section:     "Find elapsed minutes by bridging to the next hour",
				ThinkPrompt: "A workshop starts at 2:45 p.m. and ends at 3:20 p.m. How many minutes pass before 3:00? How many more pass after 3:00?",
				Subgoals: []string{
					"Hop from the start time to the next whole hour (:00) using 60 minutes per hour",
					"Add the remaining minutes after the hour (or subtract minutes directly within the same hour)",
				},
				WorkedExample: "A workshop starts at **2:45 p.m.** and ends at **3:20 p.m.** Why does treating 3:20 and 2:45 like base-10 numbers ($320 - 245 = 75$) give the wrong elapsed time?\n\nBecause **$1$ hour has $60$ minutes, not $100$!** Use the two-hop timeline in the diagram:\n1. Bridge to **3:00 p.m.**: $60 - 45 = \\mathbf{15}$ minutes.\n2. Hop from 3:00 p.m. to 3:20 p.m.: **+$20$ minutes**.\n3. Total elapsed time: **$15 + 20 = 35$ minutes**.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find end times and start times across an hour",
				Section:     "Find end times and start times across an hour",
				ThinkPrompt: "A club starts at 4:40 p.m. and lasts 35 minutes. Why can't the end time be 4:75 p.m.?",
				Subgoals: []string{
					"Hop forward to :00 and add remaining minutes to find an end time",
					"Hop backward to :00 and count back from 60 into the previous hour to find a start time",
				},
				WorkedExample: "Suppose a club starts at **4:40 p.m.** and lasts **$35$ minutes**. When does it end? And if it ended at **5:15 p.m.** after **$35$ minutes**, how do you trace back to the start?\n\n- **Forward:** Use $20$ minutes to reach **5:00 p.m.**, leaving $35 - 20 = 15$ minutes past 5:00 -> **5:15 p.m.** (never 4:75 p.m.!).\n- **Backward:** Hop back $15$ minutes from **5:15 p.m.** to **5:00 p.m.**, then step $20$ minutes ($35 - 15 = 20$) back into the **4** o'clock hour ($60 - 20 = 40$) -> **4:40 p.m.**",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.money.change": {
		ConceptID:        "arith.money.change",
		Diagram:          "/diagrams/arithmetic/money-change-nightfall.svg",
		DiagramAlt:       "Proportional number line from $3.65 to $5.00. First hop counts up 35 cents to $4.00. Second hop adds $1.00 (100 cents) to $5.00. Total change is 135 cents or $1.35.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Count up to find change in cents",
				Section:     "Count up to find change in cents",
				ThinkPrompt: "An item costs \\$3.65. You pay with \\$5.00. To count up from \\$3.65 to \\$4.00, do you add 35 cents or 45 cents?",
				Subgoals: []string{
					"Count up from the price's cents to the next whole dollar (100 cents = $1.00)",
					"Add the remaining whole dollars as hundreds of cents",
				},
				WorkedExample: "An item costs **\\$3.65** and is paid for with a **\\$5.00** bill. Why is counting up faster and safer than subtracting across zeros?\n\nFollow the hops in the diagram:\n1. Count up to **\\$4.00**: $65\\text{¢}$ needs $\\mathbf{35\\text{¢}}$ to reach $\\$1.00$ ($65 + 35 = 100$; adding $45\\text{¢}$ would go $10\\text{¢}$ too far).\n2. Count up from \\$4.00 to **\\$5.00**: **+\\$1.00** ($\\mathbf{100}$ cents).\n3. Total change: $35 + 100 = \\mathbf{135}$ cents (\\$1.35). Check: \\$3.65 + \\$1.35 = \\$5.00.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find dollar-and-cents change for one or two items",
				Section:     "Find dollar-and-cents change for one or two items",
				ThinkPrompt: "A lantern kit costs \\$6.75 paid with a \\$10.00 bill. Is the change \\$4.25 or \\$3.25, and why?",
				Subgoals: []string{
					"If you buy two items, add their prices first",
					"Count the whole dollars left after reaching the next dollar",
				},
				WorkedExample: "A lantern kit costs **\\$6.75** and is paid for with a **\\$10.00** bill. Is the change **\\$4.25** or **\\$3.25**?\n\nCount up in two hops.\n1. Add 25¢ to reach the next whole dollar. **\\$6.75 + 25¢ = \\$7.00**.\n2. From **\\$7.00 to \\$10.00**, count three whole dollars.\n\nYour change is **25¢ + \\$3.00 = \\$3.25**.\n\nCheck by adding it back. **\\$6.75 + \\$3.25 = \\$10.00**.\n\nBuying **two items** (like \\$2.40 and \\$1.35 paid with \\$5.00)? Add their prices first (\\$2.40 + \\$1.35 = \\$3.75), then count up: +25¢ to \\$4.00 and +\\$1.00 to \\$5.00 = **\\$1.25**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Stage 3 Atlas Slice 1: Operations & Algebraic Thinking (4.OA.1-3, 4.OA.5)
	"arith.word.comparison": {
		ConceptID:        "arith.word.comparison",
		Diagram:          "/diagrams/arithmetic/word-comparison-nightfall.svg",
		DiagramAlt:       "Top panel compares Pier A with 1 bar of 6 lanterns against Pier B with 4 equal bars of 6 lanterns totaling 24. Bottom panel contrasts 4 more as one bar of 6 plus a smaller 4-lantern bar totaling 10.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Compare 'times as many' with 'more than'",
				Section:     "Compare 'times as many' with 'more than'",
				ThinkPrompt: "Pier A has 6 lanterns. Pier B has 4 times as many. Should you add 4 to 6 or make 4 groups of 6? Why?",
				Subgoals: []string{
					"Model 'k times as many' with k equal-sized bars and multiply",
					"Contrast 'k times as many' with 'k more than', which adds one extra piece",
				},
				WorkedExample: "Look at the diagram for **Pier A ($6$ lanterns)**:\n\n1. **Times as many (multiplicative):** Pier B has **$4$ times as many** lanterns as Pier A. Draw **$4$ equal bars of $6$**: $4 \\times 6 = \\mathbf{24}$ lanterns.\n2. **More than (additive contrast):** If another pier has **$4$ more** lanterns than Pier A, draw one bar of $6$ plus one extra piece of $4$: $6 + 4 = \\mathbf{10}$ lanterns.\n\nRead the relationship words first — even if the larger pier is mentioned first in the story, **'times as many/long'** makes equal bars while **'more/longer'** adds on.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find the multiplier, the smaller amount or the difference",
				Section:     "Find the multiplier, the smaller amount or the difference",
				ThinkPrompt: "A blue rope is 48 cm long. It is 6 times as long as a red rope. Is the red rope longer or shorter? How can you find its length?",
				Subgoals: []string{
					"Divide to find how many times as many or to find the smaller equal bar",
					"Subtract when the question asks 'how many more' instead of 'how many times as many'",
				},
				WorkedExample: "Ask two questions before you compute: **equal bars or difference?** And **which amount is larger?**\n\n1. **Find the multiplier:** Jar A holds **$35$ shells** and Jar B holds **$5$ shells**. How many **times as many** shells does Jar A hold? Split $35$ into groups of $5$: $35 \\div 5 = \\mathbf{7}$ times as many.\n2. **Find the smaller bar:** A blue rope is **$48$ cm** long, which is **$6$ times as long** as a red rope. The red rope is shorter, so split $48$ into $6$ equal bars: $48 \\div 6 = \\mathbf{8}$ cm.\n3. **Additive contrast:** If a question asks how many **more** shells Jar A holds than Jar B ($35$ vs. $5$), subtract: $35 - 5 = \\mathbf{30}$ more shells (not $7$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve larger and two-step comparison problems",
				Section:     "Solve larger and two-step comparison problems",
				ThinkPrompt: "Harbor Crate has 14 compasses. Lighthouse Crate has 3 times as many. If someone says there are 42 compasses altogether, which crate did they miss?",
				Subgoals: []string{
					"Use 2-digit multiplication or division for larger comparison stories",
					"Combine both bars when a problem asks for the total altogether",
				},
				WorkedExample: "Two ways comparisons grow in Grade 4:\n\n1. **Total altogether:** Harbor Crate has **$14$ compasses** and Lighthouse Crate has **$3$ times as many**. Lighthouse Crate has $3 \\times 14 = 42$ compasses. Together, both crates hold $14 + 42 = \\mathbf{56}$ compasses (that is $1 + 3 = 4$ equal bars of $14$!).\n2. **Two-digit division comparison:** A harbor barge carries **$84$ crates**, which is **$6$ times as many** as a rowboat. Split $84$ into $6$ equal parts: $60 \\div 6 = 10$ and $24 \\div 6 = 4$, so the rowboat carries **$14$ crates** ($6 \\times 14 = 84$).",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"arith.word.multi_step": {
		ConceptID:        "arith.word.multi_step",
		Diagram:          "/diagrams/arithmetic/word-multi-step-nightfall.svg",
		DiagramAlt:       "Step 1 shows 4 equal crate boxes of 12 life vests totaling 48 vests. Step 2 shows subtracting 9 handed-out vests from 48 to leave 39 vests, with a reasonableness check that 39 is less than 48.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Solve stories with two or three steps",
				Section:     "Solve stories with two or three steps",
				ThinkPrompt: "A ferry packs 4 crates of 12 life vests and hands out 9 vests. What should you find first? Will you have more or fewer than 48 vests left?",
				Subgoals: []string{
					"Plan which numbers go together first. Check that your answer makes sense.",
					"If you find two group totals, a third step can add them to answer “How many in all?”",
				},
				WorkedExample: "Follow the two-step strip in the diagram: a ferry packs **$4$ crates of $12$ life vests**, then hands out **$9$ vests**.\n1. **Step 1 (total packed):** $4 \\times 12 = \\mathbf{48}$ life vests.\n2. **Step 2 (take away handed out):** $48 - 9 = \\mathbf{39}$ life vests remain.\n3. **Reasonableness check:** $48 - 9$ is close to $48 - 10 = 38$, so $39$ makes sense (and stopping at $48$ forgets Step 2!).\n\n**Kits:** Each kit uses $6$ top panes and $5$ side panes. Find the panes in one kit ($6 + 5 = 11$), then multiply by the number of kits.\n\n**Three steps:** A shop sells items in packs and boxes. Find how many items came in packs. Find how many came in boxes. Add those totals to find how many in all.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve two-step division and remainder stories",
				Section:     "Solve two-step division and remainder stories",
				ThinkPrompt: "Two boats bring 29 fish and 18 fish. Each crate holds 6 fish. Will 7 full crates hold all the fish or will you need another crate?",
				Subgoals: []string{
					"Complete Step 1 (combine, take away or multiply) before dividing",
					"Interpret remainders honestly: add 1 extra container only when leftovers remain",
				},
				WorkedExample: "Two boats bring **$29$ fish** and **$18$ fish**. Crew members pack **$6$ fish** into each crate. How many crates are needed to pack **ALL** of the fish?\n1. **Step 1 (combine):** $29 + 18 = \\mathbf{47}$ fish.\n2. **Step 2 (divide):** $47 \\div 6 = \\mathbf{7\\text{ R }5}$. Seven full crates hold $42$ fish, leaving $5$ unpacked, so **$1$ more crate** is needed: **$8$ crates**.\n\nCheck exact fits too: if the total had been $48$ fish, $48 \\div 6 = 8$ with **$0$ left over**, so no extra crate would be needed!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Solve three-step budget and length stories",
				Section:     "Solve three-step budget and length stories",
				ThinkPrompt: "A club has \\$200. It buys 3 helmets at \\$28 each and 4 vests at \\$15 each. About how much money will be left?",
				Subgoals: []string{
					"Write down each step's result before moving to Step 2 and Step 3",
					"Read what the question asks (spent vs. left, add vs. subtract) and check reasonableness",
				},
				WorkedExample: "A club budget has **\\$200**. The club buys **$3$ helmets at \\$28 each** and **$4$ vests at \\$15 each**. How many dollars are left?\n1. **Step 1 (helmets):** $3 \\times \\$28 = \\$84$.\n2. **Step 2 (vests & total spent):** $4 \\times \\$15 = \\$60$, so total spent is $\\$84 + \\$60 = \\mathbf{\\$144}$.\n3. **Step 3 (left in budget):** $\\$200 - \\$144 = \\mathbf{\\$56}$ left.\n4. **Reasonableness check:** $3 \\times \\$30 + 4 \\times \\$15 = \\$150$ spent leaves about $\\$50$ — very close to $\\$56$!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Match stories to equations with a letter for the unknown",
				Section:     "Match stories to equations with a letter for the unknown",
				ThinkPrompt: "A ferry packs 4 crates of 12 vests and hands out 9 vests. If n stands for the vests left, why does 4 x 12 - 9 = n match the story instead of (4 + 12) x 9 = n?",
				Subgoals: []string{
					"Use a letter such as n, m or k to stand for the unknown quantity",
					"Choose the equation that matches the exact grouping and operations of the story",
				},
				WorkedExample: "A letter like **$n$** simply holds the spot for the answer you want to find:\n- **Equal groups then take away:** $4$ crates of $12$ vests minus $9$ handed out writes as **$4 \\times 12 - 9 = n$**, so $n = 48 - 9 = \\mathbf{39}$.\n- **Multiply equal groups before adding or subtracting:** Starting with $35$ badges and giving away $4$ packs of $6$ writes as **$35 - 4 \\times 6 = n$** (find $4 \\times 6 = 24$ first, then subtract: $n = 35 - 24 = \\mathbf{11}$).\n- **Combine inside each group first:** If each of $4$ crates holds $12$ large vests and $9$ small vests, parentheses show the sum inside one crate first: **$(12 + 9) \\times 4 = n$**, so $n = 21 \\times 4 = \\mathbf{84}$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"prealg.func.rule": {
		ConceptID:        "prealg.func.rule",
		Diagram:          "/diagrams/arithmetic/pattern-rule-nightfall.svg",
		DiagramAlt:       "Top panel shows the additive pattern starting at 4 with rule add 6 jumping 4, 10, 16, 22, 28 so the 5th number is 28. Bottom panel shows start at 2 multiply by 3 jumping 2, 6, 18, 54 so the 4th number is 54.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Follow a rule to extend a number pattern",
				Section:     "Follow a rule to extend a number pattern",
				ThinkPrompt: "The first three numbers are 4, 10, 16. The rule is 'add 6'. From 16, do you need one more jump or two to reach the 5th number?",
				Subgoals: []string{
					"Apply an add, subtract or multiply rule one step at a time",
					"Track exact term positions (1st, 2nd, 3rd, 4th, 5th...) without stopping early",
				},
				WorkedExample: "Follow the jump strips in the diagram:\n\n1. **Add rule:** Start at **$4$**, rule **'add $6$'** -> $4, 10, 16, 22, \\mathbf{28}$. Counting from the 1st term ($4$), reaching the **5th** number takes $4$ jumps of $+6$: $4 + 4 \\times 6 = \\mathbf{28}$.\n2. **Subtract rule:** Start at **$65$**, rule **'subtract $7$'** -> $65, 58, 51, 44, \\mathbf{37}$ (the 5th number is $37$).\n3. **Multiply rule:** Start at **$2$**, rule **'multiply by $3$'** -> $2, 6, 18, \\mathbf{54}$ (multiply by $3$ each jump, never add $3$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Predict later figures in growing shape and tile patterns",
				Section:     "Predict later figures in growing shape and tile patterns",
				ThinkPrompt: "A banner has 2 permanent corner stars and 4 stars per panel. How many stars are on 5 panels with the corner stars included?",
				Subgoals: []string{
					"Separate constant starting tiles from the tiles added in each new figure",
					"Tell apart equal-step linear growth from n-by-n square growth",
				},
				WorkedExample: "Look closely at **how the shape is built** in each figure:\n\n1. **Tile border:** Figure 1 starts with **$3$ squares** and adds **$2$ squares** each step ($3, 5, 7, 9, \\mathbf{11}$). Figure 5 has $3 + 4 \\times 2 = \\mathbf{11}$ squares.\n2. **Base + panels:** A banner has **$2$ permanent corner stars** plus **$4$ stars per panel** ($6, 10, 14...$). For Figure 5 ($5$ panels), count the corner stars plus $5$ panels: $2 + 5 \\times 4 = \\mathbf{22}$ stars.\n3. **Square figures:** Figure 1 is $1 \\times 1 = 1$ tile, Figure 2 is $2 \\times 2 = 4$ tiles, Figure 3 is $3 \\times 3 = 9$ tiles. Square figures grow by bigger jumps ($+3, +5, +7...$), so Figure 5 is $5 \\times 5 = \\mathbf{25}$ tiles!",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Spot hidden features: even/odd behavior and ones-digit cycles",
				Section:     "Spot hidden features: even/odd behavior and ones-digit cycles",
				ThinkPrompt: "A pattern starts at 3 and follows the rule 'add 5' (an odd step). After 3, is the 2nd number odd or even — and what happens on the 3rd and 4th numbers?",
				Subgoals: []string{
					"Explain why adding an even step keeps every term odd or every term even, while an odd step makes terms alternate",
					"Use repeating ones-digit cycles (add 5, 10, 15 or 20) to predict the ones digit of a far term",
				},
				WorkedExample: "Patterns often have **hidden features** not written directly in the rule:\n\n1. **Even and odd behavior:**\n   - Start at **$7$**, rule **'add $4$'** -> $7, 11, 15, 19...$ Adding an **even** step never changes even/odd, so **every number is odd**.\n   - Start at **$3$**, rule **'add $5$'** -> $3, 8, 13, 18...$ Adding an **odd** step makes the numbers **alternate** (switch back and forth): **odd, even, odd, even**.\n\n2. **Far-term ones-digit prediction (without listing 20 numbers!):**\n   - Start at **$14$**, rule **'add $5$'** -> $14, 19, 24, 29...$ Odd positions (1st, 3rd, 5th...) end in **$4$**; even positions (2nd, 4th, 6th...) end in **$9$**. Since **20 is even**, the 20th number ends in **$9$**!\n   - Start at **$18$**, rule **'add $10$'** -> $18, 28, 38...$ Adding $10$ (or $20$) adds $0$ to the ones place, so the **30th** number still ends in **$8$**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	// Stage 3 Atlas Slice 2: Tenths+Hundredths, Measurement Conversions & Fractional Line Plots (4.NF.5, 4.MD.1-2, 4.MD.4)
	"arith.dec.add": {
		ConceptID:        "arith.dec.add",
		Diagram:          "/diagrams/arithmetic/dec-tenths-hundredths-nightfall.svg",
		DiagramAlt:       "Left panel shows a 10-by-10 hundred-grid with 3 full tenths columns shaded blue equaling 30 hundredths (3/10 = 30/100). Right panel shows 70 shaded hundredths grouped into 7 full tenths columns (70/100 = 7/10).",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Rewrite tenths as hundredths and hundredths as tenths",
				Section:     "Rewrite tenths as hundredths and hundredths as tenths",
				ThinkPrompt: "On a 10-by-10 grid, 3 full columns are shaded. How many hundredths are shaded? Does counting smaller pieces change the shaded area?",
				Subgoals: []string{
					"Multiply both numerator and denominator by 10 to rewrite tenths as hundredths",
					"Divide both numerator and denominator by 10 to rewrite multiples of 10 hundredths as tenths",
				},
				WorkedExample: "Look at the two **$10 \\times 10$ hundred-grids** in the diagram:\n\n1. **Tenths to hundredths:** Each tenth column holds **$10$ hundredths squares**. Multiply both top and bottom by $10$:\n   $$\\frac{3}{10} = \\frac{3 \\times 10}{10 \\times 10} = \\mathbf{\\frac{30}{100}}$$\n2. **Hundredths back to tenths:** Every $10$ hundredths squares make **$1$ full tenth column**. Divide both top and bottom by $10$:\n   $$\\frac{70}{100} = \\frac{70 \\div 10}{100 \\div 10} = \\mathbf{\\frac{7}{10}}$$\n3. **Past $1$ whole:** The same $\\times 10$ and $\\div 10$ rule works on fractions larger than $1$ whole, such as $\\frac{12}{10} = \\frac{120}{100}$ and $\\frac{140}{100} = \\frac{14}{10}$.\n\nAlways check the target denominator first so you know whether to multiply by $10$ or divide by $10$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Add tenths and hundredths with sums less than 1",
				Section:     "Add tenths and hundredths with sums less than 1",
				ThinkPrompt: "Before adding 3/10 and 4/100, why must you change the tenths to hundredths? Would either 7/110 or 7/100 be right?",
				Subgoals: []string{
					"Rewrite the tenths fraction over 100 before adding numerators",
					"Keep denominator 100 regardless of which fraction comes first",
				},
				WorkedExample: "You cannot add tenths and hundredths directly because the pieces are **different sizes** (columns vs. tiny squares):\n\n1. **Single-digit hundredths ($\\frac{3}{10} + \\frac{4}{100}$):**\n   - Rewrite $\\frac{3}{10}$ as $\\frac{30}{100}$.\n   - Add the hundredths: $\\frac{30}{100} + \\frac{4}{100} = \\mathbf{\\frac{34}{100}}$ (not $\\frac{7}{110}$ and not $\\frac{7}{100}$!).\n2. **Hundredths first ($\\frac{25}{100} + \\frac{4}{10}$):**\n   - Only $\\frac{4}{10}$ changes: $\\frac{4}{10} = \\frac{40}{100}$.\n   - Add: $\\frac{25}{100} + \\frac{40}{100} = \\mathbf{\\frac{65}{100}}$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Add tenths and hundredths across 1 whole and in stories",
				Section:     "Add tenths and hundredths across 1 whole and in stories",
				ThinkPrompt: "It rained 7/10 inch in the morning and 45/100 inch in the afternoon. Did more or less than 1 inch fall in all? How can you tell?",
				Subgoals: []string{
					"Combine tenths and hundredths even when the sum crosses 100/100 (1 whole)",
					"Apply tenths-plus-hundredths addition to measurement stories",
				},
				WorkedExample: "A rain gauge collects **$\\frac{7}{10}$ inch** of rain in the morning and **$\\frac{45}{100}$ inch** in the afternoon. How much rain fell altogether?\n\n1. **Rewrite tenths as hundredths:** $\\frac{7}{10} = \\frac{70}{100}$.\n2. **Add the numerators over $100$:** $\\frac{70}{100} + \\frac{45}{100} = \\mathbf{\\frac{115}{100}}$ inch.\n3. **Notice crossing $1$ whole:** Since $\\frac{100}{100} = 1$, $\\frac{115}{100}$ is the same as **$1\\frac{15}{100}$** — write your answer as a fraction (or proper mixed number), never as a decimal when a fraction is requested.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"prealg.measure.convert": {
		ConceptID:        "prealg.measure.convert",
		Diagram:          "/diagrams/arithmetic/measure-convert-nightfall.svg",
		DiagramAlt:       "Top panel shows three 100-cm meter bars plus a 40-cm piece totaling 340 cm (3 m 40 cm = 340 cm). Bottom panel shows two 1,000-m kilometer bars plus a 50-m piece totaling 2,050 m with the placeholder zero highlighted.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Convert metric units (km, m, cm, kg, g, L and mL)",
				Section:     "Convert metric units (km, m, cm, kg, g, L and mL)",
				ThinkPrompt: "A trail is 2 km 50 m long. Someone writes 250 m. How can you tell a zero is missing?",
				Subgoals: []string{
					"Use exact metric factors: 1 m = 100 cm, 1 km = 1,000 m, 1 kg = 1,000 g and 1 L = 1,000 mL",
					"Keep placeholder zeros when adding extra smaller units (e.g., 2 km 50 m = 2,050 m)",
				},
				WorkedExample: "Metric units trade in clean groups of **$100$** or **$1{,}000$**:\n- **$1\\text{ m} = 100\\text{ cm}$** (length)\n- **$1\\text{ km} = 1{,}000\\text{ m}$** (distance), **$1\\text{ kg} = 1{,}000\\text{ g}$** (mass), **$1\\text{ L} = 1{,}000\\text{ mL}$** (liquid volume)\n\nFollow both bars in the diagram:\n1. **$3\\text{ m } 40\\text{ cm}$ to centimeters:** $3 \\times 100 = 300\\text{ cm}$, then $300 + 40 = \\mathbf{340\\text{ cm}}$.\n2. **Placeholder-zero check ($2\\text{ km } 50\\text{ m}$ to meters):** $2 \\times 1{,}000 = 2{,}000\\text{ m}$, then $2{,}000 + 50 = \\mathbf{2{,}050\\text{ m}}$ (keep the $0$ in the hundreds place, never mash digits into $250$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Convert customary length, weight and time units",
				Section:     "Convert customary length, weight and time units",
				ThinkPrompt: "A trip lasts 3 hr 20 min. Is that 320 minutes? How many minutes are in each hour?",
				Subgoals: []string{
					"Use exact customary and time factors: 1 yd = 3 ft, 1 ft = 12 in, 1 lb = 16 oz, 1 hr = 60 min and 1 min = 60 sec",
					"Multiply the larger unit first, then add any leftover smaller units",
				},
				WorkedExample: "Customary and time units do **not** use $100$ — check each exact trade:\n- **$1\\text{ yd} = 3\\text{ ft}$**, **$1\\text{ ft} = 12\\text{ in}$**, **$1\\text{ lb} = 16\\text{ oz}$**\n- **$1\\text{ hr} = 60\\text{ min}$**, **$1\\text{ min} = 60\\text{ sec}$**\n\n1. **$2\\text{ ft } 7\\text{ in}$ to inches:** $2 \\times 12 = 24\\text{ in}$, then $24 + 7 = \\mathbf{31\\text{ in}}$.\n2. **$3\\text{ hr } 20\\text{ min}$ to minutes:** $3 \\times 60 = 180\\text{ min}$, then $180 + 20 = \\mathbf{200\\text{ min}}$ (not $320$!).",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Compare and combine measurements in two steps",
				Section:     "Compare and combine measurements in two steps",
				ThinkPrompt: "One plank measures 2 m 35 cm. Another measures 180 cm. How can you tell which is longer and by how much?",
				Subgoals: []string{
					"Convert mixed units into one matching smaller unit before comparing, adding or subtracting",
					"Read whether the story asks for the combined amount altogether or how much larger one amount is",
				},
				WorkedExample: "A wooden plank measures **$2\\text{ m } 35\\text{ cm}$** and a second plank measures **$180\\text{ cm}$**.\n\n1. **Step 1 (match units first):** $2\\text{ m } 35\\text{ cm} = 2 \\times 100 + 35 = \\mathbf{235\\text{ cm}}$.\n2. **Step 2 (read the question!):**\n   - If asked how many centimeters **longer** the larger plank is: $235 - 180 = \\mathbf{55\\text{ cm}}$.\n   - If asked for their **combined** length **altogether**: $235 + 180 = \\mathbf{415\\text{ cm}}$.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Complete measurement conversion tables",
				Section:     "Complete measurement conversion tables",
				ThinkPrompt: "A table shows 1 ft = 12 in, 2 ft = 24 in and 3 ft = 36 in. What rule turns feet into inches?",
				Subgoals: []string{
					"Spot the constant multiplication rule from the filled rows of a conversion table",
					"Multiply to find the smaller unit or divide to find the missing larger unit",
				},
				WorkedExample: "A conversion table lists equivalent pairs side by side:\n- **Feet to inches:** $1\\text{ ft} = 12\\text{ in}$, $2\\text{ ft} = 24\\text{ in}$, $3\\text{ ft} = 36\\text{ in}$. The rule is **multiply feet by $12$**.\n- **Forward row ($5\\text{ ft} = ?\\text{ in}$):** $5 \\times 12 = \\mathbf{60\\text{ in}}$.\n- **Reverse row ($?\\text{ ft} = 72\\text{ in}$):** Divide by $12$: $72 \\div 12 = \\mathbf{6\\text{ ft}}$.",
				Assets:        []lessons.Asset{},
			},
		},
	},
	"stat.data.line_plot": {
		ConceptID:        "stat.data.line_plot",
		Diagram:          "/diagrams/arithmetic/stat-line-plot-nightfall.svg",
		DiagramAlt:       "A fractional line plot of shell lengths in inches from 0 to 2 by fourths, with empty 0 and 2 endpoints and X-marks stacked above 1/4 (2), 2/4 (1), 1 (3) and 1 3/4 (2), highlighting 8 shells total and the spread from 1/4 to 1 3/4.",
		DiagramMaxHeight: 370,
		KPs: []grade4LessonKP{
			{
				Label:       "Build and read marks on a fractional line plot",
				Section:     "Build and read marks on a fractional line plot",
				ThinkPrompt: "On a shell plot, three X-marks sit at 1 inch and two are farther right. Which marks count for lengths of at least 1 inch?",
				Subgoals: []string{
					"Build a line plot from a measurement list by placing one X-mark above the matching fraction tick for each item",
					"Tell apart 'at least' (includes the value) from 'more than' and 'less than' (excludes it)",
				},
				WorkedExample: "Look at the **shell-length line plot** in the diagram (scale $0$ to $2$ inches by $\\frac{1}{4}$):\n- **Build the plot:** Place **one X** above the matching tick for each measurement. Here we have $2$ shells at $\\frac{1}{4}$, $1$ at $\\frac{2}{4}$, $3$ at $1$ and $2$ at $1\\frac{3}{4}$ (**$8$ shells in all**).\n- **At least $1$ inch:** Include the $3$ marks on $1$ plus the $2$ marks above $1$: $3 + 2 = \\mathbf{5}$ shells.\n- **More than $1$ inch:** Count only marks to the right of $1$: **$2$ shells**.\n- **Less than $1$ inch:** Count only marks to the left of $1$: $2 + 1 = \\mathbf{3}$ shells.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find the difference or sum of the longest and shortest marks",
				Section:     "Find the difference or sum of the longest and shortest marks",
				ThinkPrompt: "The shell plot has stacks at 1/4, 2/4, 1 and 1 3/4 inches. Cover the stack at 1 3/4. How far apart are the shortest and longest shells left?",
				Subgoals: []string{
					"Locate the shortest and longest plotted X-marks (ignoring empty axis endpoints)",
					"Subtract for the difference or add for the combined length, regrouping across 1 whole when needed",
				},
				WorkedExample: "Cover the rightmost stack in the diagram. Find the first and last ticks that still have X-marks. The stack at $\\frac{2}{4}$ sits between them.\n\n- The shortest shell is $\\frac{1}{4}$ inch long.\n- The longest shell left is $1$ inch long.\n- Their **spread** is $1 - \\frac{1}{4} = \\frac{3}{4}$ inch. Count three jumps of $\\frac{1}{4}$.\n\nUncover the stack. The longest shell is $1\\frac{3}{4}$ inches long again. The spread returns to $1\\frac{3}{4} - \\frac{1}{4} = 1\\frac{1}{2}$ inches.\n\nTo find the **combined length** of the longest and shortest shells, add:\n\n$$1\\frac{3}{4} + \\frac{1}{4} = 1 + \\frac{4}{4} = \\mathbf{2}$$\n\nFour fourths make another whole inch.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Find total lengths and compare stacks on a line plot",
				Section:     "Find total lengths and compare stacks on a line plot",
				ThinkPrompt: "Two shells each measure 1 3/4 inches. Is their total more or less than 3 inches? How do you know?",
				Subgoals: []string{
					"Add every X-mark's fractional length inside a stack (repeated addition)",
					"Combine or compare two stack totals carefully depending on what the question asks",
				},
				WorkedExample: "Each X-mark in a stack adds that tick's length once.\n\nThe two shells at $1\\frac{3}{4}$ inches give two whole inches and six fourths:\n\n$$1\\frac{3}{4} + 1\\frac{3}{4} = 2 + \\frac{6}{4} = 3\\frac{2}{4} = \\mathbf{3\\frac{1}{2}}$$\n\nFour fourths make a whole, with two fourths left. The total is **more than 3 inches**.\n\nNow compare stacks. The two shells at $\\frac{1}{4}$ inch total $\\frac{1}{4} + \\frac{1}{4} = \\frac{2}{4}$ inch. How much longer are the two $1\\frac{3}{4}$-inch shells together than the two $\\frac{1}{4}$-inch shells together? $3\\frac{2}{4} - \\frac{2}{4} = \\mathbf{3}$ inches.",
				Assets:        []lessons.Asset{},
			},
			{
				Label:       "Ask numerical questions, collect whole-number data and read graphs",
				Section:     "Ask numerical questions, collect whole-number data and read graphs",
				ThinkPrompt: "If you ask classmates 'What is your favorite sport?' vs 'How many hours do you practice each week?', which question collects numerical data?",
				Subgoals: []string{
					"Tell apart numerical survey questions (counts or measurements) from categorical questions (labels or preferences)",
					"Collect whole-number survey observations onto a line plot and interpret scaled bar graphs",
				},
				WorkedExample: "Data investigations start with the right question and display:\n- **Numerical data:** Ask for a **number**, like minutes read or plant height in cm.\n- **Categorical data:** Ask for a **label**, like favorite color or sport.\n- **Collect observations:** Stack one **X** above each student's whole-number answer on a line plot.\n- **Read a scaled bar graph (including half-steps):** Suppose each grid line counts by **$4$** books. If Monday's bar lands on the **$12$** line and Tuesday's bar stops **halfway between $4$ and $8$**, Tuesday represents **$6$** books (halfway between $4$ and $8$ adds half of $4$, which is $2$). To find how many more books Monday has than Tuesday, subtract: **$12 - 6 = 6$ books**.",
				Assets:        []lessons.Asset{},
			},
		},
	},
}

var grade4LanternFallbackLesson = grade4LessonSpec{
	ConceptID:        "arith.mult.double",
	Diagram:          "/diagrams/arithmetic/mult-double-nightfall.svg",
	DiagramAlt:       "6 rows of 23 lights. Each row has 20 round lights and 3 diamonds. The 120 round lights and 18 diamonds make 138 lights in all.",
	DiagramMaxHeight: 350,
	KPs: []grade4LessonKP{
		{
			Label:       "Multiply a 2-digit number by a 1-digit number using partial products",
			Section:     "Multiply a 2-digit number by a 1-digit number using partial products",
			ThinkPrompt: "To find 6 × 23, someone splits 23 into 20 + 3, finds 6 × 20 = 120 and then adds 3 to get 123. What part did they forget to multiply by 6?",
			Subgoals: []string{
				"Break the two-digit number into its tens and ones",
				"Multiply BOTH the tens part and the ones part by the one-digit number, then add the two partial products",
			},
			WorkedExample: "For **$6 \\times 23$**, break $23$ into **$20 + 3$** and multiply **each** part by $6$:\n- Tens part: $6 \\times 20 = 120$ ($12$ tens, not $12$ ones!)\n- Ones part: $6 \\times 3 = 18$\n- Add the two parts: $120 + 18 = \\mathbf{138}$.\n\nWhen the ones digit is $0$ (like $50 \\times 6$), multiply the tens directly: $5\\text{ tens} \\times 6 = 30\\text{ tens} = 300$.",
			Assets:        []lessons.Asset{},
		},
	},
}

func grade4LessonSpecFor(conceptID string) (grade4LessonSpec, bool) {
	if conceptID == "arith.mult.double" {
		return grade4LanternFallbackLesson, true
	}
	spec, ok := grade4ReviewedLessons[conceptID]
	return spec, ok
}
