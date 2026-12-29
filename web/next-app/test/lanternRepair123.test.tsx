import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import LanternLesson from '../components/LanternLesson'
import { checkLantern, type LanternPage } from '../lib/api'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
  }
})

type LanternResult = { correct?: boolean; lantern: LanternPage }

function createWall23Backend() {
  let state: LanternPage = { step: 'wall23', rows: 6, width: 23 }
  return async (step: string, answer: string): Promise<LanternResult> => {
    const trimmed = answer.trim()
    if (step !== state.step) {
      return { lantern: { ...state } }
    }
    if (state.step === 'wall23') {
      if (!state.first) state = { ...state, first: trimmed }
      if (trimmed === '138') {
        state = { ...state, step: 'wall23-done' }
        return { correct: true, lantern: { ...state } }
      }
      state = { ...state, assisted: true }
      if (trimmed === '123') {
        state = { ...state, step: 'wall23-meaning', repaired: true }
      }
      return { correct: false, lantern: { ...state } }
    }
    if (state.step === 'wall23-meaning') {
      state = { ...state, assisted: true, repaired: true }
      if (trimmed === 'columns' || trimmed === 'per_row') {
        state = { ...state, step: 'wall23-amber' }
        return { correct: true, lantern: { ...state } }
      }
      return { correct: false, lantern: { ...state } }
    }
    if (state.step === 'wall23-amber') {
      state = { ...state, assisted: true, repaired: true }
      if (trimmed === '18') {
        state = { ...state, step: 'wall23-total' }
        return { correct: true, lantern: { ...state } }
      }
      return { correct: false, lantern: { ...state } }
    }
    if (state.step === 'wall23-total') {
      state = { ...state, assisted: true, repaired: true }
      if (trimmed === '138') {
        state = { ...state, step: 'wall23-done' }
        return { correct: true, lantern: { ...state } }
      }
      return { correct: false, lantern: { ...state } }
    }
    return { correct: false, lantern: { ...state } }
  }
}

beforeEach(() => {
  vi.mocked(checkLantern).mockReset()
})

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
})

