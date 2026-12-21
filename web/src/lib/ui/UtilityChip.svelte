<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { Toggle } from "bits-ui";
  import { theme } from "#lib/settings/theme.svelte.js";
  import { chipClass } from "./chip.js";
  import { type Side, type Utility, utilityLabels } from "./utility.js";
  import UtilityTile from "./UtilityTile.svelte";

  interface Props {
    utility: Utility;
    side?: Side;
    pressed?: boolean;
    disabled?: boolean;
    onPressedChange?: (pressed: boolean) => void;
    class?: ClassValue;
  }

  let {
    utility,
    side,
    pressed = $bindable(false),
    disabled,
    onPressedChange,
    class: className,
  }: Props = $props();

  // Handoff 05: on an `inverse` chip the tile takes the other theme's colours, so it keeps its
  // contrast against the chip.
  const other = $derived(theme.resolved === "dark" ? "light" : "dark");
</script>

<Toggle.Root
  bind:pressed
  {disabled}
  {onPressedChange}
  class={[chipClass, "text-ink roomy:pl-2 pr-3 pl-1.5 text-sm font-medium", className]}
>
  <span data-theme={pressed ? other : undefined} class="inline-flex">
    <UtilityTile {utility} {side} />
  </span>
  {utilityLabels[utility]}
</Toggle.Root>
