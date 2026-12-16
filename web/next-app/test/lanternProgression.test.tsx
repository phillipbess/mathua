import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import LanternLesson from '../components/LanternLesson'
import QuizHost from '../app/goals/QuizHost'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import { checkLantern, startQuizSession, submitQuizAnswer } from '../lib/api'
import { authedFetch } from '../lib/auth'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
  }
})

vi.mock('../lib/auth', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...mod,
    authedFetch: vi.fn(),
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

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('Progression stretch step, quiz terminal CTA and parent decision view', () => {
  it('renders stretch cold start without leaks, sends revision on hint and answer and completes with server result', async () => {
    vi.mocked(checkLantern)
      .mockResolvedValueOnce({
        lantern: {
          step: 'stretch',
          rows: 6,
          width: 42,
          revision: 3,
          hint_shown: true,
          assisted: true,
          draft: '24',
          method: '6 times 40 first',
        },
      })
      .mockResolvedValueOnce({
        correct: true,
        lantern: {
          step: 'stretch-done',
          rows: 6,
          width: 42,
          revision: 4,
          result: '252',
          method: '6 times 40 first',
          assessment_href: '/goals?quiz=1&lesson=lantern',
          assessment_label: 'Check what you know',
        },
      })

    const { container } = render(
      <LanternLesson
        initial={{
          step: 'stretch',
          rows: 6,
          width: 42,
          revision: 2,
          reason: 'Internal selection reason must not leak',
        }}
      />,
    )

    expect(screen.getByRole('heading', { name: 'Your turn' })).toBeInTheDocument()
    const practiceTag = screen.getByText('Practice · Unscored')
    expect(practiceTag).toBeInTheDocument()
    expect(screen.getByText('6 rows of 42 lights. How many lights altogether?')).toBeInTheDocument()
    expect(screen.queryByRole('img')).toBeNull()
    expect(container.textContent).not.toMatch(/252|240|40 and 2|Internal selection reason/i)

    const input = screen.getByRole('textbox', { name: 'Total lights' })
    expect(practiceTag.compareDocumentPosition(input) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    const methodInput = screen.getByLabelText(/How did you work it out/i)
    fireEvent.change(input, { target: { value: '24' } })
    fireEvent.change(methodInput, { target: { value: '6 times 40 first' } })

    // Explicit hint sends revision and reveals non-leaking split hint.
    fireEvent.click(screen.getByRole('button', { name: 'Need a hint?' }))
    expect(
      await screen.findByText('You can split 42 into 40 and 2, count each part across all 6 rows and add the two parts.'),
    ).toBeInTheDocument()
    expect(checkLantern).toHaveBeenNthCalledWith(1, 'stretch', '', {
      action: 'hint',
      draft: '24',
      method: '6 times 40 first',
      revision: 2,
    })
    expect(container.textContent).not.toMatch(/252|240/i)

    // Submit sends updated revision and renders server result on stretch-done.
    fireEvent.change(input, { target: { value: '252' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByText('252 lights. You finished this practice wall (unscored).')).toBeInTheDocument()
    expect(screen.getByText('Your method was saved.')).toBeInTheDocument()
    expect(checkLantern).toHaveBeenNthCalledWith(2, 'stretch', '252', {
      method: '6 times 40 first',
      revision: 3,
    })
    expect(screen.getByRole('link', { name: 'Check what you know' })).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('supports held-out width and different row count and binds local reload edits to rows and width', () => {
    localStorage.setItem('mathua_guest_id', 'guest-p1')

    const { container, unmount } = render(
      <LanternLesson
        initial={{
          step: 'stretch',
          rows: 7,
          width: 38,
          revision: 4,
          hint_shown: true,
        }}
      />,
    )

    expect(screen.getByText('7 rows of 38 lights. How many lights altogether?')).toBeInTheDocument()
    expect(
      screen.getByText('You can split 38 into 30 and 8, count each part across all 7 rows and add the two parts.'),
    ).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/266|210|56/)

    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '26' } })
    fireEvent.change(screen.getByLabelText(/How did you work it out/i), { target: { value: '7 thirties then 7 eights' } })
    unmount()

    // Reloading the exact same stretch dimensions restores pending local edits.
    const sameReload = render(
      <LanternLesson initial={{ step: 'stretch', rows: 7, width: 38, revision: 4 }} />,
    )
    expect(screen.getByRole('textbox', { name: 'Total lights' })).toHaveValue('26')
    expect(screen.getByLabelText(/How did you work it out/i)).toHaveValue('7 thirties then 7 eights')
    sameReload.unmount()

    // Reloading a different row count and width does NOT restore 7 x 38 edits.
    render(<LanternLesson initial={{ step: 'stretch', rows: 5, width: 43, revision: 4 }} />)
    expect(screen.getByText('5 rows of 43 lights. How many lights altogether?')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Total lights' })).toHaveValue('')
    expect(screen.getByLabelText(/How did you work it out/i)).toHaveValue('')
  })

  it('uses server-confirmed routine terminal CTA only for /learn?concept=arith.mult.double, clears on restart and fits narrow practice button', async () => {
    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 's-cta-1',
        concept_id: 'arith.mult.double',
        concept_name: 'Multiplication',
        question: '25 × 6',
        grading_type: 'numeric',
        done: false,
        grade4: true,
        closed_book: true,
        questions_total: 1,
      })
      .mockResolvedValueOnce({
        session_id: 's-cta-2',
        concept_id: 'arith.mult.double',
        concept_name: 'Multiplication',
        question: '25 × 6',
        grading_type: 'numeric',
        done: false,
        grade4: true,
        closed_book: true,
        questions_total: 1,
      })

    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: true,
        correct: true,
        feedback: 'Correct!',
        xp: 5,
        retake_available: false,
        next_href: '/learn?concept=arith.mult.double',
        next_label: 'Try a new wall',
      })
      .mockResolvedValueOnce({
        done: false,
        practice: { rows: 6, columns: 25, draft: '', model: true },
      })

    // 1. Server-confirmed /learn?concept=arith.mult.double CTA replaces Keep learning.
    const first = render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '150' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue →' }))

    const cta = await screen.findByRole('link', { name: 'Try a new wall' }, { timeout: 3000 })
    expect(cta).toHaveAttribute('href', '/learn?concept=arith.mult.double')
    expect(screen.queryByRole('link', { name: 'Keep learning →' })).toBeNull()
    first.unmount()

    // 2. Unapproved next_href is ignored (default Keep learning -> /learn stays) and model button fits narrow width.
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 's-cta-3',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiplication',
      question: '25 × 6',
      grading_type: 'numeric',
      done: false,
      grade4: true,
      closed_book: true,
      questions_total: 1,
    })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      done: true,
      correct: true,
      feedback: 'Correct!',
      xp: 5,
      retake_available: false,
      next_href: '/domains',
      next_label: 'Ignored route',
    })

    const second = render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    fireEvent.click(await screen.findByRole('button', { name: /show a clue/i }))
    const contBtn = await screen.findByRole('button', { name: /^Continue without scoring/i })
    expect(contBtn.className).toContain('min-h-12')
    expect(contBtn.className).toContain('w-full')
    second.unmount()

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '150' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue →' }))

    const fallback = await screen.findByRole('link', { name: 'Keep learning →' }, { timeout: 3000 })
    expect(fallback).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: 'Ignored route' })).toBeNull()
  })

  it('renders authorized parent Why this task decision inside disclosure without duplicating prior answers, shows requested clue status and clears on collapse and error', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            dimensions: [
              { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: '6 × 25 = ?', first: '150' },
            ],
            decision: {
              reason: 'Independent 6 × 25 and all tens and ones facts were secure, so tens increased to 6 × 42.',
              question: '6 rows of 42 lights. How many lights altogether?',
              assisted: false,
              first: '150',
            },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      )
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            dimensions: [
              { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 1, corrections: 0 },
            ],
            decision: {
              reason: 'Asked for a clue before answering, so an equivalent item was assigned.',
              question: '6 × 27 = ?',
              assisted: true,
              first: '   ',
            },
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      )
      .mockResolvedValueOnce(new Response('forbidden', { status: 403 }))

    render(<LessonEvidence student="student-42" />)

    // Closed by default: nothing shown.
    expect(screen.queryByText('Why this task')).toBeNull()

    // 1. Open with independent decision: next question is shown without duplicating First response in Why this task.
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    const whyHeading = await screen.findByRole('heading', { name: 'Why this task' })
    const whyCard = whyHeading.parentElement!
    expect(whyCard).toHaveTextContent(/tens increased to 6 × 42/i)
    expect(whyCard).toHaveTextContent('Next question')
    expect(whyCard).toHaveTextContent('6 rows of 42 lights. How many lights altogether?')
    expect(whyCard.textContent).not.toMatch(/First response/i)
    // Original question and response stay paired in Latest assessment results.
    const calcCard = screen.getByRole('heading', { name: 'Calculation · Demonstrated' }).parentElement!
    expect(calcCard).toHaveTextContent('6 × 25 = ?')
    expect(calcCard).toHaveTextContent('First response · 150')

    // Collapse clears the decision.
    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    expect(screen.queryByText('Why this task')).toBeNull()

    // 2. Open with assisted attempt: shows requested clue status and next question with no First response.
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    const assistedCard = (await screen.findByRole('heading', { name: 'Why this task' })).parentElement!
    expect(assistedCard).toHaveTextContent('Requested a clue on the previous item (unscored practice).')
    expect(assistedCard).toHaveTextContent('Next question')
    expect(assistedCard).toHaveTextContent('6 × 27 = ?')
    expect(screen.queryByText(/First response/i)).toBeNull()

    // Collapse then reopen into an error: error clears decision and shows alert.
    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(/Could not open this private record/i))
    expect(screen.queryByText('Why this task')).toBeNull()
  })
})
