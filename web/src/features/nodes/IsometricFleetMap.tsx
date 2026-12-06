import { useMemo, useState } from 'react'
import type { FleetNodePQ } from '@/api/fleetAdmin'
import type { LateralEdge } from '@/api/governance'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { cx } from '@/components/cx'
import { count, printable } from '@/domain/ids'

const PLATE_SIZE = 48

interface CubePalette {
  top: string
  left: string
  right: string
  stroke: string
  dashed: boolean
}

function cubePalette(status: FleetNodePQ['status']): CubePalette {
  if (status === 'online') {
    return {
      top: 'fill-(--figure-block-top)',
      left: 'fill-success',
      right: 'fill-(--figure-block-side)',
      stroke: 'stroke-border-strong',
      dashed: false,
    }
  }
  if (status === 'degraded') {
    return {
      top: 'fill-warning-soft',
      left: 'fill-warning',
      right: 'fill-surface-raised',
      stroke: 'stroke-warning',
      dashed: false,
    }
  }
  return {
    top: 'fill-danger-soft',
    left: 'fill-danger',
    right: 'fill-surface-sunken',
    stroke: 'stroke-danger',
    dashed: true,
  }
}

/** Flat-ink 3D isometric server monolith matching Ometsuke's PolicyBlock projection. */
function IsometricServerCube({ node, active }: { node: FleetNodePQ; active: boolean }) {
  const look = cubePalette(node.status)
  const dash = look.dashed ? '3 2' : undefined
  const risk = node.dfir_risk_score ?? 0
  return (
    <svg width={56} height={52} viewBox="0 0 64 60" aria-hidden="true" className="shrink-0 overflow-visible">
      {/* Ground shadow diamond */}
      <path d="M32 45L54 34L32 23L10 34Z" className="fill-surface-sunken stroke-border" strokeWidth={1} />
      {/* Lower chassis layer */}
      <path d="M32 34L50 25V35L32 44Z" className={cx(look.right, look.stroke)} strokeWidth={1.2} strokeLinejoin="miter" strokeDasharray={dash} />
      <path d="M32 34L14 25V35L32 44Z" className={cx(look.left, look.stroke)} strokeWidth={1.2} strokeLinejoin="miter" strokeDasharray={dash} />
      {/* Upper blade layer */}
      <path d="M32 9L50 18L32 27L14 18Z" className={cx(look.top, look.stroke)} strokeWidth={1.2} strokeLinejoin="miter" strokeDasharray={dash} />
      <path d="M14 18L32 27V34L14 25Z" className={cx(look.left, look.stroke)} strokeWidth={1.2} strokeLinejoin="miter" strokeDasharray={dash} />
      <path d="M50 18L32 27V34L50 25Z" className={cx(look.right, look.stroke)} strokeWidth={1.2} strokeLinejoin="miter" strokeDasharray={dash} />
      {/* Status / PQ beacon on top plane */}
      {node.tunnel_live && <path d="M32 13L38 16L32 19L26 16Z" className="fill-live stroke-bg" strokeWidth={1} />}
      {risk > 0 && <rect x={44} y={8} width={12} height={10} className="fill-danger stroke-bg" strokeWidth={1} />}
      {/* Four-corner selection ticks */}
      {active && (
        <g className="fill-none stroke-live" strokeWidth={1.6}>
          <path d="M4 11V4H11" />
          <path d="M53 4H60V11" />
          <path d="M4 47V54H11" />
          <path d="M53 54H60V47" />
        </g>
      )}
    </svg>
  )
}

