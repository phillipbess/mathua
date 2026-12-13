'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import styles from './LessonTools.module.css'

export function formatSpokenPrompt(raw: string, unit?: string): string {
  const cleaned = raw
    .replaceAll('\\(', ' ')
    .replaceAll('\\)', ' ')
    .replaceAll('\\[', ' ')
    .replaceAll('\\]', ' ')
    .replaceAll('$', ' ')
    .replaceAll('\\times', ' times ')
    .replaceAll('\\cdot', ' times ')
    .replaceAll('\\div', ' divided by ')
    .replaceAll('×', ' times ')
    .replace(/(\d)\s*[xX]\s*(?=\d)/g, '$1 times ')
    .replaceAll('*', ' times ')
    // Local voices may skip punctuation. Name grouped products in the given order.
    .replace(/\(\s*(\d+)\s+times\s+(\d+)\s*\)/g, 'the product of $1 and $2')
    .replaceAll('÷', ' divided by ')
    .replaceAll('+', ' plus ')
    .replaceAll('−', ' minus ')
    .replace(/=\s*\?/g, ' equals how many?')
    .replaceAll('=', ' equals ')
    .replace(/\s+/g, ' ')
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
  if (!spokenText) return null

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

  useEffect(() => {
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
