import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent, waitFor } from '@testing-library/react'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import LanternCheck from '../app/goals/LanternCheck'
import ReviewHost from '../app/review/ReviewHost'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'
import {
  startReviewSession,
  submitQuizAnswer,
  submitReviewAnswer,
  type LanternCheckState,
} from '../lib/api'
import { authedFetch } from '../lib/auth'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    submitQuizAnswer: vi.fn(),
    saveQuizDraft: vi.fn(),
    startReviewSession: vi.fn(),
    submitReviewAnswer: vi.fn(),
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
  vi.unstubAllEnvs()
  vi.restoreAllMocks()
})

describe('LessonEvidence weekly summary and privacy', () => {
  it('renders component dimension, weekly counts, first vs retry, practice method and both prior quiz pass and newer delayed miss', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(
      Response.json({
        dimensions: [
          {
            dimension: 'component',
            status: 'demonstrated',
            attempts: 2,
            helped: 0,
            corrections: 0,
            question: '6 × 20 = ?',
            first: '120',
          },
          {
            dimension: 'calculation',
            status: 'demonstrated',
            attempts: 1,
            helped: 0,
            corrections: 0,
            question: '6 × 25 = ?',
            first: '150',
          },
        ],
        weekly: {
          independent: 4,
          correct: 3,
          helped: 1,
          corrections: 1,
          example: {
            question: '6 × 25 = ?',
            first: '125',
            correct: false,
            assisted: false,
            correction: '150',
            source: 'quiz',
            date: '2026-12-05',
          },
          method: 'Split 25 into 20 and 5 <script>alert(1)</script>',
          retention: {
            state: 'needs_check',
            summary: 'Two-digit multiplication missed on day 7 after an earlier pass; schedule a targeted follow-up.',
            latest: {
              question: '97 × 2 = ?',
              first: '184',
              correct: false,
              assisted: false,
              source: 'review',
              date: '2026-12-12',
            },
            next_due: '2026-12-13',
          },
          next: 'Confirm two-digit multiplication with one fresh independent item.',
          ask: 'How did you split 97 before multiplying by 2?',
          offline: 'Count rows of apples in two bags on paper before adding the parts.',
        },
      }),
    )

    const { container } = render(<LessonEvidence student="child-private-7" />)
    const trigger = screen.getByRole('button', { name: 'View lesson progress' })
    expect(trigger.className).toContain('min-h-11')
    fireEvent.click(trigger)

    expect(await screen.findByRole('heading', { name: 'This week' })).toBeInTheDocument()
    expect(screen.getByText('3 of 4 independent correct · 1 with a clue · 1 corrected')).toBeInTheDocument()
    expect(screen.getByText('Quiz · independent · 2026-12-05')).toBeInTheDocument()
    expect(screen.getByText('First response · 125 · Missed on first try')).toBeInTheDocument()
    expect(screen.getByText('Retry after first try · 150')).toBeInTheDocument()
    expect(screen.getByText(/Shared method \(practice\):/)).toBeInTheDocument()
    expect(screen.getByText(/Split 25 into 20 and 5 <script>alert\(1\)<\/script>/)).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()

    // Retention shows needs_check and newer delayed miss while preserving earlier demonstrated quiz dimension.
    expect(screen.getByText('Retention · Needs follow-up check')).toBeInTheDocument()
    expect(screen.getByText(/Two-digit multiplication missed on day 7/)).toBeInTheDocument()
    expect(screen.getByText('Delayed review · independent · 2026-12-12')).toBeInTheDocument()
    expect(screen.getByText('97 × 2 = ?')).toBeInTheDocument()
    expect(screen.getByText('First response · 184 · Missed on first try')).toBeInTheDocument()
    expect(screen.getByText('Next due · 2026-12-13')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Multiplying by tens · Demonstrated' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Calculation · Demonstrated' })).toBeInTheDocument()
    expect(screen.getByText('First response · 150')).toBeInTheDocument()

    expect(screen.getByText(/Confirm two-digit multiplication/)).toBeInTheDocument()
    expect(screen.getByText(/How did you split 97/)).toBeInTheDocument()
    expect(screen.getByText(/Count rows of apples/)).toBeInTheDocument()

    // Mobile-safe wrapping and privacy checks.
    const region = screen.getByRole('region', { name: 'Lantern lesson progress' })
    expect(region.className).toContain('break-words')
    expect(region.className).toContain('whitespace-normal')
    expect(region.className).toContain('min-w-0')
    expect(authedFetch).toHaveBeenCalledTimes(1)
    const [url, init] = vi.mocked(authedFetch).mock.calls[0]
    expect(String(url)).toBe('/api/admin/lantern/evidence')
    expect(String(url)).not.toContain('child-private-7')
    expect(init?.method).toBe('POST')
    expect(init?.body).toBe(JSON.stringify({ student_id: 'child-private-7' }))
    expect(localStorage.length).toBe(0)
  })

  it('distinguishes waiting, early and retained states and discloses practice-only records without implying a pass', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'component', status: 'unknown', attempts: 0, helped: 1, corrections: 1 },
          ],
          weekly: {
            independent: 0,
            correct: 0,
            helped: 1,
            corrections: 1,
            example: {
              question: '6 rows of 42 lights. How many lights altogether?',
              first: '252',
              correct: true,
              source: 'practice',
            },
            retention: {
              state: 'waiting',
              summary: 'Waiting for an independent check before scheduling delayed review.',
            },
            next: 'Try one independent check when ready.',
            ask: 'Which part felt easiest to split?',
            offline: 'Draw a 6 by 40 grid and a 6 by 2 strip.',
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '170' },
          ],
          weekly: {
            independent: 1,
            correct: 1,
            helped: 0,
            corrections: 0,
            retention: {
              state: 'waiting',
              summary: 'A delayed retention check is still pending.',
            },
            next: 'Wait for the one-week delayed check.',
            ask: 'How could you check 85 × 2 a second way?',
            offline: 'Double two-digit prices at the store.',
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '170' },
          ],
          weekly: {
            independent: 1,
            correct: 1,
            helped: 0,
            corrections: 0,
            retention: {
              state: 'early',
              summary: 'Checked on day 2 for multiplying two-digit numbers; too early to prove retention.',
              next_due: '2026-12-19',
            },
            next: 'Wait for the one-week delayed check.',
            ask: 'How could you check 85 × 2 a second way?',
            offline: 'Double two-digit prices at the store.',
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', attempts: 2, helped: 0, corrections: 0, first: '252' },
          ],
          weekly: {
            independent: 2,
            correct: 2,
            helped: 0,
            corrections: 0,
            retention: {
              state: 'retained',
              summary: 'Multiplying two-digit by one-digit numbers held steady on a fresh day-7 check.',
              next_due: '2027-01-12',
            },
            next: 'Keep occasional mixed review.',
            ask: 'What made the delayed problem feel familiar?',
            offline: 'Multiply card values by 6 during a card game.',
          },
        }),
      )

    render(<LessonEvidence student="child-states" />)

    // 1. Practice-only before any independent check must not claim a pending delayed check.
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByText('1 with a clue · 1 corrected')).toBeInTheDocument()
    expect(screen.queryByText(/0 of 0 independent/)).toBeNull()
    expect(screen.getByText('Only practice or guided work this week.')).toBeInTheDocument()
    expect(screen.getByText('Practice (unscored)')).toBeInTheDocument()
    expect(screen.getByText('Practice response · 252 (unscored)')).toBeInTheDocument()
    expect(screen.getByText('Practice or helped work only; not an independent pass yet.')).toBeInTheDocument()
    expect(screen.getByText('Retention · Not checked independently yet')).toBeInTheDocument()
    expect(screen.queryByText(/Waiting for delayed check/i)).toBeNull()
    expect(screen.queryByText(/Shared method/i)).toBeNull()
    expect(screen.queryByText(/Correct on first try/i)).toBeNull()

    // 2. Waiting for delayed check after a genuine independent pass.
    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByText('Retention · Waiting for delayed check')).toBeInTheDocument()
    expect(screen.getByText(/A delayed retention check is still pending/i)).toBeInTheDocument()

    // 3. Early check state.
    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByText('Retention · Early check only')).toBeInTheDocument()
    expect(screen.getByText(/too early to prove retention/i)).toBeInTheDocument()
    expect(screen.queryByText(/Retained on delayed check/i)).toBeNull()

    // 4. Retained state scoped to the checked skill.
    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByText('Retention · Retained on delayed check')).toBeInTheDocument()
    expect(screen.getByText(/held steady on a fresh day-7 check/i)).toBeInTheDocument()
    expect(screen.getByText('Next due · 2027-01-12')).toBeInTheDocument()
  })

  it('resets state on profile switch, ignores stale responses and preserves disabled control when weekly is absent', async () => {
    let resolveFirst: ((res: Response) => void) | undefined
    const firstPending = new Promise<Response>(resolve => {
      resolveFirst = resolve
    })

    vi.mocked(authedFetch)
      .mockReturnValueOnce(firstPending)
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'application', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '144' },
          ],
        }),
      )
      .mockResolvedValueOnce(new Response('denied', { status: 403 }))

    const view = render(<LessonEvidence student="child-a" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(screen.getByRole('button', { name: 'Opening progress…' })).toBeDisabled()

    // Switch profile without changing React key while child-a is still in flight.
    view.rerender(<LessonEvidence student="child-b" />)
    expect(screen.getByRole('button', { name: 'View lesson progress' })).not.toBeDisabled()

    // Stale child-a response arrives later and must be ignored.
    resolveFirst?.(
      Response.json({
        dimensions: [
          { dimension: 'calculation', status: 'missed', attempts: 1, helped: 0, corrections: 0, first: '999' },
        ],
        weekly: {
          independent: 1,
          correct: 0,
          helped: 0,
          corrections: 0,
          retention: { state: 'needs_check', summary: 'Secret child-a summary' },
          next: 'Secret next',
          ask: 'Secret ask',
          offline: 'Secret offline',
        },
      }),
    )
    await Promise.resolve()
    expect(screen.queryByText('Secret child-a summary')).toBeNull()
    expect(screen.queryByText(/999/)).toBeNull()

    // Open child-b where weekly is absent (disabled control): existing disclosure works with no This week section.
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByRole('heading', { name: 'Application · Demonstrated' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'This week' })).toBeNull()

    // Switching profile while already open closes and clears the previous child's record immediately.
    view.rerender(<LessonEvidence student="child-c" />)
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.queryByText('First response · 144')).toBeNull()

    // Error on open resets cleanly and renders alert.
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(/Could not open this private record/i))
    expect(screen.queryByRole('region')).toBeNull()
  })
})

