import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { incompleteAnswerGuidance, editablePhoneDraft, formatForGradingType, formatForQuestion } from '../lib/answerFormat'

describe('editable phone drafts', () => {
  it.each([
    ['(3)/(())', '3/'], ['(())/(8)', '/8'], ['(())/(())', '/'],
    ['(4)/()', '4/'], ['-(4)/(())', '-4/'], ['1(3)/(())', '1 3/'],
    ['(3)/(4)', '(3)/(4)'], ['(2+3)/(())', '(2+3)/(())'], ['0', '0'],
    ['(0)/(())', '0/'], ['(())/(0)', '/0'], ['4 R 1', '4 R 1'],
  ])('keeps the editable part of %s', (input, expected) => {
    expect(editablePhoneDraft(input)).toBe(expected)
  })
})

// The field used to be shaped by the concept's grading type alone, which
// describes the grader and not the answer: "5 R 2", "2 sqrt(5)", "4:7" and
// "[[1,2],[3,4]]" are all numeric concepts, and a digits-only keypad cannot
// produce any of them. The server now sends what the generator declared.
describe('formatForQuestion', () => {
  it('prefers the declaration the server sent over the grading type', () => {
    expect(
      formatForQuestion({
        grading_type: 'numeric',
        answer_hint: 'Quotient and remainder, e.g. 5 R 2',
        answer_input_mode: 'text',
      }),
    ).toEqual({ hint: 'Quotient and remainder, e.g. 5 R 2', inputMode: 'text' })
  })

  it('falls back to the type for a payload that predates the declaration', () => {
    expect(formatForQuestion({ grading_type: 'numeric' })).toEqual(formatForGradingType('numeric'))
  })

  it('ignores an input mode it does not know', () => {
    expect(formatForQuestion({ grading_type: 'symbolic', answer_input_mode: 'voice' }).inputMode).toBe('text')
  })

  it('keeps the type hint when the server sends an empty one', () => {
    expect(formatForQuestion({ grading_type: 'tuple', answer_hint: '   ' }).hint).toBe(
      formatForGradingType('tuple').hint,
    )
  })
})

// Sentinel supplies the replayed Go questions after the question-aware server
// grader accepts their keys. Ordinary frontend runs need no local Go installation.
const formsFile = process.env.NIGHTFALL_SENTINEL_FORMS
if (formsFile) {
  it('agrees with the Go grader for every replayed Grade 4 section', () => {
    const probes: { Topic: string; Question: string; Answer: string; KP: number; Whole: boolean }[] =
      JSON.parse(readFileSync(formsFile, 'utf8'))
    const violations = new Set<string>()
    const seen = new Map<string, number>()
    for (const { Topic: id, Question: q, Answer: key, KP: kp, Whole: whole } of probes) {
      const section = id + ':' + kp
      seen.set(section, (seen.get(section) ?? 0) + 1)
      const check = (input: string) => incompleteAnswerGuidance(id, q, input, true)
      if (!key.trim() || check(key)) violations.add(section + ' key refused: ' + key + ' ' + check(key))
      for (const input of ['3/', '(4)/(())', '(())/(8)', '\\frac{3}{\\placeholder{}}']) {
        if (!check(input) || check(input) !== check('9/')) violations.add(section + ' empty slot: ' + input)
        if (incompleteAnswerGuidance(id, q, input, false)) violations.add(section + ' mode leak')
      }
      const grouped = check('86,15')?.startsWith('Check your comma placement') ?? false
      const fraction = check('84/2')?.startsWith('Write your answer as one whole number') ?? false
      if (grouped !== whole || fraction !== whole) violations.add(section + ' whole number policy')
      if (whole && (check('8,615') || check('8615'))) violations.add(section + ' valid whole number')
    }
    expect(seen.size).toBe(230)
    expect(new Set(seen.values())).toEqual(new Set([12]))
    expect([...violations]).toEqual([])
  })
}
