import type { Page } from "@playwright/test";

import { apiPasswordSignUp, createInvite, goodPassword, uniqueName } from "./accounts.js";
import { expect, expectAccessible, type FrameVariant, onlyIn, test } from "./fixtures.js";

const frame = (): FrameVariant => test.info().project.name as FrameVariant;

// The switcher's button, named after the space it shows as the current one.
function switcher(page: Page, current: string) {
  return page
    .getByRole("banner")
    .getByRole("button", { name: `Switch space, current: ${current}` });
}

// Follows TEAM in the frame's navigation; phones have no tab for it and go through the settings.
async function openTeamSection(page: Page): Promise<void> {
  switch (frame()) {
    case "desktop":
      await page
        .getByRole("navigation", { name: "Main" })
        .getByRole("link", { name: "Team" })
        .click();
      break;
    case "overlay":
      await page.getByRole("button", { name: /^Sections: / }).click();
      await page.getByRole("menuitem", { name: "Team" }).click();
      break;
    case "phone":
      await page.getByRole("link", { name: "Me", exact: true }).click();
      await page.getByRole("link", { name: "Your teams" }).click();
      break;
  }
}

// Coming back to the tab, which fetches again what is on screen.
async function refocus(page: Page): Promise<void> {
  await page.evaluate(() => window.dispatchEvent(new Event("visibilitychange")));
}

// A team made through the API by whoever page is signed in as.
async function apiTeam(page: Page, slug: string, name: string): Promise<void> {
  const response = await page.request.post("/api/v1/teams", { data: { slug, name } });
  expect(response.status()).toBe(201);
}

