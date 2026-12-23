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
  | { kind: 'exact_triangle'; angles?: [number, number, number]; sides?: [number, number, number]; rotatedLeft?: boolean }
  | { kind: 'angle_turn'; deg: number; tiltDeg?: number }
  | { kind: 'plus_sign' }
  | { kind: 'five_star' }
  | { kind: 'six_star' }
  | { kind: 'semicircle' }
  | { kind: 'arrow_right' }
  | { kind: 'heart' }
  | { kind: 'clover4' }
  | { kind: 'crescent' }
  | { kind: 'bowtie' }
  | { kind: 'stadium' }
  | { kind: 'teardrop' }
  | { kind: 'oval' }
  | { kind: 'pinwheel' }
  | { kind: 'right_isosceles' }
  | { kind: 'kite' }
  | { kind: 'letter'; ch: string }
  | { kind: 'l_shape'; topW: number; leftH: number; botW: number; rightH: number }
  | { kind: 'compare_rects'; labelA: string; l1: number; w1: number; labelB: string; l2: number; w2: number; unit: string }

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
  if (low.includes('plus sign')) return { kind: 'plus_sign' }
  if (low.includes('five-pointed star')) return { kind: 'five_star' }
  if (low.includes('six-pointed star')) return { kind: 'six_star' }
  if (low.includes('semicircle') && !low.includes('stadium')) return { kind: 'semicircle' }
  if (low.includes('arrow sign')) return { kind: 'arrow_right' }
  if (low.includes('heart outline')) return { kind: 'heart' }
  if (low.includes('four-leaf clover')) return { kind: 'clover4' }
  if (low.includes('crescent moon')) return { kind: 'crescent' }
  if (low.includes('bowtie outline')) return { kind: 'bowtie' }
  if (low.includes('stadium shape')) return { kind: 'stadium' }
  if (low.includes('teardrop outline')) return { kind: 'teardrop' }
  if (low.includes('oval outline')) return { kind: 'oval' }
  if (low.includes('pinwheel outline')) return { kind: 'pinwheel' }
  if (low.includes('right isosceles triangle')) return { kind: 'right_isosceles' }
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
    low.startsWith('why does ') ||
    low.includes('one 90-degree') ||
    low.includes('at least one 90-degree') ||
    low.includes('other three corners') ||
    low.includes('what must it be')
  ) {
    return null
  }
  if (low.includes('hung from one corner') || low.includes('45 degrees')) {
    return { kind: 'square', rotated: true, showMarks: true }
  }
  if (low.includes('exactly one pair of parallel') || (low.includes('parallel top and bottom bases') && low.includes('not parallel'))) {
    return { kind: 'trapezoid', showParallel: true }
  }
  const adjEq = stem.match(/adjacent sides of (\d+)\s*(?:cm|m)\s+and\s+(\d+)\s*(?:cm|m)/i)
  const hasEqualAdjacent = Boolean(adjEq && adjEq[1] === adjEq[2])
  if (((low.includes('four equal') || low.includes('4 equal')) || hasEqualAdjacent) && (low.includes('four right') || low.includes('4 right') || low.includes('90-degree'))) {
    return { kind: 'square', showMarks: true }
  }
  if ((low.includes('four equal') || low.includes('4 equal')) && (low.includes('no right') || low.includes('slanted') || parseAcuteAngle(stem) !== undefined)) {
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
    case 'K':
      body = <g {...round}><line x1="108" y1="38" x2="108" y2="142" /><line x1="108" y1="90" x2="174" y2="38" /><line x1="108" y1="90" x2="174" y2="142" /></g>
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
    case 'Q':
      body = <g {...round}><ellipse cx="140" cy="90" rx="34" ry="52" fill="none" stroke={stroke} strokeWidth={sw} /><line x1="154" y1="118" x2="180" y2="144" /></g>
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

function parseTriangleFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()
  if (low.includes('can a triangle') || low.includes('can an equilateral') || low.includes('what must be true')) {
    return null
  }
  const sideM = stem.match(/(?:side lengths|unequal sides\s*\()\s*(\d+)\s*(?:cm|m|in|ft),\s*(\d+)\s*(?:cm|m|in|ft)\s+and\s+(\d+)\s*(?:cm|m|in|ft)/i)
  if (sideM) {
    const a = Number(sideM[1])
    const b = Number(sideM[2])
    const c = Number(sideM[3])
    if (a + b > c && a + c > b && b + c > a) {
      return { kind: 'exact_triangle', sides: [a, b, c] }
    }
  }
  const ang3 = stem.match(/angles(?:\s+measuring|\s+of)\s+(\d+)(?:\s*degrees)?,\s*(\d+)(?:\s*degrees)?\s+and\s+(\d+)\s*degrees/i)
  if (ang3) {
    const a = Number(ang3[1])
    const b = Number(ang3[2])
    const c = Number(ang3[3])
    if (a > 0 && b > 0 && c > 0 && a + b + c === 180) {
      return { kind: 'exact_triangle', angles: [a, b, c] }
    }
  }
  const rotM = stem.match(/90-degree corner points toward the left.*?(\d+)\s*degrees\s+and\s+(\d+)\s*degrees/i)
  if (rotM) {
    return { kind: 'exact_triangle', angles: [90, Number(rotM[1]), Number(rotM[2])], rotatedLeft: true }
  }
  if (/three equal\s+\d+\s*(?:cm|m|in|ft)\s+sides/i.test(stem)) {
    return { kind: 'exact_triangle', angles: [60, 60, 60] }
  }
  const isoAng = stem.match(/two equal sides and one\s+(?:angle measuring\s+)?(\d+)(?:-degree|\s*degrees)/i)
  if (isoAng) {
    const apex = Number(isoAng[1])
    if (apex > 0 && apex < 180) {
      const baseAng = (180 - apex) / 2
      return { kind: 'exact_triangle', angles: [apex, baseAng, baseAng] }
    }
  }
  const scalAng = stem.match(/three unequal sides and one\s+(\d+)(?:-degree|\s*degrees)/i)
  if (scalAng) {
    const big = Number(scalAng[1])
    if (big > 90 && big < 170) {
      const rem = 180 - big
      const a = Math.max(10, Math.round(rem * 0.38))
      const b = rem - a
      if (a !== b && a > 0 && b > 0) {
        return { kind: 'exact_triangle', angles: [big, a, b] }
      }
    }
  }
  return null
}

function parseAreaFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const lM = stem.match(
    /top width(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:a\s+)?left height(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:a\s+)?bottom width(?:\s+of|:)\s*(\d+)\s*feet[\.,\s]+(?:and\s+a\s+)?right height(?:\s+of|:)\s*(\d+)\s*feet/i,
  )
  if (lM) {
    const topW = Number(lM[1])
    const leftH = Number(lM[2])
    const botW = Number(lM[3])
    const rightH = Number(lM[4])
    if (topW > 0 && leftH > rightH && rightH > 0 && botW > topW) {
      return { kind: 'l_shape', topW, leftH, botW, rightH }
    }
  }
  const cmpM = stem.match(
    /(Garden|Patio) A is (\d+)\s*(m|ft) by (\d+)\s*(?:m|ft) and (?:Garden|Patio) B is (\d+)\s*(?:m|ft) by (\d+)\s*(?:m|ft)/i,
  )
  if (cmpM) {
    const kindWord = cmpM[1]
    const l1 = Number(cmpM[2])
    const unit = cmpM[3]
    const w1 = Number(cmpM[4])
    const l2 = Number(cmpM[5])
    const w2 = Number(cmpM[6])
    if (l1 > 0 && w1 > 0 && l2 > 0 && w2 > 0) {
      return { kind: 'compare_rects', labelA: `${kindWord} A`, l1, w1, labelB: `${kindWord} B`, l2, w2, unit }
    }
  }
  return null
}

function parseAngleFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()
  if (!low.includes('what type of angle')) return null
  const tiltDeg = low.includes('tilted') ? 30 : undefined
  const degM = stem.match(/\b(\d{1,3})(?:-degree|\s*degrees?)\b/i)
  if (degM) {
    const d = Number(degM[1])
    if (d > 0 && d <= 180) return { kind: 'angle_turn', deg: d, tiltDeg }
  }
  if (low.includes('quarter turn') || low.includes('one quarter of a full turn')) return { kind: 'angle_turn', deg: 90, tiltDeg }
  if (low.includes('half turn')) return { kind: 'angle_turn', deg: 180, tiltDeg }
  return null
}

function buildExactTrianglePoints(
  angles?: [number, number, number],
  sides?: [number, number, number],
  rotatedLeft?: boolean,
): string {
  // Compute triangle side lengths (a, b, c) where c sits along the base.
  let a = 1
  let b = 1
  let c = 1
  if (sides) {
    const sorted = [...sides].sort((x, y) => x - y)
    a = sorted[0]
    b = sorted[1]
    c = sorted[2]
  } else if (angles) {
    const rad = angles.map(d => (d * Math.PI) / 180)
    const raw = [Math.sin(rad[0]), Math.sin(rad[1]), Math.sin(rad[2])].sort((x, y) => x - y)
    a = raw[0]
    b = raw[1]
    c = raw[2]
  }
  // Place vertex A at (0,0), vertex B at (c,0), vertex C at (x, -y) using law of cosines.
  const cosA = Math.max(-0.99, Math.min(0.99, (b * b + c * c - a * a) / (2 * b * c)))
  const sinA = Math.sqrt(Math.max(0.01, 1 - cosA * cosA))
  let pts: [number, number][] = [
    [0, 0],
    [c, 0],
    [b * cosA, -b * sinA],
  ]
  if (rotatedLeft) {
    // Rotate -90 deg (counter-clockwise in SVG y-down coords) so the 90-deg vertex C points clearly toward the left.
    const th = -Math.PI / 2
    pts = pts.map(([x, y]) => [x * Math.cos(th) - y * Math.sin(th), x * Math.sin(th) + y * Math.cos(th)])
  }
  const xs = pts.map(p => p[0])
  const ys = pts.map(p => p[1])
  const minX = Math.min(...xs)
  const maxX = Math.max(...xs)
  const minY = Math.min(...ys)
  const maxY = Math.max(...ys)
  const spanX = Math.max(0.01, maxX - minX)
  const spanY = Math.max(0.01, maxY - minY)
  const scale = Math.min(184 / spanX, 118 / spanY)
  const w = spanX * scale
  const h = spanY * scale
  const ox = (280 - w) / 2 - minX * scale
  const oy = (180 - h) / 2 - minY * scale
  return pts.map(([x, y]) => `${(ox + x * scale).toFixed(1)},${(oy + y * scale).toFixed(1)}`).join(' ')
}

