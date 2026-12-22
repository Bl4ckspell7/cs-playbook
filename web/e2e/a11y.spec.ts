import { adminState } from "./accounts.js";
import { expect, expectAccessible, onlyIn, test, zoomText } from "./fixtures.js";

const pages = [
  ["the start page", "/"],
  ["a section", "/library"],
  ["settings", "/settings"],
  ["sign-in", "/sign-in"],
  ["sign-in with a problem", "/sign-in?problem=expired"],
  ["an invite that doesn't work", "/join#no-such-code"],
  ["password sign-up with an invite that doesn't work", "/join/password#no-such-code"],
  ["password recovery", "/recover"],
  ["a reset link that doesn't work", "/reset"],
  ["not found", "/no-such-page"],
] as const;

// Signed in as the admin, who sees every page there is.
const adminPages = [
  ["settings", "/settings"],
  ["the invites", "/admin/invites"],
] as const;

for (const locale of ["en-US", "de-DE"]) {
  for (const [who, state, list] of [
    ["", undefined, pages],
    [", signed in", adminState, adminPages],
  ] as const) {
    test.describe(locale + who, () => {
      test.use({ locale, storageState: state });

      for (const [name, path] of list) {
        test(`${name} passes axe in both themes`, async ({ page, expectedFailures }) => {
          expectedFailures.push({ path: "/api/v1/invites/check", status: 410 });
          for (const colorScheme of ["dark", "light"] as const) {
            await page.emulateMedia({ colorScheme });
            // networkidle: the About block on settings fills in from the API.
            await page.goto(path, { waitUntil: "networkidle" });
            await expect(page.locator("html")).toHaveAttribute("data-theme", colorScheme);
            await expect(page.locator("html")).toHaveAttribute("lang", locale.slice(0, 2));
            await expectAccessible(page);
          }
        });
      }
    });
  }
}

test("the overlay section menu passes axe", async ({ page }) => {
  onlyIn("overlay");
  await page.goto("/library");
  await page.getByRole("button", { name: "Sections: Library" }).click();
  await expect(page.getByRole("menu")).toBeVisible();
  await expectAccessible(page);
});

test.describe("with the desktop More menu", () => {
  test.use({ viewport: { width: 1280, height: 800 }, locale: "de-DE" });

  test("passes axe", async ({ page }) => {
    onlyIn("desktop");
    await page.goto("/library");
    await zoomText(page, 2);
    await page.getByRole("button", { name: "Mehr" }).click();
    await expect(page.getByRole("menu")).toBeVisible();
    await expectAccessible(page);
  });
});
