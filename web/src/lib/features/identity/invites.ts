// What the invite admin page offers and shows. The server checks the same limits.

export const inviteLifetimes = [1, 7, 30] as const;
export type InviteLifetime = (typeof inviteLifetimes)[number];

export const inviteUseChoices = [1, 5, 10, 25, 50] as const;

export const inviteNoteMax = 80;

// What the dialog hands over: lifetime and uses are values of the options it was given.
export interface InviteChoice {
  note?: string | undefined;
  lifetime: string;
  uses: string;
}

// Why the sign-in page was opened with ?problem=…, from the server's callback.
export const signInProblems = ["no-account", "invite", "expired", "failed"] as const;
export type SignInProblem = (typeof signInProblems)[number];

export function signInProblem(raw: string | null): SignInProblem | undefined {
  return signInProblems.find((p) => p === raw);
}

// "28 Dec" in the page's language; the year only when it isn't this one.
export function shortDate(iso: string, locale: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const sameYear = date.getFullYear() === now.getFullYear();
  return new Intl.DateTimeFormat(locale, {
    day: "numeric",
    month: "short",
    year: sameYear ? undefined : "numeric",
  }).format(date);
}
