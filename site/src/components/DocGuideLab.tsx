import { useEffect, useState } from 'react'
import { cx, Tag, ThemeScreenshot } from '@/components/Primitives'
import { InteractiveConsole, type SandboxTab } from '@/components/sandbox/InteractiveConsole'
import { type ScenarioId, ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'

export interface DocLabConfig {
  sandboxTab: SandboxTab
  scenarioId: ScenarioId
  defaultView: 'interactive' | 'simulator'
  labContext: string
}

const GUIDE_LAB_MAP: Record<string, DocLabConfig> = {
  // Start & Operations
  installation: { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'interactive', labContext: 'Quickstart & 1-click onboarding' },
  operations: { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'interactive', labContext: 'Linux agent & Tetragon runtime' },
  systemd: { sandboxTab: 'kernel', scenarioId: 'fileless-dfir', defaultView: 'simulator', labContext: 'Non-root systemd & capability bounds' },
  'development-compose': { sandboxTab: 'events', scenarioId: 'cel-alert-pipeline', defaultView: 'interactive', labContext: 'Synthetic replay & local alert stack' },
  'backup-recovery': { sandboxTab: 'events', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'SQLite WAL durability & recovery' },
  // Forensics & Defense
  forensics: { sandboxTab: 'kernel', scenarioId: 'fileless-dfir', defaultView: 'interactive', labContext: 'Ring 0/3 VMA, FIM, IOC & DFIR' },
  'threat-investigation': { sandboxTab: 'events', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'MITRE ATT&CK kill-chain triage' },
  'workload-egress': { sandboxTab: 'kernel', scenarioId: 'workload-egress-seal', defaultView: 'simulator', labContext: 'cgroup v2 egress allowlist & seal' },
  'autonomous-protection': { sandboxTab: 'decision', scenarioId: 'mcp-read-only', defaultView: 'simulator', labContext: 'Non-enforcing proposals & revocation' },
  'ai-agent-guard': { sandboxTab: 'kernel', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'AI coding agents, IMDS, GPU & MCP guard' },
  'enterprise-governance': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'simulator', labContext: 'Four-Eyes seals, Lateral 3D, NIS2/AI Act & GitOps' },
  // Decisions, AI & Fleet
  'decision-graph': { sandboxTab: 'decision', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'Bounded CEL & judge probability' },
  'language-models': { sandboxTab: 'decision', scenarioId: 'mcp-read-only', defaultView: 'simulator', labContext: 'Hostile-data framing & UTC spend caps' },
  alerts: { sandboxTab: 'events', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'HMAC outbox & multi-channel routing' },
  'fleet-and-auth': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'interactive', labContext: 'Post-Quantum fleet & OIDC RBAC' },
  // Architecture & Security
  'architecture/overview': { sandboxTab: 'isometric', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'Clean architecture trust boundaries' },
  'architecture/domain': { sandboxTab: 'decision', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'Pure Go domain rules & CEL eval' },
  'architecture/application': { sandboxTab: 'decision', scenarioId: 'mcp-read-only', defaultView: 'simulator', labContext: 'Use cases, ports & seal workflows' },
  'architecture/adapters': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'simulator', labContext: 'Tetragon gRPC, PQ RPC & 28 MCP tools' },
  'architecture/runtime': { sandboxTab: 'kernel', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'Loopback, seals & prompt-injection defense' },
  'architecture/quality': { sandboxTab: 'decision', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'Single sources, contract suites & CI' },
  'product-requirements': { sandboxTab: 'isometric', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'Operator guarantees & zero auto-kill' },
  design: { sandboxTab: 'isometric', scenarioId: 'workload-egress-seal', defaultView: 'interactive', labContext: 'Flat-ink isometric console language' },
  security: { sandboxTab: 'kernel', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'Ring 0 threat model & zero auto-enforce' },
  'formal-verification': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'simulator', labContext: 'TLA+ / TLC 2.19 · 6 specs · 1,936,802 states verified' },
  // Research & Verification
  'research/index': { sandboxTab: 'kernel', scenarioId: 'fileless-dfir', defaultView: 'simulator', labContext: 'Primary-source Tetragon & eBPF proofs' },
  'research/ebpf-fundamentals': { sandboxTab: 'kernel', scenarioId: 'ai-prompt-injection', defaultView: 'simulator', labContext: 'kprobes, BPF LSM fmod_ret & verifier' },
  'research/tetragon-tracing-policy': { sandboxTab: 'kernel', scenarioId: 'workload-egress-seal', defaultView: 'simulator', labContext: 'Monitor vs enforce & Override semantics' },
  'research/tetragon-events': { sandboxTab: 'events', scenarioId: 'fileless-dfir', defaultView: 'simulator', labContext: 'ProcessExec, LSM & lineage cache' },
  'research/tetragon-api': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'simulator', labContext: 'Unix gRPC socket & ACL isolation' },
  'research/tetragon-operations': { sandboxTab: 'kernel', scenarioId: 'fileless-dfir', defaultView: 'simulator', labContext: 'Ring buffers & Linux 6.12 constraints' },
  'research/decision-models': { sandboxTab: 'decision', scenarioId: 'cel-alert-pipeline', defaultView: 'simulator', labContext: 'Calibrated judge probabilities & bounds' },
  'research/defensive-evaluation': { sandboxTab: 'decision', scenarioId: 'mcp-read-only', defaultView: 'simulator', labContext: 'Adversarial prompt-injection evaluation' },
  'research/console-runtime-review': { sandboxTab: 'events', scenarioId: 'mcp-read-only', defaultView: 'interactive', labContext: 'API wiring & sealed transitions review' },
  'research/lab-validation': { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'interactive', labContext: 'Real Debian 13 Linux 6.12 lab runs' },
  contributing: { sandboxTab: 'isometric', scenarioId: 'mcp-read-only', defaultView: 'simulator', labContext: 'Architecture rules & Linux 6.12 Lab flow' },
  changelog: { sandboxTab: 'isometric', scenarioId: 'pq-reverse-rpc', defaultView: 'interactive', labContext: 'Release milestones & live console' },
}

