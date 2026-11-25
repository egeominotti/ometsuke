import { existsSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { screens } from './screens.ts'
import { MOCKUPS, boardFile, isLightTwin, nameOf } from './sources.ts'

const onDisk = readdirSync(MOCKUPS).filter((file) => file.endsWith('.dc.html'))
const darkFiles = onDisk.filter((file) => !isLightTwin(file))

describe('the screens of the identity check', () => {
  it('name every dark mockup on disk, each once', () => {
    const named = screens.map((s) => s.mockup)
    expect(new Set(named).size).toBe(named.length)
    expect([...named].sort()).toEqual([...darkFiles].sort())
  })

  it('have a light twin for each mockup, and no light file without its dark one', () => {
    for (const file of darkFiles) expect(existsSync(join(MOCKUPS, boardFile(nameOf(file), 'light'))), file).toBe(true)
    expect(onDisk).toHaveLength(darkFiles.length * 2)
  })

  it('open a page of the interface, never a mockup', () => {
    for (const s of screens) expect(s.path, s.mockup).toMatch(/^\/(?!.*\.dc\.html)/)
  })
})
