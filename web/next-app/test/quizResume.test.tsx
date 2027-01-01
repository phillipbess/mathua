import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, renderHook, screen, fireEvent, waitFor, act } from '@testing-library/react'
import { useLayoutEffect, useRef } from 'react'
import { useScratchUndo } from '../components/nightfall/LessonTools'
import QuizHost from '../app/goals/QuizHost'
import { readLocalQuizDraft, useQuizDraft } from '../app/goals/useQuizDraft'
import {
  saveQuizDraft,
  skipQuizQuestion,
  startQuizSession,
  submitQuizAnswer,
  type LanternCheckState,
} from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
    saveQuizDraft: vi.fn(),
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

const flaggedCalc: LanternCheckState = {
  phase: 'question',
  position: 1,
  total: 3,
  work_id: 'w-calc-1',
  item_id: 'calc-4x23',
  prompt: '4 × 23',
}

const flaggedSplit: LanternCheckState = {
  phase: 'question',
  position: 2,
  total: 3,
  work_id: 'w-split-2',
  item_id: 'reason-5x26',
  prompt: 'There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?',
  unit: 'lights',
  options: [
    { id: 'opt-1', terms: ['5 × 6', '5 × 20'] },
    { id: 'opt-2', terms: ['5 × 2', '5 × 6'] },
  ],
}

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

// Exercise the first edit in the commit that exposes a question. Waiting
// for passive effects first masks a dropped edit or a write to the old ID.
function FirstEdit({ workId }: { workId: string }) {
  const { queueDraft, saveStatus } = useQuizDraft({
    sessionId: 'new-check', workId, active: Boolean(workId), initialPending: false,
    initialDraft: { answer: '', scratch: 'earlier' },
  })
  useLayoutEffect(() => {
    if (workId && workId !== 'previous') queueDraft({ answer: '12', scratch: 'new work' })
  }, [workId, queueDraft])
  return <output>{saveStatus}</output>
}

