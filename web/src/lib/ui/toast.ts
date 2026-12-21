// Handoff 05: a toast stays 4 s, paused while hovered or focused.
export const toastMs = 4000;

export interface Toast {
  id: number;
  text: string;
}

// First in, first shown: one toast at a time.
export class ToastQueue {
  #items: Toast[] = [];
  #nextId = 1;

  add(text: string): Toast {
    const toast = { id: this.#nextId++, text };
    this.#items.push(toast);
    return toast;
  }

  get current(): Toast | undefined {
    return this.#items[0];
  }

  remove(id: number): void {
    this.#items = this.#items.filter((t) => t.id !== id);
  }
}

// Time left on a toast that can pause. `since` is when it last started running, null while paused.
export interface Countdown {
  remaining: number;
  since: number | null;
}

export function startCountdown(ms: number, now: number): Countdown {
  return { remaining: ms, since: now };
}

export function timeLeft(countdown: Countdown, now: number): number {
  if (countdown.since === null) {
    return countdown.remaining;
  }
  return Math.max(0, countdown.remaining - (now - countdown.since));
}

export function pauseCountdown(countdown: Countdown, now: number): Countdown {
  return { remaining: timeLeft(countdown, now), since: null };
}

export function resumeCountdown(countdown: Countdown, now: number): Countdown {
  return countdown.since === null ? { remaining: countdown.remaining, since: now } : countdown;
}
