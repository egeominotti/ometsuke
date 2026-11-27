import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { components } from '@/api/generated/schema'
import { messageOf } from '@/api/hooks/loadable'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { printable } from '@/domain/ids'

type S = components['schemas']
type Outcome = S['AlertEmailResolution']['resolution']

export function EmailReview({
  id,
  receipt,
  settings,
  showMessageID = true,
}: {
  id: string
  receipt: S['AlertChannelReceipt']
  settings: S['AlertChannelSettings']
  showMessageID?: boolean
}) {
  const client = useClient()
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const [outcome, setOutcome] = useState<'delivered' | 'failed'>()
  const resolution = useMutation({
    mutationFn: (choice: Outcome) =>
      client.alerts.resolveEmail(id, {
        expected_attempts: receipt.attempts,
        expected_revision: settings.revision,
        resolution: choice,
      }),
    onSettled: () => cache.invalidateQueries({ queryKey: ['pending', 'alerts'] }),
  })
  const locked = access.data !== true || access.isError || resolution.isPending
  const canRetry = settings.enabled && receipt.attempt_revision === settings.revision

  return (
    <form
      aria-label="Verify email delivery"
      className="flex w-full min-w-0 max-w-[560px] flex-col items-start gap-[12px]"
      onSubmit={(event) => {
        event.preventDefault()
        if (!locked && outcome) resolution.mutate(outcome)
      }}
    >
      <p className="m-0">Check the relay log for this Message-ID. Automatic retries are paused.</p>
      {showMessageID && <code className="max-w-full font-mono text-code-sm wrap-anywhere">{printable(receipt.message_id ?? '')}</code>}
      <fieldset disabled={locked} className="m-0 flex min-w-0 flex-col gap-[8px] border-0 p-0">
        <legend className="mb-[4px] text-label text-ink-muted uppercase">Relay outcome</legend>
        <label className="flex items-baseline gap-[8px]">
          <input
            className="accent-ink"
            type="radio"
            name="relay-outcome"
            checked={outcome === 'delivered'}
            onChange={() => setOutcome('delivered')}
          />
          The relay accepted this message
        </label>
        <label className="flex items-baseline gap-[8px]">
          <input
            className="accent-ink"
            type="radio"
            name="relay-outcome"
            checked={outcome === 'failed'}
            onChange={() => setOutcome('failed')}
          />
          The relay did not accept this message
        </label>
      </fieldset>
      {!canRetry && <p className="m-0 text-caption text-ink-muted">Sending again requires the original email settings to be active.</p>}
      {resolution.isError && (
        <p role="alert" className="m-0 text-warning">
          {messageOf(resolution.error)}
        </p>
      )}
      <div className="flex flex-wrap gap-[8px]">
        <Button type="submit" variant="outline" disabled={locked || !outcome}>
          {outcome === 'failed' ? 'Record non-delivery' : outcome === 'delivered' ? 'Record delivery' : 'Record relay outcome'}
        </Button>
        {outcome === 'failed' && canRetry && (
          <Button type="button" variant="outline" disabled={locked} onClick={() => resolution.mutate('retry')}>
            Queue email again
          </Button>
        )}
      </div>
    </form>
  )
}
