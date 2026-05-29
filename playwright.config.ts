import { dirname } from 'node:path';
import { defineConfig, devices } from '@playwright/test';

const grafanaURL = process.env.GRAFANA_URL ?? 'http://localhost:3000';

export default defineConfig({
  testDir: dirname(new URL(import.meta.url).pathname) + '/tests/e2e',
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
