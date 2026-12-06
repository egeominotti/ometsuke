import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { enterpriseApi } from '@/api/enterprise'
import { messageOf } from '@/api/hooks/loadable'
import { useActiveNode } from '@/api/nodeScope'
import { Button } from '@/components/Button'
import { Select } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

export function ForensicsBaselinePanel() {
  const qc = useQueryClient()
  const activeNode = useActiveNode()
  const [selection, setSelection] = useState<{ node: string | null; from: string; to: string }>({
    node: activeNode,
    from: '',
    to: '',
  })
  const fromId = selection.node === activeNode ? selection.from : ''
  const toId = selection.node === activeNode ? selection.to : ''
  const setFromId = (from: string) => setSelection((prev) => ({ node: activeNode, from, to: prev.node === activeNode ? prev.to : '' }))
  const setToId = (to: string) => setSelection((prev) => ({ node: activeNode, from: prev.node === activeNode ? prev.from : '', to }))
  const copyHash = useCopy()

  const auditQuery = useQuery({
    queryKey: ['enterprise', 'audit-verify'],
    queryFn: ({ signal }) => enterpriseApi.verifyAudit(signal),
    retry: false,
  })
  const diffQuery = useQuery({
    queryKey: ['enterprise', 'dfir-diff', activeNode ?? 'local', fromId, toId],
    queryFn: ({ signal }) =>
      enterpriseApi.forensicsDiff(
        {
          ...(fromId !== '' ? { from: Number(fromId) } : {}),
          ...(toId !== '' ? { to: Number(toId) } : {}),
        },
        signal,
      ),
    retry: false,
  })
  const histQuery = useQuery({
    queryKey: ['enterprise', 'dfir-history', activeNode ?? 'local'],
    queryFn: ({ signal }) => enterpriseApi.forensicsHistory(signal),
    retry: false,
  })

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
          {auditQuery.isError ? (
            <p role="alert" className="m-0 text-caption text-danger">
              {printable(messageOf(auditQuery.error))}
            </p>
          ) : (
            <p className="m-0 text-body text-ink">{chain?.reason ? printable(chain.reason) : 'Verifying append-only audit log integrity…'}</p>
          )}
          {chain !== undefined && (
            <div className="flex flex-wrap items-center justify-between gap-[8px] font-mono text-code-sm text-ink-muted">
              <span>{`chained: ${String(chain.chained_rows)} · legacy: ${String(chain.legacy_rows)} · head: ${chain.head_hash.slice(0, 20)}`}</span>
              <Button variant="outline" size={28} onClick={() => copyHash.copy(chain.head_hash)}>
                {copyHash.said || 'Copy head hash'}
              </Button>
            </div>
          )}
        </Panel>

        <Panel className="flex flex-col justify-between gap-[10px] p-[16px]">
          <div className="flex items-center justify-between gap-[8px]">
            <span className="text-label uppercase text-ink-muted">DFIR baseline drift vs stored snapshot</span>
            {diff !== undefined && (
              <Tag tone={diff.drift_detected ? 'warning' : 'success'}>
                {!diff.has_baseline ? 'no baseline' : diff.drift_detected ? 'drift detected' : 'no drift'}
              </Tag>
            )}
          </div>
          {diffQuery.isError ? (
            <p role="alert" className="m-0 text-caption text-danger">
              {printable(messageOf(diffQuery.error))}
            </p>
          ) : (
            <p className="m-0 text-body text-ink">{diff?.summary ? printable(diff.summary) : 'Comparing host state with stored baseline…'}</p>
          )}
          {(history?.dfir.length ?? 0) > 0 && (
            <div className="flex flex-wrap items-center gap-[8px]">
              <Select aria-label="Baseline snapshot (from)" value={fromId} onChange={(e) => setFromId(e.currentTarget.value)} className="h-[28px] w-auto">
                <option value="">From: latest baseline</option>
                {(history?.dfir ?? []).map((s) => (
                  <option key={s.id} value={String(s.id)}>
                    {`#${String(s.id)} · ${daySecond(s.captured_at)}`}
                  </option>
                ))}
              </Select>
              <Select aria-label="Comparison snapshot (to)" value={toId} onChange={(e) => setToId(e.currentTarget.value)} className="h-[28px] w-auto">
                <option value="">To: live host sweep</option>
                {(history?.dfir ?? []).map((s) => (
                  <option key={s.id} value={String(s.id)}>
                    {`#${String(s.id)} · ${daySecond(s.captured_at)}`}
                  </option>
                ))}
              </Select>
            </div>
          )}
          <div className="flex flex-wrap items-center justify-between gap-[8px]">
            <span className="font-mono text-code-sm text-ink-muted">
              {diff !== undefined
                ? `risk delta: ${diff.risk_delta >= 0 ? '+' : ''}${String(diff.risk_delta)} · +${String(diff.added_persistence.length)} persistence · +${String(diff.added_suid.length)} SUID · mod delta ${String(diff.modules_count_delta)}`
                : '—'}
            </span>
            <Button variant="primary" size={28} disabled={saveMut.isPending || activeNode !== null} onClick={() => saveMut.mutate()}>
              {saveMut.isPending ? 'Saving…' : activeNode !== null ? 'Hub-local only' : 'Save baseline snapshot'}
            </Button>
          </div>
          {activeNode !== null && (
            <span className="text-caption text-ink-muted">Manual snapshots run on the local hub; remote agents push snapshots automatically.</span>
          )}
          {saveMut.isError && (
            <p role="alert" className="m-0 text-caption text-danger">
              {printable(messageOf(saveMut.error))}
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
            {diff.removed_suid.map((s, i) => (
              <li key={`rs-${String(i)}`}>{`- SUID ${printable(s.path)} (${printable(s.mode)})`}</li>
            ))}
            {diff.added_suspicious_modules.map((m) => (
              <li key={`mod-${m}`}>{`+ suspicious kernel module ${printable(m)}`}</li>
            ))}
            {(diff.removed_suspicious_modules ?? []).map((m) => (
              <li key={`rmod-${m}`}>{`- suspicious kernel module ${printable(m)}`}</li>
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
        {histQuery.isError ? (
          <div role="alert" className="p-[16px] text-caption text-danger">
            {printable(messageOf(histQuery.error))}
          </div>
        ) : (history?.dfir.length ?? 0) === 0 ? (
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
      {(history?.hardening.length ?? 0) > 0 && (
        <Panel scroll label="Stored kernel hardening snapshot history" className="p-0">
          <div className="border-b border-border bg-surface-sunken px-[16px] py-[8px] text-label uppercase text-ink-muted">
            {`Hardening score snapshots (${String(history?.hardening.length ?? 0)})`}
          </div>
          <table className="w-full border-collapse text-left font-mono text-code-sm">
            <thead>
              <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                <th className="px-[14px] py-[8px]">Captured</th>
                <th className="px-[14px] py-[8px]">Host</th>
                <th className="px-[14px] py-[8px]">Score</th>
                <th className="px-[14px] py-[8px]">Hardened</th>
                <th className="px-[14px] py-[8px]">Exposed</th>
              </tr>
            </thead>
            <tbody>
              {(history?.hardening ?? []).map((h) => (
                <tr key={h.id} className="border-b border-border last:border-b-0">
                  <td className="px-[14px] py-[8px] text-ink-muted">{daySecond(h.captured_at)}</td>
                  <td className="px-[14px] py-[8px] text-ink">{printable(h.hostname)}</td>
                  <td className="px-[14px] py-[8px]"><Tag tone={h.score_percent >= 80 ? 'success' : 'warning'}>{`${String(h.score_percent)}%`}</Tag></td>
                  <td className="px-[14px] py-[8px]">{String(h.hardened)}</td>
                  <td className="px-[14px] py-[8px]">{String(h.exposed)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Panel>
      )}
    </div>
  )
}
