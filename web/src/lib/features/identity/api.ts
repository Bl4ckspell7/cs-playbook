import { createQuery } from "@tanstack/svelte-query";

import { type Account, ApiError, api, unwrap } from "#lib/api/client.js";
import type { components } from "#lib/api/schema.js";

export type InviteCheck = components["schemas"]["InviteCheck"];
export type Invite = components["schemas"]["Invite"];
export type InviteRequest = components["schemas"]["InviteRequest"];
export type CreatedInvite = components["schemas"]["CreatedInvite"];
export type PendingSignUp = components["schemas"]["PendingSignUp"];
export type SignedUp = components["schemas"]["SignedUp"];
export type PasswordSet = components["schemas"]["PasswordSet"];
export type Recovered = components["schemas"]["Recovered"];
export type PasswordResetCheck = components["schemas"]["PasswordResetCheck"];
export type SignInMethods = components["schemas"]["SignInMethods"];

export const queryKeys = {
  invite: (code: string) => ["invite", code] as const,
  signUp: ["sign-up"] as const,
  invites: ["admin", "invites"] as const,
  passwordReset: (token: string) => ["password-reset", token] as const,
  signInMethods: ["sign-in-methods"] as const,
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

export async function signInWithPassword(username: string, password: string): Promise<Account> {
  return unwrap(await api.POST("/session", { body: { username, password } })).account;
}

// Creates an account with a password through an invite; the answer carries its recovery codes.
export async function createAccount(
  code: string,
  body: { username: string; displayName: string; password: string },
): Promise<PasswordSet> {
  return unwrap(await api.POST("/invites/{code}/accounts", { params: { path: { code } }, body }));
}

export async function recoverPassword(body: {
  username: string;
  code: string;
  password: string;
}): Promise<Recovered> {
  return unwrap(await api.POST("/password-recovery", { body }));
}

// A reset link that still works, or null.
export async function checkPasswordReset(token: string): Promise<PasswordResetCheck | null> {
  try {
    return unwrap(await api.POST("/password-reset/check", { body: { token } }));
  } catch (error) {
    if (isStatus(error, 400, 410)) {
      return null;
    }
    throw error;
  }
}

export function passwordResetQuery(token: () => string) {
  return createQuery(() => ({
    queryKey: queryKeys.passwordReset(token()),
    queryFn: () => checkPasswordReset(token()),
    enabled: token() !== "",
    // Using the link ends it: a refetch would only show the page as invalid.
    staleTime: Number.POSITIVE_INFINITY,
  }));
}

export async function resetPassword(token: string, password: string): Promise<PasswordSet> {
  return unwrap(await api.POST("/password-reset", { body: { token, password } }));
}

// enabled: only for someone signed in.
export function signInMethodsQuery(enabled: () => boolean) {
  return createQuery(() => ({
    queryKey: queryKeys.signInMethods,
    queryFn: async () => unwrap(await api.GET("/me/sign-in-methods")),
    enabled: enabled(),
  }));
}

// Starts linking a sign-in method; the browser then goes to the returned address and comes back to
// the settings.
export async function linkSignInMethod(provider: string): Promise<string> {
  const result = await api.POST("/me/sign-in-methods/{provider}", {
    params: { path: { provider } },
    body: {},
  });
  return unwrap(result).url;
}

export async function unlinkSignInMethod(provider: string): Promise<void> {
  unwrap(await api.DELETE("/me/sign-in-methods/{provider}", { params: { path: { provider } } }));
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
