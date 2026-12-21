import createClient from "openapi-fetch";

import type { components, paths } from "./schema.js";

export type Problem = components["schemas"]["Problem"];
export type Meta = components["schemas"]["Meta"];
export type Account = components["schemas"]["Account"];

export const api = createClient<paths>({ baseUrl: "/api/v1" });

// A failed API call: the status, the RFC 9457 problem when the server sent one, and for a 429 how
// many seconds to wait.
export class ApiError extends Error {
  readonly status: number;
  readonly problem: Problem | undefined;
  readonly retryAfter: number | undefined;

  constructor(status: number, problem: Problem | undefined, retryAfter?: number) {
    super(problem?.detail ?? problem?.title ?? `HTTP ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.problem = problem;
    this.retryAfter = retryAfter;
  }
}

function isProblem(value: unknown): value is Problem {
  return typeof value === "object" && value !== null && "status" in value && "title" in value;
}

// The data of a successful call; an ApiError for anything else.
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (result.response.ok && result.error === undefined) {
    return result.data as T;
  }
  const retryAfter = Number.parseInt(result.response.headers.get("Retry-After") ?? "", 10);
  throw new ApiError(
    result.response.status,
    isProblem(result.error) ? result.error : undefined,
    Number.isNaN(retryAfter) ? undefined : retryAfter,
  );
}
