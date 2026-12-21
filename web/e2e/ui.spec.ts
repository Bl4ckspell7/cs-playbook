import type { Locator, Page } from "@playwright/test";

import { expect, expectAccessible, onlyIn, test } from "./fixtures.js";

// The UI kit gallery (src/routes/_ui) shows every component of src/lib/ui in its states.

const command = "setpos 1136.00 -32.00 -167.97;setang -42.24 -170.52 0.00";

async function openGallery(page: Page): Promise<void> {
  // networkidle: the account area asks the API who is signed in.
  await page.goto("/_ui", { waitUntil: "networkidle" });
  await expect(page.getByRole("heading", { level: 1, name: "UI kit" })).toBeVisible();
}

async function height(locator: Locator): Promise<number> {
  const box = await locator.boundingBox();
  return Math.round(box?.height ?? 0);
}

// Handoff 02: 44 px for every control on phones and in the Steam overlay.
function isRoomy(): boolean {
  return test.info().project.name !== "desktop";
}

for (const locale of ["en-US", "de-DE"]) {
  test.describe(locale, () => {
    test.use({ locale });

    test("the gallery passes axe in both themes", async ({ page }) => {
      for (const colorScheme of ["dark", "light"] as const) {
        await page.emulateMedia({ colorScheme });
        await openGallery(page);
        await expect(page.locator("html")).toHaveAttribute("data-theme", colorScheme);
        await expectAccessible(page);
      }
    });
  });
}

test("every overlay passes axe while open", async ({ page }) => {
  await openGallery(page);

  await page.getByRole("button", { name: "More actions", exact: true }).click();
  await expect(page.getByRole("menu")).toBeVisible();
  await expectAccessible(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("menu")).toBeHidden();

  // Opened with room below, as the map select has in the overlay header. Squeezed, the list
  // scrolls inside bits-ui's viewport, which axe can't tell the arrow keys reach.
  const select = page.getByRole("combobox", { name: "Map Mirage" });
  await select.evaluate((el) => el.scrollIntoView({ block: "start" }));
  await select.click();
  await expect(page.getByRole("listbox")).toBeVisible();
  await expectAccessible(page);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("listbox")).toBeHidden();

  await page.getByRole("button", { name: "Timing" }).click();
  await expect(page.locator("[data-popover-content]")).toBeVisible();
  await expectAccessible(page);
  await page.keyboard.press("Escape");
  await expect(page.locator("[data-popover-content]")).toBeHidden();

  for (const [trigger, role] of [
    ["All filters", "dialog"],
    ["Rename", "dialog"],
    ["Delete lineup", "alertdialog"],
  ] as const) {
    await page.getByRole("button", { name: trigger, exact: true }).click();
    await expect(page.getByRole(role)).toBeVisible();
    await expectAccessible(page);
    await page.keyboard.press("Escape");
    await expect(page.getByRole(role)).toBeHidden();
  }

  await page.getByRole("button", { name: "Show a toast" }).click();
  await expect(page.getByRole("group", { name: "Lineup saved" })).toBeVisible();
  await page.getByRole("switch", { name: "Show the bottom sheet" }).click();
  await page.getByRole("button", { name: "Expand", exact: true }).click();
  await expect(page.getByRole("button", { name: "Expand fully" })).toBeVisible();
  await expectAccessible(page);
});

test("the tooltip of an icon button passes axe", async ({ page }) => {
  onlyIn("desktop");
  await openGallery(page);
  await page.getByRole("button", { name: "Search", exact: true }).hover();
  await expect(page.locator("[data-tooltip-content]")).toHaveText("Search");
  await expectAccessible(page);
});

