import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import QuizHost from '../app/goals/QuizHost'
import LanternLesson from '../components/LanternLesson'
import { startQuizSession, submitQuizAnswer, type LanternCheckState } from '../lib/api'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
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

const calcLesson: LanternCheckState = {
  phase: 'question',
  position: 1,
  total: 3,
  item_id: 'calc-4x23',
  prompt: '4 × 23',
}

const reasonLesson: LanternCheckState = {
  phase: 'question',
  position: 2,
  total: 3,
  item_id: 'reason-5x26',
  prompt: 'There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?',
  unit: 'lights',
  options: [
    { id: 'opt-d', terms: ['20 × 5', '6'] },
    { id: 'opt-a', terms: ['5 × 6', '5 × 20'] },
    { id: 'opt-c', terms: ['20', '6 × 5'] },
    { id: 'opt-b', terms: ['5 × 2', '5 × 6'] },
  ],
}

const storyLesson: LanternCheckState = {
  phase: 'question',
  position: 3,
  total: 3,
  item_id: 'story-7x22',
  prompt: 'Seven trays hold 22 muffins each. How many muffins are there?',
  unit: 'muffins',
}

const completeLesson: LanternCheckState = {
  phase: 'complete',
  position: 3,
  total: 3,
  guidance: 'You finished this check.',
  next_href: '/learn',
  next_label: 'Back to Learn',
}

beforeEach(() => {
  vi.resetAllMocks()
})

describe('LanternLesson assessment entry links', () => {
  it('shows assessment_href quietly during practice and as primary at finish or pause', () => {
    const { unmount } = render(
      <LanternLesson
        initial={{
          step: 'independent',
          rows: 6,
          width: 26,
          assessment_href: '/goals?quiz=1&lesson=lantern',
          assessment_label: 'Take lesson check',
        }}
      />,
    )
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeInTheDocument()
    const quietLink = screen.getByRole('link', { name: 'Take lesson check' })
    expect(quietLink).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    unmount()

    const finished = render(
      <LanternLesson
        initial={{
          step: 'done',
          assessment_href: '/goals?quiz=1&lesson=lantern',
          assessment_label: 'Check what you know',
          next_href: '/learn',
          next_label: 'Back to Learn',
        }}
      />,
    )
    const links = screen.getAllByRole('link')
    expect(links[0]).toHaveTextContent('Check what you know')
    expect(links[0]).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(links[1]).toHaveTextContent('Back to Learn')
    expect(links[1]).toHaveAttribute('href', '/learn')
    finished.unmount()

    const paused = render(
      <LanternLesson
        initial={{
          step: 'pause',
          reason: 'Ready to check what you know.',
          assessment_href: '/goals?quiz=1&lesson=lantern',
          assessment_label: 'Start lesson check',
        }}
      />,
    )
    const pauseLinks = screen.getAllByRole('link')
    expect(pauseLinks[0]).toHaveTextContent('Start lesson check')
    expect(pauseLinks[0]).toHaveAttribute('href', '/goals?quiz=1&lesson=lantern')
    expect(pauseLinks[1]).toHaveTextContent('Back to Learn')
    paused.unmount()
  })

  it('keeps ordinary next action when assessment_href is omitted', () => {
    render(<LanternLesson initial={{ step: 'done' }} />)
    const links = screen.getAllByRole('link')
    expect(links).toHaveLength(1)
    expect(links[0]).toHaveTextContent('Continue learning')
    expect(links[0]).toHaveAttribute('href', '/learn')
  })
})

