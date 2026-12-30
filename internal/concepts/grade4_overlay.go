package concepts

import "os"

// Grade4Topic names one reviewed Grade 4 curriculum concept and its canonical title.
type Grade4Topic struct {
	ID    string
	Title string
}

// grade4LanternConceptID is the flagship Grade 4 multiplication concept.
const grade4LanternConceptID = "arith.mult.double"

// grade4ReviewedTopics lists every non-Lantern reviewed Grade 4 concept in
// pedagogical order. Together with arith.mult.double, this is the single source
// of truth for the approved 74-concept Grade 4 scope.
var grade4ReviewedTopics = []Grade4Topic{
	// Batch 1: Lantern Observatory foundation and four-digit addition
	{"arith.add.single", "Single-digit addition"},
	{"arith.sub.single", "Single-digit subtraction"},
	{"arith.add.double", "Two-digit addition"},
	{"arith.add.carry", "Addition with carrying"},
	{"arith.add.triple", "Three-digit addition"},
	{"arith.add.four_digit", "Adding multi-digit numbers"},
	{"arith.mult.concept", "Equal groups and multiplication"},
	{"arith.mult.2_5_10", "Multiplying by 2, 5 and 10"},
	{"arith.mult.tables", "Times tables 1 to 12"},
	{"arith.mult.triple", "Multiplying 3- and 4-digit numbers by 1 digit"},
	// Batch 2: Counting House Complete
	{"arith.place.hundreds", "Place value to hundreds"},
	{"arith.place.thousands", "Place value to thousands"},
	{"arith.place.millions", "Place value to millions"},
	{"arith.round.hundreds", "Rounding to the nearest hundred"},
	{"arith.round.thousands", "Rounding multi-digit numbers"},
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
	{"arith.div.long", "Dividing 3- and 4-digit numbers by 1 digit"},
	// Batch 3: Fraction Pier
	{"frac.basics.concept", "Fractions as equal parts"},
	{"frac.basics.parts", "Numerator and denominator"},
	{"frac.basics.number_line", "Fractions on the number line"},
	{"frac.basics.equivalent", "Equivalent fractions"},
	{"frac.ops.compare", "Comparing fractions"},
	{"frac.ops.benchmark", "Benchmarking fractions against 1/2"},
	{"frac.add.same", "Adding fractions with like denominators"},
	{"frac.sub.same", "Subtracting fractions with like denominators"},
	{"frac.mixed.convert", "Mixed numbers and improper fractions"},
	{"frac.mixed.add", "Adding mixed numbers with like denominators"},
	{"frac.mixed.sub", "Subtracting mixed numbers with like denominators"},
	{"frac.mult.whole", "Multiplying a fraction by a whole number"},
	{"arith.dec.intro", "Tenths and hundredths decimals"},
	{"arith.dec.compare", "Comparing decimals in hundredths"},
	// Batch 4: Geometry Dock (Star Compass and Surveyor's Trail)
	{"geo.basic.points_lines", "Points, lines, rays and segments"},
	{"geo.basic.angles", "Acute, right, obtuse and straight angles"},
	{"geo.basic.angle_measure", "Measuring and joining angles"},
	{"geo.triangle.types", "Classifying triangles"},
	{"geo.quad.types", "Classifying quadrilaterals"},
	{"geo.quad.perimeter", "Perimeter of polygons and rectangles"},
	{"geo.quad.area", "Area of rectangles and squares"},
	{"geo.transform.symmetry", "Lines of symmetry"},
	// Batch 5: Clockwork Gardens (Factors, Multiples & Multi-Digit Multiplication)
	{"arith.factor.even_odd", "Even and odd numbers"},
	{"arith.factor.find", "Finding factor pairs"},
	{"arith.factor.multiple", "Multiples vs. factors"},
	{"arith.factor.prime", "Prime numbers"},
	{"arith.factor.composite", "Composite numbers"},
	{"arith.factor.divisibility", "Divisibility tests (2, 3, 5, 6, 9, 10)"},
	{"arith.mult.area_model", "Area model of multiplication"},
	{"arith.mult.two_by_two", "Two-digit by two-digit multiplication"},
	{"arith.ops.doubling_halving", "Doubling and halving"},
	{"arith.ops.fact_families", "Multiplication and division fact families"},
	// Batch 6: Counting House & Surveyor's Trail Finale (Place Value, Mental Math, Time & Money)
	{"arith.place.tens", "Tens and ones place value"},
	{"arith.place.expanded", "Expanded form of whole numbers"},
	{"arith.compare.whole", "Comparing and ordering whole numbers"},
	{"arith.estimate.sum", "Estimating sums and differences"},
	{"arith.add.missing_addend", "Finding missing addends"},
	{"arith.ops.making_ten", "Making ten to add mentally"},
	{"arith.sub.double", "Two-digit subtraction without regrouping"},
	{"arith.order_ops.basic", "Order of operations with multiplication"},
	{"arith.time.elapsed", "Elapsed time across the hour"},
	{"arith.money.change", "Counting up to make change"},
	// Stage 3 Atlas Slice 1: Operations & Algebraic Thinking (4.OA.1-3, 4.OA.5)
	{"arith.word.comparison", "Multiplicative comparisons"},
	{"arith.word.multi_step", "Multi-step word problems"},
	{"prealg.func.rule", "Number and shape patterns"},
	// Stage 3 Atlas Slice 2: Tenths+Hundredths, Measurement Conversions & Fractional Line Plots (4.NF.5, 4.MD.1-2, 4.MD.4)
	{"arith.dec.add", "Tenths and hundredths fraction sums"},
	{"prealg.measure.convert", "Convert measurement units (metric, customary and time)"},
	{"stat.data.line_plot", "Fractional line plots (halves, fourths and eighths)"},
}

