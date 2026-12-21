import { expect, test } from "bun:test";

import {
  clampHeight,
  nextHeight,
  releaseVelocity,
  sheetStops,
  snapHeight,
} from "./bottom-sheet.js";

test("the bottom sheet handle steps through all three heights", () => {
  expect(nextHeight("peek")).toBe("half");
  expect(nextHeight("half")).toBe("full");
  expect(nextHeight("full")).toBe("peek");
});

test("a dragged bottom sheet snaps to the nearest height, a flick to the next", () => {
  const stops = sheetStops(700, 120);
  expect(stops).toEqual({ peek: 120, half: 350, full: 700 });
  expect(clampHeight(50, stops)).toBe(120);
  expect(clampHeight(900, stops)).toBe(700);

  expect(snapHeight(200, 0, stops)).toBe("peek");
  expect(snapHeight(300, 0, stops)).toBe("half");
  expect(snapHeight(600, 0.2, stops)).toBe("full");

  // Flicked up a little from peek: on to half, not back to peek.
  expect(snapHeight(150, 0.8, stops)).toBe("half");
  expect(snapHeight(350, 0.8, stops)).toBe("full");
  expect(snapHeight(690, 0.8, stops)).toBe("full");
  // Flicked down from just below full: back to half.
  expect(snapHeight(650, -0.8, stops)).toBe("half");
  expect(snapHeight(130, -0.8, stops)).toBe("peek");
});

test("a finger that stopped before letting go doesn't flick", () => {
  expect(releaseVelocity(1.2, 1000, 1050)).toBe(1.2);
  expect(releaseVelocity(1.2, 1000, 1100)).toBe(1.2);
  expect(releaseVelocity(1.2, 1000, 2000)).toBe(0);
  // Dragged fast to 380, held still, let go: the nearest stop, half, not full.
  const stops = sheetStops(700, 120);
  expect(snapHeight(380, releaseVelocity(1.2, 1000, 2000), stops)).toBe("half");
});

test("a window smaller than peek still gives sane stops", () => {
  expect(sheetStops(0, 120)).toEqual({ peek: 120, half: 120, full: 120 });
});
