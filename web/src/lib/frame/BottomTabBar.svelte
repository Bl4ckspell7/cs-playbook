<script lang="ts">
  import { page } from "$app/state";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { sectionLabel } from "./labels.js";
  import { phoneSections, sectionOf } from "./nav.js";

  const current = $derived(sectionOf(page.url.pathname, phoneSections));
</script>

<nav
  aria-label={m.nav_main()}
  class="border-line bg-surface fixed inset-x-0 bottom-0 z-40 border-t pb-[env(safe-area-inset-bottom)]"
>
  <ul class="grid h-16 grid-cols-5">
    {#each phoneSections as s (s.id)}
      <li class="min-w-0">
        <a
          href={s.href}
          aria-current={current?.id === s.id ? "page" : undefined}
          class={[
            "text-2xs tracking-segmented flex h-full flex-col items-center justify-center gap-1 font-mono uppercase",
            current?.id === s.id
              ? "text-ink font-semibold shadow-[inset_0_2px_0_var(--color-ink)]"
              : "text-ink-muted hover:text-ink",
          ]}
        >
          <Icon name={s.icon} size={22} />
          {sectionLabel(s.id)}
        </a>
      </li>
    {/each}
  </ul>
</nav>
