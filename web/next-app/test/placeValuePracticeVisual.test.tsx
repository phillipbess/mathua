import { describe, expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import PlaceValuePracticeVisual, {
  parseRoundThousandsPrompt,
  parseSubZerosPrompt,
} from '../components/grade4/PlaceValuePracticeVisual'
import {
  parseComparePrompt,
  parseEquivalentPrompt,
  parseNumberLinePrompt,
} from '../components/grade4/FractionPracticeVisual'

describe('PlaceValuePracticeVisual (Stage 2 Slice 2)', () => {
  it('lets learners unbundle 4-digit numbers across zeros while conserving total value, fades on Q2 and proves columns after Check', () => {
    const question = 'What is 3,000 minus 1,467? (enter a number)'
    const { rerender } = render(
      <PlaceValuePracticeVisual
        conceptId="arith.sub.zeros"
        question={question}
        locked={false}
        fadeReference={false}
      />,
    )
    expect(screen.getByTestId('sub-col-th').textContent).toBe('3')
    expect(screen.getByTestId('sub-col-h').textContent).toBe('0')
    expect(screen.getByTestId('sub-col-t').textContent).toBe('0')
    expect(screen.getByTestId('sub-col-o').textContent).toBe('0')
    expect(screen.getByTestId('sub-zeros-conservation').textContent).toContain('= 3,000')

    // Trade across all three zero columns: 3,000 -> 2 Th, 9 H, 9 T, 10 O.
    fireEvent.click(screen.getByRole('button', { name: 'Trade 1 Th → 10 H' }))
    expect(screen.getByTestId('sub-col-th').textContent).toBe('2')
    expect(screen.getByTestId('sub-col-h').textContent).toBe('10')
    expect(screen.getByTestId('sub-zeros-conservation').textContent).toContain('= 3,000')

    fireEvent.click(screen.getByRole('button', { name: 'Trade 1 H → 10 T' }))
    fireEvent.click(screen.getByRole('button', { name: 'Trade 1 T → 10 O' }))
    expect(screen.getByTestId('sub-col-th').textContent).toBe('2')
    expect(screen.getByTestId('sub-col-h').textContent).toBe('9')
    expect(screen.getByTestId('sub-col-t').textContent).toBe('9')
    expect(screen.getByTestId('sub-col-o').textContent).toBe('10')
    expect(screen.getByTestId('sub-zeros-conservation').textContent).toContain('2,000 + 900 + 90 + 10 = 3,000')

    // Q2 fades the trading bench before Check.
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.sub.zeros"
        question={question}
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.queryByTestId('sub-zeros-workbench')).toBeNull()
    expect(screen.getByTestId('sub-zeros-faded')).toBeTruthy()

    // After Check, exact regrouped column proof and inverse addition check appear.
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.sub.zeros"
        question={question}
        locked={true}
        fadeReference={true}
      />,
    )
    const proof = screen.getByTestId('sub-zeros-proof')
    expect(proof.textContent).toContain('1,533 + 1,467 = 3,000')
  })

  it('keeps missing-subtrahend and word prompts operation-neutral before Check and computes exact column borrows', () => {
    const { rerender } = render(
      <PlaceValuePracticeVisual
        conceptId="arith.sub.zeros"
        question="500 minus a number equals 243. What is the number? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('sub-zeros-workbench')
    expect(wb.textContent).not.toContain('subtract 243')
    expect(wb.textContent).toContain('Use the trading bench to unbundle 500 across zeros')

    // Exact right-to-left borrow propagation when no ones/tens borrow is needed (4,000 - 1,600 = 2,400).
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.sub.zeros"
        question="What is 4,000 minus 1,600? (enter a number)"
        locked={true}
        fadeReference={false}
      />,
    )
    const proof = screen.getByTestId('sub-zeros-proof')
    expect(proof.textContent).toContain('2,400 + 1,600 = 4,000')
    expect(proof.textContent).toContain('10')
    expect(proof.textContent).not.toContain('9− 6')
  })

  it('shows an interactive midpoint number line on Q1 of arith.round.thousands without spoiling the dot, fades on Q2 and proves after Check', () => {
    const question = 'Round 24,680 to the nearest 1,000.'
    const { rerender, container } = render(
      <PlaceValuePracticeVisual
        conceptId="arith.round.thousands"
        question={question}
        locked={false}
        fadeReference={false}
      />,
    )
    expect(screen.getByTestId('round-thousands-workbench')).toBeTruthy()
    // No pre-plotted dot or midpoint label before the learner acts.
    expect(container.querySelectorAll('circle').length).toBe(0)
    expect(container.querySelector('svg')?.textContent).toBe('24,00025,000')

    // Tapping tick 7 places a gold marker at 24,700 without submitting anything.
    fireEvent.click(screen.getByTestId('round-tick-7'))
    expect(container.querySelectorAll('circle').length).toBe(1)
    expect(screen.getByTestId('round-thousands-workbench').textContent).toContain('Placed near 24,700')

    // Q2 fades the number line before Check.
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.round.thousands"
        question={question}
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.queryByTestId('round-thousands-workbench')).toBeNull()
    expect(screen.getByTestId('round-thousands-faded')).toBeTruthy()

    // After Check, exact position 24,680 and midpoint 24,500 appear.
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.round.thousands"
        question={question}
        locked={true}
        fadeReference={true}
      />,
    )
    const proof = screen.getByTestId('round-thousands-proof')
    expect(proof.textContent).toContain('midpoint 24,500')
    expect(container.querySelector('svg')?.textContent).toContain('24,680')
    expect(container.querySelector('svg')?.textContent).toContain('24,500')
  })

  it('pins all five Grade 4 visual parsers directly to live generator prompt contracts', () => {
    expect(parseNumberLinePrompt('A number line from 0 to 1 is split into 8 equal jumps. A point sits 3 jumps to the left of 1. What fraction names this point?')).toEqual({
      den: 8,
      steps: 3,
      dir: 'left',
      targetNum: 5,
    })
    expect(parseNumberLinePrompt('A number line from 0 to 1 is split into 6 equal jumps. A point sits 1 jump to the right of 0. What fraction names this point?')).toEqual({
      den: 6,
      steps: 1,
      dir: 'right',
      targetNum: 1,
    })
    expect(parseEquivalentPrompt('A strip has \\(\\frac{2}{5}\\) shaded. Write the same amount as a fraction with denominator 15.')).toEqual({
      num: 2,
      den: 5,
    })
    expect(parseComparePrompt('Compare: \\(\\frac{3}{8} \\_\\_ \\frac{2}{5}\\) (enter > or <)')).toEqual({
      a: { num: 3, den: 8 },
      b: { num: 2, den: 5 },
    })
    expect(parseSubZerosPrompt('What is 4,005 minus 1,638? (enter a number)')).toEqual({
      a: 4005,
      b: 1638,
      kind: 'direct',
    })
    expect(parseSubZerosPrompt('500 minus a number equals 243. What is the number? (enter a number)')).toEqual({
      a: 500,
      b: 243,
      kind: 'missing',
    })
    expect(parseSubZerosPrompt('A fundraiser has a goal of 3,000 dollars and has raised 1,467 dollars. How many dollars are still needed? (enter a number)')).toEqual({
      a: 3000,
      b: 1467,
      kind: 'word',
    })
    expect(parseRoundThousandsPrompt('Round 24,680 to the nearest 1,000.')).toEqual({
      n: 24680,
      lo: 24000,
      hi: 25000,
      mid: 24500,
    })
    expect(parseRoundThousandsPrompt('Round 4,320 to the nearest 1,000.')).toEqual({
      n: 4320,
      lo: 4000,
      hi: 5000,
      mid: 4500,
    })
  })
})
