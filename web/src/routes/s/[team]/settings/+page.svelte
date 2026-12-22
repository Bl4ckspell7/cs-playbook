<script lang="ts">
  import RestrictedTab from "#lib/features/spaces/RestrictedTab.svelte";
  import { canManage } from "#lib/features/spaces/roles.js";
  import TeamSettings from "#lib/features/spaces/TeamSettings.svelte";
  import { m } from "#lib/paraglide/messages.js";
</script>

<RestrictedTab
  tab="settings"
  allowed={(team) => canManage(team.role)}
  title={m.team_settings_only_title()}
  body={m.team_settings_only_body()}
>
  {#snippet children(team)}
    {#key team.id}
      <TeamSettings {team} />
    {/key}
  {/snippet}
</RestrictedTab>
