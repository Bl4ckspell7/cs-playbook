import { execFileSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";

import { addr, adminName, adminState, adminUsername, devSignIn, e2eBinary } from "./accounts.js";
import { expect, test as setup } from "./fixtures.js";

// The instance's first admin, made the way an operator does: the bootstrap command prints a link,
// and whoever opens it signs up as admin. --force, so a database an earlier run left works too.
setup("the bootstrap link makes the admin", async ({ page }) => {
  const out = execFileSync(e2eBinary, ["bootstrap", "--force"], {
    env: { ...process.env, CSP_PUBLIC_URL: `http://${addr}`, CSP_LOG_LEVEL: "warn" },
    encoding: "utf8",
  });
  const link = /http:\/\/\S+\/join\/\S+/.exec(out)?.[0];
  expect(link, out).toBeTruthy();

  await page.goto(link ?? "");
  await expect(page.getByText("This link makes you an admin of this instance.")).toBeVisible();
  await devSignIn(page, adminName);
  await page.waitForURL(/\/(sign-up)?$/);
  // On a database an earlier run left, the admin's account exists and is simply signed in.
  if (new URL(page.url()).pathname === "/sign-up") {
    await page.getByLabel("Username", { exact: true }).fill(adminUsername);
    await page.getByRole("button", { name: "Create account" }).click();
  }
  await expect(page).toHaveURL("/");
  await page.goto("/settings");
  await expect(page.getByRole("link", { name: "Invites" })).toBeVisible();
  // The session cookie only: the page's saved language and theme would override what a test sets.
  const state = await page.context().storageState();
  mkdirSync(dirname(adminState), { recursive: true });
  writeFileSync(adminState, JSON.stringify({ cookies: state.cookies, origins: [] }));
});
