<script lang="ts" generics="T extends string">
  import type { ClassValue } from "svelte/elements";
  import { RadioGroup } from "bits-ui";
  import Icon from "#lib/icons/Icon.svelte";

  interface Option {
    value: T;
    label: string;
    // A UI icon; with iconOnly the label becomes the accessible name.
    icon?: string;
    // For an option in its own language, such as "Deutsch".
    lang?: string;
  }

  interface Props {
    value: T;
    options: readonly Option[];
    // Name the group with a visible label's id, or with a label of its own.
    labelledby?: string;
    label?: string;
    // The id of a hint about the choice.
    describedby?: string;
    iconOnly?: boolean;
    disabled?: boolean;
    onValueChange?: (value: T) => void;
    class?: ClassValue;
  }

  let {
    value = $bindable(),
    options,
    labelledby,
    label,
    describedby,
    iconOnly = false,
    disabled,
    onValueChange,
    class: className,
  }: Props = $props();

  function select(next: string): void {
    const option = options.find((o) => o.value === next);
    if (option) {
      value = option.value;
      onValueChange?.(option.value);
    }
  }
</script>

<!-- Handoff 05 draws this as a ToggleGroup. A radio group has the right semantics for "one of
     these", takes a group label, and can't be emptied by clicking the selected item. -->
<RadioGroup.Root
  {value}
  onValueChange={select}
  orientation="horizontal"
  {disabled}
  aria-labelledby={labelledby}
  aria-label={label}
  aria-describedby={describedby}
  class={[
    "border-line-control divide-line-control inline-flex max-w-full divide-x rounded-xs border",
    className,
  ]}
>
  {#each options as option (option.value)}
    <RadioGroup.Item
      value={option.value}
      lang={option.lang}
      aria-label={iconOnly ? option.label : undefined}
      class={[
        "text-ink tracking-segmented data-[state=checked]:bg-inverse data-[state=checked]:text-on-inverse data-[state=unchecked]:hover:bg-raised roomy:h-[42px] relative inline-flex h-[34px] items-center justify-center gap-1.5 font-mono text-xs whitespace-nowrap uppercase transition-colors duration-120 focus-visible:z-10 data-disabled:opacity-40",
        iconOnly ? "roomy:w-[42px] w-[34px]" : "px-3",
      ]}
    >
      {#if option.icon}
        <Icon name={option.icon} size={iconOnly ? 20 : 16} />
      {/if}
      {#if !iconOnly}
        {option.label}
      {/if}
    </RadioGroup.Item>
  {/each}
</RadioGroup.Root>
