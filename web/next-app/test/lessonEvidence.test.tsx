import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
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
})
