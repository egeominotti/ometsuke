import { printable } from './ids'

// Every time is printed in UTC with Date's UTC getters, never Intl, so the output does not depend
// on the machine's locale or zone. A string that is no date comes back as it came, made printable:
// it is the server's text, and could carry a bidirectional control.

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

const two = (n: number): string => String(n).padStart(2, '0')

function parts(iso: string): Date | null {
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? null : date
}

function hms(d: Date): string {
  return `${two(d.getUTCHours())}:${two(d.getUTCMinutes())}:${two(d.getUTCSeconds())}`
}

function day(d: Date): string {
  return `${String(d.getUTCDate())} ${MONTHS[d.getUTCMonth()] ?? ''}`
}

/** `14:02:11.480Z`: always three decimals. */
export function clock(iso: string): string {
  const d = parts(iso)
  return d === null ? printable(iso) : `${hms(d)}.${String(d.getUTCMilliseconds()).padStart(3, '0')}Z`
}

/** `14:02:11Z` */
export function clockSeconds(iso: string): string {
  const d = parts(iso)
  return d === null ? printable(iso) : `${hms(d)}Z`
}

/** `13:47` */
export function clockMinutes(iso: string): string {
  const d = parts(iso)
  return d === null ? printable(iso) : `${two(d.getUTCHours())}:${two(d.getUTCMinutes())}`
}

/** `24 Nov 22:18Z`, or `24 Nov 22:18` when `zone` is false. */
export function dayMinute(iso: string, zone = true): string {
  const d = parts(iso)
  return d === null ? printable(iso) : `${day(d)} ${clockMinutes(iso)}${zone ? 'Z' : ''}`
}

/** `25 Nov 14:02:11Z` */
export function daySecond(iso: string): string {
  const d = parts(iso)
  return d === null ? printable(iso) : `${day(d)} ${hms(d)}Z`
}
