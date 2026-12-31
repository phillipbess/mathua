// Parse the multiple-choice options a generator embeds in the question stem.
//
// Most `multiple_choice` generators emit options as trailing "A) …", "B) …"
// blocks (see generator/precalculus mcProblem). Rendering them as buttons lets
// students answer by tapping instead of typing the exact option text into a
// free-text box. Returns null when the question has no parseable option list,
// so every caller falls back to the text input unchanged.

export interface ChoiceOption {
  letter: string
  text: string
}

const OPTION_RE = /\n\n([A-E])\)\s+([\s\S]*?)(?=\n\n[A-E]\)\s|$)/g

export function parseChoices(question: string): ChoiceOption[] | null {
  if (!question) return null
  const opts: ChoiceOption[] = []
  let m: RegExpExecArray | null
  OPTION_RE.lastIndex = 0
  while ((m = OPTION_RE.exec(question)) !== null) {
    const text = m[2].trim()
    if (text) opts.push({ letter: m[1], text })
  }
  if (opts.length < 2) return null
  // Letters must run A, B, C, … so we never mistake prose for options.
  for (let i = 0; i < opts.length; i++) {
    if (opts[i].letter !== String.fromCharCode(65 + i)) return null
  }
  return opts
}

// Generators often write option text as bare LaTeX, for example
// `\mathbb{Q} \cap [2,9]` without `$` delimiters. KatexContent only renders
// delimited math, so those options showed their backslashes literally
// (reports 285, 286, 287 and 288). Wrap an option that contains a backslash
// and no existing math delimiter. Plain prose options stay untouched.
export function optionMathText(text: string): string {
  if (!text.includes('\\')) return text
  if (text.includes('$') || text.includes('\\(') || text.includes('\\[')) return text
  return `\\(${text}\\)`
}

// The stem without the option block, for display above tappable options.
//
// The generator writes the options into the question text, and the options are
// also drawn as buttons, so a learner reads every choice twice: once as prose
// and once as a tap target (report #232). Only the rendered stem loses the
// list. The full question is still passed to the grader and to the report
// button, because the letter is resolved against the text the server served.
const VISUAL_TAG_RE = /\s*\[protractor:\d+,\d+\]\s*$/
const SCALED_BAR_DATA_RE = /^(Scaled bar graph \([^)]+\)):\s*[^.]+\./i

export function stemWithoutChoices(question: string): string {
  const noTag = question
    .replace(VISUAL_TAG_RE, '')
    .replace(SCALED_BAR_DATA_RE, '$1. Use the graph below.')
  return problemStem(noTag)
}

// A new order of choices alone is the same problem. Different rays or
// different bar values can share the same printed instructions.
export function problemStem(question: string): string {
  if (!parseChoices(question)) return question
  const cut = question.search(/\n\n[A-E]\)\s/)
  return cut === -1 ? question : question.slice(0, cut).trimEnd()
}

// Hide only a second copy of a verdict already printed in the heading.
// Keep a worked explanation or an actionable cue, even if it starts the same way.
export function repeatsVerdict(text: string, correct?: boolean): boolean {
  return text.trim().replace(/[.!]$/, '').toLowerCase() === (correct ? 'correct' : 'incorrect')
}

const BARE_GRADER_FEEDBACK_RE = /^(correct!?|incorrect(?:\s+(?:choice|comparison|order|number of elements))?\.?|not quite\.?|wrong\.?|try again\.?|not equivalent\.?|could not parse numeric values\.?|answer must not be empty\.?|answer saved\.?|grading service\b.*|expected\b.*,\s*got\b.*|mismatch at position\b.*)$/i

// Returns grader feedback only when it carries substantive coaching (such as
// form guidance for an equivalent improper fraction, unregrouped mixed number
// or dollar-vs-cents entry), filtering out bare native grader verdict tokens.
export function substantiveGraderFeedback(feedback?: string): string {
  const trimmed = (feedback ?? '').trim()
  if (!trimmed || BARE_GRADER_FEEDBACK_RE.test(trimmed)) return ''
  return trimmed
}

// Replaces internal numeric parser error text with child-friendly Grade 4 copy
// when rendering in family mode, leaving upstream flag-off text untouched.
export function friendlyGraderFeedback(feedback: string | undefined, family: boolean): string {
  const trimmed = (feedback ?? '').trim()
  if (family && /^could not parse numeric values\.?$/i.test(trimmed)) {
    return 'That answer couldn’t be read as a number. Try writing a plain number.'
  }
  return trimmed
}
