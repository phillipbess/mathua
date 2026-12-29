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

    expect(screen.getByText('One whole number')).toBeVisible()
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

it('uses adaptive warm-up labels, escalates repeated specific wrong answers and persists Try a new wall across reload', async () => {
  const mock = vi.mocked(checkLantern)
  mock
    .mockResolvedValueOnce({ correct: true, lantern: { step: 'tens', rows: 6, width: 20 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-amber', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-amber', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-meaning', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-meaning', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-total', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'wall23-total', rows: 6, width: 23 } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'amber', wall23_done: true } })
    .mockResolvedValueOnce({ correct: false, lantern: { step: 'amber', wall23_done: true } })

  // 1. Adaptive warm-up uses neutral label (never hardcoded "of 4") and confirms previous right answer.
  const first = render(<LanternLesson initial={{ step: 'fact3', rows: 6, width: 3 }} />)
  expect(screen.getByTestId('lantern-warmup-progress')).toHaveTextContent('Warm-up check')
  expect(screen.queryByText(/of 4/i)).toBeNull()
  fireEvent.change(screen.getByRole('textbox', { name: 'Lights' }), { target: { value: '18' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  const confirmation = await screen.findByTestId('lantern-warmup-confirmed')
  expect(confirmation).toHaveTextContent('Previous answer correct.')
  expect(confirmation).toHaveAttribute('aria-hidden', 'false')
  const nextAnswer = screen.getByRole('textbox', { name: 'Lights' })
  for (const value of ['2', '', '24']) {
    fireEvent.change(nextAnswer, { target: { value } })
    expect(screen.getByTestId('lantern-warmup-confirmed')).toBe(confirmation)
    expect(confirmation).toHaveAttribute('aria-hidden', 'true')
  }
  expect(screen.getByTestId('lantern-warmup-progress')).toHaveTextContent('Warm-up check')
  expect(screen.queryByText(/4 of 4/i)).toBeNull()
  first.unmount()

  const extra = render(<LanternLesson initial={{ step: 'check4' }} />)
  expect(screen.getByTestId('lantern-warmup-progress')).toHaveTextContent('Extra warm-up practice')
  extra.unmount()

  // 2. Answering "3" twice on wall23-amber gives one-row cue first, then escalates to step-by-step counting.
  const second = render(<LanternLesson initial={{ step: 'wall23-amber', rows: 6, width: 23 }} />)
  const input = screen.getByRole('textbox', { name: 'Amber lights' })
  fireEvent.change(input, { target: { value: '3' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText('3 is the amber diamonds in one row. Count all 6 rows of 3 amber diamonds.')).toBeInTheDocument()
  fireEvent.change(input, { target: { value: '3' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/3, 6, 9, 12, 15 and one more 3/i)).toBeInTheDocument()
  second.unmount()

  // 3. Answering "18" twice on wall23 escalates on the second miss to 120 + 18.
  const wallMiss = render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)
  const wallInput = screen.getByRole('textbox', { name: 'Total lights' })
  fireEvent.change(wallInput, { target: { value: '18' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/18 counts only the amber diamonds/i)).toBeInTheDocument()
  fireEvent.change(wallInput, { target: { value: '18' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/add 120 \+ 18/i)).toBeInTheDocument()
  wallMiss.unmount()

  // 3b. Choosing "3 amber lights on the whole wall" twice at wall23-meaning escalates to a concrete second cue.
  const meaningMiss = render(<LanternLesson initial={{ step: 'wall23-meaning', rows: 6, width: 23 }} />)
  fireEvent.click(screen.getByRole('button', { name: '3 amber lights on the whole wall' }))
  expect(await screen.findByText(/Count down one amber column/i)).toBeInTheDocument()
  fireEvent.click(screen.getByRole('button', { name: '3 amber lights on the whole wall' }))
  expect(await screen.findByText('One row has 3 diamonds. Two rows already have 6. What does the 3 describe?')).toBeInTheDocument()
  meaningMiss.unmount()

  // 3c. Answering "123" twice at wall23-total escalates to 120 + 10 = 130.
  const totalMiss = render(<LanternLesson initial={{ step: 'wall23-total', rows: 6, width: 23 }} />)
  const totalInput = screen.getByRole('textbox', { name: 'Total lights' })
  fireEvent.change(totalInput, { target: { value: '123' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/Remember the 3 amber columns hold 18 lights, not 3/i)).toBeInTheDocument()
  fireEvent.change(totalInput, { target: { value: '123' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/add 120 \+ 10 = 130 first, then add 8 more/i)).toBeInTheDocument()
  totalMiss.unmount()

  // 4. Amber second-miss uses clear "Three rows make 12. Six rows make 12 + 12." wording.
  const amberMiss = render(<LanternLesson initial={{ step: 'amber', wall23_done: true }} />)
  const amberInput = screen.getByRole('textbox', { name: 'Amber lights' })
  fireEvent.change(amberInput, { target: { value: '10' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText('Count just the diamonds. Each of the 6 rows has 4.')).toBeInTheDocument()
  fireEvent.change(amberInput, { target: { value: '10' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  expect(await screen.findByText(/Three rows make 12\. Six rows make 12 \+ 12\./)).toBeInTheDocument()
  expect(screen.queryByText(/double 12 \+ 12/i)).toBeNull()
  amberMiss.unmount()

  // 5. Clicking "Try a new wall" persists across reload before typing, and "Replay example" clears it.
  localStorage.setItem('mathua_guest_id', 'guest-lantern-demo')
  localStorage.removeItem('mathua:lantern:demo:guest-lantern-demo')
  const third = render(<LanternLesson initial={{ step: 'amber' }} />)
  fireEvent.click(screen.getByRole('button', { name: 'Split each row' }))
  fireEvent.click(screen.getByRole('button', { name: 'Light the last 3 columns' }))
  fireEvent.click(screen.getByRole('button', { name: 'Add the groups' }))
  fireEvent.click(screen.getByRole('button', { name: 'Try a new wall' }))
  expect(await screen.findByRole('textbox', { name: 'Amber lights' })).toBeInTheDocument()
  third.unmount()

  const reloaded = render(<LanternLesson initial={{ step: 'amber' }} />)
  expect(await reloaded.findByRole('textbox', { name: 'Amber lights' })).toBeInTheDocument()
  fireEvent.click(reloaded.getByRole('button', { name: 'Replay example' }))
  expect(await reloaded.findByRole('button', { name: 'Split each row' })).toBeInTheDocument()
  reloaded.unmount()

  const afterReplay = render(<LanternLesson initial={{ step: 'amber' }} />)
  expect(afterReplay.getByRole('button', { name: 'Split each row' })).toBeInTheDocument()
})

it('restores the amber correction on reload and clears it on advance', async () => {
  localStorage.setItem('mathua_guest_id', 'student-amber')
  try {
    const initial = { step: 'amber', wall23_done: true } as const
    vi.mocked(checkLantern).mockResolvedValueOnce({ correct: false, lantern: initial })
      .mockResolvedValueOnce({ correct: true, lantern: { step: 'total' } })
    const first = render(<LanternLesson initial={initial} />)
    fireEvent.change(screen.getByLabelText('Amber lights'), { target: { value: '4' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await screen.findByText(/Count just the diamonds/)
    first.unmount()
    const next = render(<LanternLesson initial={{ ...initial, draft: '24' }} />)
    expect(screen.getByText(/Count just the diamonds/)).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await screen.findByRole('textbox', { name: 'Total lights' })
    expect(screen.queryByText(/Count just the diamonds/)).toBeNull()
    next.unmount()
  } finally {
    localStorage.removeItem('mathua_guest_id')
    sessionStorage.clear()
  }
})

it('checks for one set of ones across all rows without giving the product', async () => {
  const current = { step: 'independent', rows: 6, width: 26 } as LanternPage
  vi.mocked(checkLantern).mockResolvedValue({ correct: false, lantern: current })
  const view = render(<LanternLesson initial={current} />)
  fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '126' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  const cue = await screen.findByText(/120 plus 6/)
  expect(cue).toHaveTextContent(/each of the 6/)
  expect(cue).not.toHaveTextContent(/156|you forgot|you only/i)
  view.unmount()
})

it('counts the ones in each of six boxes without giving away the total', async () => {
  const current = { step: 'context', rows: 6, width: 22 } as LanternPage
  vi.mocked(checkLantern).mockResolvedValue({ correct: false, lantern: current })
  const view = render(<LanternLesson initial={current} />)
  fireEvent.change(screen.getByRole('textbox', { name: 'Total lamps' }), { target: { value: '122' } })
  fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
  const cue = await screen.findByText(/122 is 120 plus 2/)
  expect(cue).toHaveTextContent(/each of the 6 boxes/)
  expect(cue).not.toHaveTextContent(/132|you forgot|you only/i)
  view.unmount()
})
