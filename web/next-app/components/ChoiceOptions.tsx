'use client'

import { useMemo } from 'react'
import KatexContent from './KatexContent'
import { optionMathText, parseChoices } from '../lib/choices'

interface Props {
  question: string
  value: string
  onPick: (optionText: string) => void
  disabled?: boolean
  surface?: 'default' | 'paper'
  expectedAnswer?: string
}

function normalizeChoiceText(raw: string): string {
  return raw.trim().replace(/\s+/g, ' ').toLowerCase()
}

function resolveCorrectLetter(options: ReadonlyArray<{ letter: string; text: string }>, expectedAnswer?: string): string {
  if (!expectedAnswer) return ''
  const norm = normalizeChoiceText(expectedAnswer)
  if (!norm) return ''
  // Mathua MC generators return the option text in expected_answer. Match option text
  // before letters so text starting with "A ..." never highlights Option A by mistake.
  for (const opt of options) {
    if (normalizeChoiceText(opt.text) === norm || normalizeChoiceText(optionMathText(opt.text)) === norm) {
      return opt.letter
    }
  }
  const bare = expectedAnswer.trim().match(/^([A-E])(?:[.)]|\s*$)/i)
  if (bare) {
    const letter = bare[1].toUpperCase()
    if (options.some(opt => opt.letter === letter)) return letter
  }
  return ''
}

// Tappable options for `multiple_choice` questions that carry an "A) …" list.
// Renders nothing (caller keeps the free-text input) when there are no options.
//
// A tap submits the letter, not the option text. The answer control is a math
// field, so it rewrites what it renders: spaces vanish ("down on the left" came
// back as "downontheleft"), LaTeX becomes glyphs, and U+2212 becomes a hyphen.
// The server compared that rendering to the authored option, so correct taps
// were graded wrong (reports #154, #160, #163, #172 and #179). The letter has no
// rendering, and the server resolves it against the question it served.
export default function ChoiceOptions({ question, value, onPick, disabled, surface = 'default', expectedAnswer }: Props) {
  const options = useMemo(() => parseChoices(question), [question])
  if (!options) return null
  const picked = value.trim().toUpperCase()
  const correctLetter = disabled ? resolveCorrectLetter(options, expectedAnswer) : ''
  const onPaper = surface === 'paper'
  return (
    <div
      role="group"
      aria-label="Answer choices"
      className={`${onPaper ? 'mt-2 mb-3' : 'mt-2'} grid grid-cols-1 sm:grid-cols-2 gap-2 min-w-0`}
    >
      {options.map(o => {
        const selected = picked === o.letter
        const isCorrectReveal = Boolean(correctLetter) && o.letter === correctLetter
        const isMissedPick = Boolean(correctLetter) && selected && o.letter !== correctLetter
        const tone = isCorrectReveal
          ? 'rounded-xl border-2 border-[#34d399] bg-[#0f2b2a] text-[#fff9ec] opacity-100'
          : isMissedPick
            ? 'rounded-xl border-2 border-[#e4aa5a] bg-[#1b2742] text-[#fff9ec] opacity-100'
            : onPaper
              ? selected
                ? 'rounded-xl border-2 border-[#132343] bg-[#132343] text-[#fff9ec]'
                : 'rounded-xl border-2 border-[#c6b99c] bg-[#ffffff] text-[#132343] hover:border-[#132343]'
              : selected
                ? 'rounded-none border border-mathua-blue text-mathua-blue'
                : 'rounded-none border border-mathua-border-strong text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue'
        return (
          <button
            key={o.letter}
            type="button"
            onClick={() => onPick(o.letter)}
            disabled={disabled}
            aria-pressed={selected}
            data-choice-state={isCorrectReveal ? 'correct' : isMissedPick ? 'chosen' : undefined}
            className={`flex items-start gap-2 text-left px-3 py-2 min-h-[44px] ${onPaper ? 'text-sm font-medium' : 'font-mono text-[12px]'} ${isCorrectReveal || isMissedPick ? 'disabled:opacity-100' : 'disabled:opacity-50'} transition-colors ${tone}`}
          >
            <span className="shrink-0 font-semibold">{o.letter}</span>
            <span className="min-w-0 break-words [&_p]:m-0">
              <KatexContent>{optionMathText(o.text)}</KatexContent>
            </span>
          </button>
        )
      })}
    </div>
  )
}
