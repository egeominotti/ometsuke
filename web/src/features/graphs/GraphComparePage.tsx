import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import type { GraphCompareResult, GraphReplay } from '@/api/pending/graphs'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

const CRUMB = { label: 'Decision graphs', to: '/graphs' }

function parseOptionalNumber(raw: string): number | undefined {
  const trimmed = raw.trim()
  if (trimmed === '') return undefined
  const n = Number(trimmed)
  return Number.isFinite(n) ? n : Number.NaN
}

function ReplaySummary({ label, side }: { label: string; side: GraphReplay }) {
  const rows: [string, number][] = [
    ['Sampled', side.sampled],
    ['Skipped (outside enter)', side.skipped],
    ['Closed', side.closed],
    ['Review', side.review],
    ['Freeze process', side.freeze ?? 0],
    ['Isolate container', side.isolate],
    ['Kill process', side.kill],
    ['Unavailable judgment', side.unavailable],
  ]
  return (
    <Panel as="section" aria-label={label} className="flex min-w-0 flex-1 flex-col gap-[10px] p-[20px]">
      <div className="flex flex-wrap items-baseline justify-between gap-[8px]">
        <h2 className="m-0 text-subtitle">{label}</h2>
        <span className="font-mono text-code-sm text-ink-muted">{`${printable(side.graph)} · rev ${String(side.revision)}`}</span>
      </div>
      <dl className="m-0 grid grid-cols-[minmax(0,1fr)_auto] gap-x-[16px] gap-y-[6px]">
        {rows.map(([k, v]) => (
          <div key={k} className="contents">
            <dt className="text-ink-muted">{k}</dt>
            <dd className="m-0 font-mono text-code-sm">{String(v)}</dd>
          </div>
        ))}
      </dl>
    </Panel>
  )
}

