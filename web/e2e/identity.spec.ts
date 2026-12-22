import {
  adminState,
  adminUsername,
  createInvite,
  devSignIn,
  newInvite,
  signUp,
  uniqueName,
} from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

test("an invite signs a new person up, once", async ({ page, adminApi, browser }) => {
  const code = await createInvite(adminApi);
  const name = uniqueName("kim");

  await page.goto(`/join#${code}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("You're invited");
  await expectAccessible(page);
  await devSignIn(page, name);

  await expect(page).toHaveURL("/sign-up");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Create your account");
  await expect(page.getByLabel("Username", { exact: true })).toHaveValue(name);
  await expect(page.getByLabel("Display name", { exact: true })).toHaveValue(name);
  await expectAccessible(page);
  await page.getByLabel("Display name", { exact: true }).fill("Kim the Tester");
  await page.getByRole("button", { name: "Create account" }).click();

  await expect(page).toHaveURL("/");
  await expect(page.getByRole("link", { name: "Settings, Kim the Tester" })).toBeVisible();

  // The invite took one sign-up and is used up now.
  const other = await browser.newPage();
  await other.goto(`/join#${code}`);
  await expect(other.getByRole("heading", { level: 1 })).toHaveText("Invite not valid");
  await other.close();
});

test("signing out, and in again, back where it started", async ({ page, adminApi }) => {
  const name = uniqueName("lee");
  await signUp(page, await createInvite(adminApi), name);

  await page.goto("/settings");
  await expect(page.getByText(`@${name}`)).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL("/");
  await expect(page.getByRole("status").filter({ hasText: "Signed out" })).toHaveCount(1);

  await page.goto("/library?x=1#y");
  const signIn = page.getByRole("link", { name: "Sign in" });
  await expect(signIn).toHaveAttribute("href", "/sign-in?returnTo=%2Flibrary%3Fx%3D1%23y");
  await signIn.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sign in");
  await devSignIn(page, name.toUpperCase());
  await expect(page).toHaveURL("/library?x=1#y");
});

test("a way back that leaves the site leads to the start page", async ({ page, adminApi }) => {
  const name = uniqueName("ada");
  await signUp(page, await createInvite(adminApi), name);
  await page.context().clearCookies();

  await page.goto(`/sign-in?returnTo=${encodeURIComponent("//evil.example/x")}`);
  await devSignIn(page, name);
  await expect(page).toHaveURL("/");
});

test("without an account or invite, signing in says what is missing", async ({ page }) => {
  await page.goto("/sign-in?returnTo=%2Fmaps");
  await devSignIn(page, uniqueName("nobody"));
  await expect(page).toHaveURL("/sign-in?problem=no-account&returnTo=%2Fmaps");
  await expect(page.getByRole("alert")).toHaveText(
    "There is no account for this sign-in yet. Signing up needs an invite link.",
  );
  await expectAccessible(page);
});

test("the sign-up form checks the username", async ({ page, adminApi, expectedFailures }) => {
  expectedFailures.push({ path: "/api/v1/sign-up", status: 409 });
  await page.goto(`/join#${await createInvite(adminApi)}`);
  await devSignIn(page, uniqueName("eve"));
  await expect(page).toHaveURL("/sign-up");
  const username = page.getByLabel("Username", { exact: true });
  const create = page.getByRole("button", { name: "Create account" });

  await username.fill("no spaces");
  await create.click();
  await expect(page.getByText("Use only letters a–z, digits, _ and -.")).toBeVisible();
  await expect(username).toBeFocused();
  await expect(username).toHaveAttribute("aria-invalid", "true");
  await expectAccessible(page);

  await username.fill(adminUsername.toUpperCase());
  await create.click();
  await expect(page.getByText("This username is taken.")).toBeVisible();
  await expect(page).toHaveURL("/sign-up");
});

test("a revoked invite stops working", async ({ page, adminApi, expectedFailures }) => {
  expectedFailures.push({ path: "/api/v1/invites/check", status: 410 });
  const { code, id } = await newInvite(adminApi);
  expect((await adminApi.delete(`/api/v1/admin/invites/${id}`)).status()).toBe(204);
  await page.goto(`/join#${code}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Invite not valid");
  await expectAccessible(page);
});

test("only admins get the invite page", async ({ page, adminApi }) => {
  await page.goto("/admin/invites");
  await expect(page).toHaveURL("/sign-in?returnTo=%2Fadmin%2Finvites");

  const name = uniqueName("mia");
  await signUp(page, await createInvite(adminApi), name);
  await page.goto("/settings");
  await expect(page.getByRole("heading", { name: "Administration" })).toHaveCount(0);
  await page.goto("/admin/invites");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Admins only");
  expect((await page.request.get("/api/v1/admin/invites")).status()).toBe(403);
});

test("the session cookie stays away from scripts and other sites", async ({ page, adminApi }) => {
  await signUp(page, await createInvite(adminApi), uniqueName("sam"));
  const cookies = await page.context().cookies();
  const session = cookies.find((c) => c.name === "csp_session");
  expect(session).toMatchObject({ httpOnly: true, sameSite: "Lax", path: "/" });
  // Over plain HTTP; the tests of the Go server check the __Host- cookie of an HTTPS instance.
  expect(session?.secure).toBe(false);
  expect(await page.evaluate(() => document.cookie)).not.toContain("csp_session");
  expect(cookies.some((c) => c.name === "csp_signin")).toBe(false);
});

test("another site can't start a sign-in", async ({ request }) => {
  const response = await request.post("/api/v1/sign-in/dev", {
    headers: { "Sec-Fetch-Site": "cross-site" },
    data: { hint: "x" },
  });
  expect(response.status()).toBe(403);
});

test.describe("as the admin", () => {
  test.use({ storageState: adminState });

  test("creating, copying and revoking an invite", async ({ page, context }) => {
    await context.grantPermissions(["clipboard-read", "clipboard-write"]);
    const note = uniqueName("for");

    await page.goto("/settings");
    await page.getByRole("link", { name: "Invites" }).click();
    await expect(page).toHaveURL("/admin/invites");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Invites");

    await page.getByRole("button", { name: "Create invite" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Note", { exact: true }).fill(note);
    await dialog.getByRole("radio", { name: "30 days" }).click();
    await dialog.getByRole("combobox", { name: /Sign-ups/ }).click();
    await page.getByRole("option", { name: "5", exact: true }).click();
    await expectAccessible(page);
    await dialog.getByRole("button", { name: "Create invite" }).click();

    await expect(dialog.getByRole("heading", { name: "Invite created" })).toBeVisible();
    const field = dialog.getByLabel("Invite link", { exact: true });
    await expect(field).toBeFocused();
    const link = await field.inputValue();
    expect(link).toMatch(/^http:\/\/127\.0\.0\.1:18080\/join#[\w-]{22}$/);
    await dialog.getByRole("button", { name: "Copy link" }).click();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(link);
    await expectAccessible(page);
    await dialog.getByRole("button", { name: "Done" }).click();

    const row = page.getByRole("listitem").filter({ hasText: note });
    await expect(row).toContainText("0 of 5 used");
    await expect(row).toContainText("Active");
    await row.getByRole("button", { name: `Revoke ${note}` }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Revoke" }).click();
    await expect(page.getByRole("status").filter({ hasText: "Invite revoked" })).toHaveCount(1);
    await expect(row).toContainText("Revoked");
    await expect(page.getByRole("heading", { level: 1 })).toBeFocused();

    const code = link.slice(link.lastIndexOf("#") + 1);
    const check = await page.request.post("/api/v1/invites/check", { data: { code } });
    expect(check.status()).toBe(410);
  });
});
