import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import PrerequisitePanel from '../components/PrerequisitePanel'
import LearnStepper from '../components/LearnStepper'
import OnboardPage from '../app/onboard/page'
import ParentPage from '../app/family/page'
import NightSkyMap from '../components/nightfall/NightSkyMap'
import FractionPracticeVisual from '../components/grade4/FractionPracticeVisual'
import MathLiveField, { type MathLiveFieldHandle } from '../components/math/MathLiveField'
import { incompleteAnswerGuidance } from '../lib/answerFormat'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { findAnswerField, findMathField, typeAnswer } from './helpers/answerInput'

const pushMock = vi.fn()
vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: pushMock, replace: vi.fn(), back: vi.fn() }),
  usePathname: () => '/learn',
  useSearchParams: () => new URLSearchParams(),
  notFound: vi.fn(),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    familyPauseActive: vi.fn(),
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    getLessonState: vi.fn(),
    saveLessonState: vi.fn(),
    clearLessonState: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getNext: vi.fn(),
    getProgress: vi.fn(),
    getGrade4Sky: vi.fn(),
    login: vi.fn(),
    startGoalDiagnostic: vi.fn(),
    resumeGoalDiagnostic: vi.fn(),
    submitGoalAnswer: vi.fn(),
    getGoalPlan: vi.fn(),
    skipGoalQuestion: vi.fn(),
    retryGoalQuestion: vi.fn(),
  }
})

vi.mock('../lib/auth', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...mod,
    authedFetch: vi.fn(),
    ensureGuestToken: vi.fn(),
  }
})

vi.mock('../components/nightfall/StudyPreferences', () => ({
  default: () => <div data-testid="study-prefs" />,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <main>{children}</main>,
}))

vi.mock('../components/Footer', () => ({
  default: () => null,
}))

vi.mock('../hooks/useTheme', () => ({
  useTheme: () => ({ mounted: true, theme: 'dark', toggleTheme: vi.fn() }),
}))

const scrollIntoViewMock = vi.fn()

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  sessionStorage.clear()
  scrollIntoViewMock.mockClear()
  Object.defineProperty(Element.prototype, 'scrollIntoView', {
    configurable: true,
    writable: true,
    value: scrollIntoViewMock,
  })
  Object.defineProperty(window, 'scrollTo', {
    configurable: true,
    writable: true,
    value: vi.fn(),
  })
  vi.mocked(auth.ensureGuestToken).mockResolvedValue('guest_tok')
  vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 0 })
  vi.mocked(api.saveLessonState).mockResolvedValue(true)
  vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
  vi.mocked(api.getNext).mockResolvedValue({ primary: null, alternatives: [] } as never)
  vi.mocked(api.getProgress).mockResolvedValue({})
})

afterEach(() => {
  cleanup()
  vi.unstubAllEnvs()
})

describe('BLIND-END-USER Finding 1 & 2: Prerequisite recovery and comma format guidance', () => {
  it('routes PrerequisitePanel to /learn in learn mode and keeps /study by default', () => {
    const prereqs = [{ conceptId: 'arith.add.triple', title: 'Three-digit addition', state: 'in_progress', met: false }]
    const stack = ['/learn?concept=arith.add.four_digit']
    const { rerender } = render(
      <PrerequisitePanel prerequisites={prereqs} returnStack={stack} actionTarget="learn" />,
    )
    const learnLink = screen.getByRole('link', { name: 'Open lesson →' })
    expect(screen.getByText(/Keep practicing for accuracy/)).toBeVisible()
    expect(screen.getByText(/Practice needed · Required prerequisite/)).toBeVisible()
    expect(learnLink.getAttribute('href')).toBe(
      '/learn?concept=arith.add.triple&return=%2Flearn%3Fconcept%3Darith.add.four_digit',
    )

    rerender(<PrerequisitePanel prerequisites={[...prereqs, { ...prereqs[0], conceptId: 'arith.sub.double', title: 'Two-digit subtraction' }]} returnStack={stack} actionTarget="learn" />)
    expect(screen.getByRole('link', { name: /Open Three-digit addition/ })).toBeVisible()
    expect(screen.getByRole('link', { name: /Open Two-digit subtraction/ })).toBeVisible()
    expect(screen.getByText(/Start with one of these lessons/)).toBeVisible()
    rerender(<PrerequisitePanel prerequisites={[...prereqs, { ...prereqs[0], conceptId: 'arith.sub.double', title: 'Two-digit subtraction' }, { ...prereqs[0], conceptId: 'arith.place.tens', title: 'Tens and ones' }]} returnStack={stack} actionTarget="learn" />)
    expect(screen.getByText(/Start with one of these lessons/)).toBeVisible()
    expect(screen.getAllByRole('link', { name: /Open / })).toHaveLength(3)
    rerender(<PrerequisitePanel prerequisites={[{ ...prereqs[0], state: 'mastered', met: true }]} actionTarget="learn" />)
    expect(screen.getByText(/Requirement met/)).toBeVisible()
    rerender(<PrerequisitePanel prerequisites={[{ ...prereqs[0], minimumMore: 2 }]} actionTarget="learn" />)
    expect(screen.getByText(/Try at least 2 more problems/)).toBeVisible()
    expect(screen.queryByText(/Mastered/)).toBeNull()
    rerender(<PrerequisitePanel prerequisites={prereqs} returnStack={stack} />)
    const studyLink = screen.getByRole('link', { name: 'Study →' })
    expect(studyLink.getAttribute('href')).toBe(
      '/study?concept=arith.add.triple&return=%2Flearn%3Fconcept%3Darith.add.four_digit',
    )
  })

  it('keeps a first prerequisite miss visible as practice needed on return', () => {
    const step = { conceptId: 'frac.basics.number_line', title: 'Fractions on the number line', state: 'unlocked', eligible: true, met: false }
    // A first miss can leave the access state unchanged. Only the count is new.
    const { rerender } = render(<PrerequisitePanel prerequisites={[step]} actionTarget="learn" />)
    expect(screen.queryByText(/Try at least|Keep practicing/)).toBeNull()
    rerender(<PrerequisitePanel prerequisites={[{ ...step, minimumMore: 5 }]} actionTarget="learn" />)
    expect(screen.getByText(/Try at least 5 more problems/)).toBeVisible()
    expect(screen.queryByText(/Not started|Requirement met/)).toBeNull()
    expect(screen.getByText(/Practice needed · Required prerequisite/)).toBeVisible()
    expect(screen.getByRole('link', { name: 'Open lesson →' })).toBeVisible()
    // Provisional repairs may omit a count. Availability still says nothing about prior attempts.
    rerender(<PrerequisitePanel prerequisites={[step]} actionTarget="learn" />)
    expect(screen.queryByText(/Not started|Try at least|Keep practicing/)).toBeNull()
    expect(screen.getByText(/Practice needed · Required prerequisite/)).toBeVisible()
    rerender(<PrerequisitePanel prerequisites={[step]} />)
    expect(screen.getByText(/Not started · Required prerequisite/)).toBeVisible()
  })

  it('offers a look back instead of another round when no prerequisite practice is available', () => {
    const wall = { conceptId: 'arith.mult.double', title: 'Two-digit multiplication', state: 'in_progress', met: false, eligible: true, practiceHold: 'round_complete' as const }
    const add = { conceptId: 'arith.add.carry', title: 'Addition with carrying', state: 'in_progress', met: true, eligible: true }
    const { rerender } = render(<PrerequisitePanel prerequisites={[wall]} actionTarget="learn" />)
    expect(screen.getByText(/You finished this round/)).toBeVisible()
    expect(screen.getByText(/After you answer a practice question, come back here/i)).toBeVisible()
    expect(screen.getByText(/Look for .Try a fresh check/i)).toBeVisible()
    expect(screen.queryByRole('link', { name: /Try a fresh check/ })).toBeNull()
    expect(screen.getByRole('link', { name: /Look back at Two-digit multiplication/ })).toHaveAttribute('href', '/learn?concept=arith.mult.double')
    expect(screen.queryByText(/Practice needed|another round|Keep practicing|Start here/i)).toBeNull()
    expect(screen.getByText(/show this skill again/i)).toBeVisible()
    rerender(<PrerequisitePanel prerequisites={[{ ...wall, practiceHold: 'check_ready' }, add]} actionTarget="learn" />)
    expect(screen.getByRole('link', { name: /Try a fresh check/ })).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(screen.getByRole('link', { name: /Look back at Two-digit multiplication/ })).toBeVisible()
    expect(screen.queryByText(/Check Learn later|Practice needed|finished this round/i)).toBeNull()
    rerender(<PrerequisitePanel prerequisites={[wall, add]} actionTarget="learn" />)
    expect(screen.getByText(/Requirement met/)).toBeVisible()
    expect(screen.queryByText(/Practice needed|another round|Keep practicing|Start here/i)).toBeNull()
    rerender(<PrerequisitePanel prerequisites={[wall, { ...add, met: false, minimumMore: 2 }]} actionTarget="learn" />)
    expect(screen.getAllByRole('link')[0]).toHaveTextContent('Open Addition with carrying')
    expect(screen.getByText(/Try at least 2/)).toBeVisible()
    rerender(<PrerequisitePanel prerequisites={[{ ...add, met: false, minimumMore: 2, practiceHold: 'cooldown' }]} actionTarget="learn" />)
    expect(screen.getByText(/taking a break/i)).toBeVisible()
    expect(screen.getByRole('link', { name: 'See break details for Addition with carrying →' })).toHaveAttribute('href', '/learn?concept=arith.add.carry')
    expect(screen.getByText(/choose another topic on Learn/i)).toBeVisible()
    expect(screen.queryByText(/still open the lessons/i)).toBeNull()
    expect(screen.queryByText(/Try at least|another round|tomorrow|today/i)).toBeNull()
    rerender(<PrerequisitePanel prerequisites={[wall]} />)
    expect(screen.getByRole('link', { name: 'Study →' })).toBeVisible()
    expect(screen.queryByText(/Check Learn later/)).toBeNull()
  })

  it('gives neutral comma-placement guidance for 86,15 and 85,15 without blocking valid 8,615 or genuine misses', () => {
    const q = 'What is 4,477 + 4,138? (enter a number)'
    const gRightDigits = incompleteAnswerGuidance('arith.add.four_digit', q, '86,15', true)
    const gWrongDigits = incompleteAnswerGuidance('arith.add.four_digit', q, '85,15', true)
    expect(gRightDigits).toMatch(/comma placement/i)
    expect(gRightDigits).toBe(gWrongDigits)
    for (const bad of ['042,308', '4000,000', '86, 15', ',8615', '8615,']) {
      expect(incompleteAnswerGuidance('arith.add.four_digit', q, bad, true)).toMatch(/comma placement/i)
    }
    expect(incompleteAnswerGuidance('arith.add.four_digit', q, '8,615', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.add.four_digit', q, '8615', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.add.four_digit', q, '5084', true)).toBeNull()
    expect(incompleteAnswerGuidance('arith.add.four_digit', q, '86,15', false)).toBeNull()
    // Comma-separated factor lists stay unaffected.
    expect(incompleteAnswerGuidance('arith.factor.find', 'List all factors of 20.', '1,2,4,5,10,20', true)).toBeNull()
  })

  it('surfaces PrerequisitePanel before offering a new input when study answer returns blocked_prerequisites', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add four-digit numbers', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      prerequisites: [{ conceptId: 'arith.add.triple', title: 'Three-digit addition', state: 'in_progress', met: true }],
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'What is 4,477 + 4,138? (enter a number)', answer: '8615', grading_type: 'numeric' },
        { question: 'What is 5,444 + 4,144? (enter a number)', answer: '9588', grading_type: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      feedback: 'Not quite.',
      diagnosis: 'Check the tens trade.',
      explanation: 'Add ones, then tens, then hundreds, then thousands.',
      expected_answer: '8615',
      xp: 0,
      blocked_prerequisites: ['arith.add.triple'],
      blocked_prerequisite_details: [
        { conceptId: 'arith.add.triple', title: 'Three-digit addition', state: 'in_progress', met: false },
      ],
    })

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await screen.findByLabelText('Your answer')

    // Formatting-only misplaced comma gives neutral guidance with zero submit calls.
    typeAnswer(input, '86,15')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/comma placement/i)
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()

    // Genuine wrong answer submits once, triggers blocked_prerequisites gate without serving 5,444 + 4,144.
    typeAnswer(input, '8515')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const gate = await screen.findByTestId('prereq-gate-card', {}, { timeout: 3000 })
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(screen.queryByText(/5,444 \+ 4,144/)).toBeNull()
    expect(screen.queryByRole('button', { name: 'Check' })).toBeNull()
    const link = within(gate).getByRole('link', { name: 'Open lesson →' })
    expect(link.getAttribute('href')).toBe(
      '/learn?concept=arith.add.triple&return=%2Flearn%3Fconcept%3Darith.add.four_digit',
    )
  })

  it('keeps the prerequisite route on Home resume for that unfinished bookmark only', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'arith.add.triple'
    const parent = '/learn?concept=arith.add.four_digit'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add three-digit numbers', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, missing: [], weak: [],
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'What is 138 + 390?', answer_hint: 'Enter a whole number.' }],
    } as never)
    const initial = render(<LearnStepper conceptId={cid} returnStack={[parent]} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    typeAnswer(await screen.findByLabelText('Your answer'), '528')
    initial.unmount()
    const saved = vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    if (!saved?.client_seq) throw new Error('Missing saved draft revision')
    expect(saved.draft).toBe('528')
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, state: saved, clientSeq: saved.client_seq,
    })
    const back = /Back to Adding multi-digit numbers/i
    const resumed = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByLabelText('Your answer')).toHaveValue('528')
    expect(screen.getByRole('link', { name: back })).toHaveAttribute('href', parent)
    expect(screen.queryByText(/You can go back now/)).toBeNull()
    resumed.unmount()
    // A local edit that won over an older server draft keeps its route
    // when the existing reconciliation resaves with a new sequence.
    localStorage.setItem('mathua_g4_lesson_state:guest_learner:' + cid, JSON.stringify({ ...saved, local_dirty: true }))
    vi.mocked(api.getLessonState).mockResolvedValueOnce({
      authoritative: true, state: { ...saved, draft: '52', client_seq: saved.client_seq - 1 }, clientSeq: saved.client_seq - 1,
    })
    const caughtUp = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByLabelText('Your answer')).toHaveValue('528')
    expect(screen.getByRole('link', { name: back })).toHaveAttribute('href', parent)
    caughtUp.unmount()
    const latest = vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    if (!latest?.client_seq || latest.client_seq <= saved.client_seq) throw new Error('Missing resaved bookmark')
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: latest, clientSeq: latest.client_seq })
    // Entering an already saved prerequisite from a different lesson must
    // update the route even when the child makes no further edit.
    const alternate = '/learn?concept=arith.sub.zeros'
    const detour = render(<LearnStepper conceptId={cid} returnStack={[alternate, parent]} />)
    await screen.findByLabelText('Your answer')
    detour.unmount()
    const next = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByLabelText('Your answer')).toHaveValue('528')
    expect(screen.getByRole('link', { name: /Back to Subtracting across zeros/i }))
      .toHaveAttribute('href', alternate + '&return=' + encodeURIComponent(parent))
    next.unmount()
    // A newer attempt at the very same problem must not inherit the old route.
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, state: { ...latest, client_seq: latest.client_seq + 1 }, clientSeq: latest.client_seq + 1,
    })
    render(<LearnStepper conceptId={cid} />)
    await screen.findByLabelText('Your answer')
    expect(screen.queryByRole('link', { name: back })).toBeNull()
    expect(screen.queryByRole('link', { name: /Back to Subtracting across zeros/i })).toBeNull()
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it('shows a clear Back to Adding multi-digit numbers return link in family mode when opened with returnStack', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add three-digit numbers', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.triple',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'What is 125 + 234?', answer: '359', grading_type: 'numeric' },
        { question: 'What is 312 + 145?', answer: '457', grading_type: 'numeric' },
      ],
    } as never)
    render(
      <LearnStepper
        conceptId="arith.add.triple"
        returnStack={['/learn?concept=arith.add.four_digit']}
      />,
    )
    const back = await screen.findByRole('link', { name: /Back to Adding multi-digit numbers/i })
    expect(back.getAttribute('href')).toBe('/learn?concept=arith.add.four_digit')
    expect(screen.queryByText(/You can go back now/)).toBeNull()
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.four_digit', ready: true, eligible: true, missing: [], weak: [],
    })
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ correct: true, feedback: 'Correct!', xp: 0 })
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    typeAnswer(await screen.findByLabelText('Your answer'), '359')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('link', { name: /You can go back now/ })).toHaveAttribute('href', '/learn?concept=arith.add.four_digit')
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('scrolls the miss feedback card into view on mobile instead of stealing focus to the next input', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add four-digit numbers', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'What is 2,345 + 1,234?', answer: '3579', grading_type: 'numeric' },
        { question: 'What is 4,111 + 2,222?', answer: '6333', grading_type: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      feedback: 'Not quite.',
      diagnosis: 'Check the ones column.',
      explanation: '5 + 4 = 9 in the ones place.',
      expected_answer: '3579',
      xp: 0,
    })

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await screen.findByLabelText('Your answer')
    typeAnswer(input, '3570')
    scrollIntoViewMock.mockClear()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    await screen.findByText(/4,111 \+ 2,222/, {}, { timeout: 3000 })
    // The next card can be visible before its post-mount scroll effect runs.
    await waitFor(() => expect(scrollIntoViewMock).toHaveBeenCalledWith(expect.objectContaining({ block: 'start' })))
    const next = screen.getByLabelText('Your answer')
    expect(next).not.toHaveFocus()
    expect(document.querySelector('[data-feedback-card="miss"]')).toHaveFocus()
    fireEvent.click(screen.getByRole('button', { name: 'Go to the next answer' }))
    await waitFor(() => expect(next).toHaveFocus())
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('shows calm parent pause notice when LearnStepper load or Check hits 409 FAMILY_PAUSED and saves draft immediately', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const pausedErr = Object.assign(new Error('Lesson practice fetch failed: 409: Lessons are paused. Your work is saved.'), {
      status: 409,
      code: 'FAMILY_PAUSED',
      pausedUntil: '2026-12-30',
      serverMessage: 'Lessons are paused. Your work is saved.',
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add four-digit numbers', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    vi.mocked(api.getLessonPractice).mockRejectedValueOnce(pausedErr)

    const { unmount } = render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByRole('status')).toHaveTextContent(/paused by a parent/i)
    expect(screen.queryByText(/Lesson practice fetch failed/i)).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' }).getAttribute('href')).toBe('/learn')
    unmount()

    // Check while paused persists the typed draft immediately rather than losing it to clearPendingSaveTimer.
    vi.mocked(api.getLessonPractice).mockResolvedValueOnce({
      questions: [{ question: 'What is 5,444 + 4,144? (enter a number)', answer: '9588', grading_type: 'numeric' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockRejectedValueOnce(pausedErr)
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await screen.findByLabelText('Your answer')
    typeAnswer(input, '9588')
    vi.mocked(api.familyPauseActive).mockResolvedValue(true)
    fireEvent.focus(window)
    await screen.findByText('Lessons are paused')
    expect(screen.queryByRole('button', { name: 'Check' })).toBeNull()
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
    vi.mocked(api.familyPauseActive).mockResolvedValue(null)
    await act(async () => { fireEvent.focus(window) })
    expect(screen.getByText('Lessons are paused')).toBeVisible()
    vi.mocked(api.familyPauseActive).mockResolvedValue(false)
    fireEvent.focus(window)
    expect(await screen.findByLabelText('Your answer')).toHaveValue('9588')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/paused by a parent/i)
    expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({
      concept_id: 'arith.add.four_digit',
      draft: '9588',
    }))
  })
})

