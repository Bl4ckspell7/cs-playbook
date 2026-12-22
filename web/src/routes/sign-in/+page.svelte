<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { safeReturnTo } from "#lib/api/auth.js";
  import { meQuery } from "#lib/api/queries.js";
  import stackedOnDark from "#lib/brand/cs-playbook-stacked-on-dark.svg";
  import stackedOnLight from "#lib/brand/cs-playbook-stacked-on-light.svg";
  import { type SignInProblem, signInProblem } from "#lib/features/identity/invites.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import SignInMethods from "#lib/features/identity/SignInMethods.svelte";
  import { m } from "#lib/paraglide/messages.js";

  // Validated so it can only lead back to this site.
  const returnTo = $derived(safeReturnTo(page.url.searchParams.get("returnTo")));
  const problem = $derived(signInProblem(page.url.searchParams.get("problem")));
  const problemText: Record<SignInProblem, () => string> = {
    "no-account": () => m.sign_in_problem_no_account(),
    invite: () => m.sign_in_problem_invite(),
    expired: () => m.sign_in_problem_expired(),
    failed: () => m.sign_in_problem_failed(),
  };

  // ?again=1: someone signed in signs in anew, as changing the ways to sign in asks.
  const again = $derived(page.url.searchParams.get("again") === "1");
  const goOn = () => void goto(returnTo, { replaceState: true });

  // Signed in already: on to where the visitor wanted to go, unless a sign-in just failed here.
  const me = meQuery();
  $effect(() => {
    if (me.data && !again && !problem) {
      goOn();
    }
  });
</script>

<svelte:head>
  <title>{m.sign_in()} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  <!-- The stacked lockup (handoff 08) is centred, so its heading is too. -->
  <div class="flex flex-col items-center gap-6 text-center">
    <img src={stackedOnDark} alt="" class="hidden h-auto w-36 dark:block" />
    <img src={stackedOnLight} alt="" class="h-auto w-36 dark:hidden" />
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.sign_in()}</h1>
      <p class="text-md text-ink-muted mt-1">{m.sign_in_tagline()}</p>
    </div>
  </div>
  {#if problem}
    <Notice>{problemText[problem]()}</Notice>
  {:else if again}
    <Notice tone="info">{m.sign_in_again_note()}</Notice>
  {/if}
  <SignInMethods {returnTo} onsignedin={again ? goOn : undefined} />
</div>
