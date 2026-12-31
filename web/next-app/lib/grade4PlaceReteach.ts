import type { GuidedReconstruction, RepresentationShift } from './grade4AdaptiveReteach'

interface PlacePart {
  digit: number
  placeName: string
  plural: string
  singular: string
  value: number
}

export type PlaceComparisonInfo =
  | {
      kind: 'ratio_same'
      digit: number
      rawNum: string
      hiPlaceIdx: number
      loPlaceIdx: number
      steps: number
      ratio: number
    }
  | {
      kind: 'ratio_pair'
      digit: number
      bigRaw: string
      smallRaw: string
      hiPlaceIdx: number
      loPlaceIdx: number
      steps: number
      ratio: number
    }
  | {
      kind: 'ten_times_val'
      digit: number
      rawNum: string
      curPlaceIdx: number
      shiftedPlaceIdx: number
      curVal: number
      shiftedVal: number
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

export function parsePlaceComparisonPrompt(question: string): PlaceComparisonInfo | null {
  const same = question.match(/compare the two (\d)s in (\d{1,3}(?:,\d{3})+|\d{2,7})/i)
  if (same) {
    const digit = Number(same[1])
    const clean = same[2].replace(/,/g, '')
    const first = clean.indexOf(same[1])
    const last = clean.lastIndexOf(same[1])
    if (first >= 0 && last > first) {
      const hiPlaceIdx = clean.length - 1 - first
      const loPlaceIdx = clean.length - 1 - last
      const steps = hiPlaceIdx - loPlaceIdx
      if (hiPlaceIdx < PLACE_NAMES.length && steps >= 1 && steps <= 3) {
        return { kind: 'ratio_same', digit, rawNum: same[2], hiPlaceIdx, loPlaceIdx, steps, ratio: 10 ** steps }
      }
    }
  }
  const pair = question.match(/compare the digit (\d) in (\d{1,3}(?:,\d{3})+|\d{2,7}) and in (\d{1,3}(?:,\d{3})+|\d{2,7})/i)
  if (pair) {
    const digit = Number(pair[1])
    const cleanBig = pair[2].replace(/,/g, '')
    const cleanSmall = pair[3].replace(/,/g, '')
    const bigPos = cleanBig.indexOf(pair[1])
    const smallPos = cleanSmall.indexOf(pair[1])
    if (bigPos >= 0 && smallPos >= 0) {
      const hiPlaceIdx = cleanBig.length - 1 - bigPos
      const loPlaceIdx = cleanSmall.length - 1 - smallPos
      const steps = hiPlaceIdx - loPlaceIdx
      if (hiPlaceIdx < PLACE_NAMES.length && steps >= 1 && steps <= 3) {
        return {
          kind: 'ratio_pair',
          digit,
          bigRaw: pair[2],
          smallRaw: pair[3],
          hiPlaceIdx,
          loPlaceIdx,
          steps,
          ratio: 10 ** steps,
        }
      }
    }
  }
  const tenTimes = question.match(/in (\d{1,3}(?:,\d{3})+|\d{2,7}),?\s*what is the value of a digit (\d) that is 10 times as great/i)
  if (tenTimes) {
    const digit = Number(tenTimes[2])
    const clean = tenTimes[1].replace(/,/g, '')
    const pos = clean.indexOf(tenTimes[2])
    if (pos >= 0) {
      const curPlaceIdx = clean.length - 1 - pos
      const shiftedPlaceIdx = curPlaceIdx + 1
      if (shiftedPlaceIdx < PLACE_NAMES.length) {
        const curVal = digit * PLACE_NAMES[curPlaceIdx].unit
        return {
          kind: 'ten_times_val',
          digit,
          rawNum: tenTimes[1],
          curPlaceIdx,
          shiftedPlaceIdx,
          curVal,
          shiftedVal: curVal * 10,
        }
      }
    }
  }
  return null
}

export function extractPlaceTarget(question: string): { rawNum: string; targetPlace?: string } | null {
  if (parsePlaceComparisonPrompt(question)) return null
  if (/thousands period|which number has/i.test(question)) return null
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
    if (!namedPlace) return null
    return { rawNum: anyNum[1], targetPlace: normalizePlaceWord(namedPlace[1]) }
  }
  return null
}

