import type { components } from '@/api/generated/schema'
import { Button, ButtonLink } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

type Outcome = components['schemas']['ActionExecuteOutcome']

export function ActionOutcome({
  outcome,
  targetNode,
  backTo,
  onReset,
}: {
  outcome: Outcome
  targetNode: string
  backTo: string
  onReset: () => void
}) {
  const pidMatch = outcome.kind === 'freeze-process' && /^\d+$/.test(outcome.target) ? outcome.target : undefined
  const memHref = pidMatch
    ? `/memory/${encodeURIComponent(pidMatch)}${targetNode ? `?node=${encodeURIComponent(targetNode)}` : ''}`
    : undefined

  return (
    <Panel className="flex flex-col items-start gap-[10px] p-[16px]">
      <div className="flex flex-wrap items-center gap-[10px]">
        <Tag tone={outcome.success ? 'success' : 'danger'}>{outcome.success ? 'Executed' : 'Failed'}</Tag>
        <span className="font-mono text-code-sm">{printable(outcome.kind)}</span>
        <span className="font-mono text-code-sm text-ink-muted">{printable(outcome.target)}</span>
      </div>
      <p className="m-0">{printable(outcome.detail)}</p>
      <span className="font-mono text-code-sm text-ink-muted">{daySecond(outcome.executed_at)}</span>
      <div className="flex flex-wrap gap-[8px]">
        {outcome.success && memHref && (
          <ButtonLink variant="primary" href={memHref}>
            Inspect frozen PID in Memory Forensics
          </ButtonLink>
        )}
        <ButtonLink variant={outcome.success && memHref ? 'outline' : 'primary'} href="/audit">
          Open audit log
        </ButtonLink>
        <Button variant="outline" onClick={onReset}>
          Execute another action
        </Button>
        <ButtonLink variant="outline" href={backTo}>
          Return
        </ButtonLink>
      </div>
    </Panel>
  )
}
