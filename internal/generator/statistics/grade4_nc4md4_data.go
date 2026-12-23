package statistics

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

type g4SurveySpec struct {
	topic       string
	wantKind    string // "numerical" or "categorical"
	correct     string
	distractors [3]string
	expl        string
}

// g4SurveyQuestionPool covers 20 distinct NC.4.MD.4 survey-design prompts split
// evenly (10 numerical, 10 categorical). Every item uses balanced phrasing across
// all four options (avoiding "How many" as a sole cue for numerical questions).
var g4SurveyQuestionPool = []g4SurveySpec{
	// 10 numerical-target prompts with balanced key-length ranks (2 shortest, 6 middle, 2 longest).
	{
		topic:    "reading habits in fourth grade",
		wantKind: "numerical",
		correct:  "What total number of books did each fourth grader finish this month?",
		distractors: [3]string{
			"What favorite book genre did each student pick?",
			"What library author name does each student like best?",
			"How would each student describe a cozy reading spot at home?",
		},
		expl: "A numerical question yields number answers you can measure or count (such as number of books). Genre, author name and reading spot are categories.",
	},
	{
		topic:    "school lunches",
		wantKind: "numerical",
		correct:  "What number of minutes does each student spend at lunch?",
		distractors: [3]string{
			"What favorite cafeteria meal did each student pick?",
			"What main drink choice does each fourth grader pick at lunch?",
			"How would each student describe the flavor of cafeteria pizza?",
		},
		expl: "Minutes spent eating lunch produces numerical data (whole-number measurements). Meal choice, drink choice and flavor descriptions are categorical.",
	},
	{
		topic:    "after-school sports",
		wantKind: "numerical",
		correct:  "What number of hours does each student practice each week?",
		distractors: [3]string{
			"What favorite team sport does each student play?",
			"What team uniform color does each student in class like best?",
			"How does each student usually prefer to travel to weekend games?",
		},
		expl: "Practice hours per week is numerical data because every answer is a measurable number. Sport, color and travel mode are categories.",
	},
	{
		topic:    "classroom plants",
		wantKind: "numerical",
		correct:  "What is the height in cm of each bean plant?",
		distractors: [3]string{
			"What petal color grows on each flower near the window?",
			"What leaf shape best describes each plant on the sunny shelf?",
			"How would each student name the plant species in the window box?",
		},
		expl: "Height in centimeters is a numerical measurement. Color, leaf shape and species name are categorical labels.",
	},
	{
		topic:    "family pets",
		wantKind: "numerical",
		correct:  "What is the weight in pounds of each neighborhood dog?",
		distractors: [3]string{
			"What breed name fits each neighborhood dog?",
			"What favorite pet animal would each fourth-grade student pick?",
			"How would each owner describe the fur color of a family pet?",
		},
		expl: "Weight in pounds yields numerical data. Breed, favorite animal and fur color are categories.",
	},
	{
		topic:    "getting to school",
		wantKind: "numerical",
		correct:  "What is the distance in blocks from each student's home to school?",
		distractors: [3]string{
			"What travel method does each student use?",
			"What favorite part of the morning route does each student enjoy?",
			"How would each student describe the weather on the walk?",
		},
		expl: "Distance in blocks is a numerical measurement. Travel method, favorite part and weather description are categorical.",
	},
	{
		topic:    "playground games",
		wantKind: "numerical",
		correct:  "What jump-rope count does each student reach in one try?",
		distractors: [3]string{
			"What favorite recess game does each student choose?",
			"What playground zone does each fourth grader visit most at recess?",
			"How does each student prefer to choose teams for recess kickball?",
		},
		expl: "Jump-rope count produces whole-number numerical data. Favorite game, zone and team-picking style are categories.",
	},
	{
		topic:    "weather observations",
		wantKind: "numerical",
		correct:  "What afternoon temperature in degrees occurs each school day?",
		distractors: [3]string{
			"What sky condition word fits each afternoon?",
			"What favorite season of the year does each student name in class?",
			"How would each student describe the afternoon breeze outside?",
		},
		expl: "Temperature in degrees is a numerical measurement. Sky condition, favorite season and breeze descriptions are categories.",
	},
	{
		topic:    "music practice",
		wantKind: "numerical",
		correct:  "What number of songs did each student learn?",
		distractors: [3]string{
			"What musical instrument does each student hope to try next year?",
			"What favorite music style does each student enjoy in band class?",
			"How would each student describe the mood of the concert piece?",
		},
		expl: "The number of songs learned is numerical data. Instrument, music style and mood are categorical.",
	},
	{
		topic:    "backpacks in class",
		wantKind: "numerical",
		correct:  "What number of pencils sits inside each student's case?",
		distractors: [3]string{
			"What outside color covers each school backpack?",
			"What brand emblem is stitched onto each student's school backpack?",
			"How would each student describe the pattern printed on a lunchbox?",
		},
		expl: "Counting pencils gives numerical data. Backpack color, emblem and lunchbox pattern are categories.",
	},

	// 10 categorical-target prompts with balanced key-length ranks (2 shortest, 6 middle, 2 longest).
	{
		topic:    "reading habits in fourth grade",
		wantKind: "categorical",
		correct:  "What favorite book genre does each student prefer?",
		distractors: [3]string{
			"What number of chapters did each student read last weekend?",
			"What total page count appears on the book on each desk?",
			"What number of minutes does each student spend reading before bed?",
		},
		expl: "Book genre places each answer into a category (such as mystery or fantasy). Chapters, pages and minutes are numerical data.",
	},
	{
		topic:    "school lunches",
		wantKind: "categorical",
		correct:  "What favorite fruit does each student choose at lunch?",
		distractors: [3]string{
			"What number of grapes sits in each lunchbox?",
			"What cost in cents appears on each snack sold in the cafeteria?",
			"What number of ounces fits inside each student's water bottle?",
		},
		expl: "Favorite fruit produces category labels (such as apple or orange). Counts of grapes, cents and ounces are numerical data.",
	},
	{
		topic:    "after-school hobbies",
		wantKind: "categorical",
		correct:  "What after-school club does each fourth-grade student want to join?",
		distractors: [3]string{
			"What number of days per week does each student attend?",
			"What length in minutes does each club meeting last?",
			"What total number of fourth graders signed up for each club?",
		},
		expl: "Club name is a category label. Days per week, minutes and total student counts are numerical data.",
	},
	{
		topic:    "classroom science",
		wantKind: "categorical",
		correct:  "What type of rock did each student bring to science lab?",
		distractors: [3]string{
			"What mass in grams did the scale show?",
			"What length in millimeters did each student measure on a rock?",
			"What number of rocks fits inside each student's specimen box?",
		},
		expl: "Rock type (such as granite or quartz) is categorical data. Mass, length and rock count are numerical.",
	},
	{
		topic:    "family pets",
		wantKind: "categorical",
		correct:  "What kind of pet would each student like to adopt?",
		distractors: [3]string{
			"What age in years is each family pet?",
			"What number of pets lives in each fourth-grade student's home?",
			"What number of cups of food does each family pet eat weekly?",
		},
		expl: "Kind of pet (such as cat, dog or turtle) is categorical data. Age, pet count and cups of food are numerical.",
	},
	{
		topic:    "getting to school",
		wantKind: "categorical",
		correct:  "What main way does each student travel to school?",
		distractors: [3]string{
			"What travel time in minutes does each morning trip take?",
			"What number of stops occurs along each morning school bus route?",
			"What distance in miles separates each student's home from school?",
		},
		expl: "Way of getting to school (bus, car, bike or walk) is categorical data. Time, stops and distance are numerical.",
	},
	{
		topic:    "field trips",
		wantKind: "categorical",
		correct:  "What museum exhibit does each student want to visit first?",
		distractors: [3]string{
			"What ticket price in dollars applies to each room?",
			"What number of steps leads from the lobby to each exhibit?",
			"What number of minutes will our class spend inside each room?",
		},
		expl: "Exhibit name is a category. Ticket price, step count and minutes are numerical measurements.",
	},
	{
		topic:    "favorite seasons",
		wantKind: "categorical",
		correct:  "What favorite season of the year does each fourth-grade student pick?",
		distractors: [3]string{
			"What number of rainy days happened in April?",
			"What high temperature in degrees occurred on Friday?",
			"What number of inches of rainfall fell during each month?",
		},
		expl: "Season name (spring, summer, fall or winter) is categorical data. Rainy-day counts, temperature and rainfall inches are numerical.",
	},
	{
		topic:    "art supplies",
		wantKind: "categorical",
		correct:  "What favorite paint color does each student pick in art?",
		distractors: [3]string{
			"What number of brushes sits in each bin?",
			"What width in inches measures each student's poster paper?",
			"What number of markers stays inside each table supply tray?",
		},
		expl: "Paint color is a category label. Brush counts, paper width and marker counts are numerical data.",
	},
	{
		topic:    "school shoes",
		wantKind: "categorical",
		correct:  "What shoe fastener style does each student wear today?",
		distractors: [3]string{
			"What shoe length in cm fits each student?",
			"What number of pairs of sneakers does each student own at home?",
			"What number of eyelets runs along one side of each sneaker?",
		},
		expl: "Fastener style (laces, straps or slip-on) is categorical data. Length, pair count and eyelet count are numerical.",
	},
}

