import { execFileSync } from "node:child_process";
import pg from "pg";

import { DATABASE_URL } from "./playwright.config";

// Start from an empty schema and apply the committed migrations with the same
// management binary and command the production release runs.
export default async function globalSetup() {
  const client = new pg.Client({ connectionString: DATABASE_URL });
  await client.connect();
  await client.query("DROP SCHEMA public CASCADE; CREATE SCHEMA public;");
  await client.end();
  execFileSync("./bin/manage", ["db", "migrate"], {
    cwd: "..",
    env: { ...process.env, DATABASE_URL, GOMBIT_DATABASE_DSN: DATABASE_URL, GOMBIT_DATABASE_DRIVER: "postgres", APP_ENV: "development" },
    stdio: "pipe",
  });
}