var grade4ApprovedTitles = func() map[string]string {
	m := make(map[string]string, len(grade4ReviewedTopics)+1)
	m[grade4LanternConceptID] = "Two-digit multiplication"
	for _, topic := range grade4ReviewedTopics {
		m[topic.ID] = topic.Title
	}
	return m
}()

// grade4FoundationPrereqs lists Grade 1-3 foundation prerequisites included in
// the 74-concept Grade 4 scope for repair when needed, but intentionally
// excluded from delayed placement confirmation for advanced learners unless a
// later miss points back to them.
var grade4FoundationPrereqs = map[string]bool{
	"arith.add.single":         true,
	"arith.sub.single":         true,
	"arith.add.double":         true,
	"arith.add.carry":          true,
	"arith.add.triple":         true,
	"arith.sub.double":         true,
	"arith.sub.borrow":         true,
	"arith.place.tens":         true,
	"arith.place.hundreds":     true,
	"arith.round.hundreds":     true,
	"arith.ops.making_ten":     true,
	"arith.ops.near_doubles":   true,
	"arith.ops.compensation":   true,
	"arith.add.missing_addend": true,
	"arith.mult.concept":       true,
	"arith.mult.2_5_10":        true,
	"arith.mult.tables":        true,
	"arith.div.concept":        true,
	"arith.div.basic":          true,
	"arith.ops.fact_families":  true,
	"arith.factor.even_odd":    true,
	"frac.basics.concept":      true,
	"frac.basics.parts":        true,
	"frac.basics.number_line":  true,
	"arith.time.elapsed":       true,
	"arith.money.change":       true,
}

// grade4EnrichmentTopics lists approved course topics that extend beyond core
// CCSS Grade 4 standards (Grade 5 order of operations and enrichment
// divisibility tests by 3, 6 and 9). They stay available in the 74-concept
// course without blocking core Grade 4 completion or delayed placement checks.
var grade4EnrichmentTopics = map[string]bool{
	"arith.order_ops.basic":     true,
	"arith.factor.divisibility": true,
}

// IsGrade4Enrichment reports whether conceptID is an optional enrichment topic
// in the 74-concept Grade 4 catalog rather than a required core standard.
func IsGrade4Enrichment(conceptID string) bool {
	return IsGrade4Approved(conceptID) && grade4EnrichmentTopics[conceptID]
}

// IsGrade4Core reports whether conceptID is a core fourth-grade standard
// (within the 74 approved Grade 4 concepts and neither an earlier Grade 1-3
// foundation prerequisite nor an optional enrichment topic).
func IsGrade4Core(conceptID string) bool {
	return IsGrade4Approved(conceptID) && !grade4FoundationPrereqs[conceptID] && !grade4EnrichmentTopics[conceptID]
}

type grade4PrereqOverride struct {
	prerequisites    []string
	keyPrerequisites []string
	encompasses      []string
}

