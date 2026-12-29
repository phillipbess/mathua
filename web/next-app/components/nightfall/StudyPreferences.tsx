'use client'

import { useEffect, useState, useSyncExternalStore } from 'react'
import {
  isNightfallReadAloudEnabled,
  NIGHTFALL_READ_ALOUD_KEY,
  setNightfallReadAloudEnabled,
  subscribeNightfallReadAloud,
} from '../../lib/nightfallReadAloud'
import {
  getNightfallSoundVoice,
  isNightfallQuietEnabled,
  NIGHTFALL_SOUND_EVENT,
  NIGHTFALL_SOUND_KEY,
  previewNightfallSound,
  setNightfallSoundVoice,
  type NightfallSoundVoice,
} from '../../lib/nightfallSound'
import {
  getStudyBlockMinutes,
  setStudyBlockMinutes,
  STUDY_BLOCK_EVENT,
  STUDY_BLOCK_OPTIONS,
  STUDY_BLOCK_PREF_KEY,
  type StudyBlockMinutes,
} from '../../lib/nightfallStudyBlock'

const VOICE_OPTIONS: ReadonlyArray<{ value: NightfallSoundVoice; label: string }> = [
  { value: 'chime', label: 'Warm Lantern Chime' },
  { value: 'wood', label: 'Wooden note' },
  { value: 'silent', label: 'Silence' },
]

const ACTIVE_STYLE = { background: '#13294e', color: '#fff9ec', borderColor: '#13294e' } as const

function previewStatusText(voice: NightfallSoundVoice): string {
  const res = previewNightfallSound(voice)
  if (res.played) return 'Preview played.'
  if (res.reason === 'quiet') return 'Quiet mode is on, so sound stays muted.'
  if (res.reason === 'silent') return 'Sound is set to Silence.'
  return 'Sound preview is unavailable in this browser.'
}

function formatBlockLabel(minutes: StudyBlockMinutes): string {
  return minutes === 0 ? 'Untimed' : `${minutes} min`
}

export default function StudyPreferences() {
  const [voice, setVoice] = useState<NightfallSoundVoice>(() => getNightfallSoundVoice())
  const [minutes, setMinutes] = useState<StudyBlockMinutes>(() => getStudyBlockMinutes())
  const readAloud = useSyncExternalStore(
    subscribeNightfallReadAloud,
    isNightfallReadAloudEnabled,
    () => false,
  )
  const [quiet, setQuiet] = useState<boolean>(() => isNightfallQuietEnabled())
  const [previewNote, setPreviewNote] = useState('')
  const [readAloudNote, setReadAloudNote] = useState('')

  function updateReadAloud(next: boolean) {
    const saved = setNightfallReadAloudEnabled(next)
    setReadAloudNote(saved ? '' : 'Could not save Read aloud preference on this browser.')
  }

  useEffect(() => {
    function syncSound(event?: StorageEvent) {
      if (event && event.key !== NIGHTFALL_SOUND_KEY && event.key !== null) return
      setVoice(getNightfallSoundVoice())
    }
    function syncBlock(event?: StorageEvent) {
      if (event && event.key !== STUDY_BLOCK_PREF_KEY && event.key !== null) return
      setMinutes(getStudyBlockMinutes())
    }
    function onReadAloudStorage(event: StorageEvent) {
      if (event.key !== NIGHTFALL_READ_ALOUD_KEY && event.key !== null) return
      setReadAloudNote('')
    }
    function syncQuiet() {
      const next = isNightfallQuietEnabled()
      setQuiet(next)
      if (next) setPreviewNote('')
    }
    syncSound()
    syncBlock()
    syncQuiet()
    window.addEventListener(NIGHTFALL_SOUND_EVENT, syncSound as EventListener)
    window.addEventListener(STUDY_BLOCK_EVENT, syncBlock as EventListener)
    window.addEventListener('nightfall-quiet', syncQuiet)
    window.addEventListener('storage', syncSound)
    window.addEventListener('storage', syncBlock)
    window.addEventListener('storage', onReadAloudStorage)
    return () => {
      window.removeEventListener(NIGHTFALL_SOUND_EVENT, syncSound as EventListener)
      window.removeEventListener(STUDY_BLOCK_EVENT, syncBlock as EventListener)
      window.removeEventListener('nightfall-quiet', syncQuiet)
      window.removeEventListener('storage', syncSound)
      window.removeEventListener('storage', syncBlock)
      window.removeEventListener('storage', onReadAloudStorage)
    }
  }, [])

  return (
    <section aria-label="Study preferences" className="mt-6 rounded-2xl border border-[#d5cab2] bg-[#fffef9] p-4 space-y-4">
      <div>
        <h2 className="text-lg font-medium text-[#172843]">Study preferences</h2>
        <p className="text-sm text-[#344d68]">
          Saved on this device. Wrong answers stay silent and the clock stays hidden during lessons.
        </p>
      </div>
      <div>
        <p className="text-sm font-semibold text-[#172843] mb-2">Correct-answer sound</p>
        <div role="group" aria-label="Correct-answer sound" className="flex flex-wrap gap-2">
          {VOICE_OPTIONS.map(opt => (
            <button
              key={opt.value}
              type="button"
              aria-pressed={voice === opt.value}
              onClick={() => { setVoice(opt.value); setNightfallSoundVoice(opt.value); setPreviewNote('') }}
              style={voice === opt.value ? ACTIVE_STYLE : undefined}
            >
              {opt.label}
            </button>
          ))}
          <button type="button" onClick={() => setPreviewNote(previewStatusText(voice))}>
            Preview sound
          </button>
        </div>
        {quiet ? (
          <p role="status" className="mt-2 text-sm text-[#344d68]">
            Quiet mode is on in the header, so all sounds stay off until Quiet mode is turned off.
          </p>
        ) : previewNote ? (
          <p role="status" className="mt-2 text-sm text-[#344d68]">{previewNote}</p>
        ) : null}
      </div>
      <div>
        <p className="text-sm font-semibold text-[#172843] mb-2">Daily study block</p>
        <div role="group" aria-label="Daily study block" className="flex flex-wrap gap-2">
          {STUDY_BLOCK_OPTIONS.map(opt => (
            <button
              key={opt}
              type="button"
              aria-pressed={minutes === opt}
              onClick={() => { setMinutes(opt); setStudyBlockMinutes(opt) }}
              style={minutes === opt ? ACTIVE_STYLE : undefined}
            >
              {formatBlockLabel(opt)}
            </button>
          ))}
        </div>
        <p className="mt-2 text-sm text-[#344d68]">
          When time is reached, Nightfall waits for a safe save point and invites a calm pause.
        </p>
      </div>
      <div>
        <p className="text-sm font-semibold text-[#172843] mb-2">Read aloud</p>
        <div role="group" aria-label="Read aloud" className="flex flex-wrap gap-2">
          <button
            type="button"
            aria-pressed={!readAloud}
            onClick={() => updateReadAloud(false)}
            style={!readAloud ? ACTIVE_STYLE : undefined}
          >
            Off
          </button>
          <button
            type="button"
            aria-pressed={readAloud}
            onClick={() => updateReadAloud(true)}
            style={readAloud ? ACTIVE_STYLE : undefined}
          >
            On
          </button>
        </div>
        {readAloudNote ? (
          <p role="status" className="mt-2 text-sm text-[#344d68]">{readAloudNote}</p>
        ) : null}
        <p className="mt-2 text-sm text-[#344d68]">
          Off by default. When on, lessons and checks show an optional Read aloud button. Screen readers and sound settings stay separate.
        </p>
      </div>
    </section>
  )
}
