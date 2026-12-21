<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { Toggle } from "bits-ui";
  import Icon from "#lib/icons/Icon.svelte";
  import { chipClass, chipText } from "./chip.js";
  import { isMutedStatus, type Status, statusLabel } from "./status.js";

  interface Props {
    pressed?: boolean;
    // Optional for a status chip, which is named after its status.
    label?: string;
    status?: Status;
    disabled?: boolean;
    onPressedChange?: (pressed: boolean) => void;
    class?: ClassValue;
  }

  let {
    pressed = $bindable(false),
    label,
    status,
    disabled,
    onPressedChange,
    class: className,
  }: Props = $props();

  const text = $derived(label ?? (status ? statusLabel(status) : ""));
  const muted = $derived(status !== undefined && isMutedStatus(status));
</script>

<Toggle.Root
  bind:pressed
  {disabled}
  {onPressedChange}
  class={[
    chipClass,
    status ? chipText.status : chipText.sans,
    muted ? "text-ink-muted" : "text-ink",
    className,
  ]}
>
  {#if status}
    <Icon name="status/{status}" size={12} />
  {/if}
  {text}
</Toggle.Root>
