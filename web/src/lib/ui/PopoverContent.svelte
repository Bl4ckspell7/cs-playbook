<script lang="ts">
  import { Popover } from "bits-ui";
  import type { Snippet } from "svelte";
  import type { ClassValue } from "svelte/elements";
  import { popClass } from "./menu.js";

  interface Props {
    align?: "start" | "center" | "end";
    sideOffset?: number;
    children: Snippet;
    class?: ClassValue;
  }

  let { align = "start", sideOffset = 4, children, class: className }: Props = $props();
</script>

<!-- The open panel of a Popover.Root: like a menu, but for any content. -->
<Popover.Portal>
  <Popover.Content
    {align}
    {sideOffset}
    class={[popClass, "w-72 max-w-[calc(100vw-2rem)] p-4", className]}
  >
    {@render children()}
  </Popover.Content>
</Popover.Portal>
