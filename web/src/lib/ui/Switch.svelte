<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import { Switch } from "bits-ui";

  interface Props {
    label: string;
    checked?: boolean;
    disabled?: boolean;
    onCheckedChange?: (checked: boolean) => void;
    class?: ClassValue;
  }

  let {
    label,
    checked = $bindable(false),
    disabled,
    onCheckedChange,
    class: className,
  }: Props = $props();
</script>

<!-- Handoff 05: a 44 px row, label left, switch right. The whole row toggles it. -->
<label
  class={[
    "text-md flex min-h-11 items-center justify-between gap-4",
    // Only the control fades: faded label text would fall below 4.5:1.
    disabled ? "text-ink-muted" : "text-ink",
    className,
  ]}
>
  <span>{label}</span>
  <Switch.Root
    bind:checked
    {disabled}
    {onCheckedChange}
    class="border-line-control data-[state=checked]:border-inverse data-[state=checked]:bg-inverse inline-flex h-6 w-10 shrink-0 items-center rounded-xs border p-[3px] transition-colors duration-120 data-disabled:opacity-40"
  >
    <Switch.Thumb
      class="bg-ink-muted data-[state=checked]:bg-on-inverse ease-standard block size-4 transition-transform duration-120 data-[state=checked]:translate-x-4"
    />
  </Switch.Root>
</label>
