// Which space someone is in, and where the frame's TEAM section leads from there.

export const lastSpaceKey = "cs-playbook:space";

// The team someone is in: the one in the address, else the last one used, else none, which means
// their personal space. Only their own teams count: anyone can look at a public one.
export function currentTeam<T extends { id: string; slug: string }>(
  teams: readonly T[],
  addressSlug: string | undefined,
  lastUsed: string | null,
): T | undefined {
  return teams.find((t) => t.slug === addressSlug) ?? teams.find((t) => t.id === lastUsed);
}

export function teamHref(slug: string): string {
  return `/s/${encodeURIComponent(slug)}`;
}

// The TEAM section: the current team's page, or all teams from the personal space.
export function teamSectionHref(current: { slug: string } | undefined): string {
  return current ? teamHref(current.slug) : "/teams";
}

// The same page under the team's current address, for someone who came by an old one.
export function underSlug(pathname: string, slug: string): string {
  return pathname.replace(/^\/s\/[^/]+/, teamHref(slug));
}
