import { useState } from 'react'
import { useNavigate } from 'react-router'

import { messageOf } from '@/api/hooks/loadable'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { DefinitionList } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Tag } from '@/components/Tag'
import { canCopy, useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { type CatalogPolicy, categoryLabel, categoryTone, parsePolicyMeta } from './catalogMeta'

export interface CatalogInspectorProps {
  policy: CatalogPolicy | undefined
  /** Live standing of this policy in Tetragon if currently loaded (e.g. 'watching', 'enforcing'). */
  liveStanding?: string
}

/** Sticky corner-ticked policy dossier showing parsed hooks, live kernel status, fail-closed allowlist tuner and YAML. */
export function CatalogInspector({ policy, liveStanding }: CatalogInspectorProps) {
  const client = useClient()
  const navigate = useNavigate()
  const { said, copy } = useCopy()
  const [binaryInput, setBinaryInput] = useState('')
  const [tuned, setTuned] = useState<{ forId: string; yaml: string; note: string } | undefined>(undefined)
  const [tuneBusy, setTuneBusy] = useState(false)
  const [tuneError, setTuneError] = useState('')

  if (policy === undefined) {
    return (
      <Panel as="aside" aria-label="Selected policy details" className="p-[20px]">
        <p className="m-0 text-caption text-ink-muted">Select a policy template from the list to inspect its kernel hooks and YAML.</p>
      </Panel>
    )
  }

  const activeYaml = tuned && tuned.forId === policy.id ? tuned.yaml : policy.yaml
  const activeNote = tuned && tuned.forId === policy.id ? tuned.note : ''
  const meta = parsePolicyMeta(activeYaml)
  const blockStand = liveStanding === 'enforcing' ? 'enforcing' : 'watching'
  const rows = [
    { label: 'Policy name', value: printable(policy.name), mono: true },
    { label: 'Category', value: categoryLabel(policy.category) },
    { label: 'Kernel status', value: liveStanding ? `Active (${printable(liveStanding)})` : 'Not loaded (unproven)' },
    { label: 'Kernel hooks', value: meta.hooks.length > 0 ? meta.hooks.map(printable).join(', ') : 'TracingPolicy', mono: true },
    { label: 'Hook kind', value: meta.isSyscall ? 'Syscall kprobe (syscall: true)' : 'Kernel function kprobe (syscall: false)' },
    ...(meta.targets.length > 0
      ? [{ label: 'Matched targets', value: meta.targets.slice(0, 6).map(printable).join(', ') + (meta.targets.length > 6 ? ` (+${meta.targets.length - 6} more)` : ''), mono: true }]
      : []),
  ]

  async function addAllowlist() {
    if (!policy) return
    const bin = binaryInput.trim()
    if (bin === '') {
      setTuneError('Enter an absolute binary path, such as /usr/sbin/sshd.')
      return
    }
    setTuneBusy(true)
    setTuneError('')
    try {
      const res = await client.catalog.allowlistDraft({ yaml: activeYaml, binary: bin })
      setTuned({ forId: policy.id, yaml: res.yaml, note: res.note })
      setBinaryInput('')
    } catch (e) {
      setTuneError(messageOf(e))
    } finally {
      setTuneBusy(false)
    }
  }

  return (
    <Panel as="aside" ticks aria-label={`Inspecting ${printable(policy.title)}`} className="flex min-w-0 flex-col gap-[14px] p-[20px] lg:sticky lg:top-[20px]">
      <div className="flex items-start gap-[14px]">
        <PolicyBlock standing={blockStand} size={44} strokeWidth={1} className="shrink-0" />
        <div className="flex min-w-0 flex-col gap-[6px]">
          <h2 className="m-0 text-subtitle">{printable(policy.title)}</h2>
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone={categoryTone(policy.category)}>{categoryLabel(policy.category)}</Tag>
            <Tag tone="live">{printable(policy.mode)}</Tag>
            {liveStanding !== undefined && (
              <Tag tone={liveStanding === 'enforcing' ? 'success' : 'live'} filled={liveStanding === 'enforcing'}>
                {`active · ${printable(liveStanding)}`}
              </Tag>
            )}
          </div>
        </div>
      </div>

      <p className="m-0 text-[14px] leading-[21px] text-ink-muted">{printable(policy.summary)}</p>

      <DefinitionList labelWidth={112} rows={rows} />

      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <span className="text-label text-ink-muted uppercase">False-positive allowlist (fail-closed)</span>
        <div className="flex items-center gap-[8px]">
          <input
            type="text"
            value={binaryInput}
            onChange={(e) => setBinaryInput(e.target.value)}
            placeholder="/usr/sbin/sshd"
            aria-label="Allowlist benign binary path"
            className="h-[30px] min-w-0 flex-1 rounded-[3px] border border-border-strong bg-surface-sunken px-[8px] font-mono text-code-sm text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
          />
          <Button variant="outline" size={28} disabled={tuneBusy} onClick={() => void addAllowlist()}>
            {tuneBusy ? 'Updating...' : 'Allowlist binary'}
          </Button>
        </div>
        {tuneError !== '' && (
          <p role="alert" className="m-0 text-caption text-danger">
            {tuneError}
          </p>
        )}
        {activeNote !== '' && (
          <div className="flex items-center justify-between gap-[8px] text-caption text-success">
            <span>{printable(activeNote)}</span>
            <Button variant="outline" size={28} onClick={() => setTuned(undefined)}>
              Revert
            </Button>
          </div>
        )}
      </div>

      <div className="flex flex-col gap-[8px]">
        <div className="flex items-center justify-between gap-[8px]">
          <span className="text-label text-ink-muted uppercase">TracingPolicy YAML</span>
          {canCopy() && (
            <Button variant="outline" size={28} onClick={() => copy(activeYaml)}>
              {said === '' ? 'Copy YAML' : said}
            </Button>
          )}
        </div>
        <Panel scroll label="TracingPolicy YAML preview" className="max-h-[260px] overflow-y-auto bg-surface-sunken p-[12px]">
          <pre className="m-0 font-mono text-code-sm leading-[18px] text-ink">{activeYaml}</pre>
        </Panel>
      </div>

      <div className="flex flex-wrap items-center gap-[10px] border-t border-border pt-[14px]">
        {tuned && tuned.forId === policy.id ? (
          <Button variant="primary" onClick={() => void navigate('/policies/load', { state: { tunedYaml: activeYaml } })}>
            Review tuned YAML in watch mode
          </Button>
        ) : (
          <ButtonLink variant="primary" href={'/policies/load?catalog=' + encodeURIComponent(policy.id)}>
            Review and load in watch mode
          </ButtonLink>
        )}
        <span className="text-caption text-ink-muted">Requires schema check and human seal.</span>
      </div>
    </Panel>
  )
}
