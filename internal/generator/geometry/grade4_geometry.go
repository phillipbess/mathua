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

// grade4PointsLinesProblem serves Grade 4 (4.G.1) items covering points, line
// segments, rays, lines, parallel lines and perpendicular lines without
// high-school plane or skew-line jargon.
func grade4PointsLinesProblem() generator.Problem {
	items := []g4ChoiceItem{
		{
			stem:        "Which figure has two endpoints and a fixed length you can measure?",
			correct:     "Line segment",
			distractors: [3]string{"Line", "Ray", "Point"},
			explanation: "A line segment starts at one endpoint and stops at a second endpoint, so it has a fixed length. A line continues forever both ways and a ray continues forever in one direction.",
		},
		{
			stem:        "Which figure starts at one endpoint and continues forever in one direction?",
			correct:     "Ray",
			distractors: [3]string{"Line segment", "Line", "Point"},
			explanation: "A ray has one starting endpoint and an arrow showing it continues forever in one direction, like a beam from a lighthouse.",
		},
		{
			stem:        "Which figure extends straight forever in both directions with no endpoints?",
			correct:     "Line",
			distractors: [3]string{"Line segment", "Ray", "Point"},
			explanation: "A line has arrows on both ends and zero endpoints because it goes on forever in both directions.",
		},
		{
			stem:        "Which geometric idea names an exact location with no length or width?",
			correct:     "Point",
			distractors: [3]string{"Line segment", "Ray", "Parallel line"},
			explanation: "A point marks an exact position on a map or diagram. Even though we draw a dot to see it, a point has no size.",
		},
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
			stem:        "Which statement about a ray and a line segment is true?",
			correct:     "A ray has 1 endpoint while a line segment has 2 endpoints",
			distractors: [3]string{"A ray has 2 endpoints while a line segment has 1 endpoint", "Both a ray and a line segment go on forever in both directions", "Neither a ray nor a line segment has any endpoints"},
			explanation: "Count the endpoints: a line has 0, a ray has 1 and a line segment has 2.",
		},
		{
			stem:        "Two short segments do not touch right now, but their lines tilt slightly toward each other. Are the lines parallel?",
			correct:     "No, because extending the lines makes them cross",
			distractors: [3]string{"Yes, because the drawn segments do not touch", "Yes, they are perpendicular", "Yes, any two separate segments are parallel"},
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
		{
			stem:        "How many endpoints does line AB have?",
			correct:     "0 endpoints",
			distractors: [3]string{"1 endpoint", "2 endpoints", "4 endpoints"},
			explanation: "Points A and B lie on the line to name it, but the line extends past both points forever, so it has 0 endpoints.",
		},
	}
	return makeG4Choice(items[rand.Intn(len(items))])
}

// grade4AngleTypesProblem serves Grade 4 (4.MD.5 / 4.G.1) angle classification
// questions including exact 90 and 180 boundaries and ray-length misconceptions.
func grade4AngleTypesProblem() generator.Problem {
	items := []g4ChoiceItem{
		{
			stem:        "An angle measures 90 degrees (an exact square corner). What type of angle is it?",
			correct:     "Right angle",
			distractors: [3]string{"Acute angle", "Obtuse angle", "Straight angle"},
			explanation: "An angle measuring exactly 90 degrees is a right angle (one quarter of a full 360-degree turn).",
		},
		{
			stem:        "An angle measures 180 degrees, so its two rays form a flat line. What type of angle is it?",
			correct:     "Straight angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Acute angle"},
			explanation: "An angle measuring exactly 180 degrees is a straight angle (half of a full turn), not an obtuse angle.",
		},
		{
			stem:        "An angle measures 89 degrees — just 1 degree less than a square corner. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "Any angle between 0 and 90 degrees is acute. Even 89 degrees is strictly smaller than 90 degrees, so it is acute.",
		},
		{
			stem:        "An angle measures 91 degrees — just 1 degree wider than a square corner. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Right angle", "Acute angle", "Straight angle"},
			explanation: "An angle strictly between 90 and 180 degrees is obtuse. Because 91 degrees is greater than 90 and less than 180, it is obtuse.",
		},
		{
			stem:        "An angle measures 179 degrees. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Straight angle", "Right angle", "Acute angle"},
			explanation: "A straight angle must be exactly 180 degrees. Because 179 degrees is between 90 and 180 degrees, it is an obtuse angle.",
		},
		{
			stem:        "An angle measures 35 degrees. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "35 degrees is less than a 90-degree square corner, so it is an acute angle.",
		},
		{
			stem:        "An angle measures 135 degrees. What type of angle is it?",
			correct:     "Obtuse angle",
			distractors: [3]string{"Acute angle", "Right angle", "Straight angle"},
			explanation: "135 degrees is wider than a 90-degree square corner and less than a 180-degree straight angle, so it is obtuse.",
		},
		{
			stem:        "An angle measures 60 degrees. What type of angle is it?",
			correct:     "Acute angle",
			distractors: [3]string{"Right angle", "Obtuse angle", "Straight angle"},
			explanation: "Because 60 degrees is strictly less than 90 degrees, it is an acute angle.",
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
		{
			stem:        "Angle A and Angle B both open to 30 degrees, but the rays of Angle B are drawn three times as long. Which angle is larger?",
			correct:     "Neither — both angles have the exact same measure of 30 degrees",
			distractors: [3]string{"Angle B is three times as large (90 degrees)", "Angle B is larger because its rays are longer", "Angle A is larger because its rays are closer together"},
			explanation: "An angle measures the amount of turn between two rays, not how long the rays are drawn. Both angles measure 30 degrees.",
		},
	}
	return makeG4Choice(items[rand.Intn(len(items))])
}

