<script lang="ts">
  import type { ClassValue } from "svelte/elements";

  // Size it with classes, e.g. "h-24 w-full". The container that waits carries aria-busy and a
  // text for screen readers.
  let { class: className }: { class?: ClassValue } = $props();
</script>

<!-- Handoff 05 and 09: a hairline box, no shimmer, so reduced motion needs nothing. -->
<div aria-hidden="true" class={["border-line border", className]}></div>
