import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import FractionPracticeVisual, { parseComparePrompt } from '../components/grade4/FractionPracticeVisual'
import Slice2PracticeVisual, { parseLinePlotPrompt, parseScaledBarGraphPrompt, isSlice2InteractiveSubmission } from '../components/grade4/Slice2PracticeVisual'
import ReviewHost from '../app/review/ReviewHost'
import { startReviewSession, submitReviewAnswer } from '../lib/api'
import { parseChoices, stemWithoutChoices } from '../lib/choices'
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
})
