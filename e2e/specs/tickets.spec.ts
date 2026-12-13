import { collectOffences, expect, formatOffences, STORAGE, test, uniq } from '../fixtures';

// A member (the tenant, julia.rocha) opens a ticket; the syndic answers and
// closes it from the inbox, in a second browser context. The ticket title and
// the reply carry a unique suffix, so this spec can run in parallel with any other.
test.use({ storageState: STORAGE.tenant });

test('the syndic replies to and closes a ticket and the member sees both', async ({ page, browser }) => {
  const title = uniq('Chamado-Torneira');
  const reply = uniq('resposta-sindico');

  // The member opens the ticket.
  await page.goto('/tickets/new');
  await expect(page.getByRole('heading', { level: 1, name: 'Create a ticket' })).toBeVisible();
  await page.getByLabel('Title').fill(title);
  await page.getByLabel('Category').selectOption({ label: 'Repair request' });
  await page.getByLabel('Description').fill(`Ticket opened by the e2e suite (${title}).`);
  await page.getByRole('button', { name: 'Create ticket' }).click();
  await expect(page.getByText('Ticket created.')).toBeVisible();
  await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible();
  await expect(page.getByText('Open', { exact: true })).toBeVisible();
  const ticketUrl = page.url();

  // The syndic works in a second context, guarded like the member's page.
  const syndicContext = await browser.newContext({ storageState: STORAGE.syndic });
  try {
    const syndicPage = await syndicContext.newPage();
    const offences = await collectOffences(syndicPage);

    // The ticket is in the inbox, open.
    await syndicPage.goto('/tickets/inbox');
    const inboxRow = syndicPage.getByRole('row').filter({ has: syndicPage.getByRole('link', { name: title, exact: true }) });
    await expect(inboxRow).toHaveCount(1);
    await expect(inboxRow).toContainText('Open');

    // The syndic replies; the reply shows on the ticket and it stays open.
    await inboxRow.getByRole('link', { name: title, exact: true }).click();
    await expect(syndicPage.getByRole('heading', { level: 1, name: title })).toBeVisible();
    await syndicPage.getByRole('textbox', { name: 'Reply' }).fill(reply);
    await syndicPage.getByRole('button', { name: 'Send reply' }).click();
    await expect(syndicPage.getByText('Reply sent.')).toBeVisible();
    await expect(syndicPage.getByText(reply)).toBeVisible();

    // The member already sees the reply, and the ticket is still open.
    await page.goto(ticketUrl);
    await expect(page.getByText(reply)).toBeVisible();
    await expect(page.getByText('Open', { exact: true })).toBeVisible();

    // The syndic closes it: it leaves the open inbox and shows under Closed.
    await syndicPage.getByRole('button', { name: 'Close ticket' }).click();
    await expect(syndicPage.getByText('Ticket closed.')).toBeVisible();
    await expect(syndicPage.getByRole('link', { name: title, exact: true })).toHaveCount(0);
    await syndicPage.getByRole('link', { name: 'Closed', exact: true }).click();
    const closedRow = syndicPage.getByRole('row').filter({ has: syndicPage.getByRole('link', { name: title, exact: true }) });
    await expect(closedRow).toContainText('Closed');

    // The member sees the reply and the closed status, on the ticket and in their list.
    await page.goto(ticketUrl);
    await expect(page.getByText(reply)).toBeVisible();
    await expect(page.getByText('Closed', { exact: true })).toBeVisible();
    await expect(page.getByText('Open', { exact: true })).toBeHidden();
    await expect(page.getByRole('button', { name: 'Close ticket' })).toHaveCount(0);

    await page.goto('/tickets');
    const memberRow = page.getByRole('row').filter({ has: page.getByRole('link', { name: title, exact: true }) });
    await expect(memberRow).toHaveCount(1);
    await expect(memberRow).toContainText('Closed');

    expect(offences, formatOffences(offences)).toEqual([]);
  } finally {
    await syndicContext.close();
  }
});
