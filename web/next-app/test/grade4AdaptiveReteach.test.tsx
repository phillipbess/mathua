import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LearnStepper from '../components/LearnStepper'
import { buildGuidedReconstruction } from '../lib/grade4AdaptiveReteach'
import * as api from '../lib/api'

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
    familyPauseActive: vi.fn(),
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    getLessonState: vi.fn(),
    saveLessonState: vi.fn(),
    clearLessonState: vi.fn(),
    submitStudyAnswer: vi.fn(),
    getNext: vi.fn(),
    getProgress: vi.fn(),
  }
})

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <main>{children}</main>,
}))

vi.mock('../components/Footer', () => ({
  default: () => <footer />,
}))

describe('Workstream 3 genuine adaptive reteaching', () => {
  let bookmark: api.Grade4LessonState | null = null

  beforeEach(() => {
    vi.clearAllMocks()
    Element.prototype.scrollIntoView = vi.fn()
    localStorage.clear()
    sessionStorage.clear()
    localStorage.setItem('mathua_guest_id', 'guest_leo')
    bookmark = null
    vi.mocked(api.familyPauseActive).mockResolvedValue(false)
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'arith.place.hundreds',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.place.hundreds',
      kps: [
        {
          ordinal: 1,
          label: 'Hundreds, tens and ones',
          worked_example: 'Each place holds a value ten times the place to its right.',
          subgoals: ['Find the place column of the digit.', 'Multiply the digit by that place value.'],
        },
        {
          ordinal: 2,
          label: 'Building three-digit numbers',
          worked_example: 'Combine hundreds, tens and ones.',
          subgoals: ['Add each place value together.'],
        },
      ],
    } as never)
    vi.mocked(api.getLessonState).mockImplementation(async () => ({
      authoritative: true,
      state: bookmark,
      clientSeq: bookmark?.client_seq ?? 0,
    }))
    vi.mocked(api.saveLessonState).mockImplementation(async (state) => {
      bookmark = { ...state }
      return true
    })
    vi.mocked(api.clearLessonState).mockImplementation(async () => {
      bookmark = null
    })
    vi.mocked(api.getNext).mockResolvedValue({ primary: null, alternatives: [], generatedAt: new Date().toISOString() })
    vi.mocked(api.getProgress).mockResolvedValue({})
  })

  afterEach(() => {
    cleanup()
    vi.unstubAllEnvs()
  })

  it('shifts representation on miss 2, offers ungraded guided reconstruction on miss 3, survives reload and confirms same-facet recovery before advancing', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const queue = [
      'What is the value of the 3 in 396?',
      'What is the value of the 3 in 345?',
      'What is the value of the 6 in 625?',
      'What is the value of the 2 in 239?',
      'What is the value of the 3 in 253?',
      'What is the value of the 4 in 482?',
      'Write the number with 5 hundreds, 1 ten and 7 ones.',
    ]
    const answeredQs = new Set<string>()
    const focusHistory: Array<string | undefined> = []
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      focusHistory.push(opts?.focus)
      const nextQ = queue.find(q => !answeredQs.has(q)) ?? queue[queue.length - 1]
      return {
        concept_id: 'arith.place.hundreds',
        questions: [{ question: nextQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockImplementation(async (_cid, answer, _elapsed, question) => {
      if (question) answeredQs.add(question)
      if (question?.includes('396')) {
        return { correct: false, feedback: '', explanation: '3 hundreds is 300.', expected_answer: '300', diagnosis: '30 is 3 tens. Which place is the 3 in?', practice_focus: 'place_hundreds_named', xp: 0 }
      }
      if (question?.includes('345')) {
        return { correct: false, feedback: '', explanation: '3 hundreds is 300.', expected_answer: '300', diagnosis: '3 is 3 ones. Look at the hundreds column.', practice_focus: 'place_hundreds_named', xp: 0 }
      }
      if (question?.includes('625')) {
        return { correct: false, feedback: '', explanation: '6 hundreds is 600.', expected_answer: '600', diagnosis: '60 is 6 tens. Check the hundreds place.', practice_focus: 'place_hundreds_named', xp: 0 }
      }
      if (question?.includes('239')) {
        return { correct: answer === '200', feedback: '', explanation: '2 hundreds = 200.', expected_answer: '200', practice_focus: 'place_hundreds_named', xp: 10 }
      }
      if (question?.includes('253')) {
        return { correct: answer === '3', feedback: '', explanation: '3 ones = 3.', expected_answer: '3', practice_focus: 'place_hundreds_ones', xp: 10 }
      }
      return { correct: answer === '400', feedback: '', explanation: '4 hundreds = 400.', expected_answer: '400', practice_focus: 'place_hundreds_named', xp: 10 }
    })

    const first = render(<LearnStepper conceptId="arith.place.hundreds" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))

    // Miss 1 (396 -> 30): misconception cue only, no Stage 2 or Stage 3 scaffold.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '30' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/30 is 3 tens/i)
    expect(screen.queryByTestId('adaptive-reteach-shift')).toBeNull()
    expect(screen.queryByTestId('guided-reconstruction')).toBeNull()

    // Miss 2 (345 -> 3): Stage 2 representation shift appears with concrete place columns for 345.
    const inputs2 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs2[inputs2.length - 1], { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const shift = await screen.findByTestId('adaptive-reteach-shift')
    expect(shift).toHaveTextContent(/345/)
    expect(shift).toHaveTextContent(/3 hundreds/i)
    expect(screen.queryByTestId('guided-reconstruction')).toBeNull()

    // Miss 3 (625 -> 60): Stage 3 ungraded guided reconstruction appears ("Let's build 625 together").
    const inputs3 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs3[inputs3.length - 1], { target: { value: '60' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    const recon = await screen.findByTestId('guided-reconstruction')
    expect(recon).toHaveTextContent(/625/)
    expect(recon).toHaveTextContent(/6 hundreds = 600/i)
    expect(recon).toHaveTextContent(/2 tens = 20/i)
    expect(recon).toHaveTextContent(/5 ones = 5/i)

    // Completing the guided reconstruction awards ZERO server credit (no extra submitStudyAnswer call).
    const submitsBeforeRecon = vi.mocked(api.submitStudyAnswer).mock.calls.length
    fireEvent.change(screen.getByLabelText('Guided step'), { target: { value: '6' } })
    fireEvent.click(screen.getByRole('button', { name: 'Try step' }))
    await screen.findByText(/6 is in the hundreds place/i)
    expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(submitsBeforeRecon)

    // Reload after Miss 3 preserves section_misses=3 and restores Stage 3 reconstruction cleanly.
    await waitFor(() => {
      expect(bookmark?.section_misses).toBe(3)
      expect(bookmark?.retry_focus).toBe('place_hundreds_named')
      expect(bookmark?.pending_question?.question).toBe('What is the value of the 2 in 239?')
    })
    first.unmount()
    localStorage.clear()
    localStorage.setItem('mathua_guest_id', 'guest_leo')
    const second = render(<LearnStepper conceptId="arith.place.hundreds" />)
    const reloadedRecon = await screen.findByTestId('guided-reconstruction')
    expect(reloadedRecon).toBeVisible()
    // On a server-only reload with 239 pending, guided rebuild must never leak 239 or 200.
    expect(reloadedRecon).not.toHaveTextContent(/239|200/)

    // Success 1 on fresh hundreds (239 -> 200): removes scaffolding AND keeps retry_focus='place_hundreds_named'.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '200' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText('✓ Correct')
    await waitFor(() => {
      expect(bookmark?.section_misses ?? 0).toBe(0)
      expect(bookmark?.consecutive).toBe(1)
      expect(bookmark?.retry_focus).toBe('place_hundreds_named')
      expect(focusHistory[focusHistory.length - 1]).toBe('place_hundreds_named')
    })

    // Even if an unrelated ones-place prompt (253 -> 3) arrives, it MUST NOT advance the section.
    const inputsOnes = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputsOnes[inputsOnes.length - 1], { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => {
      expect(bookmark?.kp_index).toBe(0)
      expect(bookmark?.retry_focus).toBe('place_hundreds_named')
    })
    expect(screen.queryByText(/Building three-digit numbers/i)).toBeNull()

    // Confirmed fresh hundreds success (482 -> 400) clears retry_focus and advances to Section 2.
    const inputsConfirm = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputsConfirm[inputsConfirm.length - 1], { target: { value: '400' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/Building three-digit numbers/i)
    await waitFor(() => {
      expect(bookmark?.kp_index).toBe(1)
      expect(bookmark?.retry_focus).toBeUndefined()
    })
    second.unmount()
  })

  it('keeps flag-off lessons free of Grade 4 adaptive reteaching panels', async () => {
    vi.stubEnv('MATHUA_GRADE4', '0')
    vi.mocked(api.getLessonPractice).mockResolvedValue({
      concept_id: 'arith.place.hundreds',
      questions: [
        { question: 'What is the value of the 3 in 396?' },
        { question: 'What is the value of the 3 in 345?' },
        { question: 'What is the value of the 6 in 625?' },
      ],
    } as never)
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      feedback: '',
      explanation: '300',
      expected_answer: '300',
      xp: 0,
    })

    render(<LearnStepper conceptId="arith.place.hundreds" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))
    for (let i = 0; i < 3; i += 1) {
      const inputs = await screen.findAllByLabelText('Your answer')
      fireEvent.change(inputs[inputs.length - 1], { target: { value: '30' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(i + 1))
    }
    expect(screen.queryByTestId('adaptive-reteach-shift')).toBeNull()
    expect(screen.queryByTestId('guided-reconstruction')).toBeNull()
  })

  it('guards domain routing and disjoint active-question companions in Stage 3 reconstruction', () => {
    const dec = buildGuidedReconstruction('arith.dec.add', 'Add 1.4 + 2.3')
    expect(dec.title).toMatch(/1\.4/)
    expect(dec.expected).toBe('4')

    const frac = buildGuidedReconstruction('frac.add.same', 'Add 3/8 + 2/8')
    expect(frac.title).toMatch(/3\/8/)
    expect(frac.expected).toBe('8')

    const ord = buildGuidedReconstruction('arith.order_ops.basic', 'Compute 3 + 4 × 2')
    expect(ord.prompt).not.toMatch(/3 \+ 4/)

    const activeHundreds = buildGuidedReconstruction('arith.place.hundreds', 'What is the value of the 5 in 582?', true)
    expect(activeHundreds.lines.join(' ')).not.toMatch(/\b500\b|\b582\b/)

    const activeTens = buildGuidedReconstruction('arith.place.tens', 'What is the value of the 5 in 58?', true)
    expect(activeTens.prompt).toMatch(/tens/i)
    expect(activeTens.lines.join(' ')).not.toMatch(/hundreds|\b50\b|\b58\b/i)
  })
})
