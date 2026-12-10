import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import { keyOf, newEmail, nextStep, playSession, readLessonAndStart, sessionIdOf, settled, signIn } from "./helpers";

async function scan(page: Page, where: string) {
  // A piece caught half-way through its fade-in reads as low contrast.
  await settled(page);
  // The axe package types against its own copy of the Playwright types.
  const results = await new AxeBuilder({ page: page as never }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  const serious = results.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(serious.map((v) => `${v.id}: ${v.help} (${v.nodes.length})`), `axe on ${where}`).toEqual([]);
}

test("accessibility smoke: no serious WCAG A/AA violations on any screen", async ({ page }) => {
  for (const [path, name] of [["/privacy", "privacy notice"], ["/terms", "terms"]]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await scan(page, name);
  }
  await page.goto("/");
  await scan(page, "landing");
  const email = newEmail("axe");
  await page.getByTestId("email-input").fill(email);
  await page.getByTestId("send-link").click();
  await expect(page.getByTestId("dev-mail-link")).toBeVisible();
  await scan(page, "check-email");
  await page.goto((await page.getByTestId("dev-mail-link").getAttribute("href"))!);
  await scan(page, "confirm");
  await page.getByTestId("confirm-continue").click();
  await expect(page).toHaveURL(/\/learn$/);
  await scan(page, "path");

  await page.goto("/learn/lesson/s1-act-1");
  await expect(page.getByTestId("step-next")).toBeVisible();
  await scan(page, "lesson: lexical card");
  // Greek is always marked as Greek, and nothing relies on colour alone.
  expect(await page.locator('[lang="grc"]').count()).toBeGreaterThan(3);
  expect(await page.locator("html").getAttribute("lang")).toBe("en");
  await nextStep(page);
  await scan(page, "lesson: the verb in Scripture");
  await nextStep(page);
  await scan(page, "lesson: the verb's pieces");

  await readLessonAndStart(page, "s1-act-1");
  await scan(page, "session: question");
  const id = sessionIdOf(page);
  const key = await keyOf(page, id);
  if (key.correct.optionId) {
    await page.locator(`[data-testid="option"][data-option-id="${key.wrong.optionId}"]`).click();
    await page.getByTestId("submit").click();
    const fb = page.getByTestId("feedback");
    await expect(fb).toBeVisible();
    // Feedback is announced and says in words, not only colour, that it was wrong.
    expect(await fb.evaluate((el) => el.getAttribute("aria-live") ?? el.closest("[aria-live]")?.getAttribute("aria-live") ?? el.getAttribute("role"))).toBeTruthy();
    await expect(fb).toContainText(/not quite|incorrect|not right/i);
    await scan(page, "session: feedback");
    await page.getByTestId("continue").click();
    await expect(page.getByTestId("feedback")).toBeHidden();
  }
  await playSession(page);
  await scan(page, "session: summary");
  for (const [path, name] of [["/review", "review"], ["/progress", "progress"], ["/verbs", "verbs"], ["/verbs/pisteuo", "verb detail"], ["/settings", "settings"], ["/sources", "sources"], ["/", "home, signed in"]]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    expect(await page.getByRole("heading", { level: 1 }).count(), `${name}: exactly one h1`).toBe(1);
    await scan(page, name);
  }
});

test("keyboard only: sign in, read a lesson and answer questions without a pointer", async ({ page }) => {
  const email = newEmail("keys");
  await page.goto("/");
  await page.keyboard.press("Tab"); // skip link first
  await page.getByTestId("email-input").focus();
  await page.keyboard.type(email);
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/auth\/check-email/);
  await page.getByTestId("dev-mail-link").focus();
  await page.keyboard.press("Enter");
  await expect(page.getByTestId("confirm-continue")).toBeVisible();
  await page.getByTestId("confirm-continue").focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/learn$/);

  // Every interactive control on the path is reachable by Tab and shows focus.
  const reached = new Set<string>();
  for (let i = 0; i < 60; i++) {
    await page.keyboard.press("Tab");
    const info = await page.evaluate(() => {
      const el = document.activeElement as HTMLElement | null;
      if (!el || el === document.body) return null;
      const style = getComputedStyle(el);
      return { id: el.getAttribute("data-testid") ?? el.tagName, lesson: el.getAttribute("data-lesson-id"), outline: style.outlineStyle !== "none" || style.boxShadow !== "none" };
    });
    if (info) {
      reached.add(info.lesson ?? info.id);
      expect(info.outline, `focus is visible on ${info.id}`).toBe(true);
    }
    if (reached.has("s1-act-1")) break;
  }
  expect([...reached]).toContain("s1-act-1");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/learn\/lesson\/s1-act-1$/);

  for (let i = 0; i < 60 && (await nextStep(page, "keyboard")); i++) {
    // Enter on the focused Next button
  }
  const start = page.getByTestId("start-practice");
  await start.focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/session\//);

  const id = sessionIdOf(page);
  for (let i = 0; i < 80; i++) {
    if (await page.getByTestId("summary").isVisible()) break;
    const key = await keyOf(page, id);
    const a = key.correct;
    if (a.optionId) {
      await page.locator(`[data-testid="option"][data-option-id="${a.optionId}"] input`).focus();
      await page.keyboard.press("Space");
    } else if (a.pieceIds) {
      for (const p of a.pieceIds) {
        await page.locator(`[data-testid="piece"][data-piece-id="${p}"]`).focus();
        await page.keyboard.press("Enter");
      }
      await expect(page.getByTestId("built-piece")).toHaveCount(a.pieceIds.length);
    } else if (a.text !== undefined) {
      await page.getByTestId("greek-input").focus();
      await page.keyboard.insertText(a.text); // what a Greek system keyboard or paste delivers
    } else if (a.fields) {
      for (const [f, o] of Object.entries(a.fields)) {
        await page.locator(`[data-testid="field-option"][data-field="${f}"][data-option-id="${o}"]`).focus();
        await page.keyboard.press("Space");
      }
    }
    await page.getByTestId("submit").focus();
    await page.keyboard.press("Enter");
    await expect(page.getByTestId("feedback")).toHaveAttribute("data-correct", "true");
    await page.getByTestId("continue").focus();
    await page.keyboard.press("Enter");
    await expect(page.getByTestId("feedback")).toBeHidden();
  }
  await expect(page.getByTestId("summary")).toHaveAttribute("data-passed", "true");
});

