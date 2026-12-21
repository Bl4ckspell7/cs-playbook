<script lang="ts">
  import { Dialog } from "bits-ui";
  import type { Snippet } from "svelte";
  import { frame } from "#lib/frame/variant.svelte.js";
  import { m } from "#lib/paraglide/messages.js";
  import { scrimClass, sheetClass } from "./dialog.js";
  import IconButton from "./IconButton.svelte";

  interface Props {
    open?: boolean;
    title: string;
    // The control that opens it, rendered with the props it must spread.
    trigger?: Snippet<[Record<string, unknown>]>;
    // Next to the title, e.g. "Reset".
    action?: Snippet;
    // The primary action, e.g. "Show 2 lineups".
    footer?: Snippet;
    children: Snippet;
  }

  let { open = $bindable(false), title, trigger, action, footer, children }: Props = $props();

  // Handoff 05: full screen on phones, a 420 px sheet on the right elsewhere.
  const full = $derived(frame.variant === "phone");
</script>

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
    <Dialog.Content class={full ? sheetClass.full : sheetClass.side}>
      <header class="border-line-strong flex min-h-14 shrink-0 items-center gap-2 border-b px-2">
        <Dialog.Close>
          {#snippet child({ props })}
            <IconButton {...props} icon="ui/x" label={m.close()} tooltip={false} />
          {/snippet}
        </Dialog.Close>
        <Dialog.Title
          class="text-ink tracking-label min-w-0 flex-1 font-mono text-sm font-semibold uppercase"
        >
          {title}
        </Dialog.Title>
        {@render action?.()}
      </header>
      <div class="min-h-0 flex-1 overflow-y-auto">
        {@render children()}
      </div>
      {#if footer}
        <footer
          class="border-line flex shrink-0 flex-col border-t p-4 pb-[calc(1rem+env(safe-area-inset-bottom))]"
        >
          {@render footer()}
        </footer>
      {/if}
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
