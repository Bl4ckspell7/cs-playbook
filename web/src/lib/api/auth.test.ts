import { describe, expect, test } from "bun:test";

import { isClientError, isUnauthorized, safeReturnTo, signInHref } from "./auth.js";
import { ApiError } from "./client.js";

describe("safeReturnTo", () => {
  test.each([
    ["/library", "/library"],
    ["/library?map=mirage#top", "/library?map=mirage#top"],
    ["/s/northline/lineups", "/s/northline/lineups"],
  ])("keeps the path %p", (raw, want) => {
    expect(safeReturnTo(raw)).toBe(want);
  });

  test.each([
    [null],
    [undefined],
    [""],
    ["library"],
    ["https://evil.example/"],
    ["//evil.example/"],
    ["/\\evil.example/"],
    ["\\\\evil.example/"],
    ["/\t/evil.example/"],
    ["/\n/evil.example/"],
    ["javascript:alert(1)"],
    ["/sign-in"],
    ["/sign-in?returnTo=%2Flibrary"],
    [`/library?q=${"x".repeat(2048)}`],
  ])("falls back to the start page for %p", (raw) => {
    expect(safeReturnTo(raw)).toBe("/");
  });
});

test("signInHref comes back to the current page", () => {
  const href = signInHref(new URL("https://playbook.example/library?map=mirage"));
  expect(href).toBe("/sign-in?returnTo=%2Flibrary%3Fmap%3Dmirage");
  const back = new URL(href, "https://playbook.example").searchParams.get("returnTo");
  expect(safeReturnTo(back)).toBe("/library?map=mirage");
});

test("only API 401s count as unauthorized, only 4xx as client errors", () => {
  expect(isUnauthorized(new ApiError(401, undefined))).toBe(true);
  expect(isUnauthorized(new ApiError(403, undefined))).toBe(false);
  expect(isUnauthorized(new Error("401"))).toBe(false);
  expect(isClientError(new ApiError(404, undefined))).toBe(true);
  expect(isClientError(new ApiError(503, undefined))).toBe(false);
  expect(isClientError(new TypeError("fetch failed"))).toBe(false);
});
