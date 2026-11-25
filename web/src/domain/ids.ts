/** An ellipsis and the last 8 characters; an ID of 8 characters or fewer comes back whole. */
export function shortExecId(id: string): string {
  return id.length <= 8 ? id : `…${id.slice(-8)}`
}

/** The first 12 characters of a container ID. */
export function shortContainerId(id: string): string {
  return id.slice(0, 12)
}

/**
 * Whether a listed container ID is the one an address names. An address may hold the short ID
 * `docker ps` prints (12 characters), the 31 Tetragon reports or the full 64, as the API accepts;
 * one of 12 or more is matched by prefix either way, a shorter one only whole.
 */
export function namesContainer(id: string, address: string): boolean {
  if (address.length < 12) return id === address
  const wanted = address.toLowerCase()
  return id === wanted || id.startsWith(wanted) || wanted.startsWith(id)
}

/**
 * The container an address names, from the containers the API listed (`namesContainer`).
 * Undefined when none matches, or when an address of 12 or more characters matches more than one.
 */
export function findContainer<C extends { id: string }>(containers: readonly C[], address: string | undefined): C | undefined {
  if (address === undefined) return undefined
  if (address.length < 12) return containers.find((c) => c.id === address)
  const found = containers.filter((c) => namesContainer(c.id, address))
  return found.length === 1 ? found[0] : undefined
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
// Invisible format characters can disguise a path (`/bin/ba` U+200B `sh`). Every format character
// (category Cf: these, the zero-width joiners, the byte order mark, the soft hyphen, the
// interlinear annotations U+FFF9-FFFB, the deprecated U+206A-206F, the Mongolian vowel separator
// U+180E) is named, and so are the line and paragraph separators and the letters that draw as
// nothing: the Hangul fillers and the blank braille pattern.
const FORMAT = /^\p{Cf}$/u
const NAMED = new Set([0x2028, 0x2029, 0x115f, 0x1160, 0x3164, 0xffa0, 0x2800])
const ZWJ = 0x200d
const ESCAPES: Record<string, string> = { '\n': '\\n', '\t': '\\t' }
const PICTOGRAPH = /\p{Extended_Pictographic}/u
// What may end an emoji before a joiner: the pictograph, a skin tone, the emoji presentation selector.
const EMOJI_END = /[\p{Extended_Pictographic}\p{Emoji_Modifier}\u{FE0F}]/u

function named(n: number, c: string): boolean {
  return n <= 0x1f || (n >= 0x7f && n <= 0x9f) || NAMED.has(n) || FORMAT.test(c) || (n >= 0xe0000 && n <= 0xe007f)
}

/**
 * Event text as it can be read: a bidirectional control, a format character, a filler or a C0
 * or C1 control is named instead of obeyed, a newline and a tab as a backslash and `n` or `t`,
 * any other as `⟨U+200B⟩`. A zero-width joiner between two emoji (a family, a profession) is
 * kept; anywhere else it is named. Every other character is left alone. Used wherever a binary,
 * an argument, a path or a name is printed; what is copied stays the raw value.
 */
export function printable(text: string): string {
  const chars = Array.from(text)
  return chars
    .map((c, i) => {
      const n = c.codePointAt(0) ?? 0
      const joinsEmoji = n === ZWJ && EMOJI_END.test(chars[i - 1] ?? '') && PICTOGRAPH.test(chars[i + 1] ?? '')
      if (joinsEmoji || !named(n, c)) return c
      return ESCAPES[c] ?? `⟨U+${n.toString(16).toUpperCase().padStart(4, '0')}⟩`
    })
    .join('')
}
