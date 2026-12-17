import { describe, expect, test } from 'bun:test'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import {
  BRAND_PNG_ASSETS,
  buildLlmsTxt,
  buildRouteJsonLd,
  buildWebManifest,
  generateSeoAssets,
  packPngIco,
  safeJsonLd,
} from './gen-seo.ts'

const brandDir = join(import.meta.dirname, '../../brand')

describe('SEO, social, manifest, favicon, and JSON-LD generation', () => {
  test('packPngIco produces a valid multi-frame PNG-in-ICO header', () => {
    const f32 = readFileSync(join(brandDir, 'favicon-32.png'))
    const f48 = readFileSync(join(brandDir, 'favicon-48.png'))
    const ico = packPngIco([
      { size: 32, png: f32 },
      { size: 48, png: f48 },
    ])
    expect(ico.readUInt16LE(0)).toBe(0)
    expect(ico.readUInt16LE(2)).toBe(1)
    expect(ico.readUInt16LE(4)).toBe(2)
    expect(ico.readUInt8(6)).toBe(32)
    expect(ico.readUInt8(22)).toBe(48)
    const offset0 = ico.readUInt32LE(18)
    expect(ico.subarray(offset0, offset0 + 4).toString('hex')).toBe('89504e47')
  })

  test('buildWebManifest outputs valid JSON with 192 and 512 icons', () => {
    const manifest = JSON.parse(buildWebManifest('/')) as {
      name: string
      start_url: string
      icons: { src: string; sizes: string }[]
    }
    expect(manifest.name).toBe('Ometsuke')
    expect(manifest.start_url).toBe('/')
    expect(manifest.icons.map((i) => i.src)).toEqual(['/icon-192.png', '/icon-512.png'])
  })

  test('buildLlmsTxt has zero dashes and zero internal implementation leaks', () => {
    const txt = buildLlmsTxt('https://ometsuke.dev/')
    expect(txt).toContain('https://ometsuke.dev/')
    expect(txt).toContain('https://ometsuke.dev/docs')
    expect(txt).toContain('https://ometsuke.dev/demo/')
    expect(txt).toContain('scripts/get.sh')
    expect(txt).toContain('MIT License')
    expect(txt).toContain('mailto:security@ometsuke.dev')
    expect(txt).not.toMatch(/[—–]|--| - /)
    expect(txt).not.toMatch(/tetragon|ebpf|sqlite|tla\+|kprobe|lsmhook|internal\//i)
  })

  test('buildLlmsTxt describes a free project: no plans, pilots, sales or gated pages', () => {
    const txt = buildLlmsTxt('https://ometsuke.dev/')
    expect(txt).not.toContain('/access')
    expect(txt).not.toMatch(/pilot|dossier|\bNDA\b|sales|pricing|\bplans?\b|SLA\b/i)
  })

  test('safeJsonLd escapes HTML breakout sequences', () => {
    const out = safeJsonLd({ text: '</script><img src=x>&' })
    expect(out).not.toContain('</script>')
    expect(out).toContain('\\u003c/script\\u003e')
    expect(out).toContain('\\u0026')
  })

  test('buildRouteJsonLd emits SoftwareApplication on / and BreadcrumbList on other pages', () => {
    const homeTag = buildRouteJsonLd({
      origin: 'https://ometsuke.dev',
      base: '/',
      route: '/',
      title: 'Ometsuke | Linux Kernel Security for Servers and AI Agents',
      description: 'Self-hosted Linux kernel runtime security.',
    })
    const homeJson = JSON.parse(homeTag.replace(/^<script[^>]*>|<\/script>$/g, '')) as {
      '@graph': { '@type': string }[]
    }
    expect(homeJson['@graph'].map((n) => n['@type'])).toEqual([
      'Organization',
      'WebSite',
      'WebPage',
      'SoftwareApplication',
    ])
    const org = homeJson['@graph'][0] as unknown as { contactPoint: { contactType: string }[] }
    expect(org.contactPoint.map((c) => c.contactType)).toEqual(['technical support', 'security'])
    const app = homeJson['@graph'][3] as unknown as { license?: string; isAccessibleForFree?: boolean }
    expect(app.license).toBe('https://opensource.org/license/mit')
    expect(app.isAccessibleForFree).toBe(true)

    const docsTag = buildRouteJsonLd({
      origin: 'https://ometsuke.dev',
      base: '/',
      route: '/docs/installation',
      title: 'Installation & Quickstart | Ometsuke Docs',
      description: 'Install Ometsuke.',
    })
    const docsJson = JSON.parse(docsTag.replace(/^<script[^>]*>|<\/script>$/g, '')) as {
      '@graph': { '@type': string; itemListElement?: { name: string; item: string }[] }[]
    }
    expect(docsJson['@graph'].map((n) => n['@type'])).toEqual([
      'Organization',
      'WebSite',
      'WebPage',
      'BreadcrumbList',
    ])
    expect(docsJson['@graph'][3].itemListElement?.map((i) => i.name)).toEqual(['Ometsuke', 'Installation & Quickstart'])
  })

  test('generateSeoAssets copies brand PNGs and creates favicon.ico, site.webmanifest, and llms.txt', () => {
    const dir = mkdtempSync(join(tmpdir(), 'ometsuke-seo-assets-'))
    try {
      generateSeoAssets(brandDir, dir)
      for (const file of [...BRAND_PNG_ASSETS, 'favicon.ico', 'site.webmanifest', 'llms.txt']) {
        expect(readFileSync(join(dir, file)).length).toBeGreaterThan(0)
      }
    } finally {
      rmSync(dir, { recursive: true, force: true })
    }
  })
})
