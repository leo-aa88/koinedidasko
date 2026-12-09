import { expect, test } from "@playwright/test";

import { advanceClock, newEmail, readLessonAndStart, sessionIdOf, keyOf, signIn } from "./helpers";

async function linkFor(page: import("@playwright/test").Page, email: string): Promise<string> {
  await page.goto("/");
  await page.getByTestId("email-input").fill(email);
  await page.getByTestId("send-link").click();
  const href = await page.getByTestId("dev-mail-link").getAttribute("href");
  expect(href).toMatch(/\/auth\/confirm#token=[A-Za-z0-9_-]{40,}$/);
  return href!;
}

test("the link token never rests in the URL, storage or a GET request", async ({ page }) => {
  const link = await linkFor(page, newEmail("token"));
  const token = link.split("#token=")[1];
  const seen: string[] = [];
  page.on("request", (r) => seen.push(`${r.method()} ${r.url()}`));
  await page.goto(link);
  await expect(page.getByTestId("confirm-continue")).toBeVisible();
  expect(page.url()).not.toContain(token);
  expect(page.url()).not.toContain("#");
  const stored = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie]));
  expect(stored).not.toContain(token);
  // Nothing has been consumed yet: the page only waits.
  expect(seen.filter((r) => r.includes("/auth/confirm") && r.startsWith("POST"))).toHaveLength(0);
  expect(seen.join("\n")).not.toContain(token);
  await page.getByTestId("confirm-continue").click();
  await expect(page).toHaveURL(/\/learn$/);
});

test("a mail scanner that fetches the link does not use it up; a replay is refused", async ({ page, request }) => {
  const link = await linkFor(page, newEmail("scanner"));
  const [url, fragment] = link.split("#");
  // What a scanner or link preview does: plain GETs. The fragment is never sent.
  for (const probe of [url, `${url}?${fragment}`, `/api/v1/auth/confirm?${fragment}`]) {
    const res = await request.get(probe);
    expect([200, 404, 405]).toContain(res.status());
  }
  await page.goto(link);
  await page.getByTestId("confirm-continue").click();
  await expect(page).toHaveURL(/\/learn$/);

  // The same link again, in a clean browser: neutral refusal, no session.
  const ctx = await page.context().browser()!.newContext();
  const second = await ctx.newPage();
  await second.goto(link);
  await second.getByTestId("confirm-continue").click();
  await expect(second.getByRole("main")).toContainText(/invalid, expired or already used/i);
  expect((await second.request.get("/api/v1/me")).status()).toBe(401);
  await ctx.close();
});

test("expired and malformed links end in the same neutral state", async ({ page }) => {
  const link = await linkFor(page, newEmail("expired"));
  await advanceClock(page, 16 * 60);
  await page.goto(link);
  await page.getByTestId("confirm-continue").click();
  await expect(page.getByRole("main")).toContainText(/invalid, expired or already used/i);

  await page.goto("about:blank"); // a fresh load, as from a mail client
  await page.goto("/auth/confirm#token=" + "x".repeat(43));
  await page.getByTestId("confirm-continue").click();
  await expect(page.getByRole("main")).toContainText(/invalid, expired or already used/i);

  await page.goto("about:blank");
  await page.goto("/auth/confirm"); // no token at all
  await expect(page.getByRole("main")).toContainText(/link/i);
  await expect(page.getByTestId("confirm-continue")).toHaveCount(0);
});

test("signed-out visitors cannot reach learner pages or data", async ({ page }) => {
  for (const path of ["/learn", "/review", "/progress", "/verbs", "/settings", "/session/00000000-0000-0000-0000-000000000000"]) {
    await page.goto(path);
    await expect(page).toHaveURL(/\/$/);
  }
  for (const api of ["/api/v1/curriculum", "/api/v1/progress", "/api/v1/review", "/api/v1/verbs"]) {
    expect((await page.request.get(api)).status()).toBe(401);
  }
  await page.goto("/sources"); // public
  await expect(page.getByRole("main")).toContainText("SBL Greek New Testament");
});

test("the question in the page carries no answer key", async ({ page }) => {
  await signIn(page, newEmail("leak"));
  await readLessonAndStart(page, "s1-act-1");
  const id = sessionIdOf(page);
  for (let i = 0; i < 6; i++) {
    const raw = await (await page.request.get(`/api/v1/sessions/${id}`)).text();
    for (const secret of ['"answer"', '"diagnostics"', '"analyses"', '"sequence"', '"evidence"', '"explanation"', '"correctAnswer"', '"feedback"']) {
      expect(raw, `pre-answer payload contains ${secret}`).not.toContain(secret);
    }
    const key = await keyOf(page, id);
    const html = await page.getByRole("main").innerHTML();
    expect(html).not.toMatch(/data-correct|data-answer|is-correct|aria-checked="true"/);
    if (key.correct.optionId) {
      // Nothing but its opaque id distinguishes the right option from the others.
      const attrs = await page.locator('[data-testid="option"]').evaluateAll((els) =>
        els.map((el) => [...el.attributes].filter((a) => a.name !== "data-option-id").map((a) => `${a.name}=${a.value}`).join("|")));
      expect(new Set(attrs).size, `option markup differs: ${attrs.join(" || ")}`).toBe(1);
    }
    if (key.typed) {
      expect(html).not.toContain(key.typed);
    }
    await page.getByTestId("hint").click(); // a hint may be read; it still is not the key
    if (key.correct.optionId) {
      await page.locator(`[data-testid="option"][data-option-id="${key.correct.optionId}"]`).click();
    } else if (key.correct.pieceIds) {
      for (const p of key.correct.pieceIds) await page.locator(`[data-testid="piece"][data-piece-id="${p}"]`).click();
    } else if (key.correct.text !== undefined) {
      await page.getByTestId("greek-input").fill(key.correct.text);
    } else if (key.correct.fields) {
      for (const [f, o] of Object.entries(key.correct.fields)) {
        await page.locator(`[data-testid="field-option"][data-field="${f}"][data-option-id="${o}"]`).check({ force: true });
      }
    }
    await page.getByTestId("submit").click();
    await expect(page.getByTestId("feedback")).toHaveAttribute("data-correct", "true");
    await page.getByTestId("continue").click();
    await expect(page.getByTestId("feedback")).toBeHidden();
  }
});

