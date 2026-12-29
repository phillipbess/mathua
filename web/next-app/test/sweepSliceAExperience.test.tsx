import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'

const startReviewSession = vi.fn()
const submitReviewAnswer = vi.fn()
const startQuizSession = vi.fn()
const submitQuizAnswer = vi.fn()

vi.mock('../lib/api', async importOriginal => {
  const actual = await importOriginal<typeof import('../lib/api')>()
  return {
    ...actual,
    startReviewSession: (...args: unknown[]) => startReviewSession(...args),
    submitReviewAnswer: (...args: unknown[]) => submitReviewAnswer(...args),
    startQuizSession: (...args: unknown[]) => startQuizSession(...args),
    submitQuizAnswer: (...args: unknown[]) => submitQuizAnswer(...args),
  }
})

vi.mock('../components/nightfall/useResumeFromHome', () => ({
  useResumeFromHome: () => {},
}))

import ReviewHost from '../app/review/ReviewHost'
import QuizHost from '../app/goals/QuizHost'
import { formatForGradingType } from '../lib/answerFormat'

const isFamily = process.env.MATHUA_GRADE4 === '1'

describe('Sweep Slice A learner experience across ReviewHost and QuizHost', () => {
  beforeEach(() => {
    startReviewSession.mockReset()
    submitReviewAnswer.mockReset()
    startQuizSession.mockReset()
    submitQuizAnswer.mockReset()
  })

  afterEach(() => {
    localStorage.clear()
    vi.restoreAllMocks()
  })

  it('uses server answer_input_mode and answer_hint in ReviewHost (arith.factor.find text keypad, not numeric)', async () => {
    startReviewSession.mockResolvedValue({
      student_id: 's1',
      session_id: 'rev-1',
      question: {
        concept_id: 'arith.factor.find',
        concept_name: 'Finding Factors',
        question: 'List all factors of 6, separated by commas.',
        is_review: true,
        attempt_id: 'att-1',
        grading_type: 'numeric',
        answer_hint: 'Numbers separated by commas',
        answer_input_mode: 'text',
      },
    })
    submitReviewAnswer.mockResolvedValue({
      result: { correct: true, feedback: 'Correct!', explanation: 'Factors of 6 are 1, 2, 3, 6.' },
      next_question: null,
      done: true,
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /start review|begin/i }))

    const input = await screen.findByLabelText(/answer/i)
    expect(input.getAttribute('inputmode')).not.toBe('numeric')
    expect(screen.queryByText('Enter one whole number.')).toBeNull()
    expect(screen.getByText('Numbers separated by commas')).toBeTruthy()
    if (isFamily) {
      expect(screen.queryByRole('button', { name: /read aloud/i })).toBeNull()
      act(() => {
        setNightfallReadAloudEnabled(true)
      })
      expect(await screen.findByRole('button', { name: /read aloud/i })).toBeTruthy()
      act(() => {
        setNightfallReadAloudEnabled(false)
      })
      expect(screen.queryByRole('button', { name: /scratch/i })).toBeNull()
      expect(formatForGradingType('numeric').hint).not.toContain('e.g.')
      expect(formatForGradingType('tuple').hint).not.toContain('e.g.')
    }
  })

  it('uses native numeric keypad for arith.money.change in family mode without fraction example hint', async () => {
    startReviewSession.mockResolvedValue({
      student_id: 's1',
      session_id: 'rev-money',
      question: {
        concept_id: 'arith.money.change',
        concept_name: 'Making Change',
        question: 'A notebook costs $3. You pay with a $5 bill. How many dollars in change do you get?',
        is_review: true,
        attempt_id: 'att-m1',
        grading_type: 'numeric',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric',
      },
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /start review|begin/i }))

    const input = await screen.findByLabelText(/answer/i)
    if (isFamily) {
      expect(input.getAttribute('inputmode')).toBe('numeric')
      expect(screen.getByText('Enter one whole number.')).toBeTruthy()
    }
    expect(screen.queryByText(/4 1\/10/)).toBeNull()
  })

  it('locks ChoiceOptions after verdict in ReviewHost and renders < / > buttons on frac.ops.compare in family mode', async () => {
    startReviewSession.mockResolvedValue({
      student_id: 's1',
      session_id: 'rev-2',
      question: {
        concept_id: 'arith.factor.even_odd',
        concept_name: 'Even and Odd',
        question: 'Is 14 even or odd?\n\nA) Even\n\nB) Odd',
        is_review: true,
        attempt_id: 'att-2',
        grading_type: 'multiple_choice',
      },
    })
    submitReviewAnswer.mockResolvedValue({
      result: { correct: true, feedback: 'Correct!', explanation: '14 pairs evenly.' },
      next_question: {
        concept_id: 'frac.ops.compare',
        concept_name: 'Compare Fractions',
        question: 'Compare 3/4 and 2/5 using < or >.',
        is_review: true,
        attempt_id: 'att-3',
        grading_type: 'comparison',
      },
      done: false,
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /start review|begin/i }))
    const optA = await screen.findByRole('button', { name: /even/i })
    if (isFamily) {
      expect(optA.className).toContain('text-[#132343]')
      expect(optA.className).not.toContain('text-mathua-primary')
    }
    fireEvent.click(optA)
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))

    await waitFor(() => {
      expect((screen.getByRole('button', { name: /even/i }) as HTMLButtonElement).disabled).toBe(true)
      expect((screen.getByRole('button', { name: /odd/i }) as HTMLButtonElement).disabled).toBe(true)
    })

    const nextBtn = screen.getByRole('button', { name: /next/i })
    if (isFamily) {
      expect(nextBtn.parentElement?.className || '').toContain('nextWrap')
    }
    fireEvent.click(nextBtn)
    await screen.findByText(/Compare 3\/4 and 2\/5/i)
    if (isFamily) {
      expect(screen.getByTestId('review-compare-buttons')).toBeTruthy()
      expect(screen.getByText('Tap < or > or type the symbol.')).toBeTruthy()
    }
  })

  it('holds final verdict behind Continue in QuizHost under family mode and locks ChoiceOptions post-verdict', async () => {
    startQuizSession.mockResolvedValue({
      session_id: 'q-1',
      concept_id: 'arith.factor.even_odd',
      concept_name: 'Even and Odd',
      question: 'Is 19 even or odd?\n\nA) Even\n\nB) Odd',
      grading_type: 'multiple_choice',
      closed_book: true,
      questions_total: 1,
      grade4: isFamily,
      done: false,
    })
    submitQuizAnswer.mockResolvedValue({
      correct: true,
      feedback: 'Correct!',
      done: true,
    })

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start/i }))
    const optB = await screen.findByRole('button', { name: /odd/i })
    if (isFamily) {
      expect(optB.className).toContain('text-[#132343]')
      expect(optB.className).not.toContain('text-mathua-primary')
    }
    fireEvent.click(optB)
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))

    await waitFor(() => {
      expect((screen.getByRole('button', { name: /even/i }) as HTMLButtonElement).disabled).toBe(true)
      expect((screen.getByRole('button', { name: /odd/i }) as HTMLButtonElement).disabled).toBe(true)
    })

    if (isFamily) {
      const contBtn = await screen.findByRole('button', { name: /continue/i })
      expect(contBtn).toBeTruthy()
      fireEvent.click(contBtn)
      expect(await screen.findByText(/check complete/i)).toBeTruthy()
    }
  })

  it('renders both tenths (2.3) and hundredths (2.28) decimal number lines in ReviewHost and QuizHost without revealing answers before grading', async () => {
    if (!isFamily) return

    const cases = [
      {
        q: 'A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 3 past 2?',
        hidden: '2.3',
        ariaPart: 'at tick 3 past 2',
      },
      {
        q: 'A number line from 2.2 to 2.3 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 2.2?',
        hidden: '2.28',
        ariaPart: '8 steps past 2.2',
      },
    ]

    for (const tc of cases) {
      startReviewSession.mockResolvedValueOnce({
        student_id: 's1',
        session_id: 'r-dec',
        question: {
          concept_id: 'arith.dec.intro',
          concept_name: 'Tenths and hundredths decimals',
          question: tc.q,
          grading_type: 'numeric',
          answer_hint: 'Enter a decimal.',
          answer_input_mode: 'decimal',
          is_review: true,
          attempt_id: 'a-dec',
        },
      })
      const rView = render(<ReviewHost />)
      fireEvent.click(screen.getByRole('button', { name: /start review/i }))
      const revNl = await screen.findByTestId('slice2-decimal-number-line')
      expect(revNl.textContent).not.toContain(tc.hidden)
      const revAria = revNl.querySelector('svg')?.getAttribute('aria-label') || ''
      expect(revAria).toContain(tc.ariaPart)
      expect(revAria).not.toContain(tc.hidden)
      rView.unmount()

      startQuizSession.mockResolvedValueOnce({
        session_id: 'q-dec',
        concept_id: 'arith.dec.intro',
        concept_name: 'Tenths and hundredths decimals',
        question: tc.q,
        grading_type: 'numeric',
        answer_hint: 'Enter a decimal.',
        answer_input_mode: 'decimal',
        closed_book: true,
        questions_total: 1,
        grade4: true,
        done: false,
      })
      const qView = render(<QuizHost />)
      fireEvent.click(screen.getByRole('button', { name: /start/i }))
      const quizNl = await screen.findByTestId('slice2-decimal-number-line')
      expect(quizNl.textContent).not.toContain(tc.hidden)
      const quizAria = quizNl.querySelector('svg')?.getAttribute('aria-label') || ''
      expect(quizAria).toContain(tc.ariaPart)
      expect(quizAria).not.toContain(tc.hidden)
      qView.unmount()
    }
  })
})
