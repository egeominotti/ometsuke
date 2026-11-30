import { useQuery } from '@tanstack/react-query'
import { governanceApi } from '@/api/governance'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

function riskTone(risk: string): 'success' | 'warning' | 'danger' | 'info' {
  if (risk === 'critical' || risk === 'high') return 'danger'
  if (risk === 'medium') return 'warning'
  return 'success'
}

/**
 * Live monitor-mode Blast Radius preview before switching a TracingPolicy to enforce.
 * Gracefully renders nothing when the live governance endpoint is absent (e.g. fixture-only mode).
 */
export function BlastRadiusPanel({ policyName }: { policyName: string }) {
  const q = useQuery({
    queryKey: ['policies', 'blast-radius', policyName],
    queryFn: () => governanceApi.policyBlastRadius(policyName, 168),
    retry: false,
    staleTime: 30_000,
  })
  if (!q.data) return null
  const data = q.data

  return (
    <Panel className="flex flex-col gap-[8px] p-[12px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <span className="text-label uppercase text-ink-muted">Blast radius preview</span>
          <Tag tone={riskTone(data.risk_level)} filled={data.risk_level === 'critical'}>
            {`${data.risk_level} risk`}
          </Tag>
        </div>
        <span className="font-mono text-caption text-ink-muted">
          {`${String(data.total_matches)} matches · ${String(data.unique_binaries)} binaries · ${String(data.unique_containers)} containers (${String(data.window_hours)}h)`}
        </span>
      </div>
      <p className="m-0 text-caption text-ink">{printable(data.verdict)}</p>
      {data.top_binaries.length > 0 && (
        <div className="flex flex-col gap-[4px] border-t border-border pt-[6px] font-mono text-code-sm">
          {data.top_binaries.slice(0, 5).map((b) => (
            <div key={b.binary} className="flex flex-wrap items-center justify-between gap-[8px]">
              <span className={b.critical_system ? 'text-danger font-semibold' : 'text-ink'}>
                {printable(b.binary)}
                {b.critical_system ? ' [CRITICAL SYSTEM]' : ''}
              </span>
              <span className="text-ink-muted">{`${String(b.count)} hits`}</span>
            </div>
          ))}
        </div>
      )}
    </Panel>
  )
}
