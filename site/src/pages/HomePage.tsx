import { useState } from 'react'
import { Link } from 'react-router'
import { CopyButton, cx, Panel, Tag, ThemeScreenshot } from '@/components/Primitives'
import { InteractiveConsole } from '@/components/sandbox/InteractiveConsole'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_ENDPOINTS, ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, STARTER_PACKS } from '@/data/content'
import { HostIcon, PolicyIcon, RouteIcon, WatchIcon } from '@/generated/icons'
import { HomeAiEraSection } from './HomeAiEraSection'
import { HomeAiSection } from './HomeAiSection'
import { HomeComplianceSection } from './HomeComplianceSection'
import { HomeEngagementSection } from './HomeEngagementSection'
import { HomeFormalProofSection } from './HomeFormalProofSection'
import { HomeFourEyesSection } from './HomeFourEyesSection'
import { HomeHeroSection } from './HomeHeroSection'
import { HomeUseCasesSection } from './HomeUseCasesSection'
import { buildPillars, GALLERY, PIPELINE_STAGES, QUICKSTART_TABS } from './homeData'

export function HomePage() {
  const [qsTab, setQsTab] = useState<(typeof QUICKSTART_TABS)[number]['id']>('pq-fleet')
  const [consoleView, setConsoleView] = useState<'interactive' | 'captures'>('interactive')
  const [shotIdx, setShotIdx] = useState(0)

  const activeQs = QUICKSTART_TABS.find((t) => t.id === qsTab) ?? QUICKSTART_TABS[0]
  const activeShot = GALLERY[shotIdx] ?? GALLERY[0]
  const mcpReadOnly = ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length
  const mcpProposal = ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length
  const pillars = buildPillars(mcpReadOnly, mcpProposal)

  return (
    <div className="mx-auto max-w-[1280px] space-y-[26px] px-[20px] py-[24px] lg:px-[32px]">
      <HomeHeroSection />

      {/* BUYER-SPECIFIC OUTCOMES (CISO · VP PLATFORM · AI SECURITY) */}
      <HomeUseCasesSection />

      {/* INTERACTIVE FOUR-EYES & AI-AGENT RING 0 GUARD WORKBENCH */}
      <HomeFourEyesSection />

      {/* INTERACTIVE USABLE CONSOLE RIGHT ON THE HOMEPAGE */}
      <section id="live-sandbox" aria-label="Interactive Ometsuke console" className="space-y-[10px]">
        <div className="flex flex-wrap items-center justify-between gap-[10px]">
          <div>
            <h2 className="m-0 font-display text-heading font-medium text-ink">
              Evaluate the live console right here — zero signup required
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

      {/* FORMAL VERIFICATION PROOF WALL (TLA+ / TLC 2.19) */}
      <HomeFormalProofSection />

      {/* ENTERPRISE GOVERNANCE & MULTI-FRAMEWORK COMPLIANCE */}
      <HomeComplianceSection />

      {/* COMPETITIVE POSITIONING: WHY OMETSUKE IN THE AI ERA */}
      <HomeAiEraSection />

      {/* INTERACTIVE ISOMETRIC ARCHITECTURE SCENARIO SIMULATORS */}
      <section id="scenarios" aria-label="Interactive isometric scenario simulators">
        <ScenarioSimulator
          initialScenario="ai-prompt-injection"
          heading="Walk stakeholders through every attack & defense layer in 30 seconds"
        />
      </section>

      {/* HOW OMETSUKE USES AI SAFELY */}
      <HomeAiSection />

      {/* ENTERPRISE ENGAGEMENT TIERS & INTERACTIVE PILOT CONFIGURATOR */}
      <HomeEngagementSection />

      {/* QUICKSTART COMMANDS */}
      <Panel id="quickstart" className="p-[20px]">
        <div className="mb-[12px] flex flex-wrap items-baseline justify-between gap-[8px]">
          <h2 className="m-0 font-display text-heading font-medium text-ink">
            Deploy in 60 seconds — single host, local 9-stage lab, or unlimited PQ fleet
          </h2>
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
            aria-label={`${activeQs.label} quickstart command`}
            className="m-0 overflow-x-auto whitespace-pre-wrap break-words px-[14px] py-[12px] font-mono text-code text-ink"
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
            Read the four-layer architecture →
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
        {pillars.map((p) => {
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
          <ExplorerCard to="/reference/policies" icon={PolicyIcon} count={`${ALL_POLICIES.length}`} unit={`policies · ${STARTER_PACKS.length} packs`} title="TracingPolicy Catalog" desc="Filter by category, starter pack, or hook type and copy validated monitor-first YAML." />
          <ExplorerCard to="/reference/graphs" icon={RouteIcon} count={`${ALL_GRAPHS.length}`} unit="YAML graphs" title="CEL Decision Graphs" desc="Inspect diamond predicates, judge probability thresholds, and MITRE mappings." />
          <ExplorerCard to="/reference/api" icon={HostIcon} count={`${ALL_ENDPOINTS.length}`} unit="OpenAPI endpoints" title="HTTP API Reference" desc="Every route from api/openapi.yaml with auth boundary, parameters, and curl examples." />
          <ExplorerCard to="/reference/mcp" icon={WatchIcon} count={`${ALL_MCP_TOOLS.length}`} unit={`${mcpReadOnly} read · ${mcpProposal} proposal`} title="MCP Agent Tools" desc="Schemas, untrusted-data framing, and stdio bridge configuration for AI agents." />
        </div>
      </Panel>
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
