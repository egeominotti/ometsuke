import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

export const BRAND_PNG_ASSETS = [
  'og-card.png',
  'favicon-32.png',
  'favicon-48.png',
  'favicon-96.png',
  'apple-touch-icon.png',
  'icon-192.png',
  'icon-512.png',
] as const

export const OG_IMAGE_ALT =
  'Ometsuke self-hosted Linux runtime security for servers, ARM64 IoT edge, and AI agents'

/**
 * Packs PNG frames into a standard multi-size ICO container (PNG-in-ICO,
 * supported by all modern browsers and search crawlers).
 */
export function packPngIco(frames: { size: number; png: Buffer }[]): Buffer {
  const headerSize = 6 + frames.length * 16
  const totalSize = headerSize + frames.reduce((sum, f) => sum + f.png.length, 0)
  const out = Buffer.alloc(totalSize)
  out.writeUInt16LE(0, 0) // reserved
  out.writeUInt16LE(1, 2) // type = ICO
  out.writeUInt16LE(frames.length, 4)

  let offset = headerSize
  for (let i = 0; i < frames.length; i++) {
    const { size, png } = frames[i]
    const entry = 6 + i * 16
    out.writeUInt8(size >= 256 ? 0 : size, entry)
    out.writeUInt8(size >= 256 ? 0 : size, entry + 1)
    out.writeUInt8(0, entry + 2) // color palette
    out.writeUInt8(0, entry + 3) // reserved
    out.writeUInt16LE(1, entry + 4) // color planes
    out.writeUInt16LE(32, entry + 6) // bits per pixel
    out.writeUInt32LE(png.length, entry + 8)
    out.writeUInt32LE(offset, entry + 12)
    png.copy(out, offset)
    offset += png.length
  }
  return out
}

export function buildWebManifest(base: string): string {
  const b = base.endsWith('/') ? base : `${base}/`
  return `${JSON.stringify(
    {
      name: 'Ometsuke',
      short_name: 'Ometsuke',
      description:
        'Self-hosted Linux kernel runtime security, Kernel Live, Firewall Live, Memory Forensics, and dual human approvals.',
      start_url: b,
      display: 'standalone',
      background_color: '#f4f4f2',
      theme_color: '#151619',
      icons: [
        { src: `${b}icon-192.png`, sizes: '192x192', type: 'image/png', purpose: 'any' },
        { src: `${b}icon-512.png`, sizes: '512x512', type: 'image/png', purpose: 'any' },
      ],
    },
    null,
    2,
  )}\n`
}

export function buildLlmsTxt(origin: string): string {
  const o = origin.replace(/\/$/, '')
  return [
    '# Ometsuke',
    '',
    '> Self-hosted Linux runtime security for servers, Raspberry Pi and ARM64 IoT edge devices, AI agent hosts, and regulated fleets.',
    '',
    'Ometsuke deploys as a single static binary (x86_64 and ARM64) inside your own infrastructure with zero cloud lock-in, zero inbound host ports, and zero automatic process termination. On low-power embedded and IoT devices, the lightweight edge agent offloads heavy analysis, storage, console UI, and compliance archiving to your central self-hosted Hub.',
    '',
    '## Core Capabilities',
    '- Kernel Live: continuous operating system telemetry mapping user space activity to kernel execution without performance disruption.',
    '- Firewall Live: per-workload outbound egress visibility and enforcement for Linux services and autonomous AI agents.',
    '- Memory Forensics: read-only process memory inspection and volatile artifact capture without killing running workloads.',
    '- Edge & IoT Hub Offloading: native ARM64 support for Raspberry Pi and industrial gateways with heavy correlation offloaded to a central Hub.',
    '- Dual Human Approvals: monitor-first rollout with verified human sign-off and formally checked safety guarantees.',
    '- Compliance Evidence: tamper-evident audit exports supporting EU NIS2, DORA, EU AI Act, SOC 2, and ISO 27001.',
    '',
    '## Verified Lab Measurements',
    '- Sustained ingest: 16,244 events/sec across 300,000 events with 8 concurrent readers on Debian 13 (Linux 6.12), 17.05 ms p99 read, 22.0 MB peak WAL.',
    '- Deep ledger pagination: 0.27 ms median read of 100 entries after skipping 299,000 records (0.257 ms at newest head).',
    '- Audit tie-break seek: 0.12 ms median read of 128 rows across 60,000 identical-timestamp records.',
    '- Formal verification: 1,936,802 states exhaustively checked across 6 safety models with 0 violations.',
    '- Fail-safe agent rollback: 60-second deadman timer automatically reverts enforced rules if Hub heartbeat is lost.',
    '',
    '## Free and Open Source',
    '- License: MIT License. Every feature, the documentation, and the source code are free.',
    '- Source code: https://github.com/egeominotti/ometsuke',
    '- Install: curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh',
    '',
    '## Public Pages',
    `- [Product Overview](${o}/): Fleet Overview, Kernel Live, Firewall Live, Memory Forensics, Live Activity, and Human Approvals.`,
    `- [Live Demo](${o}/demo/): the real console in the browser on synthetic data, nothing leaves the page.`,
    `- [Documentation](${o}/docs): guides, policy and graph catalogs, HTTP API, and agent tool references.`,
    `- [Installation](${o}/docs/installation): one command installer with checksum verification.`,
    '',
    '## Contact',
    '- General: mailto:hello@ometsuke.dev',
    '- Security Disclosure: mailto:security@ometsuke.dev',
    `- Security Policy: ${o}/.well-known/security.txt`,
    '',
  ].join('\n')
}

