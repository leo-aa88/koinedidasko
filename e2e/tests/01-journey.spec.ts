import { expect, test } from "@playwright/test";

import { advanceClock, answerInUI, apiGet, curriculum, keyOf, newEmail, nextStep, passLessonViaAPI, playSession, readLessonAndStart, sessionIdOf, signIn } from "./helpers";

// One learner, start to finish, through the real pages (TDD §14 E2E).
test("sign in → card → LEGO example → practice → fail → retry → unlock → resume → review → logout", async ({ page }) => {
  const email = newEmail("journey");
  const kinds = new Set<string>();

  await test.step("local email sign-in", async () => {
    await signIn(page, email);
    await expect(page.getByTestId("xp-total")).toHaveText("0");
  });

  await test.step("the path: first lesson open, the next locked with a reason", async () => {
    const first = page.locator('[data-testid="lesson-link"][data-lesson-id="s1-act-1"]');
    const second = page.locator('[data-testid="lesson-link"][data-lesson-id="s1-act-2"]');
    await expect(first).toHaveAttribute("data-status", "available");
    await expect(second).toHaveAttribute("data-status", "locked");
    await expect(page.getByText("0 of 60 verbs", { exact: false }).first()).toBeVisible();
    await first.click();
    await expect(page).toHaveURL(/\/learn\/lesson\/s1-act-1$/);
  });

  await test.step("new verb, screen 1: the headword, its meaning and counted occurrences only", async () => {
    const main = page.getByRole("main");
    await expect(main.locator(".lexeme__lemma", { hasText: "πιστεύω" })).toBeVisible();
    await expect(main.getByText("to believe", { exact: false }).first()).toBeVisible();
    await expect(main.getByText("241").first()).toBeVisible(); // NT lemma tokens, computed
    await expect(main.getByText("81").first()).toBeVisible(); // LXX lemma tokens, computed
    // One idea per screen: no verse, no pieces and no principal parts yet.
    await expect(main.locator(".passage")).toHaveCount(0);
    await expect(main.locator(".brick")).toHaveCount(0);
    await expect(main.locator(".parts")).toHaveCount(0);
  });

  await test.step("screen 2: the authentic verse and its teaching translation", async () => {
    await nextStep(page);
    const main = page.getByRole("main");
    await expect(main.getByText("John 9:38").first()).toBeVisible();
    // The dictionary form itself is the highlighted word of the verse.
    await expect(main.locator("mark", { hasText: "Πιστεύω" })).toBeVisible();
    await expect(main.getByText("“I believe, Lord”", { exact: false })).toBeVisible();
    await expect(main.getByText("Teaching translation", { exact: false }).first()).toBeVisible();
  });

  await test.step("screen 3: the pieces with what each contributes; principal parts stay folded away", async () => {
    await nextStep(page);
    const main = page.getByRole("main");
    await expect(main.locator(".brick").first()).toBeVisible();
    await expect(main.locator(".brick__role", { hasText: "meaning: believe" })).toBeVisible();
    const reference = main.locator("details.lexeme__reference");
    await expect(reference).toBeVisible();
    await expect(reference.locator(".parts")).toBeHidden();
    await reference.locator("summary").click();
    await expect(reference.locator(".parts")).toBeVisible();
  });

  await test.step("second verb is a documented closest-form exception, not an invented verse", async () => {
    await nextStep(page);
    const main = page.getByRole("main");
    await expect(main.locator(".lexeme__lemma", { hasText: "λύω" })).toBeVisible();
    await nextStep(page);
    await expect(main.locator("mark", { hasText: "λύετε" })).toBeVisible();
    await expect(main.getByText("Luke 19:33 (excerpt)").first()).toBeVisible();
    // One sentence says which form is shown; the reason is one click away.
    await expect(main.locator(".lexeme__shown > p")).toContainText("not the dictionary form");
    const why = main.locator(".lexeme__shown details");
    await expect(why.getByText("does not occur in the New Testament", { exact: false })).toBeHidden();
    await why.locator("summary").click();
    await expect(why.getByText("does not occur in the New Testament", { exact: false })).toBeVisible();
  });

  await test.step("explanations, worked LEGO example and guided try-it, then practice", async () => {
    let sawBricks = false;
    let sawGuided = false;
    for (let i = 0; i < 30; i++) {
      await expect(page.getByTestId("step-next").or(page.locator("#practice-title")).first()).toBeVisible();
      if ((await page.getByText("Worked example", { exact: false }).count()) > 0 && (await page.getByText("stem", { exact: true }).count()) > 0) {
        sawBricks = true;
      }
      const guided = page.getByTestId("guided-option");
      if ((await guided.count()) > 0) {
        await guided.first().click();
        await expect(page.getByTestId("guided-feedback")).toBeVisible();
        sawGuided = true;
      }
      if (!(await nextStep(page))) {
        break;
      }
    }
    expect(sawBricks, "a worked example with labelled bricks was shown").toBe(true);
    expect(sawGuided, "an unscored guided question was shown").toBe(true);
    await page.getByTestId("start-practice").click();
    await expect(page).toHaveURL(/\/session\//);
  });

  let failedSession = "";
  await test.step("a wrong answer gets diagnostic feedback; four misses fail the checkpoint", async () => {
    failedSession = sessionIdOf(page);
    expect(await answerInUI(page, false)).toBe(false);
    const fb = page.getByTestId("feedback");
    await expect(fb).toContainText(/not quite|incorrect|not right/i);
    await expect(fb.locator('[lang="grc"]').first()).toBeVisible(); // the correct answer and its breakdown
    await page.getByTestId("continue").click();
    await expect(page.getByTestId("feedback")).toBeHidden();
    const res = await playSession(page, new Set([0, 1, 2])); // positions restart at this call: three more misses
    res.kinds.forEach((k) => kinds.add(k));
    expect(res.passed).toBe("false");
    // Four of eight missed: 50%, "Needs practice"; what was missed is promised to review, not held as a failure.
    await expect(page.locator("#summary-title")).toHaveText("Needs practice");
    await expect(page.getByTestId("summary")).toContainText(/70% or more opens the next lesson/);
    const cur = await curriculum(page);
    expect(cur.sections[0].subsections[0].lessons[1].status).toBe("locked");
  });

  await test.step("retry at once with fresh questions and pass; the next lesson unlocks", async () => {
    await page.getByTestId("summary-retry").click();
    await expect(page).not.toHaveURL(new RegExp(failedSession));
    await expect(page).toHaveURL(/\/session\//);
    expect(sessionIdOf(page)).not.toBe(failedSession);
    const res = await playSession(page);
    res.kinds.forEach((k) => kinds.add(k));
    expect(res.passed).toBe("true");
    await expect(page.getByTestId("summary")).toContainText(/First lesson passed/);
    await expect(page.getByTestId("streak")).toHaveText("1");
    expect(Number(await page.getByTestId("xp-total").innerText())).toBeGreaterThanOrEqual(80);
    await page.getByTestId("summary-next").click();
    await expect(page).toHaveURL(/\/learn\/lesson\/s1-act-2$/);
  });

  let resumeId = "";
  await test.step("refresh mid-session resumes the saved feedback, then the same question order", async () => {
    await readLessonAndStart(page, "s1-act-2");
    resumeId = sessionIdOf(page);
    expect(await answerInUI(page, true)).toBe(true);
    await page.reload();
    await expect(page.getByTestId("feedback")).toBeVisible(); // feedback survives a reload until Continue
    await page.getByTestId("continue").click();
    await expect(page.getByTestId("feedback")).toBeHidden();
    const before = await keyOf(page, resumeId);
    await page.reload();
    await expect(page.getByTestId("submit")).toBeVisible();
    expect((await keyOf(page, resumeId)).itemId).toBe(before.itemId);
  });

  await test.step("sign out, sign in again, resume the same session and finish", async () => {
    await page.goto("/settings");
    await page.getByTestId("logout").click();
    await expect(page).toHaveURL(/\/$/);
    expect((await page.request.get("/api/v1/me")).status()).toBe(401);
    await signIn(page, email);
    await page.getByTestId("resume-session").first().click();
    await expect(page).toHaveURL(new RegExp(`/session/${resumeId}`));
    const res = await playSession(page);
    res.kinds.forEach((k) => kinds.add(k));
    expect(res.passed).toBe("true");
  });

  await test.step("a third lesson, so both translation directions have been practised", async () => {
    await readLessonAndStart(page, "s1-act-3");
    (await playSession(page)).kinds.forEach((k) => kinds.add(k));
    for (const k of ["greek_to_english", "english_to_greek", "lexical_choice", "parse"]) {
      expect([...kinds], `kinds seen so far: ${[...kinds].join(", ")}`).toContain(k);
    }
    expect(kinds.has("assemble") || kinds.has("conjugate")).toBe(true);
  });

  await test.step("review: nothing due today; a day later targets are due; filters; XP", async () => {
    type Review = { due: number; weak: number; tracked: number; retained: number };
    const today = await apiGet<Review>(page, "/review");
    expect(today.due).toBe(0);
    expect(today.tracked).toBeGreaterThan(0);

    // Exactly one day: everything learned today is due (interval 24 h), and the
    // calendar date moves on by exactly one whatever the time of day. Any more
    // than 24 h would skip a date when the suite runs late in the evening.
    await advanceClock(page, 24 * 3600);
    await page.goto("/review");
    const due = await apiGet<Review>(page, "/review");
    expect(due.due).toBeGreaterThan(0);
    await expect(page.getByTestId("start-review")).toBeVisible();
    const filters = page.getByTestId("review-filter");
    expect(await filters.count()).toBeGreaterThanOrEqual(2); // tenses and verbs learned so far
    await filters.filter({ hasText: "πιστεύω" }).first().click();
    await expect(page.getByRole("main")).toContainText("πιστεύω");
    await filters.filter({ hasText: "πιστεύω" }).first().click(); // clear the filter again
    const xpBefore = Number(await page.getByTestId("xp-total").innerText());
    await page.getByTestId("start-review").click();
    await expect(page).toHaveURL(/\/session\//);
    expect((await playSession(page)).passed).toBe("na"); // a review has a summary, not a checkpoint
    await expect(page.getByTestId("streak")).toHaveText("2");
    expect(Number(await page.getByTestId("xp-total").innerText())).toBeGreaterThan(xpBefore);
  });

  await test.step("delayed recall: three days later the same targets are due again; recalling them marks them “retained”", async () => {
    type Review = { due: number; retained: number };
    expect((await apiGet<Review>(page, "/review")).retained).toBe(0);
    await advanceClock(page, 72 * 3600);
    await page.goto("/review");
    await page.getByTestId("start-review").click();
    await expect(page).toHaveURL(/\/session\//);
    await playSession(page);
    // Recalled after one day and again after three more: the 7-day step is reached.
    expect((await apiGet<Review>(page, "/review")).retained).toBeGreaterThan(0);
    await page.goto("/progress");
    await expect(page.getByRole("main")).toContainText(/retained/i);
  });

  await test.step("verbs, settings, sources, sign out", async () => {
    await page.getByTestId("nav-verbs").click();
    await expect(page.getByTestId("verb-link").first()).toBeVisible();
    await page.goto("/verbs/eimi"); // not learned yet: not exposed
    await expect(page.getByRole("main")).not.toContainText("εἰμί");
    // A learned verb: the forms table gives the Greek subject pronoun of each
    // row, between the person and the verb form.
    await page.goto("/verbs/pisteuo");
    const table = page.locator(".paradigm__table").first();
    await expect(table.locator("thead th")).toHaveText(["Person", "Pronoun", "Greek", "English", "In the NT?"]);
    const firstRow = table.locator("tbody tr").first();
    await expect(firstRow.locator("th")).toHaveText("1st person singular");
    await expect(firstRow.locator("td").nth(0).locator('[lang="grc"]')).toHaveText("ἐγώ");
    await expect(firstRow.locator("td").nth(1)).toContainText("πιστεύω");
    await expect(table.locator("tbody tr").nth(2).locator("td").nth(0).locator('[lang="grc"]')).toHaveText(["αὐτός", "αὐτή", "αὐτό"]);
    // The plural row, once learned, completes the set; the form the New Testament lacks is marked.
    await expect(page.getByTestId("pronoun-note")).toContainText("leaves them out");
    await page.goto("/sources");
    await expect(page.getByRole("main")).toContainText("MACULA Greek");
    await expect(page.getByRole("main")).toContainText("8423afe47b9e8f24b7772e808af45c7159a6fe7e");
    await expect(page.getByRole("main")).toContainText("CC-BY-4.0");
    await page.goto("/settings");
    await page.getByTestId("logout").click();
    await expect(page).toHaveURL(/\/$/);
    await page.goto("/learn");
    await expect(page).toHaveURL(/\/$/);
  });
});

test("a poor repeat keeps the lesson completed and the next lesson open", async ({ page }) => {
  await signIn(page, newEmail("repeat"));
  await passLessonViaAPI(page, "s1-act-1");
  await readLessonAndStart(page, "s1-act-1");
  // Miss every scored question, including any extra construction question.
  const { total } = await apiGet<{ total: number }>(page, `/sessions/${sessionIdOf(page)}`);
  const res = await playSession(page, new Set(Array.from({ length: total }, (_, i) => i)));
  expect(res.passed).toBe("false");
  await expect(page.locator("#summary-title")).toHaveText("Needs reinforcement");
  const summary = page.getByTestId("summary");
  await expect(summary).toContainText("0% right without help. This lesson stays completed.");
  await expect(summary).not.toContainText("opens the next lesson");
  await expect(page.getByTestId("summary-retry")).toBeVisible();
  await page.getByTestId("summary-next").click();
  await expect(page).toHaveURL(/\/learn\/lesson\/s1-act-2$/);
  await expect(page.getByTestId("step-next")).toBeVisible();
});
