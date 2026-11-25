import { type Area, NotAvailableError } from './client'

/** An API whose every method rejects with `NotAvailableError(area)`. */
export function createUnavailable<T extends object>(area: Area): T {
  return new Proxy({} as T, {
    get(_target, name) {
      // Not a method: a promise machinery probe or a symbol lookup.
      if (typeof name === 'symbol' || name === 'then') return undefined
      return () => Promise.reject(new NotAvailableError(area))
    },
  })
}
