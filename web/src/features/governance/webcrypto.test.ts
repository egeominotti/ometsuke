import { describe, expect, it } from 'vitest'
import { bytesToHex, hexToBytes, p1363ToDer, signChallengeP256 } from './webcrypto'

describe('Four-Eyes WebCrypto ECDSA P-256 signing', () => {
  it('encodes IEEE P1363 r||s with high-bit padding into valid ASN.1 DER', () => {
    const raw = new Uint8Array(64)
    raw[0] = 0x80 // high bit set -> requires leading 0x00 integer pad
    raw[31] = 0x01
    raw[32] = 0x00 // leading zero -> stripped
    raw[33] = 0x7f
    raw[63] = 0x02

    const der = p1363ToDer(raw)
    expect(der[0]).toBe(0x30)
    expect(der[2]).toBe(0x02)
    expect(der[3]).toBe(33) // 32 bytes + 1 pad byte
    expect(der[4]).toBe(0x00)
    expect(der[5]).toBe(0x80)
    const sOffset = 4 + 33
    expect(der[sOffset]).toBe(0x02)
    expect(der[sOffset + 1]).toBe(31) // stripped leading zero
    expect(der[sOffset + 2]).toBe(0x7f)
  })

  it('signs a challenge with non-extractable P-256 key and produces SPKI DER + ASN.1 DER signature', async () => {
    const challengeHex = 'deadbeef00112233445566778899aabbccddeeff00112233445566778899aabb'
    const proof = await signChallengeP256(challengeHex)
    expect(proof.signature_alg).toBe('ecdsa-p256-sha256')
    expect(proof.key_fingerprint).toHaveLength(16)
    const spki = hexToBytes(proof.public_key_hex)
    const der = hexToBytes(proof.signature_hex)
    // SPKI DER for P-256 public key is always 91 bytes starting with 0x30 0x59
    expect(spki[0]).toBe(0x30)
    expect(spki.length).toBe(91)
    expect(der[0]).toBe(0x30)
    expect(bytesToHex(hexToBytes(proof.signature_hex))).toBe(proof.signature_hex)
  })
})
