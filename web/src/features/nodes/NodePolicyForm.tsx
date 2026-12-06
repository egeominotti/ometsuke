import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import type { components } from '@/api/generated/schema'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { usePending } from '@/api/hooks/usePending'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

type S = components['schemas']

export interface NodePolicyFormProps {
  selectedNodeId?: string
}

export function NodePolicyForm({ selectedNodeId }: NodePolicyFormProps) {
  const client = useClient()
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const catalog = usePending(['catalog', 'policies'], (c) => c.catalog.policies())

  const [target, setTarget] = useState<string>(selectedNodeId ?? 'all')
  const [name, setName] = useState('')
  const [mode, setMode] = useState<S['FleetPolicyMode']>('monitor')
  const [yaml, setYaml] = useState('')
  const [reason, setReason] = useState('')
  const [fourEyesId, setFourEyesId] = useState('')
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState('')
  const [error, setError] = useState('')

  const allowed = access.data === true && auth.canAdmin
  const locked = !allowed || busy
  const needsFourEyes = mode === 'enforce' && auth.identity.require_four_eyes === true

  function pickTemplate(id: string) {
    if (catalog.status !== 'ready') return
    const item = catalog.data.find((p) => p.id === id)
    if (!item) return
    setName(item.name)
    setYaml(item.yaml)
    setMode('monitor')
    setFeedback('')
    setError('')
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (locked) return
    if (!name.trim() || !yaml.trim() || !reason.trim()) {
      setError('Enter the policy name, YAML definition and reason for the audit seal.')
      return
    }
    if (needsFourEyes && !fourEyesId.trim()) {
      setError('Enter a cosigned Four-Eyes approval ID before assigning an enforce policy.')
      return
    }
    setBusy(true)
    setFeedback('')
    setError('')
    try {
      const saved = await client.fleet.assignPolicy(target, {
        name: name.trim(),
        yaml,
        mode,
        reason: reason.trim(),
        ...(mode === 'enforce' && fourEyesId.trim() !== '' ? { four_eyes_approval_id: fourEyesId.trim() } : {}),
      })
      setFeedback(
        `Assigned ${printable(saved.name)} (${saved.mode}, revision ${String(saved.revision)}) to ${saved.node_id === '' ? 'all nodes' : printable(saved.node_id)}.`,
      )
      setReason('')
      setFourEyesId('')
      void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
      void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
    } catch (failure) {
      setError(printable(messageOf(failure)))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Panel as="section" aria-label="Assign fleet policy" className="flex flex-col items-start gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Assign fleet policy</h2>
      <p className="m-0 max-w-[72ch] text-ink-muted">
        Node agents reconcile desired policies from the hub. New assignments default to watch mode and record your seal.
      </p>
      {auth.authenticated && !auth.canAdmin && (
        <p className="m-0 text-ink-muted">Assigning fleet policies requires the admin role (current role: {auth.identity.role}).</p>
      )}
      {!auth.authenticated && access.data === false && (
        <p className="m-0 text-ink-muted">To assign fleet policies, use operator access. {OPEN_THE_LINK}</p>
      )}
      <form onSubmit={(e) => void submit(e)} className="flex w-full max-w-[640px] flex-col items-start gap-[12px]">
        <fieldset disabled={locked} className="m-0 flex w-full min-w-0 flex-col gap-[12px] border-0 p-0">
          <div className="grid gap-[12px] sm:grid-cols-2">
            <Field htmlFor="fleet-target" label="Target">
              <Select id="fleet-target" value={target} onChange={(e) => setTarget(e.currentTarget.value)}>
                <option value="all">All nodes</option>
                {selectedNodeId && <option value={selectedNodeId}>{printable(selectedNodeId)}</option>}
              </Select>
            </Field>
            <Field htmlFor="fleet-template" label="Catalog template (optional)">
              <Select id="fleet-template" defaultValue="" onChange={(e) => pickTemplate(e.currentTarget.value)}>
                <option value="">Custom YAML</option>
                {catalog.status === 'ready' &&
                  catalog.data.map((item) => (
                    <option key={item.id} value={item.id}>
                      {printable(item.title)} ({printable(item.name)})
                    </option>
                  ))}
              </Select>
            </Field>
          </div>
          <div className="grid gap-[12px] sm:grid-cols-2">
            <Field htmlFor="fleet-policy-name" label="Policy name">
              <TextInput
                id="fleet-policy-name"
                mono
                value={name}
                onChange={(e) => setName(e.currentTarget.value)}
                placeholder="ometsuke-credential-theft"
                required
              />
            </Field>
            <Field htmlFor="fleet-policy-mode" label="Mode">
              <Select id="fleet-policy-mode" value={mode} onChange={(e) => setMode(e.currentTarget.value as S['FleetPolicyMode'])}>
                <option value="monitor">Watch (monitor)</option>
                <option value="enforce">Enforce</option>
              </Select>
            </Field>
          </div>
          <Field htmlFor="fleet-policy-yaml" label="TracingPolicy YAML">
            <TextArea
              id="fleet-policy-yaml"
              rows={6}
              className="font-mono text-code-sm"
              value={yaml}
              onChange={(e) => setYaml(e.currentTarget.value)}
              required
            />
          </Field>
          <Field htmlFor="fleet-policy-reason" label="Reason, kept in the audit seal">
            <TextInput
              id="fleet-policy-reason"
              value={reason}
              onChange={(e) => setReason(e.currentTarget.value)}
              placeholder="Baseline credential file observation across cluster"
              required
            />
          </Field>
          {mode === 'enforce' && (
            <Field
              htmlFor="fleet-policy-four-eyes"
              label={needsFourEyes ? 'Four-Eyes cosigned approval ID (required)' : 'Four-Eyes cosigned approval ID (optional)'}
            >
              <TextInput
                id="fleet-policy-four-eyes"
                mono
                autoComplete="off"
                value={fourEyesId}
                onChange={(e) => setFourEyesId(e.currentTarget.value)}
                placeholder="seal-..."
                required={needsFourEyes}
              />
              <span className="font-mono text-caption text-ink-muted">
                {`Required subject: kind=policy-enforce · subject=${printable(name.trim() || '<policy>')} · node=${target === 'all' ? '(all)' : printable(target)} — `}
                <AppLink
                  href={`/governance?${new URLSearchParams({
                    tab: 'four-eyes',
                    kind: 'policy-enforce',
                    ...(name.trim() !== '' ? { subject: name.trim() } : {}),
                    ...(target !== 'all' ? { node: target } : {}),
                  }).toString()}`}
                >
                  Open Four-Eyes console
                </AppLink>
              </span>
            </Field>
          )}
        </fieldset>
        <Button type="submit" variant={allowed ? 'primary' : 'outline'} seal="approved" disabled={locked}>
          Seal and assign policy
        </Button>
      </form>
      {busy && <span role="status">Saving policy assignment…</span>}
      {feedback && <span role="status">{feedback}</span>}
      {error && (
        <p role="alert" className="m-0 text-danger">
          {error}
        </p>
      )}
    </Panel>
  )
}
