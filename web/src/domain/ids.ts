/** An ellipsis and the last 8 characters; an ID of 8 characters or fewer comes back whole. */
export function shortExecId(id: string): string {
  return id.length <= 8 ? id : `…${id.slice(-8)}`
}

/** The first 12 characters of a container ID. */
export function shortContainerId(id: string): string {
  return id.slice(0, 12)
}

/** The binary, a space and the arguments; the binary alone when there are none. */
export function commandLine(p: { binary: string; args: string }): string {
  return p.args === '' ? p.binary : `${p.binary} ${p.args}`
}

/** `6,180`, with the digits grouped the same way on every machine. */
export function count(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

// Bidirectional controls reorder the text around them; Trojan Source hides a command this way.
const BIDI = new Set([0x061c, 0x200e, 0x200f, 0x202a, 0x202b, 0x202c, 0x202d, 0x202e, 0x2066, 0x2067, 0x2068, 0x2069])
const ESCAPES: Record<string, string> = { '\n': '\\n', '\t': '\\t' }

/**
 * Event text as it can be read: a bidirectional control or a C0 or C1 control is named instead
 * of obeyed, a newline and a tab as a backslash and `n` or `t`, any other as `⟨U+0007⟩`. Every other
 * character is left alone. Used wherever a binary, an argument, a path or a name is printed; what
 * is copied stays the raw value.
 */
export function printable(text: string): string {
  let out = ''
  for (const c of text) {
    const n = c.codePointAt(0) ?? 0
    const control = n <= 0x1f || (n >= 0x7f && n <= 0x9f) || BIDI.has(n)
    out += control ? (ESCAPES[c] ?? `⟨U+${n.toString(16).toUpperCase().padStart(4, '0')}⟩`) : c
  }
  return out
}
