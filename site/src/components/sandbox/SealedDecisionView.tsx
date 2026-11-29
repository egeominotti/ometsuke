import { useState } from 'react'
import { Tag } from '@/components/Primitives'

export function SealedDecisionView() {
  const [reason, setReason] = useState(
    'Verified indirect prompt injection in coding-agent workspace; enforce credential guard.',
  )
  const [sealed, setSealed] = useState<{ verdict: 'approved' | 'rejected'; hash: string; reason: string } | null>(null)

  const sealCase = (verdict: 'approved' | 'rejected') => {
    const hash = verdict === 'approved' ? '7b9e4f1a8c2d…a041' : '3d11c89e4b7a…f208'
    setSealed({ verdict, hash, reason: reason.trim() || 'Operator reviewed evidence packet.' })
  }

  return (
    <div className="grid grid-cols-1 gap-[12px] lg:grid-cols-12">
      <div className="dot-grid space-y-[12px] border border-border bg-surface-sunken p-[16px] lg:col-span-7">
        <div className="flex flex-wrap items-center justify-between gap-[8px]">
          <span className="font-mono text-code-sm font-semibold text-ink">
            CASE #0419 · AI AGENT CREDENTIAL EXFILTRATION
          </span>
          <Tag tone={sealed ? (sealed.verdict === 'approved' ? 'success' : 'info') : 'warning'}>
            {sealed ? `SEALED: ${sealed.verdict}` : 'AWAITING HUMAN SEAL'}
          </Tag>
        </div>

        <div className="grid grid-cols-1 gap-[8px] sm:grid-cols-3">
          <div className="border border-border bg-surface p-[10px]">
            <div className="font-mono text-label uppercase text-live">1 · CEL Predicate</div>
            <div className="mt-[4px] font-mono text-code-sm text-ink">
              hook == &quot;security_file_open&quot; &amp;&amp; path.startsWith(&quot;/.aws&quot;)
            </div>
            <div className="mt-[6px] text-caption text-success">MATCHED · 0.08ms</div>
          </div>
          <div className="border border-border bg-surface p-[10px]">
            <div className="font-mono text-label uppercase text-warning">2 · Calibrated Judge</div>
            <div className="mt-[4px] font-mono text-[20px] font-medium text-danger">p = 0.94</div>
            <div className="mt-[4px] text-caption text-ink-muted">High threshold 0.85 exceeded</div>
          </div>
          <div className="border border-border bg-surface p-[10px]">
            <div className="font-mono text-label uppercase text-info">3 · Cited Explanation</div>
            <div className="mt-[4px] text-caption text-ink">
              Agent <span className="font-mono">[#ev-9041]</span> opened AWS creds 1.3s after curl{' '}
              <span className="font-mono">[#ev-9040]</span>.
            </div>
          </div>
        </div>

        <div className="border border-border bg-surface p-[10px]">
          <div className="mb-[6px] flex items-center justify-between font-mono text-code-sm text-ink-muted">
            <span>Probability gauge (low 0.15 · high 0.85 · cut 0.90)</span>
            <span className="text-danger">0.94</span>
          </div>
          <div className="relative h-[10px] w-full border border-border bg-surface-sunken">
            <div className="h-full w-[94%] bg-danger" />
          </div>
        </div>
      </div>

      <div className="corner-ticks space-y-[10px] border border-border bg-surface p-[14px] lg:col-span-5">
        <div className="text-label uppercase tracking-[0.06em] text-ink-muted">Human Seal Gate (No Auto-Enforce)</div>
        <p className="m-0 text-caption text-ink-muted">
          Models and MCP agents stop here. Only a human operator can seal a verdict into the SHA-256 hash-chained audit
          ledger.
        </p>
        <label className="block space-y-[4px]">
          <span className="text-label uppercase text-ink-muted">Operator seal reason</span>
          <input
            type="text"
            value={reason}
            onChange={(e) => setReason(e.currentTarget.value)}
            className="h-[32px] w-full border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink rounded-sm"
          />
        </label>
        <div className="flex flex-wrap gap-[8px]">
          <button
            type="button"
            onClick={() => sealCase('approved')}
            className="h-[32px] bg-accent px-[12px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            ✓ Seal &amp; approve enforce
          </button>
          <button
            type="button"
            onClick={() => sealCase('rejected')}
            className="h-[32px] border border-border-strong bg-transparent px-[12px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
          >
            × Reject as benign
          </button>
        </div>
        {sealed && (
          <div role="status" className="border border-success bg-success-soft p-[10px] font-mono text-code-sm text-ink">
            <div>Audit chain appended · verdict={sealed.verdict}</div>
            <div className="text-caption text-ink-muted">SHA-256 row_hash: {sealed.hash} · chain valid</div>
          </div>
        )}
      </div>
    </div>
  )
}
