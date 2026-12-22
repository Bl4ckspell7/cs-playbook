import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { apiPasswordSignUp, createInvite, goodPassword, uniqueName } from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

// Signs a new person up in page's browser. Their display name is the username.
async function person(page: Page, admin: APIRequestContext, prefix: string): Promise<string> {
  const username = uniqueName(prefix);
  await apiPasswordSignUp(page.request, await createInvite(admin), username);
  return username;
}

// A team made through the API by whoever page is signed in as.
async function newTeam(page: Page, change: Record<string, boolean> = {}): Promise<string> {
  const slug = `crew-${Math.random().toString(36).slice(2, 10)}`;
  const created = await page.request.post("/api/v1/teams", { data: { slug, name: "Night Crew" } });
  expect(created.status()).toBe(201);
  const changed = await page.request.patch(`/api/v1/teams/${slug}`, { data: change });
  expect(changed.status()).toBe(200);
  return slug;
}

async function newTeamInvite(page: Page, slug: string, role = "viewer"): Promise<string> {
  const response = await page.request.post(`/api/v1/teams/${slug}/invites`, { data: { role } });
  expect(response.status()).toBe(201);
  return ((await response.json()) as { url: string }).url;
}

// The row of someone in a list, by a name that is in no other row.
function rowOf(page: Page, username: string): Locator {
  return page.getByRole("main").getByRole("listitem").filter({ hasText: username });
}

// Coming back to the tab, which fetches again what is on screen.
async function refocus(page: Page): Promise<void> {
  await page.evaluate(() => window.dispatchEvent(new Event("visibilitychange")));
}

