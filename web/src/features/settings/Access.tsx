import type { SettingsView } from '@/api/pending/settings'
import { DefinitionList } from '@/components/DefinitionList'
import { Checkbox } from '@/components/Field'
import { useNotYet } from '@/components/NotYet'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

/**
 * Access and keeping (Settings:69-83): where Ometsuke listens, what needs a seal, how long things
 * are kept, and whether secrets are redacted. The checkbox keeps the value in force: changing it
 * says it is not available yet.
 */
export function Access({ access }: { access: SettingsView['access'] }) {
  const notYet = useNotYet()
  return (
    <Panel as="section" aria-label="Access and retention" className="flex min-w-0 flex-[1_1_400px] flex-col gap-[14px] p-[20px]">
      <h2 className="m-0 text-subtitle">Access and keeping</h2>
      <DefinitionList
        labelWidth={170}
        gap={10}
        rows={access.rows.map((row) => ({ label: printable(row.label), value: printable(row.value), mono: row.mono }))}
      />
      <div className="flex items-start gap-[12px] border-t border-border pt-[14px]">
        <Checkbox id="st-redact" aria-readonly="true" checked={access.redact.checked} onChange={notYet} />
        <label htmlFor="st-redact" className="flex flex-col">
          <span className="font-semibold">{printable(access.redact.label)}</span>
          <span className="text-caption text-ink-muted">{printable(access.redact.note)}</span>
        </label>
      </div>
    </Panel>
  )
}
