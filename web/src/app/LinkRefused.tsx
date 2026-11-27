import { useSyncExternalStore } from 'react'
import { OPEN_THE_LINK } from '@/api/hooks/loadable'
import { Notice } from '@/components/Notice'
import { TextButton } from '@/components/TextButton'

/** Whether a link this tab was opened with held a token that is not this run's, until dismissed. */
export interface LinkRefusals {
  raise: () => void
  dismiss: () => void
  refused: () => boolean
  subscribe: (listener: () => void) => () => void
}

export function createLinkRefusals(): LinkRefusals {
  let refused = false
  const listeners = new Set<() => void>()
  const set = (value: boolean) => {
    refused = value
    for (const listener of listeners) listener()
  }
  return {
    raise: () => set(true),
    dismiss: () => set(false),
    refused: () => refused,
    subscribe: (listener) => {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
  }
}

/**
 * Says that the link the tab was opened with did not hold this run's token: nothing was kept from it,
 * and the console still holds what it held. No mockup draws it; it is the `Notice` of the design, over
 * the page's corner, and absent until a link is refused.
 */
export function LinkRefused({ refusals }: { refusals: LinkRefusals }) {
  const refused = useSyncExternalStore(refusals.subscribe, refusals.refused)
  if (!refused) return null
  return (
    <Notice role="alert" title="Operator link refused" className="fixed right-[16px] bottom-[16px] z-10 max-w-[420px] border border-border">
      <span>The link this page was opened with does not hold the token of this run of Ometsuke, so the console did not keep it.</span>
      <span>{OPEN_THE_LINK}</span>
      <a href="https://github.com/egeominotti/ometsuke/blob/main/docs/systemd.md#install-and-start" rel="noreferrer">Systemd service guide</a>
      <TextButton className="self-start" onClick={refusals.dismiss}>
        Dismiss
      </TextButton>
    </Notice>
  )
}
