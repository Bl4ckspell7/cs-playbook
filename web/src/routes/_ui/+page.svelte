<script lang="ts">
  import { DropdownMenu, Popover } from "bits-ui";
  import { page } from "$app/state";
  import { m } from "#lib/paraglide/messages.js";
  import { type OverlayChoice, overlayChoices } from "#lib/settings/overlay.js";
  import { overlay } from "#lib/settings/overlay.svelte.js";
  import { type ThemeChoice, themeChoices } from "#lib/settings/theme.js";
  import { theme } from "#lib/settings/theme.svelte.js";
  import Avatar from "#lib/ui/Avatar.svelte";
  import BottomSheet from "#lib/ui/BottomSheet.svelte";
  import type { SheetHeight } from "#lib/ui/bottom-sheet.js";
  import Breadcrumb from "#lib/ui/Breadcrumb.svelte";
  import Button from "#lib/ui/Button.svelte";
  import { type ButtonVariant, buttonVariants } from "#lib/ui/button.js";
  import Checkbox from "#lib/ui/Checkbox.svelte";
  import Chip from "#lib/ui/Chip.svelte";
  import ConfirmDialog from "#lib/ui/ConfirmDialog.svelte";
  import CopyButton from "#lib/ui/CopyButton.svelte";
  import Dialog from "#lib/ui/Dialog.svelte";
  import EmptyState from "#lib/ui/EmptyState.svelte";
  import Flag from "#lib/ui/Flag.svelte";
  import IconButton from "#lib/ui/IconButton.svelte";
  import MenuContent from "#lib/ui/MenuContent.svelte";
  import MenuItem from "#lib/ui/MenuItem.svelte";
  import PopoverContent from "#lib/ui/PopoverContent.svelte";
  import RemovableChip from "#lib/ui/RemovableChip.svelte";
  import Segmented from "#lib/ui/Segmented.svelte";
  import Select from "#lib/ui/Select.svelte";
  import Sheet from "#lib/ui/Sheet.svelte";
  import SideBadge from "#lib/ui/SideBadge.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import StatusBadge from "#lib/ui/StatusBadge.svelte";
  import { statuses } from "#lib/ui/status.js";
  import SubNav from "#lib/ui/SubNav.svelte";
  import Switch from "#lib/ui/Switch.svelte";
  import TextArea from "#lib/ui/TextArea.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import { type PlayerColour, playerColours } from "#lib/ui/player.js";
  import PlayerToken from "#lib/ui/PlayerToken.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { toasts } from "#lib/ui/toast.svelte.js";
  import UtilityChip from "#lib/ui/UtilityChip.svelte";
  import { utilities } from "#lib/ui/utility.js";
  import UtilityTile from "#lib/ui/UtilityTile.svelte";

  // Every component of src/lib/ui in its states, for the e2e tests and for looking at by hand (also
  // in the Steam overlay). Not linked from the app.

  const themeLabels: Record<ThemeChoice, () => string> = {
    system: () => m.theme_system(),
    dark: () => m.theme_dark(),
    light: () => m.theme_light(),
  };
  const overlayLabels: Record<OverlayChoice, () => string> = {
    auto: () => m.overlay_auto(),
    on: () => m.overlay_on(),
    off: () => m.overlay_off(),
  };
  const themeOptions = themeChoices.map((c) => ({ value: c, label: themeLabels[c]() }));
  const overlayOptions = overlayChoices.map((c) => ({ value: c, label: overlayLabels[c]() }));

  const sides = [
    { value: "all", label: "All" },
    { value: "t", label: "T" },
    { value: "ct", label: "CT" },
  ] as const;
  const views = [
    { value: "gallery", label: "Gallery view", icon: "ui/grid" },
    { value: "list", label: "List view", icon: "ui/list" },
    { value: "map", label: "Map view", icon: "ui/map" },
  ] as const;
  const maps = ["Mirage", "Inferno", "Nuke", "Ancient", "Anubis", "Dust2", "Train"];
  const mapOptions = maps.map((name) => ({ value: name.toLowerCase(), label: name }));
  const command = "setpos 1136.00 -32.00 -167.97;setang -42.24 -170.52 0.00";

  let side = $state<(typeof sides)[number]["value"]>("all");
  let view = $state<(typeof views)[number]["value"]>("gallery");
  let map = $state("mirage");
  let destinations = $state(["Window", "Connector"]);
  let hideOutdated = $state(true);
  let some = $state(true);
  let name = $state("Window from T Spawn");
  let bottomSheet = $state(false);
  let sheetHeight = $state<SheetHeight>("peek");

  const tab = $derived(page.url.searchParams.get("tab") ?? "lineups");
  const tabs = $derived(
    [
      { id: "lineups", label: "Lineups", count: "08" },
      { id: "positions", label: "Positions", count: "14" },
      { id: "keywords", label: "Keywords", count: "22" },
    ].map((t) => ({
      href: `/_ui?tab=${t.id}`,
      label: t.label,
      count: t.count,
      current: tab === t.id,
    })),
  );

  const variantNames: Record<ButtonVariant, string> = {
    primary: "Primary",
    outline: "Outline",
    ghost: "Ghost",
    marker: "Marker",
    danger: "Danger",
  };

  const row = "flex flex-wrap items-center gap-2";
