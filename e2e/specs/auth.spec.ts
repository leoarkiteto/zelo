import { expect, login, SEED_PASSWORD, test, USERS } from '../fixtures';

// Every case starts signed out and goes through the real login form. None of
// them touches a shared role storage state: logout deletes the server-side
// session, which would break the other specs.
test.use({ storageState: { cookies: [], origins: [] } });

const SESSION_COOKIE = 'zelo_session';

test.describe('invalid credentials', () => {
  // The login page answers a failed sign-in with 401 (and the page itself).
  test.use({ allowedHttpErrors: [{ status: 401, url: /\/login$/ }] });

  test('shows the error and creates no session', async ({ page, context }) => {
    // A non-existent email: it can never lock a seeded user (5 failed
    // sign-ins lock an account for 15 minutes).
    await page.goto('/login');
    await page.getByLabel('Email').fill(`nobody-${Date.now()}@example.com`);
    await page.getByLabel('Password', { exact: true }).fill('not-the-password');
    await page.getByRole('button', { name: 'Sign in' }).click();

    await expect(page.getByRole('alert')).toContainText('Invalid email or password.');
    await expect(page).toHaveURL(/\/login$/);

    // No session was issued ...
    const cookies = await context.cookies();
    expect(cookies.map((c) => c.name)).not.toContain(SESSION_COOKIE);

    // ... so a protected page still sends the visitor to the login page.
    await page.goto('/');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
  });
});

test('a valid login lands on the dashboard', async ({ page }) => {
  await login(page, USERS.owner.email, SEED_PASSWORD);

  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole('link', { name: 'Dashboard' })).toHaveAttribute('aria-current', 'page');
  await expect(page.getByRole('link', { name: USERS.owner.email })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();
});

test('logout returns to the login page and ends the session', async ({ page, context }) => {
  // A fresh form login creates a new server-side session; logging out deletes
  // only that one, so the role storage states other specs use stay valid.
  await login(page, USERS.owner.email, SEED_PASSWORD);
  const [session] = (await context.cookies()).filter((c) => c.name === SESSION_COOKIE);
  expect(session, 'a session cookie after login').toBeDefined();

  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();

  // Protected pages now redirect to the login page.
  for (const path of ['/', '/profile', '/directory']) {
    await page.goto(path);
    await expect(page, `${path} while signed out`).toHaveURL(/\/login$/);
  }

  // The old session is dead on the server, not only dropped by the browser:
  // replaying the cookie from before the logout must not sign anyone in.
  await context.addCookies([session]);
  await page.goto('/');
  await expect(page).toHaveURL(/\/login$/);
});

test('the password toggle switches the input between hidden and visible', async ({ page }) => {
  await page.goto('/login');
  const password = page.getByLabel('Password', { exact: true });
  await password.fill('a-secret-value');

  await expect(password).toHaveAttribute('type', 'password');

  await page.getByRole('button', { name: 'Show password' }).click();
  await expect(password).toHaveAttribute('type', 'text');
  await expect(password).toHaveValue('a-secret-value');
  await expect(page.getByRole('button', { name: 'Hide password' })).toBeVisible();

  await page.getByRole('button', { name: 'Hide password' }).click();
  await expect(password).toHaveAttribute('type', 'password');
  await expect(page.getByRole('button', { name: 'Show password' })).toBeVisible();
});
