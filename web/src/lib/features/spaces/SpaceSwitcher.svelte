<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { sectionOf, sections } from "#lib/frame/nav.js";
  import type { FrameVariant } from "#lib/frame/variant.js";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import { menuItemClass } from "#lib/ui/menu.js";
  import MenuContent from "#lib/ui/MenuContent.svelte";
  import MenuItem from "#lib/ui/MenuItem.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import { teamSectionHref } from "./current.js";
  import { memberCount } from "./labels.js";
  import { lastSpace, useSpaces } from "./spaces.svelte.js";

  let { variant }: { variant: FrameVariant } = $props();

  const personal = "personal";

  const spaces = useSpaces();
  const name = $derived(spaces.current?.name ?? spaces.account?.displayName ?? "");
  const value = $derived(spaces.current?.id ?? personal);
  let open = $state(false);

  // A team's page makes that team the current one, also for the pages after it.
  $effect(() => {
    if (spaces.current && spaces.current.slug === page.params["team"]) {
      lastSpace.use(spaces.current.id);
    }
  });

  // Switching stays in the section: a team's pages change with the space, the others keep their
  // address.
  function select(next: string): void {
    const team = spaces.teams.find((t) => t.id === next);
    lastSpace.use(team?.id ?? null);
    if (sectionOf(page.url.pathname, [sections.team])) {
      void goto(teamSectionHref(team));
    }
  }

  const look: Record<FrameVariant, string> = {
    desktop: "h-9 max-w-60 gap-2 border border-line-control px-1.5",
    phone: "h-11 gap-2 border border-line-control px-2",
    overlay: "h-11 max-w-60 gap-2 px-2",
  };
  const avatarSize: Record<FrameVariant, 22 | 26> = { desktop: 22, phone: 26, overlay: 22 };
</script>

{#snippet row(label: string, meta: string, checked: boolean)}
  <!-- With the item's own 4 px above and below, 52 px. -->
  <span class="flex min-h-11 min-w-0 flex-1 items-center gap-3">
    <Avatar name={label} tone="inverse" />
    <span class="min-w-0 flex-1">
      <span class="text-md text-ink block truncate font-medium">{label}</span>
      <span class="cp-label block">{meta}</span>
    </span>
    {#if checked}
      <Icon name="ui/check" size={16} class="text-ink" />
    {/if}
  </span>
{/snippet}

{#if spaces.pending}
  <Skeleton class={variant === "desktop" ? "h-9 w-32" : "h-9 w-16"} />
{:else if spaces.account}
  <DropdownMenu.Root bind:open>
    <DropdownMenu.Trigger
      class={[
        "text-ink hover:bg-raised ease-standard inline-flex shrink-0 items-center rounded-xs text-base font-semibold transition-colors duration-120",
        look[variant],
      ]}
    >
      <Avatar {name} size={avatarSize[variant]} tone="inverse" />
      <!-- Named by its text, not an aria-label: the name on the button is part of it. -->
      <span class="sr-only">{m.space_switch()}&nbsp;</span>
      <span class={variant === "phone" ? "sr-only" : "truncate"}>{name}</span>
      <Icon name="ui/chev" size={16} />
    </DropdownMenu.Trigger>
    <!-- Handoff 03: 316 px wide; on phones 8 px from the left edge, right under the top bar. -->
    <MenuContent
      align={variant === "overlay" ? "end" : "start"}
      alignOffset={variant === "phone" ? -4 : 0}
      sideOffset={variant === "phone" ? 9 : 4}
      class="max-h-(--bits-dropdown-menu-content-available-height) w-[316px] max-w-[calc(100vw-1rem)] overflow-y-auto"
    >
      <DropdownMenu.RadioGroup {value} onValueChange={select} aria-label={m.space_list()}>
        <DropdownMenu.RadioItem
          value={personal}
          class={[menuItemClass, "data-[state=checked]:bg-raised"]}
        >
          {@render row(spaces.account.displayName, m.space_personal(), value === personal)}
        </DropdownMenu.RadioItem>
        {#each spaces.teams as team (team.id)}
          <DropdownMenu.RadioItem
            value={team.id}
            class={[menuItemClass, "data-[state=checked]:bg-raised"]}
          >
            {@render row(
              team.name,
              m.space_team({ members: memberCount(team.members) }),
              value === team.id,
            )}
          </DropdownMenu.RadioItem>
        {/each}
      </DropdownMenu.RadioGroup>
      <DropdownMenu.Separator class="bg-line mx-3 my-1 h-px" />
      <MenuItem href="/teams/new">
        <span class="flex min-h-11 items-center gap-3">
          <span class="border-line-control grid size-8 place-items-center border">
            <Icon name="ui/plus" size={16} />
          </span>
          <span class="text-md font-medium">{m.teams_create_or_join()}</span>
        </span>
      </MenuItem>
    </MenuContent>
  </DropdownMenu.Root>
  {#if variant === "phone" && open}
    <!-- Handoff 03: the page under the top bar darkens, the tab bar (z-40) with it. -->
    <div class="fixed inset-x-0 top-[61px] bottom-0 z-45 bg-black/45" aria-hidden="true"></div>
  {/if}
{/if}
