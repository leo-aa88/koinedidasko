import { expect, test } from "@playwright/test";

import { ORIGIN } from "../playwright.config";

// This server is not production, so everything is noindex here. The production
// side of the rules is covered by the Go tests (internal/seo, internal/app).

test("the sitemap lists public pages, each served with its own title, description and address", async ({ page, request }) => {
  const sitemap = await request.get("/sitemap.xml");
  expect(sitemap.status()).toBe(200);
  expect(sitemap.headers()["content-type"]).toContain("application/xml");
  const urls = [...(await sitemap.text()).matchAll(/<loc>([^<]+)<\/loc>/g)].map((m) => m[1]!);
  expect(urls).toEqual(["/", "/sources", "/privacy", "/terms"].map((path) => ORIGIN + path));

  for (const url of urls) {
    const served = await request.get(url);
    expect(served.status(), url).toBe(200);
    const title = /<title>([^<]+)<\/title>/.exec(await served.text())?.[1];
    await page.goto(url);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    // What the server sent is what the page calls itself once it runs.
    await expect(page, url).toHaveTitle(title!);
    await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", url);
    await expect(page.locator('meta[name="description"]')).toHaveCount(1);
    await expect(page.locator('meta[property="og:url"]')).toHaveAttribute("content", url);
  }

  const image = await request.get("/og.png");
  expect(image.headers()["content-type"]).toBe("image/png");
});

test("robots.txt is a text file and keeps crawlers off a server that is not production", async ({ request }) => {
  const res = await request.get("/robots.txt");
  expect(res.headers()["content-type"]).toContain("text/plain");
  expect(await res.text()).toBe(`User-agent: *\nDisallow: /\n\nSitemap: ${ORIGIN}/sitemap.xml\n`);
});

test("an unknown address answers 404 and shows the not-found page; a learner's page is not indexed", async ({ page, request }) => {
  const res = await page.goto("/no-such-page");
  expect(res?.status()).toBe(404);
  await expect(page).toHaveTitle("Page not found · Koine Didasko");
  const learn = await request.get("/learn");
  expect(learn.status()).toBe(200);
  expect(learn.headers()["x-robots-tag"]).toBe("noindex");
});

test("the served address is dropped once the app moves to another page", async ({ page }) => {
  await page.goto("/privacy");
  await expect(page.locator('link[rel="canonical"]')).toHaveCount(1);
  await page.getByRole("article").getByRole("link", { name: /terms/i }).first().click();
  await expect(page).toHaveTitle("Terms of use · Koine Didasko");
  await expect(page.locator('link[rel="canonical"]')).toHaveCount(0);
});
