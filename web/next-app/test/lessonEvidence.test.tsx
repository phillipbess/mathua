import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, within } from '@testing-library/react'
import LessonEvidence from '../app/admin/users/LessonEvidence'
import { authedFetch } from '../lib/auth'

vi.mock('../lib/api', () => ({ API_BASE: '' }))
vi.mock('../lib/auth', () => ({ authedFetch: vi.fn() }))

const rows = [
  { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 1, corrections: 1 },
  { dimension: 'reasoning', status: 'missed', attempts: 1, helped: 0, corrections: 1, question: 'Which expression?', first: 'split,5 × 20: 30,5 × 6: 100' },
  { dimension: 'application', status: 'demonstrated', attempts: 2, helped: 0, corrections: 0, first: '154' },
]

describe('private lesson progress', () => {
  beforeEach(() => vi.resetAllMocks())

  it('fetches on request, shows first responses and keeps corrections separate', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({ dimensions: rows }))
    const view = render(<LessonEvidence key="first" student="first" />)
    expect(authedFetch).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    expect(await screen.findByRole('heading', { name: 'Calculation · Still needs an independent answer' })).toBeTruthy()
    expect(screen.getByText('0 independent · 1 with a clue · 1 corrected')).toBeTruthy()
    expect(screen.getByText('Practice or helped work only; not an independent pass yet.')).toBeTruthy()
    expect(screen.getByText('Reasoning · Missed on first try')).toBeTruthy()
    expect(screen.getByText('First response · 5 × 20: 30 · 5 × 6: 100')).toBeTruthy()
    expect(screen.getByText('Application · Demonstrated')).toBeTruthy()
    expect(authedFetch).toHaveBeenCalledWith('/api/admin/lantern/evidence', expect.objectContaining({
      method: 'POST', body: JSON.stringify({ student_id: 'first' }), cache: 'no-store',
    }))
    view.rerender(<LessonEvidence key="other" student="other" />)
    expect(screen.queryByRole('region')).toBeNull()
    expect(screen.queryByText(/first response/i)).toBeNull()
    expect(authedFetch).toHaveBeenCalledTimes(1)
  })

  it('distinguishes helped-only skills from untried ones while preserving independent evidence after earlier help', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({
      dimensions: [
        { dimension: 'component', status: 'unknown', attempts: 0, helped: 0, corrections: 0 },
        { dimension: 'reasoning', status: 'unknown', attempts: 0, helped: 2, corrections: 0 },
        { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 1, corrections: 0, first: '92' },
        { dimension: 'application', status: 'missed', attempts: 1, helped: 2, corrections: 1, first: '144' },
      ],
    }))
    render(<LessonEvidence student="helped-cases" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    expect(await screen.findByRole('heading', { name: 'Multiplying by tens · Not checked yet' })).toBeTruthy()
    expect(screen.getByText('0 independent · 0 with a clue · 0 corrected')).toBeTruthy()

    expect(screen.getByRole('heading', { name: 'Reasoning · Still needs an independent answer' })).toBeTruthy()
    expect(screen.getByText('0 independent · 2 with a clue · 0 corrected')).toBeTruthy()
    expect(screen.getAllByText('Practice or helped work only; not an independent pass yet.')).toHaveLength(1)

    expect(screen.getByRole('heading', { name: 'Calculation · Demonstrated' })).toBeTruthy()
    expect(screen.getByText('1 independent · 1 with a clue · 0 corrected')).toBeTruthy()

    expect(screen.getByRole('heading', { name: 'Application · Missed on first try' })).toBeTruthy()
    expect(screen.getByText('1 independent · 2 with a clue · 1 corrected')).toBeTruthy()
  })

  it('closes the record and keeps it hidden when authorization changes', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(Response.json({ dimensions: rows }))
      .mockResolvedValueOnce(new Response(null, { status: 403 }))
    render(<LessonEvidence student="first" />)
    fireEvent.click(screen.getByRole('button'))
    fireEvent.click(await screen.findByRole('button', { name: 'Hide lesson progress' }))
    expect(screen.queryByRole('region')).toBeNull()
    fireEvent.click(screen.getByRole('button'))
    expect(await screen.findByRole('alert')).toBeTruthy()
    expect(screen.queryByText(/first response/i)).toBeNull()
  })

  it('omits duplicated response in Why this task on day D and keeps 150 with its original 25 × 6 question in assessment results', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: 'What is 25 × 6?', first: '150' },
        { dimension: 'reasoning', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: 'Which expression splits 5 rows of 26?', first: 'split,5 × 20: 100,5 × 6: 30' },
        { dimension: 'application', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: '7 trays of 22 muffins?', first: '154' },
      ],
      decision: {
        reason: 'The learner answered independently after demonstrating reasoning and application. The next wall changes the tens and uses familiar parts.',
        question: '6 rows of 42 lights. How many lights altogether?',
        assisted: false,
        first: '150',
      },
    }))
    render(<LessonEvidence student="day-d" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    const card = (await screen.findByRole('heading', { name: 'Why this task' })).parentElement!
    expect(within(card).getByText('Next question')).toBeTruthy()
    expect(within(card).getByText('6 rows of 42 lights. How many lights altogether?')).toBeTruthy()
    expect(within(card).queryByText(/Previous check/i)).toBeNull()
    expect(within(card).queryByText(/First response/i)).toBeNull()
    expect(within(card).queryByText('150')).toBeNull()

    const calcCard = screen.getByRole('heading', { name: 'Calculation · Demonstrated' }).parentElement!
    expect(within(calcCard).getByText('What is 25 × 6?')).toBeTruthy()
    expect(within(calcCard).getByText('First response · 150')).toBeTruthy()
  })

  it('never misattributes an unrelated 150 weekly example into Why this task when calculation prompt is missing', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(Response.json({
        dimensions: [
          { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, first: '150' },
        ],
        weekly: {
          independent: 2,
          correct: 2,
          helped: 0,
          corrections: 0,
          example: {
            question: 'Each of 5 boxes holds 30 pencils. How many pencils altogether?',
            first: '150',
            correct: true,
            source: 'quiz',
            date: '2026-12-13',
          },
          retention: { state: 'waiting', summary: 'A delayed retention check is still pending.' },
          next: 'Practice multiplying two-digit numbers.',
          ask: 'How did you split the rows?',
          offline: 'Use equal rows.',
        },
        decision: {
          reason: 'The next wall changes the tens and uses familiar parts.',
          question: '6 rows of 42 lights. How many lights altogether?',
          assisted: false,
          first: '150',
        },
      }))
      .mockResolvedValueOnce(Response.json({
        dimensions: [
          { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: 'What is 25 × 6?', first: '150' },
        ],
        decision: {
          reason: 'The next wall changes the tens and uses familiar parts.',
          question: '6 rows of 42 lights. How many lights altogether?',
          assisted: false,
          first: '   ',
        },
      }))

    render(<LessonEvidence student="collision-and-missing" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    const card1 = (await screen.findByRole('heading', { name: 'Why this task' })).parentElement!
    expect(within(card1).getByText('Next question')).toBeTruthy()
    expect(within(card1).getByText('6 rows of 42 lights. How many lights altogether?')).toBeTruthy()
    expect(within(card1).queryByText(/pencils/i)).toBeNull()
    expect(within(card1).queryByText(/Previous check/i)).toBeNull()
    expect(within(card1).queryByText(/First response/i)).toBeNull()
    expect(screen.getByText('Each of 5 boxes holds 30 pencils. How many pencils altogether?')).toBeTruthy()
    expect(screen.getByText('First response · 150 · Correct on first try')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))
    const card2 = (await screen.findByRole('heading', { name: 'Why this task' })).parentElement!
    expect(within(card2).getByText('Next question')).toBeTruthy()
    expect(within(card2).getByText('6 rows of 42 lights. How many lights altogether?')).toBeTruthy()
    expect(within(card2).queryByText(/First response/i)).toBeNull()
  })

  it('keeps assisted branches C and C2 clearly marked as requested clues and separate from upcoming prompts', async () => {
    vi.mocked(authedFetch)
      .mockResolvedValueOnce(Response.json({
        dimensions: [
          { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 1, corrections: 0 },
        ],
        weekly: {
          independent: 2,
          correct: 2,
          helped: 1,
          corrections: 0,
          example: { question: 'What is 25 × 6?', source: 'practice', assisted: true, correction: '150', date: '2026-12-13' },
          retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
          next: 'Resume the saved check.',
          ask: 'How could you split the row?',
          offline: 'Use equal rows.',
        },
        decision: {
          reason: 'The learner used a clue, so that answer counted as practice. The next check uses familiar facts with different numbers.',
          question: 'What is 6 × 27?',
          assisted: true,
        },
      }))
      .mockResolvedValueOnce(Response.json({
        dimensions: [
          { dimension: 'calculation', status: 'unknown', attempts: 0, helped: 2, corrections: 0 },
        ],
        weekly: {
          independent: 2,
          correct: 2,
          helped: 2,
          corrections: 0,
          example: { question: 'What is 27 × 6?', source: 'practice', assisted: true, correction: '162', date: '2026-12-13' },
          retention: { state: 'waiting', summary: 'There is no delayed result on record yet.' },
          next: 'An independent quiz is ready.',
          ask: 'How could you split the row?',
          offline: 'Use equal rows.',
        },
        decision: {
          reason: 'The learner asked for help. That answer counted as practice and earned no independent credit.',
          assisted: true,
        },
      }))

    render(<LessonEvidence student="assisted-c" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    expect(await screen.findByText('Practice · requested a clue (unscored) · 2026-12-13')).toBeTruthy()
    expect(screen.getByText('Answer after requested clue · 150 (unscored)')).toBeTruthy()
    expect(screen.queryByText(/Automatic correction/i)).toBeNull()

    const cardC = screen.getByRole('heading', { name: 'Why this task' }).parentElement!
    const textC = cardC.textContent ?? ''
    expect(within(cardC).getByText('Requested a clue on the previous item (unscored practice).')).toBeTruthy()
    expect(within(cardC).getByText('Next question')).toBeTruthy()
    expect(within(cardC).getByText('What is 6 × 27?')).toBeTruthy()
    expect(textC.indexOf('Requested a clue')).toBeLessThan(textC.indexOf('What is 6 × 27?'))
    expect(within(cardC).queryByText(/First response/i)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Hide lesson progress' }))
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    expect(await screen.findByText('Answer after requested clue · 162 (unscored)')).toBeTruthy()
    const cardC2 = screen.getByRole('heading', { name: 'Why this task' }).parentElement!
    expect(within(cardC2).getByText('Requested a clue (unscored practice).')).toBeTruthy()
    expect(within(cardC2).queryByText('Next question')).toBeNull()
    expect(within(cardC2).queryByText(/First response/i)).toBeNull()
  })

  it('distinguishes automatic correction after a miss from a requested clue while keeping independent evidence clear', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', attempts: 3, helped: 0, corrections: 1, question: 'What is 3 × 29?', first: '87' },
      ],
      weekly: {
        independent: 8,
        correct: 7,
        helped: 0,
        corrections: 1,
        example: { question: 'What is 3 × 28?', first: '1', correct: false, assisted: false, correction: '84', source: 'quiz', date: '2026-12-13' },
        retention: { state: 'waiting', summary: 'A delayed retention check is still pending.' },
        next: 'Learn Four-digit addition.',
        ask: 'How did you split 28?',
        offline: 'Use equal rows.',
      },
    }))
    render(<LessonEvidence student="case-e" />)
    fireEvent.click(screen.getByRole('button', { name: 'View lesson progress' }))

    expect(await screen.findByText('Quiz · independent · 2026-12-13')).toBeTruthy()
    expect(screen.getByText('First response · 1 · Missed on first try')).toBeTruthy()
    expect(screen.getByText('Retry after first try · 84')).toBeTruthy()
    expect(screen.getByText('Automatic correction after a miss. No clue was requested.')).toBeTruthy()
    expect(screen.queryByText(/Requested a clue/i)).toBeNull()

    expect(screen.getByRole('heading', { name: 'Calculation · Demonstrated' })).toBeTruthy()
    expect(screen.getByText('3 independent · 0 with a clue · 1 corrected')).toBeTruthy()
    expect(screen.getByText('What is 3 × 29?')).toBeTruthy()
    expect(screen.getByText('First response · 87')).toBeTruthy()
  })

  it('shows Batch 1 reviewed topic coverage in family supporting work when topic evidence exists', async () => {
    vi.mocked(authedFetch).mockResolvedValueOnce(Response.json({
      dimensions: [
        { dimension: 'calculation', status: 'demonstrated', attempts: 1, helped: 0, corrections: 0, question: 'What is 25 × 6?', first: '150', date: '2026-12-13' },
      ],
      weekly: {
        window_start: '2026-12-06T12:00:00Z',
        as_of: '2026-12-13T12:00:00Z',
        independent: 1,
        correct: 1,
        helped: 0,
        corrections: 0,
        retention: { state: 'waiting', summary: 'A delayed retention check is still pending.' },
        next: 'Learn “Four-digit addition” because the skills it builds on are ready.',
        ask: 'How did you check your sum?',
        offline: 'Use place-value columns.',
      },
      topics: [
        { concept_id: 'arith.add.four_digit', title: 'Four-digit addition', status: 'practiced', independent: 0, correct: 0, practice: 3, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.add.single', title: 'Single-digit addition', status: 'early_check', independent: 1, correct: 1, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.sub.zeros', title: 'Subtraction across zeros', status: 'mixed', independent: 5, correct: 1, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.div.basic', title: 'Basic division facts', status: 'limited', independent: 2, correct: 2, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.add.carry', title: 'Addition with carrying', status: 'demonstrated', independent: 2, correct: 2, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.mult.2_5_10', title: 'Multiply by 2, 5 and 10', status: 'retained', independent: 6, correct: 6, practice: 0, placement: 0, date: '2026-12-13' },
        { concept_id: 'arith.mult.tables', title: 'Times tables 1 to 12', status: 'untested', independent: 0, correct: 0, practice: 0, placement: 0 },
      ],
    }))
    render(<LessonEvidence student="batch1" parentToken="owner-tok" />)
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Show supporting work' }))

    expect(screen.getByRole('heading', { name: 'Other reviewed Grade 4 topics' })).toBeTruthy()
    expect(screen.getByText(/Four-digit addition · Practiced · needs an independent check \(3 practice\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Single-digit addition · Early check · 1 correct so far \(1 of 1 independent\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Subtraction across zeros · Mixed results · needs consistent checks \(1 of 5 independent\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Basic division facts · Limited evidence · needs fresh problems \(2 of 2 independent\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Addition with carrying · Demonstrated independently \(2 of 2 independent\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Multiply by 2, 5 and 10 · Retained across a week or more \(6 of 6 independent\) · 2026-12-13 UTC/)).toBeTruthy()
    expect(screen.getByText(/Times tables 1 to 12 · Not checked yet/)).toBeTruthy()
  })
})
