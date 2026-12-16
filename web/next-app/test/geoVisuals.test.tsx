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

  it('draws accurate obtuse/acute isosceles triangles and 60/120 rhombus angles matching stated dimensions', () => {
    const parsePts = (pts: string) => pts.trim().split(/\s+/).map(p => p.split(',').map(Number) as [number, number])
    const dist = (a: [number, number], b: [number, number]) => Math.hypot(b[0] - a[0], b[1] - a[1])

    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="geo.transform.symmetry"
        question="A triangle has side lengths 6 cm, 6 cm and 10 cm (exactly two equal sides). Which fold line makes the entire outline coincide?"
        locked={false}
      />,
    )
    const obtSvg = screen.getByTestId('geo-shape-visual').querySelector('svg')!
    expect(obtSvg.getAttribute('aria-label')).toContain('wider 10 cm base')
    expect(obtSvg.getAttribute('aria-label')).toContain('obtuse top angle')
    const [top, right, left] = parsePts(obtSvg.querySelector('polygon')!.getAttribute('points')!)
    const baseLen = dist(left, right)
    const legA = dist(top, left)
    const legB = dist(top, right)
    expect(Math.abs(legA - legB)).toBeLessThan(0.5)
    expect(baseLen / legA).toBeCloseTo(10 / 6, 1)

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A four-sided figure has 4 equal sides of 5 cm, opposite sides parallel and angles of 60, 120, 60 and 120 degrees. What is its most specific name?"
        locked={false}
      />,
    )
    const rhSvg = screen.getByTestId('geo-shape-visual').querySelector('svg')!
    expect(rhSvg.getAttribute('aria-label')).toContain('60-degree and 120-degree')
    const [rTop, rRight, rBot, rLeft] = parsePts(rhSvg.querySelector('polygon')!.getAttribute('points')!)
    const s1 = dist(rTop, rRight)
    const s2 = dist(rRight, rBot)
    expect(Math.abs(s1 - s2)).toBeLessThan(0.5)
    const diagHoriz = dist(rLeft, rRight)
    const diagVert = dist(rTop, rBot)
    // At 60/120 degrees, horizontal diagonal / vertical diagonal = sqrt(3) (~1.732)
    expect(diagHoriz / diagVert).toBeCloseTo(Math.sqrt(3), 1)
  })
})
