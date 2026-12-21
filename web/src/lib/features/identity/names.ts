// The server's rules for usernames and display names (backend/internal/modules/identity/domain),
// checked in the browser too so the form can answer while typing. The server still decides.

export type UsernameProblem = "chars" | "length" | "reserved";
export type DisplayNameProblem = "length" | "hidden";

const reserved = new Set([
  "admin",
  "administrator",
  "cs-playbook",
  "csplaybook",
  "deleted",
  "me",
  "moderator",
  "root",
  "staff",
  "support",
  "system",
]);

export function usernameProblem(name: string): UsernameProblem | undefined {
  if (!/^[A-Za-z0-9_-]*$/.test(name)) {
    return "chars";
  }
  if (name.length < 3 || name.length > 24) {
    return "length";
  }
  if (reserved.has(name.toLowerCase())) {
    return "reserved";
  }
  return undefined;
}

// Control characters and the bidirectional overrides and isolates, which can make a name read as
// another.
// oxlint-disable-next-line no-control-regex -- matching control characters is the point
const hidden = /[\u0000-\u001f\u007f-\u009f\u202a-\u202e\u2066-\u2069]/u;

export function displayNameProblem(name: string): DisplayNameProblem | undefined {
  const trimmed = name.trim();
  if (hidden.test(trimmed)) {
    return "hidden";
  }
  // Characters as the server counts them: code points, not UTF-16 units.
  const length = [...trimmed].length;
  if (length < 1 || length > 32) {
    return "length";
  }
  return undefined;
}