test("a team from creating it to deleting it", async ({
  page,
  browser,
  baseURL,
  adminApi,
  expectedFailures,
}) => {
  const username = uniqueName("own");
  const name = `Füchse ${username.slice(-6)}`;
  const slug = `fuechse-${username.slice(-6)}`;
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  // What an outsider and, once it's deleted, its owner get.
  expectedFailures.push({ path: "/api/v1/teams/", status: 404 });

  // From the personal space, TEAM lists the teams: none yet.
  await page.goto("/");
  await expect(switcher(page, username)).toBeVisible();
  await openTeamSection(page);
  await expect(page).toHaveURL("/teams");
  await expect(page.getByRole("heading", { name: "No teams yet" })).toBeVisible();
  await expectAccessible(page);

  await page.getByRole("link", { name: "Create a team" }).click();
  await expect(page).toHaveURL("/teams/new");
  await page.getByRole("button", { name: "Create team" }).click();
  await expect(page.getByLabel("Name", { exact: true })).toBeFocused();
  await expect(page.getByText("Use 2 to 40 characters.")).toBeVisible();
  await expectAccessible(page);
  await page.getByLabel("Name", { exact: true }).fill(name);
  await expect(page.getByLabel("Address", { exact: true })).toHaveValue(slug);
  await page.getByLabel("Tag (optional)").fill("fux");
  await page.getByRole("button", { name: "Create team" }).click();

  // Its page, which is private and still empty, and the switcher in that team.
  await expect(page).toHaveURL(`/s/${slug}`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);
  await expect(page.getByText("FUX · Private · 1 member")).toBeVisible();
  await expect(switcher(page, name)).toBeVisible();
  await expect(page.getByRole("heading", { name: "Nothing here yet" })).toBeVisible();
  await expectAccessible(page);

  // The settings refuse what the server would, then save.
  await page.getByRole("link", { name: "Fill in the page" }).click();
  await expect(page).toHaveURL(`/s/${slug}/settings`);
  await page.getByLabel("About").fill("We play on weekends.\nJoin us!");
  await page.getByRole("button", { name: "Add a link" }).click();
  await expect(page.getByLabel("Label")).toBeFocused();
  await page.getByLabel("Label").fill("Website");
  await page.getByLabel("Web address").fill("javascript:alert(1)");
  await page.getByLabel("Discord invite (optional)").fill("https://discord.com/invite/abc123");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByLabel("Web address")).toBeFocused();
  await expectAccessible(page);
  await page.getByLabel("Web address").fill("https://example.com/fuechse");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole("group", { name: "Team saved" })).toBeVisible();
  // The server keeps the short form.
  await expect(page.getByLabel("Discord invite (optional)")).toHaveValue(
    "https://discord.gg/abc123",
  );

  // Signed out it isn't there, until its page is public.
  const elsewhere = await browser.newContext({ baseURL });
  const visitor = await elsewhere.newPage();
  await visitor.goto(`/s/${slug}`);
  await expect(visitor.getByRole("heading", { level: 1 })).toHaveText("Team not found");
  await expectAccessible(visitor);
  await page.getByRole("switch", { name: "Public page" }).click();
  await expect(page.getByText("FUX · Public · 1 member")).toBeVisible();
  await expectAccessible(page);

  await visitor.reload();
  await expect(visitor.getByRole("heading", { level: 1 })).toHaveText(name);
  await expect(visitor.getByText("We play on weekends.")).toBeVisible();
  const website = visitor.getByRole("link", { name: /^Website/ });
  await expect(website).toHaveAttribute("href", "https://example.com/fuechse");
  await expect(website).toHaveAttribute("rel", "noopener noreferrer nofollow ugc");
  await expect(visitor.getByRole("link", { name: /^Join us on Discord/ })).toBeVisible();
  // Who is in the team, by display name, which is the username in these tests.
  await expect(visitor.getByText("FUX · Public · 1 member")).toBeVisible();
  await expect(visitor.getByRole("listitem").filter({ hasText: username })).toBeVisible();
  await expect(visitor.getByText(`@${username}`)).toHaveCount(0);
  await expect(visitor.getByRole("link", { name: "Settings", exact: true })).toHaveCount(1);
  await expectAccessible(visitor);

  // A new address: the old one still leads to the team.
  await page.getByLabel("Address", { exact: true }).fill(`${slug}-neu`);
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page).toHaveURL(`/s/${slug}-neu/settings`);
  await visitor.goto(`/s/${slug}`);
  await expect(visitor).toHaveURL(`/s/${slug}-neu`);
  await expect(visitor.getByRole("heading", { level: 1 })).toHaveText(name);

  await page.getByRole("switch", { name: "Public page" }).click();
  await expect(page.getByText("FUX · Private · 1 member")).toBeVisible();
  await visitor.reload();
  await expect(visitor.getByRole("heading", { level: 1 })).toHaveText("Team not found");
  await elsewhere.close();

  // Deleting asks for a sign-in within the last ten minutes.
  await page.clock.install();
  await page.reload();
  const deleteTeam = page.getByRole("button", { name: "Delete team" });
  await expect(deleteTeam).toBeEnabled();
  await page.clock.fastForward("11:00");
  await expect(page.getByText("To delete the team, sign in again first.")).toBeVisible();
  await expect(deleteTeam).toBeDisabled();
  await page.getByRole("link", { name: "Sign in again" }).click();
  await expect(page.getByText("Sign in again to confirm it's you.")).toBeVisible();
  await page.getByLabel("Username", { exact: true }).fill(username);
  await page.getByLabel("Password", { exact: true }).fill(goodPassword);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(`/s/${slug}-neu/settings`);

  // And for the team's address, typed out.
  await deleteTeam.click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText(`Delete ${name}?`);
  const confirm = dialog.getByRole("button", { name: "Delete team" });
  await expect(confirm).toBeDisabled();
  await dialog.getByRole("textbox").fill(slug);
  await expect(confirm).toBeDisabled();
  await dialog.getByRole("textbox").fill(`${slug}-neu`);
  await expectAccessible(page);
  await confirm.click();
  await expect(page).toHaveURL("/teams");
  await expect(page.getByRole("group", { name: "Team deleted" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "No teams yet" })).toBeVisible();
  await expect(switcher(page, username)).toBeVisible();
  await page.goto(`/s/${slug}-neu`);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Team not found");
});

