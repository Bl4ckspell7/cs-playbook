import { createQuery, type QueryClient } from "@tanstack/svelte-query";

import { ApiError, api, unwrap } from "#lib/api/client.js";
import type { components } from "#lib/api/schema.js";

export type MySpaces = components["schemas"]["MySpaces"];
export type Team = components["schemas"]["Team"];
export type TeamSummary = components["schemas"]["TeamSummary"];
export type TeamLink = components["schemas"]["TeamLink"];
export type TeamRole = components["schemas"]["TeamRole"];
export type TeamRequest = components["schemas"]["TeamRequest"];
export type TeamChange = components["schemas"]["TeamChange"];
export type TeamMember = components["schemas"]["TeamMember"];
export type GivenRole = components["schemas"]["TeamRoleChange"]["role"];
export type TeamDetails = components["schemas"]["TeamDetails"];
export type TeamDetailsChange = components["schemas"]["TeamDetailsChange"];
export type RosterPlace = components["schemas"]["RosterPlace"];
export type RosterPlaceChange = components["schemas"]["RosterPlaceChange"];
export type JoinRole = components["schemas"]["JoinRole"];
export type JoinRequest = components["schemas"]["JoinRequest"];
export type TeamInvite = components["schemas"]["TeamInvite"];
export type TeamInviteRequest = components["schemas"]["TeamInviteRequest"];
export type CreatedTeamInvite = components["schemas"]["CreatedTeamInvite"];
export type TeamInviteCheck = components["schemas"]["TeamInviteCheck"];

export const queryKeys = {
  // session.ts starts this one over when the account changes.
  spaces: ["spaces"] as const,
  team: (slug: string) => ["team", slug] as const,
  // Below the team's own, so refreshing or dropping the team takes them along.
  members: (slug: string) => ["team", slug, "members"] as const,
  details: (slug: string) => ["team", slug, "details"] as const,
  roster: (slug: string) => ["team", slug, "roster"] as const,
  invites: (slug: string) => ["team", slug, "invites"] as const,
  requests: (slug: string) => ["team", slug, "requests"] as const,
  invite: (code: string) => ["team-invite", code] as const,
};

// enabled: only for someone signed in.
export function mySpacesQuery(enabled: () => boolean) {
  return createQuery(() => ({
    queryKey: queryKeys.spaces,
    queryFn: async () => unwrap(await api.GET("/me/spaces")),
    enabled: enabled(),
    meta: { onEveryPage: true },
  }));
}

// The team at slug, which may be an old address of it; null when there is none this person may see.
export async function fetchTeam(slug: string): Promise<Team | null> {
  try {
    return unwrap(await api.GET("/teams/{slug}", { params: { path: { slug } } }));
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return null;
    }
    throw error;
  }
}

export function teamQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.team(slug()),
    queryFn: () => fetchTeam(slug()),
  }));
}

export async function createTeam(request: TeamRequest): Promise<Team> {
  return unwrap(await api.POST("/teams", { body: request }));
}

export async function updateTeam(slug: string, change: TeamChange): Promise<Team> {
  return unwrap(await api.PATCH("/teams/{slug}", { params: { path: { slug } }, body: change }));
}

export async function deleteTeam(slug: string): Promise<void> {
  unwrap(await api.DELETE("/teams/{slug}", { params: { path: { slug } } }));
}

// Puts a new or changed team into the cache, so its page and the switcher show it at once.
export async function storeTeam(queryClient: QueryClient, team: Team): Promise<void> {
  // A fetch already on its way may carry the team from before the change.
  await queryClient.cancelQueries({ queryKey: queryKeys.team(team.slug), exact: true });
  queryClient.setQueryData(queryKeys.team(team.slug), team);
  await queryClient.invalidateQueries({ queryKey: queryKeys.spaces });
}

// After someone came, went or got another role: the team, its lists, and the switcher.
export async function refreshTeam(queryClient: QueryClient, slug: string): Promise<void> {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: queryKeys.team(slug) }),
    queryClient.invalidateQueries({ queryKey: queryKeys.spaces }),
  ]);
}

// Takes a team that was deleted or left out of the cache.
export function dropTeam(queryClient: QueryClient, team: Team): void {
  queryClient.setQueryData<MySpaces>(
    queryKeys.spaces,
    (mine) => mine && { ...mine, teams: mine.teams.filter((t) => t.id !== team.id) },
  );
  queryClient.removeQueries({ queryKey: queryKeys.team(team.slug) });
}

