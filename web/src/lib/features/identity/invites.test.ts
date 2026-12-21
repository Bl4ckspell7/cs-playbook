import { describe, expect, test } from "bun:test";

import { shortDate, signInProblem } from "./invites.js";

describe("signInProblem", () => {
  test("knows the server's problems and nothing else", () => {
    expect(signInProblem("no-account")).toBe("no-account");
    expect(signInProblem("failed")).toBe("failed");
    expect(signInProblem("<script>")).toBeUndefined();
    expect(signInProblem(null)).toBeUndefined();
  });
});

describe("shortDate", () => {
  // In the machine's time zone, as the page formats them.
  const now = new Date(2026, 11, 21, 12);
  const iso = (y: number, m: number, d: number) => new Date(y, m - 1, d, 12).toISOString();

  test("leaves out this year", () => {
    expect(shortDate(iso(2026, 12, 28), "en", now)).toBe("Dec 28");
    expect(shortDate(iso(2026, 12, 28), "de", now)).toBe("28. Dez.");
  });
  test("names another year", () => {
    expect(shortDate(iso(2027, 1, 4), "en", now)).toBe("Jan 4, 2027");
  });
});