test("controls are 36 or 40 px on desktop and 44 px on phones and in the overlay", async ({
  page,
}) => {
  await openGallery(page);
  const roomy = isRoomy();
  const buttons = page.getByRole("region", { name: "Buttons" });

  expect(await height(buttons.getByRole("button", { name: "Outline", exact: true }))).toBe(
    roomy ? 44 : 40,
  );
  expect(await height(buttons.getByRole("button", { name: "Top bar" }))).toBe(roomy ? 44 : 36);
  const search = buttons.getByRole("button", { name: "Search", exact: true });
  expect(await search.boundingBox()).toMatchObject({
    width: roomy ? 44 : 36,
    height: roomy ? 44 : 36,
  });
  expect(await height(page.getByRole("button", { name: "Inferno", exact: true }))).toBe(
    roomy ? 44 : 36,
  );
  expect(await height(page.getByRole("radiogroup", { name: "Side", exact: true }))).toBe(
    roomy ? 44 : 36,
  );
  expect(await height(page.getByRole("combobox", { name: "Map Mirage" }))).toBe(roomy ? 44 : 40);
  // Text fields are 44 px everywhere.
  expect(await height(page.getByRole("textbox", { name: "Name", exact: true }))).toBe(44);
});

test("the copy button copies, says so, and turns back after 2 s", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.clock.install();
  await openGallery(page);
  const button = page
    .getByRole("region", { name: "Buttons" })
    .getByRole("button", { name: /^(Copy command|Copied)$/ });

  await button.click();
  await expect(button).toHaveText("Copied");
  await expect(page.getByRole("status").filter({ hasText: "Copied" })).toHaveCount(1);
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(command);

  await page.clock.fastForward(2100);
  await expect(button).toHaveText("Copy command");
  await expect(page.getByRole("status").filter({ hasText: "Copied" })).toHaveCount(0);
});

test("a toast goes after 4 s, but not while the pointer rests on it", async ({ page }) => {
  await page.clock.install();
  await openGallery(page);
  const show = page.getByRole("button", { name: "Show a toast" });
  const toast = page.getByRole("group", { name: "Lineup saved" });

  await show.click();
  await expect(toast).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: "Lineup saved" })).toHaveCount(1);
  await page.clock.fastForward(3800);
  await expect(toast).toBeVisible();
  await page.clock.fastForward(400);
  await expect(toast).toBeHidden();

  await show.click();
  await toast.hover();
  await page.clock.fastForward(10_000);
  await expect(toast).toBeVisible();
  await page.mouse.move(1, 1);
  await page.clock.fastForward(4200);
  await expect(toast).toBeHidden();

  // Focus holds it too, even when the pointer passes over and leaves meanwhile.
  await show.click();
  await toast.getByRole("button", { name: "Close" }).focus();
  await toast.hover();
  await page.mouse.move(1, 1);
  await page.clock.fastForward(10_000);
  await expect(toast).toBeVisible();
  await show.focus();
  await page.clock.fastForward(4200);
  await expect(toast).toBeHidden();
});

test("a sheet keeps focus inside, closes on Escape and gives focus back", async ({ page }) => {
  await openGallery(page);
  const trigger = page.getByRole("button", { name: "All filters", exact: true });
  await trigger.click();
  const sheet = page.getByRole("dialog", { name: "Filters · 3" });
  await expect(sheet).toBeVisible();

  const viewport = page.viewportSize() ?? { width: 0, height: 0 };
  const phone = test.info().project.name === "phone";
  // Full screen on phones, 420 px on the right elsewhere; polled, because it slides in.
  await expect
    .poll(async () => await sheet.boundingBox())
    .toEqual({
      x: phone ? 0 : viewport.width - 420,
      y: 0,
      width: phone ? viewport.width : 420,
      height: viewport.height,
    });

  for (let i = 0; i < 20; i++) {
    await page.keyboard.press("Tab");
    expect(await sheet.evaluate((el) => el.contains(document.activeElement))).toBe(true);
  }
  await page.keyboard.press("Escape");
  await expect(sheet).toBeHidden();
  await expect(trigger).toBeFocused();
});

