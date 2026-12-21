// Handoff 03 and 09: the scrim is black at 45 % and fades at `base`.
export const scrimClass =
  "fixed inset-0 z-40 bg-black/45 transition-opacity duration-180 ease-standard data-starting-style:opacity-0 data-ending-style:opacity-0";

// Sheets slide from their edge at `slow`: from the right on desktop and in the overlay, from the
// bottom in the phone frame, where they fill the screen.
const sheetBase =
  "fixed z-50 flex flex-col bg-surface outline-none transition-transform duration-240 ease-standard data-ending-style:duration-180 data-ending-style:ease-exit";

export const sheetClass = {
  side: `${sheetBase} inset-y-0 right-0 w-[420px] max-w-full border-l border-line-strong data-starting-style:translate-x-full data-ending-style:translate-x-full`,
  full: `${sheetBase} inset-0 data-starting-style:translate-y-full data-ending-style:translate-y-full`,
} as const;

// Dialogs and confirms: centred, fading in with a 4 px move.
export const dialogClass =
  "fixed inset-0 z-50 m-auto flex h-fit max-h-[calc(100dvh-2rem)] w-[min(30rem,calc(100vw-2rem))] flex-col border border-line-strong bg-surface p-6 shadow-pop outline-none transition-[opacity,translate] duration-180 ease-standard data-starting-style:translate-y-1 data-starting-style:opacity-0 data-ending-style:opacity-0 data-ending-style:duration-120 data-ending-style:ease-exit";
