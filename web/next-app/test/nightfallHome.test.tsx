import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ParentPage from '../app/family/page'
import FamilyEntry from '../components/nightfall/FamilyEntry'
import { getNext, login } from '../lib/api'
import { authedFetch } from '../lib/auth'
import { recordAccomplishment } from '../lib/nightfallStudyBlock'

vi.mock('next/navigation', () => ({ usePathname: () => '/family', notFound: () => { throw new Error('No family page') } }))
vi.mock('../lib/api', async importOriginal => ({
  ...await importOriginal<typeof import('../lib/api')>(), getNext: vi.fn(), login: vi.fn(),
}))
vi.mock('../lib/auth', async importOriginal => ({
  ...await importOriginal<typeof import('../lib/auth')>(), authedFetch: vi.fn(),
}))

const next = vi.mocked(getNext)
const request = vi.mocked(authedFetch)
const primary = {
  id: 'arith.add.four_digit', conceptId: 'arith.add.four_digit', kind: 'learn' as const, conceptTitle: 'Four-digit addition',
  reason: 'new' as const, priority: 1, action: { type: 'learn' as const, href: '/learn?concept=arith.add.four_digit' },
  detail: '', badge: '', cta: '',
}
const queue = { primary, generatedAt: '', alternatives: [primary] }

beforeEach(() => {
  vi.stubEnv('MATHUA_GRADE4', '1')
  localStorage.setItem('mathua_guest_id', 'local_learner')
  localStorage.setItem('mathua_guest_token', 'local_bearer')
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.resetAllMocks()
  vi.unstubAllEnvs()
  localStorage.clear()
  delete document.documentElement.dataset.nightfallQuiet
})

