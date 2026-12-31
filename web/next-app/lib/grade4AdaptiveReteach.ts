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
  plural: string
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

function normalizePlaceWord(raw?: string): string | undefined {
  if (!raw) return undefined
  const low = raw.trim().toLowerCase().replace(/\s+/g, '-')
  const hit = PLACE_NAMES.find(p => p.plural === low || p.singular === low)
  return hit?.plural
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
      plural: meta.plural,
      singular: meta.singular,
      value: d * meta.unit,
    })
  }
  return { display: formatWithCommas(num), parts }
}

function placeOfDigitInNumber(num: string, digit: string): string | undefined {
  const clean = num.replace(/,/g, '')
  const idx = clean.indexOf(digit)
  if (idx < 0) return undefined
  return PLACE_NAMES[clean.length - 1 - idx]?.plural
}

export function extractPlaceTarget(question: string): { rawNum: string; targetPlace?: string } | null {
  const inNumDigit = question.match(/in (?:the number )?(\d{1,3}(?:,\d{3})+|\d{2,7}),?\s+what is the value of (?:the )?(?:digit )?(\d)\b/i)
  if (inNumDigit) {
    return { rawNum: inNumDigit[1], targetPlace: placeOfDigitInNumber(inNumDigit[1], inNumDigit[2]) }
  }
  const valueOfDigit = question.match(/value of (?:the )?(?:digit )?(\d) in (?:the number )?(\d{1,3}(?:,\d{3})+|\d{2,7})/i)
  if (valueOfDigit) {
    return { rawNum: valueOfDigit[2], targetPlace: placeOfDigitInNumber(valueOfDigit[2], valueOfDigit[1]) }
  }
  const anyNum = question.match(/\b(\d{1,3}(?:,\d{3})+|\d{2,7})\b/)
  if (anyNum) {
    const namedPlace = question.match(/\b(millions|hundred[- ]thousands|ten[- ]thousands|thousands|hundreds|tens|ones)\b/i)
    return { rawNum: anyNum[1], targetPlace: normalizePlaceWord(namedPlace?.[1]) }
  }
  return null
}

function disjointPlaceCompanion(conceptId: string, question: string): { rawNum: string; targetPlace: string } {
  const extracted = extractPlaceTarget(question)
  const used = new Set(question.match(/\d/g) ?? [])
  const pool = ['5', '1', '4', '7', '2', '8', '3', '6', '9'].filter(d => !used.has(d))
  const pick = (n: number) => {
    const fallback = ['5', '2', '8', '4', '6', '1', '9']
    const out: string[] = []
    for (let i = 0; i < n; i += 1) {
      out.push(pool[i] ?? fallback[i % fallback.length])
    }
    return out.join('')
  }
  const placeIdx = extracted?.targetPlace
    ? PLACE_NAMES.findIndex(p => p.plural === extracted.targetPlace)
    : -1
  if (conceptId === 'arith.place.tens') {
    const targetPlace = extracted?.targetPlace === 'ones' ? 'ones' : 'tens'
    return { rawNum: pick(2), targetPlace }
  }
  const width = Math.max(3, placeIdx >= 0 ? placeIdx + 1 : 3)
  const targetPlace = extracted?.targetPlace ?? 'hundreds'
  return { rawNum: pick(Math.min(width, 7)), targetPlace }
}

