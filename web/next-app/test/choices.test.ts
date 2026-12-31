import { describe, it, expect } from 'vitest'
import { friendlyGraderFeedback, optionMathText, parseChoices, problemStem, stemWithoutChoices } from '../lib/choices'

it('distinguishes diagram data on resume while ignoring reordered choices', () => {
  for (const [a, b] of [
    ['Measure. [protractor:35,75]', 'Measure. [protractor:25,90]'],
    ['Scaled bar graph (votes): A 2, B 8. How many?', 'Scaled bar graph (votes): A 6, B 4. How many?'],
  ]) {
    expect(stemWithoutChoices(a)).toBe(stemWithoutChoices(b))
    expect(problemStem(a)).not.toBe(problemStem(b))
    expect(problemStem(a + '\n\nA) 2\n\nB) 6')).toBe(problemStem(a + '\n\nA) 6\n\nB) 2'))
  }
})

describe('parseChoices', () => {
  it('parses trailing "A) …" option blocks', () => {
    const q = 'Which shape?\n\nA) circle\n\nB) square\n\nC) triangle'
    expect(parseChoices(q)).toEqual([
      { letter: 'A', text: 'circle' },
      { letter: 'B', text: 'square' },
      { letter: 'C', text: 'triangle' },
    ])
  })

  it('returns null when there is no option list', () => {
    expect(parseChoices('Simplify: \\((5^2)^2\\)')).toBeNull()
    expect(parseChoices('2 + 2 = ?')).toBeNull()
  })

  it('returns null when letters are not sequential from A', () => {
    expect(parseChoices('Q\n\nA) x\n\nC) y')).toBeNull()
  })

  it('preserves math in option text', () => {
    const q = 'Pick one\n\nA) $x^2$\n\nB) $x^3$'
    expect(parseChoices(q)).toEqual([
      { letter: 'A', text: '$x^2$' },
      { letter: 'B', text: '$x^3$' },
    ])
  })
})

describe('stemWithoutChoices', () => {
  it('drops the option block the buttons already show', () => {
    const q = 'Which shape?\n\nA) circle\n\nB) square'
    expect(stemWithoutChoices(q)).toBe('Which shape?')
  })

  it('leaves a question with no options untouched', () => {
    const q = 'Simplify: \\((5^2)^2\\)'
    expect(stemWithoutChoices(q)).toBe(q)
  })

  it('keeps a multi-line stem that only mentions a letter in passing', () => {
    const q = 'Let A be the area.\nWhat is A?'
    expect(stemWithoutChoices(q)).toBe(q)
  })

  it('does not cut a stem whose list starts at B', () => {
    const q = 'Which?\n\nB) circle\n\nC) square'
    expect(stemWithoutChoices(q)).toBe(q)
  })
})

describe('optionMathText', () => {
  it('wraps bare LaTeX so it is not shown with backslashes', () => {
    expect(optionMathText('\\mathbb{Q} \\cap [2,9]')).toBe('\\(\\mathbb{Q} \\cap [2,9]\\)')
  })

  it('leaves prose and already-delimited math untouched', () => {
    expect(optionMathText('the set of integers')).toBe('the set of integers')
    expect(optionMathText('$x^2$')).toBe('$x^2$')
    expect(optionMathText('\\(x^2\\)')).toBe('\\(x^2\\)')
  })
})

describe('friendlyGraderFeedback', () => {
  it('replaces raw numeric parser error text only in Grade 4 family mode', () => {
    expect(friendlyGraderFeedback('Could not parse numeric values', true)).toMatch(/read as a number/i)
    expect(friendlyGraderFeedback('Could not parse numeric values', false)).toBe('Could not parse numeric values')
    expect(friendlyGraderFeedback('Not quite.', true)).toBe('Not quite.')
  })
})
