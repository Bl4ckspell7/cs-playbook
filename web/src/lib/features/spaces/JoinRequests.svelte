<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { ApiError } from "#lib/api/client.js";
  import { shortDate } from "#lib/features/identity/invites.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import Dialog from "#lib/ui/Dialog.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import Switch from "#lib/ui/Switch.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import {
    acceptJoinRequest,
    dropJoinRequest,
    type JoinRequest,
    joinRequestsQuery,
    type JoinRole,
    refreshTeam,
    storeTeam,
    type Team,
    updateTeam,
  } from "./api.js";
  import JoinRoleField from "./JoinRoleField.svelte";

  let { team }: { team: Team } = $props();

  const queryClient = useQueryClient();
  const requests = joinRequestsQuery(() => team.slug);
  const locale = getLocale();
  const id = $props.id();

  let heading = $state<HTMLHeadingElement>();
  let busy = $state(false);

  async function answer(action: () => Promise<void>, done: string): Promise<void> {
    busy = true;
    try {
      await action();
      toasts.show(done);
    } catch (error) {
      const gone = error instanceof ApiError && error.status === 404;
      toasts.show(gone ? m.request_gone() : m.request_failed());
    }
    await refreshTeam(queryClient, team.slug);
    busy = false;
    // The answered row is gone, and the focus with it.
    heading?.focus();
  }

  // Accepting asks for the role first.
  let accepting = $state<JoinRequest>();
  let acceptOpen = $state(false);
  let role = $state<JoinRole>("viewer");

  function askAccept(request: JoinRequest): void {
    accepting = request;
    role = "viewer";
    acceptOpen = true;
  }

  function accept(event: SubmitEvent): void {
    event.preventDefault();
    const request = accepting;
    if (!request || busy) {
      return;
    }
    acceptOpen = false;
    void answer(
      () => acceptJoinRequest(team.slug, request.account, role),
      m.request_accepted({ name: request.displayName }),
    );
  }

  let switching = $state(false);

  async function setAccepting(next: boolean): Promise<void> {
    switching = true;
    try {
      await storeTeam(queryClient, await updateTeam(team.slug, { acceptsRequests: next }));
    } catch {
      toasts.show(m.team_save_failed());
    } finally {
      switching = false;
    }
  }
</script>

<section aria-labelledby="{id}-title" class="max-w-xl">
  <h2
    id="{id}-title"
    bind:this={heading}
    tabindex="-1"
    class="text-ink text-lg font-semibold outline-none"
  >
    {m.requests_title()}
  </h2>
  <Switch
    class="mt-2"
    label={m.requests_switch()}
    bind:checked={() => team.public && team.acceptsRequests, (next) => void setAccepting(next)}
    disabled={switching || !team.public}
  />
  <p class="text-ink-muted text-sm">{team.public ? m.requests_hint() : m.requests_private()}</p>

  <div class="mt-4">
    {#if requests.isPending}
      <div aria-busy="true">
        <span class="sr-only">{m.loading()}</span>
        <Skeleton class="h-13 w-full" />
      </div>
    {:else if requests.isError}
      <Notice>{m.requests_failed()}</Notice>
    {:else if requests.data.length === 0}
      <p class="text-md text-ink">{m.requests_none()}</p>
    {:else}
      <ul class="divide-line border-line divide-y border-y">
        {#each requests.data as request (request.account)}
          <li class="flex min-h-13 flex-wrap items-center gap-x-3 gap-y-2 py-2">
            <Avatar name={request.displayName} />
            <div class="min-w-40 flex-1">
              <p class="text-md text-ink font-medium break-words">{request.displayName}</p>
              <p class="text-ink-muted font-mono text-sm break-all">
                @{request.username} · {shortDate(request.createdAt, locale)}
              </p>
            </div>
            <div class="flex gap-2">
              <Button
                size="sm"
                aria-label={m.request_accept_of({ name: request.displayName })}
                disabled={busy}
                onclick={() => askAccept(request)}
              >
                {m.request_accept()}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                aria-label={m.request_decline_of({ name: request.displayName })}
                disabled={busy}
                onclick={() =>
                  answer(() => dropJoinRequest(team.slug, request.account), m.request_declined())}
              >
                {m.request_decline()}
              </Button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</section>

<Dialog
  bind:open={acceptOpen}
  title={m.request_accept_title({ name: accepting?.displayName ?? "" })}
>
  <form id="{id}-accept" onsubmit={accept}>
    <JoinRoleField bind:value={role} />
  </form>
  {#snippet footer()}
    <Button onclick={() => (acceptOpen = false)}>{m.cancel()}</Button>
    <Button type="submit" form="{id}-accept" variant="primary">{m.request_accept()}</Button>
  {/snippet}
</Dialog>
