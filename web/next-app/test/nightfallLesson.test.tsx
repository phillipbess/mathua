import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import LightArray from '../components/nightfall/LightArray'
import LanternLesson from '../components/LanternLesson'
import LanternCheck from '../app/goals/LanternCheck'
import QuizHost from '../app/goals/QuizHost'
import ReviewHost from '../app/review/ReviewHost'
import {
  startQuizSession,
  startReviewSession,
  submitQuizAnswer,
  submitReport,
} from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
    startQuizSession: vi.fn(),
    submitQuizAnswer: vi.fn(),
    skipQuizQuestion: vi.fn(),
    saveQuizDraft: vi.fn(),
    startReviewSession: vi.fn(),
    submitReviewAnswer: vi.fn(),
    submitReport: vi.fn(),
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

beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
  delete document.documentElement.dataset.nightfallQuiet
})

afterEach(() => {
  vi.restoreAllMocks()
  delete document.documentElement.dataset.nightfallQuiet
})

describe('Nightfall LightArray, Observatory, Replay and Scratch surface', () => {
  it('renders countable blue circles and amber diamonds, starts neutral and highlights via click and keyboard focus without leaking solutions', () => {
    const { container } = render(
      <LightArray rows={6} width={23} showLegend interactive />,
    )

    const svg = screen.getByRole('img', {
      name: '6 rows of 23 lights. Each row has 20 blue circles and 3 amber diamonds.',
    })
    expect(svg.querySelectorAll('circle')).toHaveLength(120)
    expect(svg.querySelectorAll('path')).toHaveLength(18)
    expect(screen.getByText('20 blue circles per row')).toBeInTheDocument()
    expect(screen.getByText('3 amber diamonds per row')).toBeInTheDocument()

    // Untouched wall is neutral and reveals no subtotals or totals.
    const blueBtn = screen.getByRole('button', { name: 'Blue: 6 × 20' })
    const amberBtn = screen.getByRole('button', { name: 'Amber: 6 × 3' })
    const wholeBtn = screen.getByRole('button', { name: 'Whole wall: 6 × 23' })
    expect(blueBtn).toHaveAttribute('aria-pressed', 'false')
    expect(amberBtn).toHaveAttribute('aria-pressed', 'false')
    expect(wholeBtn).toHaveAttribute('aria-pressed', 'false')
    expect(container.textContent).not.toMatch(/120|18|138/)

    // Click selects blue group and dims amber group.
    fireEvent.click(blueBtn)
    expect(blueBtn).toHaveAttribute('aria-pressed', 'true')
    const groupsAfterBlue = svg.querySelectorAll('g')
    expect(groupsAfterBlue[0]).toHaveAttribute('opacity', '1')
    expect(groupsAfterBlue[2]).toHaveAttribute('opacity', '0.28')
    expect(screen.getByText(/Highlighted: 6 rows of 20 blue circles \(6 × 20\)/)).toBeInTheDocument()

    // Keyboard focus selects amber group and dims blue groups with the same feedback.
    fireEvent.focus(amberBtn)
    expect(amberBtn).toHaveAttribute('aria-pressed', 'true')
    const groupsAfterAmber = svg.querySelectorAll('g')
    expect(groupsAfterAmber[0]).toHaveAttribute('opacity', '0.28')
    expect(groupsAfterAmber[2]).toHaveAttribute('opacity', '1')
    expect(screen.getByText(/Highlighted: 6 rows of 3 amber diamonds \(6 × 3\)/)).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/120|18|138/)
  })

  it('replaces QuizHost routine clue color-only dots with LightArray circles and diamonds', async () => {
    vi.mocked(startQuizSession).mockResolvedValueOnce({
      session_id: 'q-clue-1',
      concept_id: 'arith.mult.double',
      concept_name: 'Multiplication',
      question: '25 × 6',
      grading_type: 'numeric',
      done: false,
      grade4: true,
      work_id: 'w-clue-1',
      closed_book: true,
      questions_total: 1,
    })
    vi.mocked(submitQuizAnswer).mockResolvedValueOnce({
      done: false,
      practice: { rows: 6, columns: 25, draft: '', model: false },
    })

    const { container } = render(<QuizHost />)
    fireEvent.click(screen.getByRole('button', { name: /start quiz/i }))
    fireEvent.click(await screen.findByRole('button', { name: /show a clue/i }))

    const wall = await screen.findByRole('img', {
      name: '6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds.',
    })
    expect(wall.querySelectorAll('circle')).toHaveLength(120)
    expect(wall.querySelectorAll('path')).toHaveLength(30)
    expect(screen.getByText('20 blue circles per row')).toBeInTheDocument()
    expect(screen.getByText('5 amber diamonds per row')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Blue: 6 × 20' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Amber: 6 × 5' })).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/150/)
  })

  it('returns from Replay example to the exact same draft, unsolved question and grading status', () => {
    render(
      <LanternLesson
        initial={{
          step: 'amber',
          wall23_done: true,
          assisted: true,
          draft: '2',
        }}
      />,
    )

    const input = screen.getByRole('textbox', { name: 'Amber lights' })
    expect(input).toHaveValue('2')
    fireEvent.change(input, { target: { value: '24' } })
    expect(input).toHaveValue('24')

    // Replay hides scratch during worked example frames and keeps original buttons.
    fireEvent.click(screen.getByRole('button', { name: 'Replay example' }))
    expect(screen.getByRole('heading', { name: 'Light the path' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Scratch work/ })).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Split each row' }))
    fireEvent.click(screen.getByRole('button', { name: 'Light the last 3 columns' }))
    fireEvent.click(screen.getByRole('button', { name: 'Add the groups' }))
    fireEvent.click(screen.getByRole('button', { name: 'Try a new wall' }))

    expect(screen.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Amber lights' })).toHaveValue('24')
    expect(screen.getByRole('button', { name: /Scratch work/ })).toBeInTheDocument()
  })

  it('separates a smaller worked example from the learner’s turn only in unscored practice', () => {
    const example = {
      title: '3 × 12',
      split: '12 = 10 + 2',
      tens: '3 × 10 = 30',
      ones: '3 × 2 = 6',
      total: '30 + 6 = 36',
    }
    const item = {
      prompt: '3 × 24 = ?',
      item_id: 'fresh',
      work_id: 'fresh-work',
      position: 1,
      total: 1,
      example,
      guidance: 'Now try 3 × 24. Multiply 20 and 4 by 3, then add your two answers.',
    }
    const show = (phase: 'question' | 'practice') => render(
      <LanternCheck
        sessionId="lesson"
        conceptId="arith.mult.double"
        initial={{ ...item, phase }}
        onReopen={async () => {}}
      />,
    )
    const independent = show('question')
    expect(screen.queryByText(example.total)).toBeNull()
    expect(screen.queryByText(item.guidance)).toBeNull()
    independent.unmount()

    const supported = show('practice')
    const model = screen.getByRole('group', { name: 'Smaller example' })
    for (const line of Object.values(example)) expect(model).toHaveTextContent(line)
    expect(model).not.toHaveTextContent('24')
    expect(screen.getByText(item.guidance)).toBeInTheDocument()
    expect(supported.container).not.toHaveTextContent('72')
    expect(screen.getByRole('textbox', { name: 'Answer' })).toHaveValue('')
  })

  it('uses compact Observatory ridge while working and lights the full path on real completions without awarding credit', () => {
    const active = render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)
    expect(active.container.querySelector('[data-observatory="ridge"]')).toBeInTheDocument()
    expect(active.container.querySelector('[data-observatory="landscape"]')).toBeNull()
    expect(screen.getByRole('button', { name: /Scratch work/ })).toBeInTheDocument()
    active.unmount()

    const doneLesson = render(<LanternLesson initial={{ step: 'done' }} />)
    expect(doneLesson.container.querySelector('[data-observatory="landscape"]')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Scratch work/ })).toBeNull()
    expect(doneLesson.container.textContent).toContain('(unscored)')
    doneLesson.unmount()

    const doneCheck = render(
      <LanternCheck
        sessionId="s-done"
        conceptId="arith.mult.double"
        initial={{ phase: 'complete', position: 3, total: 3, guidance: 'All set.' }}
        onReopen={async () => {}}
      />,
    )
    expect(doneCheck.container.querySelector('[data-observatory="landscape"]')).toBeInTheDocument()
  })

  it('mounts Scratch once on active family ReviewHost checks and hides it when held or unflagged', async () => {
    vi.mocked(startReviewSession)
      .mockResolvedValueOnce({
        student_id: 's-fam',
        session_id: 'rev-1',
        question: {
          concept_id: 'arith.mult.double',
          concept_name: 'Multiply two-digit numbers',
          question: '85 × 2 = ?',
          is_review: true,
          attempt_id: 'att-rev-1',
          family_check: true,
        },
      })
      .mockResolvedValueOnce({
        student_id: 's-std',
        session_id: 'rev-2',
        question: {
          concept_id: 'arith.add.single',
          concept_name: 'Single-digit addition',
          question: '3 + 4 = ?',
          is_review: true,
          attempt_id: 'att-rev-2',
        },
      })
    vi.mocked(submitReport).mockResolvedValueOnce({ id: 50, status: 'open', held: true })

    const fam = render(<ReviewHost />)
    fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
    expect(await screen.findByText('85 × 2 = ?')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: /Scratch work/ })).toHaveLength(1)

    // Holding the item hides Scratch.
    fireEvent.click(screen.getByRole('button', { name: /report a problem/i }))
    fireEvent.click(screen.getByRole('button', { name: /send report/i }))
    expect(await screen.findByText('Question reported. This question was not scored.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Scratch work/ })).toBeNull()
    fam.unmount()

    // Unflagged generic review stays untouched (no Scratch or Read aloud when MATHUA_GRADE4=0).
    const prevFlag = process.env.MATHUA_GRADE4
    try {
      process.env.MATHUA_GRADE4 = '0'
      render(<ReviewHost />)
      fireEvent.click(screen.getByRole('button', { name: /Start review/ }))
      expect(await screen.findByText('3 + 4 = ?')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: /Scratch work/ })).toBeNull()
      expect(screen.queryByRole('button', { name: 'Read aloud' })).toBeNull()
    } finally {
      if (prevFlag === undefined) delete process.env.MATHUA_GRADE4
      else process.env.MATHUA_GRADE4 = prevFlag
    }
  })
})
