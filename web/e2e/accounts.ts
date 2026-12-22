import { execFileSync } from "node:child_process";

import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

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
  return { code: url.slice(url.lastIndexOf("/") + 1), id: invite.id };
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
  await page.goto(`/join/${code}`);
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
  const response = await request.post(`/api/v1/invites/${code}/accounts`, {
    data: { username, displayName: username, password: goodPassword },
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
