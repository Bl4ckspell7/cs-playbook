import {
  type Countdown,
  pauseCountdown,
  resumeCountdown,
  startCountdown,
  timeLeft,
  type Toast,
  ToastQueue,
  toastMs,
} from "./toast.js";

// What keeps a toast on screen: the pointer resting on it, or focus inside it.
export type ToastHold = "pointer" | "focus";

class Toasts {
  current = $state<Toast | undefined>();

  #queue = new ToastQueue();
  #countdown: Countdown | undefined;
  #timer: ReturnType<typeof setTimeout> | undefined;
  #holds = new Set<ToastHold>();

  show(text: string): void {
    this.#queue.add(text);
    this.#sync();
  }

  dismiss(): void {
    if (this.current) {
      this.#queue.remove(this.current.id);
    }
    this.#sync();
  }

  hold(reason: ToastHold): void {
    this.#holds.add(reason);
    if (this.#countdown) {
      this.#countdown = pauseCountdown(this.#countdown, performance.now());
      clearTimeout(this.#timer);
    }
  }

  // Runs again only once neither the pointer nor the focus holds it.
  release(reason: ToastHold): void {
    this.#holds.delete(reason);
    if (this.#countdown && this.#holds.size === 0) {
      this.#countdown = resumeCountdown(this.#countdown, performance.now());
      this.#schedule();
    }
  }

  #sync(): void {
    const head = this.#queue.current;
    if (head?.id === this.current?.id) {
      return;
    }
    clearTimeout(this.#timer);
    // The old toast's element is gone, and with it the pointer and focus it held; the new one
    // holds itself again when they reach it.
    this.#holds.clear();
    this.current = head;
    this.#countdown = head ? startCountdown(toastMs, performance.now()) : undefined;
    this.#schedule();
  }

  #schedule(): void {
    clearTimeout(this.#timer);
    const countdown = this.#countdown;
    if (!countdown || countdown.since === null) {
      return;
    }
    this.#timer = setTimeout(() => this.dismiss(), timeLeft(countdown, performance.now()));
  }
}

export const toasts = new Toasts();
