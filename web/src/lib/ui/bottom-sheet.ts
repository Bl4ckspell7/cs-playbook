// Handoff 05: a bottom sheet rests at one of three heights.
export const sheetHeights = ["peek", "half", "full"] as const;
export type SheetHeight = (typeof sheetHeights)[number];
export type SheetStops = Record<SheetHeight, number>;

// The handle button's step, the non-drag way through all three (WCAG 2.5.7).
export function nextHeight(height: SheetHeight): SheetHeight {
  if (height === "peek") {
    return "half";
  }
  return height === "half" ? "full" : "peek";
}

// Pixel heights for the space the sheet may fill; peek is handle + one row.
export function sheetStops(available: number, peek: number): SheetStops {
  const full = Math.max(available, peek);
  return { peek, half: Math.max(peek, Math.round(full / 2)), full };
}

export function clampHeight(px: number, stops: SheetStops): number {
  return Math.min(Math.max(px, stops.peek), stops.full);
}

// A release faster than this (px/ms) flicks on to the next stop in its direction.
export const flickVelocity = 0.5;

// The speed of the last move counts only if the finger let go right after it: one that stopped
// sends no further moves, and its release is no flick.
export const flickWindowMs = 100;

export function releaseVelocity(velocity: number, lastMoveAt: number, releasedAt: number): number {
  return releasedAt - lastMoveAt > flickWindowMs ? 0 : velocity;
}

// Where a drag comes to rest: `px` is the height at release, `velocity` the growth in px/ms
// (positive while the sheet is pulled up).
export function snapHeight(px: number, velocity: number, stops: SheetStops): SheetHeight {
  if (velocity >= flickVelocity) {
    return sheetHeights.find((h) => stops[h] > px) ?? "full";
  }
  if (velocity <= -flickVelocity) {
    return sheetHeights.findLast((h) => stops[h] < px) ?? "peek";
  }
  let nearest: SheetHeight = "peek";
  for (const h of sheetHeights) {
    if (Math.abs(stops[h] - px) < Math.abs(stops[nearest] - px)) {
      nearest = h;
    }
  }
  return nearest;
}
