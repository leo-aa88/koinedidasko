import { expect, test, type Page } from "@playwright/test";

import { newEmail, playSession, readLessonAndStart, signIn } from "./helpers";

async function noSidewaysScroll(page: Page, where: string) {
  const { scroll, client } = await page.evaluate(() => ({ scroll: document.documentElement.scrollWidth, client: document.documentElement.clientWidth }));
  expect(scroll, `${where}: page is ${scroll}px wide in a ${client}px viewport`).toBeLessThanOrEqual(client + 1);
}

// Runs in the "mobile" project (Pixel 7 emulation, touch).
test("a phone: first lesson start to finish, and no page scrolls sideways", async ({ page }) => {
  await signIn(page, newEmail("mobile"));
  await noSidewaysScroll(page, "path");
  await page.goto("/learn/lesson/s1-act-1");
  await expect(page.getByTestId("step-next")).toBeVisible();
  await noSidewaysScroll(page, "lexical card");
  await readLessonAndStart(page, "s1-act-1");
  await noSidewaysScroll(page, "question");
  const box = await page.getByTestId("submit").boundingBox();
  expect(box!.height, "Submit is a comfortable touch target").toBeGreaterThanOrEqual(40);
  const res = await playSession(page);
  expect(res.passed).toBe("true");
  await noSidewaysScroll(page, "summary");
  for (const path of ["/learn", "/review", "/progress", "/verbs", "/verbs/lyo", "/settings", "/sources"]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await noSidewaysScroll(page, path);
  }
});

test("the narrowest supported width, 320px", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 640 });
  await signIn(page, newEmail("narrow"));
  await noSidewaysScroll(page, "path at 320");
  await readLessonAndStart(page, "s1-act-1");
  await noSidewaysScroll(page, "question at 320");
  await playSession(page);
  await noSidewaysScroll(page, "summary at 320");
  await page.goto("/verbs/pisteuo");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await noSidewaysScroll(page, "verb detail at 320");
});