describe('BLIND-END-USER Finding 3: Parent pause vs outage on starting check', () => {
  it('shows calm parent pause notice instead of service unavailable, preserves 510000 draft and resumes after unpause', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_paused_1')
    localStorage.setItem('mathua_guest_token', 'guest_tok')
    localStorage.setItem(
      'mathua_family_placement:guest_paused_1',
      JSON.stringify({
        sid: 'diag_pause_1',
        step: '',
        at: Date.now(),
        lastStepIndex: 1,
        draft: {
          question: 'Round 512,340 to the nearest ten-thousand.',
          conceptId: 'arith.round.thousands',
          workId: 'w2',
          answer: '510000',
          stepIndex: 1,
        },
      }),
    )

    const pausedErr = Object.assign(new Error('Resume failed: 409: Lessons are paused. Your work is saved.'), {
      status: 409,
      code: 'FAMILY_PAUSED',
      pausedUntil: '2026-12-30',
      serverMessage: 'Lessons are paused. Your work is saved.',
    })
    vi.mocked(api.resumeGoalDiagnostic)
      .mockRejectedValueOnce(pausedErr)
      .mockResolvedValueOnce({
        done: false,
        question: 'Round 512,340 to the nearest ten-thousand.',
        concept_id: 'arith.round.thousands',
        concept_name: 'Rounding thousands',
        grading_type: 'numeric',
        work_id: 'w2',
        progress: { answered: 1, estimated_total: 20, progress_pct: 5 },
      } as never)

    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))

    expect(await screen.findByRole('heading', { name: 'Lessons are paused' })).toBeVisible()
    expect(screen.getByRole('status')).toHaveTextContent(/paused by a parent until 2026-12-30/i)
    expect(screen.queryByText(/service is unavailable/i)).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' }).getAttribute('href')).toBe('/learn')
    expect(localStorage.getItem('mathua_family_placement:guest_paused_1')).toContain('510000')

    // Parent unpauses -> tapping Resume restores exact question and 510000 draft.
    fireEvent.click(screen.getByRole('button', { name: 'Resume' }))
    expect(await screen.findByText(/Round 512,340/)).toBeVisible()
    expect(screen.getByLabelText('Your answer')).toHaveValue('510000')
  })

  it('still reports service unavailable for genuine 503 outages', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_outage_1')
    localStorage.setItem('mathua_guest_token', 'guest_tok')
    localStorage.setItem('mathua_family_placement:guest_outage_1', JSON.stringify({ sid: 'diag_out_1', step: '' }))
    vi.mocked(api.resumeGoalDiagnostic).mockRejectedValueOnce(
      Object.assign(new Error('503'), { status: 503 }),
    )

    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/service is unavailable/i)
  })

  it('clears pausedByParent state when switching to an unpaused learner profile in another tab', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_paused_A')
    localStorage.setItem('mathua_guest_token', 'guest_tok_A')
    localStorage.setItem(
      'mathua_family_placement:guest_paused_A',
      JSON.stringify({ sid: 'diag_A', step: '', at: Date.now() }),
    )
    vi.mocked(api.resumeGoalDiagnostic).mockRejectedValueOnce(
      Object.assign(new Error('409'), { status: 409, code: 'FAMILY_PAUSED', serverMessage: 'Lessons are paused. Your work is saved.' }),
    )

    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))
    expect(await screen.findByRole('heading', { name: 'Lessons are paused' })).toBeVisible()

    // Parent restores unpaused Learner B in another tab -> syncProfile must clear pausedByParent and show Begin.
    act(() => {
      localStorage.setItem('mathua_guest_id', 'guest_unpaused_B')
      localStorage.setItem('mathua_guest_token', 'guest_tok_B')
      window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_guest_id', newValue: 'guest_unpaused_B' }))
    })
    expect(await screen.findByRole('button', { name: 'Begin' })).toBeVisible()
    expect(screen.queryByRole('heading', { name: 'Lessons are paused' })).toBeNull()
  })
})

describe('BLIND-END-USER Findings 4, 5 & parent relock: Profile distinction, count sync and storage scoping', () => {
  it('distinguishes identical Guest rows with stable profile_code, syncs counts when report reopens and ignores learner draft storage events', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.login).mockResolvedValue({ token: 'parent_tok' } as never)
    const initialLearners = {
      learners: [
        {
          student_id: 'guest_one',
          profile_code: 'A1B2',
          name: 'Guest',
          attempts: 3,
          recent_topic: 'Adding multi-digit numbers',
          has_progress: true,
          has_pending: false,
          last_active: '2026-12-25T12:00:00Z',
        },
        {
          student_id: 'guest_two',
          profile_code: '9F04',
          name: 'Guest',
          attempts: 3,
          recent_topic: 'Subtracting across zeros',
          has_progress: true,
          has_pending: false,
          last_active: '2026-12-25T12:00:00Z',
        },
      ],
    }
    const updatedLearners = {
      learners: [
        { ...initialLearners.learners[1], attempts: 4 },
        initialLearners.learners[0],
      ],
    }
    vi.mocked(auth.authedFetch)
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json(initialLearners))
      .mockResolvedValueOnce(Response.json({ dimensions: [] }))
      .mockResolvedValueOnce(Response.json(updatedLearners))

    render(<ParentPage />)
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'parent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'secret' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))

    const picker = await screen.findByTestId('family-learner-picker')
    expect(picker).toHaveTextContent('Guest · Profile A1B2')
    expect(picker).toHaveTextContent('Guest · Profile 9F04')
    expect(screen.getByTestId('family-selected-profile')).toHaveTextContent('Guest · Profile A1B2')
    expect(screen.getByTestId('family-restore-banner')).toHaveTextContent('Guest · Profile A1B2 (3 saved answers)')

    // Learner draft writes in another tab must NOT relock the parent view.
    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_family_placement:guest_one', newValue: '{}' }))
    })
    expect(screen.getByTestId('family-learner-picker')).toBeVisible()

    // Select Profile 9F04 and open its report -> triggers fresh /api/admin/family/learners sync (4 saved answers).
    const viewButtons = within(picker).getAllByRole('button', { name: 'View report' })
    fireEvent.click(viewButtons[0])
    expect(screen.getByTestId('family-selected-profile')).toHaveTextContent('Guest · Profile 9F04')
    fireEvent.click(screen.getByRole('button', { name: 'Open learning report' }))

    await waitFor(() => {
      expect(screen.getByTestId('family-selected-profile')).toHaveTextContent('Guest · Profile 9F04 · 4 saved answers')
      expect(screen.getByTestId('family-restore-banner')).toHaveTextContent('Guest · Profile 9F04 (4 saved answers)')
    })

    // Auth/guest identity storage change STILL locks the parent view immediately.
    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_guest_id', newValue: 'guest_other' }))
    })
    expect(await screen.findByLabelText('Password')).toBeVisible()
  })
})

describe('First edit after leaving another control', () => {
  it.each(['1', '0'])('moves the caret immediately on a mouse press or keyboard shortcut for family editors only (flag %s)', flag => {
    vi.stubEnv('MATHUA_GRADE4', flag)
    const onChange = vi.fn()
    const onSubmit = vi.fn()
    const handleRef = { current: null as MathLiveFieldHandle | null }
    const { container, rerender } = render(
      <MathLiveField handleRef={handleRef} value="" mode="arithmetic" disabled={false} ariaLabel="Your answer" onChange={onChange} onSubmit={onSubmit} />,
    )
    const field = container.querySelector('math-field')!
    const shadow = field.attachShadow({ mode: 'open' })
    const sink = document.createElement('input')
    sink.setAttribute('part', 'keyboard-sink')
    const menu = document.createElement('button')
    menu.setAttribute('part', 'menu-toggle')
    shadow.append(sink, menu)
    const press = (target: Element, pointerType = 'mouse', button = 0) =>
      fireEvent.pointerDown(target, { bubbles: true, composed: true, pointerType, button, isPrimary: true })
    press(menu)
    press(field, 'touch')
    press(field, 'mouse', 2)
    expect(shadow.activeElement).toBeNull()
    press(field)
    expect(shadow.activeElement).toBe(flag === '1' ? sink : null)
    sink.blur()
    handleRef.current?.focus({ immediate: true })
    expect(shadow.activeElement).toBe(flag === '1' ? sink : null)
    sink.blur()
    rerender(<MathLiveField handleRef={handleRef} value="" mode="arithmetic" disabled ariaLabel="Your answer" onChange={onChange} onSubmit={onSubmit} />)
    press(field)
    handleRef.current?.focus({ immediate: true })
    expect(shadow.activeElement).toBeNull()
    expect(onChange).not.toHaveBeenCalled()
    expect(onSubmit).not.toHaveBeenCalled()
  })
})

