import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { runInNewContext } from 'node:vm'
import { describe, expect, it } from 'vitest'

const SCRIPT = readFileSync(join(import.meta.dirname, '../../../public/theme-boot.js'), 'utf8')

/** Runs the boot script against a fake document and storage; answers the attribute it set. */
function boot(storage: { getItem(key: string): string | null } | 'blocked'): string | null {
  let theme: string | null = null
  const document = {
    documentElement: {
      setAttribute: (name: string, value: string) => {
        if (name === 'data-theme') theme = value
      },
    },
  }
  const context =
    storage === 'blocked'
      ? { document, get localStorage(): never { throw new Error('blocked') } }
      : { document, localStorage: storage }
  runInNewContext(SCRIPT, context)
  return theme
}

const storing = (value: string | null) => ({
  getItem: (key: string) => (key === 'ometsuke.theme' ? value : 'wrong key'),
})

describe('the theme boot script', () => {
  it.each(['dark', 'light'])('sets a stored %s', (choice) => {
    expect(boot(storing(choice))).toBe(choice)
  })

  it.each(['system', null, 'sepia', ''])('leaves the attribute unset for %j', (choice) => {
    expect(boot(storing(choice))).toBeNull()
  })

  it('leaves it unset when getItem throws', () => {
    expect(
      boot({
        getItem: () => {
          throw new Error('blocked')
        },
      }),
    ).toBeNull()
  })

  it('leaves it unset when reaching localStorage throws', () => {
    expect(boot('blocked')).toBeNull()
  })

  it('reads the key and values ThemeProvider uses', () => {
    const provider = readFileSync(join(import.meta.dirname, 'ThemeProvider.tsx'), 'utf8')
    expect(provider).toContain("const KEY = 'ometsuke.theme'")
    expect(provider).toContain("stored === 'dark' || stored === 'light'")
  })
})
