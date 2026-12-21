<script lang="ts">
  import type { Side } from "./utility.js";

  interface Props {
    side: Side;
    // 24 px instead of 20 (handoff 05).
    big?: boolean;
  }

  let { side, big = false }: Props = $props();
</script>

<!-- Handoff 02: shape and text carry the side, not only the colour. T is a filled notched tag,
     CT an outlined pill. -->
<span
  class={[
    side === "t" ? "cp-side-t" : "cp-side-ct",
    big && "h-6 text-xs",
    big && side === "ct" && "rounded-xl",
  ]}
>
  {side === "t" ? "T" : "CT"}
</span>
