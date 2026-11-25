// How a policy's text is coloured (PolicyDetail:44-72): keys and comments in the quiet grey, the
// rest as it came. This only finds where keys and comments are; it parses no YAML and judges none,
// so text that is not YAML, or hostile, comes back whole, and joining a line's parts gives it back.

export interface YamlSegment {
  text: string
  /** A key with its colon, or a comment with the spaces before it. */
  muted: boolean
}

// A name followed by its colon and then a blank or the end of the line, so `http://a:80` has no key.
const KEY = /[A-Za-z_][\w./-]*:(?=[ \t]|$)/y
// The indent and the dashes of list items before a key: `  - name:`.
const LEAD = /[ \t]*(?:-[ \t]+)*/y
const BLANK = /[ \t]/

/** The length of the key at `at`, or 0. */
function keyAt(line: string, at: number): number {
  KEY.lastIndex = at
  return KEY.exec(line)?.[0].length ?? 0
}

/** Where quoted text can start: at the start of a value, not inside a word (`it's`). */
function opensQuote(line: string, at: number): boolean {
  const before = line[at - 1]
  return before === undefined || BLANK.test(before) || before === '[' || before === '{' || before === ','
}

/** The muted ranges of one line, in order and apart from each other. */
function mutedRanges(line: string): [number, number][] {
  const ranges: [number, number][] = []
  LEAD.lastIndex = 0
  let at = LEAD.exec(line)?.[0].length ?? 0
  const first = keyAt(line, at)
  if (first > 0) ranges.push([at, at + first])
  at += first
  // The open brackets, innermost last: a key starts after `{` or `,` only inside braces.
  const open: string[] = []
  let quote: string | undefined
  for (; at < line.length; at++) {
    const c = line[at] ?? ''
    if (quote !== undefined) {
      if (quote === '"' && c === '\\') at++
      else if (c === quote) quote = undefined
      continue
    }
    if ((c === '"' || c === "'") && opensQuote(line, at)) quote = c
    else if (c === '#' && (at === 0 || BLANK.test(line[at - 1] ?? ''))) {
      let start = at
      while (start > 0 && BLANK.test(line[start - 1] ?? '')) start--
      ranges.push([start, line.length])
      break
    } else if (c === '{' || c === '[') open.push(c)
    else if (c === '}' || c === ']') open.pop()
    if ((c === '{' || c === ',') && open.at(-1) === '{') {
      let next = at + 1
      while (BLANK.test(line[next] ?? '')) next++
      const length = keyAt(line, next)
      if (length > 0) {
        ranges.push([next, next + length])
        at = next + length - 1
      }
    }
  }
  return ranges
}

/**
 * The parts of each line of `text`, one array per line: a comment, from an unquoted `#` to the end
 * of the line with the blanks before it, and a key with its colon (at the start of a line after the
 * indent and an optional `- `, or after `{` or `,` inside braces) are muted; the rest is not.
 */
export function yamlSegments(text: string): YamlSegment[][] {
  return text.split('\n').map((line) => {
    const parts: YamlSegment[] = []
    let at = 0
    for (const [start, end] of mutedRanges(line)) {
      if (start > at) parts.push({ text: line.slice(at, start), muted: false })
      parts.push({ text: line.slice(start, end), muted: true })
      at = end
    }
    if (at < line.length) parts.push({ text: line.slice(at), muted: false })
    return parts
  })
}
