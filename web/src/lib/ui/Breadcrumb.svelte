<script lang="ts">
  import { m } from "#lib/paraglide/messages.js";

  interface Item {
    label: string;
    // Every item but the last, which is the current page.
    href?: string;
  }

  let { items }: { items: readonly Item[] } = $props();
</script>

<!-- Handoff 05: mono 11, "/" between items, the last one is not a link. -->
<nav aria-label={m.breadcrumb()}>
  <ol
    class="tracking-label text-ink-muted text-2xs flex flex-wrap items-center gap-1.5 font-mono uppercase"
  >
    {#each items as item, i (i)}
      <li class="flex items-center gap-1.5">
        {#if i > 0}
          <span aria-hidden="true">/</span>
        {/if}
        {#if i === items.length - 1 || item.href === undefined}
          <span aria-current={i === items.length - 1 ? "page" : undefined}>{item.label}</span>
        {:else}
          <a href={item.href} class="hover:text-ink underline-offset-2 hover:underline"
            >{item.label}</a
          >
        {/if}
      </li>
    {/each}
  </ol>
</nav>