test("the on-screen Greek keyboard types an accented form", async ({ page }) => {
  await signIn(page, newEmail("greekkb"));
  // Which questions a practice session contains is randomised, so a typed
  // answer is not guaranteed in any one session. Practise the first lesson
  // again (fresh questions each time) until one comes up.
  let typed = false;
  for (let attempt = 0; attempt < 10 && !typed; attempt++) {
    await readLessonAndStart(page, "s1-act-1");
    const id = sessionIdOf(page);
    for (let i = 0; i < 40; i++) {
      if (await page.getByTestId("summary").isVisible()) break;
      const key = await keyOf(page, id);
      if (key.typed && !typed) {
        const input = page.getByTestId("greek-input");
        await input.fill("");
        // λ, υ + acute, ε, ι typed with the on-screen keys.
        for (const name of ["lambda", "upsilon", "acute accent", "epsilon", "iota"]) {
          await page.getByRole("button", { name, exact: true }).click();
        }
        await expect(input).toHaveValue("λύει");
        await input.fill(key.typed);
        typed = true;
      } else if (key.typed) {
        await page.getByTestId("greek-input").fill(key.typed);
      } else if (key.correct.optionId) {
        await page.locator(`[data-testid="option"][data-option-id="${key.correct.optionId}"]`).click();
      } else if (key.correct.pieceIds) {
        for (const p of key.correct.pieceIds) await page.locator(`[data-testid="piece"][data-piece-id="${p}"]`).click();
      } else if (key.correct.fields) {
        for (const [f, o] of Object.entries(key.correct.fields)) {
          await page.locator(`[data-testid="field-option"][data-field="${f}"][data-option-id="${o}"]`).check({ force: true });
        }
      }
      await page.getByTestId("submit").click();
      await expect(page.getByTestId("feedback")).toBeVisible();
      await page.getByTestId("continue").click();
      await expect(page.getByTestId("feedback")).toBeHidden();
    }
    // Every session is played to its summary, so the next attempt can start a new one.
    await expect(page.getByTestId("summary")).toBeVisible();
  }
  expect(typed, "a typed-answer question appeared within ten practice sessions").toBe(true);
});
