import { describe, expect, it } from 'vitest'
import { footerWords } from './footerWords'

const SPAN = 'In the last 15 minutes'

describe("the ledger's footer sentence", () => {
  it('counts the rows alone until the window is known', () => {
    expect(footerWords({ shown: 16 })).toBe('16 entries.')
    expect(footerWords({ shown: 1600 })).toBe('1,600 entries.')
  })

  it('counts the rows against the window, as the mockup says it', () => {
    expect(footerWords({ shown: 16, window: { total: 6180, span: SPAN } })).toBe('16 of 6,180 entries in the last 15 minutes.')
    expect(footerWords({ shown: 12, window: { total: 12, span: SPAN } })).toBe('12 of 12 entries in the last 15 minutes.')
  })

  it('never claims more rows of the window than it holds: older rows loaded below it are said apart', () => {
    expect(footerWords({ shown: 140, window: { total: 12, span: SPAN } })).toBe('140 entries shown; 12 in the window.')
  })

  it('names the container the ledger is filtered to', () => {
    expect(footerWords({ shown: 3, container: 'checkout-api' })).toBe('3 entries of container checkout-api.')
    expect(footerWords({ shown: 3, container: 'checkout-api', window: { total: 6180, span: SPAN } })).toBe(
      '3 entries of container checkout-api, of 6,180 entries in the last 15 minutes.',
    )
    expect(footerWords({ shown: 140, container: 'checkout-api', window: { total: 12, span: SPAN } })).toBe(
      '140 entries of container checkout-api shown; 12 in the window.',
    )
  })
})
