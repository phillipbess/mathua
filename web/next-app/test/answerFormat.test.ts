import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { familyAnswerHint, incompleteAnswerGuidance, editablePhoneDraft, formatForGradingType, formatForQuestion } from '../lib/answerFormat'
import { buildGuidedReconstruction, buildRepresentationShift, stepByStepSubgoal } from '../lib/grade4AdaptiveReteach'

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

it('keeps both slots of an unfinished quotient and remainder ungraded', () => {
  const prompt = 'Divide 4,518 by 7. Write the quotient and remainder using the letter R.'
  const guide = (input: string, family = true) =>
    incompleteAnswerGuidance('arith.div.long', prompt, input, family)
  const message = 'Finish both parts. Write the quotient, the letter R and the remainder.'
  for (const input of ['645', '644', 'R', ' r ', '645 R', '644r', '645 R ', 'R3', 'r 4', '1,205 R', '645 R (())', '645 R -']) {
    expect(guide(input)).toBe(message)
    expect(guide(input, false)).toBeNull()
  }
  for (const input of ['645 R 3', '645 R 4', '644R3', '645 r 0', '645 R 7', '1,205 R 2']) {
    expect(guide(input)).toBeNull()
  }
  for (const [concept, question] of [
    ['arith.div.long', 'What is 530 ÷ 5? (enter a number)'],
    ['arith.div.remainder', 'What is the remainder when 52 is divided by 8?'],
    ['arith.div.interpret_remainder', 'How many buses are needed?'],
  ] as const) {
    expect(incompleteAnswerGuidance(concept, question, '4', true)).toBeNull()
    expect(incompleteAnswerGuidance(concept, question, '8/2', true)).toContain('one whole number')
  }
})

it('guards mixed symbols and suffixes on standalone comparison prompts', () => {
  const q1 = 'Compare: \\(\\frac{7}{10} \\_\\_ \\frac{1}{6}\\) (enter <, = or >)'
  const q2 = 'Compare: \\(\\frac{90}{100} \\_\\_ \\frac{8}{10}\\) (enter <, = or >)'
  const msg = 'Enter one comparison symbol only: <, = or >.'

  for (const bad of ['><', '<>', '>7', '<2', '=0', '>=', '<=', '==', '> >', '\\gt 7', '\\gt\\lt']) {
    expect(incompleteAnswerGuidance('frac.ops.compare', q1, bad, true)).toBe(msg)
    expect(incompleteAnswerGuidance('frac.ops.compare', q2, bad, true)).toBe(msg)
    expect(incompleteAnswerGuidance('frac.ops.compare', q1, bad, false)).toBeNull()
  }
  for (const valid of ['<', '=', '>', ' > ', '\\lt', '\\gt', '$>$', '\\(<\\)']) {
    expect(incompleteAnswerGuidance('frac.ops.compare', q1, valid, true)).toBeNull()
  }

  // Standalone decimal/whole comparisons are guarded too; KP2 ordering and MC items stay distinct.
  expect(incompleteAnswerGuidance('arith.dec.compare', 'Compare 0.45 ___ 0.4 (enter <, = or >)', '>7', true)).toBe(msg)
  expect(incompleteAnswerGuidance('arith.dec.compare', 'Compare 0.45 ___ 0.4 (enter <, = or >)', '>', true)).toBeNull()
  expect(incompleteAnswerGuidance('arith.compare.whole', 'Compare 1,024 ___ 985 (enter <, = or >)', '><', true)).toBe(msg)
  expect(incompleteAnswerGuidance('arith.compare.whole', 'Order these numbers from least to greatest: 1,420; 915; 1,085. Enter them separated by commas (for example 985, 1024, 4280).', '915,1085,1420', true)).toBeNull()
  const qKP2 = 'Who cut the longer piece?\n\nA) Mateo\n\nB) Chloe\n\nC) Equal\n\nD) Cannot tell'
  expect(incompleteAnswerGuidance('frac.ops.compare', qKP2, 'D', true)).toBeNull()
  expect(incompleteAnswerGuidance('frac.ops.compare', qKP2, '><', true)).toBe('Choose A, B, C, or D.')
})

