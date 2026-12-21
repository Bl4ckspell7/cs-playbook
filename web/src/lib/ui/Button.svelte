<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";
  import Icon from "#lib/icons/Icon.svelte";
  import { buttonClass, buttonIconClass, type ButtonSize, type ButtonVariant } from "./button.js";

  type Props = HTMLButtonAttributes & {
    variant?: ButtonVariant;
    // sm: 36 px on desktop, for top bars.
    size?: ButtonSize;
    // A UI icon before the label, e.g. "ui/copy".
    icon?: string;
    // Renders a link that looks like the button.
    href?: string;
    children: Snippet;
  };

  let {
    variant = "outline",
    size = "md",
    icon,
    href,
    type = "button",
    disabled,
    class: className,
    children,
    ...rest
  }: Props = $props();
</script>

<svelte:element
  this={href === undefined ? "button" : "a"}
  {...rest}
  {href}
  type={href === undefined ? type : undefined}
  disabled={href === undefined ? disabled : undefined}
  aria-disabled={href !== undefined && disabled ? "true" : undefined}
  tabindex={href !== undefined && disabled ? -1 : rest.tabindex}
  class={[buttonClass(variant, size), className]}
>
  {#if icon}
    <Icon name={icon} size={null} class={buttonIconClass} />
  {/if}
  {@render children()}
</svelte:element>