describe('Nightfall home', () => {
  function show() { return render(<FamilyEntry ready offline={false} reconnect={() => {}} />) }
  it('waits for identity, then shows only the actual recommendation', async () => {
    next.mockResolvedValue(queue)
    const page = render(<FamilyEntry ready={false} offline={false} reconnect={() => {}} />)
    expect(next).not.toHaveBeenCalled()
    page.rerender(<FamilyEntry ready offline={false} reconnect={() => {}} />)
    expect(await screen.findByRole('link')).toHaveAttribute('href', primary.action.href)
    expect(screen.getByRole('heading')).toHaveTextContent(primary.conceptTitle)
    expect(screen.getByText(/Open Sky to browse lessons/)).toBeVisible()
    expect(next).toHaveBeenCalledTimes(1)
  })
  it('refreshes the assignment after another tab finishes a lesson', async () => {
    next.mockResolvedValueOnce(queue).mockResolvedValue({ ...queue, primary: { ...primary, conceptTitle: 'Missing addends' } })
    show()
    await screen.findByText(primary.conceptTitle)
    fireEvent(window, new StorageEvent('storage', { key: 'mathua_nightfall_last_done:local_learner' }))
    expect(await screen.findByText('Missing addends')).toBeVisible()
  })
  it('resumes a saved wall without naming the following topic', async () => {
    next.mockResolvedValue({ ...queue, family: { resume: 'practice', href: '/learn?concept=arith.mult.double' } })
    show()
    expect(await screen.findByRole('link', { name: 'Resume' })).toHaveAttribute('href', '/learn?concept=arith.mult.double')
    expect(screen.queryByText('Four-digit addition')).toBeNull()
  })
  it.each(['paused', 'graph'])('does not offer alternatives on a %s decision', async id => {
    next.mockResolvedValue({ ...queue, primary: { ...primary, id } })
    show()
    await screen.findByRole('heading')
    expect(screen.queryByRole('link')).toBeNull()
    expect(screen.queryByText(/all learned|mastered/i)).toBeNull()
  })
  it('refreshes a visible home when a parent changes the pause in another window', async () => {
    next.mockResolvedValueOnce({ ...queue, primary: { ...primary, id: 'paused' } }).mockResolvedValueOnce(queue)
    show()
    await screen.findByText('Lessons are paused')
    expect(screen.getByRole('button', { name: 'Check again' })).toBeTruthy()
    fireEvent(window, new StorageEvent('storage', { key: 'mathua_family_pause_change' }))
    expect(await screen.findByRole('link')).toHaveAttribute('href', primary.action.href)
  })
  it('retries a broken recommendation without claiming completion', async () => {
    next.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(queue)
    show()
    const retry = await screen.findByRole('button', { name: 'Try again' })
    expect(screen.queryByText(/all learned|nothing due/i)).toBeNull()
    fireEvent.click(retry)
    expect(await screen.findByRole('link')).toHaveAttribute('href', primary.action.href)
  })
  it('blocks a foreign destination', async () => {
    next.mockResolvedValue({ ...queue, primary: { ...primary, action: { type: 'learn', href: '//example.invalid/learn' } } })
    show()
    await screen.findByRole('button', { name: 'Try again' })
    expect(screen.queryByRole('link')).toBeNull()
  })
  it('offers one fresh lantern check on followup without naming a different primary topic or promising counts', async () => {
    next.mockResolvedValue({
      ...queue,
      family: { resume: 'followup', href: '/goals?quiz=1&lesson=lantern', lit: true },
    })
    show()
    const links = await screen.findAllByRole('link')
    expect(links).toHaveLength(1)
    expect(links[0]).toHaveAccessibleName('Start fresh check')
    expect(links[0]).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(screen.getByRole('heading')).toHaveTextContent('Try a fresh lantern check')
    expect(screen.getByText(/Now try it on your own with new numbers/i)).toBeInTheDocument()
    expect(screen.queryByText('Four-digit addition')).toBeNull()
    expect(screen.queryByRole('link', { name: 'Resume' })).toBeNull()
    expect(screen.queryByText(/mastered|passed|all learned|\d+\s*(?:question|problem|item)/i)).toBeNull()
  })
  it('distinguishes follow-up skills with verified prior progress and keeps Sky fireflies out of continuity', async () => {
    localStorage.setItem('mathua_guest_id', 'guest-followup-1')
    const yesterday = new Date()
    yesterday.setDate(yesterday.getDate() - 1)
    recordAccomplishment('lesson_done', 'Rounding to thousands', yesterday.getTime(), 'guest-followup-1')

    // 1. Reasoning follow-up after verified calculation success.
    next.mockResolvedValueOnce({
      ...queue,
      family: {
        resume: 'followup',
        href: '/goals?quiz=1&lesson=lantern',
        followup_skill: 'reasoning',
        followup_prior: 'calculation',
        lit: true,
      },
    })
    const first = show()
    expect(await screen.findByRole('heading')).toHaveTextContent('Try a fresh split-rows check')
    expect(screen.getByText(/You solved a calculation on your own\./i)).toBeInTheDocument()
    expect(screen.getByText(/Now show how to split the rows on your own with new numbers\./i)).toBeInTheDocument()
    expect(screen.getByTestId('home-continuity')).toHaveTextContent('Yesterday you worked through Rounding to thousands.')
    expect(screen.queryByText(/fireflies/i)).toBeNull()
    first.unmount()

    // 2. Application follow-up after verified reasoning success.
    next.mockResolvedValueOnce({
      ...queue,
      family: {
        resume: 'followup',
        href: '/goals?quiz=1&lesson=lantern',
        followup_skill: 'application',
        followup_prior: 'reasoning',
        lit: true,
      },
    })
    const second = show()
    expect(await screen.findByRole('heading')).toHaveTextContent('Try a fresh story-problem check')
    expect(screen.getByText(/You showed how to split the rows\./i)).toBeInTheDocument()
    expect(screen.getByText(/Now try a story problem on your own with new numbers\./i)).toBeInTheDocument()
    second.unmount()

    // 3. Calculation follow-up with no verified prior never invents a saved check.
    localStorage.removeItem('mathua_nightfall_last_done:guest-followup-1')
    next.mockResolvedValueOnce({
      ...queue,
      family: {
        resume: 'followup',
        href: '/goals?quiz=1&lesson=lantern',
        followup_skill: 'calculation',
        lit: true,
      },
    })
    show()
    expect(await screen.findByRole('heading')).toHaveTextContent('Try a fresh calculation check')
    expect(screen.getByText(/You practiced this part\./i)).toBeInTheDocument()
    expect(screen.queryByText(/You solved a|You showed how/i)).toBeNull()
    expect(screen.queryByTestId('home-continuity')).toBeNull()
  })
  it('keeps pause priority over followup', async () => {
    next.mockResolvedValue({
      ...queue,
      primary: { ...primary, id: 'paused' },
      family: { resume: 'followup', href: '/goals?quiz=1&lesson=lantern' },
    })
    show()
    expect(await screen.findByRole('heading')).toHaveTextContent('Lessons are paused')
    expect(screen.queryByRole('link')).toBeNull()
  })
  it.each([
    ['missing', undefined],
    ['foreign', '//example.invalid/goals?quiz=1&lesson=lantern'],
    ['unrelated local', '/learn?concept=arith.add.four_digit'],
    ['saved resume', '/goals?quiz=1&lesson=lantern&resume=1'],
  ])('rejects followup with a %s href', async (_label, href) => {
    next.mockResolvedValue({ ...queue, family: { resume: 'followup', href } })
    show()
    await screen.findByRole('button', { name: 'Try again' })
    expect(screen.queryByRole('link')).toBeNull()
  })
  it('keeps a normal saved lantern lesson check on Resume', async () => {
    next.mockResolvedValue({
      ...queue,
      family: { resume: 'lesson', href: '/goals?quiz=1&lesson=lantern&resume=1' },
    })
    show()
    const link = await screen.findByRole('link', { name: 'Resume' })
    expect(link).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern&resume=1')
    expect(screen.getByText('Welcome back · Quiz')).toBeInTheDocument()
    expect(screen.getByRole('heading')).toHaveTextContent('Your lantern check')
    expect(screen.getByText(/place is saved/i)).toBeInTheDocument()
    expect(screen.queryByText(/unscored practice/i)).toBeNull()
    expect(screen.queryByText('Four-digit addition')).toBeNull()
    expect(screen.queryByRole('link', { name: 'Start fresh check' })).toBeNull()
  })
  it.each([
    ['lesson', '/goals?quiz=1&lesson=lantern&resume=1', 'Your lantern practice'],
    ['quiz', '/goals?quiz=1&resume=1', 'Guided practice'],
  ] as const)('labels a saved guided %s question as unscored practice while keeping Resume and its server href', async (resume, href, heading) => {
    next.mockResolvedValue({
      ...queue,
      family: { resume, href, guided: true },
    })
    show()
    const links = await screen.findAllByRole('link')
    expect(links).toHaveLength(1)
    expect(links[0]).toHaveAccessibleName('Resume')
    expect(links[0]).toHaveAttribute('href', href)
    expect(screen.getByText('Welcome back · Practice')).toBeInTheDocument()
    expect(screen.queryByText(/Quiz/)).toBeNull()
    expect(screen.getByRole('heading')).toHaveTextContent(heading)
    expect(screen.getByText(/unscored practice/i)).toBeInTheDocument()
    expect(screen.queryByText('Four-digit addition')).toBeNull()
  })
  it('keeps a saved quiz without guided on Welcome back · Quiz', async () => {
    next.mockResolvedValue({
      ...queue,
      family: { resume: 'quiz', href: '/goals?quiz=1&resume=1', guided: false },
    })
    show()
    const link = await screen.findByRole('link', { name: 'Resume' })
    expect(link).toHaveAttribute('href', '/goals?quiz=1&resume=1')
    expect(screen.getByText('Welcome back · Quiz')).toBeInTheDocument()
    expect(screen.getByRole('heading')).toHaveTextContent('Your math check')
    expect(screen.queryByText(/unscored practice/i)).toBeNull()
  })
  it('keeps pause priority over a saved guided question', async () => {
    next.mockResolvedValue({
      ...queue,
      primary: { ...primary, id: 'paused' },
      family: { resume: 'lesson', href: '/goals?quiz=1&lesson=lantern&resume=1', guided: true },
    })
    show()
    expect(await screen.findByRole('heading')).toHaveTextContent('Lessons are paused')
    expect(screen.queryByRole('link')).toBeNull()
    expect(screen.queryByText(/unscored practice/i)).toBeNull()
  })
  it('ignores a stray guided flag on unrelated cards', async () => {
    next.mockResolvedValueOnce({ ...queue, family: { guided: true } })
    const first = show()
    expect(await screen.findByRole('link', { name: 'Start today’s lesson' })).toHaveAttribute('href', primary.action.href)
    expect(screen.getByRole('heading')).toHaveTextContent('Four-digit addition')
    expect(screen.queryByText(/Welcome back · Practice|unscored practice/i)).toBeNull()
    first.unmount()

    next.mockResolvedValueOnce({
      ...queue,
      primary: { ...primary, kind: 'mastery_check', action: { type: 'mastery_check', href: '/goals?quiz=1' } },
      family: { guided: true },
    })
    const second = show()
    expect(await screen.findByRole('link', { name: 'Open the quiz' })).toHaveAttribute('href', '/goals?quiz=1')
    expect(screen.getByText('Quiz')).toBeInTheDocument()
    expect(screen.queryByText(/unscored practice/i)).toBeNull()
    second.unmount()

    next.mockResolvedValueOnce({
      ...queue,
      family: { resume: 'followup', href: '/goals?quiz=1&lesson=lantern', guided: true },
    })
    show()
    expect(await screen.findByRole('link', { name: 'Start fresh check' })).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(screen.getByRole('heading')).toHaveTextContent('Try a fresh lantern check')
    expect(screen.queryByText(/unscored practice/i)).toBeNull()
  })

  it('resumes an unfinished Grade 4 lesson by title and autostart-links a fresh starting check', async () => {
    next.mockResolvedValueOnce({
      ...queue,
      primary: { ...primary, conceptId: 'arith.div.concept', conceptTitle: 'Division as sharing and grouping', action: { type: 'learn', href: '/learn?concept=arith.div.concept' } },
      family: { resume: 'study', href: '/learn?concept=arith.add.four_digit', title: 'Four-digit addition' },
    })
    const first = show()
    const link = await screen.findByRole('link', { name: 'Resume' })
    expect(link).toHaveAttribute('href', '/learn?concept=arith.add.four_digit')
    expect(screen.getByText('Welcome back · Lesson')).toBeInTheDocument()
    expect(screen.getByRole('heading')).toHaveTextContent('Four-digit addition')
    expect(screen.queryByText('Division as sharing and grouping')).toBeNull()
    first.unmount()

    next.mockResolvedValueOnce({
      ...queue,
      primary: { ...primary, id: 'diagnostic', conceptId: '', conceptTitle: 'Diagnostic', action: { type: 'learn', href: '/onboard' } },
      family: {},
    })
    show()
    const startCheck = await screen.findByRole('link', { name: 'Start the check' })
    expect(startCheck).toHaveAttribute('href', '/onboard?autostart=1')
    expect(screen.getByText(/Up to 20 short questions/i)).toBeInTheDocument()
  })

  it('requests direct resume for an already paused placement', async () => {
    next.mockResolvedValueOnce({ ...queue, primary, family: { resume: 'placement', href: '/onboard' } })
    show()
    expect(await screen.findByRole('link', { name: 'Resume' })).toHaveAttribute('href', '/onboard?resume=1')
  })

  it('keeps a quiet queue separate from independent mastery', async () => {
    const detail = 'Your practice is saved. Fresh checks show which skills you can use on your own.'
    const idle = { ...primary, id: 'graph', conceptId: '', conceptTitle: '', badge: 'Grade 4 practice is caught up', detail }
    next.mockResolvedValueOnce({ ...queue, primary: idle, family: {} })
    const first = show()
    expect(await screen.findByText(idle.badge)).toBeInTheDocument()
    expect(screen.getByText(detail)).toBeInTheDocument()
    expect(screen.queryByText(/course complete|mastered/i)).toBeNull()
    first.unmount()

    next.mockResolvedValueOnce({
      ...queue,
      primary: idle,
      family: { resume: 'study', href: '/learn?concept=stat.data.line_plot', title: 'Line plots' },
    })
    show()
    expect(await screen.findByRole('link', { name: 'Resume' })).toHaveAttribute('href', '/learn?concept=stat.data.line_plot')
    expect(screen.queryByText(idle.badge)).toBeNull()
  })

  it('shows honest Grade 4 completion copy when graph fallback reports course end and suppresses it while waiting', async () => {
    const completeDetail =
      'You’ve shown 57 of 74 skills on your own. 1 core skill and 16 earlier foundations are based on the starting check. Moving beyond Grade 4 is a parent decision.'
    next.mockResolvedValueOnce({
      ...queue,
      primary: {
        ...primary,
        id: 'graph',
        conceptId: '',
        conceptTitle: '',
        badge: 'Assigned Grade 4 path complete for now',
        detail: completeDetail,
        action: { type: 'learn', href: '/graph' },
      },
      family: {},
    })
    const first = show()
    expect(await screen.findByText('Assigned Grade 4 path complete for now')).toBeInTheDocument()
    expect(screen.getByText(completeDetail)).toBeInTheDocument()
    first.unmount()

    next.mockResolvedValueOnce({
      ...queue,
      primary: {
        ...primary,
        id: 'graph',
        conceptId: '',
        conceptTitle: '',
        badge: 'Grade 4 course complete',
        detail: 'You’ve shown every Grade 4 skill on your own.',
        action: { type: 'learn', href: '/graph' },
      },
      family: { waiting: true },
    })
    show()
    expect(await screen.findByText('A good place to stop')).toBeInTheDocument()
    expect(screen.getByText('Your next check needs a new question. Your earlier work is saved.')).toBeInTheDocument()
    expect(screen.queryByText('Grade 4 course complete')).toBeNull()
  })
})

