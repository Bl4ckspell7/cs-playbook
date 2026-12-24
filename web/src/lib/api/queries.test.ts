import { expect, test } from "bun:test";

import { ApiError } from "./client.js";
import { unanswered } from "./queries.js";

test("a refetch that didn't get through keeps what is shown, a refusal doesn't", () => {
  const data = { server: "a.example" };
  const offline = new TypeError("Failed to fetch");
  expect(unanswered({ data, error: null })).toBe(false);
  expect(unanswered({ data: undefined, error: null })).toBe(false); // still loading
  expect(unanswered({ data, error: offline })).toBe(false);
  expect(unanswered({ data, error: new ApiError(502, undefined) })).toBe(false);
  expect(unanswered({ data, error: new ApiError(403, undefined) })).toBe(true);
  expect(unanswered({ data, error: new ApiError(409, undefined) })).toBe(true);
  expect(unanswered({ data: undefined, error: offline })).toBe(true);
});
