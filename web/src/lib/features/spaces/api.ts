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

export const queryKeys = {
  // session.ts starts this one over when the account changes.
  spaces: ["spaces"] as const,
  team: (slug: string) => ["team", slug] as const,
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
  await queryClient.cancelQueries({ queryKey: queryKeys.team(team.slug) });
  queryClient.setQueryData(queryKeys.team(team.slug), team);
  await queryClient.invalidateQueries({ queryKey: queryKeys.spaces });
}

// Takes a deleted team out of the cache.
export function dropTeam(queryClient: QueryClient, team: Team): void {
  queryClient.setQueryData<MySpaces>(
    queryKeys.spaces,
    (mine) => mine && { ...mine, teams: mine.teams.filter((t) => t.id !== team.id) },
  );
  queryClient.removeQueries({ queryKey: queryKeys.team(team.slug) });
}
