import { m } from "#lib/paraglide/messages.js";

export const statuses = ["active", "practice", "draft", "review", "archived"] as const;
export type Status = (typeof statuses)[number];

export function statusLabel(status: Status): string {
  switch (status) {
    case "active":
      return m.status_active();
    case "practice":
      return m.status_practice();
    case "draft":
      return m.status_draft();
    case "review":
      return m.status_review();
    case "archived":
      return m.status_archived();
  }
}

// Handoff 05: DRAFT and ARCHIVED read muted; the glyph still tells them apart.
export function isMutedStatus(status: Status): boolean {
  return status === "draft" || status === "archived";
}
