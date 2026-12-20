import { m } from "#lib/paraglide/messages.js";

import type { SectionId } from "./nav.js";

const labels: Record<SectionId, () => string> = {
  library: () => m.nav_library(),
  playbook: () => m.nav_playbook(),
  rooms: () => m.nav_rooms(),
  maps: () => m.nav_maps(),
  team: () => m.nav_team(),
  me: () => m.nav_me(),
};

export function sectionLabel(id: SectionId): string {
  return labels[id]();
}
