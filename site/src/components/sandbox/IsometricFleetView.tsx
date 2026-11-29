import { cx, PolicyBlock, Tag } from '@/components/Primitives'
import type { SandboxNode } from './sandboxData'

function cubeClasses(status: SandboxNode['status']) {
  if (status === 'online') {
    return {
      top: 'fill-(--figure-block-top)',
      left: 'fill-success',
      right: 'fill-(--figure-block-side)',
      stroke: 'stroke-border-strong',
      dash: undefined,
    }
  }
  if (status === 'degraded') {
    return {
      top: 'fill-warning-soft',
      left: 'fill-warning',
      right: 'fill-surface-raised',
      stroke: 'stroke-warning',
      dash: undefined,
    }
  }
  return {
    top: 'fill-danger-soft',
    left: 'fill-danger',
    right: 'fill-surface-sunken',
    stroke: 'stroke-danger',
    dash: '3 2',
  }
}

function IsoCube({ node, selected }: { node: SandboxNode; selected: boolean }) {
  const c = cubeClasses(node.status)
  return (
    <svg width={56} height={52} viewBox="0 0 64 60" aria-hidden="true" className="shrink-0 overflow-visible">
      <path d="M32 45L54 34L32 23L10 34Z" className="fill-surface-sunken stroke-border" strokeWidth={1} />
      <path d="M32 34L50 25V35L32 44Z" className={cx(c.right, c.stroke)} strokeWidth={1.2} strokeDasharray={c.dash} />
      <path d="M32 34L14 25V35L32 44Z" className={cx(c.left, c.stroke)} strokeWidth={1.2} strokeDasharray={c.dash} />
      <path d="M32 9L50 18L32 27L14 18Z" className={cx(c.top, c.stroke)} strokeWidth={1.2} strokeDasharray={c.dash} />
      <path d="M14 18L32 27V34L14 25Z" className={cx(c.left, c.stroke)} strokeWidth={1.2} strokeDasharray={c.dash} />
      <path d="M50 18L32 27V34L50 25Z" className={cx(c.right, c.stroke)} strokeWidth={1.2} strokeDasharray={c.dash} />
      {node.tunnelLive && <path d="M32 13L38 16L32 19L26 16Z" className="fill-live stroke-bg" strokeWidth={1} />}
      {node.dfirRisk > 0 && <rect x={44} y={7} width={12} height={10} className="fill-danger stroke-bg" strokeWidth={1} />}
      {selected && (
        <g className="fill-none stroke-live" strokeWidth={1.7}>
          <path d="M4 11V4H11" />
          <path d="M53 4H60V11" />
          <path d="M4 47V54H11" />
          <path d="M53 54H60V47" />
        </g>
      )}
    </svg>
  )
}

const CLUSTER_META = [
  { id: 'ai-inference', label: 'AI-INFERENCE · GPU & AGENTS', note: 'Coding agents, MCP runners & vLLM' },
  { id: 'prod-eu', label: 'PROD-EU · CORE SERVICES', note: 'Checkout API, PostgreSQL & CI signer' },
  { id: 'edge-us', label: 'EDGE-US · PUBLIC INGRESS', note: 'Envoy WAF & WireGuard relays' },
] as const

export interface IsometricFleetViewProps {
  nodes: SandboxNode[]
  selectedId: string
  onSelect: (id: string) => void
  onInspectLedger: (nodeId: string) => void
  onSimulateAttack: () => void
  simulatedCount: number
}

