import { useEffect, useState } from 'react'
import { Route, Routes, useLocation } from 'react-router'
import { SearchModal } from '@/components/SearchModal'
import { Sidebar } from '@/components/Sidebar'
import { SiteFooter } from '@/components/SiteFooter'
import { Topbar } from '@/components/Topbar'
import { ApiPage } from '@/pages/ApiPage'
import { DocPage } from '@/pages/DocPage'
import { GraphsPage } from '@/pages/GraphsPage'
import { HomePage } from '@/pages/HomePage'
import { McpPage } from '@/pages/McpPage'
import { PlaygroundPage } from '@/pages/PlaygroundPage'
import { PoliciesPage } from '@/pages/PoliciesPage'
import { LandingShell } from '@/public/LandingShell'
import { ThemeProvider } from '@/theme/ThemeContext'

/** The documentation: topbar, sidebar, guides and generated references; `/docs` is its home. */
function DocsShell() {
  const [searchOpen, setSearchOpen] = useState(false)
  const [menuOpen, setMenuOpen] = useState(false)
  const { pathname: rawPath, hash } = useLocation()
  const pathname = rawPath.replace(/\/+$/, '') || '/'
  const isHome = pathname === '/docs'

  useEffect(() => {
    setMenuOpen(false)
  }, [pathname])

  useEffect(() => {
    if (!hash) return
    const target = document.getElementById(hash.slice(1))
    if (target) target.scrollIntoView({ behavior: 'smooth' })
  }, [pathname, hash])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null
      const inInput = target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setSearchOpen((v) => !v)
      } else if (!inInput && e.key === '/') {
        e.preventDefault()
        setSearchOpen(true)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  return (
    <div className="flex min-h-screen flex-col">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-[8px] focus:left-[8px] focus:z-50 focus:border focus:border-live focus:bg-surface focus:px-[12px] focus:py-[8px] focus:font-mono focus:text-code-sm focus:text-ink"
      >
        Skip to main content
      </a>
      <Topbar
        onOpenSearch={() => setSearchOpen(true)}
        onToggleMenu={() => setMenuOpen((v) => !v)}
        menuOpen={menuOpen}
      />

      <div className="flex flex-1">
        {!isHome && <Sidebar open={menuOpen} onClose={() => setMenuOpen(false)} />}
        {isHome && menuOpen && <Sidebar open={menuOpen} onClose={() => setMenuOpen(false)} />}
        <main id="main" tabIndex={-1} className="min-w-0 flex-1 focus:outline-none">
          <Routes>
            <Route path="/docs" element={<HomePage />} />
            <Route path="/playground" element={<PlaygroundPage />} />
            <Route path="/docs/*" element={<DocPage />} />
            <Route path="/reference/policies" element={<PoliciesPage />} />
            <Route path="/reference/graphs" element={<GraphsPage />} />
            <Route path="/reference/api" element={<ApiPage />} />
            <Route path="/reference/mcp" element={<McpPage />} />
            <Route path="*" element={<DocPage />} />
          </Routes>
        </main>
      </div>

      <SiteFooter />

      <SearchModal open={searchOpen} onClose={() => setSearchOpen(false)} />
    </div>
  )
}

/** One site: the landing at `/`, the documentation everywhere else. */
function SiteRoutes() {
  const { pathname } = useLocation()
  const clean = pathname.replace(/\/+$/, '') || '/'
  return clean === '/' ? <LandingShell /> : <DocsShell />
}

export function App() {
  return (
    <ThemeProvider>
      <SiteRoutes />
    </ThemeProvider>
  )
}
