import { useQueryClient } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { GraphSaveResult, GraphSource, GraphTopology, GraphValidation } from '@/api/pending/graphs'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { Field, Select, TextArea } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { printable } from '@/domain/ids'
import { DecisionDiagram } from './DecisionDiagram'

const REASON_PROBLEM_ID = 'graph-reason-problem'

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

export function EditorWorkspace({
  initial,
  available,
  onSelectGraph,
  onClearSaved,
  onSaved,
}: {
  initial: GraphSource
  available: string[]
  onSelectGraph: (name: string) => void
  onClearSaved: () => void
  onSaved: (message: string) => void
}) {
  const client = useClient()
  const queryClient = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const [yaml, setYaml] = useState(initial.yaml)
  const [preview, setPreview] = useState<GraphTopology | undefined>(initial.topology)
  const [validation, setValidation] = useState<GraphValidation | undefined>()
  const [valError, setValError] = useState('')
  const [validating, setValidating] = useState(false)
  const validatingRef = useRef(false)
  const [reason, setReason] = useState('')
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const dirty = yaml !== initial.yaml
  const viewerBlocked = auth.authenticated && !auth.canOperate
  const loopbackBlocked = !auth.authenticated && access.data === false
  const readOnly = viewerBlocked || loopbackBlocked
  const seal = useSeal<'reason'>({
    invalidate: [
      ['pending', 'graphs'],
      ['pending', 'audit'],
    ],
  })
  const reasonProblem = seal.problemOf('reason')

  async function validateText(nextYaml: string) {
    if (validating || validatingRef.current) return
    validatingRef.current = true
    setValidating(true)
    setValError('')
    try {
      const res = await client.graphs.validate(nextYaml)
      setValidation(res)
      if (res.valid && res.topology) setPreview(res.topology)
    } catch (err) {
      setValError(messageOf(err))
    } finally {
      validatingRef.current = false
      setValidating(false)
    }
  }

  function save() {
    if (readOnly) return
    onClearSaved()
    let saved: GraphSaveResult | undefined
    seal.run(
      [requireReason(reason, reasonField)],
      async () => {
        const res = await client.graphs.save(initial.name, yaml, reason.trim())
        saved = res
        queryClient.setQueryData<GraphSource>(['pending', 'graphs', 'source', initial.name], (prev) => ({
          ...(prev ?? initial),
          name: res.name,
          revision: res.revision,
          yaml: res.yaml,
          ...(res.topology ? { topology: res.topology } : {}),
        }))
      },
      () => {
        if (saved) {
          onSaved(`Saved ${printable(saved.name)} revision ${String(saved.revision)} and hot-reloaded active evaluators.`)
        }
      },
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
          {validation.problems.map(printable).join(' · ')}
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
          {viewerBlocked && (
            <p className="m-0 text-caption text-ink-muted">
              {`Saving graph revisions requires the operator or admin role (current role: ${printable(auth.identity.role)}).`}
            </p>
          )}
          {loopbackBlocked && (
            <p className="m-0 text-caption text-ink-muted">{`To save graph revisions, use operator access. ${OPEN_THE_LINK}`}</p>
          )}
          <Field label="Reason, kept in the audit log" htmlFor="graph-save-reason">
            <TextArea
              ref={reasonField}
              id="graph-save-reason"
              rows={3}
              value={reason}
              aria-invalid={reasonProblem !== undefined ? true : undefined}
              aria-describedby={reasonProblem !== undefined ? REASON_PROBLEM_ID : undefined}
              onChange={(e) => setReason(e.target.value)}
            />
            {reasonProblem !== undefined && <SealAlert id={REASON_PROBLEM_ID} message={reasonProblem.message} />}
          </Field>
          <Button variant="primary" seal="approved" aria-disabled={seal.busy || readOnly ? true : undefined} onClick={save}>
            Seal and save revision
          </Button>
          <SealStatus busy={seal.busy} failure={seal.problemOf('failure')?.message} />
        </Panel>
      </div>
    </>
  )
}