it('keeps decimal notation out of fraction scores without evaluating its value', () => {
  const q = '1/5 + 3/5 = ?'
  const stale = 'Answer with a number, fraction or mixed number.'
  for (const id of ['frac.add.same', 'frac.sub.same', 'frac.mult.whole', 'frac.basics.concept']) {
    const hint = familyAnswerHint(id, q, stale)
    expect(hint).toBe('Write a fraction, mixed number or whole number.')
    for (const answer of ['0.8', '0.75', '.8', '0.80', '0.3', '(0.8)', '0.8 miles']) {
      expect(incompleteAnswerGuidance(id, q, answer, true)).toBe(hint)
      expect(incompleteAnswerGuidance(id, q, answer, false)).toBeNull()
    }
    for (const answer of ['4/5', '8/10', '2/5', '12/12', '1', '0', '1 1/10', '1 + 2']) {
      expect(incompleteAnswerGuidance(id, q, answer, true)).toBeNull()
    }
  }
  for (const [id, prompt] of [
    ['frac.mixed.add', 'Add the mixed numbers.'], ['frac.mixed.sub', 'Subtract the mixed numbers.'],
    ['frac.mixed.convert', 'Convert 2 1/2 to an improper fraction.'],
    ['stat.data.line_plot', 'Line plot (lengths in feet): What is the shortest length?'],
    ['arith.dec.add', 'Add: 3/10 + 50/100. Write your answer as a fraction.'],
    ['arith.dec.intro', 'Write 0.8 as a fraction.'],
  ] as const) {
    const help = incompleteAnswerGuidance(id, prompt, '0.8', true)
    expect(help).toBeTruthy()
    expect(help).toBe(incompleteAnswerGuidance(id, prompt, '0.3', true))
  }
  expect(incompleteAnswerGuidance('arith.dec.intro', 'Write 8/10 as a decimal.', '0.8', true)).toBeNull()
  expect(incompleteAnswerGuidance('arith.money.change', 'Find the change.', '0.80', true)).toBeNull()
  const scaleDownQ = 'A strip has \\(\\frac{6}{9}\\) shaded. Write an equivalent fraction with smaller denominator 3.'
  expect(incompleteAnswerGuidance('frac.basics.equivalent', scaleDownQ, '4/', true)).toBe(
    'Write the full fraction with denominator 3. Fill in the top and bottom numbers. On one line, put / between them.',
  )
  expect(incompleteAnswerGuidance('frac.basics.equivalent', scaleDownQ, '2/3', true)).toBeNull()
  expect(incompleteAnswerGuidance('frac.basics.equivalent', scaleDownQ, '4/', false)).toBeNull()
})

