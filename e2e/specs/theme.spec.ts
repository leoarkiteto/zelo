import { allow, BASE_URL, expect, login, SEED_PASSWORD, STORAGE, test } from '../fixtures';

type Page = Parameters<typeof login>[0];

// Dark/light theme in a real browser. The theme is a cookie (zelo_theme) that
// the server turns into <html data-theme>; CSS maps it to color-scheme and
// every colour token is a light-dark() pair. Nothing is stored on the account,
// so every test below keeps its state in its own browser context.
//
// Users: the role users (syndic, tenant) are only read through their stored
// sessions: choosing a theme changes a cookie of the test's own context, never
// the shared storage-state file. The two tests that sign in themselves use
// seeded users that no other spec touches: maria.oliveira (AC-2, sign-out; a
// session of her own is created and destroyed) and pedro.lima (AC-9, the only
// one whose account language changes, always restored in a finally).
const SIGN_OUT_USER = 'maria.oliveira@example.com';
const LANGUAGE_USER = 'pedro.lima@example.com';

const COOKIE = 'zelo_theme';

// Which page-wide colours does the browser actually paint? Computed colours
// can come back as oklch(), color() or rgb(), so everything is converted by
// painting it on a 1x1 canvas (see colorsOf and the checker below).
type Colors = { bg: number; fg: number; scheme: string; dataTheme: string | null };

/** Relative luminance (0 dark .. 1 light) of the page background and the body text, plus color-scheme. */
async function colorsOf(page: Page): Promise<Colors> {
  return page.evaluate(() => {
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = 1;
    const ctx = canvas.getContext('2d', { willReadFrequently: true })!;
    const lum = (css: string): number => {
      ctx.clearRect(0, 0, 1, 1);
      ctx.fillStyle = css;
      ctx.fillRect(0, 0, 1, 1);
      const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data;
      const lin = (v: number) => {
        const s = v / 255;
        return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
      };
      return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
    };
    const body = getComputedStyle(document.body);
    return {
      bg: lum(body.backgroundColor),
      fg: lum(body.color),
      scheme: getComputedStyle(document.documentElement).colorScheme,
      dataTheme: document.documentElement.getAttribute('data-theme'),
    };
  });
}

async function expectDark(page: Page, label = ''): Promise<void> {
  await expect
    .poll(async () => (await colorsOf(page)).bg, { message: `${label} page background is dark` })
    .toBeLessThan(0.1);
  const c = await colorsOf(page);
  expect(c.fg, `${label} body text is light on the dark page`).toBeGreaterThan(0.5);
}

async function expectLight(page: Page, label = ''): Promise<void> {
  await expect
    .poll(async () => (await colorsOf(page)).bg, { message: `${label} page background is light` })
    .toBeGreaterThan(0.6);
  const c = await colorsOf(page);
  expect(c.fg, `${label} body text is dark on the light page`).toBeLessThan(0.1);
}

/** Submits one Appearance button (locale independent) and waits for the reloaded /profile. */
async function chooseTheme(page: Page, value: 'light' | 'dark' | 'system'): Promise<void> {
  await Promise.all([
    page.waitForURL(/\/profile$/),
    page.locator(`button[name="theme"][value="${value}"]`).click(),
  ]);
  await expect(page.locator(`button[name="theme"][value="${value}"]`)).toHaveAttribute('aria-pressed', 'true');
}

async function expectOnlyPressed(page: Page, value: 'light' | 'dark' | 'system'): Promise<void> {
  for (const v of ['light', 'dark', 'system']) {
    await expect(page.locator(`button[name="theme"][value="${v}"]`), `${v} button`).toHaveAttribute(
      'aria-pressed',
      v === value ? 'true' : 'false',
    );
  }
}

// ---------------------------------------------------------------------------
// Contrast checker (runs inside the page).
// ---------------------------------------------------------------------------

type Failure = { page: string; element: string; text: string; fg: string; bg: string; ratio: number; required: number };
type ContrastResult = { checked: number; failures: Failure[]; skipped: Record<string, number> };

