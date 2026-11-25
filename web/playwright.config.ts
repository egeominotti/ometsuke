import { defineConfig, devices } from '@playwright/test'

const PREVIEW = 'http://127.0.0.1:4173'

// Playwright starts every webServer for every project. The fixtures preview serves only the
// identity check, so it starts when that project runs, or when no project is named.
const named = process.argv.flatMap((arg, i, all) =>
  arg === '--project' ? [all[i + 1] ?? ''] : arg.startsWith('--project=') ? [arg.slice('--project='.length)] : [],
)
const identityRuns = named.length === 0 || named.includes('identity')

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
      name: 'binary',
      testDir: 'e2e',
      testMatch: /\.spec\.ts$/,
      use: { ...devices['Desktop Chrome'], browserName: 'chromium' },
    },
  ],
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
