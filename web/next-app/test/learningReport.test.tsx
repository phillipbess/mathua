import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import { authedFetch } from '../lib/auth'

vi.mock('../lib/api', () => ({ API_BASE: '' }))
vi.mock('../lib/auth', () => ({ authedFetch: vi.fn() }))

const fetchReport = vi.mocked(authedFetch)
const check = {
  dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0,
  question: 'What is 25 × 6?', first: '150', date: '2026-12-01',
}
const pending = { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 }
const recent = {
  window_start: '2026-12-06T13:10:00Z', as_of: '2026-12-13T13:10:00Z',
  independent: 1, correct: 0, helped: 0, corrections: 0,
  retention: {
    state: 'needs_check', summary: 'The learner missed the later calculation. Earlier work is saved.',
    latest: { question: 'What is 27 × 6?', source: 'review', date: '2026-12-13', first: '127', correct: false },
    next_due: '2026-12-13',
  },
  next: 'Review “Addition” while the multiplication check stays open.',
  ask: 'How could you check both parts?', offline: 'Count equal rows of objects.',
}
const owner = {
  controls: {}, dimensions: [check, pending], weekly: { ...recent, method: 'my private note' },
  decision: { reason: 'Use familiar parts.', question: '6 rows of 42 lights?', first: '150', assisted: false },
}
const report = () => <LessonEvidence student="private-learner" parentToken="adult-secret" />
async function open(data: unknown) {
  fetchReport.mockResolvedValueOnce(Response.json(data))
  const view = render(report())
  fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
  await screen.findByRole('region', { name: 'Grade 4 learning progress' })
  return view
}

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

function expectedLocalStamp(raw: string): string {
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
    timeZoneName: 'short',
  }).format(new Date(raw))
}

function readBlob(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = reject
    reader.readAsText(blob)
  })
}

