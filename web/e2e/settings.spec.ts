import { expect, frameOf, test } from "./fixtures.js";

test("a theme choice survives a reload", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("/settings");
  const html = page.locator("html");
  await expect(html).toHaveAttribute("data-theme", "dark");

  await page.getByRole("radio", { name: "Light", exact: true }).check();
  await expect(html).toHaveAttribute("data-theme", "light");
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute("content", "#F7F6F2");

  await page.reload();
  await expect(html).toHaveAttribute("data-theme", "light");
  await expect(page.getByRole("radio", { name: "Light", exact: true })).toBeChecked();
});

test("the system theme follows the OS while the page is open", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/settings");
  const html = page.locator("html");
  await expect(page.getByRole("radio", { name: "System", exact: true })).toBeChecked();
  await expect(html).toHaveAttribute("data-theme", "light");

  await page.emulateMedia({ colorScheme: "dark" });
  await expect(html).toHaveAttribute("data-theme", "dark");
});

test("German survives a reload and beats the browser's English", async ({ page }) => {
  await page.goto("/settings");
  const html = page.locator("html");
  const title = page.getByRole("heading", { level: 1 });
  await expect(html).toHaveAttribute("lang", "en");

  // Switching the language reloads the page, so click instead of check.
  await page.getByRole("radio", { name: "Deutsch" }).click();
  await expect(title).toHaveText("Einstellungen");
  await expect(html).toHaveAttribute("lang", "de");

  await page.reload();
  await expect(title).toHaveText("Einstellungen");
  await expect(page.getByRole("radio", { name: "Deutsch" })).toBeChecked();
});

test.describe("a browser that asks for German", () => {
  test.use({ locale: "de-DE" });

  test("gets German from the start", async ({ page }) => {
    await page.goto("/settings");
    await expect(page.locator("html")).toHaveAttribute("lang", "de");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Einstellungen");
  });
});

test("overlay mode: On survives a reload, Off overrules the automatic choice", async ({
  page,
}, testInfo) => {
  await page.goto("/settings");
  await page.getByRole("radio", { name: "On", exact: true }).check();
  await expect(frameOf(page)).toHaveAttribute("data-frame", "overlay");

  await page.reload();
  await expect(frameOf(page)).toHaveAttribute("data-frame", "overlay");

  // Off leaves the frame to the window size: the overlay project's small window gets the phone frame.
  await page.getByRole("radio", { name: "Off", exact: true }).check();
  await expect(frameOf(page)).toHaveAttribute(
    "data-frame",
    testInfo.project.name === "desktop" ? "desktop" : "phone",
  );
});

test("About shows the version the server reports", async ({ page, request }) => {
  const response = await request.get("/api/v1/meta");
  expect(response.ok()).toBe(true);
  const meta = (await response.json()) as { version: string };

  await page.goto("/settings");
  await expect(page.locator('dt:text-is("Version") + dd')).toHaveText(meta.version);
});
