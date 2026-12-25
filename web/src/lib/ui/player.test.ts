import { expect, test } from "bun:test";

import { playerColours } from "./player.js";

const theme = await Bun.file(new URL("../design/theme.css", import.meta.url)).text();

function luminance(token: string): number {
  const hex = new RegExp(`--color-${token}: #([0-9A-F]{6});`).exec(theme)?.[1];
  if (hex === undefined) throw new Error(`theme.css has no colour ${token}`);
  const [r = 0, g = 0, b = 0] = [0, 2, 4].map((at) => {
    const channel = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

test.each(Object.entries(playerColours))("the number is readable on %s", (_colour, classes) => {
  const token = (prefix: string) =>
    classes
      .split(" ")
      .find((name) => name.startsWith(prefix))
      ?.slice(prefix.length) ?? "";
  const on = luminance(token("text-"));
  const under = luminance(token("bg-"));
  const contrast = (Math.max(on, under) + 0.05) / (Math.min(on, under) + 0.05);
  // WCAG AA for text of this size.
  expect(contrast).toBeGreaterThanOrEqual(4.5);
});
