import { describe, expect, test } from 'bun:test'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { generateSecurityTxt, SECURITY_CONTACT, securityTxt } from './gen-security-txt.ts'

describe('security.txt (RFC 9116)', () => {
  const now = new Date('2026-11-30T13:45:00Z')

  test('carries the required Contact and Expires fields plus a Canonical URL', () => {
    const lines = securityTxt('https://ometsuke.dev/', now).trimEnd().split('\n')
    expect(lines).toEqual([
      `Contact: ${SECURITY_CONTACT}`,
      'Expires: 2027-05-29T00:00:00Z',
      'Preferred-Languages: en, it',
      'Canonical: https://ometsuke.dev/.well-known/security.txt',
    ])
  })

  test('expires less than a year after the build', () => {
    const expires = /^Expires: (.+)$/m.exec(securityTxt('https://ometsuke.dev', now))?.[1] ?? ''
    const days = (Date.parse(expires) - now.getTime()) / 86_400_000
    expect(days).toBeGreaterThan(0)
    expect(days).toBeLessThan(365)
  })

  test('is written under public/.well-known', () => {
    const dir = mkdtempSync(join(tmpdir(), 'ometsuke-security-txt-'))
    try {
      generateSecurityTxt(dir, now)
      const body = readFileSync(join(dir, '.well-known/security.txt'), 'utf8')
      expect(body.startsWith(`Contact: ${SECURITY_CONTACT}\n`)).toBe(true)
    } finally {
      rmSync(dir, { recursive: true, force: true })
    }
  })
})
