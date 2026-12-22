<script lang="ts">
  import TeamFrame from "#lib/features/spaces/TeamFrame.svelte";
  import TeamOverview from "#lib/features/spaces/TeamOverview.svelte";
</script>

<TeamFrame tab="overview">
  {#snippet children(team)}
    <TeamOverview {team} />
  {/snippet}
</TeamFrame>
