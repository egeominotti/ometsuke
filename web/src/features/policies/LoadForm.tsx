import { useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { PolicyValidation } from '@/api/pending/policies'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { STUDIO_TEMPLATES, lintTracingPolicyYAML } from '@/domain/policyLints'
import { Dialog } from './EnforceDialog'
import { policyPath } from './policyWords'

const TITLE = 'Load a policy in watch mode'
const EFFECT = 'In watch mode the kernel only counts what the policy would have done. Nothing is refused or killed.'
const YAML_PROBLEM_ID = 'load-yaml-problem'
const REASON_PROBLEM_ID = 'load-reason-problem'

function printableYaml(text: string) {
  return text
    .split(/\r?\n/)
    .map((line) => printable(line))
    .join('\n')
}

export interface GuidedDraft {
  text: string
  validation?: PolicyValidation
  error?: string
}

export function LoadForm({
  keptText,
  copy,
  guided,
  initialText,
  onSettings,
}: {
  keptText?: string
  copy?: { name: string; text: string }
  guided?: GuidedDraft
  initialText?: string
  onSettings?: () => void
}) {
  const [input, setInput] = useState(guided?.text ?? keptText ?? initialText ?? printableYaml(copy?.text ?? ''))
  const [reason, setReason] = useState('')
  const [validation, setValidation] = useState<PolicyValidation | undefined>(guided?.validation)
  const [checking, setChecking] = useState(false)
  const [error, setError] = useState(guided?.error ?? '')
  const request = useRef(0)
  const yamlField = useRef<HTMLTextAreaElement>(null)
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const client = useClient()
  const navigate = useNavigate()
  const seal = useSeal<'yaml' | 'reason'>({ invalidate: [['pending', 'policies'], ['pending', 'audit'], ['instruments']] })
  const reasonProblem = seal.problemOf('reason')
  const yamlProblem = seal.problemOf('yaml')
  const editable = keptText === undefined && guided === undefined
  const lints = useMemo(() => (editable ? lintTracingPolicyYAML(input) : []), [editable, input])

  async function check() {
    const current = ++request.current
    setValidation(undefined)
    setError('')
    setChecking(true)
    try {
      const answer = await client.policies.validate(input)
      if (current === request.current) {
        const needsName = copy !== undefined && answer.name === copy.name && answer.problems.length === 0
        setValidation(
          needsName ? { ...answer, problems: [{ path: 'metadata.name', message: 'Give the copy a different policy name.' }] } : answer,
        )
      }
    } catch (err) {
      if (current === request.current) setError(messageOf(err))
    } finally {
      if (current === request.current) setChecking(false)
    }
  }

  function load() {
    let name = ''
    seal.run(
      [
        { kind: 'yaml', ok: validation?.problems.length === 0, message: 'Check this text against the schema first.', field: yamlField },
        requireReason(reason, reasonField),
      ],
      async () => {
        name = (await client.policies.load(input, reason.trim())).name
      },
      () => {
        void navigate(policyPath(name))
      },
    )
  }
  return (
    <Dialog title={TITLE} sentence={EFFECT} watching busy={seal.busy}>
      {guided && (
        <div>
          <Button variant="outline" onClick={onSettings} disabled={seal.busy}>
            Change settings
          </Button>
        </div>
      )}
      {editable && (
        <div className="flex flex-wrap items-center gap-[6px]">
          <span className="text-label uppercase text-ink-muted">Policy Studio snippets:</span>
          {STUDIO_TEMPLATES.map((tpl) => (
            <Button
              key={tpl.id}
              variant="outline"
              size={28}
              disabled={seal.busy}
              onClick={() => {
                request.current++
                setInput(tpl.yaml)
                setValidation(undefined)
                setError('')
              }}
            >
              {tpl.label}
            </Button>
          ))}
        </div>
      )}
      <Field htmlFor="load-yaml" label="TracingPolicy, as YAML">
        <TextArea
          id="load-yaml"
          ref={yamlField}
          readOnly={keptText !== undefined || guided !== undefined}
          className="font-mono"
          rows={14}
          value={keptText === undefined ? input : printableYaml(input)}
          aria-invalid={yamlProblem ? true : undefined}
          aria-describedby={yamlProblem ? YAML_PROBLEM_ID : undefined}
          onChange={(event) => {
            request.current++
            setInput(event.target.value)
            setValidation(undefined)
            setError('')
          }}
        />
        {yamlProblem && <SealAlert id={YAML_PROBLEM_ID} message={yamlProblem.message} />}
      </Field>
      {lints.length > 0 && (
        <div className="flex flex-col gap-[4px] border border-border bg-surface-sunken p-[10px]">
          <span className="text-label uppercase text-ink-muted">Live eBPF / Tetragon v1.8.0 safety lints</span>
          {lints.map((l, idx) => (
            <div key={idx} className="flex flex-wrap items-center gap-[6px] font-mono text-code-sm">
              <Tag tone={l.severity === 'error' ? 'danger' : 'warning'}>{l.line ? `L${String(l.line)} ${l.rule}` : l.rule}</Tag>
              <span className="text-ink">{l.message}</span>
            </div>
          ))}
        </div>
      )}
      <div>
        <Button variant="outline" disabled={checking || seal.busy} onClick={() => void check()}>
          {checking ? 'Validating…' : 'Check it against the schema'}
        </Button>
      </div>
      {error && <SealAlert message={error} />}
      {validation &&
        (validation.problems.length ? (
          <Notice title="The policy has problems">
            <ul>
              {validation.problems.map((p, i) => (
                <li key={i}>
                  {printable(p.path)}: {printable(p.message)}
                </li>
              ))}
            </ul>
          </Notice>
        ) : (
          <p role="status" className="m-0">
            It matches the Tetragon {printable(validation.schemaVersion)} schema.
          </p>
        ))}
      <Field htmlFor="load-reason" label="Reason, kept in the audit log">
        <TextArea
          id="load-reason"
          rows={2}
          ref={reasonField}
          value={reason}
          aria-invalid={reasonProblem ? true : undefined}
          aria-describedby={reasonProblem ? REASON_PROBLEM_ID : undefined}
          onChange={(event) => setReason(event.target.value)}
        />
        {reasonProblem && <SealAlert id={REASON_PROBLEM_ID} message={reasonProblem.message} />}
      </Field>
      <div className="flex flex-wrap items-center gap-[12px]">
        <Button variant="primary" seal="approved" aria-disabled={seal.busy || undefined} onClick={load}>
          Seal and load
        </Button>
        <ButtonLink variant="outline" href="/policies" size={36}>
          Cancel
        </ButtonLink>
        {validation && <span className="text-caption text-ink-muted">Sealed as {printable(validation.sealedAs)}</span>}
      </div>
      <SealStatus busy={seal.busy} failure={seal.problemOf('failure')?.message} />
    </Dialog>
  )
}
