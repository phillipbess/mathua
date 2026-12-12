package geometry

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// circleInversionInstance holds a validated circle-inversion problem instance.
// Radius and distance are positive integers with radius*radius divisible by
// distance so prompt, answer, fallback explanation and facts share one source
// of truth.
type circleInversionInstance struct {
	radius   int
	distance int
	r2       int
	image    int
}

func newCircleInversionInstance(radius, distance int) (circleInversionInstance, error) {
	if radius <= 0 {
		return circleInversionInstance{}, fmt.Errorf("circle inversion radius must be positive, got %d", radius)
	}
	if distance <= 0 {
		return circleInversionInstance{}, fmt.Errorf("circle inversion distance must be positive, got %d", distance)
	}
	if radius > math.MaxInt/radius {
		return circleInversionInstance{}, fmt.Errorf("circle inversion radius %d overflows squared radius", radius)
	}
	r2 := radius * radius
	if r2%distance != 0 {
		return circleInversionInstance{}, fmt.Errorf("circle inversion squared radius %d is not divisible by distance %d", r2, distance)
	}
	return circleInversionInstance{
		radius:   radius,
		distance: distance,
		r2:       r2,
		image:    r2 / distance,
	}, nil
}

func (c circleInversionInstance) facts() map[string]string {
	f := make(map[string]string, 5)
	w28I(f, "R", c.radius)
	w28I(f, "radius", c.radius)
	w28I(f, "r2", c.r2)
	w28I(f, "d", c.distance)
	w28I(f, "image", c.image)
	return f
}

func (c circleInversionInstance) problem(o int) generator.Problem {
	f := c.facts()
	switch o {
	case 1:
		return w28P(
			o,
			fmt.Sprintf("Inversion in a circle of radius %d sends a point at distance %d to the reciprocal distance scaled by R squared. What is the image distance?", c.radius, c.distance),
			strconv.Itoa(c.image),
			"The image distance is R squared over d.",
			f,
		)
	case 2:
		return w28P(
			o,
			fmt.Sprintf("An inverted point has squared radius %d. What is that value?", c.r2),
			strconv.Itoa(c.r2),
			"The value is given.",
			f,
		)
	default:
		return w28P(
			o,
			fmt.Sprintf("An inversion circle has radius %d. What is the radius?", c.radius),
			strconv.Itoa(c.radius),
			"The radius is given.",
			f,
		)
	}
}
