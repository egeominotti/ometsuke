import { useEffect, useState } from 'react'
import { CopyButton, cx, Tag } from '@/components/Primitives'
import type { PolicyItem } from '@/data/content'
import { MINI_TONE_STYLES, MiniIsoMonolith } from './MiniIsoMonolith'

type SimMode = 'monitor' | 'blocked' | 'sealed'

export function IsometricPolicyLab({ policy }: { policy: PolicyItem }) {
  const [simMode, setSimMode] = useState<SimMode>('monitor')

  useEffect(() => {
    setSimMode('monitor')
  }, [policy.id])

  const primaryHook = policy.hooks[0] ?? policy.hookKind
  const shortHook = primaryHook.length > 22 ? `${primaryHook.slice(0, 20)}..` : primaryHook

  const meta = {
    monitor: {
      tone: 'live' as const,
      badge: 'MONITOR · LEDGER ONLY (0 KILLED)',
      outcome: `Tetragon attaches ${primaryHook} in Ring 0 monitor mode. Matching syscalls commit to SQLite WAL with zero disruption to production processes.`,
    },
    blocked: {
      tone: 'danger' as const,
      badge: '403 · HUMAN SEAL & LOAD PROOF REQUIRED',
      outcome: `Unsealed enforce transition rejected at Seal Gate. Ometsuke requires proof that ${policy.name} is currently attached in monitor mode plus an explicit human reason.`,
    },
    sealed: {
      tone: 'success' as const,
      badge: '✓ SEALED ENFORCE · SHA-256 AUDIT ROW',
      outcome: `Human seal recorded into append-only SHA-256 chain. Ring 0 ${policy.hookKind} actively blocks matching calls and supports instant revert back to monitor mode.`,
    },
  }[simMode]

  const styles = MINI_TONE_STYLES[meta.tone]
  const loadCmd = `curl -X POST -H "Ometsuke-Token: $TOKEN" -H "Content-Type: application/yaml" --data-binary @policies/${policy.id}.yaml http://127.0.0.1:7070/api/v1/policies`
  const badgeW = Math.max(196, meta.badge.length * 6.2 + 20)

  return (
    <div className="space-y-[10px] border border-border bg-surface-sunken p-[12px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex items-center gap-[8px]">
          <Tag tone={meta.tone}>Isometric Kernel Lifecycle</Tag>
          <span className="font-mono text-code-sm text-ink-muted">
            {policy.hookKind} · {policy.hooks.length} hook(s)
          </span>
        </div>
        <div className="flex flex-wrap gap-[4px]">
          {(
            [
              ['monitor', '1. Monitor (Watch)'],
              ['blocked', '2. Unsealed Enforce'],
              ['sealed', '3. Human-Sealed Enforce'],
            ] as const
          ).map(([id, label]) => (
            <button
              key={id}
              type="button"
              aria-pressed={simMode === id}
              onClick={() => setSimMode(id)}
              className={cx(
                'h-[26px] border px-[8px] text-[11px] font-semibold uppercase tracking-[0.05em] rounded-sm',
                simMode === id
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      <div className="dot-grid border border-border bg-bg p-[8px]">
        <svg
          viewBox="0 0 640 174"
          role="img"
          aria-label={`Isometric kernel attachment simulator for ${policy.name} in ${simMode} state`}
          className="h-auto w-full"
        >
          <line x1={110} y1={108} x2={320} y2={108} className={styles.stroke} strokeWidth={2.2} />
          <line
            x1={320}
            y1={108}
            x2={530}
            y2={108}
            className={simMode === 'monitor' ? 'stroke-border-strong' : styles.stroke}
            strokeWidth={simMode === 'monitor' ? 1.3 : 2.2}
            strokeDasharray={simMode === 'monitor' ? '4 4' : undefined}
          />
          <line x1={320} y1={34} x2={320} y2={84} className={styles.stroke} strokeWidth={1.2} strokeDasharray="3 3" />

          <MiniIsoMonolith x={110} y={108} title="RING 3 · PROC" sub="Observed workload" tone="live" active />
          <MiniIsoMonolith
            x={320}
            y={108}
            title={`RING 0 · ${policy.hookKind.toUpperCase()}`}
            sub={shortHook}
            tone={simMode === 'sealed' ? 'success' : 'live'}
            active
          />
          <MiniIsoMonolith
            x={530}
            y={108}
            title="HUMAN SEAL GATE"
            sub={simMode === 'sealed' ? 'SHA-256 sealed' : 'Zero auto-enforce'}
            tone={simMode === 'blocked' ? 'danger' : 'success'}
            active={simMode !== 'monitor'}
            blocked={simMode === 'blocked'}
          />

          <g transform="translate(320, 22)">
            <rect x={-badgeW / 2} y={-11} width={badgeW} height={21} className={cx('fill-surface', styles.stroke)} strokeWidth={1.3} />
            <text x={0} y={2} textAnchor="middle" className={cx('font-mono text-[9.5px] font-semibold', styles.text)}>
              {meta.badge}
            </text>
          </g>
        </svg>
      </div>

      <p className="m-0 text-caption text-ink-muted">{meta.outcome}</p>

      <div className="flex flex-wrap items-center justify-between gap-[8px] border border-border bg-surface px-[10px] py-[6px]">
        <code className="min-w-0 flex-1 overflow-x-auto font-mono text-code-sm text-ink">{loadCmd}</code>
        <CopyButton text={loadCmd} label="Copy load curl" />
      </div>
    </div>
  )
}
