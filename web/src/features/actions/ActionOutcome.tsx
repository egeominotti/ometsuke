import type { components } from '@/api/generated/schema'
import { Button, ButtonLink } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

type Outcome = components['schemas']['ActionExecuteOutcome']
export type ActionKind = components['schemas']['ActionKind']

export const CONTAINER_HEX = /^[a-f0-9]{12,64}$/iu
export const MAX_PID = 2_147_483_647

export const ACTION_KINDS: { value: ActionKind; label: string }[] = [
  { value: 'freeze-process', label: 'Freeze process (forensic SIGSTOP)' },
  { value: 'kill-process', label: 'Terminate process (SIGKILL)' },
  { value: 'pause-container', label: 'Pause container' },
  { value: 'isolate-container', label: 'Isolate container network' },
]

export function parseActionKind(raw: string | null): ActionKind {
  if (raw === 'freeze-process' || raw === 'pause-container' || raw === 'isolate-container') return raw
  return 'kill-process'
}

export function actionEffect(kind: ActionKind, targetNode: string): string {
  const host = targetNode !== '' ? `on remote node ${printable(targetNode)}` : 'on this host'
  if (kind === 'freeze-process') return `Pauses the target PID ${host} via SIGSTOP without killing it, preserving RAM and /proc state for DFIR inspection.`
  if (kind === 'kill-process') return `Sends SIGKILL to the target PID ${host}. PID 0, PID 1 and Ometsuke itself are refused.`
  if (kind === 'pause-container') return `Suspends all processes inside the target container ${host} via Docker or containerd.`
  return `Disconnects the target container ${host} from attached Docker networks without killing its processes.`
}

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
