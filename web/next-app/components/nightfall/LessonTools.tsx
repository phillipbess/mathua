'use client'

import { useCallback, useEffect, useLayoutEffect, useRef, useState, useSyncExternalStore } from 'react'
import {
  isNightfallReadAloudEnabled,
  subscribeNightfallReadAloud,
} from '../../lib/nightfallReadAloud'
import styles from './LessonTools.module.css'

const fractionNames = new Map([
  ['2', 'half'], ['3', 'third'], ['4', 'fourth'], ['5', 'fifth'], ['6', 'sixth'],
  ['8', 'eighth'], ['10', 'tenth'], ['12', 'twelfth'], ['100', 'hundredth'],
])

function spokenFraction(_: string, top: string, bottom: string): string {
  const name = fractionNames.get(bottom)
  if (!name) return `${top} over ${bottom}`
  if (top === '1') return `1 ${name}`
  return `${top} ${name === 'half' ? 'halves' : name + 's'}`
}

function spokenPrice(_: string, whole: string, part?: string, bill?: string): string {
  const cents = Number(part || 0)
  if (bill && !cents) return `${whole} dollar bill`
  const dollars = `${whole} dollar${whole === '1' ? '' : 's'}`
  if (!cents) return dollars
  return `${whole === '0' ? '' : dollars + ' and '}${cents} cent${cents === 1 ? '' : 's'}${bill ?? ''}`
}

// Grader hints are plain text. Mark a literal price for the same reader
// that handles escaped currency in lesson copy. Keep math delimiters on
// decimal tasks and leave the displayed hint untouched.
export function cueForSpeech(conceptId: string, cue: string): string {
  return conceptId === 'arith.money.change' ? cue.replace(/(?<!\\)\$(?=\d+\.\d{2}\b)/g, '\\$') : cue
}

const speechUnits = new Map([
  ['m', 'meter'], ['km', 'kilometer'], ['cm', 'centimeter'], ['kg', 'kilogram'],
  ['g', 'gram'], ['L', 'liter'], ['mL', 'milliliter'], ['hr', 'hour'], ['min', 'minute'],
  ['sec', 'second'], ['lb', 'pound'], ['oz', 'ounce'], ['yd', 'yard'],
])

function spokenUnit(_: string, count: string, unit: string): string {
  const single = count === '1'
  if (count === '?') count = 'how many'
  if (unit === 'ft' || unit === 'sq ft') {
    return `${count} ${unit === 'ft' ? '' : 'square '}${single ? 'foot' : 'feet'}`
  }
  return `${count} ${speechUnits.get(unit)}${single ? '' : 's'}`
}

