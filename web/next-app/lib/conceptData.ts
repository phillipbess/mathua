import conceptsData from '../data/concepts.json'

// Typed view over data/concepts.json. The raw JSON import infers a large
// literal type that is awkward to iterate, which previously forced `as any[]`
// casts at every call site. One named contract here keeps callers typed.
export interface ConceptRecord {
  id: string
  label: string
  domain: string
  subdomain?: string
  grading_type?: string
  prerequisites?: string[]
  mastery_threshold?: { streak: number; avg_time_seconds: number }
  /** Set when the lesson's licence requires a fixed attribution on every page view. */
  lesson_credit?: string
}

export const concepts = conceptsData as ConceptRecord[]

// Canonical Grade 4 display titles matching internal/concepts/grade4_overlay.go
// so Home continuity, LearnStepper headers and Parent reports always agree
// under MATHUA_GRADE4=1 while leaving flag-off concepts.json untouched.
const GRADE4_TITLE_OVERRIDES: Record<string, string> = {
  'arith.add.four_digit': 'Adding multi-digit numbers',
  'arith.add.missing_addend': 'Finding missing addends',
  'arith.compare.whole': 'Comparing and ordering whole numbers',
  'arith.dec.add': 'Tenths and hundredths fraction sums',
  'arith.dec.compare': 'Comparing decimals in hundredths',
  'arith.dec.intro': 'Tenths and hundredths decimals',
  'arith.div.basic': 'Basic division facts',
  'arith.div.concept': 'Division as sharing and grouping',
  'arith.div.interpret_remainder': 'Interpreting remainders in context',
  'arith.div.long': 'Dividing 3- and 4-digit numbers by 1 digit',
  'arith.div.partial_quotients': 'Division with partial quotients',
  'arith.estimate.sum': 'Estimating sums and differences',
  'arith.factor.composite': 'Composite numbers',
  'arith.factor.divisibility': 'Divisibility tests (2, 3, 5, 9, 10)',
  'arith.factor.find': 'Finding factor pairs',
  'arith.factor.multiple': 'Multiples vs. factors',
  'arith.factor.prime': 'Prime numbers',
  'arith.money.change': 'Counting up to make change',
  'arith.mult.2_5_10': 'Multiplying by 2, 5 and 10',
  'arith.mult.area_model': 'Area model of multiplication',
  'arith.mult.concept': 'Equal groups and multiplication',
  'arith.mult.double': 'Two-digit multiplication',
  'arith.mult.triple': 'Multiplying 3- and 4-digit numbers by 1 digit',
  'arith.mult.two_by_two': 'Two-digit by two-digit multiplication',
  'arith.ops.compensation': 'Addition by compensation',
  'arith.ops.fact_families': 'Multiplication and division fact families',
  'arith.ops.making_ten': 'Making ten to add mentally',
  'arith.ops.near_doubles': 'Near-double addition',
  'arith.order_ops.basic': 'Order of operations with multiplication',
  'arith.place.hundreds': 'Place value to hundreds',
  'arith.place.tens': 'Tens and ones place value',
  'arith.place.thousands': 'Place value to thousands',
  'arith.round.hundreds': 'Rounding to the nearest hundred',
  'arith.round.thousands': 'Rounding multi-digit numbers',
  'arith.sub.borrow': 'Subtraction with regrouping',
  'arith.sub.double': 'Two-digit subtraction without regrouping',
  'arith.sub.zeros': 'Subtracting across zeros',
  'arith.time.elapsed': 'Elapsed time across the hour',
  'arith.word.comparison': 'Multiplicative comparisons',
  'arith.word.multi_step': 'Multi-step word problems',
  'frac.add.same': 'Adding fractions with like denominators',
  'frac.basics.concept': 'Fractions as equal parts',
  'frac.basics.equivalent': 'Equivalent fractions',
  'frac.mixed.add': 'Adding mixed numbers with like denominators',
  'frac.mixed.convert': 'Mixed numbers and improper fractions',
  'frac.mixed.sub': 'Subtracting mixed numbers with like denominators',
  'frac.mult.whole': 'Multiplying a fraction by a whole number',
  'frac.ops.benchmark': 'Benchmarking fractions against 1/2',
  'frac.ops.compare': 'Comparing fractions',
  'frac.sub.same': 'Subtracting fractions with like denominators',
  'geo.basic.angle_measure': 'Measuring and joining angles',
  'geo.basic.angles': 'Acute, right, obtuse and straight angles',
  'geo.basic.points_lines': 'Points, lines, rays and segments',
  'geo.quad.area': 'Area of rectangles and squares',
  'geo.quad.perimeter': 'Perimeter of polygons and rectangles',
  'geo.quad.types': 'Classifying quadrilaterals',
  'geo.transform.symmetry': 'Lines of symmetry',
  'geo.triangle.types': 'Classifying triangles',
  'prealg.func.rule': 'Number and shape patterns',
  'prealg.measure.convert': 'Convert measurement units (metric, customary and time)',
  'stat.data.line_plot': 'Fractional line plots (halves, fourths and eighths)',
}

const conceptById = new Map<string, ConceptRecord>(concepts.map(c => [c.id, c]))

export function conceptDisplayLabel(id: string, fallback?: string): string {
  if (process.env.MATHUA_GRADE4 === '1' && GRADE4_TITLE_OVERRIDES[id]) {
    return GRADE4_TITLE_OVERRIDES[id]
  }
  return conceptById.get(id)?.label ?? fallback ?? id
}
