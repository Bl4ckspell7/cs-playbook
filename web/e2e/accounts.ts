import { execFileSync } from "node:child_process";

import { type APIRequestContext, expect, type Locator, type Page, test } from "@playwright/test";

// Where Playwright starts the server, and the binary it starts: built by make e2e with the web app
// and the dev sign-in.
export const addr = "127.0.0.1:18080";
export const e2eBinary = "../bin/cs-playbook-e2e";

// The admin that admin.setup.ts signs up through the bootstrap link; its session is saved here.
export const adminName = "E2E Admin";
export const adminUsername = "e2e-admin";
export const adminState = "e2e/.auth/admin.json";

// A name no other test or project uses, which is also a valid username (at most 24 characters).
export function uniqueName(prefix: string): string {
  return `${prefix}-${test.info().project.name.slice(0, 3)}-${Math.random().toString(36).slice(2, 8)}`;
}

// An instance invite, made by the admin through the API.
export async function newInvite(
  admin: APIRequestContext,
  maxUses = 1,
): Promise<{ code: string; id: string }> {
  const response = await admin.post("/api/v1/admin/invites", {
    data: { expiresInDays: 7, maxUses },
  });
  expect(response.status()).toBe(201);
  const { url, invite } = (await response.json()) as { url: string; invite: { id: string } };
  return { code: url.slice(url.lastIndexOf("#") + 1), id: invite.id };
}

// The code of a new one-use invite.
export async function createInvite(admin: APIRequestContext): Promise<string> {
  return (await newInvite(admin)).code;
}

// The dev sign-in, from a page that shows it.
export async function devSignIn(page: Page, name: string): Promise<void> {
  await page.getByLabel("Name", { exact: true }).fill(name);
  await page.getByRole("button", { name: "Continue", exact: true }).click();
}

// Signs name up through an invite, the whole way: invite page, sign-in, sign-up form.
export async function signUp(page: Page, code: string, name: string): Promise<void> {
  await page.goto(`/join#${code}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("You're invited");
  await devSignIn(page, name);
  await expect(page).toHaveURL("/sign-up");
  await expect(page.getByLabel("Username", { exact: true })).toHaveValue(name);
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page).toHaveURL("/");
}

export const goodPassword = "correct horse battery";

// Signs username up with goodPassword through an invite, by API; request keeps the session. Returns
// the recovery codes.
export async function apiPasswordSignUp(
  request: APIRequestContext,
  code: string,
  username: string,
): Promise<string[]> {
  const response = await request.post("/api/v1/accounts", {
    data: { invite: code, username, displayName: username, password: goodPassword },
  });
  expect(response.status()).toBe(201);
  return ((await response.json()) as { recoveryCodes: string[] }).recoveryCodes;
}

// A password reset link for username, the way an operator gets one: the reset-password command.
export function resetLink(username: string): string {
  const out = execFileSync(e2eBinary, ["reset-password", username], {
    env: { ...process.env, CSP_PUBLIC_URL: `http://${addr}`, CSP_LOG_LEVEL: "warn" },
    encoding: "utf8",
  });
  const link = /http:\/\/\S+\/reset#\S+/.exec(out)?.[0];
  expect(link, out).toBeTruthy();
  return link ?? "";
}

// A SteamID64 nobody else in the run signs in with.
export function newSteamID(): string {
  return `76561198${Math.floor(Math.random() * 1e9)
    .toString()
    .padStart(9, "0")}`;
}

// Continue with Steam, then sign in as steamID on the fake Steam page that the e2e build serves.
export async function continueWithSteam(page: Page, steamID: string, name: string): Promise<void> {
  await page.getByRole("button", { name: "Continue with Steam" }).click();
  await fakeSteam(page, steamID, name);
}

export async function fakeSteam(page: Page, steamID: string, name: string): Promise<void> {
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Fake Steam");
  await page.getByLabel("SteamID").fill(steamID);
  await page.getByLabel("Steam name").fill(name);
  await page.getByRole("button", { name: "Sign in" }).click();
}

export async function signOut(page: Page): Promise<void> {
  await page.goto("/settings");
  await page.getByRole("button", { name: "Sign out" }).click();
  // Signed out once the app is back at the start: leaving earlier would cancel the request.
  await expect(page).toHaveURL("/");
}

// Signs name up with Steam through a new invite, the whole way.
export async function steamSignUp(
  page: Page,
  code: string,
  steamID: string,
  name: string,
): Promise<void> {
  await page.goto(`/join#${code}`);
  await continueWithSteam(page, steamID, name);
  await expect(page).toHaveURL("/sign-up");
  await expect(page.getByText("Signing up with Steam.")).toBeVisible();
  // The Steam name, from the Web API, fills in the form.
  await expect(page.getByLabel("Username", { exact: true })).toHaveValue(name);
  await expect(page.getByLabel("Display name", { exact: true })).toHaveValue(name);
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page).toHaveURL("/");
}

// Signs a new person up in page's browser. Their display name is the username.
export async function person(
  page: Page,
  admin: APIRequestContext,
  prefix: string,
): Promise<string> {
  const username = uniqueName(prefix);
  await apiPasswordSignUp(page.request, await createInvite(admin), username);
  return username;
}

// A team made through the API by whoever page is signed in as.
export async function newTeam(page: Page, change: Record<string, boolean> = {}): Promise<string> {
  const slug = `crew-${Math.random().toString(36).slice(2, 10)}`;
  const created = await page.request.post("/api/v1/teams", { data: { slug, name: "Night Crew" } });
  expect(created.status()).toBe(201);
  const changed = await page.request.patch(`/api/v1/teams/${slug}`, { data: change });
  expect(changed.status()).toBe(200);
  return slug;
}

export async function newTeamInvite(page: Page, slug: string, role = "viewer"): Promise<string> {
  const response = await page.request.post(`/api/v1/teams/${slug}/invites`, { data: { role } });
  expect(response.status()).toBe(201);
  return ((await response.json()) as { url: string }).url;
}

// Lets the person behind other into page's team.
export async function joinTeam(page: Page, slug: string, other: Page): Promise<void> {
  const code = (await newTeamInvite(page, slug)).split("#").at(-1);
  const joined = await other.request.post("/api/v1/team-invites/join", { data: { code } });
  expect(joined.status()).toBe(200);
}

// The row of someone in a list, by a text that is in no other row.
export function rowOf(page: Page, text: string): Locator {
  return page.getByRole("main").getByRole("listitem").filter({ hasText: text });
}

// Coming back to the tab, which fetches again what is on screen.
export async function refocus(page: Page): Promise<void> {
  await page.evaluate(() => window.dispatchEvent(new Event("visibilitychange")));
}
