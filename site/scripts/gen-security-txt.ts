import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const DAY_MS = 86_400_000
// RFC 9116 asks for an Expires value less than a year ahead; each deploy renews it.
const VALIDITY_DAYS = 180

export const SECURITY_CONTACT = 'mailto:security@ometsuke.dev'

/** Renders an RFC 9116 security.txt for the public site at `origin`. */
export function securityTxt(origin: string, now: Date): string {
  const today = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate())
  const expires = new Date(today + VALIDITY_DAYS * DAY_MS).toISOString().replace('.000Z', 'Z')
  return [
    `Contact: ${SECURITY_CONTACT}`,
    `Expires: ${expires}`,
    'Preferred-Languages: en, it',
    `Canonical: ${origin.replace(/\/$/, '')}/.well-known/security.txt`,
    '',
  ].join('\n')
}

/** Writes public/.well-known/security.txt for the origin given by SITE_ORIGIN. */
export function generateSecurityTxt(publicDir: string, now = new Date()): void {
  const origin = process.env.SITE_ORIGIN || 'https://ometsuke.dev'
  const dir = join(publicDir, '.well-known')
  mkdirSync(dir, { recursive: true })
  writeFileSync(join(dir, 'security.txt'), securityTxt(origin, now))
}
