import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import LanternLesson from '../components/LanternLesson'
import { checkLantern, type LanternPage } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
  }
})

beforeEach(() => {
  vi.mocked(checkLantern).mockReset()
})

describe('LanternLesson draft, clear-method, invalid-entry and late-save edges', () => {
  it('flushes partial draft and method before blur on pagehide or hidden visibility', () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValue({
      lantern: { step: 'independent', draft: '15', method: '6 twenties' },
    })

    const { unmount } = render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)

    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '15' } })
    fireEvent.change(screen.getByRole('textbox', { name: 'How did you work it out? (optional)' }), { target: { value: '6 twenties' } })

    Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true })
    document.dispatchEvent(new Event('visibilitychange'))
    window.dispatchEvent(new Event('pagehide'))
    unmount()
    Reflect.deleteProperty(document, 'visibilityState')

    expect(mockCheck).toHaveBeenCalledWith('independent', '', {
      action: 'draft',
      draft: '15',
      method: '6 twenties',
    })
  })

  it('clears saved method on blur and sends empty method on direct submit', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValueOnce({
      lantern: { step: 'independent', rows: 6, width: 26, draft: '15' },
    })

    const first = render(
      <LanternLesson initial={{ step: 'independent', rows: 6, width: 26, draft: '15', method: 'old method' }} />,
    )
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(methodInput, { target: { value: '' } })
    fireEvent.blur(methodInput)

    expect(mockCheck).toHaveBeenCalledWith('independent', '', {
      action: 'draft',
      draft: '15',
      method: '',
    })
    first.unmount()

    mockCheck.mockResolvedValueOnce({
      correct: true,
      lantern: { step: 'done', first: '156' },
    })
    render(
      <LanternLesson initial={{ step: 'independent', rows: 6, width: 26, draft: '15', method: 'old method' }} />,
    )
    fireEvent.change(screen.getByRole('textbox', { name: 'How did you work it out? (optional)' }), { target: { value: '' } })
    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '156' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('heading', { name: 'The path is lit' })).toBeInTheDocument()
    expect(mockCheck).toHaveBeenLastCalledWith('independent', '156', { method: '' })
    expect(screen.queryByText('Your method was saved.')).toBeNull()
  })

  it('does not poison lastSavedRef after invalid_count so subsequent blur still persists unsaved work', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck
      .mockResolvedValueOnce({
        invalid_count: true,
        error: 'Enter one whole number.',
        lantern: { step: 'independent', rows: 6, width: 26 },
      })
      .mockResolvedValueOnce({
        lantern: { step: 'independent', rows: 6, width: 26, draft: '6×26', method: 'my strategy' },
      })

    render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)

    const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(answerInput, { target: { value: '6×26' } })
    fireEvent.change(methodInput, { target: { value: 'my strategy' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByText('Enter one whole number.')).toBeInTheDocument()
    expect(answerInput).toHaveValue('6×26')
    expect(methodInput).toHaveValue('my strategy')

    fireEvent.blur(methodInput)

    expect(mockCheck).toHaveBeenCalledTimes(2)
    expect(mockCheck).toHaveBeenLastCalledWith('independent', '', {
      action: 'draft',
      draft: '6×26',
      method: 'my strategy',
    })
  })

  it('ignores a late draft response resolving after the step has already advanced to done', async () => {
    const mockCheck = vi.mocked(checkLantern)
    let resolveLateDraft: ((value: { lantern: LanternPage }) => void) | undefined
    const lateDraftPromise = new Promise<{ lantern: LanternPage }>((resolve) => {
      resolveLateDraft = resolve
    })
    mockCheck
      .mockReturnValueOnce(lateDraftPromise)
      .mockResolvedValueOnce({
        correct: true,
        lantern: { step: 'done', first: '156', method: 'final method' },
      })

    render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)

    const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(answerInput, { target: { value: '15' } })
    fireEvent.change(methodInput, { target: { value: 'old method' } })
    fireEvent.blur(methodInput)

    fireEvent.change(answerInput, { target: { value: '156' } })
    fireEvent.change(methodInput, { target: { value: 'final method' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('heading', { name: 'The path is lit' })).toBeInTheDocument()
    expect(screen.getByText('Your method was saved.')).toBeInTheDocument()

    resolveLateDraft?.({ lantern: { step: 'independent', draft: '15', method: 'old method' } })
    await Promise.resolve()

    expect(screen.getByRole('heading', { name: 'The path is lit' })).toBeInTheDocument()
    expect(screen.getByText('Your method was saved.')).toBeInTheDocument()
  })
})

it('checks the product in a fresh context after a model for six by six', async () => {
  const mock = vi.mocked(checkLantern)
  mock.mockResolvedValueOnce({ correct: true, lantern: { step: 'independent', rows: 6, width: 26 } })
  render(<LanternLesson initial={{ step: 'retry-fact6', rows: 6, width: 6 }} />)
  expect(screen.getByText('Six baskets hold 6 apples each. How many apples are there altogether?')).toBeVisible()
  expect(screen.queryByText(/36|lights are arranged|×/)).toBeNull()
  expect(screen.queryByRole('img')).toBeNull()
  const input = screen.getByRole('textbox', { name: 'Total apples' })
  expect(input).toHaveValue('')
  fireEvent.change(input, { target: { value: '36' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText('6 rows of 26 lights. How many lights altogether?')).toBeVisible()
  expect(screen.getByRole('textbox', { name: 'Total lights' })).toHaveValue('')
})
