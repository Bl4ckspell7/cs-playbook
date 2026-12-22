import { expect, test } from "bun:test";

import type { Team } from "./api.js";
import { currentTeam, teamHref, teamSectionHref, underSlug } from "./current.js";
import { canDelete, canManage } from "./roles.js";
import {
  aboutProblem,
  changeOf,
  follow,
  formOf,
  isDiscordInvite,
  isTag,
  linkLabelProblem,
  linkUrlProblem,
  nameProblem,
  slugProblem,
  suggestSlug,
} from "./rules.js";

test("the current space is the address's, else the last used one, else the personal one", () => {
  const foxes = { id: "1", slug: "foxes" };
  const owls = { id: "2", slug: "owls" };
  const teams = [foxes, owls];
  expect(currentTeam(teams, "owls", "1")).toBe(owls);
  expect(currentTeam(teams, undefined, "1")).toBe(foxes);
  expect(currentTeam(teams, undefined, null)).toBeUndefined();
  // A public team they aren't in, and a team they left or that was deleted.
  expect(currentTeam(teams, "strangers", "1")).toBe(foxes);
  expect(currentTeam(teams, undefined, "gone")).toBeUndefined();
  expect(currentTeam([], undefined, "1")).toBeUndefined();
});

test("the team section leads to the current team, or to all of them", () => {
  expect(teamSectionHref({ slug: "foxes" })).toBe("/s/foxes");
  expect(teamSectionHref(undefined)).toBe("/teams");
  expect(teamHref("a/b")).toBe("/s/a%2Fb");
});

test("an old address becomes the current one, on the same page", () => {
  expect(underSlug("/s/old", "new")).toBe("/s/new");
  expect(underSlug("/s/old/settings", "new")).toBe("/s/new/settings");
  expect(underSlug("/s/old/s/old", "new")).toBe("/s/new/s/old");
});

test("owners and admins manage a team, only the owner deletes it", () => {
  expect(
    ["owner", "admin", "editor", "viewer", undefined].map((r) => canManage(r as never)),
  ).toEqual([true, true, false, false, false]);
  expect(
    ["owner", "admin", "editor", "viewer", undefined].map((r) => canDelete(r as never)),
  ).toEqual([true, false, false, false, false]);
});

test("an address is suggested from the name", () => {
  expect(suggestSlug("Rotfuchs")).toBe("rotfuchs");
  expect(suggestSlug("  Füchse & Co. ")).toBe("fuechse-co");
  // The same letter written as u + combining diaeresis.
  expect(suggestSlug("Fu\u0308chse")).toBe("fuechse");
  expect(suggestSlug("Große Eulen")).toBe("grosse-eulen");
  expect(suggestSlug("Équipe Ångström Łódź")).toBe("equipe-angstroem-lodz");
  expect(suggestSlug("--x__y--")).toBe("x-y");
  expect(suggestSlug("Команда")).toBe("");
  expect(suggestSlug("")).toBe("");
  // Cut to what fits, without a hyphen left at the end.
  expect(suggestSlug(`${"a".repeat(31)} bcd`)).toBe("a".repeat(31));
  for (const name of ["Rotfuchs", "Füchse & Co.", `${"ab ".repeat(20)}`]) {
    expect(slugProblem(suggestSlug(name))).toBeUndefined();
  }
});

test("names, tags and addresses follow the server's rules", () => {
  expect(nameProblem("a")).toBe("length");
  expect(nameProblem("  a  ")).toBe("length");
  expect(nameProblem("ab")).toBeUndefined();
  expect(nameProblem("🦊".repeat(40))).toBeUndefined();
  expect(nameProblem("🦊".repeat(41))).toBe("length");
  expect(nameProblem("ab\u202ecd")).toBe("hidden");

  for (const tag of ["", " ", "RF", "rfx12"]) {
    expect(isTag(tag), tag).toBe(true);
  }
  for (const tag of ["R", "ABCDEF", "R-X", "ÄÖ"]) {
    expect(isTag(tag), tag).toBe(false);
  }

  for (const slug of ["abc", "a-b", "1-2-3", "a".repeat(32)]) {
    expect(slugProblem(slug), slug).toBeUndefined();
  }
  for (const slug of ["-abc", "abc-", "a--b", "Abc", "a_b", "a b", "füchse"]) {
    expect(slugProblem(slug), slug).toBe("chars");
  }
  expect(slugProblem("")).toBe("length");
  expect(slugProblem("ab")).toBe("length");
  expect(slugProblem("a".repeat(33))).toBe("length");
  expect(slugProblem("admin")).toBe("reserved");
});

