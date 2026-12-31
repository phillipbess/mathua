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
    expect(summary).toHaveTextContent(/Latest check among listed retained or demonstrated topics · Dec 17, 2026\./)
    expect(summary).toHaveTextContent(/Same-day recovery \(delayed check still needed\): Single-digit addition \(2\/3\)\./)
    expect(summary).toHaveTextContent(/Points, lines and rays — needs a fresh check \(1\/2\)\./)
    expect(summary).toHaveTextContent(/Latest check among listed topics needing attention · Dec 17, 2026\./)
    expect(summary).toHaveTextContent(/1 not checked yet/)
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
    expect(html).toContain('Latest check among listed retained or demonstrated topics · Dec 17, 2026.')
    expect(html).toContain('Latest check among listed topics needing attention · Dec 17, 2026.')
    expect(html).toContain('Same-day recovery (delayed check still needed): Single-digit addition (2/3).')
    expect(html).toContain('Due for review right now: 1 skill (Points, lines and rays).')
    expect(html).toContain('Partial record: some earlier attempt details are unavailable')
    expect(html).not.toContain('ev_secret_owner')
    expect(html).not.toContain('nightfall.diagnostic.v1')
  })

  it('renders S-tier strand map, 7-day course movement, mistake examples, parent stance and hides empty Lantern clutter', async () => {
    const createObjectURL = vi.fn((_blob: Blob) => 'blob:stier')
    vi.stubGlobal('URL', class extends URL {
      static createObjectURL = createObjectURL
      static revokeObjectURL = vi.fn()
    })
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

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
        next: 'Practice “Compare fractions” to strengthen a skill needed for the next step.',
        next_reason: 'Strengthening this skill supports upcoming Grade 4 topics.',
        ask: 'How could you show why your answer counts every group?',
        offline: 'Arrange small objects in equal rows.',
      },
      strands: [
        { strand: 'Fractions and decimals', total: 12, retained: 1, demonstrated: 0, practiced: 0, needs_attention: 1, not_reached: 10 },
        { strand: 'Geometry', total: 8, retained: 0, demonstrated: 0, practiced: 0, needs_attention: 0, not_reached: 8 },
      ],
      course_weekly: {
        window_start: '2026-12-10T15:00:00Z',
        as_of: '2026-12-17T15:00:00Z',
        independent: 4,
        correct: 2,
        active_topics: 2,
        practice_items: 3,
        confirmed_retained: ['Equivalent fractions'],
        new_or_unresolved_needs: ['Compare fractions'],
      },
      stance: {
        mode: 'home_check',
        headline: '3-minute home check',
        reason: 'Compare fractions has 2 misses across 2 different questions.',
        focus_concept_id: 'frac.ops.compare',
        focus_title: 'Compare fractions',
        ask: 'How can rewriting 4/10 in hundredths help compare it to 45/100?',
        offline: 'Draw two equal bars and shade 4/10 and 45/100.',
      },
      topics: [
        {
          concept_id: 'frac.basics.equivalent',
          title: 'Equivalent fractions',
          strand: 'Fractions and decimals',
          status: 'retained',
          independent: 2,
          correct: 2,
          practice: 0,
          placement: 0,
          timestamp: '2026-12-17T15:00:00Z',
        },
        {
          concept_id: 'frac.ops.compare',
          title: 'Compare fractions',
          strand: 'Fractions and decimals',
          status: 'needs_check',
          independent: 2,
          correct: 0,
          practice: 1,
          placement: 0,
          miss_count: 2,
          distinct_miss_count: 2,
          observed_pattern: 'Rewrite 4/10 in hundredths: 4/10 = 40/100, and 40/100 is less than 45/100.',
          observed_pattern_questions: 1,
          blocked_by: ['Equivalent fractions'],
          recent_misses: [
            {
              question: 'Compare 4/10 and 45/100',
              answer: '=',
              source: 'quiz',
              timestamp: '2026-12-17T14:00:00Z',
              pattern: 'Rewrite 4/10 in hundredths: 4/10 = 40/100, and 40/100 is less than 45/100.',
              rushed: true,
            },
          ],
          timestamp: '2026-12-17T14:00:00Z',
        },
      ],
    }

    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    render(<LessonEvidence student="stier-1" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })

    expect(screen.getByTestId('course-strand-map')).toHaveTextContent(/Fractions and decimals: 1 retained · 1 needs attention · 10 not checked yet/)
    expect(screen.getByTestId('course-strand-map')).toHaveTextContent(/Geometry: 8 not checked yet/)
    // Course overview must reconcile cleanly with strand totals (1 retained + 1 needing attention + 18 not checked yet = 20).
    expect(summary).toHaveTextContent(/1 retained · 1 needing attention · 18 not checked yet/)
    // Per-pattern distinct count = 1 must not attribute the note to all 2 distinct missed questions.
    expect(summary).toHaveTextContent(/coaching note for 1 missed question \(one question cannot confirm a pattern\)/)
    expect(summary).not.toHaveTextContent(/observed across 2 questions/)
    expect(summary).not.toHaveTextContent(/latest miss note/)
    expect(screen.getByTestId('parent-stance')).toHaveTextContent(/3-minute home check/)
    const headings = Array.from(summary.querySelectorAll('h3'), h => h.textContent)
    const firstDetails = headings.indexOf('By math strand')
    expect(firstDetails).toBeGreaterThan(0)
    for (const title of ['Next from Mathua', 'Parent stance · 3-minute home check', 'Ask at home · Compare fractions (optional)']) {
      expect(headings.indexOf(title)).toBeGreaterThan(headings.indexOf('Course overview'))
      expect(headings.indexOf(title)).toBeLessThan(firstDetails)
    }
    expect(screen.getByTestId('course-weekly-movement')).toHaveTextContent(/2 active topics · 2 of 4 independent checks correct · 3 practice items/)
    expect(screen.getByTestId('course-weekly-movement')).toHaveTextContent(/Confirmed retained this week: Equivalent fractions/)
    expect(summary).toHaveTextContent(/Ask at home · Compare fractions/)
    expect(summary).toHaveTextContent(/rewriting 4\/10 in hundredths/i)
    expect(summary).not.toHaveTextContent(/equal rows/i)
    expect(summary).not.toHaveTextContent(/No independent checks in Two-digit multiplication during this period/)

    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByTestId('topic-miss-examples')).toHaveTextContent(/Compare 4\/10 and 45\/100/)
    expect(screen.getByTestId('topic-miss-examples')).toHaveTextContent(/Fast reply \(< 4s\)/)
    expect(screen.queryByText(/Calculation · Not checked yet/)).toBeNull()

    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('By math strand')
    expect(html).toContain('Parent stance · 3-minute home check')
    expect(html).toContain('Next from Mathua')
    expect(html.indexOf('Next from Mathua')).toBeLessThan(html.indexOf('By math strand'))
    expect(html.indexOf('Parent stance · 3-minute home check')).toBeLessThan(html.indexOf('By math strand'))
    const askTitle = 'Ask at home · Compare fractions (optional)'
    expect(html.split(askTitle)).toHaveLength(2)
    expect(html.indexOf(askTitle)).toBeGreaterThan(html.indexOf('Parent stance · 3-minute home check'))
    expect(html.indexOf(askTitle)).toBeLessThan(html.indexOf('By math strand'))
    expect(html).not.toContain('Arrange small objects in equal rows.')
    expect(html).toContain('Course activity · Last 7 days')
    expect(html).toContain('2 active topics · 2 of 4 independent checks correct · 3 practice items')
    expect(html).toContain('Recent missed examples across Grade 4 topics')
    expect(html).toContain('Compare 4/10 and 45/100')
    expect(html).toContain('coaching note for 1 missed question (one question cannot confirm a pattern)')
    expect(html).not.toContain('observed across 2 questions')
    expect(html).not.toContain('latest miss note')
  })

  it('surfaces needs-attention skills at the top of Course overview and ahead of a long retained list on screen and in HTML', async () => {
    const createObjectURL = vi.fn((_blob: Blob) => 'blob:test-57')
    const revokeObjectURL = vi.fn()
    Object.defineProperty(URL, 'createObjectURL', { value: createObjectURL, configurable: true })
    Object.defineProperty(URL, 'revokeObjectURL', { value: revokeObjectURL, configurable: true })

    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const retainedTopics = Array.from({ length: 55 }, (_, i) => ({
      concept_id: `retained.topic.${i + 1}`,
      title: `Retained skill ${i + 1}`,
      strand: 'Number and place value',
      status: 'retained',
      independent: 8,
      correct: 8,
      practice: 0,
      placement: 0,
      date: '2026-12-10',
    }))
    const payload = {
      dimensions: [
        { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-09T12:00:00Z',
        as_of: '2026-12-16T12:00:00Z',
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
        next: '57 of 74 Grade 4 topics hold course credit, though 2 currently need a fresh check (Equivalent fractions, Points, lines, rays and segments); 1 core skill and 16 earlier foundations rest on placement.',
      },
      topics: [
        ...retainedTopics,
        {
          concept_id: 'frac.basics.equivalent',
          title: 'Equivalent fractions',
          strand: 'Fractions and decimals',
          status: 'needs_check',
          independent: 8,
          correct: 7,
          practice: 0,
          placement: 0,
          date: '2026-12-15',
        },
        {
          concept_id: 'geo.basic.points_lines',
          title: 'Points, lines, rays and segments',
          strand: 'Geometry',
          status: 'mixed',
          independent: 8,
          correct: 6,
          practice: 0,
          placement: 0,
          date: '2026-12-15',
        },
      ],
      strands: [
        { strand: 'Number and place value', total: 55, retained: 55, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 0 },
        { strand: 'Fractions and decimals', total: 10, retained: 0, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 9 },
        { strand: 'Geometry', total: 9, retained: 0, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 8 },
      ],
      controls: { paused_until: '', placement_clearable: false },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))

    render(<LessonEvidence student="adv-57" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })

    // Top Course overview block names both skills immediately before the 55-topic strengths list.
    const topAttention = screen.getByTestId('course-overview-attention')
    expect(topAttention).toHaveTextContent('Needs attention now (2): Equivalent fractions')
    expect(topAttention).toHaveTextContent('Points, lines, rays and segments')

    // What to check next appears BEFORE Strengths across the course in DOM order.
    const headings = Array.from(summary.querySelectorAll('h3')).map(h => h.textContent)
    expect(headings.indexOf('What to check next')).toBeGreaterThan(-1)
    expect(headings.indexOf('Strengths across the course')).toBeGreaterThan(-1)
    expect(headings.indexOf('What to check next')).toBeLessThan(headings.indexOf('Strengths across the course'))

    // Downloaded HTML preserves the top needs-attention callout and Gaps-before-Strengths order.
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('Needs attention now (2): Equivalent fractions')
    expect(html).toContain('hold course credit, though 2 currently need a fresh check')
    expect(html.indexOf('Needs attention now (2):')).toBeLessThan(html.indexOf('By math strand'))
    expect(html.indexOf('What to check next')).toBeLessThan(html.indexOf('Strengths across the course'))
  })

  it('keeps Lantern needs-attention parity with Course overview counts and preserves Strengths-first order when zero gaps exist', async () => {
    // 1. Lantern gap + 1 courseGap => overview shows 2 needing attention AND Needs attention now (2).
    const mixedPayload = {
      dimensions: [
        { dimension: 'calculation', status: 'missed', attempts: 2, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-09T12:00:00Z',
        as_of: '2026-12-16T12:00:00Z',
        independent: 2,
        correct: 1,
        helped: 0,
        corrections: 0,
        retention: { state: 'needs_check', summary: 'Last delayed check missed.' },
        next: 'Review Two-digit multiplication.',
      },
      topics: [
        {
          concept_id: 'frac.basics.equivalent',
          title: 'Equivalent fractions',
          strand: 'Fractions and decimals',
          status: 'needs_check',
          independent: 4,
          correct: 3,
          practice: 0,
          placement: 0,
          date: '2026-12-15',
        },
      ],
      strands: [
        { strand: 'Multiplication and division', total: 10, retained: 9, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
        { strand: 'Fractions and decimals', total: 10, retained: 9, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
      ],
      controls: { paused_until: '', placement_clearable: false },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(mixedPayload))
    const first = render(<LessonEvidence student="lantern-mix" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    const attn1 = screen.getByTestId('course-overview-attention')
    expect(attn1).toHaveTextContent('Needs attention now (2): Two-digit multiplication (needs a fresh check); Equivalent fractions')
    first.unmount()

    // 2. Lantern gap alone (0 courseGaps) still surfaces Needs attention now (1) at top of Course overview.
    const lanternOnlyPayload = {
      ...mixedPayload,
      topics: [
        {
          concept_id: 'frac.basics.equivalent',
          title: 'Equivalent fractions',
          strand: 'Fractions and decimals',
          status: 'retained',
          independent: 4,
          correct: 4,
          practice: 0,
          placement: 0,
          date: '2026-12-15',
        },
      ],
      strands: [
        { strand: 'Multiplication and division', total: 10, retained: 9, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
        { strand: 'Fractions and decimals', total: 10, retained: 10, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 0 },
      ],
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(lanternOnlyPayload))
    const second = render(<LessonEvidence student="lantern-only" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    expect(screen.getByTestId('course-overview-attention')).toHaveTextContent('Needs attention now (1): Two-digit multiplication (needs a fresh check).')
    second.unmount()

    // 3. Zero gaps keeps Strengths across the course ahead of What to check next.
    const cleanPayload = {
      ...lanternOnlyPayload,
      dimensions: [{ dimension: 'calculation', status: 'demonstrated', attempts: 2, helped: 0, corrections: 0 }],
      weekly: { ...lanternOnlyPayload.weekly, retention: { state: 'waiting', summary: 'No delayed check yet.' } },
      strands: [
        { strand: 'Multiplication and division', total: 10, retained: 10, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 0 },
      ],
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(cleanPayload))
    render(<LessonEvidence student="clean-0-gaps" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const cleanSummary = await screen.findByRole('region', { name: 'Learning summary' })
    expect(screen.queryByTestId('course-overview-attention')).toBeNull()
    const cleanHeadings = Array.from(cleanSummary.querySelectorAll('h3')).map(h => h.textContent)
    expect(cleanHeadings.indexOf('Strengths across the course')).toBeLessThan(cleanHeadings.indexOf('What to check next'))
  })

  it('keeps screen and downloaded HTML aligned on live Resume guidance, Ask at home and Lantern placement reconciliation', async () => {
    const payload = {
      dimensions: [
        { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-13T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { checks: 0, in_window: 0, state: 'waiting', summary: 'There is no delayed result on record yet.' },
        next: 'Resume “Four-digit addition” where the learner left off.',
        next_reason: 'Saved lesson work opens first when returning to Learn. Later in Mathua\'s queue: Learn “Finding missing addends” (This lesson builds on “Two-digit addition”. The starting check suggests it’s ready to try).',
        resume_concept_id: 'arith.add.four_digit',
        resume_title: 'Four-digit addition',
        lantern_placement: 2,
        ask: 'How could you show why your answer counts every group?',
        offline: 'Arrange small objects in equal rows.',
      },
      topics: [
        {
          concept_id: 'arith.add.four_digit',
          title: 'Four-digit addition',
          strand: 'Addition and subtraction',
          status: 'practiced',
          independent: 0,
          correct: 0,
          practice: 1,
          placement: 0,
        },
      ],
      strands: [
        { strand: 'Addition and subtraction', total: 14, retained: 0, demonstrated: 0, practiced: 1, placement_only: 0, practice_only: 1, needs_attention: 0, not_reached: 13 },
        { strand: 'Multiplication, division and factors', total: 23, retained: 0, demonstrated: 0, practiced: 1, placement_only: 1, practice_only: 0, needs_attention: 0, not_reached: 22 },
      ],
      stance: {
        mode: 'hands_off',
        headline: 'Let Mathua handle it',
        reason: 'No unresolved multi-question gaps right now. Let Mathua guide the next step and check back after a few sessions.',
        focus_concept_id: 'arith.add.four_digit',
        focus_title: 'Four-digit addition',
        ask: 'Before adding 2,648 + 1,527, will the total sit closer to 3,000 or 4,000?',
        offline: 'Sketch a quick picture for Four-digit addition and ask the learner to talk through one example out loud.',
      },
      controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))

    vi.mocked(authedFetch)
      .mockResolvedValueOnce(Response.json({
        ...payload,
        controls: { ...payload.controls, paused_until: '2099-01-15' },
        stance: { ...payload.stance, focus_concept_id: 'arith.mult.double', focus_title: 'Two-digit multiplication', ask: 'How many rows?', offline: '' },
      }))
      .mockResolvedValueOnce(Response.json(payload))
    render(<LessonEvidence student="resume-parity" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })

    expect(summary).toHaveTextContent('74 topics in the course')
    expect(summary.textContent ?? '').not.toContain('74 reviewed Grade 4 topics')
    expect(summary).toHaveTextContent('Resume “Four-digit addition” where the learner left off.')
    expect(summary).toHaveTextContent('Later in Mathua\'s queue: Learn “Finding missing addends” (This lesson builds on “Two-digit addition”. The starting check suggests it’s ready to try).')
    fireEvent.click(screen.getByRole('button', { name: 'Pause lessons' }))
    await screen.findByRole('button', { name: 'Resume lessons' })
    expect(summary).toHaveTextContent('Ask at home · Two-digit multiplication (optional)')
    expect(summary).toHaveTextContent('How many rows?')
    expect(summary).not.toHaveTextContent('Sketch a quick picture for Four-digit addition')
    const pauseSignal = localStorage.getItem('mathua_family_pause_change')
    expect(pauseSignal).toMatch(/^\d+$/)
    fireEvent.click(screen.getByRole('button', { name: 'Resume lessons' }))
    await waitFor(() => expect(screen.queryByRole('button', { name: 'Resume lessons' })).toBeNull())
    expect(summary).not.toHaveTextContent('How many rows?')
    expect(summary).toHaveTextContent('Ask at home · Four-digit addition (optional)')
    expect(localStorage.getItem('mathua_family_pause_change')).not.toBe(pauseSignal)
    expect(summary).toHaveTextContent('Before adding 2,648 + 1,527')
    const counts = summary.querySelector('[data-counts]')
    expect(counts).toHaveTextContent('1 starting check only · 1 practiced · 35 not checked yet')
    expect(counts).toHaveTextContent('No independent checks on record')
    expect(summary).toHaveTextContent('Multiplication, division and factors: 1 starting check only · 22 not checked yet')
    expect(summary).toHaveTextContent('Addition and subtraction: 1 practiced · 13 not checked yet')
    expect(summary).toHaveTextContent('Two-digit multiplication has starting-check results only (2 starting-check questions); not checked independently yet.')
    expect(summary.textContent ?? '').not.toContain('everything it needs, you have done')

    // On-screen supporting work must reconcile the course topic list with Lantern and avoid claiming a pending delayed check before independent work.
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByRole('heading', { name: 'Grade 4 course topics' })).toBeTruthy()
    expect(screen.getByText('Two-digit multiplication retention · Not checked independently yet')).toBeTruthy()
    expect(screen.queryByText(/Waiting for delayed check/i)).toBeNull()
    expect(screen.getByText('Course total: 2 Grade 4 topics.')).toBeTruthy()
    expect(screen.getByText('Two-digit multiplication · Starting check only (provisional) (2 starting-check questions)')).toBeTruthy()

    // Downloaded HTML export (via the real Download report button + sameSnapshot check) must carry the exact same immediate Resume guidance, unambiguous course scope and evidence-appropriate retention wording.
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:resume-parity')
    createObjectURL.mockClear()
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
    expect(html).toContain('74 topics in the course')
    expect(html).toContain('Grade 4 course topics')
    expect(html).not.toContain('74 reviewed Grade 4 topics')
    expect(html).not.toContain('Reviewed Grade 4 topics')
    expect(html).toContain('Two-digit multiplication retention · Not checked independently yet')
    expect(html).not.toContain('Waiting for delayed check')
    expect(html).toContain('Resume “Four-digit addition” where the learner left off.')
    expect(html).toContain('Later in Mathua\'s queue: Learn “Finding missing addends”')
    expect(html).toContain('Ask at home · Four-digit addition (optional)')
    expect(html).toContain('1 starting check only · 1 practiced · 35 not checked yet')
    expect(html).toContain('No independent checks on record')
    expect(html).toContain('Multiplication, division and factors: 1 starting check only · 22 not checked yet')
    expect(html).toContain('Addition and subtraction: 1 practiced · 13 not checked yet')
    expect(html).toContain('has starting-check results only (2 starting-check questions); not checked independently yet.')
    expect(html).toContain('Course total: 2 Grade 4 topics.')
    expect(html).toContain('Two-digit multiplication · Starting check only (provisional) (2 starting-check questions)')
    expect(html).not.toContain('everything it needs, you have done')
  })

  it('matches backend calculation-retention parity across missed-only, reasoning-only, pass-then-miss and older pass on screen and in HTML', async () => {
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:retention-parity')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    const baseWeekly = {
      window_start: '2026-12-13T00:00:00Z',
      as_of: '2026-12-20T00:00:00Z',
      helped: 0,
      corrections: 0,
      lantern_placement: 0,
      retention: {
        checks: 0,
        in_window: 0,
        state: 'waiting',
        summary: 'There is no delayed result on record yet.',
      },
      next: 'Continue Two-digit multiplication.',
      next_reason: 'Independent check recorded.',
      ask: 'How did you split the tens and ones?',
      offline: 'Sketch an area rectangle.',
    }

    const cases = [
      {
        student: 'missed-only-lantern',
        expected: 'Two-digit multiplication retention · No independent pass yet',
        forbidWaiting: true,
        payload: {
          dimensions: [
            { dimension: 'calculation', status: 'missed', question: '4 × 23', first: '83', attempts: 1, helped: 0, corrections: 0 },
            { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
            { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
          ],
          weekly: { ...baseWeekly, independent: 1, correct: 0 },
          topics: [],
          controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
        },
      },
      {
        student: 'reasoning-only-lantern',
        expected: 'Two-digit multiplication retention · Not checked independently yet',
        forbidWaiting: true,
        payload: {
          dimensions: [
            { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
            { dimension: 'reasoning', status: 'demonstrated', question: 'Split 4 × 23', first: 'split,3 × 4: 12,4 × 20: 80', attempts: 1, helped: 0, corrections: 0 },
            { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
          ],
          weekly: { ...baseWeekly, independent: 1, correct: 1 },
          topics: [],
          controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
        },
      },
      {
        student: 'calc-pass-then-miss-lantern',
        expected: 'Two-digit multiplication retention · No independent pass yet',
        forbidWaiting: true,
        payload: {
          dimensions: [
            { dimension: 'calculation', status: 'missed', question: '6 × 25', first: '120', attempts: 2, helped: 0, corrections: 0 },
            { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
            { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
          ],
          weekly: { ...baseWeekly, independent: 2, correct: 1 },
          topics: [],
          controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
        },
      },
      {
        student: 'older-calc-pass-lantern',
        expected: 'Two-digit multiplication retention · Waiting for delayed check',
        forbidWaiting: false,
        payload: {
          dimensions: [
            { dimension: 'calculation', status: 'demonstrated', question: '4 × 23', first: '92', attempts: 1, helped: 0, corrections: 0 },
            { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
            { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
          ],
          weekly: {
            ...baseWeekly,
            independent: 0,
            correct: 0,
            retention: {
              checks: 0,
              in_window: 0,
              state: 'waiting',
              summary: 'A delayed retention check is still pending.',
            },
          },
          topics: [],
          controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
        },
      },
    ]

    for (const tc of cases) {
      createObjectURL.mockClear()
      vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(tc.payload))
      const { unmount } = render(<LessonEvidence student={tc.student} parentToken="owner-tok" />)
      fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
      await screen.findByRole('region', { name: 'Learning summary' })
      fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
      expect(screen.getByText(tc.expected)).toBeTruthy()
      if (tc.forbidWaiting) {
        expect(screen.queryByText(/Waiting for delayed check/i)).toBeNull()
      }

      vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(tc.payload))
      fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
      await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
      const html = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
      expect(html).toContain(tc.expected)
      if (tc.student === 'reasoning-only-lantern') {
        const split = '3 × 4: 12 · 4 × 20: 80 (Factors and groups may appear in a different order.)'
        expect(document.body.textContent).toContain(split)
        expect(html).toContain(split)
      }
      expect(html).toContain('74 topics in the course')
      expect(html).not.toContain('74 reviewed Grade 4 topics')
      if (tc.forbidWaiting) {
        expect(html).not.toContain('Waiting for delayed check')
      }
      unmount()
    }
  })

  it('keeps partial calculation-only Lantern in progress rather than claiming whole-topic demonstrated or retained', async () => {
    const payload = {
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', question: '4 × 23', answer: '92', correct: true, attempts: 2, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-13T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 2,
        correct: 2,
        helped: 0,
        corrections: 0,
        lantern_placement: 0,
        retention: {
          checks: 1,
          in_window: 1,
          state: 'retained',
          summary: 'Retained on a delayed calculation check.',
          latest: { question: '6 × 25', answer: '150', correct: true, assisted: false, date: '2026-12-20' },
        },
        next: 'Continue Two-digit multiplication.',
        next_reason: 'Reasoning and application still need independent checks.',
        ask: 'How could you split 6 × 25 into easier parts?',
        offline: 'Sketch an area rectangle for 6 × 25.',
      },
      topics: [
        {
          concept_id: 'arith.add.four_digit',
          title: 'Four-digit addition',
          strand: 'Addition and subtraction',
          status: 'practiced',
          independent: 0,
          correct: 0,
          practice: 1,
          placement: 0,
        },
      ],
      strands: [
        { strand: 'Multiplication, division and factors', total: 23, retained: 0, demonstrated: 0, needs_attention: 0, practiced: 1, not_reached: 22 },
      ],
      controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))

    render(<LessonEvidence student="partial-lantern" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))

    expect(screen.getByText('Two-digit multiplication · In progress (details below)')).toBeTruthy()
    expect(screen.queryByText('Two-digit multiplication · Demonstrated independently (details below)')).toBeNull()
    expect(screen.queryByText('Two-digit multiplication · Retained across a week or more (details below)')).toBeNull()
  })

  it('scopes strength/gap dates to listed topics, removes ambiguous count wording and labels a single Lantern success precisely', async () => {
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:scoped-labels')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    const singleLanternPayload = {
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', question: 'What is 6 × 25?', first: '150', attempts: 1, helped: 0, corrections: 0, date: '2026-12-20' },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-13T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 1,
        correct: 1,
        helped: 0,
        corrections: 0,
        quiz_in_window: { calculation: true },
        retention: { checks: 0, in_window: 0, state: 'waiting', summary: 'A delayed retention check is still pending.' },
        next: 'Continue Two-digit multiplication.',
        next_reason: 'Reasoning and application still need independent checks.',
        ask: 'How did you split 6 × 25?',
        offline: 'Sketch an area rectangle for 6 × 25.',
      },
      topics: [
        { concept_id: 'arith.add.three_digit', title: 'Three-digit addition', strand: 'Addition and subtraction', status: 'retained', independent: 2, correct: 2, practice: 0, placement: 0, date: '2026-12-19' },
        { concept_id: 'arith.add.two_digit', title: 'Two-digit addition', strand: 'Addition and subtraction', status: 'needs_check', independent: 3, correct: 2, practice: 0, placement: 0, date: '2026-12-18' },
      ],
      strands: [
        { strand: 'Addition and subtraction', total: 14, retained: 1, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 12 },
        { strand: 'Multiplication, division and factors', total: 23, retained: 0, demonstrated: 0, needs_attention: 0, practiced: 1, not_reached: 22 },
      ],
      controls: { paused_until: '', placement_saved: true, last_action: '', last_action_at: '' },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(singleLanternPayload))
    const { unmount } = render(<LessonEvidence student="single-lantern-claim" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })
    expect(summary).toHaveTextContent('Latest check among listed retained or demonstrated topics · Dec 19, 2026.')
    expect(summary).toHaveTextContent('Latest check among listed topics needing attention · Dec 18, 2026.')
    expect(summary).toHaveTextContent('Two-digit multiplication · Quiz · In the last 7 days')
    expect(summary.textContent ?? '').not.toContain('Included in this count')

    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByRole('heading', { name: 'Calculation · Early check · 1 correct so far' })).toBeTruthy()
    expect(screen.queryByRole('heading', { name: 'Calculation · Demonstrated' })).toBeNull()

    createObjectURL.mockClear()
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(singleLanternPayload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
    expect(html).toContain('Latest check among listed retained or demonstrated topics · Dec 19, 2026.')
    expect(html).toContain('Latest check among listed topics needing attention · Dec 18, 2026.')
    expect(html).toContain('Two-digit multiplication · Quiz · In the last 7 days')
    expect(html).not.toContain('Included in this count')
    expect(html).toContain('Calculation · Early check · 1 correct so far')
    expect(html).not.toContain('Calculation · Demonstrated')
    unmount()

    // Teacher EXP-04 case: 2 active topics where 1 has an independent check and 1 has practice only
    // must keep active topics separate from independent check count with singular grammar on screen and HTML.
    const singularWeeklyPayload = {
      ...singleLanternPayload,
      course_weekly: {
        window_start: '2026-12-13T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 1,
        correct: 1,
        practice_items: 1,
        active_topics: 2,
      },
    }
    createObjectURL.mockClear()
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(singularWeeklyPayload))
    const { unmount: unmountSingular } = render(<LessonEvidence student="exp04-singular" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    expect(screen.getByTestId('course-weekly-movement')).toHaveTextContent(
      /2 active topics · 1 of 1 independent check correct · 1 practice item/,
    )
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(singularWeeklyPayload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const singularHtml = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
    expect(singularHtml).toContain('2 active topics · 1 of 1 independent check correct · 1 practice item')
    unmountSingular()

    // Attempt count alone cannot establish multiple successful independent checks.
    const multiLanternPayload = {
      ...singleLanternPayload,
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', question: 'What is 6 × 25?', first: '150', attempts: 2, helped: 0, corrections: 0, date: '2026-12-20' },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(multiLanternPayload))
    render(<LessonEvidence student="multi-lantern-claim" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByRole('heading', { name: 'Calculation · Latest independent check correct' })).toBeTruthy()
    expect(screen.queryByRole('heading', { name: 'Calculation · Demonstrated' })).toBeNull()
  })

  it('separates right, wrong and unknown starting-check counts on screen and downloaded HTML', async () => {
    const payload = {
      dimensions: [
        { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-13T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { checks: 0, in_window: 0, state: 'waiting', summary: 'No delayed check yet.' },
        next: 'Learn Place value to hundreds.',
      },
      topics: [
        {
          concept_id: 'arith.place.hundreds',
          title: 'Place value to hundreds',
          strand: 'Number and place value',
          status: 'needs_check',
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 0,
          placement_dont_know: 1,
        },
        {
          concept_id: 'arith.div.concept',
          title: 'What division means',
          strand: 'Multiplication and division',
          status: 'needs_check',
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 0,
          placement_dont_know: 2,
        },
        {
          concept_id: 'arith.add.carry',
          title: 'Addition with carrying',
          strand: 'Addition and subtraction',
          status: 'needs_check',
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 3,
          placement_correct: 1,
          placement_dont_know: 1,
          placement_retry: { retried: 1, corrected: 1, still_missed: 0 },
        },
        {
          concept_id: 'arith.place.tens',
          title: 'Place value to tens',
          strand: 'Number and place value',
          status: 'needs_check',
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_dont_know: 1,
        },
      ],
      strands: [
        { strand: 'Number and place value', total: 2, retained: 0, demonstrated: 0, needs_attention: 2, practiced: 0, not_reached: 0 },
        { strand: 'Multiplication and division', total: 1, retained: 0, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
        { strand: 'Addition and subtraction', total: 1, retained: 0, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
      ],
      controls: { paused_until: '', placement_clearable: false },
    }
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:g24-unknown')
    createObjectURL.mockClear()
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    render(<LessonEvidence student="g24-unknown-counts" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const summary = await screen.findByRole('region', { name: 'Learning summary' })
    expect(summary).toHaveTextContent("0 right, 1 wrong, 1 “I don't know” on starting check")
    expect(summary).toHaveTextContent("0 right, 0 wrong, 2 “I don't know” on starting check")
    expect(summary).toHaveTextContent("1 right (1 corrected on retry), 1 wrong, 1 “I don't know” on starting check")
    expect(summary).toHaveTextContent('2 starting-check questions')

    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
    expect(html).toContain("0 right, 1 wrong, 1 “I don't know” on starting check")
    expect(html).toContain("0 right, 0 wrong, 2 “I don't know” on starting check")
    expect(html).toContain("1 right (1 corrected on retry), 1 wrong, 1 “I don't know” on starting check")
    expect(html).toContain('2 starting-check questions')
  })

  it('names two-digit multiplication in retention heading when another topic is retained and in reverse', async () => {
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:retention-topic-name')
    createObjectURL.mockClear()
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    // 1. Place value retained (3/3) while two-digit multiplication is untouched.
    const pvRetained = {
      dimensions: [
        { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        window_start: '2026-12-01T00:00:00Z',
        as_of: '2026-12-20T00:00:00Z',
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        lantern_placement: 0,
        retention: { checks: 0, in_window: 0, state: 'waiting', summary: 'No delayed check yet.' },
        next: 'Continue Place value to tens.',
        next_reason: 'Keep steady.',
        ask: 'How many tens are in 47?',
        offline: 'Count dimes and pennies.',
      },
      topics: [
        { concept_id: 'arith.place.tens', title: 'Place value to tens', strand: 'Number and place value', status: 'retained', independent: 3, correct: 3, practice: 0, placement: 0, date: '2026-12-20' },
        {
          concept_id: 'geo.basic.points_lines',
          title: 'Points, lines and rays',
          strand: 'Geometry',
          status: 'needs_check',
          independent: 1,
          correct: 0,
          practice: 0,
          placement: 0,
          date: '2026-12-20',
          recent_misses: [{ question: 'Which figure extends forever in both directions?', answer: 'D (Point)', source: 'quiz', date: '2026-12-20' }],
        },
      ],
      strands: [
        { strand: 'Number and place value', total: 1, retained: 1, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 0 },
        { strand: 'Geometry', total: 1, retained: 0, demonstrated: 0, needs_attention: 1, practiced: 0, not_reached: 0 },
      ],
      controls: { paused_until: '', placement_clearable: false },
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(pvRetained))
    const first = render(<LessonEvidence student="pv-retained" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText('Two-digit multiplication retention · Not checked independently yet')).toBeTruthy()
    expect(screen.queryByText('Retention · Not checked independently yet')).toBeNull()
    expect(screen.getByText(/Response · D \(Point\) · Quiz/)).toBeTruthy()
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(pvRetained))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html1 = await readBlob(createObjectURL.mock.calls[0][0] as Blob)
    expect(html1).toContain('Two-digit multiplication retention · Not checked independently yet')
    expect(html1).not.toContain('>Retention · Not checked independently yet<')
    expect(html1).toContain('Response · D (Point) · Quiz')
    first.unmount()

    // 2. Reverse: two-digit multiplication retained while place value is untouched.
    const multRetained = {
      ...pvRetained,
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', question: '4 × 23', first: '92', attempts: 2, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0 },
      ],
      weekly: {
        ...pvRetained.weekly,
        independent: 2,
        correct: 2,
        retention: { checks: 2, in_window: 2, state: 'retained', summary: 'Retained across days.' },
      },
      topics: [
        { concept_id: 'arith.place.tens', title: 'Place value to tens', strand: 'Number and place value', status: 'untested', independent: 0, correct: 0, practice: 0, placement: 0 },
      ],
      strands: [
        { strand: 'Number and place value', total: 1, retained: 0, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 1 },
        { strand: 'Multiplication, division and factors', total: 1, retained: 1, demonstrated: 0, needs_attention: 0, practiced: 0, not_reached: 0 },
      ],
    }
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(multRetained))
    render(<LessonEvidence student="mult-retained" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Learning summary' })
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText('Two-digit multiplication retention · Retained on delayed check')).toBeTruthy()
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json(multRetained))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(2))
    const html2 = await readBlob(createObjectURL.mock.calls[1][0] as Blob)
    expect(html2).toContain('Two-digit multiplication retention · Retained on delayed check')
  })
})
