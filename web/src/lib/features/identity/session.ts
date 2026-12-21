import type { QueryClient } from "@tanstack/svelte-query";

import type { Account } from "#lib/api/client.js";

// Kept: `me`, which is overwritten in place (removing it would cut off the components that watch
// it), and the queries that are the same for everyone: the instance's facts, and what an invite or
// reset link's token alone reveals. A page that shows one may still be open.
const kept = new Set(["me", "meta", "invite", "password-reset"]);

// Switches the cache to account, or to nobody: nothing cached for whoever used this browser before
// may show to the next person.
export function switchAccount(queryClient: QueryClient, account: Account | null): void {
  queryClient.removeQueries({ predicate: (q) => !kept.has(String(q.queryKey[0])) });
  queryClient.setQueryData(["me"], account);
}
