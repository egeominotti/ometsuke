import { type ReactNode, useEffect } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { NotAvailable } from '@/components/NotAvailable'
import { PageHeader } from '@/components/PageHeader'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { BoundProposal } from './BoundProposal'
import { RefusedSwitch, SealedSwitch } from './EnforceDialog'
import { policyPath } from './policyWords'

const ENFORCE_TITLE = 'Confirm enforcement'
const WATCH_TITLE = 'Return to watching'

/**
 * Goes back on Escape, unless something on the page (a menu) took the key first. While a seal is on
 * its way this only leaves the page; the seal is not taken back, and the status line says so.
 */
export function useEscapeTo(to: string) {
  const navigate = useNavigate()
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing) return
      event.preventDefault()
      void navigate(to)
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [navigate, to])
}

/** The states of the page before the switch can be drawn, at the dialog's width. */
function Frame({ children }: { children: ReactNode }) {
  return <div className="flex w-full max-w-[680px] flex-col gap-[16px]">{children}</div>
}

/**
 * Confirm enforcement (ConfirmEnforce:23-74): the one place a policy is switched to enforce. It
 * says what will change and asks for a person's seal, when the API says the policy may be
 * switched. Escape and the dialog's link go back to the policy: "Keep watching", or "Back to the
 * policy" while a seal is on its way and when the API refuses the switch. `name` comes from the address.
 */
export function EnforcePage({ name, watching = false }: { name: string; watching?: boolean }) {
  const [params] = useSearchParams()
  const revisions = params.getAll('protection_revision')
  const back = revisions.length ? '/protection' : policyPath(name)
  useEscapeTo(back)
  if (revisions.length) {
    const revision = revisions.length === 1 && !watching ? revisions[0] ?? '' : ''
    return <BoundProposal key={JSON.stringify([name, revision])} name={name} revision={revision} />
  }
  return <ManualEnforcement name={name} watching={watching} back={back} />
}

function ManualEnforcement({ name, watching, back }: { name: string; watching: boolean; back: string }) {
  const view = usePending(['policies', 'enforce', name], (c) => c.policies.enforcePreview(name))
  if (view.status === 'ready') {
    // The API decides whether the policy may be switched now; without its yes there is nothing to seal.
    return (watching ? view.data.canWatch : view.data.canEnforce) ? (
      <SealedSwitch key={view.data.name} view={view.data} back={back} watching={watching} />
    ) : (
      <RefusedSwitch view={view.data} back={back} watching={watching} />
    )
  }
  const title = watching ? WATCH_TITLE : ENFORCE_TITLE
  return (
    <Frame>
      {view.status === 'unavailable' ? (
        <NotAvailable area="policies" why={view.why} seal="enforce" title={title} />
      ) : (
        <>
          <PageHeader title={title} crumb={{ label: printable(name), to: back }} />
          {view.status === 'loading' ? (
            <StatePanel state="loading">Reading what the switch will change</StatePanel>
          ) : (
            <StatePanel state="error" onRetry={() => view.retry()}>
              {view.message}
            </StatePanel>
          )}
        </>
      )}
    </Frame>
  )
}
