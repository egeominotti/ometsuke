import { fileURLToPath } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

const fromHere = (path: string): string => fileURLToPath(new URL(path, import.meta.url))

const BINARY = 'http://127.0.0.1:7070'
/**
 * `pnpm dev` only: the token is in no page the binary serves, only in the link it printed when it
 * started. Run the dev server with `OMETSUKE_LINK` set to that link and it prints the same link for
 * itself; opening it hands the console the token, as the binary's own link does. Nothing is added to
 * a page or to the build.
 */
function devLink(): Plugin {
  return {
    name: 'ometsuke-dev-link',
    apply: (_config, env) => env.command === 'serve' && env.mode !== 'fixtures',
    configureServer(server) {
      const token = /#k=([A-Za-z0-9_-]{16,128})/.exec(process.env.OMETSUKE_LINK ?? '')?.[1]
      server.httpServer?.once('listening', () => {
        const address = server.httpServer?.address()
        const port = typeof address === 'object' && address !== null ? address.port : 5173
        server.config.logger.info(
          token === undefined
            ? '  To change things from here, start pnpm dev with OMETSUKE_LINK set to the link the binary printed.'
            : `  Open the console: http://127.0.0.1:${String(port)}/#k=${token}`,
        )
      })
    },
  }
}

export default defineConfig({
  plugins: [react(), tailwindcss(), devLink()],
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