export function safeJsonLd(payload: unknown): string {
  return JSON.stringify(payload)
    .replaceAll('<', '\\u003c')
    .replaceAll('>', '\\u003e')
    .replaceAll('&', '\\u0026')
}

export function buildRouteJsonLd(params: {
  origin: string
  base: string
  route: string
  title: string
  description: string
}): string {
  const origin = params.origin.replace(/\/$/, '')
  const b = params.base.endsWith('/') ? params.base : `${params.base}/`
  const rootUrl = `${origin}${b}`
  const pageUrl = `${rootUrl}${params.route === '/' ? '' : params.route.replace(/^\//, '')}`
  const orgId = `${rootUrl}#organization`
  const siteId = `${rootUrl}#website`

  const graph: Record<string, unknown>[] = [
    {
      '@type': 'Organization',
      '@id': orgId,
      name: 'Ometsuke',
      url: rootUrl,
      email: 'hello@ometsuke.dev',
      logo: {
        '@type': 'ImageObject',
        url: `${rootUrl}icon-512.png`,
        width: 512,
        height: 512,
      },
      contactPoint: [
        {
          '@type': 'ContactPoint',
          contactType: 'technical support',
          email: 'hello@ometsuke.dev',
          availableLanguage: ['English', 'Italian'],
        },
        {
          '@type': 'ContactPoint',
          contactType: 'security',
          email: 'security@ometsuke.dev',
          availableLanguage: ['English', 'Italian'],
        },
      ],
    },
    {
      '@type': 'WebSite',
      '@id': siteId,
      url: rootUrl,
      name: 'Ometsuke',
      publisher: { '@id': orgId },
      inLanguage: 'en',
    },
    {
      '@type': 'WebPage',
      '@id': `${pageUrl}#webpage`,
      url: pageUrl,
      name: params.title,
      description: params.description,
      isPartOf: { '@id': siteId },
      about: { '@id': orgId },
      inLanguage: 'en',
      primaryImageOfPage: {
        '@type': 'ImageObject',
        url: `${rootUrl}og-card.png`,
        width: 1200,
        height: 630,
      },
    },
  ]

  if (params.route === '/') {
    graph.push({
      '@type': 'SoftwareApplication',
      '@id': `${rootUrl}#software`,
      name: 'Ometsuke',
      applicationCategory: 'SecurityApplication',
      operatingSystem: 'Linux',
      url: rootUrl,
      image: `${rootUrl}og-card.png`,
      description: params.description,
      publisher: { '@id': orgId },
      license: 'https://opensource.org/license/mit',
      isAccessibleForFree: true,
      codeRepository: 'https://github.com/egeominotti/ometsuke',
      featureList: [
        'Kernel Live operating system telemetry',
        'Firewall Live per-workload outbound egress control',
        'Read-only Memory Forensics capture',
        'Native x86_64 and ARM64 embedded Linux and Raspberry Pi IoT support',
        'Central Hub offloading for low-power edge devices',
        'AI agent runtime guardrails',
        'Dual human approval with zero automatic kill',
        'EU NIS2, DORA, EU AI Act, SOC 2, and ISO 27001 evidence export',
      ],
    })
  } else {
    graph.push({
      '@type': 'BreadcrumbList',
      itemListElement: [
        { '@type': 'ListItem', position: 1, name: 'Ometsuke', item: rootUrl },
        { '@type': 'ListItem', position: 2, name: params.title.split(' | ')[0], item: pageUrl },
      ],
    })
  }

  return `<script type="application/ld+json">${safeJsonLd({ '@context': 'https://schema.org', '@graph': graph })}</script>`
}

export function generateSeoAssets(brandDir: string, publicDir: string): void {
  const rawBase = process.env.VITE_BASE_PATH || '/'
  const base = rawBase.endsWith('/') ? rawBase : `${rawBase}/`
  const origin = process.env.SITE_ORIGIN || 'https://ometsuke.dev'

  mkdirSync(publicDir, { recursive: true })
  for (const file of BRAND_PNG_ASSETS) {
    copyFileSync(join(brandDir, file), join(publicDir, file))
  }

  const ico = packPngIco([
    { size: 32, png: readFileSync(join(brandDir, 'favicon-32.png')) },
    { size: 48, png: readFileSync(join(brandDir, 'favicon-48.png')) },
  ])
  writeFileSync(join(publicDir, 'favicon.ico'), ico)
  writeFileSync(join(publicDir, 'site.webmanifest'), buildWebManifest(base))
  writeFileSync(join(publicDir, 'llms.txt'), buildLlmsTxt(origin))
}
