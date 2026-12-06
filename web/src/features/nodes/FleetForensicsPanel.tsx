import { useQuery } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { enterpriseApi } from '@/api/enterprise'
import { messageOf } from '@/api/hooks/loadable'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

export function FleetForensicsPanel() {
  const [pattern, setPattern] = useState('')
  const [submitted, setSubmitted] = useState('')
  const [hint, setHint] = useState('')
  const [runSeq, setRunSeq] = useState(0)

  const postureQuery = useQuery({
    queryKey: ['enterprise', 'fleet-forensics'],
    queryFn: ({ signal }) => enterpriseApi.fleetForensics(signal),
    retry: false,
  })
  const huntQuery = useQuery({
    queryKey: ['enterprise', 'fleet-ioc-hunt', submitted, runSeq],
    queryFn: ({ signal }) => enterpriseApi.fleetIOCHunt(submitted, undefined, signal),
    enabled: submitted !== '',
    retry: false,
  })

  const nodes = postureQuery.data?.nodes ?? []
  const runHunt = (event: FormEvent) => {
    event.preventDefault()
    const next = pattern.trim()
    if (next === '') {
      setHint('Enter a pattern, path, binary, or IOC term before hunting across the fleet.')
      return
    }
    setHint('')
    setSubmitted(next)
    setRunSeq((n) => n + 1)
  }

  return (
    <Panel className="flex flex-col gap-[12px] p-[18px]">
      <div className="flex flex-wrap items-center justify-between gap-[10px]">
        <div>
          <h2 className="m-0 text-subtitle">Fleet DFIR posture &amp; cross-node IOC hunt</h2>
          <p className="m-0 text-caption text-ink-muted">
            Aggregated read-only host DFIR risk, kernel taint and hardening score across reporting agents.
          </p>
        </div>
        <form onSubmit={runHunt} className="flex flex-wrap items-center gap-[8px]">
          <input
            type="text"
            value={pattern}
            onChange={(e) => {
              setPattern(e.target.value)
              if (hint !== '') setHint('')
            }}
            placeholder="Hunt IOC across all nodes (e.g. ld.so.preload)"
            aria-label="Fleet-wide IOC hunt pattern"
            className="h-[30px] w-[260px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
          />
          <Button type="submit" variant="primary" size={28} disabled={huntQuery.isFetching}>
            {huntQuery.isFetching ? 'Hunting…' : 'Hunt fleet'}
          </Button>
        </form>
      </div>

      {hint !== '' && (
        <span role="status" className="text-caption text-warning">
          {hint}
        </span>
      )}
      {postureQuery.isLoading && <span className="text-caption text-ink-muted">Loading fleet DFIR posture…</span>}
      {postureQuery.isError && (
        <span role="alert" className="text-caption text-danger">
          {`Fleet forensics unavailable: ${printable(messageOf(postureQuery.error))}`}
        </span>
      )}
      {!postureQuery.isLoading && !postureQuery.isError && nodes.length === 0 && (
        <span className="text-caption text-ink-muted">No remote agents have reported DFIR snapshots yet.</span>
      )}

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

      {huntQuery.isError && (
        <span role="alert" className="text-caption text-danger">
          {`Fleet IOC hunt failed: ${printable(messageOf(huntQuery.error))}`}
        </span>
      )}
      {huntQuery.data !== undefined && (
        <div className="flex flex-col gap-[8px] border border-border bg-surface-sunken p-[12px]">
          <div className="flex flex-wrap items-center justify-between gap-[8px] font-mono text-code-sm text-ink">
            <span>{`Fleet hunt (${printable(submitted)}) scanned ${String(huntQuery.data.nodes_scanned)} node(s) -> ${String(huntQuery.data.total_matches)} match(es).`}</span>
            <span className="text-caption text-ink-muted">
              {huntQuery.data.scanned_at ? daySecond(huntQuery.data.scanned_at) : '—'}
            </span>
          </div>
          {huntQuery.data.results.some((r) => r.matches.length > 0) && (
            <div className="overflow-x-auto border border-border bg-surface">
              <table className="w-full border-collapse text-left font-mono text-code-sm">
                <thead>
                  <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                    <th className="px-[10px] py-[6px]">Node</th>
                    <th className="px-[10px] py-[6px]">Severity</th>
                    <th className="px-[10px] py-[6px]">Rule</th>
                    <th className="px-[10px] py-[6px]">Indicator</th>
                    <th className="px-[10px] py-[6px]">Subject</th>
                  </tr>
                </thead>
                <tbody>
                  {huntQuery.data.results.flatMap((res) =>
                    res.matches.map((m, idx) => (
                      <tr key={`${res.node_id}:${m.rule_id}:${String(idx)}`} className="border-b border-border last:border-b-0">
                        <td className="px-[10px] py-[6px] text-ink">{printable(res.node_id)}</td>
                        <td className="px-[10px] py-[6px]">
                          <Tag tone={m.severity === 'critical' || m.severity === 'high' ? 'danger' : 'warning'}>{printable(m.severity)}</Tag>
                        </td>
                        <td className="px-[10px] py-[6px]">{printable(m.title || m.rule_id)}</td>
                        <td className="px-[10px] py-[6px] text-live">{printable(m.indicator)}</td>
                        <td className="px-[10px] py-[6px] text-ink-muted">{printable(m.subject)}</td>
                      </tr>
                    )),
                  )}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
    </Panel>
  )
}
