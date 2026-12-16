'use client'

import type { ReactElement } from 'react'

type GeoFigure =
  | { kind: 'regular'; sides: number }
  | { kind: 'rectangle'; showRightAngles?: boolean }
  | { kind: 'square'; rotated?: boolean; showMarks?: boolean }
  | { kind: 'rhombus'; acuteDeg?: number; showMarks?: boolean }
  | { kind: 'parallelogram'; longSide?: number; shortSide?: number; acuteDeg?: number; showMarks?: boolean }
  | { kind: 'isosceles_trapezoid'; top?: number; bot?: number; leg?: number }
  | { kind: 'trapezoid'; showParallel?: boolean }
  | { kind: 'isosceles_triangle'; leg?: number; base?: number }
  | { kind: 'scalene_triangle' }
  | { kind: 'kite' }
  | { kind: 'letter'; ch: string }

function parseAcuteAngle(stem: string): number | undefined {
  // Matches "angles of 60, 120, 60 and 120 degrees" or "angles of 55 and 125 degrees" or "angles 70 and 110 degrees"
  const m = stem.match(/angles(?:\s+of)?\s+(\d+)\s*(?:,|and)\s*(\d+)/i)
  if (!m) return undefined
  const a = Number(m[1])
  const b = Number(m[2])
  const acute = Math.min(a, b)
  if (Number.isFinite(acute) && acute >= 25 && acute < 90) return acute
  return undefined
}

function parseSymmetryFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()

  // Block capital letter A..Z
  const letterMatch = stem.match(/\bletter\s+([A-Z])\b/)
  if (letterMatch) {
    return { kind: 'letter', ch: letterMatch[1] }
  }

  // Regular polygons
  if (low.includes('equilateral triangle')) return { kind: 'regular', sides: 3 }
  if (low.includes('regular pentagon')) return { kind: 'regular', sides: 5 }
  if (low.includes('regular hexagon')) return { kind: 'regular', sides: 6 }
  if (low.includes('regular heptagon')) return { kind: 'regular', sides: 7 }
  if (low.includes('regular octagon')) return { kind: 'regular', sides: 8 }
  if (low.includes('regular nonagon')) return { kind: 'regular', sides: 9 }
  if (low.includes('regular decagon')) return { kind: 'regular', sides: 10 }
  if (low.includes('regular hendecagon')) return { kind: 'regular', sides: 11 }
  if (low.includes('regular dodecagon')) return { kind: 'regular', sides: 12 }

  // Quadrilaterals & triangles (order matters: check parallelogram/neither before rectangle/rhombus)
  if (low.includes('parallelogram')) {
    const sides = stem.match(/(\d+)\s*(?:cm|m),\s*(\d+)\s*(?:cm|m)/i)
    const s1 = sides ? Number(sides[1]) : undefined
    const s2 = sides ? Number(sides[2]) : undefined
    return {
      kind: 'parallelogram',
      longSide: s1 && s2 ? Math.max(s1, s2) : undefined,
      shortSide: s1 && s2 ? Math.min(s1, s2) : undefined,
      acuteDeg: parseAcuteAngle(stem),
    }
  }
  if (low.includes('isosceles trapezoid')) {
    const trap = stem.match(/bases\s+(\d+)\s*cm\s+and\s+(\d+)\s*cm\s+and\s+two\s+equal\s+(\d+)\s*cm\s+legs/i)
    if (trap) {
      return { kind: 'isosceles_trapezoid', top: Number(trap[1]), bot: Number(trap[2]), leg: Number(trap[3]) }
    }
    return { kind: 'isosceles_trapezoid' }
  }
  if (low.includes('trapezoid')) return { kind: 'trapezoid' }
  if (low.includes('kite')) return { kind: 'kite' }
  if (low.includes('scalene triangle')) return { kind: 'scalene_triangle' }
  if (low.includes('isosceles triangle') || low.includes('exactly two equal sides')) {
    const tri = stem.match(/(\d+)\s*cm,\s*(\d+)\s*cm\s+and\s+(\d+)\s*cm/i)
    if (tri) {
      const a = Number(tri[1])
      const b = Number(tri[2])
      const c = Number(tri[3])
      if (a === b) return { kind: 'isosceles_triangle', leg: a, base: c }
      if (a === c) return { kind: 'isosceles_triangle', leg: a, base: b }
      if (b === c) return { kind: 'isosceles_triangle', leg: b, base: a }
    }
    return { kind: 'isosceles_triangle' }
  }
  if (low.includes('rhombus')) return { kind: 'rhombus', acuteDeg: parseAcuteAngle(stem) }
  if (low.includes('rectangle')) return { kind: 'rectangle' }
  if (low.includes('square') && !low.includes('non-square')) return { kind: 'square' }
  return null
}

function parseQuadFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()
  // Abstract family/hierarchy questions do not depict a single specific figure.
  if (
    low.startsWith('which statement') ||
    low.startsWith('which property') ||
    low.startsWith('which quadrilateral always') ||
    low.startsWith('is every ') ||
    low.startsWith('why does ')
  ) {
    return null
  }
  if (low.includes('hung from one corner') || low.includes('45 degrees')) {
    return { kind: 'square', rotated: true, showMarks: true }
  }
  if (low.includes('exactly one pair of parallel')) {
    return { kind: 'trapezoid', showParallel: true }
  }
  if ((low.includes('four equal') || low.includes('4 equal')) && (low.includes('four right') || low.includes('4 right') || low.includes('90-degree'))) {
    return { kind: 'square', showMarks: true }
  }
  if ((low.includes('four equal') || low.includes('4 equal')) && (low.includes('no right') || low.includes('slanted') || low.includes('60') || low.includes('70'))) {
    return { kind: 'rhombus', acuteDeg: parseAcuteAngle(stem), showMarks: true }
  }
  if ((low.includes('four right') || low.includes('4 right') || low.includes('90-degree')) && !low.includes('equal sides')) {
    return { kind: 'rectangle', showRightAngles: true }
  }
  if (low.includes('two pairs of parallel') && (low.includes('no right') || low.includes('not equal') || low.includes('slanted') || low.includes('different'))) {
    const sides = stem.match(/(\d+)\s*(?:cm|m),\s*(\d+)\s*(?:cm|m)/i)
    const s1 = sides ? Number(sides[1]) : undefined
    const s2 = sides ? Number(sides[2]) : undefined
    return {
      kind: 'parallelogram',
      longSide: s1 && s2 ? Math.max(s1, s2) : undefined,
      shortSide: s1 && s2 ? Math.min(s1, s2) : undefined,
      acuteDeg: parseAcuteAngle(stem),
      showMarks: true,
    }
  }
  return null
}

function fmtPt(x: number, y: number): string {
  return `${x.toFixed(1)},${y.toFixed(1)}`
}

function buildRhombusGeometry(acuteDeg = 60) {
  const rad = (acuteDeg * Math.PI) / 180
  const halfRad = rad / 2
  const side = Math.min(96 / Math.cos(halfRad), 60 / Math.sin(halfRad))
  const rx = side * Math.cos(halfRad)
  const ry = side * Math.sin(halfRad)
  const cx = 140
  const cy = 90
  const verts: Array<[number, number]> = [
    [cx, cy - ry],
    [cx + rx, cy],
    [cx, cy + ry],
    [cx - rx, cy],
  ]
  const ticks = verts.map((a, i) => {
    const b = verts[(i + 1) % 4]
    const mx = (a[0] + b[0]) / 2
    const my = (a[1] + b[1]) / 2
    const dx = b[0] - a[0]
    const dy = b[1] - a[1]
    const len = Math.hypot(dx, dy) || 1
    const nx = (-dy / len) * 6
    const ny = (dx / len) * 6
    return { x1: mx - nx, y1: my - ny, x2: mx + nx, y2: my + ny }
  })
  return {
    points: verts.map(([x, y]) => fmtPt(x, y)).join(' '),
    ticks,
  }
}

