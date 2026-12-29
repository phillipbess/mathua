import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, screen, fireEvent, within, waitFor } from '@testing-library/react'
import LearnStepper, { headConceptId } from '../components/LearnStepper'
import {
  getLessonKPs,
  getLessonPractice,
  getLessonReadiness,
  submitStudyAnswer,
  getActivity,
  getProgress,
  getWeaknesses,
  getDueReviews,
  getScores,
  getNext,
} from '../lib/api'
import { getUserInfo } from '../lib/auth'
import { answerCard, answerField, answerFields, findMathField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getActivity: vi.fn(),
    getProgress: vi.fn(),
    getWeaknesses: vi.fn(),
    getDueReviews: vi.fn(),
    getScores: vi.fn(),
    getNext: vi.fn(),
  }
})

vi.mock('../lib/auth', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return { ...mod, getUserInfo: vi.fn() }
})

// jsdom has no scrollIntoView; the stepper calls it after each append.
Element.prototype.scrollIntoView = vi.fn() as unknown as typeof Element.prototype.scrollIntoView

const CID = 'arith.add.single'

const QS = [
  { question: '2 + 3 = ?', answer: '5', explanation: 'Add them.' },
  { question: '4 + 1 = ?', answer: '5', explanation: 'Add them.' },
  { question: '1 + 6 = ?', answer: '7', explanation: 'Add them.' },
]

beforeEach(() => {
  // Isolate default-mode upstream assertions from shell MATHUA_GRADE4=1;
  // family-mode tests explicitly call vi.stubEnv('MATHUA_GRADE4', '1').
  vi.stubEnv('MATHUA_GRADE4', '0')
  vi.mocked(submitStudyAnswer).mockClear()
    vi.mocked(getNext).mockResolvedValue({
      primary: {
        id: 'b', conceptId: 'b', conceptTitle: 'B', kind: 'learn', reason: 'new', priority: 2,
        action: { type: 'learn', href: '/learn?concept=b' },
        badge: 'New', detail: 'Ready to learn', cta: 'Start →',
      },
      alternatives: [
        {
          id: 'c', conceptId: 'c', conceptTitle: 'C', kind: 'learn', reason: 'new', priority: 1,
          action: { type: 'learn', href: '/learn?concept=c' },
          badge: 'New', detail: 'Ready to learn', cta: 'Start →',
        },
      ],
      generatedAt: '',
    })

  vi.mocked(getLessonKPs).mockResolvedValue({
    concept_id: CID,
    kps: [{ label: 'Add single digits', subgoals: [], worked_example: '2 + 3 = 5' }],
  })
  vi.mocked(getLessonPractice).mockResolvedValue({
    questions: QS.map(({ answer: _answer, explanation: _explanation, ...q }) => q),
    concept_id: CID,
  })
  vi.mocked(getLessonReadiness).mockResolvedValue({ concept_id: CID, ready: true, weak: [], missing: [] })
  // The server grades by looking the question up in its own anchor; the mock
  // mirrors that rather than trusting a caller-supplied expected answer. The
  // expected answer comes back only after submission.
  vi.mocked(submitStudyAnswer).mockImplementation(async (_cid, answer, _elapsed, question) => ({
    correct: answer.trim() === (QS.find(q => q.question === question)?.answer ?? '').trim(),
    feedback: 'Correct!',
    explanation: '',
    expected_answer: QS.find(q => q.question === question)?.answer ?? '',
    xp: 1,
  }))
  // Shelf head fetch on done: an experienced learner, nothing due.
  vi.mocked(getUserInfo).mockReturnValue({ student_id: 's1', diagnostic_completed: true } as ReturnType<typeof getUserInfo>)
  vi.mocked(getActivity).mockResolvedValue([])
  vi.mocked(getProgress).mockResolvedValue({})
  vi.mocked(getWeaknesses).mockResolvedValue({ by_domain: {} })
  vi.mocked(getDueReviews).mockResolvedValue({ count: 0 })
  vi.mocked(getScores).mockResolvedValue({ concepts_mastered: 3 } as Awaited<ReturnType<typeof getScores>>)
})

afterEach(() => {
  vi.unstubAllEnvs()
})

async function answerCurrent(value: string) {
  await waitFor(() => expect(answerField()).toBeTruthy())
  const input = answerField()
  typeAnswer(input, value)
  fireEvent.click(within(answerCard(input)).getByRole('button', { name: 'Check' }))
}

