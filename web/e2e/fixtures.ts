import AxeBuilder from "@axe-core/playwright";
import {
  type APIRequestContext,
  type BrowserContext,
  type ConsoleMessage,
  expect,
  type Page,
  test as base,
} from "@playwright/test";

import { adminState } from "./accounts.js";

export { expect };

// The projects in playwright.config.ts are named after the frame they expect.
export type FrameVariant = "phone" | "desktop" | "overlay";

// A request a test means to fail: Chromium logs every failed one as a console error.
export interface ExpectedFailure {
  path: string; // the path, or a prefix of it ending in "/"
  status: number;
}

// Signed out, the app asks the server who it is on every visit and gets a 401. Expected, as are
// the failures a test lists; any other failed request is not.
function expectedNoise(msg: ConsoleMessage, failures: readonly ExpectedFailure[]): boolean {
  const path = URL.parse(msg.location().url)?.pathname ?? "";
  return (
    msg.type() === "error" &&
    [{ path: "/api/v1/me", status: 401 }, ...failures].some(
      (f) =>
        (path === f.path || (f.path.endsWith("/") && path.startsWith(f.path))) &&
        msg.text().includes(`status of ${f.status}`),
    )
  );
}

// Collects what a context's pages complain about, for expecting none at the end.
function watch(context: BrowserContext, failures: readonly ExpectedFailure[]): string[] {
  const problems: string[] = [];
  context.on("console", (msg) => {
    if ((msg.type() === "error" || msg.type() === "warning") && !expectedNoise(msg, failures)) {
      problems.push(`${msg.type()}: ${msg.text()} (${msg.location().url})`);
    }
  });
  context.on("weberror", (error) => {
    problems.push(`uncaught: ${error.error().message}`);
  });
  return problems;
}

function expectQuiet(problems: readonly string[]): void {
  expect(problems, "console errors, warnings or uncaught exceptions").toEqual([]);
}

export const test = base.extend<{
  consoleGuard: undefined;
  // A second person's browser, watched like the first one's.
  otherPage: Page;
  expectedFailures: ExpectedFailure[];
  adminApi: APIRequestContext;
}>({
  // A test adds the requests it makes fail on purpose: expectedFailures.push({ path, status }).
  expectedFailures: async ({}, use) => {
    await use([]);
  },
  // The API as the instance's admin, for setting up what a test needs (invites).
  adminApi: async ({ playwright, baseURL }, use) => {
    const api = await playwright.request.newContext({ baseURL, storageState: adminState });
    await use(api);
    await api.dispose();
  },
  // Every test fails on a console error or warning, or an uncaught exception, in any of its pages.
  // Chromium reports CSP violations as console errors, so this is the CSP check too.
  consoleGuard: [
    async ({ context, expectedFailures }, use) => {
      const problems = watch(context, expectedFailures);
      await use(undefined);
      expectQuiet(problems);
    },
    { auto: true },
  ],
  otherPage: async ({ browser, contextOptions, baseURL, expectedFailures }, use) => {
    const context = await browser.newContext({ ...contextOptions, baseURL });
    const problems = watch(context, expectedFailures);
    await use(await context.newPage());
    await context.close();
    expectQuiet(problems);
  },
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
