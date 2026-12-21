import { describe, expect, test } from "bun:test";

import { ApiError } from "#lib/api/client.js";
import { passwordProblem, passwordProblemOf, waitOf } from "./password.js";
import { recoveryCodesFileName, recoveryCodesText } from "./recovery.js";

describe("passwordProblem", () => {
  test.each([
    ["correct horse battery", "player", undefined],
    ["a".repeat(11), "player", "short"],
    ["a".repeat(12), "player", undefined],
    ["a".repeat(257), "player", "long"],
    // Characters, not UTF-16 units: 12 emoji are 24 units, 11 umlauts 11.
    ["🙂".repeat(12), "player", undefined],
    ["ä".repeat(11), "player", "short"],
    // Full-width letters are their plain selves in NFKC.
    ["ｐｌａｙｅｒ ｏｎｅ ｔｗｏ", "player", "has-name"],
    ["my name is Player-One!", "player-one", "has-name"],
    ["i play on CS-Playbook", "player", "has-name"],
  ])("%p for %p → %p", (password, username, want) => {
    expect(passwordProblem(password, username)).toBe(want as ReturnType<typeof passwordProblem>);
  });
});

describe("passwordProblemOf", () => {
  test("reads the problem's code", () => {
    const problem = { type: "about:blank", title: "Bad Request", status: 400, requestId: "x" };
    expect(passwordProblemOf(new ApiError(400, { ...problem, code: "password-common" }))).toBe(
      "common",
    );
    expect(passwordProblemOf(new ApiError(400, problem))).toBeUndefined();
    expect(passwordProblemOf(new Error("x"))).toBeUndefined();
  });
});

describe("waitOf", () => {
  const now = new Date("2026-12-21T12:00:00Z");
  test("a short wait is a moment, a long one names its end", () => {
    expect(waitOf(new ApiError(429, undefined, 4), now)).toEqual({ kind: "moment" });
    expect(waitOf(new ApiError(429, undefined, 900), now)).toEqual({
      kind: "until",
      at: new Date("2026-12-21T12:15:00Z"),
    });
    expect(waitOf(new ApiError(401, undefined), now)).toBeUndefined();
  });
});

describe("recoveryCodesText", () => {
  test("puts one code on each line", () => {
    expect(recoveryCodesText(["aaaa-bbbb", "cccc-dddd"], "Codes", "Keep them.")).toBe(
      "Codes\n\naaaa-bbbb\ncccc-dddd\n\nKeep them.\n",
    );
    expect(recoveryCodesFileName("alice")).toBe("cs-playbook-recovery-codes-alice.txt");
  });
});
