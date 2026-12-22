import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import OnboardPage from '../app/onboard/page'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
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
    expect(screen.getByRole('button', { name: /Read aloud/i })).toBeInTheDocument()
    expect(screen.getByText('Tap an option, then select Check answer.')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /B\s*6,412/i }))
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(api.submitGoalAnswer).toHaveBeenCalledWith('fam-mc-1', 'arith.place.thousands', 'B', expect.any(Number), false)
  })

  it('keeps generic Mathua onboard unchanged when MATHUA_GRADE4 is not 1', async () => {
    process.env.MATHUA_GRADE4 = '0'
    render(<OnboardPage />)
    await waitFor(() => expect(screen.getByRole('button', { name: /Start diagnostic test/ })).toBeInTheDocument())
    expect(screen.getByText('Select everything')).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: "Let's find a good place to start" })).toBeNull()
  })
})
