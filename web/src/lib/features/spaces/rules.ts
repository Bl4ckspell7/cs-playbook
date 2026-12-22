// The server's rules for teams (backend/internal/modules/spaces/domain), checked in the browser too
// so the form can answer in the page's language. The server still decides.

import type { Team, TeamChange, TeamLink } from "./api.js";

export const linksMax = 10;

const nameMax = 40;
const slugMax = 32;
const aboutMax = 1000;
const labelMax = 40;
const urlMax = 500;

export type NameProblem = "length" | "hidden";
export type SlugProblem = "chars" | "length" | "reserved";
export type AboutProblem = "length" | "hidden";
export type LinkLabelProblem = "length" | "hidden";
export type LinkUrlProblem = "address" | "length";

// Control characters and the bidirectional overrides and isolates, which can make a text read as
// another.
// oxlint-disable-next-line no-control-regex -- matching control characters is the point
const hidden = /[\u0000-\u001f\u007f-\u009f\u202a-\u202e\u2066-\u2069]/u;

// Characters as the server counts them: code points, not UTF-16 units.
function count(text: string): number {
  return [...text].length;
}

export function nameProblem(name: string): NameProblem | undefined {
  const trimmed = name.trim();
  if (hidden.test(trimmed)) {
    return "hidden";
  }
  return count(trimmed) < 2 || count(trimmed) > nameMax ? "length" : undefined;
}

export function isTag(tag: string): boolean {
  return /^(?:[A-Za-z0-9]{2,5})?$/.test(tag.trim());
}

const reserved = new Set([
  "admin",
  "administrator",
  "cs-playbook",
  "csplaybook",
  "deleted",
  "moderator",
  "official",
  "root",
  "staff",
  "support",
  "system",
]);

export function slugProblem(slug: string): SlugProblem | undefined {
  if (slug !== "" && !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug)) {
    return "chars";
  }
  if (slug.length < 3 || slug.length > slugMax) {
    return "length";
  }
  return reserved.has(slug) ? "reserved" : undefined;
}

export function aboutProblem(about: string): AboutProblem | undefined {
  const trimmed = about.trim().replaceAll("\r\n", "\n");
  if (hidden.test(trimmed.replaceAll("\n", ""))) {
    return "hidden";
  }
  return count(trimmed) > aboutMax ? "length" : undefined;
}

export function linkLabelProblem(label: string): LinkLabelProblem | undefined {
  const trimmed = label.trim();
  if (hidden.test(trimmed)) {
    return "hidden";
  }
  return count(trimmed) < 1 || count(trimmed) > labelMax ? "length" : undefined;
}

// URL.parse, which older browsers lack.
export function parseUrl(raw: string): URL | undefined {
  try {
    return new URL(raw);
  } catch {
    return undefined;
  }
}

// Web addresses only, and none with a user name in front of the host.
export function linkUrlProblem(raw: string): LinkUrlProblem | undefined {
  const trimmed = raw.trim();
  const url = /^https?:\/\//i.test(trimmed) ? parseUrl(trimmed) : undefined;
  if (!url || url.username !== "" || url.password !== "") {
    return "address";
  }
  // The server refuses a % that starts no escape, except in the query.
  if (/%(?![0-9a-f]{2})/i.test(url.href.replace(url.search, ""))) {
    return "address";
  }
  // Encoded, as the server measures it.
  return url.href.length > urlMax ? "length" : undefined;
}

export function isDiscordInvite(invite: string): boolean {
  return /^(?:(?:https?:\/\/)?(?:www\.)?(?:discord\.gg|(?:discord|discordapp)\.com\/invite)\/[A-Za-z0-9-]{2,32}\/?(?:\?.*)?)?$/.test(
    invite.trim(),
  );
}

const spelledOut: Record<string, string> = { ä: "ae", ö: "oe", ü: "ue", ß: "ss", ø: "o", ł: "l" };

// An address made from a team's name: "Füchse & Co." → "fuechse-co". Empty when nothing of the name
// fits into one.
export function suggestSlug(name: string): string {
  return name
    .toLowerCase()
    .normalize("NFC")
    .replaceAll(/[äöüßøł]/g, (c) => spelledOut[c] ?? c)
    .normalize("NFKD")
    .replaceAll(/\p{M}/gu, "")
    .replaceAll(/[^a-z0-9]+/g, "-")
    .replace(/^-/, "")
    .slice(0, slugMax)
    .replace(/-$/, "");
}

// The code in a team invite's link, or a code on its own. undefined for anything else, such as an
// invite to the site, whose link looks alike.
export function inviteCode(raw: string): string | undefined {
  return /(?:^|\/teams\/join\/?(?:\?[^#]*)?#)([A-Za-z0-9_-]{22})$/.exec(raw.trim())?.[1];
}

// What the settings form edits.
export type TeamForm = Required<Omit<TeamChange, "public" | "acceptsRequests">>;

export function formOf(team: Team): TeamForm {
  const { name, tag, slug, about, links, discordInvite } = team;
  return { name, tag, slug, about, links: links.map((l) => ({ ...l })), discordInvite };
}

function sameLinks(a: readonly TeamLink[], b: readonly TeamLink[]): boolean {
  return a.length === b.length && a.every((l, i) => l.label === b[i]?.label && l.url === b[i]?.url);
}

const textFields = ["name", "tag", "slug", "about", "discordInvite"] as const;

// The form as it is sent: without spaces around the texts and without empty link rows.
export function tidy(form: TeamForm): TeamForm {
  return {
    name: form.name.trim(),
    tag: form.tag.trim(),
    slug: form.slug.trim().toLowerCase(),
    about: form.about.trim(),
    discordInvite: form.discordInvite.trim(),
    links: form.links
      .map((l) => ({ label: l.label.trim(), url: l.url.trim() }))
      .filter((l) => l.label !== "" || l.url !== ""),
  };
}

// Only the fields that differ from what the form was filled with: two people who edit different
// fields must not undo each other's change.
export function changeOf(before: TeamForm, form: TeamForm): TeamChange {
  const change: TeamChange = {};
  const now = tidy(form);
  for (const field of textFields) {
    if (now[field] !== before[field]) {
      change[field] = now[field];
    }
  }
  if (!sameLinks(now.links, before.links)) {
    change.links = now.links;
  }
  return change;
}

// The form once the team is `latest`: what was edited since `before` stays, the rest follows. The
// links stay the same array when they do.
export function follow(before: TeamForm, form: TeamForm, latest: TeamForm): TeamForm {
  const edited = changeOf(before, form);
  const next = { ...form };
  for (const field of textFields) {
    if (edited[field] === undefined) {
      next[field] = latest[field];
    }
  }
  if (edited.links === undefined && !sameLinks(latest.links, before.links)) {
    next.links = latest.links;
  }
  return next;
}
