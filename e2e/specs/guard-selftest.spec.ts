import type { Browser, Page } from '../fixtures';
import { BASE_URL, allow, assertAllowLists, collectOffences, expect, formatOffences, test } from '../fixtures';

// Permanent self-test of the guard (fixtures/guard.ts). It never changes the
// app: page.route serves synthetic same-origin pages under /__e2e/, so the
// guard listeners apply exactly as in a real spec.
//
//  - test.fail() cases: the guard must fail the test. Each isolates ONE path.
//  - normal cases: the exported collector/formatter must name what happened.

const CONSOLE_TEXT = 'guard-selftest: deliberate console error';
const PAGE = {
  console: `${BASE_URL}/__e2e/console`,
  serverError: `${BASE_URL}/__e2e/server-error`,
  fetch500: `${BASE_URL}/__e2e/fetch-500`,
  csp: `${BASE_URL}/__e2e/csp`,
};

const html = (body: string) => `<!doctype html><html><head><title>guard</title></head><body>${body}</body></html>`;

/** Serves the synthetic pages; nothing here reaches the real server. */
async function serveSyntheticPages(page: Page): Promise<void> {
  await page.route(`${BASE_URL}/__e2e/**`, async (route) => {
    switch (new URL(route.request().url()).pathname) {
      // Logs a console error and nothing else (no failed request).
      case '/__e2e/console':
        return route.fulfill({
          contentType: 'text/html',
          body: html(`<script>console.error(${JSON.stringify(CONSOLE_TEXT)}); document.body.dataset.done = '1';</script>`),
        });
      // The undeclared 500 itself.
      case '/__e2e/server-error':
        return route.fulfill({ status: 500, contentType: 'text/plain', body: 'boom' });
      // A page that fetches the 500, like an HTMX request would. It logs no
      // console.error of its own: the only console noise is Chromium's network log.
      case '/__e2e/fetch-500':
        return route.fulfill({
          contentType: 'text/html',
          body: html(
            `<script>fetch('/__e2e/server-error').then(() => { document.body.dataset.done = '1'; });</script>`,
          ),
        });
      // Blocks its own inline script with a CSP header.
      case '/__e2e/csp':
        return route.fulfill({
          contentType: 'text/html',
          headers: { 'Content-Security-Policy': "script-src 'self'" },
          body: html(`<script>document.body.dataset.done = '1';</script>`),
        });
      default:
        return route.fulfill({ status: 404, contentType: 'text/plain', body: 'unknown synthetic page' });
    }
  });
}

/** A page outside the auto guard, observed only through the exported collector. */
async function unguardedPage(browser: Browser): Promise<{ page: Page; close: () => Promise<void> }> {
  const context = await browser.newContext();
  const page = await context.newPage();
  await serveSyntheticPages(page);
  return { page, close: () => context.close() };
}

