import { expect, STORAGE, test, USERS } from '../fixtures';

// Reuses the syndic storage state written by auth.setup.ts: no visit to /login.
test.use({ storageState: STORAGE.syndic });

test('opens the dashboard as the syndic without logging in', async ({ page }) => {
  await page.goto('/');
  await expect(page).not.toHaveURL(/\/login/);
  await expect(page.getByRole('link', { name: USERS.syndic.email })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();
});
