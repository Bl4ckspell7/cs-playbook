import { describe, expect, test } from "bun:test";

import { ApiError } from "#lib/api/client.js";
import { isLinkable, linkProblem, methodName, methodRefusal, recentDeadline } from "./methods.js";

describe("methods", () => {
  test("names known methods and passes others through", () => {
    expect(methodName("steam")).toBe("Steam");
    expect(methodName("password")).toBe("Password");
    expect(methodName("discord")).toBe("discord");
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