describe('Private parent access', () => {
  const tabs = async (role: string) => {
    vi.mocked(login).mockResolvedValue({ token: 'parent_bearer' } as Awaited<ReturnType<typeof login>>)
    request.mockResolvedValueOnce(Response.json({ role })).mockResolvedValueOnce(Response.json({ dimensions: [] }))
    render(<ParentPage />)
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'parent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'example' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
  }

  it('does not grant an ordinary account a report', async () => {
    await tabs('student')
    expect(await screen.findByRole('alert')).toBeVisible()
    expect(screen.queryByText('Open learning report')).toBeNull()
    expect(localStorage.getItem('mathua_guest_token')).toBe('local_bearer')
  })

  it.each(['hidden', 'profile', 'leave'])('locks when the view changes (%s)', async change => {
    await tabs('owner')
    expect(await screen.findByText(/learner on this browser/i)).toHaveTextContent(/Saved learner profiles/)
    fireEvent.click(await screen.findByRole('button', { name: 'Open learning report' }))
    await waitFor(() => expect(request).toHaveBeenCalledTimes(2))
    await screen.findByRole('region', { name: 'Grade 4 learning progress' })
    const [, init] = request.mock.calls[1]
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer parent_bearer')
    expect(init?.withoutSession).toBe(true)
    expect(JSON.parse(String(init?.body))).toEqual({ student_id: 'local_learner' })
    expect(localStorage.getItem('mathua_token')).toBeNull()
    expect(localStorage.getItem('mathua_user')).toBeNull()
    if (change === 'hidden') vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    act(() => {
      if (change === 'hidden') document.dispatchEvent(new Event('visibilitychange'))
      else window.dispatchEvent(new Event(change === 'profile' ? 'auth-changed' : 'pagehide'))
    })
    const area = within(screen.getByRole('main'))
    expect(await area.findByLabelText('Password')).toHaveValue('')
    expect(area.queryByRole('button', { name: 'Lock' })).toBeNull()
    expect(area.queryByRole('region', { name: 'Grade 4 learning progress' })).toBeNull()
    expect(localStorage.getItem('mathua_guest_token')).toBe('local_bearer')
  })

  it('keeps the active sibling distinct from the learner being viewed', async () => {
    vi.mocked(login).mockResolvedValue({ token: 'parent_bearer' } as Awaited<ReturnType<typeof login>>)
    request
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json({ learners: [
        { student_id: 'local_learner', name: 'Guest', profile_code: 'AC24', attempts: 2 },
        { student_id: 'guest_sibling', name: 'Guest', profile_code: 'BD35', attempts: 23 },
      ] }))
    render(<ParentPage />)
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'parent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'example' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Saved learner profiles' }))
    fireEvent.click(await screen.findByRole('button', { name: 'View report' }))
    expect(screen.getByTestId('family-restore-banner')).toHaveTextContent('Profile BD35')
    expect(screen.getByRole('link', { name: /Return to .*Profile AC24/ })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: /^(Nightfall home|Sky|Back to learning|Start a new learner profile)$/ })).toBeNull()
    expect(localStorage.getItem('mathua_guest_id')).toBe('local_learner')
    expect(localStorage.getItem('mathua_guest_token')).toBe('local_bearer')
    expect(request).toHaveBeenCalledTimes(2)
    fireEvent.click(screen.getByRole('button', { name: 'Lock' }))
    expect(screen.getByRole('link', { name: 'Back to learning' })).toHaveAttribute('href', '/learn')
    expect(screen.getByText(/returns to the learner linked to this browser/i)).toBeVisible()
    expect(screen.queryByText(/AC24|BD35|local_learner|guest_sibling/)).toBeNull()
  })

  it('requires an explicit new profile on every unlinked exit before sign-in, after Lock and after reload', async () => {
    localStorage.clear()
    vi.mocked(login).mockResolvedValue({ token: 'parent_bearer' } as Awaited<ReturnType<typeof login>>)
    request
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json({ learners: [
        { student_id: 'saved', name: 'Private learner', profile_code: 'A245', attempts: 9 },
      ] }))
    const checkLocked = () => {
      expect(screen.getByRole('button', { name: 'Open parent access' })).toBeVisible()
      expect(screen.queryByText(/Private learner|A245|9 saved answers/)).toBeNull()
      expect(screen.queryByRole('link', { name: /^(Nightfall home|Sky|Back to learning)$/ })).toBeNull()
      expect(screen.getByRole('link', { name: 'Nightfall · Choose a learner' })).toHaveAttribute('href', '#family-return-choice')
      expect(screen.getByRole('link', { name: 'Start a new learner profile' })).toHaveAttribute('href', '/learn')
      expect(document.querySelectorAll('a[href="/learn"], a[href="/sky"]')).toHaveLength(1)
      expect(document.getElementById('family-return-choice')).toHaveTextContent(/sign in.+restore/i)
      expect(localStorage.getItem('mathua_guest_id')).toBeNull()
      expect(localStorage.getItem('mathua_token')).toBeNull()
    }
    const before = render(<ParentPage />)
    checkLocked()
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'parent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'example' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))
    expect(await screen.findByTestId('family-restore-banner')).toHaveTextContent('A245')
    fireEvent.click(screen.getByRole('button', { name: 'Lock' }))
    checkLocked()
    before.unmount()
    render(<ParentPage />)
    checkLocked()
    expect(request).toHaveBeenCalledTimes(2)
  })

  it('locks privately even if the browser stops allowing storage access', async () => {
    await tabs('owner')
    const lock = await screen.findByRole('button', { name: 'Lock' })
    const access = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new DOMException('Blocked', 'SecurityError')
    })
    try {
      fireEvent.click(lock)
      expect(screen.getByRole('button', { name: 'Open parent access' })).toBeVisible()
      expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull()
      expect(screen.queryByRole('button', { name: 'Open learning report' })).toBeNull()
      expect(document.querySelector('a[href="/learn"], a[href="/sky"]')).toBeNull()
      expect(document.getElementById('family-return-choice')).toHaveTextContent(/browser storage/i)
    } finally {
      access.mockRestore()
    }
  })

  it('changes the locked exit when another tab links or clears this browser', () => {
    render(<ParentPage />)
    expect(screen.getByRole('link', { name: 'Back to learning' })).toHaveAttribute('href', '/learn')
    localStorage.clear()
    fireEvent(window, new StorageEvent('storage', { key: null }))
    expect(screen.queryByRole('link', { name: 'Back to learning' })).toBeNull()
    expect(screen.getByRole('link', { name: 'Start a new learner profile' })).toBeVisible()
    localStorage.setItem('mathua_guest_id', 'another_guest')
    fireEvent(window, new StorageEvent('storage', { key: 'mathua_guest_id' }))
    expect(screen.getByRole('link', { name: 'Back to learning' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: 'Start a new learner profile' })).toBeNull()
    expect(request).not.toHaveBeenCalled()
  })

  it('lets a parent sign in from a fresh browser, view saved profiles and restore the learner without merging', async () => {
    localStorage.clear()
    vi.mocked(login).mockResolvedValue({ token: 'parent_bearer' } as Awaited<ReturnType<typeof login>>)
    request
      .mockResolvedValueOnce(Response.json({ role: 'owner' }))
      .mockResolvedValueOnce(Response.json({
        learners: [
          {
            student_id: 'guest_saved_42',
            name: 'Guest',
            has_progress: true,
            has_pending: true,
            attempts: 24,
            last_active: '2026-12-22T15:00:00Z',
          },
        ],
      }))
      .mockResolvedValueOnce(Response.json({
        student_id: 'guest_saved_42',
        token: 'restored_guest_bearer',
      }))

    render(<ParentPage />)
    expect(screen.queryByText(/Open Nightfall home first/i)).toBeNull()
    fireEvent.change(screen.getByLabelText('Parent username'), { target: { value: 'parent' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'example' } })
    fireEvent.click(screen.getByRole('button', { name: 'Open parent access' }))

    expect(await screen.findByTestId('family-restore-banner')).toHaveTextContent(/24 saved answers/i)
    expect(screen.getByRole('link', { name: 'Start a new learner profile' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('link', { name: /^(Nightfall home|Sky|Back to learning)$/ })).toBeNull()
    expect(localStorage.getItem('mathua_guest_id')).toBeNull()
    expect(screen.getByTestId('family-learner-picker')).toHaveTextContent(/unfinished lesson saved/i)
    for (const name of ['Restore this learner on this browser', 'Restore on this browser']) {
      const button = screen.getByRole('button', { name })
      expect(button).toHaveAccessibleDescription(/trusted.*anyone.*progress.*lock/i)
      const notice = document.getElementById(button.getAttribute('aria-describedby')!)
      expect(notice).toBeVisible()
      expect(notice!.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    }
    fireEvent.click(screen.getByRole('button', { name: 'Restore this learner on this browser' }))

    expect(await screen.findByText(/Learner profile restored on this browser/i)).toBeInTheDocument()
    expect(localStorage.getItem('mathua_guest_id')).toBe('guest_saved_42')
    expect(screen.getByRole('link', { name: 'Back to learning' })).toHaveAttribute('href', '/learn')
    expect(screen.getByRole('link', { name: 'Sky' })).toBeVisible()
    expect(screen.queryByRole('link', { name: 'Start a new learner profile' })).toBeNull()
    expect(localStorage.getItem('mathua_guest_token')).toBe('restored_guest_bearer')
    expect(localStorage.getItem('mathua_token')).toBeNull()
    expect(localStorage.getItem('mathua_user')).toBeNull()
  })
})
