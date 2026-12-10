import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import { apiGet, newEmail, nextStep, passLessonViaAPI, settled, signIn } from "./helpers";

// The model paradigm shown with the explanation of a pattern (ADR 0014).

type Piece = { kind: string; text: string; label: string };
type Row = { pn: string; person: string; new: boolean; pieces: Piece[] | null; surface: string; english: string; voiceNote?: string };
type Table = { title: string; lemma: string; column?: string; whole: boolean; rows: Row[] };
type Lesson = { steps: { id: string; kind: string; body?: string[]; table?: Table }[] };

/** The lesson's first table as the server sends it. */
async function served(page: Page, lessonId: string): Promise<Table> {
  const lesson = await apiGet<Lesson>(page, `/lessons/${lessonId}`);
  const step = lesson.steps.find((s) => s.table);
  expect(step, `${lessonId} has a step with a table`).toBeTruthy();
  return step!.table!;
}

/** Walk the lesson's steps until the one with a table is on the screen. */
async function openTableStep(page: Page, lessonId: string) {
  await page.goto(`/learn/lesson/${lessonId}`);
  await expect(page.getByTestId("step-next")).toBeVisible();
  const table = page.getByTestId("formation-table");
  for (let i = 0; i < 40 && !(await table.isVisible()); i++) {
    expect(await nextStep(page), `${lessonId}: a step shows the table before practice`).toBe(true);
  }
  await expect(table).toBeVisible();
  return table;
}

const heads = (page: Page) => page.locator('[data-testid="formation-table"] thead th:visible').allTextContents();
const rows = (page: Page) => page.locator('[data-testid="formation-table"] tbody tr');

/** What the page shows in each row, read from the DOM. */
async function shown(page: Page) {
  return rows(page).evaluateAll((trs) =>
    trs.map((tr) => ({
      pn: tr.getAttribute("data-pn"),
      new: tr.getAttribute("data-new") === "true",
      marked: tr.querySelector(".formation__new") !== null,
      pieces: Array.from(tr.querySelectorAll(".formation__piece")).map((el) => ({
        kind: el.getAttribute("data-kind"),
        text: el.querySelector(".greek")?.textContent ?? "",
        colour: getComputedStyle(el).backgroundColor,
      })),
      form: tr.querySelector(".formation__form > .greek")?.textContent ?? "",
      meaning: tr.querySelector(".formation__meaning")?.textContent ?? "",
      // every Greek string of the row is marked as Greek
      greekMarked: Array.from(tr.querySelectorAll(".greek")).every((el) => el.getAttribute("lang") === "grc"),
    })),
  );
}

