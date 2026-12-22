<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import { canManage } from "#lib/features/spaces/roles.js";
  import TeamFrame from "#lib/features/spaces/TeamFrame.svelte";
  import TeamSettings from "#lib/features/spaces/TeamSettings.svelte";
  import { m } from "#lib/paraglide/messages.js";

  // Signed out: sign in, then come back.
  const me = meQuery();
  $effect(() => {
    if (me.data === null) {
      void goto(signInHref(page.url), { replace: true });
    }
  });
</script>

<TeamFrame tab="settings">
  {#snippet children(team)}
    {#if canManage(team.role)}
      {#key team.id}
        <TeamSettings {team} />
      {/key}
    {:else}
      <h2 class="text-ink mt-6 text-lg font-semibold">{m.team_settings_only_title()}</h2>
      <p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.team_settings_only_body()}</p>
    {/if}
  {/snippet}
</TeamFrame>