/**
 * For each visible element with its own non-blank text (and each filled input
 * value / placeholder), takes the computed text colour (SVG: fill) and the
 * nearest opaque background behind it, compositing translucent layers, and
 * computes the WCAG contrast ratio (4.5, or 3 for large text).
 *
 * Exemptions (each counted in `skipped` and listed in the task report):
 *  - opacity-faded (any ancestor opacity < 1): disabled / faded controls such as .page-link-disabled;
 *  - fully transparent text on purpose: the unselected check marks;
 *  - the brand mark "Z" (logotype);
 *  - elements that are not rendered or are 1px sr-only;
 *  - text over a CSS background-image (gradient/url) before an opaque colour: the ratio cannot be computed;
 *  - SVG text whose fill is not a plain colour (none / url()).
 */
function contrastCheck(pageName: string): ContrastResult {
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = 1;
  const ctx = canvas.getContext('2d', { willReadFrequently: true })!;
  type RGBA = [number, number, number, number];
  const parse = (css: string): RGBA => {
    ctx.clearRect(0, 0, 1, 1);
    ctx.fillStyle = css;
    ctx.fillRect(0, 0, 1, 1);
    const d = ctx.getImageData(0, 0, 1, 1).data;
    return [d[0], d[1], d[2], d[3] / 255];
  };
  const over = (top: RGBA, below: RGBA): RGBA => {
    const a = top[3] + below[3] * (1 - top[3]);
    if (a === 0) return [0, 0, 0, 0];
    const c = (i: number) => (top[i] * top[3] + below[i] * below[3] * (1 - top[3])) / a;
    return [c(0), c(1), c(2), a];
  };
  const lin = (v: number) => {
    const s = v / 255;
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
  };
  const lum = (c: RGBA) => 0.2126 * lin(c[0]) + 0.7152 * lin(c[1]) + 0.0722 * lin(c[2]);
  const ratioOf = (a: RGBA, b: RGBA) => {
    const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x);
    return (hi + 0.05) / (lo + 0.05);
  };
  const fmt = (c: RGBA) => `rgba(${Math.round(c[0])},${Math.round(c[1])},${Math.round(c[2])},${+c[3].toFixed(2)})`;

  // The canvas colour behind everything when no ancestor paints an opaque background.
  const probe = document.createElement('div');
  probe.style.backgroundColor = 'Canvas';
  document.documentElement.appendChild(probe);
  const canvasColor = parse(getComputedStyle(probe).backgroundColor);
  probe.remove();

  const skipped: Record<string, number> = {};
  const skip = (why: string) => {
    skipped[why] = (skipped[why] ?? 0) + 1;
  };
  const failures: Failure[] = [];
  let checked = 0;

  const describe = (el: Element) => {
    const cls = (el.getAttribute('class') ?? '').trim().split(/\s+/).filter(Boolean).slice(0, 4).join('.');
    return `${el.tagName.toLowerCase()}${el.id ? '#' + el.id : ''}${cls ? '.' + cls : ''}`;
  };

  const effectiveOpacity = (el: Element) => {
    let o = 1;
    for (let n: Element | null = el; n; n = n.parentElement) o *= parseFloat(getComputedStyle(n).opacity);
    return o;
  };

  // Returns the background behind el, or null when a background-image sits in the way.
  const backgroundBehind = (el: Element): RGBA | null => {
    const layers: RGBA[] = [];
    let acc = canvasColor;
    for (let n: Element | null = el; n; n = n.parentElement) {
      const cs = getComputedStyle(n);
      if (cs.backgroundImage !== 'none' && n !== document.documentElement) return null;
      const bg = parse(cs.backgroundColor);
      if (bg[3] === 1) {
        acc = bg;
        break;
      }
      if (bg[3] > 0) layers.push(bg);
    }
    for (let i = layers.length - 1; i >= 0; i--) acc = over(layers[i], acc);
    return acc;
  };

  const test = (el: Element, text: string, fgCss: string, fgOpacity: number, sizePx: number, weight: number, bgEl: Element = el) => {
    const fg = parse(fgCss);
    fg[3] *= fgOpacity;
    if (fg[3] === 0) return skip('transparent text (unselected check marks)');
    if (text === 'Z') return skip('brand mark Z (logotype)');
    if (effectiveOpacity(el) < 1) return skip('opacity < 1 (disabled/faded)');
    const bg = backgroundBehind(bgEl);
    if (!bg) return skip('over a background-image');
    const solid = over(fg, bg);
    const ratio = ratioOf(solid, bg);
    const large = sizePx >= 24 || (sizePx >= 18.66 && weight >= 700);
    const required = large ? 3 : 4.5;
    checked++;
    if (ratio < required) {
      failures.push({
        page: pageName,
        element: describe(el),
        text: text.replace(/\s+/g, ' ').slice(0, 60),
        fg: fmt(solid),
        bg: fmt(bg),
        ratio: +ratio.toFixed(2),
        required,
      });
    }
  };

  const NON_TEXT = new Set(['script', 'style', 'noscript', 'template', 'title', 'desc', 'head', 'meta', 'link']);
  for (const el of Array.from(document.body.querySelectorAll('*'))) {
    const tag = el.tagName.toLowerCase();
    if (NON_TEXT.has(tag)) continue;
    const visible = (el as HTMLElement).checkVisibility?.({ checkVisibilityCSS: true }) ?? true;
    const rect = el.getBoundingClientRect();
    if (!visible || rect.width <= 1 || rect.height <= 1) {
      // Count only elements that actually own text, to keep the numbers meaningful.
      if (Array.from(el.childNodes).some((n) => n.nodeType === 3 && n.textContent!.trim())) skip('not rendered / sr-only');
      continue;
    }
    const cs = getComputedStyle(el);
    const size = parseFloat(cs.fontSize);
    const weight = parseInt(cs.fontWeight, 10) || 400;

    const own = Array.from(el.childNodes)
      .filter((n) => n.nodeType === 3)
      .map((n) => n.textContent ?? '')
      .join(' ')
      .trim();
    if (own) {
      if (el instanceof SVGElement) {
        if (!/^(rgb|color|oklch|oklab|lab|lch|hsl|#)/i.test(cs.fill)) {
          skip('SVG fill not a plain colour');
        } else {
          test(el, own, cs.fill, parseFloat(cs.fillOpacity), size, weight);
        }
      } else {
        test(el, own, cs.color, 1, size, weight);
      }
    }

    if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
      const t = (el as HTMLInputElement).type;
      if (['hidden', 'checkbox', 'radio', 'submit', 'button', 'file', 'range', 'color', 'image', 'reset'].includes(t)) continue;
      if (el.value) {
        test(el, t === 'password' ? 'password value' : el.value, cs.color, 1, size, weight);
      } else if (el.placeholder) {
        const ph = getComputedStyle(el, '::placeholder');
        test(el, `placeholder: ${el.placeholder}`, ph.color, parseFloat(ph.opacity || '1') >= 1 ? 1 : parseFloat(ph.opacity), size, weight);
      }
    }
  }
  return { checked, failures, skipped };
}