// grade4WholeNumberDataProblem serves NC.4.MD.4 KP 4 inside stat.data.line_plot:
//   - Branch 0 (1/3): Pose a numerical vs categorical survey question (50/50 split)
//   - Branch 1 (1/3): Collect and record whole-number survey observations onto an
//     interactive line plot ("Make a line plot (... by 1)")
//   - Branch 2 (1/3): Represent and interpret whole-number data on a scaled bar graph
func grade4WholeNumberDataProblem(kp int) generator.Problem {
	switch rand.Intn(3) {
	case 0:
		sp := g4SurveyQuestionPool[rand.Intn(len(g4SurveyQuestionPool))]
		opts := []string{sp.correct, sp.distractors[0], sp.distractors[1], sp.distractors[2]}
		perm := rand.Perm(4)
		shuffled := make([]string, 4)
		correctIdx := 0
		for i, src := range perm {
			shuffled[i] = opts[src]
			if src == 0 {
				correctIdx = i
			}
		}
		letters := [4]string{"A", "B", "C", "D"}
		stem := fmt.Sprintf("A fourth-grade class is planning a survey about %s. Which survey question will collect %s data?",
			sp.topic, sp.wantKind)
		q := fmt.Sprintf("%s\n\nA) %s\n\nB) %s\n\nC) %s\n\nD) %s",
			stem, shuffled[0], shuffled[1], shuffled[2], shuffled[3])
		return generator.Problem{
			Question:    q,
			Answer:      shuffled[correctIdx],
			Explanation: sp.expl,
			KPOrdinal:   kp,
			Facts: map[string]string{
				"kind":          "survey_" + sp.wantKind,
				"answer_letter": letters[correctIdx],
			},
		}

	case 1:
		// Collect and record whole-number survey observations onto a whole-number line plot.
		type wholeSurveyTheme struct {
			subject string
			unit    string
			lo      int
			hi      int
		}
		themes := []wholeSurveyTheme{
			{"weekly reading", "books", 0, 6},
			{"home animals", "pets", 0, 5},
			{"track practice", "laps", 1, 7},
			{"desk supplies", "pencils", 2, 8},
			{"soccer tallies", "goals", 0, 6},
		}
		th := themes[rand.Intn(len(themes))]
		// Pick 3 or 4 distinct whole-number values in [lo, hi] and 5..7 total observations.
		allVals := make([]int, 0, th.hi-th.lo+1)
		for v := th.lo; v <= th.hi; v++ {
			allVals = append(allVals, v)
		}
		rand.Shuffle(len(allVals), func(i, j int) { allVals[i], allVals[j] = allVals[j], allVals[i] })
		numDistinct := 3 + rand.Intn(2)
		if numDistinct > len(allVals) {
			numDistinct = len(allVals)
		}
		chosen := append([]int(nil), allVals[:numDistinct]...)
		sort.Ints(chosen)
		counts := make(map[int]int, len(chosen))
		for _, v := range chosen {
			counts[v] = 1
		}
		targetTotal := 5 + rand.Intn(3) // 5, 6 or 7 observations
		for tot := len(chosen); tot < targetTotal; tot++ {
			pick := rand.Intn(len(chosen))
			for tries := 0; tries < len(chosen) && counts[chosen[pick]] >= 3; tries++ {
				pick = (pick + 1) % len(chosen)
			}
			counts[chosen[pick]]++
		}
		raw := make([]string, 0, targetTotal)
		ansParts := make([]string, 0, len(chosen))
		for _, v := range chosen {
			lbl := strconv.Itoa(v)
			c := counts[v]
			ansParts = append(ansParts, fmt.Sprintf("%s:%d", lbl, c))
			for k := 0; k < c; k++ {
				raw = append(raw, lbl)
			}
		}
		rand.Shuffle(len(raw), func(i, j int) { raw[i], raw[j] = raw[j], raw[i] })
		ans := strings.Join(ansParts, ", ")
		q := fmt.Sprintf("Make a line plot (%s in %s, scale %d to %d by 1) for these %d survey observations: %s. Place one X above the matching whole number for each observation.",
			th.subject, th.unit, th.lo, th.hi, len(raw), strings.Join(raw, ", "))
		expl := fmt.Sprintf("Tally how many students gave each whole-number response and stack that many X-marks above its number: %s.", ans)
		return generator.Problem{
			Question:    q,
			Answer:      ans,
			Explanation: expl,
			KPOrdinal:   kp,
			Facts: map[string]string{
				"kind":        "build_whole_plot",
				"den":         "1",
				"total_marks": strconv.Itoa(len(raw)),
				"answer":      ans,
			},
		}

	default:
		// Scaled bar graph whole-number representation and interpretation (scale by 2, 4 or 5).
		type barTheme struct {
			title string
			unit  string
			cats  [4]string
		}
		themes := []barTheme{
			{"books read by fourth graders", "books", [4]string{"Mon", "Tue", "Wed", "Thu"}},
			{"cans collected for the food drive", "cans", [4]string{"Room A", "Room B", "Room C", "Room D"}},
			{"laps walked at recess", "laps", [4]string{"Red", "Blue", "Green", "Gold"}},
			{"stickers earned in math lab", "stickers", [4]string{"Week 1", "Week 2", "Week 3", "Week 4"}},
		}
		th := themes[rand.Intn(len(themes))]
		scales := []int{2, 4, 5}
		step := scales[rand.Intn(len(scales))]
		// Pick 4 distinct bar heights in [2*step, 8*step] (mix of full steps and half-steps when step is even).
		vals := make([]int, 4)
		used := map[int]bool{}
		for i := 0; i < 4; i++ {
			for {
				mult := 2 + rand.Intn(7) // 2..8
				v := mult * step
				if step == 2 && rand.Intn(3) == 0 {
					v++ // half-step (odd value between gridlines on scale-by-2)
				} else if step == 4 && rand.Intn(3) == 0 {
					v += 2 // half-step on scale-by-4
				}
				if !used[v] {
					used[v] = true
					vals[i] = v
					break
				}
			}
		}
		parts := make([]string, 4)
		total := 0
		for i := 0; i < 4; i++ {
			parts[i] = fmt.Sprintf("%s: %d", th.cats[i], vals[i])
			total += vals[i]
		}
		hdr := fmt.Sprintf("Scaled bar graph (%s, scale by %d): %s.", th.title, step, strings.Join(parts, " | "))

		// Pick two distinct indices i1, i2 with vals[i1] > vals[i2]
		i1, i2 := 0, 1
		perm := rand.Perm(4)
		i1, i2 = perm[0], perm[1]
		if vals[i1] < vals[i2] {
			i1, i2 = i2, i1
		}

		switch rand.Intn(4) {
		case 0:
			diff := vals[i1] - vals[i2]
			q := fmt.Sprintf("%s How many more %s are in %s than in %s?", hdr, th.unit, th.cats[i1], th.cats[i2])
			expl := fmt.Sprintf("Read both bars from the scale: %s has %d and %s has %d. Subtract: %d - %d = %d %s.",
				th.cats[i1], vals[i1], th.cats[i2], vals[i2], vals[i1], vals[i2], diff, th.unit)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(diff), Explanation: expl, KPOrdinal: kp,
				Facts: map[string]string{"kind": "bar_more", "scale": strconv.Itoa(step), "answer": strconv.Itoa(diff)},
			}
		case 1:
			diff := vals[i1] - vals[i2]
			q := fmt.Sprintf("%s How many fewer %s are in %s than in %s?", hdr, th.unit, th.cats[i2], th.cats[i1])
			expl := fmt.Sprintf("Read both bars from the scale: %s has %d and %s has %d. Subtract: %d - %d = %d fewer %s.",
				th.cats[i2], vals[i2], th.cats[i1], vals[i1], vals[i1], vals[i2], diff, th.unit)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(diff), Explanation: expl, KPOrdinal: kp,
				Facts: map[string]string{"kind": "bar_fewer", "scale": strconv.Itoa(step), "answer": strconv.Itoa(diff)},
			}
		case 2:
			comb := vals[i1] + vals[i2]
			q := fmt.Sprintf("%s How many %s are in %s and %s combined?", hdr, th.unit, th.cats[i1], th.cats[i2])
			expl := fmt.Sprintf("Read both bars from the scale: %s has %d and %s has %d. Add: %d + %d = %d %s.",
				th.cats[i1], vals[i1], th.cats[i2], vals[i2], vals[i1], vals[i2], comb, th.unit)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(comb), Explanation: expl, KPOrdinal: kp,
				Facts: map[string]string{"kind": "bar_two_sum", "scale": strconv.Itoa(step), "answer": strconv.Itoa(comb)},
			}
		default:
			q := fmt.Sprintf("%s How many %s are shown on the bar graph in all?", hdr, th.unit)
			expl := fmt.Sprintf("Add all four bars from the scale: %d + %d + %d + %d = %d %s in all.",
				vals[0], vals[1], vals[2], vals[3], total, th.unit)
			return generator.Problem{
				Question: q, Answer: strconv.Itoa(total), Explanation: expl, KPOrdinal: kp,
				Facts: map[string]string{"kind": "bar_total", "scale": strconv.Itoa(step), "answer": strconv.Itoa(total)},
			}
		}
	}
}
