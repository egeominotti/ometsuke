import { useEffect, useState } from 'react'
import { Route, Routes, useLocation } from 'react-router'
import { SearchModal } from '@/components/SearchModal'
import { Sidebar } from '@/components/Sidebar'
import { Topbar } from '@/components/Topbar'
import { API_VERSION, REPO_URL } from '@/data/content'
import { ApiPage } from '@/pages/ApiPage'
import { DocPage } from '@/pages/DocPage'
import { GraphsPage } from '@/pages/GraphsPage'
import { HomePage } from '@/pages/HomePage'
import { McpPage } from '@/pages/McpPage'
import { PlaygroundPage } from '@/pages/PlaygroundPage'
import { PoliciesPage } from '@/pages/PoliciesPage'
import { ThemeProvider } from '@/theme/ThemeContext'

function Shell() {
  const [searchOpen, setSearchOpen] = useState(false)
  const [menuOpen, setMenuOpen] = useState(false)
  const { pathname: rawPath } = useLocation()
  const pathname = rawPath.replace(/\/+$/, '') || '/'
  const isHome = pathname === '/'

  useEffect(() => {
    setMenuOpen(false)
  }, [pathname])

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
      <Topbar
        onOpenSearch={() => setSearchOpen(true)}
        onToggleMenu={() => setMenuOpen((v) => !v)}
        menuOpen={menuOpen}
      />

      <div className="flex flex-1">
        {!isHome && <Sidebar open={menuOpen} onClose={() => setMenuOpen(false)} />}
        {isHome && menuOpen && <Sidebar open={menuOpen} onClose={() => setMenuOpen(false)} />}
        <main className="min-w-0 flex-1">
          <Routes>
            <Route path="/" element={<HomePage />} />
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

      <footer className="border-t border-border bg-surface px-[20px] py-[14px] text-caption text-ink-muted">
        <div className="mx-auto flex max-w-[1280px] flex-wrap items-center justify-between gap-[10px]">
          <span className="font-mono text-code-sm">
            Ometsuke v{API_VERSION} · Apache-2.0 · Built from repository single sources of truth
          </span>
          <div className="flex items-center gap-[14px]">
            <a href={`${REPO_URL}/blob/main/SECURITY.md`} target="_blank" rel="noopener noreferrer">
              Security policy
            </a>
            <a href={`${REPO_URL}/blob/main/LICENSE`} target="_blank" rel="noopener noreferrer">
              License
            </a>
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer">
              Source repository
            </a>
          </div>
        </div>
      </footer>

      <SearchModal open={searchOpen} onClose={() => setSearchOpen(false)} />
    </div>
  )
}

export function App() {
  return (
    <ThemeProvider>
      <Shell />
    </ThemeProvider>
  )
}
