<script lang="ts">
  import type { Snippet } from "svelte";
  import { m } from "#lib/paraglide/messages.js";
  import {
    clampHeight,
    nextHeight,
    releaseVelocity,
    type SheetHeight,
    sheetStops,
    snapHeight,
  } from "./bottom-sheet.js";

  interface Props {
    title: string;
    height?: SheetHeight;
    // Pixels at peek: the handle, the title row and one row of content.
    peek?: number;
    children: Snippet;
  }

  let { title, height = $bindable("peek"), peek = 120, children }: Props = $props();

  const id = $props.id();
  let available = $state(0);
  const stops = $derived(sheetStops(available, peek));

  // While a finger drags the handle the sheet follows it 1:1; otherwise it rests at a stop.
  let dragPx = $state<number | null>(null);
  const px = $derived(dragPx ?? stops[height]);

  let drag: { startY: number; startPx: number; lastY: number; lastT: number; v: number } | null =
    null;
  // A drag ends with a click on the handle; that click must not also step the height.
  let dragged = false;

  function onpointerdown(e: PointerEvent): void {
    if (e.button !== 0) {
      return;
    }
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    drag = { startY: e.clientY, startPx: px, lastY: e.clientY, lastT: e.timeStamp, v: 0 };
    dragged = false;
  }

  function onpointermove(e: PointerEvent): void {
    if (!drag) {
      return;
    }
    if (!dragged && Math.abs(e.clientY - drag.startY) < 4) {
      return;
    }
    dragged = true;
    dragPx = clampHeight(drag.startPx + drag.startY - e.clientY, stops);
    const dt = e.timeStamp - drag.lastT;
    if (dt > 0) {
      drag.v = (drag.lastY - e.clientY) / dt;
    }
    drag.lastY = e.clientY;
    drag.lastT = e.timeStamp;
  }

  function onpointerup(e: PointerEvent): void {
    if (drag && dragPx !== null) {
      height = snapHeight(dragPx, releaseVelocity(drag.v, drag.lastT, e.timeStamp), stops);
    }
    drag = null;
    dragPx = null;
  }

  function onclick(): void {
    if (dragged) {
      dragged = false;
      return;
    }
    height = nextHeight(height);
  }

  // Escape returns to peek (handoff 05); at peek it is left to whatever else listens.
  function onkeydown(e: KeyboardEvent): void {
    if (e.key === "Escape" && height !== "peek") {
      e.stopPropagation();
      height = "peek";
    }
  }

  const handleLabel = $derived(
    height === "peek"
      ? m.sheet_expand()
      : height === "half"
        ? m.sheet_expand_full()
        : m.sheet_collapse(),
  );
</script>

<!-- Handoff 05: non-modal, so the page behind stays usable; it sits between the top bar and the
     phone tab bar. -->
<div
  bind:clientHeight={available}
  class="phone:bottom-[calc(4rem+env(safe-area-inset-bottom))] pointer-events-none fixed inset-x-0 top-16 bottom-0 z-30 flex items-end"
>
  <div
    role="dialog"
    aria-modal="false"
    aria-labelledby="{id}-title"
    tabindex="-1"
    {onkeydown}
    style:height="{px}px"
    class={[
      "border-line-strong bg-surface shadow-pop pointer-events-auto flex w-full flex-col overflow-hidden border-t",
      dragPx === null && "ease-standard transition-[height] duration-180",
    ]}
  >
    <button
      type="button"
      aria-label={handleLabel}
      aria-expanded={height !== "peek"}
      aria-controls="{id}-body"
      {onpointerdown}
      {onpointermove}
      {onpointerup}
      onpointercancel={onpointerup}
      {onclick}
      class="roomy:h-11 flex h-8 w-full shrink-0 cursor-grab touch-none items-center justify-center"
    >
      <span class="bg-line-strong block h-1 w-10 rounded-full"></span>
    </button>
    <h2 id="{id}-title" class="cp-label shrink-0 px-4 pb-2">{title}</h2>
    <!-- Focusable, so the keyboard can scroll it even when its rows are plain text (WCAG 2.1.1,
         axe scrollable-region-focusable). -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
      id="{id}-body"
      role="region"
      aria-labelledby="{id}-title"
      tabindex="0"
      class="min-h-0 flex-1 overflow-y-auto"
    >
      {@render children()}
    </div>
  </div>
</div>
