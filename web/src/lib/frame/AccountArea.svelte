<script lang="ts">
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import Button from "#lib/ui/Button.svelte";
  import { iconButtonClass } from "#lib/ui/button.js";
  import IconButton from "#lib/ui/IconButton.svelte";

  // Compact: phone and overlay, where "Sign in" is an icon.
  let { compact = false }: { compact?: boolean } = $props();

  const me = meQuery();
  const signIn = $derived(signInHref(page.url));
</script>

<div class="flex shrink-0 items-center gap-2">
  {#if me.data}
    <a
      href="/settings"
      aria-label={`${m.settings()}, ${me.data.displayName}`}
      class={iconButtonClass("ghost")}
    >
      <Avatar name={me.data.displayName} />
    </a>
  {:else}
    <IconButton href="/settings" icon="ui/settings" label={m.settings()} />
    {#if compact}
      <IconButton href={signIn} icon="ui/user" label={m.sign_in()} />
    {:else}
      <Button href={signIn} size="sm">{m.sign_in()}</Button>
    {/if}
  {/if}
</div>