function disjointPlaceCompanion(conceptId: string, question: string): { rawNum: string; targetPlace: string } | null {
  const extracted = extractPlaceTarget(question)
  if (!extracted?.targetPlace) return null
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
  const placeIdx = PLACE_NAMES.findIndex(p => p.plural === extracted.targetPlace)
  if (conceptId === 'arith.place.tens') {
    const targetPlace = extracted.targetPlace === 'ones' ? 'ones' : 'tens'
    return { rawNum: pick(2), targetPlace }
  }
  const width = Math.max(3, placeIdx >= 0 ? placeIdx + 1 : 3)
  return { rawNum: pick(Math.min(width, 7)), targetPlace: extracted.targetPlace }
}

function buildFourDigitWithTarget(
  targetDigit: number,
  targetIndicesFromRight: number[],
  usedDigits: Set<string>,
  avoidNumbers: Set<string>,
  offset = 0,
): string {
  const baseOrder = ['4', '7', '3', '8', '2', '6', '1', '9', '5']
  const rotated = [...baseOrder.slice(offset), ...baseOrder.slice(0, offset)]
  const dStr = String(targetDigit)
  const freshFillers = rotated.filter(d => d !== dStr && !usedDigits.has(d))
  const extraFillers = rotated.filter(d => d !== dStr && usedDigits.has(d))
  const fillers = [...freshFillers, ...extraFillers]
  const targetSet = new Set(targetIndicesFromRight)
  for (let shift = 0; shift < fillers.length; shift += 1) {
    const out: string[] = ['', '', '', '']
    let fi = shift
    for (let pos = 0; pos < 4; pos += 1) {
      const fromRight = 3 - pos
      if (targetSet.has(fromRight)) {
        out[pos] = dStr
      } else {
        out[pos] = fillers[fi % fillers.length]
        fi += 1
      }
    }
    const raw = out.join('')
    if (!avoidNumbers.has(raw)) return formatWithCommas(Number(raw))
  }
  return formatWithCommas(Number(`4${dStr}1${dStr}`))
}

function pickDisjointDigit(excludeDigit: number, usedDigits: Set<string>): number {
  const order = [7, 4, 3, 8, 2, 6, 5, 9]
  const unused = order.find(d => d !== excludeDigit && !usedDigits.has(String(d)))
  if (unused !== undefined) return unused
  return order.find(d => d !== excludeDigit) ?? 7
}