test.describe('guard fails the test (expected failures)', () => {
  test('console error only', async ({ page }) => {
    test.fail();
    await serveSyntheticPages(page);
    await page.goto(PAGE.console);
    await expect(page.locator('body')).toHaveAttribute('data-done', '1');
  });

  // Relies on the documented default (Chromium's "Failed to load resource"
  // console twin is ignored), so only the response listener can fail it.
  test('undeclared 500 only', async ({ page }) => {
    test.fail();
    await serveSyntheticPages(page);
    await page.goto(PAGE.fetch500);
    await expect(page.locator('body')).toHaveAttribute('data-done', '1');
  });

  // Chromium also logs the violation as a console error; declaring it leaves
  // only the securitypolicyviolation listener able to fail this test.
  test.describe('csp', () => {
    test.use({ allowedConsoleErrors: [/Content Security Policy/] });

    test('CSP violation only', async ({ page }) => {
      test.fail();
      await serveSyntheticPages(page);
      // A second collector on the same page receives the event right after the
      // guard's own, so waiting on it means the guard has seen the violation too.
      const probe = await collectOffences(page, { allowedConsoleErrors: [/Content Security Policy/] });
      await page.goto(PAGE.csp);
      await expect.poll(() => probe.filter((o) => o.kind === 'csp').length).toBeGreaterThan(0);
    });
  });

  // allow(...) must not turn into "allow everything": entries that match
  // neither the 500 nor the console error still leave both as offences.
  test.describe('allow(...) entries that do not match', () => {
    test.use({
      allowedHttpErrors: allow({ status: 404, url: /server-error$/ }, { status: 500, url: /somewhere-else$/ }),
      allowedConsoleErrors: allow(/something else/, /entirely different/),
    });

    test('undeclared 500 still fails', async ({ page }) => {
      test.fail();
      await serveSyntheticPages(page);
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });

    test('undeclared console error still fails', async ({ page }) => {
      test.fail();
      await serveSyntheticPages(page);
      await page.goto(PAGE.console);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  // Playwright reads an array whose second element is an object as a
  // [value, options] fixture tuple, so a bare list of 2+ entries is misparsed
  // into its first entry. The pages below are clean on purpose: without the
  // guard's shape check nothing would fail, and each test would be reported as
  // "expected to fail, but passed". The guard throws while its fixture is set
  // up, before any test body runs, so test.fail() is declared on the describe
  // (a call inside the body would never be reached).
  test.describe('allow-list passed as a bare array of 2+ entries', () => {
    test.describe('allowedConsoleErrors', () => {
      test.fail();
      test.use({ allowedConsoleErrors: [/first/, /second/] });

      test('fails immediately instead of silently passing', async ({ page }) => {
        await page.goto('about:blank');
      });
    });

    test.describe('allowedHttpErrors', () => {
      test.fail();
      test.use({ allowedHttpErrors: [{ status: 404, url: /first$/ }, { status: 500, url: /second$/ }] });

      test('fails immediately instead of silently passing', async ({ page }) => {
        await page.goto('about:blank');
      });
    });
  });
});

test.describe('guard reports what happened (collector and formatter)', () => {
  test('console error: the text is named', async ({ browser }) => {
    const { page, close } = await unguardedPage(browser);
    try {
      const offences = await collectOffences(page);
      await page.goto(PAGE.console);
      await expect.poll(() => offences.length).toBeGreaterThan(0);
      expect(offences.map((o) => o.kind)).toEqual(['console']);
      expect(formatOffences(offences)).toContain(CONSOLE_TEXT);
    } finally {
      await close();
    }
  });

  test('undeclared 500: the URL and the status are named, once', async ({ browser }) => {
    const { page, close } = await unguardedPage(browser);
    try {
      const offences = await collectOffences(page);
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
      // Exactly one offence: Chromium's console twin of the 500 is ignored by default.
      expect(offences.map((o) => o.kind)).toEqual(['http']);
      const message = formatOffences(offences);
      expect(message).toContain('500');
      expect(message).toContain(PAGE.serverError);
    } finally {
      await close();
    }
  });

  test('CSP violation: the listener fires and the directive is named', async ({ browser }) => {
    const { page, close } = await unguardedPage(browser);
    try {
      const offences = await collectOffences(page);
      await page.goto(PAGE.csp);
      await expect.poll(() => offences.filter((o) => o.kind === 'csp').length).toBe(1);
      const message = formatOffences(offences.filter((o) => o.kind === 'csp'));
      expect(message).toContain('script-src');
      expect(message).toContain(PAGE.csp);
    } finally {
      await close();
    }
  });

  test('allow-lists only cover their own status and URL', async ({ browser }) => {
    const { page, close } = await unguardedPage(browser);
    try {
      const offences = await collectOffences(page, {
        allowedHttpErrors: [
          { status: 404, url: /server-error/ }, // right URL, wrong status
          { status: 500, url: /somewhere-else/ }, // right status, wrong URL
        ],
        allowedConsoleErrors: [/something else entirely/],
      });
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
      expect(offences.map((o) => o.kind)).toEqual(['http']);
    } finally {
      await close();
    }
  });

  test('no offences: the formatter returns an empty message', () => {
    expect(formatOffences([])).toBe('');
  });
});

test.describe('allow-list helpers', () => {
  test('allow(...) returns the explicit fixture tuple for any number of entries', () => {
    const [a, b, c] = [/a/, /b/, /c/];
    expect(allow()).toEqual([[], { scope: 'test' }]);
    expect(allow(a)).toEqual([[a], { scope: 'test' }]);
    expect(allow(a, b)).toEqual([[a, b], { scope: 'test' }]);
    expect(allow(a, b, c)).toEqual([[a, b, c], { scope: 'test' }]);
  });

  test('a non-array allow-list is rejected with a message that names allow(...)', () => {
    // What test.use({ allowedConsoleErrors: [/a/, /b/] }) delivers after Playwright's tuple misparse.
    expect(() => assertAllowLists({ allowedConsoleErrors: /a/ })).toThrow(/allowedConsoleErrors must be an array.*allow\(a, b\)/);
    // The same for an { status, url } entry.
    expect(() => assertAllowLists({ allowedHttpErrors: { status: 500, url: /a/ } })).toThrow(
      /allowedHttpErrors must be an array.*allow\(a, b\)/,
    );
    expect(() => assertAllowLists({ allowedHttpErrors: null })).toThrow(/allowedHttpErrors must be an array/);
  });

  test('arrays (also empty) and an unset allow-list are accepted', () => {
    expect(() => assertAllowLists({})).not.toThrow();
    expect(() => assertAllowLists({ allowedHttpErrors: [], allowedConsoleErrors: [] })).not.toThrow();
    expect(() => assertAllowLists({ allowedHttpErrors: [{ status: 404, url: /a/ }], allowedConsoleErrors: [/a/] })).not.toThrow();
  });
});

test.describe('declared noise passes the guard', () => {
  test.describe('500 declared through allowedHttpErrors', () => {
    test.use({ allowedHttpErrors: [{ status: 500, url: /\/__e2e\/server-error$/ }] });

    test('the declared 500 does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  test.describe('console error declared through allowedConsoleErrors', () => {
    test.use({ allowedConsoleErrors: [/deliberate console error/] });

    test('the declared console error does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.console);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  // Two or more entries only work through allow(...) (see fixtures/guard.ts).
  test.describe('two HTTP errors declared through allow(...)', () => {
    test.use({
      allowedHttpErrors: allow({ status: 404, url: /\/__e2e\/nope$/ }, { status: 500, url: /\/__e2e\/server-error$/ }),
    });

    test('the 500 matching the second entry does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  test.describe('two console patterns declared through allow(...)', () => {
    test.use({ allowedConsoleErrors: allow(/something unrelated/, /deliberate console error/) });

    test('the console error matching the second pattern does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.console);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  test.describe('three console patterns declared through allow(...)', () => {
    test.use({ allowedConsoleErrors: allow(/unrelated one/, /unrelated two/, /deliberate console error/) });

    test('the console error matching the third pattern does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.console);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });

  test.describe('a single entry declared through allow(...)', () => {
    test.use({ allowedHttpErrors: allow({ status: 500, url: /\/__e2e\/server-error$/ }) });

    test('the declared 500 does not fail the test', async ({ page }) => {
      await serveSyntheticPages(page);
      await page.goto(PAGE.fetch500);
      await expect(page.locator('body')).toHaveAttribute('data-done', '1');
    });
  });
});