describe('local learning report', () => {
  it('explains scheduled reviews for a Lantern-only report', async () => {
    await open(owner)
    const summary = screen.getByRole('region', { name: 'Learning summary' })
    expect(summary).toHaveTextContent('Next scheduled review')
    expect(summary).toHaveTextContent('Mathua schedules reviews.')
  })

  it('describes the latest correct check without treating an earlier miss as extra success', async () => {
    await open({ ...owner, dimensions: [{ ...check, dimension: 'application', attempts: 2, corrections: 1 }] })
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText('Application · Latest independent check correct')).toBeInTheDocument()
  })

  beforeEach(() => vi.resetAllMocks())

  it('refreshes a parent snapshot without closing the report', async () => {
    await open(owner)
    fetchReport.mockResolvedValueOnce(Response.json({ ...owner, weekly: { ...recent, next: 'Start the next lesson.' } }))
    fireEvent.click(screen.getByRole('button', { name: 'Refresh report' }))
    expect(await screen.findByText(/Start the next lesson/)).toBeInTheDocument()
    expect(fetchReport).toHaveBeenCalledTimes(2)
  })
  afterEach(() => { cleanup(); vi.restoreAllMocks(); vi.unstubAllGlobals() })

  it('distinguishes the last quiz from a later miss and a different next task', async () => {
    await open(owner)
    const overview = screen.getByRole('region', { name: 'Learning summary' })
    expect(overview).toHaveTextContent('Grade 4 Mathematics Course')
    expect(overview).toHaveTextContent('Two-digit multiplication')
    const expectedStart = expectedLocalStamp(recent.window_start)
    const expectedAsOf = expectedLocalStamp(recent.as_of)
    expect(overview).toHaveTextContent(/Dec 6, 2026.*Dec 13, 2026/)
    expect(overview).toHaveTextContent(expectedStart)
    expect(overview).toHaveTextContent(expectedAsOf)
    expect(overview).not.toHaveTextContent('2026-12-13T13:10:00Z')
    expect(overview).not.toHaveTextContent('2026-12-13 13:10')
    if (!/\bUTC\b/.test(expectedAsOf)) {
      expect(overview).not.toHaveTextContent(/\bUTC\b/)
    }
    expect(overview).toHaveTextContent('1 needing attention')
    expect(screen.getByTestId('course-overview-attention')).toHaveTextContent('Needs attention now (1)')
    expect(overview).toHaveTextContent(/learner solved a calculation independently/i)
    expect(overview).toHaveTextContent(/missed the later calculation/)
    expect(overview).toHaveTextContent(recent.next)
    expect(overview).toHaveTextContent(recent.ask)
    expect(overview).not.toHaveTextContent(/\b(she|her|hers|he|his|him)\b/i)
    expect(screen.getByText('What is 25 × 6?')).not.toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText('What is 25 × 6?')).toBeVisible()
    expect(screen.getByText('Quiz · Dec 1, 2026')).toBeVisible()
    expect(screen.getByText('First response · 150')).toBeVisible()
    expect(screen.getByText(/127 · Missed on first try/)).toBeVisible()
    expect(screen.getByText('6 rows of 42 lights?')).toBeVisible()
  })

  it.each([false, true])('treats missing independent results as unknown with help set to %s', async helped => {
    const weekly = { ...recent, independent: 0, helped: Number(helped),
      retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
      example: helped ? { source: 'practice', assisted: true, question: 'What is 25 × 6?', correction: '150' } : undefined,
      next: 'Start the placement check to find the right starting point.' }
    await open({ controls: {}, dimensions: [{ ...pending, helped: Number(helped) }], weekly })
    const summary = screen.getByRole('region', { name: 'Learning summary' })
    expect(summary).toHaveTextContent(/not enough independent evidence/i)
    expect(summary).not.toHaveTextContent(/missed|mastered|retained|weak|0%|0 of 0/i)
    if (helped) expect(summary).toHaveTextContent(/with a clue/i)
  })

  it('states the limit of one result and a single miss without inferring a cause', async () => {
    await open({ controls: {}, dimensions: [{ ...check, status: 'missed', first: '123' }], weekly: {
      ...recent, retention: { state: 'waiting', summary: 'No delayed check yet.' },
    } })
    const area = screen.getByRole('region', { name: 'Learning summary' })
    expect(area).toHaveTextContent(/one answer|one miss/i)
    expect(area).not.toHaveTextContent(/pattern of|place value|careless|mastered|on track/i)
  })

  it('shows two distinct review misses with their original questions and preserves earlier quiz evidence', async () => {
    const retention = {
      ...recent.retention, previous: recent.retention.latest,
      latest: { ...recent.retention.latest, question: 'What is 28 × 6?', first: '128' },
      summary: 'The learner missed both of the last two independent review calculations.',
    }
    await open({ ...owner, weekly: { ...recent, independent: 2, retention } })
    expect(screen.getByText(retention.summary)).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    for (const [task, answer] of [['27', '127'], ['28', '128'], ['25', '150']]) {
      const question = screen.getByText('What is ' + task + ' × 6?')
      expect(question.parentElement).toHaveTextContent('First response · ' + answer)
    }
  })

  it.each([false, true])('uses the saved cutoff even when quiz dates match, counted %s', async included => {
    const { createObjectURL } = mockSave()
    const payload = { ...owner, dimensions: [{ ...check, date: '2026-12-06' }, pending], weekly: {
      ...recent, quiz_in_window: { calculation: included }, independent: included ? 2 : 1, correct: Number(included),
      retention: { ...recent.retention, checks: 1, in_window: 1 },
    } }
    await open(payload)
    const summary = screen.getByRole('region', { name: 'Learning summary' })
    const evidence = [
      'Last 7 days', included ? '1 of 2 correct independently' : '0 of 1 correct independently',
      included ? 'Quiz · In the last 7 days' : 'Quiz · Earlier than the last 7 days',
      'The learner solved a calculation independently on Dec 6, 2026.',
      'Latest calculation review · Dec 13, 2026', 'Missed on first try · In the last 7 days',
    ]
    for (const text of evidence) expect(summary).toHaveTextContent(text)
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    for (const text of evidence) expect(html).toContain(text)
  })

  it('separates two visible reviews from the full count after a fresh recovery', async () => {
    const retention = {
      checks: 3, in_window: 3, state: 'waiting',
      previous: { ...recent.retention.latest, question: 'What is 28 × 6?', first: '128' },
      latest: { ...recent.retention.latest, question: 'What is 29 × 6?', first: '174', correct: true },
      summary: 'Another check after time away will show whether the skill has lasted.',
    }
    await open({ ...owner, weekly: {
      ...recent, independent: 3, correct: 1, quiz_in_window: { calculation: false }, retention,
    } })
    const area = screen.getByRole('region', { name: 'Learning summary' })
    expect(area).toHaveTextContent('1 of 3 correct independently')
    expect(area).toHaveTextContent('Correct on first try · In the last 7 days')
    expect(area).not.toHaveTextContent(/retained/i)
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText('Most recent 2 of 3 reviews across this lesson')).toBeVisible()
    expect(screen.getByText('Previous review').parentElement).toHaveTextContent('128 · Missed on first try')
    expect(screen.getByText('Latest review').parentElement).toHaveTextContent('174 · Correct on first try')
  })

  it('keeps an older review out of an empty period and avoids guessing at missing dates', async () => {
    const week = { ...recent, independent: 0, retention: { ...recent.retention, checks: 1, in_window: 0,
      latest: { ...recent.retention.latest, date: '2026-11-29' } } }
    await open({ ...owner, dimensions: [{ ...check, date: undefined }], weekly: week })
    const area = screen.getByRole('region', { name: 'Learning summary' })
    expect(area).toHaveTextContent('No independent checks in Two-digit multiplication during this period.')
    expect(area).toHaveTextContent('Latest calculation review · Nov 29, 2026')
    expect(area).toHaveTextContent('Missed on first try · Earlier than the last 7 days')
    expect(area).not.toHaveTextContent(/Quiz · (In the last 7 days|Earlier than the last 7 days|Included|Outside)|Invalid Date/)
  })

  it('warns about dates beyond the report without inventing an error by the learner', async () => {
    const { createObjectURL } = mockSave()
    const payload = { ...owner, weekly: { ...owner.weekly, future_answers: true } }
    await open(payload)
    const warning = 'Some answers are dated after this report. They are saved and left out of these results. Check the device clock.'
    expect(screen.getByRole('region', { name: 'Learning summary' })).toHaveTextContent(warning)
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    expect(await readBlob(createObjectURL.mock.calls[0][0])).toContain(warning)
  })

  it('declines to infer zero from unavailable or incomplete history', async () => {
    await open({ controls: {}, weekly: { ...recent, correct: undefined } })
    expect(screen.getByText(/history is incomplete/i)).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Download report' })).toBeNull()
    expect(document.body).not.toHaveTextContent('0 independent')
  })

  it('uses the audited owner request and saves only the safe text from this snapshot', async () => {
    const { createObjectURL, revokeObjectURL, click } = mockSave()
    const print = vi.spyOn(window, 'print').mockImplementation(() => {})
    const payload = { ...owner, weekly: { ...owner.weekly, offline: '2 < 3. <img src="bad">' } }
    await open(payload)
    const exported = { ...payload, decision: { reason: payload.decision.reason, assisted: false } }
    fetchReport.mockResolvedValueOnce(Response.json(exported))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const [path, init] = fetchReport.mock.calls[1]
    expect(path).toBe('/api/admin/lantern/controls')
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer adult-secret')
    expect(init?.withoutSession).toBe(true)
    expect(JSON.parse(String(init?.body))).toEqual({ student_id: 'private-learner', action: 'export' })
    const file = await readBlob(vi.mocked(createObjectURL).mock.calls[0][0])
    const doc = new DOMParser().parseFromString(file, 'text/html')
    expect(doc.querySelector('script,form,input,a,iframe,img,link,button')).toBeNull()
    expect(file).toContain("default-src 'none'")
    expect(file).not.toMatch(/my private note|adult-secret|private-learner|42 lights|Owner controls|Pause lessons|Next question/)
    const text = doc.body.textContent!
    for (const field of ['Grade 4 Mathematics Course', 'Two-digit multiplication', 'Dec 13, 2026', 'What is 25 × 6?', 'First response · 150',
      'What is 27 × 6?', '127 · Missed on first try', recent.next, recent.ask, '2 < 3. <img src="bad">']) {
      expect(text).toContain(field)
    }
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:local')
    fetchReport.mockResolvedValueOnce(Response.json(exported))
    fireEvent.click(screen.getByRole('button', { name: 'Print or save PDF' }))
    await waitFor(() => expect(print).toHaveBeenCalledTimes(1))
  })

  it('refuses a stale download and keeps the displayed snapshot unchanged', async () => {
    const { click } = mockSave()
    await open(owner)
    fetchReport.mockResolvedValueOnce(Response.json({ ...owner, weekly: { ...recent, independent: 2 } }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/reopen/i)
    expect(click).not.toHaveBeenCalled()
  })

  it('includes reviewed topic evidence statuses in the readable export and rejects stale topics', async () => {
    const { createObjectURL, click } = mockSave()
    const topics = [
      { concept_id: 'arith.mult.tables', title: 'Times tables 1 to 12', status: 'demonstrated', independent: 8, correct: 6, recent_streak: 2, practice: 0, placement: 0, date: '2026-12-13' },
      { concept_id: 'arith.sub.zeros', title: 'Subtracting across zeros', status: 'mixed', independent: 5, correct: 3, recent_streak: 3, practice: 3, placement: 0, date: '2026-12-13' },
      { concept_id: 'arith.div.basic', title: 'Basic division facts', status: 'limited', independent: 2, correct: 2, recent_streak: 2, practice: 0, placement: 0, date: '2026-12-13' },
      { concept_id: 'arith.mult.2_5_10', title: 'Multiplying by 2, 5 and 10', status: 'retained', independent: 3, correct: 3, recent_streak: 3, practice: 0, placement: 0, date: '2026-12-13' },
    ]
    const payload = { ...owner, topics }
    await open(payload)
    fetchReport.mockResolvedValueOnce(Response.json({ ...payload, decision: { reason: payload.decision.reason, assisted: false } }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('Times tables 1 to 12 · Demonstrated independently (6 of 8 independent) · Dec 13, 2026')
    expect(html).toContain('Subtracting across zeros · Mixed results · needs consistent checks (3 of 5 independent · 3 practice · latest 3 correct) · Dec 13, 2026')
    expect(html).toContain('Basic division facts · Limited evidence · needs fresh problems (2 of 2 independent) · Dec 13, 2026')
    expect(html).toContain('Multiplying by 2, 5 and 10 · Retained across a week or more (3 of 3 independent) · Dec 13, 2026')
    const expectedAsOf = expectedLocalStamp(recent.as_of)
    expect(html).not.toContain('Other reviewed Grade 4 topics')
    expect(html).toContain('2 needing attention')
    expect(html).toContain('Needs attention now (2)')
    expect(html).toContain(expectedAsOf)
    expect(html).not.toContain('2026-12-13T13:10:00Z')
    expect(html).not.toContain('2026-12-13 13:10')
    if (!/\bUTC\b/.test(expectedAsOf)) {
      expect(html).not.toContain('UTC')
    }
    fetchReport.mockResolvedValueOnce(Response.json({
      ...payload,
      decision: { reason: payload.decision.reason, assisted: false },
      topics: [{ ...topics[0], status: 'retained' }, topics[1], topics[2]],
    }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/reopen/i)
    expect(click).toHaveBeenCalledTimes(1)
  })

  it('clarifies Lantern scope and surfaces other reviewed Grade 4 topics in the opening summary', async () => {
    const { createObjectURL, click } = mockSave()
    const payload = {
      controls: {},
      dimensions: [{ dimension: 'calculation', status: 'unknown', attempts: 0, helped: 0, corrections: 0 }],
      weekly: {
        ...recent,
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
        next: 'Review “Subtracting across zeros”.',
      },
      topics: [
        { concept_id: 'arith.place.hundreds', title: 'Place value to hundreds', status: 'demonstrated', independent: 3, correct: 3, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.sub.zeros', title: 'Subtracting across zeros', status: 'mixed', independent: 5, correct: 3, recent_streak: 3, practice: 2, placement: 0, date: '2026-12-13' },
      ],
    }
    await open(payload)
    const area = screen.getByRole('region', { name: 'Learning summary' })
    expect(area).toHaveTextContent('Grade 4 Mathematics Course')
    expect(area).toHaveTextContent('74 topics in the course')
    expect(area).not.toHaveTextContent('74 reviewed Grade 4 topics')
    expect(area).toHaveTextContent('1 demonstrated · 1 needing attention')
    expect(area).toHaveTextContent('2 Grade 4 topics have independent checks on record.')
    expect(area).toHaveTextContent('Demonstrated independently: Place value to hundreds (3/3).')
    expect(area).toHaveTextContent('Needs attention: Subtracting across zeros — mixed results · needs consistent checks (3/5, latest 3 correct).')
    expect(area).toHaveTextContent('Two-digit multiplication has not been checked independently yet.')
    expect(area).toHaveTextContent('No independent checks in Two-digit multiplication during this period.')
    expect(area).not.toHaveTextContent(recent.ask)
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('Grade 4 Mathematics Course')
    expect(html).toContain('74 topics in the course')
    expect(html).toContain('Grade 4 course topics')
    expect(html).toContain('<h3>Not checked yet (1 topic)</h3>')
    expect(html).not.toContain('74 reviewed Grade 4 topics')
    expect(html).not.toContain('Reviewed Grade 4 topics')
    expect(html).toContain('Two-digit multiplication retention · Not checked independently yet')
    expect(html).not.toContain('Waiting for delayed check')
    expect(html).toContain('Demonstrated independently: Place value to hundreds (3/3).')
    expect(html).not.toContain(recent.ask)
  })

  it('reconciles independent-checked topic count with Lantern once and preserves older Lantern-only counts', async () => {
    const { createObjectURL, click } = mockSave()
    const combinedPayload = {
      controls: {},
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: '4 × 23', first: '92' },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        ...recent,
        independent: 1,
        correct: 1,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'A delayed retention check is still pending.' },
      },
      topics: [
        { concept_id: 'arith.place.hundreds', title: 'Place value to hundreds', status: 'demonstrated', independent: 3, correct: 3, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.sub.zeros', title: 'Subtracting across zeros', status: 'mixed', independent: 5, correct: 3, recent_streak: 3, practice: 2, placement: 0, date: '2026-12-13' },
      ],
    }
    const { unmount } = render(report())
    fetchReport.mockResolvedValueOnce(Response.json(combinedPayload))
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    const combinedArea = await screen.findByRole('region', { name: 'Learning summary' })
    expect(combinedArea).toHaveTextContent('3 Grade 4 topics have independent checks on record.')
    fetchReport.mockResolvedValueOnce(Response.json(combinedPayload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const combinedHtml = await readBlob(createObjectURL.mock.calls[0][0])
    expect(combinedHtml).toContain('3 Grade 4 topics have independent checks on record.')
    expect(combinedHtml).toContain('Two-digit multiplication retention · Waiting for delayed check')
    unmount()

    const olderLanternOnly = {
      controls: {},
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: '6 × 25', first: '150' },
      ],
      weekly: {
        ...recent,
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'A delayed retention check is still pending.' },
      },
      topics: [],
    }
    await open(olderLanternOnly)
    const olderArea = screen.getByRole('region', { name: 'Learning summary' })
    expect(olderArea).toHaveTextContent('1 Grade 4 topic has independent checks on record.')
    expect(olderArea).not.toHaveTextContent('No independent checks on record across the Grade 4 course yet.')
  })

  it('localizes topic, quiz and review dates from saved RFC3339 instants in both UI and HTML export', async () => {
    const { createObjectURL, click } = mockSave()
    const instant = '2026-12-04T03:12:11Z'
    const expectedLocalDay = new Date(instant).toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
    })
    const payload = {
      ...owner,
      dimensions: [{ ...check, date: '2026-12-04', timestamp: instant }, pending],
      weekly: {
        ...recent,
        retention: {
          ...recent.retention,
          latest: { ...recent.retention.latest, date: '2026-12-04', timestamp: instant },
        },
      },
      topics: [
        {
          concept_id: 'arith.sub.zeros',
          title: 'Subtracting across zeros',
          status: 'demonstrated',
          independent: 3,
          correct: 3,
          recent_streak: 3,
          practice: 2,
          placement: 0,
          date: '2026-12-04',
          timestamp: instant,
        },
      ],
    }
    await open(payload)
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    expect(screen.getByText(new RegExp(`Subtracting across zeros.*${expectedLocalDay}`))).toBeVisible()
    expect(screen.getByText(`Quiz · ${expectedLocalDay}`)).toBeVisible()
    fetchReport.mockResolvedValueOnce(Response.json({ ...payload, decision: { reason: payload.decision.reason, assisted: false } }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain(`Subtracting across zeros · Demonstrated independently (3 of 3 independent · 2 practice) · ${expectedLocalDay}`)
    expect(html).toContain(`Quiz · ${expectedLocalDay}`)
  })

  it('never completes an export after the report locks', async () => {
    const { click } = mockSave()
    const view = await open(owner)
    let reply!: (data: Response) => void
    fetchReport.mockReturnValueOnce(new Promise(resolve => { reply = resolve }))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    view.unmount()
    await act(async () => { reply(Response.json(owner)) })
    expect(click).not.toHaveBeenCalled()
  })

  it('keeps a matched retry provisional and leaves the unresolved topic visible on screen and in the saved report', async () => {
    const { click, createObjectURL } = mockSave()
    const correction = { corrected: 1, all_misses_corrected: true }
    const common = {
      strand: 'Number and place value', status: 'placement', independent: 0, correct: 0,
      practice: 0, placement: 3, placement_correct: 2, date: '2026-12-21',
    }
    const payload = {
      ...owner,
      weekly: { ...recent, lantern_placement: 2, lantern_placement_correct: 1, lantern_placement_retry: correction },
      topics: [
        { ...common, concept_id: 'arith.round.thousands', title: 'Rounding multi-digit numbers', placement_retry: correction },
        { ...common, concept_id: 'arith.round.hundreds', title: 'Rounding to hundreds' },
        { ...common, concept_id: 'arith.add.single', title: 'Single-digit addition', placement: 4,
          placement_retry: { corrected: 1, all_misses_corrected: false } },
      ],
    }
    await open(payload)
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const doc = new DOMParser().parseFromString(await readBlob(createObjectURL.mock.calls[0][0]), 'text/html')
    for (const root of [document.body, doc.body]) {
      const text = root.textContent ?? ''
      expect(text).toContain('2 of 3 starting-check attempts right, 1 corrected on retry')
      expect(text).toContain('1 of 2 starting-check attempts right, 1 corrected on retry')
      const revisit = Array.from(root.querySelectorAll('p')).find(p => p.textContent?.includes('Starting check items to revisit'))
      expect(revisit?.textContent).not.toContain('Rounding multi-digit numbers')
      expect(revisit?.textContent).toContain('Rounding to hundreds')
      expect(revisit?.textContent).toContain('Single-digit addition')
      expect(text).not.toMatch(/Cleared on starting check[^.]*Rounding multi-digit numbers/)
    }
  })

  it('keeps explicit uncertainty distinct on screen and in the downloaded starting check summary', async () => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      weekly: { ...recent, lantern_placement: 1, lantern_placement_correct: 0, lantern_placement_dont_know: 1 },
      course_weekly: {
        window_start: recent.window_start, as_of: recent.as_of, independent: 0, correct: 0,
        active_topics: 0, practice_items: 0, placement_items: 3, placement_correct: 0,
        placement_dont_know: 2, placement_topics: 2,
      },
      topics: [
        {
          concept_id: 'arith.sub.single', title: 'Single-digit subtraction',
          strand: 'Addition and subtraction', status: 'placement', independent: 0, correct: 0,
          practice: 0, placement: 2, placement_correct: 0, placement_dont_know: 1, date: '2026-12-21',
        },
        {
          concept_id: 'arith.add.carry', title: 'Addition with carrying',
          strand: 'Addition and subtraction', status: 'placement', independent: 0, correct: 0,
          practice: 0, placement: 2, placement_correct: 0, placement_dont_know: 2, date: '2026-12-21',
        },
        {
          concept_id: 'arith.round.hundreds', title: 'Rounding to hundreds',
          strand: 'Number and place value', status: 'placement', independent: 0, correct: 0,
          practice: 0, placement: 3, placement_correct: 1, placement_dont_know: 1,
          placement_retry: { corrected: 1, all_misses_corrected: true }, date: '2026-12-21',
        },
        {
          concept_id: 'arith.place.tens', title: 'Tens and ones place value',
          strand: 'Number and place value', status: 'placement', independent: 0, correct: 0,
          practice: 0, placement: 2, date: '2026-12-21',
        },
      ],
    }
    await open(payload)
    const mixed = "0 right, 1 wrong, 1 “I don't know” on starting check"
    const allUnsure = "0 right, 0 wrong, 2 “I don't know” on starting check"
    const retryUnsure = "1 right (1 corrected on retry), 1 wrong, 1 “I don't know” on starting check"
    const legacyMissing = '2 starting-check questions'
    const week = "2 “I don't know”"
    for (const expected of [mixed, allUnsure, retryUnsure, legacyMissing, week]) {
      expect(document.body).toHaveTextContent(expected)
    }
    expect(document.body).not.toHaveTextContent('missed 2 of 2')
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    const doc = new DOMParser().parseFromString(html, 'text/html')
    for (const expected of [mixed, allUnsure, retryUnsure, legacyMissing, week]) {
      expect(doc.body.textContent).toContain(expected)
    }
    expect(doc.body.textContent).not.toContain('missed 1 of 1')
  })

  it('keeps starting-check outcomes alongside newer work for every topic on screen and in HTML', async () => {
    const { createObjectURL, click } = mockSave()
    const payload = {
      ...owner,
      weekly: { ...recent, lantern_placement: 2, lantern_placement_correct: 1, lantern_placement_dont_know: 1 },
      topics: [
        { concept_id: 'arith.add.single', title: 'Single-digit addition', strand: 'Addition and subtraction',
          status: 'practiced', independent: 0, correct: 0, practice: 3, practice_correct: 2, placement: 2, placement_correct: 2 },
        { concept_id: 'arith.add.double', title: 'Two-digit addition', strand: 'Addition and subtraction',
          status: 'demonstrated', independent: 2, correct: 2, practice: 3, placement: 1, placement_correct: 0 },
      ],
    }
    const view = await open(payload)
    const checkRows = (root: ParentNode) => {
      const rows = Array.from(root.querySelectorAll('p'), el => el.textContent ?? '')
      expect(rows.some(row => row.startsWith('Single-digit addition ·') && row.includes('got 2 of 2 right on starting check') && row.includes('2 of 3 right in practice'))).toBe(true)
      expect(rows.some(row => row.startsWith('Two-digit addition ·') && row.includes('missed 1 of 1 on starting check') && row.includes('2 of 2 independent'))).toBe(true)
      expect(rows.some(row => row.startsWith('Two-digit multiplication ·') && row.includes("1 right, 0 wrong, 1 “I don't know” on starting check"))).toBe(true)
    }
    checkRows(view.container)
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    checkRows(new DOMParser().parseFromString(html, 'text/html'))
  })

  it('distinguishes missed vs passed starting-check topics, includes starting check in weekly activity and uses local pause wording', async () => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      dimensions: [
        { dimension: 'component' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'calculation' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        ...recent,
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        example: undefined,
        lantern_placement: 2,
        lantern_placement_correct: 2,
        lantern_placement_timestamp: '2026-12-21T17:00:00Z',
        sky_estimated_ids: ['arith.add.single', 'arith.sub.single'],
        retention: { checks: 0, in_window: 0, state: 'waiting' as const, summary: 'No delayed check yet.' },
        next: 'Resume “Subtracting across zeros” where the learner left off.',
      },
      course_weekly: {
        window_start: recent.window_start,
        as_of: recent.as_of,
        independent: 0,
        correct: 0,
        active_topics: 1,
        practice_items: 3,
        placement_items: 20,
        placement_correct: 16,
        placement_topics: 12,
      },
      topics: [
        {
          concept_id: 'arith.sub.zeros',
          title: 'Subtracting across zeros',
          strand: 'Addition and subtraction',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 0,
          date: '2026-12-21',
        },
        {
          concept_id: 'frac.ops.compare',
          title: 'Comparing fractions',
          strand: 'Fractions and decimals',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 1,
          date: '2026-12-21',
        },
        {
          concept_id: 'arith.sub.borrow',
          title: 'Subtraction with regrouping',
          strand: 'Addition and subtraction',
          status: 'practiced' as const,
          independent: 0,
          correct: 0,
          practice: 3,
          practice_correct: 2,
          placement: 1,
          placement_correct: 0,
          recall_state: 'soon' as const,
          next_review_due: '2026-12-22',
          date: '2026-12-21',
        },
        {
          concept_id: 'arith.place.hundreds',
          title: 'Place value to hundreds',
          strand: 'Number and place value',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 2,
          date: '2026-12-21',
        },
      ],
    }

    await open(payload)
    const summaryRegion = screen.getByRole('region', { name: 'Learning summary' })
    expect(summaryRegion).toHaveTextContent('Starting check items to revisit: Subtracting across zeros (missed 2 of 2 on starting check), Comparing fractions (1 of 2 right on starting check).')
    expect(screen.getByTestId('course-practiced-pending')).toHaveTextContent('Practiced, awaiting an independent check: Subtraction with regrouping (missed 1 of 1 on starting check; 2 of 3 right in practice).')
    expect(screen.getByTestId('course-placement-passed')).toHaveTextContent('Cleared on starting check (provisional, not yet checked independently): Place value to hundreds (2/2), Two-digit multiplication (2/2).')
    expect(screen.getByTestId('course-practiced-pending')).not.toHaveTextContent('Place value to hundreds')
    expect(summaryRegion).toHaveTextContent('16 of 20 starting-check questions right across 12 topics · 3 practice items across 1 topic')
    expect(summaryRegion).not.toHaveTextContent('(The Lantern Observatory)')
    expect(screen.getByLabelText('Pause until')).toBeInTheDocument()
    expect(screen.queryByText(/Pause until \(UTC date\)/i)).toBeNull()

    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('Starting check items to revisit: Subtracting across zeros (missed 2 of 2 on starting check), Comparing fractions (1 of 2 right on starting check).')
    expect(html).toContain('Practiced, awaiting an independent check: Subtraction with regrouping (missed 1 of 1 on starting check; 2 of 3 right in practice).')
    expect(html).toContain('Cleared on starting check (provisional, not yet checked independently): Place value to hundreds (2/2), Two-digit multiplication (2/2).')
    expect(html).toContain('Place value to hundreds · Starting check only (provisional) (got 2 of 2 right on starting check)')
    const skyNote = 'Night Sky also charts 2 topics estimated from the starting check. They stay under Not checked yet until there is direct work.'
    const pairedDates = /review soon · Dec 22, 2026\) · Last activity Dec 21, 2026/
    const reviewPlan = 'Mathua schedules reviews. Your child can choose Open review when it appears on Home. No parent setup is needed.'
    expect(screen.getByText(reviewPlan)).toBeInTheDocument()
    expect(html.split(reviewPlan)).toHaveLength(2)
    expect(screen.getByRole('heading', { name: 'What to check next' })).toBeInTheDocument()
    expect(html).toContain('What to check next')
    expect(screen.getByText(pairedDates)).toBeInTheDocument()
    expect(html).toMatch(pairedDates)
    expect(screen.getByText(skyNote)).toBeInTheDocument()
    expect(html).toContain(skyNote)
    const placementLine = 'Two-digit multiplication · Starting check only (provisional) (got 2 of 2 right on starting check) · Dec 21, 2026'
    expect(screen.getByText(placementLine)).toBeInTheDocument()
    expect(html).toContain(placementLine)
    expect(html).not.toContain('(The Lantern Observatory)')
  })

  it('keeps legacy or zero-count placement topics neutral and omits practiced line when none practiced', async () => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      dimensions: [
        { dimension: 'component' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'calculation' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'application' as const, status: 'unknown' as const, attempts: 0, helped: 0, corrections: 0 },
      ],
      weekly: {
        ...recent,
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        example: undefined,
        retention: { checks: 0, in_window: 0, state: 'waiting' as const, summary: 'No delayed check yet.' },
        next: 'Start “Rounding to hundreds”.',
      },
      topics: [
        {
          concept_id: 'arith.round.hundreds',
          title: 'Rounding to hundreds',
          strand: 'Number and place value',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          date: '2026-12-21',
        },
        {
          concept_id: 'arith.round.thousands',
          title: 'Rounding to thousands',
          strand: 'Number and place value',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 0,
          placement_correct: 0,
          date: '2026-12-21',
        },
        {
          concept_id: 'arith.place.hundreds',
          title: 'Place value to hundreds',
          strand: 'Number and place value',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 0,
          date: '2026-12-21',
        },
      ],
    }

    await open(payload)
    expect(screen.queryByTestId('course-practiced-pending')).toBeNull()
    expect(screen.queryByTestId('course-placement-passed')).toBeNull()
    const other = screen.getByTestId('course-placement-other')
    expect(other).toHaveTextContent(
      'Starting check only (provisional, not yet checked independently): Rounding to hundreds (2 starting-check questions), Rounding to thousands, Place value to hundreds.',
    )
    expect(other).not.toHaveTextContent('0/0')
    expect(other).not.toHaveTextContent('0 checked')
    expect(other).not.toHaveTextContent('Cleared on starting check')

    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain(
      'Starting check only (provisional, not yet checked independently): Rounding to hundreds (2 starting-check questions), Rounding to thousands, Place value to hundreds.',
    )
    expect(html).not.toContain('Practiced, awaiting an independent check:')
    expect(html).not.toContain('Cleared on starting check')
    expect(html).not.toContain('(0/0)')
    expect(html).not.toContain('(0 checked)')
  })

  it('separates shared practice method from quiz example and reports guided Lantern walls once on screen and HTML', async () => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      weekly: {
        ...recent,
        independent: 2,
        correct: 2,
        helped: 0,
        corrections: 0,
        guided_items: 2,
        method: '6 x 20 = 120 and 6 x 6 = 36',
        method_prompt: '6 × 26',
        example: {
          question: 'A baker packs 6 trays of 25 muffins. How many muffins in all?',
          answer: '150',
          correct: true,
        },
        retention: { checks: 0, in_window: 0, state: 'waiting' as const, summary: 'No delayed check yet.' },
        next: 'Continue with Subtracting across zeros.',
      },
      course_weekly: {
        active_topics: 1,
        independent: 0,
        correct: 0,
        practice_items: 3,
      },
      topics: [
        {
          concept_id: 'arith.sub.zeros',
          title: 'Subtracting across zeros',
          strand: 'Addition and subtraction',
          status: 'practiced' as const,
          independent: 0,
          correct: 0,
          practice: 3,
          date: '2026-12-22',
        },
      ],
    }

    await open(payload)
    // Practice walls counted once in Course activity with accurate label for unassisted or guided practice.
    expect(screen.getByTestId('course-weekly-movement')).toHaveTextContent('2 Two-digit multiplication practice walls (overall)')
    expect(screen.getAllByText(/2 Two-digit multiplication practice walls \(overall\)/i)).toHaveLength(1)

    // Expand supporting work: shared practice method is its own block tied to 6 × 26, never inside the muffin quiz.
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    const methodBlock = await screen.findByTestId('shared-practice-method')
    expect(methodBlock).toHaveTextContent('Shared method (practice · 6 × 26)')
    expect(methodBlock).toHaveTextContent('6 x 20 = 120 and 6 x 6 = 36')
    expect(methodBlock).toHaveTextContent('omitted from downloaded and printed copies for privacy')

    // Downloaded HTML includes practice wall count once and omits Shared method per privacy rule.
    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html.match(/2 Two-digit multiplication practice walls \(overall\)/g)?.length).toBe(1)
    expect(html).not.toContain('Shared method')
    expect(html).not.toContain('6 x 20 = 120 and 6 x 6 = 36')
  })

  it.each([false, true])('reports a single unassisted Lantern practice wall once with prior independent work %s', async prior => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      dimensions: prior ? owner.dimensions : [{ ...pending, dimension: 'calculation' }, pending],
      weekly: {
        ...recent,
        independent: 0,
        correct: 0,
        helped: 0,
        corrections: 0,
        guided_items: 1,
        example: undefined,
        retention: { checks: 0, in_window: 0, state: 'waiting' as const, summary: 'No delayed check yet.' },
        next: 'Continue with Two-digit multiplication.',
      },
      course_weekly: undefined,
      topics: [{ concept_id: 'arith.add.single', title: 'Single-digit addition', status: 'placement', independent: 0, correct: 0, practice: 0, placement: 1 }],
    }

    await open(payload)
    fireEvent.click(screen.getByRole('button', { name: 'Show supporting work' }))
    const status = prior ? 'Two-digit multiplication · In progress (details below)' : 'Two-digit multiplication · Practiced · needs an independent check'
    expect(screen.getByText(status)).toBeVisible()
    expect(Boolean(screen.queryByText(/No independent checks on record/))).toBe(!prior)
    expect(screen.getAllByText(/1 Two-digit multiplication practice wall completed \(overall\)\./i)).toHaveLength(1)
    expect(screen.queryByText(/guided Two-digit multiplication/i)).toBeNull()

    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain(status)
    expect(html.match(/1 Two-digit multiplication practice wall completed \(overall\)\./g)?.length).toBe(1)
  })

  it('EU-05: distinguishes starting-check attempts from distinct questions when retries occurred on screen and HTML', async () => {
    const { click, createObjectURL } = mockSave()
    const payload = {
      ...owner,
      course_weekly: {
        window_start: '2026-12-18',
        as_of: '2026-12-25',
        independent: 0,
        correct: 0,
        active_topics: 0,
        practice_items: 0,
        placement_items: 21,
        placement_questions: 20,
        placement_correct: 19,
        placement_topics: 12,
      },
      topics: [
        {
          concept_id: 'arith.mult.double',
          title: 'Multiply by a one-digit number',
          strand: 'Multiplication, division and factors',
          status: 'placement' as const,
          independent: 0,
          correct: 0,
          practice: 0,
          placement: 2,
          placement_correct: 1,
          date: '2026-12-25',
        },
      ],
    }

    await open(payload)
    const weekly = screen.getByTestId('course-weekly-movement')
    expect(weekly).toHaveTextContent('19 of 21 starting-check attempts right (20 questions) across 12 topics')
    expect(weekly).not.toHaveTextContent('19 of 21 starting-check questions right')

    fetchReport.mockResolvedValueOnce(Response.json(payload))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1))
    const html = await readBlob(createObjectURL.mock.calls[0][0])
    expect(html).toContain('19 of 21 starting-check attempts right (20 questions) across 12 topics')
    expect(html).not.toContain('19 of 21 starting-check questions right')
  })

  it('BLIND-HOUSEHOLD Finding 4: distinguishes sibling HTML exports by privacy-safe profile_code and filename without raw identifiers', async () => {
    const { createObjectURL } = mockSave()
    const downloads: string[] = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      downloads.push(this.download)
    })

    const siblingA = { ...owner, profile_code: 'A1B2' }
    const siblingB = { ...owner, profile_code: '9F04' }

    fetchReport.mockResolvedValueOnce(Response.json(siblingA))
    const viewA = render(<LessonEvidence student="raw-student-id-alpha" parentToken="adult-secret" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Grade 4 learning progress' })
    expect(screen.getByText('Profile A1B2')).toBeVisible()

    fetchReport.mockResolvedValueOnce(Response.json(siblingA))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(downloads).toHaveLength(1))
    expect(screen.getByText(/learning-report-profile-a1b2\.html/)).toBeVisible()
    const htmlA = await readBlob(createObjectURL.mock.calls[0][0])
    viewA.unmount()

    fetchReport.mockResolvedValueOnce(Response.json(siblingB))
    render(<LessonEvidence student="raw-student-id-beta" parentToken="adult-secret" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    await screen.findByRole('region', { name: 'Grade 4 learning progress' })
    expect(screen.getByText('Profile 9F04')).toBeVisible()

    fetchReport.mockResolvedValueOnce(Response.json(siblingB))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    await waitFor(() => expect(downloads).toHaveLength(2))
    expect(screen.getByText(/learning-report-profile-9f04\.html/)).toBeVisible()
    const htmlB = await readBlob(createObjectURL.mock.calls[1][0])

    expect(downloads).toEqual(['learning-report-profile-a1b2.html', 'learning-report-profile-9f04.html'])
    expect(htmlA).toContain('<title>Nightfall · Learning report · Profile A1B2</title>')
    expect(htmlA).toContain('<p>Profile A1B2</p>')
    expect(htmlB).toContain('<title>Nightfall · Learning report · Profile 9F04</title>')
    expect(htmlB).toContain('<p>Profile 9F04</p>')
    expect(htmlA).not.toBe(htmlB)
    for (const doc of [htmlA, htmlB]) {
      for (const secret of ['raw-student-id-alpha', 'raw-student-id-beta', 'adult-secret', '<script']) {
        expect(doc).not.toContain(secret)
      }
    }

    // Mismatched profile_code on export is rejected by sameSnapshot.
    fetchReport.mockResolvedValueOnce(Response.json(siblingA))
    fireEvent.click(screen.getByRole('button', { name: 'Download report' }))
    expect(await screen.findByText(/The report has changed/)).toBeVisible()
  })
})
