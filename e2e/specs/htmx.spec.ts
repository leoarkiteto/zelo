import { expect, STORAGE, test } from '../fixtures';

// The finance overview is read-only and the syndic's dashboard shows both
// lazy panels, so this spec creates nothing and can run in parallel with any other.
test.use({ storageState: STORAGE.syndic });

// A window property set before an interaction survives only if the document is
// not reloaded or replaced: it proves the page was swapped in place.
const WINDOW_MARKER = '__e2eNoFullNavigation';

test('changing the finance period swaps only the overview panel, in place', async ({ page }) => {
  await page.goto('/finance/overview');

  const overview = page.getByRole('region', { name: 'Financial panel' });
  const period = overview.getByLabel('Period', { exact: true });
  await expect(overview).toBeVisible();

  // Pick a period the panel is not showing: the seeded history has settlement years.
  const options = await period.getByRole('option').evaluateAll((els) =>
    els.map((el) => ({ value: (el as HTMLOptionElement).value, selected: (el as HTMLOptionElement).selected })),
  );
  const target = options.find((o) => o.value !== '' && !o.selected);
  expect(target, 'the period select offers a year besides the one shown').toBeDefined();

  // Marks: a window property (full navigation), the page heading outside the
  // panel (partial swap) and the panel node itself (it must be replaced).
  const urlBefore = page.url();
  const heading = page.getByRole('heading', { level: 1, name: 'Financial panel' });
  await expect(heading).toBeVisible();
  await page.evaluate((key) => ((window as unknown as Record<string, unknown>)[key] = true), WINDOW_MARKER);
  await heading.evaluate((el) => el.setAttribute('data-e2e-outside', 'kept'));
  await overview.evaluate((el) => el.setAttribute('data-e2e-old-panel', 'yes'));

  const swapped = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/finance/overview' && r.url().includes(`period=${target!.value}`) && r.request().method() === 'GET',
  );
  await period.selectOption(target!.value);
  expect((await swapped).status()).toBe(200);

  // The panel is a new node showing the chosen period; nothing else changed.
  await expect(overview).not.toHaveAttribute('data-e2e-old-panel', 'yes');
  await expect(overview.getByLabel('Period', { exact: true })).toHaveValue(target!.value);
  await expect(overview.getByRole('button', { name: 'Apply' })).toBeVisible();
  await expect(heading).toHaveAttribute('data-e2e-outside', 'kept');
  expect(page.url()).toBe(urlBefore);
  expect(await page.evaluate((key) => (window as unknown as Record<string, unknown>)[key], WINDOW_MARKER)).toBe(true);

  // Going back to the default period swaps the panel the same way.
  await overview.evaluate((el) => el.setAttribute('data-e2e-old-panel', 'yes'));
  const reapplied = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/finance/overview' && r.request().method() === 'GET' && !r.url().includes(`period=${target!.value}`),
  );
  await overview.getByLabel('Period', { exact: true }).selectOption({ label: 'Last 12 months' });
  expect((await reapplied).status()).toBe(200);
  await expect(overview).not.toHaveAttribute('data-e2e-old-panel', 'yes');
  await expect(overview.getByLabel('Period', { exact: true })).toHaveValue('');
  await expect(heading).toHaveAttribute('data-e2e-outside', 'kept');
  expect(page.url()).toBe(urlBefore);
  expect(await page.evaluate((key) => (window as unknown as Record<string, unknown>)[key], WINDOW_MARKER)).toBe(true);
});

test('the home dashboard replaces both lazy placeholders with the real panels', async ({ page }) => {
  await page.goto('/');

  // Whatever the load timing, both real panels must end up on the page ...
  const overview = page.getByRole('region', { name: 'Financial panel' });
  const quotas = page.getByRole('region', { name: 'Condo fees' });
  await expect(overview).toBeVisible();
  await expect(quotas).toBeVisible();

  // ... with their real content (the period form and the KPIs) ...
  await expect(overview.getByLabel('Period', { exact: true })).toBeVisible();
  await expect(overview.getByRole('button', { name: 'Apply' })).toBeVisible();
  await expect(overview.getByRole('heading', { name: 'Expected this month' })).toBeVisible();

  // ... and the placeholders' loading text gone.
  await expect(page.getByText('Loading the financial panel…')).toHaveCount(0);
  await expect(page.getByText('Loading condo fees…')).toHaveCount(0);
});
