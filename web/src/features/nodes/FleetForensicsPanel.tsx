import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { enterpriseApi } from '@/api/enterprise'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

export function FleetForensicsPanel() {
  const [pattern, setPattern] = useState('')
  const [submitted, setSubmitted] = useState('')

  const postureQuery = useQuery({
    queryKey: ['enterprise', 'fleet-forensics'],
    queryFn: () => enterpriseApi.fleetForensics(),
    retry: false,
  })
  const huntQuery = useQuery({
    queryKey: ['enterprise', 'fleet-ioc-hunt', submitted],
    queryFn: () => enterpriseApi.fleetIOCHunt(submitted),
    enabled: submitted !== '',
    retry: false,
  })

  const nodes = postureQuery.data?.nodes ?? []

  return (
    <Panel className="flex flex-col gap-[12px] p-[18px]">
      <div className="flex flex-wrap items-center justify-between gap-[10px]">
        <div>
          <h2 className="m-0 text-subtitle">Fleet DFIR posture &amp; cross-node IOC hunt</h2>
          <p className="m-0 text-caption text-ink-muted">
            Aggregated read-only host DFIR risk, kernel taint and hardening score across reporting agents.
          </p>
        </div>
        <div className="flex items-center gap-[8px]">
          <input
            type="text"
            value={pattern}
            onChange={(e) => setPattern(e.target.value)}
            placeholder="Hunt IOC across all nodes (e.g. ld.so.preload)"
            aria-label="Fleet-wide IOC hunt pattern"
            className="h-[30px] w-[260px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
          />
          <Button variant="primary" size={28} onClick={() => setSubmitted(pattern.trim() || 'ld.so.preload')}>
            Hunt fleet
          </Button>
        </div>
      </div>

      {nodes.length > 0 && (
        <div className="overflow-x-auto border border-border">
          <table className="w-full border-collapse text-left font-mono text-code-sm">
            <thead>
              <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                <th className="px-[12px] py-[7px]">Node</th>
                <th className="px-[12px] py-[7px]">DFIR Risk</th>
                <th className="px-[12px] py-[7px]">Findings</th>
                <th className="px-[12px] py-[7px]">Hardening</th>
                <th className="px-[12px] py-[7px]">Taint</th>
                <th className="px-[12px] py-[7px]">Updated</th>
              </tr>
            </thead>
            <tbody>
              {nodes.map((n) => (
                <tr key={n.node_id} className="border-b border-border last:border-b-0">
                  <td className="px-[12px] py-[7px] text-ink">{printable(n.node_id)}</td>
                  <td className="px-[12px] py-[7px]">
                    <Tag tone={n.dfir_risk_score > 0 ? 'danger' : 'success'}>{`${String(n.dfir_risk_score)}/100`}</Tag>
                  </td>
                  <td className="px-[12px] py-[7px]">{String(n.dfir_findings)}</td>
                  <td className="px-[12px] py-[7px]">{`${String(n.hardening_score)}%`}</td>
                  <td className="px-[12px] py-[7px]">{String(n.kernel_taint)}</td>
                  <td className="px-[12px] py-[7px] text-ink-muted">{daySecond(n.updated_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {huntQuery.data !== undefined && (
        <div className="border border-border bg-surface-sunken p-[12px] font-mono text-code-sm text-ink">
          {`Fleet hunt scanned ${String(huntQuery.data.nodes_scanned)} node(s) -> ${String(huntQuery.data.total_matches)} match(es).`}
        </div>
      )}
    </Panel>
  )
}
