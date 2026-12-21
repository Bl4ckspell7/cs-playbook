<script lang="ts">
  import { prefersReducedMotion } from "svelte/motion";
  import { fade } from "svelte/transition";
  import Icon from "#lib/icons/Icon.svelte";
  import { m } from "#lib/paraglide/messages.js";
  import { toasts } from "./toast.svelte.js";
</script>

<!-- Handoff 05 and 09: bottom centre above the tab bar on phones, bottom right elsewhere; in at
     `base`, out at `fast`. Mounted once, in the root layout. The fade is global: the last toast
     leaves with the {#if} around it, which skips local transitions. -->
<div
  class="phone:right-4 phone:bottom-[calc(4rem+env(safe-area-inset-bottom)+0.75rem)] phone:left-4 phone:justify-center pointer-events-none fixed right-6 bottom-6 z-[60] flex justify-end"
>
  {#if toasts.current}
    {#key toasts.current.id}
      <div
        role="group"
        aria-label={toasts.current.text}
        onmouseenter={() => toasts.hold("pointer")}
        onmouseleave={() => toasts.release("pointer")}
        onfocusin={() => toasts.hold("focus")}
        onfocusout={() => toasts.release("focus")}
        out:fade|global={{ duration: prefersReducedMotion.current ? 0 : 120 }}
        class="bg-inverse text-on-inverse ease-standard pointer-events-auto flex max-w-full items-center gap-1 pl-3 transition-[opacity,translate] duration-180 starting:translate-y-1 starting:opacity-0"
      >
        <p class="tracking-label text-2xs min-w-0 py-2.5 font-mono uppercase">
          {toasts.current.text}
        </p>
        <button
          type="button"
          onclick={() => toasts.dismiss()}
          aria-label={m.close()}
          class="hover:bg-on-inverse/15 roomy:size-11 inline-flex size-9 shrink-0 items-center justify-center"
        >
          <Icon name="ui/x" size={16} />
        </button>
      </div>
    {/key}
  {/if}
</div>
<!-- Always present and filled on change, so screen readers announce each toast. -->
<span role="status" class="sr-only">{toasts.current?.text ?? ""}</span>
