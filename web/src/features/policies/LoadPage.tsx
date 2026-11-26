import { useRef, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { messageOf } from '@/api/hooks/loadable'
import { usePending } from '@/api/hooks/usePending'
import { requireReason, useSeal } from '@/api/hooks/useSeal'
import type { PolicyValidation } from '@/api/pending/policies'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { SealAlert, SealStatus } from '@/components/SealStatus'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { Dialog } from './EnforceDialog'
import { useEscapeTo } from './EnforcePage'
import { policyPath } from './policyWords'

const TITLE = 'Load a policy in watch mode'
const EFFECT = 'In watch mode the kernel only counts what the policy would have done. Nothing is refused or killed.'

export function LoadPage() {
  const [search] = useSearchParams()
  const name = search.get('name')
  useEscapeTo('/policies')
  const kept = usePending(['policies', 'kept', name], (c) => c.policies.policy(name ?? ''), name !== null)
  if (name !== null) {
    if (kept.status === 'ready') return <LoadForm key={name} keptText={kept.data.text} />
    if (kept.status === 'loading') return <StatePanel state="loading">Reading the kept policy</StatePanel>
    return <StatePanel state="error">{kept.status === 'unavailable' ? kept.why.text : kept.message}</StatePanel>
  }
  return <LoadForm key="new" />
}

function LoadForm({ keptText }: { keptText?: string }) {
  const [input, setInput] = useState(keptText ?? '')
  const [reason, setReason] = useState('')
  const [validation, setValidation] = useState<PolicyValidation>()
  const [error, setError] = useState('')
  const request = useRef(0)
  const yamlField = useRef<HTMLTextAreaElement>(null)
  const reasonField = useRef<HTMLTextAreaElement>(null)
  const client = useClient()
  const navigate = useNavigate()
  const seal = useSeal<'yaml' | 'reason'>({ invalidate: [['pending', 'policies'], ['pending', 'audit'], ['instruments']] })
  const reasonProblem = seal.problemOf('reason')
  const yamlProblem = seal.problemOf('yaml')

  async function check() {
    const current = ++request.current
    setValidation(undefined)
    setError('')
    try {
      const answer = await client.policies.validate(input)
      if (current === request.current) setValidation(answer)
    } catch (err) {
      if (current === request.current) setError(messageOf(err))
    }
  }

  function load() {
    let name = ''
    seal.run([
      { kind: 'yaml', ok: validation?.problems.length === 0, message: 'Check this text against the schema first.', field: yamlField },
      requireReason(reason, reasonField),
    ], async () => {
      name = (await client.policies.load(input, reason.trim())).name
    }, () => {
      void navigate(policyPath(name))
    })
  }
  return <Dialog title={TITLE} sentence={EFFECT} watching busy={seal.busy}>
    <Field htmlFor="load-yaml" label="TracingPolicy, as YAML">
      <TextArea id="load-yaml" ref={yamlField} readOnly={keptText !== undefined} className="font-mono" rows={14}
        value={keptText === undefined ? input : printable(input)} aria-invalid={yamlProblem ? true : undefined}
        onChange={(event) => { request.current++; setInput(event.target.value); setValidation(undefined); setError('') }} />
      {yamlProblem && <SealAlert message={yamlProblem.message} />}
    </Field>
    <div><Button variant="outline" onClick={() => void check()}>Check it against the schema</Button></div>
    {error && <SealAlert message={error} />}
    {validation && (validation.problems.length ? <Notice title="The policy has problems">
      <ul>{validation.problems.map((p, i) => <li key={i}>{printable(p.path)}: {printable(p.message)}</li>)}</ul>
    </Notice> : <p role="status" className="m-0">It matches the Tetragon {printable(validation.schemaVersion)} schema.</p>)}
    <Field htmlFor="load-reason" label="Reason, kept in the audit log">
      <TextArea id="load-reason" rows={2} ref={reasonField} value={reason} aria-invalid={reasonProblem ? true : undefined}
        onChange={(event) => setReason(event.target.value)} />
      {reasonProblem && <SealAlert message={reasonProblem.message} />}
    </Field>
    <div className="flex flex-wrap items-center gap-[12px]">
      <Button variant="primary" seal="可" aria-disabled={seal.busy || undefined} onClick={load}>Seal and load</Button>
      <ButtonLink variant="outline" href="/policies" size={36}>Cancel</ButtonLink>
      {validation && <span className="text-caption text-ink-muted">Sealed as {printable(validation.sealedAs)}</span>}
    </div>
    <SealStatus busy={seal.busy} failure={seal.problemOf('failure')?.message} />
  </Dialog>
}
