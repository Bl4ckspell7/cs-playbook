<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { initial } from "./avatar.js";

  interface Props {
    name: string;
    // 22 in the desktop switcher, 26 on phones, 32 for accounts and menus (handoff 03).
    size?: 22 | 26 | 32;
    // `inverse` for spaces, `raised` for people.
    tone?: "raised" | "inverse";
    // Names the avatar for screen readers; leave it out when the name is written next to it.
    label?: string;
    class?: ClassValue;
  }

  let { name, size = 32, tone = "raised", label, class: className }: Props = $props();

  const sizeClass = {
    22: "size-[22px] text-xs",
    26: "size-[26px] text-sm",
    32: "size-8 text-base",
  };
</script>

<!-- Handoff 05: square, mono initial. Pictures come from M3 (copied, never hotlinked). -->
<span
  role={label ? "img" : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : "true"}
  class={[
    "inline-grid shrink-0 place-items-center font-mono font-semibold",
    sizeClass[size],
    tone === "inverse" ? "bg-inverse text-on-inverse" : "bg-raised text-ink",
    className,
  ]}
>
  {initial(name)}
</span>
