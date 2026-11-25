import { describe, expect, it } from 'vitest'
import { clock, clockMinutes, clockSeconds, dayMinute, daySecond } from './time'

describe('time', () => {
  it('prints the clock with three decimals in UTC', () => {
    expect(clock('2026-11-25T14:02:11.48Z')).toBe('14:02:11.480Z')
    expect(clock('2026-11-25T14:02:11Z')).toBe('14:02:11.000Z')
    expect(clock('2026-11-25T15:02:11.482+01:00')).toBe('14:02:11.482Z')
  })

  it('prints seconds and minutes', () => {
    expect(clockSeconds('2026-11-25T14:02:11.482Z')).toBe('14:02:11Z')
    expect(clockMinutes('2026-11-25T13:47:30Z')).toBe('13:47')
  })

  it('prints the day with the minute or the second', () => {
    expect(dayMinute('2026-11-24T22:18:05Z')).toBe('24 Nov 22:18Z')
    expect(dayMinute('2026-11-24T22:18:05Z', false)).toBe('24 Nov 22:18')
    expect(daySecond('2026-11-25T14:02:11Z')).toBe('25 Nov 14:02:11Z')
  })

  it('does not depend on the local zone: a late hour keeps its day', () => {
    expect(dayMinute('2026-12-31T23:59:59Z')).toBe('31 Dec 23:59Z')
    expect(daySecond('2027-01-01T00:00:00Z')).toBe('1 Jan 00:00:00Z')
  })

  it('returns a string that is no date unchanged', () => {
    for (const f of [clock, clockSeconds, clockMinutes, dayMinute, daySecond]) {
      expect(f('not a date')).toBe('not a date')
      expect(f('')).toBe('')
    }
  })

  it('names the controls of a string that is no date instead of obeying them', () => {
    for (const f of [clock, clockSeconds, clockMinutes, dayMinute, daySecond]) {
      expect(f('14:02‮Z\n')).toBe('14:02⟨U+202E⟩Z\\n')
    }
  })
})
