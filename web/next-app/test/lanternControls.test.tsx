import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent, waitFor } from '@testing-library/react'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import LanternCheck from '../app/goals/LanternCheck'
import QuizHost from '../app/goals/QuizHost'
import ReviewHost from '../app/review/ReviewHost'
import ReviewPage from '../app/review/page'
import ReportButton from '../components/ReportButton'
import {
  saveQuizDraft,
  startQuizSession,
  startReviewSession,
  submitReport,
} from '../lib/api'
import { authedFetch } from '../lib/auth'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    submitReport: vi.fn(),
    saveQuizDraft: vi.fn(),
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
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

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))

vi.mock('../components/Footer', () => ({
  default: () => <footer />,
}))

vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }))

vi.mock('../components/KatexContent', () => ({
  default: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}))

const origGrade4Env = process.env.MATHUA_GRADE4

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

describe('ReviewPage family copy suppression', () => {
  it('suppresses XP like practice copy when MATHUA_GRADE4 is 1 and keeps it when unflagged', () => {
    process.env.MATHUA_GRADE4 = '1'
    const flagged = render(<ReviewPage />)
    expect(screen.queryByText(/Reviews record progress and XP like practice/i)).toBeNull()
    flagged.unmount()

    process.env.MATHUA_GRADE4 = '0'
    render(<ReviewPage />)
    expect(screen.getAllByText('Reviews record progress and XP like practice.').length).toBeGreaterThanOrEqual(1)
  })
})