function starPolygonPoints(cx: number, cy: number, outerR: number, innerR: number, points = 5): string {
  const pts: string[] = []
  const total = points * 2
  for (let i = 0; i < total; i++) {
    const r = i % 2 === 0 ? outerR : innerR
    const angle = -Math.PI / 2 + (i * Math.PI) / points
    pts.push(`${(cx + r * Math.cos(angle)).toFixed(1)},${(cy + r * Math.sin(angle)).toFixed(1)}`)
  }
  return pts.join(' ')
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
      : conceptId === 'geo.triangle.types'
        ? parseTriangleFigure(question)
        : conceptId === 'geo.basic.angles'
          ? parseAngleFigure(question)
          : conceptId === 'geo.quad.area'
            ? parseAreaFigure(question)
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
    case 'exact_triangle':
      shapeEl = (
        <polygon
          points={buildExactTrianglePoints(figure.angles, figure.sides, figure.rotatedLeft)}
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Triangle with three straight sides'
      break
    case 'angle_turn': {
      const baseDeg = figure.tiltDeg ?? 0
      const vx = figure.deg >= 120 || baseDeg > 0 ? 140 : 96
      const vy = baseDeg > 0 ? 122 : 132
      const rLen = baseDeg > 0 ? 80 : 92
      const rad1 = (baseDeg * Math.PI) / 180
      const rad2 = ((baseDeg + figure.deg) * Math.PI) / 180
      const x1 = vx + rLen * Math.cos(rad1)
      const y1 = vy - rLen * Math.sin(rad1)
      const x2 = vx + rLen * Math.cos(rad2)
      const y2 = vy - rLen * Math.sin(rad2)
      const arcR = 30
      const ax1 = vx + arcR * Math.cos(rad1)
      const ay1 = vy - arcR * Math.sin(rad1)
      const ax2 = vx + arcR * Math.cos(rad2)
      const ay2 = vy - arcR * Math.sin(rad2)
      const largeArc = figure.deg > 180 ? 1 : 0
      shapeEl = (
        <g>
          <path
            d={`M ${ax1.toFixed(1)} ${ay1.toFixed(1)} A ${arcR} ${arcR} 0 ${largeArc} 0 ${ax2.toFixed(1)} ${ay2.toFixed(1)}`}
            fill="none"
            stroke={mark}
            strokeWidth={2.5}
          />
          <line x1={vx} y1={vy} x2={x1.toFixed(1)} y2={y1.toFixed(1)} stroke={stroke} strokeWidth={3.5} strokeLinecap="round" />
          <line x1={vx} y1={vy} x2={x2.toFixed(1)} y2={y2.toFixed(1)} stroke={stroke} strokeWidth={3.5} strokeLinecap="round" />
          <circle cx={vx} cy={vy} r={4.5} fill={mark} />
        </g>
      )
      ariaLabel = 'Two rays meeting at a vertex to show an angle opening'
      break
    }
    case 'plus_sign':
      shapeEl = (
        <polygon
          points="120,32 160,32 160,70 198,70 198,110 160,110 160,148 120,148 120,110 82,110 82,70 120,70"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Plus sign with four equal square arms'
      break
    case 'five_star':
      shapeEl = (
        <polygon
          points={starPolygonPoints(140, 94, 62, 25, 5)}
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Regular five-pointed star'
      break
    case 'six_star':
      shapeEl = (
        <polygon
          points={starPolygonPoints(140, 90, 62, 32, 6)}
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Regular six-pointed star'
      break
    case 'semicircle':
      shapeEl = (
        <path d="M 76 122 A 64 64 0 0 1 204 122 Z" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Semicircle outline'
      break
    case 'arrow_right':
      shapeEl = (
        <polygon
          points="64,72 152,72 152,46 218,90 152,134 152,108 64,108"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Right-pointing arrow sign'
      break
    case 'heart':
      shapeEl = (
        <path
          d="M 140 144 C 140 144 76 106 76 68 C 76 46 94 34 112 34 C 126 34 136 44 140 54 C 144 44 154 34 168 34 C 186 34 204 46 204 68 C 204 106 140 144 140 144 Z"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Heart outline with two matching rounded lobes'
      break
    case 'clover4':
      shapeEl = (
        <g fill={fill} stroke={stroke} strokeWidth={3}>
          <circle cx="140" cy="58" r="24" />
          <circle cx="140" cy="122" r="24" />
          <circle cx="108" cy="90" r="24" />
          <circle cx="172" cy="90" r="24" />
        </g>
      )
      ariaLabel = 'Four-leaf clover outline with four identical equally spaced leaves'
      break
    case 'crescent':
      shapeEl = (
        <path
          d="M 164 38 A 56 56 0 1 0 164 142 A 54 54 0 1 1 164 38 Z"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Crescent moon outline with two matching pointed tips'
      break
    case 'bowtie':
      shapeEl = (
        <polygon
          points="72,44 140,90 208,44 208,136 140,90 72,136"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Bowtie outline with two matching triangles meeting at the center'
      break
    case 'stadium':
      shapeEl = (
        <rect
          x="64"
          y="54"
          width="152"
          height="72"
          rx="36"
          ry="36"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
        />
      )
      ariaLabel = 'Stadium outline with two equal straight sides and matching semicircles'
      break
    case 'teardrop':
      shapeEl = (
        <path
          d="M 140 32 C 140 32 184 82 184 112 A 44 44 0 1 1 96 112 C 96 82 140 32 140 32 Z"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = 'Teardrop outline with one rounded curve and a centered top tip'
      break
    case 'oval':
      shapeEl = (
        <ellipse
          cx="140"
          cy="90"
          rx="76"
          ry="44"
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
        />
      )
      ariaLabel = 'Smooth oval outline longer than it is wide'
      break
    case 'pinwheel':
      shapeEl = (
        <g fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round">
          <path d="M 140 90 Q 140 42 182 48 Q 162 72 140 90 Z" />
          <path d="M 140 90 Q 188 90 182 132 Q 158 112 140 90 Z" />
          <path d="M 140 90 Q 140 138 98 132 Q 118 108 140 90 Z" />
          <path d="M 140 90 Q 92 90 98 48 Q 122 68 140 90 Z" />
        </g>
      )
      ariaLabel = 'Pinwheel outline with four curved blades turning in the same direction'
      break
    case 'right_isosceles':
      shapeEl = (
        <polygon points="88,142 88,42 188,142" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Triangle with two equal perpendicular legs'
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
    case 'l_shape': {
      const maxW = 166
      const maxH = 104
      const scale = Math.min(maxW / figure.botW, maxH / figure.leftH)
      const pw = figure.botW * scale
      const ph = figure.leftH * scale
      const tw = figure.topW * scale
      const rh = figure.rightH * scale
      const x0 = 140 - pw / 2
      const y0 = 90 - ph / 2
      const stepY = y0 + (ph - rh)
      const pts = [
        `${x0.toFixed(1)},${y0.toFixed(1)}`,
        `${(x0 + tw).toFixed(1)},${y0.toFixed(1)}`,
        `${(x0 + tw).toFixed(1)},${stepY.toFixed(1)}`,
        `${(x0 + pw).toFixed(1)},${stepY.toFixed(1)}`,
        `${(x0 + pw).toFixed(1)},${(y0 + ph).toFixed(1)}`,
        `${x0.toFixed(1)},${(y0 + ph).toFixed(1)}`,
      ].join(' ')
      shapeEl = (
        <g>
          <polygon points={pts} fill={fill} stroke={stroke} strokeWidth={2.8} strokeLinejoin="miter" />
          <path d={`M ${x0} ${y0 + ph - 10} L ${x0 + 10} ${y0 + ph - 10} L ${x0 + 10} ${y0 + ph}`} fill="none" stroke={mark} strokeWidth={1.6} />
          <text x={x0 + tw / 2} y={y0 - 8} textAnchor="middle" fill="#fff9ec" fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.topW} ft`}</text>
          <text x={x0 - 8} y={y0 + ph / 2 + 4} textAnchor="end" fill="#fff9ec" fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.leftH} ft`}</text>
          <text x={x0 + pw / 2} y={y0 + ph + 16} textAnchor="middle" fill="#fff9ec" fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.botW} ft`}</text>
          <text x={x0 + pw + 8} y={stepY + rh / 2 + 4} textAnchor="start" fill="#fff9ec" fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.rightH} ft`}</text>
        </g>
      )
      ariaLabel = `L-shaped figure with top width ${figure.topW} feet, left height ${figure.leftH} feet, bottom width ${figure.botW} feet and right height ${figure.rightH} feet`
      break
    }
    case 'compare_rects': {
      const maxDim = Math.max(figure.l1, figure.w1, figure.l2, figure.w2)
      const scale = Math.min(66 / maxDim, 64 / Math.max(figure.w1, figure.w2))
      const rw1 = figure.l1 * scale
      const rh1 = figure.w1 * scale
      const rw2 = figure.l2 * scale
      const rh2 = figure.w2 * scale
      const x1 = 80 - rw1 / 2
      const y1 = 96 - rh1 / 2
      const x2 = 200 - rw2 / 2
      const y2 = 96 - rh2 / 2
      shapeEl = (
        <g>
          <text x="80" y="24" textAnchor="middle" fill={mark} fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{figure.labelA}</text>
          <rect x={x1} y={y1} width={rw1} height={rh1} fill={fill} stroke={stroke} strokeWidth={2.5} />
          <text x={80} y={y1 + rh1 + 15} textAnchor="middle" fill="#fff9ec" fontSize="10.5" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.l1} ${figure.unit}`}</text>
          <text x={x1 - 5} y={y1 + rh1 / 2 + 4} textAnchor="end" fill="#fff9ec" fontSize="10.5" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.w1} ${figure.unit}`}</text>

          <text x="200" y="24" textAnchor="middle" fill="#7ee7c4" fontSize="11" fontWeight="700" fontFamily="ui-monospace, monospace">{figure.labelB}</text>
          <rect x={x2} y={y2} width={rw2} height={rh2} fill="rgba(126, 231, 196, 0.16)" stroke="#7ee7c4" strokeWidth={2.5} />
          <text x={200} y={y2 + rh2 + 15} textAnchor="middle" fill="#fff9ec" fontSize="10.5" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.l2} ${figure.unit}`}</text>
          <text x={x2 + rw2 + 5} y={y2 + rh2 / 2 + 4} textAnchor="start" fill="#fff9ec" fontSize="10.5" fontWeight="700" fontFamily="ui-monospace, monospace">{`${figure.w2} ${figure.unit}`}</text>
        </g>
      )
      ariaLabel = `Two rectangles side by side: ${figure.labelA} measuring ${figure.l1} by ${figure.w1} ${figure.unit} and ${figure.labelB} measuring ${figure.l2} by ${figure.w2} ${figure.unit}`
      break
    }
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
