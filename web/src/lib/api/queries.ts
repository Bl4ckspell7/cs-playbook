import { createQuery } from "@tanstack/svelte-query";

import { isClientError } from "./auth.js";
import { type Account, ApiError, api, unwrap } from "./client.js";

// The signed-in account, or null: a 401 here only means nobody is signed in, so it doesn't send
// the user to the sign-in page like other 401s do.
export async function fetchMe(): Promise<Account | null> {
  try {
    return unwrap(await api.GET("/me"));
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      return null;
    }
    throw error;
  }
}

export function meQuery() {
  return createQuery(() => ({ queryKey: ["me"], queryFn: fetchMe, staleTime: 60_000 }));
}

// The build doesn't change while the page is open.
export function metaQuery() {
  return createQuery(() => ({
    queryKey: ["meta"],
    queryFn: async () => unwrap(await api.GET("/meta")),
    staleTime: Number.POSITIVE_INFINITY,
  }));
}

// Whether a query has nothing to show: it failed without an earlier answer, or the server now says no.
// When a refetch only didn't get through, what is on screen stays.
export function unanswered(query: { data: unknown; error: unknown }): boolean {
  return query.error !== null && (query.data === undefined || isClientError(query.error));
}
