'use client'

import { useEffect, useEffectEvent, useRef } from 'react'

// An existing question has already had its introduction. The server only
// reopens saved work here. A stale URL cannot start a new assessment.
export function useResumeFromHome(resume: boolean, reopen: () => Promise<void>) {
  const started = useRef(false)
  const run = useEffectEvent(reopen)
  useEffect(() => {
    if (!resume || started.current) return
    started.current = true
    void run()
  }, [resume])
}
