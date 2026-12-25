<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { type PlayerColour, playerColours } from "./player.js";

  interface Props {
    number: number;
    colour: PlayerColour;
    size?: 24 | 28 | 32;
    // Names the token for screen readers; without it they read the number.
    label?: string;
    class?: ClassValue;
  }

  let { number, colour, size = 28, label, class: className }: Props = $props();

  // The number is 0.47 of the size, as on the board.
  const sizeClass = {
    24: "size-6 text-2xs",
    28: "size-7 text-sm",
    32: "size-8 text-md",
  };
</script>

<!-- Handoff 05: a player on the roster, round and with the number only. People are square avatars. -->
<span
  role={label ? "img" : undefined}
  aria-label={label}
  class={[
    "inline-grid shrink-0 place-items-center rounded-full font-mono font-semibold",
    sizeClass[size],
    playerColours[colour],
    className,
  ]}
>
  {number}
</span>
