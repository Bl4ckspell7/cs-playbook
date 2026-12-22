<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import { page } from "$app/state";
  import lockupOnDark from "#lib/brand/cs-playbook-lockup-on-dark.svg";
  import lockupOnLight from "#lib/brand/cs-playbook-lockup-on-light.svg";
  import Icon from "#lib/icons/Icon.svelte";
  import { teamSectionHref } from "#lib/features/spaces/current.js";
  import { useSpaces } from "#lib/features/spaces/spaces.svelte.js";
  import SpaceSwitcher from "#lib/features/spaces/SpaceSwitcher.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import MenuContent from "#lib/ui/MenuContent.svelte";
  import MenuItem from "#lib/ui/MenuItem.svelte";
  import AccountArea from "./AccountArea.svelte";
  import { sectionLabel } from "./labels.js";
  import { desktopSections, type Section, sectionOf } from "./nav.js";
  import { visibleCount } from "./overflow.js";

  const item = "flex h-14 shrink-0 items-center px-2.5 font-mono text-xs uppercase tracking-label";

  const current = $derived(sectionOf(page.url.pathname, desktopSections));

  const spaces = useSpaces();
  const hrefOf = (s: Section): string =>
    s.id === "team" ? teamSectionHref(spaces.current) : s.href;

  // Measured from an invisible row at the current weight and language, so German labels and a late
  // font load move items into "More" instead of cutting them short.
  let navWidth = $state(0);
  let itemWidths = $state<number[]>([]);
  let moreWidth = $state(0);
  const visible = $derived(
    itemWidths.length === desktopSections.length
      ? visibleCount(itemWidths, navWidth, moreWidth)
      : desktopSections.length,
  );
  const shown = $derived(desktopSections.slice(0, visible));
  const overflow = $derived(desktopSections.slice(visible));
</script>

<header class="border-line bg-surface flex h-14 items-center gap-4 border-b px-4">
  <a href="/" aria-label={m.home_link()} class="flex shrink-0 items-center">
    <img src={lockupOnDark} alt="" class="hidden h-[30px] w-auto dark:block" />
    <img src={lockupOnLight} alt="" class="h-[30px] w-auto dark:hidden" />
  </a>
  <SpaceSwitcher variant="desktop" />

  <nav
    aria-label={m.nav_main()}
    class="relative flex h-full min-w-0 flex-1"
    bind:clientWidth={navWidth}
  >
    <div
      aria-hidden="true"
      inert
      class="pointer-events-none invisible absolute flex h-0 overflow-hidden"
    >
      {#each desktopSections as s, i (s.id)}
        <span class={[item, "font-semibold"]} bind:clientWidth={itemWidths[i]}
          >{sectionLabel(s.id)}</span
        >
      {/each}
      <span class={[item, "gap-1"]} bind:clientWidth={moreWidth}
        >{m.nav_more()}<Icon name="ui/chev" size={16} /></span
      >
    </div>

    <ul class="flex h-full">
      {#each shown as s (s.id)}
        <li>
          <a
            href={hrefOf(s)}
            aria-current={current?.id === s.id ? "page" : undefined}
            class={[
              item,
              current?.id === s.id
                ? "text-ink font-semibold shadow-[inset_0_-2px_0_var(--color-ink)]"
                : "text-ink-muted hover:text-ink",
            ]}
          >
            {sectionLabel(s.id)}
          </a>
        </li>
      {/each}
    </ul>

    {#if overflow.length > 0}
      <DropdownMenu.Root>
        <DropdownMenu.Trigger
          class={[
            item,
            "gap-1",
            overflow.some((s) => s.id === current?.id)
              ? "text-ink font-semibold shadow-[inset_0_-2px_0_var(--color-ink)]"
              : "text-ink-muted hover:text-ink",
          ]}
        >
          {m.nav_more()}<Icon name="ui/chev" size={16} />
        </DropdownMenu.Trigger>
        <MenuContent align="end">
          {#each overflow as s (s.id)}
            <MenuItem href={hrefOf(s)} current={current?.id === s.id} mono>
              {sectionLabel(s.id)}
            </MenuItem>
          {/each}
        </MenuContent>
      </DropdownMenu.Root>
    {/if}
  </nav>

  <AccountArea />
</header>