/** Hub-to-fleet Post-Quantum isometric architecture header vector. */
function HubTopologyVector({ clusterCount, totalNodes, tunnelCount }: { clusterCount: number; totalNodes: number; tunnelCount: number }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-[12px] border-b border-border bg-surface-sunken px-[16px] py-[12px]">
      <div className="flex items-center gap-[12px]">
        <svg width={44} height={40} viewBox="0 0 48 44" aria-hidden="true" className="shrink-0">
          <path d="M24 3L42 12L24 21L6 12Z" className="fill-accent stroke-ink" strokeWidth={1.2} />
          <path d="M6 12L24 21V36L6 27Z" className="fill-surface-raised stroke-ink" strokeWidth={1.2} />
          <path d="M42 12L24 21V36L42 27Z" className="fill-surface stroke-ink" strokeWidth={1.2} />
          <path d="M24 8L30 11L24 14L18 11Z" className="fill-live" />
        </svg>
        <div className="flex flex-col gap-[2px]">
          <span className="font-mono text-code-sm font-semibold text-ink">OMETSUKE HUB · POST-QUANTUM ZERO-TRUST</span>
          <span className="text-caption text-ink-muted">
            TLS 1.3 X25519MLKEM768 · Composite ML-DSA-65 + Ed25519 · HPKE Reverse RPC
          </span>
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-[8px]">
        <Tag tone="live">{`${count(clusterCount)} ${clusterCount === 1 ? 'cluster' : 'clusters'}`}</Tag>
        <Tag tone="success">{`${count(totalNodes)} shown`}</Tag>
        {tunnelCount > 0 && <Tag tone="live" filled>{`${count(tunnelCount)} live tunnels`}</Tag>}
      </div>
    </div>
  )
}

export interface IsometricFleetMapProps {
  nodes: FleetNodePQ[]
  lateralEdges?: LateralEdge[]
  selectedId?: string
  activeScopeId?: string | null
  onSelect: (nodeId: string) => void
}