// Sentinel supplies the replayed Go questions after the question-aware server
// grader accepts their keys. Ordinary frontend runs need no local Go installation.
const formsFile = process.env.NIGHTFALL_SENTINEL_FORMS
function verifyPlaceReteachProbe(
  section: string,
  q: string,
  key: string,
  active: boolean,
  recon: ReturnType<typeof buildGuidedReconstruction>,
  counts: { tenTimes: number; ratioSame: number; ratioPair: number; singlePlace: number },
  violations: Set<string>,
) {
  const places = ['ones', 'tens', 'hundreds', 'thousands', 'ten-thousands', 'hundred-thousands', 'millions']
  const units = [1, 10, 100, 1000, 10000, 100000, 1000000]
  const tenM = q.match(/^In (\d{1,3}(?:,\d{3})+|\d{2,7}), what is the value of a digit (\d) that is 10 times as great/i)
  const sameM = q.match(/^Compare the two (\d)s in (\d{1,3}(?:,\d{3})+|\d{2,7})\./i)
  const pairM = q.match(/^Compare the digit (\d) in (\d{1,3}(?:,\d{3})+|\d{2,7}) and in (\d{1,3}(?:,\d{3})+|\d{2,7})\./i)
  const digValM = q.match(/^In the number (\d{1,3}(?:,\d{3})+|\d{2,7}), what is the value of the digit (\d)\?/i)
  const namedValM = q.match(/^In the number (\d{1,3}(?:,\d{3})+|\d{2,7}), what is the value of the digit in the (millions|hundred-thousands|ten-thousands|thousands|hundreds|tens|ones) place\?/i)
  const wholeMilM = q.match(/^How many whole millions are in (\d{1,3}(?:,\d{3})+|\d{2,7})\?/i)
  if (tenM) {
    if (!active) counts.tenTimes += 1
    if (!recon) {
      violations.add(section + ' missing ten_times_val recon (' + active + ')')
      return
    }
    if (!active) {
      const clean = tenM[1].replace(/,/g, '')
      const shiftedPlace = places[clean.length - clean.indexOf(tenM[2])]
      if (recon.expected !== key || !/10 times/i.test(recon.prompt) || !recon.confirm.toLowerCase().includes(shiftedPlace)) {
        violations.add(section + ' ten_times_val fresh mismatch: exp=' + recon.expected + ' key=' + key)
      }
      return
    }
    const nExp = Number(recon.expected)
    const body = [recon.title, ...recon.lines, recon.prompt].join(' ')
    if (!/10 times/i.test(recon.prompt) || recon.expected === key || nExp < 10 || nExp % 10 !== 0 || body.includes(tenM[1])) {
      violations.add(section + ' ten_times_val active mismatch: exp=' + recon.expected + ' key=' + key)
    }
    return
  }
  if (sameM || pairM) {
    if (!active) counts[sameM ? 'ratioSame' : 'ratioPair'] += 1
    if (!recon) {
      violations.add(section + ' missing ratio recon (' + active + ')')
      return
    }
    if (!active) {
      const d = Number(sameM ? sameM[1] : pairM![1])
      const c1 = (sameM ? sameM[2] : pairM![2]).replace(/,/g, '')
      const c2 = (sameM ? sameM[2] : pairM![3]).replace(/,/g, '')
      const hi = c1.length - 1 - c1.indexOf(String(d))
      const lo = c2.length - 1 - (sameM ? c2.lastIndexOf(String(d)) : c2.indexOf(String(d)))
      const hiVal = (d * units[hi]).toLocaleString('en-US')
      const loVal = (d * units[lo]).toLocaleString('en-US')
      if (recon.expected !== key || !/how many times as great/i.test(recon.prompt) || !recon.prompt.includes(hiVal) || !recon.prompt.includes(loVal) || !recon.confirm.includes(Number(key).toLocaleString('en-US'))) {
        violations.add(section + ' ratio fresh mismatch: exp=' + recon.expected + ' key=' + key)
      }
      return
    }
    const body = [recon.title, ...recon.lines, recon.prompt].join(' ')
    const activeNums = sameM ? [sameM[2]] : [pairM![2], pairM![3]]
    const shapeOk = sameM ? /in a different number/i.test(recon.title) : /across two different numbers/i.test(recon.title)
    if (!shapeOk || !/how many times as great/i.test(recon.prompt) || !['10', '100', '1000'].includes(recon.expected) || recon.expected === key || activeNums.some(n => body.includes(n))) {
      violations.add(section + ' ratio active mismatch: exp=' + recon.expected + ' key=' + key)
    }
    return
  }
  if (digValM || namedValM || wholeMilM) {
    if (!active) counts.singlePlace += 1
    const raw = (digValM ?? namedValM ?? wholeMilM)![1]
    const clean = raw.replace(/,/g, '')
    let wantPlace = 'millions'
    let wantDigit = clean[0]
    if (digValM) {
      wantDigit = digValM[2]
      wantPlace = places[clean.length - 1 - clean.indexOf(wantDigit)]
    } else if (namedValM) {
      wantPlace = namedValM[2].toLowerCase()
      wantDigit = clean[clean.length - 1 - places.indexOf(wantPlace)]
    }
    if (!recon) {
      violations.add(section + ' missing single-place recon (' + active + ')')
      return
    }
    if (!recon.prompt.toLowerCase().includes(`how many ${wantPlace} there are`)) {
      violations.add(section + ' single-place mismatch: want ' + wantPlace + ' got ' + recon.prompt)
    } else if (!active && (recon.expected !== wantDigit || !recon.confirm.toLowerCase().includes(`in the ${wantPlace} place`))) {
      violations.add(section + ' single-place fresh expected mismatch: want ' + wantDigit + ' got ' + recon.expected)
    } else if (active && [recon.title, ...recon.lines, recon.prompt].join(' ').includes(raw)) {
      violations.add(section + ' single-place active leaked ' + raw)
    }
  }
}

