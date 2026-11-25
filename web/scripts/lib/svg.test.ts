import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { iconComponent, iconIndex, wordmarkComponent } from './svg.ts'

const brand = join(import.meta.dirname, '../../../brand')
const iconFiles = readdirSync(join(brand, 'icons')).filter((f) => f.endsWith('.svg'))
const read = (path: string): string => readFileSync(join(brand, path), 'utf8')

const wrap = (inner: string, attributes = ''): string =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"${attributes}>${inner}</svg>`

describe('iconComponent', () => {
  it('names the component and keeps the path', () => {
    const icon = iconComponent('incomplete', read('icons/incomplete.svg'))
    expect(icon.name).toBe('IncompleteIcon')
    expect(icon.source).toContain('export function IncompleteIcon(')
    expect(icon.source).toContain('"M12 3l9 9-9 9-9-9zM12 8v5M12 15.5v1"')
    expect(icon.source).toContain('viewBox="0 0 24 24"')
    expect(icon.source).toContain('strokeWidth={1.5}')
    expect(icon.source).toContain('size = 16')
  })

  it('writes a PascalCase name for a name with a dash', () => {
    expect(iconComponent('arrow-left', wrap('<path d="M0 0h1"/>')).name).toBe('ArrowLeftIcon')
  })

  it('keeps the transform of a path', () => {
    const icon = iconComponent('a', wrap('<path d="M0 0h1" transform="translate(2 3)"/>'))
    expect(icon.source).toContain('transform="translate(2 3)"')
  })

  it('refuses anything but paths under the root', () => {
    expect(() => iconComponent('a', wrap('<script>alert(1)</script>'))).toThrow()
    expect(() => iconComponent('a', wrap('<path d="M0 0" onload="x()"/>'))).toThrow()
    expect(() => iconComponent('a', wrap('<path d="M0 0" href="x"/>'))).toThrow()
    expect(() => iconComponent('a', wrap('<path d="M0 0"/>', ' onclick="x()"'))).toThrow()
    expect(() => iconComponent('a', wrap('<g><path d="M0 0"/></g>'))).toThrow()
    expect(() => iconComponent('a', wrap('<path d="M0 0&quot;"/>'))).toThrow()
    expect(() => iconComponent('a', wrap('<path/>'))).toThrow()
    expect(() => iconComponent('a', wrap(''))).toThrow()
  })

  it('turns the real folder into 24 components', () => {
    const icons = iconFiles.map((file) => iconComponent(file.replace(/\.svg$/, ''), read(`icons/${file}`)))
    expect(icons).toHaveLength(24)
    expect(new Set(icons.map((i) => i.name)).size).toBe(24)
    const index = iconIndex(icons.map((i) => i.name))
    expect(index).toContain("export { WatchIcon } from './WatchIcon'")
    expect(index.match(/export \{/g)).toHaveLength(24)
  })
})

describe('wordmarkComponent', () => {
  it('keeps the eight paths, drops the background and sets the view box', () => {
    const { source } = wordmarkComponent(read('ometsuke-wordmark.svg'))
    expect(source.match(/<path /g)).toHaveLength(8)
    expect(source).not.toContain('<rect')
    expect(source).toContain('viewBox="0 0 345 62"')
    expect(source).toContain('stroke="currentColor"')
    expect(source).toContain('strokeWidth={6}')
    expect(source).toContain('aria-label="ometsuke"')
    expect(source).toContain('transform="translate(313.0 0)"')
    expect(source).toContain('width = 100')
    expect(source).toContain('height = 18')
  })

  it('refuses a script', () => {
    const text = read('ometsuke-wordmark.svg').replace('<rect', '<script>x</script><rect')
    expect(() => wordmarkComponent(text)).toThrow()
  })
})
