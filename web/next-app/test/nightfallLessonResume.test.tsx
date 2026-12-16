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
  vi.mocked(api.saveLessonState).mockResolvedValue(undefined)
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
  })
})
