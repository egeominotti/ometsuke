import { usePending } from '@/api/hooks/usePending'
import type { HealthStage, HealthView, KernelProbe } from '@/api/pending/health'
import { cx } from '@/components/cx'
import { DefinitionList } from '@/components/DefinitionList'
import { NotAvailable } from '@/components/NotAvailable'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { StatusWord } from '@/components/StatusWord'
import { fillTone, textTone } from '@/components/tone'
import { printable } from '@/domain/ids'

const TITLE = 'Health'

// Every class is written whole so Tailwind finds it (Health:37).
const STAGE_GRID = 'grid grid-cols-[28px_220px_minmax(0,1fr)_150px_110px] gap-x-[16px] gap-y-0'

function Header() {
  return <PageHeader seal={<SectionSeal char="機" size={32} />} title={TITLE} />
}

function Stage({ stage }: { stage: HealthStage }) {
  return (
    <div role="row" className={`${STAGE_GRID} min-h-[52px] items-center border-b border-border px-[20px]`}>
      <Rail role="cell" tone={stage.tone} strong />
      <div role="cell" className="font-semibold">
        {printable(stage.stage)}
      </div>
      <div role="cell" className="text-caption text-ink-muted">
        {printable(stage.what)}
      </div>
      <div role="cell" className="font-mono text-code-sm text-ink-muted">
        {printable(stage.load)}
      </div>
      <div role="cell" className={cx('font-mono text-code font-medium', textTone(stage.tone))}>
        {printable(stage.lost)}
      </div>
    </div>
  )
}

/** Where an event can be lost (Health:32-47): each stage in the order events pass it. */
function Stages({ stages }: { stages: HealthStage[] }) {
  return (
    <section aria-label="Where events can be lost" className="flex min-w-0 flex-col gap-[12px]">
      <h2 className="m-0 text-subtitle">Where an event can be lost on its way here</h2>
      <Panel scroll>
        <div role="table" aria-label="Loss by stage" className="min-w-[820px]">
          {stages.map((stage, index) => (
            <Stage key={`${index}:${stage.stage}`} stage={stage} />
          ))}
        </div>
      </Panel>
    </section>
  )
}

function Probe({ probe }: { probe: KernelProbe }) {
  return (
    <div className="grid grid-cols-[10px_minmax(0,1fr)_auto] items-baseline gap-x-[12px] gap-y-0">
      <span aria-hidden="true" className={cx('size-[7px] self-center', fillTone(probe.tone))} />
      <span className="flex flex-col">
        <span>{printable(probe.name)}</span>
        <span className="text-caption text-ink-muted">{printable(probe.note)}</span>
      </span>
      <StatusWord tone={probe.tone} mark={false}>
        {printable(probe.state)}
      </StatusWord>
    </div>
  )
}

/** What this kernel can do (Health:50-60). */
function Kernel({ kernel }: { kernel: HealthView['kernel'] }) {
  return (
    <Panel as="section" aria-label="Kernel" className="flex min-w-0 flex-[1_1_380px] flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">What this kernel can do</h2>
      <span className="font-mono text-code-sm text-ink-muted">{printable(kernel.line)}</span>
      {kernel.probes.map((probe, index) => (
        <Probe key={`${index}:${probe.name}`} probe={probe} />
      ))}
    </Panel>
  )
}

/** The agent (Health:62-77): what is known of it, and why its socket matters. */
function Agent({ agent }: { agent: HealthView['agent'] }) {
  return (
    <Panel as="section" aria-label="Agent" className="flex min-w-0 flex-[1_1_380px] flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">The agent</h2>
      <DefinitionList
        labelWidth={170}
        rows={agent.rows.map((row) => ({ label: printable(row.label), value: printable(row.value), mono: row.mono }))}
      />
      <Notice title={printable(agent.notice.title)}>
        <div>{printable(agent.notice.text)}</div>
      </Notice>
    </Panel>
  )
}

function Report({ view }: { view: HealthView }) {
  return (
    <>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        <RichText value={view.summary} />
      </p>
      <Stages stages={view.stages} />
      <div className="flex flex-wrap items-start gap-[16px]">
        <Kernel kernel={view.kernel} />
        <Agent agent={view.agent} />
      </div>
    </>
  )
}

/**
 * Health (Health:25-78): where events are lost on their way here, what the kernel can do and how
 * the agent is reached. Everything is drawn as the API sent it, in its order.
 */
export function HealthPage() {
  const view = usePending(['health', 'report'], (c) => c.health.report())
  if (view.status === 'unavailable') return <NotAvailable area="health" seal="機" title={TITLE} />
  if (view.status === 'loading') {
    return (
      <>
        <Header />
        <StatePanel state="loading">Reading the health</StatePanel>
      </>
    )
  }
  if (view.status === 'error') {
    return (
      <>
        <Header />
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      </>
    )
  }
  return (
    <>
      <Header />
      <Report view={view.data} />
    </>
  )
}
