export type SectionId = "library" | "playbook" | "rooms" | "maps" | "team" | "me";

export interface Section {
  id: SectionId;
  href: string;
  icon: string; // a name for Icon.svelte
  // Where else its pages are, besides href and below.
  also?: readonly string[];
}

export const sections: Record<SectionId, Section> = {
  library: { id: "library", href: "/library", icon: "ui/grid" },
  playbook: { id: "playbook", href: "/playbook", icon: "ui/book" },
  rooms: { id: "rooms", href: "/rooms", icon: "ui/pen" },
  maps: { id: "maps", href: "/maps", icon: "ui/map" },
  team: { id: "team", href: "/teams", icon: "ui/users", also: ["/s"] },
  me: { id: "me", href: "/settings", icon: "ui/user" },
};

// Handoff 03: the desktop nav ends with TEAM, the phone tab bar with ME.
export const desktopSections: readonly Section[] = [
  sections.library,
  sections.playbook,
  sections.rooms,
  sections.maps,
  sections.team,
];
export const phoneSections: readonly Section[] = [
  sections.library,
  sections.playbook,
  sections.rooms,
  sections.maps,
  sections.me,
];

// Phones have no tab for the team's pages, but their top bar names the section all the same.
export const phoneTitles: readonly Section[] = [...phoneSections, sections.team];

// The section a path belongs to: one of its addresses or anything below it.
export function sectionOf(pathname: string, among: readonly Section[]): Section | undefined {
  return among.find((s) =>
    [s.href, ...(s.also ?? [])].some((p) => pathname === p || pathname.startsWith(`${p}/`)),
  );
}
