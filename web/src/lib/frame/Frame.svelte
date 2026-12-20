<script lang="ts">
  import type { Snippet } from "svelte";
  import { innerWidth } from "svelte/reactivity/window";
  import { m } from "#lib/paraglide/messages.js";
  import { overlay } from "#lib/settings/overlay.svelte.js";
  import BottomTabBar from "./BottomTabBar.svelte";
  import DesktopTopBar from "./DesktopTopBar.svelte";
  import OverlayHeader from "./OverlayHeader.svelte";
  import PhoneTopBar from "./PhoneTopBar.svelte";

  let { children }: { children: Snippet } = $props();

  // Handoff 03: the phone frame below 1024 px; overlay mode wins at any width.
  const variant = $derived(
    overlay.active
      ? "overlay"
      : (innerWidth.current ?? window.innerWidth) < 1024
        ? "phone"
        : "desktop",
  );
</script>

<div data-frame={variant} class="flex min-h-dvh flex-col">
  <a
    href="#main"
    class="bg-raised text-ink sr-only z-50 px-3 py-2 text-base focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
  >
    {m.skip_to_content()}
  </a>

  {#if variant === "desktop"}
    <DesktopTopBar />
  {:else if variant === "phone"}
    <PhoneTopBar />
  {:else}
    <OverlayHeader />
  {/if}

  <main
    id="main"
    tabindex="-1"
    class={[
      "mx-auto w-full max-w-[1440px] flex-1 outline-none",
      variant === "desktop" ? "px-6 py-8" : "px-4 py-5",
      variant === "phone" && "pb-[calc(4rem+env(safe-area-inset-bottom)+1.25rem)]",
    ]}
  >
    {@render children()}
  </main>

  {#if variant === "phone"}
    <BottomTabBar />
  {/if}
</div>
