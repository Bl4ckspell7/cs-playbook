import { ApiError } from "#lib/api/client.js";

// The server's password rules (backend/internal/modules/identity/domain/password.go), mirrored for
// instant feedback. Only the server has the list of common passwords.
export const passwordMin = 12;
export const passwordMax = 256;

const appNames = ["cs-playbook", "csplaybook"];

export type PasswordProblem = "short" | "long" | "has-name" | "common";

// Why password can't be username's password, or undefined. Length counts characters of the NFKC
// form, as the server does.
export function passwordProblem(password: string, username: string): PasswordProblem | undefined {
  const normalized = password.normalize("NFKC");
  const length = [...normalized].length;
  if (length < passwordMin) {
    return "short";
  }
  if (length > passwordMax) {
    return "long";
  }
  const lower = normalized.toLowerCase();
  const inside = (name: string) => name !== "" && lower.includes(name.toLowerCase());
  if (inside(username) || appNames.some(inside)) {
    return "has-name";
  }
  return undefined;
}

const codes: Record<string, PasswordProblem> = {
  "password-short": "short",
  "password-long": "long",
  "password-has-name": "has-name",
  "password-common": "common",
};

// The password rule a failed call broke, from the problem's code.
export function passwordProblemOf(error: unknown): PasswordProblem | undefined {
  return error instanceof ApiError ? codes[error.problem?.code ?? ""] : undefined;
}

export type Wait = { kind: "moment" } | { kind: "until"; at: Date };

// How long a 429 says to wait: a moment, or until a time worth naming.
export function waitOf(error: unknown, now: Date = new Date()): Wait | undefined {
  if (!(error instanceof ApiError) || error.status !== 429) {
    return undefined;
  }
  const seconds = error.retryAfter ?? 0;
  return seconds < 60
    ? { kind: "moment" }
    : { kind: "until", at: new Date(now.getTime() + seconds * 1000) };
}