function formatFailures(failures: Failure[]): string[] {
  return failures.map(
    (f) => `${f.page} <${f.element}> "${f.text}" text ${f.fg} on ${f.bg} ratio ${f.ratio} (need ${f.required})`,
  );
}

async function setThemeCookie(page: Page, value: string): Promise<void> {
  await page.context().addCookies([{ name: COOKIE, value, url: BASE_URL }]);
}

// ---------------------------------------------------------------------------
// AC-1, AC-3: choose, switch, choose again.
// ---------------------------------------------------------------------------

test.describe('choice', () => {
  test.use({ storageState: STORAGE.syndic });

  test('Dark, then Light, then Dark again each apply and are marked', async ({ page, context }) => {
    // A light emulated system proves the explicit choice wins over it.
    await page.emulateMedia({ colorScheme: 'light' });
    await page.goto('/profile');
    await expectLight(page, 'default');

    await chooseTheme(page, 'dark');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await expectDark(page, 'after Dark');
    await expectOnlyPressed(page, 'dark');
    expect((await context.cookies()).find((c) => c.name === COOKIE)?.value).toBe('dark');

    await chooseTheme(page, 'light');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    await expectLight(page, 'after Light');
    await expectOnlyPressed(page, 'light');

    await chooseTheme(page, 'dark');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await expectDark(page, 'Dark again');
    await expectOnlyPressed(page, 'dark');

    // A different page keeps it, and a full reload of /profile still shows the mark.
    await page.goto('/');
    await expectDark(page, 'dashboard');
    await page.goto('/profile');
    await expectOnlyPressed(page, 'dark');
  });
});

