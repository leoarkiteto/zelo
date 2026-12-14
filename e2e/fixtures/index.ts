// Every spec imports from here, never from '@playwright/test' directly: `test`
// carries the global guard (see guard.ts).
export { test } from './guard';
export { expect } from '@playwright/test';
export type { Browser, Page } from '@playwright/test';
export type { AllowedHttpError, GuardOptions, Offence } from './guard';
export { allow, assertAllowLists, collectOffences, formatOffences } from './guard';
export { USERS, STORAGE, SEED_PASSWORD, BASE_URL } from './roles';
export type { Role } from './roles';
export { login } from './auth';

/**
 * A name unique per run, worker and call, for records a spec creates in the
 * shared seeded database: `<prefix>-<timestamp>-w<worker>-<random>`.
 */
export function uniq(prefix: string): string {
  const worker = process.env.TEST_WORKER_INDEX ?? '0';
  const random = Math.random().toString(36).slice(2, 8);
  return `${prefix}-${Date.now().toString(36)}-w${worker}-${random}`;
}