function buildTenTimesReconstruction(
  info: Extract<PlaceComparisonInfo, { kind: 'ten_times_val' }>,
  question: string,
  isActiveQuestion: boolean,
): GuidedReconstruction {
  const curPlace = PLACE_NAMES[info.curPlaceIdx].plural
  const shiftedPlace = PLACE_NAMES[info.shiftedPlaceIdx].plural
  if (isActiveQuestion) {
    const used = new Set(question.match(/\d/g) ?? [])
    const cd = pickDisjointDigit(info.digit, used)
    const compDisp = buildFourDigitWithTarget(cd, [info.curPlaceIdx], used, new Set([info.rawNum.replace(/,/g, '')]))
    const compCur = cd * PLACE_NAMES[info.curPlaceIdx].unit
    const compShift = compCur * 10
    return {
      title: `Let’s practice a 10× shift with a different number (${compDisp})`,
      lines: [
        `In ${compDisp}, the ${cd} sits in the ${curPlace} place, so its value is ${formatWithCommas(compCur)}.`,
        `Moving one place left to the ${shiftedPlace} place multiplies its value by 10.`,
      ],
      prompt: `In ${compDisp}, what is the value of a digit ${cd} that is 10 times as great as the ${cd} shown?`,
      expected: String(compShift),
      confirm: `Yes! Shifting ${cd} one place left from the ${curPlace} place to the ${shiftedPlace} place gives ${formatWithCommas(compCur)} × 10 = ${formatWithCommas(compShift)}. Use that same one-place shift on your problem.`,
      hint: `Start with ${formatWithCommas(compCur)} in the ${curPlace} place and multiply by 10: ${formatWithCommas(compCur)} × 10 = ${formatWithCommas(compShift)}.`,
    }
  }
  const disp = formatWithCommas(Number(info.rawNum.replace(/,/g, '')))
  return {
    title: `Let’s shift the ${info.digit} in ${disp} one place left`,
    lines: [
      `In ${disp}, the ${info.digit} sits in the ${curPlace} place, so its value is ${formatWithCommas(info.curVal)}.`,
      `One place left of the ${curPlace} place is the ${shiftedPlace} place, which multiplies the value by 10.`,
    ],
    prompt: `What is 10 times the value of the ${info.digit} in ${disp} (${formatWithCommas(info.curVal)} × 10)?`,
    expected: String(info.shiftedVal),
    confirm: `Yes! Shifting ${info.digit} one place left from the ${curPlace} place to the ${shiftedPlace} place gives ${formatWithCommas(info.curVal)} × 10 = ${formatWithCommas(info.shiftedVal)}. Now try the next problem on your own.`,
    hint: `Multiply ${formatWithCommas(info.curVal)} by 10: shifting one place left adds one zero, giving ${formatWithCommas(info.shiftedVal)}.`,
  }
}

