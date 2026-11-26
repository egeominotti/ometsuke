import { type FormEvent, useCallback, useRef, useState } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router'
import { NotAvailableError, ProblemError } from '@/api/client'
import { messageOf } from '@/api/hooks/loadable'
import { useArrival, useNewest } from '@/api/hooks/useNewest'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { AIHelp } from '@/features/assistant/AIHelp'
import { Wordmark } from '@/components/brand/generated/Wordmark'
import { TextInput } from '@/components/Field'
import icon from '@brand/ometsuke-icon.svg'

const SOCKET = 'unix:///var/run/tetragon/tetragon.sock'

const FIRST = [
  'A Linux kernel, 4.19 or later, built with BTF. Tetragon does not start without it.',
  'Tetragon is running on this host, as a service or a container.',
  'The account running Ometsuke may open the socket.',
]

/**
 * Why a connect was refused: the link to open when the console holds no token of this run, the
 * server's sentence with what is wrong (a socket that is missing, or that this account may not
 * open, says what to do), or the heading of an area that is not there.
 */
function refusalOf(error: unknown): string {
  if (error instanceof NotAvailableError) return error.why.heading
  if (error instanceof ProblemError && error.problem.code !== 'forbidden_token' && error.problem.detail) {
    return `${error.problem.title}: ${error.problem.detail}`
  }
  return messageOf(error)
}

/**
 * The socket form (FirstRun:33-40). The page never submits: `connect` is asked instead, and the
 * button is busy until it answers. The field is described by its hint and by a refusal.
 */
function ConnectForm({ onConnected }: { onConnected: () => void }) {
  const client = useClient()
  const [socket, setSocket] = useState(SOCKET)
  const [refusal, setRefusal] = useState<string | undefined>(undefined)
  const [pending, setPending] = useState(false)
  // The state is read one render late; the ref stops a second press within the same moment.
  const connecting = useRef(false)
  const connect = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (connecting.current) return
    connecting.current = true
    setRefusal(undefined)
    setPending(true)
    client.agent
      .connect(socket)
      .then(onConnected)
      .catch((error: unknown) => {
        setRefusal(refusalOf(error))
      })
      .finally(() => {
        connecting.current = false
        setPending(false)
      })
  }
  return (
    <form onSubmit={connect} className="corner-ticks flex flex-col gap-[8px] border border-border bg-surface p-[20px]">
      <label htmlFor="fr-socket" className="text-label text-ink-muted uppercase">
        Tetragon socket
      </label>
      <div className="flex flex-wrap gap-[8px]">
        <TextInput
          id="fr-socket"
          mono
          height={36}
          value={socket}
          onChange={(event) => setSocket(event.target.value)}
          aria-describedby={refusal === undefined ? 'fr-socket-hint' : 'fr-socket-hint fr-socket-refusal'}
          className="flex-[1_1_280px]"
        />
        <button
          type="submit"
          // Busy, the button keeps the focus but does nothing (aria-disabled, not disabled).
          aria-disabled={pending ? true : undefined}
          aria-busy={pending ? true : undefined}
          className="inline-flex h-[36px] cursor-pointer items-center aria-disabled:cursor-wait rounded-sm border-0 bg-accent px-[16px] py-0 text-body font-semibold text-on-accent [font-family:inherit]"
        >
          Connect
        </button>
      </div>
      <span id="fr-socket-hint" className="text-caption text-ink-muted">
        The socket has no sign-in of its own. Whoever can open it can change kernel policy, so Ometsuke stays on this host.
      </span>
      {refusal !== undefined && (
        <p id="fr-socket-refusal" role="alert" className="m-0 text-caption text-warning">
          {refusal}
        </p>
      )}
    </form>
  )
}

/**
 * First run (FirstRun:17-51): no agent is connected and the ledger is empty. Its own header, the
 * inspector, the socket form and what has to be true first. The overview opens as soon as the
 * ledger has an entry: the newest-entry query finds one (the page was opened by its address), or
 * the stream delivers one. An empty answer keeps the page.
 */
export function FirstRunPage() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const guide = params.get('guide') === 'replay'
  const [connected, setConnected] = useState(false)
  const newest = useNewest()
  useArrival(useCallback(() => void navigate('/', { replace: true }), [navigate]))
  if (newest.status === 'ready' && newest.data !== null) return <Navigate to="/" replace />
  return (
    <div className="dot-grid box-border flex min-h-screen flex-col bg-bg font-sans text-body text-ink">
      <header className="sticky top-0 z-20 box-border flex min-h-[48px] flex-wrap items-center gap-x-[16px] gap-y-[4px] border-b border-border bg-surface px-[24px]">
        <Wordmark />
        <div className="grow" />
        <span className="flex items-center gap-[6px] font-mono text-[13px] leading-[18px] text-warning">
          <span className="size-[7px] bg-warning" />
          {connected ? 'waiting for the first event' : 'no agent connected'}
        </span>
        <AIHelp firstRun />
      </header>
      <main id="page" tabIndex={-1} className="mx-auto box-border flex w-full max-w-[1120px] grow flex-wrap items-center gap-[48px] px-[24px] py-[48px]">
        <img src={icon} alt="The Ometsuke inspector standing in front of the moon" className="h-auto w-[380px] max-w-full flex-[0_1_380px]" />
        <div className="flex min-w-0 flex-[1_1_420px] flex-col gap-[24px]">
          <div className="flex flex-col gap-[12px]">
            <h1 className="m-0 font-display text-display text-balance">Connect to Tetragon</h1>
            <p className="m-0 max-w-[56ch] text-[15px] leading-[22px] text-ink-muted">
              Connect to the Tetragon socket on this Linux host to start recording events. You can review them in the ledger as soon as they arrive.
            </p>
          </div>
          <ConnectForm onConnected={() => setConnected(true)} />
          {connected && <p role="status" className="m-0 text-caption text-success">Connected. Overview opens when the first event arrives.</p>}
          {guide ? (
            <section aria-label="Replay guide" className="flex flex-col items-start gap-[10px]">
              <h2 className="m-0 text-subtitle">Try the recorded ledger</h2>
              <p className="m-0">In a terminal on the machine running Ometsuke, start a temporary console with 11 example events.</p>
              <code className="border border-border bg-surface px-[12px] py-[8px] font-mono">ometsuke demo</code>
              <p className="m-0 text-caption text-ink-muted">Open the link it prints. Start with Events, then select a process to see its history. Press Ctrl-C in the terminal to close the demo.</p>
              <AppLink href="/first-run">Back to connection requirements</AppLink>
            </section>
          ) : (
          <div className="flex flex-col gap-[10px]">
            <h2 className="m-0 text-subtitle">Connection requirements</h2>
            {FIRST.map((condition) => (
              <div key={condition} className="flex items-start gap-[12px]">
                <span aria-hidden="true" className="mt-[3px] box-border size-[14px] shrink-0 border-[1.5px] border-solid border-ink-muted" />
                <span>{condition}</span>
              </div>
            ))}
            <p className="m-0 text-caption text-ink-muted">
              {'On a Mac there is no kernel for Tetragon to watch. '}
              <AppLink href="/first-run?guide=replay">Replay a recorded ledger instead</AppLink>
              {', or run both inside a Linux machine.'}
            </p>
          </div>
          )}
        </div>
      </main>
    </div>
  )
}
