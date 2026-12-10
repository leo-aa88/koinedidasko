import { test, type Page } from "@playwright/test";

import { advanceClock, answerInUI, apiGet, keyOf, newEmail, nextStep, passLessonViaAPI, sessionIdOf, signIn } from "./helpers";

// Design review tool, not a test: `SHOTS=1 npx playwright test screenshots`
// writes one PNG per screen to e2e/shots/<project>/.
test.skip(!process.env.SHOTS, "set SHOTS=1 to capture screenshots");

async function shot(page: Page, name: string, full = true) {
  await page.evaluate(() => document.fonts.ready);
  // Let entrance animations finish (pieces arrive one after another), for at
  // most a second and a half; endless ones never hold the picture up.
  await page.evaluate(() =>
    Promise.race([
      Promise.all(
        document
          .getAnimations()
          .filter((a) => a.effect?.getComputedTiming().iterations !== Infinity)
          .map((a) => a.finished.catch(() => undefined)),
      ),
      new Promise((done) => setTimeout(done, 1500)),
    ]),
  );
  await page.screenshot({ path: `shots/${test.info().project.name}/${name}.png`, fullPage: full });
}

test("capture every screen", async ({ page }) => {
  test.skip(process.env.SHOTS === "tables", "SHOTS=tables captures the formation tables only");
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

// The three new-verb screens for other kinds of verb: a contract verb whose
// dictionary spelling never occurs (λαλέω) and a verb learned as whole words (εἰμί).
test("capture the verb screens of other kinds of verb", async ({ page }) => {
  test.skip(process.env.SHOTS === "tables", "SHOTS=tables captures the formation tables only");
  test.setTimeout(300_000);
  if (process.env.SHOTS === "landing") return;
  if (test.info().project.name === "desktop") {
    await page.setViewportSize({ width: 1600, height: 940 });
  }
  await signIn(page, newEmail("shots-verbs"));
  const lessons = ["s1-act-1", "s1-act-2", "s1-act-3", "s1-act-4", "s1-act-5", "s1-act-6", "s1-act-7", "s1-act-8"];
  const wanted: Record<string, string> = { "s1-act-6": "laleo", "s1-act-8": "eimi" };
  for (const lesson of lessons) {
    if (wanted[lesson]) {
      await page.goto(`/learn/lesson/${lesson}`);
      await page.getByTestId("step-next").waitFor();
      for (let i = 0; i < 3; i++) {
        await shot(page, `20-verb-${wanted[lesson]}-${i + 1}`);
        if (!(await nextStep(page))) break;
      }
    }
    await passLessonViaAPI(page, lesson);
  }
  // The forms table of a learned verb, with the subject pronouns.
  await page.goto("/verbs/eimi");
  await page.getByTestId("form-breakdown").first().waitFor();
  await shot(page, "21-verb-eimi-forms");
});

// Every model paradigm shown in a lesson step (ADR 0014), across the whole
// course: `SHOTS=tables npx playwright test screenshots` writes one PNG per
// table to e2e/shots/<project>/tables/.
test("capture the formation tables of every lesson", async ({ page }) => {
  test.skip(process.env.SHOTS !== "tables", "set SHOTS=tables to capture the formation tables");
  test.setTimeout(900_000);
  if (test.info().project.name === "desktop") {
    await page.setViewportSize({ width: 1600, height: 940 });
  }
  await signIn(page, newEmail("shots-tables"));
  const course = await apiGet<{ sections: { subsections: { lessons: { id: string }[] }[] }[] }>(page, "/curriculum");
  const lessons = course.sections.flatMap((section) => section.subsections.flatMap((sub) => sub.lessons.map((lesson) => lesson.id)));
  for (const [done, lesson] of lessons.entries()) {
    if (done > 0 && done % 20 === 0) {
      await advanceClock(page, 16 * 60); // let the per-learner session limit window roll over
    }
    const view = await apiGet<{ steps: { table?: unknown }[] }>(page, `/lessons/${lesson}`);
    if (view.steps.some((step) => step.table)) {
      await page.goto(`/learn/lesson/${lesson}`);
      await page.getByTestId("step-next").waitFor();
      let n = 0;
      for (let i = 0; i < 40; i++) {
        if (await page.getByTestId("formation-table").isVisible()) {
          n++;
          await page.evaluate(() => document.fonts.ready);
          await page.locator(".focus-grid__main").screenshot({ path: `shots/${test.info().project.name}/tables/${lesson}-${n}.png` });
        }
        if (!(await nextStep(page))) break;
      }
    }
    await passLessonViaAPI(page, lesson);
  }
});
