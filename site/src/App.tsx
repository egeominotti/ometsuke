import { useEffect, useState } from 'react'
import { Link, Route, Routes, useLocation } from 'react-router'
import { SearchModal } from '@/components/SearchModal'
import { Sidebar } from '@/components/Sidebar'
import { Topbar } from '@/components/Topbar'
import { ALL_ENDPOINTS, ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, API_VERSION, assetUrl } from '@/data/content'
import { Wordmark } from '@/generated/Wordmark'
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
  const { pathname: rawPath, hash } = useLocation()
  const pathname = rawPath.replace(/\/+$/, '') || '/'
  const isHome = pathname === '/'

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

      <footer className="border-t border-border bg-surface px-[20px] py-[28px] text-caption text-ink-muted lg:px-[32px]">
        <div className="mx-auto max-w-[1280px] space-y-[20px]">
          <div className="grid grid-cols-1 gap-[20px] sm:grid-cols-2 lg:grid-cols-4">
            <div className="space-y-[8px]">
              <div className="flex items-center gap-[10px] text-ink">
                <img src={assetUrl('ometsuke-mark.svg')} alt="" width={22} height={22} className="block shrink-0" />
                <Wordmark height={14} />
              </div>
              <p className="m-0 leading-[19px] text-ink-muted">
                Open Ring 0 eBPF console and Post-Quantum fleet control plane for Cilium Tetragon. Zero automatic
                enforcement.
              </p>
              <div className="font-mono text-[11px] text-live">ometsuke.dev · v{API_VERSION} · Apache-2.0</div>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Platform &amp; Proofs</div>
              <ul className="m-0 list-none space-y-[4px] p-0">
                <li><Link to="/playground">Live Interactive Sandbox</Link></li>
                <li><Link to="/docs/ai-agent-guard">AI-Agent Ring 0 Guard</Link></li>
                <li><Link to="/docs/formal-verification">TLA+ Formal Verification</Link></li>
                <li><Link to="/docs/enterprise-governance">Four-Eyes &amp; Compliance</Link></li>
              </ul>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Generated Catalogs</div>
              <ul className="m-0 list-none space-y-[4px] p-0">
                <li><Link to="/reference/policies">TracingPolicies ({ALL_POLICIES.length})</Link></li>
                <li><Link to="/reference/graphs">CEL Decision Graphs ({ALL_GRAPHS.length})</Link></li>
                <li><Link to="/reference/api">HTTP OpenAPI ({ALL_ENDPOINTS.length})</Link></li>
                <li><Link to="/reference/mcp">MCP Agent Tools ({ALL_MCP_TOOLS.length})</Link></li>
              </ul>
            </div>

            <div className="space-y-[6px]">
              <div className="font-mono text-label uppercase text-ink">Enterprise &amp; Trust</div>
              <ul className="m-0 list-none space-y-[4px] p-0">
                <li><Link to="/#enterprise-pilot">14-Day Enterprise Pilot</Link></li>
                <li><a href="mailto:hello@ometsuke.dev">hello@ometsuke.dev</a></li>
                <li><Link to="/docs/security">Security Model &amp; Trust</Link></li>
                <li><Link to="/docs/installation">Installation &amp; Hardening</Link></li>
              </ul>
            </div>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-[10px] border-t border-border pt-[14px] font-mono text-[11px]">
            <span>Built deterministically from repository single sources of truth · TLC 2.19 verified (0 errors)</span>
            <span>Apache-2.0 License</span>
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
