import type { ReactNode } from 'react'
import { Link } from 'react-router'
import {
  ALL_ENDPOINTS,
  ALL_GRAPHS,
  ALL_MCP_TOOLS,
  ALL_POLICIES,
  API_VERSION,
  assetUrl,
  demoUrl,
  GITHUB_URL,
} from '@/data/content'
import { Wordmark } from '@/generated/Wordmark'

/** One footer for the landing and the documentation: what Ometsuke is, where the docs are, and that it is free. */
export function SiteFooter({ wide = false }: { wide?: boolean }) {
  return (
    <footer
      className={
        wide
          ? 'w-full border-t border-border bg-surface px-[20px] py-[32px] text-caption text-ink-muted md:px-[40px] xl:px-[64px]'
          : 'border-t border-border bg-surface px-[20px] py-[28px] text-caption text-ink-muted lg:px-[32px]'
      }
    >
      <div className={wide ? 'w-full space-y-[22px]' : 'mx-auto max-w-[1280px] space-y-[20px]'}>
        <div className="grid grid-cols-1 gap-[20px] sm:grid-cols-2 lg:grid-cols-4">
          <div className="space-y-[8px]">
            <div className="flex items-center gap-[10px] text-ink">
              <img src={assetUrl('ometsuke-mark.svg')} alt="" width={22} height={22} className="block shrink-0" />
              <Wordmark height={14} />
            </div>
            <p className="m-0 max-w-[36ch] leading-[19px] text-ink-muted">
              Self-hosted Linux runtime security, encrypted fleet control, and human-approved containment. Free and
              open source.
            </p>
            <div className="font-mono text-[11px] text-live">ometsuke.dev · v{API_VERSION} · MIT</div>
          </div>

          <FooterColumn title="Product">
            <li><a href={demoUrl()}>Live demo</a></li>
            <li><Link to="/#scenarios">Real-world scenarios</Link></li>
            <li><Link to="/#compare">KPIs &amp; comparison</Link></li>
            <li><Link to="/playground">Interactive sandbox</Link></li>
          </FooterColumn>

          <FooterColumn title="Documentation">
            <li><Link to="/docs/installation">Installation</Link></li>
            <li><Link to="/reference/policies">TracingPolicies ({ALL_POLICIES.length})</Link></li>
            <li><Link to="/reference/graphs">Decision graphs ({ALL_GRAPHS.length})</Link></li>
            <li><Link to="/reference/api">HTTP API ({ALL_ENDPOINTS.length})</Link></li>
            <li><Link to="/reference/mcp">MCP tools ({ALL_MCP_TOOLS.length})</Link></li>
          </FooterColumn>

          <FooterColumn title="Open source">
            <li><a href={GITHUB_URL}>Source code on GitHub</a></li>
            <li><a href={`${GITHUB_URL}/blob/main/LICENSE`}>MIT License</a></li>
            <li><a href={`${GITHUB_URL}/blob/main/CHANGELOG.md`}>Changelog</a></li>
            <li><Link to="/docs/security">Security policy</Link></li>
          </FooterColumn>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-[10px] border-t border-border pt-[14px] font-mono text-[11px]">
          <span>Free and open source under the MIT License.</span>
          <span>Not affiliated with Cilium, Isovalent, Cisco, or the CNCF.</span>
        </div>
      </div>
    </footer>
  )
}

function FooterColumn({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="space-y-[6px]">
      <div className="font-mono text-label uppercase text-ink">{title}</div>
      <ul className="m-0 list-none space-y-[4px] p-0">{children}</ul>
    </div>
  )
}
