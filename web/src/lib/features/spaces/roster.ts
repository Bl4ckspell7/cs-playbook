// Editing a place on the roster, as the server does it (backend/internal/modules/spaces/app/roster.go).

import type { RosterPlace, RosterPlaceChange } from "./api.js";

// As players write them, in every language.
export const suggestedRoles = ["IGL", "Entry", "AWP", "Support", "Lurker", "Anchor"] as const;

export const rolesMax = 3;
const roleMax = 20;
const nameMax = 32;

// What the select shows besides the members, whose value is their account's id.
export const nobody = "nobody";
export const noAccount = "no-account";

export interface PlaceForm {
  player: string;
  name: string; // for noAccount
  colour: RosterPlace["colour"];
  roles: string[];
}

export function formOfPlace(place: RosterPlace): PlaceForm {
  return {
    player: place.account ?? (place.name === undefined ? nobody : noAccount),
    name: place.account === undefined ? (place.name ?? "") : "",
    colour: place.colour,
    roles: [...place.roles],
  };
}

function playerOf(form: PlaceForm): NonNullable<RosterPlaceChange["player"]> {
  switch (form.player) {
    case nobody:
      return {};
    case noAccount:
      return { name: form.name.trim() };
    default:
      return { account: form.player };
  }
}

const samePlayer = (a: PlaceForm, b: PlaceForm): boolean =>
  a.player === b.player && (a.player !== noAccount || a.name.trim() === b.name.trim());

const sameRoles = (a: readonly string[], b: readonly string[]): boolean =>
  a.length === b.length && a.every((role, i) => role === b[i]);

// Only what differs from `before`: two people who change different things must not undo each other.
export function changeOfPlace(before: PlaceForm, form: PlaceForm): RosterPlaceChange {
  return {
    ...(samePlayer(before, form) ? {} : { player: playerOf(form) }),
    ...(before.colour === form.colour ? {} : { colour: form.colour }),
    ...(sameRoles(before.roles, form.roles) ? {} : { roles: form.roles }),
  };
}

// The form once the place is `latest`: what was edited since `before` stays, the rest follows.
export function followPlace(before: PlaceForm, form: PlaceForm, latest: PlaceForm): PlaceForm {
  const player = samePlayer(before, form) ? latest : form;
  return {
    player: player.player,
    name: player.name,
    colour: before.colour === form.colour ? latest.colour : form.colour,
    roles: sameRoles(before.roles, form.roles) ? latest.roles : form.roles,
  };
}

export function isPlayerName(name: string): boolean {
  const length = [...name.trim()].length;
  return length >= 1 && length <= nameMax;
}

export function isRole(role: string): boolean {
  const length = [...role.trim()].length;
  return length >= 1 && length <= roleMax;
}

const same = (a: string, b: string): boolean => a.toLowerCase() === b.toLowerCase();

// The roles with one more, spelled as suggested where it is one of those. The same ones when it is
// there already or no more fit.
export function withRole(roles: readonly string[], role: string): string[] {
  const added = suggestedRoles.find((s) => same(s, role.trim())) ?? role.trim();
  return roles.length >= rolesMax || roles.some((r) => same(r, added))
    ? [...roles]
    : [...roles, added];
}

// The other place that changes along with place `number`: the one the player leaves, and the one that
// swaps colours.
export function alsoChanged(
  places: readonly RosterPlace[],
  number: number,
  form: PlaceForm,
): { left?: RosterPlace | undefined; swapped?: RosterPlace | undefined } {
  const others = places.filter((p) => p.number !== number);
  return {
    left: others.find((p) => p.account !== undefined && p.account === form.player),
    swapped: others.find((p) => p.colour === form.colour),
  };
}
