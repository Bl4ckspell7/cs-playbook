export type FrameVariant = "phone" | "desktop" | "overlay";

// Handoff 03: the phone frame below 1024 px; overlay mode wins at any width.
export function frameVariant(overlayActive: boolean, width: number): FrameVariant {
  if (overlayActive) {
    return "overlay";
  }
  return width < 1024 ? "phone" : "desktop";
}