describe('LanternCheck mixed kicker and book units', () => {
  it('shows Mixed check kicker on question, practice and completion phases and supports books and muffins', async () => {
    const initial: LanternCheckState = {
      phase: 'question',
      mixed: true,
      position: 1,
      total: 3,
      item_id: 'mix-1',
      prompt: '6 shelves hold 24 books each. How many books altogether?',
      unit: 'books',
    }

    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        lesson: {
          phase: 'practice',
          position: 1,
          total: 3,
          item_id: 'mix-1',
          prompt: '6 trays hold 24 muffins each. How many muffins altogether?',
          unit: 'muffins',
          guidance: 'Try splitting 24 into 20 and 4.',
        },
      })
      .mockResolvedValueOnce({
        done: true,
        feedback: 'Practice complete.',
        lesson: {
          phase: 'complete',
          position: 3,
          total: 3,
          guidance: 'Your next step is ready.',
          next_href: '/learn?concept=arith.mult.double',
          next_label: 'Continue learning',
        },
      })

    const { container } = render(
      <LanternCheck
        sessionId="mix-s1"
        conceptId="arith.mult.double"
        initial={initial}
        onReopen={async () => {}}
      />,
    )

    expect(screen.getByText('Mixed check')).toBeInTheDocument()
    expect(screen.getByText('Independent check · 1 of 3')).toBeInTheDocument()
    expect(screen.getByLabelText('Count (books)')).toBeInTheDocument()
    expect(screen.getByText('books')).toBeInTheDocument()
    expect(container.querySelector('h2')?.textContent).not.toMatch(/Multiply|Multiplication/i)

    // Switch to unscored practice: Mixed check kicker persists and unit switches to muffins.
    fireEvent.click(screen.getByRole('button', { name: /Need a clue/i }))
    expect(await screen.findByText('Unscored practice')).toBeInTheDocument()
    expect(screen.getByText('Mixed check')).toBeInTheDocument()
    expect(screen.getByText('This question is now unscored practice.')).toBeInTheDocument()
    expect(screen.getByLabelText('Count (muffins)')).toBeInTheDocument()
    expect(screen.getByText('muffins')).toBeInTheDocument()

    // Complete check: Mixed check kicker persists on completion.
    fireEvent.change(screen.getByLabelText('Count (muffins)'), { target: { value: '144' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('heading', { name: 'Check complete' })).toBeInTheDocument()
    expect(screen.getByText('Mixed check')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn?concept=arith.mult.double')
  })

  it('keeps Lantern Observatory kicker when mixed is omitted', () => {
    render(
      <LanternCheck
        sessionId="std-s1"
        conceptId="arith.mult.double"
        initial={{
          phase: 'question',
          position: 1,
          total: 2,
          prompt: '6 rows of 23 lights. How many lights altogether?',
          unit: 'lights',
        }}
        onReopen={async () => {}}
      />,
    )

    expect(screen.getByText('Lantern Observatory')).toBeInTheDocument()
    expect(screen.queryByText('Mixed check')).toBeNull()
    expect(screen.getByLabelText('Count (lights)')).toBeInTheDocument()
  })
})

describe('ReviewHost family_check and review_note behavior', () => {
  function makeResult(correct: boolean) {
    return {
      correct,
      feedback: correct ? 'Correct!' : 'Not quite.',
      new_status: 'PRACTICING',
      evidence_score: 0.5,
      evidence_band: 'building',
      explanation: '',
      streak: 1,
      required_streak: 2,
      xp: 0,
      expected_answer: '170',
    }
  }

  it.each(['0', '1'])('honors the family review task with build flag %s across staged answers and restart', async flag => {
    vi.stubEnv('MATHUA_GRADE4', flag)
    vi.mocked(startReviewSession)
      .mockResolvedValueOnce({
        student_id: 's-fam',
        session_id: 'rev-fam-1',
        question: {
          concept_id: 'arith.mult.double',
          concept_name: 'Multiply two-digit numbers',
          question: '85 × 2 = ?',
          is_review: true,
          attempt_id: 'att-1',
          diagram: 'secret-diagram-before-submit',
          family_check: true,
        },
      })
      .mockResolvedValueOnce({
        student_id: 's-fam',
        session_id: 'rev-std-2',
        question: {
          concept_id: 'arith.add.single',
          concept_name: 'Single-digit addition',
          question: '4 + 5 = ?',
          is_review: true,
          attempt_id: 'att-3',
        },
      })

    vi.mocked(submitReviewAnswer)
      .mockResolvedValueOnce({
        result: makeResult(false),
        review_note: 'First item recorded for follow-up.',
        next_question: {
          concept_id: 'arith.mult.tens',
          concept_name: 'Multiplying by tens',
          question: '6 × 30 = ?',
          is_review: true,
          attempt_id: 'att-2',
          family_check: true,
        },
        done: false,
      })
      .mockRejectedValueOnce(Object.assign(new Error('network error'), { status: 503 }))
      .mockResolvedValueOnce({
        result: makeResult(true),
        review_note: 'Day 2 check saved. Wait a full week before counting retention.',
        next_question: null,
        done: true,
      })
      .mockResolvedValueOnce({
        result: makeResult(true),
        next_question: null,
        done: true,
      })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))

    // Q1 before submission: stable native #review-answer numeric input, whole-number validation, Independent check heading, concept name and lesson link hidden.
    expect(await screen.findByText('85 × 2 = ?')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Independent check' })).toBeInTheDocument()
    expect(screen.getByText('Enter one whole number.')).toBeInTheDocument()
    expect(screen.queryByText('Multiply two-digit numbers')).toBeNull()
    expect(screen.queryByText(/secret-diagram-before-submit/)).toBeNull()
    expect(screen.queryByRole('link', { name: /Read the lesson/ })).toBeNull()

    const q1Input = document.getElementById('review-answer')
    expect(q1Input?.tagName).toBe('INPUT')
    expect(q1Input?.getAttribute('inputmode')).toBe('numeric')

    // Rejects fractional/decimal input locally on family checks without calling submitReviewAnswer.
    typeAnswer(await findAnswerField(), '12.5')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Enter one whole number.')
    expect(submitReviewAnswer).not.toHaveBeenCalled()

    // Submit valid whole number on Q1: review_note shown with result, no local retained label or grade.
    typeAnswer(await findAnswerField(), '160')
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('First item recorded for follow-up.')).toBeInTheDocument()
    expect(screen.queryByText(/retained/i)).toBeNull()

    // Advance to staged Q2: review_note clears, staged family_check flag still hides concept name and keeps native #review-answer stable.
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('6 × 30 = ?')).toBeInTheDocument()
    expect(screen.queryByText('First item recorded for follow-up.')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Independent check' })).toBeInTheDocument()
    expect(screen.queryByText('Multiplying by tens')).toBeNull()
    expect(screen.queryByRole('link', { name: /Read the lesson/ })).toBeNull()
    const q2Input = document.getElementById('review-answer')
    expect(q2Input?.tagName).toBe('INPUT')
    expect(q2Input?.getAttribute('inputmode')).toBe('numeric')

    // Submit Q2 error clears/keeps review_note empty and offers retry.
    typeAnswer(await findAnswerField(), '180')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText(/The server is restarting/i)).toBeInTheDocument()
    expect(screen.queryByText('First item recorded for follow-up.')).toBeNull()

    // Retry Q2 succeeds with done: true and review_note; preserved through manual completion.
    // Family terminal screen offers one link to /learn labelled "Continue learning" and does not suggest another review.
    fireEvent.click(screen.getByRole('button', { name: /Try again|Retry/i }))
    expect(await screen.findByText('Day 2 check saved. Wait a full week before counting retention.')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByText('Review complete')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Check complete' })).toBeInTheDocument()
    expect(screen.getByText('Day 2 check saved. Wait a full week before counting retention.')).toBeInTheDocument()
    expect(screen.queryByText(/1\/2 correct/)).toBeNull()
    expect(screen.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: /Review again/ })).toBeNull()
    expect(screen.queryByRole('link', { name: /Back to Profile/ })).toBeNull()
  })

  it('holds the last family correction and its reader until Continue without a second submission', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(startReviewSession).mockResolvedValueOnce({
      student_id: 's1', session_id: 'last',
      question: {
        concept_id: 'arith.mult.double', concept_name: 'Independent check',
        question: '28 × 6 = ?', is_review: true, attempt_id: 'last-q', family_check: true,
      },
    })
    vi.mocked(submitReviewAnswer).mockResolvedValueOnce({
      result: { ...makeResult(false), expected_answer: '168', explanation: 'Six groups of 28 make 168.' },
      review_note: 'Your earlier work is saved.', next_question: null, done: true,
    })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    typeAnswer(await findAnswerField(), '128')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('Six groups of 28 make 168.')).toBeVisible()
    expect(screen.getByText('Let’s look at this one')).toBeVisible()
    await new Promise(resolve => setTimeout(resolve, 950))
    expect(screen.getByText('Six groups of 28 make 168.')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull()
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    expect(screen.getByRole('button', { name: 'Read aloud' })).toBeVisible()
    expect(screen.queryByText('Check complete')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    expect(await screen.findByText('Check complete')).toBeVisible()
    expect(submitReviewAnswer).toHaveBeenCalledTimes(1)
  })

  it('preserves ordinary review behavior with no family data', async () => {
    vi.stubEnv('MATHUA_GRADE4', '0')
    vi.mocked(startReviewSession).mockResolvedValueOnce({
      student_id: 's-std',
      session_id: 'rev-std-2',
      question: {
        concept_id: 'arith.add.single',
        concept_name: 'Single-digit addition',
        question: '4 + 5 = ?',
        is_review: true,
        attempt_id: 'att-3',
      },
    })
    vi.mocked(submitReviewAnswer).mockResolvedValueOnce({
      result: makeResult(true),
      next_question: null,
      done: true,
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    expect(await screen.findByText('4 + 5 = ?')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Single-digit addition' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Read the lesson/ })).toHaveAttribute('href', '/learn?concept=arith.add.single')

    typeAnswer(await findAnswerField(), '9')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('Review complete', {}, { timeout: 3000 })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '1/1 correct' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Review again/ })).toBeInTheDocument()
  })

  it('shows A good place to pause with plain note and Back to Learn when start returns no question and review_note', async () => {
    vi.mocked(startReviewSession).mockResolvedValueOnce({
      student_id: 's-fam',
      session_id: 'rev-empty-note',
      question: null,
      review_note: 'No fresh check items are left right now. Come back after a break.',
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    expect(await screen.findByRole('heading', { name: 'A good place to pause' })).toBeInTheDocument()
    expect(screen.getByText('No fresh check items are left right now. Come back after a break.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByText('All caught up')).toBeNull()
    expect(screen.queryByRole('link', { name: /Back to Profile/ })).toBeNull()
  })
})
