import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { resolve } from 'node:path'
import { defineConfig } from 'vite'

export default defineConfig(({ command, isSsrBuild }) => {
  const rawBase = process.env.VITE_BASE_PATH || '/'
  const base = command === 'serve' ? '/' : rawBase.endsWith('/') ? rawBase : `${rawBase}/`
  const unlockDocs = process.env.VITE_UNLOCK_DOCS === '1'
  return {
    base,
    plugins: [tailwindcss(), react()],
    resolve: {
      alias: {
        '@': resolve(import.meta.dirname, 'src'),
        '@app-entry': resolve(import.meta.dirname, unlockDocs ? 'src/App.tsx' : 'src/PublicApp.tsx'),
      },
    },
    server: {
      host: '127.0.0.1',
      port: 4174,
      strictPort: false,
    },
    build: {
      outDir: 'dist',
      emptyOutDir: true,
      ...(!isSsrBuild
        ? {
            rolldownOptions: {
              output: {
                codeSplitting: {
                  groups: unlockDocs
                    ? [
                        { name: 'vendor-react', test: /node_modules\/(react|react-dom|react-router|scheduler)\//, priority: 20 },
                        { name: 'data-docs', test: /src\/generated\/docs\.json$/, priority: 15 },
                        { name: 'data-catalog', test: /src\/generated\/(catalog|reference|search-docs)\.json$/, priority: 15 },
                      ]
                    : [{ name: 'vendor-react', test: /node_modules\/(react|react-dom|react-router|scheduler)\//, priority: 20 }],
                },
              },
            },
          }
        : {}),
    },
  }
})
