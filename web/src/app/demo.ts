/** Where the router is mounted: nowhere special for the embedded console (`/`), under the base for the demo build. */
export function routerBase(base: string = import.meta.env.BASE_URL): string | undefined {
  const trimmed = base.replace(/\/+$/, '')
  return trimmed === '' ? undefined : trimmed
}

/** The public demo build: the fixtures build made with `VITE_PUBLIC_DEMO=1` for the documentation site. */
export function isPublicDemo(env: Record<string, unknown> = import.meta.env): boolean {
  return env.VITE_PUBLIC_DEMO === '1'
}

/** Where the demo's notice sends a visitor who wants the real thing. */
export const INSTALL_HREF = 'https://github.com/egeominotti/ometsuke#install'
