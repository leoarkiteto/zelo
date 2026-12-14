import { expect, STORAGE, test } from '../fixtures';

// The finance list (syndic) is paginated 20 rows per page and no other spec
// writes to it, so page 1 can be compared with what the same test captured.
test.use({ storageState: STORAGE.syndic });

test('pagination links change the URL and the listed content, and back returns to page 1', async ({ page }) => {
  const pagination = (n: number) => page.getByRole('navigation', { name: new RegExp(`^Pagination, Page ${n} of \\d+$`) });
  // The table rows (header row included): their text is the listed content.
  const listedRows = () => page.getByRole('row').allInnerTexts();

  await page.goto('/finance');
  await expect(pagination(1)).toBeVisible();
  const page1Url = page.url();
  const page1Rows = await listedRows();
  expect(page1Rows.length, 'header plus data rows on page 1').toBeGreaterThan(2);

  // Page 1 has no previous page and is marked current.
  await expect(pagination(1).getByText('1', { exact: true })).toHaveAttribute('aria-current', 'page');

  // Next: the URL and the rows change.
  await pagination(1).getByRole('link', { name: 'Next', exact: true }).click();
  await expect(page).toHaveURL(/[?&]page=2(&|$)/);
  await expect(pagination(2)).toBeVisible();
  const page2Rows = await listedRows();
  expect(page2Rows).not.toEqual(page1Rows);
  // No row of page 1 reappears on page 2 (action buttons make rows unique per account).
  for (const row of page2Rows.slice(1)) {
    expect(page1Rows.slice(1), 'page 2 repeats a page 1 row').not.toContain(row);
  }
  await expect(pagination(2).getByText('2', { exact: true })).toHaveAttribute('aria-current', 'page');

  // Back: the previous URL and its content return.
  await page.goBack();
  await expect(page).toHaveURL(page1Url);
  await expect(pagination(1)).toBeVisible();
  expect(await listedRows()).toEqual(page1Rows);

  // Forward again, for completeness of the history.
  await page.goForward();
  await expect(page).toHaveURL(/[?&]page=2(&|$)/);
  await expect(pagination(2)).toBeVisible();
  expect(await listedRows()).toEqual(page2Rows);
});