// Teacher-approved Grade 4 prerequisite repairs so every approved Grade 4 topic
// is reachable through age-appropriate fourth-grade mathematics without
// middle-school or high-school dependencies (MATHUA_GRADE4=1 only).
var grade4PrereqOverrides = map[string]grade4PrereqOverride{
	// Reading a digit and making equal groups do not require column
	// addition. Counting on can support entry without being demonstrated
	// by a correct place value or product.
	"arith.place.tens": {
		prerequisites:    []string{"arith.add.single"},
		keyPrerequisites: []string{"arith.add.single"},
		encompasses:      []string{},
	},
	"arith.place.hundreds": {
		prerequisites:    []string{"arith.place.tens"},
		keyPrerequisites: []string{"arith.place.tens"},
		encompasses:      []string{"arith.place.tens"},
	},
	"arith.mult.concept": {
		prerequisites:    []string{"arith.add.single"},
		keyPrerequisites: []string{"arith.add.single"},
		encompasses:      []string{},
	},
	"arith.mult.2_5_10": {
		prerequisites:    []string{"arith.mult.concept"},
		keyPrerequisites: []string{"arith.mult.concept"},
		encompasses:      []string{"arith.mult.concept"},
	},
	"arith.div.concept": {
		prerequisites:    []string{"arith.mult.concept"},
		keyPrerequisites: []string{"arith.mult.concept"},
		encompasses:      []string{"arith.mult.concept"},
	},
	"arith.div.partial_quotients": {
		prerequisites:    []string{"arith.div.remainder", "arith.sub.borrow", "arith.mult.double"},
		keyPrerequisites: []string{"arith.div.remainder", "arith.sub.borrow", "arith.mult.double"},
		encompasses:      []string{"arith.div.remainder", "arith.sub.borrow"},
	},
	"frac.mult.whole": {
		prerequisites:    []string{"frac.add.same", "frac.basics.equivalent", "arith.mult.tables"},
		keyPrerequisites: []string{"frac.add.same", "arith.mult.tables"},
		encompasses:      []string{"frac.add.same", "frac.basics.parts"},
	},
	"geo.transform.symmetry": {
		prerequisites:    []string{"geo.triangle.types", "geo.quad.types"},
		keyPrerequisites: []string{"geo.triangle.types", "geo.quad.types"},
		encompasses:      []string{"geo.triangle.types", "geo.quad.types"},
	},
	"arith.ops.compensation": {
		prerequisites:    []string{"arith.add.double", "arith.sub.single", "arith.ops.making_ten"},
		keyPrerequisites: []string{"arith.add.double", "arith.sub.single", "arith.ops.making_ten"},
	},
	"arith.mult.triple": {
		prerequisites:    []string{"arith.mult.double", "arith.place.thousands", "arith.add.four_digit"},
		keyPrerequisites: []string{"arith.mult.double", "arith.place.thousands"},
		encompasses:      []string{"arith.mult.double", "arith.mult.tables"},
	},
	"arith.mult.area_model": {
		prerequisites:    []string{"arith.mult.double"},
		keyPrerequisites: []string{"arith.mult.double"},
		encompasses:      []string{"arith.mult.double"},
	},
	"arith.div.long": {
		prerequisites:    []string{"arith.div.partial_quotients", "arith.mult.triple", "arith.sub.zeros"},
		keyPrerequisites: []string{"arith.div.partial_quotients", "arith.mult.triple"},
		encompasses:      []string{"arith.div.partial_quotients", "arith.div.basic"},
	},
	"frac.mixed.add": {
		prerequisites:    []string{"frac.add.same", "frac.mixed.convert"},
		keyPrerequisites: []string{"frac.add.same", "frac.mixed.convert"},
		encompasses:      []string{"frac.add.same"},
	},
	"frac.mixed.sub": {
		prerequisites:    []string{"frac.sub.same", "frac.mixed.add"},
		keyPrerequisites: []string{"frac.sub.same", "frac.mixed.add"},
		encompasses:      []string{"frac.sub.same"},
	},
	"arith.word.comparison": {
		prerequisites:    []string{"arith.mult.double", "arith.div.partial_quotients", "arith.sub.borrow"},
		keyPrerequisites: []string{"arith.mult.double", "arith.div.partial_quotients"},
		encompasses:      []string{"arith.mult.tables", "arith.div.basic"},
	},
	"arith.word.multi_step": {
		prerequisites:    []string{"arith.mult.double", "arith.div.interpret_remainder", "arith.sub.zeros", "arith.add.triple"},
		keyPrerequisites: []string{"arith.mult.double", "arith.div.interpret_remainder", "arith.sub.zeros"},
		encompasses:      []string{"arith.div.interpret_remainder", "arith.sub.borrow"},
	},
	"prealg.func.rule": {
		prerequisites:    []string{"arith.sub.borrow", "arith.mult.tables", "arith.mult.double", "arith.factor.even_odd"},
		keyPrerequisites: []string{"arith.mult.tables", "arith.factor.even_odd"},
		encompasses:      []string{"arith.add.double", "arith.factor.even_odd"},
	},
	// The opening lesson reads tenths and hundredths as fractions. The
	// division-facts sequence remains a prerequisite for remainders.
	"arith.dec.intro": {
		prerequisites:    []string{"arith.place.hundreds", "frac.basics.parts"},
		keyPrerequisites: []string{"arith.place.hundreds", "frac.basics.parts"},
		encompasses:      []string{"arith.place.hundreds", "frac.basics.parts"},
	},
	"arith.dec.add": {
		prerequisites:    []string{"arith.dec.intro", "frac.basics.equivalent", "frac.add.same"},
		keyPrerequisites: []string{"arith.dec.intro", "frac.basics.equivalent", "frac.add.same"},
		encompasses:      []string{"arith.dec.intro", "frac.add.same"},
	},
	"prealg.measure.convert": {
		prerequisites:    []string{"arith.mult.double", "arith.place.thousands", "arith.time.elapsed", "arith.sub.zeros", "arith.add.four_digit"},
		keyPrerequisites: []string{"arith.mult.double", "arith.place.thousands", "arith.time.elapsed"},
		encompasses:      []string{"arith.mult.double", "arith.time.elapsed"},
	},
	"stat.data.line_plot": {
		prerequisites:    []string{"frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub"},
		keyPrerequisites: []string{"frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub"},
		encompasses:      []string{"frac.basics.number_line", "frac.mixed.add"},
	},
}

