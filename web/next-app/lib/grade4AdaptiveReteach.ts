export interface RepresentationShift {
  heading: string
  body: string
}

export interface GuidedReconstruction {
  title: string
  lines: string[]
  prompt: string
  expected: string
  confirm: string
  hint: string
}

interface PlacePart {
  digit: number
  placeName: string
  singular: string
  value: number
}

const PLACE_NAMES: Array<{ plural: string; singular: string; unit: number }> = [
  { plural: 'ones', singular: 'one', unit: 1 },
  { plural: 'tens', singular: 'ten', unit: 10 },
  { plural: 'hundreds', singular: 'hundred', unit: 100 },
  { plural: 'thousands', singular: 'thousand', unit: 1000 },
  { plural: 'ten-thousands', singular: 'ten-thousand', unit: 10000 },
  { plural: 'hundred-thousands', singular: 'hundred-thousand', unit: 100000 },
  { plural: 'millions', singular: 'million', unit: 1000000 },
]

function formatWithCommas(n: number): string {
  return Math.trunc(n).toLocaleString('en-US')
}

function decomposeWholeNumber(raw: string): { display: string; parts: PlacePart[] } | null {
  const digits = raw.replace(/,/g, '')
  if (!/^\d{2,7}$/.test(digits)) return null
  const num = Number(digits)
  if (!Number.isFinite(num) || num <= 0) return null
  const parts: PlacePart[] = []
  for (let i = 0; i < digits.length; i += 1) {
    const posFromRight = digits.length - 1 - i
    const meta = PLACE_NAMES[posFromRight]
    if (!meta) continue
    const d = Number(digits[i])
    parts.push({
      digit: d,
      placeName: d === 1 ? meta.singular : meta.plural,
      singular: meta.singular,
      value: d * meta.unit,
    })
  }
  return { display: formatWithCommas(num), parts }
}

function extractPlaceTarget(question: string): { rawNum: string; targetPlace?: string } | null {
  const valueOf = question.match(/value of (?:the )?(\d) in ([\d,]{2,9})/i)
  if (valueOf) {
    const d = valueOf[1]
    const num = valueOf[2]
    const clean = num.replace(/,/g, '')
    const idx = clean.indexOf(d)
    if (idx >= 0) {
      const pos = clean.length - 1 - idx
      return { rawNum: num, targetPlace: PLACE_NAMES[pos]?.plural }
    }
    return { rawNum: num }
  }
  const anyNum = question.match(/\b(\d{1,3}(?:,\d{3})+|\d{2,7})\b/)
  if (anyNum) {
    const namedPlace = question.match(/\b(millions|hundred-thousands|ten-thousands|thousands|hundreds|tens|ones)\b/i)
    return { rawNum: anyNum[1], targetPlace: namedPlace?.[1]?.toLowerCase() }
  }
  return null
}

function disjointPlaceCompanion(conceptId: string, question: string): { rawNum: string; targetPlace: string } {
  const used = new Set((question.match(/\d/g) ?? []))
  const pool = ['5', '1', '4', '7', '2', '8', '3', '6', '9'].filter(d => !used.has(d))
  const pick = (n: number) => {
    const fallback = ['5', '2', '8', '4']
    const out: string[] = []
    for (let i = 0; i < n; i += 1) {
      out.push(pool[i] ?? fallback[i])
    }
    return out.join('')
  }
  if (conceptId === 'arith.place.tens') {
    return { rawNum: pick(2), targetPlace: 'tens' }
  }
  return { rawNum: pick(3), targetPlace: 'hundreds' }
}

