<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import { page } from "$app/state";
  import markOnDark from "#lib/brand/cs-playbook-mark-16-on-dark.svg";
  import markOnLight from "#lib/brand/cs-playbook-mark-16-on-light.svg";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import AccountArea from "./AccountArea.svelte";
  import { sectionLabel } from "./labels.js";
  import { desktopSections, sectionOf } from "./nav.js";

  const current = $derived(sectionOf(page.url.pathname, desktopSections));
  const label = $derived(current ? sectionLabel(current.id) : m.nav_home());
</script>

<!-- Overlay mode (handoff 03): one compact row. It has no nav row, so the section label is the
     menu that switches sections. Every target is 44 px. -->
<header class="border-line bg-surface flex h-11 items-center gap-1 border-b px-1">
  <a href="/" aria-label={m.home_link()} class="flex size-11 shrink-0 items-center justify-center">
    <img src={markOnDark} alt="" class="hidden size-4 dark:block" />
    <img src={markOnLight} alt="" class="size-4 dark:hidden" />
  </a>

  <DropdownMenu.Root>
    <DropdownMenu.Trigger
      aria-label={`${m.nav_sections()}: ${label}`}
      class="tracking-label text-ink flex h-11 min-w-0 items-center gap-1 px-3 font-mono text-xs font-semibold uppercase"
    >
      <span class="truncate">{label}</span><Icon name="ui/chev" size={16} />
    </DropdownMenu.Trigger>
    <DropdownMenu.Portal>
      <DropdownMenu.Content
        align="start"
        sideOffset={2}
        class="border-line-strong bg-raised shadow-pop z-50 min-w-56 border p-1"
      >
        {#each desktopSections as s (s.id)}
          <DropdownMenu.Item>
            {#snippet child({ props })}
              <a
                {...props}
                href={s.href}
                aria-current={current?.id === s.id ? "page" : undefined}
                class="tracking-label text-ink data-highlighted:bg-surface flex h-11 items-center gap-3 px-3 font-mono text-xs uppercase outline-none"
              >
                <Icon name={s.icon} size={20} />{sectionLabel(s.id)}
              </a>
            {/snippet}
          </DropdownMenu.Item>
        {/each}
      </DropdownMenu.Content>
    </DropdownMenu.Portal>
  </DropdownMenu.Root>

  <div class="flex-1"></div>
  <AccountArea compact />
</header>
