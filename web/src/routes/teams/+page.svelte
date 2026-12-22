<script lang="ts">
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { teamHref } from "#lib/features/spaces/current.js";
  import { memberCount, roleName } from "#lib/features/spaces/labels.js";
  import { useSpaces } from "#lib/features/spaces/spaces.svelte.js";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";

  const spaces = useSpaces();
</script>

<svelte:head>
  <title>{m.teams_title()} · cs-playbook</title>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-3">
  <h1 class="text-ink text-xl font-semibold">{m.teams_title()}</h1>
  {#if spaces.teams.length > 0}
    <Button href="/teams/new" variant="primary" icon="ui/plus">{m.teams_create()}</Button>
  {/if}
</div>
<p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.teams_intro()}</p>

<div class="mt-6 max-w-xl">
  {#if spaces.pending}
    <div aria-busy="true" class="flex flex-col gap-2">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-13 w-full" />
      <Skeleton class="h-13 w-full" />
    </div>
  {:else if !spaces.account}
    <EmptyState label={m.teams_signed_out_label()} text={m.teams_signed_out_text()}>
      {#snippet action()}
        <Button href={signInHref(page.url)} variant="primary">{m.sign_in()}</Button>
      {/snippet}
    </EmptyState>
  {:else if spaces.failed}
    <Notice>{m.teams_failed()}</Notice>
  {:else if spaces.teams.length === 0}
    <EmptyState label={m.teams_empty_label()} text={m.teams_empty_text()}>
      {#snippet action()}
        <Button href="/teams/new" variant="primary" icon="ui/plus">{m.teams_create()}</Button>
      {/snippet}
    </EmptyState>
  {:else}
    <ul class="divide-line border-line divide-y border-y">
      {#each spaces.teams as team (team.id)}
        <li>
          <a
            href={teamHref(team.slug)}
            class="hover:bg-raised flex min-h-13 items-center gap-3 py-2"
          >
            <Avatar name={team.name} tone="inverse" />
            <span class="min-w-0 flex-1">
              <span class="text-md text-ink block font-medium break-words">{team.name}</span>
              <span class="cp-label block"
                >{[team.tag, roleName(team.role), memberCount(team.members)]
                  .filter(Boolean)
                  .join(" · ")}</span
              >
            </span>
            <Icon name="ui/chevR" size={16} class="text-ink-muted" />
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</div>
