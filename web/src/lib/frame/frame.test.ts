import { expect, test } from "bun:test";

import { desktopSections, phoneSections, sectionOf } from "./nav.js";
import { visibleCount } from "./overflow.js";

test("all items fit without a More button", () => {
  expect(visibleCount([80, 90, 70], 240, 60)).toBe(3);
});

test("items that don't fit leave room for More", () => {
  // 80 + 90 + 70 = 240 > 200; with More (60): 80 fits (140), 90 doesn't (230).
  expect(visibleCount([80, 90, 70], 200, 60)).toBe(1);
  expect(visibleCount([80, 90, 70], 229, 60)).toBe(1);
  expect(visibleCount([80, 90, 70], 230, 60)).toBe(2);
  expect(visibleCount([80, 90, 70], 239, 60)).toBe(2);
  expect(visibleCount([80, 90, 70], 50, 60)).toBe(0);
  expect(visibleCount([], 0, 60)).toBe(0);
});

test("a path belongs to its section and to nothing else", () => {
  expect(sectionOf("/library", desktopSections)?.id).toBe("library");
  expect(sectionOf("/library/123", desktopSections)?.id).toBe("library");
  expect(sectionOf("/libraryx", desktopSections)).toBeUndefined();
  expect(sectionOf("/settings", desktopSections)).toBeUndefined();
  expect(sectionOf("/settings", phoneSections)?.id).toBe("me");
  expect(sectionOf("/", phoneSections)).toBeUndefined();
});
