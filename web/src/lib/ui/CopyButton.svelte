<script lang="ts">
  import type { ClassValue } from "svelte/elements";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { buttonClass, buttonIconClass, type ButtonVariant } from "./button.js";
  import { copyFeedbackMs, copyText, type CopyStatus } from "./copy.js";
  import IconButton from "./IconButton.svelte";

  interface Props {
    // What lands in the clipboard.
    text: string;
    label: string;
    variant?: ButtonVariant;
    // A square icon button; the label becomes its accessible name.
    iconOnly?: boolean;
    class?: ClassValue;
  }

  let { text, label, variant = "outline", iconOnly = false, class: className }: Props = $props();

  let status = $state<CopyStatus>("idle");
  let timer: ReturnType<typeof setTimeout> | undefined;

  async function copy(): Promise<void> {
    clearTimeout(timer);
    status = await copyText(text);
    timer = setTimeout(() => {
      status = "idle";
    }, copyFeedbackMs);
  }

  $effect(() => () => clearTimeout(timer));

  const feedback = $derived(
    status === "copied" ? m.copied() : status === "failed" ? m.copy_failed() : "",
  );
  const icon = $derived(
    status === "copied" ? "ui/check" : status === "failed" ? "ui/warn" : "ui/copy",
  );
</script>

{#if iconOnly}
  <IconButton {icon} {label} onclick={copy} class={className} />
{:else}
  <button type="button" onclick={copy} class={[buttonClass(variant), className]}>
    <Icon name={icon} size={null} class={buttonIconClass} />
    {feedback || label}
  </button>
{/if}
<!-- Always present and filled on change, so screen readers announce it. -->
<span role="status" class="sr-only">{feedback}</span>
