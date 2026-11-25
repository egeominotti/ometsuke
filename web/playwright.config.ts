import { defineConfig, devices } from '@playwright/test'

const PREVIEW = 'http://127.0.0.1:4173'

// Playwright starts every webServer for every project. The fixtures preview serves only the
// identity check, so it starts when that project runs, or when no project is named.
const named = process.argv.flatMap((arg, i, all) =>
  arg === '--project' ? [all[i + 1] ?? ''] : arg.startsWith('--project=') ? [arg.slice('--project='.length)] : [],
)
const identityRuns = named.length === 0 || named.includes('identity')
// The end-to-end tests run the binary `go build` makes; it is built once, and only when they run.
const binaryRuns = named.length === 0 || named.includes('binary')

export default defineConfig({
  forbidOnly: process.env.CI !== undefined,
  reporter: [['list'], ['html', { open: 'never' }]],
  projects: [
    {
      name: 'identity',
      testDir: 'visual',
      // Vitest owns visual/*.test.ts.
      testMatch: /\.spec\.ts$/,
      fullyParallel: true,
      use: { ...devices['Desktop Chrome'], browserName: 'chromium', deviceScaleFactor: 1, baseURL: PREVIEW },
    },
    {
      // The built binary, one process per test, on recorded events (e2e/binary.ts). No vite here.
      name: 'binary',
      testDir: 'e2e',
      testMatch: /\.spec\.ts$/,
      fullyParallel: true,
      // A live replay at speed 20 takes about 12.5 s (pre-flight P35).
      timeout: 60_000,
      expect: { timeout: 10_000 },
      use: { ...devices['Desktop Chrome'], browserName: 'chromium', viewport: { width: 1440, height: 1000 } },
    },
  ],
  ...(binaryRuns && { globalSetup: './e2e/global-setup.ts' }),
  ...(identityRuns && {
    webServer: {
      command: 'pnpm build:fixtures && pnpm preview:fixtures',
      url: PREVIEW,
      // Always a fresh build: a running server could serve an older one.
      reuseExistingServer: false,
      timeout: 120_000,
      // pnpm starts vite in a process group of its own, which a SIGKILL of pnpm's group leaves
      // running with the output pipe open, so the run never ends. pnpm passes SIGTERM on.
      gracefulShutdown: { signal: 'SIGTERM', timeout: 5_000 },
    },
  }),
})
