import { MediaQuery } from "svelte/reactivity";
import { innerHeight, innerWidth } from "svelte/reactivity/window";

import { isOverlayMode, type OverlayChoice, overlayKey, parseOverlayChoice } from "./overlay.js";
import { readSetting, writeSetting } from "./storage.js";

const coarsePointer = new MediaQuery("pointer: coarse");

class OverlaySetting {
  choice = $state<OverlayChoice>(parseOverlayChoice(readSetting(overlayKey)));

  // Follows the window size, so a resized window switches frames live.
  active = $derived(
    isOverlayMode(
      this.choice,
      navigator.userAgent,
      innerWidth.current ?? window.innerWidth,
      innerHeight.current ?? window.innerHeight,
      coarsePointer.current,
    ),
  );

  set(choice: OverlayChoice): void {
    this.choice = choice;
    writeSetting(overlayKey, choice);
  }
}

export const overlay = new OverlaySetting();
