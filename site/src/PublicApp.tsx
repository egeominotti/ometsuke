import { useEffect } from 'react'
import { Link, Route, Routes, useLocation } from 'react-router'
import { Wordmark } from '@/generated/Wordmark'
import { AccessGatePage } from '@/public/AccessGatePage'
import { NotFoundPage } from '@/public/NotFoundPage'
import { publicAssetUrl } from '@/public/publicAssets'
import { PublicHomePage } from '@/public/PublicHomePage'
import { PublicTopbar } from '@/public/PublicTopbar'
import { ThemeProvider } from '@/theme/ThemeContext'

const ROUTE_TITLES: Record<string, string> = {
  '/': 'Ometsuke | Linux Security for Servers, IoT, and AI Agents',
  '/access': 'Technical Dossier Access | Ometsuke',
}

function PublicShell() {
  const { pathname, hash } = useLocation()

  useEffect(() => {
    const clean = pathname.replace(/\/+$/, '') || '/'
    document.title = ROUTE_TITLES[clean] ?? 'Page Not Found | Ometsuke'
  }, [pathname])

  useEffect(() => {
    if (!hash) {
      window.scrollTo(0, 0)
      return
    }
    const target = document.getElementById(hash.slice(1))
    if (target) target.scrollIntoView({ behavior: 'smooth' })
  }, [pathname, hash])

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
        <Routes>
          <Route path="/" element={<PublicHomePage />} />
          <Route path="/access" element={<AccessGatePage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Routes>
      </main>

      <footer className="w-full border-t border-border bg-surface px-[20px] py-[32px] text-caption text-ink-muted md:px-[40px] xl:px-[64px]">
        <div className="w-full space-y-[22px]">
          <div className="grid grid-cols-1 gap-[24px] sm:grid-cols-2 lg:grid-cols-4">
            <div className="space-y-[8px]">
              <div className="flex items-center gap-[10px] text-ink">
                <img src={publicAssetUrl('ometsuke-mark.svg')} alt="" width={22} height={22} className="block shrink-0" />
                <Wordmark height={14} />
              </div>
              <p className="m-0 max-w-[34ch] leading-[20px] text-ink-muted">
                Self-hosted Linux runtime security, encrypted fleet control, and human-approved containment for teams
                of every size.
              </p>
              <div className="font-mono text-[11px] text-live">ometsuke.dev</div>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Product</div>
              <ul className="m-0 list-none space-y-[5px] p-0">
                <li><Link to="/#scenarios">Real-World Scenarios</Link></li>
                <li><Link to="/#edge-iot">Embedded &amp; IoT Edge</Link></li>
                <li><Link to="/#live-demo">Live Dashboard Preview</Link></li>
                <li><Link to="/#compare">KPIs &amp; Comparison</Link></li>
                <li><Link to="/#compliance">Regulatory Readiness</Link></li>
              </ul>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Plans</div>
              <ul className="m-0 list-none space-y-[5px] p-0">
                <li><Link to="/#pilot">Small Teams &amp; Pilots</Link></li>
                <li><Link to="/access">Private Technical Dossier</Link></li>
              </ul>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Contact</div>
              <ul className="m-0 list-none space-y-[5px] p-0">
                <li><a href="mailto:hello@ometsuke.dev">hello@ometsuke.dev</a></li>
                <li><Link to="/access">Request NDA Briefing</Link></li>
              </ul>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-[10px] border-t border-border pt-[16px] font-mono text-[11px]">
            <span>Ometsuke. Self-hosted Linux runtime security.</span>
            <span>Technical documentation released on request.</span>
          </div>
        </div>
      </footer>
    </div>
  )
}

export function App() {
  return (
    <ThemeProvider>
      <PublicShell />
    </ThemeProvider>
  )
}
