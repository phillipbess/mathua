import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import TimedQuizHost from '../app/timed-quiz/TimedQuizHost'
import { getTimedQuiz, skipTimedQuizItem, startTimedQuizSession, submitTimedQuizAnswer, type TimedQuizSessionRes } from '../lib/api'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getTimedQuiz: vi.fn(),
    startTimedQuizSession: vi.fn(),
    submitTimedQuizAnswer: vi.fn(),
    skipTimedQuizItem: vi.fn(),
    finalizeTimedQuiz: vi.fn(),
    getTimedQuizResult: vi.fn(),
  }
})

vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('../components/KatexContent', () => ({
  default: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}))

const summary = {
  eligible_xp: 150,
  gate_xp: 150,
  due: true,
  server_now: Date.now(),
} as Awaited<ReturnType<typeof getTimedQuiz>>

const session = {
  run_id: 'run-1',
  status: 'active',
  started_at: Date.now(),
  deadline_at: Date.now() + 10 * 60 * 1000,
  server_now: Date.now(),
  duration_seconds: 600,
  questions_total: 1,
  closed_book: true,
  items: [
    {
      id: 'run-1:0',
      item_id: 'run-1:0',
      concept_id: 'a',
      concept_name: 'Concept A',
      position: 0,
      question: '2 + 2',
      grading_type: 'numeric',
      answer_hint: 'A number',
      answer_input_mode: 'numeric' as const,
      served_at: Date.now(),
      status: 'served',
    },
  ],
} as Awaited<ReturnType<typeof startTimedQuizSession>>

const result = {
  run_id: 'run-1',
  status: 'completed',
  started_at: Date.now() - 60_000,
  deadline_at: Date.now() + 540_000,
  completed_at: Date.now(),
  question_count: 1,
  correct_count: 1,
  unanswered_count: 0,
  xp_earned: 5,
  score_percent: 100,
  items: [
    {
      item_id: 'run-1:0',
      concept_id: 'a',
      concept_name: 'Concept A',
      position: 0,
      question: '2 + 2',
      expected_answer: '4',
      answer: '4',
      correct: true,
      status: 'answered',
      explanation: 'Two plus two is four.',
      xp_earned: 5,
      elapsed_seconds: 4,
    },
  ],
  remediation: [],
}

