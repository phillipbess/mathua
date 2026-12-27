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

function isIncompleteFractionPair(leftRaw: string, rightRaw: string): boolean {
  const left = unwrapFractionSlot(leftRaw)
  const right = unwrapFractionSlot(rightRaw)
  const leftEmpty = left === ''
  const rightEmpty = right === ''
  const leftDigits = /^\d+$/.test(left)
  const rightDigits = /^\d+$/.test(right)
  if (leftEmpty && rightEmpty) return true
  if (leftDigits && rightEmpty) return true
  if (leftEmpty && rightDigits) return true
  return false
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

function isUnsignedIntegerSlot(raw: string): boolean {
  const s = unwrapFractionSlot(raw)
  return s !== '' && /^\d+(?:,\d{3})*$/.test(s)
}

function isPureFractionOrMixedEntry(cleaned: string): boolean {
  const noPlaceholder = cleaned.replace(/\\placeholder(?:\[[^\]]*\])?\{\s*\}/g, '').trim()
  const fracMatch = noPlaceholder.match(/^(?:(\d+(?:,\d{3})*)\s*)?\\(?:d|t)?frac\{([^{}]*)\}\{([^{}]*)\}$/)
  if (fracMatch) {
    const num = unwrapFractionSlot(fracMatch[2]!)
    const den = unwrapFractionSlot(fracMatch[3]!)
    return (num === '' || isUnsignedIntegerSlot(num)) && (den === '' || isUnsignedIntegerSlot(den))
  }
  const slashParts = cleaned.split('/')
  if (slashParts.length === 2) {
    let left = unwrapFractionSlot(slashParts[0]!)
    const right = unwrapFractionSlot(slashParts[1]!)
    const mixedLeft = left.match(/^(\d+(?:,\d{3})*)\s+(\d+(?:,\d{3})*)$/)
    if (mixedLeft) left = mixedLeft[2]!
    const leftOk = left === '' || isUnsignedIntegerSlot(left)
    const rightOk = right === '' || isUnsignedIntegerSlot(right)
    if (leftOk && rightOk) return true
  }
  return false
}

function isWholeNumberPrompt(conceptId: string, question: string): boolean {
  if (GRADE4_WHOLE_NUMBER_CONCEPTS.has(conceptId)) return true
  const trimmed = question.trim()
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

  if (conceptId === 'frac.basics.equivalent' || conceptId === 'frac.basics.number_line') {
    const slot = unwrapFractionSlot(cleaned)
    let incomplete = slot === '' || /^[+-]?(?:\d+\.?\d*|\.\d+)$/.test(slot)
      || /^\d+(?:\s+\d+\s*\/|\s*\\(?:d|t)?frac\{)/.test(slot)
    if (!incomplete) {
      const slashParts = cleaned.split('/')
      if (slashParts.length === 2) {
        incomplete = isIncompleteFractionPair(slashParts[0]!, slashParts[1]!)
      }
    }
    if (!incomplete) {
      const noPlaceholder = cleaned.replace(/\\placeholder(?:\[[^\]]*\])?\{\s*\}/g, '')
      const fracMatch = noPlaceholder.match(/^\\(?:d|t)?frac\{([^{}]*)\}\{([^{}]*)\}$/)
      if (fracMatch) {
        incomplete = isIncompleteFractionPair(fracMatch[1]!, fracMatch[2]!)
      }
    }
    if (!incomplete) return null
    const denMatch = question.match(/with denominator\s+(\d+)/i)
    if (denMatch) {
      return `Write the full fraction with denominator ${denMatch[1]} using a slash (/), not just one number.`
    }
    return 'Write the full fraction with numerator and denominator using a slash (/), not just one number.'
  }

  if (/\nA\)\s/.test(question)) return null

  if (
    isWholeNumberPrompt(conceptId, question) &&
    cleaned.includes(',') &&
    /^[0-9,\s]+$/.test(cleaned) &&
    !/^[1-9]\d{0,2}(?:,\d{3})+$/.test(cleaned)
  ) {
    return 'Check your comma placement: put three digits after each comma, or write the number without commas.'
  }

  if (!isPureFractionOrMixedEntry(cleaned)) return null

  if (isWholeNumberPrompt(conceptId, question)) {
    return 'Write your answer as one whole number, not a fraction.'
  }
  if (conceptId === 'arith.money.change') {
    return 'Write your answer as a whole number or decimal, not a fraction.'
  }
  if (conceptId === 'arith.div.remainder' || conceptId === 'arith.div.long') {
    return 'Write your answer as a whole number or quotient and remainder using R, not a fraction.'
  }
  return null
}
