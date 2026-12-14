import { expect, login, test, USERS } from '../fixtures';

type Page = Parameters<typeof login>[0];

// The only spec that mutates a seeded user: ana.costa (reserved for it, see
// USERS.language). It signs in itself in a fresh context, never through a
// shared role storage state, and always leaves her in English.
test.use({ storageState: { cookies: [], origins: [] } });

// The user's language is server-side state, so two copies of this test running
// at once would flip it under each other. This file holds a single test and
// nothing else touches ana.costa, so a normal run never overlaps. Running it
// with --repeat-each > 1 is not supported (repeats run in parallel workers); if
// a second test is added here, put test.describe.configure({ mode: 'serial' })
// at the top of the file.

// A window property set before an interaction survives only if the document is
// not reloaded or replaced: it proves the language changed in place.
const WINDOW_MARKER = '__e2eNoFullNavigation';

// Each radio's accessible name ends with a check-mark glyph, so names are
// matched by prefix. The English radio is named "English" or, once the UI is in
// Portuguese, "Inglês".
const ENGLISH = /^(English|Inglês)/;
const PORTUGUESE_BR = /^Português \(BR\)/;
// The label text of each option (the English one is localized with the UI).
const PORTUGUESE_BR_LABEL = 'Português (BR)';
const ENGLISH_LABEL = /^(English|Inglês)$/;

/**
 * Picks a language by clicking its label text and waits for the htmx request
 * that saves it. The radio itself is visually hidden (sr-only), so Playwright
 * cannot click it; its label is what a user clicks.
 */
async function chooseLanguage(page: Page, label: string | RegExp): Promise<void> {
  const saved = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/profile/language' && r.request().method() === 'POST',
  );
  await page.getByText(label, { exact: typeof label === 'string' }).click();
  expect((await saved).status()).toBe(200);
}

test('switching language updates the UI in place and persists across sign-out and sign-in', async ({ page }) => {
  await login(page, USERS.language.email);
  await page.goto('/profile');

  // Robust against a previous run that left her in Portuguese.
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(/^(Profile|Perfil)$/);
  if (!(await page.getByRole('radio', { name: ENGLISH }).isChecked())) {
    await chooseLanguage(page, ENGLISH_LABEL);
  }
  try {
    await expect(page.getByRole('heading', { level: 1, name: 'Profile' })).toBeVisible();
    await expect(page.getByRole('radio', { name: ENGLISH })).toBeChecked();
    await expect(page.getByRole('link', { name: 'Dashboard' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();

    // English to Portuguese: the page text changes without a navigation.
    const urlBefore = page.url();
    await page.evaluate((key) => ((window as unknown as Record<string, unknown>)[key] = true), WINDOW_MARKER);
    await chooseLanguage(page, PORTUGUESE_BR_LABEL);

    await expect(page.getByRole('heading', { level: 1, name: 'Perfil' })).toBeVisible();
    await expect(page.getByRole('heading', { level: 2, name: 'Idioma da interface' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Painel' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sair' })).toBeVisible();
    await expect(page.getByRole('radio', { name: PORTUGUESE_BR })).toBeChecked();
    await expect(page.getByRole('radio', { name: ENGLISH })).not.toBeChecked();
    await expect(page.getByRole('heading', { level: 1, name: 'Profile' })).toHaveCount(0);
    expect(page.url()).toBe(urlBefore);
    expect(await page.evaluate((key) => (window as unknown as Record<string, unknown>)[key], WINDOW_MARKER)).toBe(true);

    // The preference lives on the account: it survives signing out and in.
    // Sign-out and the login page itself are always English.
    await page.getByRole('button', { name: 'Sair' }).click();
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();

    await login(page, USERS.language.email);
    await expect(page.getByRole('link', { name: 'Painel' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sair' })).toBeVisible();
    await page.goto('/profile');
    await expect(page.getByRole('heading', { level: 1, name: 'Perfil' })).toBeVisible();
    await expect(page.getByRole('radio', { name: PORTUGUESE_BR })).toBeChecked();

    // Back to English, again in place, restoring the English UI.
    await page.evaluate((key) => ((window as unknown as Record<string, unknown>)[key] = true), WINDOW_MARKER);
    await chooseLanguage(page, ENGLISH_LABEL);

    await expect(page.getByRole('heading', { level: 1, name: 'Profile' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Dashboard' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();
    await expect(page.getByRole('radio', { name: ENGLISH })).toBeChecked();
    await expect(page.getByRole('radio', { name: PORTUGUESE_BR })).not.toBeChecked();
    expect(await page.evaluate((key) => (window as unknown as Record<string, unknown>)[key], WINDOW_MARKER)).toBe(true);

    // The same language coming back: Português again, in place, is checked.
    await chooseLanguage(page, PORTUGUESE_BR_LABEL);
    await expect(page.getByRole('heading', { level: 1, name: 'Perfil' })).toBeVisible();
    await expect(page.getByRole('radio', { name: PORTUGUESE_BR })).toBeChecked();
    await expect(page.getByRole('radio', { name: ENGLISH })).not.toBeChecked();
    expect(await page.evaluate((key) => (window as unknown as Record<string, unknown>)[key], WINDOW_MARKER)).toBe(true);
  } finally {
    // Leave the reserved user in English even when an assertion above failed.
    const english = page.getByRole('radio', { name: ENGLISH });
    if (!page.isClosed() && !(await english.isChecked({ timeout: 2000 }).catch(() => true))) {
      await chooseLanguage(page, ENGLISH_LABEL).catch(() => undefined);
    }
  }
});
