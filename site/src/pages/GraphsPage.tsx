import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { CopyButton, cx, Panel, SectionSeal, Tag } from '@/components/Primitives'
import { InteractiveGraphLab } from '@/components/reference/InteractiveGraphLab'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_GRAPHS } from '@/data/content'

export function GraphsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [query, setQuery] = useState('')
  const [showWalkthrough, setShowWalkthrough] = useState(false)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return ALL_GRAPHS
    return ALL_GRAPHS.filter((g) =>
      `${g.id} ${g.title} ${g.about} ${g.mitreTechniques.join(' ')} ${g.requiredPolicies.join(' ')}`.toLowerCase().includes(q),
    )
  }, [query])

  const selectedId = searchParams.get('id')
  const selected = useMemo(
    () => filtered.find((g) => g.id === selectedId) ?? ALL_GRAPHS.find((g) => g.id === selectedId) ?? filtered[0],
    [filtered, selectedId],
  )

  useEffect(() => {
    document.title = `CEL Decision Graphs (${ALL_GRAPHS.length}) — Ometsuke`
  }, [])

  return (
    <div className="mx-auto max-w-[1280px] space-y-[20px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex items-start gap-[14px]">
          <SectionSeal kind="decision" />
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-[8px]">
              <span className="text-label uppercase tracking-[0.06em] text-ink-muted">Interactive Reference</span>
              <Tag tone="live">{ALL_GRAPHS.length} Versioned Graphs</Tag>
              <Tag tone="warning">Bounded CEL + Calibrated Judge</Tag>
            </div>
            <h1 className="mt-[4px] mb-[6px] font-display text-[28px] font-medium leading-[34px] text-ink">
              Decision Graphs Catalog
            </h1>
            <p className="m-0 max-w-[74ch] text-body text-ink-muted">
              Each graph routes kernel events through deterministic CEL read steps and optional pinned judge probability
              evaluations before proposing an operator-sealed action.
            </p>
          </div>
          <button
            type="button"
            aria-expanded={showWalkthrough}
            onClick={() => setShowWalkthrough((v) => !v)}
            className="h-[32px] shrink-0 border border-live bg-surface-raised px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:opacity-90 rounded-sm"
          >
            {showWalkthrough ? 'Hide 3D Walkthrough' : '3D CEL & Alert Simulator'}
          </button>
        </div>
      </Panel>

      {showWalkthrough && <ScenarioSimulator initialScenario="cel-alert-pipeline" />}

      <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
        <Panel className="flex max-h-[760px] flex-col lg:col-span-4">
          <div className="border-b border-border bg-surface-sunken p-[10px]">
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filter graph, MITRE ID (T1611, T1620)..."
              className="h-[30px] w-full border border-border-strong bg-surface px-[10px] text-body text-ink rounded-sm"
            />
          </div>
          <div className="overflow-y-auto divide-y divide-border">
            {filtered.map((g) => {
              const active = selected?.id === g.id
              return (
                <button
                  key={g.id}
                  type="button"
                  onClick={() => setSearchParams({ id: g.id })}
                  className={cx(
                    'block w-full border-0 border-l-2 px-[12px] py-[10px] text-left',
                    active
                      ? 'border-l-live bg-surface-raised'
                      : 'border-l-transparent bg-transparent hover:bg-accent-soft',
                  )}
                >
                  <div className="flex items-center justify-between gap-[8px]">
                    <span className="text-body-strong text-ink">{g.title}</span>
                    {g.embedded && <Tag tone="success">Built-in</Tag>}
                  </div>
                  <div className="mt-[2px] font-mono text-code-sm text-ink-muted">{g.id}</div>
                  {g.mitreTechniques.length > 0 && (
                    <div className="mt-[6px] flex flex-wrap gap-[4px]">
                      {g.mitreTechniques.map((m) => (
                        <Tag key={m} tone="info">
                          {m}
                        </Tag>
                      ))}
                    </div>
                  )}
                </button>
              )
            })}
          </div>
        </Panel>

        <Panel ticks className="p-[20px] lg:col-span-8">
          {selected && (
            <div className="space-y-[18px]">
              <div className="flex flex-wrap items-start justify-between gap-[12px]">
                <div>
                  <div className="flex flex-wrap items-center gap-[6px]">
                    <Tag tone={selected.embedded ? 'success' : 'live'}>
                      {selected.embedded ? 'Embedded default' : 'Catalog'}
                    </Tag>
                    <Tag tone="info">rev {selected.revision}</Tag>
                    <Tag tone="info">{selected.judge}</Tag>
                    {selected.mitreTechniques.map((t) => (
                      <Tag key={t} tone="warning">
                        {t}
                      </Tag>
                    ))}
                  </div>
                  <h2 className="mt-[6px] mb-[4px] font-display text-[22px] font-medium text-ink">{selected.title}</h2>
                  <p className="m-0 text-body text-ink-muted">{selected.about}</p>
                </div>
                <div className="flex items-center gap-[8px]">
                  <CopyButton text={selected.yaml} label="Copy YAML" />
                </div>
              </div>

              <InteractiveGraphLab graph={selected} />

              <div className="grid grid-cols-1 gap-[10px] border border-border bg-surface-sunken p-[12px] sm:grid-cols-2">
                <div>
                  <div className="text-label uppercase tracking-[0.06em] text-ink-muted">Entry CEL predicate</div>
                  <code className="mt-[4px] block font-mono text-code-sm text-ink">{selected.enterWhen || 'always'}</code>
                </div>
                <div>
                  <div className="text-label uppercase tracking-[0.06em] text-ink-muted">
                    Settle window &amp; required watch policies
                  </div>
                  <div className="mt-[4px] flex flex-wrap items-center gap-[6px]">
                    <span className="font-mono text-code-sm text-ink">{selected.settle}</span>
                    {selected.requiredPolicies.map((pid) => (
                      <Link
                        key={pid}
                        to={`/reference/policies?id=${encodeURIComponent(pid)}`}
                        className="border border-live px-[6px] py-[1px] font-mono text-code-sm text-link hover:bg-surface-raised"
                      >
                        {pid}
                      </Link>
                    ))}
                  </div>
                </div>
              </div>

              {/* Visual diamond route */}
              <div className="border border-border bg-bg dot-grid p-[16px]">
                <div className="mb-[12px] text-label uppercase tracking-[0.06em] text-ink-muted">
                  Decision route ({selected.steps.length} steps)
                </div>
                <div className="space-y-[10px]">
                  {selected.steps.map((step, i) => {
                    const isAction = step.kind === 'action'
                    const isJudged = step.kind === 'judged'
                    return (
                      <div key={step.id} className="flex items-start gap-[12px]">
                        <div className="mt-[4px] flex flex-col items-center">
                          <span
                            className={cx(
                              'inline-flex h-[14px] w-[14px] border-2',
                              isAction
                                ? 'border-accent bg-accent'
                                : isJudged
                                  ? 'rotate-45 border-warning bg-warning-soft'
                                  : 'rotate-45 border-live bg-surface',
                            )}
                          />
                          {i < selected.steps.length - 1 && <span className="h-[28px] w-[2px] bg-live/50" />}
                        </div>
                        <div className="flex-1 border border-border bg-surface p-[12px]">
                          <div className="flex flex-wrap items-center justify-between gap-[6px]">
                            <span className="font-mono text-code-sm font-medium text-ink">{step.id}</span>
                            <div className="flex items-center gap-[6px]">
                              <Tag tone={isAction ? 'accent' : isJudged ? 'warning' : 'live'}>{step.kind}</Tag>
                              {step.propose && <Tag tone="danger">propose: {step.propose}</Tag>}
                            </div>
                          </div>
                          <div className="mt-[4px] text-body text-ink">{step.ask}</div>
                          {step.expr && (
                            <code className="mt-[6px] block border border-border bg-surface-sunken px-[8px] py-[4px] font-mono text-code-sm text-live">
                              {step.expr}
                            </code>
                          )}
                          {step.proposition && (
                            <p className="mt-[6px] mb-0 text-caption text-ink-muted">{step.proposition}</p>
                          )}
                          {typeof step.noAt === 'number' && typeof step.yesAt === 'number' && (
                            <div className="mt-[8px]">
                              <div className="mb-[3px] flex justify-between font-mono text-[11px] tabular text-ink-muted">
                                <span>no &le; {step.noAt.toFixed(2)}</span>
                                <span>uncertain band</span>
                                <span>yes &ge; {step.yesAt.toFixed(2)}</span>
                              </div>
                              <svg
                                viewBox="0 0 100 8"
                                preserveAspectRatio="none"
                                role="img"
                                aria-label={`Threshold band: no up to ${step.noAt.toFixed(2)}, uncertain between ${step.noAt.toFixed(2)} and ${step.yesAt.toFixed(2)}, yes from ${step.yesAt.toFixed(2)}`}
                                className="block h-[8px] w-full border border-border bg-surface-sunken"
                              >
                                <rect
                                  x={step.noAt * 100}
                                  y={0}
                                  width={Math.max(0, (step.yesAt - step.noAt) * 100)}
                                  height={8}
                                  className="fill-warning-soft"
                                />
                                <line
                                  x1={step.noAt * 100}
                                  y1={0}
                                  x2={step.noAt * 100}
                                  y2={8}
                                  className="stroke-warning"
                                  strokeWidth={1}
                                  vectorEffect="non-scaling-stroke"
                                />
                                <line
                                  x1={step.yesAt * 100}
                                  y1={0}
                                  x2={step.yesAt * 100}
                                  y2={8}
                                  className="stroke-warning"
                                  strokeWidth={1}
                                  vectorEffect="non-scaling-stroke"
                                />
                              </svg>
                            </div>
                          )}
                        </div>
                      </div>
                    )
                  })}
                </div>
              </div>

              <div className="border border-border bg-surface-sunken">
                <div className="flex items-center justify-between border-b border-border bg-surface px-[12px] py-[6px]">
                  <span className="font-mono text-code-sm text-ink-muted">{selected.id}.yaml</span>
                  <CopyButton text={selected.yaml} />
                </div>
                <pre
                  tabIndex={0}
                  aria-label={`${selected.id} decision graph YAML`}
                  className="m-0 max-h-[360px] overflow-auto p-[14px] font-mono text-code leading-[20px] text-ink"
                >
                  <code>{selected.yaml}</code>
                </pre>
              </div>
            </div>
          )}
        </Panel>
      </div>
    </div>
  )
}