test("the switcher changes the space and remembers it", async ({ page, adminApi }) => {
  const username = uniqueName("sw");
  const id = username.slice(-6);
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  await apiTeam(page, `owls-${id}`, `Owls ${id}`);
  await apiTeam(page, `foxes-${id}`, `Foxes ${id}`);

  await page.goto("/library");
  await switcher(page, username).click();
  const menu = page.getByRole("menu");
  // The personal space, then the teams by name.
  await expect(menu.getByRole("menuitemradio")).toHaveText([
    /Personal space/,
    new RegExp(`Foxes ${id}.*Team · 1 member`),
    new RegExp(`Owls ${id}.*Team · 1 member`),
  ]);
  await expect(menu.getByRole("menuitemradio", { name: /Personal space/ })).toBeChecked();
  await expectAccessible(page);

  // Elsewhere switching stays on the page, and a reload keeps the space.
  await menu.getByRole("menuitemradio", { name: `Owls ${id}` }).click();
  await expect(switcher(page, `Owls ${id}`)).toBeVisible();
  await expect(page).toHaveURL("/library");
  await page.reload();
  await expect(switcher(page, `Owls ${id}`)).toBeVisible();

  // TEAM leads to the current team, and there switching leads to the other one's page.
  if (frame() === "phone") {
    await page.goto(`/s/owls-${id}`);
    await expect(page.getByRole("banner")).toContainText("Team");
  } else {
    await openTeamSection(page);
  }
  await expect(page).toHaveURL(`/s/owls-${id}`);
  await switcher(page, `Owls ${id}`).click();
  await menu.getByRole("menuitemradio", { name: `Foxes ${id}` }).click();
  await expect(page).toHaveURL(`/s/foxes-${id}`);
  await switcher(page, `Foxes ${id}`).click();
  await menu.getByRole("menuitemradio", { name: /Personal space/ }).click();
  await expect(page).toHaveURL("/teams");
  await expect(page.getByRole("main").getByRole("listitem")).toHaveText([
    new RegExp(`Foxes ${id}.*Owner · 1 member`),
    new RegExp(`Owls ${id}.*Owner · 1 member`),
  ]);
  await expectAccessible(page);

  // Opening a team's page makes it the current space; signing out forgets it.
  await page.goto(`/s/owls-${id}`);
  await expect(switcher(page, `Owls ${id}`)).toBeVisible();
  await page.goto("/settings");
  await expect(switcher(page, `Owls ${id}`)).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL("/");
  await expect(page.getByRole("button", { name: /^Switch space/ })).toHaveCount(0);
  expect(await page.evaluate(() => localStorage.getItem("cs-playbook:space"))).toBeNull();
});

test("an address another team has or had is refused", async ({
  page,
  adminApi,
  expectedFailures,
}) => {
  const username = uniqueName("tk");
  const slug = `taken-${username.slice(-6)}`;
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  await apiTeam(page, slug, "First");
  const moved = await page.request.patch(`/api/v1/teams/${slug}`, {
    data: { slug: `${slug}-2` },
  });
  expect(moved.status()).toBe(200);
  expectedFailures.push({ path: "/api/v1/teams", status: 409 });

  await page.goto("/teams/new");
  await page.getByLabel("Name", { exact: true }).fill("Second");
  for (const taken of [slug, `${slug}-2`]) {
    await page.getByLabel("Address", { exact: true }).fill(taken);
    await page.getByRole("button", { name: "Create team" }).click();
    await expect(page.getByText("Another team has this address.")).toBeVisible();
    await expect(page.getByLabel("Address", { exact: true })).toBeFocused();
  }
  // Once edited, the address no longer follows the name.
  await page.getByLabel("Name", { exact: true }).fill("Third");
  await expect(page.getByLabel("Address", { exact: true })).toHaveValue(`${slug}-2`);
});

