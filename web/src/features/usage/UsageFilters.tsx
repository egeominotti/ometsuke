import type { UsageFilter } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { Field, Select } from '@/components/Field'
import { printable } from '@/domain/ids'
import { protocolName, words } from './usageWords'

const fields = [
  { key: 'protocol', label: 'Provider protocol', all: 'All providers', labelOf: protocolName },
  { key: 'model', label: 'Model', all: 'All models', labelOf: printable },
  { key: 'operation', label: 'Operation', all: 'All operations', labelOf: words },
] as const

export function UsageFilters({ groups, filters, change }: {
  groups: components['schemas']['ModelUsageGroup'][]; filters: UsageFilter; change: (next: UsageFilter) => void
}) {
  return fields.map(({ key, label, all, labelOf }) => {
    const selected = filters[key] ?? ''
    const options = new Set(groups.map((group) => group[key]))
    if (selected) options.add(selected)
    return <Field key={key} label={label} htmlFor={'usage-' + key}>
      <Select id={'usage-' + key} className="max-w-[250px]" value={selected} onChange={(event) => {
        const next = { ...filters }
        if (event.target.value) next[key] = event.target.value
        else delete next[key]
        change(next)
      }}>
        <option value="">{all}</option>
        {Array.from(options).sort().map((value) => <option key={value} value={value}>{labelOf(value)}</option>)}
      </Select>
    </Field>
  })
}
