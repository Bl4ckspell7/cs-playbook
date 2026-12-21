import { defineConfig } from "@playwright/test";

// Runs inside the pinned Playwright image (make e2e), whose browsers belong to the exact
// @playwright/test version in package.json.
const addr = "127.0.0.1:18080";
const ci = Boolean(process.env.CI);

export default defineConfig({
  testDir: "e2e",
  forbidOnly: ci,
  retries: 0,
  reporter: ci
    ? [["github"], ["list"], ["html", { open: "never" }]]
    : [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: `http://${addr}`,
    browserName: "chromium",
    trace: "retain-on-failure",
  },
  // The real binary with the web app embedded, as a release ships it, against the database that
  // make e2e prepared (CSP_DATABASE_URL).
  webServer: {
    command: "../bin/cs-playbook serve",
    url: `http://${addr}/readyz`,
    // Warnings and errors only: the access log of every request would drown the test output.
    env: {
      CSP_HTTP_ADDR: addr,
      CSP_PUBLIC_URL: `http://${addr}`,
      CSP_LOG_FORMAT: "text",
      CSP_LOG_LEVEL: "warn",
    },
    reuseExistingServer: false,
    stdout: "ignore",
    stderr: "pipe",
  },
  // The three frames of handoff 03. The Steam overlay is Chromium, as are these.
  projects: [
    {
      name: "phone",
      use: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true },
    },
    { name: "desktop", use: { viewport: { width: 1440, height: 900 } } },
    // A small window with a mouse: automatic overlay mode.
    { name: "overlay", use: { viewport: { width: 800, height: 500 } } },
  ],
});
