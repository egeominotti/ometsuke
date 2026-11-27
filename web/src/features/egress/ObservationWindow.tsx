import { useState } from 'react'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import type { View } from './review'

type Fixed = { from: string; until: string }
export type Period = number | Fixed

export function ObservationWindow({ period, preview, apply }: { period: Period; preview: View['preview']; apply: (period: Period) => void }) {
  const [custom, setCustom] = useState(typeof period !== 'number')
  const [start, setStart] = useState(preview.from.slice(0, 16))
  const [end, setEnd] = useState(preview.until.slice(0, 16))
  const from = Date.parse(start + 'Z')
  const until = Date.parse(end + 'Z')
  const valid = until > from && until - from <= 24 * 60 * 60_000
  return <>
    <Field htmlFor="eg-window" label="Observation window" className="min-w-[200px]">
      <Select id="eg-window" value={custom || typeof period !== 'number' ? 'custom' : period} onChange={(event) => {
        const value = event.target.value
        const isCustom = value === 'custom'
        setCustom(isCustom)
        if (isCustom) {
          setStart(preview.from.slice(0, 16))
          setEnd(preview.until.slice(0, 16))
        } else {
          apply(Number(value))
        }
      }}>
        <option value={15}>Last 15 minutes</option><option value={60}>Last hour</option><option value={1440}>Last 24 hours</option>
        <option value="custom">Custom UTC interval</option>
      </Select>
    </Field>
    {custom && <>
      <Field htmlFor="eg-from" label="From (UTC)"><TextInput id="eg-from" type="datetime-local" value={start} onChange={(e) => setStart(e.target.value)} /></Field>
      <Field htmlFor="eg-until" label="Until (UTC)"><TextInput id="eg-until" type="datetime-local" value={end} onChange={(e) => setEnd(e.target.value)} /></Field>
      <Button variant="outline" disabled={!valid} onClick={() => apply({ from: new Date(from).toISOString(), until: new Date(until).toISOString() })}>Apply window</Button>
      {!valid && <span role="status" className="text-warning">Choose a positive interval of up to 24 hours.</span>}
    </>}
  </>
}
