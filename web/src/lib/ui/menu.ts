// Handoff 05 and 09: menus, popovers and select lists sit on `surface` with a `line-strong` edge
// and `shadow-pop`, no radius, and fade in with a 4 px move from their anchor.
export const popClass =
  "z-50 border border-line-strong bg-surface shadow-pop outline-none transition-[opacity,translate] duration-180 ease-standard data-starting-style:opacity-0 data-ending-style:opacity-0 data-ending-style:duration-120 data-ending-style:ease-exit data-[side=bottom]:data-starting-style:-translate-y-1 data-[side=top]:data-starting-style:translate-y-1";

export const menuContentClass = `${popClass} p-1`;

// 44 px items in every frame (handoff 05, "More actions"). The text colour comes with the item.
export const menuItemClass =
  "flex min-h-11 w-full cursor-default items-center gap-3 px-3 py-1 text-left outline-none select-none data-disabled:opacity-40 data-highlighted:bg-raised";

// Item text: Plex for actions, mono for section names and values.
export const menuItemText = {
  sans: "text-base",
  mono: "font-mono text-xs uppercase tracking-label",
} as const;
