<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";

  interface Props {
    label: string;
    onremove: () => void;
    class?: ClassValue;
  }

  let { label, onremove, class: className }: Props = $props();
</script>

<!-- A chosen value (handoff 04, DESTINATION). The X is drawn at 14 px, but its target spans the
     chip's height and at least 32 px of width (WCAG 2.5.8). -->
<span
  class={[
    "bg-inverse text-on-inverse roomy:h-11 inline-flex h-9 shrink-0 items-center rounded-xs pl-3 text-sm font-medium whitespace-nowrap",
    className,
  ]}
>
  {label}
  <button
    type="button"
    onclick={onremove}
    aria-label={m.remove_item({ label })}
    class="hover:bg-on-inverse/15 inline-flex h-full min-w-8 items-center justify-center rounded-xs transition-colors duration-120"
  >
    <Icon name="ui/x" size={14} />
  </button>
</span>
