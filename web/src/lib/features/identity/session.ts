import type { QueryClient } from "@tanstack/svelte-query";

import type { Account } from "#lib/api/client.js";

// Kept: `me`, which is overwritten in place (removing it would cut off the components that watch
// it), and the queries that are the same for everyone: the instance's facts, and what an invite or
// reset link's token alone reveals. A page that shows one may still be open.
const kept = new Set(["me", "meta", "invite", "password-reset"]);

// The frame watches the account's spaces on every page, so a removed query would leave it with the
// old account's and deaf to every later change: they start over instead.
const spaces = "spaces";

// Switches the cache to account, or to nobody: nothing cached for whoever used this browser before
// may show to the next person.
export function switchAccount(queryClient: QueryClient, account: Account | null): void {
  queryClient.removeQueries({
    predicate: ({ queryKey: [name] }) => !kept.has(String(name)) && !(account && name === spaces),
  });
  queryClient.setQueryData(["me"], account);
  if (account) {
    void queryClient.resetQueries({ queryKey: [spaces] });
  }
}
