import {
  apiPasswordSignUp,
  continueWithSteam,
  createInvite,
  fakeSteam,
  goodPassword,
  newSteamID,
  signOut,
  steamSignUp,
  uniqueName,
} from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

test("signing up with Steam from an invite, then signing in with it", async ({
  page,
  adminApi,
}) => {
  const steamID = newSteamID();
  const name = uniqueName("steam");
  await page.goto(`/join/${await createInvite(adminApi)}`);
  // Handoff 04: Steam leads, the password follows.
  await expect(page.getByRole("button", { name: "Continue with Steam" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Sign up with a password" })).toBeVisible();
  await steamSignUp(page, await createInvite(adminApi), steamID, name);
  await expect(page.getByRole("link", { name: `Settings, ${name}` })).toBeVisible();

  await signOut(page);
  await page.goto("/library");
  await page.getByRole("link", { name: "Sign in" }).click();
  await continueWithSteam(page, steamID, "Ignored Now");
  await expect(page).toHaveURL("/library");
  await expect(page.getByRole("link", { name: `Settings, ${name}` })).toBeVisible();
});

test("a password account links Steam, signs in with it and removes it", async ({
  page,
  adminApi,
}) => {
  const username = uniqueName("link");
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);

  // Ten minutes after signing in, the settings ask for a new sign-in first.
  await page.clock.install();
  await page.goto("/settings");
  await expect(page.getByRole("button", { name: "Link Steam" })).toBeEnabled();
  await page.clock.fastForward("11:00");
  await expect(page.getByText("To link or remove one, sign in again first.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Link Steam" })).toBeDisabled();
  await expectAccessible(page);
  await page.getByRole("link", { name: "Sign in again" }).click();
  await expect(page).toHaveURL("/sign-in?again=1&returnTo=%2Fsettings");
  await expect(page.getByText("Sign in again to change your ways to sign in.")).toBeVisible();
  await page.getByLabel("Username", { exact: true }).fill(username);
  await page.getByLabel("Password", { exact: true }).fill(goodPassword);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL("/settings");

  const steamID = newSteamID();
  await page.getByRole("button", { name: "Link Steam" }).click();
  await fakeSteam(page, steamID, "Linked Player");
  await expect(page).toHaveURL("/settings");
  await expect(page.getByRole("group", { name: "Steam linked." })).toBeVisible();
  await expect(page.getByText(`SteamID ${steamID}`)).toBeVisible();
  await expectAccessible(page);

  await signOut(page);
  await page.goto("/sign-in?returnTo=%2Flibrary");
  await continueWithSteam(page, steamID, "Linked Player");
  await expect(page).toHaveURL("/library");

  await page.goto("/settings");
  await page.getByRole("button", { name: "Remove Steam" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("Remove Steam?");
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(page.getByRole("group", { name: "Steam removed." })).toBeVisible();
  await expect(page.getByRole("button", { name: "Link Steam" })).toBeEnabled();
});

test("the last way to sign in stays, and a Steam account links to one account only", async ({
  page,
  adminApi,
}) => {
  const steamID = newSteamID();
  const name = uniqueName("only");
  await steamSignUp(page, await createInvite(adminApi), steamID, name);
  await page.goto("/settings");
  await expect(page.getByText("Your only way to sign in, so it stays.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Remove Steam" })).toBeDisabled();

  // Another account can't take this Steam account.
  await signOut(page);
  await apiPasswordSignUp(page.request, await createInvite(adminApi), uniqueName("other"));
  await page.goto("/settings");
  await page.getByRole("button", { name: "Link Steam" }).click();
  await fakeSteam(page, steamID, name);
  await expect(page).toHaveURL("/settings");
  await expect(
    page.getByText("That account is linked to another cs-playbook account already."),
  ).toBeVisible();
});
