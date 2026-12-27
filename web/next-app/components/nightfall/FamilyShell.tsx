'use client'

import { type ReactNode, useEffect, useState } from 'react'
import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { SunMoon } from '../icons'
import styles from './Arrival.module.css'

const preference = 'mathua_nightfall_quiet'

function applyQuiet(on: boolean) {
  document.documentElement.dataset.nightfallQuiet = String(on)
  window.dispatchEvent(new Event('nightfall-quiet'))
}

function Quiet() {
  const [quiet, setQuiet] = useState(false)
  useEffect(() => {
    function sync(event?: StorageEvent) {
      if (event && event.key !== preference && event.key !== null) return
      let on = document.documentElement.dataset.nightfallQuiet === 'true'
      try { on = localStorage.getItem(preference) === '1' } catch { /* in memory */ }
      setQuiet(on)
      applyQuiet(on)
    }
    sync()
    window.addEventListener('storage', sync)
    return () => window.removeEventListener('storage', sync)
  }, [])
  return <button type="button" aria-label="Quiet mode" aria-pressed={quiet} title="Quiet mode" onClick={() => {
    try { localStorage.setItem(preference, quiet ? '0' : '1') } catch { /* in memory */ }
    setQuiet(!quiet)
    applyQuiet(!quiet)
  }}>
    <SunMoon size={19} isAnimated={false} />
    <span>Quiet</span>
  </button>
}

export default function FamilyShell({ children, chooseLearner = false }: { children: ReactNode; chooseLearner?: boolean }) {
  const pathname = usePathname()
  return <div className={styles.shell}>
    <header className={styles.bar}>
      <Link href={chooseLearner ? '#family-return-choice' : '/learn'} prefetch={false}
        className={styles.name} aria-label={chooseLearner ? 'Nightfall · Choose a learner' : 'Nightfall home'}>
        <svg aria-hidden="true" viewBox="0 0 32 32" width="32" height="32" fill="currentColor">
          <path fillRule="evenodd" d="M16 0Q17.8 14.2 32 16Q17.8 17.8 16 32Q14.2 17.8 0 16Q14.2 14.2 16 0ZM16 10L12.5 16 16 22 19.5 16Z" />
          <circle cx="24" cy="6.5" r="1.6" />
        </svg>
        Nightfall
      </Link>
      <span className={styles.grade}>Mathua <span aria-hidden="true">/</span> Grade 4</span>
      <div className={styles.tools}>
        <Quiet />
        {!chooseLearner && pathname !== '/sky' && <Link href="/sky" prefetch={false}>Sky</Link>}
        {pathname !== '/family' && <Link href="/family" prefetch={false}>Parent</Link>}
      </div>
    </header>
    <main>{children}</main>
  </div>
}