// Use only the text supplied by the current card. Strip the lesson's Markdown
// and expand its math notation before interpreting individual operator symbols.
function lessonSpeechText(raw: string): string {
  return raw
    .replaceAll('**', '')
    .replace(/(^|[\s:(])\*([^\s*][^*\n]*?)\*(?=$|[\s.,?!:)])/g, '$1$2')
    .replace(/->|→/g, ' to ')
    .replaceAll('`', '')
    .replace(/^\s*-\s+/gm, ' ')
    .replaceAll('{,}', ',')
    .replace(/\\\$(\d+(?:,\d{3})*)(?:\.(\d{2}))?(\s+bill\b)?/gi, spokenPrice)
    .replace(/(\d+)\s*(?=\\frac\{)/g, '$1 and ')
    .replace(/\\frac\{(\d+)\}\{(\d+)\}/g, spokenFraction)
    .replace(/\\frac\{([^{}]+)\}\{([^{}]+)\}/g, ' start fraction $1 over $2 end fraction ')
    .replace(/(\d+)\s+(?=\d+\/\d+)/g, '$1 and ')
    .replace(/(\d+)\/(\d+)/g, spokenFraction)
    .replace(/\\text\{\s*R\s*\}/g, ' remainder ')
    .replace(/\\text\{\s*in\s*\}/g, ' inches ')
    .replace(/\\text\{([^{}]*)\}/g, ' $1 ')
    .replaceAll('\\mathbf', '')
    .replace(/[{}]/g, '')
    .replace(/\^?\\circ\b|°/g, ' degrees ')
    .replace(/(?:\\_)+/g, ' blank ')
    .replaceAll('\\ldots', ' and so on ')
    .replaceAll('\\%', ' percent ')
    .replaceAll('\\to', ' to ')
    .replace(/\\ge\b|≥/g, ' is greater than or equal to ')
    .replace(/\\le\b|≤/g, ' is less than or equal to ')
    .replaceAll('<', ' is less than ')
    .replaceAll('>', ' is greater than ')
    .replaceAll('¢', ' cents ')
    .replace(/\b1 degrees\b/g, '1 degree')
    .replace(/\b1 cents\b/g, '1 cent')
}

export function formatSpokenPrompt(raw: string, unit?: string): string {
  const cleaned = lessonSpeechText(raw)
    .replaceAll('\\(', ' ')
    .replaceAll('\\)', ' ')
    .replaceAll('\\[', ' ')
    .replaceAll('\\]', ' ')
    .replaceAll('$', ' ')
    // Units can be outside the math span ($43$ sq ft). Expand only after
    // removing its delimiters. Plain "in" is a unit in a conversion row,
    // while "the 4 in the tens place" must keep its preposition.
    .replace(/(\b\d+\s+ft\s*=\s*\d+)\s+in\b/g, '$1 inches')
    .replace(/(?<![\d.])1\s+inches\b/g, '1 inch')
    .replace(/(\b[0-9][\d,]*(?:\.\d+)?|\?)\s+(m|km|cm|kg|g|L|mL|hr|min|sec|lb|oz|ft|sq ft|yd)\b/g, spokenUnit)
    .replace(/\?\s+inches\b/g, 'how many inches')
    .replaceAll('\\times', ' times ')
    .replaceAll('\\cdot', ' times ')
    .replaceAll('\\div', ' divided by ')
    .replace(/\bin (cm|km|m|kg|g|mL|L)\b/g, (_, u: string) => 'in ' + speechUnits.get(u) + 's')
    .replaceAll('×', ' times ')
    .replace(/(\d|\))\s*[xX]\s*(?=\d|\()/g, '$1 times ')
    .replaceAll('*', ' times ')
    // Local voices may skip punctuation. Name grouped products in the given order.
    .replace(/\(\s*(\d+)\s+times\s+(\d+)\s*\)/g, 'the product of $1 and $2')
    .replaceAll('÷', ' divided by ')
    .replaceAll('+', ' plus ')
    .replaceAll('−', ' minus ')
    .replace(/\s+-\s+/g, ' minus ')
    .replace(/(\d|\))\s*-\s*(?=[\d(?])/g, '$1 minus ')
    .replace(/\(\s*(\d+)\s+plus\s+(\d+)\s*\)/g, 'the sum of $1 and $2')
    .replace(/\(\s*(\d+)\s+minus\s+(\d+)\s*\)/g, 'the difference between $1 and $2')
    .replace(/=\s*\?/g, ' equals how many?')
    .replaceAll('=', ' equals ')
    .replace(/\s+/g, ' ')
    .replace(/ +([?!.,:)])/g, '$1')
    .trim()

  if (!cleaned) return ''
  const trimmedUnit = unit?.trim()
  if (trimmedUnit && !new RegExp(`\\b${trimmedUnit.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\b`, 'i').test(cleaned)) {
    if (cleaned.endsWith('how many?')) {
      return `${cleaned.slice(0, -1)} ${trimmedUnit}?`
    }
    return `${cleaned} Answer in ${trimmedUnit}.`
  }
  return cleaned
}

function isQuietModeEnabled(): boolean {
  if (typeof document === 'undefined') return false
  return document.documentElement.dataset.nightfallQuiet === 'true'
}

function findLocalEnglishVoice(): SpeechSynthesisVoice | null {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) return null
  const synth = window.speechSynthesis
  if (!synth || typeof synth.getVoices !== 'function') return null
  const voices = synth.getVoices()
  for (const voice of voices) {
    if (voice.localService === true && typeof voice.lang === 'string' && voice.lang.toLowerCase().startsWith('en')) {
      return voice
    }
  }
  return null
}

function cancelSpeech() {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) return
  try {
    window.speechSynthesis.cancel()
  } catch {
    // Ignore synthesis cancel failures on unsupported environments.
  }
}

export interface ReadAloudButtonProps {
  text: string
  unit?: string
  className?: string
}

