import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LearnStepper from '../components/LearnStepper'
import AdaptiveReteachPanel from '../components/grade4/AdaptiveReteachPanel'
import { buildGuidedReconstruction, extractPlaceTarget, stepByStepSubgoal } from '../lib/grade4AdaptiveReteach'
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
    expect(dec).not.toBeNull()
    expect(dec!.title).toMatch(/1\.4/)
    expect(dec!.expected).toBe('4')

    const frac = buildGuidedReconstruction('frac.add.same', 'Add 3/8 + 2/8')
    expect(frac).toBeNull()

    const ord = buildGuidedReconstruction('arith.order_ops.basic', 'Compute 3 + 4 × 2')
    expect(ord).toBeNull()

    const sym = buildGuidedReconstruction('geo.transform.symmetry', 'How many lines of symmetry does a rectangle have?')
    expect(sym).toBeNull()

    const activeHundreds = buildGuidedReconstruction('arith.place.hundreds', 'What is the value of the 5 in 582?', true)
    expect(activeHundreds).not.toBeNull()
    expect(activeHundreds!.lines.join(' ')).not.toMatch(/\b500\b|\b582\b/)

    const activeTens = buildGuidedReconstruction('arith.place.tens', 'What is the value of the 5 in 58?', true)
    expect(activeTens).not.toBeNull()
    expect(activeTens!.prompt).toMatch(/tens/i)
    expect(activeTens!.lines.join(' ')).not.toMatch(/hundreds|\b50\b|\b58\b/i)

    const multTwo = buildGuidedReconstruction('arith.mult.two_by_two', 'Multiply 45 × 41')
    expect(multTwo).not.toBeNull()
    expect(multTwo!.title).toMatch(/45/)
    expect(multTwo!.expected).toBe('40')
    expect([multTwo!.title, ...multTwo!.lines, multTwo!.prompt].join(' ')).not.toMatch(/9\s*×\s*10|2 packs of 4/i)

    const multRoundMix = buildGuidedReconstruction('arith.mult.two_by_two', 'Multiply 70 × 48')
    expect(multRoundMix).not.toBeNull()
    expect(multRoundMix!.prompt).toMatch(/tens part of 48/i)
    expect(multRoundMix!.expected).toBe('40')

    const multFourDigit = buildGuidedReconstruction('arith.mult.triple', 'What is 2,345 × 4? (enter a number)')
    expect(multFourDigit).not.toBeNull()
    expect(multFourDigit!.prompt).toMatch(/thousands part of 2,345/i)
    expect(multFourDigit!.expected).toBe('2000')
    expect(multFourDigit!.prompt).not.toMatch(/hundreds/i)

    const multInteriorZero = buildGuidedReconstruction('arith.mult.triple', 'What is 3,048 × 6? (enter a number)')
    expect(multInteriorZero).not.toBeNull()
    expect(multInteriorZero!.prompt).toMatch(/thousands part of 3,048/i)
    expect(multInteriorZero!.expected).toBe('3000')
    expect(multInteriorZero!.prompt).not.toMatch(/hundreds/i)

    const scaleDownDisjoint = buildGuidedReconstruction(
      'frac.basics.equivalent',
      'A strip has \\(\\frac{5}{15}\\) shaded. Write an equivalent fraction with smaller denominator 3.',
      true,
    )
    expect(scaleDownDisjoint).not.toBeNull()
    expect([scaleDownDisjoint!.title, ...scaleDownDisjoint!.lines, scaleDownDisjoint!.prompt].join(' ')).not.toMatch(/\b(5|15|3)\b/)

    // When buildGuidedReconstruction returns null, AdaptiveReteachPanel renders an on-topic Guided strategy check.
    const strat = render(
      <AdaptiveReteachPanel
        conceptId="geo.transform.symmetry"
        question="How many lines of symmetry does a rectangle have?"
        consecutiveMiss={3}
        subgoal="Fold the shape in half so both sides match."
      />,
    )
    const card = strat.getByTestId('guided-reconstruction')
    expect(card).toHaveTextContent(/Guided strategy check \(practice only, not scored\)/i)
    expect(card).toHaveTextContent(/Focus step: Fold the shape in half so both sides match\./i)
    expect(strat.queryByLabelText('Guided step')).toBeNull()
    strat.unmount()
  })

  it('eliminates unrelated packs fallback on three-miss word subtraction and reload', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const subPrompts = [
      'Subtract: 2,000 minus 1,775',
      'Subtract: 400 minus 35',
      'Subtract: 300 minus 91',
      'Subtract: 500 minus 142',
    ]
    const answered = new Set<string>()
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'arith.sub.zeros',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.sub.zeros',
      kps: [
        {
          ordinal: 1,
          label: 'Subtracting across zeros',
          worked_example: 'Trade across zeros one place at a time.',
          subgoals: ['Trade 1 hundred into 10 tens, then trade 1 ten into 10 ones.'],
        },
      ],
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async () => {
      const nextQ = subPrompts.find(q => !answered.has(q)) ?? subPrompts[subPrompts.length - 1]
      return {
        concept_id: 'arith.sub.zeros',
        questions: [{ question: nextQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockImplementation(async (_cid, _ans, _elapsed, question) => {
      if (question) answered.add(question)
      return {
        correct: false,
        feedback: '',
        explanation: 'Trade across the zero before subtracting ones.',
        expected_answer: '209',
        diagnosis: 'Check the ones column trade before subtracting.',
        practice_focus: 'sub_across_zeros',
        xp: 0,
      }
    })

    const first = render(<LearnStepper conceptId="arith.sub.zeros" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))
    for (let i = 0; i < 3; i += 1) {
      const inputs = await screen.findAllByLabelText('Your answer')
      fireEvent.change(inputs[inputs.length - 1], { target: { value: '200' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(i + 1))
    }

    const recon = await screen.findByTestId('guided-reconstruction')
    expect(recon).toHaveTextContent(/300.*91|trade 1 ten/i)
    expect(recon).not.toHaveTextContent(/2 packs of 4|packs of 4/i)
    const submitsBefore = vi.mocked(api.submitStudyAnswer).mock.calls.length
    fireEvent.change(screen.getByLabelText('Guided step'), { target: { value: '10' } })
    fireEvent.click(screen.getByRole('button', { name: 'Try step' }))
    await screen.findByText(/10 \+ 0 = 10 ones/i)
    expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(submitsBefore)

    // Reload preserves on-topic subtraction trade companion and never shows packs of 4.
    first.unmount()
    localStorage.clear()
    localStorage.setItem('mathua_guest_id', 'guest_leo')
    const second = render(<LearnStepper conceptId="arith.sub.zeros" />)
    const reloaded = await screen.findByTestId('guided-reconstruction')
    expect(reloaded).toHaveTextContent(/subtraction trade/i)
    expect(reloaded).not.toHaveTextContent(/2 packs of 4|packs of 4|500|142/i)
    second.unmount()
  })

  it('matches exact missed place digits and blocks frac.basics.parts completion on the wrong part role', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    expect(extractPlaceTarget('In the number 472, what is the value of the digit 7?')).toEqual({
      rawNum: '472',
      targetPlace: 'tens',
    })
    expect(extractPlaceTarget('What is the value of the 8 in 582?')).toEqual({
      rawNum: '582',
      targetPlace: 'tens',
    })
    const tensFresh = buildGuidedReconstruction('arith.place.hundreds', 'In the number 472, what is the value of the digit 7?', false)
    expect(tensFresh).not.toBeNull()
    expect(tensFresh!.prompt).toMatch(/how many tens/i)
    expect(tensFresh!.expected).toBe('7')
    const tensReload = buildGuidedReconstruction('arith.place.hundreds', 'In the number 472, what is the value of the digit 7?', true)
    expect(tensReload).not.toBeNull()
    expect(tensReload!.prompt).toMatch(/how many tens/i)
    expect(tensReload!.lines.join(' ')).not.toMatch(/472/)

    // Live frac.basics.parts: miss denominator, then two numerator hits cannot complete the lesson.
    const partPrompts = [
      'In the fraction \\(\\frac{4}{8}\\), what is the denominator?',
      'In the fraction \\(\\frac{7}{3}\\), what is the numerator?',
      'In the fraction \\(\\frac{1}{4}\\), what is the numerator?',
      'In the fraction \\(\\frac{5}{6}\\), what is the denominator?',
    ]
    const answered = new Set<string>()
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'frac.basics.parts',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.basics.parts',
      kps: [
        {
          ordinal: 1,
          label: 'Numerator and denominator',
          worked_example: 'Top is numerator, bottom is denominator.',
          subgoals: ['Read the numerator on top and the denominator on the bottom.'],
        },
      ],
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async () => {
      const nextQ = partPrompts.find(q => !answered.has(q)) ?? partPrompts[partPrompts.length - 1]
      return {
        concept_id: 'frac.basics.parts',
        questions: [{ question: nextQ, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' }],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockImplementation(async (_cid, answer, _elapsed, question) => {
      if (question) answered.add(question)
      if (question?.includes('{4}{8}')) {
        return {
          correct: false,
          feedback: '',
          explanation: 'The denominator is 8.',
          expected_answer: '8',
          diagnosis: '4 is the numerator on top.',
          practice_focus: 'frac_parts_denominator',
          xp: 0,
        }
      }
      if (question?.includes('{7}{3}')) {
        return {
          correct: answer === '7',
          feedback: '',
          explanation: 'The numerator is 7.',
          expected_answer: '7',
          practice_focus: 'frac_parts_numerator',
          xp: 10,
        }
      }
      if (question?.includes('{1}{4}')) {
        return {
          correct: answer === '1',
          feedback: '',
          explanation: 'The numerator is 1.',
          expected_answer: '1',
          practice_focus: 'frac_parts_numerator',
          xp: 10,
        }
      }
      return {
        correct: answer === '6',
        feedback: '',
        explanation: 'The denominator is 6.',
        expected_answer: '6',
        practice_focus: 'frac_parts_denominator',
        xp: 10,
      }
    })

    const view = render(<LearnStepper conceptId="frac.basics.parts" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))

    // Miss 1: denominator on 4/8 -> records frac_parts_denominator.
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '4' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/4 is the numerator on top/i)

    // Numerator hit 1 (7/3 -> 7) and numerator hit 2 (1/4 -> 1) MUST NOT finish the lesson.
    const inputs2 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs2[inputs2.length - 1], { target: { value: '7' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(2))

    const inputs3 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs3[inputs3.length - 1], { target: { value: '1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(3))
    expect(screen.queryByText(/Lesson complete/i)).toBeNull()
    expect(bookmark?.retry_focus).toBe('frac_parts_denominator')

    // Fresh denominator hit (5/6 -> 6) clears retry_focus and finishes the lesson.
    const inputs4 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs4[inputs4.length - 1], { target: { value: '6' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/Lesson complete/i)
    view.unmount()

    // Guided rebuild for denominator asks bottom number on a disjoint fraction without printing the answer.
    const partsRecon = buildGuidedReconstruction('frac.basics.parts', 'In the fraction \\(\\frac{4}{8}\\), what is the denominator?', false)
    expect(partsRecon).not.toBeNull()
    expect(partsRecon!.prompt).toMatch(/denominator/i)
    expect(partsRecon!.title).not.toMatch(/4\/8/)
    expect(partsRecon!.lines.join(' ')).not.toMatch(/\b8\b/)
  })

  it('matches equivalent-fraction conversion direction in step check and Stage 3 across reload', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const scaleDownQ = 'A strip has \\(\\frac{5}{20}\\) shaded. Write an equivalent fraction with smaller denominator 4.'
    const subDown = stepByStepSubgoal('frac.basics.equivalent', scaleDownQ, 'Multiply or divide both numerator and denominator by the same nonzero whole number')
    expect(subDown).toMatch(/divide/i)
    expect(subDown).not.toMatch(/multiply/i)

    const reconDown = buildGuidedReconstruction('frac.basics.equivalent', scaleDownQ, false)
    expect(reconDown).not.toBeNull()
    expect(reconDown!.prompt).toMatch(/divides 20 down to 4/i)
    expect(reconDown!.expected).toBe('5')
    expect([reconDown!.title, ...reconDown!.lines, reconDown!.prompt].join(' ')).not.toMatch(/multiply/i)

    const reconDownReload = buildGuidedReconstruction('frac.basics.equivalent', scaleDownQ, true)
    expect(reconDownReload).not.toBeNull()
    expect(reconDownReload!.prompt).toMatch(/divides \d+ down to \d+/i)
    expect([reconDownReload!.title, ...reconDownReload!.lines, reconDownReload!.prompt].join(' ')).not.toMatch(/\b20\b|multiply/i)

    const scaleUpQ = 'Write a fraction equal to \\(\\frac{2}{3}\\) with denominator 12.'
    expect(stepByStepSubgoal('frac.basics.equivalent', scaleUpQ, '')).toMatch(/multiply/i)
    const reconUp = buildGuidedReconstruction('frac.basics.equivalent', scaleUpQ, false)
    expect(reconUp?.expected).toBe('4')

    const targetNumQ = 'Write a fraction equal to \\(\\frac{2}{5}\\) that has numerator 6.'
    expect(stepByStepSubgoal('frac.basics.equivalent', targetNumQ, '')).toMatch(/numerator/i)
    const reconNum = buildGuidedReconstruction('frac.basics.equivalent', targetNumQ, false)
    expect(reconNum?.expected).toBe('3')

    // Live LearnStepper check on scale-down 5/20 -> ?/4 after 3 misses and reload.
    const eqPrompts = [
      'A strip has \\(\\frac{6}{15}\\) shaded. Write an equivalent fraction with smaller denominator 5.',
      'A strip has \\(\\frac{4}{12}\\) shaded. Write an equivalent fraction with smaller denominator 3.',
      scaleDownQ,
      'A strip has \\(\\frac{6}{18}\\) shaded. Write an equivalent fraction with smaller denominator 3.',
    ]
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'frac.basics.equivalent',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'frac.basics.equivalent',
      kps: [
        {
          ordinal: 1,
          label: 'Equivalent fractions',
          worked_example: 'Multiply or divide top and bottom by the same whole number.',
          subgoals: ['Multiply or divide both numerator and denominator by the same nonzero whole number'],
        },
      ],
    } as never)
    let eqIdx = 0
    vi.mocked(api.getLessonPractice).mockImplementation(async () => {
      const nextQ = eqPrompts[Math.min(eqIdx, eqPrompts.length - 1)]
      eqIdx += 1
      return {
        concept_id: 'frac.basics.equivalent',
        questions: [{ question: nextQ, answer_hint: 'Write a fraction.', answer_input_mode: 'text' }],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockImplementation(async () => {
      return {
        correct: false,
        feedback: '',
        explanation: 'Divide both parts by the same factor.',
        expected_answer: '1/4',
        diagnosis: 'Check what divides 20 down to 4.',
        xp: 0,
      }
    })

    const view = render(<LearnStepper conceptId="frac.basics.equivalent" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))
    for (let i = 0; i < 3; i += 1) {
      const inputs = await screen.findAllByLabelText('Your answer')
      fireEvent.change(inputs[inputs.length - 1], { target: { value: '2/4' } })
      fireEvent.click(screen.getByRole('button', { name: 'Check' }))
      await waitFor(() => expect(vi.mocked(api.submitStudyAnswer)).toHaveBeenCalledTimes(i + 1))
    }
    const stepTexts = await screen.findAllByText(/Divide both numerator and denominator by the same whole number/i)
    expect(stepTexts.length).toBeGreaterThanOrEqual(2)
    for (const el of stepTexts) {
      expect(el.textContent).not.toMatch(/multiply/i)
    }
    const recon = await screen.findByTestId('guided-reconstruction')
    expect(recon).toHaveTextContent(/divides 20 down to 4/i)
    expect(recon).not.toHaveTextContent(/multiply/i)
    view.unmount()

    // Reload after 3rd miss preserves direction-matched Divide check and disjoint scale-down companion (no 20, no Multiply).
    localStorage.clear()
    localStorage.setItem('mathua_guest_id', 'guest_leo')
    const reloaded = render(<LearnStepper conceptId="frac.basics.equivalent" />)
    const reloadStep = await screen.findByText(/Divide both numerator and denominator by the same whole number/i)
    expect(reloadStep.textContent).not.toMatch(/multiply/i)
    const reloadRecon = await screen.findByTestId('guided-reconstruction')
    expect(reloadRecon).toHaveTextContent(/divides \d+ down to \d+/i)
    expect(reloadRecon).not.toHaveTextContent(/\b20\b|multiply/i)
    reloaded.unmount()
  })

  it('delivers upper-tier Grade 4 difficulty on screen for fluent Learn paths and carries difficulty into Section 2', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const requestedDiffs: Array<{ kp?: number; diff?: number }> = []
    vi.mocked(api.getLessonReadiness).mockResolvedValue({
      eligible: true,
      ready: true,
      weak: [],
      missing: [],
      concept_id: 'arith.mult.two_by_two',
      prerequisites: [],
    })
    vi.mocked(api.getLessonKPs).mockResolvedValue({
      concept_id: 'arith.mult.two_by_two',
      kps: [
        { ordinal: 1, label: 'Two-digit area products', worked_example: 'Split both factors.', subgoals: ['Multiply tens and ones.'] },
        { ordinal: 2, label: 'Larger two-digit products', worked_example: 'Track carries.', subgoals: ['Add all four partial products.'] },
      ],
    } as never)
    vi.mocked(api.getLessonPractice).mockImplementation(async (_cid, _count, opts) => {
      const diff = opts?.difficulty ?? 0.4
      const kp = opts?.kp_ordinal ?? 1
      requestedDiffs.push({ kp, diff })
      if (kp === 1 && diff < 0.6) {
        return {
          concept_id: 'arith.mult.two_by_two',
          questions: [
            { question: 'Multiply 23 × 14 (entry-1)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
            { question: 'Multiply 21 × 15 (stale-entry-2)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          ],
        } as never
      }
      if (kp === 1) {
        return {
          concept_id: 'arith.mult.two_by_two',
          questions: [
            { question: 'Multiply 78 × 64 (upper-tier-q2)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          ],
        } as never
      }
      if (kp === 2 && diff < 0.65) {
        return {
          concept_id: 'arith.mult.two_by_two',
          questions: [
            { question: `Multiply 68 × 57 (sec2-diff-${diff.toFixed(2)})`, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
            { question: 'Multiply 64 × 52 (stale-sec2-0.55)', answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
          ],
        } as never
      }
      return {
        concept_id: 'arith.mult.two_by_two',
        questions: [
          { question: `Multiply 89 × 76 (sec2-diff-${diff.toFixed(2)})`, answer_hint: 'Enter one whole number.', answer_input_mode: 'numeric' },
        ],
      } as never
    })
    vi.mocked(api.submitStudyAnswer).mockResolvedValue({
      correct: true,
      feedback: '',
      explanation: 'Correct product.',
      expected_answer: '322',
      xp: 10,
    })

    const view = render(<LearnStepper conceptId="arith.mult.two_by_two" />)
    fireEvent.click(await screen.findByRole('button', { name: /Next/i }))
    await screen.findByText(/entry-1/)

    // Answer Q1 cleanly -> stale 0.40 buffer ("stale-entry-2") MUST be bypassed so Q2 displays upper-tier 0.70!
    fireEvent.change(await screen.findByLabelText('Your answer'), { target: { value: '322' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/upper-tier-q2/)
    expect(screen.queryByText(/stale-entry-2/)).toBeNull()
    expect(requestedDiffs.some(r => r.kp === 1 && (r.diff ?? 0) >= 0.7)).toBe(true)

    // Answer Q2 cleanly -> advances to Section 2 carrying >= 0.55 difficulty instead of resetting to 0.40.
    const inputs2 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs2[inputs2.length - 1], { target: { value: '4992' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/Larger two-digit products/)
    await screen.findByText(/sec2-diff-0\.55/)
    expect(requestedDiffs.some(r => r.kp === 2 && (r.diff ?? 0) >= 0.55)).toBe(true)

    // Answer Section 2 Q1 cleanly -> stale 0.55 buffer evicted and Section 2 Q2 steps straight to 0.70 upper tier!
    const inputs3 = await screen.findAllByLabelText('Your answer')
    fireEvent.change(inputs3[inputs3.length - 1], { target: { value: '3876' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))
    await screen.findByText(/sec2-diff-0\.70/)
    expect(screen.queryByText(/stale-sec2-0\.55/)).toBeNull()
    expect(requestedDiffs.some(r => r.kp === 2 && (r.diff ?? 0) >= 0.7)).toBe(true)
    view.unmount()
  })
})
