import { collectOffences, expect, formatOffences, STORAGE, test, uniq } from '../fixtures';

// A member (the owner, carla.pereira) recommends a professional; the syndic
// moderates the listing (the directory's moderation is editing and deleting a
// member's listing) in a second browser context. Every listing carries a unique
// name and phone number (a repeated phone asks for a confirmation), so this
// spec can run in parallel with any other.
test.use({ storageState: STORAGE.owner });

/** A unique, valid phone number (11 digits): a repeated one makes the form ask for a confirmation. */
function uniqPhone(): string {
  const digits = String(Math.floor(Math.random() * 1e8)).padStart(8, '0');
  return `+55 11 9${digits}`;
}

test('the member sees a listing the syndic edited and then deleted', async ({ page, browser }) => {
  const name = uniq('Prof-Diretorio');
  const phone = uniqPhone();
  const memberNotes = uniq('nota-morador');
  const moderatedNotes = uniq('moderado-pelo-sindico');

  // The member recommends a professional.
  await page.goto('/directory/new');
  await expect(page.getByRole('heading', { level: 1, name: 'Recommend a professional' })).toBeVisible();
  await page.getByLabel('Professional name').fill(name);
  await page.getByLabel('Category').selectOption({ label: 'Plumbing' });
  await page.getByLabel('Phone number').fill(phone);
  await page.getByLabel('Notes (optional)').fill(memberNotes);
  await page.getByRole('button', { name: 'Add to directory' }).click();
  await expect(page.getByText('Listing added to the directory.')).toBeVisible();

  // The listing is found by searching its unique name, with the member's notes
  // and without moderation actions (those are for the syndic).
  const search = async (target: typeof page) => {
    await target.goto(`/directory?q=${encodeURIComponent(name)}`);
    return target.getByRole('row').filter({ hasText: name });
  };
  const memberRow = await search(page);
  await expect(memberRow).toHaveCount(1);
  await expect(memberRow).toContainText(memberNotes);
  await expect(memberRow.getByRole('link', { name: 'Edit' })).toHaveCount(0);

  // The syndic works in a second context, guarded like the member's page.
  const syndicContext = await browser.newContext({ storageState: STORAGE.syndic });
  try {
    const syndicPage = await syndicContext.newPage();
    const offences = await collectOffences(syndicPage);

    // Moderation 1: the syndic edits the listing and leaves a moderation note.
    const syndicRow = await search(syndicPage);
    await expect(syndicRow).toHaveCount(1);
    await syndicRow.getByRole('link', { name: 'Edit' }).click();
    await expect(syndicPage.getByRole('heading', { level: 1, name: 'Edit listing' })).toBeVisible();
    await expect(syndicPage.getByLabel('Professional name')).toHaveValue(name);
    await syndicPage.getByLabel('Notes (optional)').fill(moderatedNotes);
    await syndicPage.getByRole('button', { name: 'Save changes' }).click();
    await expect(syndicPage.getByText('Listing updated.')).toBeVisible();

    // The member sees the moderated state: the new notes replaced their own.
    const moderatedRow = await search(page);
    await expect(moderatedRow).toHaveCount(1);
    await expect(moderatedRow).toContainText(moderatedNotes);
    await expect(moderatedRow).not.toContainText(memberNotes);

    // Moderation 2: the syndic deletes the listing after confirming.
    const toDelete = await search(syndicPage);
    await toDelete.getByRole('link', { name: 'Delete' }).click();
    await expect(syndicPage.getByRole('heading', { level: 1, name: 'Delete listing' })).toBeVisible();
    await syndicPage.getByRole('button', { name: 'Delete listing' }).click();
    await expect(syndicPage.getByText('Listing deleted.')).toBeVisible();

    // The member no longer sees it.
    const goneRow = await search(page);
    await expect(goneRow).toHaveCount(0);
    await expect(page.getByText('No listings found')).toBeVisible();

    expect(offences, formatOffences(offences)).toEqual([]);
  } finally {
    await syndicContext.close();
  }
});