// grade4AngleMeasureProblem serves Grade 4 (4.MD.5-7) numeric angle problems:
// non-zero protractor reading (both ray orders) and additive angle joining/splitting.
func grade4AngleMeasureProblem(diff float64) generator.Problem {
	switch rand.Intn(5) {
	case 0:
		// Non-zero protractor start with randomized ray order (larger-first or smaller-first).
		starts := []int{15, 20, 25, 30, 35, 40, 45, 50, 60}
		deltas := []int{25, 30, 35, 40, 45, 50, 55, 65, 75, 85, 95}
		if diff > 0.6 {
			deltas = []int{35, 45, 55, 65, 75, 85, 95, 105, 110}
		}
		a := starts[rand.Intn(len(starts))]
		delta := deltas[rand.Intn(len(deltas))]
		for a+delta > 175 || delta == a || (a == 20 && delta == 55) {
			a = starts[rand.Intn(len(starts))]
			delta = deltas[rand.Intn(len(deltas))]
		}
		b := a + delta
		first, second := a, b
		if rand.Intn(2) == 0 {
			first, second = b, a
		}
		return generator.Problem{
			Question:    fmt.Sprintf("On a protractor, one ray of an angle points to %d degrees and the other ray points to %d degrees on the same scale. What is the measure of the angle, in degrees?", first, second),
			Answer:      strconv.Itoa(delta),
			Explanation: fmt.Sprintf("Subtract the smaller scale mark from the larger mark on the same scale: %d - %d = %d degrees.", b, a, delta),
			Facts: map[string]string{
				"start": strconv.Itoa(a),
				"end":   strconv.Itoa(b),
				"angle": strconv.Itoa(delta),
			},
		}
	case 1:
		// Additive angle sum (4.MD.7): combine two non-overlapping adjacent angles (excluding worked 35 + 55).
		a := (rand.Intn(12) + 4) * 5 // 20..75
		b := (rand.Intn(12) + 5) * 5 // 25..80
		for (a == 35 && b == 55) || (a == 55 && b == 35) {
			a = (rand.Intn(12) + 4) * 5
			b = (rand.Intn(12) + 5) * 5
		}
		total := a + b
		return generator.Problem{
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
		return generator.Problem{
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
		if a == 90 {
			a = 65
		}
		missing := 180 - a
		return generator.Problem{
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
		// Split a general composite angle (4.MD.7).
		total := (rand.Intn(13) + 20) * 5 // 100..160
		part := (rand.Intn(10) + 5) * 5   // 25..70
		if part*2 == total {
			part += 5
		}
		missing := total - part
		return generator.Problem{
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
			distractors: [3]string{"Yes, if the third angle is acute", "Yes, any isosceles triangle has two right angles", "Yes, if all three sides are equal"},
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
// anchored on parallel pairs, right angles, equal sides and rotated shapes.
func grade4QuadTypesProblem() generator.Problem {
	items := []g4ChoiceItem{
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
		{
			stem:        "Which statement about squares and rectangles is always true?",
			correct:     "Every square is also a rectangle",
			distractors: [3]string{"Every rectangle is also a square", "No square can be a rectangle", "A rectangle never has parallel sides"},
			explanation: "A rectangle only needs four right angles (and opposite sides parallel and equal). Every square meets that rule, so every square is a special rectangle.",
		},
		{
			stem:        "Which statement about squares and rhombuses is always true?",
			correct:     "Every square is also a rhombus",
			distractors: [3]string{"Every rhombus is also a square", "A rhombus must have four right angles", "A square has only two equal sides"},
			explanation: "A rhombus needs four equal sides. Every square has four equal sides, so every square is also a rhombus — though a rhombus without right angles is not a square.",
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
	}
	return makeG4Choice(items[rand.Intn(len(items))])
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
// problems (including missing width from area), without Grade 6 parallelograms.
func grade4QuadAreaProblem(diff float64) generator.Problem {
	switch rand.Intn(3) {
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
		return generator.Problem{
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
		return generator.Problem{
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
		return generator.Problem{
			Question:    fmt.Sprintf("A rectangular rug has an area of %d square feet and a length of %d feet. What is its width, in feet?", area, l),
			Answer:      strconv.Itoa(w),
			Explanation: fmt.Sprintf("Since length x width = area, divide the area by the length: %d / %d = %d feet.", area, l, w),
			Facts: map[string]string{
				"shape": "rectangle", "base": strconv.Itoa(l), "height": strconv.Itoa(w), "area": strconv.Itoa(area),
			},
		}
	}
}

// grade4SymmetryProblem serves Grade 4 (4.G.3) reflection line-symmetry items:
// both candidate-fold reasoning choices (defeating count memorization) and
// unambiguous line counts (including 0-line non-rectangle/non-rhombus shapes).
func grade4SymmetryProblem() generator.Problem {
	if rand.Intn(2) == 0 {
		foldChoices := []g4ChoiceItem{
			{
				stem:        "A rectangle is 10 cm long and 4 cm wide. Which fold line makes the entire outline land directly on top of itself?",
				correct:     "A line joining the midpoints of the two 10 cm sides",
				distractors: [3]string{"A diagonal from one corner to the opposite corner", "A line from one corner to the midpoint of a 10 cm side", "A line parallel to the 10 cm sides located 1 cm from the top"},
				explanation: "A non-square rectangle folds onto its entire outline only across its vertical and horizontal midlines. A diagonal leaves the corners overhanging.",
			},
			{
				stem:        "A rhombus has four 6 cm sides and angles of 60 and 120 degrees. Which fold line is a line of symmetry?",
				correct:     "A diagonal connecting two opposite corners",
				distractors: [3]string{"A line joining the midpoints of two opposite sides", "A fold through just one 60-degree corner and a side midpoint", "No fold line makes the entire outline coincide"},
				explanation: "Because all four sides of a rhombus are equal, folding along either diagonal places the equal sides and opposite corners directly on top of each other.",
			},
			{
				stem:        "A triangle has side lengths 7 cm, 7 cm and 4 cm (exactly two equal sides). Which fold line makes the entire outline coincide?",
				correct:     "The fold from the corner between the two 7 cm sides to the midpoint of the 4 cm side",
				distractors: [3]string{"The fold from a corner on the 4 cm side to the midpoint of a 7 cm side", "A fold parallel to the 4 cm side halfway up", "No fold line makes the entire outline coincide"},
				explanation: "Folding from the vertex between the two equal 7 cm sides to the midpoint of the 4 cm base lands each 7 cm edge directly onto the other.",
			},
			{
				stem:        "A parallelogram has side lengths 9 cm, 5 cm, 9 cm and 5 cm with angles 70 and 110 degrees (neither a rectangle nor a rhombus). Which fold line makes the entire outline coincide?",
				correct:     "None — every fold leaves parts of the outline overhanging",
				distractors: [3]string{"A line joining the midpoints of the two 9 cm sides", "A diagonal connecting the two 70-degree corners", "A line joining the midpoints of the two 5 cm sides"},
				explanation: "Because adjacent sides have different lengths and the corners are slanted, neither midlines nor diagonals land the entire outline onto itself.",
			},
			{
				stem:        "Which fold line is a line of symmetry for a symmetric block capital letter T?",
				correct:     "A vertical line straight down the center of the stem",
				distractors: [3]string{"A horizontal line halfway up the stem", "A diagonal from the top-left tip to the bottom of the stem", "Both a vertical midline and a horizontal midline"},
				explanation: "Folding left-to-right down the center stem matches the entire outline of T, while top-to-bottom or diagonal folds do not.",
			},
		}
		return makeG4Choice(foldChoices[rand.Intn(len(foldChoices))])
	}

	shapes := []struct {
		prompt string
		lines  int
		why    string
	}{
		{
			prompt: "How many lines of symmetry does a rectangle that is 10 cm long and 4 cm wide (not a square) have?",
			lines:  2,
			why:    "A non-square rectangle has 2 lines of symmetry: 1 vertical and 1 horizontal through the midpoints. Folding along a diagonal misses the outline.",
		},
		{
			prompt: "How many lines of symmetry does an equilateral triangle (3 equal sides) have?",
			lines:  3,
			why:    "An equilateral triangle has 3 lines of symmetry — one from each corner straight to the midpoint of the opposite side.",
		},
		{
			prompt: "How many lines of symmetry does a triangle with sides 7 cm, 7 cm and 4 cm (exactly two equal sides) have?",
			lines:  1,
			why:    "A triangle with exactly two equal sides has 1 line of symmetry, folding the two equal sides directly onto each other.",
		},
		{
			prompt: "How many lines of symmetry does a scalene triangle with sides 4 cm, 5 cm and 6 cm have?",
			lines:  0,
			why:    "Because all three sides have different lengths, no fold makes the entire outline coincide, so a scalene triangle has 0 lines of symmetry.",
		},
		{
			prompt: "How many lines of symmetry does a slanted parallelogram with sides 9 m and 5 m and angles 70 and 110 degrees (neither a rectangle nor a rhombus) have?",
			lines:  0,
			why:    "A parallelogram that is neither a rectangle nor a rhombus has 0 lines of symmetry — every fold leaves parts of the outline overhanging.",
		},
		{
			prompt: "How many lines of symmetry does a rhombus with four equal sides and angles 60 and 120 degrees (not a square) have?",
			lines:  2,
			why:    "A non-square rhombus has 2 lines of symmetry — both diagonals match all four equal sides and opposite corners.",
		},
		{
			prompt: "How many lines of symmetry does a regular pentagon (5 equal sides and 5 equal angles) have?",
			lines:  5,
			why:    "A regular pentagon has 5 lines of symmetry, one from each of its 5 corners to the midpoint of the opposite side.",
		},
		{
			prompt: "How many lines of symmetry does a regular hexagon (6 equal sides and 6 equal angles) have?",
			lines:  6,
			why:    "A regular hexagon has 6 lines of symmetry: 3 connecting opposite corners and 3 connecting midpoints of opposite sides.",
		},
		{
			prompt: "How many lines of symmetry does a symmetric kite with two adjacent 4 cm sides and two adjacent 7 cm sides (not a rhombus) have?",
			lines:  1,
			why:    "A non-rhombus kite has 1 line of symmetry along the diagonal between the two pairs of equal adjacent sides.",
		},
		{
			prompt: "How many lines of symmetry does the symmetric block capital letter H have?",
			lines:  2,
			why:    "A symmetric capital letter H has 2 lines of symmetry: 1 vertical down the middle and 1 horizontal across the crossbar.",
		},
		{
			prompt: "How many lines of symmetry does the block capital letter N have?",
			lines:  0,
			why:    "Folding the letter N left-to-right or top-to-bottom flips the diagonal the wrong way, so no fold matches the entire outline (0 lines).",
		},
	}
	s := shapes[rand.Intn(len(shapes))]
	return generator.Problem{
		Question:    s.prompt,
		Answer:      strconv.Itoa(s.lines),
		Explanation: s.why,
		Facts: map[string]string{
			"lines":  strconv.Itoa(s.lines),
			"answer": strconv.Itoa(s.lines),
		},
	}
}
