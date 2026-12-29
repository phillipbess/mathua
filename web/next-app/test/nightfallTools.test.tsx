import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent } from '@testing-library/react'
import { cueForSpeech, formatSpokenPrompt, ReadAloudButton } from '../components/nightfall/LessonTools'
import {
  isNightfallReadAloudEnabled,
  NIGHTFALL_READ_ALOUD_KEY,
  setNightfallReadAloudEnabled,
} from '../lib/nightfallReadAloud'
import { getNightfallSoundVoice, isNightfallQuietEnabled } from '../lib/nightfallSound'
import LanternLesson from '../components/LanternLesson'
import type { LanternPage } from '../lib/api'
import LanternCheck from '../app/goals/LanternCheck'
import QuizHost from '../app/goals/QuizHost'
import ReviewHost from '../app/review/ReviewHost'
import { saveQuizDraft, startQuizSession, startReviewSession, submitQuizAnswer, checkLantern } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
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
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  delete document.documentElement.dataset.nightfallQuiet
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

describe('Nightfall ReadAloudButton and spoken prompt formatting', () => {
  function localReader() {
    setNightfallReadAloudEnabled(true)
    const speak = vi.fn()
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      speak, cancel: vi.fn(), getVoices: () => [{ localService: true, lang: 'en-US' }],
    })
    return () => {
      fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
      return (speak.mock.calls.at(-1)?.[0] as MockUtterance).text
    }
  }

  it('hides Read aloud by default from display and tab order, opts in reversibly and stops active speech when turned off', () => {
    const speak = vi.fn()
    const cancel = vi.fn()
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    Object.defineProperty(window, 'speechSynthesis', {
      value: { speak, cancel, getVoices: () => [{ lang: 'en-US', localService: true, name: 'Local English' }] },
      configurable: true,
    })

    const { container } = render(
      <div>
        <p aria-label="Math prompt">3 × 28 = ?</p>
        <ReadAloudButton text="3 × 28 = ?" unit="books" />
      </div>,
    )

    // Default OFF: absent from display and tab order while accessible labels stay intact.
    expect(isNightfallReadAloudEnabled()).toBe(false)
    expect(screen.queryByRole('button', { name: /Read aloud|Stop reading/i })).toBeNull()
    expect(container.querySelectorAll('button, [tabindex]')).toHaveLength(0)
    expect(screen.getByLabelText('Math prompt')).toBeVisible()
    expect(getNightfallSoundVoice()).toBe('chime')
    expect(isNightfallQuietEnabled()).toBe(false)

    // Explicit opt-in reveals Read aloud and allows reading.
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    expect(isNightfallReadAloudEnabled()).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(speak).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: 'Stop reading' })).toHaveAttribute('aria-pressed', 'true')

    // Turning OFF immediately stops active speech and removes button without altering chime or Quiet mode.
    const cancelsBeforeOff = cancel.mock.calls.length
    act(() => {
      setNightfallReadAloudEnabled(false)
    })
    expect(cancel.mock.calls.length).toBeGreaterThan(cancelsBeforeOff)
    expect(screen.queryByRole('button', { name: /Read aloud|Stop reading/i })).toBeNull()
    expect(container.querySelectorAll('button, [tabindex]')).toHaveLength(0)
    expect(getNightfallSoundVoice()).toBe('chime')
    expect(isNightfallQuietEnabled()).toBe(false)

    // Reversible opt-in and cross-tab storage OFF sync also stop active speech cleanly.
    act(() => {
      localStorage.setItem(NIGHTFALL_READ_ALOUD_KEY, '1')
      window.dispatchEvent(new StorageEvent('storage', { key: NIGHTFALL_READ_ALOUD_KEY, newValue: '1' }))
    })
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(screen.getByRole('button', { name: 'Stop reading' })).toBeVisible()
    const cancelsBeforeStorageOff = cancel.mock.calls.length
    act(() => {
      localStorage.removeItem(NIGHTFALL_READ_ALOUD_KEY)
      window.dispatchEvent(new StorageEvent('storage', { key: NIGHTFALL_READ_ALOUD_KEY, newValue: null }))
    })
    expect(cancel.mock.calls.length).toBeGreaterThan(cancelsBeforeStorageOff)
    expect(screen.queryByRole('button', { name: /Read aloud|Stop reading/i })).toBeNull()
    expect(screen.getByLabelText('Math prompt')).toBeVisible()
  })

  it.each<[LanternPage, RegExp, RegExp]>([
    [{ step: 'units' }, /Tens of lights.*Individual lights/i, /120/],
    [{ step: 'bundles' }, /6 times 2 equals 12 bundles.*12 tens.*120 lights/i, /80 lights/],
    [{ step: 'explainTen' }, /top left bundle.*120 lights/i, /80 lights/],
    [{ step: 'smaller' }, /2 times 2 equals 4 bundles.*40 lights/i, /60 lights/],
    [{ step: 'model-fact3', rows: 6, width: 3 }, /6 times 3 equals 18 lights/i, /120/],
    [{ step: 'wall23-meaning' }, /3 columns.*3 amber lights in each row.*whole wall/i, /18|138/],
    [{ step: 'transfer' }, /7 rows of 24/, /20 and 4|168/],
    [{ step: 'transfer', hint_shown: true }, /7 rows of 24.*break 24 into 20 and 4/, /168/],
  ])('speaks the visible instruction on %j without previewing a later answer', (initial, visible, hidden) => {
    const read = localReader()
    render(<LanternLesson initial={initial} />)
    const text = read()
    expect(text).toMatch(visible)
    expect(text).not.toMatch(hidden)
  })

  it('replays the complete visible split wall through the last sum', () => {
    const read = localReader()
    render(<LanternLesson initial={{ step: 'return' }} />)
    fireEvent.click(screen.getByText('Look back at the split wall'))
    expect(screen.getByText('3 × 6 = 18')).toBeVisible()
    expect(screen.getByText('(6 × 20) + (6 × 3)')).toBeVisible()
    expect(screen.getByText('6 × 23 = 120 + 18 = 138')).toBeVisible()
    const speech = read()
    expect(speech).toMatch(/6 times 20 equals 120.*6 times 3 equals 18.*3 times 6 equals 18/)
    expect(speech).toContain('120 plus 18 equals 138')
    expect(speech.match(/138/g)).toHaveLength(1)
  })

  it('asks an unscored tens prediction on Lantern Light the path before revealing 120', () => {
    const read = localReader()
    render(<LanternLesson initial={{ step: 'amber' }} />)
    expect(screen.getByText(/Six rows have two tens each\. How many tens will that make\?/)).toBeVisible()
    const frame0Speech = read()
    expect(frame0Speech).toMatch(/Six rows have two tens each\. How many tens will that make\?/i)
    expect(frame0Speech).not.toMatch(/\b120\b|\b138\b/)
    fireEvent.click(screen.getByRole('button', { name: 'Split each row' }))
    expect(screen.getByText(/12 tens, or 120 blue lights/i)).toBeVisible()
  })

  it('connects rows, columns, grouped products and the sum in the example', () => {
    const read = localReader()
    render(<LanternLesson initial={{ step: 'amber' }} />)
    expect(read()).not.toContain('138')
    fireEvent.click(screen.getByRole('button', { name: 'Split each row' }))
    expect(read()).toContain('6 times 20 equals 120')
    fireEvent.click(screen.getByRole('button', { name: 'Light the last 3 columns' }))
    expect(read()).toMatch(/6 times 3.*3 times 6/)
    fireEvent.click(screen.getByRole('button', { name: 'Add the groups' }))
    expect(screen.getByText('(6 × 20) + (6 × 3)')).toBeVisible()
    expect(read()).toContain('120 plus 18 equals 138')
    fireEvent.click(screen.getByRole('button', { name: 'Try a new wall' }))
    expect(screen.queryByText('(6 × 20) + (6 × 3)')).toBeNull()
    const amberSpeech = read()
    expect(amberSpeech).toMatch(/six rows with 4 amber diamonds per row/i)
    expect(amberSpeech).toMatch(/How many amber lights are in all six rows\?/i)
    expect(amberSpeech).not.toMatch(/\b24\b|\b144\b/)
    fireEvent.change(screen.getByRole('textbox', { name: 'Amber lights' }), { target: { value: '1' } })
    expect(screen.getByText('Amber lights')).toBeVisible()
  })

  it('speaks the givens and retry feedback on guided 6 x 24 without supplying 24 or 144', async () => {
    const read = localReader()
    vi.mocked(checkLantern)
      .mockResolvedValueOnce({ correct: false, lantern: { step: 'amber', wall23_done: true } })
      .mockResolvedValueOnce({ correct: true, lantern: { step: 'total', wall23_done: true } })
      .mockResolvedValueOnce({ correct: false, lantern: { step: 'total', wall23_done: true } })

    render(<LanternLesson initial={{ step: 'amber', wall23_done: true }} />)

    // Before the learner enters 24: speaks givens and question, never 24 or 144.
    const initialAmber = read()
    expect(initialAmber).toMatch(/Six rows with 4 amber diamonds per row/i)
    expect(initialAmber).toMatch(/How many amber lights are in all six rows\?/i)
    expect(initialAmber).not.toMatch(/\b24\b|\b144\b/)

    // Retry feedback on amber is spoken too, still without 24 or 144.
    fireEvent.change(screen.getByRole('textbox', { name: 'Amber lights' }), { target: { value: '10' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/Count just the diamonds/)).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const retryAmber = read()
    expect(retryAmber).toMatch(/Count just the diamonds\. Each of the 6 rows has 4\./i)
    expect(retryAmber).toMatch(/Six rows with 4 amber diamonds per row/i)
    expect(retryAmber).not.toMatch(/\b24\b|\b144\b/)

    // Advance to total: speaks 120 blue lights and 24 amber lights, never 144.
    fireEvent.change(screen.getByRole('textbox', { name: 'Amber lights' }), { target: { value: '24' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('120 blue + 24 amber')).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const initialTotal = read()
    expect(initialTotal).toMatch(/120 blue lights and 24 amber lights/i)
    expect(initialTotal).toMatch(/How many lights are there altogether\?/i)
    expect(initialTotal).not.toMatch(/\b144\b/)

    // Retry feedback on total is spoken too, still without 144.
    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '140' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/Include both groups\. Add 120 and 24\./)).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const retryTotal = read()
    expect(retryTotal).toMatch(/Include both groups\. Add 120 and 24\./i)
    expect(retryTotal).toMatch(/120 blue lights and 24 amber lights/i)
    expect(retryTotal).not.toMatch(/\b144\b/)
  })

  it('speaks visible retry teaching feedback on open practice and warmup without supplying answers', async () => {
    const read = localReader()
    vi.mocked(checkLantern)
      .mockResolvedValueOnce({ correct: false, lantern: { step: 'transfer', rows: 7, width: 24 } })
      .mockResolvedValueOnce({ correct: false, lantern: { step: 'transfer', rows: 7, width: 24, hint_shown: true } })
      .mockResolvedValueOnce({ correct: false, lantern: { step: 'check-7x4', rows: 7, width: 4 } })

    const first = render(<LanternLesson initial={{ step: 'transfer', rows: 7, width: 24 }} />)
    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '160' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/Not quite\. Check your count or ask for a hint/)).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const openRetry = read()
    expect(openRetry).toMatch(/Not quite\. Check your count or ask for a hint/i)
    expect(openRetry).toMatch(/7 rows of 24 lights/i)
    expect(openRetry).not.toMatch(/20 and 4|\b168\b/)

    // With hint shown on a second miss, retry speaks escalated feedback, prompt and hint without 168.
    fireEvent.change(screen.getByRole('textbox', { name: 'Total lights' }), { target: { value: '164' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/Use Scratch work to write the tens product and the ones product separately/)).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const hintedRetry = read()
    expect(hintedRetry).toMatch(/Use Scratch work to write the tens product and the ones product separately/i)
    expect(hintedRetry).toMatch(/7 rows of 24 lights.*break 24 into 20 and 4/i)
    expect(hintedRetry).not.toMatch(/\b168\b/)
    first.unmount()

    // Warmup numeric retry speaks visible teaching feedback and prompt without 28.
    render(<LanternLesson initial={{ step: 'check-7x4', rows: 7, width: 4 }} />)
    fireEvent.change(screen.getByRole('textbox', { name: 'Lights' }), { target: { value: '20' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText(/Count 7 equal rows with 4 lights in each row\./)).toBeVisible()
    await screen.findByRole('button', { name: 'Read aloud' })
    const warmupRetry = read()
    expect(warmupRetry).toMatch(/Count 7 equal rows with 4 lights in each row\./i)
    expect(warmupRetry).toMatch(/7 rows each have 4 lights\. How many lights altogether\?/i)
    expect(warmupRetry).not.toMatch(/\b28\b/)
  })

  it('separates lesson emphasis, arithmetic and dollar signs before speaking', () => {
    expect(formatSpokenPrompt('**$75^\\circ - 20^\\circ = 55^\\circ$**')).toBe('75 degrees minus 20 degrees equals 55 degrees')
    expect(formatSpokenPrompt('**$6 \\times 4$** or 6 * 4')).toBe('6 times 4 or 6 times 4')
    expect(formatSpokenPrompt('Pay **\\$3.65** with a **\\$5.00** bill.')).toBe('Pay 3 dollars and 65 cents with a 5 dollar bill.')
    expect(formatSpokenPrompt('\\$0.01 and \\$1.00')).toBe('1 cent and 1 dollar')
    expect(formatSpokenPrompt('**$35\\text{¢}$**')).toBe('35 cents')
    expect(formatSpokenPrompt('$2{,}050\\text{ m}$')).toBe('2,050 meters')
    expect(formatSpokenPrompt('$1\\text{ m} = 100\\text{ cm}$')).toBe('1 meter equals 100 centimeters')
    expect(formatSpokenPrompt('$1^\\circ$')).toBe('1 degree')
    expect(formatSpokenPrompt('$\\frac{3}{4} - \\frac{1}{4}$')).toBe('3 fourths minus 1 fourth')
    expect(formatSpokenPrompt('X-marks and a 4-digit number')).toBe('X-marks and a 4-digit number')
  })

  it('keeps transitions and emphasis distinct from mathematical operators', () => {
    expect(formatSpokenPrompt("Start at 4 -> 4, 10, 16.")).toBe('Start at 4 to 4, 10, 16.')
    expect(formatSpokenPrompt('Compare 6 - 2 > 3')).toBe('Compare 6 minus 2 is greater than 3')
    expect(formatSpokenPrompt('*$6$ times what number makes $42$?*')).toBe('6 times what number makes 42?')
    expect(formatSpokenPrompt('Compute 3*4*2 and (4 + 12) x 9')).toBe('Compute 3 times 4 times 2 and the sum of 4 and 12 times 9')
    expect(formatSpokenPrompt('Plant height in cm.')).toBe('Plant height in centimeters.')
  })

  it('speaks units outside math spans and keeps ordinary uses of in intact', () => {
    expect(formatSpokenPrompt(cueForSpeech('arith.money.change', 'Count from $0.01 to \\$1.00. Pay with a $5.00 bill.')))
      .toBe('Count from 1 cent to 1 dollar. Pay with a 5 dollar bill.')
    const comparison = formatSpokenPrompt(cueForSpeech('arith.dec.compare', 'Compare $0.01$ with $1.00$.'))
    expect(comparison).toContain('0.01')
    expect(comparison).not.toMatch(/dollar|cent/)
    expect(formatSpokenPrompt('**$28 + 15 = 43$ sq ft**')).toBe('28 plus 15 equals 43 square feet')
    expect(formatSpokenPrompt('$1$ sq ft and $4$ ft')).toBe('1 square foot and 4 feet')
    expect(formatSpokenPrompt('A rope is $48$ cm long.')).toBe('A rope is 48 centimeters long.')
    expect(formatSpokenPrompt('1 ft = 12 in, 2 ft = 24 in and 3 ft = 36 in.'))
      .toBe('1 foot equals 12 inches, 2 feet equals 24 inches and 3 feet equals 36 inches.')
    expect(formatSpokenPrompt('$1\\text{ in}$ and $?\\text{ ft} = 72\\text{ in}$'))
      .toBe('1 inch and how many feet equals 72 inches')
    expect(formatSpokenPrompt('Keep the 4 in the tens place. Split 12 in half.'))
      .toBe('Keep the 4 in the tens place. Split 12 in half.')
  })

  it('keeps each fraction and comparison intact in the spoken explanation', () => {
    const plot = '$1\\frac{3}{4} + 1\\frac{3}{4} = \\mathbf{3\\frac{1}{2}}$ inches.'
    expect(formatSpokenPrompt(plot)).toBe('1 and 3 fourths plus 1 and 3 fourths equals 3 and 1 half inches.')
    expect(formatSpokenPrompt('1 3/4 inches')).toBe('1 and 3 fourths inches')
    expect(formatSpokenPrompt('3/10 + 4/100')).toBe('3 tenths plus 4 hundredths')
    expect(formatSpokenPrompt('3/8 < 1/2')).toBe('3 eighths is less than 1 half')
    expect(formatSpokenPrompt('0.07 < 0.7')).toBe('0.07 is less than 0.7')
    expect(formatSpokenPrompt('$\\frac{3 \\times 10}{10 \\times 10}$')).toBe('start fraction 3 times 10 over 10 times 10 end fraction')
    expect(formatSpokenPrompt('$4 \\times (3 + 6)$')).toBe('4 times the sum of 3 and 6')
  })

  it('formats math prompts into plain spoken English with times and units', () => {
    expect(formatSpokenPrompt('$3 \\times 28 = ?$', 'books')).toBe('3 times 28 equals how many books?')
    expect(formatSpokenPrompt('27 x 6 = ?')).toBe('27 times 6 equals how many?')
    expect(formatSpokenPrompt('Explain x.')).toBe('Explain x.')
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

    setNightfallReadAloudEnabled(true)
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

    expect(await screen.findByText('✓ Correct!')).toBeInTheDocument()
    fireEvent.click(await screen.findByRole('button', { name: 'Continue →' }))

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
