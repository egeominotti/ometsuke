import { useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { Button, ButtonDownload } from '@/components/Button'
import { Select } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

export { GitOpsWormPanel } from './GitOpsWormPanel'

export function CompliancePanel() {
  const [framework, setFramework] = useState('all')
  const [statusFilter, setStatusFilter] = useState<'all' | 'pass' | 'warn' | 'fail'>('all')
  const [query, setQuery] = useState('')
  const q = useQuery({
    queryKey: ['governance', 'compliance', framework],
    queryFn: ({ signal }) => governanceApi.compliancePosture(framework, signal),
    retry: false,
  })

  const controls = useMemo(() => {
    const raw = q.data?.controls ?? []
    const needle = query.trim().toLowerCase()
    return raw.filter((c) => {
      if (statusFilter !== 'all' && c.status !== statusFilter) return false
      if (needle === '') return true
      return (
        c.article.toLowerCase().includes(needle) ||
        c.title.toLowerCase().includes(needle) ||
        c.evidence.toLowerCase().includes(needle) ||
        (c.remediation ?? '').toLowerCase().includes(needle)
      )
    })
  }, [q.data?.controls, query, statusFilter])

  if (q.isLoading) return <StatePanel state="loading">Evaluating NIS2, DORA, EU AI Act, SOC 2 and ISO 27001 controls</StatePanel>
  if (q.isError)
    return (
      <StatePanel state="error" onRetry={() => void q.refetch()}>
        {printable(messageOf(q.error))}
      </StatePanel>
    )
  const data = q.data
  if (!data) return null

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-wrap items-center justify-between gap-[12px] p-[16px]">
        <div className="flex flex-col gap-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone={data.overall_score >= 85 ? 'success' : 'warning'}>{`Readiness ${String(data.overall_score)} / 100`}</Tag>
            <span className="font-mono text-caption text-ink-muted">{printable(data.hostname)}</span>
          </div>
          <p className="m-0 text-caption text-ink-muted">
            Live control evidence mapped from Tetragon policies, SHA-256 audit chain, CIS/KSPP hardening, PQ fleet and Four-Eyes seals.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-[8px]">
          <Select
            aria-label="Filter regulatory framework"
            value={framework}
            onChange={(e) => setFramework(e.currentTarget.value)}
            className="h-[28px] w-auto"
          >
            <option value="all">All 5 frameworks</option>
            <option value="nis2">EU NIS2</option>
            <option value="dora">EU DORA</option>
            <option value="eu-ai-act">EU AI Act</option>
            <option value="soc2">SOC 2 Type II</option>
            <option value="iso27001">ISO/IEC 27001</option>
          </Select>
          <Button variant="outline" size={28} onClick={() => void q.refetch()}>
            Refresh
          </Button>
          <ButtonDownload variant="outline" size={28} href={`/api/v1/compliance/export?framework=${encodeURIComponent(framework)}&format=markdown`}>
            Export signed Markdown
          </ButtonDownload>
          <ButtonDownload variant="primary" size={28} href={`/api/v1/compliance/export?framework=${encodeURIComponent(framework)}&format=json`}>
            Export signed JSON
          </ButtonDownload>
        </div>
      </Panel>

      <div className="grid grid-cols-1 gap-[10px] md:grid-cols-3 xl:grid-cols-5">
        {data.frameworks.map((fw) => (
          <Panel key={fw.id} className="flex flex-col gap-[4px] p-[12px]">
            <span className="text-label uppercase text-ink-muted">{printable(fw.name)}</span>
            <span className="font-mono text-[22px] font-semibold text-ink">{`${String(fw.score)}%`}</span>
            <span className="font-mono text-caption text-ink-muted">
              {`${String(fw.passed)} pass · ${String(fw.warned)} warn · ${String(fw.failed)} fail`}
            </span>
          </Panel>
        ))}
      </div>

      <Panel className="flex flex-wrap items-center justify-between gap-[10px] p-[12px]">
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.currentTarget.value)}
          placeholder="Search article, control title or evidence…"
          aria-label="Search compliance controls"
          className="h-[28px] w-[260px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
        />
        <div className="flex flex-wrap items-center gap-[6px]">
          {(['all', 'fail', 'warn', 'pass'] as const).map((st) => (
            <Button
              key={st}
              variant={statusFilter === st ? 'primary' : 'outline'}
              size={28}
              aria-pressed={statusFilter === st}
              onClick={() => setStatusFilter(st)}
            >
              {st === 'all' ? `All (${String(data.controls.length)})` : st.toUpperCase()}
            </Button>
          ))}
        </div>
      </Panel>

      {controls.length === 0 ? (
        <StatePanel state="empty">No compliance controls match the active search or status filter.</StatePanel>
      ) : (
        <div className="flex flex-col gap-[8px]">
          {controls.map((c) => (
            <Panel key={c.id} className="flex flex-col gap-[4px] p-[12px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <div className="flex flex-wrap items-center gap-[8px]">
                  <Tag tone={c.status === 'pass' ? 'success' : c.status === 'warn' ? 'warning' : 'danger'}>{c.status}</Tag>
                  <span className="font-mono text-code-sm text-live">{`${c.framework.toUpperCase()} ${c.article}`}</span>
                  <span className="text-body-strong text-ink">{printable(c.title)}</span>
                </div>
              </div>
              <p className="m-0 text-caption text-ink-muted">{printable(c.evidence)}</p>
              {c.remediation && <p className="m-0 text-caption text-warning">Remediation: {printable(c.remediation)}</p>}
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
