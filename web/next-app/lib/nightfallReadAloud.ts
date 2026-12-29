export const NIGHTFALL_READ_ALOUD_KEY = 'mathua_nightfall_read_aloud'
export const NIGHTFALL_READ_ALOUD_EVENT = 'nightfall-read-aloud'

export function isNightfallReadAloudEnabled(): boolean {
  try {
    return typeof localStorage !== 'undefined' && localStorage.getItem(NIGHTFALL_READ_ALOUD_KEY) === '1'
  } catch {
    return false
  }
}

export function subscribeNightfallReadAloud(onStoreChange: () => void): () => void {
  if (typeof window === 'undefined') return () => {}
  const onStorage = (event: StorageEvent) => {
    if (event.key !== NIGHTFALL_READ_ALOUD_KEY && event.key !== null) return
    onStoreChange()
  }
  window.addEventListener(NIGHTFALL_READ_ALOUD_EVENT, onStoreChange)
  window.addEventListener('storage', onStorage)
  return () => {
    window.removeEventListener(NIGHTFALL_READ_ALOUD_EVENT, onStoreChange)
    window.removeEventListener('storage', onStorage)
  }
}

export function setNightfallReadAloudEnabled(enabled: boolean): boolean {
  let saved = false
  try {
    if (typeof localStorage !== 'undefined') {
      if (enabled) {
        localStorage.setItem(NIGHTFALL_READ_ALOUD_KEY, '1')
        saved = localStorage.getItem(NIGHTFALL_READ_ALOUD_KEY) === '1'
      } else {
        localStorage.removeItem(NIGHTFALL_READ_ALOUD_KEY)
        saved = localStorage.getItem(NIGHTFALL_READ_ALOUD_KEY) !== '1'
      }
    }
  } catch {
    saved = false
  }
  if (typeof window !== 'undefined') {
    if (!enabled && saved && 'speechSynthesis' in window) {
      try {
        window.speechSynthesis.cancel()
      } catch {
        // Ignore synthesis cancel failures in restricted environments.
      }
    }
    window.dispatchEvent(new Event(NIGHTFALL_READ_ALOUD_EVENT))
  }
  return saved
}
