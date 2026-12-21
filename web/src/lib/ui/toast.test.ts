import { expect, test } from "bun:test";

import {
  pauseCountdown,
  resumeCountdown,
  startCountdown,
  timeLeft,
  ToastQueue,
  toastMs,
} from "./toast.js";

test("toasts come one at a time, in order", () => {
  const queue = new ToastQueue();
  expect(queue.current).toBeUndefined();
  const first = queue.add("Saved");
  const second = queue.add("Copied");
  expect(queue.current).toEqual(first);
  queue.remove(first.id);
  expect(queue.current).toEqual(second);
  queue.remove(second.id);
  expect(queue.current).toBeUndefined();
});

test("a paused toast keeps the time it had left", () => {
  let c = startCountdown(toastMs, 1000);
  expect(timeLeft(c, 2500)).toBe(2500);
  c = pauseCountdown(c, 2500);
  // Hovered for a minute: no time passes.
  expect(timeLeft(c, 62_500)).toBe(2500);
  c = resumeCountdown(c, 62_500);
  expect(timeLeft(c, 63_500)).toBe(1500);
  expect(timeLeft(c, 70_000)).toBe(0);
  // Pausing twice or resuming a running one changes nothing.
  expect(pauseCountdown(pauseCountdown(c, 63_000), 64_000)).toEqual({
    remaining: 2000,
    since: null,
  });
  expect(resumeCountdown(c, 64_000)).toBe(c);
});