test("a second tab cannot double-answer or skip ahead", async ({ page }) => {
  await signIn(page, newEmail("tabs"));
  await readLessonAndStart(page, "s1-act-1");
  const id = sessionIdOf(page);
  const tab = await page.context().newPage();
  await tab.goto(`/session/${id}`);
  await expect(tab.getByTestId("submit")).toBeVisible();
  const key = await keyOf(page, id);

  // First tab answers and moves on.
  const pick = async (p: import("@playwright/test").Page, correct: boolean) => {
    const a = correct ? key.correct : key.wrong;
    if (a.optionId) await p.locator(`[data-testid="option"][data-option-id="${a.optionId}"]`).click();
    else if (a.pieceIds) for (const x of a.pieceIds) await p.locator(`[data-testid="piece"][data-piece-id="${x}"]`).click();
    else if (a.text !== undefined) await p.getByTestId("greek-input").fill(a.text);
    else if (a.fields) for (const [f, o] of Object.entries(a.fields)) await p.locator(`[data-testid="field-option"][data-field="${f}"][data-option-id="${o}"]`).check({ force: true });
  };
  await pick(page, true);
  await page.getByTestId("submit").click();
  await expect(page.getByTestId("feedback")).toHaveAttribute("data-correct", "true");
  await page.getByTestId("continue").click();
  await expect(page.getByTestId("feedback")).toBeHidden();
  const next = await keyOf(page, id);
  expect(next.itemId).not.toBe(key.itemId);

  // The stale tab still shows the old question and submits a different answer.
  await pick(tab, false);
  await tab.getByTestId("submit").click();
  // It is shown the authoritative state instead: the session's current question.
  await expect(tab.getByTestId("feedback")).toHaveCount(0);
  await expect(tab.getByTestId("submit")).toBeVisible();
  expect((await keyOf(tab, id)).itemId).toBe(next.itemId);
  await tab.close();
});

// A visitor who is not signed in is not an error: the first page load makes no
// failed request and writes nothing to the browser console.
test("a signed-out first visit makes no failed request and logs nothing", async ({ page }) => {
  const failed: string[] = [];
  const logged: string[] = [];
  page.on("response", (res) => {
    if (res.status() >= 400) failed.push(`${res.status()} ${new URL(res.url()).pathname}`);
  });
  page.on("console", (msg) => {
    if (msg.type() === "error" || msg.type() === "warning") logged.push(msg.text());
  });
  page.on("pageerror", (err) => logged.push(String(err)));
  for (const path of ["/", "/sources", "/privacy", "/terms"]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  }
  // A learner-only page sends the visitor home, again without a failed request.
  await page.goto("/learn");
  await expect(page.getByTestId("email-input")).toBeVisible();
  expect(failed, "failed requests").toEqual([]);
  expect(logged, "console errors and warnings").toEqual([]);
});

// Home is for everyone. A signed-in learner reaches it from the navigation
// and from the logo, and finds the way back to the path there instead of the
// sign-in form. The header links to the source code.
test("home: reachable when signed in, from the navigation and the logo; links to the source code", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByTestId("repo-link")).toHaveAttribute("href", "https://github.com/leo-aa88/koinedidasko");
  await expect(page.getByTestId("repo-link")).toBeVisible();

  await signIn(page, newEmail("home"));
  await page.getByTestId("nav-home").click();
  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole("heading", { level: 1 })).toContainText("Learn to read");
  await expect(page.getByTestId("email-input")).toHaveCount(0);
  await expect(page.getByTestId("repo-link")).toBeVisible();
  await page.getByTestId("hero-continue").click();
  await expect(page).toHaveURL(/\/learn$/);

  // The logo leads home from the learner's pages and from inside a lesson.
  await page.getByRole("link", { name: "Koine Didasko, home" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.getByTestId("continue-learning").click();
  await expect(page).toHaveURL(/\/learn$/);
  await page.goto("/learn/lesson/s1-act-1");
  await expect(page.getByTestId("step-next")).toBeVisible();
  await page.getByRole("link", { name: "Koine Didasko, home" }).click();
  await expect(page).toHaveURL(/\/$/);

  // The footer of every page carries the notices and the source.
  const footer = page.locator("footer");
  await expect(footer.getByRole("link", { name: "Privacy" })).toHaveAttribute("href", "/privacy");
  await expect(footer.getByRole("link", { name: "Terms" })).toHaveAttribute("href", "/terms");
  await footer.getByRole("link", { name: "Privacy" }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Privacy notice");
  await expect(page.getByRole("main")).toContainText("contact@koinedidasko.com");
  await page.goto("/terms");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Terms of use");
});
