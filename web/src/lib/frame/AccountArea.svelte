<script lang="ts">
  import { page } from "$app/state";
  import { signInHref } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";

  // Compact: phone and overlay, where every target is 44 px.
  let { compact = false }: { compact?: boolean } = $props();

  const me = meQuery();
  const signIn = $derived(signInHref(page.url));
  const square = $derived(compact ? "size-11" : "size-9");
</script>

<div class="flex shrink-0 items-center gap-2">
  {#if me.data}
    <a
      href="/settings"
      aria-label={`${m.settings()}, ${me.data.displayName}`}
      class={[
        square,
        "bg-raised text-ink flex items-center justify-center font-mono text-sm font-semibold",
      ]}
    >
      {me.data.displayName.slice(0, 2).toUpperCase()}
    </a>
  {:else}
    <a
      href="/settings"
      aria-label={m.settings()}
      class={[square, "text-ink-muted hover:text-ink flex items-center justify-center"]}
    >
      <Icon name="ui/settings" size={20} />
    </a>
    {#if compact}
      <a
        href={signIn}
        aria-label={m.sign_in()}
        class="text-ink-muted hover:text-ink flex size-11 items-center justify-center"
      >
        <Icon name="ui/user" size={20} />
      </a>
    {:else}
      <a
        href={signIn}
        class="border-line-control text-ink hover:bg-raised flex h-9 items-center border px-3 text-base font-semibold"
      >
        {m.sign_in()}
      </a>
    {/if}
  {/if}
</div>