async function scan(page: Page, where: string) {
  // A piece caught half-way through its fade-in reads as low contrast.
  await settled(page);
  const results = await new AxeBuilder({ page: page as never }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  const serious = results.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(serious.map((v) => `${v.id}: ${v.help} (${v.nodes.length})`), `axe on ${where}`).toEqual([]);
}

test("the first two lessons show their endings as a table taken from the server", async ({ page }) => {
  // Wide enough for the meaning to have a column of its own.
  await page.setViewportSize({ width: 1600, height: 940 });
  await signIn(page, newEmail("formation"));

  // Lesson 1, singular: three forms, a column of endings, nothing else.
  const first = await served(page, "s1-act-1");
  await openTableStep(page, "s1-act-1");
  await expect(page.locator('[data-testid="formation-table"] caption')).toHaveText("λύω · present active");
  expect(await heads(page)).toEqual(["Person", "Pronoun", "Ending", "Form", "Meaning"]);
  let got = await shown(page);
  expect(got.map((r) => r.pn)).toEqual(["1sg", "2sg", "3sg"]);
  expect(got.map((r) => r.form)).toEqual(["λύω", "λύεις", "λύει"]);
  expect(got.map((r) => r.pieces.map((p) => p.text).join("+"))).toEqual(["ω", "εις", "ει"]);
  expect(got.every((r) => r.pieces.every((p) => p.kind === "ending"))).toBe(true);
  // All three are new, so none is singled out.
  expect(got.every((r) => r.new)).toBe(true);
  expect(got.some((r) => r.marked)).toBe(false);
  expect(got.every((r) => r.greekMarked)).toBe(true);
  // The page spells nothing itself: forms, pieces and meanings are the server's.
  expect(got.map((r) => [r.form, r.meaning, r.pieces.map((p) => p.text)])).toEqual(
    first.rows.map((r) => [r.surface, r.english, (r.pieces ?? []).map((p) => p.text)]),
  );
  // The prose stays, without the sentence the table replaces.
  const prose = await page.locator(".step .step__paragraph").allTextContents();
  expect(prose.length).toBeGreaterThan(0);
  expect(prose.join(" ")).not.toMatch(/Singular endings:/);
  await expect(page.locator("#pieces-key-title")).toBeVisible();
  await scan(page, "lesson 1: the endings table");

  // Lesson 2, plural: the whole paradigm of the same verb, the plural new.
  await passLessonViaAPI(page, "s1-act-1");
  const second = await served(page, "s1-act-2");
  expect(second.lemma, "the same model verb for singular and plural").toBe(first.lemma);
  await openTableStep(page, "s1-act-2");
  await expect(page.locator('[data-testid="formation-table"] caption')).toHaveText("λύω · present active");
  // A connecting vowel stands beside the ending now, so the column is the formation.
  expect(await heads(page)).toEqual(["Person", "Pronoun", "Formation", "Form", "Meaning"]);
  got = await shown(page);
  expect(got.map((r) => r.pn)).toEqual(["1sg", "2sg", "3sg", "1pl", "2pl", "3pl"]);
  expect(got.map((r) => r.new)).toEqual([false, false, false, true, true, true]);
  expect(got.map((r) => r.marked), "the new rows say so in words, not only in colour").toEqual([false, false, false, true, true, true]);
  expect(got[3].pieces.map((p) => `${p.kind}:${p.text}`)).toEqual(["vowel:ο", "ending:μεν"]);
  expect(got[3].form).toBe("λύομεν");
  // The two kinds of piece keep their own colours.
  expect(got[3].pieces[0].colour).not.toBe(got[3].pieces[1].colour);
  expect(got.map((r) => [r.form, r.meaning, r.pieces.map((p) => p.text)])).toEqual(
    second.rows.map((r) => [r.surface, r.english, (r.pieces ?? []).map((p) => p.text)]),
  );
  await expect(page.locator(".formation__note")).toContainText("new");
  await scan(page, "lesson 2: the paradigm table");

  // From a phone to a desktop the page never scrolls sideways, and form and
  // meaning are both on the screen: side by side where there is room, the
  // meaning under the form where there is not.
  for (const width of [320, 360, 412, 600, 768, 1024, 1280, 1600]) {
    await page.setViewportSize({ width, height: 900 });
    const m = await page.evaluate(() => {
      const visible = (el: Element | null) => el !== null && getComputedStyle(el).display !== "none";
      const row = document.querySelector('[data-testid="formation-table"] tbody tr:nth-child(4)')!;
      const box = document.querySelector('[data-testid="formation-table"]')!;
      const form = row.querySelector(".formation__form > .greek")!.getBoundingClientRect();
      const frame = box.getBoundingClientRect();
      return {
        scroll: document.documentElement.scrollWidth,
        client: document.documentElement.clientWidth,
        column: visible(row.querySelector(".formation__meaning")),
        inline: visible(row.querySelector(".formation__meaning-inline")),
        formInView: form.left >= frame.left && form.right <= frame.right + 1,
      };
    });
    expect(m.scroll, `at ${width}px the page is ${m.scroll}px wide`).toBeLessThanOrEqual(m.client + 1);
    expect(Number(m.column) + Number(m.inline), `at ${width}px the meaning is shown exactly once`).toBe(1);
    expect(m.formInView, `at ${width}px the form is inside the table's frame without scrolling`).toBe(true);
  }
  await page.setViewportSize({ width: 360, height: 800 });
  await scan(page, "lesson 2: the paradigm table on a phone");
});

test("a contract verb shows its uncontracted pieces; an irregular verb is a table of whole words", async ({ page }) => {
  await page.setViewportSize({ width: 1600, height: 940 });
  await signIn(page, newEmail("formation-kinds"));
  for (const lesson of ["s1-act-1", "s1-act-2", "s1-act-3", "s1-act-4", "s1-act-5"]) {
    await passLessonViaAPI(page, lesson);
  }

  // λαλέω: stem vowel, connecting vowel and ending apart, the contracted spelling beside them.
  const contract = await served(page, "s1-act-6");
  expect(contract.column).toBe("Formation");
  await openTableStep(page, "s1-act-6");
  await expect(page.locator('[data-testid="formation-table"] caption')).toHaveText("λαλέω · present active");
  let got = await shown(page);
  expect(got).toHaveLength(6);
  expect(got[3].pieces.map((p) => `${p.kind}:${p.text}`)).toEqual(["stem:λαλε", "vowel:ο", "ending:μεν"]);
  expect(got[3].form).toBe("λαλοῦμεν");
  // These endings are not new: the contraction is. No row is singled out.
  expect(got.some((r) => r.marked)).toBe(false);
  expect(got.map((r) => [r.form, r.pieces.map((p) => p.text)])).toEqual(contract.rows.map((r) => [r.surface, (r.pieces ?? []).map((p) => p.text)]));

  await passLessonViaAPI(page, "s1-act-6");
  await passLessonViaAPI(page, "s1-act-7");

  // εἰμί: no column of pieces, because the course has none for these forms.
  const whole = await served(page, "s1-act-8");
  expect(whole.whole).toBe(true);
  expect(whole.column ?? "").toBe("");
  await openTableStep(page, "s1-act-8");
  expect(await heads(page)).toEqual(["Person", "Pronoun", "Form", "Meaning"]);
  got = await shown(page);
  expect(got.map((r) => r.form)).toEqual(whole.rows.map((r) => r.surface));
  expect(got.every((r) => r.pieces.length === 0)).toBe(true);
  await scan(page, "εἰμί: the table of whole words");
});
