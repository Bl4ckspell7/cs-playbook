<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import type { Snippet } from "svelte";
  import Icon from "#lib/icons/Icon.svelte";
  import { menuItemClass, menuItemText } from "./menu.js";

  interface Props {
    // A link item; without it the item is an action (onSelect).
    href?: string;
    // The page the link leads to is the current one.
    current?: boolean;
    icon?: string;
    // Mono uppercase, for section names.
    mono?: boolean;
    // Deleting, leaving: in `warning` (handoff 05).
    destructive?: boolean;
    disabled?: boolean;
    onSelect?: () => void;
    children: Snippet;
  }

  let {
    href,
    current = false,
    icon,
    mono = false,
    destructive = false,
    disabled,
    onSelect,
    children,
  }: Props = $props();

  const itemClass = $derived([
    menuItemClass,
    mono ? menuItemText.mono : menuItemText.sans,
    destructive ? "text-warning" : "text-ink",
  ]);
</script>

{#snippet content()}
  {#if icon}
    <Icon name={icon} size={20} />
  {/if}
  {@render children()}
{/snippet}

{#if href === undefined}
  <DropdownMenu.Item {disabled} {onSelect} class={itemClass}>
    {@render content()}
  </DropdownMenu.Item>
{:else}
  <DropdownMenu.Item {disabled} {onSelect}>
    {#snippet child({ props })}
      <a {...props} {href} aria-current={current ? "page" : undefined} class={itemClass}>
        {@render content()}
      </a>
    {/snippet}
  </DropdownMenu.Item>
{/if}
