export const overlayChoices = ["auto", "on", "off"] as const;
export type OverlayChoice = (typeof overlayChoices)[number];

export const overlayKey = "cs-playbook:overlay";

// Steam's overlay browser names itself in its user agent (measured in Phase 0). Its window can be
// large, so the size alone doesn't find it.
const steamOverlayAgent = "Valve Steam GameOverlay";

export function parseOverlayChoice(value: string | null): OverlayChoice {
  return overlayChoices.find((choice) => choice === value) ?? "auto";
}

// Overlay mode: the compact header and 44 px targets. Automatic in the Steam overlay and in small
// windows on a mouse-driven screen (under 900 × 600). Phones and tablets are small too, but have a
// coarse pointer: they keep the phone frame (handoff 03's breakpoints).
export function isOverlayMode(
  choice: OverlayChoice,
  userAgent: string,
  width: number,
  height: number,
  coarsePointer: boolean,
): boolean {
  if (choice !== "auto") {
    return choice === "on";
  }
  return userAgent.includes(steamOverlayAgent) || (!coarsePointer && (width < 900 || height < 600));
}
