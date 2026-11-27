export const OPERATOR_ACCESS = ['session', 'operator'] as const
export const SESSION_TOKEN_KEY = 'ometsuke-token'
export const SESSION_READY = 'ometsuke-session-ready'

/** A new operator link changes this tab's session. Storage also reports changes in another tab. */
export function watchSession(refresh: () => void): () => void {
  const onStorage = (event: StorageEvent) => {
    if (event.key === SESSION_TOKEN_KEY || event.key === null) refresh()
  }
  window.addEventListener(SESSION_READY, refresh)
  window.addEventListener('storage', onStorage)
  return () => {
    window.removeEventListener(SESSION_READY, refresh)
    window.removeEventListener('storage', onStorage)
  }
}
