import { createQuery } from "@tanstack/svelte-query";

import { ApiError, api, unwrap } from "#lib/api/client.js";
import type { components } from "#lib/api/schema.js";

export type InviteCheck = components["schemas"]["InviteCheck"];
export type Invite = components["schemas"]["Invite"];
export type InviteRequest = components["schemas"]["InviteRequest"];
export type CreatedInvite = components["schemas"]["CreatedInvite"];
export type PendingSignUp = components["schemas"]["PendingSignUp"];
export type SignedUp = components["schemas"]["SignedUp"];

export const queryKeys = {
  invite: (code: string) => ["invite", code] as const,
  signUp: ["sign-up"] as const,
  invites: ["admin", "invites"] as const,
};

function isStatus(error: unknown, ...statuses: number[]): boolean {
  return error instanceof ApiError && statuses.includes(error.status);
}

// Starts a sign-in; the browser then goes to the returned address.
export async function startSignIn(
  provider: string,
  request: { returnTo: string; invite?: string; hint?: string },
): Promise<string> {
  const result = await api.POST("/sign-in/{provider}", {
    params: { path: { provider } },
    body: request,
  });
  return unwrap(result).url;
}

// An invite that still works, or null.
export async function fetchInvite(code: string): Promise<InviteCheck | null> {
  try {
    return unwrap(await api.GET("/invites/{code}", { params: { path: { code } } }));
  } catch (error) {
    if (isStatus(error, 404)) {
      return null;
    }
    throw error;
  }
}

export function inviteQuery(code: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.invite(code()),
    queryFn: () => fetchInvite(code()),
  }));
}

// The sign-up waiting for this browser, or null when there is none (no sign-in cookie, or it ran
// out). A 401 here isn't a lost session, so it must not send the page to sign-in.
export async function fetchPendingSignUp(): Promise<PendingSignUp | null> {
  try {
    return unwrap(await api.GET("/sign-up"));
  } catch (error) {
    if (isStatus(error, 401, 410)) {
      return null;
    }
    throw error;
  }
}

export function pendingSignUpQuery() {
  return createQuery(() => ({
    queryKey: queryKeys.signUp,
    queryFn: fetchPendingSignUp,
    // The form fills itself from it once; a refetch would only overwrite what was typed.
    staleTime: Number.POSITIVE_INFINITY,
  }));
}

export async function signUp(username: string, displayName: string): Promise<SignedUp> {
  return unwrap(await api.POST("/sign-up", { body: { username, displayName } }));
}

export async function signOut(): Promise<void> {
  const result = await api.DELETE("/session");
  // Already signed out elsewhere: the goal is reached all the same.
  if (result.response.status !== 401) {
    unwrap(result);
  }
}

// enabled: only an admin may list them.
export function invitesQuery(enabled: () => boolean) {
  return createQuery(() => ({
    queryKey: queryKeys.invites,
    queryFn: async () => unwrap(await api.GET("/admin/invites")).invites,
    enabled: enabled(),
  }));
}

export async function createInvite(request: InviteRequest): Promise<CreatedInvite> {
  return unwrap(await api.POST("/admin/invites", { body: request }));
}

export async function revokeInvite(id: string): Promise<void> {
  unwrap(await api.DELETE("/admin/invites/{id}", { params: { path: { id } } }));
}