test("someone joins by invite, changes roles, is removed and stays out", async ({
  page,
  otherPage,
  adminApi,
  expectedFailures,
}) => {
  const owner = await person(page, adminApi, "own");
  const guest = await person(otherPage, adminApi, "gst");
  await otherPage.request.delete("/api/v1/session");
  const slug = await newTeam(page);

  // The owner makes an invite that anyone can use, for as long as it isn't revoked.
  await page.goto(`/s/${slug}`);
  await page.getByRole("link", { name: "Invites" }).click();
  await expect(page).toHaveURL(`/s/${slug}/invites`);
  await expect(page.getByRole("heading", { name: "No invites yet" })).toBeVisible();
  await expect(page.getByRole("switch", { name: "Accept join requests" })).toBeDisabled();
  await expectAccessible(page);
  await page.getByRole("button", { name: "Create invite" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByRole("radio", { name: "Viewer" })).toBeChecked();
  await dialog.getByLabel("Note").fill("For the subs");
  await dialog.getByRole("radio", { name: "Always" }).click();
  await dialog.getByRole("combobox", { name: "People 1" }).click();
  await page.getByRole("option", { name: "Any number" }).click();
  await expectAccessible(page);
  await dialog.getByRole("button", { name: "Create invite" }).click();
  await expect(dialog.getByLabel("Invite link")).toBeFocused();
  const link = await dialog.getByLabel("Invite link").inputValue();
  expect(link).toMatch(/\/teams\/join#[\w-]{22}$/);
  await expectAccessible(page);
  await dialog.getByRole("button", { name: "Done" }).click();
  await expect(rowOf(page, "For the subs")).toContainText("Viewer · 0 used · No expiry");

  // The guest, signed out, signs in from the invite and comes back to it.
  await otherPage.goto(link);
  await expect(otherPage.getByRole("heading", { level: 1 })).toHaveText("Join Night Crew");
  await expect(otherPage.getByText("No account yet?")).toBeVisible();
  await expectAccessible(otherPage);
  await otherPage.getByRole("main").getByRole("link", { name: "Sign in" }).click();
  await otherPage.getByLabel("Username", { exact: true }).fill(guest);
  await otherPage.getByLabel("Password", { exact: true }).fill(goodPassword);
  await otherPage.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(otherPage).toHaveURL(link);
  await expect(otherPage.getByText("Your role: Viewer.")).toBeVisible();
  await expectAccessible(otherPage);
  await otherPage.getByRole("button", { name: "Join team" }).click();
  await expect(otherPage).toHaveURL(`/s/${slug}`);
  await expect(otherPage.getByText("Private · 2 members")).toBeVisible();
  await expect(
    otherPage.getByRole("banner").getByRole("button", { name: /current: Night Crew$/ }),
  ).toBeVisible();
  // A viewer has no invites and settings; the invite leads on to the team now.
  await expect(otherPage.getByRole("link", { name: "Invites" })).toHaveCount(0);
  await otherPage.goto(link);
  await expect(otherPage).toHaveURL(`/s/${slug}`);

  // The owner makes them an admin.
  await page.getByRole("link", { name: "Members" }).click();
  await expect(page).toHaveURL(`/s/${slug}/members`);
  await expect(rowOf(page, `@${owner}`)).toContainText("Owner");
  await expect(rowOf(page, `@${owner}`)).toContainText("You");
  await expect(page.getByRole("button", { name: `Change ${owner}` })).toHaveCount(0);
  await expectAccessible(page);
  const change = page.getByRole("button", { name: `Change ${guest}` });
  await change.click();
  await expect(page.getByRole("menuitemradio", { name: "Viewer" })).toBeChecked();
  await expectAccessible(page);
  await page.getByRole("menuitemradio", { name: "Admin" }).click();
  await expect(rowOf(page, `@${guest}`)).toContainText("Admin");
  await refocus(otherPage);
  await expect(otherPage.getByRole("link", { name: "Invites" })).toBeVisible();

  // Then removes them. The old invite doesn't let them back in, a new one does.
  await change.click();
  await page.getByRole("menuitem", { name: "Remove from team" }).click();
  const confirm = page.getByRole("alertdialog");
  await expect(confirm).toContainText(`Remove ${guest}?`);
  await expectAccessible(page);
  await confirm.getByRole("button", { name: "Remove" }).click();
  await expect(rowOf(page, `@${guest}`)).toHaveCount(0);
  await expect(page.getByText("Private · 1 member")).toBeVisible();
  expectedFailures.push(
    { path: `/api/v1/teams/${slug}`, status: 404 },
    { path: `/api/v1/teams/${slug}/`, status: 404 },
    { path: "/api/v1/team-invites/join", status: 403 },
  );
  await otherPage.goto(link);
  await otherPage.getByRole("button", { name: "Join team" }).click();
  await expect(otherPage.getByRole("alert")).toContainText("You were removed from the team");
  await expectAccessible(otherPage);

  // This one is pasted, as in the overlay.
  const second = await newTeamInvite(page, slug, "editor");
  await otherPage.goto("/teams/new");
  await otherPage.getByLabel("Invite link").fill("https://discord.gg/abc123");
  await otherPage.getByRole("button", { name: "Open invite" }).click();
  await expect(otherPage.getByLabel("Invite link")).toBeFocused();
  await expect(otherPage.getByText("This isn't the link of a team invite.")).toBeVisible();
  await expectAccessible(otherPage);
  await otherPage.getByLabel("Invite link").fill(second);
  await otherPage.getByRole("button", { name: "Open invite" }).click();
  await expect(otherPage.getByText("Your role: Editor.")).toBeVisible();
  await otherPage.getByRole("button", { name: "Join team" }).click();
  await expect(otherPage).toHaveURL(`/s/${slug}`);

  // Revoked, the first one is of no use to anyone.
  await page.getByRole("link", { name: "Invites" }).click();
  await page.getByRole("button", { name: "Revoke For the subs" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Revoke" }).click();
  await expect(rowOf(page, "For the subs")).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Invites", exact: true })).toBeFocused();
  expectedFailures.push({ path: "/api/v1/team-invites/check", status: 410 });
  await otherPage.goto(link);
  await expect(otherPage.getByRole("heading", { level: 1 })).toHaveText("Invite not valid");
  await expectAccessible(otherPage);
});

test("a link that arrives after its dialog was reopened isn't shown", async ({
  page,
  adminApi,
}) => {
  await person(page, adminApi, "late");
  const slug = await newTeam(page);
  let release = (): void => {};
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route(`/api/v1/teams/${slug}/invites`, async (route) => {
    if (route.request().method() === "POST") {
      await held;
    }
    await route.continue();
  });
  await page.goto(`/s/${slug}/invites`);
  const dialog = page.getByRole("dialog");
  const create = page.getByRole("button", { name: "Create invite" });
  await create.click();
  await dialog.getByRole("radio", { name: "Editor" }).click();
  await dialog.getByRole("button", { name: "Create invite" }).click();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toHaveCount(0);
  await create.click();
  release();
  // The editor invite exists and can be revoked, but its link isn't the one asked for now.
  await expect(rowOf(page, "Editor · 0 of 1 used")).toHaveCount(1);
  await expect(dialog.getByRole("radio", { name: "Viewer" })).toBeChecked();
  await expect(dialog.getByLabel("Invite link")).toHaveCount(0);
  await expect(dialog.getByRole("button", { name: "Create invite" })).toBeEnabled();
});

test("asking to join a public team", async ({ page, otherPage, adminApi }) => {
  await person(page, adminApi, "own");
  const guest = await person(otherPage, adminApi, "ask");
  const slug = await newTeam(page, { public: true });

  // Off at first: the page is there, but nothing to ask with.
  await otherPage.goto(`/s/${slug}`);
  await expect(otherPage.getByRole("heading", { name: "Members" })).toBeVisible();
  await expect(otherPage.getByRole("button", { name: "Ask to join" })).toHaveCount(0);
  await page.goto(`/s/${slug}/invites`);
  await expect(page.getByText("No open requests.")).toBeVisible();
  const requests = page.getByRole("switch", { name: "Accept join requests" });
  await requests.click();
  await expect(requests).toBeChecked();

  // Signed out, asking starts with signing in.
  await otherPage.request.delete("/api/v1/session");
  await otherPage.reload();
  await expect(otherPage.getByRole("link", { name: "Sign in to ask to join" })).toHaveAttribute(
    "href",
    `/sign-in?returnTo=${encodeURIComponent(`/s/${slug}`)}`,
  );
  await expectAccessible(otherPage);
  await otherPage.request.post("/api/v1/session", {
    data: { username: guest, password: goodPassword },
  });
  await otherPage.reload();

  // Asked, taken back, asked again.
  const ask = otherPage.getByRole("button", { name: "Ask to join" });
  const withdraw = otherPage.getByRole("button", { name: "Withdraw request" });
  await ask.click();
  await expect(otherPage.getByText("Request sent.")).toBeVisible();
  await expectAccessible(otherPage);
  await withdraw.click();
  await expect(ask).toBeVisible();
  await ask.click();
  await expect(withdraw).toBeVisible();

  await refocus(page);
  await expect(page.getByRole("link", { name: "Invites 1" })).toBeVisible();
  await expectAccessible(page);
  await page.getByRole("button", { name: `Decline ${guest}` }).click();
  await expect(page.getByText("No open requests.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Join requests" })).toBeFocused();
  await refocus(otherPage);
  await ask.click();
  await expect(withdraw).toBeVisible();

  await refocus(page);
  await page.getByRole("button", { name: `Accept ${guest}` }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText(`Let ${guest} into the team?`);
  await dialog.getByRole("radio", { name: "Editor" }).click();
  await expectAccessible(page);
  await dialog.getByRole("button", { name: "Accept" }).click();
  await expect(page.getByText("No open requests.")).toBeVisible();
  await page.getByRole("link", { name: "Members" }).click();
  await expect(rowOf(page, `@${guest}`)).toContainText("Editor");
  await refocus(otherPage);
  await expect(otherPage.getByText("Public · 2 members")).toBeVisible();
  await expect(otherPage.getByRole("link", { name: "Members" })).toBeVisible();
  await expect(withdraw).toHaveCount(0);
});

test("handing a team over, then leaving it", async ({
  page,
  otherPage,
  adminApi,
  expectedFailures,
}) => {
  const owner = await person(page, adminApi, "own");
  const heir = await person(otherPage, adminApi, "heir");
  const slug = await newTeam(page);
  await page.goto(`/s/${slug}/settings`);
  await expect(page.getByText("Nobody else is in the team yet.")).toBeVisible();
  const code = (await newTeamInvite(page, slug)).split("#").at(-1);
  const joined = await otherPage.request.post("/api/v1/team-invites/join", { data: { code } });
  expect(joined.status()).toBe(200);

  // The owner can't leave, and reads why.
  await page.getByRole("link", { name: "Members" }).click();
  await expect(page.getByText("You own the team: hand it over or delete it")).toBeVisible();
  await expect(page.getByRole("button", { name: "Leave team" })).toHaveCount(0);
  await page
    .getByRole("region", { name: "Leave team" })
    .getByRole("link", { name: "Settings" })
    .click();
  const section = page.getByRole("region", { name: "Hand over ownership" });
  const handOver = section.getByRole("button", { name: "Hand over" });
  await expect(handOver).toBeDisabled();
  await section.getByRole("combobox", { name: "New owner Choose" }).click();
  await page.getByRole("option", { name: heir }).click();
  await expectAccessible(page);
  await handOver.click();
  const confirm = page.getByRole("alertdialog");
  await expect(confirm).toContainText(`Hand Night Crew over to ${heir}?`);
  await expectAccessible(page);
  await confirm.getByRole("button", { name: "Hand over" }).click();
  await expect(section).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Delete team" })).toHaveCount(0);

  await otherPage.goto(`/s/${slug}/members`);
  await expect(rowOf(otherPage, `@${heir}`)).toContainText("Owner");
  await expect(rowOf(otherPage, `@${owner}`)).toContainText("Admin");

  await page.getByRole("link", { name: "Members" }).click();
  await page.getByRole("button", { name: "Leave team" }).click();
  expectedFailures.push(
    { path: `/api/v1/teams/${slug}`, status: 404 },
    { path: `/api/v1/teams/${slug}/`, status: 404 },
  );
  await expectAccessible(page);
  await page.getByRole("alertdialog").getByRole("button", { name: "Leave team" }).click();
  await expect(page).toHaveURL("/teams");
  await expect(page.getByRole("heading", { name: "No teams yet" })).toBeVisible();
  await expect(
    page.getByRole("banner").getByRole("button", { name: `current: ${owner}` }),
  ).toBeVisible();
  await page.goto(`/s/${slug}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Team not found");
});

test("the members and invites are for those who may see them", async ({
  page,
  otherPage,
  adminApi,
}) => {
  await person(page, adminApi, "own");
  await person(otherPage, adminApi, "out");
  const slug = await newTeam(page, { public: true });
  for (const [tab, title] of [
    ["members", "Members only"],
    ["invites", "Owner and admins only"],
    ["settings", "Owner and admins only"],
  ] as const) {
    await otherPage.goto(`/s/${slug}/${tab}`);
    await expect(otherPage.getByRole("heading", { name: title })).toBeVisible();
    await expectAccessible(otherPage);
  }
  await otherPage.request.delete("/api/v1/session");
  await otherPage.goto(`/s/${slug}/members`);
  await expect(otherPage).toHaveURL(
    `/sign-in?returnTo=${encodeURIComponent(`/s/${slug}/members`)}`,
  );
});

test.describe("in German", () => {
  test.use({ locale: "de-DE" });

  test("the new pages fit and pass axe in both themes", async ({ page, otherPage, adminApi }) => {
    await person(page, adminApi, "de");
    // As long as names can be, without a space to break at.
    const username = `${uniqueName("de2")}${"x".repeat(24)}`.slice(0, 24);
    const signedUp = await otherPage.request.post("/api/v1/accounts", {
      data: {
        username,
        invite: await createInvite(adminApi),
        displayName: "Donaudampfschifffahrtskapitänin",
        password: goodPassword,
      },
    });
    expect(signedUp.status()).toBe(201);
    const slug = await newTeam(page, { public: true, acceptsRequests: true });
    const link = await newTeamInvite(page, slug, "editor");
    expect((await otherPage.request.post(`/api/v1/teams/${slug}/join-requests`)).status()).toBe(
      204,
    );

    const fits = async (p: Page, path: string): Promise<void> => {
      await p.goto(path, { waitUntil: "networkidle" });
      await expect(p.getByRole("heading", { level: 1 })).toBeVisible();
      const [content, width] = await p.evaluate(() => [
        document.documentElement.scrollWidth,
        document.documentElement.clientWidth,
      ]);
      expect(content, path).toBeLessThanOrEqual(width ?? 0);
      await expectAccessible(p);
    };
    for (const colorScheme of ["dark", "light"] as const) {
      await page.emulateMedia({ colorScheme });
      await otherPage.emulateMedia({ colorScheme });
      await fits(page, `/s/${slug}/invites`);
      await fits(otherPage, `/s/${slug}`);
      await fits(otherPage, link);
    }
    await otherPage.getByRole("button", { name: "Team beitreten" }).click();
    await expect(otherPage).toHaveURL(`/s/${slug}`);
    for (const colorScheme of ["dark", "light"] as const) {
      await page.emulateMedia({ colorScheme });
      await fits(page, `/s/${slug}/members`);
      await fits(page, `/s/${slug}/settings`);
      // On the phone the tabs scroll, and the current one is in view.
      const tab = await page
        .getByRole("link", { name: "Einstellungen", exact: true })
        .last()
        .boundingBox();
      expect((tab?.x ?? 0) + (tab?.width ?? 0)).toBeLessThanOrEqual(
        page.viewportSize()?.width ?? 0,
      );
      await page.goto(`/s/${slug}/invites`);
      await page.getByRole("button", { name: "Einladung erstellen" }).click();
      const dialog = page.getByRole("dialog");
      const lifetimes = dialog.getByRole("radiogroup", { name: "Gültig für" });
      const [box, group] = [await dialog.boundingBox(), await lifetimes.boundingBox()];
      expect((group?.x ?? 0) + (group?.width ?? 0)).toBeLessThan((box?.x ?? 0) + (box?.width ?? 0));
      await expectAccessible(page);
    }
  });
});
