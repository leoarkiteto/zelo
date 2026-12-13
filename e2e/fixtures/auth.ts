import { expect, type Page } from '@playwright/test';
import { SEED_PASSWORD } from './roles';

/**
 * Signs in through the real login form (with the real CSRF token) and waits
 * until the app has left /login. Anonymous pages are always English, so the
 * labels below are the English catalog values.
 */
export async function login(page: Page, email: string, password: string = SEED_PASSWORD): Promise<void> {
  await page.goto('/login');
  await page.getByLabel('Email').fill(email);
  // exact: the "Show password" toggle button also contains "Password".
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page).not.toHaveURL(/\/login(\?|$)/);
}
