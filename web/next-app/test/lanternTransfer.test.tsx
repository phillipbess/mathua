import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import LanternLesson from '../components/LanternLesson'
import { checkLantern, type LanternPage } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    checkLantern: vi.fn(),
  }
})

beforeEach(() => {
  vi.mocked(checkLantern).mockReset()
})

describe('LanternLesson transfer, context and validation UX', () => {
  it('shows shape and color wall legend on guided 6 x 24 and after Split each row on demo', () => {
    const { unmount } = render(<LanternLesson initial={{ step: 'amber', example_shown: true }} />)

    expect(screen.getByRole('heading', { name: 'Light the path' })).toBeInTheDocument()
    expect(screen.queryByText('20 blue circles per row')).toBeNull()
    expect(screen.queryByText(/amber diamonds per row/)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Split each row' }))
    expect(screen.getByText('20 blue circles per row')).toBeInTheDocument()
    expect(screen.getByText('3 amber diamonds per row')).toBeInTheDocument()
    unmount()

    render(<LanternLesson initial={{ step: 'amber', wall23_done: true }} />)
    expect(screen.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeInTheDocument()
    expect(screen.getByText('20 blue circles per row')).toBeInTheDocument()
    expect(screen.getByText('4 amber diamonds per row')).toBeInTheDocument()
  })

  it('renders independent, transfer and context with no wall SVG, no equation scaffold and optional method field first', () => {
    const cases: Array<{
      step: 'independent' | 'transfer' | 'context'
      prompt: string
      label: string
      forbidden: RegExp[]
    }> = [
      {
        step: 'independent',
        prompt: '6 rows of 26 lights. How many lights altogether?',
        label: 'Total lights',
        forbidden: [/120 blue/, /20 and 6/, /156/],
      },
      {
        step: 'transfer',
        prompt: '7 rows of 24 lights. How many lights altogether?',
        label: 'Total lights',
        forbidden: [/140/, /20 and 4/, /168/],
      },
      {
        step: 'context',
        prompt: 'Each of 6 boxes holds 22 lamps. How many lamps are there altogether?',
        label: 'Total lamps',
        forbidden: [/×/, /\*/, /multiply/i, /multiplication/i, /120/, /132/, /groups of 20/],
      },
    ]

    for (const item of cases) {
      const { container, unmount } = render(<LanternLesson initial={{ step: item.step }} />)

      expect(screen.getByRole('heading', { name: 'Your turn' })).toBeInTheDocument()
      expect(screen.getByText(item.prompt)).toBeInTheDocument()
      expect(screen.queryByRole('img')).toBeNull()
      expect(screen.queryByText(/blue circles per row/)).toBeNull()
      expect(screen.queryByRole('button', { name: 'Replay example' })).toBeNull()

      const answerInput = screen.getByRole('textbox', { name: item.label })
      const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
      expect(answerInput).toHaveValue('')
      expect(methodInput).toHaveValue('')
      expect(methodInput).toHaveAttribute('placeholder', 'Share your method')
      expect(screen.getByRole('button', { name: 'Need a hint?' })).toBeInTheDocument()

      const text = container.textContent ?? ''
      for (const pattern of item.forbidden) {
        expect(text).not.toMatch(pattern)
      }
      unmount()
    }
  })

  for (const malformed of ['6×23', '120+18', '1,38']) {
    it(`preserves draft and reveals no clue on invalid_count input "${malformed}"`, async () => {
      const mockCheck = vi.mocked(checkLantern)
      mockCheck.mockResolvedValueOnce({
        invalid_count: true,
        error: 'Enter one whole number.',
        lantern: { step: 'transfer', rows: 7, width: 24, draft: malformed },
      })

      render(<LanternLesson initial={{ step: 'transfer', rows: 7, width: 24 }} />)

      const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
      fireEvent.change(answerInput, { target: { value: malformed } })
      fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

      expect(await screen.findByText('Enter one whole number.')).toBeInTheDocument()
      expect(answerInput).toHaveValue(malformed)
      expect(screen.queryByText(/break 24 into 20 and 4/i)).toBeNull()
      expect(screen.queryByText(/140/)).toBeNull()
    })
  }

  it('sends action hint with current draft and method, preserves draft and reveals hint only after click', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValueOnce({
      lantern: {
        step: 'transfer',
        rows: 7,
        width: 24,
        draft: '140',
        method: '7 twenties first',
        hint_shown: true,
        assisted: true,
      },
    })

    render(<LanternLesson initial={{ step: 'transfer', rows: 7, width: 24 }} />)

    expect(screen.queryByText(/break 24 into 20 and 4/i)).toBeNull()

    const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(answerInput, { target: { value: '140' } })
    fireEvent.change(methodInput, { target: { value: '7 twenties first' } })

    fireEvent.click(screen.getByRole('button', { name: 'Need a hint?' }))

    expect(await screen.findByText('You can break 24 into 20 and 4, count each part for all 7 rows and add the two parts.')).toBeInTheDocument()
    expect(mockCheck).toHaveBeenCalledWith('transfer', '', {
      action: 'hint',
      draft: '140',
      method: '7 twenties first',
    })
    expect(answerInput).toHaveValue('140')
    expect(methodInput).toHaveValue('7 twenties first')
    expect(screen.queryByRole('button', { name: 'Need a hint?' })).toBeNull()
  })

  it('persists changed draft and method on blur without blocking submission', () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValueOnce({
      lantern: { step: 'independent', draft: '120', method: '6 times 20' },
    })

    render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)

    const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(answerInput, { target: { value: '120' } })
    fireEvent.change(methodInput, { target: { value: '6 times 20' } })
    fireEvent.blur(methodInput)

    expect(mockCheck).toHaveBeenCalledWith('independent', '', {
      action: 'draft',
      draft: '120',
      method: '6 times 20',
    })
  })

  it('restores saved draft, method and hint_shown on reopen', () => {
    const reopened: LanternPage = {
      step: 'transfer',
      rows: 7,
      width: 24,
      draft: '160',
      method: 'counted 7 groups of 20 then 4s',
      hint_shown: true,
      assisted: true,
    }
    render(<LanternLesson initial={reopened} />)

    expect(screen.getByRole('textbox', { name: 'Total lights' })).toHaveValue('160')
    expect(screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })).toHaveValue('counted 7 groups of 20 then 4s')
    expect(screen.getByText('You can break 24 into 20 and 4, count each part for all 7 rows and add the two parts.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Need a hint?' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Check answer' })).toBeEnabled()
  })

  it('keeps wrong context answer neutral and welcomes saved method without ranking or operation label', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck
      .mockResolvedValueOnce({
        correct: false,
        lantern: { step: 'context', rows: 6, width: 22, assisted: true },
      })
      .mockResolvedValueOnce({
        correct: true,
        lantern: { step: 'context-done', rows: 6, width: 22, method: '6 twenties plus 6 twos', assisted: true },
      })

    const { container } = render(<LanternLesson initial={{ step: 'context', rows: 6, width: 22 }} />)

    const answerInput = screen.getByRole('textbox', { name: 'Total lamps' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })

    // A miss outside the single-group cue. The 122 case is covered in lanternDraftEdges.
    fireEvent.change(answerInput, { target: { value: '119' } })
    fireEvent.keyDown(answerInput, { key: 'Enter' })

    expect(await screen.findByText('Not quite. Check your count or ask for a hint if you would like one.')).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/×|multiply|multiplication|groups of 20/i)

    fireEvent.change(answerInput, { target: { value: '132' } })
    fireEvent.change(methodInput, { target: { value: '6 twenties plus 6 twos' } })
    fireEvent.keyDown(answerInput, { key: 'Enter' })

    expect(await screen.findByRole('heading', { name: 'All lamps counted' })).toBeInTheDocument()
    expect(screen.getByText('132 lamps. You solved this practice problem (unscored).')).toBeInTheDocument()
    expect(screen.getByText('Your method was saved.')).toBeInTheDocument()
    expect(container.textContent).not.toMatch(/×|multiply|multiplication|best method|ranked|score:/i)
    expect(screen.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn')
    expect(mockCheck).toHaveBeenLastCalledWith('context', '132', { method: '6 twenties plus 6 twos' })
  })

  it('supports keyboard Enter submission and accessible labels on transfer and targeted checks', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValueOnce({
      correct: true,
      lantern: { step: 'transfer-done', rows: 7, width: 24, method: '140 + 28' },
    })

    const { unmount } = render(<LanternLesson initial={{ step: 'transfer', rows: 7, width: 24 }} />)
    const transferInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(transferInput, { target: { value: '168' } })
    fireEvent.change(methodInput, { target: { value: '140 + 28' } })
    fireEvent.keyDown(transferInput, { key: 'Enter' })

    expect(await screen.findByRole('heading', { name: 'The path is lit' })).toBeInTheDocument()
    expect(screen.getByText('7 × 24 = 168 lights. You finished this practice wall (unscored).')).toBeInTheDocument()
    expect(screen.getByText('Your method was saved.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn')
    unmount()

    const checks: Array<{ step: 'check-7x4' | 'check-7x20' | 'check-combine7', prompt: string, label: string, answer: string }> = [
      { step: 'check-7x4', prompt: '7 rows each have 4 lights. How many lights altogether?', label: 'Lights', answer: '28' },
      { step: 'check-7x20', prompt: '7 rows each have 20 lights. How many lights altogether?', label: 'Lights', answer: '140' },
      { step: 'check-combine7', prompt: 'You have 140 lights and 28 lights. How many lights altogether?', label: 'Total lights', answer: '168' },
    ]

    for (const check of checks) {
      mockCheck.mockResolvedValueOnce({
        correct: true,
        lantern: { step: 'return', reason: 'Ready to return to the wall.' },
      })
      const rendered = render(<LanternLesson initial={{ step: check.step }} />)
      expect(screen.getByRole('heading', { name: 'Your turn' })).toBeInTheDocument()
      expect(screen.getByText(check.prompt)).toBeInTheDocument()
      const input = screen.getByRole('textbox', { name: check.label })
      fireEvent.change(input, { target: { value: check.answer } })
      fireEvent.keyDown(input, { key: 'Enter' })

      expect(await screen.findByRole('heading', { name: 'Ready for your next task' })).toBeInTheDocument()
      expect(screen.getByText('Ready to return to the wall.')).toBeInTheDocument()
      fireEvent.click(screen.getByText('Look back at the split wall'))
      expect(screen.getByText('6 × 23 = 120 + 18 = 138')).toBeInTheDocument()
      expect(mockCheck).toHaveBeenLastCalledWith(check.step, check.answer)
      rendered.unmount()
    }
  })

  it('returns structured invalid_count response from checkLantern on HTTP 400 without throwing', async () => {
    const actual = await vi.importActual<typeof import('../lib/api')>('../lib/api')
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          invalid_count: true,
          error: 'Enter one whole number.',
          lantern: { step: 'transfer', draft: '6×23' },
        }),
        { status: 400, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    try {
      const res = await actual.checkLantern('transfer', '6×23', { method: 'my way' })
      expect(res).toEqual({
        invalid_count: true,
        error: 'Enter one whole number.',
        lantern: { step: 'transfer', draft: '6×23' },
      })
      const [, init] = fetchSpy.mock.calls[0]
      expect(JSON.parse(String(init?.body))).toEqual({
        step: 'transfer',
        answer: '6×23',
        method: 'my way',
      })
    } finally {
      fetchSpy.mockRestore()
    }
  })

  it('reopens amber directly on guided 6 x 24 when assisted or draft is present and saves draft on blur', () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck.mockResolvedValue({ lantern: { step: 'amber', draft: '20' } })

    const first = render(<LanternLesson initial={{ step: 'amber', assisted: true }} />)
    expect(screen.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Split each row' })).toBeNull()
    expect(screen.queryByRole('heading', { name: 'Light the path' })).toBeNull()
    first.unmount()

    render(<LanternLesson initial={{ step: 'amber', draft: '18' }} />)
    expect(screen.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Split each row' })).toBeNull()
    const input = screen.getByRole('textbox', { name: 'Amber lights' })
    const submitBtn = screen.getByRole('button', { name: 'Check answer' })
    expect(input).toHaveValue('18')

    fireEvent.change(input, { target: { value: '20' } })
    fireEvent.blur(input, { relatedTarget: submitBtn })
    expect(mockCheck).not.toHaveBeenCalled()

    fireEvent.blur(input)
    expect(mockCheck).toHaveBeenCalledWith('amber', '', {
      action: 'draft',
      draft: '20',
    })
  })

  it('still sends action draft on blur after an invalid_count submission', async () => {
    const mockCheck = vi.mocked(checkLantern)
    mockCheck
      .mockResolvedValueOnce({
        invalid_count: true,
        error: 'Enter one whole number.',
        lantern: { step: 'independent', rows: 6, width: 26 },
      })
      .mockResolvedValueOnce({
        lantern: { step: 'independent', rows: 6, width: 26, draft: '6×26', method: '6 twenties plus 6 sixes' },
      })

    render(<LanternLesson initial={{ step: 'independent', rows: 6, width: 26 }} />)

    const answerInput = screen.getByRole('textbox', { name: 'Total lights' })
    const methodInput = screen.getByRole('textbox', { name: 'How did you work it out? (optional)' })
    fireEvent.change(answerInput, { target: { value: '6×26' } })
    fireEvent.change(methodInput, { target: { value: '6 twenties plus 6 sixes' } })
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    expect(await screen.findByText('Enter one whole number.')).toBeInTheDocument()
    expect(answerInput).toHaveValue('6×26')
    expect(methodInput).toHaveValue('6 twenties plus 6 sixes')

    fireEvent.blur(methodInput)
    expect(mockCheck).toHaveBeenLastCalledWith('independent', '', {
      action: 'draft',
      draft: '6×26',
      method: '6 twenties plus 6 sixes',
    })
  })

  it('renders tailored pause reason and next_href without equal groups fallback', () => {
    const first = render(
      <LanternLesson
        initial={{
          step: 'pause',
          reason: 'Let’s practice adding 140 + 28 before trying this wall again.',
          next_href: '/learn?concept=arith.add.triple',
        }}
      />,
    )

    expect(screen.getByRole('heading', { name: 'Let’s take a break' })).toBeInTheDocument()
    expect(screen.getByText('Let’s practice adding 140 + 28 before trying this wall again.')).toBeInTheDocument()
    expect(screen.queryByText(/equal groups/i)).toBeNull()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn?concept=arith.add.triple')
    first.unmount()

    render(<LanternLesson initial={{ step: 'pause' }} />)
    expect(screen.getByText(/equal groups/i)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Back to Learn' })).toHaveAttribute('href', '/learn')
  })

  it('renders server next_href and next_label on done with unscored wording', () => {
    render(
      <LanternLesson
        initial={{
          step: 'done',
          next_href: '/domains',
          next_label: 'Choose another topic',
        }}
      />,
    )

    expect(screen.getByRole('heading', { name: 'The path is lit' })).toBeInTheDocument()
    expect(screen.getByText('6 × 26 = 156 lights. You finished this practice wall (unscored).')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Choose another topic' })).toHaveAttribute('href', '/domains')
  })
})
