// The rules' problems in words, one function per field; undefined when the field is fine.

import { ApiError } from "#lib/api/client.js";
import { m } from "#lib/paraglide/messages.js";

import {
  aboutProblem,
  isDiscordInvite,
  isTag,
  linkLabelProblem,
  linkUrlProblem,
  nameProblem,
  slugProblem,
} from "./rules.js";

export function nameError(name: string): string | undefined {
  const problem = nameProblem(name);
  return problem && (problem === "hidden" ? m.display_name_hidden() : m.team_name_length());
}

export function tagError(tag: string): string | undefined {
  return isTag(tag) ? undefined : m.team_tag_invalid();
}

export function slugError(slug: string): string | undefined {
  switch (slugProblem(slug)) {
    case "chars":
      return m.team_slug_chars();
    case "length":
      return m.team_slug_length();
    case "reserved":
      return m.team_slug_reserved();
    case undefined:
      return undefined;
  }
}

export function aboutError(about: string): string | undefined {
  const problem = aboutProblem(about);
  return problem && (problem === "hidden" ? m.team_text_hidden() : m.team_about_length());
}

export function linkLabelError(label: string): string | undefined {
  const problem = linkLabelProblem(label);
  return problem && (problem === "hidden" ? m.team_text_hidden() : m.team_link_label_length());
}

export function linkUrlError(url: string): string | undefined {
  const problem = linkUrlProblem(url);
  return problem && (problem === "length" ? m.team_link_url_length() : m.team_link_url_invalid());
}

export function discordError(invite: string): string | undefined {
  return isDiscordInvite(invite) ? undefined : m.team_discord_invalid();
}

// The server's reason, as its code.
export function refusalCode(error: unknown): string | undefined {
  return error instanceof ApiError ? error.problem?.code : undefined;
}

// What the server had against the address, if that is why it refused.
export function slugRefusal(error: unknown): string | undefined {
  switch (refusalCode(error)) {
    case "slug-taken":
      return m.team_slug_taken();
    case "slug-reserved":
      return m.team_slug_reserved();
    default:
      return undefined;
  }
}
