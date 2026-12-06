import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { type CreateTokenResponse, fleetAdminApi } from '@/api/fleetAdmin'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { SSHDeployForm } from './SSHDeployForm'

export interface AddNodePanelProps {
  onClose: () => void
}

export function AddNodePanel({ onClose }: AddNodePanelProps) {
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const canAdmin = access.data === true && auth.canAdmin

  const [tab, setTab] = useState<'install' | 'ssh'>('install')
  const [label, setLabel] = useState('production-linux-fleet')
  const [cluster, setCluster] = useState('prod')
  const [maxUses, setMaxUses] = useState('0')
  const [ttlHours, setTtlHours] = useState('24')
  const [hubUrl, setHubUrl] = useState('')
  const [allowActions, setAllowActions] = useState(false)
  const [insecureHttp, setInsecureHttp] = useState(false)
  const [created, setCreated] = useState<CreateTokenResponse | null>(null)
  const [confirmRevokeId, setConfirmRevokeId] = useState<number | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const copyCmd = useCopy()
  const copyUrl = useCopy()
  const copyTok = useCopy()

  const tokensQuery = useQuery({
    queryKey: ['fleet', 'tokens'],
    queryFn: ({ signal }) => fleetAdminApi.listTokens(signal),
    retry: false,
  })

  async function generateToken(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!canAdmin || busy) return
    setBusy(true)
    setError('')
    try {
      const res = await fleetAdminApi.createToken({
        label: label.trim() || 'fleet-enrollment',
        cluster: cluster.trim(),
        max_uses: Number.parseInt(maxUses, 10) || 0,
        ttl_hours: Number.parseInt(ttlHours, 10) || 24,
        hub_url: hubUrl.trim() || undefined,
        allow_remote_actions: allowActions,
        insecure_allow_http: insecureHttp || undefined,
      })
      setCreated(res)
      void cache.invalidateQueries({ queryKey: ['fleet', 'tokens'] })
    } catch (failure) {
      setError(printable(messageOf(failure)))
    } finally {
      setBusy(false)
    }
  }

  async function revokeToken(id: number) {
    setError('')
    try {
      await fleetAdminApi.revokeToken(id)
      setConfirmRevokeId(null)
      void cache.invalidateQueries({ queryKey: ['fleet', 'tokens'] })
    } catch (failure) {
      setError(printable(messageOf(failure)))
    }
  }

  const tokens = tokensQuery.data?.tokens ?? []
  const sshAllowed = tokensQuery.data?.ssh_deploy_allowed ?? false

  return (
    <Panel as="section" ticks aria-label="Add remote node" className="flex flex-col gap-[14px] p-[20px]">
      <div className="flex flex-wrap items-start justify-between gap-[12px]">
        <div className="flex flex-col gap-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <h2 className="m-0 text-subtitle">Post-Quantum Zero-Trust onboarding</h2>
            <Tag tone="live">TLS 1.3 X25519MLKEM768</Tag>
            <Tag tone="success">ML-DSA-65 + Ed25519</Tag>
            <Tag tone="info">HPKE X-Wing</Tag>
          </div>
          <p className="m-0 max-w-[78ch] text-caption text-ink-muted">
            Enroll 1 or 1,000+ Linux servers with zero inbound ports on managed hosts. Agents establish an outbound
            Post-Quantum reverse RPC tunnel and rotate keys automatically every 12 hours.
          </p>
        </div>
        <Button variant="outline" size={28} onClick={onClose}>
          Close
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-[8px] border-b border-border pb-[10px]">
        <Button variant={tab === 'install' ? 'primary' : 'outline'} size={28} onClick={() => setTab('install')}>
          1-click install command
        </Button>
        <Button
          variant={tab === 'ssh' ? 'primary' : 'outline'}
          size={28}
          disabled={!sshAllowed}
          onClick={() => setTab('ssh')}
        >
          Ephemeral SSH push
        </Button>
        {!tokensQuery.isPending && !sshAllowed && (
          <span className="text-caption text-ink-muted">SSH push disabled on hub (-allow-ssh-deploy=false).</span>
        )}
      </div>

      {!canAdmin && (
        <p className="m-0 text-caption text-ink-muted">
          Creating enrollment tokens or launching SSH rollouts requires admin operator access.
        </p>
      )}

      <div className={tab === 'install' ? 'flex flex-col gap-[14px]' : 'hidden'}>
          <form onSubmit={(e) => void generateToken(e)} className="flex flex-col items-start gap-[12px]">
            <fieldset disabled={!canAdmin || busy} className="m-0 grid w-full max-w-[760px] gap-[12px] border-0 p-0 sm:grid-cols-3">
              <Field htmlFor="pq-tok-label" label="Token label">
                <TextInput id="pq-tok-label" value={label} onChange={(e) => setLabel(e.currentTarget.value)} required />
              </Field>
              <Field htmlFor="pq-tok-cluster" label="Cluster">
                <TextInput id="pq-tok-cluster" mono value={cluster} onChange={(e) => setCluster(e.currentTarget.value)} placeholder="prod-eu" />
              </Field>
              <Field htmlFor="pq-tok-hub" label="Hub public URL (optional)">
                <TextInput
                  id="pq-tok-hub"
                  mono
                  value={hubUrl}
                  onChange={(e) => setHubUrl(e.currentTarget.value)}
                  placeholder={tokensQuery.data?.hub_public_url || 'https://hub.internal:7070'}
                />
              </Field>
              <Field htmlFor="pq-tok-uses" label="Max enrolled nodes">
                <Select id="pq-tok-uses" value={maxUses} onChange={(e) => setMaxUses(e.currentTarget.value)}>
                  <option value="0">Unlimited (0, until TTL/revoke)</option>
                  <option value="1">Single node (1)</option>
                  <option value="10">Batch (10)</option>
                  <option value="100">Fleet (100)</option>
                </Select>
              </Field>
              <Field htmlFor="pq-tok-ttl" label="Token expiry">
                <Select id="pq-tok-ttl" value={ttlHours} onChange={(e) => setTtlHours(e.currentTarget.value)}>
                  <option value="1">1 hour</option>
                  <option value="24">24 hours</option>
                  <option value="168">7 days</option>
                  <option value="720">30 days</option>
                </Select>
              </Field>
              <div className="flex flex-col justify-end gap-[6px] pb-[4px]">
                <label className="flex cursor-pointer items-center gap-[8px] text-caption text-ink">
                  <input type="checkbox" checked={allowActions} onChange={(e) => setAllowActions(e.currentTarget.checked)} />
                  Allow sealed remote actions (opt-in)
                </label>
                <label className="flex cursor-pointer items-center gap-[8px] text-caption text-ink-muted">
                  <input type="checkbox" checked={insecureHttp} onChange={(e) => setInsecureHttp(e.currentTarget.checked)} />
                  Allow insecure HTTP hub (lab only)
                </label>
              </div>
            </fieldset>
            <Button type="submit" variant="primary" disabled={!canAdmin || busy}>
              {busy ? 'Minting token…' : 'Generate install command'}
            </Button>
          </form>

          {created && (
            <div className="flex flex-col gap-[8px] border border-live bg-surface-sunken p-[12px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <span className="text-label uppercase text-live">Run on any Linux host (Debian, Ubuntu, RHEL, Rocky)</span>
                <div className="flex flex-wrap gap-[6px]">
                  <Button variant="outline" size={28} onClick={() => copyCmd.copy(created.install_command)}>
                    {copyCmd.said || 'Copy command'}
                  </Button>
                  <Button variant="outline" size={28} onClick={() => copyUrl.copy(created.install_url)}>
                    {copyUrl.said || 'Copy install URL'}
                  </Button>
                  <Button variant="outline" size={28} onClick={() => copyTok.copy(created.token)}>
                    {copyTok.said || 'Copy raw token'}
                  </Button>
                </div>
              </div>
              <code className="overflow-x-auto font-mono text-code-sm text-ink">{created.install_command}</code>
              <span className="text-caption text-ink-muted">
                The raw token is shown once and persisted on the hub only as a SHA3-256 digest. Installer configures
                non-disruptive setfacl access to Tetragon without restarting running workloads.
              </span>
            </div>
          )}

          {tokensQuery.isPending && <span className="text-caption text-ink-muted">Loading enrollment tokens…</span>}
          {tokensQuery.isError && (
            <span role="alert" className="text-caption text-danger">
              {`Failed to load enrollment tokens: ${printable(messageOf(tokensQuery.error))}`}
            </span>
          )}

          {tokens.length > 0 && (
            <div className="overflow-x-auto border border-border">
              <table className="w-full border-collapse text-left font-mono text-code-sm">
                <thead>
                  <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                    <th className="px-[10px] py-[6px]">Label</th>
                    <th className="px-[10px] py-[6px]">Cluster</th>
                    <th className="px-[10px] py-[6px]">Uses</th>
                    <th className="px-[10px] py-[6px]">Expires</th>
                    <th className="px-[10px] py-[6px]">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {tokens.map((tok) => (
                    <tr key={tok.id} className="border-b border-border last:border-b-0">
                      <td className="px-[10px] py-[6px] text-ink">{printable(tok.label)}</td>
                      <td className="px-[10px] py-[6px] text-ink-muted">{tok.cluster ? printable(tok.cluster) : 'any'}</td>
                      <td className="px-[10px] py-[6px]">
                        {tok.max_uses === 0 ? `${String(tok.uses_count)} / ∞` : `${String(tok.uses_count)} / ${String(tok.max_uses)}`}
                      </td>
                      <td className="px-[10px] py-[6px] text-ink-muted">{daySecond(tok.expires_at)}</td>
                      <td className="px-[10px] py-[6px]">
                        {tok.revoked_at ? (
                          <Tag tone="danger">revoked</Tag>
                        ) : confirmRevokeId === tok.id ? (
                          <div className="flex items-center gap-[6px]">
                            <Button variant="primary" size={28} disabled={!canAdmin} onClick={() => void revokeToken(tok.id)}>
                              Confirm
                            </Button>
                            <Button variant="outline" size={28} onClick={() => setConfirmRevokeId(null)}>
                              Cancel
                            </Button>
                          </div>
                        ) : (
                          <Button variant="outline" size={28} disabled={!canAdmin} onClick={() => setConfirmRevokeId(tok.id)}>
                            Revoke
                          </Button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
      </div>

      <div className={tab === 'ssh' ? '' : 'hidden'}>
        <SSHDeployForm
          canAdmin={canAdmin}
          initialInstallUrl={created?.install_url ?? ''}
          allowRemoteActions={allowActions}
          onError={setError}
        />
      </div>

      {error && (
        <p role="alert" className="m-0 text-danger">
          {printable(error)}
        </p>
      )}
    </Panel>
  )
}
