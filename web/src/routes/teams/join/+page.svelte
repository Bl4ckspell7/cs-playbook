<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { ApiError } from "#lib/api/client.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { joinTeam, queryKeys, storeTeam, teamInviteQuery } from "#lib/features/spaces/api.js";
  import { teamHref } from "#lib/features/spaces/current.js";
  import { refusalCode } from "#lib/features/spaces/errors.js";
  import { roleName } from "#lib/features/spaces/labels.js";
  import { useSpaces } from "#lib/features/spaces/spaces.svelte.js";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Button from "#lib/ui/Button.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";

  // In the fragment, which no server or Referer sees. It stays in the address bar: signing in
  // leads back here with it.
  const code = $derived(page.url.hash.slice(1));
  const invite = teamInviteQuery(() => code);
  const spaces = useSpaces();
  const queryClient = useQueryClient();

  // Someone who is in the team has nothing to do here.
  const mine = $derived(spaces.teams.find((t) => t.id === invite.data?.team.id));
  $effect(() => {
    if (mine) {
      void goto(teamHref(mine.slug), { replace: true });
    }
  });

  const validUntil = $derived(
    invite.data?.expiresAt
      ? new Intl.DateTimeFormat(getLocale(), { dateStyle: "medium", timeStyle: "short" }).format(
          new Date(invite.data.expiresAt),
        )
      : undefined,
  );
  const title = $derived(
    invite.data ? m.team_join_title({ name: invite.data.team.name }) : m.join_invalid_title(),
  );

  let error = $state<string>();
  let joining = $state(false);

  async function join(): Promise<void> {
    joining = true;
    error = undefined;
    try {
      const team = await joinTeam(code);
      await storeTeam(queryClient, team);
      await goto(teamHref(team.slug), { replace: true });
    } catch (reason) {
      if (reason instanceof ApiError && reason.status === 410) {
        // It ran out while the page was open.
        queryClient.setQueryData(queryKeys.invite(code), null);
      } else {
        error = refusalCode(reason) === "removed" ? m.team_join_removed() : m.team_join_failed();
      }
    } finally {
      joining = false;
    }
  }
</script>

<svelte:head>
  <title>{title} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if invite.isPending || spaces.pending || mine}
    <div aria-busy="true" class="flex flex-col gap-3">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-8 w-2/3" />
      <Skeleton class="h-11 w-full" />
    </div>
  {:else if invite.isError}
    <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
    <Notice>{m.about_unavailable()}</Notice>
  {:else if invite.data}
    <div>
      <h1 class="text-ink text-xl font-semibold break-words">{title}</h1>
      <p class="text-md text-ink-muted mt-1">
        {m.team_join_role({ role: roleName(invite.data.role) })}
        {#if validUntil}
          {m.join_valid_until({ date: validUntil })}
        {/if}
      </p>
    </div>
    {#if invite.data.team.public}
      <p class="text-md text-ink">{m.team_join_public()}</p>
    {/if}
    {#if spaces.account}
      {#if error}
        <Notice>{error}</Notice>
      {/if}
      <Button variant="primary" class="w-full" disabled={joining} onclick={join}>
        {m.team_join()}
      </Button>
    {:else}
      <div class="flex flex-col gap-3">
        <p class="text-md text-ink">{m.team_join_sign_in()}</p>
        <Button href={signInHref(page.url)} variant="primary" class="w-full">{m.sign_in()}</Button>
      </div>
      <p class="text-ink-muted text-sm">{m.team_join_no_account()}</p>
    {/if}
  {:else}
    <div>
      <h1 class="text-ink text-xl font-semibold">{title}</h1>
      <p class="text-md text-ink-muted mt-1">{m.team_join_invalid_body()}</p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {/if}
</div>
