import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'

import type { components } from '@/api/generated/schema'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { usePending } from '@/api/hooks/usePending'
import { Button } from '@/components/Button'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { categoryTone } from './catalogMeta'

type Pack = components['schemas']['CatalogPack']
type LoadResult = components['schemas']['PolicyPackLoadResult']

export interface CatalogPacksBarProps {
  /** Set of policy metadata.names currently present in the kernel. */
  activeNames: ReadonlySet<string>
  /** Maps catalog policy ID to its TracingPolicy metadata.name. */
  idToName: ReadonlyMap<string, string>
}

/** Curated starter policy packs with single-seal monitor-mode batch loading. */
export function CatalogPacksBar({ activeNames, idToName }: CatalogPacksBarProps) {
  const client = useClient()
  const qc = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const canOperate = access.data === true && auth.canOperate
  const packs = usePending(['catalog', 'packs'], (c) => c.catalog.packs())
  const [selected, setSelected] = useState<Pack | undefined>(undefined)
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState<LoadResult | undefined>(undefined)

  if (packs.status !== 'ready' || packs.data.length === 0) return null

  async function submitPack(event: FormEvent) {
    event.preventDefault()
    if (!selected || !canOperate || busy) return
    const why = reason.trim()
    if (why === '') {
      setError('Enter a reason for the human audit seal before loading this pack.')
      return
    }
    setBusy(true)
    setError('')
    setResult(undefined)
    try {
      const res = await client.catalog.loadPack(selected.id, { reason: why })
      setResult(res)
      setReason('')
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['pending', 'policies'] }),
        qc.invalidateQueries({ queryKey: ['pending', 'audit'] }),
        qc.invalidateQueries({ queryKey: ['instruments'] }),
      ])
    } catch (e) {
      setError(messageOf(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section aria-label="Curated starter policy packs" className="flex flex-col gap-[10px]">
      <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
        <h2 className="m-0 text-subtitle">Starter policy packs</h2>
        <span className="text-caption text-ink-muted">
          Load a curated monitor-first baseline pack under one human seal. Already-active policies are skipped.
        </span>
      </div>
      <div className="grid grid-cols-1 gap-[10px] md:grid-cols-2 xl:grid-cols-3">
        {packs.data.map((pack) => {
          const isOpen = selected?.id === pack.id
          const loadedCount = pack.policy_ids.filter((pid) => activeNames.has(idToName.get(pid) ?? '')).length
          return (
            <Panel
              key={pack.id}
              ticks={isOpen}
              className={cx('flex flex-col justify-between gap-[10px] p-[16px]', isOpen && 'bg-surface-raised')}
            >
              <div className="flex flex-col gap-[6px]">
                <div className="flex flex-wrap items-center justify-between gap-[8px]">
                  <span className="font-semibold text-ink">{printable(pack.title)}</span>
                  <Tag tone={loadedCount === pack.policy_ids.length ? 'success' : categoryTone(pack.category)}>
                    {`${loadedCount}/${pack.policy_ids.length} active`}
                  </Tag>
                </div>
                <p className="m-0 text-caption text-ink-muted">{printable(pack.summary)}</p>
              </div>
              <div className="flex items-center justify-between gap-[8px] border-t border-border pt-[10px]">
                <span className="font-mono text-code-sm text-ink-muted">{`${pack.policy_ids.length} monitor policies`}</span>
                <Button
                  variant="outline"
                  size={28}
                  aria-expanded={isOpen}
                  onClick={() => {
                    setSelected(isOpen ? undefined : pack)
                    setError('')
                    setResult(undefined)
                  }}
                >
                  {isOpen ? 'Close' : 'Seal pack'}
                </Button>
              </div>
            </Panel>
          )
        })}
      </div>

      {selected !== undefined && (
        <Panel ticks as="section" aria-label={`Seal pack ${printable(selected.title)}`} className="flex flex-col gap-[12px] p-[18px]">
          <div className="flex flex-wrap items-center justify-between gap-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <h3 className="m-0 text-subtitle">{`Load pack: ${printable(selected.title)}`}</h3>
              <Tag tone="live">monitor only</Tag>
            </div>
            <span className="font-mono text-code-sm text-ink-muted">{selected.policy_ids.map(printable).join(', ')}</span>
          </div>
          {!canOperate && (
            <p className="m-0 text-caption text-ink-muted">Loading starter policy packs requires operator or admin access.</p>
          )}
          <form onSubmit={(e) => void submitPack(e)} className="flex flex-wrap items-end gap-[10px]">
            <label className="flex min-w-[260px] flex-1 flex-col gap-[4px] text-caption text-ink-muted">
              <span>Seal reason (recorded in the audit log)</span>
              <input
                type="text"
                value={reason}
                disabled={!canOperate || busy}
                onChange={(e) => setReason(e.target.value)}
                placeholder="e.g. Deploy baseline watch pack on production node"
                className="h-[34px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink focus:border-focus focus:outline-none"
              />
            </label>
            <Button type="submit" variant="primary" disabled={!canOperate || busy}>
              {busy ? 'Loading pack…' : 'Seal and load pack in watch mode'}
            </Button>
          </form>
          {error !== '' && (
            <p role="alert" className="m-0 text-caption text-danger">
              {error}
            </p>
          )}
          {result !== undefined && (
            <div role="status" className="flex flex-col gap-[4px] border border-border bg-surface-sunken p-[12px] font-mono text-code-sm">
              <span>{`Loaded (${result.loaded.length}): ${result.loaded.map(printable).join(', ') || 'none'}`}</span>
              {result.skipped.length > 0 && (
                <span className="text-ink-muted">{`Already active (${result.skipped.length}): ${result.skipped.map(printable).join(', ')}`}</span>
              )}
              {result.failed.length > 0 && (
                <span className="text-danger">
                  {`Failed (${result.failed.length}): ${result.failed.map((f) => `${printable(f.policy)} (${printable(f.error)})`).join('; ')}`}
                </span>
              )}
            </div>
          )}
        </Panel>
      )}
    </section>
  )
}
