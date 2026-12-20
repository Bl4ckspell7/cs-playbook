export type SectionId = "library" | "playbook" | "rooms" | "maps" | "team" | "me";

export interface Section {
  id: SectionId;
  href: string;
  icon: string; // a name for Icon.svelte
}

const sections: Record<SectionId, Section> = {
  library: { id: "library", href: "/library", icon: "ui/grid" },
  playbook: { id: "playbook", href: "/playbook", icon: "ui/book" },
  rooms: { id: "rooms", href: "/rooms", icon: "ui/pen" },
  maps: { id: "maps", href: "/maps", icon: "ui/map" },
  team: { id: "team", href: "/team", icon: "ui/users" },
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

// The section a path belongs to: its href or anything below it.
export function sectionOf(pathname: string, among: readonly Section[]): Section | undefined {
  return among.find((s) => pathname === s.href || pathname.startsWith(`${s.href}/`));
}
