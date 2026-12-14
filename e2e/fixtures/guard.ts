import { test as base, type Page } from '@playwright/test';

/** A response the test declares as expected: exact status plus a URL pattern. */
export type AllowedHttpError = { status: number; url: RegExp };

export type GuardOptions = {
  /** HTTP responses with status >= 400 this test expects. Empty by default. */
  allowedHttpErrors: AllowedHttpError[];
  /** Console errors (and uncaught page errors) this test expects, matched on their text. Empty by default. */
  allowedConsoleErrors: RegExp[];
};

export type OffenceKind = 'console' | 'pageerror' | 'http' | 'csp';

export type Offence = {
  kind: OffenceKind;
  /** Human-readable description, already containing the URL/status, console text or directive. */
  text: string;
};

/**
 * The one documented default of the guard. For every failed subresource
 * request Chromium logs "Failed to load resource: the server responded with a
 * status of N (...)" as a console error. The response listener already reports
 * (or, through allowedHttpErrors, allows) that same response, so counting the
 * console twin would make allowedHttpErrors impossible to use and every
 * offence double.
 */
export const NETWORK_LOG_MESSAGE = /Failed to load resource: the server responded with a status of \d+/;

/**
 * Builds the value for `test.use({ allowedHttpErrors })` and
 * `test.use({ allowedConsoleErrors })`. Playwright reads any array whose second
 * element is an object as a `[value, options]` fixture tuple, and a RegExp or
 * an `{ status, url }` entry is an object, so a bare list of 2 or more entries
 * is misparsed into its first entry. Returning the explicit tuple form avoids
 * that for any number of entries (0, 1, 2, 3+):
 *
 *   test.use({ allowedHttpErrors: allow({ status: 404, url: /\/a$/ }, { status: 500, url: /\/b$/ }) });
 *   test.use({ allowedConsoleErrors: allow(/first/, /second/) });
 */
export function allow<T>(...entries: T[]): [T[], { scope: 'test' }] {
  return [entries, { scope: 'test' }];
}

/**
 * Fails fast, with a message that names the fix, when an allow-list is not an
 * array: the symptom of a bare list of 2+ entries (or a lone RegExp/object)
 * handed to `test.use()` instead of `allow(...)`.
 */
export function assertAllowLists(options: Partial<Record<keyof GuardOptions, unknown>>): void {
  for (const name of ['allowedHttpErrors', 'allowedConsoleErrors'] as const) {
    const value = options[name];
    if (value !== undefined && !Array.isArray(value)) {
      throw new Error(
        `Guard: ${name} must be an array but test.use() delivered ${describeValue(value)}. ` +
          `Playwright reads a list of 2 or more entries as a [value, options] fixture tuple; ` +
          `declare it as test.use({ ${name}: allow(a, b) }) (import { allow } from '../fixtures').`,
      );
    }
  }
}

function describeValue(value: unknown): string {
  if (value instanceof RegExp) return `a single RegExp (${value})`;
  if (value === null) return 'null';
  return `a value of type ${typeof value}`;
}

let bindingCounter = 0;

/**
 * Starts collecting offences on `page` and returns the live list. Must be
 * called before the page's first navigation. Offences are:
 *  - console messages of type error (except NETWORK_LOG_MESSAGE and anything in allowedConsoleErrors),
 *  - uncaught page errors (also filtered by allowedConsoleErrors),
 *  - responses with status >= 400 not matched by allowedHttpErrors,
 *  - every `securitypolicyviolation` event (never allow-listable).
 *
 * The CSP event is captured in the page through page.exposeBinding plus
 * page.addInitScript, so it survives navigations and covers every frame.
 */
export async function collectOffences(page: Page, options: Partial<GuardOptions> = {}): Promise<Offence[]> {
  const allowedHttpErrors = options.allowedHttpErrors ?? [];
  const allowedConsoleErrors = options.allowedConsoleErrors ?? [];
  const offences: Offence[] = [];
  const isConsoleAllowed = (text: string) => allowedConsoleErrors.some((re) => re.test(text));

  page.on('console', (msg) => {
    if (msg.type() !== 'error') return;
    const text = msg.text();
    if (NETWORK_LOG_MESSAGE.test(text) || isConsoleAllowed(text)) return;
    const { url, lineNumber } = msg.location();
    offences.push({ kind: 'console', text: `console error: ${text}${url ? ` (${url}:${lineNumber})` : ''}` });
  });

  page.on('pageerror', (error) => {
    const text = error.stack || `${error.name}: ${error.message}`;
    if (isConsoleAllowed(text) || isConsoleAllowed(error.message)) return;
    offences.push({ kind: 'pageerror', text: `uncaught page error: ${text}` });
  });

  page.on('response', (response) => {
    const status = response.status();
    if (status < 400) return;
    const url = response.url();
    if (allowedHttpErrors.some((allowed) => allowed.status === status && allowed.url.test(url))) return;
    offences.push({ kind: 'http', text: `HTTP ${status} ${response.request().method()} ${url}` });
  });

  // A unique binding name per call lets several collectors share one page.
  const binding = `__e2eGuardCsp${bindingCounter++}`;
  await page.exposeBinding(binding, (_source, violation: CspViolation) => {
    offences.push({
      kind: 'csp',
      text:
        `CSP violation: directive ${violation.violatedDirective}` +
        ` (effective ${violation.effectiveDirective}), blocked ${violation.blockedURI || 'inline'}` +
        ` on ${violation.documentURI}`,
    });
  });
  await page.addInitScript((name: string) => {
    document.addEventListener(
      'securitypolicyviolation',
      (event) => {
        (window as unknown as Record<string, (v: unknown) => void>)[name]({
          violatedDirective: event.violatedDirective,
          effectiveDirective: event.effectiveDirective,
          blockedURI: event.blockedURI,
          documentURI: event.documentURI,
        });
      },
      true,
    );
  }, binding);

  return offences;
}

type CspViolation = {
  violatedDirective: string;
  effectiveDirective: string;
  blockedURI: string;
  documentURI: string;
};

/** Renders a list of offences as the failure message of the guard ('' when there are none). */
export function formatOffences(offences: readonly Offence[]): string {
  if (offences.length === 0) return '';
  const lines = offences.map((offence, i) => `  ${i + 1}. ${offence.text}`);
  return `Guard: ${offences.length} offence(s) during the test:\n${lines.join('\n')}`;
}

/**
 * `test` with the global guard. The auto fixture `guard` runs for every test
 * (it needs no mention in the test signature) and, after the test body and
 * its other fixtures finished using the page, fails the test with the
 * formatted offences. Declare expected noise per test or per file, through
 * allow(...) (a bare array breaks from 2 entries on, see allow):
 *
 *   test.use({ allowedHttpErrors: allow({ status: 404, url: /\/nope$/ }) });
 */
export const test = base.extend<GuardOptions & { guard: void }>({
  allowedHttpErrors: [[], { option: true }],
  allowedConsoleErrors: [[], { option: true }],
  guard: [
    async ({ page, allowedHttpErrors, allowedConsoleErrors }, use) => {
      assertAllowLists({ allowedHttpErrors, allowedConsoleErrors });
      const offences = await collectOffences(page, { allowedHttpErrors, allowedConsoleErrors });
      await use();
      if (offences.length > 0) {
        throw new Error(formatOffences(offences));
      }
    },
    { auto: true },
  ],
});
