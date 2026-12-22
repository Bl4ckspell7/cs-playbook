import { describe, expect, test } from "bun:test";

import { ApiError } from "#lib/api/client.js";
import {
  hasOtherWay,
  isLinkable,
  linkProblem,
  loginLabel,
  methodName,
  methodRefusal,
  recentDeadline,
} from "./methods.js";

describe("methods", () => {
  test("names known methods and passes others through", () => {
    expect(methodName("steam")).toBe("Steam");
    expect(methodName("password")).toBe("Password");
    expect(methodName("discord")).toBe("Discord");
    expect(methodName("later")).toBe("later");
  });

  test("shows a login by its @name, or else by its id", () => {
    const login = { subject: "123", linkedAt: "", lastUsedAt: "" };
    expect(loginLabel({ ...login, provider: "discord", handle: "robin.cs" })).toBe("@robin.cs");
    expect(loginLabel({ ...login, provider: "discord" })).toBe("123");
    expect(loginLabel({ ...login, provider: "steam" })).toBe("SteamID 123");
  });

  test("only a way in that works lets another one go", () => {
    const login = (provider: string) => ({ provider, subject: "1", linkedAt: "", lastUsedAt: "" });
    const both = {
      password: false,
      logins: [login("discord"), login("steam")],
      recentFor: 600,
    };
    expect(hasOtherWay(both, "steam", ["discord", "password", "steam"])).toBe(true);
    expect(hasOtherWay(both, "steam", ["password", "steam"])).toBe(false);
    expect(hasOtherWay(both, "discord", ["password", "steam"])).toBe(true);
    expect(hasOtherWay({ ...both, password: true }, "steam", ["password", "steam"])).toBe(true);
  });

  test("reads only the link problems the server sends", () => {
    expect(linkProblem("taken")).toBe("taken");
    expect(linkProblem("has-provider")).toBe("has-provider");
    expect(linkProblem("<script>")).toBeUndefined();
    expect(linkProblem(null)).toBeUndefined();
  });

  test("the session's time counts from the server's answer", () => {
    expect(recentDeadline(1_000_000, 600)).toBe(1_600_000);
    expect(recentDeadline(1_000_000, 0)).toBe(1_000_000);
  });

  test("only methods the settings link count as linked", () => {
    expect(isLinkable("steam")).toBe(true);
    expect(isLinkable("discord")).toBe(true);
    expect(isLinkable("Attacker's Steam account")).toBe(false);
    expect(isLinkable(null)).toBe(false);
  });

  test("tells the refusals it words apart", () => {
    const problem = (code?: string) =>
      new ApiError(403, {
        type: "about:blank",
        title: "Forbidden",
        status: 403,
        requestId: "r",
        code,
      });
    expect(methodRefusal(problem("sign-in-again"))).toBe("sign-in-again");
    expect(methodRefusal(problem("last-method"))).toBe("last-method");
    expect(methodRefusal(problem())).toBeUndefined();
    expect(methodRefusal(new Error("x"))).toBeUndefined();
  });
});
