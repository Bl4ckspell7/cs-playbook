<script lang="ts">
  import { page } from "$app/state";
  import { m } from "#lib/paraglide/messages.js";

  const notFound = $derived(page.status === 404);
  const title = $derived(notFound ? m.not_found_title() : m.error_title());
</script>

<svelte:head>
  <title>{title} · cs-playbook</title>
</svelte:head>

<p class="text-2xs tracking-label text-ink-muted font-mono uppercase">{page.status}</p>
<h1 class="text-ink mt-1 text-xl font-semibold">{title}</h1>
<p class="text-md text-ink-muted mt-2">{notFound ? m.not_found_body() : m.error_body()}</p>
<a
  href="/"
  class="border-line-control text-ink hover:bg-raised mt-6 inline-flex h-9 items-center border px-3 text-base font-semibold"
>
  {m.go_home()}
</a>
