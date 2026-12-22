<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { ApiError } from "#lib/api/client.js";
  import { meQuery } from "#lib/api/queries.js";
  import { createAccount, inviteQuery, type PasswordSet } from "#lib/features/identity/api.js";
  import {
    type DisplayNameProblem,
    displayNameProblem,
    type UsernameProblem,
    usernameProblem,
  } from "#lib/features/identity/names.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { passwordProblem, passwordProblemOf } from "#lib/features/identity/password.js";
  import RecoveryCodes from "#lib/features/identity/RecoveryCodes.svelte";
  import { switchAccount } from "#lib/features/identity/session.js";
  import { passwordText } from "#lib/features/identity/wording.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import Skeleton from "#lib/ui/Skeleton.svelte";
  import TextField from "#lib/ui/TextField.svelte";

  const code = $derived(page.url.hash.slice(1));
  const invite = inviteQuery(() => code);
  const me = meQuery();
  const queryClient = useQueryClient();

  const usernameText: Record<UsernameProblem, () => string> = {
    chars: () => m.username_chars(),
    length: () => m.username_length(),
    reserved: () => m.username_reserved(),
  };
  const displayNameText: Record<DisplayNameProblem, () => string> = {
    length: () => m.display_name_length(),
    hidden: () => m.display_name_hidden(),
  };

  let username = $state("");
  let displayName = $state("");
  let password = $state("");
  let usernameError = $state<string>();
  let displayNameError = $state<string>();
  let passwordError = $state<string>();
  let formError = $state<string>();
  let gone = $state(false);
  let busy = $state(false);
  // The new account and its recovery codes, shown before going on.
  let created = $state<PasswordSet>();

  async function focusFirstError(): Promise<void> {
    await tick();
    document.querySelector<HTMLElement>("#password-sign-up [aria-invalid='true']")?.focus();
  }

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const uProblem = usernameProblem(username);
    const dProblem = displayNameProblem(displayName);
    const pProblem = passwordProblem(password, username);
    usernameError = uProblem && usernameText[uProblem]();
    displayNameError = dProblem && displayNameText[dProblem]();
    passwordError = pProblem && passwordText(pProblem);
    formError = undefined;
    if (usernameError || displayNameError || passwordError) {
      await focusFirstError();
      return;
    }
    busy = true;
    try {
      created = await createAccount({
        invite: code,
        username,
        displayName: displayName.trim(),
        password,
      });
      switchAccount(queryClient, created.account);
    } catch (error) {
      const broken = passwordProblemOf(error);
      if (broken) {
        passwordError = passwordText(broken);
        await focusFirstError();
      } else if (error instanceof ApiError && error.status === 409) {
        usernameError = m.username_taken();
        await focusFirstError();
      } else if (error instanceof ApiError && error.status === 410) {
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
  <title>{created ? m.recovery_codes_title() : m.sign_up_title()} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if created}
    <RecoveryCodes
      codes={created.recoveryCodes}
      username={created.account.username}
      oncontinue={() => goto("/", { replaceState: true })}
    />
  {:else if invite.isPending || me.isPending}
    <div aria-busy="true" class="flex flex-col gap-3">
      <span class="sr-only">{m.loading()}</span>
      <Skeleton class="h-8 w-2/3" />
      <Skeleton class="h-11 w-full" />
      <Skeleton class="h-11 w-full" />
    </div>
  {:else if me.data}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.join_signed_in()}</h1>
      <p class="text-md text-ink-muted mt-1">
        {m.join_signed_in_body({ username: me.data.username })}
      </p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {:else if invite.isError}
    <h1 class="text-ink text-xl font-semibold">{m.error_title()}</h1>
    <Notice>{m.about_unavailable()}</Notice>
  {:else if !invite.data || gone}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.join_invalid_title()}</h1>
      <p class="text-md text-ink-muted mt-1">{m.join_invalid_body()}</p>
    </div>
    <Button href="/" class="self-start">{m.go_home()}</Button>
  {:else}
    <h1 class="text-ink text-xl font-semibold">{m.sign_up_title()}</h1>
    {#if invite.data.grantsAdmin}
      <Notice tone="info">{m.join_admin()}</Notice>
    {/if}
    <form id="password-sign-up" onsubmit={submit} novalidate class="flex flex-col gap-4">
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
      <PasswordField
        label={m.password()}
        hint={m.password_hint()}
        error={passwordError}
        bind:value={password}
        autocomplete="new-password"
        maxlength={1024}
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