describe('LearnStepper done state (PR5)', () => {
  it('keeps the family on its assigned lesson and offers one way back to the native decision', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      vi.mocked(getLessonReadiness).mockResolvedValue({
        concept_id: CID, ready: true, weak: [], missing: [],
        prerequisites: [{ conceptId: 'earlier', title: 'Earlier lesson', state: 'mastered', met: true }],
      })
      render(<LearnStepper conceptId={CID} />)
      const start = await screen.findByRole('button', { name: 'Next →' })
      expect(screen.queryByText('Earlier lesson')).toBeNull()
      fireEvent.click(start)
      await answerCurrent('5')
      await screen.findByText('4 + 1 = ?')
      await answerCurrent('5')
      const home = await screen.findByRole('link', { name: 'Back to Learn' })
      expect(home.getAttribute('href')).toBe('/learn')
      expect(screen.queryByText(/Or pick something else|Profile|Coming up/)).toBeNull()
      expect(vi.mocked(submitStudyAnswer)).toHaveBeenCalledTimes(2)
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('learn → answer ×2 → done → Continue names the re-fetched head', async () => {
    render(<LearnStepper conceptId={CID} />)

    // Intro → first question.
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()

    // Two in a row advances the single KP → done (REQUIRED_IN_A_ROW = 2).
    await answerCurrent('5')
    expect(await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')

    // Closure card with mastery feedback…
    expect(await screen.findByText(/Complete, 2\/2 correct/)).toBeTruthy()

    // …and a Continue naming the head re-fetched AFTER the last answer,
    // labeled with the reason so the jump reads as intentional.
    const cont = await screen.findByRole('link', { name: /^New: / })
    const href = cont.getAttribute('href')!
    expect(href).toMatch(/^\/learn\?concept=/)
    // The finished concept is excluded from its own shelf: no self-link.
    expect(href).not.toContain(`concept=${encodeURIComponent(CID)}`)
    expect(submitStudyAnswer).toHaveBeenCalledTimes(2)

    // Practice again is always offered as the secondary action.
    expect(screen.getByRole('button', { name: 'Practice again' })).toBeTruthy()

    // Alternatives stay available in done, learner disposes, no bounce.
    expect(screen.getByText(/Or pick something else/)).toBeTruthy()

    // No auto-advance: only explicit navigation.
    //
    // There is no "Reference" link here any more. It pointed at `/study`, and the reference
    // material is now the panel at the top of this page, so the done card offers Continue,
    // Practice again and Back to Profile, and nothing that leaves the loop.
    expect(screen.queryByRole('link', { name: 'Reference' })).toBeNull()
    expect(await screen.findByTestId('reference-blocks')).toBeTruthy()
  }, 15000)

  it('never dead-ends when the recommendation fetch fails', async () => {
    // One request replaced five, so this is now one failure to simulate rather than five.
    vi.mocked(getNext).mockRejectedValue(new Error('offline'))
    render(<LearnStepper conceptId={CID} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')
    expect(await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')

    // getNext absorbs its own network failure and returns its own recommendation, whose href
    // carries no concept id, so `canContinue` is false and the card falls through to its
    // failure branch. That branch is the guarantee: a way out, and never a link that points
    // back at the concept just finished.
    expect(await screen.findByText(/Complete, 2\/2 correct/)).toBeTruthy()
    const back = await screen.findByRole('link', { name: 'Back to Profile' })
    expect(back.getAttribute('href')).toBe('/profile')
    expect(screen.getByRole('button', { name: 'Practice again' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Reference' })).toBeNull()
    const links = screen.getAllByRole('link').map((l) => l.getAttribute('href') ?? '')
    expect(links.some((h) => h.includes(`/learn?concept=${encodeURIComponent(CID)}`))).toBe(false)
  }, 15000)

  it('provides an unambiguous Continue to Next Concept action when re-entering a mastered lesson', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValueOnce({
      concept_id: CID,
      ready: true,
      weak: [],
      missing: [],
      state: 'mastered',
      eligible: true,
    })
    render(<LearnStepper conceptId={CID} />)

    expect(await screen.findByText(/You have mastered this concept/)).toBeTruthy()
    const links = await screen.findAllByRole('link', { name: /Continue to Next Concept/ })
    expect(links.length).toBeGreaterThan(0)
    expect(links[0].getAttribute('href')).toMatch(/^\/learn\?concept=b/)
    expect(screen.getByRole('button', { name: 'Practice again →' })).toBeTruthy()
  })

  it('never renders a Continue link back to the concept just mastered', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValueOnce({
      concept_id: CID,
      ready: true,
      weak: [],
      missing: [],
      state: 'mastered',
      eligible: true,
    })
    vi.mocked(getNext).mockResolvedValue({
      primary: {
        id: CID, conceptId: CID, conceptTitle: 'This concept', kind: 'learn', reason: 'new', priority: 2,
        action: { type: 'learn', href: `/learn?concept=${CID}` },
        badge: 'New', detail: 'Ready to learn', cta: 'Start →',
      },
      alternatives: [],
      generatedAt: '',
    })
    render(<LearnStepper conceptId={CID} />)

    expect(await screen.findByText(/You have mastered this concept/)).toBeTruthy()
    // The fallback goes to the picker, never to this lesson again.
    const links = await screen.findAllByRole('link', { name: /Continue to Next Concept/ })
    for (const link of links) {
      expect(link.getAttribute('href') ?? '').not.toContain(`concept=${CID}`)
    }
  })

  it('does not claim prerequisites are learned when they are only unlocked', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValueOnce({
      concept_id: CID,
      ready: true,
      weak: [],
      missing: [],
      state: 'mastered',
      eligible: true,
      prerequisites: [
        { conceptId: 'p1', title: 'Slope-intercept form', state: 'unlocked', met: true },
        { conceptId: 'p2', title: 'Slope of a line from two points', state: 'upcoming', met: true },
      ],
    })
    render(<LearnStepper conceptId={CID} />)

    expect(await screen.findByText(/These prerequisites are not started yet/)).toBeTruthy()
    expect(screen.queryByText(/You have already learned what this builds on/)).toBeNull()
  })

  it('guards same-concept heads by id even when query params differ', () => {
    expect(headConceptId(`/learn?concept=${CID}&seed=42&difficulty=0.7&exclude=a`)).toBe(CID)
    expect(headConceptId('/learn?concept=other.id')).toBe('other.id')
    expect(headConceptId('/review')).toBeNull()
    // hrefConceptId parses a URL, it does not know the route table and it should not. A
    // stale `/study?concept=X` href from an older build is read as concept X, which is the safe
    // reading: the done-card guard then compares it to the concept just finished and declines
    // to render a link back onto itself.
    expect(headConceptId('/study')).toBeNull()
    expect(headConceptId('/study?concept=other.id')).toBe('other.id')
    expect(headConceptId('not a url at all')).toBeNull()
  })

  it('falls back to Practice again plus Back to Profile on shelf timeout', async () => {
    vi.useFakeTimers()
    try {
      const hang = () => new Promise<never>(() => {})
      vi.mocked(getActivity).mockImplementation(hang)
      vi.mocked(getProgress).mockImplementation(hang)
      vi.mocked(getWeaknesses).mockImplementation(hang)
      vi.mocked(getDueReviews).mockImplementation(hang)
      vi.mocked(getScores).mockImplementation(hang)
      render(<LearnStepper conceptId={CID} />)
      await act(async () => { await vi.advanceTimersByTimeAsync(10) })

      fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
      await act(async () => { await vi.advanceTimersByTimeAsync(10) })

      for (let i = 0; i < 2; i++) {
        const inputs = screen.getAllByPlaceholderText(/Your answer/)
        const input = inputs[inputs.length - 1]
        typeAnswer(input, '5')
        fireEvent.click(within(answerCard(input)).getByRole('button', { name: 'Check' }))
        await act(async () => { await vi.advanceTimersByTimeAsync(500) })
      }

      expect(screen.getByText(/Complete, 2\/2 correct/)).toBeTruthy()
      // Shelf fetch hangs: past the timeout the failure branch renders.
      await act(async () => { await vi.advanceTimersByTimeAsync(9000) })
      expect(screen.getByRole('button', { name: 'Practice again' })).toBeTruthy()
      const profile = screen.getByRole('link', { name: 'Back to Profile' })
      expect(profile.getAttribute('href')).toBe('/profile')
      // No self-link anywhere on the done card.
      for (const link of screen.getAllByRole('link')) {
        const href = link.getAttribute('href') ?? ''
        expect(href.startsWith('/learn') && href.includes(`concept=${CID}`)).toBe(false)
      }
    } finally {
      vi.useRealTimers()
    }
  }, 30000)
})

// The loop teaches on both verdicts. A correct answer used to show only the
// verdict and XP, and a miss showed the grader's "Incorrect" in place of the
// worked solution the server had sent.
describe('LearnStepper explanation after submission', () => {
  it('shows the served explanation after a correct answer', async () => {
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: true,
      feedback: 'Correct!',
      explanation: '2 and 3 make 5: start at 2 and count on 3.',
      expected_answer: '5',
      xp: 2,
    })
    render(<LearnStepper conceptId={CID} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')

    // The reasoning for *this* instance, on the correct branch too.
    expect(await screen.findByText('2 and 3 make 5: start at 2 and count on 3.')).toBeTruthy()
    expect(screen.getByText('Why')).toBeTruthy()
    // The card locked: the answer returned by the submission is restated from
    // the response, because the practice DTO no longer carries it.
    expect(screen.getByText('Answer:')).toBeTruthy()
    expect(screen.getByText('5')).toBeTruthy()
  }, 15000)

  it('shows the served explanation after a wrong answer, and never "Incorrect"', async () => {
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: false,
      feedback: 'Incorrect',
      explanation: 'Start at 2 and count on 3 to reach 5, not 6.',
      expected_answer: '5',
      xp: 0,
    })
    render(<LearnStepper conceptId={CID} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('6')

    expect(await screen.findByText('Start at 2 and count on 3 to reach 5, not 6.')).toBeTruthy()
    expect(screen.getByText('How')).toBeTruthy()
    // The grader's status token must never stand in as the explanation.
    expect(screen.queryByText('Incorrect')).toBeNull()
  }, 15000)

  it('names the mistake when the server can, and stays silent when it cannot', async () => {
    // A diagnosis is a description of what happened, shown only after grading.
    // It must never appear on a correct answer, and an empty one leaves nothing
    // dangling.
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: false,
      feedback: 'Incorrect',
      diagnosis: 'You are exactly one away, so a count or a boundary is off by one.',
      explanation: 'Start at 2 and count on 3 to reach 5.',
      expected_answer: '5',
      xp: 0,
    })
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await answerCurrent('6')
    expect(await screen.findByText(/off by one/)).toBeTruthy()
  })

  it('renders no diagnosis block when the diagnosis is empty', async () => {
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: false,
      feedback: 'Incorrect',
      diagnosis: '',
      explanation: 'Start at 2 and count on 3 to reach 5.',
      expected_answer: '5',
      xp: 0,
    })
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await answerCurrent('6')
    expect(await screen.findByText(/Start at 2 and count on 3/)).toBeTruthy()
    // The explanation renders; the empty diagnosis contributes no node.
    expect(document.querySelectorAll('[data-diagnosis]')).toHaveLength(0)
  })

  it('leaves no empty section when the server sends no explanation', async () => {
    vi.mocked(submitStudyAnswer).mockResolvedValue({ correct: true, feedback: 'Correct!', explanation: '', expected_answer: '5', xp: 1 })
    render(<LearnStepper conceptId={CID} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')

    // Card still locked (the tally header and the card both report the XP).
    await waitFor(() => expect(screen.getAllByText(/\+1 XP/).length).toBeGreaterThan(0))
    // …but an absent explanation leaves no dangling heading.
    expect(screen.queryByText('Why')).toBeNull()
  }, 15000)
})

