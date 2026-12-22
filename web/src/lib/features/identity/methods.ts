// The sign-in methods as the server names them, and what the settings make of them.

import { ApiError } from "#lib/api/client.js";
import type { components } from "#lib/api/schema.js";
import { m } from "#lib/paraglide/messages.js";

const names: Record<string, () => string> = {
  steam: () => m.method_steam(),
  discord: () => m.method_discord(),
  dev: () => m.method_dev(),
  password: () => m.method_password(),
};

// The name to show for a method; an unknown one shows as the server names it.
export function methodName(method: string): string {
  return names[method]?.() ?? method;
}

// Who a login is at its provider: their @name there, or else the id.
export function loginLabel(login: components["schemas"]["Login"]): string {
  if (login.handle) {
    return `@${login.handle}`;
  }
  return login.provider === "steam" ? `SteamID ${login.subject}` : login.subject;
}

// The methods the settings offer to link, if the instance has them: those that need nothing typed in.
export const linkableMethods = ["steam", "discord"] as const;

// Why linking came back to the settings with ?problem=…, from the server's callback.
export const linkProblems = ["taken", "has-provider", "expired", "failed"] as const;
export type LinkProblem = (typeof linkProblems)[number];

export function linkProblem(raw: string | null): LinkProblem | undefined {
  return linkProblems.find((p) => p === raw);
}

// Whether the account can still sign in without its login at provider: with its password, or with
// another login whose provider the instance offers.
export function hasOtherWay(
  account: components["schemas"]["SignInMethods"],
  provider: string,
  offered: readonly string[],
): boolean {
  return (
    account.password ||
    account.logins.some((l) => l.provider !== provider && offered.includes(l.provider))
  );
}

// Until when, on this browser's clock, the session may change its methods: the server's seconds
// left, counted from when its answer came. Its clock may be off; the time that passes is not.
export function recentDeadline(fetchedAt: number, recentFor: number): number {
  return fetchedAt + recentFor * 1000;
}

// Whether method is one the settings link, as a ?linked=… from the callback must be.
export function isLinkable(method: string | null): method is (typeof linkableMethods)[number] {
  return linkableMethods.some((m) => m === method);
}

// The server's reason a change was refused: it wants a new sign-in, or the method is the last one.
export function methodRefusal(error: unknown): "sign-in-again" | "last-method" | undefined {
  const code = error instanceof ApiError ? error.problem?.code : undefined;
  return code === "sign-in-again" || code === "last-method" ? code : undefined;
}
