<script lang="ts">
  import { Dialog } from "bits-ui";
  import type { Snippet } from "svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { dialogClass, scrimClass } from "./dialog.js";
  import IconButton from "./IconButton.svelte";

  interface Props {
    open?: boolean;
    title: string;
    description?: string;
    trigger?: Snippet<[Record<string, unknown>]>;
    // The buttons, primary last.
    footer?: Snippet;
    children?: Snippet;
  }

  let { open = $bindable(false), title, description, trigger, footer, children }: Props = $props();
</script>

<!-- For a short form, such as a rename. Longer forms get a page or a Sheet. -->
<Dialog.Root bind:open>
  {#if trigger}
    <Dialog.Trigger>
      {#snippet child({ props })}
        {@render trigger(props)}
      {/snippet}
    </Dialog.Trigger>
  {/if}
  <Dialog.Portal>
    <Dialog.Overlay class={scrimClass} />
    <Dialog.Content class={dialogClass}>
      <div class="flex items-start gap-3">
        <Dialog.Title class="text-ink min-w-0 flex-1 pt-1 text-lg font-semibold"
          >{title}</Dialog.Title
        >
        <Dialog.Close>
          {#snippet child({ props })}
            <IconButton
              {...props}
              icon="ui/x"
              label={m.close()}
              tooltip={false}
              class="-mt-1 -mr-2"
            />
          {/snippet}
        </Dialog.Close>
      </div>
      {#if description}
        <Dialog.Description class="text-md text-ink-muted mt-2">{description}</Dialog.Description>
      {/if}
      {#if children}
        <div class="mt-5 min-h-0 overflow-y-auto">{@render children()}</div>
      {/if}
      {#if footer}
        <div class="mt-6 flex flex-wrap justify-end gap-2">{@render footer()}</div>
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
