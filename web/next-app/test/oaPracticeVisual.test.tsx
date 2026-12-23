import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import OAPracticeVisual, {
  parsePatternShapePrompt,
  parsePatternNumberPrompt,
} from '@/components/grade4/OAPracticeVisual'

describe('OAPracticeVisual', () => {
  it('starts neutral on arith.word.comparison without cueing multiply or add, lets learner build bars and fades', () => {
    const q = 'Pier A has 7 lanterns. Pier B has 4 times as many lanterns as Pier A. How many lanterns does Pier B have? (enter a number)'
    const { rerender } = render(
      <OAPracticeVisual conceptId="arith.word.comparison" question={q} locked={false} fadeReference={false} />
    )
    expect(screen.getByTestId('oa-comparison-workbench')).toBeInTheDocument()
    expect(screen.queryByTestId('oa-comparison-equal-bars')).toBeNull()
    expect(screen.queryByTestId('oa-comparison-add-bars')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: /Equal bars/i }))
    expect(screen.getByTestId('oa-comparison-equal-bars')).toBeInTheDocument()
    expect(screen.getByTestId('oa-equal-unit-bar').className).toContain('w-8')
    fireEvent.click(screen.getByRole('button', { name: /Remove one equal bar/i }))
    expect(screen.queryByText('1 bars')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: /Add one equal bar/i }))
    fireEvent.click(screen.getByRole('button', { name: /Add one equal bar/i }))
    expect(screen.getByText(/Bars shown: 3/)).toBeInTheDocument()

    // Fades after consecutive correct answers
    rerender(
      <OAPracticeVisual conceptId="arith.word.comparison" question={q} locked={false} fadeReference={true} />
    )
    expect(screen.getByTestId('oa-comparison-faded')).toBeInTheDocument()

    // Shows proof after check
    rerender(
      <OAPracticeVisual conceptId="arith.word.comparison" question={q} locked={true} fadeReference={true} />
    )
    expect(screen.getByTestId('oa-comparison-proof')).toBeInTheDocument()
  })

  it('renders 3-step blank scratchpad for arith.word.multi_step and fades cleanly', () => {
    const q = 'A club budget has \\$250. The club buys 3 helmets at \\$22 each and 4 vests at \\$16 each. How many dollars are left in the budget? (enter a number)'
    const { rerender } = render(
      <OAPracticeVisual conceptId="arith.word.multi_step" question={q} locked={false} fadeReference={false} />
    )
    expect(screen.getByTestId('oa-multistep-workbench')).toBeInTheDocument()
    expect(screen.getByLabelText(/Step 1/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/Step 2/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/Step 3/i)).toBeInTheDocument()

    rerender(
      <OAPracticeVisual conceptId="arith.word.multi_step" question={q} locked={false} fadeReference={true} />
    )
    expect(screen.getByTestId('oa-multistep-faded')).toBeInTheDocument()
  })

  it('renders first three geometric figures for prealg.func.rule KP 2 shapes and scratch strip for KP 1/KP 3', () => {
    const qShape = 'A lantern banner has 3 permanent corner stars plus 4 stars on each panel: Figure 1 (1 panel) has 7 stars, Figure 2 (2 panels) has 11 stars and Figure 3 (3 panels) has 15 stars. How many stars are on Figure 6 (6 panels)? (enter a number)'
    expect(parsePatternShapePrompt(qShape)).toEqual({ kind: 'panels', t1: 7, step: 4, base: 3, targetN: 6 })
    const { rerender } = render(
      <OAPracticeVisual conceptId="prealg.func.rule" question={qShape} locked={false} fadeReference={false} />
    )
    expect(screen.getByTestId('oa-pattern-shapes')).toBeInTheDocument()
    expect(screen.getByText(/find Figure 6/i)).toBeInTheDocument()

    const qFeat = "A number pattern starts at 17 and follows the rule 'add 5'. What is the ones digit of the 28th number in the pattern? (enter a number)"
    expect(parsePatternNumberPrompt(qFeat)).toEqual({ start: 17, given: [17], targetN: 28, isFeature: true })
    rerender(
      <OAPracticeVisual conceptId="prealg.func.rule" question={qFeat} locked={false} fadeReference={false} />
    )
    expect(screen.getByTestId('oa-pattern-workbench')).toBeInTheDocument()
    expect(screen.getByText('17')).toBeInTheDocument()
    expect(screen.getByLabelText('Position 2 scratch')).toBeInTheDocument()

    // Faded pattern strip distinguishes KP 1 mental step cue from KP 3 feature/cycle cue.
    rerender(
      <OAPracticeVisual conceptId="prealg.func.rule" question={qFeat} locked={false} fadeReference={true} />
    )
    expect(screen.getByTestId('oa-pattern-faded')).toBeInTheDocument()
    expect(screen.getByTestId('oa-pattern-faded').textContent).toMatch(/odd\/even|ones-digit/i)

    const qNumKP1 = "A number pattern starts at 5 and follows the rule 'add 3'. The first three numbers are 5, 8, 11. What is the 6th number in the pattern? (enter a number)"
    rerender(
      <OAPracticeVisual conceptId="prealg.func.rule" question={qNumKP1} locked={false} fadeReference={true} />
    )
    expect(screen.getByTestId('oa-pattern-faded').textContent).toMatch(/one step at a time/i)
    expect(screen.getByTestId('oa-pattern-faded').textContent).not.toMatch(/odd\/even|ones-digit/i)

    const qRect = 'Each tile figure has 9 tiles in every row: Figure 1 has 1 row (9 tiles), Figure 2 has 2 rows (18 tiles) and Figure 3 has 3 rows (27 tiles). How many tiles are in Figure 6? (enter a number)'
    expect(parsePatternShapePrompt(qRect)).toEqual({ kind: 'rect', t1: 9, step: 9, base: 0, targetN: 6 })
    rerender(
      <OAPracticeVisual conceptId="prealg.func.rule" question={qRect} locked={false} fadeReference={false} />
    )
    expect(screen.getByLabelText('Figure 1 has 1 rows of 9 tiles')).toHaveStyle({ gridTemplateColumns: 'repeat(9, 6px)' })
  })

  it('hides the numeric 3-step scratchpad on arith.word.multi_step KP 4 equation multiple-choice prompts', () => {
    const qEq = 'A scout troop starts with 35 badges and gives away 4 packs of 6 badges each. Let n be the number of badges left. Which equation finds n?\n\nA) 35 - 4 x 6 = n\n\nB) 35 + 4 x 6 = n\n\nC) (35 - 4) x 6 = n\n\nD) (35 - 6) x 4 = n'
    const { container } = render(
      <OAPracticeVisual conceptId="arith.word.multi_step" question={qEq} locked={false} fadeReference={false} />
    )
    expect(container.firstChild).toBeNull()
  })
})