test("the settings take in another change and keep what is typed", async ({ page, adminApi }) => {
  const username = uniqueName("two");
  const slug = `two-${username.slice(-6)}`;
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  await apiTeam(page, slug, "Twins");
  await page.goto(`/s/${slug}/settings`);
  await page.getByLabel("Tag (optional)").fill("TWO");
  // The other admin, who saves meanwhile.
  const other = await page.request.patch(`/api/v1/teams/${slug}`, {
    data: { about: "From elsewhere", links: [{ label: "Site", url: "https://example.com/" }] },
  });
  expect(other.status()).toBe(200);
  await refocus(page);
  await expect(page.getByLabel("About")).toHaveValue("From elsewhere");
  await expect(page.getByLabel("Tag (optional)")).toHaveValue("TWO");

  // What is typed while a save runs stays, too.
  await page.route(`/api/v1/teams/${slug}`, async (route) => {
    if (route.request().method() === "PATCH") {
      await page.getByLabel("About").fill("Typed meanwhile");
    }
    await route.continue();
  });
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("TWO · Private · 1 member")).toBeVisible();
  await expect(page.getByLabel("About")).toHaveValue("Typed meanwhile");
  await expect(page.getByLabel("Label")).toHaveValue("Site");
});

test("a session that ends leaves a public page open", async ({
  page,
  context,
  adminApi,
  expectedFailures,
}) => {
  const username = uniqueName("end");
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  await page.goto("/library");
  await expect(switcher(page, username)).toBeVisible();
  expectedFailures.push({ path: "/api/v1/me/spaces", status: 401 });
  await context.clearCookies();
  await refocus(page);
  await expect(page.getByRole("link", { name: "Sign in" })).toBeVisible();
  await expect(page.getByRole("button", { name: /^Switch space/ })).toHaveCount(0);
  await expect(page).toHaveURL("/library");
});

test("signed out, the team pages lead to signing in", async ({ page }) => {
  await page.goto("/teams");
  await expect(page.getByText("Sign in to see your teams.")).toBeVisible();
  await expectAccessible(page);
  await page.goto("/teams/new");
  await expect(page).toHaveURL("/sign-in?returnTo=%2Fteams%2Fnew");
});

test.describe("in German", () => {
  test.use({ locale: "de-DE" });

  test("the team pages and the open switcher fit and pass axe in both themes", async ({
    page,
    adminApi,
  }) => {
    const username = uniqueName("de");
    const slug = `eulen-${username.slice(-6)}`;
    await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
    // As long as a name can be, without a space to break at.
    await apiTeam(page, slug, "Donaudampfschifffahrtsgesellschaftseulen");
    for (const colorScheme of ["dark", "light"] as const) {
      await page.emulateMedia({ colorScheme });
      for (const path of ["/teams", "/teams/new", `/s/${slug}`, `/s/${slug}/settings`]) {
        await page.goto(path, { waitUntil: "networkidle" });
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        const [content, width] = await page.evaluate(() => [
          document.documentElement.scrollWidth,
          document.documentElement.clientWidth,
        ]);
        expect(content, path).toBeLessThanOrEqual(width ?? 0);
        await expectAccessible(page);
      }
      await page.getByRole("button", { name: /^Bereich wechseln, aktuell: Donau/ }).click();
      await expect(page.getByRole("menu")).toBeVisible();
      await expectAccessible(page);
    }
  });
});

test("phone: the open switcher darkens the page and the tab bar", async ({ page, adminApi }) => {
  onlyIn("phone");
  const username = uniqueName("dim");
  await apiPasswordSignUp(page.request, await createInvite(adminApi), username);
  await page.goto("/library");
  await switcher(page, username).click();
  const bar = await page.getByRole("banner").boundingBox();
  // Polled: the menu moves into place as it opens.
  await expect
    .poll(() => page.getByRole("menu").boundingBox())
    .toMatchObject({ x: 8, y: bar?.height, width: 316 });
  // Whatever is on top where the tab bar is, it isn't the tab bar.
  const onTop = await page.evaluate(() =>
    document.elementFromPoint(innerWidth / 2, innerHeight - 20)?.closest("nav"),
  );
  expect(onTop).toBeNull();
});