function parseAddOrSub(question: string): { op: '+' | '-'; a: number; b: number } | null {
  const add = question.match(/([\d,]+)\s*(?:\+|plus)\s*([\d,]+)/i)
  if (add) {
    const a = Number(add[1].replace(/,/g, ''))
    const b = Number(add[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > 0 && b > 0) return { op: '+', a, b }
  }
  const sub = question.match(/([\d,]+)\s*(?:[-−]|minus)\s*([\d,]+)/i)
  if (sub) {
    const a = Number(sub[1].replace(/,/g, ''))
    const b = Number(sub[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > b && b > 0) return { op: '-', a, b }
  }
  return null
}

function parseMulOrDiv(question: string): { op: '*' | '/'; a: number; b: number } | null {
  const mul = question.match(/([\d,]+)\s*(?:\\times|[×x*]|times)\s*([\d,]+)/i)
  if (mul) {
    const a = Number(mul[1].replace(/,/g, ''))
    const b = Number(mul[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a > 1 && b > 1) return { op: '*', a, b }
  }
  const div = question.match(/([\d,]+)\s*(?:\\div|[÷]|divided by)\s*([\d,]+)/i)
  if (div) {
    const a = Number(div[1].replace(/,/g, ''))
    const b = Number(div[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && a >= b && b > 1) return { op: '/', a, b }
  }
  return null
}

interface EquivPrompt {
  num: number
  den: number
  direction: 'scale_down' | 'missing_denominator' | 'scale_up'
  target: number
}

function parseEquivalentPromptInfo(question: string): EquivPrompt | null {
  const frac = question.match(/(?:\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}|\b(\d+)\/(\d+)\b)/)
  if (!frac) return null
  const num = Number(frac[1] ?? frac[3])
  const den = Number(frac[2] ?? frac[4])
  if (!Number.isFinite(num) || !Number.isFinite(den) || num <= 0 || den <= 0) return null
  const smallerDen = question.match(/with smaller denominator\s+(\d+)/i)
  if (smallerDen) {
    const target = Number(smallerDen[1])
    if (target > 0 && target < den && den % target === 0) {
      return { num, den, direction: 'scale_down', target }
    }
  }
  const targetNum = question.match(/that has numerator\s+(\d+)/i)
  if (targetNum) {
    const target = Number(targetNum[1])
    if (target > num && target % num === 0) {
      return { num, den, direction: 'missing_denominator', target }
    }
  }
  const targetDen = question.match(/with denominator\s+(\d+)/i)
  if (targetDen) {
    const target = Number(targetDen[1])
    if (target > den && target % den === 0) {
      return { num, den, direction: 'scale_up', target }
    }
  }
  return null
}

/**
 * Prompt-aware Step-by-step check sentence so direction-sensitive tasks
 * (such as shrinking to a smaller denominator) never show contradicting rules.
 */
export function stepByStepSubgoal(conceptId: string, question: string, fallbackSubgoal?: string): string {
  if (conceptId === 'frac.basics.equivalent') {
    if (/with smaller denominator\s+\d+/i.test(question)) {
      return 'Divide both numerator and denominator by the same whole number to reach the smaller denominator.'
    }
    if (/that has numerator\s+\d+/i.test(question)) {
      return 'Find what whole number multiplies the starting numerator to reach the target numerator, then multiply the denominator by that same number.'
    }
    if (/with denominator\s+\d+/i.test(question)) {
      return 'Multiply both numerator and denominator by the same nonzero whole number to reach the target denominator.'
    }
  }
  const step = fallbackSubgoal?.trim() ?? ''
  return step && !/[.!?…]$/.test(step) ? step + '.' : step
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
  if (conceptId === 'frac.basics.equivalent') {
    if (/with smaller denominator\s+\d+/i.test(question)) {
      return {
        heading: 'Find the dividing factor first',
        body: 'To reach a smaller denominator, divide both the numerator and the denominator by the same whole number so the shaded amount stays equal.',
      }
    }
    if (/that has numerator\s+\d+/i.test(question)) {
      return {
        heading: 'Match the numerator multiplier first',
        body: 'Find what whole number multiplies the starting numerator to reach the target numerator, then multiply the denominator by that same number.',
      }
    }
    return {
      heading: 'Find the multiplying factor first',
      body: 'Find how many times the starting denominator fits into the target denominator, then multiply the numerator by that same whole number.',
    }
  }
  if (conceptId === 'frac.basics.parts') {
    const wantsNum = /numerator/i.test(question)
    return {
      heading: wantsNum ? 'Focus on the top number (numerator)' : 'Focus on the bottom number (denominator)',
      body: wantsNum
        ? 'The numerator sits on top of the fraction bar and tells how many equal parts are counted.'
        : 'The denominator sits below the fraction bar and tells how many equal parts make 1 whole.',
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
    dec.parts.find(p => target?.targetPlace && p.plural === target.targetPlace) ??
    dec.parts[0]
  const placeLabel = target?.targetPlace ?? targetPart.plural
  return {
    title: `Let’s build ${dec.display} together`,
    lines: dec.parts.map(p => `${p.digit} ${p.placeName} = ${formatWithCommas(p.value)}`),
    prompt: `Which digit tells us how many ${placeLabel} there are in ${dec.display}?`,
    expected: String(targetPart.digit),
    confirm: `Yes! ${targetPart.digit} is in the ${placeLabel} place, so its value is ${formatWithCommas(targetPart.value)}. Now try the next problem on your own.`,
    hint: `Look at the line for ${placeLabel}: the digit in front is ${targetPart.digit}.`,
  }
}

function buildAddSubReconstruction(conceptId: string, question: string, isActiveQuestion: boolean): GuidedReconstruction | null {
  if (isActiveQuestion) {
    if (conceptId.startsWith('arith.sub.')) {
      return {
        title: 'Let’s practice a subtraction trade with a small example',
        lines: [
          'Suppose a subtraction problem has 0 ones on top and needs to subtract 4 ones.',
          'Trade 1 ten (10 ones) into the ones column before subtracting.',
        ],
        prompt: 'After trading 1 ten into 0 ones, how many ones do you have before subtracting?',
        expected: '10',
        confirm: 'Yes! Trading 1 ten gives 10 ones so you can subtract cleanly. Now apply that trade step to your problem.',
        hint: '1 ten trades for 10 ones, so 0 + 10 = 10 ones.',
      }
    }
    return {
      title: 'Let’s practice an addition trade with a small example',
      lines: [
        'Suppose the ones column adds up to 14 ones.',
        'Every 10 ones trade into 1 ten in the next column.',
      ],
      prompt: 'When the ones column totals 14, how many tens do you trade to the tens column?',
      expected: '1',
      confirm: 'Yes! 14 ones = 1 ten and 4 ones, so you trade 1 ten. Now apply that step to your problem.',
      hint: '14 ones makes 1 ten with 4 ones left over, so trade 1 ten.',
    }
  }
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
      title: 'Let’s rebuild the subtraction trade step',
      lines: [
        `In ${formatWithCommas(addSub.a)} − ${formatWithCommas(addSub.b)}, we start with ${o1} ones and need to subtract ${o2} ones.`,
        'Trade 1 ten (10 ones) into the ones column.',
      ],
      prompt: `After trading 1 ten, how many ones do we have now (10 + ${o1})?`,
      expected: String(10 + o1),
      confirm: `Yes! 10 + ${o1} = ${10 + o1} ones, so now we can subtract ${o2}. Try the next problem on your own.`,
      hint: `Add the traded 10 ones to ${o1} ones: 10 + ${o1} = ${10 + o1}.`,
    }
  }
  return {
    title: 'Let’s subtract just the ones column first',
    lines: [`In ${formatWithCommas(addSub.a)} − ${formatWithCommas(addSub.b)}, the ones digits are ${o1} and ${o2}.`],
    prompt: `What is ${o1} − ${o2}?`,
    expected: String(o1 - o2),
    confirm: `Yes! ${o1} − ${o2} = ${o1 - o2}. Now move left to the tens column on the next problem.`,
    hint: `Start at ${o1} and count back ${o2}: ${o1} − ${o2} = ${o1 - o2}.`,
  }
}

function buildFractionPartsReconstruction(question: string): GuidedReconstruction {
  const wantsNum = /numerator/i.test(question)
  const used = new Set(question.match(/\d+/g) ?? [])
  const pairs: Array<[number, number]> = [[3, 5], [2, 7], [4, 9], [5, 8], [7, 10]]
  const [n, d] = pairs.find(([a, b]) => !used.has(String(a)) && !used.has(String(b))) ?? [3, 5]
  return {
    title: `Let’s check a quick example fraction (${n}/${d})`,
    lines: [
      'The numerator is the top number: it counts how many parts we have.',
      'The denominator is the bottom number: it tells how many equal parts make 1 whole.',
    ],
    prompt: wantsNum
      ? `In ${n}/${d}, which number is the numerator (top number)?`
      : `In ${n}/${d}, which number is the denominator (bottom number)?`,
    expected: String(wantsNum ? n : d),
    confirm: wantsNum
      ? `Yes! ${n} is on top, so ${n} is the numerator. Now check the top number on the next problem.`
      : `Yes! ${d} is on the bottom, so ${d} is the denominator. Now check the bottom number on the next problem.`,
    hint: wantsNum
      ? `Look above the fraction bar in ${n}/${d}: the top number is ${n}.`
      : `Look below the fraction bar in ${n}/${d}: the bottom number is ${d}.`,
  }
}

function buildEquivalentFractionReconstruction(question: string, isActiveQuestion: boolean): GuidedReconstruction | null {
  const info = parseEquivalentPromptInfo(question)
  if (!info) return null
  if (info.direction === 'scale_down') {
    const used = new Set(question.match(/\d+/g) ?? [])
    const comp: Array<[number, number, number]> = [[6, 10, 5], [4, 12, 3], [9, 15, 5], [8, 12, 3], [4, 8, 2], [6, 12, 4]]
    const [sn, sd, td] = isActiveQuestion
      ? (comp.find(([a, b, c]) => !used.has(String(a)) && !used.has(String(b)) && !used.has(String(c))) ?? [6, 10, 5])
      : [info.num, info.den, info.target]
    const factor = sd / td
    return {
      title: `Let’s find the dividing factor for ${sn}/${sd}`,
      lines: [
        `Start with denominator ${sd} and shrink it to smaller denominator ${td}.`,
        `Find the whole number that divides ${sd} down to ${td}, then divide ${sn} by that same number.`,
      ],
      prompt: `What whole number divides ${sd} down to ${td}?`,
      expected: String(factor),
      confirm: `Yes! ${sd} ÷ ${factor} = ${td}, so divide the top by ${factor} too. Now try the next problem on your own.`,
      hint: `Count how many ${td}s make ${sd}: ${sd} ÷ ${td} = ${factor}.`,
    }
  }
  if (info.direction === 'missing_denominator') {
    const used = new Set(question.match(/\d+/g) ?? [])
    const comp: Array<[number, number, number]> = [[2, 5, 6], [3, 4, 9], [2, 7, 8], [3, 5, 12]]
    const [sn, sd, tn] = isActiveQuestion
      ? (comp.find(([a, b, c]) => !used.has(String(a)) && !used.has(String(b)) && !used.has(String(c))) ?? [2, 5, 6])
      : [info.num, info.den, info.target]
    const factor = tn / sn
    return {
      title: `Let’s find the multiplying factor for ${sn}/${sd}`,
      lines: [
        `Start with numerator ${sn} and grow it to target numerator ${tn}.`,
        `Find the whole number that multiplies ${sn} to make ${tn}, then multiply ${sd} by that same number.`,
      ],
      prompt: `What whole number multiplies ${sn} to make ${tn}?`,
      expected: String(factor),
      confirm: `Yes! ${sn} × ${factor} = ${tn}, so multiply ${sd} by ${factor} too. Now try the next problem on your own.`,
      hint: `Divide the target numerator by the starting numerator: ${tn} ÷ ${sn} = ${factor}.`,
    }
  }
  const used = new Set(question.match(/\d+/g) ?? [])
  const comp: Array<[number, number, number]> = [[2, 5, 15], [3, 4, 16], [1, 3, 12], [2, 7, 14]]
  const [sn, sd, td] = isActiveQuestion
    ? (comp.find(([a, b, c]) => !used.has(String(a)) && !used.has(String(b)) && !used.has(String(c))) ?? [2, 5, 15])
    : [info.num, info.den, info.target]
  const factor = td / sd
  return {
    title: `Let’s find the multiplying factor for ${sn}/${sd}`,
    lines: [
      `Start with denominator ${sd} and grow it to denominator ${td}.`,
      `Find how many smaller pieces replace each 1/${sd}, then multiply ${sn} by that same number.`,
    ],
    prompt: `What whole number multiplies ${sd} to make ${td}?`,
    expected: String(factor),
    confirm: `Yes! ${sd} × ${factor} = ${td}, so multiply ${sn} by ${factor} too. Now try the next problem on your own.`,
    hint: `Divide the target denominator by the starting denominator: ${td} ÷ ${sd} = ${factor}.`,
  }
}

function buildDecimalReconstruction(question: string, isActiveQuestion: boolean): GuidedReconstruction | null {
  const decMatch = question.match(/\b(\d+)\.(\d)(\d)?\b/)
  if (!decMatch && !isActiveQuestion) return null
  const wantsHundredths = /hundredth/i.test(question) || (decMatch?.[3] !== undefined)
  if (isActiveQuestion) {
    const used = new Set(question.match(/\d/g) ?? [])
    const pool = ['3', '7', '2', '8', '4', '6', '1', '9'].filter(d => !used.has(d))
    const o = pool[0] ?? '3'
    const t = pool[1] ?? '7'
    const h = pool[2] ?? '4'
    const sample = wantsHundredths ? `${o}.${t}${h}` : `${o}.${t}`
    return {
      title: `Let’s check decimal places in ${sample}`,
      lines: [
        'The first digit after the decimal point is tenths.',
        'The second digit after the decimal point is hundredths.',
      ],
      prompt: wantsHundredths
        ? `In ${sample}, which digit is in the hundredths place?`
        : `In ${sample}, which digit is in the tenths place?`,
      expected: wantsHundredths ? h : t,
      confirm: wantsHundredths
        ? `Yes! ${h} is two places right of the decimal point (hundredths). Now check your problem.`
        : `Yes! ${t} is right after the decimal point (tenths). Now check your problem.`,
      hint: wantsHundredths
        ? `Count two places right of the decimal point in ${sample}: ${h}.`
        : `Look right after the decimal point in ${sample}: ${t}.`,
    }
  }
  const raw = decMatch![0]
  const tenths = decMatch![2]
  const hundredths = decMatch![3]
  const askHundredths = /hundredth/i.test(question) && hundredths !== undefined
  return {
    title: `Let’s check decimal places in ${raw}`,
    lines: [
      'The first digit right of the decimal point is tenths.',
      'The second digit right of the decimal point is hundredths.',
    ],
    prompt: askHundredths
      ? `Which digit is in the hundredths place of ${raw}?`
      : `Which digit is in the tenths place of ${raw}?`,
    expected: askHundredths ? hundredths! : tenths,
    confirm: askHundredths
      ? `Yes! ${hundredths} is in the hundredths place. Now try the next problem on your own.`
      : `Yes! ${tenths} is in the tenths place. Now try the next problem on your own.`,
    hint: askHundredths
      ? `The second digit after the decimal point in ${raw} is ${hundredths}.`
      : `The first digit after the decimal point in ${raw} is ${tenths}.`,
  }
}

function buildMulDivReconstruction(conceptId: string, question: string, isActiveQuestion: boolean): GuidedReconstruction | null {
  if (isActiveQuestion) {
    const used = new Set(question.match(/\d+/g) ?? [])
    if (conceptId.startsWith('arith.div.')) {
      const pairs: Array<[number, number]> = [[15, 5], [18, 6], [21, 7], [28, 4], [24, 3]]
      const [total, size] = pairs.find(([t, s]) => !used.has(String(t)) && !used.has(String(s))) ?? [15, 5]
      const groups = total / size
      return {
        title: 'Let’s practice equal groups with a small division example',
        lines: [`Suppose ${total} items are shared into equal groups of ${size}.`],
        prompt: `How many groups of ${size} make ${total}?`,
        expected: String(groups),
        confirm: `Yes! ${groups} × ${size} = ${total}. Use that same equal-groups thinking on your problem.`,
        hint: `Count by ${size}s until you reach ${total}: that takes ${groups} groups.`,
      }
    }
    if (conceptId.startsWith('arith.mult.')) {
      const samples = [24, 36, 42, 53, 67]
      const pick = samples.find(n => !used.has(String(n)) && !used.has(String(Math.floor(n / 10) * 10))) ?? 24
      const tensPart = Math.floor(pick / 10) * 10
      const onesPart = pick % 10
      return {
        title: 'Let’s practice splitting a two-digit number into tens and ones',
        lines: ['To multiply a bigger number, split it into its tens part and its ones part first.'],
        prompt: `When you split ${pick} into tens and ones, what is the tens part?`,
        expected: String(tensPart),
        confirm: `Yes! ${pick} = ${tensPart} + ${onesPart}. Split your factor into tens and ones the same way.`,
        hint: `The ${Math.floor(pick / 10)} in ${pick} stands for ${Math.floor(pick / 10)} tens, which is ${tensPart}.`,
      }
    }
    return null
  }
  const mulDiv = parseMulOrDiv(question)
  if (!mulDiv) return null
  if (mulDiv.op === '*') {
    const big = Math.max(mulDiv.a, mulDiv.b)
    const small = Math.min(mulDiv.a, mulDiv.b)
    const splitTarget =
      [big, small].find(
        n =>
          (n >= 1000 && n % 1000 > 0) ||
          (n >= 100 && n < 1000 && n % 100 > 0) ||
          (n >= 10 && n < 100 && n % 10 > 0),
      ) ?? null
    if (splitTarget !== null) {
      const other = splitTarget === big ? small : big
      if (splitTarget >= 1000) {
        const thousandsPart = Math.floor(splitTarget / 1000) * 1000
        const rest = splitTarget % 1000
        return {
          title: `Let’s split ${formatWithCommas(splitTarget)} before multiplying`,
          lines: [
            `Break ${formatWithCommas(splitTarget)} by place value before multiplying by ${formatWithCommas(other)}.`,
            `${formatWithCommas(splitTarget)} has a thousands part plus ${formatWithCommas(rest)}.`,
          ],
          prompt: `What is the thousands part of ${formatWithCommas(splitTarget)}?`,
          expected: String(thousandsPart),
          confirm: `Yes! ${formatWithCommas(splitTarget)} = ${formatWithCommas(thousandsPart)} + ${formatWithCommas(rest)}. Multiply each part separately and add them together.`,
          hint: `Keep the thousands value of ${formatWithCommas(splitTarget)} with zeros in the hundreds, tens and ones places: ${formatWithCommas(thousandsPart)}.`,
        }
      }
      if (splitTarget >= 100) {
        const hundredsPart = Math.floor(splitTarget / 100) * 100
        const rest = splitTarget % 100
        return {
          title: `Let’s split ${formatWithCommas(splitTarget)} before multiplying`,
          lines: [
            `Break ${formatWithCommas(splitTarget)} by place value before multiplying by ${formatWithCommas(other)}.`,
            `${formatWithCommas(splitTarget)} has a hundreds part plus ${rest}.`,
          ],
          prompt: `What is the hundreds part of ${formatWithCommas(splitTarget)}?`,
          expected: String(hundredsPart),
          confirm: `Yes! ${formatWithCommas(splitTarget)} = ${hundredsPart} + ${rest}. Multiply each part separately and add them together.`,
          hint: `Keep the hundreds value of ${formatWithCommas(splitTarget)} with zeros in the tens and ones places: ${hundredsPart}.`,
        }
      }
      const tensPart = Math.floor(splitTarget / 10) * 10
      const onesPart = splitTarget % 10
      return {
        title: `Let’s split ${splitTarget} before multiplying`,
        lines: [
          `Break ${splitTarget} into tens and ones before multiplying by ${other}.`,
          `${splitTarget} has ${onesPart} ones and a tens part.`,
        ],
        prompt: `What is the tens part of ${splitTarget}?`,
        expected: String(tensPart),
        confirm: `Yes! ${splitTarget} = ${tensPart} + ${onesPart}. Multiply each part separately and add them together.`,
        hint: `Keep the tens value of ${splitTarget} with a zero in the ones place: ${tensPart}.`,
      }
    }
    if (mulDiv.a > 1 && mulDiv.b > 2) {
      return {
        title: `Let’s warm up with ${mulDiv.a} × 2`,
        lines: [`Start with 2 equal groups of ${mulDiv.a} (${mulDiv.a} + ${mulDiv.a}).`],
        prompt: `What is ${mulDiv.a} × 2?`,
        expected: String(mulDiv.a * 2),
        confirm: `Yes! ${mulDiv.a} × 2 = ${mulDiv.a * 2}. Build up to ${mulDiv.b} groups from there.`,
        hint: `${mulDiv.a} + ${mulDiv.a} = ${mulDiv.a * 2}.`,
      }
    }
    return null
  }
  const d = mulDiv.b
  return {
    title: `Let’s warm up with equal groups of ${d}`,
    lines: [`Think of dividing by ${d} as counting how many groups of ${d} fit.`],
    prompt: `How many groups of ${d} make ${d * 2}?`,
    expected: '2',
    confirm: `Yes! 2 groups of ${d} make ${d * 2}. Now try the next problem on your own.`,
    hint: `${d} + ${d} = ${d * 2}, which is 2 groups.`,
  }
}

/**
 * Stage 3 adaptive reteaching (after 3+ consecutive misses in a section):
 * builds a short, ungraded guided reconstruction tied strictly to the missed
 * mathematical skill and operation. Returns null when no concrete numeric
 * sub-step applies so the UI renders an on-topic strategy check instead of an
 * unrelated exercise. Never submits to the server and never awards credit.
 */
export function buildGuidedReconstruction(conceptId: string, question: string, isActiveQuestion = false): GuidedReconstruction | null {
  if (conceptId.startsWith('arith.place.')) {
    return buildPlaceReconstruction(conceptId, question, isActiveQuestion)
  }
  if (conceptId.startsWith('arith.add.') || conceptId.startsWith('arith.sub.')) {
    return buildAddSubReconstruction(conceptId, question, isActiveQuestion)
  }
  if (conceptId === 'frac.basics.parts') {
    return buildFractionPartsReconstruction(question)
  }
  if (conceptId === 'frac.basics.equivalent') {
    return buildEquivalentFractionReconstruction(question, isActiveQuestion)
  }
  if (conceptId.startsWith('arith.dec.')) {
    return buildDecimalReconstruction(question, isActiveQuestion)
  }
  if (conceptId.startsWith('arith.mult.') || conceptId.startsWith('arith.div.')) {
    return buildMulDivReconstruction(conceptId, question, isActiveQuestion)
  }
  return null
}
