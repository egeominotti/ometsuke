import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useEffect, useState } from 'react'
import { type SSHDeployJob, fleetAdminApi } from '@/api/fleetAdmin'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea, TextInput } from '@/components/Field'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

export interface SSHDeployFormProps {
  canAdmin: boolean
  initialInstallUrl: string
  allowRemoteActions: boolean
  onError: (msg: string) => void
}

export function SSHDeployForm({ canAdmin, initialInstallUrl, allowRemoteActions, onError }: SSHDeployFormProps) {
  const cache = useQueryClient()
  const auth = useAuthIdentity()
  const [targetsText, setTargetsText] = useState('')
  const [jumpHost, setJumpHost] = useState('')
  const [privateKey, setPrivateKey] = useState('')
  const [installUrl, setInstallUrl] = useState('')
  const [urlTouched, setUrlTouched] = useState(false)
  const [reason, setReason] = useState('')
  const [fourEyesId, setFourEyesId] = useState('')
  const [busy, setBusy] = useState(false)
  const [initialJob, setInitialJob] = useState<SSHDeployJob | null>(null)
  const effectiveInstallUrl = urlTouched ? installUrl : initialInstallUrl
  const needsFourEyes = auth.identity.require_four_eyes === true

  const jobQuery = useQuery({
    queryKey: ['fleet', 'ssh-deploy', initialJob?.id],
    queryFn: ({ signal }) => fleetAdminApi.getSSHDeploy(initialJob?.id ?? '', signal),
    enabled: initialJob !== null,
    initialData: initialJob ?? undefined,
    retry: 2,
    refetchInterval: (q) => (q.state.data?.done || q.state.error ? false : 2000),
  })
  const job = jobQuery.data ?? initialJob

  useEffect(() => {
    if (job?.done) {
      void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
      void cache.invalidateQueries({ queryKey: ['fleet', 'page'] })
    }
  }, [job?.done, cache])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!canAdmin || busy) return
    const targets = targetsText
      .split(/\r?\n/)
      .map((line) => line.trim())
      .filter((line) => line !== '')
    if (targets.length === 0 || !effectiveInstallUrl.trim() || !reason.trim()) {
      onError('Enter at least one SSH host, an install URL (generate one in Tab 1), and an audit seal reason.')
      return
    }
    if (needsFourEyes && fourEyesId.trim() === '') {
      onError('Enter a cosigned Four-Eyes approval ID before starting an SSH rollout.')
      return
    }
    setBusy(true)
    onError('')
    try {
      const started = await fleetAdminApi.startSSHDeploy({
        targets,
        jump_host: jumpHost.trim() || undefined,
        private_key: privateKey.trim() || undefined,
        install_url: effectiveInstallUrl.trim(),
        extra_args: allowRemoteActions ? '--allow-remote-actions' : '',
        reason: reason.trim(),
        four_eyes_approval_id: fourEyesId.trim() || undefined,
      })
      setInitialJob(started)
      setPrivateKey('')
      setFourEyesId('')
    } catch (failure) {
      onError(printable(messageOf(failure)))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={(e) => void submit(e)} className="flex flex-col items-start gap-[12px]">
      <p className="m-0 max-w-[76ch] text-caption text-ink-muted">
        Zero credential persistence: SSH keys live in volatile memory for this rollout only, are written to a 0600 temp
        file zeroed and removed on completion, and never touch SQLite or logs.
      </p>
      <fieldset disabled={!canAdmin || busy} className="m-0 grid w-full max-w-[760px] gap-[12px] border-0 p-0 sm:grid-cols-2">
        <Field htmlFor="ssh-targets" label="Target hosts (one per line: user@host[:port])">
          <TextArea
            id="ssh-targets"
            rows={4}
            className="font-mono text-code-sm"
            value={targetsText}
            onChange={(e) => setTargetsText(e.currentTarget.value)}
            placeholder={'root@10.30.0.141\nubuntu@10.30.0.142:2222'}
            required
          />
        </Field>
        <Field htmlFor="ssh-key" label="Ephemeral private key PEM (optional if ssh-agent active)">
          <TextArea
            id="ssh-key"
            rows={4}
            className="font-mono text-code-sm"
            value={privateKey}
            onChange={(e) => setPrivateKey(e.currentTarget.value)}
            placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
          />
        </Field>
        <Field htmlFor="ssh-jump" label="ProxyJump bastion (optional)">
          <TextInput id="ssh-jump" mono value={jumpHost} onChange={(e) => setJumpHost(e.currentTarget.value)} placeholder="root@bastion.example.com" />
        </Field>
        <Field htmlFor="ssh-url" label="Enrollment install.sh URL">
          <TextInput
            id="ssh-url"
            mono
            value={effectiveInstallUrl}
            onChange={(e) => {
              setUrlTouched(true)
              setInstallUrl(e.currentTarget.value)
            }}
            required
          />
        </Field>
        <div className="sm:col-span-2">
          <Field htmlFor="ssh-reason" label="Operator seal reason (recorded in audit chain)">
            <TextInput
              id="ssh-reason"
              value={reason}
              onChange={(e) => setReason(e.currentTarget.value)}
              placeholder="Onboard production Linux cluster nodes"
              required
            />
          </Field>
        </div>
        {needsFourEyes && (
          <div className="sm:col-span-2">
            <Field htmlFor="ssh-four-eyes" label="Four-Eyes cosigned approval ID (required)">
              <TextInput
                id="ssh-four-eyes"
                mono
                autoComplete="off"
                value={fourEyesId}
                onChange={(e) => setFourEyesId(e.currentTarget.value)}
                placeholder="seal-..."
                required
              />
              <span className="font-mono text-caption text-ink-muted">
                {'Required subject: kind=ssh-deploy · subject=ssh-deploy — '}
                <AppLink href="/governance?tab=four-eyes&kind=ssh-deploy&subject=ssh-deploy">Open Four-Eyes console</AppLink>
              </span>
            </Field>
          </div>
        )}
      </fieldset>
      <Button type="submit" variant="primary" seal="approved" disabled={!canAdmin || busy}>
        {busy ? 'Starting rollout…' : 'Seal and start SSH rollout'}
      </Button>
      {jobQuery.isError && (
        <p role="alert" className="m-0 text-caption text-danger">
          {`SSH rollout poll failed: ${printable(messageOf(jobQuery.error))}`}
        </p>
      )}
      {job && (
        <div className="w-full overflow-x-auto border border-border">
          <table className="w-full border-collapse text-left font-mono text-code-sm">
            <thead>
              <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                <th className="px-[10px] py-[6px]">Target</th>
                <th className="px-[10px] py-[6px]">Status</th>
                <th className="px-[10px] py-[6px]">Detail</th>
              </tr>
            </thead>
            <tbody>
              {job.hosts.map((h, idx) => (
                <tr key={`${h.target}-${String(idx)}`} className="border-b border-border last:border-b-0">
                  <td className="px-[10px] py-[6px]">{printable(h.target)}</td>
                  <td className="px-[10px] py-[6px]">
                    <Tag tone={h.status === 'enrolled' ? 'success' : h.status === 'failed' ? 'danger' : 'live'}>
                      {h.status}
                    </Tag>
                  </td>
                  <td className="px-[10px] py-[6px] text-ink-muted">{printable(h.error || h.output || 'running')}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </form>
  )
}
