<script lang="ts">
  import { AlertDialog } from "bits-ui";
  import type { Snippet } from "svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { buttonClass } from "./button.js";
  import { dialogClass, scrimClass } from "./dialog.js";

  interface Props {
    open?: boolean;
    title: string;
    description: string;
    confirmLabel: string;
    // Deleting or leaving: the confirm button is in `warning`.
    destructive?: boolean;
    onconfirm: () => void;
    trigger?: Snippet<[Record<string, unknown>]>;
  }

  let {
    open = $bindable(false),
    title,
    description,
    confirmLabel,
    destructive = false,
    onconfirm,
    trigger,
  }: Props = $props();

  function confirm(): void {
    open = false;
    onconfirm();
  }
</script>

<!-- Handoff 05: for deleting, and for leaving a room with unsaved boards. -->
<AlertDialog.Root bind:open>
  {#if trigger}
    <AlertDialog.Trigger>
      {#snippet child({ props })}
        {@render trigger(props)}
      {/snippet}
    </AlertDialog.Trigger>
  {/if}
  <AlertDialog.Portal>
    <AlertDialog.Overlay class={scrimClass} />
    <AlertDialog.Content class={dialogClass}>
      <AlertDialog.Title class="text-ink text-lg font-semibold">{title}</AlertDialog.Title>
      <AlertDialog.Description class="text-md text-ink-muted mt-2">
        {description}
      </AlertDialog.Description>
      <div class="mt-6 flex flex-wrap justify-end gap-2">
        <AlertDialog.Cancel class={buttonClass("outline")}>{m.cancel()}</AlertDialog.Cancel>
        <AlertDialog.Action
          class={buttonClass(destructive ? "danger" : "primary")}
          onclick={confirm}
        >
          {confirmLabel}
        </AlertDialog.Action>
      </div>
    </AlertDialog.Content>
  </AlertDialog.Portal>
</AlertDialog.Root>
