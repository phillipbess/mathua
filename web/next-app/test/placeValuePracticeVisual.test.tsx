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

  it('distinguishes a midpoint guess from the scored number and corrects only after Check', () => {
    const props = { conceptId: 'arith.round.thousands', question: 'Round 38,502 to the nearest 1,000.' }
    const { rerender } = render(<PlaceValuePracticeVisual {...props} locked={false} />)
    expect(screen.getByText(/Only the typed number is scored/)).toBeTruthy()
    fireEvent.click(screen.getByTestId('round-region-at'))
    expect(screen.queryByText(/2 above the midpoint/)).toBeNull()
    rerender(<PlaceValuePracticeVisual {...props} locked />)
    expect(screen.getByText(/You picked �at�/)).toBeTruthy()
    expect(screen.getByText(/38,502 is 2 above the midpoint/)).toBeTruthy()
    rerender(<PlaceValuePracticeVisual {...props} question="Round 38,498 to the nearest 1,000." locked />)
    expect(screen.queryByText(/You picked/)).toBeNull()
    expect(screen.getByText(/38,498 is 2 below the midpoint/)).toBeTruthy()
  })

  it('asks below, at or above midpoint before Check, fades on Q2 and plots exact positions for 8,499 / 8,500 / 8,501 and 5,988 after Check', () => {
    const question = 'Round 5,988 to the nearest 1,000.'
    const { rerender, container } = render(
      <PlaceValuePracticeVisual
        conceptId="arith.round.thousands"
        question={question}
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('round-thousands-workbench')
    expect(wb).toBeTruthy()
    expect(wb.textContent).toContain('Choose below, at or above the midpoint. Type the rounded number in the answer box.')
    expect(wb.textContent).not.toContain('nearest 1,000 below')
    // No pre-plotted dot before Check; learner chooses below, at or above midpoint.
    expect(container.querySelector('[data-testid="round-exact-dot"]')).toBeNull()
    expect(screen.getByTestId('round-region-below').textContent).toBe('Below 5,500')
    expect(screen.getByTestId('round-region-at').textContent).toBe('At 5,500')
    expect(screen.getByTestId('round-region-above').textContent).toBe('Above 5,500')

    fireEvent.click(screen.getByTestId('round-region-above'))
    expect(screen.getByTestId('round-region-above').getAttribute('aria-pressed')).toBe('true')
    expect(container.querySelector('[data-testid="round-exact-dot"]')).toBeNull()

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

    // After Check, 5,988 plots at exact ratio 0.9880 (not snapped to 6,000).
    rerender(
      <PlaceValuePracticeVisual
        conceptId="arith.round.thousands"
        question={question}
        locked={true}
        fadeReference={true}
      />,
    )
    const dot5988 = screen.getByTestId('round-exact-dot')
    expect(dot5988.getAttribute('data-exact-ratio')).toBe('0.9880')
    expect(screen.getByTestId('round-thousands-proof').textContent).toContain('5,988 > 5,500 (above midpoint → 6,000)')

    // Verify 8,499, 8,500 and 8,501 have strictly increasing exact x-coordinates and distinct verdicts.
    const exactXs: number[] = []
    for (const [val, expectedCaption] of [
      ['8,499', '8,499 < 8,500 (below midpoint → 8,000)'],
      ['8,500', '8,500 = 8,500 (at midpoint → 9,000)'],
      ['8,501', '8,501 > 8,500 (above midpoint → 9,000)'],
    ] as const) {
      rerender(
        <PlaceValuePracticeVisual
          conceptId="arith.round.thousands"
          question={`Round ${val} to the nearest 1,000.`}
          locked={true}
          fadeReference={false}
        />,
      )
      expect(screen.getByTestId('round-thousands-proof').textContent).toContain(expectedCaption)
      exactXs.push(Number(screen.getByTestId('round-exact-dot').getAttribute('data-exact-x')))
    }
    expect(exactXs[0]).toBeLessThan(exactXs[1])
    expect(exactXs[1]).toBeLessThan(exactXs[2])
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