describe('LanternCheck count, reasoning and story flow', () => {
  it('reads the grouping of every split choice without suggesting the counts', async () => {
    const speak = vi.fn()
    vi.stubGlobal('speechSynthesis', {
      speak, cancel: vi.fn(), getVoices: () => [{ localService: true, lang: 'en-US' }],
    })
    vi.stubGlobal('SpeechSynthesisUtterance', class {
      text: string
      constructor(text: string) { this.text = text }
    })
    try {
      setNightfallReadAloudEnabled(true)
      vi.mocked(startQuizSession).mockResolvedValueOnce({
        session_id: 'split', concept_id: 'arith.mult.double', done: false, lesson: reasonLesson,
      })
      render(<QuizHost lesson="lantern" />)
      fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
      fireEvent.click(await screen.findByRole('button', { name: 'Read aloud' }))
      const text = speak.mock.calls[0][0].text
      expect(text).toContain('Choice 1. the product of 20 and 5 plus 6.')
      expect(text).toContain('Choice 2. the product of 5 and 6 plus the product of 5 and 20.')
      expect(text).toContain('Choice 3. 20 plus the product of 6 and 5.')
      expect(text).toContain('Choice 4. the product of 5 and 2 plus the product of 5 and 6.')
      expect(text).not.toMatch(/100|30|130|correct/i)
      expect(screen.queryByRole('radio', { checked: true })).toBeNull()
    } finally {
      setNightfallReadAloudEnabled(false)
      vi.unstubAllGlobals()
    }
  })

  it('runs calculation, ordered split reasoning and story without cues, preselection or carried values', async () => {
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'sess-1',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: calcLesson,
    })
    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        correct: true,
        feedback: 'Previous answer correct.',
        solution: '92',
        lesson: reasonLesson,
      })
      .mockResolvedValueOnce({
        done: false,
        correct: true,
        feedback: 'Previous answer correct.',
        solution: 'split,5x20=100,5x6=30',
        lesson: storyLesson,
      })
      .mockResolvedValueOnce({
        done: true,
        correct: true,
        feedback: 'Previous answer correct.',
        lesson: completeLesson,
      })

    const { container } = render(<QuizHost lesson="lantern" />)

    // Intro is separate from the first field and avoids XP or multiplication cues.
    expect(screen.getByRole('heading', { name: 'Check what you know' })).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(container.textContent).not.toMatch(/multiplication|50 xp|countdown/i)

    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    expect(startQuizSession).toHaveBeenCalledWith({ purpose: 'lantern' })

    // 1. Calculation item
    expect(await screen.findByRole('heading', { name: '4 × 23' })).toBeInTheDocument()
    expect(screen.getByText('Independent check · 1 of 3')).toBeInTheDocument()
    expect(screen.queryByRole('img')).toBeNull()
    expect(container.textContent).not.toMatch(/multiplication/i)

    const calcInput = screen.getByRole('textbox', { name: 'Answer' })
    expect(calcInput).toHaveValue('')
    expect(screen.getByText('One whole number')).toBeVisible()
    expect(calcInput).toHaveAttribute('placeholder', '')
    fireEvent.change(calcInput, { target: { value: '92' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    await waitFor(() => expect(submitQuizAnswer).toHaveBeenCalledTimes(1))
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      1,
      'sess-1',
      'arith.mult.double',
      '92',
      expect.any(Number),
      false,
      { question: '4 × 23', clue: false, item_id: 'calc-4x23' },
    )

    // 2. Reasoning item: neutral previous-question status, 4 unmarked radios, no default selected.
    expect(await screen.findByRole('heading', { name: reasonLesson.prompt! })).toBeInTheDocument()
    expect(screen.getByText('Previous answer correct.')).toBeInTheDocument()
    expect(container.textContent).not.toContain('92')
    const radios = screen.getAllByRole('radio')
    expect(radios).toHaveLength(4)
    for (const radio of radios) {
      expect(radio).not.toBeChecked()
    }
    expect(screen.getByRole('radio', { name: '(5 × 6) + (5 × 20)' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: '(20 × 5) + 6' })).toBeVisible()
    expect(screen.getByRole('radio', { name: '20 + (6 × 5)' })).toBeVisible()
    expect(screen.queryByText(/^A\)/)).toBeNull()
    expect(screen.queryByRole('textbox')).toBeNull()

    // Select an expression, type counts, switch expression and confirm old counts are discarded.
    fireEvent.click(screen.getByRole('radio', { name: '(5 × 2) + (5 × 6)' }))
    const wrongFirst = screen.getByRole('textbox', { name: '5 × 2 (lights)' })
    const wrongSecond = screen.getByRole('textbox', { name: '5 × 6 (lights)' })
    expect(wrongFirst).toHaveValue('')
    expect(wrongSecond).toHaveValue('')
    fireEvent.change(wrongFirst, { target: { value: '10' } })
    fireEvent.change(wrongSecond, { target: { value: '30' } })

    fireEvent.click(screen.getByRole('radio', { name: '(5 × 6) + (5 × 20)' }))
    const firstPart = screen.getByRole('textbox', { name: '5 × 6 (lights)' })
    const secondPart = screen.getByRole('textbox', { name: '5 × 20 (lights)' })
    expect(screen.getByText('5 × 6 (lights)')).toBeVisible()
    expect(screen.getByText('5 × 20 (lights)')).toBeVisible()
    expect(firstPart).toHaveValue('')
    expect(secondPart).toHaveValue('')
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeDisabled()

    fireEvent.change(firstPart, { target: { value: '30' } })
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeDisabled()
    fireEvent.change(secondPart, { target: { value: '100' } })
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeEnabled()
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    await waitFor(() => expect(submitQuizAnswer).toHaveBeenCalledTimes(2))
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      2,
      'sess-1',
      'arith.mult.double',
      '',
      expect.any(Number),
      false,
      {
        question: reasonLesson.prompt,
        clue: false,
        item_id: 'reason-5x26',
        choice: 'opt-a',
        counts: ['30', '100'],
      },
    )

    // 3. Story item: unit next to field, neutral previous status, no operation name, no previous values.
    expect(await screen.findByRole('heading', { name: storyLesson.prompt! })).toBeInTheDocument()
    expect(screen.getByText('Previous answer correct.')).toBeInTheDocument()
    expect(screen.getByText('muffins')).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/multiplication|×|100|30/i)
    const storyInput = screen.getByRole('textbox', { name: 'Count (muffins)' })
    expect(storyInput).toHaveValue('')
    expect(storyInput).toHaveAttribute('placeholder', '')

    fireEvent.change(storyInput, { target: { value: '154' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('heading', { name: 'Check complete' })).toBeInTheDocument()
    expect(screen.getByText('You finished this check.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /retake/i })).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('supports clue with and without draft, marks practice unscored and advances to a fresh question', async () => {
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'sess-clue',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: calcLesson,
    })
    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        lesson: {
          ...calcLesson,
          phase: 'practice',
          guidance: 'Split 23 into 20 and 3, find both parts for 4 rows and add them.',
          draft: { answer: '9' },
        },
      })
      .mockResolvedValueOnce({
        done: false,
        lesson: {
          phase: 'question',
          position: 1,
          total: 3,
          item_id: 'calc-4x24',
          prompt: '4 × 24',
        },
      })
      .mockResolvedValueOnce({
        done: false,
        lesson: {
          phase: 'practice',
          position: 1,
          total: 3,
          item_id: 'calc-4x24',
          prompt: '4 × 24',
          guidance: 'Try splitting 24 into 20 and 4.',
        },
      })

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    const input = await screen.findByRole('textbox', { name: 'Answer' })
    fireEvent.change(input, { target: { value: '9' } })
    fireEvent.click(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i }))

    expect(await screen.findByText('This question is now unscored practice.')).toBeInTheDocument()
    expect(screen.getByText(/Split 23 into 20 and 3/)).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Answer' })).toHaveValue('9')
    expect(screen.queryByRole('button', { name: /Need a clue/i })).toBeNull()
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      1,
      'sess-clue',
      'arith.mult.double',
      '9',
      expect.any(Number),
      false,
      { question: '4 × 23', clue: true, item_id: 'calc-4x23' },
    )

    // Practice answer advances to a fresh closed-book question.
    fireEvent.change(screen.getByRole('textbox', { name: 'Answer' }), { target: { value: '92' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('heading', { name: '4 × 24' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Answer' })).toHaveValue('')

    // Clue with blank input sends answer: '' and switches to unscored practice.
    fireEvent.click(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i }))
    expect(await screen.findByText('Try splitting 24 into 20 and 4.')).toBeInTheDocument()
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      3,
      'sess-clue',
      'arith.mult.double',
      '',
      expect.any(Number),
      false,
      { question: '4 × 24', clue: true, item_id: 'calc-4x24' },
    )
  })

  it('retains input on malformed count, 409 reopen, save failure and guards rapid submit', async () => {
    let resolveRapid: ((value: Awaited<ReturnType<typeof submitQuizAnswer>>) => void) | undefined
    const rapidPromise = new Promise<Awaited<ReturnType<typeof submitQuizAnswer>>>((resolve) => {
      resolveRapid = resolve
    })

    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 'sess-err',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: calcLesson,
      })
      .mockResolvedValueOnce({
        session_id: 'sess-err',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: storyLesson,
      })

    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        invalid_count: true,
        error: 'Enter one whole number.',
      })
      .mockRejectedValueOnce(new Error('network blip'))
      .mockRejectedValueOnce(Object.assign(new Error('conflict'), { status: 409 }))
      .mockReturnValueOnce(rapidPromise)

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    const input = await screen.findByRole('textbox', { name: 'Answer' })
    fireEvent.change(input, { target: { value: '4×23' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Enter one whole number.')
    expect(input).toHaveValue('4×23')

    // Ordinary save failure keeps typed work.
    fireEvent.change(input, { target: { value: '92' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/Your work is still here/i)
    expect(input).toHaveValue('92')

    // 409 offers to reopen current check.
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    const reopen = await screen.findByRole('button', { name: 'Reopen check' })
    expect(input).toHaveValue('92')
    fireEvent.click(reopen)

    expect(await screen.findByRole('heading', { name: storyLesson.prompt! })).toBeInTheDocument()
    const storyInput = screen.getByRole('textbox', { name: 'Count (muffins)' })
    fireEvent.change(storyInput, { target: { value: '154' } })

    const submitBtn = screen.getByRole('button', { name: 'Check answer' })
    fireEvent.click(submitBtn)
    fireEvent.click(submitBtn)
    expect(submitQuizAnswer).toHaveBeenCalledTimes(4)

    resolveRapid?.({ done: true, lesson: completeLesson })
    expect(await screen.findByRole('heading', { name: 'Check complete' })).toBeInTheDocument()
  })

  it('renders live routine session on lantern entry, live lantern session on routine entry and warm 409 return', async () => {
    // 1. Live routine session returned on lantern entry renders routine QuizHost.
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'routine-1',
      concept_id: 'arith.add.single',
      concept_name: 'Single-digit addition',
      question: '3 + 5 = ?',
      grading_type: 'numeric',
      done: false,
      questions_total: 4,
      closed_book: true,
    })
    const first = render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    expect(await screen.findByText(/Quiz question 1 of 4/i)).toBeInTheDocument()
    expect(screen.getByText('3 + 5 = ?')).toBeInTheDocument()
    first.unmount()

    // 2. Live lantern session returned on ordinary /goals?quiz=1 renders LanternCheck.
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'lantern-live',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: calcLesson,
    })
    const second = render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    expect(startQuizSession).toHaveBeenLastCalledWith()
    expect(await screen.findByRole('heading', { name: '4 × 23' })).toBeInTheDocument()
    second.unmount()

    // 3. 409 on lantern entry gives warm return to Learn with no bypass.
    vi.mocked(startQuizSession).mockRejectedValueOnce(
      Object.assign(new Error('conflict'), { status: 409, serverMessage: 'Practice a bit more first.' }),
    )
    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    expect(await screen.findByRole('heading', { name: 'Not ready for this check yet' })).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('Practice a bit more first.')
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByRole('button', { name: /try again/i })).toBeNull()
  })

  it('sends exact API payloads and handles HTTP 400 invalid_count and invalid_split without throwing', async () => {
    const actual = await vi.importActual<typeof import('../lib/api')>('../lib/api')
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ session_id: 's1', concept_id: 'arith.mult.double', lesson: calcLesson }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ session_id: 's2', question: '2 + 2', grading_type: 'numeric' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ invalid_split: true, error: 'Enter one whole number for each part.' }), {
          status: 400,
          headers: { 'Content-Type': 'application/json' },
        }),
      )

    try {
      await actual.startQuizSession({ purpose: 'lantern' })
      expect(JSON.parse(String(fetchSpy.mock.calls[0][1]?.body))).toEqual({ purpose: 'lantern' })

      await actual.startQuizSession()
      expect(JSON.parse(String(fetchSpy.mock.calls[1][1]?.body))).toEqual({})

      const badSplit = await actual.submitQuizAnswer('s1', 'arith.mult.double', '', 4.5, false, {
        question: reasonLesson.prompt!,
        clue: false,
        item_id: 'reason-5x26',
        choice: 'opt-a',
        counts: ['100', '3*10'],
      })
      expect(badSplit).toEqual({
        done: false,
        invalid_count: undefined,
        invalid_split: true,
        error: 'Enter one whole number for each part.',
        lesson: undefined,
      })
      const sentBody = JSON.parse(String(fetchSpy.mock.calls[2][1]?.body))
      expect(sentBody).toEqual({
        session_id: 's1',
        concept_id: 'arith.mult.double',
        answer: '',
        elapsed: 4.5,
        dont_know: false,
        question: reasonLesson.prompt,
        clue: false,
        item_id: 'reason-5x26',
        choice: 'opt-a',
        counts: ['100', '3*10'],
      })
      expect(sentBody).not.toHaveProperty('expected')
      expect(sentBody).not.toHaveProperty('correct')
    } finally {
      fetchSpy.mockRestore()
    }
  })

  it('syncs resume=1 into the URL during an active check and clears it on finish without remounting or re-fetching', async () => {
    const prevGrade4 = process.env.MATHUA_GRADE4
    process.env.MATHUA_GRADE4 = '1'
    const origReplaceState = window.history.replaceState.bind(window.history)
    try {
      window.history.replaceState(null, '', '/goals?quiz=1&lesson=lantern')
      vi.mocked(startQuizSession).mockResolvedValueOnce({
        session_id: 'sess-url',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: calcLesson,
      })
      vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
        done: true,
        lesson: { phase: 'complete', position: 1, total: 1 },
      })

      // Mirror Next.js 16 reactive useSearchParams updates when window.history.replaceState runs.
      const { rerender } = render(<QuizHost key="lantern" lesson="lantern" resume={false} />)
      window.history.replaceState = (data: unknown, unused: string, nextUrl?: string | URL | null) => {
        origReplaceState(data, unused, nextUrl)
        const nextResume = new URL(window.location.href).searchParams.get('resume') === '1'
        rerender(<QuizHost key="lantern" lesson="lantern" resume={nextResume} />)
      }

      fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
      await screen.findByRole('textbox', { name: 'Answer' })
      await waitFor(() => expect(window.location.search).toContain('resume=1'))
      // Reactive resume=false -> true must NOT fire a duplicate startQuizSession({ resumeOnly: true }).
      expect(startQuizSession).toHaveBeenCalledTimes(1)

      fireEvent.change(screen.getByRole('textbox', { name: 'Answer' }), { target: { value: '92' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
      await screen.findByRole('heading', { name: 'Check complete' })
      await waitFor(() => expect(window.location.search).not.toContain('resume=1'))
      // Reactive resume=true -> false on completion must keep Check complete mounted (never reset to Start check).
      expect(screen.getByRole('heading', { name: 'Check complete' })).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'Start check' })).toBeNull()
    } finally {
      window.history.replaceState = origReplaceState
      if (prevGrade4 === undefined) delete process.env.MATHUA_GRADE4
      else process.env.MATHUA_GRADE4 = prevGrade4
    }
  })
})
