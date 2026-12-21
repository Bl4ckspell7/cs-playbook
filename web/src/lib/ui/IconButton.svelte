<script lang="ts">
  import { mergeProps } from "bits-ui";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import Icon from "#lib/icons/Icon.svelte";
  import { iconButtonClass, type IconButtonVariant } from "./button.js";
  import Tooltip from "./Tooltip.svelte";

  type Props = HTMLButtonAttributes & {
    // The accessible name, and the tooltip text on desktop.
    label: string;
    icon: string;
    href?: string;
    variant?: IconButtonVariant;
    tooltip?: boolean;
  };

  let {
    label,
    icon,
    href,
    variant = "ghost",
    tooltip = true,
    type = "button",
    class: className,
    ...rest
  }: Props = $props();
</script>

<!-- The caller's props win over the tooltip's: its disabled state, and the ids and state of a
     menu or dialog trigger it renders for. Handlers of both run. -->
{#snippet control(props: Record<string, unknown>)}
  <svelte:element
    this={href === undefined ? "button" : "a"}
    {...mergeProps(props, rest)}
    {href}
    type={href === undefined ? type : undefined}
    aria-label={label}
    class={[iconButtonClass(variant), className]}
  >
    <Icon name={icon} size={20} />
  </svelte:element>
{/snippet}

{#if tooltip}
  <Tooltip text={label} disabled={Boolean(rest.disabled)} trigger={control} />
{:else}
  {@render control({})}
{/if}