describe('TimedQuizHost', () => {
  afterEach(() => {
    vi.unstubAllEnvs()
  })

  beforeEach(() => {
    window.localStorage.removeItem('mathua_timed_quiz_phone_keypad')
    vi.mocked(submitTimedQuizAnswer).mockReset()
    vi.mocked(skipTimedQuizItem).mockReset()
    vi.mocked(getTimedQuiz).mockResolvedValue(summary)
    vi.mocked(startTimedQuizSession).mockResolvedValue(session)
    vi.mocked(submitTimedQuizAnswer).mockResolvedValue({
      run_id: 'run-1',
      item_id: 'run-1:0',
      correct: true,
      feedback: 'Correct',
      explanation: 'Two plus two is four.',
      xp: 5,
      completed: true,
      result,
    })
  })

  it('keeps timed choices visible on a fraction topic through a retry and the result', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const base = session as TimedQuizSessionRes
    const question = 'A plank is cut into 8 pieces of different sizes. You paint 4 of them. Does counting the pieces prove that 4/8 of the plank is painted?\n\nA) no\n\nB) yes'
    const item = { ...base.items[0]!, question, concept_id: 'frac.basics.concept', answer_hint: 'Write a fraction.' }
    vi.mocked(startTimedQuizSession).mockResolvedValue({ ...base, items: [item] })
    vi.mocked(submitTimedQuizAnswer).mockResolvedValue({
      run_id: 'run-1', item_id: item.item_id, completed: true, correct: true, feedback: 'Correct', xp: 5,
      result: { ...result, items: [{ ...result.items[0]!, question, concept_id: item.concept_id,
        answer: 'A', expected_answer: 'no', explanation: 'The pieces are unequal.' }] },
    })
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    const no = await screen.findByRole('button', { name: /^A\s*no$/ })
    expect(screen.getByRole('button', { name: /^B\s*yes$/ })).toBeEnabled()
    expect(screen.getByText('Tap an option or type its letter.')).toBeVisible()
    expect(screen.queryByText(/Write a fraction/)).toBeNull()
    const input = screen.getByLabelText('Your answer')
    expect(input).toHaveAttribute('inputmode', 'text')
    fireEvent.change(input, { target: { value: '4/8' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Choose A or B.')
    fireEvent.click(no)
    expect(input).toHaveValue('A')
    expect(screen.queryByRole('alert')).toBeNull()
    expect(submitTimedQuizAnswer).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('The pieces are unequal.')).toBeVisible()
    expect(screen.getByRole('button', { name: /^A\s*no$/ })).toBeDisabled()
    expect(screen.getByRole('button', { name: /^B\s*yes$/ })).toBeDisabled()
    expect(submitTimedQuizAnswer).toHaveBeenCalledTimes(1)
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith('run-1', item.item_id, 'A', expect.any(Number), expect.any(String), false)
  })

  it('keeps the original timed positions across a resume and a skip', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const base = session as TimedQuizSessionRes
    vi.mocked(getTimedQuiz).mockResolvedValue({ ...summary, active: { ...result, status: 'active', question_count: 5 } })
    vi.mocked(startTimedQuizSession).mockResolvedValue({
      ...base,
      questions_total: 5,
      items: [2, 4].map(position => ({ ...base.items[0]!, position, id: 'r:' + position, item_id: 'r:' + position })),
    })
    vi.mocked(skipTimedQuizItem).mockResolvedValue({ run_id: 'run-1', item_id: 'r:2', completed: false })
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume timed quiz' }))
    expect(await screen.findByText('Timed question 3 of 5')).toBeDefined()
    fireEvent.click(screen.getByRole('button', { name: /^Skip/ }))
    expect(await screen.findByText('Timed question 5 of 5')).toBeDefined()
    expect(skipTimedQuizItem).toHaveBeenCalledWith('run-1', 'r:2')
    expect(submitTimedQuizAnswer).not.toHaveBeenCalled()
  })

  it('says the timed verdict once and keeps a real explanation', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const base = session as TimedQuizSessionRes
    vi.mocked(startTimedQuizSession).mockResolvedValue({
      ...base,
      questions_total: 3,
      items: [1, 2].map(position => ({ ...base.items[0]!, position, id: 'r:' + position, item_id: 'r:' + position })),
    })
    const miss = { run_id: 'run-1', correct: false, feedback: 'Incorrect', xp: 0, completed: false }
    vi.mocked(submitTimedQuizAnswer)
      .mockResolvedValueOnce({ ...miss, item_id: 'r:1', explanation: 'Incorrect' })
      .mockResolvedValueOnce({ ...miss, item_id: 'r:2', explanation: 'Incorrect. Count both groups.' })
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    for (const pos of [2, 3]) {
      const field = await findAnswerField('math')
      typeAnswer(field, '5')
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      if (pos === 2) {
        const next = await screen.findByRole('button', { name: 'Next question' })
        expect(screen.getAllByText(/^incorrect$/i)).toHaveLength(1)
        fireEvent.click(next)
      } else {
        expect(await screen.findByText('Incorrect. Count both groups.')).toBeDefined()
      }
    }
  })

  it('starts a due timed quiz and shows the persisted result', async () => {
    render(<TimedQuizHost />)
    const start = await screen.findByRole('button', { name: 'Start timed quiz' })
    fireEvent.click(start)

    typeAnswer(await findAnswerField(), '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    await waitFor(() => expect(screen.getByText('100% correct')).toBeDefined())
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith(
      'run-1',
      'run-1:0',
      '4',
      expect.any(Number),
      expect.any(String),
      false,
    )
    expect(screen.getByText('Two plus two is four.')).toBeDefined()
  })

  it('uses the math editor, whose keypad carries the symbol keys', async () => {
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    const field = await findAnswerField('math')
    expect(field.tagName.toLowerCase()).toBe('math-field')
  })

  it('lets the learner switch to the phone keypad and back', async () => {
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    await findAnswerField('math')

    fireEvent.click(screen.getByRole('button', { name: 'Use phone keypad' }))
    const phoneInput = await screen.findByLabelText('Your answer')
    expect(phoneInput.tagName.toLowerCase()).toBe('input')
    expect(phoneInput).toHaveAttribute('inputmode', 'numeric')
    expect(window.localStorage.getItem('mathua_timed_quiz_phone_keypad')).toBe('1')

    fireEvent.click(screen.getByRole('button', { name: 'Use math keypad' }))
    const mathField = await findAnswerField('math')
    expect(mathField.tagName.toLowerCase()).toBe('math-field')
    expect(window.localStorage.getItem('mathua_timed_quiz_phone_keypad')).toBe('0')
  })

  it('restores a remembered phone-keypad choice', async () => {
    window.localStorage.setItem('mathua_timed_quiz_phone_keypad', '1')
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    await waitFor(() => {
      const field = screen.getByLabelText('Your answer')
      expect(field.tagName.toLowerCase()).toBe('input')
      expect(field).toHaveAttribute('inputmode', 'numeric')
    })
  })

  it('does not offer a start button when the gate is not due', async () => {
    vi.mocked(getTimedQuiz).mockResolvedValue({ ...summary, eligible_xp: 20, due: false })
    render(<TimedQuizHost />)
    await screen.findByText(/Earn 130 more eligible XP/)
    expect(screen.queryByRole('button', { name: 'Start timed quiz' })).toBeNull()
  })

  it('keeps unfinished remainders ungraded on timed quizzes even with a stale numeric hint', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '1')
    const base = session as TimedQuizSessionRes
    vi.mocked(startTimedQuizSession).mockResolvedValueOnce({
      ...base,
      items: [{
        ...base.items[0]!,
        concept_id: 'arith.div.long',
        question: 'Divide 4,518 by 7. Write the quotient and remainder using the letter R.',
        answer_input_mode: 'numeric',
        answer_hint: 'Enter a number.',
      }],
    })
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    const field = await screen.findByLabelText('Your answer')
    expect(field).toHaveAttribute('inputmode', 'text')
    for (const value of ['645 R', '644 r', 'R 3']) {
      fireEvent.change(field, { target: { value } })
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      expect(await screen.findByRole('alert')).toHaveTextContent('Finish both parts.')
      expect(submitTimedQuizAnswer).not.toHaveBeenCalled()
    }
    fireEvent.change(field, { target: { value: '645 R 3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(submitTimedQuizAnswer).toHaveBeenCalledTimes(1))
  })

  it('guards incomplete equivalent-fraction answers in Grade 4 across math and phone inputs without submitting', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '1')
    const eqPrompt = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    const baseSession = session as TimedQuizSessionRes
    const eqSession: TimedQuizSessionRes = {
      ...baseSession,
      questions_total: 2,
      items: [
        {
          ...baseSession.items[0]!,
          id: 'run-eq:0',
          item_id: 'run-eq:0',
          concept_id: 'frac.basics.equivalent',
          concept_name: 'Equivalent fractions',
          question: eqPrompt,
        },
        {
          ...baseSession.items[0]!,
          id: 'run-eq:1',
          item_id: 'run-eq:1',
          position: 1,
          concept_id: 'arith.add.single',
          concept_name: 'Addition',
          question: '5 + 3',
        },
      ],
    }
    vi.mocked(startTimedQuizSession).mockResolvedValue(eqSession)
    vi.mocked(skipTimedQuizItem).mockResolvedValue({
      run_id: 'run-1',
      item_id: 'run-eq:0',
      completed: false,
    } as Awaited<ReturnType<typeof skipTimedQuizItem>>)

    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))

    // MathLive field: 4, 3 and placeholder fractions all get identical neutral guidance and zero submits.
    const mathField = await findAnswerField('math')
    const expectedGuidance = 'Write the full fraction with denominator 8. Fill in the top and bottom numbers. On one line, put / between them.'
    for (const draft of ['4', '3', '\\frac{4}{\\placeholder{}}', '\\frac{\\placeholder{}}{8}', '\\frac{\\placeholder{}}{\\placeholder{}}']) {
      typeAnswer(mathField, draft)
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      expect(await screen.findByRole('alert')).toHaveTextContent(expectedGuidance)
      expect(submitTimedQuizAnswer).not.toHaveBeenCalled()
    }

    // Phone keypad: 4 and 3 also stay local with zero submits.
    fireEvent.click(screen.getByRole('button', { name: 'Use phone keypad' }))
    const phoneInput = await screen.findByLabelText('Your answer')
    expect(phoneInput).toHaveValue('/')
    expect(submitTimedQuizAnswer).not.toHaveBeenCalled()
    fireEvent.change(phoneInput, { target: { value: '4' } })
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(expectedGuidance)
    fireEvent.change(phoneInput, { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(expectedGuidance)
    expect(submitTimedQuizAnswer).not.toHaveBeenCalled()

    // Skipping clears guidance on the next item.
    fireEvent.click(screen.getByRole('button', { name: 'Skip' }))
    await waitFor(() => expect(screen.getByText('5 + 3')).toBeDefined())
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('submits completed 4/8 once after neutral guidance on Grade 4 timed equivalent fractions', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '1')
    const eqPrompt = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    const baseSession = session as TimedQuizSessionRes
    const eqSession: TimedQuizSessionRes = {
      ...baseSession,
      items: [
        {
          ...baseSession.items[0]!,
          id: 'run-eq:0',
          item_id: 'run-eq:0',
          concept_id: 'frac.basics.equivalent',
          concept_name: 'Equivalent fractions',
          question: eqPrompt,
        },
      ],
    }
    vi.mocked(startTimedQuizSession).mockResolvedValue(eqSession)

    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    const field = await findAnswerField('math')
    typeAnswer(field, '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Write the full fraction with denominator 8')
    expect(submitTimedQuizAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '4/8')
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(submitTimedQuizAnswer).toHaveBeenCalledTimes(1))
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith(
      'run-1',
      'run-eq:0',
      '4/8',
      expect.any(Number),
      expect.any(String),
      false,
    )
  })

  it('still submits explicit dont-know when a bare equivalent-fraction draft is typed in Grade 4', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '1')
    const eqPrompt = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    const baseSession = session as TimedQuizSessionRes
    vi.mocked(startTimedQuizSession).mockResolvedValue({
      ...baseSession,
      items: [
        {
          ...baseSession.items[0]!,
          id: 'run-eq:0',
          item_id: 'run-eq:0',
          concept_id: 'frac.basics.equivalent',
          concept_name: 'Equivalent fractions',
          question: eqPrompt,
        },
      ],
    })

    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    typeAnswer(await findAnswerField('math'), '4')
    fireEvent.click(screen.getByRole('button', { name: "I don't know" }))
    await waitFor(() => expect(submitTimedQuizAnswer).toHaveBeenCalledTimes(1))
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith(
      'run-1',
      'run-eq:0',
      '',
      expect.any(Number),
      expect.any(String),
      true,
    )
  })

  it('keeps flag-off parity on timed equivalent fractions when Grade 4 is off', async () => {
    vi.stubEnv('MATHUA_GRADE4', '0')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '0')
    const eqPrompt = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    const baseSession = session as TimedQuizSessionRes
    vi.mocked(startTimedQuizSession).mockResolvedValue({
      ...baseSession,
      items: [
        {
          ...baseSession.items[0]!,
          id: 'run-eq:0',
          item_id: 'run-eq:0',
          concept_id: 'frac.basics.equivalent',
          concept_name: 'Equivalent fractions',
          question: eqPrompt,
        },
      ],
    })

    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    typeAnswer(await findAnswerField('math'), '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(submitTimedQuizAnswer).toHaveBeenCalledTimes(1))
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith(
      'run-1',
      'run-eq:0',
      '4',
      expect.any(Number),
      expect.any(String),
      false,
    )
  })
})
