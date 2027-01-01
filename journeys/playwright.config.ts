import { defineConfig, devices } from '@playwright/test'

// The journeys of a person through the running app: a real browser, the real server and its mail
// (`mise run test:journeys`). The stack is the checkout's own, so its addresses come from .mise.toml.
export default defineConfig({
  testDir: '.',
  outputDir: '../tmp/journeys',
  forbidOnly: Boolean(process.env.CI),
  reporter: 'list',
  use: {
    ...devices['Desktop Chrome'],
    baseURL: process.env.SPHERICON_APP_URL,
    // Caddy signs the dev origins with a CA of its own, which a machine may not trust.
    ignoreHTTPSErrors: true,
    trace: 'retain-on-failure',
  },
})