// ---------------------------------------------------------------------------
// AC-2: survives navigation, sign-out, the login page and a new sign-in.
// ---------------------------------------------------------------------------

test.describe('persistence', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test('Dark survives navigation, sign-out, the login page and a new sign-in', async ({ page }) => {
    await login(page, SIGN_OUT_USER, SEED_PASSWORD);
    await page.goto('/profile');
    await chooseTheme(page, 'dark');
    await expectDark(page, 'profile');

    await page.goto('/');
    await expectDark(page, 'dashboard');

    // Locale independent: this user's UI is Portuguese.
    await page.locator('form[action="/logout"] button').click();
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await expectDark(page, 'login after sign-out');

    await login(page, SIGN_OUT_USER, SEED_PASSWORD);
    await expectDark(page, 'dashboard after new sign-in');
    await page.goto('/profile');
    await expectOnlyPressed(page, 'dark');
    await expectDark(page, 'profile after new sign-in');
  });
});

// ---------------------------------------------------------------------------
// AC-4: no cookie, invalid cookie and System follow prefers-color-scheme.
// ---------------------------------------------------------------------------

test.describe('system', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  for (const [name, cookie] of [
    ['no cookie', null],
    ['an invalid cookie', 'bogus'],
  ] as const) {
    test(`${name} follows the emulated colour scheme, including a change while open`, async ({ page }) => {
      if (cookie) await setThemeCookie(page, cookie);
      await page.emulateMedia({ colorScheme: 'dark' });
      await page.goto('/login');
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'system');
      await expectDark(page, `${name}, system dark`);

      // Live change, no reload.
      await page.emulateMedia({ colorScheme: 'light' });
      await expectLight(page, `${name}, system switched to light`);
      await page.emulateMedia({ colorScheme: 'dark' });
      await expectDark(page, `${name}, system switched back to dark`);

      // And a fresh load in light.
      await page.emulateMedia({ colorScheme: 'light' });
      await page.goto('/login');
      await expectLight(page, `${name}, system light on reload`);
    });
  }
});

test.describe('system choice', () => {
  test.use({ storageState: STORAGE.syndic });

  test('the System button follows the emulated colour scheme, including a change while open', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light' });
    await page.goto('/profile');
    await chooseTheme(page, 'dark');
    await expectDark(page, 'Dark chosen first');

    await chooseTheme(page, 'system');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'system');
    await expectOnlyPressed(page, 'system');
    await expectLight(page, 'System with light system');

    await page.emulateMedia({ colorScheme: 'dark' });
    await expectDark(page, 'System, system switched to dark');
    await page.emulateMedia({ colorScheme: 'light' });
    await expectLight(page, 'System, system switched to light');

    await page.emulateMedia({ colorScheme: 'dark' });
    await page.reload();
    await expectDark(page, 'System dark after reload');
    await expectOnlyPressed(page, 'system');
  });
});

// ---------------------------------------------------------------------------
// AC-6: contrast in the dark theme.
// ---------------------------------------------------------------------------

