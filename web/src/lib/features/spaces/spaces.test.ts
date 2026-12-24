import { expect, test } from "bun:test";

import type { Team } from "./api.js";
import { currentTeam, teamHref, teamSectionHref, underSlug } from "./current.js";
import {
  changedDetails,
  connectCommand,
  followDetails,
  isServer,
  isServerPassword,
  isVoice,
} from "./details.js";
import { canDelete, canManage, rolesFor } from "./roles.js";
import {
  alsoChanged,
  changeOfPlace,
  followPlace,
  formOfPlace,
  isPlayerName,
  isRole,
  noAccount,
  nobody,
  withRole,
} from "./roster.js";
import {
  aboutProblem,
  changeOf,
  follow,
  formOf,
  inviteCode,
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

test("the owner changes everyone else, admins only editors and viewers", () => {
  const all = ["owner", "admin", "editor", "viewer"] as const;
  const changes = (by: (typeof all)[number] | undefined) =>
    all.filter((member) => rolesFor(by, member).length > 0);
  expect(changes("owner")).toEqual(["admin", "editor", "viewer"]);
  expect(changes("admin")).toEqual(["editor", "viewer"]);
  expect(changes("editor")).toEqual([]);
  expect(changes("viewer")).toEqual([]);
  expect(changes(undefined)).toEqual([]);
  expect(rolesFor("owner", "viewer")).toEqual(["admin", "editor", "viewer"]);
  expect(rolesFor("admin", "viewer")).toEqual(["editor", "viewer"]);
});

test("the code comes out of a team invite's link", () => {
  const code = "Zk3_x-9aQw7Lr0Ty5Ub2Ve";
  for (const link of [
    `https://cs.example.org/teams/join#${code}`,
    ` https://cs.example.org/teams/join/?utm_source=chat#${code} `,
    `cs.example.org/teams/join#${code}`,
    `localhost:5173/teams/join#${code}`,
    `/teams/join#${code}`,
    code,
  ]) {
    expect(inviteCode(link)).toBe(code);
  }
  for (const other of [
    "",
    "https://cs.example.org/teams/join",
    `https://cs.example.org/join#${code}`,
    `https://cs.example.org/reset#${code}`,
    `https://cs.example.org/teams/join#${code}x`,
    `https://cs.example.org/teams/join#${code.slice(1)}`,
    "https://discord.gg/abc123",
  ]) {
    expect(inviteCode(other)).toBeUndefined();
  }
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
  acceptsRequests: false,
  requested: false,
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

test("the connect command, with and without a password", () => {
  const details = { server: "203.0.113.10:27015", serverPassword: "", voice: "x" };
  expect(connectCommand(details)).toBe("connect 203.0.113.10:27015");
  expect(connectCommand({ ...details, serverPassword: "sample-pass" })).toBe(
    'connect 203.0.113.10:27015; password "sample-pass"',
  );
});

test("addresses and passwords can't carry another console command", () => {
  for (const ok of [
    "",
    " 203.0.113.10:27015 ",
    "cs.example.org",
    "2001:db8::1",
    "[2001:db8::1]:27015",
    "::1",
  ]) {
    expect(isServer(ok)).toBe(true);
  }
  for (const bad of [
    "203.0.113.10; quit",
    "a.example:27015;quit",
    "a b",
    "http://a.example",
    "a.example:",
    "connect 203.0.113.10",
    'a"b',
  ]) {
    expect(isServer(bad)).toBe(false);
  }
  expect(isServerPassword("")).toBe(true);
  expect(isServerPassword("sample-pass_1!")).toBe(true);
  for (const bad of ["a;b", "a b", 'a"b', "a'b", "a`b", "pässwort", "x".repeat(65)]) {
    expect(isServerPassword(bad)).toBe(false);
  }
  expect(isVoice("ä".repeat(500))).toBe(true);
  expect(isVoice("ä".repeat(501))).toBe(false);
});

test("the details form sends what changed and follows someone else's change", () => {
  const before = { server: "a.example", serverPassword: "old", voice: "" };
  const form = { ...before, voice: "Mumble" };
  expect(changedDetails(before, form)).toEqual({ voice: "Mumble" });
  expect(changedDetails(before, before)).toEqual({});
  expect(followDetails(before, form, { ...before, serverPassword: "new" })).toEqual({
    server: "a.example",
    serverPassword: "new",
    voice: "Mumble",
  });
});

test("a roster place becomes a form and back", () => {
  const member = {
    number: 1,
    colour: "blue",
    account: "id-1",
    username: "kesh",
    name: "Kesh",
    roles: ["IGL"],
  } as const;
  const places = [
    { ...member, roles: [...member.roles] },
    { number: 2, colour: "green", name: "Stand-in", roles: [] },
    { number: 3, colour: "yellow", roles: [] },
  ] as const;
  const forms = places.map((p) => formOfPlace({ ...p, roles: [...p.roles] }));
  expect(forms.map((f) => f.player)).toEqual(["id-1", noAccount, nobody]);
  const empty = { player: nobody, name: "", colour: "purple", roles: [] } as const;
  expect(forms.map((f) => changeOfPlace({ ...empty, roles: [] }, f))).toEqual([
    { colour: "blue", roles: ["IGL"], player: { account: "id-1" } },
    { colour: "green", player: { name: "Stand-in" } },
    { colour: "yellow" },
  ]);
  expect(forms.map((f) => changeOfPlace(f, f))).toEqual([{}, {}, {}]);
  expect(changeOfPlace(forms[1] ?? { ...empty, roles: [] }, { ...empty, roles: [] })).toEqual({
    colour: "purple",
    player: {},
  });
  // The name of a member never becomes that of someone without an account.
  expect(forms[0]?.name).toBe("");

  const all = places.map((p) => ({ ...p, roles: [...p.roles] }));
  const third = { player: "id-1", name: "", colour: "green", roles: [] } as const;
  const also = alsoChanged(all, 3, { ...third, roles: [] });
  expect([also.left?.number, also.swapped?.number]).toEqual([1, 2]);
  const same = alsoChanged(all, 1, formOfPlace(all[0] as (typeof all)[0]));
  expect([same.left, same.swapped]).toEqual([undefined, undefined]);
});

test("a place that changes while it's edited: the edits stay, the rest follows", () => {
  const before = { player: "id-1", name: "", colour: "blue", roles: ["IGL"] } as const;
  const form = { ...before, roles: ["IGL", "AWP"] };
  const latest = { player: noAccount, name: "Stand-in", colour: "green", roles: [] } as const;
  const next = followPlace({ ...before, roles: ["IGL"] }, form, { ...latest, roles: [] });
  expect(next).toEqual({ ...latest, roles: ["IGL", "AWP"] });
  expect(changeOfPlace({ ...latest, roles: [] }, next)).toEqual({ roles: ["IGL", "AWP"] });
});

test("in-game roles: the suggested spelling, no doubles, at most three", () => {
  expect(withRole([], " awp ")).toEqual(["AWP"]);
  expect(withRole(["AWP"], "awp")).toEqual(["AWP"]);
  expect(withRole(["coach"], "Coach")).toEqual(["coach"]);
  expect(withRole(["a", "b", "c"], "d")).toEqual(["a", "b", "c"]);
  expect([isRole(""), isRole("x".repeat(20)), isRole("x".repeat(21))]).toEqual([
    false,
    true,
    false,
  ]);
  expect([isPlayerName(" "), isPlayerName("x".repeat(32)), isPlayerName("x".repeat(33))]).toEqual([
    false,
    true,
    false,
  ]);
});
