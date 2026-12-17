import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { cleanup, render, screen, fireEvent, waitFor } from '@testing-library/react'
import ReviewHost from '../app/review/ReviewHost'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import { startReviewSession, submitReviewAnswer } from '../lib/api'
import { authedFetch } from '../lib/auth'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, API_BASE: '', startReviewSession: vi.fn(), submitReviewAnswer: vi.fn() }
})

vi.mock('../lib/auth', () => ({ authedFetch: vi.fn() }))

function mockSave() {
  const createObjectURL = vi.fn((_file: Blob) => 'blob:local')
  const revokeObjectURL = vi.fn()
  vi.stubGlobal('URL', class extends URL {
    static createObjectURL = createObjectURL
    static revokeObjectURL = revokeObjectURL
  })
  const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  return { createObjectURL, revokeObjectURL, click }
}

function readBlob(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = reject
    reader.readAsText(blob)
  })
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

beforeEach(() => {
  vi.stubEnv('MATHUA_GRADE4', '1')
  vi.mocked(startReviewSession).mockReset()
  vi.mocked(submitReviewAnswer).mockReset()
  vi.mocked(authedFetch).mockReset()
})

describe('Grade 4 Evidence Explainability (Step 1)', () => {
  it('restores prior mixed-review outcomes across reload and separates session results from next task', async () => {
    // Simulates resuming after reload following a fraction success, with geometry still pending.
    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'rev-1',
      question: {
        concept_id: 'geo.basic.points_lines',
        concept_name: 'Points, lines and rays',
        question: 'Which figure has two endpoints?\n\nA) Line segment\nB) Ray\nC) Line\nD) Angle',
        is_review: true,
        attempt_id: 'att-2',
      },
      review_outcomes: [
        { concept_id: 'frac.ops.compare', concept_name: 'Compare fractions: which is larger', correct: true },
      ],
    })
    vi.mocked(submitReviewAnswer).mockResolvedValueOnce({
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
      review_outcomes: [
        { concept_id: 'frac.ops.compare', concept_name: 'Compare fractions: which is larger', correct: true },
        { concept_id: 'geo.basic.points_lines', concept_name: 'Points, lines and rays', correct: false },
      ],
    })

    render(<ReviewHost resume />)
    const field = await findAnswerField()
    expect(screen.getByText(/Points, lines and rays/i)).toBeTruthy()
    typeAnswer(field, 'B')
    fireEvent.click(screen.getByRole('button', { name: /Check Answer/i }))
    fireEvent.click(await screen.findByRole('button', { name: /Continue/i }))

    const summary = await screen.findByTestId('review-outcome-summary')
    expect(summary.textContent).toContain('Stayed sharp')
    expect(summary.textContent).toContain('Compare fractions: which is larger')
    expect(summary.textContent).toContain('Needs another look')
    expect(summary.textContent).toContain('Points, lines and rays')
    // Must never promise the missed item comes next.
    expect(summary.textContent).toContain('Results from this review session')
    expect(summary.textContent).toContain('may be a different skill')
  })

  it('never treats a missing or non-boolean correct verdict as wrong', async () => {
    vi.mocked(startReviewSession).mockResolvedValue({
      student_id: 's1',
      session_id: 'rev-2',
      question: {
        concept_id: 'geo.basic.points_lines',
        concept_name: 'Points, lines and rays',
        question: 'Which figure has two endpoints?\n\nA) Line segment\nB) Ray\nC) Line\nD) Angle',
        is_review: true,
        attempt_id: 'att-9',
      },
    })
    // Simulate a response missing the boolean `correct` verdict without `ungraded: true`.
    vi.mocked(submitReviewAnswer).mockResolvedValueOnce({
      result: { feedback: '' } as unknown as NonNullable<Awaited<ReturnType<typeof submitReviewAnswer>>['result']>,
      next_question: null,
      done: false,
    })

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/i }))
    const field = await findAnswerField()
    typeAnswer(field, 'A')
    fireEvent.click(screen.getByRole('button', { name: /Check Answer/i }))

    expect(await screen.findByText(/Grading is temporarily unavailable/i)).toBeTruthy()
    expect(screen.queryByText(/Not quite/i)).toBeNull()
    expect(screen.queryByTestId('review-outcome-summary')).toBeNull()
  })

  it('gives a blind parent dated strengths, support needs, partial-history notice and separate due vs next task on screen and in HTML export', async () => {
    const { createObjectURL } = mockSave()
    const payload = {
      controls: {},
      dimensions: [
        { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-10T15:00:00Z',
        as_of: '2026-12-17T15:00:00Z',
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
        next: 'Learn “Area of rectangles” because the skills it builds on are ready.',
        next_reason: 'Prerequisites for this topic are ready.',
        due_review_count: 1,
        due_review_titles: ['Points, lines and rays'],
        partial_history: true,
        ask: 'Ask how to split a shape.',
        offline: 'Sketch a rectangle.',
      },
      topics: [
        {
          concept_id: 'frac.ops.compare',
          title: 'Compare fractions',
          status: 'retained',
          independent: 2,
          correct: 2,
          practice: 0,
          placement: 0,
          timestamp: '2026-12-17T15:00:00Z',
        },
        {
          concept_id: 'geo.basic.points_lines',
          title: 'Points, lines and rays',
          status: 'needs_check',
          independent: 2,
          correct: 1,
          practice: 0,
          placement: 0,
          timestamp: '2026-12-17T15:00:00Z',
        },
        {
          concept_id: 'arith.add.single',
          title: 'Single-digit addition',
          status: 'demonstrated',
          independent: 3,
          correct: 2,
          recent_streak: 2,
          same_day_recovery: true,
          practice: 0,
          placement: 0,
          timestamp: '2026-12-17T14:00:00Z',
        },
        {
          concept_id: 'arith.sub.zeros',
          title: 'Subtracting across zeros',
          status: 'untested',
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 0,
        },
      ],
    }

    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    render(<LessonEvidence student="syn-1" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })

    // 30-second top summary has dated strengths, dated support needs, same-day recovery qualifier,
    // not-reached count, honest partial-history notice and separate due vs actual next task + why.
    expect(summary).toHaveTextContent(/Retained across a week or more: Compare fractions \(2\/2\)\./)
    expect(summary).toHaveTextContent(/Latest independent strength check · Dec 17, 2026\./)
    expect(summary).toHaveTextContent(/Same-day recovery \(delayed check still needed\): Single-digit addition \(2\/3\)\./)
    expect(summary).toHaveTextContent(/Points, lines and rays — needs a fresh check \(1\/2\)\./)
    expect(summary).toHaveTextContent(/Latest support check · Dec 17, 2026\./)
    expect(summary).toHaveTextContent(/1 not reached yet/)
    expect(summary).toHaveTextContent(/Partial record: some earlier attempt details are unavailable/)
    expect(summary).toHaveTextContent(/Learn “Area of rectangles”/)
    expect(summary).toHaveTextContent(/Prerequisites for this topic are ready\./)
    expect(summary).toHaveTextContent(/Due for review right now: 1 skill \(Points, lines and rays\)\. Mathua chooses the highest-priority task next, which may be a different skill\./)

    // Download HTML export and confirm screen-to-export parity with zero diagnostics leakage.
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({
      ...payload,
      diagnostics: { meta: { schema_version: 'nightfall.diagnostic.v1' }, events: [{ event_id: 'ev_secret_owner' }] },
    }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('Compare fractions (2/2)')
    expect(html).toContain('Latest independent strength check · Dec 17, 2026.')
    expect(html).toContain('Latest support check · Dec 17, 2026.')
    expect(html).toContain('Same-day recovery (delayed check still needed): Single-digit addition (2/3).')
    expect(html).toContain('Due for review right now: 1 skill (Points, lines and rays).')
    expect(html).toContain('Partial record: some earlier attempt details are unavailable')
    expect(html).not.toContain('ev_secret_owner')
    expect(html).not.toContain('nightfall.diagnostic.v1')
  })
})
