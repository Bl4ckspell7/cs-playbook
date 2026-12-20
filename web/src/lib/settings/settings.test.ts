import { expect, test } from "bun:test";

import { isOverlayMode, parseOverlayChoice } from "./overlay.js";
import { parseThemeChoice, resolveTheme } from "./theme.js";

test("theme: dark unless the user or the OS asks for light", () => {
  expect(resolveTheme("system", false)).toBe("dark");
  expect(resolveTheme("system", true)).toBe("light");
  expect(resolveTheme("dark", true)).toBe("dark");
  expect(resolveTheme("light", false)).toBe("light");
  expect(parseThemeChoice("light")).toBe("light");
  expect(parseThemeChoice("sepia")).toBe("system");
  expect(parseThemeChoice(null)).toBe("system");
});

const steam =
  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.6478.183 Safari/537.36 Valve Steam GameOverlay/1745876290";
const chrome =
  "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36";

const mouse = false;
const touch = true;

test.each([
  ["auto", steam, 2464, 1484, mouse, true], // the overlay window measured in Phase 0
  ["auto", chrome, 1440, 900, mouse, false],
  ["auto", chrome, 800, 500, mouse, true],
  ["auto", chrome, 1440, 599, mouse, true],
  ["auto", chrome, 899, 900, mouse, true],
  ["auto", chrome, 390, 844, touch, false], // a phone keeps the phone frame
  ["auto", chrome, 844, 390, touch, false], // also turned sideways
  ["auto", chrome, 820, 1180, touch, false], // a tablet
  ["on", chrome, 1440, 900, mouse, true],
  ["off", steam, 800, 500, mouse, false],
] as const)("overlay mode %s, %#", (choice, agent, width, height, coarse, want) => {
  expect(isOverlayMode(choice, agent, width, height, coarse)).toBe(want);
});

test("overlay choice falls back to auto", () => {
  expect(parseOverlayChoice("on")).toBe("on");
  expect(parseOverlayChoice("maybe")).toBe("auto");
});
