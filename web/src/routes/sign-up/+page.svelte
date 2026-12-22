<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { ApiError } from "#lib/api/client.js";
  import { pendingSignUpQuery, signUp } from "#lib/features/identity/api.js";
  import {
    type DisplayNameProblem,
    displayNameProblem,
    type UsernameProblem,
    usernameProblem,
  } from "#lib/features/identity/names.js";
  import { methodName } from "#lib/features/identity/methods.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { switchAccount } from "#lib/features/identity/session.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextField from "#lib/ui/TextField.svelte";

  const pending = pendingSignUpQuery();
  const queryClient = useQueryClient();

  let username = $state("");
  let displayName = $state("");
  let prefilled = false;
  $effect(() => {
    if (pending.data && !prefilled) {
      prefilled = true;
      username = pending.data.username;
      displayName = pending.data.displayName;
    }
  });

  const usernameText: Record<UsernameProblem, () => string> = {
    chars: () => m.username_chars(),
    length: () => m.username_length(),
    reserved: () => m.username_reserved(),
  };
  const displayNameText: Record<DisplayNameProblem, () => string> = {
    length: () => m.display_name_length(),
    hidden: () => m.display_name_hidden(),
  };

  let usernameError = $state<string>();
  let displayNameError = $state<string>();
  let formError = $state<string>();
  let gone = $state(false);
  let busy = $state(false);

  async function focusFirstError(): Promise<void> {
    await tick();
    document.querySelector<HTMLElement>("#sign-up [aria-invalid='true']")?.focus();
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const uProblem = usernameProblem(username);
    const dProblem = displayNameProblem(displayName);
    usernameError = uProblem && usernameText[uProblem]();
    displayNameError = dProblem && displayNameText[dProblem]();
    formError = undefined;
    if (usernameError || displayNameError) {
      await focusFirstError();
      return;
    }
    busy = true;
    try {
      const done = await signUp(username, displayName.trim());
      switchAccount(queryClient, done.account);
      await goto(done.returnTo, { replaceState: true });
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) {
        usernameError = m.username_taken();
        await focusFirstError();
      } else if (error instanceof ApiError && (error.status === 401 || error.status === 410)) {
        gone = true;
      } else {
        formError = m.sign_up_failed();
      }
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{m.sign_up_title()} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if pending.isPending}
    <div aria-busy="true" class="flex flex-col gap-3">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-8 w-2/3" />
      <Skeleton class="h-11 w-full" />
      <Skeleton class="h-11 w-full" />
    </div>
  {:else if pending.isError}
    <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
    <Notice>{m.about_unavailable()}</Notice>
  {:else if !pending.data || gone}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.sign_up_gone_title()}</h1>
      <p class="text-md text-ink-muted mt-1">{m.sign_up_gone_body()}</p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {:else}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.sign_up_title()}</h1>
      <p class="text-md text-ink-muted mt-1">
        {m.sign_up_with({ method: methodName(pending.data.provider) })}
      </p>
    </div>
    <form id="sign-up" onsubmit={submit} novalidate class="flex flex-col gap-4">
      <TextField
        label={m.sign_up_username()}
        hint={m.sign_up_username_hint()}
        error={usernameError}
        bind:value={username}
        autocomplete="username"
        autocapitalize="none"
        spellcheck={false}
        maxlength={64}
      />
      <TextField
        label={m.sign_up_display_name()}
        hint={m.sign_up_display_name_hint()}
        error={displayNameError}
        bind:value={displayName}
        autocomplete="nickname"
        maxlength={128}
      />
      {#if formError}
        <Notice>{formError}</Notice>
      {/if}
      <Button type="submit" variant="primary" class="w-full" disabled={busy}>
        {m.sign_up_submit()}
      </Button>
    </form>
  {/if}
</div>