function buildParallelogramGeometry(longSide = 8, shortSide = 5, acuteDeg = 65) {
  const rad = (acuteDeg * Math.PI) / 180
  const dx = shortSide * Math.cos(rad)
  const dy = shortSide * Math.sin(rad)
  const totalW = longSide + dx
  const scale = Math.min(184 / totalW, 96 / dy)
  const wDraw = longSide * scale
  const dxDraw = dx * scale
  const hDraw = dy * scale
  const x0 = 140 - (wDraw + dxDraw) / 2
  const yTop = 90 - hDraw / 2
  const yBot = 90 + hDraw / 2
  const verts: Array<[number, number]> = [
    [x0 + dxDraw, yTop],
    [x0 + dxDraw + wDraw, yTop],
    [x0 + wDraw, yBot],
    [x0, yBot],
  ]
  return {
    points: verts.map(([x, y]) => fmtPt(x, y)).join(' '),
    verts,
  }
}

function buildIsoscelesTriangleGeometry(leg?: number, base?: number) {
  const hasDims = leg !== undefined && base !== undefined && leg > 0 && base > 0 && 2 * leg > base
  const s = hasDims ? leg : 10
  const b = hasDims ? base : 7
  const h = Math.sqrt(s * s - (b / 2) * (b / 2))
  const scale = Math.min(200 / b, 124 / h)
  const halfW = (b * scale) / 2
  const drawH = h * scale
  const cx = 140
  const yTop = 90 - drawH / 2
  const yBot = 90 + drawH / 2
  const points = [
    fmtPt(cx, yTop),
    fmtPt(cx + halfW, yBot),
    fmtPt(cx - halfW, yBot),
  ].join(' ')
  const apexSqDiff = b * b - 2 * s * s
  const apexKind = apexSqDiff > 0 ? 'obtuse' : apexSqDiff === 0 ? 'right' : 'acute'
  const baseRel = b > s ? 'wider' : 'narrower'
  const ariaLabel = hasDims
    ? `Triangle with two equal ${s} cm sides and a ${baseRel} ${b} cm base (${apexKind} top angle)`
    : 'Triangle with two equal sides'
  return { points, ariaLabel }
}

function buildIsoscelesTrapezoidPoints(top = 6, bot = 12, leg = 6): string {
  const halfDiff = (bot - top) / 2
  if (top <= 0 || bot <= top || leg <= halfDiff) {
    return '94,44 186,44 222,136 58,136'
  }
  const h = Math.sqrt(leg * leg - halfDiff * halfDiff)
  const scale = Math.min(184 / bot, 108 / h)
  const halfTop = (top * scale) / 2
  const halfBot = (bot * scale) / 2
  const drawH = h * scale
  const cx = 140
  const yTop = 90 - drawH / 2
  const yBot = 90 + drawH / 2
  return [
    fmtPt(cx - halfTop, yTop),
    fmtPt(cx + halfTop, yTop),
    fmtPt(cx + halfBot, yBot),
    fmtPt(cx - halfBot, yBot),
  ].join(' ')
}

function regularPolygonPoints(n: number, cx: number, cy: number, r: number): string {
  const pts: string[] = []
  // Start at top vertex for odd n (and flat top for even n >= 4) so symmetry reads naturally.
  const startAngle = n % 2 === 1 ? -Math.PI / 2 : -Math.PI / 2 + Math.PI / n
  for (let i = 0; i < n; i++) {
    const a = startAngle + (2 * Math.PI * i) / n
    const x = cx + r * Math.cos(a)
    const y = cy + r * Math.sin(a)
    pts.push(`${x.toFixed(1)},${y.toFixed(1)}`)
  }
  return pts.join(' ')
}

