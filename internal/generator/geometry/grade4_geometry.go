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
}

func makeG4Choice(item g4ChoiceItem) generator.Problem {
	p := generator.MultipleChoice(item.stem, item.correct, item.distractors[0], item.distractors[1], item.distractors[2])
	p.Explanation = item.explanation
	p.Facts = map[string]string{"answer": item.correct}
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
			stem:        "A lighthouse beam starts at the lantern bulb and shines straight out across the sea without stopping. Which figure models this beam?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "The beam has 1 starting endpoint (the bulb) and continues straight in one direction, which matches a ray.",
		},
		{
			stem:        "A straight compass track on a chart carries arrows pointing past both M and N so it never stops on either side. Which figure is drawn?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "Arrows on both ends show 0 endpoints and endless straight extension in both directions, which matches a line.",
		},
		{
			stem:        "A single dot marked P on a harbor chart names one exact location with no length or width. Which figure is marked?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Line"},
			explanation: "A point names an exact spot on a map or diagram and has no length or width.",
		},
		{
			stem:        "Compare ray CD and line segment CD. How do their endpoints differ?",
			correct:     "A ray has 1 endpoint while a line segment has 2 endpoints",
			distractors: [3]string{"A ray has 2 endpoints while a line segment has 1 endpoint", "Both a ray and a line segment go on forever in both directions", "Neither a ray nor a line segment has any endpoints"},
			explanation: "Count the endpoints: a line has 0, a ray has 1 and a line segment has 2.",
		},
		{
			stem:        "A lighthouse beam starts at one bulb and shines straight out to sea, while a wooden plank stretches between two harbor posts. Which statement correctly compares their endpoints?",
			correct:     "The beam has 1 endpoint while the plank has 2 endpoints",
			distractors: [3]string{"The beam has 2 endpoints while the plank has 1 endpoint", "Both the beam and the plank have 0 endpoints", "Both the beam and the plank have 2 endpoints"},
			explanation: "The beam models a ray (1 starting endpoint at the bulb), while the plank between two posts models a line segment (2 endpoints).",
		},
	}
	pairs := []g4ChoiceItem{
		{
			stem:        "Two straight dock rails stay the exact same distance apart and never cross, even if extended forever. What kind of lines are they?",
			correct:     "Parallel lines",
			distractors: [3]string{"Perpendicular lines", "Intersecting lines that cross at one point", "Rays with one shared endpoint"},
			explanation: "Parallel lines stay an equal distance apart everywhere and never meet, no matter how far you extend them.",
		},
		{
			stem:        "Two straight roads cross to form four square 90-degree corners. What kind of lines are they?",
			correct:     "Perpendicular lines",
			distractors: [3]string{"Parallel lines", "Lines that never meet", "Line segments with no intersection"},
			explanation: "Perpendicular lines intersect at a right angle (90 degrees), forming square corners where they meet.",
		},
		{
			stem:        "Two straight lines cross like an X, making angles of 65 degrees and 115 degrees. Are they perpendicular?",
			correct:     "No, they are intersecting lines but not perpendicular",
			distractors: [3]string{"Yes, all crossing lines are perpendicular", "Yes, because they share a point", "No, they are parallel lines"},
			explanation: "Intersecting lines simply cross. They are perpendicular only when they cross at an exact 90-degree right angle.",
		},
		{
			stem:        "Two straight harbor paths cross like an X, making four 90-degree corners. How are these two paths related?",
			correct:     "They are perpendicular lines",
			distractors: [3]string{"They are parallel lines", "They are intersecting lines that are not perpendicular", "They are rays that never meet"},
			explanation: "Even when tilted like an X, two lines that meet at 90-degree corners are perpendicular.",
		},
		{
			stem:        "Two short segments do not touch right now, but their lines tilt slightly toward each other. Are the lines parallel?",
			correct:     "No, because extending the lines makes them cross",
			distractors: [3]string{"No, because segments can never lie on parallel lines", "Yes, because the drawn segments do not touch", "Yes, any two separate segments are parallel"},
			explanation: "Parallel lines must keep the exact same distance apart forever. Tilted lines will cross once extended, so they are not parallel.",
		},
		{
			stem:        "The letter L has a vertical side meeting a horizontal bottom at a square corner. How are those two segments related?",
			correct:     "They are perpendicular",
			distractors: [3]string{"They are parallel", "They have no endpoints", "They never meet"},
			explanation: "Segments that meet at a 90-degree square corner are perpendicular.",
		},
		{
			stem:        "Which pair of edges on a rectangular wooden plank is parallel?",
			correct:     "The top edge and the bottom edge",
			distractors: [3]string{"The top edge and the left edge", "The bottom edge and the right edge", "Two edges that meet at a corner"},
			explanation: "Opposite edges of a rectangle stay the same distance apart and never cross, so they are parallel. Adjacent edges meet at a 90-degree corner and are perpendicular.",
		},
	}
	var pool []g4ChoiceItem
	switch kp {
	case 1:
		pool = figures
	case 2:
		pool = pairs
	default:
		pool = append(append([]g4ChoiceItem{}, figures...), pairs...)
	}
	p := makeG4Choice(pool[rand.Intn(len(pool))])
	p.KPOrdinal = kp
	return p
}

