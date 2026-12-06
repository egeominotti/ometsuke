import { useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { GraphSource, GraphTopology, GraphValidation } from '@/api/pending/graphs'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, Select, TextArea } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { DecisionDiagram } from './DecisionDiagram'

const CRUMB = { label: 'Decision graphs', to: '/graphs' }

function bumpRevisionYaml(yaml: string): string {
  return yaml.replace(/^(revision:\s*)(\d+)/m, (_, prefix: string, num: string) => `${prefix}${String(Number.parseInt(num, 10) + 1)}`)
}

function appendInvestigatedSnippet(yaml: string): string {
  const id = `ai-check-${String(Math.floor(Date.now() % 1000))}`
  const reviewTarget = /^\s{2}to-a-person:/mu.test(yaml) ? 'to-a-person' : 'review'
  const snippet = [
    `  ${id}:`,
    '    kind: investigated',
    '    ask: Does the AI investigation confirm malicious intent?',
    '    proposition: The process tree exhibits unauthorized staging or exfiltration.',
    '    evidence:',
    '      scope: process-tree',
    '      window: 1m',
    '      max_entries: 20',
    `    yes: ${reviewTarget}`,
    '    no: close',
    `    uncertain: ${reviewTarget}`,
  ].join('\n')
  return yaml.trimEnd() + '\n' + snippet + '\n'
}

function EditorWorkspace({
  initial,
  available,
  onSelectGraph,
  onSaved,
}: {
  initial: GraphSource
  available: string[]
  onSelectGraph: (name: string) => void
  onSaved: (message: string) => void
}) {
  const client = useClient()
  const [yaml, setYaml] = useState(initial.yaml)
  const [preview, setPreview] = useState<GraphTopology | undefined>(initial.topology)
  const [validation, setValidation] = useState<GraphValidation | undefined>()
  const [valError, setValError] = useState('')
  const [validating, setValidating] = useState(false)
  const [reason, setReason] = useState('')
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const dirty = yaml !== initial.yaml
  const seal = useSeal<'reason'>({
    invalidate: [
      ['pending', 'graphs'],
      ['pending', 'audit'],
    ],
  })
  const reasonProblem = seal.problemOf('reason')

  async function validateText(nextYaml: string) {
    setValidating(true)
    setValError('')
    try {
      const res = await client.graphs.validate(nextYaml)
      setValidation(res)
      if (res.valid && res.topology) setPreview(res.topology)
    } catch (err) {
      setValError(messageOf(err))
    } finally {
      setValidating(false)
    }
  }

  function save() {
    onSaved('')
    seal.run(
      [requireReason(reason, reasonField)],
      async () => {
        const res = await client.graphs.save(initial.name, yaml, reason.trim())
        setYaml(res.yaml)
        if (res.topology) setPreview(res.topology)
        onSaved(`Saved ${res.name} revision ${String(res.revision)} and hot-reloaded active evaluators.`)
        setReason('')
      },
      () => undefined,
    )
  }

  return (
    <>
      <Panel as="section" aria-label="Select graph" className="flex flex-wrap items-end gap-[12px] p-[16px]">
        <div className="min-w-[220px] flex-1">
          <Field label="Loaded graph" htmlFor="editor-graph-select">
            <Select id="editor-graph-select" value={initial.name} onChange={(e) => onSelectGraph(e.target.value)}>
              {available.map((n) => (
                <option key={n} value={n}>
                  {printable(n)}
                </option>
              ))}
            </Select>
          </Field>
        </div>
        <Button
          variant="outline"
          onClick={() => {
            const next = bumpRevisionYaml(yaml)
            setYaml(next)
            void validateText(next)
          }}
        >
          Bump revision
        </Button>
        <Button variant="outline" onClick={() => setYaml(appendInvestigatedSnippet(yaml))}>
          + Add investigated step
        </Button>
        <Button variant="outline" aria-disabled={validating ? true : undefined} onClick={() => void validateText(yaml)}>
          {validating ? 'Validating…' : 'Validate & preview'}
        </Button>
        {dirty && (
          <Button
            variant="outline"
            onClick={() => {
              setYaml(initial.yaml)
              setPreview(initial.topology)
              setValidation(undefined)
              setValError('')
            }}
          >
            Revert changes
          </Button>
        )}
      </Panel>
      {dirty && (
        <span role="status" className="font-mono text-caption text-warning">
          Unsaved edits in YAML editor — validate and seal to persist, or revert to restore saved revision.
        </span>
      )}

      {valError && (
        <Notice title="Validation failed" role="alert">
          {valError}
        </Notice>
      )}
      {validation && !validation.valid && (
        <Notice title="Graph validation problems" role="alert">
          {validation.problems.join(' · ')}
        </Notice>
      )}
      {validation?.valid && (
        <Notice title="Graph validated" role="status">
          {`Valid graph ${printable(validation.name)} revision ${String(validation.revision)}. Every step and CEL expression compiled cleanly.`}
        </Notice>
      )}

      {preview && <DecisionDiagram key={`${preview.name}/${String(preview.revision)}/${String(preview.nodes.length)}`} graph={preview} />}

      <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-[minmax(0,2fr)_minmax(300px,1fr)]">
        <Panel as="section" aria-label="Graph YAML source" className="flex flex-col gap-[10px] p-[20px]">
          <Field label="Decision graph YAML" htmlFor="graph-yaml-editor">
            <TextArea
              id="graph-yaml-editor"
              rows={18}
              className="font-mono text-code-sm"
              value={yaml}
              onChange={(e) => setYaml(e.target.value)}
            />
          </Field>
        </Panel>

        <Panel as="section" ticks aria-label="Seal and save revision" className="flex flex-col gap-[14px] p-[20px]">
          <h2 className="m-0 text-subtitle">Seal and save revision</h2>
          <p className="m-0 text-ink-muted">
            Saving writes the validated YAML atomically (0600), records a graph-edit seal in the audit log, and hot-reloads active
            evaluators without enforcing any kernel action.
          </p>
          <Field label="Reason, kept in the audit log" htmlFor="graph-save-reason">
            <TextArea
              ref={reasonField}
              id="graph-save-reason"
              rows={3}
              value={reason}
              aria-invalid={reasonProblem !== undefined ? true : undefined}
              onChange={(e) => setReason(e.target.value)}
            />
            {reasonProblem !== undefined && <SealAlert id="graph-reason-problem" message={reasonProblem.message} />}
          </Field>
          <Button variant="primary" seal="approved" aria-disabled={seal.busy ? true : undefined} onClick={save}>
            Seal and save revision
          </Button>
          <SealStatus busy={seal.busy} failure={seal.problemOf('failure')?.message} />
        </Panel>
      </div>
    </>
  )
}