export function ReadAloudButton({ text, unit, className }: ReadAloudButtonProps) {
  const enabled = useSyncExternalStore(
    subscribeNightfallReadAloud,
    isNightfallReadAloudEnabled,
    () => false,
  )
  const [speaking, setSpeaking] = useState(false)
  const [notice, setNotice] = useState('')
  const [quiet, setQuiet] = useState(isQuietModeEnabled)
  const activeUtteranceRef = useRef<SpeechSynthesisUtterance | null>(null)

  const stop = useCallback(() => {
    activeUtteranceRef.current = null
    cancelSpeech()
    setSpeaking(false)
  }, [])

  useEffect(() => {
    stop()
    setNotice('')
  }, [text, unit, stop])

  useEffect(() => {
    if (!enabled) {
      stop()
      setNotice('')
    }
  }, [enabled, stop])

  useEffect(() => {
    function syncQuiet() {
      const nextQuiet = isQuietModeEnabled()
      setQuiet(nextQuiet)
      if (nextQuiet) {
        stop()
        setNotice('')
      }
    }
    syncQuiet()
    window.addEventListener('nightfall-quiet', syncQuiet)
    return () => {
      window.removeEventListener('nightfall-quiet', syncQuiet)
      stop()
    }
  }, [stop])

  const spokenText = formatSpokenPrompt(text, unit)
  if (!enabled || !spokenText) return null

  function handleClick() {
    if (speaking) {
      stop()
      return
    }
    if (quiet || isQuietModeEnabled()) {
      setQuiet(true)
      stop()
      setNotice('Read aloud is paused in quiet mode.')
      return
    }
    if (typeof window === 'undefined' || !('speechSynthesis' in window) || typeof SpeechSynthesisUtterance === 'undefined') {
      setNotice('Read aloud is not available offline on this device.')
      return
    }
    const voice = findLocalEnglishVoice()
    if (!voice) {
      setNotice('Read aloud is not available offline on this device.')
      return
    }
    cancelSpeech()
    const utterance = new SpeechSynthesisUtterance(spokenText)
    utterance.voice = voice
    utterance.lang = voice.lang
    utterance.onend = () => {
      if (activeUtteranceRef.current === utterance) {
        activeUtteranceRef.current = null
        setSpeaking(false)
      }
    }
    utterance.onerror = () => {
      if (activeUtteranceRef.current === utterance) {
        activeUtteranceRef.current = null
        setSpeaking(false)
      }
    }
    activeUtteranceRef.current = utterance
    setNotice('')
    setSpeaking(true)
    window.speechSynthesis.speak(utterance)
  }

  return (
    <div className={className ? `${styles.readRow} ${className}` : styles.readRow}>
      <button
        type="button"
        className={`${styles.toolButton} ${speaking ? styles.toolButtonActive : ''}`}
        aria-pressed={speaking}
        onClick={handleClick}
      >
        {speaking ? 'Stop reading' : 'Read aloud'}
      </button>
      {notice && (
        <p role="status" aria-live="polite" className={styles.status}>
          {notice}
        </p>
      )}
    </div>
  )
}

export interface ScratchUndoHandle {
  canUndo: boolean
  recordChange: (next: string) => void
  clear: () => void
  undo: () => void
}

export function useScratchUndo(
  value: string,
  resetKey: string,
  applyValue: (next: string) => void,
): ScratchUndoHandle {
  const [history, setHistory] = useState<string[]>([])

  // Retire the old history before an edit on the next question can arrive.
  useLayoutEffect(() => {
    setHistory([])
  }, [resetKey])

  function recordChange(next: string) {
    if (next !== value) {
      setHistory(prev => {
        const updated = [...prev, value]
        return updated.length > 25 ? updated.slice(updated.length - 25) : updated
      })
    }
    applyValue(next)
  }

  function clear() {
    if (!value) return
    setHistory(prev => {
      const updated = [...prev, value]
      return updated.length > 25 ? updated.slice(updated.length - 25) : updated
    })
    applyValue('')
  }

  function undo() {
    if (history.length === 0) return
    const previous = history[history.length - 1]
    setHistory(prev => prev.slice(0, -1))
    applyValue(previous)
  }

  return {
    canUndo: history.length > 0,
    recordChange,
    clear,
    undo,
  }
}

export interface ScratchActionsProps {
  hasText: boolean
  canUndo: boolean
  disabled?: boolean
  onClear: () => void
  onUndo: () => void
  className?: string
}

export function ScratchActions({
  hasText,
  canUndo,
  disabled = false,
  onClear,
  onUndo,
  className,
}: ScratchActionsProps) {
  return (
    <div className={className ? `${styles.scratchActions} ${className}` : styles.scratchActions}>
      <button
        type="button"
        className={styles.toolButton}
        disabled={disabled || !hasText}
        onClick={onClear}
      >
        Clear scratch
      </button>
      <button
        type="button"
        className={styles.toolButton}
        disabled={disabled || !canUndo}
        onClick={onUndo}
      >
        Undo
      </button>
    </div>
  )
}
