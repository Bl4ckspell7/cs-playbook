<script lang="ts">
  import { ApiError } from "#lib/api/client.js";
  import { metaQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { startSignIn } from "./api.js";
  import Notice from "./Notice.svelte";

  // invite: the code of the invite page this sits on, so a new person can sign up.
  let { returnTo, invite }: { returnTo: string; invite?: string } = $props();

  const meta = metaQuery();
  const methods = $derived(meta.data?.signInMethods ?? []);

  let name = $state("");
  let nameError = $state<string>();
  let error = $state<string>();
  let busy = $state(false);

  async function start(provider: string, hint?: string): Promise<void> {
    busy = true;
    error = undefined;
    try {
      // The provider's page, or straight back to the callback; the server set the sign-in cookie.
      location.assign(await startSignIn(provider, { returnTo, invite, hint }));
    } catch (e) {
      error =
        e instanceof ApiError && e.status === 410
          ? m.sign_in_problem_invite()
          : m.sign_in_failed_start();
      busy = false;
    }
  }

  function startDev(event: SubmitEvent): void {
    event.preventDefault();
    nameError = name.trim() === "" ? m.sign_in_dev_name_missing() : undefined;
    if (!nameError) {
      void start("dev", name);
    }
  }
</script>

{#if meta.isPending}
  <div aria-busy="true" class="flex flex-col gap-3">
    <span class="sr-only">{m.loading()}</span>
    <Skeleton class="h-11 w-full" />
    <Skeleton class="h-11 w-full" />
  </div>
{:else if meta.isError}
  <Notice>{m.about_unavailable()}</Notice>
{:else if methods.length === 0}
  <Notice tone="info">{m.sign_in_none()}</Notice>
{:else}
  <section aria-label={m.sign_in_methods()} class="flex flex-col gap-4">
    {#if methods.includes("dev")}
      <form onsubmit={startDev} novalidate class="flex flex-col gap-3">
        <TextField
          label={m.sign_in_dev_name()}
          hint={m.sign_in_dev_hint()}
          error={nameError}
          bind:value={name}
          autocomplete="off"
          maxlength={64}
        />
        <Button type="submit" variant="primary" class="w-full" disabled={busy}>
          {m.sign_in_continue()}
        </Button>
      </form>
    {/if}
    {#if error}
      <Notice>{error}</Notice>
    {/if}
  </section>
{/if}
