<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { ApiError } from "#lib/api/client.js";
  import { metaQuery } from "#lib/api/queries.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextField from "#lib/ui/TextField.svelte";
  import { signInWithPassword, startSignIn } from "./api.js";
  import Notice from "./Notice.svelte";
  import { waitOf } from "./password.js";
  import { switchAccount } from "./session.js";
  import { waitText } from "./wording.js";

  // invite: the code of the invite page this sits on, so a new person can sign up. onsignedin: what
  // follows a sign-in in the page; without it, the page goes on once it sees the account.
  let {
    returnTo,
    invite,
    onsignedin,
  }: { returnTo: string; invite?: string; onsignedin?: () => void } = $props();

  const meta = metaQuery();
  const queryClient = useQueryClient();
  const methods = $derived(meta.data?.signInMethods ?? []);
  const steam = $derived(methods.includes("steam"));
  const discord = $derived(methods.includes("discord"));
  const password = $derived(methods.includes("password"));
  const dev = $derived(methods.includes("dev"));

  let name = $state("");
  let nameError = $state<string>();
  let username = $state("");
  let usernameError = $state<string>();
  let secret = $state("");
  let secretError = $state<string>();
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

  async function signIn(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    usernameError = username.trim() === "" ? m.username_missing() : undefined;
    secretError = secret === "" ? m.password_missing() : undefined;
    error = undefined;
    if (usernameError || secretError) {
      await tick();
      document.querySelector<HTMLElement>("#password-sign-in [aria-invalid='true']")?.focus();
      return;
    }
    busy = true;
    try {
      switchAccount(queryClient, await signInWithPassword(username.trim(), secret));
      onsignedin?.();
    } catch (e) {
      const wait = waitOf(e);
      error = wait
        ? waitText(wait)
        : e instanceof ApiError && e.status === 401
          ? m.sign_in_wrong()
          : m.sign_in_failed();
      busy = false;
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
  <section aria-label={m.sign_in_methods()} class="flex flex-col gap-6">
    {#if steam}
      <!-- Handoff 04: Steam is the one primary action. -->
      <div class="flex flex-col gap-3">
        <Button variant="primary" class="w-full" disabled={busy} onclick={() => start("steam")}>
          {m.sign_in_steam()}
        </Button>
        {#if discord}
          <Button class="w-full" disabled={busy} onclick={() => start("discord")}>
            {m.sign_in_discord()}
          </Button>
        {/if}
      </div>
      {#if password}
        <div class="text-ink-muted flex items-center gap-3 text-sm">
          <span aria-hidden="true" class="bg-line h-px flex-1"></span>
          {m.sign_in_or()}
          <span aria-hidden="true" class="bg-line h-px flex-1"></span>
        </div>
      {/if}
    {/if}
    {#if password && invite !== undefined}
      <Button
        href="/join/{encodeURIComponent(invite)}/password"
        variant={steam ? "outline" : "primary"}
        class="w-full"
      >
        {m.sign_up_with_password()}
      </Button>
    {:else if password}
      <form id="password-sign-in" onsubmit={signIn} novalidate class="flex flex-col gap-3">
        <TextField
          label={m.sign_up_username()}
          error={usernameError}
          bind:value={username}
          autocomplete="username"
          autocapitalize="none"
          spellcheck={false}
          maxlength={64}
        />
        <PasswordField
          label={m.password()}
          error={secretError}
          bind:value={secret}
          autocomplete="current-password"
          maxlength={1024}
        />
        <Button
          type="submit"
          variant={steam ? "outline" : "primary"}
          class="w-full"
          disabled={busy}
        >
          {m.sign_in()}
        </Button>
        <a
          href="/recover?returnTo={encodeURIComponent(returnTo)}"
          class="text-ink self-start text-base underline underline-offset-2"
        >
          {m.sign_in_forgot()}
        </a>
      </form>
    {/if}
    {#if error}
      <Notice>{error}</Notice>
    {/if}
    {#if dev}
      <form onsubmit={startDev} novalidate class="flex flex-col gap-3">
        {#if password || steam}
          <h2 class="text-ink-muted text-sm font-medium">{m.sign_in_other()}</h2>
        {/if}
        <TextField
          label={m.sign_in_dev_name()}
          hint={m.sign_in_dev_hint()}
          error={nameError}
          bind:value={name}
          autocomplete="off"
          maxlength={64}
        />
        <Button
          type="submit"
          variant={password || steam ? "outline" : "primary"}
          class="w-full"
          disabled={busy}
        >
          {m.sign_in_continue()}
        </Button>
      </form>
    {/if}
  </section>
{/if}
