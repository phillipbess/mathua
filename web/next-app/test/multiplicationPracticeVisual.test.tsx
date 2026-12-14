import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import MultiplicationPracticeVisual, {
  parseMultTriplePrompt,
  parseMultAreaPrompt,
} from '@/components/grade4/MultiplicationPracticeVisual'

describe('MultiplicationPracticeVisual', () => {
  it('shows place-value labels without pre-expanding or writing face-digit products before Check on 4-digit interior zero', () => {
    render(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.triple"
        question="What is 2,045 × 3? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('mult-triple-workbench')
    expect(wb.textContent).toContain('Thousands × 3')
    expect(wb.textContent).toContain('Hundreds × 3')
    expect(wb.textContent).toContain('Tens × 3')
    expect(wb.textContent).toContain('Ones × 3')
    // Must never write face-digit products ("digit 2 × 3") or pre-expand 2,000 / reveal 6,000 / 6,135 before Check
    expect(wb.textContent).not.toContain('digit 2 × 3')
    expect(wb.textContent).not.toContain('2,000')
    expect(wb.textContent).not.toContain('6,000')
    expect(wb.textContent).not.toContain('6,135')

    const thInput = screen.getByLabelText('Thousands scratch product') as HTMLInputElement
    fireEvent.change(thInput, { target: { value: '6000' } })
    expect(thInput.value).toBe('6000')
    fireEvent.click(screen.getByRole('button', { name: 'Clear scratch' }))
    expect(thInput.value).toBe('')
  })

  it('fades pre-Check scaffold on confirming items and shows full partial-product proof post-Check', () => {
    const { rerender } = render(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.triple"
        question="What is 308 × 6? (enter a number)"
        locked={false}
        fadeReference={true}
      />,
    )
    expect(screen.getByTestId('mult-triple-faded')).toBeTruthy()
    expect(screen.queryByTestId('mult-triple-workbench')).toBeNull()

    rerender(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.triple"
        question="What is 308 × 6? (enter a number)"
        locked={true}
        fadeReference={true}
      />,
    )
    const proof = screen.getByTestId('mult-triple-proof')
    expect(proof.textContent).toContain('300 × 6')
    expect(proof.textContent).toContain('1,800')
    expect(proof.textContent).toContain('1,848')
  })

  it('renders neutral 4-box grid on area_model without highlighting target box or splitting pre-Check, and stays hidden on word/rounding prompts', () => {
    render(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.area_model"
        question="To multiply 34 x 28 with an area model, split each factor into tens and ones. What number goes in the box multiplying the tens part of 34 by the ones part of 28? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const wb = screen.getByTestId('mult-area-workbench')
    expect(wb.textContent).toContain('Tens × Tens')
    expect(wb.textContent).toContain('Tens × Ones')
    // Must not pre-split 30 + 4 or reveal 240 before Check
    expect(wb.textContent).not.toContain('30 × 8')
    expect(wb.textContent).not.toContain('240')

    // Live arith.mult.area_model KP 2 prompt ("An area model splits a x b into four boxes...") must parse cleanly
    expect(
      parseMultAreaPrompt(
        'arith.mult.area_model',
        'An area model splits 34 x 28 into four boxes: 30 x 20, 4 x 20, 30 x 8 and 4 x 8. What is the total product? (enter a number)',
      ),
    ).toEqual({ a: 34, b: 28, askBox: undefined })

    // Word problems and rounding estimation must not render a visual
    expect(
      parseMultTriplePrompt(
        'A ferry makes 4 trips and carries 1,208 passengers on each trip. How many passengers is that in all? (enter a number)',
      ),
    ).toBeNull()
    expect(
      parseMultAreaPrompt(
        'arith.mult.two_by_two',
        'A workshop packs 34 crates with 28 lanterns in each crate. Round each factor to the nearest ten first to estimate the total. (enter a number)',
      ),
    ).toBeNull()
  })

  it('resets scratch inputs cleanly when question changes', () => {
    const { rerender } = render(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.triple"
        question="What is 308 × 6? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const hInput = screen.getByLabelText('Hundreds scratch product') as HTMLInputElement
    fireEvent.change(hInput, { target: { value: '1800' } })
    expect(hInput.value).toBe('1800')

    rerender(
      <MultiplicationPracticeVisual
        conceptId="arith.mult.triple"
        question="What is 409 × 7? (enter a number)"
        locked={false}
        fadeReference={false}
      />,
    )
    const hInput2 = screen.getByLabelText('Hundreds scratch product') as HTMLInputElement
    expect(hInput2.value).toBe('')
  })
})
