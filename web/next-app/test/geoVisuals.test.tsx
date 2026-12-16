import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import Slice2PracticeVisual from '../components/grade4/Slice2PracticeVisual'

describe('Grade 4 geometry visuals (4.G symmetry and quadrilaterals)', () => {
  it('renders crisp SVG figures for symmetry letters and polygons without leaking fold counts', () => {
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="geo.transform.symmetry"
        question="How many lines of symmetry does a block capital letter H with two equal side bars and a crossbar centered halfway between their ends have?"
        locked={false}
      />,
    )
    const visual = screen.getByTestId('geo-shape-visual')
    expect(visual.querySelector('svg')).toBeTruthy()
    expect(visual.textContent).toBe('')

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.transform.symmetry"
        question="How many lines of symmetry does a regular hendecagon (11 equal 5 cm sides and 11 equal angles) have?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelector('polygon')).toBeTruthy()
  })

  it('renders marked figures for specific quadrilateral classification items and stays silent on abstract hierarchy items', () => {
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A square traffic sign is hung from one corner so all four edges slant at 45 degrees. Its four sides are still equal and its four corners are still 90 degrees. What is its most specific name?"
        locked={false}
      />,
    )
    const rotated = screen.getByTestId('geo-shape-visual')
    expect(rotated.querySelector('g[transform*="rotate(45"]')).toBeTruthy()
    expect(rotated.textContent).toBe('')

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A four-sided figure has exactly one pair of parallel sides. What is it called?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelector('polygon')).toBeTruthy()

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="Which statement about squares and rectangles is always true?"
        locked={false}
      />,
    )
    expect(screen.queryByTestId('geo-shape-visual')).toBeNull()
  })
})
