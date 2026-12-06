import { useQuery } from '@tanstack/react-query'
import { enterpriseApi } from '@/api/enterprise'
import { useActiveNode } from '@/api/nodeScope'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'

export function ForensicsFimDnsCards() {
  const activeNode = useActiveNode()
  const copyHash = useCopy()
  const fimQuery = useQuery({ queryKey: ['enterprise', 'fim', activeNode ?? 'local'], queryFn: () => enterpriseApi.fim(), retry: false })
  const dnsQuery = useQuery({ queryKey: ['enterprise', 'dns', activeNode ?? 'local'], queryFn: () => enterpriseApi.dns(), retry: false })
  const fim = fimQuery.data
  const dns = dnsQuery.data

  return (
    <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-2">
      <Panel scroll label="Binary FIM and OverlayFS upperdir check" className="p-0">
        <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[14px] py-[8px]">
          <span className="text-label uppercase text-ink-muted">{`Binary FIM & OverlayFS drift (${String(fim?.total_checked ?? 0)} checked)`}</span>
          <Tag tone={(fim?.flagged_count ?? 0) > 0 ? 'danger' : 'success'}>
            {(fim?.flagged_count ?? 0) > 0 ? `${String(fim?.flagged_count)} flagged` : 'intact'}
          </Tag>
        </div>
        {fimQuery.isLoading ? (
          <div className="p-[14px] text-caption text-ink-muted">Hashing system and container binaries…</div>
        ) : fimQuery.isError ? (
          <div role="alert" className="p-[14px] text-caption text-danger">
            {fimQuery.error instanceof Error ? fimQuery.error.message : 'Could not run binary FIM check.'}
          </div>
        ) : (fim?.items.length ?? 0) === 0 ? (
          <div className="p-[14px] text-caption text-ink-muted">
            Read-only Linux binary SHA-256 &amp; overlayfs check requires a live Linux host.
          </div>
        ) : (
          <table className="w-full border-collapse text-left font-mono text-code-sm">
            <tbody>
              {(fim?.items ?? []).map((it) => (
                <tr key={it.path} className="border-b border-border last:border-b-0">
                  <td className="px-[12px] py-[7px] text-ink">
                    <div className="flex flex-col">
                      <span>{printable(it.path)}</span>
                      {it.reason && <span className="font-sans text-caption text-danger">{printable(it.reason)}</span>}
                    </div>
                  </td>
                  <td className="px-[12px] py-[7px] text-ink-muted">
                    <button
                      type="button"
                      onClick={() => copyHash.copy(it.sha256)}
                      title="Copy full SHA-256"
                      className="cursor-pointer border-0 bg-transparent p-0 font-mono text-code-sm text-ink-muted underline hover:text-ink"
                    >
                      {it.sha256.slice(0, 14)}
                    </button>
                  </td>
                  <td className="px-[12px] py-[7px]">
                    <div className="flex flex-wrap gap-[4px]">
                      <Tag tone={it.suspicious ? 'danger' : 'success'}>
                        {it.overlay_upper ? 'overlay drift' : it.package_drift ? 'pkg drift' : it.suspicious ? 'modified' : 'clean'}
                      </Tag>
                      {it.mitre && <Tag tone="info">{printable(it.mitre)}</Tag>}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>

      <Panel scroll label="Correlated DNS and tunneling candidates" className="p-0">
        <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[14px] py-[8px]">
          <span className="text-label uppercase text-ink-muted">{`DNS & domain telemetry (${String(dns?.observed_domains ?? 0)} observed)`}</span>
          <Tag tone={(dns?.flagged_domains ?? 0) > 0 ? 'danger' : 'info'}>{`${String(dns?.flagged_domains ?? 0)} flagged`}</Tag>
        </div>
        {dnsQuery.isLoading ? (
          <div className="p-[14px] text-caption text-ink-muted">Analyzing ledger domain telemetry…</div>
        ) : dnsQuery.isError ? (
          <div role="alert" className="p-[14px] text-caption text-danger">
            {dnsQuery.error instanceof Error ? dnsQuery.error.message : 'Could not analyze DNS telemetry.'}
          </div>
        ) : (dns?.observations.length ?? 0) === 0 ? (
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
  )
}