// The Prerequisites section is the one place a learner can reach a prerequisite, and it must
// never be a dead end: mastery is not a navigation lock (ADR-054). A locked prerequisite opens
// its reference page; only its *practice* is gated, and that gate lives on the study page.
describe('Prerequisites section and decay', () => {
  const prereq = (id: string, status: string) => ({ id, label: `Concept ${id}`, status, mastery_pct: 1 })
  const elig = (conceptId: string, state: string, met: boolean) => ({
    conceptId, title: `Concept ${conceptId}`, state, met,
  })

  it('opens a never-started prerequisite as study material, never as a dead end', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValue({
      concept_id: CID,
      ready: false,
      weak: [],
      missing: [prereq('frac.add.word', 'UNSEEN')],
    })
    render(<LearnStepper conceptId={CID} />)
    const panel = await screen.findByRole('note', { name: 'Prerequisites' })
    const link = within(panel).getByRole('link', { name: /Study →/ })
    expect(link.getAttribute('href')).toContain('/study?concept=frac.add.word')
  })

  it('shows an already-learned prerequisite as a check due, still openable', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValue({
      concept_id: CID,
      ready: false,
      weak: [prereq('frac.add.word', 'DECAYING')],
      missing: [],
    })
    render(<LearnStepper conceptId={CID} />)
    const panel = await screen.findByRole('note', { name: 'Prerequisites' })
    // "Before you start" would be false here: the learner did start, and finished.
    expect(panel.textContent).toMatch(/already learned/i)
    expect(panel.textContent).toMatch(/short check is due/i)
    const link = within(panel).getByRole('link', { name: /Study →/ })
    expect(link.getAttribute('href')).toContain('/study?concept=frac.add.word')
  })

  it('renders the server verdict and keeps a locked prerequisite openable', async () => {
    // The reported bug: `alg.factor.trinomial` depends on two locked prerequisites, and both
    // were rendered as unclickable "Locked" spans. The panel's own copy is not the test, the
    // working link is.
    vi.mocked(getLessonReadiness).mockResolvedValue({
      concept_id: CID,
      ready: false,
      weak: [],
      missing: [],
      eligible: false,
      state: 'locked',
      prerequisites: [elig('alg.factor.gcf', 'locked', false), elig('alg.poly.foil', 'locked', false)],
    })
    render(<LearnStepper conceptId={CID} />)
    const panel = await screen.findByRole('note', { name: 'Prerequisites' })
    const links = within(panel).getAllByRole('link', { name: /Study →/ })
    expect(links).toHaveLength(2)
    expect(links[0].getAttribute('href')).toContain('/study?concept=alg.factor.gcf')
    expect(links[1].getAttribute('href')).toContain('/study?concept=alg.poly.foil')
    expect(panel.textContent).toMatch(/Locked/)
  })
})