describe('BLIND-ROUND-2 B2-04, B2-05, B2-01, B2-02 & B2-03 regressions', () => {
  it('B2-04: rapid EquivalentStripPractice keyboard increments stay stable and freeze the exact submitted fraction through grading and feedback', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Equivalent fractions', worked_example: 'Multiply numerator and denominator by the same number.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Write an equivalent fraction for $\\frac{3}{5}$ with denominator 15.', answer: '9/15', grading_type: 'numeric' },
        { question: 'Write an equivalent fraction for $\\frac{4}{5}$ with denominator 20.', answer: '16/20', grading_type: 'numeric' },
      ],
    } as never)

    let resolveSubmit!: (val: api.StudyAnswerRes) => void
    vi.mocked(api.submitStudyAnswer).mockImplementationOnce(
      () => new Promise<api.StudyAnswerRes>(resolve => { resolveSubmit = resolve }),
    )

    render(<LearnStepper conceptId="frac.basics.equivalent" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const strip = await screen.findByTestId('fraction-equivalent-strip')
    const denSlider = within(strip).getByLabelText(/Equal parts \(denominator\)/i)
    const numSlider = within(strip).getByLabelText(/Shaded parts \(numerator\)/i)

    // Set denominator to 15, then rapidly step numerator 1 -> 9 (reproducing 3/5 to fifteenths).
    fireEvent.change(denSlider, { target: { value: '15' } })
    for (let k = 1; k <= 9; k += 1) {
      fireEvent.change(numSlider, { target: { value: String(k) } })
    }
    expect(within(strip).getByText('Your strip: 9/15')).toBeVisible()

    // Click Check; attempt to mutate the slider while submit is in flight -> must remain frozen at 9/15.
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    fireEvent.change(numSlider, { target: { value: '8' } })

    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(api.submitStudyAnswer).toHaveBeenCalledWith(
      'frac.basics.equivalent',
      '9/15',
      expect.any(Number),
      'Write an equivalent fraction for $\\frac{3}{5}$ with denominator 15.',
    )

    await act(async () => {
      resolveSubmit({
        correct: true,
        feedback: 'Correct!',
        explanation: '3 × 3 = 9 and 5 × 3 = 15, so 3/5 = 9/15.',
        expected_answer: '9/15',
        xp: 0,
      })
    })
    expect(await screen.findByText(/You answered “9\/15”/)).toBeVisible()
    expect(within(strip).getByText('Your strip: 9/15')).toBeVisible()
  })

  it('B2-05: practice-only MASTERED resumes unfinished Section 4 without claiming already learned, while independent_mastered=true shows already learned', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [
        { ordinal: 1, label: 'Sec 1', worked_example: 'Ex 1' },
        { ordinal: 2, label: 'Sec 2', worked_example: 'Ex 2' },
        { ordinal: 3, label: 'Sec 3', worked_example: 'Ex 3' },
        { ordinal: 4, label: 'Sec 4', worked_example: 'Ex 4' },
      ],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValueOnce({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      state: 'mastered',
      independent_mastered: false,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    vi.mocked(api.getLessonState).mockResolvedValueOnce({
      authoritative: true,
      clientSeq: 5,
      state: {
        concept_id: 'arith.add.four_digit',
        kp_index: 3,
        consecutive: 0,
        answered: 9,
        correct: 7,
        client_seq: 5,
        pending_question: { question: 'What is 245,680 + 138,475? (enter a number)' },
      },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'What is 245,680 + 138,475? (enter a number)', answer: '384155', grading_type: 'numeric' }],
    } as never)

    const { unmount } = render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByText('Section 4 of 4')).toBeVisible()
    expect(screen.getByText(/245,680 \+ 138,475/)).toBeVisible()
    expect(screen.queryByText(/already learned this/i)).toBeNull()
    unmount()

    // Positive control: true independent mastery shows "You've already learned this."
    vi.mocked(api.getLessonReadiness).mockResolvedValueOnce({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      state: 'mastered',
      independent_mastered: true,
      weak: [],
      missing: [],
      prerequisites: [],
    })
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByText(/already learned this/i)).toBeVisible()
  })

  it('keeps unfinished remainders ungraded on the starting check and allows R', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.stubEnv('NEXT_PUBLIC_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_remainder')
    localStorage.setItem('mathua_guest_token', 'guest_tok')
    const item = {
      session_id: 'remainder',
      done: false,
      concept_id: 'arith.div.long',
      concept_name: 'Long division',
      question: 'Divide 4,518 by 7. Write the quotient and remainder using the letter R.',
      grading_type: 'numeric',
      answer_hint: 'Enter one whole number.',
      answer_input_mode: 'numeric',
      work_id: 'w1',
      progress: { answered: 0, estimated_total: 8, progress_pct: 0 },
    }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(item as never)
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
      ...item, work_id: 'w2', correct: true, feedback: 'Correct!',
    } as never)
    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Begin' }))
    const field = await screen.findByLabelText('Your answer')
    expect(field).toHaveAttribute('inputmode', 'text')
    for (const draft of ['645 R', '644 r', 'R 3']) {
      typeAnswer(field, draft)
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      expect(await screen.findByRole('status')).toHaveTextContent('Finish both parts.')
      expect(api.submitGoalAnswer).not.toHaveBeenCalled()
    }
    typeAnswer(field, '645 R 3')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1))
  })

  it('B2-01: Starting check Next preserves whole-number answer_hint, rejects 450/2 neutrally and scores 225 once', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_b201')
    localStorage.setItem('mathua_guest_token', 'guest_tok')
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'diag_b201',
      done: false,
      concept_id: 'arith.add.double',
      concept_name: 'Two-digit addition',
      question: 'What is 14 + 15?',
      grading_type: 'numeric',
      answer_hint: 'Enter one whole number.',
      answer_input_mode: 'numeric',
      work_id: 'w1',
      progress: { answered: 0, estimated_total: 8, progress_pct: 0 },
    } as never)
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({
        done: false,
        correct: true,
        feedback: 'Correct!',
        concept_id: 'arith.mult.double',
        concept_name: 'Two-digit multiplication',
        question: 'What is 25 × 9?',
        grading_type: 'numeric',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric',
        work_id: 'w2',
        progress: { answered: 1, estimated_total: 8, progress_pct: 12 },
      } as never)
      .mockResolvedValueOnce({
        done: false,
        correct: true,
        feedback: 'Correct!',
        concept_id: 'frac.ops.compare',
        concept_name: 'Comparing fractions',
        question: 'Compare 3/4 and 2/3 using <, = or >.',
        grading_type: 'comparison',
        answer_hint: 'Answer <, > or =',
        answer_input_mode: 'text',
        work_id: 'w3',
        progress: { answered: 2, estimated_total: 8, progress_pct: 25 },
      } as never)

    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Begin' }))
    typeAnswer(await screen.findByLabelText('Your answer'), '29')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))

    expect(await screen.findByText('What is 25 × 9?')).toBeVisible()
    expect(screen.getByText('Enter one whole number.')).toBeVisible()
    expect(screen.queryByText(/fraction or mixed number/i)).toBeNull()

    const field = screen.getByLabelText('Your answer')
    typeAnswer(field, '450/2')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('status')).toHaveTextContent(/one whole number, not a fraction/i)
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)

    typeAnswer(field, '225')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(api.submitGoalAnswer).toHaveBeenCalledTimes(2))
  })

  it('B2-02: NightSkyMap reveals an inline keyboard-reachable Open link right beside the selected star', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({
      lit_stars: 0,
      golden_stars: 0,
      charted_stars: 1,
      total_stars: 2,
      observatory: { stage: 0, label: 'Start' },
      constellations: [
        { id: 'c1', name: 'The Prism', strand: 'Fractions', completed: false, golden_completed: false, core_lit: 0, core_total: 2 },
      ],
      stars: [
        { concept_id: 'frac.basics.equivalent', constellation_id: 'c1', title: 'Equivalent fractions', strand: 'Fractions', tier: 'charted', is_core: true, unlocked: true },
        { concept_id: 'frac.ops.compare', constellation_id: 'c1', title: 'Comparing fractions', strand: 'Fractions', tier: 'unlit', is_core: true, unlocked: true },
      ],
      achievements: [],
    } as never)

    render(<NightSkyMap />)
    const cmpBtn = await screen.findByRole('button', { name: 'Comparing fractions' })
    fireEvent.click(cmpBtn)
    const inlineLink = screen.getByTestId('sky-open-frac.ops.compare')
    expect(inlineLink).toHaveAttribute('href', '/learn?concept=frac.ops.compare')
    expect(inlineLink).toHaveTextContent('Open Comparing fractions →')
    const progress = screen.getByRole('link', { name: 'See progress for Comparing fractions' })
    expect(progress.parentElement).toBe(cmpBtn.parentElement)
    expect(progress).toHaveAttribute('href', '/sky?concept=frac.ops.compare#sky-progress')
    expect(screen.getByTestId('star-detail-card')).toHaveAttribute('id', 'sky-progress')
    // Top detail card retains its single unique "Visit this lesson" link.
    expect(screen.getByRole('link', { name: 'Visit this lesson' })).toHaveAttribute('href', '/learn?concept=frac.ops.compare')
  })

  it('keeps the chosen Sky topic fresh across a background finish, deep link and older responses', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const stars: api.Grade4SkyStar[] = ['A', 'B'].map(title => ({
      concept_id: 'topic' + title, constellation_id: 'c1', title, strand: 'Fractions', tier: 'charted',
      is_core: title === 'A', unlocked: true, lesson_saved: true,
    }))
    const snapshot: api.Grade4SkyResponse = {
      lit_stars: 0, golden_stars: 0, charted_stars: 2, total_stars: 2, stars, achievements: [],
      observatory: { lit_lanterns: 0, telescope_gleam: false, lighthouse: false, fireflies: false, aurora: false },
      constellations: [{
        id: 'c1', name: 'Sky', strand: 'Fractions', completed: false, golden_completed: false,
        core_lit: 0, core_total: 1, core_golden: 0, total_stars: 2, lit_stars: 0, golden_stars: 0,
      }],
    }
    const old = location.href
    const sky = vi.mocked(api.getGrade4Sky)
    let late!: (value: api.Grade4SkyResponse) => void
    const earlier = new Promise<api.Grade4SkyResponse>(resolve => { late = resolve })
    sky.mockResolvedValueOnce(snapshot).mockReturnValueOnce(earlier)
      .mockResolvedValue({ ...snapshot, stars: snapshot.stars.map(star => ({ ...star, lesson_saved: false })) })
    try {
      history.replaceState(null, '', '/sky?concept=topicB#sky-progress')
      render(<NightSkyMap />)
      expect(await screen.findByTestId('sky-open-topicB')).toHaveTextContent('Resume B')
      const core = screen.getByRole('button', { name: 'A' })
      expect(within(core).getByText('Core')).toBeVisible()
      expect(core).toHaveAccessibleDescription('Core')
      expect(screen.getByRole('button', { name: 'B' })).not.toHaveTextContent('Core')
      expect(screen.getByText('0 of 1 core lit')).toBeVisible()
      fireEvent(window, new Event('focus'))
      await waitFor(() => expect(sky).toHaveBeenCalledTimes(2))
      fireEvent(window, new StorageEvent('storage', { key: 'mathua_nightfall_last_done:stu-1' }))
      await waitFor(() => expect(screen.getByTestId('sky-open-topicB')).toHaveTextContent('Open B'))
      await act(async () => { late(snapshot) })
      expect(screen.getByTestId('sky-open-topicB')).toHaveTextContent('Open B')
      expect(screen.queryByText('Lesson started')).toBeNull()
    } finally {
      history.replaceState(null, '', old)
    }
  })

  it('B2-03: Comparing fractions bar image label updates across blank, shaded, restored and reset states without leaking the comparison', () => {
    const onVisualDraftChange = vi.fn()
    const { unmount } = render(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question="Compare $\\frac{3}{8}$ and $\\frac{1}{6}$."
        value=""
        onChange={vi.fn()}
        locked={false}
        onVisualDraftChange={onVisualDraftChange}
      />,
    )
    const img = screen.getByRole('img')
    expect(img.getAttribute('aria-label')).toBe('Equal-whole bars cut into 8 and 6 equal parts, 0 shaded on both bars')
    expect(img.getAttribute('aria-label')).not.toMatch(/blank/i)

    fireEvent.click(screen.getByTestId('cmp-bar-a-seg-3'))
    fireEvent.click(screen.getByTestId('cmp-bar-b-seg-1'))
    expect(img.getAttribute('aria-label')).toBe(
      'Equal-whole bars: first bar 3 of 8 parts shaded, second bar 1 of 6 parts shaded',
    )
    expect(img.getAttribute('aria-label')).not.toMatch(/blank|greater|less|equal to/i)
    unmount()

    // Restored draft shows exact shaded counts immediately (unmount/remount mirrors real reload).
    const restored = render(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question="Compare $\\frac{3}{8}$ and $\\frac{1}{6}$."
        value=""
        onChange={vi.fn()}
        locked={false}
        visualDraft={{ compare_left: 3, compare_right: 1 }}
      />,
    )
    expect(restored.getByRole('img').getAttribute('aria-label')).toBe(
      'Equal-whole bars: first bar 3 of 8 parts shaded, second bar 1 of 6 parts shaded',
    )

    fireEvent.click(restored.getByRole('button', { name: 'Reset' }))
    expect(restored.getByRole('img').getAttribute('aria-label')).toBe(
      'Equal-whole bars cut into 8 and 6 equal parts, 0 shaded on both bars',
    )
  })

  it('B2-04 MathLiveField: external plain fraction updates (8/15 -> 9/15) never echo stale onChange back when math-field stores LaTeX', () => {
    const onChange = vi.fn()
    const onSubmit = vi.fn()
    const { container, rerender } = render(
      <MathLiveField value="" mode="arithmetic" disabled={false} status="default" ariaLabel="Your answer" onChange={onChange} onSubmit={onSubmit} />,
    )
    const mf = container.querySelector('math-field') as HTMLElement & {
      value: string
      getValue: (fmt?: string) => string
      setValue?: (v: string, opts?: { silenceNotifications?: boolean }) => void
    }
    expect(mf).toBeTruthy()
    // Simulate real MathLive converting plain "n/d" into LaTeX "\frac{n}{d}"
    // while reporting plain-text "n/d" from getValue('plain-text').
    let storedPlain = ''
    let storedLatex = ''
    mf.setValue = (v: string) => {
      storedPlain = v
      const m = v.match(/^(\d+)\/(\d+)$/)
      storedLatex = m ? `\\frac{${m[1]}}{${m[2]}}` : v
      mf.value = storedLatex
    }
    mf.getValue = (fmt?: string) => (fmt === 'plain-text' ? storedPlain : storedLatex)

    for (let k = 1; k <= 9; k += 1) {
      rerender(
        <MathLiveField value={`${k}/15`} mode="arithmetic" disabled={false} status="default" ariaLabel="Your answer" onChange={onChange} onSubmit={onSubmit} />,
      )
    }
    expect(storedLatex).toBe('\\frac{9}{15}')
    expect(onChange).not.toHaveBeenCalled()

    // Re-rendering with the same plain value "9/15" must remain a no-op with zero echoes.
    rerender(
      <MathLiveField value="9/15" mode="arithmetic" disabled={false} status="default" ariaLabel="Your answer" onChange={onChange} onSubmit={onSubmit} />,
    )
    expect(onChange).not.toHaveBeenCalled()
  })
})

