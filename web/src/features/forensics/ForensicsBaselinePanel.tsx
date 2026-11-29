import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { enterpriseApi } from '@/api/enterprise'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

export function ForensicsBaselinePanel() {
  const qc = useQueryClient()
  const auditQuery = useQuery({ queryKey: ['enterprise', 'audit-verify'], queryFn: () => enterpriseApi.verifyAudit() })
  const diffQuery = useQuery({ queryKey: ['enterprise', 'dfir-diff'], queryFn: () => enterpriseApi.forensicsDiff() })
  const histQuery = useQuery({ queryKey: ['enterprise', 'dfir-history'], queryFn: () => enterpriseApi.forensicsHistory() })

  const saveMut = useMutation({
    mutationFn: () => enterpriseApi.saveSnapshot(),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['enterprise', 'dfir-diff'] })
      void qc.invalidateQueries({ queryKey: ['enterprise', 'dfir-history'] })
    },
  })

  const chain = auditQuery.data
  const diff = diffQuery.data
  const history = histQuery.data

  return (
    <div className="flex flex-col gap-[16px]">
      <div className="grid grid-cols-1 gap-[14px] md:grid-cols-2">
        <Panel className="flex flex-col gap-[8px] p-[16px]">
          <div className="flex items-center justify-between gap-[8px]">
            <span className="text-label uppercase text-ink-muted">Audit log SHA-256 hash chain</span>
            {chain !== undefined && (
              <Tag tone={chain.valid ? 'success' : 'danger'} filled={!chain.valid}>
                {chain.valid ? 'chain verified' : 'tamper detected'}
              </Tag>
            )}
          </div>
          <p className="m-0 text-body text-ink">{chain?.reason ?? 'Verifying append-only audit log integrity…'}</p>
          {chain !== undefined && (
            <div className="font-mono text-code-sm text-ink-muted">
              {`chained: ${String(chain.chained_rows)} · legacy: ${String(chain.legacy_rows)} · head: ${chain.head_hash.slice(0, 20)}`}
            </div>
          )}
        </Panel>

        <Panel className="flex flex-col justify-between gap-[10px] p-[16px]">
          <div className="flex items-center justify-between gap-[8px]">
            <span className="text-label uppercase text-ink-muted">DFIR baseline drift vs latest snapshot</span>
            {diff !== undefined && (
              <Tag tone={diff.drift_detected ? 'warning' : 'success'}>
                {!diff.has_baseline ? 'no baseline' : diff.drift_detected ? 'drift detected' : 'no drift'}
              </Tag>
            )}
          </div>
          <p className="m-0 text-body text-ink">{diff?.summary ?? 'Comparing live host state with stored baseline…'}</p>
          <div className="flex flex-wrap items-center justify-between gap-[8px]">
            <span className="font-mono text-code-sm text-ink-muted">
              {diff !== undefined
                ? `risk delta: ${diff.risk_delta >= 0 ? '+' : ''}${String(diff.risk_delta)} · +${String(diff.added_persistence.length)} persistence · +${String(diff.added_suid.length)} SUID · mod delta ${String(diff.modules_count_delta)}`
                : '—'}
            </span>
            <Button variant="primary" size={28} disabled={saveMut.isPending} onClick={() => saveMut.mutate()}>
              {saveMut.isPending ? 'Saving…' : 'Save baseline snapshot'}
            </Button>
          </div>
          {saveMut.isError && (
            <p className="m-0 text-caption text-danger">
              {saveMut.error instanceof Error ? saveMut.error.message : 'Could not save baseline snapshot.'}
            </p>
          )}
        </Panel>
      </div>

      {diff !== undefined && diff.drift_detected && (
        <Panel className="p-[16px]">
          <div className="mb-[8px] text-label uppercase text-ink-muted">Detected baseline deltas</div>
          <ul className="m-0 list-disc space-y-[4px] pl-[18px] font-mono text-code-sm text-ink">
            {diff.taint_changed && (
              <li>{`Kernel taint mask changed: ${String(diff.prev_taint)} -> ${String(diff.curr_taint)}`}</li>
            )}
            {diff.added_persistence.map((p, i) => (
              <li key={`ap-${String(i)}`}>{`+ persistence [${printable(p.category)}] ${printable(p.path)}`}</li>
            ))}
            {diff.removed_persistence.map((p, i) => (
              <li key={`rp-${String(i)}`}>{`- persistence [${printable(p.category)}] ${printable(p.path)}`}</li>
            ))}
            {diff.added_suid.map((s, i) => (
              <li key={`as-${String(i)}`}>{`+ SUID ${printable(s.path)} (${printable(s.mode)})`}</li>
            ))}
            {diff.added_suspicious_modules.map((m) => (
              <li key={`mod-${m}`}>{`+ suspicious kernel module ${printable(m)}`}</li>
            ))}
            {diff.new_hidden_pids.map((pid) => (
              <li key={`pid-${String(pid)}`}>{`+ hidden PID ${String(pid)}`}</li>
            ))}
          </ul>
        </Panel>
      )}

      <Panel scroll label="Stored DFIR snapshot history" className="p-0">
        <div className="border-b border-border bg-surface-sunken px-[16px] py-[8px] text-label uppercase text-ink-muted">
          {`Stored DFIR snapshots (${String(history?.dfir.length ?? 0)}) · Hardening snapshots (${String(history?.hardening.length ?? 0)})`}
        </div>
        {(history?.dfir.length ?? 0) === 0 ? (
          <div className="p-[16px] text-body text-ink-muted">
            No baseline snapshots stored yet. Click &ldquo;Save baseline snapshot&rdquo; or enable <code>-dfir-interval</code>.
          </div>
        ) : (
          <table className="w-full border-collapse text-left text-body">
            <thead>
              <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                <th className="px-[14px] py-[8px]">Captured</th>
                <th className="px-[14px] py-[8px]">Host</th>
                <th className="px-[14px] py-[8px]">Risk</th>
                <th className="px-[14px] py-[8px]">Findings</th>
                <th className="px-[14px] py-[8px]">Taint</th>
                <th className="px-[14px] py-[8px]">Chain SHA-256</th>
              </tr>
            </thead>
            <tbody>
              {(history?.dfir ?? []).map((snap) => (
                <tr key={snap.id} className="border-b border-border last:border-b-0 font-mono text-code-sm">
                  <td className="px-[14px] py-[8px] text-ink-muted">{daySecond(snap.captured_at)}</td>
                  <td className="px-[14px] py-[8px] text-ink">{printable(snap.hostname)}</td>
                  <td className="px-[14px] py-[8px]">
                    <Tag tone={snap.risk_score > 0 ? 'warning' : 'success'}>{`${String(snap.risk_score)}/100`}</Tag>
                  </td>
                  <td className="px-[14px] py-[8px]">{String(snap.findings_count)}</td>
                  <td className="px-[14px] py-[8px]">{String(snap.kernel_taint)}</td>
                  <td className="px-[14px] py-[8px] text-ink-muted">{snap.chain_sha256.slice(0, 16)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </div>
  )
}