/** Comparative replay across two graph revisions or threshold overrides (J-8). */
export function GraphComparePage() {
  const [params] = useSearchParams()
  const paramGraph = params.get('graph') ?? ''
  const client = useClient()
  const graphsView = usePending(['graphs', 'view', undefined], (c) => c.graphs.view())
  const graphNames = useMemo(() => (graphsView.status === 'ready' ? graphsView.data.graphs.map((g) => g.name) : []), [graphsView])
  const paramLoaded = paramGraph !== '' && graphNames.includes(paramGraph)
  const unloadedParam = graphsView.status === 'ready' && paramGraph !== '' && !paramLoaded
  const catalogGraphs = usePending(['catalog', 'graphs'], (c) => c.catalog.graphs(), unloadedParam)
  const catalogMatch =
    unloadedParam && catalogGraphs.status === 'ready'
      ? catalogGraphs.data.find((g) => g.name === paramGraph || g.id === paramGraph)
      : undefined
  const defaultGraph = (paramLoaded ? paramGraph : graphNames[0]) ?? ''

  const [leftChoice, setLeftChoice] = useState<{ forParam: string; graph: string }>({ forParam: '', graph: '' })
  const [rightChoice, setRightChoice] = useState<{ forParam: string; graph: string }>({ forParam: '', graph: '' })
  const leftPicked = leftChoice.forParam === paramGraph ? leftChoice.graph : ''
  const rightPicked = rightChoice.forParam === paramGraph ? rightChoice.graph : ''
  const leftGraph = graphNames.includes(leftPicked) ? leftPicked : defaultGraph
  const rightGraph = graphNames.includes(rightPicked) ? rightPicked : defaultGraph
  const [leftNoAt, setLeftNoAt] = useState('')
  const [leftYesAt, setLeftYesAt] = useState('')
  const [rightNoAt, setRightNoAt] = useState('')
  const [rightYesAt, setRightYesAt] = useState('')
  const [rightYaml, setRightYaml] = useState('')
  const [liveJudge, setLiveJudge] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState<GraphCompareResult | undefined>()

  async function runCompare() {
    if (busy) return
    if (!leftGraph) {
      setError('Select a baseline graph to compare.')
      return
    }
    const lNo = parseOptionalNumber(leftNoAt)
    const lYes = parseOptionalNumber(leftYesAt)
    const rNo = parseOptionalNumber(rightNoAt)
    const rYes = parseOptionalNumber(rightYesAt)
    if ([lNo, lYes, rNo, rYes].some((v) => v !== undefined && (Number.isNaN(v) || v < 0 || v > 1))) {
      setError('Thresholds must be numbers between 0 and 1.')
      return
    }
    setBusy(true)
    setError('')
    try {
      const res = await client.graphs.compare({
        left_graph: leftGraph,
        ...(lNo !== undefined && { left_no_at: lNo }),
        ...(lYes !== undefined && { left_yes_at: lYes }),
        ...(rightYaml.trim() !== '' ? { right_yaml: rightYaml } : { right_graph: rightGraph }),
        ...(rNo !== undefined && { right_no_at: rNo }),
        ...(rYes !== undefined && { right_yes_at: rYes }),
        limit: 200,
        live_judge: liveJudge,
      })
      setResult(res)
    } catch (err) {
      setError(messageOf(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Compare decision graphs" crumb={CRUMB}>
        <AppLink href={leftGraph ? '/graphs/editor?graph=' + encodeURIComponent(leftGraph) : '/graphs/editor'}>Edit graph</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Replay the newest 200 ledger entries through two graph revisions or threshold pairs on one snapshot. Comparing never opens cases or modifies active graphs.
      </p>

      {graphsView.status === 'loading' && <StatePanel state="loading">Reading loaded decision graphs</StatePanel>}
      {graphsView.status === 'unavailable' && <StatePanel state="empty">{graphsView.why.text}</StatePanel>}
      {graphsView.status === 'error' && (
        <StatePanel state="error" onRetry={() => graphsView.retry()}>
          {graphsView.message}
        </StatePanel>
      )}
      {graphsView.status === 'ready' && graphNames.length === 0 && (
        <StatePanel state="empty">No decision graphs are currently loaded to compare.</StatePanel>
      )}
      {unloadedParam && graphNames.length > 0 && (
        <Notice title="Graph not loaded on this hub" role="status" roomy>
          <p className="m-0">
            {`Graph ${printable(paramGraph)} is not currently loaded on this hub. Defaulted to ${printable(defaultGraph)}. Paste or load its catalog YAML into Candidate YAML to replay it against a loaded baseline.`}
          </p>
          <div className="flex flex-wrap items-center gap-[12px]">
            {catalogMatch && (
              <Button variant="outline" size={28} onClick={() => setRightYaml(catalogMatch.yaml)}>
                Load catalog YAML as candidate
              </Button>
            )}
            <AppLink href="/graphs/catalog">Open graph catalog</AppLink>
          </div>
        </Notice>
      )}

      {graphsView.status === 'ready' && graphNames.length > 0 && (
      <Panel as="section" aria-label="Comparison setup" className="flex flex-col gap-[16px] p-[20px]">
        <div className="grid grid-cols-1 gap-[16px] md:grid-cols-2">
          <div className="flex flex-col gap-[12px]">
            <h2 className="m-0 text-subtitle">Baseline (left)</h2>
            <Field label="Baseline graph" htmlFor="cmp-left-graph">
              <Select id="cmp-left-graph" value={leftGraph} onChange={(e) => setLeftChoice({ forParam: paramGraph, graph: e.target.value })}>
                {graphNames.map((n) => <option key={n} value={n}>{printable(n)}</option>)}
              </Select>
            </Field>
            <div className="grid grid-cols-2 gap-[12px]">
              <Field label="Override no_at" htmlFor="cmp-left-no">
                <TextInput id="cmp-left-no" value={leftNoAt} placeholder="0.15" onChange={(e) => setLeftNoAt(e.target.value)} />
              </Field>
              <Field label="Override yes_at" htmlFor="cmp-left-yes">
                <TextInput id="cmp-left-yes" value={leftYesAt} placeholder="0.85" onChange={(e) => setLeftYesAt(e.target.value)} />
              </Field>
            </div>
          </div>

          <div className="flex flex-col gap-[12px]">
            <h2 className="m-0 text-subtitle">Candidate (right)</h2>
            <Field label="Candidate graph" htmlFor="cmp-right-graph">
              <Select id="cmp-right-graph" value={rightGraph} onChange={(e) => setRightChoice({ forParam: paramGraph, graph: e.target.value })}>
                {graphNames.map((n) => <option key={n} value={n}>{printable(n)}</option>)}
              </Select>
            </Field>
            <div className="grid grid-cols-2 gap-[12px]">
              <Field label="Override no_at" htmlFor="cmp-right-no">
                <TextInput id="cmp-right-no" value={rightNoAt} placeholder="0.20" onChange={(e) => setRightNoAt(e.target.value)} />
              </Field>
              <Field label="Override yes_at" htmlFor="cmp-right-yes">
                <TextInput id="cmp-right-yes" value={rightYesAt} placeholder="0.90" onChange={(e) => setRightYesAt(e.target.value)} />
              </Field>
            </div>
          </div>
        </div>

        <Field label="Optional candidate YAML (overrides right graph selection when filled)" htmlFor="cmp-right-yaml">
          <TextArea id="cmp-right-yaml" rows={4} className="font-mono text-code-sm" value={rightYaml} onChange={(e) => setRightYaml(e.target.value)} />
        </Field>

        <div className="flex flex-wrap items-center justify-between gap-[12px]">
          <label className="inline-flex items-center gap-[8px] text-[13px] text-ink-muted">
            <input type="checkbox" checked={liveJudge} onChange={(e) => setLiveJudge(e.target.checked)} />
            Allow live judge calls when no recorded probability exists (subject to daily budget cap)
          </label>
          <Button variant="primary" aria-disabled={busy ? true : undefined} onClick={() => void runCompare()}>
            {busy ? 'Comparing…' : 'Compare replay'}
          </Button>
        </div>
        {error && <Notice title="Comparison failed" role="alert">{error}</Notice>}
      </Panel>
      )}

      {result && (
        <>
          <Notice title={result.changed_count > 0 ? 'Outcomes changed' : 'Identical outcomes'} role="status">
            {`${String(result.changed_count)} of ${String(result.sampled)} sampled entries changed outcome between baseline and candidate.`}
          </Notice>
          <div className="flex flex-wrap gap-[16px]">
            <ReplaySummary label="Baseline" side={result.left} />
            <ReplaySummary label="Candidate" side={result.right} />
          </div>
          {result.diffs.length > 0 && (
            <Panel as="section" aria-label="Changed entries" className="flex flex-col gap-[12px] p-[20px]">
              <h2 className="m-0 text-subtitle">Diverging entries</h2>
              <div className="overflow-x-auto">
                <table className="w-full border-collapse text-left text-[13px]">
                  <thead>
                    <tr className="border-b border-border text-label text-ink-muted uppercase">
                      <th className="py-[8px] pr-[12px]">Time</th>
                      <th className="py-[8px] pr-[12px]">Binary</th>
                      <th className="py-[8px] pr-[12px]">Baseline</th>
                      <th className="py-[8px] pr-[12px]">Candidate</th>
                      <th className="py-[8px]">Entry</th>
                    </tr>
                  </thead>
                  <tbody>
                    {result.diffs.map((d) => (
                      <tr key={d.entry_id} className="border-b border-border">
                        <td className="py-[8px] pr-[12px] font-mono text-code-sm text-ink-muted">{dayMinute(d.at)}</td>
                        <td className="py-[8px] pr-[12px] font-mono text-code-sm">{printable(d.binary)}</td>
                        <td className="py-[8px] pr-[12px]"><Tag tone="info">{printable(d.left_outcome)}</Tag></td>
                        <td className="py-[8px] pr-[12px]"><Tag tone="warning">{printable(d.right_outcome)}</Tag></td>
                        <td className="py-[8px]"><AppLink href={'/events?entry=' + encodeURIComponent(d.entry_id)}>Inspect</AppLink></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </Panel>
          )}
        </>
      )}
    </>
  )
}
