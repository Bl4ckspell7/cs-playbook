<script lang="ts">
  import TeamFrame from "#lib/features/spaces/TeamFrame.svelte";
  import TeamOverview from "#lib/features/spaces/TeamOverview.svelte";
</script>

<TeamFrame tab="overview">
  {#snippet children(team)}
    <!-- One team's shown password must not leave the next team's shown, too. -->
    {#key team.id}
      <TeamOverview {team} />
    {/key}
  {/snippet}
</TeamFrame>
