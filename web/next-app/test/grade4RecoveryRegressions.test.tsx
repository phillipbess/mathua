import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import PrerequisitePanel from '../components/PrerequisitePanel'
import LearnStepper from '../components/LearnStepper'
import OnboardPage from '../app/onboard/page'
import ParentPage from '../app/family/page'
import { incompleteAnswerGuidance } from '../lib/answerFormat'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { typeAnswer } from './helpers/answerInput'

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
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    getLessonState: vi.fn(),
    saveLessonState: vi.fn(),
    clearLessonState: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getNext: vi.fn(),
    getProgress: vi.fn(),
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
    expect(learnLink.getAttribute('href')).toBe(
      '/learn?concept=arith.add.triple&return=%2Flearn%3Fconcept%3Darith.add.four_digit',
    )

    rerender(<PrerequisitePanel prerequisites={prereqs} returnStack={stack} />)
    const studyLink = screen.getByRole('link', { name: 'Study →' })
    expect(studyLink.getAttribute('href')).toBe(
      '/study?concept=arith.add.triple&return=%2Flearn%3Fconcept%3Darith.add.four_digit',
    )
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

  it('shows a clear Back to Four-digit addition return link in family mode when opened with returnStack', async () => {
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
    const back = await screen.findByRole('link', { name: /Back to Four-digit addition/i })
    expect(back.getAttribute('href')).toBe('/learn?concept=arith.add.four_digit')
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
    const nextInput = screen.getByLabelText('Your answer')
    expect(document.activeElement).not.toBe(nextInput)
    expect(scrollIntoViewMock).toHaveBeenCalledWith(expect.objectContaining({ block: 'start' }))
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
          recent_topic: 'Four-digit addition',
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
