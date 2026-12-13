'use client'

import { Suspense } from 'react'
import { useSearchParams } from 'next/navigation'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import Footer from '../../components/Footer'
import ReviewHost from './ReviewHost'

function FamilyReview() {
  const resume = useSearchParams()?.get('resume') === '1'
  return <ReviewHost key={String(resume)} resume={resume} />
}

export default function ReviewPage() {
  if (process.env.MATHUA_GRADE4 === '1') {
    return <AppShell><div className="nightfall-study"><Suspense fallback={null}><FamilyReview /></Suspense></div></AppShell>
  }
  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <span className="flex mb-4">
            <Link href="/profile" className="text-mathua-secondary text-sm hover:text-mathua-primary">
              ← Back
            </Link>
          </span>
          <ReviewHost />
          {process.env.MATHUA_GRADE4 !== '1' ? (
            <p className="text-mathua-muted text-xs font-mono text-center mt-6">
              Reviews record progress and XP like practice.
            </p>
          ) : null}
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
