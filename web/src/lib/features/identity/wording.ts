import { m } from "#lib/paraglide/messages.js";
import { getLocale } from "#lib/paraglide/runtime.js";
import { type InviteLifetime, inviteLifetimes } from "./invites.js";
import type { PasswordProblem, Wait } from "./password.js";

const passwordTexts: Record<PasswordProblem, () => string> = {
  short: () => m.password_short(),
  long: () => m.password_long(),
  "has-name": () => m.password_has_name(),
  common: () => m.password_common(),
};

export function passwordText(problem: PasswordProblem): string {
  return passwordTexts[problem]();
}

// A 429 in words: wait a moment, or until a time on the clock.
export function waitText(wait: Wait): string {
  if (wait.kind === "moment") {
    return m.too_many_moment();
  }
  const time = new Intl.DateTimeFormat(getLocale(), { timeStyle: "short" }).format(wait.at);
  return m.too_many_until({ time });
}

const lifetimes: Record<InviteLifetime, () => string> = {
  1: () => m.invites_days_1(),
  7: () => m.invites_days_7(),
  30: () => m.invites_days_30(),
};

// The days an invite can last, for the dialog.
export function lifetimeOptions(): { value: string; label: string }[] {
  return inviteLifetimes.map((days) => ({ value: String(days), label: lifetimes[days]() }));
}
