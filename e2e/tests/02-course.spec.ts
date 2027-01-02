import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import { advanceClock, apiGet, curriculum, newEmail, nextStep, passLessonViaAPI, playSession, readLessonAndStart, settled, signIn } from "./helpers";

type Nominal = { title: string; genders: string[]; groups: { number: string; rows: { case: string; cells: { surface: string; new: boolean }[] }[] }[] };
type Lesson = { steps: { id: string; nominal?: Nominal }[] };

async function scan(page: Page, where: string) {
  await settled(page);
  const results = await new AxeBuilder({ page: page as never }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  const serious = results.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(serious.map((v) => `${v.id}: ${v.help} (${v.nodes.length})`), `axe on ${where}`).toEqual([]);
}

/** The gender, case and number table on the screen: one string per form, "–" where there is none. */
const nominalForms = (page: Page) =>
  page.getByTestId("nominal-table").locator("tbody tr").evaluateAll((trs) =>
    trs.filter((tr) => tr.querySelector("td")).map((tr) => Array.from(tr.querySelectorAll("td")).map((td) => td.querySelector(".nominal__form .greek")?.textContent ?? "–")),
  );

/** What the page shows of participles once their foundations are passed (ADR 0019). */
async function participlePages(page: Page) {
  // The step that adds the feminine and neuter: a table taken from the server, its new forms marked in words.
  const lesson = await apiGet<Lesson>(page, "/lessons/s7-nom-2");
  const served = lesson.steps.find((s) => s.nominal)!.nominal!;
  await page.goto("/learn/lesson/s7-nom-2");
  await page.getByRole("button", { name: "Reread the steps" }).click();
  const table = page.getByTestId("nominal-table");
  for (let i = 0; i < 20 && !(await table.isVisible()); i++) {
    await nextStep(page);
  }
  await expect(table.locator("caption")).toHaveText(served.title);
  expect(served.genders).toEqual(["masculine", "feminine", "neuter"]);
  expect(await nominalForms(page)).toEqual(served.groups.flatMap((g) => g.rows.map((r) => r.cells.map((c) => c.surface || "–"))));
  await expect(table.locator(".nominal__new")).toHaveCount(2);
  await scan(page, "the participle table");

  // The verb page: the participle stands beside the finite paradigms, and each form can be taken apart.
  await page.goto("/verbs/echo");
  const participle = page.locator("section.paradigm", { has: page.getByTestId("nominal-table") });
  await expect(participle.locator("caption")).toContainText("present active participle");
  await expect(participle.getByTestId("form-breakdown")).toHaveCount(24);
  await participle.locator('[data-form-id="echo.ptcp.pres.act.f.gen.sg"] button').click();
  await expect(participle.locator(".breakdown .brick--participle")).toBeVisible();
  await expect(participle.locator(".breakdown .brick--case")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), "the verb page does not scroll sideways").toBe(true);
  await scan(page, "a verb with a participle");

  // Review can be narrowed to participles, apart from the present indicative.
  await page.goto("/review");
  const filter = page.locator('[data-testid="review-filter"][data-filter-id="ptcp.pres"]');
  await expect(filter).toContainText("present participle");
  await filter.click();
  await expect(filter).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByText("Something went wrong")).toHaveCount(0);
}

// The whole bundle, the six sections on the indicative and the draft
// foundations of section 7, as one learner. In every section the first lesson, the capstone lesson of each voice subsection
// and the section challenge are done in the browser; the lessons in between
// are passed through the API so the run stays a few minutes long.
test("every section, sixty verbs, every capstone and challenge", async ({ page }) => {
  test.setTimeout(900_000);
  await signIn(page, newEmail("course"));
  const kinds = new Set<string>();
  const cur = await curriculum(page);
  expect(cur.sections).toHaveLength(7);
  expect(cur.verbsTotal).toBe(60);

  let viaAPI = 0;
  let inBrowser = 0;
  let readingLessons = 0;
  for (const section of cur.sections) {
    let firstOfSection = true;
    for (const sub of section.subsections) {
      for (const lesson of sub.lessons) {
        const ui = firstOfSection || lesson.kind === "capstone" || lesson.kind === "challenge";
        firstOfSection = false;
        if (!ui) {
          await passLessonViaAPI(page, lesson.id);
          if (++viaAPI % 25 === 0) {
            await advanceClock(page, 16 * 60); // let the per-learner session limit window roll over
          }
          continue;
        }
        await readLessonAndStart(page, lesson.id);
        const res = await playSession(page);
        res.kinds.forEach((k) => kinds.add(k));
        expect(res.passed, lesson.id).toBe("true");
        if (lesson.kind !== "lesson") {
          expect([...res.kinds], `${lesson.id} ends with a New Testament passage`).toContain("nt_parse");
        }
        if (lesson.kind === "capstone") {
          // "Reading … in the New Testament": every question shows a real verse, no verse twice.
          expect(res.questions, lesson.id).toBeGreaterThanOrEqual(10);
          expect(res.verses.filter((v) => v === ""), `${lesson.id}: questions without a verse`).toHaveLength(0);
          expect(new Set(res.verses).size, `${lesson.id}: a verse was repeated`).toBe(res.verses.length);
          readingLessons++;
        }
        inBrowser++;
      }
    }
    const now = await curriculum(page);
    expect(now.sections.find((s) => s.id === section.id)?.status, section.id).toBe("completed");
  }

  expect(readingLessons, "New Testament reading lessons played in the browser").toBe(15);
  const done = await curriculum(page);
  expect(done.verbsIntroduced).toBe(60);
  expect(done.sections.every((s) => s.status === "completed")).toBe(true);
  for (const k of ["lexical_choice", "greek_to_english", "english_to_greek", "assemble", "decompose", "stem_choice", "ending_choice",
    "grammar_choice", "transform", "conjugate", "parse", "nt_parse"]) {
    expect([...kinds], `exercise kinds played in the browser: ${[...kinds].join(", ")}`).toContain(k);
  }
  await participlePages(page);
  await page.goto("/learn");
  await expect(page.getByText("60 of 60 verbs", { exact: false }).first()).toBeVisible();
  await page.goto("/progress");
  await expect(page.getByRole("main")).toContainText("All six tenses");
  test.info().annotations.push({ type: "coverage", description: `${inBrowser} lessons in the browser, ${viaAPI} through the API` });
});
