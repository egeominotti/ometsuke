import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { isPermanentError } from '@/api/enterprise'
import { governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Select } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

const WINDOWS = [
  { sec: 900, label: 'Last 15 minutes' },
  { sec: 3600, label: 'Last 1 hour' },
  { sec: 21600, label: 'Last 6 hours' },
  { sec: 86400, label: 'Last 24 hours' },
] as const

export function LateralMovementPanel() {
  const [windowSec, setWindowSec] = useState(3600)
  const q = useQuery({
    queryKey: ['governance', 'lateral-movement', windowSec],
    queryFn: ({ signal }) => governanceApi.lateralMovement(windowSec, signal),
    refetchInterval: (query) => (isPermanentError(query.state.error) ? false : 15_000),
    retry: false,
  })

  if (q.isLoading) return <StatePanel state="loading">Correlating cross-node lateral movement paths</StatePanel>
  if (q.isError) {
    return (
      <StatePanel state="error" onRetry={() => void q.refetch()}>
        {printable(messageOf(q.error))}
      </StatePanel>
    )
  }
  const report = q.data
  if (!report) return null

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-wrap items-center justify-between gap-[12px] p-[16px]">
        <div className="flex flex-col gap-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone={report.edge_count > 0 ? 'danger' : 'success'} filled={report.edge_count > 0}>
              {`${count(report.edge_count)} lateral ${report.edge_count === 1 ? 'path' : 'paths'}`}
            </Tag>
            <span className="font-mono text-caption text-ink-muted">{`Window ${String(report.window_sec)}s · ${daySecond(report.generated_at)}`}</span>
          </div>
          <p className="m-0 text-caption text-ink-muted">
            Cross-node SSH, credential pivot and container escape sequences correlated across the Post-Quantum fleet ledger.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-[8px]">
          <Select
            aria-label="Lateral movement correlation window"
            value={String(windowSec)}
            onChange={(e) => setWindowSec(Number(e.currentTarget.value) || 3600)}
            className="h-[28px] w-auto"
          >
            {WINDOWS.map((w) => (
              <option key={w.sec} value={String(w.sec)}>
                {w.label}
              </option>
            ))}
          </Select>
          <Button variant="outline" size={28} onClick={() => void q.refetch()}>
            Refresh
          </Button>
        </div>
      </Panel>

      {report.edges.length === 0 ? (
        <StatePanel state="empty">No cross-node lateral movement paths correlated in the selected window.</StatePanel>
      ) : (
        <div className="flex flex-col gap-[10px]">
          {report.edges.map((edge) => (
            <Panel key={edge.id} className="flex flex-col gap-[8px] p-[14px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <div className="flex flex-wrap items-center gap-[8px] font-mono text-code-sm">
                  <Tag tone={edge.severity === 'critical' || edge.severity === 'high' ? 'danger' : 'warning'}>{printable(edge.severity)}</Tag>
                  <span className="font-semibold text-danger">{`${printable(edge.source_node)} ━━▶ ${printable(edge.target_node)}`}</span>
                  <Tag tone="info">{printable(edge.protocol)}</Tag>
                  <Tag tone="warning">{printable(edge.mitre)}</Tag>
                  <span className="text-ink-muted">{`${String(edge.confidence)}% confidence`}</span>
                </div>
                <span className="font-mono text-caption text-ink-muted">{daySecond(edge.observed_at)}</span>
              </div>
              <p className="m-0 text-caption text-ink">{printable(edge.summary)}</p>
              <div className="flex flex-wrap items-center gap-[12px] border-t border-border pt-[8px] text-caption">
                <AppLink href={`/nodes?node=${encodeURIComponent(edge.source_node)}`}>Source node</AppLink>
                <AppLink href={`/nodes?node=${encodeURIComponent(edge.target_node)}`}>Target node</AppLink>
                {edge.evidence_ids.slice(0, 4).map((evId, idx) => (
                  <AppLink key={evId} href={`/events?entry=${encodeURIComponent(evId)}`}>
                    {`Evidence #${String(idx + 1)}`}
                  </AppLink>
                ))}
              </div>
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
