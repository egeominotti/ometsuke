import { fileURLToPath } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

const fromHere = (path: string): string => fileURLToPath(new URL(path, import.meta.url))

const BINARY = 'http://127.0.0.1:7070'
const SLOT = '<meta name="ometsuke-token" content="" />'

/**
 * `pnpm dev` only: the page Vite serves carries the token of the binary it proxies to, read from the
 * page the binary serves, so that a request that changes something passes the binary's guard. Without
 * a binary the slot stays empty and such a request is refused, as it is on any page without the token.
 */
function binaryToken(): Plugin {
  return {
    name: 'ometsuke-binary-token',
    apply: (_config, env) => env.command === 'serve' && env.mode !== 'fixtures',
    async transformIndexHtml(html) {
      try {
        const page = await (await fetch(`${BINARY}/`)).text()
        const token = /<meta name="ometsuke-token" content="([A-Za-z0-9_-]{16,128})" \/>/.exec(page)?.[1]
        return token === undefined ? html : html.replace(SLOT, `<meta name="ometsuke-token" content="${token}" />`)
      } catch {
        return html
      }
    },
  }
}

export default defineConfig({
  plugins: [react(), tailwindcss(), binaryToken()],
  resolve: {
    alias: {
      '@brand': fromHere('../brand'),
      '@': fromHere('./src'),
    },
  },
  build: {
    outDir: '../internal/adapter/web/dist',
    emptyOutDir: true,
    assetsInlineLimit: 0,
  },
  server: {
    host: '127.0.0.1',
    // @brand/ lies outside the Vite root.
    fs: { allow: ['..'] },
    // The page's own Host goes through, so that the binary's guard sees the Origin the browser sent
    // as the request's own origin; the shorthand would rewrite Host to the binary's port.
    proxy: { '/api': { target: BINARY, changeOrigin: false } },
  },
  preview: { host: '127.0.0.1' },
  test: {
    environment: 'jsdom',
    setupFiles: ['src/test-setup.ts'],
    include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.ts', 'visual/**/*.test.ts'],
  },
})
