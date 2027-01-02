import { expect, type APIResponse, type Page } from "@playwright/test";

import { ORIGIN } from "../playwright.config";

export type Key = {
  itemId: string;
  kind: string;
  typed?: string;
  correct: Answer;
  wrong: Answer;
};
type Answer = { optionId?: string; pieceIds?: string[]; text?: string; fields?: Record<string, string> };

let counter = 0;
export function newEmail(tag = "learner"): string {
  counter += 1;
  return `${tag}-${Date.now().toString(36)}-${counter}@example.org`;
}

async function data<T>(res: APIResponse): Promise<T> {
  expect(res.ok(), `${res.url()} → ${res.status()} ${await res.text()}`).toBeTruthy();
  return ((await res.json()) as { data: T }).data;
}

/** Sign in through the real pages, using the local fake mailbox. */
export async function signIn(page: Page, email: string): Promise<void> {
  await page.goto("/");
  await page.getByTestId("email-input").fill(email);
  await page.getByTestId("send-link").click();
  await expect(page).toHaveURL(/\/auth\/check-email/);
  const link = page.getByTestId("dev-mail-link");
  await expect(link).toBeVisible();
  const href = await link.getAttribute("href");
  expect(href).toContain("/auth/confirm#token=");
  await page.goto(href!);
  // The token must leave the address bar before anything is submitted.
  await expect(page).toHaveURL(/\/auth\/confirm$/);
  await page.getByTestId("confirm-continue").click();
  await expect(page).toHaveURL(/\/learn$/);
}

async function csrfHeaders(page: Page): Promise<Record<string, string>> {
  const cookies = await page.context().cookies(ORIGIN);
  const token = cookies.find((c) => c.name === "gombit_csrf")?.value ?? "";
  return { "X-CSRF-Token": decodeURIComponent(token), Origin: ORIGIN, "Content-Type": "application/json" };
}

export async function apiGet<T>(page: Page, path: string): Promise<T> {
  return data<T>(await page.request.get(`/api/v1${path}`));
}

export async function apiPost<T>(page: Page, path: string, body?: unknown): Promise<T> {
  return data<T>(await page.request.post(`/api/v1${path}`, { headers: await csrfHeaders(page), data: body ?? {} }));
}

export async function advanceClock(page: Page, seconds: number): Promise<void> {
  await apiPost(page, "/dev/clock", { advanceSeconds: seconds });
}

export function sessionIdOf(page: Page): string {
  const m = /\/session\/([0-9a-f-]{36})/.exec(page.url());
  expect(m, `not on a session page: ${page.url()}`).not.toBeNull();
  return m![1];
}

/** The answer key of the current item: a test-only endpoint the UI never calls. */
export async function keyOf(page: Page, sessionId: string): Promise<Key> {
  return apiGet<Key>(page, `/dev/sessions/${sessionId}/key`);
}

/** Enter an answer with the real controls, submit, and return the feedback verdict. */
export async function answerInUI(page: Page, correct: boolean): Promise<boolean> {
  const id = sessionIdOf(page);
  const key = await keyOf(page, id);
  const a = correct ? key.correct : key.wrong;
  if (a.optionId) {
    await page.locator(`[data-testid="option"][data-option-id="${a.optionId}"]`).click();
  } else if (a.pieceIds) {
    for (const piece of a.pieceIds) {
      await page.locator(`[data-testid="piece"][data-piece-id="${piece}"]`).click();
    }
  } else if (a.text !== undefined) {
    await page.getByTestId("greek-input").fill(a.text);
  } else if (a.fields) {
    for (const [field, option] of Object.entries(a.fields)) {
      const radio = page.locator(`[data-testid="field-option"][data-field="${field}"][data-option-id="${option}"]`);
      // On a phone the bar with the button covers the foot of the page; a forced click would land on it.
      await radio.evaluate((el) => el.scrollIntoView({ block: "center" }));
      await radio.check({ force: true });
    }
  }
  await page.getByTestId("submit").click();
  const feedback = page.getByTestId("feedback");
  await expect(feedback).toBeVisible();
  return (await feedback.getAttribute("data-correct")) === "true";
}

