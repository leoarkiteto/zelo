import { allow, expect, STORAGE, test } from '../fixtures';

// Invoices and suppliers live in the "Finance" group of the sidebar, a native
// <details> that is only open on a page inside it. The syndic therefore looks
// at /finance (inside the group); the tenant looks at the dashboard and at
// their own finance page.

test.describe('syndic', () => {
  test.use({ storageState: STORAGE.syndic });

  test('sees the invoices and suppliers navigation links', async ({ page }) => {
    await page.goto('/finance');

    await expect(page.getByRole('link', { name: 'Invoices', exact: true })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Suppliers', exact: true })).toBeVisible();
  });

  test('can open the invoices and suppliers pages', async ({ page }) => {
    await page.goto('/invoices');
    await expect(page).toHaveURL(/\/invoices$/);
    await expect(page.getByRole('link', { name: 'Invoices', exact: true })).toHaveAttribute('aria-current', 'page');

    await page.goto('/suppliers');
    await expect(page).toHaveURL(/\/suppliers$/);
    await expect(page.getByRole('link', { name: 'Suppliers', exact: true })).toHaveAttribute('aria-current', 'page');
  });
});

test.describe('tenant', () => {
  test.use({ storageState: STORAGE.tenant });

  test('does not see the invoices and suppliers navigation links', async ({ page }) => {
    for (const path of ['/', '/finance/my-charges']) {
      await page.goto(path);
      // Positive control: the sidebar is rendered and the tenant is signed in.
      await expect(page.getByRole('link', { name: 'Dashboard', exact: true })).toBeVisible();

      await expect(page.getByRole('link', { name: 'Invoices', exact: true }), `Invoices link on ${path}`).toHaveCount(0);
      await expect(page.getByRole('link', { name: 'Suppliers', exact: true }), `Suppliers link on ${path}`).toHaveCount(0);
    }
  });

  test.describe('opening syndic-only invoice pages by URL', () => {
    // The 403 is the behaviour under test, declared to the guard. Lists of 2 or
    // more entries must be declared with allow(...): Playwright reads a bare
    // array of that size as a [value, options] fixture tuple.
    test.use({
      allowedHttpErrors: allow(
        { status: 403, url: /\/invoices$/ },
        { status: 403, url: /\/invoices\/new$/ },
        { status: 403, url: /\/suppliers$/ },
      ),
    });

    for (const path of ['/invoices', '/invoices/new', '/suppliers']) {
      test(`${path} answers 403 and shows no invoice content`, async ({ page }) => {
        const response = await page.goto(path);

        expect(response?.status()).toBe(403);
        await expect(page.getByText('you do not have access to this area')).toBeVisible();
        await expect(page.getByRole('heading', { name: 'Invoices', exact: true })).toHaveCount(0);
        await expect(page.getByRole('link', { name: 'New invoice' })).toHaveCount(0);
      });
    }
  });
});
