import { page } from "$app/state";
import { meQuery } from "#lib/api/queries.js";
import { readSetting, removeSetting, writeSetting } from "#lib/settings/storage.js";

import { mySpacesQuery, type TeamSummary } from "./api.js";
import { currentTeam, lastSpaceKey } from "./current.js";

class LastSpace {
  // The id of the team last used, or null for the personal space.
  id = $state(readSetting(lastSpaceKey));

  use(id: string | null): void {
    this.id = id;
    if (id === null) {
      removeSetting(lastSpaceKey);
    } else {
      writeSetting(lastSpaceKey, id);
    }
  }
}

export const lastSpace = new LastSpace();

// The signed-in account's teams and the one it is in; call it while a component initialises.
export function useSpaces() {
  const me = meQuery();
  const spaces = mySpacesQuery(() => Boolean(me.data));
  // Without an account there are none, whatever an earlier one left in the cache.
  const teams = $derived<readonly TeamSummary[]>(me.data ? (spaces.data?.teams ?? []) : []);
  const current = $derived(currentTeam(teams, page.params["team"], lastSpace.id));
  return {
    get account() {
      return me.data ?? undefined;
    },
    // Whether it's still unknown who is here, or which spaces they have.
    get pending() {
      return me.isPending || (Boolean(me.data) && spaces.isPending);
    },
    get failed() {
      return spaces.isError;
    },
    get teams() {
      return teams;
    },
    // undefined: the personal space.
    get current() {
      return current;
    },
  };
}
