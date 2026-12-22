import type { SignInMethods } from "./api.js";
import { recentDeadline } from "./methods.js";

// Whether this session's sign-in is recent enough for what the server asks a recent one for, such as
// removing a way to sign in. Call it while a component initialises, with the sign-in methods query.
export function useRecentSignIn(methods: { data?: SignInMethods; dataUpdatedAt: number }) {
  // The clock, so the page notices when the session stops being recent.
  let now = $state(Date.now());
  // Set when the server asked for a new sign-in: its clock decides, not this browser's.
  let refused = $state(false);

  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 15_000);
    return () => clearInterval(timer);
  });

  const recent = $derived(
    methods.data !== undefined &&
      !refused &&
      now < recentDeadline(methods.dataUpdatedAt, methods.data.recentFor),
  );
  return {
    get recent() {
      return recent;
    },
    refuse(): void {
      refused = true;
    },
  };
}