const SYNDIC_PAGES: Array<[string, string]> = [
  ['dashboard', '/'],
  ['profile', '/profile'],
  ['directory', '/directory'],
  ['tickets', '/tickets'],
  ['finance overview', '/finance/overview'],
  ['finance statement', '/finance'],
  ['finance quotas (budgets)', '/finance/budgets'],
  ['invoices list', '/invoices'],
  ['invoices form', '/invoices/new'],
  ['units', '/condominium/units'],
  ['roles', '/roles'],
  ['invitations', '/invitations'],
  ['settings', '/condominium/settings'],
];

async function runContrast(page: Page, name: string): Promise<ContrastResult> {
  await page.waitForLoadState('networkidle');
  const result = await page.evaluate(contrastCheck, name);
  // Visible in the HTML report: how much was checked and what was exempted.
  test.info().annotations.push({
    type: 'contrast',
    description: `${name}: checked ${result.checked}, skipped ${JSON.stringify(result.skipped)}`,
  });
  return result;
}

test.describe('contrast in the dark theme', () => {
  test.describe('anonymous', () => {
    test.use({ storageState: { cookies: [], origins: [] } });

    test('login', async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light' });
      await setThemeCookie(page, 'dark');
      await page.goto('/login');
      await expectDark(page, 'login');
      const result = await runContrast(page, 'login');
      expect(result.checked, 'the check looked at real text').toBeGreaterThan(5);
      expect(formatFailures(result.failures)).toEqual([]);
    });
  });

  test.describe('syndic', () => {
    test.use({ storageState: STORAGE.syndic });

    for (const [name, path] of SYNDIC_PAGES) {
      test(name, async ({ page }) => {
        // The emulated system is light, so only the cookie can make the page dark.
        await page.emulateMedia({ colorScheme: 'light' });
        await setThemeCookie(page, 'dark');
        await page.goto(path);
        await expectDark(page, name);
        const result = await runContrast(page, `${name} (${path})`);
        expect(result.checked, 'the check looked at real text').toBeGreaterThan(5);
        expect(formatFailures(result.failures)).toEqual([]);
      });
    }
  });

  test.describe('error page', () => {
    // An unknown ticket id renders the shared error page (404).
    test.use({
      storageState: STORAGE.syndic,
      allowedHttpErrors: allow({ status: 404, url: /\/tickets\/00000000-0000-4000-8000-000000000000$/ }),
    });

    test('error page', async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light' });
      await setThemeCookie(page, 'dark');
      const response = await page.goto('/tickets/00000000-0000-4000-8000-000000000000');
      expect(response?.status()).toBe(404);
      await expectDark(page, 'error page');
      const result = await runContrast(page, 'error page (/tickets/00000000-0000-4000-8000-000000000000)');
      expect(result.checked, 'the check looked at real text').toBeGreaterThan(2);
      expect(formatFailures(result.failures)).toEqual([]);
    });
  });

  test.describe('the check can fail', () => {
    test.use({ storageState: { cookies: [], origins: [] } });

    test('it reports a deliberately illegible element, and only that', async ({ page }) => {
      await page.emulateMedia({ colorScheme: 'light' });
      await setThemeCookie(page, 'dark');
      await page.goto('/login');
      await page.evaluate(() => {
        const host = document.createElement('div');
        host.id = 'contrast-selftest';
        host.innerHTML =
          '<p id="bad-html" style="color:#444;background:#222;font-size:16px">Illegible html text</p>' +
          // Translucent layers must be composited: a 50% black veil over white text still fails against grey.
          '<div style="background:#888"><div style="background:rgba(255,255,255,0.5)">' +
          '<p id="bad-veil" style="color:oklch(0.8 0 0)">Illegible over a translucent layer</p></div></div>' +
          '<svg width="200" height="40" style="background:#111"><text id="bad-svg" x="5" y="20" fill="#333">Illegible svg label</text></svg>' +
          '<p id="good" style="color:#fff;background:#000">Legible text</p>' +
          '<p id="faded" style="color:#444;background:#222;opacity:.5">Faded on purpose</p>';
        document.body.appendChild(host);
      });
      const result = await page.evaluate(contrastCheck, 'selftest');
      const reported = result.failures.map((f) => f.text);
      expect(reported).toContain('Illegible html text');
      expect(reported).toContain('Illegible over a translucent layer');
      expect(reported).toContain('Illegible svg label');
      expect(reported).not.toContain('Legible text');
      expect(reported).not.toContain('Faded on purpose');
      // The real login page contributes no failures of its own.
      expect(result.failures).toHaveLength(3);
    });
  });
});

