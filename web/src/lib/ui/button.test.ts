import { expect, test } from "bun:test";

import { buttonClass, buttonVariants, iconButtonClass } from "./button.js";

test("buttons are 40 px on desktop, 36 px in a top bar, 44 px where controls are big", () => {
  for (const variant of buttonVariants) {
    const md = buttonClass(variant).split(" ");
    expect(md).toContain("min-h-10");
    expect(md).toContain("roomy:min-h-11");
    expect(md).toContain("disabled:opacity-40");
    expect(buttonClass(variant, "sm").split(" ")).toContain("min-h-9");
  }
  const icon = iconButtonClass().split(" ");
  expect(icon).toContain("size-9");
  expect(icon).toContain("roomy:size-11");
});
