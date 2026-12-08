import { expect, test } from "@playwright/test";

import { advanceClock, curriculum, newEmail, passLessonViaAPI, playSession, readLessonAndStart, signIn } from "./helpers";

// The whole release-candidate bundle, all six sections, as one learner. In
// every section the first lesson, the capstone lesson of each voice subsection
// and the section challenge are done in the browser; the lessons in between
// are passed through the API so the run stays a few minutes long.
test("all six sections, sixty verbs, every capstone and challenge", async ({ page }) => {
  test.setTimeout(900_000);
  await signIn(page, newEmail("course"));
  const kinds = new Set<string>();
  const cur = await curriculum(page);
  expect(cur.sections).toHaveLength(6);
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

  expect(readingLessons, "New Testament reading lessons played in the browser").toBe(14);
  const done = await curriculum(page);
  expect(done.verbsIntroduced).toBe(60);
  expect(done.sections.every((s) => s.status === "completed")).toBe(true);
  for (const k of ["lexical_choice", "greek_to_english", "english_to_greek", "assemble", "decompose", "stem_choice", "ending_choice",
    "grammar_choice", "transform", "conjugate", "parse", "nt_parse"]) {
    expect([...kinds], `exercise kinds played in the browser: ${[...kinds].join(", ")}`).toContain(k);
  }
  await page.goto("/learn");
  await expect(page.getByText("60 of 60 verbs", { exact: false }).first()).toBeVisible();
  await page.goto("/progress");
  await expect(page.getByRole("main")).toContainText("All six tenses");
  test.info().annotations.push({ type: "coverage", description: `${inBrowser} lessons in the browser, ${viaAPI} through the API` });
});
