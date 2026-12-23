import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LearnStepper from '../components/LearnStepper'
import * as api from '../lib/api'
import * as auth from '../lib/auth'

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
      ],
    } as never)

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
    expect(mcInput).toHaveAttribute('placeholder', 'A–D')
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

    render(<LearnStepper conceptId="arith.add.four_digit" />)
    const input = (await screen.findByLabelText('Your answer')) as HTMLInputElement
    expect(input.value).toBe('3300')

    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText(/Nice work finishing Four-digit addition/i)).toBeInTheDocument()
    expect(screen.getByText(/Fresh answers you get right on your own help your star shine\./i)).toBeInTheDocument()
    expect(screen.queryByText(/will light its star/i)).toBeNull()
    expect(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit')).toBeNull()

    // In-flight catch-up save now resolves late: localStorage must stay cleared.
    resolveCatchUp(true)
    await Promise.resolve()
    await Promise.resolve()
    expect(localStorage.getItem('mathua_g4_lesson_state:stu-1:arith.add.four_digit')).toBeNull()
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
    expect(screen.getByText('Let’s pause, check the guide above and try a fresh problem below.')).toBeInTheDocument()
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

    expect(await screen.findByText(worked)).toBeInTheDocument()
    expect(screen.getAllByText(cue)).toHaveLength(1)
  })

  it('collapses KP 2+ worked example behind Show why when ThinkPrompt is present and shows diagram when referenced', async () => {
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.mixed.sub',
      diagram: '/diagrams/arithmetic/frac-mixed-sub-nightfall.svg',
      diagram_alt: 'Mixed number subtraction diagram',
      kps: [
        {
          ordinal: 1,
          label: 'Subtract without trading',
          subgoals: [],
          worked_example: 'Direct subtraction worked example.',
          assets: [],
        },
        {
          ordinal: 2,
          label: 'Subtract by trading 1 whole',
          subgoals: [],
          think_prompt: 'Before trading on 5 2/8 - 1 5/8, how many eighths do you get?',
          worked_example: 'The diagram shows the same split on 4 1/5 - 1 3/5: trade 1 whole for 5/5.',
          assets: [],
        },
      ],
    } as never)
    vi.mocked(api.getLessonPractice)
      .mockResolvedValueOnce({
        questions: [
          { question: '4 5/6 - 1 2/6 = ?', answer_input_mode: 'text' },
          { question: '5 4/6 - 2 1/6 = ?', answer_input_mode: 'text' },
        ],
      } as never)
      .mockResolvedValueOnce({
        questions: [{ question: '5 2/8 - 1 5/8 = ?', answer_input_mode: 'text' }],
      } as never)
    vi.mocked(api.submitStudyAnswer)
      .mockResolvedValueOnce({ correct: true, explanation: '3 3/6', expected_answer: '3 3/6', xp: 0, streak: 1 } as never)
      .mockResolvedValueOnce({ correct: true, explanation: '3 3/6', expected_answer: '3 3/6', xp: 0, streak: 2 } as never)

    const { container } = render(<LearnStepper conceptId="frac.mixed.sub" />)
    // Advance past KP 1 intro and pass KP 1 with 2 consecutive correct answers to reach KP 2 kpdiv
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('4 5/6 - 1 2/6 = ?')).toBeInTheDocument()
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '3 3/6' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    expect(await screen.findByText('5 4/6 - 2 1/6 = ?')).toBeInTheDocument()
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '3 3/6' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    // KP 2 ThinkPrompt is visible and its <details> worked example starts collapsed (not spoiling the prediction)
    expect(await screen.findByTestId('think-before-reveal')).toHaveTextContent(/how many eighths/i)
    const kpDetails = container.querySelector('details')!
    expect(kpDetails).not.toHaveAttribute('open')
    fireEvent.click(screen.getByRole('button', { name: 'Show why →' }))
    expect(kpDetails).toHaveAttribute('open')
    expect(kpDetails.querySelector('figure img')).toHaveAttribute('src', '/diagrams/arithmetic/frac-mixed-sub-nightfall.svg')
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
})
