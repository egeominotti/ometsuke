import { useId, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import type { GraphTopology } from '@/api/pending/graphs'
import { useHelpSelection } from '../assistant/helpSelection'
import { AppLink } from '@/components/AppLink'
import { graphLayout, NODE_HEIGHT, NODE_WIDTH } from '@/domain/graphLayout'
import { printable } from '@/domain/ids'
import './diagram.css'

type Node = GraphTopology['nodes'][number]
type Edge = GraphTopology['edges'][number]
const KIND: Record<Node['kind'], string> = {
  read: 'Event evidence', judged: 'Judgment', investigated: 'AI investigation', check: 'Rule check', action: 'Proposed action', close: 'Close',
}
const ANSWER = { yes: 'Yes', no: 'No', uncertain: 'Uncertain' }

function StepDetails({ node, graph, choose }: { node: Node; graph: GraphTopology; choose: (id: string) => void }) {
  const exits = graph.edges.filter((edge) => edge.from === node.id)
  const targets = new Map(graph.nodes.map((n) => [n.id, n]))
  return <section aria-label="Step details" className="diagram-inspector">
    <p className="m-0 text-label text-ink-muted uppercase">{KIND[node.kind]}</p>
    <h3 className="m-0 text-subtitle">{printable(node.label)}</h3>
    {node.kind === 'judged' && graph.judge && <p className="m-0 text-caption text-ink-muted">
      {'Pinned judge · ' + printable(graph.judge.name) + ' ' + printable(graph.judge.version)}
    </p>}
    {node.kind === 'action' && <p className="m-0">This proposal requires operator review.</p>}
    {node.rule && (node.kind === 'judged' || node.kind === 'investigated'
      ? <p className="m-0">{printable(node.rule)}</p>
      : <details key={node.id}><summary>View technical rule</summary><p className="diagram-rule">{printable(node.rule)}</p></details>)}
    {exits.length > 0 && <ul className="diagram-exits" aria-label="Possible outcomes">
      {exits.map((edge) => <li key={edge.answer}>
        <button type="button" onClick={() => choose(edge.to)}>
          <strong>{ANSWER[edge.answer]}</strong>
          <span aria-hidden="true"> → </span>{printable(targets.get(edge.to)?.label ?? edge.to)}
        </button>
        {edge.label && <span className="text-caption text-ink-muted">{printable(edge.label)}</span>}
      </li>)}
    </ul>}
    <div><AppLink href={'/assist?' + new URLSearchParams({ section: 'graphs', graph_name: graph.name, graph_step: node.id }).toString()}>Explain this step</AppLink></div>
  </section>
}

function isRecorded(edge: Edge, graph: GraphTopology) {
  return graph.recorded?.edges.some((hop) => hop.from === edge.from && hop.to === edge.to && hop.answer === edge.answer) === true
}

export function DecisionDiagram({ graph }: { graph: GraphTopology }) {
  const [params] = useSearchParams()
  const stepParam = params.get('step')
  const [manual, setManual] = useState<{ forParam: string | null; id: string }>()
  const fromParam = graph.nodes.find((node) => node.id === stepParam)?.id
  const selected = (manual && manual.forParam === stepParam ? manual.id : undefined) ?? fromParam ?? graph.start
  const choose = (id: string) => setManual({ forParam: stepParam, id })
  useHelpSelection({ graph_name: graph.name, graph_step: selected })
  const layout = useMemo(() => graphLayout(graph), [graph])
  const arrow = useId()
  const canvas = useRef<HTMLDivElement>(null)
  const buttons = useRef(new Map<string, HTMLButtonElement>())
  useLayoutEffect(() => {
    const panel = canvas.current
    const at = layout?.positions.get(selected)
    if (panel && at && layout && panel.clientWidth < layout.width) {
      panel.scrollLeft = at.x + NODE_WIDTH / 2 - panel.clientWidth / 2
    }
  }, [layout, selected])
  const node = graph.nodes.find((n) => n.id === selected)
  if (!layout || !node) return <p role="status" className="m-0">The installed graph has no complete decision diagram.</p>
  const trace = graph.recorded
  const last = graph.nodes.find((step) => step.id === trace?.nodes.at(-1))
  const outcome = last?.kind === 'action' || last?.kind === 'close'
  return <section className="decision-diagram" aria-label="Decision diagram">
    <div className="diagram-heading">
      <h2 className="m-0 grow text-subtitle">Decision diagram</h2>
      <span className="diagram-legend"><i aria-hidden="true" />Available branch</span>
      {trace && <span className="diagram-legend"><i data-recorded="true" aria-hidden="true" />Recorded path</span>}
    </div>
    <div className="diagram-guide">
      <p>Start at the marked step and follow a labeled arrow. Select any step to inspect its rule and possible outcomes.</p>
      {trace && last && <p className="diagram-outcome"><strong>{outcome ? 'Recorded outcome' : 'Last recorded step'}</strong>
        {' · '}<AppLink href={trace.to}>{'Case ' + printable(trace.case_id)}</AppLink>{' · ' + printable(last.label)}</p>}
      <details><summary>View entry condition</summary><p className="diagram-rule">{printable(graph.enter)}</p></details>
    </div>
    <div ref={canvas} className="diagram-scroll dot-grid" role="region" aria-label="Scrollable decision diagram">
      <svg role="group" aria-label="Decision steps" width={layout.width} height={layout.height} viewBox={`0 0 ${layout.width} ${layout.height}`}>
        <defs>
          {['branch', 'recorded'].map((type) => <marker key={type} id={arrow + type} markerWidth="8" markerHeight="8" refX="6" refY="4" orient="auto" markerUnits="userSpaceOnUse">
            <path d="M0 0L7 4L0 8Z" className={'diagram-arrow ' + type} />
          </marker>)}
        </defs>
        {layout.lines.map(({ edge, path }) => {
          const recorded = isRecorded(edge, graph)
          return <path key={edge.from + ':' + edge.answer} d={path} className="diagram-edge" aria-hidden="true"
            data-recorded={recorded} markerEnd={'url(#' + arrow + (recorded ? 'recorded' : 'branch') + ')'} />
        })}
        {layout.lines.map(({ edge, labelX, labelY }) => <text key={edge.from + ':' + edge.answer} x={labelX} y={labelY}
          className="diagram-edge-label" data-recorded={isRecorded(edge, graph)} aria-hidden="true" textAnchor="middle">{ANSWER[edge.answer]}</text>)}
        {graph.nodes.map((step) => {
          const at = layout.positions.get(step.id)!
          const terminal = step.kind === 'action' || step.kind === 'close'
          return <foreignObject key={step.id} x={at.x} y={at.y} width={NODE_WIDTH} height={NODE_HEIGHT}>
            <button type="button" ref={(el) => { if (el) buttons.current.set(step.id, el); else buttons.current.delete(step.id) }} className="diagram-node" data-recorded={trace?.nodes.includes(step.id) ?? false}
              aria-pressed={selected === step.id} onClick={() => choose(step.id)}>
              <span className="diagram-kind"><i data-terminal={terminal} aria-hidden="true" />{`${step.id === graph.start ? 'Start · ' : step.id === last?.id && outcome ? 'Outcome · ' : ''}${KIND[step.kind]}`}</span>
              <span className="diagram-node-label">{printable(step.label)}</span>
            </button>
          </foreignObject>
        })}
      </svg>
    </div>
    {!trace && <p className="diagram-no-route">No recorded case path is available for this graph revision.</p>}
    <StepDetails graph={graph} node={node} choose={(id) => { choose(id); buttons.current.get(id)?.focus() }} />
  </section>
}
