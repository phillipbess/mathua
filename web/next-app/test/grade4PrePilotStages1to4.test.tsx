import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import FractionPracticeVisual, { parseComparePrompt } from '../components/grade4/FractionPracticeVisual'
import Slice2PracticeVisual, { parseDecimalNumberLinePrompt, parseLinePlotPrompt, parseScaledBarGraphPrompt, isSlice2InteractiveSubmission } from '../components/grade4/Slice2PracticeVisual'
import ReviewHost from '../app/review/ReviewHost'
import { startReviewSession, submitReviewAnswer } from '../lib/api'
import { parseChoices, stemWithoutChoices, substantiveGraderFeedback } from '../lib/choices'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, startReviewSession: vi.fn(), submitReviewAnswer: vi.fn() }
})

afterEach(() => { vi.unstubAllEnvs() })

beforeEach(() => {
  vi.stubEnv('MATHUA_GRADE4', '1')
  vi.mocked(startReviewSession).mockReset()
  vi.mocked(submitReviewAnswer).mockReset()
})

describe('Grade 4 Pre-Pilot Stages 1-4 UI', () => {
  it('Stage 1: offers <, = and > buttons on symbol compare prompts and hides them on KP 2 MC prompts', () => {
    const onChange = vi.fn()
    const symPrompt = 'Compare: \\(\\frac{3}{6} \\_\\_ \\frac{5}{10}\\) (enter <, = or >)'
    expect(parseComparePrompt(symPrompt)).not.toBeNull()
    render(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question={symPrompt}
        value=""
        onChange={onChange}
        locked={false}
      />,
    )
    const eqBtn = screen.getByRole('button', { name: '3/6 equals 5/10' })
    fireEvent.click(eqBtn)
    expect(onChange).toHaveBeenCalledWith('=')

    const mcPrompt =
      'On the same whole, which statement gives a valid reason comparing \\(\\frac{3}{6}\\) and \\(\\frac{5}{10}\\)?\n\n' +
      'A) 3/6 = 5/10 because each fraction is half of the same whole\n\n' +
      'B) 3/6 = 5/10 because both fractions lie under 1/2 of a whole\n\n' +
      'C) 3/6 > 5/10 because sixths are bigger pieces than tenths\n\n' +
      'D) 3/6 > 5/10 because 3/6 is over 1/2 while 5/10 is under 1/2'
    expect(parseComparePrompt(mcPrompt)).toBeNull()
    expect(parseChoices(mcPrompt)?.length).toBe(4)
  })

  it('Stage 2: renders L-shape and comparison rectangle SVGs for geo.quad.area without spoilers', () => {
    const lQ = 'An L-shaped patio has a top width of 3 feet, a left height of 7 feet, a bottom width of 8 feet and a right height of 3 feet (all corners are right angles). What is its total area, in square feet?'
    const { rerender } = render(
      <Slice2PracticeVisual conceptId="geo.quad.area" question={lQ} locked={false} />,
    )
    const lVis = screen.getByTestId('geo-shape-visual')
    expect(lVis.querySelector('polygon')).toBeTruthy()
    expect(lVis.textContent).toContain('3 ft')
    expect(lVis.textContent).toContain('8 ft')
    expect(lVis.textContent).not.toContain('36')

    const cmpQ = 'Two rectangular gardens both have a perimeter of 24 meters. Garden A is 7 m by 5 m and Garden B is 9 m by 3 m. How many more square meters does the larger garden cover?'
    rerender(<Slice2PracticeVisual conceptId="geo.quad.area" question={cmpQ} locked={false} />)
    const cmpVis = screen.getByTestId('geo-shape-visual')
    expect(cmpVis.querySelectorAll('rect').length).toBe(2)
    expect(cmpVis.textContent).toContain('Garden A')
    expect(cmpVis.textContent).toContain('Garden B')
  })

  it('Stage 2: builds whole-number survey line plots (by 1) and renders scaled bar graphs', () => {
    const buildQ = 'Make a line plot (books read in books, scale 0 to 6 by 1) for these 5 survey observations: 2, 5, 2, 4, 2. Place one X above the matching whole number for each observation.'
    expect(isSlice2InteractiveSubmission('stat.data.line_plot', buildQ)).toBe(true)
    const parsedLP = parseLinePlotPrompt(buildQ)
    expect(parsedLP?.den).toBe(1)
    expect(parsedLP?.ticks.length).toBe(7)
    const onAnswer = vi.fn()
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="stat.data.line_plot"
        question={buildQ}
        locked={false}
        onAnswerChange={onAnswer}
      />,
    )
    fireEvent.click(screen.getByTestId('lineplot-build-col-2'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-2'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-4'))
    expect(onAnswer).toHaveBeenLastCalledWith('2:2, 4:1')

    const barQ = 'Scaled bar graph (books read by fourth graders, scale by 2): Mon: 6 | Tue: 10 | Wed: 4 | Thu: 12. How many more books are in Thu than in Wed?'
    expect(parseScaledBarGraphPrompt(barQ)?.bars.length).toBe(4)
    // Visual display stem must hide inline bar values so learners read the scale from the SVG.
    const visibleBarStem = stemWithoutChoices(barQ)
    expect(visibleBarStem).not.toContain('Mon: 6')
    expect(visibleBarStem).not.toContain('Thu: 12')
    expect(visibleBarStem).toContain('Use the graph below.')
    rerender(<Slice2PracticeVisual conceptId="stat.data.line_plot" question={barQ} locked={false} />)
    const barVis = screen.getByTestId('slice2-scaled-bar-graph')
    expect(barVis.querySelectorAll('rect').length).toBeGreaterThanOrEqual(5)
    expect(barVis.textContent).toContain('Mon')
    expect(barVis.textContent).toContain('Thu')
  })

  it('Stage 4: ReviewHost finish screen names skills that stayed sharp and skills needing another look', async () => {
    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'r1',
      question: {
        concept_id: 'frac.ops.compare',
        concept_name: 'Compare fractions: which is larger',
        question: 'Compare: \\(\\frac{3}{6} \\_\\_ \\frac{5}{10}\\) (enter <, = or >)',
        is_review: true,
        attempt_id: 'a1',
      },
    })
    vi.mocked(submitReviewAnswer)
      .mockResolvedValueOnce({
        result: {
          correct: true,
          feedback: 'Correct!',
          new_status: 'MASTERED',
          evidence_score: 0.9,
          evidence_band: 'strong',
          explanation: '',
          streak: 2,
          required_streak: 2,
          xp: 1,
          expected_answer: '=',
        },
        next_question: {
          concept_id: 'geo.basic.points_lines',
          concept_name: 'Points, lines and rays',
          question: 'Which figure has two endpoints?\n\nA) Line segment\nB) Ray\nC) Line\nD) Angle',
          is_review: true,
          attempt_id: 'a2',
        },
        done: false,
      })
      .mockResolvedValueOnce({
        result: {
          correct: false,
          feedback: 'Not quite.',
          new_status: 'PRACTICING',
          evidence_score: 0.4,
          evidence_band: 'building',
          explanation: '',
          streak: 0,
          required_streak: 2,
          xp: 0,
          expected_answer: 'Line segment',
        },
        next_question: null,
        done: true,
      })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/i }))
    expect(await screen.findByTestId('review-compare-buttons')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: '=' }))
    fireEvent.click(screen.getByRole('button', { name: /Check Answer/i }))
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))

    // On MC question, compare buttons must be hidden and choice input works cleanly.
    expect(screen.queryByTestId('review-compare-buttons')).toBeNull()
    const field = await findAnswerField()
    typeAnswer(field, 'B')
    fireEvent.click(screen.getByRole('button', { name: /Check Answer/i }))
    fireEvent.click(await screen.findByRole('button', { name: /Continue/i }))

    const summary = await screen.findByTestId('review-outcome-summary')
    expect(summary.textContent).toContain('Stayed sharp')
    expect(summary.textContent).toContain('Compare fractions: which is larger')
    expect(summary.textContent).toContain('Needs another look')
    expect(summary.textContent).toContain('Points, lines and rays')
  })

  it('Return 2 regression: frac.ops.compare whole-size A-D prompt renders letter controls without symbol buttons or symbol hint', async () => {
    const wholeSizeQ =
      'Ava painted 1/2 of a 10-foot wall and Caleb painted 1/4 of a 20-foot wall. Who painted a greater length?\n\n' +
      'A) Ava painted more\n\n' +
      'B) Caleb painted more\n\n' +
      'C) Cannot tell without knowing both whole sizes\n\n' +
      'D) Both amounts are equal'
    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'r-whole',
      question: {
        concept_id: 'frac.ops.compare',
        concept_name: 'Comparing fractions',
        question: wholeSizeQ,
        is_review: true,
        attempt_id: 'a-whole',
      },
    })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/i }))
    expect(await screen.findByRole('button', { name: /Both amounts are equal/i })).toBeTruthy()
    expect(screen.queryByTestId('review-compare-buttons')).toBeNull()
    expect(screen.getByText(/Tap an option or type its letter/i)).toBeTruthy()
    expect(screen.queryByText(/Tap < or >/i)).toBeNull()
  })

  it('NC.4.NF.2 denominator 100 compare renders proportional tenths-tick bar without 100 crammed boxes', () => {
    const q100 = 'Compare: \\(\\frac{3}{10} \\_\\_ \\frac{30}{100}\\) (enter <, = or >)'
    const { rerender } = render(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question={q100}
        value=""
        onChange={() => {}}
        locked={false}
      />
    )
    expect(screen.queryByTestId('fraction-compare-workbench')).toBeNull()
    expect(screen.getByText(/equal-whole bars appear after you check/i)).toBeTruthy()

    rerender(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question={q100}
        value="="
        onChange={() => {}}
        locked={true}
      />
    )
    const propBar = screen.getByTestId('fraction-proportional-bar-100')
    expect(propBar.querySelectorAll('rect').length).toBe(2)
    expect(propBar.querySelectorAll('line').length).toBe(9)
  })

  it('draws decimal tenths and hundredths number lines without leaking answers before lock and gives accessible bar grid intervals', () => {
    const tenQ = 'A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 3 past 2?'
    expect(parseDecimalNumberLinePrompt(tenQ)).toEqual({
      scale: 'tenths',
      loLabel: '2',
      hiLabel: '3',
      steps: 3,
      targetLabel: '2.3',
    })
    const { rerender } = render(
      <Slice2PracticeVisual conceptId="arith.dec.intro" question={tenQ} locked={false} />
    )
    const tenNl = screen.getByTestId('slice2-decimal-number-line')
    expect(tenNl.textContent).toContain('2')
    expect(tenNl.textContent).toContain('3')
    expect(tenNl.textContent).toContain('?')
    expect(tenNl.textContent).not.toContain('2.3')
    const tenSvg = tenNl.querySelector('svg')
    expect(tenSvg?.getAttribute('aria-label') || '').toContain('at tick 3 past 2')
    expect(tenSvg?.getAttribute('aria-label') || '').not.toContain('2.3')

    rerender(<Slice2PracticeVisual conceptId="arith.dec.intro" question={tenQ} locked={true} />)
    expect(screen.getByTestId('slice2-decimal-number-line').textContent).toContain('2.3')

    const decQ = 'A number line from 2.2 to 2.3 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 2.2?'
    expect(parseDecimalNumberLinePrompt(decQ)).toEqual({
      scale: 'hundredths',
      loLabel: '2.2',
      hiLabel: '2.3',
      steps: 8,
      targetLabel: '2.28',
    })
    rerender(
      <Slice2PracticeVisual conceptId="arith.dec.intro" question={decQ} locked={false} />
    )
    const nl = screen.getByTestId('slice2-decimal-number-line')
    expect(nl.textContent).toContain('2.2')
    expect(nl.textContent).toContain('2.3')
    expect(nl.textContent).toContain('?')
    expect(nl.textContent).not.toContain('2.28')
    const svg = nl.querySelector('svg')
    expect(svg?.getAttribute('aria-label') || '').not.toContain('2.28')

    rerender(<Slice2PracticeVisual conceptId="arith.dec.intro" question={decQ} locked={true} />)
    expect(screen.getByTestId('slice2-decimal-number-line').textContent).toContain('2.28')

    const barQ = 'Scaled bar graph (cans collected for the food drive, scale by 2): Room A: 6 | Room B: 13 | Room C: 8 | Room D: 14. How many more cans are in Room D than in Room A?'
    rerender(<Slice2PracticeVisual conceptId="stat.data.line_plot" question={barQ} locked={false} />)
    const barLabel = screen.getByTestId('slice2-scaled-bar-graph').querySelector('svg')?.getAttribute('aria-label') || ''
    expect(barLabel).toContain('scale by 2 per grid interval')
    expect(barLabel).toContain('Room A reaches 3 grid intervals')
    expect(barLabel).toContain('Room B reaches 6 and a half grid intervals')
    expect(barLabel).toContain('Room C reaches 4 grid intervals')
    expect(barLabel).toContain('Room D reaches 7 grid intervals')
    expect(barLabel).not.toContain('Room A 6')
    expect(barLabel).not.toContain('Room B 13')
    expect(barLabel).not.toContain('Room D 14')

    rerender(<Slice2PracticeVisual conceptId="stat.data.line_plot" question={barQ} locked={true} />)
    const barSvgLocked = screen.getByTestId('slice2-scaled-bar-graph').querySelector('svg')
    expect(barSvgLocked?.getAttribute('aria-label') || '').toContain('Room D 14')
  })

  it('surfaces substantive grader form feedback ahead of worked solution in ReviewHost and filters bare verdict tokens', async () => {
    for (const bare of ['Incorrect', 'Incorrect choice', 'Incorrect comparison', 'Incorrect order', 'Incorrect number of elements', 'Could not parse numeric values', 'Not equivalent', 'Expected 3, got 4', 'Mismatch at position 2', 'Not quite.', 'Correct!', 'Answer saved.']) {
      expect(substantiveGraderFeedback(bare)).toBe('')
    }
    expect(substantiveGraderFeedback('61/8 has the right value, now trade 56/8 for 7 wholes to write it as a mixed number.')).toContain('trade 56/8 for 7 wholes')

    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'r-form-cue',
      question: {
        concept_id: 'frac.mixed.add',
        concept_name: 'Adding mixed numbers with like denominators',
        question: 'Add the mixed numbers \\(4 \\frac{2}{8} + 3 \\frac{3}{8}\\). Write your answer as a mixed number (or whole number).',
        is_review: true,
        attempt_id: 'a-form-cue',
      },
    })
    vi.mocked(submitReviewAnswer).mockResolvedValue({
      done: true,
      result: {
        correct: false,
        feedback: '61/8 has the right value, now trade 56/8 for 7 wholes to write it as a mixed number.',
        explanation: 'Add the wholes (4 + 3 = 7) and fractions (2/8 + 3/8 = 5/8) to get 7 5/8.',
        diagnosis: '',
        xp: 0,
      },
      review_outcomes: [
        { concept_id: 'frac.mixed.add', concept_name: 'Adding mixed numbers with like denominators', correct: false },
      ],
    } as never)
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/i }))
    const field = await findAnswerField()
    typeAnswer(field, '61/8')
    fireEvent.click(screen.getByRole('button', { name: /Check/i }))
    const cueEl = await screen.findByText(/61\/8 has the right value, now trade 56\/8 for 7 wholes/i)
    const explEl = screen.getByText(/Add the wholes \(4 \+ 3 = 7\)/i)
    expect(cueEl.compareDocumentPosition(explEl) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('renders number-line reference for number-line equivalent prompts and omits strip for symbolic missing-numerator equations', () => {
    const nlEq = 'A point sits at \\(\\frac{2}{3}\\) on a number line from 0 to 1. Write the fraction with denominator 9 that names the same point.'
    const { rerender, container } = render(
      <FractionPracticeVisual conceptId="frac.basics.equivalent" question={nlEq} value="" onChange={() => {}} locked={false} />
    )
    expect(screen.getByTestId('fraction-equivalent-number-line')).toBeTruthy()
    expect(screen.queryByTestId('fraction-equivalent-strip')).toBeNull()

    const symEq = 'Write a fraction equal to \\(\\frac{3}{4}\\) with denominator 12.'
    rerender(<FractionPracticeVisual conceptId="frac.basics.equivalent" question={symEq} value="" onChange={() => {}} locked={false} />)
    expect(container.firstChild).toBeNull()
  })

  it('keeps an unfinished fraction in the editor across Grade 4 numeric routes', async () => {
    const { incompleteAnswerGuidance } = await import('../lib/answerFormat')
    for (const topic of ['stat.data.line_plot', 'frac.add.same', 'frac.sub.same', 'arith.dec.add', 'frac.mixed.sub']) {
      const guide = (answer: string, family = true) => incompleteAnswerGuidance(topic, 'Find the difference in inches.', answer, family)
      for (const draft of ['- / 8', '−/8', '(-)/(8)', '-(())/(8)', '-\\frac{\\placeholder{}}{8}', '3/', '4/−', '/8', '(3)/(())', '1 3/', '1(3)/(())', '1(())/(8)', '\\frac{\\placeholder{}}{8}', '1\\frac{3}{}']) {
        expect(guide(draft), topic + ' ' + draft).toBe('Finish the fraction. Put a number above and below the fraction bar.')
        expect(guide(draft, false)).toBeNull()
      }
      for (const answer of ['3/8', '4/8', '(3)/(8)', '7 / 4', '-1/2', '1 1/2', '3', '0', '1/0', '1/4:2, 3/4:1']) {
        expect(guide(answer), answer).toBeNull()
      }
    }
    expect(incompleteAnswerGuidance('frac.basics.equivalent', 'Write a fraction with denominator 8.', '- / 8', true)).toMatch(/denominator 8/)
    expect(incompleteAnswerGuidance('arith.add.single', '2 + 4', '6/', true)).toMatch(/whole number/)
  })

  it('asks for fraction notation before scoring either right or wrong decimals', async () => {
    const { incompleteAnswerGuidance } = await import('../lib/answerFormat')
    for (const topic of ['frac.basics.number_line', 'frac.basics.equivalent']) {
      const guide = (value: string, family = true) => incompleteAnswerGuidance(topic, 'What fraction names this point?', value, family)
      expect(guide('0.5')).toMatch(/fraction/)
      for (const value of ['.875', '0.7', '1', '(4)/(())', '1 1/2']) {
        expect(guide(value)).toBe(guide('0.5'))
        expect(guide(value, false)).toBeNull()
      }
      for (const value of ['1/2', '3/6', '2/6', '(3)/(6)', '\\frac{3}{6}']) expect(guide(value)).toBeNull()
    }
  })

  it('guides bare or trailing-slash equivalent-fraction inputs neutrally in ReviewHost without submitting and stays off when flag is 0', async () => {
    const { incompleteAnswerGuidance } = await import('../lib/answerFormat')
    const { toPlainAnswer } = await import('../components/math/plainAnswer')
    const qEq = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '4', false)).toBeNull()
    const g4 = incompleteAnswerGuidance('frac.basics.equivalent', qEq, '4', true)
    expect(g4).toBe('Write the full fraction with denominator 8. Fill in the top and bottom numbers. On one line, put / between them.')
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '3', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '4/', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '/8', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '/', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '$4$', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '\\(4\\)', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '(4)/()', true)).toBe(g4)
    // Real MathLive plain-text placeholder outputs after toPlainAnswer.
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(4)/(())'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(3)/(())'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(())/(8)'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(())/(())'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('()/(8)'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('()/()'), true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('()'), true)).toBe(g4)
    // Raw MathLive LaTeX placeholder forms.
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '\\frac{4}{\\placeholder{}}', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '\\frac{3}{\\placeholder{}}', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '\\frac{\\placeholder{}}{8}', true)).toBe(g4)
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '\\frac{\\placeholder{}}{\\placeholder{}}', true)).toBe(g4)
    // Complete fractions pass through to grading untouched.
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(4)/(8)'), true)).toBeNull()
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(3)/(8)'), true)).toBeNull()
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, toPlainAnswer('(2)/(4)'), true)).toBeNull()
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '4/8', true)).toBeNull()
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '3/8', true)).toBeNull()
    expect(incompleteAnswerGuidance('frac.basics.equivalent', qEq, '2/4', true)).toBeNull()

    // EU-01 whole-number fraction guard: equivalent and unequal fractions get identical
    // neutral whole-number guidance; plain numbers and arithmetic expressions pass through
    // to grading; flag-off stays untouched.
    const qMult = 'What is 21 × 2?'
    const qSub = 'What is 80,027 minus 14,924?'
    const wnGuide = incompleteAnswerGuidance('arith.mult.double', qMult, '84/2', true)
    expect(wnGuide).toBe('Write your answer as one whole number, not a fraction.')
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '83/2', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '(84)/(2)', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '\\frac{84}{2}', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '42\\frac{0}{1}', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '42 0/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.sub.zeros', qSub, '65103/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.sub.zeros', qSub, '65104/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '84/2', false)).toBeNull()
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '42', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.sub.zeros', qSub, '65,103', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.add.triple', 'What is 125 + 64?', '189.0', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.mult.double', qMult, '21 * 2', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.sub.zeros', qSub, '80027 - 14924', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.money.change', 'How much change?', '5/4', true)).toBe(
      'Write your answer as a whole number or decimal, not a fraction.',
    )
    expect(incompleteAnswerGuidance('arith.div.long', 'What is 13 divided by 5?', '13/5', true)).toBe(
      'Write your answer as a whole number or quotient and remainder using R, not a fraction.',
    )
    expect(incompleteAnswerGuidance('arith.div.long', 'What is 13 divided by 5?', '2 R 3', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.mult.double', 'Pick one:\nA) 42\nB) 44', '84/2', true)).toBeNull()

    // R1: mixed-format topics (arith.place.expanded KP 2/3 & stat.data.line_plot scaled bar graph).
    const qExpKP2 = 'Write 6,000 + 40 + 8 as a single whole number. (enter a number)'
    const qExpKP2Sib = 'Write 8,000 + 200 + 5 as a single whole number. (enter a number)'
    const qExpKP3 = 'Write this number in standard form using digits: forty-two thousand, three hundred eight. (enter a number)'
    const qExpKP1 = 'Write the nonzero place values of 4,305.'
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '6048/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '6049/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '(6048)/(1)', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '\\frac{6048}{1}', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '6048/1', false)).toBeNull()
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '6,048', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2, '6,049', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP2Sib, '8205/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP3, '42308/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP3, '42,308', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP1, '4000, 300, 5', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.place.expanded', qExpKP1, '4,000 + 300 + 5', true)).toBeNull()
    expect(incompleteAnswerGuidance('stat.data.line_plot', 'Scaled bar graph (each bar = 5 books): Room A has 3 bars. How many books?', '15/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('stat.data.line_plot', 'Line plot (ribbon lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1/2: X. How many ribbons measure at least 1/2 inch? (enter a number)', '6/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('stat.data.line_plot', 'Line plot (ribbon lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1/2: X. How many ribbons measure at least 1/2 inch? (enter a number)', '7/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('stat.data.line_plot', 'Line plot (ribbon lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1/2: X. How many ribbons measure at least 1/2 inch? (enter a number)', '6', true)).toBeNull()
    expect(incompleteAnswerGuidance('stat.data.line_plot', 'What is the difference between the longest and shortest ribbon on the line plot?', '3/4', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.dec.intro', 'How many hundredths equal 0.4? (enter a number)', '40/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.dec.intro', 'How many hundredths equal 0.4? (enter a number)', '41/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.dec.intro', 'How many tenths equal 0.40? (enter a number)', '4/1', true)).toBe(wnGuide)
    expect(incompleteAnswerGuidance('arith.dec.intro', 'How many hundredths equal 0.4? (enter a number)', '40', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.dec.intro', 'Write 0.4 as a fraction.', '4/10', true)).toBeNull()

    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'r-eq-guard',
      question: {
        concept_id: 'frac.basics.equivalent',
        concept_name: 'Equivalent fractions',
        question: qEq,
        is_review: true,
        attempt_id: 'a-eq-guard',
      },
    })
    vi.mocked(submitReviewAnswer).mockResolvedValue({
      done: true,
      result: { correct: true, feedback: 'Correct!', explanation: '1/2 = 4/8', xp: 1 },
      review_outcomes: [{ concept_id: 'frac.basics.equivalent', concept_name: 'Equivalent fractions', correct: true }],
    } as never)

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/i }))
    const field = await findAnswerField()
    typeAnswer(field, '\\frac{4}{\\placeholder{}}')
    fireEvent.click(screen.getByRole('button', { name: /Check/i }))
    expect(await screen.findByRole('alert')).toHaveTextContent(g4!)
    expect(submitReviewAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '\\frac{3}{\\placeholder{}}')
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Check/i }))
    expect(await screen.findByRole('alert')).toHaveTextContent(g4!)
    expect(submitReviewAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '4/8')
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Check/i }))
    await waitFor(() => expect(submitReviewAnswer).toHaveBeenCalledTimes(1))
  })
})
