<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import type { Snippet } from "svelte";
  import type { ClassValue } from "svelte/elements";
  import { menuContentClass } from "./menu.js";

  interface Props {
    align?: "start" | "center" | "end";
    alignOffset?: number;
    sideOffset?: number;
    children: Snippet;
    class?: ClassValue;
  }

  // The width defaults to min-w-48; a class with its own min-w-* replaces it.
  let {
    align = "start",
    alignOffset = 0,
    sideOffset = 4,
    children,
    class: className = "min-w-48",
  }: Props = $props();
</script>

<!-- The open menu of a DropdownMenu.Root, filled with MenuItems. -->
<DropdownMenu.Portal>
  <DropdownMenu.Content {align} {alignOffset} {sideOffset} class={[menuContentClass, className]}>
    {@render children()}
  </DropdownMenu.Content>
</DropdownMenu.Portal>