</script>

<svelte:head>
  <title>UI kit · cs-playbook</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<h1 class="text-ink text-xl font-semibold">UI kit</h1>
<p class="text-md text-ink-muted mt-2 max-w-[72ch]">
  Every component of <code class="font-mono">src/lib/ui</code> in its states. Switch the theme and overlay
  mode here; the language under Settings.
</p>

<div class="mt-4 flex flex-wrap items-end gap-6">
  <div class="flex flex-col gap-2">
    <span id="ui-theme" class="cp-label">{m.settings_theme()}</span>
    <Segmented
      value={theme.choice}
      options={themeOptions}
      labelledby="ui-theme"
      onValueChange={(c) => theme.set(c)}
    />
  </div>
  <div class="flex flex-col gap-2">
    <span id="ui-overlay" class="cp-label">{m.settings_overlay()}</span>
    <Segmented
      value={overlay.choice}
      options={overlayOptions}
      labelledby="ui-overlay"
      onValueChange={(c) => overlay.set(c)}
    />
  </div>
</div>

{#snippet heading(id: string, text: string)}
  <h2 {id} class="cp-heading mt-10 mb-4">{text}</h2>
{/snippet}

<section aria-labelledby="ui-buttons">
  {@render heading("ui-buttons", "Buttons")}
  <div class="flex flex-col gap-3">
    <div class={row}>
      {#each buttonVariants as variant (variant)}
        <Button {variant}>{variantNames[variant]}</Button>
      {/each}
    </div>
    <div class={row}>
      <Button variant="outline" icon="ui/target">Practise</Button>
      <Button variant="marker" icon="ui/target">Set aim pixel</Button>
      <Button href="/_ui#ui-buttons">A link</Button>
      <Button size="sm">Top bar</Button>
      <Button disabled>Disabled</Button>
      <Button href="/_ui" disabled>Disabled link</Button>
    </div>
    <div class={row}>
      <IconButton icon="ui/search" label="Search" />
      <IconButton icon="ui/filter" label="All filters, 3 active" variant="outline" />
      <IconButton icon="ui/zoomIn" label="Zoom in" variant="outline" />
      <IconButton icon="ui/bell" label="Notifications" disabled />
      <IconButton icon="ui/settings" label="Settings" href="/settings" />
    </div>
    <div class={row}>
      <CopyButton text={command} label="Copy command" variant="primary" />
      <CopyButton text={command} label="Copy" />
      <CopyButton text={command} label="Copy the command" iconOnly />
    </div>
  </div>
</section>

<section aria-labelledby="ui-segmented">
  {@render heading("ui-segmented", "Segmented controls")}
  <div class={row}>
    <Segmented bind:value={side} options={sides} label="Side" />
    <Segmented bind:value={view} options={views} label="View" iconOnly />
    <Segmented value="all" options={sides} label="Side, disabled" disabled />
  </div>
</section>

<section aria-labelledby="ui-chips">
  {@render heading("ui-chips", "Chips")}
  <div class="flex flex-col gap-3">
    <div class={row}>
      {#each maps as name, i (name)}
        <Chip label={name} pressed={i === 0} />
      {/each}
      <Chip label="Disabled" disabled />
    </div>
    <div class={row}>
      {#each statuses as status, i (status)}
        <Chip {status} pressed={i === 0} />
      {/each}
    </div>
    <div class={row}>
      {#each utilities as utility, i (utility)}
        <UtilityChip {utility} pressed={i === 0} />
      {/each}
    </div>
    <div class={row}>
      {#each destinations as destination (destination)}
        <RemovableChip
          label={destination}
          onremove={() => (destinations = destinations.filter((d) => d !== destination))}
        />
      {/each}
      <Chip label="Jungle" />
      <Button variant="ghost" onclick={() => (destinations = ["Window", "Connector"])}>Reset</Button
      >
    </div>
    <div class={row}>
      <Chip label="Veraltete Lineups ausblenden" />
      <Chip label="Lineups · Positionen · Stichwörter" />
    </div>
  </div>
</section>

<section aria-labelledby="ui-tiles">
  {@render heading("ui-tiles", "Utility tiles")}
  <div class="flex flex-col gap-3">
    {#each [undefined, "t", "ct"] as const as tileSide (tileSide ?? "none")}
      <div class={row}>
        {#each utilities as utility (utility)}
          <UtilityTile {utility} side={tileSide} size={28} />
        {/each}
        <span class="cp-label">{tileSide ?? "no side"}</span>
      </div>
    {/each}
    <div class={row}>
      <UtilityTile utility="smoke" side="t" size={18} label="Smoke · Window" />
      <UtilityTile utility="smoke" side="t" size={20} />
      <UtilityTile utility="smoke" side="t" size={24} />
    </div>
  </div>
</section>

<section aria-labelledby="ui-inputs">
  {@render heading("ui-inputs", "Inputs")}
  <div class="grid max-w-xl gap-4">
    <div class={row}>
      <Select bind:value={map} options={mapOptions} label="Map" />
      <Select value="nuke" options={mapOptions} label="Map, disabled" disabled />
    </div>
    <div class="max-w-sm">
      <Switch label="Hide outdated lineups" bind:checked={hideOutdated} />
      <Switch label="Show the bottom sheet" bind:checked={bottomSheet} />
      <Switch label="Disabled" disabled />
    </div>
    <div class="flex flex-col">
      <Checkbox label="Smoke" checked />
      <Checkbox label="Flash" />
      <Checkbox label="All utility" bind:indeterminate={some} />
      <Checkbox label="Disabled" disabled />
    </div>
    <TextField label="Name" bind:value={name} hint="Shown on cards and in search." />
    <TextField
      label="Username"
      value="kesh!"
      error="Use letters, digits, dots, dashes and underscores."
    />
    <TextField label="Disabled" value="Read only here" disabled />
    <PasswordField label="Password" value="correct horse battery" autocomplete="off" />
    <PasswordField
      label="New password"
      value="short"
      error="Use at least 12 characters."
      autocomplete="new-password"
    />
    <TextArea label="Notes" hint="Plain text for now." />
  </div>
</section>

<section aria-labelledby="ui-navigation">
  {@render heading("ui-navigation", "Navigation")}
  <div class="flex flex-col gap-4">
    <Breadcrumb items={[{ label: "Northline", href: "/_ui" }, { label: "Lineups" }]} />
    <SubNav label="Library" items={tabs} />
  </div>
</section>

<section aria-labelledby="ui-menus">
  {@render heading("ui-menus", "Menus and popovers")}
  <div class={row}>
    <DropdownMenu.Root>
      <DropdownMenu.Trigger>
        {#snippet child({ props })}
          <IconButton {...props} icon="ui/dots" label="More actions" variant="outline" />
        {/snippet}
      </DropdownMenu.Trigger>
      <MenuContent>
        <MenuItem icon="ui/pen">Edit</MenuItem>
        <MenuItem icon="ui/copy">Duplicate</MenuItem>
        <MenuItem icon="ui/link" href="/_ui#ui-menus">Open link</MenuItem>
        <MenuItem icon="ui/x" disabled>Unavailable</MenuItem>
        <MenuItem icon="ui/warn" destructive>Delete</MenuItem>
      </MenuContent>
    </DropdownMenu.Root>
    <Popover.Root>
      <Popover.Trigger>
        {#snippet child({ props })}
          <Button {...props} icon="ui/clock">Timing</Button>
        {/snippet}
      </Popover.Trigger>
      <PopoverContent>
        <p class="text-md text-ink">Throw 0:20 after the round starts, when the CT smoke lands.</p>
      </PopoverContent>
    </Popover.Root>
  </div>
</section>

<section aria-labelledby="ui-overlays">
  {@render heading("ui-overlays", "Sheets, dialogs and toasts")}
  <div class={row}>
    <Sheet title="Filters · 3">
      {#snippet trigger(props)}
        <Button {...props} icon="ui/filter">All filters</Button>
      {/snippet}
      {#snippet action()}
        <Button variant="ghost">Reset</Button>
      {/snippet}
      {#snippet footer()}
        <Button variant="primary">Show 2 lineups</Button>
      {/snippet}
      <div class="border-line flex flex-col gap-3 border-b px-4 py-3.5">
        <h3 class="cp-label">Map</h3>
        <div class={row}>
          {#each maps as name, i (name)}
            <Chip label={name} pressed={i === 0} />
          {/each}
        </div>
      </div>
      <div class="border-line flex flex-col gap-3 border-b px-4 py-3.5">
        <h3 class="cp-label">Utility</h3>
        <div class={row}>
          {#each utilities.slice(0, 4) as utility (utility)}
            <UtilityChip {utility} />
          {/each}
        </div>
        <Switch label="Hide outdated lineups" bind:checked={hideOutdated} />
      </div>
    </Sheet>
    <Dialog title="Rename lineup" description="The new name shows everywhere the lineup appears.">
      {#snippet trigger(props)}
        <Button {...props} icon="ui/pen">Rename</Button>
      {/snippet}
      <TextField label="Name" bind:value={name} />
      {#snippet footer()}
        <Button variant="primary">Save</Button>
      {/snippet}
    </Dialog>
    <ConfirmDialog
      title="Delete this lineup?"
      description="It disappears for everyone in Northline. Copies in other spaces stay."
      confirmLabel="Delete"
      destructive
      onconfirm={() => toasts.show("Lineup deleted")}
    >
      {#snippet trigger(props)}
        <Button {...props} variant="danger">Delete lineup</Button>
      {/snippet}
    </ConfirmDialog>
    <Button onclick={() => toasts.show("Lineup saved")}>Show a toast</Button>
  </div>
</section>

<section aria-labelledby="ui-badges">
  {@render heading("ui-badges", "Badges and flags")}
  <div class="flex flex-col gap-3">
    <div class={row}>
      <SideBadge side="t" />
      <SideBadge side="ct" />
      <SideBadge side="t" big />
      <SideBadge side="ct" big />
    </div>
    <div class={row}>
      {#each statuses as status (status)}
        <StatusBadge {status} />
      {/each}
    </div>
    <div class={row}>
      <Flag kind="outdated" />
      <Flag kind="copy" from="mira" />
      <Flag kind="featured" />
    </div>
  </div>
</section>

<section aria-labelledby="ui-avatars">
  {@render heading("ui-avatars", "Avatars")}
  <div class={row}>
    <Avatar name="Northline" size={22} tone="inverse" label="Northline" />
    <Avatar name="Northline" size={26} tone="inverse" label="Northline" />
    <Avatar name="kesh" size={32} label="kesh" />
    <Avatar name="Ärger" size={32} label="Ärger" />
    <Avatar name="" size={32} label="No name" />
  </div>
</section>

<section aria-labelledby="ui-players">
  {@render heading("ui-players", "Player tokens")}
  <div class={row}>
    {#each Object.keys(playerColours) as PlayerColour[] as colour, i (colour)}
      <PlayerToken number={i + 1} {colour} size={32} />
    {/each}
    <PlayerToken number={1} colour="blue" size={28} />
    <PlayerToken number={1} colour="blue" size={24} label="Place 1" />
  </div>
</section>

<section aria-labelledby="ui-states">
  {@render heading("ui-states", "Empty and loading")}
  <div class="grid gap-4 md:grid-cols-2">
    <EmptyState
      label="No lineups match these filters"
      text="Turn off a filter or reset them all to see more lineups."
      level={3}
    >
      {#snippet action()}
        <Button>Reset filters</Button>
      {/snippet}
    </EmptyState>
    <div aria-busy="true" class="flex flex-col gap-2">
      <span class="sr-only">Loading</span>
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-4 w-3/4" />
      <Skeleton class="h-4 w-1/2" />
    </div>
  </div>
</section>

{#if bottomSheet}
  <BottomSheet title="8 lineups in view · 1 selected" bind:height={sheetHeight}>
    <ul class="divide-line divide-y">
      {#each ["Jungle from T Ramp", "Window from T Spawn", "Top Mid to Connector", "Stairs from Palace", "CT Spawn from T Ramp"] as lineup (lineup)}
        <li class="text-md text-ink flex min-h-13 items-center gap-3 px-4">
          <UtilityTile utility="smoke" side="t" size={20} />{lineup}
        </li>
      {/each}
    </ul>
  </BottomSheet>
{/if}
