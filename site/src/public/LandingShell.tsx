import { useEffect } from 'react'
import { useLocation } from 'react-router'
import { SiteFooter } from '@/components/SiteFooter'
import { LANDING_TITLE } from '@/data/titles'
import { PublicHomePage } from './PublicHomePage'
import { PublicTopbar } from './PublicTopbar'

/** The landing at `/`: its own topbar, the product page, and the shared footer. */
export function LandingShell() {
  const { hash } = useLocation()

  useEffect(() => {
    document.title = LANDING_TITLE
  }, [])

  useEffect(() => {
    if (!hash) {
      window.scrollTo(0, 0)
      return
    }
    const target = document.getElementById(hash.slice(1))
    if (target) target.scrollIntoView({ behavior: 'smooth' })
  }, [hash])

  return (
    <div className="flex min-h-screen w-full flex-col">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-[8px] focus:left-[8px] focus:z-50 focus:border focus:border-live focus:bg-surface focus:px-[12px] focus:py-[8px] focus:font-mono focus:text-code-sm focus:text-ink"
      >
        Skip to main content
      </a>
      <PublicTopbar />
      <main id="main" tabIndex={-1} className="min-w-0 w-full flex-1 focus:outline-none">
        <PublicHomePage />
      </main>
      <SiteFooter wide />
    </div>
  )
}