// Who is in the team: for someone outside it the display names only.
export function membersQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.members(slug()),
    queryFn: async () =>
      unwrap(await api.GET("/teams/{slug}/members", { params: { path: { slug: slug() } } }))
        .members,
  }));
}

export async function setTeamRole(slug: string, account: string, role: GivenRole): Promise<void> {
  unwrap(
    await api.PATCH("/teams/{slug}/members/{account}", {
      params: { path: { slug, account } },
      body: { role },
    }),
  );
}

// With one's own account it is leaving.
export async function removeTeamMember(slug: string, account: string): Promise<void> {
  unwrap(
    await api.DELETE("/teams/{slug}/members/{account}", { params: { path: { slug, account } } }),
  );
}

export async function handOverTeam(slug: string, account: string): Promise<void> {
  unwrap(await api.PUT("/teams/{slug}/owner", { params: { path: { slug } }, body: { account } }));
}

// The team's invites that still work, without their links.
export function teamInvitesQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.invites(slug()),
    queryFn: async () =>
      unwrap(await api.GET("/teams/{slug}/invites", { params: { path: { slug: slug() } } }))
        .invites,
  }));
}

export async function createTeamInvite(
  slug: string,
  request: TeamInviteRequest,
): Promise<CreatedTeamInvite> {
  return unwrap(
    await api.POST("/teams/{slug}/invites", { params: { path: { slug } }, body: request }),
  );
}

export async function endTeamInvite(slug: string, id: string): Promise<void> {
  unwrap(await api.DELETE("/teams/{slug}/invites/{id}", { params: { path: { slug, id } } }));
}

// Where an invite that still works leads, or null.
export async function fetchTeamInvite(code: string): Promise<TeamInviteCheck | null> {
  try {
    return unwrap(await api.POST("/team-invites/check", { body: { code } }));
  } catch (error) {
    // 400: longer than any code is.
    if (error instanceof ApiError && (error.status === 410 || error.status === 400)) {
      return null;
    }
    throw error;
  }
}

export function teamInviteQuery(code: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.invite(code()),
    queryFn: () => fetchTeamInvite(code()),
  }));
}

export async function joinTeam(code: string): Promise<Team> {
  return unwrap(await api.POST("/team-invites/join", { body: { code } }));
}

export function joinRequestsQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.requests(slug()),
    queryFn: async () =>
      unwrap(await api.GET("/teams/{slug}/join-requests", { params: { path: { slug: slug() } } }))
        .requests,
  }));
}

export async function askToJoin(slug: string): Promise<void> {
  unwrap(await api.POST("/teams/{slug}/join-requests", { params: { path: { slug } } }));
}

export async function acceptJoinRequest(
  slug: string,
  account: string,
  role: JoinRole,
): Promise<void> {
  unwrap(
    await api.POST("/teams/{slug}/join-requests/{account}", {
      params: { path: { slug, account } },
      body: { role },
    }),
  );
}

// Declines a request, or takes back one's own.
export async function dropJoinRequest(slug: string, account: string): Promise<void> {
  unwrap(
    await api.DELETE("/teams/{slug}/join-requests/{account}", {
      params: { path: { slug, account } },
    }),
  );
}

// The server and voice details, for members only.
export function teamDetailsQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.details(slug()),
    queryFn: async () =>
      unwrap(await api.GET("/teams/{slug}/details", { params: { path: { slug: slug() } } })),
  }));
}

export async function updateTeamDetails(
  slug: string,
  change: TeamDetailsChange,
): Promise<TeamDetails> {
  return unwrap(
    await api.PATCH("/teams/{slug}/details", { params: { path: { slug } }, body: change }),
  );
}

// The five places, for members only.
export function rosterQuery(slug: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.roster(slug()),
    queryFn: async () =>
      unwrap(await api.GET("/teams/{slug}/roster", { params: { path: { slug: slug() } } })).places,
  }));
}

// Returns the whole roster: another place may change along.
export async function updateRosterPlace(
  slug: string,
  number: number,
  change: RosterPlaceChange,
): Promise<RosterPlace[]> {
  const result = await api.PATCH("/teams/{slug}/roster/{number}", {
    params: { path: { slug, number } },
    body: change,
  });
  return unwrap(result).places;
}