/** Play the open session to its summary. `wrong` lists item positions to miss. */
export async function playSession(
  page: Page,
  wrong: Set<number> = new Set(),
): Promise<{ kinds: Set<string>; passed: string | null; questions: number; verses: string[] }> {
  const kinds = new Set<string>();
  // The reference of the verse shown with each question, "" when none is shown.
  const verses: string[] = [];
  for (let i = 0; i < 80; i++) {
    if (await page.getByTestId("summary").isVisible()) {
      return { kinds, passed: await page.getByTestId("summary").getAttribute("data-passed"), questions: verses.length, verses };
    }
    const key = await keyOf(page, sessionIdOf(page));
    kinds.add(key.kind);
    await expect(page.getByTestId("submit")).toBeVisible();
    const verse = page.locator(".question .passage .passage__ref");
    verses.push((await verse.count()) > 0 ? ((await verse.first().textContent()) ?? "").trim() : "");
    const verdict = await answerInUI(page, !wrong.has(i));
    expect(verdict).toBe(!wrong.has(i));
    await page.getByTestId("continue").click();
    await expect(page.getByTestId("feedback")).toBeHidden();
  }
  throw new Error("session did not end");
}

/**
 * Move one teaching step forward and wait until the page has really moved:
 * either the next step is shown or the practice panel has replaced the steps.
 * Returns false when the practice panel is already showing.
 */
export async function nextStep(page: Page, press: "click" | "keyboard" = "click"): Promise<boolean> {
  const next = page.getByTestId("step-next");
  const panel = page.locator("#practice-title");
  await expect(next.or(panel).first()).toBeVisible();
  if (await panel.isVisible()) {
    return false;
  }
  const before = await page.locator(".step .eyebrow").textContent();
  if (press === "keyboard") {
    await next.focus();
    await page.keyboard.press("Enter");
  } else {
    await next.click();
  }
  // One atomic check in the page: the practice panel replaced the steps, or
  // the step counter moved on.
  await page.waitForFunction((was) => {
    if (document.getElementById("practice-title")) {
      return true;
    }
    const label = document.querySelector(".step .eyebrow");
    return label !== null && label.textContent !== was;
  }, before, { timeout: 15_000 });
  return true;
}

/** Read every teaching step of a lesson in the browser, then start its practice. */
export async function readLessonAndStart(page: Page, lessonId: string): Promise<void> {
  await page.goto(`/learn/lesson/${lessonId}`);
  for (let i = 0; i < 60 && (await nextStep(page)); i++) {
    // each step is displayed before the next is requested
  }
  await page.getByTestId("start-practice").click();
  await expect(page).toHaveURL(/\/session\//);
}

type LessonView = { steps: { id: string; seen: boolean }[] };
type SessionView = { id: string; status: string; item?: { id: string }; summary?: { checkpoint?: { passed: boolean; reasons: string[] } } };

/** Pass a lesson through the API only (used to reach later sections quickly). */
export async function passLessonViaAPI(page: Page, lessonId: string): Promise<void> {
  const lesson = await apiGet<LessonView>(page, `/lessons/${lessonId}`);
  for (const step of lesson.steps) {
    if (!step.seen) {
      await apiPost(page, `/lessons/${lessonId}/steps/${encodeURIComponent(step.id)}/complete`);
    }
  }
  let s = await apiPost<SessionView>(page, "/sessions", { kind: "lesson", lessonId });
  for (let i = 0; s.status === "active" && i < 80; i++) {
    const key = await keyOf(page, s.id);
    await apiPost(page, `/sessions/${s.id}/items/${key.itemId}/answer`, {
      idempotencyKey: `e2e${Date.now().toString(36)}${Math.random().toString(36).slice(2, 12)}`,
      response: key.correct,
    });
    s = await apiPost<SessionView>(page, `/sessions/${s.id}/items/${key.itemId}/continue`);
  }
  expect(s.summary?.checkpoint?.passed, `${lessonId}: ${JSON.stringify(s.summary?.checkpoint?.reasons)}`).toBe(true);
}

export type Curriculum = {
  verbsIntroduced: number;
  verbsTotal: number;
  sections: { id: string; status: string; subsections: { voice: string; lessons: { id: string; status: string; kind: string }[] }[] }[];
};

export async function curriculum(page: Page): Promise<Curriculum> {
  return apiGet<Curriculum>(page, "/curriculum");
}

/**
 * Wait until the entrance animations on the screen have finished (the pieces
 * of a verb fade in one after another), for at most a second and a half;
 * endless ones never hold the test up. A measurement taken half-way through
 * a fade sees text that is not there yet.
 */
export async function settled(page: Page): Promise<void> {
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
}