describe('LessonEvidence deduplication and owner controls', () => {
  it('avoids repeating the same first answer across recent example and latest delayed check while preserving earlier quiz evidence', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(
      Response.json({
        dimensions: [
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
          independent: 2,
          correct: 1,
          helped: 0,
          corrections: 0,
          example: {
            question: '97 × 2 = ?',
            first: '184',
            correct: false,
            assisted: false,
            source: 'review',
            date: '2026-12-12',
          },
          retention: {
            state: 'needs_check',
            summary: 'Missed a fresh delayed check on day 7.',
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
          next: 'Confirm with one fresh check.',
          ask: 'How did you split 97?',
          offline: 'Double two-digit numbers on paper.',
        },
      }),
    )

    render(<LessonEvidence student="child-dedupe" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    expect(await screen.findByRole('heading', { name: 'This week' })).toBeInTheDocument()
    expect(screen.getAllByText('First response · 184 · Missed on first try')).toHaveLength(1)
    expect(screen.getByText('Latest delayed check')).toBeInTheDocument()
    expect(screen.queryByText('Recent delayed check')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Earlier quiz evidence' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Calculation · Demonstrated' })).toBeInTheDocument()
    expect(screen.getByText('First response · 150')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Owner controls' })).toBeNull()
  })

  it('runs pause, resume, confirmed clear_placement and Blob export through POST /api/admin/lantern/controls and blanks controls on error, collapse and profile switch', async () => {
    const createObjectURL = vi.fn(() => 'blob:mock-math-progress')
    const revokeObjectURL = vi.fn()
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL }))
    const anchorClick = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    let resolvePause: ((res: Response) => void) | undefined
    const pendingPause = new Promise<Response>(resolve => {
      resolvePause = resolve
    })

    vi.mocked(authedFetch)
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '150' },
          ],
          weekly: {
            independent: 1,
            correct: 1,
            helped: 0,
            corrections: 0,
            retention: {
              state: 'waiting',
              summary: 'Waiting for delayed check.',
            },
            next: 'Confirm two-digit multiplication with one fresh item.',
            ask: 'How did you split 25?',
            offline: 'Count rows of blocks.',
          },
          controls: {
            placement_seeded: true,
          },
        }),
      )
      .mockReturnValueOnce(pendingPause)
      .mockResolvedValueOnce(
        Response.json({
          controls: {
            placement_seeded: true,
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          controls: {
            placement_seeded: false,
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          student: 'synthetic',
          dimensions: [{ dimension: 'calculation', first: '150' }],
        }),
      )
      .mockResolvedValueOnce(new Response('forbidden', { status: 403 }))

    const view = render(<LessonEvidence student="child-owner-1" />)
    expect(screen.queryByRole('heading', { name: 'Owner controls' })).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByRole('heading', { name: 'Owner controls' })).toBeInTheDocument()
    expect(screen.getByText(/Pausing holds all lessons, quizzes and reviews until the UTC date you choose\. Saved work stays intact\./)).toBeInTheDocument()
    expect(screen.getByText(/Confirm two-digit multiplication with one fresh item\./)).toBeInTheDocument()

    // Client-side validation rejects non-future UTC dates without firing POST.
    const dateInput = screen.getByLabelText('Pause until (UTC date)')
    fireEvent.change(dateInput, { target: { value: '2020-01-01' } })
    fireEvent.click(screen.getByRole('button', { name: 'Pause lessons' }))
    expect(screen.getByRole('alert')).toHaveTextContent('Choose a future UTC date (YYYY-MM-DD).')
    expect(authedFetch).toHaveBeenCalledTimes(1)

    // Valid future UTC pause disables controls while pending and updates Next and status truthfully.
    fireEvent.change(dateInput, { target: { value: '2099-01-15' } })
    fireEvent.click(screen.getByRole('button', { name: 'Pause lessons' }))
    expect(screen.getByRole('button', { name: 'Pause lessons' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Export record' })).toBeDisabled()

    resolvePause?.(
      Response.json({
        controls: {
          paused_until: '2099-01-15',
          placement_seeded: true,
        },
      }),
    )

    expect(await screen.findByText('Lessons, quizzes and reviews paused until · 2099-01-15 (UTC)')).toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('Lessons, quizzes and reviews paused until 2099-01-15 (UTC). Saved work stays intact.')
    expect(screen.getByText(/Lessons, quizzes and reviews are paused until 2099-01-15 \(UTC\)\. Saved work stays intact\./)).toBeInTheDocument()
    expect(screen.queryByText(/Confirm two-digit multiplication with one fresh item\./)).toBeNull()
    expect(vi.mocked(authedFetch).mock.calls[1][0]).toBe('/api/admin/lantern/controls')
    expect(vi.mocked(authedFetch).mock.calls[1][1]).toMatchObject({
      method: 'POST',
      body: JSON.stringify({ student_id: 'child-owner-1', action: 'pause', until: '2099-01-15' }),
      cache: 'no-store',
    })

    // Resume action restores truthful unpaused Next and matching status.
    fireEvent.click(screen.getByRole('button', { name: 'Resume lessons' }))
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Lessons, quizzes and reviews resumed. Saved work stays intact.'))
    expect(screen.queryByText(/paused until/i)).toBeNull()
    expect(screen.getByText(/Confirm two-digit multiplication with one fresh item\./)).toBeInTheDocument()
    expect(vi.mocked(authedFetch).mock.calls[2][1]).toMatchObject({
      body: JSON.stringify({ student_id: 'child-owner-1', action: 'resume' }),
    })

    // Clear placement requires explicit confirmation and disappears once placement_seeded becomes false.
    fireEvent.click(screen.getByRole('button', { name: 'Clear placement' }))
    expect(authedFetch).toHaveBeenCalledTimes(3)
    expect(screen.getByText(/Remove the untested placement for this lesson/i)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Confirm clear placement' }))
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent(/Untested placement cleared/i))
    expect(screen.queryByRole('button', { name: 'Clear placement' })).toBeNull()
    expect(vi.mocked(authedFetch).mock.calls[3][1]).toMatchObject({
      body: JSON.stringify({ student_id: 'child-owner-1', action: 'clear_placement' }),
    })

    // Export triggers Blob download named math-progress.json and revokes URL.
    fireEvent.click(screen.getByRole('button', { name: 'Export record' }))
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Private learning record downloaded as math-progress.json.'))
    expect(createObjectURL).toHaveBeenCalledTimes(1)
    expect(anchorClick).toHaveBeenCalledTimes(1)
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-math-progress')
    expect(vi.mocked(authedFetch).mock.calls[4][1]).toMatchObject({
      body: JSON.stringify({ student_id: 'child-owner-1', action: 'export' }),
    })

    // Error on control action blanks controls and shows accessible error.
    fireEvent.click(screen.getByRole('button', { name: 'Export record' }))
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(/Could not complete that control action/i))
    expect(screen.queryByRole('heading', { name: 'Owner controls' })).toBeNull()

    // Profile switch resets everything cleanly without exposing student ID in URLs.
    view.rerender(<LessonEvidence student="child-owner-2" />)
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.queryByRole('alert')).toBeNull()
    for (const [url] of vi.mocked(authedFetch).mock.calls) {
      expect(String(url)).not.toContain('child-owner-1')
    }
  })

  it('replaces stale paused Next copy after resuming an already paused record', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(
        Response.json({
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '150' },
          ],
          weekly: {
            independent: 1,
            correct: 1,
            helped: 0,
            corrections: 0,
            retention: {
              state: 'waiting',
              summary: 'Waiting for delayed check.',
            },
            next: 'Paused until 2099-01-15 (UTC). Resume when ready.',
            ask: 'How did you split 25?',
            offline: 'Count rows of blocks.',
          },
          controls: {
            paused_until: '2099-01-15',
            placement_seeded: false,
          },
        }),
      )
      .mockResolvedValueOnce(
        Response.json({
          controls: {
            placement_seeded: false,
          },
        }),
      )

    render(<LessonEvidence student="child-already-paused" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByText('Lessons, quizzes and reviews paused until · 2099-01-15 (UTC)')).toBeInTheDocument()
    expect(screen.getByText(/Paused until 2099-01-15 \(UTC\)\. Resume when ready\./)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Resume lessons' }))
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('Lessons, quizzes and reviews resumed. Saved work stays intact.'))
    expect(screen.queryByText(/Paused until 2099-01-15/i)).toBeNull()
    expect(screen.getByText(/Lessons, quizzes and reviews have resumed\. Saved work stays intact; reopen lesson progress to refresh the next step\./)).toBeInTheDocument()
  })
})