// Clean, geometrically accurate vector block letters on a 100x110 canvas centered at (140, 90)
// so symmetry properties never depend on system font metrics.
function renderBlockLetter(ch: string): ReactElement {
  const stroke = '#ffd479'
  const sw = 12
  const common = { fill: 'none', stroke, strokeWidth: sw, strokeLinecap: 'square' as const, strokeLinejoin: 'miter' as const }
  const round = { fill: 'none', stroke, strokeWidth: sw, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const }
  let body: ReactElement
  switch (ch) {
    case 'A':
      body = <g {...round}><path d="M 102 142 L 140 38 L 178 142" /><line x1="115" y1="108" x2="165" y2="108" /></g>
      break
    case 'B':
      body = <g {...round}><path d="M 106 38 L 106 142" /><path d="M 106 38 L 146 38 C 174 38 174 90 146 90 L 106 90" /><path d="M 106 90 L 146 90 C 174 90 174 142 146 142 L 106 142" /></g>
      break
    case 'C':
      body = <path {...round} d="M 174 56 C 156 32 104 34 104 90 C 104 146 156 148 174 124" />
      break
    case 'D':
      body = <path {...round} d="M 106 38 L 106 142 L 138 142 C 180 142 180 38 138 38 Z" />
      break
    case 'E':
      body = <g {...common}><path d="M 172 38 L 108 38 L 108 142 L 172 142" /><line x1="108" y1="90" x2="164" y2="90" /></g>
      break
    case 'F':
      body = <g {...common}><path d="M 172 38 L 110 38 L 110 142" /><line x1="110" y1="86" x2="160" y2="86" /></g>
      break
    case 'G':
      body = <path {...round} d="M 174 56 C 156 32 104 34 104 90 C 104 146 156 148 174 124 L 174 92 L 144 92" />
      break
    case 'H':
      body = <g {...common}><line x1="104" y1="38" x2="104" y2="142" /><line x1="176" y1="38" x2="176" y2="142" /><line x1="104" y1="90" x2="176" y2="90" /></g>
      break
    case 'I':
      body = <g {...common}><line x1="108" y1="38" x2="172" y2="38" /><line x1="140" y1="38" x2="140" y2="142" /><line x1="108" y1="142" x2="172" y2="142" /></g>
      break
    case 'J':
      body = <path {...round} d="M 164 38 L 164 114 C 164 144 120 146 108 122" />
      break
    case 'L':
      body = <path {...common} d="M 110 38 L 110 142 L 174 142" />
      break
    case 'M':
      body = <path {...round} d="M 98 142 L 98 38 L 140 96 L 182 38 L 182 142" />
      break
    case 'N':
      body = <path {...round} d="M 104 142 L 104 38 L 176 142 L 176 38" />
      break
    case 'O':
      body = <ellipse cx="140" cy="90" rx="34" ry="52" fill="none" stroke={stroke} strokeWidth={sw} />
      break
    case 'P':
      body = <g {...round}><line x1="108" y1="38" x2="108" y2="142" /><path d="M 108 38 L 148 38 C 176 38 176 92 148 92 L 108 92" /></g>
      break
    case 'R':
      body = <g {...round}><line x1="108" y1="38" x2="108" y2="142" /><path d="M 108 38 L 148 38 C 174 38 174 90 148 90 L 108 90" /><line x1="142" y1="90" x2="176" y2="142" /></g>
      break
    case 'S':
      body = <path {...round} d="M 170 52 C 158 34 110 34 108 62 C 106 88 174 92 172 118 C 170 146 122 146 108 128" />
      break
    case 'T':
      body = <g {...common}><line x1="98" y1="38" x2="182" y2="38" /><line x1="140" y1="38" x2="140" y2="142" /></g>
      break
    case 'U':
      body = <path {...round} d="M 104 38 L 104 104 C 104 144 176 144 176 104 L 176 38" />
      break
    case 'V':
      body = <path {...round} d="M 100 38 L 140 142 L 180 38" />
      break
    case 'W':
      body = <path {...round} d="M 92 38 L 114 142 L 140 78 L 166 142 L 188 38" />
      break
    case 'X':
      body = <g {...round}><line x1="104" y1="38" x2="176" y2="142" /><line x1="176" y1="38" x2="104" y2="142" /></g>
      break
    case 'Y':
      body = <g {...round}><path d="M 100 38 L 140 90 L 180 38" /><line x1="140" y1="90" x2="140" y2="142" /></g>
      break
    case 'Z':
      body = <path {...round} d="M 102 38 L 178 38 L 102 142 L 178 142" />
      break
    default:
      body = <text x="140" y="114" textAnchor="middle" fill={stroke} fontSize="88" fontWeight="700" fontFamily="system-ui, sans-serif">{ch}</text>
  }
  return body
}

