<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { Checkbox } from "bits-ui";
  import Icon from "#lib/icons/Icon.svelte";

  interface Props {
    label: string;
    checked?: boolean;
    // "Some of these": for a box that stands for a group, such as select all.
    indeterminate?: boolean;
    disabled?: boolean;
    onCheckedChange?: (checked: boolean) => void;
    class?: ClassValue;
  }

  let {
    label,
    checked = $bindable(false),
    indeterminate = $bindable(false),
    disabled,
    onCheckedChange,
    class: className,
  }: Props = $props();
</script>

<!-- The 22 px box sits in a row as tall as the other controls; the label is part of the target. -->
<label
  class={[
    "text-md roomy:min-h-11 inline-flex min-h-9 items-center gap-3",
    // Only the box fades: faded label text would fall below 4.5:1.
    disabled ? "text-ink-muted" : "text-ink",
    className,
  ]}
>
  <Checkbox.Root
    bind:checked
    bind:indeterminate
    {disabled}
    {onCheckedChange}
    class="border-line-control data-[state=checked]:border-inverse data-[state=checked]:bg-inverse data-[state=indeterminate]:border-inverse data-[state=indeterminate]:bg-inverse text-on-inverse grid size-[22px] shrink-0 place-items-center rounded-xs border transition-colors duration-120 data-disabled:opacity-40"
  >
    {#snippet children({ checked: on, indeterminate: some })}
      {#if some}
        <span class="bg-on-inverse block h-0.5 w-3"></span>
      {:else if on}
        <Icon name="ui/check" size={16} />
      {/if}
    {/snippet}
  </Checkbox.Root>
  {label}
</label>
