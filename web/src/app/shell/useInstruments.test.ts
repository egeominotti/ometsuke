import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { INSTRUMENTS_EVERY } from './useInstruments'

describe('the top bar', () => {
  it('asks for the instruments as often as the server samples the loss counters', () => {
    expect(INSTRUMENTS_EVERY).toBe(15_000)
    // The Go side: healths.DefaultInterval, in internal/app/healths/service.go.
    const service = readFileSync(join(__dirname, '../../../../internal/app/healths/service.go'), 'utf8')
    expect(service).toContain('const DefaultInterval = 15 * time.Second')
  })
})
