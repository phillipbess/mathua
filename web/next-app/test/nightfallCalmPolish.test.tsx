import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { findAnswerField, typeAnswer } from './helpers/answerInput'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import {
  isNightfallReadAloudEnabled,
  setNightfallReadAloudEnabled,
} from '../lib/nightfallReadAloud'
import {
  getNightfallSoundVoice,
  isNightfallQuietEnabled,
  playBlockCompleteSound,
  playCorrectAnswerSound,
  previewNightfallSound,
  resetNightfallSoundForTests,
  setNightfallSoundVoice,
} from '../lib/nightfallSound'
import {
  getStudyBlockMinutes,
  isStudyBlockTargetReached,
  localDateKey,
  pickLessonEncouragement,
  pickStudyBlockHighlight,
  readDailyStudyState,
  readHomeContinuity,
  recordAccomplishment,
  recordStudySessionEvent,
  resetStudyBlockMemoryForTests,
  setStudyBlockMinutes,
  writeDailyStudyState,
} from '../lib/nightfallStudyBlock'
import LearnStepper from '../components/LearnStepper'
import KatexContent from '../components/KatexContent'
import { conceptDisplayLabel } from '../lib/conceptData'
import ReviewHost from '../app/review/ReviewHost'
import QuizHost from '../app/goals/QuizHost'
import LanternCheck from '../app/goals/LanternCheck'
import FamilyEntry from '../components/nightfall/FamilyEntry'
import StudyPreferences from '../components/nightfall/StudyPreferences'
import { ReadAloudButton } from '../components/nightfall/LessonTools'

vi.mock('../lib/api', async importOriginal => {
  const actual = await importOriginal<typeof import('../lib/api')>()
  return {
    ...actual,
    getLessonKPs: vi.fn(),
    getLessonReadiness: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonState: vi.fn(),
    saveLessonState: vi.fn(),
    clearLessonState: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getNext: vi.fn(),
    startReviewSession: vi.fn(),
    submitReviewAnswer: vi.fn(),
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
  }
})

vi.mock('../lib/auth', async importOriginal => {
  const actual = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...actual,
    getToken: vi.fn(() => null),
    getUserInfo: vi.fn(() => null),
    getGuestId: vi.fn(() => 'guest-polish-1'),
  }
})

function installMockAudioContext() {
  const start = vi.fn()
  const stop = vi.fn()
  const connect = vi.fn()
  const setValueAtTime = vi.fn()
  const linearRampToValueAtTime = vi.fn()
  const exponentialRampToValueAtTime = vi.fn()
  const resume = vi.fn(() => Promise.resolve())
  const createOscillator = vi.fn(() => ({
    type: 'sine' as OscillatorType,
    frequency: { setValueAtTime },
    connect,
    start,
    stop,
  }))
  const createGain = vi.fn(() => ({
    gain: {
      setValueAtTime,
      linearRampToValueAtTime,
      exponentialRampToValueAtTime,
    },
    connect,
  }))
  const MockAudioContext = vi.fn(function MockCtx(this: Record<string, unknown>) {
    this.state = 'running'
    this.currentTime = 1
    this.destination = {}
    this.resume = resume
    this.createOscillator = createOscillator
    this.createGain = createGain
  })
  vi.stubGlobal('AudioContext', MockAudioContext)
  return { MockAudioContext, createOscillator, start }
}