// Grade4ReviewedTopics returns a fresh copy of the 73 reviewed non-Lantern Grade 4 topics.
func Grade4ReviewedTopics() []Grade4Topic {
	out := make([]Grade4Topic, len(grade4ReviewedTopics))
	copy(out, grade4ReviewedTopics)
	return out
}

// IsGrade4Approved reports whether id belongs to the approved 74-concept Grade 4 scope.
func IsGrade4Approved(id string) bool {
	_, ok := grade4ApprovedTitles[id]
	return ok
}

// HasGrade4Catalog reports whether d contains the full Mathua Grade 4 catalog
// rather than a small unit-test fixture DAG.
func HasGrade4Catalog(d *DAG) bool {
	return d != nil && d.Concept(grade4LanternConceptID) != nil && d.Concept("arith.sub.single") != nil
}

// Grade4ExcludedIDs returns every concept ID in d that lies outside the approved
// Grade 4 scope. It returns nil on small test fixture DAGs that do not hold the
// full catalog.
func Grade4ExcludedIDs(d *DAG) []string {
	if !HasGrade4Catalog(d) {
		return nil
	}
	order := d.Order()
	out := make([]string, 0, len(order))
	for _, c := range order {
		if !IsGrade4Approved(c.ID) {
			out = append(out, c.ID)
		}
	}
	return out
}

func grade4OverlayEnabled() bool {
	return os.Getenv("MATHUA_GRADE4") == "1"
}

// grade4InterferenceGroups pairs Grade 4 topics that learners easily confuse
// when introduced back-to-back (applied in MATHUA_GRADE4=1 only). Scheduler
// Recommend uses these as a soft tie preference between comparable new lessons
// while preserving due reviews, direct repair, resume and deliberate contrast.
var grade4InterferenceGroups = map[string]string{
	"geo.quad.area":          "g4.area_perimeter",
	"geo.quad.perimeter":     "g4.area_perimeter",
	"arith.factor.find":      "g4.factor_multiple",
	"arith.factor.multiple":  "g4.factor_multiple",
	"arith.factor.prime":     "g4.prime_composite",
	"arith.factor.composite": "g4.prime_composite",
	"arith.round.hundreds":   "g4.round_places",
	"arith.round.thousands":  "g4.round_places",
	"frac.mixed.add":         "g4.mixed_ops",
	"frac.mixed.sub":         "g4.mixed_ops",
	"frac.add.same":          "frac.ops",
	"frac.sub.same":          "frac.ops",
	"arith.dec.intro":        "g4.dec_place",
	"arith.dec.compare":      "g4.dec_place",
	"arith.add.carry":        "g4.add_sub_regroup",
	"arith.sub.borrow":       "g4.add_sub_regroup",
}

func applyGrade4Overlay(raw []Concept) {
	idx := make(map[string]*Concept, len(raw))
	for i := range raw {
		idx[raw[i].ID] = &raw[i]
	}
	// Only apply when the full catalog is present; small fixture dirs stay untouched.
	if idx[grade4LanternConceptID] == nil || idx["arith.sub.single"] == nil {
		return
	}
	for id, title := range grade4ApprovedTitles {
		if c := idx[id]; c != nil {
			c.Label = title
		}
	}
	for id, group := range grade4InterferenceGroups {
		if c := idx[id]; c != nil {
			c.InterferenceGroup = group
		}
	}
	for id, ov := range grade4PrereqOverrides {
		c := idx[id]
		if c == nil {
			continue
		}
		allPresent := true
		for _, dep := range ov.prerequisites {
			if idx[dep] == nil {
				allPresent = false
				break
			}
		}
		if !allPresent {
			continue
		}
		c.Prerequisites = append([]string(nil), ov.prerequisites...)
		c.KeyPrerequisites = append([]string(nil), ov.keyPrerequisites...)
		if ov.encompasses != nil {
			c.Encompasses = append([]string(nil), ov.encompasses...)
		}
	}
}
