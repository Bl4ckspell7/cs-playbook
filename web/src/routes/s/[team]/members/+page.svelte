<script lang="ts">
  import RestrictedTab from "#lib/features/spaces/RestrictedTab.svelte";
  import TeamMembers from "#lib/features/spaces/TeamMembers.svelte";
  import { m } from "#lib/paraglide/messages.js";
</script>

<RestrictedTab
  tab="members"
  allowed={(team) => team.role !== undefined}
  title={m.members_only_title()}
  body={m.members_only_body()}
>
  {#snippet children(team)}
    <TeamMembers {team} />
  {/snippet}
</RestrictedTab>
