// A link in text a model or a judge wrote is data: it may only lead somewhere inside this
// interface. Anything else is shown as its words, not followed.

// Characters the URL parser drops or reads as a slash, which turn `/` + them into another host
// (`/\evil.example`, `/<tab>/evil.example`): ASCII controls, whitespace and the backslash.
// eslint-disable-next-line no-control-regex -- the controls are what this rejects
const UNSAFE = /[\u0000- \u007f\\]/

/** Whether `href` is a path of this interface (`/events`) or a place on the page (`#entries`). */
export function isAppHref(href: string): boolean {
  if (UNSAFE.test(href)) return false
  if (href.startsWith('#')) return true
  return href.startsWith('/') && !href.startsWith('//')
}
