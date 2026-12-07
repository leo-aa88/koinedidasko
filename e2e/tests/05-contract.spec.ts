import { execFileSync } from "node:child_process";

import { expect, test } from "@playwright/test";

import { ORIGIN } from "../playwright.config";

test("the committed OpenAPI document and TypeScript client match the running server", () => {
  // The framework's own drift check: regenerates both from the live contract
  // and fails if the committed files would change.
  const out = execFileSync("./bin/manage", ["client", "check", "--url", `${ORIGIN}/openapi.json`], { cwd: "..", encoding: "utf8", stdio: "pipe" });
  expect(out).toContain("no contract drift");
});

test("health endpoints and security headers", async ({ request }) => {
  for (const path of ["/healthz", "/livez", "/readyz"]) {
    const res = await request.get(path);
    expect(res.status(), path).toBe(200);
    expect(await res.text()).not.toMatch(/version|hash|postgres|dsn/i);
  }
  const api = await request.get("/api/v1/sources");
  expect(api.headers()["cache-control"]).toBe("no-store");
  expect(api.headers()["x-content-type-options"]).toBe("nosniff");
  expect(api.headers()["content-security-policy"]).toContain("frame-ancestors 'none'");
  const html = await request.get("/auth/confirm");
  expect(html.headers()["content-type"]).toContain("text/html");
  expect(html.headers()["referrer-policy"]).toBe("no-referrer");
  expect(html.headers()["cache-control"]).toBe("no-store");
  expect(html.headers()["content-security-policy"]).toContain("script-src 'self'");
  // Test hooks exist only because this server was started with KOINE_TEST_HOOKS=1.
  expect((await request.get("/api/v1/dev/sessions/00000000-0000-0000-0000-000000000000/key")).status()).toBe(401);
});
