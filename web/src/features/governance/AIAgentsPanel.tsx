import { useQuery } from '@tanstack/react-query'
import { governanceApi } from '@/api/governance'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'

function riskTone(level: string): 'danger' | 'warning' | 'live' | 'success' {
  if (level === 'critical') return 'danger'
  if (level === 'high') return 'warning'
  if (level === 'medium') return 'live'
  return 'success'
}

export function AIAgentsPanel() {
  const activeNode = useActiveNode()
  const q = useQuery({
    queryKey: ['governance', 'ai-agents', activeNode ?? 'all'],
    queryFn: () => governanceApi.aiAgents(activeNode ?? undefined),
    refetchInterval: 15_000,
    retry: false,
  })

  if (q.isLoading) return <StatePanel state="loading">Scanning Ring 0 telemetry for AI coding agents and LLM runtimes</StatePanel>
  if (q.isError)
    return (
      <StatePanel state="error" onRetry={() => void q.refetch()}>
        {q.error.message}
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
        <AppLink href="/policies" className="text-body-strong">
          Open starter pack: {printable(report.recommended_pack)} →
        </AppLink>
      </Panel>

      {report.agents.length === 0 ? (
        <StatePanel state="empty">
          No AI coding agents or LLM runtimes observed in the current ledger window. Load the ai-agent-runtime-guard starter pack to watch
          credentials, MCP configs, IMDS and GPU devices in Ring 0.
        </StatePanel>
      ) : (
        <div className="grid grid-cols-1 gap-[12px] lg:grid-cols-2">
          {report.agents.map((agent) => (
            <Panel key={agent.id} className="flex flex-col gap-[10px] p-[16px]">
              <div className="flex flex-wrap items-start justify-between gap-[8px]">
                <div className="flex flex-col gap-[2px]">
                  <span className="font-mono text-body-strong text-ink">{printable(agent.runtime)}</span>
                  <span className="font-mono text-caption text-ink-muted">
                    {`${printable(agent.node)} · PID ${String(agent.pid)} · ${printable(agent.binary)}`}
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
                <AppLink
                  href={`/actions/execute?kind=freeze-process&pid=${String(agent.pid)}${agent.node ? `&node=${encodeURIComponent(agent.node)}` : ''}`}
                  className="text-caption"
                >
                  Forensic SIGSTOP →
                </AppLink>
              </div>
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
