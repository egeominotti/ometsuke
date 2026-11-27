import type { components } from '../api/generated/schema'

type View = components['schemas']['EgressView']

// Represent IPv4 and its mapped IPv6 spelling by the same canonical IPv6 literal.
function addressKey(address: string) {
  if (!/^[0-9a-f:.]+$/iu.test(address)) return undefined
  const literal = address.includes(':') ? address : '::ffff:' + address
  return URL.parse('http://[' + literal + ']')?.hostname
}

export function fixturePreview(source: View, from?: string, until?: string): View {
  const view = structuredClone(source)
  const end = until ?? source.preview.until
  const start = from ?? (until ? new Date(Date.parse(until) - 3_600_000).toISOString() : source.preview.from)
  const lower = Date.parse(start)
  const upper = Date.parse(end)
  const preview = { ...source.preview, from: start, until: end, allowed: 0, outside: 0, unknown: 0, insufficient: true }
  view.destinations = view.destinations.flatMap((destination) => {
    const attempts = destination.attempts.filter((a) => {
      const at = Date.parse(a.at)
      return a.count > 0 && lower <= at && at < upper
    }).sort((a, b) => Date.parse(b.at) - Date.parse(a.at))
    if (!attempts.length) return []
    preview.insufficient = false
    const address = addressKey(destination.address)
    const rule = address && view.rules.find((r) => r.port === destination.port && addressKey(r.address) === address)
    let count = 0
    for (const attempt of attempts) {
      count += attempt.count
      if (!view.rules.length || !address || attempt.verdict === 'unknown') preview.unknown += attempt.count
      else if (rule && (!rule.expires_at || Date.parse(attempt.at) < Date.parse(rule.expires_at))) preview.allowed += attempt.count
      else preview.outside += attempt.count
    }
    if (!address) return []
    return [{ ...destination, attempts, first: attempts[attempts.length - 1]!.at, last: attempts[0]!.at, count }]
  }).sort((a, b) => Date.parse(b.last) - Date.parse(a.last) || a.address.localeCompare(b.address) || a.port - b.port)
  view.preview = preview
  return view
}
