import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Scratch } from '../components/nightfall/Scratch'
import LearnStepper from '../components/LearnStepper'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'
import { answerValue, findMathField, typeAnswer } from './helpers/answerInput'

vi.mock('next/link', () => ({
  default: ({ children, href, ...rest }: { children: React.ReactNode; href: string }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('../lib/api', async importOriginal => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getLessonKPs: vi.fn(),
    getLessonReadiness: vi.fn(),
    getLessonPractice: vi.fn(),
    getNext: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getLessonState: vi.fn(),
    saveLessonState: vi.fn(),
    clearLessonState: vi.fn(),
  }
})

vi.mock('../lib/auth', async importOriginal => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...mod,
    getToken: vi.fn(),
    getGuestId: vi.fn(),
    getUserInfo: vi.fn(),
  }
})

const kpsPayload = {
  concept_id: 'arith.add.four_digit',
  diagram: '/diagrams/arithmetic/add-four-digit-nightfall.svg',
  diagram_alt: 'Place-value chart for 2,648 plus 1,527 equals 4,175.',
  kps: [
    {
      ordinal: 1,
      label: 'Add four-digit numbers by place value',
      think_prompt: 'Before adding 2,648 + 1,527, which columns will need a trade?',
      diagram_first: true,
      worked_example: 'Follow the place-value chart above for 2,648 + 1,527 = 4,175.',
      subgoals: ['Line up ones, tens, hundreds and thousands'],
      assets: [],
    },
    {
      ordinal: 2,
      label: 'Count column trades across places',
      worked_example: 'Check right to left for trades.',
      subgoals: ['Check ones, tens and hundreds'],
      assets: [],
    },
    {
      ordinal: 3,
      label: 'Estimate four-digit sums',
      worked_example: 'Round each addend first.',
      subgoals: ['Round to nearest hundred'],
      assets: [],
    },
  ],
}

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
  Element.prototype.scrollIntoView = vi.fn()
  vi.stubEnv('MATHUA_GRADE4', '1')
  vi.mocked(auth.getToken).mockReturnValue('tok')
  vi.mocked(auth.getUserInfo).mockReturnValue({ student_id: 'stu-1' } as ReturnType<typeof auth.getUserInfo>)
  vi.mocked(auth.getGuestId).mockReturnValue('stu-1')
  vi.mocked(api.getLessonKPs).mockResolvedValue(kpsPayload as never)
  vi.mocked(api.getLessonReadiness).mockResolvedValue({ eligible: true, state: 'unlocked', prerequisites: [] } as never)
  vi.mocked(api.saveLessonState).mockResolvedValue(true)
  vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
})

afterEach(() => {
  vi.unstubAllEnvs()
  localStorage.clear()
})

