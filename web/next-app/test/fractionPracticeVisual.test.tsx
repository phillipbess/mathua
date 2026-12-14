import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import FractionPracticeVisual from '../components/grade4/FractionPracticeVisual'

describe('FractionPracticeVisual (Stage 2 Slice 1)', () => {
  it('renders unlabeled interior ticks on frac.basics.number_line with neutral aria-labels and syncs clicks without auto-submit', () => {
    const onChange = vi.fn()
    const question = 'A number line from 0 to 1 is split into 6 equal jumps. A point sits 2 jumps to the left of 1. What fraction names this point?'
    const { container } = render(
      <FractionPracticeVisual
        conceptId="frac.basics.number_line"
        question={question}
        value=""
        onChange={onChange}
        locked={false}
      />,
    )
    // Only 0 and 1 are labeled on the SVG before Check — no interior fraction spoilers.
    expect(container.querySelector('svg')?.textContent).toBe('01')
    const tick4 = screen.getByRole('button', { name: 'tick 4 of 6' })
    expect(tick4.getAttribute('aria-label')).not.toContain('4/6')
    fireEvent.click(tick4)
    expect(onChange).toHaveBeenCalledWith('4/6')
  })

  it('reveals target fraction and hop arcs on frac.basics.number_line after Check', () => {
    const question = 'A number line from 0 to 1 is split into 6 equal jumps. A point sits 2 jumps to the left of 1. What fraction names this point?'
    const { container } = render(
      <FractionPracticeVisual
        conceptId="frac.basics.number_line"
        question={question}
        value="2/6"
        onChange={() => {}}
        locked={true}
        correct={false}
      />,
    )
    expect(container.querySelector('svg')?.textContent).toContain('4/6')
    expect(container.querySelectorAll('path').length).toBe(2)
  })

  it('fades the top reference bar on frac.basics.equivalent when fadeReference is true and never shows equality hints before Check', () => {
    const onChange = vi.fn()
    const question = 'Find an equivalent fraction to \\(\\frac{2}{5}\\) by multiplying numerator and denominator by 3.'
    const { rerender, container } = render(
      <FractionPracticeVisual
        conceptId="frac.basics.equivalent"
        question={question}
        value=""
        onChange={onChange}
        locked={false}
        fadeReference={false}
      />,
    )
    expect(container.textContent).toContain('Reference bar: 2/5')
    expect(container.textContent).not.toContain('=')
    expect(container.textContent).not.toContain('0.4')

    rerender(
      <FractionPracticeVisual
        conceptId="frac.basics.equivalent"
        question={question}
        value=""
        onChange={onChange}
        locked={false}
        fadeReference={true}
      />,
    )
    expect(container.textContent).not.toContain('Reference bar: 2/5')

    // After Check, the top reference bar and aligned target return cleanly.
    rerender(
      <FractionPracticeVisual
        conceptId="frac.basics.equivalent"
        question={question}
        value="5/8"
        onChange={onChange}
        locked={true}
        correct={false}
        expectedAnswer="6/15"
        fadeReference={true}
      />,
    )
    expect(container.textContent).toContain('Reference bar: 2/5')
    expect(container.textContent).toContain('Target: 6/15')
  })

  it('hides bars before Check on frac.ops.compare and scales improper fractions across multiple whole units after Check', () => {
    const onChange = vi.fn()
    const question = 'Compare: \\(\\frac{2}{3} \\_\\_ \\frac{6}{5}\\) (enter > or <)'
    const { rerender, container } = render(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question={question}
        value=""
        onChange={onChange}
        locked={false}
      />,
    )
    expect(screen.queryByTestId('fraction-compare-bars')).toBeNull()
    expect(screen.getByTestId('fraction-compare-controls')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: '2/3 is less than 6/5' }))
    expect(onChange).toHaveBeenCalledWith('<')

    rerender(
      <FractionPracticeVisual
        conceptId="frac.ops.compare"
        question={question}
        value="<"
        onChange={onChange}
        locked={true}
        correct={true}
      />,
    )
    const bars = screen.getByTestId('fraction-compare-bars')
    expect(bars.textContent).toContain('2-whole scale')
    expect(container.querySelector('svg')?.textContent).toContain('1 whole')
    expect(container.querySelector('svg')?.textContent).toContain('6/5')
  })

  it('does not clamp improper submissions onto 1 on frac.basics.number_line or onto d/d on frac.basics.equivalent', () => {
    const nlQ = 'A number line from 0 to 1 is split into 8 equal jumps. A point sits 5 jumps to the right of 0. What fraction names this point?'
    const nl = render(
      <FractionPracticeVisual
        conceptId="frac.basics.number_line"
        question={nlQ}
        value="8/5"
        onChange={() => {}}
        locked={true}
        correct={false}
      />,
    )
    // Only the green target dot (5/8) is drawn on the 0..1 line; 8/5 is NOT falsely clamped onto 1.
    expect(nl.container.querySelectorAll('circle').length).toBe(1)
    expect(nl.getByTestId('nl-over-one-note').textContent).toContain('8/5 is greater than 1 whole')
    nl.unmount()

    const eqQ = 'Find an equivalent fraction to \\(\\frac{2}{5}\\) by multiplying numerator and denominator by 3.'
    const eq = render(
      <FractionPracticeVisual
        conceptId="frac.basics.equivalent"
        question={eqQ}
        value="6/5"
        onChange={() => {}}
        locked={true}
        correct={false}
        expectedAnswer="6/15"
      />,
    )
    expect(eq.container.textContent).not.toContain('Your strip: 5/5')
    expect(eq.getByTestId('eq-out-of-bounds-note').textContent).toContain('6/5 is greater than 1 whole')
    expect(eq.container.textContent).toContain('Reference bar: 2/5')
    expect(eq.container.textContent).toContain('Target: 6/15')
  })
})
