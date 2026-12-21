<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import Icon from "#lib/icons/Icon.svelte";
  import { type Side, type Utility, utilityFill } from "./utility.js";

  interface Props {
    utility: Utility;
    // The thrower's side, drawn as the edge. Without one (filters, legends) the tile has no edge.
    side?: Side;
    // Pixels: 18–28 in the UI (handoff 05).
    size?: number;
    // Names the tile for screen readers, e.g. "Smoke · Window". Without it the tile is decorative.
    label?: string;
    class?: ClassValue;
  }

  let { utility, side, size = 18, label, class: className }: Props = $props();
</script>

<!-- Handoff 06: a rounded square (corner = size × 0.25) in the utility colour, the pictogram at
     size × 0.68 in the glyph colour. -->
<span
  role={label ? "img" : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : "true"}
  class={[
    "text-util-glyph inline-grid shrink-0 place-items-center",
    utilityFill[utility],
    side && "border-2",
    side === "t" && "border-side-t",
    side === "ct" && "border-side-ct",
    className,
  ]}
  style:width="{size}px"
  style:height="{size}px"
  style:border-radius="{size * 0.25}px"
>
  <Icon name="utility/{utility}" size={size * 0.68} />
</span>