describe('Resume UI recovery for lesson checks and routine quizzes', () => {
  it.each(['', 'previous'])('binds the first edit after opening from "%s" to the displayed question', async previous => {
    vi.mocked(saveQuizDraft).mockResolvedValue({ saved: true })
    const view = render(<FirstEdit workId={previous} />)
    view.rerender(<FirstEdit workId="current" />)
    expect(readLocalQuizDraft('new-check', 'previous')).toBeNull()
    expect(readLocalQuizDraft('new-check', 'current')).toMatchObject({ answer: '12', scratch: 'new work' })
    expect(screen.getByRole('status')).toHaveTextContent('saving')
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('saved'))
    expect(saveQuizDraft).toHaveBeenCalledExactlyOnceWith('new-check', 'current', { answer: '12', scratch: 'new work' })
  })

  it('can undo a first scratch edit without carrying history from the last question', () => {
    const apply = vi.fn()
    const { result, rerender } = renderHook(({ id }) => {
      const scratch = useScratchUndo('notes on ' + id, id, apply)
      const edited = useRef(false)
      useLayoutEffect(() => {
        if (id === 'next' && !edited.current) {
          edited.current = true
          scratch.recordChange('first edit')
        }
      }, [id, scratch])
      return scratch
    }, { initialProps: { id: 'old' } })
    act(() => result.current.recordChange('last edit'))
    rerender({ id: 'next' })
    expect(result.current.canUndo).toBe(true)
    act(() => result.current.undo())
    expect(apply).toHaveBeenLastCalledWith('notes on next')
    expect(result.current.canUndo).toBe(false)
  })

  it('does not claim the first edit is saved when browser and server writes fail', async () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('denied') })
    vi.mocked(saveQuizDraft).mockRejectedValue(new Error('offline'))
    const view = render(<FirstEdit workId="" />)
    view.rerender(<FirstEdit workId="first" />)
    expect(screen.getByRole('status')).toHaveTextContent('saving')
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('unsaved'))
  })

  it('stops an older tab when the same question has a newer draft, ignoring acknowledgements', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      vi.mocked(startQuizSession).mockResolvedValueOnce({
        session_id: 'sess-L1', concept_id: 'arith.mult.double', done: false, lesson: flaggedCalc,
      })
      render(<QuizHost lesson="lantern" />)
      fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
      const input = await screen.findByRole('textbox', { name: 'Answer' })
      const key = 'mathua:quiz:draft:sess-L1:w-calc-1'
      fireEvent(window, new StorageEvent('storage', { key, newValue: null }))
      fireEvent(window, new StorageEvent('storage', { key: key + '2', newValue: '{}' }))
      expect(input).toBeVisible()
      fireEvent(window, new StorageEvent('storage', { key, newValue: '{"answer":"92"}' }))
      expect(screen.queryByRole('textbox', { name: 'Answer' })).toBeNull()
      expect(screen.getByText(/draft changed in another tab/i)).toBeVisible()
      expect(submitQuizAnswer).not.toHaveBeenCalled()
    } finally { vi.unstubAllEnvs() }
  })

  it('retires only the question advanced in another tab before more work is entered', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    try {
      vi.mocked(startQuizSession).mockResolvedValueOnce({
        session_id: 'sess-L1', concept_id: 'arith.mult.double', done: false, lesson: flaggedCalc,
      }).mockResolvedValueOnce({
        session_id: 'sess-L1', concept_id: 'arith.mult.double', done: false, lesson: flaggedSplit,
      })
      render(<QuizHost lesson="lantern" />)
      fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
      const input = await screen.findByRole('textbox', { name: 'Answer' })
      const advance = (key: string) => fireEvent(window, new StorageEvent('storage', {
        key: 'mathua:quiz:advanced', newValue: key,
      }))
      advance('sess-L2:w-calc-1')
      expect(input).toBeVisible()
      fireEvent.change(input, { target: { value: '9' } })
      advance('sess-L1:w-calc-1')
      expect(screen.queryByRole('textbox', { name: 'Answer' })).toBeNull()
      expect(submitQuizAnswer).not.toHaveBeenCalled()
      fireEvent.click(screen.getByRole('button', { name: 'Check saved progress' }))
      expect(await screen.findByRole('heading', { name: flaggedSplit.prompt! })).toBeVisible()
      expect(saveQuizDraft).not.toHaveBeenCalled()
    } finally {
      vi.unstubAllEnvs()
    }
  })

  it('restores server draft without blank overwrite, syncs edits, echoes work_id and clears acknowledged local draft', async () => {
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'sess-L1',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: {
        ...flaggedCalc,
        draft: { answer: '9', scratch: '4x20=80' },
      },
    })
    vi.mocked(saveQuizDraft).mockResolvedValue({ saved: true })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      done: false,
      correct: true,
      feedback: 'Previous answer correct.',
      lesson: flaggedSplit,
    })

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    const input = await screen.findByRole('textbox', { name: 'Answer' })
    expect(input).toHaveValue('9')
    expect(screen.getByLabelText(/Scratch work \(optional, not graded\)/i)).toHaveValue('4x20=80')

    // Opening with a server draft must not fire an initial blank overwrite.
    await new Promise(resolve => setTimeout(resolve, 350))
    expect(saveQuizDraft).not.toHaveBeenCalled()

    // Editing writes locally immediately and syncs via saveQuizDraft, then clears localStorage on ack.
    fireEvent.change(input, { target: { value: '92' } })
    const key = 'mathua:quiz:draft:sess-L1:w-calc-1'
    expect(localStorage.getItem(key)).toContain('"answer":"92"')

    await waitFor(() => expect(saveQuizDraft).toHaveBeenCalledWith('sess-L1', 'w-calc-1', {
      answer: '92',
      scratch: '4x20=80',
    }))
    await waitFor(() => expect(localStorage.getItem(key)).toBeNull())
    expect(screen.getByText('Draft saved')).toBeInTheDocument()

    // Submitting echoes work_id and question at top level and advances to the next work_id.
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('heading', { name: flaggedSplit.prompt! })).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Choose an expression. Enter one whole number for each part.' })).toBeVisible()
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeDisabled()
    expect(submitQuizAnswer).toHaveBeenCalledWith(
      'sess-L1',
      'arith.mult.double',
      '92',
      expect.any(Number),
      false,
      { question: '4 × 23', clue: false, work_id: 'w-calc-1', item_id: 'calc-4x23' },
    )
  })

  it('ignores late draft replies after advancing and handles stale 409 draft cleanly on split items', async () => {
    let resolveLateDraft: ((res: { saved: boolean; stale?: boolean }) => void) | undefined
    const lateDraft = new Promise<{ saved: boolean; stale?: boolean }>(resolve => {
      resolveLateDraft = resolve
    })

    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'sess-L2',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: flaggedSplit,
    })
    vi.mocked(saveQuizDraft).mockReturnValueOnce(lateDraft)
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      done: false,
      lesson: {
        ...flaggedSplit,
        phase: 'practice',
        work_id: 'w-split-practice',
        guidance: 'Try breaking 26 into 20 and 6.',
        draft: { choice: 'opt-1', counts: ['30', ''] },
      },
    })

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    fireEvent.click(await screen.findByRole('radio', { name: '(5 × 6) + (5 × 20)' }))
    fireEvent.change(screen.getByRole('textbox', { name: '5 × 6 (lights)' }), { target: { value: '30' } })

    await waitFor(() => expect(saveQuizDraft).toHaveBeenCalledTimes(1))

    // Clue advances to a new work_id while the old draft save is still in flight.
    fireEvent.click(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i }))
    expect(await screen.findByText('This question is now unscored practice.')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: '5 × 6 (lights)' })).toHaveValue('30')

    // Late stale response for the previous work_id must not mutate current inputs.
    await act(async () => {
      resolveLateDraft?.({ saved: false, stale: true })
      await Promise.resolve()
    })
    expect(screen.getByRole('textbox', { name: '5 × 6 (lights)' })).toHaveValue('30')
    expect(screen.getByText('This question is now unscored practice.')).toBeInTheDocument()
  })

  it('preserves unsent offline edits across reload, syncs on reconnect and isolates profiles by work_id', async () => {
    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 'sess-off',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: flaggedCalc,
      })
      .mockResolvedValueOnce({
        session_id: 'sess-off',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: flaggedCalc,
      })
      .mockResolvedValueOnce({
        session_id: 'sess-other-profile',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: { ...flaggedCalc, work_id: 'w-other-profile' },
      })

    vi.mocked(saveQuizDraft)
      .mockRejectedValueOnce(new Error('offline'))
      .mockRejectedValueOnce(new Error('still offline'))
      .mockResolvedValueOnce({ saved: true })

    // 1. User types while disconnected; draft remains pending locally.
    const first = render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    const input = await screen.findByRole('textbox', { name: 'Answer' })
    fireEvent.change(input, { target: { value: ' 92' } })
    fireEvent.click(screen.getByRole('button', { name: 'Scratch work' }))
    fireEvent.change(screen.getByLabelText(/Scratch work \(optional, not graded\)/i), { target: { value: '80 + 12' } })

    await waitFor(() => expect(screen.getByText(/waiting to sync/i)).toBeInTheDocument())
    expect(localStorage.getItem('mathua:quiz:draft:sess-off:w-calc-1')).toContain('"answer":" 92"')
    first.unmount()

    // 2. Reload for the same session and work_id restores exact untrimmed local input and retries on reconnect.
    const reloaded = render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    const restoredInput = await screen.findByRole('textbox', { name: 'Answer' })
    expect(restoredInput).toHaveValue(' 92')
    expect(screen.getByLabelText(/Scratch work \(optional, not graded\)/i)).toHaveValue('80 + 12')
    await waitFor(() => expect(saveQuizDraft).toHaveBeenCalledTimes(2))

    window.dispatchEvent(new Event('online'))
    await waitFor(() => expect(saveQuizDraft).toHaveBeenCalledTimes(3))
    await waitFor(() => expect(localStorage.getItem('mathua:quiz:draft:sess-off:w-calc-1')).toBeNull())
    expect(screen.getByText('Draft saved')).toBeInTheDocument()
    reloaded.unmount()

    // 3. Another profile/work_id never sees the first profile's local draft.
    localStorage.setItem('mathua:quiz:draft:sess-off:w-calc-1', JSON.stringify({ answer: '99', scratch: 'private' }))
    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))
    expect(await screen.findByRole('textbox', { name: 'Answer' })).toHaveValue('')
  })

  it('reopens an uncertain lesson submission via resume_session_id, locks actions until confirmed, handles failed check and clears prior local entry on new work_id or 410', async () => {
    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 'sess-uncertain',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: flaggedCalc,
      })
      .mockRejectedValueOnce(new Error('still disconnected'))
      .mockResolvedValueOnce({
        session_id: 'sess-uncertain',
        concept_id: 'arith.mult.double',
        done: false,
        lesson: flaggedSplit,
      })
      .mockRejectedValueOnce(
        Object.assign(new Error('gone'), { status: 410, serverMessage: 'This check already finished.' }),
      )

    vi.mocked(submitQuizAnswer)
      .mockRejectedValueOnce(new Error('reply lost'))
      .mockRejectedValueOnce(new Error('reply lost again'))

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    const input = await screen.findByRole('textbox', { name: 'Answer' })
    fireEvent.change(input, { target: { value: '92' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(/could not be confirmed/i)
    expect(input).toHaveValue('92')
    expect(localStorage.getItem('mathua:quiz:draft:sess-uncertain:w-calc-1')).toContain('"answer":"92"')

    // While uncertain, Check answer, Enter and Clue are all blocked.
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeDisabled()
    expect(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i })).toBeDisabled()
    fireEvent.keyDown(input, { key: 'Enter' })
    fireEvent.click(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i }))
    expect(submitQuizAnswer).toHaveBeenCalledTimes(1)

    // If Check saved progress itself fails, recovery stays reachable with visible feedback.
    fireEvent.click(screen.getByRole('button', { name: 'Check saved progress' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(/Could not check your saved progress yet/i)
    expect(screen.getByRole('button', { name: 'Check saved progress' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeDisabled()

    // Retry Check saved progress succeeds with a different work_id and clears the prior local draft.
    fireEvent.click(screen.getByRole('button', { name: 'Check saved progress' }))
    expect(startQuizSession).toHaveBeenNthCalledWith(3, { resume_session_id: 'sess-uncertain' })
    expect(await screen.findByRole('heading', { name: flaggedSplit.prompt! })).toBeInTheDocument()
    expect(localStorage.getItem('mathua:quiz:draft:sess-uncertain:w-calc-1')).toBeNull()
    expect(submitQuizAnswer).toHaveBeenCalledTimes(1)

    // Second lost reply followed by 410 clears the prior split local entry and shows calm expired screen.
    fireEvent.click(screen.getByRole('radio', { name: '(5 × 6) + (5 × 20)' }))
    fireEvent.change(screen.getByRole('textbox', { name: '5 × 6 (lights)' }), { target: { value: '30' } })
    fireEvent.change(screen.getByRole('textbox', { name: '5 × 20 (lights)' }), { target: { value: '100' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('button', { name: 'Check saved progress' })).toBeEnabled()
    expect(localStorage.getItem('mathua:quiz:draft:sess-uncertain:w-split-2')).not.toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Check saved progress' }))
    expect(await screen.findByRole('heading', { name: 'This check has already ended' })).toBeInTheDocument()
    expect(localStorage.getItem('mathua:quiz:draft:sess-uncertain:w-split-2')).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('recovers flagged routine quiz across clue with scratch, model, skip, uncertain lock and 410, and never claims device-saved when storage throws', async () => {
    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 'sess-routine',
        concept_id: 'arith.mult.double',
        concept_name: 'Multiplication',
        question: '25 × 6',
        grading_type: 'numeric',
        done: false,
        grade4: true,
        closed_book: true,
        questions_total: 2,
        work_id: 'w-r1',
        draft: { answer: '12', scratch: '6x20' },
      })
      .mockRejectedValueOnce(new Error('offline during check'))
      .mockRejectedValueOnce(Object.assign(new Error('gone'), { status: 410 }))

    vi.mocked(saveQuizDraft).mockRejectedValue(new Error('offline'))

    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        work_id: 'w-r1-practice',
        practice: { rows: 6, columns: 25, draft: '12', model: false },
        draft: { answer: '12' },
      })
      .mockResolvedValueOnce({
        done: false,
        work_id: 'w-r1-model',
        practice: { rows: 6, columns: 25, draft: '12', model: true },
        practice_correct: false,
        solution: '150',
      })
      .mockRejectedValueOnce(new Error('timeout'))

    vi.mocked(skipQuizQuestion).mockResolvedValueOnce({
      done: false,
      concept_id: 'arith.add.triple',
      concept_name: 'Addition',
      question: '120 + 18 = ?',
      grading_type: 'numeric',
      work_id: 'w-r2',
    })

    // Simulate disabled localStorage to verify honest status and graceful fallback.
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('denied') })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('denied') })
    vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => { throw new Error('denied') })

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))

    const input = await screen.findByLabelText('Your answer')
    expect(input).toHaveValue('12')
    const scratchBox = screen.getByLabelText(/Scratch work \(optional, not graded\)/i)
    expect(scratchBox).toHaveValue('6x20')

    // Edit scratch while storage throws and draft sync fails: never claim saved on this device or Scratch work (saved).
    fireEvent.change(scratchBox, { target: { value: '6x20 + 6x5' } })
    fireEvent.click(screen.getByRole('button', { name: 'Hide scratch work' }))
    expect(screen.getByRole('button', { name: 'Scratch work (unsaved)' })).toBeInTheDocument()
    await waitFor(() => expect(screen.getByText(/Draft not saved yet/i)).toBeInTheDocument())
    expect(screen.queryByText(/saved on this device/i)).toBeNull()

    // Clue click before debounce includes latest scratch at top level.
    fireEvent.click(screen.getByRole('button', { name: /show a clue/i }))
    expect(await screen.findByText(/Let’s practice together/i)).toBeInTheDocument()
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      1,
      'sess-routine',
      'arith.mult.double',
      '12',
      expect.any(Number),
      false,
      { question: '25 × 6', clue: true, work_id: 'w-r1', scratch: '6x20 + 6x5' },
    )

    // Practice submit transitions to model with new work_id; skip echoes model work_id.
    fireEvent.change(screen.getByLabelText('Your answer'), { target: { value: '123' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    const contBtn = await screen.findByRole('button', { name: 'Continue without scoring' })
    fireEvent.click(contBtn)

    expect(await screen.findByText('120 + 18 = ?')).toBeInTheDocument()
    expect(skipQuizQuestion).toHaveBeenCalledWith('sess-routine', { work_id: 'w-r1-model' })

    // Uncertain submit on question 2 locks submit, Enter and I don't know even after editing.
    const q2Input = screen.getByLabelText('Your answer')
    fireEvent.change(q2Input, { target: { value: '138' } })
    fireEvent.click(screen.getByRole('button', { name: /check answer/i }))
    const checkBtn = await screen.findByRole('button', { name: 'Check saved progress' })
    expect(screen.getByRole('button', { name: /check answer/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /I don't know/i })).toBeDisabled()

    fireEvent.change(q2Input, { target: { value: '139' } })
    fireEvent.keyDown(q2Input, { key: 'Enter' })
    expect(submitQuizAnswer).toHaveBeenCalledTimes(3)

    // Failed Check saved progress keeps recovery reachable with alert feedback; retry gets 410 and exits cleanly.
    fireEvent.click(checkBtn)
    expect(await screen.findByRole('alert')).toHaveTextContent(/Could not check your saved progress yet/i)
    expect(screen.getByRole('button', { name: 'Check saved progress' })).toBeEnabled()

    fireEvent.click(screen.getByRole('button', { name: 'Check saved progress' }))
    expect(startQuizSession).toHaveBeenNthCalledWith(3, { resume_session_id: 'sess-routine' })
    expect(await screen.findByText('This quiz has already ended')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('sends latest scratch on lesson clue before debounce and lets pending edits sync after invalid_count', async () => {
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'sess-scratch-clue',
      concept_id: 'arith.mult.double',
      done: false,
      lesson: flaggedCalc,
    })
    vi.mocked(saveQuizDraft).mockResolvedValue({ saved: true })
    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        invalid_count: true,
        error: 'Enter one whole number.',
      })
      .mockResolvedValueOnce({
        done: false,
        lesson: {
          ...flaggedCalc,
          phase: 'practice',
          work_id: 'w-calc-practice',
          guidance: 'Break 23 into 20 and 3.',
          draft: { answer: '4×23', scratch: '4x20=80 and 4x3=12' },
        },
      })

    render(<QuizHost lesson="lantern" />)
    fireEvent.click(screen.getByRole('button', { name: 'Start check' }))

    const input = await screen.findByRole('textbox', { name: 'Answer' })
    fireEvent.change(input, { target: { value: '4×23' } })
    fireEvent.click(screen.getByRole('button', { name: 'Scratch work' }))
    fireEvent.change(screen.getByLabelText(/Scratch work \(optional, not graded\)/i), { target: { value: '4x20=80' } })

    // Submit immediately before debounce -> invalid_count must leave pending edits able to sync.
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Enter one whole number.')

    await waitFor(() => expect(saveQuizDraft).toHaveBeenCalledWith('sess-scratch-clue', 'w-calc-1', {
      answer: '4×23',
      scratch: '4x20=80',
    }))

    // Edit scratch and click clue immediately before debounce -> top-level scratch travels in clue POST.
    fireEvent.change(screen.getByLabelText(/Scratch work \(optional, not graded\)/i), { target: { value: '4x20=80 and 4x3=12' } })
    fireEvent.click(screen.getByRole('button', { name: /Need a clue\? Switch to unscored practice/i }))

    expect(await screen.findByText('This question is now unscored practice.')).toBeInTheDocument()
    expect(submitQuizAnswer).toHaveBeenNthCalledWith(
      2,
      'sess-scratch-clue',
      'arith.mult.double',
      '4×23',
      expect.any(Number),
      false,
      {
        question: '4 × 23',
        clue: true,
        work_id: 'w-calc-1',
        item_id: 'calc-4x23',
        scratch: '4x20=80 and 4x3=12',
      },
    )
  })

  it('sends resume_session_id, draft keepalive, work_id skip and disables blind retries on work_id submit in api.ts', async () => {
    const actual = await vi.importActual<typeof import('../lib/api')>('../lib/api')
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ session_id: 's-9', work_id: 'w-9', question: '2 + 2', grading_type: 'numeric' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ saved: true }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ error: 'stale work' }), {
          status: 409,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ error: 'temporary failure' }), {
          status: 500,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ done: true }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )

    await actual.startQuizSession({ resume_session_id: 's-9' })
    expect(JSON.parse(String(fetchSpy.mock.calls[0][1]?.body))).toEqual({ resume_session_id: 's-9' })

    const saved = await actual.saveQuizDraft('s-9', 'w-9', { answer: '4', scratch: '2+2' })
    expect(saved).toEqual({ saved: true })
    expect(String(fetchSpy.mock.calls[1][0])).toContain('/api/quiz/draft')
    expect(fetchSpy.mock.calls[1][1]?.keepalive).toBe(true)
    expect(JSON.parse(String(fetchSpy.mock.calls[1][1]?.body))).toEqual({
      session_id: 's-9',
      work_id: 'w-9',
      draft: { answer: '4', scratch: '2+2' },
    })

    const stale = await actual.saveQuizDraft('s-9', 'w-old', { answer: '3' })
    expect(stale).toEqual({ saved: false, stale: true })

    // Graded submit with work_id must NOT blind-retry on 500 (exactly 1 fetch call).
    const callsBeforeSubmit = fetchSpy.mock.calls.length
    await expect(
      actual.submitQuizAnswer('s-9', 'arith.mult.double', '92', 3.5, false, {
        question: '4 × 23',
        clue: false,
        work_id: 'w-9',
      }),
    ).rejects.toThrow()
    expect(fetchSpy.mock.calls.length - callsBeforeSubmit).toBe(1)
    expect(JSON.parse(String(fetchSpy.mock.calls[callsBeforeSubmit][1]?.body))).toEqual({
      session_id: 's-9',
      concept_id: 'arith.mult.double',
      answer: '92',
      elapsed: 3.5,
      dont_know: false,
      question: '4 × 23',
      clue: false,
      work_id: 'w-9',
    })

    await actual.skipQuizQuestion('s-9', { work_id: 'w-9' })
    expect(JSON.parse(String(fetchSpy.mock.calls[callsBeforeSubmit + 1][1]?.body))).toEqual({
      session_id: 's-9',
      work_id: 'w-9',
    })
  })

  it('surfaces 409 cooldown serverMessage, updates pruned questions_total on advance and shows saved done summary', async () => {
    const cooldownErr = Object.assign(new Error('409'), {
      status: 409,
      serverMessage: 'Good place to take a short break on this topic. Your work is saved and you can come back fresh later.',
    })
    vi.mocked(startQuizSession)
      .mockResolvedValueOnce({
        session_id: 's-r1b',
        grade4: true,
        work_id: 'w-add-1',
        concept_id: 'arith.add.single',
        concept_name: 'Single-digit addition',
        question: '4 + 2 = ?',
        grading_type: 'numeric',
        closed_book: true,
        questions_total: 4,
        position: 1,
        answered: 0,
        correct_count: 0,
      })
      .mockResolvedValueOnce({
        session_id: 's-r1b',
        done: true,
        grade4: true,
        answered: 1,
        correct_count: 1,
      })
    vi.mocked(submitQuizAnswer)
      .mockResolvedValueOnce({
        done: false,
        correct: true,
        feedback: 'Correct!',
        concept_id: 'arith.add.single',
        concept_name: 'Single-digit addition',
        question: '3 + 5 = ?',
        grading_type: 'numeric',
        work_id: 'w-add-2',
        questions_total: 2,
      })
      .mockRejectedValueOnce(cooldownErr)

    render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    await screen.findByText('4 + 2 = ?')
    expect(screen.getByText(/quiz question 1 of 4/i)).toBeTruthy()

    const input = screen.getByRole('textbox')
    fireEvent.change(input, { target: { value: '6' } })
    fireEvent.click(screen.getByRole('button', { name: /check/i }))
    await screen.findByRole('button', { name: /next/i })
    fireEvent.click(screen.getByRole('button', { name: /next/i }))
    await screen.findByText('3 + 5 = ?')
    expect(screen.getByText(/quiz question 2 of 2/i)).toBeTruthy()

    const input2 = screen.getByRole('textbox')
    fireEvent.change(input2, { target: { value: '8' } })
    fireEvent.click(screen.getByRole('button', { name: /check/i }))
    await screen.findByText(/good place to take a short break on this topic/i)
    fireEvent.click(screen.getByRole('button', { name: /check saved progress/i }))
    await screen.findByText(/check complete/i)
    expect(screen.getByRole('link', { name: /keep learning/i }).getAttribute('href')).toBe('/learn')
  })

  it('treats 410 on resume-only reload as a closed quiz with Back to Learn', async () => {
    const prevFlag = process.env.MATHUA_GRADE4
    process.env.MATHUA_GRADE4 = '1'
    try {
      const closedErr = Object.assign(new Error('410'), {
        status: 410,
        serverMessage: 'That check has closed. Return to Learn.',
      })
      vi.mocked(startQuizSession).mockRejectedValueOnce(closedErr)

      render(<QuizHost resume />)
      await screen.findByText(/this quiz has already ended/i)
      expect(screen.getByText(/that check has closed\. return to learn\./i)).toBeTruthy()
      expect(screen.getByRole('link', { name: /back to learn/i }).getAttribute('href')).toBe('/learn')
    } finally {
      process.env.MATHUA_GRADE4 = prevFlag
    }
  })
})
