import type { ToneOrMuted } from '../domain/sentence'
import { fillTone } from './tone'

/** The parts of a whole as one bar, 14px tall with 2px between them (Graphs:91-93). */
export function ShareBar({ parts, label }: { parts: { value: number; tone: ToneOrMuted }[]; label: string }) {
  return (
    <div role="img" aria-label={label} className="flex h-[14px] gap-[2px]">
      {parts.map((part, index) => (
        <span key={index} className={fillTone(part.tone)} style={{ flex: `${Math.max(0, part.value)} 1 0` }} />
      ))}
    </div>
  )
}

/** How much of a budget is used: a 8px box with its fill in `live` (Settings:62); a share that is no number fills nothing. */
export function Meter({ percent, label }: { percent: number; label: string }) {
  const used = Number.isFinite(percent) ? Math.min(100, Math.max(0, percent)) : 0
  return (
    <div role="img" aria-label={label} className="box-border h-[8px] border border-border bg-surface-sunken">
      <div data-part="fill" className="h-full bg-live" style={{ width: `${used}%` }} />
    </div>
  )
}
