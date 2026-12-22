import { expect, test } from "bun:test";
import { QueryClient, QueryObserver } from "@tanstack/svelte-query";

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

test("the frame's spaces start over for the next account, and go when signing out", async () => {
  const client = new QueryClient();
  const answers = [["old team"], ["new team"]];
  // Watched, as the frame does on every page.
  const observer = new QueryObserver(client, {
    queryKey: ["spaces"],
    queryFn: () => answers.shift(),
  });
  const seen: unknown[] = [];
  const stop = observer.subscribe((r) => seen.push(r.data));
  await client.refetchQueries({ queryKey: ["spaces"] });
  expect(observer.getCurrentResult().data).toEqual(["old team"]);

  seen.length = 0;
  switchAccount(client, { id: "b", username: "new", displayName: "New", admin: false });
  await Bun.sleep(1);
  expect(seen[0]).toBeUndefined();
  expect(observer.getCurrentResult().data).toEqual(["new team"]);

  switchAccount(client, null);
  expect(client.getQueryData(["spaces"])).toBeUndefined();
  stop();
});