describe('Nightfall calm polish: sound, study block, non-punitive feedback and continuity', () => {
  const originalGrade4 = process.env.MATHUA_GRADE4

  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    sessionStorage.clear()
    Element.prototype.scrollIntoView = vi.fn()
    delete document.documentElement.dataset.nightfallQuiet
    resetNightfallSoundForTests()
    resetStudyBlockMemoryForTests()
    process.env.MATHUA_GRADE4 = '1'
    vi.mocked(auth.getToken).mockReturnValue(null)
    vi.mocked(auth.getUserInfo).mockReturnValue(null)
    vi.mocked(auth.getGuestId).mockReturnValue('guest-polish-1')
    vi.mocked(api.getLessonState).mockResolvedValue({ state: null, authoritative: true, clientSeq: 0 })
    vi.mocked(api.saveLessonState).mockResolvedValue(true)
    vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      state: 'learning',
      prerequisites: [],
    } as never)
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.add.carry',
      kps: [
        {
          ordinal: 1,
          label: 'Add four-digit numbers',
          subgoals: ['Line up place values.'],
          worked_example: '1200 + 2300 = 3500. Add each place value column.',
          assets: [],
        },
      ],
    } as never)
  })

  afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.unstubAllGlobals()
    if (originalGrade4 === undefined) delete process.env.MATHUA_GRADE4
    else process.env.MATHUA_GRADE4 = originalGrade4
  })

  it('plays warm lantern chime or wood note, overrides in Quiet mode and prevents sound stacking', () => {
    const { createOscillator } = installMockAudioContext()
    expect(getNightfallSoundVoice()).toBe('chime')

    expect(playCorrectAnswerSound(1000)).toBe(true)
    expect(createOscillator).toHaveBeenCalledTimes(2)

    // Anti-stacking guard blocks rapid repeat within 220 ms.
    expect(playCorrectAnswerSound(1100)).toBe(false)
    expect(createOscillator).toHaveBeenCalledTimes(2)

    // Wood note plays a single warm tone.
    setNightfallSoundVoice('wood')
    expect(playCorrectAnswerSound(1400)).toBe(true)
    expect(createOscillator).toHaveBeenCalledTimes(3)

    // Quiet mode overrides both answer sound, finish chord and preview.
    document.documentElement.dataset.nightfallQuiet = 'true'
    expect(playCorrectAnswerSound(2000)).toBe(false)
    expect(playBlockCompleteSound(2500)).toBe(false)
    expect(previewNightfallSound('chime')).toEqual({ played: false, reason: 'quiet' })
    expect(createOscillator).toHaveBeenCalledTimes(3)

    // Turning Quiet off allows Silence to stay silent and chime finish chord to play.
    document.documentElement.dataset.nightfallQuiet = 'false'
    setNightfallSoundVoice('silent')
    expect(playCorrectAnswerSound(3000)).toBe(false)
    expect(previewNightfallSound('silent')).toEqual({ played: false, reason: 'silent' })
    setNightfallSoundVoice('chime')
    expect(playBlockCompleteSound(3500)).toBe(true)
    expect(createOscillator).toHaveBeenCalledTimes(6)
  })

  it('persists study block settings, isolates per learner and builds truthful evidence highlights', () => {
    expect(getStudyBlockMinutes()).toBe(20)
    setStudyBlockMinutes(15)
    expect(getStudyBlockMinutes()).toBe(15)
    setStudyBlockMinutes(0)
    expect(isStudyBlockTargetReached()).toBe(false)
    setStudyBlockMinutes(20)

    const now = new Date(2026, 11, 17, 15, 0, 0).getTime()
    writeDailyStudyState({
      day: localDateKey(now),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'learner-a')

    expect(isStudyBlockTargetReached(now, 'learner-a')).toBe(true)
    expect(isStudyBlockTargetReached(now, 'learner-b')).toBe(false)

    // Hard day with no recorded events produces no fabricated highlight line.
    expect(pickStudyBlockHighlight([])).toBeNull()
    recordStudySessionEvent('lesson_done', 'Rounding to thousands', now, 'learner-a')
    expect(pickStudyBlockHighlight(readDailyStudyState(now, 'learner-a').events)).toBe(
      'You worked through Rounding to thousands today.',
    )
    recordStudySessionEvent('recovery', 'Rounding to thousands', now + 1000, 'learner-a')
    expect(pickStudyBlockHighlight(readDailyStudyState(now, 'learner-a').events)).toBe(
      'You got a problem right after a tricky one in Rounding to thousands.',
    )

    // Yesterday continuity works strictly per learner.
    const yesterday = new Date(2026, 11, 16, 16, 0, 0).getTime()
    recordAccomplishment('lesson_done', 'Four-digit addition', yesterday, 'learner-a')
    expect(readHomeContinuity(now, 'learner-a')).toBe('Yesterday you worked through Four-digit addition.')
    expect(readHomeContinuity(now, 'learner-b')).toBeNull()

    expect(pickLessonEncouragement(0)).toBeNull()
    expect(pickLessonEncouragement(1)).toBe('There you go! That answer is correct.')
    expect(pickLessonEncouragement(2)).toBe('You kept trying. That answer is correct.')
  })

  it('removes red X on miss, keeps wrong silent, plays chime once on recovery and never replays on resume', async () => {
    const { createOscillator } = installMockAudioContext()
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: '3238 + 3190 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: '2140 + 1350 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: '1100 + 2200 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: false,
        explanation: 'Add ones, tens, hundreds and thousands carefully.',
        expected_answer: '6428',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: '2140 + 1350 = 3490.',
        expected_answer: '3490',
        xp: 1,
        streak: 1,
      } as never)

    render(<LearnStepper conceptId="arith.add.carry" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))

    // Wrong answer: warm non-punitive wording, zero X mark, zero sound.
    const firstInput = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(firstInput, { target: { value: '6429' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/Let’s look at this one\./)).toBeInTheDocument()
    expect(screen.queryByText(/✗/)).toBeNull()
    expect(createOscillator).not.toHaveBeenCalled()

    // Next answer recovers: plays chime once and displays recovery encouragement + shimmer.
    const secondInput = await waitFor(() => {
      const inputs = screen.getAllByLabelText('Your answer')
      expect(inputs.length).toBe(1)
      return inputs[0] as HTMLInputElement
    })
    fireEvent.change(secondInput, { target: { value: '3490' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByTestId('lesson-encouragement')).toHaveTextContent(
      'There you go! That answer is correct.',
    )
    expect(createOscillator).toHaveBeenCalledTimes(2)

    // Resuming an existing lesson must not replay sound.
    cleanup()
    createOscillator.mockClear()
    vi.mocked(api.getLessonState).mockResolvedValueOnce({
      authoritative: true,
      clientSeq: 3,
      state: {
        concept_id: 'arith.add.carry',
        kp_index: 0,
        consecutive: 1,
        answered: 2,
        correct: 1,
        pending_question: { question: '1100 + 2200 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        draft: '33',
      },
    })
    render(<LearnStepper conceptId="arith.add.carry" />)
    expect(await screen.findByDisplayValue('33')).toBeInTheDocument()
    expect(createOscillator).not.toHaveBeenCalled()
  })

  it('triggers the calm observatory card on expiry during feedback, after reload, after error and in Quiet mode without nagging after Keep going', async () => {
    const { createOscillator } = installMockAudioContext()
    const baseNow = new Date(2026, 11, 17, 16, 0, 0).getTime()
    vi.useFakeTimers({ shouldAdvanceTime: true })
    vi.setSystemTime(baseNow)

    // Pre-seed 19m 59.8s persisted before reload so expiry happens during the 350ms feedback beat.
    writeDailyStudyState({
      day: localDateKey(baseNow),
      engagedMs: 20 * 60_000 - 200,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [{ kind: 'recovery', topic: 'Rounding to thousands', at: baseNow - 60_000 }],
    }, 'guest-polish-1')

    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Round 4,200 to the nearest thousand.', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Round 6,800 to the nearest thousand.', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Round 7,100 to the nearest thousand.', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: false,
        explanation: '4,200 is closer to 4,000.',
        expected_answer: '4000',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: '6,800 rounds up to 7,000.',
        expected_answer: '7000',
        xp: 1,
        streak: 1,
      } as never)

    render(<LearnStepper conceptId="arith.round.thousands" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))

    // Answer wrong; during the 350ms feedback beat the 20-min block expires cleanly after an error.
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '5000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(450)
    })

    const ending = await screen.findByTestId('study-block-ending-card')
    expect(ending).toHaveTextContent('A good place to pause')
    expect(ending).toHaveTextContent('You got a problem right after a tricky one in Rounding to thousands.')
    expect(ending).toHaveTextContent('Your place is saved.')
    expect(ending.querySelector('[data-observatory-still="true"]')).not.toBeNull()
    expect(ending.querySelector('[data-constellation="true"]')).not.toBeNull()
    expect(ending.querySelector('[data-window-glow="true"]')).not.toBeNull()
    expect(screen.getByRole('link', { name: 'Done for today' })).toHaveAttribute('href', '/learn')
    const keepGoing = screen.getByRole('button', { name: 'Keep going' })
    expect(keepGoing.textContent).toBe('Keep going')
    // Miss at 19m59s must stay completely silent on ending card mount (no ambiguous chord after error).
    expect(createOscillator).not.toHaveBeenCalled()

    // Explicit click on Done for today plays the warm three-tone finish chord once.
    fireEvent.click(screen.getByRole('link', { name: 'Done for today' }))
    expect(createOscillator).toHaveBeenCalledTimes(3)
    // Reset completedBlockToday so we also verify Keep going below.
    writeDailyStudyState({
      day: localDateKey(Date.now()),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [{ kind: 'recovery', topic: 'Rounding to thousands', at: Date.now() - 60_000 }],
    }, 'guest-polish-1')

    // Clicking Keep going resumes cleanly and does not nag again on the next answer.
    fireEvent.click(keepGoing)
    const nextInput = await screen.findByLabelText('Your answer')
    fireEvent.change(nextInput, { target: { value: '7000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(450)
    })
    expect(screen.queryByTestId('study-block-ending-card')).toBeNull()

    // Verify Quiet mode suppresses audio even when the ending card renders.
    cleanup()
    createOscillator.mockClear()
    document.documentElement.dataset.nightfallQuiet = 'true'
    writeDailyStudyState({
      day: localDateKey(Date.now()),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'guest-polish-1')
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      explanation: '4,200 is closer to 4,000.',
      expected_answer: '4000',
      xp: 0,
      streak: 0,
    } as never)
    render(<LearnStepper conceptId="arith.round.thousands" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '5000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(450)
    })
    expect(await screen.findByTestId('study-block-ending-card')).toBeInTheDocument()
    expect(screen.queryByTestId('study-block-highlight')).toBeNull()
    expect(createOscillator).not.toHaveBeenCalled()
  })

  it('excludes hidden tab time and long idle gaps from engaged study time', async () => {
    const baseNow = new Date(2026, 11, 17, 17, 0, 0).getTime()
    vi.useFakeTimers()
    vi.setSystemTime(baseNow)
    setStudyBlockMinutes(15)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: '5 + 5 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.carry" />)
    await act(async () => { await Promise.resolve() })

    // 4 seconds active engaged reading/thinking.
    await act(async () => { vi.advanceTimersByTime(4000) })

    // Tab becomes hidden for 10 minutes: hidden time must not count.
    Object.defineProperty(document, 'hidden', { configurable: true, value: true })
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    await act(async () => { vi.advanceTimersByTime(10 * 60_000) })
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })

    // 10 minutes with zero pointer/keyboard activity: after 3 min cutoff, idle stops counting.
    await act(async () => { vi.advanceTimersByTime(10 * 60_000) })
    cleanup()

    const state = readDailyStudyState(Date.now(), 'guest-polish-1')
    expect(state.engagedMs).toBeGreaterThanOrEqual(4000)
    expect(state.engagedMs).toBeLessThan(4 * 60_000)
    expect(isStudyBlockTargetReached(Date.now(), 'guest-polish-1')).toBe(false)
  })

  it('respects mid-check boundary in ReviewHost and opens the observatory card on Continue', async () => {
    installMockAudioContext()
    const now = Date.now()
    writeDailyStudyState({
      day: localDateKey(now),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'guest-polish-1')

    vi.mocked(api.startReviewSession).mockResolvedValue({
      session_id: 'rev-block-1',
      question: {
        question: 'Compare 1/2 and 1/4',
        concept_id: 'frac.ops.compare',
        concept_name: 'Comparing fractions',
        attempt_id: 'att-1',
        family_check: false,
      },
    } as never)
    vi.mocked(api.submitReviewAnswer)
      .mockResolvedValueOnce({
        done: false,
        result: { correct: true, feedback: 'Correct!', explanation: 'Halves are larger than fourths.' },
        next_question: {
          question: 'What is 8 × 7?',
          concept_id: 'arith.mult.tables',
          concept_name: 'Times tables',
          attempt_id: 'att-2',
          family_check: false,
        },
        review_outcomes: [{ concept_id: 'frac.ops.compare', concept_name: 'Comparing fractions', correct: true }],
      } as never)
      .mockResolvedValueOnce({
        done: true,
        result: { correct: true, feedback: 'Correct!', explanation: '8 × 7 = 56.' },
        review_outcomes: [
          { concept_id: 'frac.ops.compare', concept_name: 'Comparing fractions', correct: true },
          { concept_id: 'arith.mult.tables', concept_name: 'Times tables', correct: true },
        ],
      } as never)

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: 'Start review' }))
    fireEvent.click(await screen.findByRole('button', { name: '>' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

    // Mid-check: calm pause banner appears beside Next without cutting off the check.
    expect(await screen.findByTestId('review-encouragement')).toHaveTextContent('You remembered that one on your own.')
    expect(screen.getByTestId('study-block-pause-banner')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))

    const input = await screen.findByLabelText('Answer')
    fireEvent.change(input, { target: { value: '56' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue' }))

    const ending = await screen.findByTestId('study-block-ending-card')
    expect(ending).toHaveTextContent('A good place to pause')
    expect(ending).toHaveTextContent('You got a question right on Times tables today.')
    expect(screen.queryByTestId('study-block-needs-look')).toBeNull()
    expect(readHomeContinuity(Date.now(), 'guest-polish-1')).toBe('Earlier today you finished a quick look back.')
  })

  it('names missed skills on StudyBlockEndingCard before exit and preserves them across Done for today and reload', async () => {
    installMockAudioContext()
    const now = Date.now()
    writeDailyStudyState({
      day: localDateKey(now),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'guest-polish-1')

    // Case 1: final review miss -> pause card names missed skill before either exit; Done for today preserves recap after reload.
    vi.mocked(api.startReviewSession).mockResolvedValueOnce({
      session_id: 'rev-miss-1',
      question: {
        question: 'Add 3/10 + 27/100.',
        concept_id: 'arith.dec.add',
        concept_name: 'Adding tenths and hundredths',
        attempt_id: 'att-miss-1',
        family_check: false,
      },
    } as never)
    vi.mocked(api.submitReviewAnswer).mockResolvedValueOnce({
      done: true,
      result: {
        correct: false,
        feedback: 'Not quite.',
        explanation: '3/10 + 27/100 = 30/100 + 27/100 = 57/100.',
        diagnosis: 'Tenths and hundredths are different-sized pieces. Rewrite 3/10 as 30/100 before adding 27/100.',
      },
      review_outcomes: [
        { concept_id: 'arith.dec.add', concept_name: 'Adding tenths and hundredths', correct: false },
      ],
    } as never)

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: 'Start review' }))
    const input = await screen.findByLabelText('Answer')
    fireEvent.change(input, { target: { value: '30/110' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

    // Advisory check: on tenths/hundredths miss, actionable cue renders and reads BEFORE the worked answer.
    const cue = await screen.findByText(/Tenths and hundredths are different-sized pieces/i)
    const worked = screen.getByText(/30\/100 \+ 27\/100 = 57\/100/i)
    expect(cue.compareDocumentPosition(worked) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    const spokenTexts: string[] = []
    class MockUtterance {
      text: string
      voice: SpeechSynthesisVoice | null = null
      rate = 1
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    }
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: vi.fn((u: { text: string }) => { spokenTexts.push(u.text) }),
    })
    expect(screen.queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    fireEvent.click(screen.getByRole('button', { name: /Read aloud/i }))
    expect(spokenTexts.length).toBe(1)
    const speech = spokenTexts[0]
    const firstCue = 'Tenths and hundredths are different-sized pieces.'
    const solution = '3 tenths plus 27 hundredths equals 30 hundredths plus 27 hundredths equals 57 hundredths'
    expect(speech.startsWith(firstCue)).toBe(true)
    expect(speech).toContain(solution)
    expect(speech.indexOf('57 hundredths')).toBeGreaterThan(speech.indexOf(solution))
    expect(speech).not.toContain('57/100')

    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    const ending = await screen.findByTestId('study-block-ending-card')
    expect(ending).toHaveTextContent('A good place to pause')
    const needsLookBox = screen.getByTestId('study-block-needs-look')
    expect(needsLookBox).toHaveTextContent('Needs another look')
    expect(needsLookBox).toHaveTextContent('Adding tenths and hundredths')
    // No scheduling promise on the pause card.
    expect(ending.textContent ?? '').not.toMatch(/tomorrow|next time|scheduled/i)

    // Done for today: no extra submit call; Learn continuity preserves missed skill across reload for same learner only.
    const doneLink = screen.getByRole('link', { name: 'Done for today' })
    fireEvent.click(doneLink)
    expect(vi.mocked(api.submitReviewAnswer)).toHaveBeenCalledTimes(1)
    resetStudyBlockMemoryForTests()
    expect(readHomeContinuity(Date.now(), 'guest-polish-1')).toBe(
      'Earlier today you finished a quick look back. Needs another look: Adding tenths and hundredths.',
    )
    expect(readHomeContinuity(Date.now(), 'other-learner')).toBeNull()

    // Case 2: mixed result (earlier miss followed by final correct) + Keep going exit.
    cleanup()
    vi.mocked(api.submitReviewAnswer).mockClear()
    writeDailyStudyState({
      day: localDateKey(now),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'guest-polish-1')
    vi.mocked(api.startReviewSession).mockResolvedValueOnce({
      session_id: 'rev-mixed-2',
      question: {
        question: 'Compare 1/2 and 1/4',
        concept_id: 'frac.ops.compare',
        concept_name: 'Comparing fractions',
        attempt_id: 'att-mix-1',
        family_check: false,
      },
    } as never)
    vi.mocked(api.submitReviewAnswer)
      .mockResolvedValueOnce({
        done: false,
        result: { correct: false, feedback: 'Not quite.', explanation: '1/2 is larger than 1/4.' },
        next_question: {
          question: 'What is 8 × 7?',
          concept_id: 'arith.mult.tables',
          concept_name: 'Times tables',
          attempt_id: 'att-mix-2',
          family_check: false,
        },
        review_outcomes: [
          { concept_id: 'frac.ops.compare', concept_name: 'Comparing fractions', correct: false },
        ],
      } as never)
      .mockResolvedValueOnce({
        done: true,
        result: { correct: true, feedback: 'Correct!', explanation: '8 × 7 = 56.' },
        review_outcomes: [
          { concept_id: 'frac.ops.compare', concept_name: 'Comparing fractions', correct: false },
          { concept_id: 'arith.mult.tables', concept_name: 'Times tables', correct: true },
        ],
      } as never)

    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: 'Start review' }))
    fireEvent.click(await screen.findByRole('button', { name: '<' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    fireEvent.change(await screen.findByLabelText('Answer'), { target: { value: '56' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Continue' }))

    const mixedEnding = await screen.findByTestId('study-block-ending-card')
    expect(mixedEnding).toHaveTextContent('Needs another look')
    expect(mixedEnding).toHaveTextContent('Comparing fractions')
    expect(readHomeContinuity(Date.now(), 'guest-polish-1')).toBe(
      'Earlier today you finished a quick look back. Needs another look: Comparing fractions.',
    )

    // Keep going reveals full review summary without altering outcomes or submitting again.
    fireEvent.click(screen.getByRole('button', { name: 'Keep going' }))
    const summary = await screen.findByTestId('review-outcome-summary')
    expect(summary).toHaveTextContent('Stayed sharp')
    expect(summary).toHaveTextContent('Times tables')
    expect(summary).toHaveTextContent('Needs another look')
    expect(summary).toHaveTextContent('Comparing fractions')
    expect(vi.mocked(api.submitReviewAnswer)).toHaveBeenCalledTimes(2)

    // Newer relevant completion clears the missed-skill recap for this learner.
    recordAccomplishment('lesson_done', 'Comparing fractions', Date.now(), 'guest-polish-1')
    expect(readHomeContinuity(Date.now(), 'guest-polish-1')).toBe('Earlier today you worked through Comparing fractions.')
    recordAccomplishment('review_done', 'Times tables', Date.now(), 'guest-polish-1', [])
    expect(readHomeContinuity(Date.now(), 'guest-polish-1')).toBe('Earlier today you finished a quick look back.')
  })

  it('shows actionable diagnosis cue before Answer on a LearnStepper miss in family mode', async () => {
    vi.mocked(api.getLessonPractice).mockResolvedValueOnce({
      questions: [{ question: 'Add 3/10 + 27/100.', answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      expected_answer: '57/100',
      explanation: '3/10 = 30/100, and 30/100 + 27/100 = 57/100.',
      diagnosis: 'Tenths and hundredths are different-sized pieces. Rewrite 3/10 as 30/100 before adding 27/100.',
      xp: 0,
      streak: 0,
    } as never)

    render(<LearnStepper conceptId="arith.dec.add" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await screen.findByLabelText('Your answer')
    fireEvent.change(input, { target: { value: '30/110' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    const cue = await screen.findByText(/Tenths and hundredths are different-sized pieces/i)
    expect(screen.queryByText('Answer:')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    const ansLabel = screen.getByText('Answer:')
    expect(cue.compareDocumentPosition(ansLabel) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('shows substantive grader form feedback before Answer on a LearnStepper miss even when diagnosis is empty', async () => {
    vi.mocked(api.getLessonPractice).mockReset()
    vi.mocked(api.submitStudyAnswer).mockReset()
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'Add the mixed numbers \\(4 \\frac{2}{8} + 3 \\frac{3}{8}\\). Write your answer as a mixed number (or whole number).', answer_hint: 'Write an exact whole as a whole number; otherwise write a mixed number.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      expected_answer: '7 5/8',
      feedback: '61/8 has the right value, now trade 56/8 for 7 wholes to write it as a mixed number.',
      explanation: 'Add the wholes (4 + 3 = 7) and fractions (2/8 + 3/8 = 5/8) to get 7 5/8.',
      diagnosis: '',
      xp: 0,
      streak: 0,
    } as never)

    render(<LearnStepper conceptId="frac.mixed.add" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const field = await findAnswerField()
    typeAnswer(field, '61/8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    const cue = await screen.findByText(/61\/8 has the right value, now trade 56\/8 for 7 wholes/i)
    expect(screen.queryByText('Answer:')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    const ansLabel = screen.getByText('Answer:')
    expect(cue.compareDocumentPosition(ansLabel) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('renders tenths (2.3) and hundredths (2.28) decimal number lines in LearnStepper without revealing answers before Check', async () => {
    for (const tc of [
      {
        q: 'A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 3 past 2?',
        ans: '2.3',
        ariaPart: 'at tick 3 past 2',
      },
      {
        q: 'A number line from 2.2 to 2.3 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 2.2?',
        ans: '2.28',
        ariaPart: '8 steps past 2.2',
      },
    ]) {
      vi.mocked(api.getLessonPractice).mockReset()
      vi.mocked(api.submitStudyAnswer).mockReset()
      vi.mocked(api.getLessonPractice).mockResolvedValue({
        questions: [{ question: tc.q, answer_hint: 'Enter a decimal.', answer_input_mode: 'decimal' }],
      } as never)
      vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
        correct: true,
        expected_answer: tc.ans,
        explanation: `Landing at ${tc.ans}.`,
        feedback: 'Correct!',
        xp: 1,
        streak: 1,
      } as never)

      const view = render(<LearnStepper conceptId="arith.dec.intro" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      const nlBefore = await screen.findByTestId('slice2-decimal-number-line')
      expect(nlBefore.textContent).not.toContain(tc.ans)
      const ariaBefore = nlBefore.querySelector('svg')?.getAttribute('aria-label') || ''
      expect(ariaBefore).toContain(tc.ariaPart)
      expect(ariaBefore).not.toContain(tc.ans)

      const field = await findAnswerField()
      typeAnswer(field, tc.ans)
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => {
        expect(screen.getByTestId('slice2-decimal-number-line').textContent).toContain(tc.ans)
      })
      view.unmount()
    }
  })

  it('keeps LanternCheck silent, removes X in QuizHost and avoids leaking answers on dontKnow', async () => {
    const { createOscillator } = installMockAudioContext()

    // Closed-book LanternCheck never plays correct-answer sound on submission.
    vi.mocked(api.submitQuizAnswer).mockResolvedValueOnce({
      correct: true,
      done: false,
      feedback: 'Answer saved.',
      lesson: {
        phase: 'question',
        position: 2,
        total: 3,
        item_id: 'item-2',
        work_id: 'work-2',
        prompt: 'What is 34 × 6?',
      },
    } as never)

    render(
      <LanternCheck
        sessionId="lan-1"
        conceptId="arith.mult.double"
        initial={{
          phase: 'question',
          position: 1,
          total: 3,
          item_id: 'item-1',
          work_id: 'work-1',
          prompt: 'What is 25 × 6?',
        }}
        onReopen={async () => {}}
      />,
    )
    fireEvent.change(screen.getByLabelText('Answer'), { target: { value: '150' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('What is 34 × 6?')).toBeInTheDocument()
    expect(createOscillator).not.toHaveBeenCalled()

    // Routine QuizHost: wrong answer shows warm wording with zero X and zero sound; dontKnow stays silent.
    cleanup()
    vi.mocked(api.startQuizSession).mockResolvedValue({
      session_id: 'quiz-1',
      grade4: true,
      closed_book: true,
      position: 1,
      questions_total: 2,
      question: 'What is 20 + 30?',
      concept_id: 'arith.add.carry',
      concept_name: 'Addition',
      work_id: 'qw-1',
    } as never)
    vi.mocked(api.submitQuizAnswer).mockResolvedValueOnce({
      correct: false,
      done: false,
      feedback: 'Not quite.',
      question: 'What is 40 + 50?',
      concept_id: 'arith.add.carry',
      concept_name: 'Addition',
      work_id: 'qw-2',
    } as never)

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: 'Start quiz' }))
    const qInput = await screen.findByLabelText('Answer')
    fireEvent.change(qInput, { target: { value: '45' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('Let’s look at this one')).toBeInTheDocument()
    expect(screen.queryByText(/✗/)).toBeNull()
    expect(createOscillator).not.toHaveBeenCalled()
  })

  it('renders StudyPreferences with preview/Quiet sync and calm Home continuity without nagging', async () => {
    const { createOscillator } = installMockAudioContext()
    const cancelSpeech = vi.fn()
    vi.stubGlobal('speechSynthesis', {
      cancel: cancelSpeech,
      getVoices: () => [],
      speak: vi.fn(),
    })
    render(<StudyPreferences />)
    const readAloudGroup = screen.getByRole('group', { name: 'Read aloud' })
    expect(within(readAloudGroup).getByRole('button', { name: 'Off' })).toHaveAttribute('aria-pressed', 'true')
    expect(within(readAloudGroup).getByRole('button', { name: 'On' })).toHaveAttribute('aria-pressed', 'false')
    expect(isNightfallReadAloudEnabled()).toBe(false)

    fireEvent.click(within(readAloudGroup).getByRole('button', { name: 'On' }))
    expect(within(readAloudGroup).getByRole('button', { name: 'On' })).toHaveAttribute('aria-pressed', 'true')
    expect(isNightfallReadAloudEnabled()).toBe(true)
    expect(getNightfallSoundVoice()).toBe('chime')
    expect(isNightfallQuietEnabled()).toBe(false)

    fireEvent.click(screen.getByRole('button', { name: 'Wooden note' }))
    expect(getNightfallSoundVoice()).toBe('wood')
    fireEvent.click(screen.getByRole('button', { name: 'Preview sound' }))
    expect(screen.getByRole('status')).toHaveTextContent('Preview played.')
    expect(createOscillator).toHaveBeenCalledTimes(1)

    fireEvent.click(screen.getByRole('button', { name: '30 min' }))
    expect(getStudyBlockMinutes()).toBe(30)

    fireEvent.click(within(readAloudGroup).getByRole('button', { name: 'Off' }))
    expect(within(readAloudGroup).getByRole('button', { name: 'Off' })).toHaveAttribute('aria-pressed', 'true')
    expect(isNightfallReadAloudEnabled()).toBe(false)
    expect(cancelSpeech).toHaveBeenCalledTimes(1)
    expect(getNightfallSoundVoice()).toBe('wood')
    expect(isNightfallQuietEnabled()).toBe(false)

    // Same-document sync and truthful storage failure handling with StudyPreferences + ReadAloudButton mounted together.
    cleanup()
    const speakSameDoc = vi.fn()
    const cancelSameDoc = vi.fn()
    vi.stubGlobal('SpeechSynthesisUtterance', class {
      text: string
      voice: SpeechSynthesisVoice | null = null
      lang = ''
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    })
    vi.stubGlobal('speechSynthesis', {
      cancel: cancelSameDoc,
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: speakSameDoc,
    })
    render(
      <>
        <StudyPreferences />
        <ReadAloudButton text="3 × 28 = ?" unit="books" />
      </>,
    )
    const syncedGroup = screen.getByRole('group', { name: 'Read aloud' })
    expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull()

    // Refused setItem keeps persisted Off state truthful and shows a save-failure notice.
    const setItemSpy = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('quota exceeded')
    })
    try {
      fireEvent.click(within(syncedGroup).getByRole('button', { name: 'On' }))
      expect(within(syncedGroup).getByRole('button', { name: 'Off' })).toHaveAttribute('aria-pressed', 'true')
      expect(within(syncedGroup).getByRole('button', { name: 'On' })).toHaveAttribute('aria-pressed', 'false')
      expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull()
      expect(screen.getByText('Could not save Read aloud preference on this browser.')).toBeVisible()
    } finally {
      setItemSpy.mockRestore()
    }

    // Successful same-document On toggle updates already-mounted ReadAloudButton immediately.
    fireEvent.click(within(syncedGroup).getByRole('button', { name: 'On' }))
    expect(within(syncedGroup).getByRole('button', { name: 'On' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.queryByText('Could not save Read aloud preference on this browser.')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Read aloud' }))
    expect(speakSameDoc).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: 'Stop reading' })).toBeVisible()

    // Refused removeItem keeps persisted On state truthful on both parent and learner with notice.
    const removeItemSpy = vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new Error('storage locked')
    })
    try {
      fireEvent.click(within(syncedGroup).getByRole('button', { name: 'Off' }))
      expect(within(syncedGroup).getByRole('button', { name: 'On' })).toHaveAttribute('aria-pressed', 'true')
      expect(within(syncedGroup).getByRole('button', { name: 'Off' })).toHaveAttribute('aria-pressed', 'false')
      expect(screen.getByRole('button', { name: 'Stop reading' })).toBeVisible()
      expect(screen.getByText('Could not save Read aloud preference on this browser.')).toBeVisible()
    } finally {
      removeItemSpy.mockRestore()
    }

    // Successful same-document Off toggle cancels active reading and removes ReadAloudButton immediately.
    const cancelsBeforeToggleOff = cancelSameDoc.mock.calls.length
    fireEvent.click(within(syncedGroup).getByRole('button', { name: 'Off' }))
    expect(within(syncedGroup).getByRole('button', { name: 'Off' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.queryByText('Could not save Read aloud preference on this browser.')).toBeNull()
    expect(cancelSameDoc.mock.calls.length).toBeGreaterThan(cancelsBeforeToggleOff)
    expect(screen.queryByRole('button', { name: /Read aloud|Stop reading/i })).toBeNull()

    cleanup()
    const yesterday = new Date(Date.now() - 24 * 60 * 60 * 1000).getTime()
    recordAccomplishment('lesson_done', 'Four-digit addition', yesterday, 'guest-polish-1')
    vi.mocked(api.getNext).mockResolvedValue({
      primary: {
        id: 'arith.add.missing',
        conceptId: 'arith.add.missing',
        conceptTitle: 'Finding missing addends',
        kind: 'learn',
        reason: 'new',
        priority: 100,
        action: { type: 'learn', href: '/learn?concept=arith.add.missing' },
        badge: 'New',
        detail: 'Next scheduled lesson',
        cta: 'Start',
      },
      family: { resume: 'study', href: '/learn?concept=arith.add.missing', title: 'Finding missing addends' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    render(<FamilyEntry ready offline={false} reconnect={() => {}} />)
    expect(await screen.findByTestId('home-continuity')).toHaveTextContent(
      'Yesterday you worked through Four-digit addition.',
    )
    expect(screen.getByRole('link', { name: 'Resume' })).toHaveAttribute('href', '/learn?concept=arith.add.missing')
  })

  it('syncs LanternCheck completion with QuizHost to hide pause banner and show StudyBlockEndingCard', async () => {
    installMockAudioContext()
    const now = Date.now()
    writeDailyStudyState({
      day: localDateKey(now),
      engagedMs: 20 * 60_000,
      dismissedTargetMinutes: null,
      completedBlockToday: false,
      events: [],
    }, 'guest-polish-1')

    vi.mocked(api.startQuizSession).mockResolvedValueOnce({
      session_id: 'lan-end-1',
      concept_id: 'arith.mult.double',
      grade4: true,
      done: false,
      lesson: {
        phase: 'question',
        position: 1,
        total: 1,
        item_id: 'item-last',
        work_id: 'work-last',
        prompt: 'What is 25 × 6?',
      },
    } as never)
    vi.mocked(api.submitQuizAnswer).mockResolvedValueOnce({
      correct: true,
      done: true,
      feedback: 'All set.',
      lesson: {
        phase: 'complete',
        position: 1,
        total: 1,
        guidance: 'Your answers are saved.',
        next_href: '/learn?concept=arith.mult.double',
        next_label: 'Practice multiplication',
      },
    } as never)

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    expect(await screen.findByText('What is 25 × 6?')).toBeInTheDocument()
    expect(screen.getByTestId('study-block-pause-banner')).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('Answer'), { target: { value: '150' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    const ending = await screen.findByTestId('study-block-ending-card')
    expect(ending).toHaveTextContent('A good place to pause')
    expect(ending).toHaveTextContent('You completed your independent check today.')
    expect(screen.queryByTestId('study-block-pause-banner')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Keep going' }))
    expect(await screen.findByText('Check complete')).toBeInTheDocument()
    expect(screen.getByText('All set.')).toBeInTheDocument()
    expect(screen.getByText('Your answers are saved.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Practice multiplication' })).toHaveAttribute(
      'href',
      '/learn?concept=arith.mult.double',
    )
    expect(screen.queryByTestId('study-block-pause-banner')).toBeNull()
  })

  it('flushes pending engaged time to outgoing learner on auth-changed without leaking to the next learner', async () => {
    const baseNow = new Date(2026, 11, 17, 18, 0, 0).getTime()
    vi.useFakeTimers()
    vi.setSystemTime(baseNow)
    vi.mocked(auth.getGuestId).mockReturnValue('learner-a')
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: '5 + 5 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.carry" />)
    await act(async () => { await Promise.resolve() })
    // Accumulate 3 seconds in pendingDeltaRef (less than 5s flush interval).
    await act(async () => { vi.advanceTimersByTime(3000) })

    // Switch learner in place before flush.
    vi.mocked(auth.getGuestId).mockReturnValue('learner-b')
    act(() => { window.dispatchEvent(new Event('auth-changed')) })
    cleanup()

    expect(readDailyStudyState(Date.now(), 'learner-a').engagedMs).toBeGreaterThanOrEqual(2000)
    expect(readDailyStudyState(Date.now(), 'learner-b').engagedMs).toBe(0)
  })

  it('keeps both fractions and a neutral comparison blank in accessible math', () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      for (const expression of [
        '$\\frac{2}{3} \\_\\_ \\frac{2}{4}$',
        '\\(\\frac{2}{3} __ \\frac{2}{4}\\)',
      ]) {
        const { container, unmount } = render(<KatexContent>{'Compare: ' + expression + ' (enter <, = or >)'}</KatexContent>)
        const blank = container.querySelector('.g4-compare-box[role="img"][aria-label="blank"]')
        if (!blank) throw new Error('Missing accessible comparison blank between the fractions')
        const fractions = container.querySelectorAll('math mfrac')
        expect(Array.from(fractions, f => f.textContent)).toEqual(['23', '24'])
        expect(fractions[0].compareDocumentPosition(blank) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
        expect(blank.compareDocumentPosition(fractions[1]) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
        expect(container.querySelector('math mphantom, .katex-error, .math-fallback')).toBeNull()
        expect(container.querySelector('math')?.textContent).not.toContain('=')
        unmount()
      }
      const { container } = render(<KatexContent>{'Compare: $\\frac{1}{2} = \\frac{2}{4}$'}</KatexContent>)
      expect(container.querySelector('math mo')).toHaveTextContent('=')
      expect(container.querySelector('.g4-compare-box')).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('renders bordered comparison boxes in Grade 4 mode and unifies Grade 4 concept titles', () => {
    const prev = process.env.MATHUA_GRADE4
    try {
      process.env.MATHUA_GRADE4 = '1'
      expect(conceptDisplayLabel('arith.sub.borrow')).toBe('Subtraction with regrouping')
      expect(conceptDisplayLabel('arith.sub.zeros')).toBe('Subtracting across zeros')
      const { container } = render(
        <KatexContent>{'Compare 4,280 and 4,820. Choose the symbol that makes 4,280 ___ 4,820 true.'}</KatexContent>,
      )
      expect(container.querySelector('.g4-compare-box')).not.toBeNull()
      expect(container.textContent).not.toContain('___')

      cleanup()
      process.env.MATHUA_GRADE4 = '0'
      expect(conceptDisplayLabel('arith.sub.borrow')).toBe('Subtraction with borrowing')
      const { container: offContainer } = render(
        <KatexContent>{'Compare 4,280 and 4,820. Choose the symbol that makes 4,280 ___ 4,820 true.'}</KatexContent>,
      )
      expect(offContainer.querySelector('.g4-compare-box')).toBeNull()
    } finally {
      process.env.MATHUA_GRADE4 = prev
    }
  })

  it('describes pause recovery honestly without claiming a departure', () => {
    const now = new Date(2026, 11, 17, 15, 0, 0).getTime()
    // Continuous recovery inside one sitting must not claim the learner left and came back.
    expect(pickStudyBlockHighlight([{ kind: 'recovery', topic: 'Equivalent fractions', at: now }])).toBe(
      'You got a problem right after a tricky one in Equivalent fractions.',
    )
    expect(pickStudyBlockHighlight([{ kind: 'recovery', topic: 'Equivalent fractions', at: now }])).not.toMatch(/came back/i)
    // Distinct topic and lesson completion keep truthful wording.
    expect(pickStudyBlockHighlight([{ kind: 'lesson_done', topic: 'Estimating sums and differences', at: now }])).toBe(
      'You worked through Estimating sums and differences today.',
    )
    expect(pickStudyBlockHighlight([{ kind: 'review_pass', topic: 'Comparing fractions', at: now }])).toBe(
      'You got a question right on Comparing fractions today.',
    )
    expect(pickStudyBlockHighlight([])).toBeNull()
  })

  it('renders estimate.sum first cue once before worked answer, speaks it first when Read aloud is enabled and serves a fresh retry', async () => {
    const firstQ = 'Round each number to the nearest hundred first, then add to estimate 745 + 293. (enter a number)'
    const retryQ = 'Round each number to the nearest hundred first, then add to estimate 348 + 427. (enter a number)'
    const cueText = 'Numbers rounded to the nearest hundred end in 00. Check the last two digits, round each number to the nearest hundred first, then add the rounded hundreds.'
    const workedText = 'Round 745 to 700 and 293 to 300. Add the rounded hundreds: 700 + 300 = 1000. (The exact sum is 1038.)'

    vi.mocked(api.getLessonKPs).mockResolvedValueOnce({
      concept_id: 'arith.estimate.sum',
      kps: [
        {
          ordinal: 1,
          label: 'Estimate a sum by rounding to the nearest hundred',
          subgoals: ['Round each addend to the nearest hundred first.'],
          worked_example: '382 + 419 -> 400 + 400 = 800.',
          assets: [],
        },
      ],
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: firstQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: retryQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      diagnosis: cueText,
      explanation: workedText,
      expected_answer: '1000',
      xp: 0,
      streak: 0,
    } as never)

    render(<LearnStepper conceptId="arith.estimate.sum" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(firstQ)).toBeInTheDocument()
    // Read aloud remains OFF by default.
    expect(screen.queryByRole('button', { name: /Read aloud/i })).toBeNull()

    typeAnswer(await findAnswerField(), '1001')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    // First cue renders once; worked solution stays collapsed until Show worked answer.
    const cues = await screen.findAllByText(cueText)
    expect(cues).toHaveLength(1)
    expect(screen.queryByText(/Round 745 to 700 and 293 to 300/)).toBeNull()

    // Opt in to Read aloud: while collapsed, Read aloud speaks only the cue; after
    // Show worked answer, it speaks the cue strictly before the worked rounding steps.
    const spoken: string[] = []
    class MockUtterance {
      text: string
      voice: SpeechSynthesisVoice | null = null
      rate = 1
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    }
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: vi.fn((u: { text: string }) => { spoken.push(u.text) }),
    })
    const card = screen.getByText(cueText).closest('[data-feedback-card="miss"]') as HTMLElement
    expect(within(card).queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => { setNightfallReadAloudEnabled(true) })
    fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
    expect(spoken).toHaveLength(1)
    expect(spoken[0]).toContain('end in 00')
    expect(spoken[0]).not.toContain('Round 745 to 700')

    fireEvent.click(within(card).getByRole('button', { name: 'Show worked answer' }))
    const worked = screen.getByText(/Round 745 to 700 and 293 to 300/)
    expect(cues[0].compareDocumentPosition(worked) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
    expect(spoken).toHaveLength(2)
    expect(spoken[1].indexOf('end in 00')).toBeGreaterThanOrEqual(0)
    expect(spoken[1].indexOf('end in 00')).toBeLessThan(spoken[1].indexOf('Round 745 to 700'))

    // A genuinely new retry prompt is served after the miss.
    expect(await screen.findByText(retryQ)).toBeInTheDocument()
  })

  it.each(['Learn', 'Review'] as const)('speaks the price and bill in plain money feedback on %s', async route => {
    const conceptId = 'arith.money.change'
    const question = 'An item costs \\$3.65 and is paid for with a \\$5.00 bill. What is the change in total cents? (enter a whole number of cents)'
    const cue = 'That change is too high. Start at $3.65. Count up to a whole dollar if needed. How many more whole dollars, if any, reach $5.00?'
    const tail = 'Count up from \\$3.65 to \\$4.00. Then add 1 dollar.'
    const result = { correct: false, feedback: 'Incorrect', diagnosis: cue, explanation: cue + ' ' + tail, expected_answer: '135' }
    const spoken: string[] = []
    vi.stubGlobal('SpeechSynthesisUtterance', class {
      constructor(public text: string) {}
    })
    vi.stubGlobal('speechSynthesis', {
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: (u: { text: string }) => { spoken.push(u.text) },
    })
    setNightfallReadAloudEnabled(false)
    const prompt = { question, answer_hint: 'Enter the change in cents.', answer_input_mode: 'numeric' }
    if (route === 'Learn') {
      vi.mocked(api.getLessonKPs).mockResolvedValueOnce({
        concept_id: conceptId, kps: [{ ordinal: 1, label: 'Change', subgoals: [], worked_example: 'Count up.', assets: [] }],
      } as never)
      vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [prompt] } as never)
      vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ ...result, xp: 0, streak: 0 } as never)
      render(<LearnStepper conceptId={conceptId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    } else {
      const topic = { concept_id: conceptId, concept_name: 'Change' }
      vi.mocked(api.startReviewSession).mockResolvedValueOnce({
        student_id: 's1', session_id: 'rev-money',
        question: { ...topic, ...prompt, is_review: true, attempt_id: 'money-1', grading_type: 'exact' },
        remaining: 1, total: 1,
      } as never)
      vi.mocked(api.submitReviewAnswer).mockResolvedValueOnce({
        done: true, result, review_outcomes: [{ ...topic, correct: false }],
      } as never)
      render(<ReviewHost />)
      fireEvent.click(await screen.findByRole('button', { name: /Start review/i }))
    }
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '235' } })
    fireEvent.click(screen.getByRole('button', { name: route === 'Learn' ? 'Check' : 'Check Answer' }))
    const visible = await screen.findByText(cue)
    expect(visible).toBeVisible()
    expect(spoken).toHaveLength(0)
    act(() => { setNightfallReadAloudEnabled(true) })
    const card = visible.closest('[data-feedback-card="miss"]')
    const feedback = card ? within(card as HTMLElement) : screen
    if (route === 'Learn') {
      fireEvent.click(await feedback.findByRole('button', { name: 'Read aloud' }))
      expect(spoken).toEqual(['That change is too high. Start at 3 dollars and 65 cents. Count up to a whole dollar if needed. How many more whole dollars, if any, reach 5 dollars?'])
      spoken.length = 0
      fireEvent.click(feedback.getByRole('button', { name: 'Show worked answer' }))
    }
    fireEvent.click(await feedback.findByRole('button', { name: 'Read aloud' }))
    expect(spoken).toEqual(['That change is too high. Start at 3 dollars and 65 cents. Count up to a whole dollar if needed. How many more whole dollars, if any, reach 5 dollars? Count up from 3 dollars and 65 cents to 4 dollars. Then add 1 dollar.'])
  })

  it('renders dec.compare first teaching move once before worked answer in Learn and Review', async () => {
    const cases = [
      {
        label: 'trailing_zero',
        q: 'Compare 0.5 and 0.50. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)',
        cue: 'A zero at the end adds zero hundredths. Does that change the amount?',
        tail: 'Write both in hundredths: 0.5 = 50 hundredths and 0.50 = 50 hundredths. Since 50 = 50, 0.5 = 0.50.',
        expected: 'equal to (=)',
        pick: 'greater than (>)',
      },
      {
        label: 'leading_fractional_zero',
        q: 'Compare 0.07 and 0.7. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)',
        cue: 'Look just after the point. A zero there means zero tenths.',
        tail: 'Write both in hundredths: 0.07 = 7 hundredths and 0.7 = 70 hundredths. Since 7 < 70, 0.07 < 0.7.',
        expected: 'less than (<)',
        pick: 'greater than (>)',
      },
      {
        label: 'different_whole_parts',
        q: 'Compare 2.9 and 3.01. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)',
        cue: 'Compare the ones place first: 2 ones versus 3 ones.',
        tail: 'Write both in hundredths: 2.9 = 290 hundredths and 3.01 = 301 hundredths. Since 290 < 301, 2.9 < 3.01.',
        expected: 'less than (<)',
        pick: 'greater than (>)',
      },
    ]

    const spoken: string[] = []
    class MockUtterance {
      text: string
      voice: SpeechSynthesisVoice | null = null
      rate = 1
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    }
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: vi.fn((u: { text: string }) => { spoken.push(u.text) }),
    })

    // 1. Learn surface across all three decimal-comparison teaching moves.
    for (const tc of cases) {
      cleanup()
      spoken.length = 0
      setNightfallReadAloudEnabled(false)
      vi.mocked(api.getLessonKPs).mockResolvedValueOnce({
        concept_id: 'arith.dec.compare',
        kps: [
          {
            ordinal: 1,
            label: 'Compare decimals using hundredths',
            subgoals: ['Compare matching place values from left to right.'],
            worked_example: '0.4 = 40 hundredths and 0.38 = 38 hundredths.',
            assets: [],
          },
        ],
      } as never)
      vi.mocked(api.getLessonPractice).mockResolvedValue({
        questions: [
          { question: tc.q, answer_hint: 'Choose one option.', answer_input_mode: 'choice' },
          { question: 'Compare 0.6 and 0.58. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)', answer_hint: 'Choose one option.', answer_input_mode: 'choice' },
        ],
      } as never)
      vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: 'Incorrect choice',
        diagnosis: tc.cue,
        explanation: `${tc.cue} ${tc.tail}`,
        expected_answer: tc.expected,
        xp: 0,
        streak: 0,
      } as never)

      render(<LearnStepper conceptId="arith.dec.compare" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      const choiceBtn = await screen.findByRole('button', { name: new RegExp(tc.pick.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')) })
      fireEvent.click(choiceBtn)
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))

      const cues = await screen.findAllByText(tc.cue)
      expect(cues).toHaveLength(1)
      expect(screen.queryByText('Answer:')).toBeNull()
      const card = cues[0].closest('[data-feedback-card="miss"]') as HTMLElement
      expect(within(card).queryByRole('button', { name: /Read aloud/i })).toBeNull()
      act(() => { setNightfallReadAloudEnabled(true) })
      fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
      expect(spoken).toHaveLength(1)
      expect(spoken[0]).toContain(tc.cue)
      expect(spoken[0]).not.toContain('Write both in hundredths:')

      fireEvent.click(within(card).getByRole('button', { name: 'Show worked answer' }))
      const ansLabel = screen.getByText('Answer:')
      const tailEl = screen.getByText(/Write both in hundredths:/)
      expect(cues[0].compareDocumentPosition(ansLabel) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
      expect(ansLabel.compareDocumentPosition(tailEl) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
      expect(tailEl.textContent).not.toContain(tc.cue)

      fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
      expect(spoken).toHaveLength(2)
      expect(spoken[1].indexOf(tc.cue)).toBeGreaterThanOrEqual(0)
      expect(spoken[1].indexOf(tc.cue)).toBe(spoken[1].lastIndexOf(tc.cue))
      expect(spoken[1].indexOf(tc.cue)).toBeLessThan(spoken[1].indexOf('Write both in hundredths:'))
    }

    // 2. Sibling Review surface deduplicates visible and spoken cue in the same order.
    cleanup()
    spoken.length = 0
    setNightfallReadAloudEnabled(false)
    const revCase = cases[2]
    vi.mocked(api.startReviewSession).mockResolvedValueOnce({
      student_id: 's1',
      session_id: 'rev-dec-1',
      question: {
        concept_id: 'arith.dec.compare',
        concept_name: 'Comparing decimals',
        question: revCase.q,
        is_review: true,
        attempt_id: 'att-dec-1',
        grading_type: 'multiple_choice',
      },
      remaining: 1,
      total: 1,
    } as never)
    vi.mocked(api.submitReviewAnswer).mockResolvedValueOnce({
      done: true,
      result: {
        correct: false,
        feedback: 'Incorrect choice',
        diagnosis: revCase.cue,
        explanation: `${revCase.cue} ${revCase.tail}`,
        expected_answer: revCase.expected,
      },
      review_outcomes: [
        { concept_id: 'arith.dec.compare', concept_name: 'Comparing decimals', correct: false },
      ],
    } as never)

    render(<ReviewHost />)
    fireEvent.click(await screen.findByRole('button', { name: /Start review/i }))
    const revChoice = await screen.findByRole('button', { name: /greater than \(>\)/ })
    fireEvent.click(revChoice)
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

    const revCues = await screen.findAllByText(revCase.cue)
    expect(revCues).toHaveLength(1)
    const revTail = screen.getByText(/Write both in hundredths:/)
    expect(revCues[0].compareDocumentPosition(revTail) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(revTail.textContent).not.toContain(revCase.cue)

    expect(screen.queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => { setNightfallReadAloudEnabled(true) })
    fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }))
    expect(spoken).toHaveLength(1)
    expect(spoken[0].indexOf(revCase.cue)).toBe(0)
    expect(spoken[0].indexOf(revCase.cue)).toBe(spoken[0].lastIndexOf(revCase.cue))
    expect(spoken[0].indexOf(revCase.cue)).toBeLessThan(spoken[0].indexOf('Write both in hundredths:'))
  })

  it('renders dec.intro non-dictating first cue once before answer in Learn with opt-in speech, OFF default and fresh retry', async () => {
    const spoken: string[] = []
    class MockUtterance {
      text: string
      voice: SpeechSynthesisVoice | null = null
      rate = 1
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    }
    vi.stubGlobal('SpeechSynthesisUtterance', MockUtterance)
    vi.stubGlobal('speechSynthesis', {
      cancel: vi.fn(),
      getVoices: () => [{ localService: true, lang: 'en-US', name: 'Local English' }],
      speak: vi.fn((u: { text: string }) => { spoken.push(u.text) }),
    })

    const cases = [
      {
        q: 'A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 9 past 2?',
        retryQ: 'A number line from 4 to 5 is split into 10 equal tenths. Which decimal sits at tick 3 past 4?',
        retryAns: '4.3',
        wrong: '0',
        cue: 'This number line starts at 2, not 0 (0 sits below 2). Each of the 10 equal jumps between 2 and 3 is 1 tenth (0.1). Start at 2 and count forward.',
        tail: 'Each tick between 2 and 3 is 1/10 (0.1). Counting 9 tenths past 2 lands at 2.9.',
        expected: '2.9',
        forbid: ['Keep 2 before the decimal point', 'put 9 in the tenths place'],
      },
      {
        q: 'A number line from 0.4 to 0.5 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 0.4?',
        retryQ: 'A number line from 0.2 to 0.3 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 0.2?',
        retryAns: '0.24',
        wrong: '1.2',
        cue: 'From 0.4 to 1.2 is 8 tenths, not 8 hundredths. Between 0.4 and 0.5, each of the 10 equal steps is 1 hundredth (0.01). Start at 0.4 and count forward by hundredths.',
        tail: 'Each step between 0.4 (0.40) and 0.5 (0.50) is 1/100 (0.01). Moving 8 hundredths past 0.40 lands at 0.48.',
        expected: '0.48',
        forbid: ['Keep 4 in the tenths place', 'put 8 in the hundredths place', '1.2 counts 8 tenths'],
      },
      {
        q: 'A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?',
        retryQ: 'A number line from 3 to 4 is split into 10 equal tenths. Which decimal sits at tick 1 past 3?',
        retryAns: '3.1',
        wrong: '0',
        cue: 'On the line from 0 to 1, each of the 10 equal jumps is 1 tenth. Starting at 0, count 1 tenth forward and check which decimal place records tenths.',
        tail: 'Each tick between 0 and 1 is 1/10 (0.1). Counting 1 tenth past 0 lands at 0.1.',
        expected: '0.1',
        forbid: ['adds 0.1'],
      },
      {
        q: 'A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.0?',
        retryQ: 'A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.5?',
        retryAns: '0.51',
        wrong: '0',
        cue: 'Between 0.0 and 0.1, each of the 10 equal steps is 1 hundredth. Starting at 0.0, which decimal place records 1 hundredth step?',
        tail: 'Each step between 0.0 (0.00) and 0.1 (0.10) is 1/100 (0.01). Moving 1 hundredth past 0.00 lands at 0.01.',
        expected: '0.01',
        forbid: ['is 1 hundredth (0.01). Start at 0.0'],
      },
    ]

    for (const tc of cases) {
      cleanup()
      spoken.length = 0
      setNightfallReadAloudEnabled(false)
      vi.mocked(api.getLessonKPs).mockResolvedValueOnce({
        concept_id: 'arith.dec.intro',
        kps: [
          {
            ordinal: 1,
            label: 'Decimals on a number line',
            subgoals: ['Count equal tenths or hundredths from the left endpoint.'],
            worked_example: '0.65 sits 5 hundredths steps past 0.6.',
            assets: [],
          },
        ],
      } as never)
      vi.mocked(api.getLessonPractice)
        .mockResolvedValueOnce({
          questions: [
            { question: tc.q, answer_hint: 'Enter a decimal.', answer_input_mode: 'text' },
            { question: tc.retryQ, answer_hint: 'Enter a decimal.', answer_input_mode: 'text' },
          ],
        } as never)
        .mockResolvedValueOnce({
          questions: [{ question: tc.retryQ, answer_hint: 'Enter a decimal.', answer_input_mode: 'text' }],
        } as never)
      vi.mocked(api.submitStudyAnswer)
        .mockResolvedValueOnce({
          correct: false,
          feedback: 'Check the scale.',
          diagnosis: tc.cue,
          explanation: tc.tail,
          expected_answer: tc.expected,
          xp: 0,
          streak: 0,
        } as never)
        .mockResolvedValueOnce({
          correct: true,
          feedback: 'Correct!',
          explanation: 'Good count.',
          expected_answer: tc.retryAns,
          xp: 1,
          streak: 1,
        } as never)

      render(<LearnStepper conceptId="arith.dec.intro" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: tc.wrong } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))

      const cues = await screen.findAllByText(tc.cue)
      expect(cues).toHaveLength(1)
      expect(screen.queryByText('Answer:')).toBeNull()
      for (const bad of tc.forbid) {
        expect(cues[0].textContent).not.toContain(bad)
      }
      expect(cues[0].textContent).not.toContain(tc.expected)

      const card = cues[0].closest('[data-feedback-card="miss"]') as HTMLElement
      expect(within(card).queryByRole('button', { name: /Read aloud/i })).toBeNull()
      act(() => { setNightfallReadAloudEnabled(true) })
      fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
      expect(spoken).toHaveLength(1)
      expect(spoken[0]).not.toContain(tc.expected)
      for (const bad of tc.forbid) {
        expect(spoken[0]).not.toContain(bad)
      }

      fireEvent.click(within(card).getByRole('button', { name: 'Show worked answer' }))
      const ansLabel = screen.getByText('Answer:')
      expect(cues[0].compareDocumentPosition(ansLabel) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
      fireEvent.click(within(card).getByRole('button', { name: 'Read aloud' }))
      expect(spoken).toHaveLength(2)
      const cueStart = spoken[1].indexOf(tc.cue)
      const cueEnd = cueStart + tc.cue.length
      expect(cueStart).toBeGreaterThanOrEqual(0)
      expect(cueStart).toBe(spoken[1].lastIndexOf(tc.cue))
      const spokenBeforeAnswer = spoken[1].slice(0, cueEnd)
      for (const bad of tc.forbid) {
        expect(spoken[1]).not.toContain(bad)
      }
      expect(spokenBeforeAnswer).not.toContain(tc.expected)
      expect(spoken[1].slice(cueEnd)).toContain(tc.expected)

      // Fresh retry appears and grades cleanly.
      expect(await screen.findByText(tc.retryQ)).toBeVisible()
      const inputs = screen.getAllByLabelText('Your answer')
      fireEvent.change(inputs[inputs.length - 1]!, { target: { value: tc.retryAns } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      expect(await screen.findByText('✓ Correct')).toBeVisible()
    }
  })
})
