<script lang="ts">
  import { page } from "$app/state";
  import { meQuery } from "#lib/api/queries.js";
  import { inviteQuery } from "#lib/features/identity/api.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import SignInMethods from "#lib/features/identity/SignInMethods.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { getLocale } from "#lib/paraglide/runtime.js";
  import Button from "#lib/ui/Button.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";

  // In the fragment, which no server or Referer sees.
  const code = $derived(page.url.hash.slice(1));
  const invite = inviteQuery(() => code);
  const me = meQuery();

  const validUntil = $derived(
    invite.data
      ? new Intl.DateTimeFormat(getLocale(), { dateStyle: "medium", timeStyle: "short" }).format(
          new Date(invite.data.expiresAt),
        )
      : "",
  );
  const title = $derived(
    me.data ? m.join_signed_in() : invite.data ? m.join_title() : m.join_invalid_title(),
  );
</script>

<svelte:head>
  <title>{title} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if invite.isPending || me.isPending}
    <div aria-busy="true" class="flex flex-col gap-3">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-8 w-2/3" />
      <Skeleton class="h-11 w-full" />
    </div>
  {:else if me.data}
    <div>
      <h1 class="text-ink text-xl font-semibold">{title}</h1>
      <p class="text-md text-ink-muted mt-1">
        {m.join_signed_in_body({ username: me.data.username })}
      </p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {:else if invite.data}
    <div>
      <h1 class="text-ink text-xl font-semibold">{title}</h1>
      <p class="text-md text-ink-muted mt-1">{m.join_body()}</p>
      <p class="text-ink-muted mt-1 text-sm">{m.join_valid_until({ date: validUntil })}</p>
    </div>
    {#if invite.data.grantsAdmin}
      <Notice tone="info">{m.join_admin()}</Notice>
    {/if}
    <SignInMethods returnTo="/" invite={code} />
  {:else if invite.isError}
    <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
    <Notice>{m.about_unavailable()}</Notice>
  {:else}
    <div>
      <h1 class="text-ink text-xl font-semibold">{title}</h1>
      <p class="text-md text-ink-muted mt-1">{m.join_invalid_body()}</p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {/if}
</div>
