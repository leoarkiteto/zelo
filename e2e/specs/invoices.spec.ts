import { expect, STORAGE, test, uniq } from '../fixtures';

// The syndic owns the invoices module. Every supplier name and invoice number
// carries a unique suffix (invoices reject a repeated number per supplier), so
// the specs of this file can run in parallel with each other and with any other spec.
test.use({ storageState: STORAGE.syndic });

/**
 * A random Portuguese NIF with a valid mod-11 check digit. A PT supplier needs
 * a valid NIF and the condominium rejects a repeated one, so each supplier a
 * spec creates gets its own (8 random digits: collisions are negligible).
 */
function uniqNif(): string {
  const prefix = String(Math.floor(Math.random() * 1e8)).padStart(8, '0');
  let sum = 0;
  for (let i = 0; i < 8; i++) sum += Number(prefix[i]) * (9 - i);
  const check = 11 - (sum % 11);
  return prefix + String(check >= 10 ? 0 : check);
}

test('supplier search lists matches, selects one and reports no match', async ({ page }) => {
  const supplier = uniq('Forn-Pesquisa');
  const nif = uniqNif();

  // The supplier to find is registered through the Suppliers page.
  await page.goto('/suppliers/new');
  await page.getByLabel('Supplier name').fill(supplier);
  await page.getByLabel('Tax ID (NIF)').fill(nif);
  await page.getByRole('button', { name: 'Create supplier' }).click();
  await expect(page.getByText('Supplier created.')).toBeVisible();

  await page.goto('/invoices/new');
  const search = page.getByLabel('Find a supplier');
  await expect(page.getByText('No supplier selected.')).toBeVisible();

  // Results appear once the debounced request answers.
  await search.fill(supplier);
  const result = page.getByRole('button', { name: new RegExp(`^${supplier}\\b`) });
  await expect(result).toBeVisible();
  await expect(result).toContainText(nif);

  // Selecting swaps the selected-supplier summary in.
  await result.click();
  await expect(page.getByText('No supplier selected.')).toBeHidden();
  // Clearing the search empties the results, leaving the summary as the only mention.
  await search.fill('');
  await expect(result).toBeHidden();
  await expect(page.getByText(supplier, { exact: true })).toBeVisible();

  // A search with no match says so.
  await search.fill(uniq('nenhum-fornecedor'));
  await expect(page.getByText('No supplier found.')).toBeVisible();
});

test('syndic saves a draft, registers it and finds it in the filtered list', async ({ page }) => {
  const supplier = uniq('Forn-Fatura');
  const number = uniq('FT');
  const description = uniq('Compra');

  await page.goto('/invoices/new');
  await expect(page.getByRole('heading', { level: 1, name: 'New invoice' })).toBeVisible();

  // Inline supplier creation selects the new supplier on the form.
  await expect(page.getByText('No supplier selected.')).toBeVisible();
  await page.getByText('Register a new supplier', { exact: true }).click();
  await page.getByLabel('Supplier name').fill(supplier);
  await page.getByLabel('Tax ID (NIF)').fill(uniqNif());
  await page.getByRole('button', { name: 'Create and select supplier' }).click();
  await expect(page.getByText('No supplier selected.')).toBeHidden();
  await expect(page.getByText(supplier, { exact: true })).toBeVisible();

  // Identification, expense and one product line.
  await page.getByLabel('Document number').fill(number);
  await page.getByLabel('Issue date').fill('2026-03-10');
  const expense = page.getByRole('region', { name: /^Expense/ });
  await expense.getByLabel('Category').selectOption({ label: 'Maintenance' });
  await expense.getByLabel('Description').fill(description);
  const values = page.getByRole('region', { name: /^Amounts and taxes/ });
  const line = values.getByRole('row').filter({ has: page.getByLabel('Product', { exact: true }) });
  await line.getByLabel('Product', { exact: true }).fill('Tinta');
  await line.getByLabel('Quantity').fill('2');
  await line.getByLabel('Unit price').fill('50.00');

  // Save as a draft: it opens on the view page, still a draft.
  await page.getByRole('button', { name: 'Save draft' }).click();
  await expect(page.getByRole('heading', { level: 1, name: `Invoice ${number}` })).toBeVisible();
  await expect(page.getByText('Invoice saved.')).toBeVisible();
  await expect(page.getByText('Draft', { exact: true })).toBeVisible();

  // Register the draft from its edit form.
  await page.getByRole('link', { name: 'Edit' }).click();
  await expect(page.getByLabel('Document number')).toHaveValue(number);
  await page.getByRole('button', { name: 'Register invoice' }).click();
  await expect(page.getByRole('heading', { level: 1, name: `Invoice ${number}` })).toBeVisible();
  await expect(page.getByText('Invoice registered.')).toBeVisible();
  await expect(page.getByText('Draft', { exact: true })).toBeHidden();
  await expect(page.getByText('Pending', { exact: true })).toBeVisible();

  // Find it in the list with the filters.
  await page.goto('/invoices');
  const filters = page.getByRole('form', { name: 'Filter invoices' });
  await filters.getByLabel('Number').fill(number);
  await filters.getByLabel('Supplier').fill(supplier);
  await filters.getByRole('button', { name: 'Search' }).click();
  await expect(page).toHaveURL(/[?&]number=/);

  const row = page.getByRole('row').filter({ has: page.getByRole('link', { name: number, exact: true }) });
  await expect(row).toHaveCount(1);
  await expect(row).toContainText(supplier);
  await expect(row).toContainText('Pending');

  // A filter that does not match leaves the list without that invoice.
  await filters.getByLabel('Number').fill(uniq('outro-numero'));
  await filters.getByRole('button', { name: 'Search' }).click();
  await expect(page.getByRole('link', { name: number, exact: true })).toHaveCount(0);
  await expect(page.getByText('No invoices found')).toBeVisible();
});
