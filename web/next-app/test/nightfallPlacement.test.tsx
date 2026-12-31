import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent, waitFor } from '@testing-library/react'
import OnboardPage from '../app/onboard/page'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

const push = vi.fn()
const replace = vi.fn()

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push, replace }),
}))

vi.mock('next/link', () => ({
  default: ({ children, href, ...rest }: { children: React.ReactNode; href: string }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    startGoalDiagnostic: vi.fn(),
    startGoalDiagnosticName: vi.fn(),
    submitGoalAnswer: vi.fn(),
    resumeGoalDiagnostic: vi.fn(),
    skipGoalQuestion: vi.fn(),
    retryGoalQuestion: vi.fn(),
    getGoalPlan: vi.fn(),
  }
})

vi.mock('../lib/auth', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...mod,
    getToken: vi.fn(),
    ensureGuestToken: vi.fn(),
    getGuestId: vi.fn(),
    getUserInfo: vi.fn(),
    setUserInfo: vi.fn(),
  }
})

vi.mock('../hooks/useTheme', () => ({ useTheme: () => ({ mounted: true }) }))
vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => null }))
vi.mock('../components/Loading', () => ({ default: () => <div>Loading</div> }))
vi.mock('../components/KatexContent', () => ({
  default: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}))
vi.mock('../components/DiagnosticResults', () => ({ default: () => <div>generic plan body</div> }))

const origGrade4Env = process.env.MATHUA_GRADE4

beforeEach(() => {
  vi.resetAllMocks()
  push.mockReset()
  replace.mockReset()
  sessionStorage.clear()
  localStorage.clear()
  process.env.MATHUA_GRADE4 = '1'
  vi.mocked(auth.getToken).mockReturnValue(null)
  vi.mocked(auth.getUserInfo).mockReturnValue(null)
  vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-1')
  vi.mocked(auth.ensureGuestToken).mockResolvedValue('guest-jwt-token')
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})

afterEach(() => {
  vi.restoreAllMocks()
  if (origGrade4Env === undefined) {
    delete process.env.MATHUA_GRADE4
  } else {
    process.env.MATHUA_GRADE4 = origGrade4Env
  }
})

