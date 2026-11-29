import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { enterpriseApi } from '@/api/enterprise'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

export function ForensicsWatchlistPanel() {
  const qc = useQueryClient()
  const [kind, setKind] = useState<'ip' | 'port' | 'sha256' | 'domain' | 'pattern'>('ip')
  const [value, setValue] = useState('')
  const [label, setLabel] = useState('')
  const [bulkMode, setBulkMode] = useState(false)
  const [bulkFormat, setBulkFormat] = useState<'csv' | 'stix' | 'json'>('csv')
  const [bulkText, setBulkText] = useState('')

  const wlQuery = useQuery({ queryKey: ['enterprise', 'watchlist'], queryFn: () => enterpriseApi.listWatchlist() })
  const fimQuery = useQuery({ queryKey: ['enterprise', 'fim'], queryFn: () => enterpriseApi.fim() })
  const dnsQuery = useQuery({ queryKey: ['enterprise', 'dns'], queryFn: () => enterpriseApi.dns() })

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ['enterprise', 'watchlist'] })
    void qc.invalidateQueries({ queryKey: ['forensics', 'ioc'] })
  }

  const addMut = useMutation({
    mutationFn: () => enterpriseApi.addWatchlist({ kind, value, label: label || undefined, severity: 'high' }),
    onSuccess: () => {
      setValue('')
      setLabel('')
      refresh()
    },
  })

  const importMut = useMutation({
    mutationFn: () => enterpriseApi.importWatchlist(bulkFormat, bulkText),
    onSuccess: () => {
      setBulkText('')
      setBulkMode(false)
      refresh()
    },
  })

  const delMut = useMutation({
    mutationFn: (id: number) => enterpriseApi.deleteWatchlist(id),
    onSuccess: refresh,
  })

  const items = wlQuery.data?.items ?? []
  const fim = fimQuery.data
  const dns = dnsQuery.data

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel className="flex flex-col gap-[12px] p-[16px]">
        <div className="flex flex-wrap items-center justify-between gap-[8px]">
          <div>
            <div className="text-label uppercase text-ink-muted">
              {`Persistent IOC Watchlist (${String(items.length)}) · evaluated live on ingestion & IOC scans`}
            </div>
          </div>
          <Button variant="outline" size={28} onClick={() => setBulkMode((v) => !v)}>
            {bulkMode ? 'Single entry' : 'Bulk import (STIX / CSV / JSON)'}
          </Button>
        </div>

        {!bulkMode ? (
          <div className="flex flex-wrap items-center gap-[8px]">
            <select
              aria-label="Indicator kind"
              value={kind}
              onChange={(e) => setKind(e.target.value as typeof kind)}
              className="h-[32px] rounded-[2px] border border-border-strong bg-surface-sunken px-[8px] text-body text-ink"
            >
              <option value="ip">IP</option>
              <option value="port">Port</option>
              <option value="sha256">SHA-256</option>
              <option value="domain">Domain</option>
              <option value="pattern">Pattern</option>
            </select>
            <input
              type="text"
              value={value}
              onChange={(e) => setValue(e.target.value)}
              placeholder="Indicator value (e.g. 198.51.100.7 or evil.example)"
              aria-label="Indicator value"
              className="h-[32px] min-w-[220px] flex-1 rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
            />
            <input
              type="text"
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              placeholder="Label (optional)"
              aria-label="Indicator label"
              className="h-[32px] w-[190px] rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] text-body text-ink"
            />
            <Button variant="primary" size={28} disabled={!value.trim() || addMut.isPending} onClick={() => addMut.mutate()}>
              Add IOC
            </Button>
          </div>
        ) : (
          <div className="flex flex-col gap-[8px]">
            <div className="flex items-center gap-[8px]">
              <select
                aria-label="Import format"
                value={bulkFormat}
                onChange={(e) => setBulkFormat(e.target.value as typeof bulkFormat)}
                className="h-[30px] rounded-[2px] border border-border-strong bg-surface-sunken px-[8px] text-body text-ink"
              >
                <option value="csv">CSV (kind,value,label,severity,mitre)</option>
                <option value="stix">STIX 2.1 Bundle JSON</option>
                <option value="json">JSON Array</option>
              </select>
              <Button variant="primary" size={28} disabled={!bulkText.trim() || importMut.isPending} onClick={() => importMut.mutate()}>
                Import indicators
              </Button>
            </div>
            <textarea
              rows={4}
              value={bulkText}
              onChange={(e) => setBulkText(e.target.value)}
              placeholder="kind,value,label,severity,mitre&#10;ip,203.0.113.7,C2 node,critical,T1071"
              aria-label="Bulk IOC payload"
              className="w-full rounded-[2px] border border-border-strong bg-surface-sunken p-[10px] font-mono text-code-sm text-ink"
            />
          </div>
        )}

        {(addMut.isError || importMut.isError) && (
          <p className="m-0 text-caption text-danger">
            {((addMut.error ?? importMut.error) as Error).message}
          </p>
        )}

        {items.length > 0 && (
          <div className="overflow-x-auto border border-border">
            <table className="w-full border-collapse text-left text-body">
              <thead>
                <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                  <th className="px-[12px] py-[6px]">Kind</th>
                  <th className="px-[12px] py-[6px]">Indicator</th>
                  <th className="px-[12px] py-[6px]">Label</th>
                  <th className="px-[12px] py-[6px]">Severity</th>
                  <th className="px-[12px] py-[6px]">Action</th>
                </tr>
              </thead>
              <tbody>
                {items.map((it) => (
                  <tr key={it.id} className="border-b border-border last:border-b-0 font-mono text-code-sm">
                    <td className="px-[12px] py-[7px]">
                      <Tag tone="live">{it.kind}</Tag>
                    </td>
                    <td className="px-[12px] py-[7px] text-ink">{printable(it.value)}</td>
                    <td className="px-[12px] py-[7px] font-sans text-body text-ink-muted">{printable(it.label)}</td>
                    <td className="px-[12px] py-[7px]">
                      <Tag tone={it.severity === 'critical' || it.severity === 'high' ? 'danger' : 'warning'}>{it.severity}</Tag>
                    </td>
                    <td className="px-[12px] py-[7px]">
                      <Button variant="outline" size={28} onClick={() => delMut.mutate(it.id)}>
                        Remove
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>

      <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-2">
        <Panel scroll label="Binary FIM and OverlayFS upperdir check" className="p-0">
          <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[14px] py-[8px]">
            <span className="text-label uppercase text-ink-muted">
              {`Binary FIM & OverlayFS drift (${String(fim?.total_checked ?? 0)} checked)`}
            </span>
            <Tag tone={(fim?.flagged_count ?? 0) > 0 ? 'danger' : 'success'}>
              {(fim?.flagged_count ?? 0) > 0 ? `${String(fim?.flagged_count)} flagged` : 'intact'}
            </Tag>
          </div>
          {(fim?.items.length ?? 0) === 0 ? (
            <div className="p-[14px] text-caption text-ink-muted">
              Read-only Linux binary SHA-256 & overlayfs check requires a live Linux host.
            </div>
          ) : (
            <table className="w-full border-collapse text-left font-mono text-code-sm">
              <tbody>
                {(fim?.items ?? []).map((it) => (
                  <tr key={it.path} className="border-b border-border last:border-b-0">
                    <td className="px-[12px] py-[7px] text-ink">{printable(it.path)}</td>
                    <td className="px-[12px] py-[7px] text-ink-muted">{it.sha256.slice(0, 14)}</td>
                    <td className="px-[12px] py-[7px]">
                      <Tag tone={it.suspicious ? 'danger' : 'success'}>
                        {it.overlay_upper ? 'overlay drift' : it.suspicious ? 'modified' : 'clean'}
                      </Tag>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Panel>

        <Panel scroll label="Correlated DNS and tunneling candidates" className="p-0">
          <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[14px] py-[8px]">
            <span className="text-label uppercase text-ink-muted">
              {`DNS & domain telemetry (${String(dns?.observed_domains ?? 0)} observed)`}
            </span>
            <Tag tone={(dns?.flagged_domains ?? 0) > 0 ? 'danger' : 'info'}>
              {`${String(dns?.flagged_domains ?? 0)} flagged`}
            </Tag>
          </div>
          {(dns?.observations.length ?? 0) === 0 ? (
            <div className="p-[14px] text-caption text-ink-muted">No domain names observed in current ledger arguments.</div>
          ) : (
            <table className="w-full border-collapse text-left font-mono text-code-sm">
              <tbody>
                {(dns?.observations ?? []).slice(0, 20).map((obs) => (
                  <tr key={obs.domain} className="border-b border-border last:border-b-0">
                    <td className="px-[12px] py-[7px] text-ink">{printable(obs.domain)}</td>
                    <td className="px-[12px] py-[7px] text-ink-muted">{`H=${obs.entropy.toFixed(2)} · ${String(obs.hits)}x`}</td>
                    <td className="px-[12px] py-[7px]">
                      <Tag tone={obs.suspicious ? 'danger' : 'success'}>
                        {obs.suspicious ? (obs.suspicion_tag ?? 'suspicious') : 'clean'}
                      </Tag>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Panel>
      </div>
    </div>
  )
}
