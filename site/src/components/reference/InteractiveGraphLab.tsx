import { useEffect, useState } from 'react'
import { cx, Tag } from '@/components/Primitives'
import type { GraphItem } from '@/data/content'
import { MINI_TONE_STYLES, MiniIsoMonolith } from './MiniIsoMonolith'

export function InteractiveGraphLab({ graph }: { graph: GraphItem }) {
  const judgedStep = graph.steps.find((s) => s.kind === 'judged')
  const actionStep = graph.steps.find((s) => s.kind === 'action')
  const noAt = typeof judgedStep?.noAt === 'number' ? judgedStep.noAt : 0.25
  const yesAt = typeof judgedStep?.yesAt === 'number' ? judgedStep.yesAt : 0.85

  const [celMatch, setCelMatch] = useState(true)
  const [prob, setProb] = useState(0.91)
  const [humanSealed, setHumanSealed] = useState(false)

  useEffect(() => {
    setCelMatch(true)
    setProb(Math.min(0.95, Math.max(yesAt + 0.05, 0.88)))
    setHumanSealed(false)
  }, [graph.id, yesAt])

  const outcome = !celMatch
    ? {
        tone: 'live' as const,
        badge: 'CEL FALSE → DROPPED LOCALLY ($0.00)',
        summary: 'Entry CEL predicate evaluated false in <0.1ms. Zero judge calls, zero alert noise.',
        activeStage: 1,
        blocked: false,
      }
    : prob <= noAt
      ? {
          tone: 'success' as const,
          badge: `JUDGE p=${prob.toFixed(2)} <= ${noAt.toFixed(2)} → ALLOW`,
          summary: 'Calibrated judge scored below the low threshold. Event remains in ledger without paging operators.',
          activeStage: 2,
          blocked: false,
        }
      : prob < yesAt
        ? {
            tone: 'warning' as const,
            badge: `UNCERTAIN BAND (${noAt.toFixed(2)} < ${prob.toFixed(2)} < ${yesAt.toFixed(2)})`,
            summary: 'Score landed in the uncertain band. Ometsuke opens a human triage case with numbered evidence citations.',
            activeStage: 2,
            blocked: false,
          }
        : !humanSealed
          ? {
              tone: 'danger' as const,
              badge: `p=${prob.toFixed(2)} >= ${yesAt.toFixed(2)} → BLOCKED AT SEAL GATE`,
              summary: `Graph proposes "${actionStep?.propose || 'policy-enforce'}" and stops cleanly at the Human Seal Gate until an operator approves.`,
              activeStage: 3,
              blocked: true,
            }
          : {
              tone: 'success' as const,
              badge: `✓ OPERATOR SEALED (${actionStep?.propose || 'approved'})`,
              summary: 'Operator reviewed evidence and sealed the proposed action into the append-only SHA-256 audit chain.',
              activeStage: 3,
              blocked: false,
            }

  const styles = MINI_TONE_STYLES[outcome.tone]
  const badgeW = Math.max(210, outcome.badge.length * 6.2 + 20)

  return (
    <div className="space-y-[12px] border border-border bg-surface-sunken p-[12px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <Tag tone={outcome.tone}>Live CEL &amp; Judge Simulator</Tag>
          <span className="font-mono text-code-sm text-ink-muted">
            no &le; {noAt.toFixed(2)} · yes &ge; {yesAt.toFixed(2)}
          </span>
        </div>

        <div className="flex flex-wrap items-center gap-[6px]">
          <button
            type="button"
            aria-pressed={celMatch}
            onClick={() => setCelMatch((v) => !v)}
            className={cx(
              'h-[26px] border px-[8px] font-mono text-[11px] rounded-sm',
              celMatch ? 'border-live bg-surface-raised text-ink' : 'border-border bg-surface text-ink-muted',
            )}
          >
            CEL: {celMatch ? 'TRUE' : 'FALSE'}
          </button>
          <button
            type="button"
            aria-pressed={humanSealed}
            disabled={!celMatch || prob < yesAt}
            onClick={() => setHumanSealed((v) => !v)}
            className={cx(
              'h-[26px] border px-[8px] font-mono text-[11px] rounded-sm disabled:opacity-40',
              humanSealed ? 'border-success bg-surface-raised text-success' : 'border-accent bg-accent text-on-accent font-semibold',
            )}
          >
            {humanSealed ? '✓ Human Sealed' : 'Apply Human Seal'}
          </button>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-[10px] border border-border bg-surface px-[12px] py-[8px]">
        <label htmlFor={`prob-${graph.id}`} className="font-mono text-code-sm text-ink">
          Judge p = <strong className="tabular text-live">{prob.toFixed(2)}</strong>
        </label>
        <input
          id={`prob-${graph.id}`}
          type="range"
          min={0}
          max={1}
          step={0.01}
          value={prob}
          onChange={(e) => {
            setProb(Number(e.target.value))
            setHumanSealed(false)
          }}
          className="min-w-[160px] flex-1 accent-(--live)"
        />
        <div className="flex gap-[4px]">
          {[
            ['Benign', Math.max(0.08, noAt - 0.1)],
            ['Uncertain', Number(((noAt + yesAt) / 2).toFixed(2))],
            ['Critical', Math.min(0.96, yesAt + 0.08)],
          ].map(([lbl, val]) => (
            <button
              key={String(lbl)}
              type="button"
              onClick={() => {
                setCelMatch(true)
                setProb(Number(val))
                setHumanSealed(false)
              }}
              className="h-[24px] border border-border bg-surface-sunken px-[7px] text-[10px] font-semibold uppercase tracking-[0.05em] text-ink-muted hover:text-ink rounded-sm"
            >
              {lbl}
            </button>
          ))}
        </div>
      </div>

      <div className="dot-grid border border-border bg-bg p-[8px]">
        <svg
          viewBox="0 0 640 174"
          role="img"
          aria-label={`Interactive isometric route evaluation for ${graph.title}: ${outcome.badge}`}
          className="h-auto w-full"
        >
          <line x1={82} y1={108} x2={240} y2={108} className="stroke-live" strokeWidth={2.2} />
          <line
            x1={240}
            y1={108}
            x2={398}
            y2={108}
            className={outcome.activeStage >= 2 ? styles.stroke : 'stroke-border-strong'}
            strokeWidth={outcome.activeStage >= 2 ? 2.2 : 1.2}
            strokeDasharray={outcome.activeStage >= 2 ? undefined : '4 4'}
          />
          <line
            x1={398}
            y1={108}
            x2={556}
            y2={108}
            className={outcome.activeStage >= 3 ? styles.stroke : 'stroke-border-strong'}
            strokeWidth={outcome.activeStage >= 3 ? 2.2 : 1.2}
            strokeDasharray={outcome.activeStage >= 3 ? undefined : '4 4'}
          />
          <line x1={320} y1={34} x2={320} y2={78} className={styles.stroke} strokeWidth={1.2} strokeDasharray="3 3" />

          <MiniIsoMonolith x={82} y={108} title="RING 0 EVENT" sub={graph.settle || 'live stream'} tone="live" active />
          <MiniIsoMonolith x={240} y={108} title="BOUNDED CEL" sub={celMatch ? 'matched <1ms' : 'filtered out'} tone="live" active />
          <MiniIsoMonolith
            x={398}
            y={108}
            title="JUDGE GAUGE"
            sub={celMatch ? `p = ${prob.toFixed(2)}` : 'skipped ($0)'}
            tone={prob >= yesAt ? 'warning' : 'success'}
            active={outcome.activeStage >= 2}
          />
          <MiniIsoMonolith
            x={556}
            y={108}
            title="HUMAN SEAL"
            sub={humanSealed ? 'SHA-256 sealed' : actionStep?.propose || 'proposal gate'}
            tone={outcome.blocked ? 'danger' : 'success'}
            active={outcome.activeStage >= 3}
            blocked={outcome.blocked}
          />

          <g transform="translate(320, 22)">
            <rect x={-badgeW / 2} y={-11} width={badgeW} height={21} className={cx('fill-surface', styles.stroke)} strokeWidth={1.3} />
            <text x={0} y={2} textAnchor="middle" className={cx('font-mono text-[9.5px] font-semibold', styles.text)}>
              {outcome.badge}
            </text>
          </g>
        </svg>
      </div>

      <p className="m-0 text-caption text-ink-muted">{outcome.summary}</p>
    </div>
  )
}
