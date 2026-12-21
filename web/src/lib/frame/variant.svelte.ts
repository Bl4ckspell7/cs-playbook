import { innerWidth } from "svelte/reactivity/window";

import { overlay } from "#lib/settings/overlay.svelte.js";
import { type FrameVariant, frameVariant } from "./variant.js";

class Frame {
  variant = $derived<FrameVariant>(
    frameVariant(overlay.active, innerWidth.current ?? window.innerWidth),
  );
}

export const frame = new Frame();
