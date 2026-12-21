import { describe, expect, test } from "bun:test";

import { displayNameProblem, usernameProblem } from "./names.js";

describe("usernameProblem", () => {
  test.each([
    ["Bl4ck_spell-7", undefined],
    ["abc", undefined],
    ["a".repeat(24), undefined],
    ["ab", "length"],
    ["a".repeat(25), "length"],
    ["has space", "chars"],
    ["jörg", "chars"],
    ["ADMIN", "reserved"],
    ["", "length"],
  ])("%p → %p", (name, want) => {
    expect(usernameProblem(name)).toBe(want as ReturnType<typeof usernameProblem>);
  });
});

describe("displayNameProblem", () => {
  test.each([
    ["  Robin ", undefined],
    ["é".repeat(32), undefined],
    ["😀".repeat(32), undefined],
    ["é".repeat(33), "length"],
    ["   ", "length"],
    ["tab\tinside", "hidden"],
    ["evil\u202eesrever", "hidden"],
  ])("%p → %p", (name, want) => {
    expect(displayNameProblem(name)).toBe(want as ReturnType<typeof displayNameProblem>);
  });
});
