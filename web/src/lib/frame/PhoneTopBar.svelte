<script lang="ts">
  import { page } from "$app/state";
  import markOnDark from "#lib/brand/cs-playbook-mark-24-on-dark.svg";
  import markOnLight from "#lib/brand/cs-playbook-mark-24-on-light.svg";
  import { meQuery } from "#lib/api/queries.js";
  import SpaceSwitcher from "#lib/features/spaces/SpaceSwitcher.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import AccountArea from "./AccountArea.svelte";
  import { sectionLabel } from "./labels.js";
  import { phoneTitles, sectionOf } from "./nav.js";

  const current = $derived(sectionOf(page.url.pathname, phoneTitles));
  const me = meQuery();
</script>

<header class="border-line bg-surface flex items-center justify-between gap-2 border-b px-3 py-2">
  <!-- Handoff 03: the space switcher sits here; signed out there is nothing to switch. -->
  {#if me.data === null || me.isError}
    <a
      href="/"
      aria-label={m.home_link()}
      class="flex size-11 shrink-0 items-center justify-center"
    >
      <img src={markOnDark} alt="" class="hidden size-6 dark:block" />
      <img src={markOnLight} alt="" class="size-6 dark:hidden" />
    </a>
  {:else}
    <SpaceSwitcher variant="phone" />
  {/if}
  <p class="tracking-label text-ink min-w-0 truncate font-mono text-sm font-semibold uppercase">
    {current ? sectionLabel(current.id) : m.nav_home()}
  </p>
  <AccountArea compact />
</header>
