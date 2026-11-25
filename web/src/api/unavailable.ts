import { type Area, NotAvailableError } from './client'

// Names that tools probe an object for: promises, serialisers, test and framework matchers.
const PROBED = new Set(['then', 'toJSON', 'asymmetricMatch', 'nodeType', 'inspect', 'constructor'])

/** An API whose every method rejects with `NotAvailableError(area)`. */
export function createUnavailable<T extends object>(area: Area): T {
  const target = {}
  return new Proxy(target as T, {
    get(_target, name) {
      // Printing, serialising or awaiting the area must not call a method or reject.
      if (typeof name === 'symbol' || name in target || PROBED.has(name) || name.startsWith('$$')) {
        return Reflect.get(target, name) as unknown
      }
      return () => Promise.reject(new NotAvailableError(area))
    },
  })
}
