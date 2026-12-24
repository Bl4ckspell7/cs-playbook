<script lang="ts">
  import { meQuery, unanswered } from "#lib/api/queries.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import IconButton from "#lib/ui/IconButton.svelte";
  import PlayerToken from "#lib/ui/PlayerToken.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { type RosterPlace, rosterQuery, type Team } from "./api.js";
  import PlaceSheet from "./PlaceSheet.svelte";
  import { canManage } from "./roles.js";

  let { team }: { team: Team } = $props();

  const me = meQuery();
  const roster = rosterQuery(() => team.slug);

  let editing = $state<number>();
  let open = $state(false);

  function edit(place: RosterPlace): void {
    editing = place.number;
    open = true;
  }

  function metaOf(place: RosterPlace): string {
    const you = place.account !== undefined && place.account === me.data?.id;
    return [...place.roles, ...(you ? [m.member_you()] : [])].join(" · ");
  }
</script>

<section aria-labelledby="team-roster" class="mt-6 max-w-xl">
  <h2 id="team-roster" class="text-ink text-lg font-semibold">{m.roster_title()}</h2>
  <p class="text-ink-muted mt-2 text-sm">{m.roster_hint()}</p>
  <div class="mt-4">
    {#if roster.isPending}
      <div aria-busy="true" class="flex flex-col gap-2">
        <span class="sr-only">{m.loading()}</span>
        <Skeleton class="h-13 w-full" />
        <Skeleton class="h-13 w-full" />
      </div>
    {:else if roster.data && !unanswered(roster)}
      <ol class="divide-line border-line divide-y border-y">
        {#each roster.data as place (place.number)}
          <li class="flex min-h-13 items-center gap-3 py-2">
            <PlayerToken
              number={place.number}
              colour={place.colour}
              size={32}
              label={m.roster_place({ n: place.number })}
            />
            <div class="min-w-0 flex-1">
              <p
                class={[
                  "text-md break-words",
                  place.name === undefined ? "text-ink-muted" : "text-ink font-medium",
                ]}
              >
                {place.name ?? m.roster_nobody()}
              </p>
              {#if metaOf(place)}
                <p class="cp-label mt-0.5 break-words">{metaOf(place)}</p>
              {/if}
            </div>
            {#if canManage(team.role)}
              <IconButton
                icon="ui/pen"
                label={m.roster_edit({ n: place.number })}
                tooltip={false}
                onclick={() => edit(place)}
              />
            {/if}
          </li>
        {/each}
      </ol>
      {#each roster.data.filter((p) => p.number === editing) as place (place.number)}
        <PlaceSheet bind:open {team} {place} places={roster.data} />
      {/each}
    {:else}
      <Notice>{m.roster_failed()}</Notice>
    {/if}
  </div>
</section>