describe('Nightfall LearnStepper resume and UX', () => {
  it('shows a same-day finished round from the server without local storage or mastery credit', async () => {
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: '1234 + 2345' }] } as never)
    const now = Date.now()
    for (const offset of [0, -86400000, 86400000]) {
      vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, roundFinishedAt: new Date(now + offset).toISOString() })
      const view = render(<LearnStepper conceptId="arith.add.four_digit" />)
      await screen.findByText(/Section 1 of 3/)
      expect(Boolean(screen.queryByText(/You finished this round/))).toBe(offset === 0)
      expect(screen.queryByText(/already learned/)).toBeNull()
      expect(api.submitStudyAnswer).not.toHaveBeenCalled()
      view.unmount()
    }
  })

  it('never ends a lesson when the next question fails to load', async () => {
    vi.mocked(api.getLessonKPs).mockResolvedValue({ ...kpsPayload, kps: kpsPayload.kps.slice(0, 1) })
    let state: api.Grade4LessonState | null = {
      concept_id: 'arith.add.four_digit', kp_index: 0, answered: 1, correct: 1, consecutive: 1,
      pending_question: { question: '2648 + 1527' },
    }
    vi.mocked(api.getLessonState).mockImplementation(async () => ({ authoritative: true, state }))
    vi.mocked(api.saveLessonState).mockImplementation(async value => { state = value; return true })
    vi.mocked(api.getLessonPractice).mockResolvedValueOnce({ questions: [] } as never)
      .mockRejectedValueOnce(new Error('connection interrupted'))
      .mockResolvedValue({ questions: [{ question: '2415 + 3727' }] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({ correct: false, expected_answer: '4175', diagnosis: 'Try another trade.' } as never)
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '4174' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const retry = await screen.findByRole('button', { name: 'Load next question' }, { timeout: 2500 })
    expect(screen.queryByRole('region', { name: 'Lesson complete' })).toBeNull()
    expect(api.clearLessonState).not.toHaveBeenCalled()
    fireEvent.click(retry)
    expect(await screen.findByText('2415 + 3727')).toBeVisible()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('uses each decimal question format when a count and a number line share a batch', async () => {
    const line = 'A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 7 steps past 0.0?'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [
      { question: 'How many tenths equal 0.30? (enter a number)', answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
      { question: line, answer_hint: 'Write a decimal.', answer_input_mode: 'text' },
      { question: 'How many hundredths equal 0.5?', answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
      { question: 'How many tenths equal 0.6?', answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
    ] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ correct: true, expected_answer: '3' } as never)
    render(<LearnStepper conceptId="arith.dec.intro" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    await screen.findByText('Answer with a whole number.')
    typeAnswer(await findMathField(), '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(line)
    expect(screen.getByText('Write a decimal.')).toBeVisible()
    expect(screen.queryByText('Answer with a whole number.')).toBeNull()
  })

  it('keeps recent corrections in their own section across a section change and reload', async () => {
    const concept = 'arith.add.four_digit'
    const problem = (question: string) => ({ question, answer_input_mode: 'numeric' as const })
    const miss = '1012 + 1212 = ?'
    const firstRight = '1122 + 2201 = ?'
    const finalRight = '1302 + 2411 = ?'
    const pending = 'How many trades in 1245 + 2026?'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true,
      state: { concept_id: concept, kp_index: 0, answered: 0, correct: 0, consecutive: 0, pending_question: problem(miss) },
    })
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({ questions: [problem(firstRight), problem(finalRight)] } as never)
      .mockResolvedValue({ questions: [problem(pending)] } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, expected_answer: '2224', explanation: 'Look at the hundreds column.' } as never)
      .mockResolvedValueOnce({ correct: true, expected_answer: '3323', explanation: 'Ones first.' } as never)
      .mockResolvedValueOnce({ correct: true, expected_answer: '3713', explanation: 'Next, the tens.' } as never)
    const first = render(<LearnStepper conceptId={concept} />)
    for (const [prompt, value] of [[miss, '2324'], [firstRight, '3323'], [finalRight, '3713']]) {
      await screen.findByText(prompt)
      fireEvent.change(screen.getByLabelText('Your answer'), { target: { value } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    }
    await screen.findByText(pending)
    expect(document.querySelector('[data-feedback-card="miss"]')).toHaveTextContent('Look at the hundreds column.')
    first.unmount()
    const saved = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    expect(saved).toMatchObject({ kp_index: 1, answered: 3, correct: 2, consecutive: 0 })
    expect(JSON.stringify(saved)).not.toContain('2324')
    expect(JSON.stringify(saved)).not.toContain('hundreds column')
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: saved, clientSeq: saved.client_seq ?? 0 })
    const reopened = render(<LearnStepper conceptId={concept} />)
    await screen.findByText(pending)
    const correction = document.querySelector('[data-feedback-card="miss"]')
    expect(correction).toHaveTextContent('Look at the hundreds column.')
    expect(document.querySelectorAll('[data-feedback-card="miss"]')).toHaveLength(1)
    expect(screen.getByLabelText('Your answer')).toHaveValue('')
    expect(screen.queryByTestId('second-miss-scaffold')).toBeNull()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(3)
    reopened.unmount()

    // A different pending assignment with the same totals cannot inherit the local explanation.
    const other = 'How many trades in 1345 + 2026?'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true,
      state: { ...saved, pending_question: problem(other) }, clientSeq: saved.client_seq ?? 0 })
    render(<LearnStepper conceptId={concept} />)
    await screen.findByText(other)
    expect(document.querySelector('[data-feedback-card="miss"]')).toBeNull()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(3)
  })

  it('restores a correction alongside the successful recovery after a reload', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true,
      state: { concept_id: 'arith.add.four_digit', kp_index: 0, answered: 0, correct: 0, consecutive: 0,
        pending_question: { question: '6343 + 3564 = ?', answer_input_mode: 'numeric' } },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [
      { question: '4319 + 4500 = ?', answer_input_mode: 'numeric' },
      { question: '6318 + 1123 = ?', answer_input_mode: 'numeric' },
    ] } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: false, expected_answer: '9907', explanation: 'Trade ten tens.' } as never)
      .mockResolvedValueOnce({ correct: true, expected_answer: '8819', explanation: 'Add each column.' } as never)
    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    for (const [question, value] of [['6343 + 3564 = ?', '9897'], ['4319 + 4500 = ?', '8819']]) {
      await screen.findByText(question)
      fireEvent.change(screen.getAllByLabelText('Your answer').at(-1)!, { target: { value } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    }
    await screen.findByText('6318 + 1123 = ?')
    first.unmount()
    const saved = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: saved, clientSeq: saved.client_seq ?? 0 })
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    await screen.findByText('6318 + 1123 = ?')
    expect(document.querySelector('[data-feedback-card="miss"]')).toHaveTextContent('Trade ten tens.')
    expect(document.querySelector('[data-feedback-card="correct"]')).toHaveTextContent('Add each column.')
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2)
  })

  it('keeps Show why open only for the same resumed section and learner', async () => {
    sessionStorage.clear()
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      state: { concept_id: 'arith.add.four_digit', kp_index: 0, answered: 0, correct: 0, consecutive: 0,
        pending_question: { question: '1234 + 2345 = ?', answer_input_mode: 'numeric' }, draft: '3' },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: '2345 + 4321 = ?' }] } as never)
    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Show why →' }))
    first.unmount()
    const again = render(<LearnStepper conceptId="arith.add.four_digit" />)
    await screen.findByText(/1234.*2345/)
    expect(again.container.querySelector('details')).toHaveAttribute('open')
    again.unmount()
    vi.mocked(auth.getUserInfo).mockReturnValue({ student_id: 'stu-2' } as ReturnType<typeof auth.getUserInfo>)
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByRole('button', { name: 'Show why →' })).toBeVisible()
    sessionStorage.clear()
  })
  it('resumes directly at Section 2 with exact pending problem and typed draft intact', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      state: {
        concept_id: 'arith.add.four_digit',
        kp_index: 1,
        consecutive: 0,
        answered: 3,
        correct: 2,
        pending_question: {
          question: 'In 3,381 + 2,757, how many columns need a trade?',
          answer_hint: 'Enter one whole number.',
          answer_input_mode: 'numeric',
        },
        draft: '3',
      },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'In 3,493 + 2,028, how many columns need a trade?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)

    render(<LearnStepper conceptId="arith.add.four_digit" />)

    expect(await screen.findByText('Section 2 of 3')).toBeInTheDocument()
    expect(screen.getByText(/2\/3 correct/)).toBeInTheDocument()
    // Exact pending question restored (not replaced by fresh 3,493 + 2,028) and draft pre-filled!
    expect(screen.getByText(/3,381 \+ 2,757/)).toBeInTheDocument()
    expect(screen.queryByText(/3,493 \+ 2,028/)).toBeNull()
    const input = screen.getByLabelText('Your answer') as HTMLInputElement
    expect(input.value).toBe('3')
    expect(screen.queryByRole('button', { name: 'Try it →' })).toBeNull()
    expect(api.getLessonPractice).toHaveBeenCalledWith(
      'arith.add.four_digit',
      3,
      expect.objectContaining({ kp_ordinal: 2 }),
    )
  })

  it('shows Try it vs Show why on Think First, places diagram above worked example and uses compact MC choice input', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        {
          question: 'Which expression has the exact same product as 16 x 25?\n\nA) 8 x 50\n\nB) 32 x 50\n\nC) 8 x 25\n\nD) 32 x 25',
          answer_hint: 'Tap an option or type its letter.',
          answer_input_mode: 'text',
        },
        { question: 'Which number is even?\n\nA) 3\n\nB) 4\n\nC) 5\n\nD) 7', answer_input_mode: 'text' },
      ],
    } as never)

    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ correct: false, expected_answer: 'A', explanation: 'Check the factors.' } as never)
    const { container } = render(<LearnStepper conceptId="arith.add.four_digit" />)

    const tryBtn = await screen.findByRole('button', { name: 'Try it →' })
    expect(tryBtn).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Show why →' }))

    expect(screen.getByRole('button', { name: 'Next →' })).toBeInTheDocument()
    const reveal = container.querySelector('[id^="think-reveal-"]')!
    const img = reveal.querySelector('figure')!
    const prose = screen.getByText(/Follow the place-value chart above/i)
    expect(img.compareDocumentPosition(prose) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    const mcInput = await screen.findByLabelText('Your answer')
    expect(mcInput.tagName).toBe('INPUT')
    // LearnStepper moves focus in a passive effect after mounting each new card.
    await waitFor(() => expect(mcInput).toHaveFocus())
    expect(mcInput).toHaveAttribute('placeholder', 'A–D')
    fireEvent.change(mcInput, { target: { value: 'B' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const jump = await screen.findByRole('button', { name: 'Go to the next answer' })
    await waitFor(() => expect(container.querySelector('[data-feedback-card="miss"]')).toHaveFocus())
    fireEvent.click(jump)
    expect(screen.getByLabelText('Your answer')).toHaveFocus()
    expect(container.querySelector('math-field')).toBeNull()
  })

  it('clears stale localStorage instead of resurrecting a bookmark when the server authoritatively returns inactive', async () => {
    localStorage.setItem(
      'mathua_g4_lesson_state:stu-1:arith.add.four_digit',
      JSON.stringify({ concept_id: 'arith.add.four_digit', kp_index: 1, consecutive: 1, answered: 3, correct: 2 }),
    )
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'What is 2,100 + 1,200?' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByRole('button', { name: 'Try it →' })).toBeInTheDocument()
    expect(screen.getByText('Section 1 of 3')).toBeInTheDocument()
    expect(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit')).toBeNull()
  })

  it('never calls getLessonState when MATHUA_GRADE4=0', async () => {
    vi.stubEnv('MATHUA_GRADE4', '0')
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'What is 2,100 + 1,200?' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByRole('button', { name: 'Next →' })).toBeInTheDocument()
    await waitFor(() => expect(api.getLessonState).not.toHaveBeenCalled())
    expect(localStorage.getItem('mathua_g4_lesson_seq:stu-1')).toBeNull()
  })

  it.each(['profile', 'completion'])('discards pending writes from a stale tab after %s', async change => {
    const savedState = {
      concept_id: 'arith.add.four_digit',
      kp_index: 1,
      consecutive: 0,
      answered: 3,
      correct: 2,
      pending_question: {
        question: 'In 3,381 + 2,757, how many columns need a trade?',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric' as const,
      },
      draft: '1',
    }
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: savedState })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'In 3,493 + 2,028, how many columns need a trade?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input1 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(input1.value).toBe('1')

    // Change 1 -> 10 and unmount immediately before the 250ms debounce fires.
    fireEvent.change(input1, { target: { value: '10' } })
    expect(input1.value).toBe('10')

    vi.mocked(api.saveLessonState).mockClear()
    const key = 'mathua_g4_lesson_state:stu-1:arith.add.four_digit'
    const previous = localStorage.getItem(key)
    if (change === 'profile') {
      vi.mocked(auth.getUserInfo).mockReturnValue({ student_id: 'stu-2' } as ReturnType<typeof auth.getUserInfo>)
    } else {
      localStorage.removeItem(key)
    }
    fireEvent(window, new StorageEvent('storage', {
      key: change === 'profile' ? 'mathua_user' : key, oldValue: previous,
    }))
    fireEvent(window, new Event('pagehide'))
    expect(api.saveLessonState).not.toHaveBeenCalled()
    expect(screen.queryByLabelText('Your answer')).toBeNull()
    expect(screen.getByText(/changed in another tab/i)).toBeInTheDocument()
    first.unmount()
  })

  it('keeps a newer draft edit (1 -> 10) over stale server draft text on immediate refresh', async () => {
    const savedState = {
      concept_id: 'arith.add.four_digit',
      kp_index: 1,
      consecutive: 0,
      answered: 3,
      correct: 2,
      pending_question: {
        question: 'In 3,381 + 2,757, how many columns need a trade?',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric' as const,
      },
      draft: '1',
    }
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: savedState })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'In 3,493 + 2,028, how many columns need a trade?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input1 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(input1.value).toBe('1')

    // Change 1 -> 10 and unmount immediately before the 250ms debounce fires.
    fireEvent.change(input1, { target: { value: '10' } })
    expect(input1.value).toBe('10')
    first.unmount()

    // Reload mounts while the server still returns the older saved draft "1".
    vi.mocked(api.saveLessonState).mockClear()
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input2 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(screen.getByText(/3,381 \+ 2,757/)).toBeInTheDocument()
    expect(input2.value).toBe('10')
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: '10' })),
    )
  })

  it('keeps an explicitly cleared draft (1 -> empty) over stale server draft text on immediate refresh', async () => {
    const savedState = {
      concept_id: 'arith.add.four_digit',
      kp_index: 1,
      consecutive: 0,
      answered: 3,
      correct: 2,
      pending_question: {
        question: 'In 3,381 + 2,757, how many columns need a trade?',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric' as const,
      },
      draft: '1',
    }
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: savedState })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'In 3,493 + 2,028, how many columns need a trade?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input1 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(input1.value).toBe('1')

    // Clear saved draft "1" -> "" and refresh immediately before debounce fires.
    fireEvent.change(input1, { target: { value: '' } })
    expect(input1.value).toBe('')
    first.unmount()

    // Reload mounts while the server still returns stale draft "1".
    vi.mocked(api.saveLessonState).mockClear()
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input2 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(screen.getByText(/3,381 \+ 2,757/)).toBeInTheDocument()
    expect(input2.value).toBe('')
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: undefined })),
    )
  })

  it('preserves local_dirty across failed saves and offline non-authoritative reloads until server confirms', async () => {
    const staleServer = {
      concept_id: 'arith.add.four_digit',
      kp_index: 1,
      consecutive: 0,
      answered: 3,
      correct: 2,
      pending_question: {
        question: 'In 3,381 + 2,757, how many columns need a trade?',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric' as const,
      },
      draft: '1',
    }
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: staleServer })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'In 3,493 + 2,028, how many columns need a trade?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)
    vi.mocked(api.saveLessonState).mockResolvedValue(false)

    const first = render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input1 = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input1, { target: { value: '10' } })
    await waitFor(() => expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: '10' })))
    first.unmount()

    // Offline reload (non-authoritative) must NOT wipe local_dirty.
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: false, state: null })
    const offline = render(<LearnStepper conceptId="arith.add.four_digit" />)
    const inputOffline = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(inputOffline.value).toBe('10')
    offline.unmount()

    // Later authoritative reload returns stale server "1": "10" must still win and sync.
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: staleServer })
    vi.mocked(api.saveLessonState).mockResolvedValue(true)
    vi.mocked(api.saveLessonState).mockClear()
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const inputOnline = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(inputOnline.value).toBe('10')
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: '10' })),
    )
  })

  it('does not resurrect cleared localStorage when an in-flight catch-up save resolves after completion', async () => {
    const finalSectionState = {
      concept_id: 'arith.add.four_digit',
      kp_index: 2,
      consecutive: 1,
      answered: 5,
      correct: 5,
      pending_question: {
        question: 'Estimate 2,100 + 1,200.',
        answer_hint: 'Enter one whole number.',
        answer_input_mode: 'numeric' as const,
      },
      draft: '1',
    }
    localStorage.setItem(
      'mathua_g4_lesson_state:stu-1:arith.add.four_digit',
      JSON.stringify({ ...finalSectionState, draft: '3300', local_dirty: true }),
    )
    let resolveCatchUp!: (ok: boolean) => void
    const catchUpPromise = new Promise<boolean>(resolve => { resolveCatchUp = resolve })
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: finalSectionState })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'Estimate 4,100 + 2,200.' }],
    } as never)
    vi.mocked(api.saveLessonState).mockReturnValueOnce(catchUpPromise)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: true,
      explanation: 'Good estimate.',
      xp_earned: 1,
      streak: 2,
    } as never)

    const view = render(<LearnStepper conceptId="arith.add.four_digit" returnStack={['/learn?concept=arith.sub.zeros']} />)
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(input.value).toBe('3300')

    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/Nice work finishing Adding multi-digit numbers/i)).toBeInTheDocument()
    expect(screen.getByText(/Go back to see if you need another round/)).toBeVisible()
    await waitFor(() => expect(screen.getByRole('region', { name: 'Lesson complete' })).toHaveFocus())
    expect(screen.getByText(/Fresh answers you get right on your own help your star shine\./i)).toBeInTheDocument()
    expect(screen.queryByText(/will light its star/i)).toBeNull()
    expect(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit')).toBeNull()

    // In-flight catch-up save now resolves late: localStorage must stay cleared.
    resolveCatchUp(true)
    await Promise.resolve()
    await Promise.resolve()
    expect(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit')).toBeNull()

    view.unmount()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    const reopened = render(<LearnStepper conceptId="arith.add.four_digit" />)
    expect(await screen.findByText(/You finished this round/)).toHaveTextContent(/follow the next step on Learn/i)
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByText(/already learned/)).toBeNull()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    reopened.unmount()
    vi.mocked(auth.getUserInfo).mockReturnValue({ student_id: 'stu-2' } as ReturnType<typeof auth.getUserInfo>)
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    await screen.findByText(/Section 1 of 3/)
    expect(screen.queryByText(/You finished this round/)).toBeNull()
  })

  it('restores earlier worked examples as closed references through completion', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: {
      concept_id: 'arith.add.four_digit', kp_index: 2, answered: 6, correct: 4, consecutive: 0,
      pending_question: { question: 'Estimate 8,380 + 3,318 to the nearest hundred.' }, draft: '11,7',
    } })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'Estimate 5,201 + 3,208.' }] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({ correct: true, xp: 0 } as never)
    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input = await screen.findByLabelText('Your answer')
    expect(input).toHaveValue('11,7')
    const first = screen.getByText(/Review: Add four-digit numbers by place value/)
    const second = screen.getByText(/Review: Count column trades/)
    expect(first.closest('details')?.open).toBe(false)
    expect(second.closest('details')?.open).toBe(false)
    expect(screen.queryByText('Line up ones, tens, hundreds and thousands')).toBeNull()
    expect(screen.queryByText('Round to nearest hundred')).toBeNull()
    fireEvent.click(first)
    expect(await screen.findByText(/2,648 \+ 1,527 = 4,175/)).toBeVisible()
    expect(input).toHaveValue('11,7')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit:example')).toBeNull()
    fireEvent.change(input, { target: { value: '11,700' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText('Estimate 5,201 + 3,208.')
    fireEvent.change(screen.getByLabelText('Your answer'), { target: { value: '8,400' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/Lesson complete/, {}, { timeout: 2500 })
    expect(screen.getAllByText(/Review: .*\(worked example\)/)).toHaveLength(3)
    fireEvent.click(second)
    expect(await screen.findByText(/Check right to left for trades/)).toBeVisible()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2)
  })

  it('assigns strictly higher learner-wide client_seq when a second tab edits another lesson', async () => {
    localStorage.setItem('mathua_g4_lesson_seq:stu-1', '4')
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 4 })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'What is 2,320 + 7,865?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '7' } })

    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: '7' })),
    )
    const calls = vi.mocked(api.saveLessonState).mock.calls
    const draftCall = calls.find(([arg]) => arg.draft === '7')?.[0]
    expect(draftCall?.client_seq).toBeGreaterThan(4)
  })

  it('seeds learner-wide client_seq from top-level server client_seq when switching back to an older active lesson', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      clientSeq: 20,
      state: {
        concept_id: 'arith.add.four_digit',
        kp_index: 1,
        consecutive: 0,
        answered: 3,
        correct: 2,
        client_seq: 4,
        pending_question: {
          question: 'In 3,381 + 2,757, how many columns need a trade?',
          answer_hint: 'Enter one whole number.',
          answer_input_mode: 'numeric' as const,
        },
        draft: '2',
      },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: 'In 3,493 + 2,028, how many columns need a trade?' }],
    } as never)

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '3' } })
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({ draft: '3' })),
    )
    const savedCall = vi.mocked(api.saveLessonState).mock.calls.find(([arg]) => arg.draft === '3')?.[0]
    expect(savedCall?.client_seq).toBeGreaterThan(20)
  })

  it('offers scheduled alternative from /api/next on cooldown_active while preserving the bookmark', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'A square tile patio has a side length of 6 feet. What is its area, in square feet?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      explanation: 'Multiply length by width.',
      diagnosis: 'Area of a 6-by-6 square counts 6 rows of 6 square tiles (6 x 6). Recheck that multiplication.',
      expected_answer: '36',
      xp: 0,
      streak: 0,
      cooldown_active: true,
    } as never)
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
        detail: 'Next scheduled lesson',
        cta: 'Start',
      },
      family: { resume: '', href: '' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    render(<LearnStepper conceptId="geo.quad.area" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    const altLink = await screen.findByRole('link', { name: 'Continue with Perimeter of rectangles and squares' })
    expect(altLink).toHaveAttribute('href', '/learn?concept=geo.quad.perimeter')
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
    expect(screen.queryByText(/smaller step/i)).not.toBeInTheDocument()
    // Bookmark preserved with fresh pending question and never cleared.
    expect(api.clearLessonState).not.toHaveBeenCalled()
    expect(api.saveLessonState).toHaveBeenCalledWith(
      expect.objectContaining({
        concept_id: 'geo.quad.area',
        pending_question: expect.objectContaining({
          question: 'A rectangular floor is 7 meters long and 4 meters wide. What is its area, in square meters?',
        }),
      }),
    )
    // No 5th question input rendered after cooldown card.
    expect(screen.queryAllByLabelText('Your answer')).toHaveLength(0)
  })

  it('uses honest guide-check wording instead of promising a smaller step after three misses', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Question 1', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Question 2', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Question 3', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Question 4', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      explanation: 'Check the guide.',
      expected_answer: '24',
      xp: 0,
      streak: 0,
    } as never)

    render(<LearnStepper conceptId="geo.quad.area" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    for (let i = 0; i < 3; i++) {
      const inputs = await screen.findAllByLabelText('Your answer')
      const activeInput = inputs[inputs.length - 1]
      fireEvent.change(activeInput, { target: { value: '1' } })
      const checks = screen.getAllByRole('button', { name: 'Check' })
      fireEvent.click(checks[checks.length - 1])
      await screen.findByText(`Question ${i + 2}`)
    }
    expect(screen.getByRole('button', { name: 'Review the steps' })).toBeVisible()
    expect(screen.getByText('Steps (1)')).toBeInTheDocument()
    expect(screen.queryByText(/smaller step/i)).not.toBeInTheDocument()
  })

  it('suppresses the cooldown alternative link when /api/next reports family.waiting=true', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Area Q1', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Area Q2', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      explanation: 'Multiply length by width.',
      expected_answer: '36',
      xp: 0,
      streak: 0,
      cooldown_active: true,
    } as never)
    vi.mocked(api.getNext).mockResolvedValue({
      primary: {
        id: 'review',
        conceptId: 'arith.mult.double',
        conceptTitle: 'Two-digit multiplication',
        kind: 'review',
        reason: 'review_due',
        priority: 150,
        action: { type: 'review', href: '/review' },
        badge: 'Review',
        detail: 'Review due',
        cta: 'Review',
      },
      family: { resume: '', href: '', waiting: true },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    render(<LearnStepper conceptId="geo.quad.area" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    expect(await screen.findByText('Good place to take a short break')).toBeInTheDocument()
    expect(screen.getByText('Your progress on this lesson is saved. Take a break for now and come back fresh later.')).toBeInTheDocument()
    expect(screen.queryByText(/Switch to another topic/i)).not.toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Start review' })).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('matches cooldown alternative label strictly to family.resume when resume differs from primary', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Area Q1', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Area Q2', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      explanation: 'Multiply length by width.',
      expected_answer: '36',
      xp: 0,
      streak: 0,
      cooldown_active: true,
    } as never)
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
        detail: 'Next scheduled lesson',
        cta: 'Start',
      },
      family: { resume: 'practice', href: '/learn?concept=arith.mult.double' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    render(<LearnStepper conceptId="geo.quad.area" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '12' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    const lanternLink = await screen.findByRole('link', { name: 'Continue with The Lantern Observatory' })
    expect(lanternLink).toHaveAttribute('href', '/learn?concept=arith.mult.double')
    expect(screen.queryByRole('link', { name: /Perimeter/i })).not.toBeInTheDocument()
  })

  it('still renders cooldown card and saves bookmark when retryFocus triggers a practiceEpoch bump', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: 'Round 3,500 to the nearest thousand.', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: 'Round 4,500 to the nearest thousand.', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      explanation: 'At the midpoint 500, round up to the next thousand.',
      expected_answer: '4000',
      xp: 0,
      streak: 0,
      cooldown_active: true,
    } as never)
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
        detail: 'Next scheduled lesson',
        cta: 'Start',
      },
      family: { resume: '', href: '' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)

    render(<LearnStepper conceptId="arith.round.thousands" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    fireEvent.change(input, { target: { value: '3000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    const altLink = await screen.findByRole('link', { name: 'Continue with Perimeter of rectangles and squares' })
    expect(altLink).toHaveAttribute('href', '/learn?concept=geo.quad.perimeter')
    expect(screen.getByText('You answered “3000”')).toBeTruthy()
    expect(api.saveLessonState).toHaveBeenCalledWith(
      expect.objectContaining({
        concept_id: 'arith.round.thousands',
        pending_question: expect.objectContaining({
          question: 'Round 3,500 to the nearest thousand.',
        }),
      }),
    )
  })

  it('provides Read aloud, Scratch work, zero XP and escalating second-miss scaffolding in family mode', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: '300 - 145 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: '400 - 155 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: '500 - 225 = ?', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: false,
        explanation: 'Trade 1 hundred into 10 tens first.',
        expected_answer: '155',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: false,
        explanation: 'Trade 1 hundred into 10 tens, then 1 ten into 10 ones.',
        expected_answer: '245',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: 'Nice trading across zeros.',
        expected_answer: '275',
        xp: 1,
        streak: 1,
      } as never)

    render(<LearnStepper conceptId="arith.sub.zeros" />)
    expect(await screen.findByRole('button', { name: 'Try it →' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    expect(screen.getAllByRole('button', { name: /Read aloud/i }).length).toBeGreaterThan(0)

    fireEvent.click(screen.getByRole('button', { name: 'Try it →' }))
    expect(await screen.findByText('300 - 145 = ?')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Scratch work/i })).toBeInTheDocument()

    // First miss: normal feedback, no second-miss scaffold yet.
    fireEvent.change(screen.getByLabelText('Your answer'), { target: { value: '255' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/Trade 1 hundred into 10 tens first/i)).toBeInTheDocument()
    expect(screen.queryByTestId('second-miss-scaffold')).toBeNull()

    // Wait for second question; only ONE Report a problem button should remain on the active card.
    expect(await screen.findByText('400 - 155 = ?')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /Report a problem/i })).toHaveLength(1)

    // Second consecutive miss: renders escalating concrete scaffold.
    fireEvent.change(screen.getByLabelText('Your answer'), { target: { value: '355' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const scaffold = await screen.findByTestId('second-miss-scaffold')
    expect(scaffold).toHaveTextContent(/Step-by-step check/i)
    expect(scaffold).toHaveTextContent(/Use Scratch work on the next problem/i)

    // Third question correct: zero visible XP in family mode.
    expect(await screen.findByText('500 - 225 = ?')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Your answer'), { target: { value: '275' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('✓ Correct')).toBeInTheDocument()
    expect(screen.queryByText(/\+\d+\s*XP/i)).toBeNull()
  })

  it('does not duplicate a prepended graderFeedback cue between the top cue and How explanation', async () => {
    const cue = 'The value matches. Which factor turns the original denominator into the one you need? Multiply the top by that factor too.'
    const worked = 'To change denominator 4 into 12, multiply by 3 (12 ÷ 4 = 3). Multiply the numerator by 3 too: 3 × 3 = 9, giving 9/12.'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        {
          question: 'Write the equivalent fraction with denominator 12 that completes \\(\\frac{3}{4} = \\frac{?}{12}\\).',
          answer_hint: 'Enter a fraction like 3/4.',
          answer_input_mode: 'text',
        },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      feedback: cue,
      explanation: `${cue}\n\n${worked}`,
      expected_answer: '9/12',
      xp: 0,
      streak: 0,
    } as never)

    render(<LearnStepper conceptId="frac.basics.equivalent" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '3/4' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    expect(await screen.findByText(cue)).toBeInTheDocument()
    expect(screen.queryByText(worked)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    expect(await screen.findByText(worked)).toBeInTheDocument()
    expect(screen.getAllByText(cue)).toHaveLength(1)
  })

  it.each([
    ['frac.mixed.add', '1 2/8 + 2 3/8', '3 5/8', 8, 5, 0],
    ['frac.mixed.add', '1 5/6 + 2 4/6', '4 3/6', 12, 9, 0],
    ['frac.mixed.sub', '4 5/6 − 1 2/6', '3 3/6', 6, 3, 2],
    ['frac.mixed.sub', '5 2/8 − 1 5/8', '3 5/8', 16, 5, 5],
  ] as const)('shows the model for %s %s only after reveal', async (concept, problem, result, cells, kept, removed) => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: concept,
      diagram: '/diagrams/arithmetic/other-example.svg',
      diagram_alt: 'A different problem in fifths',
      kps: [{ ordinal: 1, label: 'Mixed numbers', subgoals: [], assets: [],
        think_prompt: `Before solving ${problem}, do you need to trade?`,
        worked_example: `Start with ${problem}.` }],
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'Practice 1' }] } as never)
    const { container, unmount } = render(<LearnStepper conceptId={concept} />)
    const show = await screen.findByRole('button', { name: /Show why/ })
    expect(container.querySelector('[data-part]')).toBeNull()
    fireEvent.click(show)
    const model = await screen.findByRole('img', { name: new RegExp(result) })
    expect(model.getAttribute('aria-label')).toContain(problem)
    expect(model.querySelectorAll('[data-part]')).toHaveLength(cells)
    expect(model.querySelectorAll('[data-part="kept"], [data-part="added"]')).toHaveLength(kept)
    expect(model.querySelectorAll('[data-part="removed"]')).toHaveLength(removed)
    expect(screen.queryByAltText('A different problem in fifths')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Hide explanation' }))
    expect(container.querySelector('[data-part]')).toBeNull()

    // Reopening the question uses the collapsible section instead of the introduction.
    unmount()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true,
      state: { concept_id: concept, kp_index: 0, answered: 0, correct: 0, consecutive: 0,
        pending_question: { question: 'Practice 1', answer_input_mode: 'text' } },
    })
    render(<LearnStepper conceptId={concept} />)
    const section = (await screen.findByTestId('think-before-reveal')).parentElement!
    fireEvent.click(within(section).getByRole('button', { name: /Show why/ }))
    expect(await within(section).findByRole('img', { name: new RegExp(result) })).toBeVisible()
    expect(within(section).queryByAltText('A different problem in fifths')).toBeNull()
    expect(screen.getByText('n/d').parentElement).toHaveTextContent('type the whole number first')
  })

  it('answers the prediction before showing a shared diagram with a different example', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.round.thousands', diagram: '/diagrams/arithmetic/other.svg', diagram_alt: 'Round 4,320',
      kps: [{ ordinal: 1, label: 'Rounding', subgoals: [], assets: [],
        think_prompt: 'Which thousands surround 24,680?', worked_example: '24,000 and 25,000.' }],
    } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'Practice 1' }] } as never)
    render(<LearnStepper conceptId="arith.round.thousands" />)
    fireEvent.click(await screen.findByRole('button', { name: /Show why/ }))
    const answer = await screen.findByText('24,000 and 25,000.')
    expect(answer.compareDocumentPosition(screen.getByAltText('Round 4,320')) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it('hides the second prediction model until reveal and puts its eighths before the separate fifths example', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.mixed.sub',
      diagram: '/diagrams/arithmetic/frac-mixed-sub-nightfall.svg',
      diagram_alt: 'Mixed number subtraction diagram',
      kps: [
        {
          ordinal: 1,
          label: 'Subtract without trading',
          think_prompt: 'Before subtracting 4 5/6 − 1 2/6, do you already have enough sixths to take away 2/6 without breaking open a whole?',
          subgoals: [],
          worked_example: 'Direct subtraction worked example.',
          assets: [],
        },
        {
          ordinal: 2,
          label: 'Subtract by trading 1 whole',
          subgoals: [],
          think_prompt: 'Before trading on 5 2/8 - 1 5/8, how many eighths do you get?',
          worked_example: 'Trade for eight eighths. The diagram shows another example using fifths.',
          assets: [],
        },
      ],
    } as never)
    // A background refill for section 1 can arrive before section 2 opens.
    vi.mocked(api.getLessonPractice).mockImplementation(async (_topic, _count, opts) => ({
      concept_id: 'frac.mixed.sub',
      questions: opts?.kp_ordinal === 2
        ? [{ question: '5 2/8 - 1 5/8 = ?', answer_input_mode: 'text' as const }]
        : [
          { question: '4 5/6 - 1 2/6 = ?', answer_input_mode: 'text' as const },
          { question: '5 4/6 - 2 1/6 = ?', answer_input_mode: 'text' as const },
        ],
    }))
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '3 3/6', expected_answer: '3 3/6', xp: 0, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '3 3/6', expected_answer: '3 3/6', xp: 0, streak: 2 } as never)

    const { container } = render(<LearnStepper conceptId="frac.mixed.sub" />)
    // Advance past KP 1 intro and pass KP 1 with 2 consecutive correct answers to reach KP 2 kpdiv
    fireEvent.click(await screen.findByRole('button', { name: 'Show why →' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('4 5/6 - 1 2/6 = ?')).toBeInTheDocument()
    typeAnswer(await findMathField(), '3 3/6')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('5 4/6 - 2 1/6 = ?')).toBeInTheDocument()
    typeAnswer(await findMathField(), '3 3/6')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    // KP 2 ThinkPrompt is visible and its <details> worked example starts collapsed (not spoiling the prediction)
    expect(await screen.findByText('5 2/8 - 1 5/8 = ?')).toBeVisible()
    const prediction = screen.getAllByTestId('think-before-reveal')[1]
    expect(prediction).toHaveTextContent(/how many eighths/i)
    expect(screen.queryByRole('region', { name: 'Lesson complete' })).toBeNull()
    const kpDetails = container.querySelector('details')!
    expect(kpDetails).not.toHaveAttribute('open')
    expect(within(prediction).queryByRole('button', { name: /Read aloud/i })).toBeNull()
    act(() => {
      setNightfallReadAloudEnabled(true)
    })
    expect(within(prediction).getByRole('button', { name: /Read aloud/i })).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Show why →' }))
    expect(kpDetails).toHaveAttribute('open')
    expect(within(kpDetails).getByRole('button', { name: /Read aloud/i })).toBeVisible()
    const model = within(kpDetails).getByRole('img', { name: /5 2\/8 − 1 5\/8/ })
    expect(model).toHaveTextContent('3 5/8')
    expect(model.compareDocumentPosition(kpDetails.querySelector('figure img')!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(kpDetails.querySelector('figure img')).toHaveAttribute('src', '/diagrams/arithmetic/frac-mixed-sub-nightfall.svg')
    const preference = 'mathua_g4_lesson_state:stu-1:frac.mixed.sub:example'
    expect(sessionStorage.getItem(preference)).toBe('1')
    // An earlier worked example is still available as a reference. Using it
    // must not replace the current section's choice on reload.
    fireEvent.click(screen.getByRole('button', { name: 'Hide explanation' }))
    expect(sessionStorage.getItem(preference)).toBe('1')
    fireEvent.click(screen.getByRole('button', { name: 'Show why →' }))
    expect(sessionStorage.getItem(preference)).toBe('1')
    const summary = kpDetails.querySelector('summary')!
    fireEvent.click(summary)
    expect(kpDetails.open).toBe(false)
    expect(sessionStorage.getItem(preference)).toBeNull()
    fireEvent.click(summary)
    expect(kpDetails.open).toBe(true)
    expect(sessionStorage.getItem(preference)).toBe('1')
  })

  it('surfaces a repaired non-leaking first cue visibly and to Read aloud, then advances to a fresh retry', async () => {
    const cue = 'Rewrite the tenths as hundredths and add over 100 first. Check whether there are 100 hundredths to make 1 whole here.'
    const worked = 'Rewrite 4/10 as 40/100, then add 40/100 + 24/100 = 64/100.'
    const spoken: string[] = []
    const origSpeech = window.speechSynthesis
    Object.defineProperty(window, 'speechSynthesis', {
      configurable: true,
      value: {
        cancel: vi.fn(),
        getVoices: vi.fn(() => [{ lang: 'en-US', localService: true, name: 'Local English' }]),
        speak: vi.fn((u: { text?: string }) => {
          if (u?.text) spoken.push(u.text)
        }),
      },
    })
    vi.stubGlobal('SpeechSynthesisUtterance', class {
      text: string
      rate = 1
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) {
        this.text = t
      }
    })
    try {
      setNightfallReadAloudEnabled(true)
      vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
      vi.mocked(api.getLessonPractice).mockResolvedValue({
        questions: [
          { question: 'Add: 4/10 + 24/100. Write your answer as a fraction.' },
          { question: 'Add: 3/10 + 50/100. Write your answer as a fraction.' },
        ],
      } as never)
      vi.mocked(api.submitStudyAnswer)
        .mockResolvedValueOnce({
          correct: false,
          diagnosis: cue,
          feedback: 'Rewrite tenths as hundredths first, then add the numerators over 100.',
          explanation: worked,
          expected_answer: '64/100',
          xp: 0,
          streak: 0,
        } as never)
        .mockResolvedValueOnce({
          correct: true,
          explanation: '30/100 + 50/100 = 80/100.',
          expected_answer: '80/100',
          xp: 0,
          streak: 1,
        } as never)

      render(<LearnStepper conceptId="arith.dec.add" />)
      fireEvent.click(await screen.findByRole('button', { name: 'Try it →' }))
      fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '1 4/10' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))

      expect(await screen.findByText(cue)).toBeInTheDocument()
      expect(screen.getAllByText(cue)).toHaveLength(1)
      const feedbackBox = screen.getByText(cue).closest('div.rounded-xl')!
      const fbReadBtn = feedbackBox.querySelector('button[aria-pressed]') as HTMLButtonElement
      fireEvent.click(fbReadBtn)
      expect(spoken.some(s => s.includes('Check whether there are 100 hundredths to make 1 whole here'))).toBe(true)

      // Fresh retry question renders and grades cleanly
      expect(await screen.findByText('Add: 3/10 + 50/100. Write your answer as a fraction.')).toBeInTheDocument()
      fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '80/100' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      expect(await screen.findByText('✓ Correct')).toBeInTheDocument()
    } finally {
      Object.defineProperty(window, 'speechSynthesis', { configurable: true, value: origSpeech })
      vi.unstubAllGlobals()
    }
  })

  it.each([
    ['arith.div.long', 'What is 847 ÷ 7? (enter a number)', 'Hundreds quotient chunk', 'h'],
    ['arith.div.long', 'Divide 539 by 4. Write the quotient and remainder using the letter R.', 'Remainder scratch box', 'rem'],
    ['arith.mult.triple', 'What is 308 × 6? (enter a number)', 'Hundreds scratch product', 'h'],
    ['arith.mult.two_by_two', 'What is 34 × 28? (enter a number)', 'Scratch box Tens × Tens', 'tt'],
    ['arith.mult.area_model', 'To multiply 34 x 28 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 34 by the ones part of 28? (enter a number)', 'Scratch box Tens × Ones', 'to'],
    ['frac.mixed.sub', 'Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.', 'Scratch wholes after trade', 'wholes'],
    ['arith.word.multi_step', 'A club buys 3 helmets for 22 dollars each. How much of a 250 dollar budget remains?', 'Step 1', 'step1'],
    ['prealg.func.rule', "A number pattern starts at 5 and follows the rule 'add 3'. The first three numbers are 5, 8, 11. What is the 6th number in the pattern? (enter a number)", 'Position 4 scratch', '4'],
  ])('resumes working boxes for %s on %s without scoring', async (concept, question, label, key) => {
    const item = { question, answer_input_mode: 'numeric' }
    const next = { question: 'What is 918 ÷ 6? (enter a number)', answer_input_mode: 'numeric' }
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: concept,
      kps: [{ ordinal: 1, label: 'Practice', worked_example: 'Try a problem.', subgoals: ['Plan'], assets: [] }],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [item, next] } as never)
    let saved: api.Grade4LessonState | null = null
    vi.mocked(api.saveLessonState).mockImplementation(async state => { saved = state; return true })
    const lesson = () => render(<LearnStepper conceptId={concept} />)
    const first = lesson()
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const field = await screen.findByLabelText(label)
    if (key === 'wholes') fireEvent.click(screen.getByRole('button', { name: /Cut 1 whole/ }))
    fireEvent.change(field, { target: { value: '100' } })
    const primary = concept === 'arith.div.long' && key === 'h'
    if (primary) {
      fireEvent.change(screen.getByLabelText('Tens quotient chunk'), { target: { value: '20' } })
      typeAnswer(screen.getByLabelText('Your answer'), '12')
    }
    const values = { [key]: '100' }
    if (primary) values.t = '20'
    if (key === 'wholes') values.cut = '1'
    await waitFor(() => expect(saved?.visual_draft).toEqual({ scratch_boxes: values }))
    first.unmount()
    localStorage.clear()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: saved })
    const second = lesson()
    expect(await screen.findByLabelText(label)).toHaveValue('100')
    if (key === 'wholes') expect(screen.getByTestId('mixed-sub-sliced-whole')).toBeInTheDocument()
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
    if (!primary) return

    expect(screen.getByLabelText('Tens quotient chunk')).toHaveValue('20')
    expect(answerValue(screen.getByLabelText('Your answer'))).toBe('12')
    // Clear and leave immediately, ahead of the save response. The older server copy must lose.
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    second.unmount()
    lesson()
    expect(await screen.findByLabelText(label)).toHaveValue('')
    expect(screen.getByLabelText('Tens quotient chunk')).toHaveValue('')
    expect(answerValue(screen.getByLabelText('Your answer'))).toBe('12')
    fireEvent.change(screen.getByLabelText(label), { target: { value: '99' } })
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false, explanation: 'Seven times 121 gives 847.', expected_answer: '121', xp: 0, streak: 0,
    } as never)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(api.submitStudyAnswer).toHaveBeenCalledExactlyOnceWith(concept, '12', expect.any(Number), question)
    expect(await screen.findByText(next.question)).toBeInTheDocument()
    expect(screen.getByLabelText(label)).toHaveValue('')
  })

  it('persists tentative hundred-grid visual draft across reload, server resume, intentional clear, new item reset and legacy 590/100 fallback without altering scores', async () => {
    const q1 = 'Write 190/100 as an equivalent fraction with denominator 10.'
    const q2 = 'Write 7/10 as an equivalent fraction with denominator 100.'
    const decKps = {
      concept_id: 'arith.dec.add',
      kps: [
        { ordinal: 1, label: 'Rewrite tenths and hundredths', worked_example: '3/10 = 30/100', subgoals: ['Use 10x10 grid'], assets: [] },
        { ordinal: 2, label: 'Add tenths and hundredths', worked_example: '3/10 + 4/100 = 34/100', subgoals: ['Share denominator 100'], assets: [] },
      ],
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue(decKps as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    const pool = [
      { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      { question: q2, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
    ]
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      if (opts?.focus) {
        return { questions: [pool[1]] } as never
      }
      return { questions: pool } as never
    })

    // 1. Add 2nd whole, shade 19 tenths, type unfinished "190/10" and let debounced bookmark save run.
    let latestServerState: api.Grade4LessonState | null = null
    vi.mocked(api.saveLessonState).mockImplementation(async st => {
      latestServerState = st
      return true
    })

    const first = render(<LearnStepper conceptId="arith.dec.add" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(q1)).toBeInTheDocument()

    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    const addTenth = screen.getByRole('button', { name: '+1 tenth' })
    for (let i = 0; i < 19; i++) {
      fireEvent.click(addTenth)
    }
    const input1 = screen.getByLabelText('Your answer')
    typeAnswer(input1, '190/10')

    await waitFor(() =>
      expect(latestServerState).toEqual(expect.objectContaining({
        concept_id: 'arith.dec.add',
        draft: '190/10',
        visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
      })),
    )
    first.unmount()

    // 2. Reload from server bookmark with empty localStorage (resume on fresh browser):
    // prompt, text draft, second grid and all 190 shaded blue cells survive without answer leaks.
    localStorage.clear()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: latestServerState })
    const second = render(<LearnStepper conceptId="arith.dec.add" />)
    expect(await screen.findByText(q1)).toBeInTheDocument()
    expect(answerValue(screen.getByLabelText('Your answer'))).toBe('190/10')
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Hide 2nd whole')
    expect(second.container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(190)
    expect(screen.getByTestId('slice2-grid-workbench').textContent).not.toContain('19/10')

    // 3. Intentional clear + hide 2nd whole immediately before reload must NOT resurrect stale server shading.
    const staleBeforeClear = latestServerState
    vi.mocked(api.saveLessonState).mockClear()
    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    second.unmount()

    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: staleBeforeClear })
    const third = render(<LearnStepper conceptId="arith.dec.add" />)
    expect(await screen.findByText(q1)).toBeInTheDocument()
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
    expect(third.container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({
        concept_id: 'arith.dec.add',
        draft: '190/10',
        visual_draft: undefined,
      })),
    )

    // 4. Shade again, submit an incorrect answer first (unfaded next item must reset grid to 0 / 1 whole)
    // and then submit a correct answer: grading payload is unchanged (no visual_draft sent).
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    typeAnswer(screen.getByLabelText('Your answer'), '190/10')
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: false,
        explanation: '190/100 = 19/10.',
        expected_answer: '19/10',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: true,
        explanation: '7/10 = 70/100.',
        expected_answer: '70/100',
        xp: 0,
        streak: 1,
      } as never)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('arith.dec.add', '190/10', expect.any(Number), q1)
    // Next question opens unfaded with a completely fresh 1-whole, 0-shaded grid (no leakage).
    expect(await screen.findByText(q2)).toBeInTheDocument()
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
    expect(third.container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)
    expect(latestServerState?.visual_draft).toBeUndefined()
    // Correct answer on q2 grades cleanly without altering scoring.
    typeAnswer(screen.getByLabelText('Your answer'), '70/100')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('✓ Correct')).toBeInTheDocument()
    expect(api.submitStudyAnswer).toHaveBeenLastCalledWith('arith.dec.add', '70/100', expect.any(Number), q2)
    third.unmount()

    // 5. Legacy 590/100 bookmark resumes and grades cleanly without offering an impossible grid.
    localStorage.clear()
    const legacyQ = 'Write 590/100 as an equivalent fraction with denominator 10.'
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      state: {
        concept_id: 'arith.dec.add',
        kp_index: 0,
        consecutive: 0,
        answered: 0,
        correct: 0,
        pending_question: { question: legacyQ, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        draft: '59/10',
        visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
      },
    })
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: true,
      explanation: '590/100 = 59/10.',
      expected_answer: '59/10',
      xp: 0,
      streak: 1,
    } as never)
    render(<LearnStepper conceptId="arith.dec.add" />)
    expect(await screen.findByText(legacyQ)).toBeInTheDocument()
    expect(answerValue(screen.getByLabelText('Your answer'))).toBe('59/10')
    expect(screen.queryByTestId('slice2-grid-workbench')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('✓ Correct')).toBeInTheDocument()
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('arith.dec.add', '59/10', expect.any(Number), legacyQ)
  })

  it('respects an authoritative server visual_draft clear over stale clean localStorage and resets visualDraft on HTTP 409 replacement', async () => {
    const q1 = 'Write 190/100 as an equivalent fraction with denominator 10.'
    const q2 = 'Write 13/10 as an equivalent fraction with denominator 100.'
    const decKps = {
      concept_id: 'arith.dec.add',
      kps: [
        { ordinal: 1, label: 'Rewrite tenths and hundredths', worked_example: '3/10 = 30/100', subgoals: ['Use 10x10 grid'], assets: [] },
      ],
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue(decKps as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: q2, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      ],
    } as never)

    // 1. Stale clean localStorage (local_dirty omitted/false) holds old 2nd whole + 19 tenths,
    // while the authoritative server has cleared visual_draft (e.g. from another browser).
    localStorage.setItem(
      'mathua_g4_lesson_state:stu-1:arith.dec.add',
      JSON.stringify({
        concept_id: 'arith.dec.add',
        kp_index: 0,
        consecutive: 0,
        answered: 0,
        correct: 0,
        pending_question: { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        draft: '190/10',
        visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
        client_seq: 5,
      }),
    )
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      clientSeq: 6,
      state: {
        concept_id: 'arith.dec.add',
        kp_index: 0,
        consecutive: 0,
        answered: 0,
        correct: 0,
        pending_question: { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        draft: '190/10',
        client_seq: 6,
      },
    })

    const { container } = render(<LearnStepper conceptId="arith.dec.add" />)
    expect(await screen.findByText(q1)).toBeInTheDocument()
    // Authoritative server clear must win: 1 grid, 0 shaded cells (no resurrection).
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)

    // 2. Open 2nd whole + shade 2 tenths on q1, then simulate HTTP 409 replacement (including same-text fallback).
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(20)

    let latestSaved: api.Grade4LessonState | null = null
    vi.mocked(api.saveLessonState).mockImplementation(async st => {
      latestSaved = st
      return true
    })
    const err409 = Object.assign(new Error('expired'), { status: 409 })
    vi.mocked(api.submitStudyAnswer).mockRejectedValueOnce(err409)
    // Even if refill falls back to the same question text on 409, the grid must still reset to 0 shaded / 1 whole.
    vi.mocked(api.getLessonPractice).mockResolvedValueOnce({
      questions: [
        { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      ],
    } as never)

    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/That question could not be graded\. Here is a fresh one\./)).toBeInTheDocument()
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)

    // Wait for the remounted MathLiveField to settle before typing so the replacement cannot race with Suspense.
    const replacedField = await findMathField()
    expect(answerValue(replacedField)).toBe('')
    typeAnswer(replacedField, '19/10')
    await waitFor(() =>
      expect(latestSaved).toEqual(expect.objectContaining({
        draft: '19/10',
        visual_draft: undefined,
      })),
    )
  })

  it('lets a newer authoritative same-bookmark clear beat older clean and dirty local copies without stale writes, while preserving genuinely newer dirty edits against a higher global seq', async () => {
    const q1 = 'Write 190/100 as an equivalent fraction with denominator 10.'
    const q2 = 'Write 13/10 as an equivalent fraction with denominator 100.'
    const decKps = {
      concept_id: 'arith.dec.add',
      kps: [
        { ordinal: 1, label: 'Rewrite tenths and hundredths', worked_example: '3/10 = 30/100', subgoals: ['Use 10x10 grid'], assets: [] },
      ],
    }
    vi.mocked(api.getLessonKPs).mockResolvedValue(decKps as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: q2, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      ],
    } as never)

    const clearedServer = {
      authoritative: true as const,
      clientSeq: 20,
      state: {
        concept_id: 'arith.dec.add',
        kp_index: 0,
        consecutive: 0,
        answered: 0,
        correct: 0,
        pending_question: { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' as const },
        client_seq: 6,
      },
    }

    // 1. Older clean local (seq 5 with 19 tenths + 190/10) vs newer authoritative server clear (seq 6, both fields absent):
    // both grid and text must stay empty after the math field settles, with zero saveLessonState calls,
    // and localStorage must retain the concept's own revision (6), not global high-water mark (20).
    for (const localDirty of [false, true]) {
      localStorage.clear()
      vi.mocked(api.saveLessonState).mockClear()
      localStorage.setItem(
        'mathua_g4_lesson_state:stu-1:arith.dec.add',
        JSON.stringify({
          concept_id: 'arith.dec.add',
          kp_index: 0,
          consecutive: 0,
          answered: 0,
          correct: 0,
          pending_question: { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
          draft: '190/10',
          visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
          client_seq: 5,
          local_dirty: localDirty || undefined,
        }),
      )
      vi.mocked(api.getLessonState).mockResolvedValue(clearedServer)

      const view = render(<LearnStepper conceptId="arith.dec.add" />)
      expect(await screen.findByText(q1)).toBeInTheDocument()
      const field = await findMathField()
      // Wait past the 250ms debounce window and confirm neither field resurrects and no stale save fires.
      await new Promise(resolve => setTimeout(resolve, 350))
      expect(answerValue(field)).toBe('')
      expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
      expect(view.container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)
      expect(api.saveLessonState).not.toHaveBeenCalled()
      const savedLocal = JSON.parse(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.dec.add') || '{}') as api.Grade4LessonState & { local_dirty?: boolean }
      expect(savedLocal.client_seq).toBe(6)
      expect(savedLocal.draft).toBeUndefined()
      expect(savedLocal.visual_draft).toBeUndefined()
      expect(savedLocal.local_dirty).toBeUndefined()
      view.unmount()
    }

    // 2. Positive control: genuinely newer dirty local (seq 7 > server bookmark seq 6,
    // even while another topic's global high-water mark clientSeq is 20) MUST win for both
    // grid and text and queue a catch-up save with client_seq > 20.
    localStorage.clear()
    vi.mocked(api.saveLessonState).mockClear()
    localStorage.setItem(
      'mathua_g4_lesson_state:stu-1:arith.dec.add',
      JSON.stringify({
        concept_id: 'arith.dec.add',
        kp_index: 0,
        consecutive: 0,
        answered: 0,
        correct: 0,
        pending_question: { question: q1, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        draft: '190/10',
        visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
        client_seq: 7,
        local_dirty: true,
      }),
    )
    vi.mocked(api.getLessonState).mockResolvedValue(clearedServer)

    const newer = render(<LearnStepper conceptId="arith.dec.add" />)
    expect(await screen.findByText(q1)).toBeInTheDocument()
    const newerField = await findMathField()
    expect(answerValue(newerField)).toBe('190/10')
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Hide 2nd whole')
    expect(newer.container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(190)
    await waitFor(() =>
      expect(api.saveLessonState).toHaveBeenCalledWith(expect.objectContaining({
        concept_id: 'arith.dec.add',
        draft: '190/10',
        visual_draft: { tenths: 19, hundredths: 0, show_second_whole: true },
        client_seq: 21,
      })),
    )
    newer.unmount()
  })

  it('M2 Sentinel: bare numerator on frac.basics.equivalent prompts neutrally without submitting or penalizing, then grades full fractions once', async () => {
    const qEq = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 8.'
    const qNext = 'Write a fraction equal to \\(\\frac{2}{3}\\) with denominator 9.'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      kps: [{ label: 'Equivalent fractions', section: 'Equivalent fractions', subgoals: ['Multiply top and bottom by the same factor'], worked_example: '2/3 = 4/6', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 0 } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: qEq, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        { question: qNext, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '1/2 = 4/8', expected_answer: '4/8', xp: 1 } as never)
      .mockResolvedValueOnce({ correct: false, explanation: '2/3 = 6/9', expected_answer: '6/9', feedback: 'Check the factor.', xp: 0 } as never)

    render(<LearnStepper conceptId="frac.basics.equivalent" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(/with denominator 8/i)).toBeInTheDocument()

    // Bare right numerator (4) and bare wrong numerator (3) produce identical neutral guidance and zero API calls.
    const field = await findMathField()
    typeAnswer(field, '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const alert4 = (await screen.findByRole('alert')).textContent
    expect(alert4).toBe('Write the full fraction with denominator 8. Fill in the top and bottom numbers. On one line, put / between them.')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()

    typeAnswer(field, '3')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const alert3 = (await screen.findByRole('alert')).textContent
    expect(alert3).toBe(alert4)
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()

    // Completing as 4/8 clears guidance and submits once.
    typeAnswer(field, '4/8')
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(await screen.findByText(/You answered “4\/8”/)).toBeInTheDocument()
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('frac.basics.equivalent', '4/8', expect.any(Number), qEq)

    // Full wrong fraction (3/9) on the next item IS graded normally.
    expect(await screen.findByText(/with denominator 9/i)).toBeInTheDocument()
    const nextField = await findMathField()
    typeAnswer(nextField, '3/9')
    const checks = screen.getAllByRole('button', { name: 'Check' })
    fireEvent.click(checks[checks.length - 1])
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2))
    expect(api.submitStudyAnswer).toHaveBeenLastCalledWith('frac.basics.equivalent', '3/9', expect.any(Number), qNext)
  })

  it('checks the actual option set across family answer surfaces', async () => {
    const { incompleteAnswerGuidance } = await import('../lib/answerFormat')
    for (const size of [2, 3, 4, 5]) {
      const options = 'ABCDE'.slice(0, size).split('')
      const question = 'Which number?' + options.map((letter, i) => '\n\n' + letter + ') ' + (10 + i)).join('')
      const check = (s: string, family = true) => incompleteAnswerGuidance('arith.place.tens', question, s, family)
      for (const valid of options) expect(check(valid.toLowerCase())).toBeNull()
      expect(check('10')).toBeNull()
      expect(check('Z')).toMatch(/^Choose /)
      expect(check('Z', false)).toBeNull()
    }
  })

  it('protects two-option questions from unavailable letters without hiding genuine misses', async () => {
    const question = 'Does each piece represent one half?\n\nA) no\n\nB) yes'
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: {
      concept_id: 'frac.basics.parts', kp_index: 0, answered: 0, correct: 0, consecutive: 0,
      pending_question: { question, answer_input_mode: 'text' },
    } })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question: 'How many parts?' }] } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({ correct: false, expected_answer: 'yes', xp: 0 } as never)
    render(<LearnStepper conceptId="frac.basics.parts" />)
    const field = await screen.findByLabelText('Your answer')
    for (const value of ['D', 'c', 'AB']) {
      fireEvent.change(field, { target: { value } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      expect(api.submitStudyAnswer).not.toHaveBeenCalled()
      expect(screen.getByRole('alert')).toHaveTextContent('Choose A or B.')
    }
    expect(field).toHaveAttribute('placeholder', 'A–B')
    fireEvent.click(screen.getByRole('button', { name: /A\s*no/i }))
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('frac.basics.parts', 'A', expect.any(Number), question)
  })

  it.each([
    ['B', '$2.45', false],
    ['C', '$2.55', true],
  ] as const)('repeats the printed money choice %s without source escapes', async (letter, price, correct) => {
    const conceptId = 'arith.money.change'
    const question = 'A map costs \\$4.30 and a pouch costs \\$3.15. Paid with a \\$10.00 bill, how much change should be returned?\n\nA) \\$1.45\n\nB) \\$2.45\n\nC) \\$2.55\n\nD) \\$1.65'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: conceptId,
      kps: [{ label: 'Count up', worked_example: 'Count from the price to the bill.', subgoals: [], assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question, answer_hint: 'Pick one option.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct, expected_answer: '\\$2.55', explanation: 'Count up from \\$7.45.', xp: 0,
    } as never)

    render(<LearnStepper conceptId={conceptId} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    const choices = await screen.findByRole('group', { name: 'Answer choices' })
    const choice = within(choices).getByRole('button', { name: new RegExp(`^${letter}\\s*\\$`) })
    expect(within(choice).getByText(price)).toBeVisible()
    fireEvent.click(choice)
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const recap = await screen.findByText(/You answered/)
    expect(recap.textContent).toBe(`You answered “${letter}” (${price})`)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(api.submitStudyAnswer).toHaveBeenCalledWith(conceptId, letter, expect.any(Number), question)
  })

  it('formats revealed 4+ digit answers with commas and shows MC choice value alongside letter', async () => {
    const mcQ = 'What number equals 4 tens and 14 ones?\n\nA) 44\n\nB) 54\n\nC) 64\n\nD) 414'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.sub.zeros',
      kps: [{ label: 'Subtract across zeros', section: 'Subtract across zeros', subgoals: ['Trade across zeros'], worked_example: '400 - 158 = 242', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.sub.zeros',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 0 } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: mcQ, answer_hint: 'Pick one option.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      explanation: 'Check regrouping.',
      expected_answer: '1285',
      diagnosis: 'Do not glue the digits side by side.',
      xp: 0,
    } as never)

    render(<LearnStepper conceptId="arith.sub.zeros" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(/What number equals 4 tens and 14 ones/i)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /D\s*414/i }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/You answered “D” \(414\)/)).toBeInTheDocument()
    expect(screen.queryByText('1,285')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    expect(screen.getByText('1,285')).toBeInTheDocument()
  })

  it('restores a blank strip partition without inventing an answer', async () => {
    const concept = 'frac.basics.equivalent'
    const question = 'A strip has \\(\\frac{1}{2}\\) shaded. Write the same amount as a fraction with denominator 6.'
    const state = { concept_id: concept, kp_index: 0, answered: 0, correct: 0, consecutive: 0, pending_question: { question } }
    vi.mocked(api.getLessonKPs).mockResolvedValue({ ...kpsPayload, concept_id: concept, kps: kpsPayload.kps.slice(0, 1) })
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state })
    vi.mocked(api.getLessonPractice).mockResolvedValue({ questions: [{ question }] } as never)
    const first = render(<LearnStepper conceptId={concept} />)
    const plus = await screen.findByRole('button', { name: 'More equal parts' })
    for (let i = 0; i < 5; i++) fireEvent.click(plus)
    first.unmount()
    const saved = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    expect(saved).toMatchObject({ answered: 0, visual_draft: { strip_parts: 6 } })
    expect(saved.draft ?? '').toBe('')
    localStorage.clear()
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: saved, clientSeq: saved.client_seq ?? 0 })
    const reopened = render(<LearnStepper conceptId={concept} />)
    const sliders = await screen.findAllByRole('slider')
    expect(sliders.map(x => (x as HTMLInputElement).value)).toEqual(['6', '0'])
    expect(screen.getByRole('button', { name: 'Check' })).toBeDisabled()
    const field = await findMathField()
    typeAnswer(field, '9/12')
    expect(sliders.map(x => (x as HTMLInputElement).value)).toEqual(['12', '9'])
    typeAnswer(field, '')
    reopened.unmount()
    const cleared = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    expect(cleared).toMatchObject({ answered: 0, visual_draft: { strip_parts: 12 } })
    expect(cleared.draft ?? '').toBe('')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()

    // An equation with no strip must never leave an invisible partition
    // after the child clears the typed answer.
    localStorage.clear()
    const equation = 'Write a fraction equal to \\(\\frac{1}{2}\\) with denominator 6.'
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, state: { ...state, pending_question: { question: equation } },
    })
    vi.mocked(api.saveLessonState).mockClear()
    const plain = render(<LearnStepper conceptId={concept} />)
    const plainField = await findMathField()
    expect(screen.queryByRole('slider')).toBeNull()
    typeAnswer(plainField, '3/6')
    typeAnswer(plainField, '')
    plain.unmount()
    const empty = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    expect(empty.pending_question?.question).toBe(equation)
    expect(empty.draft ?? '').toBe('')
    expect(empty.visual_draft).toBeUndefined()
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
  })

  it('clears incomplete-fraction alert when visual strip updates answer and records lesson completion immediately on final check', async () => {
    const stripQ = 'A strip has \\(\\frac{1}{2}\\) shaded. Write the same amount as a fraction with denominator 8.'
    const q2 = 'A strip has \\(\\frac{2}{3}\\) shaded. Write the same amount as a fraction with denominator 6.'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      kps: [{ label: 'Equivalent fractions', section: 'Equivalent fractions', subgoals: ['Multiply top and bottom'], worked_example: '2/3 = 4/6', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 0 } as never)
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: stripQ, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
        { question: q2, answer_hint: 'Write your answer as a fraction.', answer_input_mode: 'text' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '1/2 = 4/8', expected_answer: '4/8', xp: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '2/3 = 4/6', expected_answer: '4/6', xp: 1 } as never)

    const { readHomeContinuity } = await import('../lib/nightfallStudyBlock')
    render(<LearnStepper conceptId="frac.basics.equivalent" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByTestId('fraction-equivalent-strip')).toBeInTheDocument()

    // Bare "4/" shows alert; using the strip "+" control clears the alert immediately without stale error.
    const field = await findMathField()
    typeAnswer(field, '4/')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Write the full fraction with denominator 8')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole('button', { name: 'More equal parts' }))
    expect(screen.queryByRole('alert')).toBeNull()

    // Finish the 2-in-a-row single-section lesson and confirm Home continuity is recorded immediately.
    typeAnswer(field, '4/8')
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(await screen.findByText(/denominator 6/i)).toBeInTheDocument()

    const fields = document.querySelectorAll('math-field, input[placeholder="Your answer"]')
    typeAnswer(fields[fields.length - 1] as HTMLElement, '4/6')
    const checks = screen.getAllByRole('button', { name: 'Check' })
    fireEvent.click(checks[checks.length - 1])
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2))
    expect(readHomeContinuity()).toBe('Earlier today you worked through Equivalent fractions.')
  })

  it('lets a learner try the comparison cue without changing either answer', async () => {
    const cid = 'frac.ops.compare'
    const question = 'Compare \\(\\frac{2}{3}\\) and \\(\\frac{1}{2}\\).'
    const retry = 'Compare \\(\\frac{4}{5}\\) and \\(\\frac{1}{4}\\).'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: cid,
      kps: [{ label: 'Compare fractions', section: 'Compare fractions', subgoals: ['Shade equal wholes'], worked_example: '3/4 > 1/2', assets: [] }],
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({ concept_id: cid, eligible: true, prerequisites: [] } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true, clientSeq: 2,
      state: { concept_id: cid, kp_index: 0, consecutive: 1, answered: 1, correct: 1, client_seq: 2, pending_question: { question } },
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [{ question: retry, answer_hint: 'Answer <, > or =.', answer_input_mode: 'text' }],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false, diagnosis: 'Where does two thirds land?', expected_answer: '>', explanation: 'Compare 4/6 and 3/6.',
      xp: 0,
    } as never)
    const mount = () => render(<LearnStepper conceptId={cid} />)
    const firstVisit = mount()
    fireEvent.click(await screen.findByRole('button', { name: '2/3 is less than 1/2' }))
    expect(screen.queryByTestId('fraction-compare-workbench')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const cue = await screen.findByText('Where does two thirds land?')
    const card = within(cue.closest<HTMLElement>('[data-feedback-card="miss"]')!)
    const a = card.getByRole('button', { name: 'More shaded parts on first bar' })
    const b = card.getByRole('button', { name: 'More shaded parts on second bar' })
    expect(a).toBeEnabled()
    expect(b).toBeEnabled()
    expect(card.queryByRole('group', { name: 'Choose comparison symbol' })).toBeNull()
    expect(card.queryByTestId('fraction-compare-bars')).toBeNull()
    expect(card.queryByText(/Compare 4\/6/)).toBeNull()
    expect(card.getByText(/You answered/)).toHaveTextContent('“<”')
    const next = await screen.findByRole('button', { name: '4/5 is greater than 1/4' })
    fireEvent.click(next)
    act(() => { a.click(); a.click(); b.click() })
    expect(card.getByText('First bar (2/3): 2/3 shaded')).toBeVisible()
    expect(card.getByText('Second bar (1/2): 1/2 shaded')).toBeVisible()
    const saved = () => vi.mocked(api.saveLessonState).mock.calls.at(-1)?.[0]
    await waitFor(() => expect(saved()).toMatchObject({ draft: '>', pending_question: { question: retry } }))
    expect(saved()?.visual_draft).toBeUndefined()
    fireEvent.click(card.getByTestId('show-worked-answer'))
    expect(card.getByTestId('fraction-compare-bars')).toBeVisible()
    expect(card.getByText(/Compare 4\/6/)).toBeVisible()
    expect(next).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(card.getByTestId('show-worked-answer'))
    expect(card.getByText('First bar (2/3): 2/3 shaded')).toBeVisible()
    expect(saved()?.visual_draft).toBeUndefined()
    firstVisit.unmount()

    const resume = async () => {
      const bookmark = saved()!
      vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: bookmark, clientSeq: bookmark.client_seq })
      const visit = mount()
      const hint = await screen.findByText('Where does two thirds land?')
      expect(screen.getByRole('button', { name: '4/5 is greater than 1/4' })).toHaveAttribute('aria-pressed', 'true')
      const panel = within(hint.closest<HTMLElement>('[data-feedback-card="miss"]')!)
      expect(panel.getByText(/You answered/)).toHaveTextContent('“<”')
      return { visit, panel }
    }
    const again = await resume()
    expect(again.panel.getByText('First bar (2/3): 2/3 shaded')).toBeVisible()
    expect(again.panel.getByText('Second bar (1/2): 1/2 shaded')).toBeVisible()
    const beforeReset = vi.mocked(api.saveLessonState).mock.calls.length
    fireEvent.click(again.panel.getByRole('button', { name: /Reset/ }))
    expect(api.saveLessonState).toHaveBeenCalledTimes(beforeReset)
    again.visit.unmount()
    const cleared = await resume()
    expect(cleared.panel.getByText('First bar (2/3): 0/3 shaded')).toBeVisible()
    expect(cleared.panel.getByText('Second bar (1/2): 0/2 shaded')).toBeVisible()
    expect(vi.mocked(api.saveLessonState).mock.calls.every(([s]) => !s.visual_draft)).toBe(true)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
    expect(api.submitStudyAnswer).toHaveBeenCalledWith(cid, '<', expect.any(Number), question)
    cleared.visit.unmount()

    // Upgrade from a saved miss that predates cue IDs. Keep the original
    // shaded submission distinct from a later exploration and reset.
    const key = 'mathua_g4_lesson_state:stu-1:' + cid
    const old = JSON.parse(localStorage.getItem(key)!)
    delete old.correction.cueId
    old.correction.model = { compare_left: 1, compare_right: 0 }
    localStorage.setItem(key, JSON.stringify(old))
    const previous = await resume()
    expect(previous.panel.getByText('First bar (2/3): 1/3 shaded')).toBeVisible()
    fireEvent.click(previous.panel.getByRole('button', { name: 'More shaded parts on first bar' }))
    fireEvent.click(previous.panel.getByRole('button', { name: 'More shaded parts on second bar' }))
    previous.visit.unmount()
    const edited = await resume()
    expect(edited.panel.getByText('First bar (2/3): 2/3 shaded')).toBeVisible()
    expect(edited.panel.getByText('Second bar (1/2): 1/2 shaded')).toBeVisible()
    fireEvent.click(edited.panel.getByRole('button', { name: /Reset/ }))
    edited.visit.unmount()
    const reset = await resume()
    expect(reset.panel.getByText('First bar (2/3): 0/3 shaded')).toBeVisible()
    expect(reset.panel.getByText('Second bar (1/2): 0/2 shaded')).toBeVisible()
    expect(JSON.parse(localStorage.getItem(key)!).correction.model).toEqual(old.correction.model)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('EU-04: persists frac.ops.compare shaded bars across reload, honors explicit Reset and clears on next item', async () => {
    const cmpQ = 'Compare \\(\\frac{4}{5}\\) and \\(\\frac{1}{4}\\).'
    const cmpQ2 = 'Compare \\(\\frac{2}{3}\\) and \\(\\frac{3}{8}\\).'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.ops.compare',
      kps: [{ label: 'Compare fractions', section: 'Compare fractions', subgoals: ['Shade equal wholes'], worked_example: '3/4 > 1/2', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'frac.ops.compare',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    let savedBookmark: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: savedBookmark,
      clientSeq: savedBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async st => {
      savedBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: cmpQ, answer_hint: 'Answer <, > or =.', answer_input_mode: 'text' },
        { question: cmpQ2, answer_hint: 'Answer <, > or =.', answer_input_mode: 'text' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      explanation: 'Compare lengths.',
      expected_answer: '>',
      xp: 0,
    } as never)

    const first = render(<LearnStepper conceptId="frac.ops.compare" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByTestId('fraction-compare-workbench')).toBeInTheDocument()

    // Shade partial/non-key bars (2/5 and 3/4) + choose '>' so we prove learner work is restored, not the key.
    fireEvent.click(screen.getByTestId('cmp-bar-a-seg-2'))
    fireEvent.click(screen.getByTestId('cmp-bar-b-seg-3'))
    fireEvent.click(screen.getByRole('button', { name: '4/5 is greater than 1/4' }))

    await waitFor(() => expect(savedBookmark?.visual_draft).toEqual({ compare_left: 2, compare_right: 3 }))
    expect(savedBookmark?.draft).toBe('>')
    first.unmount()

    // Reload: exact partial shading (2/5 and 3/4) and '>' survive.
    const second = render(<LearnStepper conceptId="frac.ops.compare" />)
    expect(await screen.findByText('First bar (4/5): 2/5 shaded')).toBeInTheDocument()
    expect(screen.getByText('Second bar (1/4): 3/4 shaded')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '4/5 is greater than 1/4' })).toHaveAttribute('aria-pressed', 'true')

    // Explicit Reset clears both bars and omits visual_draft on save.
    fireEvent.click(screen.getByRole('button', { name: 'Reset' }))
    expect(screen.getByText('First bar (4/5): 0/5 shaded')).toBeInTheDocument()
    expect(screen.getByText('Second bar (1/4): 0/4 shaded')).toBeInTheDocument()
    await waitFor(() => expect(savedBookmark?.visual_draft).toBeUndefined())

    // Shade 4/5 and 1/4, then submit: submitStudyAnswer never receives visual_draft and next item starts at 0/3 and 0/8.
    fireEvent.click(screen.getByTestId('cmp-bar-a-seg-4'))
    fireEvent.click(screen.getByTestId('cmp-bar-b-seg-1'))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('frac.ops.compare', '>', expect.any(Number), cmpQ)
    expect(await screen.findByText('First bar (2/3): 0/3 shaded')).toBeInTheDocument()
    expect(screen.getByText('Second bar (3/8): 0/8 shaded')).toBeInTheDocument()
    second.unmount()
  })

  it('EU-04: persists arith.sub.zeros regrouping trades across reload, honors Reset and clears on next item', async () => {
    const subQ = 'What is 700 minus 584?'
    const subQ2 = 'What is 600 minus 247?'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.sub.zeros',
      kps: [{ label: 'Subtract across zeros', section: 'Subtract across zeros', subgoals: ['Trade across zeros'], worked_example: '400 - 158 = 242', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.sub.zeros',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    let savedBookmark: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: savedBookmark,
      clientSeq: savedBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async st => {
      savedBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: subQ, answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
        { question: subQ2, answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValueOnce({
      correct: false,
      diagnosis: 'Watch the middle zero.',
      explanation: 'Check ones.',
      expected_answer: '116',
      xp: 0,
    } as never)

    const first = render(<LearnStepper conceptId="arith.sub.zeros" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByTestId('sub-zeros-workbench')).toBeInTheDocument()

    // Trade 1 H -> 10 T, then 1 T -> 10 O (600 + 90 + 10) and type partial "11".
    fireEvent.click(screen.getByRole('button', { name: 'Trade 1 H → 10 T' }))
    fireEvent.click(screen.getByRole('button', { name: 'Trade 1 T → 10 O' }))
    expect(screen.getByTestId('sub-zeros-conservation')).toHaveTextContent('600 + 90 + 10 = 700')
    const input = screen.getByLabelText('Your answer') as HTMLInputElement
    fireEvent.change(input, { target: { value: '11' } })

    await waitFor(() => expect(savedBookmark?.visual_draft).toEqual({ sub_trade_th: 0, sub_trade_h: 1, sub_trade_t: 1 }))
    expect(savedBookmark?.draft).toBe('11')
    first.unmount()

    // Reload: 600 + 90 + 10 and "11" survive intact.
    const second = render(<LearnStepper conceptId="arith.sub.zeros" />)
    expect(await screen.findByTestId('sub-zeros-conservation')).toHaveTextContent('600 + 90 + 10 = 700')
    expect((screen.getByLabelText('Your answer') as HTMLInputElement).value).toBe('11')

    // Explicit Reset restores 700 + 0 + 0 and clears visual_draft.
    fireEvent.click(screen.getByRole('button', { name: 'Reset' }))
    expect(screen.getByTestId('sub-zeros-conservation')).toHaveTextContent('700 + 0 + 0 = 700')
    await waitFor(() => expect(savedBookmark?.visual_draft).toBeUndefined())

    // Submit and verify next item (600 - 247) starts untraded at 600 + 0 + 0.
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('arith.sub.zeros', '11', expect.any(Number), subQ)
    expect(await screen.findByTestId('sub-zeros-conservation')).toHaveTextContent('600 + 0 + 0 = 600')
    expect(screen.queryByTestId('sub-zeros-proof')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    const proof = screen.getByTestId('sub-zeros-proof')
    expect(screen.getByText('Watch the middle zero.').compareDocumentPosition(proof) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    second.unmount()
    render(<LearnStepper conceptId="arith.sub.zeros" />)
    expect(await screen.findByText('Watch the middle zero.')).toBeVisible()
    expect(screen.queryByTestId('sub-zeros-proof')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show worked answer' }))
    expect(screen.getByTestId('sub-zeros-proof')).toBeVisible()
    expect(screen.getAllByRole('button', { name: 'Check' })).toHaveLength(1)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)
  })

  it('hides worked answer behind Show worked answer when a usable cue exists, preserving reload, second-miss support, no-cue help and fresh retry', async () => {
    const kit1 = 'Each lantern kit uses 9 top panes and 10 side panes. How many glass panes are needed for 6 kits? (enter a number)'
    const kit2 = 'Each lantern kit uses 8 top panes and 7 side panes. How many glass panes are needed for 4 kits? (enter a number)'
    const kit3 = 'Each lantern kit uses 5 top panes and 12 side panes. How many glass panes are needed for 3 kits? (enter a number)'
    let savedBookmark: api.Grade4LessonState | null = null
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.word.multi_step',
      kps: [{ ordinal: 1, label: 'Solve stories with two or three steps', subgoals: ['Find the amount for one kit first.', 'Add two group totals in a third step when needed.'], worked_example: '4 kits of 5 + 6 = 44.', assets: [] }],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.word.multi_step', eligible: true, state: 'available', prerequisites: [],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: savedBookmark,
      clientSeq: savedBookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async st => {
      savedBookmark = st
      return true
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: kit1, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: kit2, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        { question: kit3, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({
        correct: false,
        feedback: 'Incorrect',
        diagnosis: 'That is the number of panes for 1 kit. Now multiply by the number of kits.',
        explanation: 'Step 1: 9 + 10 = 19 panes per kit. Step 2: 19 x 6 = 114 panes in all.',
        expected_answer: '114',
        practice_focus: 'add_mul',
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: false,
        feedback: 'Incorrect',
        diagnosis: 'That is the number of panes for 1 kit. Now multiply by the number of kits.',
        explanation: 'Step 1: 8 + 7 = 15 panes per kit. Step 2: 15 x 4 = 60 panes in all.',
        expected_answer: '60',
        practice_focus: 'add_mul',
        halted: true,
        xp: 0,
        streak: 0,
      } as never)
      .mockResolvedValueOnce({
        correct: false,
        feedback: 'Incorrect',
        diagnosis: '',
        explanation: 'Step 1: 5 + 12 = 17. Step 2: 17 x 3 = 51.',
        expected_answer: '51',
        xp: 0,
        streak: 0,
      } as never)

    const first = render(<LearnStepper conceptId="arith.word.multi_step" />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '19' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    // Cue is visible immediately; Answer 114 and worked steps stay collapsed; fresh retry is ready with no forced tap.
    expect(await screen.findByText(/panes for 1 kit/i)).toBeVisible()
    expect(screen.queryByText('114')).toBeNull()
    expect(screen.queryByText(/19 x 6 = 114/)).toBeNull()
    const revealBtn = screen.getByRole('button', { name: 'Show worked answer' })
    expect(revealBtn).toHaveAttribute('aria-expanded', 'false')
    expect(await screen.findByText(kit2)).toBeVisible()
    // The number of tips is not the number of calculations in a story.
    const tips = screen.getByText('Planning tips')
    fireEvent.click(tips)
    expect(tips.closest('details')).toHaveTextContent('Add two group totals in a third step')
    expect(tips.closest('details')).not.toHaveTextContent(/Step [12]:|Steps \(2\)/)

    // Disclosing reveals 114 and worked steps; reload resets the disclosure to collapsed.
    fireEvent.click(revealBtn)
    expect(screen.getByRole('button', { name: 'Hide worked answer' })).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByText('114')).toBeVisible()
    expect(screen.getByText(/19 x 6 = 114/)).toBeVisible()
    first.unmount()

    const reloaded = render(<LearnStepper conceptId="arith.word.multi_step" />)
    expect(await screen.findByText(/panes for 1 kit/i)).toBeVisible()
    expect(screen.queryByText('114')).toBeNull()
    expect(screen.getByRole('button', { name: 'Show worked answer' })).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getByText('Planning tips').closest('details')).toHaveAttribute('open')

    // Learner can answer the fresh retry directly without tapping Show worked answer; second miss shows Step-by-step check immediately while hiding 60.
    const inputs = screen.getAllByLabelText('Your answer')
    fireEvent.change(inputs[inputs.length - 1]!, { target: { value: '15' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByTestId('second-miss-scaffold')).toBeVisible()
    expect(screen.queryByText('60')).toBeNull()

    // Miss without a usable cue shows Answer 51 and How immediately with no disclosure gate.
    const inputs3 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs3[inputs3.length - 1]!, { target: { value: '99' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('51')).toBeVisible()
    expect(screen.getByText(/17 x 3 = 51/)).toBeVisible()
    reloaded.unmount()
  })

  it('R1: arith.place.expanded KP2 guides 6048/1 and 6049/1 neutrally without submitting, accepts 6,048 once and scores sibling 8,206 as a miss', async () => {
    const qKP2 = 'Write 6,000 + 40 + 8 as a single whole number. (enter a number)'
    const qKP2Sib = 'Write 8,000 + 200 + 5 as a single whole number. (enter a number)'
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.place.expanded',
      kps: [
        { label: 'Expanded form', section: 'Expanded form', subgoals: ['Split nonzero place values'], worked_example: '4,305 = 4,000 + 300 + 5', assets: [] },
        { label: 'Single whole number', section: 'Single whole number', subgoals: ['Recombine place values'], worked_example: '5,000 + 20 + 3 = 5,023', assets: [] },
      ],
      diagram: null,
    } as never)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      concept_id: 'arith.place.expanded',
      eligible: true,
      state: 'available',
      prerequisites: [],
    } as never)
    vi.mocked(api.getLessonState).mockResolvedValue({
      authoritative: true,
      state: {
        concept_id: 'arith.place.expanded',
        kp_index: 1,
        consecutive: 0,
        answered: 2,
        correct: 2,
        pending_question: {
          question: qKP2,
          answer_hint: 'Answer with a whole number.',
          answer_input_mode: 'numeric',
        },
      },
      clientSeq: 2,
    })
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      questions: [
        { question: qKP2Sib, answer_hint: 'Answer with a whole number.', answer_input_mode: 'numeric' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '6,000 + 40 + 8 = 6,048.', expected_answer: '6048', xp: 1 } as never)
      .mockResolvedValueOnce({ correct: false, explanation: 'Check the ones column.', expected_answer: '8205', xp: 0 } as never)

    const beforeReload = render(<LearnStepper conceptId="arith.place.expanded" />)
    expect(await screen.findByText(/Write 6,000 \+ 40 \+ 8 as a single whole number/i)).toBeInTheDocument()
    expect(screen.getByText(/2\/2 correct/)).toBeInTheDocument()

    // 6048/1 and 6049/1 both get identical neutral guidance with zero submitStudyAnswer calls and unchanged 2/2 score.
    const field = screen.getByLabelText('Your answer') as HTMLInputElement
    fireEvent.change(field, { target: { value: '6048/1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const msgEq = (await screen.findByRole('alert')).textContent
    expect(msgEq).toBe('Write your answer as one whole number, not a fraction.')
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
    expect(screen.getByText(/2\/2 correct/)).toBeInTheDocument()

    fireEvent.change(field, { target: { value: '6049/1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect((await screen.findByRole('alert')).textContent).toBe(msgEq)
    expect(api.submitStudyAnswer).not.toHaveBeenCalled()
    expect(screen.getByText(/2\/2 correct/)).toBeInTheDocument()

    // Valid whole number 6,048 submits once and scores Correct (3/3).
    fireEvent.change(field, { target: { value: '6,048' } })
    expect(screen.queryByRole('alert')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1))
    expect(api.submitStudyAnswer).toHaveBeenCalledWith('arith.place.expanded', '6,048', expect.any(Number), qKP2)

    // Keep the most recent explanation on same-section resume without regrading it.
    await screen.findByText(qKP2Sib)
    beforeReload.unmount()
    const saved = vi.mocked(api.saveLessonState).mock.calls.at(-1)![0]
    expect(saved.pending_question?.question).toBe(qKP2Sib)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: saved, clientSeq: saved.client_seq ?? 0 })
    render(<LearnStepper conceptId="arith.place.expanded" />)
    await screen.findByText(qKP2Sib)
    expect(document.querySelector('[data-feedback-card="correct"]')).toHaveTextContent('6,048')
    expect(screen.getByText(/3\/3 correct/)).toBeInTheDocument()
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)

    // Generated KP2 sibling rejects fraction neutrally, then scores 8,206 as a genuine miss.
    expect(await screen.findByText(/Write 8,000 \+ 200 \+ 5 as a single whole number/i)).toBeInTheDocument()
    const inputs = screen.getAllByLabelText('Your answer')
    const sibInput = inputs[inputs.length - 1] as HTMLInputElement
    fireEvent.change(sibInput, { target: { value: '8205/1' } })
    const checks = screen.getAllByRole('button', { name: 'Check' })
    fireEvent.click(checks[checks.length - 1])
    expect(await screen.findByRole('alert')).toHaveTextContent(msgEq!)
    expect(api.submitStudyAnswer).toHaveBeenCalledTimes(1)

    fireEvent.change(sibInput, { target: { value: '8,206' } })
    fireEvent.click(checks[checks.length - 1])
    await waitFor(() => expect(api.submitStudyAnswer).toHaveBeenCalledTimes(2))
    expect(api.submitStudyAnswer).toHaveBeenLastCalledWith('arith.place.expanded', '8,206', expect.any(Number), qKP2Sib)
  })
})

it('recovers pending scratch after immediate reload without overwriting a newer server revision', async () => {
  sessionStorage.clear()
  vi.mocked(auth.getGuestId).mockReturnValue('scratch-owner')
  vi.mocked(auth.getToken).mockReturnValue(null)
  vi.spyOn(auth, 'getAuthHeaders').mockReturnValue({ Authorization: 'Bearer test' })
  let revision = 2
  const request = vi.spyOn(auth, 'authedFetch').mockImplementation(async (_, init) => {
    if ('text' in JSON.parse(String(init?.body))) return new Promise<Response>(() => {})
    return new Response(JSON.stringify({ text: 'saved', revision }))
  })
  const open = async (expected: string) => {
    const view = render(<Scratch scope="lesson" item="note-one" />)
    fireEvent.click(view.getByRole('button', { name: /Scratch work/ }))
    const input = view.getByLabelText('My working space')
    await waitFor(() => expect(input).toHaveValue(expected))
    expect(input).toBeEnabled()
    return { view, input }
  }
  try {
    const first = await open('saved')
    fireEvent.change(first.input, { target: { value: 'latest' } })
    first.view.unmount()
    const second = await open('latest')
    expect(second.input).toHaveValue('latest')
    second.view.unmount()
    revision++
    const third = await open('saved')
    expect(third.input).toHaveValue('saved')
    third.view.unmount()
  } finally {
    request.mockRestore()
    vi.restoreAllMocks()
    sessionStorage.clear()
  }
})

describe('Opening a working space', () => {
  beforeEach(() => {
    vi.mocked(auth.getGuestId).mockReturnValue('note-owner')
    vi.mocked(auth.getToken).mockReturnValue(null)
    vi.spyOn(auth, 'getAuthHeaders').mockReturnValue({ Authorization: 'Bearer test' })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    sessionStorage.clear()
  })

  function delayedSheet(scope: 'lesson' | 'review' | 'practice') {
    let answer!: (response: Response) => void
    const read = new Promise<Response>(resolve => { answer = resolve })
    const writes: unknown[] = []
    vi.spyOn(auth, 'authedFetch').mockImplementation(async (_, init) => {
      const data = JSON.parse(String(init?.body))
      if (!('text' in data)) return (await read).clone()
      writes.push(data)
      return Response.json({ text: data.text, revision: data.revision + 1 })
    })
    const view = render(<Scratch scope={scope} item="current" />)
    const toggle = view.getByRole('button', { name: 'Scratch work' })
    fireEvent.click(toggle)
    const input = view.getByLabelText('My working space')
    const finish = async (text: string) => {
      await act(async () => { answer(Response.json({ text, revision: 7 })) })
    }
    return { view, toggle, input, finish, writes }
  }

  it.each(['lesson', 'review', 'practice'] as const)('keeps the first line during the initial %s read', async scope => {
    const { input, finish, writes, toggle } = delayedSheet(scope)
    expect(input).toHaveFocus()
    fireEvent.change(input, { target: { value: '5100 + 5000 = 10100' } })
    expect(writes).toHaveLength(0)
    fireEvent.click(toggle)
    toggle.focus()
    await finish('')
    expect(toggle).toHaveFocus()
    expect(writes).toEqual([{ scope, item: 'current', revision: 7, text: '5100 + 5000 = 10100' }])
    fireEvent.click(toggle)
    expect(input).toHaveFocus()
    expect(input).toHaveValue('5100 + 5000 = 10100')
  })

  it('keeps the prior revision, permits undo and never takes focus back after the initial click', async () => {
    const { input, finish, writes, toggle } = delayedSheet('lesson')
    fireEvent.change(input, { target: { value: '4 + 5' } })
    toggle.focus()
    await finish('3 + 2')
    expect(input).toHaveValue('3 + 2\n4 + 5')
    expect(toggle).toHaveFocus()
    expect(writes).toEqual([{ scope: 'lesson', item: 'current', revision: 7, text: '3 + 2\n4 + 5' }])
    fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(input).toHaveValue('3 + 2')
  })

  it('does not restore or post the previous learner’s notes on a profile change', async () => {
    const { input, finish, writes, toggle } = delayedSheet('lesson')
    fireEvent.change(input, { target: { value: '3+6' } })
    vi.mocked(auth.getAuthHeaders).mockReturnValue({ Authorization: 'Bearer another-test' })
    fireEvent(window, new Event('auth-changed'))
    await finish('5+9')
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(input).toHaveValue('')
    expect(input).toBeDisabled()
    expect(writes).toHaveLength(0)
  })

  it('never truncates or posts a combined note over the limit', async () => {
    const { input, finish, writes } = delayedSheet('lesson')
    const old = 'x'.repeat(999)
    fireEvent.change(input, { target: { value: '42' } })
    await finish(old)
    expect(input).toHaveValue(old + '\n42')
    expect(screen.getByRole('status')).toHaveTextContent(/too long to save/i)
    fireEvent.blur(input)
    expect(writes).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(input).toHaveValue(old)
  })

  it('carries the opening line through an immediate reload of the same item only', async () => {
    const { view, input, finish, writes } = delayedSheet('lesson')
    fireEvent.change(input, { target: { value: '2+8' } })
    view.unmount()
    await finish('1+3')
    expect(writes).toHaveLength(0)
    const next = render(<Scratch scope="lesson" item="other" />)
    fireEvent.click(next.getByRole('button', { name: 'Scratch work' }))
    await waitFor(() => expect(next.getByLabelText('My working space')).toHaveValue('1+3'))
    next.unmount()
    const again = render(<Scratch scope="lesson" item="current" />)
    fireEvent.click(again.getByRole('button', { name: 'Scratch work' }))
    await waitFor(() => expect(again.getByLabelText('My working space')).toHaveValue('1+3\n2+8'))
    expect(writes).toEqual([{ scope: 'lesson', item: 'current', revision: 7, text: '1+3\n2+8' }])
  })
})