// The dead end.
//
// `takeNext` returns null when the buffer is empty and the refill yields nothing. That used
// to hit `if (!nq) return` at three sites: no card, no message, no way forward, with the
// last verdict as the end of the page. It was not an edge case, `geo.basic.points_lines`
// has exactly four distinct question texts, so a session hit it on the fourth answer, and
// the measurement in `internal/generator/all/bank_test.go` found 378 of 657 concepts under a
// 12-question variety reference.
describe('LearnStepper question exhaustion', () => {
  it('finishes the section with an explanation when no further question is available', async () => {
    // An empty practice set from the second call onward: the buffer drains and every refill
    // comes back with nothing, which is exactly what the server used to do once a concept's
    // variants were all seen.
    vi.mocked(getLessonPractice)
      .mockResolvedValueOnce({ questions: [QS[0]], concept_id: CID })
      .mockResolvedValue({ questions: [], concept_id: CID })

    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()

    // Answer incorrectly so the 2-in-a-row rule does not advance the section, the only way
    // to reach the "keep going in this section" path, which is where the strand was.
    await answerCurrent('nope')
    await waitForTimeout(500)

    // The learner must be told what happened and given somewhere to go, rather than being
    // left looking at a verdict.
    expect(await screen.findByText(/ran out of new questions/)).toBeTruthy()
    // The completion card is what offers the onward journey.
    expect(await screen.findByRole('button', { name: /Practice again/ })).toBeTruthy()
  })

  it('still answers when the bank keeps serving repeats', async () => {
    // The server's fallback: exclusion empties the set, so it serves what it has. Repeats are
    // a far better outcome than a strand, and the feed must keep working when they arrive.
    vi.mocked(getLessonPractice).mockResolvedValue({ questions: [QS[0]], concept_id: CID })

    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })).toBeTruthy()

    await answerCurrent('5')
    await waitForTimeout(500)
    // Either another question arrived or the section ended, but the learner is never left
    // with no card and no message.
    // `queryAllByText` because a repeat is exactly what is being asserted here, so the same
    // question text legitimately appears more than once in the scrollback.
    const stranded =
      screen.queryByText(/ran out of new questions/) === null &&
      screen.queryAllByText('2 + 3 = ?').length === 0 &&
      screen.queryAllByText('4 + 1 = ?').length === 0 &&
      screen.queryAllByText('1 + 6 = ?').length === 0
    expect(stranded).toBe(false)
  })
})

// A prefetch belongs to the worked example that is on screen when it is requested.
//
// Clearing the buffer on a section advance is not enough. The old section can have an
// in-flight prefetch, and a late answer can write its questions back into the new
// section's buffer. The epoch below makes that late answer stale before it returns.
describe('LearnStepper section prefetch', () => {
  it('moves to the next section with questions fetched for that section and no stale prefetch', async () => {
    const sectionOneQuestions = [
      { question: '2 + 3 = ?', answer_hint: 'ones' },
      { question: '4 + 1 = ?', answer_hint: 'ones' },
    ]
    const sectionTwoQuestions = [
      { question: '7 + 5 = ?', answer_hint: 'cross ten' },
      { question: '8 + 6 = ?', answer_hint: 'cross ten' },
    ]
    const answers = new Map([
      ['2 + 3 = ?', '5'],
      ['4 + 1 = ?', '5'],
      ['7 + 5 = ?', '12'],
      ['8 + 6 = ?', '14'],
    ])

    vi.mocked(getLessonKPs).mockResolvedValue({
      concept_id: CID,
      kps: [
        { label: 'KP one', subgoals: [], worked_example: '2 + 3 = 5' },
        { label: 'KP two', subgoals: [], worked_example: '7 + 5 = 12' },
      ],
    })
    vi.mocked(submitStudyAnswer).mockImplementation(async (_cid, answer, _elapsed, question) => ({
      correct: answer.trim() === answers.get(question),
      feedback: 'Correct!',
      explanation: '',
      expected_answer: answers.get(question) ?? '',
      xp: 1,
    }))
    vi.mocked(getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      const wanted = opts?.kp_ordinal === 2 ? sectionTwoQuestions : sectionOneQuestions
      const questions = wanted.filter(q => !opts?.exclude?.includes(q.question))
      return { questions, concept_id: CID }
    })

    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('2 + 3 = ?', undefined, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')
    expect(await screen.findByText('4 + 1 = ?', undefined, { timeout: 4000 })).toBeTruthy()
    await answerCurrent('5')

    // The section heading and the first question both name the second worked example.
    expect(await screen.findByText('Next: KP two (worked example)', undefined, { timeout: 4000 })).toBeTruthy()
    expect(await screen.findByText('7 + 5 = ?', undefined, { timeout: 4000 })).toBeTruthy()
    expect(screen.queryByText('8 + 6 = ?')).toBeNull()

    const ordinalCalls = vi.mocked(getLessonPractice).mock.calls.map(([, , opts]) => opts?.kp_ordinal)
    expect(ordinalCalls).toContain(1)
    expect(ordinalCalls).toContain(2)
    expect(vi.mocked(getLessonPractice).mock.calls.some((call) => {
      const opts = call[2]
      return opts?.kp_ordinal === 1 && opts?.exclude?.includes('7 + 5 = ?')
    })).toBe(false)

    vi.mocked(getLessonPractice).mockReset()
    vi.mocked(getLessonPractice).mockResolvedValue({
      questions: QS.map(({ answer: _answer, explanation: _explanation, ...q }) => q),
      concept_id: CID,
    })
  })
})

// The header's count and XP must describe the same span.
//
// The count used to reset on every knowledge-point advance while the XP summed every card
// in the feed, so a learner three questions in with two correct saw "1/2 correct" next to
// "+3 XP", two scopes on one line, and the count was the one that read as wrong.
describe('LearnStepper header tally', () => {
  it('counts every answer in the concept, not just the current section', async () => {
    const questionsByOrdinal = new Map([
      [1, [{ question: '2 + 3 = ?' }, { question: '4 + 1 = ?' }]],
      [2, [{ question: '3 + 4 = ?' }]],
    ])
    const answers = new Map([
      ['2 + 3 = ?', '5'],
      ['4 + 1 = ?', '5'],
      ['3 + 4 = ?', '7'],
    ])
    vi.mocked(getLessonKPs).mockResolvedValue({
      concept_id: CID,
      kps: [
        { label: 'KP one', subgoals: [], worked_example: '2 + 3 = 5' },
        { label: 'KP two', subgoals: [], worked_example: '3 + 4 = 7' },
      ],
    })
    vi.mocked(getLessonPractice).mockImplementation(async (_cid, _count, opts) => ({
      questions: questionsByOrdinal.get(opts?.kp_ordinal ?? 1) ?? [],
      concept_id: CID,
    }))
    vi.mocked(submitStudyAnswer).mockImplementation(async (_cid, answer, _elapsed, question) => ({
      correct: answer.trim() === answers.get(question),
      feedback: 'Correct!',
      explanation: '',
      expected_answer: answers.get(question) ?? '',
      xp: 1,
    }))
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await screen.findByText('2 + 3 = ?', {}, { timeout: 4000 })

    // Answered one at a time, waiting for each card: `answerField()` returns the *newest*
    // field, and a submitted card keeps its own, so answering without waiting would type into
    // the previous question.
    await answerCurrent('5')
    expect(await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })).toBeTruthy()

    // Two in a row advances to the second KP, the point at which the old tally reset.
    // The third question must come from the second section's practice set.
    await answerCurrent('5')
    expect(await screen.findByText('3 + 4 = ?', {}, { timeout: 4000 })).toBeTruthy()

    // 3 answered, 3 correct across the concept. Under the old per-section tally this read
    // "0/1 correct" for the section the learner had just moved into.
    await answerCurrent('7')
    await waitFor(() => expect(screen.getAllByText(/3\/3 correct/).length).toBeGreaterThan(0))
  })
})

