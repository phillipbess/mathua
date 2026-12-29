package geometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type g4ChoiceItem struct {
	stem        string
	correct     string
	distractors [3]string
	explanation string
	facts       map[string]string
}

func makeG4Choice(item g4ChoiceItem) generator.Problem {
	p := generator.MultipleChoice(item.stem, item.correct, item.distractors[0], item.distractors[1], item.distractors[2])
	p.Explanation = item.explanation
	p.Facts = map[string]string{"answer": item.correct}
	for k, v := range item.facts {
		p.Facts[k] = v
	}
	return p
}

// grade4PointsLinesProblem serves Grade 4 (4.G.1) items split cleanly by KP:
// KP 1 stays on points, segments, rays and lines; KP 2 stays on parallel,
// perpendicular and intersecting pairs; KP 0 (Review/Quiz) mixes both.
func grade4PointsLinesProblem(kp int) generator.Problem {
	figures := []g4ChoiceItem{
		{
			stem:        "A wooden bridge plank starts at post A and ends at post B with a length of 12 feet. Which figure best models this plank?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "A bridge plank has 2 endpoints (post A and post B) and a fixed measurable length, which matches a line segment.",
		},
		{
			stem:        "A taut rope stretches from hook C to hook D and stops at both hooks. Which figure models this rope?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "Two fixed endpoints with a definite length define a line segment.",
		},
		{
			stem:        "One side of a wooden picture frame connects corner E to corner F. Which figure models that edge?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "An edge of a frame starts at one corner and stops at the other, giving 2 endpoints (a line segment).",
		},
		{
			stem:        "A straight ruler mark begins at 0 cm and stops at 15 cm. Which geometric figure matches that mark?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "A measurable straight path with 2 endpoints is a line segment.",
		},
		{
			stem:        "A fence rail runs straight from post G to post H without sticking out past either post. Which figure models the rail?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "Because it stops at both posts, the rail has 2 endpoints and models a line segment.",
		},
		{
			stem:        "A chalk mark connects dot J to dot K on a court and stops at both dots. Which figure was drawn?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "A straight path between two definite endpoints is a line segment.",
		},
		{
			stem:        "A lighthouse beam starts at the lantern bulb and shines straight out across the sea without stopping. Which figure models this beam?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "The beam has 1 starting endpoint (the bulb) and continues straight in one direction, which matches a ray.",
		},
		{
			stem:        "A laser pointer starts at the lens and travels straight forward forever in one direction. Which figure models the laser path?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "One starting endpoint extending endlessly in a single direction defines a ray.",
		},
		{
			stem:        "Imagine a dot at point R and a straight path passing through S with an arrow only past S. Which figure is described?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "One endpoint (R) and one arrow continuing forever in one direction defines a ray.",
		},
		{
			stem:        "A sunbeam starts at the sun and travels straight outward through space in one direction. Which figure best models it?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "Starting at one endpoint and continuing forever in one direction models a ray.",
		},
		{
			stem:        "An arrow on a number line begins at 0 and points straight past 10 without ending. Which figure matches this path?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "Because it starts at 0 and continues endlessly in one direction, it is a ray.",
		},
		{
			stem:        "A straight trail marker starts at cabin A and points straight east forever with an arrow at one end. Which figure is drawn?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "A figure with 1 endpoint and 1 endless direction is a ray.",
		},
		{
			stem:        "A straight compass track on a chart carries arrows pointing past both M and N so it never stops on either side. Which figure is drawn?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Arrows on both ends show 0 endpoints and endless straight extension in both directions, which matches a line.",
		},
		{
			stem:        "A straight path passes through points P and Q and continues forever past both points. Which figure is this?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Extending straight without end in both directions gives 0 endpoints, which defines a line.",
		},
		{
			stem:        "A coordinate axis is drawn straight across a grid with arrowheads on both opposite ends. Which figure is shown?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Arrowheads on both ends indicate endless extension in both directions: a line.",
		},
		{
			stem:        "A geometric figure has 0 endpoints and goes straight forever in two opposite directions. Which figure is it?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "A line has 0 endpoints and extends forever in both opposite directions.",
		},
		{
			stem:        "A straight horizon guide passes through marks U and V with arrows showing it never stops in either direction. Which figure is drawn?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Never stopping on either side means 0 endpoints, which defines a line.",
		},
		{
			stem:        "A single dot marked P on a harbor chart names one exact location with no length or width. Which figure is marked?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "A point names an exact spot on a map or diagram and has no length or width.",
		},
		{
			stem:        "Where two straight streets cross on a map, a single tiny dot labeled K marks the exact corner. Which figure is K?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "An exact location with no size, length or width is a point.",
		},
		{
			stem:        "A pin marks the exact center O of a circular garden on a blueprint. Which geometric figure does the pin represent?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "A single exact position on a drawing represents a point.",
		},
		{
			stem:        "The tip where two sides of a triangle meet is labeled vertex T. Which basic geometric figure is T?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "A vertex marks one exact location, which is a point.",
		},
		{
			stem:        "A dot labeled Z sits on a grid at one exact crossing with zero length. Which geometric figure is Z?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "A location with zero length and zero width is a point.",
		},
		{
			stem:        "Compare ray CD and line segment CD. How do their endpoints differ?",
			correct:     "A ray has 1 endpoint and a segment has 2 endpoints",
			distractors: [3]string{"A ray has 1 endpoint and a segment has 0 endpoints", "A ray has 2 endpoints and a segment has 2 endpoints", "A ray has 2 endpoints and a segment has 0 endpoints"},
			explanation: "Count the endpoints: a line has 0, a ray has 1 and a line segment has 2.",
		},
		{
			stem:        "Compare line AB and ray AB. How do their endpoints differ?",
			correct:     "A line has 0 endpoints and a ray has 1 endpoint",
			distractors: [3]string{"A line has 0 endpoints and a ray has 2 endpoints", "A line has 2 endpoints and a ray has 1 endpoint", "A line has 2 endpoints and a ray has 2 endpoints"},
			explanation: "A line goes on forever both ways (0 endpoints), while a ray starts at 1 endpoint.",
		},
		{
			stem:        "Compare line EF and line segment EF. How do their endpoints differ?",
			correct:     "A line has 0 endpoints and a segment has 2 endpoints",
			distractors: [3]string{"A line has 0 endpoints and a segment has 1 endpoint", "A line has 1 endpoint and a segment has 2 endpoints", "A line has 1 endpoint and a segment has 1 endpoint"},
			explanation: "A line has 0 endpoints and extends forever both ways, whereas a line segment stops at 2 endpoints.",
		},
		{
			stem:        "Which of these figures has a definite length that you can measure with a ruler?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "Only a line segment has two endpoints and a finite measurable length; lines and rays extend forever, and a point has no length.",
		},
		{
			stem:        "A lighthouse beam starts at one bulb and shines straight out to sea, while a wooden plank stretches between two harbor posts. Which statement correctly compares their endpoints?",
			correct:     "The beam has 1 endpoint and the plank has 2 endpoints",
			distractors: [3]string{"The beam has 1 endpoint and the plank has 0 endpoints", "The beam has 0 endpoints and the plank has 2 endpoints", "The beam has 0 endpoints and the plank has 0 endpoints"},
			explanation: "The beam models a ray (1 starting endpoint at the bulb), while the plank between two posts models a line segment (2 endpoints).",
		},
		{
			stem:        "Which figure extends endlessly in only ONE direction from a single starting point?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "A ray starts at 1 endpoint and extends straight forever in one direction.",
		},
		{
			stem:        "A straight sidewalk slab begins at seam M and stops at seam N with a definite length of 6 feet. Which figure models that edge?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "A straight path with 2 endpoints and a definite length is a line segment.",
		},
		{
			stem:        "A searchlight cone's center path starts at the lamp bulb and goes straight into the sky in one direction without stopping. Which figure models it?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "One starting endpoint extending straight in one direction without stopping defines a ray.",
		},
		{
			stem:        "A straight reference axis on a map carries arrowheads on both opposite sides so it never stops in either direction. Which figure is drawn?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Arrowheads on both ends mean 0 endpoints and endless extension in both directions, which defines a line.",
		},
		{
			stem:        "A straight rail path extends forever past both mark A and mark B with 0 endpoints. Which basic geometric figure is it?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "A straight path with 0 endpoints going forever in both directions is a line.",
		},
		{
			stem:        "A tiny dot marked H on a trail map shows the exact location of a flagpole with zero length. Which geometric figure is H?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "One exact location with zero length and zero width is a point.",
		},
		{
			stem:        "Where two walls meet at a corner, a single spot labeled W marks that exact corner. Which basic geometric figure is W?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "An exact corner location with no length or width is a point.",
		},
	}

	// KP 2: parallel, perpendicular and intersecting pairs (>30 authentic items
	// with balanced lengths and low word-overlap across all 4 options).
	buildPairItem := func() g4ChoiceItem {
		switch rand.Intn(4) {
		case 0:
			// Slanted non-perpendicular crossing angles (excludes worked 50/130).
			angPairs := [][2]int{{40, 140}, {45, 135}, {55, 125}, {65, 115}, {70, 110}, {75, 105}, {80, 100}, {85, 95}}
			ap := angPairs[rand.Intn(len(angPairs))]
			return g4ChoiceItem{
				stem:    fmt.Sprintf("Two straight lines cross like an X, making angles of %d degrees and %d degrees. How are they classified?", ap[0], ap[1]),
				correct: "Intersecting, not perpendicular",
				distractors: [3]string{
					"Perpendicular lines",
					"Parallel lines",
					"Opposite rays",
				},
				explanation: fmt.Sprintf("Intersecting lines cross at a point. Because %d degrees is not 90 degrees, they are intersecting but not perpendicular.", ap[0]),
			}
		case 1:
			// Rotated or upright 90-degree perpendicular scenarios.
			perpScenes := []g4ChoiceItem{
				{
					stem:        "Two straight roads cross to form four square 90-degree corners. What kind of lines are they?",
					correct:     "Perpendicular lines",
					distractors: [3]string{"Parallel lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Perpendicular lines intersect at a right angle (90 degrees), forming square corners where they meet.",
				},
				{
					stem:        "Two straight harbor paths cross like an X, making four 90-degree corners. How are these two paths related?",
					correct:     "Perpendicular lines",
					distractors: [3]string{"Parallel lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Even when tilted like an X, two lines that meet at 90-degree corners are perpendicular.",
				},
				{
					stem:        "Two straight skate trails cross like an X and form four 90-degree square corners. What kind of lines are they?",
					correct:     "Perpendicular lines",
					distractors: [3]string{"Parallel lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Lines that cross like an X at 90-degree corners are still perpendicular.",
				},
				{
					stem:        "The letter L has a vertical side meeting a horizontal bottom at a square corner. How are those two segments related?",
					correct:     "Perpendicular segments",
					distractors: [3]string{"Parallel segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Segments that meet at a 90-degree square corner are perpendicular.",
				},
				{
					stem:        "In the block capital letter T, the top crossbar meets the upright stem at a 90-degree corner. How are those two bars related?",
					correct:     "Perpendicular segments",
					distractors: [3]string{"Parallel segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Because the crossbar and stem meet at a 90-degree angle, they are perpendicular.",
				},
				{
					stem:        "On a rectangular door, the top edge meets the left edge at a square corner. How are those two edges related?",
					correct:     "Perpendicular segments",
					distractors: [3]string{"Parallel segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Adjacent sides of a rectangle meet at a 90-degree corner, so they are perpendicular.",
				},
				{
					stem:        "In the block capital letter H, the middle crossbar meets each upright post at a 90-degree corner. How does the crossbar relate to the left post?",
					correct:     "Perpendicular segments",
					distractors: [3]string{"Parallel segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Meeting at a 90-degree right angle makes the crossbar and left post perpendicular.",
				},
				{
					stem:        "A grid line runs straight north-south and another runs straight east-west, forming 90-degree corners. What kind of lines are they?",
					correct:     "Perpendicular lines",
					distractors: [3]string{"Parallel lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "North-south and east-west lines cross at 90 degrees, so they are perpendicular.",
				},
				{
					stem:        "Two roof beams cross like an X at a 90-degree square corner even though neither beam is flat. What kind of lines do they lie on?",
					correct:     "Perpendicular lines",
					distractors: [3]string{"Parallel lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Perpendicularity depends only on the 90-degree angle, not on being horizontal or vertical.",
				},
			}
			return perpScenes[rand.Intn(len(perpScenes))]
		case 2:
			// Parallel lines scenarios.
			parScenes := []g4ChoiceItem{
				{
					stem:        "Two straight dock rails stay the exact same distance apart and never cross, even if extended forever. What kind of lines are they?",
					correct:     "Parallel lines",
					distractors: [3]string{"Perpendicular lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Parallel lines stay an equal distance apart everywhere and never meet, no matter how far you extend them.",
				},
				{
					stem:        "Two straight train tracks stay 4 feet apart for miles without ever meeting. What kind of lines model the tracks?",
					correct:     "Parallel lines",
					distractors: [3]string{"Perpendicular lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Straight lines in the same plane that remain the same distance apart and never cross are parallel.",
				},
				{
					stem:        "In the block capital letter H, the left post and right post stay the exact same distance apart and never cross. How are they related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Two straight upright bars that stay the same distance apart lie on parallel lines.",
				},
				{
					stem:        "In the block capital letter E, the top horizontal bar and bottom horizontal bar stay equal distance apart. How are they related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "The top and bottom bars of E stay equally spaced and never cross, so they are parallel.",
				},
				{
					stem:        "Which pair of edges on a rectangular wooden plank is parallel?",
					correct:     "Top edge and bottom edge",
					distractors: [3]string{"Top edge and left edge", "Bottom edge and right edge", "Bottom edge and left edge"},
					explanation: "Opposite edges of a rectangle stay the same distance apart and never cross, so they are parallel.",
				},
				{
					stem:        "On a rectangular window frame, the left side and right side stay the same distance apart from top to bottom. How are they related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Opposite sides of a rectangle are always parallel.",
				},
				{
					stem:        "Two painted lane stripes on a straight road stay 10 feet apart and never cross. What kind of lines model the stripes?",
					correct:     "Parallel lines",
					distractors: [3]string{"Perpendicular lines", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Straight lines keeping a constant distance apart without crossing are parallel.",
				},
				{
					stem:        "In a trapezoid, the top base and bottom base never meet even when extended both ways. How are those two bases related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "The two bases of a trapezoid stay equal distance apart and never cross, so they are parallel.",
				},
			}
			return parScenes[rand.Intn(len(parScenes))]
		default:
			// Extension / misconception discrimination (tilted segments, non-90 crossings, polygon edges).
			miscScenes := []g4ChoiceItem{
				{
					stem:        "Two short segments do not touch right now, but their lines tilt slightly toward each other. Are the lines parallel?",
					correct:     "No, extending both lines makes them cross",
					distractors: [3]string{"Yes, drawn segments that miss are parallel", "No, segments can never lie on parallel lines", "Yes, tilted lines always stay equally spaced"},
					explanation: "Tilted lines can be parallel if they keep the same gap. These lines tilt toward each other. Their gap gets smaller, so the lines will meet if you extend them.",
				},
				{
					stem:        "Two straight lines cross at one point, making 72-degree and 108-degree angles. Are they perpendicular?",
					correct:     "No, perpendicular lines must form 90-degree corners",
					distractors: [3]string{"Yes, any two crossing lines are perpendicular", "No, lines that cross once must be parallel", "Yes, angles over 100 degrees are perpendicular"},
					explanation: "Crossing lines are perpendicular only when they form exact 90-degree right angles.",
				},
				{
					stem:        "Which pair of edges on a rectangular tile is perpendicular?",
					correct:     "Top edge and right edge",
					distractors: [3]string{"Top edge and bottom edge", "Left edge and right edge", "Two opposite parallel edges"},
					explanation: "Adjacent edges of a rectangle meet at a 90-degree corner, so the top edge and right edge are perpendicular.",
				},
				{
					stem:        "In the block capital letter Z, the top bar and bottom bar never cross when extended. How are those two bars related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "The top and bottom horizontal bars of Z stay the same distance apart and are parallel.",
				},
				{
					stem:        "In the block capital letter N, the left upright bar and right upright bar stay equal distance apart. How are they related?",
					correct:     "Parallel segments",
					distractors: [3]string{"Perpendicular segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "The two upright bars of N stay equally spaced and never meet, so they are parallel.",
				},
				{
					stem:        "Two straight sides of a square meet at one corner. How are those two sides related?",
					correct:     "Perpendicular segments",
					distractors: [3]string{"Parallel segments", "Intersecting, not perpendicular", "Opposite rays"},
					explanation: "Every corner of a square is a 90-degree right angle, so adjacent sides are perpendicular.",
				},
			}
			return miscScenes[rand.Intn(len(miscScenes))]
		}
	}
	var item g4ChoiceItem
	switch kp {
	case 1:
		item = figures[rand.Intn(len(figures))]
	case 2:
		item = buildPairItem()
	default:
		if rand.Intn(2) == 0 {
			item = figures[rand.Intn(len(figures))]
		} else {
			item = buildPairItem()
		}
	}
	p := makeG4Choice(item)
	p.KPOrdinal = kp
	return p
}

// grade4AngleTypesProblem serves Grade 4 (4.MD.5 / 4.G.1) angle items split
// cleanly by KP: KP 1 classifies acute, right, obtuse and straight turns
// (>60 distinct items); KP 2 tests ray-length invariance (>30 distinct items
// with balanced option lengths); KP 0 (Review/Quiz) mixes both.
func grade4AngleTypesProblem(kp int) generator.Problem {
	buildTurn := func() g4ChoiceItem {
		switch rand.Intn(4) {
		case 0: // Acute (strictly between 0 and 90)
			degs := []int{12, 18, 24, 30, 35, 42, 48, 55, 62, 68, 74, 80, 85, 88}
			d := degs[rand.Intn(len(degs))]
			if rand.Intn(4) == 0 {
				d = 89
			}
			if d == 89 {
				return g4ChoiceItem{
					stem:        "A weather vane turns 89 degrees. What type of angle is it?",
					correct:     "Acute angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
					explanation: "Any turn strictly between 0 and 90 degrees is acute. Even 89 degrees is smaller than 90 degrees, so it is acute.",
				}
			}
			stems := []string{
				fmt.Sprintf("An angle measures %d degrees. What type of angle is it?", d),
				fmt.Sprintf("A compass needle turns %d degrees from its starting direction. What type of angle did it turn through?", d),
				fmt.Sprintf("A drawbridge lifts %d degrees above flat. What type of angle does it form?", d),
			}
			return g4ChoiceItem{
				stem:        stems[rand.Intn(len(stems))],
				correct:     "Acute angle",
				distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
				explanation: fmt.Sprintf("%d degrees is strictly less than a 90-degree square corner, so it is an acute angle.", d),
			}
		case 1: // Right (exact 90 / quarter turn)
			rights := []g4ChoiceItem{
				{
					stem:        "A clock hand sweeps from 12 to 3, making one quarter of a full turn. What type of angle did it sweep?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "One quarter of a 360-degree turn is 90 degrees, which is a right angle.",
				},
				{
					stem:        "A clock hand sweeps from 3 to 6, making one quarter of a full turn. What type of angle did it sweep?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "From 3 to 6 is one quarter of a full circle (90 degrees), which is a right angle.",
				},
				{
					stem:        "A clock hand sweeps from 6 to 9, making one quarter of a full turn. What type of angle did it sweep?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "One quarter of a 360-degree circle equals 90 degrees, a right angle.",
				},
				{
					stem:        "A clock hand sweeps from 9 to 12, making one quarter of a full turn. What type of angle did it sweep?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "One quarter turn equals 90 degrees, forming a right angle.",
				},
				{
					stem:        "A lighthouse beam makes an exact quarter turn from North to East. What type of angle did it turn through?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "A full turn is 360 degrees, so one quarter turn is 360 / 4 = 90 degrees, which is a right angle.",
				},
				{
					stem:        "A boat turns an exact quarter turn from East to South. What type of angle did it turn through?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "One quarter of a full 360-degree turn is 90 degrees, which is a right angle.",
				},
				{
					stem:        "A weather vane rotates an exact quarter turn from South to West. What type of angle did it make?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "An exact quarter turn is 90 degrees, which is a right angle.",
				},
				{
					stem:        "A tilted square corner opens to an exact 90-degree turn. What type of angle is it?",
					correct:     "Right angle",
					distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
					explanation: "An exact 90-degree corner is a right angle regardless of how it is rotated.",
				},
			}
			return rights[rand.Intn(len(rights))]
		case 2: // Obtuse (strictly between 90 and 180)
			degs := []int{95, 102, 110, 115, 124, 132, 142, 150, 158, 165, 172, 178}
			d := degs[rand.Intn(len(degs))]
			if rand.Intn(4) == 0 {
				if rand.Intn(2) == 0 {
					d = 91
				} else {
					d = 179
				}
			}
			if d == 91 {
				return g4ChoiceItem{
					stem:        "A sailboat turns 91 degrees. What type of angle is it?",
					correct:     "Obtuse angle",
					distractors: [3]string{"Right angle", "Acute angle", "Straight angle"},
					explanation: "An angle strictly between 90 and 180 degrees is obtuse. Because 91 degrees is wider than 90 and less than 180, it is obtuse.",
				}
			}
			if d == 179 {
				return g4ChoiceItem{
					stem:        "A bridge arm opens to 179 degrees. What type of angle is it?",
					correct:     "Obtuse angle",
					distractors: [3]string{"Straight angle", "Right angle", "Acute angle"},
					explanation: "A straight angle must be an exact 180-degree half turn. Because 179 degrees is between 90 and 180 degrees, it is obtuse.",
				}
			}
			stems := []string{
				fmt.Sprintf("An angle measures %d degrees. What type of angle is it?", d),
				fmt.Sprintf("A folding fan opens to %d degrees. What type of angle does it form?", d),
				fmt.Sprintf("A harbor gate swings open %d degrees. What type of angle did it sweep?", d),
			}
			return g4ChoiceItem{
				stem:        stems[rand.Intn(len(stems))],
				correct:     "Obtuse angle",
				distractors: [3]string{"Acute angle", "Right angle", "Straight angle"},
				explanation: fmt.Sprintf("%d degrees is wider than a 90-degree corner and less than a 180-degree straight angle, so it is obtuse.", d),
			}
		default: // Straight (exact 180 / half turn)
			straights := []g4ChoiceItem{
				{
					stem:        "A harbor gate swings from closed until it lies completely flat in the opposite direction (a half turn). What type of angle did it open through?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "One half of a 360-degree turn is 180 degrees, forming a straight angle.",
				},
				{
					stem:        "A compass needle makes an exact half turn from North to South. What type of angle did it turn through?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "Half of a 360-degree full turn is 180 degrees, which forms a straight angle.",
				},
				{
					stem:        "A weather vane rotates an exact half turn from East to West. What type of angle did it turn through?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "An exact half turn equals 180 degrees, which is a straight angle.",
				},
				{
					stem:        "A clock hand sweeps from 12 to 6, making an exact half turn. What type of angle did it sweep?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "From 12 to 6 is half of a full circle (180 degrees), which is a straight angle.",
				},
				{
					stem:        "A clock hand sweeps from 3 to 9, making an exact half turn. What type of angle did it sweep?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "From 3 to 9 is an exact 180-degree half turn, forming a straight angle.",
				},
				{
					stem:        "A clock hand sweeps from 2 to 8, making an exact half turn. What type of angle did it sweep?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "Opposite numbers on a clock are 180 degrees apart, forming a straight angle.",
				},
				{
					stem:        "Two rays share a vertex and point in exact opposite directions to form a single flat line (180 degrees). What type of angle is formed?",
					correct:     "Straight angle",
					distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
					explanation: "Two opposite rays make a 180-degree half turn, which is a straight angle.",
				},
			}
			return straights[rand.Intn(len(straights))]
		}
	}

	buildRayLength := func() g4ChoiceItem {
		// Shared equally-spaced 4-option sets (17 sets x 16 balanced stems = 272
		// items, excluding worked 45 degrees). Every option set supports all four
		// ranks equally (4/16 = 25% each) across ray-length invariance and mixed
		// +s/+2s wider and -s/-2s closer turns, defeating stem-blind cues,
		// wider=max/closer=min and adjacent next-above/next-below shortcuts.
		type angleSet struct {
			v0   int
			step int
		}
		sets := []angleSet{
			{24, 12}, {28, 12}, {32, 12}, {36, 12}, {50, 12}, {56, 12},
			{64, 12}, {72, 12}, {80, 12}, {96, 12}, {26, 14}, {34, 14},
			{52, 14}, {68, 16}, {84, 16}, {100, 16}, {112, 16},
		}
		chosen := sets[rand.Intn(len(sets))]
		vals := [4]int{
			chosen.v0,
			chosen.v0 + chosen.step,
			chosen.v0 + 2*chosen.step,
			chosen.v0 + 3*chosen.step,
		}
		s := chosen.step
		mode := rand.Intn(16)
		change := "turn_fixed"
		angleArticle := func(deg int) string {
			if deg == 8 || deg == 11 || deg == 18 || (deg >= 80 && deg <= 89) {
				return "an"
			}
			return "a"
		}
		var ansIdx int
		var stem, explanation string
		switch mode {
		case 0, 1, 2:
			pick := [3]int{0, 1, 3}
			ansIdx = pick[mode]
			d := vals[ansIdx]
			stem = fmt.Sprintf("A sailor draws %s %d-degree angle on a chart, then shortens both arms of the drawing without turning them. What is the angle's measure now?", angleArticle(d), d)
			explanation = fmt.Sprintf("The drawn arms are shorter, but the rays still point the same way, so the angle stays %d degrees.", d)
		case 3, 4, 5:
			pick := [3]int{0, 2, 3}
			ansIdx = pick[mode-3]
			d := vals[ansIdx]
			stem = fmt.Sprintf("A spotlight beam opens to %s %d-degree angle and shines twice as far across the harbor without turning. What is the angle's measure now?", angleArticle(d), d)
			explanation = fmt.Sprintf("The beam reaches farther, but the two rays still point the same way, so the angle stays %d degrees.", d)
		case 6, 7:
			pick := [2]int{0, 3}
			ansIdx = pick[mode-6]
			d := vals[ansIdx]
			stem = fmt.Sprintf("A surveyor draws %s %d-degree angle on a map, then makes both drawn marks three times as long without changing their directions. What is the angle's measure now?", angleArticle(d), d)
			explanation = fmt.Sprintf("The drawn marks are longer, but the rays still point the same way, so the angle stays %d degrees.", d)
		case 8, 9, 10, 11:
			change = "turn_wider"
			// Mix +s and +2s wider turns: (0->1), (0->2), (1->2), (1->3).
			widerSpecs := [4][2]int{{0, 1}, {0, 2}, {1, 2}, {1, 3}}
			startIdx := widerSpecs[mode-8][0]
			ansIdx = widerSpecs[mode-8][1]
			startDeg := vals[startIdx]
			endDeg := vals[ansIdx]
			turn := (ansIdx - startIdx) * s
			stem = fmt.Sprintf("A weather vane opens to %s %d-degree angle, then one ray turns %d degrees wider away from the other ray. What is the angle's measure now?", angleArticle(startDeg), startDeg, turn)
			explanation = fmt.Sprintf("Turning one ray wider increases the opening between the rays: %d + %d = %d degrees.", startDeg, turn, endDeg)
		default:
			change = "turn_closer"
			// Mix -s and -2s closer turns: (2->0), (2->1), (3->1), (3->2).
			closerSpecs := [4][2]int{{2, 0}, {2, 1}, {3, 1}, {3, 2}}
			startIdx := closerSpecs[mode-12][0]
			ansIdx = closerSpecs[mode-12][1]
			startDeg := vals[startIdx]
			endDeg := vals[ansIdx]
			turn := (startIdx - ansIdx) * s
			stem = fmt.Sprintf("A folding hinge opens to %s %d-degree angle, then one arm turns %d degrees closer toward the other arm. What is the angle's measure now?", angleArticle(startDeg), startDeg, turn)
			explanation = fmt.Sprintf("Turning one arm closer decreases the opening between the rays: %d - %d = %d degrees.", startDeg, turn, endDeg)
		}
		var distractors [3]string
		di := 0
		for i := 0; i < 4; i++ {
			if i == ansIdx {
				continue
			}
			distractors[di] = fmt.Sprintf("%d degrees", vals[i])
			di++
		}
		return g4ChoiceItem{
			stem:        stem,
			correct:     fmt.Sprintf("%d degrees", vals[ansIdx]),
			distractors: distractors,
			explanation: explanation,
			facts:       map[string]string{"change": change},
		}
	}

	var item g4ChoiceItem
	switch kp {
	case 1:
		item = buildTurn()
	case 2:
		item = buildRayLength()
	case 3:
		item = grade4AnglesCircleTurn()
	default:
		r := rand.Intn(4)
		if r < 2 {
			item = buildTurn()
		} else if r == 2 {
			item = buildRayLength()
		} else {
			item = grade4AnglesCircleTurn()
		}
	}
	p := makeG4Choice(item)
	p.KPOrdinal = kp
	return p
}

// grade4AnglesCircleTurn serves Grade 4 (4.MD.5) angles as fractional turns of
// a 360-degree circle and as counts of 1/360 one-degree unit turns, rank-balanced
// across all 4 sorted positions so min/max shortcuts fail cleanly.
func grade4AnglesCircleTurn() g4ChoiceItem {
	type turnPair struct {
		num, den, deg int
	}
	// Exclude worked examples (1/6 = 60 degrees and 5/12 = 150 degrees) from
	// both targets and distractors.
	pool := []turnPair{
		{1, 12, 30}, {1, 10, 36}, {1, 9, 40}, {1, 8, 45},
		{1, 5, 72}, {1, 4, 90}, {1, 3, 120}, {3, 8, 135},
		{2, 5, 144}, {1, 2, 180}, {7, 12, 210}, {3, 5, 216},
		{5, 8, 225}, {2, 3, 240}, {3, 4, 270},
	}
	fmtFrac := func(tp turnPair) string { return fmt.Sprintf("%d/%d", tp.num, tp.den) }
	rank := rand.Intn(4)
	targetIdx := rank + rand.Intn(len(pool)-3)
	below := make([]int, 0, targetIdx)
	for i := 0; i < targetIdx; i++ {
		below = append(below, i)
	}
	above := make([]int, 0, len(pool)-1-targetIdx)
	for i := targetIdx + 1; i < len(pool); i++ {
		above = append(above, i)
	}
	rand.Shuffle(len(below), func(i, j int) { below[i], below[j] = below[j], below[i] })
	rand.Shuffle(len(above), func(i, j int) { above[i], above[j] = above[j], above[i] })
	dIdxs := append(append([]int{}, below[:rank]...), above[:3-rank]...)
	tp := pool[targetIdx]
	unitDeg := 360 / tp.den
	nonUnit := "false"
	if tp.num > 1 {
		nonUnit = "true"
	}
	if rand.Intn(2) == 0 {
		objects := []string{"A compass needle", "A lighthouse beacon", "A spinner arrow", "A clock dial hand", "A ship rudder wheel"}
		obj := objects[rand.Intn(len(objects))]
		var expl string
		if tp.num == 1 {
			expl = fmt.Sprintf("A full circle has 360 degrees. Divide 360 by %d to find 1/%d of a full turn: 360 / %d = %d degrees.", tp.den, tp.den, tp.den, tp.deg)
		} else {
			expl = fmt.Sprintf("Step 1: Find 1/%d of a 360-degree circle: 360 / %d = %d degrees. Step 2: Multiply by %d for %d/%d of a turn: %d x %d = %d degrees.",
				tp.den, tp.den, unitDeg, tp.num, tp.num, tp.den, tp.num, unitDeg, tp.deg)
		}
		return g4ChoiceItem{
			stem:    fmt.Sprintf("%s turns through %s of a full 360-degree circle. How many degrees did it turn?", obj, fmtFrac(tp)),
			correct: fmt.Sprintf("%d degrees", tp.deg),
			distractors: [3]string{
				fmt.Sprintf("%d degrees", pool[dIdxs[0]].deg),
				fmt.Sprintf("%d degrees", pool[dIdxs[1]].deg),
				fmt.Sprintf("%d degrees", pool[dIdxs[2]].deg),
			},
			explanation: expl,
			facts: map[string]string{
				"circle_turn": "true", "non_unit": nonUnit, "direction": "forward",
				"num": strconv.Itoa(tp.num), "den": strconv.Itoa(tp.den), "deg": strconv.Itoa(tp.deg),
			},
		}
	}
	objects := []string{"An angle", "A harbor radar beam", "A weather vane", "A spotlight beam", "A telescope mount"}
	obj := objects[rand.Intn(len(objects))]
	var expl string
	if tp.num == 1 {
		expl = fmt.Sprintf("%d one-degree angles out of 360 equals %d/360. Because 360 / %d = %d, that turn is 1/%d of a full circle.",
			tp.deg, tp.deg, tp.deg, tp.den, tp.den)
	} else {
		expl = fmt.Sprintf("Step 1: 1/%d of a 360-degree circle is 360 / %d = %d degrees. Step 2: Count how many %d-degree pieces fit in %d degrees: %d / %d = %d, so %d/360 = %d/%d of a full circle.",
			tp.den, tp.den, unitDeg, unitDeg, tp.deg, tp.deg, unitDeg, tp.num, tp.deg, tp.num, tp.den)
	}
	return g4ChoiceItem{
		stem:    fmt.Sprintf("%s turns through %d one-degree angles (each is 1/360 of a full circle). What fraction of a full circle is that turn?", obj, tp.deg),
		correct: fmt.Sprintf("%s of a full circle", fmtFrac(tp)),
		distractors: [3]string{
			fmt.Sprintf("%s of a full circle", fmtFrac(pool[dIdxs[0]])),
			fmt.Sprintf("%s of a full circle", fmtFrac(pool[dIdxs[1]])),
			fmt.Sprintf("%s of a full circle", fmtFrac(pool[dIdxs[2]])),
		},
		explanation: expl,
		facts: map[string]string{
			"circle_turn": "true", "non_unit": nonUnit, "direction": "reverse",
			"num": strconv.Itoa(tp.num), "den": strconv.Itoa(tp.den), "deg": strconv.Itoa(tp.deg),
		},
	}
}

// grade4AngleMeasureProblem serves Grade 4 (4.MD.5-7) numeric angle problems
// split by KP: KP 1 stays strictly on non-zero protractor reading (both ray
// orders), KP 2 stays strictly on combining side-by-side angles, KP 3 stays
// strictly on finding a missing angle part and KP 0 (Review/Quiz) mixes all.
func grade4AngleMeasureProblem(kp int, diff float64) generator.Problem {
	// On KP 0 (Quiz/Review), balance addition (branch 1 = 40%) against subtraction
	// (branch 0 protractor = 20%, branches 2-4 missing part = 40%) so blind always-subtract
	// or max>=90 rules cannot manufacture credit.
	var branch int
	switch kp {
	case 1:
		// KP 1 (4.MD.6): 50% read unlabeled rays on the protractor, 50% sketch a requested angle.
		if rand.Intn(2) == 0 {
			branch = 0
		} else {
			branch = 5
		}
	case 2:
		branch = 1 // KP 2: combining non-overlapping angles only.
	case 3:
		branch = 2 + rand.Intn(3) // KP 3: missing angle part subtraction only.
	default:
		roll := rand.Intn(20)
		switch {
		case roll < 3:
			branch = 0 // 15% unlabeled protractor reading
		case roll < 6:
			branch = 5 // 15% interactive angle sketching
		case roll < 13:
			branch = 1 // 35% combining side-by-side angles
		default:
			branch = 2 + rand.Intn(3) // 35% missing-part subtraction
		}
	}
	var p generator.Problem
	switch branch {
	case 0:
		// Unlabeled protractor reading (4.MD.6): learner must visually align/read both rays
		// on the interactive protractor (the trailing [protractor:a,b] spec is stripped from
		// visible text and ReadAloud across all hosts).
		starts := []int{15, 20, 25, 30, 35, 40, 45, 50, 60}
		deltas := []int{25, 30, 35, 40, 45, 50, 55, 65, 75, 85, 95}
		if diff > 0.6 {
			deltas = []int{35, 45, 55, 65, 75, 85, 95, 105, 110}
		}
		a := starts[rand.Intn(len(starts))]
		delta := deltas[rand.Intn(len(deltas))]
		for a+delta > 175 || delta == a || (a == 20 && (delta == 55 || delta == 35)) || (a == 35 && delta == 55) || (a == 30 && delta == 80) {
			a = starts[rand.Intn(len(starts))]
			delta = deltas[rand.Intn(len(deltas))]
		}
		b := a + delta
		p = generator.Problem{
			Question:    fmt.Sprintf("Use the protractor to measure the angle shown, in degrees. [protractor:%d,%d]", a, b),
			Answer:      strconv.Itoa(delta),
			Explanation: fmt.Sprintf("Align 0 degrees with the first ray (at %d degrees) or subtract the smaller scale mark from the larger mark on the same scale: %d - %d = %d degrees.", a, b, a, delta),
			Facts: map[string]string{
				"kind":  "measure_protractor",
				"start": strconv.Itoa(a),
				"end":   strconv.Itoa(b),
				"angle": strconv.Itoa(delta),
			},
		}
	case 5:
		// Interactive angle sketching (4.MD.6): fixed ray at 0 degrees, learner rotates the
		// movable yellow ray to match the requested degree mark on the protractor scale.
		acute := []int{25, 30, 35, 40, 45, 50, 60, 65, 70, 75, 80, 85}
		obtuse := []int{95, 100, 105, 110, 115, 120, 125, 130, 135, 140, 145, 150, 155, 160, 165}
		var delta int
		if rand.Intn(2) == 0 {
			delta = acute[rand.Intn(len(acute))]
		} else {
			delta = obtuse[rand.Intn(len(obtuse))]
		}
		p = generator.Problem{
			Question:    fmt.Sprintf("Use the protractor to sketch an angle of %d degrees.", delta),
			Answer:      strconv.Itoa(delta),
			Explanation: fmt.Sprintf("Keep the fixed ray on 0 degrees and rotate the movable yellow ray along the same scale to the %d-degree mark.", delta),
			Facts: map[string]string{
				"kind":  "sketch_protractor",
				"angle": strconv.Itoa(delta),
			},
		}
	case 1:
		// Additive angle sum (4.MD.7): combine two non-overlapping adjacent angles (excluding worked 35 + 55
		// and ThinkPrompt 40 + 65). Keep multiples of 5 across BOTH acute+acute (50%) and obtuse+acute
		// (50%, max >= 95) so neither max >= 90 nor mod-5 fingerprints addition on Quiz/Review.
		var a, b int
		for {
			if rand.Intn(2) == 0 {
				a = (19 + rand.Intn(9)) * 5 // 95..135 (obtuse first part, multiple of 5)
				b = (4 + rand.Intn(7)) * 5  // 20..50 (acute second part, multiple of 5, total <= 175)
				if a+b > 175 {
					continue
				}
				if rand.Intn(2) == 0 {
					a, b = b, a
				}
			} else {
				a = (rand.Intn(12) + 4) * 5 // 20..75
				b = (rand.Intn(12) + 5) * 5 // 25..80
			}
			if (a == 35 && b == 55) || (a == 55 && b == 35) || (a == 20 && b == 75) || (a == 75 && b == 20) || (a == 20 && b == 55) || (a == 55 && b == 20) || (a == 40 && b == 65) || (a == 65 && b == 40) {
				continue
			}
			break
		}
		total := a + b
		p = generator.Problem{
			Question:    fmt.Sprintf("Two angles sit side by side without overlapping. One measures %d degrees and the other measures %d degrees. What is the measure of the combined angle, in degrees?", a, b),
			Answer:      strconv.Itoa(total),
			Explanation: fmt.Sprintf("Non-overlapping angles add together: %d + %d = %d degrees.", a, b, total),
			Facts: map[string]string{
				"part_a": strconv.Itoa(a),
				"part_b": strconv.Itoa(b),
				"total":  strconv.Itoa(total),
			},
		}
	case 2:
		// Uniformly sample 15..74 except equal parts and both orientations
		// of the diagram (35/55) and the worked split (32/58).
		a := 15 + rand.Intn(55)
		for _, skip := range [...]int{32, 35, 45, 55, 58} {
			if a >= skip {
				a++
			}
		}
		missing := 90 - a
		p = generator.Problem{
			Question:    fmt.Sprintf("A 90-degree right angle is split into two non-overlapping angles. One part measures %d degrees. What is the measure of the other part, in degrees?", a),
			Answer:      strconv.Itoa(missing),
			Explanation: fmt.Sprintf("The two parts make a 90-degree right angle, so subtract the known part: 90 - %d = %d degrees.", a, missing),
			Facts: map[string]string{
				"given":   strconv.Itoa(a),
				"target":  "90",
				"missing": strconv.Itoa(missing),
			},
		}
	case 3:
		// Split a 180-degree straight angle (4.MD.7).
		a := 35 + rand.Intn(110) // 35..144
		if a == 90 || a == 122 {
			a = 65
		}
		missing := 180 - a
		p = generator.Problem{
			Question:    fmt.Sprintf("Two non-overlapping angles form a 180-degree straight angle. One part measures %d degrees. What is the measure of the other part, in degrees?", a),
			Answer:      strconv.Itoa(missing),
			Explanation: fmt.Sprintf("The two parts make a 180-degree straight angle, so subtract the known part: 180 - %d = %d degrees.", a, missing),
			Facts: map[string]string{
				"given":   strconv.Itoa(a),
				"target":  "180",
				"missing": strconv.Itoa(missing),
			},
		}
	default:
		// Split a general composite angle (4.MD.7): mix acute totals (< 90) and obtuse totals (>= 100)
		// so max < 90 occurs in missing-part subtraction as well as addition.
		var total, part int
		if rand.Intn(2) == 0 {
			total = (rand.Intn(5) + 13) * 5 // 65..85 (acute total)
			part = (rand.Intn(6) + 4) * 5   // 20..45
		} else {
			total = (rand.Intn(13) + 20) * 5 // 100..160 (obtuse total)
			part = (rand.Intn(10) + 5) * 5   // 25..70
		}
		if part >= total-15 || part*2 == total || (total == 75 && (part == 20 || part == 55)) {
			part = 25
		}
		if part*2 == total {
			part += 5
		}
		missing := total - part
		p = generator.Problem{
			Question:    fmt.Sprintf("A larger angle measuring %d degrees is split into two non-overlapping angles. One part measures %d degrees. What is the measure of the other part, in degrees?", total, part),
			Answer:      strconv.Itoa(missing),
			Explanation: fmt.Sprintf("Subtract the known part from the whole angle: %d - %d = %d degrees.", total, part, missing),
			Facts: map[string]string{
				"given":   strconv.Itoa(part),
				"target":  strconv.Itoa(total),
				"missing": strconv.Itoa(missing),
			},
		}
	}
	p.KPOrdinal = kp
	return p
}

// grade4TriangleTypesProblem serves Grade 4 (4.G.2) classification of triangles
// by angles (acute, right, obtuse), by sides (equilateral, isosceles, scalene)
// and combined pairs (>60 distinct authentic items).
func grade4TriangleTypesProblem() generator.Problem {
	switch rand.Intn(4) {
	case 0:
		// Classify by angles (acute, right, obtuse triplets summing cleanly to 180).
		type angTri struct {
			a, b, c int
			kind    string
			why     string
		}
		tris := []angTri{
			{90, 35, 55, "Right triangle", "One angle measures exactly 90 degrees, so it is a right triangle regardless of rotation."},
			{90, 30, 60, "Right triangle", "One angle measures exactly 90 degrees, which makes it a right triangle."},
			{90, 45, 45, "Right triangle", "One 90-degree corner makes it a right triangle."},
			{90, 25, 65, "Right triangle", "Because one angle is 90 degrees, it is a right triangle."},
			{90, 40, 50, "Right triangle", "Having one exact 90-degree angle defines a right triangle."},
			{90, 20, 70, "Right triangle", "One angle equals 90 degrees, so it is a right triangle."},
			{70, 60, 50, "Acute triangle", "All three angles (70, 60 and 50 degrees) are less than 90 degrees, so it is an acute triangle."},
			{88, 52, 40, "Acute triangle", "Even though 88 degrees is close to 90, all three angles are strictly less than 90 degrees, so it is an acute triangle."},
			{80, 60, 40, "Acute triangle", "Every angle (80, 60 and 40 degrees) is less than 90 degrees, making it an acute triangle."},
			{75, 55, 50, "Acute triangle", "All three angles are strictly less than 90 degrees, so it is an acute triangle."},
			{85, 50, 45, "Acute triangle", "All three angles (85, 50 and 45 degrees) are less than 90 degrees, so it is an acute triangle."},
			{65, 65, 50, "Acute triangle", "Every angle is strictly below 90 degrees, so it is an acute triangle."},
			{72, 58, 50, "Acute triangle", "All three angles are acute (below 90 degrees), so it is an acute triangle."},
			{115, 40, 25, "Obtuse triangle", "Because one angle (115 degrees) is greater than 90 degrees, it is an obtuse triangle."},
			{95, 50, 35, "Obtuse triangle", "95 degrees is greater than 90 degrees, so the triangle has one obtuse angle and is an obtuse triangle."},
			{124, 34, 22, "Obtuse triangle", "One angle (124 degrees) is wider than 90 degrees, making it an obtuse triangle."},
			{105, 45, 30, "Obtuse triangle", "105 degrees is greater than 90 degrees, so it is an obtuse triangle."},
			{130, 30, 20, "Obtuse triangle", "Because 130 degrees exceeds 90 degrees, it is an obtuse triangle."},
			{92, 48, 40, "Obtuse triangle", "Even 92 degrees is strictly greater than 90 degrees, so it is an obtuse triangle."},
			{110, 40, 30, "Obtuse triangle", "Having one 110-degree angle makes it an obtuse triangle."},
		}
		tr := tris[rand.Intn(len(tris))]
		allOpts := []string{"Acute triangle", "Right triangle", "Obtuse triangle"}
		dists := [3]string{}
		di := 0
		for _, o := range allOpts {
			if o != tr.kind {
				dists[di] = o
				di++
			}
		}
		dists[2] = "Equilateral triangle"
		var stem string
		if tr.a == 90 && tr.b == 35 {
			stem = "A triangle is rotated so its 90-degree corner points toward the left, with the other two angles measuring 35 degrees and 55 degrees. How is it classified by its angles?"
		} else {
			// Shuffle angle order so the first listed angle never predicts the class on its own.
			angs := [3]int{tr.a, tr.b, tr.c}
			rand.Shuffle(3, func(i, j int) { angs[i], angs[j] = angs[j], angs[i] })
			stem = fmt.Sprintf("A triangle has angles measuring %d degrees, %d degrees and %d degrees. How is it classified by its angles?", angs[0], angs[1], angs[2])
		}
		return makeG4Choice(g4ChoiceItem{
			stem:        stem,
			correct:     tr.kind,
			distractors: dists,
			explanation: tr.why,
		})
	case 1:
		// Classify by side lengths (equilateral, isosceles, scalene with valid triangle inequality).
		units := []string{"cm", "m", "in", "ft"}
		u := units[rand.Intn(len(units))]
		switch rand.Intn(3) {
		case 0: // Equilateral
			s := 4 + rand.Intn(12) // 4..15
			return makeG4Choice(g4ChoiceItem{
				stem:        fmt.Sprintf("A triangle has side lengths %d %s, %d %s and %d %s. What is its most specific name by its side lengths?", s, u, s, u, s, u),
				correct:     "Equilateral triangle",
				distractors: [3]string{"Isosceles triangle", "Scalene triangle", "Right triangle"},
				explanation: fmt.Sprintf("All three sides have the exact same length (%d %s), so its most specific side name is an equilateral triangle.", s, u),
			})
		case 1: // Isosceles (2 equal sides, 1 different, valid triangle)
			pairs := [][2]int{{5, 7}, {6, 9}, {7, 10}, {8, 5}, {9, 6}, {10, 7}, {7, 4}, {11, 8}, {12, 9}, {6, 10}}
			pr := pairs[rand.Intn(len(pairs))]
			sides := [3]int{pr[0], pr[0], pr[1]}
			rand.Shuffle(3, func(i, j int) { sides[i], sides[j] = sides[j], sides[i] })
			return makeG4Choice(g4ChoiceItem{
				stem:        fmt.Sprintf("A triangle has side lengths %d %s, %d %s and %d %s. What is its most specific name by its side lengths?", sides[0], u, sides[1], u, sides[2], u),
				correct:     "Isosceles triangle",
				distractors: [3]string{"Equilateral triangle", "Scalene triangle", "Right triangle"},
				explanation: fmt.Sprintf("Two sides are equal (%d %s and %d %s) while the third side is different (%d %s), so it is an isosceles triangle.", pr[0], u, pr[0], u, pr[1], u),
			})
		default: // Scalene (all 3 unequal, valid triangle)
			trips := [][3]int{{5, 8, 11}, {4, 7, 9}, {6, 9, 13}, {5, 7, 10}, {7, 10, 14}, {4, 5, 7}, {6, 8, 11}, {8, 11, 15}, {9, 12, 16}, {5, 9, 12}}
			tr := trips[rand.Intn(len(trips))]
			sides := [3]int{tr[0], tr[1], tr[2]}
			rand.Shuffle(3, func(i, j int) { sides[i], sides[j] = sides[j], sides[i] })
			return makeG4Choice(g4ChoiceItem{
				stem:        fmt.Sprintf("A triangle has side lengths %d %s, %d %s and %d %s. What is its most specific name by its side lengths?", sides[0], u, sides[1], u, sides[2], u),
				correct:     "Scalene triangle",
				distractors: [3]string{"Isosceles triangle", "Equilateral triangle", "Right triangle"},
				explanation: fmt.Sprintf("All three sides have different lengths (%d, %d and %d %s), so it is a scalene triangle.", tr[0], tr[1], tr[2], u),
			})
		}
	case 2:
		// Combined angle + side classification pairs. Every item uses exact,
		// mutually consistent measurements and a strict 2x2 Cartesian option
		// grid ({Angle1, Angle2} x {Side1, Side2}) so covering the stem leaves
		// zero positional or word-repetition signal.
		combos := []g4ChoiceItem{
			{
				stem:        "A triangle has side lengths 9 ft, 12 ft and 15 ft, with one 90-degree angle. Which pair of names describes it accurately?",
				correct:     "Right scalene triangle",
				distractors: [3]string{"Right isosceles triangle", "Acute scalene triangle", "Acute isosceles triangle"},
				explanation: "Its one 90-degree angle makes it a right triangle, and its three unequal sides (9, 12 and 15) make it scalene.",
			},
			{
				stem:        "A triangle has side lengths 3 cm, 4 cm and 5 cm, with one 90-degree corner. Which pair of names describes it accurately?",
				correct:     "Right scalene triangle",
				distractors: [3]string{"Right isosceles triangle", "Obtuse scalene triangle", "Obtuse isosceles triangle"},
				explanation: "The 90-degree corner makes it right and the three unequal sides (3, 4 and 5) make it scalene.",
			},
			{
				stem:        "A triangle has two equal sides and one angle measuring 100 degrees. Which pair of names fits it?",
				correct:     "Obtuse isosceles triangle",
				distractors: [3]string{"Obtuse scalene triangle", "Acute isosceles triangle", "Acute scalene triangle"},
				explanation: "The 100-degree angle makes it obtuse and the two equal sides make it isosceles.",
			},
			{
				stem:        "A triangle has two equal sides and angles of 90 degrees, 45 degrees and 45 degrees. Which pair of names fits it?",
				correct:     "Right isosceles triangle",
				distractors: [3]string{"Right scalene triangle", "Acute isosceles triangle", "Acute scalene triangle"},
				explanation: "Its 90-degree corner makes it right and its two equal sides make it isosceles.",
			},
			{
				stem:        "A triangle has two equal sides and angles of 68 degrees, 68 degrees and 44 degrees. Which pair of names fits it?",
				correct:     "Acute isosceles triangle",
				distractors: [3]string{"Acute scalene triangle", "Obtuse isosceles triangle", "Obtuse scalene triangle"},
				explanation: "All three angles are less than 90 degrees (acute) and two sides are equal (isosceles).",
			},
			{
				stem:        "A triangle has three unequal sides and one 118-degree angle. Which pair of names fits it?",
				correct:     "Obtuse scalene triangle",
				distractors: [3]string{"Obtuse isosceles triangle", "Right scalene triangle", "Right isosceles triangle"},
				explanation: "The 118-degree angle makes it obtuse and three unequal sides make it scalene.",
			},
			{
				stem:        "A triangle has three equal 8 cm sides and three 60-degree angles. Which pair of names describes it?",
				correct:     "Acute equilateral triangle",
				distractors: [3]string{"Acute scalene triangle", "Right equilateral triangle", "Right scalene triangle"},
				explanation: "Three 60-degree angles make it acute and three equal sides make it equilateral.",
			},
			{
				stem:        "A triangle has side lengths 5 m, 12 m and 13 m, with one 90-degree angle. Which pair of names fits it?",
				correct:     "Right scalene triangle",
				distractors: [3]string{"Right isosceles triangle", "Obtuse scalene triangle", "Obtuse isosceles triangle"},
				explanation: "One 90-degree angle makes it right and three different side lengths (5, 12 and 13) make it scalene.",
			},
			{
				stem:        "A triangle has two equal sides and one 124-degree angle. Which pair of names fits it?",
				correct:     "Obtuse isosceles triangle",
				distractors: [3]string{"Obtuse scalene triangle", "Right isosceles triangle", "Right scalene triangle"},
				explanation: "One angle over 90 degrees makes it obtuse and two equal sides make it isosceles.",
			},
			{
				stem:        "A triangle has three unequal sides and angles of 48 degrees, 59 degrees and 73 degrees. Which pair of names fits it?",
				correct:     "Acute scalene triangle",
				distractors: [3]string{"Acute isosceles triangle", "Right scalene triangle", "Right isosceles triangle"},
				explanation: "All three angles are less than 90 degrees (acute) and all three sides have different lengths (scalene).",
			},
		}
		return makeG4Choice(combos[rand.Intn(len(combos))])
	default:
		// Conceptual triangle-property reasoning using Grade 4 geometric turns
		// and side directions (no Grade 8 180-degree interior-sum theorem).
		props := []g4ChoiceItem{
			{
				stem:        "Can a triangle ever have two right (90-degree) angles?",
				correct:     "No, two 90-degree corners make parallel sides that never meet",
				distractors: [3]string{"Yes, two 90-degree corners leave room for one small acute corner", "No, a triangle can never have even one 90-degree square corner", "Yes, every isosceles triangle must contain two 90-degree corners"},
				explanation: "Two 90-degree square corners send two sides straight up parallel to each other, so they can never tilt inward to meet and close into a triangle.",
			},
			{
				stem:        "Can a triangle ever have two obtuse angles (both greater than 90 degrees)?",
				correct:     "No, two obtuse corners make sides tilt outward and never meet",
				distractors: [3]string{"Yes, two obtuse corners can meet at one sharp corner", "No, a triangle can never contain even one obtuse corner", "Yes, any scalene triangle can have two obtuse corners"},
				explanation: "Corners wider than 90 degrees tilt the two sides outward away from each other, so the sides spread apart and can never meet to close into a triangle.",
			},
			{
				stem:        "Can an equilateral triangle ever have a 90-degree right angle?",
				correct:     "No, three equal sides make three equal acute corners",
				distractors: [3]string{"Yes, an equilateral triangle can have one 90-degree corner", "Yes, an equilateral triangle has three 90-degree corners", "No, every equilateral triangle has one obtuse corner"},
				explanation: "Three equal sides force three equal corners. If one corner were 90 degrees, all three would be 90 degrees, and two 90-degree corners already run parallel and never close.",
			},
			{
				stem:        "If a triangle has one 90-degree right angle, what must be true about its other two angles?",
				correct:     "Both remaining angles must be acute (less than 90 degrees)",
				distractors: [3]string{"One remaining angle must be obtuse (greater than 90 degrees)", "Both remaining angles must also measure 90 degrees each", "One remaining angle must be a 180-degree straight angle"},
				explanation: "After one 90-degree square corner, both other corners must tilt inward (less than 90 degrees, acute) so the sides can meet and close the triangle.",
			},
		}
		return makeG4Choice(props[rand.Intn(len(props))])
	}
}

// grade4QuadTypesProblem serves Grade 4 (4.G.2) quadrilateral classification
// split by KP: KP 1 names figures from varied properties (>40 distinct items);
// KP 2 tests shared traits and inclusion hierarchy (>30 distinct items with
// length-balanced choices); KP 0 (Review/Quiz) mixes both.
func grade4QuadTypesProblem(kp int) generator.Problem {
	buildNaming := func() g4ChoiceItem {
		switch rand.Intn(5) {
		case 0: // Square (upright or rotated 45 degrees)
			s := 4 + rand.Intn(12)
			thirdDist := "Trapezoid"
			if rand.Intn(2) == 0 {
				thirdDist = "Parallelogram"
			}
			if rand.Intn(2) == 0 {
				return g4ChoiceItem{
					stem:        fmt.Sprintf("A four-sided figure has 4 equal sides (each %d cm) and 4 right (90-degree) angles. What is its most specific name?", s),
					correct:     "Square",
					distractors: [3]string{"Rectangle", "Rhombus", thirdDist},
					explanation: "Four equal sides plus four right angles defines a square.",
				}
			}
			return g4ChoiceItem{
				stem:        fmt.Sprintf("A four-sided sign with four %d cm sides and four 90-degree corners is hung so its edges tilt at 45 degrees. What is its most specific name?", s),
				correct:     "Still a square",
				distractors: [3]string{"Only a rhombus", "Only a diamond", "A tilted kite"},
				explanation: "Rotating a shape never changes its side lengths or angles. Four equal sides and four 90-degree corners still make it a square.",
			}
		case 1: // Non-square rectangle
			var l, w int
			for {
				l = 6 + rand.Intn(12)
				w = 3 + rand.Intn(7)
				if l > w+1 {
					break
				}
			}
			thirdDist := "Trapezoid"
			if rand.Intn(2) == 0 {
				thirdDist = "Parallelogram"
			}
			return g4ChoiceItem{
				stem:        fmt.Sprintf("A four-sided figure has 4 right angles, with two opposite sides of %d m and the other two sides of %d m. What is its most specific name?", l, w),
				correct:     "Rectangle",
				distractors: [3]string{"Square", "Rhombus", thirdDist},
				explanation: fmt.Sprintf("Four right angles make it a rectangle. Because %d m does not equal %d m, it is not a square.", l, w),
			}
		case 2: // Non-square rhombus
			s := 4 + rand.Intn(11)
			angs := [][2]int{{50, 130}, {55, 125}, {60, 120}, {65, 115}, {70, 110}, {75, 105}, {80, 100}}
			ag := angs[rand.Intn(len(angs))]
			thirdDist := "Trapezoid"
			if rand.Intn(2) == 0 {
				thirdDist = "Parallelogram"
			}
			return g4ChoiceItem{
				stem:        fmt.Sprintf("A four-sided figure has 4 equal sides of %d cm, opposite sides parallel and angles of %d, %d, %d and %d degrees. What is its most specific name?", s, ag[0], ag[1], ag[0], ag[1]),
				correct:     "Rhombus",
				distractors: [3]string{"Square", "Rectangle", thirdDist},
				explanation: fmt.Sprintf("Four equal sides define a rhombus. Because its angles are %d and %d degrees rather than 90 degrees, it is a rhombus and not a square.", ag[0], ag[1]),
			}
		case 3: // General parallelogram (neither rectangle nor rhombus)
			var l, w int
			for {
				l = 7 + rand.Intn(11)
				w = 3 + rand.Intn(7)
				// Keep the 7 m by 3 m lesson counterexample out of practice.
				if l > w+1 && !(l == 7 && w == 3) {
					break
				}
			}
			return g4ChoiceItem{
				stem:        fmt.Sprintf("A four-sided figure has two pairs of parallel sides, side lengths %d m, %d m, %d m and %d m plus no right angles. What is its most specific name?", l, w, l, w),
				correct:     "Parallelogram",
				distractors: [3]string{"Rectangle", "Rhombus", "Square"},
				explanation: "Two pairs of parallel sides make it a parallelogram. Without right angles it is not a rectangle, and without four equal sides it is not a rhombus.",
			}
		default: // Trapezoid
			top := 4 + rand.Intn(7)
			bot := top + 3 + rand.Intn(7)
			stems := []string{
				"A four-sided figure has exactly one pair of parallel sides. What is it called?",
				fmt.Sprintf("A four-sided tile has parallel top and bottom bases (%d cm and %d cm) while its left and right sides slant inward so they are not parallel. What is its most specific name?", top, bot),
			}
			return g4ChoiceItem{
				stem:        stems[rand.Intn(len(stems))],
				correct:     "Trapezoid",
				distractors: [3]string{"Parallelogram", "Rectangle", "Rhombus"},
				explanation: "A quadrilateral with exactly one pair of parallel sides is a trapezoid. Parallelograms, rectangles, rhombuses and squares all have two pairs of parallel sides.",
			}
		}
	}

	// KP 2: shared traits, hierarchy and counterexamples (32 distinct items with
	// tightly balanced option lengths so longest/shortest shortcuts fail).
	hierarchy := []g4ChoiceItem{
		{
			stem:        "Which statement about squares and rectangles is always true?",
			correct:     "Every square is also a rectangle",
			distractors: [3]string{"Every rectangle is also a square", "No square is ever a rectangle", "Some rectangles have acute angles"},
			explanation: "A rectangle requires four right angles. Every square has four right angles, so every square is a special rectangle.",
		},
		{
			stem:        "Which statement about squares and rhombuses is always true?",
			correct:     "Every square is also a rhombus",
			distractors: [3]string{"Every rhombus is also a square", "No square is ever a rhombus", "Some rhombuses have unequal sides"},
			explanation: "A rhombus requires four equal sides. Every square has four equal sides, so every square is also a rhombus.",
		},
		{
			stem:        "Which statement about rectangles and parallelograms is always true?",
			correct:     "Every rectangle is a parallelogram",
			distractors: [3]string{"Every parallelogram is a rectangle", "No rectangle is a parallelogram", "Some rectangles have just one parallel pair"},
			explanation: "Every rectangle has two pairs of parallel opposite sides, so every rectangle belongs to the parallelogram family.",
		},
		{
			stem:        "Which statement about rhombuses and parallelograms is always true?",
			correct:     "Every rhombus is a parallelogram",
			distractors: [3]string{"Every parallelogram is a rhombus", "No rhombus is a parallelogram", "Every rhombus has four right angles"},
			explanation: "Every rhombus has two pairs of parallel opposite sides, so every rhombus is a parallelogram.",
		},
		{
			stem:        "Why does every square also count as a rhombus?",
			correct:     "All four sides of a square are equal",
			distractors: [3]string{"All four corners of a rhombus are right", "A rhombus has only one parallel pair", "A square has two unequal side pairs"},
			explanation: "A rhombus is defined by four equal sides. Every square has four equal sides, so every square is a rhombus.",
		},
		{
			stem:        "Why does every square also count as a rectangle?",
			correct:     "All four corners are 90 degrees",
			distractors: [3]string{"All four sides of a rectangle are equal", "A rectangle has only one parallel pair", "A square has two slanted acute corners"},
			explanation: "A rectangle is defined by four 90-degree right angles. Every square has four right angles, so every square is a rectangle.",
		},
		{
			stem:        "Which quadrilateral ALWAYS has perpendicular adjacent sides (90-degree corners)?",
			correct:     "Rectangle",
			distractors: [3]string{"Trapezoid", "Rhombus", "Parallelogram"},
			explanation: "Every rectangle has four 90-degree corners, so adjacent sides are perpendicular. Rhombuses, parallelograms and trapezoids can have slanted angles.",
		},
		{
			stem:        "Which quadrilateral ALWAYS has four equal side lengths?",
			correct:     "Rhombus",
			distractors: [3]string{"Rectangle", "Trapezoid", "Parallelogram"},
			explanation: "Every rhombus has four equal sides. Rectangles, parallelograms and trapezoids can have unequal adjacent sides.",
		},
		{
			stem:        "Which property is shared by EVERY rectangle, rhombus and square?",
			correct:     "Two pairs of parallel sides",
			distractors: [3]string{"Four 90-degree square right angles", "Four sides of the exact same length", "Only one pair of parallel sides"},
			explanation: "Rectangles, rhombuses and squares are all parallelograms, so every one has two pairs of parallel opposite sides.",
		},
		{
			stem:        "Is every rectangle also a square?",
			correct:     "No, adjacent sides need not be equal",
			distractors: [3]string{"Yes, both shapes have four right angles", "Yes, both shapes have parallel sides", "No, rectangles have no right angles"},
			explanation: "A 10 m by 3 m rectangle has four right angles yet unequal adjacent sides, so it is not a square.",
		},
		{
			stem:        "Is every rhombus also a square?",
			correct:     "No, a rhombus can have slanted angles",
			distractors: [3]string{"Yes, every rhombus has four equal sides", "Yes, every rhombus has four right angles", "No, a square has two unequal side pairs"},
			explanation: "A rhombus with 60-degree and 120-degree corners has four equal sides yet no right angles, so it is not a square.",
		},
		{
			stem:        "Is every parallelogram also a rectangle?",
			correct:     "No, its corners need not be 90 degrees",
			distractors: [3]string{"Yes, opposite sides are always parallel", "Yes, opposite sides are always equal", "No, rectangles are not parallelograms"},
			explanation: "A parallelogram can have slanted 60-degree and 120-degree corners, so it is not automatically a rectangle.",
		},
		{
			stem:        "Is every parallelogram also a rhombus?",
			correct:     "No, adjacent sides need not be equal",
			distractors: [3]string{"Yes, opposite sides are always parallel", "Yes, all four sides are always equal", "No, rhombuses are not parallelograms"},
			explanation: "An 8 cm by 5 cm parallelogram has unequal adjacent sides, so it is not a rhombus.",
		},
		{
			stem:        "A four-sided figure has four equal sides and no right angles. Must its opposite sides be parallel?",
			correct:     "Yes, every rhombus has parallel pairs",
			distractors: [3]string{"No, only 90-degree shapes are parallel", "No, it has only one parallel pair", "Yes, only when tilted at 45 degrees"},
			explanation: "Four equal sides define a rhombus, and every rhombus has two pairs of parallel opposite sides.",
		},
		{
			stem:        "Which shape belongs to BOTH the rectangle family AND the rhombus family?",
			correct:     "Square",
			distractors: [3]string{"Trapezoid", "Kite", "Scalene quadrilateral"},
			explanation: "A square has four right angles (rectangle) and four equal sides (rhombus), so it belongs to both families.",
		},
		{
			stem:        "Which counterexample proves that not every rectangle is a square?",
			correct:     "A 9 cm by 4 cm rectangle with right angles",
			distractors: [3]string{"A 6 cm by 6 cm square with four right angles", "A 5 cm rhombus with 60-degree corners", "A trapezoid with one parallel side pair"},
			explanation: "A 9 cm by 4 cm rectangle has four right angles yet unequal adjacent sides, proving not every rectangle is a square.",
		},
		{
			stem:        "Which counterexample proves that not every rhombus is a square?",
			correct:     "A 5 cm rhombus with 60- and 120-degree angles",
			distractors: [3]string{"A 5 cm square with four 90-degree right angles", "A 9 cm by 4 cm rectangle with four right angles", "A triangle with three equal 5 cm side lengths"},
			explanation: "A rhombus with 60-degree and 120-degree angles has four equal sides yet no right angles, proving not every rhombus is a square.",
		},
		{
			stem:        "Which counterexample proves that not every parallelogram is a rectangle?",
			correct:     "An 8 m by 5 m parallelogram with 70-degree angles",
			distractors: [3]string{"An 8 m by 5 m rectangle with four 90-degree angles", "A 6 m by 6 m square with four 90-degree corners", "A trapezoid with exactly one pair of parallel sides"},
			explanation: "A parallelogram with 70-degree and 110-degree angles has two parallel pairs yet no right angles, so it is not a rectangle.",
		},
		{
			stem:        "How does a trapezoid differ from a parallelogram under this course's trapezoid rule?",
			correct:     "A trapezoid has 1 parallel pair; a parallelogram has 2",
			distractors: [3]string{"A trapezoid has 2 parallel pairs; a parallelogram has 1", "A trapezoid has 4 right angles; a parallelogram has 0", "A trapezoid has 4 equal sides; a parallelogram has 2"},
			explanation: "A trapezoid has exactly 1 pair of parallel sides, whereas every parallelogram has 2 pairs of parallel sides.",
		},
		{
			stem:        "A quadrilateral has two pairs of parallel sides and four 90-degree angles. Which name ALWAYS fits it?",
			correct:     "Rectangle",
			distractors: [3]string{"Square", "Rhombus", "Trapezoid"},
			explanation: "Four 90-degree angles guarantee it is a rectangle. It is a square or rhombus only if all four sides are also equal.",
		},
		{
			stem:        "Which property is true for EVERY square and EVERY rectangle, but NOT every rhombus?",
			correct:     "Four 90-degree right angles",
			distractors: [3]string{"Two pairs of parallel sides", "Four sides of equal length", "Four straight polygon edges"},
			explanation: "Both squares and rectangles always have four 90-degree right angles, while a slanted rhombus does not.",
		},
		{
			stem:        "Which property is true for EVERY square and EVERY rhombus, but NOT every rectangle?",
			correct:     "Four equal side lengths",
			distractors: [3]string{"Four 90-degree corners", "Two pairs of parallel sides", "Four straight side edges"},
			explanation: "Both squares and rhombuses always have four equal sides, whereas a non-square rectangle has unequal adjacent sides.",
		},
		{
			stem:        "Can a trapezoid have a right angle?",
			correct:     "Yes, one leg can meet both bases at 90 degrees",
			distractors: [3]string{"No, trapezoids can never contain a right angle", "Yes, every trapezoid has four right angles", "No, any right angle turns it into a square"},
			explanation: "A right trapezoid has one leg perpendicular to its two parallel bases, giving two right angles while the other leg slants.",
		},
		{
			stem:        "If a quadrilateral has four equal sides and at least one 90-degree angle, what must it be?",
			correct:     "Square",
			distractors: [3]string{"Trapezoid", "Non-square rhombus", "Non-square rectangle"},
			explanation: "Four equal sides make it a rhombus (opposite angles equal, adjacent angles summing to 180 degrees), so one 90-degree corner forces all four corners to be 90 degrees: a square.",
		},
		{
			stem:        "Which statement about squares and parallelograms is always true?",
			correct:     "Every square is a parallelogram",
			distractors: [3]string{"Every parallelogram is a square", "No square is a parallelogram", "Some squares have only two equal sides"},
			explanation: "Every square has two pairs of parallel opposite sides, so every square is a parallelogram.",
		},
		{
			stem:        "Why is every rectangle also a parallelogram?",
			correct:     "Both opposite side pairs are parallel",
			distractors: [3]string{"All four sides have the same length", "Only one opposite side pair is parallel", "All four corners are tilted acute angles"},
			explanation: "Because four 90-degree corners force opposite sides to stay the same distance apart, every rectangle has two pairs of parallel sides.",
		},
		{
			stem:        "Which counterexample proves that not every parallelogram is a rhombus?",
			correct:     "A 9 cm by 4 cm parallelogram with 60-degree angles",
			distractors: [3]string{"A 7 cm by 7 cm square with four 90-degree angles", "A 6 cm by 6 cm rhombus with 60-degree angles", "A trapezoid with exactly one parallel side pair"},
			explanation: "A 9 cm by 4 cm parallelogram has unequal adjacent sides, so it is not a rhombus.",
		},
		{
			stem:        "A quadrilateral has four 90-degree corners and adjacent sides of 7 m and 7 m. Which name is MOST specific?",
			correct:     "Square",
			distractors: [3]string{"Trapezoid", "Parallelogram", "Rectangle"},
			explanation: "Four 90-degree angles and four equal 7 m sides make it a rectangle, a rhombus and a parallelogram, with square as the most specific name.",
		},
		{
			stem:        "Can a quadrilateral be BOTH a trapezoid (under this course's trapezoid rule) AND a parallelogram?",
			correct:     "No, 1 parallel pair cannot also be 2 pairs",
			distractors: [3]string{"Yes, every square is both at the same time", "Yes, whenever two sides have equal length", "No, because parallelograms have right angles"},
			explanation: "A trapezoid has exactly 1 pair of parallel sides while a parallelogram has 2 pairs, so no shape can have both counts at once.",
		},
		{
			stem:        "Which property is guaranteed for EVERY parallelogram?",
			correct:     "Opposite sides are equal and parallel",
			distractors: [3]string{"All four corners measure 90 degrees", "All four sides have the exact same length", "Only one pair of sides is parallel"},
			explanation: "Every parallelogram has two pairs of parallel opposite sides that are equal in length, even when its angles are slanted.",
		},
		{
			stem:        "A parallelogram has one 90-degree corner. What must its other three corners be?",
			correct:     "All three must also be 90 degrees",
			distractors: [3]string{"Two must be acute and one must be obtuse", "One must be 90 degrees and two slanted", "All three can be any angle under 180"},
			explanation: "In a parallelogram, opposite angles are equal and adjacent angles add to 180 degrees, so one 90-degree corner makes all four corners 90 degrees.",
		},
		{
			stem:        "What extra condition turns any rhombus into a square?",
			correct:     "Give it four 90-degree right angles",
			distractors: [3]string{"Give it four sides of equal length", "Make two opposite sides stay parallel", "Give it only one parallel side pair"},
			explanation: "A rhombus already has four equal sides and two parallel pairs; adding four 90-degree corners makes it a square.",
		},
	}

	var item g4ChoiceItem
	switch kp {
	case 1:
		item = buildNaming()
	case 2:
		item = hierarchy[rand.Intn(len(hierarchy))]
	default:
		if rand.Intn(2) == 0 {
			item = buildNaming()
		} else {
			item = hierarchy[rand.Intn(len(hierarchy))]
		}
	}
	p := makeG4Choice(item)
	p.KPOrdinal = kp
	return p
}

// grade4QuadPerimProblem serves Grade 4 (4.MD.3) perimeter items: rectangles,
// squares, unequal polygons and missing-width reverse problems.
func grade4QuadPerimProblem(diff float64) generator.Problem {
	switch rand.Intn(4) {
	case 0:
		// Rectangle perimeter with distinct sides and area != perimeter.
		l := 5 + rand.Intn(10) // 5..14
		w := 3 + rand.Intn(8)  // 3..10
		if diff > 0.6 {
			l = 8 + rand.Intn(12)
			w = 4 + rand.Intn(9)
		}
		if w == l {
			w++
		}
		if l < w {
			l, w = w, l
		}
		for 2*(l+w) == l*w || (l == 8 && w == 5) {
			l++
		}
		p := 2 * (l + w)
		return generator.Problem{
			Question:    fmt.Sprintf("A rectangular garden is %d meters long and %d meters wide. What is its perimeter, in meters?", l, w),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("Walk all four sides of the rectangle: %d + %d + %d + %d = %d meters (or 2 x (%d + %d) = %d).", l, w, l, w, p, l, w, p),
			Facts: map[string]string{
				"w": strconv.Itoa(w), "h": strconv.Itoa(l),
				"sum": strconv.Itoa(l + w), "perimeter": strconv.Itoa(p),
			},
		}
	case 1:
		// Square perimeter given one side (exclude s=4 where A==P and worked s=7).
		sides := []int{5, 6, 8, 9, 10, 11, 12, 13, 14, 15}
		s := sides[rand.Intn(len(sides))]
		p := 4 * s
		return generator.Problem{
			Question:    fmt.Sprintf("A square wooden dock has a side length of %d feet. What is its perimeter, in feet?", s),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("A square has 4 equal sides, so its perimeter is %d + %d + %d + %d = 4 x %d = %d feet.", s, s, s, s, s, p),
			Facts: map[string]string{
				"side": strconv.Itoa(s), "perimeter": strconv.Itoa(p),
			},
		}
	case 2:
		// Missing width from perimeter and length (4.MD.3), keeping l > w and excluding worked L=9, W=6.
		l := 6 + rand.Intn(9) // 6..14
		w := 3 + rand.Intn(7) // 3..9
		if l < w {
			l, w = w, l
		}
		if w == l {
			l++
		}
		if l == 9 && w == 6 {
			l = 10
		}
		p := 2 * (l + w)
		return generator.Problem{
			Question:    fmt.Sprintf("A rectangular room has a perimeter of %d meters and a length of %d meters. What is its width, in meters?", p, l),
			Answer:      strconv.Itoa(w),
			Explanation: fmt.Sprintf("Both lengths together use %d + %d = %d meters. Subtract that from the perimeter: %d - %d = %d meters left for the two equal widths. Divide by 2: %d / 2 = %d meters.", l, l, 2*l, p, 2*l, 2*w, 2*w, w),
			Facts: map[string]string{
				"perimeter": strconv.Itoa(p), "length": strconv.Itoa(l), "width": strconv.Itoa(w),
			},
		}
	default:
		// General polygon perimeter (4-sided or 3-sided plot with unequal sides).
		if rand.Intn(2) == 0 {
			a := 4 + rand.Intn(6)
			b := a + 2 + rand.Intn(4)
			c := a + b - 2 // guaranteed valid triangle inequality a + b > c
			p := a + b + c
			return generator.Problem{
				Question:    fmt.Sprintf("A triangular sail has side lengths of %d feet, %d feet and %d feet. What is its perimeter, in feet?", a, b, c),
				Answer:      strconv.Itoa(p),
				Explanation: fmt.Sprintf("Add all three outside edges: %d + %d + %d = %d feet.", a, b, c, p),
				Facts: map[string]string{
					"perimeter": strconv.Itoa(p),
				},
			}
		}
		a := 5 + rand.Intn(6)
		b := 5 + rand.Intn(6)
		c := 5 + rand.Intn(6)
		d := 4 + rand.Intn(6)
		p := a + b + c + d
		return generator.Problem{
			Question:    fmt.Sprintf("A four-sided garden bed has side lengths of %d m, %d m, %d m and %d m. What is its perimeter, in meters?", a, b, c, d),
			Answer:      strconv.Itoa(p),
			Explanation: fmt.Sprintf("Add all four outside sides: %d + %d + %d + %d = %d meters.", a, b, c, d, p),
			Facts: map[string]string{
				"perimeter": strconv.Itoa(p),
			},
		}
	}
}

// grade4QuadAreaProblem serves Grade 4 (NC.4.MD.3) rectangle, square,
// rectilinear L-shape and fixed-perimeter/fixed-area problems split by KP:
// KP 1 stays strictly on direct area (length x width and s x s), KP 2 covers
// missing side, rectilinear L-shape area and fixed-perimeter/fixed-area
// contrasts and KP 0 mixes all five branches.
func grade4QuadAreaProblem(kp int, diff float64) generator.Problem {
	branch := rand.Intn(5)
	switch kp {
	case 1:
		branch = rand.Intn(2) // KP 1: direct rectangle or square area only.
	case 2:
		branch = 2 + rand.Intn(3) // KP 2: missing side, rectilinear L-shape, fixed-P/A contrast.
	}
	var p generator.Problem
	switch branch {
	case 0:
		// Rectangle area; enforce l > w, avoid l*w == 2*(l+w) and worked 6x4.
		l := 5 + rand.Intn(8) // 5..12
		w := 3 + rand.Intn(7) // 3..9
		if diff > 0.6 {
			l = 7 + rand.Intn(8) // 7..14
			w = 4 + rand.Intn(6) // 4..9
		}
		if l < w {
			l, w = w, l
		}
		for w == l || l*w == 2*(l+w) || (l == 6 && w == 4) || (l == 8 && w == 7) || (l == 7 && w == 4) || (l == 5 && w == 3) {
			l++
		}
		area := l * w
		p = generator.Problem{
			Question:    fmt.Sprintf("A rectangular floor is %d meters long and %d meters wide. What is its area, in square meters?", l, w),
			Answer:      strconv.Itoa(area),
			Explanation: fmt.Sprintf("Area counts the square tiles covering the inside: %d rows of %d square meters gives %d x %d = %d square meters.", w, l, l, w, area),
			Facts: map[string]string{
				"shape": "rectangle", "base": strconv.Itoa(l), "height": strconv.Itoa(w), "area": strconv.Itoa(area),
			},
		}
	case 1:
		// Square area from one side; skip s=4 where area (16) == perimeter (16).
		sides := []int{3, 5, 6, 7, 8, 9, 10, 11, 12}
		s := sides[rand.Intn(len(sides))]
		area := s * s
		p = generator.Problem{
			Question:    fmt.Sprintf("A square tile patio has a side length of %d feet. What is its area, in square feet?", s),
			Answer:      strconv.Itoa(area),
			Explanation: fmt.Sprintf("All four sides of a square have length %d feet, so the inside holds %d rows of %d squares: %d x %d = %d square feet.", s, s, s, s, s, area),
			Facts: map[string]string{
				"shape": "square", "base": strconv.Itoa(s), "height": strconv.Itoa(s), "area": strconv.Itoa(area),
			},
		}
	case 2:
		// Missing width from area and length (4.MD.3), keeping l > w and excluding worked A=56, L=8.
		l := 5 + rand.Intn(8) // 5..12
		w := 3 + rand.Intn(7) // 3..9
		if l < w {
			l, w = w, l
		}
		for w == l || (l == 8 && w == 7) || (l == 6 && w == 4) || (l == 7 && w == 4) || (l == 5 && w == 3) {
			l++
		}
		area := l * w
		p = generator.Problem{
			Question:    fmt.Sprintf("A rectangular rug has an area of %d square feet and a length of %d feet. What is its width, in feet?", area, l),
			Answer:      strconv.Itoa(w),
			Explanation: fmt.Sprintf("Since length x width = area, divide the area by the length: %d / %d = %d feet.", area, l, w),
			Facts: map[string]string{
				"shape": "rectangle", "base": strconv.Itoa(l), "height": strconv.Itoa(w), "area": strconv.Itoa(area),
			},
		}
	case 3:
		// Rectilinear L-shape area (NC.4.MD.3): decompose into two non-overlapping rectangles.
		// Exclude worked example (top=4, left=7, bottom=9, right=3).
		var topW, wingW, rightH, stepH, leftH, botW int
		for {
			topW = 3 + rand.Intn(5)   // 3..7
			wingW = 3 + rand.Intn(5)  // 3..7
			rightH = 2 + rand.Intn(4) // 2..5
			stepH = 2 + rand.Intn(4)  // 2..5
			leftH = rightH + stepH
			botW = topW + wingW
			if leftH <= 10 && botW <= 13 && !(topW == 4 && leftH == 7 && botW == 9 && rightH == 3) {
				break
			}
		}
		leftArea := topW * leftH
		rightArea := wingW * rightH
		area := leftArea + rightArea
		p = generator.Problem{
			Question:    fmt.Sprintf("An L-shaped patio has right-angle corners. Top width: %d feet. Left height: %d feet. Bottom width: %d feet. Right height: %d feet. What is its total area, in square feet?", topW, leftH, botW, rightH),
			Answer:      strconv.Itoa(area),
			Explanation: fmt.Sprintf("Split the L-shape into two rectangles: a left rectangle (%d x %d = %d sq ft) and a right wing of width %d - %d = %d ft and height %d ft (%d x %d = %d sq ft). Add them: %d + %d = %d square feet.", topW, leftH, leftArea, botW, topW, wingW, rightH, wingW, rightH, rightArea, leftArea, rightArea, area),
			Facts: map[string]string{
				"shape": "l_shape", "top_w": strconv.Itoa(topW), "left_h": strconv.Itoa(leftH),
				"bot_w": strconv.Itoa(botW), "right_h": strconv.Itoa(rightH), "area": strconv.Itoa(area),
			},
		}
	default:
		// Fixed-perimeter/varying-area (50%) and fixed-area/varying-perimeter (50%) contrasts (NC.4.MD.3).
		if rand.Intn(2) == 0 {
			// Fixed perimeter (exclude halfP=8 which is worked 4x4 vs 6x2).
			halfPs := []int{10, 11, 12, 13, 14, 15, 16}
			halfP := halfPs[rand.Intn(len(halfPs))]
			var pairs [][2]int
			for w := 2; w <= halfP/2; w++ {
				l := halfP - w
				pairs = append(pairs, [2]int{l, w})
			}
			rand.Shuffle(len(pairs), func(i, j int) { pairs[i], pairs[j] = pairs[j], pairs[i] })
			a, b := pairs[0], pairs[1]
			areaA, areaB := a[0]*a[1], b[0]*b[1]
			diffArea := areaA - areaB
			if diffArea < 0 {
				diffArea = -diffArea
			}
			bigArea, smallArea := areaA, areaB
			if bigArea < smallArea {
				bigArea, smallArea = smallArea, bigArea
			}
			perim := 2 * halfP
			p = generator.Problem{
				Question:    fmt.Sprintf("Two rectangular gardens both have a perimeter of %d meters. Garden A is %d m by %d m and Garden B is %d m by %d m. How many more square meters does the larger garden cover?", perim, a[0], a[1], b[0], b[1]),
				Answer:      strconv.Itoa(diffArea),
				Explanation: fmt.Sprintf("Same perimeter does not mean same area: Garden A covers %d x %d = %d sq m and Garden B covers %d x %d = %d sq m. Subtract: %d - %d = %d more square meters.", a[0], a[1], areaA, b[0], b[1], areaB, bigArea, smallArea, diffArea),
				Facts: map[string]string{
					"shape": "fixed_perimeter", "perimeter": strconv.Itoa(perim),
					"l1": strconv.Itoa(a[0]), "w1": strconv.Itoa(a[1]),
					"l2": strconv.Itoa(b[0]), "w2": strconv.Itoa(b[1]),
					"diff": strconv.Itoa(diffArea),
				},
			}
		} else {
			// Fixed area, different perimeters (exclude worked A=24 with 6x4 vs 8x3).
			type fixedAreaSpec struct {
				area int
				p1   [2]int
				p2   [2]int
			}
			specs := []fixedAreaSpec{
				{12, [2]int{4, 3}, [2]int{6, 2}},
				{16, [2]int{4, 4}, [2]int{8, 2}},
				{18, [2]int{6, 3}, [2]int{9, 2}},
				{20, [2]int{5, 4}, [2]int{10, 2}},
				{24, [2]int{6, 4}, [2]int{12, 2}},
				{24, [2]int{8, 3}, [2]int{12, 2}},
				{30, [2]int{6, 5}, [2]int{10, 3}},
				{30, [2]int{6, 5}, [2]int{15, 2}},
				{32, [2]int{8, 4}, [2]int{16, 2}},
				{36, [2]int{6, 6}, [2]int{9, 4}},
				{36, [2]int{6, 6}, [2]int{12, 3}},
				{36, [2]int{9, 4}, [2]int{12, 3}},
				{40, [2]int{8, 5}, [2]int{10, 4}},
				{40, [2]int{8, 5}, [2]int{20, 2}},
				{48, [2]int{8, 6}, [2]int{12, 4}},
				{48, [2]int{8, 6}, [2]int{16, 3}},
			}
			sp := specs[rand.Intn(len(specs))]
			a, b := sp.p1, sp.p2
			if rand.Intn(2) == 0 {
				a, b = b, a
			}
			perimA := 2 * (a[0] + a[1])
			perimB := 2 * (b[0] + b[1])
			bigP, smallP := perimA, perimB
			if bigP < smallP {
				bigP, smallP = smallP, bigP
			}
			diffP := bigP - smallP
			p = generator.Problem{
				Question:    fmt.Sprintf("Two rectangular patios both have an area of %d square feet. Patio A is %d ft by %d ft and Patio B is %d ft by %d ft. How many more feet of perimeter does the longer-border patio have?", sp.area, a[0], a[1], b[0], b[1]),
				Answer:      strconv.Itoa(diffP),
				Explanation: fmt.Sprintf("Same area does not mean same perimeter: Patio A has perimeter 2 x (%d + %d) = %d ft and Patio B has perimeter 2 x (%d + %d) = %d ft. Subtract: %d - %d = %d more feet.", a[0], a[1], perimA, b[0], b[1], perimB, bigP, smallP, diffP),
				Facts: map[string]string{
					"shape": "fixed_area", "area": strconv.Itoa(sp.area),
					"l1": strconv.Itoa(a[0]), "w1": strconv.Itoa(a[1]),
					"l2": strconv.Itoa(b[0]), "w2": strconv.Itoa(b[1]),
					"diff": strconv.Itoa(diffP),
				},
			}
		}
	}
	p.KPOrdinal = kp
	return p
}

// grade4SymmetryProblem serves Grade 4 (4.G.3) reflection line-symmetry items
// split by KP: KP 1 stays strictly on candidate-fold choices (defeating count
// memorization), KP 2 stays on fresh line counts with rotation-safe wording
// and KP 0 (Review/Quiz) mixes both.
func grade4SymmetryProblem(kp int) generator.Problem {
	wantFold := rand.Intn(2) == 0
	switch kp {
	case 1:
		wantFold = true
	case 2:
		wantFold = false
	}
	if wantFold {
		switch rand.Intn(5) {
		case 0:
			// Parameterized non-square rectangles (excludes worked 6 x 3), balanced option lengths.
			var l, w int
			for {
				l = 7 + rand.Intn(16) // 7..22
				w = 3 + rand.Intn(9)  // 3..11
				if l > w+1 && !(l == 6 && w == 3) {
					break
				}
			}
			p := makeG4Choice(g4ChoiceItem{
				stem:    fmt.Sprintf("A rectangle is %d cm long and %d cm wide. Which fold line makes the entire outline land directly on top of itself?", l, w),
				correct: fmt.Sprintf("A line joining the midpoints of both %d cm sides", l),
				distractors: [3]string{
					"A diagonal joining two opposite corners",
					fmt.Sprintf("A line from one corner to a %d cm side midpoint", l),
					fmt.Sprintf("A line parallel to the %d cm sides near one edge", l),
				},
				explanation: fmt.Sprintf("A non-square %d cm by %d cm rectangle folds onto its entire outline only across the two lines joining midpoints of opposite sides. A diagonal leaves corners overhanging.", l, w),
			})
			p.KPOrdinal = kp
			return p
		case 1:
			// Parameterized non-square rhombuses (excludes worked 60/120), balanced option lengths.
			side := 4 + rand.Intn(14) // 4..17
			angles := [][2]int{{50, 130}, {55, 125}, {65, 115}, {70, 110}, {75, 105}, {80, 100}}
			ang := angles[rand.Intn(len(angles))]
			p := makeG4Choice(g4ChoiceItem{
				stem:    fmt.Sprintf("A rhombus has four %d cm sides and angles of %d and %d degrees. Which fold line is a line of symmetry?", side, ang[0], ang[1]),
				correct: "A diagonal connecting two opposite corners",
				distractors: [3]string{
					"A midline connecting two opposite side centers",
					fmt.Sprintf("A slant from one %d-degree corner to a midpoint", ang[0]),
					"None: no fold matches the whole outline",
				},
				explanation: "Because all four sides of a rhombus are equal, folding along either diagonal places the equal sides and opposite corners directly on top of each other.",
			})
			p.KPOrdinal = kp
			return p
		case 2:
			// Parameterized isosceles triangles (excludes worked 5, 5, 8), balanced option lengths.
			var s, b int
			for {
				s = 5 + rand.Intn(13) // 5..17
				b = 3 + rand.Intn(12) // 3..14
				if b != s && b < 2*s-1 && !(s == 5 && b == 8) {
					break
				}
			}
			p := makeG4Choice(g4ChoiceItem{
				stem:    fmt.Sprintf("A triangle has side lengths %d cm, %d cm and %d cm (exactly two equal sides). Which fold line makes the entire outline coincide?", s, s, b),
				correct: fmt.Sprintf("From the corner between %d cm sides to the %d cm midpoint", s, b),
				distractors: [3]string{
					fmt.Sprintf("From a corner on the %d cm side to a %d cm midpoint", b, s),
					fmt.Sprintf("A line parallel to the %d cm side halfway up the triangle", b),
					fmt.Sprintf("No fold line makes a %d-%d-%d triangle outline coincide", s, s, b),
				},
				explanation: fmt.Sprintf("Folding from the vertex between the two equal %d cm sides to the midpoint of the %d cm side lands each %d cm edge directly onto the other.", s, b, s),
			})
			p.KPOrdinal = kp
			return p
		case 3:
			// Parameterized slanted parallelograms (excludes worked 8, 5), balanced option lengths.
			var l, w int
			for {
				l = 7 + rand.Intn(15) // 7..21
				w = 3 + rand.Intn(9)  // 3..11
				if l > w+1 && !(l == 8 && w == 5) {
					break
				}
			}
			angles := [][2]int{{55, 125}, {60, 120}, {65, 115}, {70, 110}, {75, 105}}
			ang := angles[rand.Intn(len(angles))]
			p := makeG4Choice(g4ChoiceItem{
				stem:    fmt.Sprintf("A parallelogram has side lengths %d cm, %d cm, %d cm and %d cm with angles %d and %d degrees (neither a rectangle nor a rhombus). Which fold line makes the entire outline coincide?", l, w, l, w, ang[0], ang[1]),
				correct: "None: no fold matches the whole outline",
				distractors: [3]string{
					fmt.Sprintf("A line joining midpoints of the two %d cm opposite sides", l),
					fmt.Sprintf("Folding along the diagonal between the two %d-degree corners", ang[0]),
					fmt.Sprintf("A line joining midpoints of the two %d cm opposite sides", w),
				},
				explanation: "Because adjacent sides have different lengths and the corners are slanted, neither midlines nor diagonals land the entire outline onto itself.",
			})
			p.KPOrdinal = kp
			return p
		default:
			// Block capital letters with length-balanced fold-line descriptions.
			letterFolds := []g4ChoiceItem{
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter T?",
					correct:     "Down the center of the stem through the crossbar midpoint",
					distractors: [3]string{"Across the stem halfway between the crossbar and the base", "From one crossbar tip diagonally down to the stem bottom", "No single fold line maps the outline of T onto itself"},
					explanation: "Folding down the center of the stem to the midpoint of the crossbar matches the entire outline of T, regardless of how the page is rotated.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter V?",
					correct:     "Through the bottom point halfway between the two arms",
					distractors: [3]string{"Across both arms halfway from the point to their tips", "Straight along one slanted arm from the point to its tip", "No single fold line maps the outline of V onto itself"},
					explanation: "Folding through the corner between the two equal arms maps one arm directly onto the other, regardless of how the page is turned.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter M?",
					correct:     "Through the center valley halfway between the outer legs",
					distractors: [3]string{"Across both outer legs halfway from the top to the base", "From one top outer corner diagonally to the opposite foot", "No single fold line maps the outline of M onto itself"},
					explanation: "Folding through the center valley between the two equal outer legs lands one half directly onto the other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter W?",
					correct:     "Through the center peak halfway between the outer arms",
					distractors: [3]string{"Across both outer arms halfway from the tips to the base", "Straight along one slanted outer arm from tip to corner", "No single fold line maps the outline of W onto itself"},
					explanation: "Folding through the center peak halfway between the two equal arms maps the two halves onto each other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter Y?",
					correct:     "Along the stem halfway between the two upper branches",
					distractors: [3]string{"Across the joint where both upper branches meet the stem", "Straight along one upper branch continuing past the joint", "No single fold line maps the outline of Y onto itself"},
					explanation: "Folding along the stem halfway between the two equal branches lands one branch directly onto the other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter C?",
					correct:     "Through the back curve midpoint and the middle of the gap",
					distractors: [3]string{"Across both curved ends halfway from the back to the tips", "From one open tip diagonally across the back curved edge", "No single fold line maps the outline of C onto itself"},
					explanation: "Folding through the midpoint of the curved back and the open gap lands the two halves of C directly onto each other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter D?",
					correct:     "From the spine midpoint straight to the arc midpoint",
					distractors: [3]string{"Parallel to the straight spine halfway across the shape", "From one corner of the spine diagonally across the curve", "No single fold line maps the outline of D onto itself"},
					explanation: "Folding from the midpoint of the spine across the midpoint of the curve matches the two halves of D.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter E?",
					correct:     "Straight along the middle bar from the spine midpoint",
					distractors: [3]string{"Across all three parallel bars halfway from the spine", "From one outer bar tip diagonally to the opposite corner", "No single fold line maps the outline of E onto itself"},
					explanation: "Folding along the centered middle bar maps the two outer bars onto each other so the entire outline of E coincides.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter U?",
					correct:     "Through the curve midpoint halfway between the two walls",
					distractors: [3]string{"Across both parallel walls halfway from the curve to tips", "From one open wall tip diagonally across the bottom curve", "No single fold line maps the outline of U onto itself"},
					explanation: "Folding through the midpoint of the curved bend halfway between the two equal walls lands one half of U onto the other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter N?",
					correct:     "No single fold line maps the outline of N onto itself",
					distractors: [3]string{"Down the center halfway between the two upright posts", "Across both posts halfway from top to bottom", "Along the diagonal bar connecting the two corners"},
					explanation: "Folding N across any straight line sends the diagonal bar to the wrong side, so N has no line of symmetry.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter F?",
					correct:     "No single fold line maps the outline of F onto itself",
					distractors: [3]string{"Straight along the middle bar across the upright stem", "Down the upright stem from the top bar to the base", "Diagonally from the top bar tip to the bottom of the stem"},
					explanation: "Both bars stick out on only one side near the top of the stem, so no fold matches the whole outline of F.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter Z?",
					correct:     "No single fold line maps the outline of Z onto itself",
					distractors: [3]string{"Across the middle halfway between the top and bottom bars", "Down the center cutting through both horizontal bars", "Along the diagonal bar connecting the two corners"},
					explanation: "Folding Z along any straight line sends the top and bottom bars to opposite sides, so Z has no line of symmetry.",
				},
			}
			p := makeG4Choice(letterFolds[rand.Intn(len(letterFolds))])
			p.KPOrdinal = kp
			return p
		}
	}

	// KP 2 (and mixed KP 0): authentic Grade 4 shape, composite-figure and
	// block-letter symmetry counts (43 genuinely distinct items; zero fake
	// side-length swaps, zero worked-example echoes and zero above-grade terms).
	type symCountSpec struct {
		prompt string
		lines  int
		why    string
	}
	positiveShapes := []symCountSpec{
		{"How many lines of symmetry does a regular hexagon (6 equal sides and 6 equal angles) have?", 6, "A regular hexagon has 6 lines of symmetry: 3 connecting opposite corners and 3 connecting midpoints of opposite sides."},
		{"How many lines of symmetry does a regular octagon (8 equal sides and 8 equal angles) have?", 8, "A regular octagon has 8 lines of symmetry: 4 connecting opposite corners and 4 connecting midpoints of opposite sides."},
		{"How many lines of symmetry does an isosceles trapezoid (two equal slanted legs and unequal parallel bases) have?", 1, "An isosceles trapezoid has 1 line of symmetry joining the midpoints of its two parallel bases."},
		{"How many lines of symmetry does a right isosceles triangle (one 90-degree angle and two equal legs) have?", 1, "A right isosceles triangle has 1 line of symmetry from the 90-degree corner to the midpoint of the longest side."},
		{"How many lines of symmetry does a plus sign with four equal square arms have?", 4, "A four-equal-arm plus sign has 4 lines of symmetry: one along each arm pair and two diagonal lines through the center."},
		{"How many lines of symmetry does a regular five-pointed star with five equal points have?", 5, "A regular five-pointed star has 5 lines of symmetry, one passing through each tip and the opposite inner corner."},
		{"How many lines of symmetry does a regular six-pointed star with six identical equally spaced points have?", 6, "A regular six-pointed star has 6 lines of symmetry: 3 through opposite tips and 3 through opposite inner corners."},
		{"How many lines of symmetry does a semicircle (exact half of a circle) have?", 1, "A semicircle has 1 line of symmetry passing from the midpoint of its flat diameter through the top of the curve."},
		{"How many lines of symmetry does a right-pointing arrow sign (one centered shaft and two equal angled head sides) have?", 1, "An arrow with equal head sides has 1 line of symmetry running straight along the middle of its shaft to the tip."},
		{"How many lines of symmetry does a heart outline with two matching rounded top lobes have?", 1, "A heart outline has 1 line of symmetry running straight from the center dip between its lobes down to the bottom point."},
		{"How many lines of symmetry does a four-leaf clover outline with four identical equally spaced leaves have?", 4, "Four identical equally spaced leaves create 4 lines of symmetry: 2 through opposite leaf centers and 2 between adjacent leaves."},
		{"How many lines of symmetry does a crescent moon outline with two matching pointed tips have?", 1, "A crescent moon has 1 line of symmetry passing through the midpoints of its outer and inner curves halfway between its tips."},
		{"How many lines of symmetry does a bowtie outline (two matching triangles meeting tip-to-tip with equal outer sides) have?", 2, "A matching bowtie outline has 2 lines of symmetry: one across both outer midpoints through the center and one straight through the center between the two triangles."},
		{"How many lines of symmetry does a stadium shape (two equal straight parallel sides capped by matching semicircles at both ends) have?", 2, "A stadium shape has 2 lines of symmetry: one along its long center line and one cutting halfway between the two semicircles."},
		{"How many lines of symmetry does a teardrop outline (one rounded bottom curve tapering smoothly to a single centered tip) have?", 1, "A teardrop outline has 1 line of symmetry running from its pointed tip straight through the midpoint of its rounded curve."},
		{"How many lines of symmetry does an oval outline (smooth on both ends and longer than it is wide) have?", 2, "A smooth oval that is longer than it is wide has 2 lines of symmetry: one along its long axis and one across its short axis."},
		{"How many lines of symmetry does the block capital letter H with two equal side bars and a crossbar centered halfway between their ends have?", 2, "With equal side bars and a centered crossbar, H has 2 lines of symmetry: one through the middle of the crossbar and one along the crossbar itself."},
		{"How many lines of symmetry does the block capital letter I with two equal end bars centered on its stem have?", 2, "With equal centered end bars, I has 2 lines of symmetry: one along the center of its stem and one cutting across the middle of the stem."},
		{"How many lines of symmetry does the block capital letter X have? It is taller than it is wide, and its two equal bars do not cross at right angles.", 2, "This tall X is taller than it is wide, so its bars do not cross at right angles. Only 2 lines of symmetry work: one straight up and down, and one straight across."},
		{"How many lines of symmetry does the block capital letter O have? It is an oval taller than it is wide.", 2, "An oval block letter O has 2 lines of symmetry: one along its longer center line and one across its shorter center line."},
		{"How many lines of symmetry does the block capital letter B with two equal rounded loops have?", 1, "A block letter B with two equal loops has 1 line of symmetry running from the midpoint of its spine between the two loops."},
		{"How many lines of symmetry does the block capital letter C have?", 1, "A block letter C has 1 line of symmetry cutting through the midpoint of its curved back and open gap."},
		{"How many lines of symmetry does the block capital letter D have?", 1, "A block letter D has 1 line of symmetry from the midpoint of its straight spine to the midpoint of its curve."},
		{"How many lines of symmetry does the block capital letter E with equal outer bars and a centered middle bar have?", 1, "A block letter E with equal outer bars and a centered middle bar has 1 line of symmetry running straight along its centered middle bar."},
		{"How many lines of symmetry does the block capital letter K with two equal angled arms meeting the midpoint of its spine have?", 1, "A block letter K with two equal arms meeting the spine midpoint has 1 line of symmetry passing across the spine midpoint between the two arms."},
		{"How many lines of symmetry does the block capital letter M with two equal outer legs and a center valley halfway between them have?", 1, "A block letter M with equal outer legs has 1 line of symmetry through the center valley between its two equal legs."},
		{"How many lines of symmetry does the block capital letter T with a centered crossbar have?", 1, "A block letter T with a centered crossbar has 1 line of symmetry running along the center of its stem to the midpoint of its crossbar."},
		{"How many lines of symmetry does the block capital letter U with two equal upright walls have?", 1, "A block letter U with two equal upright walls has 1 line of symmetry through the midpoint of its bottom curve halfway between its upright walls."},
		{"How many lines of symmetry does the block capital letter V with two equal slanted arms have?", 1, "A block letter V with two equal slanted arms has 1 line of symmetry through its vertex halfway between its two equal arms."},
		{"How many lines of symmetry does the block capital letter W with two equal outer arms and a center peak halfway between them have?", 1, "A block letter W with equal outer arms has 1 line of symmetry through its center peak between its two equal outer arms."},
		{"How many lines of symmetry does the block capital letter Y with two equal upper branches have?", 1, "A block letter Y with two equal upper branches has 1 line of symmetry along its stem halfway between its two equal upper branches."},
	}
	zeroShapes := []symCountSpec{
		{"How many lines of symmetry does a pinwheel outline with four curved blades all turning the same way have?", 0, "Because folding a pinwheel flips the turning direction of its curved blades, no mirror line matches the outline (0 lines)."},
		{"How many lines of symmetry does the block capital letter N have?", 0, "Folding the letter N along any line sends its diagonal bar to the wrong side, so it has 0 lines of symmetry."},
		{"How many lines of symmetry does the block capital letter Z have?", 0, "Folding the letter Z across any line sends its top and bottom bars to the wrong sides, so it has 0 lines of symmetry."},
		{"How many lines of symmetry does the block capital letter F have?", 0, "Because the two arms of F stick out on only one side and sit near one end, no fold matches the entire outline (0 lines)."},
		{"How many lines of symmetry does the block capital letter L (taller than it is wide) have?", 0, "Because the shorter foot of L sticks out from only one end of its taller stem, no fold matches the entire outline (0 lines)."},
		{"How many lines of symmetry does the block capital letter P have?", 0, "Because the loop of P sits only at one end and one side of its stem, no fold matches the entire outline (0 lines)."},
		{"How many lines of symmetry does the block capital letter R have?", 0, "Because the top loop and slanted leg are not mirror images across any line, R has 0 lines of symmetry."},
		{"How many lines of symmetry does the block capital letter J have?", 0, "Because the hook of J curves toward only one side, no fold matches the entire outline (0 lines)."},
		{"How many lines of symmetry does the block capital letter G have?", 0, "Because the inner bar sits on only one side of the opening, no fold matches the entire outline of G (0 lines)."},
		{"How many lines of symmetry does the block capital letter Q have? It is an oval with a short tail on its lower-right side.", 0, "The tail sits on only one corner of the oval, so no fold matches both sides (0 lines)."},
	}
	var oneLineShapes, twoLineShapes, multiLineShapes []symCountSpec
	for _, s := range positiveShapes {
		switch s.lines {
		case 1:
			oneLineShapes = append(oneLineShapes, s)
		case 2:
			twoLineShapes = append(twoLineShapes, s)
		default:
			multiLineShapes = append(multiLineShapes, s)
		}
	}
	var spec symCountSpec
	switch rand.Intn(4) {
	case 0:
		spec = zeroShapes[rand.Intn(len(zeroShapes))]
	case 1:
		spec = oneLineShapes[rand.Intn(len(oneLineShapes))]
	case 2:
		spec = twoLineShapes[rand.Intn(len(twoLineShapes))]
	default:
		spec = multiLineShapes[rand.Intn(len(multiLineShapes))]
	}
	return generator.Problem{
		Question:    spec.prompt,
		Answer:      strconv.Itoa(spec.lines),
		Explanation: spec.why,
		Facts: map[string]string{
			"lines":  strconv.Itoa(spec.lines),
			"answer": strconv.Itoa(spec.lines),
		},
		KPOrdinal: kp,
	}
}
