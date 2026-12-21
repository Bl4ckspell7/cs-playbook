<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    // Short, e.g. "No lineups match these filters".
    label: string;
    // One sentence on what to do.
    text: string;
    // One action, e.g. a "Reset filters" button.
    action?: Snippet;
    // The heading level that fits the page's outline.
    level?: 2 | 3;
  }

  let { label, text, action, level = 2 }: Props = $props();
</script>

<!-- Handoff 05: mono label, one sentence, one action. No illustrations. -->
<div class="border-line flex flex-col items-start gap-3 border p-6">
  <svelte:element this={`h${level}`} class="cp-label">{label}</svelte:element>
  <p class="text-md text-ink max-w-[72ch]">{text}</p>
  {@render action?.()}
</div>