test("with reduced motion the sheet doesn't slide", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await openGallery(page);
  await page.getByRole("button", { name: "All filters", exact: true }).click();
  const sheet = page.getByRole("dialog", { name: "Filters · 3" });
  const duration = await sheet.evaluate((el) => getComputedStyle(el).transitionDuration);
  expect(Number.parseFloat(duration)).toBeLessThan(0.001);
});

test("the bottom sheet steps with its handle, drags and drops to peek on Escape", async ({
  page,
}) => {
  await openGallery(page);
  await page.getByRole("switch", { name: "Show the bottom sheet" }).click();
  const sheet = page.getByRole("dialog", { name: "8 lineups in view · 1 selected" });
  const handle = sheet.getByRole("button").first();
  const peek = 120;

  await expect(handle).toHaveAccessibleName("Expand");
  await expect(handle).toHaveAttribute("aria-expanded", "false");
  await expect.poll(() => height(sheet)).toBe(peek);

  await handle.click();
  await expect(handle).toHaveAccessibleName("Expand fully");
  await expect(handle).toHaveAttribute("aria-expanded", "true");
  await handle.click();
  await expect(handle).toHaveAccessibleName("Collapse");
  const full = await height(sheet.locator(".."));
  await expect.poll(() => height(sheet)).toBe(full);

  await page.keyboard.press("Escape");
  await expect(handle).toHaveAccessibleName("Expand");
  await expect.poll(() => height(sheet)).toBe(peek);

  // Pulled up 300 px and let go: it snaps to a stop above peek, not where the finger stopped.
  const box = (await handle.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
  const x = box.x + box.width / 2;
  const y = box.y + box.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x, y - 300, { steps: 20 });
  await page.mouse.up();
  await expect(handle).not.toHaveAccessibleName("Expand");
  // Polled: it glides to the stop.
  await expect
    .poll(async () => [Math.round(full / 2), full].includes(await height(sheet)))
    .toBe(true);
});

test("a segmented control follows the arrow keys and can't be emptied", async ({ page }) => {
  await openGallery(page);
  const group = page.getByRole("radiogroup", { name: "Side", exact: true });
  const all = group.getByRole("radio", { name: "All" });

  await all.click();
  await expect(all).toBeChecked();
  await all.click();
  await expect(all).toBeChecked();
  await page.keyboard.press("ArrowRight");
  await expect(group.getByRole("radio", { name: "T", exact: true })).toBeChecked();
  await expect(all).not.toBeChecked();
});

test("a disabled icon button can't be reached or pressed", async ({ page }) => {
  await openGallery(page);
  const bell = page.getByRole("button", { name: "Notifications", exact: true });
  await expect(bell).toBeDisabled();
  await expect(bell).not.toHaveAttribute("tabindex", "0");
});

test("icon buttons have a tooltip on desktop only", async ({ page }) => {
  await openGallery(page);
  const search = page.getByRole("button", { name: "Search", exact: true });
  if (test.info().project.name === "desktop") {
    await search.hover();
    await expect(page.locator("[data-tooltip-content]")).toHaveText("Search");
  } else {
    await expect(search).not.toHaveAttribute("data-tooltip-trigger");
  }
});

test("a utility chip that is on draws its tile in the other theme's colours", async ({ page }) => {
  for (const [colorScheme, other] of [
    ["dark", "light"],
    ["light", "dark"],
  ] as const) {
    await page.emulateMedia({ colorScheme });
    await openGallery(page);
    const smoke = page
      .getByRole("region", { name: "Chips" })
      .getByRole("button", { name: "Smoke", exact: true });
    await expect(smoke).toHaveAttribute("aria-pressed", "true");
    await expect(smoke.locator("[data-theme]")).toHaveAttribute("data-theme", other);
    await smoke.click();
    await expect(smoke.locator("[data-theme]")).toHaveCount(0);
  }
});
