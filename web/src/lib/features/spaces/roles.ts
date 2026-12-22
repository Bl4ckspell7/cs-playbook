// What a role may do in a team, for showing only what works. The server decides
// (backend/internal/platform/policy); nobody's role is undefined.

import type { TeamRole } from "./api.js";

// Change the page and the settings.
export function canManage(role: TeamRole | undefined): boolean {
  return role === "owner" || role === "admin";
}

// Delete the team.
export function canDelete(role: TeamRole | undefined): boolean {
  return role === "owner";
}
