<script lang="ts">
  import RestrictedTab from "#lib/features/spaces/RestrictedTab.svelte";
  import { canManage } from "#lib/features/spaces/roles.js";
  import TeamInvites from "#lib/features/spaces/TeamInvites.svelte";
  import { m } from "#lib/paraglide/messages.js";
</script>

<RestrictedTab
  tab="invites"
  allowed={(team) => canManage(team.role)}
  title={m.team_settings_only_title()}
  body={m.team_invites_only_body()}
>
  {#snippet children(team)}
    <TeamInvites {team} />
  {/snippet}
</RestrictedTab>
