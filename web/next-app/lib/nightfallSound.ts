export type NightfallSoundVoice = 'chime' | 'wood' | 'silent'
export interface SoundPreviewResult {
  played: boolean
  reason?: 'quiet' | 'silent' | 'unsupported'
}

export const NIGHTFALL_SOUND_KEY = 'mathua_nightfall_sound'
export const NIGHTFALL_SOUND_EVENT = 'nightfall-sound'
const NIGHTFALL_QUIET_KEY = 'mathua_nightfall_quiet'

const CORRECT_COOLDOWN_MS = 220
const FINISH_COOLDOWN_MS = 1000

let sharedContext: AudioContext | null = null
let lastCorrectPlayedAt = 0
let lastFinishPlayedAt = 0

function parseVoice(value: string | null): NightfallSoundVoice | null {
  if (value === 'chime' || value === 'wood' || value === 'silent') return value
  return null
}

export function isNightfallQuietEnabled(): boolean {
  if (typeof document !== 'undefined') {
    const raw = document.documentElement.dataset.nightfallQuiet
    if (raw === 'true') return true
    if (raw === 'false') return false
  }
  try {
    return typeof localStorage !== 'undefined' && localStorage.getItem(NIGHTFALL_QUIET_KEY) === '1'
  } catch {
    return false
  }
}

export function getNightfallSoundVoice(): NightfallSoundVoice {
  try {
    if (typeof localStorage !== 'undefined') {
      const parsed = parseVoice(localStorage.getItem(NIGHTFALL_SOUND_KEY))
      if (parsed) return parsed
    }
  } catch {
    // Fall back to default voice when storage is unavailable.
  }
  return 'chime'
}

export function setNightfallSoundVoice(voice: NightfallSoundVoice): void {
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(NIGHTFALL_SOUND_KEY, voice)
    }
  } catch {
    // Ignore storage errors in restricted environments.
  }
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new Event(NIGHTFALL_SOUND_EVENT))
  }
}

function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') return null
  const Ctor = window.AudioContext
    ?? (window as Window & { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (typeof Ctor !== 'function') return null
  try {
    if (!sharedContext || sharedContext.state === 'closed') {
      sharedContext = new Ctor()
    }
    if (sharedContext.state === 'suspended' && typeof sharedContext.resume === 'function') {
      void sharedContext.resume().catch(() => {})
    }
    return sharedContext
  } catch {
    return null
  }
}

function scheduleTone(
  ctx: AudioContext,
  freq: number,
  startOffsetSec: number,
  durationSec: number,
  peakGain: number,
  wave: OscillatorType,
): void {
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  const now = ctx.currentTime + startOffsetSec
  osc.type = wave
  osc.frequency.setValueAtTime(freq, now)
  gain.gain.setValueAtTime(0.0001, now)
  gain.gain.linearRampToValueAtTime(peakGain, now + Math.min(0.014, durationSec * 0.25))
  gain.gain.exponentialRampToValueAtTime(0.0001, now + durationSec)
  osc.connect(gain)
  gain.connect(ctx.destination)
  osc.start(now)
  osc.stop(now + durationSec + 0.01)
}

function renderVoice(ctx: AudioContext, voice: Exclude<NightfallSoundVoice, 'silent'>, finish: boolean): void {
  if (voice === 'wood') {
    if (finish) {
      scheduleTone(ctx, 523.25, 0, 0.14, 0.06, 'sine')
      scheduleTone(ctx, 659.25, 0.1, 0.2, 0.065, 'triangle')
      return
    }
    scheduleTone(ctx, 659.25, 0, 0.115, 0.065, 'sine')
    return
  }
  if (finish) {
    // Gentle rising lantern chord reserved for the end-of-block observatory card.
    scheduleTone(ctx, 523.25, 0, 0.24, 0.05, 'sine')
    scheduleTone(ctx, 659.25, 0.09, 0.26, 0.05, 'triangle')
    scheduleTone(ctx, 783.99, 0.18, 0.26, 0.055, 'sine')
    return
  }
  // Warm Lantern Chime: soft fifth within ~180 ms total.
  scheduleTone(ctx, 523.25, 0, 0.09, 0.05, 'sine')
  scheduleTone(ctx, 783.99, 0.055, 0.125, 0.055, 'triangle')
}

export function playCorrectAnswerSound(now = Date.now()): boolean {
  if (isNightfallQuietEnabled()) return false
  const voice = getNightfallSoundVoice()
  if (voice === 'silent') return false
  if (now - lastCorrectPlayedAt < CORRECT_COOLDOWN_MS) return false
  const ctx = getAudioContext()
  if (!ctx) return false
  lastCorrectPlayedAt = now
  try {
    renderVoice(ctx, voice, false)
    return true
  } catch {
    return false
  }
}

export function playBlockCompleteSound(now = Date.now()): boolean {
  if (isNightfallQuietEnabled()) return false
  const voice = getNightfallSoundVoice()
  if (voice === 'silent') return false
  if (now - lastFinishPlayedAt < FINISH_COOLDOWN_MS) return false
  const ctx = getAudioContext()
  if (!ctx) return false
  lastFinishPlayedAt = now
  try {
    renderVoice(ctx, voice, true)
    return true
  } catch {
    return false
  }
}

export function previewNightfallSound(voice: NightfallSoundVoice): SoundPreviewResult {
  if (isNightfallQuietEnabled()) return { played: false, reason: 'quiet' }
  if (voice === 'silent') return { played: false, reason: 'silent' }
  const ctx = getAudioContext()
  if (!ctx) return { played: false, reason: 'unsupported' }
  try {
    renderVoice(ctx, voice, false)
    return { played: true }
  } catch {
    return { played: false, reason: 'unsupported' }
  }
}

export function resetNightfallSoundForTests(): void {
  sharedContext = null
  lastCorrectPlayedAt = 0
  lastFinishPlayedAt = 0
}
