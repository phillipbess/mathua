import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import Slice2PracticeVisual, {
  isSlice2InteractiveSubmission,
  parseAngleMeasurePrompt,
  parseLinePlotPrompt,
} from '../components/grade4/Slice2PracticeVisual'
import { stemWithoutChoices } from '../lib/choices'

describe('Slice2PracticeVisual', () => {
  it('shades hundred-grid without printing computed conversions or sums before Check, and defers readout until locked', () => {
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 8/10 as an equivalent fraction with denominator 100."
        locked={false}
      />,
    )
    const wb = screen.getByTestId('slice2-grid-workbench')
    for (let i = 0; i < 8; i++) {
      fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    }
    // Computed conversion (80/100) must NEVER appear before Check!
    expect(wb.textContent).not.toContain('80/100')
    expect(wb.textContent).not.toContain('80')
    expect(wb.innerHTML).not.toContain('80')

    // After feedback (locked), computed check may appear.
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 8/10 as an equivalent fraction with denominator 100."
        locked={true}
      />,
    )
    expect(screen.getByTestId('slice2-grid-proof').textContent).toContain('80/100')
  })

  it('clamps 2nd-whole shading back to 100/100 on Hide 2nd whole and returns null in instrumentOnly mode', () => {
    const { container } = render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Add: 7/10 + 45/100. Write your answer as a fraction."
        locked={false}
        instrumentOnly={true}
      />,
    )
    expect(container.firstChild).toBeNull()

    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Add: 7/10 + 45/100. Write your answer as a fraction."
        locked={false}
      />,
    )
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    for (let i = 0; i < 11; i++) {
      fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    }
    expect(screen.getByTestId('slice2-grid-workbench').textContent).not.toContain('110/100')
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Add: 7/10 + 45/100. Write your answer as a fraction."
        locked={true}
      />,
    )
    expect(screen.getByTestId('slice2-grid-proof').textContent).toContain('100/100')
  })

  it('builds a fractional line plot interactively from raw measurements and submits tick counts', () => {
    const q = 'Make a line plot (shell lengths in inches, scale 0 to 2 by 1/4) for these 5 measurements: 1/4, 1 1/4, 1/4, 2/4, 1 1/4. Place one X above the matching tick for each measurement.'
    expect(isSlice2InteractiveSubmission('stat.data.line_plot', q)).toBe(true)
    const onAnswer = vi.fn()
    render(
      <Slice2PracticeVisual
        conceptId="stat.data.line_plot"
        question={q}
        locked={false}
        onAnswerChange={onAnswer}
      />,
    )
    fireEvent.click(screen.getByTestId('lineplot-build-col-1'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-1'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-2'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-5'))
    fireEvent.click(screen.getByTestId('lineplot-build-col-5'))
    expect(onAnswer).toHaveBeenLastCalledWith('1/4:2, 2/4:1, 1 1/4:2')
    fireEvent.click(screen.getByRole('button', { name: 'Remove 1 X' }))
    expect(onAnswer).toHaveBeenLastCalledWith('1/4:2, 2/4:1, 1 1/4:1')
  })

  it('removes one restored X from the chosen column without adding, clearing or scoring', () => {
    const question = 'Make a line plot (shell lengths in inches, scale 0 to 2 by 1/4) for these 5 measurements: 1/4, 1 1/4, 1/4, 2/4, 1 1/4. Place one X above the matching tick for each measurement.'
    const change = vi.fn()
    const props = { question, conceptId: 'stat.data.line_plot', value: '1/4:2, 2/4:1', onAnswerChange: change }
    const { rerender } = render(<Slice2PracticeVisual {...props} locked={false} />)
    const remove = screen.getByRole('button', { name: 'Remove 1 X' })
    expect(remove).toBeEnabled()
    fireEvent.click(remove)
    expect(screen.getByText(/choose a column to remove/i)).toBeVisible()
    fireEvent.click(screen.getByTestId('lineplot-build-col-3'))
    fireEvent.click(screen.getByRole('button', { name: 'Cancel removal' }))
    expect(change).not.toHaveBeenCalled()
    fireEvent.click(remove)
    const target = screen.getByTestId('lineplot-build-col-1')
    expect(target).toHaveAttribute('aria-label', expect.stringMatching(/^Remove X at 1\/4/))
    fireEvent.keyDown(target, { key: 'Enter' })
    expect(change.mock.calls).toEqual([['1/4:1, 2/4:1']])
    expect(target).toHaveAttribute('aria-label', expect.stringMatching(/^Add X/))
    fireEvent.click(remove)
    expect(change).toHaveBeenLastCalledWith('2/4:1')
    fireEvent.click(remove)
    fireEvent.click(screen.getByTestId('lineplot-build-col-2'))
    expect(change).toHaveBeenLastCalledWith('')
    expect(remove).toBeDisabled()
    rerender(<Slice2PracticeVisual {...props} locked />)
    expect(screen.queryByRole('button', {name: 'Remove 1 X'})).toBeNull()
  })

  it('describes a submitted drawing without asking for edits to a locked answer', () => {
    const question = 'Make a line plot (shell lengths in inches, scale 0 to 2 by 1/4) for these 5 measurements: 1/4, 1 1/4, 1/4, 2/4, 1 1/4. Place one X above the matching tick for each measurement.'
    const change = vi.fn()
    const { rerender } = render(<Slice2PracticeVisual conceptId="stat.data.line_plot" question={question} value="1/4:2, 2/4:1" locked onAnswerChange={change} />)
    expect(screen.queryByText(/tap a tick column/i)).toBeNull()
    expect(screen.getByRole('img', { name: /Your line plot.*1\/4: 2.*2\/4: 1/i })).toBeVisible()
    expect(screen.queryByRole('button', { name: /Add X/ })).toBeNull()
    fireEvent.click(screen.getByTestId('lineplot-build-col-1'))
    rerender(<Slice2PracticeVisual conceptId="geo.basic.angle_measure" question="Use the protractor to sketch an angle of 115 degrees." value="95" locked onAnswerChange={change} />)
    expect(screen.queryByText(/align the yellow ray/i)).toBeNull()
    expect(screen.getByRole('img', { name: /Your sketch.*95 degrees/ })).toBeVisible()
    expect(screen.queryByRole('slider')).toBeNull()
    expect(change).not.toHaveBeenCalled()
  })

  it('parses fractional line plots for reading and keeps workbench visible on fade', () => {
    const q = 'Line plot (shell lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 3/4: X | 1 1/4: XXX | 1 3/4: XX. What is the difference between the longest and shortest shells, in inches?'
    const parsed = parseLinePlotPrompt(q)
    expect(parsed?.mode).toBe('read')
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

  it('shows the original measuring scale after Check without leaving live controls', () => {
    const q = 'Use the protractor to measure the angle shown, in degrees. [protractor:15,55]'
    const { rerender } = render(<Slice2PracticeVisual conceptId="geo.basic.angle_measure" question={q} locked={false} />)
    fireEvent.change(screen.getByLabelText('Rotate protractor'), { target: { value: '15' } })
    rerender(<Slice2PracticeVisual conceptId="geo.basic.angle_measure" question={q} locked />)
    expect(screen.getByRole('img', { name: /first ray at 15° mark, second ray at 55° mark/ })).toBeVisible()
    expect(screen.queryByLabelText('Rotate protractor')).toBeNull()
    expect(screen.queryByText('Reset 0°')).toBeNull()
  })

  it('keeps eighths next to the whole number on both plot scales', () => {
    const prompts = [
      'Make a line plot (twigs in feet, scale 1 to 2 by 1/8). Measurements (2): 1 1/8, 2. Stack one X above each matching tick.',
      'Line plot (twigs in feet, scale 1 to 2 by 1/8): 1 1/8: XX | 2: X. What is the total length?',
    ]
    for (const question of prompts) {
      const { container, unmount } = render(<Slice2PracticeVisual conceptId="stat.data.line_plot" question={question} locked={false} />)
      const tick = container.querySelector('[aria-label*="1 1/8"]')
      expect(tick).not.toBeNull()
      const label = tick?.querySelector('g[aria-hidden=true]')
      expect(label?.querySelector('line')).not.toBeNull()
      const [whole, top, bottom] = Array.from(label!.querySelectorAll('text'))
      expect([whole.textContent, top.textContent, bottom.textContent]).toEqual(['1', '1', '8'])
      expect(Number(whole.getAttribute('x'))).toBeLessThan(Number(top.getAttribute('x')))
      expect(top.getAttribute('x')).toBe(bottom.getAttribute('x'))
      expect(Number(top.getAttribute('y'))).toBeLessThan(Number(bottom.getAttribute('y')))
      expect(Number(label?.getAttribute('font-size'))).toBeGreaterThanOrEqual(14)
      unmount()
    }
  })

  it('renders unlabeled protractor rays without revealing ray angles in stem, aria-label or text', () => {
    const q = 'Use the protractor to measure the angle shown, in degrees. [protractor:25,110]'
    expect(stemWithoutChoices(q)).toBe('Use the protractor to measure the angle shown, in degrees.')
    const parsed = parseAngleMeasurePrompt(q)
    expect(parsed).toEqual({ mode: 'protractor', a: 25, b: 110 })
    render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={false}
        instrumentOnly={true}
      />,
    )
    const wb = screen.getByTestId('slice2-protractor-workbench')
    const slider = screen.getByLabelText('Rotate protractor')
    const live = screen.getByTestId('slice2-protractor-live')
    expect(wb.textContent).not.toContain('25')
    expect(wb.textContent).not.toContain('110')
    expect(wb.textContent).not.toContain('85')
    expect(wb.innerHTML).not.toContain('25 degrees')
    expect(wb.innerHTML).not.toContain('110 degrees')
    expect(live.textContent).toBe('')
    // Initial slider aria-valuetext exposes both protractor scale marks without computing the difference.
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 0°, first ray at 25° mark, second ray at 110° mark')
    expect(slider.getAttribute('aria-valuetext')).not.toContain('85')
    // Step buttons accumulate cleanly even when batched and announce via polite sr-only live region.
    act(() => {
      fireEvent.click(screen.getByRole('button', { name: '+15°' }))
      fireEvent.click(screen.getByRole('button', { name: '+5°' }))
    })
    expect(wb.textContent).not.toContain('rotated to:')
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 20°, first ray at 5° mark, second ray at 90° mark')
    expect(live.textContent).toBe('Protractor at 20°, first ray at 5° mark, second ray at 90° mark')
    // Keyboard slider move aligns 0 deg with the first ray and clears duplicate live-region announcement.
    fireEvent.change(slider, { target: { value: '25' } })
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 25°, first ray at 0° mark (aligned), second ray at 85° mark')
    expect(live.textContent).toBe('')
    // Rotating past the first ray, onto the second ray and past both announces off-scale states accurately.
    fireEvent.change(slider, { target: { value: '30' } })
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 30°, first ray off scale, second ray at 80° mark')
    fireEvent.change(slider, { target: { value: '110' } })
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 110°, first ray off scale, second ray at 0° mark (aligned)')
    fireEvent.change(slider, { target: { value: '120' } })
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 120°, first ray off scale, second ray off scale')
    // Reset 0 deg returns to initial scale marks and announces cleanly.
    fireEvent.click(screen.getByRole('button', { name: 'Reset 0°' }))
    expect(slider).toHaveAttribute('aria-valuetext', 'Protractor at 0°, first ray at 25° mark, second ray at 110° mark')
    expect(live.textContent).toBe('Protractor at 0°, first ray at 25° mark, second ray at 110° mark')
    const { container: lockedInst } = render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={true}
        instrumentOnly={true}
      />,
    )
    expect(lockedInst.firstChild).toBeNull()
  })

  it('sketches an angle interactively without printing the movable ray degree before Check', () => {
    const q = 'Use the protractor to sketch an angle of 115 degrees.'
    expect(isSlice2InteractiveSubmission('geo.basic.angle_measure', q)).toBe(true)
    const onAnswer = vi.fn()
    render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={false}
        instrumentOnly={true}
        onAnswerChange={onAnswer}
      />,
    )
    const wb = screen.getByTestId('slice2-protractor-sketch')
    const slider = screen.getByLabelText('Move yellow ray on protractor')
    const live = screen.getByTestId('slice2-sketch-live')
    expect(onAnswer).not.toHaveBeenCalled()
    expect(wb.textContent).not.toContain('20°')
    expect(live.textContent).toBe('')
    expect(slider).toHaveAttribute('aria-valuetext', '20 degrees')
    expect(slider.getAttribute('aria-valuetext')).not.toContain('115')
    // Step button +5 from 20 deg announces 25 degrees immediately in polite sr-only live region without revealing target.
    fireEvent.click(screen.getByRole('button', { name: '+5°' }))
    expect(slider).toHaveAttribute('aria-valuetext', '25 degrees')
    expect(live.textContent).toBe('25 degrees')
    expect(live.textContent).not.toContain('115')
    expect(wb.textContent).not.toContain('25°')
    expect(onAnswer).toHaveBeenLastCalledWith('25')
    // Batched step buttons accumulate cleanly without stale closure loss.
    act(() => {
      fireEvent.click(screen.getByRole('button', { name: '+15°' }))
      fireEvent.click(screen.getByRole('button', { name: '+5°' }))
    })
    expect(slider).toHaveAttribute('aria-valuetext', '45 degrees')
    expect(live.textContent).toBe('45 degrees')
    expect(onAnswer).toHaveBeenLastCalledWith('45')
    // Keyboard slider move from 45 to 100 updates aria-valuetext to current rayDeg only and clears duplicate live text.
    fireEvent.change(slider, { target: { value: '100' } })
    expect(slider).toHaveAttribute('aria-valuetext', '100 degrees')
    expect(slider.getAttribute('aria-valuetext')).not.toContain('115')
    expect(live.textContent).toBe('')
    expect(onAnswer).toHaveBeenLastCalledWith('100')
    // Step button +15 reaches 115, announces via live region and never prints 115° before Check.
    fireEvent.click(screen.getByRole('button', { name: '+15°' }))
    expect(slider).toHaveAttribute('aria-valuetext', '115 degrees')
    expect(live.textContent).toBe('115 degrees')
    expect(wb.textContent).not.toContain('115°')
    expect(onAnswer).toHaveBeenLastCalledWith('115')
  })

  it('hides KP 2/3 wedge hints in instrumentOnly mode while rendering them in practice', () => {
    const q = 'A 90-degree right angle is split into two non-overlapping angles. One part measures 28 degrees. What is the measure of the other part, in degrees?'
    const { container } = render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angle_measure"
        question={q}
        locked={false}
        instrumentOnly={true}
      />,
    )
    expect(container.firstChild).toBeNull()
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

  it('supports two-grid KP 1 conversions (11/10 and 190/100) with reset/fade and hides impossible grids on legacy >2-whole bookmarks', () => {
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 11/10 as an equivalent fraction with denominator 100."
        locked={false}
      />,
    )
    const wb = screen.getByTestId('slice2-grid-workbench')
    expect(wb.textContent).not.toContain('110/100')
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    for (let i = 0; i < 11; i++) {
      fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    }
    expect(wb.textContent).not.toContain('110/100')
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 11/10 as an equivalent fraction with denominator 100."
        locked={true}
      />,
    )
    expect(screen.getByTestId('slice2-grid-proof').textContent).toContain('11 tenths (110/100)')
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 11/10 as an equivalent fraction with denominator 100."
        locked={false}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 11/10 as an equivalent fraction with denominator 100."
        locked={true}
      />,
    )
    expect(screen.getByTestId('slice2-grid-proof').textContent).not.toContain('110/100')

    // Fade hides workbench cleanly
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 190/100 as an equivalent fraction with denominator 10."
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.getByTestId('slice2-grid-faded')).toBeTruthy()

    // Legacy saved >2-whole prompts (29/10 and 590/100) must not offer an impossible 2-grid workbench
    for (const legacyQ of [
      'Write 29/10 as an equivalent fraction with denominator 100.',
      'Write 590/100 as an equivalent fraction with denominator 10.',
    ]) {
      const { container } = render(
        <Slice2PracticeVisual
          conceptId="arith.dec.add"
          question={legacyQ}
          locked={false}
        />,
      )
      expect(container.firstChild).toBeNull()
    }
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

  it('T3A-01 hides numeric X-mark counts in LinePlotWorkbench when instrumentOnly is true', () => {
    render(
      <Slice2PracticeVisual
        conceptId="stat.data.line_plot"
        question="Line plot (shell lengths in inches, scale 0 to 2 by 1/4): 1/4: XX | 1 1/4: XXX. How many shells measure 1 1/4 inches?"
        locked={false}
        instrumentOnly={true}
      />,
    )
    fireEvent.click(screen.getByTestId('lineplot-col-5'))
    const readout = screen.getByTestId('slice2-lineplot-readout').textContent || ''
    expect(readout).toContain('Selected: 1 1/4 inches')
    expect(readout).not.toMatch(/\d+\s+X-marks?/i)
  })

  it('T3A-02 draws equal adjacent sides as a square, omits quad deduction leaks and tilts tilted angles', () => {
    const { container: sqContainer } = render(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A quadrilateral has four 90-degree corners and adjacent sides of 7 m and 7 m. Which name is MOST specific?"
        locked={false}
      />,
    )
    const sqSvg = sqContainer.querySelector('svg')
    expect(sqSvg?.getAttribute('aria-label')).toMatch(/equal sides and right corners/i)
    expect(sqSvg?.getAttribute('aria-label')).not.toMatch(/longer horizontal/i)

    const { container: leak1 } = render(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A parallelogram has one 90-degree corner. What must its other three corners be?"
        locked={false}
      />,
    )
    expect(leak1.firstChild).toBeNull()

    const { container: leak2 } = render(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="If a quadrilateral has four equal sides and at least one 90-degree angle, what must it be?"
        locked={false}
      />,
    )
    expect(leak2.firstChild).toBeNull()

    const { container: tiltContainer } = render(
      <Slice2PracticeVisual
        conceptId="geo.basic.angles"
        question="A tilted square corner opens to an exact 90-degree turn. What type of angle is it?"
        locked={false}
      />,
    )
    const lines = tiltContainer.querySelectorAll('line')
    expect(lines.length).toBeGreaterThanOrEqual(2)
    expect(lines[0].getAttribute('y1')).not.toBe(lines[0].getAttribute('y2'))
  })

  it('hydrates tentative hundred-grid visualDraft, emits updates on shade/clear/hide, resets on new question and ignores legacy >2-whole prompts', () => {
    const onVisualDraftChange = vi.fn()
    const { container, rerender } = render(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 190/100 as an equivalent fraction with denominator 10."
        locked={false}
        visualDraft={{ tenths: 19, hundredths: 0, show_second_whole: true }}
        onVisualDraftChange={onVisualDraftChange}
      />,
    )
    const wb = screen.getByTestId('slice2-grid-workbench')
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Hide 2nd whole')
    expect(screen.getByRole('img', { name: 'First 10-by-10 hundred-grid sketch' })).toBeTruthy()
    expect(screen.getByRole('img', { name: 'Second 10-by-10 hundred-grid sketch' })).toBeTruthy()
    // 19 tenths = 190 blue shaded cells across the two 10x10 grids, with zero computed numerals leaked.
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(190)
    expect(wb.textContent).not.toContain('190')
    expect(wb.textContent).not.toContain('19')

    // Intentional Clear clears shaded cells while preserving open 2nd grid; Hide 2nd whole returns undefined.
    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))
    expect(onVisualDraftChange).toHaveBeenLastCalledWith({ tenths: 0, hundredths: 0, show_second_whole: true })
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    expect(onVisualDraftChange).toHaveBeenLastCalledWith(undefined)

    // Re-open 2nd whole and shade non-zero cells before switching to a new question so the reset check is non-vacuous.
    fireEvent.click(screen.getByTestId('slice2-grid-second-whole'))
    fireEvent.click(screen.getByRole('button', { name: '+1 tenth' }))
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Hide 2nd whole')
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(10)

    // New question resets to a clean neutral single grid (0 shaded).
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 7/10 as an equivalent fraction with denominator 100."
        locked={false}
        visualDraft={undefined}
        onVisualDraftChange={onVisualDraftChange}
      />,
    )
    expect(screen.getByTestId('slice2-grid-second-whole').textContent).toBe('Add 2nd whole')
    expect(container.querySelectorAll('rect[fill="rgba(59, 130, 246, 0.55)"]').length).toBe(0)

    // Legacy 590/100 prompt must still render null even if a stale visualDraft is supplied.
    rerender(
      <Slice2PracticeVisual
        conceptId="arith.dec.add"
        question="Write 590/100 as an equivalent fraction with denominator 10."
        locked={false}
        visualDraft={{ tenths: 19, hundredths: 0, show_second_whole: true }}
        onVisualDraftChange={onVisualDraftChange}
      />,
    )
    expect(container.firstChild).toBeNull()
  })
})
