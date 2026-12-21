import { expect, test } from "bun:test";

import { initial } from "./avatar.js";

test("an avatar shows the first letter or digit, whole", () => {
  expect(initial("kesh")).toBe("K");
  expect(initial("  mira ")).toBe("M");
  expect(initial("ärger")).toBe("Ä");
  // A decomposed umlaut is one character on screen, and stays one.
  expect(initial("a\u0308rger")).toBe("A\u0308");
  expect(initial("@volt")).toBe("V");
  expect(initial("9ine")).toBe("9");
  expect(initial("🔥")).toBe("🔥");
  expect(initial("")).toBe("?");
  expect(initial("   ")).toBe("?");
});
