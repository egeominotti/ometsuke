import { useState } from 'react'
import { Link } from 'react-router'
import { InteractiveConsole } from '@/components/sandbox/InteractiveConsole'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_ENDPOINTS, ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, assetUrl } from '@/data/content'
import { HostIcon, PolicyIcon, RouteIcon, WatchIcon } from '@/generated/icons'
import { CopyButton, cx, Panel, Tag, ThemeScreenshot } from '@/components/Primitives'
import { HeroIsometricStack } from './HeroIsometricStack'
import { HomeAiEraSection } from './HomeAiEraSection'
import { HomeAiSection } from './HomeAiSection'
import { GALLERY, PILLARS, PIPELINE_STAGES, QUICKSTART_TABS } from './homeData'

export function HomePage() {
  const [qsTab, setQsTab] = useState<(typeof QUICKSTART_TABS)[number]['id']>('pq-fleet')
  const [consoleView, setConsoleView] = useState<'interactive' | 'captures'>('interactive')
  const [shotIdx, setShotIdx] = useState(0)
  const activeQs = QUICKSTART_TABS.find((t) => t.id === qsTab) ?? QUICKSTART_TABS[0]
  const activeShot = GALLERY[shotIdx] ?? GALLERY[0]

  return (
    <div className="mx-auto max-w-[1280px] space-y-[24px] px-[20px] py-[28px] lg:px-[32px]">
      {/* EPIC HERO */}
      <Panel ticks className="p-[24px] lg:p-[32px]">
        <div className="grid grid-cols-1 gap-[28px] lg:grid-cols-12">
          <div className="flex flex-col justify-between gap-[20px] lg:col-span-6">
            <div className="space-y-[14px]">
              <div className="flex items-center gap-[12px]">
                <img
                  src={assetUrl('ometsuke-icon.svg')}
                  alt="Ometsuke inspector emblem"
                  width={54}
                  height={54}
                  className="block shrink-0 border border-border bg-brand-night p-[4px]"
                />
                <div className="flex flex-wrap items-center gap-[6px]">
                  <Tag tone="critical">Built for the AI Era</Tag>
                  <Tag tone="live">Post-Quantum TLS 1.3</Tag>
                  <Tag tone="success">Tetragon v1.8.0</Tag>
                  <Tag tone="warning">Zero auto-enforce</Tag>
                </div>
              </div>

              <h1 className="m-0 font-display text-[36px] font-medium leading-[42px] tracking-[-0.015em] text-ink lg:text-[44px] lg:leading-[48px]">
                The kernel-level control plane for the AI agent era.
              </h1>

              <p className="m-0 max-w-[60ch] text-subtitle font-normal text-ink-muted">
                AI coding agents, MCP runners, and autonomous workloads execute real commands on Linux. Ometsuke puts
                Cilium Tetragon eBPF truth, Go 1.27 Post-Quantum Zero-Trust fleet control (
                <span className="font-mono text-code-sm text-ink">X25519MLKEM768 + ML-DSA-65</span>), calibrated risk
                judgment, and {ALL_MCP_TOOLS.length} read-only/proposal MCP tools behind one unbypassable boundary: an
                explicit human seal.
              </p>
            </div>

          <div className="flex flex-wrap items-center gap-[10px]">
            <a href="#live-sandbox" className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm">
              Use interactive console ↓
            </a>
            <a href="#scenarios" className="inline-flex h-[36px] items-center border border-border-strong bg-transparent px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm">
              Isometric simulators ↓
            </a>
            <Link to="/docs/fleet-and-auth" className="inline-flex h-[36px] items-center border border-border-strong bg-transparent px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm">
              PQ fleet setup
            </Link>
          </div>

            <div className="grid grid-cols-2 gap-[8px] border-t border-border pt-[14px] sm:grid-cols-4">
              <MetricCell value={`${ALL_POLICIES.length}`} label="Monitor policies" tone="live" />
              <MetricCell value={`${ALL_MCP_TOOLS.length}`} label="MCP tools (0 kill)" tone="success" />
              <MetricCell value="PQ 1.3" label="ML-DSA-65 + X-Wing" tone="live" />
              <MetricCell value="0" label="Inbound host ports" tone="warning" />
            </div>
          </div>

          <div className="lg:col-span-6">
            <HeroIsometricStack />
          </div>
        </div>
      </Panel>

      {/* INTERACTIVE USABLE CONSOLE RIGHT ON THE HOMEPAGE */}
      <section id="live-sandbox" aria-label="Interactive Ometsuke console" className="space-y-[10px]">
        <div className="flex flex-wrap items-center justify-between gap-[10px]">
          <div>
            <h2 className="m-0 font-display text-heading font-medium text-ink">
              Try the isometric console right here — live in your browser
            </h2>
            <p className="m-0 text-caption text-ink-muted">
              Switch between the interactive multi-node sandbox and real Linux 6.12 + Tetragon v1.8.0 captures.
            </p>
          </div>
          <div className="flex items-center gap-[6px]">
            <button
              type="button"
              aria-pressed={consoleView === 'interactive'}
              onClick={() => setConsoleView('interactive')}
              className={cx(
                'h-[30px] border px-[12px] text-label uppercase tracking-[0.06em] rounded-sm',
                consoleView === 'interactive'
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              Interactive Console (Isometric)
            </button>
            <button
              type="button"
              aria-pressed={consoleView === 'captures'}
              onClick={() => setConsoleView('captures')}
              className={cx(
                'h-[30px] border px-[12px] text-label uppercase tracking-[0.06em] rounded-sm',
                consoleView === 'captures'
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              Real Linux 6.12 Captures
            </button>
          </div>
        </div>

        {consoleView === 'interactive' ? (
          <InteractiveConsole initialTab="isometric" />
        ) : (
          <Panel className="space-y-[12px] p-[16px]">
            <ThemeScreenshot base={activeShot.base} caption={activeShot.caption} />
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
          </Panel>
        )}
      </section>

      {/* FLAGSHIP MANIFESTO: WHY OMETSUKE IN THE AI ERA */}
      <HomeAiEraSection />

      {/* INTERACTIVE ISOMETRIC ARCHITECTURE SCENARIO SIMULATORS */}
      <section id="scenarios" aria-label="Interactive isometric scenario simulators">
        <ScenarioSimulator
          initialScenario="ai-prompt-injection"
          heading="Step-by-step isometric simulators — understand every layer in 30 seconds"
        />
      </section>

      {/* HOW OMETSUKE USES AI SAFELY */}
      <HomeAiSection />

      {/* QUICKSTART COMMANDS */}
      <Panel className="p-[20px]">
        <div className="mb-[12px] flex flex-wrap items-baseline justify-between gap-[8px]">
          <h2 className="m-0 font-display text-heading font-medium text-ink">Deploy in 60 seconds — single host or unlimited PQ fleet</h2>
          <Link to="/docs/installation" className="text-body-strong text-link">
            Full installation &amp; hardening guide →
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
                    'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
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
          <div className="border-t border-border px-[14px] py-[7px] text-caption text-ink-muted">{activeQs.note}</div>
        </div>
      </Panel>

      {/* 4-STAGE PIPELINE */}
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
              <div className="mb-[6px]"><Tag tone={stage.tone}>{stage.step}</Tag></div>
              <div className="mb-[4px] text-subtitle text-ink">{stage.title}</div>
              <p className="m-0 text-caption leading-[18px] text-ink-muted">{stage.body}</p>
            </div>
          ))}
        </div>
      </Panel>

      {/* CORE PILLARS */}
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

      {/* SINGLE-SOURCE-OF-TRUTH EXPLORERS */}
      <Panel className="p-[20px]">
        <div className="mb-[14px] flex flex-wrap items-baseline justify-between gap-[8px]">
          <h2 className="m-0 font-display text-heading font-medium text-ink">Generated directly from repository sources</h2>
          <span className="text-caption text-ink-muted">Every count, schema, and YAML below is parsed at build time.</span>
        </div>
        <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2 lg:grid-cols-4">
          <ExplorerCard to="/reference/policies" icon={PolicyIcon} count={`${ALL_POLICIES.length}`} unit="policies · 6 packs" title="TracingPolicy Catalog" desc="Filter by category, starter pack, or hook type and copy validated monitor-first YAML." />
          <ExplorerCard to="/reference/graphs" icon={RouteIcon} count={`${ALL_GRAPHS.length}`} unit="YAML graphs" title="CEL Decision Graphs" desc="Inspect diamond predicates, judge probability thresholds, and MITRE mappings." />
          <ExplorerCard to="/reference/api" icon={HostIcon} count={`${ALL_ENDPOINTS.length}`} unit="OpenAPI endpoints" title="HTTP API Reference" desc="Every route from api/openapi.yaml with auth boundary, parameters, and curl examples." />
          <ExplorerCard to="/reference/mcp" icon={WatchIcon} count={`${ALL_MCP_TOOLS.length}`} unit={`${ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length} read · ${ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length} proposal`} title="MCP Agent Tools" desc="Schemas, untrusted-data framing, and stdio bridge configuration for AI agents." />
        </div>
      </Panel>
    </div>
  )
}

function MetricCell({ value, label, tone }: { value: string; label: string; tone: 'live' | 'success' | 'warning' }) {
  const toneCls = tone === 'live' ? 'text-live' : tone === 'success' ? 'text-success' : 'text-warning'
  return (
    <div className="border border-border bg-surface-sunken px-[10px] py-[8px]">
      <div className={cx('font-mono text-[18px] font-semibold leading-[22px] tabular', toneCls)}>{value}</div>
      <div className="mt-[2px] text-[11px] text-ink-muted">{label}</div>
    </div>
  )
}

function ExplorerCard({ to, icon: Icon, count, unit, title, desc }: { to: string; icon: typeof PolicyIcon; count: string; unit: string; title: string; desc: string }) {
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
        <div className="mt-[12px] text-label uppercase tracking-[0.06em] text-link group-hover:text-ink">Open explorer →</div>
      </div>
    </Link>
  )
}
