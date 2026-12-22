<script lang="ts">
  interface Item {
    href: string;
    label: string;
    // Shown in mono after the label, e.g. 08.
    count?: string;
    current?: boolean;
  }

  interface Props {
    // What the tabs switch between, e.g. "Library".
    label: string;
    items: readonly Item[];
  }

  let { label, items }: Props = $props();

  let nav = $state<HTMLElement>();
  const current = $derived(items.find((item) => item.current)?.href);

  // Where the tabs don't fit, the current one scrolls into view. Not with scrollIntoView, which
  // could move the page as well.
  $effect(() => {
    const tab = current && nav?.querySelector("[aria-current]");
    if (nav && tab) {
      const [outer, inner] = [nav.getBoundingClientRect(), tab.getBoundingClientRect()];
      nav.scrollLeft +=
        Math.max(0, inner.right - outer.right) - Math.max(0, outer.left - inner.left);
    }
  });
</script>

<!-- Handoff 03 and 05: sub-tabs that change the URL are links. Plex 14, 40 px, 20 px apart; the
     current one is 600 with a 2 px underline. They scroll sideways rather than wrap. -->
<nav bind:this={nav} aria-label={label} class="border-line overflow-x-auto border-b">
  <ul class="flex gap-5">
    {#each items as item (item.href)}
      <li>
        <a
          href={item.href}
          aria-current={item.current ? "page" : undefined}
          class={[
            "flex h-10 items-center gap-1.5 text-base whitespace-nowrap",
            item.current
              ? "text-ink font-semibold shadow-[inset_0_-2px_0_var(--color-ink)]"
              : "text-ink-muted hover:text-ink",
          ]}
        >
          {item.label}
          {#if item.count !== undefined}
            <span class="text-2xs font-mono font-normal">{item.count}</span>
          {/if}
        </a>
      </li>
    {/each}
  </ul>
</nav>
