import { expect, test } from "bun:test";
import { QueryClient } from "@tanstack/svelte-query";

import { switchAccount } from "./session.js";

test("switching accounts keeps only what everyone may see", () => {
  const client = new QueryClient();
  client.setQueryData(["me"], { id: "a", username: "old", displayName: "Old", admin: true });
  client.setQueryData(["admin", "invites"], [{ id: "secret" }]);
  client.setQueryData(["meta"], { version: "1" });
  client.setQueryData(["invite", "code"], { grantsAdmin: false });
  client.setQueryData(["password-reset", "token"], { username: "x" });

  const next = { id: "b", username: "new", displayName: "New", admin: false };
  switchAccount(client, next);

  expect(client.getQueryData(["me"])).toEqual(next);
  expect(client.getQueryData(["admin", "invites"])).toBeUndefined();
  expect(client.getQueryData(["meta"])).toEqual({ version: "1" });
  expect(client.getQueryData(["invite", "code"])).toBeDefined();
  expect(client.getQueryData(["password-reset", "token"])).toBeDefined();

  switchAccount(client, null);
  expect(client.getQueryData(["me"])).toBeNull();
});
