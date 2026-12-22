<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import { askToJoin, dropJoinRequest, refreshTeam, type Team } from "./api.js";

  // On the page of a public team, for someone who isn't in it.
  let { team }: { team: Team } = $props();

  const me = meQuery();
  const queryClient = useQueryClient();
  let busy = $state(false);

  async function run(action: () => Promise<void>, failed: string): Promise<void> {
    busy = true;
    try {
      await action();
    } catch {
      toasts.show(failed);
    }
    // Also after a failure: the team may have stopped taking requests, or let them in meanwhile.
    await refreshTeam(queryClient, team.slug);
    busy = false;
  }

  function toggle(account: string): Promise<void> {
    return team.requested
      ? run(() => dropJoinRequest(team.slug, account), m.team_ask_withdraw_failed())
      : run(() => askToJoin(team.slug), m.team_ask_failed());
  }
</script>

<!-- One button for both, so it keeps the focus when it changes. -->
{#if me.data && (team.requested || team.acceptsRequests)}
  <div class="flex flex-col items-start gap-3">
    <p role="status" class="text-md text-ink-muted">
      {team.requested ? m.team_asked() : m.team_ask_hint()}
    </p>
    <Button
      variant={team.requested ? "outline" : "primary"}
      disabled={busy}
      onclick={() => me.data && toggle(me.data.id)}
    >
      {team.requested ? m.team_ask_withdraw() : m.team_ask()}
    </Button>
  </div>
{:else if me.data === null && team.acceptsRequests}
  <Button href={signInHref(page.url)} class="self-start">{m.team_ask_sign_in()}</Button>
{/if}
