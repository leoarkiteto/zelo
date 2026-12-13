import * as path from 'node:path';

export type Role = 'syndic' | 'owner' | 'tenant';

/** Password shared by every seeded user; keep in sync with seedPassword in cmd/web/seed.go. */
export const SEED_PASSWORD = 'demo-password-123';

/** Seeded users. `language` is reserved for profile-language.spec.ts, the only spec that mutates a seeded user. */
export const USERS: Record<Role | 'language', { email: string }> = {
  syndic: { email: 'syndic@example.com' },
  owner: { email: 'carla.pereira@example.com' },
  tenant: { email: 'julia.rocha@example.com' },
  language: { email: 'ana.costa@example.com' },
};

/** Storage-state file per role, written by auth.setup.ts (gitignored). */
export const STORAGE: Record<Role, string> = {
  syndic: path.resolve(__dirname, '../.auth/syndic.json'),
  owner: path.resolve(__dirname, '../.auth/owner.json'),
  tenant: path.resolve(__dirname, '../.auth/tenant.json'),
};

/** Where `make e2e` serves the app (HTTP_ADDR=:8090). */
export const BASE_URL = 'http://localhost:8090';
