/**
 * Reads an e2e setting from the environment. The Makefile is the single source
 * of every e2e default (database URL, Redis URL, port, base URL) and exports
 * them for `make e2e` / `make e2e-ui`, so a missing value means the suite was
 * started some other way.
 */
export function requireEnv(name: string): string {
  const value = process.env[name];
  if (!value) {
    throw new Error(`${name} is not set: run the suite through make e2e / make e2e-ui`);
  }
  return value;
}
