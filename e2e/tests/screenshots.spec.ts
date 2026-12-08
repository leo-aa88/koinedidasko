import { test, type Page } from "@playwright/test";

import { answerInUI, keyOf, newEmail, nextStep, sessionIdOf, signIn } from "./helpers";

// Design review tool, not a test: `SHOTS=1 npx playwright test screenshots`
// writes one PNG per screen to e2e/shots/<project>/.
test.skip(!process.env.SHOTS, "set SHOTS=1 to capture screenshots");

async function shot(page: Page, name: string, full = true) {
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({ path: `shots/${test.info().project.name}/${name}.png`, fullPage: full });
}

test("capture every screen", async ({ page }) => {
  test.setTimeout(300_000);
  if (test.info().project.name === "desktop") {
    await page.setViewportSize({ width: 1600, height: 940 });
  }
  await page.goto("/");
  await shot(page, "01-landing");
  await shot(page, "01-landing-fold", false);
  if (process.env.SHOTS === "landing") return;
  await page.goto("/sources");
  await shot(page, "02-sources");
  const email = newEmail("shots");
  await page.goto("/");
  await page.getByTestId("email-input").fill(email);
  await page.getByTestId("send-link").click();
  await page.getByTestId("dev-mail-link").waitFor();
  await shot(page, "03-check-email");
  await page.goto((await page.getByTestId("dev-mail-link").getAttribute("href"))!);
  await page.getByTestId("confirm-continue").waitFor();
  await shot(page, "04-confirm");
  await signIn(page, newEmail("shots"));
  await shot(page, "05-learn", false);

  await page.goto("/learn/lesson/s1-act-1");
  await page.getByTestId("step-next").waitFor();
  for (let i = 0; i < 30; i++) {
    await shot(page, `06-lesson-step-${String(i + 1).padStart(2, "0")}`);
    if (!(await nextStep(page))) break;
  }
  await shot(page, "07-lesson-ready");
  await page.getByTestId("start-practice").click();
  await page.waitForURL(/\/session\//);
  const id = sessionIdOf(page);
  const seen = new Set<string>();
  for (let i = 0; i < 40; i++) {
    if (await page.getByTestId("summary").isVisible()) break;
    const key = await keyOf(page, id);
    const first = !seen.has(key.kind);
    seen.add(key.kind);
    if (first) await shot(page, `08-item-${key.kind}`);
    const wrong = first && seen.size === 2;
    if (first && key.correct.pieceIds) {
      // Building a form: capture the row half-way, then built, then checked.
      const ids = key.correct.pieceIds;
      for (const [n, piece] of ids.entries()) {
        await page.locator(`[data-testid="piece"][data-piece-id="${piece}"]`).click();
        if (n === 0 && ids.length > 1) await shot(page, "08b-assemble-one-placed");
      }
      await page.waitForTimeout(400);
      await shot(page, "08c-assemble-built");
      await page.getByTestId("submit").click();
      await page.getByTestId("feedback").waitFor();
      await page.waitForTimeout(400);
      await shot(page, "09-feedback-assemble-right");
      await page.getByTestId("continue").click();
      await page.getByTestId("feedback").waitFor({ state: "hidden" });
      continue;
    }
    await answerInUI(page, !wrong);
    if (first) await shot(page, `09-feedback-${key.kind}-${wrong ? "wrong" : "right"}`);
    await page.getByTestId("continue").click();
    await page.getByTestId("feedback").waitFor({ state: "hidden" });
  }
  await page.getByTestId("summary").waitFor();
  await shot(page, "10-summary");
  for (const [path, name] of [["/learn", "11-learn-after"], ["/review", "12-review"], ["/progress", "13-progress"], ["/verbs", "14-verbs"], ["/verbs/pisteuo", "15-verb-detail"], ["/settings", "16-settings"]]) {
    await page.goto(path);
    await page.getByRole("heading", { level: 1 }).waitFor();
    await shot(page, name, name !== "11-learn-after");
  }
});
