<script lang="ts">
  import { Tooltip } from "bits-ui";
  import type { Snippet } from "svelte";
  import { frame } from "#lib/frame/variant.svelte.js";

  interface Props {
    text: string;
    disabled?: boolean;
    // Renders the control with the props it must spread.
    trigger: Snippet<[Record<string, unknown>]>;
  }

  let { text, disabled = false, trigger }: Props = $props();
</script>

<!-- Handoff 03 and 05: on desktop only, and never the only way to learn something. Phones have no
     hover, and in the overlay every label is visible anyway. -->
{#if frame.variant === "desktop"}
  <Tooltip.Root>
    <Tooltip.Trigger {disabled}>
      {#snippet child({ props })}
        {@render trigger(props)}
      {/snippet}
    </Tooltip.Trigger>
    <Tooltip.Portal>
      <Tooltip.Content
        sideOffset={6}
        class="bg-inverse text-on-inverse tracking-label ease-standard data-ending-style:ease-exit text-2xs z-50 px-2 py-1 font-mono uppercase transition-opacity duration-120 data-ending-style:opacity-0 data-starting-style:opacity-0"
      >
        {text}
      </Tooltip.Content>
    </Tooltip.Portal>
  </Tooltip.Root>
{:else}
  {@render trigger({})}
{/if}
