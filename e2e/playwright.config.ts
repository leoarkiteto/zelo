import * as path from 'node:path';
import { defineConfig, devices } from '@playwright/test';
import { requireEnv } from './fixtures/env';

// Run through `make e2e` / `make e2e-ui`: the Makefile defines the e2e
// environment (database, Redis, secrets), prepares the e2e database and builds bin/web.
const REPO_ROOT = path.resolve(__dirname, '..');

// Every value below comes from the Make target (the single source of the e2e
// defaults, including the test-only secrets); none is duplicated here.
const BASE_URL = requireEnv('E2E_BASE_URL');
const PORT = requireEnv('E2E_PORT');
const DATABASE_URL = requireEnv('E2E_DATABASE_URL');
const REDIS_URL = requireEnv('E2E_REDIS_URL');
requireEnv('SESSION_SECRET');
requireEnv('PASSWORD_PEPPER');

// Pass the app a complete, explicit environment so nothing inherited from the
// developer's shell can point it at the dev database or Redis DB 0.
const serverEnv: Record<string, string> = {};
for (const [key, value] of Object.entries(process.env)) {
  if (value !== undefined) serverEnv[key] = value;
}
Object.assign(serverEnv, {
  DATABASE_URL,
  REDIS_URL,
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
