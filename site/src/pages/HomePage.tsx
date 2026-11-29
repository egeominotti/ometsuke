import { useState } from 'react'
import { Link } from 'react-router'
import { ALL_ENDPOINTS, ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, assetUrl } from '@/data/content'
import { HostIcon, PolicyIcon, RouteIcon, WatchIcon } from '@/generated/icons'
import { CopyButton, cx, Panel, Tag, ThemeScreenshot } from '@/components/Primitives'
import { HomeAiSection } from './HomeAiSection'
import { GALLERY, PILLARS, PIPELINE_STAGES, QUICKSTART_TABS } from './homeData'

export function HomePage() {
  const [qsTab, setQsTab] = useState<(typeof QUICKSTART_TABS)[number]['id']>('replay')
  const [shotIdx, setShotIdx] = useState(0)
  const activeQs = QUICKSTART_TABS.find((t) => t.id === qsTab) ?? QUICKSTART_TABS[0]
  const activeShot = GALLERY[shotIdx] ?? GALLERY[0]

  return (
    <div className="mx-auto max-w-[1280px] space-y-[24px] px-[20px] py-[28px] lg:px-[32px]">
      <Panel ticks className="p-[24px] lg:p-[28px]">
        <div className="grid grid-cols-1 gap-[28px] lg:grid-cols-12">
          <div className="flex flex-col justify-between gap-[20px] lg:col-span-6">
            <div className="space-y-[14px]">
              <div className="flex items-center gap-[12px]">
                <img
                  src={assetUrl('ometsuke-icon.svg')}
                  alt="Ometsuke inspector emblem"
                  width={52}
                  height={52}
                  className="block shrink-0 border border-border bg-brand-night p-[4px]"
                />
                <div className="flex flex-wrap items-center gap-[6px]">
                  <Tag tone="live">Tetragon v1.8.0</Tag>
                  <Tag tone="info">Bounded AI &amp; {ALL_MCP_TOOLS.length} MCP Tools</Tag>
                  <Tag tone="success">Monitor-first</Tag>
                  <Tag tone="warning">Zero auto-enforce</Tag>
                </div>
              </div>

              <h1 className="m-0 font-display text-[34px] font-medium leading-[40px] tracking-[-0.01em] text-ink lg:text-[40px] lg:leading-[44px]">
                See what the kernel saw, what was decided, and why.
              </h1>

              <p className="m-0 max-w-[58ch] text-subtitle font-normal text-ink-muted">
                Ometsuke is an open web console, CEL + AI decision engine, and read-only DFIR workbench for Cilium
                Tetragon. It combines kernel eBPF telemetry, calibrated probability judges, evidence-cited LLM
                investigation, and a {ALL_MCP_TOOLS.length}-tool MCP agent interface &mdash; while keeping every kill or
                enforcement action behind an explicit human seal.
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-[10px]">
              <Link
                to="/docs/installation"
                className="inline-flex h-[34px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
              >
                Read the quickstart
              </Link>
              <Link
                to="/reference/policies"
                className="inline-flex h-[34px] items-center border border-border-strong bg-transparent px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                Browse {ALL_POLICIES.length} policies
              </Link>
              <Link
                to="/docs/architecture/overview"
                className="inline-flex h-[34px] items-center border border-border-strong bg-transparent px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                System architecture
              </Link>
            </div>

            <div className="border border-border bg-surface-sunken">
              <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[10px] py-[6px]">
                <div className="flex flex-wrap gap-[4px]" role="tablist" aria-label="Quickstart modes">
                  {QUICKSTART_TABS.map((tab) => (
                    <button
                      key={tab.id}
                      type="button"
                      role="tab"
                      aria-selected={qsTab === tab.id}
                      onClick={() => setQsTab(tab.id)}
                      className={cx(
                        'border px-[8px] py-[3px] text-label uppercase tracking-[0.06em] rounded-sm',
                        qsTab === tab.id
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-transparent bg-transparent text-ink-muted hover:text-ink',
                      )}
                    >
                      {tab.label}
                    </button>
                  ))}
                </div>
                <CopyButton text={activeQs.code} />
              </div>
              <pre
                tabIndex={0}
                aria-label={`${activeQs.label} quickstart command`}
                className="m-0 overflow-x-auto px-[14px] py-[12px] font-mono text-code text-ink"
              >
                <code>{activeQs.code}</code>
              </pre>
              <div className="border-t border-border px-[14px] py-[7px] text-caption text-ink-muted">
                {activeQs.note}
              </div>
            </div>
          </div>

          <div className="flex flex-col gap-[10px] lg:col-span-6">
            <div className="flex items-center justify-between">
              <span className="text-label uppercase tracking-[0.06em] text-ink-muted">
                Real console captures · switches with theme
              </span>
              <span className="font-mono text-code-sm text-live">Linux 6.12 · Tetragon 1.8.0</span>
            </div>
            <ThemeScreenshot base={activeShot.base} caption={activeShot.caption} priority />
            <div className="grid grid-cols-2 gap-[6px] sm:grid-cols-4">
              {GALLERY.map((item, idx) => (
                <button
                  key={item.base}
                  type="button"
                  onClick={() => setShotIdx(idx)}
                  className={cx(
                    'border px-[8px] py-[6px] text-left text-caption rounded-sm',
                    idx === shotIdx
                      ? 'border-live bg-surface-raised font-semibold text-ink'
                      : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                  )}
                >
                  {item.label}
                </button>
              ))}
            </div>
          </div>
        </div>
      </Panel>

      <HomeAiSection />

      <Panel className="p-[20px]">
        <div className="mb-[14px] flex flex-wrap items-baseline justify-between gap-[8px]">
          <h2 className="m-0 font-display text-heading font-medium text-ink">How a kernel event reaches the desk</h2>
          <Link to="/docs/architecture/overview" className="text-body-strong text-link">
            Read the four-layer architecture
          </Link>
        </div>
        <div className="grid grid-cols-1 gap-[12px] md:grid-cols-4">
          {PIPELINE_STAGES.map((stage) => (
            <div key={stage.step} className="border border-border bg-surface-sunken p-[14px]">
              <div className="mb-[6px]">
                <Tag tone={stage.tone}>{stage.step}</Tag>
              </div>
              <div className="mb-[4px] text-subtitle text-ink">{stage.title}</div>
              <p className="m-0 text-caption leading-[18px] text-ink-muted">{stage.body}</p>
            </div>
          ))}
        </div>
      </Panel>

      <div className="grid grid-cols-1 gap-[16px] md:grid-cols-2">
        {PILLARS.map((p) => {
          const Icon = p.icon
          return (
            <Link key={p.to} to={p.to} className="group block text-ink hover:text-ink">
              <Panel className="h-full p-[20px] transition-colors group-hover:border-live group-hover:bg-surface-raised">
                <div className="mb-[10px] flex items-center justify-between gap-[10px]">
                  <div className="flex items-center gap-[10px]">
                    <span className="inline-flex h-[28px] w-[28px] items-center justify-center border border-border-strong bg-surface-sunken text-ink">
                      <Icon size={16} />
                    </span>
                    <span className="text-title text-ink">{p.title}</span>
                  </div>
                  <Tag tone="info">{p.tag}</Tag>
                </div>
                <p className="m-0 text-body text-ink-muted">{p.text}</p>
              </Panel>
            </Link>
          )
        })}
      </div>

      <Panel className="p-[20px]">
        <div className="mb-[14px] flex flex-wrap items-baseline justify-between gap-[8px]">
          <h2 className="m-0 font-display text-heading font-medium text-ink">Generated directly from repository sources</h2>
          <span className="text-caption text-ink-muted">Every count, schema, and YAML below is parsed at build time.</span>
        </div>
        <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2 lg:grid-cols-4">
          <ExplorerCard
            to="/reference/policies"
            icon={PolicyIcon}
            count={`${ALL_POLICIES.length}`}
            unit="policies · 6 packs"
            title="TracingPolicy Catalog"
            desc="Filter by category, starter pack, or hook type and copy validated monitor-first YAML."
          />
          <ExplorerCard
            to="/reference/graphs"
            icon={RouteIcon}
            count={`${ALL_GRAPHS.length}`}
            unit="YAML graphs"
            title="CEL Decision Graphs"
            desc="Inspect diamond predicates, judge probability thresholds, and MITRE mappings."
          />
          <ExplorerCard
            to="/reference/api"
            icon={HostIcon}
            count={`${ALL_ENDPOINTS.length}`}
            unit="OpenAPI endpoints"
            title="HTTP API Reference"
            desc="Every route from api/openapi.yaml with auth boundary, parameters, and curl examples."
          />
          <ExplorerCard
            to="/reference/mcp"
            icon={WatchIcon}
            count={`${ALL_MCP_TOOLS.length}`}
            unit={`${ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length} read · ${ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length} proposal`}
            title="MCP Agent Tools"
            desc="Schemas, untrusted-data framing, and stdio bridge configuration for AI agents."
          />
        </div>
      </Panel>
    </div>
  )
}

function ExplorerCard({
  to,
  icon: Icon,
  count,
  unit,
  title,
  desc,
}: {
  to: string
  icon: typeof PolicyIcon
  count: string
  unit: string
  title: string
  desc: string
}) {
  return (
    <Link to={to} className="group block text-ink hover:text-ink">
      <div className="flex h-full flex-col justify-between border border-border bg-surface-sunken p-[14px] transition-colors group-hover:border-live group-hover:bg-surface-raised">
        <div>
          <div className="mb-[8px] flex items-center justify-between">
            <Icon size={18} className="text-live" />
            <span className="font-mono text-code-sm tabular text-ink-muted">{unit}</span>
          </div>
          <div className="font-mono text-[24px] font-medium leading-[28px] tabular text-ink">{count}</div>
          <div className="mt-[4px] text-subtitle text-ink">{title}</div>
          <p className="mt-[4px] mb-0 text-caption text-ink-muted">{desc}</p>
        </div>
        <div className="mt-[12px] text-label uppercase tracking-[0.06em] text-link group-hover:text-ink">
          Open explorer →
        </div>
      </div>
    </Link>
  )
}
