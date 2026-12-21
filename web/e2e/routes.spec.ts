import { expect, test } from "./fixtures.js";

test("sign-in keeps the way back", async ({ page }) => {
  await page.goto("/library?x=1#y");
  const signIn = page.getByRole("link", { name: "Sign in" });
  await expect(signIn).toHaveAttribute("href", "/sign-in?returnTo=%2Flibrary%3Fx%3D1%23y");

  await signIn.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sign in");
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL("/library?x=1#y");
});

test("a returnTo that leaves the site leads to the start page", async ({ page }) => {
  await page.goto(`/sign-in?returnTo=${encodeURIComponent("//evil.example/x")}`);
  await expect(page.getByRole("link", { name: "Back" })).toHaveAttribute("href", "/");
});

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
