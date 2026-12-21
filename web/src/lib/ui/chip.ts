// Handoff 05: 36 px on desktop, 44 px in the phone frame and overlay mode; on = `inverse`.
// Chips grow with their label and never wrap it; rows of chips wrap instead.
export const chipClass =
  "inline-flex h-9 shrink-0 items-center gap-1.5 rounded-xs border border-line-control whitespace-nowrap transition-colors duration-120 ease-standard roomy:h-11 disabled:pointer-events-none disabled:opacity-40 data-[state=off]:hover:bg-raised data-[state=on]:border-inverse data-[state=on]:bg-inverse data-[state=on]:text-on-inverse";

export const chipText = {
  sans: "px-3 text-sm font-medium",
  // Status chips: mono 11 with the status glyph.
  status: "px-2.5 font-mono text-2xs uppercase tracking-status",
} as const;