describe('Recovery HOLD regressions: reload support, protective cooldown and regrouping check', () => {
  beforeEach(() => {
    vi.mocked(api.getLessonPractice).mockReset()
    vi.mocked(api.submitStudyAnswer).mockReset()
  })

  it('restores validated per-section recovery support after 2 misses across reload, persists on miss 3 with 1 new attempt and resets on correct', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_steps')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [
        { ordinal: 1, label: 'Add with carrying', worked_example: 'Add ones first.', subgoals: ['Add the ones column first'] },
        { ordinal: 2, label: 'Next section', worked_example: 'Keep going.' },
      ],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.carry',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({
        questions: [
          { question: '\\(67 + 18 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          { question: '\\(51 + 29 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          { question: '\\(47 + 35 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
      .mockResolvedValueOnce({
        questions: [
          { question: '\\(58 + 27 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
      .mockResolvedValueOnce({
        questions: [
          { question: '\\(49 + 36 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
      .mockResolvedValue({
        questions: [
          { question: '\\(38 + 25 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, explanation: 'Trade 10 ones for 1 ten.', expected_answer: '85', diagnosis: 'Check the ones column.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: false, explanation: 'Trade 10 ones for 1 ten.', expected_answer: '85', diagnosis: 'Check the ones column.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: false, explanation: 'Trade 10 ones for 1 ten.', expected_answer: '85', diagnosis: 'Check the ones column.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: 'Great carrying.', expected_answer: '63', xp: 1, streak: 1 } as never)

    let serverBookmark: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: serverBookmark,
      clientSeq: serverBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      serverBookmark = st
      return true
    })

    const firstMount = render(<LearnStepper conceptId="arith.add.carry" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))

    // Miss 1: no second-miss scaffold yet.
    const input1 = await screen.findByLabelText('Your answer')
    expect(screen.queryByText('Steps (1)')).toBeNull()
    fireEvent.change(input1, { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/Check the ones column/i)
    expect(screen.queryByTestId('second-miss-scaffold')).toBeNull()
    // Native toggle is queued. An immediate reload must already have the
    // learner's choice, even when the browser has never dispatched toggle.
    const guide = screen.getByText('Steps (1)')
    const stepsKey = 'mathua_g4_lesson_state:guest_steps:arith.add.carry:steps'
    for (const open of [true, false, true]) {
      fireEvent.click(guide)
      expect(guide.closest('details')?.open).toBe(open)
      expect(sessionStorage.getItem(stepsKey)).toBe(open ? '0' : null)
    }

    // Miss 2: second-miss scaffold appears and section_misses=2 persists to server bookmark.
    const input2 = await screen.findByLabelText('Your answer')
    fireEvent.change(input2, { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByTestId('second-miss-scaffold')).toHaveTextContent(/Step-by-step check/i)
    await waitFor(() => {
      expect(serverBookmark?.section_misses).toBe(2)
      expect(serverBookmark?.pending_question?.question).toBe('\\(49 + 36 = ?\\)')
    })
    firstMount.unmount()

    // Reload with localStorage intact: single second-miss scaffold rendered without duplication.
    const localReloadMount = render(<LearnStepper conceptId="arith.add.carry" />)
    await screen.findByLabelText('Your answer')
    expect(screen.getByText('Steps (1)').closest('details')).toHaveAttribute('open')
    expect(screen.getAllByTestId('second-miss-scaffold')).toHaveLength(1)
    expect(screen.getByTestId('second-miss-scaffold')).toHaveTextContent(/Add the ones column first\. Use Scratch work/i)
    localReloadMount.unmount()

    // Reload with localStorage cleared (server-only resume): recovery support MUST still appear.
    localStorage.clear()
    sessionStorage.clear()
    // Re-authenticate the same learner, without restoring either local draft.
    localStorage.setItem('mathua_guest_id', 'guest_steps')
    const secondMount = render(<LearnStepper conceptId="arith.add.carry" />)
    expect((await screen.findByText('Steps (1)')).closest('details')).not.toHaveAttribute('open')
    expect(await screen.findByTestId('second-miss-scaffold')).toHaveTextContent(/Add the ones column first\. Use Scratch work/i)
    expect(screen.getAllByTestId('second-miss-scaffold')).toHaveLength(1)
    const submitsBeforeMiss3 = vi.mocked(api.submitStudyAnswer).mock.calls.length

    // Miss 3 after reload: exactly one new submit, recovery support persists with section_misses=3.
    const input3 = await screen.findByLabelText('Your answer')
    fireEvent.change(input3, { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(submitsBeforeMiss3 + 1)
      expect(serverBookmark?.section_misses).toBe(3)
    })
    expect(screen.getAllByTestId('second-miss-scaffold').length).toBeGreaterThanOrEqual(1)

    await screen.findByLabelText('Your answer')
    const pause = /Let’s pause\./
    expect(screen.getAllByText(pause)).toHaveLength(1)
    fireEvent.click(screen.getByRole('button', { name: 'Review the steps' }))
    const steps = screen.getByText('Steps (1)')
    expect(steps).toHaveFocus()
    expect(steps.closest('details')).toHaveAttribute('open')
    expect(sessionStorage.getItem(stepsKey)).toBe('0')
    expect(steps.closest('details')).toHaveTextContent('Add the ones column first')
    secondMount.unmount()
    localStorage.clear()
    const thirdMount = render(<LearnStepper conceptId="arith.add.carry" />)
    await screen.findByLabelText('Your answer')
    expect(screen.getAllByText(pause)).toHaveLength(1)
    expect(screen.getByRole('button', { name: 'Review the steps' })).toBeVisible()
    expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(submitsBeforeMiss3 + 1)

    // Correct answer resets section_misses to 0; reload afterward shows no second-miss scaffold.
    const input4 = await screen.findByLabelText('Your answer')
    fireEvent.change(input4, { target: { value: '63' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText('✓ Correct')
    await waitFor(() => {
      expect(serverBookmark?.section_misses ?? 0).toBe(0)
    })
    thirdMount.unmount()

    localStorage.clear()
    render(<LearnStepper conceptId="arith.add.carry" />)
    await screen.findByLabelText('Your answer')
    expect(screen.queryByText(pause)).toBeNull()
    expect(screen.queryByTestId('second-miss-scaffold')).toBeNull()
  })

  it('enforces protective cooldown across Night Sky, direct /learn reopen and stale-tab submit while preserving drafts', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')

    // 1. Night Sky hides open/resume link and uses timing-neutral break wording across both Sky states.
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({
      total_stars: 1,
      lit_stars: 0,
      golden_stars: 0,
      charted_stars: 1,
      constellations: [{ id: 'bridge', name: 'The Bridge', strand: 'Addition and subtraction', core_total: 1, core_lit: 0, core_golden: 0, total_stars: 1, lit_stars: 0, golden_stars: 0, completed: false, golden_completed: false }],
      stars: [
        { concept_id: 'arith.add.carry', constellation_id: 'bridge', title: 'Adding with carrying', strand: 'Addition and subtraction', tier: 'charted', charted_reason: 'practiced', is_core: true, unlocked: true, lesson_saved: true, cooldown_active: true },
      ],
      achievements: [],
      observatory: { lit_lanterns: 0, telescope_gleam: false, lighthouse: false, fireflies: false, aurora: false },
    })
    const skyView = render(<NightSkyMap />)
    fireEvent.click(await screen.findByRole('button', { name: /Adding with carrying/i }))
    const inlineBadge = screen.getByText(/Taking a short break\. Come back fresh later\./i)
    expect(inlineBadge).toBeVisible()
    const detailCard = screen.getByTestId('star-detail-card')
    expect(detailCard).toHaveTextContent(/Taking a short break/i)
    expect(detailCard).toHaveTextContent(/Your place is saved\. Take a break on this topic for now and come back fresh later\./i)
    expect(inlineBadge.textContent).not.toMatch(/tomorrow|today/i)
    expect(detailCard.textContent).not.toMatch(/tomorrow|today/i)
    expect(screen.queryByTestId('sky-open-arith.add.carry')).toBeNull()
    expect(screen.queryByRole('link', { name: /Visit this lesson/i })).toBeNull()
    skyView.unmount()

    // 2. Direct /learn reopen on a cooled-down topic shows calm break card without fetching practice or clearing bookmark.
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add with carrying', worked_example: 'Add ones first.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.carry',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: true,
    })
    vi.mocked(api.getNext).mockResolvedValue({
      primary: {
        id: 'geo.quad.perimeter',
        conceptId: 'geo.quad.perimeter',
        conceptTitle: 'Perimeter of rectangles and squares',
        kind: 'learn',
        reason: 'new',
        priority: 100,
        action: { type: 'learn', href: '/learn?concept=geo.quad.perimeter' },
        badge: 'New',
        detail: 'Next topic',
        cta: 'Start',
      },
      family: { resume: '', href: '' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    const directLearn = render(<LearnStepper conceptId="arith.add.carry" />)
    expect(await screen.findByText('Good place to take a short break')).toBeVisible()
    expect(screen.getByRole('heading', { name: 'Addition with carrying' })).toBeVisible()
    // Reopening a paused lesson returns before the saved section has been loaded.
    expect(screen.queryByText(/^Section \d+ of \d+$/)).toBeNull()
    expect(await screen.findByRole('link', { name: 'Continue with Perimeter of rectangles and squares' })).toHaveAttribute('href', '/learn?concept=geo.quad.perimeter')
    expect(api.getLessonPractice).not.toHaveBeenCalled()
    expect(api.clearLessonState).not.toHaveBeenCalled()
    expect(screen.queryByLabelText('Your answer')).toBeNull()
    directLearn.unmount()

    // 3. Stale tab receiving 409 FAMILY_COOLDOWN on submit preserves the typed draft and shows the break card.
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.carry',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: '\\(67 + 18 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockRejectedValueOnce(
      Object.assign(new Error('Cooldown active'), { status: 409, code: 'FAMILY_COOLDOWN' }),
    )
    render(<LearnStepper conceptId="arith.add.carry" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const staleInput = await screen.findByLabelText('Your answer')
    fireEvent.change(staleInput, { target: { value: '85' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('Good place to take a short break')).toBeVisible()
    expect(screen.getByRole('heading', { name: 'Addition with carrying' })).toBeVisible()
    expect(api.saveLessonState).toHaveBeenCalledWith(
      expect.objectContaining({
        concept_id: 'arith.add.carry',
        draft: '85',
      }),
    )
  })

  it('requires a fresh regrouping check after a regrouping miss instead of finishing on two no-trade items', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add with carrying', worked_example: 'Trade 10 ones for 1 ten.' }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.carry',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({
        questions: [
          { question: '\\(67 + 18 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          { question: '\\(21 + 14 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          { question: '\\(32 + 15 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
      .mockResolvedValueOnce({
        // Even if a no-trade prompt somehow arrives, the regrouping guard holds completion until a real trade item passes.
        questions: [{ question: '\\(21 + 14 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never)
      .mockResolvedValueOnce({
        // Reload prefetch while saved pending_question (21 + 14) is resumed.
        questions: [
          { question: '\\(22 + 11 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          { question: '\\(33 + 12 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never)
      .mockResolvedValueOnce({
        questions: [{ question: '\\(32 + 15 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never)
      .mockResolvedValueOnce({
        questions: [{ question: '\\(58 + 27 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never)

    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, explanation: 'Trade 10 ones.', expected_answer: '85', diagnosis: 'Check ones.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '35.', expected_answer: '35', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '47.', expected_answer: '47', xp: 1, streak: 2 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '85.', expected_answer: '85', xp: 1, streak: 3 } as never)

    let regroupBookmark: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: regroupBookmark,
      clientSeq: regroupBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      regroupBookmark = st
      return true
    })

    const initialMount = render(<LearnStepper conceptId="arith.add.carry" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))

    // Miss regrouping prompt 67 + 18: requests focus='regroup' and persists retry_focus across reload.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '75' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.add.carry',
        1,
        expect.objectContaining({ focus: 'regroup' }),
      )
      expect(regroupBookmark?.retry_focus).toBe('regroup')
      expect(regroupBookmark?.pending_question?.question).toBe('\\(21 + 14 = ?\\)')
    })
    initialMount.unmount()

    // Reload after the regrouping miss: retry_focus='regroup' stays active across reload.
    localStorage.clear()
    render(<LearnStepper conceptId="arith.add.carry" />)
    await screen.findByLabelText('Your answer')

    // Answer two no-trade items correctly: lesson MUST NOT finish yet.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '35' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText('✓ Correct')

    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '47' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(screen.getAllByText('✓ Correct')).toHaveLength(2)
    })
    expect(api.clearLessonState).not.toHaveBeenCalled()

    // Now solve the fresh regrouping check 58 + 27: lesson finishes cleanly.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '85' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.add.carry', expect.any(Number), 'finished')
    })
  })

  const decIntroKps = [
    { ordinal: 1, label: 'Write decimals and fractions', subgoals: ['Match tenths and hundredths.'], worked_example: '0.3 = 3/10.', assets: [] },
    { ordinal: 2, label: 'Decimals on a number line', subgoals: ['Count tenths and hundredths.'], worked_example: '0.65 sits 5 steps past 0.6.', assets: [] },
  ]

  async function runDecisionRecovery(sc: {
    cid: string
    gradedRole?: string
    missedAnswer?: string
    kps: { ordinal: number; label: string; subgoals: string[]; worked_example: string; assets: unknown[] }[]
    kpIndex: number
    kpOrdinal: number
    missedQ: string
    wrong: string
    wantFocus: string
    retryQ: string
    retryMatch?: RegExp
    retryAns: string
    variedQ: string
    variedMatch?: RegExp
    variedAns: string
    variedMode?: 'numeric' | 'text'
    finishesLesson: boolean
    answered?: number
    correct?: number
  }) {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: sc.cid,
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    let bookmark: api.Grade4LessonState | null = {
      concept_id: sc.cid,
      kp_index: sc.kpIndex,
      consecutive: 0,
      answered: sc.answered ?? 0,
      correct: sc.correct ?? 0,
      pending_question: { question: sc.missedQ, answer_hint: 'Enter your answer.', answer_input_mode: 'text' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({ concept_id: sc.cid, kps: sc.kps } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: bookmark,
      clientSeq: bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      bookmark = st
      return true
    })
    const variedItem = { question: sc.variedQ, answer_hint: 'Enter your answer.', answer_input_mode: sc.variedMode ?? 'text' }
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({ questions: [variedItem] } as never)
      .mockResolvedValueOnce({ questions: [{ question: sc.retryQ, answer_hint: 'Enter your answer.', answer_input_mode: 'text' }] } as never)
      .mockResolvedValue({ questions: [variedItem] } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, practice_focus: sc.gradedRole, explanation: 'Check direction.', expected_answer: sc.missedAnswer ?? sc.retryAns, diagnosis: 'Check the operation.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: sc.gradedRole, explanation: 'Correct.', expected_answer: sc.retryAns, xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: 'Correct.', expected_answer: sc.variedAns, xp: 1, streak: 2 } as never)

    const firstMount = render(<LearnStepper conceptId={sc.cid} />)
    typeAnswer(await findAnswerField(), sc.wrong)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        sc.cid,
        1,
        expect.objectContaining({ kp_ordinal: sc.kpOrdinal, focus: sc.wantFocus }),
      )
      // Prefetch may add another problem after the one the child just
      // missed. The last exclusion determines the fallback on a small bank.
      const retry = vi.mocked(api.getLessonPractice).mock.calls.find(([, count, opts]) => count === 1 && opts?.focus === sc.wantFocus)
      expect(retry?.[2]?.exclude?.at(-1)).toBe(sc.missedQ)
      expect(bookmark?.retry_focus).toBe(sc.wantFocus)
    })
    firstMount.unmount()

    // Reload resumes focused retry, clears focus on success, then advances after one varied success.
    localStorage.clear()
    const secondMount = render(<LearnStepper conceptId={sc.cid} />)
    if (sc.retryMatch) {
      expect(await screen.findByText(sc.retryMatch)).toBeVisible()
    }
    typeAnswer(await findAnswerField(), sc.retryAns)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    if (sc.variedMatch) {
      await screen.findByText(sc.variedMatch)
      expect(bookmark?.retry_focus).toBeUndefined()
    } else {
      await waitFor(() => {
        expect(bookmark?.retry_focus).toBeUndefined()
        expect(bookmark?.pending_question?.question).toBe(sc.variedQ)
      })
    }
    typeAnswer(await findAnswerField(), sc.variedAns)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    if (sc.finishesLesson) {
      await waitFor(() => {
        expect(api.clearLessonState).toHaveBeenCalledWith(sc.cid, expect.any(Number), 'finished')
      })
    } else {
      await waitFor(() => {
        expect(bookmark?.kp_index).toBe(sc.kpIndex + 1)
        expect(bookmark?.consecutive).toBe(0)
      })
    }
    secondMount.unmount()
  }

  const compareKps = ['Larger amount', 'Find the unknown', 'Compare and combine'].map((label, i) => ({
    ordinal: i + 1, label, subgoals: ['Draw one part.'], worked_example: 'Three groups of four make twelve.', assets: [],
  }))

  it('retries the fraction decision before a different comparison can finish', async () => {
    const first = 'On the same whole, which statement gives a valid reason comparing 3/6 and 6/12?\n\nA) 3/6 < 6/12 because the top doubled\n\nB) 3/6 = 6/12 because one twelfth is the same size as one sixth\n\nC) 3/6 = 6/12 because both numbers doubled\n\nD) 3/6 < 6/12 because 12 is larger'
    const second = 'On the same whole, which statement gives a valid reason comparing 2/3 and 4/6?\n\nA) 2/3 = 4/6 because both numbers doubled\n\nB) 2/3 < 4/6 because 2 is smaller\n\nC) 2/3 < 4/6 because 3 is smaller\n\nD) 2/3 = 4/6 because each third is a sixth'
    const story = 'Ana walks 1/2 of 8 miles. Ben walks 1/2 of 6 miles. Who walks farther?\n\nA) Ben\n\nB) Both walk the same distance\n\nC) Cannot tell\n\nD) Ana'
    await runDecisionRecovery({
      cid: 'frac.ops.compare', kpIndex: 1, kpOrdinal: 2, answered: 2, correct: 2,
      kps: ['Comparisons', 'Explain'].map((label, i) => ({
        ordinal: i + 1, label, subgoals: [], worked_example: 'Compare parts of the same whole.', assets: [],
      })),
      missedQ: first, wrong: 'B', missedAnswer: 'C', gradedRole: 'compare_reason', wantFocus: 'compare_reason',
      retryQ: second, retryAns: 'A', variedQ: story, variedAns: 'D', finishesLesson: true,
    })
  })

  it('retries two prices after reload before one price can finish the section', async () => {
    await runDecisionRecovery({
      cid: 'arith.money.change', kpIndex: 1, kpOrdinal: 2, answered: 2, correct: 2,
      kps: ['Count cents', 'Find change'].map((label, i) => ({
        ordinal: i + 1, label, subgoals: [], worked_example: 'Count up to the bill.', assets: [],
      })),
      missedQ: 'A rope costs \\$9.45 and a hook costs \\$4.75. Paid with a \\$20.00 bill, how much change should be returned?\n\nA) \\$4.70\n\nB) \\$4.80\n\nC) \\$5.70\n\nD) \\$5.80',
      wrong: 'C', missedAnswer: 'D', gradedRole: 'two_prices', wantFocus: 'two_prices',
      retryMatch: /A map costs .* and a pouch costs /,
      retryQ: 'A map costs \\$2.65 and a pouch costs \\$3.70. Paid with a \\$10.00 bill, how much change should be returned?\n\nA) \\$3.65\n\nB) \\$3.75\n\nC) \\$4.65\n\nD) \\$2.65',
      retryAns: 'A',
      variedQ: 'A brush costs \\$4.15. Paid with a \\$5.00 bill, how much change should be returned?\n\nA) \\$0.75\n\nB) \\$0.85\n\nC) \\$1.85\n\nD) \\$0.15',
      variedMatch: /A brush costs /,
      variedAns: 'B', finishesLesson: true,
    })
  })

  it('recovers a missing width before a direct perimeter can finish', async () => {
    await runDecisionRecovery({
      cid: 'geo.quad.perimeter', kpIndex: 0, kpOrdinal: 1,
      kps: [{ ordinal: 1, label: 'Perimeter', subgoals: ['Find the missing side.'], worked_example: 'Walk around the shape.', assets: [] }],
      missedQ: 'A rectangular room has a perimeter of 36 meters and a length of 11 meters. What is its width, in meters?',
      wrong: '25', missedAnswer: '7', wantFocus: 'perimeter_side', gradedRole: 'perimeter_side',
      retryQ: 'A rectangular room has a perimeter of 34 meters and a length of 12 meters. What is its width, in meters?',
      retryAns: '5',
      variedQ: 'A rectangular garden is 9 meters long and 5 meters wide. What is its perimeter, in meters?',
      variedAns: '28', finishesLesson: true,
    })
  })

  it('revisits a mixed-unit sum before a comparison can advance', async () => {
    await runDecisionRecovery({
      cid: 'prealg.measure.convert', kpIndex: 2, kpOrdinal: 3, answered: 4, correct: 4,
      kps: ['Metric', 'Time', 'Solve', 'Tables'].map((label, i) => ({
        ordinal: i + 1, label, subgoals: ['Compare or combine.'], worked_example: 'Use the same units.', assets: [],
      })),
      missedQ: 'The first bag weighs 50 oz and the second bag weighs 4 lb 9 oz. What is their combined total in ounces altogether? (enter a number)',
      wrong: '23', missedAnswer: '123', wantFocus: 'word_add', gradedRole: 'word_add',
      retryQ: 'The first ribbon measures 1 m 20 cm and the second ribbon measures 60 cm. What is their combined total in centimeters altogether? (enter a number)',
      retryAns: '180',
      variedQ: 'The first ribbon measures 1 m 20 cm and the second ribbon measures 80 cm. How many centimeters longer is the larger ribbon than the smaller one? (enter a number)',
      variedAns: '40', finishesLesson: false,
    })
  })
  it('recovers the smaller equal group after reload then accepts a different comparison', async () => {
    await runDecisionRecovery({
      cid: 'arith.word.comparison', kps: compareKps, kpIndex: 2, kpOrdinal: 3,
      answered: 4, correct: 4,
      missedQ: 'Shelf A holds 80 maps. That is 4 times as many maps as Shelf B holds. How many maps does Shelf B hold? (enter a number)',
      wrong: '320', missedAnswer: '20', wantFocus: 'large_div', gradedRole: 'large_div',
      retryQ: 'Shelf A holds 72 maps. That is 3 times as many maps as Shelf B holds. How many maps does Shelf B hold? (enter a number)',
      retryAns: '24',
      variedQ: 'Shelf A holds 40 maps. Shelf B holds 5 times as many maps as Shelf A. How many maps does Shelf B hold? (enter a number)',
      variedAns: '200', finishesLesson: true,
    })
  })

  it('keeps a three-number list intact from the editor through the worked answer', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'arith.compare.whole'
    const question = 'Order these numbers from least to greatest: 1,069; 972; 1,445. Enter them separated by commas (for example 985, 1024, 4280).'
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Compare' }, { ordinal: 2, label: 'Order' }],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: 1, consecutive: 0, answered: 2, correct: 2, client_seq: 1,
        pending_question: { question, answer_input_mode: 'text' },
      },
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: question.replace('972', '973') }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: true, feedback: 'Correct.', xp: 0, expected: '972,1069,1445', expected_answer: '972,1069,1445',
    } as never)
    render(<LearnStepper conceptId={cid} />)
    const field = await screen.findByRole('textbox', { name: 'Your answer' })
    expect(document.querySelector('math-field')).toBeNull()
    expect(field.tagName).toBe('INPUT')
    expect(field).toHaveAttribute('inputmode', 'text')
    const typed = '972, 1,069, 1,445'
    typeAnswer(field, typed)
    expect(field).toHaveValue(typed)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('972, 1069, 1445')).toBeVisible()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('excludes the saved angle sum when filling the next practice slots', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'geo.basic.angle_measure'
    const sum = (a: number, b: number) => ({
      question: `Two angles sit side by side without overlapping. One measures ${a} degrees and the other measures ${b} degrees. What is the measure of the combined angle, in degrees?`,
      answer_hint: 'Enter a whole number.', answer_input_mode: 'text',
    })
    const pending = sum(40, 120)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Measure' }, { ordinal: 2, label: 'Join angles' }],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: 1, consecutive: 0, answered: 0, correct: 0, client_seq: 1, pending_question: pending,
      },
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_, __, opts) => ({
      questions: opts?.exclude?.includes(pending.question) ? [sum(60, 100)] : [sum(120, 40)],
    }) as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({ correct: true, feedback: 'Correct.', xp: 0 })
    render(<LearnStepper conceptId={cid} />)
    typeAnswer(await findMathField(), '160')
    expect(screen.getByText(/One measures 40 degrees/)).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/One measures 60 degrees/)).toBeVisible()
    expect(screen.queryByText(/One measures 120 degrees/)).toBeNull()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('keeps a learner midpoint mark with the unfinished number without scoring it', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'arith.round.thousands'
    const question = 'Round 84,806 to the nearest 1,000.'
    const state = {
      concept_id: cid, kp_index: 0, consecutive: 0, answered: 0, correct: 0, client_seq: 2,
      pending_question: { question }, draft: '85',
    }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Round' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, clientSeq: 2, state })
    const first = render(<LearnStepper conceptId={cid} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Above 84,500' }))
    const saved = () => vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    await waitFor(() => expect(saved()).toMatchObject({ draft: '85', visual_draft: { round_region: 'above' } }))
    first.unmount()
    localStorage.removeItem('mathua_g4_lesson_state:guest_learner:' + cid)
    const server = { ...state, visual_draft: { round_region: 'above' as const } }
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: server, clientSeq: 2 })
    const resumed = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByTestId('round-region-above')).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByLabelText('Your answer')).toHaveValue('85')
    resumed.unmount()
    localStorage.setItem('mathua_g4_lesson_state:guest_learner:' + cid, JSON.stringify({
      ...server, local_dirty: true, client_seq: 3, visual_draft: { round_region: 'below' },
    }))
    render(<LearnStepper conceptId={cid} />)
    const below = await screen.findByTestId('round-region-below')
    expect(below).toHaveAttribute('aria-pressed', 'true')
    await waitFor(() => expect(saved()?.visual_draft).toEqual({ round_region: 'below' }))
    fireEvent.click(below)
    expect(below).toHaveAttribute('aria-pressed', 'false')
    await waitFor(() => expect(saved()?.visual_draft).toBeUndefined())
    expect(saved()?.draft).toBe('85')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it.each(['84000', '85000'])('keeps the original midpoint choice in the correction after scoring %s and on reload', async draft => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'arith.round.thousands'
    const question = 'Round 84,806 to the nearest 1,000.'
    const retry = 'Round 33,246 to the nearest 1,000.'
    const state = {
      concept_id: cid, kp_index: 0, consecutive: 0, answered: 0, correct: 0, client_seq: 2,
      pending_question: { question }, draft, visual_draft: { round_region: 'below' as const },
    }
    const correct = draft === '85000'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state, clientSeq: 2 })
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: cid, eligible: true, ready: true, weak: [], missing: [] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Round' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: retry }] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct, expected_answer: '85000', diagnosis: correct ? '' : 'Think about the midpoint.', explanation: 'Check which thousand is closer.', xp: 0,
    } as never)
    const checkProof = async () => {
      if (!correct) {
        expect(screen.queryByTestId('round-thousands-proof')).toBeNull()
        fireEvent.click(await screen.findByTestId('show-worked-answer'))
      }
      const proof = await screen.findByTestId('round-thousands-proof')
      expect(proof).toHaveTextContent('You picked "below"')
      expect(proof).toHaveTextContent('84,806 is 306 above the midpoint of 84,500')
      expect(proof).toHaveTextContent('85,000')
      expect(within(proof).queryByRole('button')).toBeNull()
      expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
      expect(api.submitStudyAnswer).toHaveBeenCalledWith(cid, draft, expect.any(Number), question)
    }
    const view = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByTestId('round-region-below')).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await checkProof()
    const saved = () => vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    await waitFor(() => expect(saved()?.pending_question?.question).toBe(retry))
    expect(saved()?.visual_draft).toBeUndefined()
    expect(saved()?.correct).toBe(correct ? 1 : 0)
    const next = saved()!
    view.unmount()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: next, clientSeq: next.client_seq })
    render(<LearnStepper conceptId={cid} />)
    await checkProof()
    expect(screen.queryByTestId('round-region-below')?.getAttribute('aria-pressed')).not.toBe('true')
  })

  it('keeps the last protractor adjustment when only the rotation changed before reload', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'geo.basic.angle_measure'
    const question = 'Use the protractor to measure the angle shown, in degrees. [protractor:35,75]'
    const state = {
      concept_id: cid, kp_index: 0, consecutive: 0, answered: 0, correct: 0, client_seq: 2,
      pending_question: { question }, draft: '4', visual_draft: { protractor_rotation: 35 },
    }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Measure' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state, clientSeq: 2 })
    localStorage.setItem('mathua_g4_lesson_state:guest_learner:' + cid, JSON.stringify({
      ...state, client_seq: 3, local_dirty: true, visual_draft: { protractor_rotation: 45 },
    }))
    render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByRole('slider', { name: 'Rotate protractor' })).toHaveValue('45')
    await waitFor(() => expect(vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]).toMatchObject({
      draft: '4', visual_draft: { protractor_rotation: 45 },
    }))
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it('separates measuring a checked angle from the new protractor draft', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'geo.basic.angle_measure'
    const question = 'Use the protractor to measure the angle shown, in degrees. [protractor:35,75]'
    const retry = 'Use the protractor to measure the angle shown, in degrees. [protractor:25,90]'
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: cid, eligible: true, ready: true, weak: [], missing: [] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Measure' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: retry }] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 2, state: {
        concept_id: cid, kp_index: 0, consecutive: 0, answered: 0, correct: 0, client_seq: 2,
        pending_question: { question }, draft: '75', visual_draft: { protractor_rotation: 15 },
      },
    })
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false, expected_answer: '40', diagnosis: 'Compare both marks.', explanation: 'Subtract the marks.', xp: 0,
    } as never)
    const view = render(<LearnStepper conceptId={cid} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Check' }))
    const prior = await screen.findByRole('slider', { name: 'Rotate protractor for the checked angle' })
    expect(prior).toHaveValue('15')
    const current = await screen.findByRole('slider', { name: 'Rotate protractor' })
    expect(current).toHaveValue('0')
    expect(document.querySelectorAll('#protractor-slider')).toHaveLength(1)
    fireEvent.change(current, { target: { value: '25' } })
    fireEvent.change(prior, { target: { value: '35' } })
    expect(prior).toHaveValue('35')
    expect(current).toHaveValue('25')
    const saved = () => vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    await waitFor(() => expect(saved()).toMatchObject({ pending_question: { question: retry }, visual_draft: { protractor_rotation: 25 } }))
    const next = saved()!
    view.unmount()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: next, clientSeq: next.client_seq })
    render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByRole('slider', { name: 'Rotate protractor for the checked angle' })).toHaveValue('15')
    expect(screen.getByRole('slider', { name: 'Rotate protractor' })).toHaveValue('25')
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(api.submitStudyAnswer).toHaveBeenCalledWith(cid, '75', expect.any(Number), question)
  })

  it('keeps a protractor setting on the same unfinished measure item and clears it on reset', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'geo.basic.angle_measure'
    const question = 'Use the protractor to measure the angle shown, in degrees. [protractor:35,75]'
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Measure' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 2, state: {
        concept_id: cid, kp_index: 0, consecutive: 0, answered: 0, correct: 0, client_seq: 2,
        pending_question: { question }, draft: '4', visual_draft: { protractor_rotation: 35 },
      },
    } as never)
    render(<LearnStepper conceptId={cid} />)
    const field = await screen.findByRole('slider', { name: 'Rotate protractor' })
    expect(field).toHaveValue('35')
    const plus = screen.getByRole('button', { name: '+5°' })
    act(() => { plus.click(); plus.click() })
    expect(field).toHaveValue('45')
    const saved = () => vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    await waitFor(() => expect(saved()).toMatchObject({ draft: '4', visual_draft: { protractor_rotation: 45 } }))
    fireEvent.change(field, { target: { value: '80' } })
    await waitFor(() => expect(saved()?.visual_draft).toEqual({ protractor_rotation: 80 }))
    fireEvent.click(screen.getByRole('button', { name: 'Reset 0°' }))
    await waitFor(() => expect(saved()?.visual_draft).toBeUndefined())
    expect(saved()?.draft).toBe('4')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it.each([
    ['geo.basic.angles', 2, 'arm length'],
    ['geo.basic.angles', 3, 'fractional turn'],
    ['geo.basic.angle_measure', 1, 'instrument'],
  ] as const)('resumes the second angle decision in %s section %i (%s)', async (cid, kp, label) => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [1, 2, 3].map(ordinal => ({ ordinal, label: ordinal === kp ? label : 'Angles ' + ordinal })),
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: kp - 1, consecutive: 1, answered: 1, correct: 1, client_seq: 1,
      },
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'How many degrees?' }] } as never)
    render(<LearnStepper conceptId={cid} />)
    await waitFor(() => expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1,
      expect.objectContaining({ focus: 'angle_contrast', kp_ordinal: kp })))
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it('continues a required round directly and returns when the requesting lesson is ready', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'guest_learner')
    const cid = 'arith.div.basic'
    const target = 'arith.div.remainder'
    const path = '/learn?concept=' + target
    const pairs = [['35 ÷ 5', '18 ÷ 9'], ['25 ÷ 5', '9 ÷ 3'], ['64 ÷ 8', '15 ÷ 3']]
    const practice = vi.mocked(api.getLessonPractice)
    const score = vi.mocked(api.submitStudyAnswer)
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Basic division facts', worked_example: 'Find each group.' }],
    } as never)
    practice.mockImplementation(async () => ({
      questions: pairs[Math.min(2, Math.floor(score.mock.calls.length / 2))].map(s => ({
        question: s + ' = ?', answer_hint: 'Enter a whole number.', answer_input_mode: 'text',
      })),
    }) as never)
    score.mockResolvedValue({ correct: true, feedback: 'Correct!', xp: 0 })
    vi.mocked(api.getLessonReadiness).mockImplementation(async id => {
      const count = score.mock.calls.length
      const eligible = id !== target || count >= 6
      return {
        concept_id: id, eligible, ready: eligible, missing: [], weak: [],
        prerequisites: id === target ? [{
          conceptId: cid, title: 'Basic division facts', eligible: true, state: 'in_progress',
          met: eligible, minimumMore: 6 - count,
        }] : [],
      }
    })
    render(<LearnStepper conceptId={cid} returnStack={[path, '/learn?concept=arith.word.multi_step']} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const submit = async (answer: string) => {
      const check = await screen.findByRole('button', { name: 'Check' })
      const fields = screen.getAllByLabelText('Your answer')
      typeAnswer(fields[fields.length - 1], answer)
      fireEvent.click(check)
    }
    for (const [i, n] of [7, 2, 5, 3, 8, 5].entries()) {
      await submit(String(n))
      await waitFor(() => expect(score).toHaveBeenCalledTimes(i + 1))
      if (i % 2 === 0) continue
      const done = within(await screen.findByRole('region', { name: i === 5 ? 'Lesson complete' : 'Practice round complete' }))
      expect(done.getByText(/2 of 2 right this round/i)).toBeVisible()
      const back = done.getByRole('link', { name: /Back to Division with remainders/ })
      expect(back.getAttribute('href')).toContain('arith.word.multi_step')
      if (i === 5) {
        expect(await done.findByText(/can open Division with remainders/i)).toBeVisible()
        expect(done.queryByRole('button', { name: /Practice again/ })).toBeNull()
        continue
      }
      expect(await done.findByText(new RegExp('at least ' + (5 - i) + ' more problems'))).toBeVisible()
      if (i === 1) {
        vi.mocked(api.familyPauseActive).mockResolvedValue(true)
        fireEvent.focus(window)
        expect(await screen.findByText('Lessons are paused')).toBeVisible()
        expect(screen.queryByRole('button', { name: /Practice again/ })).toBeNull()
        vi.mocked(api.familyPauseActive).mockResolvedValue(false)
        fireEvent.focus(window)
        await screen.findByRole('region', { name: 'Practice round complete' })
      }
      const again = within(screen.getByRole('region', { name: 'Practice round complete' })).getByRole('button', { name: /Practice again/ })
      fireEvent.click(again)
      await waitFor(() => expect(screen.queryByRole('region', { name: 'Practice round complete' })).toBeNull())
      await screen.findByRole('button', { name: 'Check' })
      expect(vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]).toMatchObject({
        concept_id: cid, answered: 0, correct: 0, pending_question: { question: pairs[(i + 1) / 2][0] + ' = ?' },
      })
      expect(score).toHaveBeenCalledTimes(i + 1)
    }
  }, 15000)

  it('never repeats a cleared prerequisite on a late minimum or another skill’s lock', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'arith.div.basic'
    const goal = 'arith.div.interpret_remainder'
    const step = { conceptId: cid, title: 'Basic division facts', eligible: true, met: false, state: 'in_progress' }
    const locked = { concept_id: goal, eligible: false, ready: false, weak: [], missing: [] }
    let delayed!: (r: api.ReadinessRes) => void
    vi.mocked(api.getLessonReadiness)
      .mockResolvedValueOnce({ ...locked, concept_id: cid, ready: true, eligible: true })
      .mockImplementationOnce(() => new Promise(resolve => { delayed = resolve }))
      .mockResolvedValue({ ...locked, prerequisites: [
        { ...step, met: true }, { ...step, conceptId: 'arith.div.remainder', title: 'Division with remainders', minimumMore: 4 },
      ] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: step.title }] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: {
      concept_id: cid, kp_index: 0, answered: 1, correct: 1, consecutive: 1, pending_question: { question: '18 ÷ 9 = ?' },
    } })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: '20 ÷ 5 = ?' }] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ correct: true, feedback: 'Correct!', xp: 0 })
    render(<LearnStepper conceptId={cid} returnStack={['/learn?concept=' + goal]} />)
    typeAnswer(await screen.findByLabelText('Your answer'), '2')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const done = within(await screen.findByRole('region', { name: 'Lesson complete' }))
    expect(await done.findByText(/done enough here/)).toBeVisible()
    await act(async () => delayed({ ...locked, prerequisites: [{ ...step, minimumMore: 5 }] }))
    expect(done.queryByText(/more problems|can open/)).toBeNull()
    expect(done.queryByRole('button', { name: /Practice again/ })).toBeNull()
    expect(done.getByRole('link', { name: /Back to Interpreting/ })).toHaveAttribute('href', '/learn?concept=' + goal)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(api.getLessonReadiness).toHaveBeenLastCalledWith(goal, true)
  })

  it('explains why a finished prerequisite can offer practice again', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'geo.basic.points_lines'
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Points' }] } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'How many points?' }] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, state: null, roundFinishedAt: new Date().toISOString(),
    })
    render(<LearnStepper conceptId={cid} returnStack={['/learn?concept=geo.basic.angles']} />)
    const message = await screen.findByText(/You finished this round/)
    expect(message).toHaveTextContent(/Practice again/)
    expect(message).toHaveTextContent(/go back/i)
    expect(message).not.toHaveTextContent(/You can move on/)
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it('contrasts an exposed trade count instead of reusing a buffered third three', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'arith.add.four_digit'
    const prompt = (pair: string) => ({
      question: 'When adding ' + pair + ' column by column, how many columns (ones, tens or hundreds) require a trade to the next place? (enter 0, 1, 2 or 3)',
      answer_hint: 'Enter a whole number.', answer_input_mode: 'text',
    })
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Add' }, { ordinal: 2, label: 'Count trades' }],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: 1, consecutive: 0, answered: 3, correct: 2, section_misses: 1,
        retry_focus: 'regroup', client_seq: 1, pending_question: prompt('2999 + 6001'),
      },
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_, __, opts) => ({
      questions: [prompt(opts?.focus === 'trade_contrast' ? '3199 + 4001' : '2997 + 4007')],
    }) as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({ correct: true, feedback: 'Correct.', xp: 0 })
    render(<LearnStepper conceptId={cid} />)
    typeAnswer(await findMathField(), '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1,
      expect.objectContaining({ focus: 'trade_contrast', kp_ordinal: 2 })))
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(screen.queryByText(/2997 \+ 4007/)).toBeNull()
    typeAnswer(await findMathField(), '2')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.clearLessonState).toHaveBeenCalledWith(cid, expect.any(Number), 'finished'))
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2)
  })

  it.each(['buffer', 'interrupted', 'saved'])('checks an exposed remainder in the second slot with %s work', async state => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'arith.div.remainder'
    const item = (n: number, d: number) => ({
      question: `What is the remainder when ${n} is divided by ${d}?`,
      answer_hint: 'Enter a whole number.', answer_input_mode: 'text',
    })
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Find the leftover' }],
    } as never)
    const streak = state === 'buffer' ? 0 : 1
    const pending = state === 'buffer' ? item(13, 6) : item(82, 9)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: 0, consecutive: streak, answered: 1 + streak, correct: streak,
        section_misses: streak ? 0 : 1, client_seq: 1,
        pending_question: state === 'interrupted' ? undefined : pending,
        draft: state === 'saved' ? '1' : undefined,
      },
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_, __, opts) => ({
      questions: [opts?.focus === 'remainder_contrast' ? item(83, 9) : item(82, 9)],
    }) as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({ correct: true, feedback: 'Correct.', xp: 0 })
    render(<LearnStepper conceptId={cid} />)
    if (state === 'buffer') {
      typeAnswer(await findMathField(), '1')
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    }
    if (state === 'saved') {
      expect(await findMathField()).toHaveValue('1')
      expect(screen.getByText(/82 is divided by 9/)).toBeInTheDocument()
      expect(api.getLessonPractice).not.toHaveBeenCalledWith(cid, expect.anything(),
        expect.objectContaining({ focus: 'remainder_contrast' }))
      expect(api.submitStudyAnswer).not.toHaveBeenCalled()
      return
    }
    await waitFor(() => expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1,
      expect.objectContaining({ focus: 'remainder_contrast', kp_ordinal: 1 })))
    expect(await screen.findByText(/83 is divided by 9/)).toBeInTheDocument()
    expect(screen.queryByText(/82 is divided by 9/)).toBeNull()
    typeAnswer(await findMathField(), '2')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.clearLessonState).toHaveBeenCalledWith(cid, expect.any(Number), 'finished'))
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2 - streak)
  })

  it('keeps an unresolved comparison after a correct answer to a different task', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'arith.word.comparison'
    const larger = 'Shelf A holds 40 maps. Shelf B holds 5 times as many maps as Shelf A. How many maps does Shelf B hold? (enter a number)'
    const smaller = 'Shelf A holds 60 maps. That is 5 times as many maps as Shelf B holds. How many maps does Shelf B hold? (enter a number)'
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [], cooldown_active: false,
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ concept_id: cid, kps: compareKps } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 1, state: {
        concept_id: cid, kp_index: 2, consecutive: 1, answered: 6, correct: 5, retry_focus: 'large_div', client_seq: 1,
        pending_question: { question: larger, answer_hint: 'Enter your answer.', answer_input_mode: 'text' },
      },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: smaller, answer_hint: 'Enter your answer.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, feedback: 'Correct.', xp: 1, streak: 1, practice_focus: 'large_mult' })
      .mockResolvedValueOnce({ correct: true, feedback: 'Correct.', xp: 1, streak: 2, practice_focus: 'large_div' })
    render(<LearnStepper conceptId={cid} />)
    typeAnswer(await findMathField(), '200')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1, expect.objectContaining({ focus: 'large_div', kp_ordinal: 3 }))
      expect(api.clearLessonState).not.toHaveBeenCalled()
    })
    await screen.findByText(/Shelf A holds 60 maps/)
    typeAnswer(await findMathField(), '12')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.clearLessonState).toHaveBeenCalledWith(cid, expect.any(Number), 'finished'))
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2)
  })

  it('recovers arith.dec.intro KP 2 nonzero hundredths line through reload and varied second success', async () => {
    await runDecisionRecovery({
      cid: 'arith.dec.intro',
      kps: decIntroKps,
      kpIndex: 1,
      kpOrdinal: 2,
      answered: 2,
      correct: 2,
      missedQ: 'A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. Which decimal sits 9 steps past 0.5?',
      wrong: '0.09',
      wantFocus: 'dec_line_hundredths_nonzero',
      retryQ: 'A number line from 0.2 to 0.3 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 0.2?',
      retryMatch: /Which decimal sits 4 steps past 0\.2\?/,
      retryAns: '0.24',
      variedQ: 'How many tenths equal 0.80? (enter a number)',
      variedMatch: /How many tenths equal 0\.80/,
      variedAns: '8',
      variedMode: 'numeric',
      finishesLesson: true,
    })
  })

  it('recovers frac.add.same KP 3 missing-part story through reload and varied second success', async () => {
    await runDecisionRecovery({
      cid: 'frac.add.same',
      kps: [
        { ordinal: 1, label: 'Add fractions', subgoals: ['Add numerators.'], worked_example: '2/8 + 3/8 = 5/8.', assets: [] },
        { ordinal: 2, label: 'Sums above 1', subgoals: ['Convert to mixed.'], worked_example: '5/4 = 1 1/4.', assets: [] },
        { ordinal: 3, label: 'Fraction stories', subgoals: ['Join or find missing part.'], worked_example: '7/8 - 3/8 = 4/8.', assets: [] },
      ],
      kpIndex: 2,
      kpOrdinal: 3,
      missedQ: 'You already have a \\(\\frac{3}{12}\\) yard strip of ribbon for a craft project that needs \\(\\frac{7}{12}\\) yard of ribbon in all. How many more yards of ribbon do you need?',
      wrong: '10/12',
      wantFocus: 'frac_word_missing',
      retryQ: 'A trail hike is \\(\\frac{5}{6}\\) mile long. You have already walked \\(\\frac{2}{6}\\) mile. How many more miles do you need to reach the end?',
      retryAns: '3/6',
      variedQ: 'You join a \\(\\frac{1}{6}\\) yard strip of ribbon with a \\(\\frac{5}{6}\\) yard strip of ribbon. What is the combined length of ribbon in yards?',
      variedAns: '1',
      finishesLesson: true,
    })
  })

  it('recovers arith.dec.intro KP 1 decimal-writing decision through reload and varied second success', async () => {
    await runDecisionRecovery({
      cid: 'arith.dec.intro',
      kps: decIntroKps,
      kpIndex: 0,
      kpOrdinal: 1,
      missedQ: 'Write \\(3 \\frac{6}{100}\\) as a decimal.',
      wrong: '3.6',
      wantFocus: 'dec_write_decimal',
      retryQ: 'Write \\(\\frac{47}{100}\\) as a decimal.',
      retryAns: '0.47',
      variedQ: 'Write 0.76 as a fraction.',
      variedAns: '76/100',
      finishesLesson: false,
    })
  })

  it('recovers arith.dec.add KP 1 hundredths-to-tenths renaming through reload and varied second success', async () => {
    await runDecisionRecovery({
      cid: 'arith.dec.add',
      kps: [
        { ordinal: 1, label: 'Rename tenths and hundredths', subgoals: ['Multiply or divide by 10.'], worked_example: '3/10 = 30/100.', assets: [] },
        { ordinal: 2, label: 'Add tenths and hundredths', subgoals: ['Match denominator 100.'], worked_example: '3/10 + 4/100 = 34/100.', assets: [] },
      ],
      kpIndex: 0,
      kpOrdinal: 1,
      missedQ: 'Write 20/100 as an equivalent fraction with denominator 10.',
      wrong: '20/10',
      wantFocus: 'dec_rename_to_tenths',
      retryQ: 'Write 80/100 as an equivalent fraction with denominator 10.',
      retryAns: '8/10',
      variedQ: 'Write 15/10 as an equivalent fraction with denominator 100.',
      variedAns: '150/100',
      finishesLesson: false,
    })
  })

  it('keeps arith.dec.intro KP 2 clean pass unconstrained and blocks premature completion on non-matching retry', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.dec.intro',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    let bookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.dec.intro',
      kp_index: 1,
      consecutive: 0,
      answered: 2,
      correct: 2,
      pending_question: {
        question: 'A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. Which decimal sits 9 steps past 0.5?',
        answer_hint: 'Enter a decimal.',
        answer_input_mode: 'text',
      },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({ concept_id: 'arith.dec.intro', kps: decIntroKps } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: bookmark,
      clientSeq: bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      bookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'How many tenths equal 0.80? (enter a number)', answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' }],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '0.59.', expected_answer: '0.59', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '8 tenths.', expected_answer: '8', xp: 1, streak: 2 } as never)
    const cleanMount = render(<LearnStepper conceptId="arith.dec.intro" />)
    typeAnswer(await findMathField(), '0.59')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/How many tenths equal 0\.80/)
    typeAnswer(await findAnswerField(), '8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.dec.intro', expect.any(Number), 'finished')
    })
    for (const call of vi.mocked(api.getLessonPractice).mock.calls) {
      expect((call[2] as { focus?: string } | undefined)?.focus).toBeUndefined()
    }
    cleanMount.unmount()

    // Defensive pendingGroupBCheck guard: if a non-matching prompt is answered right at consecutive=1
    // while dec_line_hundredths_nonzero is still pending, completion holds until a matching retry succeeds.
    cleanup()
    localStorage.clear()
    vi.mocked(api.getLessonPractice).mockClear()
    vi.mocked(api.clearLessonState).mockClear()
    bookmark = {
      concept_id: 'arith.dec.intro',
      kp_index: 1,
      consecutive: 1,
      answered: 3,
      correct: 2,
      retry_focus: 'dec_line_hundredths_nonzero',
      pending_question: {
        question: 'How many tenths equal 0.80? (enter a number)',
        answer_hint: 'Answer with a whole number.',
        answer_input_mode: 'numeric',
      },
      client_seq: 1,
    }
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({
        questions: [{ question: 'How many tenths equal 0.40? (enter a number)', answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' }],
      } as never)
      .mockResolvedValueOnce({
        questions: [{ question: 'A number line from 0.2 to 0.3 is split into 10 equal hundredths steps. Which decimal sits 4 steps past 0.2?', answer_hint: 'Enter a decimal.', answer_input_mode: 'text' }],
      } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '8 tenths.', expected_answer: '8', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '0.24.', expected_answer: '0.24', xp: 1, streak: 2 } as never)
    const guardMount = render(<LearnStepper conceptId="arith.dec.intro" />)
    typeAnswer(await findAnswerField(), '8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.dec.intro',
        1,
        expect.objectContaining({ kp_ordinal: 2, focus: 'dec_line_hundredths_nonzero' }),
      )
      expect(bookmark?.retry_focus).toBe('dec_line_hundredths_nonzero')
    })
    expect(api.clearLessonState).not.toHaveBeenCalled()
    expect(await screen.findByText(/Which decimal sits 4 steps past 0\.2\?/)).toBeVisible()
    typeAnswer(await findMathField(), '0.24')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.dec.intro', expect.any(Number), 'finished')
    })
    guardMount.unmount()
  })

  it('recovers arith.place.thousands KP 2 ratio distance across reload then contrasts on the second success', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    localStorage.setItem('mathua_guest_id', 'student-pv03-kp2')
    vi.mocked(api.getLessonReadiness).mockImplementation(async (cid) => ({
      concept_id: cid,
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    }))
    let kp2Bookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.place.thousands',
      kp_index: 1,
      consecutive: 0,
      answered: 2,
      correct: 2,
      pending_question: { question: 'Compare the two 2s in 9,282. How many times as great is the value of the 2 on the left as the value of the 2 on the right? (enter a number)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.place.thousands',
      kps: [
        { ordinal: 1, label: 'Read place values up to thousands', subgoals: [], worked_example: '4,382 = 4,000 + 300 + 80 + 2.', assets: [] },
        { ordinal: 2, label: 'Compare digits using the 10-times place-value rule', subgoals: [], worked_example: 'In 1,748, the 7 is worth 700. In 7,352, the 7 is one place farther left.', assets: [] },
      ],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: kp2Bookmark,
      clientSeq: kp2Bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      kp2Bookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus === 'place_thousands_ratio_100') {
        return { questions: [{ question: 'Compare the two 7s in 7,375. How many times as great is the value of the 7 on the left as the value of the 7 on the right? (enter a number)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      if (opts?.focus === 'place_thousands_ratio_1000') {
        return { questions: [{ question: 'Compare the two 8s in 8,328. How many times as great is the value of the 8 on the left as the value of the 8 on the right? (enter a number)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      if (opts?.focus === 'place_contrast') {
        return { questions: [{ question: 'Compare the two 7s in 2,775. How many times as great is the value of the 7 on the left as the value of the 7 on the right? (enter a number)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      return { questions: [{ question: 'Compare the two 4s in 1,443. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, practice_focus: 'place_thousands_ratio_100', explanation: '200 / 2 = 100.', expected_answer: '100', diagnosis: 'Count the places between the two 2s.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'place_thousands_ratio_100', explanation: '7,000 / 70 = 100.', expected_answer: '100', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'place_thousands_ratio_10', practice_recovery_focus: 'place_thousands_ratio_1000', explanation: '700 / 70 = 10.', expected_answer: '10', xp: 1, streak: 2 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'place_thousands_ratio_1000', explanation: '8,000 / 8 = 1,000.', expected_answer: '1000', xp: 1, streak: 2 } as never)

    const p2a = render(<LearnStepper conceptId="arith.place.thousands" />)
    typeAnswer(await findAnswerField(), '10')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.place.thousands',
        1,
        expect.objectContaining({ kp_ordinal: 2, focus: 'place_thousands_ratio_100' }),
      )
      expect(kp2Bookmark?.retry_focus).toBe('place_thousands_ratio_100')
      expect(kp2Bookmark?.pending_question?.question).toContain('7,375')
    })
    p2a.unmount()

    localStorage.clear()
    const p2b = render(<LearnStepper conceptId="arith.place.thousands" />)
    expect(await screen.findByText(/Compare the two 7s in 7,375/)).toBeVisible()
    typeAnswer(await findAnswerField(), '100')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.place.thousands',
        1,
        expect.objectContaining({ kp_ordinal: 2, focus: 'place_contrast' }),
      )
      expect(kp2Bookmark?.retry_focus).toBeUndefined()
      expect(kp2Bookmark?.pending_question?.question).toContain('2,775')
    })
    // Answering saved item at streak 1 when server reports unresolved practice_recovery_focus
    // must NOT close the lesson early; it holds at streak 1 and fetches the missing role.
    typeAnswer(await findAnswerField(), '10')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.place.thousands',
        1,
        expect.objectContaining({ kp_ordinal: 2, focus: 'place_thousands_ratio_1000' }),
      )
      expect(api.clearLessonState).not.toHaveBeenCalled()
      expect(kp2Bookmark?.consecutive).toBe(1)
      expect(kp2Bookmark?.pending_question?.question).toContain('8,328')
    })
    typeAnswer(await findAnswerField(), '1000')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.place.thousands', expect.any(Number), 'finished')
    })
    p2b.unmount()
  })

  it('contrasts place value, division and regrouping on the second success and preserves a saved prompt on reload', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.getLessonReadiness).mockImplementation(async (cid) => ({
      concept_id: cid,
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    }))

    // 1. Place value to hundreds (G22a): missing tens saves exact place_hundreds_tens across reload, then requests place_contrast for hundreds and finishes.
    let placeBookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.place.hundreds',
      kp_index: 0,
      consecutive: 0,
      answered: 0,
      correct: 0,
      pending_question: { question: 'In the number 832, what is the value of the digit 3?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.place.hundreds',
      kps: [{ ordinal: 1, label: 'Place value to hundreds', subgoals: [], worked_example: '300 + 40 + 7 = 347.', assets: [] }],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: placeBookmark,
      clientSeq: placeBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      placeBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus === 'place_hundreds_tens') {
        return { questions: [{ question: 'In the number 471, what is the value of the digit 7?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      if (opts?.focus === 'place_contrast') {
        return { questions: [{ question: 'In the number 842, what is the value of the digit 8?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      return { questions: [{ question: 'In the number 953, what is the value of the digit 3?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, practice_focus: 'place_hundreds_tens', explanation: '3 is in the tens place (30).', expected_answer: '30', diagnosis: 'Check the tens place.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'place_hundreds_tens', explanation: '7 is in the tens place (70).', expected_answer: '70', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'place_hundreds_named', explanation: '8 is in the hundreds place (800).', expected_answer: '800', xp: 1, streak: 2 } as never)

    const p1 = render(<LearnStepper conceptId="arith.place.hundreds" />)
    typeAnswer(await findAnswerField(), '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.place.hundreds',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'place_hundreds_tens' }),
      )
      expect(placeBookmark?.retry_focus).toBe('place_hundreds_tens')
      expect(placeBookmark?.pending_question?.question).toBe('In the number 471, what is the value of the digit 7?')
    })
    p1.unmount()

    // Reload keeps the saved tens retry and place_hundreds_tens focus, then answers tens right -> requests place_contrast (hundreds).
    localStorage.clear()
    const p2 = render(<LearnStepper conceptId="arith.place.hundreds" />)
    expect(await screen.findByText(/In the number 471, what is the value of the digit 7\?/)).toBeVisible()
    typeAnswer(await findAnswerField(), '70')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.place.hundreds',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'place_contrast' }),
      )
      expect(placeBookmark?.retry_focus).toBeUndefined()
      expect(placeBookmark?.pending_question?.question).toBe('In the number 842, what is the value of the digit 8?')
    })
    typeAnswer(await findAnswerField(), '800')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.place.hundreds', expect.any(Number), 'finished')
    })
    p2.unmount()

    // 2. Division concept KP 1 (G23a): miss on sharing unit retries div_sharing_unit;
    // reload with restored correction retains that correction in exclude on both the initial
    // reload fetch, the post-retry div_contrast fetch and Section 2 advance; also verify
    // !savedPending reload during the post-grade transition keeps restored corrections visible
    // and excluded on KP 2 grouping.
    cleanup()
    localStorage.clear()
    localStorage.setItem('mathua_guest_id', 'student-div-g23a')
    vi.mocked(api.getLessonPractice).mockReset()
    vi.mocked(api.submitStudyAnswer).mockReset()
    vi.mocked(api.clearLessonState).mockClear()
    const divUnit1 = 'We have 12 lights shared equally among 6 rows. What does 12 ÷ 6 = 2 count?\n\nA) 2 lights per row\n\nB) 2 rows of lights\n\nC) 2 total lights\n\nD) 2 extra lights'
    const divUnit2 = 'We have 15 lights shared equally among 3 rows. What does 15 ÷ 3 = 5 count?\n\nA) 5 rows of lights\n\nB) 5 lights per row\n\nC) 5 total lights\n\nD) 5 extra lights'
    const divCalc = 'We have 24 lights shared equally among 4 rows. How many lights are in each row?'
    const divGroup1 = 'We have 10 lights. We put 2 lights in each row. What does 10 ÷ 2 = 5 count?\n\nA) 5 lights per row\n\nB) 5 rows of lights\n\nC) 5 total lights\n\nD) 5 extra lights'
    const divGroup2 = 'We have 32 lights. We put 4 lights in each row. What does 32 ÷ 4 = 8 count?\n\nA) 8 rows of lights\n\nB) 8 lights per row\n\nC) 8 total lights\n\nD) 8 extra lights'
    const divGroupCalc = 'We have 28 lights. We put 4 lights in each row. How many rows do we need?'
    let divBookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.div.concept',
      kp_index: 0,
      consecutive: 0,
      answered: 0,
      correct: 0,
      pending_question: { question: divUnit1, answer_hint: 'Choose A, B, C or D.', answer_input_mode: 'text' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.div.concept',
      kps: [
        { ordinal: 1, label: 'Equal sharing', subgoals: [], worked_example: '12 ÷ 3 = 4 lights per row.', assets: [] },
        { ordinal: 2, label: 'Equal groups', subgoals: [], worked_example: '12 ÷ 4 = 3 rows.', assets: [] },
      ],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: divBookmark,
      clientSeq: divBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      divBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.kp_ordinal === 2) {
        if (opts?.focus === 'div_contrast') {
          return { questions: [{ question: divGroupCalc, answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
        }
        return { questions: [{ question: divGroup1, answer_hint: 'Choose A, B, C or D.', answer_input_mode: 'text' }] } as never
      }
      if (opts?.focus === 'div_sharing_unit') {
        return { questions: [{ question: divUnit2, answer_hint: 'Choose A, B, C or D.', answer_input_mode: 'text' }] } as never
      }
      return { questions: [{ question: divCalc, answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, practice_focus: 'div_sharing_unit', explanation: '6 rows are already given.', expected_answer: '2 lights per row', diagnosis: 'Check what is counted.', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'div_sharing_unit', explanation: '5 lights per row.', expected_answer: '5 lights per row', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'div_sharing_calc', explanation: '6 lights per row.', expected_answer: '6', xp: 1, streak: 2 } as never)

    const d1 = render(<LearnStepper conceptId="arith.div.concept" />)
    typeAnswer(await findAnswerField(), 'B')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.div.concept',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'div_sharing_unit' }),
      )
      expect(divBookmark?.retry_focus).toBe('div_sharing_unit')
      expect(divBookmark?.pending_question?.question).toBe(divUnit2)
    })
    d1.unmount()

    // Reload with restored local correction (simulating a prior-day miss still visible on page).
    vi.mocked(api.getLessonPractice).mockClear()
    const d2 = render(<LearnStepper conceptId="arith.div.concept" />)
    expect(await screen.findByText(/We have 15 lights shared equally among 3 rows\./)).toBeVisible()
    expect(screen.getByText(/What does 12 ÷ 6 = 2 count\?/)).toBeVisible()
    expect(api.getLessonPractice).toHaveBeenCalledWith(
      'arith.div.concept',
      3,
      expect.objectContaining({ kp_ordinal: 1, exclude: expect.arrayContaining([divUnit1, divUnit2]) }),
    )
    typeAnswer(await findAnswerField(), 'B')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.div.concept',
        1,
        expect.objectContaining({
          kp_ordinal: 1,
          focus: 'div_contrast',
          exclude: expect.arrayContaining([divUnit1, divUnit2]),
        }),
      )
      expect(divBookmark?.retry_focus).toBeUndefined()
      expect(divBookmark?.pending_question?.question).toBe(divCalc)
    })
    typeAnswer(await findAnswerField(), '6')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.div.concept',
        3,
        expect.objectContaining({
          kp_ordinal: 2,
          exclude: expect.arrayContaining([divUnit1, divCalc]),
        }),
      )
      expect(divBookmark?.kp_index).toBe(1)
      expect(divBookmark?.consecutive).toBe(0)
    })
    d2.unmount()

    // Reload during post-grade transition (!savedPending) on KP 2 grouping: restored
    // correction must stay visible on screen and excluded from the div_contrast fetch.
    cleanup()
    localStorage.clear()
    localStorage.setItem('mathua_guest_id', 'student-div-g23a')
    vi.mocked(api.getLessonPractice).mockClear()
    divBookmark = {
      concept_id: 'arith.div.concept',
      kp_index: 1,
      consecutive: 1,
      answered: 2,
      correct: 1,
      client_seq: 9,
    }
    localStorage.setItem('mathua_g4_lesson_state:student-div-g23a:arith.div.concept', JSON.stringify({
      ...divBookmark,
      earlier: [{ kpIndex: 1, question: divGroup1, answer: 'A', text: '5 rows of lights.', expected: '5 rows of lights', diagnosis: 'Check the unit.', correct: false, consecutiveMiss: 1 }],
      correction: { kpIndex: 1, question: divGroup2, answer: 'A', text: '8 rows of lights.', expected: '8 rows of lights', diagnosis: '', correct: true, consecutiveMiss: 0 },
    }))
    const d3 = render(<LearnStepper conceptId="arith.div.concept" />)
    expect(await screen.findByText(/We have 28 lights\. We put 4 lights in each row\./)).toBeVisible()
    expect(screen.getByText(/What does 10 ÷ 2 = 5 count\?/)).toBeVisible()
    expect(api.getLessonPractice).toHaveBeenCalledWith(
      'arith.div.concept',
      1,
      expect.objectContaining({
        kp_ordinal: 2,
        focus: 'div_contrast',
        exclude: expect.arrayContaining([divGroup1, divGroup2]),
      }),
    )
    d3.unmount()

    // 3. Addition with carrying: clean no-trade first success requests regroup_contrast and finishes in 2 successes.
    cleanup()
    localStorage.clear()
    vi.mocked(api.getLessonPractice).mockReset()
    vi.mocked(api.submitStudyAnswer).mockReset()
    vi.mocked(api.clearLessonState).mockClear()
    let carryBookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.add.carry',
      kp_index: 0,
      consecutive: 0,
      answered: 0,
      correct: 0,
      pending_question: { question: '\\(21 + 14 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.add.carry',
      kps: [{ ordinal: 1, label: 'Add with carrying', subgoals: [], worked_example: 'Trade 10 ones for 1 ten.', assets: [] }],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: carryBookmark,
      clientSeq: carryBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      carryBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({ questions: [{ question: '\\(32 + 15 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }] } as never)
      .mockResolvedValueOnce({ questions: [{ question: '\\(58 + 27 = ?\\)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }] } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '35.', expected_answer: '35', xp: 1, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '85.', expected_answer: '85', xp: 1, streak: 2 } as never)

    const c1 = render(<LearnStepper conceptId="arith.add.carry" />)
    typeAnswer(await findAnswerField(), '35')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.add.carry',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'regroup_contrast' }),
      )
      expect(carryBookmark?.pending_question?.question).toBe('\\(58 + 27 = ?\\)')
    })
    typeAnswer(await findAnswerField(), '85')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.add.carry', expect.any(Number), 'finished')
    })
    c1.unmount()
  })
})