function parseAddOrSub(question: string): { op: '+' | '-'; a: number; b: number } | null {
  const add = question.match(/([\d,]+)\s*\+\s*([\d,]+)/)
  if (add) {
    const a = Number(add[1].replace(/,/g, ''))
    const b = Number(add[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > 0 && b > 0) return { op: '+', a, b }
  }
  const sub = question.match(/([\d,]+)\s*[-−]\s*([\d,]+)/)
  if (sub) {
    const a = Number(sub[1].replace(/,/g, ''))
    const b = Number(sub[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > b && b > 0) return { op: '-', a, b }
  }
  return null
}

function parseMulOrDiv(question: string): { op: '*' | '/'; a: number; b: number } | null {
  const mul = question.match(/([\d,]+)\s*(?:\\times|[×x*])\s*([\d,]+)/i)
  if (mul) {
    const a = Number(mul[1].replace(/,/g, ''))
    const b = Number(mul[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > 1 && b > 1) return { op: '*', a, b }
  }
  const div = question.match(/([\d,]+)\s*(?:\\div|[÷])\s*([\d,]+)/i)
  if (div) {
    const a = Number(div[1].replace(/,/g, ''))
    const b = Number(div[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a >= b && b > 1) return { op: '/', a, b }
  }
  return null
}

/**
 * Stage 2 adaptive reteaching (after 2 consecutive misses in a section):
 * shifts the representation or isolates the single hard step of the missed item.
 */
export function buildRepresentationShift(conceptId: string, question: string, isActiveQuestion = false): RepresentationShift {
  if (conceptId.startsWith('arith.place.')) {
    const target = isActiveQuestion ? null : extractPlaceTarget(question)
    const dec = target ? decomposeWholeNumber(target.rawNum) : null
    if (dec && dec.parts.length >= 2) {
      const cols = dec.parts.map(p => `${p.digit} ${p.placeName} (${formatWithCommas(p.value)})`).join(', ')
      return {
        heading: 'Look at it in a place-value chart',
        body: `Break ${dec.display} by column: ${cols}. Find only the column the question asks about before writing the value.`,
      }
    }
    return {
      heading: 'Look at it in a place-value chart',
      body: 'Write the number with ones on the right, then tens, hundreds and thousands moving left. Match the asked digit to its column.',
    }
  }
  if (conceptId.startsWith('arith.add.') || conceptId.startsWith('arith.sub.')) {
    const expr = isActiveQuestion ? null : parseAddOrSub(question)
    if (expr && expr.op === '+') {
      const onesA = expr.a % 10
      const onesB = expr.b % 10
      if (onesA + onesB >= 10) {
        return {
          heading: 'Isolate the ones column first',
          body: `For ${formatWithCommas(expr.a)} + ${formatWithCommas(expr.b)}, start only with the ones: ${onesA} + ${onesB} = ${onesA + onesB}. Keep ${(onesA + onesB) % 10} ones and trade 1 ten to the tens column.`,
        }
      }
    }
    if (expr && expr.op === '-') {
      const onesA = expr.a % 10
      const onesB = expr.b % 10
      if (onesA < onesB) {
        return {
          heading: 'Isolate the trade before subtracting',
          body: `For ${formatWithCommas(expr.a)} − ${formatWithCommas(expr.b)}, look only at the ones first: ${onesA} is smaller than ${onesB}, so trade 1 ten for 10 ones (${onesA + 10} ones) before subtracting.`,
        }
      }
    }
    return {
      heading: 'Line up one column at a time',
      body: 'Stack the numbers by place value and check whether the ones or tens need a trade before moving left.',
    }
  }
  if (conceptId.startsWith('arith.mult.') || conceptId.startsWith('arith.factor.')) {
    return {
      heading: 'Break into smaller parts',
      body: 'Split the larger number into tens and ones (or equal groups), solve each smaller part separately and then combine the parts.',
    }
  }
  if (conceptId.startsWith('arith.div.')) {
    return {
      heading: 'Picture equal groups and leftovers',
      body: 'Find the biggest friendly multiple of the divisor that fits without going over, subtract it and check how many are left.',
    }
  }
  if (conceptId.startsWith('frac.') || conceptId.startsWith('arith.dec.')) {
    return {
      heading: 'Picture the size of one equal part',
      body: 'First check how many equal parts make 1 whole (the denominator or place-value step size), then count how many of those parts are named.',
    }
  }
  return {
    heading: 'Break the problem into one small step',
    body: 'Find the exact quantity being asked for, label what each given number stands for and solve just the first step before combining.',
  }
}

function buildPlaceReconstruction(conceptId: string, question: string, isActiveQuestion: boolean): GuidedReconstruction | null {
  const target = isActiveQuestion ? disjointPlaceCompanion(conceptId, question) : extractPlaceTarget(question)
  const dec = target ? decomposeWholeNumber(target.rawNum) : null
  if (!dec || dec.parts.length < 2) return null
  const targetPart =
    dec.parts.find(p => target?.targetPlace && (p.placeName === target.targetPlace || `${p.singular}s` === target.targetPlace)) ??
    dec.parts[0]
  const placeLabel = target?.targetPlace ?? targetPart.placeName
  return {
    title: `Let’s build ${dec.display} together`,
    lines: dec.parts.map(p => `${p.digit} ${p.placeName} = ${formatWithCommas(p.value)}`),
    prompt: `Which digit tells us how many ${placeLabel} there are in ${dec.display}?`,
    expected: String(targetPart.digit),
    confirm: `Yes! ${targetPart.digit} is in the ${placeLabel} place, so its value is ${formatWithCommas(targetPart.value)}. Now try the next problem on your own.`,
    hint: `Look at the line for ${placeLabel}: the digit in front is ${targetPart.digit}.`,
  }
}

function buildAddSubReconstruction(question: string): GuidedReconstruction | null {
  const addSub = parseAddOrSub(question)
  if (!addSub) return null
  const o1 = addSub.a % 10
  const o2 = addSub.b % 10
  if (addSub.op === '+') {
    const sum = o1 + o2
    if (sum >= 10) {
      return {
        title: 'Let’s rebuild the trade step with smaller numbers',
        lines: [`Ones column: ${o1} + ${o2} = ${sum}`, `${sum} ones = 1 ten and ${sum % 10} ones`],
        prompt: 'How many tens do we trade to the tens column?',
        expected: '1',
        confirm: `Yes! We trade 1 ten and keep ${sum % 10} ones. Now try the next problem on your own.`,
        hint: '10 ones make 1 ten, so we trade 1 ten to the tens column.',
      }
    }
    return {
      title: 'Let’s add just the ones column first',
      lines: [`Ones digits: ${o1} and ${o2}`],
      prompt: `What is ${o1} + ${o2}?`,
      expected: String(sum),
      confirm: `Yes! ${o1} + ${o2} = ${sum}. Now try the next problem on your own.`,
      hint: `Count on from ${o1}: ${o1} + ${o2} = ${sum}.`,
    }
  }
  if (o1 < o2) {
    return {
      title: 'Let’s rebuild the trade step with smaller numbers',
      lines: [
        `We start with ${o1} ones and need to subtract ${o2} ones.`,
        'Trade 1 ten (10 ones) into the ones place.',
      ],
      prompt: `After trading 1 ten, how many ones do we have now (10 + ${o1})?`,
      expected: String(10 + o1),
      confirm: `Yes! 10 + ${o1} = ${10 + o1} ones, so now we can subtract ${o2}. Try the next problem on your own.`,
      hint: `Add the traded 10 ones to ${o1} ones: 10 + ${o1} = ${10 + o1}.`,
    }
  }
  return null
}

function buildDecimalFractionReconstruction(conceptId: string, question: string): GuidedReconstruction | null {
  const decMatch = question.match(/\b(\d+)\.(\d)(\d)?\b/)
  if (conceptId.startsWith('arith.dec.') && decMatch) {
    const raw = decMatch[0]
    const tenths = decMatch[2]
    const hundredths = decMatch[3]
    const lines = hundredths !== undefined
      ? [`In ${raw}: ones = ${decMatch[1]}, tenths = ${tenths}, hundredths = ${hundredths}.`]
      : [`In ${raw}: ones = ${decMatch[1]}, tenths = ${tenths}.`]
    return {
      title: `Let’s break ${raw} into decimal places`,
      lines,
      prompt: `Which digit is in the tenths place of ${raw}?`,
      expected: tenths,
      confirm: `Yes! ${tenths} is right after the decimal point in the tenths place. Now try the next problem on your own.`,
      hint: `The tenths place is the first digit after the decimal point: ${tenths}.`,
    }
  }
  const fracMatch = question.match(/(?:\\frac\{(\d+)\}\{(\d+)\}|\b(\d+)\/(\d+)\b)/)
  if ((conceptId.startsWith('frac.') || conceptId.startsWith('arith.dec.')) && fracMatch) {
    const num = fracMatch[1] ?? fracMatch[3]
    const den = fracMatch[2] ?? fracMatch[4]
    return {
      title: `Let’s check the parts of ${num}/${den}`,
      lines: [
        `Top number (numerator) = ${num} parts counted`,
        `Bottom number (denominator) = ${den} equal parts in 1 whole`,
      ],
      prompt: `How many equal parts make 1 whole in ${num}/${den}?`,
      expected: den,
      confirm: `Yes! ${den} equal parts make 1 whole. Now try the next problem on your own.`,
      hint: `The bottom number (denominator) is ${den}.`,
    }
  }
  return null
}

function buildMulDivReconstruction(question: string): GuidedReconstruction | null {
  const mulDiv = parseMulOrDiv(question)
  if (!mulDiv) return null
  if (mulDiv.op === '*') {
    const small = Math.min(mulDiv.a, mulDiv.b, 9)
    return {
      title: 'Let’s warm up with an easier tens product',
      lines: [`Multiply ${small} by 10 first (add one place value shift).`],
      prompt: `What is ${small} × 10?`,
      expected: String(small * 10),
      confirm: `Yes! ${small} × 10 = ${small * 10}. Use that same place-value idea on the next problem.`,
      hint: `${small} groups of 10 is ${small * 10}.`,
    }
  }
  const d = mulDiv.b
  return {
    title: 'Let’s warm up with an equal-groups step',
    lines: [`Each equal group has ${d}. Two equal groups make ${d * 2}.`],
    prompt: `How many groups of ${d} fit inside ${d * 2}?`,
    expected: '2',
    confirm: `Yes! 2 groups of ${d} make ${d * 2}. Now try the next problem on your own.`,
    hint: `${d} + ${d} = ${d * 2}, which is 2 groups.`,
  }
}

/**
 * Stage 3 adaptive reteaching (after 3+ consecutive misses in a section):
 * builds a short, ungraded guided reconstruction using concrete decomposed steps.
 * Never submits to the server and never awards independent credit.
 */
export function buildGuidedReconstruction(conceptId: string, question: string, isActiveQuestion = false): GuidedReconstruction {
  if (conceptId.startsWith('arith.place.')) {
    const place = buildPlaceReconstruction(conceptId, question, isActiveQuestion)
    if (place) return place
  }
  if (!isActiveQuestion && (conceptId.startsWith('arith.add.') || conceptId.startsWith('arith.sub.'))) {
    const addSub = buildAddSubReconstruction(question)
    if (addSub) return addSub
  }
  if (!isActiveQuestion && (conceptId.startsWith('arith.dec.') || conceptId.startsWith('frac.'))) {
    const decFrac = buildDecimalFractionReconstruction(conceptId, question)
    if (decFrac) return decFrac
  }
  if (!isActiveQuestion && (conceptId.startsWith('arith.mult.') || conceptId.startsWith('arith.div.') || conceptId.startsWith('arith.factor.'))) {
    const mulDiv = buildMulDivReconstruction(question)
    if (mulDiv) return mulDiv
  }
  return {
    title: 'Let’s work one easy example together',
    lines: ['Suppose 1 pack holds 4 items.', '2 packs hold 4 + 4 items.'],
    prompt: 'How many items are in 2 packs of 4?',
    expected: '8',
    confirm: 'Yes! 2 packs of 4 make 8. Use that same thinking on the next problem.',
    hint: '4 + 4 = 8.',
  }
}
