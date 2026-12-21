import { expect, test } from "./fixtures.js";

test("an unknown address shows the not-found page", async ({ page }) => {
  await page.goto("/no-such-page");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Page not found");
  await expect(page).toHaveTitle("Page not found · cs-playbook");

  await page.getByRole("link", { name: "Go to the start page" }).click();
  await expect(page).toHaveURL("/");
});

test("a missing asset is a 404, not the app", async ({ request }) => {
  const response = await request.get("/_app/immutable/no-such-file.js");
  expect(response.status()).toBe(404);
});

test("the page carries its CSP, with a hash for each inline script", async ({ page }) => {
  const response = await page.goto("/library");
  const csp = response?.headers()["content-security-policy"] ?? "";
  expect(csp).toMatch(/script-src 'self'( 'sha256-[A-Za-z0-9+/]+=*')+;/);
  expect(csp).toContain("frame-ancestors 'none'");
});
