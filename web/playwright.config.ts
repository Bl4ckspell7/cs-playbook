import { defineConfig } from "@playwright/test";

import { addr, e2eBinary } from "./e2e/accounts.js";

// Runs inside the pinned Playwright image (make e2e), whose browsers belong to the exact
// @playwright/test version in package.json.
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
  // The binary with the web app embedded, as a release ships it but with the dev sign-in, against
  // the database that make e2e prepared (CSP_DATABASE_URL). Steam and Discord sign-in go to that
  // build's fakes. All of them warn at every start.
  webServer: {
    command: `${e2eBinary} serve`,
    url: `http://${addr}/readyz`,
    // Errors only: the access log of every request would drown the test output.
    env: {
      CSP_HTTP_ADDR: addr,
      CSP_PUBLIC_URL: `http://${addr}`,
      CSP_LOG_FORMAT: "text",
      CSP_LOG_LEVEL: "error",
      CSP_DEV_FAKE_PROVIDERS: "true",
      // The Makefile's development key.
      CSP_FIELD_KEY: "Y3MtcGxheWJvb2sgZGV2ZWxvcG1lbnQga2V5IG9ubHk=",
    },
    reuseExistingServer: false,
    stdout: "ignore",
    stderr: "pipe",
  },
  // The three frames of handoff 03. The Steam overlay is Chromium, as are these. They start once
  // setup has made the instance's admin.
  projects: [
    { name: "setup", testMatch: /\.setup\.ts$/ },
    {
      name: "phone",
      use: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true },
      dependencies: ["setup"],
    },
    {
      name: "desktop",
      use: { viewport: { width: 1440, height: 900 } },
      dependencies: ["setup"],
    },
    // A small window with a mouse: automatic overlay mode.
    {
      name: "overlay",
      use: { viewport: { width: 800, height: 500 } },
      dependencies: ["setup"],
    },
  ],
});
