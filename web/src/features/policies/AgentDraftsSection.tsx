import type { components } from '@/api/generated/schema'
import { ButtonLink } from '@/components/Button'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

type Draft = components['schemas']['PolicyDraft']

/** Displays unproven TracingPolicy drafts submitted by MCP agents awaiting operator review. */
export function AgentDraftsSection({ drafts }: { drafts: Draft[] }) {
  if (drafts.length === 0) return null
  return (
    <section aria-label="Agent policy drafts" className="flex flex-col gap-[10px]">
      <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
        <h2 className="m-0 text-subtitle">Agent policy drafts (Unproven)</h2>
        <span className="text-caption text-ink-muted">Unproven drafts submitted via MCP awaiting human review.</span>
      </div>
      <Panel>
        {drafts.map((draft, idx) => (
          <div
            key={draft.name}
            className={cx('flex flex-wrap items-center justify-between gap-[14px] px-[18px] py-[14px]', idx > 0 && 'border-t border-border')}
          >
            <div className="flex min-w-[240px] flex-1 items-start gap-[12px]">
              <PolicyBlock standing="unproven" size={26} strokeWidth={1.2} className="mt-[2px] shrink-0" />
              <div className="flex min-w-0 flex-col gap-[4px]">
                <div className="flex flex-wrap items-center gap-[8px]">
                  <span className="font-mono text-code-sm font-medium text-ink">{printable(draft.name)}</span>
                  <Tag tone="warning">{printable(draft.standing)}</Tag>
                  <Tag tone="live">{printable(draft.mode)}</Tag>
                  <span className="text-caption text-ink-muted">{`Proposed by ${printable(draft.agent_name)} · ${dayMinute(draft.created_at)}`}</span>
                </div>
                <p className="m-0 max-w-[72ch] text-caption text-ink-muted">{printable(draft.reason)}</p>
              </div>
            </div>
            <ButtonLink variant="outline" size={28} href={'/policies/load?draft=' + encodeURIComponent(draft.name)} className="shrink-0">
              Review and seal in watch mode
            </ButtonLink>
          </div>
        ))}
      </Panel>
    </section>
  )
}