/** Interactive visual & YAML Decision Graph Editor with human-sealed saves (J-9). */
export function GraphEditorPage() {
  const [params, setParams] = useSearchParams()
  const [savedNote, setSavedNote] = useState('')
  const graphsView = usePending(['graphs', 'view', undefined], (c) => c.graphs.view())
  const available = graphsView.status === 'ready' ? graphsView.data.graphs.map((g) => g.name) : []
  const graphName = params.get('graph') ?? available[0] ?? ''
  const source = usePending(['graphs', 'source', graphName], (c) => c.graphs.source(graphName), graphName !== '')

  return (
    <>
      <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Graph editor" crumb={CRUMB}>
        <AppLink href={graphName ? '/graphs/compare?graph=' + encodeURIComponent(graphName) : '/graphs/compare'}>Compare</AppLink>
        <AppLink href="/graphs/catalog">Catalog</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Edit decision graph steps, expressions, thresholds and AI investigation branches, preview the compiled DAG, and seal a new revision
        to hot-reload evaluators.
      </p>
      {savedNote && (
        <Notice title="Revision saved" role="status">
          {savedNote}
        </Notice>
      )}
      {graphName === '' && graphsView.status === 'loading' && <StatePanel state="loading">Reading loaded graphs</StatePanel>}
      {graphName === '' && graphsView.status === 'unavailable' && <StatePanel state="empty">{graphsView.why.text}</StatePanel>}
      {graphName === '' && graphsView.status === 'error' && (
        <StatePanel state="error" onRetry={() => graphsView.retry()}>
          {graphsView.message}
        </StatePanel>
      )}
      {graphName === '' && graphsView.status === 'ready' && <StatePanel state="empty">No decision graph is loaded.</StatePanel>}
      {graphName !== '' && source.status === 'loading' && <StatePanel state="loading">Reading graph source</StatePanel>}
      {graphName !== '' && source.status === 'error' && (
        <StatePanel state="error" onRetry={() => source.retry()}>
          {source.message}
        </StatePanel>
      )}
      {graphName !== '' && source.status === 'unavailable' && <StatePanel state="empty">{source.why.text}</StatePanel>}
      {graphName !== '' && source.status === 'ready' && (
        <EditorWorkspace
          key={`${source.data.name}@${String(source.data.revision)}`}
          initial={source.data}
          available={available.length > 0 ? available : [source.data.name]}
          onSelectGraph={(name) => {
            setSavedNote('')
            setParams({ graph: name })
          }}
          onSaved={setSavedNote}
        />
      )}
    </>
  )
}
