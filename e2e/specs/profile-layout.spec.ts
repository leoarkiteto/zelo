import { expect, STORAGE, test } from '../fixtures';

// Read-only: it never switches the language, so it can share a role session.
test.use({ storageState: STORAGE.owner });

const LAYOUTS = [
  { name: 'desktop', width: 1280, perRow: [3] },
  { name: 'smallest desktop (lg)', width: 1024, perRow: [3] },
  { name: 'just below desktop', width: 1023, perRow: [2, 1] },
  { name: 'mobile', width: 375, perRow: [1, 1, 1] },
];

for (const { name, width, perRow } of LAYOUTS) {
  test(`language options per row on ${name} (${width}px): ${perRow.join(' + ')}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto('/profile');

    const options = page.locator('label[for^="language-"]');
    await expect(options).toHaveCount(3);

    const tops = await options.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().top)));
    const rows = [...new Set(tops)].map((top) => tops.filter((t) => t === top).length);
    expect(rows).toEqual(perRow);

    // A text range has one client rect per line: the label text does not wrap
    // inside its option.
    const lines = await options.evaluateAll((els) =>
      els.map((el) => {
        const range = document.createRange();
        range.selectNodeContents(el.querySelectorAll('span')[1]);
        return range.getClientRects().length;
      }),
    );
    expect(lines).toEqual([1, 1, 1]);
  });
}