export default function GeoShapeVisual({
  conceptId,
  question,
}: {
  conceptId: string
  question: string
}) {
  const figure = conceptId === 'geo.transform.symmetry'
    ? parseSymmetryFigure(question)
    : conceptId === 'geo.quad.types'
      ? parseQuadFigure(question)
      : null
  if (!figure) return null

  const fill = 'rgba(96, 165, 250, 0.18)'
  const stroke = '#9de9ff'
  const mark = '#ffd479'

  let shapeEl: ReactElement
  let ariaLabel = 'Geometry figure for this question'

  switch (figure.kind) {
    case 'regular':
      shapeEl = (
        <polygon
          points={regularPolygonPoints(figure.sides, 140, 90, 62)}
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = `Regular polygon with ${figure.sides} equal sides`
      break
    case 'rectangle':
      shapeEl = (
        <g>
          <rect x="58" y="46" width="164" height="88" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showRightAngles && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 58 60 L 72 60 L 72 46" />
              <path d="M 208 46 L 208 60 L 222 60" />
              <path d="M 58 120 L 72 120 L 72 134" />
              <path d="M 208 134 L 208 120 L 222 120" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Four-sided figure with longer horizontal sides and shorter vertical sides'
      break
    case 'square':
      shapeEl = figure.rotated ? (
        <g transform="rotate(45 140 90)">
          <rect x="94" y="44" width="92" height="92" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 94 58 L 108 58 L 108 44" />
              <path d="M 172 44 L 172 58 L 186 58" />
              <path d="M 94 122 L 108 122 L 108 136" />
              <path d="M 172 136 L 172 122 L 186 122" />
              <line x1="140" y1="38" x2="140" y2="50" />
              <line x1="140" y1="130" x2="140" y2="142" />
              <line x1="88" y1="90" x2="100" y2="90" />
              <line x1="180" y1="90" x2="192" y2="90" />
            </g>
          )}
        </g>
      ) : (
        <g>
          <rect x="86" y="36" width="108" height="108" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 86 50 L 100 50 L 100 36" />
              <path d="M 180 36 L 180 50 L 194 50" />
              <path d="M 86 130 L 100 130 L 100 144" />
              <path d="M 180 144 L 180 130 L 194 130" />
              <line x1="140" y1="30" x2="140" y2="42" />
              <line x1="140" y1="138" x2="140" y2="150" />
              <line x1="80" y1="90" x2="92" y2="90" />
              <line x1="188" y1="90" x2="200" y2="90" />
            </g>
          )}
        </g>
      )
      ariaLabel = figure.rotated ? 'Tilted four-sided figure with equal sides and right-angle marks' : 'Four-sided figure with equal sides and right corners'
      break
    case 'rhombus': {
      const acute = figure.acuteDeg ?? 60
      const geom = buildRhombusGeometry(acute)
      shapeEl = (
        <g>
          <polygon points={geom.points} fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showMarks && (
            <g stroke={mark} strokeWidth={2}>
              {geom.ticks.map((tk, idx) => (
                <line key={idx} x1={tk.x1.toFixed(1)} y1={tk.y1.toFixed(1)} x2={tk.x2.toFixed(1)} y2={tk.y2.toFixed(1)} />
              ))}
            </g>
          )}
        </g>
      )
      ariaLabel = `Slanted four-sided figure with four equal sides and ${acute}-degree and ${180 - acute}-degree angles`
      break
    }
    case 'parallelogram': {
      const geom = buildParallelogramGeometry(figure.longSide, figure.shortSide, figure.acuteDeg)
      const [tl, tr, br, bl] = geom.verts
      const topMidX = (tl[0] + tr[0]) / 2
      const botMidX = (bl[0] + br[0]) / 2
      const leftMid = [(tl[0] + bl[0]) / 2, (tl[1] + bl[1]) / 2]
      const rightMid = [(tr[0] + br[0]) / 2, (tr[1] + br[1]) / 2]
      const angleRad = Math.atan2(tl[1] - bl[1], tl[0] - bl[0])
      const chevron = (mx: number, my: number, dirRad: number, offset = 0) => {
        const cx = mx + Math.cos(dirRad) * offset
        const cy = my + Math.sin(dirRad) * offset
        const back = 7
        const spread = 0.65
        const x1 = cx - back * Math.cos(dirRad - spread)
        const y1 = cy - back * Math.sin(dirRad - spread)
        const x2 = cx - back * Math.cos(dirRad + spread)
        const y2 = cy - back * Math.sin(dirRad + spread)
        return `M ${x1.toFixed(1)} ${y1.toFixed(1)} L ${cx.toFixed(1)} ${cy.toFixed(1)} L ${x2.toFixed(1)} ${y2.toFixed(1)}`
      }
      shapeEl = (
        <g>
          <polygon points={geom.points} fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d={chevron(topMidX + 4, tl[1], 0)} />
              <path d={chevron(botMidX + 4, bl[1], 0)} />
              <path d={chevron(leftMid[0], leftMid[1], angleRad, -4)} />
              <path d={chevron(leftMid[0], leftMid[1], angleRad, 4)} />
              <path d={chevron(rightMid[0], rightMid[1], angleRad, -4)} />
              <path d={chevron(rightMid[0], rightMid[1], angleRad, 4)} />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Slanted four-sided figure with two pairs of parallel opposite sides of different lengths'
      break
    }
    case 'isosceles_trapezoid': {
      const pts = buildIsoscelesTrapezoidPoints(figure.top, figure.bot, figure.leg)
      shapeEl = (
        <polygon points={pts} fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Four-sided figure with two parallel horizontal bases and two equal slanted legs'
      break
    }
    case 'trapezoid':
      shapeEl = (
        <g>
          <polygon points="86,44 176,44 224,136 62,136" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showParallel && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 126 38 L 134 44 L 126 50" />
              <path d="M 138 130 L 146 136 L 138 142" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Four-sided figure with one pair of parallel horizontal sides'
      break
    case 'isosceles_triangle': {
      const tri = buildIsoscelesTriangleGeometry(figure.leg, figure.base)
      shapeEl = (
        <polygon points={tri.points} fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = tri.ariaLabel
      break
    }
    case 'scalene_triangle':
      shapeEl = (
        <polygon points="104,34 222,140 58,140" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Triangle with three unequal sides'
      break
    case 'kite':
      shapeEl = (
        <polygon points="140,24 196,74 140,156 84,74" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Four-sided figure with two short upper sides and two long lower sides'
      break
    case 'letter':
      shapeEl = renderBlockLetter(figure.ch)
      ariaLabel = `Block capital letter ${figure.ch}`
      break
  }

  return (
    <div
      className="mt-3 flex flex-col items-center rounded-lg border border-[#314870] bg-[#101b35] p-3"
      data-testid="geo-shape-visual"
    >
      <svg
        viewBox="0 0 280 180"
        className="w-full max-w-[280px] h-auto"
        role="img"
        aria-label={ariaLabel}
      >
        {shapeEl}
      </svg>
    </div>
  )
}
