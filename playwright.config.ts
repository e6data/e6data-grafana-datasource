import { defineConfig, devices } from '@playwright/test';

const grafanaURL = process.env.GRAFANA_URL ?? 'http://localhost:3000';

export default defineConfig({
  // testDir is resolved relative to this config file by Playwright; using a
  // plain relative path avoids the CJS-vs-ESM mismatch that broke us when the
  // package.json type was unset and Node loaded this as CJS.
  testDir: './tests/e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? [['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: grafanaURL,
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
  ],
});
