import type { Page } from "@playwright/test";

import {
  apiPasswordSignUp,
  createInvite,
  goodPassword,
  resetLink,
  uniqueName,
} from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

// Fills the password sign-in form and waits for the server's answer.
async function passwordSignIn(page: Page, username: string, password: string): Promise<void> {
  await page.getByLabel("Username", { exact: true }).fill(username);
  await page.getByLabel("Password", { exact: true }).fill(password);
  const answer = page.waitForResponse("**/api/v1/session");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await answer;
}

test("a password sign-up shows the recovery codes once, then signs in", async ({
  page,
  context,
  adminApi,
}) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  const code = await createInvite(adminApi);
  const name = uniqueName("pat");

  await page.goto(`/join/${code}`);
  await page.getByRole("link", { name: "Sign up with a password" }).click();
  await expect(page).toHaveURL(`/join/${code}/password`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Create your account");
  await page.getByLabel("Username", { exact: true }).fill(name);
  await page.getByLabel("Display name", { exact: true }).fill("Pat the Tester");
  const password = page.getByLabel("Password", { exact: true });
  await password.fill(goodPassword);
  await expect(password).toHaveAttribute("autocomplete", "new-password");
  const show = page.getByRole("button", { name: "Show password" });
  await show.click();
  await expect(show).toHaveAttribute("aria-pressed", "true");
  await expect(password).toHaveAttribute("type", "text");
  await expectAccessible(page);
  await page.getByRole("button", { name: "Create account" }).click();

  const heading = page.getByRole("heading", { level: 1 });
  await expect(heading).toHaveText("Save your recovery codes");
  await expect(heading).toBeFocused();
  const codes = page.getByRole("list", { name: "Recovery codes" }).getByRole("listitem");
  await expect(codes).toHaveCount(10);
  const first = (await codes.first().textContent()) ?? "";
  expect(first).toMatch(/^[0-9a-z]{4}(-[0-9a-z]{4}){3}$/);
  await page.getByRole("button", { name: "Copy codes" }).click();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(first);
  await expectAccessible(page);

  const next = page.getByRole("button", { name: "Continue" });
  await expect(next).toBeDisabled();
  await page.getByText("I have saved these codes").click();
  await next.click();
  await expect(page).toHaveURL("/");
  await expect(page.getByRole("link", { name: "Settings, Pat the Tester" })).toBeVisible();

  await page.goto("/settings");
  await page.getByRole("button", { name: "Sign out" }).click();
  // Signed out once the app is back at the start: leaving earlier would cancel the request.
  await expect(page).toHaveURL("/");
  await page.goto("/library");
  await page.getByRole("link", { name: "Sign in" }).click();
  await expect(page.getByLabel("Password", { exact: true })).toHaveAttribute(
    "autocomplete",
    "current-password",
  );
  await passwordSignIn(page, name.toUpperCase(), goodPassword);
  await expect(page).toHaveURL("/library");
});

test("a wrong password and an unknown username get the same answer", async ({
  page,
  request,
  adminApi,
  expectedFailures,
}) => {
  expectedFailures.push({ path: "/api/v1/session", status: 401 });
  const name = uniqueName("ray");
  await apiPasswordSignUp(request, await createInvite(adminApi), name);

  await page.goto("/sign-in");
  await passwordSignIn(page, name, "not the right password");
  await expect(page.getByRole("alert")).toHaveText("Wrong username or password.");
  await expectAccessible(page);
  await passwordSignIn(page, uniqueName("nobody"), goodPassword);
  await expect(page.getByRole("alert")).toHaveText("Wrong username or password.");
});

test("failed sign-ins slow down", async ({ page, expectedFailures }) => {
  expectedFailures.push(
    { path: "/api/v1/session", status: 401 },
    { path: "/api/v1/session", status: 429 },
  );
  const name = uniqueName("eve");
  await page.goto("/sign-in");
  for (let i = 0; i < 5; i++) {
    await passwordSignIn(page, name, "guess");
    await expect(page.getByRole("alert")).toHaveText("Wrong username or password.");
  }
  await passwordSignIn(page, name, "guess");
  await expect(page.getByRole("alert")).toHaveText(
    "Too many failed attempts. Wait a moment, then try again.",
  );
});