const DEFAULT_LAB: DocLabConfig = {
  sandboxTab: 'isometric',
  scenarioId: 'ai-prompt-injection',
  defaultView: 'simulator',
  labContext: 'Interactive Ring 0 → Human Seal architecture',
}

interface DocGuideLabProps {
  slug: string
  screenshots?: { base: string; caption: string }[]
}

export function DocGuideLab({ slug, screenshots }: DocGuideLabProps) {
  const cfg = GUIDE_LAB_MAP[slug] ?? DEFAULT_LAB
  const [mode, setMode] = useState<'simulator' | 'interactive' | 'captures'>(cfg.defaultView)
  const [shotIdx, setShotIdx] = useState(0)
  const [collapsed, setCollapsed] = useState(false)

  useEffect(() => {
    const next = GUIDE_LAB_MAP[slug] ?? DEFAULT_LAB
    setMode(next.defaultView)
    setShotIdx(0)
    setCollapsed(false)
  }, [slug])

  const hasCaptures = Boolean(screenshots && screenshots.length > 0)

  return (
    <section aria-label="Interactive guide lab" className="space-y-[10px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px] border border-border bg-surface px-[12px] py-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <Tag tone="live">Interactive Guide Lab</Tag>
          <span className="font-mono text-code-sm text-ink-muted">{cfg.labContext}</span>
        </div>

        <div className="flex flex-wrap items-center gap-[6px]">
          <button
            type="button"
            aria-pressed={!collapsed && mode === 'simulator'}
            onClick={() => {
              setCollapsed(false)
              setMode('simulator')
            }}
            className={cx(
              'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
              !collapsed && mode === 'simulator'
                ? 'border-live bg-surface-raised text-ink'
                : 'border-border bg-surface-sunken text-ink-muted hover:text-ink',
            )}
          >
            Isometric Scenario Simulator
          </button>
          <button
            type="button"
            aria-pressed={!collapsed && mode === 'interactive'}
            onClick={() => {
              setCollapsed(false)
              setMode('interactive')
            }}
            className={cx(
              'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
              !collapsed && mode === 'interactive'
                ? 'border-live bg-surface-raised text-ink'
                : 'border-border bg-surface-sunken text-ink-muted hover:text-ink',
            )}
          >
            Interactive 3D Dashboard
          </button>
          {hasCaptures && (
            <button
              type="button"
              aria-pressed={!collapsed && mode === 'captures'}
              onClick={() => {
                setCollapsed(false)
                setMode('captures')
              }}
              className={cx(
                'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                !collapsed && mode === 'captures'
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface-sunken text-ink-muted hover:text-ink',
              )}
            >
              Real Linux Captures
            </button>
          )}
          <button
            type="button"
            aria-expanded={!collapsed}
            onClick={() => setCollapsed((v) => !v)}
            className="border border-border bg-transparent px-[8px] py-[4px] text-label uppercase tracking-[0.06em] text-ink-muted hover:text-ink rounded-sm"
          >
            {collapsed ? 'Expand' : 'Hide'}
          </button>
        </div>
      </div>

      {!collapsed &&
        (mode === 'simulator' ? (
          <ScenarioSimulator key={`sim-${slug}`} initialScenario={cfg.scenarioId} />
        ) : mode === 'interactive' ? (
          <InteractiveConsole key={`con-${slug}`} initialTab={cfg.sandboxTab} />
        ) : (
          screenshots &&
          screenshots.length > 0 && (
            <div className="space-y-[8px]">
              {screenshots.length > 1 && (
                <div className="flex flex-wrap items-center gap-[6px]">
                  <span className="mr-[4px] text-label uppercase tracking-[0.06em] text-ink-muted">Console views</span>
                  {screenshots.map((s, idx) => (
                    <button
                      key={s.base}
                      type="button"
                      onClick={() => setShotIdx(idx)}
                      className={cx(
                        'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                        idx === shotIdx
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {s.base.replace(/-/g, ' ')}
                    </button>
                  ))}
                </div>
              )}
              <ThemeScreenshot
                base={(screenshots[shotIdx] ?? screenshots[0]).base}
                caption={(screenshots[shotIdx] ?? screenshots[0]).caption}
              />
            </div>
          )
        ))}
    </section>
  )
}
