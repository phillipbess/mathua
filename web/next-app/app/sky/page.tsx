'use client'

import { notFound } from 'next/navigation'
import AppShell from '../../components/app-shell'
import NightSkyMap from '../../components/nightfall/NightSkyMap'

export default function SkyPage() {
  if (process.env.MATHUA_GRADE4 !== '1') notFound()
  return (
    <AppShell>
      <NightSkyMap />
    </AppShell>
  )
}
