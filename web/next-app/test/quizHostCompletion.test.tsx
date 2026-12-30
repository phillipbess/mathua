import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import QuizHost from '../app/goals/QuizHost'
import { startQuizSession, submitQuizAnswer } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
  }
})

vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }))

vi.mock('../components/KatexContent', () => ({
  default: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}))

vi.mock('../components/math/MathInput', () => ({
  MathAnswerInput: ({
    value,
    onChange,
  }: {
    value?: string
    onChange?: (value: string) => void
  }) => (
    <input
      aria-label="answer"
      value={value ?? ''}
      onChange={event => onChange?.(event.target.value)}
    />
  ),
}))

const start = {
  session_id: 's1',
  concept_id: 'a',
  concept_name: 'A',
  question: '2 + 3',
  grading_type: 'numeric',
  done: false,
  questions_total: 2,
  closed_book: true,
} as Awaited<ReturnType<typeof startQuizSession>>

const secondQuestion = {
  done: false,
  correct: true,
  feedback: 'Correct!',
  xp: 5,
  concept_id: 'b',
  concept_name: 'B',
  question: '3 + 4',
  grading_type: 'numeric',
  questions_total: 2,
} as Awaited<ReturnType<typeof submitQuizAnswer>>

function finalAnswer(retakeAvailable: boolean) {
  return {
    done: true,
    correct: true,
    feedback: 'Correct!',
    xp: 5,
    retake_available: retakeAvailable,
  } as Awaited<ReturnType<typeof submitQuizAnswer>>
}

async function finishQuiz(retakeAvailable: boolean) {
  vi.mocked(startQuizSession).mockResolvedValue(start)
  vi.mocked(submitQuizAnswer)
    .mockResolvedValueOnce(secondQuestion)
    .mockResolvedValueOnce(finalAnswer(retakeAvailable))

  render(<QuizHost />)
  fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))

  expect(await screen.findByText(/quiz question 1 of 2/i)).toBeTruthy()
  fireEvent.change(screen.getByLabelText('answer'), { target: { value: '5' } })
  fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
  const next = await screen.findByRole('button', { name: /next/i })
  fireEvent.click(next)

  expect(await screen.findByText(/quiz question 2 of 2/i)).toBeTruthy()
  fireEvent.change(screen.getByLabelText('answer'), { target: { value: '7' } })
  fireEvent.click(screen.getByRole('button', { name: /check answer/i }))

  expect(await screen.findByText(/quiz complete/i, {}, { timeout: 3000 })).toBeTruthy()
}