describe('LanternLesson wall23 123 repair flow', () => {
  it('renders 120 blue circles, 18 amber diamonds and legend while hiding 138 and 120 + 18 before answer', () => {
    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

    expect(screen.getByRole('heading', { name: 'Count the wall' })).toBeInTheDocument()
    const wall = screen.getByRole('img', { name: /6 rows of 23 lights/ })
    expect(wall.querySelectorAll('circle')).toHaveLength(120)
    expect(wall.querySelectorAll('path')).toHaveLength(18)

    expect(screen.getByText('20 blue circles per row')).toBeInTheDocument()
    expect(screen.getByText('3 amber diamonds per row')).toBeInTheDocument()

    expect(screen.queryByText(/138/)).toBeNull()
    expect(screen.queryByText(/120 \+ 18/)).toBeNull()
    expect(screen.queryByText(/120 blue \+ 18 amber/)).toBeNull()
  })

  it('rejects 130 without assuming 123 and skips straight to unassisted wall23-done on first-try 138', async () => {
    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    const { unmount } = render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

    const input = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(input, { target: { value: '130' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByText(/Find the blue circles across all 6 rows and the amber diamonds across all 6 rows/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Count the wall' })).toBeInTheDocument()
    expect(screen.queryByText(/What does the 3 count\?/)).toBeNull()
    expect(screen.queryByText(/123/)).toBeNull()
    unmount()

    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)
    const freshInput = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(freshInput, { target: { value: '138' } })
    fireEvent.keyDown(freshInput, { key: 'Enter' })

    expect(await screen.findByRole('heading', { name: 'The wall is lit' })).toBeInTheDocument()
    expect(screen.getByText('6 × 23 = 120 + 18 = 138')).toBeVisible()
    expect(screen.getByText('You solved this practice wall on your own (unscored).')).toBeInTheDocument()
    const link = screen.getByRole('link', { name: 'Continue learning' })
    expect(link).toHaveAttribute('href', '/learn')
  })

  for (const choice of [
    { label: '3 columns of amber diamonds', payload: 'columns' },
    { label: '3 amber lights in each row', payload: 'per_row' },
  ]) {
    it(`completes 123 repair via ${choice.payload} with keyboard and button controls`, async () => {
      const mockCheck = vi.mocked(checkLantern)
      mockCheck.mockImplementation(createWall23Backend())
      render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

      const totalInput = screen.getByRole('textbox', { name: 'Total lights' })
      fireEvent.change(totalInput, { target: { value: '123' } })
      fireEvent.keyDown(totalInput, { key: 'Enter' })

      expect(await screen.findByRole('heading', { name: 'What does the 3 count?' })).toBeInTheDocument()
      expect(screen.getByText(/You entered 123\./)).toBeInTheDocument()

      fireEvent.click(screen.getByRole('button', { name: '3 amber lights on the whole wall' }))
      expect(await screen.findByText(/3 cannot be all the amber lights on the whole wall/)).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'What does the 3 count?' })).toBeInTheDocument()

      fireEvent.click(screen.getByRole('button', { name: choice.label }))
      expect(await screen.findByRole('heading', { name: 'Count the amber lights' })).toBeInTheDocument()
      expect(mockCheck).toHaveBeenCalledWith('wall23-meaning', choice.payload)

      const amberInput = screen.getByRole('textbox', { name: 'Amber lights' })
      fireEvent.change(amberInput, { target: { value: '3' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      expect(await screen.findByText(/3 is the amber diamonds in one row/)).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Count the amber lights' })).toBeInTheDocument()

      fireEvent.change(amberInput, { target: { value: '138' } })
      fireEvent.keyDown(amberInput, { key: 'Enter' })
      expect(await screen.findByText(/138 includes the 120 blue circles too/)).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Count the amber lights' })).toBeInTheDocument()

      fireEvent.change(amberInput, { target: { value: '18' } })
      fireEvent.keyDown(amberInput, { key: 'Enter' })
      expect(await screen.findByRole('heading', { name: 'Now find the whole wall' })).toBeInTheDocument()
      expect(screen.getByText('120 blue + 18 amber')).toBeInTheDocument()

      const finalInput = screen.getByRole('textbox', { name: 'Total lights' })
      fireEvent.change(finalInput, { target: { value: '18' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      expect(await screen.findByText(/18 is just the amber lights/)).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Now find the whole wall' })).toBeInTheDocument()

      fireEvent.change(finalInput, { target: { value: '123' } })
      fireEvent.keyDown(finalInput, { key: 'Enter' })
      expect(await screen.findByText(/123 adds only 3 instead of 18/)).toBeInTheDocument()
      expect(screen.getByRole('heading', { name: 'Now find the whole wall' })).toBeInTheDocument()

      fireEvent.change(finalInput, { target: { value: '138' } })
      fireEvent.keyDown(finalInput, { key: 'Enter' })

      expect(await screen.findByRole('heading', { name: 'The wall is lit' })).toBeInTheDocument()
      expect(screen.getByText('6 × 23 = 120 + 18 = 138')).toBeInTheDocument()
      expect(screen.getByText(/worked through the amber columns/)).toBeInTheDocument()
      expect(screen.queryByText(/after a retry/)).toBeNull()
      await waitFor(() => {
        expect(screen.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn')
      })
    })
  }

  it('says You entered 123 on wall23-meaning even when first answer was 120', async () => {
    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    const { unmount } = render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

    const input = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(input, { target: { value: '120' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(await screen.findByText(/120 counts only the blue circles/)).toBeInTheDocument()

    fireEvent.change(input, { target: { value: '123' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(await screen.findByRole('heading', { name: 'What does the 3 count?' })).toBeInTheDocument()
    expect(screen.getByText(/You entered 123\./)).toBeInTheDocument()
    expect(screen.queryByText(/You entered 120/)).toBeNull()
    unmount()

    render(
      <LanternLesson
        initial={{ step: 'wall23-meaning', rows: 6, width: 23, first: '120', assisted: true, repaired: true }}
      />,
    )
    expect(screen.getByText(/You entered 123\./)).toBeInTheDocument()
    expect(screen.queryByText(/You entered 120/)).toBeNull()
  })

  it('distinguishes 120-then-138 retry copy from 123-repaired copy on wall23-done', async () => {
    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    const { unmount } = render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

    const input = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(input, { target: { value: '120' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(await screen.findByText(/120 counts only the blue circles/)).toBeInTheDocument()

    fireEvent.change(input, { target: { value: '138' } })
    fireEvent.keyDown(input, { key: 'Enter' })
    expect(await screen.findByRole('heading', { name: 'The wall is lit' })).toBeInTheDocument()
    expect(screen.getByText(/after a retry/)).toBeInTheDocument()
    expect(screen.queryByText(/worked through the amber columns/)).toBeNull()
    unmount()

    render(
      <LanternLesson
        initial={{ step: 'wall23-done', rows: 6, width: 23, first: '123', assisted: true, repaired: true }}
      />,
    )
    expect(screen.getByText(/worked through the amber columns/)).toBeInTheDocument()
    expect(screen.queryByText(/after a retry/)).toBeNull()
  })

  it('lands returning learner on 6 rows of 24 directly after wall23_done and advances on 24', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValueOnce({
      correct: true,
      lantern: {
        step: 'total',
        wall23_done: true,
        wall23_first: '123',
        wall23_assisted: true,
        wall23_repaired: true,
      },
    })
    render(
      <LanternLesson
        initial={{
          step: 'amber',
          wall23_done: true,
          wall23_first: '123',
          wall23_assisted: true,
          wall23_repaired: true,
        }}
      />,
    )

    expect(screen.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeInTheDocument()
    expect(screen.getByText('How many amber lights are in all six rows?')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Split each row' })).toBeNull()
    expect(screen.queryByRole('heading', { name: 'Light the path' })).toBeNull()

    const amberInput = screen.getByRole('textbox', { name: 'Amber lights' })
    fireEvent.change(amberInput, { target: { value: '24' } })
    fireEvent.keyDown(amberInput, { key: 'Enter' })

    expect(await screen.findByText('120 blue + 24 amber')).toBeInTheDocument()
    expect(mockCheck).toHaveBeenCalledWith('amber', '24')
  })

  it('keeps new learner control starting on Light the path with Split each row', () => {
    render(<LanternLesson initial={{ step: 'amber' }} />)

    expect(screen.getByRole('heading', { name: 'Light the path' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Split each row' })).toBeInTheDocument()
  })

  it('speaks visible mathematical feedback with question and choices on 123 meaning probe and retries', async () => {
    class MockUtterance {
      text: string
      voice: SpeechSynthesisVoice | null = null
      lang = ''
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(text: string) {
        this.text = text
      }
    }
    setNightfallReadAloudEnabled(true)
    const speak = vi.fn()
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      speak,
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US' }],
    })
    const read = async () => {
      fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }))
      return (speak.mock.calls.at(-1)?.[0] as MockUtterance).text
    }

    vi.mocked(checkLantern).mockImplementation(createWall23Backend())
    render(<LanternLesson initial={{ step: 'wall23', rows: 6, width: 23 }} />)

    // Wall23 retry on 120 speaks feedback and question without 138.
    const wallInput = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(wallInput, { target: { value: '120' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/120 counts only the blue circles/)).toBeVisible()
    const wallRetrySpeech = await read()
    expect(wallRetrySpeech).toMatch(/120 counts only the blue circles/i)
    expect(wallRetrySpeech).toMatch(/How many lights are on the whole wall\?/i)
    expect(wallRetrySpeech).not.toMatch(/\b138\b/)

    // Enter 123 -> wall23-meaning probe, then miss with whole_wall.
    fireEvent.change(wallInput, { target: { value: '123' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('heading', { name: 'What does the 3 count?' })).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: '3 amber lights on the whole wall' }))
    expect(await screen.findByText(/3 cannot be all the amber lights on the whole wall/)).toBeVisible()
    const meaningRetrySpeech = await read()
    expect(meaningRetrySpeech).toMatch(/3 cannot be all the amber lights on the whole wall/i)
    expect(meaningRetrySpeech).toMatch(/What does the 3 count\?/i)
    expect(meaningRetrySpeech).toMatch(/3 columns of amber diamonds.*3 amber lights in each row.*3 amber lights on the whole wall/i)
    expect(meaningRetrySpeech).not.toMatch(/\b18\b|\b138\b/)

    // Advance to wall23-amber and retry on 3.
    fireEvent.click(screen.getByRole('button', { name: '3 columns of amber diamonds' }))
    expect(await screen.findByRole('heading', { name: 'Count the amber lights' })).toBeVisible()
    const amberInput = screen.getByRole('textbox', { name: 'Amber lights' })
    fireEvent.change(amberInput, { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/3 is the amber diamonds in one row/)).toBeVisible()
    const amberRetrySpeech = await read()
    expect(amberRetrySpeech).toMatch(/3 is the amber diamonds in one row/i)
    expect(amberRetrySpeech).toMatch(/How many amber lights are in all 6 rows\?/i)
    expect(amberRetrySpeech).not.toMatch(/\b18\b|\b138\b/)

    // Advance to wall23-total and retry on 123.
    fireEvent.change(amberInput, { target: { value: '18' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('heading', { name: 'Now find the whole wall' })).toBeVisible()
    const totalInput = screen.getByRole('textbox', { name: 'Total lights' })
    fireEvent.change(totalInput, { target: { value: '123' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/3 amber columns hold 18 lights, not 3/)).toBeVisible()
    const totalRetrySpeech = await read()
    expect(totalRetrySpeech).toMatch(/3 amber columns hold 18 lights, not 3/i)
    expect(totalRetrySpeech).toMatch(/There are 120 blue lights and 18 amber lights/i)
    expect(totalRetrySpeech).not.toMatch(/\b138\b/)
  })
})
