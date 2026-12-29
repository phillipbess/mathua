import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import ReviewHost from '../app/review/ReviewHost'
import { startReviewSession, submitReviewAnswer } from '../lib/api'
import { setNightfallReadAloudEnabled } from '../lib/nightfallReadAloud'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, startReviewSession: vi.fn(), submitReviewAnswer: vi.fn() }
})

const Q1 = {
  concept_id: 'arith.add.single',
  concept_name: 'Single-digit addition',
  question: '2 + 3 = ?',
  is_review: true,
  attempt_id: 'a1',
}

const Q2 = {
  concept_id: 'arith.sub.single',
  concept_name: 'Single-digit subtraction',
  question: '8 - 3 = ?',
  is_review: true,
  attempt_id: 'a2',
}

function result(correct: boolean, xp: number) {
  return {
    correct,
    feedback: correct ? 'Correct!' : 'Not quite.',
    new_status: 'PRACTICING',
    // Always present on a graded answer: the server sends the authoritative evidence score
    // and band so no client has to compute its own.
    evidence_score: 0.42,
    evidence_band: 'building',
    explanation: '',
    streak: 1,
    required_streak: 2,
    xp,
    expected_answer: '5',
  }
}

afterEach(() => { vi.unstubAllEnvs() })

beforeEach(() => {
  vi.stubEnv('MATHUA_GRADE4', '0')
  vi.mocked(startReviewSession).mockResolvedValue({ student_id: 's1', session_id: 'r1', question: Q1 })
  vi.mocked(submitReviewAnswer).mockReset()
})

describe('ReviewHost', () => {
  it('starts a review run and shows the first question', async () => {
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    expect(await screen.findByText('2 + 3 = ?')).toBeTruthy()
    expect(screen.getByText('Review question 1')).toBeTruthy()
    const lesson = screen.getByRole('link', { name: /Read the lesson/ })
    expect(lesson.getAttribute('href')).toBe('/learn?concept=arith.add.single')
  })

  it('answers, advances manually, then completes with a score', async () => {
    vi.mocked(submitReviewAnswer)
      .mockResolvedValueOnce({ result: result(true, 5), next_question: Q2, done: false })
      .mockResolvedValueOnce({ result: result(true, 5), next_question: null, done: true })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    await screen.findByText('2 + 3 = ?')

    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('✓ Correct!')).toBeTruthy()

    // Manual advance: staged next question reveals on Next.
    fireEvent.click(screen.getByRole('button', { name: 'Next →' }))
    expect(await screen.findByText('8 - 3 = ?')).toBeTruthy()
    expect(screen.getByText('Review question 2')).toBeTruthy()

    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText('Review complete', {}, { timeout: 3000 })).toBeTruthy()
    expect(screen.getByText('2/2 correct')).toBeTruthy()
    expect(submitReviewAnswer).toHaveBeenCalledTimes(2)
    // attempt_id rides along for grading.
    expect(vi.mocked(submitReviewAnswer).mock.calls[0][3]).toBe('a1')
    expect(vi.mocked(submitReviewAnswer).mock.calls[1][3]).toBe('a2')
  })

  it('shows the caught-up empty state when nothing is due', async () => {
    vi.mocked(startReviewSession).mockResolvedValue({ student_id: 's1', session_id: 'r1', question: null })
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    expect(await screen.findByText('All caught up')).toBeTruthy()
  })

  it('surfaces submit failures with retry', async () => {
    vi.mocked(submitReviewAnswer).mockRejectedValueOnce(Object.assign(new Error('boom'), { status: 503 }))
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    await screen.findByText('2 + 3 = ?')
    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))
    expect(await screen.findByText(/The server is restarting/)).toBeTruthy()
  })

  it('tells the learner to restart when the review session is gone', async () => {
    vi.mocked(submitReviewAnswer).mockRejectedValueOnce(
      Object.assign(new Error('review session is no longer active; restart the review'), { status: 409 }),
    )
    render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    await screen.findByText('2 + 3 = ?')
    typeAnswer(await findAnswerField(), '5')
    fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

    expect(await screen.findByText('This review session is no longer active.')).toBeTruthy()
    expect(screen.getByText(/The server did not record this answer/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Restart review' })).toBeTruthy()
  })

  it('displays and reads aloud non-attributing tenths/hundredths guidance on a missed family review', async () => {
    vi.stubEnv('MATHUA_GRADE4', '1')
    const speak = vi.fn()
    class FakeUtterance {
      text: string
      lang = ''
      rate = 1
      voice: unknown = null
      onend: (() => void) | null = null
      onerror: (() => void) | null = null
      constructor(t: string) { this.text = t }
    }
    vi.stubGlobal('SpeechSynthesisUtterance', FakeUtterance)
    vi.stubGlobal('speechSynthesis', {
      speak, cancel: vi.fn(), getVoices: () => [{ localService: true, lang: 'en-US' }],
    })
    try {
      const qDec = {
        concept_id: 'arith.dec.add',
        concept_name: 'Add tenths and hundredths',
        question: 'Add: 3/10 + 14/100. Write your answer as a fraction.',
        is_review: true,
        attempt_id: 'dec-1',
      }
      vi.mocked(startReviewSession).mockResolvedValueOnce({ student_id: 's1', session_id: 'r-dec', question: qDec })
      vi.mocked(submitReviewAnswer).mockResolvedValueOnce({
        result: {
          ...result(false, 0),
          explanation: 'Rewrite 3/10 as 30/100, then add 30/100 + 14/100 = 44/100.',
          diagnosis: 'Tenths and hundredths are different-sized pieces. How many hundredths equal 3 tenths? Rewrite 3/10 as hundredths before adding, keeping denominator 100.',
          expected_answer: '44/100',
        },
        next_question: null,
        done: true,
        review_note: 'That was a tricky one. Your earlier work is saved.',
      })

      setNightfallReadAloudEnabled(true)
      render(<ReviewHost />)
      fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
      await screen.findByText(/3\/10 \+ 14\/100/)

      typeAnswer(await findAnswerField(), '17/110')
      fireEvent.click(screen.getByRole('button', { name: 'Check Answer' }))

      expect(await screen.findByText('Let’s look at this one')).toBeTruthy()
      expect(screen.queryByText(/✗/)).toBeNull()
      expect(screen.getByText(/Tenths and hundredths are different-sized pieces/)).toBeTruthy()
      expect(screen.queryByText(/You added/i)).toBeNull()

      const readButtons = screen.getAllByRole('button', { name: 'Read aloud' })
      fireEvent.click(readButtons[readButtons.length - 1])
      const spoken = (speak.mock.calls.at(-1)?.[0] as FakeUtterance | undefined)?.text ?? ''
      expect(spoken).toContain('Tenths and hundredths are different-sized pieces')
      expect(spoken).not.toMatch(/You added/i)
    } finally {
      setNightfallReadAloudEnabled(false)
      vi.unstubAllGlobals()
    }
  })
})