// grade4AngleTypesProblem serves Grade 4 (4.MD.5 / 4.G.1) angle items split
// cleanly by KP: KP 1 stays strictly on classifying turns (using applied turns
// and unseen boundaries, never repeating bare 90/180 definitions), KP 2 stays
// strictly on ray-length invariance (lengthening or shortening arms without
// changing the turn) and KP 0 (Review/Quiz) mixes both.
func grade4AngleTypesProblem(kp int) generator.Problem {
	turns := []g4ChoiceItem{
		{
			stem:        "A clock hand sweeps from 12 to 3, making one quarter of a full turn. What type of angle did it sweep?",
			correct:     "Right angle",
			distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
			explanation: "One quarter of a 360-degree turn is 90 degrees, which is a right angle.",
		},
		{
			stem:        "A harbor gate swings from closed until it lies completely flat in the opposite direction (a half turn). What type of angle did it open through?",
			correct:     "Straight angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
			explanation: "One half of a 360-degree turn is 180 degrees, forming a straight angle.",
		},
		{
			stem:        "A weather vane turns 89 degrees — just 1 degree shy of a quarter turn. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "Any turn strictly between 0 and 90 degrees is acute. Even 89 degrees is smaller than 90 degrees, so it is acute.",
		},
		{
			stem:        "A sailboat turns 91 degrees — just 1 degree past a quarter turn. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Right angle", "Acute angle", "Straight angle"},
			explanation: "An angle strictly between 90 and 180 degrees is obtuse. Because 91 degrees is wider than 90 and less than 180, it is obtuse.",
		},
		{
			stem:        "A bridge arm opens to 179 degrees — just 1 degree shy of lying flat. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Straight angle", "Right angle", "Acute angle"},
			explanation: "A straight angle must be an exact 180-degree half turn. Because 179 degrees is between 90 and 180 degrees, it is obtuse.",
		},
		{
			stem:        "An angle measures 35 degrees. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "35 degrees is less than a 90-degree square corner, so it is an acute angle.",
		},
		{
			stem:        "An angle measures 142 degrees. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Acute angle", "Right angle", "Straight angle"},
			explanation: "142 degrees is wider than a 90-degree square corner and less than a 180-degree straight angle, so it is obtuse.",
		},
		{
			stem:        "An angle measures 62 degrees. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "Because 62 degrees is strictly less than 90 degrees, it is an acute angle.",
		},
		{
			stem:        "An angle measures 115 degrees. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Acute angle", "Right angle", "Straight angle"},
			explanation: "115 degrees lies between 90 degrees and 180 degrees, so it is an obtuse angle.",
		},
		{
			stem:        "A lighthouse beam makes an exact quarter turn from North to East. What type of angle did it turn through?",
			correct:     "Right angle",
			distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
			explanation: "A full turn is 360 degrees, so one quarter turn is 360 / 4 = 90 degrees, which is a right angle.",
		},
		{
			stem:        "A compass needle makes an exact half turn from North to South. What type of angle did it turn through?",
			correct:     "Straight angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
			explanation: "Half of a 360-degree full turn is 180 degrees, which forms a straight angle.",
		},
	}
	rayLengths := []g4ChoiceItem{
		{
			stem:        "Angle A and Angle B both open to 30 degrees, but the rays of Angle B are drawn three times as long. Which angle is larger?",
			correct:     "Neither — both angles have the exact same measure of 30 degrees",
			distractors: [3]string{"Angle B is three times as large (90 degrees)", "Angle B is larger because its rays are longer", "Both are 90 degrees because the rays tripled"},
			explanation: "An angle measures the amount of turn between two rays, not how long the rays are drawn. Both angles measure 30 degrees.",
		},
		{
			stem:        "A sailor draws a 65-degree angle on a chart, then shortens both arms without turning them. What is the measure of the angle now?",
			correct:     "Still 65 degrees",
			distractors: [3]string{"Smaller than 65 degrees because the arms got shorter", "Half as wide (about 32 degrees)", "Larger than 65 degrees because the tips are closer"},
			explanation: "Shortening the arms does not change the amount of turn between them, so the angle stays exactly 65 degrees.",
		},
		{
			stem:        "A spotlight beam opens to a 110-degree angle and stretches twice as far across the harbor. How does the angle's measure change?",
			correct:     "It stays 110 degrees because lengthening the rays does not change the turn",
			distractors: [3]string{"It doubles to 220 degrees", "It grows wider because the beam covers more water", "It shrinks to 55 degrees"},
			explanation: "An angle depends only on the turn between its two rays, never on how far the rays reach. The angle stays 110 degrees.",
		},
		{
			stem:        "Two corners on a dock map both form exact 90-degree right angles, but one corner has 1 cm sides and the other has 10 cm sides. Which angle is wider?",
			correct:     "Neither — both corners measure 90 degrees",
			distractors: [3]string{"Ten times wider on the 10 cm corner", "The 10 cm corner is obtuse while the 1 cm corner is right", "The 1 cm corner is acute because its sides are tiny"},
			explanation: "Side length never changes angle size. Both corners make an exact quarter turn of 90 degrees.",
		},
		{
			stem:        "A compass angle opens to 48 degrees. If you extend one ray longer while keeping both rays pointing in the same directions, what is the angle's measure?",
			correct:     "It remains 48 degrees",
			distractors: [3]string{"It becomes 96 degrees", "It becomes a right angle", "It shrinks below 48 degrees"},
			explanation: "Extending one ray without turning it keeps the exact same opening between the two rays: 48 degrees.",
		},
	}
	var pool []g4ChoiceItem
	switch kp {
	case 1:
		pool = turns
	case 2:
		pool = rayLengths
	default:
		pool = append(append([]g4ChoiceItem{}, turns...), rayLengths...)
	}
	p := makeG4Choice(pool[rand.Intn(len(pool))])
	p.KPOrdinal = kp
	return p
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
		for a+delta > 175 || delta == a || (a == 20 && delta == 55) || (a == 30 && delta == 80) {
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
			if (a == 35 && b == 55) || (a == 55 && b == 35) || (a == 20 && b == 75) || (a == 75 && b == 20) || (a == 40 && b == 65) || (a == 65 && b == 40) {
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
		// Split a 90-degree right angle (4.MD.7), excluding worked 35/55.
		a := 15 + rand.Intn(60) // 15..74
		if a == 45 || a == 35 || a == 55 {
			a = 28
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
// by angles (acute, right, obtuse) and by sides (equilateral, isosceles, scalene).
func grade4TriangleTypesProblem() generator.Problem {
	items := []g4ChoiceItem{
		{
			stem:        "A triangle is rotated so its 90-degree corner points toward the left, with the other two angles measuring 35 degrees and 55 degrees. How is it classified by its angles?",
			correct:     "Right triangle",
			distractors: [3]string{"Acute triangle", "Obtuse triangle", "Equilateral triangle"},
			explanation: "Any triangle with one 90-degree angle is a right triangle, no matter which direction it is rotated.",
		},
		{
			stem:        "A triangle has angles measuring 70 degrees, 60 degrees and 50 degrees. How is it classified by its angles?",
			correct:     "Acute triangle",
			distractors: [3]string{"Right triangle", "Obtuse triangle", "Straight triangle"},
			explanation: "All three angles (70, 60 and 50 degrees) are less than 90 degrees, so it is an acute triangle.",
		},
		{
			stem:        "A triangle has angles measuring 115 degrees, 40 degrees and 25 degrees. How is it classified by its angles?",
			correct:     "Obtuse triangle",
			distractors: [3]string{"Acute triangle", "Right triangle", "Equilateral triangle"},
			explanation: "Because one angle (115 degrees) is greater than 90 degrees, the triangle is an obtuse triangle.",
		},
		{
			stem:        "A triangle has angles measuring 88 degrees, 52 degrees and 40 degrees. How is it classified by its angles?",
			correct:     "Acute triangle",
			distractors: [3]string{"Right triangle", "Obtuse triangle", "Straight triangle"},
			explanation: "Even though 88 degrees is close to 90 degrees, all three angles are strictly less than 90 degrees, so it is an acute triangle.",
		},
		{
			stem:        "A triangle has angles measuring 95 degrees, 50 degrees and 35 degrees. How is it classified by its angles?",
			correct:     "Obtuse triangle",
			distractors: [3]string{"Right triangle", "Acute triangle", "Equilateral triangle"},
			explanation: "95 degrees is greater than 90 degrees, so the triangle has one obtuse angle and is an obtuse triangle.",
		},
		{
			stem:        "A triangle has angles measuring 90 degrees, 30 degrees and 60 degrees. How is it classified by its angles?",
			correct:     "Right triangle",
			distractors: [3]string{"Acute triangle", "Obtuse triangle", "Equilateral triangle"},
			explanation: "One angle measures exactly 90 degrees, which makes it a right triangle.",
		},
		{
			stem:        "A triangle has side lengths 7 cm, 7 cm and 7 cm. What is its most specific name by side lengths?",
			correct:     "Equilateral triangle",
			distractors: [3]string{"Scalene triangle", "Right triangle", "Obtuse triangle"},
			explanation: "All three sides have the exact same length (7 cm), so its most specific side name is an equilateral triangle.",
		},
		{
			stem:        "A triangle has side lengths 7 m, 7 m and 10 m. What is its most specific name by side lengths?",
			correct:     "Isosceles triangle",
			distractors: [3]string{"Equilateral triangle", "Scalene triangle", "Right triangle"},
			explanation: "Two sides are equal (7 m and 7 m) while the third side is different (10 m), so it is an isosceles triangle.",
		},
		{
			stem:        "A triangle has side lengths 5 in, 8 in and 11 in. How is it classified by its side lengths?",
			correct:     "Scalene triangle",
			distractors: [3]string{"Isosceles triangle", "Equilateral triangle", "Right triangle"},
			explanation: "All three sides have different lengths (5, 8 and 11), so it is a scalene triangle.",
		},
		{
			stem:        "A triangle has side lengths 9 ft, 12 ft and 15 ft, with one 90-degree angle. Which pair of names describes it accurately?",
			correct:     "Right scalene triangle",
			distractors: [3]string{"Right equilateral triangle", "Acute isosceles triangle", "Obtuse scalene triangle"},
			explanation: "Its one 90-degree angle makes it a right triangle, and its three unequal sides (9, 12 and 15) make it scalene.",
		},
		{
			stem:        "Can a triangle ever have two right (90-degree) angles?",
			correct:     "No, because two 90-degree corners make parallel sides that cannot close into a triangle",
			distractors: [3]string{"No, because a triangle can never have any 90-degree angle at all", "Yes, if the third angle is acute", "Yes, any isosceles triangle has two right angles"},
			explanation: "Two 90-degree corners already use 180 degrees and send the two sides straight up parallel to each other, so they can never meet at a third vertex.",
		},
		{
			stem:        "A triangle has two equal sides and one angle measuring 100 degrees. Which pair of names fits it?",
			correct:     "Obtuse isosceles triangle",
			distractors: [3]string{"Right isosceles triangle", "Acute equilateral triangle", "Obtuse scalene triangle"},
			explanation: "The 100-degree angle makes it obtuse and the two equal sides make it isosceles.",
		},
	}
	return makeG4Choice(items[rand.Intn(len(items))])
}

// grade4QuadTypesProblem serves Grade 4 (4.G.2) quadrilateral classification
// split by KP: KP 1 stays on naming figures from properties; KP 2 stays on
// shared traits and inclusion hierarchy; KP 0 (Review/Quiz) mixes both.
func grade4QuadTypesProblem(kp int) generator.Problem {
	naming := []g4ChoiceItem{
		{
			stem:        "A four-sided figure has 4 equal sides (each 6 cm) and 4 right (90-degree) angles. What is its most specific name?",
			correct:     "Square",
			distractors: [3]string{"A shape with no right angles", "Scalene quadrilateral", "Non-square rectangle"},
			explanation: "Four equal sides plus four right angles defines a square.",
		},
		{
			stem:        "A four-sided figure has 4 right angles, with two opposite sides of 9 m and the other two sides of 4 m. What is its most specific name?",
			correct:     "Rectangle",
			distractors: [3]string{"Square", "Rhombus", "A shape with only one pair of parallel sides"},
			explanation: "It has 4 right angles, which makes it a rectangle. Because 9 m does not equal 4 m, it is not a square.",
		},
		{
			stem:        "A four-sided figure has 4 equal sides of 5 cm, opposite sides parallel and angles of 60, 120, 60 and 120 degrees. What is its most specific name?",
			correct:     "Rhombus",
			distractors: [3]string{"Square", "Rectangle", "A shape with only one pair of parallel sides"},
			explanation: "Four equal sides define a rhombus. Because its angles are 60 and 120 degrees rather than 90 degrees, it is a rhombus and not a square.",
		},
		{
			stem:        "A four-sided figure has two pairs of parallel sides, side lengths 8 m, 5 m, 8 m and 5 m plus no right angles. What is its most specific name?",
			correct:     "Parallelogram",
			distractors: [3]string{"Rectangle", "Rhombus", "Square"},
			explanation: "Two pairs of parallel sides make it a parallelogram. Without right angles it is not a rectangle, and without four equal sides it is not a rhombus.",
		},
		{
			stem:        "A four-sided figure has exactly one pair of parallel sides. What is it called?",
			correct:     "Trapezoid",
			distractors: [3]string{"Parallelogram", "Rectangle", "Rhombus"},
			explanation: "A quadrilateral with exactly one pair of parallel sides is a trapezoid. Parallelograms, rectangles, rhombuses and squares all have two pairs of parallel sides.",
		},
		{
			stem:        "A square traffic sign is hung from one corner so all four edges slant at 45 degrees. Its four sides are still equal and its four corners are still 90 degrees. What is its most specific name?",
			correct:     "Still a square",
			distractors: [3]string{"Only a rhombus, no longer a square", "A quadrilateral with no right angles", "A triangle"},
			explanation: "Turning a shape never changes its side lengths or angles. Because it still has 4 equal sides and 4 right angles, its most specific name is still a square.",
		},
	}
	hierarchy := []g4ChoiceItem{
		{
			stem:        "Which statement about squares and rectangles is always true?",
			correct:     "Every square is also a rectangle",
			distractors: [3]string{"Every rectangle is also a square", "No square can be a rectangle", "A rectangle never has parallel sides"},
			explanation: "A rectangle only needs four right angles (and opposite sides parallel and equal). Every square meets that rule, so every square is a special rectangle.",
		},
		{
			stem:        "Why does a square also count as a rhombus?",
			correct:     "Because all four sides of a square have equal length",
			distractors: [3]string{"Because every rhombus has four 90-degree corners", "Because a rhombus has only one pair of parallel sides", "A square never counts as a rhombus"},
			explanation: "A rhombus is defined by having four equal sides. Every square has four equal sides, so every square belongs inside the rhombus family.",
		},
		{
			stem:        "Which quadrilateral ALWAYS has perpendicular adjacent sides (forming 90-degree corners)?",
			correct:     "Rectangle",
			distractors: [3]string{"Any trapezoid", "Any rhombus", "Any parallelogram"},
			explanation: "Every rectangle has four 90-degree corners, so every pair of adjacent sides is perpendicular. Parallelograms, rhombuses and trapezoids can have slanted angles.",
		},
		{
			stem:        "Which property is shared by EVERY rectangle, rhombus and square?",
			correct:     "Two pairs of parallel opposite sides",
			distractors: [3]string{"Four right angles", "Four equal side lengths", "Exactly one pair of parallel sides"},
			explanation: "Rectangles, rhombuses and squares are all members of the parallelogram family, so every one of them has two pairs of parallel opposite sides.",
		},
		{
			stem:        "Is every rectangle also a square?",
			correct:     "No, because a rectangle's adjacent sides do not have to be equal",
			distractors: [3]string{"Yes, because both have four right angles", "Yes, because both have two pairs of parallel sides", "No, because a rectangle has no right angles"},
			explanation: "A 10 m by 3 m rectangle has four right angles, yet its sides are not all equal, so it is a rectangle and not a square.",
		},
		{
			stem:        "Is every rhombus also a square?",
			correct:     "No, because a rhombus can have slanted angles instead of four 90-degree corners",
			distractors: [3]string{"Yes, because every rhombus has four equal sides", "Yes, because every rhombus has four right angles", "No, because a square has unequal sides"},
			explanation: "A rhombus with 60-degree and 120-degree corners has four equal sides yet no right angles, so it is a rhombus and not a square.",
		},
		{
			stem:        "A four-sided figure has four equal sides and no right angles. Must its opposite sides still be parallel?",
			correct:     "Yes, because four equal sides make it a rhombus, which belongs to the parallelogram family",
			distractors: [3]string{"No, only shapes with 90-degree corners have parallel sides", "No, it can only have one pair of parallel sides", "Yes, only if all four sides are tilted at 45 degrees"},
			explanation: "Four equal sides define a rhombus, and every rhombus has two pairs of parallel opposite sides even when its corners slant.",
		},
	}
	var pool []g4ChoiceItem
	switch kp {
	case 1:
		pool = naming
	case 2:
		pool = hierarchy
	default:
		pool = append(append([]g4ChoiceItem{}, naming...), hierarchy...)
	}
	p := makeG4Choice(pool[rand.Intn(len(pool))])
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

// grade4QuadAreaProblem serves Grade 4 (4.MD.3) rectangle and square area
// problems split by KP: KP 1 stays strictly on direct area (length x width and
// s x s), KP 2 stays strictly on missing width (area / length) and KP 0 mixes both.
func grade4QuadAreaProblem(kp int, diff float64) generator.Problem {
	branch := rand.Intn(3)
	switch kp {
	case 1:
		branch = rand.Intn(2) // KP 1: direct rectangle or square area only.
	case 2:
		branch = 2 // KP 2: missing side from area and length only.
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
		for w == l || l*w == 2*(l+w) || (l == 6 && w == 4) {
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
	default:
		// Missing width from area and length (4.MD.3), keeping l > w and excluding worked A=56, L=8.
		l := 5 + rand.Intn(8) // 5..12
		w := 3 + rand.Intn(7) // 3..9
		if l < w {
			l, w = w, l
		}
		if w == l {
			l++
		}
		if l == 8 && w == 7 {
			l = 9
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
			// Parameterized non-square rectangles (excludes worked 6 x 3).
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
				correct: fmt.Sprintf("A line joining the midpoints of the two %d cm sides", l),
				distractors: [3]string{
					"A diagonal from one corner to the opposite corner",
					fmt.Sprintf("A line from one corner to the midpoint of a %d cm side", l),
					fmt.Sprintf("A line parallel to the %d cm sides located 1 cm from one edge", l),
				},
				explanation: fmt.Sprintf("A non-square %d cm by %d cm rectangle folds onto its entire outline only across the two lines joining midpoints of opposite sides. A diagonal leaves corners overhanging.", l, w),
			})
			p.KPOrdinal = kp
			return p
		case 1:
			// Parameterized non-square rhombuses (excludes worked 60/120).
			side := 4 + rand.Intn(14) // 4..17
			angles := [][2]int{{50, 130}, {55, 125}, {65, 115}, {70, 110}, {75, 105}, {80, 100}}
			ang := angles[rand.Intn(len(angles))]
			p := makeG4Choice(g4ChoiceItem{
				stem:    fmt.Sprintf("A rhombus has four %d cm sides and angles of %d and %d degrees. Which fold line is a line of symmetry?", side, ang[0], ang[1]),
				correct: "A diagonal connecting two opposite corners",
				distractors: [3]string{
					"A line joining the midpoints of two opposite sides",
					fmt.Sprintf("A fold through just one %d-degree corner and a side midpoint", ang[0]),
					"No fold line makes the entire outline coincide",
				},
				explanation: "Because all four sides of a rhombus are equal, folding along either diagonal places the equal sides and opposite corners directly on top of each other.",
			})
			p.KPOrdinal = kp
			return p
		case 2:
			// Parameterized isosceles triangles (excludes worked 5, 5, 8).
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
				correct: fmt.Sprintf("The fold from the corner between the two %d cm sides to the midpoint of the %d cm side", s, b),
				distractors: [3]string{
					fmt.Sprintf("The fold from a corner on the %d cm side to the midpoint of a %d cm side", b, s),
					fmt.Sprintf("A fold parallel to the %d cm side halfway across", b),
					"No fold line makes the entire outline coincide",
				},
				explanation: fmt.Sprintf("Folding from the vertex between the two equal %d cm sides to the midpoint of the %d cm side lands each %d cm edge directly onto the other.", s, b, s),
			})
			p.KPOrdinal = kp
			return p
		case 3:
			// Parameterized slanted parallelograms (neither rectangle nor rhombus; excludes worked 8, 5).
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
				correct: "None — every fold leaves parts of the outline overhanging",
				distractors: [3]string{
					fmt.Sprintf("A line joining the midpoints of the two %d cm sides", l),
					fmt.Sprintf("Folding along the diagonal connecting the two %d-degree corners", ang[0]),
					fmt.Sprintf("A line joining the midpoints of the two %d cm sides", w),
				},
				explanation: "Because adjacent sides have different lengths and the corners are slanted, neither midlines nor diagonals land the entire outline onto itself.",
			})
			p.KPOrdinal = kp
			return p
		default:
			// Symmetric block capital letters with clean fold-line descriptions.
			letterFolds := []g4ChoiceItem{
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter T?",
					correct:     "A line running straight down the center of the stem to the midpoint of the crossbar",
					distractors: [3]string{"A line cutting across the stem halfway along its length", "A diagonal from one tip of the crossbar to the foot of the stem", "Two lines: one down the stem and one across the stem"},
					explanation: "Folding down the center of the stem to the midpoint of the crossbar matches the entire outline of T, regardless of how the page is rotated.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter V?",
					correct:     "A line through the point between its arms and the midpoint of the open gap",
					distractors: [3]string{"A line cutting across both arms halfway from the point to the tips", "A line running along one of the slanted arms", "No fold line makes the outline of V coincide"},
					explanation: "Folding through the corner between the two equal arms maps one arm directly onto the other, regardless of how the page is turned.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter M?",
					correct:     "A line straight through the center valley halfway between the two outer legs",
					distractors: [3]string{"A line cutting halfway across the two outer legs", "A diagonal from one outer corner to the opposite foot", "No fold line makes the outline of M coincide"},
					explanation: "Folding through the center valley between the two equal outer legs lands one half directly onto the other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter W?",
					correct:     "A line straight through the center peak halfway between the two outer arms",
					distractors: [3]string{"A line cutting halfway across both outer arms", "A line running along one outer arm", "No fold line makes the outline of W coincide"},
					explanation: "Folding through the center peak halfway between the two equal arms maps the two halves onto each other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter Y?",
					correct:     "A line running along the stem and halfway between the two equal branches",
					distractors: [3]string{"A line cutting across the joint where the branches meet the stem", "A line continuing straight along one branch", "No fold line makes the outline of Y coincide"},
					explanation: "Folding along the stem halfway between the two equal branches lands one branch directly onto the other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter C?",
					correct:     "A line through the midpoint of the curved back and the middle of the open gap",
					distractors: [3]string{"A line cutting halfway across both curved ends", "A diagonal from one open tip across the back", "No fold line makes the outline of C coincide"},
					explanation: "Folding through the midpoint of the curved back and the open gap lands the two halves of C directly onto each other.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter D?",
					correct:     "A line from the midpoint of the straight spine across the midpoint of the curved arc",
					distractors: [3]string{"A line parallel to the straight spine halfway across the shape", "A diagonal from one end of the spine across the curve", "No fold line makes the outline of D coincide"},
					explanation: "Folding from the midpoint of the spine across the midpoint of the curve matches the two halves of D.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter E?",
					correct:     "A line running along the center bar from the midpoint of the spine",
					distractors: [3]string{"A line cutting halfway across all three parallel bars", "A diagonal from one outer bar tip to the opposite spine corner", "No fold line makes the outline of E coincide"},
					explanation: "Folding along the centered middle bar maps the two outer bars onto each other so the entire outline of E coincides.",
				},
				{
					stem:        "Which fold line is a line of symmetry for the block capital letter U?",
					correct:     "A line through the midpoint of the curved bend halfway between the two parallel walls",
					distractors: [3]string{"A line cutting halfway across both parallel walls", "A diagonal from one wall tip across the curved bend", "No fold line makes the outline of U coincide"},
					explanation: "Folding through the midpoint of the curved bend halfway between the two equal walls lands one half of U onto the other.",
				},
			}
			p := makeG4Choice(letterFolds[rand.Intn(len(letterFolds))])
			p.KPOrdinal = kp
			return p
		}
	}

	// KP 2 (and mixed KP 0): wide parameterized regular-polygon, isosceles-trapezoid and
	// block-letter pool (>200 distinct items) excluding KP 1/diagram/worked shapes, keeping
	// zero-line answers under 20% and pairing cleanly with GeoShapeVisual SVG figures.
	type symCountSpec struct {
		prompt string
		lines  int
		why    string
	}
	var spec symCountSpec
	roll := rand.Intn(100)
	switch {
	case roll < 44:
		// Regular polygons (n = 6..12, varied side lengths 3..18 cm; excludes worked pentagon and bare square/equilateral).
		regs := []struct {
			name string
			n    int
			why  string
		}{
			{"regular hexagon", 6, "A regular hexagon has 6 lines of symmetry: 3 connecting opposite corners and 3 connecting midpoints of opposite sides."},
			{"regular heptagon", 7, "A regular heptagon has 7 lines of symmetry, one from each of its 7 corners to the midpoint of the opposite side."},
			{"regular octagon", 8, "A regular octagon has 8 lines of symmetry: 4 connecting opposite corners and 4 connecting midpoints of opposite sides."},
			{"regular nonagon", 9, "A regular nonagon has 9 lines of symmetry, one from each of its 9 corners to the midpoint of the opposite side."},
			{"regular decagon", 10, "A regular decagon has 10 lines of symmetry: 5 connecting opposite corners and 5 connecting midpoints of opposite sides."},
			{"regular hendecagon", 11, "A regular hendecagon has 11 lines of symmetry, one from each of its 11 corners to the midpoint of the opposite side."},
			{"regular dodecagon", 12, "A regular dodecagon has 12 lines of symmetry: 6 connecting opposite corners and 6 connecting midpoints of opposite sides."},
		}
		r := regs[rand.Intn(len(regs))]
		side := 3 + rand.Intn(16) // 3..18 cm
		spec = symCountSpec{
			prompt: fmt.Sprintf("How many lines of symmetry does a %s (%d equal %d cm sides and %d equal angles) have?", r.name, r.n, side, r.n),
			lines:  r.n,
			why:    r.why,
		}
	case roll < 64:
		// Isosceles trapezoids (1 line connecting midpoints of the parallel bases).
		// Enforce 2*leg > bot - top strictly so every trapezoid has positive height.
		top := 4 + rand.Intn(9)               // 4..12
		diff := 4 + rand.Intn(9)              // 4..12
		bot := top + diff                     // top+4 .. top+12
		leg := diff/2 + 2 + rand.Intn(8)      // guarantees 2*leg >= diff + 3 > diff
		spec = symCountSpec{
			prompt: fmt.Sprintf("How many lines of symmetry does an isosceles trapezoid with parallel bases %d cm and %d cm and two equal %d cm legs have?", top, bot, leg),
			lines:  1,
			why:    "An isosceles trapezoid has 1 line of symmetry joining the midpoints of its two parallel bases.",
		}
	case roll < 84:
		// Block capital letters with 1 or 2 lines of symmetry (excludes worked A and S).
		// Use uniform "the block capital letter" phrasing across both positive and zero-line
		// stems and avoid "symmetric" so stem wording never cues the answer.
		letters := []symCountSpec{
			{"How many lines of symmetry does the block capital letter H with two equal side bars and a crossbar centered halfway between their ends have?", 2, "With equal side bars and a centered crossbar, H has 2 lines of symmetry: one through the middle of the crossbar and one along the crossbar itself."},
			{"How many lines of symmetry does the block capital letter I with two equal end bars centered on its stem have?", 2, "With equal centered end bars, I has 2 lines of symmetry: one along the center of its stem and one cutting across the middle of the stem."},
			{"How many lines of symmetry does the block capital letter X (taller than it is wide, with two equal bars crossing at their midpoints, not at right angles) have?", 2, "Because the tall X is taller than it is wide and its equal bars do not cross at right angles, folding along a bar misses the tips; only the 2 lines bisecting the acute and obtuse angles at the center match the whole outline."},
			{"How many lines of symmetry does the block capital letter O (drawn as an oval taller than it is wide) have?", 2, "An oval block letter O has 2 lines of symmetry: one along its longer center axis and one across its shorter center axis."},
			{"How many lines of symmetry does the block capital letter B with two equal rounded loops have?", 1, "A block letter B with two equal loops has 1 line of symmetry running from the midpoint of its spine between the two loops."},
			{"How many lines of symmetry does the block capital letter C have?", 1, "A block letter C has 1 line of symmetry cutting through the midpoint of its curved back and open gap."},
			{"How many lines of symmetry does the block capital letter D have?", 1, "A block letter D has 1 line of symmetry from the midpoint of its straight spine to the midpoint of its curve."},
			{"How many lines of symmetry does the block capital letter E with equal outer bars and a centered middle bar have?", 1, "A block letter E with equal outer bars and a centered middle bar has 1 line of symmetry running straight along its centered middle bar."},
			{"How many lines of symmetry does the block capital letter M with two equal outer legs and a center valley halfway between them have?", 1, "A block letter M with equal outer legs has 1 line of symmetry through the center valley between its two equal legs."},
			{"How many lines of symmetry does the block capital letter T with a centered crossbar have?", 1, "A block letter T with a centered crossbar has 1 line of symmetry running along the center of its stem to the midpoint of its crossbar."},
			{"How many lines of symmetry does the block capital letter U with two equal upright walls have?", 1, "A block letter U with equal upright walls has 1 line of symmetry through the midpoint of its bottom curve halfway between its upright walls."},
			{"How many lines of symmetry does the block capital letter V with two equal slanted arms have?", 1, "A block letter V with equal slanted arms has 1 line of symmetry through its vertex halfway between its two equal arms."},
			{"How many lines of symmetry does the block capital letter W with two equal outer arms and a center peak halfway between them have?", 1, "A block letter W with equal outer arms has 1 line of symmetry through its center peak between its two equal outer arms."},
			{"How many lines of symmetry does the block capital letter Y with two equal upper branches have?", 1, "A block letter Y with equal upper branches has 1 line of symmetry along its stem halfway between its two equal upper branches."},
		}
		spec = letters[rand.Intn(len(letters))]
	default:
		// Asymmetric block capital letters (~16% total; 0 lines of symmetry).
		asym := []symCountSpec{
			{"How many lines of symmetry does the block capital letter N have?", 0, "Folding the letter N along any line sends its diagonal bar to the wrong side, so it has 0 lines of symmetry."},
			{"How many lines of symmetry does the block capital letter Z have?", 0, "Folding the letter Z across any line sends its top and bottom bars to the wrong sides, so it has 0 lines of symmetry."},
			{"How many lines of symmetry does the block capital letter F have?", 0, "Because the two arms of F stick out on only one side and sit near one end, no fold matches the entire outline (0 lines)."},
			{"How many lines of symmetry does the block capital letter L have?", 0, "Because the foot of L sticks out from only one end of its stem, no fold matches the entire outline (0 lines)."},
			{"How many lines of symmetry does the block capital letter P have?", 0, "Because the loop of P sits only at one end and one side of its stem, no fold matches the entire outline (0 lines)."},
			{"How many lines of symmetry does the block capital letter R have?", 0, "Because the top loop and slanted leg are not mirror images across any line, R has 0 lines of symmetry."},
			{"How many lines of symmetry does the block capital letter J have?", 0, "Because the hook of J curves toward only one side, no fold matches the entire outline (0 lines)."},
			{"How many lines of symmetry does the block capital letter G have?", 0, "Because the inner bar sits on only one side of the opening, no fold matches the entire outline of G (0 lines)."},
		}
		spec = asym[rand.Intn(len(asym))]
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