test("a recovery code sets a new password, once", async ({
  page,
  request,
  adminApi,
  expectedFailures,
}) => {
  expectedFailures.push({ path: "/api/v1/password-recovery", status: 401 });
  const name = uniqueName("rio");
  const codes = await apiPasswordSignUp(request, await createInvite(adminApi), name);
  const code = codes[0] ?? "";

  await page.goto("/sign-in?returnTo=%2Fmaps");
  await page.getByRole("link", { name: "Forgot your password?" }).click();
  await expect(page).toHaveURL("/recover?returnTo=%2Fmaps");
  await page.getByLabel("Username", { exact: true }).fill(name);
  // Typed sloppily: upper case, spaces for dashes.
  await page
    .getByLabel("Recovery code", { exact: true })
    .fill(code.toUpperCase().replaceAll("-", " "));
  await page.getByLabel("New password", { exact: true }).fill("a whole new password");
  await page.getByRole("button", { name: "Set password" }).click();

  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Password changed");
  await expect(page.getByText("Recovery codes left: 9.")).toBeVisible();
  // The other browser, signed in since the sign-up, is signed out.
  expect((await request.get("/api/v1/me")).status()).toBe(401);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page).toHaveURL("/maps");

  await page.goto("/recover");
  await page.getByLabel("Username", { exact: true }).fill(name);
  await page.getByLabel("Recovery code", { exact: true }).fill(code);
  await page.getByLabel("New password", { exact: true }).fill("yet another new password");
  await page.getByRole("button", { name: "Set password" }).click();
  await expect(page.getByRole("alert")).toHaveText("Wrong username or recovery code.");
});

test("a reset link sets a new password and signs out everywhere", async ({
  page,
  request,
  adminApi,
  expectedFailures,
}) => {
  expectedFailures.push({ path: "/api/v1/password-reset/check", status: 410 });
  const name = uniqueName("ivy");
  await apiPasswordSignUp(request, await createInvite(adminApi), name);
  expect((await request.get("/api/v1/me")).status()).toBe(200);

  const link = resetLink(name);
  await page.goto(link);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Set a new password");
  await expect(page.getByText(`For @${name}.`)).toBeVisible();
  // The token left the address bar once the page read it.
  await expect(page).toHaveURL("/reset");
  await expectAccessible(page);
  await page.getByLabel("New password", { exact: true }).fill("a brand new password");
  await page.getByRole("button", { name: "Set password" }).click();

  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Save your recovery codes");
  await page.getByText("I have saved these codes").click();
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page).toHaveURL("/");
  expect((await request.get("/api/v1/me")).status()).toBe(401);

  await page.goto(link);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Link not valid");
});

test("the sign-up form checks the password", async ({ page, adminApi, expectedFailures }) => {
  expectedFailures.push({ path: "/api/v1/invites/", status: 400 });
  const code = await createInvite(adminApi);
  const name = uniqueName("lou");
  await page.goto(`/join/${code}/password`);
  await page.getByLabel("Username", { exact: true }).fill(name);
  await page.getByLabel("Display name", { exact: true }).fill("Lou");
  const password = page.getByLabel("Password", { exact: true });
  const submit = page.getByRole("button", { name: "Create account" });

  for (const [typed, message] of [
    ["too short", "Use at least 12 characters."],
    [`i am ${name} on here`, "Don't use your username or the app's name in it."],
    // Only the server knows the common passwords.
    ["qwerty123456", "This is one of the most used passwords. Choose another."],
  ] as const) {
    await password.fill(typed);
    await submit.click();
    await expect(page.getByText(message)).toBeVisible();
    await expect(password).toBeFocused();
  }
  await expectAccessible(page);

  // None of that used the invite up.
  await password.fill(goodPassword);
  await submit.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Save your recovery codes");
});
