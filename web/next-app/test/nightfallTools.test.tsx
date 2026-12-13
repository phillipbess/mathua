import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent } from '@testing-library/react'
import { formatSpokenPrompt, ReadAloudButton } from '../components/nightfall/LessonTools'
import LanternCheck from '../app/goals/LanternCheck'
import QuizHost from '../app/goals/QuizHost'
import ReviewHost from '../app/review/ReviewHost'
import { saveQuizDraft, startQuizSession, startReviewSession, submitQuizAnswer } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    saveQuizDraft: vi.fn(),
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
    startReviewSession: vi.fn(),
    submitReviewAnswer: vi.fn(),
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

const origGrade4Env = process.env.MATHUA_GRADE4

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
  delete document.documentElement.dataset.nightfallQuiet
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  delete document.documentElement.dataset.nightfallQuiet
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

describe('Nightfall ReadAloudButton and spoken prompt formatting', () => {
  it('formats math prompts into plain spoken English with times and units', () => {
    expect(formatSpokenPrompt('$3 \\times 28 = ?$', 'books')).toBe('3 times 28 equals how many books?')
    expect(formatSpokenPrompt('6 × 24 = ?')).toBe('6 times 24 equals how many?')
    expect(formatSpokenPrompt('6 shelves hold 24 books each. How many books altogether?', 'books'))
      .toBe('6 shelves hold 24 books each. How many books altogether?')
  })

  it('requires local English voice, refuses remote fallback, and stops on stop, prompt change, quiet mode and unmount', () => {
    const speak = vi.fn()
    const cancel = vi.fn()
    let voices: Partial<SpeechSynthesisVoice>[] = [
      { lang: 'en-US', localService: false, name: 'Remote Cloud Voice' },
      { lang: 'fr-FR', localService: true, name: 'Local French Voice' },
    ]
    const getVoices = vi.fn(() => voices as SpeechSynthesisVoice[])
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    Object.defineProperty(window, 'speechSynthesis', {
      value: { speak, cancel, getVoices },
      configurable: true,
    })

    const { rerender, unmount } = render(<ReadAloudButton text="3 × 28 = ?" unit="books" />)
    // Never auto-speaks on mount.
    expect(speak).not.toHaveBeenCalled()

    // Remote English and local non-English voices are rejected with calm offline notice.
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(speak).not.toHaveBeenCalled()
    expect(screen.getByRole('status')).toHaveTextContent('Read aloud is not available offline on this device.')

    // Local English voice succeeds and speaks plain formatted prompt.
    const localEn = { lang: 'en-US', localService: true, name: 'Local English' }
    voices = [localEn]
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(speak).toHaveBeenCalledTimes(1)
    const spoken = speak.mock.calls[0][0] as MockUtterance
    expect(spoken.text).toBe('3 times 28 equals how many books?')
    expect(spoken.voice).toBe(localEn)
    expect(screen.getByRole('button', { name: 'Stop reading' })).toHaveAttribute('aria-pressed', 'true')

    // Explicit stop cancels speech.
    fireEvent.click(screen.getByRole('button', { name: 'Stop reading' }))
    expect(cancel).toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Read aloud' })).toHaveAttribute('aria-pressed', 'false')

    // Quiet mode event stops active speech and prevents speaking while active.
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(screen.getByRole('button', { name: 'Stop reading' })).toBeInTheDocument()
    const cancelCountBeforeQuiet = cancel.mock.calls.length
    act(() => {
      document.documentElement.dataset.nightfallQuiet = 'true'
      window.dispatchEvent(new Event('nightfall-quiet'))
    })
    expect(cancel.mock.calls.length).toBeGreaterThan(cancelCountBeforeQuiet)
    expect(screen.getByRole('button', { name: 'Read aloud' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(speak).toHaveBeenCalledTimes(2)
    expect(screen.getByRole('status')).toHaveTextContent(/quiet mode/i)

    // Exit quiet mode, speak again, then change prompt -> stops cleanly.
    act(() => {
      delete document.documentElement.dataset.nightfallQuiet
      window.dispatchEvent(new Event('nightfall-quiet'))
    })
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(screen.getByRole('button', { name: 'Stop reading' })).toBeInTheDocument()
    const cancelBeforeChange = cancel.mock.calls.length
    rerender(<ReadAloudButton text="4 × 27 = ?" unit="muffins" />)
    expect(cancel.mock.calls.length).toBeGreaterThan(cancelBeforeChange)
    expect(screen.getByRole('button', { name: 'Read aloud' })).toBeInTheDocument()

    // Speak then unmount -> cancels cleanly.
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    const cancelBeforeUnmount = cancel.mock.calls.length
    unmount()
    expect(cancel.mock.calls.length).toBeGreaterThan(cancelBeforeUnmount)
  })
})

describe('Native Clear scratch and Undo with autosave in LanternCheck and QuizHost', () => {
  it('clears and undoes LanternCheck scratch while keeping debounced autosave', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    vi.mocked(saveQuizDraft).mockResolvedValue({ saved: true })

    render(
      <LanternCheck
        sessionId="s-sc-1"
        conceptId="arith.mult.double"
        initial={{
          phase: 'question',
          position: 1,
          total: 2,
          work_id: 'w-sc-1',
          item_id: 'i-sc-1',
          prompt: '6 shelves hold 24 books each. How many books altogether?',
          unit: 'books',
        }}
        onReopen={async () => {}}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: /Scratch work/i }))
    const box = screen.getByLabelText(/Scratch work/i)
    fireEvent.change(box, { target: { value: '6 times 20 = 120' } })
    expect(box).toHaveValue('6 times 20 = 120')

    // Clear empties scratch and queues autosave.
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    expect(box).toHaveValue('')
    await act(async () => {
      await vi.advanceTimersByTimeAsync(700)
    })
    expect(saveQuizDraft).toHaveBeenLastCalledWith('s-sc-1', 'w-sc-1', expect.objectContaining({ scratch: '' }))

    // Undo restores cleared scratch and queues autosave.
    fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(box).toHaveValue('6 times 20 = 120')
    await act(async () => {
      await vi.advanceTimersByTimeAsync(700)
    })
    expect(saveQuizDraft).toHaveBeenLastCalledWith('s-sc-1', 'w-sc-1', expect.objectContaining({ scratch: '6 times 20 = 120' }))
  })

  it('clears and undoes QuizHost routine scratch while keeping debounced autosave', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    vi.mocked(saveQuizDraft).mockResolvedValue({ saved: true })
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'q-sc-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiplication',
      question: '25 × 6',
      grading_type: 'numeric',
      done: false,
      grade4: true,
      work_id: 'w-q-sc-1',
      closed_book: true,
      questions_total: 1,
    })

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    fireEvent.click(await screen.findByRole('button', { name: /Scratch work/i }))

    const box = screen.getByLabelText(/Scratch work/i)
    fireEvent.change(box, { target: { value: '120 + 30' } })
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    expect(box).toHaveValue('')
    await act(async () => {
      await vi.advanceTimersByTimeAsync(700)
    })
    expect(saveQuizDraft).toHaveBeenLastCalledWith('q-sc-1', 'w-q-sc-1', expect.objectContaining({ scratch: '' }))

    fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(box).toHaveValue('120 + 30')
    await act(async () => {
      await vi.advanceTimersByTimeAsync(700)
    })
    expect(saveQuizDraft).toHaveBeenLastCalledWith('q-sc-1', 'w-q-sc-1', expect.objectContaining({ scratch: '120 + 30' }))
  })
})

