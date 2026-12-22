import { expect, test } from "bun:test";

import { desktopSections, phoneSections, phoneTitles, sectionOf } from "./nav.js";
import { visibleCount } from "./overflow.js";
import { frameVariant } from "./variant.js";

test("overlay mode wins, then the width picks phone or desktop", () => {
  expect(frameVariant(true, 1920)).toBe("overlay");
  expect(frameVariant(true, 390)).toBe("overlay");
  expect(frameVariant(false, 1023)).toBe("phone");
  expect(frameVariant(false, 1024)).toBe("desktop");
});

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
  // A team's pages are under /s, the list of teams under /teams.
  expect(sectionOf("/teams/new", desktopSections)?.id).toBe("team");
  expect(sectionOf("/s/foxes/settings", desktopSections)?.id).toBe("team");
  expect(sectionOf("/settings", phoneTitles)?.id).toBe("me");
  expect(sectionOf("/s/foxes", phoneTitles)?.id).toBe("team");
});
