<script lang="ts">
  import type { Snippet } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import type { Team } from "./api.js";
  import TeamFrame from "./TeamFrame.svelte";

  interface Props {
    tab: "members" | "invites" | "settings";
    allowed: (team: Team) => boolean;
    // What someone reads who may see the team, but not this tab.
    title: string;
    body: string;
    children: Snippet<[Team]>;
  }

  let { tab, allowed, title, body, children: content }: Props = $props();

  // Signed out: sign in, then come back.
  const me = meQuery();
  $effect(() => {
    if (me.data === null) {
      void goto(signInHref(page.url), { replace: true });
    }
  });
</script>

<!-- A page of a team that not everyone who sees the team may use. -->
<TeamFrame {tab}>
  {#snippet children(team)}
    {#if allowed(team)}
      <!-- Nothing opened or shown for one team carries over to the next. -->
      {#key team.id}
        {@render content(team)}
      {/key}
    {:else}
      <h2 class="text-ink mt-6 text-lg font-semibold">{title}</h2>
      <p class="text-md text-ink-muted mt-2 max-w-[72ch]">{body}</p>
    {/if}
  {/snippet}
</TeamFrame>
