import { fileURLToPath } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

const fromHere = (path: string): string => fileURLToPath(new URL(path, import.meta.url))

const BINARY = 'http://127.0.0.1:7070'

/** Only an operator link issued for a loopback backend can change the dev proxy target. */
function operatorLink(value: string | undefined): URL | undefined {
  if (!value) return undefined
  const link = URL.parse(value)
  if (!link || link.protocol !== 'http:' || link.username || link.password || link.search) return undefined
  if (!['127.0.0.1', 'localhost', '[::1]'].includes(link.hostname)) return undefined
  if (!['/', '/__dev/open'].includes(link.pathname) || !/^#k=[a-zA-Z0-9_-]{16,128}$/.test(link.hash)) return undefined
  return link
}

const backendLink = operatorLink(process.env.OMETSUKE_LINK)
const proxy = { target: backendLink?.origin ?? BINARY, changeOrigin: false }

/** Print the operator link only in the dev terminal. The browser sends its fragment directly to the local console or gateway. */
function devLink(): Plugin {
  return {
    name: 'ometsuke-dev-link',
    apply: (_config, env) => env.command === 'serve' && env.mode !== 'fixtures',
    configureServer(server) {
      server.httpServer?.once('listening', () => {
        const address = server.httpServer?.address()
        const port = typeof address === 'object' && address !== null ? address.port : 5173
        server.config.logger.info(
          backendLink
            ? `  Open the console: http://127.0.0.1:${String(port)}${backendLink.pathname}${backendLink.hash}`
            : '  To change settings, start bun run dev with OMETSUKE_LINK set to this run’s operator URL.',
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
    modulePreload: false,
    cssCodeSplit: false,
    rolldownOptions: {
      output: {
        codeSplitting: {
          minSize: 10240,
          groups: [
            { name: 'vendor-react', test: /node_modules\/(react|react-dom|react-router|scheduler)\//, priority: 20 },
            { name: 'vendor-data', test: /node_modules\/(@tanstack|radix-ui|openapi-fetch)\//, priority: 15 },
          ],
        },
      },
    },
  },
  server: {
    host: '127.0.0.1',
    // @brand/ lies outside the Vite root.
    fs: { allow: ['..'] },
    // The page's own Host goes through, so that the binary's guard sees the Origin the browser sent
    // as the request's own origin; the shorthand would rewrite Host to the binary's port.
    proxy: { '/api': proxy, ...(backendLink?.pathname === '/__dev/open' && { '/__dev': proxy }) },
  },
  preview: { host: '127.0.0.1' },
  test: {
    // Vitest's forks watchdog requires Node IPC's channel.unref(). Bun supports the threads pool.
    pool: 'threads',
    environment: 'jsdom',
    setupFiles: ['src/test-setup.ts'],
    include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.ts', 'visual/**/*.test.ts'],
  },
})
