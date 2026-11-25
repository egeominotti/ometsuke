import { describe, expect, it } from 'vitest'
import { gridMove } from './gridKeys'

describe('gridMove', () => {
  it('moves by a row, to the first and to the last, and stays inside the rows', () => {
    expect(gridMove('ArrowDown')?.(2, 9)).toBe(3)
    expect(gridMove('ArrowDown')?.(9, 9)).toBe(9)
    expect(gridMove('ArrowUp')?.(0, 9)).toBe(0)
    expect(gridMove('Home')?.(5, 9)).toBe(0)
    expect(gridMove('End')?.(5, 9)).toBe(9)
  })

  it('moves nothing for any other key, an inherited name included', () => {
    for (const key of ['a', 'Enter', 'constructor', 'toString', '__proto__']) expect(gridMove(key)).toBeUndefined()
  })
})