describe('BLIND-HOUSEHOLD Findings 2 & 3: Actionable prerequisite ordering and cross-tab parent Lock', () => {
  it('lists immediately startable prerequisite first, labels locked steps clearly and keeps return links intact', () => {
    const stack = ['/learn?concept=arith.add.triple']
    const prereqs = [
      { conceptId: 'arith.add.carry', title: 'Adding with carrying', state: 'in_progress', met: false, eligible: false },
      { conceptId: 'arith.add.double', title: 'Two-digit addition', state: 'in_progress', met: false, eligible: false },
      { conceptId: 'arith.add.single', title: 'Single-digit addition', state: 'in_progress', met: false, eligible: true },
    ]
    render(<PrerequisitePanel prerequisites={prereqs} returnStack={stack} actionTarget="learn" />)

    expect(screen.getByText(/Start with Single-digit addition below/i)).toBeVisible()
    const links = screen.getAllByRole('link', { name: /Open / })
    expect(links.map(el => el.textContent)).toEqual([
      'Open Single-digit addition →',
      'Open Adding with carrying →',
      'Open Two-digit addition →',
    ])
    expect(links[0].getAttribute('href')).toBe(
      '/learn?concept=arith.add.single&return=%2Flearn%3Fconcept%3Darith.add.triple',
    )
    expect(screen.getByText(/Start here · Practice needed · Required prerequisite/)).toBeVisible()
    expect(screen.getAllByText(/Unlocks after earlier lesson · Required prerequisite/)).toHaveLength(2)
  })

  it('broadcasts deliberate Lock across sibling parent views without storing secrets and locks on sibling signal', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    vi.mocked(api.login).mockResolvedValue({ token: 'parent_secret_tok' } as never)
    vi.mocked(auth.authedFetch)
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json({ learners: [] }))
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json({ learners: [] }))

    render(<ParentPage />)
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'localparent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'TempPass123!' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))

    const lockBtn = await screen.findByRole('button', { name: 'Lock' })
    fireEvent.click(lockBtn)
    expect(await screen.findByLabelText('Password')).toBeVisible()

    const signal = localStorage.getItem('mathua_family_parent_lock') ?? ''
    expect(signal).toBeTruthy()
    for (const secret of ['parent_secret_tok', 'localparent', 'TempPass123!']) {
      expect(signal).not.toContain(secret)
    }

    // Re-authenticate in a sibling view and simulate another tab clicking Lock via StorageEvent.
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'localparent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'TempPass123!' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))
    expect(await screen.findByRole('button', { name: 'Lock' })).toBeVisible()

    act(() => {
      window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_family_parent_lock', newValue: '1700000000:abc123' }))
    })
    expect(await screen.findByLabelText('Password')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull()
  })

  it('holds arith.mult.tables completion until a fresh upper-tables fact clears practice_recovery_focus', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    let bookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.mult.tables',
      kp_index: 0,
      consecutive: 1,
      answered: 1,
      correct: 1,
      pending_question: { question: '\\(3 \\times 5 = ?\\)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.mult.tables',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.mult.tables',
      kps: [{ ordinal: 1, label: 'Multiplication facts', subgoals: [], worked_example: '6 x 7 = 42.', assets: [] }],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: bookmark,
      clientSeq: bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      bookmark = st
      return true
    })
    vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus === 'mult_tables_upper') {
        return { questions: [{ question: '\\(8 \\times 9 = ?\\)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      return { questions: [{ question: '\\(4 \\times 5 = ?\\)', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: true,
        practice_focus: 'mult_tables_lower',
        practice_recovery_focus: 'mult_tables_upper',
        explanation: '3 x 5 = 15.',
        expected_answer: '15',
        xp: 1,
        streak: 2,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        practice_focus: 'mult_tables_upper',
        explanation: '8 x 9 = 72.',
        expected_answer: '72',
        xp: 1,
        streak: 3,
      } as never)

    const { container } = render(<LearnStepper conceptId="arith.mult.tables" />)
    await waitFor(() => expect(container.textContent).toMatch(/3\s*×\s*5/))
    typeAnswer(await findAnswerField(), '15')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.mult.tables',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'mult_tables_upper' }),
      )
      expect(api.clearLessonState).not.toHaveBeenCalled()
      expect(bookmark?.consecutive).toBe(1)
    })
    await waitFor(() => expect(container.textContent).toMatch(/8\s*×\s*9/))
    typeAnswer(await findAnswerField(), '72')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('arith.mult.tables', expect.any(Number), 'finished')
    })
  })

  it('holds regrouping and Group B section completion until server practice_recovery_focus clears', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    let bookmark: api.Grade4LessonState | null = {
      concept_id: 'arith.add.four_digit',
      kp_index: 0,
      consecutive: 1,
      answered: 1,
      correct: 1,
      pending_question: { question: 'What is 1,234 + 2,345?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.add.four_digit',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.add.four_digit',
      kps: [
        { ordinal: 1, label: 'Add four-digit numbers', subgoals: [], worked_example: '4,875 + 2,348 = 7,223.', assets: [] },
        { ordinal: 2, label: 'Count trades', subgoals: [], worked_example: '3 columns trade.', assets: [] },
      ],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: bookmark,
      clientSeq: bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      bookmark = st
      return true
    })
    vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus === 'regroup') {
        return { questions: [{ question: 'What is 3,678 + 2,549?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
      }
      return { questions: [{ question: 'When adding 3,100 + 2,200 column by column, how many columns require a trade?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: true,
        practice_recovery_focus: 'regroup',
        explanation: '1,234 + 2,345 = 3,579.',
        expected_answer: '3579',
        xp: 1,
        streak: 2,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: '3,678 + 2,549 = 6,227.',
        expected_answer: '6227',
        xp: 1,
        streak: 3,
      } as never)

    const p1 = render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByText(/1,234 \+ 2,345/)).toBeVisible()
    typeAnswer(await findAnswerField(), '3579')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'arith.add.four_digit',
        1,
        expect.objectContaining({ kp_ordinal: 1, focus: 'regroup' }),
      )
      expect(bookmark?.kp_index).toBe(0)
      expect(bookmark?.consecutive).toBe(1)
    })
    expect(await screen.findByText(/3,678 \+ 2,549/)).toBeVisible()
    typeAnswer(await findAnswerField(), '6227')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(bookmark?.kp_index).toBe(1)
    })
    p1.unmount()

    // Group B frac.add.same KP 3 also holds streak 1 when server reports practice_recovery_focus=frac_word_missing.
    let fracBookmark: api.Grade4LessonState | null = {
      concept_id: 'frac.add.same',
      kp_index: 2,
      consecutive: 1,
      answered: 5,
      correct: 5,
      pending_question: { question: 'You hiked 2/8 mile and 3/8 mile. How many miles in all?', answer_hint: 'Enter a fraction.', answer_input_mode: 'text' },
      client_seq: 1,
    }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'frac.add.same',
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      cooldown_active: false,
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.add.same',
      kps: [
        { ordinal: 1, label: 'Add like fractions', subgoals: [], worked_example: '1/5 + 2/5 = 3/5.', assets: [] },
        { ordinal: 2, label: 'Subtract like fractions', subgoals: [], worked_example: '4/5 - 1/5 = 3/5.', assets: [] },
        { ordinal: 3, label: 'Word stories', subgoals: [], worked_example: '3/8 + 2/8 = 5/8.', assets: [] },
      ],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: fracBookmark,
      clientSeq: fracBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (st) => {
      fracBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus === 'frac_word_missing') {
        return { questions: [{ question: 'A recipe needs 7/8 cup of flour in all. You have scooped 2/8 cup. How many more cups do you need?', answer_hint: 'Enter a fraction.', answer_input_mode: 'fraction' }] } as never
      }
      return { questions: [{ question: 'You walked 1/8 mile and 2/8 mile. How many miles in all?', answer_hint: 'Enter a fraction.', answer_input_mode: 'fraction' }] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: true,
        practice_recovery_focus: 'frac_word_missing',
        explanation: '2/8 + 3/8 = 5/8.',
        expected_answer: '5/8',
        xp: 1,
        streak: 2,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: '7/8 - 2/8 = 5/8.',
        expected_answer: '5/8',
        xp: 1,
        streak: 3,
      } as never)

    render(<LearnStepper conceptId="frac.add.same" />)
    expect(await screen.findByText(/How many miles in all\?/)).toBeVisible()
    typeAnswer(await findAnswerField(), '5/8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(
        'frac.add.same',
        1,
        expect.objectContaining({ kp_ordinal: 3, focus: 'frac_word_missing' }),
      )
      expect(api.clearLessonState).not.toHaveBeenCalled()
      expect(fracBookmark?.consecutive).toBe(1)
    })
    expect(await screen.findByText(/How many more cups do you need\?/)).toBeVisible()
    typeAnswer(await findAnswerField(), '5/8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith('frac.add.same', expect.any(Number), 'finished')
    })
  })

  it('requests shortcut_contrast on frac.ops.compare KP 1 second draw and reload, preserves saved prompt and requires fresh direct contradiction after a miss', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const cid = 'frac.ops.compare'
    const qAgree = { question: 'Compare: \\(\\frac{5}{8} \\_\\_ \\frac{3}{5}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const qContra1 = { question: 'Compare: \\(\\frac{3}{5} \\_\\_ \\frac{4}{8}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const qContra2 = { question: 'Compare: \\(\\frac{2}{5} \\_\\_ \\frac{4}{10}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const qSaved = { question: 'Compare: \\(\\frac{4}{8} \\_\\_ \\frac{3}{5}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: cid, eligible: true, ready: true, weak: [], missing: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      kps: [{ ordinal: 1, label: 'Compare fractions on the same whole' }],
    } as never)

    // 1. Clean item 1 requests shortcut_contrast on item 2 and finishes in 2 successes.
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockImplementation(async (_c, _n, opts) => ({
      questions: opts?.focus === 'shortcut_contrast' ? [qContra1] : [qAgree, qAgree],
    }) as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '5/8 > 3/5.', expected_answer: '>', xp: 0, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'frac_compare_contrast', explanation: '3/5 > 4/8.', expected_answer: '>', xp: 0, streak: 2 } as never)

    const r1 = render(<LearnStepper conceptId={cid} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    fireEvent.click(await screen.findByRole('button', { name: '5/8 is greater than 3/5' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1, expect.objectContaining({ kp_ordinal: 1, focus: 'shortcut_contrast' }))
    })
    fireEvent.click(await screen.findByRole('button', { name: '3/5 is greater than 4/8' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith(cid, expect.any(Number), 'finished')
    })
    r1.unmount()

    // 2. Reload interrupted at streak 1 (no pending_question) requests shortcut_contrast.
    vi.mocked(api.getLessonPractice).mockClear()
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      clientSeq: 2,
      state: { concept_id: cid, kp_index: 0, consecutive: 1, answered: 1, correct: 1, client_seq: 2 },
    } as never)
    const r2 = render(<LearnStepper conceptId={cid} />)
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1, expect.objectContaining({ kp_ordinal: 1, focus: 'shortcut_contrast' }))
    })
    r2.unmount()

    // 3. Reload with saved pending_question + draft preserves both untouched.
    vi.mocked(api.getLessonPractice).mockClear()
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      clientSeq: 3,
      state: { concept_id: cid, kp_index: 0, consecutive: 1, answered: 1, correct: 1, client_seq: 3, pending_question: qSaved, draft: '<' },
    } as never)
    const r3 = render(<LearnStepper conceptId={cid} />)
    expect(await screen.findByRole('button', { name: '4/8 is less than 3/5' })).toHaveAttribute('aria-pressed', 'true')
    expect(api.getLessonPractice).not.toHaveBeenCalledWith(cid, 1, expect.objectContaining({ focus: 'shortcut_contrast' }))
    r3.unmount()

    // 4. Missed direct contradiction sets retry_focus=frac_compare_contrast and holds
    // completion until a fresh direct contradiction succeeds.
    vi.mocked(api.clearLessonState).mockClear()
    vi.mocked(api.getLessonPractice).mockImplementation(async (_c, _n, opts) => ({
      questions: opts?.focus === 'frac_compare_contrast' ? [qContra2] : [qContra1],
    }) as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      clientSeq: 4,
      state: { concept_id: cid, kp_index: 0, consecutive: 1, answered: 2, correct: 1, section_misses: 0, retry_focus: 'frac_compare_contrast', client_seq: 4, pending_question: qAgree },
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '5/8 > 3/5.', expected_answer: '>', xp: 0, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'frac_compare_contrast', explanation: '2/5 = 4/10.', expected_answer: '=', xp: 0, streak: 2 } as never)
    const r4 = render(<LearnStepper conceptId={cid} />)
    fireEvent.click(await screen.findByRole('button', { name: '5/8 is greater than 3/5' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(cid, 1, expect.objectContaining({ kp_ordinal: 1, focus: 'frac_compare_contrast' }))
      expect(api.clearLessonState).not.toHaveBeenCalled()
    })
    fireEvent.click(await screen.findByRole('button', { name: '2/5 equals 4/10' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith(cid, expect.any(Number), 'finished')
    })
    r4.unmount()
  })

  it('yields repeated-miss confirmed recovery to shortcut_contrast when fraction or remainder contrast is still owed, while preserving overlapping facet confirmation', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')

    // 1. Fraction KP 1: two same_numerator misses -> one fresh same_numerator success ->
    // yields to shortcut_contrast so section 2 requires a direct contradiction (never 4 equal-numerator items).
    const fCid = 'frac.ops.compare'
    const fEq1 = { question: 'Compare: \\(\\frac{1}{2} \\_\\_ \\frac{1}{4}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const fEq2 = { question: 'Compare: \\(\\frac{2}{4} \\_\\_ \\frac{2}{8}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const fEq3 = { question: 'Compare: \\(\\frac{3}{4} \\_\\_ \\frac{3}{5}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    const fContra = { question: 'Compare: \\(\\frac{3}{5} \\_\\_ \\frac{4}{8}\\) (enter <, = or >)', answer_hint: 'Enter <, = or >.', answer_input_mode: 'text' }
    let fSaved: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: fCid, eligible: true, ready: true, weak: [], missing: [] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Compare fractions' }] } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({ authoritative: true, state: fSaved, clientSeq: fSaved?.client_seq ?? 0 }))
    vi.mocked(api.saveLessonState).mockImplementation(async st => { fSaved = st; return true })
    let sameNumCalls = 0
    vi.mocked(api.getLessonPractice).mockImplementation(async (_c, _n, opts) => {
      if (opts?.focus === 'shortcut_contrast') return { questions: [fContra] } as never
      if (opts?.focus === 'same_numerator') {
        sameNumCalls++
        return { questions: [sameNumCalls === 1 ? fEq2 : fEq3] } as never
      }
      return { questions: [fEq1, fEq2] } as never
    })
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, explanation: '1/2 > 1/4.', expected_answer: '>', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: false, explanation: '2/4 > 2/8.', expected_answer: '>', xp: 0, streak: 0 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '3/4 > 3/5.', expected_answer: '>', xp: 0, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, practice_focus: 'frac_compare_contrast', explanation: '3/5 > 4/8.', expected_answer: '>', xp: 0, streak: 2 } as never)

    const rf = render(<LearnStepper conceptId={fCid} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    fireEvent.click(await screen.findByRole('button', { name: '1/2 equals 1/4' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    fireEvent.click(await screen.findByRole('button', { name: '2/4 equals 2/8' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    fireEvent.click(await screen.findByRole('button', { name: '3/4 is greater than 3/5' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(fCid, 1, expect.objectContaining({ kp_ordinal: 1, focus: 'shortcut_contrast' }))
    })
    expect(sameNumCalls).toBe(2)
    fireEvent.click(await screen.findByRole('button', { name: '3/5 is greater than 4/8' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.clearLessonState).toHaveBeenCalledWith(fCid, expect.any(Number), 'finished')
    })
    rf.unmount()

    // 2. Remainder KP 2 (both directions): two misses on exact_fit (and separately extra_group) ->
    // one fresh repair yields to shortcut_contrast instead of finishing on four same-side items.
    const rCid = 'arith.div.interpret_remainder'
    const exact1 = { question: 'You have 45 cookies. Each bag holds 9 cookies. How many bags are needed to hold all of them?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }
    const exact2 = { question: 'You have 72 marbles. Each jar holds 8 marbles. How many jars are needed to hold all of them?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }
    const extra1 = { question: 'You have 82 muffins. Each tray holds 6 muffins. How many trays are needed to hold all of them?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }
    const extra2 = { question: 'You have 95 muffins. Each tray holds 4 muffins. How many trays are needed to hold all of them?', answer_hint: 'Enter a whole number.', answer_input_mode: 'numeric' }
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: rCid, eligible: true, ready: true, weak: [], missing: [] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Full' }, { ordinal: 2, label: 'Needed' }] } as never)
    for (const dir of [
      { role: 'exact_fit', pending: exact2, ans1: '9', contrast: extra1, ans2: '14' },
      { role: 'extra_group', pending: extra2, ans1: '24', contrast: exact1, ans2: '5' },
    ]) {
      vi.mocked(api.getLessonPractice).mockClear()
      vi.mocked(api.clearLessonState).mockClear()
      vi.mocked(api.getLessonState).mockResolvedValue({
        authoritative: true, clientSeq: 5,
        state: { concept_id: rCid, kp_index: 1, consecutive: 0, answered: 2, correct: 0, section_misses: 2, retry_focus: dir.role, client_seq: 5, pending_question: dir.pending },
      } as never)
      vi.mocked(api.getLessonPractice).mockImplementation(async (_c, _n, opts) => ({
        questions: [opts?.focus === 'shortcut_contrast' ? dir.contrast : dir.pending],
      }) as never)
      vi.mocked(api.submitStudyAnswer)
        .mockResolvedValueOnce({ correct: true, practice_focus: dir.role, explanation: 'Good.', expected_answer: dir.ans1, xp: 0, streak: 1 } as never)
        .mockResolvedValueOnce({ correct: true, explanation: 'Good.', expected_answer: dir.ans2, xp: 0, streak: 2 } as never)
      const rr = render(<LearnStepper conceptId={rCid} />)
      typeAnswer(await findAnswerField(), dir.ans1)
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => {
        expect(api.getLessonPractice).toHaveBeenCalledWith(rCid, 1, expect.objectContaining({ kp_ordinal: 2, focus: 'shortcut_contrast' }))
      })
      typeAnswer(await findAnswerField(), dir.ans2)
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => {
        expect(api.clearLessonState).toHaveBeenCalledWith(rCid, expect.any(Number), 'finished')
      })
      rr.unmount()
    }

    // 3. Overlapping positive control: 2 misses on frac_compare_contrast STILL confirms frac_compare_contrast.
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: fCid, eligible: true, ready: true, weak: [], missing: [] })
    vi.mocked(api.getLessonKPs).mockResolvedValue({ kps: [{ ordinal: 1, label: 'Compare fractions' }] } as never)
    vi.mocked(api.getLessonPractice).mockClear()
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 6,
      state: { concept_id: fCid, kp_index: 0, consecutive: 0, answered: 2, correct: 0, section_misses: 2, retry_focus: 'frac_compare_contrast', client_seq: 6, pending_question: fContra },
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [fContra] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: true, practice_focus: 'frac_compare_contrast', explanation: '3/5 > 4/8.', expected_answer: '>', xp: 0, streak: 1,
    } as never)
    const ro = render(<LearnStepper conceptId={fCid} />)
    fireEvent.click(await screen.findByRole('button', { name: '3/5 is greater than 4/8' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(api.getLessonPractice).toHaveBeenCalledWith(fCid, 1, expect.objectContaining({ kp_ordinal: 1, focus: 'frac_compare_contrast' }))
    })
    ro.unmount()
  })
})