function buildRatioReconstruction(
  info: Extract<PlaceComparisonInfo, { kind: 'ratio_same' | 'ratio_pair' }>,
  question: string,
  isActiveQuestion: boolean,
): GuidedReconstruction {
  if (isActiveQuestion) {
    const used = new Set(question.match(/\d/g) ?? [])
    const cd = pickDisjointDigit(info.digit, used)
    const compSteps = info.steps === 1 ? 2 : 1
    const compRatio = compSteps === 1 ? 10 : 100
    const compHiIdx = compSteps === 2 ? 2 : 1
    const compLoIdx = 0
    const hiPlace = PLACE_NAMES[compHiIdx].plural
    const loPlace = PLACE_NAMES[compLoIdx].plural
    const hiVal = cd * PLACE_NAMES[compHiIdx].unit
    const loVal = cd * PLACE_NAMES[compLoIdx].unit
    const stepWord = compSteps === 1 ? 'place' : 'places'
    const stepLabel = compSteps === 1 ? 'step' : 'steps'
    if (info.kind === 'ratio_same') {
      const avoid = new Set([info.rawNum.replace(/,/g, '')])
      const compDisp = buildFourDigitWithTarget(cd, [compHiIdx, compLoIdx], used, avoid)
      return {
        title: `Let’s practice comparing matching digits in a different number (${compDisp})`,
        lines: [
          `In ${compDisp}, the left ${cd} sits in the ${hiPlace} place (${formatWithCommas(hiVal)}).`,
          `The right ${cd} sits in the ${loPlace} place (${formatWithCommas(loVal)}).`,
          'Each place left multiplies the value by 10 (1 step = 10, 2 steps = 100, 3 steps = 1,000).',
        ],
        prompt: `In ${compDisp}, how many times as great is ${formatWithCommas(hiVal)} as ${formatWithCommas(loVal)}?`,
        expected: String(compRatio),
        confirm: `Yes! Moving ${compSteps} ${stepWord} left from the ${loPlace} place to the ${hiPlace} place makes ${formatWithCommas(hiVal)} equal to ${formatWithCommas(compRatio)} times ${formatWithCommas(loVal)}. Now count the place steps on your problem.`,
        hint: `Count the place steps from ${loPlace} to ${hiPlace}: ${compSteps} ${stepLabel} left gives ${formatWithCommas(compRatio)}.`,
      }
    }
    const avoid = new Set([info.bigRaw.replace(/,/g, ''), info.smallRaw.replace(/,/g, '')])
    const bigDisp = buildFourDigitWithTarget(cd, [compHiIdx], used, avoid, 0)
    avoid.add(bigDisp.replace(/,/g, ''))
    const smallDisp = buildFourDigitWithTarget(cd, [compLoIdx], used, avoid, 3)
    return {
      title: `Let’s practice comparing the digit ${cd} across two different numbers`,
      lines: [
        `In ${bigDisp}, the ${cd} sits in the ${hiPlace} place (${formatWithCommas(hiVal)}).`,
        `In ${smallDisp}, the ${cd} sits in the ${loPlace} place (${formatWithCommas(loVal)}).`,
        'Each place left multiplies the value by 10 (1 step = 10, 2 steps = 100, 3 steps = 1,000).',
      ],
      prompt: `How many times as great is ${formatWithCommas(hiVal)} as ${formatWithCommas(loVal)}?`,
      expected: String(compRatio),
      confirm: `Yes! Moving ${compSteps} ${stepWord} left from the ${loPlace} place to the ${hiPlace} place makes ${formatWithCommas(hiVal)} equal to ${formatWithCommas(compRatio)} times ${formatWithCommas(loVal)}. Now compare the places in your problem.`,
      hint: `Count the place steps from ${loPlace} to ${hiPlace}: ${compSteps} ${stepLabel} left gives ${formatWithCommas(compRatio)}.`,
    }
  }
  const hiPlace = PLACE_NAMES[info.hiPlaceIdx].plural
  const loPlace = PLACE_NAMES[info.loPlaceIdx].plural
  const hiVal = info.digit * PLACE_NAMES[info.hiPlaceIdx].unit
  const loVal = info.digit * PLACE_NAMES[info.loPlaceIdx].unit
  const stepWord = info.steps === 1 ? 'place' : 'places'
  const stepLabel = info.steps === 1 ? 'step' : 'steps'
  const lines =
    info.kind === 'ratio_same'
      ? [
          `Left ${info.digit}: ${hiPlace} place = ${formatWithCommas(hiVal)}.`,
          `Right ${info.digit}: ${loPlace} place = ${formatWithCommas(loVal)}.`,
          'Each place left multiplies the value by 10 (1 step = 10, 2 steps = 100, 3 steps = 1,000).',
        ]
      : [
          `In ${formatWithCommas(Number(info.bigRaw.replace(/,/g, '')))}, the ${info.digit} sits in the ${hiPlace} place (${formatWithCommas(hiVal)}).`,
          `In ${formatWithCommas(Number(info.smallRaw.replace(/,/g, '')))}, the ${info.digit} sits in the ${loPlace} place (${formatWithCommas(loVal)}).`,
          'Each place left multiplies the value by 10 (1 step = 10, 2 steps = 100, 3 steps = 1,000).',
        ]
  const title =
    info.kind === 'ratio_same'
      ? `Let’s compare the two ${info.digit}s in ${formatWithCommas(Number(info.rawNum.replace(/,/g, '')))}`
      : `Let’s compare the ${info.digit} in ${formatWithCommas(Number(info.bigRaw.replace(/,/g, '')))} and ${formatWithCommas(Number(info.smallRaw.replace(/,/g, '')))}`
  return {
    title,
    lines,
    prompt: `How many times as great is ${formatWithCommas(hiVal)} as ${formatWithCommas(loVal)}?`,
    expected: String(info.ratio),
    confirm: `Yes! Moving ${info.steps} ${stepWord} left from the ${loPlace} place to the ${hiPlace} place makes ${formatWithCommas(hiVal)} equal to ${formatWithCommas(info.ratio)} times ${formatWithCommas(loVal)}. Now try the next problem on your own.`,
    hint: `From the ${loPlace} place to the ${hiPlace} place is ${info.steps} ${stepLabel} left, so the ratio is ${formatWithCommas(info.ratio)}.`,
  }
}

