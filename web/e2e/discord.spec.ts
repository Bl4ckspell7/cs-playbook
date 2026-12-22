import type { Page } from "@playwright/test";

import { createInvite, newSteamID, signOut, steamSignUp, uniqueName } from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

interface DiscordUser {
  id: string;
  username: string;
  displayName: string;
}

// Someone at Discord whom nobody else in the run signs in as. Their username has dots, which one of
// ours can't have.
function newDiscordUser(): DiscordUser {
  return {
    id: `800${Math.floor(Math.random() * 1e15)
      .toString()
      .padStart(15, "0")}`,
    username: uniqueName("disc").replaceAll("-", "."),
    displayName: "Robin on Discord",
  };
}

// The fake Discord's consent page, which the e2e build serves.
async function authorize(page: Page, user: DiscordUser): Promise<void> {
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Fake Discord");
  await page.getByLabel("Discord ID").fill(user.id);
  await page.getByLabel("Discord username").fill(user.username);
  await page.getByLabel("Discord display name").fill(user.displayName);
  await page.getByRole("button", { name: "Authorize" }).click();
}

async function continueWithDiscord(page: Page, user: DiscordUser): Promise<void> {
  await page.getByRole("button", { name: "Continue with Discord" }).click();
  await authorize(page, user);
}

test("signing up with Discord from an invite, then signing in with it", async ({
  page,
  adminApi,
}) => {
  const robin = newDiscordUser();
  await page.goto(`/join/${await createInvite(adminApi)}`);
  await continueWithDiscord(page, robin);
  await expect(page).toHaveURL("/sign-up");
  await expect(page.getByText("Signing up with Discord.")).toBeVisible();
  await expect(page.getByLabel("Username", { exact: true })).toHaveValue(
    robin.username.replaceAll(".", "_"),
  );
  await expect(page.getByLabel("Display name", { exact: true })).toHaveValue(robin.displayName);
  await page.getByRole("button", { name: "Create account" }).click();
  await expect(page).toHaveURL("/");

  await signOut(page);
  await page.goto("/library");
  await page.getByRole("link", { name: "Sign in" }).click();
  await continueWithDiscord(page, robin);
  await expect(page).toHaveURL("/library");
  await expect(page.getByRole("link", { name: `Settings, ${robin.displayName}` })).toBeVisible();
});

test("a Steam account links Discord, signs in with it and removes it", async ({
  page,
  adminApi,
}) => {
  const robin = newDiscordUser();
  const steamID = newSteamID();
  await steamSignUp(page, await createInvite(adminApi), steamID, uniqueName("both"));

  await page.goto("/settings");
  await page.getByRole("button", { name: "Link Discord" }).click();
  await authorize(page, robin);
  await expect(page).toHaveURL("/settings");
  await expect(page.getByRole("group", { name: "Discord linked." })).toBeVisible();
  await expect(page.getByText(`@${robin.username}`)).toBeVisible();
  await expect(page.getByText(`SteamID ${steamID}`)).toBeVisible();
  await expectAccessible(page);

  // An instance that stops offering Discord: its login is no way in any more, so Steam stays.
  await page.route("**/api/v1/meta", async (route) => {
    const response = await route.fetch();
    const meta = (await response.json()) as { signInMethods: string[] };
    meta.signInMethods = meta.signInMethods.filter((method) => method !== "discord");
    await route.fulfill({ response, json: meta });
  });
  await page.reload();
  await expect(page.getByText("Not offered here right now.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Remove Steam" })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Remove Discord" })).toBeEnabled();
  await page.unroute("**/api/v1/meta");

  // The next sign-in brings the username they have by then.
  await signOut(page);
  robin.username = `${robin.username}.new`;
  await page.goto("/sign-in?returnTo=%2Fsettings");
  await continueWithDiscord(page, robin);
  await expect(page).toHaveURL("/settings");
  await expect(page.getByText(`@${robin.username}`)).toBeVisible();

  await page.getByRole("button", { name: "Remove Discord" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("Remove Discord?");
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(page.getByRole("group", { name: "Discord removed." })).toBeVisible();
  await expect(page.getByRole("button", { name: "Link Discord" })).toBeEnabled();
});

test("saying no at Discord leads back with a message", async ({ page }) => {
  await page.goto("/sign-in?returnTo=%2Flibrary");
  await page.getByRole("button", { name: "Continue with Discord" }).click();
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page).toHaveURL("/sign-in?problem=failed&returnTo=%2Flibrary");
  await expect(page.getByRole("alert")).toBeVisible();
});
