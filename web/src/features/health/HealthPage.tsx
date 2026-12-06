import { AssistLink } from '@/features/assistant/AssistLink'
import { usePending } from '@/api/hooks/usePending'
import type { AgentView, HealthStage, HealthView, KernelProbe } from '@/api/pending/health'
import { cx } from '@/components/cx'
import { DefinitionList, textRows } from '@/components/DefinitionList'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { StatusWord } from '@/components/StatusWord'
import { fillTone, textTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { lostWords } from '@/domain/words'

const TITLE = 'Health'

// Every class is written whole so Tailwind finds it (Health:37).
const STAGE_GRID = 'grid grid-cols-[28px_220px_minmax(0,1fr)_150px_110px] gap-x-[16px] gap-y-0'

function Header() {
  return <PageHeader seal={<SectionSeal icon="settings" size={32} />} title={TITLE}><AssistLink section="health" /></PageHeader>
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
        {lostWords(stage.lost)}
      </div>
    </div>
  )
}

/** Where an event can be lost (Health:32-47): each stage in the order events pass it. */
function Stages({ stages }: { stages: HealthStage[] }) {
  return (
    <section aria-label="Where events can be lost" className="flex min-w-0 flex-col gap-[12px]">
      <h2 className="m-0 text-subtitle">Event loss by collection stage</h2>
      <Panel scroll label="Table of loss by stage">
        <div role="table" aria-label="Loss by stage" className="min-w-[820px]">
          {/* The mockup draws no header; readers of the table still hear what each column holds. */}
          <div role="row" className="sr-only">
            <span role="columnheader">Stage</span>
            <span role="columnheader">What happens there</span>
            <span role="columnheader">Load</span>
            <span role="columnheader">Lost</span>
          </div>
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

/** Kernel capabilities (Health:50-60). */
function Kernel({ kernel }: { kernel: HealthView['kernel'] }) {
  return (
    <Panel as="section" aria-label="Kernel" className="flex min-w-0 flex-[1_1_380px] flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Kernel capabilities</h2>
      <span className="font-mono text-code-sm text-ink-muted">{printable(kernel.line)}</span>
      {kernel.probes.map((probe, index) => (
        <Probe key={`${index}:${probe.name}`} probe={probe} />
      ))}
    </Panel>
  )
}

/** The agent (Health:62-77): what is known of it, and why its socket matters. Before the first connection there is no time to say since when. */
function Agent({ agent }: { agent: AgentView }) {
  const rows = [
    { label: 'Version', value: printable(agent.version), mono: true },
    { label: 'Socket', value: printable(agent.socket), mono: true },
    ...(agent.connectedSince === undefined ? [] : [{ label: 'Connected since', value: daySecond(agent.connectedSince), mono: true }]),
    ...textRows(agent.rows),
  ]
  return (
    <Panel as="section" aria-label="Agent" className="flex min-w-0 flex-[1_1_380px] flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">The agent</h2>
      <DefinitionList labelWidth={170} rows={rows} />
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
  const view = usePending(['health', 'report'], (c) => c.health.report(), true, 15_000)
  return (
    <PageStates view={view} area="health" seal="settings" title={TITLE} header={<Header />} reading="Reading the health">
      {(data) => (
        <>
          <Header />
          <Report view={data} />
        </>
      )}
    </PageStates>
  )
}
