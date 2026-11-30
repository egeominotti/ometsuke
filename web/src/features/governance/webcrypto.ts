/**
 * Browser WebCrypto ECDSA P-256 (SHA-256) hardware-backed / non-extractable
 * signing for Four-Eyes governance challenges.
 *
 * Exports PKIX SPKI DER public keys and converts WebCrypto's IEEE P1363 raw
 * (r || s) ECDSA signatures into standard ASN.1 DER SEQUENCE { INTEGER r, INTEGER s }
 * matching Go's `x509.ParsePKIXPublicKey` and `ecdsa.VerifyASN1`.
 */

export interface BrowserCosignProof {
  signature_alg: 'ecdsa-p256-sha256'
  public_key_hex: string
  signature_hex: string
  key_fingerprint: string
}

let cachedKeyPair: CryptoKeyPair | null = null

export function hexToBytes(hex: string): Uint8Array {
  const clean = hex.trim()
  if (clean.length === 0 || clean.length % 2 !== 0 || !/^[0-9a-fA-F]+$/u.test(clean)) {
    throw new Error('Invalid hex string for challenge')
  }
  const out = new Uint8Array(clean.length / 2)
  for (let i = 0; i < out.length; i++) {
    out[i] = Number.parseInt(clean.slice(i * 2, i * 2 + 2), 16)
  }
  return out
}

export function bytesToHex(bytes: Uint8Array): string {
  let out = ''
  for (const b of bytes) {
    out += b.toString(16).padStart(2, '0')
  }
  return out
}

function encodeDerInteger(raw: Uint8Array): Uint8Array {
  let start = 0
  while (start < raw.length - 1 && raw[start] === 0) {
    start++
  }
  const trimmed = raw.subarray(start)
  const needsPad = (trimmed[0] ?? 0) >= 0x80
  const out = new Uint8Array(2 + (needsPad ? 1 : 0) + trimmed.length)
  out[0] = 0x02
  out[1] = trimmed.length + (needsPad ? 1 : 0)
  if (needsPad) {
    out[2] = 0x00
    out.set(trimmed, 3)
  } else {
    out.set(trimmed, 2)
  }
  return out
}

/**
 * Converts a 64-byte IEEE P1363 P-256 signature (r || s) returned by WebCrypto
 * into an ASN.1 DER SEQUENCE matching OpenSSL / Go ecdsa.VerifyASN1.
 */
export function p1363ToDer(sig: Uint8Array): Uint8Array {
  if (sig.length !== 64) {
    throw new Error(`Expected 64-byte P-256 P1363 signature, got ${String(sig.length)}`)
  }
  const r = encodeDerInteger(sig.subarray(0, 32))
  const s = encodeDerInteger(sig.subarray(32, 64))
  const total = r.length + s.length
  const out = new Uint8Array(2 + total)
  out[0] = 0x30
  out[1] = total
  out.set(r, 2)
  out.set(s, 2 + r.length)
  return out
}

async function getOrCreateSessionKeyPair(): Promise<CryptoKeyPair> {
  if (cachedKeyPair !== null) return cachedKeyPair
  const subtle = globalThis.crypto?.subtle
  if (!subtle) {
    throw new Error('WebCrypto subtle API is unavailable in this browser context (requires localhost or HTTPS).')
  }
  // Private key is non-extractable (cannot be exported by JS).
  cachedKeyPair = await subtle.generateKey({ name: 'ECDSA', namedCurve: 'P-256' }, false, ['sign', 'verify'])
  return cachedKeyPair
}

/** Signs a Four-Eyes hex challenge with an in-browser non-extractable ECDSA P-256 keypair. */
export async function signChallengeP256(challengeHex: string): Promise<BrowserCosignProof> {
  const subtle = globalThis.crypto?.subtle
  if (!subtle) {
    throw new Error('WebCrypto subtle API is unavailable in this browser context.')
  }
  const kp = await getOrCreateSessionKeyPair()
  const challengeBytes = hexToBytes(challengeHex)
  const spkiBuf = await subtle.exportKey('spki', kp.publicKey)
  const spkiBytes = new Uint8Array(spkiBuf)
  const rawSigBuf = await subtle.sign({ name: 'ECDSA', hash: 'SHA-256' }, kp.privateKey, challengeBytes.buffer as ArrayBuffer)
  const derSig = p1363ToDer(new Uint8Array(rawSigBuf))
  const fpBuf = await subtle.digest('SHA-256', spkiBuf)
  const fpHex = bytesToHex(new Uint8Array(fpBuf)).slice(0, 16)
  return {
    signature_alg: 'ecdsa-p256-sha256',
    public_key_hex: bytesToHex(spkiBytes),
    signature_hex: bytesToHex(derSig),
    key_fingerprint: fpHex,
  }
}

export function resetCachedCosignKey(): void {
  cachedKeyPair = null
}
