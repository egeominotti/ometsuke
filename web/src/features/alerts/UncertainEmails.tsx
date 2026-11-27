import { useState } from 'react'
import type { components } from '@/api/generated/schema'
import { usePending } from '@/api/hooks/usePending'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { EmailReview } from './EmailReview'

export function UncertainEmails({ settings }: { settings: components['schemas']['AlertChannelSettings'] }) {
  const [open, setOpen] = useState(false)
  const [cursors, setCursors] = useState<string[]>([])
  const [selected, setSelected] = useState<string>()
  const after = cursors.at(-1)
  const page = usePending(['alerts', 'uncertain-email', after], (client) => client.alerts.uncertainEmails(after), open, 5_000)
  const next = page.status === 'ready' ? page.data.next : undefined
  function navigate(stack: string[]) {
    setSelected(undefined)
    setCursors(stack)
  }

  return (
    <Panel as="section" aria-label="Uncertain email deliveries" className="flex flex-col items-start gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Uncertain email deliveries</h2>
      <Button variant="outline" aria-expanded={open} onClick={() => setOpen(!open)}>
        {open ? 'Hide uncertain emails' : 'Review uncertain emails'}
      </Button>
      {open && (
        <>
          {page.status === 'loading' && <StatePanel state="loading">Reading email receipts</StatePanel>}
          {page.status === 'error' && (
            <StatePanel state="error" onRetry={() => page.retry()}>
              {page.message}
            </StatePanel>
          )}
          {page.status === 'unavailable' && <StatePanel state="empty">{page.why.text}</StatePanel>}
          {page.status === 'ready' && (
            <>
              {page.failure && (
                <StatePanel state="error" onRetry={() => page.failure?.retry()}>
                  {page.failure.message}
                </StatePanel>
              )}
              {page.data.emails.length === 0 && <p className="m-0">All receipts on this page have been resolved.</p>}
              {page.data.emails.length > 0 && (
                <ul className="m-0 flex w-full min-w-0 list-none flex-col gap-[12px] p-0">
                  {page.data.emails.map(({ id, observed_at, receipt }) => (
                    <li key={id} className="flex min-w-0 flex-col items-start gap-[8px] border-b border-border-subtle pb-[12px]">
                      <time dateTime={observed_at} className="font-mono text-code-sm">
                        {daySecond(observed_at)}
                      </time>
                      <code className="max-w-full font-mono text-code-sm wrap-anywhere">{printable(receipt.message_id ?? id)}</code>
                      <Button
                        variant="outline"
                        aria-expanded={selected === id}
                        onClick={() => setSelected(selected === id ? undefined : id)}
                      >
                        {selected === id ? 'Hide relay verification' : 'Verify relay outcome'}
                      </Button>
                      {selected === id && (
                        <EmailReview
                          key={receipt.attempts + '/' + settings.revision}
                          id={id}
                          receipt={receipt}
                          settings={settings}
                          showMessageID={false}
                        />
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </>
          )}
          {(after || next) && (
            <div className="flex flex-wrap gap-[8px]">
              <Button variant="outline" disabled={!after} onClick={() => navigate(cursors.slice(0, -1))}>
                Previous emails
              </Button>
              <Button variant="outline" disabled={!next} onClick={() => next && navigate([...cursors, next])}>
                Next emails
              </Button>
            </div>
          )}
        </>
      )}
    </Panel>
  )
}
