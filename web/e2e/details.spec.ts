import type { Page } from "@playwright/test";

import {
  createInvite,
  goodPassword,
  joinTeam,
  newTeam,
  person,
  refocus,
  rowOf,
  uniqueName,
} from "./accounts.js";
import { expect, expectAccessible, test } from "./fixtures.js";

const server = "203.0.113.10:27015";
const password = "sample-pass";
const voice = "TeamSpeak ts.example.com\nChannel 3";

async function clipboard(page: Page): Promise<string> {
  return page.evaluate(() => navigator.clipboard.readText());
}

test("server and voice details, from entering them to copying them", async ({
  page,
  otherPage,
  adminApi,
  expectedFailures,
}) => {
  await person(page, adminApi, "own");
  await person(otherPage, adminApi, "mem");
  const slug = await newTeam(page, { public: true });

  // Someone outside the team learns nothing of them, not even that there could be any.
  await otherPage.goto(`/s/${slug}`);
  await expect(otherPage.getByRole("heading", { name: "Members" })).toBeVisible();
  await expect(otherPage.getByRole("heading", { name: "Server and voice" })).toHaveCount(0);

  await page.goto(`/s/${slug}`);
  await expect(page.getByText("No server or voice details yet.")).toBeVisible();
  await expectAccessible(page);
  await page.getByRole("link", { name: "Add them" }).click();
  await expect(page).toHaveURL(`/s/${slug}/settings#server-and-voice`);
  const form = page.getByRole("form", { name: "Server and voice" });
  const save = form.getByRole("button", { name: "Save server and voice" });
  const address = form.getByLabel("Server address (optional)");
  await address.fill("203.0.113.10; quit");
  await form.getByLabel("Server password (optional)").fill('x"; quit');
  await save.click();
  await expect(address).toBeFocused();
  await expect(form.getByText("Enter only the address")).toBeVisible();
  await expect(form.getByText("without spaces, quotes, semicolons")).toBeVisible();
  await expectAccessible(page);
  await address.fill(server);
  await form.getByLabel("Server password (optional)").fill(password);
  await form.getByLabel("Voice (optional)").fill(voice);
  await save.click();
  await expect(page.getByRole("group", { name: "Server and voice saved" })).toBeVisible();

  // A member reads the address, and shows the rest when nobody else is looking.
  await joinTeam(page, slug, otherPage);
  await otherPage.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await otherPage.reload();
  const section = otherPage.getByRole("region", { name: "Server and voice" });
  await expect(section.getByText(server)).toBeVisible();
  await expect(section.getByText("Hidden")).toHaveCount(2);
  await expect(section.getByText(password)).toHaveCount(0);
  await expect(section.getByText("Channel 3")).toHaveCount(0);
  await expectAccessible(otherPage);
  await section.getByRole("button", { name: "Copy connect command" }).click();
  await expect.poll(() => clipboard(otherPage)).toBe(`connect ${server}; password "${password}"`);
  await section.getByRole("button", { name: "Copy voice details" }).click();
  await expect.poll(() => clipboard(otherPage)).toBe(voice);
  const show = section.getByRole("button", { name: "Show the password and voice details" });
  await show.click();
  await expect(show).toHaveAttribute("aria-pressed", "true");
  await expect(section.getByText(password)).toBeVisible();
  await expect(section.getByText("Channel 3")).toBeVisible();
  await expectAccessible(otherPage);

  // Someone else's change comes in, and what is typed stays.
  await form.getByLabel("Voice (optional)").fill("Mumble");
  const changed = await page.request.patch(`/api/v1/teams/${slug}/details`, {
    data: { server: "cs.example.org:27015" },
  });
  expect(changed.status()).toBe(200);
  await refocus(page);
  await expect(address).toHaveValue("cs.example.org:27015");
  await expect(form.getByLabel("Voice (optional)")).toHaveValue("Mumble");

  // Removing someone is a reminder that they know the password.
  await page.goto(`/s/${slug}/members`);
  await page.getByRole("button", { name: /^Change mem/ }).click();
  await page.getByRole("menuitem", { name: "Remove from team" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("change the passwords there, too");
  await expectAccessible(page);
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(page.getByText("Public · 1 member")).toBeVisible();
  expectedFailures.push({ path: `/api/v1/teams/${slug}/details`, status: 403 });
  await refocus(otherPage);
  await expect(section).toHaveCount(0);
  await expect(otherPage.getByText(server)).toHaveCount(0);
});

test("details whose key is gone can be entered again", async ({
  page,
  adminApi,
  expectedFailures,
}) => {
  await person(page, adminApi, "key");
  const slug = await newTeam(page);
  expectedFailures.push({ path: `/api/v1/teams/${slug}/details`, status: 409 });
  // The server's answers for a key it doesn't have; the Go tests make a real one. Only a change of all
  // of them ends that, which the page sends when the changed ones alone are refused.
  let lost = true;
  const sent: string[] = [];
  await page.route(`/api/v1/teams/${slug}/details`, async (route) => {
    const request = route.request();
    if (request.method() === "PATCH") {
      const fields = Object.keys(request.postDataJSON() as object).toSorted();
      sent.push(fields.join(" "));
      lost = fields.length < 3;
    }
    await (lost
      ? route.fulfill({
          status: 409,
          contentType: "application/problem+json",
          json: { type: "about:blank", title: "Conflict", status: 409, code: "details-unreadable" },
        })
      : route.continue());
  });
  await page.goto(`/s/${slug}`);
  await expect(page.getByText("The details can't be decrypted")).toBeVisible();
  await page.goto(`/s/${slug}/settings`);
  await expect(page.getByText("The details can't be decrypted")).toBeVisible();
  await expectAccessible(page);
  await page.getByLabel("Voice (optional)").fill("Mumble");
  await page.getByRole("button", { name: "Save server and voice" }).click();
  await expect(page.getByText("The details can't be decrypted")).toHaveCount(0);
  await expect(page.getByLabel("Voice (optional)")).toHaveValue("Mumble");
  expect(sent).toEqual(["voice", "server serverPassword voice"]);
});

test("a shown password stays with its team, and outlives a server that is away", async ({
  page,
  adminApi,
  expectedFailures,
}) => {
  await person(page, adminApi, "two");
  const teams = [await newTeam(page), await newTeam(page)] as const;
  for (const [i, slug] of teams.entries()) {
    const response = await page.request.patch(`/api/v1/teams/${slug}`, {
      data: { name: `Crew ${i + 1}` },
    });
    expect(response.status()).toBe(200);
    const details = await page.request.patch(`/api/v1/teams/${slug}/details`, {
      data: { serverPassword: `pass-of-${i + 1}` },
    });
    expect(details.status()).toBe(200);
  }
  const switchTo = async (name: string): Promise<void> => {
    await page
      .getByRole("banner")
      .getByRole("button", { name: /^Switch space/ })
      .click();
    await page.getByRole("menuitemradio", { name }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(name);
  };
  const show = page.getByRole("button", { name: "Show the password and voice details" });
  // Both teams' details are in the cache before the first one's are shown.
  await page.goto(`/s/${teams[1]}`);
  await expect(show).toBeVisible();
  await switchTo("Crew 1");
  await show.click();
  await expect(page.getByText("pass-of-1")).toBeVisible();

  // Coming back while the server is away keeps what is there.
  expectedFailures.push({ path: `/api/v1/teams/${teams[0]}/details`, status: 502 });
  let failed = 0;
  await page.route(`/api/v1/teams/${teams[0]}/details`, async (route) => {
    failed += 1;
    await route.fulfill({ status: 502, body: "" });
  });
  await refocus(page);
  await expect.poll(() => failed, { timeout: 15_000 }).toBe(3); // it gives up after two retries
  await expect(page.getByText("pass-of-1")).toBeVisible();

  await switchTo("Crew 2");
  await expect(show).toHaveAttribute("aria-pressed", "false");
  await expect(page.getByText("pass-of-2")).toHaveCount(0);
});

test("the roster: a member, a name, a swapped colour and an empty place", async ({
  page,
  otherPage,
  adminApi,
}) => {
  const owner = await person(page, adminApi, "own");
  const guest = await person(otherPage, adminApi, "gst");
  const slug = await newTeam(page);
  await joinTeam(page, slug, otherPage);
  const roster = page.getByRole("region", { name: "Roster" });
  const place = (n: number) => roster.getByRole("listitem").nth(n - 1);

  await page.goto(`/s/${slug}/members`);
  await expect(roster.getByText("Nobody")).toHaveCount(5);
  await expectAccessible(page);

  // Place 1: the guest, with a suggested role and one of their own.
  await page.getByRole("button", { name: "Change place 1" }).click();
  const sheet = page.getByRole("dialog", { name: "Place 1" });
  await sheet.getByRole("combobox", { name: "Player Nobody" }).click();
  await page.getByRole("option", { name: guest }).click();
  await sheet.getByRole("button", { name: "IGL" }).click();
  await sheet.getByLabel("Another role").fill("Shot caller");
  await sheet.getByRole("button", { name: "Add", exact: true }).click();
  await expect(sheet.getByRole("button", { name: "Remove Shot caller" })).toBeVisible();
  await expectAccessible(page);
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(sheet).toHaveCount(0);
  await expect(place(1)).toContainText(guest);
  await expect(place(1)).toContainText("IGL · Shot caller");

  // Place 2: someone without an account, in place 1's colour. The role typed last counts, too.
  await page.getByRole("button", { name: "Change place 2" }).click();
  const second = page.getByRole("dialog", { name: "Place 2" });
  await second.getByRole("combobox", { name: "Player Nobody" }).click();
  await page.getByRole("option", { name: "Someone without an account" }).click();
  await second.getByRole("button", { name: "Save" }).click();
  await expect(second.getByLabel("Name")).toBeFocused();
  await expect(second.getByText("Use 1 to 32 characters.")).toBeVisible();
  await expectAccessible(page);
  await second.getByLabel("Name").fill("Stand-in");
  await second.getByRole("radio", { name: "Blue" }).click();
  await expect(second.getByText("Place 1 gets Green in return.")).toBeVisible();
  await second.getByLabel("Another role").fill("awp");
  await second.getByRole("button", { name: "Save" }).click();
  await expect(place(2)).toContainText("Stand-in");
  await expect(place(2)).toContainText("AWP");
  await expect(place(1).getByRole("img", { name: "Place 1" })).toHaveClass(/bg-p2/);
  await expect(place(2).getByRole("img", { name: "Place 2" })).toHaveClass(/bg-p1/);

  // The guest moves to place 3, which empties place 1; the owner takes that.
  await page.getByRole("button", { name: "Change place 3" }).click();
  const third = page.getByRole("dialog", { name: "Place 3" });
  await third.getByRole("combobox", { name: "Player Nobody" }).click();
  await page.getByRole("option", { name: guest }).click();
  await expect(third.getByText(`${guest} leaves place 1, which is empty then.`)).toBeVisible();
  await third.getByRole("button", { name: "Save" }).click();
  await expect(place(3)).toContainText(guest);
  await expect(place(1)).toContainText("Nobody");
  await expect(place(1)).toContainText("IGL · Shot caller");
  await page.getByRole("button", { name: "Change place 1" }).click();
  await sheet.getByRole("combobox", { name: "Player Nobody" }).click();
  await page.getByRole("option", { name: owner }).click();
  await sheet.getByRole("button", { name: "Remove Shot caller" }).click();
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(place(1)).toContainText(owner);
  await expect(place(1)).toContainText("IGL · You");

  // Someone else changes the place while the sheet is open: both changes count.
  await page.getByRole("button", { name: "Change place 1" }).click();
  await sheet.getByRole("button", { name: "Support" }).click();
  const meanwhile = await page.request.patch(`/api/v1/teams/${slug}/roster/1`, {
    data: { player: { name: "Someone new" }, colour: "purple" },
  });
  expect(meanwhile.status()).toBe(200);
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(place(1)).toContainText("Someone new");
  await expect(place(1)).toContainText("IGL · Support");
  await expect(place(1).getByRole("img", { name: "Place 1" })).toHaveClass(/bg-p5/);

  // A viewer reads it and can't change it. Once removed, they are off the roster.
  await otherPage.goto(`/s/${slug}/members`);
  await expect(otherPage.getByRole("region", { name: "Roster" })).toContainText("Stand-in");
  await expect(otherPage.getByRole("button", { name: /^Change place/ })).toHaveCount(0);
  await expectAccessible(otherPage);
  await page.getByRole("button", { name: `Change ${guest}` }).click();
  await page.getByRole("menuitem", { name: "Remove from team" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(rowOf(page, `@${guest}`)).toHaveCount(0);
  await expect(place(3)).toContainText("Nobody");
});

test.describe("in German", () => {
  test.use({ locale: "de-DE" });

  test("details and roster fit and pass axe in both themes", async ({
    page,
    otherPage,
    adminApi,
  }) => {
    await person(page, adminApi, "de");
    const username = `${uniqueName("de2")}${"x".repeat(24)}`.slice(0, 24);
    const signedUp = await otherPage.request.post("/api/v1/accounts", {
      data: {
        invite: await createInvite(adminApi),
        username,
        displayName: "Donaudampfschifffahrtskapitänin",
        password: goodPassword,
      },
    });
    expect(signedUp.status()).toBe(201);
    const slug = await newTeam(page);
    await joinTeam(page, slug, otherPage);
    const { id } = (await (await otherPage.request.get("/api/v1/me")).json()) as { id: string };
    const put = await page.request.patch(`/api/v1/teams/${slug}/roster/1`, {
      data: { player: { account: id }, roles: ["Zweite AWP, Eco AWP", "Support", "Anchor"] },
    });
    expect(put.status()).toBe(200);
    const patched = await page.request.patch(`/api/v1/teams/${slug}/details`, {
      data: {
        server: `${"sehr-langer-hostname-".repeat(2)}x.example.org:27015`,
        serverPassword: "p".repeat(64),
        voice: `TeamSpeak ${"v".repeat(80)}`,
      },
    });
    expect(patched.status()).toBe(200);

    const fits = async (what: string): Promise<void> => {
      const [content, width] = await page.evaluate(() => [
        document.documentElement.scrollWidth,
        document.documentElement.clientWidth,
      ]);
      expect(content, what).toBeLessThanOrEqual(width ?? 0);
      await expectAccessible(page);
    };
    for (const colorScheme of ["dark", "light"] as const) {
      await page.emulateMedia({ colorScheme });
      await page.goto(`/s/${slug}`);
      await page.getByRole("button", { name: "Passwort und Voice-Daten anzeigen" }).click();
      await fits("the overview");
      await page.goto(`/s/${slug}/settings`);
      await expect(page.getByLabel("Voice (optional)")).toHaveValue(/^TeamSpeak/);
      await fits("the settings");
      await page.goto(`/s/${slug}/members`);
      await page.getByRole("button", { name: "Platz 1 ändern" }).click();
      const sheet = page.getByRole("dialog", { name: "Platz 1" });
      await sheet.getByRole("radio", { name: "Lila" }).click();
      await expect(sheet.getByText("Platz 5 bekommt dafür Blau.")).toBeVisible();
      const body = sheet.locator(".overflow-y-auto");
      expect(await body.evaluate((el) => el.scrollWidth - el.clientWidth), "the sheet").toBe(0);
      await fits("the sheet");
    }
  });
});
