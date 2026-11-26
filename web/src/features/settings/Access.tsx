import type { SettingsView } from '@/api/pending/settings'
import { DefinitionList, textRows } from '@/components/DefinitionList'
import { Checkbox } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

/** The access settings and the mandatory outbound screening policy (Settings:69–83). */
export function Access({ access }: { access: SettingsView['access'] }) {
  return (
    <Panel as="section" aria-label="Access and retention" className="flex min-w-0 flex-[1_1_400px] flex-col gap-[14px] p-[20px]">
      <h2 className="m-0 text-subtitle">Access and retention</h2>
      <DefinitionList
        labelWidth={170}
        gap={10}
        rows={textRows(access.rows)}
      />
      <div className="flex items-start gap-[12px] border-t border-border pt-[14px]">
        <Checkbox id="st-redact" disabled checked={access.redact.checked} title="Ometsuke always screens data before sending it to an external service." />
        <label htmlFor="st-redact" className="flex flex-col">
          <span className="font-semibold">{printable(access.redact.label)}</span>
          <span className="text-caption text-ink-muted">{printable(access.redact.note)}</span>
        </label>
      </div>
    </Panel>
  )
}
