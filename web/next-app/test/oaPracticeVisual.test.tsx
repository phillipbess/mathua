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
    expect(screen.getByTestId('oa-pattern-faded').textContent).toMatch(/ones digit/i)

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
    expect(screen.getByLabelText('Figure 1 has 1 row of 9 tiles')).toHaveStyle({ gridTemplateColumns: 'repeat(9, 6px)' })
  })

  it('keeps fixed stars and repeated panels countable in the three given figures', () => {
    const visual = (question: string) => <OAPracticeVisual conceptId="prealg.func.rule" question={question} locked={false} />
    const { container, rerender } = render(visual(''))
    for (let base = 2; base <= 6; base++) {
      for (let step = 2; step <= 6; step++) {
        rerender(visual(`A lantern banner has ${base} permanent corner stars plus ${step} stars on each panel. Figure 1: ${base + step} stars. Figure 2: ${base + 2 * step} stars. Figure 3: ${base + 3 * step} stars. How many stars are on Figure 5 (5 panels)? (enter a number)`))
        const figures = container.querySelectorAll('[role="img"]')
        expect(figures).toHaveLength(3)
        figures.forEach((figure, index) => {
          const count = index + 1
          expect(figure).toHaveAccessibleName(`Figure ${count} has ${base} corner stars plus ${count} ${count === 1 ? 'panel' : 'panels'} of ${step} stars`)
          expect(figure.querySelectorAll('[data-corner-star]')).toHaveLength(base)
          const panels = figure.querySelectorAll('[data-panel]')
          expect(panels).toHaveLength(count)
          for (const panel of panels) expect(panel.querySelectorAll('polygon')).toHaveLength(step)
          expect(figure.parentElement?.nextElementSibling?.textContent).toBe(String(base + step * count))
        })
        expect(screen.queryByText(String(base + 5 * step))).toBeNull()
      }
    }
  })

  it('separates the original border from each new group of tiles', () => {
    const visual = (question: string) => <OAPracticeVisual conceptId="prealg.func.rule" question={question} locked={false} />
    const { container, rerender } = render(visual(''))
    for (let start = 3; start <= 9; start++) {
      for (let step = 2; step <= 6; step++) {
        rerender(visual(`A tile border starts with ${start} squares in Figure 1 and adds ${step} squares each step. Figure 1: ${start}. Figure 2: ${start + step}. Figure 3: ${start + step * 2}. How many squares are in Figure 7? (enter a number)`))
        const figures = container.querySelectorAll('[role="img"]')
        expect(figures).toHaveLength(3)
        figures.forEach((figure, i) => {
          const rows = Array.from(figure.querySelectorAll('[data-tile-row]'), r => r.childElementCount)
          expect(rows).toEqual([start, ...Array(i).fill(step)])
          expect(figure).toHaveAccessibleName(new RegExp(`Figure ${i + 1} has ${start + step * i} squares`))
        })
      }
    }
  })

  it('keeps a distant ones digit distinct from even and odd after the strip fades', () => {
    const visual = (question: string) => <OAPracticeVisual conceptId="prealg.func.rule" question={question} locked={false} fadeReference />
    const { rerender } = render(visual("A number pattern starts at 28 and follows the rule 'add 6'. Which statement is true about the numbers in this pattern?"))
    const cue = () => screen.getByTestId('oa-pattern-faded')
    expect(cue()).toHaveTextContent(/odd.*even|even.*odd/i)
    expect(cue()).not.toHaveTextContent(/ones digit|every number is even/i)
    expect(cue()).toHaveTextContent(/stay the same or switch/i)
    for (const [start, step, place] of [[42, 5, '25th'], [41, 10, '25th'], [17, 15, '48th'], [28, 20, '32nd']]) {
      rerender(visual(`A number pattern starts at ${start} and follows the rule 'add ${step}'. What is the ones digit of the ${place} number in the pattern? (enter a number)`))
      expect(cue()).toHaveTextContent(/ones digit.*repeat/i)
      expect(cue()).toHaveTextContent(/position/i)
      expect(cue()).not.toHaveTextContent(/odd|even|alternat|always|answer is|digit is/i)
    }
  })

  it('hides the numeric 3-step scratchpad on arith.word.multi_step KP 4 equation multiple-choice prompts', () => {
    const qEq = 'A scout troop starts with 35 badges and gives away 4 packs of 6 badges each. Let n be the number of badges left. Which equation finds n?\n\nA) 35 - 4 x 6 = n\n\nB) 35 + 4 x 6 = n\n\nC) (35 - 4) x 6 = n\n\nD) (35 - 6) x 4 = n'
    const { container } = render(
      <OAPracticeVisual conceptId="arith.word.multi_step" question={qEq} locked={false} fadeReference={false} />
    )
    expect(container.firstChild).toBeNull()
  })
})
