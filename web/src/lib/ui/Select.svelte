<script lang="ts" generics="T extends string">
  import type { ClassValue } from "svelte/elements";
  import { Select } from "bits-ui";
  import Icon from "#lib/icons/Icon.svelte";
  import { selectTriggerClass } from "./button.js";
  import { menuContentClass, menuItemClass, menuItemText } from "./menu.js";

  interface Option {
    value: T;
    label: string;
  }

  interface Props {
    value: T;
    options: readonly Option[];
    // The accessible name; read together with the current value ("Map Mirage").
    label: string;
    disabled?: boolean;
    // `sans` for names, which capitals would change.
    text?: keyof typeof menuItemText;
    onValueChange?: (value: T) => void;
    class?: ClassValue;
  }

  let {
    value = $bindable(),
    options,
    label,
    disabled,
    text = "mono",
    onValueChange,
    class: className,
  }: Props = $props();

  const id = $props.id();
  const current = $derived(options.find((o) => o.value === value)?.label ?? "");

  function select(next: string): void {
    const option = options.find((o) => o.value === next);
    if (option) {
      value = option.value;
      onValueChange?.(option.value);
    }
  }
</script>

<span id="{id}-label" class="sr-only">{label}</span>
<Select.Root type="single" {value} onValueChange={select} items={[...options]} {disabled}>
  <!-- Handoff 05: looks like an outline button with a mono value and a chevron. -->
  <Select.Trigger aria-labelledby="{id}-label {id}-value" class={[selectTriggerClass, className]}>
    <span id="{id}-value" class={["min-w-0 break-words", menuItemText[text]]}>{current}</span>
    <Icon name="ui/chev" size={16} />
  </Select.Trigger>
  <Select.Portal>
    <Select.Content
      sideOffset={4}
      class={[
        menuContentClass,
        "max-h-(--bits-select-content-available-height) min-w-(--bits-select-anchor-width) overflow-y-auto",
      ]}
    >
      <Select.Viewport>
        {#each options as option (option.value)}
          <Select.Item
            value={option.value}
            label={option.label}
            class={[menuItemClass, "text-ink"]}
          >
            {#snippet children({ selected })}
              <span class={["min-w-0 flex-1 break-words", menuItemText[text]]}>{option.label}</span>
              {#if selected}
                <Icon name="ui/check" size={16} />
              {/if}
            {/snippet}
          </Select.Item>
        {/each}
      </Select.Viewport>
    </Select.Content>
  </Select.Portal>
</Select.Root>
