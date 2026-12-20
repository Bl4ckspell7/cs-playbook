<script lang="ts">
  import { page } from "$app/state";
  import { safeReturnTo } from "#lib/api/auth.js";
  import { m } from "#lib/paraglide/messages.js";

  // Kept for the sign-in flow of the identity module; validated so it can only lead back here.
  const returnTo = $derived(safeReturnTo(page.url.searchParams.get("returnTo")));
</script>

<svelte:head>
  <title>{m.sign_in()} · cs-playbook</title>
</svelte:head>

<h1 class="text-ink text-xl font-semibold">{m.sign_in()}</h1>
<p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.sign_in_soon()}</p>
<a
  href={returnTo}
  class="border-line-control text-ink hover:bg-raised mt-6 inline-flex h-9 items-center border px-3 text-base font-semibold"
>
  {m.sign_in_back()}
</a>
