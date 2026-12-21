<script lang="ts">
  import { useQueryClient } from "@tanstack/svelte-query";
  import { tick } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { ApiError } from "#lib/api/client.js";
  import { safeReturnTo } from "#lib/api/auth.js";
  import { recoverPassword, type Recovered } from "#lib/features/identity/api.js";
  import Notice from "#lib/features/identity/Notice.svelte";
  import { passwordProblem, passwordProblemOf, waitOf } from "#lib/features/identity/password.js";
  import { switchAccount } from "#lib/features/identity/session.js";
  import { passwordText, waitText } from "#lib/features/identity/wording.js";
  import { m } from "#lib/paraglide/messages.js";
  import Button from "#lib/ui/Button.svelte";
  import PasswordField from "#lib/ui/PasswordField.svelte";
  import TextField from "#lib/ui/TextField.svelte";

  // Validated so it can only lead back to this site.
  const returnTo = $derived(safeReturnTo(page.url.searchParams.get("returnTo")));
  const queryClient = useQueryClient();

  let username = $state("");
  let code = $state("");
  let password = $state("");
  let usernameError = $state<string>();
  let codeError = $state<string>();
  let passwordError = $state<string>();
  let formError = $state<string>();
  let busy = $state(false);
  let done = $state<Recovered>();
  let doneHeading = $state<HTMLHeadingElement>();

  $effect(() => {
    doneHeading?.focus();
  });

  async function submit(event: SubmitEvent): Promise<void> {
    event.preventDefault();
    const pProblem = passwordProblem(password, username);
    usernameError = username.trim() === "" ? m.username_missing() : undefined;
    codeError = code.trim() === "" ? m.recover_code_missing() : undefined;
    passwordError = pProblem && passwordText(pProblem);
    formError = undefined;
    if (usernameError || codeError || passwordError) {
      await tick();
      document.querySelector<HTMLElement>("#recover [aria-invalid='true']")?.focus();
      return;
    }
    busy = true;
    try {
      done = await recoverPassword({ username: username.trim(), code, password });
      switchAccount(queryClient, done.account);
    } catch (error) {
      const broken = passwordProblemOf(error);
      const wait = waitOf(error);
      if (broken) {
        passwordError = passwordText(broken);
      } else if (wait) {
        formError = waitText(wait);
      } else if (error instanceof ApiError && error.status === 401) {
        formError = m.recover_wrong();
      } else {
        formError = m.password_set_failed();
      }
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head>
  <title>{done ? m.recover_done_title() : m.recover_title()} · cs-playbook</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-sm flex-col gap-6 py-4">
  {#if done}
    <div>
      <h1 bind:this={doneHeading} tabindex="-1" class="text-ink text-xl font-semibold outline-none">
        {m.recover_done_title()}
      </h1>
      <p class="text-md text-ink-muted mt-1">
        {m.recover_done_body({ count: done.recoveryCodesLeft })}
      </p>
    </div>
    <Button
      variant="primary"
      class="self-start"
      onclick={() => goto(returnTo, { replaceState: true })}
    >
      {m.sign_in_continue()}
    </Button>
  {:else}
    <div>
      <h1 class="text-ink text-xl font-semibold">{m.recover_title()}</h1>
      <p class="text-md text-ink-muted mt-1">{m.recover_body()}</p>
    </div>
    <form id="recover" onsubmit={submit} novalidate class="flex flex-col gap-4">
      <TextField
        label={m.sign_up_username()}
        error={usernameError}
        bind:value={username}
        autocomplete="username"
        autocapitalize="none"
        spellcheck={false}
        maxlength={64}
      />
      <TextField
        label={m.recover_code()}
        error={codeError}
        bind:value={code}
        autocomplete="off"
        autocapitalize="none"
        spellcheck={false}
        maxlength={64}
      />
      <PasswordField
        label={m.password_new()}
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
        {m.recover_submit()}
      </Button>
    </form>
    <p class="text-ink-muted text-sm">{m.recover_no_codes()}</p>
  {/if}
</div>