describe('Family QuizHost and ReviewHost calm intros, paper contrast and /learn exits', () => {
  it('renders calm family QuizHost intro without XP/timer promises, uses warm paper controls and exits only to /learn', async () => {
    process.env.MATHUA_GRADE4 = '1'
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'q-fam-intro',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiplication',
      question: '25 × 6 = ?',
      grading_type: 'numeric',
      done: false,
      grade4: true,
      work_id: 'w-intro-1',
      closed_book: true,
      questions_total: 1,
    })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      done: true,
      correct: true,
      feedback: 'Correct!',
      xp: 0,
      retake_available: false,
    })

    const { container } = render(<QuizHost />)
    expect(container.querySelector('[data-observatory="ridge"]')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Independent check' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Start quiz' })).toBeInTheDocument()
    expect(screen.queryByText(/XP for each correct answer/i)).toBeNull()
    expect(screen.queryByText(/Up to 5 questions/i)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Start quiz' }))
    expect(await screen.findByText('25 × 6 = ?')).toBeInTheDocument()
    expect(screen.getByText('No answers scored yet')).toBeInTheDocument()
    expect(screen.getByText('Closed book')).toBeInTheDocument()

    const answerInput = screen.getByLabelText('Your answer')
    fireEvent.change(answerInput, { target: { value: '150' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

    expect(await screen.findByRole('heading', { name: 'Check complete' }, { timeout: 3000 })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Keep learning →' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: /Back to Profile/i })).toBeNull()
    expect(screen.queryByRole('link', { name: /Every question/i })).toBeNull()
    expect(screen.queryByText(/XP awarded/i)).toBeNull()
  })

  it('renders calm family ReviewHost intro without Speed counts or XP promises and exits to /learn when caught up', async () => {
    process.env.MATHUA_GRADE4 = '1'
    vi.mocked(startReviewSession).mockResolvedValueOnce({
      student_id: 's-fam',
      session_id: 'r-empty',
      question: null,
    })

    const { container } = render(<ReviewHost />)
    expect(container.querySelector('[data-observatory="ridge"]')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Independent check' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Start review' })).toBeInTheDocument()
    expect(screen.queryByText(/Speed counts/i)).toBeNull()
    expect(screen.queryByText(/XP for each correct answer/i)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Start review' }))
    expect(await screen.findByRole('heading', { name: 'All caught up' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: /Back to Profile/i })).toBeNull()
  })

  it('preserves generic QuizHost and ReviewHost intros when MATHUA_GRADE4 is not 1', () => {
    process.env.MATHUA_GRADE4 = '0'
    const q = render(<QuizHost />)
    expect(screen.getByText('Before you start')).toBeInTheDocument()
    expect(screen.getByText(/XP for each correct answer/i)).toBeInTheDocument()
    q.unmount()

    render(<ReviewHost />)
    expect(screen.getByText('Speed counts')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Start review →' })).toBeInTheDocument()
  })
})
