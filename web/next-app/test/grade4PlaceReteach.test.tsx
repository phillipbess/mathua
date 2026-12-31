import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LearnStepper from '../components/LearnStepper'
import AdaptiveReteachPanel from '../components/grade4/AdaptiveReteachPanel'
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

describe('R2b place-value comparison and tenfold-shift adaptive reteaching', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    Element.prototype.scrollIntoView = vi.fn()
    localStorage.clear()
    sessionStorage.clear()
    localStorage.setItem('mathua_guest_id', 'guest_leo')
    vi.mocked(api.familyPauseActive).mockResolvedValue(false)
    vi.mocked(api.getLessonState).mockResolvedValue({ authoritative: true, state: null, clientSeq: 0 })
    vi.mocked(api.saveLessonState).mockResolvedValue(true)
    vi.mocked(api.clearLessonState).mockResolvedValue(undefined)
    vi.mocked(api.getNext).mockResolvedValue({ primary: null, alternatives: [], generatedAt: new Date().toISOString() })
    vi.mocked(api.getProgress).mockResolvedValue({})
  })

  afterEach(() => {
    cleanup()
    vi.unstubAllEnvs()
  })

  it('engages tenfold value shifts and place-value ratios in arith.place.thousands KP 2 across fresh and reload', () => {
    // 1. Fresh tenfold-value cases (ones -> tens, tens -> hundreds, hundreds -> thousands).
    const tenOnes = buildGuidedReconstruction(
      'arith.place.thousands',
      'In 2,569, what is the value of a digit 9 that is 10 times as great as the 9 shown here? (enter a number)',
      false,
    )
    expect(tenOnes).not.toBeNull()
    expect(tenOnes!.prompt).toMatch(/10 times.*9.*2,569/i)
    expect(tenOnes!.expected).toBe('90')
    expect(tenOnes!.expected).not.toBe('2')

    const tenTens = buildGuidedReconstruction(
      'arith.place.thousands',
      'In 1,642, what is the value of a digit 4 that is 10 times as great as the 4 shown here? (enter a number)',
      false,
    )
    expect(tenTens?.expected).toBe('400')
    expect(tenTens?.confirm).toMatch(/hundreds/i)

    const tenHundreds = buildGuidedReconstruction(
      'arith.place.thousands',
      'In 3,718, what is the value of a digit 7 that is 10 times as great as the 7 shown here? (enter a number)',
      false,
    )
    expect(tenHundreds?.expected).toBe('7000')
    expect(tenHundreds?.confirm).toMatch(/thousands/i)

    // Active-reload tenfold-value preserves the 10x shift on a disjoint number without leaking 2,569 or 90.
    const tenReload = buildGuidedReconstruction(
      'arith.place.thousands',
      'In 2,569, what is the value of a digit 9 that is 10 times as great as the 9 shown here? (enter a number)',
      true,
    )
    expect(tenReload).not.toBeNull()
    expect(tenReload!.prompt).toMatch(/10 times/i)
    expect(tenReload!.expected).not.toBe('90')
    expect(Number(tenReload!.expected) % 10).toBe(0)
    expect([tenReload!.title, ...tenReload!.lines, tenReload!.prompt].join(' ')).not.toMatch(/2,569|\b90\b/)

    // 2. Fresh one-number and two-number ratios across 1-, 2- and 3-place gaps.
    const ratio1 = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the two 3s in 5,433. How many times as great is the value of the 3 on the left as the value of the 3 on the right? (enter a number)',
      false,
    )
    expect(ratio1?.prompt).toMatch(/how many times as great is 30 as 3/i)
    expect(ratio1?.expected).toBe('10')
    expect(ratio1?.expected).not.toBe('5')

    const ratio2 = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the two 6s in 8,646. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)',
      false,
    )
    expect(ratio2?.prompt).toMatch(/how many times as great is 600 as 6/i)
    expect(ratio2?.expected).toBe('100')

    const ratio3 = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the two 4s in 4,294. How many times as great is the value of the 4 on the left as the value of the 4 on the right? (enter a number)',
      false,
    )
    expect(ratio3?.prompt).toMatch(/how many times as great is 4,000 as 4/i)
    expect(ratio3?.expected).toBe('1000')

    const pair1 = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the digit 7 in 7,412 and in 3,759. How many times as great is the value of the 7 in 7,412 as in 3,759? (enter a number)',
      false,
    )
    expect(pair1?.prompt).toMatch(/how many times as great is 7,000 as 700/i)
    expect(pair1?.expected).toBe('10')

    const pair2 = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the digit 7 in 7,412 and in 3,579. How many times as great is the value of the 7 in 7,412 as in 3,579? (enter a number)',
      false,
    )
    expect(pair2?.prompt).toMatch(/how many times as great is 7,000 as 70/i)
    expect(pair2?.expected).toBe('100')

    // Active-reload ratio companions keep 1- vs 2-number structure on disjoint numbers with zero leak.
    const ratio2Reload = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the two 6s in 8,646. How many times as great is the value of the 6 on the left as the value of the 6 on the right? (enter a number)',
      true,
    )
    expect(ratio2Reload?.prompt).toMatch(/how many times as great/i)
    expect(ratio2Reload?.expected).toBe('10')
    expect([ratio2Reload!.title, ...ratio2Reload!.lines, ratio2Reload!.prompt].join(' ')).not.toMatch(/8,646/)

    const pair1Reload = buildGuidedReconstruction(
      'arith.place.thousands',
      'Compare the digit 7 in 7,412 and in 3,759. How many times as great is the value of the 7 in 7,412 as in 3,759? (enter a number)',
      true,
    )
    expect(pair1Reload?.prompt).toMatch(/how many times as great/i)
    expect(pair1Reload?.expected).toBe('100')
    expect([pair1Reload!.title, ...pair1Reload!.lines, pair1Reload!.prompt].join(' ')).not.toMatch(/7,412|3,759/)

    // Ordinary single-place control remains intact; non-single-digit stems return null.
    const singleCtrl = buildGuidedReconstruction('arith.place.thousands', 'In the number 6,519, what is the value of the digit 5?', false)
    expect(singleCtrl?.prompt).toMatch(/hundreds/i)
    expect(singleCtrl?.expected).toBe('5')
    expect(buildGuidedReconstruction('arith.place.millions', 'In the number 5,412,389, what number is shown in the thousands period (the middle group between the commas)? (enter a number)', false)).toBeNull()
    expect(buildGuidedReconstruction('arith.place.tens', 'Which number has 5 tens and 8 ones?', false)).toBeNull()
  })

  it('rejects unrelated leading digits in live KP 2 tenfold and ratio guided rebuilds with zero server submits', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const tenPrompts = [
      'In 6,824, what is the value of a digit 4 that is 10 times as great as the 4 shown here? (enter a number)',
      'In 8,569, what is the value of a digit 9 that is 10 times as great as the 9 shown here? (enter a number)',
      'In 2,569, what is the value of a digit 9 that is 10 times as great as the 9 shown here? (enter a number)',
      'In 4,137, what is the value of a digit 7 that is 10 times as great as the 7 shown here? (enter a number)',
    ]
    let idx = 0
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'arith.place.thousands',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.place.thousands',
      kps: [
        { ordinal: 1, label: 'Compare digits using the 10-times place-value rule', worked_example: 'Each place left is 10 times as great.', subgoals: ['Count how many places left the digit moves.'] },
      ],
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async () => {
      const nextQ = tenPrompts[Math.min(idx, tenPrompts.length - 1)]
      idx += 1
      return {
        concept_id: 'arith.place.thousands',
        questions: [{ question: nextQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: false,
      feedback: '',
      explanation: 'Shifting 9 one place left gives 90.',
      expected_answer: '90',
      diagnosis: 'Find the value of the 9 first, then multiply by 10.',
      practice_focus: 'place_thousands_ten_times',
      xp: 0,
    })

    const live = render(<LearnStepper conceptId="arith.place.thousands" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))
    for (let i = 0; i < 3; i += 1) {
      const inputs = await screen.findAllByLabelText('Your answer')
      fireEvent.change(inputs[inputs.length - 1], { target: { value: '100' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(i + 1))
    }
    const recon = await screen.findByTestId('guided-reconstruction')
    expect(recon).toHaveTextContent(/10 times the value of the 9 in 2,569/i)
    const submitsBefore = vi.mocked(api.submitStudyAnswer).mock.calls.length

    fireEvent.change(screen.getByLabelText('Guided step'), { target: { value: '2' } })
    fireEvent.click(screen.getByRole('button', { name: 'Try step' }))
    await screen.findByText(/Multiply 9 by 10/i)
    expect(screen.queryByText(/Yes!/i)).toBeNull()

    fireEvent.change(screen.getByLabelText('Guided step'), { target: { value: '90' } })
    fireEvent.click(screen.getByRole('button', { name: 'Try step' }))
    await screen.findByText(/Yes! Shifting 9 one place left/i)
    expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(submitsBefore)
    live.unmount()

    const ratioCard = render(
      <AdaptiveReteachPanel
        conceptId="arith.place.thousands"
        question="Compare the two 3s in 5,433. How many times as great is the value of the 3 on the left as the value of the 3 on the right? (enter a number)"
        consecutiveMiss={3}
      />,
    )
    fireEvent.change(ratioCard.getByLabelText('Guided step'), { target: { value: '5' } })
    fireEvent.click(ratioCard.getByRole('button', { name: 'Try step' }))
    expect(ratioCard.queryByText(/Yes!/i)).toBeNull()
    fireEvent.change(ratioCard.getByLabelText('Guided step'), { target: { value: '10' } })
    fireEvent.click(ratioCard.getByRole('button', { name: 'Try step' }))
    await ratioCard.findByText(/Yes! Moving 1 place left/i)
    ratioCard.unmount()
  })
})
