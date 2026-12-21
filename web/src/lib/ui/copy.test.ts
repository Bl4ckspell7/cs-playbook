import { expect, test } from "bun:test";

import { copyText } from "./copy.js";

test("copying reports what the clipboard did", async () => {
  const written: string[] = [];
  const clipboard = {
    writeText: (text: string) => {
      written.push(text);
      return Promise.resolve();
    },
  };
  expect(await copyText("setpos 1 2 3", clipboard)).toBe("copied");
  expect(written).toEqual(["setpos 1 2 3"]);

  const refusing = { writeText: () => Promise.reject(new DOMException("denied")) };
  expect(await copyText("x", refusing)).toBe("failed");
  // An insecure page has no Clipboard API at all.
  expect(await copyText("x", undefined)).toBe("failed");
});
