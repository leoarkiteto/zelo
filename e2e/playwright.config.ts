import * as path from 'node:path';
import { defineConfig, devices } from '@playwright/test';

// Run through `make e2e` / `make e2e-ui`: the Makefile defines the e2e
// environment (database, Redis, secrets), prepares zelo_e2e and builds bin/web.
const REPO_ROOT = path.resolve(__dirname, '..');
const PORT = 8090;
const BASE_URL = `http://localhost:${PORT}`;

// SESSION_SECRET and PASSWORD_PEPPER come from the Make target (test-only
// values); they are deliberately not duplicated here.
for (const name of ['SESSION_SECRET', 'PASSWORD_PEPPER']) {
  if (!process.env[name]) {
    throw new Error(`${name} is not set: run the suite with \`make e2e\` (or \`make e2e-ui\`), not with bare playwright.`);
  }
}

// Pass the app a complete, explicit environment so nothing inherited from the
// developer's shell can point it at the dev database or Redis DB 0.
const serverEnv: Record<string, string> = {};
for (const [key, value] of Object.entries(process.env)) {
  if (value !== undefined) serverEnv[key] = value;
}
Object.assign(serverEnv, {
  DATABASE_URL: process.env.E2E_DATABASE_URL ?? 'postgres://zelo:zelo@localhost:5432/zelo_e2e?sslmode=disable',
  REDIS_URL: process.env.E2E_REDIS_URL ?? 'redis://localhost:6379/15',
  HTTP_ADDR: `:${PORT}`,
  APP_ENV: 'development',
  UPLOAD_DIR: 'e2e/.uploads',
});

export default defineConfig({
  testDir: __dirname,
  outputDir: path.join(REPO_ROOT, 'test-results'),
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: [
    ['html', { outputFolder: path.join(REPO_ROOT, 'playwright-report'), open: 'never' }],
    ['list'],
  ],
  use: {
    baseURL: BASE_URL,
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'setup', testMatch: /.*\.setup\.ts/ },
    {
      name: 'chromium',
      testMatch: /specs\/.*\.spec\.ts/,
      use: { ...devices['Desktop Chrome'] },
      dependencies: ['setup'],
    },
  ],
  webServer: {
    // The app resolves migrations/, web/static and UPLOAD_DIR relative to its
    // working directory, so it must start from the repo root.
    command: './bin/web',
    cwd: REPO_ROOT,
    url: `${BASE_URL}/login`,
    reuseExistingServer: !process.env.CI,
    env: serverEnv,
    stderr: 'pipe',
  },
});