export function buildPlaceShift(question: string, isActiveQuestion: boolean): RepresentationShift {
  const cmp = parsePlaceComparisonPrompt(question)
  if (cmp?.kind === 'ten_times_val') {
    if (isActiveQuestion) {
      return {
        heading: 'Shift the asked digit one place left',
        body: 'First find the value of the asked digit where it sits now, then shift it one column left (multiply by 10).',
      }
    }
    const disp = formatWithCommas(Number(cmp.rawNum.replace(/,/g, '')))
    const curPlace = PLACE_NAMES[cmp.curPlaceIdx].plural
    const shiftedPlace = PLACE_NAMES[cmp.shiftedPlaceIdx].plural
    return {
      heading: 'Shift the asked digit one place left',
      body: `In ${disp}, the ${cmp.digit} sits in the ${curPlace} place (${formatWithCommas(cmp.curVal)}). Moving one place left to the ${shiftedPlace} place multiplies its value by 10 (${formatWithCommas(cmp.curVal)} × 10 = ${formatWithCommas(cmp.shiftedVal)}).`,
    }
  }
  if (cmp) {
    if (isActiveQuestion) {
      return {
        heading: 'Count the place-value steps between the two matching digits',
        body: 'Find the place column of each matching digit, then count how many places left the greater one sits. Each step left multiplies by 10.',
      }
    }
    const hiPlace = PLACE_NAMES[cmp.hiPlaceIdx].plural
    const loPlace = PLACE_NAMES[cmp.loPlaceIdx].plural
    const hiVal = cmp.digit * PLACE_NAMES[cmp.hiPlaceIdx].unit
    const loVal = cmp.digit * PLACE_NAMES[cmp.loPlaceIdx].unit
    const detail =
      cmp.kind === 'ratio_same'
        ? `In ${formatWithCommas(Number(cmp.rawNum.replace(/,/g, '')))}, the left ${cmp.digit} is in the ${hiPlace} place (${formatWithCommas(hiVal)}) and the right ${cmp.digit} is in the ${loPlace} place (${formatWithCommas(loVal)}).`
        : `In ${formatWithCommas(Number(cmp.bigRaw.replace(/,/g, '')))}, the ${cmp.digit} is in the ${hiPlace} place (${formatWithCommas(hiVal)}). In ${formatWithCommas(Number(cmp.smallRaw.replace(/,/g, '')))}, the ${cmp.digit} is in the ${loPlace} place (${formatWithCommas(loVal)}).`
    return {
      heading: `Count the place-value steps between the two ${cmp.digit}s`,
      body: `${detail} Count how many places left the greater value sits: each place left multiplies by 10.`,
    }
  }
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

export function buildPlaceReconstruction(
  conceptId: string,
  question: string,
  isActiveQuestion: boolean,
): GuidedReconstruction | null {
  const cmp = parsePlaceComparisonPrompt(question)
  if (cmp?.kind === 'ten_times_val') {
    return buildTenTimesReconstruction(cmp, question, isActiveQuestion)
  }
  if (cmp) {
    return buildRatioReconstruction(cmp, question, isActiveQuestion)
  }
  const target = isActiveQuestion ? disjointPlaceCompanion(conceptId, question) : extractPlaceTarget(question)
  if (!target?.targetPlace) return null
  const dec = decomposeWholeNumber(target.rawNum)
  if (!dec || dec.parts.length < 2) return null
  const targetPart = dec.parts.find(p => p.plural === target.targetPlace)
  if (!targetPart) return null
  const placeLabel = target.targetPlace
  return {
    title: `Let’s build ${dec.display} together`,
    lines: dec.parts.map(p => `${p.digit} ${p.placeName} = ${formatWithCommas(p.value)}`),
    prompt: `Which digit tells us how many ${placeLabel} there are in ${dec.display}?`,
    expected: String(targetPart.digit),
    confirm: `Yes! ${targetPart.digit} is in the ${placeLabel} place, so its value is ${formatWithCommas(targetPart.value)}. Now try the next problem on your own.`,
    hint: `Look at the line for ${placeLabel}: the digit in front is ${targetPart.digit}.`,
  }
}