// Local helper: the component waits 350ms before appending the next card.
function waitForTimeout(ms: number) {
  return new Promise(resolve => setTimeout(resolve, ms))
}

describe('LearnStepper grading recovery', () => {
  it('offers the prerequisite named by TOPIC_LOCKED after a miss instead of another Check', async () => {
    vi.mocked(getLessonReadiness).mockResolvedValue({
      concept_id: CID, eligible: true, ready: false, weak: [], missing: [],
      prerequisites: [{ conceptId: 'arith.mult.2_5_10', title: 'Times tables 2, 5 and 10', state: 'in_progress', met: true }],
    })
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await answerCurrent('6')
    await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })
    vi.mocked(submitStudyAnswer).mockRejectedValueOnce(Object.assign(new Error('This topic has unmet prerequisites.'), {
      status: 403, code: 'TOPIC_LOCKED', prerequisiteConceptIds: ['arith.mult.2_5_10'],
    }))

    await answerCurrent('5')
    expect(await screen.findByRole('alert')).toHaveTextContent(/prerequisite practice/)
    const panel = screen.getByRole('note', { name: 'Prerequisites' })
    expect(panel).toHaveTextContent('Times tables 2, 5 and 10')
    expect(panel).toHaveTextContent('In progress')
    expect(screen.queryByText(/already learned what this builds on/)).toBeNull()
    const study = within(panel).getByRole('link', { name: 'Study →' })
    expect(study.getAttribute('href')).toContain('/study?concept=arith.mult.2_5_10')
    expect(study.getAttribute('href')).toContain(`return=${encodeURIComponent(`/learn?concept=${CID}`)}`)
    expect(screen.getByText('Your answer: 5')).toBeTruthy()
    expect(screen.getByText(/you answered “6”/)).toBeTruthy()
    expect(screen.getByText(/0\/1 correct/)).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Check' })).toBeNull()
    expect(screen.queryByText(/connection/)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Restart lesson' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await answerCurrent('5')
    // The restarted lesson refetches its practice set and waits 350ms before
    // appending the next card, so the verdict can arrive later than the default
    // one-second find window under a loaded CI worker. This is the same React 19
    // handoff the other stepper tests wait for.
    expect(await screen.findByText(/1\/1 correct/, {}, { timeout: 10000 })).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('shows a failed submission beside the current question after a miss and clears it on retry', async () => {
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await findMathField()
    await answerCurrent('6')
    await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })
    vi.mocked(submitStudyAnswer).mockRejectedValueOnce(new TypeError('Failed to fetch'))

    await answerCurrent('5')
    const card = answerCard(answerField())
    expect(await within(card).findByRole('alert')).toHaveTextContent(/connection/i)
    expect(within(card).getByRole('button', { name: 'Check' })).toBeEnabled()
    expect(screen.getByText(/you answered “6”/)).toBeTruthy()
    expect(screen.getByText(/0\/1 correct/)).toBeTruthy()

    await answerCurrent('5')
    await waitFor(() => expect(screen.getByText(/1\/2 correct/)).toBeTruthy())
    expect(screen.queryByRole('alert')).toBeNull()
    expect(submitStudyAnswer).toHaveBeenLastCalledWith(CID, '5', expect.any(Number), '4 + 1 = ?')
  })

  it('unlocks Check when both the question expires and its replacement request fails', async () => {
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await findMathField()
    vi.mocked(submitStudyAnswer).mockRejectedValueOnce(Object.assign(new Error('expired'), { status: 409 }))
    vi.mocked(getLessonPractice).mockRejectedValueOnce(new TypeError('Failed to fetch'))

    await answerCurrent('5')
    const card = answerCard(answerField())
    expect(await within(card).findByRole('alert')).toHaveTextContent(/replacement/i)
    expect(within(card).getByRole('button', { name: 'Check' })).toBeEnabled()
    expect(answerField()).not.toBeDisabled()
    expect(screen.getByText('2 + 3 = ?')).toBeTruthy()
    expect(screen.queryByText(/correct$/)).toBeNull()

    await answerCurrent('5')
    expect(await screen.findByText(/1\/1 correct/)).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('explains an unavailable grader without counting a miss', async () => {
    vi.mocked(submitStudyAnswer).mockResolvedValueOnce({ correct: false, ungraded: true, feedback: 'Grader unavailable', xp: 0 })
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await answerCurrent('5')

    const card = answerCard(answerField())
    expect(await within(card).findByRole('alert')).toHaveTextContent(/grader/i)
    expect(within(card).getByRole('button', { name: 'Check' })).toBeEnabled()
    expect(screen.queryByText(/Not quite/)).toBeNull()
    await answerCurrent('5')
    expect(await screen.findByText(/1\/1 correct/)).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  }, 15000)
})

describe('LearnStepper question handoff', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('reveals the first question card and focuses its input without following edits', async () => {
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await findMathField()
    await waitFor(() => expect(input).toHaveFocus())
    const scroll = vi.mocked(Element.prototype.scrollIntoView)
    expect(scroll.mock.contexts.at(-1)).toBe(answerCard(input))
    expect(scroll).toHaveBeenLastCalledWith({ behavior: 'smooth', block: 'nearest' })
    expect(screen.queryByRole('button', { name: 'Next →' })).toBeNull()

    const scrollCount = scroll.mock.calls.length
    const report = within(answerCard(input)).getByRole('button', { name: /report a problem/i })
    report.focus()
    typeAnswer(input, '5')
    expect(report).toHaveFocus()
    expect(scroll).toHaveBeenCalledTimes(scrollCount)
  })

  it.each(['5', 'wrong'])('reveals and focuses the next card after answering %s', async value => {
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const previous = await findMathField()
    await answerCurrent(value)
    // React 19 can take longer than the default second to hand off the next
    // card when the full suite is running in parallel.
    expect(await screen.findByText('4 + 1 = ?', undefined, { timeout: 3000 })).toBeTruthy()
    const input = await findMathField()
    expect(input).not.toBe(previous)
    await waitFor(() => expect(input).toHaveFocus())
    expect(answerFields()).toHaveLength(1)
    expect(vi.mocked(Element.prototype.scrollIntoView).mock.contexts.at(-1)).toBe(answerCard(input))
  }, 15000)

  it('keeps the answer visible when the card is taller than the viewport', async () => {
    const original = HTMLElement.prototype.getBoundingClientRect
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (this: HTMLElement) {
      const rect = original.call(this)
      return this.classList.contains('bg-mathua-surface')
        ? DOMRect.fromRect({ height: window.innerHeight + 1 })
        : rect
    })
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await findMathField()
    await waitFor(() => expect(input).toHaveFocus())
    expect(vi.mocked(Element.prototype.scrollIntoView).mock.contexts.at(-1)).toBe(input.closest('form'))
  })

  it('respects reduced motion when revealing a question', async () => {
    const matchMedia = window.matchMedia
    vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...matchMedia(query), matches: query === '(prefers-reduced-motion: reduce)',
    }))
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await findMathField()
    await waitFor(() => expect(Element.prototype.scrollIntoView).toHaveBeenLastCalledWith({ behavior: 'auto', block: 'nearest' }))
  })

  it('starts only once even when Next is clicked repeatedly before rendering', async () => {
    render(<LearnStepper conceptId={CID} />)
    const next = await screen.findByRole('button', { name: 'Next →' })
    act(() => {
      fireEvent.click(next)
      fireEvent.click(next)
      fireEvent.click(next)
    })
    await findMathField()
    expect(answerFields()).toHaveLength(1)
    expect(screen.queryByText('4 + 1 = ?')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Next →' })).toBeNull()
  })

  it('disables Next during loading and allows a retry after failure', async () => {
    vi.mocked(getLessonPractice).mockResolvedValueOnce({ concept_id: CID, questions: [] })
    let rejectRequest!: (reason: Error) => void
    vi.mocked(getLessonPractice).mockImplementationOnce(() => new Promise((_resolve, reject) => {
      rejectRequest = reject
    }))
    render(<LearnStepper conceptId={CID} />)
    const next = await screen.findByRole('button', { name: 'Next →' })
    fireEvent.click(next)
    expect(next).toBeDisabled()
    fireEvent.click(next)
    expect(getLessonPractice).toHaveBeenCalledTimes(2)

    await act(async () => rejectRequest(new Error('offline')))
    expect(next).toBeEnabled()
    expect(screen.getByText(/Could not load a question/)).toBeTruthy()

    fireEvent.click(next)
    await findMathField()
    expect(answerFields()).toHaveLength(1)
    expect(screen.queryByText(/Could not load a question/)).toBeNull()
  })

  it('can start again after completing and restarting the lesson', async () => {
    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    await findMathField()
    await answerCurrent('5')
    await screen.findByText('4 + 1 = ?', {}, { timeout: 4000 })
    await answerCurrent('5')
    fireEvent.click(await screen.findByRole('button', { name: 'Practice again' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const input = await findMathField()
    await waitFor(() => expect(input).toHaveFocus())
    expect(answerFields()).toHaveLength(1)
  })

  it('discards prefetched general pairs and requests focus=same_numerator after a missed same-numerator comparison in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const cmpId = 'frac.ops.compare'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: cmpId,
        kps: [{ label: 'Compare two fractions on the same whole', section: 'Compare two fractions on the same whole', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: cmpId,
          questions: [
            { question: 'Compare: \\(\\frac{2}{5} \\_\\_ \\frac{2}{6}\\) (enter > or <)', answer_hint: 'Answer <, >, or =' },
            { question: 'Compare: \\(\\frac{7}{8} \\_\\_ \\frac{1}{6}\\) (enter > or <)', answer_hint: 'Answer <, >, or =' },
            { question: 'Compare: \\(\\frac{4}{6} \\_\\_ \\frac{1}{3}\\) (enter > or <)', answer_hint: 'Answer <, >, or =' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: cmpId,
          questions: [
            { question: 'Compare: \\(\\frac{2}{5} \\_\\_ \\frac{2}{3}\\) (enter > or <)', answer_hint: 'Answer <, >, or =' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '>',
        explanation: 'Both fractions have 2 parts, and a smaller denominator makes larger pieces. So 2/5 > 2/6.',
        diagnosis: 'Both fractions have 2 parts, so the smaller denominator makes larger pieces. 5 < 6 means 1/5 is larger than 1/6, so 2/5 > 2/6.',
        xp: 0,
      })

      render(<LearnStepper conceptId={cmpId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByTestId('fraction-compare-workbench')
      expect(screen.getByText('Tap < or > or type the symbol.')).toBeTruthy()

      // Choose the larger-denominator misconception (< on 2/5 vs 2/6) and submit.
      fireEvent.click(screen.getByRole('button', { name: '2/5 is less than 2/6' }))
      fireEvent.click(screen.getByRole('button', { name: /^check$/i }))

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        expect(calls.some(([, count, opts]) => count === 1 && opts?.focus === 'same_numerator')).toBe(true)
      }, { timeout: 4000 })

      // The prefetched 7/8 vs 1/6 must NOT appear; the fresh same-numerator 2/5 vs 2/3 must appear instead.
      await screen.findByRole('button', { name: '2/5 is less than 2/3' }, { timeout: 4000 })
      expect(screen.queryByRole('button', { name: '7/8 is less than 1/6' })).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('discards prefetched non-ties and requests focus=midpoint_tie after a missed rounding midpoint tie in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const roundId = 'arith.round.thousands'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: roundId,
        kps: [{ label: 'Round to the nearest thousand', section: 'Round to the nearest thousand', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: roundId,
          questions: [
            { question: 'Round 72,500 to the nearest 1,000.', answer_hint: 'Enter a whole number' },
            { question: 'Round 44,118 to the nearest 1,000.', answer_hint: 'Enter a whole number' },
            { question: 'Round 2,824 to the nearest 1,000.', answer_hint: 'Enter a whole number' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: roundId,
          questions: [
            { question: 'Round 36,500 to the nearest 1,000.', answer_hint: 'Enter a whole number' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '73000',
        explanation: '72,500 sits right at the midpoint 72,500, so round up to 73,000.',
        diagnosis: '72500 sits right at the midpoint 72500 between 72000 and 73000. By the midpoint rule, round up to 73000.',
        xp: 0,
      })

      render(<LearnStepper conceptId={roundId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByTestId('round-thousands-workbench')

      // Round midpoint tie down (72,500 -> 72000) and submit.
      await answerCurrent('72000')

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        expect(calls.some(([, count, opts]) => count === 1 && opts?.focus === 'midpoint_tie')).toBe(true)
      }, { timeout: 4000 })

      // Prefetched 44,118 must NOT appear; fresh midpoint tie 36,500 must appear instead.
      await screen.findByText(/Round 36,500 to the nearest 1,000\./, undefined, { timeout: 4000 })
      expect(screen.queryByText(/Round 44,118 to the nearest 1,000\./)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('discards prefetched non-zero items and requests focus=interior_zero after a missed interior-zero product in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const multId = 'arith.mult.triple'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: multId,
        kps: [{ label: 'Multiply a three-digit number by a one-digit number', section: 'Multiply a three-digit number by a one-digit number', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: multId,
          questions: [
            { question: 'What is 308 × 6? (enter a number)', answer_hint: 'Enter a whole number' },
            { question: 'What is 247 × 3? (enter a number)', answer_hint: 'Enter a whole number' },
            { question: 'What is 415 × 5? (enter a number)', answer_hint: 'Enter a whole number' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: multId,
          questions: [
            { question: 'What is 507 × 4? (enter a number)', answer_hint: 'Enter a whole number' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '1848',
        explanation: 'Split 308 into 300, 0 tens and 8.',
        diagnosis: 'Check what each digit stands for in 308: the 0 holds the tens place, so the 3 still stands for 3 hundreds (300).',
        xp: 0,
      })

      render(<LearnStepper conceptId={multId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByTestId('mult-triple-workbench')

      // Collapse interior zero (308 x 6 -> 228) and submit.
      await answerCurrent('228')

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        expect(calls.some(([, count, opts]) => count === 1 && opts?.focus === 'interior_zero')).toBe(true)
      }, { timeout: 4000 })

      // Prefetched 247 x 3 must NOT appear; fresh interior-zero 507 x 4 must appear instead.
      await screen.findByText(/What is 507 × 4\?/, undefined, { timeout: 4000 })
      expect(screen.queryByText(/What is 247 × 3\?/)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('discards prefetched non-zero quotients and requests focus=quotient_zero after a missed interior-zero division in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const divId = 'arith.div.long'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: divId,
        kps: [{ label: 'Divide a three-digit number by a one-digit number', section: 'Divide a three-digit number by a one-digit number', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: divId,
          questions: [
            { question: 'What is 318 ÷ 3? (enter a number)', answer_hint: 'Enter a whole number' },
            { question: 'What is 372 ÷ 3? (enter a number)', answer_hint: 'Enter a whole number' },
            { question: 'What is 492 ÷ 4? (enter a number)', answer_hint: 'Enter a whole number' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: divId,
          questions: [
            { question: 'What is 416 ÷ 4? (enter a number)', answer_hint: 'Enter a whole number' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '106',
        explanation: '100 groups of 3 (300), 0 tens, 6 groups of 3 (18).',
        diagnosis: '16 x 3 equals 48, not 318. Check whether a 0 belongs in the quotient.',
        xp: 0,
      })

      render(<LearnStepper conceptId={divId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByTestId('div-long-workbench')

      await answerCurrent('16')

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        expect(calls.some(([, count, opts]) => count === 1 && opts?.focus === 'quotient_zero')).toBe(true)
      }, { timeout: 4000 })

      await screen.findByText(/What is 416 ÷ 4\?/, undefined, { timeout: 4000 })
      expect(screen.queryByText(/What is 372 ÷ 3\?/)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('discards prefetched non-borrow items and requests focus=borrow_whole after a missed mixed-number borrow subtraction in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const subId = 'frac.mixed.sub'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: subId,
        kps: [{ label: 'Subtract mixed numbers by trading 1 whole into equal parts', section: 'Subtract mixed numbers by trading 1 whole into equal parts', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: subId,
          questions: [
            { question: 'Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.', answer_hint: '' },
            { question: 'Subtract the mixed numbers \\(5 \\frac{4}{7} - 2 \\frac{1}{7}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.', answer_hint: '' },
            { question: 'Subtract the mixed numbers \\(6 \\frac{5}{8} - 3 \\frac{2}{8}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: subId,
          questions: [
            { question: 'Subtract the mixed numbers \\(6 \\frac{1}{9} - 2 \\frac{5}{9}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.', answer_hint: '' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '2 3/5',
        explanation: 'Trade 1 whole for 5/5.',
        diagnosis: 'Can 1/5 cover 3/5? Trade 1 whole for 5/5 first.',
        xp: 0,
      })

      render(<LearnStepper conceptId={subId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByTestId('mixed-sub-workbench')

      await answerCurrent('3 2/5')

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        expect(calls.some(([, count, opts]) => count === 1 && opts?.focus === 'borrow_whole')).toBe(true)
      }, { timeout: 4000 })

      await screen.findByText(/Starting amount: 6 1\/9/, undefined, { timeout: 4000 })
      expect(screen.queryByText(/Starting amount: 5 4\/7/)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('discards prefetched unit turns and requests focus=non_unit_circle_turn after a missed non-unit circle turn in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const angId = 'geo.basic.angles'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: angId,
        kps: [{ label: 'Connect degrees to fractions of a 360-degree circle', section: 'Connect degrees to fractions of a 360-degree circle', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: angId,
          questions: [
            { question: 'A spinner arrow turns through 7/12 of a full 360-degree circle. How many degrees did it turn?\n\nA) 30 degrees\n\nB) 120 degrees\n\nC) 210 degrees\n\nD) 240 degrees', answer_hint: '' },
            { question: 'A compass needle turns through 1/3 of a full 360-degree circle. How many degrees did it turn?\n\nA) 60 degrees\n\nB) 90 degrees\n\nC) 120 degrees\n\nD) 180 degrees', answer_hint: '' },
            { question: 'A clock hand turns through 1/4 of a full 360-degree circle. How many degrees did it turn?\n\nA) 45 degrees\n\nB) 90 degrees\n\nC) 120 degrees\n\nD) 180 degrees', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: angId,
          questions: [
            { question: 'A lighthouse beacon turns through 3/8 of a full 360-degree circle. How many degrees did it turn?\n\nA) 45 degrees\n\nB) 90 degrees\n\nC) 135 degrees\n\nD) 225 degrees', answer_hint: '' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '210 degrees',
        explanation: 'Step 1: 360 / 12 = 30. Step 2: 7 x 30 = 210.',
        diagnosis: '30 degrees is only 1/12 of a full circle (360 / 12 = 30). For 7/12 of a circle, multiply that one-part turn by 7.',
        xp: 0,
      })

      render(<LearnStepper conceptId={angId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByText(/7\/12 of a full 360-degree circle/)

      fireEvent.click(screen.getByRole('button', { name: /30 degrees/i }))
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        const retry = calls.find(([, count, opts]) => count === 1 && opts?.focus === 'non_unit_circle_turn')
        expect(retry?.[2]?.exclude?.at(-1)).toContain('turns through 7/12 of a full')
      }, { timeout: 4000 })

      await screen.findByText(/3\/8 of a full 360-degree circle/, undefined, { timeout: 4000 })
      expect(screen.queryByText(/1\/3 of a full 360-degree circle/)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('requests focus=non_unit_circle_turn_reverse after a missed non-unit reverse circle turn in family mode', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      const angId = 'geo.basic.angles'
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: angId,
        kps: [{ label: 'Connect degrees to fractions of a 360-degree circle', section: 'Connect degrees to fractions of a 360-degree circle', subgoals: [], worked_example: 'Example', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: angId,
          questions: [
            { question: 'A spinner arrow turns through 150 one-degree angles. What fraction of a full 360-degree circle is that?\n\nA) 1/12\n\nB) 5/12\n\nC) 1/3\n\nD) 7/12', answer_hint: '' },
            { question: 'A compass needle turns through 90 one-degree angles. What fraction of a full 360-degree circle is that?\n\nA) 1/4\n\nB) 1/3\n\nC) 1/2\n\nD) 3/4', answer_hint: '' },
            { question: 'A clock hand turns through 120 one-degree angles. What fraction of a full 360-degree circle is that?\n\nA) 1/4\n\nB) 1/3\n\nC) 1/2\n\nD) 2/3', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: angId,
          questions: [
            { question: 'A lighthouse beacon turns through 225 one-degree angles. What fraction of a full 360-degree circle is that?\n\nA) 3/8\n\nB) 5/8\n\nC) 7/8\n\nD) 1/8', answer_hint: '' },
          ],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false,
        feedback: '',
        expected_answer: '5/12',
        explanation: '150 out of 360 equals 5/12.',
        diagnosis: 'Check how many 30-degree steps make 150 degrees.',
        xp: 0,
      })

      render(<LearnStepper conceptId={angId} />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByText(/150 one-degree angles/)

      fireEvent.click(screen.getByRole('button', { name: /1\/12/i }))
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))

      await waitFor(() => {
        const calls = vi.mocked(getLessonPractice).mock.calls
        const retry = calls.find(([, count, opts]) => count === 1 && opts?.focus === 'non_unit_circle_turn_reverse')
        expect(retry?.[2]?.exclude?.at(-1)).toContain('turns through 150 one-degree angles')
      }, { timeout: 4000 })

      await screen.findByText(/225 one-degree angles/, undefined, { timeout: 4000 })
      expect(screen.queryByText(/90 one-degree angles/)).toBeNull()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('requests focus=midpoint_tie on KP 2 nearest-10,000 ties, left_of_1 on number lines and exact_fit on interpret_remainder', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      // 1. arith.round.thousands KP 2 nearest-10,000 midpoint tie
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: 'arith.round.thousands',
        kps: [{ label: 'Round to any place', section: 'Round to any place', subgoals: [], worked_example: 'Ex', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: 'arith.round.thousands',
          questions: [
            { question: 'Round 25,000 to the nearest 10,000. (enter a number)', answer_hint: '' },
            { question: 'Round 21,200 to the nearest 10,000. (enter a number)', answer_hint: '' },
            { question: 'Round 42,100 to the nearest 10,000. (enter a number)', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: 'arith.round.thousands',
          questions: [{ question: 'Round 65,000 to the nearest 10,000. (enter a number)', answer_hint: '' }],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false, feedback: '', expected_answer: '30000', explanation: 'Midpoint rounds up.', diagnosis: 'Midpoint rule.', xp: 0,
      })
      const r1 = render(<LearnStepper conceptId="arith.round.thousands" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByText(/Round 25,000 to the nearest 10,000/)
      await answerCurrent('20000')
      await waitFor(() => {
        expect(vi.mocked(getLessonPractice).mock.calls.some(([cid, c, o]) => cid === 'arith.round.thousands' && c === 1 && o?.focus === 'midpoint_tie')).toBe(true)
      }, { timeout: 4000 })
      r1.unmount()

      // 2. frac.basics.number_line left_of_1
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: 'frac.basics.number_line',
        kps: [{ label: 'Number line', section: 'Number line', subgoals: [], worked_example: 'Ex', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: 'frac.basics.number_line',
          questions: [
            { question: 'A number line from 0 to 1 is split into 6 equal jumps. A point sits 1 jump to the left of 1. What fraction names this point?', answer_hint: '' },
            { question: 'A number line from 0 to 1 is split into 5 equal jumps. A point sits 2 jumps to the right of 0. What fraction names this point?', answer_hint: '' },
            { question: 'A number line from 0 to 1 is split into 8 equal jumps. A point sits 3 jumps to the right of 0. What fraction names this point?', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: 'frac.basics.number_line',
          questions: [{ question: 'A number line from 0 to 1 is split into 8 equal jumps. A point sits 2 jumps to the left of 1. What fraction names this point?', answer_hint: '' }],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false, feedback: '', expected_answer: '5/6', explanation: '6/6 - 1/6 = 5/6.', diagnosis: 'Step left from 1.', xp: 0,
      })
      const r2 = render(<LearnStepper conceptId="frac.basics.number_line" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByText(/1 jump to the left of 1/)
      await answerCurrent('1/6')
      await waitFor(() => {
        expect(vi.mocked(getLessonPractice).mock.calls.some(([cid, c, o]) => cid === 'frac.basics.number_line' && c === 1 && o?.focus === 'left_of_1')).toBe(true)
      }, { timeout: 4000 })
      r2.unmount()

      // 3. arith.div.interpret_remainder exact_fit
      vi.mocked(getLessonKPs).mockResolvedValueOnce({
        concept_id: 'arith.div.interpret_remainder',
        kps: [{ label: 'Needed', section: 'Needed', subgoals: [], worked_example: 'Ex', assets: [] }],
      })
      vi.mocked(getLessonPractice)
        .mockResolvedValueOnce({
          concept_id: 'arith.div.interpret_remainder',
          questions: [
            { question: 'You have 24 cookies. Each bag holds 6 cookies. How many bags are needed to hold all of them?', answer_hint: '' },
            { question: 'You have 25 cookies. Each bag holds 6 cookies. How many bags are needed to hold all of them?', answer_hint: '' },
            { question: 'You have 29 cookies. Each bag holds 6 cookies. How many bags are needed to hold all of them?', answer_hint: '' },
          ],
        })
        .mockResolvedValueOnce({
          concept_id: 'arith.div.interpret_remainder',
          questions: [{ question: 'You have 35 marbles. Each jar holds 5 marbles. How many jars are needed to hold all of them?', answer_hint: '' }],
        })
      vi.mocked(submitStudyAnswer).mockResolvedValueOnce({
        correct: false, feedback: '', expected_answer: '4', explanation: '24 / 6 = 4 with 0 left over.', diagnosis: 'Exact fit needs no extra bag.', xp: 0,
      })
      const r3 = render(<LearnStepper conceptId="arith.div.interpret_remainder" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
      await screen.findByText(/You have 24 cookies/)
      await answerCurrent('5')
      await waitFor(() => {
        expect(vi.mocked(getLessonPractice).mock.calls.some(([cid, c, o]) => cid === 'arith.div.interpret_remainder' && c === 1 && o?.focus === 'exact_fit')).toBe(true)
      }, { timeout: 4000 })
      r3.unmount()
    } finally {
      vi.unstubAllEnvs()
    }
  })
})