describe('QuizHost completion lifecycle', () => {
  const origGrade4 = process.env.MATHUA_GRADE4

  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(submitQuizAnswer).mockReset()
    process.env.MATHUA_GRADE4 = '0'
  })

  afterEach(() => {
    if (origGrade4 === undefined) delete process.env.MATHUA_GRADE4
    else process.env.MATHUA_GRADE4 = origGrade4
  })

  it('shows one verdict and distinguishes an empty ordinary family quiz from zero correct', async () => {
    process.env.MATHUA_GRADE4 = '1'
    vi.mocked(startQuizSession).mockResolvedValue({
      ...start, grade4: true, concept_id: 'arith.add.single', concept_name: 'Single-digit addition',
    })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce(secondQuestion)
    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    expect(await screen.findByText(/quiz question 1 of 2/i)).toBeTruthy()
    expect(screen.queryByText('0/0 correct')).toBeNull()
    expect(screen.getByText('No answers scored yet')).toBeTruthy()
    fireEvent.change(screen.getByLabelText('answer'), { target: { value: '5' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    expect(await screen.findByText('1/1 correct')).toBeTruthy()
    expect(screen.queryByText('No answers scored yet')).toBeNull()
    expect(screen.getAllByText(/^(?:✓\s*)?correct[.!]?$/i)).toHaveLength(1)
    expect(screen.getByTestId('quiz-encouragement')).toBeTruthy()
    expect(submitQuizAnswer).toHaveBeenCalledTimes(1)
  })

  it('does not offer a retake when the server says the gate is spent', async () => {
    await finishQuiz(false)

    expect(screen.getByText(/XP awarded for each correct answer/i)).toBeTruthy()
    expect(screen.queryByText(/more for faster answers/i)).toBeNull()
    expect(screen.getByText(/keep learning to earn your next mastery check/i)).toBeTruthy()
    expect(screen.queryByText(/a retake is available now/i)).toBeNull()
    expect(screen.queryByRole('button', { name: /retake quiz/i })).toBeNull()
    expect(screen.queryByText(/retake anytime/i)).toBeNull()

    const learn = screen.getByText('Keep learning →').closest('a')
    expect(learn?.getAttribute('href')).toBe('/learn')

    const history = screen.getByText(/every question you've answered/i).closest('a')
    expect(history?.getAttribute('href')).toBe('/history')
  })

  it('offers a retake only when the server says it is available', async () => {
    await finishQuiz(true)

    expect(screen.getByText(/a retake is available now/i)).toBeTruthy()
    expect(screen.queryByText(/keep learning to earn your next mastery check/i)).toBeNull()

    const retake = screen.getByRole('button', { name: /retake quiz/i })
    fireEvent.click(retake)

    await waitFor(() => expect(startQuizSession).toHaveBeenCalledTimes(2))
    expect(await screen.findByText(/quiz question 1 of 2/i)).toBeTruthy()
  })
})

it('keeps the assisted wall outside the score and replaces it in the same slot', async () => {
  vi.mocked(startQuizSession).mockResolvedValue({
    ...start, grade4: true, concept_id: 'arith.mult.double', question: '25 × 6',
  })
  vi.mocked(submitQuizAnswer)
    .mockResolvedValueOnce({ done: false, practice: { rows: 6, columns: 25, draft: '', model: false } })
    .mockResolvedValueOnce({ done: false, practice_correct: true, solution: '150', replacement: '27 × 6' })
  render(<QuizHost />)
  fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
  fireEvent.click(await screen.findByRole('button', { name: /show a clue/i }))
  const wall = await screen.findByRole('img', { name: /6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds/i })
  expect(wall.querySelectorAll('circle')).toHaveLength(120)
  expect(wall.querySelectorAll('path')).toHaveLength(30)
  expect(screen.queryByText('Closed book')).toBeNull()
  expect(screen.queryByRole('button', { name: /i don't know/i })).toBeNull()
  const label = screen.getByText('Total lights')
  expect(label.className).not.toContain('sr-only')
  fireEvent.change(screen.getByLabelText('answer'), { target: { value: '150' } })
  fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
  expect(await screen.findByText('27 × 6')).toBeTruthy()
  expect(screen.getByText('Closed book')).toBeTruthy()
  expect(screen.getByText('No answers scored yet')).toBeTruthy()
  expect(screen.getByText(/quiz question 1 of 2/i)).toBeTruthy()
  expect(screen.queryByRole('img')).toBeNull()
})

it('guides bare equivalent-fraction numerator in QuizHost without submitting and clears guidance across edit and advance', async () => {
  const prev = process.env.MATHUA_GRADE4
  process.env.MATHUA_GRADE4 = '1'
  try {
    vi.clearAllMocks()
    vi.mocked(startQuizSession).mockResolvedValue({
      ...start,
      grade4: true,
      concept_id: 'frac.basics.equivalent',
      concept_name: 'Equivalent fractions',
      question: 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.',
    })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      ...secondQuestion,
      correct: false,
      feedback: 'No answer.',
      question: 'What is 4 + 3?',
    })

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start/i }))
    expect(await screen.findByText(/with denominator 8/i)).toBeTruthy()

    const field = screen.getByLabelText('answer')
    fireEvent.change(field, { target: { value: '4' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    expect(await screen.findByText('Write the full fraction with denominator 8. Fill in the top and bottom numbers. On one line, put / between them.')).toBeTruthy()
    expect(submitQuizAnswer).not.toHaveBeenCalled()

    // Clicking "I don't know" clears the stale incomplete-fraction guidance before submitting and advancing.
    fireEvent.click(screen.getByRole('button', { name: /i don't know/i }))
    await waitFor(() => expect(submitQuizAnswer).toHaveBeenCalledTimes(1))
    expect(screen.queryByText(/Write the full fraction/)).toBeNull()
  } finally {
    if (prev === undefined) delete process.env.MATHUA_GRADE4
    else process.env.MATHUA_GRADE4 = prev
  }
})