export function IsometricFleetView({
  nodes,
  selectedId,
  onSelect,
  onInspectLedger,
  onSimulateAttack,
  simulatedCount,
}: IsometricFleetViewProps) {
  const selected = nodes.find((n) => n.id === selectedId) ?? nodes[0]
  const liveCount = nodes.filter((n) => n.tunnelLive).length

  return (
    <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-12">
      <div className="border border-border bg-surface lg:col-span-7">
        <div className="flex flex-wrap items-center justify-between gap-[10px] border-b border-border bg-surface-sunken px-[14px] py-[10px]">
          <div className="flex items-center gap-[10px]">
            <svg width={38} height={36} viewBox="0 0 48 44" aria-hidden="true" className="shrink-0">
              <path d="M24 3L42 12L24 21L6 12Z" className="fill-accent stroke-ink" strokeWidth={1.2} />
              <path d="M6 12L24 21V36L6 27Z" className="fill-surface-raised stroke-ink" strokeWidth={1.2} />
              <path d="M42 12L24 21V36L42 27Z" className="fill-surface stroke-ink" strokeWidth={1.2} />
              <path d="M24 8L30 11L24 14L18 11Z" className="fill-live" />
            </svg>
            <div>
              <div className="font-mono text-code-sm font-semibold text-ink">
                OMETSUKE HUB · POST-QUANTUM ISOMETRIC FLEET
              </div>
              <div className="text-caption text-ink-muted">
                TLS 1.3 X25519MLKEM768 · Composite ML-DSA-65 + Ed25519 · {liveCount}/{nodes.length} live tunnels
              </div>
            </div>
          </div>
          <button
            type="button"
            onClick={onSimulateAttack}
            className="h-[28px] border border-warning bg-warning-soft px-[10px] font-mono text-label uppercase tracking-[0.06em] text-warning hover:opacity-90 rounded-sm"
          >
            {simulatedCount > 0 ? `Simulate AI probe (${simulatedCount})` : 'Simulate AI prompt-injection probe'}
          </button>
        </div>

        <div className="dot-grid space-y-[12px] p-[14px]">
          {CLUSTER_META.map((cluster) => {
            const list = nodes.filter((n) => n.cluster === cluster.id)
            return (
              <div key={cluster.id} className="border border-border bg-surface/95 p-[10px]">
                <div className="mb-[8px] flex flex-wrap items-center justify-between gap-[6px] border-b border-border pb-[6px]">
                  <span className="font-mono text-code-sm font-semibold text-ink">{cluster.label}</span>
                  <span className="text-caption text-ink-muted">{cluster.note}</span>
                </div>
                <div className="grid grid-cols-1 gap-[8px] sm:grid-cols-2">
                  {list.map((node) => {
                    const active = node.id === selected.id
                    return (
                      <button
                        key={node.id}
                        type="button"
                        aria-pressed={active}
                        onClick={() => onSelect(node.id)}
                        className={cx(
                          'flex items-center gap-[10px] border p-[9px] text-left transition-colors',
                          active
                            ? 'border-live bg-surface-raised'
                            : 'border-border bg-bg hover:border-border-strong',
                        )}
                      >
                        <IsoCube node={node} selected={active} />
                        <div className="min-w-0 flex-1 space-y-[3px]">
                          <div className="truncate font-mono text-code-sm font-semibold text-ink">{node.id}</div>
                          <div className="truncate text-caption text-ink-muted">{node.role}</div>
                          <div className="flex flex-wrap items-center gap-[4px]">
                            <Tag tone={node.status === 'online' ? 'success' : node.status === 'degraded' ? 'warning' : 'danger'}>
                              {node.status}
                            </Tag>
                            <Tag tone="live">PQ</Tag>
                            {node.tunnelLive && <Tag tone="info">TUNNEL</Tag>}
                          </div>
                        </div>
                      </button>
                    )
                  })}
                </div>
              </div>
            )
          })}
        </div>
      </div>

      <aside aria-label="Selected sandbox node" className="corner-ticks flex flex-col justify-between gap-[14px] border border-border bg-surface p-[16px] lg:col-span-5">
        <div className="space-y-[12px]">
          <div className="flex flex-wrap items-center gap-[6px]">
            <Tag tone={selected.status === 'online' ? 'success' : selected.status === 'degraded' ? 'warning' : 'danger'}>
              {selected.status}
            </Tag>
            <Tag tone="live">PQ-HYBRID</Tag>
            {selected.tunnelLive && <Tag tone="accent">TUNNEL LIVE</Tag>}
            <span className="font-mono text-subtitle font-semibold text-ink">{selected.id}</span>
          </div>

          <dl className="m-0 grid grid-cols-[118px_1fr] gap-y-[6px] text-caption">
            <dt className="text-ink-muted">Hostname</dt>
            <dd className="m-0 font-mono text-code-sm text-ink">{selected.hostname}</dd>
            <dt className="text-ink-muted">PQ signatures</dt>
            <dd className="m-0 font-mono text-code-sm text-ink">{selected.cryptoSuite}</dd>
            <dt className="text-ink-muted">TLS 1.3 KEX</dt>
            <dd className="m-0 font-mono text-code-sm text-live">{selected.tlsKex}</dd>
            <dt className="text-ink-muted">Kernel / eBPF</dt>
            <dd className="m-0 font-mono text-code-sm text-ink">
              Linux {selected.kernel} · Tetragon {selected.tetragon}
            </dd>
            <dt className="text-ink-muted">DFIR / Hardening</dt>
            <dd className="m-0 font-mono text-code-sm text-ink">
              Risk {selected.dfirRisk}/100 · CIS/KSPP {selected.hardening}%
            </dd>
            <dt className="text-ink-muted">Workloads</dt>
            <dd className="m-0 font-mono text-code-sm text-ink">{selected.workloads.join(', ')}</dd>
          </dl>

          <div className="space-y-[6px] border-t border-border pt-[10px]">
            <div className="text-label uppercase tracking-[0.06em] text-ink-muted">
              Active Isometric eBPF Policies ({selected.policies.length})
            </div>
            {selected.policies.length === 0 ? (
              <p className="m-0 text-caption text-ink-muted">Node offline — tunnel closed; last ledger rows preserved.</p>
            ) : (
              selected.policies.map((pol) => (
                <div
                  key={pol.name}
                  className="flex items-center justify-between gap-[8px] border border-border bg-surface-sunken px-[10px] py-[7px]"
                >
                  <div className="flex min-w-0 items-center gap-[8px]">
                    <PolicyBlock mode={pol.mode} size={18} />
                    <div className="min-w-0">
                      <div className="truncate font-mono text-code-sm text-ink">{pol.name}</div>
                      <div className="truncate text-caption text-ink-muted">{pol.hooks}</div>
                    </div>
                  </div>
                  <div className="flex shrink-0 items-center gap-[6px]">
                    <Tag tone={pol.mode === 'enforce' ? 'success' : 'live'}>{pol.mode}</Tag>
                    <span className="font-mono text-code-sm text-ink-muted">{pol.hits} hits</span>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-[8px] border-t border-border pt-[12px]">
          <button
            type="button"
            onClick={() => onInspectLedger(selected.id)}
            className="h-[32px] bg-accent px-[12px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Inspect node events →
          </button>
          <span className="font-mono text-code-sm text-ink-muted">0 inbound ports on host</span>
        </div>
      </aside>
    </div>
  )
}
