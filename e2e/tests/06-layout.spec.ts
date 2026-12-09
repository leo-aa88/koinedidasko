import { expect, test } from "@playwright/test";

import { newEmail, passLessonViaAPI, signIn } from "./helpers";

// Between a phone and a wide desktop: no page scrolls sideways, the logo is
// always shown at its real proportions, and from tablet width up a verb's
// forms table fits without a scroll bar of its own.
test("tablet and laptop widths: nothing scrolls sideways, the logo keeps its shape, the forms table fits", async ({ page }) => {
  // The public header first, as a visitor sees it.
  for (const width of [320, 390, 479, 480, 599, 600, 700, 859, 860, 1000, 1280]) {
    await page.setViewportSize({ width, height: 900 });
    for (const path of ["/", "/privacy"]) {
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      const m = await page.evaluate(() => ({ scroll: document.documentElement.scrollWidth, client: document.documentElement.clientWidth }));
      expect(m.scroll, `${path} at ${width}px as a visitor: the page is ${m.scroll}px wide`).toBeLessThanOrEqual(m.client + 1);
    }
  }
  await signIn(page, newEmail("layout"));
  await passLessonViaAPI(page, "s1-act-1");
  await passLessonViaAPI(page, "s1-act-2");
  for (const width of [320, 390, 600, 700, 760, 780, 800, 860, 899, 900, 1000, 1099, 1100, 1179, 1180, 1280, 1600]) {
    await page.setViewportSize({ width, height: 900 });
    for (const path of ["/learn", "/verbs/pisteuo", "/review", "/", "/terms"]) {
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      const m = await page.evaluate(() => {
        const logo = Array.from(document.querySelectorAll<HTMLImageElement>(".brand img")).find((img) => img.offsetParent !== null);
        const box = logo?.getBoundingClientRect();
        return {
          scroll: document.documentElement.scrollWidth,
          client: document.documentElement.clientWidth,
          // drawn width : height against the image's own proportions
          logoRatio: box && logo && box.height > 0 ? box.width / box.height / (logo.naturalWidth / logo.naturalHeight) : 0,
          logoHeight: box ? box.height : 0,
          tables: Array.from(document.querySelectorAll(".table-scroll")).map((el) => el.scrollWidth - el.clientWidth),
        };
      });
      const where = `${path} at ${width}px`;
      expect(m.scroll, `${where}: the page is ${m.scroll}px wide`).toBeLessThanOrEqual(m.client + 1);
      expect(m.logoHeight, `${where}: the logo is not shown`).toBeGreaterThan(30);
      expect(Math.abs(m.logoRatio - 1), `${where}: the logo is squeezed`).toBeLessThan(0.03);
      if (width >= 760) {
        for (const overflow of m.tables) {
          expect(overflow, `${where}: the forms table needs its own scroll bar`).toBeLessThanOrEqual(1);
        }
      }
    }
  }
  // The table answers "In the NT?" in one word.
  await page.goto("/verbs/pisteuo");
  const firstRow = page.locator(".paradigm__table tbody tr").first();
  await expect(firstRow.locator("td").last()).toHaveText("yes");
});