test("about, links and Discord invites follow the server's rules", () => {
  expect(aboutProblem("Two\r\nlines")).toBeUndefined();
  expect(aboutProblem("a".repeat(1001))).toBe("length");
  expect(aboutProblem("a\u0007b")).toBe("hidden");

  expect(linkLabelProblem(" ")).toBe("length");
  expect(linkLabelProblem("a".repeat(41))).toBe("length");
  expect(linkLabelProblem("a\u2066b")).toBe("hidden");
  expect(linkLabelProblem("Website")).toBeUndefined();

  for (const url of ["https://example.com", " http://example.com/a?b#c ", "HTTPS://example.com"]) {
    expect(linkUrlProblem(url), url).toBeUndefined();
  }
  for (const url of [
    "",
    "example.com",
    "javascript:alert(1)",
    "data:text/html,x",
    "https:example.com",
    "//example.com",
    "https://",
    "https://good.example@evil.example/",
    "https://example.com/100%",
    "https://example.com/#100%",
  ]) {
    expect(linkUrlProblem(url), url).toBe("address");
  }
  expect(linkUrlProblem("https://example.com/?share=100%")).toBeUndefined();
  expect(linkUrlProblem(`https://example.com/${"a".repeat(480)}`)).toBeUndefined();
  expect(linkUrlProblem(`https://example.com/${"a".repeat(481)}`)).toBe("length");
  // Six characters each once encoded.
  expect(linkUrlProblem(`https://example.com/${"ж".repeat(100)}`)).toBe("length");

  for (const invite of [
    "",
    "https://discord.gg/abc123",
    "discord.gg/abc123",
    "https://discord.com/invite/abc-123?event=1",
  ]) {
    expect(isDiscordInvite(invite), invite).toBe(true);
  }
  for (const invite of [
    "https://discord.com/abc",
    "https://discord.gg.evil.example/abc",
    "abc123",
  ]) {
    expect(isDiscordInvite(invite), invite).toBe(false);
  }
});

const team: Team = {
  id: "1",
  slug: "foxes",
  name: "Foxes",
  tag: "FOX",
  about: "Hello",
  links: [{ label: "Site", url: "https://example.com" }],
  discordInvite: "",
  public: false,
  role: "owner",
  members: 1,
};

test("only what was edited is sent", () => {
  const before = formOf(team);
  expect(changeOf(before, formOf(team))).toEqual({});
  expect(changeOf(before, { ...before, name: " Red Foxes " })).toEqual({ name: "Red Foxes" });
  // Spaces around a text and an empty link row are no edits.
  expect(
    changeOf(before, {
      ...before,
      about: "Hello ",
      links: [...before.links, { label: " ", url: "" }],
    }),
  ).toEqual({});
  expect(changeOf(before, { ...before, links: [] })).toEqual({ links: [] });
  expect(
    changeOf(before, { ...before, links: [{ label: "Site", url: "https://example.org" }] }),
  ).toEqual({ links: [{ label: "Site", url: "https://example.org" }] });
});

test("the form follows the team, except for what is being edited", () => {
  const before = formOf(team);
  const added = [...before.links, { label: "Shop", url: "https://example.com/shop" }];
  const latest = { ...before, about: "Hello again", links: added };

  // Nothing edited: all of it follows.
  expect(follow(before, before, latest)).toEqual(latest);
  // Someone else's links come in, so saving this name doesn't take them away again.
  const renamed = { ...before, name: "Red Foxes" };
  const next = follow(before, renamed, latest);
  expect(next).toEqual({ ...latest, name: "Red Foxes" });
  expect(changeOf(latest, next)).toEqual({ name: "Red Foxes" });
  // An edited field stays as typed, also when it changed elsewhere.
  expect(follow(before, { ...before, about: "Mine" }, latest).about).toBe("Mine");
  // Links that didn't change stay the same array, so their rows keep the focus.
  const typed = { ...before, links: [...before.links, { label: "", url: "" }] };
  expect(follow(before, typed, { ...latest, links: before.links }).links).toBe(typed.links);
});
