// Expected-answer-form microcopy for typed inputs. The server passes the
// concept's grading_type alongside every question; this table turns it into
// a one-line hint plus the right mobile keyboard. Unknown types fall back
// to a generic line, never blank, never a guess at the format.

import { parseChoices } from './choices'

export interface AnswerFormat {
  hint: string
  inputMode: 'numeric' | 'text'
}

// The server sends the hint and input mode the generator itself declared,
// because the grading type describes the grader and not the answer: "5 R 2",
// "2 sqrt(5)", "4:7", "(0, -2)" and "[[1,2],[3,4]]" are all numeric concepts,
// and a digits-only keypad cannot produce any of them. The type is the
// fallback for payloads that predate the declaration.
export interface QuestionFormatFields {
  grading_type?: string
  answer_hint?: string
  answer_input_mode?: string
}

export function formatForQuestion(q: QuestionFormatFields): AnswerFormat {
  const fallback = formatForGradingType(q.grading_type)
  const hint = q.answer_hint?.trim()
  const mode =
    q.answer_input_mode === 'numeric' || q.answer_input_mode === 'text'
      ? q.answer_input_mode
      : fallback.inputMode
  return { hint: hint || fallback.hint, inputMode: mode }
}

export function formatForGradingType(gradingType?: string): AnswerFormat {
  const family = process.env.MATHUA_GRADE4 === '1'
  switch (gradingType) {
    case 'numeric':
      return {
        hint: family
          ? 'Answer with a number, fraction or mixed number.'
          : 'Answer with a number, fraction or mixed number (e.g. 4 1/10)',
        inputMode: 'numeric',
      }
    case 'expression':
    case 'polynomial':
      return { hint: 'Answer as an expression', inputMode: 'text' }
    case 'symbolic':
      return { hint: 'Answer in simplest form', inputMode: 'text' }
    case 'multiple_choice':
      return { hint: 'Select an option or type its letter', inputMode: 'text' }
    case 'comparison':
      return { hint: 'Answer <, > or =', inputMode: 'text' }
    case 'ordering':
      return { hint: 'Answer in order, separated by commas', inputMode: 'text' }
    case 'tuple':
      return {
        hint: family
          ? 'Separate values with commas in the order requested.'
          : 'Separate values with commas in the order requested, e.g. 2, 3 or (2, 3)',
        inputMode: 'text',
      }
    case 'complex':
      return { hint: 'Answer as a + bi', inputMode: 'text' }
    default:
      return { hint: 'Answer in the form shown', inputMode: 'text' }
  }
}

function unwrapFractionSlot(raw: string): string {
  let s = raw.trim().replace(/\\placeholder(?:\[[^\]]*\])?\{\s*\}/g, '').trim()
  while (s.length >= 2) {
    const open = s[0]
    const close = open === '(' ? ')' : open === '{' ? '}' : ''
    if (!close || s[s.length - 1] !== close) break
    let depth = 0
    let wrapsWhole = true
    for (let i = 0; i < s.length; i++) {
      if (s[i] === open) depth++
      else if (s[i] === close) depth--
      if (depth === 0 && i < s.length - 1) {
        wrapsWhole = false
        break
      }
    }
    if (!wrapsWhole || depth !== 0) break
    s = s.slice(1, -1).trim()
  }
  return s
}

