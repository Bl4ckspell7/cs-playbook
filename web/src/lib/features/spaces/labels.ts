import { m } from "#lib/paraglide/messages.js";

import type { TeamRole } from "./api.js";

const roles: Record<TeamRole, () => string> = {
  owner: () => m.role_owner(),
  admin: () => m.role_admin(),
  editor: () => m.role_editor(),
  viewer: () => m.role_viewer(),
};

export function roleName(role: TeamRole): string {
  return roles[role]();
}

export function memberCount(count: number): string {
  return count === 1 ? m.members_one() : m.members_other({ count });
}
