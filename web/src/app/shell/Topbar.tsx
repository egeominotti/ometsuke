import type { ReactNode } from 'react'
import { useActiveNode } from '@/api/nodeScope'
import type { Instruments } from '@/api/pending/status'
import { Wordmark } from '@/components/brand/generated/Wordmark'
import { AppLink } from '@/components/AppLink'
import { cx } from '@/components/cx'
import { fillTone, textTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import mark from '@brand/ometsuke-mark.svg'
import { AIHelp } from '@/features/assistant/AIHelp'
import { OperatorMenu } from './OperatorMenu'
import { useInstruments } from './useInstruments'

// Topbar:21-24
const BLOCK = 'flex flex-col justify-center border-l border-border pl-[16px]'
const LABEL = 'text-[10px] leading-[12px] font-semibold tracking-[0.08em] text-ink-muted uppercase'
const VALUE = 'font-mono text-[13px] leading-[18px]'

/** A value in the mono face. No value reads "not available"; while the first answer is on its way it is blank. */
function Value({ loading, value, className }: { loading: boolean; value?: ReactNode; className?: string }) {
  const absent = value === undefined || value === ''
  return (
    <span className={cx(VALUE, 'min-h-[18px]', !absent && className)}>
      {loading ? '' : absent ? <span className="text-ink-muted">not available</span> : value}
    </span>
  )
}

function Instrument({ to, label, tone, children }: { to: string; label: string; tone?: string; children: ReactNode }) {
  return (
    <AppLink href={to} className={cx(BLOCK, 'min-h-[48px] no-underline', tone ?? 'text-ink')}>
      <span className={LABEL}>{label}</span>
      {children}
    </AppLink>
  )
}

function Readings({ instruments, loading, scoped }: { instruments: Instruments; loading: boolean; scoped: boolean }) {
  const { tetragon, lost, enforcing, budget } = instruments
  const suffix = scoped ? ' (hub)' : ''
  return (
    <>
      <Instrument to="/health" label={`Tetragon${suffix}`}>
        <Value
          loading={loading}
          className="flex items-center gap-[6px]"
          value={
            tetragon && (
              <>
                <span className={cx('size-[7px]', fillTone(tetragon.tone))} />
                {tetragon.text}
              </>
            )
          }
        />
      </Instrument>
      <Instrument to="/health" label={`Events lost${suffix}`} tone={lost && textTone(lost.tone)}>
        <Value loading={loading} className="font-medium" value={lost?.text} />
      </Instrument>
      <Instrument to="/policies" label={`Enforcing${suffix}`}>
        <Value loading={loading} value={enforcing} />
      </Instrument>
      <Instrument to="/settings" label={`Judgment budget${suffix}`}>
        <Value loading={loading} value={budget} />
      </Instrument>
    </>
  )
}

/** The top bar (Topbar:16-45): the mark, the host and the instruments of the running system. */
export function Topbar() {
  const { instruments, loading } = useInstruments()
  const activeNode = useActiveNode()
  return (
    <header
      aria-busy={loading}
      className="sticky top-0 z-20 box-border flex min-h-[48px] flex-wrap items-stretch gap-x-[16px] gap-y-0 border-b border-border bg-surface px-[16px] font-sans text-body text-ink"
    >
      <AppLink href="/" className="flex min-h-[48px] items-center gap-[10px] text-ink no-underline">
        <img src={mark} alt="" className="size-[28px]" />
        <Wordmark />
      </AppLink>
      <div className="flex flex-col justify-center border-l border-border pl-[16px]">
        <span className={LABEL}>{activeNode ? 'Remote node' : 'Host'}</span>
        {activeNode ? (
          <AppLink href={`/nodes?node=${encodeURIComponent(activeNode)}`} className={cx(VALUE, 'min-h-[18px] text-live no-underline')}>
            {printable(activeNode)}
          </AppLink>
        ) : (
          <Value loading={loading} value={instruments.host} />
        )}
      </div>
      <div className="grow" />
      <Readings instruments={instruments} loading={loading} scoped={activeNode !== null} />
      <div className="flex items-center gap-[8px] border-l border-border pl-[16px]">
        <AIHelp />
        <OperatorMenu />
      </div>
    </header>
  )
}