// ---------------------------------------------------------------------------
// AC-8: printing always uses the light theme.
// ---------------------------------------------------------------------------

test.describe('print', () => {
  test.use({ storageState: STORAGE.syndic });

  test('with Dark chosen, print media paints the light page', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'dark' });
    await page.goto('/profile');
    await chooseTheme(page, 'dark');
    await expectDark(page, 'screen');

    await page.emulateMedia({ media: 'print', colorScheme: 'dark' });
    await expectLight(page, 'print');
    expect((await colorsOf(page)).scheme).toBe('light');

    await page.emulateMedia({ media: 'screen', colorScheme: 'dark' });
    await expectDark(page, 'back on screen');
  });
});

// ---------------------------------------------------------------------------
// AC-9: an in-place language swap keeps the dark theme.
// ---------------------------------------------------------------------------

test.describe('language swap', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  // pedro.lima is used by no other spec. His language is server-side state, so
  // this is the only test touching him, and it restores it in a finally.
  test('changing the language in place keeps the dark theme and its mark', async ({ page }) => {
    await login(page, LANGUAGE_USER);
    await page.goto('/profile');
    const original = await page.locator('input[name="language"]:checked').getAttribute('value');
    expect(original, 'the user has a language').toBeTruthy();
    const other = original === 'en' ? 'pt-br' : 'en';

    const switchTo = async (value: string) => {
      const saved = page.waitForResponse(
        (r) => new URL(r.url()).pathname === '/profile/language' && r.request().method() === 'POST',
      );
      await page.locator(`label[for="language-${value}"]`).click();
      expect((await saved).status()).toBe(200);
      await expect(page.locator(`#language-${value}`)).toBeChecked();
    };

    try {
      await chooseTheme(page, 'dark');
      await expectDark(page, 'before the swap');

      const marker = '__e2eNoFullNavigationTheme';
      await page.evaluate((k) => ((window as unknown as Record<string, unknown>)[k] = true), marker);
      const headingBefore = await page.getByRole('heading', { level: 1 }).innerText();

      await switchTo(other);
      await expect(page.getByRole('heading', { level: 1 })).not.toHaveText(headingBefore);
      expect(await page.evaluate((k) => (window as unknown as Record<string, unknown>)[k], marker), 'swapped in place').toBe(true);
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
      await expectDark(page, 'after the swap');
      await expectOnlyPressed(page, 'dark');

      // And back, still in place and still dark.
      await switchTo(original!);
      await expect(page.getByRole('heading', { level: 1 })).toHaveText(headingBefore);
      expect(await page.evaluate((k) => (window as unknown as Record<string, unknown>)[k], marker)).toBe(true);
      await expectDark(page, 'after swapping back');
      await expectOnlyPressed(page, 'dark');
    } finally {
      // Leave the user in his original language even when an assertion failed.
      if (original && !page.isClosed()) {
        const radio = page.locator(`#language-${original}`);
        if (!(await radio.isChecked({ timeout: 2000 }).catch(() => true))) {
          // Register the wait before the click so a fast response is not missed.
          const restored = page
            .waitForResponse((r) => new URL(r.url()).pathname === '/profile/language', { timeout: 5000 })
            .catch(() => undefined);
          await page.locator(`label[for="language-${original}"]`).click().catch(() => undefined);
          await restored;
        }
      }
    }
  });
});
