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
  await page.getByRole("button", { name: "Continue" }).click();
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