export function IsometricFleetMap({ nodes, lateralEdges = [], selectedId, activeScopeId, onSelect }: IsometricFleetMapProps) {
  const [plate, setPlate] = useState(0)
  const lateralNodes = useMemo(() => {
    const s = new Set<string>()
    for (const e of lateralEdges) {
      s.add(e.source_node)
      s.add(e.target_node)
    }
    return s
  }, [lateralEdges])
  const totalPlates = Math.max(1, Math.ceil(nodes.length / PLATE_SIZE))
  const safePlate = Math.min(plate, totalPlates - 1)

  const slice = useMemo(
    () => nodes.slice(safePlate * PLATE_SIZE, (safePlate + 1) * PLATE_SIZE),
    [nodes, safePlate],
  )

  const groups = useMemo(() => {
    const map = new Map<string, FleetNodePQ[]>()
    for (const node of slice) {
      const key = node.cluster && node.cluster.trim() !== '' ? node.cluster : 'standalone'
      const list = map.get(key) ?? []
      list.push(node)
      map.set(key, list)
    }
    return Array.from(map.entries()).sort(([a], [b]) => a.localeCompare(b))
  }, [slice])

  const clusterCount = useMemo(() => {
    const set = new Set<string>()
    for (const n of nodes) {
      set.add(n.cluster && n.cluster.trim() !== '' ? n.cluster : 'standalone')
    }
    return set.size
  }, [nodes])

  const tunnelCount = useMemo(() => nodes.filter((n) => n.tunnel_live).length, [nodes])

  return (
    <Panel as="section" aria-label="Isometric fleet topology" className="min-w-0 flex-[3_1_520px] overflow-hidden">
      <HubTopologyVector clusterCount={clusterCount} totalNodes={nodes.length} tunnelCount={tunnelCount} />

      {lateralEdges.length > 0 && (
        <div className="flex flex-col gap-[6px] border-b border-danger bg-danger-soft px-[16px] py-[10px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone="danger" filled>{`${count(lateralEdges.length)} LATERAL MOVEMENT ${lateralEdges.length === 1 ? 'PATH' : 'PATHS'}`}</Tag>
            <span className="font-mono text-caption text-ink">Correlated cross-node kill-chain edges detected across fleet ledger</span>
          </div>
          {lateralEdges.slice(0, 3).map((edge) => (
            <div key={edge.id} className="flex flex-wrap items-center gap-[8px] font-mono text-code-sm text-ink">
              <span className="text-danger">{`${printable(edge.source_node)} ━━▶ ${printable(edge.target_node)}`}</span>
              <Tag tone="warning">{printable(edge.mitre)}</Tag>
              <span className="text-ink-muted">{`${String(edge.confidence)}% · ${printable(edge.summary)}`}</span>
              {edge.evidence_ids[0] && (
                <AppLink href={`/events?entry=${encodeURIComponent(edge.evidence_ids[0])}`}>Evidence</AppLink>
              )}
            </div>
          ))}
          {lateralEdges.length > 3 && (
            <div className="text-caption text-ink-muted">
              {`+${count(lateralEdges.length - 3)} more lateral movement ${lateralEdges.length - 3 === 1 ? 'path' : 'paths'} — `}
              <AppLink href="/governance?tab=lateral">Inspect all in Governance</AppLink>
            </div>
          )}
        </div>
      )}

      <div className="dot-grid flex flex-col gap-[18px] p-[16px]">
        {groups.map(([clusterName, clusterNodes]) => (
          <div key={clusterName} className="flex flex-col gap-[10px] border border-border bg-surface/90 p-[12px]">
            <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[8px]">
              <div className="flex items-center gap-[8px]">
                <span className="font-mono text-code-sm font-semibold uppercase text-ink">{printable(clusterName)}</span>
                <span className="text-caption text-ink-muted">
                  {`${count(clusterNodes.length)} ${clusterNodes.length === 1 ? 'node' : 'nodes'}`}
                </span>
              </div>
              <span className="font-mono text-label uppercase text-ink-muted">Isometric cluster plane</span>
            </div>

            <div className="grid grid-cols-1 gap-[10px] sm:grid-cols-2">
              {clusterNodes.map((node) => {
                const isSelected = selectedId === node.id
                const isScoped = activeScopeId === node.id
                const hasPQ = Boolean(node.crypto_suite && node.crypto_suite !== '')
                return (
                  <button
                    key={node.id}
                    type="button"
                    aria-pressed={isSelected}
                    onClick={() => onSelect(node.id)}
                    className={cx(
                      'flex cursor-pointer items-center gap-[10px] border bg-bg p-[10px] text-left [font-family:inherit] transition-colors',
                      isSelected ? 'border-live bg-(--figure-selected)' : 'border-border hover:border-border-strong',
                    )}
                  >
                    <IsometricServerCube node={node} active={isSelected} />
                    <div className="flex min-w-0 flex-col gap-[4px]">
                      <span className="truncate font-mono text-code-sm font-semibold text-ink">{printable(node.id)}</span>
                      <span className="truncate font-mono text-caption text-ink-muted">{printable(node.hostname)}</span>
                      <div className="flex flex-wrap items-center gap-[4px]">
                        <Tag tone={node.status === 'online' ? 'success' : node.status === 'degraded' ? 'warning' : 'danger'}>
                          {node.status}
                        </Tag>
                        {hasPQ && <Tag tone="live">PQ</Tag>}
                        {node.tunnel_live && <Tag tone="live" filled>TUNNEL</Tag>}
                        {isScoped && <Tag tone="warning" filled>SCOPED</Tag>}
                        {lateralNodes.has(node.id) && <Tag tone="danger" filled>LATERAL</Tag>}
                      </div>
                    </div>
                  </button>
                )
              })}
            </div>
          </div>
        ))}

        {totalPlates > 1 && (
          <div className="flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[10px] text-caption text-ink-muted">
            <span>
              {`Showing isometric plate ${String(safePlate + 1)} of ${String(totalPlates)} (${count(nodes.length)} matching nodes)`}
            </span>
            <div className="flex items-center gap-[8px]">
              <Button variant="outline" size={28} disabled={safePlate === 0} onClick={() => setPlate((p) => Math.max(0, p - 1))}>
                Previous plate
              </Button>
              <Button
                variant="outline"
                size={28}
                disabled={safePlate >= totalPlates - 1}
                onClick={() => setPlate((p) => Math.min(totalPlates - 1, p + 1))}
              >
                Next plate
              </Button>
            </div>
          </div>
        )}
      </div>

      <div className="flex flex-wrap gap-x-[20px] gap-y-[6px] border-t border-border bg-surface px-[16px] py-[8px] text-caption text-ink-muted">
        <span>Solid green monolith: online agent</span>
        <span>Amber monolith: degraded / event loss</span>
        <span>Dashed coral monolith: offline / stale heartbeat</span>
        <span>Blue diamond: live PQ reverse tunnel</span>
      </div>
    </Panel>
  )
}