// Read the two slots once, before choosing a prompt-specific message.
// MathLive may leave an empty group, a unary sign or a LaTeX placeholder.
// Never translate an unfinished slot into a number.
function fractionSlots(raw: string): [string, string] | null {
  const value = unwrapFractionSlot(raw).replace(/−/g, '-').replace(/^[+-]\s*/, '')
  const latex = value.match(/^(?:\d+(?:,\d{3})*\s*)?\\(?:d|t)?frac\{([^{}]*)\}\{([^{}]*)\}$/)
  const pair = latex ? latex.slice(1) : value.split('/')
  if (pair.length !== 2) return null
  // A whole part may touch the numerator group, as in 1(3)/(()).
  const left = pair[0]!.trim().replace(/^\d+(?:,\d{3})*(?:\s+(?=\S)|(?=\())/, '')
  return [unwrapFractionSlot(left), unwrapFractionSlot(pair[1]!)]
}

// MathLive serializes an empty fraction slot as (()). Show the learner's
// editable slash on the phone keyboard. Leave complete expressions untouched.
export function editablePhoneDraft(value: string): string {
  const match = value.match(/^([+\-−]?)(?:(\d+)\s*)?\((\d*|\(\))\)\/\((\d*|\(\))\)$/)
  if (!match) return value
  const [, sign, whole, top, bottom] = match
  const numerator = top === '()' ? '' : top
  const denominator = bottom === '()' ? '' : bottom
  if (numerator && denominator) return value
  return sign + (whole ? whole + ' ' : '') + numerator + '/' + denominator
}

// Rebuild only an incomplete numeric fraction from a saved draft. Keep
// the host's plain answer intact and let the editor select the empty slot.
export function editableMathDraft(value: string): string {
  if (process.env.MATHUA_GRADE4 !== '1' && process.env.NEXT_PUBLIC_GRADE4 !== '1') return value
  const match = editablePhoneDraft(value).match(/^([+\-−]?)(?:(\d+) )?(\d*)\/(\d*)$/)
  if (!match) return value
  const [, sign, whole, top, bottom] = match
  if (top && bottom) return value
  const blank = '\\placeholder{}'
  return sign + (whole || '') + '\\frac{' + (top || blank) + '}{' + (bottom || blank) + '}'
}

// Grade 4 concepts whose answers are single whole numbers (aligned with
// IsGrade4WholeNumberConcept in internal/engine/grade4_coherence.go).
const GRADE4_WHOLE_NUMBER_CONCEPTS = new Set([
  'arith.order_ops.basic', 'arith.add.single', 'arith.add.double', 'arith.add.carry',
  'arith.add.triple', 'arith.add.four_digit', 'arith.sub.single', 'arith.sub.double',
  'arith.sub.borrow', 'arith.sub.zeros', 'arith.ops.making_ten', 'arith.ops.near_doubles',
  'arith.ops.compensation', 'arith.ops.doubling_halving', 'arith.ops.fact_families',
  'arith.add.missing_addend', 'arith.estimate.sum', 'arith.time.elapsed',
  'arith.place.tens', 'arith.place.hundreds', 'arith.place.thousands',
  'arith.place.millions', 'arith.round.hundreds', 'arith.round.thousands',
  'arith.mult.concept', 'arith.mult.2_5_10', 'arith.mult.tables', 'arith.mult.double',
  'arith.mult.triple', 'arith.mult.area_model', 'arith.mult.two_by_two',
  'arith.div.concept', 'arith.div.basic', 'arith.div.interpret_remainder',
  'arith.div.partial_quotients',
  'arith.factor.even_odd', 'arith.factor.multiple', 'arith.factor.prime',
  'arith.factor.composite', 'arith.factor.divisibility',
  'arith.word.comparison', 'arith.word.multi_step', 'prealg.func.rule',
  'prealg.measure.convert', 'frac.basics.parts', 'geo.basic.angle_measure',
  'geo.quad.perimeter', 'geo.quad.area', 'geo.transform.symmetry',
])

export const QUOTIENT_REMAINDER_HINT = 'Write the quotient, the letter R and the remainder.'

export function asksForQuotientAndRemainder(conceptId: string, question: string): boolean {
  return conceptId === 'arith.div.long' && /quotient and remainder/i.test(question)
}

// All five family answer screens can restore an older question whose saved
// hint predates question-specific formats. Use the requested form even then.
// Keep restored prompts and pre-submit help on the same form. Never use a
// correct value to decide whether a typed decimal gets another try.
function fractionFormHint(conceptId: string, question: string): string | null {
  switch (conceptId) {
    case 'frac.add.same':
    case 'frac.sub.same':
    case 'frac.mult.whole':
    case 'frac.basics.concept':
      return 'Write a fraction, mixed number or whole number.'
    case 'frac.mixed.convert':
      if (/to an improper fraction/i.test(question)) return 'Write an improper fraction.'
      if (/to a mixed number/i.test(question)) return 'Write a mixed number.'
      break
    case 'arith.dec.intro':
      if (/as a fraction/i.test(question)) return 'Write your answer as a fraction.'
      if (/as a mixed number/i.test(question)) return 'Write a mixed number.'
      break
    case 'arith.dec.add':
    case 'frac.basics.number_line':
    case 'frac.basics.equivalent':
      return 'Write your answer as a fraction.'
    case 'stat.data.line_plot':
      if (!isWholeNumberPrompt(conceptId, question) && /^Line plot \(/i.test(question)) {
        return 'Write the length as a fraction, mixed number or whole number.'
      }
      break
    case 'frac.mixed.add':
      return 'Write an exact whole as a whole number. Otherwise write a mixed number.'
    case 'frac.mixed.sub':
      return 'Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.'
  }
  return null
}

export function familyAnswerHint(conceptId: string, question: string, fallback: string): string {
  if (parseChoices(question)) return 'Tap an option or type its letter.'
  const fraction = fractionFormHint(conceptId, question)
  if (fraction) return fraction
  switch (conceptId) {
    case 'frac.ops.compare':
      return /<,\s*=\s*or\s*>/i.test(question) ? 'Tap <, = or > or type the symbol.' : 'Tap < or > or type the symbol.'
    case 'stat.data.line_plot':
      if (/^Scaled bar graph \(/i.test(question)) return 'Read the scaled bar graph and enter one whole number.'
      if (isWholeNumberPrompt(conceptId, question)) return 'Count the marks and enter one whole number.'
      break
    case 'arith.place.expanded':
      if (/single whole number|standard form using digits/i.test(question)) return 'Enter one whole number.'
      break
  }
  return fallback
}

function isStandaloneComparisonPrompt(conceptId: string, question: string): boolean {
  if (parseChoices(question)) return false
  if (conceptId === 'frac.ops.compare') return true
  if (conceptId === 'arith.dec.compare' || conceptId === 'arith.compare.whole') {
    return /\b(?:enter|type|use|using)\s+.*(?:<|>|=)/i.test(question) || /___|\b__\b/.test(question)
  }
  return false
}

function normalizeStandaloneComparison(cleaned: string): '<' | '=' | '>' | null {
  const s = cleaned.replace(/\\ /g, ' ').replace(/\\,/g, ' ').trim()
  if (s === '<' || s === '\\lt' || s === '&lt;') return '<'
  if (s === '>' || s === '\\gt' || s === '&gt;') return '>'
  if (s === '=') return '='
  return null
}

function isWholeNumberPrompt(conceptId: string, question: string): boolean {
  if (GRADE4_WHOLE_NUMBER_CONCEPTS.has(conceptId)) return true
  const trimmed = question.trim()
  if (conceptId === 'arith.div.long') return /\(enter a number\)/i.test(trimmed) && !asksForQuotientAndRemainder(conceptId, trimmed)
  if (conceptId === 'arith.div.remainder') return /remainder when/i.test(trimmed)
  if (conceptId === 'arith.place.expanded' && /single whole number|standard form using digits/i.test(trimmed)) {
    return true
  }
  if (conceptId === 'stat.data.line_plot' && (/^Scaled bar graph \(/i.test(trimmed) || /how many /i.test(trimmed))) {
    return true
  }
  if (conceptId === 'arith.dec.intro' && /how many (?:hundredths|tenths)/i.test(trimmed)) {
    return true
  }
  return false
}

// Neutral pre-grade format guidance for Grade 4 inputs:
// 1. On fraction-only prompts, prompts a child who typed only one number or left
//    a MathLive fraction placeholder empty to finish the full fraction.
// 2. On whole-number / money / remainder concepts, prompts a child who typed a
//    fraction (such as 84/2 or 65103/1) to write a single number instead of
//    recording a false miss, without hinting whether the fraction is equivalent.
export function incompleteAnswerGuidance(
  conceptId: string,
  question: string,
  rawAnswer: string,
  family: boolean,
): string | null {
  if (!family) return null
  const options = parseChoices(question)
  if (options && rawAnswer.trim()) {
    const typed = rawAnswer.trim().toUpperCase()
    if (options.some(o => o.letter === typed || o.text.toUpperCase() === typed)) return null
    const letters = options.map(o => o.letter)
    return letters.length === 2 ? 'Choose A or B.' : `Choose ${letters.slice(0, -1).join(', ')}, or ${letters.at(-1)}.`
  }
  const cleaned = rawAnswer
    .trim()
    .replace(/^\$+/, '')
    .replace(/\$+$/, '')
    .replace(/^\\\(/, '')
    .replace(/\\\)$/, '')
    .trim()
  if (!cleaned) return null
  if (isStandaloneComparisonPrompt(conceptId, question)) {
    if (normalizeStandaloneComparison(cleaned)) return null
    return 'Enter one comparison symbol only: <, = or >.'
  }
  // Classify the requested slots, never the value of either number. A wrong
  // quotient with an empty remainder must get exactly the same help.
  if (asksForQuotientAndRemainder(conceptId, question)) {
    const pair = cleaned.match(/^\s*([+-]?[\d,]+)\s*r\s*([+-]?\d+)\s*$/i)
    if (!pair) return 'Finish both parts. ' + QUOTIENT_REMAINDER_HINT
    if (pair[1]!.includes(',') && !/^[1-9]\d{0,2}(?:,\d{3})+$/.test(pair[1]!)) {
      return 'Check your comma placement: put three digits after each comma, or write the number without commas.'
    }
    return null
  }
  const slots = fractionSlots(cleaned)
  const simpleFraction = slots?.every(s => /^[+-]?(?:\d+(?:,\d{3})*)?$/.test(s))
  const unfinished = simpleFraction && slots?.some(s => !/\d/.test(s))

  if (conceptId === 'frac.basics.equivalent' || conceptId === 'frac.basics.number_line') {
    const slot = unwrapFractionSlot(cleaned)
    const incomplete = slot === '' || /^[+-]?(?:\d+\.?\d*|\.\d+)$/.test(slot)
      || /^\d+(?:\s+\d+\s*\/|\s*\\(?:d|t)?frac\{)/.test(slot)
      || unfinished
    if (!incomplete) return null
    const denMatch = question.match(/with (?:smaller )?denominator\s+(\d+)/i)
    if (denMatch) {
      return `Write the full fraction with denominator ${denMatch[1]}. Fill in the top and bottom numbers. On one line, put / between them.`
    }
    return 'Write the full fraction. Fill in the top and bottom numbers. On one line, put / between them.'
  }

  if (/\nA\)\s/.test(question)) return null

  if (/^[+\-−]?(?:\d+\.\d*|\.\d+)(?:\s*[a-z]+\.?)?$/i.test(unwrapFractionSlot(cleaned))) {
    const fraction = fractionFormHint(conceptId, question)
    if (fraction) return fraction
  }

  if (
    isWholeNumberPrompt(conceptId, question) &&
    cleaned.includes(',') &&
    /^[0-9,\s]+$/.test(cleaned) &&
    !/^[1-9]\d{0,2}(?:,\d{3})+$/.test(cleaned)
  ) {
    return 'Check your comma placement: put three digits after each comma, or write the number without commas.'
  }

  if (simpleFraction) {
    if (isWholeNumberPrompt(conceptId, question)) {
      return 'Write your answer as one whole number, not a fraction.'
    }
    if (conceptId === 'arith.money.change') {
      return 'Write your answer as a whole number or decimal, not a fraction.'
    }
    if (conceptId === 'arith.div.remainder' || conceptId === 'arith.div.long') {
      return 'Write your answer as a whole number or quotient and remainder using R, not a fraction.'
    }
  }
  if (unfinished) {
    return 'Finish the fraction. Put a number above and below the fraction bar.'
  }
  return null
}
