import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import DivisionMixedPracticeVisual, {
  parseDivLongPrompt,
  parseMixedSubPrompt,
} from '@/components/grade4/DivisionMixedPracticeVisual'

describe('DivisionMixedPracticeVisual', () => {
  it('renders neutral place-value scratchpad on arith.div.long without pre-splitting chunks or revealing quotient zero pre-Check', () => {
    render(
      <DivisionMixedPracticeVisual
        conceptId="arith.div.long"
        question="What is 2,121 ÷ 7? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('div-long-workbench')
    expect(wb.textContent).toContain('Thousands')
    expect(wb.textContent).toContain('Hundreds')
    expect(wb.textContent).toContain('Tens')
    expect(wb.textContent).toContain('Ones')
    // Must not pre-split 2,100 or reveal quotient 303 before Check
    expect(wb.textContent).not.toContain('2,100')
    expect(wb.textContent).not.toContain('303')
    expect(wb.textContent).not.toContain('0 tens')

    const hInput = screen.getByLabelText('Hundreds quotient chunk') as HTMLInputElement
    fireEvent.change(hInput, { target: { value: '300' } })
    expect(hInput.value).toBe('300')
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    expect(hInput.value).toBe('')

    // Word problems must not render the digit scratchpad
    expect(
      parseDivLongPrompt(
        'A ferry depot splits 2,121 life jackets equally across 7 boats. How many life jackets go on each boat? (enter a number)',
      ),
    ).toBeNull()
  })

  it('fades div.long workbench on confirming items and shows full chunking proof post-Check', () => {
    const { rerender } = render(
      <DivisionMixedPracticeVisual
        conceptId="arith.div.long"
        question="What is 318 ÷ 3? (enter a number)"
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.getByTestId('div-long-faded')).toBeTruthy()
    expect(screen.queryByTestId('div-long-workbench')).toBeNull()

    rerender(
      <DivisionMixedPracticeVisual
        conceptId="arith.div.long"
        question="What is 318 ÷ 3? (enter a number)"
        locked={true}
        fadeReference={true}
      />,
    )
    const proof = screen.getByTestId('div-long-proof')
    expect(proof.textContent).toContain('100 × 3 = 300')
    expect(proof.textContent).toContain('0 × 3 = 0')
    expect(proof.textContent).toContain('6 × 3 = 18')
    expect(proof.textContent).toContain('106')
  })

  it('supports arith.div.long remainder prompts with blank Remainder scratch box and post-Check proof', () => {
    const q = 'Divide 539 by 4. Write the quotient and remainder using the letter R.'
    expect(parseDivLongPrompt(q)).toEqual({
      a: 539,
      b: 4,
      q: 134,
      r: 3,
      hasQuotientZero: false,
      isFourDigit: false,
    })

    const { rerender } = render(
      <DivisionMixedPracticeVisual
        conceptId="arith.div.long"
        question={q}
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('div-long-workbench')
    expect(wb.textContent).toContain('Remainder')
    expect(wb.textContent).toContain('type the quotient and remainder in the answer box')
    expect(wb.textContent).not.toContain('134')
    expect(wb.textContent).not.toContain('R 3')
    const remInput = screen.getByLabelText('Remainder scratch box') as HTMLInputElement
    fireEvent.change(remInput, { target: { value: '3' } })
    expect(remInput.value).toBe('3')
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    expect(remInput.value).toBe('')

    rerender(
      <DivisionMixedPracticeVisual
        conceptId="arith.div.long"
        question={q}
        locked={true}
        fadeReference={false}
      />,
    )
    const proof = screen.getByTestId('div-long-proof')
    expect(proof.textContent).toContain('134 R 3')
    expect(proof.textContent).toContain('check: 134 × 4 + 3 = 539')
  })

  it('renders decision-neutral frac.mixed.sub bench on both no-borrow and borrow items without auto-filling rewritten numbers', () => {
    const { rerender } = render(
      <DivisionMixedPracticeVisual
        conceptId="frac.mixed.sub"
        question={'Subtract the mixed numbers \\(4 \\frac{5}{8} - 1 \\frac{2}{8}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.'}
        locked={false}
        fadeReference={false}
      />,
    )
    // Present identically on KP 1 (no borrow) so the bench never leaks whether borrowing is needed
    expect(screen.getByTestId('mixed-sub-workbench')).toBeTruthy()

    rerender(
      <DivisionMixedPracticeVisual
        conceptId="frac.mixed.sub"
        question={'Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.'}
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('mixed-sub-workbench')
    expect(wb.textContent).not.toContain('3 6/5')
    expect(wb.textContent).not.toContain('2 3/5')

    fireEvent.click(screen.getByRole('button', { name: 'Cut 1 whole into 5 equal pieces' }))
    expect(screen.getByTestId('mixed-sub-sliced-whole')).toBeTruthy()
    // Every intact whole bar, cut whole bar and starting fraction bar uses the exact same w-full unit scale
    for (const wholeBar of screen.getAllByTestId('mixed-sub-whole-bar')) {
      expect(wholeBar.className).toContain('w-full')
    }
    expect(screen.getByTestId('mixed-sub-cut-bar').className).toContain('w-full')
    expect(screen.getByTestId('mixed-sub-frac-bar').className).toContain('w-full')
    // Cutting visually slices the bar without auto-filling 3 or 6 into the learner scratch boxes
    const wInput = screen.getByLabelText('Scratch wholes after trade') as HTMLInputElement
    const nInput = screen.getByLabelText('Scratch fraction numerator after trade') as HTMLInputElement
    expect(wInput.value).toBe('')
    expect(nInput.value).toBe('')
    expect(wb.textContent).not.toContain('3 6/5')

    // Post-Check reveals full trade proof
    rerender(
      <DivisionMixedPracticeVisual
        conceptId="frac.mixed.sub"
        question={'Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\). Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.'}
        locked={true}
        fadeReference={false}
      />,
    )
    const proof = screen.getByTestId('mixed-sub-proof')
    expect(proof.textContent).toContain('3 6/5')
    expect(proof.textContent).toContain('2 3/5')

    expect(parseMixedSubPrompt('Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\).')).toEqual({
      w1: 4,
      n1: 1,
      w2: 1,
      n2: 3,
      den: 5,
      needsBorrow: true,
    })
  })

  it('resets mixed-sub cut state and scratch inputs cleanly when question changes', () => {
    const { rerender } = render(
      <DivisionMixedPracticeVisual
        conceptId="frac.mixed.sub"
        question={'Subtract the mixed numbers \\(4 \\frac{1}{5} - 1 \\frac{3}{5}\\).'}
        locked={false}
        fadeReference={false}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Cut 1 whole into 5 equal pieces' }))
    expect(screen.getByTestId('mixed-sub-sliced-whole')).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Scratch wholes after trade'), { target: { value: '3' } })

    rerender(
      <DivisionMixedPracticeVisual
        conceptId="frac.mixed.sub"
        question={'Subtract the mixed numbers \\(5 \\frac{1}{3} - 2 \\frac{2}{3}\\).'}
        locked={false}
        fadeReference={false}
      />,
    )
    expect(screen.queryByTestId('mixed-sub-sliced-whole')).toBeNull()
    expect((screen.getByLabelText('Scratch wholes after trade') as HTMLInputElement).value).toBe('')
    // Verify thirds also preserve uniform 1-whole bar scale and "3 equal pieces" wording
    fireEvent.click(screen.getByRole('button', { name: 'Cut 1 whole into 3 equal pieces' }))
    expect(screen.getByTestId('mixed-sub-cut-bar').children.length).toBe(3)
    expect(screen.getByTestId('mixed-sub-cut-bar').className).toContain('w-full')
    expect(screen.getAllByTestId('mixed-sub-whole-bar')).toHaveLength(4)
  })
})