if (formsFile) {
  it('agrees with the Go grader for every replayed Grade 4 section', () => {
    const probes: { Topic: string; Question: string; Answer: string; Hint: string; KP: number; Whole: boolean }[] =
      JSON.parse(readFileSync(formsFile, 'utf8'))
    const violations = new Set<string>()
    const seen = new Map<string, number>()
    for (const { Topic: id, Question: q, Answer: key, Hint: wireHint, KP: kp, Whole: whole } of probes) {
      const section = id + ':' + kp
      seen.set(section, (seen.get(section) ?? 0) + 1)
      if (!wireHint?.trim()) violations.add(section + ' missing format')
      // Classify the accepted key independently of the hint and prompt parser.
      // Check the live payload and the fallback seen by a restored older draft.
      if (id === 'frac.mixed.convert') {
        const mixed = /^\d+ \d+\/\d+$/.test(key)
        const target = mixed ? 'a mixed number' : 'an improper fraction'
        const wanted = 'Write ' + target + '.'
        if (!q.endsWith('to ' + target + '.') || (kp === 1 && mixed) || (kp === 2 && !mixed)
          || wireHint !== wanted || familyAnswerHint(id, q, wireHint) !== wanted
          || familyAnswerHint(id, q, 'Answer with a number, fraction or mixed number.') !== wanted) {
          violations.add(section + ' inconsistent conversion form: ' + q + ' ' + wireHint)
        }
      }
      if (['frac.mixed.add', 'frac.mixed.sub', 'arith.dec.add'].includes(id)
        && (familyAnswerHint(id, q, '') !== wireHint || wireHint?.includes('number, fraction or mixed number'))) {
        violations.add(section + ' conflicting fraction guidance: ' + wireHint)
      }
      const check = (input: string) => incompleteAnswerGuidance(id, q, input, true)
      if (q.includes('\nA)') && q.includes('\nB)')) {
        if (wireHint !== 'Tap an option or type its letter.' || familyAnswerHint(id, q, 'Write a fraction.') !== wireHint
          || check('A') || check('B')) violations.add(section + ' inconsistent choice guidance: ' + wireHint)
      } else if (['frac.add.same', 'frac.sub.same', 'frac.mult.whole', 'frac.basics.concept'].includes(id)) {
        const hint = 'Write a fraction, mixed number or whole number.'
        if (wireHint !== hint || familyAnswerHint(id, q, '') !== hint || check('0.8') !== hint || check('0.3') !== hint) {
          violations.add(section + ' ambiguous fraction form: ' + wireHint)
        }
      }
      if (!key.trim() || check(key)) violations.add(section + ' key refused: ' + key + ' ' + check(key))
      for (const input of ['3/', '(4)/(())', '(())/(8)', '\\frac{3}{\\placeholder{}}']) {
        if (!check(input) || check(input) !== check('9/')) violations.add(section + ' empty slot: ' + input)
        if (incompleteAnswerGuidance(id, q, input, false)) violations.add(section + ' mode leak')
      }
      if (id === 'arith.div.long' && /\d+\s*R\s*\d+/i.test(key)) {
        const [quotient, rest] = key.split(/\s*r\s*/i)
        const cue = check('0 R')
        if (!cue?.includes('both parts') || check(quotient!) !== cue || check(quotient + ' R') !== cue
          || check('R ' + rest) !== cue || check(quotient + ' R 0')) violations.add(section + ' incomplete remainder')
      }
      if (id === 'frac.ops.compare' && /^[<=>]$/.test(key)) {
        const cmpCue = 'Enter one comparison symbol only: <, = or >.'
        const opposite = key === '>' ? '<' : '>'
        if (check(opposite)) violations.add(section + ' opposite symbol refused: ' + opposite)
        for (const junk of [key + '<', key + '>', key + '7', key + '=']) {
          if (check(junk) !== cmpCue) violations.add(section + ' mixed/suffixed symbol allowed: ' + junk)
          if (incompleteAnswerGuidance(id, q, junk, false)) violations.add(section + ' mode leak on ' + junk)
        }
      }
      const grouped = check('86,15')?.startsWith('Check your comma placement') ?? false
      const fraction = check('84/2')?.startsWith('Write your answer as one whole number') ?? false
      if (grouped !== whole || fraction !== whole) violations.add(section + ' whole number policy')
      if (whole && (check('8,615') || check('8615'))) violations.add(section + ' valid whole number')
    }
    expect(seen.size).toBe(230)
    expect(new Set(seen.values())).toEqual(new Set([12]))
    expect([...violations], [...violations][0]).toEqual([])
  })

  it('keeps Stage 3 adaptive reteaching on-topic across every replayed Grade 4 section', () => {
    const probes: { Topic: string; Question: string; Answer: string; KP: number }[] = JSON.parse(readFileSync(formsFile, 'utf8'))
    const violations = new Set<string>()
    const counts = { tenTimes: 0, ratioSame: 0, ratioPair: 0, singlePlace: 0 }
    for (const { Topic: id, Question: q, Answer: key, KP: kp } of probes) {
      const section = id + ':' + kp
      for (const active of [false, true]) {
        const shift = buildRepresentationShift(id, q, active)
        const recon = buildGuidedReconstruction(id, q, active)
        if (/2 packs of 4|packs of 4/i.test(shift.heading + ' ' + shift.body)) {
          violations.add(section + ' unrelated packs shift')
        }
        if (recon) {
          const text = [recon.title, ...recon.lines, recon.prompt, recon.confirm, recon.hint].join(' ')
          if (/2 packs of 4|packs of 4/i.test(text)) {
            violations.add(section + ' unrelated packs fallback (' + active + ')')
          }
          if (id === 'frac.basics.parts') {
            const wantsNum = /numerator/i.test(q)
            const wantsDen = /denominator/i.test(q)
            if (wantsDen && !/denominator/i.test(recon.prompt)) violations.add(section + ' parts denominator mismatch')
            if (wantsNum && !/numerator/i.test(recon.prompt)) violations.add(section + ' parts numerator mismatch')
          }
          if (id === 'frac.basics.equivalent' && /with smaller denominator\s+\d+/i.test(q)) {
            if (/multiply/i.test(text)) violations.add(section + ' scale_down recon says multiply')
            if (!/divide|dividing/i.test(text)) violations.add(section + ' scale_down recon missing divide')
          }
        }
        if (id.startsWith('arith.place.')) {
          verifyPlaceReteachProbe(section, q, key, active, recon, counts, violations)
        }
      }
      if (id === 'frac.basics.equivalent' && /with smaller denominator\s+\d+/i.test(q)) {
        const sub = stepByStepSubgoal(id, q, 'Multiply or divide both numerator and denominator by the same nonzero whole number')
        if (/multiply/i.test(sub) || !/divide/i.test(sub)) {
          violations.add(section + ' scale_down subgoal mismatch: ' + sub)
        }
      }
    }
    expect(counts.tenTimes).toBeGreaterThan(0)
    expect(counts.ratioSame).toBeGreaterThan(0)
    expect(counts.ratioPair).toBeGreaterThan(0)
    expect(counts.singlePlace).toBeGreaterThan(0)
    expect([...violations], [...violations][0]).toEqual([])
  })
}
