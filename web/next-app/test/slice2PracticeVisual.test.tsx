import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Slice2PracticeVisual, {
  parseAngleMeasurePrompt,
  parseLinePlotPrompt,
} from '../components/grade4/Slice2PracticeVisual'

describe('Slice2PracticeVisual', () => {
  it('starts hundred-grid neutral at 0/100 and toggles tenths, hundredths and 2nd whole without leaking', () => {
    render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Add: 7/10 + 45/100. Write your answer as a fraction."
        locked={false}
      />,
    )
    expect(screen.getByTestId('slice2-grid-readout').textContent).toContain('0/100')
    expect(screen.getByTestId('slice2-grid-workbench').textContent).not.toContain('115')
    fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    fireEvent.click(screen.getByRole('button', { name: '+1 hundredth' }))
    expect(screen.getByTestId('slice2-grid-readout').textContent).toContain('11/100')
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    expect(screen.getByRole('button', { name: 'Hide 2nd whole' })).toBeTruthy()
    for (let i = 0; i < 10; i++) {
      fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    }
    expect(screen.getByTestId('slice2-grid-readout').textContent).toContain('111/100')
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    expect(screen.getByTestId('slice2-grid-readout').textContent).toContain('100/100')
  })

  it('parses fractional line plots and inspects one column at a time while staying visible on fade', () => {
    const q = 'Line plot (shell lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 3/4: X | 1 1/4: XXX | 1 3/4: XX. What is the difference between the longest and shortest shells, in inches?'
    const parsed = parseLinePlotPrompt(q)
    expect(parsed?.den).toBe(4)
    expect(parsed?.ticks.length).toBe(9)
    render(
      <Slice2PracticeVisual
        conceptId="stat.data.line_plot"
        question={q}
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.getByTestId('slice2-lineplot-workbench')).toBeTruthy()
    expect(screen.getByTestId('slice2-lineplot-workbench').textContent).not.toContain('1 1/2')
    fireEvent.click(screen.getByTestId('lineplot-col-5'))
    expect(screen.getByTestId('slice2-lineplot-readout').textContent).toContain('1 1/4 inches — 3 X-marks')
  })

  it('rotates interactive protractor without ever printing the subtracted angle difference', () => {
    const q = 'On a protractor, one ray of an angle points to 25 degrees and the other ray points to 110 degrees on the same scale. What is the measure of the angle, in degrees?'
    const parsed = parseAngleMeasurePrompt(q)
    expect(parsed).toEqual({ mode: 'protractor', a: 25, b: 110 })
    render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={false}
      />,
    )
    expect(screen.getByTestId('slice2-protractor-rotation').textContent).toContain('0°')
    expect(screen.getByTestId('slice2-protractor-workbench').textContent).not.toContain('85')
    fireEvent.click(screen.getByRole('button', { name: '+15°' }))
    fireEvent.click(screen.getByRole('button', { name: '+5°' }))
    fireEvent.click(screen.getByRole('button', { name: '+5°' }))
    expect(screen.getByTestId('slice2-protractor-rotation').textContent).toContain('25°')
    expect(screen.getByTestId('slice2-protractor-workbench').textContent).not.toContain('85')
  })

  it('renders proportional wedge sketch for KP 3 missing angle without leaking the missing part', () => {
    const q = 'A 90-degree right angle is split into two non-overlapping angles. One part measures 28 degrees. What is the measure of the other part, in degrees?'
    render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={false}
      />,
    )
    const box = screen.getByTestId('slice2-angle-wedge')
    expect(box.textContent).toContain('28°')
    expect(box.textContent).toContain('?')
    expect(box.textContent).not.toContain('62')
  })

  it('returns null for unrelated concepts', () => {
    const { container } = render(
      <Slice2PracticeVisual
        conceptId="arith.mult.tables"
        question="What is 7 x 8?"
        locked={false}
      />,
    )
    expect(container.firstChild).toBeNull()
  })
})