describe('Nightfall Grade 4 starting check on /onboard', () => {
  it.each(['retry', 'next', 'advanced'])('keeps the pending retry choice through pause and reload (%s)', async action => {
    const first = {
      session_id: 'choice', concept_id: 'arith.add.single', question: '4 + 5 = ?',
      grading_type: 'numeric', work_id: 'single.1.false', done: false,
    }
    const next = { ...first, question: '8 + 7 = ?', work_id: 'single.2.false', progress: { answered: 1, probe_budget: 20 } }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(first as never)
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
      ...next, correct: false, feedback: 'Not quite.', retry_available: true,
    } as never)
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce(
      (action === 'advanced' ? { ...next, work_id: 'single.3.false' } : next) as never)
    vi.mocked(api.retryGoalQuestion).mockResolvedValueOnce({ ...first, work_id: 'single.1.true' } as never)
    const page = render(<OnboardPage />)
    const click = async (name: string) => fireEvent.click(await screen.findByRole('button', { name }))
    await click('Begin')
    typeAnswer(await findAnswerField(), '8')
    await click('Check answer')
    await screen.findByText('Not quite.')
    await click('Pause check')
    page.unmount()
    render(<OnboardPage />)
    await click('Resume')
    if (action !== 'advanced') {
      await screen.findByText('Not quite.')
      expect(screen.queryByText(next.question)).toBeNull()
      await click(action === 'retry' ? 'Let me try again' : 'Next →')
    }
    await screen.findByText(action === 'retry' ? first.question : next.question)
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)
    expect(api.retryGoalQuestion).toHaveBeenCalledTimes(action === 'retry' ? 1 : 0)
    expect(screen.queryByText('Not quite.')).toBeNull()
    expect(localStorage.getItem('mathua_family_placement:guest-fam-1')).not.toContain('retryOffer')
  })

  it.each([
    ['Skip broken question', 409], ['Let me try again', 409], ['Check answer', 409],
    ['Skip broken question', 404], ['Let me try again', 404], ['Check answer', 404],
  ] as const)('recovers the current task after %s committed but the reply was lost (%i)', async (action, status) => {
    const first = {
      session_id: 'committed', concept_id: 'arith.add.single', question: '4 + 5 = ?',
      grading_type: 'numeric', work_id: 'probe-1', done: false,
    }
    const next = { ...first, question: '8 + 7 = ?', work_id: 'probe-2' }
    const lost = new TypeError('Failed to fetch')
    const stale = Object.assign(new Error('Reopen the current question.'), { status })
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(first as never)
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce(next as never)
    if (action === 'Let me try again') {
      vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
        ...next, correct: false, feedback: 'Look again', retry_available: true,
      } as never)
      vi.mocked(api.retryGoalQuestion).mockRejectedValueOnce(lost).mockRejectedValueOnce(stale)
    } else if (action === 'Skip broken question') {
      vi.mocked(api.skipGoalQuestion).mockRejectedValueOnce(lost).mockRejectedValueOnce(stale)
    } else {
      vi.mocked(api.submitGoalAnswer).mockRejectedValueOnce(lost).mockRejectedValueOnce(stale)
    }
    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    await screen.findByText(first.question)
    typeAnswer(await findAnswerField(), '2')
    if (action === 'Let me try again') fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    fireEvent.click(await screen.findByRole('button', { name: action }))
    fireEvent.click(await screen.findByRole('button', { name: 'Retry' }))
    if (status === 409) {
      await screen.findByText(next.question)
      expect(api.resumeGoalDiagnostic).toHaveBeenCalledExactlyOnceWith('committed')
      expect(await findAnswerField()).toHaveValue('')
    } else {
      expect(await screen.findByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
      expect(api.resumeGoalDiagnostic).not.toHaveBeenCalled()
    }
    expect(screen.queryByText(/restart check/i)).toBeNull()
    expect(screen.queryByRole('alert')).toBeNull()
    expect(api.startGoalDiagnostic).toHaveBeenCalledTimes(1)
    expect(api.skipGoalQuestion).toHaveBeenCalledTimes(action === 'Skip broken question' ? 2 : 0)
    expect(api.retryGoalQuestion).toHaveBeenCalledTimes(action === 'Let me try again' ? 2 : 0)
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(action === 'Check answer' ? 2 : action === 'Let me try again' ? 1 : 0)
  })

  it.each(['Check answer', "I don't know", 'Skip broken question', 'Let me try again'])(
    'retries only the original action after losing the local service during %s',
    async action => {
      const first = {
        session_id: 'offline', concept_id: 'arith.add.single', question: '4 + 5 = ?',
        grading_type: 'numeric', work_id: 'probe-1', done: false,
      }
      const next = { ...first, question: '7 + 3 = ?', work_id: 'probe-2', correct: true, feedback: 'Correct!' }
      vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(first as never)
      const failure = new TypeError('Failed to fetch')
      if (action === 'Let me try again') {
        vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
          ...next, correct: false, feedback: 'Look again', retry_available: true,
        } as never)
        vi.mocked(api.retryGoalQuestion).mockRejectedValueOnce(failure).mockResolvedValueOnce(next as never)
      } else if (action === 'Skip broken question') {
        vi.mocked(api.skipGoalQuestion).mockRejectedValueOnce(failure).mockResolvedValueOnce(next as never)
      } else {
        vi.mocked(api.submitGoalAnswer).mockRejectedValueOnce(failure).mockResolvedValueOnce(next as never)
      }

      render(<OnboardPage />)
      fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
      await screen.findByText(first.question)
      typeAnswer(await findAnswerField(), '9')
      if (action === 'Let me try again') {
        fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      }
      fireEvent.click(await screen.findByRole('button', { name: action }))
      expect(await screen.findByRole('alert')).toHaveTextContent(/keep this page open/i)
      expect(screen.queryByText('Failed to fetch')).toBeNull()
      expect(screen.queryByRole('button', { name: 'Restart check' })).toBeNull()
      expect(screen.queryByRole('button', { name: 'Skip broken question' })).toBeNull()
      expect(screen.queryByRole('button', { name: 'Check answer' })).toBeNull()
      if (action !== 'Let me try again') expect(await findAnswerField()).toBeDisabled()
      fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
      await screen.findByText(action === 'Check answer' ? 'Correct!' : next.question)
      expect(screen.queryByRole('alert')).toBeNull()
      if (action === 'Let me try again') {
        expect(api.retryGoalQuestion).toHaveBeenCalledTimes(2)
        expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)
      } else if (action === 'Skip broken question') {
        expect(api.skipGoalQuestion).toHaveBeenCalledTimes(2)
        expect(api.submitGoalAnswer).not.toHaveBeenCalled()
      } else {
        const calls = vi.mocked(api.submitGoalAnswer).mock.calls
        expect(calls).toHaveLength(2)
        expect(calls[0]).toEqual(calls[1])
        expect(calls[0][2]).toBe(action === 'Check answer' ? '9' : '')
        expect(calls[0][4]).toBe(action !== 'Check answer')
      }
    },
  )

  it('starts native arith.mult.double diagnostic after guest auth, supports answer, dontKnow, broken skip and natural finish to /learn', async () => {
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-diag-1',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '4 + 5 = ?',
      grading_type: 'numeric',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    })
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({
        correct: true,
        feedback: 'Correct!',
        done: false,
        concept_id: 'arith.mult.single',
        concept_name: 'Single-digit multiplication',
        question: '6 × 4 = ?',
        grading_type: 'numeric',
        progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
      })
      .mockResolvedValueOnce({
        correct: false,
        feedback: '',
        done: false,
        concept_id: 'arith.mult.tens',
        concept_name: 'Multiplying by tens',
        question: '6 × 20 = ?',
        grading_type: 'numeric',
        progress: { answered: 2, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
      })
    vi.mocked(api.skipGoalQuestion).mockResolvedValueOnce({
      done: true,
    } as never)
    vi.mocked(api.getGoalPlan).mockResolvedValueOnce({
      ready_to_learn: [],
      mastered: [],
      needs_work: [],
      total_concepts: 1,
    } as never)

    const { container } = render(<OnboardPage />)

    // Calm welcome with compact Observatory ridge, no domain grid, no shortcuts or login/name offers.
    expect(screen.getByRole('heading', { name: "Let's find a good place to start" })).toBeInTheDocument()
    expect(container.querySelector('[data-observatory="ridge"]')).toBeInTheDocument()
    expect(screen.getByText(/I don't know/)).toBeInTheDocument()
    expect(screen.queryByText(/Select everything/i)).toBeNull()
    expect(screen.queryByText(/Browse topics/i)).toBeNull()
    expect(screen.queryByText(/Sign in/i)).toBeNull()
    expect(screen.queryByLabelText(/Your name/i)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))

    expect(await screen.findByText('4 + 5 = ?')).toBeInTheDocument()
    expect(auth.ensureGuestToken).toHaveBeenCalledTimes(1)
    expect(api.startGoalDiagnostic).toHaveBeenCalledWith([
      'arith.mult.double',
      'arith.sub.zeros',
      'arith.round.thousands',
      'frac.ops.compare',
    ])
    expect(api.startGoalDiagnosticName).not.toHaveBeenCalled()

    // Observatory only on welcome; no method prompt, no concept-name heading, no score counter.
    expect(container.querySelector('[data-observatory="ridge"]')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Starting check' })).toBeInTheDocument()
    expect(screen.queryByText('Single-digit addition')).toBeNull()
    expect(screen.queryByLabelText(/How did you work it out/i)).toBeNull()
    expect(screen.queryByText(/0\/0 correct/i)).toBeNull()

    // First-answer submission and manual Next.
    typeAnswer(await findAnswerField(), '9')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    expect(api.submitGoalAnswer).toHaveBeenNthCalledWith(1, 'fam-diag-1', 'arith.add.single', '9', expect.any(Number), false)

    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('6 × 4 = ?')).toBeInTheDocument()

    // "I don't know" advances cleanly.
    fireEvent.click(screen.getByRole('button', { name: "I don't know" }))
    expect(await screen.findByText('6 × 20 = ?')).toBeInTheDocument()
    expect(api.submitGoalAnswer).toHaveBeenNthCalledWith(2, 'fam-diag-1', 'arith.mult.single', '', expect.any(Number), true)

    // Skip broken question uses native skipGoalQuestion and finishes to results -> /learn.
    fireEvent.click(screen.getByRole('button', { name: 'Skip broken question' }))
    expect(api.skipGoalQuestion).toHaveBeenCalledWith('fam-diag-1')

    expect(await screen.findByRole('heading', { name: "You're ready to start" }, { timeout: 3000 })).toBeInTheDocument()
    expect(api.getGoalPlan).toHaveBeenCalledWith('fam-diag-1')
    expect(screen.queryByText(/generic plan body/)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Continue to Learn' }))
    expect(push).toHaveBeenCalledWith('/learn')
  })

  it('shows a retry alert and never falls back to demo when guest auth or start fails', async () => {
    vi.mocked(auth.ensureGuestToken).mockResolvedValueOnce(null)
    render(<OnboardPage />)

    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/Could not connect to start your check/i)
    expect(api.startGoalDiagnostic).not.toHaveBeenCalled()
    expect(api.startGoalDiagnosticName).not.toHaveBeenCalled()
    expect(screen.queryByText(/What should we call you/i)).toBeNull()

    // Even a 401 from startGoalDiagnostic must show a retry, never name-entry demo.
    vi.mocked(auth.ensureGuestToken).mockResolvedValueOnce('guest-jwt-token')
    vi.mocked(api.startGoalDiagnostic).mockRejectedValueOnce(Object.assign(new Error('unauth'), { status: 401 }))
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/Could not start your check right now/i)
    expect(screen.queryByText(/What should we call you/i)).toBeNull()
    expect(api.startGoalDiagnosticName).not.toHaveBeenCalled()
  })

  it('opens the saved question directly from Home Resume without another click', async () => {
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify({ sid: 'paused-1', at: Date.now() }))
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({
      done: false, question: '3 + 6 = ?', concept_id: 'arith.add.single', grading_type: 'numeric',
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    } as never)
    const previousURL = window.location.href
    window.history.replaceState(null, '', '/onboard?resume=1')
    try {
      render(<OnboardPage />)
      expect(await screen.findByText('3 + 6 = ?')).toBeInTheDocument()
      expect(api.resumeGoalDiagnostic).toHaveBeenCalledTimes(1)
      expect(api.startGoalDiagnostic).not.toHaveBeenCalled()
    } finally {
      window.history.replaceState(null, '', previousURL)
    }
  })

  it('isolates stored placement by profile without storing tokens, auto-resumes on reload and preserves session on transient error', async () => {
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-sess-p1',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '2 + 7 = ?',
      grading_type: 'numeric',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    })

    const first = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('2 + 7 = ?')).toBeInTheDocument()

    // Verify stored placement is scoped to guest-fam-1 and contains no raw token.
    const storedRaw = localStorage.getItem('mathua_family_placement:guest-fam-1')
    expect(storedRaw).toContain('fam-sess-p1')
    expect(storedRaw).not.toContain('guest-jwt-token')
    expect(localStorage.getItem('mathua_diag_session_onboard')).toBeNull()

    // Pause back to welcome: shows Resume.
    fireEvent.click(screen.getByRole('button', { name: 'Pause check' }))
    expect(await screen.findByRole('button', { name: 'Resume' })).toBeInTheDocument()
    first.unmount()

    // A different profile must not see guest-fam-1's paused session.
    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-2')
    const secondProfile = render(<OnboardPage />)
    expect(screen.getByRole('button', { name: 'Begin' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Resume' })).toBeNull()
    expect(api.resumeGoalDiagnostic).not.toHaveBeenCalled()
    secondProfile.unmount()

    // Returning to guest-fam-1 with a transient 503 keeps Resume reachable instead of wiping storage.
    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-1')
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({ sid: 'fam-sess-p1', step: 'diagnostic', at: Date.now() }),
    )
    vi.mocked(api.resumeGoalDiagnostic)
      .mockRejectedValueOnce(Object.assign(new Error('offline'), { status: 503 }))
      .mockResolvedValueOnce({
        done: false,
        question: 'Resumed 3 + 6 = ?',
        concept_id: 'arith.add.single',
        concept_name: 'Single-digit addition',
        grading_type: 'numeric',
        progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
      } as never)

    render(<OnboardPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent(/service is unavailable/i)
    expect(screen.getByRole('button', { name: 'Resume' })).toBeInTheDocument()

    // Clicking Resume succeeds once service returns.
    fireEvent.click(screen.getByRole('button', { name: 'Resume' }))
    expect(await screen.findByText('Resumed 3 + 6 = ?')).toBeInTheDocument()
    expect(api.resumeGoalDiagnostic).toHaveBeenLastCalledWith('fam-sess-p1')
  })

  it('finishes a resumed done session via fetchPlan, retries after transient plan failure and never discards early', async () => {
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({ sid: 'fam-done-7', step: 'diagnostic', at: Date.now() }),
    )
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({
      done: true,
    } as never)
    vi.mocked(api.getGoalPlan)
      .mockRejectedValueOnce(Object.assign(new Error('temporary outage'), { status: 503 }))
      .mockResolvedValueOnce({
        ready_to_learn: [],
        mastered: [],
        needs_work: [],
        total_concepts: 1,
      } as never)

    render(<OnboardPage />)

    // Must not advise starting over or discard storage on transient plan failure.
    expect(await screen.findByRole('alert')).toHaveTextContent(/temporary outage/i)
    expect(api.getGoalPlan).toHaveBeenCalledWith('fam-done-7')
    expect(screen.queryByRole('button', { name: 'Begin' })).toBeNull()
    expect(localStorage.getItem('mathua_family_placement:guest-fam-1')).toContain('fam-done-7')

    // Retrying finishes the same session and clears storage.
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('heading', { name: "You're ready to start" })).toBeInTheDocument()
    expect(api.getGoalPlan).toHaveBeenCalledTimes(2)
    expect(api.getGoalPlan).toHaveBeenLastCalledWith('fam-done-7')
    expect(localStorage.getItem('mathua_family_placement:guest-fam-1')).toBeNull()
  })

  it('sends learner back to /learn on resume 404 instead of offering a fresh duplicate check', async () => {
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({ sid: 'fam-applied-404', step: 'diagnostic', at: Date.now() }),
    )
    vi.mocked(api.resumeGoalDiagnostic).mockRejectedValueOnce(
      Object.assign(new Error('not found'), { status: 404 }),
    )

    render(<OnboardPage />)

    const backLink = await screen.findByRole('link', { name: 'Back to Learn' })
    expect(backLink).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: 'Begin' })).toBeNull()
    expect(api.getGoalPlan).not.toHaveBeenCalled()
    expect(localStorage.getItem('mathua_family_placement:guest-fam-1')).toBeNull()
  })

  it('never fakes results when start returns done without a session, disallows plan before done on submit 404 and reports unsupported plan', async () => {
    // 1. Start returns done with no session_id: no fake results, no getGoalPlan call.
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: '',
      done: true,
    } as never)

    const first = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/No check session was returned/i)
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('heading', { name: "You're ready to start" })).toBeNull()
    expect(api.getGoalPlan).not.toHaveBeenCalled()
    first.unmount()

    // 2. Submit gets 404 before server ever said done: must NOT request getGoalPlan, routes to /learn.
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-mid-404',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '1 + 2 = ?',
      grading_type: 'numeric',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    })
    vi.mocked(api.submitGoalAnswer).mockRejectedValueOnce(
      Object.assign(new Error('gone'), { status: 404 }),
    )

    const second = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('1 + 2 = ?')).toBeInTheDocument()
    typeAnswer(await findAnswerField(), '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(api.getGoalPlan).not.toHaveBeenCalled()
    second.unmount()

    // 3. Server says done on resume, but getGoalPlan returns 501 unsupported -> reports honestly without faking results.
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({ sid: 'fam-unsup-501', step: 'diagnostic', at: Date.now() }),
    )
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({ done: true } as never)
    vi.mocked(api.getGoalPlan).mockRejectedValueOnce(
      Object.assign(new Error('not implemented'), { status: 501 }),
    )

    render(<OnboardPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent(/does not support finishing/i)
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('heading', { name: "You're ready to start" })).toBeNull()
  })

  it('matches the answer hint and quick symbol buttons for fraction comparison prompts in placement', async () => {
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-cmp-hint',
      concept_id: 'frac.ops.compare',
      concept_name: 'Compare fractions',
      question: 'Compare 3/8 and 2/5. Enter < or >.',
      grading_type: 'exact',
      done: false,
      progress: { answered: 0, estimated_total: 8, min_total: 4, max_total: 20, probe_budget: 20, done: false },
    })
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '4 + 5 = ?',
      grading_type: 'numeric',
      done: false,
      correct: true,
      feedback: 'Correct!',
      progress: { answered: 1, estimated_total: 8, min_total: 4, max_total: 20, probe_budget: 20, done: false },
    })

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('Compare 3/8 and 2/5. Enter < or >.')).toBeInTheDocument()
    expect(screen.queryByText('Enter one whole number.')).toBeNull()
    expect(screen.getByText('Tap < or > or type the symbol.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '<' }))
    expect(await findAnswerField()).toHaveValue('<')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('4 + 5 = ?')).toBeInTheDocument()
    expect(api.submitGoalAnswer).toHaveBeenCalledWith('fam-cmp-hint', 'frac.ops.compare', '<', expect.any(Number), false)
    expect(screen.getByText(/Answer with a number/i)).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Comparison symbols' })).toBeNull()
  })

  it('omits duplicate text input on multiple-choice Starting Check items and offers Read aloud', async () => {
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-mc-1',
      concept_id: 'arith.place.thousands',
      concept_name: 'Place value',
      question: 'Which number has 6 in the thousands place?\n\nA) 4,612\n\nB) 6,412\n\nC) 46,120\n\nD) 1,246',
      grading_type: 'multiple_choice',
      done: false,
      progress: { answered: 0, estimated_total: 8, min_total: 4, max_total: 20, probe_budget: 20, done: false },
    })
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
      done: true,
      correct: true,
      feedback: 'Correct!',
    } as never)
    vi.mocked(api.getGoalPlan).mockResolvedValueOnce({
      ready_to_learn: [],
      mastered: [],
      needs_work: [],
      total_concepts: 1,
    } as never)

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('Which number has 6 in the thousands place?')).toBeInTheDocument()
    expect(screen.queryByPlaceholderText('Your answer...')).toBeNull()
    expect(screen.queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    expect(screen.getByRole('button', { name: /Read aloud/i })).toBeInTheDocument()
    expect(screen.getByText('Tap an option, then select Check answer.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /B\s*6,412/i }))
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(api.submitGoalAnswer).toHaveBeenCalledWith('fam-mc-1', 'arith.place.thousands', 'B', expect.any(Number), false)
  })

  it('restores Q2 placement draft across pause, reload and immediate edit, submits once and never carries over to Q3', async () => {
    const q1 = {
      session_id: 'fam-draft-1',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '4 + 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-1',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    const q2 = {
      session_id: 'fam-draft-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: '22 × 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-2',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    const q3 = {
      session_id: 'fam-draft-1',
      concept_id: 'arith.sub.zeros',
      concept_name: 'Subtracting across zeros',
      question: '300 - 147 = ?',
      grading_type: 'numeric',
      work_id: 'probe-3',
      done: false,
      progress: { answered: 2, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q1 as never)
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({ ...q2, correct: true, feedback: 'Correct!' } as never)
      .mockResolvedValueOnce({ ...q3, correct: true, feedback: 'Correct!' } as never)
    vi.mocked(api.resumeGoalDiagnostic)
      .mockResolvedValueOnce(q2 as never)
      .mockResolvedValueOnce(q2 as never)

    const first = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    await screen.findByText('4 + 5 = ?')
    typeAnswer(await findAnswerField(), '9')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await screen.findByText('22 × 5 = ?')

    // Type 412 on Q2 without submitting, pause check and simulate full reload.
    typeAnswer(await findAnswerField(), '412')
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByRole('button', { name: 'Pause check' }))
    expect(await screen.findByRole('button', { name: 'Resume' })).toBeInTheDocument()
    first.unmount()

    const afterPauseReload = render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))
    await screen.findByText('22 × 5 = ?')
    expect(await findAnswerField()).toHaveValue('412')
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)

    // Immediate edit to 110 survives an unpaused reload without submitting early.
    typeAnswer(await findAnswerField(), '110')
    afterPauseReload.unmount()

    render(<OnboardPage />)
    await screen.findByText('22 × 5 = ?')
    expect(await findAnswerField()).toHaveValue('110')
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)

    // Submit once and advance: Q3 starts blank with no draft left in storage.
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(2)
    expect(api.submitGoalAnswer).toHaveBeenLastCalledWith(
      'fam-draft-1',
      'arith.mult.double',
      '110',
      expect.any(Number),
      false,
      'probe-2',
    )

    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    await screen.findByText('300 - 147 = ?')
    expect(await findAnswerField()).toHaveValue('')
    const stored = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(stored.draft).toBeUndefined()
  })

  it('honors intentional clear before pause and reload without resurrecting an old draft', async () => {
    const q2 = {
      session_id: 'fam-clear-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: '22 × 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-2',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q2 as never)
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce(q2 as never)

    const first = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    await screen.findByText('22 × 5 = ?')

    const field = await findAnswerField()
    typeAnswer(field, '412')
    typeAnswer(field, '')
    fireEvent.click(screen.getByRole('button', { name: 'Pause check' }))
    first.unmount()

    render(<OnboardPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Resume' }))
    await screen.findByText('22 × 5 = ?')
    expect(await findAnswerField()).toHaveValue('')
    expect(api.submitGoalAnswer).not.toHaveBeenCalled()
    expect(JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}').draft).toBeUndefined()
    expect(JSON.parse(sessionStorage.getItem('mathua_family_placement:guest-fam-1') || '{}').draft).toBeUndefined()
  })

  it('never restores a placement draft for another learner, work_id or question and clears on I dont know', async () => {
    const stalePayload = JSON.stringify({
      sid: 'fam-iso-1',
      step: 'diagnostic',
      at: Date.now(),
      draft: {
        question: '22 × 5 = ?',
        conceptId: 'arith.mult.double',
        workId: 'probe-2',
        answer: '412',
      },
    })
    localStorage.setItem('mathua_family_placement:guest-fam-1', stalePayload)
    sessionStorage.setItem('mathua_family_placement:guest-fam-1', stalePayload)

    // 1. Different learner never sees guest-fam-1's session or draft.
    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-2')
    const otherLearner = render(<OnboardPage />)
    expect(screen.getByRole('button', { name: 'Begin' })).toBeInTheDocument()
    expect(api.resumeGoalDiagnostic).not.toHaveBeenCalled()
    otherLearner.unmount()

    // 2. Same learner and session, same stem but new work_id -> does not restore stale draft.
    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-1')
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-iso-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: '22 × 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-2b',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    } as never)
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({
      session_id: 'fam-iso-1',
      concept_id: 'arith.sub.zeros',
      concept_name: 'Subtracting across zeros',
      question: '300 - 147 = ?',
      grading_type: 'numeric',
      work_id: 'probe-3',
      done: false,
      correct: false,
      feedback: '',
      progress: { answered: 2, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    } as never)

    render(<OnboardPage />)
    await screen.findByText('22 × 5 = ?')
    expect(await findAnswerField()).toHaveValue('')
    expect(JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}').draft).toBeUndefined()

    // 3. Typing a draft then clicking "I don't know" clears the draft and opens Q3 blank.
    typeAnswer(await findAnswerField(), '99')
    fireEvent.click(screen.getByRole('button', { name: "I don't know" }))
    await screen.findByText('300 - 147 = ?')
    expect(await findAnswerField()).toHaveValue('')
    expect(JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}').draft).toBeUndefined()
  })

  it('does not overwrite a newer same-learner placement session when an older tab types or pauses', async () => {
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce({
      session_id: 'fam-session-A',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: '22 × 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-A2',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    } as never)

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    await screen.findByText('22 × 5 = ?')

    // Simulate another tab for the same learner replacing storage with a newer session B and draft.
    const sessionB = {
      sid: 'fam-session-B',
      step: 'diagnostic',
      at: Date.now(),
      draft: {
        question: '300 - 147 = ?',
        conceptId: 'arith.sub.zeros',
        workId: 'probe-B1',
        answer: '153',
      },
    }
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(sessionB))
    window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_family_placement:guest-fam-1' }))

    // Typing, clearing and pausing in stale tab A must leave session B's sid, step and draft untouched.
    const field = await findAnswerField()
    typeAnswer(field, '412')
    typeAnswer(field, '')
    typeAnswer(field, '110')
    fireEvent.click(screen.getByRole('button', { name: 'Pause check' }))

    const stored = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(stored.sid).toBe('fam-session-B')
    expect(stored.step).toBe('diagnostic')
    expect(stored.draft).toEqual(sessionB.draft)
  })

  it.each([
    ['typed active A', '412', 'active'],
    ['blank active A', '', 'active'],
    ['done A', '412', 'done'],
    ['error 404 A', '412', 'error404'],
  ] as const)(
    'ignores a late resumeDiagnostic response (%s) after same-learner storage switches to session B',
    async (_label, draftAnswer, outcome) => {
      const pausedA: Record<string, unknown> = {
        sid: 'fam-late-A',
        step: '',
        at: Date.now(),
      }
      if (draftAnswer) {
        pausedA.draft = {
          question: '22 × 5 = ?',
          conceptId: 'arith.mult.double',
          workId: 'probe-A2',
          answer: draftAnswer,
        }
      }
      localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(pausedA))
      sessionStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(pausedA))

      let resolveResume!: (value: unknown) => void
      let rejectResume!: (reason: unknown) => void
      vi.mocked(api.resumeGoalDiagnostic).mockImplementationOnce(
        () => new Promise((resolve, reject) => {
          resolveResume = resolve
          rejectResume = reject
        }) as never,
      )

      render(<OnboardPage />)
      fireEvent.click(screen.getByRole('button', { name: 'Resume' }))
      await waitFor(() => expect(api.resumeGoalDiagnostic).toHaveBeenCalledWith('fam-late-A'))

      // Another tab for the same learner switches localStorage to newer session B with its own draft.
      const sessionB = {
        sid: 'fam-late-B',
        step: 'diagnostic',
        at: Date.now(),
        draft: {
          question: '300 - 147 = ?',
          conceptId: 'arith.sub.zeros',
          workId: 'probe-B1',
          answer: '153',
        },
      }
      localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(sessionB))
      window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_family_placement:guest-fam-1' }))

      if (outcome === 'error404') {
        rejectResume(Object.assign(new Error('not found'), { status: 404 }))
      } else {
        resolveResume(
          outcome === 'done'
            ? { done: true }
            : {
                session_id: 'fam-late-A',
                concept_id: 'arith.mult.double',
                concept_name: 'Multiply by a one-digit number',
                question: '22 × 5 = ?',
                grading_type: 'numeric',
                work_id: 'probe-A2',
                done: false,
                progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
              },
        )
      }

      // Loading settles back to welcome; stale A never renders, never fetches plan and never overwrites B.
      await waitFor(() => expect(screen.getByRole('button', { name: 'Resume' })).toBeEnabled())
      expect(screen.queryByText('22 × 5 = ?')).toBeNull()
      expect(screen.queryByText('Finishing your check')).toBeNull()
      expect(screen.queryByRole('link', { name: 'Back to Learn' })).toBeNull()
      expect(api.getGoalPlan).not.toHaveBeenCalledWith('fam-late-A')
      const stored = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
      expect(stored.sid).toBe('fam-late-B')
      expect(stored.step).toBe('diagnostic')
      expect(stored.draft).toEqual(sessionB.draft)
    },
  )

  it('ignores late fetchPlan responses after session switch and does not clobber a switched learner loading state', async () => {
    // 1. Same learner switches to session B while fetchPlan(A) is in flight: both success and 404 leave B untouched.
    const doneA = { sid: 'fam-plan-A', step: 'diagnostic', at: Date.now() }
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(doneA))
    sessionStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(doneA))
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({ done: true } as never)
    let resolvePlanA!: (value: unknown) => void
    vi.mocked(api.getGoalPlan).mockImplementationOnce(
      () => new Promise(resolve => { resolvePlanA = resolve }) as never,
    )

    const first = render(<OnboardPage />)
    await waitFor(() => expect(api.getGoalPlan).toHaveBeenCalledWith('fam-plan-A'))
    const sessionB = {
      sid: 'fam-plan-B',
      step: 'diagnostic',
      at: Date.now(),
      draft: { question: '300 - 147 = ?', conceptId: 'arith.sub.zeros', workId: 'probe-B1', answer: '153' },
    }
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(sessionB))
    window.dispatchEvent(new StorageEvent('storage', { key: 'mathua_family_placement:guest-fam-1' }))

    resolvePlanA({ ready_to_learn: [], mastered: [], needs_work: [], total_concepts: 1 })
    await Promise.resolve()
    await Promise.resolve()
    expect(screen.queryByRole('heading', { name: "You're ready to start" })).toBeNull()
    expect(JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')).toMatchObject({
      sid: 'fam-plan-B',
      draft: sessionB.draft,
    })
    first.unmount()

    // 2. Learner switches while fetchPlan(A) is in flight and learner 2 starts Begin -> late plan A must not re-enable Begin.
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(doneA))
    sessionStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(doneA))
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce({ done: true } as never)
    let rejectPlanA!: (reason: unknown) => void
    vi.mocked(api.getGoalPlan).mockImplementationOnce(
      () => new Promise((_resolve, reject) => { rejectPlanA = reject }) as never,
    )
    let resolveStartL2!: (value: unknown) => void
    vi.mocked(api.startGoalDiagnostic).mockImplementationOnce(
      () => new Promise(resolve => { resolveStartL2 = resolve }) as never,
    )

    render(<OnboardPage />)
    await waitFor(() => expect(api.getGoalPlan).toHaveBeenCalledWith('fam-plan-A'))

    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-2')
    window.dispatchEvent(new Event('auth-changed'))
    fireEvent.click(await screen.findByRole('button', { name: 'Begin' }))
    await waitFor(() => expect(api.startGoalDiagnostic).toHaveBeenCalledTimes(1))
    expect(screen.getByRole('button', { name: 'Starting…' })).toBeDisabled()

    rejectPlanA(Object.assign(new Error('not found'), { status: 404 }))
    await Promise.resolve()
    await Promise.resolve()
    expect(screen.getByRole('button', { name: 'Starting…' })).toBeDisabled()

    resolveStartL2({
      session_id: 'fam-l2-start',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '4 + 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-l2',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    })
    await screen.findByText('4 + 5 = ?')
  })

  it('ignores a late resumeDiagnostic response when the active learner changes mid-flight', async () => {
    const pausedA = {
      sid: 'fam-switch-A',
      step: '',
      at: Date.now(),
      draft: {
        question: '22 × 5 = ?',
        conceptId: 'arith.mult.double',
        workId: 'probe-A2',
        answer: '412',
      },
    }
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(pausedA))
    sessionStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify(pausedA))

    let resolveResume!: (value: unknown) => void
    vi.mocked(api.resumeGoalDiagnostic).mockImplementationOnce(
      () => new Promise(resolve => { resolveResume = resolve }) as never,
    )

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Resume' }))
    await waitFor(() => expect(api.resumeGoalDiagnostic).toHaveBeenCalledWith('fam-switch-A'))

    vi.mocked(auth.getGuestId).mockReturnValue('guest-fam-2')
    window.dispatchEvent(new Event('auth-changed'))
    expect(await screen.findByRole('button', { name: 'Begin' })).toBeInTheDocument()

    resolveResume({
      session_id: 'fam-switch-A',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: '22 × 5 = ?',
      grading_type: 'numeric',
      work_id: 'probe-A2',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    })

    await waitFor(() => expect(screen.getByRole('button', { name: 'Begin' })).toBeEnabled())
    expect(screen.queryByText('22 × 5 = ?')).toBeNull()
    expect(localStorage.getItem('mathua_family_placement:guest-fam-2')).toBeNull()
  })

  it('renders neutral fraction reference visuals in Starting Check and guides bare numerator without recording a miss', async () => {
    const q15 = {
      session_id: 'fam-eq-vis-1',
      concept_id: 'frac.basics.equivalent',
      concept_name: 'Equivalent fractions',
      question: 'A point sits at \\(\\frac{1}{2}\\) on a number line from 0 to 1. Write the fraction with denominator 8 that names the same point.',
      grading_type: 'exact',
      work_id: 'probe-15',
      done: false,
      progress: { answered: 14, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q19 = {
      session_id: 'fam-eq-vis-1',
      concept_id: 'frac.basics.equivalent',
      concept_name: 'Equivalent fractions',
      question: 'A strip has \\(\\frac{2}{3}\\) shaded. Write the same amount as a fraction with denominator 6.',
      grading_type: 'exact',
      work_id: 'probe-19',
      done: false,
      progress: { answered: 15, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q15 as never)
    vi.mocked(api.submitGoalAnswer).mockResolvedValueOnce({ ...q19, correct: true, feedback: 'Correct!' } as never)

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByTestId('fraction-equivalent-number-line')).toBeInTheDocument()

    // M2: bare numerator 4 and wrong bare numerator 3 get identical neutral guidance with zero submit calls.
    const field = await findAnswerField()
    typeAnswer(field, '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    const msg4 = (await screen.findByRole('status')).textContent
    expect(msg4).toContain('Write the full fraction with denominator 8. Fill in the top and bottom numbers. On one line, put / between them.')
    expect(api.submitGoalAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    const msg3 = (await screen.findByRole('status')).textContent
    expect(msg3).toBe(msg4)
    expect(api.submitGoalAnswer).not.toHaveBeenCalled()

    // Completing as 4/8 clears guidance and submits once.
    typeAnswer(field, '4/8')
    expect(screen.queryByText(/Write the full fraction/)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    expect(api.submitGoalAnswer).toHaveBeenCalledTimes(1)
    expect(api.submitGoalAnswer).toHaveBeenCalledWith(
      'fam-eq-vis-1',
      'frac.basics.equivalent',
      '4/8',
      expect.any(Number),
      false,
      'probe-15',
    )

    // Advance to Q19 strip prompt -> shows neutral reference strip without interactive sliders.
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByTestId('fraction-equivalent-reference-strip')).toBeInTheDocument()
    expect(screen.queryByRole('slider')).toBeNull()
  })

  it('EU-01/02/03/05: guides whole-number fractions neutrally, refreshes on 409 conflict, protects newer tab drafts and keeps retry on Question 2', async () => {
    const q1 = {
      session_id: 'fam-eu-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: 'What is 21 × 2?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.mult.double.1.false',
      done: false,
      progress: { answered: 1, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q2Retry = {
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: 'What is 21 × 2?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.mult.double.1.true',
      done: false,
      progress: { answered: 1, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q3 = {
      concept_id: 'arith.sub.zeros',
      concept_name: 'Subtracting across zeros',
      question: 'What is 80,027 minus 14,924?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.sub.zeros.1.false',
      done: false,
      progress: { answered: 2, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q4 = {
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: 'What is 25 × 8?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.mult.double.2.false',
      done: false,
      progress: { answered: 3, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }

    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q1 as never)
    vi.mocked(api.submitGoalAnswer)
      // 1) Genuine wrong answer on Q2 -> retry_available: true
      .mockResolvedValueOnce({ ...q3, correct: false, feedback: 'Not quite.', retry_available: true } as never)
      // 2) Correct answer on Q2 retry -> staged Q3
      .mockResolvedValueOnce({ ...q3, correct: true, feedback: 'Correct!', retry_available: false } as never)
      // 3) Conflicting duplicate-tab submit on Q3 -> HTTP 409 triggers resume
      .mockRejectedValueOnce(Object.assign(new Error('This question was already answered.'), { status: 409 }))
    vi.mocked(api.retryGoalQuestion).mockResolvedValueOnce(q2Retry as never)
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce(q4 as never)

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('What is 21 × 2?')).toBeInTheDocument()
    expect(screen.getByText('Answer with a whole number.')).toBeInTheDocument()
    expect(screen.getByText('Question 2 of up to 20')).toBeInTheDocument()

    // EU-01: 84/2 and 83/2 both get identical neutral guidance with zero submit calls.
    const field = await findAnswerField()
    typeAnswer(field, '84/2')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    const msgEq = (await screen.findByRole('status')).textContent
    expect(msgEq).toBe('Write your answer as one whole number, not a fraction.')
    expect(api.submitGoalAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '83/2')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect((await screen.findByRole('status')).textContent).toBe(msgEq)
    expect(api.submitGoalAnswer).not.toHaveBeenCalled()

    // EU-05: Genuine miss on Q2 -> Try again keeps Question 2 (never jumps to Question 3).
    typeAnswer(field, '43')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Not quite.')).toBeInTheDocument()
    expect(screen.getByText('Both tries will be saved for this question.')).toBeInTheDocument()
    expect(screen.getByText('Question 2 of up to 20')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Let me try again' }))
    expect(await screen.findByText('Question 2 of up to 20 · Try again')).toBeInTheDocument()
    expect(screen.queryByText('Question 3 of up to 20')).toBeNull()

    const retryField = await findAnswerField()
    typeAnswer(retryField, '42')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    expect(screen.getByText('Question 2 of up to 20')).toBeInTheDocument()

    // EU-03: Simulate another tab already advancing to Q4 and saving draft "20".
    // Stale Tab 2 clicking Next from graded Q2 must NOT erase Tab 1's Q4 draft!
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({
        sid: 'fam-eu-1',
        step: 'diagnostic',
        at: Date.now(),
        lastStepIndex: 3,
        draft: {
          question: q4.question,
          conceptId: q4.concept_id,
          workId: q4.work_id,
          stepIndex: 3,
          answer: '20',
        },
      }),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('What is 80,027 minus 14,924?')).toBeInTheDocument()
    const afterNext = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(afterNext.draft?.question).toBe(q4.question)
    expect(afterNext.draft?.answer).toBe('20')

    // EU-02: Conflicting submit on stale Q3 gets 409, refreshes to Q4, restores Tab 1's "20" draft,
    // shows neutral already-answered notice and never attaches a wrong verdict.
    const q3Field = await findAnswerField()
    typeAnswer(q3Field, '65103')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('What is 25 × 8?')).toBeInTheDocument()
    expect(await screen.findByRole('status')).toHaveTextContent(/already answered/i)
    const q4Field = await findAnswerField() as HTMLInputElement
    expect(q4Field.value).toBe('20')
    expect(screen.queryByText('Correct!')).toBeNull()

    // Intentional clear on active Q4 clears Q4's draft cleanly.
    typeAnswer(q4Field, '')
    const afterClear = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(afterClear.draft).toBeUndefined()
  })

  it('EU-03 edge guards: stale .true retry tab, same-stem older workId Next and delayed older resume never wipe newer tab drafts', async () => {
    const q2Retry = {
      session_id: 'fam-edge-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: 'What is 21 × 2?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.mult.double.1.true',
      done: false,
      progress: { answered: 1, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q3 = {
      concept_id: 'arith.sub.zeros',
      concept_name: 'Subtracting across zeros',
      question: 'What is 80,027 minus 14,924?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.sub.zeros.1.false',
      done: false,
      progress: { answered: 2, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }
    const q4Delayed = {
      concept_id: 'arith.mult.double',
      concept_name: 'Multiply by a one-digit number',
      question: 'What is 25 × 8?',
      grading_type: 'numeric',
      answer_hint: 'Answer with a whole number.',
      answer_input_mode: 'numeric',
      work_id: 'arith.mult.double.2.false',
      done: false,
      progress: { answered: 3, estimated_total: 20, min_total: 10, max_total: 20, probe_budget: 20, done: false },
    }

    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q2Retry as never)
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({ ...q3, correct: true, feedback: 'Correct!', retry_available: false } as never)
      .mockRejectedValueOnce(Object.assign(new Error('Already answered'), { status: 409 }))
    let resolveDelayedResume!: (value: unknown) => void
    vi.mocked(api.resumeGoalDiagnostic).mockImplementationOnce(
      () => new Promise(resolve => { resolveDelayedResume = resolve }) as never,
    )

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('What is 21 × 2?')).toBeInTheDocument()

    // 2a: Tab 1 already advanced to Q4 (stepIndex 3) and saved draft "20".
    // Stale Tab 2 on Q2 retry (.true, stepIndex 1) typing "4" must NOT overwrite Tab 1's Q4 draft!
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({
        sid: 'fam-edge-1',
        step: 'diagnostic',
        at: Date.now(),
        lastStepIndex: 3,
        draft: {
          question: q4Delayed.question,
          conceptId: q4Delayed.concept_id,
          workId: q4Delayed.work_id,
          stepIndex: 3,
          answer: '20',
        },
      }),
    )
    const field = await findAnswerField()
    typeAnswer(field, '42')
    const afterStaleRetryType = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(afterStaleRetryType.draft?.question).toBe(q4Delayed.question)
    expect(afterStaleRetryType.draft?.answer).toBe('20')

    // 2b: Submit Q2 retry on Tab 2 -> now Tab 2 sits on graded Q2 (work_id: arith.mult.double.1.true).
    // Another tab is now on a NEWER probe with the SAME stem ("What is 21 × 2?") and workId "arith.mult.double.2.false".
    // Clicking Next on Tab 2 must preserve that newer same-stem draft because workId differs!
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({
        sid: 'fam-edge-1',
        step: 'diagnostic',
        at: Date.now(),
        lastStepIndex: 3,
        draft: {
          question: 'What is 21 × 2?',
          conceptId: 'arith.mult.double',
          workId: 'arith.mult.double.2.false',
          stepIndex: 3,
          answer: '4',
        },
      }),
    )
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('What is 80,027 minus 14,924?')).toBeInTheDocument()
    const afterSameStemNext = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(afterSameStemNext.draft?.workId).toBe('arith.mult.double.2.false')
    expect(afterSameStemNext.draft?.answer).toBe('4')

    // 2c: Tab 2 gets 409 on Q3 and starts resumeDiagnostic (which will resolve with Q4, stepIndex 3).
    // While in flight, Tab 1 advances to Q5 (stepIndex 4) and saves draft "120".
    // Delayed Q4 resume arriving must NOT erase Tab 1's Q5 draft or regress lastStepIndex below 4!
    const q3Field = await findAnswerField()
    typeAnswer(q3Field, '65103')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(api.resumeGoalDiagnostic).toHaveBeenCalledWith('fam-edge-1'))

    localStorage.setItem(
      'mathua_family_placement:guest-fam-1',
      JSON.stringify({
        sid: 'fam-edge-1',
        step: 'diagnostic',
        at: Date.now(),
        lastStepIndex: 4,
        draft: {
          question: 'What is 30 × 4?',
          conceptId: 'arith.mult.double',
          workId: 'arith.mult.double.3.false',
          stepIndex: 4,
          answer: '120',
        },
      }),
    )
    resolveDelayedResume(q4Delayed)
    expect(await screen.findByText('What is 25 × 8?')).toBeInTheDocument()
    const afterDelayedResume = JSON.parse(localStorage.getItem('mathua_family_placement:guest-fam-1') || '{}')
    expect(afterDelayedResume.lastStepIndex).toBe(4)
    expect(afterDelayedResume.draft?.question).toBe('What is 30 × 4?')
    expect(afterDelayedResume.draft?.answer).toBe('120')
  })

  it('moves focus to the active question card on choice items across typed-to-choice Next, Pause/Resume and reload', async () => {
    const typedQ1 = {
      session_id: 'fam-focus-1',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '4 + 5 = ?',
      grading_type: 'numeric',
      work_id: 'arith.add.single.0.false',
      done: false,
      progress: { answered: 0, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    const choiceQ1 = {
      session_id: 'fam-focus-1',
      concept_id: 'arith.compare.whole',
      concept_name: 'Compare whole numbers',
      question: 'Compare 985 and 1,024.\n\nA) less than (<)\n\nB) greater than (>)\n\nC) equal to (=)',
      grading_type: 'multiple_choice',
      work_id: 'arith.compare.whole.1.false',
      done: false,
      progress: { answered: 1, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    const choiceQ2 = {
      session_id: 'fam-focus-1',
      concept_id: 'frac.ops.benchmark',
      concept_name: 'Benchmark fractions',
      question: 'Compare 5/8 to 1/2.\n\nA) Greater than 1/2 (>)\n\nB) Less than 1/2 (<)\n\nC) Equal to 1/2 (=)',
      grading_type: 'multiple_choice',
      work_id: 'frac.ops.benchmark.2.false',
      done: false,
      progress: { answered: 2, estimated_total: 6, min_total: 4, max_total: 10, probe_budget: 10, done: false },
    }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(typedQ1 as never)
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({
        ...choiceQ1,
        correct: true,
        feedback: 'Correct!',
      } as never)
      .mockResolvedValueOnce({
        ...choiceQ2,
        correct: true,
        feedback: 'Correct!',
      } as never)
    vi.mocked(api.resumeGoalDiagnostic).mockResolvedValueOnce(choiceQ2 as never)

    const { container, unmount } = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText('4 + 5 = ?')).toBeInTheDocument()

    // Answer the typed numeric question, then advance to a choice question:
    // MathAnswerInput unmounts and focus must move to the choice question card, not document.body.
    typeAnswer(await findAnswerField(), '9')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(/Compare 985 and 1,024/)).toBeInTheDocument()

    await waitFor(() => {
      expect(document.activeElement).not.toBe(document.body)
      expect(container.querySelector('[tabindex="-1"]')).toBe(document.activeElement)
    })
    expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull()

    // Select A, check, advance to choiceQ2 -> focus returns to the active question card.
    fireEvent.click(screen.getByRole('button', { name: /less than/i }))
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByText('Correct!')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(/Compare 5\/8 to 1\/2/)).toBeInTheDocument()
    await waitFor(() => {
      expect(container.querySelector('[tabindex="-1"]')).toBe(document.activeElement)
    })

    // Pause check, reload via resume=1 -> focus returns directly to the active question card with zero extra submissions.
    fireEvent.click(screen.getByRole('button', { name: 'Pause check' }))
    unmount()
    const previousURL = window.location.href
    window.history.replaceState(null, '', '/onboard?resume=1')
    try {
      const resumed = render(<OnboardPage />)
      expect(await screen.findByText(/Compare 5\/8 to 1\/2/)).toBeInTheDocument()
      await waitFor(() => {
        expect(resumed.container.querySelector('[tabindex="-1"]')).toBe(document.activeElement)
      })
      expect(api.submitGoalAnswer).toHaveBeenCalledTimes(2)
    } finally {
      window.history.replaceState(null, '', previousURL)
    }
  })

  it('shows completed-check notice and Learn link when stale /onboard?resume=1 returns 409 while preserving outage retry', async () => {
    const conflict = Object.assign(new Error('Return home to find your next task.'), { status: 409 })
    vi.mocked(api.startGoalDiagnostic).mockRejectedValueOnce(conflict)
    const previousURL = window.location.href
    window.history.replaceState(null, '', '/onboard?resume=1')
    try {
      const stale = render(<OnboardPage />)
      expect(await screen.findByText(/already complete/i)).toBeInTheDocument()
      expect(api.startGoalDiagnostic).toHaveBeenCalledWith(expect.any(Array), { resumeOnly: true })
      const learnLink = screen.getByRole('link', { name: 'Back to Learn' })
      expect(learnLink).toHaveAttribute('href', '/learn')
      expect(screen.queryByRole('button', { name: 'Begin' })).toBeNull()
      stale.unmount()

      // Brand-new learner on /onboard?resume=1 with 404 stays on Begin with no error or silent start.
      const notFound = Object.assign(new Error('No saved starting check to resume.'), { status: 404 })
      vi.mocked(api.startGoalDiagnostic).mockRejectedValueOnce(notFound)
      const fresh = render(<OnboardPage />)
      expect(await screen.findByRole('button', { name: 'Begin' })).toBeInTheDocument()
      expect(screen.queryByRole('alert')).toBeNull()
      expect(screen.queryByText(/already complete/i)).toBeNull()
      fresh.unmount()
    } finally {
      window.history.replaceState(null, '', previousURL)
    }

    // Clicking Begin on /onboard after completion clears any stale local session entry and exits cleanly without a retry loop.
    localStorage.setItem('mathua_family_placement:guest-fam-1', JSON.stringify({ step: 'welcome', at: Date.now() }))
    vi.mocked(api.startGoalDiagnostic).mockRejectedValueOnce(conflict)
    const direct = render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByText(/already complete/i)).toBeInTheDocument()
    expect(localStorage.getItem('mathua_family_placement:guest-fam-1')).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: 'Begin' })).toBeNull()
    direct.unmount()

    // Negative control: 503 outage keeps retryable Begin and outage copy.
    vi.mocked(api.startGoalDiagnostic).mockRejectedValueOnce(Object.assign(new Error('service unavailable'), { status: 503 }))
    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/Could not start your check right now/i)
    expect(screen.getByRole('button', { name: 'Begin' })).toBeInTheDocument()
  })

  it('excludes hidden-tab time and transport retry delay from Starting Check elapsed while preserving visible slow timing', async () => {
    let now = 1_000_000
    vi.spyOn(Date, 'now').mockImplementation(() => now)
    let visState: DocumentVisibilityState = 'visible'
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visState)

    const q1 = {
      session_id: 'time-sess', concept_id: 'arith.add.single', question: '4 + 5 = ?',
      grading_type: 'numeric', work_id: 't-1', done: false,
    }
    const q2 = { ...q1, question: '6 + 7 = ?', work_id: 't-2', progress: { answered: 1, probe_budget: 20 } }
    const q3 = { ...q1, question: '8 + 3 = ?', work_id: 't-3', progress: { answered: 2, probe_budget: 20 } }
    vi.mocked(api.startGoalDiagnostic).mockResolvedValueOnce(q1 as never)
    vi.mocked(api.submitGoalAnswer)
      .mockResolvedValueOnce({ ...q2, correct: true, feedback: 'Correct!' } as never)
      .mockRejectedValueOnce(new TypeError('Failed to fetch'))
      .mockResolvedValueOnce({ ...q3, correct: true, feedback: 'Correct!' } as never)
      .mockResolvedValueOnce({ ...q3, done: true, correct: true, feedback: 'Correct!' } as never)
    vi.mocked(api.getGoalPlan).mockResolvedValueOnce({ session_id: 'time-sess', concepts: [] } as never)

    render(<OnboardPage />)
    fireEvent.click(screen.getByRole('button', { name: 'Begin' }))
    await screen.findByText('4 + 5 = ?')

    // 2s active, 120s hidden tab, 2s active -> elapsed must be ~4s, not 124s.
    now += 2000
    visState = 'hidden'
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    now += 120_000
    visState = 'visible'
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    now += 2000
    typeAnswer(await findAnswerField(), '9')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await screen.findByText('Correct!')
    expect(vi.mocked(api.submitGoalAnswer).mock.calls[0]?.[3]).toBeCloseTo(4, 1)

    // Advance to q2: 6s active then transport failure; Retry after 60s keeps original 6s elapsed.
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    await screen.findByText('6 + 7 = ?')
    now += 6000
    typeAnswer(await findAnswerField(), '13')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    const retryBtn = await screen.findByRole('button', { name: 'Retry' })
    now += 60_000
    fireEvent.click(retryBtn)
    await screen.findByText('Correct!')
    expect(vi.mocked(api.submitGoalAnswer).mock.calls[1]?.[3]).toBeCloseTo(6, 1)
    expect(vi.mocked(api.submitGoalAnswer).mock.calls[2]?.[3]).toBeCloseTo(6, 1)

    // Visible slow control (no tab hide): 15s visible reports 15s accurately.
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    await screen.findByText('8 + 3 = ?')
    now += 15_000
    typeAnswer(await findAnswerField(), '11')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    await waitFor(() => expect(api.submitGoalAnswer).toHaveBeenCalledTimes(4))
    expect(vi.mocked(api.submitGoalAnswer).mock.calls[3]?.[3]).toBeCloseTo(15, 1)
  })

  it('keeps generic Mathua onboard unchanged when MATHUA_GRADE4 is not 1', async () => {
    process.env.MATHUA_GRADE4 = '0'
    render(<OnboardPage />)
    await waitFor(() => expect(screen.getByRole('button', { name: /Start diagnostic test/ })).toBeInTheDocument())
    expect(screen.getByText('Select everything')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: "Let's find a good place to start" })).toBeNull()
  })
})
