import { useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { isPermanentError } from '@/api/enterprise'
import { fleetAdminApi } from '@/api/fleetAdmin'
import { governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

function riskTone(level: string): 'danger' | 'warning' | 'live' | 'success' {
  if (level === 'critical') return 'danger'
  if (level === 'high') return 'warning'
  if (level === 'medium') return 'live'
  return 'success'
}

export function AIAgentsPanel() {
  const activeNode = useActiveNode()
  const [query, setQuery] = useState('')
  const [riskFilter, setRiskFilter] = useState<'all' | 'high-plus'>('all')
  const q = useQuery({
    queryKey: ['governance', 'ai-agents', activeNode ?? 'all'],
    queryFn: ({ signal }) => governanceApi.aiAgents(activeNode ?? undefined, signal),
    refetchInterval: (query) => (isPermanentError(query.state.error) ? false : 15_000),
    retry: false,
  })
  const fleetQ = useQuery({
    queryKey: ['governance', 'fleet-node-ids'],
    queryFn: ({ signal }) => fleetAdminApi.nodesPage({ limit: 200 }, signal),
    staleTime: 30_000,
    retry: false,
  })
  const enrolledNodeIds = useMemo(() => {
    const ids = new Set<string>()
    if (activeNode) ids.add(activeNode)
    for (const n of fleetQ.data?.nodes ?? []) ids.add(n.id)
    return ids
  }, [activeNode, fleetQ.data?.nodes])

  const filteredAgents = useMemo(() => {
    const raw = q.data?.agents ?? []
    const needle = query.trim().toLowerCase()
    return raw.filter((a) => {
      if (riskFilter === 'high-plus' && a.risk_level !== 'high' && a.risk_level !== 'critical') return false
      if (needle === '') return true
      return (
        a.runtime.toLowerCase().includes(needle) ||
        a.binary.toLowerCase().includes(needle) ||
        a.node.toLowerCase().includes(needle) ||
        a.args_preview.toLowerCase().includes(needle)
      )
    })
  }, [q.data?.agents, query, riskFilter])

  if (q.isLoading) return <StatePanel state="loading">Scanning Ring 0 telemetry for AI coding agents and LLM runtimes</StatePanel>
  if (q.isError)
    return (
      <StatePanel state="error" onRetry={() => void q.refetch()}>
        {printable(messageOf(q.error))}
      </StatePanel>
    )
  const report = q.data
  if (!report) return null

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-wrap items-center justify-between gap-[12px] p-[16px]">
        <div className="flex flex-col gap-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone="live">Ring 0 AI-Agent Guard</Tag>
            <Tag tone={report.high_risk_agents > 0 ? 'danger' : 'success'}>
              {`${count(report.total_agents)} detected · ${count(report.high_risk_agents)} high risk`}
            </Tag>
          </div>
          <p className="m-0 text-caption text-ink-muted">
            Automatically discovers Claude Code, Codex, Cursor, Aider, Ollama, vLLM, MCP servers and agent orchestrators from Ring 0 exec
            &amp; kprobe lineage.
          </p>
        </div>
        <AppLink href="/policies/load?catalog=1" className="text-body-strong">
          Open starter pack: {printable(report.recommended_pack)} →
        </AppLink>
      </Panel>

      {report.agents.length > 0 && (
        <Panel className="flex flex-wrap items-center justify-between gap-[10px] p-[12px]">
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.currentTarget.value)}
            placeholder="Filter AI agents by runtime, binary, node or args…"
            aria-label="Filter observed AI agents"
            className="h-[28px] w-[280px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
          />
          <div className="flex flex-wrap items-center gap-[6px]">
            <Button variant={riskFilter === 'all' ? 'primary' : 'outline'} size={28} onClick={() => setRiskFilter('all')}>
              {`All (${String(report.agents.length)})`}
            </Button>
            <Button variant={riskFilter === 'high-plus' ? 'primary' : 'outline'} size={28} onClick={() => setRiskFilter('high-plus')}>
              High &amp; critical
            </Button>
          </div>
        </Panel>
      )}

      {report.agents.length === 0 ? (
        <StatePanel state="empty">
          No AI coding agents or LLM runtimes observed in the current ledger window. Load the ai-agent-runtime-guard starter pack to watch
          credentials, MCP configs, IMDS and GPU devices in Ring 0.
        </StatePanel>
      ) : filteredAgents.length === 0 ? (
        <StatePanel state="empty">No observed AI agents match the current filter.</StatePanel>
      ) : (
        <div className="grid grid-cols-1 gap-[12px] lg:grid-cols-2">
          {filteredAgents.map((agent) => (
            <Panel key={agent.id} className="flex flex-col gap-[10px] p-[16px]">
              <div className="flex flex-wrap items-start justify-between gap-[8px]">
                <div className="flex flex-col gap-[2px]">
                  <span className="font-mono text-body-strong text-ink">{printable(agent.runtime)}</span>
                  <span className="font-mono text-caption text-ink-muted">
                    {`${printable(agent.node)} · PID ${String(agent.pid)} · ${printable(agent.binary)} · ${daySecond(agent.last_seen)}`}
                  </span>
                </div>
                <div className="flex items-center gap-[6px]">
                  <Tag tone="info">{agent.kind}</Tag>
                  <Tag tone={riskTone(agent.risk_level)} filled={agent.risk_level === 'critical'}>
                    {`${agent.risk_level} (${String(agent.risk_score)})`}
                  </Tag>
                </div>
              </div>

              {agent.args_preview !== '' && (
                <code className="block overflow-x-auto border border-border bg-surface-sunken px-[10px] py-[6px] font-mono text-code-sm text-ink">
                  {printable(agent.args_preview)}
                </code>
              )}

              <div className="flex flex-wrap items-center gap-[6px]">
                <span className="text-label uppercase text-ink-muted">Signals:</span>
                {agent.signals.length === 0 ? (
                  <span className="text-caption text-ink-muted">Baseline execution only</span>
                ) : (
                  agent.signals.map((s) => (
                    <Tag key={s} tone="warning">
                      {printable(s)}
                    </Tag>
                  ))
                )}
              </div>

              <div className="flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[8px]">
                <span className="font-mono text-caption text-ink-muted">
                  Recommended: {agent.recommended_policies.map((p) => printable(p)).join(', ')}
                </span>
                <div className="flex flex-wrap items-center gap-[10px] text-caption">
                  {(() => {
                    const remoteNode = agent.node && enrolledNodeIds.has(agent.node) ? agent.node : ''
                    const nodeParam = remoteNode ? encodeURIComponent(remoteNode) : ''
                    return (
                      <>
                        <AppLink href={`/memory/${String(agent.pid)}${nodeParam ? `?node=${nodeParam}` : ''}`}>Memory</AppLink>
                        {agent.container_id && <AppLink href={`/tree/${encodeURIComponent(agent.container_id)}`}>Tree</AppLink>}
                        <AppLink href={`/events?node=${encodeURIComponent(agent.node)}`}>Events</AppLink>
                        <AppLink href={`/actions/execute?kind=freeze-process&pid=${String(agent.pid)}${nodeParam ? `&node=${nodeParam}` : ''}`}>
                          Forensic SIGSTOP →
                        </AppLink>
                      </>
                    )
                  })()}
                </div>
              </div>
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
