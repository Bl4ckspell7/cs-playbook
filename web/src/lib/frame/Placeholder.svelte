<script lang="ts">
  import { m } from "#lib/paraglide/messages.js";

  // A section whose screens come in a later milestone.
  let { title }: { title: string } = $props();
</script>

<svelte:head>
  <title>{title} · cs-playbook</title>
</svelte:head>

<h1 class="text-ink text-xl font-semibold">{title}</h1>
<p class="text-md text-ink-muted mt-2 max-w-[72ch]">{m.placeholder_body()}</p>
