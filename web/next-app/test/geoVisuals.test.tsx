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

  it('renders exact law-of-sines triangles, angle turns and new Grade 4 symmetry shapes without spoilers', () => {
    const { rerender } = render(
      <Slice2PracticeVisual
        conceptId="geo.triangle.types"
        question="A triangle has side lengths 5 cm, 5 cm and 8 cm. How is it classified by its side lengths?"
        locked={false}
      />,
    )
    const tri = screen.getByTestId('geo-shape-visual')
    expect(tri.querySelector('polygon')).toBeTruthy()
    expect(tri.textContent).toBe('')
    expect(tri.querySelector('svg')?.getAttribute('aria-label')?.toLowerCase()).not.toContain('isosceles')

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.basic.angles"
        question="An angle measures 135 degrees. What type of angle is it?"
        locked={false}
      />,
    )
    const ang = screen.getByTestId('geo-shape-visual')
    expect(ang.querySelectorAll('line').length).toBe(2)
    expect(ang.textContent).toBe('')
    expect(ang.querySelector('svg')?.getAttribute('aria-label')?.toLowerCase()).not.toContain('obtuse')

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.transform.symmetry"
        question="How many lines of symmetry does a regular six-pointed star with six identical equally spaced points have?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelector('polygon')).toBeTruthy()

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.transform.symmetry"
        question="How many lines of symmetry does a pinwheel outline with four curved blades all turning the same way have?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelectorAll('path').length).toBe(4)

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.triangle.types"
        question="A triangle is rotated so its 90-degree corner points toward the left, with the other two angles measuring 35 degrees and 55 degrees. How is it classified by its angles?"
        locked={false}
      />,
    )
    const rotPoly = screen.getByTestId('geo-shape-visual').querySelector('polygon')!
    const rotPts = rotPoly.getAttribute('points')!.trim().split(/\s+/).map(p => p.split(',').map(Number) as [number, number])
    // Vertex 2 (index 2) is the 90-degree corner; it must sit strictly at the leftmost x coordinate.
    expect(rotPts[2][0]).toBeLessThan(rotPts[0][0])
    expect(rotPts[2][0]).toBeLessThan(rotPts[1][0])
    // Verify the angle at vertex 2 is 90 degrees (dot product ~ 0).
    const vA = [rotPts[0][0] - rotPts[2][0], rotPts[0][1] - rotPts[2][1]]
    const vB = [rotPts[1][0] - rotPts[2][0], rotPts[1][1] - rotPts[2][1]]
    const cosCorner = (vA[0] * vB[0] + vA[1] * vB[1]) / (Math.hypot(vA[0], vA[1]) * Math.hypot(vB[0], vB[1]))
    expect(Math.abs(cosCorner)).toBeLessThan(0.05)

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.quad.types"
        question="A four-sided tile has parallel top and bottom bases (6 cm and 12 cm) while its left and right sides slant inward so they are not parallel. What is its most specific name?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelector('polygon')).toBeTruthy()

    rerender(
      <Slice2PracticeVisual
        conceptId="geo.triangle.types"
        question="A triangle has three unequal sides and one 118-degree angle. Which pair of names fits it?"
        locked={false}
      />,
    )
    expect(screen.getByTestId('geo-shape-visual').querySelector('polygon')).toBeTruthy()
  })
})
