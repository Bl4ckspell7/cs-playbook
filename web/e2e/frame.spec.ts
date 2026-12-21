import { expect, frameOf, onlyIn, test, zoomText } from "./fixtures.js";

// The Steam overlay's user agent as measured in Phase 0, build number aside.
const steamOverlayAgent =
  "Mozilla/5.0 (X11; Linux x86_64; Valve Steam GameOverlay/default/1) AppleWebKit/537.36 " +
  "(KHTML, like Gecko) Chrome/126.0.6478.183 Safari/537.36";

const sections = ["Library", "Playbook", "Rooms", "Maps", "Team"];
const germanSections = ["Bibliothek", "Playbook", "Räume", "Karten", "Team"];

test("shows the frame for its size and pointer", async ({ page }, testInfo) => {
  await page.goto("/library");
  await expect(frameOf(page)).toHaveAttribute("data-frame", testInfo.project.name);
});

test("desktop: the nav switches sections", async ({ page }) => {
  onlyIn("desktop");
  await page.goto("/");
  const nav = page.getByRole("navigation", { name: "Main" });
  await expect(nav.getByRole("link")).toHaveText(sections);
  await expect(nav.getByRole("button", { name: "More" })).toHaveCount(0);

  await nav.getByRole("link", { name: "Playbook" }).click();
  await expect(page).toHaveURL("/playbook");
  await expect(nav.getByRole("link", { name: "Playbook" })).toHaveAttribute("aria-current", "page");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Playbook");
});

test("phone: the tab bar switches sections", async ({ page }) => {
  onlyIn("phone");
  await page.goto("/");
  const tabs = page.getByRole("navigation", { name: "Main" });
  await tabs.getByRole("link", { name: "Maps" }).click();
  await expect(page).toHaveURL("/maps");
  await expect(tabs.getByRole("link", { name: "Maps" })).toHaveAttribute("aria-current", "page");
  await expect(page.getByRole("banner")).toContainText("Maps");

  await tabs.getByRole("link", { name: "Me" }).click();
  await expect(page).toHaveURL("/settings");
});

test("overlay: the section menu switches sections", async ({ page }) => {
  onlyIn("overlay");
  await page.goto("/");
  await page.getByRole("button", { name: "Sections: Home" }).click();
  await page.getByRole("menuitem", { name: "Rooms" }).click();
  await expect(page).toHaveURL("/rooms");
  await expect(page.getByRole("button", { name: "Sections: Rooms" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Rooms");
});

test.describe("in the Steam overlay", () => {
  // Its window is large (2464 × 1484 measured), so only the user agent gives it away.
  test.use({ userAgent: steamOverlayAgent, viewport: { width: 1440, height: 900 } });

  test("gets the overlay frame", async ({ page }) => {
    onlyIn("desktop");
    await page.goto("/");
    await expect(frameOf(page)).toHaveAttribute("data-frame", "overlay");
  });
});

test.describe("labels too long for the desktop nav", () => {
  test.use({ viewport: { width: 1280, height: 800 }, locale: "de-DE" });

  test("move into More, uncut", async ({ page }) => {
    onlyIn("desktop");
    await page.goto("/");
    await zoomText(page, 2);
    const nav = page.getByRole("navigation", { name: "Hauptnavigation" });
    const more = nav.getByRole("button", { name: "Mehr" });
    await more.click();
    const menu = page.getByRole("menu");
    await expect(menu).toBeVisible();

    // With the menu open the row has settled: what the nav shows and what More holds are the five
    // sections in order.
    const shown = await nav.getByRole("link").allTextContents();
    await expect(menu.getByRole("menuitem")).toHaveText(germanSections.slice(shown.length));
    expect(shown.map((s) => s.trim())).toEqual(germanSections.slice(0, shown.length));

    // Every item inside the nav: nothing runs under the account area or is cut.
    const navBox = await nav.boundingBox();
    for (const item of [...(await nav.getByRole("link").all()), more]) {
      const box = await item.boundingBox();
      expect(box && navBox && box.x + box.width <= navBox.x + navBox.width + 0.5).toBe(true);
    }
  });
});

test("the skip link moves the focus to the content", async ({ page }) => {
  await page.goto("/library");
  // Keys don't wait for the app the way locators do.
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.keyboard.press("Tab");
  const skip = page.getByRole("link", { name: "Skip to content" });
  await expect(skip).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.locator("main")).toBeFocused();
});
