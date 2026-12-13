import { test as setup } from '@playwright/test';
import { login } from './fixtures/auth';
import { STORAGE, USERS, type Role } from './fixtures/roles';

// Logs in once per role and saves the session as a storage state. Specs pick a
// role with test.use({ storageState: STORAGE.<role> }) instead of logging in.
// Never use a shared role state to test logout: it deletes the server-side session.
const roles: Role[] = ['syndic', 'owner', 'tenant'];

for (const role of roles) {
  setup(`authenticate as ${role}`, async ({ page }) => {
    await login(page, USERS[role].email);
    // Let the dashboard's own requests finish so closing the context does not
    // cancel them mid-flight (that only produces noisy server errors).
    await page.waitForLoadState('networkidle');
    await page.context().storageState({ path: STORAGE[role] });
  });
}
