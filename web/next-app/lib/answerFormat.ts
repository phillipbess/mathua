// Expected-answer-form microcopy for typed inputs. The server passes the
// concept's grading_type alongside every question; this table turns it into
// a one-line hint plus the right mobile keyboard. Unknown types fall back
// to a generic line, never blank, never a guess at the format.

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

// Neutral pre-grade format guidance for incomplete Grade 4 inputs so a child
// who types only the numerator or leaves a MathLive fraction placeholder empty
// on an equivalent-fraction prompt is prompted to finish the full fraction
// without receiving a correctness hint or a recorded miss.
export function incompleteAnswerGuidance(
  conceptId: string,
  question: string,
  rawAnswer: string,
  family: boolean,
): string | null {
  if (!family || conceptId !== 'frac.basics.equivalent') return null
  const cleaned = rawAnswer
    .trim()
    .replace(/^\$+/, '')
    .replace(/\$+$/, '')
    .replace(/^\\\(/, '')
    .replace(/\\\)$/, '')
    .trim()
  if (!cleaned) return null

  let incomplete = /^\d+$/.test(cleaned) || unwrapFractionSlot(cleaned) === ''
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
