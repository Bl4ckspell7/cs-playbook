// What a role may do in a team, for showing only what works. The server decides
// (backend/internal/platform/policy); nobody's role is undefined.

import type { GivenRole, TeamRole } from "./api.js";

// Change the page and the settings, invite people and answer requests.
export function canManage(role: TeamRole | undefined): boolean {
  return role === "owner" || role === "admin";
}

// Delete the team, or hand it over.
export function canDelete(role: TeamRole | undefined): boolean {
  return role === "owner";
}

const given: Partial<Record<TeamRole, readonly GivenRole[]>> = {
  owner: ["admin", "editor", "viewer"],
  admin: ["editor", "viewer"],
};

// The roles someone can give a member who is `member` now. None: that member isn't theirs to change,
// nor to remove.
export function rolesFor(by: TeamRole | undefined, member: TeamRole): readonly GivenRole[] {
  const roles = (by && given[by]) ?? [];
  return roles.some((r) => r === member) ? roles : [];
}
