import { useId } from 'react'
import { Button } from '@/components/Button'
import { Field, TextInput } from '@/components/Field'
import { row } from './review'

export interface DraftRule { id: string; address: string; port: string; expiry: string }

export function RuleEditor({ rules, edit }: { rules: DraftRule[]; edit: (rules: DraftRule[]) => void }) {
  const list = useId()
  function field(rule: DraftRule, property: 'address' | 'port' | 'expiry', value: string) {
    edit(rules.map((r) => r.id === rule.id ? { ...r, [property]: value } : r))
  }
  return <>
    <p className="m-0">Enter a literal IPv4 or IPv6 address and one TCP port per destination. An empty expiry keeps the pair on the allowlist.</p>
    {rules.map((r, i) => {
      const id = list + r.id
      return <fieldset key={r.id} className="m-0 min-w-0 border border-border px-[12px] py-[8px]">
        <legend>Destination {i + 1}</legend>
        <div className={row}>
          <Field htmlFor={id + 'ip'} label="IP address"><TextInput id={id + 'ip'} mono required value={r.address} onChange={(e) => field(r, 'address', e.target.value)} /></Field>
          <Field htmlFor={id + 'port'} label="TCP port"><TextInput id={id + 'port'} type="number" min={1} max={65535} required value={r.port} onChange={(e) => field(r, 'port', e.target.value)} /></Field>
          <Field htmlFor={id + 'expiry'} label="Expires at (UTC, optional)"><TextInput id={id + 'expiry'} type="datetime-local" step="any" value={r.expiry} onChange={(e) => field(r, 'expiry', e.target.value)} /></Field>
          <Button variant="outline" aria-label={'Remove destination ' + String(i + 1)} onClick={() => edit(rules.filter((item) => item.id !== r.id))}>Remove</Button>
        </div>
      </fieldset>
    })}
    <div><Button variant="outline" onClick={() => edit([...rules, { id: crypto.randomUUID(), address: '', port: '', expiry: '' }])}>Add destination</Button></div>
  </>
}
