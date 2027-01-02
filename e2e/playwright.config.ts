import { defineConfig, devices } from "@playwright/test";

// The suite runs against the real single binary (bin/server: API + embedded
// frontend + embedded release-candidate bundle) and a real PostgreSQL
// database. `make build` first. The database named by E2E_DATABASE_URL is wiped.
export const PORT = 8099;
export const ORIGIN = `http://127.0.0.1:${PORT}`;
export const DATABASE_URL =
  process.env.E2E_DATABASE_URL ?? "postgres://koine:koine-dev-only@127.0.0.1:54329/koinedidasko_e2e?sslmode=disable";

export default defineConfig({
  testDir: "./tests",
  // One worker, in file order: the tests share one server whose fake clock
  // only moves forward.
  workers: 1,
  fullyParallel: false,
  timeout: 180_000,
  expect: { timeout: 10_000 },
  retries: 0,
  reporter: [["list"], ["html", { open: "never" }]],
  globalSetup: "./global-setup.ts",
  use: {
    actionTimeout: 15_000, baseURL: ORIGIN, trace: "retain-on-failure", screenshot: "only-on-failure" },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"] }, testIgnore: /mobile\.spec\.ts/ },
    { name: "mobile", use: { ...devices["Pixel 7"] }, testMatch: /(mobile|screenshots)\.spec\.ts/ },
  ],
  webServer: {
    command: "../bin/server",
    url: `${ORIGIN}/readyz`,
    reuseExistingServer: false,
    timeout: 60_000,
    stdout: "ignore",
    stderr: "pipe",
    env: {
      APP_ENV: "development",
      PORT: String(PORT),
      DATABASE_URL,
      APP_ORIGIN: ORIGIN,
      APP_SECRET: "e2e-only-secret-not-for-production-0123456789abcdef",
      MAIL_DRIVER: "dev",
      MAIL_FROM: "Koine Didasko <login@localhost>",
      KOINE_TEST_HOOKS: "1",
      // Draft sections are tested while they are written; learners do not get them.
      KOINE_SHOW_DRAFTS: "1",
      GOMBIT_COOKIE_SECURE: "false",
      GOMBIT_DOCS_ENABLED: "false",
      GOMBIT_LOG_LEVEL: "warn",
      GIN_MODE: "release",
      // Every test signs in from 127.0.0.1; the limits themselves are covered
      // by the Go integration suite.
      AUTH_EMAIL_LIMIT: "1000",
      AUTH_IP_LIMIT: "100000",
    },
  },
});
