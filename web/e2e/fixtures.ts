import AxeBuilder from "@axe-core/playwright";
import { type ConsoleMessage, expect, type Page, test as base } from "@playwright/test";

export { expect };

// The projects in playwright.config.ts are named after the frame they expect.
export type FrameVariant = "phone" | "desktop" | "overlay";

// Signed out, the app asks the server who it is on every visit and gets a 401, which Chromium logs
// as a failed resource. Expected; a 401 from anywhere else is not.
function expectedNoise(msg: ConsoleMessage): boolean {
  return (
    msg.type() === "error" &&
    URL.parse(msg.location().url)?.pathname === "/api/v1/me" &&
    msg.text().includes("401")
  );
}

export const test = base.extend<{ consoleGuard: undefined }>({
  // Every test fails on a console error or warning, or an uncaught exception, in any of its pages.
  // Chromium reports CSP violations as console errors, so this is the CSP check too.
  consoleGuard: [
    async ({ context }, use) => {
      const problems: string[] = [];
      context.on("console", (msg) => {
        if ((msg.type() === "error" || msg.type() === "warning") && !expectedNoise(msg)) {
          problems.push(`${msg.type()}: ${msg.text()} (${msg.location().url})`);
        }
      });
      context.on("weberror", (error) => {
        problems.push(`uncaught: ${error.error().message}`);
      });
      await use(undefined);
      expect(problems, "console errors, warnings or uncaught exceptions").toEqual([]);
    },
    { auto: true },
  ],
});

// For a check of one frame's own behaviour: the other projects skip it.
export function onlyIn(frame: FrameVariant): void {
  test.skip(test.info().project.name !== frame, `${frame} frame only`);
}

export function frameOf(page: Page) {
  return page.locator("[data-frame]");
}

// Browser text zoom: labels take more room while the window keeps its width and frame.
export async function zoomText(page: Page, factor: number): Promise<void> {
  await page.addStyleTag({ content: `html { zoom: ${factor} }` });
}

// WCAG 2.2, levels A and AA.
const wcagTags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];

export async function expectAccessible(page: Page): Promise<void> {
  // A menu or sheet still fading in would be measured at part opacity. bits-ui marks one that is
  // about to come or go, and only then does its transition run: wait until both are over.
  await page.waitForFunction(
    () =>
      document.querySelector("[data-starting-style], [data-ending-style]") === null &&
      document.getAnimations().every((a) => a.playState !== "running"),
  );
  const { violations } = await new AxeBuilder({ page }).withTags(wcagTags).analyze();
  const found = violations.map(
    (v) =>
      `${v.id} (${v.impact ?? "?"}): ${v.help}\n` +
      v.nodes.map((n) => `  ${n.target.join(" ")}`).join("\n"),
  );
  expect(found, "axe violations").toEqual([]);
}