describe('Confirmed held reports across ReportButton, LanternCheck, ReviewHost and QuizHost', () => {
  it('invokes onHeld on ReportButton only when server confirms held: true', async () => {
    const onHeld = vi.fn()
    vi.mocked(submitReport)
      .mockResolvedValueOnce({ id: 1, status: 'open' })
      .mockResolvedValueOnce({ id: 2, status: 'open', held: true })

    const view = render(<ReportButton kind="question" conceptId="arith.mult.double" question="q1" onHeld={onHeld} />)
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))
    expect(await screen.findByText(/thanks, reported/i)).toBeInTheDocument()
    expect(onHeld).not.toHaveBeenCalled()

    view.rerender(<ReportButton kind="question" conceptId="arith.mult.double" question="q2" onHeld={onHeld} />)
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))
    await waitFor(() => expect(onHeld).toHaveBeenCalledTimes(1))
  })

  it('holds an active unassisted LanternCheck item, stops autosaving and shows Back to Learn', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    vi.mocked(submitReport).mockResolvedValueOnce({ id: 11, status: 'open', held: true })

    render(
      <LanternCheck
        sessionId="sess-lantern-1"
        conceptId="arith.mult.double"
        initial={{
          phase: 'question',
          mixed: true,
          position: 1,
          total: 3,
          work_id: 'w-lantern-1',
          item_id: 'item-lantern-1',
          prompt: '6 shelves hold 24 books each. How many books altogether?',
          unit: 'books',
        }}
        onReopen={async () => {}}
      />,
    )

    // Type an answer (schedules debounced autosave) then report and confirm held before debounce fires.
    fireEvent.change(screen.getByLabelText('Count (books)'), { target: { value: '14' } })
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))

    expect(await screen.findByText('Question reported. This question was not scored.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: 'Check answer' })).toBeNull()
    expect(submitReport).toHaveBeenCalledWith(expect.objectContaining({
      source: 'quiz',
      kind: 'question',
      session_id: 'sess-lantern-1',
      attempt_id: 'item-lantern-1',
      concept_id: 'arith.mult.double',
      question: '6 shelves hold 24 books each. How many books altogether?',
    }))

    await act(async () => {
      await vi.advanceTimersByTimeAsync(1500)
    })
    expect(saveQuizDraft).not.toHaveBeenCalled()
  })

  it('hides ReportButton on LanternCheck practice phase', () => {
    render(
      <LanternCheck
        sessionId="sess-lantern-p"
        conceptId="arith.mult.double"
        initial={{
          phase: 'practice',
          position: 1,
          total: 3,
          item_id: 'item-p',
          prompt: 'Practice prompt',
          unit: 'lights',
        }}
        onReopen={async () => {}}
      />,
    )

    expect(screen.queryByRole('button', { name: /report a problem/i })).toBeNull()
  })

  it('holds an active family check in ReviewHost and keeps standard review reports unchanged', async () => {
    vi.mocked(startReviewSession)
      .mockResolvedValueOnce({
        student_id: 's-fam',
        session_id: 'rev-held-1',
        question: {
          concept_id: 'arith.mult.double',
          concept_name: 'Multiply two-digit numbers',
          question: '85 × 2 = ?',
          is_review: true,
          attempt_id: 'att-held-1',
          family_check: true,
        },
      })
      .mockResolvedValueOnce({
        student_id: 's-std',
        session_id: 'rev-std-1',
        question: {
          concept_id: 'arith.add.single',
          concept_name: 'Single-digit addition',
          question: '2 + 3 = ?',
          is_review: true,
          attempt_id: 'att-std-1',
        },
      })
    vi.mocked(submitReport)
      .mockResolvedValueOnce({ id: 21, status: 'open', held: true })
      .mockResolvedValueOnce({ id: 22, status: 'open', held: true })

    // Family review: confirmed held leaves answer controls.
    const fam = render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    await screen.findByText('85 × 2 = ?')
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))
    expect(await screen.findByText('Question reported. This question was not scored.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: 'Check Answer' })).toBeNull()
    fam.unmount()

    // Standard review: does not wire onHeld, keeps answer controls and shows standard thanks confirmation.
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    await screen.findByText('2 + 3 = ?')
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))
    expect(await screen.findByText(/thanks, reported/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Check Answer' })).toBeInTheDocument()
    expect(screen.queryByText('Question reported. This question was not scored.')).toBeNull()
  })

  it('passes quizWorkId as attemptId on active family routine product in QuizHost, leaves answer controls and stops autosave on held', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'q-fam-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiplication',
      question: '25 × 6',
      grading_type: 'numeric',
      done: false,
      grade4: true,
      work_id: 'work-prod-9',
      closed_book: true,
      questions_total: 1,
    })
    vi.mocked(submitReport).mockResolvedValueOnce({ id: 31, status: 'open', held: true })

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    const input = await screen.findByLabelText('Your answer')
    fireEvent.change(input, { target: { value: '15' } })

    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))

    expect(await screen.findByText('Question reported. This question was not scored.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: 'Check Answer' })).toBeNull()
    expect(submitReport).toHaveBeenCalledWith(expect.objectContaining({
      source: 'quiz',
      kind: 'question',
      session_id: 'q-fam-1',
      attempt_id: 'work-prod-9',
      concept_id: 'arith.mult.double',
      question: '25 × 6',
    }))

    await act(async () => {
      await vi.advanceTimersByTimeAsync(1500)
    })
    expect(saveQuizDraft).not.toHaveBeenCalled()
  })
})
