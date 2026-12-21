import { ApiError } from "./client.js";

// Any origin that can't be a real one works: only its comparison matters.
const here = "https://cs-playbook.invalid";

// The longest way back the server keeps.
const maxReturnTo = 2048;

// Where to go after signing in: a path on this site and nothing else. A value that would leave it
// (another host, //host, a backslash or a tab that browsers fold into one) or is too long becomes
// the start page.
export function safeReturnTo(raw: string | null | undefined): string {
  if (!raw?.startsWith("/")) {
    return "/";
  }
  let url: URL;
  try {
    url = new URL(raw, here);
  } catch {
    return "/";
  }
  const path = url.pathname + url.search + url.hash;
  if (url.origin !== here || url.pathname.startsWith("/sign-in") || path.length > maxReturnTo) {
    return "/";
  }
  return path;
}

// The sign-in page, told to come back to `current` afterwards.
export function signInHref(current: Pick<URL, "pathname" | "search" | "hash">): string {
  const back = safeReturnTo(current.pathname + current.search + current.hash);
  return `/sign-in?returnTo=${encodeURIComponent(back)}`;
}

export function isUnauthorized(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401;
}

// A 4xx says the request itself is wrong: asking again won't help.
export function isClientError(error: unknown): boolean {
  return error instanceof ApiError && error.status >= 400 && error.status < 500;
}
